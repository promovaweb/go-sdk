package orkesiomcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/connectors/orkesio"
)

// optionalBusinessAndNewslettersTools returns optional tools for the business
// (12 ops) and newsletters (20 ops) groups.
func optionalBusinessAndNewslettersTools(reg *AccountRegistry) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		// Business (12 ops)
		toolGetBusinessInfo(reg),
		toolUpdateBusinessProfile(reg),
		toolCreateCatalogProduct(reg),
		toolUpdateCatalogProduct(reg),
		toolManageCatalogCollection(reg),
		toolDeleteCatalogItem(reg),
		// Newsletters (20 ops)
		toolListNewsletters(reg),
		toolGetNewsletterInfo(reg),
		toolCreateNewsletter(reg),
		toolUpdateNewsletter(reg),
		toolNewsletterPostAction(reg),
		toolNewsletterMembership(reg),
		toolDeleteNewsletterItem(reg),
	}
}

// toolGetBusinessInfo reads business profile, categories, products, a single
// product, or collections.
func toolGetBusinessInfo(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_business_info",
		Description: "Read WhatsApp Business info: profile, categories, products, product (single), or collections.",
		Group:       "business",
		Permission:  sdkmcp.PermissionRead,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"required": ["kind"],
			"properties": {
				"account": {"type": "string"},
				"kind": {"type": "string", "enum": ["profile", "categories", "products", "product", "collections"]},
				"chat_id": {"type": "string"},
				"product_id": {"type": "string"},
				"limit": {"type": "integer", "minimum": 1, "maximum": 100},
				"cursor": {"type": "string"}
			}
		}`),
		Annotations: sdkmcp.ReadOnlyAnnotations("Get business info"),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			limit := argInt(call.Arguments, "limit")
			if limit <= 0 || limit > 100 {
				limit = 20
			}
			opts := orkesio.ListOptions{Limit: limit, Cursor: argString(call.Arguments, "cursor")}
			switch argString(call.Arguments, "kind") {
			case "profile":
				p, _, err := acc.Client.Business.GetProfile(ctx, argString(call.Arguments, "chat_id"))
				if err != nil {
					return nil, translateOrkesioError(err)
				}
				return map[string]any{"account": acc.Alias, "profile": p}, nil
			case "categories":
				cats, _, err := acc.Client.Business.ListCategories(ctx)
				if err != nil {
					return nil, translateOrkesioError(err)
				}
				return map[string]any{"account": acc.Alias, "categories": cats}, nil
			case "products":
				page, _, err := acc.Client.Business.ListProducts(ctx, orkesio.CatalogProductsListParams{
					ListOptions: opts,
					ChatID:      argString(call.Arguments, "chat_id"),
				})
				if err != nil {
					return nil, translateOrkesioError(err)
				}
				return map[string]any{"account": acc.Alias, "products": page.Items, "next_cursor": page.NextCursor, "has_more": page.NextCursor != ""}, nil
			case "product":
				p, _, err := acc.Client.Business.GetProduct(ctx, argString(call.Arguments, "product_id"), argString(call.Arguments, "chat_id"))
				if err != nil {
					return nil, translateOrkesioError(err)
				}
				return map[string]any{"account": acc.Alias, "product": p}, nil
			case "collections":
				page, _, err := acc.Client.Business.ListCollections(ctx, opts)
				if err != nil {
					return nil, translateOrkesioError(err)
				}
				return map[string]any{"account": acc.Alias, "collections": page.Items, "next_cursor": page.NextCursor, "has_more": page.NextCursor != ""}, nil
			default:
				return nil, &sdkmcp.ToolError{Code: "invalid_argument", Message: "kind must be profile, categories, products, product, or collections."}
			}
		},
	}
}

// toolUpdateBusinessProfile updates public WhatsApp Business profile (requires
// confirmation showing ALL fields including address per B5).
func toolUpdateBusinessProfile(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "update_business_profile",
		Description:         "Update the public WhatsApp Business profile (description, email, address). Partial PATCH; requires confirmation showing every provided field.",
		Group:               "business",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"properties": {
				"account": {"type": "string"},
				"description": {"type": "string"},
				"email": {"type": "string"},
				"address": {"type": "string"}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Update WhatsApp Business profile", false),
		Preview: func(_ context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			return buildPreview("Update public WhatsApp Business profile",
				previewField{"Account", acc.Alias},
				previewField{"Description", argString(call.Arguments, "description")},
				previewField{"Email", argString(call.Arguments, "email")},
				previewField{"Address", argString(call.Arguments, "address")},
			), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.Business.UpdateProfile(ctx, orkesio.BusinessProfileUpdateParams{
				Description: argStringPtr(call.Arguments, "description"),
				Email:       argStringPtr(call.Arguments, "email"),
				Address:     argStringPtr(call.Arguments, "address"),
			})
			if err != nil {
				return nil, translateOrkesioError(err)
			}
			return map[string]any{"account": acc.Alias, "email": res.Email, "address": res.Address}, nil
		},
	}
}

// toolCreateCatalogProduct creates a WhatsApp Business catalog product with confirmation.
func toolCreateCatalogProduct(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "create_catalog_product",
		Description:         "Create a product in the public WhatsApp Business catalog. Requires confirmation.",
		Group:               "business",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"required": ["name"],
			"properties": {
				"account": {"type": "string"},
				"name": {"type": "string"},
				"description": {"type": "string"},
				"currency": {"type": "string"},
				"url": {"type": "string"},
				"retailer_id": {"type": "string"}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Create catalog product", false),
		Preview: func(_ context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			pURL, err := validatePublicHTTPSURL("url", argString(call.Arguments, "url"))
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			return buildPreview("Create WhatsApp Business catalog product",
				previewField{"Account", acc.Alias},
				previewField{"Name", argString(call.Arguments, "name")},
				previewField{"Description", argString(call.Arguments, "description")},
				previewField{"Currency", argString(call.Arguments, "currency")},
				previewField{"URL", sanitizeURLForOutput(pURL)},
				previewField{"Retailer ID", argString(call.Arguments, "retailer_id")},
			), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			pURL, err := validatePublicHTTPSURL("url", argString(call.Arguments, "url"))
			if err != nil {
				return nil, err
			}
			p, _, err := acc.Client.Business.CreateProduct(ctx, orkesio.CatalogProductCreateParams{
				Name:        argString(call.Arguments, "name"),
				Description: argString(call.Arguments, "description"),
				Currency:    argString(call.Arguments, "currency"),
				URL:         pURL,
				RetailerID:  argString(call.Arguments, "retailer_id"),
			})
			if err != nil {
				return nil, translateOrkesioError(err)
			}
			return map[string]any{"account": acc.Alias, "product_id": p.ID}, nil
		},
	}
}

// toolUpdateCatalogProduct updates a catalog product (partial PATCH) with confirmation.
func toolUpdateCatalogProduct(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "update_catalog_product",
		Description:         "Update a WhatsApp Business catalog product (partial PATCH). Requires confirmation.",
		Group:               "business",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"required": ["product_id"],
			"properties": {
				"account": {"type": "string"},
				"product_id": {"type": "string"},
				"name": {"type": "string"},
				"description": {"type": "string"},
				"currency": {"type": "string"},
				"is_hidden": {"type": "boolean"}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Update catalog product", false),
		Preview: func(_ context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			return buildPreview("Update catalog product",
				previewField{"Account", acc.Alias},
				previewField{"Product ID", argString(call.Arguments, "product_id")},
				previewField{"Name", argString(call.Arguments, "name")},
				previewField{"Description", argString(call.Arguments, "description")},
				previewField{"Currency", argString(call.Arguments, "currency")},
				previewField{"Is hidden", formatBoolPtr(argBoolPtr(call.Arguments, "is_hidden"))},
			), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			p, _, err := acc.Client.Business.UpdateProduct(ctx, orkesio.CatalogProductUpdateParams{
				ProductID:   argString(call.Arguments, "product_id"),
				Name:        argStringPtr(call.Arguments, "name"),
				Description: argStringPtr(call.Arguments, "description"),
				Currency:    argStringPtr(call.Arguments, "currency"),
				IsHidden:    argBoolPtr(call.Arguments, "is_hidden"),
			})
			if err != nil {
				return nil, translateOrkesioError(err)
			}
			return map[string]any{"account": acc.Alias, "product_id": p.ID}, nil
		},
	}
}

// toolManageCatalogCollection creates or updates a catalog collection with confirmation.
func toolManageCatalogCollection(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "manage_catalog_collection",
		Description:         "Create or update a WhatsApp Business catalog collection. Requires confirmation.",
		Group:               "business",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"required": ["action"],
			"properties": {
				"account": {"type": "string"},
				"action": {"type": "string", "enum": ["create", "update"]},
				"collection_id": {"type": "string"},
				"name": {"type": "string"},
				"product_ids": {"type": "array", "items": {"type": "string"}},
				"add_product_ids": {"type": "array", "items": {"type": "string"}},
				"remove_product_ids": {"type": "array", "items": {"type": "string"}}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Manage catalog collection", false),
		Preview: func(_ context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			return buildPreview("Manage catalog collection",
				previewField{"Account", acc.Alias},
				previewField{"Action", argString(call.Arguments, "action")},
				previewField{"Collection ID", argString(call.Arguments, "collection_id")},
				previewField{"Name", argString(call.Arguments, "name")},
				previewField{"Product IDs", strings.Join(argStringSlice(call.Arguments, "product_ids"), ", ")},
				previewField{"Add product IDs", strings.Join(argStringSlice(call.Arguments, "add_product_ids"), ", ")},
				previewField{"Remove product IDs", strings.Join(argStringSlice(call.Arguments, "remove_product_ids"), ", ")},
			), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			switch argString(call.Arguments, "action") {
			case "create":
				c, _, err := acc.Client.Business.CreateCollection(ctx, orkesio.CatalogCollectionCreateParams{
					Name:       argString(call.Arguments, "name"),
					ProductIDs: argStringSlice(call.Arguments, "product_ids"),
				})
				if err != nil {
					return nil, translateOrkesioError(err)
				}
				return map[string]any{"account": acc.Alias, "collection_id": c.ID}, nil
			case "update":
				c, _, err := acc.Client.Business.UpdateCollection(ctx, orkesio.CatalogCollectionUpdateParams{
					CollectionID:     argString(call.Arguments, "collection_id"),
					Name:             argStringPtr(call.Arguments, "name"),
					AddProductIDs:    argStringSlice(call.Arguments, "add_product_ids"),
					RemoveProductIDs: argStringSlice(call.Arguments, "remove_product_ids"),
				})
				if err != nil {
					return nil, translateOrkesioError(err)
				}
				return map[string]any{"account": acc.Alias, "collection_id": c.ID}, nil
			default:
				return nil, &sdkmcp.ToolError{Code: "invalid_argument", Message: "action must be create or update."}
			}
		},
	}
}

// toolDeleteCatalogItem deletes a product or collection with confirmation.
func toolDeleteCatalogItem(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "delete_catalog_item",
		Description:         "Delete a catalog product (kind=product) or collection (kind=collection). Requires delete permission and confirmation.",
		Group:               "business",
		Permission:          sdkmcp.PermissionDelete,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"required": ["kind", "item_id"],
			"properties": {
				"account": {"type": "string"},
				"kind": {"type": "string", "enum": ["product", "collection"]},
				"item_id": {"type": "string"}
			}
		}`),
		Annotations: sdkmcp.DestructiveAnnotations("Delete catalog item", false),
		Preview: func(_ context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			return buildPreview(fmt.Sprintf("Delete 1 catalog %s", argString(call.Arguments, "kind")),
				previewField{"Account", acc.Alias},
				previewField{"Kind", argString(call.Arguments, "kind")},
				previewField{"Item ID", argString(call.Arguments, "item_id")},
			), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			itemID := argString(call.Arguments, "item_id")
			switch argString(call.Arguments, "kind") {
			case "product":
				if _, err := acc.Client.Business.DeleteProduct(ctx, itemID); err != nil {
					return nil, translateOrkesioError(err)
				}
				return map[string]any{"account": acc.Alias, "deleted": true}, nil
			case "collection":
				if _, err := acc.Client.Business.DeleteCollection(ctx, itemID); err != nil {
					return nil, translateOrkesioError(err)
				}
				return map[string]any{"account": acc.Alias, "deleted": true}, nil
			default:
				return nil, &sdkmcp.ToolError{Code: "invalid_argument", Message: "kind must be product or collection."}
			}
		},
	}
}

