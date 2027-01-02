package linkedinmcp

import (
	"context"
	"fmt"
	"strings"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	linkedin "github.com/promovaweb/go-sdk/connectors/composio/linkedin"
)

// deleteTools builds the isolated "permanent_delete" group (disabled by
// default; enabled only via WithPermanentDelete()). Every tool permanently
// removes LinkedIn content and requires delete permission plus confirmation.
func deleteTools(reg *AccountRegistry) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		toolDeletePost(reg),
		toolDeleteComment(reg),
	}
}

// toolDeletePost permanently deletes a LinkedIn post after reading it via
// GetPostContent and displaying the full text that will be lost.
func toolDeletePost(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "delete_post",
		Group:               GroupPermanentDelete,
		Description:         "Permanently delete a LinkedIn post (isolated 'permanent_delete' group; reads the post first and displays the full content that will be lost irreversibly).",
		Permission:          sdkmcp.PermissionDelete,
		RequireConfirmation: true,
		Annotations:         sdkmcp.DestructiveAnnotations("Permanently delete LinkedIn post", false),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":  map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"post_urn": map[string]any{"type": "string", "description": "Full LinkedIn post URN to permanently delete."},
			},
			"required":             []string{"post_urn"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			rawURN, err := call.String("post_urn")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			postURN, err := validateIdentifier("post_urn", rawURN)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			postInfo, err := fetchPostForPreview(ctx, acc, postURN)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			postBody := postInfo.Commentary
			if postBody == "" {
				postBody = "(empty)"
			}
			lines := []string{
				fmt.Sprintf("PERMANENTLY DELETE LinkedIn post %s on account %s", sdkmcp.QuotePreviewLabel(postURN), formatAccountDisplay(acc)),
				"WARNING: Permanent deletion cannot be undone; the post and its comments/reactions will be lost.",
			}
			if postInfo.Author != "" {
				lines = append(lines, fmt.Sprintf("Author: %s", sdkmcp.QuotePreviewLabel(postInfo.Author)))
			}
			lines = append(lines, sdkmcp.FormatPreviewBody("POST CONTENT TO BE LOST", postBody))
			return sdkmcp.Preview{
				Summary: strings.Join(lines, "\n"),
				Details: map[string]any{
					"account":  acc.Alias,
					"post_urn": postURN,
					"author":   postInfo.Author,
					"before":   postBody,
				},
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			rawURN, err := call.String("post_urn")
			if err != nil {
				return nil, err
			}
			postURN, err := validateIdentifier("post_urn", rawURN)
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.li.DeletePost(ctx, linkedin.DeletePostParams{
				PostURN: postURN,
			})
			if err != nil {
				return nil, mapWriteError(err)
			}
			if err = verifyDeleteConfirmed(res.Data, "post", postURN); err != nil {
				return nil, err
			}
			return map[string]any{
				"account":  acc.Alias,
				"post_urn": postURN,
				"status":   "permanently_deleted",
			}, nil
		},
	}
}

