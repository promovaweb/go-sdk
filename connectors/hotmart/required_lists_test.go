package hotmart

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

// TestRequestZeroValuesNeverMarshalRequiredListsAsNull proves by reflection
// against openapi/openapi.json that marshaling the zero value of every request
// struct (including nested element structs) never emits JSON null for any
// required array property and never mutates the caller's slices.
func TestRequestZeroValuesNeverMarshalRequiredListsAsNull(t *testing.T) {
	t.Parallel()

	rawDoc, err := os.ReadFile("openapi/openapi.json")
	if err != nil {
		t.Fatalf("read openapi/openapi.json: %v", err)
	}
	var doc map[string]any
	if err := json.Unmarshal(rawDoc, &doc); err != nil {
		t.Fatalf("unmarshal openapi/openapi.json: %v", err)
	}
	paths, _ := doc["paths"].(map[string]any)

	type reqCase struct {
		method string
		path   string
		val    any
	}
	cases := []reqCase{
		{"put", "/payments/api/v1/sales/{transaction}/billet", GenerateBilletRequest{}},
		{"post", "/payments/api/v1/subscriptions/{subscriber_code}/cancel", CancelSubscriptionRequest{}},
		{"post", "/payments/api/v1/subscriptions/cancel", CancelSubscriptionsBatchRequest{}},
		{"post", "/payments/api/v1/subscriptions/{subscriber_code}/reactivate", ReactivateSubscriptionRequest{}},
		{"post", "/payments/api/v1/subscriptions/reactivate", ReactivateSubscriptionsBatchRequest{}},
		{"patch", "/payments/api/v1/subscriptions/{subscriber_code}", ChangeDueDayRequest{}},
		{"post", "/payments/api/v1/subscriptions/switch-plan", SwitchPlanRequest{}},
		{"post", "/payments/api/v1/installments/negotiate", NegotiateRequest{}},
		{"post", "/payments/api/v1/link", CreatePaymentLinkRequest{}},
		{"post", "/payments/api/v1/link/{payment_link_ucode}/offer", CreatePaymentLinkOfferRequest{}},
		{"post", "/payments/api/v1/link/{payment_link_ucode}/plan", CreatePaymentLinkPlanRequest{}},
		{"post", "/payments/api/v1/link/token/charge/value", chargeByValueWire{}},
		{"post", "/payments/api/v1/link/token/charge/offer", chargeByOfferWire{}},
		{"put", "/products/api/v1/product/configuration/{product_id}", ProductConfigurationRequest{}},
		{"post", "/products/api/v1/product/{product_id}/coupon", CreateCouponRequest{}},
		{"post", "/accounts/api/v1/info", AccountInfoGraphQLRequest{}},
		{"post", "/physicalproducts/api/v1/product", PhysicalProductV1Request{}},
		{"post", "/physicalproducts/api/v2/product", PhysicalProductV2Request{}},
		{"post", "/physicalproducts/api/v1/batch/product", PhysicalProductBatchRequest{}},
		{"post", "/physicalproducts/api/v1/batch/product", PhysicalProductBatchRequest{Products: []PhysicalProductV2Request{{}}}},
		{"put", "/physicalproducts/api/v1/product/{product_ucode}", PhysicalProductUpdateRequest{}},
		{"put", "/physicalproducts/api/v1/product/{product_ucode}/status", PhysicalProductStatusRequest{}},
		{"patch", "/physicalproducts/api/v1/product/{product_ucode}/variants", PhysicalProductVariantsRequest{}},
		{"post", "/physicalproducts/api/v1/credentials", partnerCredentialWire{}},
		{"put", "/physicalproducts/api/v1/credentials/{client_id}", partnerCredentialWire{}},
		{"post", "/physicalproducts/api/v1/webhook", PhysicalWebhookRequest{}},
		{"post", "/physicalproducts/api/v1/webhook", physicalWebhookWire{}},
		{"put", "/physicalproducts/api/v1/webhook/{webhook_id}", PhysicalWebhookRequest{}},
		{"put", "/physicalproducts/api/v1/webhook/{webhook_id}", physicalWebhookWire{}},
		{"post", "/physicalproducts/api/v1/shipments/status", ShipmentStatusRequest{}},
		{"post", "/physicalproducts/api/v1/shipments/tracking", ShipmentTrackingRequest{}},
	}

	for _, tc := range cases {
		item, _ := paths[tc.path].(map[string]any)
		op, _ := item[tc.method].(map[string]any)
		rb := resolveHotmartSchemaRef(doc, op["requestBody"], 0)
		content, _ := rb["content"].(map[string]any)
		media, _ := content["application/json"].(map[string]any)
		schema := resolveHotmartSchemaRef(doc, media["schema"], 0)

		raw, err := json.Marshal(tc.val)
		if err != nil {
			t.Fatalf("Marshal(%T): %v", tc.val, err)
		}
		var decoded any
		if err := json.Unmarshal(raw, &decoded); err != nil {
			t.Fatalf("Unmarshal(%T): %v", tc.val, err)
		}
		label := strings.ToUpper(tc.method) + " " + tc.path
		for _, problem := range checkRequiredArraysNonNull(doc, schema, decoded, label, 0) {
			t.Error(problem)
		}
	}

	// Verify marshaling never mutates caller slices.
	caller := PhysicalProductBatchRequest{}
	if _, err := json.Marshal(caller); err != nil {
		t.Fatalf("Marshal(PhysicalProductBatchRequest): %v", err)
	}
	if caller.Products != nil {
		t.Fatalf("Marshal mutated caller.Products: %+v", caller)
	}
	callerNeg := NegotiateRequest{}
	if _, err := json.Marshal(callerNeg); err != nil {
		t.Fatalf("Marshal(NegotiateRequest): %v", err)
	}
	if callerNeg.Recurrencies != nil {
		t.Fatalf("Marshal mutated callerNeg.Recurrencies: %+v", callerNeg)
	}
}

