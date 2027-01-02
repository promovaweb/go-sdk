package youtubemcp

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	youtube "github.com/promovaweb/go-sdk/connectors/composio/youtube"
)

// writeTools builds the optional non-destructive write tool group ("write",
// disabled by default; requires sdkmcp.AllowWrite() and sdkmcp.WithGroups("write")).
func writeTools(reg *AccountRegistry) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		toolCreatePlaylist(reg),
		toolUpdatePlaylist(reg),
		toolAddVideoToPlaylist(reg),
		toolUpdateVideoMetadata(reg),
	}
}

// createPlaylistInput holds validated parameters for youtube_create_playlist.
type createPlaylistInput struct {
	// Title is the new playlist title (1..150 characters).
	Title string
	// Description is the optional playlist description (0..5000 characters).
	Description string
	// PrivacyStatus is the target privacy status (default "private").
	PrivacyStatus string
}

// parseCreatePlaylistInput parses and validates arguments for youtube_create_playlist.
func parseCreatePlaylistInput(call sdkmcp.ToolCall) (createPlaylistInput, error) {
	title, err := call.RequiredString("title")
	if err != nil {
		return createPlaylistInput{}, err
	}
	title = strings.TrimSpace(title)
	if err = validateMaxRunes("title", title, maxPlaylistTitleRunes); err != nil {
		return createPlaylistInput{}, err
	}
	desc, err := call.String("description")
	if err != nil {
		return createPlaylistInput{}, err
	}
	if err = validateMaxRunes("description", desc, maxPlaylistDescriptionRunes); err != nil {
		return createPlaylistInput{}, err
	}
	rawPrivacy, err := call.String("privacy_status")
	if err != nil {
		return createPlaylistInput{}, err
	}
	privacy := "private"
	if strings.TrimSpace(rawPrivacy) != "" {
		privacy, err = validatePrivacyStatus("privacy_status", rawPrivacy)
		if err != nil {
			return createPlaylistInput{}, err
		}
	}
	return createPlaylistInput{
		Title:         title,
		Description:   desc,
		PrivacyStatus: privacy,
	}, nil
}

// toolCreatePlaylist creates a new YouTube playlist with human confirmation.
func toolCreatePlaylist(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "create_playlist",
		Group:               GroupWrite,
		Default:             false,
		Description:         "Create a new YouTube playlist (defaults to private). Requires human confirmation.",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Create YouTube playlist", false),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":        map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"title":          map[string]any{"type": "string", "description": "Playlist title (max 150 characters)."},
				"description":    map[string]any{"type": "string", "description": "Optional playlist description (max 5000 characters)."},
				"privacy_status": map[string]any{"type": "string", "description": "Playlist visibility: private (default), unlisted, or public."},
			},
			"required":             []string{"title"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			in, err := parseCreatePlaylistInput(call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			var b strings.Builder
			fmt.Fprintf(&b, "Create YouTube playlist on account %s\n", formatAccountDisplay(acc))
			fmt.Fprintf(&b, "Title: %s\n", sdkmcp.QuotePreviewLabel(in.Title))
			fmt.Fprintf(&b, "Privacy: %s\n", in.PrivacyStatus)
			if in.PrivacyStatus == "public" {
				b.WriteString("WARNING: This playlist will be PUBLIC on the internet.\n")
			}
			if in.Description != "" {
				fmt.Fprintf(&b, "%s\n", sdkmcp.FormatPreviewBody("Description", in.Description))
			}
			return sdkmcp.Preview{
				Summary: strings.TrimSpace(b.String()),
				Details: map[string]any{
					"account":        acc.Alias,
					"title":          in.Title,
					"description":    in.Description,
					"privacy_status": in.PrivacyStatus,
				},
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			in, err := parseCreatePlaylistInput(call)
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.youtube.CreatePlaylist(ctx, youtube.CreatePlaylistParams{
				Title:         in.Title,
				Description:   in.Description,
				PrivacyStatus: in.PrivacyStatus,
			})
			if err != nil {
				return nil, mapWriteError(err, "youtube_list_playlists")
			}
			obj := unwrapResponseData(res.Data)
			playlistID := firstJSONString(obj, "id", "playlistId", "playlist_id")
			if strings.TrimSpace(playlistID) == "" {
				return nil, &sdkmcp.ToolError{
					Code:      "uncertain_outcome",
					Message:   "Playlist creation completed without returning a confirmable playlist ID.",
					Hint:      "Check youtube_list_playlists before retrying.",
					Retryable: false,
				}
			}
			return map[string]any{
				"account":        acc.Alias,
				"playlist_id":    playlistID,
				"title":          sdkmcp.Untrusted("youtube_playlist_title", in.Title),
				"privacy_status": in.PrivacyStatus,
				"created":        true,
			}, nil
		},
	}
}

