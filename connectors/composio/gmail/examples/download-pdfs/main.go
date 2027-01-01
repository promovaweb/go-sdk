// Command download-pdfs searches Gmail for messages with PDF attachments and
// downloads a specified attachment using Client.DownloadAttachment.
package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	gmail "github.com/promovaweb/go-sdk/connectors/composio/gmail"
)

// main searches for PDF emails and downloads the configured attachment.
func main() {
	cli, err := gmail.NewClientFromEnv()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	ctx := context.Background()
	search, _, err := cli.SearchMessages(ctx, gmail.SearchMessagesInput{
		Query:      "has:attachment filename:pdf",
		MaxResults: 10,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("found %d messages with PDFs (log_id=%s)\n", len(search.Messages), search.LogID)

	msgID := strings.TrimSpace(os.Getenv("GMAIL_MESSAGE_ID"))
	attID := strings.TrimSpace(os.Getenv("GMAIL_ATTACHMENT_ID"))
	fileName := strings.TrimSpace(os.Getenv("GMAIL_ATTACHMENT_NAME"))
	if msgID == "" || attID == "" || fileName == "" {
		fmt.Println("set GMAIL_MESSAGE_ID, GMAIL_ATTACHMENT_ID, and GMAIL_ATTACHMENT_NAME to download")
		return
	}

	att, _, err := cli.DownloadAttachment(ctx, gmail.DownloadAttachmentInput{
		MessageID:    msgID,
		AttachmentID: attID,
		FileName:     fileName,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("attachment=%s bytes=%d ref=%q (log_id=%s)\n", att.FileName, len(att.Data), att.FilePath, att.LogID)
}
