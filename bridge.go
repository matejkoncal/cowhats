package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	copilot "github.com/github/copilot-sdk/go"
	"go.mau.fi/whatsmeow"
	waProto "go.mau.fi/whatsmeow/binary/proto"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	"google.golang.org/protobuf/proto"
)

type bridge struct {
	waClient           *whatsmeow.Client
	session            *copilot.Session
	ownJID             types.JID
	mu                 sync.Mutex
	ownSentID          map[types.MessageID]struct{}
	requestStop        func()
	copilotWaitTimeout time.Duration
}

func newBridge(waClient *whatsmeow.Client, session *copilot.Session, ownJID types.JID, requestStop func(), copilotWaitTimeout time.Duration) *bridge {
	return &bridge{
		waClient:           waClient,
		session:            session,
		ownJID:             ownJID.ToNonAD(),
		ownSentID:          make(map[types.MessageID]struct{}),
		requestStop:        requestStop,
		copilotWaitTimeout: copilotWaitTimeout,
	}
}

func (b *bridge) handleEvent(evt interface{}) {
	msgEvt, ok := evt.(*events.Message)
	if !ok {
		return
	}

	if msgEvt.SourceWebMsg != nil {
		return
	}

	chatJID := msgEvt.Info.Chat.ToNonAD()

	if !b.isSelfChat(msgEvt) {
		return
	}

	text := extractText(msgEvt)
	if text == "" {
		return
	}

	trimmedLower := strings.ToLower(strings.TrimSpace(text))
	if trimmedLower == strings.ToLower(logoutCommand) {
		go b.logout()
		return
	}

	if strings.HasPrefix(trimmedLower, strings.ToLower(copilotLabel)) {
		return
	}

	if b.wasSentByBridge(msgEvt.Info.ID) {
		return
	}

	logReceived(text)
	go b.respondToSelfChat(text, chatJID)
}

func (b *bridge) isSelfChat(msgEvt *events.Message) bool {
	if msgEvt.Info.IsGroup {
		return false
	}

	own := b.ownJID.ToNonAD()
	if own.IsEmpty() {
		return false
	}

	chat := msgEvt.Info.Chat.ToNonAD()
	if !chat.IsEmpty() && chat == own {
		return true
	}

	recipientAlt := msgEvt.Info.RecipientAlt.ToNonAD()
	if !recipientAlt.IsEmpty() && recipientAlt.User == own.User {
		return true
	}

	senderAlt := msgEvt.Info.SenderAlt.ToNonAD()
	if !senderAlt.IsEmpty() && senderAlt.User == own.User {
		return true
	}

	ownUser := own.User
	if ownUser == "" {
		return false
	}

	candidates := []types.JID{
		msgEvt.Info.Chat.ToNonAD(),
		msgEvt.Info.Sender.ToNonAD(),
		senderAlt,
		recipientAlt,
	}

	matches := 0
	for _, candidate := range candidates {
		if candidate.User != "" && candidate.User == ownUser {
			matches++
		}
	}

	return matches >= 2
}

func (b *bridge) respondToSelfChat(userText string, chatJID types.JID) {
	b.mu.Lock()
	defer b.mu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), b.copilotWaitTimeout)
	defer cancel()

	response, err := b.session.SendAndWait(ctx, copilot.MessageOptions{Prompt: userText})
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			b.sendText(chatJID, formatCopilotMessage(fmt.Sprintf("Request trval príliš dlho (timeout %s). Skús kratší prompt alebo zvýš `COPILOT_WAIT_TIMEOUT` (napr. `15m`).", b.copilotWaitTimeout)))
			return
		}
		b.sendText(chatJID, formatCopilotMessage("Chyba pri volaní Copilota: "+err.Error()))
		return
	}

	if response == nil || response.Data.Content == nil || strings.TrimSpace(*response.Data.Content) == "" {
		b.sendText(chatJID, formatCopilotMessage("(prázdna odpoveď)"))
		return
	}

	b.sendText(chatJID, formatCopilotMessage(*response.Data.Content))
	logSent()
}

func (b *bridge) logout() {
	chatJID := b.ownJID.ToNonAD()
	b.sendText(chatJID, formatCopilotMessage("Odhlasujem WhatsApp session..."))

	err := b.waClient.Logout(context.Background())
	if err != nil {
		log.Printf("logout failed: %v", err)
		b.sendText(chatJID, formatCopilotMessage("Logout zlyhal: "+err.Error()))
		return
	}

	log.Printf("logout successful")
	b.requestStop()
}

func (b *bridge) sendText(chatJID types.JID, text string) {
	resp, err := b.waClient.SendMessage(context.Background(), chatJID, &waProto.Message{
		Conversation: proto.String(text),
	})
	if err != nil {
		log.Printf("failed to send WhatsApp message: %v", err)
		return
	}

	b.rememberSent(resp.ID)
}

func (b *bridge) sendReasoningStatus(text string) {
	chatJID := b.ownJID.ToNonAD()
	if chatJID.IsEmpty() {
		return
	}
	b.sendText(chatJID, "🧠 "+text)
}

func (b *bridge) rememberSent(id types.MessageID) {
	b.ownSentID[id] = struct{}{}
	if len(b.ownSentID) > 200 {
		for key := range b.ownSentID {
			delete(b.ownSentID, key)
			if len(b.ownSentID) <= 100 {
				break
			}
		}
	}
}

func (b *bridge) wasSentByBridge(id types.MessageID) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	_, exists := b.ownSentID[id]
	return exists
}

func formatCopilotMessage(content string) string {
	return copilotLabel + "\n\n" + strings.TrimSpace(content)
}

func extractText(evt *events.Message) string {
	if evt.Message == nil {
		return ""
	}
	if txt := strings.TrimSpace(evt.Message.GetConversation()); txt != "" {
		return txt
	}
	if ext := evt.Message.GetExtendedTextMessage(); ext != nil {
		if txt := strings.TrimSpace(ext.GetText()); txt != "" {
			return txt
		}
	}
	return ""
}
