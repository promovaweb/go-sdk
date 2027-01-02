package youtubemcp

import (
	"context"
	"fmt"
	"strings"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	youtube "github.com/promovaweb/go-sdk/connectors/composio/youtube"
)

// commentTools builds the isolated "comments" tool group (disabled by default;
// enable with WithComments(), sdkmcp.AllowWrite(), and sdkmcp.WithGroups("comments")).
func commentTools(reg *AccountRegistry) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		toolPostComment(reg),
		toolReplyComment(reg),
		toolUpdateComment(reg),
	}
}

// postCommentInput holds validated parameters for youtube_post_comment.
type postCommentInput struct {
	// VideoID is the target YouTube video ID.
	VideoID string
	// Text is the comment text (1..10000 characters).
	Text string
}

// parsePostCommentInput parses and validates arguments for youtube_post_comment.
func parsePostCommentInput(call sdkmcp.ToolCall) (postCommentInput, error) {
	videoID, err := call.RequiredString("video_id")
	if err != nil {
		return postCommentInput{}, err
	}
	text, err := call.RequiredString("text")
	if err != nil {
		return postCommentInput{}, err
	}
	if err := validateMaxRunes("text", text, maxCommentTextRunes); err != nil {
		return postCommentInput{}, err
	}
	return postCommentInput{
		VideoID: strings.TrimSpace(videoID),
		Text:    text,
	}, nil
}

