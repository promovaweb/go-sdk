package youtubemcp_test

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/composio"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
	youtubemcp "github.com/promovaweb/go-sdk/connectors/composio/youtube/mcp"
)

// confirmAndCall invokes name once to obtain confirm_token and re-invokes it
// with that confirm_token, returning the preview text and the final result.
func confirmAndCall(t *testing.T, h *mcptest.Harness, name string, args map[string]any) (string, toolResult) {
	t.Helper()
	first := callTool(t, h, name, args)
	if first.isError {
		t.Fatalf("preview %s failed unexpectedly: %s", name, first.text)
	}
	var envelope struct {
		ConfirmToken string `json:"confirm_token"`
		Preview      struct {
			Summary string `json:"summary"`
		} `json:"preview"`
	}
	if err := json.Unmarshal([]byte(first.text), &envelope); err != nil || envelope.ConfirmToken == "" {
		t.Fatalf("expected confirm_token from %s, got: %s", name, first.text)
	}
	confirmedArgs := make(map[string]any, len(args)+1)
	for k, v := range args {
		confirmedArgs[k] = v
	}
	confirmedArgs["confirm_token"] = envelope.ConfirmToken
	return envelope.Preview.Summary, callTool(t, h, name, confirmedArgs)
}

// newFullAccessServer builds a *sdkmcp.Server with write, publish, comments,
// and delete enabled for testing confirmation and isolated groups.
func newFullAccessServer(t *testing.T, fake *fakeYouTubeServer) *sdkmcp.Server {
	t.Helper()
	reg := youtubemcp.NewAccountRegistry(youtubemcp.WithCustomHosts())
	if err := reg.Register("local", youtubemcp.Account{
		Alias:              "canal",
		Label:              "Canal Principal",
		APIKey:             composio.NewSecret("ak_test_key"),
		UserID:             "user_alice",
		ConnectedAccountID: "ca_alice_yt",
		BaseURL:            fake.URL(),
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}
	srv, err := youtubemcp.NewServer(
		reg,
		[]sdkmcp.Option{
			sdkmcp.AllowWrite(),
			sdkmcp.AllowDelete(),
			sdkmcp.WithAllGroups(),
			sdkmcp.WithGroups(
				youtubemcp.GroupWrite,
				youtubemcp.GroupPublish,
				youtubemcp.GroupComments,
				youtubemcp.GroupDelete,
			),
		},
		youtubemcp.WithPublish(),
		youtubemcp.WithComments(),
		youtubemcp.WithDelete(),
	)
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	return srv
}

// assertSlugNotExecuted fails the test if slug was sent to the fake server.
func assertSlugNotExecuted(t *testing.T, fake *fakeYouTubeServer, slug string) {
	t.Helper()
	fake.mu.Lock()
	executed := slices.Contains(fake.executedSlugs, slug)
	fake.mu.Unlock()
	if executed {
		t.Fatalf("expected %s NOT to execute", slug)
	}
}

// TestWriteGroupConfirmationAndPreviews covers R5: create_playlist,
// update_playlist (preserving unmodified snippet/status fields),
// add_video_to_playlist, update_video_metadata (preserving unmodified fields,
// refusing foreign-channel videos, text length limits, and no privacy_status).
func TestWriteGroupConfirmationAndPreviews(t *testing.T) {
	fake := newFakeYouTubeServer()
	defer fake.Close()

	h := newTestHarness(t, fake, []sdkmcp.Option{
		sdkmcp.AllowWrite(),
		sdkmcp.WithGroups(youtubemcp.GroupWrite),
	})

	// 1. create_playlist with public warning.
	preview, res := confirmAndCall(t, h, "youtube_create_playlist", map[string]any{
		"title":          "Tutoriais Go",
		"description":    "Série completa",
		"privacy_status": "public",
	})
	if res.isError || !strings.Contains(res.text, `"PL_NEW_1"`) {
		t.Fatalf("create_playlist: isError=%v text=%s", res.isError, res.text)
	}
	if !strings.Contains(preview, "PUBLIC on the internet") {
		t.Fatalf("expected public warning in preview, got: %s", preview)
	}

	// 2. update_playlist: change only title and verify description, defaultLanguage, and podcastStatus are preserved.
	preview, res = confirmAndCall(t, h, "youtube_update_playlist", map[string]any{
		"playlist_id": "PL_001",
		"title":       "Série Go SDK v2",
	})
	if res.isError || !strings.Contains(res.text, `"updated":true`) {
		t.Fatalf("update_playlist: isError=%v text=%s", res.isError, res.text)
	}
	if !strings.Contains(preview, "Série Go SDK") || !strings.Contains(preview, "Série Go SDK v2") {
		t.Fatalf("expected before/after title in preview, got: %s", preview)
	}
	fake.mu.Lock()
	pl := fake.playlists["PL_001"]
	if pl.Snippet["description"] != "Aulas sobre Go" || pl.Snippet["defaultLanguage"] != "pt-BR" {
		fake.mu.Unlock()
		t.Fatalf("playlists.update wiped unmodified snippet fields: %+v", pl.Snippet)
	}
	if pl.Status["podcastStatus"] != "disabled" || pl.Status["privacyStatus"] != "public" {
		fake.mu.Unlock()
		t.Fatalf("playlists.update wiped unmodified status fields: %+v", pl.Status)
	}
	fake.mu.Unlock()

	// 3. add_video_to_playlist resolves both names.
	preview, res = confirmAndCall(t, h, "youtube_add_video_to_playlist", map[string]any{
		"playlist_id": "PL_001",
		"video_id":    "vid_001",
		"position":    0,
	})
	if res.isError || !strings.Contains(res.text, `"PLI_NEW_1"`) {
		t.Fatalf("add_video_to_playlist: isError=%v text=%s", res.isError, res.text)
	}
	if !strings.Contains(preview, "SDKs em Go na Prática") || !strings.Contains(preview, "Série Go SDK v2") {
		t.Fatalf("expected video and playlist titles in preview, got: %s", preview)
	}

	// 4. update_video_metadata: change only title and verify description, category_id, tags, and privacy_status are preserved.
	preview, res = confirmAndCall(t, h, "youtube_update_video_metadata", map[string]any{
		"video_id": "vid_001",
		"title":    "SDKs em Go na Prática (Atualizado)",
	})
	if res.isError || !strings.Contains(res.text, `"updated":true`) {
		t.Fatalf("update_video_metadata: isError=%v text=%s", res.isError, res.text)
	}
	if !strings.Contains(preview, "PUBLIC on the internet") {
		t.Fatalf("expected public video warning in preview, got: %s", preview)
	}
	fake.mu.Lock()
	v := fake.videos["vid_001"]
	if v.Description != "Descrição com streamKey=supersecret123" || v.CategoryID != "28" || !slices.Equal(v.Tags, []string{"golang", "sdk"}) || v.PrivacyStatus != "public" {
		fake.mu.Unlock()
		t.Fatalf("videos.update wiped unmodified fields: %+v", v)
	}
	fake.mu.Unlock()

	// 5. Foreign channel video refused in preview.
	res = callTool(t, h, "youtube_update_video_metadata", map[string]any{
		"video_id": "vid_foreign",
		"title":    "Tentativa em outro canal",
	})
	if !res.isError || !strings.Contains(res.text, "forbidden") {
		t.Fatalf("foreign video update must be forbidden, got isError=%v text=%s", res.isError, res.text)
	}

	// 6. Text length limits: 100 runes accepted with accents (100 'é' = 200 bytes > 100 bytes, valid in runes); 101 runes rejected.
	hundredAccents := strings.Repeat("é", 100)
	res = callTool(t, h, "youtube_update_video_metadata", map[string]any{
		"video_id": "vid_001",
		"title":    hundredAccents,
	})
	if res.isError {
		t.Fatalf("100 accented characters must be accepted (rune count, not byte count): %s", res.text)
	}
	res = callTool(t, h, "youtube_update_video_metadata", map[string]any{
		"video_id": "vid_001",
		"title":    strings.Repeat("é", 101),
	})
	if !res.isError || !strings.Contains(res.text, "invalid_argument") {
		t.Fatalf("101 characters title must fail, got isError=%v text=%s", res.isError, res.text)
	}
	// Description limit is 5000 characters (runes, not bytes): 5000 'é' (10000 bytes) accepted; 5001 rejected.
	res = callTool(t, h, "youtube_update_video_metadata", map[string]any{
		"video_id":    "vid_001",
		"description": strings.Repeat("é", 5000),
	})
	if res.isError {
		t.Fatalf("5000 accented characters description must be accepted (rune count, not byte count): %s", res.text)
	}
	res = callTool(t, h, "youtube_update_video_metadata", map[string]any{
		"video_id":    "vid_001",
		"description": strings.Repeat("é", 5001),
	})
	if !res.isError || !strings.Contains(res.text, "invalid_argument") {
		t.Fatalf("description > 5000 characters must fail, got isError=%v text=%s", res.isError, res.text)
	}
	// '<' and '>' are rejected in both title and description.
	for _, tc := range []struct {
		name string
		args map[string]any
	}{
		{"title <", map[string]any{"video_id": "vid_001", "title": "Aula <Go>"}},
		{"title >", map[string]any{"video_id": "vid_001", "title": "Aula Go > 1"}},
		{"description <", map[string]any{"video_id": "vid_001", "description": "Texto <tag>"}},
		{"description >", map[string]any{"video_id": "vid_001", "description": "Texto -> fim"}},
	} {
		res = callTool(t, h, "youtube_update_video_metadata", tc.args)
		if !res.isError || !strings.Contains(res.text, "invalid_argument") {
			t.Fatalf("%s must be rejected with invalid_argument, got isError=%v text=%s", tc.name, res.isError, res.text)
		}
	}
	// Cannot pass privacy_status to update_video_metadata (additionalProperties: false).
	res = callTool(t, h, "youtube_update_video_metadata", map[string]any{
		"video_id":       "vid_001",
		"title":          "Novo título",
		"privacy_status": "public",
	})
	if !res.isError {
		t.Fatalf("privacy_status must be rejected on update_video_metadata, got: %s", res.text)
	}
}

// TestIsolatedGroupsPublishCommentsAndDelete covers R6, R7, R8: isolated groups
// disabled by default, set_video_privacy (with publishAt preservation/warning
// and foreign video refusal), comments (public warning, uncertain_outcome on
// missing create ID), delete (reply count shown, empty data with successful:true
// accepted), plus AssertRejectsChangedPreview and AssertElicitationShowsFullPreview
// across all four mutation groups.
func TestIsolatedGroupsPublishCommentsAndDelete(t *testing.T) {
	ctx := context.Background()

	// 1. Isolated groups are disabled by default even when WithAllGroups() is passed.
	fakeDefault := newFakeYouTubeServer()
	defer fakeDefault.Close()
	hDefault := newTestHarness(t, fakeDefault, []sdkmcp.Option{
		sdkmcp.AllowWrite(),
		sdkmcp.AllowDelete(),
		sdkmcp.WithAllGroups(),
	})
	tools, err := hDefault.ListTools(ctx)
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}
	for _, tool := range tools {
		switch tool.Name {
		case "youtube_set_video_privacy", "youtube_post_comment", "youtube_reply_comment", "youtube_update_comment",
			"youtube_delete_video", "youtube_delete_playlist", "youtube_delete_playlist_item", "youtube_delete_comment":
			t.Fatalf("isolated tool %s must NOT be exposed without explicit opt-in", tool.Name)
		}
	}

	// 2. Full access server tests for publish, comments, and delete.
	fake := newFakeYouTubeServer()
	defer fake.Close()
	srv := newFullAccessServer(t, fake)
	h, err := mcptest.NewHarness(ctx, srv)
	if err != nil {
		t.Fatalf("NewHarness: %v", err)
	}
	defer func() { _ = h.Close() }()

	// set_video_privacy on scheduled video shows publishAt and preserves metadata.
	preview, res := confirmAndCall(t, h, "youtube_set_video_privacy", map[string]any{
		"video_id":       "vid_scheduled",
		"privacy_status": "public",
	})
	if res.isError || !strings.Contains(res.text, `"updated":true`) {
		t.Fatalf("set_video_privacy: isError=%v text=%s", res.isError, res.text)
	}
	if !strings.Contains(preview, "2027-02-01T18:00:00Z") || !strings.Contains(preview, "PUBLIC on the internet") {
		t.Fatalf("expected publishAt and public warning in preview, got: %s", preview)
	}
	fake.mu.Lock()
	vs := fake.videos["vid_scheduled"]
	if vs.Description != "Vídeo programado para fevereiro" || !slices.Equal(vs.Tags, []string{"release", "go"}) {
		fake.mu.Unlock()
		t.Fatalf("set_video_privacy wiped metadata: %+v", vs)
	}
	fake.mu.Unlock()

	// set_video_privacy refuses video already in target state and foreign video.
	res = callTool(t, h, "youtube_set_video_privacy", map[string]any{
		"video_id":       "vid_001",
		"privacy_status": "public",
	})
	if !res.isError || !strings.Contains(res.text, "invalid_argument") {
		t.Fatalf("same privacy_status must fail, got isError=%v text=%s", res.isError, res.text)
	}
	res = callTool(t, h, "youtube_set_video_privacy", map[string]any{
		"video_id":       "vid_foreign",
		"privacy_status": "private",
	})
	if !res.isError || !strings.Contains(res.text, "forbidden") {
		t.Fatalf("foreign video privacy change must be forbidden, got isError=%v text=%s", res.isError, res.text)
	}

	// post_comment, reply_comment, update_comment.
	preview, res = confirmAndCall(t, h, "youtube_post_comment", map[string]any{
		"video_id": "vid_001",
		"text":     "Comentário público novo",
	})
	if res.isError || !strings.Contains(res.text, `"comment_new_1"`) {
		t.Fatalf("post_comment: isError=%v text=%s", res.isError, res.text)
	}
	if !strings.Contains(preview, "PUBLICLY on the internet") {
		t.Fatalf("expected public warning on post_comment, got: %s", preview)
	}

	preview, res = confirmAndCall(t, h, "youtube_reply_comment", map[string]any{
		"parent_id": "comment_001",
		"text":      "Resposta pública",
	})
	if res.isError || !strings.Contains(res.text, `"reply_new_1"`) {
		t.Fatalf("reply_comment: isError=%v text=%s", res.isError, res.text)
	}
	if !strings.Contains(preview, "Ana Silva") {
		t.Fatalf("expected parent author in preview, got: %s", preview)
	}

	preview, res = confirmAndCall(t, h, "youtube_update_comment", map[string]any{
		"comment_id": "comment_001",
		"text":       "Excelente aula! Atualizado.",
	})
	if res.isError || !strings.Contains(res.text, `"updated":true`) {
		t.Fatalf("update_comment: isError=%v text=%s", res.isError, res.text)
	}
	if !strings.Contains(preview, "Excelente aula!") || !strings.Contains(preview, "Excelente aula! Atualizado.") {
		t.Fatalf("expected before/after comment text in preview, got: %s", preview)
	}

	// Create action without returned ID -> uncertain_outcome (never retried).
	fake.mu.Lock()
	fake.omitCreateID = true
	fake.mu.Unlock()
	_, res = confirmAndCall(t, h, "youtube_post_comment", map[string]any{
		"video_id": "vid_001",
		"text":     "Sem ID na resposta",
	})
	if !res.isError || !strings.Contains(res.text, "uncertain_outcome") {
		t.Fatalf("create without ID must return uncertain_outcome, got isError=%v text=%s", res.isError, res.text)
	}
	fake.mu.Lock()
	fake.omitCreateID = false
	fake.mu.Unlock()

	// delete_comment shows reply count and succeeds with empty data + successful:true.
	preview, res = confirmAndCall(t, h, "youtube_delete_comment", map[string]any{
		"comment_id": "comment_001",
	})
	if res.isError || !strings.Contains(res.text, `"deleted":true`) {
		t.Fatalf("delete_comment: isError=%v text=%s", res.isError, res.text)
	}
	if !strings.Contains(preview, "Replies that will also be permanently deleted: 2") {
		t.Fatalf("expected reply count in delete_comment preview, got: %s", preview)
	}

	// delete_video refuses foreign video, succeeds with empty data + successful:true on own video.
	res = callTool(t, h, "youtube_delete_video", map[string]any{"video_id": "vid_foreign"})
	if !res.isError || !strings.Contains(res.text, "forbidden") {
		t.Fatalf("foreign video delete must be forbidden, got isError=%v text=%s", res.isError, res.text)
	}
	preview, res = confirmAndCall(t, h, "youtube_delete_video", map[string]any{"video_id": "vid_001"})
	if res.isError || !strings.Contains(res.text, `"deleted":true`) {
		t.Fatalf("delete_video: isError=%v text=%s", res.isError, res.text)
	}
	if !strings.Contains(preview, "Views that will be lost: 3200") {
		t.Fatalf("expected view count in delete_video preview, got: %s", preview)
	}

	// delete_playlist_item and delete_playlist succeed with empty data + successful:true.
	_, res = confirmAndCall(t, h, "youtube_delete_playlist_item", map[string]any{
		"playlist_id":      "PL_001",
		"playlist_item_id": "PLI_001",
	})
	if res.isError || !strings.Contains(res.text, `"deleted":true`) {
		t.Fatalf("delete_playlist_item: isError=%v text=%s", res.isError, res.text)
	}
	_, res = confirmAndCall(t, h, "youtube_delete_playlist", map[string]any{"playlist_id": "PL_001"})
	if res.isError || !strings.Contains(res.text, `"deleted":true`) {
		t.Fatalf("delete_playlist: isError=%v text=%s", res.isError, res.text)
	}

	// 3. AssertRejectsChangedPreview across ALL 4 groups (write, publish, comments, delete).
	t.Run("changed_preview_write", func(t *testing.T) {
		f := newFakeYouTubeServer()
		defer f.Close()
		s := newFullAccessServer(t, f)
		mcptest.AssertRejectsChangedPreview(ctx, t, s, mcptest.ChangedPreviewConfig{
			Tool:      "youtube_update_video_metadata",
			Arguments: map[string]any{"video_id": "vid_001", "title": "Novo Título"},
			Mutate: func() {
				f.mu.Lock()
				f.videos["vid_001"].Title = "Título Alterado Concorrentemente"
				f.mu.Unlock()
			},
			VerifyNotExecuted: func() { assertSlugNotExecuted(t, f, "YOUTUBE_UPDATE_VIDEO") },
		})
	})

	t.Run("changed_preview_publish", func(t *testing.T) {
		f := newFakeYouTubeServer()
		defer f.Close()
		s := newFullAccessServer(t, f)
		mcptest.AssertRejectsChangedPreview(ctx, t, s, mcptest.ChangedPreviewConfig{
			Tool:      "youtube_set_video_privacy",
			Arguments: map[string]any{"video_id": "vid_scheduled", "privacy_status": "public"},
			Mutate: func() {
				f.mu.Lock()
				f.videos["vid_scheduled"].Title = "Outro Vídeo Antes da Confirmação"
				f.mu.Unlock()
			},
			VerifyNotExecuted: func() { assertSlugNotExecuted(t, f, "YOUTUBE_UPDATE_VIDEO") },
		})
	})

	t.Run("changed_preview_comments", func(t *testing.T) {
		f := newFakeYouTubeServer()
		defer f.Close()
		s := newFullAccessServer(t, f)
		mcptest.AssertRejectsChangedPreview(ctx, t, s, mcptest.ChangedPreviewConfig{
			Tool:      "youtube_update_comment",
			Arguments: map[string]any{"comment_id": "comment_001", "text": "Texto revisado"},
			Mutate: func() {
				f.mu.Lock()
				f.commentText = "Texto editado em outra aba"
				f.mu.Unlock()
			},
			VerifyNotExecuted: func() { assertSlugNotExecuted(t, f, "YOUTUBE_UPDATE_COMMENT") },
		})
	})

	t.Run("changed_preview_delete", func(t *testing.T) {
		f := newFakeYouTubeServer()
		defer f.Close()
		s := newFullAccessServer(t, f)
		mcptest.AssertRejectsChangedPreview(ctx, t, s, mcptest.ChangedPreviewConfig{
			Tool:      "youtube_delete_comment",
			Arguments: map[string]any{"comment_id": "comment_001"},
			Mutate: func() {
				f.mu.Lock()
				f.commentReplyCount = 17
				f.mu.Unlock()
			},
			VerifyNotExecuted: func() { assertSlugNotExecuted(t, f, "YOUTUBE_DELETE_COMMENT") },
		})
	})

	// 4. AssertElicitationShowsFullPreview across ALL 4 groups (write, publish, comments, delete).
	longTail := "CLAUSULA-FINAL-VISIVEL-7788"
	longBody := strings.Repeat("Conteúdo completo da descrição do canal. ", 15) + longTail

	t.Run("elicitation_write", func(t *testing.T) {
		f := newFakeYouTubeServer()
		defer f.Close()
		s := newFullAccessServer(t, f)
		mcptest.AssertElicitationShowsFullPreview(ctx, t, s, mcptest.FullElicitationConfig{
			Tool: "youtube_update_video_metadata",
			Arguments: map[string]any{
				"video_id":    "vid_001",
				"description": longBody,
			},
			ExpectedSubstrings: []string{"SDKs em Go na Prática", longTail},
			VerifyNotExecuted:  func() { assertSlugNotExecuted(t, f, "YOUTUBE_UPDATE_VIDEO") },
		})
	})

	t.Run("elicitation_publish", func(t *testing.T) {
		f := newFakeYouTubeServer()
		defer f.Close()
		s := newFullAccessServer(t, f)
		mcptest.AssertElicitationShowsFullPreview(ctx, t, s, mcptest.FullElicitationConfig{
			Tool: "youtube_set_video_privacy",
			Arguments: map[string]any{
				"video_id":       "vid_scheduled",
				"privacy_status": "public",
			},
			ExpectedSubstrings: []string{"Lançamento Agendado", "2027-02-01T18:00:00Z", "PUBLIC on the internet"},
			VerifyNotExecuted:  func() { assertSlugNotExecuted(t, f, "YOUTUBE_UPDATE_VIDEO") },
		})
	})

	t.Run("elicitation_comments", func(t *testing.T) {
		f := newFakeYouTubeServer()
		defer f.Close()
		s := newFullAccessServer(t, f)
		mcptest.AssertElicitationShowsFullPreview(ctx, t, s, mcptest.FullElicitationConfig{
			Tool: "youtube_post_comment",
			Arguments: map[string]any{
				"video_id": "vid_001",
				"text":     longBody,
			},
			ExpectedSubstrings: []string{"SDKs em Go na Prática", "PUBLICLY on the internet", longTail},
			VerifyNotExecuted:  func() { assertSlugNotExecuted(t, f, "YOUTUBE_POST_COMMENT") },
		})
	})

	t.Run("elicitation_delete", func(t *testing.T) {
		f := newFakeYouTubeServer()
		defer f.Close()
		s := newFullAccessServer(t, f)
		mcptest.AssertElicitationShowsFullPreview(ctx, t, s, mcptest.FullElicitationConfig{
			Tool: "youtube_delete_comment",
			Arguments: map[string]any{
				"comment_id": "comment_001",
			},
			ExpectedSubstrings: []string{"PERMANENTLY DELETE", "Ana Silva", "Replies that will also be permanently deleted: 2"},
			VerifyNotExecuted:  func() { assertSlugNotExecuted(t, f, "YOUTUBE_DELETE_COMMENT") },
		})
	})
}

