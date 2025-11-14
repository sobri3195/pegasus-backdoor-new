"""
Authentication and Security Middleware
Handles JWT validation, session management, and security headers.
"""

from datetime import datetime, timedelta
from typing import Optional

import structlog
from fastapi import Request, HTTPException, status
from fastapi.responses import JSONResponse
from starlette.middleware.base import BaseHTTPMiddleware
from jose import jwt, JWTError

logger = structlog.get_logger()


class AuthMiddleware(BaseHTTPMiddleware):
    """Middleware for authentication and security enforcement."""
    
    PUBLIC_PATHS = [
        "/",
        "/health",
        "/api/v1/auth/login",
        "/api/v1/auth/register",
        "/api/v1/legal/eula",
        "/api/v1/legal/privacy",
        "/api/docs",
        "/api/redoc",
        "/openapi.json",
    ]
    
    def __init__(self, app, config: dict):
        super().__init__(app)
        self.config = config
        self.jwt_secret = config.get("security", {}).get("jwt_secret", "change-me")
        self.jwt_algorithm = config.get("security", {}).get("jwt_algorithm", "HS256")
    
    async def dispatch(self, request: Request, call_next):
        """Process each request through security checks."""
        
        if request.url.path in self.PUBLIC_PATHS:
            return await call_next(request)
        
        security_headers = {
            "X-Content-Type-Options": "nosniff",
            "X-Frame-Options": "DENY",
            "X-XSS-Protection": "1; mode=block",
            "Strict-Transport-Security": "max-age=31536000; includeSubDomains",
            "Content-Security-Policy": "default-src 'self'",
        }
        
        try:
            token = self._extract_token(request)
            
            if not token:
                logger.warning(
                    "Missing authentication token",
                    path=request.url.path,
                    client=request.client.host
                )
                raise HTTPException(
                    status_code=status.HTTP_401_UNAUTHORIZED,
                    detail="Authentication required"
                )
            
            payload = self._verify_token(token)
            
            request.state.user_id = payload.get("sub")
            request.state.username = payload.get("username")
            request.state.roles = payload.get("roles", [])
            request.state.mfa_verified = payload.get("mfa_verified", False)
            
            if not request.state.mfa_verified:
                logger.warning(
                    "MFA not verified",
                    username=request.state.username,
                    path=request.url.path
                )
                raise HTTPException(
                    status_code=status.HTTP_403_FORBIDDEN,
                    detail="Multi-factor authentication required"
                )
            
            logger.info(
                "Request authenticated",
                username=request.state.username,
                path=request.url.path,
                method=request.method
            )
            
            response = await call_next(request)
            
            for header, value in security_headers.items():
                response.headers[header] = value
            
            return response
            
        except HTTPException as e:
            return JSONResponse(
                status_code=e.status_code,
                content={"detail": e.detail},
                headers=security_headers
            )
        except Exception as e:
            logger.error(
                "Authentication error",
                error=str(e),
                path=request.url.path
            )
            return JSONResponse(
                status_code=status.HTTP_500_INTERNAL_SERVER_ERROR,
                content={"detail": "Internal server error"},
                headers=security_headers
            )
    
    def _extract_token(self, request: Request) -> Optional[str]:
        """Extract JWT token from Authorization header."""
        auth_header = request.headers.get("Authorization")
        
        if not auth_header:
            return None
        
        parts = auth_header.split()
        
        if len(parts) != 2 or parts[0].lower() != "bearer":
            return None
        
        return parts[1]
    
    def _verify_token(self, token: str) -> dict:
        """Verify and decode JWT token."""
        try:
            payload = jwt.decode(
                token,
                self.jwt_secret,
                algorithms=[self.jwt_algorithm]
            )
            
            exp = payload.get("exp")
            if exp and datetime.fromtimestamp(exp) < datetime.utcnow():
                raise HTTPException(
                    status_code=status.HTTP_401_UNAUTHORIZED,
                    detail="Token expired"
                )
            
            return payload
            
        except JWTError as e:
            logger.warning("Invalid JWT token", error=str(e))
            raise HTTPException(
                status_code=status.HTTP_401_UNAUTHORIZED,
                detail="Invalid authentication token"
            )


class SessionManager:
    """Manages user sessions with timeout and limits."""
    
    def __init__(self, redis_client, config: dict):
        self.redis = redis_client
        self.session_timeout = config.get("security", {}).get("session_timeout", 900)
        self.max_sessions = config.get("security", {}).get("max_sessions_per_user", 3)
        self.session_prefix = config.get("redis", {}).get("session_prefix", "pegasus:session:")
    
    async def create_session(self, user_id: str, metadata: dict) -> str:
        """Create a new session for a user."""
        import uuid
        
        session_id = str(uuid.uuid4())
        session_key = f"{self.session_prefix}{session_id}"
        
        session_data = {
            "user_id": user_id,
            "created_at": datetime.utcnow().isoformat(),
            "last_activity": datetime.utcnow().isoformat(),
            **metadata
        }
        
        await self.redis.setex(
            session_key,
            self.session_timeout,
            str(session_data)
        )
        
        logger.info(
            "Session created",
            user_id=user_id,
            session_id=session_id
        )
        
        return session_id
    
    async def validate_session(self, session_id: str) -> Optional[dict]:
        """Validate and refresh session."""
        session_key = f"{self.session_prefix}{session_id}"
        
        session_data = await self.redis.get(session_key)
        
        if not session_data:
            logger.warning("Session not found", session_id=session_id)
            return None
        
        await self.redis.expire(session_key, self.session_timeout)
        
        logger.debug("Session validated", session_id=session_id)
        
        return eval(session_data)
    
    async def terminate_session(self, session_id: str):
        """Terminate a user session."""
        session_key = f"{self.session_prefix}{session_id}"
        await self.redis.delete(session_key)
        
        logger.info("Session terminated", session_id=session_id)
    
    async def get_user_sessions(self, user_id: str) -> list:
        """Get all active sessions for a user."""
        pattern = f"{self.session_prefix}*"
        sessions = []
        
        async for key in self.redis.scan_iter(match=pattern):
            session_data = await self.redis.get(key)
            if session_data and user_id in session_data:
                sessions.append(session_data)
        
        return sessions
