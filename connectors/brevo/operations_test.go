package brevo_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	brevo "github.com/promovaweb/go-sdk/connectors/brevo"
)

// TestAllOperationsContract exercises all 326 Brevo API v3 operations against a
// local fake server, verifying HTTP methods, paths, query encoding, api-key and
// partner-key routing, 2xx response decoding, error handling, and invalid path
// parameter validation.
func TestAllOperationsContract(t *testing.T) {
	t.Parallel()

	var failMode bool
	var lastMethod, lastPath string
	var lastPartnerKey string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		lastMethod = r.Method
		lastPath = r.URL.Path
		lastPartnerKey = r.Header.Get("partner-key")

		if r.Header.Get("api-key") != "xkeysib-contract-test" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"code":"unauthorized","message":"invalid key"}`))
			return
		}
		if failMode {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"code":"invalid_parameter","message":"forced error"}`))
			return
		}
		if strings.HasPrefix(r.URL.Path, "/v3/inbound/attachments/") {
			w.Header().Set("Content-Type", "application/octet-stream")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("attachment-bytes"))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		// Return JSON array for all top-level array endpoints.
		switch r.URL.Path {
		case "/v3/corporate/groups",
			"/v3/corporate/ip",
			"/v3/crm/attributes/companies",
			"/v3/crm/attributes/deals",
			"/v3/crm/files",
			"/v3/crm/notes",
			"/v3/crm/pipeline/details/all",
			"/v3/crm/tasktypes":
			if r.Method == http.MethodGet {
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte("[]"))
				return
			}
		}
		if strings.HasPrefix(r.URL.Path, "/v3/crm/pipeline/details/") && r.Method == http.MethodGet {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("[]"))
			return
		}
		if strings.HasPrefix(r.URL.Path, "/v3/loyalty/tier/programs/") && r.Method == http.MethodDelete {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`"deleted"`))
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("{}"))
	}))
	defer srv.Close()

	client, err := brevo.NewClient(
		brevo.WithBaseURL(srv.URL+"/v3"),
		brevo.WithAPIKey(brevo.NewSecret("xkeysib-contract-test")),
		brevo.WithPartnerKey(brevo.NewSecret("xkeysib-partner-test")),
		brevo.WithRetry(brevo.NoRetry()),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	ctx := context.Background()
	intVal := int64(10)
	boolVal := true
	_ = intVal
	_ = boolVal

	// GET /account
	{
		failMode = false
		if _, _, err := client.Account.Get(ctx); err != nil {
			t.Fatalf("Account.Get failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Account.Get: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Account.Get: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Account.Get(ctx); err == nil {
			t.Fatalf("Account.Get: expected error in failMode")
		}
		failMode = false
	}
	// PUT /branding/account/website
	{
		failMode = false
		if _, _, err := client.Branding.UpdateWebsite(ctx, brevo.UpdateBrandWebsiteParams{}); err != nil {
			t.Fatalf("Branding.UpdateWebsite failed: %v", err)
		}
		if lastMethod != "PUT" {
			t.Fatalf("Branding.UpdateWebsite: method=%s want %s", lastMethod, "PUT")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Branding.UpdateWebsite: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Branding.UpdateWebsite(ctx, brevo.UpdateBrandWebsiteParams{}); err == nil {
			t.Fatalf("Branding.UpdateWebsite: expected error in failMode")
		}
		failMode = false
	}
	// GET /branding/brand
	{
		failMode = false
		if _, _, err := client.Branding.Get(ctx); err != nil {
			t.Fatalf("Branding.Get failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Branding.Get: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Branding.Get: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Branding.Get(ctx); err == nil {
			t.Fatalf("Branding.Get: expected error in failMode")
		}
		failMode = false
	}
	// POST /branding/brand
	{
		failMode = false
		if _, _, err := client.Branding.Update(ctx, brevo.BrandingUpdateParams{}); err != nil {
			t.Fatalf("Branding.Update failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("Branding.Update: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Branding.Update: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Branding.Update(ctx, brevo.BrandingUpdateParams{}); err == nil {
			t.Fatalf("Branding.Update: expected error in failMode")
		}
		failMode = false
	}
	// POST /branding/brand-fetch
	{
		failMode = false
		if _, _, err := client.Branding.FetchFromWebsite(ctx, brevo.FetchBrandParams{}); err != nil {
			t.Fatalf("Branding.FetchFromWebsite failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("Branding.FetchFromWebsite: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Branding.FetchFromWebsite: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Branding.FetchFromWebsite(ctx, brevo.FetchBrandParams{}); err == nil {
			t.Fatalf("Branding.FetchFromWebsite: expected error in failMode")
		}
		failMode = false
	}
	// GET /branding/social-icons
	{
		failMode = false
		if _, _, err := client.Branding.ListSocialIcons(ctx); err != nil {
			t.Fatalf("Branding.ListSocialIcons failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Branding.ListSocialIcons: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Branding.ListSocialIcons: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Branding.ListSocialIcons(ctx); err == nil {
			t.Fatalf("Branding.ListSocialIcons: expected error in failMode")
		}
		failMode = false
	}
	// POST /branding/social-icons
	{
		failMode = false
		if _, _, err := client.Branding.UpsertSocialIcon(ctx, brevo.BrandingUpsertSocialIconParams{}); err != nil {
			t.Fatalf("Branding.UpsertSocialIcon failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("Branding.UpsertSocialIcon: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Branding.UpsertSocialIcon: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Branding.UpsertSocialIcon(ctx, brevo.BrandingUpsertSocialIconParams{}); err == nil {
			t.Fatalf("Branding.UpsertSocialIcon: expected error in failMode")
		}
		failMode = false
	}
	// POST /corporate/group
	{
		failMode = false
		if _, _, err := client.MasterAccount.CreateGroup(ctx, brevo.CreateCorporateGroupParams{}); err != nil {
			t.Fatalf("MasterAccount.CreateGroup failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("MasterAccount.CreateGroup: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "xkeysib-partner-test" {
			t.Fatalf("MasterAccount.CreateGroup: expected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.MasterAccount.CreateGroup(ctx, brevo.CreateCorporateGroupParams{}); err == nil {
			t.Fatalf("MasterAccount.CreateGroup: expected error in failMode")
		}
		failMode = false
	}
	// PUT /corporate/group/unlink/{groupId}/subAccounts
	{
		failMode = false
		if _, err := client.MasterAccount.UnlinkGroupSubAccounts(ctx, "sample-id", brevo.CorporateUnlinkGroupSubAccountsParams{SubAccountIDs: []int64{}}); err != nil {
			t.Fatalf("MasterAccount.UnlinkGroupSubAccounts failed: %v", err)
		}
		if lastMethod != "PUT" {
			t.Fatalf("MasterAccount.UnlinkGroupSubAccounts: method=%s want %s", lastMethod, "PUT")
		}
		if lastPartnerKey != "xkeysib-partner-test" {
			t.Fatalf("MasterAccount.UnlinkGroupSubAccounts: expected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.MasterAccount.UnlinkGroupSubAccounts(ctx, "sample-id", brevo.CorporateUnlinkGroupSubAccountsParams{SubAccountIDs: []int64{}}); err == nil {
			t.Fatalf("MasterAccount.UnlinkGroupSubAccounts: expected error in failMode")
		}
		failMode = false
		if _, err := client.MasterAccount.UnlinkGroupSubAccounts(ctx, "", brevo.CorporateUnlinkGroupSubAccountsParams{}); err == nil {
			t.Fatalf("MasterAccount.UnlinkGroupSubAccounts: expected error for invalid path param")
		}
	}
	// GET /corporate/group/{id}
	{
		failMode = false
		if _, _, err := client.MasterAccount.GetGroup(ctx, "sample-id"); err != nil {
			t.Fatalf("MasterAccount.GetGroup failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("MasterAccount.GetGroup: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "xkeysib-partner-test" {
			t.Fatalf("MasterAccount.GetGroup: expected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.MasterAccount.GetGroup(ctx, "sample-id"); err == nil {
			t.Fatalf("MasterAccount.GetGroup: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.MasterAccount.GetGroup(ctx, ""); err == nil {
			t.Fatalf("MasterAccount.GetGroup: expected error for invalid path param")
		}
	}
	// PUT /corporate/group/{id}
	{
		failMode = false
		if _, err := client.MasterAccount.UpdateGroup(ctx, "sample-id", brevo.UpdateCorporateGroupParams{}); err != nil {
			t.Fatalf("MasterAccount.UpdateGroup failed: %v", err)
		}
		if lastMethod != "PUT" {
			t.Fatalf("MasterAccount.UpdateGroup: method=%s want %s", lastMethod, "PUT")
		}
		if lastPartnerKey != "xkeysib-partner-test" {
			t.Fatalf("MasterAccount.UpdateGroup: expected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.MasterAccount.UpdateGroup(ctx, "sample-id", brevo.UpdateCorporateGroupParams{}); err == nil {
			t.Fatalf("MasterAccount.UpdateGroup: expected error in failMode")
		}
		failMode = false
		if _, err := client.MasterAccount.UpdateGroup(ctx, "", brevo.UpdateCorporateGroupParams{}); err == nil {
			t.Fatalf("MasterAccount.UpdateGroup: expected error for invalid path param")
		}
	}
	// DELETE /corporate/group/{id}
	{
		failMode = false
		if _, err := client.MasterAccount.DeleteGroup(ctx, "sample-id"); err != nil {
			t.Fatalf("MasterAccount.DeleteGroup failed: %v", err)
		}
		if lastMethod != "DELETE" {
			t.Fatalf("MasterAccount.DeleteGroup: method=%s want %s", lastMethod, "DELETE")
		}
		if lastPartnerKey != "xkeysib-partner-test" {
			t.Fatalf("MasterAccount.DeleteGroup: expected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.MasterAccount.DeleteGroup(ctx, "sample-id"); err == nil {
			t.Fatalf("MasterAccount.DeleteGroup: expected error in failMode")
		}
		failMode = false
		if _, err := client.MasterAccount.DeleteGroup(ctx, ""); err == nil {
			t.Fatalf("MasterAccount.DeleteGroup: expected error for invalid path param")
		}
	}
	// GET /corporate/groups
	{
		failMode = false
		if _, _, err := client.MasterAccount.ListGroups(ctx); err != nil {
			t.Fatalf("MasterAccount.ListGroups failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("MasterAccount.ListGroups: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "xkeysib-partner-test" {
			t.Fatalf("MasterAccount.ListGroups: expected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.MasterAccount.ListGroups(ctx); err == nil {
			t.Fatalf("MasterAccount.ListGroups: expected error in failMode")
		}
		failMode = false
	}
	// GET /corporate/invited/users
	{
		failMode = false
		if _, _, err := client.MasterAccount.ListInvitedUsers(ctx, &brevo.CorporateListInvitedUsersOptions{Type: "val", Offset: &intVal, Limit: &intVal}); err != nil {
			t.Fatalf("MasterAccount.ListInvitedUsers failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("MasterAccount.ListInvitedUsers: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "xkeysib-partner-test" {
			t.Fatalf("MasterAccount.ListInvitedUsers: expected partner-key header on %s", lastPath)
		}
		if _, _, err := client.MasterAccount.ListInvitedUsers(ctx, nil); err != nil {
			t.Fatalf("MasterAccount.ListInvitedUsers (nil opts) failed: %v", err)
		}
		failMode = true
		if _, _, err := client.MasterAccount.ListInvitedUsers(ctx, &brevo.CorporateListInvitedUsersOptions{Type: "val", Offset: &intVal, Limit: &intVal}); err == nil {
			t.Fatalf("MasterAccount.ListInvitedUsers: expected error in failMode")
		}
		failMode = false
	}
	// GET /corporate/ip
	{
		failMode = false
		if _, _, err := client.MasterAccount.ListIPs(ctx); err != nil {
			t.Fatalf("MasterAccount.ListIPs failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("MasterAccount.ListIPs: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "xkeysib-partner-test" {
			t.Fatalf("MasterAccount.ListIPs: expected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.MasterAccount.ListIPs(ctx); err == nil {
			t.Fatalf("MasterAccount.ListIPs: expected error in failMode")
		}
		failMode = false
	}
	// GET /corporate/masterAccount
	{
		failMode = false
		if _, _, err := client.MasterAccount.Get(ctx); err != nil {
			t.Fatalf("MasterAccount.Get failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("MasterAccount.Get: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "xkeysib-partner-test" {
			t.Fatalf("MasterAccount.Get: expected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.MasterAccount.Get(ctx); err == nil {
			t.Fatalf("MasterAccount.Get: expected error in failMode")
		}
		failMode = false
	}
	// POST /corporate/ssoToken
	{
		failMode = false
		if _, _, err := client.MasterAccount.CreateSSOToken(ctx, brevo.CorporateCreateSSOTokenParams{}); err != nil {
			t.Fatalf("MasterAccount.CreateSSOToken failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("MasterAccount.CreateSSOToken: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "xkeysib-partner-test" {
			t.Fatalf("MasterAccount.CreateSSOToken: expected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.MasterAccount.CreateSSOToken(ctx, brevo.CorporateCreateSSOTokenParams{}); err == nil {
			t.Fatalf("MasterAccount.CreateSSOToken: expected error in failMode")
		}
		failMode = false
	}
	// GET /corporate/subAccount
	{
		failMode = false
		if _, _, err := client.MasterAccount.ListSubAccounts(ctx, &brevo.CorporateListSubAccountsOptions{Offset: &intVal, Limit: &intVal}); err != nil {
			t.Fatalf("MasterAccount.ListSubAccounts failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("MasterAccount.ListSubAccounts: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "xkeysib-partner-test" {
			t.Fatalf("MasterAccount.ListSubAccounts: expected partner-key header on %s", lastPath)
		}
		if _, _, err := client.MasterAccount.ListSubAccounts(ctx, nil); err != nil {
			t.Fatalf("MasterAccount.ListSubAccounts (nil opts) failed: %v", err)
		}
		failMode = true
		if _, _, err := client.MasterAccount.ListSubAccounts(ctx, &brevo.CorporateListSubAccountsOptions{Offset: &intVal, Limit: &intVal}); err == nil {
			t.Fatalf("MasterAccount.ListSubAccounts: expected error in failMode")
		}
		failMode = false
	}
	// POST /corporate/subAccount
	{
		failMode = false
		if _, _, err := client.MasterAccount.CreateSubAccount(ctx, brevo.CorporateCreateSubAccountParams{}); err != nil {
			t.Fatalf("MasterAccount.CreateSubAccount failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("MasterAccount.CreateSubAccount: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "xkeysib-partner-test" {
			t.Fatalf("MasterAccount.CreateSubAccount: expected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.MasterAccount.CreateSubAccount(ctx, brevo.CorporateCreateSubAccountParams{}); err == nil {
			t.Fatalf("MasterAccount.CreateSubAccount: expected error in failMode")
		}
		failMode = false
	}
	// POST /corporate/subAccount/ip/associate
	{
		failMode = false
		if _, _, err := client.MasterAccount.AssociateSubAccountIP(ctx, brevo.AssociateSubAccountIPParams{}); err != nil {
			t.Fatalf("MasterAccount.AssociateSubAccountIP failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("MasterAccount.AssociateSubAccountIP: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "xkeysib-partner-test" {
			t.Fatalf("MasterAccount.AssociateSubAccountIP: expected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.MasterAccount.AssociateSubAccountIP(ctx, brevo.AssociateSubAccountIPParams{}); err == nil {
			t.Fatalf("MasterAccount.AssociateSubAccountIP: expected error in failMode")
		}
		failMode = false
	}
	// PUT /corporate/subAccount/ip/dissociate
	{
		failMode = false
		if _, err := client.MasterAccount.DissociateSubAccountIP(ctx, brevo.DissociateSubAccountIPParams{IDs: []int64{}}); err != nil {
			t.Fatalf("MasterAccount.DissociateSubAccountIP failed: %v", err)
		}
		if lastMethod != "PUT" {
			t.Fatalf("MasterAccount.DissociateSubAccountIP: method=%s want %s", lastMethod, "PUT")
		}
		if lastPartnerKey != "xkeysib-partner-test" {
			t.Fatalf("MasterAccount.DissociateSubAccountIP: expected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.MasterAccount.DissociateSubAccountIP(ctx, brevo.DissociateSubAccountIPParams{IDs: []int64{}}); err == nil {
			t.Fatalf("MasterAccount.DissociateSubAccountIP: expected error in failMode")
		}
		failMode = false
	}
	// POST /corporate/subAccount/key
	{
		failMode = false
		if _, _, err := client.MasterAccount.CreateSubAccountKey(ctx, brevo.CorporateCreateSubAccountKeyParams{}); err != nil {
			t.Fatalf("MasterAccount.CreateSubAccountKey failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("MasterAccount.CreateSubAccountKey: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "xkeysib-partner-test" {
			t.Fatalf("MasterAccount.CreateSubAccountKey: expected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.MasterAccount.CreateSubAccountKey(ctx, brevo.CorporateCreateSubAccountKeyParams{}); err == nil {
			t.Fatalf("MasterAccount.CreateSubAccountKey: expected error in failMode")
		}
		failMode = false
	}
	// POST /corporate/subAccount/ssoToken
	{
		failMode = false
		if _, _, err := client.MasterAccount.CreateSubAccountSSOToken(ctx, brevo.CorporateCreateSubAccountSSOTokenParams{}); err != nil {
			t.Fatalf("MasterAccount.CreateSubAccountSSOToken failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("MasterAccount.CreateSubAccountSSOToken: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "xkeysib-partner-test" {
			t.Fatalf("MasterAccount.CreateSubAccountSSOToken: expected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.MasterAccount.CreateSubAccountSSOToken(ctx, brevo.CorporateCreateSubAccountSSOTokenParams{}); err == nil {
			t.Fatalf("MasterAccount.CreateSubAccountSSOToken: expected error in failMode")
		}
		failMode = false
	}
	// GET /corporate/subAccount/{id}
	{
		failMode = false
		if _, _, err := client.MasterAccount.GetSubAccount(ctx, int64(42)); err != nil {
			t.Fatalf("MasterAccount.GetSubAccount failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("MasterAccount.GetSubAccount: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "xkeysib-partner-test" {
			t.Fatalf("MasterAccount.GetSubAccount: expected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.MasterAccount.GetSubAccount(ctx, int64(42)); err == nil {
			t.Fatalf("MasterAccount.GetSubAccount: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.MasterAccount.GetSubAccount(ctx, int64(0)); err == nil {
			t.Fatalf("MasterAccount.GetSubAccount: expected error for invalid path param")
		}
	}
	// DELETE /corporate/subAccount/{id}
	{
		failMode = false
		if _, err := client.MasterAccount.DeleteSubAccount(ctx, int64(42)); err != nil {
			t.Fatalf("MasterAccount.DeleteSubAccount failed: %v", err)
		}
		if lastMethod != "DELETE" {
			t.Fatalf("MasterAccount.DeleteSubAccount: method=%s want %s", lastMethod, "DELETE")
		}
		if lastPartnerKey != "xkeysib-partner-test" {
			t.Fatalf("MasterAccount.DeleteSubAccount: expected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.MasterAccount.DeleteSubAccount(ctx, int64(42)); err == nil {
			t.Fatalf("MasterAccount.DeleteSubAccount: expected error in failMode")
		}
		failMode = false
		if _, err := client.MasterAccount.DeleteSubAccount(ctx, int64(0)); err == nil {
			t.Fatalf("MasterAccount.DeleteSubAccount: expected error for invalid path param")
		}
	}
	// PUT /corporate/subAccount/{id}/applications/toggle
	{
		failMode = false
		if _, err := client.MasterAccount.ToggleSubAccountApps(ctx, int64(42), brevo.CorporateToggleSubAccountAppsParams{}); err != nil {
			t.Fatalf("MasterAccount.ToggleSubAccountApps failed: %v", err)
		}
		if lastMethod != "PUT" {
			t.Fatalf("MasterAccount.ToggleSubAccountApps: method=%s want %s", lastMethod, "PUT")
		}
		if lastPartnerKey != "xkeysib-partner-test" {
			t.Fatalf("MasterAccount.ToggleSubAccountApps: expected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.MasterAccount.ToggleSubAccountApps(ctx, int64(42), brevo.CorporateToggleSubAccountAppsParams{}); err == nil {
			t.Fatalf("MasterAccount.ToggleSubAccountApps: expected error in failMode")
		}
		failMode = false
		if _, err := client.MasterAccount.ToggleSubAccountApps(ctx, int64(0), brevo.CorporateToggleSubAccountAppsParams{}); err == nil {
			t.Fatalf("MasterAccount.ToggleSubAccountApps: expected error for invalid path param")
		}
	}
	// PUT /corporate/subAccount/{id}/plan
	{
		failMode = false
		if _, err := client.MasterAccount.UpdateSubAccountPlan(ctx, int64(42), brevo.CorporateUpdateSubAccountPlanParams{}); err != nil {
			t.Fatalf("MasterAccount.UpdateSubAccountPlan failed: %v", err)
		}
		if lastMethod != "PUT" {
			t.Fatalf("MasterAccount.UpdateSubAccountPlan: method=%s want %s", lastMethod, "PUT")
		}
		if lastPartnerKey != "xkeysib-partner-test" {
			t.Fatalf("MasterAccount.UpdateSubAccountPlan: expected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.MasterAccount.UpdateSubAccountPlan(ctx, int64(42), brevo.CorporateUpdateSubAccountPlanParams{}); err == nil {
			t.Fatalf("MasterAccount.UpdateSubAccountPlan: expected error in failMode")
		}
		failMode = false
		if _, err := client.MasterAccount.UpdateSubAccountPlan(ctx, int64(0), brevo.CorporateUpdateSubAccountPlanParams{}); err == nil {
			t.Fatalf("MasterAccount.UpdateSubAccountPlan: expected error for invalid path param")
		}
	}
	// GET /corporate/subAccount/{subAccountId}/key
	{
		failMode = false
		if _, _, err := client.MasterAccount.ListSubAccountKeys(ctx, int64(42)); err != nil {
			t.Fatalf("MasterAccount.ListSubAccountKeys failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("MasterAccount.ListSubAccountKeys: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "xkeysib-partner-test" {
			t.Fatalf("MasterAccount.ListSubAccountKeys: expected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.MasterAccount.ListSubAccountKeys(ctx, int64(42)); err == nil {
			t.Fatalf("MasterAccount.ListSubAccountKeys: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.MasterAccount.ListSubAccountKeys(ctx, int64(0)); err == nil {
			t.Fatalf("MasterAccount.ListSubAccountKeys: expected error for invalid path param")
		}
	}
	// POST /corporate/subAccount/{subAccountId}/key
	{
		failMode = false
		if _, _, err := client.MasterAccount.CreateSubAccountAPIKey(ctx, int64(42), brevo.CorporateCreateSubAccountAPIKeyParams{}); err != nil {
			t.Fatalf("MasterAccount.CreateSubAccountAPIKey failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("MasterAccount.CreateSubAccountAPIKey: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "xkeysib-partner-test" {
			t.Fatalf("MasterAccount.CreateSubAccountAPIKey: expected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.MasterAccount.CreateSubAccountAPIKey(ctx, int64(42), brevo.CorporateCreateSubAccountAPIKeyParams{}); err == nil {
			t.Fatalf("MasterAccount.CreateSubAccountAPIKey: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.MasterAccount.CreateSubAccountAPIKey(ctx, int64(0), brevo.CorporateCreateSubAccountAPIKeyParams{}); err == nil {
			t.Fatalf("MasterAccount.CreateSubAccountAPIKey: expected error for invalid path param")
		}
	}
	// GET /corporate/subAccount/{subAccountId}/key/{keyId}
	{
		failMode = false
		if _, _, err := client.MasterAccount.GetSubAccountKey(ctx, int64(42), "sample-id"); err != nil {
			t.Fatalf("MasterAccount.GetSubAccountKey failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("MasterAccount.GetSubAccountKey: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "xkeysib-partner-test" {
			t.Fatalf("MasterAccount.GetSubAccountKey: expected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.MasterAccount.GetSubAccountKey(ctx, int64(42), "sample-id"); err == nil {
			t.Fatalf("MasterAccount.GetSubAccountKey: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.MasterAccount.GetSubAccountKey(ctx, int64(0), "sample-id"); err == nil {
			t.Fatalf("MasterAccount.GetSubAccountKey: expected error for invalid path param")
		}
		if _, _, err := client.MasterAccount.GetSubAccountKey(ctx, int64(42), ""); err == nil {
			t.Fatalf("MasterAccount.GetSubAccountKey: expected error for invalid path param")
		}
	}
	// PUT /corporate/subAccount/{subAccountId}/key/{keyId}
	{
		failMode = false
		if _, _, err := client.MasterAccount.UpdateSubAccountKey(ctx, int64(42), "sample-id", brevo.CorporateUpdateSubAccountKeyParams{}); err != nil {
			t.Fatalf("MasterAccount.UpdateSubAccountKey failed: %v", err)
		}
		if lastMethod != "PUT" {
			t.Fatalf("MasterAccount.UpdateSubAccountKey: method=%s want %s", lastMethod, "PUT")
		}
		if lastPartnerKey != "xkeysib-partner-test" {
			t.Fatalf("MasterAccount.UpdateSubAccountKey: expected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.MasterAccount.UpdateSubAccountKey(ctx, int64(42), "sample-id", brevo.CorporateUpdateSubAccountKeyParams{}); err == nil {
			t.Fatalf("MasterAccount.UpdateSubAccountKey: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.MasterAccount.UpdateSubAccountKey(ctx, int64(0), "sample-id", brevo.CorporateUpdateSubAccountKeyParams{}); err == nil {
			t.Fatalf("MasterAccount.UpdateSubAccountKey: expected error for invalid path param")
		}
		if _, _, err := client.MasterAccount.UpdateSubAccountKey(ctx, int64(42), "", brevo.CorporateUpdateSubAccountKeyParams{}); err == nil {
			t.Fatalf("MasterAccount.UpdateSubAccountKey: expected error for invalid path param")
		}
	}
	// DELETE /corporate/subAccount/{subAccountId}/key/{keyId}
	{
		failMode = false
		if _, _, err := client.MasterAccount.DeleteSubAccountKey(ctx, int64(42), "sample-id"); err != nil {
			t.Fatalf("MasterAccount.DeleteSubAccountKey failed: %v", err)
		}
		if lastMethod != "DELETE" {
			t.Fatalf("MasterAccount.DeleteSubAccountKey: method=%s want %s", lastMethod, "DELETE")
		}
		if lastPartnerKey != "xkeysib-partner-test" {
			t.Fatalf("MasterAccount.DeleteSubAccountKey: expected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.MasterAccount.DeleteSubAccountKey(ctx, int64(42), "sample-id"); err == nil {
			t.Fatalf("MasterAccount.DeleteSubAccountKey: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.MasterAccount.DeleteSubAccountKey(ctx, int64(0), "sample-id"); err == nil {
			t.Fatalf("MasterAccount.DeleteSubAccountKey: expected error for invalid path param")
		}
		if _, _, err := client.MasterAccount.DeleteSubAccountKey(ctx, int64(42), ""); err == nil {
			t.Fatalf("MasterAccount.DeleteSubAccountKey: expected error for invalid path param")
		}
	}
	// PUT /corporate/subAccounts/plan
	{
		failMode = false
		if _, err := client.MasterAccount.UpdateSubAccountsPlan(ctx, brevo.CorporateUpdateSubAccountsPlanParams{}); err != nil {
			t.Fatalf("MasterAccount.UpdateSubAccountsPlan failed: %v", err)
		}
		if lastMethod != "PUT" {
			t.Fatalf("MasterAccount.UpdateSubAccountsPlan: method=%s want %s", lastMethod, "PUT")
		}
		if lastPartnerKey != "xkeysib-partner-test" {
			t.Fatalf("MasterAccount.UpdateSubAccountsPlan: expected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.MasterAccount.UpdateSubAccountsPlan(ctx, brevo.CorporateUpdateSubAccountsPlanParams{}); err == nil {
			t.Fatalf("MasterAccount.UpdateSubAccountsPlan: expected error in failMode")
		}
		failMode = false
	}
	// POST /corporate/user/invitation/send
	{
		failMode = false
		if _, _, err := client.MasterAccount.InviteUser(ctx, brevo.CorporateInviteUserParams{}); err != nil {
			t.Fatalf("MasterAccount.InviteUser failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("MasterAccount.InviteUser: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "xkeysib-partner-test" {
			t.Fatalf("MasterAccount.InviteUser: expected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.MasterAccount.InviteUser(ctx, brevo.CorporateInviteUserParams{}); err == nil {
			t.Fatalf("MasterAccount.InviteUser: expected error in failMode")
		}
		failMode = false
	}
	// PUT /corporate/user/invitation/{action}/{email}
	{
		failMode = false
		if _, _, err := client.MasterAccount.ManageUserInvitation(ctx, "sample-id", "sample-id"); err != nil {
			t.Fatalf("MasterAccount.ManageUserInvitation failed: %v", err)
		}
		if lastMethod != "PUT" {
			t.Fatalf("MasterAccount.ManageUserInvitation: method=%s want %s", lastMethod, "PUT")
		}
		if lastPartnerKey != "xkeysib-partner-test" {
			t.Fatalf("MasterAccount.ManageUserInvitation: expected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.MasterAccount.ManageUserInvitation(ctx, "sample-id", "sample-id"); err == nil {
			t.Fatalf("MasterAccount.ManageUserInvitation: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.MasterAccount.ManageUserInvitation(ctx, "", "sample-id"); err == nil {
			t.Fatalf("MasterAccount.ManageUserInvitation: expected error for invalid path param")
		}
		if _, _, err := client.MasterAccount.ManageUserInvitation(ctx, "sample-id", ""); err == nil {
			t.Fatalf("MasterAccount.ManageUserInvitation: expected error for invalid path param")
		}
	}
	// DELETE /corporate/user/revoke/{email}
	{
		failMode = false
		if _, err := client.MasterAccount.RevokeUser(ctx, "sample-id"); err != nil {
			t.Fatalf("MasterAccount.RevokeUser failed: %v", err)
		}
		if lastMethod != "DELETE" {
			t.Fatalf("MasterAccount.RevokeUser: method=%s want %s", lastMethod, "DELETE")
		}
		if lastPartnerKey != "xkeysib-partner-test" {
			t.Fatalf("MasterAccount.RevokeUser: expected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.MasterAccount.RevokeUser(ctx, "sample-id"); err == nil {
			t.Fatalf("MasterAccount.RevokeUser: expected error in failMode")
		}
		failMode = false
		if _, err := client.MasterAccount.RevokeUser(ctx, ""); err == nil {
			t.Fatalf("MasterAccount.RevokeUser: expected error for invalid path param")
		}
	}
	// GET /corporate/user/{email}/permissions
	{
		failMode = false
		if _, _, err := client.MasterAccount.GetUserPermissions(ctx, "sample-id"); err != nil {
			t.Fatalf("MasterAccount.GetUserPermissions failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("MasterAccount.GetUserPermissions: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "xkeysib-partner-test" {
			t.Fatalf("MasterAccount.GetUserPermissions: expected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.MasterAccount.GetUserPermissions(ctx, "sample-id"); err == nil {
			t.Fatalf("MasterAccount.GetUserPermissions: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.MasterAccount.GetUserPermissions(ctx, ""); err == nil {
			t.Fatalf("MasterAccount.GetUserPermissions: expected error for invalid path param")
		}
	}
	// PUT /corporate/user/{email}/permissions
	{
		failMode = false
		if _, err := client.MasterAccount.UpdateUserPermissions(ctx, "sample-id", brevo.CorporateUpdateUserPermissionsParams{Privileges: []brevo.CorporateUpdateUserParamsPrivilegeItem{}}); err != nil {
			t.Fatalf("MasterAccount.UpdateUserPermissions failed: %v", err)
		}
		if lastMethod != "PUT" {
			t.Fatalf("MasterAccount.UpdateUserPermissions: method=%s want %s", lastMethod, "PUT")
		}
		if lastPartnerKey != "xkeysib-partner-test" {
			t.Fatalf("MasterAccount.UpdateUserPermissions: expected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.MasterAccount.UpdateUserPermissions(ctx, "sample-id", brevo.CorporateUpdateUserPermissionsParams{Privileges: []brevo.CorporateUpdateUserParamsPrivilegeItem{}}); err == nil {
			t.Fatalf("MasterAccount.UpdateUserPermissions: expected error in failMode")
		}
		failMode = false
		if _, err := client.MasterAccount.UpdateUserPermissions(ctx, "", brevo.CorporateUpdateUserPermissionsParams{}); err == nil {
			t.Fatalf("MasterAccount.UpdateUserPermissions: expected error for invalid path param")
		}
	}
	// GET /organization/activities
	{
		failMode = false
		if _, _, err := client.Account.ListActivities(ctx, &brevo.AccountListActivitiesOptions{StartDate: "val", EndDate: "val", Email: "val", Limit: &intVal, Offset: &intVal}); err != nil {
			t.Fatalf("Account.ListActivities failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Account.ListActivities: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Account.ListActivities: unexpected partner-key header on %s", lastPath)
		}
		if _, _, err := client.Account.ListActivities(ctx, nil); err != nil {
			t.Fatalf("Account.ListActivities (nil opts) failed: %v", err)
		}
		failMode = true
		if _, _, err := client.Account.ListActivities(ctx, &brevo.AccountListActivitiesOptions{StartDate: "val", EndDate: "val", Email: "val", Limit: &intVal, Offset: &intVal}); err == nil {
			t.Fatalf("Account.ListActivities: expected error in failMode")
		}
		failMode = false
	}
	// GET /organization/invited/users
	{
		failMode = false
		if _, _, err := client.Users.ListInvited(ctx); err != nil {
			t.Fatalf("Users.ListInvited failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Users.ListInvited: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Users.ListInvited: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Users.ListInvited(ctx); err == nil {
			t.Fatalf("Users.ListInvited: expected error in failMode")
		}
		failMode = false
	}
	// GET /organization/roles
	{
		failMode = false
		if _, _, err := client.Users.ListCustomRoles(ctx, &brevo.UsersListCustomRolesOptions{Page: &intVal, Limit: &intVal, Search: "val"}); err != nil {
			t.Fatalf("Users.ListCustomRoles failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Users.ListCustomRoles: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Users.ListCustomRoles: unexpected partner-key header on %s", lastPath)
		}
		if _, _, err := client.Users.ListCustomRoles(ctx, nil); err != nil {
			t.Fatalf("Users.ListCustomRoles (nil opts) failed: %v", err)
		}
		failMode = true
		if _, _, err := client.Users.ListCustomRoles(ctx, &brevo.UsersListCustomRolesOptions{Page: &intVal, Limit: &intVal, Search: "val"}); err == nil {
			t.Fatalf("Users.ListCustomRoles: expected error in failMode")
		}
		failMode = false
	}
	// POST /organization/roles
	{
		failMode = false
		if _, _, err := client.Users.CreateCustomRole(ctx, brevo.CustomRoleParams{}); err != nil {
			t.Fatalf("Users.CreateCustomRole failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("Users.CreateCustomRole: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Users.CreateCustomRole: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Users.CreateCustomRole(ctx, brevo.CustomRoleParams{}); err == nil {
			t.Fatalf("Users.CreateCustomRole: expected error in failMode")
		}
		failMode = false
	}
	// GET /organization/roles/{roleId}
	{
		failMode = false
		if _, _, err := client.Users.GetCustomRole(ctx, "sample-id"); err != nil {
			t.Fatalf("Users.GetCustomRole failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Users.GetCustomRole: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Users.GetCustomRole: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Users.GetCustomRole(ctx, "sample-id"); err == nil {
			t.Fatalf("Users.GetCustomRole: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Users.GetCustomRole(ctx, ""); err == nil {
			t.Fatalf("Users.GetCustomRole: expected error for invalid path param")
		}
	}
	// PUT /organization/roles/{roleId}
	{
		failMode = false
		if _, err := client.Users.UpdateCustomRole(ctx, "sample-id", brevo.CustomRoleParams{}); err != nil {
			t.Fatalf("Users.UpdateCustomRole failed: %v", err)
		}
		if lastMethod != "PUT" {
			t.Fatalf("Users.UpdateCustomRole: method=%s want %s", lastMethod, "PUT")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Users.UpdateCustomRole: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.Users.UpdateCustomRole(ctx, "sample-id", brevo.CustomRoleParams{}); err == nil {
			t.Fatalf("Users.UpdateCustomRole: expected error in failMode")
		}
		failMode = false
		if _, err := client.Users.UpdateCustomRole(ctx, "", brevo.CustomRoleParams{}); err == nil {
			t.Fatalf("Users.UpdateCustomRole: expected error for invalid path param")
		}
	}
	// DELETE /organization/roles/{roleId}
	{
		failMode = false
		if _, err := client.Users.DeleteCustomRole(ctx, "sample-id"); err != nil {
			t.Fatalf("Users.DeleteCustomRole failed: %v", err)
		}
		if lastMethod != "DELETE" {
			t.Fatalf("Users.DeleteCustomRole: method=%s want %s", lastMethod, "DELETE")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Users.DeleteCustomRole: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.Users.DeleteCustomRole(ctx, "sample-id"); err == nil {
			t.Fatalf("Users.DeleteCustomRole: expected error in failMode")
		}
		failMode = false
		if _, err := client.Users.DeleteCustomRole(ctx, ""); err == nil {
			t.Fatalf("Users.DeleteCustomRole: expected error for invalid path param")
		}
	}
	// PUT /organization/user/invitation/revoke/{email}
	{
		failMode = false
		if _, _, err := client.Users.RevokePermission(ctx, "sample-id"); err != nil {
			t.Fatalf("Users.RevokePermission failed: %v", err)
		}
		if lastMethod != "PUT" {
			t.Fatalf("Users.RevokePermission: method=%s want %s", lastMethod, "PUT")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Users.RevokePermission: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Users.RevokePermission(ctx, "sample-id"); err == nil {
			t.Fatalf("Users.RevokePermission: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Users.RevokePermission(ctx, ""); err == nil {
			t.Fatalf("Users.RevokePermission: expected error for invalid path param")
		}
	}
	// POST /organization/user/invitation/send
	{
		failMode = false
		if _, _, err := client.Users.SendInvitation(ctx, brevo.InviteUserParams{}); err != nil {
			t.Fatalf("Users.SendInvitation failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("Users.SendInvitation: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Users.SendInvitation: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Users.SendInvitation(ctx, brevo.InviteUserParams{}); err == nil {
			t.Fatalf("Users.SendInvitation: expected error in failMode")
		}
		failMode = false
	}
	// PUT /organization/user/invitation/{action}/{email}
	{
		failMode = false
		if _, _, err := client.Users.ResendOrCancelInvitation(ctx, "sample-id", "sample-id"); err != nil {
			t.Fatalf("Users.ResendOrCancelInvitation failed: %v", err)
		}
		if lastMethod != "PUT" {
			t.Fatalf("Users.ResendOrCancelInvitation: method=%s want %s", lastMethod, "PUT")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Users.ResendOrCancelInvitation: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Users.ResendOrCancelInvitation(ctx, "sample-id", "sample-id"); err == nil {
			t.Fatalf("Users.ResendOrCancelInvitation: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Users.ResendOrCancelInvitation(ctx, "", "sample-id"); err == nil {
			t.Fatalf("Users.ResendOrCancelInvitation: expected error for invalid path param")
		}
		if _, _, err := client.Users.ResendOrCancelInvitation(ctx, "sample-id", ""); err == nil {
			t.Fatalf("Users.ResendOrCancelInvitation: expected error for invalid path param")
		}
	}
	// POST /organization/user/update/permissions
	{
		failMode = false
		if _, _, err := client.Users.UpdatePermission(ctx, brevo.InviteUserParams{}); err != nil {
			t.Fatalf("Users.UpdatePermission failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("Users.UpdatePermission: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Users.UpdatePermission: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Users.UpdatePermission(ctx, brevo.InviteUserParams{}); err == nil {
			t.Fatalf("Users.UpdatePermission: expected error in failMode")
		}
		failMode = false
	}
	// GET /organization/user/{email}/permissions
	{
		failMode = false
		if _, _, err := client.Users.GetPermissions(ctx, "sample-id"); err != nil {
			t.Fatalf("Users.GetPermissions failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Users.GetPermissions: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Users.GetPermissions: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Users.GetPermissions(ctx, "sample-id"); err == nil {
			t.Fatalf("Users.GetPermissions: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Users.GetPermissions(ctx, ""); err == nil {
			t.Fatalf("Users.GetPermissions: expected error for invalid path param")
		}
	}
	// GET /processes
	{
		failMode = false
		if _, _, err := client.Processes.List(ctx, &brevo.ProcessesListOptions{Limit: &intVal, Offset: &intVal, Sort: "val"}); err != nil {
			t.Fatalf("Processes.List failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Processes.List: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Processes.List: unexpected partner-key header on %s", lastPath)
		}
		if _, _, err := client.Processes.List(ctx, nil); err != nil {
			t.Fatalf("Processes.List (nil opts) failed: %v", err)
		}
		failMode = true
		if _, _, err := client.Processes.List(ctx, &brevo.ProcessesListOptions{Limit: &intVal, Offset: &intVal, Sort: "val"}); err == nil {
			t.Fatalf("Processes.List: expected error in failMode")
		}
		failMode = false
	}
	// GET /processes/{processId}
	{
		failMode = false
		if _, _, err := client.Processes.Get(ctx, int64(42)); err != nil {
			t.Fatalf("Processes.Get failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Processes.Get: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Processes.Get: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Processes.Get(ctx, int64(42)); err == nil {
			t.Fatalf("Processes.Get: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Processes.Get(ctx, int64(0)); err == nil {
			t.Fatalf("Processes.Get: expected error for invalid path param")
		}
	}
	// GET /senders
	{
		failMode = false
		if _, _, err := client.Senders.List(ctx, &brevo.SendersListOptions{IP: "val", Domain: "val"}); err != nil {
			t.Fatalf("Senders.List failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Senders.List: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Senders.List: unexpected partner-key header on %s", lastPath)
		}
		if _, _, err := client.Senders.List(ctx, nil); err != nil {
			t.Fatalf("Senders.List (nil opts) failed: %v", err)
		}
		failMode = true
		if _, _, err := client.Senders.List(ctx, &brevo.SendersListOptions{IP: "val", Domain: "val"}); err == nil {
			t.Fatalf("Senders.List: expected error in failMode")
		}
		failMode = false
	}
	// POST /senders
	{
		failMode = false
		if _, _, err := client.Senders.Create(ctx, brevo.CreateSenderParams{}); err != nil {
			t.Fatalf("Senders.Create failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("Senders.Create: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Senders.Create: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Senders.Create(ctx, brevo.CreateSenderParams{}); err == nil {
			t.Fatalf("Senders.Create: expected error in failMode")
		}
		failMode = false
	}
	// GET /senders/domains
	{
		failMode = false
		if _, _, err := client.Domains.List(ctx); err != nil {
			t.Fatalf("Domains.List failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Domains.List: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Domains.List: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Domains.List(ctx); err == nil {
			t.Fatalf("Domains.List: expected error in failMode")
		}
		failMode = false
	}
	// POST /senders/domains
	{
		failMode = false
		if _, _, err := client.Domains.Create(ctx, brevo.CreateDomainParams{}); err != nil {
			t.Fatalf("Domains.Create failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("Domains.Create: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Domains.Create: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Domains.Create(ctx, brevo.CreateDomainParams{}); err == nil {
			t.Fatalf("Domains.Create: expected error in failMode")
		}
		failMode = false
	}
	// GET /senders/domains/{domainName}
	{
		failMode = false
		if _, _, err := client.Domains.Get(ctx, "sample-id"); err != nil {
			t.Fatalf("Domains.Get failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Domains.Get: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Domains.Get: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Domains.Get(ctx, "sample-id"); err == nil {
			t.Fatalf("Domains.Get: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Domains.Get(ctx, ""); err == nil {
			t.Fatalf("Domains.Get: expected error for invalid path param")
		}
	}
	// DELETE /senders/domains/{domainName}
	{
		failMode = false
		if _, err := client.Domains.Delete(ctx, "sample-id"); err != nil {
			t.Fatalf("Domains.Delete failed: %v", err)
		}
		if lastMethod != "DELETE" {
			t.Fatalf("Domains.Delete: method=%s want %s", lastMethod, "DELETE")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Domains.Delete: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.Domains.Delete(ctx, "sample-id"); err == nil {
			t.Fatalf("Domains.Delete: expected error in failMode")
		}
		failMode = false
		if _, err := client.Domains.Delete(ctx, ""); err == nil {
			t.Fatalf("Domains.Delete: expected error for invalid path param")
		}
	}
	// PUT /senders/domains/{domainName}/authenticate
	{
		failMode = false
		if _, _, err := client.Domains.Authenticate(ctx, "sample-id"); err != nil {
			t.Fatalf("Domains.Authenticate failed: %v", err)
		}
		if lastMethod != "PUT" {
			t.Fatalf("Domains.Authenticate: method=%s want %s", lastMethod, "PUT")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Domains.Authenticate: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Domains.Authenticate(ctx, "sample-id"); err == nil {
			t.Fatalf("Domains.Authenticate: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Domains.Authenticate(ctx, ""); err == nil {
			t.Fatalf("Domains.Authenticate: expected error for invalid path param")
		}
	}
	// GET /senders/ips
	{
		failMode = false
		if _, _, err := client.Senders.ListAllIPs(ctx); err != nil {
			t.Fatalf("Senders.ListAllIPs failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Senders.ListAllIPs: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Senders.ListAllIPs: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Senders.ListAllIPs(ctx); err == nil {
			t.Fatalf("Senders.ListAllIPs: expected error in failMode")
		}
		failMode = false
	}
	// PUT /senders/{senderId}
	{
		failMode = false
		if _, err := client.Senders.Update(ctx, int64(42), brevo.UpdateSenderParams{}); err != nil {
			t.Fatalf("Senders.Update failed: %v", err)
		}
		if lastMethod != "PUT" {
			t.Fatalf("Senders.Update: method=%s want %s", lastMethod, "PUT")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Senders.Update: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.Senders.Update(ctx, int64(42), brevo.UpdateSenderParams{}); err == nil {
			t.Fatalf("Senders.Update: expected error in failMode")
		}
		failMode = false
		if _, err := client.Senders.Update(ctx, int64(0), brevo.UpdateSenderParams{}); err == nil {
			t.Fatalf("Senders.Update: expected error for invalid path param")
		}
	}
	// DELETE /senders/{senderId}
	{
		failMode = false
		if _, err := client.Senders.Delete(ctx, int64(42)); err != nil {
			t.Fatalf("Senders.Delete failed: %v", err)
		}
		if lastMethod != "DELETE" {
			t.Fatalf("Senders.Delete: method=%s want %s", lastMethod, "DELETE")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Senders.Delete: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.Senders.Delete(ctx, int64(42)); err == nil {
			t.Fatalf("Senders.Delete: expected error in failMode")
		}
		failMode = false
		if _, err := client.Senders.Delete(ctx, int64(0)); err == nil {
			t.Fatalf("Senders.Delete: expected error for invalid path param")
		}
	}
	// GET /senders/{senderId}/ips
	{
		failMode = false
		if _, _, err := client.Senders.ListIPs(ctx, int64(42)); err != nil {
			t.Fatalf("Senders.ListIPs failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Senders.ListIPs: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Senders.ListIPs: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Senders.ListIPs(ctx, int64(42)); err == nil {
			t.Fatalf("Senders.ListIPs: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Senders.ListIPs(ctx, int64(0)); err == nil {
			t.Fatalf("Senders.ListIPs: expected error for invalid path param")
		}
	}
	// PUT /senders/{senderId}/validate
	{
		failMode = false
		if _, err := client.Senders.ValidateOTP(ctx, int64(42), brevo.SendersValidateOTPParams{}); err != nil {
			t.Fatalf("Senders.ValidateOTP failed: %v", err)
		}
		if lastMethod != "PUT" {
			t.Fatalf("Senders.ValidateOTP: method=%s want %s", lastMethod, "PUT")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Senders.ValidateOTP: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.Senders.ValidateOTP(ctx, int64(42), brevo.SendersValidateOTPParams{}); err == nil {
			t.Fatalf("Senders.ValidateOTP: expected error in failMode")
		}
		failMode = false
		if _, err := client.Senders.ValidateOTP(ctx, int64(0), brevo.SendersValidateOTPParams{}); err == nil {
			t.Fatalf("Senders.ValidateOTP: expected error for invalid path param")
		}
	}
	// GET /webhooks
	{
		failMode = false
		if _, _, err := client.Webhooks.List(ctx, &brevo.WebhooksListOptions{Type: "val", Sort: "val"}); err != nil {
			t.Fatalf("Webhooks.List failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Webhooks.List: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Webhooks.List: unexpected partner-key header on %s", lastPath)
		}
		if _, _, err := client.Webhooks.List(ctx, nil); err != nil {
			t.Fatalf("Webhooks.List (nil opts) failed: %v", err)
		}
		failMode = true
		if _, _, err := client.Webhooks.List(ctx, &brevo.WebhooksListOptions{Type: "val", Sort: "val"}); err == nil {
			t.Fatalf("Webhooks.List: expected error in failMode")
		}
		failMode = false
	}
	// POST /webhooks
	{
		failMode = false
		if _, _, err := client.Webhooks.Create(ctx, brevo.CreateWebhookParams{}); err != nil {
			t.Fatalf("Webhooks.Create failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("Webhooks.Create: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Webhooks.Create: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Webhooks.Create(ctx, brevo.CreateWebhookParams{}); err == nil {
			t.Fatalf("Webhooks.Create: expected error in failMode")
		}
		failMode = false
	}
	// POST /webhooks/export
	{
		failMode = false
		if _, _, err := client.Webhooks.Export(ctx, brevo.WebhooksExportParams{}); err != nil {
			t.Fatalf("Webhooks.Export failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("Webhooks.Export: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Webhooks.Export: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Webhooks.Export(ctx, brevo.WebhooksExportParams{}); err == nil {
			t.Fatalf("Webhooks.Export: expected error in failMode")
		}
		failMode = false
	}
	// GET /webhooks/{webhookId}
	{
		failMode = false
		if _, _, err := client.Webhooks.Get(ctx, int64(42)); err != nil {
			t.Fatalf("Webhooks.Get failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Webhooks.Get: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Webhooks.Get: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Webhooks.Get(ctx, int64(42)); err == nil {
			t.Fatalf("Webhooks.Get: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Webhooks.Get(ctx, int64(0)); err == nil {
			t.Fatalf("Webhooks.Get: expected error for invalid path param")
		}
	}
	// PUT /webhooks/{webhookId}
	{
		failMode = false
		if _, err := client.Webhooks.Update(ctx, int64(42), brevo.UpdateWebhookParams{}); err != nil {
			t.Fatalf("Webhooks.Update failed: %v", err)
		}
		if lastMethod != "PUT" {
			t.Fatalf("Webhooks.Update: method=%s want %s", lastMethod, "PUT")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Webhooks.Update: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.Webhooks.Update(ctx, int64(42), brevo.UpdateWebhookParams{}); err == nil {
			t.Fatalf("Webhooks.Update: expected error in failMode")
		}
		failMode = false
		if _, err := client.Webhooks.Update(ctx, int64(0), brevo.UpdateWebhookParams{}); err == nil {
			t.Fatalf("Webhooks.Update: expected error for invalid path param")
		}
	}
	// DELETE /webhooks/{webhookId}
	{
		failMode = false
		if _, err := client.Webhooks.Delete(ctx, int64(42)); err != nil {
			t.Fatalf("Webhooks.Delete failed: %v", err)
		}
		if lastMethod != "DELETE" {
			t.Fatalf("Webhooks.Delete: method=%s want %s", lastMethod, "DELETE")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Webhooks.Delete: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.Webhooks.Delete(ctx, int64(42)); err == nil {
			t.Fatalf("Webhooks.Delete: expected error in failMode")
		}
		failMode = false
		if _, err := client.Webhooks.Delete(ctx, int64(0)); err == nil {
			t.Fatalf("Webhooks.Delete: expected error for invalid path param")
		}
	}
	// GET /feeds
	{
		failMode = false
		if _, _, err := client.ExternalFeeds.List(ctx, &brevo.FeedListOptions{Search: "val", StartDate: "val", EndDate: "val", Sort: "val", AuthType: "val", Limit: &intVal, Offset: &intVal}); err != nil {
			t.Fatalf("ExternalFeeds.List failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("ExternalFeeds.List: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("ExternalFeeds.List: unexpected partner-key header on %s", lastPath)
		}
		if _, _, err := client.ExternalFeeds.List(ctx, nil); err != nil {
			t.Fatalf("ExternalFeeds.List (nil opts) failed: %v", err)
		}
		failMode = true
		if _, _, err := client.ExternalFeeds.List(ctx, &brevo.FeedListOptions{Search: "val", StartDate: "val", EndDate: "val", Sort: "val", AuthType: "val", Limit: &intVal, Offset: &intVal}); err == nil {
			t.Fatalf("ExternalFeeds.List: expected error in failMode")
		}
		failMode = false
	}
	// POST /feeds
	{
		failMode = false
		if _, _, err := client.ExternalFeeds.Create(ctx, brevo.CreateFeedParams{}); err != nil {
			t.Fatalf("ExternalFeeds.Create failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("ExternalFeeds.Create: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("ExternalFeeds.Create: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.ExternalFeeds.Create(ctx, brevo.CreateFeedParams{}); err == nil {
			t.Fatalf("ExternalFeeds.Create: expected error in failMode")
		}
		failMode = false
	}
	// GET /feeds/{uuid}
	{
		failMode = false
		if _, _, err := client.ExternalFeeds.Get(ctx, "sample-id"); err != nil {
			t.Fatalf("ExternalFeeds.Get failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("ExternalFeeds.Get: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("ExternalFeeds.Get: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.ExternalFeeds.Get(ctx, "sample-id"); err == nil {
			t.Fatalf("ExternalFeeds.Get: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.ExternalFeeds.Get(ctx, ""); err == nil {
			t.Fatalf("ExternalFeeds.Get: expected error for invalid path param")
		}
	}
	// PUT /feeds/{uuid}
	{
		failMode = false
		if _, err := client.ExternalFeeds.Update(ctx, "sample-id", brevo.UpdateFeedParams{}); err != nil {
			t.Fatalf("ExternalFeeds.Update failed: %v", err)
		}
		if lastMethod != "PUT" {
			t.Fatalf("ExternalFeeds.Update: method=%s want %s", lastMethod, "PUT")
		}
		if lastPartnerKey != "" {
			t.Fatalf("ExternalFeeds.Update: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.ExternalFeeds.Update(ctx, "sample-id", brevo.UpdateFeedParams{}); err == nil {
			t.Fatalf("ExternalFeeds.Update: expected error in failMode")
		}
		failMode = false
		if _, err := client.ExternalFeeds.Update(ctx, "", brevo.UpdateFeedParams{}); err == nil {
			t.Fatalf("ExternalFeeds.Update: expected error for invalid path param")
		}
	}
	// DELETE /feeds/{uuid}
	{
		failMode = false
		if _, err := client.ExternalFeeds.Delete(ctx, "sample-id"); err != nil {
			t.Fatalf("ExternalFeeds.Delete failed: %v", err)
		}
		if lastMethod != "DELETE" {
			t.Fatalf("ExternalFeeds.Delete: method=%s want %s", lastMethod, "DELETE")
		}
		if lastPartnerKey != "" {
			t.Fatalf("ExternalFeeds.Delete: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.ExternalFeeds.Delete(ctx, "sample-id"); err == nil {
			t.Fatalf("ExternalFeeds.Delete: expected error in failMode")
		}
		failMode = false
		if _, err := client.ExternalFeeds.Delete(ctx, ""); err == nil {
			t.Fatalf("ExternalFeeds.Delete: expected error for invalid path param")
		}
	}
	// POST /objects/{object_type}/batch/upsert
	{
		failMode = false
		if _, _, err := client.CustomObjects.UpsertBatch(ctx, "sample-id", brevo.CustomObjectUpsertBatchParams{Records: []brevo.CustomObjectUpsertBatchParamsRecordItem{{}}}); err != nil {
			t.Fatalf("CustomObjects.UpsertBatch failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("CustomObjects.UpsertBatch: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("CustomObjects.UpsertBatch: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.CustomObjects.UpsertBatch(ctx, "sample-id", brevo.CustomObjectUpsertBatchParams{Records: []brevo.CustomObjectUpsertBatchParamsRecordItem{{}}}); err == nil {
			t.Fatalf("CustomObjects.UpsertBatch: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.CustomObjects.UpsertBatch(ctx, "", brevo.CustomObjectUpsertBatchParams{}); err == nil {
			t.Fatalf("CustomObjects.UpsertBatch: expected error for invalid path param")
		}
	}
	// GET /objects/{object_type}/records
	{
		failMode = false
		if _, _, err := client.CustomObjects.ListRecords(ctx, "sample-id", &brevo.CustomObjectListRecordsOptions{Limit: &intVal, PageNum: &intVal, Sort: "val", Association: "val"}); err != nil {
			t.Fatalf("CustomObjects.ListRecords failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("CustomObjects.ListRecords: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("CustomObjects.ListRecords: unexpected partner-key header on %s", lastPath)
		}
		if _, _, err := client.CustomObjects.ListRecords(ctx, "sample-id", nil); err != nil {
			t.Fatalf("CustomObjects.ListRecords (nil opts) failed: %v", err)
		}
		failMode = true
		if _, _, err := client.CustomObjects.ListRecords(ctx, "sample-id", &brevo.CustomObjectListRecordsOptions{Limit: &intVal, PageNum: &intVal, Sort: "val", Association: "val"}); err == nil {
			t.Fatalf("CustomObjects.ListRecords: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.CustomObjects.ListRecords(ctx, "", &brevo.CustomObjectListRecordsOptions{Limit: &intVal, PageNum: &intVal, Sort: "val", Association: "val"}); err == nil {
			t.Fatalf("CustomObjects.ListRecords: expected error for invalid path param")
		}
	}
	// POST /objects/{object_type}/batch/delete
	{
		failMode = false
		if _, _, err := client.CustomObjects.DeleteBatch(ctx, "sample-id", brevo.CustomObjectDeleteBatchParams{Identifiers: &brevo.CustomObjectDeleteBatchParamsIdentifiers{IDs: []int64{1}}}); err != nil {
			t.Fatalf("CustomObjects.DeleteBatch failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("CustomObjects.DeleteBatch: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("CustomObjects.DeleteBatch: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.CustomObjects.DeleteBatch(ctx, "sample-id", brevo.CustomObjectDeleteBatchParams{Identifiers: &brevo.CustomObjectDeleteBatchParamsIdentifiers{IDs: []int64{1}}}); err == nil {
			t.Fatalf("CustomObjects.DeleteBatch: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.CustomObjects.DeleteBatch(ctx, "", brevo.CustomObjectDeleteBatchParams{}); err == nil {
			t.Fatalf("CustomObjects.DeleteBatch: expected error for invalid path param")
		}
	}
	// GET /objects/{object_type}/associated-records
	{
		failMode = false
		if _, _, err := client.CustomObjects.ListAssociatedRecords(ctx, "sample-id", &brevo.CustomObjectListAssociatedRecordsOptions{ID: &intVal, ExtID: "val", Email: "val", SMS: "val", IdentifierType: "val", Identifier: []string{"a"}, Type: []string{"a"}, Limit: &intVal, Offset: &intVal}); err != nil {
			t.Fatalf("CustomObjects.ListAssociatedRecords failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("CustomObjects.ListAssociatedRecords: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("CustomObjects.ListAssociatedRecords: unexpected partner-key header on %s", lastPath)
		}
		if _, _, err := client.CustomObjects.ListAssociatedRecords(ctx, "sample-id", nil); err != nil {
			t.Fatalf("CustomObjects.ListAssociatedRecords (nil opts) failed: %v", err)
		}
		failMode = true
		if _, _, err := client.CustomObjects.ListAssociatedRecords(ctx, "sample-id", &brevo.CustomObjectListAssociatedRecordsOptions{ID: &intVal, ExtID: "val", Email: "val", SMS: "val", IdentifierType: "val", Identifier: []string{"a"}, Type: []string{"a"}, Limit: &intVal, Offset: &intVal}); err == nil {
			t.Fatalf("CustomObjects.ListAssociatedRecords: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.CustomObjects.ListAssociatedRecords(ctx, "", &brevo.CustomObjectListAssociatedRecordsOptions{ID: &intVal, ExtID: "val", Email: "val", SMS: "val", IdentifierType: "val", Identifier: []string{"a"}, Type: []string{"a"}, Limit: &intVal, Offset: &intVal}); err == nil {
			t.Fatalf("CustomObjects.ListAssociatedRecords: expected error for invalid path param")
		}
	}
	// GET /contacts
	{
		failMode = false
		if _, _, err := client.Contacts.List(ctx, &brevo.ContactsListOptions{Limit: &intVal, Offset: &intVal, ModifiedSince: "val", CreatedSince: "val", Sort: "val", IDs: []string{"a"}, SegmentID: &intVal, ListIDs: []string{"a"}, Filter: "val"}); err != nil {
			t.Fatalf("Contacts.List failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Contacts.List: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Contacts.List: unexpected partner-key header on %s", lastPath)
		}
		if _, _, err := client.Contacts.List(ctx, nil); err != nil {
			t.Fatalf("Contacts.List (nil opts) failed: %v", err)
		}
		failMode = true
		if _, _, err := client.Contacts.List(ctx, &brevo.ContactsListOptions{Limit: &intVal, Offset: &intVal, ModifiedSince: "val", CreatedSince: "val", Sort: "val", IDs: []string{"a"}, SegmentID: &intVal, ListIDs: []string{"a"}, Filter: "val"}); err == nil {
			t.Fatalf("Contacts.List: expected error in failMode")
		}
		failMode = false
	}
	// POST /contacts
	{
		failMode = false
		if _, _, err := client.Contacts.Create(ctx, brevo.CreateContactParams{}); err != nil {
			t.Fatalf("Contacts.Create failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("Contacts.Create: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Contacts.Create: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Contacts.Create(ctx, brevo.CreateContactParams{}); err == nil {
			t.Fatalf("Contacts.Create: expected error in failMode")
		}
		failMode = false
	}
	// GET /contacts/attributes
	{
		failMode = false
		if _, _, err := client.Contacts.ListAttributes(ctx); err != nil {
			t.Fatalf("Contacts.ListAttributes failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Contacts.ListAttributes: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Contacts.ListAttributes: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Contacts.ListAttributes(ctx); err == nil {
			t.Fatalf("Contacts.ListAttributes: expected error in failMode")
		}
		failMode = false
	}
	// POST /contacts/attributes/{attributeCategory}/{attributeName}
	{
		failMode = false
		if _, err := client.Contacts.CreateAttribute(ctx, "sample-id", "sample-id", brevo.ContactsCreateAttributeParams{}); err != nil {
			t.Fatalf("Contacts.CreateAttribute failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("Contacts.CreateAttribute: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Contacts.CreateAttribute: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.Contacts.CreateAttribute(ctx, "sample-id", "sample-id", brevo.ContactsCreateAttributeParams{}); err == nil {
			t.Fatalf("Contacts.CreateAttribute: expected error in failMode")
		}
		failMode = false
		if _, err := client.Contacts.CreateAttribute(ctx, "", "sample-id", brevo.ContactsCreateAttributeParams{}); err == nil {
			t.Fatalf("Contacts.CreateAttribute: expected error for invalid path param")
		}
		if _, err := client.Contacts.CreateAttribute(ctx, "sample-id", "", brevo.ContactsCreateAttributeParams{}); err == nil {
			t.Fatalf("Contacts.CreateAttribute: expected error for invalid path param")
		}
	}
	// PUT /contacts/attributes/{attributeCategory}/{attributeName}
	{
		failMode = false
		if _, err := client.Contacts.UpdateAttribute(ctx, "sample-id", "sample-id", brevo.ContactsUpdateAttributeParams{}); err != nil {
			t.Fatalf("Contacts.UpdateAttribute failed: %v", err)
		}
		if lastMethod != "PUT" {
			t.Fatalf("Contacts.UpdateAttribute: method=%s want %s", lastMethod, "PUT")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Contacts.UpdateAttribute: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.Contacts.UpdateAttribute(ctx, "sample-id", "sample-id", brevo.ContactsUpdateAttributeParams{}); err == nil {
			t.Fatalf("Contacts.UpdateAttribute: expected error in failMode")
		}
		failMode = false
		if _, err := client.Contacts.UpdateAttribute(ctx, "", "sample-id", brevo.ContactsUpdateAttributeParams{}); err == nil {
			t.Fatalf("Contacts.UpdateAttribute: expected error for invalid path param")
		}
		if _, err := client.Contacts.UpdateAttribute(ctx, "sample-id", "", brevo.ContactsUpdateAttributeParams{}); err == nil {
			t.Fatalf("Contacts.UpdateAttribute: expected error for invalid path param")
		}
	}
	// DELETE /contacts/attributes/{attributeCategory}/{attributeName}
	{
		failMode = false
		if _, err := client.Contacts.DeleteAttribute(ctx, "sample-id", "sample-id"); err != nil {
			t.Fatalf("Contacts.DeleteAttribute failed: %v", err)
		}
		if lastMethod != "DELETE" {
			t.Fatalf("Contacts.DeleteAttribute: method=%s want %s", lastMethod, "DELETE")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Contacts.DeleteAttribute: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.Contacts.DeleteAttribute(ctx, "sample-id", "sample-id"); err == nil {
			t.Fatalf("Contacts.DeleteAttribute: expected error in failMode")
		}
		failMode = false
		if _, err := client.Contacts.DeleteAttribute(ctx, "", "sample-id"); err == nil {
			t.Fatalf("Contacts.DeleteAttribute: expected error for invalid path param")
		}
		if _, err := client.Contacts.DeleteAttribute(ctx, "sample-id", ""); err == nil {
			t.Fatalf("Contacts.DeleteAttribute: expected error for invalid path param")
		}
	}
	// DELETE /contacts/attributes/{attributeType}/{multipleChoiceAttribute}/{multipleChoiceAttributeOption}
	{
		failMode = false
		if _, err := client.Contacts.DeleteMultiAttributeOption(ctx, "sample-id", "sample-id", "sample-id"); err != nil {
			t.Fatalf("Contacts.DeleteMultiAttributeOption failed: %v", err)
		}
		if lastMethod != "DELETE" {
			t.Fatalf("Contacts.DeleteMultiAttributeOption: method=%s want %s", lastMethod, "DELETE")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Contacts.DeleteMultiAttributeOption: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.Contacts.DeleteMultiAttributeOption(ctx, "sample-id", "sample-id", "sample-id"); err == nil {
			t.Fatalf("Contacts.DeleteMultiAttributeOption: expected error in failMode")
		}
		failMode = false
		if _, err := client.Contacts.DeleteMultiAttributeOption(ctx, "", "sample-id", "sample-id"); err == nil {
			t.Fatalf("Contacts.DeleteMultiAttributeOption: expected error for invalid path param")
		}
		if _, err := client.Contacts.DeleteMultiAttributeOption(ctx, "sample-id", "", "sample-id"); err == nil {
			t.Fatalf("Contacts.DeleteMultiAttributeOption: expected error for invalid path param")
		}
		if _, err := client.Contacts.DeleteMultiAttributeOption(ctx, "sample-id", "sample-id", ""); err == nil {
			t.Fatalf("Contacts.DeleteMultiAttributeOption: expected error for invalid path param")
		}
	}
	// POST /contacts/batch
	{
		failMode = false
		if _, err := client.Contacts.UpdateBatch(ctx, brevo.BatchUpdateContactsParams{Contacts: []brevo.BatchUpdateContactsParamsContactItem{{}}}); err != nil {
			t.Fatalf("Contacts.UpdateBatch failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("Contacts.UpdateBatch: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Contacts.UpdateBatch: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.Contacts.UpdateBatch(ctx, brevo.BatchUpdateContactsParams{Contacts: []brevo.BatchUpdateContactsParamsContactItem{{}}}); err == nil {
			t.Fatalf("Contacts.UpdateBatch: expected error in failMode")
		}
		failMode = false
	}
	// POST /contacts/doubleOptinConfirmation
	{
		failMode = false
		if _, err := client.Contacts.CreateDOI(ctx, brevo.CreateDOIContactParams{}); err != nil {
			t.Fatalf("Contacts.CreateDOI failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("Contacts.CreateDOI: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Contacts.CreateDOI: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.Contacts.CreateDOI(ctx, brevo.CreateDOIContactParams{}); err == nil {
			t.Fatalf("Contacts.CreateDOI: expected error in failMode")
		}
		failMode = false
	}
	// POST /contacts/export
	{
		failMode = false
		if _, _, err := client.Contacts.Export(ctx, brevo.ExportContactsParams{}); err != nil {
			t.Fatalf("Contacts.Export failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("Contacts.Export: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Contacts.Export: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Contacts.Export(ctx, brevo.ExportContactsParams{}); err == nil {
			t.Fatalf("Contacts.Export: expected error in failMode")
		}
		failMode = false
	}
	// GET /contacts/folders
	{
		failMode = false
		if _, _, err := client.Contacts.ListFolders(ctx, &brevo.ContactsListFoldersOptions{Limit: &intVal, Offset: &intVal, Sort: "val"}); err != nil {
			t.Fatalf("Contacts.ListFolders failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Contacts.ListFolders: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Contacts.ListFolders: unexpected partner-key header on %s", lastPath)
		}
		if _, _, err := client.Contacts.ListFolders(ctx, nil); err != nil {
			t.Fatalf("Contacts.ListFolders (nil opts) failed: %v", err)
		}
		failMode = true
		if _, _, err := client.Contacts.ListFolders(ctx, &brevo.ContactsListFoldersOptions{Limit: &intVal, Offset: &intVal, Sort: "val"}); err == nil {
			t.Fatalf("Contacts.ListFolders: expected error in failMode")
		}
		failMode = false
	}
	// POST /contacts/folders
	{
		failMode = false
		if _, _, err := client.Contacts.CreateFolder(ctx, brevo.CreateUpdateFolderParams{}); err != nil {
			t.Fatalf("Contacts.CreateFolder failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("Contacts.CreateFolder: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Contacts.CreateFolder: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Contacts.CreateFolder(ctx, brevo.CreateUpdateFolderParams{}); err == nil {
			t.Fatalf("Contacts.CreateFolder: expected error in failMode")
		}
		failMode = false
	}
	// GET /contacts/folders/{folderId}
	{
		failMode = false
		if _, _, err := client.Contacts.GetFolder(ctx, int64(42)); err != nil {
			t.Fatalf("Contacts.GetFolder failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Contacts.GetFolder: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Contacts.GetFolder: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Contacts.GetFolder(ctx, int64(42)); err == nil {
			t.Fatalf("Contacts.GetFolder: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Contacts.GetFolder(ctx, int64(0)); err == nil {
			t.Fatalf("Contacts.GetFolder: expected error for invalid path param")
		}
	}
	// PUT /contacts/folders/{folderId}
	{
		failMode = false
		if _, err := client.Contacts.UpdateFolder(ctx, int64(42), brevo.CreateUpdateFolderParams{}); err != nil {
			t.Fatalf("Contacts.UpdateFolder failed: %v", err)
		}
		if lastMethod != "PUT" {
			t.Fatalf("Contacts.UpdateFolder: method=%s want %s", lastMethod, "PUT")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Contacts.UpdateFolder: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.Contacts.UpdateFolder(ctx, int64(42), brevo.CreateUpdateFolderParams{}); err == nil {
			t.Fatalf("Contacts.UpdateFolder: expected error in failMode")
		}
		failMode = false
		if _, err := client.Contacts.UpdateFolder(ctx, int64(0), brevo.CreateUpdateFolderParams{}); err == nil {
			t.Fatalf("Contacts.UpdateFolder: expected error for invalid path param")
		}
	}
	// DELETE /contacts/folders/{folderId}
	{
		failMode = false
		if _, err := client.Contacts.DeleteFolder(ctx, int64(42)); err != nil {
			t.Fatalf("Contacts.DeleteFolder failed: %v", err)
		}
		if lastMethod != "DELETE" {
			t.Fatalf("Contacts.DeleteFolder: method=%s want %s", lastMethod, "DELETE")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Contacts.DeleteFolder: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.Contacts.DeleteFolder(ctx, int64(42)); err == nil {
			t.Fatalf("Contacts.DeleteFolder: expected error in failMode")
		}
		failMode = false
		if _, err := client.Contacts.DeleteFolder(ctx, int64(0)); err == nil {
			t.Fatalf("Contacts.DeleteFolder: expected error for invalid path param")
		}
	}
	// GET /contacts/folders/{folderId}/lists
	{
		failMode = false
		if _, _, err := client.Contacts.ListFolderLists(ctx, int64(42), &brevo.ContactsListFolderListsOptions{Limit: &intVal, Offset: &intVal, Sort: "val"}); err != nil {
			t.Fatalf("Contacts.ListFolderLists failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Contacts.ListFolderLists: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Contacts.ListFolderLists: unexpected partner-key header on %s", lastPath)
		}
		if _, _, err := client.Contacts.ListFolderLists(ctx, int64(42), nil); err != nil {
			t.Fatalf("Contacts.ListFolderLists (nil opts) failed: %v", err)
		}
		failMode = true
		if _, _, err := client.Contacts.ListFolderLists(ctx, int64(42), &brevo.ContactsListFolderListsOptions{Limit: &intVal, Offset: &intVal, Sort: "val"}); err == nil {
			t.Fatalf("Contacts.ListFolderLists: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Contacts.ListFolderLists(ctx, int64(0), &brevo.ContactsListFolderListsOptions{Limit: &intVal, Offset: &intVal, Sort: "val"}); err == nil {
			t.Fatalf("Contacts.ListFolderLists: expected error for invalid path param")
		}
	}
	// POST /contacts/import
	{
		failMode = false
		if _, _, err := client.Contacts.Import(ctx, brevo.ImportContactsParams{}); err != nil {
			t.Fatalf("Contacts.Import failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("Contacts.Import: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Contacts.Import: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Contacts.Import(ctx, brevo.ImportContactsParams{}); err == nil {
			t.Fatalf("Contacts.Import: expected error in failMode")
		}
		failMode = false
	}
	// GET /contacts/lists
	{
		failMode = false
		if _, _, err := client.Contacts.ListLists(ctx, &brevo.ContactsListListsOptions{Limit: &intVal, Offset: &intVal, Sort: "val"}); err != nil {
			t.Fatalf("Contacts.ListLists failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Contacts.ListLists: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Contacts.ListLists: unexpected partner-key header on %s", lastPath)
		}
		if _, _, err := client.Contacts.ListLists(ctx, nil); err != nil {
			t.Fatalf("Contacts.ListLists (nil opts) failed: %v", err)
		}
		failMode = true
		if _, _, err := client.Contacts.ListLists(ctx, &brevo.ContactsListListsOptions{Limit: &intVal, Offset: &intVal, Sort: "val"}); err == nil {
			t.Fatalf("Contacts.ListLists: expected error in failMode")
		}
		failMode = false
	}
	// POST /contacts/lists
	{
		failMode = false
		if _, _, err := client.Contacts.CreateList(ctx, brevo.ContactsCreateListParams{}); err != nil {
			t.Fatalf("Contacts.CreateList failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("Contacts.CreateList: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Contacts.CreateList: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Contacts.CreateList(ctx, brevo.ContactsCreateListParams{}); err == nil {
			t.Fatalf("Contacts.CreateList: expected error in failMode")
		}
		failMode = false
	}
	// GET /contacts/lists/{listId}
	{
		failMode = false
		if _, _, err := client.Contacts.GetList(ctx, int64(42), &brevo.ContactsGetListOptions{StartDate: "val", EndDate: "val"}); err != nil {
			t.Fatalf("Contacts.GetList failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Contacts.GetList: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Contacts.GetList: unexpected partner-key header on %s", lastPath)
		}
		if _, _, err := client.Contacts.GetList(ctx, int64(42), nil); err != nil {
			t.Fatalf("Contacts.GetList (nil opts) failed: %v", err)
		}
		failMode = true
		if _, _, err := client.Contacts.GetList(ctx, int64(42), &brevo.ContactsGetListOptions{StartDate: "val", EndDate: "val"}); err == nil {
			t.Fatalf("Contacts.GetList: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Contacts.GetList(ctx, int64(0), &brevo.ContactsGetListOptions{StartDate: "val", EndDate: "val"}); err == nil {
			t.Fatalf("Contacts.GetList: expected error for invalid path param")
		}
	}
	// PUT /contacts/lists/{listId}
	{
		failMode = false
		if _, err := client.Contacts.UpdateList(ctx, int64(42), brevo.ContactsUpdateListParams{}); err != nil {
			t.Fatalf("Contacts.UpdateList failed: %v", err)
		}
		if lastMethod != "PUT" {
			t.Fatalf("Contacts.UpdateList: method=%s want %s", lastMethod, "PUT")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Contacts.UpdateList: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.Contacts.UpdateList(ctx, int64(42), brevo.ContactsUpdateListParams{}); err == nil {
			t.Fatalf("Contacts.UpdateList: expected error in failMode")
		}
		failMode = false
		if _, err := client.Contacts.UpdateList(ctx, int64(0), brevo.ContactsUpdateListParams{}); err == nil {
			t.Fatalf("Contacts.UpdateList: expected error for invalid path param")
		}
	}
	// DELETE /contacts/lists/{listId}
	{
		failMode = false
		if _, err := client.Contacts.DeleteList(ctx, int64(42)); err != nil {
			t.Fatalf("Contacts.DeleteList failed: %v", err)
		}
		if lastMethod != "DELETE" {
			t.Fatalf("Contacts.DeleteList: method=%s want %s", lastMethod, "DELETE")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Contacts.DeleteList: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.Contacts.DeleteList(ctx, int64(42)); err == nil {
			t.Fatalf("Contacts.DeleteList: expected error in failMode")
		}
		failMode = false
		if _, err := client.Contacts.DeleteList(ctx, int64(0)); err == nil {
			t.Fatalf("Contacts.DeleteList: expected error for invalid path param")
		}
	}
	// GET /contacts/lists/{listId}/contacts
	{
		failMode = false
		if _, _, err := client.Contacts.ListContactsInList(ctx, int64(42), &brevo.ContactsListContactsInListOptions{ModifiedSince: "val", Limit: &intVal, Offset: &intVal, Sort: "val"}); err != nil {
			t.Fatalf("Contacts.ListContactsInList failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Contacts.ListContactsInList: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Contacts.ListContactsInList: unexpected partner-key header on %s", lastPath)
		}
		if _, _, err := client.Contacts.ListContactsInList(ctx, int64(42), nil); err != nil {
			t.Fatalf("Contacts.ListContactsInList (nil opts) failed: %v", err)
		}
		failMode = true
		if _, _, err := client.Contacts.ListContactsInList(ctx, int64(42), &brevo.ContactsListContactsInListOptions{ModifiedSince: "val", Limit: &intVal, Offset: &intVal, Sort: "val"}); err == nil {
			t.Fatalf("Contacts.ListContactsInList: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Contacts.ListContactsInList(ctx, int64(0), &brevo.ContactsListContactsInListOptions{ModifiedSince: "val", Limit: &intVal, Offset: &intVal, Sort: "val"}); err == nil {
			t.Fatalf("Contacts.ListContactsInList: expected error for invalid path param")
		}
	}
	// POST /contacts/lists/{listId}/contacts/add
	{
		failMode = false
		if _, _, err := client.Contacts.AddContactsToList(ctx, int64(42), brevo.ContactsAddContactsToListParams{}); err != nil {
			t.Fatalf("Contacts.AddContactsToList failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("Contacts.AddContactsToList: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Contacts.AddContactsToList: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Contacts.AddContactsToList(ctx, int64(42), brevo.ContactsAddContactsToListParams{}); err == nil {
			t.Fatalf("Contacts.AddContactsToList: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Contacts.AddContactsToList(ctx, int64(0), brevo.ContactsAddContactsToListParams{}); err == nil {
			t.Fatalf("Contacts.AddContactsToList: expected error for invalid path param")
		}
	}
	// POST /contacts/lists/{listId}/contacts/remove
	{
		failMode = false
		if _, _, err := client.Contacts.RemoveContactsFromList(ctx, int64(42), brevo.ContactsRemoveContactsFromListParams{}); err != nil {
			t.Fatalf("Contacts.RemoveContactsFromList failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("Contacts.RemoveContactsFromList: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Contacts.RemoveContactsFromList: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Contacts.RemoveContactsFromList(ctx, int64(42), brevo.ContactsRemoveContactsFromListParams{}); err == nil {
			t.Fatalf("Contacts.RemoveContactsFromList: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Contacts.RemoveContactsFromList(ctx, int64(0), brevo.ContactsRemoveContactsFromListParams{}); err == nil {
			t.Fatalf("Contacts.RemoveContactsFromList: expected error for invalid path param")
		}
	}
	// GET /contacts/segments
	{
		failMode = false
		if _, _, err := client.Contacts.ListSegments(ctx, &brevo.ContactsListSegmentsOptions{Limit: &intVal, Offset: &intVal, Sort: "val"}); err != nil {
			t.Fatalf("Contacts.ListSegments failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Contacts.ListSegments: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Contacts.ListSegments: unexpected partner-key header on %s", lastPath)
		}
		if _, _, err := client.Contacts.ListSegments(ctx, nil); err != nil {
			t.Fatalf("Contacts.ListSegments (nil opts) failed: %v", err)
		}
		failMode = true
		if _, _, err := client.Contacts.ListSegments(ctx, &brevo.ContactsListSegmentsOptions{Limit: &intVal, Offset: &intVal, Sort: "val"}); err == nil {
			t.Fatalf("Contacts.ListSegments: expected error in failMode")
		}
		failMode = false
	}
	// GET /contacts/consent-groups
	{
		failMode = false
		if _, _, err := client.ConsentGroups.List(ctx, &brevo.ConsentGroupListOptions{Limit: &intVal, Offset: &intVal, ID: &intVal, Name: "val", SignupMode: "val"}); err != nil {
			t.Fatalf("ConsentGroups.List failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("ConsentGroups.List: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("ConsentGroups.List: unexpected partner-key header on %s", lastPath)
		}
		if _, _, err := client.ConsentGroups.List(ctx, nil); err != nil {
			t.Fatalf("ConsentGroups.List (nil opts) failed: %v", err)
		}
		failMode = true
		if _, _, err := client.ConsentGroups.List(ctx, &brevo.ConsentGroupListOptions{Limit: &intVal, Offset: &intVal, ID: &intVal, Name: "val", SignupMode: "val"}); err == nil {
			t.Fatalf("ConsentGroups.List: expected error in failMode")
		}
		failMode = false
	}
	// POST /contacts/consent-groups
	{
		failMode = false
		if _, _, err := client.ConsentGroups.Create(ctx, brevo.CreateConsentGroupParams{}); err != nil {
			t.Fatalf("ConsentGroups.Create failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("ConsentGroups.Create: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("ConsentGroups.Create: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.ConsentGroups.Create(ctx, brevo.CreateConsentGroupParams{}); err == nil {
			t.Fatalf("ConsentGroups.Create: expected error in failMode")
		}
		failMode = false
	}
	// GET /contacts/consent-groups/{id}
	{
		failMode = false
		if _, _, err := client.ConsentGroups.Get(ctx, int64(42)); err != nil {
			t.Fatalf("ConsentGroups.Get failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("ConsentGroups.Get: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("ConsentGroups.Get: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.ConsentGroups.Get(ctx, int64(42)); err == nil {
			t.Fatalf("ConsentGroups.Get: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.ConsentGroups.Get(ctx, int64(0)); err == nil {
			t.Fatalf("ConsentGroups.Get: expected error for invalid path param")
		}
	}
	// PUT /contacts/consent-groups/{id}
	{
		failMode = false
		if _, _, err := client.ConsentGroups.Update(ctx, int64(42), brevo.UpdateConsentGroupParams{}); err != nil {
			t.Fatalf("ConsentGroups.Update failed: %v", err)
		}
		if lastMethod != "PUT" {
			t.Fatalf("ConsentGroups.Update: method=%s want %s", lastMethod, "PUT")
		}
		if lastPartnerKey != "" {
			t.Fatalf("ConsentGroups.Update: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.ConsentGroups.Update(ctx, int64(42), brevo.UpdateConsentGroupParams{}); err == nil {
			t.Fatalf("ConsentGroups.Update: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.ConsentGroups.Update(ctx, int64(0), brevo.UpdateConsentGroupParams{}); err == nil {
			t.Fatalf("ConsentGroups.Update: expected error for invalid path param")
		}
	}
	// DELETE /contacts/consent-groups/{id}
	{
		failMode = false
		if _, err := client.ConsentGroups.Delete(ctx, int64(42)); err != nil {
			t.Fatalf("ConsentGroups.Delete failed: %v", err)
		}
		if lastMethod != "DELETE" {
			t.Fatalf("ConsentGroups.Delete: method=%s want %s", lastMethod, "DELETE")
		}
		if lastPartnerKey != "" {
			t.Fatalf("ConsentGroups.Delete: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.ConsentGroups.Delete(ctx, int64(42)); err == nil {
			t.Fatalf("ConsentGroups.Delete: expected error in failMode")
		}
		failMode = false
		if _, err := client.ConsentGroups.Delete(ctx, int64(0)); err == nil {
			t.Fatalf("ConsentGroups.Delete: expected error for invalid path param")
		}
	}
	// GET /contacts/{identifier}
	{
		failMode = false
		if _, _, err := client.Contacts.Get(ctx, brevo.ContactEmail("user+test@brevo.example"), &brevo.ContactsGetOptions{IdentifierType: "val", StartDate: "val", EndDate: "val"}); err != nil {
			t.Fatalf("Contacts.Get failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Contacts.Get: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Contacts.Get: unexpected partner-key header on %s", lastPath)
		}
		if _, _, err := client.Contacts.Get(ctx, brevo.ContactEmail("user+test@brevo.example"), nil); err != nil {
			t.Fatalf("Contacts.Get (nil opts) failed: %v", err)
		}
		failMode = true
		if _, _, err := client.Contacts.Get(ctx, brevo.ContactEmail("user+test@brevo.example"), &brevo.ContactsGetOptions{IdentifierType: "val", StartDate: "val", EndDate: "val"}); err == nil {
			t.Fatalf("Contacts.Get: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Contacts.Get(ctx, brevo.ContactIdentifier{}, &brevo.ContactsGetOptions{IdentifierType: "val", StartDate: "val", EndDate: "val"}); err == nil {
			t.Fatalf("Contacts.Get: expected error for invalid path param")
		}
	}
	// PUT /contacts/{identifier}
	{
		failMode = false
		if _, err := client.Contacts.Update(ctx, brevo.ContactEmail("user+test@brevo.example"), brevo.UpdateContactParams{}, &brevo.ContactsUpdateOptions{IdentifierType: "val"}); err != nil {
			t.Fatalf("Contacts.Update failed: %v", err)
		}
		if lastMethod != "PUT" {
			t.Fatalf("Contacts.Update: method=%s want %s", lastMethod, "PUT")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Contacts.Update: unexpected partner-key header on %s", lastPath)
		}
		if _, err := client.Contacts.Update(ctx, brevo.ContactEmail("user+test@brevo.example"), brevo.UpdateContactParams{}, nil); err != nil {
			t.Fatalf("Contacts.Update (nil opts) failed: %v", err)
		}
		failMode = true
		if _, err := client.Contacts.Update(ctx, brevo.ContactEmail("user+test@brevo.example"), brevo.UpdateContactParams{}, &brevo.ContactsUpdateOptions{IdentifierType: "val"}); err == nil {
			t.Fatalf("Contacts.Update: expected error in failMode")
		}
		failMode = false
		if _, err := client.Contacts.Update(ctx, brevo.ContactIdentifier{}, brevo.UpdateContactParams{}, &brevo.ContactsUpdateOptions{IdentifierType: "val"}); err == nil {
			t.Fatalf("Contacts.Update: expected error for invalid path param")
		}
	}
	// DELETE /contacts/{identifier}
	{
		failMode = false
		if _, err := client.Contacts.Delete(ctx, brevo.ContactEmail("user+test@brevo.example"), &brevo.ContactsDeleteOptions{IdentifierType: "val"}); err != nil {
			t.Fatalf("Contacts.Delete failed: %v", err)
		}
		if lastMethod != "DELETE" {
			t.Fatalf("Contacts.Delete: method=%s want %s", lastMethod, "DELETE")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Contacts.Delete: unexpected partner-key header on %s", lastPath)
		}
		if _, err := client.Contacts.Delete(ctx, brevo.ContactEmail("user+test@brevo.example"), nil); err != nil {
			t.Fatalf("Contacts.Delete (nil opts) failed: %v", err)
		}
		failMode = true
		if _, err := client.Contacts.Delete(ctx, brevo.ContactEmail("user+test@brevo.example"), &brevo.ContactsDeleteOptions{IdentifierType: "val"}); err == nil {
			t.Fatalf("Contacts.Delete: expected error in failMode")
		}
		failMode = false
		if _, err := client.Contacts.Delete(ctx, brevo.ContactIdentifier{}, &brevo.ContactsDeleteOptions{IdentifierType: "val"}); err == nil {
			t.Fatalf("Contacts.Delete: expected error for invalid path param")
		}
	}
	// GET /contacts/{identifier}/campaignStats
	{
		failMode = false
		if _, _, err := client.Contacts.GetCampaignStats(ctx, brevo.ContactEmail("user+test@brevo.example"), &brevo.ContactsGetCampaignStatsOptions{StartDate: "val", EndDate: "val"}); err != nil {
			t.Fatalf("Contacts.GetCampaignStats failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Contacts.GetCampaignStats: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Contacts.GetCampaignStats: unexpected partner-key header on %s", lastPath)
		}
		if _, _, err := client.Contacts.GetCampaignStats(ctx, brevo.ContactEmail("user+test@brevo.example"), nil); err != nil {
			t.Fatalf("Contacts.GetCampaignStats (nil opts) failed: %v", err)
		}
		failMode = true
		if _, _, err := client.Contacts.GetCampaignStats(ctx, brevo.ContactEmail("user+test@brevo.example"), &brevo.ContactsGetCampaignStatsOptions{StartDate: "val", EndDate: "val"}); err == nil {
			t.Fatalf("Contacts.GetCampaignStats: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Contacts.GetCampaignStats(ctx, brevo.ContactIdentifier{}, &brevo.ContactsGetCampaignStatsOptions{StartDate: "val", EndDate: "val"}); err == nil {
			t.Fatalf("Contacts.GetCampaignStats: expected error for invalid path param")
		}
	}
	// POST /conversations/agentOnlinePing
	{
		failMode = false
		if _, err := client.Conversations.AgentOnlinePing(ctx, brevo.ConversationAgentOnlinePingParams{}); err != nil {
			t.Fatalf("Conversations.AgentOnlinePing failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("Conversations.AgentOnlinePing: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Conversations.AgentOnlinePing: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.Conversations.AgentOnlinePing(ctx, brevo.ConversationAgentOnlinePingParams{}); err == nil {
			t.Fatalf("Conversations.AgentOnlinePing: expected error in failMode")
		}
		failMode = false
	}
	// POST /conversations/messages
	{
		failMode = false
		if _, _, err := client.Conversations.CreateMessage(ctx, brevo.ConversationCreateMessageParams{}); err != nil {
			t.Fatalf("Conversations.CreateMessage failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("Conversations.CreateMessage: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Conversations.CreateMessage: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Conversations.CreateMessage(ctx, brevo.ConversationCreateMessageParams{}); err == nil {
			t.Fatalf("Conversations.CreateMessage: expected error in failMode")
		}
		failMode = false
	}
	// GET /conversations/messages/{id}
	{
		failMode = false
		if _, _, err := client.Conversations.GetMessage(ctx, "sample-id"); err != nil {
			t.Fatalf("Conversations.GetMessage failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Conversations.GetMessage: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Conversations.GetMessage: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Conversations.GetMessage(ctx, "sample-id"); err == nil {
			t.Fatalf("Conversations.GetMessage: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Conversations.GetMessage(ctx, ""); err == nil {
			t.Fatalf("Conversations.GetMessage: expected error for invalid path param")
		}
	}
	// PUT /conversations/messages/{id}
	{
		failMode = false
		if _, _, err := client.Conversations.UpdateMessage(ctx, "sample-id", brevo.ConversationUpdateMessageParams{}); err != nil {
			t.Fatalf("Conversations.UpdateMessage failed: %v", err)
		}
		if lastMethod != "PUT" {
			t.Fatalf("Conversations.UpdateMessage: method=%s want %s", lastMethod, "PUT")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Conversations.UpdateMessage: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Conversations.UpdateMessage(ctx, "sample-id", brevo.ConversationUpdateMessageParams{}); err == nil {
			t.Fatalf("Conversations.UpdateMessage: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Conversations.UpdateMessage(ctx, "", brevo.ConversationUpdateMessageParams{}); err == nil {
			t.Fatalf("Conversations.UpdateMessage: expected error for invalid path param")
		}
	}
	// DELETE /conversations/messages/{id}
	{
		failMode = false
		if _, err := client.Conversations.DeleteMessage(ctx, "sample-id"); err != nil {
			t.Fatalf("Conversations.DeleteMessage failed: %v", err)
		}
		if lastMethod != "DELETE" {
			t.Fatalf("Conversations.DeleteMessage: method=%s want %s", lastMethod, "DELETE")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Conversations.DeleteMessage: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.Conversations.DeleteMessage(ctx, "sample-id"); err == nil {
			t.Fatalf("Conversations.DeleteMessage: expected error in failMode")
		}
		failMode = false
		if _, err := client.Conversations.DeleteMessage(ctx, ""); err == nil {
			t.Fatalf("Conversations.DeleteMessage: expected error for invalid path param")
		}
	}
	// POST /conversations/pushedMessages
	{
		failMode = false
		if _, _, err := client.Conversations.CreatePushedMessage(ctx, brevo.ConversationCreatePushedMessageParams{}); err != nil {
			t.Fatalf("Conversations.CreatePushedMessage failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("Conversations.CreatePushedMessage: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Conversations.CreatePushedMessage: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Conversations.CreatePushedMessage(ctx, brevo.ConversationCreatePushedMessageParams{}); err == nil {
			t.Fatalf("Conversations.CreatePushedMessage: expected error in failMode")
		}
		failMode = false
	}
	// GET /conversations/pushedMessages/{id}
	{
		failMode = false
		if _, _, err := client.Conversations.GetPushedMessage(ctx, "sample-id"); err != nil {
			t.Fatalf("Conversations.GetPushedMessage failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Conversations.GetPushedMessage: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Conversations.GetPushedMessage: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Conversations.GetPushedMessage(ctx, "sample-id"); err == nil {
			t.Fatalf("Conversations.GetPushedMessage: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Conversations.GetPushedMessage(ctx, ""); err == nil {
			t.Fatalf("Conversations.GetPushedMessage: expected error for invalid path param")
		}
	}
	// PUT /conversations/pushedMessages/{id}
	{
		failMode = false
		if _, _, err := client.Conversations.UpdatePushedMessage(ctx, "sample-id", brevo.ConversationUpdatePushedMessageParams{}); err != nil {
			t.Fatalf("Conversations.UpdatePushedMessage failed: %v", err)
		}
		if lastMethod != "PUT" {
			t.Fatalf("Conversations.UpdatePushedMessage: method=%s want %s", lastMethod, "PUT")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Conversations.UpdatePushedMessage: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Conversations.UpdatePushedMessage(ctx, "sample-id", brevo.ConversationUpdatePushedMessageParams{}); err == nil {
			t.Fatalf("Conversations.UpdatePushedMessage: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Conversations.UpdatePushedMessage(ctx, "", brevo.ConversationUpdatePushedMessageParams{}); err == nil {
			t.Fatalf("Conversations.UpdatePushedMessage: expected error for invalid path param")
		}
	}
	// DELETE /conversations/pushedMessages/{id}
	{
		failMode = false
		if _, err := client.Conversations.DeletePushedMessage(ctx, "sample-id"); err != nil {
			t.Fatalf("Conversations.DeletePushedMessage failed: %v", err)
		}
		if lastMethod != "DELETE" {
			t.Fatalf("Conversations.DeletePushedMessage: method=%s want %s", lastMethod, "DELETE")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Conversations.DeletePushedMessage: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.Conversations.DeletePushedMessage(ctx, "sample-id"); err == nil {
			t.Fatalf("Conversations.DeletePushedMessage: expected error in failMode")
		}
		failMode = false
		if _, err := client.Conversations.DeletePushedMessage(ctx, ""); err == nil {
			t.Fatalf("Conversations.DeletePushedMessage: expected error for invalid path param")
		}
	}
	// PUT /conversations/visitorGroup
	{
		failMode = false
		if _, _, err := client.Conversations.AssignVisitorGroup(ctx, brevo.ConversationAssignVisitorGroupParams{}); err != nil {
			t.Fatalf("Conversations.AssignVisitorGroup failed: %v", err)
		}
		if lastMethod != "PUT" {
			t.Fatalf("Conversations.AssignVisitorGroup: method=%s want %s", lastMethod, "PUT")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Conversations.AssignVisitorGroup: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Conversations.AssignVisitorGroup(ctx, brevo.ConversationAssignVisitorGroupParams{}); err == nil {
			t.Fatalf("Conversations.AssignVisitorGroup: expected error in failMode")
		}
		failMode = false
	}
	// GET /categories
	{
		failMode = false
		if _, _, err := client.Ecommerce.ListCategories(ctx, &brevo.EcommerceListCategoriesOptions{Limit: &intVal, Offset: &intVal, Sort: "val", IDs: []string{"a"}, Name: "val", ModifiedSince: "val", CreatedSince: "val", IsDeleted: "val"}); err != nil {
			t.Fatalf("Ecommerce.ListCategories failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Ecommerce.ListCategories: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Ecommerce.ListCategories: unexpected partner-key header on %s", lastPath)
		}
		if _, _, err := client.Ecommerce.ListCategories(ctx, nil); err != nil {
			t.Fatalf("Ecommerce.ListCategories (nil opts) failed: %v", err)
		}
		failMode = true
		if _, _, err := client.Ecommerce.ListCategories(ctx, &brevo.EcommerceListCategoriesOptions{Limit: &intVal, Offset: &intVal, Sort: "val", IDs: []string{"a"}, Name: "val", ModifiedSince: "val", CreatedSince: "val", IsDeleted: "val"}); err == nil {
			t.Fatalf("Ecommerce.ListCategories: expected error in failMode")
		}
		failMode = false
	}
	// POST /categories
	{
		failMode = false
		if _, _, err := client.Ecommerce.UpsertCategory(ctx, brevo.EcommerceUpsertCategoryParams{}); err != nil {
			t.Fatalf("Ecommerce.UpsertCategory failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("Ecommerce.UpsertCategory: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Ecommerce.UpsertCategory: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Ecommerce.UpsertCategory(ctx, brevo.EcommerceUpsertCategoryParams{}); err == nil {
			t.Fatalf("Ecommerce.UpsertCategory: expected error in failMode")
		}
		failMode = false
	}
	// POST /categories/batch
	{
		failMode = false
		if _, _, err := client.Ecommerce.UpsertCategoriesBatch(ctx, brevo.EcommerceUpsertCategoriesBatchParams{Categories: []brevo.EcommerceUpsertCategoriesParamsCategoryItem{{}}}); err != nil {
			t.Fatalf("Ecommerce.UpsertCategoriesBatch failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("Ecommerce.UpsertCategoriesBatch: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Ecommerce.UpsertCategoriesBatch: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Ecommerce.UpsertCategoriesBatch(ctx, brevo.EcommerceUpsertCategoriesBatchParams{Categories: []brevo.EcommerceUpsertCategoriesParamsCategoryItem{{}}}); err == nil {
			t.Fatalf("Ecommerce.UpsertCategoriesBatch: expected error in failMode")
		}
		failMode = false
	}
	// GET /categories/{id}
	{
		failMode = false
		if _, _, err := client.Ecommerce.GetCategory(ctx, "sample-id"); err != nil {
			t.Fatalf("Ecommerce.GetCategory failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Ecommerce.GetCategory: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Ecommerce.GetCategory: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Ecommerce.GetCategory(ctx, "sample-id"); err == nil {
			t.Fatalf("Ecommerce.GetCategory: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Ecommerce.GetCategory(ctx, ""); err == nil {
			t.Fatalf("Ecommerce.GetCategory: expected error for invalid path param")
		}
	}
	// GET /couponCollections
	{
		failMode = false
		if _, _, err := client.Coupons.ListCollections(ctx, &brevo.CouponsListCollectionsOptions{Limit: &intVal, Offset: &intVal, Sort: "val", SortBy: "val"}); err != nil {
			t.Fatalf("Coupons.ListCollections failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Coupons.ListCollections: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Coupons.ListCollections: unexpected partner-key header on %s", lastPath)
		}
		if _, _, err := client.Coupons.ListCollections(ctx, nil); err != nil {
			t.Fatalf("Coupons.ListCollections (nil opts) failed: %v", err)
		}
		failMode = true
		if _, _, err := client.Coupons.ListCollections(ctx, &brevo.CouponsListCollectionsOptions{Limit: &intVal, Offset: &intVal, Sort: "val", SortBy: "val"}); err == nil {
			t.Fatalf("Coupons.ListCollections: expected error in failMode")
		}
		failMode = false
	}
	// POST /couponCollections
	{
		failMode = false
		if _, _, err := client.Coupons.CreateCollection(ctx, brevo.CouponsCreateCollectionParams{}); err != nil {
			t.Fatalf("Coupons.CreateCollection failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("Coupons.CreateCollection: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Coupons.CreateCollection: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Coupons.CreateCollection(ctx, brevo.CouponsCreateCollectionParams{}); err == nil {
			t.Fatalf("Coupons.CreateCollection: expected error in failMode")
		}
		failMode = false
	}
	// GET /couponCollections/{id}
	{
		failMode = false
		if _, _, err := client.Coupons.GetCollection(ctx, "sample-id"); err != nil {
			t.Fatalf("Coupons.GetCollection failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Coupons.GetCollection: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Coupons.GetCollection: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Coupons.GetCollection(ctx, "sample-id"); err == nil {
			t.Fatalf("Coupons.GetCollection: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Coupons.GetCollection(ctx, ""); err == nil {
			t.Fatalf("Coupons.GetCollection: expected error for invalid path param")
		}
	}
	// PATCH /couponCollections/{id}
	{
		failMode = false
		if _, _, err := client.Coupons.UpdateCollection(ctx, "sample-id", brevo.CouponsUpdateCollectionParams{}); err != nil {
			t.Fatalf("Coupons.UpdateCollection failed: %v", err)
		}
		if lastMethod != "PATCH" {
			t.Fatalf("Coupons.UpdateCollection: method=%s want %s", lastMethod, "PATCH")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Coupons.UpdateCollection: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Coupons.UpdateCollection(ctx, "sample-id", brevo.CouponsUpdateCollectionParams{}); err == nil {
			t.Fatalf("Coupons.UpdateCollection: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Coupons.UpdateCollection(ctx, "", brevo.CouponsUpdateCollectionParams{}); err == nil {
			t.Fatalf("Coupons.UpdateCollection: expected error for invalid path param")
		}
	}
	// POST /coupons
	{
		failMode = false
		if _, err := client.Coupons.Create(ctx, brevo.CouponsCreateParams{}); err != nil {
			t.Fatalf("Coupons.Create failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("Coupons.Create: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Coupons.Create: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.Coupons.Create(ctx, brevo.CouponsCreateParams{}); err == nil {
			t.Fatalf("Coupons.Create: expected error in failMode")
		}
		failMode = false
	}
	// POST /ecommerce/activate
	{
		failMode = false
		if _, err := client.Ecommerce.Activate(ctx); err != nil {
			t.Fatalf("Ecommerce.Activate failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("Ecommerce.Activate: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Ecommerce.Activate: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.Ecommerce.Activate(ctx); err == nil {
			t.Fatalf("Ecommerce.Activate: expected error in failMode")
		}
		failMode = false
	}
	// GET /ecommerce/attribution/metrics
	{
		failMode = false
		if _, _, err := client.Ecommerce.GetAttributionMetrics(ctx, &brevo.EcommerceGetAttributionMetricsOptions{PeriodFrom: "val", PeriodTo: "val", EmailCampaignID: []string{"a"}, SMSCampaignID: []string{"a"}, AutomationWorkflowEmailID: []string{"a"}, AutomationWorkflowSMSID: []string{"a"}}); err != nil {
			t.Fatalf("Ecommerce.GetAttributionMetrics failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Ecommerce.GetAttributionMetrics: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Ecommerce.GetAttributionMetrics: unexpected partner-key header on %s", lastPath)
		}
		if _, _, err := client.Ecommerce.GetAttributionMetrics(ctx, nil); err != nil {
			t.Fatalf("Ecommerce.GetAttributionMetrics (nil opts) failed: %v", err)
		}
		failMode = true
		if _, _, err := client.Ecommerce.GetAttributionMetrics(ctx, &brevo.EcommerceGetAttributionMetricsOptions{PeriodFrom: "val", PeriodTo: "val", EmailCampaignID: []string{"a"}, SMSCampaignID: []string{"a"}, AutomationWorkflowEmailID: []string{"a"}, AutomationWorkflowSMSID: []string{"a"}}); err == nil {
			t.Fatalf("Ecommerce.GetAttributionMetrics: expected error in failMode")
		}
		failMode = false
	}
	// GET /ecommerce/attribution/metrics/{conversionSource}/{conversionSourceId}
	{
		failMode = false
		if _, _, err := client.Ecommerce.GetSourceMetrics(ctx, "sample-id", "sample-id"); err != nil {
			t.Fatalf("Ecommerce.GetSourceMetrics failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Ecommerce.GetSourceMetrics: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Ecommerce.GetSourceMetrics: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Ecommerce.GetSourceMetrics(ctx, "sample-id", "sample-id"); err == nil {
			t.Fatalf("Ecommerce.GetSourceMetrics: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Ecommerce.GetSourceMetrics(ctx, "", "sample-id"); err == nil {
			t.Fatalf("Ecommerce.GetSourceMetrics: expected error for invalid path param")
		}
		if _, _, err := client.Ecommerce.GetSourceMetrics(ctx, "sample-id", ""); err == nil {
			t.Fatalf("Ecommerce.GetSourceMetrics: expected error for invalid path param")
		}
	}
	// GET /ecommerce/attribution/products/{conversionSource}/{conversionSourceId}
	{
		failMode = false
		if _, _, err := client.Ecommerce.GetSourceProducts(ctx, "sample-id", "sample-id"); err != nil {
			t.Fatalf("Ecommerce.GetSourceProducts failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Ecommerce.GetSourceProducts: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Ecommerce.GetSourceProducts: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Ecommerce.GetSourceProducts(ctx, "sample-id", "sample-id"); err == nil {
			t.Fatalf("Ecommerce.GetSourceProducts: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Ecommerce.GetSourceProducts(ctx, "", "sample-id"); err == nil {
			t.Fatalf("Ecommerce.GetSourceProducts: expected error for invalid path param")
		}
		if _, _, err := client.Ecommerce.GetSourceProducts(ctx, "sample-id", ""); err == nil {
			t.Fatalf("Ecommerce.GetSourceProducts: expected error for invalid path param")
		}
	}
	// GET /ecommerce/config/displayCurrency
	{
		failMode = false
		if _, _, err := client.Ecommerce.GetDisplayCurrency(ctx); err != nil {
			t.Fatalf("Ecommerce.GetDisplayCurrency failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Ecommerce.GetDisplayCurrency: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Ecommerce.GetDisplayCurrency: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Ecommerce.GetDisplayCurrency(ctx); err == nil {
			t.Fatalf("Ecommerce.GetDisplayCurrency: expected error in failMode")
		}
		failMode = false
	}
	// POST /ecommerce/config/displayCurrency
	{
		failMode = false
		if _, _, err := client.Ecommerce.SetDisplayCurrency(ctx, brevo.EcommerceSetDisplayCurrencyParams{}); err != nil {
			t.Fatalf("Ecommerce.SetDisplayCurrency failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("Ecommerce.SetDisplayCurrency: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Ecommerce.SetDisplayCurrency: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Ecommerce.SetDisplayCurrency(ctx, brevo.EcommerceSetDisplayCurrencyParams{}); err == nil {
			t.Fatalf("Ecommerce.SetDisplayCurrency: expected error in failMode")
		}
		failMode = false
	}
	// GET /orders
	{
		failMode = false
		if _, _, err := client.Ecommerce.ListOrders(ctx, &brevo.EcommerceListOrdersOptions{Limit: &intVal, Offset: &intVal, Sort: "val", SecondarySortByModifiedAt: &boolVal, ModifiedSince: "val", CreatedSince: "val"}); err != nil {
			t.Fatalf("Ecommerce.ListOrders failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Ecommerce.ListOrders: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Ecommerce.ListOrders: unexpected partner-key header on %s", lastPath)
		}
		if _, _, err := client.Ecommerce.ListOrders(ctx, nil); err != nil {
			t.Fatalf("Ecommerce.ListOrders (nil opts) failed: %v", err)
		}
		failMode = true
		if _, _, err := client.Ecommerce.ListOrders(ctx, &brevo.EcommerceListOrdersOptions{Limit: &intVal, Offset: &intVal, Sort: "val", SecondarySortByModifiedAt: &boolVal, ModifiedSince: "val", CreatedSince: "val"}); err == nil {
			t.Fatalf("Ecommerce.ListOrders: expected error in failMode")
		}
		failMode = false
	}
	// POST /orders/status
	{
		failMode = false
		if _, err := client.Ecommerce.CreateOrder(ctx, brevo.OrderParams{}); err != nil {
			t.Fatalf("Ecommerce.CreateOrder failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("Ecommerce.CreateOrder: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Ecommerce.CreateOrder: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.Ecommerce.CreateOrder(ctx, brevo.OrderParams{}); err == nil {
			t.Fatalf("Ecommerce.CreateOrder: expected error in failMode")
		}
		failMode = false
	}
	// POST /orders/status/batch
	{
		failMode = false
		if _, _, err := client.Ecommerce.CreateOrdersBatch(ctx, brevo.EcommerceCreateOrdersBatchParams{Orders: []brevo.OrderParams{{}}}); err != nil {
			t.Fatalf("Ecommerce.CreateOrdersBatch failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("Ecommerce.CreateOrdersBatch: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Ecommerce.CreateOrdersBatch: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Ecommerce.CreateOrdersBatch(ctx, brevo.EcommerceCreateOrdersBatchParams{Orders: []brevo.OrderParams{{}}}); err == nil {
			t.Fatalf("Ecommerce.CreateOrdersBatch: expected error in failMode")
		}
		failMode = false
	}
	// POST /payments/requests
	{
		failMode = false
		if _, _, err := client.Payments.Create(ctx, brevo.PaymentsCreateParams{}); err != nil {
			t.Fatalf("Payments.Create failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("Payments.Create: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Payments.Create: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Payments.Create(ctx, brevo.PaymentsCreateParams{}); err == nil {
			t.Fatalf("Payments.Create: expected error in failMode")
		}
		failMode = false
	}
	// GET /payments/requests/{id}
	{
		failMode = false
		if _, _, err := client.Payments.Get(ctx, "sample-id"); err != nil {
			t.Fatalf("Payments.Get failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Payments.Get: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Payments.Get: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Payments.Get(ctx, "sample-id"); err == nil {
			t.Fatalf("Payments.Get: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Payments.Get(ctx, ""); err == nil {
			t.Fatalf("Payments.Get: expected error for invalid path param")
		}
	}
	// DELETE /payments/requests/{id}
	{
		failMode = false
		if _, err := client.Payments.Delete(ctx, "sample-id"); err != nil {
			t.Fatalf("Payments.Delete failed: %v", err)
		}
		if lastMethod != "DELETE" {
			t.Fatalf("Payments.Delete: method=%s want %s", lastMethod, "DELETE")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Payments.Delete: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.Payments.Delete(ctx, "sample-id"); err == nil {
			t.Fatalf("Payments.Delete: expected error in failMode")
		}
		failMode = false
		if _, err := client.Payments.Delete(ctx, ""); err == nil {
			t.Fatalf("Payments.Delete: expected error for invalid path param")
		}
	}
	// GET /products
	{
		failMode = false
		if _, _, err := client.Ecommerce.ListProducts(ctx, &brevo.EcommerceListProductsOptions{Limit: &intVal, Offset: &intVal, Sort: "val", IDs: []string{"a"}, Search: "val", Name: "val", PriceLte: "val", PriceGte: "val", PriceLt: "val", PriceGt: "val", PriceEq: "val", PriceNe: "val", AlternativePriceLte: "val", AlternativePriceGte: "val", AlternativePriceLt: "val", AlternativePriceGt: "val", AlternativePriceEq: "val", AlternativePriceNe: "val", Categories: []string{"a"}, ModifiedSince: "val", CreatedSince: "val", SortByField: "val", IsDeleted: "val"}); err != nil {
			t.Fatalf("Ecommerce.ListProducts failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Ecommerce.ListProducts: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Ecommerce.ListProducts: unexpected partner-key header on %s", lastPath)
		}
		if _, _, err := client.Ecommerce.ListProducts(ctx, nil); err != nil {
			t.Fatalf("Ecommerce.ListProducts (nil opts) failed: %v", err)
		}
		failMode = true
		if _, _, err := client.Ecommerce.ListProducts(ctx, &brevo.EcommerceListProductsOptions{Limit: &intVal, Offset: &intVal, Sort: "val", IDs: []string{"a"}, Search: "val", Name: "val", PriceLte: "val", PriceGte: "val", PriceLt: "val", PriceGt: "val", PriceEq: "val", PriceNe: "val", AlternativePriceLte: "val", AlternativePriceGte: "val", AlternativePriceLt: "val", AlternativePriceGt: "val", AlternativePriceEq: "val", AlternativePriceNe: "val", Categories: []string{"a"}, ModifiedSince: "val", CreatedSince: "val", SortByField: "val", IsDeleted: "val"}); err == nil {
			t.Fatalf("Ecommerce.ListProducts: expected error in failMode")
		}
		failMode = false
	}
	// POST /products
	{
		failMode = false
		if _, _, err := client.Ecommerce.UpsertProduct(ctx, brevo.EcommerceUpsertProductParams{}); err != nil {
			t.Fatalf("Ecommerce.UpsertProduct failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("Ecommerce.UpsertProduct: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Ecommerce.UpsertProduct: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Ecommerce.UpsertProduct(ctx, brevo.EcommerceUpsertProductParams{}); err == nil {
			t.Fatalf("Ecommerce.UpsertProduct: expected error in failMode")
		}
		failMode = false
	}
	// POST /products/batch
	{
		failMode = false
		if _, _, err := client.Ecommerce.UpsertProductsBatch(ctx, brevo.EcommerceUpsertProductsBatchParams{Products: []brevo.EcommerceUpsertProductsBatchParamsProductItem{{}}}); err != nil {
			t.Fatalf("Ecommerce.UpsertProductsBatch failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("Ecommerce.UpsertProductsBatch: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Ecommerce.UpsertProductsBatch: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Ecommerce.UpsertProductsBatch(ctx, brevo.EcommerceUpsertProductsBatchParams{Products: []brevo.EcommerceUpsertProductsBatchParamsProductItem{{}}}); err == nil {
			t.Fatalf("Ecommerce.UpsertProductsBatch: expected error in failMode")
		}
		failMode = false
	}
	// GET /products/{id}
	{
		failMode = false
		if _, _, err := client.Ecommerce.GetProduct(ctx, "sample-id"); err != nil {
			t.Fatalf("Ecommerce.GetProduct failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Ecommerce.GetProduct: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Ecommerce.GetProduct: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Ecommerce.GetProduct(ctx, "sample-id"); err == nil {
			t.Fatalf("Ecommerce.GetProduct: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Ecommerce.GetProduct(ctx, ""); err == nil {
			t.Fatalf("Ecommerce.GetProduct: expected error for invalid path param")
		}
	}
	// POST /products/{id}/alerts/{type}
	{
		failMode = false
		if _, err := client.Ecommerce.CreateProductAlert(ctx, "sample-id", "sample-id", brevo.EcommerceCreateProductAlertParams{}); err != nil {
			t.Fatalf("Ecommerce.CreateProductAlert failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("Ecommerce.CreateProductAlert: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Ecommerce.CreateProductAlert: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.Ecommerce.CreateProductAlert(ctx, "sample-id", "sample-id", brevo.EcommerceCreateProductAlertParams{}); err == nil {
			t.Fatalf("Ecommerce.CreateProductAlert: expected error in failMode")
		}
		failMode = false
		if _, err := client.Ecommerce.CreateProductAlert(ctx, "", "sample-id", brevo.EcommerceCreateProductAlertParams{}); err == nil {
			t.Fatalf("Ecommerce.CreateProductAlert: expected error for invalid path param")
		}
		if _, err := client.Ecommerce.CreateProductAlert(ctx, "sample-id", "", brevo.EcommerceCreateProductAlertParams{}); err == nil {
			t.Fatalf("Ecommerce.CreateProductAlert: expected error for invalid path param")
		}
	}
	// GET /wishlists
	{
		failMode = false
		if _, _, err := client.Ecommerce.ListWishlists(ctx, &brevo.EcommerceListWishlistsOptions{EmailID: "val", PhoneID: "val", ExtID: "val", StoreID: "val"}); err != nil {
			t.Fatalf("Ecommerce.ListWishlists failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Ecommerce.ListWishlists: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Ecommerce.ListWishlists: unexpected partner-key header on %s", lastPath)
		}
		if _, _, err := client.Ecommerce.ListWishlists(ctx, nil); err != nil {
			t.Fatalf("Ecommerce.ListWishlists (nil opts) failed: %v", err)
		}
		failMode = true
		if _, _, err := client.Ecommerce.ListWishlists(ctx, &brevo.EcommerceListWishlistsOptions{EmailID: "val", PhoneID: "val", ExtID: "val", StoreID: "val"}); err == nil {
			t.Fatalf("Ecommerce.ListWishlists: expected error in failMode")
		}
		failMode = false
	}
	// POST /wishlists/batch
	{
		failMode = false
		if _, err := client.Ecommerce.UpsertWishlistsBatch(ctx, brevo.EcommerceUpsertWishlistsBatchParams{Wishlists: []brevo.EcommerceUpsertWishlistsParamsWishlistItem{{}}}); err != nil {
			t.Fatalf("Ecommerce.UpsertWishlistsBatch failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("Ecommerce.UpsertWishlistsBatch: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Ecommerce.UpsertWishlistsBatch: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.Ecommerce.UpsertWishlistsBatch(ctx, brevo.EcommerceUpsertWishlistsBatchParams{Wishlists: []brevo.EcommerceUpsertWishlistsParamsWishlistItem{{}}}); err == nil {
			t.Fatalf("Ecommerce.UpsertWishlistsBatch: expected error in failMode")
		}
		failMode = false
	}
	// PUT /wishlists/{id}
	{
		failMode = false
		if _, err := client.Ecommerce.UpsertWishlist(ctx, "sample-id", brevo.WishlistParams{}); err != nil {
			t.Fatalf("Ecommerce.UpsertWishlist failed: %v", err)
		}
		if lastMethod != "PUT" {
			t.Fatalf("Ecommerce.UpsertWishlist: method=%s want %s", lastMethod, "PUT")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Ecommerce.UpsertWishlist: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.Ecommerce.UpsertWishlist(ctx, "sample-id", brevo.WishlistParams{}); err == nil {
			t.Fatalf("Ecommerce.UpsertWishlist: expected error in failMode")
		}
		failMode = false
		if _, err := client.Ecommerce.UpsertWishlist(ctx, "", brevo.WishlistParams{}); err == nil {
			t.Fatalf("Ecommerce.UpsertWishlist: expected error for invalid path param")
		}
	}
	// DELETE /wishlists/{id}
	{
		failMode = false
		if _, err := client.Ecommerce.DeleteWishlist(ctx, "sample-id", &brevo.EcommerceDeleteWishlistOptions{StoreID: "val"}); err != nil {
			t.Fatalf("Ecommerce.DeleteWishlist failed: %v", err)
		}
		if lastMethod != "DELETE" {
			t.Fatalf("Ecommerce.DeleteWishlist: method=%s want %s", lastMethod, "DELETE")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Ecommerce.DeleteWishlist: unexpected partner-key header on %s", lastPath)
		}
		if _, err := client.Ecommerce.DeleteWishlist(ctx, "sample-id", nil); err != nil {
			t.Fatalf("Ecommerce.DeleteWishlist (nil opts) failed: %v", err)
		}
		failMode = true
		if _, err := client.Ecommerce.DeleteWishlist(ctx, "sample-id", &brevo.EcommerceDeleteWishlistOptions{StoreID: "val"}); err == nil {
			t.Fatalf("Ecommerce.DeleteWishlist: expected error in failMode")
		}
		failMode = false
		if _, err := client.Ecommerce.DeleteWishlist(ctx, "", &brevo.EcommerceDeleteWishlistOptions{StoreID: "val"}); err == nil {
			t.Fatalf("Ecommerce.DeleteWishlist: expected error for invalid path param")
		}
	}
	// POST /wishlists/{id}/items
	{
		failMode = false
		if _, err := client.Ecommerce.AddWishlistItem(ctx, "sample-id", brevo.EcommerceAddWishlistItemParams{}); err != nil {
			t.Fatalf("Ecommerce.AddWishlistItem failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("Ecommerce.AddWishlistItem: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Ecommerce.AddWishlistItem: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.Ecommerce.AddWishlistItem(ctx, "sample-id", brevo.EcommerceAddWishlistItemParams{}); err == nil {
			t.Fatalf("Ecommerce.AddWishlistItem: expected error in failMode")
		}
		failMode = false
		if _, err := client.Ecommerce.AddWishlistItem(ctx, "", brevo.EcommerceAddWishlistItemParams{}); err == nil {
			t.Fatalf("Ecommerce.AddWishlistItem: expected error for invalid path param")
		}
	}
	// DELETE /wishlists/{id}/items/{productId}
	{
		failMode = false
		if _, err := client.Ecommerce.RemoveWishlistItem(ctx, "sample-id", "sample-id", &brevo.EcommerceRemoveWishlistItemOptions{VariantID: "val", StoreID: "val"}); err != nil {
			t.Fatalf("Ecommerce.RemoveWishlistItem failed: %v", err)
		}
		if lastMethod != "DELETE" {
			t.Fatalf("Ecommerce.RemoveWishlistItem: method=%s want %s", lastMethod, "DELETE")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Ecommerce.RemoveWishlistItem: unexpected partner-key header on %s", lastPath)
		}
		if _, err := client.Ecommerce.RemoveWishlistItem(ctx, "sample-id", "sample-id", nil); err != nil {
			t.Fatalf("Ecommerce.RemoveWishlistItem (nil opts) failed: %v", err)
		}
		failMode = true
		if _, err := client.Ecommerce.RemoveWishlistItem(ctx, "sample-id", "sample-id", &brevo.EcommerceRemoveWishlistItemOptions{VariantID: "val", StoreID: "val"}); err == nil {
			t.Fatalf("Ecommerce.RemoveWishlistItem: expected error in failMode")
		}
		failMode = false
		if _, err := client.Ecommerce.RemoveWishlistItem(ctx, "", "sample-id", &brevo.EcommerceRemoveWishlistItemOptions{VariantID: "val", StoreID: "val"}); err == nil {
			t.Fatalf("Ecommerce.RemoveWishlistItem: expected error for invalid path param")
		}
		if _, err := client.Ecommerce.RemoveWishlistItem(ctx, "sample-id", "", &brevo.EcommerceRemoveWishlistItemOptions{VariantID: "val", StoreID: "val"}); err == nil {
			t.Fatalf("Ecommerce.RemoveWishlistItem: expected error for invalid path param")
		}
	}
	// GET /events
	{
		failMode = false
		if _, _, err := client.Events.List(ctx, &brevo.EventsListOptions{ContactID: []string{"a"}, EventName: []string{"a"}, ObjectType: []string{"a"}, StartDate: "val", EndDate: "val", Limit: &intVal, Offset: &intVal}); err != nil {
			t.Fatalf("Events.List failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Events.List: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Events.List: unexpected partner-key header on %s", lastPath)
		}
		if _, _, err := client.Events.List(ctx, nil); err != nil {
			t.Fatalf("Events.List (nil opts) failed: %v", err)
		}
		failMode = true
		if _, _, err := client.Events.List(ctx, &brevo.EventsListOptions{ContactID: []string{"a"}, EventName: []string{"a"}, ObjectType: []string{"a"}, StartDate: "val", EndDate: "val", Limit: &intVal, Offset: &intVal}); err == nil {
			t.Fatalf("Events.List: expected error in failMode")
		}
		failMode = false
	}
	// POST /events
	{
		failMode = false
		if _, err := client.Events.Track(ctx, brevo.TrackEventParams{}); err != nil {
			t.Fatalf("Events.Track failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("Events.Track: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Events.Track: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.Events.Track(ctx, brevo.TrackEventParams{}); err == nil {
			t.Fatalf("Events.Track: expected error in failMode")
		}
		failMode = false
	}
	// POST /events/batch
	{
		failMode = false
		if _, _, err := client.Events.TrackBatch(ctx, brevo.TrackEventsBatchParams{Events: []brevo.TrackEventsBatchParamsEventItem{{}}}); err != nil {
			t.Fatalf("Events.TrackBatch failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("Events.TrackBatch: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Events.TrackBatch: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Events.TrackBatch(ctx, brevo.TrackEventsBatchParams{Events: []brevo.TrackEventsBatchParamsEventItem{{}}}); err == nil {
			t.Fatalf("Events.TrackBatch: expected error in failMode")
		}
		failMode = false
	}
	// GET /inbound/events
	{
		failMode = false
		if _, _, err := client.InboundParsing.ListEvents(ctx, &brevo.InboundListEventsOptions{Sender: "val", StartDate: "val", EndDate: "val", Limit: &intVal, Offset: &intVal, Sort: "val"}); err != nil {
			t.Fatalf("InboundParsing.ListEvents failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("InboundParsing.ListEvents: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("InboundParsing.ListEvents: unexpected partner-key header on %s", lastPath)
		}
		if _, _, err := client.InboundParsing.ListEvents(ctx, nil); err != nil {
			t.Fatalf("InboundParsing.ListEvents (nil opts) failed: %v", err)
		}
		failMode = true
		if _, _, err := client.InboundParsing.ListEvents(ctx, &brevo.InboundListEventsOptions{Sender: "val", StartDate: "val", EndDate: "val", Limit: &intVal, Offset: &intVal, Sort: "val"}); err == nil {
			t.Fatalf("InboundParsing.ListEvents: expected error in failMode")
		}
		failMode = false
	}
	// GET /inbound/events/{uuid}
	{
		failMode = false
		if _, _, err := client.InboundParsing.GetEvent(ctx, "sample-id"); err != nil {
			t.Fatalf("InboundParsing.GetEvent failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("InboundParsing.GetEvent: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("InboundParsing.GetEvent: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.InboundParsing.GetEvent(ctx, "sample-id"); err == nil {
			t.Fatalf("InboundParsing.GetEvent: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.InboundParsing.GetEvent(ctx, ""); err == nil {
			t.Fatalf("InboundParsing.GetEvent: expected error for invalid path param")
		}
	}
	// GET /inbound/attachments/{downloadToken}
	{
		failMode = false
		if _, err := client.InboundParsing.DownloadAttachment(ctx, "sample-id", &bytes.Buffer{}, &brevo.DownloadOptions{MaxBytes: 1024}); err != nil {
			t.Fatalf("InboundParsing.DownloadAttachment failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("InboundParsing.DownloadAttachment: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("InboundParsing.DownloadAttachment: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.InboundParsing.DownloadAttachment(ctx, "sample-id", &bytes.Buffer{}, &brevo.DownloadOptions{MaxBytes: 1024}); err == nil {
			t.Fatalf("InboundParsing.DownloadAttachment: expected error in failMode")
		}
		failMode = false
		if _, err := client.InboundParsing.DownloadAttachment(ctx, "", &bytes.Buffer{}, &brevo.DownloadOptions{MaxBytes: 1024}); err == nil {
			t.Fatalf("InboundParsing.DownloadAttachment: expected error for invalid path param")
		}
	}
	// GET /loyalty/balance/programs/{pid}/active-balance
	{
		failMode = false
		if _, _, err := client.Balance.GetActive(ctx, "sample-id", &brevo.BalanceGetActiveOptions{Limit: &intVal, Offset: &intVal, SortField: "val", Sort: "val", ContactID: &intVal, BalanceDefinitionID: "val", IncludeInternal: &boolVal}); err != nil {
			t.Fatalf("Balance.GetActive failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Balance.GetActive: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Balance.GetActive: unexpected partner-key header on %s", lastPath)
		}
		if _, _, err := client.Balance.GetActive(ctx, "sample-id", nil); err != nil {
			t.Fatalf("Balance.GetActive (nil opts) failed: %v", err)
		}
		failMode = true
		if _, _, err := client.Balance.GetActive(ctx, "sample-id", &brevo.BalanceGetActiveOptions{Limit: &intVal, Offset: &intVal, SortField: "val", Sort: "val", ContactID: &intVal, BalanceDefinitionID: "val", IncludeInternal: &boolVal}); err == nil {
			t.Fatalf("Balance.GetActive: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Balance.GetActive(ctx, "", &brevo.BalanceGetActiveOptions{Limit: &intVal, Offset: &intVal, SortField: "val", Sort: "val", ContactID: &intVal, BalanceDefinitionID: "val", IncludeInternal: &boolVal}); err == nil {
			t.Fatalf("Balance.GetActive: expected error for invalid path param")
		}
	}
	// GET /loyalty/balance/programs/{pid}/balance-definitions
	{
		failMode = false
		if _, _, err := client.Balance.ListDefinitions(ctx, "sample-id", &brevo.BalanceListDefinitionsOptions{Limit: &intVal, Offset: &intVal, SortField: "val", Sort: "val", Version: "val"}); err != nil {
			t.Fatalf("Balance.ListDefinitions failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Balance.ListDefinitions: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Balance.ListDefinitions: unexpected partner-key header on %s", lastPath)
		}
		if _, _, err := client.Balance.ListDefinitions(ctx, "sample-id", nil); err != nil {
			t.Fatalf("Balance.ListDefinitions (nil opts) failed: %v", err)
		}
		failMode = true
		if _, _, err := client.Balance.ListDefinitions(ctx, "sample-id", &brevo.BalanceListDefinitionsOptions{Limit: &intVal, Offset: &intVal, SortField: "val", Sort: "val", Version: "val"}); err == nil {
			t.Fatalf("Balance.ListDefinitions: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Balance.ListDefinitions(ctx, "", &brevo.BalanceListDefinitionsOptions{Limit: &intVal, Offset: &intVal, SortField: "val", Sort: "val", Version: "val"}); err == nil {
			t.Fatalf("Balance.ListDefinitions: expected error for invalid path param")
		}
	}
	// POST /loyalty/balance/programs/{pid}/balance-definitions
	{
		failMode = false
		if _, _, err := client.Balance.CreateDefinition(ctx, "sample-id", brevo.BalanceCreateDefinitionParams{}); err != nil {
			t.Fatalf("Balance.CreateDefinition failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("Balance.CreateDefinition: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Balance.CreateDefinition: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Balance.CreateDefinition(ctx, "sample-id", brevo.BalanceCreateDefinitionParams{}); err == nil {
			t.Fatalf("Balance.CreateDefinition: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Balance.CreateDefinition(ctx, "", brevo.BalanceCreateDefinitionParams{}); err == nil {
			t.Fatalf("Balance.CreateDefinition: expected error for invalid path param")
		}
	}
	// GET /loyalty/balance/programs/{pid}/balance-definitions/{bdid}
	{
		failMode = false
		if _, _, err := client.Balance.GetDefinition(ctx, "sample-id", "sample-id", &brevo.BalanceGetDefinitionOptions{Version: "val"}); err != nil {
			t.Fatalf("Balance.GetDefinition failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Balance.GetDefinition: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Balance.GetDefinition: unexpected partner-key header on %s", lastPath)
		}
		if _, _, err := client.Balance.GetDefinition(ctx, "sample-id", "sample-id", nil); err != nil {
			t.Fatalf("Balance.GetDefinition (nil opts) failed: %v", err)
		}
		failMode = true
		if _, _, err := client.Balance.GetDefinition(ctx, "sample-id", "sample-id", &brevo.BalanceGetDefinitionOptions{Version: "val"}); err == nil {
			t.Fatalf("Balance.GetDefinition: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Balance.GetDefinition(ctx, "", "sample-id", &brevo.BalanceGetDefinitionOptions{Version: "val"}); err == nil {
			t.Fatalf("Balance.GetDefinition: expected error for invalid path param")
		}
		if _, _, err := client.Balance.GetDefinition(ctx, "sample-id", "", &brevo.BalanceGetDefinitionOptions{Version: "val"}); err == nil {
			t.Fatalf("Balance.GetDefinition: expected error for invalid path param")
		}
	}
	// PUT /loyalty/balance/programs/{pid}/balance-definitions/{bdid}
	{
		failMode = false
		if _, _, err := client.Balance.UpdateDefinition(ctx, "sample-id", "sample-id", brevo.BalanceUpdateDefinitionParams{}); err != nil {
			t.Fatalf("Balance.UpdateDefinition failed: %v", err)
		}
		if lastMethod != "PUT" {
			t.Fatalf("Balance.UpdateDefinition: method=%s want %s", lastMethod, "PUT")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Balance.UpdateDefinition: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Balance.UpdateDefinition(ctx, "sample-id", "sample-id", brevo.BalanceUpdateDefinitionParams{}); err == nil {
			t.Fatalf("Balance.UpdateDefinition: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Balance.UpdateDefinition(ctx, "", "sample-id", brevo.BalanceUpdateDefinitionParams{}); err == nil {
			t.Fatalf("Balance.UpdateDefinition: expected error for invalid path param")
		}
		if _, _, err := client.Balance.UpdateDefinition(ctx, "sample-id", "", brevo.BalanceUpdateDefinitionParams{}); err == nil {
			t.Fatalf("Balance.UpdateDefinition: expected error for invalid path param")
		}
	}
	// DELETE /loyalty/balance/programs/{pid}/balance-definitions/{bdid}
	{
		failMode = false
		if _, err := client.Balance.DeleteDefinition(ctx, "sample-id", "sample-id"); err != nil {
			t.Fatalf("Balance.DeleteDefinition failed: %v", err)
		}
		if lastMethod != "DELETE" {
			t.Fatalf("Balance.DeleteDefinition: method=%s want %s", lastMethod, "DELETE")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Balance.DeleteDefinition: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.Balance.DeleteDefinition(ctx, "sample-id", "sample-id"); err == nil {
			t.Fatalf("Balance.DeleteDefinition: expected error in failMode")
		}
		failMode = false
		if _, err := client.Balance.DeleteDefinition(ctx, "", "sample-id"); err == nil {
			t.Fatalf("Balance.DeleteDefinition: expected error for invalid path param")
		}
		if _, err := client.Balance.DeleteDefinition(ctx, "sample-id", ""); err == nil {
			t.Fatalf("Balance.DeleteDefinition: expected error for invalid path param")
		}
	}
	// POST /loyalty/balance/programs/{pid}/balance-definitions/{bdid}/limits
	{
		failMode = false
		if _, _, err := client.Balance.CreateLimit(ctx, "sample-id", "sample-id", brevo.BalanceCreateLimitParams{}); err != nil {
			t.Fatalf("Balance.CreateLimit failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("Balance.CreateLimit: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Balance.CreateLimit: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Balance.CreateLimit(ctx, "sample-id", "sample-id", brevo.BalanceCreateLimitParams{}); err == nil {
			t.Fatalf("Balance.CreateLimit: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Balance.CreateLimit(ctx, "", "sample-id", brevo.BalanceCreateLimitParams{}); err == nil {
			t.Fatalf("Balance.CreateLimit: expected error for invalid path param")
		}
		if _, _, err := client.Balance.CreateLimit(ctx, "sample-id", "", brevo.BalanceCreateLimitParams{}); err == nil {
			t.Fatalf("Balance.CreateLimit: expected error for invalid path param")
		}
	}
	// GET /loyalty/balance/programs/{pid}/balance-definitions/{bdid}/limits/{blid}
	{
		failMode = false
		if _, _, err := client.Balance.GetLimit(ctx, "sample-id", "sample-id", "sample-id", &brevo.BalanceGetLimitOptions{Version: "val"}); err != nil {
			t.Fatalf("Balance.GetLimit failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Balance.GetLimit: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Balance.GetLimit: unexpected partner-key header on %s", lastPath)
		}
		if _, _, err := client.Balance.GetLimit(ctx, "sample-id", "sample-id", "sample-id", nil); err != nil {
			t.Fatalf("Balance.GetLimit (nil opts) failed: %v", err)
		}
		failMode = true
		if _, _, err := client.Balance.GetLimit(ctx, "sample-id", "sample-id", "sample-id", &brevo.BalanceGetLimitOptions{Version: "val"}); err == nil {
			t.Fatalf("Balance.GetLimit: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Balance.GetLimit(ctx, "", "sample-id", "sample-id", &brevo.BalanceGetLimitOptions{Version: "val"}); err == nil {
			t.Fatalf("Balance.GetLimit: expected error for invalid path param")
		}
		if _, _, err := client.Balance.GetLimit(ctx, "sample-id", "", "sample-id", &brevo.BalanceGetLimitOptions{Version: "val"}); err == nil {
			t.Fatalf("Balance.GetLimit: expected error for invalid path param")
		}
		if _, _, err := client.Balance.GetLimit(ctx, "sample-id", "sample-id", "", &brevo.BalanceGetLimitOptions{Version: "val"}); err == nil {
			t.Fatalf("Balance.GetLimit: expected error for invalid path param")
		}
	}
	// PUT /loyalty/balance/programs/{pid}/balance-definitions/{bdid}/limits/{blid}
	{
		failMode = false
		if _, _, err := client.Balance.UpdateLimit(ctx, "sample-id", "sample-id", "sample-id", brevo.BalanceUpdateLimitParams{}); err != nil {
			t.Fatalf("Balance.UpdateLimit failed: %v", err)
		}
		if lastMethod != "PUT" {
			t.Fatalf("Balance.UpdateLimit: method=%s want %s", lastMethod, "PUT")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Balance.UpdateLimit: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Balance.UpdateLimit(ctx, "sample-id", "sample-id", "sample-id", brevo.BalanceUpdateLimitParams{}); err == nil {
			t.Fatalf("Balance.UpdateLimit: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Balance.UpdateLimit(ctx, "", "sample-id", "sample-id", brevo.BalanceUpdateLimitParams{}); err == nil {
			t.Fatalf("Balance.UpdateLimit: expected error for invalid path param")
		}
		if _, _, err := client.Balance.UpdateLimit(ctx, "sample-id", "", "sample-id", brevo.BalanceUpdateLimitParams{}); err == nil {
			t.Fatalf("Balance.UpdateLimit: expected error for invalid path param")
		}
		if _, _, err := client.Balance.UpdateLimit(ctx, "sample-id", "sample-id", "", brevo.BalanceUpdateLimitParams{}); err == nil {
			t.Fatalf("Balance.UpdateLimit: expected error for invalid path param")
		}
	}
	// DELETE /loyalty/balance/programs/{pid}/balance-definitions/{bdid}/limits/{blid}
	{
		failMode = false
		if _, err := client.Balance.DeleteLimit(ctx, "sample-id", "sample-id", "sample-id"); err != nil {
			t.Fatalf("Balance.DeleteLimit failed: %v", err)
		}
		if lastMethod != "DELETE" {
			t.Fatalf("Balance.DeleteLimit: method=%s want %s", lastMethod, "DELETE")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Balance.DeleteLimit: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.Balance.DeleteLimit(ctx, "sample-id", "sample-id", "sample-id"); err == nil {
			t.Fatalf("Balance.DeleteLimit: expected error in failMode")
		}
		failMode = false
		if _, err := client.Balance.DeleteLimit(ctx, "", "sample-id", "sample-id"); err == nil {
			t.Fatalf("Balance.DeleteLimit: expected error for invalid path param")
		}
		if _, err := client.Balance.DeleteLimit(ctx, "sample-id", "", "sample-id"); err == nil {
			t.Fatalf("Balance.DeleteLimit: expected error for invalid path param")
		}
		if _, err := client.Balance.DeleteLimit(ctx, "sample-id", "sample-id", ""); err == nil {
			t.Fatalf("Balance.DeleteLimit: expected error for invalid path param")
		}
	}
	// GET /loyalty/balance/programs/{pid}/contact-balances
	{
		failMode = false
		if _, _, err := client.Balance.ListContactBalances(ctx, "sample-id", &brevo.BalanceListContactBalancesOptions{IncludeInternal: &boolVal, Limit: &intVal, Offset: &intVal, Sort: "val", SortField: "val", BalanceDefinitionID: "val"}); err != nil {
			t.Fatalf("Balance.ListContactBalances failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Balance.ListContactBalances: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Balance.ListContactBalances: unexpected partner-key header on %s", lastPath)
		}
		if _, _, err := client.Balance.ListContactBalances(ctx, "sample-id", nil); err != nil {
			t.Fatalf("Balance.ListContactBalances (nil opts) failed: %v", err)
		}
		failMode = true
		if _, _, err := client.Balance.ListContactBalances(ctx, "sample-id", &brevo.BalanceListContactBalancesOptions{IncludeInternal: &boolVal, Limit: &intVal, Offset: &intVal, Sort: "val", SortField: "val", BalanceDefinitionID: "val"}); err == nil {
			t.Fatalf("Balance.ListContactBalances: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Balance.ListContactBalances(ctx, "", &brevo.BalanceListContactBalancesOptions{IncludeInternal: &boolVal, Limit: &intVal, Offset: &intVal, Sort: "val", SortField: "val", BalanceDefinitionID: "val"}); err == nil {
			t.Fatalf("Balance.ListContactBalances: expected error for invalid path param")
		}
	}
	// POST /loyalty/balance/programs/{pid}/create-order
	{
		failMode = false
		if _, _, err := client.Balance.CreateOrder(ctx, "sample-id", brevo.BalanceCreateOrderParams{}); err != nil {
			t.Fatalf("Balance.CreateOrder failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("Balance.CreateOrder: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Balance.CreateOrder: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Balance.CreateOrder(ctx, "sample-id", brevo.BalanceCreateOrderParams{}); err == nil {
			t.Fatalf("Balance.CreateOrder: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Balance.CreateOrder(ctx, "", brevo.BalanceCreateOrderParams{}); err == nil {
			t.Fatalf("Balance.CreateOrder: expected error for invalid path param")
		}
	}
	// GET /loyalty/balance/programs/{pid}/subscriptions/{cid}/balances
	{
		failMode = false
		if _, _, err := client.Balance.ListSubscriptionBalances(ctx, "sample-id", "sample-id", &brevo.BalanceListSubscriptionBalancesOptions{IncludeInternal: &boolVal}); err != nil {
			t.Fatalf("Balance.ListSubscriptionBalances failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Balance.ListSubscriptionBalances: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Balance.ListSubscriptionBalances: unexpected partner-key header on %s", lastPath)
		}
		if _, _, err := client.Balance.ListSubscriptionBalances(ctx, "sample-id", "sample-id", nil); err != nil {
			t.Fatalf("Balance.ListSubscriptionBalances (nil opts) failed: %v", err)
		}
		failMode = true
		if _, _, err := client.Balance.ListSubscriptionBalances(ctx, "sample-id", "sample-id", &brevo.BalanceListSubscriptionBalancesOptions{IncludeInternal: &boolVal}); err == nil {
			t.Fatalf("Balance.ListSubscriptionBalances: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Balance.ListSubscriptionBalances(ctx, "", "sample-id", &brevo.BalanceListSubscriptionBalancesOptions{IncludeInternal: &boolVal}); err == nil {
			t.Fatalf("Balance.ListSubscriptionBalances: expected error for invalid path param")
		}
		if _, _, err := client.Balance.ListSubscriptionBalances(ctx, "sample-id", "", &brevo.BalanceListSubscriptionBalancesOptions{IncludeInternal: &boolVal}); err == nil {
			t.Fatalf("Balance.ListSubscriptionBalances: expected error for invalid path param")
		}
	}
	// POST /loyalty/balance/programs/{pid}/subscriptions/{cid}/balances
	{
		failMode = false
		if _, _, err := client.Balance.CreateSubscription(ctx, "sample-id", "sample-id", brevo.BalanceCreateSubscriptionParams{}); err != nil {
			t.Fatalf("Balance.CreateSubscription failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("Balance.CreateSubscription: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Balance.CreateSubscription: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Balance.CreateSubscription(ctx, "sample-id", "sample-id", brevo.BalanceCreateSubscriptionParams{}); err == nil {
			t.Fatalf("Balance.CreateSubscription: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Balance.CreateSubscription(ctx, "", "sample-id", brevo.BalanceCreateSubscriptionParams{}); err == nil {
			t.Fatalf("Balance.CreateSubscription: expected error for invalid path param")
		}
		if _, _, err := client.Balance.CreateSubscription(ctx, "sample-id", "", brevo.BalanceCreateSubscriptionParams{}); err == nil {
			t.Fatalf("Balance.CreateSubscription: expected error for invalid path param")
		}
	}
	// GET /loyalty/balance/programs/{pid}/transaction-history
	{
		failMode = false
		if _, _, err := client.Balance.ListTransactionHistory(ctx, "sample-id", &brevo.BalanceListTransactionHistoryOptions{Limit: &intVal, Offset: &intVal, SortField: "val", Sort: "val", ContactID: &intVal, BalanceDefinitionID: "val", Status: "val", TransactionType: "val", LoyaltySubscriptionID: "val"}); err != nil {
			t.Fatalf("Balance.ListTransactionHistory failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Balance.ListTransactionHistory: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Balance.ListTransactionHistory: unexpected partner-key header on %s", lastPath)
		}
		if _, _, err := client.Balance.ListTransactionHistory(ctx, "sample-id", nil); err != nil {
			t.Fatalf("Balance.ListTransactionHistory (nil opts) failed: %v", err)
		}
		failMode = true
		if _, _, err := client.Balance.ListTransactionHistory(ctx, "sample-id", &brevo.BalanceListTransactionHistoryOptions{Limit: &intVal, Offset: &intVal, SortField: "val", Sort: "val", ContactID: &intVal, BalanceDefinitionID: "val", Status: "val", TransactionType: "val", LoyaltySubscriptionID: "val"}); err == nil {
			t.Fatalf("Balance.ListTransactionHistory: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Balance.ListTransactionHistory(ctx, "", &brevo.BalanceListTransactionHistoryOptions{Limit: &intVal, Offset: &intVal, SortField: "val", Sort: "val", ContactID: &intVal, BalanceDefinitionID: "val", Status: "val", TransactionType: "val", LoyaltySubscriptionID: "val"}); err == nil {
			t.Fatalf("Balance.ListTransactionHistory: expected error for invalid path param")
		}
	}
	// POST /loyalty/balance/programs/{pid}/transactions
	{
		failMode = false
		if _, _, err := client.Balance.BeginTransaction(ctx, "sample-id", brevo.BalanceBeginTransactionParams{}); err != nil {
			t.Fatalf("Balance.BeginTransaction failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("Balance.BeginTransaction: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Balance.BeginTransaction: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Balance.BeginTransaction(ctx, "sample-id", brevo.BalanceBeginTransactionParams{}); err == nil {
			t.Fatalf("Balance.BeginTransaction: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Balance.BeginTransaction(ctx, "", brevo.BalanceBeginTransactionParams{}); err == nil {
			t.Fatalf("Balance.BeginTransaction: expected error for invalid path param")
		}
	}
	// POST /loyalty/balance/programs/{pid}/transactions/{tid}/cancel
	{
		failMode = false
		if _, _, err := client.Balance.CancelTransaction(ctx, "sample-id", "sample-id"); err != nil {
			t.Fatalf("Balance.CancelTransaction failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("Balance.CancelTransaction: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Balance.CancelTransaction: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Balance.CancelTransaction(ctx, "sample-id", "sample-id"); err == nil {
			t.Fatalf("Balance.CancelTransaction: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Balance.CancelTransaction(ctx, "", "sample-id"); err == nil {
			t.Fatalf("Balance.CancelTransaction: expected error for invalid path param")
		}
		if _, _, err := client.Balance.CancelTransaction(ctx, "sample-id", ""); err == nil {
			t.Fatalf("Balance.CancelTransaction: expected error for invalid path param")
		}
	}
	// POST /loyalty/balance/programs/{pid}/transactions/{tid}/complete
	{
		failMode = false
		if _, _, err := client.Balance.CompleteTransaction(ctx, "sample-id", "sample-id"); err != nil {
			t.Fatalf("Balance.CompleteTransaction failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("Balance.CompleteTransaction: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Balance.CompleteTransaction: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Balance.CompleteTransaction(ctx, "sample-id", "sample-id"); err == nil {
			t.Fatalf("Balance.CompleteTransaction: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Balance.CompleteTransaction(ctx, "", "sample-id"); err == nil {
			t.Fatalf("Balance.CompleteTransaction: expected error for invalid path param")
		}
		if _, _, err := client.Balance.CompleteTransaction(ctx, "sample-id", ""); err == nil {
			t.Fatalf("Balance.CompleteTransaction: expected error for invalid path param")
		}
	}
	// GET /loyalty/config/programs
	{
		failMode = false
		if _, _, err := client.Program.List(ctx, &brevo.ProgramListOptions{Limit: &intVal, Offset: &intVal, SortField: "val", Sort: "val"}); err != nil {
			t.Fatalf("Program.List failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Program.List: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Program.List: unexpected partner-key header on %s", lastPath)
		}
		if _, _, err := client.Program.List(ctx, nil); err != nil {
			t.Fatalf("Program.List (nil opts) failed: %v", err)
		}
		failMode = true
		if _, _, err := client.Program.List(ctx, &brevo.ProgramListOptions{Limit: &intVal, Offset: &intVal, SortField: "val", Sort: "val"}); err == nil {
			t.Fatalf("Program.List: expected error in failMode")
		}
		failMode = false
	}
	// POST /loyalty/config/programs
	{
		failMode = false
		if _, _, err := client.Program.Create(ctx, brevo.ProgramCreateParams{}); err != nil {
			t.Fatalf("Program.Create failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("Program.Create: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Program.Create: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Program.Create(ctx, brevo.ProgramCreateParams{}); err == nil {
			t.Fatalf("Program.Create: expected error in failMode")
		}
		failMode = false
	}
	// GET /loyalty/config/programs/{pid}
	{
		failMode = false
		if _, _, err := client.Program.Get(ctx, "sample-id"); err != nil {
			t.Fatalf("Program.Get failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Program.Get: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Program.Get: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Program.Get(ctx, "sample-id"); err == nil {
			t.Fatalf("Program.Get: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Program.Get(ctx, ""); err == nil {
			t.Fatalf("Program.Get: expected error for invalid path param")
		}
	}
	// PUT /loyalty/config/programs/{pid}
	{
		failMode = false
		if _, _, err := client.Program.Update(ctx, "sample-id", brevo.ProgramUpdateParams{}); err != nil {
			t.Fatalf("Program.Update failed: %v", err)
		}
		if lastMethod != "PUT" {
			t.Fatalf("Program.Update: method=%s want %s", lastMethod, "PUT")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Program.Update: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Program.Update(ctx, "sample-id", brevo.ProgramUpdateParams{}); err == nil {
			t.Fatalf("Program.Update: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Program.Update(ctx, "", brevo.ProgramUpdateParams{}); err == nil {
			t.Fatalf("Program.Update: expected error for invalid path param")
		}
	}
	// PATCH /loyalty/config/programs/{pid}
	{
		failMode = false
		if _, _, err := client.Program.UpdatePartial(ctx, "sample-id", brevo.ProgramUpdatePartialParams{}); err != nil {
			t.Fatalf("Program.UpdatePartial failed: %v", err)
		}
		if lastMethod != "PATCH" {
			t.Fatalf("Program.UpdatePartial: method=%s want %s", lastMethod, "PATCH")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Program.UpdatePartial: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Program.UpdatePartial(ctx, "sample-id", brevo.ProgramUpdatePartialParams{}); err == nil {
			t.Fatalf("Program.UpdatePartial: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Program.UpdatePartial(ctx, "", brevo.ProgramUpdatePartialParams{}); err == nil {
			t.Fatalf("Program.UpdatePartial: expected error for invalid path param")
		}
	}
	// DELETE /loyalty/config/programs/{pid}
	{
		failMode = false
		if _, err := client.Program.Delete(ctx, "sample-id"); err != nil {
			t.Fatalf("Program.Delete failed: %v", err)
		}
		if lastMethod != "DELETE" {
			t.Fatalf("Program.Delete: method=%s want %s", lastMethod, "DELETE")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Program.Delete: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.Program.Delete(ctx, "sample-id"); err == nil {
			t.Fatalf("Program.Delete: expected error in failMode")
		}
		failMode = false
		if _, err := client.Program.Delete(ctx, ""); err == nil {
			t.Fatalf("Program.Delete: expected error for invalid path param")
		}
	}
	// GET /loyalty/config/programs/{pid}/account-info
	{
		failMode = false
		if _, _, err := client.Program.GetAccountInfo(ctx, "sample-id", &brevo.ProgramGetAccountInfoOptions{ContactID: "val", Params: "val", LoyaltySubscriptionID: "val", IncludeInternal: &boolVal}); err != nil {
			t.Fatalf("Program.GetAccountInfo failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Program.GetAccountInfo: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Program.GetAccountInfo: unexpected partner-key header on %s", lastPath)
		}
		if _, _, err := client.Program.GetAccountInfo(ctx, "sample-id", nil); err != nil {
			t.Fatalf("Program.GetAccountInfo (nil opts) failed: %v", err)
		}
		failMode = true
		if _, _, err := client.Program.GetAccountInfo(ctx, "sample-id", &brevo.ProgramGetAccountInfoOptions{ContactID: "val", Params: "val", LoyaltySubscriptionID: "val", IncludeInternal: &boolVal}); err == nil {
			t.Fatalf("Program.GetAccountInfo: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Program.GetAccountInfo(ctx, "", &brevo.ProgramGetAccountInfoOptions{ContactID: "val", Params: "val", LoyaltySubscriptionID: "val", IncludeInternal: &boolVal}); err == nil {
			t.Fatalf("Program.GetAccountInfo: expected error for invalid path param")
		}
	}
	// DELETE /loyalty/config/programs/{pid}/contact/{cid}
	{
		failMode = false
		if _, err := client.Program.DeleteContactSubscription(ctx, "sample-id", int64(42)); err != nil {
			t.Fatalf("Program.DeleteContactSubscription failed: %v", err)
		}
		if lastMethod != "DELETE" {
			t.Fatalf("Program.DeleteContactSubscription: method=%s want %s", lastMethod, "DELETE")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Program.DeleteContactSubscription: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.Program.DeleteContactSubscription(ctx, "sample-id", int64(42)); err == nil {
			t.Fatalf("Program.DeleteContactSubscription: expected error in failMode")
		}
		failMode = false
		if _, err := client.Program.DeleteContactSubscription(ctx, "", int64(42)); err == nil {
			t.Fatalf("Program.DeleteContactSubscription: expected error for invalid path param")
		}
		if _, err := client.Program.DeleteContactSubscription(ctx, "sample-id", int64(0)); err == nil {
			t.Fatalf("Program.DeleteContactSubscription: expected error for invalid path param")
		}
	}
	// POST /loyalty/config/programs/{pid}/publish
	{
		failMode = false
		if _, err := client.Program.Publish(ctx, "sample-id"); err != nil {
			t.Fatalf("Program.Publish failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("Program.Publish: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Program.Publish: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.Program.Publish(ctx, "sample-id"); err == nil {
			t.Fatalf("Program.Publish: expected error in failMode")
		}
		failMode = false
		if _, err := client.Program.Publish(ctx, ""); err == nil {
			t.Fatalf("Program.Publish: expected error for invalid path param")
		}
	}
	// POST /loyalty/config/programs/{pid}/subscription-members
	{
		failMode = false
		if _, _, err := client.Program.AddSubscriptionMember(ctx, "sample-id", brevo.ProgramAddSubscriptionMemberParams{}); err != nil {
			t.Fatalf("Program.AddSubscriptionMember failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("Program.AddSubscriptionMember: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Program.AddSubscriptionMember: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Program.AddSubscriptionMember(ctx, "sample-id", brevo.ProgramAddSubscriptionMemberParams{}); err == nil {
			t.Fatalf("Program.AddSubscriptionMember: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Program.AddSubscriptionMember(ctx, "", brevo.ProgramAddSubscriptionMemberParams{}); err == nil {
			t.Fatalf("Program.AddSubscriptionMember: expected error for invalid path param")
		}
	}
	// DELETE /loyalty/config/programs/{pid}/subscription-members
	{
		failMode = false
		if _, err := client.Program.RemoveSubscriptionMembers(ctx, "sample-id", &brevo.ProgramRemoveSubscriptionMembersOptions{MemberContactIDs: "val"}); err != nil {
			t.Fatalf("Program.RemoveSubscriptionMembers failed: %v", err)
		}
		if lastMethod != "DELETE" {
			t.Fatalf("Program.RemoveSubscriptionMembers: method=%s want %s", lastMethod, "DELETE")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Program.RemoveSubscriptionMembers: unexpected partner-key header on %s", lastPath)
		}
		if _, err := client.Program.RemoveSubscriptionMembers(ctx, "sample-id", nil); err != nil {
			t.Fatalf("Program.RemoveSubscriptionMembers (nil opts) failed: %v", err)
		}
		failMode = true
		if _, err := client.Program.RemoveSubscriptionMembers(ctx, "sample-id", &brevo.ProgramRemoveSubscriptionMembersOptions{MemberContactIDs: "val"}); err == nil {
			t.Fatalf("Program.RemoveSubscriptionMembers: expected error in failMode")
		}
		failMode = false
		if _, err := client.Program.RemoveSubscriptionMembers(ctx, "", &brevo.ProgramRemoveSubscriptionMembersOptions{MemberContactIDs: "val"}); err == nil {
			t.Fatalf("Program.RemoveSubscriptionMembers: expected error for invalid path param")
		}
	}
	// POST /loyalty/config/programs/{pid}/subscriptions
	{
		failMode = false
		if _, _, err := client.Program.CreateSubscription(ctx, "sample-id", brevo.ProgramCreateSubscriptionParams{}); err != nil {
			t.Fatalf("Program.CreateSubscription failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("Program.CreateSubscription: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Program.CreateSubscription: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Program.CreateSubscription(ctx, "sample-id", brevo.ProgramCreateSubscriptionParams{}); err == nil {
			t.Fatalf("Program.CreateSubscription: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Program.CreateSubscription(ctx, "", brevo.ProgramCreateSubscriptionParams{}); err == nil {
			t.Fatalf("Program.CreateSubscription: expected error for invalid path param")
		}
	}
	// GET /loyalty/offer/programs/{pid}/code-pools/{cpid}/codes-count
	{
		failMode = false
		if _, _, err := client.Reward.GetCodeCount(ctx, "sample-id", "sample-id"); err != nil {
			t.Fatalf("Reward.GetCodeCount failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Reward.GetCodeCount: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Reward.GetCodeCount: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Reward.GetCodeCount(ctx, "sample-id", "sample-id"); err == nil {
			t.Fatalf("Reward.GetCodeCount: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Reward.GetCodeCount(ctx, "", "sample-id"); err == nil {
			t.Fatalf("Reward.GetCodeCount: expected error for invalid path param")
		}
		if _, _, err := client.Reward.GetCodeCount(ctx, "sample-id", ""); err == nil {
			t.Fatalf("Reward.GetCodeCount: expected error for invalid path param")
		}
	}
	// GET /loyalty/offer/programs/{pid}/offers
	{
		failMode = false
		if _, _, err := client.Reward.ListOffers(ctx, "sample-id", &brevo.RewardListOffersOptions{Limit: &intVal, Offset: &intVal, State: "val", Version: "val"}); err != nil {
			t.Fatalf("Reward.ListOffers failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Reward.ListOffers: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Reward.ListOffers: unexpected partner-key header on %s", lastPath)
		}
		if _, _, err := client.Reward.ListOffers(ctx, "sample-id", nil); err != nil {
			t.Fatalf("Reward.ListOffers (nil opts) failed: %v", err)
		}
		failMode = true
		if _, _, err := client.Reward.ListOffers(ctx, "sample-id", &brevo.RewardListOffersOptions{Limit: &intVal, Offset: &intVal, State: "val", Version: "val"}); err == nil {
			t.Fatalf("Reward.ListOffers: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Reward.ListOffers(ctx, "", &brevo.RewardListOffersOptions{Limit: &intVal, Offset: &intVal, State: "val", Version: "val"}); err == nil {
			t.Fatalf("Reward.ListOffers: expected error for invalid path param")
		}
	}
	// POST /loyalty/offer/programs/{pid}/offers
	{
		failMode = false
		if _, _, err := client.Reward.CreateOffer(ctx, "sample-id", brevo.RewardCreateOfferParams{}); err != nil {
			t.Fatalf("Reward.CreateOffer failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("Reward.CreateOffer: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Reward.CreateOffer: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Reward.CreateOffer(ctx, "sample-id", brevo.RewardCreateOfferParams{}); err == nil {
			t.Fatalf("Reward.CreateOffer: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Reward.CreateOffer(ctx, "", brevo.RewardCreateOfferParams{}); err == nil {
			t.Fatalf("Reward.CreateOffer: expected error for invalid path param")
		}
	}
	// POST /loyalty/offer/programs/{pid}/rewards/attribute
	{
		failMode = false
		if _, _, err := client.Reward.CreateVoucher(ctx, "sample-id", brevo.RewardCreateVoucherParams{}); err != nil {
			t.Fatalf("Reward.CreateVoucher failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("Reward.CreateVoucher: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Reward.CreateVoucher: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Reward.CreateVoucher(ctx, "sample-id", brevo.RewardCreateVoucherParams{}); err == nil {
			t.Fatalf("Reward.CreateVoucher: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Reward.CreateVoucher(ctx, "", brevo.RewardCreateVoucherParams{}); err == nil {
			t.Fatalf("Reward.CreateVoucher: expected error for invalid path param")
		}
	}
	// POST /loyalty/offer/programs/{pid}/rewards/redeem
	{
		failMode = false
		if _, _, err := client.Reward.RedeemVoucher(ctx, "sample-id", brevo.RewardRedeemVoucherParams{}); err != nil {
			t.Fatalf("Reward.RedeemVoucher failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("Reward.RedeemVoucher: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Reward.RedeemVoucher: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Reward.RedeemVoucher(ctx, "sample-id", brevo.RewardRedeemVoucherParams{}); err == nil {
			t.Fatalf("Reward.RedeemVoucher: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Reward.RedeemVoucher(ctx, "", brevo.RewardRedeemVoucherParams{}); err == nil {
			t.Fatalf("Reward.RedeemVoucher: expected error for invalid path param")
		}
	}
	// POST /loyalty/offer/programs/{pid}/rewards/redeem/{tid}/complete
	{
		failMode = false
		if _, _, err := client.Reward.CompleteRedeemTransaction(ctx, "sample-id", "sample-id"); err != nil {
			t.Fatalf("Reward.CompleteRedeemTransaction failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("Reward.CompleteRedeemTransaction: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Reward.CompleteRedeemTransaction: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Reward.CompleteRedeemTransaction(ctx, "sample-id", "sample-id"); err == nil {
			t.Fatalf("Reward.CompleteRedeemTransaction: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Reward.CompleteRedeemTransaction(ctx, "", "sample-id"); err == nil {
			t.Fatalf("Reward.CompleteRedeemTransaction: expected error for invalid path param")
		}
		if _, _, err := client.Reward.CompleteRedeemTransaction(ctx, "sample-id", ""); err == nil {
			t.Fatalf("Reward.CompleteRedeemTransaction: expected error for invalid path param")
		}
	}
	// DELETE /loyalty/offer/programs/{pid}/rewards/revoke
	{
		failMode = false
		if _, err := client.Reward.RevokeVouchers(ctx, "sample-id", &brevo.RewardRevokeVouchersOptions{AttributedRewardIDs: "val"}); err != nil {
			t.Fatalf("Reward.RevokeVouchers failed: %v", err)
		}
		if lastMethod != "DELETE" {
			t.Fatalf("Reward.RevokeVouchers: method=%s want %s", lastMethod, "DELETE")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Reward.RevokeVouchers: unexpected partner-key header on %s", lastPath)
		}
		if _, err := client.Reward.RevokeVouchers(ctx, "sample-id", nil); err != nil {
			t.Fatalf("Reward.RevokeVouchers (nil opts) failed: %v", err)
		}
		failMode = true
		if _, err := client.Reward.RevokeVouchers(ctx, "sample-id", &brevo.RewardRevokeVouchersOptions{AttributedRewardIDs: "val"}); err == nil {
			t.Fatalf("Reward.RevokeVouchers: expected error in failMode")
		}
		failMode = false
		if _, err := client.Reward.RevokeVouchers(ctx, "", &brevo.RewardRevokeVouchersOptions{AttributedRewardIDs: "val"}); err == nil {
			t.Fatalf("Reward.RevokeVouchers: expected error for invalid path param")
		}
	}
	// POST /loyalty/offer/programs/{pid}/rewards/validate
	{
		failMode = false
		if _, _, err := client.Reward.Validate(ctx, "sample-id", brevo.RewardValidateParams{}); err != nil {
			t.Fatalf("Reward.Validate failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("Reward.Validate: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Reward.Validate: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Reward.Validate(ctx, "sample-id", brevo.RewardValidateParams{}); err == nil {
			t.Fatalf("Reward.Validate: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Reward.Validate(ctx, "", brevo.RewardValidateParams{}); err == nil {
			t.Fatalf("Reward.Validate: expected error for invalid path param")
		}
	}
	// GET /loyalty/offer/programs/{pid}/rewards/{rid}
	{
		failMode = false
		if _, _, err := client.Reward.Get(ctx, "sample-id", "sample-id", &brevo.RewardGetOptions{Version: "val"}); err != nil {
			t.Fatalf("Reward.Get failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Reward.Get: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Reward.Get: unexpected partner-key header on %s", lastPath)
		}
		if _, _, err := client.Reward.Get(ctx, "sample-id", "sample-id", nil); err != nil {
			t.Fatalf("Reward.Get (nil opts) failed: %v", err)
		}
		failMode = true
		if _, _, err := client.Reward.Get(ctx, "sample-id", "sample-id", &brevo.RewardGetOptions{Version: "val"}); err == nil {
			t.Fatalf("Reward.Get: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Reward.Get(ctx, "", "sample-id", &brevo.RewardGetOptions{Version: "val"}); err == nil {
			t.Fatalf("Reward.Get: expected error for invalid path param")
		}
		if _, _, err := client.Reward.Get(ctx, "sample-id", "", &brevo.RewardGetOptions{Version: "val"}); err == nil {
			t.Fatalf("Reward.Get: expected error for invalid path param")
		}
	}
	// GET /loyalty/offer/programs/{pid}/vouchers
	{
		failMode = false
		if _, _, err := client.Reward.ListVouchers(ctx, "sample-id", &brevo.RewardListVouchersOptions{Limit: &intVal, Offset: &intVal, Sort: "val", SortField: "val", ContactID: &intVal, MetadataKeyValue: "val", RewardID: "val"}); err != nil {
			t.Fatalf("Reward.ListVouchers failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Reward.ListVouchers: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Reward.ListVouchers: unexpected partner-key header on %s", lastPath)
		}
		if _, _, err := client.Reward.ListVouchers(ctx, "sample-id", nil); err != nil {
			t.Fatalf("Reward.ListVouchers (nil opts) failed: %v", err)
		}
		failMode = true
		if _, _, err := client.Reward.ListVouchers(ctx, "sample-id", &brevo.RewardListVouchersOptions{Limit: &intVal, Offset: &intVal, Sort: "val", SortField: "val", ContactID: &intVal, MetadataKeyValue: "val", RewardID: "val"}); err == nil {
			t.Fatalf("Reward.ListVouchers: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Reward.ListVouchers(ctx, "", &brevo.RewardListVouchersOptions{Limit: &intVal, Offset: &intVal, Sort: "val", SortField: "val", ContactID: &intVal, MetadataKeyValue: "val", RewardID: "val"}); err == nil {
			t.Fatalf("Reward.ListVouchers: expected error for invalid path param")
		}
	}
	// POST /loyalty/tier/programs/{pid}/contacts/{cid}/tiers/{tid}
	{
		failMode = false
		if _, _, err := client.Tier.AssignSubscription(ctx, "sample-id", "sample-id", "sample-id"); err != nil {
			t.Fatalf("Tier.AssignSubscription failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("Tier.AssignSubscription: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Tier.AssignSubscription: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Tier.AssignSubscription(ctx, "sample-id", "sample-id", "sample-id"); err == nil {
			t.Fatalf("Tier.AssignSubscription: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Tier.AssignSubscription(ctx, "", "sample-id", "sample-id"); err == nil {
			t.Fatalf("Tier.AssignSubscription: expected error for invalid path param")
		}
		if _, _, err := client.Tier.AssignSubscription(ctx, "sample-id", "", "sample-id"); err == nil {
			t.Fatalf("Tier.AssignSubscription: expected error for invalid path param")
		}
		if _, _, err := client.Tier.AssignSubscription(ctx, "sample-id", "sample-id", ""); err == nil {
			t.Fatalf("Tier.AssignSubscription: expected error for invalid path param")
		}
	}
	// GET /loyalty/tier/programs/{pid}/tier-groups
	{
		failMode = false
		if _, _, err := client.Tier.ListGroups(ctx, "sample-id", &brevo.TierListGroupsOptions{Version: "val"}); err != nil {
			t.Fatalf("Tier.ListGroups failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Tier.ListGroups: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Tier.ListGroups: unexpected partner-key header on %s", lastPath)
		}
		if _, _, err := client.Tier.ListGroups(ctx, "sample-id", nil); err != nil {
			t.Fatalf("Tier.ListGroups (nil opts) failed: %v", err)
		}
		failMode = true
		if _, _, err := client.Tier.ListGroups(ctx, "sample-id", &brevo.TierListGroupsOptions{Version: "val"}); err == nil {
			t.Fatalf("Tier.ListGroups: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Tier.ListGroups(ctx, "", &brevo.TierListGroupsOptions{Version: "val"}); err == nil {
			t.Fatalf("Tier.ListGroups: expected error for invalid path param")
		}
	}
	// POST /loyalty/tier/programs/{pid}/tier-groups
	{
		failMode = false
		if _, _, err := client.Tier.CreateGroup(ctx, "sample-id", brevo.TierCreateGroupParams{}); err != nil {
			t.Fatalf("Tier.CreateGroup failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("Tier.CreateGroup: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Tier.CreateGroup: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Tier.CreateGroup(ctx, "sample-id", brevo.TierCreateGroupParams{}); err == nil {
			t.Fatalf("Tier.CreateGroup: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Tier.CreateGroup(ctx, "", brevo.TierCreateGroupParams{}); err == nil {
			t.Fatalf("Tier.CreateGroup: expected error for invalid path param")
		}
	}
	// GET /loyalty/tier/programs/{pid}/tier-groups/{gid}
	{
		failMode = false
		if _, _, err := client.Tier.GetGroup(ctx, "sample-id", "sample-id", &brevo.TierGetGroupOptions{Version: "val"}); err != nil {
			t.Fatalf("Tier.GetGroup failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Tier.GetGroup: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Tier.GetGroup: unexpected partner-key header on %s", lastPath)
		}
		if _, _, err := client.Tier.GetGroup(ctx, "sample-id", "sample-id", nil); err != nil {
			t.Fatalf("Tier.GetGroup (nil opts) failed: %v", err)
		}
		failMode = true
		if _, _, err := client.Tier.GetGroup(ctx, "sample-id", "sample-id", &brevo.TierGetGroupOptions{Version: "val"}); err == nil {
			t.Fatalf("Tier.GetGroup: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Tier.GetGroup(ctx, "", "sample-id", &brevo.TierGetGroupOptions{Version: "val"}); err == nil {
			t.Fatalf("Tier.GetGroup: expected error for invalid path param")
		}
		if _, _, err := client.Tier.GetGroup(ctx, "sample-id", "", &brevo.TierGetGroupOptions{Version: "val"}); err == nil {
			t.Fatalf("Tier.GetGroup: expected error for invalid path param")
		}
	}
	// PUT /loyalty/tier/programs/{pid}/tier-groups/{gid}
	{
		failMode = false
		if _, _, err := client.Tier.UpdateGroup(ctx, "sample-id", "sample-id", brevo.TierUpdateGroupParams{TierOrder: []string{}}); err != nil {
			t.Fatalf("Tier.UpdateGroup failed: %v", err)
		}
		if lastMethod != "PUT" {
			t.Fatalf("Tier.UpdateGroup: method=%s want %s", lastMethod, "PUT")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Tier.UpdateGroup: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Tier.UpdateGroup(ctx, "sample-id", "sample-id", brevo.TierUpdateGroupParams{TierOrder: []string{}}); err == nil {
			t.Fatalf("Tier.UpdateGroup: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Tier.UpdateGroup(ctx, "", "sample-id", brevo.TierUpdateGroupParams{}); err == nil {
			t.Fatalf("Tier.UpdateGroup: expected error for invalid path param")
		}
		if _, _, err := client.Tier.UpdateGroup(ctx, "sample-id", "", brevo.TierUpdateGroupParams{}); err == nil {
			t.Fatalf("Tier.UpdateGroup: expected error for invalid path param")
		}
	}
	// DELETE /loyalty/tier/programs/{pid}/tier-groups/{gid}
	{
		failMode = false
		if _, _, err := client.Tier.DeleteGroup(ctx, "sample-id", "sample-id"); err != nil {
			t.Fatalf("Tier.DeleteGroup failed: %v", err)
		}
		if lastMethod != "DELETE" {
			t.Fatalf("Tier.DeleteGroup: method=%s want %s", lastMethod, "DELETE")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Tier.DeleteGroup: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Tier.DeleteGroup(ctx, "sample-id", "sample-id"); err == nil {
			t.Fatalf("Tier.DeleteGroup: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Tier.DeleteGroup(ctx, "", "sample-id"); err == nil {
			t.Fatalf("Tier.DeleteGroup: expected error for invalid path param")
		}
		if _, _, err := client.Tier.DeleteGroup(ctx, "sample-id", ""); err == nil {
			t.Fatalf("Tier.DeleteGroup: expected error for invalid path param")
		}
	}
	// POST /loyalty/tier/programs/{pid}/tier-groups/{gid}/tiers
	{
		failMode = false
		if _, _, err := client.Tier.Create(ctx, "sample-id", "sample-id", brevo.TierCreateParams{}); err != nil {
			t.Fatalf("Tier.Create failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("Tier.Create: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Tier.Create: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Tier.Create(ctx, "sample-id", "sample-id", brevo.TierCreateParams{}); err == nil {
			t.Fatalf("Tier.Create: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Tier.Create(ctx, "", "sample-id", brevo.TierCreateParams{}); err == nil {
			t.Fatalf("Tier.Create: expected error for invalid path param")
		}
		if _, _, err := client.Tier.Create(ctx, "sample-id", "", brevo.TierCreateParams{}); err == nil {
			t.Fatalf("Tier.Create: expected error for invalid path param")
		}
	}
	// GET /loyalty/tier/programs/{pid}/tiers
	{
		failMode = false
		if _, _, err := client.Tier.List(ctx, "sample-id", &brevo.TierListOptions{Version: "val"}); err != nil {
			t.Fatalf("Tier.List failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Tier.List: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Tier.List: unexpected partner-key header on %s", lastPath)
		}
		if _, _, err := client.Tier.List(ctx, "sample-id", nil); err != nil {
			t.Fatalf("Tier.List (nil opts) failed: %v", err)
		}
		failMode = true
		if _, _, err := client.Tier.List(ctx, "sample-id", &brevo.TierListOptions{Version: "val"}); err == nil {
			t.Fatalf("Tier.List: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Tier.List(ctx, "", &brevo.TierListOptions{Version: "val"}); err == nil {
			t.Fatalf("Tier.List: expected error for invalid path param")
		}
	}
	// PUT /loyalty/tier/programs/{pid}/tiers/{tid}
	{
		failMode = false
		if _, _, err := client.Tier.Update(ctx, "sample-id", "sample-id", brevo.TierUpdateParams{AccessConditions: []brevo.TierUpdateParamsAccessConditionItem{}, TierRewards: []brevo.TierUpdateParamsTierRewardItem{}}); err != nil {
			t.Fatalf("Tier.Update failed: %v", err)
		}
		if lastMethod != "PUT" {
			t.Fatalf("Tier.Update: method=%s want %s", lastMethod, "PUT")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Tier.Update: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Tier.Update(ctx, "sample-id", "sample-id", brevo.TierUpdateParams{AccessConditions: []brevo.TierUpdateParamsAccessConditionItem{}, TierRewards: []brevo.TierUpdateParamsTierRewardItem{}}); err == nil {
			t.Fatalf("Tier.Update: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Tier.Update(ctx, "", "sample-id", brevo.TierUpdateParams{}); err == nil {
			t.Fatalf("Tier.Update: expected error for invalid path param")
		}
		if _, _, err := client.Tier.Update(ctx, "sample-id", "", brevo.TierUpdateParams{}); err == nil {
			t.Fatalf("Tier.Update: expected error for invalid path param")
		}
	}
	// DELETE /loyalty/tier/programs/{pid}/tiers/{tid}
	{
		failMode = false
		if _, _, err := client.Tier.Delete(ctx, "sample-id", "sample-id"); err != nil {
			t.Fatalf("Tier.Delete failed: %v", err)
		}
		if lastMethod != "DELETE" {
			t.Fatalf("Tier.Delete: method=%s want %s", lastMethod, "DELETE")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Tier.Delete: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Tier.Delete(ctx, "sample-id", "sample-id"); err == nil {
			t.Fatalf("Tier.Delete: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Tier.Delete(ctx, "", "sample-id"); err == nil {
			t.Fatalf("Tier.Delete: expected error for invalid path param")
		}
		if _, _, err := client.Tier.Delete(ctx, "sample-id", ""); err == nil {
			t.Fatalf("Tier.Delete: expected error for invalid path param")
		}
	}
	// GET /wallet/passes/{passId}/installUrl/{contactId}
	{
		failMode = false
		if _, _, err := client.Wallet.GetPassInstallURL(ctx, "sample-id", "sample-id", &brevo.WalletGetPassInstallURLOptions{ByExtID: &boolVal}); err != nil {
			t.Fatalf("Wallet.GetPassInstallURL failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Wallet.GetPassInstallURL: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Wallet.GetPassInstallURL: unexpected partner-key header on %s", lastPath)
		}
		if _, _, err := client.Wallet.GetPassInstallURL(ctx, "sample-id", "sample-id", nil); err != nil {
			t.Fatalf("Wallet.GetPassInstallURL (nil opts) failed: %v", err)
		}
		failMode = true
		if _, _, err := client.Wallet.GetPassInstallURL(ctx, "sample-id", "sample-id", &brevo.WalletGetPassInstallURLOptions{ByExtID: &boolVal}); err == nil {
			t.Fatalf("Wallet.GetPassInstallURL: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Wallet.GetPassInstallURL(ctx, "", "sample-id", &brevo.WalletGetPassInstallURLOptions{ByExtID: &boolVal}); err == nil {
			t.Fatalf("Wallet.GetPassInstallURL: expected error for invalid path param")
		}
		if _, _, err := client.Wallet.GetPassInstallURL(ctx, "sample-id", "", &brevo.WalletGetPassInstallURLOptions{ByExtID: &boolVal}); err == nil {
			t.Fatalf("Wallet.GetPassInstallURL: expected error for invalid path param")
		}
	}
	// POST /wallet/passes/{installationId}/redeem
	{
		failMode = false
		if _, _, err := client.Wallet.RedeemPass(ctx, "sample-id", brevo.WalletPassRedeemParams{}); err != nil {
			t.Fatalf("Wallet.RedeemPass failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("Wallet.RedeemPass: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Wallet.RedeemPass: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Wallet.RedeemPass(ctx, "sample-id", brevo.WalletPassRedeemParams{}); err == nil {
			t.Fatalf("Wallet.RedeemPass: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Wallet.RedeemPass(ctx, "", brevo.WalletPassRedeemParams{}); err == nil {
			t.Fatalf("Wallet.RedeemPass: expected error for invalid path param")
		}
	}
	// GET /automation/catalog
	{
		failMode = false
		if _, _, err := client.Automation.GetCatalog(ctx, &brevo.AutomationGetCatalogOptions{Category: "val"}); err != nil {
			t.Fatalf("Automation.GetCatalog failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Automation.GetCatalog: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Automation.GetCatalog: unexpected partner-key header on %s", lastPath)
		}
		if _, _, err := client.Automation.GetCatalog(ctx, nil); err != nil {
			t.Fatalf("Automation.GetCatalog (nil opts) failed: %v", err)
		}
		failMode = true
		if _, _, err := client.Automation.GetCatalog(ctx, &brevo.AutomationGetCatalogOptions{Category: "val"}); err == nil {
			t.Fatalf("Automation.GetCatalog: expected error in failMode")
		}
		failMode = false
	}
	// GET /automation/catalog/{type}/schema
	{
		failMode = false
		if _, _, err := client.Automation.GetStepSchema(ctx, "sample-id"); err != nil {
			t.Fatalf("Automation.GetStepSchema failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Automation.GetStepSchema: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Automation.GetStepSchema: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Automation.GetStepSchema(ctx, "sample-id"); err == nil {
			t.Fatalf("Automation.GetStepSchema: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Automation.GetStepSchema(ctx, ""); err == nil {
			t.Fatalf("Automation.GetStepSchema: expected error for invalid path param")
		}
	}
	// GET /automation/workflows
	{
		failMode = false
		if _, _, err := client.Automation.ListWorkflows(ctx, &brevo.AutomationListWorkflowsOptions{Name: "val", Status: "val", Limit: &intVal, Offset: &intVal, TriggerTypes: "val"}); err != nil {
			t.Fatalf("Automation.ListWorkflows failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Automation.ListWorkflows: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Automation.ListWorkflows: unexpected partner-key header on %s", lastPath)
		}
		if _, _, err := client.Automation.ListWorkflows(ctx, nil); err != nil {
			t.Fatalf("Automation.ListWorkflows (nil opts) failed: %v", err)
		}
		failMode = true
		if _, _, err := client.Automation.ListWorkflows(ctx, &brevo.AutomationListWorkflowsOptions{Name: "val", Status: "val", Limit: &intVal, Offset: &intVal, TriggerTypes: "val"}); err == nil {
			t.Fatalf("Automation.ListWorkflows: expected error in failMode")
		}
		failMode = false
	}
	// POST /automation/workflows
	{
		failMode = false
		if _, _, err := client.Automation.CreateWorkflow(ctx, brevo.AutomationCreateWorkflowParams{}); err != nil {
			t.Fatalf("Automation.CreateWorkflow failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("Automation.CreateWorkflow: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Automation.CreateWorkflow: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Automation.CreateWorkflow(ctx, brevo.AutomationCreateWorkflowParams{}); err == nil {
			t.Fatalf("Automation.CreateWorkflow: expected error in failMode")
		}
		failMode = false
	}
	// POST /automation/workflows/validate
	{
		failMode = false
		if _, _, err := client.Automation.ValidateWorkflow(ctx, brevo.ValidateWorkflowParams{}, &brevo.AutomationValidateWorkflowOptions{WorkflowID: &intVal}); err != nil {
			t.Fatalf("Automation.ValidateWorkflow failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("Automation.ValidateWorkflow: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Automation.ValidateWorkflow: unexpected partner-key header on %s", lastPath)
		}
		if _, _, err := client.Automation.ValidateWorkflow(ctx, brevo.ValidateWorkflowParams{}, nil); err != nil {
			t.Fatalf("Automation.ValidateWorkflow (nil opts) failed: %v", err)
		}
		failMode = true
		if _, _, err := client.Automation.ValidateWorkflow(ctx, brevo.ValidateWorkflowParams{}, &brevo.AutomationValidateWorkflowOptions{WorkflowID: &intVal}); err == nil {
			t.Fatalf("Automation.ValidateWorkflow: expected error in failMode")
		}
		failMode = false
	}
	// GET /automation/workflows/{workflowId}
	{
		failMode = false
		if _, _, err := client.Automation.GetWorkflow(ctx, int64(42), &brevo.AutomationGetWorkflowOptions{Format: "val"}); err != nil {
			t.Fatalf("Automation.GetWorkflow failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Automation.GetWorkflow: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Automation.GetWorkflow: unexpected partner-key header on %s", lastPath)
		}
		if _, _, err := client.Automation.GetWorkflow(ctx, int64(42), nil); err != nil {
			t.Fatalf("Automation.GetWorkflow (nil opts) failed: %v", err)
		}
		failMode = true
		if _, _, err := client.Automation.GetWorkflow(ctx, int64(42), &brevo.AutomationGetWorkflowOptions{Format: "val"}); err == nil {
			t.Fatalf("Automation.GetWorkflow: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Automation.GetWorkflow(ctx, int64(0), &brevo.AutomationGetWorkflowOptions{Format: "val"}); err == nil {
			t.Fatalf("Automation.GetWorkflow: expected error for invalid path param")
		}
	}
	// PUT /automation/workflows/{workflowId}
	{
		failMode = false
		if _, _, err := client.Automation.UpdateWorkflow(ctx, int64(42), brevo.UpdateWorkflowParams{Triggers: []brevo.UpdateWorkflowParamsTriggerItem{}, Steps: []brevo.UpdateWorkflowParamsStepItem{}}); err != nil {
			t.Fatalf("Automation.UpdateWorkflow failed: %v", err)
		}
		if lastMethod != "PUT" {
			t.Fatalf("Automation.UpdateWorkflow: method=%s want %s", lastMethod, "PUT")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Automation.UpdateWorkflow: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Automation.UpdateWorkflow(ctx, int64(42), brevo.UpdateWorkflowParams{Triggers: []brevo.UpdateWorkflowParamsTriggerItem{}, Steps: []brevo.UpdateWorkflowParamsStepItem{}}); err == nil {
			t.Fatalf("Automation.UpdateWorkflow: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Automation.UpdateWorkflow(ctx, int64(0), brevo.UpdateWorkflowParams{}); err == nil {
			t.Fatalf("Automation.UpdateWorkflow: expected error for invalid path param")
		}
	}
	// GET /automation/workflows/{workflowId}/metrics
	{
		failMode = false
		if _, _, err := client.Automation.GetWorkflowMetrics(ctx, int64(42), &brevo.AutomationGetWorkflowMetricsOptions{DateRange: "val", FromDate: "val", ToDate: "val", Include: "val"}); err != nil {
			t.Fatalf("Automation.GetWorkflowMetrics failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Automation.GetWorkflowMetrics: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Automation.GetWorkflowMetrics: unexpected partner-key header on %s", lastPath)
		}
		if _, _, err := client.Automation.GetWorkflowMetrics(ctx, int64(42), nil); err != nil {
			t.Fatalf("Automation.GetWorkflowMetrics (nil opts) failed: %v", err)
		}
		failMode = true
		if _, _, err := client.Automation.GetWorkflowMetrics(ctx, int64(42), &brevo.AutomationGetWorkflowMetricsOptions{DateRange: "val", FromDate: "val", ToDate: "val", Include: "val"}); err == nil {
			t.Fatalf("Automation.GetWorkflowMetrics: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Automation.GetWorkflowMetrics(ctx, int64(0), &brevo.AutomationGetWorkflowMetricsOptions{DateRange: "val", FromDate: "val", ToDate: "val", Include: "val"}); err == nil {
			t.Fatalf("Automation.GetWorkflowMetrics: expected error for invalid path param")
		}
	}
	// PUT /automation/workflows/{workflowId}/status
	{
		failMode = false
		if _, _, err := client.Automation.UpdateWorkflowStatus(ctx, int64(42), brevo.UpdateWorkflowStatusParams{}); err != nil {
			t.Fatalf("Automation.UpdateWorkflowStatus failed: %v", err)
		}
		if lastMethod != "PUT" {
			t.Fatalf("Automation.UpdateWorkflowStatus: method=%s want %s", lastMethod, "PUT")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Automation.UpdateWorkflowStatus: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Automation.UpdateWorkflowStatus(ctx, int64(42), brevo.UpdateWorkflowStatusParams{}); err == nil {
			t.Fatalf("Automation.UpdateWorkflowStatus: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Automation.UpdateWorkflowStatus(ctx, int64(0), brevo.UpdateWorkflowStatusParams{}); err == nil {
			t.Fatalf("Automation.UpdateWorkflowStatus: expected error for invalid path param")
		}
	}
	// GET /emailCampaigns
	{
		failMode = false
		if _, _, err := client.EmailCampaigns.List(ctx, &brevo.EmailCampaignListOptions{Type: "val", Status: "val", Statistics: "val", StartDate: "val", EndDate: "val", Limit: &intVal, Offset: &intVal, Sort: "val", ExcludeHTMLContent: &boolVal, ExcludePDFAttachment: &boolVal}); err != nil {
			t.Fatalf("EmailCampaigns.List failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("EmailCampaigns.List: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("EmailCampaigns.List: unexpected partner-key header on %s", lastPath)
		}
		if _, _, err := client.EmailCampaigns.List(ctx, nil); err != nil {
			t.Fatalf("EmailCampaigns.List (nil opts) failed: %v", err)
		}
		failMode = true
		if _, _, err := client.EmailCampaigns.List(ctx, &brevo.EmailCampaignListOptions{Type: "val", Status: "val", Statistics: "val", StartDate: "val", EndDate: "val", Limit: &intVal, Offset: &intVal, Sort: "val", ExcludeHTMLContent: &boolVal, ExcludePDFAttachment: &boolVal}); err == nil {
			t.Fatalf("EmailCampaigns.List: expected error in failMode")
		}
		failMode = false
	}
	// POST /emailCampaigns
	{
		failMode = false
		if _, _, err := client.EmailCampaigns.Create(ctx, brevo.EmailCampaignCreateParams{}); err != nil {
			t.Fatalf("EmailCampaigns.Create failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("EmailCampaigns.Create: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("EmailCampaigns.Create: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.EmailCampaigns.Create(ctx, brevo.EmailCampaignCreateParams{}); err == nil {
			t.Fatalf("EmailCampaigns.Create: expected error in failMode")
		}
		failMode = false
	}
	// POST /emailCampaigns/images
	{
		failMode = false
		if _, _, err := client.EmailCampaigns.UploadImage(ctx, brevo.UploadCampaignImageParams{}); err != nil {
			t.Fatalf("EmailCampaigns.UploadImage failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("EmailCampaigns.UploadImage: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("EmailCampaigns.UploadImage: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.EmailCampaigns.UploadImage(ctx, brevo.UploadCampaignImageParams{}); err == nil {
			t.Fatalf("EmailCampaigns.UploadImage: expected error in failMode")
		}
		failMode = false
	}
	// GET /emailCampaigns/{campaignId}
	{
		failMode = false
		if _, _, err := client.EmailCampaigns.Get(ctx, int64(42), &brevo.EmailCampaignGetOptions{Statistics: "val", ExcludeHTMLContent: &boolVal}); err != nil {
			t.Fatalf("EmailCampaigns.Get failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("EmailCampaigns.Get: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("EmailCampaigns.Get: unexpected partner-key header on %s", lastPath)
		}
		if _, _, err := client.EmailCampaigns.Get(ctx, int64(42), nil); err != nil {
			t.Fatalf("EmailCampaigns.Get (nil opts) failed: %v", err)
		}
		failMode = true
		if _, _, err := client.EmailCampaigns.Get(ctx, int64(42), &brevo.EmailCampaignGetOptions{Statistics: "val", ExcludeHTMLContent: &boolVal}); err == nil {
			t.Fatalf("EmailCampaigns.Get: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.EmailCampaigns.Get(ctx, int64(0), &brevo.EmailCampaignGetOptions{Statistics: "val", ExcludeHTMLContent: &boolVal}); err == nil {
			t.Fatalf("EmailCampaigns.Get: expected error for invalid path param")
		}
	}
	// PUT /emailCampaigns/{campaignId}
	{
		failMode = false
		if _, err := client.EmailCampaigns.Update(ctx, int64(42), brevo.EmailCampaignUpdateParams{}); err != nil {
			t.Fatalf("EmailCampaigns.Update failed: %v", err)
		}
		if lastMethod != "PUT" {
			t.Fatalf("EmailCampaigns.Update: method=%s want %s", lastMethod, "PUT")
		}
		if lastPartnerKey != "" {
			t.Fatalf("EmailCampaigns.Update: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.EmailCampaigns.Update(ctx, int64(42), brevo.EmailCampaignUpdateParams{}); err == nil {
			t.Fatalf("EmailCampaigns.Update: expected error in failMode")
		}
		failMode = false
		if _, err := client.EmailCampaigns.Update(ctx, int64(0), brevo.EmailCampaignUpdateParams{}); err == nil {
			t.Fatalf("EmailCampaigns.Update: expected error for invalid path param")
		}
	}
	// DELETE /emailCampaigns/{campaignId}
	{
		failMode = false
		if _, err := client.EmailCampaigns.Delete(ctx, int64(42)); err != nil {
			t.Fatalf("EmailCampaigns.Delete failed: %v", err)
		}
		if lastMethod != "DELETE" {
			t.Fatalf("EmailCampaigns.Delete: method=%s want %s", lastMethod, "DELETE")
		}
		if lastPartnerKey != "" {
			t.Fatalf("EmailCampaigns.Delete: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.EmailCampaigns.Delete(ctx, int64(42)); err == nil {
			t.Fatalf("EmailCampaigns.Delete: expected error in failMode")
		}
		failMode = false
		if _, err := client.EmailCampaigns.Delete(ctx, int64(0)); err == nil {
			t.Fatalf("EmailCampaigns.Delete: expected error for invalid path param")
		}
	}
	// GET /emailCampaigns/{campaignId}/abTestCampaignResult
	{
		failMode = false
		if _, _, err := client.EmailCampaigns.GetABTestResult(ctx, int64(42)); err != nil {
			t.Fatalf("EmailCampaigns.GetABTestResult failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("EmailCampaigns.GetABTestResult: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("EmailCampaigns.GetABTestResult: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.EmailCampaigns.GetABTestResult(ctx, int64(42)); err == nil {
			t.Fatalf("EmailCampaigns.GetABTestResult: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.EmailCampaigns.GetABTestResult(ctx, int64(0)); err == nil {
			t.Fatalf("EmailCampaigns.GetABTestResult: expected error for invalid path param")
		}
	}
	// POST /emailCampaigns/{campaignId}/exportRecipients
	{
		failMode = false
		if _, _, err := client.EmailCampaigns.ExportRecipients(ctx, int64(42), brevo.EmailCampaignExportRecipientsParams{}); err != nil {
			t.Fatalf("EmailCampaigns.ExportRecipients failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("EmailCampaigns.ExportRecipients: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("EmailCampaigns.ExportRecipients: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.EmailCampaigns.ExportRecipients(ctx, int64(42), brevo.EmailCampaignExportRecipientsParams{}); err == nil {
			t.Fatalf("EmailCampaigns.ExportRecipients: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.EmailCampaigns.ExportRecipients(ctx, int64(0), brevo.EmailCampaignExportRecipientsParams{}); err == nil {
			t.Fatalf("EmailCampaigns.ExportRecipients: expected error for invalid path param")
		}
	}
	// POST /emailCampaigns/{campaignId}/sendNow
	{
		failMode = false
		if _, err := client.EmailCampaigns.SendNow(ctx, int64(42)); err != nil {
			t.Fatalf("EmailCampaigns.SendNow failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("EmailCampaigns.SendNow: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("EmailCampaigns.SendNow: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.EmailCampaigns.SendNow(ctx, int64(42)); err == nil {
			t.Fatalf("EmailCampaigns.SendNow: expected error in failMode")
		}
		failMode = false
		if _, err := client.EmailCampaigns.SendNow(ctx, int64(0)); err == nil {
			t.Fatalf("EmailCampaigns.SendNow: expected error for invalid path param")
		}
	}
	// POST /emailCampaigns/{campaignId}/sendReport
	{
		failMode = false
		if _, err := client.EmailCampaigns.SendReport(ctx, int64(42), brevo.SendReportParams{}); err != nil {
			t.Fatalf("EmailCampaigns.SendReport failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("EmailCampaigns.SendReport: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("EmailCampaigns.SendReport: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.EmailCampaigns.SendReport(ctx, int64(42), brevo.SendReportParams{}); err == nil {
			t.Fatalf("EmailCampaigns.SendReport: expected error in failMode")
		}
		failMode = false
		if _, err := client.EmailCampaigns.SendReport(ctx, int64(0), brevo.SendReportParams{}); err == nil {
			t.Fatalf("EmailCampaigns.SendReport: expected error for invalid path param")
		}
	}
	// POST /emailCampaigns/{campaignId}/sendTest
	{
		failMode = false
		if _, err := client.EmailCampaigns.SendTest(ctx, int64(42), brevo.SendTestEmailParams{}); err != nil {
			t.Fatalf("EmailCampaigns.SendTest failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("EmailCampaigns.SendTest: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("EmailCampaigns.SendTest: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.EmailCampaigns.SendTest(ctx, int64(42), brevo.SendTestEmailParams{}); err == nil {
			t.Fatalf("EmailCampaigns.SendTest: expected error in failMode")
		}
		failMode = false
		if _, err := client.EmailCampaigns.SendTest(ctx, int64(0), brevo.SendTestEmailParams{}); err == nil {
			t.Fatalf("EmailCampaigns.SendTest: expected error for invalid path param")
		}
	}
	// GET /emailCampaigns/{campaignId}/sharedUrl
	{
		failMode = false
		if _, _, err := client.EmailCampaigns.GetSharedURL(ctx, int64(42)); err != nil {
			t.Fatalf("EmailCampaigns.GetSharedURL failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("EmailCampaigns.GetSharedURL: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("EmailCampaigns.GetSharedURL: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.EmailCampaigns.GetSharedURL(ctx, int64(42)); err == nil {
			t.Fatalf("EmailCampaigns.GetSharedURL: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.EmailCampaigns.GetSharedURL(ctx, int64(0)); err == nil {
			t.Fatalf("EmailCampaigns.GetSharedURL: expected error for invalid path param")
		}
	}
	// PUT /emailCampaigns/{campaignId}/status
	{
		failMode = false
		if _, err := client.EmailCampaigns.UpdateStatus(ctx, int64(42), brevo.UpdateCampaignStatusParams{}); err != nil {
			t.Fatalf("EmailCampaigns.UpdateStatus failed: %v", err)
		}
		if lastMethod != "PUT" {
			t.Fatalf("EmailCampaigns.UpdateStatus: method=%s want %s", lastMethod, "PUT")
		}
		if lastPartnerKey != "" {
			t.Fatalf("EmailCampaigns.UpdateStatus: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.EmailCampaigns.UpdateStatus(ctx, int64(42), brevo.UpdateCampaignStatusParams{}); err == nil {
			t.Fatalf("EmailCampaigns.UpdateStatus: expected error in failMode")
		}
		failMode = false
		if _, err := client.EmailCampaigns.UpdateStatus(ctx, int64(0), brevo.UpdateCampaignStatusParams{}); err == nil {
			t.Fatalf("EmailCampaigns.UpdateStatus: expected error for invalid path param")
		}
	}
	// GET /smsCampaigns
	{
		failMode = false
		if _, _, err := client.SMSCampaigns.List(ctx, &brevo.SMSCampaignListOptions{Status: "val", StartDate: "val", EndDate: "val", Limit: &intVal, Offset: &intVal, Sort: "val"}); err != nil {
			t.Fatalf("SMSCampaigns.List failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("SMSCampaigns.List: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("SMSCampaigns.List: unexpected partner-key header on %s", lastPath)
		}
		if _, _, err := client.SMSCampaigns.List(ctx, nil); err != nil {
			t.Fatalf("SMSCampaigns.List (nil opts) failed: %v", err)
		}
		failMode = true
		if _, _, err := client.SMSCampaigns.List(ctx, &brevo.SMSCampaignListOptions{Status: "val", StartDate: "val", EndDate: "val", Limit: &intVal, Offset: &intVal, Sort: "val"}); err == nil {
			t.Fatalf("SMSCampaigns.List: expected error in failMode")
		}
		failMode = false
	}
	// POST /smsCampaigns
	{
		failMode = false
		if _, _, err := client.SMSCampaigns.Create(ctx, brevo.SMSCampaignCreateParams{}); err != nil {
			t.Fatalf("SMSCampaigns.Create failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("SMSCampaigns.Create: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("SMSCampaigns.Create: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.SMSCampaigns.Create(ctx, brevo.SMSCampaignCreateParams{}); err == nil {
			t.Fatalf("SMSCampaigns.Create: expected error in failMode")
		}
		failMode = false
	}
	// GET /smsCampaigns/{campaignId}
	{
		failMode = false
		if _, _, err := client.SMSCampaigns.Get(ctx, int64(42)); err != nil {
			t.Fatalf("SMSCampaigns.Get failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("SMSCampaigns.Get: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("SMSCampaigns.Get: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.SMSCampaigns.Get(ctx, int64(42)); err == nil {
			t.Fatalf("SMSCampaigns.Get: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.SMSCampaigns.Get(ctx, int64(0)); err == nil {
			t.Fatalf("SMSCampaigns.Get: expected error for invalid path param")
		}
	}
	// PUT /smsCampaigns/{campaignId}
	{
		failMode = false
		if _, err := client.SMSCampaigns.Update(ctx, int64(42), brevo.SMSCampaignUpdateParams{}); err != nil {
			t.Fatalf("SMSCampaigns.Update failed: %v", err)
		}
		if lastMethod != "PUT" {
			t.Fatalf("SMSCampaigns.Update: method=%s want %s", lastMethod, "PUT")
		}
		if lastPartnerKey != "" {
			t.Fatalf("SMSCampaigns.Update: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.SMSCampaigns.Update(ctx, int64(42), brevo.SMSCampaignUpdateParams{}); err == nil {
			t.Fatalf("SMSCampaigns.Update: expected error in failMode")
		}
		failMode = false
		if _, err := client.SMSCampaigns.Update(ctx, int64(0), brevo.SMSCampaignUpdateParams{}); err == nil {
			t.Fatalf("SMSCampaigns.Update: expected error for invalid path param")
		}
	}
	// DELETE /smsCampaigns/{campaignId}
	{
		failMode = false
		if _, err := client.SMSCampaigns.Delete(ctx, int64(42)); err != nil {
			t.Fatalf("SMSCampaigns.Delete failed: %v", err)
		}
		if lastMethod != "DELETE" {
			t.Fatalf("SMSCampaigns.Delete: method=%s want %s", lastMethod, "DELETE")
		}
		if lastPartnerKey != "" {
			t.Fatalf("SMSCampaigns.Delete: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.SMSCampaigns.Delete(ctx, int64(42)); err == nil {
			t.Fatalf("SMSCampaigns.Delete: expected error in failMode")
		}
		failMode = false
		if _, err := client.SMSCampaigns.Delete(ctx, int64(0)); err == nil {
			t.Fatalf("SMSCampaigns.Delete: expected error for invalid path param")
		}
	}
	// POST /smsCampaigns/{campaignId}/exportRecipients
	{
		failMode = false
		if _, _, err := client.SMSCampaigns.ExportRecipients(ctx, int64(42), brevo.SMSCampaignExportRecipientsParams{}); err != nil {
			t.Fatalf("SMSCampaigns.ExportRecipients failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("SMSCampaigns.ExportRecipients: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("SMSCampaigns.ExportRecipients: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.SMSCampaigns.ExportRecipients(ctx, int64(42), brevo.SMSCampaignExportRecipientsParams{}); err == nil {
			t.Fatalf("SMSCampaigns.ExportRecipients: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.SMSCampaigns.ExportRecipients(ctx, int64(0), brevo.SMSCampaignExportRecipientsParams{}); err == nil {
			t.Fatalf("SMSCampaigns.ExportRecipients: expected error for invalid path param")
		}
	}
	// POST /smsCampaigns/{campaignId}/sendNow
	{
		failMode = false
		if _, err := client.SMSCampaigns.SendNow(ctx, int64(42)); err != nil {
			t.Fatalf("SMSCampaigns.SendNow failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("SMSCampaigns.SendNow: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("SMSCampaigns.SendNow: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.SMSCampaigns.SendNow(ctx, int64(42)); err == nil {
			t.Fatalf("SMSCampaigns.SendNow: expected error in failMode")
		}
		failMode = false
		if _, err := client.SMSCampaigns.SendNow(ctx, int64(0)); err == nil {
			t.Fatalf("SMSCampaigns.SendNow: expected error for invalid path param")
		}
	}
	// POST /smsCampaigns/{campaignId}/sendReport
	{
		failMode = false
		if _, err := client.SMSCampaigns.SendReport(ctx, int64(42), brevo.SendReportParams{}); err != nil {
			t.Fatalf("SMSCampaigns.SendReport failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("SMSCampaigns.SendReport: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("SMSCampaigns.SendReport: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.SMSCampaigns.SendReport(ctx, int64(42), brevo.SendReportParams{}); err == nil {
			t.Fatalf("SMSCampaigns.SendReport: expected error in failMode")
		}
		failMode = false
		if _, err := client.SMSCampaigns.SendReport(ctx, int64(0), brevo.SendReportParams{}); err == nil {
			t.Fatalf("SMSCampaigns.SendReport: expected error for invalid path param")
		}
	}
	// POST /smsCampaigns/{campaignId}/sendTest
	{
		failMode = false
		if _, err := client.SMSCampaigns.SendTest(ctx, int64(42), brevo.SMSCampaignSendTestParams{}); err != nil {
			t.Fatalf("SMSCampaigns.SendTest failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("SMSCampaigns.SendTest: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("SMSCampaigns.SendTest: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.SMSCampaigns.SendTest(ctx, int64(42), brevo.SMSCampaignSendTestParams{}); err == nil {
			t.Fatalf("SMSCampaigns.SendTest: expected error in failMode")
		}
		failMode = false
		if _, err := client.SMSCampaigns.SendTest(ctx, int64(0), brevo.SMSCampaignSendTestParams{}); err == nil {
			t.Fatalf("SMSCampaigns.SendTest: expected error for invalid path param")
		}
	}
	// PUT /smsCampaigns/{campaignId}/status
	{
		failMode = false
		if _, err := client.SMSCampaigns.UpdateStatus(ctx, int64(42), brevo.UpdateCampaignStatusParams{}); err != nil {
			t.Fatalf("SMSCampaigns.UpdateStatus failed: %v", err)
		}
		if lastMethod != "PUT" {
			t.Fatalf("SMSCampaigns.UpdateStatus: method=%s want %s", lastMethod, "PUT")
		}
		if lastPartnerKey != "" {
			t.Fatalf("SMSCampaigns.UpdateStatus: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.SMSCampaigns.UpdateStatus(ctx, int64(42), brevo.UpdateCampaignStatusParams{}); err == nil {
			t.Fatalf("SMSCampaigns.UpdateStatus: expected error in failMode")
		}
		failMode = false
		if _, err := client.SMSCampaigns.UpdateStatus(ctx, int64(0), brevo.UpdateCampaignStatusParams{}); err == nil {
			t.Fatalf("SMSCampaigns.UpdateStatus: expected error for invalid path param")
		}
	}
	// GET /whatsappCampaigns
	{
		failMode = false
		if _, _, err := client.WhatsAppCampaigns.List(ctx, &brevo.WhatsAppCampaignListOptions{StartDate: "val", EndDate: "val", Limit: &intVal, Offset: &intVal, Sort: "val"}); err != nil {
			t.Fatalf("WhatsAppCampaigns.List failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("WhatsAppCampaigns.List: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("WhatsAppCampaigns.List: unexpected partner-key header on %s", lastPath)
		}
		if _, _, err := client.WhatsAppCampaigns.List(ctx, nil); err != nil {
			t.Fatalf("WhatsAppCampaigns.List (nil opts) failed: %v", err)
		}
		failMode = true
		if _, _, err := client.WhatsAppCampaigns.List(ctx, &brevo.WhatsAppCampaignListOptions{StartDate: "val", EndDate: "val", Limit: &intVal, Offset: &intVal, Sort: "val"}); err == nil {
			t.Fatalf("WhatsAppCampaigns.List: expected error in failMode")
		}
		failMode = false
	}
	// POST /whatsappCampaigns
	{
		failMode = false
		if _, _, err := client.WhatsAppCampaigns.Create(ctx, brevo.WhatsAppCampaignCreateParams{}); err != nil {
			t.Fatalf("WhatsAppCampaigns.Create failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("WhatsAppCampaigns.Create: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("WhatsAppCampaigns.Create: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.WhatsAppCampaigns.Create(ctx, brevo.WhatsAppCampaignCreateParams{}); err == nil {
			t.Fatalf("WhatsAppCampaigns.Create: expected error in failMode")
		}
		failMode = false
	}
	// GET /whatsappCampaigns/config
	{
		failMode = false
		if _, _, err := client.WhatsAppCampaigns.GetConfig(ctx); err != nil {
			t.Fatalf("WhatsAppCampaigns.GetConfig failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("WhatsAppCampaigns.GetConfig: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("WhatsAppCampaigns.GetConfig: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.WhatsAppCampaigns.GetConfig(ctx); err == nil {
			t.Fatalf("WhatsAppCampaigns.GetConfig: expected error in failMode")
		}
		failMode = false
	}
	// POST /whatsappCampaigns/template
	{
		failMode = false
		if _, _, err := client.WhatsAppCampaigns.CreateTemplate(ctx, brevo.WhatsAppCampaignCreateTemplateParams{}); err != nil {
			t.Fatalf("WhatsAppCampaigns.CreateTemplate failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("WhatsAppCampaigns.CreateTemplate: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("WhatsAppCampaigns.CreateTemplate: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.WhatsAppCampaigns.CreateTemplate(ctx, brevo.WhatsAppCampaignCreateTemplateParams{}); err == nil {
			t.Fatalf("WhatsAppCampaigns.CreateTemplate: expected error in failMode")
		}
		failMode = false
	}
	// GET /whatsappCampaigns/template-list
	{
		failMode = false
		if _, _, err := client.WhatsAppCampaigns.ListTemplates(ctx, &brevo.WhatsAppCampaignListTemplatesOptions{StartDate: "val", EndDate: "val", Limit: &intVal, Offset: &intVal, Sort: "val", Source: "val"}); err != nil {
			t.Fatalf("WhatsAppCampaigns.ListTemplates failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("WhatsAppCampaigns.ListTemplates: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("WhatsAppCampaigns.ListTemplates: unexpected partner-key header on %s", lastPath)
		}
		if _, _, err := client.WhatsAppCampaigns.ListTemplates(ctx, nil); err != nil {
			t.Fatalf("WhatsAppCampaigns.ListTemplates (nil opts) failed: %v", err)
		}
		failMode = true
		if _, _, err := client.WhatsAppCampaigns.ListTemplates(ctx, &brevo.WhatsAppCampaignListTemplatesOptions{StartDate: "val", EndDate: "val", Limit: &intVal, Offset: &intVal, Sort: "val", Source: "val"}); err == nil {
			t.Fatalf("WhatsAppCampaigns.ListTemplates: expected error in failMode")
		}
		failMode = false
	}
	// POST /whatsappCampaigns/template/approval/{templateId}
	{
		failMode = false
		if _, err := client.WhatsAppCampaigns.SubmitTemplateApproval(ctx, int64(42)); err != nil {
			t.Fatalf("WhatsAppCampaigns.SubmitTemplateApproval failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("WhatsAppCampaigns.SubmitTemplateApproval: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("WhatsAppCampaigns.SubmitTemplateApproval: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.WhatsAppCampaigns.SubmitTemplateApproval(ctx, int64(42)); err == nil {
			t.Fatalf("WhatsAppCampaigns.SubmitTemplateApproval: expected error in failMode")
		}
		failMode = false
		if _, err := client.WhatsAppCampaigns.SubmitTemplateApproval(ctx, int64(0)); err == nil {
			t.Fatalf("WhatsAppCampaigns.SubmitTemplateApproval: expected error for invalid path param")
		}
	}
	// GET /whatsappCampaigns/{campaignId}
	{
		failMode = false
		if _, _, err := client.WhatsAppCampaigns.Get(ctx, int64(42)); err != nil {
			t.Fatalf("WhatsAppCampaigns.Get failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("WhatsAppCampaigns.Get: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("WhatsAppCampaigns.Get: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.WhatsAppCampaigns.Get(ctx, int64(42)); err == nil {
			t.Fatalf("WhatsAppCampaigns.Get: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.WhatsAppCampaigns.Get(ctx, int64(0)); err == nil {
			t.Fatalf("WhatsAppCampaigns.Get: expected error for invalid path param")
		}
	}
	// PUT /whatsappCampaigns/{campaignId}
	{
		failMode = false
		if _, err := client.WhatsAppCampaigns.Update(ctx, int64(42), brevo.WhatsAppCampaignUpdateParams{}); err != nil {
			t.Fatalf("WhatsAppCampaigns.Update failed: %v", err)
		}
		if lastMethod != "PUT" {
			t.Fatalf("WhatsAppCampaigns.Update: method=%s want %s", lastMethod, "PUT")
		}
		if lastPartnerKey != "" {
			t.Fatalf("WhatsAppCampaigns.Update: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.WhatsAppCampaigns.Update(ctx, int64(42), brevo.WhatsAppCampaignUpdateParams{}); err == nil {
			t.Fatalf("WhatsAppCampaigns.Update: expected error in failMode")
		}
		failMode = false
		if _, err := client.WhatsAppCampaigns.Update(ctx, int64(0), brevo.WhatsAppCampaignUpdateParams{}); err == nil {
			t.Fatalf("WhatsAppCampaigns.Update: expected error for invalid path param")
		}
	}
	// DELETE /whatsappCampaigns/{campaignId}
	{
		failMode = false
		if _, err := client.WhatsAppCampaigns.Delete(ctx, int64(42)); err != nil {
			t.Fatalf("WhatsAppCampaigns.Delete failed: %v", err)
		}
		if lastMethod != "DELETE" {
			t.Fatalf("WhatsAppCampaigns.Delete: method=%s want %s", lastMethod, "DELETE")
		}
		if lastPartnerKey != "" {
			t.Fatalf("WhatsAppCampaigns.Delete: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.WhatsAppCampaigns.Delete(ctx, int64(42)); err == nil {
			t.Fatalf("WhatsAppCampaigns.Delete: expected error in failMode")
		}
		failMode = false
		if _, err := client.WhatsAppCampaigns.Delete(ctx, int64(0)); err == nil {
			t.Fatalf("WhatsAppCampaigns.Delete: expected error for invalid path param")
		}
	}
	// GET /companies
	{
		failMode = false
		if _, _, err := client.Companies.List(ctx, &brevo.CompaniesListOptions{FiltersAttributesName: "val", LinkedContactsIDs: &intVal, LinkedDealsIDs: "val", ModifiedSince: "val", CreatedSince: "val", Page: &intVal, Limit: &intVal, Sort: "val", SortBy: "val"}); err != nil {
			t.Fatalf("Companies.List failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Companies.List: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Companies.List: unexpected partner-key header on %s", lastPath)
		}
		if _, _, err := client.Companies.List(ctx, nil); err != nil {
			t.Fatalf("Companies.List (nil opts) failed: %v", err)
		}
		failMode = true
		if _, _, err := client.Companies.List(ctx, &brevo.CompaniesListOptions{FiltersAttributesName: "val", LinkedContactsIDs: &intVal, LinkedDealsIDs: "val", ModifiedSince: "val", CreatedSince: "val", Page: &intVal, Limit: &intVal, Sort: "val", SortBy: "val"}); err == nil {
			t.Fatalf("Companies.List: expected error in failMode")
		}
		failMode = false
	}
	// POST /companies
	{
		failMode = false
		if _, _, err := client.Companies.Create(ctx, brevo.CreateCompanyParams{}); err != nil {
			t.Fatalf("Companies.Create failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("Companies.Create: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Companies.Create: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Companies.Create(ctx, brevo.CreateCompanyParams{}); err == nil {
			t.Fatalf("Companies.Create: expected error in failMode")
		}
		failMode = false
	}
	// POST /companies/import
	{
		failMode = false
		if _, _, err := client.Companies.Import(ctx, brevo.UploadFile{Filename: "data.csv", ContentType: "text/csv", Body: strings.NewReader("a,b\n1,2\n")}, map[string]any{"link_entities": true}); err != nil {
			t.Fatalf("Companies.Import failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("Companies.Import: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Companies.Import: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Companies.Import(ctx, brevo.UploadFile{Filename: "data.csv", ContentType: "text/csv", Body: strings.NewReader("a,b\n1,2\n")}, map[string]any{"link_entities": true}); err == nil {
			t.Fatalf("Companies.Import: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Companies.Import(ctx, brevo.UploadFile{Filename: "data.csv", ContentType: "text/csv", Body: strings.NewReader("a,b\n1,2\n")}, map[string]any{"bad": func() {}}); err == nil {
			t.Fatalf("Companies.Import: expected error for unmarshalable mapping")
		}
	}
	// PATCH /companies/link-unlink/{id}
	{
		failMode = false
		if _, err := client.Companies.LinkUnlink(ctx, "sample-id", brevo.CompaniesLinkUnlinkParams{}); err != nil {
			t.Fatalf("Companies.LinkUnlink failed: %v", err)
		}
		if lastMethod != "PATCH" {
			t.Fatalf("Companies.LinkUnlink: method=%s want %s", lastMethod, "PATCH")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Companies.LinkUnlink: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.Companies.LinkUnlink(ctx, "sample-id", brevo.CompaniesLinkUnlinkParams{}); err == nil {
			t.Fatalf("Companies.LinkUnlink: expected error in failMode")
		}
		failMode = false
		if _, err := client.Companies.LinkUnlink(ctx, "", brevo.CompaniesLinkUnlinkParams{}); err == nil {
			t.Fatalf("Companies.LinkUnlink: expected error for invalid path param")
		}
	}
	// GET /companies/{id}
	{
		failMode = false
		if _, _, err := client.Companies.Get(ctx, "sample-id"); err != nil {
			t.Fatalf("Companies.Get failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Companies.Get: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Companies.Get: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Companies.Get(ctx, "sample-id"); err == nil {
			t.Fatalf("Companies.Get: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Companies.Get(ctx, ""); err == nil {
			t.Fatalf("Companies.Get: expected error for invalid path param")
		}
	}
	// PATCH /companies/{id}
	{
		failMode = false
		if _, _, err := client.Companies.Update(ctx, "sample-id", brevo.UpdateCompanyParams{}); err != nil {
			t.Fatalf("Companies.Update failed: %v", err)
		}
		if lastMethod != "PATCH" {
			t.Fatalf("Companies.Update: method=%s want %s", lastMethod, "PATCH")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Companies.Update: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Companies.Update(ctx, "sample-id", brevo.UpdateCompanyParams{}); err == nil {
			t.Fatalf("Companies.Update: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Companies.Update(ctx, "", brevo.UpdateCompanyParams{}); err == nil {
			t.Fatalf("Companies.Update: expected error for invalid path param")
		}
	}
	// DELETE /companies/{id}
	{
		failMode = false
		if _, err := client.Companies.Delete(ctx, "sample-id"); err != nil {
			t.Fatalf("Companies.Delete failed: %v", err)
		}
		if lastMethod != "DELETE" {
			t.Fatalf("Companies.Delete: method=%s want %s", lastMethod, "DELETE")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Companies.Delete: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.Companies.Delete(ctx, "sample-id"); err == nil {
			t.Fatalf("Companies.Delete: expected error in failMode")
		}
		failMode = false
		if _, err := client.Companies.Delete(ctx, ""); err == nil {
			t.Fatalf("Companies.Delete: expected error for invalid path param")
		}
	}
	// POST /crm/attributes
	{
		failMode = false
		if _, _, err := client.Companies.CreateAttribute(ctx, brevo.CompaniesCreateAttributeParams{}); err != nil {
			t.Fatalf("Companies.CreateAttribute failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("Companies.CreateAttribute: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Companies.CreateAttribute: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Companies.CreateAttribute(ctx, brevo.CompaniesCreateAttributeParams{}); err == nil {
			t.Fatalf("Companies.CreateAttribute: expected error in failMode")
		}
		failMode = false
	}
	// PATCH /crm/attributes/{id}
	{
		failMode = false
		if _, err := client.Companies.UpdateAttribute(ctx, "sample-id", brevo.CompaniesUpdateAttributeParams{}); err != nil {
			t.Fatalf("Companies.UpdateAttribute failed: %v", err)
		}
		if lastMethod != "PATCH" {
			t.Fatalf("Companies.UpdateAttribute: method=%s want %s", lastMethod, "PATCH")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Companies.UpdateAttribute: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.Companies.UpdateAttribute(ctx, "sample-id", brevo.CompaniesUpdateAttributeParams{}); err == nil {
			t.Fatalf("Companies.UpdateAttribute: expected error in failMode")
		}
		failMode = false
		if _, err := client.Companies.UpdateAttribute(ctx, "", brevo.CompaniesUpdateAttributeParams{}); err == nil {
			t.Fatalf("Companies.UpdateAttribute: expected error for invalid path param")
		}
	}
	// DELETE /crm/attributes/{id}
	{
		failMode = false
		if _, err := client.Companies.DeleteAttribute(ctx, "sample-id"); err != nil {
			t.Fatalf("Companies.DeleteAttribute failed: %v", err)
		}
		if lastMethod != "DELETE" {
			t.Fatalf("Companies.DeleteAttribute: method=%s want %s", lastMethod, "DELETE")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Companies.DeleteAttribute: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.Companies.DeleteAttribute(ctx, "sample-id"); err == nil {
			t.Fatalf("Companies.DeleteAttribute: expected error in failMode")
		}
		failMode = false
		if _, err := client.Companies.DeleteAttribute(ctx, ""); err == nil {
			t.Fatalf("Companies.DeleteAttribute: expected error for invalid path param")
		}
	}
	// GET /crm/attributes/companies
	{
		failMode = false
		if _, _, err := client.Companies.ListAttributes(ctx); err != nil {
			t.Fatalf("Companies.ListAttributes failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Companies.ListAttributes: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Companies.ListAttributes: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Companies.ListAttributes(ctx); err == nil {
			t.Fatalf("Companies.ListAttributes: expected error in failMode")
		}
		failMode = false
	}
	// GET /crm/attributes/deals
	{
		failMode = false
		if _, _, err := client.Deals.ListAttributes(ctx); err != nil {
			t.Fatalf("Deals.ListAttributes failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Deals.ListAttributes: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Deals.ListAttributes: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Deals.ListAttributes(ctx); err == nil {
			t.Fatalf("Deals.ListAttributes: expected error in failMode")
		}
		failMode = false
	}
	// GET /crm/deals
	{
		failMode = false
		if _, _, err := client.Deals.List(ctx, &brevo.DealsListOptions{FiltersAttributesDealName: "val", FiltersAttributesDealOwner: "val", FiltersAttributesDealStage: "val", FiltersAttributesPipeline: "val", FiltersLinkedCompaniesIDs: "val", FiltersLinkedContactsIDs: "val", ModifiedSince: "val", CreatedSince: "val", Offset: &intVal, Limit: &intVal, Sort: "val", SortBy: "val"}); err != nil {
			t.Fatalf("Deals.List failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Deals.List: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Deals.List: unexpected partner-key header on %s", lastPath)
		}
		if _, _, err := client.Deals.List(ctx, nil); err != nil {
			t.Fatalf("Deals.List (nil opts) failed: %v", err)
		}
		failMode = true
		if _, _, err := client.Deals.List(ctx, &brevo.DealsListOptions{FiltersAttributesDealName: "val", FiltersAttributesDealOwner: "val", FiltersAttributesDealStage: "val", FiltersAttributesPipeline: "val", FiltersLinkedCompaniesIDs: "val", FiltersLinkedContactsIDs: "val", ModifiedSince: "val", CreatedSince: "val", Offset: &intVal, Limit: &intVal, Sort: "val", SortBy: "val"}); err == nil {
			t.Fatalf("Deals.List: expected error in failMode")
		}
		failMode = false
	}
	// POST /crm/deals
	{
		failMode = false
		if _, _, err := client.Deals.Create(ctx, brevo.CreateDealParams{}); err != nil {
			t.Fatalf("Deals.Create failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("Deals.Create: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Deals.Create: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Deals.Create(ctx, brevo.CreateDealParams{}); err == nil {
			t.Fatalf("Deals.Create: expected error in failMode")
		}
		failMode = false
	}
	// POST /crm/deals/import
	{
		failMode = false
		if _, _, err := client.Deals.Import(ctx, brevo.UploadFile{Filename: "data.csv", ContentType: "text/csv", Body: strings.NewReader("a,b\n1,2\n")}, map[string]any{"link_entities": true}); err != nil {
			t.Fatalf("Deals.Import failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("Deals.Import: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Deals.Import: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Deals.Import(ctx, brevo.UploadFile{Filename: "data.csv", ContentType: "text/csv", Body: strings.NewReader("a,b\n1,2\n")}, map[string]any{"link_entities": true}); err == nil {
			t.Fatalf("Deals.Import: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Deals.Import(ctx, brevo.UploadFile{Filename: "data.csv", ContentType: "text/csv", Body: strings.NewReader("a,b\n1,2\n")}, map[string]any{"bad": func() {}}); err == nil {
			t.Fatalf("Deals.Import: expected error for unmarshalable mapping")
		}
	}
	// PATCH /crm/deals/link-unlink/{id}
	{
		failMode = false
		if _, err := client.Deals.LinkUnlink(ctx, "sample-id", brevo.DealsLinkUnlinkParams{}); err != nil {
			t.Fatalf("Deals.LinkUnlink failed: %v", err)
		}
		if lastMethod != "PATCH" {
			t.Fatalf("Deals.LinkUnlink: method=%s want %s", lastMethod, "PATCH")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Deals.LinkUnlink: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.Deals.LinkUnlink(ctx, "sample-id", brevo.DealsLinkUnlinkParams{}); err == nil {
			t.Fatalf("Deals.LinkUnlink: expected error in failMode")
		}
		failMode = false
		if _, err := client.Deals.LinkUnlink(ctx, "", brevo.DealsLinkUnlinkParams{}); err == nil {
			t.Fatalf("Deals.LinkUnlink: expected error for invalid path param")
		}
	}
	// GET /crm/deals/{id}
	{
		failMode = false
		if _, _, err := client.Deals.Get(ctx, "sample-id"); err != nil {
			t.Fatalf("Deals.Get failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Deals.Get: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Deals.Get: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Deals.Get(ctx, "sample-id"); err == nil {
			t.Fatalf("Deals.Get: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Deals.Get(ctx, ""); err == nil {
			t.Fatalf("Deals.Get: expected error for invalid path param")
		}
	}
	// PATCH /crm/deals/{id}
	{
		failMode = false
		if _, err := client.Deals.Update(ctx, "sample-id", brevo.UpdateDealParams{}); err != nil {
			t.Fatalf("Deals.Update failed: %v", err)
		}
		if lastMethod != "PATCH" {
			t.Fatalf("Deals.Update: method=%s want %s", lastMethod, "PATCH")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Deals.Update: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.Deals.Update(ctx, "sample-id", brevo.UpdateDealParams{}); err == nil {
			t.Fatalf("Deals.Update: expected error in failMode")
		}
		failMode = false
		if _, err := client.Deals.Update(ctx, "", brevo.UpdateDealParams{}); err == nil {
			t.Fatalf("Deals.Update: expected error for invalid path param")
		}
	}
	// DELETE /crm/deals/{id}
	{
		failMode = false
		if _, err := client.Deals.Delete(ctx, "sample-id"); err != nil {
			t.Fatalf("Deals.Delete failed: %v", err)
		}
		if lastMethod != "DELETE" {
			t.Fatalf("Deals.Delete: method=%s want %s", lastMethod, "DELETE")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Deals.Delete: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.Deals.Delete(ctx, "sample-id"); err == nil {
			t.Fatalf("Deals.Delete: expected error in failMode")
		}
		failMode = false
		if _, err := client.Deals.Delete(ctx, ""); err == nil {
			t.Fatalf("Deals.Delete: expected error for invalid path param")
		}
	}
	// GET /crm/files
	{
		failMode = false
		if _, _, err := client.Files.List(ctx, &brevo.FilesListOptions{Entity: "val", EntityIDs: "val", DateFrom: &intVal, DateTo: &intVal, Offset: &intVal, Limit: &intVal, Sort: "val"}); err != nil {
			t.Fatalf("Files.List failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Files.List: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Files.List: unexpected partner-key header on %s", lastPath)
		}
		if _, _, err := client.Files.List(ctx, nil); err != nil {
			t.Fatalf("Files.List (nil opts) failed: %v", err)
		}
		failMode = true
		if _, _, err := client.Files.List(ctx, &brevo.FilesListOptions{Entity: "val", EntityIDs: "val", DateFrom: &intVal, DateTo: &intVal, Offset: &intVal, Limit: &intVal, Sort: "val"}); err == nil {
			t.Fatalf("Files.List: expected error in failMode")
		}
		failMode = false
	}
	// POST /crm/files
	{
		failMode = false
		if _, _, err := client.Files.Upload(ctx, brevo.UploadFile{Filename: "data.csv", ContentType: "text/csv", Body: strings.NewReader("a,b\n1,2\n")}, "comp-1", int64(7), "deal-1"); err != nil {
			t.Fatalf("Files.Upload failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("Files.Upload: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Files.Upload: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Files.Upload(ctx, brevo.UploadFile{Filename: "data.csv", ContentType: "text/csv", Body: strings.NewReader("a,b\n1,2\n")}, "comp-1", int64(7), "deal-1"); err == nil {
			t.Fatalf("Files.Upload: expected error in failMode")
		}
		failMode = false
	}
	// GET /crm/files/{id}
	{
		failMode = false
		if _, _, err := client.Files.DownloadLink(ctx, "sample-id"); err != nil {
			t.Fatalf("Files.DownloadLink failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Files.DownloadLink: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Files.DownloadLink: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Files.DownloadLink(ctx, "sample-id"); err == nil {
			t.Fatalf("Files.DownloadLink: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Files.DownloadLink(ctx, ""); err == nil {
			t.Fatalf("Files.DownloadLink: expected error for invalid path param")
		}
	}
	// DELETE /crm/files/{id}
	{
		failMode = false
		if _, err := client.Files.Delete(ctx, "sample-id"); err != nil {
			t.Fatalf("Files.Delete failed: %v", err)
		}
		if lastMethod != "DELETE" {
			t.Fatalf("Files.Delete: method=%s want %s", lastMethod, "DELETE")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Files.Delete: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.Files.Delete(ctx, "sample-id"); err == nil {
			t.Fatalf("Files.Delete: expected error in failMode")
		}
		failMode = false
		if _, err := client.Files.Delete(ctx, ""); err == nil {
			t.Fatalf("Files.Delete: expected error for invalid path param")
		}
	}
	// GET /crm/files/{id}/data
	{
		failMode = false
		if _, _, err := client.Files.Get(ctx, "sample-id"); err != nil {
			t.Fatalf("Files.Get failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Files.Get: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Files.Get: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Files.Get(ctx, "sample-id"); err == nil {
			t.Fatalf("Files.Get: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Files.Get(ctx, ""); err == nil {
			t.Fatalf("Files.Get: expected error for invalid path param")
		}
	}
	// GET /crm/notes
	{
		failMode = false
		if _, _, err := client.Notes.List(ctx, &brevo.NotesListOptions{Entity: "val", EntityIDs: "val", DateFrom: &intVal, DateTo: &intVal, Offset: &intVal, Limit: &intVal, Sort: "val"}); err != nil {
			t.Fatalf("Notes.List failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Notes.List: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Notes.List: unexpected partner-key header on %s", lastPath)
		}
		if _, _, err := client.Notes.List(ctx, nil); err != nil {
			t.Fatalf("Notes.List (nil opts) failed: %v", err)
		}
		failMode = true
		if _, _, err := client.Notes.List(ctx, &brevo.NotesListOptions{Entity: "val", EntityIDs: "val", DateFrom: &intVal, DateTo: &intVal, Offset: &intVal, Limit: &intVal, Sort: "val"}); err == nil {
			t.Fatalf("Notes.List: expected error in failMode")
		}
		failMode = false
	}
	// POST /crm/notes
	{
		failMode = false
		if _, _, err := client.Notes.Create(ctx, brevo.NoteDataParams{}); err != nil {
			t.Fatalf("Notes.Create failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("Notes.Create: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Notes.Create: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Notes.Create(ctx, brevo.NoteDataParams{}); err == nil {
			t.Fatalf("Notes.Create: expected error in failMode")
		}
		failMode = false
	}
	// GET /crm/notes/{id}
	{
		failMode = false
		if _, _, err := client.Notes.Get(ctx, "sample-id"); err != nil {
			t.Fatalf("Notes.Get failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Notes.Get: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Notes.Get: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Notes.Get(ctx, "sample-id"); err == nil {
			t.Fatalf("Notes.Get: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Notes.Get(ctx, ""); err == nil {
			t.Fatalf("Notes.Get: expected error for invalid path param")
		}
	}
	// PATCH /crm/notes/{id}
	{
		failMode = false
		if _, err := client.Notes.Update(ctx, "sample-id", brevo.NoteDataParams{}); err != nil {
			t.Fatalf("Notes.Update failed: %v", err)
		}
		if lastMethod != "PATCH" {
			t.Fatalf("Notes.Update: method=%s want %s", lastMethod, "PATCH")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Notes.Update: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.Notes.Update(ctx, "sample-id", brevo.NoteDataParams{}); err == nil {
			t.Fatalf("Notes.Update: expected error in failMode")
		}
		failMode = false
		if _, err := client.Notes.Update(ctx, "", brevo.NoteDataParams{}); err == nil {
			t.Fatalf("Notes.Update: expected error for invalid path param")
		}
	}
	// DELETE /crm/notes/{id}
	{
		failMode = false
		if _, err := client.Notes.Delete(ctx, "sample-id"); err != nil {
			t.Fatalf("Notes.Delete failed: %v", err)
		}
		if lastMethod != "DELETE" {
			t.Fatalf("Notes.Delete: method=%s want %s", lastMethod, "DELETE")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Notes.Delete: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.Notes.Delete(ctx, "sample-id"); err == nil {
			t.Fatalf("Notes.Delete: expected error in failMode")
		}
		failMode = false
		if _, err := client.Notes.Delete(ctx, ""); err == nil {
			t.Fatalf("Notes.Delete: expected error for invalid path param")
		}
	}
	// GET /crm/pipeline/details
	{
		failMode = false
		if _, _, err := client.Deals.GetPipeline(ctx); err != nil {
			t.Fatalf("Deals.GetPipeline failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Deals.GetPipeline: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Deals.GetPipeline: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Deals.GetPipeline(ctx); err == nil {
			t.Fatalf("Deals.GetPipeline: expected error in failMode")
		}
		failMode = false
	}
	// GET /crm/pipeline/details/all
	{
		failMode = false
		if _, _, err := client.Deals.ListPipelines(ctx); err != nil {
			t.Fatalf("Deals.ListPipelines failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Deals.ListPipelines: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Deals.ListPipelines: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Deals.ListPipelines(ctx); err == nil {
			t.Fatalf("Deals.ListPipelines: expected error in failMode")
		}
		failMode = false
	}
	// GET /crm/pipeline/details/{pipelineID}
	{
		failMode = false
		if _, _, err := client.Deals.GetPipelineByID(ctx, "sample-id"); err != nil {
			t.Fatalf("Deals.GetPipelineByID failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Deals.GetPipelineByID: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Deals.GetPipelineByID: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Deals.GetPipelineByID(ctx, "sample-id"); err == nil {
			t.Fatalf("Deals.GetPipelineByID: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Deals.GetPipelineByID(ctx, ""); err == nil {
			t.Fatalf("Deals.GetPipelineByID: expected error for invalid path param")
		}
	}
	// GET /crm/tasks
	{
		failMode = false
		if _, _, err := client.Tasks.List(ctx, &brevo.TasksListOptions{FilterType: "val", FilterStatus: "val", FilterDate: "val", FilterAssignTo: "val", FilterContacts: "val", FilterDeals: "val", FilterCompanies: "val", DateFrom: &intVal, DateTo: &intVal, Offset: &intVal, Limit: &intVal, Sort: "val", SortBy: "val"}); err != nil {
			t.Fatalf("Tasks.List failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Tasks.List: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Tasks.List: unexpected partner-key header on %s", lastPath)
		}
		if _, _, err := client.Tasks.List(ctx, nil); err != nil {
			t.Fatalf("Tasks.List (nil opts) failed: %v", err)
		}
		failMode = true
		if _, _, err := client.Tasks.List(ctx, &brevo.TasksListOptions{FilterType: "val", FilterStatus: "val", FilterDate: "val", FilterAssignTo: "val", FilterContacts: "val", FilterDeals: "val", FilterCompanies: "val", DateFrom: &intVal, DateTo: &intVal, Offset: &intVal, Limit: &intVal, Sort: "val", SortBy: "val"}); err == nil {
			t.Fatalf("Tasks.List: expected error in failMode")
		}
		failMode = false
	}
	// POST /crm/tasks
	{
		failMode = false
		if _, _, err := client.Tasks.Create(ctx, brevo.CreateTaskParams{}); err != nil {
			t.Fatalf("Tasks.Create failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("Tasks.Create: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Tasks.Create: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Tasks.Create(ctx, brevo.CreateTaskParams{}); err == nil {
			t.Fatalf("Tasks.Create: expected error in failMode")
		}
		failMode = false
	}
	// GET /crm/tasks/{id}
	{
		failMode = false
		if _, _, err := client.Tasks.Get(ctx, "sample-id"); err != nil {
			t.Fatalf("Tasks.Get failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Tasks.Get: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Tasks.Get: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Tasks.Get(ctx, "sample-id"); err == nil {
			t.Fatalf("Tasks.Get: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.Tasks.Get(ctx, ""); err == nil {
			t.Fatalf("Tasks.Get: expected error for invalid path param")
		}
	}
	// PATCH /crm/tasks/{id}
	{
		failMode = false
		if _, err := client.Tasks.Update(ctx, "sample-id", brevo.UpdateTaskParams{}); err != nil {
			t.Fatalf("Tasks.Update failed: %v", err)
		}
		if lastMethod != "PATCH" {
			t.Fatalf("Tasks.Update: method=%s want %s", lastMethod, "PATCH")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Tasks.Update: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.Tasks.Update(ctx, "sample-id", brevo.UpdateTaskParams{}); err == nil {
			t.Fatalf("Tasks.Update: expected error in failMode")
		}
		failMode = false
		if _, err := client.Tasks.Update(ctx, "", brevo.UpdateTaskParams{}); err == nil {
			t.Fatalf("Tasks.Update: expected error for invalid path param")
		}
	}
	// DELETE /crm/tasks/{id}
	{
		failMode = false
		if _, err := client.Tasks.Delete(ctx, "sample-id"); err != nil {
			t.Fatalf("Tasks.Delete failed: %v", err)
		}
		if lastMethod != "DELETE" {
			t.Fatalf("Tasks.Delete: method=%s want %s", lastMethod, "DELETE")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Tasks.Delete: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.Tasks.Delete(ctx, "sample-id"); err == nil {
			t.Fatalf("Tasks.Delete: expected error in failMode")
		}
		failMode = false
		if _, err := client.Tasks.Delete(ctx, ""); err == nil {
			t.Fatalf("Tasks.Delete: expected error for invalid path param")
		}
	}
	// GET /crm/tasktypes
	{
		failMode = false
		if _, _, err := client.Tasks.ListTypes(ctx); err != nil {
			t.Fatalf("Tasks.ListTypes failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("Tasks.ListTypes: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("Tasks.ListTypes: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.Tasks.ListTypes(ctx); err == nil {
			t.Fatalf("Tasks.ListTypes: expected error in failMode")
		}
		failMode = false
	}
	// POST /whatsapp/sendMessage
	{
		failMode = false
		if _, _, err := client.TransactionalWhatsApp.Send(ctx, brevo.SendWhatsAppParams{}); err != nil {
			t.Fatalf("TransactionalWhatsApp.Send failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("TransactionalWhatsApp.Send: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("TransactionalWhatsApp.Send: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.TransactionalWhatsApp.Send(ctx, brevo.SendWhatsAppParams{}); err == nil {
			t.Fatalf("TransactionalWhatsApp.Send: expected error in failMode")
		}
		failMode = false
	}
	// GET /whatsapp/statistics/events
	{
		failMode = false
		if _, _, err := client.TransactionalWhatsApp.ListEvents(ctx, &brevo.WhatsAppListEventsOptions{Limit: &intVal, Offset: &intVal, StartDate: "val", EndDate: "val", Days: &intVal, ContactNumber: "val", Event: "val", Sort: "val"}); err != nil {
			t.Fatalf("TransactionalWhatsApp.ListEvents failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("TransactionalWhatsApp.ListEvents: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("TransactionalWhatsApp.ListEvents: unexpected partner-key header on %s", lastPath)
		}
		if _, _, err := client.TransactionalWhatsApp.ListEvents(ctx, nil); err != nil {
			t.Fatalf("TransactionalWhatsApp.ListEvents (nil opts) failed: %v", err)
		}
		failMode = true
		if _, _, err := client.TransactionalWhatsApp.ListEvents(ctx, &brevo.WhatsAppListEventsOptions{Limit: &intVal, Offset: &intVal, StartDate: "val", EndDate: "val", Days: &intVal, ContactNumber: "val", Event: "val", Sort: "val"}); err == nil {
			t.Fatalf("TransactionalWhatsApp.ListEvents: expected error in failMode")
		}
		failMode = false
	}
	// GET /smtp/blockedContacts
	{
		failMode = false
		if _, _, err := client.TransactionalEmails.ListBlockedContacts(ctx, &brevo.EmailListBlockedContactsOptions{StartDate: "val", EndDate: "val", Limit: &intVal, Offset: &intVal, Senders: []string{"a"}, Sort: "val"}); err != nil {
			t.Fatalf("TransactionalEmails.ListBlockedContacts failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("TransactionalEmails.ListBlockedContacts: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("TransactionalEmails.ListBlockedContacts: unexpected partner-key header on %s", lastPath)
		}
		if _, _, err := client.TransactionalEmails.ListBlockedContacts(ctx, nil); err != nil {
			t.Fatalf("TransactionalEmails.ListBlockedContacts (nil opts) failed: %v", err)
		}
		failMode = true
		if _, _, err := client.TransactionalEmails.ListBlockedContacts(ctx, &brevo.EmailListBlockedContactsOptions{StartDate: "val", EndDate: "val", Limit: &intVal, Offset: &intVal, Senders: []string{"a"}, Sort: "val"}); err == nil {
			t.Fatalf("TransactionalEmails.ListBlockedContacts: expected error in failMode")
		}
		failMode = false
	}
	// DELETE /smtp/blockedContacts/{email}
	{
		failMode = false
		if _, err := client.TransactionalEmails.UnblockContact(ctx, "sample-id"); err != nil {
			t.Fatalf("TransactionalEmails.UnblockContact failed: %v", err)
		}
		if lastMethod != "DELETE" {
			t.Fatalf("TransactionalEmails.UnblockContact: method=%s want %s", lastMethod, "DELETE")
		}
		if lastPartnerKey != "" {
			t.Fatalf("TransactionalEmails.UnblockContact: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.TransactionalEmails.UnblockContact(ctx, "sample-id"); err == nil {
			t.Fatalf("TransactionalEmails.UnblockContact: expected error in failMode")
		}
		failMode = false
		if _, err := client.TransactionalEmails.UnblockContact(ctx, ""); err == nil {
			t.Fatalf("TransactionalEmails.UnblockContact: expected error for invalid path param")
		}
	}
	// GET /smtp/blockedDomains
	{
		failMode = false
		if _, _, err := client.TransactionalEmails.ListBlockedDomains(ctx); err != nil {
			t.Fatalf("TransactionalEmails.ListBlockedDomains failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("TransactionalEmails.ListBlockedDomains: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("TransactionalEmails.ListBlockedDomains: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.TransactionalEmails.ListBlockedDomains(ctx); err == nil {
			t.Fatalf("TransactionalEmails.ListBlockedDomains: expected error in failMode")
		}
		failMode = false
	}
	// POST /smtp/blockedDomains
	{
		failMode = false
		if _, err := client.TransactionalEmails.BlockDomain(ctx, brevo.EmailBlockDomainParams{}); err != nil {
			t.Fatalf("TransactionalEmails.BlockDomain failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("TransactionalEmails.BlockDomain: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("TransactionalEmails.BlockDomain: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.TransactionalEmails.BlockDomain(ctx, brevo.EmailBlockDomainParams{}); err == nil {
			t.Fatalf("TransactionalEmails.BlockDomain: expected error in failMode")
		}
		failMode = false
	}
	// DELETE /smtp/blockedDomains/{domain}
	{
		failMode = false
		if _, err := client.TransactionalEmails.UnblockDomain(ctx, "sample-id"); err != nil {
			t.Fatalf("TransactionalEmails.UnblockDomain failed: %v", err)
		}
		if lastMethod != "DELETE" {
			t.Fatalf("TransactionalEmails.UnblockDomain: method=%s want %s", lastMethod, "DELETE")
		}
		if lastPartnerKey != "" {
			t.Fatalf("TransactionalEmails.UnblockDomain: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.TransactionalEmails.UnblockDomain(ctx, "sample-id"); err == nil {
			t.Fatalf("TransactionalEmails.UnblockDomain: expected error in failMode")
		}
		failMode = false
		if _, err := client.TransactionalEmails.UnblockDomain(ctx, ""); err == nil {
			t.Fatalf("TransactionalEmails.UnblockDomain: expected error for invalid path param")
		}
	}
	// POST /smtp/deleteHardbounces
	{
		failMode = false
		if _, err := client.TransactionalEmails.DeleteHardBounces(ctx, brevo.EmailDeleteHardBouncesParams{}); err != nil {
			t.Fatalf("TransactionalEmails.DeleteHardBounces failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("TransactionalEmails.DeleteHardBounces: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("TransactionalEmails.DeleteHardBounces: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.TransactionalEmails.DeleteHardBounces(ctx, brevo.EmailDeleteHardBouncesParams{}); err == nil {
			t.Fatalf("TransactionalEmails.DeleteHardBounces: expected error in failMode")
		}
		failMode = false
	}
	// POST /smtp/email
	{
		failMode = false
		if _, _, err := client.TransactionalEmails.Send(ctx, brevo.SendEmailParams{}); err != nil {
			t.Fatalf("TransactionalEmails.Send failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("TransactionalEmails.Send: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("TransactionalEmails.Send: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.TransactionalEmails.Send(ctx, brevo.SendEmailParams{}); err == nil {
			t.Fatalf("TransactionalEmails.Send: expected error in failMode")
		}
		failMode = false
	}
	// DELETE /smtp/email/{identifier}
	{
		failMode = false
		if _, err := client.TransactionalEmails.DeleteScheduled(ctx, "sample-id"); err != nil {
			t.Fatalf("TransactionalEmails.DeleteScheduled failed: %v", err)
		}
		if lastMethod != "DELETE" {
			t.Fatalf("TransactionalEmails.DeleteScheduled: method=%s want %s", lastMethod, "DELETE")
		}
		if lastPartnerKey != "" {
			t.Fatalf("TransactionalEmails.DeleteScheduled: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.TransactionalEmails.DeleteScheduled(ctx, "sample-id"); err == nil {
			t.Fatalf("TransactionalEmails.DeleteScheduled: expected error in failMode")
		}
		failMode = false
		if _, err := client.TransactionalEmails.DeleteScheduled(ctx, ""); err == nil {
			t.Fatalf("TransactionalEmails.DeleteScheduled: expected error for invalid path param")
		}
	}
	// GET /smtp/emailStatus/{identifier}
	{
		failMode = false
		if _, _, err := client.TransactionalEmails.ListScheduledStatus(ctx, "sample-id", &brevo.EmailListScheduledStatusOptions{StartDate: "val", EndDate: "val", Sort: "val", Status: "val", Limit: &intVal, Offset: &intVal}); err != nil {
			t.Fatalf("TransactionalEmails.ListScheduledStatus failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("TransactionalEmails.ListScheduledStatus: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("TransactionalEmails.ListScheduledStatus: unexpected partner-key header on %s", lastPath)
		}
		if _, _, err := client.TransactionalEmails.ListScheduledStatus(ctx, "sample-id", nil); err != nil {
			t.Fatalf("TransactionalEmails.ListScheduledStatus (nil opts) failed: %v", err)
		}
		failMode = true
		if _, _, err := client.TransactionalEmails.ListScheduledStatus(ctx, "sample-id", &brevo.EmailListScheduledStatusOptions{StartDate: "val", EndDate: "val", Sort: "val", Status: "val", Limit: &intVal, Offset: &intVal}); err == nil {
			t.Fatalf("TransactionalEmails.ListScheduledStatus: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.TransactionalEmails.ListScheduledStatus(ctx, "", &brevo.EmailListScheduledStatusOptions{StartDate: "val", EndDate: "val", Sort: "val", Status: "val", Limit: &intVal, Offset: &intVal}); err == nil {
			t.Fatalf("TransactionalEmails.ListScheduledStatus: expected error for invalid path param")
		}
	}
	// GET /smtp/emails
	{
		failMode = false
		if _, _, err := client.TransactionalEmails.List(ctx, &brevo.EmailListOptions{Email: "val", TemplateID: &intVal, MessageID: "val", StartDate: "val", EndDate: "val", Sort: "val", Limit: &intVal, Offset: &intVal}); err != nil {
			t.Fatalf("TransactionalEmails.List failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("TransactionalEmails.List: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("TransactionalEmails.List: unexpected partner-key header on %s", lastPath)
		}
		if _, _, err := client.TransactionalEmails.List(ctx, nil); err != nil {
			t.Fatalf("TransactionalEmails.List (nil opts) failed: %v", err)
		}
		failMode = true
		if _, _, err := client.TransactionalEmails.List(ctx, &brevo.EmailListOptions{Email: "val", TemplateID: &intVal, MessageID: "val", StartDate: "val", EndDate: "val", Sort: "val", Limit: &intVal, Offset: &intVal}); err == nil {
			t.Fatalf("TransactionalEmails.List: expected error in failMode")
		}
		failMode = false
	}
	// GET /smtp/emails/{uuid}
	{
		failMode = false
		if _, _, err := client.TransactionalEmails.Get(ctx, "sample-id"); err != nil {
			t.Fatalf("TransactionalEmails.Get failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("TransactionalEmails.Get: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("TransactionalEmails.Get: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.TransactionalEmails.Get(ctx, "sample-id"); err == nil {
			t.Fatalf("TransactionalEmails.Get: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.TransactionalEmails.Get(ctx, ""); err == nil {
			t.Fatalf("TransactionalEmails.Get: expected error for invalid path param")
		}
	}
	// DELETE /smtp/log/{identifier}
	{
		failMode = false
		if _, err := client.TransactionalEmails.DeleteLog(ctx, "sample-id", &brevo.EmailDeleteLogOptions{FromDate: "val", ToDate: "val"}); err != nil {
			t.Fatalf("TransactionalEmails.DeleteLog failed: %v", err)
		}
		if lastMethod != "DELETE" {
			t.Fatalf("TransactionalEmails.DeleteLog: method=%s want %s", lastMethod, "DELETE")
		}
		if lastPartnerKey != "" {
			t.Fatalf("TransactionalEmails.DeleteLog: unexpected partner-key header on %s", lastPath)
		}
		if _, err := client.TransactionalEmails.DeleteLog(ctx, "sample-id", nil); err != nil {
			t.Fatalf("TransactionalEmails.DeleteLog (nil opts) failed: %v", err)
		}
		failMode = true
		if _, err := client.TransactionalEmails.DeleteLog(ctx, "sample-id", &brevo.EmailDeleteLogOptions{FromDate: "val", ToDate: "val"}); err == nil {
			t.Fatalf("TransactionalEmails.DeleteLog: expected error in failMode")
		}
		failMode = false
		if _, err := client.TransactionalEmails.DeleteLog(ctx, "", &brevo.EmailDeleteLogOptions{FromDate: "val", ToDate: "val"}); err == nil {
			t.Fatalf("TransactionalEmails.DeleteLog: expected error for invalid path param")
		}
	}
	// GET /smtp/statistics/aggregatedReport
	{
		failMode = false
		if _, _, err := client.TransactionalEmails.GetAggregatedReport(ctx, &brevo.EmailGetAggregatedReportOptions{StartDate: "val", EndDate: "val", Days: &intVal, Tag: "val"}); err != nil {
			t.Fatalf("TransactionalEmails.GetAggregatedReport failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("TransactionalEmails.GetAggregatedReport: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("TransactionalEmails.GetAggregatedReport: unexpected partner-key header on %s", lastPath)
		}
		if _, _, err := client.TransactionalEmails.GetAggregatedReport(ctx, nil); err != nil {
			t.Fatalf("TransactionalEmails.GetAggregatedReport (nil opts) failed: %v", err)
		}
		failMode = true
		if _, _, err := client.TransactionalEmails.GetAggregatedReport(ctx, &brevo.EmailGetAggregatedReportOptions{StartDate: "val", EndDate: "val", Days: &intVal, Tag: "val"}); err == nil {
			t.Fatalf("TransactionalEmails.GetAggregatedReport: expected error in failMode")
		}
		failMode = false
	}
	// GET /smtp/statistics/events
	{
		failMode = false
		if _, _, err := client.TransactionalEmails.ListEvents(ctx, &brevo.EmailListEventsOptions{Limit: &intVal, Offset: &intVal, StartDate: "val", EndDate: "val", Days: &intVal, Email: "val", Event: "val", Tags: "val", MessageID: "val", TemplateID: &intVal, Sort: "val"}); err != nil {
			t.Fatalf("TransactionalEmails.ListEvents failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("TransactionalEmails.ListEvents: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("TransactionalEmails.ListEvents: unexpected partner-key header on %s", lastPath)
		}
		if _, _, err := client.TransactionalEmails.ListEvents(ctx, nil); err != nil {
			t.Fatalf("TransactionalEmails.ListEvents (nil opts) failed: %v", err)
		}
		failMode = true
		if _, _, err := client.TransactionalEmails.ListEvents(ctx, &brevo.EmailListEventsOptions{Limit: &intVal, Offset: &intVal, StartDate: "val", EndDate: "val", Days: &intVal, Email: "val", Event: "val", Tags: "val", MessageID: "val", TemplateID: &intVal, Sort: "val"}); err == nil {
			t.Fatalf("TransactionalEmails.ListEvents: expected error in failMode")
		}
		failMode = false
	}
	// GET /smtp/statistics/reports
	{
		failMode = false
		if _, _, err := client.TransactionalEmails.ListReports(ctx, &brevo.EmailListReportsOptions{Limit: &intVal, Offset: &intVal, StartDate: "val", EndDate: "val", Days: &intVal, Tag: "val", Sort: "val"}); err != nil {
			t.Fatalf("TransactionalEmails.ListReports failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("TransactionalEmails.ListReports: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("TransactionalEmails.ListReports: unexpected partner-key header on %s", lastPath)
		}
		if _, _, err := client.TransactionalEmails.ListReports(ctx, nil); err != nil {
			t.Fatalf("TransactionalEmails.ListReports (nil opts) failed: %v", err)
		}
		failMode = true
		if _, _, err := client.TransactionalEmails.ListReports(ctx, &brevo.EmailListReportsOptions{Limit: &intVal, Offset: &intVal, StartDate: "val", EndDate: "val", Days: &intVal, Tag: "val", Sort: "val"}); err == nil {
			t.Fatalf("TransactionalEmails.ListReports: expected error in failMode")
		}
		failMode = false
	}
	// POST /smtp/template/convert-html
	{
		failMode = false
		if _, _, err := client.EmailEditor.ConvertHTML(ctx, brevo.EditorConvertHTMLParams{}); err != nil {
			t.Fatalf("EmailEditor.ConvertHTML failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("EmailEditor.ConvertHTML: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("EmailEditor.ConvertHTML: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.EmailEditor.ConvertHTML(ctx, brevo.EditorConvertHTMLParams{}); err == nil {
			t.Fatalf("EmailEditor.ConvertHTML: expected error in failMode")
		}
		failMode = false
	}
	// POST /smtp/template/preview
	{
		failMode = false
		if _, _, err := client.TransactionalEmails.PreviewTemplate(ctx, brevo.PreviewTemplateParams{}); err != nil {
			t.Fatalf("TransactionalEmails.PreviewTemplate failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("TransactionalEmails.PreviewTemplate: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("TransactionalEmails.PreviewTemplate: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.TransactionalEmails.PreviewTemplate(ctx, brevo.PreviewTemplateParams{}); err == nil {
			t.Fatalf("TransactionalEmails.PreviewTemplate: expected error in failMode")
		}
		failMode = false
	}
	// POST /smtp/template/user-templates
	{
		failMode = false
		if _, _, err := client.EmailEditor.CreateTemplate(ctx, brevo.EditorCreateTemplateParams{}); err != nil {
			t.Fatalf("EmailEditor.CreateTemplate failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("EmailEditor.CreateTemplate: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("EmailEditor.CreateTemplate: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.EmailEditor.CreateTemplate(ctx, brevo.EditorCreateTemplateParams{}); err == nil {
			t.Fatalf("EmailEditor.CreateTemplate: expected error in failMode")
		}
		failMode = false
	}
	// PUT /smtp/template/user-templates/{templateId}
	{
		failMode = false
		if _, _, err := client.EmailEditor.UpdateTemplate(ctx, int64(42), brevo.EditorUpdateTemplateParams{}); err != nil {
			t.Fatalf("EmailEditor.UpdateTemplate failed: %v", err)
		}
		if lastMethod != "PUT" {
			t.Fatalf("EmailEditor.UpdateTemplate: method=%s want %s", lastMethod, "PUT")
		}
		if lastPartnerKey != "" {
			t.Fatalf("EmailEditor.UpdateTemplate: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.EmailEditor.UpdateTemplate(ctx, int64(42), brevo.EditorUpdateTemplateParams{}); err == nil {
			t.Fatalf("EmailEditor.UpdateTemplate: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.EmailEditor.UpdateTemplate(ctx, int64(0), brevo.EditorUpdateTemplateParams{}); err == nil {
			t.Fatalf("EmailEditor.UpdateTemplate: expected error for invalid path param")
		}
	}
	// GET /smtp/templates
	{
		failMode = false
		if _, _, err := client.TransactionalEmails.ListTemplates(ctx, &brevo.EmailListTemplatesOptions{TemplateStatus: &boolVal, Limit: &intVal, Offset: &intVal, Sort: "val", EditorType: "val"}); err != nil {
			t.Fatalf("TransactionalEmails.ListTemplates failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("TransactionalEmails.ListTemplates: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("TransactionalEmails.ListTemplates: unexpected partner-key header on %s", lastPath)
		}
		if _, _, err := client.TransactionalEmails.ListTemplates(ctx, nil); err != nil {
			t.Fatalf("TransactionalEmails.ListTemplates (nil opts) failed: %v", err)
		}
		failMode = true
		if _, _, err := client.TransactionalEmails.ListTemplates(ctx, &brevo.EmailListTemplatesOptions{TemplateStatus: &boolVal, Limit: &intVal, Offset: &intVal, Sort: "val", EditorType: "val"}); err == nil {
			t.Fatalf("TransactionalEmails.ListTemplates: expected error in failMode")
		}
		failMode = false
	}
	// POST /smtp/templates
	{
		failMode = false
		if _, _, err := client.TransactionalEmails.CreateTemplate(ctx, brevo.EmailCreateTemplateParams{}); err != nil {
			t.Fatalf("TransactionalEmails.CreateTemplate failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("TransactionalEmails.CreateTemplate: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("TransactionalEmails.CreateTemplate: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.TransactionalEmails.CreateTemplate(ctx, brevo.EmailCreateTemplateParams{}); err == nil {
			t.Fatalf("TransactionalEmails.CreateTemplate: expected error in failMode")
		}
		failMode = false
	}
	// GET /smtp/templates/{templateId}
	{
		failMode = false
		if _, _, err := client.TransactionalEmails.GetTemplate(ctx, "sample-id"); err != nil {
			t.Fatalf("TransactionalEmails.GetTemplate failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("TransactionalEmails.GetTemplate: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("TransactionalEmails.GetTemplate: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.TransactionalEmails.GetTemplate(ctx, "sample-id"); err == nil {
			t.Fatalf("TransactionalEmails.GetTemplate: expected error in failMode")
		}
		failMode = false
		if _, _, err := client.TransactionalEmails.GetTemplate(ctx, ""); err == nil {
			t.Fatalf("TransactionalEmails.GetTemplate: expected error for invalid path param")
		}
	}
	// PUT /smtp/templates/{templateId}
	{
		failMode = false
		if _, err := client.TransactionalEmails.UpdateTemplate(ctx, "sample-id", brevo.EmailUpdateTemplateParams{}); err != nil {
			t.Fatalf("TransactionalEmails.UpdateTemplate failed: %v", err)
		}
		if lastMethod != "PUT" {
			t.Fatalf("TransactionalEmails.UpdateTemplate: method=%s want %s", lastMethod, "PUT")
		}
		if lastPartnerKey != "" {
			t.Fatalf("TransactionalEmails.UpdateTemplate: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.TransactionalEmails.UpdateTemplate(ctx, "sample-id", brevo.EmailUpdateTemplateParams{}); err == nil {
			t.Fatalf("TransactionalEmails.UpdateTemplate: expected error in failMode")
		}
		failMode = false
		if _, err := client.TransactionalEmails.UpdateTemplate(ctx, "", brevo.EmailUpdateTemplateParams{}); err == nil {
			t.Fatalf("TransactionalEmails.UpdateTemplate: expected error for invalid path param")
		}
	}
	// DELETE /smtp/templates/{templateId}
	{
		failMode = false
		if _, err := client.TransactionalEmails.DeleteTemplate(ctx, int64(42)); err != nil {
			t.Fatalf("TransactionalEmails.DeleteTemplate failed: %v", err)
		}
		if lastMethod != "DELETE" {
			t.Fatalf("TransactionalEmails.DeleteTemplate: method=%s want %s", lastMethod, "DELETE")
		}
		if lastPartnerKey != "" {
			t.Fatalf("TransactionalEmails.DeleteTemplate: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.TransactionalEmails.DeleteTemplate(ctx, int64(42)); err == nil {
			t.Fatalf("TransactionalEmails.DeleteTemplate: expected error in failMode")
		}
		failMode = false
		if _, err := client.TransactionalEmails.DeleteTemplate(ctx, int64(0)); err == nil {
			t.Fatalf("TransactionalEmails.DeleteTemplate: expected error for invalid path param")
		}
	}
	// POST /smtp/templates/{templateId}/sendTest
	{
		failMode = false
		if _, err := client.TransactionalEmails.SendTestTemplate(ctx, int64(42), brevo.SendTestEmailParams{}); err != nil {
			t.Fatalf("TransactionalEmails.SendTestTemplate failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("TransactionalEmails.SendTestTemplate: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("TransactionalEmails.SendTestTemplate: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, err := client.TransactionalEmails.SendTestTemplate(ctx, int64(42), brevo.SendTestEmailParams{}); err == nil {
			t.Fatalf("TransactionalEmails.SendTestTemplate: expected error in failMode")
		}
		failMode = false
		if _, err := client.TransactionalEmails.SendTestTemplate(ctx, int64(0), brevo.SendTestEmailParams{}); err == nil {
			t.Fatalf("TransactionalEmails.SendTestTemplate: expected error for invalid path param")
		}
	}
	// POST /transactionalSMS/send
	{
		failMode = false
		if _, _, err := client.TransactionalSMS.Send(ctx, brevo.SendSMSParams{}); err != nil {
			t.Fatalf("TransactionalSMS.Send failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("TransactionalSMS.Send: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("TransactionalSMS.Send: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.TransactionalSMS.Send(ctx, brevo.SendSMSParams{}); err == nil {
			t.Fatalf("TransactionalSMS.Send: expected error in failMode")
		}
		failMode = false
	}
	// POST /transactionalSMS/sms
	{
		failMode = false
		if _, _, err := client.TransactionalSMS.SendAsync(ctx, brevo.SendSMSParams{}); err != nil {
			t.Fatalf("TransactionalSMS.SendAsync failed: %v", err)
		}
		if lastMethod != "POST" {
			t.Fatalf("TransactionalSMS.SendAsync: method=%s want %s", lastMethod, "POST")
		}
		if lastPartnerKey != "" {
			t.Fatalf("TransactionalSMS.SendAsync: unexpected partner-key header on %s", lastPath)
		}
		failMode = true
		if _, _, err := client.TransactionalSMS.SendAsync(ctx, brevo.SendSMSParams{}); err == nil {
			t.Fatalf("TransactionalSMS.SendAsync: expected error in failMode")
		}
		failMode = false
	}
	// GET /transactionalSMS/statistics/aggregatedReport
	{
		failMode = false
		if _, _, err := client.TransactionalSMS.GetAggregatedReport(ctx, &brevo.SMSGetAggregatedReportOptions{StartDate: "val", EndDate: "val", Days: &intVal, Tag: "val"}); err != nil {
			t.Fatalf("TransactionalSMS.GetAggregatedReport failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("TransactionalSMS.GetAggregatedReport: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("TransactionalSMS.GetAggregatedReport: unexpected partner-key header on %s", lastPath)
		}
		if _, _, err := client.TransactionalSMS.GetAggregatedReport(ctx, nil); err != nil {
			t.Fatalf("TransactionalSMS.GetAggregatedReport (nil opts) failed: %v", err)
		}
		failMode = true
		if _, _, err := client.TransactionalSMS.GetAggregatedReport(ctx, &brevo.SMSGetAggregatedReportOptions{StartDate: "val", EndDate: "val", Days: &intVal, Tag: "val"}); err == nil {
			t.Fatalf("TransactionalSMS.GetAggregatedReport: expected error in failMode")
		}
		failMode = false
	}
	// GET /transactionalSMS/statistics/events
	{
		failMode = false
		if _, _, err := client.TransactionalSMS.ListEvents(ctx, &brevo.SMSListEventsOptions{Limit: &intVal, StartDate: "val", EndDate: "val", Offset: &intVal, Days: &intVal, PhoneNumber: "val", Event: "val", Tags: "val", Sort: "val"}); err != nil {
			t.Fatalf("TransactionalSMS.ListEvents failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("TransactionalSMS.ListEvents: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("TransactionalSMS.ListEvents: unexpected partner-key header on %s", lastPath)
		}
		if _, _, err := client.TransactionalSMS.ListEvents(ctx, nil); err != nil {
			t.Fatalf("TransactionalSMS.ListEvents (nil opts) failed: %v", err)
		}
		failMode = true
		if _, _, err := client.TransactionalSMS.ListEvents(ctx, &brevo.SMSListEventsOptions{Limit: &intVal, StartDate: "val", EndDate: "val", Offset: &intVal, Days: &intVal, PhoneNumber: "val", Event: "val", Tags: "val", Sort: "val"}); err == nil {
			t.Fatalf("TransactionalSMS.ListEvents: expected error in failMode")
		}
		failMode = false
	}
	// GET /transactionalSMS/statistics/reports
	{
		failMode = false
		if _, _, err := client.TransactionalSMS.ListReports(ctx, &brevo.SMSListReportsOptions{StartDate: "val", EndDate: "val", Days: &intVal, Tag: "val", Sort: "val"}); err != nil {
			t.Fatalf("TransactionalSMS.ListReports failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("TransactionalSMS.ListReports: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("TransactionalSMS.ListReports: unexpected partner-key header on %s", lastPath)
		}
		if _, _, err := client.TransactionalSMS.ListReports(ctx, nil); err != nil {
			t.Fatalf("TransactionalSMS.ListReports (nil opts) failed: %v", err)
		}
		failMode = true
		if _, _, err := client.TransactionalSMS.ListReports(ctx, &brevo.SMSListReportsOptions{StartDate: "val", EndDate: "val", Days: &intVal, Tag: "val", Sort: "val"}); err == nil {
			t.Fatalf("TransactionalSMS.ListReports: expected error in failMode")
		}
		failMode = false
	}
	// GET /transactionalSMS/templates
	{
		failMode = false
		if _, _, err := client.SMSTemplates.List(ctx, &brevo.SMSTemplateListOptions{Limit: &intVal, Offset: &intVal, Sort: "val"}); err != nil {
			t.Fatalf("SMSTemplates.List failed: %v", err)
		}
		if lastMethod != "GET" {
			t.Fatalf("SMSTemplates.List: method=%s want %s", lastMethod, "GET")
		}
		if lastPartnerKey != "" {
			t.Fatalf("SMSTemplates.List: unexpected partner-key header on %s", lastPath)
		}
		if _, _, err := client.SMSTemplates.List(ctx, nil); err != nil {
			t.Fatalf("SMSTemplates.List (nil opts) failed: %v", err)
		}
		failMode = true
		if _, _, err := client.SMSTemplates.List(ctx, &brevo.SMSTemplateListOptions{Limit: &intVal, Offset: &intVal, Sort: "val"}); err == nil {
			t.Fatalf("SMSTemplates.List: expected error in failMode")
		}
		failMode = false
	}
}

// TestAllResponseTypesNullAndExtra verifies that every response struct in
// package brevo accepts JSON null, decodes objects whose fields are all null,
// preserves unknown JSON fields in Extra across MarshalJSON/UnmarshalJSON
// round-trips, and rejects malformed JSON.
func TestAllResponseTypesNullAndExtra(t *testing.T) {
	t.Parallel()

	types := []reflect.Type{
		reflect.TypeFor[brevo.WebhookEvent](),
		reflect.TypeFor[brevo.AccountAddress](),
		reflect.TypeFor[brevo.AccountMarketingAutomation](),
		reflect.TypeFor[brevo.AccountPlanItem](),
		reflect.TypeFor[brevo.AccountPlanVerticalItemUsers](),
		reflect.TypeFor[brevo.AccountPlanVerticalItem](),
		reflect.TypeFor[brevo.AccountRelayData](),
		reflect.TypeFor[brevo.AccountRelay](),
		reflect.TypeFor[brevo.Account](),
		reflect.TypeFor[brevo.MessageResult](),
		reflect.TypeFor[brevo.BrandingGetResultBrandingFontItem](),
		reflect.TypeFor[brevo.BrandingGetResultBrandingSocialMediaLinkItem](),
		reflect.TypeFor[brevo.BrandingGetResultBrandingSocialMediaIconItem](),
		reflect.TypeFor[brevo.BrandingGetResultBranding](),
		reflect.TypeFor[brevo.BrandingGetResult](),
		reflect.TypeFor[brevo.BrandingFetchFromWebsiteResult](),
		reflect.TypeFor[brevo.BrandingListSocialIconsResult](),
		reflect.TypeFor[brevo.StringIDResult](),
		reflect.TypeFor[brevo.CorporateGetGroupResultGroup](),
		reflect.TypeFor[brevo.CorporateGetGroupResultSubAccountItem](),
		reflect.TypeFor[brevo.CorporateGetGroupResultUserItem](),
		reflect.TypeFor[brevo.CorporateGetGroupResult](),
		reflect.TypeFor[brevo.CorporateListGroupsResultItem](),
		reflect.TypeFor[brevo.CorporateListInvitedUsersUserItemFeatureAccess](),
		reflect.TypeFor[brevo.CorporateListInvitedUsersResultUserItemGroups](),
		reflect.TypeFor[brevo.CorporateListInvitedUsersResultUserItem](),
		reflect.TypeFor[brevo.CorporateListInvitedUsersResult](),
		reflect.TypeFor[brevo.CorporateListIPsResultItem](),
		reflect.TypeFor[brevo.CorporateGetResultBillingInfoAddress](),
		reflect.TypeFor[brevo.CorporateGetResultBillingInfoName](),
		reflect.TypeFor[brevo.CorporateGetResultBillingInfo](),
		reflect.TypeFor[brevo.CorporateGetResultPlanInfoFeatureItem](),
		reflect.TypeFor[brevo.CorporateGetResultPlanInfo](),
		reflect.TypeFor[brevo.CorporateGetResult](),
		reflect.TypeFor[brevo.SSOToken](),
		reflect.TypeFor[brevo.CorporateListSubAccountsResultSubAccountItem](),
		reflect.TypeFor[brevo.CorporateListSubAccountsResult](),
		reflect.TypeFor[brevo.IDResult](),
		reflect.TypeFor[brevo.CorporateCreateSubAccountKeyResult](),
		reflect.TypeFor[brevo.CorporateGetSubAccountPlanInfoCreditsEmails](),
		reflect.TypeFor[brevo.CorporateGetSubAccountResultPlanInfoCredits](),
		reflect.TypeFor[brevo.CorporateGetSubAccountResultPlanInfoFeatures](),
		reflect.TypeFor[brevo.CorporateGetSubAccountResultPlanInfo](),
		reflect.TypeFor[brevo.CorporateGetSubAccountResult](),
		reflect.TypeFor[brevo.CorporateSubAccountAPIKeyPrivilegeItem](),
		reflect.TypeFor[brevo.CorporateSubAccountAPIKey](),
		reflect.TypeFor[brevo.CorporateSubAccountAPIKeyList](),
		reflect.TypeFor[brevo.CorporateDeleteSubAccountKeyResult](),
		reflect.TypeFor[brevo.CorporateGetUserPermissionsResult](),
		reflect.TypeFor[brevo.AccountListActivitiesResultLogItem](),
		reflect.TypeFor[brevo.AccountListActivitiesResult](),
		reflect.TypeFor[brevo.UsersListInvitedResultUserItemFeatureAccess](),
		reflect.TypeFor[brevo.UsersListInvitedResultUserItem](),
		reflect.TypeFor[brevo.UsersListInvitedResult](),
		reflect.TypeFor[brevo.UsersListCustomRolesResultRoleItem](),
		reflect.TypeFor[brevo.UsersListCustomRolesResult](),
		reflect.TypeFor[brevo.UsersGetCustomRoleResultPrivilegeItem](),
		reflect.TypeFor[brevo.UsersGetCustomRoleResult](),
		reflect.TypeFor[brevo.UsersRevokePermissionResult](),
		reflect.TypeFor[brevo.UsersSendInvitationResult](),
		reflect.TypeFor[brevo.UsersUpdatePermissionResult](),
		reflect.TypeFor[brevo.UsersGetPermissionsResultRole](),
		reflect.TypeFor[brevo.UsersGetPermissionsResult](),
		reflect.TypeFor[brevo.ProcessInfoImport](),
		reflect.TypeFor[brevo.ProcessInfo](),
		reflect.TypeFor[brevo.Process](),
		reflect.TypeFor[brevo.ProcessList](),
		reflect.TypeFor[brevo.SendersListResultSenderItemIPsItem](),
		reflect.TypeFor[brevo.SendersListResultSenderItem](),
		reflect.TypeFor[brevo.SendersListResult](),
		reflect.TypeFor[brevo.SendersCreateResult](),
		reflect.TypeFor[brevo.DomainsListResultDomainItemCreator](),
		reflect.TypeFor[brevo.DomainsListResultDomainItem](),
		reflect.TypeFor[brevo.DomainsListResult](),
		reflect.TypeFor[brevo.DomainsCreateResultDNSRecordsBrevoCode](),
		reflect.TypeFor[brevo.DomainsCreateResultDNSRecords](),
		reflect.TypeFor[brevo.DomainsCreateResult](),
		reflect.TypeFor[brevo.DomainsGetResult](),
		reflect.TypeFor[brevo.DomainsAuthenticateResult](),
		reflect.TypeFor[brevo.SendersListAllIPsResultIPsItem](),
		reflect.TypeFor[brevo.SendersListAllIPsResult](),
		reflect.TypeFor[brevo.SendersListIPsResultIPsItem](),
		reflect.TypeFor[brevo.SendersListIPsResult](),
		reflect.TypeFor[brevo.WebhookAuth](),
		reflect.TypeFor[brevo.KeyValue](),
		reflect.TypeFor[brevo.Webhook](),
		reflect.TypeFor[brevo.WebhookList](),
		reflect.TypeFor[brevo.ProcessIDResult](),
		reflect.TypeFor[brevo.FeedListResultFeedItemHeaderItem](),
		reflect.TypeFor[brevo.FeedListResultFeedItem](),
		reflect.TypeFor[brevo.FeedListResult](),
		reflect.TypeFor[brevo.FeedGetResult](),
		reflect.TypeFor[brevo.CustomObjectUpsertBatchResult](),
		reflect.TypeFor[brevo.CustomObjectListRecordsItemRecordItem](),
		reflect.TypeFor[brevo.CustomObjectListRecordsItemAssociationItem](),
		reflect.TypeFor[brevo.CustomObjectListRecordsRecordItemIdentifiers](),
		reflect.TypeFor[brevo.CustomObjectListRecordsResultRecordItem](),
		reflect.TypeFor[brevo.CustomObjectListRecordsResult](),
		reflect.TypeFor[brevo.CustomObjectListAssociatedResultItemSource](),
		reflect.TypeFor[brevo.CustomObjectListAssociatedResultItemObject](),
		reflect.TypeFor[brevo.CustomObjectListAssociatedRecordsResultItem](),
		reflect.TypeFor[brevo.CustomObjectListAssociatedResultErrorItem](),
		reflect.TypeFor[brevo.CustomObjectListAssociatedRecordsResult](),
		reflect.TypeFor[brevo.ConsentGroupItem](),
		reflect.TypeFor[brevo.ContactListContactItem](),
		reflect.TypeFor[brevo.ContactList](),
		reflect.TypeFor[brevo.ContactsListAttributesItemEnumerationItem](),
		reflect.TypeFor[brevo.ContactsListAttributesResultAttributeItem](),
		reflect.TypeFor[brevo.ContactsListAttributesResult](),
		reflect.TypeFor[brevo.FolderItem](),
		reflect.TypeFor[brevo.ContactsListFoldersResult](),
		reflect.TypeFor[brevo.Folder](),
		reflect.TypeFor[brevo.ContactsListFolderListsResult](),
		reflect.TypeFor[brevo.ContactsListListsResultListItem](),
		reflect.TypeFor[brevo.ContactsListListsResult](),
		reflect.TypeFor[brevo.CampaignStats](),
		reflect.TypeFor[brevo.ContactsGetListResultCampaignStatItem](),
		reflect.TypeFor[brevo.ContactsGetListResult](),
		reflect.TypeFor[brevo.ContactListChangeResultContacts](),
		reflect.TypeFor[brevo.ContactListChangeResult](),
		reflect.TypeFor[brevo.ContactsListSegmentsResultSegmentItem](),
		reflect.TypeFor[brevo.ContactsListSegmentsResult](),
		reflect.TypeFor[brevo.ConsentGroup](),
		reflect.TypeFor[brevo.ConsentGroupListResult](),
		reflect.TypeFor[brevo.ContactStatisticsClickedItemLinkItem](),
		reflect.TypeFor[brevo.ContactStatisticsClickedItem](),
		reflect.TypeFor[brevo.ContactStatisticsComplaintItem](),
		reflect.TypeFor[brevo.ContactStatisticsOpenedItem](),
		reflect.TypeFor[brevo.ContactAdminUnsubscriptionItem](),
		reflect.TypeFor[brevo.ContactUserUnsubscriptionItem](),
		reflect.TypeFor[brevo.ContactStatisticsUnsubscriptions](),
		reflect.TypeFor[brevo.ContactStatistics](),
		reflect.TypeFor[brevo.Contact](),
		reflect.TypeFor[brevo.ContactsGetCampaignTransactionalAttributeItem](),
		reflect.TypeFor[brevo.ContactsGetCampaignStatsResult](),
		reflect.TypeFor[brevo.ConversationMessageAttachmentItemImageInfo](),
		reflect.TypeFor[brevo.ConversationMessageAttachmentItem](),
		reflect.TypeFor[brevo.EmailAddressResult](),
		reflect.TypeFor[brevo.ConversationMessageForwardedToSourceStatus](),
		reflect.TypeFor[brevo.ConversationMessage](),
		reflect.TypeFor[brevo.ConversationAssignVisitorGroupResult](),
		reflect.TypeFor[brevo.Category](),
		reflect.TypeFor[brevo.EcommerceListCategoriesResult](),
		reflect.TypeFor[brevo.EcommerceUpsertCategoriesBatchResult](),
		reflect.TypeFor[brevo.CouponCollection](),
		reflect.TypeFor[brevo.CouponsUpdateCollectionResult](),
		reflect.TypeFor[brevo.ConversionSourceMetrics](),
		reflect.TypeFor[brevo.EcommerceGetAttributionMetricsResultTotals](),
		reflect.TypeFor[brevo.EcommerceGetAttributionMetricsResult](),
		reflect.TypeFor[brevo.EcommerceGetSourceMetricsResult](),
		reflect.TypeFor[brevo.EcommerceGetSourceProductsResultProductItem](),
		reflect.TypeFor[brevo.EcommerceGetSourceProductsResult](),
		reflect.TypeFor[brevo.EcommerceGetDisplayCurrencyResult](),
		reflect.TypeFor[brevo.OrderSummaryBilling](),
		reflect.TypeFor[brevo.OrderSummaryIdentifiers](),
		reflect.TypeFor[brevo.OrderSummaryProductItem](),
		reflect.TypeFor[brevo.OrderSummary](),
		reflect.TypeFor[brevo.OrderList](),
		reflect.TypeFor[brevo.EcommerceCreateOrdersBatchResult](),
		reflect.TypeFor[brevo.PaymentsCreateResult](),
		reflect.TypeFor[brevo.Cart](),
		reflect.TypeFor[brevo.Configuration](),
		reflect.TypeFor[brevo.Notification](),
		reflect.TypeFor[brevo.PaymentsGetResult](),
		reflect.TypeFor[brevo.Product](),
		reflect.TypeFor[brevo.EcommerceListProductsResult](),
		reflect.TypeFor[brevo.WishlistItem](),
		reflect.TypeFor[brevo.EcommerceListWishlistsResultWishlistItem](),
		reflect.TypeFor[brevo.EcommerceListWishlistsResult](),
		reflect.TypeFor[brevo.EventListEventItem](),
		reflect.TypeFor[brevo.EventList](),
		reflect.TypeFor[brevo.EventsTrackBatchResultErrorItem](),
		reflect.TypeFor[brevo.EventsTrackBatchResult](),
		reflect.TypeFor[brevo.InboundListEventsResultEventItem](),
		reflect.TypeFor[brevo.InboundListEventsResult](),
		reflect.TypeFor[brevo.InboundGetEventResultAttachmentItem](),
		reflect.TypeFor[brevo.InboundGetEventResultLogItem](),
		reflect.TypeFor[brevo.InboundGetEventResult](),
		reflect.TypeFor[brevo.BalanceGetActiveResultActiveBalanceItem](),
		reflect.TypeFor[brevo.BalanceGetActiveResult](),
		reflect.TypeFor[brevo.BalanceDefinition](),
		reflect.TypeFor[brevo.BalanceListDefinitionsResult](),
		reflect.TypeFor[brevo.BalanceLimit](),
		reflect.TypeFor[brevo.BalanceListContactBalancesResultBalanceItem](),
		reflect.TypeFor[brevo.BalanceListContactBalancesResult](),
		reflect.TypeFor[brevo.BalanceCreateOrderResult](),
		reflect.TypeFor[brevo.BalanceListSubscriptionResultBalanceItem](),
		reflect.TypeFor[brevo.BalanceListSubscriptionBalancesResult](),
		reflect.TypeFor[brevo.BalanceCreateSubscriptionResult](),
		reflect.TypeFor[brevo.BalanceListTransactionHistoryItem](),
		reflect.TypeFor[brevo.BalanceListTransactionHistoryResult](),
		reflect.TypeFor[brevo.Transaction](),
		reflect.TypeFor[brevo.LoyaltyProgram](),
		reflect.TypeFor[brevo.ProgramListResult](),
		reflect.TypeFor[brevo.ProgramGetAccountInfoResultBalanceItem](),
		reflect.TypeFor[brevo.ProgramGetAccountInfoResultBalance](),
		reflect.TypeFor[brevo.ProgramGetAccountInfoResultMemberItem](),
		reflect.TypeFor[brevo.ProgramGetAccountInfoResultMembership](),
		reflect.TypeFor[brevo.ProgramGetAccountInfoResultRewardItem](),
		reflect.TypeFor[brevo.ProgramGetAccountInfoResultTierItem](),
		reflect.TypeFor[brevo.ProgramGetAccountInfoResult](),
		reflect.TypeFor[brevo.ProgramAddSubscriptionMemberResult](),
		reflect.TypeFor[brevo.ProgramCreateSubscriptionResult](),
		reflect.TypeFor[brevo.RewardGetCodeCountResult](),
		reflect.TypeFor[brevo.RewardListOffersResultItem](),
		reflect.TypeFor[brevo.RewardListOffersResult](),
		reflect.TypeFor[brevo.RewardCreateOfferResult](),
		reflect.TypeFor[brevo.RewardCreateVoucherResult](),
		reflect.TypeFor[brevo.Redeem](),
		reflect.TypeFor[brevo.RewardValidateResult](),
		reflect.TypeFor[brevo.RewardGetResultGenerator](),
		reflect.TypeFor[brevo.RewardGetResultLimitItem](),
		reflect.TypeFor[brevo.RewardGetResultProductItem](),
		reflect.TypeFor[brevo.RewardGetResultRewardConfigs](),
		reflect.TypeFor[brevo.NodeResult](),
		reflect.TypeFor[brevo.ValueResult](),
		reflect.TypeFor[brevo.RuleConditionResult](),
		reflect.TypeFor[brevo.RewardGetResultRuleEvent](),
		reflect.TypeFor[brevo.RewardGetResultRuleResultItemParameterItem](),
		reflect.TypeFor[brevo.RewardGetResultRuleResultItem](),
		reflect.TypeFor[brevo.RewardGetResultRule](),
		reflect.TypeFor[brevo.RewardGetResult](),
		reflect.TypeFor[brevo.RewardListVouchersResultContactRewardItem](),
		reflect.TypeFor[brevo.RewardListVouchersResult](),
		reflect.TypeFor[brevo.TierAssignSubscriptionResult](),
		reflect.TypeFor[brevo.TierGroupUpgradeSchedule](),
		reflect.TypeFor[brevo.TierGroup](),
		reflect.TypeFor[brevo.TierListGroupsResult](),
		reflect.TypeFor[brevo.TierAccessConditionItem](),
		reflect.TypeFor[brevo.TierRewardItem](),
		reflect.TypeFor[brevo.Tier](),
		reflect.TypeFor[brevo.TierListResult](),
		reflect.TypeFor[brevo.WalletPassInstallURL](),
		reflect.TypeFor[brevo.WalletPassRedeemResult](),
		reflect.TypeFor[brevo.AutomationGetCatalogResultTriggerItem](),
		reflect.TypeFor[brevo.AutomationGetCatalogUnavailableTriggerItem](),
		reflect.TypeFor[brevo.AutomationGetCatalogResultStepItem](),
		reflect.TypeFor[brevo.AutomationGetCatalogResult](),
		reflect.TypeFor[brevo.AutomationGetStepSchemaResult](),
		reflect.TypeFor[brevo.AutomationListWorkflowsResultWorkflowItem](),
		reflect.TypeFor[brevo.AutomationListWorkflowsResult](),
		reflect.TypeFor[brevo.AutomationCreateWorkflowResultWarningItem](),
		reflect.TypeFor[brevo.AutomationCreateWorkflowTriggerItemReentry](),
		reflect.TypeFor[brevo.AutomationCreateWorkflowDefinitionTriggerItem](),
		reflect.TypeFor[brevo.AutomationCreateWorkflowDefinitionStepItem](),
		reflect.TypeFor[brevo.AutomationCreateWorkflowResultDefinition](),
		reflect.TypeFor[brevo.AutomationCreateWorkflowResult](),
		reflect.TypeFor[brevo.AutomationValidateWorkflowResultErrorItem](),
		reflect.TypeFor[brevo.AutomationValidateWorkflowResult](),
		reflect.TypeFor[brevo.AutomationGetWorkflowResultTemplatesValue](),
		reflect.TypeFor[brevo.AutomationGetWorkflowResultUnsupportedItem](),
		reflect.TypeFor[brevo.AutomationGetWorkflowPreservedConditionItem](),
		reflect.TypeFor[brevo.AutomationGetWorkflowPreservedSettingItem](),
		reflect.TypeFor[brevo.AutomationGetWorkflowResultPreserved](),
		reflect.TypeFor[brevo.AutomationGetWorkflowResult](),
		reflect.TypeFor[brevo.AutomationUpdateWorkflowResult](),
		reflect.TypeFor[brevo.AutomationWorkflowMetricsDateRange](),
		reflect.TypeFor[brevo.AutomationWorkflowMetricsThroughputActiveNow](),
		reflect.TypeFor[brevo.AutomationWorkflowMetricsEntryBreakdown](),
		reflect.TypeFor[brevo.AutomationWorkflowMetricsThroughput](),
		reflect.TypeFor[brevo.AutomationWorkflowMetricsConversionsEventItem](),
		reflect.TypeFor[brevo.AutomationWorkflowMetricsConversions](),
		reflect.TypeFor[brevo.AutomationChannelMetrics](),
		reflect.TypeFor[brevo.AutomationWorkflowMetricsStepItem](),
		reflect.TypeFor[brevo.AutomationWorkflowMetrics](),
		reflect.TypeFor[brevo.AutomationUpdateWorkflowStatusResult](),
		reflect.TypeFor[brevo.EmailCampaignListResultItemEmailExpirationDate](),
		reflect.TypeFor[brevo.EmailSenderResult](),
		reflect.TypeFor[brevo.EmailCampaignListResultCampaignItemRecipients](),
		reflect.TypeFor[brevo.EmailCampaignListResultCampaignStatItem](),
		reflect.TypeFor[brevo.DeviceBrowserStats](),
		reflect.TypeFor[brevo.EmailCampaignListResultStatisticsStatsByDevice](),
		reflect.TypeFor[brevo.EmailCampaignListResultCampaignItemStatistics](),
		reflect.TypeFor[brevo.EmailCampaignListResultCampaignItem](),
		reflect.TypeFor[brevo.EmailCampaignListResult](),
		reflect.TypeFor[brevo.UploadCampaignImageResult](),
		reflect.TypeFor[brevo.ABTestVersionClickItem](),
		reflect.TypeFor[brevo.EmailCampaignGetABTestResultClickedLinks](),
		reflect.TypeFor[brevo.ABTestVersionStats](),
		reflect.TypeFor[brevo.EmailCampaignGetABTestResultStatistics](),
		reflect.TypeFor[brevo.EmailCampaignGetABTestResult](),
		reflect.TypeFor[brevo.EmailCampaignGetSharedURLResult](),
		reflect.TypeFor[brevo.SMSCampaignListResultCampaignItemRecipients](),
		reflect.TypeFor[brevo.SMSCampaignListResultCampaignItemStatistics](),
		reflect.TypeFor[brevo.SMSCampaignListResultCampaignItem](),
		reflect.TypeFor[brevo.SMSCampaignListResult](),
		reflect.TypeFor[brevo.SMSCampaignGetResultExclusionListItem](),
		reflect.TypeFor[brevo.SMSCampaignGetResultRecipients](),
		reflect.TypeFor[brevo.SMSCampaignGetResult](),
		reflect.TypeFor[brevo.WhatsAppCampStats](),
		reflect.TypeFor[brevo.WhatsAppCampaignListResultCampaignItem](),
		reflect.TypeFor[brevo.WhatsAppCampaignListResult](),
		reflect.TypeFor[brevo.WhatsAppCampaignGetConfigResult](),
		reflect.TypeFor[brevo.WhatsAppCampaignListResultTemplateItem](),
		reflect.TypeFor[brevo.WhatsAppCampaignListTemplatesResult](),
		reflect.TypeFor[brevo.WhatsAppCampaignGetResultRecipients](),
		reflect.TypeFor[brevo.VariablesItems](),
		reflect.TypeFor[brevo.WhatsAppCampaignGetResultTemplateComponentItem](),
		reflect.TypeFor[brevo.WhatsAppCampaignGetResultTemplate](),
		reflect.TypeFor[brevo.WhatsAppCampaignGetResult](),
		reflect.TypeFor[brevo.Company](),
		reflect.TypeFor[brevo.CompaniesListResult](),
		reflect.TypeFor[brevo.CRMAttribute](),
		reflect.TypeFor[brevo.Deal](),
		reflect.TypeFor[brevo.DealsListResult](),
		reflect.TypeFor[brevo.FileData](),
		reflect.TypeFor[brevo.FilesDownloadLinkResult](),
		reflect.TypeFor[brevo.Note](),
		reflect.TypeFor[brevo.PipelineStageItem](),
		reflect.TypeFor[brevo.Pipeline](),
		reflect.TypeFor[brevo.Task](),
		reflect.TypeFor[brevo.TasksListResult](),
		reflect.TypeFor[brevo.TasksListTypesResultItem](),
		reflect.TypeFor[brevo.MessageIDResult](),
		reflect.TypeFor[brevo.WhatsAppListEventsResultEventItem](),
		reflect.TypeFor[brevo.WhatsAppListEventsResult](),
		reflect.TypeFor[brevo.EmailListBlockedContactsContactItemReason](),
		reflect.TypeFor[brevo.EmailListBlockedContactsResultContactItem](),
		reflect.TypeFor[brevo.EmailListBlockedContactsResult](),
		reflect.TypeFor[brevo.EmailListBlockedDomainsResult](),
		reflect.TypeFor[brevo.SendEmailResult](),
		reflect.TypeFor[brevo.EmailListScheduledStatusResultBatchItem](),
		reflect.TypeFor[brevo.EmailListScheduledStatusResult](),
		reflect.TypeFor[brevo.EmailListResultTransactionalEmailItem](),
		reflect.TypeFor[brevo.EmailListResult](),
		reflect.TypeFor[brevo.EmailGetResultEventItem](),
		reflect.TypeFor[brevo.EmailGetResult](),
		reflect.TypeFor[brevo.EmailGetAggregatedReportResult](),
		reflect.TypeFor[brevo.EmailListEventsResultEventItem](),
		reflect.TypeFor[brevo.EmailListEventsResult](),
		reflect.TypeFor[brevo.EmailListReportsResultReportItem](),
		reflect.TypeFor[brevo.EmailListReportsResult](),
		reflect.TypeFor[brevo.EditorConvertHTMLResultNormalizerChangeItem](),
		reflect.TypeFor[brevo.EditorConvertHTMLResultNormalizerDroppedItem](),
		reflect.TypeFor[brevo.EditorConvertHTMLResultNormalizerRemainingItem](),
		reflect.TypeFor[brevo.EditorConvertHTMLResultNormalizer](),
		reflect.TypeFor[brevo.EditorConvertHTMLResultNotRulesNotCopiedItem](),
		reflect.TypeFor[brevo.EditorConvertHTMLResultNotKeptStyleRules](),
		reflect.TypeFor[brevo.EditorConvertHTMLResultNotKept](),
		reflect.TypeFor[brevo.EditorConvertHTMLResult](),
		reflect.TypeFor[brevo.EmailPreviewTemplateResult](),
		reflect.TypeFor[brevo.EditorCreateTemplateResultConversionLost](),
		reflect.TypeFor[brevo.EditorCreateTemplateResultConversion](),
		reflect.TypeFor[brevo.EditorCreateTemplateResult](),
		reflect.TypeFor[brevo.SMTPTemplateSender](),
		reflect.TypeFor[brevo.SMTPTemplate](),
		reflect.TypeFor[brevo.EmailListTemplatesResult](),
		reflect.TypeFor[brevo.SMSSendResult](),
		reflect.TypeFor[brevo.SMSSendAsyncResult](),
		reflect.TypeFor[brevo.SMSGetAggregatedReportResult](),
		reflect.TypeFor[brevo.SMSListEventsResultEventItem](),
		reflect.TypeFor[brevo.SMSListEventsResult](),
		reflect.TypeFor[brevo.SMSListReportsResultReportItem](),
		reflect.TypeFor[brevo.SMSListReportsResult](),
		reflect.TypeFor[brevo.SMSTemplateListResultTemplateItemCompliance](),
		reflect.TypeFor[brevo.SMSTemplateListResultTemplateItem](),
		reflect.TypeFor[brevo.SMSTemplateListResult](),
	}

	for _, rt := range types {
		// 1. JSON null is a no-op.
		ptr := reflect.New(rt)
		if err := json.Unmarshal([]byte("null"), ptr.Interface()); err != nil {
			t.Errorf("%s: Unmarshal(null) failed: %v", rt.Name(), err)
		}

		// 2. Wrong JSON type returns an error from UnmarshalJSON.
		if err := json.Unmarshal([]byte("[]"), ptr.Interface()); err == nil {
			t.Errorf("%s: expected error for non-object JSON", rt.Name())
		}

		// 3. Object with every declared JSON field set to null + unknown Extra key.
		allNull := make(map[string]any, rt.NumField()+1)
		for i := range rt.NumField() {
			sf := rt.Field(i)
			tag := sf.Tag.Get("json")
			name, _, _ := strings.Cut(tag, ",")
			if name != "" && name != "-" {
				allNull[name] = nil
			}
		}
		allNull["_unknown_extra_probe"] = "preserved"
		raw, err := json.Marshal(allNull)
		if err != nil {
			t.Fatalf("%s: marshal all-null probe: %v", rt.Name(), err)
		}
		ptr2 := reflect.New(rt)
		if uErr := json.Unmarshal(raw, ptr2.Interface()); uErr != nil {
			t.Errorf("%s: Unmarshal(all-null + extra) failed: %v", rt.Name(), uErr)
			continue
		}

		// 4. MarshalJSON round-trip preserves unknown Extra field.
		reencoded, err := json.Marshal(ptr2.Elem().Interface())
		if err != nil {
			t.Errorf("%s: MarshalJSON failed: %v", rt.Name(), err)
			continue
		}
		var roundTrip map[string]any
		if err := json.Unmarshal(reencoded, &roundTrip); err != nil {
			t.Errorf("%s: re-unmarshal failed: %v", rt.Name(), err)
			continue
		}
		if roundTrip["_unknown_extra_probe"] != "preserved" {
			t.Errorf("%s: Extra field did not survive round-trip: %s", rt.Name(), string(reencoded))
		}
	}
}
