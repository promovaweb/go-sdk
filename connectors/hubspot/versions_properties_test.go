package hubspot

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// TestAPIVersionsPathAssembly proves that numeric versions (v3/v4) and
// date-based versions (2026-03) place the version token in HubSpot's expected
// URL position and reject invalid version tokens.
func TestAPIVersionsPathAssembly(t *testing.T) {
	t.Parallel()

	if got := strings.Join(crmPath("v3", "objects", "contacts"), "/"); got != "crm/v3/objects/contacts" {
		t.Fatalf("numeric crmPath = %q", got)
	}
	if got := strings.Join(crmPath("2026-03", "objects", "contacts"), "/"); got != "crm/objects/2026-03/contacts" {
		t.Fatalf("date crmPath = %q", got)
	}
	if got := strings.Join(filesPath("v3", "search"), "/"); got != "files/v3/files/search" {
		t.Fatalf("numeric filesPath = %q", got)
	}
	if got := strings.Join(filesPath("2026-03", "search"), "/"); got != "files/files/2026-03/search" {
		t.Fatalf("date filesPath = %q", got)
	}
	if got := strings.Join(associationSchemaPath("v4", "contacts", "companies", "labels"), "/"); got != "crm/associations/v4/contacts/companies/labels" {
		t.Fatalf("associationSchemaPath = %q", got)
	}
	if isDateVersion("2026-ab") || isDateVersion("v3") {
		t.Fatal("isDateVersion accepted non-date version")
	}

	c, err := NewClient(WithAPIVersions(APIVersions{Objects: "2026-03"}))
	if err != nil {
		t.Fatalf("NewClient(WithAPIVersions) error = %v", err)
	}
	if c.versions.Objects != "2026-03" || c.versions.Associations != "v4" {
		t.Fatalf("unexpected versions: %+v", c.versions)
	}

	if _, err := NewClient(WithAPIVersions(APIVersions{Objects: "../bad"})); err == nil {
		t.Fatal("expected error for path traversal version")
	}
	if _, err := NewClient(WithAPIVersions(APIVersions{Files: "v3/extra"})); err == nil {
		t.Fatal("expected error for slash in version")
	}
}

