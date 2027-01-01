package mautic

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

// TestAllServiceValidationAndErrorPaths exercises input validation and error
// returns across all Mautic services.
func TestAllServiceValidationAndErrorPaths(t *testing.T) {
	ctx := context.Background()

	// Client whose transport always returns HTTP 500 to exercise every error return path.
	hc500 := &http.Client{Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusInternalServerError,
			Header:     http.Header{"X-Request-Id": {"err-500"}},
			Body:       ioNopCloser(`{"errors":[{"code":500,"message":"boom"}]}`),
		}, nil
	})}
	c, err := NewClient(WithBaseURL("https://mautic.example"), WithHTTPClient(hc500), WithRetry(NoRetry()))
	if err != nil {
		t.Fatal(err)
	}

	assertErr := func(name string, err error) {
		t.Helper()
		if err == nil {
			t.Errorf("%s: expected error, got nil", name)
		}
	}

	// Standard CRUD validation & 500 error paths (via Contacts).
	_, _, err = c.Contacts.List(ctx, ListOptions{})
	assertErr("Contacts.List 500", err)
	_, _, err = c.Contacts.Get(ctx, 0)
	assertErr("Contacts.Get id=0", err)
	_, _, err = c.Contacts.Get(ctx, 1)
	assertErr("Contacts.Get 500", err)
	_, _, err = c.Contacts.Create(ctx, ContactInput{})
	assertErr("Contacts.Create 500", err)
	_, _, err = c.Contacts.BatchCreate(ctx, nil)
	assertErr("Contacts.BatchCreate empty", err)
	_, _, err = c.Contacts.BatchCreate(ctx, []ContactInput{{}})
	assertErr("Contacts.BatchCreate 500", err)
	_, _, err = c.Contacts.Replace(ctx, 0, ContactInput{})
	assertErr("Contacts.Replace id=0", err)
	_, _, err = c.Contacts.Replace(ctx, 1, ContactInput{})
	assertErr("Contacts.Replace 500", err)
	_, _, err = c.Contacts.Update(ctx, 0, ContactInput{})
	assertErr("Contacts.Update id=0", err)
	_, _, err = c.Contacts.Update(ctx, 1, ContactInput{})
	assertErr("Contacts.Update 500", err)
	_, _, err = c.Contacts.BatchReplace(ctx, nil)
	assertErr("Contacts.BatchReplace empty", err)
	_, _, err = c.Contacts.BatchReplace(ctx, []ContactInput{{}})
	assertErr("Contacts.BatchReplace 500", err)
	_, _, err = c.Contacts.BatchUpdate(ctx, nil)
	assertErr("Contacts.BatchUpdate empty", err)
	_, _, err = c.Contacts.BatchUpdate(ctx, []ContactInput{{}})
	assertErr("Contacts.BatchUpdate 500", err)
	_, _, err = c.Contacts.Delete(ctx, 0)
	assertErr("Contacts.Delete id=0", err)
	_, _, err = c.Contacts.Delete(ctx, 1)
	assertErr("Contacts.Delete 500", err)
	_, _, err = c.Contacts.BatchDelete(ctx, nil)
	assertErr("Contacts.BatchDelete empty", err)
	_, _, err = c.Contacts.BatchDelete(ctx, []int{0})
	assertErr("Contacts.BatchDelete id=0", err)
	_, _, err = c.Contacts.BatchDelete(ctx, []int{1})
	assertErr("Contacts.BatchDelete 500", err)

	// Contacts custom validation & error paths.
	_, _, err = c.Contacts.AddDNC(ctx, 0, "email", nil)
	assertErr("AddDNC id=0", err)
	_, _, err = c.Contacts.AddDNC(ctx, 1, "", nil)
	assertErr("AddDNC empty channel", err)
	_, _, err = c.Contacts.AddDNC(ctx, 1, "email", nil)
	assertErr("AddDNC 500", err)
	_, _, err = c.Contacts.RemoveDNC(ctx, 0, "email")
	assertErr("RemoveDNC id=0", err)
	_, _, err = c.Contacts.RemoveDNC(ctx, 1, "")
	assertErr("RemoveDNC empty channel", err)
	_, _, err = c.Contacts.RemoveDNC(ctx, 1, "email")
	assertErr("RemoveDNC 500", err)
	_, _, err = c.Contacts.AddUTM(ctx, 0, UTMTagInput{})
	assertErr("AddUTM id=0", err)
	_, _, err = c.Contacts.AddUTM(ctx, 1, UTMTagInput{})
	assertErr("AddUTM 500", err)
	_, _, err = c.Contacts.RemoveUTM(ctx, 0, 1)
	assertErr("RemoveUTM id=0", err)
	_, _, err = c.Contacts.RemoveUTM(ctx, 1, 0)
	assertErr("RemoveUTM utm=0", err)
	_, _, err = c.Contacts.RemoveUTM(ctx, 1, 1)
	assertErr("RemoveUTM 500", err)
	_, _, err = c.Contacts.AdjustPoints(ctx, 0, PointOperatorPlus, 1, nil)
	assertErr("AdjustPoints id=0", err)
	_, _, err = c.Contacts.AdjustPoints(ctx, 1, "invalid", 1, nil)
	assertErr("AdjustPoints bad op", err)
	_, _, err = c.Contacts.AdjustPoints(ctx, 1, PointOperatorPlus, -1, nil)
	assertErr("AdjustPoints negative delta", err)
	_, _, err = c.Contacts.ListPointGroups(ctx, 0)
	assertErr("ListPointGroups id=0", err)
	_, _, err = c.Contacts.ListPointGroups(ctx, 1)
	assertErr("ListPointGroups 500", err)
	_, _, err = c.Contacts.GetPointGroup(ctx, 0, 1)
	assertErr("GetPointGroup cid=0", err)
	_, _, err = c.Contacts.GetPointGroup(ctx, 1, 0)
	assertErr("GetPointGroup gid=0", err)
	_, _, err = c.Contacts.GetPointGroup(ctx, 1, 1)
	assertErr("GetPointGroup 500", err)
	_, _, err = c.Contacts.AdjustPointGroup(ctx, 0, 1, PointOperatorSet, 1, nil)
	assertErr("AdjustPointGroup cid=0", err)
	_, _, err = c.Contacts.AdjustPointGroup(ctx, 1, 0, PointOperatorSet, 1, nil)
	assertErr("AdjustPointGroup gid=0", err)
	_, _, err = c.Contacts.AdjustPointGroup(ctx, 1, 1, "bad", 1, nil)
	assertErr("AdjustPointGroup bad op", err)
	_, _, err = c.Contacts.AdjustPointGroup(ctx, 1, 1, PointOperatorSet, 1, nil)
	assertErr("AdjustPointGroup 500", err)
	_, _, err = c.Contacts.Activity(ctx, 0, ListOptions{})
	assertErr("Activity id=0", err)
	_, _, err = c.Contacts.Notes(ctx, 0, ListOptions{})
	assertErr("Notes id=0", err)
	_, _, err = c.Contacts.Notes(ctx, 1, ListOptions{})
	assertErr("Notes 500", err)
	_, _, err = c.Contacts.Segments(ctx, 0)
	assertErr("Segments id=0", err)
	_, _, err = c.Contacts.Segments(ctx, 1)
	assertErr("Segments 500", err)
	_, _, err = c.Contacts.Campaigns(ctx, 0)
	assertErr("Campaigns id=0", err)
	_, _, err = c.Contacts.Campaigns(ctx, 1)
	assertErr("Campaigns 500", err)
	_, _, err = c.Contacts.Companies(ctx, 0)
	assertErr("Companies id=0", err)
	_, _, err = c.Contacts.Companies(ctx, 1)
	assertErr("Companies 500", err)
	_, _, err = c.Contacts.Devices(ctx, 0)
	assertErr("Devices id=0", err)
	_, _, err = c.Contacts.Devices(ctx, 1)
	assertErr("Devices 500", err)

	// Segments custom validation.
	_, _, err = c.Segments.AddContact(ctx, 0, 1)
	assertErr("Segments.AddContact id=0", err)
	_, _, err = c.Segments.AddContact(ctx, 1, 0)
	assertErr("Segments.AddContact lead=0", err)
	_, _, err = c.Segments.AddContacts(ctx, 0, SegmentAddContactsInput{IDs: []int{1}})
	assertErr("Segments.AddContacts id=0", err)
	_, _, err = c.Segments.AddContacts(ctx, 1, SegmentAddContactsInput{})
	assertErr("Segments.AddContacts empty", err)
	_, _, err = c.Segments.RemoveContact(ctx, 0, 1)
	assertErr("Segments.RemoveContact id=0", err)
	_, _, err = c.Segments.RemoveContact(ctx, 1, 0)
	assertErr("Segments.RemoveContact lead=0", err)

	// Companies custom validation.
	_, _, err = c.Companies.AddContact(ctx, 0, 1)
	assertErr("Companies.AddContact cid=0", err)
	_, _, err = c.Companies.AddContact(ctx, 1, 0)
	assertErr("Companies.AddContact lid=0", err)
	_, _, err = c.Companies.BatchAddContacts(ctx, nil)
	assertErr("Companies.BatchAddContacts empty", err)
	_, _, err = c.Companies.RemoveContact(ctx, 0, 1)
	assertErr("Companies.RemoveContact cid=0", err)
	_, _, err = c.Companies.RemoveContact(ctx, 1, 0)
	assertErr("Companies.RemoveContact lid=0", err)

	// Campaigns & CampaignEvents & Emails custom validation & 500.
	_, _, err = c.Campaigns.Contacts(ctx, 0, ListOptions{})
	assertErr("Campaigns.Contacts id=0", err)
	_, _, err = c.Campaigns.Contacts(ctx, 1, ListOptions{})
	assertErr("Campaigns.Contacts 500", err)
	_, _, err = c.Campaigns.AddContact(ctx, 0, 1)
	assertErr("Campaigns.AddContact id=0", err)
	_, _, err = c.Campaigns.AddContact(ctx, 1, 0)
	assertErr("Campaigns.AddContact lead=0", err)
	_, _, err = c.Campaigns.RemoveContact(ctx, 0, 1)
	assertErr("Campaigns.RemoveContact id=0", err)
	_, _, err = c.Campaigns.RemoveContact(ctx, 1, 0)
	assertErr("Campaigns.RemoveContact lead=0", err)
	_, _, err = c.Campaigns.Clone(ctx, 0)
	assertErr("Campaigns.Clone id=0", err)
	_, _, err = c.Campaigns.Clone(ctx, 1)
	assertErr("Campaigns.Clone 500", err)
	_, _, err = c.Campaigns.Export(ctx, 0, io.Discard, DownloadOptions{})
	assertErr("Campaigns.Export id=0", err)

	_, _, err = c.CampaignEvents.ListByContact(ctx, 0, ListOptions{})
	assertErr("CampaignEvents.ListByContact id=0", err)
	_, _, err = c.CampaignEvents.ListByContact(ctx, 1, ListOptions{})
	assertErr("CampaignEvents.ListByContact 500", err)
	_, _, err = c.CampaignEvents.ListByCampaignAndContact(ctx, 0, 1, ListOptions{})
	assertErr("CampaignEvents.ListByCampaignAndContact camp=0", err)
	_, _, err = c.CampaignEvents.ListByCampaignAndContact(ctx, 1, 0, ListOptions{})
	assertErr("CampaignEvents.ListByCampaignAndContact cid=0", err)
	_, _, err = c.CampaignEvents.ListByCampaignAndContact(ctx, 1, 1, ListOptions{})
	assertErr("CampaignEvents.ListByCampaignAndContact 500", err)
	_, _, err = c.CampaignEvents.EditContactLog(ctx, 0, 1, CampaignEventLogEditInput{})
	assertErr("CampaignEvents.EditContactLog ev=0", err)
	_, _, err = c.CampaignEvents.EditContactLog(ctx, 1, 0, CampaignEventLogEditInput{})
	assertErr("CampaignEvents.EditContactLog cid=0", err)
	_, _, err = c.CampaignEvents.EditContactLog(ctx, 1, 1, CampaignEventLogEditInput{})
	assertErr("CampaignEvents.EditContactLog 500", err)

	_, _, err = c.Emails.SendToContact(ctx, 0, 1, nil)
	assertErr("Emails.SendToContact id=0", err)
	_, _, err = c.Emails.SendToContact(ctx, 1, 0, nil)
	assertErr("Emails.SendToContact lead=0", err)
	_, _, err = c.Emails.SendBroadcast(ctx, 0)
	assertErr("Emails.SendBroadcast id=0", err)
	_, _, err = c.Emails.RecordReply(ctx, "")
	assertErr("Emails.RecordReply empty", err)

	// Forms & PointTriggers custom validation & 500.
	_, _, err = c.Forms.ListSubmissions(ctx, 0, ListOptions{})
	assertErr("Forms.ListSubmissions id=0", err)
	_, _, err = c.Forms.ListSubmissions(ctx, 1, ListOptions{})
	assertErr("Forms.ListSubmissions 500", err)
	_, _, err = c.Forms.GetSubmission(ctx, 0, 1)
	assertErr("Forms.GetSubmission fid=0", err)
	_, _, err = c.Forms.GetSubmission(ctx, 1, 0)
	assertErr("Forms.GetSubmission sid=0", err)
	_, _, err = c.Forms.GetSubmission(ctx, 1, 1)
	assertErr("Forms.GetSubmission 500", err)
	_, _, err = c.Forms.ListSubmissionsByContact(ctx, 0, 1, ListOptions{})
	assertErr("Forms.ListSubmissionsByContact fid=0", err)
	_, _, err = c.Forms.ListSubmissionsByContact(ctx, 1, 0, ListOptions{})
	assertErr("Forms.ListSubmissionsByContact cid=0", err)
	_, _, err = c.Forms.ListSubmissionsByContact(ctx, 1, 1, ListOptions{})
	assertErr("Forms.ListSubmissionsByContact 500", err)
	_, _, err = c.Forms.DeleteFields(ctx, 0, []int{1})
	assertErr("Forms.DeleteFields fid=0", err)
	_, _, err = c.Forms.DeleteFields(ctx, 1, nil)
	assertErr("Forms.DeleteFields empty", err)
	_, _, err = c.Forms.DeleteFields(ctx, 1, []int{0})
	assertErr("Forms.DeleteFields id=0", err)
	_, _, err = c.Forms.DeleteFields(ctx, 1, []int{1})
	assertErr("Forms.DeleteFields 500", err)
	_, _, err = c.PointTriggers.DeleteEvents(ctx, 0, []int{1})
	assertErr("PointTriggers.DeleteEvents tid=0", err)
	_, _, err = c.PointTriggers.DeleteEvents(ctx, 1, nil)
	assertErr("PointTriggers.DeleteEvents empty", err)
	_, _, err = c.PointTriggers.DeleteEvents(ctx, 1, []int{0})
	assertErr("PointTriggers.DeleteEvents id=0", err)
	_, _, err = c.PointTriggers.DeleteEvents(ctx, 1, []int{1})
	assertErr("PointTriggers.DeleteEvents 500", err)

	// Fields invalid object across all 11 methods.
	_, _, err = c.Fields.List(ctx, "bad", ListOptions{})
	assertErr("Fields.List bad", err)
	for _, iterErr := range c.Fields.All(ctx, "bad", ListOptions{}) {
		assertErr("Fields.All bad", iterErr)
	}
	_, _, err = c.Fields.Get(ctx, "bad", 1)
	assertErr("Fields.Get bad", err)
	_, _, err = c.Fields.Create(ctx, "bad", FieldInput{})
	assertErr("Fields.Create bad", err)
	_, _, err = c.Fields.BatchCreate(ctx, "bad", []FieldInput{{}})
	assertErr("Fields.BatchCreate bad", err)
	_, _, err = c.Fields.Replace(ctx, "bad", 1, FieldInput{})
	assertErr("Fields.Replace bad", err)
	_, _, err = c.Fields.Update(ctx, "bad", 1, FieldInput{})
	assertErr("Fields.Update bad", err)
	_, _, err = c.Fields.BatchReplace(ctx, "bad", []FieldInput{{}})
	assertErr("Fields.BatchReplace bad", err)
	_, _, err = c.Fields.BatchUpdate(ctx, "bad", []FieldInput{{}})
	assertErr("Fields.BatchUpdate bad", err)
	_, _, err = c.Fields.Delete(ctx, "bad", 1)
	assertErr("Fields.Delete bad", err)
	_, _, err = c.Fields.BatchDelete(ctx, "bad", []int{1})
	assertErr("Fields.BatchDelete bad", err)

	// Stages, SMSes, Focus, Stats, Users, Files, Themes, Dashboard validation.
	_, _, err = c.Stages.AddContact(ctx, 0, 1)
	assertErr("Stages.AddContact id=0", err)
	_, _, err = c.Stages.AddContact(ctx, 1, 0)
	assertErr("Stages.AddContact cid=0", err)
	_, _, err = c.Stages.RemoveContact(ctx, 0, 1)
	assertErr("Stages.RemoveContact id=0", err)
	_, _, err = c.Stages.RemoveContact(ctx, 1, 0)
	assertErr("Stages.RemoveContact cid=0", err)
	_, _, err = c.SMSes.SendToContact(ctx, 0, 1)
	assertErr("SMSes.SendToContact id=0", err)
	_, _, err = c.SMSes.SendToContact(ctx, 1, 0)
	assertErr("SMSes.SendToContact cid=0", err)
	_, _, err = c.Focus.GenerateJS(ctx, 0)
	assertErr("Focus.GenerateJS id=0", err)
	_, _, err = c.Stats.GetTable(ctx, "", StatsQueryOptions{})
	assertErr("Stats.GetTable empty", err)
	_, _, err = c.Users.PermissionCheck(ctx, 0, PermissionCheckInput{Permissions: []string{"a"}})
	assertErr("Users.PermissionCheck id=0", err)
	_, _, err = c.Users.PermissionCheck(ctx, 1, PermissionCheckInput{})
	assertErr("Users.PermissionCheck empty", err)
	_, _, err = c.Files.List(ctx, "bad", "")
	assertErr("Files.List bad dir", err)
	_, _, err = c.Files.Upload(ctx, "bad", UploadInput{Filename: "a.png", Body: strings.NewReader("x")})
	assertErr("Files.Upload bad dir", err)
	_, _, err = c.Files.Delete(ctx, "bad", "a.png")
	assertErr("Files.Delete bad dir", err)
	_, _, err = c.Files.Delete(ctx, FileDirImages, "")
	assertErr("Files.Delete empty file", err)
	_, _, err = c.Themes.Download(ctx, "", io.Discard, DownloadOptions{})
	assertErr("Themes.Download empty", err)
	_, _, err = c.Themes.Delete(ctx, "")
	assertErr("Themes.Delete empty", err)
	_, _, err = c.Dashboard.GetWidgetData(ctx, "", DashboardWidgetOptions{})
	assertErr("Dashboard.GetWidgetData empty", err)
}