// TestAllWriteAndDeletePreviewsCoverInputSchema proves that every write,
// publish, comments, and delete tool surfaces every InputSchema property in its
// confirmation preview with mutation-sensitive values.
func TestAllWriteAndDeletePreviewsCoverInputSchema(t *testing.T) {
	t.Parallel()

	fake := newFakeYouTubeServer()
	defer fake.Close()

	reg := youtubemcp.NewAccountRegistry(youtubemcp.WithCustomHosts())
	if err := reg.Register("local", youtubemcp.Account{
		Alias:              "canal",
		Label:              "Canal Principal",
		APIKey:             composio.NewSecret("ak_local_test"),
		UserID:             "user_alice",
		ConnectedAccountID: "ca_alice_yt",
		BaseURL:            fake.URL(),
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}

	mod := youtubemcp.Module(
		reg,
		youtubemcp.WithPublish(),
		youtubemcp.WithComments(),
		youtubemcp.WithDelete(),
	)

	mcptest.AssertPreviewCoversInputSchema(context.Background(), t, mod, mcptest.PreviewCoverageConfig{
		Variants: map[string][]mcptest.PreviewVariant{
			"create_playlist": {{
				Account: "canal",
				Arguments: map[string]any{
					"title":          "Playlist Nova",
					"description":    "Descrição da playlist",
					"privacy_status": "public",
				},
				AlternateArguments: map[string]any{"title": "Playlist Alternativa"},
				Expect: map[string]string{
					"title":          "Playlist Nova",
					"description":    "Descrição da playlist",
					"privacy_status": "public",
				},
			}},
			"update_playlist": {{
				Account: "canal",
				Arguments: map[string]any{
					"playlist_id":    "PL_001",
					"title":          "Playlist Editada",
					"description":    "Nova descrição",
					"privacy_status": "unlisted",
				},
				AlternateArguments: map[string]any{"title": "Outra Playlist"},
				Expect: map[string]string{
					"playlist_id":    "PL_001",
					"title":          "Playlist Editada",
					"description":    "Nova descrição",
					"privacy_status": "unlisted",
				},
			}},
			"add_video_to_playlist": {{
				Account: "canal",
				Arguments: map[string]any{
					"playlist_id": "PL_001",
					"video_id":    "vid_001",
					"position":    2,
				},
				AlternateArguments: map[string]any{"position": 3},
				Expect: map[string]string{
					"playlist_id": "PL_001",
					"video_id":    "vid_001",
					"position":    "Position: 2",
				},
			}},
			"update_video_metadata": {{
				Account: "canal",
				Arguments: map[string]any{
					"video_id":    "vid_001",
					"title":       "Título Novo",
					"description": "Descrição Nova",
					"category_id": "27",
					"tags":        []any{"go", "mcp"},
				},
				AlternateArguments: map[string]any{"title": "Outro Título"},
				Expect: map[string]string{
					"video_id":    "vid_001",
					"title":       "Título Novo",
					"description": "Descrição Nova",
					"category_id": "27",
					"tags":        "mcp",
				},
			}},
			"set_video_privacy": {{
				Account: "canal",
				Arguments: map[string]any{
					"video_id":       "vid_scheduled",
					"privacy_status": "public",
				},
				AlternateArguments: map[string]any{"privacy_status": "unlisted"},
				Expect: map[string]string{
					"video_id":       "vid_scheduled",
					"privacy_status": "Privacy: private -> public",
				},
			}},
			"post_comment": {{
				Account: "canal",
				Arguments: map[string]any{
					"video_id": "vid_001",
					"text":     "Ótimo conteúdo",
				},
				AlternateArguments: map[string]any{"text": "Outro comentário"},
				Expect: map[string]string{
					"video_id": "vid_001",
					"text":     "Ótimo conteúdo",
				},
			}},
			"reply_comment": {{
				Account: "canal",
				Arguments: map[string]any{
					"parent_id": "comment_001",
					"text":      "Obrigado pelo feedback",
				},
				AlternateArguments: map[string]any{"text": "Outra resposta"},
				Expect: map[string]string{
					"parent_id": "comment_001",
					"text":      "Obrigado pelo feedback",
				},
			}},
			"update_comment": {{
				Account: "canal",
				Arguments: map[string]any{
					"comment_id": "comment_001",
					"text":       "Comentário revisado",
				},
				AlternateArguments: map[string]any{"text": "Outro texto"},
				Expect: map[string]string{
					"comment_id": "comment_001",
					"text":       "Comentário revisado",
				},
			}},
			"delete_video": {{
				Account:   "canal",
				Arguments: map[string]any{"video_id": "vid_001"},
				Expect:    map[string]string{"video_id": "vid_001"},
			}},
			"delete_playlist": {{
				Account:   "canal",
				Arguments: map[string]any{"playlist_id": "PL_001"},
				Expect:    map[string]string{"playlist_id": "PL_001"},
			}},
			"delete_playlist_item": {{
				Account: "canal",
				Arguments: map[string]any{
					"playlist_id":      "PL_001",
					"playlist_item_id": "PLI_001",
				},
				Expect: map[string]string{
					"playlist_id":      "PL_001",
					"playlist_item_id": "PLI_001",
				},
			}},
			"delete_comment": {{
				Account:   "canal",
				Arguments: map[string]any{"comment_id": "comment_001"},
				Expect:    map[string]string{"comment_id": "comment_001"},
			}},
		},
	})
}

// TestVideoUpdateUnrequestedChangesAndValidation covers R5 and R6:
// update_video_metadata never sends privacy_status; previews list current
// uncontrolled settings and ask to check YouTube Studio without promising
// preservation; post-update re-read reports unrequested changes (and tolerates
// re-read failures without failing the update); description uses character
// limits and rejects '<' and '>'.
func TestVideoUpdateUnrequestedChangesAndValidation(t *testing.T) {
	ctx := context.Background()
	fake := newFakeYouTubeServer()
	defer fake.Close()

	srv := newFullAccessServer(t, fake)
	h, err := mcptest.NewHarness(ctx, srv)
	if err != nil {
		t.Fatalf("NewHarness: %v", err)
	}
	defer func() { _ = h.Close() }()

	// 1. update_video_metadata omits privacy_status, shows uncontrolled settings
	// in preview, and reports default_audio_language reset in unrequested_changes.
	preview, res := confirmAndCall(t, h, "youtube_update_video_metadata", map[string]any{
		"video_id": "vid_001",
		"title":    "Título Revisado",
	})
	if res.isError || !strings.Contains(res.text, `"updated":true`) {
		t.Fatalf("update_video_metadata failed: isError=%v text=%s", res.isError, res.text)
	}
	for _, want := range []string{
		"license: creativeCommon",
		"embeddable: true",
		"publicStatsViewable: true",
		"defaultAudioLanguage: pt-BR",
		"YouTube Studio",
	} {
		if !strings.Contains(preview, want) {
			t.Fatalf("update_video_metadata preview missing %q:\n%s", want, preview)
		}
	}
	if strings.Contains(preview, "will be preserved") {
		t.Fatalf("preview must not promise preservation of uncontrolled fields:\n%s", preview)
	}

	fake.mu.Lock()
	lastArgs := fake.lastArguments["YOUTUBE_UPDATE_VIDEO"]
	v1 := fake.videos["vid_001"]
	if _, sentPrivacy := lastArgs["privacy_status"]; sentPrivacy {
		fake.mu.Unlock()
		t.Fatalf("update_video_metadata must NOT send privacy_status, sent args: %+v", lastArgs)
	}
	if v1.License != "creativeCommon" || !v1.Embeddable || !v1.PublicStatsViewable {
		fake.mu.Unlock()
		t.Fatalf("omitting privacy_status should keep status fields intact on fake server: %+v", v1)
	}
	fake.mu.Unlock()

	if !strings.Contains(res.text, `"post_update_check":"ok"`) ||
		!strings.Contains(res.text, `"default_audio_language"`) ||
		!strings.Contains(res.text, `"pt-BR"`) ||
		!strings.Contains(res.text, `"en-US"`) {
		t.Fatalf("expected unrequested default_audio_language change in response, got: %s", res.text)
	}

	// 2. set_video_privacy lists uncontrolled settings including publishAt and
	// reports unrequested resets of license, embeddable, public_stats_viewable,
	// and default_audio_language.
	preview, res = confirmAndCall(t, h, "youtube_set_video_privacy", map[string]any{
		"video_id":       "vid_scheduled",
		"privacy_status": "unlisted",
	})
	if res.isError || !strings.Contains(res.text, `"updated":true`) {
		t.Fatalf("set_video_privacy failed: isError=%v text=%s", res.isError, res.text)
	}
	for _, want := range []string{
		"license: creativeCommon",
		"embeddable: true",
		"publicStatsViewable: true",
		"defaultAudioLanguage: pt-BR",
		"publishAt: 2027-02-01T18:00:00Z",
		"YouTube Studio",
	} {
		if !strings.Contains(preview, want) {
			t.Fatalf("set_video_privacy preview missing %q:\n%s", want, preview)
		}
	}
	if strings.Contains(preview, "will be preserved") {
		t.Fatalf("set_video_privacy preview must not promise preservation:\n%s", preview)
	}
	for _, field := range []string{`"license"`, `"embeddable"`, `"public_stats_viewable"`, `"default_audio_language"`} {
		if !strings.Contains(res.text, field) {
			t.Fatalf("expected unrequested change for %s in set_video_privacy response, got: %s", field, res.text)
		}
	}

	// 3. Post-update re-read failure must NOT turn a completed edit into an error.
	fake.mu.Lock()
	fake.failGetVideoAfterUpdate = true
	fake.mu.Unlock()
	_, res = confirmAndCall(t, h, "youtube_update_video_metadata", map[string]any{
		"video_id": "vid_001",
		"title":    "Título Com Releitura Falhando",
	})
	if res.isError || !strings.Contains(res.text, `"updated":true`) || !strings.Contains(res.text, `"post_update_check":"failed"`) {
		t.Fatalf("re-read failure must not fail update, got isError=%v text=%s", res.isError, res.text)
	}

	// 4. Unrequested tags wipe reported as empty slice (not null).
	fake.mu.Lock()
	fake.dropTagsOnUpdate = true
	fake.mu.Unlock()
	_, res = confirmAndCall(t, h, "youtube_update_video_metadata", map[string]any{
		"video_id": "vid_001",
		"title":    "Título Com Tags Apagadas",
	})
	if res.isError || !strings.Contains(res.text, `"field":"tags"`) {
		t.Fatalf("expected unrequested tags change in response, got isError=%v text=%s", res.isError, res.text)
	}
	// Also test transition from nil tags to non-empty tags in post-update check.
	fake.mu.Lock()
	fake.dropTagsOnUpdate = false
	fake.videos["vid_001"].Tags = nil
	fake.mu.Unlock()
	_, res = confirmAndCall(t, h, "youtube_set_video_privacy", map[string]any{
		"video_id":       "vid_001",
		"privacy_status": "unlisted",
	})
	if res.isError || !strings.Contains(res.text, `"updated":true`) {
		t.Fatalf("set_video_privacy on nil tags failed: isError=%v text=%s", res.isError, res.text)
	}
}
