package youtubemcp

import (
	"context"
	"fmt"
	"strings"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	youtube "github.com/promovaweb/go-sdk/connectors/composio/youtube"
)

// deleteTools builds the isolated "delete" tool group (disabled by default;
// enable with WithDelete(), sdkmcp.AllowDelete(), and sdkmcp.WithGroups("delete")).
func deleteTools(reg *AccountRegistry) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		toolDeleteVideo(reg),
		toolDeletePlaylist(reg),
		toolDeletePlaylistItem(reg),
		toolDeleteComment(reg),
	}
}

// toolDeleteVideo permanently deletes a YouTube video owned by the connected channel.
func toolDeleteVideo(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "delete_video",
		Group:               GroupDelete,
		Default:             false,
		Description:         "PERMANENTLY delete a YouTube video owned by the connected channel. Refuses videos from other channels. Requires human confirmation.",
		Permission:          sdkmcp.PermissionDelete,
		RequireConfirmation: true,
		Annotations:         sdkmcp.DestructiveAnnotations("Permanently delete YouTube video", false),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":  map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"video_id": map[string]any{"type": "string", "description": "YouTube video ID to permanently delete."},
			},
			"required":             []string{"video_id"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			videoID, err := call.RequiredString("video_id")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			videoID = strings.TrimSpace(videoID)
			vid, err := fetchVideoForPreview(ctx, acc.Client.youtube, videoID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			if err := verifyVideoBelongsToOwnChannel(ctx, acc.Client.youtube, vid); err != nil {
				return sdkmcp.Preview{}, err
			}
			var b strings.Builder
			fmt.Fprintf(&b, "PERMANENTLY DELETE YouTube video on account %s\n", formatAccountDisplay(acc))
			fmt.Fprintf(&b, "Video: %s (%s)\n", sdkmcp.QuotePreviewLabel(vid.Title), vid.ID)
			fmt.Fprintf(&b, "Visibility: %s\n", vid.PrivacyStatus)
			details := map[string]any{
				"account":        acc.Alias,
				"video_id":       vid.ID,
				"video_title":    vid.Title,
				"privacy_status": vid.PrivacyStatus,
			}
			if vid.ViewCount != nil {
				fmt.Fprintf(&b, "Views that will be lost: %d\n", *vid.ViewCount)
				details["views_lost"] = *vid.ViewCount
			} else {
				b.WriteString("Views: unknown\n")
			}
			if vid.CommentCount != nil {
				fmt.Fprintf(&b, "Comments that will be lost: %d\n", *vid.CommentCount)
				details["comments_lost"] = *vid.CommentCount
			}
			b.WriteString("WARNING: This action is irreversible; the video, its URL, views, and comments cannot be recovered.")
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
			videoID, err := call.RequiredString("video_id")
			if err != nil {
				return nil, err
			}
			videoID = strings.TrimSpace(videoID)
			vid, err := fetchVideoForPreview(ctx, acc.Client.youtube, videoID)
			if err != nil {
				return nil, err
			}
			if err = verifyVideoBelongsToOwnChannel(ctx, acc.Client.youtube, vid); err != nil {
				return nil, err
			}
			res, _, err := acc.Client.youtube.DeleteVideo(ctx, youtube.DeleteVideoParams{
				VideoID:       vid.ID,
				ConfirmDelete: true,
			})
			if err != nil {
				return nil, mapWriteError(err, "youtube_get_video_details")
			}
			// Empty data with successful:true confirms deletion in Composio.
			obj := unwrapResponseData(res.Data)
			if retID := firstJSONString(obj, "id", "videoId"); retID != "" && retID != vid.ID {
				return nil, &sdkmcp.ToolError{
					Code:      "uncertain_outcome",
					Message:   fmt.Sprintf("YouTube returned video ID %q instead of deleted %q.", retID, vid.ID),
					Hint:      "Inspect youtube_get_video_details before retrying.",
					Retryable: false,
				}
			}
			return map[string]any{
				"account":  acc.Alias,
				"video_id": vid.ID,
				"deleted":  true,
			}, nil
		},
	}
}