// checkRequiredArraysNonNull recursively verifies that no required array
// property in schema was marshaled as JSON null in val.
func checkRequiredArraysNonNull(doc, schema map[string]any, val any, path string, depth int) []string {
	if schema == nil || depth > 8 {
		return nil
	}
	var problems []string
	obj, ok := val.(map[string]any)
	if !ok {
		return nil
	}
	reqSet := make(map[string]bool)
	if reqList, ok := schema["required"].([]any); ok {
		for _, r := range reqList {
			if s, ok := r.(string); ok {
				reqSet[s] = true
			}
		}
	}
	props, _ := schema["properties"].(map[string]any)
	for name, rawProp := range props {
		propSchema := resolveHotmartSchemaRef(doc, rawProp, 0)
		if propSchema == nil {
			continue
		}
		v, present := obj[name]
		if propSchema["type"] == "array" {
			if reqSet[name] && present && v == nil {
				problems = append(problems, fmt.Sprintf("%s.%s: required array marshaled as null (must be [] or omitted)", path, name))
			}
			if arr, ok := v.([]any); ok {
				itemSchema := resolveHotmartSchemaRef(doc, propSchema["items"], 0)
				for idx, elem := range arr {
					problems = append(problems, checkRequiredArraysNonNull(doc, itemSchema, elem, fmt.Sprintf("%s.%s[%d]", path, name, idx), depth+1)...)
				}
			}
		} else if present && v != nil {
			problems = append(problems, checkRequiredArraysNonNull(doc, propSchema, v, path+"."+name, depth+1)...)
		}
	}
	return problems
}

// resolveHotmartSchemaRef resolves local JSON pointer $ref links inside doc.
func resolveHotmartSchemaRef(doc map[string]any, raw any, depth int) map[string]any {
	if depth > 8 {
		return nil
	}
	obj, ok := raw.(map[string]any)
	if !ok {
		return nil
	}
	ref, _ := obj["$ref"].(string)
	if !strings.HasPrefix(ref, "#/") {
		return obj
	}
	var cur any = doc
	for _, part := range strings.Split(ref[2:], "/") {
		m, ok := cur.(map[string]any)
		if !ok {
			return nil
		}
		cur = m[part]
	}
	return resolveHotmartSchemaRef(doc, cur, depth+1)
}

