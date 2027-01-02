package meetmcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	meet "github.com/promovaweb/go-sdk/connectors/composio/google-meet"
)

// spacesWriteTools builds the isolated spaces_write group tools.
func spacesWriteTools(reg *AccountRegistry) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		toolCreateSpace(reg),
		toolUpdateSpace(reg),
	}
}

// parsedSpaceConfig holds validated optional space configuration fields.
type parsedSpaceConfig struct {
	// AccessType is OPEN, TRUSTED, RESTRICTED, or empty.
	AccessType string
	// EntryPointAccess is ALL, CREATOR_APP_ONLY, or empty.
	EntryPointAccess string
	// Moderation is ON, OFF, or empty.
	Moderation string
}

// parseSpaceConfigArgs extracts and validates space configuration arguments
// before building a preview or invoking the API.
func parseSpaceConfigArgs(call sdkmcp.ToolCall) (parsedSpaceConfig, error) {
	rawAccess, err := call.String("access_type")
	if err != nil {
		return parsedSpaceConfig{}, err
	}
	accessType, err := validateSpaceEnum("access_type", rawAccess, "OPEN", "TRUSTED", "RESTRICTED")
	if err != nil {
		return parsedSpaceConfig{}, err
	}

	rawEntry, err := call.String("entry_point_access")
	if err != nil {
		return parsedSpaceConfig{}, err
	}
	entryPoint, err := validateSpaceEnum("entry_point_access", rawEntry, "ALL", "CREATOR_APP_ONLY")
	if err != nil {
		return parsedSpaceConfig{}, err
	}

	rawMod, err := call.String("moderation")
	if err != nil {
		return parsedSpaceConfig{}, err
	}
	moderation, err := validateSpaceEnum("moderation", rawMod, "ON", "OFF")
	if err != nil {
		return parsedSpaceConfig{}, err
	}

	return parsedSpaceConfig{
		AccessType:       accessType,
		EntryPointAccess: entryPoint,
		Moderation:       moderation,
	}, nil
}

// buildSpaceConfigPayload builds the JSON config payload and field mask paths
// for CreateSpace and UpdateSpace.
func buildSpaceConfigPayload(cfg parsedSpaceConfig) (json.RawMessage, []string) {
	m := make(map[string]any, 3)
	var mask []string
	if cfg.AccessType != "" {
		m["accessType"] = cfg.AccessType
		mask = append(mask, "config.accessType")
	}
	if cfg.EntryPointAccess != "" {
		m["entryPointAccess"] = cfg.EntryPointAccess
		mask = append(mask, "config.entryPointAccess")
	}
	if cfg.Moderation != "" {
		m["moderation"] = cfg.Moderation
		mask = append(mask, "config.moderation")
	}
	if len(m) == 0 {
		return nil, nil
	}
	data, _ := json.Marshal(m)
	return json.RawMessage(data), mask
}

// displaySettingValue returns v or fallback when v is empty.
func displaySettingValue(v, fallback string) string {
	if strings.TrimSpace(v) == "" {
		return fallback
	}
	return v
}

// hasEffectiveSpaceChange reports whether at least one requested configuration
// field differs from the known current value on the space.
func hasEffectiveSpaceChange(current spacePreviewState, cfg parsedSpaceConfig) bool {
	if cfg.AccessType != "" && !strings.EqualFold(strings.TrimSpace(current.AccessType), cfg.AccessType) {
		return true
	}
	if cfg.EntryPointAccess != "" && !strings.EqualFold(strings.TrimSpace(current.EntryPointAccess), cfg.EntryPointAccess) {
		return true
	}
	if cfg.Moderation != "" && !strings.EqualFold(strings.TrimSpace(current.Moderation), cfg.Moderation) {
		return true
	}
	return false
}

// verifyAppliedSpaceConfig checks that every configuration field requested in
// cfg is present and matches in the updated space returned by Google Meet.
func verifyAppliedSpaceConfig(updated spacePreviewState, cfg parsedSpaceConfig) error {
	if cfg.AccessType != "" && !strings.EqualFold(strings.TrimSpace(updated.AccessType), cfg.AccessType) {
		return fmt.Errorf("access_type requested %q but response returned %q", cfg.AccessType, displaySettingValue(updated.AccessType, "unknown"))
	}
	if cfg.EntryPointAccess != "" && !strings.EqualFold(strings.TrimSpace(updated.EntryPointAccess), cfg.EntryPointAccess) {
		return fmt.Errorf("entry_point_access requested %q but response returned %q", cfg.EntryPointAccess, displaySettingValue(updated.EntryPointAccess, "unknown"))
	}
	if cfg.Moderation != "" && !strings.EqualFold(strings.TrimSpace(updated.Moderation), cfg.Moderation) {
		return fmt.Errorf("moderation requested %q but response returned %q", cfg.Moderation, displaySettingValue(updated.Moderation, "unknown"))
	}
	return nil
}

