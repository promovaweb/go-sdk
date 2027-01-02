package comments

import (
	"bytes"
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"io"
	"io/fs"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/runtime/events"
)

func tenantCtx(t *testing.T, tenantID string) context.Context {
	t.Helper()
	ctx, err := tenant.WithTenant(context.Background(), tenantID)
	if err != nil {
		t.Fatalf("WithTenant: %v", err)
	}
	return ctx
}

func TestRenderMarkdownHTML_AntiXSSAndFeatures(t *testing.T) {
	t.Run("blocks script tags and dangerous URLs", func(t *testing.T) {
		md := `<script>alert("xss")</script>
<img src=x onerror=alert(1)>
[click](javascript:alert(1))
[data](data:text/html,<script>alert(1)</script>)
![evil](javascript:alert(2))
[safe](https://example.com/docs)`

		got := RenderMarkdownHTML(md)
		if strings.Contains(got, "<script>") {
			t.Fatalf("raw <script> leaked into HTML: %s", got)
		}
		if strings.Contains(got, "onerror=") && strings.Contains(got, "<img src=x") {
			t.Fatalf("raw <img> tag leaked into HTML: %s", got)
		}
		if strings.Contains(got, "javascript:") {
			t.Fatalf("javascript: scheme leaked into HTML: %s", got)
		}
		if strings.Contains(got, "data:text/html") {
			t.Fatalf("data: scheme leaked into HTML: %s", got)
		}
		if !strings.Contains(got, `<a href="https://example.com/docs" rel="noopener noreferrer">safe</a>`) {
			t.Fatalf("expected safe link in HTML, got: %s", got)
		}
	})

	t.Run("renders headings, formatting, code, quotes, lists, images", func(t *testing.T) {
		md := strings.Join([]string{
			"# Title",
			"## Subtitle",
			"Hello **bold**, *italic*, ~~strike~~, `inline <tag>`.",
			"",
			"> Quoted line",
			"",
			"- item 1",
			"- item 2",
			"",
			"1. first",
			"2. second",
			"",
			"```go",
			"fmt.Println(\"<a>\")",
			"```",
			"",
			"![logo](https://example.com/logo.png)",
		}, "\n")

		got := RenderMarkdownHTML(md)
		wantSnippets := []string{
			"<h1>Title</h1>",
			"<h2>Subtitle</h2>",
			"<strong>bold</strong>",
			"<em>italic</em>",
			"<del>strike</del>",
			"<code>inline &lt;tag&gt;</code>",
			"<blockquote><p>Quoted line</p></blockquote>",
			"<ul>\n<li>item 1</li>\n<li>item 2</li>\n</ul>",
			"<ol>\n<li>first</li>\n<li>second</li>\n</ol>",
			`<pre><code class="language-go">fmt.Println(&#34;&lt;a&gt;&#34;)</code></pre>`,
			`<img src="https://example.com/logo.png" alt="logo">`,
		}
		for _, want := range wantSnippets {
			if !strings.Contains(got, want) {
				t.Errorf("expected %q in rendered HTML:\n%s", want, got)
			}
		}
	})
}

func TestExtractMentions(t *testing.T) {
	md := "Hey @alice and @bob.smith, cc @ALICE! Ignore email foo@bar.com, `@ignored`, and:\n```\n@fenced\n```\nAlso @charlie."
	got := ExtractMentions(md)
	want := []string{"alice", "bob.smith", "charlie"}
	if !slices.Equal(got, want) {
		t.Fatalf("ExtractMentions() = %v, want %v", got, want)
	}
}

type fakeUploader struct {
	mu      sync.Mutex
	uploads []AttachmentUpload
}

func (u *fakeUploader) Upload(_ context.Context, tenantID string, up AttachmentUpload) (Attachment, error) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.uploads = append(u.uploads, up)
	return Attachment{
		Filename:       up.Filename,
		MIMEType:       up.MIMEType,
		Kind:           up.Kind,
		ByteSize:       up.ByteSize,
		StorageKey:     tenantID + "/" + up.Filename,
		URL:            "https://cdn.example.com/" + tenantID + "/" + up.Filename,
		ChecksumSHA256: "abc123",
	}, nil
}

