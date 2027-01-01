package hotmart

import (
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"
)

// TestOpenAPIContractFieldsAndTypedObjects proves by reflection that every
// operation in openapi/openapi.json (55 endpoints) maps to a Go request type,
// query options type, and response type whose JSON/query fields cover every
// schema property — including nested objects and slices — and that schemas
// with documented properties are not collapsed into raw JSON or map[string]any.
func TestOpenAPIContractFieldsAndTypedObjects(t *testing.T) {
	t.Parallel()

	raw, err := os.ReadFile("openapi/openapi.json")
	if err != nil {
		t.Fatalf("read openapi/openapi.json: %v", err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("unmarshal openapi.json: %v", err)
	}
	if unoff, _ := doc["x-unofficial"].(bool); !unoff {
		t.Fatal("openapi.json must declare x-unofficial: true")
	}

	type opBinding struct {
		reqType  reflect.Type
		respType reflect.Type
		querySrc reflect.Type
	}
	bindings := map[string]opBinding{
		// Sales (7)
		"GET /payments/api/v1/sales/history":                   {respType: reflect.TypeFor[Page[SalesHistoryItem]](), querySrc: reflect.TypeFor[SalesHistoryOptions]()},
		"GET /payments/api/v1/sales/summary":                   {respType: reflect.TypeFor[Page[SalesSummaryItem]](), querySrc: reflect.TypeFor[SalesSummaryOptions]()},
		"GET /payments/api/v1/sales/users":                     {respType: reflect.TypeFor[Page[SalesUsersItem]](), querySrc: reflect.TypeFor[SalesUsersOptions]()},
		"GET /payments/api/v1/sales/commissions":               {respType: reflect.TypeFor[Page[SalesCommissionsItem]](), querySrc: reflect.TypeFor[SalesCommissionsOptions]()},
		"GET /payments/api/v1/sales/price/details":             {respType: reflect.TypeFor[Page[SalesPriceDetailsItem]](), querySrc: reflect.TypeFor[SalesPriceDetailsOptions]()},
		"PUT /payments/api/v1/sales/{transaction_code}/refund": {respType: reflect.TypeFor[RefundResponse]()},
		"PUT /payments/api/v1/sales/{transaction}/billet":      {reqType: reflect.TypeFor[GenerateBilletRequest](), respType: reflect.TypeFor[GenerateBilletResponse]()},

		// Subscriptions (11)
		"GET /payments/api/v1/subscriptions":                               {respType: reflect.TypeFor[Page[SubscriptionItem]](), querySrc: reflect.TypeFor[SubscriptionsListOptions]()},
		"GET /payments/api/v1/subscriptions/summary":                       {respType: reflect.TypeFor[Page[SubscriptionSummaryItem]](), querySrc: reflect.TypeFor[SubscriptionsSummaryOptions]()},
		"GET /payments/api/v1/subscriptions/transactions":                  {respType: reflect.TypeFor[Page[SubscriptionTransactionItem]](), querySrc: reflect.TypeFor[SubscriptionTransactionsOptions]()},
		"GET /payments/api/v1/subscriptions/{subscriber_code}/purchases":   {respType: reflect.TypeFor[[]SubscriptionPurchase]()},
		"POST /payments/api/v1/subscriptions/{subscriber_code}/cancel":     {reqType: reflect.TypeFor[CancelSubscriptionRequest](), respType: reflect.TypeFor[SubscriptionStatusResponse]()},
		"POST /payments/api/v1/subscriptions/cancel":                       {reqType: reflect.TypeFor[CancelSubscriptionsBatchRequest](), respType: reflect.TypeFor[SubscriptionBatchResponse]()},
		"POST /payments/api/v1/subscriptions/{subscriber_code}/reactivate": {reqType: reflect.TypeFor[ReactivateSubscriptionRequest](), respType: reflect.TypeFor[SubscriptionStatusResponse]()},
		"POST /payments/api/v1/subscriptions/reactivate":                   {reqType: reflect.TypeFor[ReactivateSubscriptionsBatchRequest](), respType: reflect.TypeFor[SubscriptionBatchResponse]()},
		"PATCH /payments/api/v1/subscriptions/{subscriber_code}":           {reqType: reflect.TypeFor[ChangeDueDayRequest](), respType: reflect.TypeFor[ChangeDueDayResponse]()},
		"GET /payments/api/v1/subscriptions/switch-plan/plans":             {respType: reflect.TypeFor[SwitchPlanListResponse](), querySrc: reflect.TypeFor[SwitchPlanListOptions]()},
		"POST /payments/api/v1/subscriptions/switch-plan":                  {reqType: reflect.TypeFor[SwitchPlanRequest](), respType: reflect.TypeFor[SwitchPlanResponse]()},

		// Negotiate (1)
		"POST /payments/api/v1/installments/negotiate": {reqType: reflect.TypeFor[NegotiateRequest](), respType: reflect.TypeFor[NegotiateResponse]()},

		// Payment Links (6)
		"GET /payments/api/v1/link":                             {respType: reflect.TypeFor[Page[PaymentLink]](), querySrc: reflect.TypeFor[PaymentLinksListOptions]()},
		"POST /payments/api/v1/link":                            {reqType: reflect.TypeFor[CreatePaymentLinkRequest](), respType: reflect.TypeFor[PaymentLink]()},
		"POST /payments/api/v1/link/{payment_link_ucode}/offer": {reqType: reflect.TypeFor[CreatePaymentLinkOfferRequest](), respType: reflect.TypeFor[PaymentLinkOfferResponse]()},
		"POST /payments/api/v1/link/{payment_link_ucode}/plan":  {reqType: reflect.TypeFor[CreatePaymentLinkPlanRequest](), respType: reflect.TypeFor[PaymentLinkPlanResponse]()},
		"POST /payments/api/v1/link/token/charge/value":         {reqType: reflect.TypeFor[chargeByValueWire](), respType: reflect.TypeFor[TokenChargeResponse]()},
		"POST /payments/api/v1/link/token/charge/offer":         {reqType: reflect.TypeFor[chargeByOfferWire](), respType: reflect.TypeFor[TokenChargeResponse]()},

		// Products (4)
		"GET /products/api/v1/products":                           {respType: reflect.TypeFor[Page[Product]](), querySrc: reflect.TypeFor[ProductsListOptions]()},
		"GET /products/api/v1/products/{ucode}/offers":            {respType: reflect.TypeFor[Page[ProductOffer]](), querySrc: reflect.TypeFor[ListOptions]()},
		"GET /products/api/v1/products/{ucode}/plans":             {respType: reflect.TypeFor[Page[ProductPlan]](), querySrc: reflect.TypeFor[ListOptions]()},
		"PUT /products/api/v1/product/configuration/{product_id}": {reqType: reflect.TypeFor[ProductConfigurationRequest](), respType: reflect.TypeFor[ProductConfigurationResponse]()},

		// Coupons (3)
		"POST /products/api/v1/product/{product_id}/coupon": {reqType: reflect.TypeFor[CreateCouponRequest](), respType: reflect.TypeFor[Coupon]()},
		"GET /products/api/v1/coupon/product/{product_id}":  {respType: reflect.TypeFor[Page[Coupon]](), querySrc: reflect.TypeFor[CouponsListOptions]()},
		"DELETE /products/api/v1/coupon/{coupon_id}":        {},

		// Club (5)
		"GET /club/api/v1/modules":                   {respType: reflect.TypeFor[[]ClubModule](), querySrc: reflect.TypeFor[ClubModulesOptions]()},
		"GET /club/api/v2/modules/{module_id}/pages": {respType: reflect.TypeFor[[]ClubPageV2](), querySrc: reflect.TypeFor[ClubPagesOptions]()},
		"GET /club/api/v1/modules/{module_id}/pages": {respType: reflect.TypeFor[[]ClubPageV1](), querySrc: reflect.TypeFor[ClubPagesV1Options]()},
		"GET /club/api/v1/users":                     {respType: reflect.TypeFor[Page[ClubUser]](), querySrc: reflect.TypeFor[ClubUsersOptions]()},
		"GET /club/api/v1/users/{user_id}/lessons":   {respType: reflect.TypeFor[ClubUserLessonsResponse](), querySrc: reflect.TypeFor[ClubUserLessonsOptions]()},

		// Tickets (2)
		"GET /events/api/v1/{event_id}/info":         {respType: reflect.TypeFor[EventInfo]()},
		"GET /events/api/v1/{event_id}/participants": {respType: reflect.TypeFor[Page[EventParticipant]](), querySrc: reflect.TypeFor[EventParticipantsOptions]()},

		// User & Accounts (2)
		"GET /user/api/v1/me":        {respType: reflect.TypeFor[UserProfile]()},
		"POST /accounts/api/v1/info": {reqType: reflect.TypeFor[AccountInfoGraphQLRequest](), respType: reflect.TypeFor[AccountInfoGraphQLResponse]()},

		// Physical Products & Shipments (14)
		"POST /physicalproducts/api/v1/product":                           {reqType: reflect.TypeFor[PhysicalProductV1Request](), respType: reflect.TypeFor[PhysicalProductResponse]()},
		"POST /physicalproducts/api/v2/product":                           {reqType: reflect.TypeFor[PhysicalProductV2Request](), respType: reflect.TypeFor[PhysicalProductResponse]()},
		"POST /physicalproducts/api/v1/batch/product":                     {reqType: reflect.TypeFor[PhysicalProductBatchRequest](), respType: reflect.TypeFor[PhysicalProductBatchResponse]()},
		"PUT /physicalproducts/api/v1/product/{product_ucode}":            {reqType: reflect.TypeFor[PhysicalProductUpdateRequest](), respType: reflect.TypeFor[PhysicalProductResponse]()},
		"PUT /physicalproducts/api/v1/product/{product_ucode}/status":     {reqType: reflect.TypeFor[PhysicalProductStatusRequest](), respType: reflect.TypeFor[PhysicalProductStatusResponse]()},
		"PATCH /physicalproducts/api/v1/product/{product_ucode}/variants": {reqType: reflect.TypeFor[PhysicalProductVariantsRequest](), respType: reflect.TypeFor[PhysicalProductResponse]()},
		"POST /physicalproducts/api/v1/credentials":                       {reqType: reflect.TypeFor[partnerCredentialWire](), respType: reflect.TypeFor[PartnerCredentialResponse]()},
		"PUT /physicalproducts/api/v1/credentials/{client_id}":            {reqType: reflect.TypeFor[partnerCredentialWire](), respType: reflect.TypeFor[PartnerCredentialResponse]()},
		"DELETE /physicalproducts/api/v1/credentials/{client_id}":         {},
		"POST /physicalproducts/api/v1/webhook":                           {reqType: reflect.TypeFor[physicalWebhookWire](), respType: reflect.TypeFor[PhysicalWebhookResponse]()},
		"PUT /physicalproducts/api/v1/webhook/{webhook_id}":               {reqType: reflect.TypeFor[physicalWebhookWire](), respType: reflect.TypeFor[PhysicalWebhookResponse]()},
		"DELETE /physicalproducts/api/v1/webhook/{webhook_id}":            {},
		"POST /physicalproducts/api/v1/shipments/status":                  {reqType: reflect.TypeFor[ShipmentStatusRequest](), respType: reflect.TypeFor[ShipmentStatusResponse]()},
		"POST /physicalproducts/api/v1/shipments/tracking":                {reqType: reflect.TypeFor[ShipmentTrackingRequest](), respType: reflect.TypeFor[ShipmentTrackingResponse]()},
	}

	paths := doc["paths"].(map[string]any)
	opCount := 0
	for path, rawItem := range paths {
		item := rawItem.(map[string]any)
		for method, rawOp := range item {
			switch method {
			case "get", "post", "put", "patch", "delete":
			default:
				continue
			}
			opCount++
			key := strings.ToUpper(method) + " " + path
			op := rawOp.(map[string]any)

			// Verify every operation links to its official Hotmart doc page.
			ext, _ := op["externalDocs"].(map[string]any)
			if urlStr, _ := ext["url"].(string); !strings.HasPrefix(urlStr, "https://developers.hotmart.com/docs/") {
				t.Errorf("%s: missing official externalDocs.url", key)
			}

			b, ok := bindings[key]
			if !ok {
				t.Errorf("missing Go binding for %s", key)
				continue
			}

			// Verify request body schema recursively.
			if rb, ok := op["requestBody"].(map[string]any); ok {
				schema := extractJSONSchema(doc, rb)
				if b.reqType == nil {
					t.Errorf("%s: OpenAPI defines requestBody but binding has nil reqType", key)
				} else {
					verifySchemaAgainstType(t, doc, key+" req", schema, b.reqType)
				}
			}

			// Verify 2xx response schema recursively.
			if resps, ok := op["responses"].(map[string]any); ok {
				for code, rawResp := range resps {
					if !strings.HasPrefix(code, "2") {
						continue
					}
					schema := extractJSONSchema(doc, rawResp.(map[string]any))
					if schema != nil {
						if b.respType == nil {
							t.Errorf("%s: OpenAPI defines 2xx response but binding has nil respType", key)
						} else {
							verifySchemaAgainstType(t, doc, key+" resp", schema, b.respType)
						}
					}
				}
			}

			// Verify query parameters (select is supported globally via WithSelect).
			if params, ok := op["parameters"].([]any); ok {
				for _, rawP := range params {
					p := resolveRef(doc, rawP.(map[string]any))
					if p["in"] != "query" {
						continue
					}
					name := p["name"].(string)
					if name == "select" {
						continue
					}
					if b.querySrc == nil || !hasQueryField(b.querySrc, name) {
						t.Errorf("%s: query parameter %q not found on %v", key, name, b.querySrc)
					}
				}
			}
		}
	}
	if opCount != 55 {
		t.Fatalf("OpenAPI operation count = %d, want 55", opCount)
	}
}

// resolveRef follows $ref pointers within doc.
func resolveRef(doc, obj map[string]any) map[string]any {
	if obj == nil {
		return nil
	}
	refStr, ok := obj["$ref"].(string)
	if !ok || !strings.HasPrefix(refStr, "#/") {
		return obj
	}
	cur := any(doc)
	for part := range strings.SplitSeq(refStr[2:], "/") {
		part = strings.ReplaceAll(part, "~1", "/")
		part = strings.ReplaceAll(part, "~0", "~")
		cur = cur.(map[string]any)[part]
	}
	return resolveRef(doc, cur.(map[string]any))
}

// extractJSONSchema returns the application/json schema from a requestBody or
// response object, or nil if absent.
func extractJSONSchema(doc, container map[string]any) map[string]any {
	container = resolveRef(doc, container)
	content, ok := container["content"].(map[string]any)
	if !ok {
		return nil
	}
	appJSON, ok := content["application/json"].(map[string]any)
	if !ok {
		return nil
	}
	schema, ok := appJSON["schema"].(map[string]any)
	if !ok {
		return nil
	}
	return resolveRef(doc, schema)
}

// collectSchemaProps merges properties from schema and any allOf/oneOf/anyOf.
func collectSchemaProps(doc, schema map[string]any) map[string]map[string]any {
	schema = resolveRef(doc, schema)
	out := make(map[string]map[string]any)
	if schema == nil {
		return out
	}
	for _, comb := range []string{"allOf", "oneOf", "anyOf"} {
		if arr, ok := schema[comb].([]any); ok {
			for _, sub := range arr {
				for k, v := range collectSchemaProps(doc, sub.(map[string]any)) {
					out[k] = v
				}
			}
		}
	}
	if props, ok := schema["properties"].(map[string]any); ok {
		for k, v := range props {
			out[k] = resolveRef(doc, v.(map[string]any))
		}
	}
	return out
}

// verifySchemaAgainstType recursively verifies that every property in schema
// exists on goType with a typed Go struct (never json.RawMessage/map/any when
// schema defines properties).
func verifySchemaAgainstType(t *testing.T, doc map[string]any, label string, schema map[string]any, goType reflect.Type) {
	t.Helper()
	schema = resolveRef(doc, schema)
	for goType.Kind() == reflect.Pointer {
		goType = goType.Elem()
	}

	if schema["type"] == "array" {
		if goType.Kind() != reflect.Slice {
			t.Errorf("%s: schema is array, Go type is %v", label, goType)
			return
		}
		if itemSchema, ok := schema["items"].(map[string]any); ok {
			verifySchemaAgainstType(t, doc, label+"[]", itemSchema, goType.Elem())
		}
		return
	}

	props := collectSchemaProps(doc, schema)
	if len(props) == 0 {
		return
	}
	if goType == reflect.TypeFor[json.RawMessage]() || goType.Kind() == reflect.Map || goType.Kind() == reflect.Interface {
		t.Errorf("%s: schema has %d documented properties but Go type is raw %v", label, len(props), goType)
		return
	}
	if goType.Kind() != reflect.Struct {
		t.Errorf("%s: schema has properties but Go type is %v", label, goType)
		return
	}

	fields := structJSONFields(goType)
	for propName, propSchema := range props {
		ft, ok := fields[propName]
		if !ok {
			t.Errorf("%s: missing JSON field %q on %v", label, propName, goType)
			continue
		}
		verifySchemaAgainstType(t, doc, label+"."+propName, propSchema, ft)
	}
}

// structJSONFields returns a map of json tag name -> field reflect.Type for a
// struct, flattening embedded structs.
func structJSONFields(rt reflect.Type) map[string]reflect.Type {
	out := make(map[string]reflect.Type)
	for i := range rt.NumField() {
		f := rt.Field(i)
		if f.Anonymous && f.Type.Kind() == reflect.Struct {
			for k, v := range structJSONFields(f.Type) {
				out[k] = v
			}
			continue
		}
		tag := f.Tag.Get("json")
		if tag == "" || tag == "-" {
			continue
		}
		name, _, _ := strings.Cut(tag, ",")
		if name != "" {
			out[name] = f.Type
		}
	}
	return out
}

// hasQueryField checks whether rt (or an embedded struct) has a field whose
// snake_case normalized name matches queryParam.
func hasQueryField(rt reflect.Type, queryParam string) bool {
	want := strings.ReplaceAll(strings.ToLower(queryParam), "_", "")
	for i := range rt.NumField() {
		f := rt.Field(i)
		if f.Anonymous && f.Type.Kind() == reflect.Struct {
			if hasQueryField(f.Type, queryParam) {
				return true
			}
			continue
		}
		got := strings.ToLower(f.Name)
		if got == want {
			return true
		}
	}
	return false
}

// TestAllResponseTypesAcceptNullFields proves by reflection that every
// exported response type in the SDK unmarshals cleanly when every JSON field
// is explicitly set to null.
func TestAllResponseTypesAcceptNullFields(t *testing.T) {
	t.Parallel()

	responseTypes := []reflect.Type{
		reflect.TypeFor[PageInfo](),
		reflect.TypeFor[Money](),
		reflect.TypeFor[PlatformFee](),
		reflect.TypeFor[SalesHistoryItem](),
		reflect.TypeFor[SalesSummaryItem](),
		reflect.TypeFor[SalesUsersItem](),
		reflect.TypeFor[SalesCommissionsItem](),
		reflect.TypeFor[SalesPriceDetailsItem](),
		reflect.TypeFor[RefundResponse](),
		reflect.TypeFor[GenerateBilletResponse](),
		reflect.TypeFor[SubscriptionItem](),
		reflect.TypeFor[SubscriptionSummaryItem](),
		reflect.TypeFor[SubscriptionTransactionItem](),
		reflect.TypeFor[SubscriptionPurchase](),
		reflect.TypeFor[SubscriptionStatusResponse](),
		reflect.TypeFor[SubscriptionBatchResponse](),
		reflect.TypeFor[ChangeDueDayResponse](),
		reflect.TypeFor[SwitchPlanListResponse](),
		reflect.TypeFor[SwitchPlanResponse](),
		reflect.TypeFor[NegotiateResponse](),
		reflect.TypeFor[PaymentLink](),
		reflect.TypeFor[PaymentLinkOfferResponse](),
		reflect.TypeFor[PaymentLinkPlanResponse](),
		reflect.TypeFor[TokenChargeResponse](),
		reflect.TypeFor[Product](),
		reflect.TypeFor[ProductOffer](),
		reflect.TypeFor[ProductPlan](),
		reflect.TypeFor[ProductConfigurationResponse](),
		reflect.TypeFor[Coupon](),
		reflect.TypeFor[ClubModule](),
		reflect.TypeFor[ClubPageV2](),
		reflect.TypeFor[ClubPageV1](),
		reflect.TypeFor[ClubUser](),
		reflect.TypeFor[ClubUserLessonsResponse](),
		reflect.TypeFor[EventInfo](),
		reflect.TypeFor[EventParticipant](),
		reflect.TypeFor[UserProfile](),
		reflect.TypeFor[AccountInfoGraphQLResponse](),
		reflect.TypeFor[PhysicalProductResponse](),
		reflect.TypeFor[PhysicalProductBatchResponse](),
		reflect.TypeFor[PhysicalProductStatusResponse](),
		reflect.TypeFor[PartnerCredentialResponse](),
		reflect.TypeFor[PhysicalWebhookResponse](),
		reflect.TypeFor[ShipmentStatusResponse](),
		reflect.TypeFor[ShipmentTrackingResponse](),
		reflect.TypeFor[WebhookEvent](),
		reflect.TypeFor[WebhookPurchaseData](),
		reflect.TypeFor[WebhookSubscriptionCancellationData](),
		reflect.TypeFor[WebhookSwitchPlanData](),
		reflect.TypeFor[WebhookUpdateChargeDateData](),
		reflect.TypeFor[WebhookCartAbandonmentData](),
		reflect.TypeFor[WebhookClubFirstAccessData](),
		reflect.TypeFor[WebhookClubModuleCompletedData](),
		reflect.TypeFor[WebhookOrderFulfillmentData](),
	}

	for _, rt := range responseTypes {
		nullObj := make(map[string]any)
		for name := range structJSONFields(rt) {
			nullObj[name] = nil
		}
		payload, err := json.Marshal(nullObj)
		if err != nil {
			t.Fatalf("marshal null map for %s: %v", rt.Name(), err)
		}
		dst := reflect.New(rt).Interface()
		if err := json.Unmarshal(payload, dst); err != nil {
			t.Errorf("%s failed to unmarshal all-null JSON %s: %v", rt.Name(), payload, err)
		}
	}
}

// TestExportedSecretFieldsUseSecretType proves by reflection that every
// exported struct field whose name refers to a password, secret, token, key,
// or hottok uses [Secret], except for an explicit documented list of
// non-secret identifiers (pagination cursors, public endpoint URLs, and public
// offer keys).
func TestExportedSecretFieldsUseSecretType(t *testing.T) {
	t.Parallel()

	// Explicit allowlist of non-secret fields matching sensitive keywords.
	allowedNonSecret := map[string]string{
		"PageInfo.NextPageToken":            "opaque pagination cursor",
		"PageInfo.PrevPageToken":            "opaque pagination cursor",
		"ListOptions.PageToken":             "opaque pagination cursor",
		"ClientCredentialsConfig.TokenURL":  "public OAuth endpoint URL",
		"PartnerCredentialRequest.TokenURL": "public OAuth endpoint URL",
		"SwitchPlanOption.OfferKey":         "public Hotmart plan offer code",
		"SwitchPlanRequest.OfferKey":        "public Hotmart plan offer code",
		"SwitchPlanResponse.OfferKey":       "public Hotmart plan offer code",
		"WebhookSubscriptionPlan.OfferKey":  "public Hotmart plan offer code",
	}

	typesToCheck := []reflect.Type{
		reflect.TypeFor[Token](),
		reflect.TypeFor[ClientCredentialsConfig](),
		reflect.TypeFor[PageInfo](),
		reflect.TypeFor[ListOptions](),
		reflect.TypeFor[ChargeByValueRequest](),
		reflect.TypeFor[ChargeByOfferRequest](),
		reflect.TypeFor[PartnerCredentialRequest](),
		reflect.TypeFor[PhysicalWebhookRequest](),
		reflect.TypeFor[SwitchPlanOption](),
		reflect.TypeFor[SwitchPlanRequest](),
		reflect.TypeFor[SwitchPlanResponse](),
		reflect.TypeFor[WebhookSubscriptionPlan](),
		reflect.TypeFor[WebhookEvent](),
		reflect.TypeFor[CreatePaymentLinkRequest](),
		reflect.TypeFor[CreatePaymentLinkOfferRequest](),
		reflect.TypeFor[CreatePaymentLinkPlanRequest](),
		reflect.TypeFor[CreateCouponRequest](),
		reflect.TypeFor[NegotiateRequest](),
		reflect.TypeFor[AccountInfoGraphQLRequest](),
		reflect.TypeFor[PhysicalProductV1Request](),
		reflect.TypeFor[PhysicalProductV2Request](),
		reflect.TypeFor[ShipmentStatusRequest](),
		reflect.TypeFor[ShipmentTrackingRequest](),
	}

	keywords := []string{"password", "passwd", "secret", "token", "key", "hottok"}
	secretType := reflect.TypeFor[Secret]()

	for _, rt := range typesToCheck {
		for i := range rt.NumField() {
			f := rt.Field(i)
			if !f.IsExported() {
				continue
			}
			lower := strings.ToLower(f.Name)
			matches := false
			for _, kw := range keywords {
				if strings.Contains(lower, kw) {
					matches = true
					break
				}
			}
			if !matches {
				continue
			}
			fqn := rt.Name() + "." + f.Name
			if _, ok := allowedNonSecret[fqn]; ok {
				continue
			}
			if f.Type != secretType {
				t.Errorf("%s has type %v, want hotmart.Secret", fqn, f.Type)
			}
		}
	}
}
