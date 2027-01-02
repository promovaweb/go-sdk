package linkedinmcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	linkedin "github.com/promovaweb/go-sdk/connectors/composio/linkedin"
)

// publishTools builds the isolated "publish" group (disabled by default;
// enabled only via WithPublish()). Every tool publishes content visible to
// external people on LinkedIn and requires write permission plus confirmation.
func publishTools(reg *AccountRegistry) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		toolCreatePost(reg),
		toolCreateArticleShare(reg),
		toolCreateComment(reg),
	}
}

// allowedPostVisibilities lists LinkedIn post visibility values.
var allowedPostVisibilities = map[string]bool{
	"PUBLIC":      true,
	"CONNECTIONS": true,
	"LOGGED_IN":   true,
}

// isLittleTextReserved reports whether r is a reserved character in LinkedIn's
// "little text" format for the Posts API commentary field:
// | { } @ [ ] ( ) < > # \ * _ ~.
func isLittleTextReserved(r rune) bool {
	switch r {
	case '|', '{', '}', '@', '[', ']', '(', ')', '<', '>', '#', '\\', '*', '_', '~':
		return true
	default:
		return false
	}
}

// findUnescapedLittleTextChars returns the deduplicated list of LinkedIn
// "little text" reserved characters that appear unescaped in text, preserving
// order of first appearance. A backslash immediately followed by a reserved
// character escapes that character; a trailing backslash or a backslash
// followed by a non-reserved character is reported as unescaped.
func findUnescapedLittleTextChars(text string) []string {
	runes := []rune(text)
	seen := make(map[rune]struct{})
	var found []string
	record := func(r rune) {
		if _, ok := seen[r]; ok {
			return
		}
		seen[r] = struct{}{}
		found = append(found, string(r))
	}
	for i := 0; i < len(runes); i++ {
		r := runes[i]
		if r == '\\' {
			if i+1 < len(runes) && isLittleTextReserved(runes[i+1]) {
				i++
				continue
			}
			record('\\')
			continue
		}
		if isLittleTextReserved(r) {
			record(r)
		}
	}
	return found
}

// visibilityWarning returns a confirmation warning aligned with the chosen
// LinkedIn visibility value (PUBLIC, CONNECTIONS, or LOGGED_IN).
func visibilityWarning(kind, visibility string) string {
	switch visibility {
	case "CONNECTIONS":
		return fmt.Sprintf("WARNING: This %s will be visible to your LinkedIn connections (visibility: CONNECTIONS).", kind)
	case "LOGGED_IN":
		return fmt.Sprintf("WARNING: This %s will be visible to all signed-in LinkedIn members (visibility: LOGGED_IN).", kind)
	default:
		return fmt.Sprintf("WARNING: This %s will be publicly visible to external people on LinkedIn (visibility: PUBLIC).", kind)
	}
}