func TestService_AttachmentsAndLimit(t *testing.T) {
	uploader := &fakeUploader{}
	svc := NewService(
		NewMemoryStore(),
		WithUploader(uploader),
		WithMaxAttachmentBytes(1024),
	)
	ctx := tenantCtx(t, "acme")
	target := Target{Type: "task", ID: "t-1"}

	// Exceeding limit fails.
	_, err := svc.Create(ctx, CreateInput{
		Target:   target,
		AuthorID: "u-1",
		Body:     "too big",
		Uploads: []AttachmentUpload{{
			Filename: "video.mp4",
			MIMEType: "video/mp4",
			Kind:     AttachmentVideo,
			ByteSize: 2048,
			Body:     bytes.NewReader(make([]byte, 10)),
		}},
	})
	if !errors.Is(err, ErrAttachmentTooLarge) {
		t.Fatalf("expected ErrAttachmentTooLarge, got %v", err)
	}

	// Valid upload succeeds.
	c, err := svc.Create(ctx, CreateInput{
		Target:   target,
		AuthorID: "u-1",
		Body:     "see image",
		Uploads: []AttachmentUpload{{
			Filename: "shot.png",
			MIMEType: "image/png",
			Kind:     AttachmentImage,
			ByteSize: 512,
			Body:     bytes.NewReader([]byte("pngdata")),
		}},
	})
	if err != nil {
		t.Fatalf("Create with upload: %v", err)
	}
	if len(c.Attachments) != 1 || c.Attachments[0].StorageKey != "acme/shot.png" {
		t.Fatalf("unexpected attachments: %+v", c.Attachments)
	}
}

func TestService_ThreadsReactionsEditsSoftDeleteAndEvents(t *testing.T) {
	bus := events.NewBus()
	defer bus.Close()

	now := time.Date(2027, 1, 2, 10, 0, 0, 0, time.UTC)
	svc := NewService(
		NewMemoryStore(),
		WithEventBus(bus),
		WithClock(func() time.Time {
			now = now.Add(time.Second)
			return now
		}),
	)

	ctx := tenantCtx(t, "acme")
	ctx = identity.WithActor(ctx, identity.Actor{
		ID:   "user-1",
		Type: identity.TypeUser,
		Name: "Ana",
	})

	sub, err := bus.Subscribe(ctx, "comment.*")
	if err != nil {
		t.Fatalf("Subscribe: %v", err)
	}
	defer sub.Close()

	target := Target{Type: "deal", ID: "deal-99"}
	root, err := svc.Create(ctx, CreateInput{
		Target: target,
		Body:   "Hello @bob, check **this**!",
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if root.AuthorID != "user-1" || root.AuthorName != "Ana" {
		t.Fatalf("expected actor identity, got %s / %s", root.AuthorID, root.AuthorName)
	}
	if !slices.Equal(root.Mentions, []string{"bob"}) {
		t.Fatalf("unexpected mentions: %v", root.Mentions)
	}

	// Reply and nested reply.
	r1, err := svc.Reply(ctx, root.ID, CreateInput{Body: "First reply"})
	if err != nil {
		t.Fatalf("Reply 1: %v", err)
	}
	if r1.ParentID != root.ID || r1.RootID != root.ID {
		t.Fatalf("unexpected thread links: parent=%s root=%s", r1.ParentID, r1.RootID)
	}

	r2, err := svc.Reply(ctx, r1.ID, CreateInput{Body: "Nested reply"})
	if err != nil {
		t.Fatalf("Reply 2: %v", err)
	}
	if r2.ParentID != r1.ID || r2.RootID != root.ID {
		t.Fatalf("unexpected nested links: parent=%s root=%s", r2.ParentID, r2.RootID)
	}

	gotRoot, err := svc.Get(ctx, root.ID)
	if err != nil {
		t.Fatalf("Get root: %v", err)
	}
	if gotRoot.ReplyCount != 2 {
		t.Fatalf("expected root ReplyCount=2, got %d", gotRoot.ReplyCount)
	}

	// Idempotent reactions.
	c, err := svc.AddReaction(ctx, root.ID, "👍", "user-1")
	if err != nil {
		t.Fatalf("AddReaction 1: %v", err)
	}
	c, err = svc.AddReaction(ctx, root.ID, "👍", "user-1")
	if err != nil {
		t.Fatalf("AddReaction 2 (idempotent): %v", err)
	}
	if len(c.Reactions) != 1 || c.Reactions[0].Count != 1 {
		t.Fatalf("expected idempotent reaction count 1, got %+v", c.Reactions)
	}
	c, err = svc.RemoveReaction(ctx, root.ID, "👍", "user-1")
	if err != nil {
		t.Fatalf("RemoveReaction: %v", err)
	}
	if len(c.Reactions) != 0 {
		t.Fatalf("expected 0 reactions after removal, got %+v", c.Reactions)
	}

	// Edit records EditHistory.
	edited, err := svc.Edit(ctx, root.ID, EditInput{Body: "Updated with @carol"})
	if err != nil {
		t.Fatalf("Edit: %v", err)
	}
	if len(edited.EditHistory) != 1 || edited.EditHistory[0].BodyMarkdown != "Hello @bob, check **this**!" {
		t.Fatalf("unexpected EditHistory: %+v", edited.EditHistory)
	}

	// Pin / Unpin / Resolve / Reopen.
	pinned, err := svc.Pin(ctx, root.ID)
	if err != nil || !pinned.Pinned {
		t.Fatalf("Pin failed: %v %+v", err, pinned)
	}
	resolved, err := svc.Resolve(ctx, root.ID)
	if err != nil || !resolved.Resolved {
		t.Fatalf("Resolve failed: %v %+v", err, resolved)
	}
	reopened, err := svc.Reopen(ctx, root.ID)
	if err != nil || reopened.Resolved {
		t.Fatalf("Reopen failed: %v %+v", err, reopened)
	}

	// SoftDelete preserves thread replies.
	deleted, err := svc.SoftDelete(ctx, root.ID)
	if err != nil || deleted.DeletedAt == nil {
		t.Fatalf("SoftDelete failed: %v %+v", err, deleted)
	}
	replies, err := svc.List(ctx, Filter{RootID: root.ID})
	if err != nil {
		t.Fatalf("List replies: %v", err)
	}
	if len(replies) != 2 {
		t.Fatalf("expected 2 preserved replies after SoftDelete, got %d", len(replies))
	}

	// Verify events were published.
	topics := make(map[string]int)
	drain := true
	for drain {
		select {
		case ev := <-sub.Events():
			topics[ev.Topic]++
		default:
			drain = false
		}
	}
	for _, required := range []string{
		TopicCommentCreated,
		TopicCommentMentioned,
		TopicCommentReactionChanged,
		TopicCommentUpdated,
		TopicCommentResolved,
		TopicCommentDeleted,
	} {
		if topics[required] == 0 {
			t.Errorf("expected at least 1 event for topic %s, got 0 (all=%v)", required, topics)
		}
	}
}

func TestService_FailClosedMultiTenant(t *testing.T) {
	svc := NewService(NewMemoryStore())
	ctxNoTenant := context.Background()

	if _, err := svc.Create(ctxNoTenant, CreateInput{
		Target:   Target{Type: "doc", ID: "1"},
		AuthorID: "u-1",
		Body:     "hi",
	}); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("expected ErrMissingTenant on Create, got %v", err)
	}
	if _, err := svc.List(ctxNoTenant, Filter{}); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("expected ErrMissingTenant on List, got %v", err)
	}

	ctxA := tenantCtx(t, "tenant-a")
	ctxB := tenantCtx(t, "tenant-b")

	c, err := svc.Create(ctxA, CreateInput{
		Target:   Target{Type: "doc", ID: "1"},
		AuthorID: "u-1",
		Body:     "secret A",
	})
	if err != nil {
		t.Fatalf("Create tenant A: %v", err)
	}

	if _, err := svc.Get(ctxB, c.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound for cross-tenant Get, got %v", err)
	}
	listB, err := svc.List(ctxB, Filter{})
	if err != nil || len(listB) != 0 {
		t.Fatalf("expected empty list for tenant B, got %d err=%v", len(listB), err)
	}
}