// toolDeletePlaylist permanently deletes a YouTube playlist owned by the connected channel.
func toolDeletePlaylist(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "delete_playlist",
		Group:               GroupDelete,
		Default:             false,
		Description:         "PERMANENTLY delete a YouTube playlist owned by the connected channel. Shows playlist title and item count in the preview. Requires human confirmation.",
		Permission:          sdkmcp.PermissionDelete,
		RequireConfirmation: true,
		Annotations:         sdkmcp.DestructiveAnnotations("Permanently delete YouTube playlist", false),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":     map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"playlist_id": map[string]any{"type": "string", "description": "YouTube playlist ID to permanently delete."},
			},
			"required":             []string{"playlist_id"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			playlistID, err := call.RequiredString("playlist_id")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			playlistID = strings.TrimSpace(playlistID)
			pl, err := fetchPlaylistForPreview(ctx, acc.Client.youtube, playlistID)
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
					"Only playlists owned by your connected YouTube channel can be deleted.",
				)
			}
			var b strings.Builder
			fmt.Fprintf(&b, "PERMANENTLY DELETE YouTube playlist on account %s\n", formatAccountDisplay(acc))
			fmt.Fprintf(&b, "Playlist: %s (%s)\n", sdkmcp.QuotePreviewLabel(pl.Title), pl.ID)
			fmt.Fprintf(&b, "Visibility: %s\n", pl.PrivacyStatus)
			details := map[string]any{
				"account":        acc.Alias,
				"playlist_id":    pl.ID,
				"playlist_title": pl.Title,
				"privacy_status": pl.PrivacyStatus,
			}
			if pl.ItemCount != nil {
				fmt.Fprintf(&b, "Playlist entries that will be removed: %d (underlying videos remain on YouTube)\n", *pl.ItemCount)
				details["item_count"] = *pl.ItemCount
			} else {
				b.WriteString("Playlist entries: unknown (underlying videos remain on YouTube)\n")
			}
			b.WriteString("WARNING: This action is irreversible; the playlist itself cannot be recovered.")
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
			playlistID, err := call.RequiredString("playlist_id")
			if err != nil {
				return nil, err
			}
			playlistID = strings.TrimSpace(playlistID)
			pl, err := fetchPlaylistForPreview(ctx, acc.Client.youtube, playlistID)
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
					"Only playlists owned by your connected YouTube channel can be deleted.",
				)
			}
			res, _, err := acc.Client.youtube.DeletePlaylist(ctx, youtube.DeletePlaylistParams{
				ID:            pl.ID,
				ConfirmDelete: true,
			})
			if err != nil {
				return nil, mapWriteError(err, "youtube_list_playlists")
			}
			obj := unwrapResponseData(res.Data)
			if retID := firstJSONString(obj, "id", "playlistId"); retID != "" && retID != pl.ID {
				return nil, &sdkmcp.ToolError{
					Code:      "uncertain_outcome",
					Message:   fmt.Sprintf("YouTube returned playlist ID %q instead of deleted %q.", retID, pl.ID),
					Hint:      "Inspect youtube_list_playlists before retrying.",
					Retryable: false,
				}
			}
			return map[string]any{
				"account":     acc.Alias,
				"playlist_id": pl.ID,
				"deleted":     true,
			}, nil
		},
	}
}

// fetchPlaylistItemByID locates playlistItemID inside playlistID so the preview
// displays the playlist name and video title being removed.
func fetchPlaylistItemByID(ctx context.Context, cli *youtube.Client, playlistID, playlistItemID string) (string, string, error) {
	var pageToken string
	for range 10 {
		res, _, err := cli.ListPlaylistItems(ctx, youtube.ListPlaylistItemsParams{
			PlaylistID: playlistID,
			Part:       "snippet,contentDetails",
			MaxResults: int64Ptr(50),
			PageToken:  pageToken,
		})
		if err != nil {
			return "", "", mapReadError(err)
		}
		obj := unwrapResponseData(res.Data)
		items := decodeJSONObjectSlice(obj, "items")
		for _, item := range items {
			if firstJSONString(item, "id") == playlistItemID {
				snippet := decodeJSONObject(item["snippet"])
				contentDetails := decodeJSONObject(item["contentDetails"])
				resourceID := decodeJSONObject(snippet["resourceId"])
				videoID := firstJSONString(contentDetails, "videoId", "video_id")
				if videoID == "" {
					videoID = firstJSONString(resourceID, "videoId", "video_id")
				}
				return videoID, firstJSONString(snippet, "title"), nil
			}
		}
		pageToken = firstJSONString(obj, "nextPageToken", "next_page_token")
		if pageToken == "" {
			break
		}
	}
	return "", "", sdkmcp.NewToolError(
		"not_found",
		fmt.Sprintf("Playlist item %q was not found in playlist %q.", playlistItemID, playlistID),
		"Verify playlist_id and playlist_item_id using youtube_list_playlist_items.",
	)
}

