package facebookmcp

import (
	"context"
	"encoding/json"
	"fmt"

	facebook "github.com/promovaweb/go-sdk/connectors/composio/facebook"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
)

// defaultTools builds the strictly read-only default Facebook Pages profile
// (12 tools, all PermissionRead and Default: true).
func defaultTools(reg *AccountRegistry) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		toolListAccounts(reg),
		toolGetCurrentUser(reg),
		toolListPages(reg),
		toolGetPageDetails(reg),
		toolListPagePosts(reg),
		toolGetPost(reg),
		toolListScheduledPosts(reg),
		toolListComments(reg),
		toolGetPageInsights(reg),
		toolGetPostInsights(reg),
		toolListConversations(reg),
		toolGetConversationMessages(reg),
	}
}

// toolListAccounts lists registered Facebook accounts for the authenticated
// user (aliases and labels only; never secrets or Composio IDs).
func toolListAccounts(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_accounts",
		Group:       "accounts",
		Default:     true,
		Description: "List the Facebook accounts registered for the authenticated user (aliases and labels only; no secrets).",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("List registered Facebook accounts"),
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

// toolGetCurrentUser returns the connected Facebook user profile (ID and
// Untrusted name/email).
func toolGetCurrentUser(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_current_user",
		Group:       "accounts",
		Default:     true,
		Description: "Get the connected Facebook user ID and basic profile fields. Name and email are marked as Untrusted.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Get connected Facebook user"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"fields":  map[string]any{"type": "string", "description": "Optional comma-separated Graph fields to request."},
			},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			fields, err := call.String("fields")
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.fb.GetCurrentUser(ctx, facebook.GetCurrentUserParams{
				Fields: fields,
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			objs := responseObjects(res.Data)
			if len(objs) == 0 {
				return nil, sdkmcp.NewToolError(
					"upstream_error",
					"Facebook returned an unrecognized user profile payload.",
					"Retry facebook_get_current_user.",
				)
			}
			userID := firstJSONString(objs, "id")
			if userID == "" {
				return nil, sdkmcp.NewToolError(
					"upstream_error",
					"Facebook returned a user profile without an ID.",
					"Verify the connected Facebook account permissions.",
				)
			}
			hiddenTotal := 0
			out := map[string]any{
				"account": acc.Alias,
				"user_id": userID,
			}
			if u, h := untrustedField("facebook_user_name", firstJSONString(objs, "name")); u != nil {
				out["name"] = u
				hiddenTotal += h
			}
			if u, h := untrustedField("facebook_user_email", firstJSONString(objs, "email")); u != nil {
				out["email"] = u
				hiddenTotal += h
			}
			warnings := make([]string, 0)
			if hiddenTotal > 0 {
				warnings = append(warnings, fmt.Sprintf("Removed %d invisible Unicode character(s) from user profile.", hiddenTotal))
			}
			out["hidden_removed"] = hiddenTotal
			out["security_warnings"] = warnings
			return out, nil
		},
	}
}

// toolListPages lists Facebook Pages managed by the connected account without
// ever exposing Page access tokens.
func toolListPages(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_pages",
		Group:       "pages",
		Default:     true,
		Description: "List Facebook Pages managed by the connected account (names and categories marked as Untrusted; Page access tokens are never exposed).",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("List managed Facebook Pages"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"limit":   map[string]any{"type": "integer", "description": "Maximum Pages to return per page (1-50, default 20)."},
				"after":   map[string]any{"type": "string", "description": "Forward pagination cursor from a previous response."},
			},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			limit, err := resolveBoundedLimit(call, maxListLimit)
			if err != nil {
				return nil, err
			}
			after, err := call.String("after")
			if err != nil {
				return nil, err
			}

			res, err := acc.Client.fb.ListPages(ctx, facebook.ListPagesInput{
				Limit:    int64(limit),
				After:    after,
				MaxPages: 1,
			})
			if err != nil {
				return nil, mapReadError(err)
			}

			items := make([]map[string]any, 0, len(res.Pages))
			hiddenTotal := 0
			for _, p := range res.Pages {
				entry := map[string]any{
					"page_id": p.ID,
				}
				if u, h := untrustedField("facebook_page_name", p.Name); u != nil {
					entry["name"] = u
					hiddenTotal += h
				}
				if u, h := untrustedField("facebook_page_category", p.Category); u != nil {
					entry["category"] = u
					hiddenTotal += h
				}
				if len(p.Tasks) > 0 {
					entry["tasks"] = p.Tasks
				}
				items = append(items, entry)
			}

			objs := responseObjects(res.Raw)
			total := extractTotalCount(objs)
			hasMore := firstJSONBoolPtr(objs, "has_more", "hasMore")
			complete := computeListComplete(after, res.NextCursor != "", hasMore, total, len(items), limit)

			warnings := make([]string, 0)
			if hiddenTotal > 0 {
				warnings = append(warnings, fmt.Sprintf("Removed %d invisible Unicode character(s) from Page list.", hiddenTotal))
			}

			out := map[string]any{
				"account":           acc.Alias,
				"pages":             items,
				"count":             len(items),
				"next_cursor":       res.NextCursor,
				"complete":          complete,
				"hidden_removed":    hiddenTotal,
				"security_warnings": warnings,
			}
			if total != nil {
				out["total"] = *total
			}
			return out, nil
		},
	}
}

