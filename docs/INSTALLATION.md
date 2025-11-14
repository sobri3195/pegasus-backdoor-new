# Pegasus Remote Administration Tool - Installation Guide

## Table of Contents
1. [System Requirements](#system-requirements)
2. [Server Installation](#server-installation)
3. [Agent Installation](#agent-installation)
4. [Dashboard Installation](#dashboard-installation)
5. [Configuration](#configuration)
6. [Security Setup](#security-setup)

## System Requirements

### Server Requirements
- **Operating System**: Ubuntu 20.04+ / CentOS 8+ / Debian 11+
- **CPU**: 4+ cores
- **RAM**: 8GB minimum, 16GB recommended
- **Storage**: 50GB minimum
- **Network**: Static IP address, ports 8443 (HTTPS), 9090 (Prometheus)
- **Dependencies**:
  - Python 3.9+
  - PostgreSQL 12+
  - Redis 6+
  - OpenSSL 1.1.1+

### Agent Requirements

**Windows:**
- Windows 10 (64-bit) or newer
- 2GB RAM minimum
- .NET Framework 4.8+
- Administrator privileges for installation

**Linux:**
- Ubuntu 20.04+ / CentOS 8+ / Debian 11+
- 1GB RAM minimum
- Root privileges for installation

**macOS:**
- macOS 12 (Monterey) or newer
- 2GB RAM minimum
- Administrator privileges for installation

### Dashboard Requirements
- Node.js 16+ and npm 8+
- Electron-compatible OS (Windows 10+, macOS 10.13+, Ubuntu 18.04+)
- 4GB RAM minimum
- Display resolution: 1280x720 minimum

## Server Installation

### 1. Install System Dependencies

**Ubuntu/Debian:**
```bash
sudo apt update
sudo apt install -y python3.9 python3-pip postgresql redis-server \
  libpq-dev build-essential libssl-dev
```

**CentOS/RHEL:**
```bash
sudo yum install -y python39 python39-pip postgresql-server redis \
  postgresql-devel gcc openssl-devel
```

### 2. Create Database

```bash
# Switch to postgres user
sudo -u postgres psql

# Create database and user
CREATE DATABASE pegasus_admin;
CREATE USER pegasus WITH ENCRYPTED PASSWORD 'your_secure_password';
GRANT ALL PRIVILEGES ON DATABASE pegasus_admin TO pegasus;
\q
```

### 3. Configure Redis

```bash
# Edit Redis configuration
sudo nano /etc/redis/redis.conf

# Set password
requirepass your_redis_password

# Restart Redis
sudo systemctl restart redis
sudo systemctl enable redis
```

### 4. Install Server

```bash
# Clone repository
git clone https://github.com/your-org/pegasus-admin.git
cd pegasus-admin/server

# Create virtual environment
python3 -m venv venv
source venv/bin/activate

# Install dependencies
pip install -r requirements.txt

# Set environment variables
cp .env.example .env
nano .env
```

Edit `.env`:
```env
DB_PASSWORD=your_secure_password
REDIS_PASSWORD=your_redis_password
SMTP_USER=your_smtp_user
SMTP_PASSWORD=your_smtp_password
JWT_SECRET=generate_secure_random_string_here
```

### 5. Generate SSL Certificates

```bash
# Create certificates directory
mkdir -p certs

# Generate self-signed certificate (for testing)
openssl req -x509 -newkey rsa:4096 -nodes \
  -keyout certs/server.key \
  -out certs/server.crt \
  -days 365 \
  -subj "/CN=server.pegasus.example.com"

# For production, use Let's Encrypt
sudo apt install certbot
sudo certbot certonly --standalone -d server.pegasus.example.com
```

### 6. Initialize Database

```bash
# Run migrations
alembic upgrade head

# Create admin user
python scripts/create_admin.py
```

### 7. Start Server

```bash
# Using systemd (recommended for production)
sudo cp scripts/pegasus-server.service /etc/systemd/system/
sudo systemctl start pegasus-server
sudo systemctl enable pegasus-server

# Or run directly (for testing)
python server.py
```

### 8. Verify Installation

```bash
curl -k https://localhost:8443/health
# Should return: {"status": "healthy", ...}
```

## Agent Installation

### Important: User Consent Required

⚠️ **Legal Requirement**: Before installing the agent, you MUST:
1. Inform the user about the software's purpose
2. Obtain explicit written consent
3. Provide access to the EULA and privacy policy
4. Ensure the user understands their rights

### Windows Installation

1. **Download the installer**:
   ```powershell
   # Download from your distribution server
   Invoke-WebRequest -Uri "https://download.pegasus.example.com/agent/windows/pegasus-agent-setup.exe" `
     -OutFile "pegasus-agent-setup.exe"
   ```

2. **Run installer** (requires Administrator):
   ```powershell
   .\pegasus-agent-setup.exe
   ```

3. **Accept EULA**:
   - The installer will display the End User License Agreement
   - User must type "I AGREE" to proceed
   - Installation will create a system tray icon

4. **Configure connection**:
   - Edit: `C:\Program Files\Pegasus\agent_config.yaml`
   - Set server URL and authentication details

5. **Verify installation**:
   - Check system tray for Pegasus icon
   - View logs: `C:\Program Files\Pegasus\logs\`

### Linux Installation

1. **Download package**:
   ```bash
   wget https://download.pegasus.example.com/agent/linux/pegasus-agent_amd64.deb
   # or for RPM-based systems:
   wget https://download.pegasus.example.com/agent/linux/pegasus-agent-1.0-1.x86_64.rpm
   ```

2. **Install package**:
   ```bash
   # Debian/Ubuntu
   sudo dpkg -i pegasus-agent_amd64.deb
   sudo apt-get install -f
   
   # CentOS/RHEL
   sudo rpm -i pegasus-agent-1.0-1.x86_64.rpm
   ```

3. **Accept EULA**:
   ```bash
   sudo pegasus-agent --accept-eula
   ```

4. **Configure**:
   ```bash
   sudo nano /etc/pegasus/agent_config.yaml
   ```

5. **Start service**:
   ```bash
   sudo systemctl start pegasus-agent
   sudo systemctl enable pegasus-agent
   ```

### macOS Installation

1. **Download installer**:
   ```bash
   curl -O https://download.pegasus.example.com/agent/macos/pegasus-agent.pkg
   ```

2. **Install** (requires Administrator):
   ```bash
   sudo installer -pkg pegasus-agent.pkg -target /
   ```

3. **Accept EULA**:
   - Launch System Preferences → Pegasus Agent
   - Read and accept the EULA

4. **Grant permissions**:
   - System Preferences → Security & Privacy
   - Allow Pegasus Agent to run

### Agent Configuration

Edit `agent_config.yaml`:

```yaml
server:
  url: "wss://server.pegasus.example.com:8443"
  verify_ssl: true

agent:
  id: "unique-agent-identifier"
  name: "Office-PC-01"
  
consent:
  required: true
  notification_enabled: true

security:
  encryption_enabled: true
  tls_version: "1.3"

monitoring:
  interval: 30
  metrics_enabled: true

privacy:
  auto_blur: true
  clipboard_block: true
```

## Dashboard Installation

### 1. Install Node.js

**Windows:**
- Download from https://nodejs.org/
- Run installer

**Linux:**
```bash
curl -fsSL https://deb.nodesource.com/setup_18.x | sudo -E bash -
sudo apt-get install -y nodejs
```

**macOS:**
```bash
brew install node
```

### 2. Install Dashboard

```bash
cd pegasus-admin/dashboard
npm install
```

### 3. Configure

Create `config.json`:
```json
{
  "serverUrl": "https://server.pegasus.example.com:8443",
  "apiVersion": "v1",
  "auth": {
    "mfaRequired": true
  }
}
```

### 4. Build and Run

```bash
# Development mode
npm run dev

# Production build
npm run build

# Start production
npm start
```

## Configuration

### Server Configuration

Edit `server/config.yaml`:

```yaml
server:
  host: "0.0.0.0"
  port: 8443
  workers: 4

security:
  tls_version: "TLSv1.3"
  mfa_required: true
  session_timeout: 900

database:
  host: "localhost"
  port: 5432
  name: "pegasus_admin"
  user: "pegasus"
  password: "${DB_PASSWORD}"

audit:
  enabled: true
  retention_days: 365

compliance:
  gdpr_enabled: true
  ccpa_enabled: true
```

## Security Setup

### 1. Generate Secure Keys

```bash
# Generate JWT secret
openssl rand -hex 32

# Generate encryption keys
openssl rand -base64 32
```

### 2. Configure Firewall

```bash
# Allow only necessary ports
sudo ufw allow 8443/tcp
sudo ufw allow 9090/tcp
sudo ufw enable
```

### 3. Set Up Multi-Factor Authentication

```python
# Create admin with MFA
python scripts/create_admin.py --username admin --email admin@example.com --mfa-required
```

### 4. Configure Rate Limiting

Edit `config.yaml`:
```yaml
security:
  rate_limit_enabled: true
  max_requests_per_minute: 60
```

### 5. Enable Audit Logging

```yaml
audit:
  enabled: true
  log_level: "INFO"
  integrity_check: true
```

## Post-Installation

### 1. Test Installation

```bash
# Test server
curl -k https://localhost:8443/health

# Test authentication
curl -k -X POST https://localhost:8443/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username": "admin", "password": "your_password"}'
```

### 2. Monitor Logs

```bash
# Server logs
tail -f /var/log/pegasus/server.log

# Agent logs (Linux)
tail -f /var/log/pegasus/agent.log

# Agent logs (Windows)
Get-Content "C:\Program Files\Pegasus\logs\agent.log" -Wait
```

### 3. Backup Configuration

```bash
# Backup server configuration
tar -czf pegasus-backup-$(date +%Y%m%d).tar.gz \
  server/config.yaml \
  server/.env \
  server/certs/
```

## Troubleshooting

### Server won't start
- Check PostgreSQL is running: `sudo systemctl status postgresql`
- Check Redis is running: `sudo systemctl status redis`
- Verify SSL certificates exist: `ls -l server/certs/`
- Check logs: `tail -f logs/server.log`

### Agent can't connect
- Verify server URL in agent config
- Check firewall allows port 8443
- Verify SSL certificate is valid
- Check agent logs

### Dashboard connection failed
- Verify server URL in dashboard config
- Check browser console for errors
- Ensure valid authentication token

## Next Steps

- Read [Usage Guide](USAGE.md)
- Review [Security Overview](SECURITY.md)
- Understand [Compliance Requirements](COMPLIANCE.md)

## Support

- Documentation: https://docs.pegasus-admin.example.com
- Community Forum: https://forum.pegasus-admin.example.com
- Email: support@pegasus-admin.example.com
