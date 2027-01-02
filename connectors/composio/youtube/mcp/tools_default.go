package youtubemcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	youtube "github.com/promovaweb/go-sdk/connectors/composio/youtube"
)

// defaultTools builds the read-only default YouTube profile (12 tools, <= 14).
func defaultTools(reg *AccountRegistry) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		toolListAccounts(reg),
		toolListChannels(reg),
		toolGetChannelStatistics(reg),
		toolListChannelVideos(reg),
		toolGetVideoDetails(reg),
		toolSearch(reg),
		toolListPlaylists(reg),
		toolListPlaylistItems(reg),
		toolListComments(reg),
		toolListCommentReplies(reg),
		toolQueryAnalytics(reg),
		toolListCaptionTracks(reg),
	}
}

// toolListAccounts lists registered YouTube accounts for the authenticated user.
func toolListAccounts(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_accounts",
		Group:       GroupDefault,
		Default:     true,
		Description: "List the YouTube accounts registered for the authenticated user (aliases and labels only; no secrets).",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("List registered YouTube accounts"),
		InputSchema: mustSchema(map[string]any{
			"type":                 "object",
			"properties":           map[string]any{},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			_ = ctx
			summaries := reg.List(call.Identity.Subject)
			items := make([]map[string]any, 0, len(summaries))
			for _, s := range summaries {
				items = append(items, map[string]any{
					"alias": s.Alias,
					"label": s.Label,
				})
			}
			return map[string]any{
				"accounts": items,
				"count":    len(items),
				"complete": true,
			}, nil
		},
	}
}

// toolListChannels lists channels owned by the authenticated user or matching an ID or handle.
func toolListChannels(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_channels",
		Group:       GroupDefault,
		Default:     true,
		Description: "List YouTube channels (defaults to the authenticated user's own channel, or filter by channel_id or handle). Titles and descriptions are marked as Untrusted.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("List YouTube channels"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":    map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"channel_id": map[string]any{"type": "string", "description": "Specific YouTube channel ID to fetch."},
				"handle":     map[string]any{"type": "string", "description": "YouTube channel handle (e.g. @channel)."},
				"limit":      map[string]any{"type": "integer", "description": "Maximum channels to return (1-50, default 20)."},
				"page_token": map[string]any{"type": "string", "description": "Pagination token from a previous response."},
			},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			limit, err := resolveBoundedLimit(call)
			if err != nil {
				return nil, err
			}
			channelID, err := call.String("channel_id")
			if err != nil {
				return nil, err
			}
			handle, err := call.String("handle")
			if err != nil {
				return nil, err
			}
			pageToken, err := call.String("page_token")
			if err != nil {
				return nil, err
			}
			channelID = strings.TrimSpace(channelID)
			handle = strings.TrimSpace(handle)
			if channelID != "" && handle != "" {
				return nil, sdkmcp.NewToolError(
					"invalid_argument",
					"Specify either \"channel_id\" or \"handle\", not both.",
					"Pass only one channel selector or omit both to list your own channel.",
				)
			}

			params := youtube.ListChannelsParams{
				Part:       "snippet,statistics,contentDetails",
				MaxResults: int64Ptr(int64(limit)),
				PageToken:  pageToken,
			}
			switch {
			case channelID != "":
				params.ID = channelID
			case handle != "":
				params.ForHandle = handle
			default:
				params.Mine = boolPtr(true)
			}

			res, _, err := acc.Client.youtube.ListChannels(ctx, params)
			if err != nil {
				return nil, mapReadError(err)
			}
			obj := unwrapResponseData(res.Data)
			rawItems := decodeJSONObjectSlice(obj, "items", "channels")
			channels := make([]map[string]any, 0, len(rawItems))
			for _, item := range rawItems {
				id := firstJSONString(item, "id")
				if channelID != "" {
					if err := requireExactID("channel", channelID, id, "Verify the channel_id using youtube_list_channels or youtube_search."); err != nil {
						return nil, err
					}
				}
				snippet := decodeJSONObject(item["snippet"])
				stats := decodeJSONObject(item["statistics"])
				entry := map[string]any{
					"channel_id": id,
				}
				if u := untrustedField("youtube_channel_title", firstJSONString(snippet, "title")); u != nil {
					entry["title"] = u
				}
				if u := untrustedField("youtube_channel_description", firstJSONString(snippet, "description")); u != nil {
					entry["description"] = u
				}
				if u := untrustedField("youtube_channel_custom_url", firstJSONString(snippet, "customUrl", "custom_url")); u != nil {
					entry["custom_url"] = u
				}
				if published := firstJSONString(snippet, "publishedAt", "published_at"); published != "" {
					entry["published_at"] = published
				}
				if s := extractChannelStats(stats); len(s) > 0 {
					entry["statistics"] = s
				}
				channels = append(channels, entry)
			}
			if channelID != "" && len(channels) == 0 {
				return nil, sdkmcp.NewToolError(
					"not_found",
					fmt.Sprintf("YouTube channel %q was not found.", channelID),
					"Verify the channel_id using youtube_list_channels or youtube_search.",
				)
			}

			nextToken := firstJSONString(obj, "nextPageToken", "next_page_token")
			return map[string]any{
				"account":         acc.Alias,
				"channels":        channels,
				"count":           len(channels),
				"next_page_token": nextToken,
				"complete":        nextToken == "",
			}, nil
		},
	}
}

