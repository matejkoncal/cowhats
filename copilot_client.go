package main

import (
	"context"
	"log"
	"os"
	"strings"

	copilot "github.com/github/copilot-sdk/go"
)

func initCopilotClient(ctx context.Context, workingDir string) *copilot.Client {
	opts := &copilot.ClientOptions{LogLevel: "error"}
	opts.Cwd = workingDir

	if token := strings.TrimSpace(os.Getenv("GITHUB_TOKEN")); token != "" {
		opts.GitHubToken = token
		opts.UseLoggedInUser = copilot.Bool(false)
	}

	if cliPath := strings.TrimSpace(os.Getenv("COPILOT_CLI_PATH")); cliPath != "" {
		opts.CLIPath = cliPath
	}

	client := copilot.NewClient(opts)
	if err := client.Start(ctx); err != nil {
		log.Fatalf("failed to start Copilot client: %v", err)
	}

	return client
}
