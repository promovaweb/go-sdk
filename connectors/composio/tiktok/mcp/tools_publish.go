package tiktokmcp

import (
	"context"
	"fmt"
	"strings"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	tiktok "github.com/promovaweb/go-sdk/connectors/composio/tiktok"
)

const (
	// noDeleteAPINote warns operators that TikTok's toolkit provides no delete tool.
	noDeleteAPINote = "WARNING: The TikTok toolkit has no API tool to delete posts; removal must be done manually in the TikTok app or website."
)

// publishTools builds the isolated "publish" group tools (disabled by default,
// enabled only via WithPublish() and sdkmcp.AllowWrite()).
func publishTools(reg *AccountRegistry) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		toolPublishVideo(reg),
		toolPublishPhoto(reg),
	}
}

// publishVideoArgs holds validated input arguments for publish_video.
type publishVideoArgs struct {
	// videoURL is the verified HTTPS video URL.
	videoURL string
	// privacyLevel is the requested TikTok privacy level.
	privacyLevel string
	// caption is the optional video caption (max 2200 UTF-16 code units).
	caption string
	// disableComment disables comments when true.
	disableComment *bool
	// disableDuet disables duets when true.
	disableDuet *bool
	// disableStitch disables stitches when true.
	disableStitch *bool
	// isAigc marks AI-generated content when true.
	isAigc *bool
	// brandContentToggle marks paid third-party brand promotion when true.
	brandContentToggle *bool
	// brandOrganicToggle marks creator's own business promotion when true.
	brandOrganicToggle *bool
	// coverMs is the optional cover timestamp in milliseconds.
	coverMs *int64
}

// parsePublishVideoArgs validates all arguments for publish_video.
func parsePublishVideoArgs(call sdkmcp.ToolCall) (publishVideoArgs, error) {
	var out publishVideoArgs
	rawURL, err := call.String("video_url")
	if err != nil {
		return out, err
	}
	out.videoURL, err = validateMediaHTTPSURL("video_url", rawURL)
	if err != nil {
		return out, err
	}
	rawPrivacy, err := call.String("privacy_level")
	if err != nil {
		return out, err
	}
	out.privacyLevel, err = validatePrivacyLevel(rawPrivacy)
	if err != nil {
		return out, err
	}
	out.caption, err = call.String("caption")
	if err != nil {
		return out, err
	}
	if limitErr := validateTextLimit("caption", out.caption, tiktok.MaxCaptionUTF16); limitErr != nil {
		return out, limitErr
	}
	if out.disableComment, err = call.BoolPtr("disable_comment"); err != nil {
		return out, err
	}
	if out.disableDuet, err = call.BoolPtr("disable_duet"); err != nil {
		return out, err
	}
	if out.disableStitch, err = call.BoolPtr("disable_stitch"); err != nil {
		return out, err
	}
	if out.isAigc, err = call.BoolPtr("is_aigc"); err != nil {
		return out, err
	}
	if out.brandContentToggle, err = call.BoolPtr("brand_content_toggle"); err != nil {
		return out, err
	}
	if out.brandOrganicToggle, err = call.BoolPtr("brand_organic_toggle"); err != nil {
		return out, err
	}
	coverPtr, err := call.IntPtr("video_cover_timestamp_ms")
	if err != nil {
		return out, err
	}
	if coverPtr != nil {
		if *coverPtr < 0 {
			return out, sdkmcp.NewToolError("invalid_argument", `Parameter "video_cover_timestamp_ms" must not be negative.`, "Pass a non-negative timestamp in milliseconds.")
		}
		ms := int64(*coverPtr)
		out.coverMs = &ms
	}
	return out, nil
}

// visibilityNotice returns an explicit audience visibility warning for privacyLevel.
func visibilityNotice(privacyLevel string) string {
	if privacyLevel == tiktok.PrivacySelfOnly {
		return "Visibility: SELF_ONLY (private to the creator; not visible to third parties)."
	}
	return fmt.Sprintf("PUBLIC VISIBILITY WARNING: Content will be visible to third parties under privacy_level=%s.", privacyLevel)
}

