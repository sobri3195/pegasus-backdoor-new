"""
Multi-Factor Authentication Module
Implements TOTP-based 2FA for administrator access.
"""

import secrets
from typing import Optional
from datetime import datetime, timedelta

import pyotp
import qrcode
from io import BytesIO
import base64

import structlog

logger = structlog.get_logger()


class MFAManager:
    """Manages multi-factor authentication for users."""
    
    def __init__(self, issuer: str = "Pegasus Admin"):
        self.issuer = issuer
    
    def generate_secret(self) -> str:
        """Generate a new TOTP secret for a user."""
        return pyotp.random_base32()
    
    def get_totp_uri(self, secret: str, username: str) -> str:
        """Generate TOTP URI for QR code generation."""
        totp = pyotp.TOTP(secret)
        return totp.provisioning_uri(
            name=username,
            issuer_name=self.issuer
        )
    
    def generate_qr_code(self, secret: str, username: str) -> str:
        """Generate QR code as base64 encoded image."""
        uri = self.get_totp_uri(secret, username)
        
        qr = qrcode.QRCode(version=1, box_size=10, border=5)
        qr.add_data(uri)
        qr.make(fit=True)
        
        img = qr.make_image(fill_color="black", back_color="white")
        
        buffer = BytesIO()
        img.save(buffer, format="PNG")
        buffer.seek(0)
        
        qr_base64 = base64.b64encode(buffer.getvalue()).decode()
        
        logger.info("Generated MFA QR code", username=username)
        
        return qr_base64
    
    def verify_totp(self, secret: str, token: str, username: str) -> bool:
        """Verify a TOTP token."""
        totp = pyotp.TOTP(secret)
        
        is_valid = totp.verify(token, valid_window=1)
        
        logger.info(
            "MFA verification attempt",
            username=username,
            success=is_valid,
            timestamp=datetime.utcnow().isoformat()
        )
        
        return is_valid
    
    def generate_backup_codes(self, count: int = 10) -> list[str]:
        """Generate backup codes for account recovery."""
        codes = []
        for _ in range(count):
            code = secrets.token_hex(4).upper()
            formatted_code = f"{code[:4]}-{code[4:]}"
            codes.append(formatted_code)
        
        logger.info("Generated backup codes", count=count)
        
        return codes
    
    def verify_backup_code(
        self,
        stored_codes: list[str],
        provided_code: str,
        username: str
    ) -> tuple[bool, Optional[list[str]]]:
        """
        Verify a backup code and remove it from the list.
        Returns (is_valid, updated_codes_list).
        """
        provided_code = provided_code.upper().strip()
        
        if provided_code in stored_codes:
            updated_codes = [code for code in stored_codes if code != provided_code]
            
            logger.info(
                "Backup code used",
                username=username,
                remaining_codes=len(updated_codes)
            )
            
            return True, updated_codes
        
        logger.warning(
            "Invalid backup code attempt",
            username=username
        )
        
        return False, stored_codes


class SMSMFAProvider:
    """SMS-based MFA provider (placeholder for SMS integration)."""
    
    def __init__(self, config: dict):
        self.config = config
        logger.info("SMS MFA provider initialized")
    
    async def send_code(self, phone_number: str, code: str) -> bool:
        """Send MFA code via SMS."""
        logger.info("SMS code sent", phone_number=phone_number[-4:])
        return True
    
    def generate_code(self) -> str:
        """Generate a 6-digit SMS code."""
        return str(secrets.randbelow(1000000)).zfill(6)
    
    def verify_code(
        self,
        stored_code: str,
        provided_code: str,
        expiration: datetime
    ) -> bool:
        """Verify SMS code with expiration check."""
        if datetime.utcnow() > expiration:
            logger.warning("SMS code expired")
            return False
        
        is_valid = stored_code == provided_code
        
        logger.info("SMS code verification", success=is_valid)
        
        return is_valid
