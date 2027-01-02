package linkedinmcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	linkedin "github.com/promovaweb/go-sdk/connectors/composio/linkedin"
)

// defaultTools builds the 9 read-only tools exposed in the default profile.
func defaultTools(reg *AccountRegistry) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		toolListAccounts(reg),
		toolGetProfile(reg),
		toolGetCompanyInfo(reg),
		toolGetNetworkSize(reg),
		toolGetOrgPageStats(reg),
		toolGetShareStats(reg),
		toolGetPost(reg),
		toolListReactions(reg),
		toolGetPerson(reg),
	}
}

// toolListAccounts lists registered LinkedIn accounts for the authenticated
// user without exposing API keys, UserID, or ConnectedAccountID.
func toolListAccounts(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_accounts",
		Group:       "accounts",
		Default:     true,
		Description: "List LinkedIn accounts configured for the authenticated user (aliases and labels only; never exposes API keys or internal IDs).",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("List registered LinkedIn accounts"),
		InputSchema: mustSchema(map[string]any{
			"type":                 "object",
			"properties":           map[string]any{},
			"additionalProperties": false,
		}),
		Handler: func(_ context.Context, call sdkmcp.ToolCall) (any, error) {
			list := reg.List(call.Identity.Subject)
			items := make([]map[string]any, 0, len(list))
			for _, acc := range list {
				entry := map[string]any{"alias": acc.Alias}
				if acc.Label != "" {
					entry["label"] = acc.Label
				}
				items = append(items, entry)
			}
			return map[string]any{
				"items": items,
				"count": len(items),
			}, nil
		},
	}
}

// toolGetProfile returns the authenticated LinkedIn member's profile info.
func toolGetProfile(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_profile",
		Group:       "accounts",
		Default:     true,
		Description: "Inspect the connected LinkedIn member profile (name, headline, and email marked as Untrusted).",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Get authenticated LinkedIn profile"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
			},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.li.GetMyInfo(ctx, linkedin.GetMyInfoParams{})
			if err != nil {
				return nil, mapReadError(err)
			}
			objs := responseObjects(res.Data)
			if len(objs) == 0 {
				return nil, sdkmcp.NewToolError(
					sdkmcp.CodeUpstreamError,
					"LinkedIn returned an unrecognized profile payload.",
					"Retry linkedin_get_profile.",
				)
			}
			memberID := firstJSONString(objs, "sub", "id", "author_id", "person_urn")
			if memberID == "" {
				return nil, sdkmcp.NewToolError(
					sdkmcp.CodeUpstreamError,
					"LinkedIn returned a profile without a member identifier.",
					"Verify the connected LinkedIn account permissions.",
				)
			}
			hiddenTotal := 0
			out := map[string]any{
				"account":   acc.Alias,
				"member_id": memberID,
			}
			if u, h := untrustedField("linkedin_profile_name", firstJSONString(objs, "name", "localizedFirstName")); u != nil {
				out["name"] = u
				hiddenTotal += h
			}
			if u, h := untrustedField("linkedin_profile_headline", firstJSONString(objs, "headline", "localizedHeadline")); u != nil {
				out["headline"] = u
				hiddenTotal += h
			}
			if u, h := untrustedField("linkedin_profile_email", firstJSONString(objs, "email")); u != nil {
				out["email"] = u
				hiddenTotal += h
			}
			warnings := make([]string, 0)
			if hiddenTotal > 0 {
				warnings = append(warnings, fmt.Sprintf("Removed %d invisible Unicode character(s) from profile.", hiddenTotal))
			}
			out["hidden_removed"] = hiddenTotal
			out["security_warnings"] = warnings
			return out, nil
		},
	}
}