// extractChannelStats extracts only explicitly reported channel counters so
// unknown totals never turn into zero.
func extractChannelStats(stats map[string]json.RawMessage) map[string]any {
	out := map[string]any{}
	if stats == nil {
		return out
	}
	if v := firstJSONInt64Ptr(stats, "viewCount", "view_count"); v != nil {
		out["view_count"] = *v
	}
	if v := firstJSONInt64Ptr(stats, "subscriberCount", "subscriber_count"); v != nil {
		out["subscriber_count"] = *v
	}
	if v := firstJSONBoolPtr(stats, "hiddenSubscriberCount", "hidden_subscriber_count"); v != nil {
		out["hidden_subscriber_count"] = *v
	}
	if v := firstJSONInt64Ptr(stats, "videoCount", "video_count"); v != nil {
		out["video_count"] = *v
	}
	return out
}

// toolGetChannelStatistics returns statistics for the authenticated channel or a specified channel.
func toolGetChannelStatistics(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_channel_statistics",
		Group:       GroupDefault,
		Default:     true,
		Description: "Get statistics for the authenticated YouTube channel or a specified channel_id or handle. Unknown counters are omitted rather than reported as zero.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Get YouTube channel statistics"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":    map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"channel_id": map[string]any{"type": "string", "description": "Specific YouTube channel ID to inspect."},
				"handle":     map[string]any{"type": "string", "description": "YouTube channel handle (e.g. @channel)."},
			},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			channelID, err := call.String("channel_id")
			if err != nil {
				return nil, err
			}
			handle, err := call.String("handle")
			if err != nil {
				return nil, err
			}
			channelID = strings.TrimSpace(channelID)
			handle = strings.TrimSpace(handle)
			if channelID != "" && handle != "" {
				return nil, sdkmcp.NewToolError(
					"invalid_argument",
					"Specify either \"channel_id\" or \"handle\", not both.",
					"Pass only one channel selector or omit both to inspect your own channel.",
				)
			}

			params := youtube.GetChannelStatisticsParams{
				Part: "snippet,statistics",
			}
			switch {
			case channelID != "":
				params.ID = channelID
			case handle != "":
				params.ForHandle = handle
			default:
				params.Mine = boolPtr(true)
			}

			res, _, err := acc.Client.youtube.GetChannelStatistics(ctx, params)
			if err != nil {
				return nil, mapReadError(err)
			}
			obj := unwrapResponseData(res.Data)
			rawItems := decodeJSONObjectSlice(obj, "items", "channels")
			if len(rawItems) == 0 {
				return nil, sdkmcp.NewToolError(
					"not_found",
					"No YouTube channel statistics were returned.",
					"Verify the channel_id or handle using youtube_list_channels.",
				)
			}
			item := rawItems[0]
			returnedID := firstJSONString(item, "id")
			if channelID != "" {
				if err := requireExactID("channel", channelID, returnedID, "Verify the channel_id using youtube_list_channels."); err != nil {
					return nil, err
				}
			} else if strings.TrimSpace(returnedID) == "" {
				return nil, sdkmcp.NewToolError(
					"not_found",
					"YouTube returned channel statistics without a channel ID.",
					"Verify the connected account using youtube_list_channels.",
				)
			}

			snippet := decodeJSONObject(item["snippet"])
			stats := decodeJSONObject(item["statistics"])
			out := map[string]any{
				"account":    acc.Alias,
				"channel_id": returnedID,
				"statistics": extractChannelStats(stats),
			}
			if u := untrustedField("youtube_channel_title", firstJSONString(snippet, "title")); u != nil {
				out["title"] = u
			}
			return out, nil
		},
	}
}

// toolListChannelVideos lists videos uploaded to the authenticated channel or a given channel_id.
func toolListChannelVideos(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_channel_videos",
		Group:       GroupDefault,
		Default:     true,
		Description: "List videos from the authenticated YouTube channel or a specified channel_id. Titles and descriptions are marked as Untrusted.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("List YouTube channel videos"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":    map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"channel_id": map[string]any{"type": "string", "description": "YouTube channel ID (omit to list videos from your own channel)."},
				"limit":      map[string]any{"type": "integer", "description": "Maximum videos to return (1-50, default 20)."},
				"page_token": map[string]any{"type": "string", "description": "Pagination token from a previous response."},
			},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			limit, err := resolveBoundedLimit(call)
			if err != nil {
				return nil, err
			}
			channelID, err := call.String("channel_id")
			if err != nil {
				return nil, err
			}
			pageToken, err := call.String("page_token")
			if err != nil {
				return nil, err
			}
			channelID = strings.TrimSpace(channelID)

			params := youtube.ListChannelVideosParams{
				Part:       "snippet,contentDetails",
				MaxResults: int64Ptr(int64(limit)),
				PageToken:  pageToken,
			}
			if channelID != "" {
				params.ChannelID = channelID
			} else {
				params.Mine = boolPtr(true)
			}

			res, _, err := acc.Client.youtube.ListChannelVideos(ctx, params)
			if err != nil {
				return nil, mapReadError(err)
			}
			obj := unwrapResponseData(res.Data)
			rawItems := decodeJSONObjectSlice(obj, "items", "videos")
			videos := make([]map[string]any, 0, len(rawItems))
			for _, item := range rawItems {
				snippet := decodeJSONObject(item["snippet"])
				contentDetails := decodeJSONObject(item["contentDetails"])
				resourceID := decodeJSONObject(snippet["resourceId"])
				videoID := firstJSONString(contentDetails, "videoId", "video_id")
				if videoID == "" {
					videoID = firstJSONString(resourceID, "videoId", "video_id")
				}
				if videoID == "" {
					videoID = firstJSONString(item, "videoId", "video_id", "id")
				}
				entry := map[string]any{
					"video_id":   videoID,
					"channel_id": firstJSONString(snippet, "channelId", "channel_id"),
				}
				if u := untrustedField("youtube_video_title", firstJSONString(snippet, "title")); u != nil {
					entry["title"] = u
				}
				if u := untrustedField("youtube_video_description", firstJSONString(snippet, "description")); u != nil {
					entry["description"] = u
				}
				if u := untrustedField("youtube_channel_title", firstJSONString(snippet, "channelTitle", "channel_title")); u != nil {
					entry["channel_title"] = u
				}
				if published := firstJSONString(snippet, "publishedAt", "published_at"); published != "" {
					entry["published_at"] = published
				}
				videos = append(videos, entry)
			}

			nextToken := firstJSONString(obj, "nextPageToken", "next_page_token")
			return map[string]any{
				"account":         acc.Alias,
				"videos":          videos,
				"count":           len(videos),
				"next_page_token": nextToken,
				"complete":        nextToken == "",
			}, nil
		},
	}
}

