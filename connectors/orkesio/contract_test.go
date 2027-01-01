package orkesio_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/orkesio"
	"github.com/promovaweb/go-sdk/connectors/orkesio/orkesiotest"
)

// TestOpenAPIContractAll156Operations loads openapi/openapi.json, executes
// every single HTTP operation (all 156 operations; GET /calls/agent WebSocket
// excluded) through the SDK against the strict fake server, and verifies that
// 100% of HTTP operations in the OpenAPI spec were exercised and accepted.
func TestOpenAPIContractAll156Operations(t *testing.T) {
	rawSpec, err := os.ReadFile("openapi/openapi.json")
	if err != nil {
		t.Fatalf("read openapi/openapi.json: %v", err)
	}
	var spec struct {
		Paths map[string]map[string]json.RawMessage `json:"paths"`
	}
	if unmarshalErr := json.Unmarshal(rawSpec, &spec); unmarshalErr != nil {
		t.Fatalf("parse openapi/openapi.json: %v", unmarshalErr)
	}

	expectedOps := make(map[string]bool)
	httpMethods := map[string]bool{"get": true, "post": true, "put": true, "patch": true, "delete": true}
	for p, item := range spec.Paths {
		for m := range item {
			if !httpMethods[m] {
				continue
			}
			if m == "get" && p == "/calls/agent" {
				// WebSocket call engine is explicitly out of scope.
				continue
			}
			expectedOps[strings.ToUpper(m)+" "+p] = false
		}
	}
	if len(expectedOps) != 156 {
		t.Fatalf("expected 156 HTTP operations in OpenAPI, got %d", len(expectedOps))
	}

	srv := orkesiotest.NewServer(t)
	c, err := srv.Client()
	if err != nil {
		t.Fatalf("srv.Client: %v", err)
	}
	ctx := context.Background()

	must := func(name string, err error) {
		t.Helper()
		if err != nil {
			t.Fatalf("%s failed: %v", name, err)
		}
	}

	// 1. Server (3)
	_, _, err = c.Server.Status(ctx)
	must("Server.Status", err)
	_, _, err = c.Server.Restart(ctx, "maintenance")
	must("Server.Restart", err)
	_, _, err = c.Server.RotateAdminToken(ctx)
	must("Server.RotateAdminToken", err)

	// 2. Inboxes (4)
	_, _, err = c.Inboxes.List(ctx)
	must("Inboxes.List", err)
	_, _, err = c.Inboxes.Create(ctx, orkesio.InboxCreateParams{Name: "Sales"})
	must("Inboxes.Create", err)
	_, _, err = c.Inboxes.UpdateAdminFields(ctx, orkesio.InboxAdminFieldsParams{InboxID: "inb_1", AdminField01: new("a")})
	must("Inboxes.UpdateAdminFields", err)
	_, _, err = c.Inboxes.RotateToken(ctx, orkesio.InboxTokenRotateParams{InboxID: "inb_1", ConfirmImpacts: new(true)})
	must("Inboxes.RotateToken", err)

	// 3. Inbox (10)
	_, _, err = c.Inbox.Status(ctx)
	must("Inbox.Status", err)
	_, _, err = c.Inbox.Update(ctx, orkesio.InboxUpdateParams{Name: new("Main"), Presence: new("available")})
	must("Inbox.Update", err)
	_, _, err = c.Inbox.Delete(ctx)
	must("Inbox.Delete", err)
	_, _, err = c.Inbox.Connect(ctx, orkesio.InboxConnectParams{Phone: "5511999990001"})
	must("Inbox.Connect", err)
	_, _, err = c.Inbox.Disconnect(ctx)
	must("Inbox.Disconnect", err)
	_, _, err = c.Inbox.Reset(ctx)
	must("Inbox.Reset", err)
	_, _, err = c.Inbox.Group(ctx)
	must("Inbox.Group", err)
	_, _, err = c.Inbox.JoinGroup(ctx, orkesio.InboxGroupJoinParams{Token: orkesio.NewSecret("other-tok")})
	must("Inbox.JoinGroup", err)
	_, _, err = c.Inbox.LeaveGroup(ctx)
	must("Inbox.LeaveGroup", err)
	_, _, err = c.Inbox.RemoveGroupMember(ctx, "acc_1")
	must("Inbox.RemoveGroupMember", err)

	// 4. Accesses (6)
	_, _, err = c.Accesses.List(ctx)
	must("Accesses.List", err)
	_, _, err = c.Accesses.Create(ctx, orkesio.AccessCreateParams{Name: "Bot", Level: orkesio.AccessLevelSend})
	must("Accesses.Create", err)
	_, _, err = c.Accesses.Update(ctx, "acc_1", orkesio.AccessUpdateParams{Name: new("Bot2")})
	must("Accesses.Update", err)
	_, err = c.Accesses.Delete(ctx, "acc_1")
	must("Accesses.Delete", err)
	_, _, err = c.Accesses.RotateToken(ctx, "acc_1")
	must("Accesses.RotateToken", err)
	_, _, err = c.Accesses.Me(ctx)
	must("Accesses.Me", err)

	// 5. Account (5)
	_, _, err = c.Account.GetPrivacy(ctx)
	must("Account.GetPrivacy", err)
	_, _, err = c.Account.UpdatePrivacy(ctx, orkesio.InboxPrivacyUpdateParams{LastSeen: new("contacts")})
	must("Account.UpdatePrivacy", err)
	_, _, err = c.Account.ListDevices(ctx)
	must("Account.ListDevices", err)
	_, _, err = c.Account.HistorySyncStatus(ctx)
	must("Account.HistorySyncStatus", err)
	_, _, err = c.Account.MessageLimits(ctx)
	must("Account.MessageLimits", err)

	// 6. Proxy (4)
	_, _, err = c.Proxy.Get(ctx)
	must("Proxy.Get", err)
	_, _, err = c.Proxy.Update(ctx, orkesio.ProxyUpdateParams{Mode: new("residential")})
	must("Proxy.Update", err)
	_, _, err = c.Proxy.ListCountries(ctx)
	must("Proxy.ListCountries", err)
	_, _, err = c.Proxy.ListCities(ctx, orkesio.ProxyRegionCitiesParams{Country: "BR", State: "SP", Search: "Sao"})
	must("Proxy.ListCities", err)

	// 7. Profile (1)
	_, _, err = c.Profile.Update(ctx, orkesio.InboxProfileUpdateParams{Name: new("Support"), About: new("24/7")})
	must("Profile.Update", err)

	// 8. Chatwoot (2)
	_, _, err = c.Chatwoot.Get(ctx)
	must("Chatwoot.Get", err)
	_, _, err = c.Chatwoot.Update(ctx, orkesio.ChatwootConfig{Enabled: true, URL: "https://chatwoot.example.com"})
	must("Chatwoot.Update", err)

	// 9. Messages (12) + All iterator + DownloadMediaURL
	for _, err := range c.Messages.All(ctx, orkesio.MessageListParams{
		ChatID: "5511999990001@s.whatsapp.net", Search: "hi", MessageID: "m1", Category: "conversation",
		Type: "text", Direction: "in", Referral: "ad", ReferralSourceID: "r1", Starred: new(true),
		TrackSource: "crm", TrackID: "t1", Status: "delivered", After: "2027-01-01T00:00:00Z", Before: "2027-01-02T00:00:00Z",
	}) {
		must("Messages.All", err)
	}
	amt, err := orkesio.ParseDecimalAmount("49.90")
	must("ParseDecimalAmount", err)
	_, _, err = c.Messages.Send(ctx, orkesio.SendMessageParams{
		To: "5511999990001", Type: "payment",
		SendPayment: &orkesio.SendPayment{Amount: &amt, Currency: "BRL", PixKey: "chave@example.com"},
	})
	must("Messages.Send", err)
	_, _, err = c.Messages.Activity(ctx)
	must("Messages.Activity", err)
	_, _, err = c.Messages.Edit(ctx, orkesio.MessageEditParams{MessageID: "msg_1", Text: "edited"})
	must("Messages.Edit", err)
	_, err = c.Messages.Delete(ctx, "msg_1")
	must("Messages.Delete", err)
	_, _, err = c.Messages.React(ctx, orkesio.MessageReactParams{MessageID: "msg_1", Emoji: "👍"})
	must("Messages.React", err)
	_, _, err = c.Messages.Pin(ctx, orkesio.MessagePinParams{MessageID: "msg_1", Pin: true})
	must("Messages.Pin", err)
	_, _, err = c.Messages.MarkRead(ctx, orkesio.MessageReadParams{MessageIDs: []string{"msg_1"}})
	must("Messages.MarkRead", err)
	openAIKey := orkesio.NewSecret("sk-test")
	media, _, err := c.Messages.DownloadMedia(ctx, orkesio.DownloadMediaParams{MessageID: "msg_1", Transcribe: new(true), OpenAIAPIKey: &openAIKey})
	must("Messages.DownloadMedia", err)
	data, _, err := c.DownloadMediaURL(ctx, media.URL, 1024)
	must("DownloadMediaURL", err)
	if string(data) != "fake-jpeg-bytes" {
		t.Fatalf("media bytes = %q", data)
	}
	_, err = c.Messages.Reload(ctx, orkesio.MessageReloadParams{MessageID: "msg_1"})
	must("Messages.Reload", err)
	_, _, err = c.Messages.Receipts(ctx, "msg_1", orkesio.MessageReceiptsParams{Status: "read"})
	must("Messages.Receipts", err)
	_, _, err = c.Messages.UpdatePaymentStatus(ctx, orkesio.PaymentStatusUpdateParams{MessageID: "msg_pay_1", Status: "paid", Paid: new(true)})
	must("Messages.UpdatePaymentStatus", err)

	// 10. Queue (4)
	_, _, err = c.Queue.Get(ctx)
	must("Queue.Get", err)
	_, _, err = c.Queue.Clear(ctx)
	must("Queue.Clear", err)
	_, _, err = c.Queue.Settings(ctx)
	must("Queue.Settings", err)
	_, _, err = c.Queue.UpdateSettings(ctx, orkesio.QueueSettings{DelayMinSeconds: new(1), DelayMaxSeconds: new(3)})
	must("Queue.UpdateSettings", err)

	// 11. Events (1)
	for _, err := range c.Events.Stream(ctx, orkesio.StreamOptions{Events: []orkesio.EventType{orkesio.EventMessageReceived}}) {
		if err != nil && !errors.Is(err, orkesio.ErrStreamClosed) {
			must("Events.Stream", err)
		}
	}

	// 12. Webhooks (12)
	_, _, err = c.Webhooks.List(ctx)
	must("Webhooks.List", err)
	_, _, err = c.Webhooks.Create(ctx, orkesio.WebhookCreateParams{URL: "https://example.com/hook", Events: []orkesio.EventType{orkesio.EventMessageReceived}})
	must("Webhooks.Create", err)
	_, _, err = c.Webhooks.Update(ctx, orkesio.WebhookUpdateParams{WebhookID: "wh_1", Enabled: new(true)})
	must("Webhooks.Update", err)
	_, _, err = c.Webhooks.Get(ctx, "wh_1")
	must("Webhooks.Get", err)
	_, err = c.Webhooks.Delete(ctx, "wh_1")
	must("Webhooks.Delete", err)
	for _, err := range c.Webhooks.AllFailures(ctx, "wh_1", orkesio.ListOptions{Limit: 10}) {
		must("Webhooks.AllFailures", err)
	}
	_, _, err = c.Webhooks.ResendFailures(ctx, orkesio.WebhookResendParams{WebhookID: "wh_1"})
	must("Webhooks.ResendFailures", err)
	_, _, err = c.Webhooks.GetServer(ctx)
	must("Webhooks.GetServer", err)
	_, _, err = c.Webhooks.SetServer(ctx, orkesio.ServerWebhookSetParams{URL: new("https://example.com/global")})
	must("Webhooks.SetServer", err)
	_, err = c.Webhooks.DeleteServer(ctx)
	must("Webhooks.DeleteServer", err)
	for _, err := range c.Webhooks.AllServerFailures(ctx, orkesio.ListOptions{Limit: 10}) {
		must("Webhooks.AllServerFailures", err)
	}
	_, _, err = c.Webhooks.ResendServerFailures(ctx)
	must("Webhooks.ResendServerFailures", err)

	// 13. Chats (10)
	for _, err := range c.Chats.All(ctx, orkesio.ChatListParams{
		Search: "a", Type: "direct", Archived: new(false), Pinned: new(false), Unread: new(true),
		Blocked: new(false), LabelID: "lbl_1", AwaitingReply: new(true), LeadStatus: "open",
		AssignedTo: "agent1", TicketOpen: new(true), Tag: "vip", Sort: "recent", Filter: "all", Match: "any", Total: new(true),
	}) {
		must("Chats.All", err)
	}
	_, _, err = c.Chats.Update(ctx, orkesio.ChatUpdateParams{ChatID: "5511999990001@s.whatsapp.net", Archived: new(false)})
	must("Chats.Update", err)
	_, _, err = c.Chats.Count(ctx)
	must("Chats.Count", err)
	_, _, err = c.Chats.Resolve(ctx, orkesio.ChatResolveParams{Chats: []orkesio.ChatResolveItem{{ChatID: "5511999990001@s.whatsapp.net"}}})
	must("Chats.Resolve", err)
	_, _, err = c.Chats.Get(ctx, "5511999990001@s.whatsapp.net", true)
	must("Chats.Get", err)
	_, err = c.Chats.Delete(ctx, "5511999990001@s.whatsapp.net", orkesio.ChatDeleteParams{WhatsApp: new(false), Local: new(true)})
	must("Chats.Delete", err)
	_, _, err = c.Chats.Picture(ctx, "5511999990001@s.whatsapp.net", orkesio.ChatPictureParams{Size: "full", Force: new(true)})
	must("Chats.Picture", err)
	_, _, err = c.Chats.RefreshNotes(ctx, orkesio.ChatRefreshNotesParams{ChatID: "5511999990001@s.whatsapp.net"})
	must("Chats.RefreshNotes", err)
	_, err = c.Chats.SendPresence(ctx, orkesio.ChatPresenceParams{ChatID: "5511999990001@s.whatsapp.net", State: "composing"})
	must("Chats.SendPresence", err)
	_, _, err = c.Chats.RequestHistory(ctx, orkesio.ChatHistorySyncParams{ChatID: "5511999990001@s.whatsapp.net", Count: new(20)})
	must("Chats.RequestHistory", err)

	// 14. Blocks (3)
	_, _, err = c.Blocks.List(ctx)
	must("Blocks.List", err)
	_, _, err = c.Blocks.Block(ctx, orkesio.BlockContactParams{ContactID: "5511999990002@s.whatsapp.net"})
	must("Blocks.Block", err)
	_, _, err = c.Blocks.Unblock(ctx, "5511999990002@s.whatsapp.net")
	must("Blocks.Unblock", err)

	// 15. Contacts (3)
	for _, err := range c.Contacts.All(ctx, orkesio.ContactListParams{Scope: "all", Total: new(true)}) {
		must("Contacts.All", err)
	}
	_, err = c.Contacts.Save(ctx, orkesio.ContactSaveParams{ContactID: "5511999990001", Name: "Alice"})
	must("Contacts.Save", err)
	_, err = c.Contacts.Delete(ctx, "5511999990001@s.whatsapp.net")
	must("Contacts.Delete", err)

	// 16. Numbers (1)
	_, _, err = c.Numbers.Check(ctx, orkesio.NumbersCheckParams{Numbers: []string{"5511999990001"}})
	must("Numbers.Check", err)

	// 17. Leads (9)
	_, _, err = c.Leads.GetFields(ctx)
	must("Leads.GetFields", err)
	_, _, err = c.Leads.UpdateFields(ctx, map[string]string{"custom_1": "Company"})
	must("Leads.UpdateFields", err)
	_, _, err = c.Leads.ListTags(ctx)
	must("Leads.ListTags", err)
	_, _, err = c.Leads.CreateTag(ctx, orkesio.LeadTagCreateParams{Name: "VIP"})
	must("Leads.CreateTag", err)
	_, _, err = c.Leads.UpdateTag(ctx, orkesio.LeadTagUpdateParams{TagID: "tag_1", Name: new("VIP+")})
	must("Leads.UpdateTag", err)
	_, err = c.Leads.DeleteTag(ctx, "tag_1")
	must("Leads.DeleteTag", err)
	_, _, err = c.Leads.Get(ctx, "lead_1")
	must("Leads.Get", err)
	for _, err := range c.Leads.All(ctx, orkesio.LeadListParams{
		Search: "a", Status: "open", Tag: "vip", Board: "sales", Sort: "name", Filter: "all", Match: "any", Total: new(true),
	}) {
		must("Leads.All", err)
	}
	_, _, err = c.Leads.Update(ctx, orkesio.LeadUpdateParams{LeadID: "lead_1", Name: new("Alice")})
	must("Leads.Update", err)

	// 18. Labels (5)
	_, _, err = c.Labels.Create(ctx, orkesio.LabelCreateParams{Name: "Priority"})
	must("Labels.Create", err)
	_, _, err = c.Labels.Update(ctx, orkesio.LabelUpdateParams{LabelID: "lbl_1", Name: "High"})
	must("Labels.Update", err)
	_, _, err = c.Labels.List(ctx)
	must("Labels.List", err)
	_, err = c.Labels.Delete(ctx, "lbl_1")
	must("Labels.Delete", err)
	_, _, err = c.Labels.Sync(ctx, orkesio.LabelSyncParams{Full: new(true)})
	must("Labels.Sync", err)

	// 19. Groups (10)
	for _, err := range c.Groups.All(ctx, orkesio.GroupListParams{Search: "Team", Participants: new(true), Refresh: new(false)}) {
		must("Groups.All", err)
	}
	_, _, err = c.Groups.Create(ctx, orkesio.GroupCreateParams{Name: "Team", Participants: []string{"5511999990001"}})
	must("Groups.Create", err)
	_, _, err = c.Groups.Update(ctx, orkesio.GroupUpdateParams{GroupID: "120363000000000001@g.us", Name: new("Team 2")})
	must("Groups.Update", err)
	_, _, err = c.Groups.Get(ctx, "120363000000000001@g.us", orkesio.GroupGetParams{Participants: new(true), Include: "invite", Refresh: new(false)})
	must("Groups.Get", err)
	_, _, err = c.Groups.UpdateParticipants(ctx, orkesio.GroupParticipantsParams{GroupID: "120363000000000001@g.us", Action: "add", Participants: []string{"5511999990002"}})
	must("Groups.UpdateParticipants", err)
	_, _, err = c.Groups.ResetInviteLink(ctx, "120363000000000001@g.us")
	must("Groups.ResetInviteLink", err)
	_, _, err = c.Groups.UpdateSubgroups(ctx, orkesio.CommunitySubgroupsParams{GroupID: "120363000000000001@g.us", Action: "add", GroupIDs: []string{"120363000000000003@g.us"}})
	must("Groups.UpdateSubgroups", err)
	_, _, err = c.Groups.GetInvite(ctx, "INVITE123")
	must("Groups.GetInvite", err)
	_, _, err = c.Groups.AcceptInvite(ctx, "INVITE123")
	must("Groups.AcceptInvite", err)
	_, err = c.Groups.Leave(ctx, "120363000000000001@g.us")
	must("Groups.Leave", err)

	// 20. StatusPosts (2)
	for _, err := range c.StatusPosts.All(ctx, orkesio.ListOptions{Limit: 10}) {
		must("StatusPosts.All", err)
	}
	_, _, err = c.StatusPosts.Post(ctx, orkesio.StatusPostCreateParams{Type: "text", Text: "Hello"})
	must("StatusPosts.Post", err)

	// 21. Calls (4)
	_, _, err = c.Calls.Make(ctx, orkesio.CallMakeParams{To: "5511999990001"})
	must("Calls.Make", err)
	_, err = c.Calls.Reject(ctx, orkesio.CallRejectParams{CallID: "call_1"})
	must("Calls.Reject", err)
	_, _, err = c.Calls.CreateToken(ctx, orkesio.CallTokenParams{TTLSeconds: new(300)})
	must("Calls.CreateToken", err)
	_, _, err = c.Calls.ListAgents(ctx)
	must("Calls.ListAgents", err)

	// 22. Replies (5)
	for _, err := range c.Replies.All(ctx, orkesio.ListOptions{Limit: 10}) {
		must("Replies.All", err)
	}
	_, _, err = c.Replies.Create(ctx, orkesio.ReplyCreateParams{Shortcut: "/hi", Message: &orkesio.ReplyMessage{Type: "text", Text: "hi"}})
	must("Replies.Create", err)
	_, _, err = c.Replies.Update(ctx, orkesio.ReplyUpdateParams{ReplyID: "rep_1", Shortcut: new("/hello")})
	must("Replies.Update", err)
	_, _, err = c.Replies.Get(ctx, "rep_1")
	must("Replies.Get", err)
	_, err = c.Replies.Delete(ctx, "rep_1")
	must("Replies.Delete", err)

	// 23. Campaigns (8)
	for _, err := range c.Campaigns.All(ctx, orkesio.CampaignListParams{Status: "scheduled"}) {
		must("Campaigns.All", err)
	}
	_, _, err = c.Campaigns.Create(ctx, orkesio.CampaignCreateParams{Name: "Launch"})
	must("Campaigns.Create", err)
	_, _, err = c.Campaigns.Update(ctx, orkesio.CampaignUpdateParams{CampaignID: "cmp_1", Status: new("paused")})
	must("Campaigns.Update", err)
	_, _, err = c.Campaigns.DeleteMany(ctx, orkesio.CampaignDeleteManyParams{Status: "completed", OlderThanHours: new(24), All: new(false)})
	must("Campaigns.DeleteMany", err)
	_, _, err = c.Campaigns.Stats(ctx)
	must("Campaigns.Stats", err)
	_, _, err = c.Campaigns.Get(ctx, "cmp_1")
	must("Campaigns.Get", err)
	_, err = c.Campaigns.Delete(ctx, "cmp_1")
	must("Campaigns.Delete", err)
	for _, err := range c.Campaigns.AllMessages(ctx, "cmp_1", orkesio.CampaignMessagesParams{Status: "sent", To: "5511999990001"}) {
		must("Campaigns.AllMessages", err)
	}

	// 24. Newsletters (20)
	_, _, err = c.Newsletters.List(ctx)
	must("Newsletters.List", err)
	_, _, err = c.Newsletters.Create(ctx, orkesio.NewsletterCreateParams{Name: "News"})
	must("Newsletters.Create", err)
	_, _, err = c.Newsletters.Update(ctx, orkesio.NewsletterUpdateParams{NewsletterID: "120363000000000002@newsletter", Name: new("News 2")})
	must("Newsletters.Update", err)
	for _, err := range c.Newsletters.AllSearch(ctx, orkesio.NewsletterSearchParams{Search: "tech"}) {
		must("Newsletters.AllSearch", err)
	}
	_, _, err = c.Newsletters.GetInvite(ctx, "KEY123")
	must("Newsletters.GetInvite", err)
	_, _, err = c.Newsletters.Get(ctx, "120363000000000002@newsletter")
	must("Newsletters.Get", err)
	_, err = c.Newsletters.Delete(ctx, "120363000000000002@newsletter")
	must("Newsletters.Delete", err)
	_, err = c.Newsletters.Unfollow(ctx, "120363000000000002@newsletter")
	must("Newsletters.Unfollow", err)
	_, _, err = c.Newsletters.SubscribeLiveUpdates(ctx, "120363000000000002@newsletter")
	must("Newsletters.SubscribeLiveUpdates", err)
	_, err = c.Newsletters.Follow(ctx, "120363000000000002@newsletter")
	must("Newsletters.Follow", err)
	for _, err := range c.Newsletters.AllPosts(ctx, "120363000000000002@newsletter", orkesio.ListOptions{Limit: 10}) {
		must("Newsletters.AllPosts", err)
	}
	_, err = c.Newsletters.MarkPostsViewed(ctx, orkesio.NewsletterMarkViewedParams{NewsletterID: "120363000000000002@newsletter", ServerIDs: []int{1}})
	must("Newsletters.MarkPostsViewed", err)
	_, err = c.Newsletters.DeletePost(ctx, "120363000000000002@newsletter", "np_1")
	must("Newsletters.DeletePost", err)
	_, _, err = c.Newsletters.EditPost(ctx, orkesio.NewsletterEditPostParams{NewsletterID: "120363000000000002@newsletter", MessageID: "np_1", Text: "updated"})
	must("Newsletters.EditPost", err)
	_, err = c.Newsletters.ReactToPost(ctx, orkesio.NewsletterReactPostParams{NewsletterID: "120363000000000002@newsletter", MessageID: "np_1", Emoji: "🔥"})
	must("Newsletters.ReactToPost", err)
	_, err = c.Newsletters.InviteAdmin(ctx, orkesio.NewsletterAdminParams{NewsletterID: "120363000000000002@newsletter", UserID: "5511999990002@s.whatsapp.net"})
	must("Newsletters.InviteAdmin", err)
	_, err = c.Newsletters.AcceptAdmin(ctx, "120363000000000002@newsletter")
	must("Newsletters.AcceptAdmin", err)
	_, err = c.Newsletters.RemoveAdmin(ctx, "120363000000000002@newsletter", "5511999990002@s.whatsapp.net")
	must("Newsletters.RemoveAdmin", err)
	_, err = c.Newsletters.RevokeAdminInvite(ctx, "120363000000000002@newsletter", "5511999990002@s.whatsapp.net")
	must("Newsletters.RevokeAdminInvite", err)
	_, err = c.Newsletters.TransferOwner(ctx, orkesio.NewsletterTransferOwnerParams{NewsletterID: "120363000000000002@newsletter", UserID: "5511999990002@s.whatsapp.net", StayAdmin: new(true)})
	must("Newsletters.TransferOwner", err)

	// 25. Business (12)
	price, err := orkesio.NewMillies(19990)
	must("NewMillies", err)
	_, _, err = c.Business.GetProfile(ctx, "5511999990001@s.whatsapp.net")
	must("Business.GetProfile", err)
	_, _, err = c.Business.UpdateProfile(ctx, orkesio.BusinessProfileUpdateParams{Description: new("Store")})
	must("Business.UpdateProfile", err)
	_, _, err = c.Business.ListCategories(ctx)
	must("Business.ListCategories", err)
	for _, err := range c.Business.AllProducts(ctx, orkesio.CatalogProductsListParams{ChatID: "5511999990001@s.whatsapp.net"}) {
		must("Business.AllProducts", err)
	}
	_, _, err = c.Business.CreateProduct(ctx, orkesio.CatalogProductCreateParams{Name: "Plan", Currency: "BRL", Price: &price})
	must("Business.CreateProduct", err)
	_, _, err = c.Business.UpdateProduct(ctx, orkesio.CatalogProductUpdateParams{ProductID: "prod_1", Price: &price})
	must("Business.UpdateProduct", err)
	_, _, err = c.Business.GetProduct(ctx, "prod_1", "5511999990001@s.whatsapp.net")
	must("Business.GetProduct", err)
	_, err = c.Business.DeleteProduct(ctx, "prod_1")
	must("Business.DeleteProduct", err)
	for _, err := range c.Business.AllCollections(ctx, orkesio.ListOptions{Limit: 10}) {
		must("Business.AllCollections", err)
	}
	_, _, err = c.Business.CreateCollection(ctx, orkesio.CatalogCollectionCreateParams{Name: "Featured", ProductIDs: []string{"prod_1"}})
	must("Business.CreateCollection", err)
	_, _, err = c.Business.UpdateCollection(ctx, orkesio.CatalogCollectionUpdateParams{CollectionID: "col_1", Name: new("Top")})
	must("Business.UpdateCollection", err)
	_, err = c.Business.DeleteCollection(ctx, "col_1")
	must("Business.DeleteCollection", err)

	// Match every recorded request against the 156 expected OpenAPI templates.
	for _, req := range srv.Requests() {
		if req.Path == "/media/temp" {
			continue
		}
		for opKey := range expectedOps {
			method, tmpl, _ := strings.Cut(opKey, " ")
			if req.Method == method && matchPathTemplate(tmpl, req.Path) {
				expectedOps[opKey] = true
			}
		}
	}

	var missing []string
	for opKey, hit := range expectedOps {
		if !hit {
			missing = append(missing, opKey)
		}
	}
	if len(missing) > 0 {
		t.Fatalf("uncovered OpenAPI operations (%d): %v", len(missing), missing)
	}
}

// matchPathTemplate reports whether concretePath matches an OpenAPI path
// template such as "/newsletters/{newsletter_id}/messages/{message_id}".
func matchPathTemplate(tmpl, concretePath string) bool {
	tParts := strings.Split(strings.Trim(tmpl, "/"), "/")
	pParts := strings.Split(strings.Trim(concretePath, "/"), "/")
	if len(tParts) != len(pParts) {
		return false
	}
	for i := range tParts {
		if strings.HasPrefix(tParts[i], "{") && strings.HasSuffix(tParts[i], "}") {
			if pParts[i] == "" {
				return false
			}
			continue
		}
		if tParts[i] != pParts[i] {
			return false
		}
	}
	return true
}