// toolGetCompanyInfo lists LinkedIn organizations managed by the connected account.
func toolGetCompanyInfo(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_company_info",
		Group:       "organizations",
		Default:     true,
		Description: "List LinkedIn Company Pages / organizations managed by the connected account (names and descriptions marked as Untrusted).",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("List managed LinkedIn organizations"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"role":    map[string]any{"type": "string", "description": "Optional ACL role filter (for example, ADMINISTRATOR or CONTENT_ADMIN)."},
				"state":   map[string]any{"type": "string", "description": "Optional ACL state filter (for example, APPROVED)."},
				"count":   map[string]any{"type": "integer", "description": "Maximum items to return (1-50, default 20)."},
				"start":   map[string]any{"type": "integer", "description": "Pagination offset (>= 0, default 0)."},
			},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			role, err := call.String("role")
			if err != nil {
				return nil, err
			}
			state, err := call.String("state")
			if err != nil {
				return nil, err
			}
			count, err := resolveBoundedCount(call)
			if err != nil {
				return nil, err
			}
			start, err := resolveNonNegativeStart(call)
			if err != nil {
				return nil, err
			}

			res, _, err := acc.Client.li.GetCompanyInfo(ctx, linkedin.GetCompanyInfoParams{
				Role:  strings.TrimSpace(role),
				State: strings.TrimSpace(state),
				Count: &count,
				Start: &start,
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			objs := responseObjects(res.Data)
			if len(objs) == 0 {
				return nil, sdkmcp.NewToolError(
					sdkmcp.CodeUpstreamError,
					"LinkedIn returned an unrecognized organization payload.",
					"Retry linkedin_get_company_info.",
				)
			}
			rawItems, _ := firstJSONArray(objs, "elements", "organizations", "items", "data")
			items := make([]map[string]any, 0, len(rawItems))
			hiddenTotal := 0
			for _, raw := range rawItems {
				obj := decodeJSONObject(raw)
				if obj == nil {
					continue
				}
				oList := []map[string]json.RawMessage{obj}
				entry := map[string]any{
					"organization": firstJSONString(oList, "organization", "organizationalTarget", "urn", "id"),
					"role":         firstJSONString(oList, "role"),
					"state":        firstJSONString(oList, "state"),
				}
				if u, h := untrustedField("linkedin_org_name", firstJSONString(oList, "name", "localizedName")); u != nil {
					entry["name"] = u
					hiddenTotal += h
				}
				if u, h := untrustedField("linkedin_org_description", firstJSONString(oList, "description", "localizedDescription")); u != nil {
					entry["description"] = u
					hiddenTotal += h
				}
				items = append(items, entry)
			}
			total, hasNext := extractLinkedInPaging(objs)
			complete := computeOffsetListComplete(start, hasNext, total, len(items), count)
			warnings := make([]string, 0)
			if hiddenTotal > 0 {
				warnings = append(warnings, fmt.Sprintf("Removed %d invisible Unicode character(s) from organization info.", hiddenTotal))
			}
			out := map[string]any{
				"account":           acc.Alias,
				"items":             items,
				"count":             len(items),
				"complete":          complete,
				"hidden_removed":    hiddenTotal,
				"security_warnings": warnings,
			}
			if total != nil {
				out["total"] = *total
			}
			return out, nil
		},
	}
}

// toolGetNetworkSize returns the follower/network size of a LinkedIn organization.
func toolGetNetworkSize(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_network_size",
		Group:       "organizations",
		Default:     true,
		Description: "Read the follower or network size count for a LinkedIn organization.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Get LinkedIn organization network size"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":         map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"organization_id": map[string]any{"type": "string", "description": "LinkedIn organization numeric ID or URN."},
				"edge_type":       map[string]any{"type": "string", "description": "Optional network relationship edge type (for example, CompanyFollowedByMember)."},
			},
			"required":             []string{"organization_id"},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			rawOrgID, err := call.String("organization_id")
			if err != nil {
				return nil, err
			}
			orgID, err := validateIdentifier("organization_id", rawOrgID)
			if err != nil {
				return nil, err
			}
			edgeType, err := call.String("edge_type")
			if err != nil {
				return nil, err
			}

			res, _, err := acc.Client.li.GetNetworkSize(ctx, linkedin.GetNetworkSizeParams{
				OrganizationID: orgID,
				EdgeType:       strings.TrimSpace(edgeType),
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			objs := responseObjects(res.Data)
			if len(objs) == 0 {
				return nil, sdkmcp.NewToolError(
					sdkmcp.CodeUpstreamError,
					"LinkedIn returned an unrecognized network size payload.",
					"Retry linkedin_get_network_size.",
				)
			}
			if retID := firstJSONString(objs, "organization", "organization_id", "id"); retID != "" {
				if err := verifyReturnedID("organization", orgID, retID, "Verify organization_id using linkedin_get_company_info."); err != nil {
					return nil, err
				}
			}
			out := map[string]any{
				"account":         acc.Alias,
				"organization_id": orgID,
			}
			if n := firstJSONInt64Ptr(objs, "firstDegreeSize", "first_degree_size", "size", "count"); n != nil {
				out["first_degree_size"] = *n
			}
			return out, nil
		},
	}
}