// toolCreatePost publishes a text post on LinkedIn as a member or organization.
func toolCreatePost(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "create_post",
		Group:               GroupPublish,
		Description:         "Publish a post on LinkedIn as a person or organization (isolated 'publish' group; requires confirmation with publisher name, character count, mentions, full text, visibility warning, and unescaped little text character warning).",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Publish LinkedIn post", false),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":    map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"author":     map[string]any{"type": "string", "description": "Publisher URN (urn:li:person:... or urn:li:organization:...)."},
				"commentary": map[string]any{"type": "string", "description": "Full post text (up to 3000 Unicode characters)."},
				"visibility": map[string]any{"type": "string", "enum": []string{"PUBLIC", "CONNECTIONS", "LOGGED_IN"}, "description": "Visibility level (default PUBLIC)."},
			},
			"required":             []string{"author", "commentary"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			author, commentary, visibility, err := parseCreatePostArgs(call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			authorDisplay, err := resolveAuthorForPreview(ctx, acc, author)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			mentions := extractMentions(commentary)
			unescaped := findUnescapedLittleTextChars(commentary)
			lines := []string{
				fmt.Sprintf("PUBLISH LinkedIn post on account %s", formatAccountDisplay(acc)),
				visibilityWarning("post", visibility),
				fmt.Sprintf("Publisher: %s", authorDisplay),
				fmt.Sprintf("Visibility: %s | Length: %d/%d characters", visibility, utf8.RuneCountInString(commentary), maxPostCommentaryChars),
			}
			if len(unescaped) > 0 {
				lines = append(lines, fmt.Sprintf(
					"WARNING: Commentary contains unescaped LinkedIn little text reserved characters (%s). LinkedIn may treat them as formatting; the text will be sent as written.",
					strings.Join(unescaped, " "),
				))
			}
			if len(mentions) > 0 {
				lines = append(lines, fmt.Sprintf("Mentions (will be notified): %s", strings.Join(mentions, ", ")))
			}
			lines = append(lines, sdkmcp.FormatPreviewBody("POST TEXT", commentary))
			return sdkmcp.Preview{
				Summary: strings.Join(lines, "\n"),
				Details: map[string]any{
					"account":    acc.Alias,
					"author":     author,
					"visibility": visibility,
					"commentary": commentary,
				},
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			author, commentary, visibility, err := parseCreatePostArgs(call)
			if err != nil {
				return nil, err
			}
			if _, err = resolveAuthorForPreview(ctx, acc, author); err != nil {
				return nil, err
			}
			res, _, err := acc.Client.li.CreatePost(ctx, linkedin.CreatePostParams{
				Author:         author,
				Commentary:     commentary,
				Visibility:     visibility,
				LifecycleState: "PUBLISHED",
			})
			if err != nil {
				return nil, mapWriteError(err)
			}
			postURN, err := verifyWriteReturnedID(res.Data, "", "id", "post_urn", "urn")
			if err != nil {
				return nil, err
			}
			return map[string]any{
				"account":    acc.Alias,
				"author":     author,
				"post_urn":   postURN,
				"visibility": visibility,
				"status":     "published",
			}, nil
		},
	}
}

// parseCreatePostArgs validates arguments for create_post.
func parseCreatePostArgs(call sdkmcp.ToolCall) (author, commentary, visibility string, err error) {
	rawAuthor, err := call.String("author")
	if err != nil {
		return "", "", "", err
	}
	author, err = validateIdentifier("author", rawAuthor)
	if err != nil {
		return "", "", "", err
	}
	commentary, err = call.String("commentary")
	if err != nil {
		return "", "", "", err
	}
	if err = validateTextCharLimit("commentary", commentary, maxPostCommentaryChars); err != nil {
		return "", "", "", err
	}
	rawVis, err := call.String("visibility")
	if err != nil {
		return "", "", "", err
	}
	visibility = strings.ToUpper(strings.TrimSpace(rawVis))
	if visibility == "" {
		visibility = "PUBLIC"
	}
	if !allowedPostVisibilities[visibility] {
		return "", "", "", sdkmcp.NewToolError(
			sdkmcp.CodeInvalidArguments,
			fmt.Sprintf("Invalid visibility %q.", rawVis),
			"Use PUBLIC, CONNECTIONS, or LOGGED_IN.",
		)
	}
	return author, commentary, visibility, nil
}