// toolGetVideoDetails fetches metadata, status, and statistics for one or more video IDs.
func toolGetVideoDetails(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_video_details",
		Group:       GroupDefault,
		Default:     true,
		Description: "Get metadata, privacy status, duration, and statistics for one or more YouTube video IDs. Rejects empty or mismatched video IDs.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Get YouTube video details"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"video_ids": map[string]any{
					"type":        "array",
					"items":       map[string]any{"type": "string"},
					"description": "One to 50 YouTube video IDs to retrieve.",
				},
			},
			"required":             []string{"video_ids"},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			rawIDs, err := call.StringSlice("video_ids")
			if err != nil {
				return nil, err
			}
			requested := make([]string, 0, len(rawIDs))
			requestedSet := make(map[string]struct{}, len(rawIDs))
			for _, id := range rawIDs {
				trimmed := strings.TrimSpace(id)
				if _, seen := requestedSet[trimmed]; !seen {
					requestedSet[trimmed] = struct{}{}
					requested = append(requested, trimmed)
				}
			}
			if len(requested) == 0 || len(requested) > maxListLimit {
				return nil, sdkmcp.NewToolError(
					"invalid_argument",
					fmt.Sprintf("Parameter \"video_ids\" must contain between 1 and %d non-empty video IDs.", maxListLimit),
					"Pass at least one valid YouTube video ID.",
				)
			}

			res, _, err := acc.Client.youtube.GetVideoDetailsBatch(ctx, youtube.GetVideoDetailsBatchParams{
				ID:    requested,
				Parts: []string{"snippet", "statistics", "status", "contentDetails"},
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			obj := unwrapResponseData(res.Data)
			rawItems := decodeJSONObjectSlice(obj, "items", "videos")
			foundSet := make(map[string]struct{}, len(rawItems))
			videos := make([]map[string]any, 0, len(rawItems))
			for _, item := range rawItems {
				id := firstJSONString(item, "id")
				if strings.TrimSpace(id) == "" {
					return nil, sdkmcp.NewToolError(
						"not_found",
						"YouTube returned a video entry without an ID.",
						"Verify the requested video_ids using youtube_list_channel_videos or youtube_search.",
					)
				}
				if _, ok := requestedSet[id]; !ok {
					return nil, sdkmcp.NewToolError(
						"not_found",
						fmt.Sprintf("YouTube returned unexpected video ID %q not present in requested video_ids.", id),
						"Verify the requested video_ids using youtube_list_channel_videos or youtube_search.",
					)
				}
				foundSet[id] = struct{}{}

				snippet := decodeJSONObject(item["snippet"])
				status := decodeJSONObject(item["status"])
				contentDetails := decodeJSONObject(item["contentDetails"])
				stats := decodeJSONObject(item["statistics"])

				entry := map[string]any{
					"video_id":   id,
					"channel_id": firstJSONString(snippet, "channelId", "channel_id"),
				}
				if u := untrustedField("youtube_video_title", firstJSONString(snippet, "title")); u != nil {
					entry["title"] = u
				}
				if u := untrustedField("youtube_video_description", firstJSONString(snippet, "description")); u != nil {
					entry["description"] = u
				}
				if u := untrustedField("youtube_channel_title", firstJSONString(snippet, "channelTitle", "channel_title")); u != nil {
					entry["channel_title"] = u
				}
				if published := firstJSONString(snippet, "publishedAt", "published_at"); published != "" {
					entry["published_at"] = published
				}
				if cat := firstJSONString(snippet, "categoryId", "category_id"); cat != "" {
					entry["category_id"] = cat
				}
				if rawTags := firstJSONStringSlice(snippet, "tags"); len(rawTags) > 0 {
					tags := make([]any, 0, len(rawTags))
					for _, t := range rawTags {
						if u := untrustedField("youtube_video_tag", t); u != nil {
							tags = append(tags, u)
						}
					}
					entry["tags"] = tags
				}
				if priv := firstJSONString(status, "privacyStatus", "privacy_status"); priv != "" {
					entry["privacy_status"] = priv
				}
				if pubAt := firstJSONString(status, "publishAt", "publish_at"); pubAt != "" {
					entry["publish_at"] = pubAt
				}
				if dur := firstJSONString(contentDetails, "duration"); dur != "" {
					entry["duration"] = dur
				}
				if s := extractVideoStats(stats); len(s) > 0 {
					entry["statistics"] = s
				}
				videos = append(videos, entry)
			}

			missing := make([]string, 0)
			for _, id := range requested {
				if _, ok := foundSet[id]; !ok {
					missing = append(missing, id)
				}
			}
			return map[string]any{
				"account":     acc.Alias,
				"videos":      videos,
				"count":       len(videos),
				"missing_ids": missing,
				"complete":    true,
			}, nil
		},
	}
}