// updatePlaylistInput holds validated parameters for youtube_update_playlist.
type updatePlaylistInput struct {
	// PlaylistID is the target playlist ID.
	PlaylistID string
	// Title is the optional new title.
	Title *string
	// Description is the optional new description.
	Description *string
	// PrivacyStatus is the optional new privacy status.
	PrivacyStatus *string
}

// parseUpdatePlaylistInput parses and validates arguments for youtube_update_playlist.
func parseUpdatePlaylistInput(call sdkmcp.ToolCall) (updatePlaylistInput, error) {
	playlistID, err := call.RequiredString("playlist_id")
	if err != nil {
		return updatePlaylistInput{}, err
	}
	playlistID = strings.TrimSpace(playlistID)
	titlePtr, err := call.StringPtr("title")
	if err != nil {
		return updatePlaylistInput{}, err
	}
	descPtr, err := call.StringPtr("description")
	if err != nil {
		return updatePlaylistInput{}, err
	}
	privPtr, err := call.StringPtr("privacy_status")
	if err != nil {
		return updatePlaylistInput{}, err
	}
	if titlePtr == nil && descPtr == nil && privPtr == nil {
		return updatePlaylistInput{}, sdkmcp.NewToolError(
			"invalid_argument",
			"Provide at least one field to update: \"title\", \"description\", or \"privacy_status\".",
			"Specify one or more fields to change on the playlist.",
		)
	}
	var out updatePlaylistInput
	out.PlaylistID = playlistID
	if titlePtr != nil {
		t := strings.TrimSpace(*titlePtr)
		if t == "" {
			return updatePlaylistInput{}, sdkmcp.NewToolError("invalid_argument", "Parameter \"title\" must not be empty.", "Provide a non-empty playlist title.")
		}
		if err := validateMaxRunes("title", t, maxPlaylistTitleRunes); err != nil {
			return updatePlaylistInput{}, err
		}
		out.Title = &t
	}
	if descPtr != nil {
		d := *descPtr
		if err := validateMaxRunes("description", d, maxPlaylistDescriptionRunes); err != nil {
			return updatePlaylistInput{}, err
		}
		out.Description = &d
	}
	if privPtr != nil {
		p, err := validatePrivacyStatus("privacy_status", *privPtr)
		if err != nil {
			return updatePlaylistInput{}, err
		}
		out.PrivacyStatus = &p
	}
	return out, nil
}

