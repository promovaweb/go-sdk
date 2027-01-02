package facebookmcp

import (
	"context"
	"fmt"

	facebook "github.com/promovaweb/go-sdk/connectors/composio/facebook"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
)

// deleteTools builds the isolated "delete" group (disabled by default; enabled
// only via WithDelete). Every tool permanently removes Facebook Page content
// and requires delete permission plus explicit human confirmation.
func deleteTools(reg *AccountRegistry) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		toolDeletePost(reg),
		toolDeleteComment(reg),
	}
}

// toolDeletePost permanently deletes a Facebook Page post, reading the Page
// and post first so the preview shows what will be lost (author, text, and
// comments).
func toolDeletePost(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "delete_post",
		Description:         "Permanently delete a Facebook Page post and all its comments/reactions (isolated 'delete' group; requires confirmation).",
		Group:               GroupDelete,
		Permission:          sdkmcp.PermissionDelete,
		RequireConfirmation: true,
		Annotations:         sdkmcp.DestructiveAnnotations("Permanently delete Facebook Page post", false),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"page_id": map[string]any{"type": "string", "description": "Numeric Facebook Page ID that owns the post."},
				"post_id": map[string]any{"type": "string", "description": "Facebook post ID to permanently delete."},
			},
			"required":             []string{"page_id", "post_id"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			pageID, postID, err := parseDeleteTargetArgs(call, "post_id")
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
			author := postInfo.Author
			if author == "" {
				author = "(unknown)"
			}
			postText := formatContentForPreview(postInfo.Message, postInfo.HasMessageField, postInfo.AttachmentSummary)
			commentsNote := "All comments and reactions on this post will also be permanently deleted."
			if postInfo.CommentCount != nil {
				commentsNote = fmt.Sprintf("%d comment(s) and all reactions on this post will also be permanently deleted.", *postInfo.CommentCount)
			}
			return sdkmcp.Preview{
				Summary: fmt.Sprintf("PERMANENTLY DELETE post %s from Facebook Page %s (%s) on account %s\nAuthor: %s\nWARNING: %s This action cannot be undone.\n%s",
					sdkmcp.QuotePreviewLabel(postID), sdkmcp.QuotePreviewLabel(pageName), sdkmcp.QuotePreviewLabel(pageID), formatAccountDisplay(acc), sdkmcp.QuotePreviewLabel(author), commentsNote,
					sdkmcp.FormatPreviewBody("Post content to be lost", postText)),
				Details: map[string]any{
					"account":   acc.Alias,
					"page_id":   pageID,
					"page_name": pageName,
					"post_id":   postID,
					"author":    author,
					"before":    postText,
					"warning":   commentsNote,
				},
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			pageID, postID, err := parseDeleteTargetArgs(call, "post_id")
			if err != nil {
				return nil, err
			}
			if _, checkErr := fetchPostForPreview(ctx, acc.Client.fb, postID, pageID); checkErr != nil {
				return nil, checkErr
			}
			res, _, err := acc.Client.fb.DeletePost(ctx, facebook.DeletePostParams{
				PageID: pageID,
				PostID: postID,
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
				"status":  "permanently_deleted",
			}, nil
		},
	}
}

// toolDeleteComment permanently deletes a Facebook comment and its replies,
// reading the Page and comment first so the preview shows what will be lost.
func toolDeleteComment(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "delete_comment",
		Description:         "Permanently delete a Facebook comment and all its replies (isolated 'delete' group; requires confirmation).",
		Group:               GroupDelete,
		Permission:          sdkmcp.PermissionDelete,
		RequireConfirmation: true,
		Annotations:         sdkmcp.DestructiveAnnotations("Permanently delete Facebook comment", false),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":    map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"page_id":    map[string]any{"type": "string", "description": "Numeric Facebook Page ID that owns the comment."},
				"comment_id": map[string]any{"type": "string", "description": "Facebook comment ID to permanently delete."},
			},
			"required":             []string{"page_id", "comment_id"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			pageID, commentID, err := parseDeleteTargetArgs(call, "comment_id")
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
			author := cInfo.Author
			if author == "" {
				author = "(unknown)"
			}
			authorNote := ""
			if cInfo.AuthorID != "" && cInfo.AuthorID != pageID {
				authorNote = fmt.Sprintf("\nWARNING: This comment was written by another user (%s), not by Page %s.", sdkmcp.QuotePreviewLabel(author), sdkmcp.QuotePreviewLabel(pageName))
			}
			commentText := formatContentForPreview(cInfo.Message, cInfo.HasMessageField, cInfo.AttachmentSummary)
			repliesNote := "All replies to this comment will also be permanently deleted."
			if cInfo.ReplyCount != nil {
				repliesNote = fmt.Sprintf("%d reply/replies to this comment will also be permanently deleted.", *cInfo.ReplyCount)
			}
			return sdkmcp.Preview{
				Summary: fmt.Sprintf("PERMANENTLY DELETE comment %s from Facebook Page %s (%s) on account %s\nAuthor: %s%s\nWARNING: %s This action cannot be undone.\n%s",
					sdkmcp.QuotePreviewLabel(commentID), sdkmcp.QuotePreviewLabel(pageName), sdkmcp.QuotePreviewLabel(pageID), formatAccountDisplay(acc), sdkmcp.QuotePreviewLabel(author), authorNote, repliesNote,
					sdkmcp.FormatPreviewBody("Comment content to be lost", commentText)),
				Details: map[string]any{
					"account":    acc.Alias,
					"page_id":    pageID,
					"page_name":  pageName,
					"comment_id": commentID,
					"author":     author,
					"before":     commentText,
					"warning":    repliesNote,
				},
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			pageID, commentID, err := parseDeleteTargetArgs(call, "comment_id")
			if err != nil {
				return nil, err
			}
			if _, checkErr := fetchCommentForPreview(ctx, acc.Client.fb, commentID, pageID); checkErr != nil {
				return nil, checkErr
			}
			res, _, err := acc.Client.fb.DeleteComment(ctx, facebook.DeleteCommentParams{
				PageID:    pageID,
				CommentID: commentID,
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
				"status":     "permanently_deleted",
			}, nil
		},
	}
}

// parseDeleteTargetArgs validates page_id and targetField for delete tools.
func parseDeleteTargetArgs(call sdkmcp.ToolCall, targetField string) (string, string, error) {
	rawPageID, err := call.String("page_id")
	if err != nil {
		return "", "", err
	}
	pageID, err := validateIdentifier("page_id", rawPageID)
	if err != nil {
		return "", "", err
	}
	rawTargetID, err := call.String(targetField)
	if err != nil {
		return "", "", err
	}
	targetID, err := validateIdentifier(targetField, rawTargetID)
	if err != nil {
		return "", "", err
	}
	return pageID, targetID, nil
}
