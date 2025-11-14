# Pegasus Remote Administration Tool - Usage Guide

## Table of Contents
1. [Getting Started](#getting-started)
2. [Administrator Workflow](#administrator-workflow)
3. [User Experience](#user-experience)
4. [Common Tasks](#common-tasks)
5. [Best Practices](#best-practices)

## Getting Started

### First-Time Setup

#### For Administrators

1. **Login to Dashboard:**
   ```
   Launch Pegasus Admin Dashboard
   Enter username and password
   Complete MFA verification
   ```

2. **Set Up Your Profile:**
   - Navigate to Settings → Profile
   - Enable MFA (if not already enabled)
   - Generate backup codes
   - Configure notifications

3. **Review Connected Agents:**
   - Dashboard → Agents
   - View all agents with user consent
   - Check connection status

#### For End Users

1. **Installation:**
   - Run installer provided by IT
   - Read and accept EULA
   - Type "I AGREE" to confirm

2. **Verify Installation:**
   - Look for system tray icon
   - Click icon to view status
   - Check for "Connected" status

3. **Understand Your Rights:**
   - View notifications for all admin actions
   - Access audit logs anytime
   - Can revoke consent at any time

## Administrator Workflow

### Connecting to an Agent

1. **Select Agent:**
   - Dashboard → Agents list
   - Filter by name, location, or status
   - Click on agent to view details

2. **Verify User Consent:**
   - Check consent status indicator
   - Review consent timestamp
   - Ensure consent is current

3. **Request Remote Access:**
   ```
   Click "Request Access"
   Enter reason for access
   Select duration (max 4 hours)
   Submit request
   ```

4. **Wait for User Approval:**
   - User receives notification
   - User can approve or deny
   - Automatic denial after 2 minutes if no response

5. **Begin Session:**
   - Session starts upon approval
   - User sees active session indicator
   - All actions are logged

### Remote Desktop

**Initiate Remote Desktop:**
```
Agent Details → Remote Desktop
Enter justification
Request control
```

**During Session:**
- User sees your cursor with "ADMIN" label
- Privacy Shield auto-blurs sensitive apps
- User can see all your actions
- Session recorded in audit log

**Best Practices:**
- Announce what you're doing via chat
- Minimize time in sensitive areas
- Close session when done
- Document actions in ticket system

### File Management

**Upload File to Agent:**
```
Agent Details → Files
Navigate to allowed directory
Click "Upload"
Select file (max 100MB)
Confirm action
```

**Download File from Agent:**
```
Agent Details → Files
Browse to file location
Right-click → Download
User receives notification
File downloaded encrypted
```

**Security Notes:**
- Files scanned with antivirus automatically
- Only allowed directories accessible
- User notified of all file operations
- Complete audit trail maintained

### System Monitoring

**View System Metrics:**
```
Agent Details → Monitoring
View CPU, RAM, Disk usage
Historical graphs available
Set alert thresholds
```

**Available Metrics:**
- CPU usage (per core and total)
- Memory usage and available
- Disk usage per partition
- Network throughput
- Process list (non-sensitive)

**Setting Alerts:**
```
Monitoring → Configure Alerts
Set threshold (e.g., CPU > 90%)
Choose notification method
Save configuration
```

### Command Execution

**Execute Safe Command:**
```
Agent Details → Console
Select from whitelist:
  - systemctl restart [service]
  - ping [host]
  - traceroute [host]
  - netstat
  - ipconfig/ifconfig
Enter command
User receives notification
View output in real-time
```

**Restrictions:**
- Only whitelisted commands allowed
- Dangerous commands blocked
- All commands logged
- User can see what's being executed

## User Experience

### For End Users

#### System Tray Icon

**Icon States:**
- 🟢 Green: Agent running, not connected
- 🔵 Blue: Administrator connected
- 🟡 Yellow: Connection issue
- 🔴 Red: Error state

**Right-Click Menu:**
```
Pegasus Agent
├── Status: Connected
├── Last Activity: 2 minutes ago
├── View Logs
├── View Consent
├── Settings
├── Revoke Consent
└── Exit
```

#### Notifications

**Connection Notification:**
```
╔══════════════════════════════════════╗
║  Pegasus Admin Connected             ║
╠══════════════════════════════════════╣
║  Administrator: john.doe@it.com      ║
║  Reason: Troubleshoot printer issue  ║
║  Time: 2024-01-15 14:30              ║
║                                      ║
║  [View Details] [Disconnect]         ║
╚══════════════════════════════════════╝
```

**File Transfer Notification:**
```
╔══════════════════════════════════════╗
║  File Upload Requested               ║
╠══════════════════════════════════════╣
║  File: drivers/printer_driver.exe    ║
║  Size: 12.4 MB                       ║
║  Scanned: ✓ No threats detected      ║
║                                      ║
║  [Allow] [Deny]                      ║
╚══════════════════════════════════════╝
```

**Command Execution Notification:**
```
╔══════════════════════════════════════╗
║  Command Execution                   ║
╠══════════════════════════════════════╣
║  Command: systemctl restart cups     ║
║  Purpose: Restart print service      ║
║                                      ║
║  This is a safe operation            ║
║  [OK]                                ║
╚══════════════════════════════════════╝
```

#### Viewing Audit Logs

**Access Your Logs:**
```
System Tray → View Logs

Shows:
- All administrator connections
- Files accessed or transferred
- Commands executed
- Configuration changes
- Session duration
```

**Export Logs:**
```
Logs Window → Export
Choose format: PDF, CSV, JSON
Date range: Last 30 days
Download to your computer
```

#### Revoking Consent

**Temporary Disconnect:**
```
System Tray → Disconnect Current Session
Administrator disconnected immediately
Service remains installed
```

**Permanent Removal:**
```
System Tray → Revoke Consent
Confirm action
Agent stops automatically
Uninstaller launched
All data cleaned up
```

## Common Tasks

### Task 1: Remote Printer Troubleshooting

**Scenario:** User can't print, needs help.

**Steps:**
1. User calls IT helpdesk
2. Admin logs into dashboard
3. Locates user's agent
4. Requests remote desktop access
5. User approves request
6. Admin views printer settings
7. Restarts print spooler via console:
   ```
   systemctl restart cups
   ```
8. Tests printing
9. Closes session
10. Documents resolution in ticket

**User Sees:**
- Notification of connection
- Admin cursor on screen (with label)
- Notification of command execution
- Notification when admin disconnects
- Complete audit trail in logs

### Task 2: Software Installation

**Scenario:** Install approved business software.

**Steps:**
1. Admin uploads installer:
   ```
   Agent → Files → Upload
   Select: business_app_installer.msi
   Destination: C:\Temp\
   ```
2. User receives notification:
   ```
   File upload requested
   File: business_app_installer.msi (45 MB)
   Antivirus: ✓ Clean
   [Approve] [Deny]
   ```
3. User approves
4. Admin requests remote desktop
5. Admin runs installer
6. User watches installation
7. Admin verifies installation
8. Session closed

### Task 3: System Performance Monitoring

**Scenario:** Monitor server performance 24/7.

**Steps:**
1. Admin navigates to Monitoring dashboard
2. Selects target servers
3. Configures alerts:
   ```
   CPU > 90% for 5 minutes → Alert
   Disk > 85% → Warning
   Memory > 90% → Alert
   Service down → Critical
   ```
4. System monitors automatically
5. Alerts sent when thresholds exceeded
6. Admin investigates and resolves
7. Users see minimal impact

### Task 4: Backup Automation

**Scenario:** Schedule nightly backups of user documents.

**Steps:**
1. Admin configures backup policy:
   ```yaml
   backup:
     enabled: true
     source: "~/Documents"
     destination: "backup_server"
     schedule: "0 2 * * *"
     encryption: "AES256"
     retention: 30
   ```
2. User receives one-time notification
3. Backups run automatically at 2 AM
4. User can view backup status
5. Restore available if needed

### Task 5: Security Incident Response

**Scenario:** Suspicious activity detected.

**Steps:**
1. Security alert triggered
2. Admin reviews audit logs
3. Identifies compromised account
4. Immediate actions:
   ```
   Agent → Emergency Actions
   ├── Lock Screen
   ├── Disconnect Network
   ├── Kill Suspicious Processes
   └── Initiate Full Scan
   ```
5. User notified of security action
6. Forensics collected
7. System cleaned
8. User password reset
9. Incident documented

## Best Practices

### For Administrators

**Security:**
- Always use MFA
- Log out when done
- Don't share credentials
- Use strong passwords
- Regular password rotation

**Privacy:**
- Access only necessary systems
- Minimize session duration
- Close sensitive windows
- Use Privacy Shield
- Document justification

**Communication:**
- Inform users before connecting
- Explain what you're doing
- Be professional
- Respond to user questions
- Follow up after resolution

**Documentation:**
- Log all activities
- Update tickets
- Note unusual findings
- Document resolutions
- Share knowledge with team

### For End Users

**Awareness:**
- Understand what the agent does
- Read notifications
- Review audit logs periodically
- Report suspicious activity
- Know your rights

**Cooperation:**
- Respond to access requests promptly
- Don't interfere during support
- Close sensitive apps before granting access
- Provide accurate information
- Give feedback on service

**Security:**
- Don't disable the agent without approval
- Report any unusual behavior
- Keep agent updated
- Use strong password for your account
- Enable MFA if available

## Troubleshooting

### Agent Not Connecting

**User Side:**
1. Check internet connection
2. Verify agent is running (system tray icon)
3. Restart agent service
4. Check firewall settings
5. Contact IT if problem persists

**Admin Side:**
1. Verify agent status in dashboard
2. Check server connectivity
3. Review agent logs
4. Verify SSL certificates
5. Check for expired credentials

### Access Request Denied

**Possible Reasons:**
- User clicked "Deny"
- Request timed out (2 minutes)
- User not at computer
- Agent offline
- Insufficient permissions

**Resolution:**
- Contact user directly
- Verify agent status
- Check permissions
- Retry request
- Escalate if needed

### File Transfer Failed

**Causes:**
- File too large (>100MB)
- Path not allowed
- Antivirus detected threat
- Network issue
- Insufficient disk space

**Solutions:**
- Check file size
- Use allowed directory
- Scan file locally first
- Verify network connectivity
- Check disk space

## Support

**For Administrators:**
- Documentation: https://docs.pegasus-admin.example.com
- Admin Portal: https://admin.pegasus.example.com
- Support Email: admin-support@pegasus-admin.example.com
- Phone: 1-800-PEG-ADMIN

**For End Users:**
- User Guide: https://help.pegasus-admin.example.com
- FAQs: https://help.pegasus-admin.example.com/faq
- Support Email: user-support@pegasus-admin.example.com
- IT Helpdesk: [Your internal number]

## Appendix

### Keyboard Shortcuts (Dashboard)

- `Ctrl+R` - Refresh agent list
- `Ctrl+F` - Find agent
- `Ctrl+L` - View logs
- `Ctrl+D` - Disconnect session
- `Ctrl+Q` - Quit application

### Status Codes

- `200` - Agent connected and healthy
- `404` - Agent not found
- `403` - User denied access
- `408` - Request timeout
- `500` - Server error

### Support Ticket Template

```
Subject: [Issue Type] - [Brief Description]

User Information:
- Name: 
- Email:
- Department:
- Agent ID:

Issue Description:
[Detailed description]

Steps to Reproduce:
1.
2.
3.

Expected Behavior:
[What should happen]

Actual Behavior:
[What actually happened]

Screenshots:
[Attach if applicable]

Urgency: [Low/Medium/High/Critical]
```
