package drivemcp

import (
	"context"
	"fmt"
	"strings"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	drive "github.com/promovaweb/go-sdk/connectors/composio/google-drive"
)

// sharingTools returns the isolated "sharing_write" tools (requires WithSharing()).
func sharingTools(reg *AccountRegistry) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		toolCreatePermission(reg),
		toolDeletePermission(reg),
	}
}

// allowedPermissionTypes lists valid Google Drive grantee types.
var allowedPermissionTypes = map[string]bool{
	"user":   true,
	"group":  true,
	"domain": true,
	"anyone": true,
}

// allowedPermissionRoles lists valid Google Drive permission roles (excluding owner transfer).
var allowedPermissionRoles = map[string]bool{
	"reader":    true,
	"commenter": true,
	"writer":    true,
	"organizer": true,
}

// parseCreatePermissionArgs validates all arguments for create_permission.
func parseCreatePermissionArgs(call sdkmcp.ToolCall) (fileID, permType, role, email, domain, emailMsg string, sendNotice bool, err error) {
	rawID, err := call.RequiredString("file_id")
	if err != nil {
		return "", "", "", "", "", "", false, err
	}
	fileID, err = validateIdentifier("file_id", rawID)
	if err != nil {
		return "", "", "", "", "", "", false, err
	}
	permType, err = call.RequiredString("type")
	if err != nil {
		return "", "", "", "", "", "", false, err
	}
	permType = strings.ToLower(permType)
	if !allowedPermissionTypes[permType] {
		return "", "", "", "", "", "", false, sdkmcp.NewToolError(
			sdkmcp.CodeInvalidArguments,
			fmt.Sprintf("Invalid permission type %q.", permType),
			"Use one of: user, group, domain, anyone.",
		)
	}
	role, err = call.RequiredString("role")
	if err != nil {
		return "", "", "", "", "", "", false, err
	}
	role = strings.ToLower(role)
	if !allowedPermissionRoles[role] {
		return "", "", "", "", "", "", false, sdkmcp.NewToolError(
			sdkmcp.CodeInvalidArguments,
			fmt.Sprintf("Invalid permission role %q (ownership transfer is not allowed via MCP).", role),
			"Use one of: reader, commenter, writer, organizer.",
		)
	}
	email, err = call.String("email_address")
	if err != nil {
		return "", "", "", "", "", "", false, err
	}
	domain, err = call.String("domain")
	if err != nil {
		return "", "", "", "", "", "", false, err
	}
	emailMsg, err = call.String("email_message")
	if err != nil {
		return "", "", "", "", "", "", false, err
	}
	sendNoticePtr, err := call.BoolPtr("send_notification_email")
	if err != nil {
		return "", "", "", "", "", "", false, err
	}
	sendNotice = sendNoticePtr != nil && *sendNoticePtr
	if strings.TrimSpace(emailMsg) != "" && !sendNotice {
		return "", "", "", "", "", "", false, sdkmcp.NewToolError(
			sdkmcp.CodeInvalidArguments,
			"Parameter \"email_message\" requires \"send_notification_email\" to be true.",
			"Set send_notification_email=true so Google Drive delivers the message, or omit email_message.",
		)
	}

	switch permType {
	case "user", "group":
		email, err = validateSingleEmail("email_address", email)
		if err != nil {
			return "", "", "", "", "", "", false, err
		}
	case "domain":
		domain = strings.TrimSpace(domain)
		if domain == "" || strings.ContainsAny(domain, " \t\r\n/@") {
			return "", "", "", "", "", "", false, sdkmcp.NewToolError(
				sdkmcp.CodeInvalidArguments,
				"Parameter \"domain\" is required for domain permissions.",
				"Provide a valid domain such as \"example.com\".",
			)
		}
	}
	return fileID, permType, role, email, domain, emailMsg, sendNotice, nil
}

