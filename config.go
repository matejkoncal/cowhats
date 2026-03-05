package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type appConfig struct {
	WorkingDir         string
	AppHome            string
	WhatsmeowDSN       string
	CopilotModel       string
	CopilotWaitTimeout time.Duration
}

func loadAppConfig() (appConfig, error) {
	workingDir, err := os.Getwd()
	if err != nil {
		return appConfig{}, fmt.Errorf("get working directory: %w", err)
	}

	appHome, err := resolveAppHome()
	if err != nil {
		return appConfig{}, err
	}

	if err := os.MkdirAll(appHome, 0o700); err != nil {
		return appConfig{}, fmt.Errorf("create app home dir %q: %w", appHome, err)
	}

	dbPath := filepath.Join(appHome, "whatsmeow.db")

	return appConfig{
		WorkingDir:         workingDir,
		AppHome:            appHome,
		WhatsmeowDSN:       fmt.Sprintf("file:%s?_foreign_keys=on", dbPath),
		CopilotModel:       envOrDefault("COPILOT_MODEL", defaultModel),
		CopilotWaitTimeout: copilotWaitTimeoutFromEnv(),
	}, nil
}

func resolveAppHome() (string, error) {
	if custom := strings.TrimSpace(os.Getenv("COWHATS_HOME")); custom != "" {
		return custom, nil
	}

	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve home directory: %w", err)
	}

	return filepath.Join(homeDir, defaultAppHomeDirName), nil
}

func envOrDefault(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

func copilotWaitTimeoutFromEnv() time.Duration {
	raw := strings.TrimSpace(os.Getenv("COPILOT_WAIT_TIMEOUT"))
	if raw == "" {
		return defaultCopilotWaitTimeout
	}

	parsed, err := time.ParseDuration(raw)
	if err != nil || parsed <= 0 {
		log.Printf("invalid COPILOT_WAIT_TIMEOUT=%q, using default %s", raw, defaultCopilotWaitTimeout)
		return defaultCopilotWaitTimeout
	}

	return parsed
}
