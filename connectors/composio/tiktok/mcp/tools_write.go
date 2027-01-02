package tiktokmcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	tiktok "github.com/promovaweb/go-sdk/connectors/composio/tiktok"
)

// writeTools builds the optional "write" group tools that mutate state without
// publishing directly to the creator's public profile.
func writeTools(reg *AccountRegistry) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		toolUploadVideoDraft(reg),
		toolUploadPhotoDraft(reg),
		toolCancelURLPull(reg),
		toolRespondToCollabInvitation(reg),
	}
}

// parseUploadVideoDraftArgs validates arguments for upload_video_draft.
func parseUploadVideoDraftArgs(call sdkmcp.ToolCall) (videoURL, caption string, coverMs *int64, err error) {
	rawURL, err := call.String("video_url")
	if err != nil {
		return "", "", nil, err
	}
	videoURL, err = validateMediaHTTPSURL("video_url", rawURL)
	if err != nil {
		return "", "", nil, err
	}
	caption, err = call.String("caption")
	if err != nil {
		return "", "", nil, err
	}
	if limitErr := validateTextLimit("caption", caption, tiktok.MaxCaptionUTF16); limitErr != nil {
		return "", "", nil, limitErr
	}
	coverPtr, err := call.IntPtr("video_cover_timestamp_ms")
	if err != nil {
		return "", "", nil, err
	}
	if coverPtr != nil {
		if *coverPtr < 0 {
			return "", "", nil, sdkmcp.NewToolError("invalid_argument", `Parameter "video_cover_timestamp_ms" must not be negative.`, "Pass a non-negative timestamp in milliseconds.")
		}
		ms := int64(*coverPtr)
		coverMs = &ms
	}
	return videoURL, caption, coverMs, nil
}

// toolUploadVideoDraft sends a video by HTTPS URL to the creator's TikTok
// inbox as a draft (publish=false fixed; never reads local files).
func toolUploadVideoDraft(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "upload_video_draft",
		Group:               "write",
		Default:             false,
		Description:         "Upload a video from a verified HTTPS URL to the creator's TikTok inbox as a draft (publish=false fixed; never goes live on the profile and never reads local files). Requires confirmation.",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Upload TikTok video draft to inbox", false),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":                  map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"video_url":                map[string]any{"type": "string", "description": "Publicly accessible HTTPS video URL on a TikTok-verified domain."},
				"caption":                  map[string]any{"type": "string", "description": "Optional draft caption text (max 2200 UTF-16 characters)."},
				"video_cover_timestamp_ms": map[string]any{"type": "integer", "description": "Optional cover frame timestamp in milliseconds."},
			},
			"required":             []string{"video_url"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			videoURL, caption, coverMs, err := parseUploadVideoDraftArgs(call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			captionBlock, displayCaption, captionMasked := formatPreviewTextBody("Caption", caption)
			var b strings.Builder
			fmt.Fprintf(&b, "Upload video draft to TikTok inbox (NOT live on profile) for account %s.\n", accountDisplayName(acc))
			fmt.Fprintf(&b, "Destination: creator inbox draft (SEND_TO_USER_INBOX, publish=false).\n")
			fmt.Fprintf(&b, "Video URL: %s\n", videoURL)
			if captionBlock != "" {
				fmt.Fprintf(&b, "%s\n", captionBlock)
			}
			if coverMs != nil {
				fmt.Fprintf(&b, "Cover timestamp (ms): %d\n", *coverMs)
			}
			details := map[string]any{
				"account":                  accountDisplayName(acc),
				"destination":              "user_inbox_draft",
				"video_url":                videoURL,
				"caption":                  displayCaption,
				"caption_masked":           captionMasked,
				"video_cover_timestamp_ms": coverMs,
				"before_state":             "no draft created",
				"after_state":              "video queued in creator inbox as draft",
			}
			return sdkmcp.Preview{
				Summary: strings.TrimSpace(b.String()),
				Details: details,
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			videoURL, caption, coverMs, err := parseUploadVideoDraftArgs(call)
			if err != nil {
				return nil, err
			}
			fileRaw, _ := json.Marshal(videoURL)
			publishFalse := false
			res, _, err := acc.Client.tiktok.UploadVideo(ctx, tiktok.UploadVideoParams{
				FileToUpload:          fileRaw,
				Publish:               &publishFalse,
				Caption:               caption,
				VideoCoverTimestampMs: coverMs,
			})
			const checkHint = "Check tiktok_fetch_publish_status or the TikTok creator inbox before retrying."
			if err != nil {
				return nil, mapWriteError(err, checkHint)
			}
			obj := unwrapDataObject(res.Data)
			publishID := stringField(obj, "publish_id", "publishId")
			if publishID == "" {
				return nil, sdkmcp.UncertainOutcomeError(fmt.Errorf("missing publish_id in upload response"), 0, checkHint)
			}
			return map[string]any{
				"account":     acc.Alias,
				"publish_id":  publishID,
				"destination": "user_inbox",
				"status":      "sent_to_inbox_draft",
				"is_draft":    true,
				"note":        "Video sent to the creator's TikTok inbox as a draft; it is not live on the profile. Check tiktok_fetch_publish_status and finish posting in the TikTok app.",
			}, nil
		},
	}
}