// extractVideoStats extracts only explicitly reported video counters so unknown
// totals never become zero.
func extractVideoStats(stats map[string]json.RawMessage) map[string]any {
	out := map[string]any{}
	if stats == nil {
		return out
	}
	if v := firstJSONInt64Ptr(stats, "viewCount", "view_count"); v != nil {
		out["view_count"] = *v
	}
	if v := firstJSONInt64Ptr(stats, "likeCount", "like_count"); v != nil {
		out["like_count"] = *v
	}
	if v := firstJSONInt64Ptr(stats, "commentCount", "comment_count"); v != nil {
		out["comment_count"] = *v
	}
	return out
}

// toolSearch searches YouTube videos, channels, and playlists.
func toolSearch(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "search",
		Group:       GroupDefault,
		Default:     true,
		Description: "Search YouTube videos, channels, or playlists by query. Titles and descriptions are marked as Untrusted.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Search YouTube"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":    map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"query":      map[string]any{"type": "string", "description": "Search query text."},
				"type":       map[string]any{"type": "string", "description": "Comma-separated resource types: video, channel, playlist."},
				"channel_id": map[string]any{"type": "string", "description": "Restrict results to a specific YouTube channel ID."},
				"order":      map[string]any{"type": "string", "description": "Sort order (e.g. relevance, date, viewCount, rating, title)."},
				"limit":      map[string]any{"type": "integer", "description": "Maximum results to return (1-50, default 20)."},
				"page_token": map[string]any{"type": "string", "description": "Pagination token from a previous response."},
			},
			"required":             []string{"query"},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			query, err := call.RequiredString("query")
			if err != nil {
				return nil, err
			}
			limit, err := resolveBoundedLimit(call)
			if err != nil {
				return nil, err
			}
			resType, err := call.String("type")
			if err != nil {
				return nil, err
			}
			channelID, err := call.String("channel_id")
			if err != nil {
				return nil, err
			}
			order, err := call.String("order")
			if err != nil {
				return nil, err
			}
			pageToken, err := call.String("page_token")
			if err != nil {
				return nil, err
			}

			res, _, err := acc.Client.youtube.Search(ctx, youtube.SearchParams{
				Q:          strings.TrimSpace(query),
				Part:       "snippet",
				Type:       strings.TrimSpace(resType),
				ChannelID:  strings.TrimSpace(channelID),
				Order:      strings.TrimSpace(order),
				MaxResults: int64Ptr(int64(limit)),
				PageToken:  pageToken,
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			obj := unwrapResponseData(res.Data)
			rawItems := decodeJSONObjectSlice(obj, "items", "results")
			items := make([]map[string]any, 0, len(rawItems))
			for _, item := range rawItems {
				snippet := decodeJSONObject(item["snippet"])
				idObj := decodeJSONObject(item["id"])
				kind := firstJSONString(idObj, "kind")
				id := firstJSONString(idObj, "videoId", "channelId", "playlistId")
				if id == "" {
					id = firstJSONString(item, "id")
				}
				entry := map[string]any{
					"id":         id,
					"kind":       kind,
					"channel_id": firstJSONString(snippet, "channelId", "channel_id"),
				}
				if u := untrustedField("youtube_search_title", firstJSONString(snippet, "title")); u != nil {
					entry["title"] = u
				}
				if u := untrustedField("youtube_search_description", firstJSONString(snippet, "description")); u != nil {
					entry["description"] = u
				}
				if u := untrustedField("youtube_channel_title", firstJSONString(snippet, "channelTitle", "channel_title")); u != nil {
					entry["channel_title"] = u
				}
				if published := firstJSONString(snippet, "publishedAt", "published_at"); published != "" {
					entry["published_at"] = published
				}
				items = append(items, entry)
			}

			nextToken := firstJSONString(obj, "nextPageToken", "next_page_token")
			return map[string]any{
				"account":         acc.Alias,
				"items":           items,
				"count":           len(items),
				"next_page_token": nextToken,
				"complete":        nextToken == "",
			}, nil
		},
	}
}