// toolCreateArticleShare publishes an article or URL share on LinkedIn.
func toolCreateArticleShare(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "create_article_share",
		Group:               GroupPublish,
		Description:         "Share an https:// article or URL on LinkedIn as a person or organization (isolated 'publish' group; requires confirmation with publisher name, URL, title, full commentary, mentions, and visibility warning).",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Share article or URL on LinkedIn", false),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":    map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"author":     map[string]any{"type": "string", "description": "Publisher URN (urn:li:person:... or urn:li:organization:...)."},
				"url":        map[string]any{"type": "string", "description": "Public https:// URL to share."},
				"title":      map[string]any{"type": "string", "description": "Optional display title for the shared article."},
				"commentary": map[string]any{"type": "string", "description": "Full commentary text (up to 3000 Unicode characters)."},
				"visibility": map[string]any{"type": "string", "enum": []string{"PUBLIC", "CONNECTIONS"}, "description": "Visibility level (default PUBLIC)."},
			},
			"required":             []string{"author", "url", "commentary"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			author, shareURL, title, commentary, visibility, err := parseCreateArticleShareArgs(call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			authorDisplay, err := resolveAuthorForPreview(ctx, acc, author)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			titleDisplay := "(none)"
			if title != "" {
				titleDisplay = sdkmcp.QuotePreviewLabel(title)
			}
			mentions := extractMentions(commentary)
			lines := []string{
				fmt.Sprintf("PUBLISH LinkedIn article share on account %s", formatAccountDisplay(acc)),
				visibilityWarning("article share", visibility),
				fmt.Sprintf("Publisher: %s", authorDisplay),
				fmt.Sprintf("URL: %s | Title: %s", sdkmcp.QuotePreviewLabel(shareURL), titleDisplay),
				fmt.Sprintf("Visibility: %s | Length: %d/%d characters", visibility, utf8.RuneCountInString(commentary), maxPostCommentaryChars),
			}
			if len(mentions) > 0 {
				lines = append(lines, fmt.Sprintf("Mentions (will be notified): %s", strings.Join(mentions, ", ")))
			}
			lines = append(lines, sdkmcp.FormatPreviewBody("COMMENTARY", commentary))
			return sdkmcp.Preview{
				Summary: strings.Join(lines, "\n"),
				Details: map[string]any{
					"account":    acc.Alias,
					"author":     author,
					"url":        shareURL,
					"title":      title,
					"visibility": visibility,
					"commentary": commentary,
				},
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			author, shareURL, title, commentary, visibility, err := parseCreateArticleShareArgs(call)
			if err != nil {
				return nil, err
			}
			if _, err = resolveAuthorForPreview(ctx, acc, author); err != nil {
				return nil, err
			}
			visJSON, _ := json.Marshal(map[string]string{
				"com.linkedin.ugc.MemberNetworkVisibility": visibility,
			})
			mediaEntry := map[string]any{
				"status":      "READY",
				"originalUrl": shareURL,
			}
			if title != "" {
				mediaEntry["title"] = map[string]string{"text": title}
			}
			specificJSON, _ := json.Marshal(map[string]any{
				"com.linkedin.ugc.ShareContent": map[string]any{
					"shareCommentary":    map[string]string{"text": commentary},
					"shareMediaCategory": "ARTICLE",
					"media":              []map[string]any{mediaEntry},
				},
			})
			res, _, err := acc.Client.li.CreateArticleShare(ctx, linkedin.CreateArticleShareParams{
				Author:          author,
				Visibility:      visJSON,
				LifecycleState:  "PUBLISHED",
				SpecificContent: specificJSON,
			})
			if err != nil {
				return nil, mapWriteError(err)
			}
			shareURN, err := verifyWriteReturnedID(res.Data, "", "id", "urn", "post_urn")
			if err != nil {
				return nil, err
			}
			return map[string]any{
				"account":    acc.Alias,
				"author":     author,
				"share_urn":  shareURN,
				"url":        shareURL,
				"visibility": visibility,
				"status":     "published",
			}, nil
		},
	}
}

// parseCreateArticleShareArgs validates arguments for create_article_share.
func parseCreateArticleShareArgs(call sdkmcp.ToolCall) (author, shareURL, title, commentary, visibility string, err error) {
	rawAuthor, err := call.String("author")
	if err != nil {
		return "", "", "", "", "", err
	}
	author, err = validateIdentifier("author", rawAuthor)
	if err != nil {
		return "", "", "", "", "", err
	}
	rawURL, err := call.String("url")
	if err != nil {
		return "", "", "", "", "", err
	}
	shareURL, err = validatePublicHTTPSURL("url", rawURL)
	if err != nil {
		return "", "", "", "", "", err
	}
	title, err = call.String("title")
	if err != nil {
		return "", "", "", "", "", err
	}
	title = strings.TrimSpace(title)
	commentary, err = call.String("commentary")
	if err != nil {
		return "", "", "", "", "", err
	}
	if err = validateTextCharLimit("commentary", commentary, maxPostCommentaryChars); err != nil {
		return "", "", "", "", "", err
	}
	rawVis, err := call.String("visibility")
	if err != nil {
		return "", "", "", "", "", err
	}
	visibility = strings.ToUpper(strings.TrimSpace(rawVis))
	if visibility == "" {
		visibility = "PUBLIC"
	}
	if visibility != "PUBLIC" && visibility != "CONNECTIONS" {
		return "", "", "", "", "", sdkmcp.NewToolError(
			sdkmcp.CodeInvalidArguments,
			fmt.Sprintf("Invalid visibility %q.", rawVis),
			"Use PUBLIC or CONNECTIONS.",
		)
	}
	return author, shareURL, title, commentary, visibility, nil
}

