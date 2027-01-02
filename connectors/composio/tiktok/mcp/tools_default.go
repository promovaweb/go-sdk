package tiktokmcp

import (
	"context"
	"fmt"
	"strings"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	tiktok "github.com/promovaweb/go-sdk/connectors/composio/tiktok"
)

// defaultTools builds the 13 read-only tools of the default TikTok MCP profile.
func defaultTools(reg *AccountRegistry) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		toolListAccounts(reg),
		toolGetUserStats(reg),
		toolQueryCreatorInfo(reg),
		toolListVideos(reg),
		toolQueryVideos(reg),
		toolRecentVideosSummary(reg),
		toolFetchPublishStatus(reg),
		toolGetOEmbed(reg),
		toolListCollabInvitations(reg),
		toolListCollabPosts(reg),
		toolGetCollabInvitationStatus(reg),
		toolCheckCollabEligibility(reg),
		toolCheckCollabUsername(reg),
	}
}

// toolListAccounts lists registered TikTok accounts for the authenticated user.
func toolListAccounts(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_accounts",
		Group:       "default",
		Default:     true,
		Description: "List the TikTok accounts registered for the authenticated user (aliases and labels only; no secrets).",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("List registered TikTok accounts"),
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

// toolGetUserStats retrieves profile summary and statistics for the connected
// TikTok account.
func toolGetUserStats(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_user_stats",
		Group:       "default",
		Default:     true,
		Description: "Get TikTok creator profile summary and follower/video statistics. Display name and bio are marked as Untrusted.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Get TikTok user statistics"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"fields":  map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Optional list of profile fields to request."},
			},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			fields, err := call.StringSlice("fields")
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.tiktok.GetUserStats(ctx, tiktok.GetUserStatsParams{Fields: fields})
			if err != nil {
				return nil, mapReadError(err)
			}
			user := unwrapDataObject(res.Data, "user")
			if user == nil {
				return nil, sdkmcp.NewToolError("upstream_error", "TikTok user stats response was empty or invalid.", "Retry the request.")
			}
			out := map[string]any{
				"account":         acc.Alias,
				"open_id":         stringField(user, "open_id"),
				"is_verified":     boolField(user, "is_verified"),
				"follower_count":  int64Field(user, "follower_count"),
				"following_count": int64Field(user, "following_count"),
				"likes_count":     int64Field(user, "likes_count"),
				"video_count":     int64Field(user, "video_count"),
			}
			if u := untrustedText(stringField(user, "display_name")); u != nil {
				out["display_name"] = u
			}
			if u := untrustedText(stringField(user, "bio_description")); u != nil {
				out["bio_description"] = u
			}
			if u := untrustedText(stringField(user, "profile_deep_link")); u != nil {
				out["profile_deep_link"] = u
			}
			return out, nil
		},
	}
}

// toolQueryCreatorInfo retrieves posting rules, allowed privacy levels, max
// video duration, and interaction limits for the connected TikTok creator.
func toolQueryCreatorInfo(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "query_creator_info",
		Group:       "default",
		Default:     true,
		Description: "Query TikTok creator posting rules: allowed privacy levels (including SELF_ONLY restriction for unaudited apps), max video duration, and interaction flags.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Query TikTok creator posting rules"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
			},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.tiktok.QueryCreatorInfo(ctx, tiktok.QueryCreatorInfoParams{})
			if err != nil {
				return nil, mapReadError(err)
			}
			obj := unwrapDataObject(res.Data)
			if obj == nil {
				return nil, sdkmcp.NewToolError("upstream_error", "TikTok creator info response was empty or invalid.", "Retry the request.")
			}
			privacy := stringSliceField(obj, "privacy_level_options")
			selfOnlyOnly := len(privacy) == 1 && privacy[0] == "SELF_ONLY"
			out := map[string]any{
				"account":                   acc.Alias,
				"privacy_level_options":     privacy,
				"self_only_restricted":      selfOnlyOnly,
				"comment_disabled":          boolField(obj, "comment_disabled"),
				"duet_disabled":             boolField(obj, "duet_disabled"),
				"stitch_disabled":           boolField(obj, "stitch_disabled"),
				"max_video_post_duration_s": int64Field(obj, "max_video_post_duration_sec"),
			}
			if u := untrustedText(stringField(obj, "creator_username")); u != nil {
				out["creator_username"] = u
			}
			if u := untrustedText(stringField(obj, "creator_nickname")); u != nil {
				out["creator_nickname"] = u
			}
			return out, nil
		},
	}
}