// toolGetPageDetails retrieves public metadata for a Facebook Page, verifying
// the returned Page ID and omitting any Page access token.
func toolGetPageDetails(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_page_details",
		Group:       "pages",
		Default:     true,
		Description: "Get details for a Facebook Page by page_id (name, about, category, website, and counts; Page access tokens are never exposed).",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Get Facebook Page details"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"page_id": map[string]any{"type": "string", "description": "Numeric Facebook Page ID."},
				"fields":  map[string]any{"type": "string", "description": "Optional comma-separated Graph fields to request."},
			},
			"required":             []string{"page_id"},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			rawPageID, err := call.String("page_id")
			if err != nil {
				return nil, err
			}
			pageID, err := validateIdentifier("page_id", rawPageID)
			if err != nil {
				return nil, err
			}
			fields, err := call.String("fields")
			if err != nil {
				return nil, err
			}

			res, _, err := acc.Client.fb.GetPageDetails(ctx, facebook.GetPageDetailsParams{
				PageID: pageID,
				Fields: fields,
			})
			if err != nil {
				return nil, mapReadError(err)
			}

			objs := responseObjects(res.Data)
			if len(objs) == 0 {
				return nil, sdkmcp.NewToolError(
					"not_found",
					fmt.Sprintf("Page %q returned an unrecognized payload.", pageID),
					"Verify page_id using facebook_list_pages.",
				)
			}
			returnedID := firstJSONString(objs, "id", "page_id")
			if err := verifyReturnedID("Page", pageID, returnedID, "Verify page_id using facebook_list_pages."); err != nil {
				return nil, err
			}

			hiddenTotal := 0
			out := map[string]any{
				"account":        acc.Alias,
				"page_id":        returnedID,
				"links_fetched":  false,
				"images_fetched": false,
			}
			if u, h := untrustedField("facebook_page_name", firstJSONString(objs, "name")); u != nil {
				out["name"] = u
				hiddenTotal += h
			}
			if u, h := untrustedField("facebook_page_category", firstJSONString(objs, "category")); u != nil {
				out["category"] = u
				hiddenTotal += h
			}
			if u, h := untrustedField("facebook_page_about", firstJSONString(objs, "about", "description")); u != nil {
				out["about"] = u
				hiddenTotal += h
			}
			if u, h := untrustedField("facebook_url", firstJSONString(objs, "link", "website")); u != nil {
				out["link"] = u
				hiddenTotal += h
			}
			if fans := firstJSONInt64Ptr(objs, "fan_count"); fans != nil {
				out["fan_count"] = *fans
			}
			if followers := firstJSONInt64Ptr(objs, "followers_count"); followers != nil {
				out["followers_count"] = *followers
			}
			if verified := firstJSONBoolPtr(objs, "is_published"); verified != nil {
				out["is_published"] = *verified
			}

			warnings := make([]string, 0)
			if hiddenTotal > 0 {
				warnings = append(warnings, fmt.Sprintf("Removed %d invisible Unicode character(s) from Page details.", hiddenTotal))
			}
			out["hidden_removed"] = hiddenTotal
			out["security_warnings"] = warnings
			return out, nil
		},
	}
}

// formatPostObject extracts safe summary fields for one Facebook post,
// wrapping external text and URLs as Untrusted.
func formatPostObject(obj map[string]json.RawMessage) (map[string]any, int) {
	objs := []map[string]json.RawMessage{obj}
	hidden := 0
	entry := map[string]any{
		"post_id":      firstJSONString(objs, "id", "post_id"),
		"created_time": firstJSONString(objs, "created_time"),
		"updated_time": firstJSONString(objs, "updated_time"),
	}
	if u, h := untrustedField("facebook_post_message", firstJSONString(objs, "message", "story")); u != nil {
		entry["message"] = u
		hidden += h
	}
	if u, h := untrustedField("facebook_url", firstJSONString(objs, "permalink_url", "link")); u != nil {
		entry["permalink_url"] = u
		hidden += h
	}
	if pub := firstJSONBoolPtr(objs, "is_published"); pub != nil {
		entry["is_published"] = *pub
	}
	if sched := firstJSONInt64Ptr(objs, "scheduled_publish_time"); sched != nil {
		entry["scheduled_publish_time"] = *sched
	}
	if fromRaw, ok := obj["from"]; ok {
		if author, h := formatAuthorObject(fromRaw); author != nil {
			entry["from"] = author
			hidden += h
		}
	}
	return entry, hidden
}