// toolGetOrgPageStats returns page view statistics for a LinkedIn organization.
func toolGetOrgPageStats(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_org_page_stats",
		Group:       "analytics",
		Default:     true,
		Description: "Read LinkedIn Company Page view statistics for an organization URN.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Get LinkedIn organization page statistics"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":               map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"organization":          map[string]any{"type": "string", "description": "Organization URN (for example, urn:li:organization:12345)."},
				"time_granularity_type": map[string]any{"type": "string", "description": "Optional granularity: DAY or MONTH."},
				"time_range_start":      map[string]any{"type": "integer", "description": "Optional exclusive start timestamp in milliseconds since epoch."},
				"time_range_end":        map[string]any{"type": "integer", "description": "Optional inclusive end timestamp in milliseconds since epoch."},
			},
			"required":             []string{"organization"},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			rawOrg, err := call.String("organization")
			if err != nil {
				return nil, err
			}
			orgURN, err := validateIdentifier("organization", rawOrg)
			if err != nil {
				return nil, err
			}
			granularity, err := call.String("time_granularity_type")
			if err != nil {
				return nil, err
			}
			startPtr, err := call.IntPtr("time_range_start")
			if err != nil {
				return nil, err
			}
			endPtr, err := call.IntPtr("time_range_end")
			if err != nil {
				return nil, err
			}
			var startMS, endMS *int64
			if startPtr != nil {
				v := int64(*startPtr)
				startMS = &v
			}
			if endPtr != nil {
				v := int64(*endPtr)
				endMS = &v
			}

			res, _, err := acc.Client.li.GetOrgPageStats(ctx, linkedin.GetOrgPageStatsParams{
				Organization:        orgURN,
				TimeGranularityType: strings.TrimSpace(granularity),
				TimeRangeStart:      startMS,
				TimeRangeEnd:        endMS,
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			objs := responseObjects(res.Data)
			if len(objs) == 0 {
				return nil, sdkmcp.NewToolError(
					sdkmcp.CodeUpstreamError,
					"LinkedIn returned an unrecognized organization page statistics payload.",
					"Retry linkedin_get_org_page_stats.",
				)
			}
			rawElems, _ := firstJSONArray(objs, "elements", "items", "data")
			items := make([]json.RawMessage, 0, len(rawElems))
			items = append(items, rawElems...)
			total, hasNext := extractLinkedInPaging(objs)
			complete := computeOffsetListComplete(0, hasNext, total, len(items), 0)
			out := map[string]any{
				"account":      acc.Alias,
				"organization": orgURN,
				"items":        items,
				"count":        len(items),
				"complete":     complete,
			}
			if total != nil {
				out["total"] = *total
			}
			return out, nil
		},
	}
}

// toolGetShareStats returns share/post engagement statistics for an organization.
func toolGetShareStats(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_share_stats",
		Group:       "analytics",
		Default:     true,
		Description: "Read LinkedIn share and post engagement statistics for an organization URN.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Get LinkedIn share statistics"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":               map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"organizational_entity": map[string]any{"type": "string", "description": "Organization URN (for example, urn:li:organization:12345)."},
				"time_intervals":        map[string]any{"type": "string", "description": "Optional RestLi 2.0 timeIntervals filter."},
			},
			"required":             []string{"organizational_entity"},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			rawOrg, err := call.String("organizational_entity")
			if err != nil {
				return nil, err
			}
			orgURN, err := validateIdentifier("organizational_entity", rawOrg)
			if err != nil {
				return nil, err
			}
			timeIntervals, err := call.String("time_intervals")
			if err != nil {
				return nil, err
			}

			res, _, err := acc.Client.li.GetShareStats(ctx, linkedin.GetShareStatsParams{
				OrganizationalEntity: orgURN,
				TimeIntervals:        strings.TrimSpace(timeIntervals),
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			objs := responseObjects(res.Data)
			if len(objs) == 0 {
				return nil, sdkmcp.NewToolError(
					sdkmcp.CodeUpstreamError,
					"LinkedIn returned an unrecognized share statistics payload.",
					"Retry linkedin_get_share_stats.",
				)
			}
			rawElems, _ := firstJSONArray(objs, "elements", "items", "data")
			items := make([]json.RawMessage, 0, len(rawElems))
			items = append(items, rawElems...)
			total, hasNext := extractLinkedInPaging(objs)
			complete := computeOffsetListComplete(0, hasNext, total, len(items), 0)
			out := map[string]any{
				"account":               acc.Alias,
				"organizational_entity": orgURN,
				"items":                 items,
				"count":                 len(items),
				"complete":              complete,
			}
			if total != nil {
				out["total"] = *total
			}
			return out, nil
		},
	}
}

