package instagrammcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	instagram "github.com/promovaweb/go-sdk/connectors/composio/instagram"
)

// defaultTools documents defaultTools in the Instagram MCP module.
func defaultTools(reg *AccountRegistry) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		{
			Name:        "list_accounts",
			Group:       "default",
			Default:     true,
			Description: "List registered Instagram accounts available to the current caller (aliases and labels only; no secrets).",
			Permission:  sdkmcp.PermissionRead,
			InputSchema: mustSchema(map[string]any{
				"type":                 "object",
				"properties":           map[string]any{},
				"additionalProperties": false,
			}),
			Handler: func(_ context.Context, call sdkmcp.ToolCall) (any, error) {
				list := reg.List(call.Identity.Subject)
				return map[string]any{
					"count":    len(list),
					"accounts": list,
					"complete": true,
				}, nil
			},
		},
		toolGetProfile(reg),
		toolListPosts(reg),
		toolGetPost(reg),
		toolGetPostInsights(reg),
		toolGetAccountInsights(reg),
		toolListComments(reg),
		toolListCommentReplies(reg),
	}
}

// toolGetProfile documents toolGetProfile in the Instagram MCP module.
func toolGetProfile(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_profile",
		Group:       "default",
		Default:     true,
		Description: "Get Instagram Business/Creator profile summary and optional 24-hour publishing quota.",
		Permission:  sdkmcp.PermissionRead,
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": map[string]any{
					"type":        "string",
					"description": "Account alias from instagram_list_accounts (optional when only one account is registered).",
				},
				"ig_user_id": map[string]any{
					"type":        "string",
					"description": "Optional numeric Instagram Business/Creator user ID.",
				},
				"include_publishing_limit": map[string]any{
					"type":        "boolean",
					"description": "When true, also fetches the 24-hour content publishing quota usage.",
				},
			},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveVerifiedAccount(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			igUserID := strings.TrimSpace(argString(call, "ig_user_id"))
			if igUserID != "" {
				igUserID, err = validateNumericID(igUserID, "ig_user_id")
				if err != nil {
					return nil, err
				}
			}
			p, err := fetchProfile(ctx, acc.Client.instagram, igUserID)
			if err != nil {
				return nil, err
			}
			out := map[string]any{
				"account":         acc.Alias,
				"ig_user_id":      p.ID,
				"username":        sdkmcp.Untrusted("instagram_profile", p.Username),
				"name":            sdkmcp.Untrusted("instagram_profile", p.Name),
				"biography":       sdkmcp.Untrusted("instagram_profile", p.Biography),
				"account_type":    p.AccountType,
				"followers_count": p.FollowersCount,
				"follows_count":   p.FollowsCount,
				"media_count":     p.MediaCount,
			}
			if argBool(call, "include_publishing_limit") {
				tr, _, err := acc.Client.instagram.GetPublishingLimit(ctx, instagram.GetPublishingLimitParams{
					IGUserID: p.ID,
					Fields:   "quota_usage,config",
				})
				if err != nil {
					return nil, mapReadError(err)
				}
				var quota map[string]any
				if err := tr.Decode(&quota); err != nil {
					return nil, sdkmcp.NewToolError("upstream_error", "Could not decode publishing limit payload.", "Retry the request.")
				}
				out["publishing_limit"] = quota
			}
			return out, nil
		},
	}
}