// toolListPagePosts lists posts published on a Facebook Page.
func toolListPagePosts(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_page_posts",
		Group:       "posts",
		Default:     true,
		Description: "List posts from a Facebook Page. Post messages, author names, and links are marked as Untrusted.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("List Facebook Page posts"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"page_id": map[string]any{"type": "string", "description": "Numeric Facebook Page ID."},
				"since":   map[string]any{"type": "string", "description": "Optional start date or Unix timestamp filter."},
				"until":   map[string]any{"type": "string", "description": "Optional end date or Unix timestamp filter."},
				"fields":  map[string]any{"type": "string", "description": "Optional comma-separated Graph fields to request."},
				"limit":   map[string]any{"type": "integer", "description": "Maximum posts to return (1-50, default 20)."},
			},
			"required":             []string{"page_id"},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			rawPageID, err := call.String("page_id")
			if err != nil {
				return nil, err
			}
			pageID, err := validateIdentifier("page_id", rawPageID)
			if err != nil {
				return nil, err
			}
			since, err := call.String("since")
			if err != nil {
				return nil, err
			}
			until, err := call.String("until")
			if err != nil {
				return nil, err
			}
			fields, err := call.String("fields")
			if err != nil {
				return nil, err
			}
			limit, err := resolveBoundedLimit(call, maxListLimit)
			if err != nil {
				return nil, err
			}

			lim := int64(limit)
			res, _, err := acc.Client.fb.GetPagePosts(ctx, facebook.GetPagePostsParams{
				PageID: pageID,
				Since:  since,
				Until:  until,
				Fields: fields,
				Limit:  &lim,
			})
			if err != nil {
				return nil, mapReadError(err)
			}

			objs := responseObjects(res.Data)
			if len(objs) == 0 {
				return nil, sdkmcp.NewToolError(
					"upstream_error",
					"Facebook returned an unrecognized posts payload.",
					"Verify page_id using facebook_list_pages.",
				)
			}

			rawPosts, _ := firstJSONArray(objs, "posts", "data", "items")
			items := make([]map[string]any, 0, len(rawPosts))
			hiddenTotal := 0
			for _, rp := range rawPosts {
				pObj := decodeJSONObject(rp)
				if pObj == nil {
					continue
				}
				entry, h := formatPostObject(pObj)
				hiddenTotal += h
				items = append(items, entry)
			}

			nextCursor, hasNext := extractPagingInfo(objs)
			hasMore := firstJSONBoolPtr(objs, "has_more", "hasMore")
			total := extractTotalCount(objs)
			complete := computeListComplete("", hasNext, hasMore, total, len(items), limit)

			warnings := make([]string, 0)
			if hiddenTotal > 0 {
				warnings = append(warnings, fmt.Sprintf("Removed %d invisible Unicode character(s) from posts.", hiddenTotal))
			}

			out := map[string]any{
				"account":           acc.Alias,
				"page_id":           pageID,
				"posts":             items,
				"count":             len(items),
				"next_cursor":       nextCursor,
				"complete":          complete,
				"hidden_removed":    hiddenTotal,
				"security_warnings": warnings,
				"links_fetched":     false,
				"images_fetched":    false,
			}
			if total != nil {
				out["total"] = *total
			}
			return out, nil
		},
	}
}

// toolGetPost retrieves a single Facebook post by post_id and verifies the
// returned ID matches the requested post_id.
func toolGetPost(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_post",
		Group:       "posts",
		Default:     true,
		Description: "Get a single Facebook post by post_id. Post message, author name, and links are marked as Untrusted.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Get Facebook post details"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"post_id": map[string]any{"type": "string", "description": "Facebook post ID (usually {page_id}_{post_id})."},
				"page_id": map[string]any{"type": "string", "description": "Optional numeric Facebook Page ID that owns the post."},
				"fields":  map[string]any{"type": "string", "description": "Optional comma-separated Graph fields to request."},
			},
			"required":             []string{"post_id"},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			rawPostID, err := call.String("post_id")
			if err != nil {
				return nil, err
			}
			postID, err := validateIdentifier("post_id", rawPostID)
			if err != nil {
				return nil, err
			}
			rawPageID, err := call.String("page_id")
			if err != nil {
				return nil, err
			}
			pageID, err := validateOptionalIdentifier("page_id", rawPageID)
			if err != nil {
				return nil, err
			}
			fields, err := call.String("fields")
			if err != nil {
				return nil, err
			}

			res, _, err := acc.Client.fb.GetPost(ctx, facebook.GetPostParams{
				PostID: postID,
				PageID: pageID,
				Fields: fields,
			})
			if err != nil {
				return nil, mapReadError(err)
			}

			objs := responseObjects(res.Data)
			if len(objs) == 0 {
				return nil, sdkmcp.NewToolError(
					"not_found",
					fmt.Sprintf("Post %q returned an unrecognized payload.", postID),
					"Verify post_id using facebook_list_page_posts.",
				)
			}
			returnedID := firstJSONString(objs, "id", "post_id")
			if err := verifyReturnedID("post", postID, returnedID, "Verify post_id using facebook_list_page_posts."); err != nil {
				return nil, err
			}

			targetObj := objs[len(objs)-1]
			if firstJSONString([]map[string]json.RawMessage{targetObj}, "id", "post_id") == "" {
				targetObj = objs[0]
			}
			out, hiddenTotal := formatPostObject(targetObj)
			out["account"] = acc.Alias
			out["post_id"] = returnedID
			out["links_fetched"] = false
			out["images_fetched"] = false

			warnings := make([]string, 0)
			if hiddenTotal > 0 {
				warnings = append(warnings, fmt.Sprintf("Removed %d invisible Unicode character(s) from post.", hiddenTotal))
			}
			out["hidden_removed"] = hiddenTotal
			out["security_warnings"] = warnings
			return out, nil
		},
	}
}