// toolListVideos lists public videos of the authenticated TikTok creator.
func toolListVideos(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_videos",
		Group:       "default",
		Default:     true,
		Description: "List public TikTok videos for the authenticated creator (max_count 1-20). Drafts and SELF_ONLY videos are not returned by TikTok. Titles and descriptions are Untrusted.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("List public TikTok videos"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":   map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"cursor":    map[string]any{"type": "integer", "description": "Pagination cursor (UTC Unix timestamp in ms) from a previous call."},
				"max_count": map[string]any{"type": "integer", "description": "Maximum videos per page (1-20, default 20)."},
			},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			cursorPtr, err := call.IntPtr("cursor")
			if err != nil {
				return nil, err
			}
			maxCountPtr, err := call.IntPtr("max_count")
			if err != nil {
				return nil, err
			}
			maxCount := int64(maxListVideosCount)
			if maxCountPtr != nil {
				if *maxCountPtr < 1 || *maxCountPtr > maxListVideosCount {
					return nil, sdkmcp.NewToolError("invalid_argument", fmt.Sprintf(`Parameter "max_count" must be between 1 and %d.`, maxListVideosCount), fmt.Sprintf("Pass max_count between 1 and %d.", maxListVideosCount))
				}
				maxCount = int64(*maxCountPtr)
			}
			var cursor *int64
			if cursorPtr != nil {
				if *cursorPtr < 0 {
					return nil, sdkmcp.NewToolError("invalid_argument", `Parameter "cursor" must not be negative.`, "Pass a non-negative cursor from a previous response.")
				}
				c := int64(*cursorPtr)
				cursor = &c
			}

			res, _, err := acc.Client.tiktok.ListVideos(ctx, tiktok.ListVideosParams{
				Cursor:   cursor,
				MaxCount: &maxCount,
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			obj := unwrapDataObject(res.Data)
			if obj == nil {
				return nil, sdkmcp.NewToolError("upstream_error", "TikTok video list response was empty or invalid.", "Retry the request.")
			}
			rawVideos := mapSliceField(obj, "videos", "items")
			items := make([]map[string]any, 0, len(rawVideos))
			for _, v := range rawVideos {
				items = append(items, formatVideoObject(v))
			}
			hasMore := boolField(obj, "has_more")
			complete := hasMore != nil && !*hasMore
			return map[string]any{
				"account":  acc.Alias,
				"items":    items,
				"count":    len(items),
				"cursor":   int64Field(obj, "cursor"),
				"has_more": hasMore,
				"complete": complete,
				"note":     "TikTok ListVideos returns public videos only; drafts and SELF_ONLY posts are not included.",
			}, nil
		},
	}
}

