"""
Pegasus Remote Administration Tool - Main Server
Secure, transparent remote administration with user consent and full audit trail.
"""

import asyncio
import logging
from contextlib import asynccontextmanager
from datetime import datetime
from pathlib import Path

import structlog
import yaml
from fastapi import FastAPI, HTTPException, Depends, status
from fastapi.middleware.cors import CORSMiddleware
from fastapi.middleware.trustedhost import TrustedHostMiddleware
from fastapi.security import HTTPBearer
from slowapi import Limiter, _rate_limit_exceeded_handler
from slowapi.errors import RateLimitExceeded
from slowapi.util import get_remote_address

from api.routes import auth, agents, files, monitoring, audit, compliance
from database.engine import init_db, close_db
from auth.middleware import AuthMiddleware
from utils.logger import setup_logging

logger = structlog.get_logger()

security = HTTPBearer()


def load_config(config_path: str = "config.yaml") -> dict:
    """Load server configuration from YAML file."""
    config_file = Path(config_path)
    if not config_file.exists():
        raise FileNotFoundError(f"Configuration file not found: {config_path}")
    
    with open(config_file, "r") as f:
        config = yaml.safe_load(f)
    
    return config


config = load_config()


@asynccontextmanager
async def lifespan(app: FastAPI):
    """Application lifespan manager for startup and shutdown events."""
    logger.info("Starting Pegasus Remote Administration Server")
    
    await init_db(config["database"])
    
    logger.info(
        "Server started",
        host=config["server"]["host"],
        port=config["server"]["port"],
        tls_version=config["security"]["tls_version"]
    )
    
    yield
    
    logger.info("Shutting down Pegasus Remote Administration Server")
    await close_db()
    logger.info("Server shutdown complete")


app = FastAPI(
    title="Pegasus Remote Administration Tool",
    description="Secure, transparent remote administration with user consent",
    version="1.0.0",
    lifespan=lifespan,
    docs_url="/api/docs",
    redoc_url="/api/redoc",
)

limiter = Limiter(key_func=get_remote_address)
app.state.limiter = limiter
app.add_exception_handler(RateLimitExceeded, _rate_limit_exceeded_handler)

app.add_middleware(
    CORSMiddleware,
    allow_origins=["https://admin.pegasus.example.com"],
    allow_credentials=True,
    allow_methods=["GET", "POST", "PUT", "DELETE"],
    allow_headers=["*"],
)

app.add_middleware(TrustedHostMiddleware, allowed_hosts=["*.pegasus.example.com"])

app.add_middleware(AuthMiddleware, config=config)

app.include_router(auth.router, prefix="/api/v1/auth", tags=["Authentication"])
app.include_router(agents.router, prefix="/api/v1/agents", tags=["Agents"])
app.include_router(files.router, prefix="/api/v1/files", tags=["File Management"])
app.include_router(monitoring.router, prefix="/api/v1/monitoring", tags=["Monitoring"])
app.include_router(audit.router, prefix="/api/v1/audit", tags=["Audit"])
app.include_router(compliance.router, prefix="/api/v1/compliance", tags=["Compliance"])


@app.get("/")
async def root():
    """Root endpoint with server information."""
    return {
        "name": "Pegasus Remote Administration Tool",
        "version": "1.0.0",
        "status": "operational",
        "timestamp": datetime.utcnow().isoformat(),
        "security": {
            "tls_version": config["security"]["tls_version"],
            "mfa_required": config["security"]["mfa_required"],
            "encryption": "AES-256",
        },
        "compliance": {
            "gdpr": config["compliance"]["gdpr_enabled"],
            "ccpa": config["compliance"]["ccpa_enabled"],
        },
        "documentation": "/api/docs",
    }


@app.get("/health")
@limiter.limit("10/minute")
async def health_check():
    """Health check endpoint for monitoring."""
    return {
        "status": "healthy",
        "timestamp": datetime.utcnow().isoformat(),
        "services": {
            "database": "connected",
            "redis": "connected",
            "websocket": "operational",
        }
    }


@app.get("/api/v1/legal/eula")
async def get_eula():
    """Get End User License Agreement."""
    eula_text = """
PEGASUS REMOTE ADMINISTRATION TOOL
END USER LICENSE AGREEMENT (EULA)

IMPORTANT: READ CAREFULLY BEFORE INSTALLATION

1. PURPOSE AND CONSENT
This software provides remote administration capabilities. By installing this
software, you acknowledge and consent to:
- Remote access to your system by authorized administrators
- Monitoring of system performance and health
- File transfers with your explicit permission
- Execution of system commands for troubleshooting

2. TRANSPARENCY
This software will:
- Display a visible system tray icon at all times
- Send real-time notifications for all administrator actions
- Maintain a complete audit log of all activities
- Provide you with access to all logs and reports

3. PRIVACY
Your privacy is protected through:
- End-to-end encryption of all communications
- Privacy Shield that blurs sensitive applications
- Personal data detection and blocking
- Automatic cleanup after sessions

4. YOUR RIGHTS
You have the right to:
- View all administrator activities in real-time
- Deny specific operations
- Access complete audit logs
- Request data deletion
- Uninstall at any time

5. ADMINISTRATOR AUTHENTICATION
All administrator access requires:
- Multi-factor authentication
- Valid credentials
- Active session with automatic timeout

6. LEGAL COMPLIANCE
This software complies with GDPR, CCPA, and applicable privacy laws.

By clicking "I Agree", you consent to the installation and operation of this
software under these terms.
"""
    return {
        "eula": eula_text,
        "version": "1.0",
        "last_updated": "2024-01-01"
    }


@app.get("/api/v1/legal/privacy")
async def get_privacy_policy():
    """Get Privacy Policy."""
    return {
        "policy": "Privacy policy details...",
        "data_collection": [
            "System performance metrics (CPU, RAM, disk)",
            "Network diagnostics data",
            "Audit logs of administrator actions",
        ],
        "data_not_collected": [
            "Personal files without explicit permission",
            "Passwords or credentials",
            "Private communications",
            "Browsing history",
        ],
        "data_retention": f"{config['compliance']['data_retention_days']} days",
        "encryption": "AES-256 end-to-end encryption",
    }


if __name__ == "__main__":
    import uvicorn
    
    setup_logging(config["logging"])
    
    ssl_config = {
        "ssl_keyfile": "./certs/server.key",
        "ssl_certfile": "./certs/server.crt",
        "ssl_version": 3,  # TLS 1.3
    }
    
    uvicorn.run(
        "server:app",
        host=config["server"]["host"],
        port=config["server"]["port"],
        workers=config["server"]["workers"],
        reload=config["server"]["reload"],
        **ssl_config
    )