// toolListScheduledPosts lists unpublished scheduled posts for a Facebook Page.
func toolListScheduledPosts(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_scheduled_posts",
		Group:       "posts",
		Default:     true,
		Description: "List scheduled posts on a Facebook Page. Post messages and links are marked as Untrusted.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("List scheduled Facebook Page posts"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"page_id": map[string]any{"type": "string", "description": "Numeric Facebook Page ID."},
				"fields":  map[string]any{"type": "string", "description": "Optional comma-separated Graph fields to request."},
				"limit":   map[string]any{"type": "integer", "description": "Maximum scheduled posts to return (1-50, default 20)."},
			},
			"required":             []string{"page_id"},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			rawPageID, err := call.String("page_id")
			if err != nil {
				return nil, err
			}
			pageID, err := validateIdentifier("page_id", rawPageID)
			if err != nil {
				return nil, err
			}
			fields, err := call.String("fields")
			if err != nil {
				return nil, err
			}
			limit, err := resolveBoundedLimit(call, maxListLimit)
			if err != nil {
				return nil, err
			}

			lim := int64(limit)
			res, _, err := acc.Client.fb.GetScheduledPosts(ctx, facebook.GetScheduledPostsParams{
				PageID: pageID,
				Fields: fields,
				Limit:  &lim,
			})
			if err != nil {
				return nil, mapReadError(err)
			}

			objs := responseObjects(res.Data)
			if len(objs) == 0 {
				return nil, sdkmcp.NewToolError(
					"upstream_error",
					"Facebook returned an unrecognized scheduled posts payload.",
					"Verify page_id using facebook_list_pages.",
				)
			}

			rawPosts, _ := firstJSONArray(objs, "scheduled_posts", "posts", "data", "items")
			items := make([]map[string]any, 0, len(rawPosts))
			hiddenTotal := 0
			for _, rp := range rawPosts {
				pObj := decodeJSONObject(rp)
				if pObj == nil {
					continue
				}
				entry, h := formatPostObject(pObj)
				hiddenTotal += h
				items = append(items, entry)
			}

			nextCursor, hasNext := extractPagingInfo(objs)
			hasMore := firstJSONBoolPtr(objs, "has_more", "hasMore")
			total := extractTotalCount(objs)
			complete := computeListComplete("", hasNext, hasMore, total, len(items), limit)

			warnings := make([]string, 0)
			if hiddenTotal > 0 {
				warnings = append(warnings, fmt.Sprintf("Removed %d invisible Unicode character(s) from scheduled posts.", hiddenTotal))
			}

			out := map[string]any{
				"account":           acc.Alias,
				"page_id":           pageID,
				"posts":             items,
				"count":             len(items),
				"next_cursor":       nextCursor,
				"complete":          complete,
				"hidden_removed":    hiddenTotal,
				"security_warnings": warnings,
			}
			if total != nil {
				out["total"] = *total
			}
			return out, nil
		},
	}
}

