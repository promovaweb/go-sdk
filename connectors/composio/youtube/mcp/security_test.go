package youtubemcp

import "testing"

// TestDetectUnrequestedVideoChangesEdgeCases covers nil optional booleans and
// nil-to-non-empty tag transitions in detectUnrequestedVideoChanges.
func TestDetectUnrequestedVideoChangesEdgeCases(t *testing.T) {
	before := previewVideo{
		ID:         "vid_edge",
		Title:      "Old",
		Tags:       nil,
		Embeddable: nil,
	}
	after := previewVideo{
		ID:         "vid_edge",
		Title:      "Old",
		Tags:       []string{"added"},
		Embeddable: boolPtr(false),
	}
	changes := detectUnrequestedVideoChanges(before, after, map[string]bool{})
	if len(changes) != 2 {
		t.Fatalf("expected 2 unrequested changes (tags + embeddable), got %d: %+v", len(changes), changes)
	}
	if boolPtrValue(nil) != nil {
		t.Fatal("expected boolPtrValue(nil) == nil")
	}
	if !boolPtrEqual(nil, nil) {
		t.Fatal("expected boolPtrEqual(nil, nil) == true")
	}
}
