package main

import (
	"fmt"
	"strings"
	"sync"

	"github.com/charmbracelet/glamour"
	"github.com/charmbracelet/lipgloss"
	copilot "github.com/github/copilot-sdk/go"
)

// ─── Section type ────────────────────────────────────────

type sectionKind int

const (
	sectionNone     sectionKind = iota
	sectionThinking             // 🧠 reasoning
	sectionReply                // 💬 copilot response
)

// ─── Logger ──────────────────────────────────────────────

type copilotTerminalLogger struct {
	mu            sync.Mutex
	activeSection sectionKind
	atLineStart   bool

	hadMessageDelta      bool
	reasoningInlineShown bool
	reasoningInlineBuf   strings.Builder
	lastReasoningSent    string // last reasoning sent to WA to avoid duplicates

	onReasoning         func(text string) // callback to send reasoning to WhatsApp
	toolNamesByCallID   map[string]string
	toolPartialByCallID map[string]int

	renderer *glamour.TermRenderer
	width    int
}

// ─── Constructor ─────────────────────────────────────────

func attachCopilotTerminalLogger(session *copilot.Session, onReasoning func(string)) func() {
	w := terminalWidth()
	renderer, err := glamour.NewTermRenderer(
		glamour.WithAutoStyle(),
		glamour.WithWordWrap(max(w-4, 40)),
	)
	if err != nil {
		renderer = nil
	}

	logger := &copilotTerminalLogger{
		renderer:            renderer,
		onReasoning:         onReasoning,
		toolNamesByCallID:   make(map[string]string),
		toolPartialByCallID: make(map[string]int),
		width:               w,
		atLineStart:         true,
	}
	return session.On(logger.handle)
}

// ─── Event handler ───────────────────────────────────────

func (l *copilotTerminalLogger) handle(event copilot.SessionEvent) {
	l.mu.Lock()
	defer l.mu.Unlock()

	switch event.Type {

	// ── Reasoning streaming (compact inline) ─────────
	case copilot.AssistantReasoningDelta:
		if event.Data.DeltaContent == nil || *event.Data.DeltaContent == "" {
			return
		}
		l.closeSectionLocked()
		if !l.reasoningInlineShown {
			fmt.Printf("  %s %s", thinkLabelStyle.Render("🧠"), thinkTextStyle.Render(""))
			l.reasoningInlineShown = true
		}
		l.reasoningInlineBuf.WriteString(*event.Data.DeltaContent)
		fmt.Print(thinkTextStyle.Render(*event.Data.DeltaContent))

	// ── Message streaming ────────────────────────────
	case copilot.AssistantMessageDelta:
		if event.Data.DeltaContent == nil || *event.Data.DeltaContent == "" {
			return
		}
		l.endReasoningInlineLocked()
		if l.activeSection != sectionReply {
			l.closeSectionLocked()
			l.openSectionLocked(sectionReply)
		}
		l.hadMessageDelta = true
		l.writeDeltaLocked(*event.Data.DeltaContent)

	// ── Reasoning final (skip — inline is enough) ────
	case copilot.AssistantReasoning:
		l.endReasoningInlineLocked()

	// ── Message final ────────────────────────────────
	case copilot.AssistantMessage:
		if event.Data.Content == nil || strings.TrimSpace(*event.Data.Content) == "" {
			return
		}
		if l.hadMessageDelta {
			return
		}
		l.closeSectionLocked()
		l.printBlockLocked(sectionReply, strings.TrimSpace(*event.Data.Content))

	// ── Tool start ───────────────────────────────────
	case copilot.ToolExecutionStart:
		l.endReasoningInlineLocked()
		l.closeSectionLocked()
		l.hadMessageDelta = false
		name := toolDisplayName(event)
		if id := toolCallID(event); id != "" {
			l.toolNamesByCallID[id] = name
		}
		fmt.Printf("  %s %s\n", toolRunStyle.Render("⚡"), toolNameStyle.Render(name))

	// ── Tool progress (suppressed) ───────────────────
	case copilot.ToolExecutionProgress:

	// ── Tool partial result ──────────────────────────
	case copilot.ToolExecutionPartialResult:
		if id := toolCallID(event); id != "" {
			l.toolPartialByCallID[id]++
		}

	// ── Tool complete ────────────────────────────────
	case copilot.ToolExecutionComplete:
		l.endReasoningInlineLocked()
		l.closeSectionLocked()
		l.hadMessageDelta = false
		name := l.resolveToolNameLocked(event)
		partials := l.consumePartialsLocked(event)
		if partials > 0 {
			fmt.Printf("  %s %s %s\n",
				toolDoneStyle.Render("✓"),
				toolNameStyle.Render(name),
				toolMetaStyle.Render(fmt.Sprintf("(%d results)", partials)),
			)
		} else {
			fmt.Printf("  %s %s\n", toolDoneStyle.Render("✓"), toolNameStyle.Render(name))
		}

	// ── Idle ─────────────────────────────────────────
	case copilot.SessionIdle:
		l.endReasoningInlineLocked()
		l.closeSectionLocked()
		l.hadMessageDelta = false
		l.reasoningInlineShown = false
		fmt.Println(idleRuleStyle.Render(strings.Repeat("━", l.width)))
	}
}

// ─── Section open / close ────────────────────────────────

func (l *copilotTerminalLogger) openSectionLocked(kind sectionKind) {
	l.activeSection = kind
	l.atLineStart = true

	label, borderSt, labelSt := sectionStyles(kind)

	// ╭─ Label ────────────────────────
	topLeft := borderSt.Render("╭─ ")
	fill := borderSt.Render(" " + strings.Repeat("─", l.fillWidth(label)))
	fmt.Println(topLeft + labelSt.Render(label) + fill)

	// Print first line's border prefix
	fmt.Print(borderSt.Render("│ "))
	l.atLineStart = false
}

