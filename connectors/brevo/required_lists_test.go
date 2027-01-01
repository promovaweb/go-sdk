package brevo_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	brevo "github.com/promovaweb/go-sdk/connectors/brevo"
)

// TestRequestZeroValuesNeverMarshalRequiredListsAsNull proves by reflection
// against openapi/openapi.json that marshaling the zero value of every request
// struct (including nested item structs) never emits JSON null for any
// required array property and never mutates the caller's slices.
func TestRequestZeroValuesNeverMarshalRequiredListsAsNull(t *testing.T) {
	t.Parallel()

	data, err := os.ReadFile(filepath.Join("openapi", "openapi.json"))
	if err != nil {
		t.Fatalf("read openapi/openapi.json: %v", err)
	}
	var root map[string]any
	if err := json.Unmarshal(data, &root); err != nil {
		t.Fatalf("parse openapi/openapi.json: %v", err)
	}
	pathsObj, _ := root["paths"].(map[string]any)

	checkBody := func(method, path string, val any) {
		t.Helper()
		item, _ := pathsObj[path].(map[string]any)
		op, _ := item[method].(map[string]any)
		rb := resolveSchemaRef(root, op["requestBody"], 0)
		content, _ := rb["content"].(map[string]any)
		media, _ := content["application/json"].(map[string]any)
		schema := resolveSchemaRef(root, media["schema"], 0)

		raw, err := json.Marshal(val)
		if err != nil {
			t.Fatalf("Marshal(%T): %v", val, err)
		}
		var decoded any
		if err := json.Unmarshal(raw, &decoded); err != nil {
			t.Fatalf("Unmarshal(%T): %v", val, err)
		}
		label := strings.ToUpper(method) + " " + path
		for _, problem := range checkRequiredArraysNonNull(root, schema, decoded, label, 0) {
			t.Error(problem)
		}
	}

	// Check zero values of every request body type declared in the contract.
	for _, b := range brevoOperationBindings() {
		if b.bodyType == nil || b.isMultipart {
			continue
		}
		zeroVal := reflect.New(b.bodyType).Elem().Interface()
		checkBody(b.method, b.path, zeroVal)
	}

	// Check nested item and optional sub-object structs containing required arrays.
	nestedCases := []struct {
		method string
		path   string
		val    any
	}{
		{"post", "/organization/roles", brevo.CustomRoleParams{Privileges: []brevo.CustomRoleParamsPrivilegeItem{{}}}},
		{"put", "/organization/roles/{roleId}", brevo.CustomRoleParams{Privileges: []brevo.CustomRoleParamsPrivilegeItem{{}}}},
		{"post", "/objects/{object_type}/batch/upsert", brevo.CustomObjectUpsertBatchParams{
			Records: []brevo.CustomObjectUpsertBatchParamsRecordItem{
				{Associations: []brevo.CustomObjectUpsertBatchItemAssociationItem{{}}},
			},
		}},
		{"post", "/orders/status/batch", brevo.EcommerceCreateOrdersBatchParams{
			Orders: []brevo.OrderParams{{}},
		}},
		{"post", "/smsCampaigns", brevo.SMSCampaignCreateParams{
			Recipients: &brevo.SMSCampaignCreateParamsRecipients{},
		}},
		{"put", "/smsCampaigns/{campaignId}", brevo.SMSCampaignUpdateParams{
			Recipients: &brevo.SMSCampaignUpdateParamsRecipients{},
		}},
		{"post", "/crm/tasks", brevo.CreateTaskParams{
			Reminder: &brevo.TaskReminderParams{},
		}},
		{"patch", "/crm/tasks/{id}", brevo.UpdateTaskParams{
			Reminder: &brevo.TaskReminderParams{},
		}},
		{"post", "/smtp/email", brevo.SendEmailParams{
			MessageVersions: []brevo.SendEmailParamsMessageVersionItem{{}},
		}},
	}
	for _, tc := range nestedCases {
		checkBody(tc.method, tc.path, tc.val)
	}

	// Verify marshaling never mutates the caller's nil slices.
	caller := brevo.AutomationCreateWorkflowParams{}
	if _, err := json.Marshal(caller); err != nil {
		t.Fatalf("Marshal(AutomationCreateWorkflowParams): %v", err)
	}
	if caller.Triggers != nil || caller.Steps != nil {
		t.Fatalf("Marshal mutated caller slices: %+v", caller)
	}

	callerOrder := brevo.OrderParams{}
	if _, err := json.Marshal(callerOrder); err != nil {
		t.Fatalf("Marshal(OrderParams): %v", err)
	}
	if callerOrder.Products != nil {
		t.Fatalf("Marshal mutated OrderParams.Products: %+v", callerOrder)
	}
}