// toolCreatePermission shares a Google Drive file or shared drive with a user,
// group, domain, or public link (isolated in group sharing_write).
func toolCreatePermission(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "create_permission",
		Group:               "sharing_write",
		Description:         "Grant access to a Google Drive file or shared drive. Isolated in group sharing_write; requires WithSharing(), write permission, and human confirmation.",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Share Google Drive file", false),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":                 map[string]any{"type": "string", "description": "Registered account alias."},
				"file_id":                 map[string]any{"type": "string", "description": "Google Drive file or shared drive ID."},
				"type":                    map[string]any{"type": "string", "enum": []string{"user", "group", "domain", "anyone"}, "description": "Grantee type."},
				"role":                    map[string]any{"type": "string", "enum": []string{"reader", "commenter", "writer", "organizer"}, "description": "Access role to grant."},
				"email_address":           map[string]any{"type": "string", "description": "Single grantee email address (required for user/group)."},
				"domain":                  map[string]any{"type": "string", "description": "Target domain (required for domain type)."},
				"send_notification_email": map[string]any{"type": "boolean", "description": "Whether Google Drive sends a notification email (default false)."},
				"email_message":           map[string]any{"type": "string", "description": "Optional plain-text message included in the notification email."},
			},
			"required":             []string{"file_id", "type", "role"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			fileID, permType, role, email, domain, emailMsg, sendNotice, err := parseCreatePermissionArgs(call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			meta, err := lookupFileForPreview(ctx, acc, fileID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			if role == "organizer" && meta.DriveID == "" && meta.MIMEType != "application/vnd.google-apps.drive" {
				return sdkmcp.Preview{}, sdkmcp.NewToolError(
					sdkmcp.CodeInvalidArguments,
					"Role \"organizer\" is only valid on shared drives.",
					"Use reader, commenter, or writer on My Drive files/folders, or target a shared drive.",
				)
			}
			perms := lookupPermissionsForPreview(ctx, acc, fileID)
			existingRole := perms.findMatchingRole(permType, email, domain)
			if existingRole != "" && existingRole == role {
				return sdkmcp.Preview{}, sdkmcp.NewToolError(
					sdkmcp.CodeInvalidArguments,
					fmt.Sprintf("Grantee already has role %q on %q (id=%s).", role, meta.Name, meta.ID),
					"Choose a different role or omit the redundant permission update.",
				)
			}
			target := permType
			switch permType {
			case "user", "group":
				target = fmt.Sprintf("%s (%s)", permType, email)
			case "domain":
				target = fmt.Sprintf("domain (%s)", domain)
			case "anyone":
				target = "ANYONE WITH THE LINK (PUBLIC ACCESS)"
			}
			roleLine := sdkmcp.FormatPreviewField("Role", role)
			if existingRole != "" {
				roleLine = sdkmcp.FormatPreviewField("Role", fmt.Sprintf("%s -> %s (already has access)", existingRole, role))
			}
			lines := []string{
				"Share Google Drive file",
				sdkmcp.FormatPreviewField("Account", acc.Alias),
				sdkmcp.FormatPreviewField("File", fmt.Sprintf("%s (id=%s)", meta.Name, meta.ID)),
				sdkmcp.FormatPreviewField("Grantee", target),
				roleLine,
				fmt.Sprintf("Send notification email: %t", sendNotice),
			}
			if meta.MIMEType == "application/vnd.google-apps.folder" {
				lines = append(lines, "WARNING: Target is a folder; this access applies to all files and subfolders inside it.")
			}
			if !perms.Readable {
				lines = append(lines, "WARNING: Existing permissions could not be read; cannot confirm whether grantee already has access.")
			} else if perms.Truncated && existingRole == "" {
				lines = append(lines, "Note: Existing permissions list was truncated after the first page; more people have access.")
			}
			switch permType {
			case "anyone":
				lines = append(lines, "WARNING: This grants PUBLIC link access to anyone on the internet.")
			case "domain":
				lines = append(lines, fmt.Sprintf("WARNING: Everyone in domain %q will gain %s access.", domain, role))
			default:
				lines = append(lines, fmt.Sprintf("WARNING: Grants %s access to %s (may be outside your organization).", role, email))
			}
			if emailMsg != "" {
				lines = append(lines, sdkmcp.FormatPreviewBody("NOTIFICATION MESSAGE", emailMsg))
			}
			return makeDrivePreview(acc, strings.Join(lines, "\n")), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			fileID, permType, role, email, domain, emailMsg, sendNotice, err := parseCreatePermissionArgs(call)
			if err != nil {
				return nil, err
			}
			meta, err := lookupFileForPreview(ctx, acc, fileID)
			if err != nil {
				return nil, err
			}
			if role == "organizer" && meta.DriveID == "" && meta.MIMEType != "application/vnd.google-apps.drive" {
				return nil, sdkmcp.NewToolError(
					sdkmcp.CodeInvalidArguments,
					"Role \"organizer\" is only valid on shared drives.",
					"Use reader, commenter, or writer on My Drive files/folders, or target a shared drive.",
				)
			}
			if existingRole := lookupPermissionsForPreview(ctx, acc, fileID).findMatchingRole(permType, email, domain); existingRole != "" && existingRole == role {
				return nil, sdkmcp.NewToolError(
					sdkmcp.CodeInvalidArguments,
					fmt.Sprintf("Grantee already has role %q on %q (id=%s).", role, meta.Name, meta.ID),
					"Choose a different role.",
				)
			}
			supportsAll := true
			res, _, err := acc.Client.drive.CreatePermission(ctx, drive.CreatePermissionParams{
				FileID:                fileID,
				Type:                  permType,
				Role:                  role,
				EmailAddress:          email,
				Domain:                domain,
				EmailMessage:          emailMsg,
				SendNotificationEmail: &sendNotice,
				SupportsAllDrives:     &supportsAll,
			})
			if err != nil {
				return nil, mapWriteError(err, "Call google_drive_list_permissions to verify whether access was granted.")
			}
			obj := decodeJSONObject(res.Data)
			if err := verifyWriteResponseID("permission", "", firstJSONString(obj, "id"), "Call google_drive_list_permissions to verify whether access was granted."); err != nil {
				return nil, err
			}
			return map[string]any{
				"account":       acc.Alias,
				"file_id":       fileID,
				"permission_id": firstJSONString(obj, "id"),
				"type":          permType,
				"role":          role,
			}, nil
		},
	}
}