// TestDecimalAndPropertiesTypedAccess proves exact Decimal parsing without
// float64, Properties typed getters/setters (string, decimal, int64, bool,
// RFC 3339, date-only, Unix ms, empty, null), and JSON round-tripping.
func TestDecimalAndPropertiesTypedAccess(t *testing.T) {
	t.Parallel()

	d, err := ParseDecimal("1234.560")
	if err != nil || d.String() != "1234.560" || d.IsZero() {
		t.Fatalf("ParseDecimal() = %q, %v", d.String(), err)
	}
	if r := d.Rat(); r == nil || r.FloatString(3) != "1234.560" {
		t.Fatalf("Rat() = %v", r)
	}
	if (Decimal{}).Rat() != nil || !(Decimal{}).IsZero() {
		t.Fatal("zero Decimal invariant failed")
	}
	for _, bad := range []string{"", "   ", "+", "12.3.4", "1e5", "NaN", "abc"} {
		if _, pErr := ParseDecimal(bad); pErr == nil {
			t.Fatalf("ParseDecimal(%q) unexpectedly succeeded", bad)
		}
	}

	// Decimal JSON marshal/unmarshal (string, number, empty string, null, invalid).
	b, err := json.Marshal(d)
	if err != nil || string(b) != `"1234.560"` {
		t.Fatalf("Marshal(Decimal) = %s, %v", b, err)
	}
	bZero, err := json.Marshal(Decimal{})
	if err != nil || string(bZero) != "null" {
		t.Fatalf("Marshal(zero Decimal) = %s, %v", bZero, err)
	}
	var decFromStr, decFromNum, decFromEmpty, decFromNull Decimal
	if err := json.Unmarshal([]byte(`"-42.75"`), &decFromStr); err != nil || decFromStr.String() != "-42.75" {
		t.Fatalf("Unmarshal string = %q, %v", decFromStr, err)
	}
	if err := json.Unmarshal([]byte(`99.95`), &decFromNum); err != nil || decFromNum.String() != "99.95" {
		t.Fatalf("Unmarshal number = %q, %v", decFromNum, err)
	}
	if err := json.Unmarshal([]byte(`""`), &decFromEmpty); err != nil || !decFromEmpty.IsZero() {
		t.Fatalf("Unmarshal empty = %q, %v", decFromEmpty, err)
	}
	if err := json.Unmarshal([]byte(`null`), &decFromNull); err != nil || !decFromNull.IsZero() {
		t.Fatalf("Unmarshal null = %q, %v", decFromNull, err)
	}
	for _, badJSON := range []string{`"not-a-num"`, `true`, `1e9`} {
		var bad Decimal
		if err := json.Unmarshal([]byte(badJSON), &bad); err == nil {
			t.Fatalf("Unmarshal(%s) unexpectedly succeeded", badJSON)
		}
	}

	// Properties typed helpers.
	p := NewProperties(nil)
	p.Set("email", "ada@example.test")
	p.Set("empty", "")
	p.SetNull("cleared")
	p.SetDecimal("amount", d)
	p.Set("count", "42")
	p.SetBool("active", true)
	p.Set("inactive", "false")
	p.SetTime("rfc3339", time.Date(2027, 1, 1, 12, 30, 0, 0, time.UTC))
	p.Set("millis", "1704112200000")
	p.Set("dateonly", "2027-01-01")
	p.Set("bad_num", "xyz")
	p.Set("bad_bool", "maybe")
	p.Set("bad_time", "not-a-date")

	if raw, ok := p.Raw("empty"); !ok || raw != "" {
		t.Fatalf("Raw(empty) = %q, %v", raw, ok)
	}
	if _, ok := p.String("empty"); ok {
		t.Fatal("String(empty) should return ok=false")
	}
	if _, ok := p.Raw("cleared"); ok {
		t.Fatal("Raw(cleared) should return ok=false")
	}
	if _, ok := (Properties(nil)).Raw("email"); ok {
		t.Fatal("nil Properties.Raw should return false")
	}

	if gotD, ok, err := p.Decimal("amount"); err != nil || !ok || gotD.String() != "1234.560" {
		t.Fatalf("Decimal(amount) = %q, %v, %v", gotD, ok, err)
	}
	if _, ok, err := p.Decimal("empty"); err != nil || ok {
		t.Fatalf("Decimal(empty) = %v, %v", ok, err)
	}
	if _, _, err := p.Decimal("bad_num"); err == nil {
		t.Fatal("Decimal(bad_num) expected error")
	}

	if n, ok, err := p.Int64("count"); err != nil || !ok || n != 42 {
		t.Fatalf("Int64(count) = %d, %v, %v", n, ok, err)
	}
	if _, ok, err := p.Int64("empty"); err != nil || ok {
		t.Fatalf("Int64(empty) = %v, %v", ok, err)
	}
	if _, _, err := p.Int64("bad_num"); err == nil {
		t.Fatal("Int64(bad_num) expected error")
	}

	if v, ok, err := p.Bool("active"); err != nil || !ok || !v {
		t.Fatalf("Bool(active) = %v, %v, %v", v, ok, err)
	}
	if v, ok, err := p.Bool("inactive"); err != nil || !ok || v {
		t.Fatalf("Bool(inactive) = %v, %v, %v", v, ok, err)
	}
	if _, ok, err := p.Bool("empty"); err != nil || ok {
		t.Fatalf("Bool(empty) = %v, %v", ok, err)
	}
	if _, _, err := p.Bool("bad_bool"); err == nil {
		t.Fatal("Bool(bad_bool) expected error")
	}

	if ts, ok, err := p.Time("rfc3339"); err != nil || !ok || ts.Year() != 2027 {
		t.Fatalf("Time(rfc3339) = %v, %v, %v", ts, ok, err)
	}
	if ts, ok, err := p.Time("millis"); err != nil || !ok || ts.UnixMilli() != 1704112200000 {
		t.Fatalf("Time(millis) = %v, %v, %v", ts, ok, err)
	}
	if ts, ok, err := p.Time("dateonly"); err != nil || !ok || ts.Format(time.DateOnly) != "2027-01-01" {
		t.Fatalf("Time(dateonly) = %v, %v, %v", ts, ok, err)
	}
	if _, ok, err := p.Time("empty"); err != nil || ok {
		t.Fatalf("Time(empty) = %v, %v", ok, err)
	}
	if _, _, err := p.Time("bad_time"); err == nil {
		t.Fatal("Time(bad_time) expected error")
	}
}