// formatSpaceOutput builds the sanitized tool response map for a Google Meet
// space with external identifiers wrapped as Untrusted.
func formatSpaceOutput(st spacePreviewState) map[string]any {
	out := map[string]any{
		"name":               st.Name,
		"access_type":        st.AccessType,
		"entry_point_access": st.EntryPointAccess,
		"moderation":         st.Moderation,
	}
	if st.MeetingCode != "" {
		out["meeting_code"] = untrustedText(st.MeetingCode)
	}
	if st.MeetingURI != "" {
		out["meeting_uri"] = untrustedText(st.MeetingURI)
	}
	if st.ActiveConferenceRecord != "" {
		out["active_conference_record"] = st.ActiveConferenceRecord
	}
	return out
}

// toolCreateSpace creates a new Google Meet space under explicit confirmation.
func toolCreateSpace(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "create_space",
		Group:               GroupSpacesWrite,
		Default:             false,
		Description:         "Create a new Google Meet space with optional access type, entry point access, and moderation settings. Requires confirmation.",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Create a Google Meet space", false),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":            map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"access_type":        map[string]any{"type": "string", "enum": []string{"OPEN", "TRUSTED", "RESTRICTED"}, "description": "Who can join without knocking (OPEN, TRUSTED, or RESTRICTED)."},
				"entry_point_access": map[string]any{"type": "string", "enum": []string{"ALL", "CREATOR_APP_ONLY"}, "description": "Allowed entry points (ALL or CREATOR_APP_ONLY)."},
				"moderation":         map[string]any{"type": "string", "enum": []string{"ON", "OFF"}, "description": "Host moderation mode (ON or OFF)."},
			},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			cfg, err := parseSpaceConfigArgs(call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}

			accessDisplay := displaySettingValue(cfg.AccessType, "default (Workspace policy)")
			entryDisplay := displaySettingValue(cfg.EntryPointAccess, "default (Workspace policy)")
			modDisplay := displaySettingValue(cfg.Moderation, "default (Workspace policy)")
			details := map[string]any{
				"account":            formatAccountDisplay(acc),
				"access_type":        accessDisplay,
				"entry_point_access": entryDisplay,
				"moderation":         modDisplay,
			}
			summary := fmt.Sprintf(
				"Create Google Meet space on %s (access_type=%s, entry_point_access=%s, moderation=%s).",
				formatAccountDisplay(acc), accessDisplay, entryDisplay, modDisplay,
			)
			if cfg.AccessType == "OPEN" {
				details["external_access_warning"] = "WARNING: OPEN allows anyone with the link outside your organization to join directly without asking."
				summary += " WARNING: OPEN access allows external people outside your organization to join without asking."
			}

			return sdkmcp.Preview{
				Summary: summary,
				Details: details,
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			cfg, err := parseSpaceConfigArgs(call)
			if err != nil {
				return nil, err
			}

			rawCfg, _ := buildSpaceConfigPayload(cfg)
			res, _, err := acc.Client.meet.CreateSpace(ctx, meet.CreateSpaceParams{
				Config: rawCfg,
			})
			if err != nil {
				return nil, mapWriteError(err)
			}

			created, ok := parseSpaceObject(res.Data)
			if !ok {
				return nil, sdkmcp.UncertainOutcomeError(
					errors.New("missing space name in CreateSpace response"),
					0,
					"Google Meet space creation returned no space identifier; inspect recent spaces before retrying.",
				)
			}
			out := map[string]any{
				"account":             acc.Alias,
				"space":               formatSpaceOutput(created),
				"applied_access_type": displaySettingValue(created.AccessType, "unknown"),
			}
			if strings.EqualFold(strings.TrimSpace(created.AccessType), "OPEN") {
				out["external_access_warning"] = "WARNING: Google Meet created this space with OPEN access; anyone with the link outside your organization can join without asking."
			}
			return out, nil
		},
	}
}