// toolDeletePermission revokes an existing permission from a file or shared drive.
func toolDeletePermission(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "delete_permission",
		Group:               "sharing_write",
		Description:         "Revoke a sharing permission from a Google Drive file or shared drive. Shows the file name and person/role being revoked in the preview.",
		Permission:          sdkmcp.PermissionDelete,
		RequireConfirmation: true,
		Annotations:         sdkmcp.DestructiveAnnotations("Revoke Google Drive permission", true),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":       map[string]any{"type": "string", "description": "Registered account alias."},
				"file_id":       map[string]any{"type": "string", "description": "Google Drive file or shared drive ID."},
				"permission_id": map[string]any{"type": "string", "description": "Permission ID to revoke."},
			},
			"required":             []string{"file_id", "permission_id"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			rawFileID, err := call.RequiredString("file_id")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			fileID, err := validateIdentifier("file_id", rawFileID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			rawPermID, err := call.RequiredString("permission_id")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			permID, err := validateIdentifier("permission_id", rawPermID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			meta, err := lookupFileForPreview(ctx, acc, fileID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			supportsAll := true
			pRes, _, err := acc.Client.drive.GetPermission(ctx, drive.GetPermissionParams{
				FileID:            fileID,
				PermissionID:      permID,
				SupportsAllDrives: &supportsAll,
			})
			if err != nil {
				return sdkmcp.Preview{}, mapReadError(err)
			}
			pObj := decodeJSONObject(pRes.Data)
			if err := verifyReturnedID("permission", permID, firstJSONString(pObj, "id")); err != nil {
				return sdkmcp.Preview{}, err
			}
			granteeEmail := firstJSONString(pObj, "emailAddress", "email_address")
			grantee := formatGranteeLabel(firstJSONString(pObj, "displayName", "display_name"), granteeEmail, firstJSONString(pObj, "type"))
			lines := []string{
				"Revoke Google Drive permission",
				sdkmcp.FormatPreviewField("Account", acc.Alias),
				sdkmcp.FormatPreviewField("File", fmt.Sprintf("%s (id=%s)", meta.Name, meta.ID)),
				sdkmcp.FormatPreviewField("Permission ID", permID),
				sdkmcp.FormatPreviewField("Grantee", grantee),
				sdkmcp.FormatPreviewField("Role", firstJSONString(pObj, "role")),
			}
			if meta.MIMEType == "application/vnd.google-apps.folder" {
				lines = append(lines, "WARNING: Target is a folder; revoking access also removes inherited access to all items inside it.")
			}
			if selfEmail := lookupConnectedAccountEmail(ctx, acc); selfEmail != "" && granteeEmail != "" && strings.EqualFold(selfEmail, granteeEmail) {
				lines = append(lines, fmt.Sprintf("WARNING: This revokes access for the connected account itself (%s); you may lose access to this item.", selfEmail))
			}
			return makeDrivePreview(acc, strings.Join(lines, "\n")), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			rawFileID, err := call.RequiredString("file_id")
			if err != nil {
				return nil, err
			}
			fileID, err := validateIdentifier("file_id", rawFileID)
			if err != nil {
				return nil, err
			}
			rawPermID, err := call.RequiredString("permission_id")
			if err != nil {
				return nil, err
			}
			permID, err := validateIdentifier("permission_id", rawPermID)
			if err != nil {
				return nil, err
			}
			supportsAll := true
			res, _, err := acc.Client.drive.DeletePermission(ctx, drive.DeletePermissionParams{
				FileID:            fileID,
				PermissionID:      permID,
				SupportsAllDrives: &supportsAll,
			})
			if err != nil {
				return nil, mapWriteError(err, "Call google_drive_list_permissions to verify whether the permission was revoked.")
			}
			if err := verifyDeleteConfirmed(res.Data, "permission", permID, "Call google_drive_list_permissions to verify whether the permission was revoked."); err != nil {
				return nil, err
			}
			return map[string]any{
				"account":       acc.Alias,
				"file_id":       fileID,
				"permission_id": permID,
				"revoked":       true,
			}, nil
		},
	}
}