// toolPublishVideo directly publishes a video by HTTPS URL after checking
// QueryCreatorInfo and obtaining full human confirmation.
func toolPublishVideo(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "publish_video",
		Group:               "publish",
		Default:             false,
		Description:         "Directly publish a video from a verified HTTPS URL to TikTok. Checks creator posting rules (QueryCreatorInfo), shows full caption/URL/commercial disclosure flags, and requires confirmation.",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Directly publish video to TikTok", false),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":                  map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"video_url":                map[string]any{"type": "string", "description": "Publicly accessible HTTPS video URL on a TikTok-verified domain."},
				"privacy_level":            map[string]any{"type": "string", "enum": []string{tiktok.PrivacyPublicToEveryone, tiktok.PrivacyMutualFollowFriends, tiktok.PrivacyFollowerOfCreator, tiktok.PrivacySelfOnly}, "description": "Target privacy level allowed by QueryCreatorInfo."},
				"caption":                  map[string]any{"type": "string", "description": "Optional video caption (max 2200 UTF-16 characters)."},
				"disable_comment":          map[string]any{"type": "boolean", "description": "Set true to disable comments."},
				"disable_duet":             map[string]any{"type": "boolean", "description": "Set true to disable duets."},
				"disable_stitch":           map[string]any{"type": "boolean", "description": "Set true to disable stitches."},
				"is_aigc":                  map[string]any{"type": "boolean", "description": "Set true to label the video as AI-generated content."},
				"brand_content_toggle":     map[string]any{"type": "boolean", "description": "Set true to disclose paid third-party brand partnership."},
				"brand_organic_toggle":     map[string]any{"type": "boolean", "description": "Set true to disclose promotion of the creator's own business."},
				"video_cover_timestamp_ms": map[string]any{"type": "integer", "description": "Optional cover frame timestamp in milliseconds."},
			},
			"required":             []string{"video_url", "privacy_level"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			args, err := parsePublishVideoArgs(call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			gate, err := verifyCreatorPrivacyGate(ctx, acc, args.privacyLevel)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			captionBlock, displayCaption, captionMasked := formatPreviewTextBody("Caption", args.caption)
			var b strings.Builder
			fmt.Fprintf(&b, "Directly publish video to TikTok for account %s", accountDisplayName(acc))
			if gate.creatorUsername != "" {
				fmt.Fprintf(&b, " (@%s)", gate.creatorUsername)
			}
			b.WriteString(".\n")
			fmt.Fprintf(&b, "Before: video not posted -> After: direct publish submitted (%s).\n", args.privacyLevel)
			fmt.Fprintf(&b, "Video URL: %s\n", args.videoURL)
			if captionBlock != "" {
				fmt.Fprintf(&b, "%s\n", captionBlock)
			}
			fmt.Fprintf(&b, "Privacy level: %s (allowed: %s)\n", args.privacyLevel, strings.Join(gate.allowedPrivacy, ", "))
			fmt.Fprintf(&b, "Interactions: disable_comment=%s, disable_duet=%s, disable_stitch=%s, is_aigc=%s\n",
				onOff(args.disableComment), onOff(args.disableDuet), onOff(args.disableStitch), onOff(args.isAigc))
			fmt.Fprintf(&b, "Commercial disclosure: paid_partnership(brand_content_toggle)=%s, own_brand(brand_organic_toggle)=%s\n",
				onOff(args.brandContentToggle), onOff(args.brandOrganicToggle))
			if args.coverMs != nil {
				fmt.Fprintf(&b, "Cover timestamp (ms): %d\n", *args.coverMs)
			}
			fmt.Fprintf(&b, "%s\n%s", visibilityNotice(args.privacyLevel), noDeleteAPINote)

			return sdkmcp.Preview{
				Summary: strings.TrimSpace(b.String()),
				Details: map[string]any{
					"account":                  accountDisplayName(acc),
					"creator_username":         gate.creatorUsername,
					"video_url":                args.videoURL,
					"privacy_level":            args.privacyLevel,
					"allowed_privacy_levels":   gate.allowedPrivacy,
					"caption":                  displayCaption,
					"caption_masked":           captionMasked,
					"disable_comment":          boolVal(args.disableComment),
					"disable_duet":             boolVal(args.disableDuet),
					"disable_stitch":           boolVal(args.disableStitch),
					"is_aigc":                  boolVal(args.isAigc),
					"brand_content_toggle":     boolVal(args.brandContentToggle),
					"brand_organic_toggle":     boolVal(args.brandOrganicToggle),
					"video_cover_timestamp_ms": args.coverMs,
					"visibility_warning":       visibilityNotice(args.privacyLevel),
					"no_delete_api_warning":    noDeleteAPINote,
				},
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			args, err := parsePublishVideoArgs(call)
			if err != nil {
				return nil, err
			}
			if _, gateErr := verifyCreatorPrivacyGate(ctx, acc, args.privacyLevel); gateErr != nil {
				return nil, gateErr
			}
			const checkHint = "Check tiktok_fetch_publish_status or tiktok_list_videos before retrying direct publish."
			res, _, err := acc.Client.tiktok.PublishVideo(ctx, tiktok.PublishVideoParams{
				VideoURL:              args.videoURL,
				PrivacyLevel:          args.privacyLevel,
				Caption:               args.caption,
				DisableComment:        args.disableComment,
				DisableDuet:           args.disableDuet,
				DisableStitch:         args.disableStitch,
				IsAigc:                args.isAigc,
				BrandContentToggle:    args.brandContentToggle,
				BrandOrganicToggle:    args.brandOrganicToggle,
				VideoCoverTimestampMs: args.coverMs,
			})
			if err != nil {
				return nil, mapWriteError(err, checkHint)
			}
			obj := unwrapDataObject(res.Data)
			publishID := stringField(obj, "publish_id", "publishId")
			if publishID == "" {
				return nil, sdkmcp.UncertainOutcomeError(fmt.Errorf("missing publish_id in publish_video response"), 0, checkHint)
			}
			return map[string]any{
				"account":              acc.Alias,
				"publish_id":           publishID,
				"privacy_level":        args.privacyLevel,
				"status":               "submitted_for_direct_publish",
				"brand_content_toggle": boolVal(args.brandContentToggle),
				"brand_organic_toggle": boolVal(args.brandOrganicToggle),
				"is_aigc":              boolVal(args.isAigc),
				"note":                 "Direct publish submitted to TikTok. Poll status with tiktok_fetch_publish_status; deletion is only possible manually in TikTok.",
			}, nil
		},
	}
}