// toolListComments lists comments on a Facebook post or parent comment.
func toolListComments(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_comments",
		Group:       "comments",
		Default:     true,
		Description: "List comments on a Facebook post or comment. Comment text and author names are marked as Untrusted.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("List Facebook comments"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":   map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"object_id": map[string]any{"type": "string", "description": "Post ID or parent comment ID."},
				"page_id":   map[string]any{"type": "string", "description": "Optional numeric Facebook Page ID."},
				"order":     map[string]any{"type": "string", "description": "Optional order: chronological or reverse_chronological."},
				"filter":    map[string]any{"type": "string", "description": "Optional filter: stream or toplevel."},
				"fields":    map[string]any{"type": "string", "description": "Optional comma-separated Graph fields to request."},
				"limit":     map[string]any{"type": "integer", "description": "Maximum comments to return (1-50, default 20)."},
				"after":     map[string]any{"type": "string", "description": "Forward pagination cursor from a previous response."},
			},
			"required":             []string{"object_id"},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			rawObjID, err := call.String("object_id")
			if err != nil {
				return nil, err
			}
			objectID, err := validateIdentifier("object_id", rawObjID)
			if err != nil {
				return nil, err
			}
			rawPageID, err := call.String("page_id")
			if err != nil {
				return nil, err
			}
			pageID, err := validateOptionalIdentifier("page_id", rawPageID)
			if err != nil {
				return nil, err
			}
			order, err := call.String("order")
			if err != nil {
				return nil, err
			}
			filter, err := call.String("filter")
			if err != nil {
				return nil, err
			}
			fields, err := call.String("fields")
			if err != nil {
				return nil, err
			}
			limit, err := resolveBoundedLimit(call, maxListLimit)
			if err != nil {
				return nil, err
			}
			after, err := call.String("after")
			if err != nil {
				return nil, err
			}

			lim := int64(limit)
			res, _, err := acc.Client.fb.GetComments(ctx, facebook.GetCommentsParams{
				ObjectID: objectID,
				PageID:   pageID,
				Order:    order,
				Filter:   filter,
				Fields:   fields,
				Limit:    &lim,
				After:    after,
			})
			if err != nil {
				return nil, mapReadError(err)
			}

			objs := responseObjects(res.Data)
			if len(objs) == 0 {
				return nil, sdkmcp.NewToolError(
					"upstream_error",
					"Facebook returned an unrecognized comments payload.",
					"Verify object_id using facebook_list_page_posts.",
				)
			}

			rawComments, _ := firstJSONArray(objs, "comments", "data", "items")
			items := make([]map[string]any, 0, len(rawComments))
			hiddenTotal := 0
			for _, rc := range rawComments {
				cObj := decodeJSONObject(rc)
				if cObj == nil {
					continue
				}
				cObjs := []map[string]json.RawMessage{cObj}
				entry := map[string]any{
					"comment_id":   firstJSONString(cObjs, "id", "comment_id"),
					"created_time": firstJSONString(cObjs, "created_time"),
				}
				if u, h := untrustedField("facebook_comment_message", firstJSONString(cObjs, "message")); u != nil {
					entry["message"] = u
					hiddenTotal += h
				}
				if fromRaw, ok := cObj["from"]; ok {
					if author, h := formatAuthorObject(fromRaw); author != nil {
						entry["from"] = author
						hiddenTotal += h
					}
				}
				if likes := firstJSONInt64Ptr(cObjs, "like_count"); likes != nil {
					entry["like_count"] = *likes
				}
				if replies := firstJSONInt64Ptr(cObjs, "comment_count"); replies != nil {
					entry["comment_count"] = *replies
				}
				items = append(items, entry)
			}

			nextCursor, hasNext := extractPagingInfo(objs)
			hasMore := firstJSONBoolPtr(objs, "has_more", "hasMore")
			total := extractTotalCount(objs)
			complete := computeListComplete(after, hasNext, hasMore, total, len(items), limit)

			warnings := make([]string, 0)
			if hiddenTotal > 0 {
				warnings = append(warnings, fmt.Sprintf("Removed %d invisible Unicode character(s) from comments.", hiddenTotal))
			}

			out := map[string]any{
				"account":           acc.Alias,
				"object_id":         objectID,
				"comments":          items,
				"count":             len(items),
				"next_cursor":       nextCursor,
				"complete":          complete,
				"hidden_removed":    hiddenTotal,
				"security_warnings": warnings,
			}
			if total != nil {
				out["total"] = *total
			}
			return out, nil
		},
	}
}

// formatInsightsMetrics converts a Facebook Insights data array into safe
// metric maps with titles and descriptions marked as Untrusted.
func formatInsightsMetrics(rawMetrics []json.RawMessage) ([]map[string]any, int) {
	items := make([]map[string]any, 0, len(rawMetrics))
	hiddenTotal := 0
	for _, rm := range rawMetrics {
		mObj := decodeJSONObject(rm)
		if mObj == nil {
			continue
		}
		mObjs := []map[string]json.RawMessage{mObj}
		entry := map[string]any{
			"name":   firstJSONString(mObjs, "name"),
			"period": firstJSONString(mObjs, "period"),
		}
		if id := firstJSONString(mObjs, "id"); id != "" {
			entry["id"] = id
		}
		if u, h := untrustedField("facebook_insight_title", firstJSONString(mObjs, "title")); u != nil {
			entry["title"] = u
			hiddenTotal += h
		}
		if u, h := untrustedField("facebook_insight_description", firstJSONString(mObjs, "description")); u != nil {
			entry["description"] = u
			hiddenTotal += h
		}
		if valsRaw, ok := firstJSONArray(mObjs, "values"); ok {
			vals := make([]any, 0, len(valsRaw))
			for _, vr := range valsRaw {
				var v any
				if json.Unmarshal(vr, &v) == nil {
					vals = append(vals, v)
				}
			}
			entry["values"] = vals
		}
		items = append(items, entry)
	}
	return items, hiddenTotal
}

