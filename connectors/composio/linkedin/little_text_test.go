package linkedin

import "testing"

// TestEscapeLittleText verifies escaping of all 15 LinkedIn little text
// reserved characters, empty input, plain Unicode text, and backslashes.
func TestEscapeLittleText(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "empty",
			in:   "",
			want: "",
		},
		{
			name: "plain_unicode_unchanged",
			in:   "Lançamento da versão 2.0 em Go! Café e código.",
			want: "Lançamento da versão 2.0 em Go! Café e código.",
		},
		{
			name: "all_15_reserved_characters",
			in:   `|{}@[]()<>#\*_~`,
			want: `\|\{\}\@\[\]\(\)\<\>\#\\\*\_\~`,
		},
		{
			name: "backslash_escaped_once",
			in:   `C:\projetos\go`,
			want: `C:\\projetos\\go`,
		},
		{
			name: "mixed_prose_and_symbols",
			in:   "Preço (R$ 100) * 2 = 200 | #promo @equipe [ok] {sim} <tag> _sub_ ~til~",
			want: `Preço \(R$ 100\) \* 2 = 200 \| \#promo \@equipe \[ok\] \{sim\} \<tag\> \_sub\_ \~til\~`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := EscapeLittleText(tc.in); got != tc.want {
				t.Fatalf("EscapeLittleText(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}
