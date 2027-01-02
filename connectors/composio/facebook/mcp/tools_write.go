package facebookmcp

import (
	"context"
	"fmt"
	"strings"
	"time"

	facebook "github.com/promovaweb/go-sdk/connectors/composio/facebook"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
)

// writeTools builds the optional "write" group (disabled in the read-only
// default profile; requires write permission and human confirmation).
func writeTools(reg *AccountRegistry, cfg *moduleConfig) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		toolUpdatePost(reg),
		toolReschedulePost(reg, cfg),
		toolCreateComment(reg),
		toolUpdateComment(reg),
	}
}

// formatPostVisibilityNote returns a human-readable visibility line reflecting
// the post's actual Graph API state (published, scheduled, hidden, or unknown).
func formatPostVisibilityNote(postInfo previewPostInfo) string {
	if postInfo.IsPublished != nil {
		if *postInfo.IsPublished {
			return "Visibility: published (WARNING: publicly visible on the internet)."
		}
		if postInfo.ScheduledTime != nil {
			return fmt.Sprintf("Visibility: scheduled for %s (will be publicly visible on the internet when published).", formatScheduleDisplay(*postInfo.ScheduledTime))
		}
		return "Visibility: hidden/unpublished (not publicly visible on the internet)."
	}
	if postInfo.IsHidden != nil && *postInfo.IsHidden {
		return "Visibility: hidden (not publicly visible on the internet)."
	}
	return "Visibility: unknown (WARNING: treat as potentially publicly visible on the internet)."
}

// toolUpdatePost edits an existing Facebook Page post with before/after preview
// and visibility state reflecting whether the post is public, scheduled, or hidden.
func toolUpdatePost(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "update_post",
		Description:         "Edit the message of an existing Facebook Page post (requires confirmation showing Page name, real visibility state, and before/after text).",
		Group:               GroupWrite,
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Update Facebook Page post", false),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"page_id": map[string]any{"type": "string", "description": "Numeric Facebook Page ID that owns the post."},
				"post_id": map[string]any{"type": "string", "description": "Facebook post ID to update."},
				"message": map[string]any{"type": "string", "description": "New full message text for the post."},
			},
			"required":             []string{"page_id", "post_id", "message"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			pageID, postID, message, err := parseUpdatePostArgs(call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			pageName, err := fetchPageNameForPreview(ctx, acc.Client.fb, pageID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			postInfo, err := fetchPostForPreview(ctx, acc.Client.fb, postID, pageID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			if postInfo.HasMessageField && message == postInfo.Message {
				return sdkmcp.Preview{}, sdkmcp.NewToolError(
					"invalid_argument",
					"New post message is identical to the current message.",
					"Provide a different message text before updating the post.",
				)
			}
			beforeText := formatContentForPreview(postInfo.Message, postInfo.HasMessageField, postInfo.AttachmentSummary)
			visibilityNote := formatPostVisibilityNote(postInfo)
			mentionWarn := formatMentionWarning(message)
			return sdkmcp.Preview{
				Summary: fmt.Sprintf("Update Facebook post %s on Page %s (%s) on account %s\n%s%s\n%s\n%s",
					sdkmcp.QuotePreviewLabel(postID), sdkmcp.QuotePreviewLabel(pageName), sdkmcp.QuotePreviewLabel(pageID), formatAccountDisplay(acc),
					visibilityNote, mentionWarn,
					sdkmcp.FormatPreviewBody("Before", beforeText),
					sdkmcp.FormatPreviewBody("After", message)),
				Details: map[string]any{
					"account":    acc.Alias,
					"page_id":    pageID,
					"page_name":  pageName,
					"post_id":    postID,
					"visibility": visibilityNote,
					"before":     beforeText,
					"message":    message,
				},
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			pageID, postID, message, err := parseUpdatePostArgs(call)
			if err != nil {
				return nil, err
			}
			postInfo, err := fetchPostForPreview(ctx, acc.Client.fb, postID, pageID)
			if err != nil {
				return nil, err
			}
			if postInfo.HasMessageField && message == postInfo.Message {
				return nil, sdkmcp.NewToolError(
					"invalid_argument",
					"New post message is identical to the current message.",
					"Provide a different message text before updating the post.",
				)
			}
			res, _, err := acc.Client.fb.UpdatePost(ctx, facebook.UpdatePostParams{
				PageID:  pageID,
				PostID:  postID,
				Message: message,
			})
			if err != nil {
				return nil, mapWriteError(err, "facebook_get_post")
			}
			if err := verifyWriteSuccessOrID(res.Data, postID, "facebook_get_post", "id", "post_id"); err != nil {
				return nil, err
			}
			return map[string]any{
				"account": acc.Alias,
				"page_id": pageID,
				"post_id": postID,
				"status":  "updated",
			}, nil
		},
	}
}

// parseUpdatePostArgs validates arguments for update_post.
func parseUpdatePostArgs(call sdkmcp.ToolCall) (string, string, string, error) {
	rawPageID, err := call.String("page_id")
	if err != nil {
		return "", "", "", err
	}
	pageID, err := validateIdentifier("page_id", rawPageID)
	if err != nil {
		return "", "", "", err
	}
	rawPostID, err := call.String("post_id")
	if err != nil {
		return "", "", "", err
	}
	postID, err := validateIdentifier("post_id", rawPostID)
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
			"Provide non-empty updated post text.",
		)
	}
	return pageID, postID, message, nil
}

