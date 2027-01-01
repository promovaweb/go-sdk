// Command upload-file uploads a local file to a Slack channel using streaming
// external upload (Client.UploadStream).
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	slack "github.com/promovaweb/go-sdk/connectors/composio/slack"
)

// main runs the upload-file example.
func main() {
	if os.Getenv("COMPOSIO_CONFIRM_WRITE") != "yes" {
		log.Fatal("defina COMPOSIO_CONFIRM_WRITE=yes para enviar um arquivo real ao Slack")
	}

	channel := strings.TrimSpace(os.Getenv("SLACK_CHANNEL_ID"))
	filePath := strings.TrimSpace(os.Getenv("SLACK_FILE_PATH"))
	if channel == "" || filePath == "" {
		log.Fatal("defina SLACK_CHANNEL_ID e SLACK_FILE_PATH")
	}

	f, err := os.Open(filepath.Clean(filePath)) //nolint:gosec // user-supplied path in CLI example
	if err != nil {
		log.Fatalf("erro ao abrir arquivo: %v", err)
	}
	defer func() { _ = f.Close() }()

	client, err := slack.NewClientFromEnv()
	if err != nil {
		log.Fatalf("erro ao criar cliente Slack: %v", err)
	}

	res, err := client.UploadStream(context.Background(), slack.UploadStreamRequest{
		Filename:       filepath.Base(filePath),
		Body:           f,
		Channels:       []string{channel},
		InitialComment: "Arquivo enviado via slack-composio-sdk-go.",
	})
	if err != nil {
		log.Fatalf("erro ao enviar arquivo: %v", err)
	}

	fmt.Printf("Arquivo enviado (file_id=%s, canais=%v, chamadas=%d)\n",
		res.FileID, res.Channels, len(res.LogIDs))
}
