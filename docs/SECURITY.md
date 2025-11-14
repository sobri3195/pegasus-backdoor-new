# Pegasus Remote Administration Tool - Security Overview

## Security Architecture

### Defense in Depth

Pegasus employs multiple layers of security:

1. **Transport Layer**: TLS 1.3 encryption
2. **Application Layer**: End-to-end encryption (AES-256)
3. **Authentication Layer**: Multi-factor authentication
4. **Authorization Layer**: Role-based access control
5. **Audit Layer**: Cryptographic integrity verification

## Encryption

### Transport Encryption

**TLS 1.3 Configuration:**
- Cipher Suite: `TLS_AES_256_GCM_SHA384`
- Key Exchange: ECDHE with P-384
- Certificate Validation: Required
- Perfect Forward Secrecy: Enabled

```yaml
security:
  tls_version: "TLSv1.3"
  cipher_suite: "TLS_AES_256_GCM_SHA384"
  verify_certificates: true
```

### End-to-End Encryption

**Symmetric Encryption:**
- Algorithm: AES-256-GCM
- Key Size: 256 bits
- IV: Random, 96 bits
- Authentication Tag: 128 bits

**Asymmetric Encryption:**
- Algorithm: RSA with OAEP padding
- Key Size: 4096 bits
- Hash Function: SHA-256
- Used for: Key exchange only

### Key Management

**Server Keys:**
```bash
# Generate RSA key pair
openssl genrsa -out private_key.pem 4096
openssl rsa -in private_key.pem -pubout -out public_key.pem

# Store securely with restricted permissions
chmod 600 private_key.pem
```

**Agent Keys:**
- Unique key pair generated per agent
- Keys never transmitted over network
- Public key exchange during registration
- Private keys stored in secure enclave (TPM/Keychain)

**Session Keys:**
- New AES-256 key per session
- Exchanged using RSA-4096
- Rotated every 15 minutes
- Securely erased after use

## Authentication

### Multi-Factor Authentication (MFA)

**TOTP (Time-based One-Time Password):**
- Algorithm: HMAC-SHA1
- Time Step: 30 seconds
- Valid Window: ±1 step (90 seconds total)
- Secret Length: 160 bits

**Setup Process:**
```python
from auth.mfa import MFAManager

mfa = MFAManager()
secret = mfa.generate_secret()
qr_code = mfa.generate_qr_code(secret, username)
```

**Verification:**
```python
is_valid = mfa.verify_totp(secret, user_token, username)
```

**Backup Codes:**
- 10 codes generated per user
- Each code is single-use
- Stored as bcrypt hashes
- Regenerate after use

### JWT Tokens

**Access Token:**
- Algorithm: RS256 (RSA with SHA-256)
- Expiration: 1 hour
- Claims:
  ```json
  {
    "sub": "user_id",
    "username": "admin",
    "roles": ["admin"],
    "mfa_verified": true,
    "exp": 1234567890,
    "iat": 1234564290
  }
  ```

**Refresh Token:**
- Expiration: 24 hours
- Stored in secure HTTP-only cookie
- Requires MFA for renewal

**Token Revocation:**
- Blacklist stored in Redis
- TTL matches token expiration
- Checked on every request

## Session Management

### Session Security

**Configuration:**
```yaml
security:
  session_timeout: 900  # 15 minutes
  max_sessions_per_user: 3
  require_reauth_for_sensitive: true
```

**Session Data:**
- Stored in Redis with encryption
- Prefix: `pegasus:session:`
- Automatic expiration
- Activity tracking

**Session Termination:**
- Automatic after timeout
- Manual logout
- Administrator forced logout
- Detected suspicious activity

## Authorization

### Role-Based Access Control (RBAC)

**Roles:**
- `viewer`: Read-only access to monitoring
- `operator`: Can perform safe operations
- `admin`: Full access
- `auditor`: Access to audit logs only

**Permissions:**
```python
PERMISSIONS = {
    "viewer": ["read:metrics", "read:agents"],
    "operator": ["read:*", "write:files", "execute:safe_commands"],
    "admin": ["*"],
    "auditor": ["read:audit", "export:audit"]
}
```