// toolGetPageInsights retrieves analytics metrics for a Facebook Page.
func toolGetPageInsights(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_page_insights",
		Group:       "insights",
		Default:     true,
		Description: "Get analytics insights for a Facebook Page over a period or date range.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Get Facebook Page insights"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"page_id": map[string]any{"type": "string", "description": "Numeric Facebook Page ID."},
				"metrics": map[string]any{"type": "string", "description": "Optional comma-separated metric names."},
				"period":  map[string]any{"type": "string", "description": "Optional period: day, week, days_28, month, or lifetime."},
				"since":   map[string]any{"type": "string", "description": "Optional start date or Unix timestamp."},
				"until":   map[string]any{"type": "string", "description": "Optional end date or Unix timestamp."},
			},
			"required":             []string{"page_id"},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			rawPageID, err := call.String("page_id")
			if err != nil {
				return nil, err
			}
			pageID, err := validateIdentifier("page_id", rawPageID)
			if err != nil {
				return nil, err
			}
			metrics, err := call.String("metrics")
			if err != nil {
				return nil, err
			}
			period, err := call.String("period")
			if err != nil {
				return nil, err
			}
			since, err := call.String("since")
			if err != nil {
				return nil, err
			}
			until, err := call.String("until")
			if err != nil {
				return nil, err
			}

			res, _, err := acc.Client.fb.GetPageInsights(ctx, facebook.GetPageInsightsParams{
				PageID:  pageID,
				Metrics: metrics,
				Period:  period,
				Since:   since,
				Until:   until,
			})
			if err != nil {
				return nil, mapReadError(err)
			}

			objs := responseObjects(res.Data)
			if len(objs) == 0 {
				return nil, sdkmcp.NewToolError(
					"upstream_error",
					"Facebook returned an unrecognized Page insights payload.",
					"Verify page_id and metric names.",
				)
			}

			rawMetrics, _ := firstJSONArray(objs, "insights", "metrics", "data")
			items, hiddenTotal := formatInsightsMetrics(rawMetrics)
			_, hasNext := extractPagingInfo(objs)
			hasMore := firstJSONBoolPtr(objs, "has_more", "hasMore")
			total := extractTotalCount(objs)
			complete := computeListComplete("", hasNext, hasMore, total, len(items), 0)

			warnings := make([]string, 0)
			if hiddenTotal > 0 {
				warnings = append(warnings, fmt.Sprintf("Removed %d invisible Unicode character(s) from Page insights.", hiddenTotal))
			}

			out := map[string]any{
				"account":           acc.Alias,
				"page_id":           pageID,
				"metrics":           items,
				"count":             len(items),
				"complete":          complete,
				"hidden_removed":    hiddenTotal,
				"security_warnings": warnings,
			}
			if total != nil {
				out["total"] = *total
			}
			return out, nil
		},
	}
}

// toolGetPostInsights retrieves analytics metrics for a Facebook post.
func toolGetPostInsights(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_post_insights",
		Group:       "insights",
		Default:     true,
		Description: "Get analytics insights for a Facebook post by post_id.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Get Facebook post insights"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"post_id": map[string]any{"type": "string", "description": "Facebook post ID."},
				"page_id": map[string]any{"type": "string", "description": "Optional numeric Facebook Page ID."},
				"metrics": map[string]any{"type": "string", "description": "Optional comma-separated metric names."},
				"period":  map[string]any{"type": "string", "description": "Optional metric period (for example, lifetime)."},
			},
			"required":             []string{"post_id"},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			rawPostID, err := call.String("post_id")
			if err != nil {
				return nil, err
			}
			postID, err := validateIdentifier("post_id", rawPostID)
			if err != nil {
				return nil, err
			}
			rawPageID, err := call.String("page_id")
			if err != nil {
				return nil, err
			}
			pageID, err := validateOptionalIdentifier("page_id", rawPageID)
			if err != nil {
				return nil, err
			}
			metrics, err := call.String("metrics")
			if err != nil {
				return nil, err
			}
			period, err := call.String("period")
			if err != nil {
				return nil, err
			}

			res, _, err := acc.Client.fb.GetPostInsights(ctx, facebook.GetPostInsightsParams{
				PostID:  postID,
				PageID:  pageID,
				Metrics: metrics,
				Period:  period,
			})
			if err != nil {
				return nil, mapReadError(err)
			}

			objs := responseObjects(res.Data)
			if len(objs) == 0 {
				return nil, sdkmcp.NewToolError(
					"upstream_error",
					"Facebook returned an unrecognized post insights payload.",
					"Verify post_id and metric names.",
				)
			}

			rawMetrics, _ := firstJSONArray(objs, "insights", "metrics", "data")
			items, hiddenTotal := formatInsightsMetrics(rawMetrics)
			_, hasNext := extractPagingInfo(objs)
			hasMore := firstJSONBoolPtr(objs, "has_more", "hasMore")
			total := extractTotalCount(objs)
			complete := computeListComplete("", hasNext, hasMore, total, len(items), 0)

			warnings := make([]string, 0)
			if hiddenTotal > 0 {
				warnings = append(warnings, fmt.Sprintf("Removed %d invisible Unicode character(s) from post insights.", hiddenTotal))
			}

			out := map[string]any{
				"account":           acc.Alias,
				"post_id":           postID,
				"metrics":           items,
				"count":             len(items),
				"complete":          complete,
				"hidden_removed":    hiddenTotal,
				"security_warnings": warnings,
			}
			if total != nil {
				out["total"] = *total
			}
			return out, nil
		},
	}
}