// toolUpdatePlaylist updates a YouTube playlist while preserving all unmodified
// snippet and status fields (because playlists.update replaces the sent part).
func toolUpdatePlaylist(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "update_playlist",
		Group:               GroupWrite,
		Default:             false,
		Description:         "Update a YouTube playlist's title, description, or privacy status while preserving all unmodified fields. Requires human confirmation.",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Update YouTube playlist", true),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":        map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"playlist_id":    map[string]any{"type": "string", "description": "YouTube playlist ID to update."},
				"title":          map[string]any{"type": "string", "description": "New playlist title (max 150 characters)."},
				"description":    map[string]any{"type": "string", "description": "New playlist description (max 5000 characters)."},
				"privacy_status": map[string]any{"type": "string", "description": "New playlist visibility: private, unlisted, or public."},
			},
			"required":             []string{"playlist_id"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			in, err := parseUpdatePlaylistInput(call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			pl, err := fetchPlaylistForPreview(ctx, acc.Client.youtube, in.PlaylistID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			ownChannelID, err := fetchOwnChannelID(ctx, acc.Client.youtube)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			if strings.TrimSpace(pl.ChannelID) == "" || pl.ChannelID != ownChannelID {
				return sdkmcp.Preview{}, sdkmcp.NewToolError(
					"forbidden",
					fmt.Sprintf("Playlist %q belongs to channel %q, not to the authenticated channel %q.", pl.ID, pl.ChannelID, ownChannelID),
					"Only playlists owned by your connected YouTube channel can be updated.",
				)
			}

			changes := 0
			var diff strings.Builder
			details := map[string]any{
				"account":     acc.Alias,
				"playlist_id": pl.ID,
			}
			if in.Title != nil && *in.Title != pl.Title {
				changes++
				fmt.Fprintf(&diff, "Title: %s -> %s\n", sdkmcp.QuotePreviewLabel(pl.Title), sdkmcp.QuotePreviewLabel(*in.Title))
				details["title_before"] = pl.Title
				details["title_after"] = *in.Title
			}
			if in.Description != nil && *in.Description != pl.Description {
				changes++
				fmt.Fprintf(&diff, "%s\n%s\n", sdkmcp.FormatPreviewBody("Description (before)", pl.Description), sdkmcp.FormatPreviewBody("Description (after)", *in.Description))
				details["description_before"] = pl.Description
				details["description_after"] = *in.Description
			}
			effectivePrivacy := pl.PrivacyStatus
			if in.PrivacyStatus != nil && *in.PrivacyStatus != pl.PrivacyStatus {
				changes++
				effectivePrivacy = *in.PrivacyStatus
				fmt.Fprintf(&diff, "Privacy: %s -> %s\n", pl.PrivacyStatus, *in.PrivacyStatus)
				details["privacy_before"] = pl.PrivacyStatus
				details["privacy_after"] = *in.PrivacyStatus
			}
			if changes == 0 {
				return sdkmcp.Preview{}, sdkmcp.NewToolError(
					"invalid_argument",
					"Playlist already has the requested field values; nothing to change.",
					"Provide at least one different value to update.",
				)
			}

			var b strings.Builder
			fmt.Fprintf(&b, "Update YouTube playlist %s (%s) on account %s\n", sdkmcp.QuotePreviewLabel(pl.Title), pl.ID, formatAccountDisplay(acc))
			b.WriteString(diff.String())
			if effectivePrivacy == "public" {
				b.WriteString("WARNING: This playlist is or will be PUBLIC on the internet.\n")
			}
			b.WriteString("All other existing playlist fields will be preserved.")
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
			in, err := parseUpdatePlaylistInput(call)
			if err != nil {
				return nil, err
			}
			pl, err := fetchPlaylistForPreview(ctx, acc.Client.youtube, in.PlaylistID)
			if err != nil {
				return nil, err
			}
			ownChannelID, err := fetchOwnChannelID(ctx, acc.Client.youtube)
			if err != nil {
				return nil, err
			}
			if strings.TrimSpace(pl.ChannelID) == "" || pl.ChannelID != ownChannelID {
				return nil, sdkmcp.NewToolError(
					"forbidden",
					fmt.Sprintf("Playlist %q belongs to channel %q, not to the authenticated channel %q.", pl.ID, pl.ChannelID, ownChannelID),
					"Only playlists owned by your connected YouTube channel can be updated.",
				)
			}

			// Preserve all existing snippet and status keys so playlists.update
			// does not wipe unmodified properties.
			snippetMap := maps.Clone(pl.RawSnippet)
			snippetMap["title"] = pl.Title
			snippetMap["description"] = pl.Description
			if in.Title != nil {
				snippetMap["title"] = *in.Title
			}
			if in.Description != nil {
				snippetMap["description"] = *in.Description
			}
			snippetRaw, _ := json.Marshal(snippetMap)

			statusMap := maps.Clone(pl.RawStatus)
			if pl.PrivacyStatus != "" {
				statusMap["privacyStatus"] = pl.PrivacyStatus
			}
			if in.PrivacyStatus != nil {
				statusMap["privacyStatus"] = *in.PrivacyStatus
			}
			statusRaw, _ := json.Marshal(statusMap)

			res, _, err := acc.Client.youtube.UpdatePlaylist(ctx, youtube.UpdatePlaylistParams{
				ID:      pl.ID,
				Part:    "snippet,status",
				Snippet: snippetRaw,
				Status:  statusRaw,
			})
			if err != nil {
				return nil, mapWriteError(err, "youtube_list_playlists")
			}
			obj := unwrapResponseData(res.Data)
			if retID := firstJSONString(obj, "id"); retID != "" && retID != pl.ID {
				return nil, &sdkmcp.ToolError{
					Code:      "uncertain_outcome",
					Message:   fmt.Sprintf("YouTube returned playlist ID %q instead of updated %q.", retID, pl.ID),
					Hint:      "Inspect youtube_list_playlists before retrying.",
					Retryable: false,
				}
			}
			return map[string]any{
				"account":     acc.Alias,
				"playlist_id": pl.ID,
				"updated":     true,
			}, nil
		},
	}
}