// toolListPlaylists lists the authenticated user's playlists or fetches a specific playlist by ID.
func toolListPlaylists(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_playlists",
		Group:       GroupDefault,
		Default:     true,
		Description: "List playlists for the authenticated YouTube account, or fetch a specific playlist by playlist_id (verifying the returned ID matches).",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("List YouTube playlists"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":     map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"playlist_id": map[string]any{"type": "string", "description": "Specific YouTube playlist ID to fetch."},
				"limit":       map[string]any{"type": "integer", "description": "Maximum playlists to return (1-50, default 20)."},
				"page_token":  map[string]any{"type": "string", "description": "Pagination token from a previous response."},
			},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			limit, err := resolveBoundedLimit(call)
			if err != nil {
				return nil, err
			}
			playlistID, err := call.String("playlist_id")
			if err != nil {
				return nil, err
			}
			pageToken, err := call.String("page_token")
			if err != nil {
				return nil, err
			}
			playlistID = strings.TrimSpace(playlistID)

			var res youtube.ToolResult
			if playlistID != "" {
				res, _, err = acc.Client.youtube.GetPlaylistsByID(ctx, youtube.GetPlaylistsByIDParams{
					ID:         playlistID,
					Part:       "snippet,status,contentDetails",
					MaxResults: int64Ptr(int64(limit)),
					PageToken:  pageToken,
				})
			} else {
				res, _, err = acc.Client.youtube.ListUserPlaylists(ctx, youtube.ListUserPlaylistsParams{
					Part:       "snippet,status,contentDetails",
					MaxResults: int64Ptr(int64(limit)),
					PageToken:  pageToken,
				})
			}
			if err != nil {
				return nil, mapReadError(err)
			}

			obj := unwrapResponseData(res.Data)
			rawItems := decodeJSONObjectSlice(obj, "items", "playlists")
			playlists := make([]map[string]any, 0, len(rawItems))
			for _, item := range rawItems {
				id := firstJSONString(item, "id")
				if playlistID != "" {
					if err := requireExactID("playlist", playlistID, id, "Verify the playlist_id using youtube_list_playlists."); err != nil {
						return nil, err
					}
				}
				snippet := decodeJSONObject(item["snippet"])
				status := decodeJSONObject(item["status"])
				contentDetails := decodeJSONObject(item["contentDetails"])
				entry := map[string]any{
					"playlist_id": id,
					"channel_id":  firstJSONString(snippet, "channelId", "channel_id"),
				}
				if u := untrustedField("youtube_playlist_title", firstJSONString(snippet, "title")); u != nil {
					entry["title"] = u
				}
				if u := untrustedField("youtube_playlist_description", firstJSONString(snippet, "description")); u != nil {
					entry["description"] = u
				}
				if u := untrustedField("youtube_channel_title", firstJSONString(snippet, "channelTitle", "channel_title")); u != nil {
					entry["channel_title"] = u
				}
				if priv := firstJSONString(status, "privacyStatus", "privacy_status"); priv != "" {
					entry["privacy_status"] = priv
				}
				if cnt := firstJSONInt64Ptr(contentDetails, "itemCount", "item_count"); cnt != nil {
					entry["item_count"] = *cnt
				}
				playlists = append(playlists, entry)
			}
			if playlistID != "" && len(playlists) == 0 {
				return nil, sdkmcp.NewToolError(
					"not_found",
					fmt.Sprintf("YouTube playlist %q was not found.", playlistID),
					"Verify the playlist_id using youtube_list_playlists.",
				)
			}

			nextToken := firstJSONString(obj, "nextPageToken", "next_page_token")
			return map[string]any{
				"account":         acc.Alias,
				"playlists":       playlists,
				"count":           len(playlists),
				"next_page_token": nextToken,
				"complete":        nextToken == "",
			}, nil
		},
	}
}

// toolListPlaylistItems lists videos inside a YouTube playlist.
func toolListPlaylistItems(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_playlist_items",
		Group:       GroupDefault,
		Default:     true,
		Description: "List items in a YouTube playlist by playlist_id. Rejects items belonging to a different playlist.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("List YouTube playlist items"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":     map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"playlist_id": map[string]any{"type": "string", "description": "YouTube playlist ID."},
				"limit":       map[string]any{"type": "integer", "description": "Maximum items to return (1-50, default 20)."},
				"page_token":  map[string]any{"type": "string", "description": "Pagination token from a previous response."},
			},
			"required":             []string{"playlist_id"},
			"additionalProperties": false,
		}),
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
			limit, err := resolveBoundedLimit(call)
			if err != nil {
				return nil, err
			}
			pageToken, err := call.String("page_token")
			if err != nil {
				return nil, err
			}

			res, _, err := acc.Client.youtube.ListPlaylistItems(ctx, youtube.ListPlaylistItemsParams{
				PlaylistID: playlistID,
				Part:       "snippet,contentDetails",
				MaxResults: int64Ptr(int64(limit)),
				PageToken:  pageToken,
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			obj := unwrapResponseData(res.Data)
			rawItems := decodeJSONObjectSlice(obj, "items")
			items := make([]map[string]any, 0, len(rawItems))
			for _, item := range rawItems {
				snippet := decodeJSONObject(item["snippet"])
				contentDetails := decodeJSONObject(item["contentDetails"])
				resourceID := decodeJSONObject(snippet["resourceId"])
				if returnedPlaylistID := firstJSONString(snippet, "playlistId", "playlist_id"); returnedPlaylistID != "" && returnedPlaylistID != playlistID {
					return nil, sdkmcp.NewToolError(
						"not_found",
						fmt.Sprintf("YouTube returned playlist item belonging to playlist %q instead of requested %q.", returnedPlaylistID, playlistID),
						"Verify the playlist_id using youtube_list_playlists.",
					)
				}
				videoID := firstJSONString(contentDetails, "videoId", "video_id")
				if videoID == "" {
					videoID = firstJSONString(resourceID, "videoId", "video_id")
				}
				entry := map[string]any{
					"playlist_item_id": firstJSONString(item, "id"),
					"playlist_id":      playlistID,
					"video_id":         videoID,
				}
				if pos := firstJSONInt64Ptr(snippet, "position"); pos != nil {
					entry["position"] = *pos
				}
				if u := untrustedField("youtube_video_title", firstJSONString(snippet, "title")); u != nil {
					entry["title"] = u
				}
				if u := untrustedField("youtube_video_description", firstJSONString(snippet, "description")); u != nil {
					entry["description"] = u
				}
				if u := untrustedField("youtube_channel_title", firstJSONString(snippet, "channelTitle", "channel_title")); u != nil {
					entry["channel_title"] = u
				}
				if published := firstJSONString(snippet, "publishedAt", "published_at"); published != "" {
					entry["published_at"] = published
				}
				items = append(items, entry)
			}

			nextToken := firstJSONString(obj, "nextPageToken", "next_page_token")
			return map[string]any{
				"account":         acc.Alias,
				"playlist_id":     playlistID,
				"items":           items,
				"count":           len(items),
				"next_page_token": nextToken,
				"complete":        nextToken == "",
			}, nil
		},
	}
}