// publishPhotoArgs holds validated input arguments for publish_photo.
type publishPhotoArgs struct {
	// photoURLs lists 1 to 35 verified HTTPS photo URLs.
	photoURLs []string
	// coverIdx is the zero-based cover index.
	coverIdx int64
	// privacyLevel is the requested TikTok privacy level.
	privacyLevel string
	// title is the optional photo title (max 90 UTF-16 code units).
	title string
	// description is the optional photo description (max 4000 UTF-16 code units).
	description string
	// autoAddMusic enables automatic music addition when true.
	autoAddMusic *bool
	// disableComment disables comments when true.
	disableComment *bool
	// brandContentToggle marks paid third-party brand promotion when true.
	brandContentToggle *bool
	// brandOrganicToggle marks creator's own business promotion when true.
	brandOrganicToggle *bool
}

// parsePublishPhotoArgs validates all arguments for publish_photo.
func parsePublishPhotoArgs(call sdkmcp.ToolCall) (publishPhotoArgs, error) {
	var out publishPhotoArgs
	var err error
	out.photoURLs, out.coverIdx, out.title, out.description, err = parsePhotoDraftArgs(call)
	if err != nil {
		return out, err
	}
	rawPrivacy, err := call.String("privacy_level")
	if err != nil {
		return out, err
	}
	out.privacyLevel, err = validatePrivacyLevel(rawPrivacy)
	if err != nil {
		return out, err
	}
	if out.autoAddMusic, err = call.BoolPtr("auto_add_music"); err != nil {
		return out, err
	}
	if out.disableComment, err = call.BoolPtr("disable_comment"); err != nil {
		return out, err
	}
	if out.brandContentToggle, err = call.BoolPtr("brand_content_toggle"); err != nil {
		return out, err
	}
	if out.brandOrganicToggle, err = call.BoolPtr("brand_organic_toggle"); err != nil {
		return out, err
	}
	return out, nil
}

