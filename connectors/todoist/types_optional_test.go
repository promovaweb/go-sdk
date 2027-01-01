package todoist

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"
)

// TestPriorityInvertedConstants verifies the inverted Todoist API priority
// constants (Priority1 = 4 .. Priority4 = 1).
func TestPriorityInvertedConstants(t *testing.T) {
	t.Parallel()

	if Priority1 != 4 || Priority2 != 3 || Priority3 != 2 || Priority4 != 1 {
		t.Fatalf("unexpected priority mapping: P1=%d P2=%d P3=%d P4=%d", Priority1, Priority2, Priority3, Priority4)
	}
}

// TestDueFormatsPreserved verifies all three Todoist due date formats are
// classified accurately without silent conversion between them.
func TestDueFormatsPreserved(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		due  Due
		want DueDateFormat
	}{
		{name: "empty", due: Due{}, want: DueDateFormatUnknown},
		{name: "full_day", due: Due{Date: "2027-01-15"}, want: DueDateFormatDate},
		{name: "floating", due: Due{Date: "2027-01-15T09:30:00"}, want: DueDateFormatFloating},
		{name: "fixed_tz_z", due: Due{Date: "2027-01-15T12:30:00Z", Timezone: "America/Sao_Paulo"}, want: DueDateFormatFixedTimezone},
		{name: "fixed_tz_only", due: Due{Date: "2027-01-15T12:30:00", Timezone: "America/Sao_Paulo"}, want: DueDateFormatFixedTimezone},
	}
	for _, tc := range cases {
		if got := tc.due.Format(); got != tc.want {
			t.Errorf("%s: Format() = %q, want %q", tc.name, got, tc.want)
		}
		raw, err := json.Marshal(tc.due)
		if err != nil {
			t.Fatalf("%s: Marshal() error = %v", tc.name, err)
		}
		var round Due
		if err := json.Unmarshal(raw, &round); err != nil {
			t.Fatalf("%s: Unmarshal() error = %v", tc.name, err)
		}
		if round.Date != tc.due.Date || round.Timezone != tc.due.Timezone {
			t.Errorf("%s: round-trip altered due: got %+v, want %+v", tc.name, round, tc.due)
		}
	}
}

// TestOptionalThreeStates verifies omitted, explicit null, and present value
// semantics for Optional[T].
func TestOptionalThreeStates(t *testing.T) {
	t.Parallel()

	type payload struct {
		A Optional[string] `json:"a,omitzero"`
		B Optional[string] `json:"b,omitzero"`
		C Optional[string] `json:"c,omitzero"`
	}

	p := payload{
		B: Null[string](),
		C: Some("hello"),
	}
	if p.A.IsSet() || p.A.IsNull() || !p.A.IsZero() {
		t.Fatalf("unset Optional state wrong: %+v", p.A)
	}
	if _, ok := p.A.Value(); ok {
		t.Fatal("unset Optional.Value() must return false")
	}
	if !p.B.IsSet() || !p.B.IsNull() || p.B.IsZero() {
		t.Fatalf("null Optional state wrong: %+v", p.B)
	}
	if _, ok := p.B.Value(); ok {
		t.Fatal("null Optional.Value() must return false")
	}
	if v, ok := p.C.Value(); !ok || v != "hello" {
		t.Fatalf("Some Optional.Value() = (%q, %v)", v, ok)
	}

	data, err := json.Marshal(p)
	if err != nil {
		t.Fatalf("Marshal() error = %v", err)
	}
	if string(data) != `{"b":null,"c":"hello"}` {
		t.Fatalf("Marshal() = %s, want {\"b\":null,\"c\":\"hello\"}", string(data))
	}

	var back payload
	if err := json.Unmarshal(data, &back); err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}
	if back.A.IsSet() || !back.B.IsNull() {
		t.Fatalf("Unmarshal states wrong: A=%+v B=%+v", back.A, back.B)
	}
	if v, ok := back.C.Value(); !ok || v != "hello" {
		t.Fatalf("Unmarshal C = (%q, %v)", v, ok)
	}

	var bad Optional[int]
	if err := json.Unmarshal([]byte(`"not_int"`), &bad); err == nil {
		t.Fatal("expected error unmarshaling string into Optional[int]")
	}
}