// toolQueryVideos queries details and metrics for 1 to 20 TikTok videos by
// exact string ID.
func toolQueryVideos(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "query_videos",
		Group:       "default",
		Default:     true,
		Description: "Query details and engagement metrics for 1 to 20 TikTok videos by exact string ID. Titles and descriptions are Untrusted.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Query TikTok videos by ID"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":   map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"video_ids": map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "1 to 20 exact TikTok video ID strings."},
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
			if len(rawIDs) < 1 || len(rawIDs) > maxListVideosCount {
				return nil, sdkmcp.NewToolError("invalid_argument", fmt.Sprintf(`Parameter "video_ids" must contain between 1 and %d IDs.`, maxListVideosCount), fmt.Sprintf("Pass between 1 and %d video ID strings.", maxListVideosCount))
			}
			ids := make([]string, 0, len(rawIDs))
			requested := make(map[string]bool, len(rawIDs))
			for _, raw := range rawIDs {
				id, idErr := validateDigitsID("video_ids", raw)
				if idErr != nil {
					return nil, idErr
				}
				ids = append(ids, id)
				requested[id] = true
			}

			res, _, err := acc.Client.tiktok.QueryVideos(ctx, tiktok.QueryVideosParams{VideoIDs: ids})
			if err != nil {
				return nil, mapReadError(err)
			}
			obj := unwrapDataObject(res.Data)
			if obj == nil {
				return nil, sdkmcp.NewToolError("upstream_error", "TikTok video query response was empty or invalid.", "Retry the request.")
			}
			rawVideos := mapSliceField(obj, "videos", "items")
			items := make([]map[string]any, 0, len(rawVideos))
			returned := make(map[string]bool, len(rawVideos))
			for _, v := range rawVideos {
				vid := stringField(v, "id", "video_id")
				if vid == "" || !requested[vid] {
					return nil, sdkmcp.NewToolError("not_found", "TikTok returned a video with an empty or mismatched ID.", "Verify the requested video_ids and retry.")
				}
				returned[vid] = true
				items = append(items, formatVideoObject(v))
			}
			missing := make([]string, 0)
			for _, id := range ids {
				if !returned[id] {
					missing = append(missing, id)
				}
			}
			return map[string]any{
				"account":     acc.Alias,
				"items":       items,
				"count":       len(items),
				"missing_ids": missing,
				"complete":    len(missing) == 0,
			}, nil
		},
	}
}

// toolRecentVideosSummary fetches recent public videos with detailed metrics
// via Client.RecentVideosSummary.
func toolRecentVideosSummary(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "recent_videos_summary",
		Group:       "default",
		Default:     true,
		Description: "Fetch a paginated summary of recent public TikTok videos with detailed engagement metrics. Titles and descriptions are Untrusted.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Summarize recent TikTok videos"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":    map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"max_pages":  map[string]any{"type": "integer", "description": "Maximum listing pages to fetch (1-5, default 1)."},
				"max_videos": map[string]any{"type": "integer", "description": "Maximum videos to return (1-100, default 20)."},
				"page_size":  map[string]any{"type": "integer", "description": "Videos per page (1-20, default 20)."},
				"cursor":     map[string]any{"type": "integer", "description": "Optional pagination cursor from a previous call."},
			},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			maxPagesPtr, err := call.IntPtr("max_pages")
			if err != nil {
				return nil, err
			}
			maxVideosPtr, err := call.IntPtr("max_videos")
			if err != nil {
				return nil, err
			}
			pageSizePtr, err := call.IntPtr("page_size")
			if err != nil {
				return nil, err
			}
			cursorPtr, err := call.IntPtr("cursor")
			if err != nil {
				return nil, err
			}

			maxPages := 1
			if maxPagesPtr != nil {
				if *maxPagesPtr < 1 || *maxPagesPtr > 5 {
					return nil, sdkmcp.NewToolError("invalid_argument", `Parameter "max_pages" must be between 1 and 5.`, "Pass max_pages between 1 and 5.")
				}
				maxPages = *maxPagesPtr
			}
			maxVideos := maxListVideosCount
			if maxVideosPtr != nil {
				if *maxVideosPtr < 1 || *maxVideosPtr > maxCollabListItems {
					return nil, sdkmcp.NewToolError("invalid_argument", `Parameter "max_videos" must be between 1 and 100.`, "Pass max_videos between 1 and 100.")
				}
				maxVideos = *maxVideosPtr
			}
			pageSize := int64(maxListVideosCount)
			if pageSizePtr != nil {
				if *pageSizePtr < 1 || *pageSizePtr > maxListVideosCount {
					return nil, sdkmcp.NewToolError("invalid_argument", `Parameter "page_size" must be between 1 and 20.`, "Pass page_size between 1 and 20.")
				}
				pageSize = int64(*pageSizePtr)
			}
			var cursor *int64
			if cursorPtr != nil {
				if *cursorPtr < 0 {
					return nil, sdkmcp.NewToolError("invalid_argument", `Parameter "cursor" must not be negative.`, "Pass a non-negative cursor.")
				}
				c := int64(*cursorPtr)
				cursor = &c
			}

			res, err := acc.Client.tiktok.RecentVideosSummary(ctx, tiktok.RecentVideosInput{
				Cursor:    cursor,
				PageSize:  pageSize,
				MaxPages:  maxPages,
				MaxVideos: maxVideos,
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			items := make([]map[string]any, 0, len(res.Videos))
			for _, v := range res.Videos {
				entry := map[string]any{
					"id":            v.ID,
					"create_time":   v.CreateTime,
					"duration":      v.DurationSec,
					"view_count":    v.ViewCount,
					"like_count":    v.LikeCount,
					"comment_count": v.CommentCount,
					"share_count":   v.ShareCount,
				}
				if u := untrustedText(v.Title); u != nil {
					entry["title"] = u
				}
				if u := untrustedText(v.Description); u != nil {
					entry["description"] = u
				}
				if u := untrustedText(v.ShareURL); u != nil {
					entry["share_url"] = u
				}
				items = append(items, entry)
			}
			missing := res.MissingIDs
			if missing == nil {
				missing = []string{}
			}
			complete := !res.Truncated && res.HasMore != nil && !*res.HasMore && len(missing) == 0
			return map[string]any{
				"account":       acc.Alias,
				"items":         items,
				"count":         len(items),
				"missing_ids":   missing,
				"pages_fetched": res.PagesFetched,
				"next_cursor":   res.NextCursor,
				"has_more":      res.HasMore,
				"truncated":     res.Truncated,
				"complete":      complete,
			}, nil
		},
	}
}

