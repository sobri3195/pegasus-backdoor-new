# Pegasus Remote Administration Tool - Project Summary

## Overview

Pegasus is a **legitimate, transparent, and ethical remote administration tool** designed for IT support, managed service providers (MSPs), and authorized system administration. It prioritizes user consent, security, privacy, and compliance with data protection regulations.

## Key Differentiators from Malicious Software

### 1. **Transparency & User Consent**
- ✅ Explicit EULA requiring user agreement ("I AGREE")
- ✅ Visible system tray icon at all times
- ✅ Real-time notifications for all administrator actions
- ✅ Complete audit trail accessible to users
- ✅ Easy uninstallation through standard OS methods

### 2. **Security Features**
- ✅ Multi-factor authentication (TOTP/SMS) for administrators
- ✅ End-to-end encryption (TLS 1.3 + AES-256)
- ✅ Session timeout after 15 minutes of inactivity
- ✅ Rate limiting and brute-force protection
- ✅ Cryptographic audit log integrity

### 3. **Privacy Protection**
- ✅ Privacy Shield (auto-blur sensitive applications)
- ✅ Personal data detection and blocking
- ✅ Clipboard blocking during sessions
- ✅ Only accesses allowed directories
- ✅ Command whitelist (only safe operations)

### 4. **Compliance**
- ✅ GDPR compliant (Right to access, erasure, portability)
- ✅ CCPA compliant (Do not sell, data categories disclosure)
- ✅ Complete audit trail for SOX compliance
- ✅ Data retention policies enforced automatically

### 5. **User Rights**
- ✅ View all activities in real-time
- ✅ Deny specific operations
- ✅ Access complete audit logs
- ✅ Request data deletion
- ✅ Revoke consent at any time

## Architecture

### Components

```
┌─────────────────────────────────────────────────────────────┐
│                    PEGASUS ARCHITECTURE                      │
└─────────────────────────────────────────────────────────────┘

┌──────────────────┐         ┌──────────────────┐
│   Dashboard      │◄───────►│   Server (C2)    │
│   (Electron)     │  HTTPS  │   (Python/       │
│   - Admin UI     │  TLS1.3 │    FastAPI)      │
│   - MFA          │         │   - Auth         │
│   - Monitoring   │         │   - Audit        │
└──────────────────┘         │   - API          │
                             └────────┬─────────┘
                                      │
                                      │ Encrypted
                                      │ WebSocket
                                      │
                             ┌────────▼─────────┐
                             │   Agent (Go)     │
                             │   - Consent UI   │
                             │   - Tray Icon    │
                             │   - Monitoring   │
                             │   - Operations   │
                             └──────────────────┘
                                Client Machine
```

### Technology Stack

**Server (C2 / Control Panel):**
- Language: Python 3.9+
- Framework: FastAPI (async web framework)
- Database: PostgreSQL 12+ (user data, audit logs)
- Cache: Redis 6+ (sessions, rate limiting)
- Encryption: PyOpenSSL, Pycryptodome
- Authentication: PyOTP (TOTP), PyJWT (tokens)

**Agent (Client Software):**
- Language: Go 1.21+
- System Monitoring: gopsutil
- System Tray: systray library
- Encryption: golang.org/x/crypto
- Cross-platform: Windows, Linux, macOS

**Dashboard (Admin Interface):**
- Framework: Electron 28+
- Frontend: React 18+ (for UI components)
- Charting: Recharts (system metrics visualization)
- Communication: Socket.io (real-time updates)

## Project Structure