// toolListComments lists top-level comment threads for a video or channel.
func toolListComments(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_comments",
		Group:       GroupDefault,
		Default:     true,
		Description: "List comment threads for a YouTube video_id or channel_id. Authors and comment texts are marked as Untrusted.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("List YouTube comment threads"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":      map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"video_id":     map[string]any{"type": "string", "description": "YouTube video ID (mutually exclusive with channel_id)."},
				"channel_id":   map[string]any{"type": "string", "description": "YouTube channel ID for all comment threads related to the channel (mutually exclusive with video_id)."},
				"order":        map[string]any{"type": "string", "description": "Sort order: time or relevance."},
				"search_terms": map[string]any{"type": "string", "description": "Filter comment threads matching search terms."},
				"limit":        map[string]any{"type": "integer", "description": "Maximum comment threads to return (1-50, default 20)."},
				"page_token":   map[string]any{"type": "string", "description": "Pagination token from a previous response."},
			},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			videoID, err := call.String("video_id")
			if err != nil {
				return nil, err
			}
			channelID, err := call.String("channel_id")
			if err != nil {
				return nil, err
			}
			videoID = strings.TrimSpace(videoID)
			channelID = strings.TrimSpace(channelID)
			if (videoID == "" && channelID == "") || (videoID != "" && channelID != "") {
				return nil, sdkmcp.NewToolError(
					"invalid_argument",
					"Specify exactly one of \"video_id\" or \"channel_id\".",
					"Pass either video_id or channel_id to list comment threads.",
				)
			}
			limit, err := resolveBoundedLimit(call)
			if err != nil {
				return nil, err
			}
			order, err := call.String("order")
			if err != nil {
				return nil, err
			}
			searchTerms, err := call.String("search_terms")
			if err != nil {
				return nil, err
			}
			pageToken, err := call.String("page_token")
			if err != nil {
				return nil, err
			}

			params := youtube.ListCommentThreadsParams{
				Part:        "snippet,replies",
				Order:       strings.TrimSpace(order),
				SearchTerms: strings.TrimSpace(searchTerms),
				MaxResults:  int64Ptr(int64(limit)),
				PageToken:   pageToken,
				TextFormat:  "plainText",
			}
			if videoID != "" {
				params.VideoID = videoID
			} else {
				params.AllThreadsRelatedToChannelID = channelID
			}

			res, _, err := acc.Client.youtube.ListCommentThreads(ctx, params)
			if err != nil {
				return nil, mapReadError(err)
			}
			obj := unwrapResponseData(res.Data)
			rawItems := decodeJSONObjectSlice(obj, "items", "comments")
			comments := make([]map[string]any, 0, len(rawItems))
			for _, item := range rawItems {
				snippet := decodeJSONObject(item["snippet"])
				if videoID != "" {
					if retVideoID := firstJSONString(snippet, "videoId", "video_id"); retVideoID != "" && retVideoID != videoID {
						return nil, sdkmcp.NewToolError(
							"not_found",
							fmt.Sprintf("YouTube returned comment thread for video %q instead of requested %q.", retVideoID, videoID),
							"Verify the video_id using youtube_list_channel_videos.",
						)
					}
				}
				topLevel := decodeJSONObject(snippet["topLevelComment"])
				topSnippet := decodeJSONObject(topLevel["snippet"])
				entry := map[string]any{
					"thread_id":  firstJSONString(item, "id"),
					"comment_id": firstJSONString(topLevel, "id"),
					"video_id":   firstJSONString(snippet, "videoId", "video_id"),
				}
				if u := untrustedField("youtube_comment_author", firstJSONString(topSnippet, "authorDisplayName", "author_display_name")); u != nil {
					entry["author"] = u
				}
				if u := untrustedField("youtube_comment_text", firstJSONString(topSnippet, "textOriginal", "textDisplay", "text")); u != nil {
					entry["text"] = u
				}
				if published := firstJSONString(topSnippet, "publishedAt", "published_at"); published != "" {
					entry["published_at"] = published
				}
				if updated := firstJSONString(topSnippet, "updatedAt", "updated_at"); updated != "" {
					entry["updated_at"] = updated
				}
				if likes := firstJSONInt64Ptr(topSnippet, "likeCount", "like_count"); likes != nil {
					entry["like_count"] = *likes
				}
				if replies := firstJSONInt64Ptr(snippet, "totalReplyCount", "total_reply_count"); replies != nil {
					entry["total_reply_count"] = *replies
				}
				comments = append(comments, entry)
			}

			nextToken := firstJSONString(obj, "nextPageToken", "next_page_token")
			return map[string]any{
				"account":         acc.Alias,
				"comments":        comments,
				"count":           len(comments),
				"next_page_token": nextToken,
				"complete":        nextToken == "",
			}, nil
		},
	}
}

