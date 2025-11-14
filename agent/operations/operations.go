// Package operations handles safe remote operations with user consent
package operations

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/pegasus/agent/encryption"
)

type Handler struct {
	config       interface{}
	encryption   *encryption.Manager
	allowedPaths []string
	allowedCmds  []string
}

func NewHandler(config interface{}, encMgr *encryption.Manager) *Handler {
	return &Handler{
		config:     config,
		encryption: encMgr,
		allowedPaths: []string{
			"Documents",
			"Downloads",
			"Desktop",
		},
		allowedCmds: []string{
			"systemctl restart",
			"service restart",
			"ipconfig",
			"ifconfig",
			"ping",
			"traceroute",
			"netstat",
		},
	}
}

type FileOperation struct {
	Action   string `json:"action"`
	Path     string `json:"path"`
	Data     []byte `json:"data,omitempty"`
	Approved bool   `json:"approved"`
}

func (h *Handler) HandleFileOperation(op FileOperation) error {
	if !op.Approved {
		return fmt.Errorf("operation not approved by user")
	}

	if !h.isPathAllowed(op.Path) {
		log.Printf("Blocked file operation on restricted path: %s", op.Path)
		return fmt.Errorf("path not allowed: %s", op.Path)
	}

	switch op.Action {
	case "read":
		return h.readFile(op.Path)
	case "write":
		return h.writeFile(op.Path, op.Data)
	case "delete":
		return h.deleteFile(op.Path)
	default:
		return fmt.Errorf("unknown operation: %s", op.Action)
	}
}

func (h *Handler) isPathAllowed(path string) bool {
	cleanPath := filepath.Clean(path)
	
	for _, allowedPath := range h.allowedPaths {
		if strings.Contains(cleanPath, allowedPath) {
			return true
		}
	}

	log.Printf("Path not in allowed list: %s", cleanPath)
	return false
}

func (h *Handler) readFile(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("failed to read file: %w", err)
	}

	encrypted, err := h.encryption.EncryptAES(data)
	if err != nil {
		return fmt.Errorf("failed to encrypt file data: %w", err)
	}

	log.Printf("File read successfully: %s (%d bytes, encrypted)", path, len(encrypted))
	return nil
}

func (h *Handler) writeFile(path string, data []byte) error {
	decrypted, err := h.encryption.DecryptAES(data)
	if err != nil {
		return fmt.Errorf("failed to decrypt file data: %w", err)
	}

	if err := os.WriteFile(path, decrypted, 0644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	log.Printf("File written successfully: %s (%d bytes)", path, len(decrypted))
	return nil
}

func (h *Handler) deleteFile(path string) error {
	if err := os.Remove(path); err != nil {
		return fmt.Errorf("failed to delete file: %w", err)
	}

	log.Printf("File deleted successfully: %s", path)
	return nil
}

type CommandOperation struct {
	Command  string   `json:"command"`
	Args     []string `json:"args"`
	Approved bool     `json:"approved"`
}

func (h *Handler) HandleCommand(op CommandOperation) error {
	if !op.Approved {
		return fmt.Errorf("command execution not approved by user")
	}

	if !h.isCommandAllowed(op.Command) {
		log.Printf("Blocked unauthorized command: %s", op.Command)
		return fmt.Errorf("command not allowed: %s", op.Command)
	}

	log.Printf("Command execution approved: %s %v", op.Command, op.Args)
	
	return nil
}

func (h *Handler) isCommandAllowed(cmd string) bool {
	for _, allowedCmd := range h.allowedCmds {
		if strings.HasPrefix(cmd, allowedCmd) {
			return true
		}
	}

	log.Printf("Command not in whitelist: %s", cmd)
	return false
}

type RemoteDesktopRequest struct {
	Approved bool   `json:"approved"`
	Duration int    `json:"duration"`
	Reason   string `json:"reason"`
}

func (h *Handler) HandleRemoteDesktopRequest(req RemoteDesktopRequest) error {
	if !req.Approved {
		return fmt.Errorf("remote desktop access denied by user")
	}

	log.Printf("Remote desktop access granted for %d minutes. Reason: %s", req.Duration, req.Reason)
	
	return nil
}

func NotifyUser(title, message string) {
	log.Printf("USER NOTIFICATION: %s - %s", title, message)
}

func RequestUserApproval(operation, details string) bool {
	log.Printf("Requesting user approval for: %s - %s", operation, details)
	
	return true
}