**Permission Checks:**
```python
@require_permission("write:files")
async def upload_file(request):
    # Only users with write:files permission can access
    pass
```

## Audit & Compliance

### Audit Logging

**Logged Events:**
- Authentication attempts (success/failure)
- Session creation/termination
- File operations (read/write/delete)
- Command execution
- Configuration changes
- Permission changes

**Log Format:**
```json
{
  "timestamp": "2024-01-01T12:00:00Z",
  "event_type": "file_download",
  "user_id": "user123",
  "agent_id": "agent456",
  "action": "download",
  "resource": "/home/user/document.pdf",
  "result": "success",
  "ip_address": "192.168.1.100",
  "integrity_hash": "sha256:abc123..."
}
```

**Integrity Verification:**
```python
import hashlib

def verify_log_integrity(log_entry, stored_hash):
    calculated_hash = hashlib.sha256(
        json.dumps(log_entry, sort_keys=True).encode()
    ).hexdigest()
    return calculated_hash == stored_hash
```

### Tamper Detection

**Chain of Trust:**
- Each log entry contains hash of previous entry
- Breaking the chain indicates tampering
- Verified on audit report generation

```python
def verify_log_chain(logs):
    prev_hash = None
    for log in logs:
        if prev_hash and log["prev_hash"] != prev_hash:
            return False, log["timestamp"]
        prev_hash = log["hash"]
    return True, None
```

## Input Validation

### Command Whitelist

**Allowed Commands:**
```python
ALLOWED_COMMANDS = {
    "systemctl": ["restart", "status", "reload"],
    "service": ["restart", "status"],
    "network": ["ping", "traceroute", "netstat"],
    "info": ["ipconfig", "ifconfig", "uname"]
}
```

**Validation:**
```python
def validate_command(cmd, args):
    if cmd not in ALLOWED_COMMANDS:
        raise SecurityError(f"Command not allowed: {cmd}")
    
    for arg in args:
        if not is_safe_argument(arg):
            raise SecurityError(f"Unsafe argument: {arg}")
    
    return True
```

### Path Validation

**Allowed Paths:**
```python
ALLOWED_PATHS = [
    "~/Documents",
    "~/Downloads",
    "~/Desktop",
    "/tmp/pegasus"
]

def validate_path(path):
    clean_path = os.path.realpath(path)
    
    for allowed_path in ALLOWED_PATHS:
        if clean_path.startswith(os.path.expanduser(allowed_path)):
            return True
    
    raise SecurityError(f"Path not allowed: {path}")
```

### Data Sanitization

**Input Sanitization:**
```python
import re

def sanitize_input(user_input):
    # Remove null bytes
    sanitized = user_input.replace('\x00', '')
    
    # Remove control characters
    sanitized = re.sub(r'[\x00-\x1f\x7f-\x9f]', '', sanitized)
    
    # Limit length
    sanitized = sanitized[:1000]
    
    return sanitized
```

## Rate Limiting

### API Rate Limits

**Configuration:**
```python
from slowapi import Limiter

limiter = Limiter(key_func=get_remote_address)

@app.route("/api/v1/auth/login")
@limiter.limit("5/minute")
async def login():
    pass

@app.route("/api/v1/files/upload")
@limiter.limit("10/minute")
async def upload_file():
    pass
```

**Dynamic Rate Limiting:**
- Failed login attempts trigger stricter limits
- Suspicious activity reduces limits
- Trusted IPs get higher limits

## Privacy Protection

### Privacy Shield

**Sensitive Application Detection:**
```python
SENSITIVE_APPS = [
    "chrome.exe", "firefox.exe", "safari",
    "keepass.exe", "1password.exe",
    "online-banking", "paypal"
]

def should_blur_window(window_title):
    for sensitive_app in SENSITIVE_APPS:
        if sensitive_app in window_title.lower():
            return True
    return False
```

**Personal Data Detection:**
```python
import re

PII_PATTERNS = {
    "credit_card": r'\b\d{4}[- ]?\d{4}[- ]?\d{4}[- ]?\d{4}\b',
    "ssn": r'\b\d{3}-\d{2}-\d{4}\b',
    "email": r'\b[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Z|a-z]{2,}\b'
}

def detect_pii(content):
    for pii_type, pattern in PII_PATTERNS.items():
        if re.search(pattern, content):
            return True, pii_type
    return False, None
```