// toolListPosts documents toolListPosts in the Instagram MCP module.
func toolListPosts(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_posts",
		Group:       "default",
		Default:     true,
		Description: "List recent Instagram posts, reels, and carousels with captions and engagement counters.",
		Permission:  sdkmcp.PermissionRead,
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": map[string]any{
					"type":        "string",
					"description": "Account alias from instagram_list_accounts.",
				},
				"ig_user_id": map[string]any{
					"type":        "string",
					"description": "Optional numeric Instagram user ID; resolved automatically from the profile when omitted.",
				},
				"limit": map[string]any{
					"type":        "integer",
					"description": "Maximum number of posts to return (1-50, default 20).",
				},
				"after": map[string]any{
					"type":        "string",
					"description": "Pagination cursor returned as next_cursor by a previous call.",
				},
			},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveVerifiedAccount(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			limit, err := normalizePageLimit(argInt(call, "limit"))
			if err != nil {
				return nil, err
			}
			igUserID := strings.TrimSpace(argString(call, "ig_user_id"))
			if igUserID != "" {
				igUserID, err = validateNumericID(igUserID, "ig_user_id")
				if err != nil {
					return nil, err
				}
			} else {
				var p igProfileInfo
				p, err = fetchProfile(ctx, acc.Client.instagram, "")
				if err != nil {
					return nil, err
				}
				igUserID = p.ID
			}
			lim64 := int64(limit)
			//nolint:staticcheck // SA1019: both Composio Instagram media listing actions carry upstream Deprecated notices.
			tr, _, err := acc.Client.instagram.ListMedia(ctx, instagram.ListMediaParams{
				IGUserID: igUserID,
				Limit:    &lim64,
				After:    strings.TrimSpace(argString(call, "after")),
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			var env graphPageEnvelope
			if err := tr.Decode(&env); err != nil {
				return nil, sdkmcp.NewToolError("upstream_error", "Could not decode Instagram posts payload.", "Retry the request.")
			}
			posts := make([]map[string]any, 0, len(env.Data))
			for _, item := range env.Data {
				posts = append(posts, map[string]any{
					"id":                 jsonStringField(item, "id"),
					"media_type":         jsonStringField(item, "media_type"),
					"media_product_type": jsonStringField(item, "media_product_type"),
					"timestamp":          jsonStringField(item, "timestamp"),
					"permalink":          jsonStringField(item, "permalink"),
					"like_count":         jsonIntField(item, "like_count"),
					"comments_count":     jsonIntField(item, "comments_count"),
					"caption":            sdkmcp.Untrusted("instagram_post", jsonStringField(item, "caption")),
				})
			}
			nextCursor, complete := nextCursorAndComplete(env)
			return map[string]any{
				"account":     acc.Alias,
				"ig_user_id":  igUserID,
				"posts":       posts,
				"next_cursor": nextCursor,
				"complete":    complete,
			}, nil
		},
	}
}

// toolGetPost documents toolGetPost in the Instagram MCP module.
func toolGetPost(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_post",
		Group:       "default",
		Default:     true,
		Description: "Get details of a single Instagram post, reel, or carousel by numeric media ID.",
		Permission:  sdkmcp.PermissionRead,
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": map[string]any{
					"type":        "string",
					"description": "Account alias from instagram_list_accounts.",
				},
				"media_id": map[string]any{
					"type":        "string",
					"description": "Numeric Instagram media ID.",
				},
			},
			"required":             []string{"media_id"},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveVerifiedAccount(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			mediaID, err := validateNumericID(argString(call, "media_id"), "media_id")
			if err != nil {
				return nil, err
			}
			obj, err := fetchMediaStrict(ctx, acc.Client.instagram, mediaID)
			if err != nil {
				return nil, err
			}
			return map[string]any{
				"account":            acc.Alias,
				"id":                 mediaID,
				"media_type":         jsonStringField(obj, "media_type"),
				"media_product_type": jsonStringField(obj, "media_product_type"),
				"timestamp":          jsonStringField(obj, "timestamp"),
				"permalink":          jsonStringField(obj, "permalink"),
				"like_count":         jsonIntField(obj, "like_count"),
				"comments_count":     jsonIntField(obj, "comments_count"),
				"username":           sdkmcp.Untrusted("instagram_post", jsonStringField(obj, "username")),
				"caption":            sdkmcp.Untrusted("instagram_post", jsonStringField(obj, "caption")),
			}, nil
		},
	}
}

