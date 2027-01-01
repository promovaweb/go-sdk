// Command client-folder-kit creates a project root folder, standard subfolders,
// and shares the project folder with a team member.
//
// Set COMPOSIO_CONFIRM_WRITE=yes, DRIVE_CLIENT_NAME, and DRIVE_SHARE_EMAIL.
package main

import (
	"context"
	"fmt"
	"os"

	drive "github.com/promovaweb/go-sdk/connectors/composio/google-drive"
)

// main creates a client folder hierarchy and grants writer access when COMPOSIO_CONFIRM_WRITE=yes.
func main() {
	if os.Getenv("COMPOSIO_CONFIRM_WRITE") != "yes" {
		fmt.Fprintln(os.Stderr, "defina COMPOSIO_CONFIRM_WRITE=yes para criar o kit de pastas no Drive")
		os.Exit(2)
	}

	clientName := os.Getenv("DRIVE_CLIENT_NAME")
	shareEmail := os.Getenv("DRIVE_SHARE_EMAIL")
	if clientName == "" || shareEmail == "" {
		fmt.Fprintln(os.Stderr, "defina DRIVE_CLIENT_NAME e DRIVE_SHARE_EMAIL")
		os.Exit(2)
	}

	client, err := drive.NewClientFromEnv()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	ctx := context.Background()
	root, err := client.MakeFolder(ctx, drive.MakeFolderRequest{
		Name:     "Cliente - " + clientName,
		ParentID: os.Getenv("DRIVE_PARENT_FOLDER_ID"),
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("pasta criada: %s (%s)\n", root.Name, root.FolderID)

	for _, sub := range []string{"01-Contratos", "02-Entregas", "03-Financeiro"} {
		child, subErr := client.MakeFolder(ctx, drive.MakeFolderRequest{
			Name:     sub,
			ParentID: root.FolderID,
		})
		if subErr != nil {
			fmt.Fprintln(os.Stderr, subErr)
			os.Exit(1)
		}
		fmt.Printf("subpasta criada: %s (%s)\n", child.Name, child.FolderID)
	}

	perm, err := client.Share(ctx, drive.ShareRequest{
		FileID:       root.FolderID,
		Type:         "user",
		Role:         "writer",
		EmailAddress: shareEmail,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("acesso concedido: perm=%s role=%s\n", perm.PermissionID, perm.Role)
}