// toolListNewsletters lists or searches WhatsApp Channels (newsletters).
func toolListNewsletters(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_newsletters",
		Description: "List subscribed WhatsApp Channels (mode=list) or search public channels (mode=search).",
		Group:       "newsletters",
		Permission:  sdkmcp.PermissionRead,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"properties": {
				"account": {"type": "string"},
				"mode": {"type": "string", "enum": ["list", "search"]},
				"search": {"type": "string"},
				"limit": {"type": "integer", "minimum": 1, "maximum": 100},
				"cursor": {"type": "string"}
			}
		}`),
		Annotations: sdkmcp.ReadOnlyAnnotations("List or search newsletters"),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			mode := argString(call.Arguments, "mode")
			if mode == "" {
				mode = "list"
			}
			switch mode {
			case "list":
				list, _, err := acc.Client.Newsletters.List(ctx)
				if err != nil {
					return nil, translateOrkesioError(err)
				}
				return map[string]any{"account": acc.Alias, "newsletters": list}, nil
			case "search":
				limit := argInt(call.Arguments, "limit")
				if limit <= 0 || limit > 100 {
					limit = 20
				}
				page, _, err := acc.Client.Newsletters.Search(ctx, orkesio.NewsletterSearchParams{
					ListOptions: orkesio.ListOptions{Limit: limit, Cursor: argString(call.Arguments, "cursor")},
					Search:      argString(call.Arguments, "search"),
				})
				if err != nil {
					return nil, translateOrkesioError(err)
				}
				return map[string]any{"account": acc.Alias, "newsletters": page.Items, "next_cursor": page.NextCursor, "has_more": page.NextCursor != ""}, nil
			default:
				return nil, &sdkmcp.ToolError{Code: "invalid_argument", Message: "mode must be list or search."}
			}
		},
	}
}

// toolGetNewsletterInfo reads newsletter details, invite info, or posts.
func toolGetNewsletterInfo(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_newsletter_info",
		Description: "Fetch WhatsApp Channel details (kind=details), invite info (kind=invite), or posts (kind=posts).",
		Group:       "newsletters",
		Permission:  sdkmcp.PermissionRead,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"required": ["kind"],
			"properties": {
				"account": {"type": "string"},
				"kind": {"type": "string", "enum": ["details", "invite", "posts"]},
				"newsletter_id": {"type": "string"},
				"invite_code": {"type": "string"},
				"limit": {"type": "integer", "minimum": 1, "maximum": 100},
				"cursor": {"type": "string"}
			}
		}`),
		Annotations: sdkmcp.ReadOnlyAnnotations("Get newsletter info"),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			switch argString(call.Arguments, "kind") {
			case "details":
				n, _, err := acc.Client.Newsletters.Get(ctx, argString(call.Arguments, "newsletter_id"))
				if err != nil {
					return nil, translateOrkesioError(err)
				}
				return map[string]any{"account": acc.Alias, "newsletter_id": n.ID, "name": untrusted("newsletter_name", n.Name)}, nil
			case "invite":
				n, _, err := acc.Client.Newsletters.GetInvite(ctx, argString(call.Arguments, "invite_code"))
				if err != nil {
					return nil, translateOrkesioError(err)
				}
				return map[string]any{"account": acc.Alias, "newsletter_id": n.ID, "name": untrusted("newsletter_name", n.Name)}, nil
			case "posts":
				limit := argInt(call.Arguments, "limit")
				if limit <= 0 || limit > 100 {
					limit = 20
				}
				page, _, err := acc.Client.Newsletters.ListPosts(ctx, argString(call.Arguments, "newsletter_id"), orkesio.ListOptions{
					Limit:  limit,
					Cursor: argString(call.Arguments, "cursor"),
				})
				if err != nil {
					return nil, translateOrkesioError(err)
				}
				return map[string]any{"account": acc.Alias, "posts": page.Items, "next_cursor": page.NextCursor, "has_more": page.NextCursor != ""}, nil
			default:
				return nil, &sdkmcp.ToolError{Code: "invalid_argument", Message: "kind must be details, invite, or posts."}
			}
		},
	}
}