// toolCreateComment posts a public comment on a LinkedIn post or reply to a comment.
func toolCreateComment(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "create_comment",
		Group:               GroupPublish,
		Description:         "Post a public comment on a LinkedIn post (isolated 'publish' group; requires confirmation reading the target post, publisher name, character count, mentions, and full comment text).",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Create LinkedIn comment", false),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":        map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"actor":          map[string]any{"type": "string", "description": "Comment author URN (urn:li:person:... or urn:li:organization:...)."},
				"post_urn":       map[string]any{"type": "string", "description": "Target LinkedIn post URN (urn:li:ugcPost:... or urn:li:share:...)."},
				"message":        map[string]any{"type": "string", "description": "Full comment text (up to 1250 Unicode characters)."},
				"parent_comment": map[string]any{"type": "string", "description": "Optional parent comment URN when replying to an existing comment."},
			},
			"required":             []string{"actor", "post_urn", "message"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			actor, postURN, message, parentComment, err := parseCreateCommentArgs(call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			authorDisplay, err := resolveAuthorForPreview(ctx, acc, actor)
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
			mentions := extractMentions(message)
			lines := []string{
				fmt.Sprintf("PUBLISH LinkedIn comment on post %s on account %s", sdkmcp.QuotePreviewLabel(postURN), formatAccountDisplay(acc)),
				"WARNING: This comment will be publicly visible to external people on LinkedIn.",
				fmt.Sprintf("Commenter: %s", authorDisplay),
				fmt.Sprintf("Length: %d/%d characters", utf8.RuneCountInString(message), maxCommentChars),
			}
			if parentComment != "" {
				lines = append(lines, fmt.Sprintf("Parent comment: %s", sdkmcp.QuotePreviewLabel(parentComment)))
			}
			if len(mentions) > 0 {
				lines = append(lines, fmt.Sprintf("Mentions (will be notified): %s", strings.Join(mentions, ", ")))
			}
			lines = append(lines,
				sdkmcp.FormatPreviewBody("TARGET POST", postBody),
				sdkmcp.FormatPreviewBody("COMMENT TEXT", message),
			)
			return sdkmcp.Preview{
				Summary: strings.Join(lines, "\n"),
				Details: map[string]any{
					"account":        acc.Alias,
					"actor":          actor,
					"post_urn":       postURN,
					"parent_comment": parentComment,
					"message":        message,
				},
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			actor, postURN, message, parentComment, err := parseCreateCommentArgs(call)
			if err != nil {
				return nil, err
			}
			if _, err = resolveAuthorForPreview(ctx, acc, actor); err != nil {
				return nil, err
			}
			msgJSON, _ := json.Marshal(map[string]string{"text": message})
			res, _, err := acc.Client.li.CreateComment(ctx, linkedin.CreateCommentParams{
				Actor:         actor,
				Object:        postURN,
				TargetURN:     postURN,
				Message:       msgJSON,
				ParentComment: parentComment,
			})
			if err != nil {
				return nil, mapWriteError(err)
			}
			commentID, err := verifyWriteReturnedID(res.Data, "", "id", "comment_id", "urn")
			if err != nil {
				return nil, err
			}
			return map[string]any{
				"account":    acc.Alias,
				"actor":      actor,
				"post_urn":   postURN,
				"comment_id": commentID,
				"status":     "published",
			}, nil
		},
	}
}

// parseCreateCommentArgs validates arguments for create_comment.
func parseCreateCommentArgs(call sdkmcp.ToolCall) (actor, postURN, message, parentComment string, err error) {
	rawActor, err := call.String("actor")
	if err != nil {
		return "", "", "", "", err
	}
	actor, err = validateIdentifier("actor", rawActor)
	if err != nil {
		return "", "", "", "", err
	}
	rawPost, err := call.String("post_urn")
	if err != nil {
		return "", "", "", "", err
	}
	postURN, err = validateIdentifier("post_urn", rawPost)
	if err != nil {
		return "", "", "", "", err
	}
	message, err = call.String("message")
	if err != nil {
		return "", "", "", "", err
	}
	if err = validateTextCharLimit("message", message, maxCommentChars); err != nil {
		return "", "", "", "", err
	}
	rawParent, err := call.String("parent_comment")
	if err != nil {
		return "", "", "", "", err
	}
	if strings.TrimSpace(rawParent) != "" {
		parentComment, err = validateIdentifier("parent_comment", rawParent)
		if err != nil {
			return "", "", "", "", err
		}
	}
	return actor, postURN, message, parentComment, nil
}