// TestCoreEdgeBranches exercises edge branches in CRUD, types, requests, and streaming I/O.
func TestCoreEdgeBranches(t *testing.T) {
	// crud.go decode error & missing key paths.
	resp := &Response{StatusCode: 200, RequestID: "r1"}
	if _, _, err := decodeSingleWithCodec(json.RawMessage(`{bad`), "contact", contactCodec().single, resp, false); err == nil || errors.Is(err, ErrAcceptedWriteResponse) {
		t.Fatalf("read decode err = %v", err)
	}
	if _, _, err := decodeSingleWithCodec(json.RawMessage(`{bad`), "contact", contactCodec().single, resp, true); !errors.Is(err, ErrAcceptedWriteResponse) {
		t.Fatalf("write decode err = %v", err)
	}
	if _, _, err := decodeSingleWithCodec(json.RawMessage(`{}`), "contact", contactCodec().single, resp, false); err == nil || errors.Is(err, ErrAcceptedWriteResponse) {
		t.Fatalf("read missing key err = %v", err)
	}
	if _, _, err := decodeSingleWithCodec(json.RawMessage(`{}`), "contact", contactCodec().single, resp, true); !errors.Is(err, ErrAcceptedWriteResponse) {
		t.Fatalf("write missing key err = %v", err)
	}

	if _, _, err := decodeSingleEntity[Contact](map[string]json.RawMessage{}, "contact", resp, false); err == nil || errors.Is(err, ErrAcceptedWriteResponse) {
		t.Fatalf("decodeSingleEntity read missing = %v", err)
	}
	if _, _, err := decodeSingleEntity[Contact](map[string]json.RawMessage{}, "contact", resp, true); !errors.Is(err, ErrAcceptedWriteResponse) {
		t.Fatalf("decodeSingleEntity write missing = %v", err)
	}
	if _, _, err := decodeSingleEntity[Contact](map[string]json.RawMessage{"contact": json.RawMessage(`"bad"`)}, "contact", resp, false); err == nil || errors.Is(err, ErrAcceptedWriteResponse) {
		t.Fatalf("decodeSingleEntity read bad = %v", err)
	}
	if _, _, err := decodeSingleEntity[Contact](map[string]json.RawMessage{"contact": json.RawMessage(`"bad"`)}, "contact", resp, true); !errors.Is(err, ErrAcceptedWriteResponse) {
		t.Fatalf("decodeSingleEntity write bad = %v", err)
	}

	if _, _, err := decodeEntityPage[Contact](map[string]json.RawMessage{"total": json.RawMessage(`true`)}, "contacts", resp); err == nil {
		t.Fatal("expected total decode error")
	}
	if _, _, err := decodeEntityPage[Contact](map[string]json.RawMessage{"contacts": json.RawMessage(`"bad"`)}, "contacts", resp); err == nil {
		t.Fatal("expected items decode error")
	}

	// crud.list decode error via transport.
	hcBadList := &http.Client{Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: ioNopCloser(`{"total":"bad"}`)}, nil
	})}
	cBadList, _ := NewClient(WithBaseURL("https://mautic.example"), WithHTTPClient(hcBadList))
	if _, _, err := cBadList.Contacts.List(context.Background(), ListOptions{}); err == nil {
		t.Fatal("expected list decode error")
	}

	// types.go edge branches: FlexInt bad quoted string, ListMap bad JSON object, EntityFields Core fallback, marshalWithCustomFields error.
	var fi FlexInt
	if err := fi.UnmarshalJSON([]byte(`"unterminated`)); err == nil {
		t.Fatal("expected FlexInt unterminated string error")
	}
	var lm ListMap[int]
	if err := lm.UnmarshalJSON([]byte(`{bad`)); err == nil {
		t.Fatal("expected ListMap bad object error")
	}
	efCore := EntityFields{Core: map[string]ContactFieldValue{"email": {Value: json.RawMessage(`"core@example.com"`)}}}
	if efCore.String("email") != "core@example.com" {
		t.Fatalf("Core fallback failed: %q", efCore.String("email"))
	}
	if _, err := marshalWithCustomFields(make(chan int), map[string]any{"a": 1}); err == nil {
		t.Fatal("expected marshalWithCustomFields error")
	}

	// request.go edge branches: defaultTransport non-*http.Transport fallback, checkSameOriginRedirect write via[0], maxErrorItems cap, retry canceled during backoff.
	origDT := http.DefaultTransport
	http.DefaultTransport = roundTripFunc(func(_ *http.Request) (*http.Response, error) { return nil, nil })
	if tr := defaultTransport(); tr == nil {
		t.Fatal("expected non-nil defaultTransport fallback")
	}
	http.DefaultTransport = origDT

	postReq, _ := http.NewRequestWithContext(context.Background(), http.MethodPost, "https://mautic.example/a", nil)
	if err := checkSameOriginRedirect(postReq, []*http.Request{postReq}); !errors.Is(err, errRedirectBlocked) {
		t.Fatalf("write redirect err = %v", err)
	}
	if err := checkSameOriginRedirect(postReq, nil); err != nil {
		t.Fatalf("empty via redirect err = %v", err)
	}

	// parseErrorItemsArray & parseErrorItemsMap maxErrorItems cap + parseJSONCode edge cases.
	var many []string
	for range maxErrorItems + 5 {
		many = append(many, `"e"`)
	}
	if got := parseErrorItems(json.RawMessage("[" + strings.Join(many, ",") + "]")); len(got) != maxErrorItems {
		t.Fatalf("array cap = %d, want %d", len(got), maxErrorItems)
	}
	if got := parseErrorItems(json.RawMessage(`{"f":[` + strings.Join(many, ",") + `]}`)); len(got) != maxErrorItems {
		t.Fatalf("map slice cap = %d, want %d", len(got), maxErrorItems)
	}
	var manyFields []string
	for i := range maxErrorItems + 5 {
		manyFields = append(manyFields, `"`+string(rune('a'+(i%26)))+strings.Repeat("x", i/26+1)+`":"err"`)
	}
	if got := parseErrorItems(json.RawMessage("{" + strings.Join(manyFields, ",") + "}")); len(got) != maxErrorItems {
		t.Fatalf("map field cap = %d, want %d", len(got), maxErrorItems)
	}
	if parseJSONCode(json.RawMessage(`true`)) != "" || parseJSONString(json.RawMessage(`"bad`)) != "" {
		t.Fatal("expected empty for invalid JSON code/string")
	}

	// Retry backoff canceled while waiting (synctest) + default backoff + 503 with non-retryable error.
	synctest.Test(t, func(t *testing.T) {
		hc503 := &http.Client{Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: http.StatusServiceUnavailable, Header: http.Header{}, Body: ioNopCloser(`{}`)}, nil
		})}
		cRetry, _ := NewClient(
			WithBaseURL("https://mautic.example"),
			WithHTTPClient(hc503),
			WithRetry(RetryPolicy{MaxAttempts: 3, MinDelay: 2 * time.Second, MaxDelay: 5 * time.Second}),
			WithHeader("X-Test", "1"),
		)
		rctx, rcancel := context.WithCancel(context.Background())
		go func() {
			time.Sleep(100 * time.Millisecond)
			rcancel()
		}()
		var out map[string]any
		_, err := cRetry.do(rctx, requestOptions{method: http.MethodGet, pathSegments: []string{"api", "x"}, headers: http.Header{"X-Call": {"1"}}}, &out)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("retry cancel err = %v, want context.Canceled", err)
		}
	})

	// files_io.go edge branches: 401 invalidates token on upload & download, nil out on upload, download copy error & stalled copy error.
	var invCount int
	stubAuth := tokenAuth{source: &countingInvalidator{onInv: func() { invCount++ }}}
	hc401 := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		if req.Body != nil {
			_, _ = io.Copy(io.Discard, req.Body)
		}
		return &http.Response{StatusCode: http.StatusUnauthorized, Header: http.Header{}, Body: ioNopCloser(`{}`)}, nil
	})}
	c401, _ := NewClient(WithBaseURL("https://mautic.example"), WithHTTPClient(hc401), WithAuth(stubAuth))
	_, _ = c401.doMultipartUpload(context.Background(), []string{"api", "files", "images", "new"}, UploadInput{Filename: "a.bin", Body: strings.NewReader("x")}, nil)
	_, _, _ = c401.doStreamDownload(context.Background(), []string{"api", "themes", "blank"}, io.Discard, DownloadOptions{})
	if invCount != 2 {
		t.Fatalf("401 invalidations on upload/download = %d, want 2", invCount)
	}

	// Upload with out == nil succeeds; upload with bad path segment fails; upload with reader error fails.
	hc200 := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		if _, err := io.Copy(io.Discard, req.Body); err != nil {
			return nil, err
		}
		return &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: ioNopCloser(`{}`)}, nil
	})}
	c200, _ := NewClient(WithBaseURL("https://mautic.example"), WithHTTPClient(hc200))
	if _, err := c200.doMultipartUpload(context.Background(), []string{"api", "x"}, UploadInput{Filename: "a.bin", Body: strings.NewReader("ok")}, nil); err != nil {
		t.Fatalf("upload nil out: %v", err)
	}
	if _, err := c200.doMultipartUpload(context.Background(), []string{".."}, UploadInput{Filename: "a.bin", Body: strings.NewReader("ok")}, nil); err == nil {
		t.Fatal("expected bad path segment error on upload")
	}
	if _, err := c200.doMultipartUpload(context.Background(), []string{"api", "x"}, UploadInput{Filename: "a.bin", Body: errReader{}}, nil); err == nil {
		t.Fatal("expected reader error on upload")
	}
	if _, _, err := c200.doStreamDownload(context.Background(), []string{".."}, io.Discard, DownloadOptions{}); err == nil {
		t.Fatal("expected bad path segment error on download")
	}

	// Download copy error (non-canceled and idle-timeout canceled).
	hcBadBody := &http.Client{Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: io.NopCloser(errReader{})}, nil
	})}
	cBadBody, _ := NewClient(WithBaseURL("https://mautic.example"), WithHTTPClient(hcBadBody))
	if _, _, err := cBadBody.doStreamDownload(context.Background(), []string{"api", "themes", "blank"}, &bytes.Buffer{}, DownloadOptions{}); err == nil {
		t.Fatal("expected copy error on download")
	}

	synctest.Test(t, func(t *testing.T) {
		hcStallBody := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{},
				Body:       io.NopCloser(&ctxWaitReader{ctx: req.Context()}),
			}, nil
		})}
		cStallBody, _ := NewClient(WithBaseURL("https://mautic.example"), WithHTTPClient(hcStallBody))
		if _, _, err := cStallBody.doStreamDownload(context.Background(), []string{"api", "themes", "blank"}, &bytes.Buffer{}, DownloadOptions{IdleTimeout: 100 * time.Millisecond}); !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("stalled body err = %v, want DeadlineExceeded", err)
		}

		// Transport error on download (non-canceled).
		hcDialErr := &http.Client{Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
			return nil, errors.New("dial failed")
		})}
		cDialErr, _ := NewClient(WithBaseURL("https://mautic.example"), WithHTTPClient(hcDialErr))
		if _, _, err := cDialErr.doStreamDownload(context.Background(), []string{"api", "themes", "blank"}, &bytes.Buffer{}, DownloadOptions{}); err == nil {
			t.Fatal("expected dial error on download")
		}

		// Retryable net error hitting caller deadline short-circuit (covers request.go:125-128, 143).
		hcNet := &http.Client{Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
			return nil, tempNetErr{}
		})}
		cNetDL, _ := NewClient(
			WithBaseURL("https://mautic.example"),
			WithHTTPClient(hcNet),
			WithRetry(RetryPolicy{MaxAttempts: 3, MinDelay: 2 * time.Second, MaxDelay: 5 * time.Second}),
		)
		dctx, dcancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
		defer dcancel()
		var out map[string]any
		if _, err := cNetDL.do(dctx, requestOptions{method: http.MethodGet, pathSegments: []string{"api", "x"}}, &out); err == nil {
			t.Fatal("expected net error on deadline short-circuit")
		}
	})

	// GET response exceeding maxResponseBytes (covers request.go:232).
	hcBigGet := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		if req.GetBody != nil {
			rc, err := req.GetBody()
			if err == nil {
				_ = rc.Close()
			}
		}
		return &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: ioNopCloser(strings.Repeat("x", 100))}, nil
	})}
	cBigGet, _ := NewClient(WithBaseURL("https://mautic.example"), WithHTTPClient(hcBigGet), WithMaxResponseBytes(10), WithRetry(NoRetry()))
	var out map[string]any
	if _, err := cBigGet.do(context.Background(), requestOptions{method: http.MethodGet, pathSegments: []string{"api", "x"}}, &out); !errors.Is(err, ErrResponseTooLarge) {
		t.Fatalf("GET too large err = %v, want ErrResponseTooLarge", err)
	}
	// Call GetBody on a POST request (covers request.go:185-186).
	_, _ = cBigGet.do(context.Background(), requestOptions{method: http.MethodPost, pathSegments: []string{"api", "x"}, body: map[string]string{"a": "b"}}, &out)

	// buildRequestURL with relative base Path (covers request.go:428-430).
	uRel := &url.URL{Scheme: "https", Host: "mautic.example", Path: "sub"}
	if uBuilt, err := buildRequestURL(uRel, []string{"api"}, nil); err != nil || uBuilt.Path != "/sub/api" {
		t.Fatalf("buildRequestURL relative = (%v, %v)", uBuilt, err)
	}

	// decodeBatchItemError with empty/null element (covers crud.go:383).
	if got := decodeBatchItemError(0, json.RawMessage(`null`), nil, resp); got != nil {
		t.Fatalf("expected nil for null batch error item, got %+v", got)
	}
}

// countingInvalidator is a test TokenSource that counts Invalidate calls.
type countingInvalidator struct {
	// onInv is invoked when Invalidate is called.
	onInv func()
}

// Token returns a static test token.
func (c *countingInvalidator) Token(_ context.Context) (Token, error) {
	return Token{AccessToken: NewSecret("tok")}, nil
}

// invalidateToken records a token invalidation event.
func (c *countingInvalidator) invalidateToken(_ Secret) {
	c.onInv()
}

// ctxWaitReader blocks in Read until ctx is canceled.
type ctxWaitReader struct {
	// ctx is the context awaited during Read.
	ctx context.Context
}

// Read blocks until r.ctx is done and returns r.ctx.Err().
func (r *ctxWaitReader) Read(_ []byte) (int, error) {
	<-r.ctx.Done()
	return 0, r.ctx.Err()
}