// toolGetPostInsights documents toolGetPostInsights in the Instagram MCP module.
func toolGetPostInsights(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_post_insights",
		Group:       "default",
		Default:     true,
		Description: "Get performance metrics (reach, views, likes, comments, shares, saved) for an Instagram post.",
		Permission:  sdkmcp.PermissionRead,
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": map[string]any{
					"type":        "string",
					"description": "Account alias from instagram_list_accounts.",
				},
				"media_id": map[string]any{
					"type":        "string",
					"description": "Numeric Instagram media ID.",
				},
				"metrics": map[string]any{
					"type":        "string",
					"description": "Optional comma-separated metric names (for example, 'reach,saved,shares,likes,comments').",
				},
			},
			"required":             []string{"media_id"},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveVerifiedAccount(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			mediaID, err := validateNumericID(argString(call, "media_id"), "media_id")
			if err != nil {
				return nil, err
			}
			metrics := strings.TrimSpace(argString(call, "metrics"))
			if metrics == "" {
				metrics = "reach,saved,shares,likes,comments,total_interactions"
			}
			metricList := make([]json.RawMessage, 0)
			for _, part := range strings.Split(metrics, ",") {
				m := strings.TrimSpace(part)
				if m != "" {
					b, _ := json.Marshal(m)
					metricList = append(metricList, json.RawMessage(b))
				}
			}
			tr, _, err := acc.Client.instagram.GetMediaInsights(ctx, instagram.GetMediaInsightsParams{
				IGMediaID: mediaID,
				Metric:    metricList,
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			var env graphPageEnvelope
			if err := tr.Decode(&env); err != nil {
				return nil, sdkmcp.NewToolError("upstream_error", "Could not decode post insights payload.", "Retry or specify valid metric names for this media type.")
			}
			items := make([]map[string]any, 0, len(env.Data))
			for _, row := range env.Data {
				items = append(items, map[string]any{
					"name":   jsonStringField(row, "name"),
					"period": jsonStringField(row, "period"),
					"title":  jsonStringField(row, "title"),
					"values": row["values"],
				})
			}
			return map[string]any{
				"account":  acc.Alias,
				"media_id": mediaID,
				"metrics":  items,
				"complete": true,
			}, nil
		},
	}
}

// toolGetAccountInsights documents toolGetAccountInsights in the Instagram MCP module.
func toolGetAccountInsights(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_account_insights",
		Group:       "default",
		Default:     true,
		Description: "Get Instagram Business/Creator account-level performance metrics for a period.",
		Permission:  sdkmcp.PermissionRead,
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": map[string]any{
					"type":        "string",
					"description": "Account alias from instagram_list_accounts.",
				},
				"ig_user_id": map[string]any{
					"type":        "string",
					"description": "Optional numeric Instagram user ID; resolved automatically when omitted.",
				},
				"period": map[string]any{
					"type":        "string",
					"enum":        []string{"day", "week", "days_28", "lifetime"},
					"description": "Aggregation period (default 'day').",
				},
				"metrics": map[string]any{
					"type":        "string",
					"description": "Optional comma-separated metric names (default 'reach,accounts_engaged,profile_views').",
				},
			},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveVerifiedAccount(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			igUserID := strings.TrimSpace(argString(call, "ig_user_id"))
			if igUserID != "" {
				igUserID, err = validateNumericID(igUserID, "ig_user_id")
				if err != nil {
					return nil, err
				}
			} else {
				var p igProfileInfo
				p, err = fetchProfile(ctx, acc.Client.instagram, "")
				if err != nil {
					return nil, err
				}
				igUserID = p.ID
			}
			period := strings.TrimSpace(argString(call, "period"))
			if period == "" {
				period = "day"
			}
			switch period {
			case "day", "week", "days_28", "lifetime":
			default:
				return nil, sdkmcp.NewToolError("invalid_argument", fmt.Sprintf("invalid period %q", period), "Use day, week, days_28, or lifetime.")
			}
			metricsRaw := strings.TrimSpace(argString(call, "metrics"))
			if metricsRaw == "" {
				metricsRaw = "reach,accounts_engaged,profile_views"
			}
			metricList := make([]json.RawMessage, 0)
			for _, part := range strings.Split(metricsRaw, ",") {
				m := strings.TrimSpace(part)
				if m != "" {
					b, _ := json.Marshal(m)
					metricList = append(metricList, json.RawMessage(b))
				}
			}
			tr, _, err := acc.Client.instagram.GetUserInsights(ctx, instagram.GetUserInsightsParams{
				IGUserID: igUserID,
				Period:   period,
				Metric:   metricList,
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			var env graphPageEnvelope
			if err := tr.Decode(&env); err != nil {
				return nil, sdkmcp.NewToolError("upstream_error", "Could not decode account insights payload.", "Retry with valid metric names.")
			}
			items := make([]map[string]any, 0, len(env.Data))
			for _, row := range env.Data {
				items = append(items, map[string]any{
					"name":   jsonStringField(row, "name"),
					"period": jsonStringField(row, "period"),
					"title":  jsonStringField(row, "title"),
					"values": row["values"],
				})
			}
			return map[string]any{
				"account":    acc.Alias,
				"ig_user_id": igUserID,
				"period":     period,
				"metrics":    items,
				"complete":   true,
			}, nil
		},
	}
}