// toolFetchPublishStatus performs a single status lookup for a TikTok publish_id.
func toolFetchPublishStatus(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "fetch_publish_status",
		Group:       "default",
		Default:     true,
		Description: "Check the current processing or publication status of a TikTok publish_id, distinguishing PUBLISH_COMPLETE, SEND_TO_USER_INBOX, processing, and FAILED.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Fetch TikTok publish status"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":    map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"publish_id": map[string]any{"type": "string", "description": "TikTok publish_id returned by an upload or publish request."},
			},
			"required":             []string{"publish_id"},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			rawID, err := call.String("publish_id")
			if err != nil {
				return nil, err
			}
			publishID, err := validatePlainID("publish_id", rawID)
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.tiktok.FetchPublishStatus(ctx, tiktok.FetchPublishStatusParams{PublishID: publishID})
			if err != nil {
				return nil, mapReadError(err)
			}
			obj := unwrapDataObject(res.Data)
			if obj == nil {
				return nil, sdkmcp.NewToolError("upstream_error", "TikTok publish status response was empty or invalid.", "Retry the request.")
			}
			if retID := stringField(obj, "publish_id"); retID != "" && retID != publishID {
				return nil, sdkmcp.NewToolError("not_found", fmt.Sprintf("Publish status response returned mismatched publish_id %q.", retID), "Verify publish_id and retry.")
			}
			status := stringField(obj, "status")
			out := map[string]any{
				"account":    acc.Alias,
				"publish_id": publishID,
				"status":     status,
				"ready":      status == "PUBLISH_COMPLETE",
				"in_inbox":   status == "SEND_TO_USER_INBOX",
				"failed":     status == "FAILED",
				"post_ids":   stringSliceField(obj, "publicaly_available_post_id", "publicly_available_post_id"), //nolint:misspell // TikTok API field spelling
			}
			if u := untrustedText(stringField(obj, "fail_reason")); u != nil {
				out["fail_reason"] = u
			}
			return out, nil
		},
	}
}

