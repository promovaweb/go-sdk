package mautic

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
)

// TestBasicAuthEchoRedaction verifies that when the server echoes HTTP Basic
// credentials (password and full Authorization header) in a 401 error response,
// neither the raw password nor the Base64 Basic value leaks in APIError.
func TestBasicAuthEchoRedaction(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u, p, _ := r.BasicAuth()
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = fmt.Fprintf(w, `{"errors":[{"code":401,"message":"%s %s %s"}]}`, u, p, r.Header.Get("Authorization"))
	}))
	defer srv.Close()

	c, err := NewClient(
		WithBaseURL(srv.URL+"/mautic"),
		WithAuth(BasicAuth("luz", NewSecret("SENHASEGREDO+1/="))),
		WithRetry(NoRetry()),
	)
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = c.Contacts.Get(context.Background(), 1)
	out := fmt.Sprintf("%v %+v %#v", err, err, err)
	if err == nil || strings.Contains(out, "SEGREDO") || strings.Contains(out, "U0VOSEFTRUdSRURP") {
		t.Fatalf("basic secret leaked in error: %s", out)
	}
}

// TestOAuth2RefreshEchoRedaction verifies that when the OAuth 2.0 token
// endpoint echoes the request body in a 400 error response, client_secret never
// leaks in the returned error.
func TestOAuth2RefreshEchoRedaction(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		w.WriteHeader(http.StatusBadRequest)
		_, _ = fmt.Fprintf(w, `{"error":"invalid_grant","error_description":"%s"}`, b)
	}))
	defer srv.Close()

	src, err := ClientCredentials(ClientCredentialsConfig{
		TokenURL:     srv.URL + "/oauth/v2/token",
		ClientID:     "clientid1",
		ClientSecret: NewSecret("CLISEGREDO+1/="),
	})
	if err != nil {
		t.Fatal(err)
	}
	_, err = src.Token(context.Background())
	out := fmt.Sprintf("%v %+v %#v", err, err, err)
	if err == nil || strings.Contains(out, "SEGREDO") {
		t.Fatalf("client_secret leaked in token error: %s", out)
	}
}

// TestBodySecretRedactionAndShortSecret verifies that Bearer tokens and Secret
// values inside request bodies (UserPasswordInput, WebhookInput) are scrubbed
// from APIError, while secrets shorter than 6 bytes are preserved to avoid
// corrupting normal error messages.
func TestBodySecretRedactionAndShortSecret(t *testing.T) {
	const bearerTok = "bearer-super-secret-99"
	const bodyPass = "UserPass+Secret/1="
	const whSecret = "WebhookSecret+9/="

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rawBody, _ := io.ReadAll(r.Body)
		w.Header().Set("X-Echo", r.Header.Get("Authorization")+" "+string(rawBody))
		w.WriteHeader(http.StatusBadRequest)
		_, _ = fmt.Fprintf(w, `{"errors":[{"code":400,"message":"bad %s %s"}]}`, r.Header.Get("Authorization"), string(rawBody))
	}))
	defer srv.Close()

	c, err := NewClient(
		WithBaseURL(srv.URL),
		WithAuth(BearerAuth(NewSecret(bearerTok))),
		WithRetry(NoRetry()),
	)
	if err != nil {
		t.Fatal(err)
	}

	// UserPasswordInput secret in body.
	_, _, err = c.Users.Create(context.Background(), UserInput{
		Username: new("ada"),
		PlainPassword: &UserPasswordInput{
			Password: NewSecret(bodyPass),
			Confirm:  NewSecret(bodyPass),
		},
	})
	out := fmt.Sprintf("%v %+v", err, err)
	if err == nil || strings.Contains(out, bearerTok) || strings.Contains(out, bodyPass) {
		t.Fatalf("user password or bearer leaked: %s", out)
	}

	// WebhookInput.Secret in body.
	sec := NewSecret(whSecret)
	_, _, err = c.Webhooks.Create(context.Background(), WebhookInput{
		Name:   new("Hook"),
		Secret: &sec,
	})
	out = fmt.Sprintf("%v %+v", err, err)
	if err == nil || strings.Contains(out, whSecret) {
		t.Fatalf("webhook secret leaked: %s", out)
	}

	// Short secret (< 6 bytes) is NOT replaced so normal text stays intact.
	apiErr := &APIError{StatusCode: 400, Message: "invalid abc field"}
	redactAPIError(nil, "ignored")
	redactAPIError(apiErr, "abc", "longsecret", "longsecret")
	if apiErr.Message != "invalid abc field" {
		t.Fatalf("short secret corrupted message: %q", apiErr.Message)
	}

	// extractSecretsReflect covers slices, maps, invalid reflect values, and nil pointers.
	var extracted []string
	extractSecretsReflect(reflect.Value{}, &extracted)
	type holder struct {
		List []Secret
		M    map[string]*Secret
		NilP *Secret
	}
	s1 := NewSecret("slice-secret-1")
	s2 := NewSecret("map-secret-2")
	_ = collectRequestSecrets(nil, holder{
		List: []Secret{s1},
		M:    map[string]*Secret{"k": &s2},
	})
}

