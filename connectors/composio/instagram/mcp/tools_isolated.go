package instagrammcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	instagram "github.com/promovaweb/go-sdk/connectors/composio/instagram"
)

// publishTools documents publishTools in the Instagram MCP module.
func publishTools(reg *AccountRegistry) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		toolPublishPhoto(reg),
		toolPublishVideo(reg),
		toolPublishCarousel(reg),
	}
}

// commentReplyTools documents commentReplyTools in the Instagram MCP module.
func commentReplyTools(reg *AccountRegistry) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		toolReplyComment(reg),
	}
}

// permanentDeleteTools documents permanentDeleteTools in the Instagram MCP module.
func permanentDeleteTools(reg *AccountRegistry) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		toolDeleteComment(reg),
	}
}

// resolveProfileForPublish documents resolveProfileForPublish in the Instagram MCP module.
func resolveProfileForPublish(ctx context.Context, cli *instagram.Client, rawIGUserID string) (igProfileInfo, error) {
	igUserID := strings.TrimSpace(rawIGUserID)
	if igUserID != "" {
		var err error
		igUserID, err = validateNumericID(igUserID, "ig_user_id")
		if err != nil {
			return igProfileInfo{}, err
		}
	}
	return fetchProfile(ctx, cli, igUserID)
}

// toolPublishPhoto documents toolPublishPhoto in the Instagram MCP module.
func toolPublishPhoto(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "publish_photo",
		Group:               GroupPublish,
		Description:         "Publish a public photo post to the Instagram feed from a server-approved HTTPS image URL.",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": map[string]any{
					"type":        "string",
					"description": "Account alias from instagram_list_accounts.",
				},
				"ig_user_id": map[string]any{
					"type":        "string",
					"description": "Optional numeric Instagram Business/Creator user ID; resolved from profile when omitted.",
				},
				"image_url": map[string]any{
					"type":        "string",
					"description": "Public HTTPS image URL on a host explicitly allowed by WithAllowedMediaHosts.",
				},
				"caption": map[string]any{
					"type":        "string",
					"description": "Optional post caption (up to 2,200 characters).",
				},
				"alt_text": map[string]any{
					"type":        "string",
					"description": "Optional accessibility alt text (up to 1,000 characters).",
				},
			},
			"required":             []string{"image_url"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveVerifiedAccount(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			imageURL, err := validateAllowedMediaURL(reg, argString(call, "image_url"), "image_url")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			caption := argString(call, "caption")
			if err = validateCaption(caption); err != nil {
				return sdkmcp.Preview{}, err
			}
			altText := argString(call, "alt_text")
			if err = validateAltText(altText, "alt_text"); err != nil {
				return sdkmcp.Preview{}, err
			}
			p, err := resolveProfileForPublish(ctx, acc.Client.instagram, argString(call, "ig_user_id"))
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			altDisplay := "(none)"
			if strings.TrimSpace(altText) != "" {
				altDisplay = sdkmcp.QuotePreviewLabel(altText)
			}
			return sdkmcp.Preview{
				Summary: fmt.Sprintf(
					"Publish public photo on %s (%s).\nWARNING: PUBLIC CONTENT: this photo will be published immediately and visible to everyone on Instagram.\nAccount: %s\nProfile: %s\nFormat: PHOTO\nVisibility: Public Instagram Feed (immediate)\nImage URL: %s\nAlt text: %s\n%s",
					formatProfileLabel(p), formatAccountDisplay(acc),
					formatAccountDisplay(acc),
					formatProfileLabel(p),
					sdkmcp.QuotePreviewLabel(imageURL),
					altDisplay,
					sdkmcp.FormatPreviewBody("Caption", caption),
				),
				Details: map[string]any{
					"account":    acc.Alias,
					"ig_user_id": p.ID,
					"username":   p.Username,
					"format":     "PHOTO",
					"visibility": "public_feed",
					"image_url":  imageURL,
					"alt_text":   altText,
					"caption":    caption,
				},
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveVerifiedAccount(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			imageURL, err := validateAllowedMediaURL(reg, argString(call, "image_url"), "image_url")
			if err != nil {
				return nil, err
			}
			caption := argString(call, "caption")
			if err = validateCaption(caption); err != nil {
				return nil, err
			}
			altText := argString(call, "alt_text")
			if err = validateAltText(altText, "alt_text"); err != nil {
				return nil, err
			}
			p, err := resolveProfileForPublish(ctx, acc.Client.instagram, argString(call, "ig_user_id"))
			if err != nil {
				return nil, err
			}
			res, err := acc.Client.instagram.PublishPhoto(ctx, instagram.PublishPhotoRequest{
				IGUserID: p.ID,
				ImageURL: imageURL,
				Caption:  caption,
				AltText:  altText,
			})
			if err != nil {
				return nil, mapWriteError(err)
			}
			return map[string]any{
				"account":      acc.Alias,
				"ig_user_id":   p.ID,
				"container_id": res.ContainerID,
				"media_id":     res.MediaID,
				"status":       "published",
			}, nil
		},
	}
}

// toolPublishVideo documents toolPublishVideo in the Instagram MCP module.
func toolPublishVideo(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "publish_video",
		Group:               GroupPublish,
		Description:         "Publish a public Instagram Reel or Story video from a server-approved HTTPS video URL.",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": map[string]any{
					"type":        "string",
					"description": "Account alias from instagram_list_accounts.",
				},
				"ig_user_id": map[string]any{
					"type":        "string",
					"description": "Optional numeric Instagram Business/Creator user ID; resolved from profile when omitted.",
				},
				"video_url": map[string]any{
					"type":        "string",
					"description": "Public HTTPS video URL on a host explicitly allowed by WithAllowedMediaHosts.",
				},
				"media_type": map[string]any{
					"type":        "string",
					"enum":        []string{"REELS", "STORIES"},
					"description": "Video placement: REELS (default) or STORIES.",
				},
				"caption": map[string]any{
					"type":        "string",
					"description": "Optional caption (up to 2,200 characters).",
				},
				"cover_url": map[string]any{
					"type":        "string",
					"description": "Optional public HTTPS cover image URL on an allowed media host.",
				},
			},
			"required":             []string{"video_url"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveVerifiedAccount(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			videoURL, err := validateAllowedMediaURL(reg, argString(call, "video_url"), "video_url")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			mediaType := strings.ToUpper(strings.TrimSpace(argString(call, "media_type")))
			if mediaType == "" {
				mediaType = "REELS"
			}
			visibility := "Public Instagram Reels (immediate)"
			switch mediaType {
			case "REELS":
			case "STORIES":
				visibility = "Instagram Stories (24h, immediate)"
			default:
				return sdkmcp.Preview{}, sdkmcp.NewToolError("invalid_argument", fmt.Sprintf("invalid media_type %q", mediaType), "Use REELS or STORIES.")
			}
			coverURL := strings.TrimSpace(argString(call, "cover_url"))
			caption := argString(call, "caption")
			if mediaType == "STORIES" {
				if strings.TrimSpace(caption) != "" {
					return sdkmcp.Preview{}, sdkmcp.NewToolError(
						"invalid_argument",
						"Instagram Stories do not support captions via the Graph API; the caption would be ignored.",
						"Omit caption when media_type is STORIES, or use media_type=REELS.",
					)
				}
				if coverURL != "" {
					return sdkmcp.Preview{}, sdkmcp.NewToolError(
						"invalid_argument",
						"Instagram Stories do not support cover_url via the Graph API; the custom cover would be ignored.",
						"Omit cover_url when media_type is STORIES, or use media_type=REELS.",
					)
				}
			} else if err = validateCaption(caption); err != nil {
				return sdkmcp.Preview{}, err
			}
			coverDisplay := "(none)"
			if coverURL != "" {
				coverURL, err = validateAllowedMediaURL(reg, coverURL, "cover_url")
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				coverDisplay = sdkmcp.QuotePreviewLabel(coverURL)
			}
			p, err := resolveProfileForPublish(ctx, acc.Client.instagram, argString(call, "ig_user_id"))
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			return sdkmcp.Preview{
				Summary: fmt.Sprintf(
					"Publish %s video on %s (%s).\nWARNING: PUBLIC CONTENT: this video will be published immediately to external Instagram viewers.\nAccount: %s\nProfile: %s\nFormat: %s\nVisibility: %s\nVideo URL: %s\nCover URL: %s\n%s",
					mediaType, formatProfileLabel(p), formatAccountDisplay(acc),
					formatAccountDisplay(acc),
					formatProfileLabel(p),
					mediaType,
					visibility,
					sdkmcp.QuotePreviewLabel(videoURL),
					coverDisplay,
					sdkmcp.FormatPreviewBody("Caption", caption),
				),
				Details: map[string]any{
					"account":    acc.Alias,
					"ig_user_id": p.ID,
					"username":   p.Username,
					"media_type": mediaType,
					"visibility": visibility,
					"video_url":  videoURL,
					"cover_url":  coverURL,
					"caption":    caption,
				},
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveVerifiedAccount(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			videoURL, err := validateAllowedMediaURL(reg, argString(call, "video_url"), "video_url")
			if err != nil {
				return nil, err
			}
			mediaType := strings.ToUpper(strings.TrimSpace(argString(call, "media_type")))
			if mediaType == "" {
				mediaType = "REELS"
			}
			if mediaType != "REELS" && mediaType != "STORIES" {
				return nil, sdkmcp.NewToolError("invalid_argument", fmt.Sprintf("invalid media_type %q", mediaType), "Use REELS or STORIES.")
			}
			coverURL := strings.TrimSpace(argString(call, "cover_url"))
			caption := argString(call, "caption")
			if mediaType == "STORIES" {
				if strings.TrimSpace(caption) != "" {
					return nil, sdkmcp.NewToolError(
						"invalid_argument",
						"Instagram Stories do not support captions via the Graph API; the caption would be ignored.",
						"Omit caption when media_type is STORIES, or use media_type=REELS.",
					)
				}
				if coverURL != "" {
					return nil, sdkmcp.NewToolError(
						"invalid_argument",
						"Instagram Stories do not support cover_url via the Graph API; the custom cover would be ignored.",
						"Omit cover_url when media_type is STORIES, or use media_type=REELS.",
					)
				}
			} else if err = validateCaption(caption); err != nil {
				return nil, err
			}
			if coverURL != "" {
				coverURL, err = validateAllowedMediaURL(reg, coverURL, "cover_url")
				if err != nil {
					return nil, err
				}
			}
			p, err := resolveProfileForPublish(ctx, acc.Client.instagram, argString(call, "ig_user_id"))
			if err != nil {
				return nil, err
			}
			res, err := acc.Client.instagram.PublishVideo(ctx, instagram.PublishVideoRequest{
				IGUserID:  p.ID,
				VideoURL:  videoURL,
				MediaType: mediaType,
				Caption:   caption,
				CoverURL:  coverURL,
			})
			if err != nil {
				return nil, mapWriteError(err)
			}
			return map[string]any{
				"account":      acc.Alias,
				"ig_user_id":   p.ID,
				"media_type":   mediaType,
				"container_id": res.ContainerID,
				"media_id":     res.MediaID,
				"status":       "published",
			}, nil
		},
	}
}

// carouselSlideInput documents carouselSlideInput in the Instagram MCP module.
type carouselSlideInput struct {
	// ImageURL documents carouselSlideInput.ImageURL in the Instagram MCP module.
	ImageURL string `json:"image_url"`
	// VideoURL documents carouselSlideInput.VideoURL in the Instagram MCP module.
	VideoURL string `json:"video_url"`
	// AltText documents carouselSlideInput.AltText in the Instagram MCP module.
	AltText string `json:"alt_text"`
}

// parseCarouselItems documents parseCarouselItems in the Instagram MCP module.
func parseCarouselItems(reg *AccountRegistry, call sdkmcp.ToolCall) ([]instagram.CarouselItem, error) {
	rawItems, err := json.Marshal(call.Arguments["items"])
	if err != nil {
		return nil, sdkmcp.NewToolError("invalid_argument", "items must be an array of slide objects.", "Provide between 2 and 20 slides with image_url or video_url.")
	}
	var slides []carouselSlideInput
	if err := json.Unmarshal(rawItems, &slides); err != nil {
		return nil, sdkmcp.NewToolError("invalid_argument", "items must be an array of slide objects.", "Provide between 2 and 20 slides with image_url or video_url.")
	}
	if len(slides) < minCarouselSlides || len(slides) > maxCarouselSlides {
		return nil, sdkmcp.NewToolError("invalid_argument", fmt.Sprintf("items must contain between %d and %d slides.", minCarouselSlides, maxCarouselSlides), "Provide between 2 and 20 slides.")
	}
	out := make([]instagram.CarouselItem, 0, len(slides))
	for i, slide := range slides {
		img := strings.TrimSpace(slide.ImageURL)
		vid := strings.TrimSpace(slide.VideoURL)
		if (img == "" && vid == "") || (img != "" && vid != "") {
			return nil, sdkmcp.NewToolError("invalid_argument", fmt.Sprintf("slide %d must specify exactly one of image_url or video_url.", i+1), "Set either image_url or video_url on each slide.")
		}
		if img != "" {
			if err := validateAltText(slide.AltText, fmt.Sprintf("slide %d alt_text", i+1)); err != nil {
				return nil, err
			}
			u, err := validateAllowedMediaURL(reg, img, fmt.Sprintf("items[%d].image_url", i))
			if err != nil {
				return nil, err
			}
			out = append(out, instagram.CarouselItem{ImageURL: u, AltText: slide.AltText})
		} else {
			if strings.TrimSpace(slide.AltText) != "" {
				return nil, sdkmcp.NewToolError(
					"invalid_argument",
					fmt.Sprintf("slide %d alt_text is only supported on image slides, not video slides.", i+1),
					"Remove alt_text from video slides.",
				)
			}
			u, err := validateAllowedMediaURL(reg, vid, fmt.Sprintf("items[%d].video_url", i))
			if err != nil {
				return nil, err
			}
			out = append(out, instagram.CarouselItem{VideoURL: u})
		}
	}
	return out, nil
}

// toolPublishCarousel documents toolPublishCarousel in the Instagram MCP module.
func toolPublishCarousel(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "publish_carousel",
		Group:               GroupPublish,
		Description:         "Publish a public multi-slide Instagram carousel (2-20 slides) from server-approved HTTPS media URLs.",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": map[string]any{
					"type":        "string",
					"description": "Account alias from instagram_list_accounts.",
				},
				"ig_user_id": map[string]any{
					"type":        "string",
					"description": "Optional numeric Instagram Business/Creator user ID; resolved from profile when omitted.",
				},
				"items": map[string]any{
					"type":        "array",
					"description": "2 to 20 slides, each with either image_url (optional alt_text) or video_url on an allowed media host.",
					"items": map[string]any{
						"type": "object",
						"properties": map[string]any{
							"image_url": map[string]any{"type": "string"},
							"video_url": map[string]any{"type": "string"},
							"alt_text":  map[string]any{"type": "string"},
						},
						"additionalProperties": false,
					},
				},
				"caption": map[string]any{
					"type":        "string",
					"description": "Optional carousel caption (up to 2,200 characters).",
				},
			},
			"required":             []string{"items"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveVerifiedAccount(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			items, err := parseCarouselItems(reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			caption := argString(call, "caption")
			if err = validateCaption(caption); err != nil {
				return sdkmcp.Preview{}, err
			}
			p, err := resolveProfileForPublish(ctx, acc.Client.instagram, argString(call, "ig_user_id"))
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			var slides strings.Builder
			for i, it := range items {
				if it.ImageURL != "" {
					fmt.Fprintf(&slides, "\n  - Slide %d (image): %s", i+1, sdkmcp.QuotePreviewLabel(it.ImageURL))
					if strings.TrimSpace(it.AltText) != "" {
						fmt.Fprintf(&slides, " [alt=%s]", sdkmcp.QuotePreviewLabel(it.AltText))
					}
				} else {
					fmt.Fprintf(&slides, "\n  - Slide %d (video): %s", i+1, sdkmcp.QuotePreviewLabel(it.VideoURL))
				}
			}
			return sdkmcp.Preview{
				Summary: fmt.Sprintf(
					"Publish public %d-slide carousel on %s (%s).\nWARNING: PUBLIC CONTENT: this carousel will be published immediately and visible to everyone on Instagram.\nAccount: %s\nProfile: %s\nFormat: CAROUSEL (%d slides)\nVisibility: Public Instagram Feed (immediate)\nSlides:%s\n%s",
					len(items), formatProfileLabel(p), formatAccountDisplay(acc),
					formatAccountDisplay(acc),
					formatProfileLabel(p),
					len(items),
					slides.String(),
					sdkmcp.FormatPreviewBody("Caption", caption),
				),
				Details: map[string]any{
					"account":     acc.Alias,
					"ig_user_id":  p.ID,
					"username":    p.Username,
					"slide_count": len(items),
					"visibility":  "public_feed",
					"caption":     caption,
				},
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveVerifiedAccount(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			items, err := parseCarouselItems(reg, call)
			if err != nil {
				return nil, err
			}
			caption := argString(call, "caption")
			if err = validateCaption(caption); err != nil {
				return nil, err
			}
			p, err := resolveProfileForPublish(ctx, acc.Client.instagram, argString(call, "ig_user_id"))
			if err != nil {
				return nil, err
			}
			res, err := acc.Client.instagram.PublishCarousel(ctx, instagram.PublishCarouselRequest{
				IGUserID: p.ID,
				Items:    items,
				Caption:  caption,
			})
			if err != nil {
				return nil, mapWriteError(err)
			}
			return map[string]any{
				"account":      acc.Alias,
				"ig_user_id":   p.ID,
				"container_id": res.CarouselContainerID,
				"media_id":     res.MediaID,
				"slide_count":  len(items),
				"status":       "published",
			}, nil
		},
	}
}

// toolReplyComment documents toolReplyComment in the Instagram MCP module.
func toolReplyComment(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "reply_comment",
		Group:               GroupCommentReply,
		Description:         "Post a public reply to an Instagram comment.",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": map[string]any{
					"type":        "string",
					"description": "Account alias from instagram_list_accounts.",
				},
				"comment_id": map[string]any{
					"type":        "string",
					"description": "Numeric Instagram comment ID to reply to.",
				},
				"message": map[string]any{
					"type":        "string",
					"description": "Public reply text (up to 2,200 characters).",
				},
			},
			"required":             []string{"comment_id", "message"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveVerifiedAccount(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			commentID, err := validateNumericID(argString(call, "comment_id"), "comment_id")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			msg := strings.TrimSpace(argString(call, "message"))
			if msg == "" {
				return sdkmcp.Preview{}, sdkmcp.NewToolError("invalid_argument", "message is required.", "Provide the public reply text.")
			}
			if err = validateReplyMessage(msg); err != nil {
				return sdkmcp.Preview{}, err
			}
			c, err := fetchCommentStrict(ctx, acc.Client.instagram, commentID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			p, err := fetchProfile(ctx, acc.Client.instagram, "")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			postCtx := formatCommentPostContext(ctx, acc.Client.instagram, c)
			return sdkmcp.Preview{
				Summary: fmt.Sprintf(
					"Reply publicly to comment %s as %s.\nWARNING: PUBLIC REPLY: this message will be posted publicly under the comment and visible to external viewers.\nAccount: %s\nReplying profile: %s\nVisibility: Public comment reply (immediate)\nPost: %s\nTarget comment ID: %s\nTarget author: %s\n%s\n%s",
					commentID, formatProfileLabel(p),
					formatAccountDisplay(acc),
					formatProfileLabel(p),
					postCtx,
					commentID,
					sdkmcp.QuotePreviewLabel(c.Username),
					formatCommentTextPreview("Target comment text", c.Text),
					sdkmcp.FormatPreviewBody("Reply message", msg),
				),
				Details: map[string]any{
					"account":       acc.Alias,
					"profile":       p.Username,
					"post":          postCtx,
					"comment_id":    commentID,
					"target_author": c.Username,
					"visibility":    "public_comment_reply",
					"message":       msg,
				},
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveVerifiedAccount(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			commentID, err := validateNumericID(argString(call, "comment_id"), "comment_id")
			if err != nil {
				return nil, err
			}
			msg := strings.TrimSpace(argString(call, "message"))
			if msg == "" {
				return nil, sdkmcp.NewToolError("invalid_argument", "message is required.", "Provide the public reply text.")
			}
			if err = validateReplyMessage(msg); err != nil {
				return nil, err
			}
			if _, err = fetchCommentStrict(ctx, acc.Client.instagram, commentID); err != nil {
				return nil, err
			}
			tr, _, err := acc.Client.instagram.CreateCommentReply(ctx, instagram.CreateCommentReplyParams{
				IGCommentID: commentID,
				Message:     msg,
			})
			if err != nil {
				return nil, mapWriteError(err)
			}
			var obj map[string]json.RawMessage
			_ = tr.Decode(&obj)
			replyID := jsonStringField(obj, "id")
			if replyID == "" {
				return nil, sdkmcp.NewToolError(
					"uncertain_outcome",
					"Instagram accepted the reply request without returning a reply ID.",
					"Check the comment replies before retrying to avoid duplicate public replies.",
				)
			}
			return map[string]any{
				"account":    acc.Alias,
				"comment_id": commentID,
				"reply_id":   replyID,
				"status":     "replied",
			}, nil
		},
	}
}

// toolDeleteComment documents toolDeleteComment in the Instagram MCP module.
func toolDeleteComment(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "delete_comment",
		Group:               GroupPermanentDelete,
		Description:         "Permanently delete an Instagram comment. This action cannot be undone.",
		Permission:          sdkmcp.PermissionDelete,
		RequireConfirmation: true,
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": map[string]any{
					"type":        "string",
					"description": "Account alias from instagram_list_accounts.",
				},
				"comment_id": map[string]any{
					"type":        "string",
					"description": "Numeric Instagram comment ID to permanently delete.",
				},
			},
			"required":             []string{"comment_id"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveVerifiedAccount(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			commentID, err := validateNumericID(argString(call, "comment_id"), "comment_id")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			c, err := fetchCommentStrict(ctx, acc.Client.instagram, commentID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			postCtx := formatCommentPostContext(ctx, acc.Client.instagram, c)
			repliesSummary := formatDeletedRepliesSummary(c)
			return sdkmcp.Preview{
				Summary: fmt.Sprintf(
					"PERMANENTLY delete comment %s on %s.\nAccount: %s\nPost: %s\nComment ID: %s\nAuthor: %s\n%s\nReplies also deleted: %s\nWARNING: Permanent deletion cannot be undone.",
					commentID, formatAccountDisplay(acc),
					formatAccountDisplay(acc),
					postCtx,
					commentID,
					sdkmcp.QuotePreviewLabel(c.Username),
					formatCommentTextPreview("Comment text", c.Text),
					repliesSummary,
				),
				Details: map[string]any{
					"account":         acc.Alias,
					"post":            postCtx,
					"comment_id":      commentID,
					"author":          c.Username,
					"replies_deleted": repliesSummary,
				},
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveVerifiedAccount(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			commentID, err := validateNumericID(argString(call, "comment_id"), "comment_id")
			if err != nil {
				return nil, err
			}
			if _, err = fetchCommentStrict(ctx, acc.Client.instagram, commentID); err != nil {
				return nil, err
			}
			tr, _, err := acc.Client.instagram.DeleteComment(ctx, instagram.DeleteCommentParams{
				IGCommentID: commentID,
			})
			if err != nil {
				return nil, mapWriteError(err)
			}
			if err = verifySuccessResponse(tr, commentID, "delete_comment"); err != nil {
				return nil, err
			}
			return map[string]any{
				"account":    acc.Alias,
				"comment_id": commentID,
				"deleted":    true,
			}, nil
		},
	}
}