// toolDeleteComment permanently deletes a LinkedIn comment only after reading
// the real comment text from LinkedIn (refusing if the API does not return it).
func toolDeleteComment(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "delete_comment",
		Group:               GroupPermanentDelete,
		Description:         "Permanently delete a LinkedIn comment (isolated 'permanent_delete' group; reads the real comment text from LinkedIn first and refuses if the API cannot return it).",
		Permission:          sdkmcp.PermissionDelete,
		RequireConfirmation: true,
		Annotations:         sdkmcp.DestructiveAnnotations("Permanently delete LinkedIn comment", false),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":    map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"entity_urn": map[string]any{"type": "string", "description": "URN of the post containing the comment."},
				"comment_id": map[string]any{"type": "string", "description": "Unique identifier of the LinkedIn comment to permanently delete."},
				"actor":      map[string]any{"type": "string", "description": "Optional organization URN when deleting on behalf of a Company Page."},
			},
			"required":             []string{"entity_urn", "comment_id"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			entityURN, commentID, actor, err := parseDeleteCommentArgs(call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			var actorDisplay string
			if actor != "" {
				actorDisplay, err = resolveAuthorForPreview(ctx, acc, actor)
				if err != nil {
					return sdkmcp.Preview{}, err
				}
			}
			postInfo, err := fetchPostForPreview(ctx, acc, entityURN)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			commentAuthor, commentText, found := findCommentInPost(postInfo.Comments, commentID)
			if !found {
				return sdkmcp.Preview{}, sdkmcp.NewToolError(
					sdkmcp.CodeNotFound,
					fmt.Sprintf("Could not read comment %q on post %q from LinkedIn; refusing permanent deletion without verifying the real comment text.", commentID, entityURN),
					"Verify comment_id and entity_urn; delete_comment never deletes a comment whose real text cannot be read from the API.",
				)
			}
			lines := []string{
				fmt.Sprintf("PERMANENTLY DELETE LinkedIn comment %s on post %s on account %s", sdkmcp.QuotePreviewLabel(commentID), sdkmcp.QuotePreviewLabel(entityURN), formatAccountDisplay(acc)),
				"WARNING: Permanent deletion cannot be undone.",
			}
			if actorDisplay != "" {
				lines = append(lines, fmt.Sprintf("Acting as: %s", actorDisplay))
			}
			if commentAuthor != "" {
				lines = append(lines, fmt.Sprintf("Comment author: %s", sdkmcp.QuotePreviewLabel(commentAuthor)))
			}
			lines = append(lines, sdkmcp.FormatPreviewBody("COMMENT CONTENT TO BE LOST", commentText))
			return sdkmcp.Preview{
				Summary: strings.Join(lines, "\n"),
				Details: map[string]any{
					"account":    acc.Alias,
					"entity_urn": entityURN,
					"comment_id": commentID,
					"actor":      actor,
					"before":     commentText,
				},
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			entityURN, commentID, actor, err := parseDeleteCommentArgs(call)
			if err != nil {
				return nil, err
			}
			if actor != "" {
				if _, err = resolveAuthorForPreview(ctx, acc, actor); err != nil {
					return nil, err
				}
			}
			postInfo, err := fetchPostForPreview(ctx, acc, entityURN)
			if err != nil {
				return nil, err
			}
			if _, _, found := findCommentInPost(postInfo.Comments, commentID); !found {
				return nil, sdkmcp.NewToolError(
					sdkmcp.CodeNotFound,
					fmt.Sprintf("Could not read comment %q on post %q from LinkedIn; refusing permanent deletion.", commentID, entityURN),
					"Verify comment_id and entity_urn.",
				)
			}
			res, _, err := acc.Client.li.DeleteComment(ctx, linkedin.DeleteCommentParams{
				Actor:     actor,
				CommentID: commentID,
				EntityURN: entityURN,
			})
			if err != nil {
				return nil, mapWriteError(err)
			}
			if err = verifyDeleteConfirmed(res.Data, "comment", commentID); err != nil {
				return nil, err
			}
			return map[string]any{
				"account":    acc.Alias,
				"entity_urn": entityURN,
				"comment_id": commentID,
				"status":     "permanently_deleted",
			}, nil
		},
	}
}

// parseDeleteCommentArgs validates arguments for delete_comment.
func parseDeleteCommentArgs(call sdkmcp.ToolCall) (entityURN, commentID, actor string, err error) {
	rawEntity, err := call.String("entity_urn")
	if err != nil {
		return "", "", "", err
	}
	entityURN, err = validateIdentifier("entity_urn", rawEntity)
	if err != nil {
		return "", "", "", err
	}
	rawComment, err := call.String("comment_id")
	if err != nil {
		return "", "", "", err
	}
	commentID, err = validateIdentifier("comment_id", rawComment)
	if err != nil {
		return "", "", "", err
	}
	rawActor, err := call.String("actor")
	if err != nil {
		return "", "", "", err
	}
	if strings.TrimSpace(rawActor) != "" {
		actor, err = validateIdentifier("actor", rawActor)
		if err != nil {
			return "", "", "", err
		}
	}
	return entityURN, commentID, actor, nil
}