// checkRequiredArraysNonNull recursively verifies that no required array
// property in schema was marshaled as JSON null in val.
func checkRequiredArraysNonNull(root, schema map[string]any, val any, path string, depth int) []string {
	if schema == nil || depth > 8 {
		return nil
	}
	var problems []string
	for _, kw := range []string{"allOf", "oneOf", "anyOf"} {
		if subs, ok := schema[kw].([]any); ok {
			for _, sub := range subs {
				subSchema := resolveSchemaRef(root, sub, 0)
				problems = append(problems, checkRequiredArraysNonNull(root, subSchema, val, path, depth+1)...)
			}
		}
	}
	obj, ok := val.(map[string]any)
	if !ok {
		return problems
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
		propSchema := resolveSchemaRef(root, rawProp, 0)
		if propSchema == nil {
			continue
		}
		v, present := obj[name]
		if propSchema["type"] == "array" {
			if reqSet[name] && present && v == nil {
				problems = append(problems, fmt.Sprintf("%s.%s: required array marshaled as null (must be [] or omitted)", path, name))
			}
			if arr, ok := v.([]any); ok {
				itemSchema := resolveSchemaRef(root, propSchema["items"], 0)
				for idx, elem := range arr {
					problems = append(problems, checkRequiredArraysNonNull(root, itemSchema, elem, fmt.Sprintf("%s.%s[%d]", path, name, idx), depth+1)...)
				}
			}
		} else if present && v != nil {
			problems = append(problems, checkRequiredArraysNonNull(root, propSchema, v, path+"."+name, depth+1)...)
		}
	}
	return problems
}

// TestBatchMethodsRejectEmptyInput proves that every batch operation rejects
// empty batch inputs with a clear error before issuing any HTTP request.
func TestBatchMethodsRejectEmptyInput(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("unexpected HTTP request for empty batch: %s %s", r.Method, r.URL.Path)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	c, err := brevo.NewClient(brevo.WithBaseURL(srv.URL+"/v3"), brevo.WithRetry(brevo.NoRetry()))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	ctx := t.Context()

	if _, err := c.Contacts.UpdateBatch(ctx, brevo.BatchUpdateContactsParams{}); err == nil {
		t.Error("Contacts.UpdateBatch(empty) = nil, want error")
	}
	if _, _, err := c.CustomObjects.UpsertBatch(ctx, "cars", brevo.CustomObjectUpsertBatchParams{}); err == nil {
		t.Error("CustomObjects.UpsertBatch(empty) = nil, want error")
	}
	if _, _, err := c.CustomObjects.DeleteBatch(ctx, "cars", brevo.CustomObjectDeleteBatchParams{}); err == nil {
		t.Error("CustomObjects.DeleteBatch(nil identifiers) = nil, want error")
	}
	if _, _, err := c.CustomObjects.DeleteBatch(ctx, "cars", brevo.CustomObjectDeleteBatchParams{
		Identifiers: &brevo.CustomObjectDeleteBatchParamsIdentifiers{},
	}); err == nil {
		t.Error("CustomObjects.DeleteBatch(empty identifiers) = nil, want error")
	}
	if _, _, err := c.Ecommerce.UpsertCategoriesBatch(ctx, brevo.EcommerceUpsertCategoriesBatchParams{}); err == nil {
		t.Error("Ecommerce.UpsertCategoriesBatch(empty) = nil, want error")
	}
	if _, _, err := c.Ecommerce.CreateOrdersBatch(ctx, brevo.EcommerceCreateOrdersBatchParams{}); err == nil {
		t.Error("Ecommerce.CreateOrdersBatch(empty) = nil, want error")
	}
	if _, _, err := c.Ecommerce.UpsertProductsBatch(ctx, brevo.EcommerceUpsertProductsBatchParams{}); err == nil {
		t.Error("Ecommerce.UpsertProductsBatch(empty) = nil, want error")
	}
	if _, err := c.Ecommerce.UpsertWishlistsBatch(ctx, brevo.EcommerceUpsertWishlistsBatchParams{}); err == nil {
		t.Error("Ecommerce.UpsertWishlistsBatch(empty) = nil, want error")
	}
	if _, _, err := c.Events.TrackBatch(ctx, brevo.TrackEventsBatchParams{}); err == nil {
		t.Error("Events.TrackBatch(empty) = nil, want error")
	}
}

