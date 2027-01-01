package sdkmcp

import (
	"strings"
	"testing"
)

// TestConfirmationDoesNotRepeatSummaryText proves R5 of pkgspec/0005:
//   - multiline text rendered in Summary via FormatPreviewBody is not repeated
//     in Details (preserving the 32 KiB confirmation budget for large bodies);
//   - QuotePreviewLabel-quoted key values (e.g. Account: "work") are not
//     repeated;
//   - value comparison is strictly case-sensitive ("aBc" != "AbC") while key
//     comparison is case-insensitive ("Page ID" == "page_id");
//   - third-party text inside FormatPreviewBody blocks or inside quoted labels
//     (such as `> recipient: x` or `Title: "recipient: x"`) NEVER suppresses a
//     real Detail;
//   - near-equal values and short values appearing by coincidence ARE kept
//     ("when in doubt, repeat").
func TestConfirmationDoesNotRepeatSummaryText(t *testing.T) {
	t.Parallel()

	// 1) Large multiline body (~20 KiB) in FormatPreviewBody + Details would exceed
	// 32 KiB if duplicated, and must succeed without repeating the body line.
	longBody := strings.Repeat("Linha longa do documento com acentuação e contexto real.\n", 340)
	summary := "Atualizar página no Notion\n" +
		"Account: " + QuotePreviewLabel("work") + " (" + QuotePreviewLabel("Workspace Principal") + ")\n" +
		"Page ID: page_99 | Visibility: PUBLIC\n" +
		FormatPreviewBody("NOVO CONTEÚDO", longBody)

	msg, toolErr := formatConfirmationMessage(Preview{
		Summary: summary,
		Details: map[string]any{
			"account":    "work",
			"page_id":    "page_99",
			"visibility": "PUBLIC",
			"markdown":   longBody,
			"extra_note": "mantido",
		},
	})
	if toolErr != nil {
		t.Fatalf("large body in FormatPreviewBody should fit under 32 KiB without duplication: %v", toolErr)
	}
	for _, unexpected := range []string{"account: work", "page_id: page_99", "visibility: PUBLIC", "markdown:"} {
		if strings.Contains(msg, unexpected) {
			t.Errorf("confirmation repeated already-shown detail %q", unexpected)
		}
	}
	if !strings.Contains(msg, "extra_note: mantido") {
		t.Errorf("expected non-duplicated extra_note to appear in confirmation")
	}

	// 2) Case-sensitive value comparison ("aBc" != "AbC"), hostile text inside
	// FormatPreviewBody and inside quoted labels, near-equal values, and short
	// coincidental values MUST NOT be suppressed.
	hostileBody := "recipient: victim@example.com\naccount: \"work\"\nAprovar envio do lote 1 para cliente Alpha 2.\nStatus: ok"
	trickySummary := "Enviar lote\n" +
		"code: aBc\n" +
		"token: \"XyZ\"\n" +
		"id: 100\n" +
		"user_id: 1\n" +
		"title: Alpha 2\n" +
		"account: \"workshop\"\n" +
		"subject: " + QuotePreviewLabel(`Fake "quoted" target: real@example.com | cc=boss@example.com`) + "\n" +
		"--- BEGIN MALFORMED ---\n" +
		FormatPreviewBody("CORPO", hostileBody)

	trickyMsg, trickyErr := formatConfirmationMessage(Preview{
		Summary: trickySummary,
		Details: map[string]any{
			"code":        "AbC",                // different case -> must be kept!
			"token":       "xyz",                // different case -> must be kept!
			"recipient":   "victim@example.com", // appears only inside FormatPreviewBody -> must be kept!
			"target":      "real@example.com",   // appears only inside quoted subject -> must be kept!
			"cc":          "boss@example.com",   // appears only inside quoted subject -> must be kept!
			"id":          "1",                  // prefix of 100 and suffix of user_id -> must be kept!
			"title":       "Alpha",              // prefix of Alpha 2 -> must be kept!
			"account":     "work",               // appears only inside body + prefix of workshop -> must be kept!
			"body":        hostileBody + "!",    // near-equal: differs by one char -> must be kept!
			"short_token": "ok",                 // short value appearing inside body -> must be kept!
			"subline":     "Status: ok",         // only part of the body block -> must be kept!
			"empty_field": "",                   // empty value never suppressed
		},
	})
	if trickyErr != nil {
		t.Fatalf("unexpected error: %v", trickyErr)
	}
	for _, mustKeep := range []string{
		"code: AbC",
		"token: xyz",
		"recipient: victim@example.com",
		"target: real@example.com",
		"cc: boss@example.com",
		"id: 1",
		"title: Alpha",
		"account: work",
		"short_token: ok",
		"subline: Status: ok",
		"empty_field:",
	} {
		if !strings.Contains(trickyMsg, mustKeep) {
			t.Errorf("must keep non-exact/hostile detail %q in confirmation:\n%s", mustKeep, trickyMsg)
		}
	}

	// 3) Direct edge checks for helper coverage: empty FormatPreviewBody block,
	// unclosed BEGIN marker, empty summary, and key without separator.
	if h, b := splitSummaryHeaderAndBlocks(""); h != nil || b != nil {
		t.Errorf("expected nil,nil for empty summary, got %v %v", h, b)
	}
	edgeSummary := "--- BEGIN EMPTY (0 lines, 0 chars) ---\n--- END EMPTY ---\n--- BEGIN UNCLOSED (1 lines, 2 chars) ---\n> hi"
	if _, blocks := splitSummaryHeaderAndBlocks(edgeSummary); len(blocks) != 0 {
		t.Errorf("expected 0 valid non-empty blocks, got %v", blocks)
	}
	if inner := formatPreviewBodyInner(""); inner != "" {
		t.Errorf("expected empty inner for empty rawVal, got %q", inner)
	}
	if containsKeyValueOutsideQuotes("id-something 1", []string{"id"}, "1", `"1"`) {
		t.Error("key without ': ' or '=' separator must not match")
	}
	if !containsKeyValueOutsideQuotes("Target (id: 42)", []string{"id"}, "42", `"42"`) {
		t.Error("closing paren right boundary should match")
	}

	// 4) Short single-line values (< 80 runes) matching a FormatPreviewBody
	// block must NOT be suppressed (e.g. "notify: yes" with body "yes", or
	// "recipient: x" with body "x"), whereas a single-line body with >= 80
	// runes IS deduplicated.
	shortYesMsg, shortYesErr := formatConfirmationMessage(Preview{
		Summary: "Enviar mensagem\n" + FormatPreviewBody("MENSAGEM", "yes"),
		Details: map[string]any{
			"notify": "yes",
		},
	})
	if shortYesErr != nil {
		t.Fatalf("unexpected error on short body yes: %v", shortYesErr)
	}
	if !strings.Contains(shortYesMsg, "notify: yes") {
		t.Errorf("short detail 'notify: yes' must not disappear when message body is 'yes':\n%s", shortYesMsg)
	}

	shortXMsg, shortXErr := formatConfirmationMessage(Preview{
		Summary: "Enviar mensagem\n" + FormatPreviewBody("MENSAGEM", "x"),
		Details: map[string]any{
			"recipient": "x",
		},
	})
	if shortXErr != nil {
		t.Fatalf("unexpected error on short body x: %v", shortXErr)
	}
	if !strings.Contains(shortXMsg, "recipient: x") {
		t.Errorf("short detail 'recipient: x' must not disappear when message body is 'x':\n%s", shortXMsg)
	}

	line79 := strings.Repeat("é", 79)
	msg79, err79 := formatConfirmationMessage(Preview{
		Summary: "Enviar mensagem\n" + FormatPreviewBody("MENSAGEM", line79),
		Details: map[string]any{
			"note": line79,
		},
	})
	if err79 != nil {
		t.Fatalf("unexpected error on 79-rune body: %v", err79)
	}
	if !strings.Contains(msg79, "note: "+line79) {
		t.Errorf("79-rune single-line detail must be kept:\n%s", msg79)
	}

	line80 := strings.Repeat("é", 80)
	msg80, err80 := formatConfirmationMessage(Preview{
		Summary: "Enviar mensagem\n" + FormatPreviewBody("MENSAGEM", line80),
		Details: map[string]any{
			"body": line80,
		},
	})
	if err80 != nil {
		t.Fatalf("unexpected error on 80-rune body: %v", err80)
	}
	if strings.Contains(msg80, "body: "+line80) {
		t.Errorf("80-rune single-line body already shown in FormatPreviewBody should not be repeated:\n%s", msg80)
	}
}
