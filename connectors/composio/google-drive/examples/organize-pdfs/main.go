// Command organize-pdfs locates loose PDF files in Google Drive root and moves
// them into a monthly folder (YYYY-MM).
//
// Because it creates a folder and moves files, set COMPOSIO_CONFIRM_WRITE=yes.
package main

import (
	"context"
	"fmt"
	"os"
	"time"

	drive "github.com/promovaweb/go-sdk/connectors/composio/google-drive"
)

// main organizes root PDF files into a monthly folder when COMPOSIO_CONFIRM_WRITE=yes.
func main() {
	if os.Getenv("COMPOSIO_CONFIRM_WRITE") != "yes" {
		fmt.Fprintln(os.Stderr, "defina COMPOSIO_CONFIRM_WRITE=yes para organizar os PDFs no Drive")
		os.Exit(2)
	}

	client, err := drive.NewClientFromEnv()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	ctx := context.Background()
	monthName := time.Now().Format("2006-01")

	folder, err := client.MakeFolder(ctx, drive.MakeFolderRequest{Name: monthName})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	found, err := client.Search(ctx, drive.SearchRequest{
		Query:    "'root' in parents and mimeType = 'application/pdf' and trashed = false",
		PageSize: 20,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	for _, f := range found.Files {
		if _, _, err := client.MoveFile(ctx, drive.MoveFileParams{
			FileID:        f.ID,
			AddParents:    folder.FolderID,
			RemoveParents: "root",
		}); err != nil {
			fmt.Fprintf(os.Stderr, "erro ao mover %s: %v\n", f.ID, err)
			os.Exit(1)
		}
		fmt.Printf("movido %s (%s) -> pasta %s\n", f.Name, f.ID, folder.FolderID)
	}
}