// toolListCommentReplies lists replies to a parent YouTube comment.
func toolListCommentReplies(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_comment_replies",
		Group:       GroupDefault,
		Default:     true,
		Description: "List replies for a parent YouTube comment by parent_id. Authors and reply texts are marked as Untrusted.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("List YouTube comment replies"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":    map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"parent_id":  map[string]any{"type": "string", "description": "ID of the parent YouTube comment."},
				"limit":      map[string]any{"type": "integer", "description": "Maximum replies to return (1-50, default 20)."},
				"page_token": map[string]any{"type": "string", "description": "Pagination token from a previous response."},
			},
			"required":             []string{"parent_id"},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			parentID, err := call.RequiredString("parent_id")
			if err != nil {
				return nil, err
			}
			parentID = strings.TrimSpace(parentID)
			limit, err := resolveBoundedLimit(call)
			if err != nil {
				return nil, err
			}
			pageToken, err := call.String("page_token")
			if err != nil {
				return nil, err
			}

			res, _, err := acc.Client.youtube.ListCommentReplies(ctx, youtube.ListCommentRepliesParams{
				ParentID:   parentID,
				Part:       "snippet",
				MaxResults: int64Ptr(int64(limit)),
				PageToken:  pageToken,
				TextFormat: "plainText",
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			obj := unwrapResponseData(res.Data)
			rawItems := decodeJSONObjectSlice(obj, "items", "comments")
			replies := make([]map[string]any, 0, len(rawItems))
			for _, item := range rawItems {
				snippet := decodeJSONObject(item["snippet"])
				if retParent := firstJSONString(snippet, "parentId", "parent_id"); retParent != "" && retParent != parentID {
					return nil, sdkmcp.NewToolError(
						"not_found",
						fmt.Sprintf("YouTube returned reply belonging to parent comment %q instead of requested %q.", retParent, parentID),
						"Verify the parent_id using youtube_list_comments.",
					)
				}
				entry := map[string]any{
					"comment_id": firstJSONString(item, "id"),
					"parent_id":  parentID,
				}
				if u := untrustedField("youtube_comment_author", firstJSONString(snippet, "authorDisplayName", "author_display_name")); u != nil {
					entry["author"] = u
				}
				if u := untrustedField("youtube_comment_text", firstJSONString(snippet, "textOriginal", "textDisplay", "text")); u != nil {
					entry["text"] = u
				}
				if published := firstJSONString(snippet, "publishedAt", "published_at"); published != "" {
					entry["published_at"] = published
				}
				if updated := firstJSONString(snippet, "updatedAt", "updated_at"); updated != "" {
					entry["updated_at"] = updated
				}
				if likes := firstJSONInt64Ptr(snippet, "likeCount", "like_count"); likes != nil {
					entry["like_count"] = *likes
				}
				replies = append(replies, entry)
			}

			nextToken := firstJSONString(obj, "nextPageToken", "next_page_token")
			return map[string]any{
				"account":         acc.Alias,
				"parent_id":       parentID,
				"replies":         replies,
				"count":           len(replies),
				"next_page_token": nextToken,
				"complete":        nextToken == "",
			}, nil
		},
	}
}