// toolListComments documents toolListComments in the Instagram MCP module.
func toolListComments(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_comments",
		Group:       "default",
		Default:     true,
		Description: "List comments on an Instagram post, optionally filtering only unanswered comments.",
		Permission:  sdkmcp.PermissionRead,
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": map[string]any{
					"type":        "string",
					"description": "Account alias from instagram_list_accounts.",
				},
				"media_id": map[string]any{
					"type":        "string",
					"description": "Numeric Instagram media ID.",
				},
				"unanswered_only": map[string]any{
					"type":        "boolean",
					"description": "When true, returns only comments that do not yet have a reply from the account.",
				},
				"limit": map[string]any{
					"type":        "integer",
					"description": "Maximum number of comments to scan per page (1-50, default 20).",
				},
				"after": map[string]any{
					"type":        "string",
					"description": "Pagination cursor returned as next_cursor by a previous call.",
				},
			},
			"required":             []string{"media_id"},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveVerifiedAccount(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			mediaID, err := validateNumericID(argString(call, "media_id"), "media_id")
			if err != nil {
				return nil, err
			}
			limit, err := normalizePageLimit(argInt(call, "limit"))
			if err != nil {
				return nil, err
			}
			unansweredOnly := argBool(call, "unanswered_only")
			var ownUsername string
			if unansweredOnly {
				var p igProfileInfo
				p, err = fetchProfile(ctx, acc.Client.instagram, "")
				if err != nil {
					return nil, err
				}
				ownUsername = strings.ToLower(strings.TrimSpace(p.Username))
			}

			lim64 := int64(limit)
			//nolint:staticcheck // SA1019: both Composio Instagram comment listing actions carry upstream Deprecated notices.
			tr, _, err := acc.Client.instagram.ListPostComments(ctx, instagram.ListPostCommentsParams{
				IGPostID: mediaID,
				Fields:   "id,text,username,timestamp,hidden,like_count,replies{id,username,text,timestamp}",
				Limit:    &lim64,
				After:    strings.TrimSpace(argString(call, "after")),
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			var env graphPageEnvelope
			if err := tr.Decode(&env); err != nil {
				return nil, sdkmcp.NewToolError("upstream_error", "Could not decode Instagram comments payload.", "Retry the request.")
			}

			comments := make([]map[string]any, 0, len(env.Data))
			for _, item := range env.Data {
				author := jsonStringField(item, "username")
				var hidden bool
				if raw, ok := item["hidden"]; ok {
					_ = json.Unmarshal(raw, &hidden)
				}
				repliedByOwner := false
				replyCount := 0
				if rawReplies, ok := item["replies"]; ok && len(rawReplies) > 0 {
					var repEnv graphPageEnvelope
					if json.Unmarshal(rawReplies, &repEnv) == nil {
						replyCount = len(repEnv.Data)
						for _, rep := range repEnv.Data {
							if ownUsername != "" && strings.EqualFold(jsonStringField(rep, "username"), ownUsername) {
								repliedByOwner = true
							}
						}
					}
				}
				if unansweredOnly {
					if ownUsername != "" && strings.EqualFold(author, ownUsername) {
						continue
					}
					if repliedByOwner {
						continue
					}
				}
				comments = append(comments, map[string]any{
					"id":          jsonStringField(item, "id"),
					"username":    sdkmcp.Untrusted("instagram_comment", author),
					"text":        sdkmcp.Untrusted("instagram_comment", jsonStringField(item, "text")),
					"timestamp":   jsonStringField(item, "timestamp"),
					"hidden":      hidden,
					"like_count":  jsonIntField(item, "like_count"),
					"reply_count": replyCount,
				})
			}
			nextCursor, complete := nextCursorAndComplete(env)
			return map[string]any{
				"account":         acc.Alias,
				"media_id":        mediaID,
				"unanswered_only": unansweredOnly,
				"comments":        comments,
				"next_cursor":     nextCursor,
				"complete":        complete,
			}, nil
		},
	}
}