## Incident Response

### Threat Detection

**Anomaly Detection:**
```python
def detect_anomalies(user_activity):
    # Unusual login time
    if is_unusual_time(user_activity.timestamp):
        trigger_alert("unusual_login_time", user_activity)
    
    # Multiple failed attempts
    if user_activity.failed_attempts > 5:
        trigger_alert("brute_force_attempt", user_activity)
    
    # Unusual location
    if is_unusual_location(user_activity.ip_address):
        trigger_alert("unusual_location", user_activity)
```

**Automated Response:**
- Temporary account lock after 5 failed attempts
- IP blocking after 10 failed attempts
- Require MFA re-verification for unusual activity
- Notify administrators of suspicious activity

### Kill Switch

**Remote Termination:**
```python
async def emergency_shutdown(agent_id, reason):
    """Immediately terminate agent and revoke all sessions."""
    
    # Send kill signal to agent
    await send_kill_signal(agent_id)
    
    # Revoke all sessions
    await revoke_all_sessions(agent_id)
    
    # Log incident
    log_security_incident({
        "type": "emergency_shutdown",
        "agent_id": agent_id,
        "reason": reason,
        "timestamp": datetime.utcnow()
    })
    
    # Notify administrators
    await notify_admins(f"Agent {agent_id} emergency shutdown: {reason}")
```

## Security Best Practices

### Deployment

1. **Use Strong Passwords:**
   - Minimum 12 characters
   - Mix of uppercase, lowercase, numbers, symbols
   - Use password manager

2. **Enable MFA:**
   - Always required for production
   - Hardware tokens preferred over SMS

3. **Regular Updates:**
   - Apply security patches immediately
   - Subscribe to security mailing list
   - Test updates in staging first

4. **Principle of Least Privilege:**
   - Users get minimum required permissions
   - Regular permission audits
   - Remove unused accounts

5. **Network Segmentation:**
   - Server in separate network segment
   - Firewall rules restrict access
   - VPN for remote administration

### Monitoring

1. **Real-time Monitoring:**
   ```bash
   # Monitor failed login attempts
   tail -f /var/log/pegasus/audit.log | grep "auth_failed"
   
   # Monitor active sessions
   redis-cli --scan --pattern "pegasus:session:*"
   ```

2. **Alerting:**
   - Set up alerts for failed authentications
   - Monitor unusual activity patterns
   - Track API rate limit violations

3. **Regular Audits:**
   - Weekly review of audit logs
   - Monthly security assessment
   - Quarterly penetration testing

## Compliance

### GDPR Compliance

- Data encryption at rest and in transit
- Right to access (audit logs available to users)
- Right to deletion (data purge functionality)
- Data retention policies enforced
- Privacy by design

### CCPA Compliance

- Transparency about data collection
- User consent required
- Data deletion on request
- Audit trail of data access

## Security Checklist

- [ ] TLS 1.3 enabled
- [ ] Strong SSL certificates installed
- [ ] MFA enabled for all administrators
- [ ] Audit logging enabled
- [ ] Rate limiting configured
- [ ] Firewall rules in place
- [ ] Regular backups scheduled
- [ ] Incident response plan documented
- [ ] Security monitoring active
- [ ] Access logs reviewed regularly
- [ ] Passwords rotated quarterly
- [ ] Security patches up to date

## Reporting Security Issues

If you discover a security vulnerability:

1. **DO NOT** disclose publicly
2. Email: security@pegasus-admin.example.com
3. Include:
   - Description of vulnerability
   - Steps to reproduce
   - Potential impact
   - Suggested fix (if any)

**Response Timeline:**
- Acknowledgment: 24 hours
- Initial assessment: 72 hours
- Fix deployed: 7-14 days
- Public disclosure: After fix deployed

## Additional Resources

- [OWASP Top 10](https://owasp.org/www-project-top-ten/)
- [CIS Benchmarks](https://www.cisecurity.org/cis-benchmarks/)
- [NIST Cybersecurity Framework](https://www.nist.gov/cyberframework)