// TestListMapAndHTTP200EmbeddedErrors verifies Mautic list shapes, that HTTP
// 200 responses containing only {"errors":[...]} return a typed error showing
// the real HTTP 200 status and body code once each (and AcceptedWriteError on
// writes), and that HTTP 500 with body code 500 does not repeat the code.
func TestListMapAndHTTP200EmbeddedErrors(t *testing.T) {
	cases := []struct {
		body      string
		wantItems int
		wantErr   bool
	}{
		{`{"total":"2","contacts":{"9":{"id":9},"3":{"id":3}}}`, 2, false},
		{`{"total":0,"contacts":[]}`, 0, false},
		{`{"total":1,"contacts":[{"id":"7"}]}`, 1, false},
		{`{"total":1}`, 0, false},
		{`{"errors":[{"code":500,"message":"quebrou"}]}`, 0, true},
	}

	for _, tc := range cases {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = io.WriteString(w, tc.body)
		}))
		c, _ := NewClient(WithBaseURL(srv.URL), WithRetry(NoRetry()))
		page, _, err := c.Contacts.List(context.Background(), ListOptions{})
		srv.Close()
		if tc.wantErr {
			if !errors.Is(err, ErrServer) {
				t.Fatalf("body %s: err = %v, want ErrServer", tc.body, err)
			}
			var apiErr *APIError
			if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusOK || apiErr.Code != "500" {
				t.Fatalf("embedded 200 APIError = %+v, want StatusCode=200 Code=500", apiErr)
			}
			if got := apiErr.Error(); got != "mautic: http 200 500: quebrou" {
				t.Fatalf("embedded 200 Error() = %q, want %q", got, "mautic: http 200 500: quebrou")
			}
			continue
		}
		if err != nil || len(page.Items) != tc.wantItems {
			t.Fatalf("body %s: items=%d err=%v, want items=%d nil err", tc.body, len(page.Items), err, tc.wantItems)
		}
	}

	// Real HTTP 500 with body code 500 must not duplicate "500".
	real500 := parseAPIError(http.StatusInternalServerError, http.Header{}, []byte(`{"errors":[{"code":500,"message":"quebrou"}]}`), "", respTimeZero)
	if got := real500.Error(); got != "mautic: http 500: quebrou" {
		t.Fatalf("HTTP 500 Error() = %q, want %q", got, "mautic: http 500: quebrou")
	}

	// On writes, HTTP 200 with {"errors":[...]} returns AcceptedWriteError wrapping *APIError.
	srvW := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `{"errors":[{"code":500,"message":"quebrou"}]}`)
	}))
	defer srvW.Close()
	cW, _ := NewClient(WithBaseURL(srvW.URL), WithRetry(NoRetry()))
	_, _, err := cW.Contacts.Create(context.Background(), ContactInput{Email: new("a@b.c")})
	if !errors.Is(err, ErrAcceptedWriteResponse) || !errors.Is(err, ErrServer) {
		t.Fatalf("write HTTP 200 error = %v, want both ErrAcceptedWriteResponse and ErrServer", err)
	}
	if strings.Contains(err.Error(), "http 500 500") {
		t.Fatalf("write HTTP 200 error duplicated code: %q", err.Error())
	}

	// detectEmbedded2xxError edge cases: non-object, invalid JSON, batch statusCodes, data+errors, empty errors.
	if detectEmbedded2xxError([]byte(`[]`), 200, http.Header{}, "", respTimeZero) != nil {
		t.Fatal("array should not trigger embedded error")
	}
	if detectEmbedded2xxError([]byte(`{bad`), 200, http.Header{}, "", respTimeZero) != nil {
		t.Fatal("invalid json should not trigger embedded error")
	}
	if detectEmbedded2xxError([]byte(`{"statusCodes":[201,400],"errors":[null,{"code":400,"message":"x"}]}`), 200, http.Header{}, "", respTimeZero) != nil {
		t.Fatal("batch with statusCodes should not trigger embedded error")
	}
	if detectEmbedded2xxError([]byte(`{"contacts":[{"id":1}],"errors":[{"code":400,"message":"x"}]}`), 200, http.Header{}, "", respTimeZero) != nil {
		t.Fatal("response with data key should not trigger embedded error")
	}
	if detectEmbedded2xxError([]byte(`{"errors":[]}`), 200, http.Header{}, "", respTimeZero) != nil {
		t.Fatal("empty errors array should not trigger embedded error")
	}
}