// toolGetOEmbed fetches public oEmbed metadata for a tiktok.com URL without
// opening or downloading external links directly.
func toolGetOEmbed(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_oembed",
		Group:       "default",
		Default:     true,
		Description: "Fetch public TikTok oEmbed metadata for an https://tiktok.com URL. Title, author name, and HTML snippet are marked as Untrusted.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Get TikTok oEmbed metadata"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"url":     map[string]any{"type": "string", "description": "Public https://www.tiktok.com/... video or creator URL."},
			},
			"required":             []string{"url"},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			rawURL, err := call.String("url")
			if err != nil {
				return nil, err
			}
			targetURL, err := validateTikTokURL(rawURL)
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.tiktok.GetOEmbed(ctx, tiktok.GetOEmbedParams{URL: targetURL})
			if err != nil {
				return nil, mapReadError(err)
			}
			obj := unwrapDataObject(res.Data)
			if obj == nil {
				return nil, sdkmcp.NewToolError("upstream_error", "TikTok oEmbed response was empty or invalid.", "Retry the request.")
			}
			out := map[string]any{
				"account":        acc.Alias,
				"url":            targetURL,
				"type":           stringField(obj, "type"),
				"provider_name":  stringField(obj, "provider_name"),
				"embed_video_id": stringField(obj, "embed_product_id"),
			}
			if u := untrustedText(stringField(obj, "title")); u != nil {
				out["title"] = u
			}
			if u := untrustedText(stringField(obj, "author_name")); u != nil {
				out["author_name"] = u
			}
			if u := untrustedText(stringField(obj, "html")); u != nil {
				out["html"] = u
			}
			return out, nil
		},
	}
}

// formatCollabItem sanitizes a collaboration invitation or post entry.
func formatCollabItem(obj map[string]any) map[string]any {
	out := map[string]any{
		"item_id": stringField(obj, "item_id", "id"),
		"status":  stringField(obj, "status", "invitation_status"),
	}
	if u := untrustedText(stringField(obj, "creator_username", "inviter_username", "username")); u != nil {
		out["creator_username"] = u
	}
	if u := untrustedText(stringField(obj, "title", "caption", "video_description")); u != nil {
		out["title"] = u
	}
	return out
}

// toolListCollabInvitations lists collaboration invitations for the account.
func toolListCollabInvitations(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_collab_invitations",
		Group:       "default",
		Default:     true,
		Description: "List TikTok collaboration invitations (up to 100 items). Collaborator usernames and titles are marked as Untrusted.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("List TikTok collaboration invitations"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
			},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.tiktok.ListCollabInvitations(ctx, tiktok.ListCollabInvitationsParams{})
			if err != nil {
				return nil, mapReadError(err)
			}
			obj := unwrapDataObject(res.Data)
			if obj == nil {
				return nil, sdkmcp.NewToolError("upstream_error", "TikTok collaboration invitations response was empty or invalid.", "Retry the request.")
			}
			rawList := mapSliceField(obj, "invitations", "collab_invitations", "items")
			truncated := len(rawList) > maxCollabListItems
			if truncated {
				rawList = rawList[:maxCollabListItems]
			}
			items := make([]map[string]any, 0, len(rawList))
			for _, elem := range rawList {
				items = append(items, formatCollabItem(elem))
			}
			hasMore := boolField(obj, "has_more")
			complete := !truncated && (hasMore == nil || !*hasMore)
			return map[string]any{
				"account":  acc.Alias,
				"items":    items,
				"count":    len(items),
				"complete": complete,
			}, nil
		},
	}
}

// toolListCollabPosts lists collaborative posts for the account.
func toolListCollabPosts(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_collab_posts",
		Group:       "default",
		Default:     true,
		Description: "List TikTok collaborative posts (up to 100 items). Collaborator usernames and titles are marked as Untrusted.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("List TikTok collaborative posts"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
			},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.tiktok.ListCollabPosts(ctx, tiktok.ListCollabPostsParams{})
			if err != nil {
				return nil, mapReadError(err)
			}
			obj := unwrapDataObject(res.Data)
			if obj == nil {
				return nil, sdkmcp.NewToolError("upstream_error", "TikTok collaboration posts response was empty or invalid.", "Retry the request.")
			}
			rawList := mapSliceField(obj, "posts", "collab_posts", "items")
			truncated := len(rawList) > maxCollabListItems
			if truncated {
				rawList = rawList[:maxCollabListItems]
			}
			items := make([]map[string]any, 0, len(rawList))
			for _, elem := range rawList {
				items = append(items, formatCollabItem(elem))
			}
			hasMore := boolField(obj, "has_more")
			complete := !truncated && (hasMore == nil || !*hasMore)
			return map[string]any{
				"account":  acc.Alias,
				"items":    items,
				"count":    len(items),
				"complete": complete,
			}, nil
		},
	}
}