// TestBatchMethodsRejectEmptyInput proves that every batch method returns a
// clear error before sending any HTTP request when given an empty batch.
func TestBatchMethodsRejectEmptyInput(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("unexpected HTTP request for empty batch: %s %s", r.Method, r.URL.Path)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	c, err := NewClient(WithBaseURL(srv.URL), WithRetry(NoRetry()))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	ctx := t.Context()

	if _, _, err := c.Subscriptions.CancelBatch(ctx, CancelSubscriptionsBatchRequest{}); err == nil {
		t.Error("Subscriptions.CancelBatch(empty) = nil, want error")
	}
	charge := false
	if _, _, err := c.Subscriptions.ReactivateBatch(ctx, ReactivateSubscriptionsBatchRequest{Charge: &charge}); err == nil {
		t.Error("Subscriptions.ReactivateBatch(empty) = nil, want error")
	}
	if _, _, err := c.PhysicalProducts.CreateBatch(ctx, PhysicalProductBatchRequest{}); err == nil {
		t.Error("PhysicalProducts.CreateBatch(empty) = nil, want error")
	}
	// CreateV2 rejects both nil and explicit empty variants slices.
	if _, _, err := c.PhysicalProducts.CreateV2(ctx, PhysicalProductV2Request{Name: "Book"}); err == nil || !strings.Contains(err.Error(), "variants must not be empty") {
		t.Errorf("PhysicalProducts.CreateV2(nil variants) = %v, want 'variants must not be empty'", err)
	}
	if _, _, err := c.PhysicalProducts.CreateV2(ctx, PhysicalProductV2Request{Name: "Book", Variants: []PhysicalProductVariant{}}); err == nil || !strings.Contains(err.Error(), "variants must not be empty") {
		t.Errorf("PhysicalProducts.CreateV2(empty variants) = %v, want 'variants must not be empty'", err)
	}
}

// TestUpdateMethodsRequireExplicitEmptySlice proves that update endpoints
// accepting required lists (product variants and webhook events) reject nil
// slices before sending any HTTP request and send [] only when the caller
// passes an explicit empty slice.
func TestUpdateMethodsRequireExplicitEmptySlice(t *testing.T) {
	t.Parallel()

	var bodies []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		bodies = append(bodies, string(b))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{}`))
	}))
	defer srv.Close()

	c, err := NewClient(WithBaseURL(srv.URL), WithRetry(NoRetry()))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	ctx := t.Context()

	// Nil slices must be rejected before any HTTP call.
	if _, _, err := c.PhysicalProducts.UpdateVariants(ctx, "pp-1", PhysicalProductVariantsRequest{}); err == nil {
		t.Error("PhysicalProducts.UpdateVariants(nil) = nil, want error")
	}
	if _, _, err := c.PhysicalProducts.UpdateWebhook(ctx, "wh-1", PhysicalWebhookRequest{URL: "https://example.com/hook"}); err == nil {
		t.Error("PhysicalProducts.UpdateWebhook(nil) = nil, want error")
	}
	if len(bodies) != 0 {
		t.Fatalf("expected 0 HTTP calls for nil slices, got %d", len(bodies))
	}

	// Explicit empty slices must be sent as [].
	if _, _, err := c.PhysicalProducts.UpdateVariants(ctx, "pp-1", PhysicalProductVariantsRequest{
		Variants: []PhysicalProductVariant{},
	}); err != nil {
		t.Fatalf("PhysicalProducts.UpdateVariants(explicit empty): %v", err)
	}
	if _, _, err := c.PhysicalProducts.UpdateWebhook(ctx, "wh-1", PhysicalWebhookRequest{
		URL:    "https://example.com/hook",
		Events: []string{},
	}); err != nil {
		t.Fatalf("PhysicalProducts.UpdateWebhook(explicit empty): %v", err)
	}

	if len(bodies) != 2 {
		t.Fatalf("got %d requests, want 2", len(bodies))
	}
	if !strings.Contains(bodies[0], `"variants":[]`) {
		t.Errorf("UpdateVariants body = %s, want %q", bodies[0], `"variants":[]`)
	}
	if !strings.Contains(bodies[1], `"events":[]`) {
		t.Errorf("UpdateWebhook body = %s, want %q", bodies[1], `"events":[]`)
	}
}
