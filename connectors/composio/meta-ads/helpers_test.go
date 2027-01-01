package metaads

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/connectors/composio/composiotest"
)

// fakeStep defines one scripted tool execution response for the fake Composio server.
type fakeStep struct {
	// slug is the expected Composio tool slug.
	slug string
	// check optionally asserts on the decoded tool arguments.
	check func(t *testing.T, args map[string]any)
	// logID overrides the returned Composio log_id.
	logID string
	// body holds the JSON data payload or error message.
	body string
	// failed marks the step as an unsuccessful execution.
	failed bool
}

// scriptServer installs a sequential handler on srv asserting slugs and arguments.
func scriptServer(t *testing.T, srv *composiotest.Server, steps []fakeStep) *int {
	t.Helper()
	idx := 0
	srv.HandleFunc("POST /api/v3.1/tools/execute/", func(w http.ResponseWriter, r *http.Request) {
		slug := strings.TrimPrefix(r.URL.Path, "/api/v3.1/tools/execute/")
		if idx >= len(steps) {
			t.Errorf("unexpected extra call %d to %s", idx+1, slug)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		step := steps[idx]
		idx++
		if step.slug != "" && slug != step.slug {
			t.Errorf("step %d: slug = %q, want %q", idx, slug, step.slug)
		}
		rawBody, _ := io.ReadAll(r.Body)
		var env struct {
			Arguments map[string]any `json:"arguments"`
		}
		_ = json.Unmarshal(rawBody, &env)
		if step.check != nil {
			step.check(t, env.Arguments)
		}
		w.Header().Set("Content-Type", "application/json")
		logID := step.logID
		if logID == "" {
			logID = fmt.Sprintf("log_%d", idx)
		}
		if step.failed {
			_, _ = fmt.Fprintf(w, `{"successful":false,"log_id":%q,"error":%q,"data":{"error":{"code":100,"status":"400"}}}`, logID, step.body)
			return
		}
		_, _ = fmt.Fprintf(w, `{"successful":true,"log_id":%q,"data":%s}`, logID, step.body)
	})
	return &idx
}

// TestCreatePausedCampaign verifies PAUSED enforcement, currency checks, full
// campaign+adset+ad creation, partial failure reporting, and missing ID handling.
func TestCreatePausedCampaign(t *testing.T) {
	srv := composiotest.NewServer(t)
	c := newTestClient(t, srv)
	ctx := context.Background()

	// Validation errors before any network call.
	brl50 := Money{MinorUnits: 5000, Currency: "BRL"}
	brl100 := Money{MinorUnits: 10000, Currency: "BRL"}
	usd50 := Money{MinorUnits: 5000, Currency: "USD"}
	validTarget := json.RawMessage(`{"geo_locations":{"countries":["BR"]}}`)
	validCreative := json.RawMessage(`{"creative_id":"cr_1"}`)

	badReqs := []CreatePausedCampaignRequest{
		{},
		{AccountID: "act_"},
		{AccountID: "123"},
		{AccountID: "123", Campaign: PausedCampaignSpec{Name: "Camp"}},
		{AccountID: "123", Campaign: PausedCampaignSpec{Name: "Camp", Objective: "OUTCOME_LEADS", DailyBudget: &brl50, LifetimeBudget: &brl100}},
		{AccountID: "123", Campaign: PausedCampaignSpec{Name: "Camp", Objective: "OUTCOME_LEADS"}, Ad: &PausedAdSpec{Name: "Ad", Creative: validCreative}},
		{AccountID: "123", Campaign: PausedCampaignSpec{Name: "Camp", Objective: "OUTCOME_LEADS"}, AdSet: &PausedAdSetSpec{}},
		{AccountID: "123", Campaign: PausedCampaignSpec{Name: "Camp", Objective: "OUTCOME_LEADS"}, AdSet: &PausedAdSetSpec{Name: "Set"}},
		{AccountID: "123", Campaign: PausedCampaignSpec{Name: "Camp", Objective: "OUTCOME_LEADS"}, AdSet: &PausedAdSetSpec{Name: "Set", Targeting: validTarget}},
		{AccountID: "123", Campaign: PausedCampaignSpec{Name: "Camp", Objective: "OUTCOME_LEADS"}, AdSet: &PausedAdSetSpec{Name: "Set", Targeting: validTarget, BillingEvent: "IMPRESSIONS"}},
		{AccountID: "123", Campaign: PausedCampaignSpec{Name: "Camp", Objective: "OUTCOME_LEADS"}, AdSet: &PausedAdSetSpec{Name: "Set", Targeting: validTarget, BillingEvent: "IMPRESSIONS", OptimizationGoal: "LINK_CLICKS", DailyBudget: &brl50, LifetimeBudget: &brl100}},
		{AccountID: "123", Campaign: PausedCampaignSpec{Name: "Camp", Objective: "OUTCOME_LEADS"}, AdSet: &PausedAdSetSpec{Name: "Set", Targeting: validTarget, BillingEvent: "IMPRESSIONS", OptimizationGoal: "LINK_CLICKS"}, Ad: &PausedAdSpec{}},
		{AccountID: "123", Campaign: PausedCampaignSpec{Name: "Camp", Objective: "OUTCOME_LEADS"}, AdSet: &PausedAdSetSpec{Name: "Set", Targeting: validTarget, BillingEvent: "IMPRESSIONS", OptimizationGoal: "LINK_CLICKS"}, Ad: &PausedAdSpec{Name: "Ad"}},
	}
	for i, req := range badReqs {
		if _, err := c.CreatePausedCampaign(ctx, req); err == nil {
			t.Fatalf("badReq[%d]: expected validation error", i)
		}
	}

	// Happy path: Campaign + AdSet + Ad all forced to PAUSED, preserving untrimmed name.
	srv1 := composiotest.NewServer(t)
	calls := scriptServer(t, srv1, []fakeStep{
		{slug: SlugGetObject, body: `{"id":"act_123","currency":"BRL","timezone_name":"America/Sao_Paulo","attribution_spec":[{"event_type":"CLICK_THROUGH","window_days":7}]}`},
		{slug: SlugCreateCampaign, check: func(t *testing.T, args map[string]any) {
			if args["status"] != "PAUSED" {
				t.Errorf("campaign status = %v, want PAUSED", args["status"])
			}
			if args["name"] != "  Campanha Q1  " {
				t.Errorf("campaign name was trimmed: %q", args["name"])
			}
		}, body: `{"result":{"id":"camp_1"}}`},
		{slug: SlugCreateAdSet, check: func(t *testing.T, args map[string]any) {
			if args["status"] != "PAUSED" {
				t.Errorf("adset status = %v, want PAUSED", args["status"])
			}
		}, body: `{"id":"set_1"}`},
		{slug: SlugCreateAd, check: func(t *testing.T, args map[string]any) {
			if args["status"] != "PAUSED" {
				t.Errorf("ad status = %v, want PAUSED", args["status"])
			}
		}, body: `{"id":"ad_1"}`},
	})
	c1 := newTestClient(t, srv1)
	res, err := c1.CreatePausedCampaign(ctx, CreatePausedCampaignRequest{
		AccountID: "123",
		Campaign:  PausedCampaignSpec{Name: "  Campanha Q1  ", Objective: "OUTCOME_LEADS", DailyBudget: &brl50},
		AdSet: &PausedAdSetSpec{
			Name:             "Conjunto 1",
			Targeting:        validTarget,
			BillingEvent:     "IMPRESSIONS",
			OptimizationGoal: "LINK_CLICKS",
			LifetimeBudget:   &brl100,
			BidAmount:        &brl50,
		},
		Ad: &PausedAdSpec{
			Name:      "Anuncio 1",
			Creative:  validCreative,
			BidAmount: &brl50,
		},
	})
	if err != nil {
		t.Fatalf("CreatePausedCampaign full: %v", err)
	}
	if *calls != 4 || res.CampaignID != "camp_1" || res.AdSetID != "set_1" || res.AdID != "ad_1" || res.Currency != "BRL" || len(res.LogIDs) != 4 {
		t.Fatalf("unexpected result: %+v calls=%d", res, *calls)
	}

	// Campaign-only in JPY: verify exact JSON value sent without *100 scaling.
	srvOnly := composiotest.NewServer(t)
	scriptServer(t, srvOnly, []fakeStep{
		{slug: SlugGetObject, body: `{"id":"act_123","currency":"JPY","timezone_name":"Asia/Tokyo"}`},
		{slug: SlugCreateCampaign, check: func(t *testing.T, args map[string]any) {
			if args["lifetime_budget"] != float64(5000) {
				t.Errorf("JPY lifetime_budget = %v, want 5000 (offset=1)", args["lifetime_budget"])
			}
		}, body: `{"id":"camp_jpy"}`},
	})
	jpy := Money{MinorUnits: 5000, Currency: "JPY"}
	resOnly, err := newTestClient(t, srvOnly).CreatePausedCampaign(ctx, CreatePausedCampaignRequest{
		AccountID: "act_123",
		Campaign:  PausedCampaignSpec{Name: "JPY Camp", Objective: "OUTCOME_SALES", LifetimeBudget: &jpy},
	})
	if err != nil || resOnly.CampaignID != "camp_jpy" || resOnly.AdSetID != "" {
		t.Fatalf("campaign-only failed: %+v %v", resOnly, err)
	}

	srvCampSet := composiotest.NewServer(t)
	scriptServer(t, srvCampSet, []fakeStep{
		{slug: SlugGetObject, body: `{"id":"act_123","currency":"BRL","timezone_name":"America/Sao_Paulo"}`},
		{slug: SlugCreateCampaign, body: `{"id":"camp_2"}`},
		{slug: SlugCreateAdSet, body: `{"id":"set_2"}`},
	})
	resCS, err := newTestClient(t, srvCampSet).CreatePausedCampaign(ctx, CreatePausedCampaignRequest{
		AccountID: "123",
		Campaign:  PausedCampaignSpec{Name: "Camp2", Objective: "OUTCOME_TRAFFIC"},
		AdSet:     &PausedAdSetSpec{Name: "Set2", Targeting: validTarget, BillingEvent: "IMPRESSIONS", OptimizationGoal: "LINK_CLICKS", DailyBudget: &brl50},
	})
	if err != nil || resCS.AdSetID != "set_2" || resCS.AdID != "" {
		t.Fatalf("campaign+adset failed: %+v %v", resCS, err)
	}

	// Currency mismatch on campaign, adset, and ad.
	for _, tc := range []struct {
		name string
		req  CreatePausedCampaignRequest
	}{
		{"campaign", CreatePausedCampaignRequest{AccountID: "123", Campaign: PausedCampaignSpec{Name: "C", Objective: "OUTCOME_LEADS", DailyBudget: &usd50}}},
		{"adset", CreatePausedCampaignRequest{AccountID: "123", Campaign: PausedCampaignSpec{Name: "C", Objective: "OUTCOME_LEADS"}, AdSet: &PausedAdSetSpec{Name: "S", Targeting: validTarget, BillingEvent: "IMPRESSIONS", OptimizationGoal: "LINK_CLICKS", DailyBudget: &usd50}}},
		{"ad", CreatePausedCampaignRequest{AccountID: "123", Campaign: PausedCampaignSpec{Name: "C", Objective: "OUTCOME_LEADS"}, AdSet: &PausedAdSetSpec{Name: "S", Targeting: validTarget, BillingEvent: "IMPRESSIONS", OptimizationGoal: "LINK_CLICKS"}, Ad: &PausedAdSpec{Name: "A", Creative: validCreative, BidAmount: &usd50}}},
	} {
		srvM := composiotest.NewServer(t)
		scriptServer(t, srvM, []fakeStep{{slug: SlugGetObject, body: `{"id":"act_123","currency":"BRL"}`}})
		if _, err := newTestClient(t, srvM).CreatePausedCampaign(ctx, tc.req); !errors.Is(err, ErrCurrencyMismatch) {
			t.Fatalf("%s: expected ErrCurrencyMismatch, got %v", tc.name, err)
		}
	}

	// Account read error, unknown account currency, missing currency, unrecognized JSON.
	for _, step := range []fakeStep{
		{slug: SlugGetObject, failed: true, body: "permission denied"},
		{slug: SlugGetObject, body: `"not-an-object"`},
		{slug: SlugGetObject, body: `{"id":"act_123"}`},
		{slug: SlugGetObject, body: `{"id":"act_123","currency":"ZZZ"}`},
	} {
		srvE := composiotest.NewServer(t)
		scriptServer(t, srvE, []fakeStep{step})
		if _, err := newTestClient(t, srvE).CreatePausedCampaign(ctx, CreatePausedCampaignRequest{
			AccountID: "123",
			Campaign:  PausedCampaignSpec{Name: "C", Objective: "OUTCOME_LEADS"},
		}); err == nil {
			t.Fatalf("expected account error for step %+v", step)
		}
	}

	// Failure / missing ID at campaign, adset, and ad steps preserves partial IDs and LogIDs.
	for _, tc := range []struct {
		name  string
		steps []fakeStep
		want  error
	}{
		{"camp_fail", []fakeStep{{slug: SlugGetObject, body: `{"currency":"BRL"}`}, {slug: SlugCreateCampaign, failed: true, body: "bad"}}, ErrProviderAPI},
		{"camp_no_id", []fakeStep{{slug: SlugGetObject, body: `{"currency":"BRL"}`}, {slug: SlugCreateCampaign, body: `{"ok":true}`}}, ErrWriteResultUncertain},
		{"set_fail", []fakeStep{{slug: SlugGetObject, body: `{"currency":"BRL"}`}, {slug: SlugCreateCampaign, body: `{"id":"c1"}`}, {slug: SlugCreateAdSet, failed: true, body: "bad"}}, ErrProviderAPI},
		{"set_no_id", []fakeStep{{slug: SlugGetObject, body: `{"currency":"BRL"}`}, {slug: SlugCreateCampaign, body: `{"id":"c1"}`}, {slug: SlugCreateAdSet, body: `{}`}}, ErrWriteResultUncertain},
		{"ad_fail", []fakeStep{{slug: SlugGetObject, body: `{"currency":"BRL"}`}, {slug: SlugCreateCampaign, body: `{"id":"c1"}`}, {slug: SlugCreateAdSet, body: `{"id":"s1"}`}, {slug: SlugCreateAd, failed: true, body: "bad"}}, ErrProviderAPI},
		{"ad_no_id", []fakeStep{{slug: SlugGetObject, body: `{"currency":"BRL"}`}, {slug: SlugCreateCampaign, body: `{"id":"c1"}`}, {slug: SlugCreateAdSet, body: `{"id":"s1"}`}, {slug: SlugCreateAd, body: `"bad"`}}, ErrWriteResultUncertain},
	} {
		srvF := composiotest.NewServer(t)
		scriptServer(t, srvF, tc.steps)
		out, err := newTestClient(t, srvF).CreatePausedCampaign(ctx, CreatePausedCampaignRequest{
			AccountID: "123",
			Campaign:  PausedCampaignSpec{Name: "C", Objective: "OUTCOME_LEADS"},
			AdSet:     &PausedAdSetSpec{Name: "S", Targeting: validTarget, BillingEvent: "IMPRESSIONS", OptimizationGoal: "LINK_CLICKS"},
			Ad:        &PausedAdSpec{Name: "A", Creative: validCreative},
		})
		if !errors.Is(err, tc.want) {
			t.Fatalf("%s: err = %v, want %v (out=%+v)", tc.name, err, tc.want, out)
		}
		if len(out.LogIDs) == 0 {
			t.Fatalf("%s: expected LogIDs on error", tc.name)
		}
	}
}

// TestActivateAndPauseObject verifies ABO/CBO child budget preview, refusal when
// child preview is incomplete, confirmation requirement, DryRun, and PauseObject.
func TestActivateAndPauseObject(t *testing.T) {
	ctx := context.Background()
	srv := composiotest.NewServer(t)
	c := newTestClient(t, srv)

	// Input validation.
	if _, err := c.ActivateObject(ctx, ActivateObjectRequest{}); err == nil {
		t.Fatal("expected error for empty object_id")
	}
	if _, err := c.ActivateObject(ctx, ActivateObjectRequest{ObjectID: "1", ObjectType: "UNKNOWN"}); err == nil {
		t.Fatal("expected error for invalid object_type")
	}
	if _, err := c.ActivateObject(ctx, ActivateObjectRequest{ObjectID: "1", ObjectType: "CAMPAIGN"}); !errors.Is(err, ErrActivationConfirmationRequired) {
		t.Fatalf("expected ErrActivationConfirmationRequired, got %v", err)
	}

	// ABO Campaign preview (budget is on child ad sets, not campaign) with DryRun=true:
	// set_1 (ACTIVE) has ad_1 (ACTIVE) -> will spend, and ad_2 (PAUSED) -> paused.
	// set_2 (PAUSED) has ad_3 (ACTIVE) -> neither will spend because set_2 is PAUSED.
	aboBody := `{
		"id":"camp_1","name":"ABO","status":"PAUSED","account_id":"999","start_time":"2027-01-01T00:00:00Z","stop_time":"2027-01-31T23:59:59Z",
		"adsets":{"data":[
			{"id":"set_1","name":"Ativo","status":"ACTIVE","daily_budget":"5000","ads":{"data":[
				{"id":"ad_1","name":"A1","status":"ACTIVE"},
				{"id":"ad_2","name":"A2","status":"PAUSED"}
			]}},
			{"id":"set_2","name":"Pausado","status":"PAUSED","lifetime_budget":"20000","ads":{"data":[
				{"id":"ad_3","name":"A3","status":"ACTIVE"}
			]}}
		]}
	}`
	srvDry := composiotest.NewServer(t)
	callsDry := scriptServer(t, srvDry, []fakeStep{
		{slug: SlugGetObject, body: aboBody},
		{slug: SlugGetObject, body: `{"id":"act_999","currency":"BRL","timezone_name":"America/Sao_Paulo"}`},
	})
	resDry, err := newTestClient(t, srvDry).ActivateObject(ctx, ActivateObjectRequest{
		ObjectID:   "camp_1",
		ObjectType: "CAMPAIGN",
		DryRun:     true,
	})
	if err != nil {
		t.Fatalf("ActivateObject DryRun: %v", err)
	}
	if *callsDry != 2 || resDry.Activated || len(resDry.ChildAdSets) != 2 || resDry.EndTime != "2027-01-31T23:59:59Z" {
		t.Fatalf("unexpected DryRun result: %+v", resDry)
	}
	if !resDry.ChildAdSets[0].WillSpend || resDry.ChildAdSets[0].DailyBudget.MinorUnits != 5000 {
		t.Fatalf("expected set_1 to spend with BRL 50.00: %+v", resDry.ChildAdSets[0])
	}
	if resDry.ChildAdSets[1].WillSpend || resDry.ChildAdSets[1].LifetimeBudget.MinorUnits != 20000 {
		t.Fatalf("expected set_2 to stay paused: %+v", resDry.ChildAdSets[1])
	}
	if len(resDry.WillSpendIDs) != 2 || len(resDry.PausedChildren) != 3 {
		t.Fatalf("unexpected spend/paused breakdown: willSpend=%v paused=%v", resDry.WillSpendIDs, resDry.PausedChildren)
	}

	// Incomplete preview (truncated adsets paging.next) MUST refuse activation without calling SetAdObjectStatus.
	for _, tc := range []struct {
		name  string
		steps []fakeStep
	}{
		{"invalid_adsets", []fakeStep{{slug: SlugGetObject, body: `{"id":"camp_1","account_id":"999","adsets":"bad"}`}, {slug: SlugGetObject, body: `{"id":"act_999","currency":"BRL"}`}}},
		{"truncated_adsets", []fakeStep{{slug: SlugGetObject, body: `{"id":"camp_1","account_id":"999","adsets":{"data":[],"paging":{"next":"https://graph/next"}}}`}, {slug: SlugGetObject, body: `{"id":"act_999","currency":"BRL"}`}}},
		{"bad_adset_item", []fakeStep{{slug: SlugGetObject, body: `{"id":"camp_1","account_id":"999","adsets":{"data":["bad"]}}`}, {slug: SlugGetObject, body: `{"id":"act_999","currency":"BRL"}`}}},
		{"bad_daily", []fakeStep{{slug: SlugGetObject, body: `{"id":"camp_1","account_id":"999","adsets":{"data":[{"id":"s1","daily_budget":"bad","ads":{"data":[]}}]}}`}, {slug: SlugGetObject, body: `{"id":"act_999","currency":"BRL"}`}}},
		{"bad_lifetime", []fakeStep{{slug: SlugGetObject, body: `{"id":"camp_1","account_id":"999","adsets":{"data":[{"id":"s1","lifetime_budget":"bad","ads":{"data":[]}}]}}`}, {slug: SlugGetObject, body: `{"id":"act_999","currency":"BRL"}`}}},
		{"invalid_ads", []fakeStep{{slug: SlugGetObject, body: `{"id":"camp_1","account_id":"999","adsets":{"data":[{"id":"s1","ads":"bad"}]}}`}, {slug: SlugGetObject, body: `{"id":"act_999","currency":"BRL"}`}}},
		{"truncated_ads", []fakeStep{{slug: SlugGetObject, body: `{"id":"camp_1","account_id":"999","adsets":{"data":[{"id":"s1","ads":{"data":[],"paging":{"next":"https://graph/more"}}}]}}`}, {slug: SlugGetObject, body: `{"id":"act_999","currency":"BRL"}`}}},
		{"bad_ad_item", []fakeStep{{slug: SlugGetObject, body: `{"id":"camp_1","account_id":"999","adsets":{"data":[{"id":"s1","ads":{"data":["bad"]}}]}}`}, {slug: SlugGetObject, body: `{"id":"act_999","currency":"BRL"}`}}},
		{"fallback_adsets_fail", []fakeStep{{slug: SlugGetObject, body: `{"id":"camp_1","account_id":"999"}`}, {slug: SlugGetObject, body: `{"id":"act_999","currency":"BRL"}`}, {slug: SlugListAdSets, failed: true, body: "err"}}},
		{"fallback_adsets_trunc", []fakeStep{{slug: SlugGetObject, body: `{"id":"camp_1","account_id":"999"}`}, {slug: SlugGetObject, body: `{"id":"act_999","currency":"BRL"}`}, {slug: SlugListAdSets, body: `{"data":[],"paging":{"next":"u"}}`}}},
		{"fallback_adsets_baditem", []fakeStep{{slug: SlugGetObject, body: `{"id":"camp_1","account_id":"999"}`}, {slug: SlugGetObject, body: `{"id":"act_999","currency":"BRL"}`}, {slug: SlugListAdSets, body: `{"data":["bad"]}`}}},
		{"fallback_ads_fail", []fakeStep{{slug: SlugGetObject, body: `{"id":"camp_1","account_id":"999","adsets":{"data":[{"id":"s1"}]}}`}, {slug: SlugGetObject, body: `{"id":"act_999","currency":"BRL"}`}, {slug: SlugListAds, failed: true, body: "err"}}},
		{"fallback_ads_trunc", []fakeStep{{slug: SlugGetObject, body: `{"id":"camp_1","account_id":"999","adsets":{"data":[{"id":"s1"}]}}`}, {slug: SlugGetObject, body: `{"id":"act_999","currency":"BRL"}`}, {slug: SlugListAds, body: `{"data":[],"paging":{"next":"u"}}`}}},
		{"fallback_ads_baditem", []fakeStep{{slug: SlugGetObject, body: `{"id":"camp_1","account_id":"999","adsets":{"data":[{"id":"s1"}]}}`}, {slug: SlugGetObject, body: `{"id":"act_999","currency":"BRL"}`}, {slug: SlugListAds, body: `{"data":["bad"]}`}}},
	} {
		srvInc := composiotest.NewServer(t)
		callsInc := scriptServer(t, srvInc, tc.steps)
		resInc, incErr := newTestClient(t, srvInc).ActivateObject(ctx, ActivateObjectRequest{
			ObjectID:          "camp_1",
			ObjectType:        "CAMPAIGN",
			ConfirmActivation: true,
		})
		if incErr == nil || resInc.Activated {
			t.Fatalf("%s: expected error and Activated=false, got %v", tc.name, incErr)
		}
		if *callsInc != len(tc.steps) {
			t.Fatalf("%s: SetAdObjectStatus must NOT be called (calls=%d)", tc.name, *callsInc)
		}
	}

	// Omitted edges fallback: campaign omits adsets, adset omits ads (2 sets reuse ads cache) -> succeeds!
	srvFB := composiotest.NewServer(t)
	scriptServer(t, srvFB, []fakeStep{
		{slug: SlugGetObject, body: `{"id":"camp_1","status":"PAUSED","account_id":"999"}`},
		{slug: SlugGetObject, body: `{"id":"act_999","currency":"BRL"}`},
		{slug: SlugListAdSets, body: `{"result":{"data":[{"id":"s1","campaign_id":"camp_1","status":"ACTIVE","daily_budget":"5000"},{"id":"s2","campaign_id":"camp_1","status":"PAUSED"},{"id":"other","campaign_id":"camp_other","status":"ACTIVE"}]}}`},
		{slug: SlugListAds, body: `{"data":[{"id":"a1","adset_id":"s1","status":"ACTIVE"}]}`},
		{slug: SlugSetAdObjectStatus, body: `{"success":true}`},
	})
	resFB, err := newTestClient(t, srvFB).ActivateObject(ctx, ActivateObjectRequest{
		ObjectID:          "camp_1",
		ObjectType:        "CAMPAIGN",
		ConfirmActivation: true,
	})
	if err != nil || !resFB.Activated || len(resFB.ChildAdSets) != 2 || len(resFB.WillSpendIDs) != 2 {
		t.Fatalf("fallback activation failed: %+v %v", resFB, err)
	}

	// Account mismatch and missing account_id in ActivateObject.
	srvMis := composiotest.NewServer(t)
	scriptServer(t, srvMis, []fakeStep{{slug: SlugGetObject, body: `{"id":"camp_1","account_id":"1"}`}})
	if _, misErr := newTestClient(t, srvMis).ActivateObject(ctx, ActivateObjectRequest{ObjectID: "camp_1", ObjectType: "CAMPAIGN", AccountID: "2", ConfirmActivation: true}); !errors.Is(misErr, ErrAccountMismatch) {
		t.Fatalf("expected ErrAccountMismatch, got %v", misErr)
	}
	srvNoAct := composiotest.NewServer(t)
	scriptServer(t, srvNoAct, []fakeStep{{slug: SlugGetObject, body: `{"id":"camp_1"}`}})
	if _, noActErr := newTestClient(t, srvNoAct).ActivateObject(ctx, ActivateObjectRequest{ObjectID: "camp_1", ObjectType: "CAMPAIGN", ConfirmActivation: true}); !errors.Is(noActErr, ErrUnrecognizedResponse) {
		t.Fatalf("expected ErrUnrecognizedResponse for missing account_id, got %v", noActErr)
	}

	// success:false and missing success MUST fail and keep Activated=false.
	for _, tc := range []struct {
		body string
		want error
	}{
		{`{"success":false}`, ErrWriteRejected},
		{`{"ok":true}`, ErrWriteResultUncertain},
		{`{"success":"yes"}`, ErrWriteResultUncertain},
		{`"not-object"`, ErrWriteResultUncertain},
	} {
		srvSF := composiotest.NewServer(t)
		scriptServer(t, srvSF, []fakeStep{
			{slug: SlugGetObject, body: aboBody},
			{slug: SlugGetObject, body: `{"id":"act_999","currency":"BRL"}`},
			{slug: SlugSetAdObjectStatus, body: tc.body},
		})
		resSF, sfErr := newTestClient(t, srvSF).ActivateObject(ctx, ActivateObjectRequest{ObjectID: "camp_1", ObjectType: "CAMPAIGN", ConfirmActivation: true})
		if !errors.Is(sfErr, tc.want) || resSF.Activated || resSF.NewStatus != "" {
			t.Fatalf("write confirmation %s: err=%v want=%v res=%+v", tc.body, sfErr, tc.want, resSF)
		}
	}

	// Confirmed activation for AD_SET.
	srvSet := composiotest.NewServer(t)
	scriptServer(t, srvSet, []fakeStep{
		{slug: SlugGetObject, body: `{"id":"set_1","status":"PAUSED","account_id":"999","ads":{"data":[{"id":"ad_1","status":"ACTIVE"},{"id":"ad_2","status":"PAUSED"}]}}`},
		{slug: SlugGetObject, body: `{"id":"act_999","currency":"BRL"}`},
		{slug: SlugSetAdObjectStatus, check: func(t *testing.T, args map[string]any) {
			if args["status"] != "ACTIVE" {
				t.Errorf("status = %v, want ACTIVE", args["status"])
			}
		}, body: `{"success":true}`},
	})
	resSet, err := newTestClient(t, srvSet).ActivateObject(ctx, ActivateObjectRequest{
		ObjectID:          "set_1",
		ObjectType:        "AD_SET",
		ConfirmActivation: true,
	})
	if err != nil || !resSet.Activated || len(resSet.ChildAds) != 2 || len(resSet.WillSpendIDs) != 1 || len(resSet.PausedChildren) != 1 {
		t.Fatalf("AD_SET activation failed: %+v %v", resSet, err)
	}

	// Standalone AD activation: reads parent ad set & campaign (both ACTIVE -> will spend, budget from ad_set; paused parent -> will not spend, budget from campaign).
	srvAdActive := composiotest.NewServer(t)
	scriptServer(t, srvAdActive, []fakeStep{
		{slug: SlugGetObject, body: `{"id":"ad_1","status":"PAUSED","account_id":"999","adset_id":"set_1","campaign_id":"camp_1"}`},
		{slug: SlugGetObject, body: `{"id":"act_999","currency":"BRL"}`},
		{slug: SlugGetObject, body: `{"id":"set_1","name":"S1","status":"ACTIVE","daily_budget":"5000"}`},
		{slug: SlugGetObject, body: `{"id":"camp_1","name":"C1","status":"ACTIVE","stop_time":"2027-02-01"}`},
		{slug: SlugSetAdObjectStatus, body: `{"success":true}`},
	})
	resAd, err := newTestClient(t, srvAdActive).ActivateObject(ctx, ActivateObjectRequest{
		ObjectID:          "ad_1",
		ObjectType:        "AD",
		ConfirmActivation: true,
	})
	if err != nil || !resAd.Activated || len(resAd.WillSpendIDs) != 1 || resAd.EffectiveBudgetSource != "ad_set" || resAd.EffectiveDailyBudget.MinorUnits != 5000 {
		t.Fatalf("AD active-parents activation failed: %+v %v", resAd, err)
	}

	srvAdPaused := composiotest.NewServer(t)
	scriptServer(t, srvAdPaused, []fakeStep{
		{slug: SlugGetObject, body: `{"id":"ad_1","status":"PAUSED","account_id":"999","adset_id":"set_1","campaign_id":"camp_1"}`},
		{slug: SlugGetObject, body: `{"id":"act_999","currency":"BRL"}`},
		{slug: SlugGetObject, body: `{"status":"PAUSED"}`},
		{slug: SlugGetObject, body: `{"id":"camp_1","status":"PAUSED","lifetime_budget":"30000"}`},
	})
	resAdP, err := newTestClient(t, srvAdPaused).ActivateObject(ctx, ActivateObjectRequest{
		ObjectID:   "ad_1",
		ObjectType: "AD",
		DryRun:     true,
	})
	if err != nil || len(resAdP.WillSpendIDs) != 0 || len(resAdP.PausedChildren) != 2 || resAdP.EffectiveBudgetSource != "campaign" || resAdP.EffectiveLifetimeBudget.MinorUnits != 30000 {
		t.Fatalf("AD paused-parents preview failed: %+v %v", resAdP, err)
	}

	// Error paths in ActivateObject.
	for _, tc := range []struct {
		objType string
		steps   []fakeStep
	}{
		{"CAMPAIGN", []fakeStep{{slug: SlugGetObject, failed: true, body: "nope"}}},
		{"CAMPAIGN", []fakeStep{{slug: SlugGetObject, body: `"bad"`}}},
		{"CAMPAIGN", []fakeStep{{slug: SlugGetObject, body: `{"id":"1","account_id":"999"}`}, {slug: SlugGetObject, failed: true, body: "nope"}}},
		{"CAMPAIGN", []fakeStep{{slug: SlugGetObject, body: `{"id":"1","account_id":"999","daily_budget":"bad"}`}, {slug: SlugGetObject, body: `{"currency":"BRL"}`}}},
		{"CAMPAIGN", []fakeStep{{slug: SlugGetObject, body: `{"id":"1","account_id":"999","lifetime_budget":"bad"}`}, {slug: SlugGetObject, body: `{"currency":"BRL"}`}}},
		{"CAMPAIGN", []fakeStep{{slug: SlugGetObject, body: `{"id":"1","account_id":"999","spend_cap":"bad"}`}, {slug: SlugGetObject, body: `{"currency":"BRL"}`}}},
		{"AD_SET", []fakeStep{{slug: SlugGetObject, body: `{"id":"1","account_id":"999"}`}, {slug: SlugGetObject, body: `{"currency":"BRL"}`}, {slug: SlugListAds, failed: true, body: "err"}}},
		{"AD", []fakeStep{{slug: SlugGetObject, body: `{"id":"1","account_id":"999"}`}, {slug: SlugGetObject, body: `{"currency":"BRL"}`}}},
		{"AD", []fakeStep{{slug: SlugGetObject, body: `{"id":"1","account_id":"999","adset_id":"s1","campaign_id":"c1"}`}, {slug: SlugGetObject, body: `{"currency":"BRL"}`}, {slug: SlugGetObject, failed: true, body: "err"}}},
		{"AD", []fakeStep{{slug: SlugGetObject, body: `{"id":"1","account_id":"999","adset_id":"s1","campaign_id":"c1"}`}, {slug: SlugGetObject, body: `{"currency":"BRL"}`}, {slug: SlugGetObject, body: `"bad"`}}},
		{"AD", []fakeStep{{slug: SlugGetObject, body: `{"id":"1","account_id":"999","adset_id":"s1","campaign_id":"c1"}`}, {slug: SlugGetObject, body: `{"currency":"BRL"}`}, {slug: SlugGetObject, body: `{"id":"s1","daily_budget":"bad"}`}}},
		{"AD", []fakeStep{{slug: SlugGetObject, body: `{"id":"1","account_id":"999","adset_id":"s1","campaign_id":"c1"}`}, {slug: SlugGetObject, body: `{"currency":"BRL"}`}, {slug: SlugGetObject, body: `{"id":"s1","lifetime_budget":"bad"}`}}},
		{"AD", []fakeStep{{slug: SlugGetObject, body: `{"id":"1","account_id":"999","adset_id":"s1","campaign_id":"c1"}`}, {slug: SlugGetObject, body: `{"currency":"BRL"}`}, {slug: SlugGetObject, body: `{"id":"s1","spend_cap":"bad"}`}}},
		{"AD", []fakeStep{{slug: SlugGetObject, body: `{"id":"1","account_id":"999","adset_id":"s1","campaign_id":"c1"}`}, {slug: SlugGetObject, body: `{"currency":"BRL"}`}, {slug: SlugGetObject, body: `{"id":"s1","status":"ACTIVE"}`}, {slug: SlugGetObject, failed: true, body: "err"}}},
		{"AD", []fakeStep{{slug: SlugGetObject, body: `{"id":"1","account_id":"999","adset_id":"s1","campaign_id":"c1"}`}, {slug: SlugGetObject, body: `{"currency":"BRL"}`}, {slug: SlugGetObject, body: `{"id":"s1","status":"ACTIVE"}`}, {slug: SlugGetObject, body: `"bad"`}}},
		{"AD", []fakeStep{{slug: SlugGetObject, body: `{"id":"1","account_id":"999","adset_id":"s1","campaign_id":"c1"}`}, {slug: SlugGetObject, body: `{"currency":"BRL"}`}, {slug: SlugGetObject, body: `{"id":"s1","status":"ACTIVE"}`}, {slug: SlugGetObject, body: `{"id":"c1","status":"ACTIVE"}`}, {slug: SlugSetAdObjectStatus, failed: true, body: "boom"}}},
	} {
		srvE := composiotest.NewServer(t)
		scriptServer(t, srvE, tc.steps)
		if _, actErr := newTestClient(t, srvE).ActivateObject(ctx, ActivateObjectRequest{ObjectID: "1", ObjectType: tc.objType, ConfirmActivation: true}); actErr == nil {
			t.Fatalf("expected error for %s", tc.objType)
		}
	}

	// PauseObject: success, API failure, and success:false.
	if _, pauseErr := c.PauseObject(ctx, PauseObjectRequest{}); pauseErr == nil {
		t.Fatal("expected error for empty object_id in PauseObject")
	}
	srvP := composiotest.NewServer(t)
	scriptServer(t, srvP, []fakeStep{
		{slug: SlugSetAdObjectStatus, check: func(t *testing.T, args map[string]any) {
			if args["status"] != "PAUSED" {
				t.Errorf("status = %v, want PAUSED", args["status"])
			}
		}, body: `{"success":true}`},
	})
	pRes, err := newTestClient(t, srvP).PauseObject(ctx, PauseObjectRequest{ObjectID: "camp_1"})
	if err != nil || pRes.Status != "PAUSED" {
		t.Fatalf("PauseObject failed: %+v %v", pRes, err)
	}
	srvPF := composiotest.NewServer(t)
	scriptServer(t, srvPF, []fakeStep{{slug: SlugSetAdObjectStatus, failed: true, body: "err"}})
	if _, pErr := newTestClient(t, srvPF).PauseObject(ctx, PauseObjectRequest{ObjectID: "camp_1"}); pErr == nil {
		t.Fatal("expected PauseObject error")
	}
	srvPSF := composiotest.NewServer(t)
	scriptServer(t, srvPSF, []fakeStep{{slug: SlugSetAdObjectStatus, body: `{"success":false}`}})
	if pSFRes, pSFErr := newTestClient(t, srvPSF).PauseObject(ctx, PauseObjectRequest{ObjectID: "camp_1"}); !errors.Is(pSFErr, ErrWriteRejected) || pSFRes.Status != "" {
		t.Fatalf("expected ErrWriteRejected and empty Status, got %+v %v", pSFRes, pSFErr)
	}
}

// TestAdjustBudget verifies campaign budget decrease (no confirm), increase,
// daily<->lifetime switch, spend_cap removal (all require confirm), and ad set
// temporary budget schedules vs unsupported permanent ad set updates.
func TestAdjustBudget(t *testing.T) {
	ctx := context.Background()
	srv := composiotest.NewServer(t)
	c := newTestClient(t, srv)

	brl50 := Money{MinorUnits: 5000, Currency: "BRL"}
	brl80 := Money{MinorUnits: 8000, Currency: "BRL"}
	brl200 := Money{MinorUnits: 20000, Currency: "BRL"}
	usd50 := Money{MinorUnits: 5000, Currency: "USD"}
	fixedNow := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	validStart := fixedNow.Add(time.Hour)
	validEnd := validStart.Add(4 * time.Hour)
	mult := int64(150)

	// Input validation.
	for i, req := range []AdjustBudgetRequest{
		{},
		{ObjectID: "1", ObjectType: "AD"},
		{ObjectID: "1", ObjectType: "CAMPAIGN"},
		{ObjectID: "1", ObjectType: "CAMPAIGN", DailyBudget: &brl50, TemporarySchedule: &BudgetScheduleInput{}},
		{ObjectID: "1", ObjectType: "CAMPAIGN", DailyBudget: &brl50, LifetimeBudget: &brl80},
	} {
		if _, err := c.AdjustBudget(ctx, req); err == nil {
			t.Fatalf("badReq[%d]: expected validation error", i)
		}
	}
	if _, err := c.AdjustBudget(ctx, AdjustBudgetRequest{ObjectID: "s1", ObjectType: "AD_SET", DailyBudget: &brl50}); !errors.Is(err, ErrUnsupportedAdSetBudgetUpdate) {
		t.Fatalf("expected ErrUnsupportedAdSetBudgetUpdate, got %v", err)
	}

	// Campaign decrease in BRL: verifies exact minor units (5000) sent and no confirm required.
	srvDec := composiotest.NewServer(t)
	scriptServer(t, srvDec, []fakeStep{
		{slug: SlugGetObject, body: `{"id":"c1","daily_budget":"8000","spend_cap":"20000","account_id":"999"}`},
		{slug: SlugGetObject, body: `{"id":"act_999","currency":"BRL"}`},
		{slug: SlugUpdateCampaign, check: func(t *testing.T, args map[string]any) {
			if args["daily_budget"] != float64(5000) {
				t.Errorf("BRL daily_budget = %v, want 5000", args["daily_budget"])
			}
		}, body: `{"success":true}`},
	})
	decRes, err := newTestClient(t, srvDec).AdjustBudget(ctx, AdjustBudgetRequest{
		ObjectID:    "c1",
		ObjectType:  "CAMPAIGN",
		DailyBudget: &brl50,
	})
	if err != nil || decRes.NewDailyBudget.MinorUnits != 5000 || len(decRes.ConfirmationReasons) != 0 {
		t.Fatalf("campaign decrease failed: %+v %v", decRes, err)
	}

	// Account mismatch and success:false in AdjustBudget (NewDailyBudget must remain nil).
	srvMis := composiotest.NewServer(t)
	scriptServer(t, srvMis, []fakeStep{{slug: SlugGetObject, body: `{"id":"c1","account_id":"1"}`}})
	if _, misErr := newTestClient(t, srvMis).AdjustBudget(ctx, AdjustBudgetRequest{ObjectID: "c1", ObjectType: "CAMPAIGN", AccountID: "2", DailyBudget: &brl50}); !errors.Is(misErr, ErrAccountMismatch) {
		t.Fatalf("expected ErrAccountMismatch, got %v", misErr)
	}
	srvSF := composiotest.NewServer(t)
	scriptServer(t, srvSF, []fakeStep{
		{slug: SlugGetObject, body: `{"id":"c1","daily_budget":"8000","account_id":"999"}`},
		{slug: SlugGetObject, body: `{"id":"act_999","currency":"BRL"}`},
		{slug: SlugUpdateCampaign, body: `{"success":false}`},
	})
	if sfRes, sfErr := newTestClient(t, srvSF).AdjustBudget(ctx, AdjustBudgetRequest{ObjectID: "c1", ObjectType: "CAMPAIGN", DailyBudget: &brl50}); !errors.Is(sfErr, ErrWriteRejected) || sfRes.NewDailyBudget != nil {
		t.Fatalf("expected ErrWriteRejected with nil NewDailyBudget, got %+v %v", sfRes, sfErr)
	}

	// Confirmation required cases: increase daily, switch daily->lifetime, switch lifetime->daily, increase spend_cap.
	confirmCases := []struct {
		name    string
		objBody string
		req     AdjustBudgetRequest
	}{
		{"increase_daily", `{"id":"c1","daily_budget":"5000","account_id":"999"}`, AdjustBudgetRequest{ObjectID: "c1", ObjectType: "CAMPAIGN", DailyBudget: &brl80}},
		{"switch_daily_to_lifetime", `{"id":"c1","daily_budget":"5000","account_id":"999"}`, AdjustBudgetRequest{ObjectID: "c1", ObjectType: "CAMPAIGN", LifetimeBudget: &brl200}},
		{"switch_lifetime_to_daily", `{"id":"c1","lifetime_budget":"20000","account_id":"999"}`, AdjustBudgetRequest{ObjectID: "c1", ObjectType: "CAMPAIGN", DailyBudget: &brl50}},
		{"increase_spend_cap", `{"id":"c1","spend_cap":"10000","account_id":"999"}`, AdjustBudgetRequest{ObjectID: "c1", ObjectType: "CAMPAIGN", SpendCap: &brl200}},
	}
	for _, tc := range confirmCases {
		srvC := composiotest.NewServer(t)
		scriptServer(t, srvC, []fakeStep{
			{slug: SlugGetObject, body: tc.objBody},
			{slug: SlugGetObject, body: `{"id":"act_999","currency":"BRL"}`},
		})
		if _, confErr := newTestClient(t, srvC).AdjustBudget(ctx, tc.req); !errors.Is(confErr, ErrBudgetChangeConfirmationRequired) {
			t.Fatalf("%s: expected ErrBudgetChangeConfirmationRequired, got %v", tc.name, confErr)
		}

		// With ConfirmBudgetChange=true, succeeds.
		srvOK := composiotest.NewServer(t)
		scriptServer(t, srvOK, []fakeStep{
			{slug: SlugGetObject, body: tc.objBody},
			{slug: SlugGetObject, body: `{"id":"act_999","currency":"BRL"}`},
			{slug: SlugUpdateCampaign, body: `{"success":true}`},
		})
		reqOK := tc.req
		reqOK.ConfirmBudgetChange = true
		if _, okErr := newTestClient(t, srvOK).AdjustBudget(ctx, reqOK); okErr != nil {
			t.Fatalf("%s with confirm: %v", tc.name, okErr)
		}
	}

	// AdSet temporary budget schedule (ABSOLUTE and MULTIPLIER).
	srvSched := composiotest.NewServer(t)
	scriptServer(t, srvSched, []fakeStep{
		{slug: SlugGetObject, body: `{"id":"s1","daily_budget":"5000","account_id":"999"}`},
		{slug: SlugGetObject, body: `{"id":"act_999","currency":"BRL"}`},
		{slug: SlugCreateAdObjectBudgetSchedule, check: func(t *testing.T, args map[string]any) {
			if args["budget_value_type"] != "ABSOLUTE" {
				t.Errorf("budget_value_type = %v", args["budget_value_type"])
			}
		}, body: `{"id":"sched_1"}`},
	})
	cSched := newTestClient(t, srvSched)
	cSched.now = func() time.Time { return fixedNow }
	sRes, err := cSched.AdjustBudget(ctx, AdjustBudgetRequest{
		ObjectID:            "s1",
		ObjectType:          "AD_SET",
		ConfirmBudgetChange: true,
		TemporarySchedule:   &BudgetScheduleInput{StartTime: validStart, EndTime: validEnd, AbsoluteIncrease: &brl50},
	})
	if err != nil || sRes.ScheduleID != "sched_1" {
		t.Fatalf("AD_SET schedule ABSOLUTE failed: %+v %v", sRes, err)
	}

	srvMult := composiotest.NewServer(t)
	scriptServer(t, srvMult, []fakeStep{
		{slug: SlugGetObject, body: `{"id":"s1","account_id":"999"}`},
		{slug: SlugGetObject, body: `{"id":"act_999","currency":"BRL"}`},
		{slug: SlugCreateAdObjectBudgetSchedule, check: func(t *testing.T, args map[string]any) {
			if args["budget_value_type"] != "MULTIPLIER" {
				t.Errorf("budget_value_type = %v", args["budget_value_type"])
			}
		}, body: `{"id":"sched_2"}`},
	})
	cMult := newTestClient(t, srvMult)
	cMult.now = func() time.Time { return fixedNow }
	if _, err := cMult.AdjustBudget(ctx, AdjustBudgetRequest{
		ObjectID:            "s1",
		ObjectType:          "AD_SET",
		ConfirmBudgetChange: true,
		TemporarySchedule:   &BudgetScheduleInput{StartTime: validStart, EndTime: validEnd, MultiplierPercent: &mult},
	}); err != nil {
		t.Fatalf("AD_SET schedule MULTIPLIER failed: %v", err)
	}

	// Temporary schedule validation errors + missing confirm + API error + missing ID.
	negMult := int64(-10)
	badScheds := []BudgetScheduleInput{
		{},
		{StartTime: fixedNow.Add(-time.Hour), EndTime: validEnd, MultiplierPercent: &mult},
		{StartTime: validStart.Add(time.Minute), EndTime: validEnd, MultiplierPercent: &mult},
		{StartTime: validStart, EndTime: validStart.Add(time.Hour), MultiplierPercent: &mult},
		{StartTime: validStart, EndTime: validEnd},
		{StartTime: validStart, EndTime: validEnd, AbsoluteIncrease: &usd50},
		{StartTime: validStart, EndTime: validEnd, MultiplierPercent: &negMult},
	}
	for i, sc := range badScheds {
		srvBS := composiotest.NewServer(t)
		scriptServer(t, srvBS, []fakeStep{
			{slug: SlugGetObject, body: `{"id":"s1","account_id":"999"}`},
			{slug: SlugGetObject, body: `{"id":"act_999","currency":"BRL"}`},
		})
		cBS := newTestClient(t, srvBS)
		cBS.now = func() time.Time { return fixedNow }
		if _, err := cBS.AdjustBudget(ctx, AdjustBudgetRequest{ObjectID: "s1", ObjectType: "AD_SET", ConfirmBudgetChange: true, TemporarySchedule: &sc}); err == nil {
			t.Fatalf("badSched[%d]: expected error", i)
		}
	}
	// Schedule without ConfirmBudgetChange.
	srvNoConf := composiotest.NewServer(t)
	scriptServer(t, srvNoConf, []fakeStep{
		{slug: SlugGetObject, body: `{"id":"s1","account_id":"999"}`},
		{slug: SlugGetObject, body: `{"id":"act_999","currency":"BRL"}`},
	})
	cNC := newTestClient(t, srvNoConf)
	cNC.now = func() time.Time { return fixedNow }
	if _, err := cNC.AdjustBudget(ctx, AdjustBudgetRequest{ObjectID: "s1", ObjectType: "AD_SET", TemporarySchedule: &BudgetScheduleInput{StartTime: validStart, EndTime: validEnd, MultiplierPercent: &mult}}); !errors.Is(err, ErrBudgetChangeConfirmationRequired) {
		t.Fatalf("expected ErrBudgetChangeConfirmationRequired, got %v", err)
	}

	// Remaining AdjustBudget error branches.
	for _, tc := range []struct {
		req   AdjustBudgetRequest
		steps []fakeStep
	}{
		{AdjustBudgetRequest{ObjectID: "c1", ObjectType: "CAMPAIGN", DailyBudget: &brl50}, []fakeStep{{slug: SlugGetObject, failed: true, body: "err"}}},
		{AdjustBudgetRequest{ObjectID: "c1", ObjectType: "CAMPAIGN", DailyBudget: &brl50}, []fakeStep{{slug: SlugGetObject, body: `"bad"`}}},
		{AdjustBudgetRequest{ObjectID: "c1", ObjectType: "CAMPAIGN", DailyBudget: &brl50}, []fakeStep{{slug: SlugGetObject, body: `{"account_id":"999"}`}, {slug: SlugGetObject, failed: true, body: "err"}}},
		{AdjustBudgetRequest{ObjectID: "c1", ObjectType: "CAMPAIGN", DailyBudget: &brl50}, []fakeStep{{slug: SlugGetObject, body: `{"account_id":"999","daily_budget":"bad"}`}, {slug: SlugGetObject, body: `{"currency":"BRL"}`}}},
		{AdjustBudgetRequest{ObjectID: "c1", ObjectType: "CAMPAIGN", DailyBudget: &brl50}, []fakeStep{{slug: SlugGetObject, body: `{"account_id":"999","lifetime_budget":"bad"}`}, {slug: SlugGetObject, body: `{"currency":"BRL"}`}}},
		{AdjustBudgetRequest{ObjectID: "c1", ObjectType: "CAMPAIGN", DailyBudget: &brl50}, []fakeStep{{slug: SlugGetObject, body: `{"account_id":"999","spend_cap":"bad"}`}, {slug: SlugGetObject, body: `{"currency":"BRL"}`}}},
		{AdjustBudgetRequest{ObjectID: "c1", ObjectType: "CAMPAIGN", DailyBudget: &usd50}, []fakeStep{{slug: SlugGetObject, body: `{"account_id":"999"}`}, {slug: SlugGetObject, body: `{"currency":"BRL"}`}}},
		{AdjustBudgetRequest{ObjectID: "c1", ObjectType: "CAMPAIGN", DailyBudget: &brl50, ConfirmBudgetChange: true}, []fakeStep{{slug: SlugGetObject, body: `{"account_id":"999"}`}, {slug: SlugGetObject, body: `{"currency":"BRL"}`}, {slug: SlugUpdateCampaign, failed: true, body: "err"}}},
		{AdjustBudgetRequest{ObjectID: "s1", ObjectType: "AD_SET", ConfirmBudgetChange: true, TemporarySchedule: &BudgetScheduleInput{StartTime: validStart, EndTime: validEnd, MultiplierPercent: &mult}}, []fakeStep{{slug: SlugGetObject, body: `{"account_id":"999"}`}, {slug: SlugGetObject, body: `{"currency":"BRL"}`}, {slug: SlugCreateAdObjectBudgetSchedule, failed: true, body: "err"}}},
		{AdjustBudgetRequest{ObjectID: "s1", ObjectType: "AD_SET", ConfirmBudgetChange: true, TemporarySchedule: &BudgetScheduleInput{StartTime: validStart, EndTime: validEnd, MultiplierPercent: &mult}}, []fakeStep{{slug: SlugGetObject, body: `{"account_id":"999"}`}, {slug: SlugGetObject, body: `{"currency":"BRL"}`}, {slug: SlugCreateAdObjectBudgetSchedule, body: `{}`}}},
	} {
		srvE := composiotest.NewServer(t)
		scriptServer(t, srvE, tc.steps)
		cE := newTestClient(t, srvE)
		cE.now = func() time.Time { return fixedNow }
		if _, err := cE.AdjustBudget(ctx, tc.req); err == nil {
			t.Fatalf("expected error for AdjustBudget case %+v", tc.req)
		}
	}
}

// TestInsightsReport verifies account-attribution default (Ads Manager match),
// custom windows, pagination, repeated cursor, MaxRows truncation, and decimal
// parsing without float64.
func TestInsightsReport(t *testing.T) {
	ctx := context.Background()
	srv := composiotest.NewServer(t)
	c := newTestClient(t, srv)
	tTrue := true
	tFalse := false

	// Input validation.
	for i, req := range []InsightsReportRequest{
		{},
		{ObjectID: "act_1", Since: "2027-01-01"},
		{ObjectID: "act_1", Since: "2027-01-01", Until: "2027-01-02", DatePreset: "last_7d"},
		{ObjectID: "act_1", Since: "bad", Until: "2027-01-02"},
		{ObjectID: "act_1", Since: "2027-01-01", Until: "bad"},
		{ObjectID: "act_1", Since: "2027-01-10", Until: "2027-01-01"},
		{ObjectID: "act_1", MaxPages: -1},
		{ObjectID: "act_1", AttributionWindows: []string{"7d_click"}, UseAccountAttribution: &tTrue},
	} {
		if _, err := c.InsightsReport(ctx, req); err == nil {
			t.Fatalf("badReq[%d]: expected validation error", i)
		}
	}

	// Default attribution: uses account attribution setting (use_account_attribution_setting=true),
	// resolves account_id from campaign object, paginates 2 pages, keeps exact decimal spend string.
	srvOk := composiotest.NewServer(t)
	scriptServer(t, srvOk, []fakeStep{
		{slug: SlugGetObject, body: `{"id":"camp_1","account_id":"999"}`},
		{slug: SlugGetObject, body: `{"id":"act_999","currency":"BRL","timezone_name":"America/Sao_Paulo","attribution_spec":[{"event_type":"CLICK_THROUGH","window_days":7}]}`},
		{slug: SlugGetInsights, check: func(t *testing.T, args map[string]any) {
			if args["use_account_attribution_setting"] != true {
				t.Errorf("use_account_attribution_setting = %v, want true", args["use_account_attribution_setting"])
			}
			if _, has := args["action_attribution_windows"]; has {
				t.Errorf("action_attribution_windows should not be sent when using account attribution")
			}
		}, body: `{"result":{"data":[{"campaign_id":"camp_1","spend":"123.4567","impressions":"1000","clicks":42,"actions":[{"action_type":"lead","value":"7"}]}],"paging":{"cursors":{"after":"cur_2"}}}}`},
		{slug: SlugGetInsights, body: `{"data":[{"campaign_id":"camp_1","spend":99.1,"reach":"500"}],"paging":{}}`},
	})
	rep, err := newTestClient(t, srvOk).InsightsReport(ctx, InsightsReportRequest{
		ObjectID: "camp_1",
		Since:    "2027-01-01",
		Until:    "2027-01-07",
		PageSize: 10,
	})
	if err != nil {
		t.Fatalf("InsightsReport: %v", err)
	}
	if !rep.UseAccountAttribution || rep.AttributionSource != "account" || rep.Currency != "BRL" || rep.Timezone != "America/Sao_Paulo" {
		t.Fatalf("unexpected report metadata: %+v", rep)
	}
	if len(rep.Rows) != 2 || *rep.Rows[0].Spend != "123.4567" || *rep.Rows[0].Impressions != 1000 || *rep.Rows[0].Clicks != 42 || rep.Rows[0].Reach != nil {
		t.Fatalf("unexpected row 0: %+v", rep.Rows[0])
	}
	if len(rep.Rows[0].Results) != 1 || rep.Rows[0].Results[0].Value != "7" || *rep.Rows[1].Spend != "99.1" {
		t.Fatalf("unexpected results/row 1: %+v", rep.Rows)
	}

	// Custom attribution windows, UseAccountAttribution=false, MaxRows truncation, repeated cursor, MaxPages truncation.
	srvCust := composiotest.NewServer(t)
	scriptServer(t, srvCust, []fakeStep{
		{slug: SlugGetObject, body: `{"id":"act_1","currency":"USD","timezone_name":"UTC"}`},
		{slug: SlugGetInsights, check: func(t *testing.T, args map[string]any) {
			if args["use_account_attribution_setting"] != false {
				t.Errorf("expected use_account_attribution_setting=false")
			}
		}, body: `{"data":[{"spend":"10.00"},{"spend":"20.00"}],"paging":{"cursors":{"after":"c2"}}}`},
	})
	repCut, err := newTestClient(t, srvCust).InsightsReport(ctx, InsightsReportRequest{
		ObjectID:           "act_1",
		AttributionWindows: []string{"1d_click"},
		MaxRows:            1,
	})
	if err != nil || !repCut.Truncated || repCut.NextCursor != "" || len(repCut.Rows) != 1 || repCut.AttributionSource != "custom" {
		t.Fatalf("unexpected truncated report: %+v %v", repCut, err)
	}

	srvDup := composiotest.NewServer(t)
	scriptServer(t, srvDup, []fakeStep{
		{slug: SlugGetObject, body: `{"id":"act_1","currency":"USD"}`},
		{slug: SlugGetInsights, body: `{"data":[{"spend":"1"}],"paging":{"cursors":{"after":"same"}}}`},
		{slug: SlugGetInsights, body: `{"data":[{"spend":"2"}],"paging":{"cursors":{"after":"same"}}}`},
	})
	repDup, err := newTestClient(t, srvDup).InsightsReport(ctx, InsightsReportRequest{
		ObjectID:              "act_1",
		UseAccountAttribution: &tFalse,
	})
	if !errors.Is(err, ErrRepeatedCursor) || len(repDup.Rows) != 2 || !repDup.Truncated || repDup.AttributionSource != "default_7d_click" {
		t.Fatalf("expected ErrRepeatedCursor with partial rows, got %+v %v", repDup, err)
	}

	srvMaxP := composiotest.NewServer(t)
	scriptServer(t, srvMaxP, []fakeStep{
		{slug: SlugGetObject, body: `{"id":"act_1","currency":"USD"}`},
		{slug: SlugGetInsights, body: `{"data":[],"paging":{"cursors":{"after":"next"}}}`},
	})
	repMP, err := newTestClient(t, srvMaxP).InsightsReport(ctx, InsightsReportRequest{ObjectID: "act_1", MaxPages: 1})
	if err != nil || !repMP.Truncated || repMP.NextCursor != "next" {
		t.Fatalf("expected MaxPages truncation: %+v %v", repMP, err)
	}

	// Error branches in InsightsReport and decodeInsightRow (including account mismatch).
	if _, err := c.InsightsReport(ctx, InsightsReportRequest{ObjectID: "act_1", AccountID: "2"}); !errors.Is(err, ErrAccountMismatch) {
		t.Fatalf("expected ErrAccountMismatch on act_1 vs AccountID=2, got %v", err)
	}
	for _, steps := range [][]fakeStep{
		{{slug: SlugGetObject, failed: true, body: "err"}},
		{{slug: SlugGetObject, body: `"bad"`}},
		{{slug: SlugGetObject, body: `{"id":"camp_1"}`}},
		{{slug: SlugGetObject, body: `{"account_id":"999"}`}, {slug: SlugGetObject, failed: true, body: "err"}},
		{{slug: SlugGetObject, body: `{"account_id":"999"}`}, {slug: SlugGetObject, body: `{"currency":"BRL"}`}, {slug: SlugGetInsights, failed: true, body: "err"}},
		{{slug: SlugGetObject, body: `{"account_id":"999"}`}, {slug: SlugGetObject, body: `{"currency":"BRL"}`}, {slug: SlugGetInsights, body: `"not-list"`}},
		{{slug: SlugGetObject, body: `{"account_id":"999"}`}, {slug: SlugGetObject, body: `{"currency":"BRL"}`}, {slug: SlugGetInsights, body: `{"data":["bad"]}`}},
		{{slug: SlugGetObject, body: `{"account_id":"999"}`}, {slug: SlugGetObject, body: `{"currency":"BRL"}`}, {slug: SlugGetInsights, body: `{"data":[{"impressions":"bad"}]}`}},
		{{slug: SlugGetObject, body: `{"account_id":"999"}`}, {slug: SlugGetObject, body: `{"currency":"BRL"}`}, {slug: SlugGetInsights, body: `{"data":[{"clicks":"bad"}]}`}},
		{{slug: SlugGetObject, body: `{"account_id":"999"}`}, {slug: SlugGetObject, body: `{"currency":"BRL"}`}, {slug: SlugGetInsights, body: `{"data":[{"reach":"bad"}]}`}},
		{{slug: SlugGetObject, body: `{"account_id":"999"}`}, {slug: SlugGetObject, body: `{"currency":"BRL"}`}, {slug: SlugGetInsights, body: `{"data":[{"actions":"bad"}]}`}},
	} {
		srvE := composiotest.NewServer(t)
		scriptServer(t, srvE, steps)
		if _, err := newTestClient(t, srvE).InsightsReport(ctx, InsightsReportRequest{ObjectID: "camp_1"}); err == nil {
			t.Fatal("expected InsightsReport error")
		}
	}

	// Extra edge cases on parseOptionalInt64 / parseOptionalDecimalString / parseJSONString / decodePaginatedList.
	if v, err := parseOptionalInt64(map[string]json.RawMessage{"a": json.RawMessage(`""`)}, "a"); err != nil || v != nil {
		t.Fatalf("empty string int64 = %v, %v", v, err)
	}
	if _, err := parseOptionalInt64(map[string]json.RawMessage{"a": json.RawMessage(`"unterminated`)}, "a"); err == nil {
		t.Fatal("expected error for broken string")
	}
	if v := parseOptionalDecimalString(map[string]json.RawMessage{"a": json.RawMessage(`""`), "b": json.RawMessage(`null`), "c": json.RawMessage(`"bad`)}, "a"); v != nil {
		t.Fatalf("expected nil for empty decimal, got %v", *v)
	}
	if v := parseOptionalDecimalString(map[string]json.RawMessage{"c": json.RawMessage(`"bad`)}, "c"); v != nil {
		t.Fatalf("expected nil for broken decimal string")
	}
	if v := parseOptionalDecimalString(map[string]json.RawMessage{"b": json.RawMessage(`null`)}, "b"); v != nil {
		t.Fatalf("expected nil for null decimal")
	}
	if s := parseJSONString(map[string]json.RawMessage{"a": json.RawMessage(`null`), "n": json.RawMessage(`123`)}, "a"); s != "" {
		t.Fatalf("expected empty for null string")
	}
	if s := parseJSONString(map[string]json.RawMessage{"n": json.RawMessage(`123`)}, "n"); s != "123" {
		t.Fatalf("expected 123, got %q", s)
	}
	if _, _, err := decodePaginatedList(nil); !errors.Is(err, ErrUnrecognizedResponse) {
		t.Fatalf("expected ErrUnrecognizedResponse for nil")
	}
	if _, _, err := decodePaginatedList(json.RawMessage(`{"data":[bad]}`)); !errors.Is(err, ErrUnrecognizedResponse) {
		t.Fatalf("expected ErrUnrecognizedResponse for broken array")
	}
}

// TestFetchLeads verifies pagination, repeated cursor, truncation, error paths,
// and strict PII redaction in String/GoString/%+v/%#v and errors.
func TestFetchLeads(t *testing.T) {
	ctx := context.Background()
	srv := composiotest.NewServer(t)
	c := newTestClient(t, srv)

	if _, err := c.FetchLeads(ctx, FetchLeadsRequest{}); err == nil {
		t.Fatal("expected error for empty source_object_id")
	}
	if _, err := c.FetchLeads(ctx, FetchLeadsRequest{SourceObjectID: "f1", MaxLeads: -1}); err == nil {
		t.Fatal("expected error for negative limit")
	}

	srvOk := composiotest.NewServer(t)
	scriptServer(t, srvOk, []fakeStep{
		{slug: SlugListLeads, body: `{"data":[{"id":"lead_1","form_id":"f1","is_organic":false,"field_data":[{"name":"email","values":["secret@example.com"]}]}],"paging":{"cursors":{"after":"c2"}}}`},
		{slug: SlugListLeads, body: `{"data":[{"id":"lead_2","form_id":"f1"}],"paging":{}}`},
	})
	res, err := newTestClient(t, srvOk).FetchLeads(ctx, FetchLeadsRequest{SourceObjectID: "f1", PageSize: 5})
	if err != nil || len(res.Leads) != 2 || res.Leads[0].Fields["email"][0] != "secret@example.com" {
		t.Fatalf("FetchLeads failed: %+v %v", res, err)
	}
	// Verify PII is never leaked by String/GoString/%v/%+v/%#v.
	for _, formatted := range []string{
		fmt.Sprintf("%v", res),
		fmt.Sprintf("%+v", res),
		fmt.Sprintf("%#v", res),
		fmt.Sprintf("%v", res.Leads[0]),
		fmt.Sprintf("%+v", res.Leads[0]),
		fmt.Sprintf("%#v", res.Leads[0]),
	} {
		if strings.Contains(formatted, "secret@example.com") {
			t.Fatalf("PII leaked in formatted output: %s", formatted)
		}
	}

	// MaxLeads truncation, repeated cursor, MaxPages truncation, and errors.
	srvCut := composiotest.NewServer(t)
	scriptServer(t, srvCut, []fakeStep{{slug: SlugListLeads, body: `{"data":[{"id":"l1"},{"id":"l2"}]}`}})
	resCut, err := newTestClient(t, srvCut).FetchLeads(ctx, FetchLeadsRequest{SourceObjectID: "f1", MaxLeads: 1})
	if err != nil || !resCut.Truncated || len(resCut.Leads) != 1 {
		t.Fatalf("expected MaxLeads truncation: %+v %v", resCut, err)
	}

	srvDup := composiotest.NewServer(t)
	scriptServer(t, srvDup, []fakeStep{
		{slug: SlugListLeads, body: `{"data":[{"id":"l1"}],"paging":{"cursors":{"after":"dup"}}}`},
		{slug: SlugListLeads, body: `{"data":[{"id":"l2"}],"paging":{"cursors":{"after":"dup"}}}`},
	})
	if _, dupErr := newTestClient(t, srvDup).FetchLeads(ctx, FetchLeadsRequest{SourceObjectID: "f1"}); !errors.Is(dupErr, ErrRepeatedCursor) {
		t.Fatalf("expected ErrRepeatedCursor, got %v", dupErr)
	}

	srvMP := composiotest.NewServer(t)
	scriptServer(t, srvMP, []fakeStep{{slug: SlugListLeads, body: `{"data":[],"paging":{"cursors":{"after":"more"}}}`}})
	resMP, err := newTestClient(t, srvMP).FetchLeads(ctx, FetchLeadsRequest{SourceObjectID: "f1", MaxPages: 1})
	if err != nil || !resMP.Truncated || resMP.NextCursor != "more" {
		t.Fatalf("expected MaxPages truncation: %+v %v", resMP, err)
	}

	for _, step := range []fakeStep{
		{slug: SlugListLeads, failed: true, body: "err"},
		{slug: SlugListLeads, body: `"bad"`},
		{slug: SlugListLeads, body: `{"data":["bad"]}`},
		{slug: SlugListLeads, body: `{"data":[{"form_id":"f1"}]}`},
		{slug: SlugListLeads, body: `{"data":[{"id":"l1","is_organic":"bad"}]}`},
		{slug: SlugListLeads, body: `{"data":[{"id":"l1","field_data":"bad"}]}`},
	} {
		srvE := composiotest.NewServer(t)
		scriptServer(t, srvE, []fakeStep{step})
		if _, err := newTestClient(t, srvE).FetchLeads(ctx, FetchLeadsRequest{SourceObjectID: "f1"}); err == nil {
			t.Fatalf("expected FetchLeads error for %+v", step)
		}
	}
}

// TestCreateCustomerAudienceAndNormalization verifies official Meta SHA-256
// normalization (email preserving dots/+, phone requiring '+' country code
// without guessing, UTF-8 accented names), batching, PII redaction, and errors.
func TestCreateCustomerAudienceAndNormalization(t *testing.T) {
	// Email: lowercase + trim, keeping Gmail dots and '+' tags.
	if got := NormalizeEmail("  John.Smith+News@Gmail.COM "); got != "john.smith+news@gmail.com" {
		t.Fatalf("NormalizeEmail = %q", got)
	}
	// Phone: explicit '+' country code required; never guesses DDI.
	if got, err := NormalizePhone("+55 (11) 99999-8888"); err != nil || got != "5511999998888" {
		t.Fatalf("NormalizePhone valid = %q, %v", got, err)
	}
	for _, badPhone := range []string{"11999998888", "011999998888", "+55abc123456", "+123", "+1234567890123456"} {
		if _, err := NormalizePhone(badPhone); !errors.Is(err, ErrInvalidPhone) {
			t.Fatalf("NormalizePhone(%q) = %v, want ErrInvalidPhone", badPhone, err)
		}
	}
	// Name with accents: UTF-8 lowercase preserving accented letters, removing punctuation/spaces/digits.
	if got := NormalizeName("  Émilie-José Ção 2! "); got != "émiliejoséção" {
		t.Fatalf("NormalizeName = %q, want émiliejoséção", got)
	}
	if HashSHA256("") != "" {
		t.Fatal("HashSHA256 empty should be empty")
	}

	// PII redaction on AudienceMember and CreateAudienceRequest.
	mem := AudienceMember{Email: "alice@example.com", Phone: "+5511999998888", FirstName: "Alice", LastName: "Silva"}
	reqSample := CreateAudienceRequest{AccountID: "123", Name: "VIP", CustomerFileSource: "USER_PROVIDED_ONLY", Members: []AudienceMember{mem}}
	for _, s := range []string{
		fmt.Sprintf("%v", mem), fmt.Sprintf("%+v", mem), fmt.Sprintf("%#v", mem),
		fmt.Sprintf("%v", reqSample), fmt.Sprintf("%+v", reqSample), fmt.Sprintf("%#v", reqSample),
	} {
		if strings.Contains(s, "alice@example.com") || strings.Contains(s, "999998888") {
			t.Fatalf("PII leaked in audience formatting: %s", s)
		}
	}

	ctx := context.Background()
	srv := composiotest.NewServer(t)
	c := newTestClient(t, srv)
	negRet := int64(-1)
	for i, req := range []CreateAudienceRequest{
		{},
		{AccountID: "123"},
		{AccountID: "123", Name: "A", CustomerFileSource: "INVALID"},
		{AccountID: "123", Name: "A", CustomerFileSource: "USER_PROVIDED_ONLY", RetentionDays: &negRet},
		{AccountID: "123", Name: "A", CustomerFileSource: "USER_PROVIDED_ONLY", Members: []AudienceMember{{Phone: "11999998888"}}},
		{AccountID: "123", Name: "A", CustomerFileSource: "USER_PROVIDED_ONLY", Members: []AudienceMember{{}}},
	} {
		if _, err := c.CreateCustomerAudience(ctx, req); err == nil {
			t.Fatalf("badReq[%d]: expected validation error", i)
		}
	}

	// Create audience without members.
	srvEmpty := composiotest.NewServer(t)
	scriptServer(t, srvEmpty, []fakeStep{{slug: SlugCreateCustomAudience, body: `{"id":"aud_empty"}`}})
	resEmpty, err := newTestClient(t, srvEmpty).CreateCustomerAudience(ctx, CreateAudienceRequest{
		AccountID:          "123",
		Name:               "Empty",
		CustomerFileSource: "USER_PROVIDED_ONLY",
	})
	if err != nil || resEmpty.AudienceID != "aud_empty" || resEmpty.UploadedCount != 0 {
		t.Fatalf("empty audience failed: %+v %v", resEmpty, err)
	}

	// Multi-batch upload (> 10,000 members -> 2 batches with session object) and exact hash check.
	members := make([]AudienceMember, maxAudienceBatchSize+1)
	for i := range members {
		members[i] = AudienceMember{Email: "Érica@Example.com", Phone: "+55 11 98888-7777", FirstName: "Érica", LastName: "Conceição", ExternalID: "ext_1"}
	}
	srvMulti := composiotest.NewServer(t)
	scriptServer(t, srvMulti, []fakeStep{
		{slug: SlugCreateCustomAudience, body: `{"id":"aud_1"}`},
		{slug: SlugUploadCustomAudienceUsers, check: func(t *testing.T, args map[string]any) {
			sess := args["session"].(map[string]any)
			if sess["batch_seq"] != float64(1) || sess["last_batch_flag"] != false {
				t.Errorf("unexpected batch 1 session: %+v", sess)
			}
			payload := args["payload"].(map[string]any)
			firstRow := payload["data"].([]any)[0].([]any)
			if firstRow[0] != HashSHA256("érica@example.com") || firstRow[1] != HashSHA256("5511988887777") || firstRow[2] != HashSHA256("érica") || firstRow[3] != HashSHA256("conceição") || firstRow[4] != "ext_1" {
				t.Errorf("unexpected hashed row: %+v", firstRow)
			}
		}, body: `{"num_received":10000}`},
		{slug: SlugUploadCustomAudienceUsers, check: func(t *testing.T, args map[string]any) {
			sess := args["session"].(map[string]any)
			if sess["batch_seq"] != float64(2) || sess["last_batch_flag"] != true {
				t.Errorf("unexpected batch 2 session: %+v", sess)
			}
		}, body: `{"num_received":1}`},
	})
	cMulti := newTestClient(t, srvMulti)
	cMulti.now = func() time.Time { return time.Unix(0, 0) } // exercises sessionID <= 0 guard
	resMulti, err := cMulti.CreateCustomerAudience(ctx, CreateAudienceRequest{
		AccountID:          "123",
		Name:               "Big Audience",
		CustomerFileSource: "USER_PROVIDED_ONLY",
		Members:            members,
	})
	if err != nil || resMulti.BatchesSent != 2 || resMulti.UploadedCount != maxAudienceBatchSize+1 {
		t.Fatalf("multi-batch upload failed: %+v %v", resMulti, err)
	}

	// Create failure, missing ID, upload batch failure, and success:false on upload preserving AudienceID.
	for _, steps := range [][]fakeStep{
		{{slug: SlugCreateCustomAudience, failed: true, body: "err"}},
		{{slug: SlugCreateCustomAudience, body: `{}`}},
		{{slug: SlugCreateCustomAudience, body: `{"id":"aud_2"}`}, {slug: SlugUploadCustomAudienceUsers, failed: true, body: "batch err"}},
		{{slug: SlugCreateCustomAudience, body: `{"id":"aud_3"}`}, {slug: SlugUploadCustomAudienceUsers, body: `{"success":false}`}},
		{{slug: SlugCreateCustomAudience, body: `{"id":"aud_4"}`}, {slug: SlugUploadCustomAudienceUsers, body: `{"unknown":1}`}},
	} {
		srvF := composiotest.NewServer(t)
		scriptServer(t, srvF, steps)
		out, err := newTestClient(t, srvF).CreateCustomerAudience(ctx, CreateAudienceRequest{
			AccountID:          "123",
			Name:               "Fail",
			CustomerFileSource: "USER_PROVIDED_ONLY",
			Members:            []AudienceMember{{ExternalID: "u1"}},
		})
		if err == nil {
			t.Fatalf("expected CreateCustomerAudience error (out=%+v)", out)
		}
	}
}

// TestDeleteObject verifies confirmation requirement and routing for all 5 object types.
func TestDeleteObject(t *testing.T) {
	ctx := context.Background()
	srv := composiotest.NewServer(t)
	c := newTestClient(t, srv)

	if _, err := c.DeleteObject(ctx, DeleteObjectRequest{}); err == nil {
		t.Fatal("expected error for empty object_id")
	}
	if _, err := c.DeleteObject(ctx, DeleteObjectRequest{ObjectID: "1", ObjectType: "UNKNOWN"}); err == nil {
		t.Fatal("expected error for invalid object_type")
	}
	if _, err := c.DeleteObject(ctx, DeleteObjectRequest{ObjectID: "1", ObjectType: "CAMPAIGN"}); !errors.Is(err, ErrDeleteConfirmationRequired) {
		t.Fatalf("expected ErrDeleteConfirmationRequired, got %v", err)
	}

	for _, tc := range []struct {
		objType string
		slug    string
	}{
		{"CAMPAIGN", SlugDeleteCampaign},
		{"AD_SET", SlugDeleteAdObject},
		{"AD", SlugDeleteAdObject},
		{"AD_CREATIVE", SlugDeleteAdObject},
		{"CUSTOM_AUDIENCE", SlugDeleteCustomAudience},
	} {
		srvD := composiotest.NewServer(t)
		scriptServer(t, srvD, []fakeStep{{slug: tc.slug, body: `{"success":true}`}})
		res, err := newTestClient(t, srvD).DeleteObject(ctx, DeleteObjectRequest{
			ObjectType:    tc.objType,
			ObjectID:      "999",
			ConfirmDelete: true,
		})
		if err != nil || !res.Deleted {
			t.Fatalf("DeleteObject(%s) failed: %+v %v", tc.objType, res, err)
		}
	}

	srvDF := composiotest.NewServer(t)
	scriptServer(t, srvDF, []fakeStep{{slug: SlugDeleteCampaign, failed: true, body: "err"}})
	if _, err := newTestClient(t, srvDF).DeleteObject(ctx, DeleteObjectRequest{ObjectType: "CAMPAIGN", ObjectID: "999", ConfirmDelete: true}); err == nil {
		t.Fatal("expected DeleteObject error")
	}
	srvDSF := composiotest.NewServer(t)
	scriptServer(t, srvDSF, []fakeStep{{slug: SlugDeleteCampaign, body: `{"success":false}`}})
	if dRes, dErr := newTestClient(t, srvDSF).DeleteObject(ctx, DeleteObjectRequest{ObjectType: "CAMPAIGN", ObjectID: "999", ConfirmDelete: true}); !errors.Is(dErr, ErrWriteRejected) || dRes.Deleted {
		t.Fatalf("expected ErrWriteRejected with Deleted=false, got %+v %v", dRes, dErr)
	}
}

// TestInternalHelperEdgeCases covers remaining defensive branches in internal helpers.
func TestInternalHelperEdgeCases(t *testing.T) {
	if _, err := resolveAndVerifyAccountID("", "act_"); err == nil {
		t.Fatal("expected error for invalid object account_id")
	}
	if _, err := resolveAndVerifyAccountID("act_", "123"); err == nil {
		t.Fatal("expected error for invalid requested account_id")
	}
	if _, _, err := decodeCompleteEdge(nil); !errors.Is(err, ErrUnrecognizedResponse) {
		t.Fatalf("expected ErrUnrecognizedResponse for nil edge")
	}
	if _, _, err := decodeCompleteEdge(json.RawMessage(`{bad`)); !errors.Is(err, ErrUnrecognizedResponse) {
		t.Fatalf("expected ErrUnrecognizedResponse for invalid json edge")
	}
	if _, _, err := decodeCompleteEdge(json.RawMessage(`{}`)); !errors.Is(err, ErrUnrecognizedResponse) {
		t.Fatalf("expected ErrUnrecognizedResponse for missing data edge")
	}
	if _, err := decodeJSONObject(nil); !errors.Is(err, ErrUnrecognizedResponse) {
		t.Fatalf("expected ErrUnrecognizedResponse for nil, got %v", err)
	}
	if v, err := parseOptionalInt64(map[string]json.RawMessage{"a": json.RawMessage(`null`)}, "a"); err != nil || v != nil {
		t.Fatalf("null int64 = %v, %v", v, err)
	}
	if v := parseOptionalDecimalString(map[string]json.RawMessage{}, "missing"); v != nil {
		t.Fatalf("missing decimal = %v", *v)
	}
	if _, _, err := decodePaginatedList(json.RawMessage(`{invalid`)); !errors.Is(err, ErrUnrecognizedResponse) {
		t.Fatalf("expected ErrUnrecognizedResponse for invalid json, got %v", err)
	}
	if _, _, err := decodePaginatedList(json.RawMessage(`{}`)); !errors.Is(err, ErrUnrecognizedResponse) {
		t.Fatalf("expected ErrUnrecognizedResponse for missing data, got %v", err)
	}
	if _, _, err := decodePaginatedList(json.RawMessage(`{"data":null}`)); !errors.Is(err, ErrUnrecognizedResponse) {
		t.Fatalf("expected ErrUnrecognizedResponse for null data, got %v", err)
	}
	if _, _, err := decodePaginatedList(json.RawMessage(`{"data":"not-array"}`)); !errors.Is(err, ErrUnrecognizedResponse) {
		t.Fatalf("expected ErrUnrecognizedResponse for non-array data, got %v", err)
	}
	if items, cur, err := decodePaginatedList(json.RawMessage(`{"data":[]}`)); err != nil || len(items) != 0 || cur != "" {
		t.Fatalf("expected empty list for data=[], got items=%v cur=%q err=%v", items, cur, err)
	}
	if got := appendNonEmpty(nil, ""); len(got) != 0 {
		t.Fatalf("appendNonEmpty empty = %v", got)
	}
	if got := appendRaw(nil, nil); len(got) != 0 {
		t.Fatalf("appendRaw nil = %v", got)
	}
	srv := composiotest.NewServer(t)
	if _, err := newTestClient(t, srv).fetchAccountInfo(context.Background(), ""); err == nil {
		t.Fatal("expected error for empty account id")
	}
}
