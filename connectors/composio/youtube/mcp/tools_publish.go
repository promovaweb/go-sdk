package youtubemcp

import (
	"context"
	"fmt"
	"slices"
	"strings"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	youtube "github.com/promovaweb/go-sdk/connectors/composio/youtube"
)

// publishTools builds the isolated "publish" tool group (disabled by default;
// enable with WithPublish(), sdkmcp.AllowWrite(), and sdkmcp.WithGroups("publish")).
func publishTools(reg *AccountRegistry) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		toolSetVideoPrivacy(reg),
	}
}

// setVideoPrivacyInput holds validated parameters for youtube_set_video_privacy.
type setVideoPrivacyInput struct {
	// VideoID is the target YouTube video ID.
	VideoID string
	// PrivacyStatus is the target visibility ("private", "unlisted", or "public").
	PrivacyStatus string
}

// parseSetVideoPrivacyInput parses and validates arguments for youtube_set_video_privacy.
func parseSetVideoPrivacyInput(call sdkmcp.ToolCall) (setVideoPrivacyInput, error) {
	videoID, err := call.RequiredString("video_id")
	if err != nil {
		return setVideoPrivacyInput{}, err
	}
	rawPrivacy, err := call.RequiredString("privacy_status")
	if err != nil {
		return setVideoPrivacyInput{}, err
	}
	privacy, err := validatePrivacyStatus("privacy_status", rawPrivacy)
	if err != nil {
		return setVideoPrivacyInput{}, err
	}
	return setVideoPrivacyInput{
		VideoID:       strings.TrimSpace(videoID),
		PrivacyStatus: privacy,
	}, nil
}

// toolSetVideoPrivacy changes a video's visibility/publication status in the
// isolated "publish" group, surfaces uncontrolled settings that may be reset
// by videos.update, and re-reads the video afterward to report any unrequested
// changes.
func toolSetVideoPrivacy(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "set_video_privacy",
		Group:               GroupPublish,
		Default:             false,
		Description:         "Change a YouTube video's privacy/publication status (private, unlisted, or public). Lists uncontrolled settings (license, embeddable, publicStatsViewable, defaultAudioLanguage, publishAt) in the preview and re-reads the video afterward to report any unrequested changes. Refuses videos from other channels. Requires human confirmation.",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Change YouTube video privacy status", true),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":        map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"video_id":       map[string]any{"type": "string", "description": "YouTube video ID to update."},
				"privacy_status": map[string]any{"type": "string", "description": "New visibility: private, unlisted, or public."},
			},
			"required":             []string{"video_id", "privacy_status"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			in, err := parseSetVideoPrivacyInput(call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			vid, err := fetchVideoForPreview(ctx, acc.Client.youtube, in.VideoID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			if err := verifyVideoBelongsToOwnChannel(ctx, acc.Client.youtube, vid); err != nil {
				return sdkmcp.Preview{}, err
			}
			if strings.EqualFold(vid.PrivacyStatus, in.PrivacyStatus) {
				return sdkmcp.Preview{}, sdkmcp.NewToolError(
					"invalid_argument",
					fmt.Sprintf("Video %q is already %q; nothing to change.", vid.ID, vid.PrivacyStatus),
					"Choose a different privacy_status.",
				)
			}

			var b strings.Builder
			fmt.Fprintf(&b, "Change YouTube video visibility on account %s\n", formatAccountDisplay(acc))
			fmt.Fprintf(&b, "Video: %s (%s)\n", sdkmcp.QuotePreviewLabel(vid.Title), vid.ID)
			fmt.Fprintf(&b, "Privacy: %s -> %s\n", vid.PrivacyStatus, in.PrivacyStatus)
			details := map[string]any{
				"account":        acc.Alias,
				"video_id":       vid.ID,
				"video_title":    vid.Title,
				"privacy_before": vid.PrivacyStatus,
				"privacy_after":  in.PrivacyStatus,
			}
			if vid.PublishAt != "" {
				fmt.Fprintf(&b, "Scheduled publishAt: %s\n", vid.PublishAt)
				details["publish_at"] = vid.PublishAt
			}
			if in.PrivacyStatus == "public" {
				b.WriteString("WARNING: This video will become PUBLIC on the internet and visible to anyone.\n")
			}
			appendUncontrolledVideoFieldsNotice(&b, details, vid)
			return sdkmcp.Preview{
				Summary: strings.TrimSpace(b.String()),
				Details: details,
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			in, err := parseSetVideoPrivacyInput(call)
			if err != nil {
				return nil, err
			}
			vid, err := fetchVideoForPreview(ctx, acc.Client.youtube, in.VideoID)
			if err != nil {
				return nil, err
			}
			if err = verifyVideoBelongsToOwnChannel(ctx, acc.Client.youtube, vid); err != nil {
				return nil, err
			}

			// Preserve existing snippet fields while changing privacy_status.
			res, _, err := acc.Client.youtube.UpdateVideo(ctx, youtube.UpdateVideoParams{
				VideoID:       vid.ID,
				Title:         vid.Title,
				Description:   vid.Description,
				CategoryID:    vid.CategoryID,
				Tags:          slices.Clone(vid.Tags),
				PrivacyStatus: in.PrivacyStatus,
			})
			if err != nil {
				return nil, mapWriteError(err, "youtube_get_video_details")
			}
			obj := unwrapResponseData(res.Data)
			if retID := firstJSONString(obj, "id"); retID != "" && retID != vid.ID {
				return nil, &sdkmcp.ToolError{
					Code:      "uncertain_outcome",
					Message:   fmt.Sprintf("YouTube returned video ID %q instead of updated %q.", retID, vid.ID),
					Hint:      "Inspect youtube_get_video_details before retrying.",
					Retryable: false,
				}
			}
			out := map[string]any{
				"account":                 acc.Alias,
				"video_id":                vid.ID,
				"previous_privacy_status": vid.PrivacyStatus,
				"privacy_status":          in.PrivacyStatus,
				"updated":                 true,
			}
			if vid.PublishAt != "" {
				out["previous_publish_at"] = vid.PublishAt
			}
			attachPostUpdateVideoCheck(ctx, acc.Client.youtube, vid, map[string]bool{"privacy_status": true}, out)
			return out, nil
		},
	}
}
