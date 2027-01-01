package mautic

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// TestMauticTypesAndNullDecoding verifies FlexInt, ListMap, Timestamp,
// EntityFields, CustomFields flattening, and unknown-field preservation.
func TestMauticTypesAndNullDecoding(t *testing.T) {
	// FlexInt: int, quoted int, empty string, null, invalid.
	var fi FlexInt
	if err := json.Unmarshal([]byte(`42`), &fi); err != nil || fi != 42 {
		t.Fatalf("FlexInt(42) = (%d, %v)", fi, err)
	}
	if err := json.Unmarshal([]byte(`" 99 "`), &fi); err != nil || fi != 99 {
		t.Fatalf("FlexInt(\"99\") = (%d, %v)", fi, err)
	}
	if err := json.Unmarshal([]byte(`""`), &fi); err != nil || fi != 0 {
		t.Fatalf("FlexInt(\"\") = (%d, %v)", fi, err)
	}
	if err := json.Unmarshal([]byte(`null`), &fi); err != nil || fi != 0 {
		t.Fatalf("FlexInt(null) = (%d, %v)", fi, err)
	}
	if err := json.Unmarshal([]byte(`"abc"`), &fi); err == nil {
		t.Fatal("expected error for invalid FlexInt string")
	}
	if err := json.Unmarshal([]byte(`true`), &fi); err == nil {
		t.Fatal("expected error for non-int FlexInt")
	}
	if err := json.Unmarshal([]byte(`"\`), &fi); err == nil {
		t.Fatal("expected error for malformed FlexInt string")
	}

	// ListMap: numeric-keyed object (sorted numerically), alpha-keyed object (sorted lex), array, empty, null, error.
	var lm ListMap[int]
	if err := json.Unmarshal([]byte(`{"10":10,"2":2,"1":1}`), &lm); err != nil {
		t.Fatalf("ListMap numeric object: %v", err)
	}
	if len(lm) != 3 || lm[0] != 1 || lm[1] != 2 || lm[2] != 10 {
		t.Fatalf("numeric sort order = %v, want [1 2 10]", lm)
	}
	if err := json.Unmarshal([]byte(`{"b":2,"a":1}`), &lm); err != nil || len(lm) != 2 || lm[0] != 1 || lm[1] != 2 {
		t.Fatalf("alpha sort order = %v, err=%v", lm, err)
	}
	if err := json.Unmarshal([]byte(`[5,6]`), &lm); err != nil || len(lm) != 2 || lm[0] != 5 {
		t.Fatalf("array = %v, err=%v", lm, err)
	}
	if err := json.Unmarshal([]byte(`{}`), &lm); err != nil || lm != nil {
		t.Fatalf("empty object = %v, err=%v", lm, err)
	}
	if err := json.Unmarshal([]byte(`null`), &lm); err != nil || lm != nil {
		t.Fatalf("null = %v, err=%v", lm, err)
	}
	if err := json.Unmarshal([]byte(`"bad"`), &lm); err == nil {
		t.Fatal("expected error for string ListMap")
	}
	if err := json.Unmarshal([]byte(`["bad"]`), &lm); err == nil {
		t.Fatal("expected error for bad array element")
	}
	if err := json.Unmarshal([]byte(`{"1":"bad"}`), &lm); err == nil {
		t.Fatal("expected error for bad object element")
	}

	// Timestamp: RFC3339, Mautic datetime, date-only, empty, null, invalid, MarshalJSON.
	var ts Timestamp
	for _, raw := range []string{`"2027-01-01T12:00:00+00:00"`, `"2027-01-01 12:00:00"`, `"2027-01-01"`} {
		if err := json.Unmarshal([]byte(raw), &ts); err != nil || ts.IsZero() {
			t.Fatalf("Timestamp(%s) = (%v, %v)", raw, ts, err)
		}
	}
	b, err := json.Marshal(ts)
	if err != nil || !strings.Contains(string(b), "2027-01-01") {
		t.Fatalf("Marshal Timestamp = (%s, %v)", b, err)
	}
	if tsErr := json.Unmarshal([]byte(`""`), &ts); tsErr != nil || !ts.IsZero() {
		t.Fatalf("Timestamp empty = (%v, %v)", ts, tsErr)
	}
	if tsErr := json.Unmarshal([]byte(`null`), &ts); tsErr != nil || !ts.IsZero() {
		t.Fatalf("Timestamp null = (%v, %v)", ts, tsErr)
	}
	bZero, err := json.Marshal(Timestamp{})
	if err != nil || string(bZero) != "null" {
		t.Fatalf("Marshal zero Timestamp = (%s, %v)", bZero, err)
	}
	if tsErr := json.Unmarshal([]byte(`123`), &ts); tsErr == nil {
		t.Fatal("expected error for numeric Timestamp")
	}
	if tsErr := json.Unmarshal([]byte(`"not-a-date"`), &ts); tsErr == nil {
		t.Fatal("expected error for invalid Timestamp string")
	}

	// EntityFields: core + all + PHP empty array + null + helper methods.
	var ef EntityFields
	if efErr := json.Unmarshal([]byte(`{"core":{"email":{"id":1,"alias":"email","value":"ada@example.com"}},"all":{"custom_tier":"pro","num":42},"extra_group":{"k":"v"}}`), &ef); efErr != nil {
		t.Fatalf("EntityFields: %v", efErr)
	}
	if ef.String("custom_tier") != "pro" || ef.String("email") != "ada@example.com" || ef.String("missing") != "" || ef.String("num") != "" {
		t.Fatalf("unexpected EntityFields.String results")
	}
	if len(ef.Extra) != 1 {
		t.Fatalf("expected unknown group preserved in Extra, got %v", ef.Extra)
	}
	var efEmpty EntityFields
	if efErr := json.Unmarshal([]byte(`[]`), &efEmpty); efErr != nil {
		t.Fatalf("EntityFields []: %v", efErr)
	}

	// ContactInput & CompanyInput CustomFields flattening.
	ci := ContactInput{
		Email:        new("ada@example.com"),
		CustomFields: map[string]any{"custom_plan": "founders"},
	}
	rawCI, err := json.Marshal(ci)
	if err != nil || !strings.Contains(string(rawCI), `"custom_plan":"founders"`) || !strings.Contains(string(rawCI), `"email":"ada@example.com"`) {
		t.Fatalf("ContactInput marshal = (%s, %v)", rawCI, err)
	}
	ciPlain, err := json.Marshal(ContactInput{Email: new("a@b.c")})
	if err != nil || !strings.Contains(string(ciPlain), `"email":"a@b.c"`) {
		t.Fatalf("ContactInput plain marshal = (%s, %v)", ciPlain, err)
	}
	co := CompanyInput{
		CompanyName:  new("Promovaweb"),
		CustomFields: map[string]any{"custom_cnpj": "12345"},
	}
	rawCO, err := json.Marshal(co)
	if err != nil || !strings.Contains(string(rawCO), `"custom_cnpj":"12345"`) {
		t.Fatalf("CompanyInput marshal = (%s, %v)", rawCO, err)
	}

	// WebhookInput.Secret & UserPasswordInput use Secret (redacted in %v, revealed on wire).
	whSec := NewSecret("wh-secret-999")
	whIn := WebhookInput{Name: new("H"), Secret: &whSec}
	if strings.Contains(whSec.String(), "wh-secret-999") {
		t.Fatal("secret leaked in String")
	}
	rawWH, err := json.Marshal(whIn)
	if err != nil || !strings.Contains(string(rawWH), `"secret":"wh-secret-999"`) {
		t.Fatalf("WebhookInput marshal = (%s, %v)", rawWH, err)
	}
	pwIn := UserPasswordInput{Password: NewSecret("p1"), Confirm: NewSecret("p1")}
	rawPW, err := json.Marshal(pwIn)
	if err != nil || !strings.Contains(string(rawPW), `"password":"p1"`) || !strings.Contains(string(rawPW), `"confirm":"p1"`) {
		t.Fatalf("UserPasswordInput marshal = (%s, %v)", rawPW, err)
	}

	// Unknown field preservation on Contact.
	var c Contact
	if err := json.Unmarshal([]byte(`{"id":7,"futureField":{"nested":true}}`), &c); err != nil {
		t.Fatalf("Contact unknown field: %v", err)
	}
	if c.ID != 7 || string(c.Extra["futureField"]) != `{"nested":true}` {
		t.Fatalf("Extra not preserved: %+v", c.Extra)
	}
	if err := json.Unmarshal([]byte(`"not-object"`), &c); err == nil {
		t.Fatal("expected error for non-object Contact")
	}
	if err := json.Unmarshal([]byte(`{"id":true}`), &c); err == nil {
		t.Fatal("expected error for wrong field type in Contact")
	}
	_ = time.UTC
}

// TestBatchResultPartialSuccess verifies partial-success batch decoding.
func TestBatchResultPartialSuccess(t *testing.T) {
	resp := &Response{StatusCode: 200, RequestID: "req-batch"}

	// Array-form errors (2 errors to exercise sort comparator).
	arrJSON := json.RawMessage(`{
		"contacts": [{"id": 1}, {"id": 0}, {"id": 0}],
		"statusCodes": [201, 400, 422],
		"errors": [null, {"code": 400, "message": "email invalid", "type": "validation_error"}, {"code": 422, "message": "bad"}]
	}`)
	res, _, err := decodeBatchWithCodec(arrJSON, "contacts", contactCodec().batch, resp)
	if err != nil {
		t.Fatalf("decodeBatch array: %v", err)
	}
	if len(res.Items) != 3 || !res.HasErrors() || len(res.Errors) != 2 || res.Errors[0].Index != 1 || res.Errors[0].StatusCode != 400 {
		t.Fatalf("unexpected array batch result: %+v", res)
	}

	// Object-form errors (index-keyed).
	objJSON := json.RawMessage(`{
		"contacts": {"0": {"id": 1}},
		"statusCodes": {"0": 201, "1": 404},
		"errors": {"1": {"code": 404, "message": "not found"}, "bad": {"code": 500}, "0": {}}
	}`)
	res2, _, err := decodeBatchWithCodec(objJSON, "contacts", contactCodec().batch, resp)
	if err != nil {
		t.Fatalf("decodeBatch object: %v", err)
	}
	if !res2.HasErrors() || len(res2.Errors) != 1 || res2.Errors[0].Index != 1 || res2.Errors[0].StatusCode != 404 {
		t.Fatalf("unexpected object batch result: %+v", res2)
	}

	// Invalid batch JSON returns AcceptedWriteError.
	if _, _, err := decodeBatchWithCodec(json.RawMessage(`{bad`), "contacts", contactCodec().batch, resp); err == nil {
		t.Fatal("expected AcceptedWriteError for bad batch JSON")
	}
	if got := parseBatchErrors(json.RawMessage(`null`), nil, resp); got != nil {
		t.Fatalf("expected nil for null errors, got %v", got)
	}
	if got := parseBatchErrors(json.RawMessage(`[bad`), nil, resp); got != nil {
		t.Fatalf("expected nil for malformed array errors, got %v", got)
	}
	if got := parseBatchErrors(json.RawMessage(`{bad`), nil, resp); got != nil {
		t.Fatalf("expected nil for malformed object errors, got %v", got)
	}
}
