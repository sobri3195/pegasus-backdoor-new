// Pegasus Remote Administration Tool - Agent
// Transparent, consent-based remote administration agent

package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/pegasus/agent/consent"
	"github.com/pegasus/agent/encryption"
	"github.com/pegasus/agent/monitoring"
	"github.com/pegasus/agent/operations"
	"github.com/pegasus/agent/tray"
)

const (
	Version = "1.0.0"
	AppName = "Pegasus Remote Administration Agent"
)

type Config struct {
	ServerURL     string
	AgentID       string
	ConsentMode   bool
	TrayIcon      bool
	NotifyUser    bool
	EncryptionKey string
}

func main() {
	configPath := flag.String("config", "agent_config.yaml", "Path to configuration file")
	showVersion := flag.Bool("version", false, "Show version information")
	flag.Parse()

	if *showVersion {
		fmt.Printf("%s v%s\n", AppName, Version)
		os.Exit(0)
	}

	log.Printf("Starting %s v%s", AppName, Version)

	config, err := loadConfig(*configPath)
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	if err := ensureUserConsent(config); err != nil {
		log.Fatalf("User consent not obtained: %v", err)
		os.Exit(1)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if config.TrayIcon {
		go startSystemTray(ctx, config)
	}

	encryptionMgr := encryption.NewManager(config.EncryptionKey)

	monitor := monitoring.NewSystemMonitor(5 * time.Second)
	go monitor.Start(ctx)

	opsHandler := operations.NewHandler(config, encryptionMgr)

	agent := &Agent{
		config:     config,
		monitor:    monitor,
		operations: opsHandler,
		encryption: encryptionMgr,
	}

	if err := agent.Start(ctx); err != nil {
		log.Fatalf("Failed to start agent: %v", err)
	}

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	<-sigChan
	log.Println("Shutdown signal received, cleaning up...")

	cancel()
	agent.Stop()

	log.Println("Agent shutdown complete")
}

type Agent struct {
	config     *Config
	monitor    *monitoring.SystemMonitor
	operations *operations.Handler
	encryption *encryption.Manager
}

func (a *Agent) Start(ctx context.Context) error {
	log.Printf("Connecting to server: %s", a.config.ServerURL)

	if a.config.NotifyUser {
		notifyUser("Agent Started", "Pegasus administration agent is now active")
	}

	go a.heartbeat(ctx)

	return nil
}

func (a *Agent) Stop() {
	log.Println("Stopping agent...")

	if a.config.NotifyUser {
		notifyUser("Agent Stopped", "Pegasus administration agent has been stopped")
	}
}

func (a *Agent) heartbeat(ctx context.Context) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			log.Println("Heartbeat: Agent is alive")
		}
	}
}

func loadConfig(path string) (*Config, error) {
	config := &Config{
		ServerURL:   "wss://server.pegasus.example.com:8443",
		ConsentMode: true,
		TrayIcon:    true,
		NotifyUser:  true,
	}

	return config, nil
}

func ensureUserConsent(config *Config) error {
	if !config.ConsentMode {
		return nil
	}

	consentMgr := consent.NewManager()

	hasConsent, err := consentMgr.CheckConsent()
	if err != nil {
		return fmt.Errorf("failed to check consent: %w", err)
	}

	if hasConsent {
		log.Println("User consent already granted")
		return nil
	}

	log.Println("Requesting user consent...")

	granted, err := consentMgr.RequestConsent()
	if err != nil {
		return fmt.Errorf("failed to request consent: %w", err)
	}

	if !granted {
		return fmt.Errorf("user consent denied")
	}

	log.Println("User consent granted")
	return nil
}

func startSystemTray(ctx context.Context, config *Config) {
	trayMgr := tray.NewManager(config.ServerURL)
	trayMgr.Run(ctx)
}

func notifyUser(title, message string) {
	log.Printf("NOTIFICATION: %s - %s", title, message)
}