```
pegasus-shell-new/
├── README.md                    # Main documentation
├── LICENSE                      # MIT License with usage restrictions
├── .gitignore                   # Git ignore rules
├── CONTRIBUTING.md              # Contribution guidelines
├── PROJECT_SUMMARY.md           # This file
│
├── docs/                        # Comprehensive documentation
│   ├── INSTALLATION.md          # Installation guide
│   ├── USAGE.md                 # User and admin guide
│   ├── SECURITY.md              # Security architecture
│   └── COMPLIANCE.md            # GDPR/CCPA compliance
│
├── server/                      # Python backend server
│   ├── requirements.txt         # Python dependencies
│   ├── config.yaml              # Server configuration
│   ├── server.py                # Main server application
│   ├── auth/                    # Authentication module
│   │   ├── mfa.py              # Multi-factor authentication
│   │   └── middleware.py       # Auth middleware
│   ├── api/                     # API routes
│   │   └── routes/
│   │       ├── auth.py         # Authentication endpoints
│   │       ├── agents.py       # Agent management
│   │       ├── files.py        # File operations
│   │       ├── monitoring.py   # System monitoring
│   │       ├── audit.py        # Audit logs
│   │       └── compliance.py   # Compliance features
│   ├── database/                # Database layer
│   │   └── engine.py           # DB connection management
│   └── utils/                   # Utilities
│       └── logger.py           # Structured logging
│
├── agent/                       # Go agent (client software)
│   ├── go.mod                   # Go module definition
│   ├── main.go                  # Main agent application
│   ├── consent/                 # User consent module
│   │   └── consent.go          # EULA and consent tracking
│   ├── encryption/              # Encryption module
│   │   └── encryption.go       # AES/RSA encryption
│   ├── monitoring/              # System monitoring
│   │   └── monitoring.go       # CPU/RAM/Disk metrics
│   ├── operations/              # Safe operations
│   │   └── operations.go       # File, command handling
│   └── tray/                    # System tray icon
│       └── tray.go             # Tray icon management
│
└── dashboard/                   # Electron admin dashboard
    ├── package.json             # Node dependencies
    ├── main.js                  # Electron main process
    ├── preload.js               # Security preload script
    └── index.html               # Dashboard UI
```

## Core Features

### 1. User Consent & Transparency

**EULA Acceptance:**
```bash
# Agent installation requires explicit consent
$ sudo pegasus-agent --install

╔══════════════════════════════════════════════════════════════╗
║        PEGASUS REMOTE ADMINISTRATION TOOL - EULA            ║
╚══════════════════════════════════════════════════════════════╝

This software enables authorized administrators to remotely 
access and manage this computer...

Do you agree to these terms? Type 'I AGREE' to continue: I AGREE

✓ Thank you! Installation will now proceed.
```

**System Tray Icon:**
- 🟢 Green: Agent running, disconnected
- 🔵 Blue: Administrator connected
- 🟡 Yellow: Connection issue
- 🔴 Red: Error

**Real-time Notifications:**
```
┌────────────────────────────────────┐
│  Administrator Connected           │
├────────────────────────────────────┤
│  Admin: john.doe@it.com           │
│  Reason: Fix printer issue         │
│  Time: 2024-01-15 14:30           │
│                                    │
│  [View Details] [Disconnect]       │
└────────────────────────────────────┘
```

### 2. Security Architecture

**Multi-Factor Authentication:**
```python
# TOTP-based 2FA
mfa_manager = MFAManager()
secret = mfa_manager.generate_secret()
qr_code = mfa_manager.generate_qr_code(secret, username)

# Verification
is_valid = mfa_manager.verify_totp(secret, token, username)
```

**End-to-End Encryption:**
```go
// AES-256-GCM for data
encrypted, _ := encryption.EncryptAES(plaintext)

// RSA-4096 for key exchange
publicKeyPEM, _ := encryption.GetPublicKeyPEM()
```

**Session Management:**
- 15-minute timeout
- Maximum 3 concurrent sessions
- Activity tracking
- Automatic cleanup

### 3. Privacy Protection

**Privacy Shield:**
```python
SENSITIVE_APPS = [
    "chrome.exe",      # Browser
    "firefox.exe",     # Browser
    "keepass.exe",     # Password manager
    "1password.exe",   # Password manager
    "online-banking"   # Banking apps
]

# Auto-blur sensitive windows
if should_blur_window(window_title):
    apply_blur_effect()
```