// toolPostComment posts a new public top-level comment on a YouTube video.
func toolPostComment(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "post_comment",
		Group:               GroupComments,
		Default:             false,
		Description:         "Post a new public top-level comment on a YouTube video. Resolves the target video title in the preview. Requires human confirmation.",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Post public YouTube comment", false),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":  map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"video_id": map[string]any{"type": "string", "description": "YouTube video ID to comment on."},
				"text":     map[string]any{"type": "string", "description": "Comment text (max 10000 characters)."},
			},
			"required":             []string{"video_id", "text"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			in, err := parsePostCommentInput(call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			vid, err := fetchVideoForPreview(ctx, acc.Client.youtube, in.VideoID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			var b strings.Builder
			fmt.Fprintf(&b, "Post PUBLIC YouTube comment on account %s\n", formatAccountDisplay(acc))
			fmt.Fprintf(&b, "Video: %s (%s)\n", sdkmcp.QuotePreviewLabel(vid.Title), vid.ID)
			if vid.ChannelTitle != "" {
				fmt.Fprintf(&b, "Channel: %s\n", sdkmcp.QuotePreviewLabel(vid.ChannelTitle))
			}
			b.WriteString("WARNING: This comment will be posted PUBLICLY on the internet.\n")
			b.WriteString(sdkmcp.FormatPreviewBody("Comment text", in.Text))
			return sdkmcp.Preview{
				Summary: strings.TrimSpace(b.String()),
				Details: map[string]any{
					"account":     acc.Alias,
					"video_id":    vid.ID,
					"video_title": vid.Title,
					"text":        in.Text,
				},
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			in, err := parsePostCommentInput(call)
			if err != nil {
				return nil, err
			}
			vid, err := fetchVideoForPreview(ctx, acc.Client.youtube, in.VideoID)
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.youtube.CreateComment(ctx, youtube.CreateCommentParams{
				VideoID:      vid.ID,
				ChannelID:    vid.ChannelID,
				TextOriginal: in.Text,
			})
			if err != nil {
				return nil, mapWriteError(err, "youtube_list_comments")
			}
			obj := unwrapResponseData(res.Data)
			commentID := firstJSONString(obj, "id", "commentId", "comment_id")
			if strings.TrimSpace(commentID) == "" {
				return nil, &sdkmcp.ToolError{
					Code:      "uncertain_outcome",
					Message:   "Comment creation completed without returning a confirmable comment ID.",
					Hint:      "Check youtube_list_comments before retrying; do not post twice.",
					Retryable: false,
				}
			}
			return map[string]any{
				"account":    acc.Alias,
				"video_id":   vid.ID,
				"comment_id": commentID,
				"posted":     true,
			}, nil
		},
	}
}

// replyCommentInput holds validated parameters for youtube_reply_comment.
type replyCommentInput struct {
	// ParentID is the parent comment ID.
	ParentID string
	// Text is the reply text (1..10000 characters).
	Text string
}

// parseReplyCommentInput parses and validates arguments for youtube_reply_comment.
func parseReplyCommentInput(call sdkmcp.ToolCall) (replyCommentInput, error) {
	parentID, err := call.RequiredString("parent_id")
	if err != nil {
		return replyCommentInput{}, err
	}
	text, err := call.RequiredString("text")
	if err != nil {
		return replyCommentInput{}, err
	}
	if err := validateMaxRunes("text", text, maxCommentTextRunes); err != nil {
		return replyCommentInput{}, err
	}
	return replyCommentInput{
		ParentID: strings.TrimSpace(parentID),
		Text:     text,
	}, nil
}

// toolReplyComment posts a public reply to an existing YouTube comment.
func toolReplyComment(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "reply_comment",
		Group:               GroupComments,
		Default:             false,
		Description:         "Post a public reply to an existing YouTube comment. Shows the parent comment author and text in the preview. Requires human confirmation.",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Reply to YouTube comment", false),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":   map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"parent_id": map[string]any{"type": "string", "description": "Parent YouTube comment ID."},
				"text":      map[string]any{"type": "string", "description": "Reply text (max 10000 characters)."},
			},
			"required":             []string{"parent_id", "text"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			in, err := parseReplyCommentInput(call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			parent, err := fetchCommentForPreview(ctx, acc.Client.youtube, in.ParentID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			var b strings.Builder
			fmt.Fprintf(&b, "Reply PUBLICLY to YouTube comment %s on account %s\n", parent.ID, formatAccountDisplay(acc))
			if parent.Author != "" {
				fmt.Fprintf(&b, "Parent author: %s\n", sdkmcp.QuotePreviewLabel(parent.Author))
			}
			fmt.Fprintf(&b, "%s\n", sdkmcp.FormatPreviewBody("Parent comment", parent.Text))
			b.WriteString("WARNING: This reply will be posted PUBLICLY on the internet.\n")
			b.WriteString(sdkmcp.FormatPreviewBody("Reply text", in.Text))
			return sdkmcp.Preview{
				Summary: strings.TrimSpace(b.String()),
				Details: map[string]any{
					"account":       acc.Alias,
					"parent_id":     parent.ID,
					"parent_author": parent.Author,
					"text":          in.Text,
				},
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			in, err := parseReplyCommentInput(call)
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.youtube.CreateCommentReply(ctx, youtube.CreateCommentReplyParams{
				ParentID:     in.ParentID,
				TextOriginal: in.Text,
			})
			if err != nil {
				return nil, mapWriteError(err, "youtube_list_comment_replies")
			}
			obj := unwrapResponseData(res.Data)
			replyID := firstJSONString(obj, "id", "commentId", "comment_id")
			if strings.TrimSpace(replyID) == "" {
				return nil, &sdkmcp.ToolError{
					Code:      "uncertain_outcome",
					Message:   "Reply creation completed without returning a confirmable comment ID.",
					Hint:      "Check youtube_list_comment_replies before retrying; do not post twice.",
					Retryable: false,
				}
			}
			return map[string]any{
				"account":    acc.Alias,
				"parent_id":  in.ParentID,
				"comment_id": replyID,
				"replied":    true,
			}, nil
		},
	}
}

// updateCommentInput holds validated parameters for youtube_update_comment.
type updateCommentInput struct {
	// CommentID is the target YouTube comment ID.
	CommentID string
	// Text is the new comment text (1..10000 characters).
	Text string
}

// parseUpdateCommentInput parses and validates arguments for youtube_update_comment.
func parseUpdateCommentInput(call sdkmcp.ToolCall) (updateCommentInput, error) {
	commentID, err := call.RequiredString("comment_id")
	if err != nil {
		return updateCommentInput{}, err
	}
	text, err := call.RequiredString("text")
	if err != nil {
		return updateCommentInput{}, err
	}
	if err := validateMaxRunes("text", text, maxCommentTextRunes); err != nil {
		return updateCommentInput{}, err
	}
	return updateCommentInput{
		CommentID: strings.TrimSpace(commentID),
		Text:      text,
	}, nil
}

// toolUpdateComment edits the text of an existing public YouTube comment.
func toolUpdateComment(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "update_comment",
		Group:               GroupComments,
		Default:             false,
		Description:         "Edit the text of an existing public YouTube comment. Shows before and after text in the preview. Requires human confirmation.",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Update YouTube comment", true),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":    map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"comment_id": map[string]any{"type": "string", "description": "YouTube comment ID to edit."},
				"text":       map[string]any{"type": "string", "description": "New comment text (max 10000 characters)."},
			},
			"required":             []string{"comment_id", "text"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			in, err := parseUpdateCommentInput(call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			current, err := fetchCommentForPreview(ctx, acc.Client.youtube, in.CommentID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			if current.Text == in.Text {
				return sdkmcp.Preview{}, sdkmcp.NewToolError(
					"invalid_argument",
					"Comment already has the requested text; nothing to change.",
					"Provide different text to update the comment.",
				)
			}
			var b strings.Builder
			fmt.Fprintf(&b, "Edit PUBLIC YouTube comment %s on account %s\n", current.ID, formatAccountDisplay(acc))
			if current.Author != "" {
				fmt.Fprintf(&b, "Author: %s\n", sdkmcp.QuotePreviewLabel(current.Author))
			}
			b.WriteString("WARNING: Edited comment remains PUBLIC on the internet.\n")
			fmt.Fprintf(&b, "%s\n%s", sdkmcp.FormatPreviewBody("Before", current.Text), sdkmcp.FormatPreviewBody("After", in.Text))
			return sdkmcp.Preview{
				Summary: strings.TrimSpace(b.String()),
				Details: map[string]any{
					"account":     acc.Alias,
					"comment_id":  current.ID,
					"author":      current.Author,
					"text_before": current.Text,
					"text_after":  in.Text,
				},
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			in, err := parseUpdateCommentInput(call)
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.youtube.UpdateComment(ctx, youtube.UpdateCommentParams{
				ID:           in.CommentID,
				TextOriginal: in.Text,
			})
			if err != nil {
				return nil, mapWriteError(err, "youtube_list_comments")
			}
			obj := unwrapResponseData(res.Data)
			if retID := firstJSONString(obj, "id"); retID != "" && retID != in.CommentID {
				return nil, &sdkmcp.ToolError{
					Code:      "uncertain_outcome",
					Message:   fmt.Sprintf("YouTube returned comment ID %q instead of updated %q.", retID, in.CommentID),
					Hint:      "Inspect youtube_list_comments before retrying.",
					Retryable: false,
				}
			}
			return map[string]any{
				"account":    acc.Alias,
				"comment_id": in.CommentID,
				"updated":    true,
			}, nil
		},
	}
}
