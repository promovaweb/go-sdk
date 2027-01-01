package orkesio_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	orkesio "github.com/promovaweb/go-sdk/connectors/orkesio"
)

// TestTypedObjectsRoundTrip verifies that typed request and response objects
// across all domains serialize and deserialize cleanly over a fake HTTP server.
func TestTypedObjectsRoundTrip(t *testing.T) {
	t.Parallel()

	var lastBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		lastBody = nil
		if r.Body != nil {
			_ = json.NewDecoder(r.Body).Decode(&lastBody)
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Method + " " + r.URL.Path {
		case "GET /status":
			_, _ = w.Write([]byte(`{
				"info":"Server health check completed",
				"build":{"version":"3.1.8","revision":"abc123","date":"2027-01-01"},
				"instance_counts":{"total":10,"connected":8,"reconnecting":1,"connecting":0,"queued_reconnect":0,"disconnected":1,"hibernated":0,"other":0,"observed_at":"2027-01-01T00:00:00Z"},
				"status":{"server_status":"running","total_instances":8,"last_check":"2027-01-01T00:00:00Z","dc":"br-sp","node":"n1","database_status":"","database_error":"","checked_instance":{"id":"inb_1","is_healthy":true,"connection_status":"connected","message":"ok"},"reconnecting_instances":1,"reconnecting_instances_oldest":"2027-01-01T00:00:00Z"},
				"api_usage":{"since":"2027-01-01T00:00:00Z","instances_v1":1,"instances_v2":9,"webhooks_v1":10,"webhooks_v2":90}
			}`))
		case "GET /webhooks/wh_1":
			_, _ = w.Write([]byte(`{
				"id":"wh_1","url":"https://example.com/hook","enabled":true,
				"health":{"status":"ok","avg_ms":12,"p95_ms":25,"avg_queue_wait_ms":3,"timeouts":0,"last_success_at":"2027-01-01T00:00:00Z","fail_count":0,"failing_since":"","last_error":"","disabled_at":"","sample":50,"stats_since":"2027-01-01T00:00:00Z"}
			}`))
		case "GET /integrations/chatwoot":
			_, _ = w.Write([]byte(`{
				"enabled":true,"url":"https://cw.example.com","account_id":1,"chatwoot_inbox_id":2,
				"integration_status":{"status":"ok","connection_ok":true,"credentials_ok":true,"chatwoot_inbox_exists":true,"chatwoot_inbox_name":"Sales","webhook_configured":true,"webhook_url":"https://api.example.com/cw","expected_webhook_url":"https://api.example.com/cw","error_message":"","details":["ok"],"message":"healthy"}
			}`))
		case "GET /inbox/proxy":
			_, _ = w.Write([]byte(`{
				"mode":"custom","effective_mode":"internal","effective_detail":"managed_pool","fallback":"internal",
				"fallback_state":{"active":true,"reason":"timeout","active_since":"2027-01-01T00:00:00Z"}
			}`))
		case "GET /proxy-regions/countries":
			_, _ = w.Write([]byte(`{"countries":[{"value":"br","label":"Brazil"}]}`))
		case "GET /proxy-regions/cities":
			_, _ = w.Write([]byte(`{"country":"br","state":"sp","cities":[{"value":"saopaulo","label":"São Paulo","state":"sp","state_label":"São Paulo","raw_city":"sao_paulo"}]}`))
		case "POST /inbox/create":
			_, _ = w.Write([]byte(`{
				"id":"inb_1","name":"Main",
				"queue":{"delay_min_seconds":1,"delay_max_seconds":3},
				"lead_fields":[{"key":"field01","name":"Company"}]
			}`))
		case "POST /inbox/token/rotate":
			_, _ = w.Write([]byte(`{
				"token":"new-tok","rotated_at":"2027-01-01T00:00:00Z",
				"impacts":{"chatwoot_reconfigure_requested":true,"proxy_relay_reconnect_required":false,"long_lived_clients_closed":true},
				"warnings":["reconnect"]
			}`))
		case "GET /inbox/devices":
			_, _ = w.Write([]byte(`{"account_id":"5511999990000@s.whatsapp.net","self_device":2,"devices":[{"device":0,"primary":true,"hosted":false},{"device":2,"primary":false,"hosted":true}]}`))
		case "GET /inbox/history-sync":
			_, _ = w.Write([]byte(`{
				"request_id":"hs_1","progress":100,"processing_complete":true,"diagnosis":["ok"],
				"received":{"contacts":5,"inline_contacts":2,"labels":1,"notifications":1,"chunks":{"recent":1},"chunks_ok":1,"chunks_aborted":0,"conversations":3,"messages":20,"pushnames":4,"calls":1,"skipped_filtered":0,"skipped_malformed":0},
				"emitted":{"history.batch":{"batches":2,"items":20}},
				"webhooks":[{"url":"https://example.com/hook","pending":0,"delivered":2,"failed":0,"not_subscribed":0,"queue_dropped":0,"skipped":0,"by_event":{"history.batch":{"pending":0,"delivered":2,"failed":0,"not_subscribed":0,"queue_dropped":0,"skipped":0}},"last_status_code":200,"last_error":""}],
				"events":[{"at":"2027-01-01T00:00:00Z","stage":"done","status":"ok","detail":"finished"}]
			}`))
		case "GET /inbox/limits":
			_, _ = w.Write([]byte(`{
				"can_start_chats":false,
				"restriction":{"code":"new_chat_limit","message":"limit reached","until":"2027-01-02T00:00:00Z"},
				"quota":{"used":100,"total":100,"resets_at":"2027-01-02T00:00:00Z"}
			}`))
		case "GET /leads/lead_1":
			_, _ = w.Write([]byte(`{"id":"lead_1","fields":{"field01":"Acme"},"identities":[{"channel":"whatsapp","id":"5511999990001@s.whatsapp.net","username":"alice"}]}`))
		case "GET /leads/fields":
			_, _ = w.Write([]byte(`{"fields":[{"key":"field01","name":"Company"}]}`))
		case "GET /blocks":
			_, _ = w.Write([]byte(`{"blocks":["5511999990002@s.whatsapp.net"]}`))
		case "POST /calls":
			_, _ = w.Write([]byte(`{
				"call":{"id":"call_1","chat":{"id":"5511999990001@s.whatsapp.net","type":"direct"},"author":{"id":"5511999990001@s.whatsapp.net","name":"Alice"},"direction":"out","sent_by_api":true,"video":false,"status":"offered","duration_seconds":0,"at":"2027-01-01T00:00:00Z"},
				"audio":{"queued":true}
			}`))
		case "GET /calls/agents":
			_, _ = w.Write([]byte(`{"items":[{"id":"ag_1","name":"Desk","principal":true,"inbox_id":"inb_1","connections":2,"servers":1}]}`))
		case "GET /chats/c1":
			_, _ = w.Write([]byte(`{
				"id":"c1","type":"direct",
				"assigned_user":{"id":"u1","name":"Bob"},
				"last_message_author":{"id":"5511999990001@s.whatsapp.net","name":"Alice"},
				"group":{"is_admin":true,"is_member":true,"announce":false,"community":false,"parent_community":{"id":"com@g.us","name":"Comm"}},
				"common_groups":[{"id":"g1@g.us","name":"Team","community":false,"parent_community":{"id":"com@g.us","name":"Comm"}}],
				"ad":{"source_type":"ad","source_id":"ad1","source_url":"https://fb.me/1","headline":"Hi","body":"Offer","media_type":"image","media_url":"https://cdn/1","thumbnail_url":"https://cdn/t","ctwa_clid":"cl1","welcome_message":"Hello","clicked_at":"2027-01-01T00:00:00Z"}
			}`))
		case "GET /chats/count":
			_, _ = w.Write([]byte(`{
				"total_chats":{"total":5,"unread":2},
				"open_chats":{"total":3,"unread":1},
				"archived_chats":{"total":1,"unread":0},
				"group_chats":{"total":1,"unread":1},
				"blocked_chats":{"total":0,"unread":0},
				"label_counts":[{"id":"l1","name":"VIP","total":2,"unread":1}],
				"attendant_counts":[{"id":"u1","name":"Bob","total":3,"unread":1}],
				"tag_counts":[{"name":"hot","total":1,"unread":1}]
			}`))
		case "POST /chats/resolve":
			_, _ = w.Write([]byte(`{"resolved":1}`))
		case "POST /chats/notes/refresh":
			_, _ = w.Write([]byte(`{"notes":"VIP customer","source":"whatsapp"}`))
		case "POST /groups":
			_, _ = w.Write([]byte(`{
				"group":{
					"id":"g1@g.us","name":"Team",
					"name_set_by":{"id":"u1"},"description_set_by":{"id":"u1"},"owner":{"id":"u1"},
					"parent_community":{"id":"com@g.us","name":"Comm"},
					"participants":[{"id":"u1","phone":"5511999990001","display_name":"Alice","role":"admin"}],
					"pending_requests":[{"id":"u2","phone":"5511999990002","requested_at":"2027-01-01T00:00:00Z"}]
				},
				"failed":[{"participant":"5511999990003","error":"privacy"}]
			}`))
		case "POST /groups/participants":
			_, _ = w.Write([]byte(`{
				"results":[{"participant":"5511999990003","ok":false,"error":"privacy","add_request":{"code":"abc","expires_at":"2027-01-02T00:00:00Z"}}],
				"history":{"sent":true,"message_count":5}
			}`))
		case "POST /groups/subgroups":
			_, _ = w.Write([]byte(`{"results":[{"group_id":"g1@g.us","ok":true}]}`))
		case "GET /business-profiles/biz1":
			_, _ = w.Write([]byte(`{
				"id":"biz1",
				"categories":[{"id":"c1","name":"Software"}],
				"business_hours":{"timezone":"America/Sao_Paulo","days":[{"day":"mon","mode":"specific_hours","open_time":"09:00","close_time":"18:00"}]},
				"options":{"cart_enabled":"true"}
			}`))
		case "GET /business-categories":
			_, _ = w.Write([]byte(`{"categories":[{"id":"c1","name":"Software"}]}`))
		case "POST /catalog/products":
			_, _ = w.Write([]byte(`{
				"id":"p1","name":"Plan","price":"19990","currency":"BRL",
				"sale_price":{"price":"14990","start_date":"2027-01-01","end_date":"2027-01-31"},
				"compliance_info":{"country_code_origin":"BR","importer_name":"Acme","importer_address":{"street1":"Rua 1","street2":"Sala 2","city":"SP","region":"SP","postal_code":"01000-000","country_code":"BR"}},
				"media":{"images":[{"id":"img1","original_image_url":"https://cdn/1","request_image_url":"https://cdn/r1"}],"videos":[{"id":"vid1","original_video_url":"https://cdn/v1","thumbnail_url":"https://cdn/vt1"}]},
				"status_info":{"status":"approved","can_appeal":false},
				"variant_info":{"listing_details":{"description":"Sizes","lowest_price":"14990","multi_price":"true"},"availability":{"in_stock":true},"types":[{"name":"Size"}],"variant_properties":[{"name":"Size","value":"M"}]}
			}`))
		case "GET /catalog/collections":
			_, _ = w.Write([]byte(`{
				"collections":[{"id":"col1","name":"Featured","status_info":{"status":"approved","can_appeal":false,"commerce_url":"https://wa.me/c/1","reject_reason":""},"products":[{"id":"p1","name":"Plan"}]}]
			}`))
		case "POST /messages":
			_, _ = w.Write([]byte(`{
				"id":"m1","type":"carousel",
				"forwarded_from":{"newsletter_id":"nl1@newsletter","name":"News"},
				"reactions":[{"emoji":"👍","count":2,"mine":true}],
				"referral":{"source_type":"ad","source_id":"ad1","source_url":"https://fb.me/1","headline":"Hi","body":"Offer","media_type":"image","media_url":"https://cdn/1","thumbnail_url":"https://cdn/t","ctwa_clid":"cl1","welcome_message":"Hi"},
				"warning":{"error":"partial","message":"note"},
				"contacts":[{"name":"Alice","phones":[{"number":"5511999990001","wa_id":"5511999990001@s.whatsapp.net"}],"vcard":"BEGIN:VCARD"}],
				"choices":["Yes",{"id":"b1","title":"Open","description":"More","action":"url","value":"https://example.com","section":"Main"}],
				"results":{"options":[{"name":"Yes","count":3}],"my_vote":["Yes"]},
				"poll":{"id":"poll_1","preview":"Choose"},
				"cards":[{"type":"image","mime_type":"image/jpeg","url":"https://cdn/1","text":"Card 1","choices":[{"id":"c1","title":"Buy","action":"reply"}]}],
				"flow_action_payload":{"screen":"START","data":{"step":1}},
				"items":[{"name":"Item 1","quantity":2,"amount":10.50}],
				"event":{"id":"ev_1"},
				"target":{"id":"m0"},
				"participants":[{"id":"u1","name":"Alice"}],
				"by":{"id":"u0","name":"Admin"}
			}`))
		case "GET /messages/activity":
			_, _ = w.Write([]byte(`{
				"generated_at":"2027-01-01T00:00:00Z","coverage":"available_local_records",
				"sent_api":10,"sent_other":2,"received":15,"group_sent_api":1,"group_sent_other":0,"group_received":3,
				"buckets":[{"start_at":"2027-01-01T00:00:00Z","sent_api":1,"sent_other":0,"received":2,"group_sent_api":0,"group_sent_other":0,"group_received":0}],
				"contacts":{"contacted":5,"returned":3,"without_return":2,"aliases_resolved":true},
				"inventory":{"chats":10,"address_book_contacts":20,"groups":2},
				"session_ready":true,
				"webhook_errors":[{"created_at":"2027-01-01T00:00:00Z","event":"message.received","status_code":500,"attempts":3,"kind":"http"}]
			}`))
		case "POST /messages/read":
			_, _ = w.Write([]byte(`{"results":[{"message_id":"m1","ok":true}]}`))
		case "GET /messages/m1/receipts":
			_, _ = w.Write([]byte(`{"summary":{"delivered":3,"read":2},"receipts":[{"participant":{"id":"u1","name":"Alice"},"status":"read","at":"2027-01-01T00:00:00Z"}],"source":"memory"}`))
		case "PATCH /inbox/profile":
			_, _ = w.Write([]byte(`{"id":"inb_1","name":"Main"}`))
		case "POST /campaigns":
			_, _ = w.Write([]byte(`{"id":"cmp_1","name":"Launch","status":"scheduled"}`))
		case "GET /campaigns/cmp_1/messages":
			_, _ = w.Write([]byte(`{"messages":[{"id":"m1","type":"text","text":"hi"}]}`))
		case "POST /replies":
			_, _ = w.Write([]byte(`{"id":"rep_1","shortcut":"/hi","message":{"type":"text","text":"hi"}}`))
		case "POST /status-posts":
			_, _ = w.Write([]byte(`{"message":{"id":"st_1","type":"text","text":"hi"},"audience":{"count":10,"discarded":[{"input":"bad","reason":"invalid"}]}}`))
		case "POST /newsletters":
			_, _ = w.Write([]byte(`{"id":"nl1@newsletter","name":"News"}`))
		case "GET /newsletters/nl1@newsletter/messages":
			_, _ = w.Write([]byte(`{"messages":[{"id":"np_1","server_id":1,"reactions":{"👍":5}}]}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	c, err := orkesio.NewClient(
		orkesio.WithBaseURL(srv.URL),
		orkesio.WithToken(orkesio.NewSecret("tok")),
		orkesio.WithInboxID("inb_1"),
		orkesio.WithAdminToken(orkesio.NewSecret("adm")),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	ctx := context.Background()

	// Server status
	st, _, err := c.Server.Status(ctx)
	if err != nil || st.Build == nil || st.Build.Version != "3.1.8" || st.InstanceCounts.Connected != 8 || st.Status.CheckedInstance.ID != "inb_1" || st.APIUsage.InstancesV2 != 9 {
		t.Fatalf("Server.Status = (%+v, %v)", st, err)
	}

	// Webhook health
	wh, _, err := c.Webhooks.Get(ctx, "wh_1")
	if err != nil || wh.Health == nil || wh.Health.P95MS != 25 {
		t.Fatalf("Webhooks.Get = (%+v, %v)", wh, err)
	}

	// Chatwoot status
	cw, _, err := c.Chatwoot.Get(ctx)
	if err != nil || cw.IntegrationStatus == nil || !cw.IntegrationStatus.WebhookConfigured {
		t.Fatalf("Chatwoot.Get = (%+v, %v)", cw, err)
	}

	// Proxy & regions & inbox create/rotate
	px, _, err := c.Proxy.Get(ctx)
	if err != nil || px.EffectiveDetail != "managed_pool" || px.FallbackState == nil || !px.FallbackState.Active {
		t.Fatalf("Proxy.Get = (%+v, %v)", px, err)
	}
	countries, _, err := c.Proxy.ListCountries(ctx)
	if err != nil || len(countries) != 1 || countries[0].Value != "br" {
		t.Fatalf("Proxy.ListCountries = (%+v, %v)", countries, err)
	}
	cities, _, err := c.Proxy.ListCities(ctx, orkesio.ProxyRegionCitiesParams{Country: "br", State: "sp"})
	if err != nil || len(cities.Cities) != 1 || cities.Cities[0].RawCity != "sao_paulo" {
		t.Fatalf("Proxy.ListCities = (%+v, %v)", cities, err)
	}
	inb, _, err := c.Inboxes.Create(ctx, orkesio.InboxCreateParams{Name: "Main", Proxy: &orkesio.ProxyRegionParams{Country: "br", State: "sp", City: "saopaulo"}})
	if err != nil || inb.Queue == nil || len(inb.LeadFields) != 1 || inb.LeadFields[0].Key != "field01" {
		t.Fatalf("Inboxes.Create = (%+v, %v)", inb, err)
	}
	rot, _, err := c.Inboxes.RotateToken(ctx, orkesio.InboxTokenRotateParams{InboxID: "inb_1"})
	if err != nil || rot.Impacts == nil || !rot.Impacts.ChatwootReconfigureRequested {
		t.Fatalf("Inboxes.RotateToken = (%+v, %v)", rot, err)
	}

	// Account devices, history sync, limits
	devs, _, err := c.Account.ListDevices(ctx)
	if err != nil || devs.SelfDevice != 2 || len(devs.Devices) != 2 || !devs.Devices[1].Hosted {
		t.Fatalf("Account.ListDevices = (%+v, %v)", devs, err)
	}
	hs, _, err := c.Account.HistorySyncStatus(ctx)
	if err != nil || hs.Received == nil || hs.Received.Messages != 20 || hs.Emitted["history.batch"].Items != 20 || len(hs.Webhooks) != 1 || len(hs.Events) != 1 {
		t.Fatalf("Account.HistorySyncStatus = (%+v, %v)", hs, err)
	}
	lim, _, err := c.Account.MessageLimits(ctx)
	if err != nil || lim.Restriction == nil || lim.Restriction.Code != "new_chat_limit" || lim.Quota == nil || lim.Quota.Used != 100 {
		t.Fatalf("Account.MessageLimits = (%+v, %v)", lim, err)
	}

	// Leads, blocks, calls
	lead, _, err := c.Leads.Get(ctx, "lead_1")
	if err != nil || lead.Fields["field01"] != "Acme" || len(lead.Identities) != 1 || lead.Identities[0].Username != "alice" {
		t.Fatalf("Leads.Get = (%+v, %v)", lead, err)
	}
	lfields, _, err := c.Leads.GetFields(ctx)
	if err != nil || len(lfields) != 1 || lfields[0].Key != "field01" {
		t.Fatalf("Leads.GetFields = (%+v, %v)", lfields, err)
	}
	blocks, _, err := c.Blocks.List(ctx)
	if err != nil || len(blocks) != 1 {
		t.Fatalf("Blocks.List = (%+v, %v)", blocks, err)
	}
	callRes, _, err := c.Calls.Make(ctx, orkesio.CallMakeParams{To: "5511999990001"})
	if err != nil || callRes.Call == nil || !callRes.Call.SentByAPI || callRes.Audio == nil || !callRes.Audio.Queued {
		t.Fatalf("Calls.Make = (%+v, %v)", callRes, err)
	}
	agents, _, err := c.Calls.ListAgents(ctx)
	if err != nil || len(agents) != 1 || agents[0].Connections != 2 {
		t.Fatalf("Calls.ListAgents = (%+v, %v)", agents, err)
	}

	// Chats & Groups
	chat, _, err := c.Chats.Get(ctx, "c1", false)
	if err != nil || chat.AssignedUser == nil || chat.Ad == nil || chat.Ad.CTWAClID != "cl1" || len(chat.CommonGroups) != 1 {
		t.Fatalf("Chats.Get = (%+v, %v)", chat, err)
	}
	cnt, _, err := c.Chats.Count(ctx)
	if err != nil || cnt.TotalChats == nil || cnt.TotalChats.Total != 5 || len(cnt.TagCounts) != 1 {
		t.Fatalf("Chats.Count = (%+v, %v)", cnt, err)
	}
	if _, _, err = c.Chats.Resolve(ctx, orkesio.ChatResolveParams{Chats: []orkesio.ChatResolveItem{{ChatID: "c1"}}}); err != nil {
		t.Fatalf("Chats.Resolve: %v", err)
	}
	notes, _, err := c.Chats.RefreshNotes(ctx, orkesio.ChatRefreshNotesParams{ChatID: "c1"})
	if err != nil || notes.Notes != "VIP customer" {
		t.Fatalf("Chats.RefreshNotes = (%+v, %v)", notes, err)
	}
	grpRes, _, err := c.Groups.Create(ctx, orkesio.GroupCreateParams{Name: "Team"})
	if err != nil || grpRes.Group.Owner == nil || len(grpRes.Group.Participants) != 1 || len(grpRes.Group.PendingRequests) != 1 || len(grpRes.Failed) != 1 {
		t.Fatalf("Groups.Create = (%+v, %v)", grpRes, err)
	}
	partRes, _, err := c.Groups.UpdateParticipants(ctx, orkesio.GroupParticipantsParams{GroupID: "g1@g.us", Action: "add", Participants: []string{"5511999990003"}})
	if err != nil || len(partRes.Results) != 1 || partRes.Results[0].AddRequest == nil || partRes.History == nil || !partRes.History.Sent {
		t.Fatalf("Groups.UpdateParticipants = (%+v, %v)", partRes, err)
	}
	subRes, _, err := c.Groups.UpdateSubgroups(ctx, orkesio.CommunitySubgroupsParams{GroupID: "com@g.us", Action: "add", GroupIDs: []string{"g1@g.us"}})
	if err != nil || len(subRes.Results) != 1 || !subRes.Results[0].OK {
		t.Fatalf("Groups.UpdateSubgroups = (%+v, %v)", subRes, err)
	}

	// Business & Catalog
	bp, _, err := c.Business.GetProfile(ctx, "biz1")
	if err != nil || bp.BusinessHours == nil || len(bp.BusinessHours.Days) != 1 || bp.Options["cart_enabled"] != "true" {
		t.Fatalf("Business.GetProfile = (%+v, %v)", bp, err)
	}
	cats, _, err := c.Business.ListCategories(ctx)
	if err != nil || len(cats) != 1 || cats[0].Name != "Software" {
		t.Fatalf("Business.ListCategories = (%+v, %v)", cats, err)
	}
	prod, _, err := c.Business.CreateProduct(ctx, orkesio.CatalogProductCreateParams{
		Name: "Plan",
		ComplianceInfo: &orkesio.BusinessComplianceInfo{
			CountryCodeOrigin: "BR",
			ImporterName:      "Acme",
			ImporterAddress:   &orkesio.BusinessAddress{Street1: "Rua 1", City: "SP", CountryCode: "BR"},
		},
	})
	if err != nil || prod.SalePrice == nil || prod.Media == nil || len(prod.Media.Images) != 1 || prod.VariantInfo == nil || prod.VariantInfo.ListingDetails.Description != "Sizes" {
		t.Fatalf("Business.CreateProduct = (%+v, %v)", prod, err)
	}
	cols, _, err := c.Business.ListCollections(ctx, orkesio.ListOptions{})
	if err != nil || len(cols.Items) != 1 || cols.Items[0].StatusInfo == nil || len(cols.Items[0].Products) != 1 {
		t.Fatalf("Business.ListCollections = (%+v, %v)", cols, err)
	}

	// Messages, activity, read, receipts
	msg, _, err := c.Messages.Send(ctx, orkesio.SendMessageParams{
		To:          "5511999990001",
		Type:        "poll",
		Text:        "Pick one",
		LinkPreview: new(false),
		Poll:        &orkesio.SendPollRef{ID: "poll_1"},
		Choices:     []orkesio.MessageChoice{orkesio.NewPollChoice("Yes"), {ID: "b1", Title: "Open", Action: "url", Value: "https://example.com"}},
		Cards:       []orkesio.SendCarouselCard{{Type: "image", URL: "https://cdn/1", Text: "Card"}},
		Contacts:    []orkesio.SendContactCard{{Name: "Alice", Phones: []orkesio.ContactPhone{{Number: "5511999990001"}}, Organization: "Acme"}},
		Stickers:    []orkesio.SendStickerItem{{URL: "https://cdn/s.webp", Emojis: []string{"😀"}}},
	})
	if err != nil || msg.ForwardedFrom == nil || len(msg.Reactions) != 1 || msg.Referral == nil || msg.Warning == nil || len(msg.Choices) != 2 || msg.Results == nil || msg.FlowActionPayload == nil {
		t.Fatalf("Messages.Send = (%+v, %v)", msg, err)
	}
	payItems, err := msg.PaymentItems()
	if err != nil || len(payItems) != 1 || payItems[0].Name != "Item 1" {
		t.Fatalf("Message.PaymentItems = (%+v, %v)", payItems, err)
	}
	act, _, err := c.Messages.Activity(ctx)
	if err != nil || act.SentAPI != 10 || len(act.Buckets) != 1 || act.Contacts == nil || act.Inventory == nil || len(act.WebhookErrors) != 1 {
		t.Fatalf("Messages.Activity = (%+v, %v)", act, err)
	}
	readRes, _, err := c.Messages.MarkRead(ctx, orkesio.MessageReadParams{MessageIDs: []string{"m1"}})
	if err != nil || len(readRes.Results) != 1 || !readRes.Results[0].OK {
		t.Fatalf("Messages.MarkRead = (%+v, %v)", readRes, err)
	}
	rcpts, _, err := c.Messages.Receipts(ctx, "m1", orkesio.MessageReceiptsParams{})
	if err != nil || rcpts.Summary == nil || rcpts.Summary.Read != 2 || len(rcpts.Receipts) != 1 {
		t.Fatalf("Messages.Receipts = (%+v, %v)", rcpts, err)
	}

	// Profile picture: set URL, remove (JSON null), and omitted (nil)
	if _, _, err = c.Profile.Update(ctx, orkesio.InboxProfileUpdateParams{Picture: &orkesio.ProfilePicture{URL: "https://cdn/p.jpg"}}); err != nil {
		t.Fatalf("Profile.Update URL: %v", err)
	}
	if _, ok := lastBody["picture"].(map[string]any); !ok {
		t.Fatalf("expected picture object in body, got %#v", lastBody["picture"])
	}
	if _, _, err = c.Profile.Update(ctx, orkesio.InboxProfileUpdateParams{Picture: &orkesio.ProfilePicture{Remove: true}}); err != nil {
		t.Fatalf("Profile.Update Remove: %v", err)
	}
	if val, exists := lastBody["picture"]; !exists || val != nil {
		t.Fatalf("expected picture:null in body, got exists=%v val=%#v", exists, val)
	}

	// Campaigns, Replies, StatusPosts, Newsletters
	if _, _, err = c.Campaigns.Create(ctx, orkesio.CampaignCreateParams{
		Name:       "Launch",
		StatusPost: new(false),
		Message:    &orkesio.CampaignMessage{Type: "text", Text: "Hello"},
		Messages:   []orkesio.CampaignRecipientMessage{{To: "5511999990001", Message: &orkesio.CampaignMessage{Type: "text", Text: "Hi"}}},
	}); err != nil {
		t.Fatalf("Campaigns.Create: %v", err)
	}
	cmpMsgs, _, err := c.Campaigns.ListMessages(ctx, "cmp_1", orkesio.CampaignMessagesParams{})
	if err != nil || len(cmpMsgs.Items) != 1 || cmpMsgs.Items[0].ID != "m1" {
		t.Fatalf("Campaigns.ListMessages = (%+v, %v)", cmpMsgs, err)
	}
	rep, _, err := c.Replies.Create(ctx, orkesio.ReplyCreateParams{Shortcut: "/hi", Message: &orkesio.ReplyMessage{Type: "text", Text: "hi"}})
	if err != nil || rep.Message == nil || rep.Message.Text != "hi" {
		t.Fatalf("Replies.Create = (%+v, %v)", rep, err)
	}
	sp, _, err := c.StatusPosts.Post(ctx, orkesio.StatusPostCreateParams{Type: "text", Text: "hi"})
	if err != nil || sp.Audience == nil || sp.Audience.Count != 10 || len(sp.Audience.Discarded) != 1 {
		t.Fatalf("StatusPosts.Post = (%+v, %v)", sp, err)
	}
	if _, _, err = c.Newsletters.Create(ctx, orkesio.NewsletterCreateParams{Name: "News", Picture: &orkesio.NewsletterPicture{URL: "https://cdn/n.jpg"}}); err != nil {
		t.Fatalf("Newsletters.Create: %v", err)
	}
	nlPosts, _, err := c.Newsletters.ListPosts(ctx, "nl1@newsletter", orkesio.ListOptions{})
	if err != nil || len(nlPosts.Items) != 1 || nlPosts.Items[0].Reactions["👍"] != 5 {
		t.Fatalf("Newsletters.ListPosts = (%+v, %v)", nlPosts, err)
	}
}

// TestPolymorphicMessageHelpers covers all branches of ContactPhone,
// MessageChoice, Message.PaymentItems, and Message.AlbumItems.
func TestPolymorphicMessageHelpers(t *testing.T) {
	t.Parallel()

	// ContactPhone: null, string, object, invalid string, invalid object.
	var cp orkesio.ContactPhone
	if err := json.Unmarshal([]byte(`null`), &cp); err != nil {
		t.Fatalf("ContactPhone null: %v", err)
	}
	if err := json.Unmarshal([]byte(`"5511999990001"`), &cp); err != nil || cp.Number != "5511999990001" {
		t.Fatalf("ContactPhone string = (%+v, %v)", cp, err)
	}
	if err := json.Unmarshal([]byte(`{"number":"5511999990002","wa_id":"wa2"}`), &cp); err != nil || cp.WAID != "wa2" {
		t.Fatalf("ContactPhone object = (%+v, %v)", cp, err)
	}
	if err := cp.UnmarshalJSON([]byte(`"unterminated`)); err == nil {
		t.Fatalf("expected error for malformed string ContactPhone")
	}
	if err := json.Unmarshal([]byte(`123`), &cp); err == nil {
		t.Fatalf("expected error for numeric ContactPhone")
	}

	// MessageChoice: null, string, object, marshal string vs object, invalid JSON.
	var ch orkesio.MessageChoice
	if err := json.Unmarshal([]byte(`null`), &ch); err != nil {
		t.Fatalf("MessageChoice null: %v", err)
	}
	if err := json.Unmarshal([]byte(`"Option A"`), &ch); err != nil || ch.Title != "Option A" {
		t.Fatalf("MessageChoice string = (%+v, %v)", ch, err)
	}
	rawStr, err := json.Marshal(ch)
	if err != nil || string(rawStr) != `"Option A"` {
		t.Fatalf("MessageChoice marshal string = (%s, %v)", rawStr, err)
	}
	rawPoll, err := json.Marshal(orkesio.NewPollChoice("Option B"))
	if err != nil || string(rawPoll) != `"Option B"` {
		t.Fatalf("NewPollChoice marshal = (%s, %v)", rawPoll, err)
	}
	rawObj, err := json.Marshal(orkesio.MessageChoice{ID: "1", Title: "Yes", Action: "reply"})
	if err != nil || !strings.Contains(string(rawObj), `"title":"Yes"`) {
		t.Fatalf("MessageChoice marshal object = (%s, %v)", rawObj, err)
	}
	if err := ch.UnmarshalJSON([]byte(`"unterminated`)); err == nil {
		t.Fatalf("expected error for malformed string MessageChoice")
	}
	if err := json.Unmarshal([]byte(`123`), &ch); err == nil {
		t.Fatalf("expected error for numeric MessageChoice")
	}

	// Message.PaymentItems and Message.AlbumItems: empty, null, valid, invalid.
	var empty orkesio.Message
	if items, err := empty.PaymentItems(); err != nil || items != nil {
		t.Fatalf("empty PaymentItems = (%+v, %v)", items, err)
	}
	if items, err := empty.AlbumItems(); err != nil || items != nil {
		t.Fatalf("empty AlbumItems = (%+v, %v)", items, err)
	}
	nullMsg := orkesio.Message{Items: json.RawMessage(`null`)}
	if items, err := nullMsg.PaymentItems(); err != nil || items != nil {
		t.Fatalf("null PaymentItems = (%+v, %v)", items, err)
	}
	if items, err := nullMsg.AlbumItems(); err != nil || items != nil {
		t.Fatalf("null AlbumItems = (%+v, %v)", items, err)
	}
	albumMsg := orkesio.Message{Items: json.RawMessage(`[{"id":"child_1","type":"image"}]`)}
	if items, err := albumMsg.AlbumItems(); err != nil || len(items) != 1 || items[0].ID != "child_1" {
		t.Fatalf("valid AlbumItems = (%+v, %v)", items, err)
	}
	badMsg := orkesio.Message{Items: json.RawMessage(`"not-an-array"`)}
	if _, err := badMsg.PaymentItems(); err == nil {
		t.Fatalf("expected error for invalid PaymentItems")
	}
	if _, err := badMsg.AlbumItems(); err == nil {
		t.Fatalf("expected error for invalid AlbumItems")
	}
}