// TestSafeGETRetryOnceOn401 verifies that after HTTP 401 with TokenAuth, a
// safe GET discards the cached token and retries once, while POST does not retry.
func TestSafeGETRetryOnceOn401(t *testing.T) {
	var tokenFetches atomic.Int32
	var getCalls atomic.Int32
	var postCalls atomic.Int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/oauth/v2/token" {
			n := tokenFetches.Add(1)
			w.Header().Set("Content-Type", "application/json")
			_, _ = fmt.Fprintf(w, `{"access_token":"tok-%d","expires_in":3600}`, n)
			return
		}
		if r.Method == http.MethodGet {
			if getCalls.Add(1) == 1 {
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = io.WriteString(w, `{"errors":[{"code":401,"message":"expired"}]}`)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"id":1,"username":"admin"}`)
			return
		}
		postCalls.Add(1)
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = io.WriteString(w, `{"errors":[{"code":401,"message":"expired"}]}`)
	}))
	defer srv.Close()

	cc, err := ClientCredentials(ClientCredentialsConfig{
		TokenURL:     srv.URL + "/oauth/v2/token",
		ClientID:     "cid",
		ClientSecret: NewSecret("client-secret-ok"),
	})
	if err != nil {
		t.Fatal(err)
	}
	c, err := NewClient(WithBaseURL(srv.URL), WithAuth(TokenAuth(cc)), WithRetry(NoRetry()))
	if err != nil {
		t.Fatal(err)
	}

	// Safe GET automatically refreshes and succeeds in a single SDK call.
	u, _, err := c.Users.Self(context.Background())
	if err != nil || u.Username != "admin" || getCalls.Load() != 2 || tokenFetches.Load() != 2 {
		t.Fatalf("GET 401 refresh: u=%+v err=%v gets=%d tokens=%d", u, err, getCalls.Load(), tokenFetches.Load())
	}

	// POST never retries on 401 (only invalidates cache).
	if _, _, err := c.Contacts.Create(context.Background(), ContactInput{Email: new("a@b.c")}); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("POST 401 err = %v, want ErrUnauthorized", err)
	}
	if postCalls.Load() != 1 {
		t.Fatalf("POST 401 calls = %d, want 1", postCalls.Load())
	}
}

// TestTypedFiltersFormsChannelsAndFlexValue exercises FlexValue and all typed
// nested structs for filters, form fields/actions/results, trigger events, and
// marketing message channels.
func TestTypedFiltersFormsChannelsAndFlexValue(t *testing.T) {
	// FlexValue constructors, helpers, null, and invalid accessors.
	fs := FlexString("vip")
	if s, ok := fs.String(); !ok || s != "vip" {
		t.Fatalf("FlexString = (%q, %v)", s, ok)
	}
	if _, ok := fs.Int(); ok {
		t.Fatal("non-numeric FlexString should not parse as Int")
	}
	fn := FlexNumber(42)
	if n, ok := fn.Int(); !ok || n != 42 {
		t.Fatalf("FlexNumber = (%d, %v)", n, ok)
	}
	var fnStr FlexValue
	_ = json.Unmarshal([]byte(`"77"`), &fnStr)
	if n, ok := fnStr.Int(); !ok || n != 77 {
		t.Fatalf("quoted Int = (%d, %v)", n, ok)
	}
	fb := FlexBool(true)
	if b, ok := fb.Bool(); !ok || !b {
		t.Fatalf("FlexBool = (%v, %v)", b, ok)
	}
	fl := FlexStrings([]string{"a", "b"})
	if list, ok := fl.Strings(); !ok || len(list) != 2 {
		t.Fatalf("FlexStrings = (%v, %v)", list, ok)
	}

	var fNull FlexValue
	if err := json.Unmarshal([]byte(`null`), &fNull); err != nil || fNull.Raw != nil {
		t.Fatalf("FlexValue null = (%v, %v)", fNull, err)
	}
	if b, err := json.Marshal(fNull); err != nil || string(b) != "null" {
		t.Fatalf("Marshal null FlexValue = (%s, %v)", b, err)
	}
	if b, err := json.Marshal(*fs); err != nil || string(b) != `"vip"` {
		t.Fatalf("Marshal FlexValue = (%s, %v)", b, err)
	}
	if _, ok := fNull.String(); ok {
		t.Fatal("empty FlexValue String should be false")
	}
	if _, ok := fNull.Int(); ok {
		t.Fatal("empty FlexValue Int should be false")
	}
	if _, ok := fNull.Bool(); ok {
		t.Fatal("empty FlexValue Bool should be false")
	}
	if _, ok := fNull.Strings(); ok {
		t.Fatal("empty FlexValue Strings should be false")
	}

	// FormSubmissionResults object, empty PHP array [], and invalid JSON.
	var res FormSubmissionResults
	if err := json.Unmarshal([]byte(`{"email":"ada@example.com","tags":["vip","pro"]}`), &res); err != nil {
		t.Fatalf("FormSubmissionResults: %v", err)
	}
	if s, ok := res["email"].String(); !ok || s != "ada@example.com" {
		t.Fatalf("unexpected FormSubmissionResults: %+v", res)
	}
	if err := json.Unmarshal([]byte(`[]`), &res); err != nil || res != nil {
		t.Fatalf("FormSubmissionResults []: %v %v", res, err)
	}
	if err := json.Unmarshal([]byte(`123`), &res); err == nil {
		t.Fatal("expected error for invalid FormSubmissionResults")
	}

	// Segment filter round-trip with unknown field, array filter, null display,
	// and Mautic 4+ properties object.
	var seg Segment
	segJSON := `{"id":1,"filters":[{"glue":"and","field":"email","object":"lead","type":"email","operator":"like","filter":"%x%","properties":{"filter":"%x%"},"novo":7},{"glue":"or","field":"tags","type":"tags","operator":"in","filter":[1,2],"display":null}]}`
	if err := json.Unmarshal([]byte(segJSON), &seg); err != nil {
		t.Fatalf("unmarshal Segment: %v", err)
	}
	out, err := json.Marshal(seg.Filters)
	if err != nil {
		t.Fatalf("marshal Segment.Filters: %v", err)
	}
	outStr := string(out)
	for _, want := range []string{`"novo":7`, `[1,2]`, `%x%`, `"properties":{"filter":"%x%"}`} {
		if !strings.Contains(outStr, want) {
			t.Fatalf("Segment.Filters round-trip lost %s: %s", want, outStr)
		}
	}
}

// TestNestedRoundTripPreservesExtra verifies by table and reflection that every
// nested struct supporting Extra preserves unknown fields on json.Marshal,
// never lets Extra overwrite known fields, tolerates null inputs, and surfaces
// marshal errors from invalid raw JSON.
func TestNestedRoundTripPreservesExtra(t *testing.T) {
	cases := []struct {
		name     string
		newVal   func() any
		input    string
		knownKey string
	}{
		{
			name:     "FilterRule",
			newVal:   func() any { return new(FilterRule) },
			input:    `{"glue":"and","field":"email","object":"lead","type":"email","operator":"like","filter":"%x%","display":null,"properties":{"filter":"%x%"},"novo":7}`,
			knownKey: "field",
		},
		{
			name:     "ReportFilter",
			newVal:   func() any { return new(ReportFilter) },
			input:    `{"column":"e.id","glue":"and","condition":"gt","value":10,"dynamic":true,"novo":7}`,
			knownKey: "column",
		},
		{
			name:     "FormField",
			newVal:   func() any { return new(FormField) },
			input:    `{"id":1,"label":"Email","alias":"email","type":"email","order":1,"isRequired":true,"properties":{"placeholder":"a@b.c"},"novo":7}`,
			knownKey: "alias",
		},
		{
			name:     "FormAction",
			newVal:   func() any { return new(FormAction) },
			input:    `{"id":1,"name":"Send","type":"email.send.lead","order":1,"properties":{"email":2},"novo":7}`,
			knownKey: "name",
		},
		{
			name:     "CampaignEvent",
			newVal:   func() any { return new(CampaignEvent) },
			input:    `{"id":1,"name":"Send Email","type":"email.send","eventType":"action","properties":{"email":3},"novo":7}`,
			knownKey: "name",
		},
		{
			name:     "CampaignEventInput",
			newVal:   func() any { return new(CampaignEventInput) },
			input:    `{"id":1,"name":"Send Email","type":"email.send","eventType":"action","properties":{"email":3},"novo":7}`,
			knownKey: "name",
		},
		{
			name:     "PointTriggerEvent",
			newVal:   func() any { return new(PointTriggerEvent) },
			input:    `{"id":1,"name":"Add tag","type":"lead.changetags","order":1,"properties":{"add_tags":["vip"]},"novo":7}`,
			knownKey: "name",
		},
		{
			name:     "MarketingMessageChannel",
			newVal:   func() any { return new(MarketingMessageChannel) },
			input:    `{"id":1,"channel":"email","channelId":5,"isEnabled":true,"properties":{"x":1},"novo":7}`,
			knownKey: "channel",
		},
		{
			name:     "SuccessResponse",
			newVal:   func() any { return new(SuccessResponse) },
			input:    `{"success":true,"novo":7}`,
			knownKey: "success",
		},
		{
			name:     "EntityFields",
			newVal:   func() any { return new(EntityFields) },
			input:    `{"all":{"email":"ada@example.com"},"novo":7}`,
			knownKey: "all",
		},
		{
			name:     "UserSummary",
			newVal:   func() any { return new(UserSummary) },
			input:    `{"id":1,"username":"ada","novo":7}`,
			knownKey: "username",
		},
		{
			name:     "CategorySummary",
			newVal:   func() any { return new(CategorySummary) },
			input:    `{"id":1,"title":"News","novo":7}`,
			knownKey: "title",
		},
		{
			name:     "StageSummary",
			newVal:   func() any { return new(StageSummary) },
			input:    `{"id":1,"name":"MQL","novo":7}`,
			knownKey: "name",
		},
		{
			name:     "ContactSummary",
			newVal:   func() any { return new(ContactSummary) },
			input:    `{"id":1,"email":"ada@example.com","novo":7}`,
			knownKey: "email",
		},
		{
			name:     "FormSummary",
			newVal:   func() any { return new(FormSummary) },
			input:    `{"id":1,"name":"Signup","novo":7}`,
			knownKey: "name",
		},
		{
			name:     "SegmentSummary",
			newVal:   func() any { return new(SegmentSummary) },
			input:    `{"id":1,"name":"VIP","novo":7}`,
			knownKey: "name",
		},
		{
			name:     "PointGroupSummary",
			newVal:   func() any { return new(PointGroupSummary) },
			input:    `{"id":1,"name":"Engagement","novo":7}`,
			knownKey: "name",
		},
		{
			name:     "IPAddress",
			newVal:   func() any { return new(IPAddress) },
			input:    `{"id":1,"ipAddress":"203.0.113.1","novo":7}`,
			knownKey: "ipAddress",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Null input must not error and must marshal cleanly.
			nullVal := tc.newVal()
			if err := json.Unmarshal([]byte(`null`), nullVal); err != nil {
				t.Fatalf("unmarshal null: %v", err)
			}
			if _, err := json.Marshal(reflect.ValueOf(nullVal).Elem().Interface()); err != nil {
				t.Fatalf("marshal zero after null: %v", err)
			}

			// Round-trip preserves unknown field "novo":7 and does not let Extra overwrite knownKey.
			v := tc.newVal()
			if err := json.Unmarshal([]byte(tc.input), v); err != nil {
				t.Fatalf("unmarshal: %v", err)
			}
			elem := reflect.ValueOf(v).Elem()
			extraField := elem.FieldByName("Extra")
			extraMap := extraField.Interface().(map[string]json.RawMessage)
			extraMap[tc.knownKey] = json.RawMessage(`"SHOULD_NOT_OVERWRITE"`)

			marshaled, err := json.Marshal(elem.Interface())
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}
			var got map[string]json.RawMessage
			if err := json.Unmarshal(marshaled, &got); err != nil {
				t.Fatalf("re-unmarshal: %v", err)
			}
			if string(got["novo"]) != "7" {
				t.Fatalf("unknown field novo lost: %s", marshaled)
			}
			if string(got[tc.knownKey]) == `"SHOULD_NOT_OVERWRITE"` {
				t.Fatalf("Extra overwrote known field %s: %s", tc.knownKey, marshaled)
			}
		})
	}

	// Invalid raw JSON in Properties surfaces the marshal error from marshalWithExtra.
	badRule := FilterRule{Field: "email", Properties: json.RawMessage(`{bad`)}
	if _, err := json.Marshal(badRule); err == nil {
		t.Fatal("expected marshal error for invalid Properties raw JSON")
	}
}

// TestInjectedNewRequestErrors exercises request-construction error paths via
// struct-field injection (no global variables).
func TestInjectedNewRequestErrors(t *testing.T) {
	failReq := func(_ context.Context, _, _ string, _ io.Reader) (*http.Request, error) {
		return nil, errors.New("injected request build failure")
	}

	c, err := NewClient(WithBaseURL("https://mautic.example"), WithRetry(NoRetry()))
	if err != nil {
		t.Fatal(err)
	}
	c.newRequest = failReq

	if _, _, reqErr := c.Users.Self(context.Background()); reqErr == nil {
		t.Fatal("expected doAttempt newRequest error")
	}
	// Passing Fields also exercises mw.WriteField failing once pr is closed immediately.
	if _, _, reqErr := c.Files.Upload(context.Background(), FileDirImages, UploadInput{
		Filename: "a.bin",
		Body:     strings.NewReader("x"),
		Fields:   map[string]string{"subDir": "x"},
	}); reqErr == nil {
		t.Fatal("expected doMultipartUpload newRequest error")
	}
	if _, _, reqErr := c.Themes.Download(context.Background(), "blank", io.Discard, DownloadOptions{}); reqErr == nil {
		t.Fatal("expected doStreamDownload newRequest error")
	}

	ts, err := ClientCredentials(ClientCredentialsConfig{
		TokenURL:     "https://mautic.example/oauth/v2/token",
		ClientID:     "cid",
		ClientSecret: NewSecret("client-secret-123"),
	})
	if err != nil {
		t.Fatal(err)
	}
	ts.(*oauthTokenSource).newRequest = failReq
	if _, err := ts.Token(context.Background()); err == nil {
		t.Fatal("expected postOAuthToken newRequest error")
	}
}