// addVideoToPlaylistInput holds validated parameters for youtube_add_video_to_playlist.
type addVideoToPlaylistInput struct {
	// PlaylistID is the target playlist ID.
	PlaylistID string
	// VideoID is the YouTube video ID to add.
	VideoID string
	// Position is the optional zero-based insertion index.
	Position *int64
}

// parseAddVideoToPlaylistInput parses and validates arguments for youtube_add_video_to_playlist.
func parseAddVideoToPlaylistInput(call sdkmcp.ToolCall) (addVideoToPlaylistInput, error) {
	playlistID, err := call.RequiredString("playlist_id")
	if err != nil {
		return addVideoToPlaylistInput{}, err
	}
	videoID, err := call.RequiredString("video_id")
	if err != nil {
		return addVideoToPlaylistInput{}, err
	}
	posPtr, err := call.IntPtr("position")
	if err != nil {
		return addVideoToPlaylistInput{}, err
	}
	var pos64 *int64
	if posPtr != nil {
		if *posPtr < 0 {
			return addVideoToPlaylistInput{}, sdkmcp.NewToolError("invalid_argument", "Parameter \"position\" must be >= 0.", "Pass a non-negative zero-based position.")
		}
		v := int64(*posPtr)
		pos64 = &v
	}
	return addVideoToPlaylistInput{
		PlaylistID: strings.TrimSpace(playlistID),
		VideoID:    strings.TrimSpace(videoID),
		Position:   pos64,
	}, nil
}