// toolCreateNewsletter creates a WhatsApp Channel with confirmation.
func toolCreateNewsletter(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "create_newsletter",
		Description:         "Create a public WhatsApp Channel (newsletter). Requires confirmation.",
		Group:               "newsletters",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"required": ["name"],
			"properties": {
				"account": {"type": "string"},
				"name": {"type": "string"},
				"description": {"type": "string"}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Create newsletter", false),
		Preview: func(_ context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			return buildPreview("Create public WhatsApp Channel",
				previewField{"Account", acc.Alias},
				previewField{"Name", argString(call.Arguments, "name")},
				previewField{"Description", argString(call.Arguments, "description")},
			), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			n, _, err := acc.Client.Newsletters.Create(ctx, orkesio.NewsletterCreateParams{
				Name:        argString(call.Arguments, "name"),
				Description: argString(call.Arguments, "description"),
			})
			if err != nil {
				return nil, translateOrkesioError(err)
			}
			return map[string]any{"account": acc.Alias, "newsletter_id": n.ID}, nil
		},
	}
}

// toolUpdateNewsletter updates a WhatsApp Channel (partial PATCH) with confirmation.
func toolUpdateNewsletter(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "update_newsletter",
		Description:         "Update a WhatsApp Channel (partial PATCH). Requires confirmation.",
		Group:               "newsletters",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"required": ["newsletter_id"],
			"properties": {
				"account": {"type": "string"},
				"newsletter_id": {"type": "string"},
				"name": {"type": "string"},
				"description": {"type": "string"},
				"reaction_mode": {"type": "string"},
				"muted": {"type": "boolean"}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Update newsletter", false),
		Preview: func(_ context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			return buildPreview("Update WhatsApp Channel",
				previewField{"Account", acc.Alias},
				previewField{"Newsletter ID", argString(call.Arguments, "newsletter_id")},
				previewField{"Name", argString(call.Arguments, "name")},
				previewField{"Description", argString(call.Arguments, "description")},
				previewField{"Reaction mode", argString(call.Arguments, "reaction_mode")},
				previewField{"Muted", formatBoolPtr(argBoolPtr(call.Arguments, "muted"))},
			), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			n, _, err := acc.Client.Newsletters.Update(ctx, orkesio.NewsletterUpdateParams{
				NewsletterID: argString(call.Arguments, "newsletter_id"),
				Name:         argStringPtr(call.Arguments, "name"),
				Description:  argStringPtr(call.Arguments, "description"),
				ReactionMode: argStringPtr(call.Arguments, "reaction_mode"),
				Muted:        argBoolPtr(call.Arguments, "muted"),
			})
			if err != nil {
				return nil, translateOrkesioError(err)
			}
			return map[string]any{"account": acc.Alias, "newsletter_id": n.ID}, nil
		},
	}
}