// toolListConversations lists Messenger conversations on a Facebook Page.
func toolListConversations(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_conversations",
		Group:       "messenger_read",
		Default:     true,
		Description: "List Messenger conversations for a Facebook Page. Participant names and snippets are marked as Untrusted.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("List Facebook Page Messenger conversations"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"page_id": map[string]any{"type": "string", "description": "Numeric Facebook Page ID."},
				"fields":  map[string]any{"type": "string", "description": "Optional comma-separated Graph fields to request."},
				"limit":   map[string]any{"type": "integer", "description": "Maximum conversations to return (1-25, default 20)."},
				"after":   map[string]any{"type": "string", "description": "Forward pagination cursor from a previous response."},
			},
			"required":             []string{"page_id"},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			rawPageID, err := call.String("page_id")
			if err != nil {
				return nil, err
			}
			pageID, err := validateIdentifier("page_id", rawPageID)
			if err != nil {
				return nil, err
			}
			fields, err := call.String("fields")
			if err != nil {
				return nil, err
			}
			limit, err := resolveBoundedLimit(call, maxMessengerLimit)
			if err != nil {
				return nil, err
			}
			after, err := call.String("after")
			if err != nil {
				return nil, err
			}

			lim := int64(limit)
			res, _, err := acc.Client.fb.GetPageConversations(ctx, facebook.GetPageConversationsParams{
				PageID: pageID,
				Fields: fields,
				Limit:  &lim,
				After:  after,
			})
			if err != nil {
				return nil, mapReadError(err)
			}

			objs := responseObjects(res.Data)
			if len(objs) == 0 {
				return nil, sdkmcp.NewToolError(
					"upstream_error",
					"Facebook returned an unrecognized conversations payload.",
					"Verify page_id using facebook_list_pages.",
				)
			}

			rawConvs, _ := firstJSONArray(objs, "conversations", "data", "items")
			items := make([]map[string]any, 0, len(rawConvs))
			hiddenTotal := 0
			for _, rc := range rawConvs {
				cObj := decodeJSONObject(rc)
				if cObj == nil {
					continue
				}
				cObjs := []map[string]json.RawMessage{cObj}
				entry := map[string]any{
					"conversation_id": firstJSONString(cObjs, "id", "conversation_id"),
					"updated_time":    firstJSONString(cObjs, "updated_time"),
				}
				if u, h := untrustedField("facebook_messenger_snippet", firstJSONString(cObjs, "snippet")); u != nil {
					entry["snippet"] = u
					hiddenTotal += h
				}
				if u, h := untrustedField("facebook_url", firstJSONString(cObjs, "link")); u != nil {
					entry["link"] = u
					hiddenTotal += h
				}
				if msgCount := firstJSONInt64Ptr(cObjs, "message_count"); msgCount != nil {
					entry["message_count"] = *msgCount
				}
				if unread := firstJSONInt64Ptr(cObjs, "unread_count"); unread != nil {
					entry["unread_count"] = *unread
				}
				if pRaw, ok := cObj["participants"]; ok {
					pObjs := responseObjects(pRaw)
					if rawParts, ok := firstJSONArray(pObjs, "data"); ok {
						parts := make([]map[string]any, 0, len(rawParts))
						for _, rp := range rawParts {
							if author, h := formatAuthorObject(rp); author != nil {
								parts = append(parts, author)
								hiddenTotal += h
							}
						}
						entry["participants"] = parts
					}
				}
				items = append(items, entry)
			}

			nextCursor, hasNext := extractPagingInfo(objs)
			hasMore := firstJSONBoolPtr(objs, "has_more", "hasMore")
			total := extractTotalCount(objs)
			complete := computeListComplete(after, hasNext, hasMore, total, len(items), limit)

			warnings := make([]string, 0)
			if hiddenTotal > 0 {
				warnings = append(warnings, fmt.Sprintf("Removed %d invisible Unicode character(s) from conversations.", hiddenTotal))
			}

			out := map[string]any{
				"account":           acc.Alias,
				"page_id":           pageID,
				"conversations":     items,
				"count":             len(items),
				"next_cursor":       nextCursor,
				"complete":          complete,
				"hidden_removed":    hiddenTotal,
				"security_warnings": warnings,
			}
			if total != nil {
				out["total"] = *total
			}
			return out, nil
		},
	}
}

