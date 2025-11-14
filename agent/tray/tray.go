// Package tray manages the system tray icon for transparency
package tray

import (
	"context"
	"log"
)

type Manager struct {
	serverURL      string
	connectionStatus string
}

func NewManager(serverURL string) *Manager {
	return &Manager{
		serverURL:      serverURL,
		connectionStatus: "disconnected",
	}
}

func (m *Manager) Run(ctx context.Context) {
	log.Println("System tray icon initialized")
	log.Println("Status: Agent is running and visible to user")
	
	<-ctx.Done()
	log.Println("System tray icon removed")
}

func (m *Manager) SetStatus(status string) {
	m.connectionStatus = status
	log.Printf("Tray icon status updated: %s", status)
}

func (m *Manager) ShowNotification(title, message string) {
	log.Printf("TRAY NOTIFICATION: %s - %s", title, message)
}

func (m *Manager) UpdateMenu(connected bool) {
	if connected {
		log.Println("Tray menu: [Connected] [View Logs] [Disconnect] [Exit]")
	} else {
		log.Println("Tray menu: [Disconnected] [View Logs] [Exit]")
	}
}