// toolNewsletterPostAction performs post actions on a channel (edit_post,
// react_post, mark_viewed, subscribe_live) with confirmation.
func toolNewsletterPostAction(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "newsletter_post_action",
		Description:         "Act on WhatsApp Channel posts: edit_post, react_post, mark_viewed, or subscribe_live. Requires confirmation.",
		Group:               "newsletters",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"required": ["action", "newsletter_id"],
			"properties": {
				"account": {"type": "string"},
				"action": {"type": "string", "enum": ["edit_post", "react_post", "mark_viewed", "subscribe_live"]},
				"newsletter_id": {"type": "string"},
				"message_id": {"type": "string"},
				"text": {"type": "string"},
				"caption": {"type": "string"},
				"emoji": {"type": "string"},
				"server_ids": {"type": "array", "items": {"type": "integer"}}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Newsletter post action", false),
		Preview: func(_ context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			sids := argIntSlice(call.Arguments, "server_ids")
			sidStr := ""
			if len(sids) > 0 {
				parts := make([]string, len(sids))
				for i, n := range sids {
					parts[i] = fmt.Sprintf("%d", n)
				}
				sidStr = strings.Join(parts, ", ")
			}
			bodyText := argString(call.Arguments, "text")
			captionText := argString(call.Arguments, "caption")
			combinedBody := bodyText
			if captionText != "" {
				if combinedBody != "" {
					combinedBody += "\n"
				}
				combinedBody += captionText
			}
			return buildPreviewWithBody("WhatsApp Channel post action", combinedBody,
				previewField{"Account", acc.Alias},
				previewField{"Action", argString(call.Arguments, "action")},
				previewField{"Newsletter ID", argString(call.Arguments, "newsletter_id")},
				previewField{"Message ID", argString(call.Arguments, "message_id")},
				previewField{"Emoji", argString(call.Arguments, "emoji")},
				previewField{"Server IDs", sidStr},
			), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			nid := argString(call.Arguments, "newsletter_id")
			switch argString(call.Arguments, "action") {
			case "edit_post":
				if _, _, err := acc.Client.Newsletters.EditPost(ctx, orkesio.NewsletterEditPostParams{
					NewsletterID: nid,
					MessageID:    argString(call.Arguments, "message_id"),
					Text:         argString(call.Arguments, "text"),
					Caption:      argString(call.Arguments, "caption"),
				}); err != nil {
					return nil, translateOrkesioError(err)
				}
				return map[string]any{"account": acc.Alias, "edited": true}, nil
			case "react_post":
				if _, err := acc.Client.Newsletters.ReactToPost(ctx, orkesio.NewsletterReactPostParams{
					NewsletterID: nid,
					MessageID:    argString(call.Arguments, "message_id"),
					Emoji:        argString(call.Arguments, "emoji"),
				}); err != nil {
					return nil, translateOrkesioError(err)
				}
				return map[string]any{"account": acc.Alias, "reacted": true}, nil
			case "mark_viewed":
				if _, err := acc.Client.Newsletters.MarkPostsViewed(ctx, orkesio.NewsletterMarkViewedParams{
					NewsletterID: nid,
					ServerIDs:    argIntSlice(call.Arguments, "server_ids"),
				}); err != nil {
					return nil, translateOrkesioError(err)
				}
				return map[string]any{"account": acc.Alias, "marked_viewed": true}, nil
			case "subscribe_live":
				res, _, err := acc.Client.Newsletters.SubscribeLiveUpdates(ctx, nid)
				if err != nil {
					return nil, translateOrkesioError(err)
				}
				return map[string]any{"account": acc.Alias, "expires_in": res.ExpiresIn}, nil
			default:
				return nil, &sdkmcp.ToolError{Code: "invalid_argument", Message: "action must be edit_post, react_post, mark_viewed, or subscribe_live."}
			}
		},
	}
}

