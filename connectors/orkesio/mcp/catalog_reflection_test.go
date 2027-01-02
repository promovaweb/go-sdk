package orkesiomcp_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
	"github.com/promovaweb/go-sdk/connectors/orkesio"
	orkesiomcp "github.com/promovaweb/go-sdk/connectors/orkesio/mcp"
)

// TestCatalogCoversAllClientOperationsAndRoutes uses reflection to guarantee
// that EVERY exported operation across all 25 services of *orkesio.Client is
// present in OperationCatalog(), that every non-excluded entry maps to a real
// MCP tool registered on the server, and that calling that tool hits the
// expected HTTP method and route on a simulated Orkesio server.
func TestCatalogCoversAllClientOperationsAndRoutes(t *testing.T) {
	t.Parallel()

	// 1. Discover all exported SDK service methods via reflection.
	cliType := reflect.TypeFor[orkesio.Client]()
	discovered := make(map[string]struct{})
	for i := range cliType.NumField() {
		field := cliType.Field(i)
		if !field.IsExported() || field.Type.Kind() != reflect.Pointer {
			continue
		}
		for m := range field.Type.NumMethod() {
			method := field.Type.Method(m)
			if !method.IsExported() || strings.HasPrefix(method.Name, "All") {
				continue
			}
			discovered[field.Name+"."+method.Name] = struct{}{}
		}
	}

	catalog := orkesiomcp.OperationCatalog()
	if len(discovered) != 156 {
		t.Fatalf("expected 156 exported SDK operations, discovered %d", len(discovered))
	}

	seen := make(map[string]orkesiomcp.CatalogEntry, len(catalog))
	exposedCount := 0
	excludedCount := 0
	groupSet := make(map[string]struct{})

	for _, entry := range catalog {
		key := entry.Service + "." + entry.Method
		if _, dup := seen[key]; dup {
			t.Fatalf("duplicate catalog entry: %s", key)
		}
		seen[key] = entry
		if entry.ExcludedReason != "" {
			if entry.Group != "" || entry.Tool != "" {
				t.Fatalf("excluded entry %s must not set Group or Tool", key)
			}
			excludedCount++
			continue
		}
		if entry.Group == "" || entry.Tool == "" {
			t.Fatalf("exposed entry %s must set both Group and Tool", key)
		}
		groupSet[entry.Group] = struct{}{}
		exposedCount++
	}

	for key := range discovered {
		if _, ok := seen[key]; !ok {
			t.Fatalf("SDK operation missing from OperationCatalog(): %s", key)
		}
	}
	for key := range seen {
		if _, ok := discovered[key]; !ok {
			t.Fatalf("OperationCatalog() contains unknown SDK operation: %s", key)
		}
	}
	if exposedCount != 133 || excludedCount != 23 {
		t.Fatalf("expected 133 exposed + 23 excluded = 156, got %d exposed + %d excluded", exposedCount, excludedCount)
	}

	// 2. Spin up a recording fake Orkesio server returning valid JSON for every route.
	var mu sync.Mutex
	var recorded []string
	record := func(method, path string) {
		mu.Lock()
		recorded = append(recorded, method+" "+path)
		mu.Unlock()
	}
	resetRecorded := func() {
		mu.Lock()
		recorded = nil
		mu.Unlock()
	}
	hasHit := func(wantMethod, wantPathSubstr string) bool {
		mu.Lock()
		defer mu.Unlock()
		for _, r := range recorded {
			if strings.HasPrefix(r, wantMethod+" ") && strings.Contains(r, wantPathSubstr) {
				return true
			}
		}
		return false
	}

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		record(r.Method, r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/blocks":
			_, _ = w.Write([]byte(`{"blocked":["55119"]}`))
		case (r.Method == http.MethodPut || r.Method == http.MethodDelete) && strings.HasPrefix(r.URL.Path, "/blocks"):
			_, _ = w.Write([]byte(`{"blocked":[]}`))
		case r.Method == http.MethodGet && r.URL.Path == "/business-categories":
			_, _ = w.Write([]byte(`{"categories":[{"id":"c1","name":"Tech"}]}`))
		case r.Method == http.MethodGet && r.URL.Path == "/calls/agents":
			_, _ = w.Write([]byte(`{"agents":[{"id":"a1"}]}`))
		case r.Method == http.MethodGet && r.URL.Path == "/contacts/list":
			_, _ = w.Write([]byte(`{"contacts":[{"id":"c1","phone":"55119","name":"Ana"}]}`))
		case r.Method == http.MethodGet && r.URL.Path == "/labels/list":
			_, _ = w.Write([]byte(`{"labels":[{"id":"l1","name":"VIP","color":1}]}`))
		case r.Method == http.MethodGet && r.URL.Path == "/leads/fields":
			_, _ = w.Write([]byte(`{"fields":[{"key":"k1","label":"L1"}]}`))
		case r.Method == http.MethodPatch && r.URL.Path == "/leads/fields":
			_, _ = w.Write([]byte(`{"fields":[{"key":"k1","label":"L1"}]}`))
		case r.Method == http.MethodGet && r.URL.Path == "/leads/tags":
			_, _ = w.Write([]byte(`{"tags":[{"id":"t1","name":"Hot"}]}`))
		case r.Method == http.MethodGet && r.URL.Path == "/newsletters":
			_, _ = w.Write([]byte(`{"newsletters":[{"id":"n1","name":"News"}]}`))
		case r.Method == http.MethodPost && r.URL.Path == "/numbers/check":
			_, _ = w.Write([]byte(`{"results":[{"query":"55119","on_whatsapp":true,"id":"55119@s.whatsapp.net"}]}`))
		case r.Method == http.MethodGet && r.URL.Path == "/proxy-regions/countries":
			_, _ = w.Write([]byte(`{"countries":[{"code":"BR","name":"Brazil"}]}`))
		case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/chats/"):
			id := strings.TrimPrefix(r.URL.Path, "/chats/")
			_, _ = w.Write([]byte(`{"id":"` + id + `","name":"Ana"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/webhooks":
			_, _ = w.Write([]byte(`{"webhooks":[{"id":"w1","name":"CRM","url":"https://hook.example/cb","enabled":true}]}`))
		case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/webhooks/"):
			id := strings.TrimPrefix(r.URL.Path, "/webhooks/")
			_, _ = w.Write([]byte(`{"id":"` + id + `","name":"CRM","url":"https://hook.example/cb","enabled":true}`))
		case r.Method == http.MethodPost && r.URL.Path == "/messages":
			_, _ = w.Write([]byte(`{"id":"m1","chat_id":"c1","status":"sent"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/integrations/chatwoot":
			_, _ = w.Write([]byte(`{"enabled":true,"url":"https://cw.example","account_id":1,"chatwoot_inbox_id":2,"access_token":"real-valid-token"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/status-posts":
			_, _ = w.Write([]byte(`{"message":{"id":"sp1","status":"sent"}}`))
		case r.Method == http.MethodPost && r.URL.Path == "/groups":
			_, _ = w.Write([]byte(`{"group":{"id":"g1","name":"Team"}}`))
		default:
			_, _ = w.Write([]byte(`{}`))
		}
	}))
	defer ts.Close()

	cli, err := orkesio.NewClient(
		orkesio.WithBaseURL(ts.URL),
		orkesio.WithToken(orkesio.NewSecret("tok")),
		orkesio.WithInboxID("inb"),
		orkesio.WithRetry(orkesio.RetryPolicy{MaxAttempts: 1}),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	reg := orkesiomcp.NewAccountRegistry()
	_ = reg.Register("local", orkesiomcp.Account{Alias: "comercial", Client: cli})

	allGroups := make([]string, 0, len(groupSet)+1)
	allGroups = append(allGroups, "accounts")
	for g := range groupSet {
		allGroups = append(allGroups, g)
	}

	srv, err := orkesiomcp.NewServer(reg, []sdkmcp.Option{
		sdkmcp.AllowWrite(),
		sdkmcp.AllowDelete(),
		sdkmcp.AllowBulkDestructive(),
		sdkmcp.WithGroups(allGroups...),
	}, orkesiomcp.WithWebhookHosts("example.com", "hooks.example.com", "hook.example", "hook2.example", "chatwoot.example.com", "cw.example", "cw2.example"))
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	ctx := context.Background()
	h, err := mcptest.NewHarness(ctx, srv)
	if err != nil {
		t.Fatalf("NewHarness: %v", err)
	}
	defer func() { _ = h.Close() }()

	listed, err := h.ListTools(ctx)
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}
	toolExists := make(map[string]bool, len(listed))
	for _, tl := range listed {
		toolExists[tl.Name] = true
	}

	// 3. Proof table: every single one of the 133 exposed SDK operations has
	// sample args + expected HTTP method & route substring.
	type routeSpec struct {
		args       map[string]any
		wantMethod string
		wantPath   string
		confirmed  bool
	}
	specs := map[string]routeSpec{
		"Account.GetPrivacy":               {map[string]any{"kind": "privacy"}, "GET", "/inbox/privacy", false},
		"Account.HistorySyncStatus":        {map[string]any{"kind": "history_sync"}, "GET", "/inbox/history-sync", false},
		"Account.ListDevices":              {map[string]any{"kind": "devices"}, "GET", "/inbox/devices", false},
		"Account.MessageLimits":            {map[string]any{"kind": "message_limits"}, "GET", "/inbox/limits", false},
		"Account.UpdatePrivacy":            {map[string]any{"last_seen": "contacts"}, "PATCH", "/inbox/privacy", true},
		"Blocks.Block":                     {map[string]any{"action": "block", "contact_id": "55119"}, "PUT", "/blocks", true},
		"Blocks.List":                      {map[string]any{}, "GET", "/blocks", false},
		"Blocks.Unblock":                   {map[string]any{"action": "unblock", "contact_id": "55119"}, "DELETE", "/blocks/55119", true},
		"Business.CreateCollection":        {map[string]any{"action": "create", "name": "Promo", "product_ids": []string{"p1"}}, "POST", "/catalog/collections", true},
		"Business.CreateProduct":           {map[string]any{"name": "Item", "url": "https://shop.example/p1"}, "POST", "/catalog/products", true},
		"Business.DeleteCollection":        {map[string]any{"kind": "collection", "item_id": "col1"}, "DELETE", "/catalog/collections/col1", true},
		"Business.DeleteProduct":           {map[string]any{"kind": "product", "item_id": "p1"}, "DELETE", "/catalog/products/p1", true},
		"Business.GetProduct":              {map[string]any{"kind": "product", "product_id": "p1"}, "GET", "/catalog/products/p1", false},
		"Business.GetProfile":              {map[string]any{"kind": "profile", "chat_id": "me"}, "GET", "/business-profiles/me", false},
		"Business.ListCategories":          {map[string]any{"kind": "categories"}, "GET", "/business-categories", false},
		"Business.ListCollections":         {map[string]any{"kind": "collections"}, "GET", "/catalog/collections", false},
		"Business.ListProducts":            {map[string]any{"kind": "products"}, "GET", "/catalog/products", false},
		"Business.UpdateCollection":        {map[string]any{"action": "update", "collection_id": "col1", "name": "Novo"}, "PATCH", "/catalog/collections", true},
		"Business.UpdateProduct":           {map[string]any{"product_id": "p1", "name": "Novo"}, "PATCH", "/catalog/products", true},
		"Business.UpdateProfile":           {map[string]any{"address": "Rua 1"}, "PATCH", "/business-profiles/me", true},
		"Calls.ListAgents":                 {map[string]any{}, "GET", "/calls/agents", false},
		"Calls.Make":                       {map[string]any{"to": "55119", "audio_url": "https://cdn.example/a.ogg"}, "POST", "/calls", true},
		"Calls.Reject":                     {map[string]any{"call_id": "call1"}, "POST", "/calls/reject", true},
		"Campaigns.Create":                 {map[string]any{"name": "Camp", "recipients": []string{"55119"}, "text": "Oi"}, "POST", "/campaigns", true},
		"Campaigns.Delete":                 {map[string]any{"campaign_id": "camp1"}, "DELETE", "/campaigns/camp1", true},
		"Campaigns.DeleteMany":             {map[string]any{"status": "paused"}, "DELETE", "/campaigns", true},
		"Campaigns.Get":                    {map[string]any{"kind": "details", "campaign_id": "camp1"}, "GET", "/campaigns/camp1", false},
		"Campaigns.List":                   {map[string]any{}, "GET", "/campaigns", false},
		"Campaigns.ListMessages":           {map[string]any{"kind": "messages", "campaign_id": "camp1"}, "GET", "/campaigns/camp1/messages", false},
		"Campaigns.Stats":                  {map[string]any{"kind": "stats", "campaign_id": "camp1"}, "GET", "/campaigns/stats", false},
		"Campaigns.Update":                 {map[string]any{"campaign_id": "camp1", "status": "paused"}, "PATCH", "/campaigns", true},
		"Chats.Count":                      {map[string]any{}, "GET", "/chats/count", false},
		"Chats.Delete":                     {map[string]any{"chat_id": "c1"}, "DELETE", "/chats/c1", true},
		"Chats.Get":                        {map[string]any{"chat_id": "c1"}, "GET", "/chats/c1", false},
		"Chats.List":                       {map[string]any{}, "GET", "/chats", false},
		"Chats.Picture":                    {map[string]any{"chat_id": "c1"}, "GET", "/chats/c1/picture", false},
		"Chats.RefreshNotes":               {map[string]any{"action": "refresh_notes", "chat_id": "c1"}, "POST", "/chats/notes/refresh", false},
		"Chats.RequestHistory":             {map[string]any{"action": "request_history", "chat_id": "c1"}, "POST", "/chats/history-sync", false},
		"Chats.Resolve":                    {map[string]any{"chats": []string{"c1"}}, "POST", "/chats/resolve", false},
		"Chats.SendPresence":               {map[string]any{"action": "send_presence", "chat_id": "c1", "state": "composing"}, "POST", "/chats/presence", false},
		"Chats.Update":                     {map[string]any{"chat_id": "c1", "archived": true}, "PATCH", "/chats", true},
		"Chatwoot.Get":                     {map[string]any{}, "GET", "/integrations/chatwoot", false},
		"Chatwoot.Update":                  {map[string]any{"url": "https://cw2.example"}, "PUT", "/integrations/chatwoot", true},
		"Contacts.Delete":                  {map[string]any{"contact_id": "55119"}, "DELETE", "/contacts/55119", true},
		"Contacts.List":                    {map[string]any{}, "GET", "/contacts/list", false},
		"Contacts.Save":                    {map[string]any{"contact_id": "55119", "name": "Ana"}, "PUT", "/contacts", true},
		"Groups.AcceptInvite":              {map[string]any{"invite_code": "ABC"}, "POST", "/group-invites/accept", true},
		"Groups.Create":                    {map[string]any{"name": "Team"}, "POST", "/groups", true},
		"Groups.Get":                       {map[string]any{"kind": "details", "group_id": "g1"}, "GET", "/groups/g1", false},
		"Groups.GetInvite":                 {map[string]any{"kind": "invite", "invite_code": "ABC"}, "GET", "/group-invites/ABC", false},
		"Groups.Leave":                     {map[string]any{"group_id": "g1"}, "POST", "/groups/leave", true},
		"Groups.List":                      {map[string]any{}, "GET", "/groups", false},
		"Groups.ResetInviteLink":           {map[string]any{"action": "reset_invite", "group_id": "g1"}, "POST", "/groups/invite-link/reset", true},
		"Groups.Update":                    {map[string]any{"action": "update", "group_id": "g1", "name": "New"}, "PATCH", "/groups", true},
		"Groups.UpdateParticipants":        {map[string]any{"group_id": "g1", "action": "add", "participants": []string{"55119"}}, "POST", "/groups/participants", true},
		"Groups.UpdateSubgroups":           {map[string]any{"action": "subgroups", "group_id": "g1", "subgroup_action": "link", "subgroup_ids": []string{"sg1"}}, "POST", "/groups/subgroups", true},
		"Inbox.Delete":                     {map[string]any{"action": "delete"}, "DELETE", "/inbox", true},
		"Inbox.Disconnect":                 {map[string]any{"action": "disconnect"}, "POST", "/inbox/disconnect", true},
		"Inbox.Group":                      {map[string]any{}, "GET", "/inbox/group", false},
		"Inbox.LeaveGroup":                 {map[string]any{"action": "leave"}, "DELETE", "/inbox/group", true},
		"Inbox.RemoveGroupMember":          {map[string]any{"action": "remove_member", "member_inbox_id": "inb2"}, "DELETE", "/inbox/group/members/inb2", true},
		"Inbox.Reset":                      {map[string]any{"action": "reset"}, "POST", "/inbox/reset", true},
		"Inbox.Status":                     {map[string]any{}, "GET", "/inbox/status", false},
		"Inbox.Update":                     {map[string]any{"name": "Comercial"}, "PATCH", "/inbox", true},
		"Labels.Create":                    {map[string]any{"name": "VIP"}, "POST", "/labels", false},
		"Labels.Delete":                    {map[string]any{"label_id": "l1"}, "DELETE", "/labels/l1", true},
		"Labels.List":                      {map[string]any{}, "GET", "/labels/list", false},
		"Labels.Sync":                      {map[string]any{"full": true}, "POST", "/labels/sync", false},
		"Labels.Update":                    {map[string]any{"label_id": "l1", "name": "VIP2"}, "PUT", "/labels", false},
		"Leads.CreateTag":                  {map[string]any{"action": "create", "name": "Hot"}, "POST", "/leads/tags", false},
		"Leads.DeleteTag":                  {map[string]any{"tag_id": "t1"}, "DELETE", "/leads/tags/t1", true},
		"Leads.Get":                        {map[string]any{"kind": "lead", "chat_id": "c1"}, "GET", "/leads/c1", false},
		"Leads.GetFields":                  {map[string]any{"kind": "fields"}, "GET", "/leads/fields", false},
		"Leads.List":                       {map[string]any{}, "GET", "/leads", false},
		"Leads.ListTags":                   {map[string]any{"kind": "tags"}, "GET", "/leads/tags", false},
		"Leads.Update":                     {map[string]any{"chat_id": "c1", "status": "won"}, "PATCH", "/leads", false},
		"Leads.UpdateFields":               {map[string]any{"fields": map[string]any{"f1": "v1"}}, "PATCH", "/leads/fields", true},
		"Leads.UpdateTag":                  {map[string]any{"action": "update", "tag_id": "t1", "name": "Warm"}, "PATCH", "/leads/tags", false},
		"Messages.Activity":                {map[string]any{}, "GET", "/messages/activity", false},
		"Messages.Delete":                  {map[string]any{"message_id": "m1"}, "DELETE", "/messages/m1", true},
		"Messages.Edit":                    {map[string]any{"message_id": "m1", "text": "edited"}, "PATCH", "/messages", true},
		"Messages.List":                    {map[string]any{"chat_id": "c1"}, "GET", "/messages", false},
		"Messages.MarkRead":                {map[string]any{"action": "mark_read", "message_ids": []string{"m1"}}, "POST", "/messages/read", false},
		"Messages.Pin":                     {map[string]any{"message_id": "m1", "pin": true}, "POST", "/messages/pin", true},
		"Messages.React":                   {map[string]any{"message_id": "m1", "emoji": "👍"}, "POST", "/messages/reactions", true},
		"Messages.Receipts":                {map[string]any{"message_id": "m1"}, "GET", "/messages/m1/receipts", false},
		"Messages.Reload":                  {map[string]any{"action": "reload", "message_id": "m1"}, "POST", "/messages/reload", false},
		"Messages.Send":                    {map[string]any{"phone": "55119", "text": "Oi"}, "POST", "/messages", true},
		"Messages.UpdatePaymentStatus":     {map[string]any{"message_id": "m1", "status": "paid"}, "PATCH", "/messages/payment", true},
		"Newsletters.AcceptAdmin":          {map[string]any{"action": "accept_admin", "newsletter_id": "n1"}, "POST", "/newsletters/admins/accept", true},
		"Newsletters.Create":               {map[string]any{"name": "Canal"}, "POST", "/newsletters", true},
		"Newsletters.Delete":               {map[string]any{"kind": "newsletter", "newsletter_id": "n1"}, "DELETE", "/newsletters/n1", true},
		"Newsletters.DeletePost":           {map[string]any{"kind": "post", "newsletter_id": "n1", "message_id": "p1"}, "DELETE", "/newsletters/n1/messages/p1", true},
		"Newsletters.EditPost":             {map[string]any{"action": "edit_post", "newsletter_id": "n1", "message_id": "p1", "text": "Novo"}, "PATCH", "/newsletters/messages", true},
		"Newsletters.Follow":               {map[string]any{"action": "follow", "newsletter_id": "n1"}, "POST", "/newsletters/follow", true},
		"Newsletters.Get":                  {map[string]any{"kind": "details", "newsletter_id": "n1"}, "GET", "/newsletters/n1", false},
		"Newsletters.GetInvite":            {map[string]any{"kind": "invite", "invite_code": "INV"}, "GET", "/newsletter-invites/INV", false},
		"Newsletters.InviteAdmin":          {map[string]any{"action": "invite_admin", "newsletter_id": "n1", "user_id": "u1"}, "POST", "/newsletters/admins", true},
		"Newsletters.List":                 {map[string]any{"mode": "list"}, "GET", "/newsletters", false},
		"Newsletters.ListPosts":            {map[string]any{"kind": "posts", "newsletter_id": "n1"}, "GET", "/newsletters/n1/messages", false},
		"Newsletters.MarkPostsViewed":      {map[string]any{"action": "mark_viewed", "newsletter_id": "n1", "server_ids": []int{1}}, "POST", "/newsletters/messages/viewed", true},
		"Newsletters.ReactToPost":          {map[string]any{"action": "react_post", "newsletter_id": "n1", "message_id": "p1", "emoji": "🔥"}, "POST", "/newsletters/messages/reactions", true},
		"Newsletters.RemoveAdmin":          {map[string]any{"action": "remove_admin", "newsletter_id": "n1", "user_id": "u1"}, "DELETE", "/newsletters/n1/admins/u1", true},
		"Newsletters.RevokeAdminInvite":    {map[string]any{"action": "revoke_admin_invite", "newsletter_id": "n1", "user_id": "u1"}, "DELETE", "/newsletters/n1/admin-invites/u1", true},
		"Newsletters.Search":               {map[string]any{"mode": "search", "search": "news"}, "GET", "/newsletter-directory", false},
		"Newsletters.SubscribeLiveUpdates": {map[string]any{"action": "subscribe_live", "newsletter_id": "n1"}, "POST", "/newsletters/n1/live-updates", true},
		"Newsletters.TransferOwner":        {map[string]any{"action": "transfer_owner", "newsletter_id": "n1", "user_id": "u1"}, "POST", "/newsletters/owner", true},
		"Newsletters.Unfollow":             {map[string]any{"action": "unfollow", "newsletter_id": "n1"}, "DELETE", "/newsletters/n1/follow", true},
		"Newsletters.Update":               {map[string]any{"newsletter_id": "n1", "name": "Canal 2"}, "PATCH", "/newsletters", true},
		"Numbers.Check":                    {map[string]any{"phones": []string{"55119"}}, "POST", "/numbers/check", false},
		"Profile.Update":                   {map[string]any{"name": "Acme"}, "PATCH", "/inbox/profile", true},
		"Proxy.Get":                        {map[string]any{"kind": "config"}, "GET", "/inbox/proxy", false},
		"Proxy.ListCities":                 {map[string]any{"kind": "cities", "country": "BR"}, "GET", "/proxy-regions/cities", false},
		"Proxy.ListCountries":              {map[string]any{"kind": "countries"}, "GET", "/proxy-regions/countries", false},
		"Proxy.Update":                     {map[string]any{"mode": "none"}, "PATCH", "/inbox/proxy", true},
		"Queue.Clear":                      {map[string]any{}, "DELETE", "/messages/queue", true},
		"Queue.Get":                        {map[string]any{"kind": "queue"}, "GET", "/messages/queue", false},
		"Queue.Settings":                   {map[string]any{"kind": "settings"}, "GET", "/messages/queue/settings", false},
		"Queue.UpdateSettings":             {map[string]any{"delay_min_seconds": 1}, "PATCH", "/messages/queue/settings", true},
		"Replies.Create":                   {map[string]any{"action": "create", "shortcut": "oi", "text": "Ola"}, "POST", "/replies", false},
		"Replies.Delete":                   {map[string]any{"reply_id": "r1"}, "DELETE", "/replies/r1", true},
		"Replies.Get":                      {map[string]any{"reply_id": "r1"}, "GET", "/replies/r1", false},
		"Replies.List":                     {map[string]any{}, "GET", "/replies", false},
		"Replies.Update":                   {map[string]any{"action": "update", "reply_id": "r1", "text": "Ola 2"}, "PATCH", "/replies", false},
		"StatusPosts.List":                 {map[string]any{}, "GET", "/status-posts", false},
		"StatusPosts.Post":                 {map[string]any{"type": "text", "text": "Oi"}, "POST", "/status-posts", true},
		"Webhooks.Create":                  {map[string]any{"url": "https://hook.example/cb"}, "POST", "/webhooks", true},
		"Webhooks.Delete":                  {map[string]any{"webhook_id": "w1"}, "DELETE", "/webhooks/w1", true},
		"Webhooks.Get":                     {map[string]any{"kind": "details", "webhook_id": "w1"}, "GET", "/webhooks/w1", false},
		"Webhooks.List":                    {map[string]any{}, "GET", "/webhooks", false},
		"Webhooks.ListFailures":            {map[string]any{"kind": "failures", "webhook_id": "w1"}, "GET", "/webhooks/w1/failures", false},
		"Webhooks.ResendFailures":          {map[string]any{"webhook_id": "w1"}, "POST", "/webhooks/resends", true},
		"Webhooks.Update":                  {map[string]any{"webhook_id": "w1", "url": "https://hook2.example/cb"}, "PATCH", "/webhooks", true},
	}

	for _, entry := range catalog {
		if entry.ExcludedReason != "" {
			continue
		}
		key := entry.Service + "." + entry.Method
		if !toolExists[entry.Tool] {
			t.Fatalf("catalog entry %s references missing tool %q", key, entry.Tool)
		}
		sp, ok := specs[key]
		if !ok {
			t.Fatalf("missing route proof spec for catalog entry %s", key)
		}

		resetRecorded()
		if sp.confirmed {
			_, res := confirmAndExecute(t, ctx, h, entry.Tool, sp.args)
			if res.IsError {
				t.Fatalf("%s (%s) confirmed call failed: %s", key, entry.Tool, resultText(res))
			}
		} else {
			res, err := h.CallTool(ctx, entry.Tool, sp.args)
			if err != nil || res.IsError {
				t.Fatalf("%s (%s) call failed: err=%v res=%s", key, entry.Tool, err, resultText(res))
			}
		}

		if !hasHit(sp.wantMethod, sp.wantPath) {
			t.Fatalf("catalog entry %s (%s) did not hit expected route %s %s; recorded=%v",
				key, entry.Tool, sp.wantMethod, sp.wantPath, recorded)
		}
	}

	// Ensure every listed tool (except internal list_accounts) is referenced in OperationCatalog().
	refTools := map[string]bool{"orkesio_list_accounts": true}
	for _, e := range catalog {
		if e.Tool != "" {
			refTools[e.Tool] = true
		}
	}
	for name := range toolExists {
		if !refTools[name] {
			t.Fatalf("registered tool %q is not mapped in OperationCatalog()", name)
		}
	}
	_ = json.Marshal
}
