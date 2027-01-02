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

// conferenceControlTools builds the isolated destructive conference_control
// group tools.
func conferenceControlTools(reg *AccountRegistry) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		toolEndActiveConference(reg),
	}
}

// extractParticipantPreviewName returns a human-readable, masked display label
// for one participant object in a confirmation preview.
func extractParticipantPreviewName(obj map[string]json.RawMessage) string {
	for _, key := range []string{"signedinUser", "signedin_user", "anonymousUser", "anonymous_user", "phoneUser", "phone_user"} {
		if sub := nestedJSONObject(obj, key); sub != nil {
			if name := firstJSONString(sub, "displayName", "display_name"); name != "" {
				return sdkmcp.QuotePreviewLabel(sdkmcp.MaskSensitiveText(name))
			}
		}
	}
	if id := firstJSONString(obj, "name"); id != "" {
		return sdkmcp.QuotePreviewLabel(sdkmcp.MaskSensitiveText(id))
	}
	return `"unknown participant"`
}

// fetchActiveParticipantLabels reads only participants still present in
// conferenceRecord (requesting filter "latest_end_time IS NULL" and also
// excluding any returned participant carrying a non-empty latestEndTime),
// returning masked display names and whether more pages exist.
func fetchActiveParticipantLabels(ctx context.Context, cli *meet.Client, conferenceRecord string) ([]string, bool, error) {
	res, _, err := cli.ListParticipants(ctx, meet.ListParticipantsParams{
		Parent:   conferenceRecord,
		Filter:   "latest_end_time IS NULL",
		PageSize: int64Ptr(50),
	})
	if err != nil {
		return nil, false, mapReadError(err)
	}
	objs, nextToken, ok := extractListObjects(res.Data, "participants", "items")
	if !ok {
		return nil, false, errors.New("unrecognized participants payload")
	}
	labels := make([]string, 0, len(objs))
	for _, obj := range objs {
		if firstJSONString(obj, "latestEndTime", "latest_end_time") != "" {
			continue
		}
		labels = append(labels, extractParticipantPreviewName(obj))
	}
	return labels, nextToken != "", nil
}

// confirmEndActiveConferenceResponse checks that the EndActiveConference
// response confirms termination of spaceName. When Google Meet returns an
// empty JSON object {} without an explicit confirmation flag, it re-reads the
// space to verify that activeConferenceRecord is no longer active; otherwise
// it returns false so the caller reports uncertain_outcome.
func confirmEndActiveConferenceResponse(
	ctx context.Context,
	cli *meet.Client,
	raw json.RawMessage,
	spaceName string,
	activeConferenceRecord string,
) bool {
	obj := unwrapObject(raw, "data", "response_data")
	if obj == nil {
		return false
	}
	if gotSpace := strings.TrimSpace(firstJSONString(obj, "space_name", "name")); gotSpace != "" && gotSpace != spaceName {
		return false
	}
	if endedRaw, ok := obj["ended"]; ok {
		var ended bool
		if json.Unmarshal(endedRaw, &ended) != nil || !ended {
			return false
		}
		return true
	}
	if okRaw, ok := obj["ok"]; ok {
		var isOK bool
		if json.Unmarshal(okRaw, &isOK) != nil || !isOK {
			return false
		}
		return true
	}
	if len(obj) == 0 {
		after, err := fetchSpaceForPreview(ctx, cli, spaceName)
		return err == nil && after.ActiveConferenceRecord != activeConferenceRecord
	}
	return false
}

// toolEndActiveConference ends an active Google Meet conference immediately
// under destructive confirmation showing the space and active participants.
func toolEndActiveConference(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "end_active_conference",
		Group:               GroupConferenceControl,
		Default:             false,
		Description:         "Immediately end the active conference in a Google Meet space, disconnecting all current participants. Requires destructive confirmation.",
		Permission:          sdkmcp.PermissionDelete,
		RequireConfirmation: true,
		Annotations:         sdkmcp.DestructiveAnnotations("End an active Google Meet conference", false),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":    map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"space_name": map[string]any{"type": "string", "description": "Space resource name (spaces/<id> or <id>)."},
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

			space, err := fetchSpaceForPreview(ctx, acc.Client.meet, spaceName)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			if space.ActiveConferenceRecord == "" {
				return sdkmcp.Preview{}, sdkmcp.NewToolError(
					"not_found",
					fmt.Sprintf("Space %q has no active conference to end.", spaceName),
					"Call meet_get_space to verify whether a meeting is currently active.",
				)
			}

			details := map[string]any{
				"account":           formatAccountDisplay(acc),
				"space_name":        spaceName,
				"active_conference": space.ActiveConferenceRecord,
				"impact":            "Destructive: immediately ends the active meeting and disconnects all participants still in the room.",
			}
			if space.MeetingCode != "" {
				details["meeting_code"] = sdkmcp.QuotePreviewLabel(sdkmcp.MaskSensitiveText(space.MeetingCode))
			}

			names, hasMore, pErr := fetchActiveParticipantLabels(ctx, acc.Client.meet, space.ActiveConferenceRecord)
			switch {
			case pErr != nil:
				details["participants_to_disconnect"] = "unknown (could not list active participants)"
			case len(names) == 0 && !hasMore:
				details["participants_to_disconnect"] = "none currently in the room"
			case len(names) == 0 && hasMore:
				details["participants_to_disconnect"] = "unknown count (truncated; more active participants exist on subsequent pages)"
			case hasMore:
				details["participants_to_disconnect"] = fmt.Sprintf("%d+: %s (truncated; more active participants exist on subsequent pages)", len(names), strings.Join(names, ", "))
			default:
				details["participants_to_disconnect"] = fmt.Sprintf("%d: %s", len(names), strings.Join(names, ", "))
			}

			return sdkmcp.Preview{
				Summary: fmt.Sprintf("Destructive: end active Google Meet conference %s in %s on %s, immediately disconnecting all participants.", space.ActiveConferenceRecord, spaceName, formatAccountDisplay(acc)),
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

			space, err := fetchSpaceForPreview(ctx, acc.Client.meet, spaceName)
			if err != nil {
				return nil, err
			}
			if space.ActiveConferenceRecord == "" {
				return nil, sdkmcp.NewToolError(
					"not_found",
					fmt.Sprintf("Space %q has no active conference to end.", spaceName),
					"Call meet_get_space to verify whether a meeting is currently active.",
				)
			}

			res, _, err := acc.Client.meet.EndActiveConference(ctx, meet.EndActiveConferenceParams{
				SpaceName: spaceName,
			})
			if err != nil {
				return nil, mapWriteError(err)
			}
			if !confirmEndActiveConferenceResponse(ctx, acc.Client.meet, res.Data, spaceName, space.ActiveConferenceRecord) {
				return nil, sdkmcp.UncertainOutcomeError(
					errors.New("EndActiveConference response did not confirm termination"),
					0,
					fmt.Sprintf("Could not confirm that conference %s in %s ended; call meet_get_space before retrying.", space.ActiveConferenceRecord, spaceName),
				)
			}
			return map[string]any{
				"account":           acc.Alias,
				"space_name":        spaceName,
				"active_conference": space.ActiveConferenceRecord,
				"ended":             true,
			}, nil
		},
	}
}