// toolGetConversationMessages reads messages from a Messenger conversation on
// a Facebook Page, verifying conversation_id when returned and marking all
// external message text and sender names as Untrusted.
func toolGetConversationMessages(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_conversation_messages",
		Group:       "messenger_read",
		Default:     true,
		Description: "Read messages in a Facebook Page Messenger conversation. Message text and sender names are marked as Untrusted.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Get Facebook Messenger conversation messages"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":         map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"page_id":         map[string]any{"type": "string", "description": "Numeric Facebook Page ID."},
				"conversation_id": map[string]any{"type": "string", "description": "Messenger conversation ID (for example, t_123456)."},
				"fields":          map[string]any{"type": "string", "description": "Optional comma-separated Graph fields to request."},
				"limit":           map[string]any{"type": "integer", "description": "Maximum messages to return (1-25, default 20)."},
				"after":           map[string]any{"type": "string", "description": "Forward pagination cursor from a previous response."},
			},
			"required":             []string{"page_id", "conversation_id"},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			rawPageID, err := call.String("page_id")
			if err != nil {
				return nil, err
			}
			pageID, err := validateIdentifier("page_id", rawPageID)
			if err != nil {
				return nil, err
			}
			rawConvID, err := call.String("conversation_id")
			if err != nil {
				return nil, err
			}
			convID, err := validateIdentifier("conversation_id", rawConvID)
			if err != nil {
				return nil, err
			}
			fields, err := call.String("fields")
			if err != nil {
				return nil, err
			}
			limit, err := resolveBoundedLimit(call, maxMessengerLimit)
			if err != nil {
				return nil, err
			}
			after, err := call.String("after")
			if err != nil {
				return nil, err
			}

			lim := int64(limit)
			res, _, err := acc.Client.fb.GetConversationMessages(ctx, facebook.GetConversationMessagesParams{
				PageID:         pageID,
				ConversationID: convID,
				Fields:         fields,
				Limit:          &lim,
				After:          after,
			})
			if err != nil {
				return nil, mapReadError(err)
			}

			objs := responseObjects(res.Data)
			if len(objs) == 0 {
				return nil, sdkmcp.NewToolError(
					"not_found",
					fmt.Sprintf("Conversation %q returned an unrecognized payload.", convID),
					"Verify conversation_id using facebook_list_conversations.",
				)
			}
			if returnedConvID := firstJSONString(objs, "conversation_id", "id"); returnedConvID != "" && returnedConvID != convID {
				return nil, verifyReturnedID("conversation", convID, returnedConvID, "Verify conversation_id using facebook_list_conversations.")
			}

			rawMsgs, _ := firstJSONArray(objs, "messages", "data", "items")
			items := make([]map[string]any, 0, len(rawMsgs))
			hiddenTotal := 0
			for _, rm := range rawMsgs {
				mObj := decodeJSONObject(rm)
				if mObj == nil {
					continue
				}
				mObjs := []map[string]json.RawMessage{mObj}
				entry := map[string]any{
					"message_id":   firstJSONString(mObjs, "id", "message_id"),
					"created_time": firstJSONString(mObjs, "created_time"),
				}
				if u, h := untrustedField("facebook_messenger_message", firstJSONString(mObjs, "message")); u != nil {
					entry["message"] = u
					hiddenTotal += h
				}
				if fromRaw, ok := mObj["from"]; ok {
					if author, h := formatAuthorObject(fromRaw); author != nil {
						entry["from"] = author
						hiddenTotal += h
					}
				}
				items = append(items, entry)
			}

			nextCursor, hasNext := extractPagingInfo(objs)
			hasMore := firstJSONBoolPtr(objs, "has_more", "hasMore")
			total := extractTotalCount(objs)
			complete := computeListComplete(after, hasNext, hasMore, total, len(items), limit)

			warnings := make([]string, 0)
			if hiddenTotal > 0 {
				warnings = append(warnings, fmt.Sprintf("Removed %d invisible Unicode character(s) from Messenger messages.", hiddenTotal))
			}

			out := map[string]any{
				"account":           acc.Alias,
				"page_id":           pageID,
				"conversation_id":   convID,
				"messages":          items,
				"count":             len(items),
				"next_cursor":       nextCursor,
				"complete":          complete,
				"hidden_removed":    hiddenTotal,
				"security_warnings": warnings,
				"links_fetched":     false,
				"images_fetched":    false,
			}
			if total != nil {
				out["total"] = *total
			}
			return out, nil
		},
	}
}
