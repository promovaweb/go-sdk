package sdkmcp_test

import (
	"encoding/json"
	"math"
	"testing"
	"time"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
)

// TestToolCallTypedArgs verifies all typed argument readers, pointer variants,
// integer bounds, date validation, string slices, and RejectUnusedArgs.
func TestToolCallTypedArgs(t *testing.T) {
	t.Parallel()

	call := sdkmcp.ToolCall{
		Arguments: map[string]any{
			"name":        "  Alice  ",
			"empty":       "   ",
			"bad_str":     123,
			"int_val":     42,
			"int64_val":   int64(99),
			"num_val":     json.Number("12345"),
			"float_int":   float64(7),
			"float_frac":  float64(3.5),
			"float_nan":   math.NaN(),
			"bad_num":     json.Number("12.34"),
			"bad_int":     "abc",
			"bool_true":   true,
			"bool_false":  false,
			"bad_bool":    "true",
			"slice_any":   []any{" a ", " ", "b"},
			"slice_str":   []string{" x ", "", "y"},
			"slice_bad":   []any{"ok", 42},
			"slice_type":  "not-a-slice",
			"date_ok":     "2027-02-15",
			"date_bad":    "2027-02-30",
			"date_type":   12345,
			"nil_field":   nil,
			"unused_flag": true,
		},
	}

	if s, err := call.String("missing"); err != nil || s != "" {
		t.Fatalf("String(missing) = %q, %v", s, err)
	}
	if s, err := call.String("nil_field"); err != nil || s != "" {
		t.Fatalf("String(nil_field) = %q, %v", s, err)
	}
	if s, err := call.String("name"); err != nil || s != "Alice" {
		t.Fatalf("String(name) = %q, %v", s, err)
	}
	if _, err := call.String("bad_str"); err == nil {
		t.Fatal("expected error for bad_str")
	}

	if s, err := call.RequiredString("name"); err != nil || s != "Alice" {
		t.Fatalf("RequiredString(name) = %q, %v", s, err)
	}
	if _, err := call.RequiredString("empty"); err == nil {
		t.Fatal("expected error for empty RequiredString")
	}
	if _, err := call.RequiredString("bad_str"); err == nil {
		t.Fatal("expected error for bad_str RequiredString")
	}

	if p, err := call.StringPtr("missing"); err != nil || p != nil {
		t.Fatalf("StringPtr(missing) = %v, %v", p, err)
	}
	if p, err := call.StringPtr("name"); err != nil || p == nil || *p != "Alice" {
		t.Fatalf("StringPtr(name) = %v, %v", p, err)
	}
	if _, err := call.StringPtr("bad_str"); err == nil {
		t.Fatal("expected error for StringPtr(bad_str)")
	}

	if n, err := call.Int("missing"); err != nil || n != 0 {
		t.Fatalf("Int(missing) = %d, %v", n, err)
	}
	if n, err := call.Int("int_val"); err != nil || n != 42 {
		t.Fatalf("Int(int_val) = %d, %v", n, err)
	}
	if n, err := call.Int("int64_val"); err != nil || n != 99 {
		t.Fatalf("Int(int64_val) = %d, %v", n, err)
	}
	if n, err := call.Int("num_val"); err != nil || n != 12345 {
		t.Fatalf("Int(num_val) = %d, %v", n, err)
	}
	if n, err := call.Int("float_int"); err != nil || n != 7 {
		t.Fatalf("Int(float_int) = %d, %v", n, err)
	}
	for _, k := range []string{"float_frac", "float_nan", "bad_num", "bad_int"} {
		if _, err := call.Int(k); err == nil {
			t.Fatalf("expected error for Int(%s)", k)
		}
	}

	if n, err := call.RequiredInt("int_val"); err != nil || n != 42 {
		t.Fatalf("RequiredInt(int_val) = %d, %v", n, err)
	}
	if _, err := call.RequiredInt("missing"); err == nil {
		t.Fatal("expected error for missing RequiredInt")
	}

	if p, err := call.IntPtr("missing"); err != nil || p != nil {
		t.Fatalf("IntPtr(missing) = %v, %v", p, err)
	}
	if p, err := call.IntPtr("num_val"); err != nil || p == nil || *p != 12345 {
		t.Fatalf("IntPtr(num_val) = %v, %v", p, err)
	}
	if _, err := call.IntPtr("bad_int"); err == nil {
		t.Fatal("expected error for IntPtr(bad_int)")
	}

	if b, err := call.Bool("missing"); err != nil || b {
		t.Fatalf("Bool(missing) = %v, %v", b, err)
	}
	if b, err := call.Bool("bool_true"); err != nil || !b {
		t.Fatalf("Bool(bool_true) = %v, %v", b, err)
	}
	if _, err := call.Bool("bad_bool"); err == nil {
		t.Fatal("expected error for Bool(bad_bool)")
	}

	if b, err := call.RequiredBool("bool_false"); err != nil || b {
		t.Fatalf("RequiredBool(bool_false) = %v, %v", b, err)
	}
	if _, err := call.RequiredBool("missing"); err == nil {
		t.Fatal("expected error for missing RequiredBool")
	}
	if _, err := call.RequiredBool("bad_bool"); err == nil {
		t.Fatal("expected error for bad_bool RequiredBool")
	}

	if p, err := call.BoolPtr("missing"); err != nil || p != nil {
		t.Fatalf("BoolPtr(missing) = %v, %v", p, err)
	}
	if p, err := call.BoolPtr("bool_false"); err != nil || p == nil || *p {
		t.Fatalf("BoolPtr(bool_false) = %v, %v", p, err)
	}
	if _, err := call.BoolPtr("bad_bool"); err == nil {
		t.Fatal("expected error for BoolPtr(bad_bool)")
	}

	if sl, err := call.StringSlice("missing"); err != nil || sl != nil {
		t.Fatalf("StringSlice(missing) = %v, %v", sl, err)
	}
	if sl, err := call.StringSlice("slice_any"); err != nil || len(sl) != 2 || sl[0] != "a" || sl[1] != "b" {
		t.Fatalf("StringSlice(slice_any) = %v, %v", sl, err)
	}
	if sl, err := call.StringSlice("slice_str"); err != nil || len(sl) != 2 || sl[0] != "x" || sl[1] != "y" {
		t.Fatalf("StringSlice(slice_str) = %v, %v", sl, err)
	}
	if _, err := call.StringSlice("slice_bad"); err == nil {
		t.Fatal("expected error for slice_bad")
	}
	if _, err := call.StringSlice("slice_type"); err == nil {
		t.Fatal("expected error for slice_type")
	}

	if _, ok, err := call.Date("missing"); err != nil || ok {
		t.Fatalf("Date(missing) = ok=%v, err=%v", ok, err)
	}
	if _, ok, err := call.Date("empty"); err != nil || ok {
		t.Fatalf("Date(empty) = ok=%v, err=%v", ok, err)
	}
	if d, ok, err := call.Date("date_ok"); err != nil || !ok || d.Format(time.DateOnly) != "2027-02-15" {
		t.Fatalf("Date(date_ok) = %v, %v, %v", d, ok, err)
	}
	if _, _, err := call.Date("date_bad"); err == nil {
		t.Fatal("expected error for date_bad")
	}
	if _, _, err := call.Date("date_type"); err == nil {
		t.Fatal("expected error for date_type")
	}

	if d, err := call.RequiredDate("date_ok"); err != nil || d.Format(time.DateOnly) != "2027-02-15" {
		t.Fatalf("RequiredDate(date_ok) = %v, %v", d, err)
	}
	if _, err := call.RequiredDate("missing"); err == nil {
		t.Fatal("expected error for missing RequiredDate")
	}
	if _, err := call.RequiredDate("date_bad"); err == nil {
		t.Fatal("expected error for date_bad RequiredDate")
	}

	if p, err := call.DatePtr("missing"); err != nil || p != nil {
		t.Fatalf("DatePtr(missing) = %v, %v", p, err)
	}
	if p, err := call.DatePtr("date_ok"); err != nil || p == nil || p.Format(time.DateOnly) != "2027-02-15" {
		t.Fatalf("DatePtr(date_ok) = %v, %v", p, err)
	}
	if _, err := call.DatePtr("date_bad"); err == nil {
		t.Fatal("expected error for DatePtr(date_bad)")
	}

	if err := call.RejectUnusedArgs("create", "missing", "nil_field", "empty"); err != nil {
		t.Fatalf("RejectUnusedArgs unexpected error: %v", err)
	}
	if err := call.RejectUnusedArgs("create", "unused_flag"); err == nil {
		t.Fatal("expected RejectUnusedArgs error for unused_flag")
	}
}