// toolGetPost reads one LinkedIn post by URN, verifying the returned ID matches
// the requested post_id and marking post text as Untrusted.
func toolGetPost(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_post",
		Group:       "posts",
		Default:     true,
		Description: "Read one LinkedIn post by URN (verifies returned URN matches post_id; post text marked as Untrusted).",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Get LinkedIn post content"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"post_id": map[string]any{"type": "string", "description": "LinkedIn post URN (for example, urn:li:ugcPost:123 or urn:li:share:123)."},
			},
			"required":             []string{"post_id"},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			rawPostID, err := call.String("post_id")
			if err != nil {
				return nil, err
			}
			postID, err := validateIdentifier("post_id", rawPostID)
			if err != nil {
				return nil, err
			}

			res, _, err := acc.Client.li.GetPostContent(ctx, linkedin.GetPostContentParams{
				PostID: postID,
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			objs := responseObjects(res.Data)
			if len(objs) == 0 {
				return nil, sdkmcp.NewToolError(
					sdkmcp.CodeNotFound,
					fmt.Sprintf("Post %q returned an unrecognized payload.", postID),
					"Verify the LinkedIn post URN.",
				)
			}
			returnedID := firstJSONString(objs, "id", "post_id", "urn")
			if err := verifyReturnedID("post", postID, returnedID, "Verify the LinkedIn post URN."); err != nil {
				return nil, err
			}
			hiddenTotal := 0
			out := map[string]any{
				"account": acc.Alias,
				"post_id": returnedID,
				"author":  firstJSONString(objs, "author"),
			}
			if vis := firstJSONString(objs, "visibility"); vis != "" {
				out["visibility"] = vis
			}
			if u, h := untrustedField("linkedin_post_commentary", firstJSONString(objs, "commentary", "text", "message")); u != nil {
				out["commentary"] = u
				hiddenTotal += h
			}
			warnings := make([]string, 0)
			if hiddenTotal > 0 {
				warnings = append(warnings, fmt.Sprintf("Removed %d invisible Unicode character(s) from post content.", hiddenTotal))
			}
			out["hidden_removed"] = hiddenTotal
			out["security_warnings"] = warnings
			return out, nil
		},
	}
}

