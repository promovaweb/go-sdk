package facebookmcp

import (
	"context"
	"fmt"
	"strings"
	"time"

	facebook "github.com/promovaweb/go-sdk/connectors/composio/facebook"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
)

// publishTools builds the isolated "publish" group (disabled by default;
// enabled only via WithPublish). Every tool publishes content publicly to a
// Facebook Page and requires write permission plus explicit human confirmation.
func publishTools(reg *AccountRegistry, cfg *moduleConfig) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		toolPublishPost(reg),
		toolPublishPhotoPost(reg),
		toolPublishScheduledPost(reg, cfg),
	}
}

// toolPublishPost publishes a public text/link post on a Facebook Page.
func toolPublishPost(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "publish_post",
		Description:         "Publish a public post on a Facebook Page immediately (isolated 'publish' group; requires confirmation with Page name, full body, and public visibility warning).",
		Group:               GroupPublish,
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Publish Facebook Page post", false),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"page_id": map[string]any{"type": "string", "description": "Numeric Facebook Page ID to publish on."},
				"message": map[string]any{"type": "string", "description": "Full text content of the post."},
				"link":    map[string]any{"type": "string", "description": "Optional public https:// link to attach to the post."},
			},
			"required":             []string{"page_id", "message"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			pageID, message, link, err := parsePublishPostArgs(call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			pageName, err := fetchPageNameForPreview(ctx, acc.Client.fb, pageID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			linkLabel := "(none)"
			if link != "" {
				linkLabel = sdkmcp.QuotePreviewLabel(link)
			}
			return sdkmcp.Preview{
				Summary: fmt.Sprintf("PUBLISH post on Facebook Page %s (%s) on account %s\nWARNING: This post will be PUBLICLY visible on the internet immediately.%s\nLink: %s\n%s",
					sdkmcp.QuotePreviewLabel(pageName), sdkmcp.QuotePreviewLabel(pageID), formatAccountDisplay(acc), formatMentionWarning(message), linkLabel,
					sdkmcp.FormatPreviewBody("Post body", message)),
				Details: map[string]any{
					"account":   acc.Alias,
					"page_id":   pageID,
					"page_name": pageName,
					"link":      link,
					"message":   message,
					"warning":   "This post will be publicly visible on the internet immediately.",
				},
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			pageID, message, link, err := parsePublishPostArgs(call)
			if err != nil {
				return nil, err
			}
			published := true
			res, _, err := acc.Client.fb.CreatePost(ctx, facebook.CreatePostParams{
				PageID:    pageID,
				Message:   message,
				Link:      link,
				Published: &published,
			})
			if err != nil {
				return nil, mapWriteError(err, "facebook_list_page_posts")
			}
			postID, err := verifyWriteReturnedID(res.Data, "facebook_list_page_posts", "id", "post_id")
			if err != nil {
				return nil, err
			}
			return map[string]any{
				"account": acc.Alias,
				"page_id": pageID,
				"post_id": postID,
				"status":  "published",
			}, nil
		},
	}
}

// parsePublishPostArgs validates arguments for publish_post.
func parsePublishPostArgs(call sdkmcp.ToolCall) (string, string, string, error) {
	rawPageID, err := call.String("page_id")
	if err != nil {
		return "", "", "", err
	}
	pageID, err := validateIdentifier("page_id", rawPageID)
	if err != nil {
		return "", "", "", err
	}
	message, err := call.String("message")
	if err != nil {
		return "", "", "", err
	}
	if strings.TrimSpace(message) == "" {
		return "", "", "", sdkmcp.NewToolError(
			"invalid_argument",
			"Parameter \"message\" is required.",
			"Provide non-empty post content.",
		)
	}
	rawLink, err := call.String("link")
	if err != nil {
		return "", "", "", err
	}
	var link string
	if strings.TrimSpace(rawLink) != "" {
		link, err = validatePublicHTTPSURL("link", rawLink)
		if err != nil {
			return "", "", "", err
		}
	}
	return pageID, message, link, nil
}

// toolPublishPhotoPost publishes a public photo post on a Facebook Page from a
// public https:// image URL.
func toolPublishPhotoPost(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "publish_photo_post",
		Description:         "Publish a public photo post on a Facebook Page from an https:// image URL (isolated 'publish' group; requires confirmation).",
		Group:               GroupPublish,
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Publish Facebook Page photo post", false),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"page_id": map[string]any{"type": "string", "description": "Numeric Facebook Page ID to publish on."},
				"url":     map[string]any{"type": "string", "description": "Public https:// URL of the image to publish."},
				"caption": map[string]any{"type": "string", "description": "Optional caption text for the photo."},
			},
			"required":             []string{"page_id", "url"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			pageID, photoURL, caption, err := parsePublishPhotoPostArgs(call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			pageName, err := fetchPageNameForPreview(ctx, acc.Client.fb, pageID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			captionDisplay := caption
			if captionDisplay == "" {
				captionDisplay = "(no caption)"
			}
			return sdkmcp.Preview{
				Summary: fmt.Sprintf("PUBLISH photo post on Facebook Page %s (%s) on account %s\nWARNING: This photo post will be PUBLICLY visible on the internet immediately.%s\nImage URL: %s\n%s",
					sdkmcp.QuotePreviewLabel(pageName), sdkmcp.QuotePreviewLabel(pageID), formatAccountDisplay(acc), formatMentionWarning(caption), sdkmcp.QuotePreviewLabel(photoURL),
					sdkmcp.FormatPreviewBody("Caption", captionDisplay)),
				Details: map[string]any{
					"account":   acc.Alias,
					"page_id":   pageID,
					"page_name": pageName,
					"url":       photoURL,
					"caption":   caption,
					"warning":   "This photo post will be publicly visible on the internet immediately.",
				},
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			pageID, photoURL, caption, err := parsePublishPhotoPostArgs(call)
			if err != nil {
				return nil, err
			}
			published := true
			res, _, err := acc.Client.fb.CreatePhotoPost(ctx, facebook.CreatePhotoPostParams{
				PageID:    pageID,
				URL:       photoURL,
				Message:   caption,
				Published: &published,
			})
			if err != nil {
				return nil, mapWriteError(err, "facebook_list_page_posts")
			}
			postID, err := verifyWriteReturnedID(res.Data, "facebook_list_page_posts", "post_id", "id", "photo_id")
			if err != nil {
				return nil, err
			}
			return map[string]any{
				"account": acc.Alias,
				"page_id": pageID,
				"post_id": postID,
				"status":  "published",
			}, nil
		},
	}
}

// parsePublishPhotoPostArgs validates arguments for publish_photo_post.
func parsePublishPhotoPostArgs(call sdkmcp.ToolCall) (string, string, string, error) {
	rawPageID, err := call.String("page_id")
	if err != nil {
		return "", "", "", err
	}
	pageID, err := validateIdentifier("page_id", rawPageID)
	if err != nil {
		return "", "", "", err
	}
	rawURL, err := call.String("url")
	if err != nil {
		return "", "", "", err
	}
	photoURL, err := validatePublicHTTPSURL("url", rawURL)
	if err != nil {
		return "", "", "", err
	}
	caption, err := call.String("caption")
	if err != nil {
		return "", "", "", err
	}
	return pageID, photoURL, caption, nil
}

// toolPublishScheduledPost schedules a Facebook Page post for future public
// publication (10 minutes to 6 months ahead).
func toolPublishScheduledPost(reg *AccountRegistry, cfg *moduleConfig) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "publish_scheduled_post",
		Description:         "Schedule a public post on a Facebook Page for a future UTC time between 10 minutes and 6 months ahead (isolated 'publish' group; requires confirmation).",
		Group:               GroupPublish,
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Schedule Facebook Page post", false),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":                map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"page_id":                map[string]any{"type": "string", "description": "Numeric Facebook Page ID to schedule the post on."},
				"message":                map[string]any{"type": "string", "description": "Full text content of the scheduled post."},
				"link":                   map[string]any{"type": "string", "description": "Optional public https:// link to attach."},
				"scheduled_publish_time": map[string]any{"type": "string", "description": "Future publish time in RFC3339 UTC or Unix seconds (10 minutes to 6 months ahead)."},
			},
			"required":             []string{"page_id", "message", "scheduled_publish_time"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			pageID, message, link, unixSec, isoTime, err := parsePublishScheduledPostArgs(call, cfg.now())
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			pageName, err := fetchPageNameForPreview(ctx, acc.Client.fb, pageID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			linkLabel := "(none)"
			if link != "" {
				linkLabel = sdkmcp.QuotePreviewLabel(link)
			}
			schedDisplay := formatScheduleDisplay(unixSec)
			return sdkmcp.Preview{
				Summary: fmt.Sprintf("SCHEDULE post on Facebook Page %s (%s) on account %s\nWARNING: This post will be PUBLICLY visible on the internet at %s (unix=%d).%s\nLink: %s\n%s",
					sdkmcp.QuotePreviewLabel(pageName), sdkmcp.QuotePreviewLabel(pageID), formatAccountDisplay(acc), schedDisplay, unixSec, formatMentionWarning(message), linkLabel,
					sdkmcp.FormatPreviewBody("Post body", message)),
				Details: map[string]any{
					"account":                acc.Alias,
					"page_id":                pageID,
					"page_name":              pageName,
					"link":                   link,
					"scheduled_publish_time": isoTime,
					"scheduled_display":      schedDisplay,
					"scheduled_unix":         unixSec,
					"message":                message,
					"warning":                "This scheduled post will be publicly visible on the internet when published.",
				},
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			pageID, message, link, unixSec, isoTime, err := parsePublishScheduledPostArgs(call, cfg.now())
			if err != nil {
				return nil, err
			}
			published := false
			res, _, err := acc.Client.fb.CreatePost(ctx, facebook.CreatePostParams{
				PageID:               pageID,
				Message:              message,
				Link:                 link,
				Published:            &published,
				ScheduledPublishTime: &unixSec,
			})
			if err != nil {
				return nil, mapWriteError(err, "facebook_list_scheduled_posts")
			}
			postID, err := verifyWriteReturnedID(res.Data, "facebook_list_scheduled_posts", "id", "post_id")
			if err != nil {
				return nil, err
			}
			return map[string]any{
				"account":                acc.Alias,
				"page_id":                pageID,
				"post_id":                postID,
				"scheduled_publish_time": isoTime,
				"status":                 "scheduled",
			}, nil
		},
	}
}

// parsePublishScheduledPostArgs validates arguments for publish_scheduled_post.
func parsePublishScheduledPostArgs(call sdkmcp.ToolCall, now time.Time) (string, string, string, int64, string, error) {
	pageID, message, link, err := parsePublishPostArgs(call)
	if err != nil {
		return "", "", "", 0, "", err
	}
	rawTime, err := call.String("scheduled_publish_time")
	if err != nil {
		return "", "", "", 0, "", err
	}
	unixSec, isoTime, err := validateScheduleTime(rawTime, now)
	if err != nil {
		return "", "", "", 0, "", err
	}
	return pageID, message, link, unixSec, isoTime, nil
}
