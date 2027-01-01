package asaas

import (
	"encoding/json"
	"errors"
	"math"
	"testing"
)

// TestMoneyParseAndFormat verifies exact decimal parsing and formatting
// without floating-point rounding.
func TestMoneyParseAndFormat(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		text      string
		currency  Currency
		wantMinor int64
		wantStr   string
		wantErr   error
	}{
		{name: "brl standard", text: "129.90", currency: BRL, wantMinor: 12990, wantStr: "129.90"},
		{name: "brl integer", text: "100", currency: BRL, wantMinor: 10000, wantStr: "100.00"},
		{name: "brl negative", text: "-0.01", currency: BRL, wantMinor: -1, wantStr: "-0.01"},
		{name: "brl exponent", text: "1e2", currency: BRL, wantMinor: 10000, wantStr: "100.00"},
		{name: "brl trailing zero", text: "12.500", currency: BRL, wantMinor: 1250, wantStr: "12.50"},
		{name: "jpy zero decimals", text: "500", currency: JPY, wantMinor: 500, wantStr: "500"},
		{name: "kwd three decimals", text: "1.234", currency: KWD, wantMinor: 1234, wantStr: "1.234"},
		{name: "too many decimals", text: "12.345", currency: BRL, wantErr: ErrTooManyDecimals},
		{name: "unknown currency", text: "10.00", currency: Currency("XYZ"), wantErr: ErrUnknownCurrency},
		{name: "empty", text: "", currency: BRL, wantErr: ErrInvalidAmount},
		{name: "overflow", text: "999999999999999999999.00", currency: BRL, wantErr: ErrOverflow},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			m, err := ParseMoney(tc.text, tc.currency)
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("ParseMoney(%q) err = %v, want %v", tc.text, err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseMoney(%q) unexpected err: %v", tc.text, err)
			}
			if m.Minor() != tc.wantMinor {
				t.Fatalf("Minor() = %d, want %d", m.Minor(), tc.wantMinor)
			}
			if m.Currency() != tc.currency {
				t.Fatalf("Currency() = %q, want %q", m.Currency(), tc.currency)
			}
			if m.String() != tc.wantStr {
				t.Fatalf("String() = %q, want %q", m.String(), tc.wantStr)
			}
		})
	}
}

// TestMoneyArithmeticAndSplit verifies Add, Sub, Neg, Compare, and Split
// including overflow, currency mismatch, and cent-preserving division.
func TestMoneyArithmeticAndSplit(t *testing.T) {
	t.Parallel()

	a, err := NewMoney(10000, BRL)
	if err != nil {
		t.Fatalf("NewMoney: %v", err)
	}
	b, _ := NewMoney(2550, BRL)
	usd, _ := NewMoney(100, USD)

	sum, err := a.Add(b)
	if err != nil || sum.Minor() != 12550 {
		t.Fatalf("Add = (%v, %v), want 12550", sum, err)
	}
	diff, err := a.Sub(b)
	if err != nil || diff.Minor() != 7450 {
		t.Fatalf("Sub = (%v, %v), want 7450", diff, err)
	}
	neg, err := b.Neg()
	if err != nil || neg.Minor() != -2550 {
		t.Fatalf("Neg = (%v, %v), want -2550", neg, err)
	}
	if cmp, cmpErr := a.Compare(b); cmpErr != nil || cmp != 1 {
		t.Fatalf("Compare = (%d, %v), want 1", cmp, cmpErr)
	}
	if _, addErr := a.Add(usd); !errors.Is(addErr, ErrCurrencyMismatch) {
		t.Fatalf("Add mismatch err = %v, want ErrCurrencyMismatch", addErr)
	}

	minVal, _ := NewMoney(math.MinInt64, BRL)
	if _, negErr := minVal.Neg(); !errors.Is(negErr, ErrOverflow) {
		t.Fatalf("Neg(MinInt64) err = %v, want ErrOverflow", negErr)
	}
	maxVal, _ := NewMoney(math.MaxInt64, BRL)
	one, _ := NewMoney(1, BRL)
	if _, addErr := maxVal.Add(one); !errors.Is(addErr, ErrOverflow) {
		t.Fatalf("Add overflow err = %v, want ErrOverflow", addErr)
	}

	parts, err := a.Split(3)
	if err != nil {
		t.Fatalf("Split: %v", err)
	}
	wantParts := []int64{3334, 3333, 3333}
	for i, p := range parts {
		if p.Minor() != wantParts[i] {
			t.Fatalf("part[%d] = %d, want %d", i, p.Minor(), wantParts[i])
		}
	}
	if _, splitErr := a.Split(0); !errors.Is(splitErr, ErrInvalidSplit) {
		t.Fatalf("Split(0) err = %v, want ErrInvalidSplit", splitErr)
	}
}