// TestExtraFieldsAndHelpers exercises Extra preservation and error paths in
// unmarshalWithUnknown and marshalWithUnknown.
func TestExtraFieldsAndHelpers(t *testing.T) {
	t.Parallel()

	var ef ExtraFields
	if ef.Extra != nil {
		t.Fatal("expected nil Extra on zero ExtraFields")
	}
	ef.Extra = map[string]json.RawMessage{"x": json.RawMessage(`1`)}
	if string(ef.Extra["x"]) != "1" {
		t.Fatalf("Extra[x] = %s", string(ef.Extra["x"]))
	}

	// Error branches in unmarshalWithUnknown / marshalWithUnknown.
	var task Task
	if err := json.Unmarshal([]byte(`{bad`), &task); err == nil {
		t.Fatal("expected error on invalid JSON")
	}
	if err := json.Unmarshal([]byte(`[]`), &task); err == nil {
		t.Fatal("expected error on array JSON")
	}
	// Exercise collectKnownJSONKeys with embedded struct, "-" tag, and untagged field.
	type Embedded struct {
		// E is an embedded field.
		E string `json:"e"`
	}
	type sample struct {
		*Embedded
		Ignored  string `json:"-"`
		Untagged string
		unexp    string
	}
	_ = sample{unexp: "x"}
	keys := knownJSONKeys(reflect.TypeFor[sample]())
	if _, ok := keys["e"]; !ok {
		t.Fatal("expected embedded key 'e'")
	}
	if _, ok := keys["Untagged"]; !ok {
		t.Fatal("expected untagged key 'Untagged'")
	}

	// marshalWithUnknown error paths (non-marshalable and non-object JSON).
	ef.Extra = map[string]json.RawMessage{"extra": json.RawMessage(`1`)}
	if _, err := marshalWithUnknown(make(chan int), ef); err == nil {
		t.Fatal("expected error marshaling chan")
	}
	if _, err := marshalWithUnknown(123, ef); err == nil {
		t.Fatal("expected error merging unknown fields into non-object JSON")
	}
	// unmarshalWithUnknown when dst accepts array but all map fails.
	var arr []int
	if err := unmarshalWithUnknown([]byte(`[1,2]`), &arr, &ef); err == nil {
		t.Fatal("expected error decoding array into map")
	}
}

// TestDecimalAndFlexStringAndUUID tests Decimal, FlexString, and NewUUID.
func TestDecimalAndFlexStringAndUUID(t *testing.T) {
	t.Parallel()

	var d Decimal
	if err := json.Unmarshal([]byte(`null`), &d); err != nil {
		t.Fatalf("Decimal null error = %v", err)
	}
	if b, err := json.Marshal(d); err != nil || string(b) != "null" {
		t.Fatalf("empty Decimal Marshal = (%s, %v)", string(b), err)
	}
	if err := json.Unmarshal([]byte(`600.50`), &d); err != nil || d != "600.50" {
		t.Fatalf("Decimal number = (%q, %v)", d, err)
	}
	if b, err := json.Marshal(d); err != nil || string(b) != "600.50" {
		t.Fatalf("Decimal Marshal = (%s, %v)", string(b), err)
	}
	if err := json.Unmarshal([]byte(`"12.34"`), &d); err != nil || d != "12.34" {
		t.Fatalf("Decimal string = (%q, %v)", d, err)
	}
	if err := json.Unmarshal([]byte(`"not_a_num"`), &d); err != nil {
		t.Fatalf("Decimal non-numeric string error = %v", err)
	}
	if b, err := json.Marshal(d); err != nil || string(b) != `"not_a_num"` {
		t.Fatalf("Decimal non-numeric Marshal = (%s, %v)", string(b), err)
	}
	if err := json.Unmarshal([]byte(`{}`), &d); err == nil {
		t.Fatal("expected error for object into Decimal")
	}
	if err := json.Unmarshal([]byte(`"bad`), &d); err == nil {
		t.Fatal("expected error for malformed string into Decimal")
	}

	var f FlexString
	if err := json.Unmarshal([]byte(`null`), &f); err != nil {
		t.Fatalf("FlexString null error = %v", err)
	}
	if err := json.Unmarshal([]byte(`30`), &f); err != nil || f != "30" {
		t.Fatalf("FlexString int = (%q, %v)", f, err)
	}
	if err := json.Unmarshal([]byte(`"berry_red"`), &f); err != nil || f != "berry_red" {
		t.Fatalf("FlexString string = (%q, %v)", f, err)
	}
	if b, err := json.Marshal(f); err != nil || string(b) != `"berry_red"` {
		t.Fatalf("FlexString Marshal = (%s, %v)", string(b), err)
	}
	if err := json.Unmarshal([]byte(`{}`), &f); err == nil {
		t.Fatal("expected error for object into FlexString")
	}
	if err := json.Unmarshal([]byte(`"bad`), &f); err == nil {
		t.Fatal("expected error for malformed string into FlexString")
	}

	id, err := NewUUID()
	if err != nil || len(id) != 36 {
		t.Fatalf("NewUUID() = (%q, %v)", id, err)
	}
}

// TestNewUUIDEntropyError exercises randRead failure in NewUUID.
func TestNewUUIDEntropyError(t *testing.T) {
	orig := randRead
	t.Cleanup(func() { randRead = orig })
	randRead = func([]byte) (int, error) {
		return 0, errors.New("entropy unavailable")
	}
	if _, err := NewUUID(); err == nil {
		t.Fatal("expected error when randRead fails")
	}
	if _, err := GeneratePKCE(); err == nil {
		t.Fatal("expected error in GeneratePKCE when randRead fails")
	}
}