// parsePhotoDraftArgs validates arguments for upload_photo_draft.
func parsePhotoDraftArgs(call sdkmcp.ToolCall) (urls []string, coverIdx int64, title, description string, err error) {
	rawURLs, err := call.StringSlice("photo_urls")
	if err != nil {
		return nil, 0, "", "", err
	}
	if len(rawURLs) < tiktok.MinPhotoImages || len(rawURLs) > tiktok.MaxPhotoImages {
		return nil, 0, "", "", sdkmcp.NewToolError(
			"invalid_argument",
			fmt.Sprintf(`Parameter "photo_urls" must contain between %d and %d HTTPS URLs.`, tiktok.MinPhotoImages, tiktok.MaxPhotoImages),
			fmt.Sprintf("Pass between %d and %d photo URLs.", tiktok.MinPhotoImages, tiktok.MaxPhotoImages),
		)
	}
	urls = make([]string, 0, len(rawURLs))
	for _, raw := range rawURLs {
		u, uErr := validateMediaHTTPSURL("photo_urls", raw)
		if uErr != nil {
			return nil, 0, "", "", uErr
		}
		urls = append(urls, u)
	}
	coverPtr, err := call.IntPtr("cover_index")
	if err != nil {
		return nil, 0, "", "", err
	}
	if coverPtr != nil {
		if *coverPtr < 0 || *coverPtr >= len(urls) {
			return nil, 0, "", "", sdkmcp.NewToolError(
				"invalid_argument",
				fmt.Sprintf(`Parameter "cover_index" must be between 0 and %d.`, len(urls)-1),
				fmt.Sprintf("Pass a cover_index between 0 and %d.", len(urls)-1),
			)
		}
		coverIdx = int64(*coverPtr)
	}
	title, err = call.String("title")
	if err != nil {
		return nil, 0, "", "", err
	}
	if limitErr := validateTextLimit("title", title, tiktok.MaxPhotoTitleUTF16); limitErr != nil {
		return nil, 0, "", "", limitErr
	}
	description, err = call.String("description")
	if err != nil {
		return nil, 0, "", "", err
	}
	if limitErr := validateTextLimit("description", description, tiktok.MaxPhotoDescriptionUTF16); limitErr != nil {
		return nil, 0, "", "", limitErr
	}
	return urls, coverIdx, title, description, nil
}