**Personal Data Detection:**
```python
PII_PATTERNS = {
    "credit_card": r'\b\d{4}[- ]?\d{4}[- ]?\d{4}[- ]?\d{4}\b',
    "ssn": r'\b\d{3}-\d{2}-\d{4}\b',
    "email": r'\b[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Z|a-z]{2,}\b'
}

# Block transfer if PII detected
if detect_pii(content):
    block_transfer()
    notify_user("Personal data detected and blocked")
```

**Command Whitelist:**
```yaml
allowed_commands:
  - systemctl restart
  - service restart
  - ipconfig
  - ifconfig
  - ping
  - traceroute
  - netstat
```

### 4. Audit & Compliance

**Complete Audit Trail:**
```json
{
  "timestamp": "2024-01-15T10:30:00Z",
  "user_id": "admin",
  "agent_id": "agent-001",
  "action": "file_download",
  "resource": "/home/user/document.pdf",
  "result": "success",
  "ip_address": "192.168.1.100",
  "integrity_hash": "sha256:abc123..."
}
```

**Integrity Verification:**
```python
# Chain of trust
log_entry["prev_hash"] = previous_log_hash
log_entry["hash"] = calculate_hash(log_entry)

# Verify integrity
def verify_log_chain(logs):
    for i, log in enumerate(logs[1:], 1):
        if log["prev_hash"] != logs[i-1]["hash"]:
            return False  # Tampering detected
    return True
```

**GDPR Compliance:**
```python
# Right to Erasure
@router.post("/compliance/data-deletion-request")
async def request_data_deletion(user_id: str):
    # 30-day grace period
    # Permanent deletion
    # Confirmation email
    pass

# Right to Data Portability
@router.get("/compliance/data-export")
async def export_user_data(user_id: str, format: str):
    # Export in JSON/CSV/PDF
    pass
```

## Legitimate Use Cases

### 1. Corporate IT Support
**Scenario:** Employee can't print documents
**Solution:** 
- Admin requests remote access
- User approves
- Admin diagnoses issue
- Restarts print spooler: `systemctl restart cups`
- User sees all actions
- Complete audit trail

### 2. Managed Service Provider (MSP)
**Scenario:** 24/7 server monitoring
**Solution:**
- Agents installed on customer servers (with consent)
- Continuous monitoring of CPU/RAM/Disk
- Automated alerts on thresholds
- Proactive maintenance
- Customers can view all activities

### 3. Family Tech Support
**Scenario:** Help parents with computer issues
**Solution:**
- Install agent with consent
- Remote desktop for troubleshooting
- Visible cursor with "ADMIN" label
- Chat communication
- Session auto-terminates after inactivity

### 4. Educational Institutions
**Scenario:** IT support for student computers
**Solution:**
- Students provide consent
- Quick remote troubleshooting
- Software installation
- Configuration fixes
- All activities logged

## Security Best Practices

### Deployment Checklist

- [ ] TLS 1.3 certificates installed
- [ ] MFA enabled for all administrators
- [ ] Strong passwords enforced (12+ characters)
- [ ] Firewall configured (only ports 8443, 9090)
- [ ] Audit logging enabled
- [ ] Rate limiting configured
- [ ] Regular security updates scheduled
- [ ] Backup automation configured
- [ ] Incident response plan documented
- [ ] Staff trained on proper usage

### Monitoring & Alerting

```yaml
alerts:
  - type: failed_login
    threshold: 5
    action: temporary_lock
  
  - type: unusual_location
    action: require_mfa_reverification
  
  - type: sensitive_data_access
    action: alert_security_team
```

## Compliance Features

### GDPR Rights

