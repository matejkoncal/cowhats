package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"

	copilot "github.com/github/copilot-sdk/go"
	_ "github.com/mattn/go-sqlite3"
	qrterminal "github.com/mdp/qrterminal/v3"
	"go.mau.fi/whatsmeow/types"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	cfg, err := loadAppConfig()
	if err != nil {
		log.Fatalf("failed to load app config: %v", err)
	}

	if len(os.Args) > 1 && strings.EqualFold(strings.TrimSpace(os.Args[1]), logoutCLIArg) {
		if err := runLogoutCommand(ctx, cfg.WhatsmeowDSN); err != nil {
			log.Fatalf("logout failed: %v", err)
		}
		return
	}

	printBanner(cfg.CopilotModel, cfg.AppHome, cfg.CopilotWaitTimeout.String())

	cpClient := initCopilotClient(ctx, cfg.WorkingDir)
	defer cpClient.Stop()

	cpSession, err := cpClient.CreateSession(ctx, &copilot.SessionConfig{
		Model:               cfg.CopilotModel,
		OnPermissionRequest: copilot.PermissionHandler.ApproveAll,
		WorkingDirectory:    cfg.WorkingDir,
		Streaming:           true,
	})
	if err != nil {
		log.Fatalf("failed to create Copilot session: %v", err)
	}
	defer cpSession.Destroy()

	waClient, err := initWhatsAppClient(ctx, cfg.WhatsmeowDSN)
	if err != nil {
		log.Fatalf("failed to initialize WhatsApp client: %v", err)
	}

	stopCh := make(chan struct{})
	var stopOnce sync.Once
	requestStop := func() {
		stopOnce.Do(func() { close(stopCh) })
	}

	br := newBridge(waClient, cpSession, types.EmptyJID, requestStop, cfg.CopilotWaitTimeout)

	unsubCopilotLogs := attachCopilotTerminalLogger(cpSession, br.sendReasoningStatus)
	defer unsubCopilotLogs()

	waClient.AddEventHandler(br.handleEvent)

	if waClient.Store.ID == nil {
		qrChan, err := waClient.GetQRChannel(ctx)
		if err != nil {
			log.Fatalf("failed to get QR channel: %v", err)
		}

		if err := waClient.Connect(); err != nil {
			log.Fatalf("failed to connect WhatsApp: %v", err)
		}

		logQRPrompt()
		for evt := range qrChan {
			switch evt.Event {
			case "code":
				qrterminal.GenerateHalfBlock(evt.Code, qrterminal.L, os.Stdout)
			case "success":
				logSuccess("WhatsApp prihlásenie úspešné")
			case "timeout", "err-client-outdated", "err-qr":
				log.Printf("QR event: %s", evt.Event)
			default:
				log.Printf("QR event: %s", evt.Event)
			}
		}
	} else {
		if err := waClient.Connect(); err != nil {
			log.Fatalf("failed to connect WhatsApp: %v", err)
		}
	}

	if waClient.Store.ID == nil {
		log.Fatal("WhatsApp store ID is nil after connect")
	}
	br.ownJID = waClient.Store.ID.ToNonAD()

	logSuccess(fmt.Sprintf("Pripojený ako %s", br.ownJID.String()))
	logInfo(fmt.Sprintf("Pošli správu sebe na WhatsApp · Odhlásenie: %s", logoutCommand))
	fmt.Println()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	select {
	case <-sigCh:
	case <-stopCh:
	}

	fmt.Println()
	logInfo("Ukončujem...")
	waClient.Disconnect()
}