// toolUploadPhotoDraft sends 1 to 35 photo URLs to the creator's TikTok inbox
// as a draft (Mode=MEDIA_UPLOAD fixed).
func toolUploadPhotoDraft(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "upload_photo_draft",
		Group:               "write",
		Default:             false,
		Description:         "Upload 1 to 35 HTTPS photo URLs to the creator's TikTok inbox as a draft (MEDIA_UPLOAD fixed; never goes live on the profile). Requires confirmation.",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Upload TikTok photo draft to inbox", false),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":     map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"photo_urls":  map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "1 to 35 HTTPS image URLs (JPG, JPEG, or WEBP) on a TikTok-verified domain."},
				"cover_index": map[string]any{"type": "integer", "description": "Zero-based index in photo_urls for the cover image (default 0)."},
				"title":       map[string]any{"type": "string", "description": "Optional photo title (max 90 UTF-16 characters)."},
				"description": map[string]any{"type": "string", "description": "Optional photo description (max 4000 UTF-16 characters)."},
			},
			"required":             []string{"photo_urls"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			urls, coverIdx, title, desc, err := parsePhotoDraftArgs(call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			titleBlock, displayTitle, titleMasked := formatPreviewTextBody("Title", title)
			descBlock, displayDesc, descMasked := formatPreviewTextBody("Description", desc)
			var b strings.Builder
			fmt.Fprintf(&b, "Upload photo draft (%d image(s)) to TikTok inbox (NOT live on profile) for account %s.\n", len(urls), accountDisplayName(acc))
			fmt.Fprintf(&b, "Destination: creator inbox draft (MEDIA_UPLOAD).\n")
			fmt.Fprintf(&b, "Cover index: %d\n", coverIdx)
			for i, u := range urls {
				fmt.Fprintf(&b, "Photo %d URL: %s\n", i+1, u)
			}
			if titleBlock != "" {
				fmt.Fprintf(&b, "%s\n", titleBlock)
			}
			if descBlock != "" {
				fmt.Fprintf(&b, "%s\n", descBlock)
			}
			return sdkmcp.Preview{
				Summary: strings.TrimSpace(b.String()),
				Details: map[string]any{
					"account":            accountDisplayName(acc),
					"destination":        "user_inbox_draft",
					"photo_urls":         urls,
					"cover_index":        coverIdx,
					"title":              displayTitle,
					"title_masked":       titleMasked,
					"description":        displayDesc,
					"description_masked": descMasked,
					"before_state":       "no draft created",
					"after_state":        "photo carousel queued in creator inbox as draft",
				},
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			urls, coverIdx, title, desc, err := parsePhotoDraftArgs(call)
			if err != nil {
				return nil, err
			}
			res, err := acc.Client.tiktok.PublishPhotos(ctx, tiktok.PublishPhotosInput{
				PhotoURLs:   urls,
				CoverIndex:  coverIdx,
				Mode:        tiktok.PhotoModeMediaUpload,
				Title:       title,
				Description: desc,
			})
			const checkHint = "Check tiktok_fetch_publish_status or the TikTok creator inbox before retrying."
			if err != nil {
				return nil, mapWriteError(err, checkHint)
			}
			return map[string]any{
				"account":     acc.Alias,
				"publish_id":  res.PublishID,
				"mode":        tiktok.PhotoModeMediaUpload,
				"destination": "user_inbox",
				"status":      "sent_to_inbox_draft",
				"is_draft":    true,
				"note":        "Photos sent to the creator's TikTok inbox as a draft; they are not live on the profile. Check tiktok_fetch_publish_status and finish posting in the TikTok app.",
			}, nil
		},
	}
}

// toolCancelURLPull cancels an active PULL_FROM_URL download by publish_id.
func toolCancelURLPull(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "cancel_url_pull",
		Group:               "write",
		Default:             false,
		Description:         "Cancel an in-progress TikTok URL pull download by publish_id. Queries current publish status in the preview and requires confirmation.",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Cancel TikTok URL pull", true),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":    map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"publish_id": map[string]any{"type": "string", "description": "TikTok publish_id whose URL pull should be canceled."},
			},
			"required":             []string{"publish_id"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			rawID, err := call.String("publish_id")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			publishID, err := validatePlainID("publish_id", rawID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			statusRes, _, err := acc.Client.tiktok.FetchPublishStatus(ctx, tiktok.FetchPublishStatusParams{PublishID: publishID})
			if err != nil {
				return sdkmcp.Preview{}, mapReadError(err)
			}
			obj := unwrapDataObject(statusRes.Data)
			if obj == nil {
				return sdkmcp.Preview{}, sdkmcp.NewToolError("upstream_error", "TikTok publish status response was empty or invalid.", "Retry the request.")
			}
			currentStatus := sanitizePreviewLine(stringField(obj, "status"))
			if currentStatus == "" {
				currentStatus = "UNKNOWN"
			}
			summary := fmt.Sprintf(
				"Cancel active URL pull for publish_id %s on account %s.\nBefore: status=%s -> After: URL pull canceled.",
				publishID, accountDisplayName(acc), currentStatus,
			)
			return sdkmcp.Preview{
				Summary: summary,
				Details: map[string]any{
					"account":       accountDisplayName(acc),
					"publish_id":    publishID,
					"before_status": currentStatus,
					"after_status":  "canceled",
				},
			}, nil
		},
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
			const checkHint = "Call tiktok_fetch_publish_status to verify whether the URL pull was canceled before retrying."
			res, _, err := acc.Client.tiktok.CancelURLPull(ctx, tiktok.CancelURLPullParams{PublishID: publishID})
			if err != nil {
				return nil, mapWriteError(err, checkHint)
			}
			if verifyErr := verifyConfirmedWriteObject(res.Data, "publish_id", publishID, checkHint); verifyErr != nil {
				return nil, verifyErr
			}
			return map[string]any{
				"account":    acc.Alias,
				"publish_id": publishID,
				"canceled":   true,
				"status":     "canceled",
			}, nil
		},
	}
}