func TestMigrationsFS(t *testing.T) {
	fsys := Migrations()
	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		t.Fatalf("ReadDir migrations: %v", err)
	}
	if len(entries) == 0 {
		t.Fatal("expected at least one migration file")
	}
	data, err := fs.ReadFile(fsys, "0001_create_comments_tables.sql")
	if err != nil {
		t.Fatalf("ReadFile 0001: %v", err)
	}
	sqlText := string(data)
	for _, want := range []string{
		"CREATE TABLE IF NOT EXISTS comments",
		"CREATE TABLE IF NOT EXISTS comment_attachments",
		"CREATE TABLE IF NOT EXISTS comment_reactions",
		"CREATE TABLE IF NOT EXISTS comment_edits",
		"idx_comments_tenant_target",
	} {
		if !strings.Contains(sqlText, want) {
			t.Errorf("migration missing %q", want)
		}
	}
}

func TestService_ConcurrencyRace(t *testing.T) {
	svc := NewService(NewMemoryStore())
	ctx := tenantCtx(t, "race-tenant")
	target := Target{Type: "ticket", ID: "tk-1"}

	root, err := svc.Create(ctx, CreateInput{
		Target:   target,
		AuthorID: "owner",
		Body:     "Root comment",
	})
	if err != nil {
		t.Fatalf("Create root: %v", err)
	}

	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			user := "user"
			_, _ = svc.Reply(ctx, root.ID, CreateInput{
				AuthorID: user,
				Body:     "concurrent reply",
			})
			_, _ = svc.AddReaction(ctx, root.ID, "🔥", user)
			_, _ = svc.List(ctx, Filter{Target: &target})
		}(i)
	}
	wg.Wait()

	got, err := svc.Get(ctx, root.ID)
	if err != nil {
		t.Fatalf("Get root: %v", err)
	}
	if got.ReplyCount != 20 {
		t.Fatalf("expected 20 replies, got %d", got.ReplyCount)
	}
}