// TestDestructiveListUpdatesRequireExplicitSlice proves that update endpoints
// where an empty list clears existing permissions, tier order, access
// conditions, or rewards reject nil slices before sending any request, while
// accepting an explicit empty slice and marshaling it as [].
func TestDestructiveListUpdatesRequireExplicitSlice(t *testing.T) {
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

	c, err := brevo.NewClient(brevo.WithBaseURL(srv.URL+"/v3"), brevo.WithRetry(brevo.NoRetry()))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	ctx := t.Context()

	// Nil slices must be rejected before any HTTP call.
	if _, err := c.MasterAccount.UnlinkGroupSubAccounts(ctx, "grp-1", brevo.CorporateUnlinkGroupSubAccountsParams{}); err == nil {
		t.Error("MasterAccount.UnlinkGroupSubAccounts(nil subAccountIds) = nil, want error")
	}
	if _, err := c.MasterAccount.DissociateSubAccountIP(ctx, brevo.DissociateSubAccountIPParams{IP: "1.2.3.4"}); err == nil {
		t.Error("MasterAccount.DissociateSubAccountIP(nil ids) = nil, want error")
	}
	if _, err := c.MasterAccount.UpdateUserPermissions(ctx, "admin@example.com", brevo.CorporateUpdateUserPermissionsParams{}); err == nil {
		t.Error("MasterAccount.UpdateUserPermissions(nil privileges) = nil, want error")
	}
	if _, err := c.Users.UpdateCustomRole(ctx, "role-1", brevo.CustomRoleParams{
		Name:       "ops",
		Privileges: []brevo.CustomRoleParamsPrivilegeItem{{Feature: "email_campaigns"}},
	}); err == nil {
		t.Error("Users.UpdateCustomRole(nil permissions) = nil, want error")
	}
	if _, _, err := c.Tier.UpdateGroup(ctx, "p1", "g1", brevo.TierUpdateGroupParams{Name: "gold"}); err == nil {
		t.Error("Tier.UpdateGroup(nil tierOrder) = nil, want error")
	}
	if _, _, err := c.Tier.Update(ctx, "p1", "t1", brevo.TierUpdateParams{
		Name:        "silver",
		TierRewards: []brevo.TierUpdateParamsTierRewardItem{},
	}); err == nil {
		t.Error("Tier.Update(nil accessConditions) = nil, want error")
	}
	if _, _, err := c.Tier.Update(ctx, "p1", "t1", brevo.TierUpdateParams{
		Name:             "silver",
		AccessConditions: []brevo.TierUpdateParamsAccessConditionItem{},
	}); err == nil {
		t.Error("Tier.Update(nil tierRewards) = nil, want error")
	}
	if _, _, err := c.Automation.UpdateWorkflow(ctx, 1, brevo.UpdateWorkflowParams{
		Name:  "wf",
		Steps: []brevo.UpdateWorkflowParamsStepItem{},
	}); err == nil {
		t.Error("Automation.UpdateWorkflow(nil triggers) = nil, want error")
	}
	if _, _, err := c.Automation.UpdateWorkflow(ctx, 1, brevo.UpdateWorkflowParams{
		Name:     "wf",
		Triggers: []brevo.UpdateWorkflowParamsTriggerItem{},
	}); err == nil {
		t.Error("Automation.UpdateWorkflow(nil steps) = nil, want error")
	}
	if _, err := c.SMSCampaigns.Update(ctx, 1, brevo.SMSCampaignUpdateParams{
		Recipients: &brevo.SMSCampaignUpdateParamsRecipients{},
	}); err == nil {
		t.Error("SMSCampaigns.Update(nil listIds) = nil, want error")
	}
	if _, err := c.Tasks.Update(ctx, "task-1", brevo.UpdateTaskParams{
		Reminder: &brevo.TaskReminderParams{Unit: "minutes", Value: 10},
	}); err == nil {
		t.Error("Tasks.Update(nil reminder.types) = nil, want error")
	}
	if len(bodies) != 0 {
		t.Fatalf("expected 0 HTTP calls for nil slices, got %d", len(bodies))
	}

	// Explicit empty slices must be sent as [].
	if _, err := c.MasterAccount.UnlinkGroupSubAccounts(ctx, "grp-1", brevo.CorporateUnlinkGroupSubAccountsParams{
		SubAccountIDs: []int64{},
	}); err != nil {
		t.Fatalf("MasterAccount.UnlinkGroupSubAccounts(explicit empty): %v", err)
	}
	if _, err := c.MasterAccount.DissociateSubAccountIP(ctx, brevo.DissociateSubAccountIPParams{
		IP:  "1.2.3.4",
		IDs: []int64{},
	}); err != nil {
		t.Fatalf("MasterAccount.DissociateSubAccountIP(explicit empty): %v", err)
	}
	if _, err := c.MasterAccount.UpdateUserPermissions(ctx, "admin@example.com", brevo.CorporateUpdateUserPermissionsParams{
		Privileges: []brevo.CorporateUpdateUserParamsPrivilegeItem{},
	}); err != nil {
		t.Fatalf("MasterAccount.UpdateUserPermissions(explicit empty): %v", err)
	}
	if _, err := c.Users.UpdateCustomRole(ctx, "role-1", brevo.CustomRoleParams{
		Name:       "ops",
		Privileges: []brevo.CustomRoleParamsPrivilegeItem{{Feature: "email_campaigns", Permissions: []string{}}},
	}); err != nil {
		t.Fatalf("Users.UpdateCustomRole(explicit empty): %v", err)
	}
	if _, _, err := c.Tier.UpdateGroup(ctx, "p1", "g1", brevo.TierUpdateGroupParams{
		Name:      "gold",
		TierOrder: []string{},
	}); err != nil {
		t.Fatalf("Tier.UpdateGroup(explicit empty): %v", err)
	}
	if _, _, err := c.Tier.Update(ctx, "p1", "t1", brevo.TierUpdateParams{
		Name:             "silver",
		AccessConditions: []brevo.TierUpdateParamsAccessConditionItem{},
		TierRewards:      []brevo.TierUpdateParamsTierRewardItem{},
	}); err != nil {
		t.Fatalf("Tier.Update(explicit empty): %v", err)
	}
	if _, _, err := c.Automation.UpdateWorkflow(ctx, 1, brevo.UpdateWorkflowParams{
		Name:     "wf",
		Triggers: []brevo.UpdateWorkflowParamsTriggerItem{},
		Steps:    []brevo.UpdateWorkflowParamsStepItem{},
	}); err != nil {
		t.Fatalf("Automation.UpdateWorkflow(explicit empty): %v", err)
	}
	if _, err := c.SMSCampaigns.Update(ctx, 1, brevo.SMSCampaignUpdateParams{
		Recipients: &brevo.SMSCampaignUpdateParamsRecipients{ListIDs: []int64{}},
	}); err != nil {
		t.Fatalf("SMSCampaigns.Update(explicit empty): %v", err)
	}
	if _, err := c.Tasks.Update(ctx, "task-1", brevo.UpdateTaskParams{
		Reminder: &brevo.TaskReminderParams{Types: []string{}, Unit: "minutes", Value: 10},
	}); err != nil {
		t.Fatalf("Tasks.Update(explicit empty): %v", err)
	}

	wantSubstrings := []string{
		`"subAccountIds":[]`,
		`"ids":[]`,
		`"privileges":[]`,
		`"permissions":[]`,
		`"tierOrder":[]`,
		`"accessConditions":[]`,
		`"triggers":[]`,
		`"listIds":[]`,
		`"types":[]`,
	}
	if len(bodies) != len(wantSubstrings) {
		t.Fatalf("got %d requests, want %d", len(bodies), len(wantSubstrings))
	}
	for i, want := range wantSubstrings {
		if !strings.Contains(bodies[i], want) {
			t.Errorf("request %d body = %s, want substring %s", i, bodies[i], want)
		}
	}
	if !strings.Contains(bodies[5], `"tierRewards":[]`) {
		t.Errorf("request 5 body = %s, want substring %q", bodies[5], `"tierRewards":[]`)
	}
	if !strings.Contains(bodies[6], `"steps":[]`) {
		t.Errorf("request 6 body = %s, want substring %q", bodies[6], `"steps":[]`)
	}
}