// parseCollabResponseArgs validates item_id and decision ("accept"/"decline").
func parseCollabResponseArgs(call sdkmcp.ToolCall) (itemID, decision string, code int64, err error) {
	rawID, err := call.String("item_id")
	if err != nil {
		return "", "", 0, err
	}
	itemID, err = validateDigitsID("item_id", rawID)
	if err != nil {
		return "", "", 0, err
	}
	rawDecision, err := call.String("decision")
	if err != nil {
		return "", "", 0, err
	}
	switch strings.ToLower(strings.TrimSpace(rawDecision)) {
	case "accept":
		return itemID, "accept", 0, nil
	case "decline":
		return itemID, "decline", 1, nil
	default:
		return "", "", 0, sdkmcp.NewToolError("invalid_argument", `Parameter "decision" must be "accept" or "decline".`, `Pass decision="accept" or decision="decline".`)
	}
}

// toolRespondToCollabInvitation accepts or declines a collaboration invitation
// after inspecting its current status and collaborator identity.
func toolRespondToCollabInvitation(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "respond_to_collab_invitation",
		Group:               "write",
		Default:             false,
		Description:         "Accept or decline a TikTok collaboration invitation by exact string item_id. Inspects current invitation status in the preview and requires confirmation.",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Respond to TikTok collaboration invitation", false),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":  map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"item_id":  map[string]any{"type": "string", "description": "Exact numeric collaboration post/item ID string."},
				"decision": map[string]any{"type": "string", "enum": []string{"accept", "decline"}, "description": `Explicit choice: "accept" or "decline".`},
			},
			"required":             []string{"item_id", "decision"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			itemID, decision, _, err := parseCollabResponseArgs(call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			statusRes, _, err := acc.Client.tiktok.GetCollabInvitationStatus(ctx, tiktok.GetCollabInvitationStatusParams{ItemID: itemID})
			if err != nil {
				return sdkmcp.Preview{}, mapReadError(err)
			}
			obj := unwrapDataObject(statusRes.Data)
			if obj == nil {
				return sdkmcp.Preview{}, sdkmcp.NewToolError("upstream_error", "TikTok collaboration invitation status response was empty or invalid.", "Retry the request.")
			}
			beforeStatus := sanitizePreviewLine(stringField(obj, "status", "invitation_status"))
			if beforeStatus == "" {
				beforeStatus = "UNKNOWN"
			}
			creator := sanitizePreviewLine(stringField(obj, "creator_username", "inviter_username"))
			if creator == "" {
				creator = "unknown_creator"
			}
			afterStatus := "DECLINED"
			publicWarning := "Declining does not link the profile publicly."
			if decision == "accept" {
				afterStatus = "ACCEPTED"
				publicWarning = "WARNING: Accepting links this TikTok profile publicly to the collaborative post."
			}
			summary := fmt.Sprintf(
				"Respond to TikTok collaboration invitation %s from @%s on account %s.\nDecision: %s (Before: %s -> After: %s).\n%s",
				itemID, creator, accountDisplayName(acc), decision, beforeStatus, afterStatus, publicWarning,
			)
			return sdkmcp.Preview{
				Summary: summary,
				Details: map[string]any{
					"account":          accountDisplayName(acc),
					"item_id":          itemID,
					"creator_username": creator,
					"decision":         decision,
					"before_status":    beforeStatus,
					"after_status":     afterStatus,
					"public_warning":   publicWarning,
				},
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			itemID, decision, code, err := parseCollabResponseArgs(call)
			if err != nil {
				return nil, err
			}
			const checkHint = "Call tiktok_get_collab_invitation_status to verify the invitation state before retrying."
			res, _, err := acc.Client.tiktok.RespondToCollabInvitation(ctx, tiktok.RespondToCollabInvitationParams{
				ItemID:             itemID,
				InvitationDecision: code,
			})
			if err != nil {
				return nil, mapWriteError(err, checkHint)
			}
			if verifyErr := verifyConfirmedWriteObject(res.Data, "item_id", itemID, checkHint); verifyErr != nil {
				return nil, verifyErr
			}
			status := "declined"
			if decision == "accept" {
				status = "accepted"
			}
			return map[string]any{
				"account":  acc.Alias,
				"item_id":  itemID,
				"decision": decision,
				"status":   status,
			}, nil
		},
	}
}