func (l *copilotTerminalLogger) closeSectionLocked() {
	if l.activeSection == sectionNone {
		return
	}

	_, borderSt, _ := sectionStyles(l.activeSection)

	if !l.atLineStart {
		fmt.Println()
	}
	// ╰────────────────────────────────
	fmt.Println(borderSt.Render("╰" + strings.Repeat("─", l.width-1)))

	l.activeSection = sectionNone
	l.atLineStart = true
}

// endReasoningInlineLocked finishes a compact reasoning indicator line.
func (l *copilotTerminalLogger) endReasoningInlineLocked() {
	if l.reasoningInlineShown {
		fmt.Println()
		// Send reasoning summary to WhatsApp
		text := strings.TrimSpace(l.reasoningInlineBuf.String())
		if text != "" && text != l.lastReasoningSent && l.onReasoning != nil {
			l.lastReasoningSent = text
			go l.onReasoning(text)
		}
		l.reasoningInlineShown = false
		l.reasoningInlineBuf.Reset()
	}
}

// ─── Delta streaming ─────────────────────────────────────

func (l *copilotTerminalLogger) writeDeltaLocked(content string) {
	if content == "" {
		return
	}

	_, borderSt, _ := sectionStyles(l.activeSection)
	prefix := borderSt.Render("│ ")
	applyDim := l.activeSection == sectionThinking

	var buf strings.Builder

	flush := func() {
		if buf.Len() == 0 {
			return
		}
		s := buf.String()
		buf.Reset()
		if applyDim {
			fmt.Print(thinkTextStyle.Render(s))
		} else {
			fmt.Print(s)
		}
	}

	for _, r := range content {
		if r == '\n' {
			flush()
			fmt.Println()
			l.atLineStart = true
		} else {
			if l.atLineStart {
				flush()
				fmt.Print(prefix)
				l.atLineStart = false
			}
			buf.WriteRune(r)
		}
	}
	flush()
}

// ─── Block rendering (non-streaming) ─────────────────────

func (l *copilotTerminalLogger) printBlockLocked(kind sectionKind, content string) {
	label, borderSt, labelSt := sectionStyles(kind)
	applyDim := kind == sectionThinking

	// Top border
	topLeft := borderSt.Render("╭─ ")
	fill := borderSt.Render(" " + strings.Repeat("─", l.fillWidth(label)))
	fmt.Println(topLeft + labelSt.Render(label) + fill)

	// Render content
	rendered := content
	if kind == sectionReply {
		rendered = l.renderMarkdownLocked(content)
	}

	prefix := borderSt.Render("│ ")
	lines := strings.Split(rendered, "\n")
	// Trim trailing blank lines
	for len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1]) == "" {
		lines = lines[:len(lines)-1]
	}
	for _, line := range lines {
		if applyDim && strings.TrimSpace(line) != "" {
			fmt.Println(prefix + thinkTextStyle.Render(line))
		} else {
			fmt.Println(prefix + line)
		}
	}

	// Bottom border
	fmt.Println(borderSt.Render("╰" + strings.Repeat("─", l.width-1)))
}

// ─── Helpers ─────────────────────────────────────────────

func sectionStyles(kind sectionKind) (string, lipgloss.Style, lipgloss.Style) {
	switch kind {
	case sectionThinking:
		return "🧠 Thinking", thinkBorderStyle, thinkLabelStyle
	case sectionReply:
		return "💬 Copilot", replyBorderStyle, replyLabelStyle
	default:
		return "", lipgloss.NewStyle(), lipgloss.NewStyle()
	}
}

func (l *copilotTerminalLogger) fillWidth(label string) int {
	used := 3 + lipgloss.Width(label) + 1
	rem := l.width - used
	if rem < 4 {
		rem = 4
	}
	return rem
}

func (l *copilotTerminalLogger) resolveToolNameLocked(event copilot.SessionEvent) string {
	name := toolDisplayName(event)
	if id := toolCallID(event); id != "" {
		if mapped, ok := l.toolNamesByCallID[id]; ok && mapped != "" {
			name = mapped
		}
		delete(l.toolNamesByCallID, id)
	}
	return name
}

func (l *copilotTerminalLogger) consumePartialsLocked(event copilot.SessionEvent) int {
	id := toolCallID(event)
	if id == "" {
		return 0
	}
	n := l.toolPartialByCallID[id]
	delete(l.toolPartialByCallID, id)
	return n
}

func (l *copilotTerminalLogger) renderMarkdownLocked(markdown string) string {
	if strings.TrimSpace(markdown) == "" {
		return ""
	}
	if l.renderer == nil {
		return markdown
	}
	rendered, err := l.renderer.Render(markdown)
	if err != nil {
		return markdown
	}
	return strings.TrimRight(rendered, "\n")
}

func toolDisplayName(event copilot.SessionEvent) string {
	if event.Data.ToolName != nil && strings.TrimSpace(*event.Data.ToolName) != "" {
		return *event.Data.ToolName
	}
	if event.Data.MCPToolName != nil && strings.TrimSpace(*event.Data.MCPToolName) != "" {
		return *event.Data.MCPToolName
	}
	return "unknown"
}

func toolCallID(event copilot.SessionEvent) string {
	if event.Data.ToolCallID == nil {
		return ""
	}
	return strings.TrimSpace(*event.Data.ToolCallID)
}