// TestMoneyJSONAndText verifies JSON number encoding/decoding with
// DefaultCurrency (BRL), JSON string MoneyText, object form, and null rejection.
func TestMoneyJSONAndText(t *testing.T) {
	t.Parallel()

	type charge struct {
		Value Money `json:"value"`
	}
	var got charge
	if err := json.Unmarshal([]byte(`{"value":129.90}`), &got); err != nil {
		t.Fatalf("Unmarshal bare number: %v", err)
	}
	if got.Value.Minor() != 12990 || got.Value.Currency() != BRL {
		t.Fatalf("got %+v, want 12990 BRL", got.Value)
	}

	raw, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if string(raw) != `{"value":129.90}` {
		t.Fatalf("Marshal = %s, want {\"value\":129.90}", raw)
	}

	// JSON null is a no-op on Money: leaves a fresh field empty with no
	// invented currency (distinct from 0.00 BRL) and preserves pre-populated
	// values.
	var nullCharge charge
	if nullErr := json.Unmarshal([]byte(`{"value":null}`), &nullCharge); nullErr != nil {
		t.Fatalf("null unmarshal err = %v, want nil", nullErr)
	}
	if nullCharge.Value.Currency() != "" || nullCharge.Value.Minor() != 0 {
		t.Fatalf("null into fresh Money = (%d, %q), want (0, empty currency)", nullCharge.Value.Minor(), nullCharge.Value.Currency())
	}
	m500, _ := NewMoney(500, BRL)
	existingCharge := charge{Value: m500}
	if nullErr := json.Unmarshal([]byte(`{"value":null}`), &existingCharge); nullErr != nil {
		t.Fatalf("null into existing Money err = %v, want nil", nullErr)
	}
	if existingCharge.Value.Minor() != 500 || existingCharge.Value.Currency() != BRL {
		t.Fatalf("null altered existing Money: got (%d, %q), want (500, BRL)", existingCharge.Value.Minor(), existingCharge.Value.Currency())
	}

	var objMoney Money
	if objErr := json.Unmarshal([]byte(`{"amount":"49.90","currency":"USD"}`), &objMoney); objErr != nil {
		t.Fatalf("Unmarshal object: %v", objErr)
	}
	if objMoney.Minor() != 4990 || objMoney.Currency() != USD {
		t.Fatalf("objMoney = %+v, want 4990 USD", objMoney)
	}

	mt := got.Value.MoneyText()
	textJSON, err := json.Marshal(mt)
	if err != nil || string(textJSON) != `"129.90"` {
		t.Fatalf("MoneyText Marshal = (%s, %v), want \"129.90\"", textJSON, err)
	}
	var decodedMT MoneyText
	if mtErr := json.Unmarshal(textJSON, &decodedMT); mtErr != nil || decodedMT.Money().Minor() != 12990 {
		t.Fatalf("MoneyText Unmarshal = (%+v, %v), want 12990", decodedMT, mtErr)
	}

	txt, err := got.Value.MarshalText()
	if err != nil || string(txt) != "129.90" {
		t.Fatalf("MarshalText = (%q, %v), want 129.90", txt, err)
	}
	var fromText Money
	if txtErr := fromText.UnmarshalText(txt); txtErr != nil || fromText.Minor() != 12990 {
		t.Fatalf("UnmarshalText = (%+v, %v), want 12990", fromText, txtErr)
	}
}

// TestMoneyDecodeFloatNoise verifies that JSON decoding rounds binary
// floating-point noise within 1e-6 major units to the nearest cent while still
// rejecting true extra precision such as 10.555, and keeping ParseMoney strict.
func TestMoneyDecodeFloatNoise(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		json      string
		wantMinor int64
	}{
		{`3.1299999999999999`, 313},
		{`-3.1299999999999999`, -313},
		{`10.000000000000002`, 1000},
		{`19.990000000000002`, 1999},
		{`0.0000001`, 0},
		{`{"amount":3.1299999999999999,"currency":"BRL"}`, 313},
	} {
		var m Money
		if err := json.Unmarshal([]byte(tc.json), &m); err != nil {
			t.Fatalf("Unmarshal(%s): %v", tc.json, err)
		}
		if m.Minor() != tc.wantMinor {
			t.Fatalf("Unmarshal(%s) minor = %d, want %d", tc.json, m.Minor(), tc.wantMinor)
		}
	}

	for _, bad := range []string{`10.555`, `10.001`, `10.00001`, `10.000001`} {
		var m Money
		if err := json.Unmarshal([]byte(bad), &m); !errors.Is(err, ErrTooManyDecimals) {
			t.Fatalf("Unmarshal(%s) err = %v, want ErrTooManyDecimals", bad, err)
		}
	}

	// ParseMoney directly never rounds, even for float noise.
	if _, err := ParseMoney("3.1299999999999999", BRL); !errors.Is(err, ErrTooManyDecimals) {
		t.Fatalf("ParseMoney(3.1299999999999999) err = %v, want ErrTooManyDecimals", err)
	}
}