// toolListCommentReplies documents toolListCommentReplies in the Instagram MCP module.
func toolListCommentReplies(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_comment_replies",
		Group:       "default",
		Default:     true,
		Description: "List replies to a specific Instagram comment.",
		Permission:  sdkmcp.PermissionRead,
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": map[string]any{
					"type":        "string",
					"description": "Account alias from instagram_list_accounts.",
				},
				"comment_id": map[string]any{
					"type":        "string",
					"description": "Numeric Instagram comment ID.",
				},
				"limit": map[string]any{
					"type":        "integer",
					"description": "Maximum number of replies to return (1-50, default 20).",
				},
				"after": map[string]any{
					"type":        "string",
					"description": "Pagination cursor returned as next_cursor by a previous call.",
				},
			},
			"required":             []string{"comment_id"},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveVerifiedAccount(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			commentID, err := validateNumericID(argString(call, "comment_id"), "comment_id")
			if err != nil {
				return nil, err
			}
			limit, err := normalizePageLimit(argInt(call, "limit"))
			if err != nil {
				return nil, err
			}
			lim64 := int64(limit)
			tr, _, err := acc.Client.instagram.ListCommentReplies(ctx, instagram.ListCommentRepliesParams{
				IGCommentID: commentID,
				Fields:      "id,text,username,timestamp,hidden,like_count",
				Limit:       &lim64,
				After:       strings.TrimSpace(argString(call, "after")),
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			var env graphPageEnvelope
			if err := tr.Decode(&env); err != nil {
				return nil, sdkmcp.NewToolError("upstream_error", "Could not decode comment replies payload.", "Retry the request.")
			}
			replies := make([]map[string]any, 0, len(env.Data))
			for _, item := range env.Data {
				var hidden bool
				if raw, ok := item["hidden"]; ok {
					_ = json.Unmarshal(raw, &hidden)
				}
				replies = append(replies, map[string]any{
					"id":         jsonStringField(item, "id"),
					"username":   sdkmcp.Untrusted("instagram_comment", jsonStringField(item, "username")),
					"text":       sdkmcp.Untrusted("instagram_comment", jsonStringField(item, "text")),
					"timestamp":  jsonStringField(item, "timestamp"),
					"hidden":     hidden,
					"like_count": jsonIntField(item, "like_count"),
				})
			}
			nextCursor, complete := nextCursorAndComplete(env)
			return map[string]any{
				"account":     acc.Alias,
				"comment_id":  commentID,
				"replies":     replies,
				"next_cursor": nextCursor,
				"complete":    complete,
			}, nil
		},
	}
}