// toolGetCollabInvitationStatus checks the status of a collaboration
// invitation by exact numeric item_id string.
func toolGetCollabInvitationStatus(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_collab_invitation_status",
		Group:       "default",
		Default:     true,
		Description: "Get the current status of a TikTok collaboration invitation by exact string item_id.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Get TikTok collaboration invitation status"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"item_id": map[string]any{"type": "string", "description": "Exact numeric collaboration post/item ID string."},
			},
			"required":             []string{"item_id"},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			rawID, err := call.String("item_id")
			if err != nil {
				return nil, err
			}
			itemID, err := validateDigitsID("item_id", rawID)
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.tiktok.GetCollabInvitationStatus(ctx, tiktok.GetCollabInvitationStatusParams{ItemID: itemID})
			if err != nil {
				return nil, mapReadError(err)
			}
			obj := unwrapDataObject(res.Data)
			if obj == nil {
				return nil, sdkmcp.NewToolError("upstream_error", "TikTok collaboration invitation status response was empty or invalid.", "Retry the request.")
			}
			if retID := stringField(obj, "item_id", "id"); retID != "" && retID != itemID {
				return nil, sdkmcp.NewToolError("not_found", fmt.Sprintf("Collaboration invitation response returned mismatched item_id %q.", retID), "Verify item_id and retry.")
			}
			out := map[string]any{
				"account": acc.Alias,
				"item_id": itemID,
				"status":  stringField(obj, "status", "invitation_status"),
			}
			if u := untrustedText(stringField(obj, "creator_username", "inviter_username")); u != nil {
				out["creator_username"] = u
			}
			return out, nil
		},
	}
}

// toolCheckCollabEligibility checks whether the connected account is eligible
// for TikTok collaborations.
func toolCheckCollabEligibility(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "check_collab_eligibility",
		Group:       "default",
		Default:     true,
		Description: "Check whether the connected TikTok account is eligible to participate in collaborations.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Check TikTok collaboration eligibility"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
			},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.tiktok.CheckCollabEligibility(ctx, tiktok.CheckCollabEligibilityParams{})
			if err != nil {
				return nil, mapReadError(err)
			}
			obj := unwrapDataObject(res.Data)
			if obj == nil {
				return nil, sdkmcp.NewToolError("upstream_error", "TikTok collaboration eligibility response was empty or invalid.", "Retry the request.")
			}
			out := map[string]any{
				"account":  acc.Alias,
				"eligible": boolField(obj, "is_eligible", "eligible"),
			}
			if u := untrustedText(stringField(obj, "reason")); u != nil {
				out["reason"] = u
			}
			return out, nil
		},
	}
}

// toolCheckCollabUsername checks whether a TikTok username can be invited to
// collaborate.
func toolCheckCollabUsername(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "check_collab_username",
		Group:       "default",
		Default:     true,
		Description: "Check whether a TikTok username (without @) can be invited to a collaboration.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Check TikTok collaborator username"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":          map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"creator_username": map[string]any{"type": "string", "description": "TikTok username without @ prefix."},
			},
			"required":             []string{"creator_username"},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			rawUser, err := call.String("creator_username")
			if err != nil {
				return nil, err
			}
			username, err := validatePlainID("creator_username", strings.TrimPrefix(strings.TrimSpace(rawUser), "@"))
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.tiktok.CheckCollabUsername(ctx, tiktok.CheckCollabUsernameParams{CreatorUsername: username})
			if err != nil {
				return nil, mapReadError(err)
			}
			obj := unwrapDataObject(res.Data)
			if obj == nil {
				return nil, sdkmcp.NewToolError("upstream_error", "TikTok collaborator username response was empty or invalid.", "Retry the request.")
			}
			out := map[string]any{
				"account":   acc.Alias,
				"username":  username,
				"invitable": boolField(obj, "can_invite", "is_eligible", "invitable"),
			}
			if u := untrustedText(stringField(obj, "reason")); u != nil {
				out["reason"] = u
			}
			return out, nil
		},
	}
}