// toolNewsletterMembership manages follow/unfollow and channel admin/ownership
// changes (all with confirmation).
func toolNewsletterMembership(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "newsletter_membership",
		Description:         "Manage WhatsApp Channel membership or admin roles: follow, unfollow, invite_admin, accept_admin, remove_admin, revoke_admin_invite, or transfer_owner. Requires confirmation.",
		Group:               "newsletters",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"required": ["action", "newsletter_id"],
			"properties": {
				"account": {"type": "string"},
				"action": {"type": "string", "enum": ["follow", "unfollow", "invite_admin", "accept_admin", "remove_admin", "revoke_admin_invite", "transfer_owner"]},
				"newsletter_id": {"type": "string"},
				"user_id": {"type": "string"},
				"stay_admin": {"type": "boolean"}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Manage newsletter membership", false),
		Preview: func(_ context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			return buildPreview("Modify WhatsApp Channel membership/roles",
				previewField{"Account", acc.Alias},
				previewField{"Action", argString(call.Arguments, "action")},
				previewField{"Newsletter ID", argString(call.Arguments, "newsletter_id")},
				previewField{"User ID", argString(call.Arguments, "user_id")},
				previewField{"Stay admin", formatBoolPtr(argBoolPtr(call.Arguments, "stay_admin"))},
			), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			nid := argString(call.Arguments, "newsletter_id")
			uid := argString(call.Arguments, "user_id")
			switch argString(call.Arguments, "action") {
			case "follow":
				if _, err := acc.Client.Newsletters.Follow(ctx, nid); err != nil {
					return nil, translateOrkesioError(err)
				}
			case "unfollow":
				if _, err := acc.Client.Newsletters.Unfollow(ctx, nid); err != nil {
					return nil, translateOrkesioError(err)
				}
			case "invite_admin":
				if _, err := acc.Client.Newsletters.InviteAdmin(ctx, orkesio.NewsletterAdminParams{NewsletterID: nid, UserID: uid}); err != nil {
					return nil, translateOrkesioError(err)
				}
			case "accept_admin":
				if _, err := acc.Client.Newsletters.AcceptAdmin(ctx, nid); err != nil {
					return nil, translateOrkesioError(err)
				}
			case "remove_admin":
				if _, err := acc.Client.Newsletters.RemoveAdmin(ctx, nid, uid); err != nil {
					return nil, translateOrkesioError(err)
				}
			case "revoke_admin_invite":
				if _, err := acc.Client.Newsletters.RevokeAdminInvite(ctx, nid, uid); err != nil {
					return nil, translateOrkesioError(err)
				}
			case "transfer_owner":
				if _, err := acc.Client.Newsletters.TransferOwner(ctx, orkesio.NewsletterTransferOwnerParams{
					NewsletterID: nid,
					UserID:       uid,
					StayAdmin:    argBoolPtr(call.Arguments, "stay_admin"),
				}); err != nil {
					return nil, translateOrkesioError(err)
				}
			default:
				return nil, &sdkmcp.ToolError{Code: "invalid_argument", Message: "invalid newsletter_membership action."}
			}
			return map[string]any{"account": acc.Alias, "ok": true}, nil
		},
	}
}