// toolPublishPhoto directly publishes 1 to 35 HTTPS photo URLs as a TikTok
// photo carousel (Mode=DIRECT_POST) after checking QueryCreatorInfo.
func toolPublishPhoto(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "publish_photo",
		Group:               "publish",
		Default:             false,
		Description:         "Directly publish 1 to 35 HTTPS photo URLs as a TikTok photo post (DIRECT_POST). Checks creator posting rules (QueryCreatorInfo), shows all URLs and commercial disclosure flags, and requires confirmation.",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Directly publish photo carousel to TikTok", false),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":              map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"photo_urls":           map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "1 to 35 HTTPS image URLs (JPG, JPEG, or WEBP) on a TikTok-verified domain."},
				"privacy_level":        map[string]any{"type": "string", "enum": []string{tiktok.PrivacyPublicToEveryone, tiktok.PrivacyMutualFollowFriends, tiktok.PrivacyFollowerOfCreator, tiktok.PrivacySelfOnly}, "description": "Target privacy level allowed by QueryCreatorInfo."},
				"cover_index":          map[string]any{"type": "integer", "description": "Zero-based index in photo_urls for the cover image (default 0)."},
				"title":                map[string]any{"type": "string", "description": "Optional photo title (max 90 UTF-16 characters)."},
				"description":          map[string]any{"type": "string", "description": "Optional photo description (max 4000 UTF-16 characters)."},
				"auto_add_music":       map[string]any{"type": "boolean", "description": "Set true to add recommended music automatically."},
				"disable_comment":      map[string]any{"type": "boolean", "description": "Set true to disable comments."},
				"brand_content_toggle": map[string]any{"type": "boolean", "description": "Set true to disclose paid third-party brand partnership."},
				"brand_organic_toggle": map[string]any{"type": "boolean", "description": "Set true to disclose promotion of the creator's own business."},
			},
			"required":             []string{"photo_urls", "privacy_level"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			args, err := parsePublishPhotoArgs(call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			gate, err := verifyCreatorPrivacyGate(ctx, acc, args.privacyLevel)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			titleBlock, displayTitle, titleMasked := formatPreviewTextBody("Title", args.title)
			descBlock, displayDesc, descMasked := formatPreviewTextBody("Description", args.description)
			var b strings.Builder
			fmt.Fprintf(&b, "Directly publish photo carousel (%d image(s)) to TikTok for account %s", len(args.photoURLs), accountDisplayName(acc))
			if gate.creatorUsername != "" {
				fmt.Fprintf(&b, " (@%s)", gate.creatorUsername)
			}
			b.WriteString(".\n")
			fmt.Fprintf(&b, "Before: photo post not created -> After: DIRECT_POST submitted (%s).\n", args.privacyLevel)
			fmt.Fprintf(&b, "Cover index: %d\n", args.coverIdx)
			for i, u := range args.photoURLs {
				fmt.Fprintf(&b, "Photo %d URL: %s\n", i+1, u)
			}
			if titleBlock != "" {
				fmt.Fprintf(&b, "%s\n", titleBlock)
			}
			if descBlock != "" {
				fmt.Fprintf(&b, "%s\n", descBlock)
			}
			fmt.Fprintf(&b, "Privacy level: %s (allowed: %s)\n", args.privacyLevel, strings.Join(gate.allowedPrivacy, ", "))
			fmt.Fprintf(&b, "Options: auto_add_music=%s, disable_comment=%s\n", onOff(args.autoAddMusic), onOff(args.disableComment))
			fmt.Fprintf(&b, "Commercial disclosure: paid_partnership(brand_content_toggle)=%s, own_brand(brand_organic_toggle)=%s\n",
				onOff(args.brandContentToggle), onOff(args.brandOrganicToggle))
			fmt.Fprintf(&b, "%s\n%s", visibilityNotice(args.privacyLevel), noDeleteAPINote)

			return sdkmcp.Preview{
				Summary: strings.TrimSpace(b.String()),
				Details: map[string]any{
					"account":                accountDisplayName(acc),
					"creator_username":       gate.creatorUsername,
					"photo_urls":             args.photoURLs,
					"cover_index":            args.coverIdx,
					"privacy_level":          args.privacyLevel,
					"allowed_privacy_levels": gate.allowedPrivacy,
					"title":                  displayTitle,
					"title_masked":           titleMasked,
					"description":            displayDesc,
					"description_masked":     descMasked,
					"auto_add_music":         boolVal(args.autoAddMusic),
					"disable_comment":        boolVal(args.disableComment),
					"brand_content_toggle":   boolVal(args.brandContentToggle),
					"brand_organic_toggle":   boolVal(args.brandOrganicToggle),
					"visibility_warning":     visibilityNotice(args.privacyLevel),
					"no_delete_api_warning":  noDeleteAPINote,
				},
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			args, err := parsePublishPhotoArgs(call)
			if err != nil {
				return nil, err
			}
			if _, gateErr := verifyCreatorPrivacyGate(ctx, acc, args.privacyLevel); gateErr != nil {
				return nil, gateErr
			}
			const checkHint = "Check tiktok_fetch_publish_status or tiktok_list_videos before retrying direct photo publish."
			res, err := acc.Client.tiktok.PublishPhotos(ctx, tiktok.PublishPhotosInput{
				PhotoURLs:          args.photoURLs,
				CoverIndex:         args.coverIdx,
				Mode:               tiktok.PhotoModeDirectPost,
				PrivacyLevel:       args.privacyLevel,
				Title:              args.title,
				Description:        args.description,
				AutoAddMusic:       args.autoAddMusic,
				DisableComment:     args.disableComment,
				BrandContentToggle: args.brandContentToggle,
				BrandOrganicToggle: args.brandOrganicToggle,
			})
			if err != nil {
				return nil, mapWriteError(err, checkHint)
			}
			return map[string]any{
				"account":              acc.Alias,
				"publish_id":           res.PublishID,
				"mode":                 tiktok.PhotoModeDirectPost,
				"privacy_level":        args.privacyLevel,
				"status":               "submitted_for_direct_publish",
				"brand_content_toggle": boolVal(args.brandContentToggle),
				"brand_organic_toggle": boolVal(args.brandOrganicToggle),
				"note":                 "Direct photo publish submitted to TikTok. Poll status with tiktok_fetch_publish_status; deletion is only possible manually in TikTok.",
			}, nil
		},
	}
}
