// Package consent handles user consent and transparency requirements
package consent

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

type ConsentRecord struct {
	Granted   bool      `json:"granted"`
	Timestamp time.Time `json:"timestamp"`
	Version   string    `json:"version"`
	IPAddress string    `json:"ip_address,omitempty"`
	Username  string    `json:"username,omitempty"`
}

type Manager struct {
	consentFile string
}

func NewManager() *Manager {
	homeDir, _ := os.UserHomeDir()
	consentDir := filepath.Join(homeDir, ".pegasus")
	os.MkdirAll(consentDir, 0700)

	return &Manager{
		consentFile: filepath.Join(consentDir, "consent.json"),
	}
}

func (m *Manager) CheckConsent() (bool, error) {
	data, err := os.ReadFile(m.consentFile)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, fmt.Errorf("failed to read consent file: %w", err)
	}

	var record ConsentRecord
	if err := json.Unmarshal(data, &record); err != nil {
		return false, fmt.Errorf("failed to parse consent file: %w", err)
	}

	return record.Granted, nil
}

func (m *Manager) RequestConsent() (bool, error) {
	eula := `
╔══════════════════════════════════════════════════════════════════════════╗
║                 PEGASUS REMOTE ADMINISTRATION TOOL                       ║
║                    END USER LICENSE AGREEMENT                            ║
╚══════════════════════════════════════════════════════════════════════════╝

IMPORTANT: Please read this agreement carefully before proceeding.

This software enables authorized administrators to remotely access and manage
this computer. By agreeing to this license, you consent to:

✓ Remote desktop access with your permission
✓ System monitoring (CPU, RAM, disk usage)
✓ File transfers with explicit approval
✓ Execution of system commands for troubleshooting
✓ Network diagnostics

TRANSPARENCY GUARANTEES:
✓ System tray icon will always be visible when agent is running
✓ Real-time notifications for all administrator actions
✓ Complete audit log of all activities
✓ You can view logs at any time
✓ You can uninstall this software at any time

PRIVACY PROTECTION:
✓ End-to-end encryption (TLS 1.3 + AES-256)
✓ Privacy Shield automatically blurs sensitive applications
✓ Personal data detection and blocking
✓ Clipboard blocking during remote sessions
✓ Automatic cleanup after sessions

YOUR RIGHTS:
✓ View all administrator activities in real-time
✓ Deny specific operations
✓ Access complete audit logs
✓ Request data deletion (GDPR/CCPA)
✓ Uninstall at any time without restrictions

SECURITY:
✓ Multi-factor authentication required for administrators
✓ Session timeout after 15 minutes of inactivity
✓ All communications encrypted

For more information, visit: https://docs.pegasus-admin.example.com

By typing "I AGREE" below, you acknowledge that you have read and understood
this agreement and consent to the installation and operation of this software.
`

	fmt.Println(eula)
	fmt.Print("\nDo you agree to these terms? Type 'I AGREE' to continue: ")

	var response string
	fmt.Scanln(&response)

	granted := response == "I AGREE"

	record := ConsentRecord{
		Granted:   granted,
		Timestamp: time.Now(),
		Version:   "1.0.0",
		Username:  os.Getenv("USER"),
	}

	if err := m.SaveConsent(record); err != nil {
		return false, fmt.Errorf("failed to save consent: %w", err)
	}

	if granted {
		fmt.Println("\n✓ Thank you! Installation will now proceed.")
		fmt.Println("✓ A system tray icon will appear to indicate the agent is running.")
		fmt.Println("✓ You will receive notifications for all administrator actions.")
	} else {
		fmt.Println("\n✗ Installation cancelled. You did not agree to the terms.")
	}

	return granted, nil
}

func (m *Manager) SaveConsent(record ConsentRecord) error {
	data, err := json.MarshalIndent(record, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal consent record: %w", err)
	}

	if err := os.WriteFile(m.consentFile, data, 0600); err != nil {
		return fmt.Errorf("failed to write consent file: %w", err)
	}

	return nil
}

func (m *Manager) RevokeConsent() error {
	record := ConsentRecord{
		Granted:   false,
		Timestamp: time.Now(),
		Version:   "1.0.0",
	}

	return m.SaveConsent(record)
}

func (m *Manager) GetConsentRecord() (*ConsentRecord, error) {
	data, err := os.ReadFile(m.consentFile)
	if err != nil {
		return nil, fmt.Errorf("failed to read consent file: %w", err)
	}

	var record ConsentRecord
	if err := json.Unmarshal(data, &record); err != nil {
		return nil, fmt.Errorf("failed to parse consent file: %w", err)
	}

	return &record, nil
}
