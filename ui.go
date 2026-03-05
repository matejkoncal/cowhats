package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"golang.org/x/term"
)

// ─── Terminal width ──────────────────────────────────────

func terminalWidth() int {
	w, _, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil || w < 40 {
		return 80
	}
	return w
}

// ─── Color palette ───────────────────────────────────────

var (
	clrBrand       = lipgloss.Color("214") // warm orange
	clrBrandDim    = lipgloss.Color("172") // dimmer orange
	clrThinkBorder = lipgloss.Color("99")  // muted purple
	clrThinkLabel  = lipgloss.Color("141") // light purple
	clrThinkText   = lipgloss.Color("245") // dim gray
	clrReplyBorder = lipgloss.Color("37")  // teal
	clrReplyLabel  = lipgloss.Color("86")  // bright cyan
	clrUserBorder  = lipgloss.Color("183") // light purple
	clrUserLabel   = lipgloss.Color("183") // light purple
	clrToolRun     = lipgloss.Color("214") // orange
	clrToolDone    = lipgloss.Color("76")  // green
	clrToolName    = lipgloss.Color("252") // bright white
	clrToolMeta    = lipgloss.Color("242") // gray
	clrIdleRule    = lipgloss.Color("238") // dark gray
	clrMuted       = lipgloss.Color("242") // gray
	clrMsgIn       = lipgloss.Color("183") // light purple
	clrMsgOut      = lipgloss.Color("114") // light green
	clrError       = lipgloss.Color("203") // red
)

// ─── Reusable styles ─────────────────────────────────────

var (
	brandStyle    = lipgloss.NewStyle().Bold(true).Foreground(clrBrand)
	brandDimStyle = lipgloss.NewStyle().Foreground(clrBrandDim)
	mutedStyle    = lipgloss.NewStyle().Foreground(clrMuted)
	msgInStyle    = lipgloss.NewStyle().Foreground(clrMsgIn)
	msgOutStyle   = lipgloss.NewStyle().Foreground(clrMsgOut)
	errorMsgStyle = lipgloss.NewStyle().Foreground(clrError)

	thinkBorderStyle = lipgloss.NewStyle().Foreground(clrThinkBorder)
	thinkLabelStyle  = lipgloss.NewStyle().Bold(true).Foreground(clrThinkLabel)
	thinkTextStyle   = lipgloss.NewStyle().Foreground(clrThinkText)
	replyBorderStyle = lipgloss.NewStyle().Foreground(clrReplyBorder)
	replyLabelStyle  = lipgloss.NewStyle().Bold(true).Foreground(clrReplyLabel)
	userBorderStyle  = lipgloss.NewStyle().Foreground(clrUserBorder)
	userLabelStyle   = lipgloss.NewStyle().Bold(true).Foreground(clrUserLabel)
	toolRunStyle     = lipgloss.NewStyle().Foreground(clrToolRun)
	toolDoneStyle    = lipgloss.NewStyle().Foreground(clrToolDone)
	toolNameStyle    = lipgloss.NewStyle().Foreground(clrToolName).Bold(true)
	toolMetaStyle    = lipgloss.NewStyle().Foreground(clrToolMeta)
	idleRuleStyle    = lipgloss.NewStyle().Foreground(clrIdleRule)
)

// ─── Banner ──────────────────────────────────────────────

func printBanner(model, dataDir, timeout string) {
	w := terminalWidth()
	title := brandStyle.Render("🐮 cowhats")
	subtitle := mutedStyle.Render("WhatsApp ↔ Copilot Bridge")
	rule := brandDimStyle.Render("  " + strings.Repeat("─", w-2))

	fmt.Println()
	fmt.Printf("  %s  %s\n", title, subtitle)
	fmt.Println(rule)
	fmt.Printf("  %s %s   %s %s   %s %s\n",
		mutedStyle.Render("Model:"), model,
		mutedStyle.Render("Data:"), dataDir,
		mutedStyle.Render("Timeout:"), timeout,
	)
	fmt.Println()
}

// ─── Log helpers ─────────────────────────────────────────

func logQRPrompt() {
	fmt.Printf("  📲 %s\n\n", mutedStyle.Render("Naskenuj QR kód WhatsApp aplikáciou:"))
}

func logSuccess(msg string) {
	fmt.Printf("  %s %s\n", lipgloss.NewStyle().Foreground(clrToolDone).Render("✓"), msg)
}

func logInfo(msg string) {
	fmt.Printf("  %s\n", mutedStyle.Render(msg))
}

func logReceived(text string) {
	w := terminalWidth()
	label := "📩 You"
	borderSt := userBorderStyle
	labelSt := userLabelStyle

	used := 3 + lipgloss.Width(label) + 1
	rem := w - used
	if rem < 4 {
		rem = 4
	}

	topLeft := borderSt.Render("╭─ ")
	fill := borderSt.Render(" " + strings.Repeat("─", rem))
	fmt.Println()
	fmt.Println(topLeft + labelSt.Render(label) + fill)

	prefix := borderSt.Render("│ ")
	lines := strings.Split(text, "\n")
	for _, line := range lines {
		fmt.Println(prefix + line)
	}

	fmt.Println(borderSt.Render("╰" + strings.Repeat("─", w-1)))
}

func logSent() {
	fmt.Printf("  %s\n", msgOutStyle.Render("📤 Odpoveď odoslaná"))
}

func logBridgeError(msg string) {
	fmt.Printf("  %s %s\n", errorMsgStyle.Render("⚠️"), msg)
}
