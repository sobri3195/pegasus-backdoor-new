# Pegasus Remote Administration Tool

A secure, transparent, and ethical remote administration tool designed for legitimate IT support, managed service providers (MSPs), and family tech assistance.

## 🔒 Key Security Features

- **User Consent Required**: Explicit permission needed before any remote access
- **Multi-Factor Authentication**: 2FA/TOTP required for all administrator access
- **End-to-End Encryption**: TLS 1.3 + AES-256 for all communications
- **Complete Transparency**: System tray icon, real-time notifications, and full audit logs
- **Privacy Shield**: Automatically blurs sensitive applications during remote sessions
- **Easy Uninstall**: Standard removal through system package managers

## ✨ Features

### Transparency & Consent
- Active user consent required for all operations
- System tray icon showing connection status
- Real-time notifications for all administrator actions
- Easy uninstallation through standard system tools

### Security
- Multi-factor authentication (TOTP/SMS)
- TLS 1.3 encryption for all communications
- Automatic session timeout (15 minutes)
- Complete audit trail with cryptographic integrity

### Remote Administration
- **Remote Desktop**: Permission-based screen sharing with visible indicators
- **File Management**: Encrypted file transfer with size limits and antivirus scanning
- **System Monitoring**: CPU, RAM, disk usage dashboards
- **Process Management**: Safe restart of system services
- **Network Diagnostics**: Ping, traceroute, netstat for troubleshooting

### Privacy Protection
- Privacy Shield mode (auto-blur sensitive apps)
- Clipboard blocking during sessions
- Personal data detection and blocking
- Automatic cache cleanup after sessions

### Compliance
- GDPR and CCPA compliant
- Downloadable audit trails
- Automated compliance reporting
- Right to deletion support

## 🎯 Legitimate Use Cases

1. **Corporate IT Support**: Remote troubleshooting for employees
2. **Managed Service Providers**: 24/7 monitoring and maintenance
3. **Family Tech Support**: Help relatives with computer issues
4. **Educational Institutions**: IT support for students and staff

## 🚀 Quick Start

### Server Installation

```bash
cd server
pip install -r requirements.txt
python server.py --config config.yaml
```

### Agent Installation (Requires User Consent)

**Windows:**
```powershell
./pegasus-agent-installer.exe
```

**Linux:**
```bash
sudo apt install ./pegasus-agent_amd64.deb
```

**macOS:**
```bash
sudo installer -pkg pegasus-agent.pkg -target /
```

### Dashboard

```bash
cd dashboard
npm install
npm start
```

## 📋 Requirements

### Server
- Python 3.9+
- PostgreSQL 12+
- Redis 6+

### Agent
- **Windows**: Windows 10/11 (x64)
- **Linux**: Ubuntu 20.04+, CentOS 8+
- **macOS**: macOS 12+

### Dashboard
- Node.js 16+
- Electron 22+

## 🔐 Security Architecture

```
┌─────────────┐         TLS 1.3 + AES-256        ┌─────────────┐
│  Dashboard  │◄────────────────────────────────►│   Server    │
│  (Admin)    │      Multi-Factor Auth          │   (Python)  │
└─────────────┘                                  └──────┬──────┘
                                                        │
                                                        │ Encrypted
                                                        │ Connection
                                                        ▼
                                              ┌──────────────────┐
                                              │   Agent (Go)     │
                                              │  ┌────────────┐  │
                                              │  │ User Consent│  │
                                              │  │   Module   │  │
                                              │  └────────────┘  │
                                              │  System Tray Icon│
                                              └──────────────────┘
                                                  Client Machine
```

## 📚 Documentation

- [Installation Guide](docs/INSTALLATION.md)
- [Usage Guide](docs/USAGE.md)
- [Security Overview](docs/SECURITY.md)
- [Compliance Information](docs/COMPLIANCE.md)

## ⚖️ Legal & Ethics

This tool is designed **exclusively** for legitimate remote administration with proper authorization:

- ✅ Corporate IT support with employee consent
- ✅ MSP services with client contracts
- ✅ Family/friend tech support with permission
- ✅ Educational institution IT support
- ❌ Unauthorized access to systems
- ❌ Surveillance without consent
- ❌ Data theft or exfiltration

### Legal Requirements

1. **Written Authorization**: Always obtain written permission before installation
2. **User Consent**: Users must explicitly agree to monitoring/access
3. **Compliance**: Follow GDPR, CCPA, and local privacy laws
4. **Transparency**: Never hide the tool's presence or functionality

## 🛡️ Responsible Disclosure

If you discover a security vulnerability, please email: security@pegasus-admin.example.com

## 👨‍💻 Author

**Lettu Kes dr. Muhammad Sobri Maulana, S.Kom, CEH, OSCP, OSCE**

- 🐙 GitHub: [github.com/sobri3195](https://github.com/sobri3195)
- 📧 Email: muhammadsobrimaulana31@gmail.com
- 🌐 Website: [muhammadsobrimaulana.netlify.app](https://muhammadsobrimaulana.netlify.app)
- 🌐 Portfolio: [muhammad-sobri-maulana-kvr6a.sevalla.page](https://muhammad-sobri-maulana-kvr6a.sevalla.page/)

### 🔗 Social Media

- 📺 YouTube: [@muhammadsobrimaulana6013](https://www.youtube.com/@muhammadsobrimaulana6013)
- 🎵 TikTok: [@dr.sobri](https://www.tiktok.com/@dr.sobri)
- 💬 Telegram: [winlin_exploit](https://t.me/winlin_exploit)
- 💬 WhatsApp Group: [Join Group](https://chat.whatsapp.com/B8nwRZOBMo64GjTwdXV8Bl)

### 💰 Support & Donation

If you find this project useful, consider supporting the development:

- 💳 Lynk.id: [muhsobrimaulana](https://lynk.id/muhsobrimaulana)
- ☕ Trakteer: [g9mkave5gauns962u07t](https://trakteer.id/g9mkave5gauns962u07t)
- 🛒 Gumroad: [maulanasobri.gumroad.com](https://maulanasobri.gumroad.com/)
- 🎨 Karya Karsa: [muhammadsobrimaulana](https://karyakarsa.com/muhammadsobrimaulana)
- 💵 Nyawer: [MuhammadSobriMaulana](https://nyawer.co/MuhammadSobriMaulana)

## 📝 License

MIT License - See [LICENSE](LICENSE) file for details

## ⚠️ Disclaimer

This software is provided for legitimate remote administration purposes only. The developers are not responsible for misuse. Users must ensure compliance with all applicable laws and regulations in their jurisdiction.

## 🤝 Contributing

Contributions are welcome! Please read our [Contributing Guidelines](CONTRIBUTING.md) first.

## 📞 Support

- Documentation: https://docs.pegasus-admin.example.com
- Community Forum: https://forum.pegasus-admin.example.com
- Email: support@pegasus-admin.example.com

---

**Remember**: Always obtain explicit permission before installing or using this tool on any system.
