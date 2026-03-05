# 🐮 cowhats

**cow**·hats — _because even cows wear hats sometimes._

> **Co**pilot + **W**hats**A**pp = **cowhats**

A WhatsApp ↔ GitHub Copilot bridge. Text yourself on WhatsApp, get Copilot responses back. That's it. That's the app.

## Why?

Because it's 2026 and developers deserve to **vibecode from the toilet**. Or the bathtub. Or while waiting in line at the grocery store. Your IDE is temporary. WhatsApp is forever.

You're in the bath, soaking, vibing, and suddenly you _need_ to know why your Kubernetes pod keeps crashing? Just text yourself. Copilot will figure it out. You don't even need to put pants on.

```
You:     why is my pod in CrashLoopBackOff
Copilot: Your readiness probe is pointing at port 8080
         but your app listens on 3000...
You:     *stays in bath*
```

This is the future. _This is the way._

## How it works

```
┌──────────────┐         ┌──────────────┐         ┌──────────────┐
│   You on     │   WA    │   cowhats    │   SDK   │   GitHub     │
│   WhatsApp   │ ──────► │   bridge     │ ──────► │   Copilot    │
│   (self chat)│ ◄────── │   (Go)       │ ◄────── │              │
└──────────────┘         └──────────────┘         └──────────────┘
```

1. Send a message to **yourself** on WhatsApp
2. `cowhats` picks it up via [whatsmeow](https://github.com/tulir/whatsmeow)
3. Sends it to Copilot via [copilot-sdk](https://github.com/github/copilot-sdk)
4. Copilot thinks, calls tools, reasons about life...
5. Response lands back in your self-chat with a `Copilot` prefix
6. While it works, you get live 🧠 thinking updates in your chat

## Terminal UI

The terminal shows a beautiful live view of what's happening:

```
  🐮 cowhats  WhatsApp ↔ Copilot Bridge
  ──────────────────────────────────────
  Model: codex-5.3   Data: ~/.cowhats   Timeout: 10m0s

╭─ 📩 You ──────────────────────────────
│ explain this codebase
╰────────────────────────────────────────
  🧠 Inspecting README and package
  ⚡ view
  ⚡ view
  ✓ view
  ✓ view
  🧠 Summarizing project overview
╭─ 💬 Copilot ──────────────────────────
│ This is a React + TypeScript + Vite
│ project that displays a profile page...
╰────────────────────────────────────────
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
  📤 Odpoveď odoslaná
```

## Requirements

- Go 1.25+
- `copilot` CLI installed and in PATH (or set `COPILOT_CLI_PATH`)
- Authenticated Copilot CLI user **or** a `GITHUB_TOKEN`
- A WhatsApp account (first run requires QR pairing)

## Quick start

```bash
go install github.com/matejkoncal/cowhats@latest
cowhats
```

Or from source:

```bash
git clone https://github.com/matejkoncal/cowhats.git
cd cowhats
go run .
```

On first launch, scan the QR code with your WhatsApp app. Then text yourself and watch the magic happen.

## Commands

| Where              | Command          | What it does                 |
| ------------------ | ---------------- | ---------------------------- |
| WhatsApp self-chat | `/logout`        | Disconnects WhatsApp session |
| Terminal           | `cowhats logout` | Same, but from CLI           |

## Configuration (env)

| Variable               | Default      | Description                           |
| ---------------------- | ------------ | ------------------------------------- |
| `COPILOT_MODEL`        | `codex-5.3`  | Which Copilot model to use            |
| `COPILOT_WAIT_TIMEOUT` | `10m`        | Max wait for a response (Go duration) |
| `GITHUB_TOKEN`         | —            | Skip Copilot CLI auth                 |
| `COPILOT_CLI_PATH`     | —            | Custom path to `copilot` binary       |
| `COWHATS_HOME`         | `~/.cowhats` | Where to store session data           |

## Data storage

WhatsApp session is persisted at `~/.cowhats/whatsmeow.db`. Override with `COWHATS_HOME`.

## Project structure

```
├── main.go                    # Entry point & orchestration
├── config.go                  # Config loading, ~/.cowhats dir
├── bridge.go                  # WhatsApp ↔ Copilot message bridge
├── copilot_client.go          # Copilot SDK client init
├── copilot_terminal_logger.go # Beautiful terminal streaming UI
├── whatsapp_client.go         # WhatsApp client init & logout
├── ui.go                      # Terminal styles, colors, banner
├── constants.go               # Shared constants
└── go.mod
```

## Disclaimer

This project is not affiliated with GitHub, Microsoft, WhatsApp, or Meta. It's just a cow wearing a hat. Use responsibly. Don't vibecode and drive.

---

_Built with 🛁 by developers who refuse to leave the bathtub._
