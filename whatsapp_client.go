package main

import (
	"context"
	"fmt"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/store/sqlstore"
	waLog "go.mau.fi/whatsmeow/util/log"
)

func initWhatsAppClient(ctx context.Context, dsn string) (*whatsmeow.Client, error) {
	dbLog := waLog.Stdout("Database", "WARN", true)
	container, err := sqlstore.New(ctx, "sqlite3", dsn, dbLog)
	if err != nil {
		return nil, fmt.Errorf("init sqlstore: %w", err)
	}

	deviceStore, err := container.GetFirstDevice(ctx)
	if err != nil {
		return nil, fmt.Errorf("get device store: %w", err)
	}

	clientLog := waLog.Stdout("WhatsApp", "WARN", true)
	waClient := whatsmeow.NewClient(deviceStore, clientLog)
	return waClient, nil
}

func runLogoutCommand(ctx context.Context, dsn string) error {
	waClient, err := initWhatsAppClient(ctx, dsn)
	if err != nil {
		return err
	}

	if waClient.Store.ID == nil {
		fmt.Println("Nie je uložená žiadna WhatsApp session, nie je čo odhlásiť.")
		return nil
	}

	if err := waClient.Connect(); err != nil {
		return fmt.Errorf("connect WhatsApp: %w", err)
	}
	defer waClient.Disconnect()

	if err := waClient.Logout(ctx); err != nil {
		return fmt.Errorf("whatsapp logout: %w", err)
	}

	fmt.Println("WhatsApp session bola odhlásená.")
	return nil
}