// toolListReactions lists reactions on a LinkedIn post, share, or comment.
func toolListReactions(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_reactions",
		Group:       "posts",
		Default:     true,
		Description: "List reactions on a LinkedIn post, share, or comment with faithful offset pagination.",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("List LinkedIn reactions on entity"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"entity":  map[string]any{"type": "string", "description": "Target LinkedIn entity URN (post, share, or comment)."},
				"sort":    map[string]any{"type": "string", "description": "Optional sort order: RELEVANCE or CHRONOLOGICAL."},
				"count":   map[string]any{"type": "integer", "description": "Maximum reactions per page (1-50, default 20)."},
				"start":   map[string]any{"type": "integer", "description": "Pagination offset (>= 0, default 0)."},
			},
			"required":             []string{"entity"},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			rawEntity, err := call.String("entity")
			if err != nil {
				return nil, err
			}
			entityURN, err := validateIdentifier("entity", rawEntity)
			if err != nil {
				return nil, err
			}
			sortOrder, err := call.String("sort")
			if err != nil {
				return nil, err
			}
			count, err := resolveBoundedCount(call)
			if err != nil {
				return nil, err
			}
			start, err := resolveNonNegativeStart(call)
			if err != nil {
				return nil, err
			}

			res, _, err := acc.Client.li.ListReactions(ctx, linkedin.ListReactionsParams{
				Entity: entityURN,
				Sort:   strings.TrimSpace(sortOrder),
				Count:  &count,
				Start:  &start,
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			objs := responseObjects(res.Data)
			if len(objs) == 0 {
				return nil, sdkmcp.NewToolError(
					sdkmcp.CodeUpstreamError,
					"LinkedIn returned an unrecognized reactions payload.",
					"Retry linkedin_list_reactions.",
				)
			}
			rawElems, _ := firstJSONArray(objs, "elements", "reactions", "items", "data")
			items := make([]map[string]any, 0, len(rawElems))
			hiddenTotal := 0
			for _, raw := range rawElems {
				obj := decodeJSONObject(raw)
				if obj == nil {
					continue
				}
				rObjs := []map[string]json.RawMessage{obj}
				entry := map[string]any{
					"reaction_type": firstJSONString(rObjs, "reactionType", "reaction_type", "type"),
					"actor":         firstJSONString(rObjs, "actor", "createdBy"),
				}
				if u, h := untrustedField("linkedin_reactor_name", firstJSONString(rObjs, "actorName", "actor_name", "name")); u != nil {
					entry["actor_name"] = u
					hiddenTotal += h
				}
				items = append(items, entry)
			}
			total, hasNext := extractLinkedInPaging(objs)
			complete := computeOffsetListComplete(start, hasNext, total, len(items), count)
			warnings := make([]string, 0)
			if hiddenTotal > 0 {
				warnings = append(warnings, fmt.Sprintf("Removed %d invisible Unicode character(s) from reactions.", hiddenTotal))
			}
			out := map[string]any{
				"account":           acc.Alias,
				"entity":            entityURN,
				"items":             items,
				"count":             len(items),
				"complete":          complete,
				"hidden_removed":    hiddenTotal,
				"security_warnings": warnings,
			}
			if total != nil {
				out["total"] = *total
			}
			return out, nil
		},
	}
}

// toolGetPerson reads a LinkedIn member profile by person_id, verifying the
// returned ID matches the requested person_id and marking text as Untrusted.
func toolGetPerson(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_person",
		Group:       "people",
		Default:     true,
		Description: "Read a LinkedIn member profile by person ID or URN (verifies returned ID; name and headline marked as Untrusted).",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Get LinkedIn person profile"),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":   map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"person_id": map[string]any{"type": "string", "description": "LinkedIn member ID or URN (for example, urn:li:person:abc123)."},
			},
			"required":             []string{"person_id"},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			rawPersonID, err := call.String("person_id")
			if err != nil {
				return nil, err
			}
			personID, err := validateIdentifier("person_id", rawPersonID)
			if err != nil {
				return nil, err
			}

			res, _, err := acc.Client.li.GetPerson(ctx, linkedin.GetPersonParams{
				PersonID: personID,
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			objs := responseObjects(res.Data)
			if len(objs) == 0 {
				return nil, sdkmcp.NewToolError(
					sdkmcp.CodeNotFound,
					fmt.Sprintf("Person %q returned an unrecognized payload.", personID),
					"Verify person_id.",
				)
			}
			returnedID := firstJSONString(objs, "id", "person_id", "urn")
			if err := verifyReturnedID("person", personID, returnedID, "Verify person_id."); err != nil {
				return nil, err
			}
			hiddenTotal := 0
			out := map[string]any{
				"account":   acc.Alias,
				"person_id": returnedID,
			}
			firstName := firstJSONString(objs, "localizedFirstName", "firstName")
			lastName := firstJSONString(objs, "localizedLastName", "lastName")
			fullName := firstJSONString(objs, "name")
			if fullName == "" {
				fullName = strings.TrimSpace(firstName + " " + lastName)
			}
			if u, h := untrustedField("linkedin_person_name", fullName); u != nil {
				out["name"] = u
				hiddenTotal += h
			}
			if u, h := untrustedField("linkedin_person_headline", firstJSONString(objs, "localizedHeadline", "headline")); u != nil {
				out["headline"] = u
				hiddenTotal += h
			}
			warnings := make([]string, 0)
			if hiddenTotal > 0 {
				warnings = append(warnings, fmt.Sprintf("Removed %d invisible Unicode character(s) from person profile.", hiddenTotal))
			}
			out["hidden_removed"] = hiddenTotal
			out["security_warnings"] = warnings
			return out, nil
		},
	}
}