// toolUpdateSpace updates an existing Google Meet space configuration under
// explicit confirmation showing before and after values.
func toolUpdateSpace(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "update_space",
		Group:               GroupSpacesWrite,
		Default:             false,
		Description:         "Update access type, entry point access, or moderation of an existing Google Meet space. Reads current settings and shows before/after in confirmation.",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Update a Google Meet space", true),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":            map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"space_name":         map[string]any{"type": "string", "description": "Space resource name (spaces/<id> or <id>)."},
				"access_type":        map[string]any{"type": "string", "enum": []string{"OPEN", "TRUSTED", "RESTRICTED"}, "description": "New access type (OPEN, TRUSTED, or RESTRICTED)."},
				"entry_point_access": map[string]any{"type": "string", "enum": []string{"ALL", "CREATOR_APP_ONLY"}, "description": "New entry point access (ALL or CREATOR_APP_ONLY)."},
				"moderation":         map[string]any{"type": "string", "enum": []string{"ON", "OFF"}, "description": "New host moderation mode (ON or OFF)."},
			},
			"required":             []string{"space_name"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			rawSpace, err := call.String("space_name")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			spaceName, _, err := normalizeResourceName("space_name", rawSpace, "spaces/")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			cfg, err := parseSpaceConfigArgs(call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			_, mask := buildSpaceConfigPayload(cfg)
			if len(mask) == 0 {
				return sdkmcp.Preview{}, sdkmcp.NewToolError(
					"invalid_arguments",
					"At least one configuration field (access_type, entry_point_access, or moderation) must be provided.",
					"Specify at least one field to update on the space.",
				)
			}

			current, err := fetchSpaceForPreview(ctx, acc.Client.meet, spaceName)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			if !hasEffectiveSpaceChange(current, cfg) {
				return sdkmcp.Preview{}, sdkmcp.NewToolError(
					"invalid_arguments",
					fmt.Sprintf("Space %q already has the requested configuration values; no change would be made.", spaceName),
					"Provide at least one configuration value different from the current setting.",
				)
			}

			details := map[string]any{
				"account":    formatAccountDisplay(acc),
				"space_name": spaceName,
			}
			var changes []string
			if current.MeetingCode != "" {
				details["meeting_code"] = sdkmcp.QuotePreviewLabel(sdkmcp.MaskSensitiveText(current.MeetingCode))
			}
			if cfg.AccessType != "" {
				ch := fmt.Sprintf("%s -> %s", displaySettingValue(current.AccessType, "unknown"), cfg.AccessType)
				details["access_type"] = ch
				changes = append(changes, "access_type: "+ch)
			}
			if cfg.EntryPointAccess != "" {
				ch := fmt.Sprintf("%s -> %s", displaySettingValue(current.EntryPointAccess, "unknown"), cfg.EntryPointAccess)
				details["entry_point_access"] = ch
				changes = append(changes, "entry_point_access: "+ch)
			}
			if cfg.Moderation != "" {
				ch := fmt.Sprintf("%s -> %s", displaySettingValue(current.Moderation, "unknown"), cfg.Moderation)
				details["moderation"] = ch
				changes = append(changes, "moderation: "+ch)
			}

			summary := fmt.Sprintf("Update Google Meet space %s on %s (%s).", spaceName, formatAccountDisplay(acc), strings.Join(changes, "; "))
			if current.ActiveConferenceRecord != "" {
				details["active_conference_warning"] = fmt.Sprintf("WARNING: an active conference (%s) is currently in progress in this space.", current.ActiveConferenceRecord)
				summary += fmt.Sprintf(" WARNING: an active conference (%s) is currently in progress in this space.", current.ActiveConferenceRecord)
			}
			if cfg.AccessType == "OPEN" && current.AccessType != "OPEN" {
				details["external_access_warning"] = "WARNING: space will become OPEN to external guests with the link."
				summary += " WARNING: Changing access type to OPEN allows external people outside your organization to join without asking."
			}

			return sdkmcp.Preview{
				Summary: summary,
				Details: details,
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			rawSpace, err := call.String("space_name")
			if err != nil {
				return nil, err
			}
			spaceName, _, err := normalizeResourceName("space_name", rawSpace, "spaces/")
			if err != nil {
				return nil, err
			}
			cfg, err := parseSpaceConfigArgs(call)
			if err != nil {
				return nil, err
			}
			rawCfg, mask := buildSpaceConfigPayload(cfg)
			if len(mask) == 0 {
				return nil, sdkmcp.NewToolError(
					"invalid_arguments",
					"At least one configuration field (access_type, entry_point_access, or moderation) must be provided.",
					"Specify at least one field to update on the space.",
				)
			}

			current, fetchErr := fetchSpaceForPreview(ctx, acc.Client.meet, spaceName)
			if fetchErr != nil {
				return nil, fetchErr
			}
			if !hasEffectiveSpaceChange(current, cfg) {
				return nil, sdkmcp.NewToolError(
					"invalid_arguments",
					fmt.Sprintf("Space %q already has the requested configuration values; no change would be made.", spaceName),
					"Provide at least one configuration value different from the current setting.",
				)
			}

			res, _, err := acc.Client.meet.UpdateSpace(ctx, meet.UpdateSpaceParams{
				Name:       spaceName,
				Config:     rawCfg,
				UpdateMask: strings.Join(mask, ","),
			})
			if err != nil {
				return nil, mapWriteError(err)
			}

			updated, ok := parseSpaceObject(res.Data)
			if !ok || updated.Name != spaceName {
				return nil, sdkmcp.UncertainOutcomeError(
					errors.New("missing or mismatched space name in UpdateSpace response"),
					0,
					fmt.Sprintf("Google Meet space update for %s returned a missing or mismatched identifier; call meet_get_space before retrying.", spaceName),
				)
			}
			if applyErr := verifyAppliedSpaceConfig(updated, cfg); applyErr != nil {
				return nil, sdkmcp.UncertainOutcomeError(
					applyErr,
					0,
					fmt.Sprintf("Google Meet space update for %s did not confirm the requested configuration (%v); call meet_get_space before retrying.", spaceName, applyErr),
				)
			}
			return map[string]any{
				"account":        acc.Alias,
				"space":          formatSpaceOutput(updated),
				"updated_fields": mask,
			}, nil
		},
	}
}
