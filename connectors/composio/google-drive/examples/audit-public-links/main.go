// Command audit-public-links searches files shared publicly (type=anyone) and
// optionally revokes those permissions when COMPOSIO_CONFIRM_WRITE=yes is set.
package main

import (
	"context"
	"fmt"
	"os"

	drive "github.com/promovaweb/go-sdk/connectors/composio/google-drive"
)

// permissionList decodes permissions returned by GOOGLEDRIVE_LIST_PERMISSIONS.
type permissionList struct {
	// Permissions holds the file permission entries.
	Permissions []struct {
		ID   string `json:"id"`
		Type string `json:"type"`
		Role string `json:"role"`
	} `json:"permissions"`
}

// main lists public Google Drive permissions and revokes them when COMPOSIO_CONFIRM_WRITE=yes.
func main() {
	client, err := drive.NewClientFromEnv()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	ctx := context.Background()
	revoke := os.Getenv("COMPOSIO_CONFIRM_WRITE") == "yes"

	found, err := client.Search(ctx, drive.SearchRequest{
		Query:    "visibility = 'anyoneWithLink' and trashed = false",
		PageSize: 25,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	for _, f := range found.Files {
		res, _, err := client.ListPermissions(ctx, drive.ListPermissionsParams{FileID: f.ID})
		if err != nil {
			fmt.Fprintf(os.Stderr, "erro ao listar permissoes de %s: %v\n", f.ID, err)
			continue
		}
		var perms permissionList
		if err := res.Decode(&perms); err != nil {
			continue
		}
		for _, p := range perms.Permissions {
			if p.Type != "anyone" {
				continue
			}
			fmt.Printf("publico: arquivo=%s (%s) perm=%s role=%s\n", f.Name, f.ID, p.ID, p.Role)
			if revoke {
				if _, _, err := client.DeletePermission(ctx, drive.DeletePermissionParams{
					FileID:       f.ID,
					PermissionID: p.ID,
				}); err != nil {
					fmt.Fprintf(os.Stderr, "erro ao revogar %s: %v\n", p.ID, err)
					os.Exit(1)
				}
				fmt.Printf("revogado: arquivo=%s perm=%s\n", f.ID, p.ID)
			}
		}
	}
	if !revoke {
		fmt.Println("modo somente leitura: defina COMPOSIO_CONFIRM_WRITE=yes para revogar os links publicos.")
	}
}