// validateReschedulePostState confirms postInfo is a scheduled, unpublished
// post and that unixSec differs from the current scheduled publish time.
func validateReschedulePostState(postInfo previewPostInfo, unixSec int64) error {
	if postInfo.IsPublished == nil || *postInfo.IsPublished || postInfo.ScheduledTime == nil {
		return sdkmcp.NewToolError(
			"invalid_argument",
			fmt.Sprintf("Post %q is not an unpublished scheduled post and cannot be rescheduled.", postInfo.PostID),
			"Only unpublished scheduled posts (from facebook_list_scheduled_posts) can be rescheduled.",
		)
	}
	if *postInfo.ScheduledTime == unixSec {
		return sdkmcp.NewToolError(
			"invalid_argument",
			"New scheduled_publish_time is identical to the current scheduled time.",
			"Choose a different publish time between 10 minutes and 6 months ahead.",
		)
	}
	return nil
}

// toolReschedulePost reschedules a scheduled Facebook Page post, validating
// Meta's scheduling window and scheduled-unpublished state in Preview and Handler.
func toolReschedulePost(reg *AccountRegistry, cfg *moduleConfig) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "reschedule_post",
		Description:         "Reschedule an unpublished scheduled Facebook Page post to a new UTC publish time (10 minutes to 6 months ahead; requires confirmation).",
		Group:               GroupWrite,
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Reschedule Facebook Page post", false),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":                map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"page_id":                map[string]any{"type": "string", "description": "Numeric Facebook Page ID that owns the scheduled post."},
				"post_id":                map[string]any{"type": "string", "description": "Scheduled Facebook post ID."},
				"scheduled_publish_time": map[string]any{"type": "string", "description": "New publish time in RFC3339 UTC or Unix seconds (10 minutes to 6 months ahead)."},
			},
			"required":             []string{"page_id", "post_id", "scheduled_publish_time"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			pageID, postID, unixSec, isoTime, err := parseReschedulePostArgs(call, cfg.now())
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			pageName, err := fetchPageNameForPreview(ctx, acc.Client.fb, pageID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			postInfo, err := fetchPostForPreview(ctx, acc.Client.fb, postID, pageID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			if err := validateReschedulePostState(postInfo, unixSec); err != nil {
				return sdkmcp.Preview{}, err
			}
			oldTime := formatScheduleDisplay(*postInfo.ScheduledTime)
			newTime := formatScheduleDisplay(unixSec)
			postText := formatContentForPreview(postInfo.Message, postInfo.HasMessageField, postInfo.AttachmentSummary)
			return sdkmcp.Preview{
				Summary: fmt.Sprintf("Reschedule Facebook post %s on Page %s (%s) on account %s\nWARNING: This post will be publicly visible on the internet when published.\nBefore scheduled time: %s\nAfter scheduled time: %s (unix=%d)\n%s",
					sdkmcp.QuotePreviewLabel(postID), sdkmcp.QuotePreviewLabel(pageName), sdkmcp.QuotePreviewLabel(pageID), formatAccountDisplay(acc), oldTime, newTime, unixSec,
					sdkmcp.FormatPreviewBody("Post content", postText)),
				Details: map[string]any{
					"account":                acc.Alias,
					"page_id":                pageID,
					"page_name":              pageName,
					"post_id":                postID,
					"before_scheduled_time":  oldTime,
					"scheduled_publish_time": isoTime,
					"scheduled_display":      newTime,
					"scheduled_unix":         unixSec,
					"post_message":           postText,
				},
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			pageID, postID, unixSec, isoTime, err := parseReschedulePostArgs(call, cfg.now())
			if err != nil {
				return nil, err
			}
			postInfo, err := fetchPostForPreview(ctx, acc.Client.fb, postID, pageID)
			if err != nil {
				return nil, err
			}
			if stateErr := validateReschedulePostState(postInfo, unixSec); stateErr != nil {
				return nil, stateErr
			}
			res, _, err := acc.Client.fb.ReschedulePost(ctx, facebook.ReschedulePostParams{
				PageID:               pageID,
				PostID:               postID,
				ScheduledPublishTime: unixSec,
			})
			if err != nil {
				return nil, mapWriteError(err, "facebook_list_scheduled_posts")
			}
			if err := verifyWriteSuccessOrID(res.Data, postID, "facebook_list_scheduled_posts", "id", "post_id"); err != nil {
				return nil, err
			}
			return map[string]any{
				"account":                acc.Alias,
				"page_id":                pageID,
				"post_id":                postID,
				"scheduled_publish_time": isoTime,
				"status":                 "rescheduled",
			}, nil
		},
	}
}

// parseReschedulePostArgs validates arguments for reschedule_post.
func parseReschedulePostArgs(call sdkmcp.ToolCall, now time.Time) (string, string, int64, string, error) {
	rawPageID, err := call.String("page_id")
	if err != nil {
		return "", "", 0, "", err
	}
	pageID, err := validateIdentifier("page_id", rawPageID)
	if err != nil {
		return "", "", 0, "", err
	}
	rawPostID, err := call.String("post_id")
	if err != nil {
		return "", "", 0, "", err
	}
	postID, err := validateIdentifier("post_id", rawPostID)
	if err != nil {
		return "", "", 0, "", err
	}
	rawTime, err := call.String("scheduled_publish_time")
	if err != nil {
		return "", "", 0, "", err
	}
	unixSec, isoTime, err := validateScheduleTime(rawTime, now)
	if err != nil {
		return "", "", 0, "", err
	}
	return pageID, postID, unixSec, isoTime, nil
}

// toolCreateComment creates a public comment on a Facebook post or comment,
// reading the target first so the preview displays its author and content.
func toolCreateComment(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "create_comment",
		Description:         "Post a public comment on a Facebook post or reply to an existing comment (requires confirmation showing Page name, target author and text, and public visibility warning).",
		Group:               GroupWrite,
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Create Facebook comment", false),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":   map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"page_id":   map[string]any{"type": "string", "description": "Numeric Facebook Page ID posting the comment."},
				"object_id": map[string]any{"type": "string", "description": "Target post ID or parent comment ID."},
				"message":   map[string]any{"type": "string", "description": "Full comment text to publish."},
			},
			"required":             []string{"page_id", "object_id", "message"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			pageID, objectID, message, err := parseCreateCommentArgs(call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			pageName, err := fetchPageNameForPreview(ctx, acc.Client.fb, pageID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			targetKind, targetAuthor, targetContent, err := fetchCommentTargetForPreview(ctx, acc.Client.fb, objectID, pageID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			mentionWarn := formatMentionWarning(message)
			return sdkmcp.Preview{
				Summary: fmt.Sprintf("Post public comment on %s %s as Page %s (%s) on account %s\nTarget author: %s\nWARNING: This comment will be publicly visible on the internet.%s\n%s\n%s",
					targetKind, sdkmcp.QuotePreviewLabel(objectID), sdkmcp.QuotePreviewLabel(pageName), sdkmcp.QuotePreviewLabel(pageID), formatAccountDisplay(acc),
					sdkmcp.QuotePreviewLabel(targetAuthor), mentionWarn,
					sdkmcp.FormatPreviewBody("Target content", targetContent),
					sdkmcp.FormatPreviewBody("Comment text", message)),
				Details: map[string]any{
					"account":        acc.Alias,
					"page_id":        pageID,
					"page_name":      pageName,
					"object_id":      objectID,
					"target_kind":    targetKind,
					"target_author":  targetAuthor,
					"target_content": targetContent,
					"message":        message,
					"warning":        "Comments on Facebook Pages are publicly visible on the internet.",
				},
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			pageID, objectID, message, err := parseCreateCommentArgs(call)
			if err != nil {
				return nil, err
			}
			if _, _, _, targetErr := fetchCommentTargetForPreview(ctx, acc.Client.fb, objectID, pageID); targetErr != nil {
				return nil, targetErr
			}
			res, _, err := acc.Client.fb.CreateComment(ctx, facebook.CreateCommentParams{
				PageID:   pageID,
				ObjectID: objectID,
				Message:  message,
			})
			if err != nil {
				return nil, mapWriteError(err, "facebook_list_comments")
			}
			commentID, err := verifyWriteReturnedID(res.Data, "facebook_list_comments", "id", "comment_id")
			if err != nil {
				return nil, err
			}
			return map[string]any{
				"account":    acc.Alias,
				"page_id":    pageID,
				"object_id":  objectID,
				"comment_id": commentID,
				"status":     "created",
			}, nil
		},
	}
}

// parseCreateCommentArgs validates arguments for create_comment.
func parseCreateCommentArgs(call sdkmcp.ToolCall) (string, string, string, error) {
	rawPageID, err := call.String("page_id")
	if err != nil {
		return "", "", "", err
	}
	pageID, err := validateIdentifier("page_id", rawPageID)
	if err != nil {
		return "", "", "", err
	}
	rawObjID, err := call.String("object_id")
	if err != nil {
		return "", "", "", err
	}
	objectID, err := validateIdentifier("object_id", rawObjID)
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
			"Provide non-empty comment text.",
		)
	}
	return pageID, objectID, message, nil
}

// validateUpdateCommentState checks Graph API comment editability rules:
// a Page cannot edit the text of another user's comment (only hide/unhide),
// and no-op updates (identical text and identical hidden state) are refused.
func validateUpdateCommentState(pageID string, cInfo previewCommentInfo, message string, isHidden *bool) error {
	if message != "" && cInfo.AuthorID != "" && cInfo.AuthorID != pageID {
		return sdkmcp.NewToolError(
			"forbidden",
			fmt.Sprintf("Facebook Graph API only allows Page %q to edit the text of its own comments (comment %q was written by %q).", pageID, cInfo.CommentID, cInfo.AuthorID),
			"To moderate another user's comment, pass is_hidden without changing message.",
		)
	}
	msgUnchanged := message == "" || (cInfo.HasMessageField && message == cInfo.Message)
	hiddenUnchanged := isHidden == nil || (cInfo.IsHidden != nil && *cInfo.IsHidden == *isHidden)
	if msgUnchanged && hiddenUnchanged {
		return sdkmcp.NewToolError(
			"invalid_argument",
			"Requested comment update makes no change to text or hidden state.",
			"Provide a different message or a different is_hidden value.",
		)
	}
	return nil
}

// toolUpdateComment edits a Page's own Facebook comment or toggles is_hidden on
// a comment, showing author, before/after text, and before/after hidden state.
func toolUpdateComment(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "update_comment",
		Description:         "Edit a Page's own Facebook comment text and/or hide/unhide a comment (requires confirmation showing Page name, author, before/after text, and before/after hidden state).",
		Group:               GroupWrite,
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Update Facebook comment", false),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":    map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"page_id":    map[string]any{"type": "string", "description": "Numeric Facebook Page ID that owns the comment."},
				"comment_id": map[string]any{"type": "string", "description": "Facebook comment ID to edit or moderate."},
				"message":    map[string]any{"type": "string", "description": "Optional new full comment text (allowed only for comments authored by the Page itself)."},
				"is_hidden":  map[string]any{"type": "boolean", "description": "Optional flag to hide (true) or unhide (false) the comment."},
			},
			"required":             []string{"page_id", "comment_id"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			pageID, commentID, message, isHidden, err := parseUpdateCommentArgs(call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			pageName, err := fetchPageNameForPreview(ctx, acc.Client.fb, pageID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			cInfo, err := fetchCommentForPreview(ctx, acc.Client.fb, commentID, pageID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			if err := validateUpdateCommentState(pageID, cInfo, message, isHidden); err != nil {
				return sdkmcp.Preview{}, err
			}
			beforeText := formatContentForPreview(cInfo.Message, cInfo.HasMessageField, cInfo.AttachmentSummary)
			afterText := beforeText
			if message != "" {
				afterText = message
			}
			author := cInfo.Author
			if author == "" {
				author = "(unknown)"
			}
			beforeHidden := "unknown"
			if cInfo.IsHidden != nil {
				beforeHidden = fmt.Sprintf("%t", *cInfo.IsHidden)
			}
			afterHidden := beforeHidden + " (unchanged)"
			if isHidden != nil {
				afterHidden = fmt.Sprintf("%t", *isHidden)
			}
			visibilityLine := "Visibility: publicly visible on the internet."
			if isHidden != nil && *isHidden {
				visibilityLine = "Visibility: will be HIDDEN from public visitors (visible only to the author and Page admins)."
			}
			mentionWarn := formatMentionWarning(message)
			return sdkmcp.Preview{
				Summary: fmt.Sprintf("Update Facebook comment %s on Page %s (%s) on account %s\nAuthor: %s\nHidden: %s -> %s\n%s%s\n%s\n%s",
					sdkmcp.QuotePreviewLabel(commentID), sdkmcp.QuotePreviewLabel(pageName), sdkmcp.QuotePreviewLabel(pageID), formatAccountDisplay(acc), sdkmcp.QuotePreviewLabel(author),
					beforeHidden, afterHidden, visibilityLine, mentionWarn,
					sdkmcp.FormatPreviewBody("Before", beforeText),
					sdkmcp.FormatPreviewBody("After", afterText)),
				Details: map[string]any{
					"account":       acc.Alias,
					"page_id":       pageID,
					"page_name":     pageName,
					"comment_id":    commentID,
					"author":        author,
					"before_hidden": beforeHidden,
					"is_hidden":     afterHidden,
					"before":        beforeText,
					"message":       afterText,
				},
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			pageID, commentID, message, isHidden, err := parseUpdateCommentArgs(call)
			if err != nil {
				return nil, err
			}
			cInfo, err := fetchCommentForPreview(ctx, acc.Client.fb, commentID, pageID)
			if err != nil {
				return nil, err
			}
			if stateErr := validateUpdateCommentState(pageID, cInfo, message, isHidden); stateErr != nil {
				return nil, stateErr
			}
			effectiveMsg := message
			if effectiveMsg == "" {
				effectiveMsg = cInfo.Message
			}
			res, _, err := acc.Client.fb.UpdateComment(ctx, facebook.UpdateCommentParams{
				PageID:    pageID,
				CommentID: commentID,
				Message:   effectiveMsg,
				IsHidden:  isHidden,
			})
			if err != nil {
				return nil, mapWriteError(err, "facebook_list_comments")
			}
			if err := verifyWriteSuccessOrID(res.Data, commentID, "facebook_list_comments", "id", "comment_id"); err != nil {
				return nil, err
			}
			return map[string]any{
				"account":    acc.Alias,
				"page_id":    pageID,
				"comment_id": commentID,
				"status":     "updated",
			}, nil
		},
	}
}

// parseUpdateCommentArgs validates arguments for update_comment.
func parseUpdateCommentArgs(call sdkmcp.ToolCall) (string, string, string, *bool, error) {
	rawPageID, err := call.String("page_id")
	if err != nil {
		return "", "", "", nil, err
	}
	pageID, err := validateIdentifier("page_id", rawPageID)
	if err != nil {
		return "", "", "", nil, err
	}
	rawCommentID, err := call.String("comment_id")
	if err != nil {
		return "", "", "", nil, err
	}
	commentID, err := validateIdentifier("comment_id", rawCommentID)
	if err != nil {
		return "", "", "", nil, err
	}
	message, err := call.String("message")
	if err != nil {
		return "", "", "", nil, err
	}
	isHidden, err := call.BoolPtr("is_hidden")
	if err != nil {
		return "", "", "", nil, err
	}
	if strings.TrimSpace(message) == "" && isHidden == nil {
		return "", "", "", nil, sdkmcp.NewToolError(
			"invalid_argument",
			"At least one of \"message\" or \"is_hidden\" is required.",
			"Provide updated comment text (for Page-authored comments) and/or is_hidden.",
		)
	}
	return pageID, commentID, message, isHidden, nil
}