| Right | Implementation | API Endpoint |
|-------|---------------|--------------|
| Access | View all audit logs | `GET /api/v1/audit/logs` |
| Rectification | Update profile | `PUT /api/v1/users/{id}` |
| Erasure | Delete all data | `POST /api/v1/compliance/data-deletion-request` |
| Portability | Export data | `GET /api/v1/compliance/data-export` |
| Object | Opt-out | `POST /api/v1/compliance/object` |
| Restrict | Pause processing | `POST /api/v1/compliance/restrict` |

### CCPA Compliance

- **Do Not Sell**: Not applicable (no data sales)
- **Data Categories**: Disclosed in privacy notice
- **Right to Know**: Accessible via API
- **Right to Delete**: Same as GDPR erasure
- **Non-Discrimination**: Policy enforced

## Development

### Running Locally

```bash
# 1. Start databases
docker-compose up -d postgres redis

# 2. Start server
cd server
python3 -m venv venv
source venv/bin/activate
pip install -r requirements.txt
python server.py

# 3. Build agent
cd agent
go build -o pegasus-agent

# 4. Start dashboard
cd dashboard
npm install
npm start
```

### Testing

```bash
# Server tests
cd server
pytest tests/ -v --cov=. --cov-report=html

# Agent tests
cd agent
go test -v -cover ./...

# Dashboard tests
cd dashboard
npm test
```

## Future Enhancements

### Planned Features

1. **Enhanced Monitoring**
   - Application performance monitoring
   - Network traffic analysis
   - Predictive maintenance alerts

2. **Improved Privacy**
   - Differential privacy for metrics
   - Zero-knowledge architecture exploration
   - Enhanced PII detection (ML-based)

3. **Additional Compliance**
   - HIPAA mode for healthcare
   - PCI DSS for payment systems
   - ISO 27001 certification support

4. **User Experience**
   - Mobile admin app (iOS/Android)
   - Browser-based dashboard
   - Improved notification system

## Support & Resources

### Documentation
- **Installation Guide**: [docs/INSTALLATION.md](docs/INSTALLATION.md)
- **Usage Guide**: [docs/USAGE.md](docs/USAGE.md)
- **Security Overview**: [docs/SECURITY.md](docs/SECURITY.md)
- **Compliance Guide**: [docs/COMPLIANCE.md](docs/COMPLIANCE.md)

### Community
- **Forum**: https://forum.pegasus-admin.example.com
- **Documentation**: https://docs.pegasus-admin.example.com
- **GitHub**: https://github.com/your-org/pegasus-admin

### Support
- **Email**: support@pegasus-admin.example.com
- **Security**: security@pegasus-admin.example.com
- **Privacy**: privacy@pegasus-admin.example.com

## Legal & Ethical Notice

### ⚠️ IMPORTANT

This software is designed **exclusively** for legitimate remote administration with proper authorization:

✅ **Permitted Uses:**
- Corporate IT support with employee consent
- MSP services with client contracts
- Family/friend tech support with permission
- Educational institution IT support with student consent

❌ **Prohibited Uses:**
- Unauthorized access to computer systems
- Surveillance without explicit user consent
- Data theft or unauthorized exfiltration
- Circumventing security measures without authorization
- Any use that violates applicable laws or regulations

### Legal Requirements

1. **Written Authorization**: Obtain written permission before installation
2. **User Consent**: Users must explicitly agree via EULA
3. **Transparency**: Never hide the tool's presence or functionality
4. **Compliance**: Follow GDPR, CCPA, CFAA, and local laws

### Liability

The developers and contributors of this software disclaim all responsibility for misuse. Users assume full legal responsibility for their use of this software and must ensure compliance with all applicable laws in their jurisdiction.

## License

MIT License with additional usage restrictions. See [LICENSE](LICENSE) file.

---

**Version**: 1.0.0  
**Last Updated**: 2024-01-15  
**Maintained By**: Pegasus Development Team

For questions or concerns, please contact: admin@pegasus-admin.example.com