// --- Minimal stdlib database/sql/driver mock for SQLStore query & scan validation ---

type mockSQLDriver struct {
	mu      sync.Mutex
	queries []string
}

func (d *mockSQLDriver) Open(_ string) (driver.Conn, error) {
	return &mockSQLConn{drv: d}, nil
}

type mockSQLConn struct {
	drv *mockSQLDriver
}

func (c *mockSQLConn) Prepare(query string) (driver.Stmt, error) {
	return &mockSQLStmt{drv: c.drv, query: query}, nil
}
func (c *mockSQLConn) Close() error              { return nil }
func (c *mockSQLConn) Begin() (driver.Tx, error) { return &mockSQLTx{}, nil }

type mockSQLTx struct{}

func (t *mockSQLTx) Commit() error   { return nil }
func (t *mockSQLTx) Rollback() error { return nil }

type mockSQLStmt struct {
	drv   *mockSQLDriver
	query string
}

func (s *mockSQLStmt) Close() error  { return nil }
func (s *mockSQLStmt) NumInput() int { return -1 }

func (s *mockSQLStmt) Exec(args []driver.Value) (driver.Result, error) {
	s.drv.mu.Lock()
	s.drv.queries = append(s.drv.queries, s.query)
	s.drv.mu.Unlock()
	return driver.RowsAffected(1), nil
}

func (s *mockSQLStmt) Query(args []driver.Value) (driver.Rows, error) {
	s.drv.mu.Lock()
	s.drv.queries = append(s.drv.queries, s.query)
	s.drv.mu.Unlock()

	if strings.Contains(s.query, "FROM comments") {
		now := time.Date(2027, 1, 2, 12, 0, 0, 0, time.UTC)
		return &mockRows{
			cols: []string{
				"id", "tenant_id", "target_type", "target_id", "parent_id", "root_id",
				"author_id", "author_name", "body_markdown", "body_html", "mentions_json",
				"internal", "pinned", "resolved", "reply_count", "deleted_at", "created_at", "updated_at",
			},
			data: [][]driver.Value{{
				"cmt-1", "acme", "task", "t-1", "", "",
				"u-1", "Ana", "hi @bob", "<p>hi @bob</p>", `["bob"]`,
				false, false, false, int64(0), nil, now, now,
			}},
		}, nil
	}
	return &mockRows{cols: []string{"col"}}, nil
}

type mockRows struct {
	cols []string
	data [][]driver.Value
	idx  int
}

func (r *mockRows) Columns() []string { return r.cols }
func (r *mockRows) Close() error      { return nil }
func (r *mockRows) Next(dest []driver.Value) error {
	if r.idx >= len(r.data) {
		return io.EOF
	}
	copy(dest, r.data[r.idx])
	r.idx++
	return nil
}

var registerMockDriverOnce sync.Once
var sharedMockDriver = &mockSQLDriver{}

func TestSQLStore_QueriesAndPlaceholders(t *testing.T) {
	registerMockDriverOnce.Do(func() {
		sql.Register("comments_mock", sharedMockDriver)
	})

	if _, err := NewSQLStore(nil); !errors.Is(err, ErrNilDB) {
		t.Fatalf("expected ErrNilDB, got %v", err)
	}

	db, err := sql.Open("comments_mock", "")
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	defer db.Close()

	store, err := NewSQLStore(db, WithPostgresPlaceholders())
	if err != nil {
		t.Fatalf("NewSQLStore: %v", err)
	}

	ctx := context.Background()
	now := time.Now().UTC()
	if err := store.Create(ctx, Comment{
		ID:           "cmt-1",
		TenantID:     "acme",
		Target:       Target{Type: "task", ID: "t-1"},
		AuthorID:     "u-1",
		BodyMarkdown: "hi @bob",
		BodyHTML:     "<p>hi @bob</p>",
		Mentions:     []string{"bob"},
		CreatedAt:    now,
		UpdatedAt:    now,
	}); err != nil {
		t.Fatalf("SQLStore.Create: %v", err)
	}

	got, err := store.Get(ctx, "acme", "cmt-1")
	if err != nil {
		t.Fatalf("SQLStore.Get: %v", err)
	}
	if got.ID != "cmt-1" || got.TenantID != "acme" || !slices.Equal(got.Mentions, []string{"bob"}) {
		t.Fatalf("unexpected scanned comment: %+v", got)
	}

	sharedMockDriver.mu.Lock()
	queries := slices.Clone(sharedMockDriver.queries)
	sharedMockDriver.mu.Unlock()

	foundPostgresParam := false
	for _, q := range queries {
		if strings.Contains(q, "$1") {
			foundPostgresParam = true
			break
		}
	}
	if !foundPostgresParam {
		t.Fatalf("expected Postgres $1 placeholders in queries: %v", queries)
	}
}