// toolAddVideoToPlaylist adds a video to an existing YouTube playlist with confirmation.
func toolAddVideoToPlaylist(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "add_video_to_playlist",
		Group:               GroupWrite,
		Default:             false,
		Description:         "Add a YouTube video to a playlist. Resolves both video and playlist names in the preview. Requires human confirmation.",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Add video to YouTube playlist", false),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":     map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"playlist_id": map[string]any{"type": "string", "description": "Target YouTube playlist ID."},
				"video_id":    map[string]any{"type": "string", "description": "YouTube video ID to add."},
				"position":    map[string]any{"type": "integer", "description": "Optional zero-based insertion position."},
			},
			"required":             []string{"playlist_id", "video_id"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			in, err := parseAddVideoToPlaylistInput(call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			pl, err := fetchPlaylistForPreview(ctx, acc.Client.youtube, in.PlaylistID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			vid, err := fetchVideoForPreview(ctx, acc.Client.youtube, in.VideoID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			var b strings.Builder
			fmt.Fprintf(&b, "Add video to playlist on account %s\n", formatAccountDisplay(acc))
			fmt.Fprintf(&b, "Video: %s (%s)\n", sdkmcp.QuotePreviewLabel(vid.Title), vid.ID)
			fmt.Fprintf(&b, "Playlist: %s (%s, visibility: %s)\n", sdkmcp.QuotePreviewLabel(pl.Title), pl.ID, pl.PrivacyStatus)
			details := map[string]any{
				"account":        acc.Alias,
				"playlist_id":    pl.ID,
				"playlist_title": pl.Title,
				"video_id":       vid.ID,
				"video_title":    vid.Title,
			}
			if in.Position != nil {
				fmt.Fprintf(&b, "Position: %d\n", *in.Position)
				details["position"] = *in.Position
			}
			if pl.PrivacyStatus == "public" {
				b.WriteString("WARNING: Target playlist is PUBLIC on the internet.\n")
			}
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
			in, err := parseAddVideoToPlaylistInput(call)
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.youtube.AddVideoToPlaylist(ctx, youtube.AddVideoToPlaylistParams{
				PlaylistID: in.PlaylistID,
				VideoID:    in.VideoID,
				Position:   in.Position,
			})
			if err != nil {
				return nil, mapWriteError(err, "youtube_list_playlist_items")
			}
			obj := unwrapResponseData(res.Data)
			itemID := firstJSONString(obj, "id", "playlistItemId", "playlist_item_id")
			if strings.TrimSpace(itemID) == "" {
				return nil, &sdkmcp.ToolError{
					Code:      "uncertain_outcome",
					Message:   "Add video to playlist completed without returning a confirmable playlist item ID.",
					Hint:      "Check youtube_list_playlist_items before retrying.",
					Retryable: false,
				}
			}
			return map[string]any{
				"account":          acc.Alias,
				"playlist_id":      in.PlaylistID,
				"video_id":         in.VideoID,
				"playlist_item_id": itemID,
				"added":            true,
			}, nil
		},
	}
}

// updateVideoMetadataInput holds validated parameters for youtube_update_video_metadata.
type updateVideoMetadataInput struct {
	// VideoID is the target YouTube video ID.
	VideoID string
	// Title is the optional new video title (1..100 characters).
	Title *string
	// Description is the optional new video description (1..5000 characters).
	Description *string
	// CategoryID is the optional new category ID.
	CategoryID *string
	// Tags is the optional new list of tags (non-empty, combined <= 500 characters).
	Tags []string
	// HasTags reports whether tags was explicitly supplied.
	HasTags bool
}

// parseUpdateVideoMetadataInput parses and validates arguments for youtube_update_video_metadata.
func parseUpdateVideoMetadataInput(call sdkmcp.ToolCall) (updateVideoMetadataInput, error) {
	videoID, err := call.RequiredString("video_id")
	if err != nil {
		return updateVideoMetadataInput{}, err
	}
	titlePtr, err := call.StringPtr("title")
	if err != nil {
		return updateVideoMetadataInput{}, err
	}
	descPtr, err := call.StringPtr("description")
	if err != nil {
		return updateVideoMetadataInput{}, err
	}
	catPtr, err := call.StringPtr("category_id")
	if err != nil {
		return updateVideoMetadataInput{}, err
	}
	var tags []string
	rawArgs := decodeJSONObject(call.RawArguments)
	_, hasTags := rawArgs["tags"]
	if hasTags {
		tags, err = call.StringSlice("tags")
		if err != nil {
			return updateVideoMetadataInput{}, err
		}
		if len(tags) == 0 {
			return updateVideoMetadataInput{}, sdkmcp.NewToolError(
				"invalid_argument",
				"Clearing \"tags\" to an empty list is not supported because empty tag slices are omitted by the YouTube update call.",
				"Pass at least one tag, or omit \"tags\" to preserve existing tags.",
			)
		}
		tags, err = validateVideoTags(tags)
		if err != nil {
			return updateVideoMetadataInput{}, err
		}
	}
	if titlePtr == nil && descPtr == nil && catPtr == nil && !hasTags {
		return updateVideoMetadataInput{}, sdkmcp.NewToolError(
			"invalid_argument",
			"Provide at least one field to update: \"title\", \"description\", \"category_id\", or \"tags\".",
			"Specify one or more metadata fields to change.",
		)
	}
	out := updateVideoMetadataInput{
		VideoID: strings.TrimSpace(videoID),
		Tags:    tags,
		HasTags: hasTags,
	}
	if titlePtr != nil {
		t := strings.TrimSpace(*titlePtr)
		if t == "" {
			return updateVideoMetadataInput{}, sdkmcp.NewToolError("invalid_argument", "Parameter \"title\" must not be empty.", "Provide a non-empty video title.")
		}
		if err := validateMaxRunes("title", t, maxVideoTitleRunes); err != nil {
			return updateVideoMetadataInput{}, err
		}
		if err := validateNoAngleBrackets("title", t); err != nil {
			return updateVideoMetadataInput{}, err
		}
		out.Title = &t
	}
	if descPtr != nil {
		d := *descPtr
		if d == "" {
			return updateVideoMetadataInput{}, sdkmcp.NewToolError(
				"invalid_argument",
				"Clearing \"description\" to empty is not supported because empty strings are omitted by the YouTube update call.",
				"Provide a non-empty description, or omit \"description\" to preserve the current description.",
			)
		}
		if err := validateMaxRunes("description", d, maxVideoDescriptionRunes); err != nil {
			return updateVideoMetadataInput{}, err
		}
		if err := validateNoAngleBrackets("description", d); err != nil {
			return updateVideoMetadataInput{}, err
		}
		out.Description = &d
	}
	if catPtr != nil {
		c := strings.TrimSpace(*catPtr)
		if c == "" {
			return updateVideoMetadataInput{}, sdkmcp.NewToolError("invalid_argument", "Parameter \"category_id\" must not be empty.", "Provide a valid YouTube category ID.")
		}
		out.CategoryID = &c
	}
	return out, nil
}

// toolUpdateVideoMetadata updates a video's title, description, category, or
// tags without sending privacy_status, surfaces uncontrolled settings that may
// be reset by videos.update, and re-reads the video afterward to report any
// unrequested changes.
func toolUpdateVideoMetadata(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "update_video_metadata",
		Group:               GroupWrite,
		Default:             false,
		Description:         "Update a YouTube video's title, description, category_id, or tags without sending privacy_status. Lists uncontrolled settings (license, embeddable, publicStatsViewable, defaultAudioLanguage, publishAt) in the preview and re-reads the video afterward to report any unrequested changes. Refuses videos from other channels. Requires human confirmation.",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Update YouTube video metadata", true),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":     map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"video_id":    map[string]any{"type": "string", "description": "YouTube video ID to update."},
				"title":       map[string]any{"type": "string", "description": "New video title (max 100 characters; '<' and '>' not allowed)."},
				"description": map[string]any{"type": "string", "description": "New video description (max 5000 characters; '<' and '>' not allowed)."},
				"category_id": map[string]any{"type": "string", "description": "New YouTube category ID."},
				"tags": map[string]any{
					"type":        "array",
					"items":       map[string]any{"type": "string"},
					"description": "New video tags (combined max 500 characters).",
				},
			},
			"required":             []string{"video_id"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			in, err := parseUpdateVideoMetadataInput(call)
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

			changes := 0
			var diff strings.Builder
			details := map[string]any{
				"account":  acc.Alias,
				"video_id": vid.ID,
			}
			if in.Title != nil && *in.Title != vid.Title {
				changes++
				fmt.Fprintf(&diff, "Title: %s -> %s\n", sdkmcp.QuotePreviewLabel(vid.Title), sdkmcp.QuotePreviewLabel(*in.Title))
				details["title_before"] = vid.Title
				details["title_after"] = *in.Title
			}
			if in.Description != nil && *in.Description != vid.Description {
				changes++
				fmt.Fprintf(&diff, "%s\n%s\n", sdkmcp.FormatPreviewBody("Description (before)", vid.Description), sdkmcp.FormatPreviewBody("Description (after)", *in.Description))
				details["description_before"] = vid.Description
				details["description_after"] = *in.Description
			}
			if in.CategoryID != nil && *in.CategoryID != vid.CategoryID {
				changes++
				fmt.Fprintf(&diff, "Category ID: %s -> %s\n", vid.CategoryID, *in.CategoryID)
				details["category_before"] = vid.CategoryID
				details["category_after"] = *in.CategoryID
			}
			if in.HasTags && !slices.Equal(in.Tags, vid.Tags) {
				changes++
				fmt.Fprintf(&diff, "Tags: %s -> %s\n", formatQuotedList(vid.Tags), formatQuotedList(in.Tags))
				details["tags_before"] = vid.Tags
				details["tags_after"] = in.Tags
			}
			if changes == 0 {
				return sdkmcp.Preview{}, sdkmcp.NewToolError(
					"invalid_argument",
					"Video already has the requested metadata values; nothing to change.",
					"Provide at least one different value to update.",
				)
			}

			var b strings.Builder
			fmt.Fprintf(&b, "Update YouTube video metadata for %s (%s) on account %s\n", sdkmcp.QuotePreviewLabel(vid.Title), vid.ID, formatAccountDisplay(acc))
			fmt.Fprintf(&b, "Current visibility (unchanged): %s\n", vid.PrivacyStatus)
			b.WriteString(diff.String())
			if vid.PrivacyStatus == "public" {
				b.WriteString("WARNING: This video is PUBLIC on the internet; metadata changes are immediately visible.\n")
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
			in, err := parseUpdateVideoMetadataInput(call)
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

			// Re-send existing snippet fields we control and omit privacy_status
			// so this tool never touches the status part unnecessarily.
			params := youtube.UpdateVideoParams{
				VideoID:     vid.ID,
				Title:       vid.Title,
				Description: vid.Description,
				CategoryID:  vid.CategoryID,
				Tags:        slices.Clone(vid.Tags),
			}
			requested := map[string]bool{}
			if in.Title != nil {
				params.Title = *in.Title
				requested["title"] = true
			}
			if in.Description != nil {
				params.Description = *in.Description
				requested["description"] = true
			}
			if in.CategoryID != nil {
				params.CategoryID = *in.CategoryID
				requested["category_id"] = true
			}
			if in.HasTags {
				params.Tags = slices.Clone(in.Tags)
				requested["tags"] = true
			}

			res, _, err := acc.Client.youtube.UpdateVideo(ctx, params)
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
				"account":  acc.Alias,
				"video_id": vid.ID,
				"updated":  true,
			}
			attachPostUpdateVideoCheck(ctx, acc.Client.youtube, vid, requested, out)
			return out, nil
		},
	}
}