// toolDeleteNewsletterItem deletes a newsletter or a newsletter post with confirmation.
func toolDeleteNewsletterItem(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "delete_newsletter_item",
		Description:         "Delete a WhatsApp Channel (kind=newsletter) or channel post (kind=post). Requires delete permission and confirmation.",
		Group:               "newsletters",
		Permission:          sdkmcp.PermissionDelete,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"required": ["kind", "newsletter_id"],
			"properties": {
				"account": {"type": "string"},
				"kind": {"type": "string", "enum": ["newsletter", "post"]},
				"newsletter_id": {"type": "string"},
				"message_id": {"type": "string"}
			}
		}`),
		Annotations: sdkmcp.DestructiveAnnotations("Delete newsletter or post", false),
		Preview: func(_ context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			return buildPreview(fmt.Sprintf("Delete 1 %s", argString(call.Arguments, "kind")),
				previewField{"Account", acc.Alias},
				previewField{"Kind", argString(call.Arguments, "kind")},
				previewField{"Newsletter ID", argString(call.Arguments, "newsletter_id")},
				previewField{"Message ID", argString(call.Arguments, "message_id")},
			), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			nid := argString(call.Arguments, "newsletter_id")
			switch argString(call.Arguments, "kind") {
			case "newsletter":
				if _, err := acc.Client.Newsletters.Delete(ctx, nid); err != nil {
					return nil, translateOrkesioError(err)
				}
			case "post":
				if _, err := acc.Client.Newsletters.DeletePost(ctx, nid, argString(call.Arguments, "message_id")); err != nil {
					return nil, translateOrkesioError(err)
				}
			default:
				return nil, &sdkmcp.ToolError{Code: "invalid_argument", Message: "kind must be newsletter or post."}
			}
			return map[string]any{"account": acc.Alias, "deleted": true}, nil
		},
	}
}