// toolDeletePlaylistItem removes one item from a YouTube playlist with confirmation.
func toolDeletePlaylistItem(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "delete_playlist_item",
		Group:               GroupDelete,
		Default:             false,
		Description:         "Remove a video entry (playlist_item_id) from a YouTube playlist (the video itself is not deleted). Resolves playlist and video names in the preview. Requires human confirmation.",
		Permission:          sdkmcp.PermissionDelete,
		RequireConfirmation: true,
		Annotations:         sdkmcp.DestructiveAnnotations("Remove item from YouTube playlist", false),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":          map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"playlist_id":      map[string]any{"type": "string", "description": "YouTube playlist ID containing the item."},
				"playlist_item_id": map[string]any{"type": "string", "description": "YouTube playlist item ID to remove."},
			},
			"required":             []string{"playlist_id", "playlist_item_id"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			playlistID, err := call.RequiredString("playlist_id")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			itemID, err := call.RequiredString("playlist_item_id")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			playlistID = strings.TrimSpace(playlistID)
			itemID = strings.TrimSpace(itemID)
			pl, err := fetchPlaylistForPreview(ctx, acc.Client.youtube, playlistID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			videoID, videoTitle, err := fetchPlaylistItemByID(ctx, acc.Client.youtube, playlistID, itemID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			var b strings.Builder
			fmt.Fprintf(&b, "Remove item from YouTube playlist on account %s\n", formatAccountDisplay(acc))
			fmt.Fprintf(&b, "Playlist: %s (%s)\n", sdkmcp.QuotePreviewLabel(pl.Title), pl.ID)
			fmt.Fprintf(&b, "Playlist item: %s (video %s, %s)\n", itemID, videoID, sdkmcp.QuotePreviewLabel(videoTitle))
			b.WriteString("The video itself remains on YouTube; only this playlist entry is removed.")
			return sdkmcp.Preview{
				Summary: strings.TrimSpace(b.String()),
				Details: map[string]any{
					"account":          acc.Alias,
					"playlist_id":      pl.ID,
					"playlist_title":   pl.Title,
					"playlist_item_id": itemID,
					"video_id":         videoID,
					"video_title":      videoTitle,
				},
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			playlistID, err := call.RequiredString("playlist_id")
			if err != nil {
				return nil, err
			}
			itemID, err := call.RequiredString("playlist_item_id")
			if err != nil {
				return nil, err
			}
			playlistID = strings.TrimSpace(playlistID)
			itemID = strings.TrimSpace(itemID)
			res, _, err := acc.Client.youtube.DeletePlaylistItem(ctx, youtube.DeletePlaylistItemParams{
				ID: itemID,
			})
			if err != nil {
				return nil, mapWriteError(err, "youtube_list_playlist_items")
			}
			obj := unwrapResponseData(res.Data)
			if retID := firstJSONString(obj, "id"); retID != "" && retID != itemID {
				return nil, &sdkmcp.ToolError{
					Code:      "uncertain_outcome",
					Message:   fmt.Sprintf("YouTube returned playlist item ID %q instead of deleted %q.", retID, itemID),
					Hint:      "Inspect youtube_list_playlist_items before retrying.",
					Retryable: false,
				}
			}
			return map[string]any{
				"account":          acc.Alias,
				"playlist_id":      playlistID,
				"playlist_item_id": itemID,
				"deleted":          true,
			}, nil
		},
	}
}

// toolDeleteComment permanently deletes a YouTube comment (and any replies if top-level).
func toolDeleteComment(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "delete_comment",
		Group:               GroupDelete,
		Default:             false,
		Description:         "PERMANENTLY delete a YouTube comment. Shows author, comment text, and how many replies will also be deleted. Requires human confirmation.",
		Permission:          sdkmcp.PermissionDelete,
		RequireConfirmation: true,
		Annotations:         sdkmcp.DestructiveAnnotations("Permanently delete YouTube comment", false),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":    map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"comment_id": map[string]any{"type": "string", "description": "YouTube comment ID to permanently delete."},
			},
			"required":             []string{"comment_id"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			commentID, err := call.RequiredString("comment_id")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			commentID = strings.TrimSpace(commentID)
			c, err := fetchCommentForPreview(ctx, acc.Client.youtube, commentID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			var b strings.Builder
			fmt.Fprintf(&b, "PERMANENTLY DELETE YouTube comment %s on account %s\n", c.ID, formatAccountDisplay(acc))
			if c.Author != "" {
				fmt.Fprintf(&b, "Author: %s\n", sdkmcp.QuotePreviewLabel(c.Author))
			}
			fmt.Fprintf(&b, "%s\n", sdkmcp.FormatPreviewBody("Comment text", c.Text))
			details := map[string]any{
				"account":    acc.Alias,
				"comment_id": c.ID,
				"author":     c.Author,
				"text":       c.Text,
			}
			if c.IsTopLevel {
				if c.TotalReplyCount != nil {
					fmt.Fprintf(&b, "Replies that will also be permanently deleted: %d\n", *c.TotalReplyCount)
					details["replies_lost"] = *c.TotalReplyCount
				} else {
					b.WriteString("Replies that will also be permanently deleted: unknown (reply count unavailable)\n")
				}
			}
			b.WriteString("WARNING: This action is irreversible; the comment and any replies cannot be recovered.")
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
			commentID, err := call.RequiredString("comment_id")
			if err != nil {
				return nil, err
			}
			commentID = strings.TrimSpace(commentID)
			res, _, err := acc.Client.youtube.DeleteComment(ctx, youtube.DeleteCommentParams{
				ID: commentID,
			})
			if err != nil {
				return nil, mapWriteError(err, "youtube_list_comments")
			}
			obj := unwrapResponseData(res.Data)
			if retID := firstJSONString(obj, "id"); retID != "" && retID != commentID {
				return nil, &sdkmcp.ToolError{
					Code:      "uncertain_outcome",
					Message:   fmt.Sprintf("YouTube returned comment ID %q instead of deleted %q.", retID, commentID),
					Hint:      "Inspect youtube_list_comments before retrying.",
					Retryable: false,
				}
			}
			return map[string]any{
				"account":    acc.Alias,
				"comment_id": commentID,
				"deleted":    true,
			}, nil
		},
	}
}