// toolQueryAnalytics queries YouTube Analytics reports for the channel.
func toolQueryAnalytics(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "query_analytics",
		Group:       GroupDefault,
		Default:     true,
		Description: "Query YouTube Analytics metrics for a date range (YYYY-MM-DD). Defaults to channel==MINE.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Query YouTube Analytics"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":    map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"start_date": map[string]any{"type": "string", "description": "Start date in YYYY-MM-DD format."},
				"end_date":   map[string]any{"type": "string", "description": "End date in YYYY-MM-DD format."},
				"metrics":    map[string]any{"type": "string", "description": "Comma-separated YouTube Analytics metrics (e.g. views,estimatedMinutesWatched,likes)."},
				"ids":        map[string]any{"type": "string", "description": "Channel selector (default channel==MINE)."},
				"dimensions": map[string]any{"type": "string", "description": "Optional comma-separated dimensions (e.g. day,video,country)."},
				"filters":    map[string]any{"type": "string", "description": "Optional semicolon-separated filters (e.g. video==VIDEO_ID)."},
				"sort":       map[string]any{"type": "string", "description": "Optional sort expression (e.g. -views)."},
				"limit":      map[string]any{"type": "integer", "description": "Maximum rows to return (1-50, default 20)."},
			},
			"required":             []string{"start_date", "end_date", "metrics"},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			startDate, err := call.DatePtr("start_date")
			if err != nil {
				return nil, err
			}
			if startDate == nil {
				return nil, sdkmcp.NewToolError("invalid_argument", "Parameter \"start_date\" is required (YYYY-MM-DD).", "Pass start_date in YYYY-MM-DD format.")
			}
			endDate, err := call.DatePtr("end_date")
			if err != nil {
				return nil, err
			}
			if endDate == nil {
				return nil, sdkmcp.NewToolError("invalid_argument", "Parameter \"end_date\" is required (YYYY-MM-DD).", "Pass end_date in YYYY-MM-DD format.")
			}
			if endDate.Before(*startDate) {
				return nil, sdkmcp.NewToolError("invalid_argument", "Parameter \"end_date\" must not be before \"start_date\".", "Ensure start_date <= end_date.")
			}
			metrics, err := call.RequiredString("metrics")
			if err != nil {
				return nil, err
			}
			ids, err := call.String("ids")
			if err != nil {
				return nil, err
			}
			ids = strings.TrimSpace(ids)
			if ids == "" {
				ids = "channel==MINE"
			}
			dimensions, err := call.String("dimensions")
			if err != nil {
				return nil, err
			}
			filters, err := call.String("filters")
			if err != nil {
				return nil, err
			}
			sortExpr, err := call.String("sort")
			if err != nil {
				return nil, err
			}
			limit, err := resolveBoundedLimit(call)
			if err != nil {
				return nil, err
			}

			res, _, err := acc.Client.youtube.QueryAnalytics(ctx, youtube.QueryAnalyticsParams{
				IDs:        ids,
				StartDate:  startDate.Format("2006-01-02"),
				EndDate:    endDate.Format("2006-01-02"),
				Metrics:    strings.TrimSpace(metrics),
				Dimensions: strings.TrimSpace(dimensions),
				Filters:    strings.TrimSpace(filters),
				Sort:       strings.TrimSpace(sortExpr),
				MaxResults: int64Ptr(int64(limit)),
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			obj := unwrapResponseData(res.Data)
			rawHeaders := decodeJSONObjectSlice(obj, "columnHeaders", "column_headers")
			headers := make([]map[string]any, 0, len(rawHeaders))
			for _, h := range rawHeaders {
				headers = append(headers, map[string]any{
					"name":        firstJSONString(h, "name"),
					"column_type": firstJSONString(h, "columnType", "column_type"),
					"data_type":   firstJSONString(h, "dataType", "data_type"),
				})
			}
			var rows [][]any
			if rawRows, ok := obj["rows"]; ok {
				_ = json.Unmarshal(rawRows, &rows)
			}
			if rows == nil {
				rows = [][]any{}
			}
			return map[string]any{
				"account":        acc.Alias,
				"ids":            ids,
				"start_date":     startDate.Format("2006-01-02"),
				"end_date":       endDate.Format("2006-01-02"),
				"column_headers": headers,
				"rows":           rows,
				"count":          len(rows),
				"complete":       len(rows) < limit,
			}, nil
		},
	}
}

// toolListCaptionTracks lists available caption tracks for a YouTube video.
func toolListCaptionTracks(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_caption_tracks",
		Group:       GroupDefault,
		Default:     true,
		Description: "List available caption tracks for a YouTube video_id. Track names are marked as Untrusted.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("List YouTube caption tracks"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":  map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"video_id": map[string]any{"type": "string", "description": "YouTube video ID."},
			},
			"required":             []string{"video_id"},
			"additionalProperties": false,
		}),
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

			res, _, err := acc.Client.youtube.ListCaptionTracks(ctx, youtube.ListCaptionTracksParams{
				VideoID: videoID,
				Part:    "snippet",
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			obj := unwrapResponseData(res.Data)
			rawItems := decodeJSONObjectSlice(obj, "items", "captions")
			captions := make([]map[string]any, 0, len(rawItems))
			for _, item := range rawItems {
				snippet := decodeJSONObject(item["snippet"])
				if retVideoID := firstJSONString(snippet, "videoId", "video_id"); retVideoID != "" && retVideoID != videoID {
					return nil, sdkmcp.NewToolError(
						"not_found",
						fmt.Sprintf("YouTube returned caption track for video %q instead of requested %q.", retVideoID, videoID),
						"Verify the video_id using youtube_list_channel_videos.",
					)
				}
				entry := map[string]any{
					"caption_id": firstJSONString(item, "id"),
					"video_id":   videoID,
					"language":   firstJSONString(snippet, "language"),
					"track_kind": firstJSONString(snippet, "trackKind", "track_kind"),
					"status":     firstJSONString(snippet, "status"),
				}
				if u := untrustedField("youtube_caption_name", firstJSONString(snippet, "name")); u != nil {
					entry["name"] = u
				}
				if autoSynced := firstJSONBoolPtr(snippet, "isAutoSynced", "is_auto_synced"); autoSynced != nil {
					entry["is_auto_synced"] = *autoSynced
				}
				if updated := firstJSONString(snippet, "lastUpdated", "last_updated"); updated != "" {
					entry["last_updated"] = updated
				}
				captions = append(captions, entry)
			}

			return map[string]any{
				"account":  acc.Alias,
				"video_id": videoID,
				"captions": captions,
				"count":    len(captions),
				"complete": true,
			}, nil
		},
	}
}
