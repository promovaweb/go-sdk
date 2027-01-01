package mautic_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/mautic"
	"github.com/promovaweb/go-sdk/connectors/mautic/mautictest"
)

// TestAllContractOperations exercises all 363 Mautic REST API v1 operations
// (30 standard entities x 10 routes + All iterators + 63 custom routes) against
// the strict in-memory fake server mautictest.Server.
func TestAllContractOperations(t *testing.T) {
	srv := mautictest.NewServer()
	defer srv.Close()

	c, err := srv.Client()
	if err != nil {
		t.Fatalf("srv.Client: %v", err)
	}
	ctx := context.Background()
	lo := mautic.ListOptions{Limit: 10, OrderBy: "id", OrderByDir: mautic.OrderAsc}

	// Helper to assert no error.
	ok := func(name string, err error) {
		t.Helper()
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
	}

	// 1. Contacts (10 standard + All + 18 custom = 28 routes)
	_, _, err = c.Contacts.List(ctx, lo)
	ok("Contacts.List", err)
	for _, err = range c.Contacts.All(ctx, lo) {
		ok("Contacts.All", err)
	}
	contact, resp, err := c.Contacts.Get(ctx, 1)
	ok("Contacts.Get", err)
	if contact.ID != 1 || resp.ServerVersion != "7.3.0" || contact.Owner == nil || contact.Stage == nil {
		t.Fatalf("Contacts.Get decoded poorly: %+v", contact)
	}
	_, _, err = c.Contacts.Create(ctx, mautic.ContactInput{Email: new("ada@example.com")})
	ok("Contacts.Create", err)
	_, _, err = c.Contacts.BatchCreate(ctx, []mautic.ContactInput{{Email: new("a@b.c")}})
	ok("Contacts.BatchCreate", err)
	_, _, err = c.Contacts.Replace(ctx, 1, mautic.ContactInput{Email: new("a@b.c")})
	ok("Contacts.Replace", err)
	_, _, err = c.Contacts.Update(ctx, 1, mautic.ContactInput{FirstName: new("Ada")})
	ok("Contacts.Update", err)
	_, _, err = c.Contacts.BatchReplace(ctx, []mautic.ContactInput{{ID: new(1), Email: new("a@b.c")}})
	ok("Contacts.BatchReplace", err)
	_, _, err = c.Contacts.BatchUpdate(ctx, []mautic.ContactInput{{ID: new(1), FirstName: new("Ada")}})
	ok("Contacts.BatchUpdate", err)
	_, _, err = c.Contacts.Delete(ctx, 1)
	ok("Contacts.Delete", err)
	_, _, err = c.Contacts.BatchDelete(ctx, []int{1, 2})
	ok("Contacts.BatchDelete", err)
	_, _, err = c.Contacts.AddDNC(ctx, 1, "email", &mautic.DNCInput{Reason: new(3), Comments: new("manual")})
	ok("Contacts.AddDNC", err)
	_, _, err = c.Contacts.RemoveDNC(ctx, 1, "email")
	ok("Contacts.RemoveDNC", err)
	_, _, err = c.Contacts.AddUTM(ctx, 1, mautic.UTMTagInput{UTMSource: new("newsletter")})
	ok("Contacts.AddUTM", err)
	_, _, err = c.Contacts.RemoveUTM(ctx, 1, 5)
	ok("Contacts.RemoveUTM", err)
	_, _, err = c.Contacts.AdjustPoints(ctx, 1, mautic.PointOperatorPlus, 10, &mautic.PointsAdjustInput{EventName: new("signup")})
	ok("Contacts.AdjustPoints", err)
	_, _, err = c.Contacts.ListPointGroups(ctx, 1)
	ok("Contacts.ListPointGroups", err)
	_, _, err = c.Contacts.GetPointGroup(ctx, 1, 2)
	ok("Contacts.GetPointGroup", err)
	_, _, err = c.Contacts.AdjustPointGroup(ctx, 1, 2, mautic.PointOperatorSet, 20, nil)
	ok("Contacts.AdjustPointGroup", err)
	_, _, err = c.Contacts.Activity(ctx, 1, lo)
	ok("Contacts.Activity", err)
	_, _, err = c.Contacts.AllActivity(ctx, lo)
	ok("Contacts.AllActivity", err)
	_, _, err = c.Contacts.Notes(ctx, 1, lo)
	ok("Contacts.Notes", err)
	_, _, err = c.Contacts.Segments(ctx, 1)
	ok("Contacts.Segments", err)
	_, _, err = c.Contacts.Campaigns(ctx, 1)
	ok("Contacts.Campaigns", err)
	_, _, err = c.Contacts.Companies(ctx, 1)
	ok("Contacts.Companies", err)
	_, _, err = c.Contacts.Devices(ctx, 1)
	ok("Contacts.Devices", err)
	_, _, err = c.Contacts.ListOwners(ctx)
	ok("Contacts.ListOwners", err)
	_, _, err = c.Contacts.ListFields(ctx)
	ok("Contacts.ListFields", err)
	_, _, err = c.Contacts.ListSegments(ctx)
	ok("Contacts.ListSegments", err)

	// 2. Segments (10 + 3)
	_, _, err = c.Segments.List(ctx, lo)
	ok("Segments.List", err)
	for _, err = range c.Segments.All(ctx, lo) {
		ok("Segments.All", err)
	}
	_, _, err = c.Segments.Get(ctx, 1)
	ok("Segments.Get", err)
	_, _, err = c.Segments.Create(ctx, mautic.SegmentInput{Name: new("VIP")})
	ok("Segments.Create", err)
	_, _, err = c.Segments.BatchCreate(ctx, []mautic.SegmentInput{{Name: new("VIP")}})
	ok("Segments.BatchCreate", err)
	_, _, err = c.Segments.Replace(ctx, 1, mautic.SegmentInput{Name: new("VIP")})
	ok("Segments.Replace", err)
	_, _, err = c.Segments.Update(ctx, 1, mautic.SegmentInput{Name: new("VIP")})
	ok("Segments.Update", err)
	_, _, err = c.Segments.BatchReplace(ctx, []mautic.SegmentInput{{ID: new(1), Name: new("VIP")}})
	ok("Segments.BatchReplace", err)
	_, _, err = c.Segments.BatchUpdate(ctx, []mautic.SegmentInput{{ID: new(1), Name: new("VIP")}})
	ok("Segments.BatchUpdate", err)
	_, _, err = c.Segments.Delete(ctx, 1)
	ok("Segments.Delete", err)
	_, _, err = c.Segments.BatchDelete(ctx, []int{1})
	ok("Segments.BatchDelete", err)
	_, _, err = c.Segments.AddContact(ctx, 1, 2)
	ok("Segments.AddContact", err)
	_, _, err = c.Segments.AddContacts(ctx, 1, mautic.SegmentAddContactsInput{IDs: []int{1, 2}})
	ok("Segments.AddContacts", err)
	_, _, err = c.Segments.RemoveContact(ctx, 1, 2)
	ok("Segments.RemoveContact", err)

	// 3. Campaigns (10 + 6) + CampaignEvents (10 + 3)
	_, _, err = c.Campaigns.List(ctx, lo)
	ok("Campaigns.List", err)
	for _, err = range c.Campaigns.All(ctx, lo) {
		ok("Campaigns.All", err)
	}
	_, _, err = c.Campaigns.Get(ctx, 1)
	ok("Campaigns.Get", err)
	_, _, err = c.Campaigns.Create(ctx, mautic.CampaignInput{Name: new("Onboarding")})
	ok("Campaigns.Create", err)
	_, _, err = c.Campaigns.BatchCreate(ctx, []mautic.CampaignInput{{Name: new("Onboarding")}})
	ok("Campaigns.BatchCreate", err)
	_, _, err = c.Campaigns.Replace(ctx, 1, mautic.CampaignInput{Name: new("Onboarding")})
	ok("Campaigns.Replace", err)
	_, _, err = c.Campaigns.Update(ctx, 1, mautic.CampaignInput{Name: new("Onboarding")})
	ok("Campaigns.Update", err)
	_, _, err = c.Campaigns.BatchReplace(ctx, []mautic.CampaignInput{{ID: new(1), Name: new("Onboarding")}})
	ok("Campaigns.BatchReplace", err)
	_, _, err = c.Campaigns.BatchUpdate(ctx, []mautic.CampaignInput{{ID: new(1), Name: new("Onboarding")}})
	ok("Campaigns.BatchUpdate", err)
	_, _, err = c.Campaigns.Delete(ctx, 1)
	ok("Campaigns.Delete", err)
	_, _, err = c.Campaigns.BatchDelete(ctx, []int{1})
	ok("Campaigns.BatchDelete", err)
	_, _, err = c.Campaigns.Contacts(ctx, 1, lo)
	ok("Campaigns.Contacts", err)
	_, _, err = c.Campaigns.AddContact(ctx, 1, 2)
	ok("Campaigns.AddContact", err)
	_, _, err = c.Campaigns.RemoveContact(ctx, 1, 2)
	ok("Campaigns.RemoveContact", err)
	_, _, err = c.Campaigns.Clone(ctx, 1)
	ok("Campaigns.Clone", err)
	var exportBuf bytes.Buffer
	_, _, err = c.Campaigns.Export(ctx, 1, &exportBuf, mautic.DownloadOptions{})
	ok("Campaigns.Export", err)
	_, _, err = c.Campaigns.Import(ctx, mautic.UploadInput{Filename: "camp.zip", ContentType: "application/zip", Body: strings.NewReader("zip")})
	ok("Campaigns.Import", err)

	_, _, err = c.CampaignEvents.List(ctx, lo)
	ok("CampaignEvents.List", err)
	for _, err = range c.CampaignEvents.All(ctx, lo) {
		ok("CampaignEvents.All", err)
	}
	_, _, err = c.CampaignEvents.Get(ctx, 1)
	ok("CampaignEvents.Get", err)
	_, _, err = c.CampaignEvents.Create(ctx, mautic.CampaignEventInput{Name: new("Send")})
	ok("CampaignEvents.Create", err)
	_, _, err = c.CampaignEvents.BatchCreate(ctx, []mautic.CampaignEventInput{{Name: new("Send")}})
	ok("CampaignEvents.BatchCreate", err)
	_, _, err = c.CampaignEvents.Replace(ctx, 1, mautic.CampaignEventInput{Name: new("Send")})
	ok("CampaignEvents.Replace", err)
	_, _, err = c.CampaignEvents.Update(ctx, 1, mautic.CampaignEventInput{Name: new("Send")})
	ok("CampaignEvents.Update", err)
	_, _, err = c.CampaignEvents.BatchReplace(ctx, []mautic.CampaignEventInput{{ID: new(1), Name: new("Send")}})
	ok("CampaignEvents.BatchReplace", err)
	_, _, err = c.CampaignEvents.BatchUpdate(ctx, []mautic.CampaignEventInput{{ID: new(1), Name: new("Send")}})
	ok("CampaignEvents.BatchUpdate", err)
	_, _, err = c.CampaignEvents.Delete(ctx, 1)
	ok("CampaignEvents.Delete", err)
	_, _, err = c.CampaignEvents.BatchDelete(ctx, []int{1})
	ok("CampaignEvents.BatchDelete", err)
	_, _, err = c.CampaignEvents.ListByContact(ctx, 1, lo)
	ok("CampaignEvents.ListByContact", err)
	_, _, err = c.CampaignEvents.ListByCampaignAndContact(ctx, 1, 2, lo)
	ok("CampaignEvents.ListByCampaignAndContact", err)
	_, _, err = c.CampaignEvents.EditContactLog(ctx, 1, 2, mautic.CampaignEventLogEditInput{IsScheduled: new(true)})
	ok("CampaignEvents.EditContactLog", err)

	// 4. Emails (10 + 3)
	_, _, err = c.Emails.List(ctx, lo)
	ok("Emails.List", err)
	for _, err = range c.Emails.All(ctx, lo) {
		ok("Emails.All", err)
	}
	_, _, err = c.Emails.Get(ctx, 1)
	ok("Emails.Get", err)
	_, _, err = c.Emails.Create(ctx, mautic.EmailInput{Name: new("Welcome")})
	ok("Emails.Create", err)
	_, _, err = c.Emails.BatchCreate(ctx, []mautic.EmailInput{{Name: new("Welcome")}})
	ok("Emails.BatchCreate", err)
	_, _, err = c.Emails.Replace(ctx, 1, mautic.EmailInput{Name: new("Welcome")})
	ok("Emails.Replace", err)
	_, _, err = c.Emails.Update(ctx, 1, mautic.EmailInput{Name: new("Welcome")})
	ok("Emails.Update", err)
	_, _, err = c.Emails.BatchReplace(ctx, []mautic.EmailInput{{ID: new(1), Name: new("Welcome")}})
	ok("Emails.BatchReplace", err)
	_, _, err = c.Emails.BatchUpdate(ctx, []mautic.EmailInput{{ID: new(1), Name: new("Welcome")}})
	ok("Emails.BatchUpdate", err)
	_, _, err = c.Emails.Delete(ctx, 1)
	ok("Emails.Delete", err)
	_, _, err = c.Emails.BatchDelete(ctx, []int{1})
	ok("Emails.BatchDelete", err)
	_, _, err = c.Emails.SendToContact(ctx, 1, 2, &mautic.EmailSendContactInput{Tokens: map[string]string{"{name}": "Ada"}})
	ok("Emails.SendToContact", err)
	_, _, err = c.Emails.SendBroadcast(ctx, 1)
	ok("Emails.SendBroadcast", err)
	_, _, err = c.Emails.RecordReply(ctx, "hash-123")
	ok("Emails.RecordReply", err)

	// 5. Forms (10 + 5)
	_, _, err = c.Forms.List(ctx, lo)
	ok("Forms.List", err)
	for _, err = range c.Forms.All(ctx, lo) {
		ok("Forms.All", err)
	}
	_, _, err = c.Forms.Get(ctx, 1)
	ok("Forms.Get", err)
	_, _, err = c.Forms.Create(ctx, mautic.FormInput{Name: new("Signup")})
	ok("Forms.Create", err)
	_, _, err = c.Forms.BatchCreate(ctx, []mautic.FormInput{{Name: new("Signup")}})
	ok("Forms.BatchCreate", err)
	_, _, err = c.Forms.Replace(ctx, 1, mautic.FormInput{Name: new("Signup")})
	ok("Forms.Replace", err)
	_, _, err = c.Forms.Update(ctx, 1, mautic.FormInput{Name: new("Signup")})
	ok("Forms.Update", err)
	_, _, err = c.Forms.BatchReplace(ctx, []mautic.FormInput{{ID: new(1), Name: new("Signup")}})
	ok("Forms.BatchReplace", err)
	_, _, err = c.Forms.BatchUpdate(ctx, []mautic.FormInput{{ID: new(1), Name: new("Signup")}})
	ok("Forms.BatchUpdate", err)
	_, _, err = c.Forms.Delete(ctx, 1)
	ok("Forms.Delete", err)
	_, _, err = c.Forms.BatchDelete(ctx, []int{1})
	ok("Forms.BatchDelete", err)
	_, _, err = c.Forms.ListSubmissions(ctx, 1, lo)
	ok("Forms.ListSubmissions", err)
	_, _, err = c.Forms.GetSubmission(ctx, 1, 1)
	ok("Forms.GetSubmission", err)
	_, _, err = c.Forms.ListSubmissionsByContact(ctx, 1, 2, lo)
	ok("Forms.ListSubmissionsByContact", err)
	_, _, err = c.Forms.DeleteFields(ctx, 1, []int{1, 2})
	ok("Forms.DeleteFields", err)
	_, _, err = c.Forms.DeleteActions(ctx, 1, []int{1, 2})
	ok("Forms.DeleteActions", err)

	// 6. Companies (10 + 3)
	_, _, err = c.Companies.List(ctx, lo)
	ok("Companies.List", err)
	for _, err = range c.Companies.All(ctx, lo) {
		ok("Companies.All", err)
	}
	_, _, err = c.Companies.Get(ctx, 1)
	ok("Companies.Get", err)
	_, _, err = c.Companies.Create(ctx, mautic.CompanyInput{CompanyName: new("Acme")})
	ok("Companies.Create", err)
	_, _, err = c.Companies.BatchCreate(ctx, []mautic.CompanyInput{{CompanyName: new("Acme")}})
	ok("Companies.BatchCreate", err)
	_, _, err = c.Companies.Replace(ctx, 1, mautic.CompanyInput{CompanyName: new("Acme")})
	ok("Companies.Replace", err)
	_, _, err = c.Companies.Update(ctx, 1, mautic.CompanyInput{CompanyName: new("Acme")})
	ok("Companies.Update", err)
	_, _, err = c.Companies.BatchReplace(ctx, []mautic.CompanyInput{{ID: new(1), CompanyName: new("Acme")}})
	ok("Companies.BatchReplace", err)
	_, _, err = c.Companies.BatchUpdate(ctx, []mautic.CompanyInput{{ID: new(1), CompanyName: new("Acme")}})
	ok("Companies.BatchUpdate", err)
	_, _, err = c.Companies.Delete(ctx, 1)
	ok("Companies.Delete", err)
	_, _, err = c.Companies.BatchDelete(ctx, []int{1})
	ok("Companies.BatchDelete", err)
	_, _, err = c.Companies.AddContact(ctx, 1, 2)
	ok("Companies.AddContact", err)
	_, _, err = c.Companies.BatchAddContacts(ctx, []mautic.CompanyBatchAddContactsInput{{CompanyID: 1, ContactIDs: []int{2}}})
	ok("Companies.BatchAddContacts", err)
	_, _, err = c.Companies.RemoveContact(ctx, 1, 2)
	ok("Companies.RemoveContact", err)

	// 7. Points, PointTriggers, PointGroups, PointInsights (40 + 3)
	_, _, err = c.Points.List(ctx, lo)
	ok("Points.List", err)
	for _, err = range c.Points.All(ctx, lo) {
		ok("Points.All", err)
	}
	_, _, err = c.Points.Get(ctx, 1)
	ok("Points.Get", err)
	_, _, err = c.Points.Create(ctx, mautic.PointActionInput{Name: new("Open")})
	ok("Points.Create", err)
	_, _, err = c.Points.BatchCreate(ctx, []mautic.PointActionInput{{Name: new("Open")}})
	ok("Points.BatchCreate", err)
	_, _, err = c.Points.Replace(ctx, 1, mautic.PointActionInput{Name: new("Open")})
	ok("Points.Replace", err)
	_, _, err = c.Points.Update(ctx, 1, mautic.PointActionInput{Name: new("Open")})
	ok("Points.Update", err)
	_, _, err = c.Points.BatchReplace(ctx, []mautic.PointActionInput{{ID: new(1), Name: new("Open")}})
	ok("Points.BatchReplace", err)
	_, _, err = c.Points.BatchUpdate(ctx, []mautic.PointActionInput{{ID: new(1), Name: new("Open")}})
	ok("Points.BatchUpdate", err)
	_, _, err = c.Points.Delete(ctx, 1)
	ok("Points.Delete", err)
	_, _, err = c.Points.BatchDelete(ctx, []int{1})
	ok("Points.BatchDelete", err)
	_, _, err = c.Points.ActionTypes(ctx)
	ok("Points.ActionTypes", err)

	_, _, err = c.PointTriggers.List(ctx, lo)
	ok("PointTriggers.List", err)
	for _, err = range c.PointTriggers.All(ctx, lo) {
		ok("PointTriggers.All", err)
	}
	_, _, err = c.PointTriggers.Get(ctx, 1)
	ok("PointTriggers.Get", err)
	_, _, err = c.PointTriggers.Create(ctx, mautic.PointTriggerInput{Name: new("Hot")})
	ok("PointTriggers.Create", err)
	_, _, err = c.PointTriggers.BatchCreate(ctx, []mautic.PointTriggerInput{{Name: new("Hot")}})
	ok("PointTriggers.BatchCreate", err)
	_, _, err = c.PointTriggers.Replace(ctx, 1, mautic.PointTriggerInput{Name: new("Hot")})
	ok("PointTriggers.Replace", err)
	_, _, err = c.PointTriggers.Update(ctx, 1, mautic.PointTriggerInput{Name: new("Hot")})
	ok("PointTriggers.Update", err)
	_, _, err = c.PointTriggers.BatchReplace(ctx, []mautic.PointTriggerInput{{ID: new(1), Name: new("Hot")}})
	ok("PointTriggers.BatchReplace", err)
	_, _, err = c.PointTriggers.BatchUpdate(ctx, []mautic.PointTriggerInput{{ID: new(1), Name: new("Hot")}})
	ok("PointTriggers.BatchUpdate", err)
	_, _, err = c.PointTriggers.Delete(ctx, 1)
	ok("PointTriggers.Delete", err)
	_, _, err = c.PointTriggers.BatchDelete(ctx, []int{1})
	ok("PointTriggers.BatchDelete", err)
	_, _, err = c.PointTriggers.EventTypes(ctx)
	ok("PointTriggers.EventTypes", err)
	_, _, err = c.PointTriggers.DeleteEvents(ctx, 1, []int{1})
	ok("PointTriggers.DeleteEvents", err)

	_, _, err = c.PointGroups.List(ctx, lo)
	ok("PointGroups.List", err)
	for _, err = range c.PointGroups.All(ctx, lo) {
		ok("PointGroups.All", err)
	}
	_, _, err = c.PointGroups.Get(ctx, 1)
	ok("PointGroups.Get", err)
	_, _, err = c.PointGroups.Create(ctx, mautic.PointGroupInput{Name: new("G")})
	ok("PointGroups.Create", err)
	_, _, err = c.PointGroups.BatchCreate(ctx, []mautic.PointGroupInput{{Name: new("G")}})
	ok("PointGroups.BatchCreate", err)
	_, _, err = c.PointGroups.Replace(ctx, 1, mautic.PointGroupInput{Name: new("G")})
	ok("PointGroups.Replace", err)
	_, _, err = c.PointGroups.Update(ctx, 1, mautic.PointGroupInput{Name: new("G")})
	ok("PointGroups.Update", err)
	_, _, err = c.PointGroups.BatchReplace(ctx, []mautic.PointGroupInput{{ID: new(1), Name: new("G")}})
	ok("PointGroups.BatchReplace", err)
	_, _, err = c.PointGroups.BatchUpdate(ctx, []mautic.PointGroupInput{{ID: new(1), Name: new("G")}})
	ok("PointGroups.BatchUpdate", err)
	_, _, err = c.PointGroups.Delete(ctx, 1)
	ok("PointGroups.Delete", err)
	_, _, err = c.PointGroups.BatchDelete(ctx, []int{1})
	ok("PointGroups.BatchDelete", err)

	_, _, err = c.PointInsights.List(ctx, lo)
	ok("PointInsights.List", err)
	for _, err = range c.PointInsights.All(ctx, lo) {
		ok("PointInsights.All", err)
	}
	_, _, err = c.PointInsights.Get(ctx, 1)
	ok("PointInsights.Get", err)
	_, _, err = c.PointInsights.Create(ctx, mautic.PointInsightInput{Name: new("I")})
	ok("PointInsights.Create", err)
	_, _, err = c.PointInsights.BatchCreate(ctx, []mautic.PointInsightInput{{Name: new("I")}})
	ok("PointInsights.BatchCreate", err)
	_, _, err = c.PointInsights.Replace(ctx, 1, mautic.PointInsightInput{Name: new("I")})
	ok("PointInsights.Replace", err)
	_, _, err = c.PointInsights.Update(ctx, 1, mautic.PointInsightInput{Name: new("I")})
	ok("PointInsights.Update", err)
	_, _, err = c.PointInsights.BatchReplace(ctx, []mautic.PointInsightInput{{ID: new(1), Name: new("I")}})
	ok("PointInsights.BatchReplace", err)
	_, _, err = c.PointInsights.BatchUpdate(ctx, []mautic.PointInsightInput{{ID: new(1), Name: new("I")}})
	ok("PointInsights.BatchUpdate", err)
	_, _, err = c.PointInsights.Delete(ctx, 1)
	ok("PointInsights.Delete", err)
	_, _, err = c.PointInsights.BatchDelete(ctx, []int{1})
	ok("PointInsights.BatchDelete", err)

	// 8. Tags, Webhooks, Fields, Notes, Stages, Categories, Devices, Projects
	_, _, err = c.Tags.List(ctx, lo)
	ok("Tags.List", err)
	for _, err = range c.Tags.All(ctx, lo) {
		ok("Tags.All", err)
	}
	_, _, err = c.Tags.Get(ctx, 1)
	ok("Tags.Get", err)
	_, _, err = c.Tags.Create(ctx, mautic.TagInput{Tag: new("vip")})
	ok("Tags.Create", err)
	_, _, err = c.Tags.BatchCreate(ctx, []mautic.TagInput{{Tag: new("vip")}})
	ok("Tags.BatchCreate", err)
	_, _, err = c.Tags.Replace(ctx, 1, mautic.TagInput{Tag: new("vip")})
	ok("Tags.Replace", err)
	_, _, err = c.Tags.Update(ctx, 1, mautic.TagInput{Tag: new("vip")})
	ok("Tags.Update", err)
	_, _, err = c.Tags.BatchReplace(ctx, []mautic.TagInput{{ID: new(1), Tag: new("vip")}})
	ok("Tags.BatchReplace", err)
	_, _, err = c.Tags.BatchUpdate(ctx, []mautic.TagInput{{ID: new(1), Tag: new("vip")}})
	ok("Tags.BatchUpdate", err)
	_, _, err = c.Tags.Delete(ctx, 1)
	ok("Tags.Delete", err)
	_, _, err = c.Tags.BatchDelete(ctx, []int{1})
	ok("Tags.BatchDelete", err)

	_, _, err = c.Webhooks.List(ctx, lo)
	ok("Webhooks.List", err)
	for _, err = range c.Webhooks.All(ctx, lo) {
		ok("Webhooks.All", err)
	}
	wh, _, err := c.Webhooks.Get(ctx, 1)
	ok("Webhooks.Get", err)
	if wh.Secret.Reveal() != "whsec-sample" {
		t.Fatalf("Webhook.Secret = %q", wh.Secret.Reveal())
	}
	whSec := mautic.NewSecret("whsec-1")
	_, _, err = c.Webhooks.Create(ctx, mautic.WebhookInput{Name: new("H"), Secret: &whSec})
	ok("Webhooks.Create", err)
	_, _, err = c.Webhooks.BatchCreate(ctx, []mautic.WebhookInput{{Name: new("H")}})
	ok("Webhooks.BatchCreate", err)
	_, _, err = c.Webhooks.Replace(ctx, 1, mautic.WebhookInput{Name: new("H")})
	ok("Webhooks.Replace", err)
	_, _, err = c.Webhooks.Update(ctx, 1, mautic.WebhookInput{Name: new("H")})
	ok("Webhooks.Update", err)
	_, _, err = c.Webhooks.BatchReplace(ctx, []mautic.WebhookInput{{ID: new(1), Name: new("H")}})
	ok("Webhooks.BatchReplace", err)
	_, _, err = c.Webhooks.BatchUpdate(ctx, []mautic.WebhookInput{{ID: new(1), Name: new("H")}})
	ok("Webhooks.BatchUpdate", err)
	_, _, err = c.Webhooks.Delete(ctx, 1)
	ok("Webhooks.Delete", err)
	_, _, err = c.Webhooks.BatchDelete(ctx, []int{1})
	ok("Webhooks.BatchDelete", err)
	_, _, err = c.Webhooks.Triggers(ctx)
	ok("Webhooks.Triggers", err)

	for _, obj := range []string{mautic.FieldObjectContact, mautic.FieldObjectCompany} {
		_, _, err = c.Fields.List(ctx, obj, lo)
		ok("Fields.List", err)
		for _, err = range c.Fields.All(ctx, obj, lo) {
			ok("Fields.All", err)
		}
		_, _, err = c.Fields.Get(ctx, obj, 1)
		ok("Fields.Get", err)
		_, _, err = c.Fields.Create(ctx, obj, mautic.FieldInput{Label: new("Plan")})
		ok("Fields.Create", err)
		_, _, err = c.Fields.BatchCreate(ctx, obj, []mautic.FieldInput{{Label: new("Plan")}})
		ok("Fields.BatchCreate", err)
		_, _, err = c.Fields.Replace(ctx, obj, 1, mautic.FieldInput{Label: new("Plan")})
		ok("Fields.Replace", err)
		_, _, err = c.Fields.Update(ctx, obj, 1, mautic.FieldInput{Label: new("Plan")})
		ok("Fields.Update", err)
		_, _, err = c.Fields.BatchReplace(ctx, obj, []mautic.FieldInput{{ID: new(1), Label: new("Plan")}})
		ok("Fields.BatchReplace", err)
		_, _, err = c.Fields.BatchUpdate(ctx, obj, []mautic.FieldInput{{ID: new(1), Label: new("Plan")}})
		ok("Fields.BatchUpdate", err)
		_, _, err = c.Fields.Delete(ctx, obj, 1)
		ok("Fields.Delete", err)
		_, _, err = c.Fields.BatchDelete(ctx, obj, []int{1})
		ok("Fields.BatchDelete", err)
	}

	_, _, err = c.Notes.List(ctx, lo)
	ok("Notes.List", err)
	for _, err = range c.Notes.All(ctx, lo) {
		ok("Notes.All", err)
	}
	_, _, err = c.Notes.Get(ctx, 1)
	ok("Notes.Get", err)
	_, _, err = c.Notes.Create(ctx, mautic.NoteInput{Text: new("Hi")})
	ok("Notes.Create", err)
	_, _, err = c.Notes.BatchCreate(ctx, []mautic.NoteInput{{Text: new("Hi")}})
	ok("Notes.BatchCreate", err)
	_, _, err = c.Notes.Replace(ctx, 1, mautic.NoteInput{Text: new("Hi")})
	ok("Notes.Replace", err)
	_, _, err = c.Notes.Update(ctx, 1, mautic.NoteInput{Text: new("Hi")})
	ok("Notes.Update", err)
	_, _, err = c.Notes.BatchReplace(ctx, []mautic.NoteInput{{ID: new(1), Text: new("Hi")}})
	ok("Notes.BatchReplace", err)
	_, _, err = c.Notes.BatchUpdate(ctx, []mautic.NoteInput{{ID: new(1), Text: new("Hi")}})
	ok("Notes.BatchUpdate", err)
	_, _, err = c.Notes.Delete(ctx, 1)
	ok("Notes.Delete", err)
	_, _, err = c.Notes.BatchDelete(ctx, []int{1})
	ok("Notes.BatchDelete", err)

	_, _, err = c.Stages.List(ctx, lo)
	ok("Stages.List", err)
	for _, err = range c.Stages.All(ctx, lo) {
		ok("Stages.All", err)
	}
	_, _, err = c.Stages.Get(ctx, 1)
	ok("Stages.Get", err)
	_, _, err = c.Stages.Create(ctx, mautic.StageInput{Name: new("MQL")})
	ok("Stages.Create", err)
	_, _, err = c.Stages.BatchCreate(ctx, []mautic.StageInput{{Name: new("MQL")}})
	ok("Stages.BatchCreate", err)
	_, _, err = c.Stages.Replace(ctx, 1, mautic.StageInput{Name: new("MQL")})
	ok("Stages.Replace", err)
	_, _, err = c.Stages.Update(ctx, 1, mautic.StageInput{Name: new("MQL")})
	ok("Stages.Update", err)
	_, _, err = c.Stages.BatchReplace(ctx, []mautic.StageInput{{ID: new(1), Name: new("MQL")}})
	ok("Stages.BatchReplace", err)
	_, _, err = c.Stages.BatchUpdate(ctx, []mautic.StageInput{{ID: new(1), Name: new("MQL")}})
	ok("Stages.BatchUpdate", err)
	_, _, err = c.Stages.Delete(ctx, 1)
	ok("Stages.Delete", err)
	_, _, err = c.Stages.BatchDelete(ctx, []int{1})
	ok("Stages.BatchDelete", err)
	_, _, err = c.Stages.AddContact(ctx, 1, 2)
	ok("Stages.AddContact", err)
	_, _, err = c.Stages.RemoveContact(ctx, 1, 2)
	ok("Stages.RemoveContact", err)

	_, _, err = c.Categories.List(ctx, lo)
	ok("Categories.List", err)
	for _, err = range c.Categories.All(ctx, lo) {
		ok("Categories.All", err)
	}
	_, _, err = c.Categories.Get(ctx, 1)
	ok("Categories.Get", err)
	_, _, err = c.Categories.Create(ctx, mautic.CategoryInput{Title: new("G")})
	ok("Categories.Create", err)
	_, _, err = c.Categories.BatchCreate(ctx, []mautic.CategoryInput{{Title: new("G")}})
	ok("Categories.BatchCreate", err)
	_, _, err = c.Categories.Replace(ctx, 1, mautic.CategoryInput{Title: new("G")})
	ok("Categories.Replace", err)
	_, _, err = c.Categories.Update(ctx, 1, mautic.CategoryInput{Title: new("G")})
	ok("Categories.Update", err)
	_, _, err = c.Categories.BatchReplace(ctx, []mautic.CategoryInput{{ID: new(1), Title: new("G")}})
	ok("Categories.BatchReplace", err)
	_, _, err = c.Categories.BatchUpdate(ctx, []mautic.CategoryInput{{ID: new(1), Title: new("G")}})
	ok("Categories.BatchUpdate", err)
	_, _, err = c.Categories.Delete(ctx, 1)
	ok("Categories.Delete", err)
	_, _, err = c.Categories.BatchDelete(ctx, []int{1})
	ok("Categories.BatchDelete", err)

	_, _, err = c.Devices.List(ctx, lo)
	ok("Devices.List", err)
	for _, err = range c.Devices.All(ctx, lo) {
		ok("Devices.All", err)
	}
	_, _, err = c.Devices.Get(ctx, 1)
	ok("Devices.Get", err)
	_, _, err = c.Devices.Create(ctx, mautic.DeviceInput{Device: new("desktop")})
	ok("Devices.Create", err)
	_, _, err = c.Devices.BatchCreate(ctx, []mautic.DeviceInput{{Device: new("desktop")}})
	ok("Devices.BatchCreate", err)
	_, _, err = c.Devices.Replace(ctx, 1, mautic.DeviceInput{Device: new("desktop")})
	ok("Devices.Replace", err)
	_, _, err = c.Devices.Update(ctx, 1, mautic.DeviceInput{Device: new("desktop")})
	ok("Devices.Update", err)
	_, _, err = c.Devices.BatchReplace(ctx, []mautic.DeviceInput{{ID: new(1), Device: new("desktop")}})
	ok("Devices.BatchReplace", err)
	_, _, err = c.Devices.BatchUpdate(ctx, []mautic.DeviceInput{{ID: new(1), Device: new("desktop")}})
	ok("Devices.BatchUpdate", err)
	_, _, err = c.Devices.Delete(ctx, 1)
	ok("Devices.Delete", err)
	_, _, err = c.Devices.BatchDelete(ctx, []int{1})
	ok("Devices.BatchDelete", err)

	_, _, err = c.Projects.List(ctx, lo)
	ok("Projects.List", err)
	for _, err = range c.Projects.All(ctx, lo) {
		ok("Projects.All", err)
	}
	_, _, err = c.Projects.Get(ctx, 1)
	ok("Projects.Get", err)
	_, _, err = c.Projects.Create(ctx, mautic.ProjectInput{Name: new("Launch")})
	ok("Projects.Create", err)
	_, _, err = c.Projects.BatchCreate(ctx, []mautic.ProjectInput{{Name: new("Launch")}})
	ok("Projects.BatchCreate", err)
	_, _, err = c.Projects.Replace(ctx, 1, mautic.ProjectInput{Name: new("Launch")})
	ok("Projects.Replace", err)
	_, _, err = c.Projects.Update(ctx, 1, mautic.ProjectInput{Name: new("Launch")})
	ok("Projects.Update", err)
	_, _, err = c.Projects.BatchReplace(ctx, []mautic.ProjectInput{{ID: new(1), Name: new("Launch")}})
	ok("Projects.BatchReplace", err)
	_, _, err = c.Projects.BatchUpdate(ctx, []mautic.ProjectInput{{ID: new(1), Name: new("Launch")}})
	ok("Projects.BatchUpdate", err)
	_, _, err = c.Projects.Delete(ctx, 1)
	ok("Projects.Delete", err)
	_, _, err = c.Projects.BatchDelete(ctx, []int{1})
	ok("Projects.BatchDelete", err)

	// 9. Assets, Pages, DynamicContents, SMSes, Reports, Stats, Users, Roles, Files, Themes, Dashboard, Messages, Notifications, Focus, Tweets
	_, _, err = c.Assets.List(ctx, lo)
	ok("Assets.List", err)
	for _, err = range c.Assets.All(ctx, lo) {
		ok("Assets.All", err)
	}
	_, _, err = c.Assets.Get(ctx, 1)
	ok("Assets.Get", err)
	_, _, err = c.Assets.Create(ctx, mautic.AssetInput{Title: new("PDF")})
	ok("Assets.Create", err)
	_, _, err = c.Assets.BatchCreate(ctx, []mautic.AssetInput{{Title: new("PDF")}})
	ok("Assets.BatchCreate", err)
	_, _, err = c.Assets.Replace(ctx, 1, mautic.AssetInput{Title: new("PDF")})
	ok("Assets.Replace", err)
	_, _, err = c.Assets.Update(ctx, 1, mautic.AssetInput{Title: new("PDF")})
	ok("Assets.Update", err)
	_, _, err = c.Assets.BatchReplace(ctx, []mautic.AssetInput{{ID: new(1), Title: new("PDF")}})
	ok("Assets.BatchReplace", err)
	_, _, err = c.Assets.BatchUpdate(ctx, []mautic.AssetInput{{ID: new(1), Title: new("PDF")}})
	ok("Assets.BatchUpdate", err)
	_, _, err = c.Assets.Delete(ctx, 1)
	ok("Assets.Delete", err)
	_, _, err = c.Assets.BatchDelete(ctx, []int{1})
	ok("Assets.BatchDelete", err)

	_, _, err = c.Pages.List(ctx, lo)
	ok("Pages.List", err)
	for _, err = range c.Pages.All(ctx, lo) {
		ok("Pages.All", err)
	}
	_, _, err = c.Pages.Get(ctx, 1)
	ok("Pages.Get", err)
	_, _, err = c.Pages.Create(ctx, mautic.LandingPageInput{Title: new("LP")})
	ok("Pages.Create", err)
	_, _, err = c.Pages.BatchCreate(ctx, []mautic.LandingPageInput{{Title: new("LP")}})
	ok("Pages.BatchCreate", err)
	_, _, err = c.Pages.Replace(ctx, 1, mautic.LandingPageInput{Title: new("LP")})
	ok("Pages.Replace", err)
	_, _, err = c.Pages.Update(ctx, 1, mautic.LandingPageInput{Title: new("LP")})
	ok("Pages.Update", err)
	_, _, err = c.Pages.BatchReplace(ctx, []mautic.LandingPageInput{{ID: new(1), Title: new("LP")}})
	ok("Pages.BatchReplace", err)
	_, _, err = c.Pages.BatchUpdate(ctx, []mautic.LandingPageInput{{ID: new(1), Title: new("LP")}})
	ok("Pages.BatchUpdate", err)
	_, _, err = c.Pages.Delete(ctx, 1)
	ok("Pages.Delete", err)
	_, _, err = c.Pages.BatchDelete(ctx, []int{1})
	ok("Pages.BatchDelete", err)

	_, _, err = c.DynamicContents.List(ctx, lo)
	ok("DynamicContents.List", err)
	for _, err = range c.DynamicContents.All(ctx, lo) {
		ok("DynamicContents.All", err)
	}
	_, _, err = c.DynamicContents.Get(ctx, 1)
	ok("DynamicContents.Get", err)
	_, _, err = c.DynamicContents.Create(ctx, mautic.DynamicContentInput{Name: new("Hero")})
	ok("DynamicContents.Create", err)
	_, _, err = c.DynamicContents.BatchCreate(ctx, []mautic.DynamicContentInput{{Name: new("Hero")}})
	ok("DynamicContents.BatchCreate", err)
	_, _, err = c.DynamicContents.Replace(ctx, 1, mautic.DynamicContentInput{Name: new("Hero")})
	ok("DynamicContents.Replace", err)
	_, _, err = c.DynamicContents.Update(ctx, 1, mautic.DynamicContentInput{Name: new("Hero")})
	ok("DynamicContents.Update", err)
	_, _, err = c.DynamicContents.BatchReplace(ctx, []mautic.DynamicContentInput{{ID: new(1), Name: new("Hero")}})
	ok("DynamicContents.BatchReplace", err)
	_, _, err = c.DynamicContents.BatchUpdate(ctx, []mautic.DynamicContentInput{{ID: new(1), Name: new("Hero")}})
	ok("DynamicContents.BatchUpdate", err)
	_, _, err = c.DynamicContents.Delete(ctx, 1)
	ok("DynamicContents.Delete", err)
	_, _, err = c.DynamicContents.BatchDelete(ctx, []int{1})
	ok("DynamicContents.BatchDelete", err)

	_, _, err = c.SMSes.List(ctx, lo)
	ok("SMSes.List", err)
	for _, err = range c.SMSes.All(ctx, lo) {
		ok("SMSes.All", err)
	}
	_, _, err = c.SMSes.Get(ctx, 1)
	ok("SMSes.Get", err)
	_, _, err = c.SMSes.Create(ctx, mautic.SMSInput{Name: new("S")})
	ok("SMSes.Create", err)
	_, _, err = c.SMSes.BatchCreate(ctx, []mautic.SMSInput{{Name: new("S")}})
	ok("SMSes.BatchCreate", err)
	_, _, err = c.SMSes.Replace(ctx, 1, mautic.SMSInput{Name: new("S")})
	ok("SMSes.Replace", err)
	_, _, err = c.SMSes.Update(ctx, 1, mautic.SMSInput{Name: new("S")})
	ok("SMSes.Update", err)
	_, _, err = c.SMSes.BatchReplace(ctx, []mautic.SMSInput{{ID: new(1), Name: new("S")}})
	ok("SMSes.BatchReplace", err)
	_, _, err = c.SMSes.BatchUpdate(ctx, []mautic.SMSInput{{ID: new(1), Name: new("S")}})
	ok("SMSes.BatchUpdate", err)
	_, _, err = c.SMSes.Delete(ctx, 1)
	ok("SMSes.Delete", err)
	_, _, err = c.SMSes.BatchDelete(ctx, []int{1})
	ok("SMSes.BatchDelete", err)
	_, _, err = c.SMSes.SendToContact(ctx, 1, 2)
	ok("SMSes.SendToContact", err)

	_, _, err = c.Reports.List(ctx, lo)
	ok("Reports.List", err)
	for _, err = range c.Reports.All(ctx, lo) {
		ok("Reports.All", err)
	}
	_, _, err = c.Reports.Get(ctx, 1, mautic.ReportGetOptions{DateFrom: "2027-01-01", DateTo: "2027-01-31", Page: 1, Limit: 50})
	ok("Reports.Get", err)
	_, _, err = c.Reports.Create(ctx, mautic.ReportInput{Name: new("R")})
	ok("Reports.Create", err)
	_, _, err = c.Reports.BatchCreate(ctx, []mautic.ReportInput{{Name: new("R")}})
	ok("Reports.BatchCreate", err)
	_, _, err = c.Reports.Replace(ctx, 1, mautic.ReportInput{Name: new("R")})
	ok("Reports.Replace", err)
	_, _, err = c.Reports.Update(ctx, 1, mautic.ReportInput{Name: new("R")})
	ok("Reports.Update", err)
	_, _, err = c.Reports.BatchReplace(ctx, []mautic.ReportInput{{ID: new(1), Name: new("R")}})
	ok("Reports.BatchReplace", err)
	_, _, err = c.Reports.BatchUpdate(ctx, []mautic.ReportInput{{ID: new(1), Name: new("R")}})
	ok("Reports.BatchUpdate", err)
	_, _, err = c.Reports.Delete(ctx, 1)
	ok("Reports.Delete", err)
	_, _, err = c.Reports.BatchDelete(ctx, []int{1})
	ok("Reports.BatchDelete", err)

	_, _, err = c.Stats.ListTables(ctx)
	ok("Stats.ListTables", err)
	_, _, err = c.Stats.GetTable(ctx, "email_stats", mautic.StatsQueryOptions{Start: 1, Limit: 10, Order: "id", Where: "id:1"})
	ok("Stats.GetTable", err)

	_, _, err = c.Users.List(ctx, lo)
	ok("Users.List", err)
	for _, err = range c.Users.All(ctx, lo) {
		ok("Users.All", err)
	}
	_, _, err = c.Users.Get(ctx, 1)
	ok("Users.Get", err)
	_, _, err = c.Users.Create(ctx, mautic.UserInput{Username: new("u"), PlainPassword: &mautic.UserPasswordInput{Password: mautic.NewSecret("p"), Confirm: mautic.NewSecret("p")}})
	ok("Users.Create", err)
	_, _, err = c.Users.BatchCreate(ctx, []mautic.UserInput{{Username: new("u")}})
	ok("Users.BatchCreate", err)
	_, _, err = c.Users.Replace(ctx, 1, mautic.UserInput{Username: new("u")})
	ok("Users.Replace", err)
	_, _, err = c.Users.Update(ctx, 1, mautic.UserInput{Username: new("u")})
	ok("Users.Update", err)
	_, _, err = c.Users.BatchReplace(ctx, []mautic.UserInput{{ID: new(1), Username: new("u")}})
	ok("Users.BatchReplace", err)
	_, _, err = c.Users.BatchUpdate(ctx, []mautic.UserInput{{ID: new(1), Username: new("u")}})
	ok("Users.BatchUpdate", err)
	_, _, err = c.Users.Delete(ctx, 1)
	ok("Users.Delete", err)
	_, _, err = c.Users.BatchDelete(ctx, []int{1})
	ok("Users.BatchDelete", err)
	_, _, err = c.Users.Self(ctx)
	ok("Users.Self", err)
	_, _, err = c.Users.ListRoles(ctx)
	ok("Users.ListRoles", err)
	_, _, err = c.Users.PermissionCheck(ctx, 1, mautic.PermissionCheckInput{Permissions: []string{"lead:leads:viewown"}})
	ok("Users.PermissionCheck", err)

	_, _, err = c.Roles.List(ctx, lo)
	ok("Roles.List", err)
	for _, err = range c.Roles.All(ctx, lo) {
		ok("Roles.All", err)
	}
	_, _, err = c.Roles.Get(ctx, 1)
	ok("Roles.Get", err)
	_, _, err = c.Roles.Create(ctx, mautic.RoleInput{Name: new("Admin")})
	ok("Roles.Create", err)
	_, _, err = c.Roles.BatchCreate(ctx, []mautic.RoleInput{{Name: new("Admin")}})
	ok("Roles.BatchCreate", err)
	_, _, err = c.Roles.Replace(ctx, 1, mautic.RoleInput{Name: new("Admin")})
	ok("Roles.Replace", err)
	_, _, err = c.Roles.Update(ctx, 1, mautic.RoleInput{Name: new("Admin")})
	ok("Roles.Update", err)
	_, _, err = c.Roles.BatchReplace(ctx, []mautic.RoleInput{{ID: new(1), Name: new("Admin")}})
	ok("Roles.BatchReplace", err)
	_, _, err = c.Roles.BatchUpdate(ctx, []mautic.RoleInput{{ID: new(1), Name: new("Admin")}})
	ok("Roles.BatchUpdate", err)
	_, _, err = c.Roles.Delete(ctx, 1)
	ok("Roles.Delete", err)
	_, _, err = c.Roles.BatchDelete(ctx, []int{1})
	ok("Roles.BatchDelete", err)

	_, _, err = c.Files.List(ctx, mautic.FileDirImages, "sub")
	ok("Files.List", err)
	_, _, err = c.Files.Upload(ctx, mautic.FileDirAssets, mautic.UploadInput{Filename: "guide.pdf", ContentType: "application/pdf", Body: strings.NewReader("pdf")})
	ok("Files.Upload", err)
	_, _, err = c.Files.Delete(ctx, mautic.FileDirImages, "logo.png")
	ok("Files.Delete", err)

	_, _, err = c.Themes.List(ctx)
	ok("Themes.List", err)
	var themeBuf bytes.Buffer
	_, _, err = c.Themes.Download(ctx, "blank", &themeBuf, mautic.DownloadOptions{})
	ok("Themes.Download", err)
	_, _, err = c.Themes.Upload(ctx, mautic.UploadInput{Filename: "t.zip", ContentType: "application/zip", Body: strings.NewReader("zip")})
	ok("Themes.Upload", err)
	_, _, err = c.Themes.Delete(ctx, "blank")
	ok("Themes.Delete", err)

	_, _, err = c.Dashboard.ListWidgets(ctx)
	ok("Dashboard.ListWidgets", err)
	_, _, err = c.Dashboard.GetWidgetData(ctx, "created.leads.in.time", mautic.DashboardWidgetOptions{
		Timezone: "UTC", DateFrom: "2027-01-01", DateTo: "2027-01-31", TimeUnit: "d",
	})
	ok("Dashboard.GetWidgetData", err)

	_, _, err = c.Messages.List(ctx, lo)
	ok("Messages.List", err)
	for _, err = range c.Messages.All(ctx, lo) {
		ok("Messages.All", err)
	}
	_, _, err = c.Messages.Get(ctx, 1)
	ok("Messages.Get", err)
	_, _, err = c.Messages.Create(ctx, mautic.MarketingMessageInput{Name: new("M")})
	ok("Messages.Create", err)
	_, _, err = c.Messages.BatchCreate(ctx, []mautic.MarketingMessageInput{{Name: new("M")}})
	ok("Messages.BatchCreate", err)
	_, _, err = c.Messages.Replace(ctx, 1, mautic.MarketingMessageInput{Name: new("M")})
	ok("Messages.Replace", err)
	_, _, err = c.Messages.Update(ctx, 1, mautic.MarketingMessageInput{Name: new("M")})
	ok("Messages.Update", err)
	_, _, err = c.Messages.BatchReplace(ctx, []mautic.MarketingMessageInput{{ID: new(1), Name: new("M")}})
	ok("Messages.BatchReplace", err)
	_, _, err = c.Messages.BatchUpdate(ctx, []mautic.MarketingMessageInput{{ID: new(1), Name: new("M")}})
	ok("Messages.BatchUpdate", err)
	_, _, err = c.Messages.Delete(ctx, 1)
	ok("Messages.Delete", err)
	_, _, err = c.Messages.BatchDelete(ctx, []int{1})
	ok("Messages.BatchDelete", err)

	_, _, err = c.Notifications.List(ctx, lo)
	ok("Notifications.List", err)
	for _, err = range c.Notifications.All(ctx, lo) {
		ok("Notifications.All", err)
	}
	_, _, err = c.Notifications.Get(ctx, 1)
	ok("Notifications.Get", err)
	_, _, err = c.Notifications.Create(ctx, mautic.NotificationInput{Name: new("N")})
	ok("Notifications.Create", err)
	_, _, err = c.Notifications.BatchCreate(ctx, []mautic.NotificationInput{{Name: new("N")}})
	ok("Notifications.BatchCreate", err)
	_, _, err = c.Notifications.Replace(ctx, 1, mautic.NotificationInput{Name: new("N")})
	ok("Notifications.Replace", err)
	_, _, err = c.Notifications.Update(ctx, 1, mautic.NotificationInput{Name: new("N")})
	ok("Notifications.Update", err)
	_, _, err = c.Notifications.BatchReplace(ctx, []mautic.NotificationInput{{ID: new(1), Name: new("N")}})
	ok("Notifications.BatchReplace", err)
	_, _, err = c.Notifications.BatchUpdate(ctx, []mautic.NotificationInput{{ID: new(1), Name: new("N")}})
	ok("Notifications.BatchUpdate", err)
	_, _, err = c.Notifications.Delete(ctx, 1)
	ok("Notifications.Delete", err)
	_, _, err = c.Notifications.BatchDelete(ctx, []int{1})
	ok("Notifications.BatchDelete", err)

	_, _, err = c.Focus.List(ctx, lo)
	ok("Focus.List", err)
	for _, err = range c.Focus.All(ctx, lo) {
		ok("Focus.All", err)
	}
	_, _, err = c.Focus.Get(ctx, 1)
	ok("Focus.Get", err)
	_, _, err = c.Focus.Create(ctx, mautic.FocusItemInput{Name: new("F")})
	ok("Focus.Create", err)
	_, _, err = c.Focus.BatchCreate(ctx, []mautic.FocusItemInput{{Name: new("F")}})
	ok("Focus.BatchCreate", err)
	_, _, err = c.Focus.Replace(ctx, 1, mautic.FocusItemInput{Name: new("F")})
	ok("Focus.Replace", err)
	_, _, err = c.Focus.Update(ctx, 1, mautic.FocusItemInput{Name: new("F")})
	ok("Focus.Update", err)
	_, _, err = c.Focus.BatchReplace(ctx, []mautic.FocusItemInput{{ID: new(1), Name: new("F")}})
	ok("Focus.BatchReplace", err)
	_, _, err = c.Focus.BatchUpdate(ctx, []mautic.FocusItemInput{{ID: new(1), Name: new("F")}})
	ok("Focus.BatchUpdate", err)
	_, _, err = c.Focus.Delete(ctx, 1)
	ok("Focus.Delete", err)
	_, _, err = c.Focus.BatchDelete(ctx, []int{1})
	ok("Focus.BatchDelete", err)
	_, _, err = c.Focus.GenerateJS(ctx, 1)
	ok("Focus.GenerateJS", err)

	_, _, err = c.Tweets.List(ctx, lo)
	ok("Tweets.List", err)
	for _, err = range c.Tweets.All(ctx, lo) {
		ok("Tweets.All", err)
	}
	_, _, err = c.Tweets.Get(ctx, 1)
	ok("Tweets.Get", err)
	_, _, err = c.Tweets.Create(ctx, mautic.TweetInput{Name: new("T")})
	ok("Tweets.Create", err)
	_, _, err = c.Tweets.BatchCreate(ctx, []mautic.TweetInput{{Name: new("T")}})
	ok("Tweets.BatchCreate", err)
	_, _, err = c.Tweets.Replace(ctx, 1, mautic.TweetInput{Name: new("T")})
	ok("Tweets.Replace", err)
	_, _, err = c.Tweets.Update(ctx, 1, mautic.TweetInput{Name: new("T")})
	ok("Tweets.Update", err)
	_, _, err = c.Tweets.BatchReplace(ctx, []mautic.TweetInput{{ID: new(1), Name: new("T")}})
	ok("Tweets.BatchReplace", err)
	_, _, err = c.Tweets.BatchUpdate(ctx, []mautic.TweetInput{{ID: new(1), Name: new("T")}})
	ok("Tweets.BatchUpdate", err)
	_, _, err = c.Tweets.Delete(ctx, 1)
	ok("Tweets.Delete", err)
	_, _, err = c.Tweets.BatchDelete(ctx, []int{1})
	ok("Tweets.BatchDelete", err)
}

// TestSMSSendNoRetryNoRedirectAndAcceptedWrite proves that
// GET /api/smses/{id}/contact/{contactId}/send NEVER retries automatically,
// NEVER follows redirects, and returns *AcceptedWriteError when a 2xx response
// cannot be decoded.
func TestSMSSendNoRetryNoRedirectAndAcceptedWrite(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		switch r.URL.Path {
		case "/api/smses/1/contact/1/send":
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"errors":[{"code":503,"message":"temporary"}]}`))
		case "/api/smses/2/contact/1/send":
			http.Redirect(w, r, "/api/smses/99/contact/1/send", http.StatusFound)
		case "/api/smses/3/contact/1/send":
			w.Header().Set("X-Request-Id", "sms-req-3")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{truncated`))
		}
	}))
	defer srv.Close()

	c, err := mautic.NewClient(
		mautic.WithBaseURL(srv.URL),
		mautic.WithRetry(mautic.DefaultRetryPolicy()),
	)
	if err != nil {
		t.Fatal(err)
	}

	// 1. 503 must NOT retry (hits == 1).
	if _, _, smsErr := c.SMSes.SendToContact(context.Background(), 1, 1); !errors.Is(smsErr, mautic.ErrServer) {
		t.Fatalf("SMS 503 err = %v, want ErrServer", smsErr)
	}
	if hits.Load() != 1 {
		t.Fatalf("SMS 503 hits = %d, want 1 (must never retry)", hits.Load())
	}

	// 2. Redirect must be blocked (hits == 2, never follows to /smses/99/...).
	if _, _, smsErr := c.SMSes.SendToContact(context.Background(), 2, 1); smsErr == nil {
		t.Fatal("expected redirect blocked error for SMS send")
	}
	if hits.Load() != 2 {
		t.Fatalf("SMS redirect hits = %d, want 2 (must never follow redirect)", hits.Load())
	}

	// 3. Unreadable 2xx body returns ErrAcceptedWriteResponse + Response metadata.
	_, meta, err := c.SMSes.SendToContact(context.Background(), 3, 1)
	if !errors.Is(err, mautic.ErrAcceptedWriteResponse) || meta == nil || meta.RequestID != "sms-req-3" {
		t.Fatalf("SMS unreadable 2xx = (meta=%+v, err=%v), want ErrAcceptedWriteResponse", meta, err)
	}
}

// TestAllResponseTypesAcceptNull verifies by reflection that every exported
// response struct in package mautic decodes cleanly when every JSON field is
// null and when the top-level value is null.
func TestAllResponseTypesAcceptNull(t *testing.T) {
	types := []reflect.Type{
		reflect.TypeFor[mautic.SuccessResponse](),
		reflect.TypeFor[mautic.EntityFields](),
		reflect.TypeFor[mautic.ContactFieldValue](),
		reflect.TypeFor[mautic.UserSummary](),
		reflect.TypeFor[mautic.CategorySummary](),
		reflect.TypeFor[mautic.StageSummary](),
		reflect.TypeFor[mautic.ContactSummary](),
		reflect.TypeFor[mautic.FormSummary](),
		reflect.TypeFor[mautic.SegmentSummary](),
		reflect.TypeFor[mautic.PointGroupSummary](),
		reflect.TypeFor[mautic.IPAddress](),
		reflect.TypeFor[mautic.FilterRule](),
		reflect.TypeFor[mautic.ReportFilter](),
		reflect.TypeFor[mautic.FormField](),
		reflect.TypeFor[mautic.FormAction](),
		reflect.TypeFor[mautic.PointTriggerEvent](),
		reflect.TypeFor[mautic.MarketingMessageChannel](),
		reflect.TypeFor[mautic.Contact](),
		reflect.TypeFor[mautic.DoNotContact](),
		reflect.TypeFor[mautic.UTMTag](),
		reflect.TypeFor[mautic.ActivityEvent](),
		reflect.TypeFor[mautic.ActivityResponse](),
		reflect.TypeFor[mautic.Segment](),
		reflect.TypeFor[mautic.SegmentAddContactsResponse](),
		reflect.TypeFor[mautic.Campaign](),
		reflect.TypeFor[mautic.CampaignEvent](),
		reflect.TypeFor[mautic.Email](),
		reflect.TypeFor[mautic.EmailSendBroadcastResponse](),
		reflect.TypeFor[mautic.Form](),
		reflect.TypeFor[mautic.FormSubmission](),
		reflect.TypeFor[mautic.Company](),
		reflect.TypeFor[mautic.TypesMapResponse](),
		reflect.TypeFor[mautic.PointAction](),
		reflect.TypeFor[mautic.PointTrigger](),
		reflect.TypeFor[mautic.PointGroup](),
		reflect.TypeFor[mautic.PointGroupScore](),
		reflect.TypeFor[mautic.PointInsight](),
		reflect.TypeFor[mautic.Tag](),
		reflect.TypeFor[mautic.Webhook](),
		reflect.TypeFor[mautic.WebhookTriggersResponse](),
		reflect.TypeFor[mautic.Field](),
		reflect.TypeFor[mautic.Note](),
		reflect.TypeFor[mautic.Stage](),
		reflect.TypeFor[mautic.Category](),
		reflect.TypeFor[mautic.Project](),
		reflect.TypeFor[mautic.Asset](),
		reflect.TypeFor[mautic.LandingPage](),
		reflect.TypeFor[mautic.DynamicContent](),
		reflect.TypeFor[mautic.SMS](),
		reflect.TypeFor[mautic.SMSSendResponse](),
		reflect.TypeFor[mautic.MarketingMessage](),
		reflect.TypeFor[mautic.Notification](),
		reflect.TypeFor[mautic.FocusItem](),
		reflect.TypeFor[mautic.FocusJSResponse](),
		reflect.TypeFor[mautic.Tweet](),
		reflect.TypeFor[mautic.Device](),
		reflect.TypeFor[mautic.Report](),
		reflect.TypeFor[mautic.StatsTablesResponse](),
		reflect.TypeFor[mautic.StatsRowsResponse](),
		reflect.TypeFor[mautic.Role](),
		reflect.TypeFor[mautic.User](),
		reflect.TypeFor[mautic.PermissionCheckResponse](),
		reflect.TypeFor[mautic.FileEntry](),
		reflect.TypeFor[mautic.FileListResponse](),
		reflect.TypeFor[mautic.FileUploadResponse](),
		reflect.TypeFor[mautic.Theme](),
		reflect.TypeFor[mautic.ThemeListResponse](),
		reflect.TypeFor[mautic.DashboardWidgetTypesResponse](),
		reflect.TypeFor[mautic.DashboardWidgetDataResponse](),
	}

	for _, rt := range types {
		// 1. Top-level null.
		ptr := reflect.New(rt)
		if err := json.Unmarshal([]byte("null"), ptr.Interface()); err != nil {
			t.Errorf("%s top-level null: %v", rt.Name(), err)
		}

		// 2. Object with every JSON-tagged field set to null.
		obj := make(map[string]any)
		for i := range rt.NumField() {
			tag := rt.Field(i).Tag.Get("json")
			if tag == "" || tag == "-" {
				continue
			}
			name, _, _ := strings.Cut(tag, ",")
			if name != "" {
				obj[name] = nil
			}
		}
		raw, err := json.Marshal(obj)
		if err != nil {
			t.Fatalf("%s marshal all-null: %v", rt.Name(), err)
		}
		ptr2 := reflect.New(rt)
		if err := json.Unmarshal(raw, ptr2.Interface()); err != nil {
			t.Errorf("%s all-fields-null (%s): %v", rt.Name(), raw, err)
		}
	}
}

// TestOpenAPIStrictFieldCoverage parses openapi/openapi.json, resolves $ref,
// allOf, oneOf, and anyOf, and verifies by reflection that every documented
// schema with properties is represented by a typed Go struct with matching
// fields (rejecting json.RawMessage/map[string]any/any when properties are
// defined in the contract, per S5).
func TestOpenAPIStrictFieldCoverage(t *testing.T) {
	data, err := os.ReadFile("openapi/openapi.json")
	if err != nil {
		t.Fatalf("read openapi.json: %v", err)
	}
	var doc map[string]any
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatalf("parse openapi.json: %v", err)
	}

	// Verify total operations count is 363.
	paths, _ := doc["paths"].(map[string]any)
	opCount := 0
	for _, rawItem := range paths {
		item, _ := rawItem.(map[string]any)
		for m := range item {
			switch m {
			case "get", "post", "put", "patch", "delete":
				opCount++
			}
		}
	}
	if opCount != 363 {
		t.Fatalf("openapi operation count = %d, want 363", opCount)
	}

	schemaToGo := map[string]reflect.Type{
		"SuccessResponse":              reflect.TypeFor[mautic.SuccessResponse](),
		"UserSummary":                  reflect.TypeFor[mautic.UserSummary](),
		"CategorySummary":              reflect.TypeFor[mautic.CategorySummary](),
		"StageSummary":                 reflect.TypeFor[mautic.StageSummary](),
		"ContactSummary":               reflect.TypeFor[mautic.ContactSummary](),
		"FormSummary":                  reflect.TypeFor[mautic.FormSummary](),
		"SegmentSummary":               reflect.TypeFor[mautic.SegmentSummary](),
		"PointGroupSummary":            reflect.TypeFor[mautic.PointGroupSummary](),
		"IPAddress":                    reflect.TypeFor[mautic.IPAddress](),
		"FilterRule":                   reflect.TypeFor[mautic.FilterRule](),
		"ReportFilter":                 reflect.TypeFor[mautic.ReportFilter](),
		"FormField":                    reflect.TypeFor[mautic.FormField](),
		"FormAction":                   reflect.TypeFor[mautic.FormAction](),
		"FormRefInput":                 reflect.TypeFor[mautic.FormRefInput](),
		"SegmentRefInput":              reflect.TypeFor[mautic.SegmentRefInput](),
		"PointTriggerEvent":            reflect.TypeFor[mautic.PointTriggerEvent](),
		"MarketingMessageChannel":      reflect.TypeFor[mautic.MarketingMessageChannel](),
		"UserPasswordInput":            reflect.TypeFor[mautic.UserPasswordInput](),
		"ContactFieldValue":            reflect.TypeFor[mautic.ContactFieldValue](),
		"EntityFields":                 reflect.TypeFor[mautic.EntityFields](),
		"Contact":                      reflect.TypeFor[mautic.Contact](),
		"ContactInput":                 reflect.TypeFor[mautic.ContactInput](),
		"DoNotContact":                 reflect.TypeFor[mautic.DoNotContact](),
		"DNCInput":                     reflect.TypeFor[mautic.DNCInput](),
		"UTMTag":                       reflect.TypeFor[mautic.UTMTag](),
		"UTMTagInput":                  reflect.TypeFor[mautic.UTMTagInput](),
		"PointsAdjustInput":            reflect.TypeFor[mautic.PointsAdjustInput](),
		"ActivityEvent":                reflect.TypeFor[mautic.ActivityEvent](),
		"ActivityResponse":             reflect.TypeFor[mautic.ActivityResponse](),
		"Segment":                      reflect.TypeFor[mautic.Segment](),
		"SegmentInput":                 reflect.TypeFor[mautic.SegmentInput](),
		"SegmentAddContactsInput":      reflect.TypeFor[mautic.SegmentAddContactsInput](),
		"SegmentAddContactsResponse":   reflect.TypeFor[mautic.SegmentAddContactsResponse](),
		"Campaign":                     reflect.TypeFor[mautic.Campaign](),
		"CampaignInput":                reflect.TypeFor[mautic.CampaignInput](),
		"CampaignEvent":                reflect.TypeFor[mautic.CampaignEvent](),
		"CampaignEventInput":           reflect.TypeFor[mautic.CampaignEventInput](),
		"CampaignEventLogEditInput":    reflect.TypeFor[mautic.CampaignEventLogEditInput](),
		"Email":                        reflect.TypeFor[mautic.Email](),
		"EmailInput":                   reflect.TypeFor[mautic.EmailInput](),
		"EmailSendContactInput":        reflect.TypeFor[mautic.EmailSendContactInput](),
		"EmailSendBroadcastResponse":   reflect.TypeFor[mautic.EmailSendBroadcastResponse](),
		"Form":                         reflect.TypeFor[mautic.Form](),
		"FormInput":                    reflect.TypeFor[mautic.FormInput](),
		"FormSubmission":               reflect.TypeFor[mautic.FormSubmission](),
		"Company":                      reflect.TypeFor[mautic.Company](),
		"CompanyInput":                 reflect.TypeFor[mautic.CompanyInput](),
		"CompanyBatchAddContactsInput": reflect.TypeFor[mautic.CompanyBatchAddContactsInput](),
		"PointAction":                  reflect.TypeFor[mautic.PointAction](),
		"PointActionInput":             reflect.TypeFor[mautic.PointActionInput](),
		"PointTrigger":                 reflect.TypeFor[mautic.PointTrigger](),
		"PointTriggerInput":            reflect.TypeFor[mautic.PointTriggerInput](),
		"PointGroup":                   reflect.TypeFor[mautic.PointGroup](),
		"PointGroupInput":              reflect.TypeFor[mautic.PointGroupInput](),
		"PointGroupScore":              reflect.TypeFor[mautic.PointGroupScore](),
		"PointInsight":                 reflect.TypeFor[mautic.PointInsight](),
		"PointInsightInput":            reflect.TypeFor[mautic.PointInsightInput](),
		"Tag":                          reflect.TypeFor[mautic.Tag](),
		"TagInput":                     reflect.TypeFor[mautic.TagInput](),
		"Webhook":                      reflect.TypeFor[mautic.Webhook](),
		"WebhookInput":                 reflect.TypeFor[mautic.WebhookInput](),
		"WebhookTriggersResponse":      reflect.TypeFor[mautic.WebhookTriggersResponse](),
		"Field":                        reflect.TypeFor[mautic.Field](),
		"FieldInput":                   reflect.TypeFor[mautic.FieldInput](),
		"Note":                         reflect.TypeFor[mautic.Note](),
		"NoteInput":                    reflect.TypeFor[mautic.NoteInput](),
		"Stage":                        reflect.TypeFor[mautic.Stage](),
		"StageInput":                   reflect.TypeFor[mautic.StageInput](),
		"Category":                     reflect.TypeFor[mautic.Category](),
		"CategoryInput":                reflect.TypeFor[mautic.CategoryInput](),
		"Device":                       reflect.TypeFor[mautic.Device](),
		"DeviceInput":                  reflect.TypeFor[mautic.DeviceInput](),
		"Project":                      reflect.TypeFor[mautic.Project](),
		"ProjectInput":                 reflect.TypeFor[mautic.ProjectInput](),
		"Asset":                        reflect.TypeFor[mautic.Asset](),
		"AssetInput":                   reflect.TypeFor[mautic.AssetInput](),
		"LandingPage":                  reflect.TypeFor[mautic.LandingPage](),
		"LandingPageInput":             reflect.TypeFor[mautic.LandingPageInput](),
		"DynamicContent":               reflect.TypeFor[mautic.DynamicContent](),
		"DynamicContentInput":          reflect.TypeFor[mautic.DynamicContentInput](),
		"SMS":                          reflect.TypeFor[mautic.SMS](),
		"SMSInput":                     reflect.TypeFor[mautic.SMSInput](),
		"SMSSendResponse":              reflect.TypeFor[mautic.SMSSendResponse](),
		"Report":                       reflect.TypeFor[mautic.Report](),
		"ReportInput":                  reflect.TypeFor[mautic.ReportInput](),
		"User":                         reflect.TypeFor[mautic.User](),
		"UserInput":                    reflect.TypeFor[mautic.UserInput](),
		"PermissionCheckInput":         reflect.TypeFor[mautic.PermissionCheckInput](),
		"PermissionCheckResponse":      reflect.TypeFor[mautic.PermissionCheckResponse](),
		"Role":                         reflect.TypeFor[mautic.Role](),
		"RoleInput":                    reflect.TypeFor[mautic.RoleInput](),
		"MarketingMessage":             reflect.TypeFor[mautic.MarketingMessage](),
		"MarketingMessageInput":        reflect.TypeFor[mautic.MarketingMessageInput](),
		"Notification":                 reflect.TypeFor[mautic.Notification](),
		"NotificationInput":            reflect.TypeFor[mautic.NotificationInput](),
		"FocusItem":                    reflect.TypeFor[mautic.FocusItem](),
		"FocusItemInput":               reflect.TypeFor[mautic.FocusItemInput](),
		"FocusJSResponse":              reflect.TypeFor[mautic.FocusJSResponse](),
		"Tweet":                        reflect.TypeFor[mautic.Tweet](),
		"TweetInput":                   reflect.TypeFor[mautic.TweetInput](),
		"StatsTablesResponse":          reflect.TypeFor[mautic.StatsTablesResponse](),
		"StatsRowsResponse":            reflect.TypeFor[mautic.StatsRowsResponse](),
		"FileEntry":                    reflect.TypeFor[mautic.FileEntry](),
		"FileListResponse":             reflect.TypeFor[mautic.FileListResponse](),
		"FileUploadResponse":           reflect.TypeFor[mautic.FileUploadResponse](),
		"Theme":                        reflect.TypeFor[mautic.Theme](),
		"ThemeListResponse":            reflect.TypeFor[mautic.ThemeListResponse](),
		"DashboardWidgetTypesResponse": reflect.TypeFor[mautic.DashboardWidgetTypesResponse](),
		"DashboardWidgetDataResponse":  reflect.TypeFor[mautic.DashboardWidgetDataResponse](),
		"TypesMapResponse":             reflect.TypeFor[mautic.TypesMapResponse](),
	}

	resolveSchema := func(s map[string]any) map[string]any {
		for s != nil {
			ref, ok := s["$ref"].(string)
			if !ok {
				return s
			}
			parts := strings.Split(strings.TrimPrefix(ref, "#/"), "/")
			var cur any = doc
			for _, p := range parts {
				m, _ := cur.(map[string]any)
				cur = m[p]
			}
			s, _ = cur.(map[string]any)
		}
		return nil
	}

	var collectProps func(s map[string]any, out map[string]map[string]any)
	collectProps = func(s map[string]any, out map[string]map[string]any) {
		s = resolveSchema(s)
		if s == nil {
			return
		}
		for _, kw := range []string{"allOf", "oneOf", "anyOf"} {
			if list, ok := s[kw].([]any); ok {
				for _, elem := range list {
					if em, ok := elem.(map[string]any); ok {
						collectProps(em, out)
					}
				}
			}
		}
		if props, ok := s["properties"].(map[string]any); ok {
			for k, v := range props {
				if vm, ok := v.(map[string]any); ok {
					out[k] = resolveSchema(vm)
				}
			}
		}
	}

	rawJSONType := reflect.TypeFor[json.RawMessage]()
	var checkStruct func(schemaName string, schema map[string]any, goType reflect.Type)
	checkStruct = func(schemaName string, schema map[string]any, goType reflect.Type) {
		for goType.Kind() == reflect.Pointer {
			goType = goType.Elem()
		}
		if goType.Kind() != reflect.Struct {
			t.Errorf("%s: Go type %s is not a struct", schemaName, goType)
			return
		}
		fields := make(map[string]reflect.Type, goType.NumField())
		for i := range goType.NumField() {
			sf := goType.Field(i)
			tag := sf.Tag.Get("json")
			if tag == "" || tag == "-" {
				continue
			}
			name, _, _ := strings.Cut(tag, ",")
			if name != "" {
				fields[name] = sf.Type
			}
		}
		props := make(map[string]map[string]any)
		collectProps(schema, props)
		for propName, propSchema := range props {
			ft, exists := fields[propName]
			if !exists {
				t.Errorf("%s: missing Go field for OpenAPI property %q on %s", schemaName, propName, goType.Name())
				continue
			}
			// Per S5: if the property schema defines explicit properties, the Go field
			// MUST NOT be json.RawMessage, map[string]any, or any.
			if propSchema != nil {
				target := propSchema
				goField := ft
				if target["type"] == "array" {
					if items, ok := target["items"].(map[string]any); ok {
						target = resolveSchema(items)
					}
					if goField.Kind() == reflect.Slice {
						goField = goField.Elem()
					}
				}
				if subProps, hasProps := target["properties"].(map[string]any); hasProps && len(subProps) > 0 {
					if goField == rawJSONType || goField.Kind() == reflect.Interface || (goField.Kind() == reflect.Map && goField.Elem().Kind() == reflect.Interface) {
						t.Errorf("%s.%s: OpenAPI schema defines properties, Go field %s must be a typed struct (not %s)", schemaName, propName, goType.Name(), ft)
						continue
					}
					checkStruct(schemaName+"."+propName, target, goField)
				}
			}
		}
	}

	components, _ := doc["components"].(map[string]any)
	schemas, _ := components["schemas"].(map[string]any)
	for name, rawSchema := range schemas {
		if name == "ErrorResponse" {
			continue
		}
		goType, ok := schemaToGo[name]
		if !ok {
			t.Errorf("OpenAPI schema %q is not mapped to a Go type in TestOpenAPIStrictFieldCoverage", name)
			continue
		}
		sm, _ := rawSchema.(map[string]any)
		checkStruct(name, sm, goType)
	}
}

// TestPublicSecretFieldsByReflection inspects exported structs in package
// mautic and fails if any field whose name indicates a password, token, secret,
// or key is not typed as mautic.Secret (with an explicit allowlist of
// non-secret fields).
func TestPublicSecretFieldsByReflection(t *testing.T) {
	secretType := reflect.TypeFor[mautic.Secret]()
	secretPtrType := reflect.TypeFor[*mautic.Secret]()

	// Explicit allowlist of non-secret fields whose names contain "token".
	allow := map[string]string{
		"Token.TokenType":                  "OAuth 2.0 public token type label (e.g. bearer)",
		"EmailSendContactInput.Tokens":     "email template merge placeholder map (e.g. {firstname})",
		"ClientCredentialsConfig.TokenURL": "OAuth 2.0 public token endpoint URL",
		"AuthorizationCodeConfig.TokenURL": "OAuth 2.0 public token endpoint URL",
		"RefreshTokenConfig.TokenURL":      "OAuth 2.0 public token endpoint URL",
		"ClientCredentialsConfig.OnToken":  "callback function receiving a Token whose secrets are Secret",
		"RefreshTokenConfig.OnToken":       "callback function receiving a Token whose secrets are Secret",
		"RefreshTokenConfig.InitialToken":  "Token struct whose AccessToken and RefreshToken fields are Secret",
	}

	publicStructs := []reflect.Type{
		reflect.TypeFor[mautic.Token](),
		reflect.TypeFor[mautic.ClientCredentialsConfig](),
		reflect.TypeFor[mautic.AuthorizationCodeConfig](),
		reflect.TypeFor[mautic.RefreshTokenConfig](),
		reflect.TypeFor[mautic.UserPasswordInput](),
		reflect.TypeFor[mautic.Webhook](),
		reflect.TypeFor[mautic.WebhookInput](),
		reflect.TypeFor[mautic.User](),
		reflect.TypeFor[mautic.UserInput](),
		reflect.TypeFor[mautic.Contact](),
		reflect.TypeFor[mautic.ContactInput](),
		reflect.TypeFor[mautic.EmailSendContactInput](),
		reflect.TypeFor[mautic.Email](),
		reflect.TypeFor[mautic.EmailInput](),
	}

	sensitiveSubstrings := []string{"password", "passwd", "secret", "token", "apikey", "privatekey"}
	for _, st := range publicStructs {
		for i := range st.NumField() {
			sf := st.Field(i)
			if !sf.IsExported() {
				continue
			}
			lower := strings.ToLower(sf.Name)
			sensitive := false
			for _, sub := range sensitiveSubstrings {
				if strings.Contains(lower, sub) {
					sensitive = true
					break
				}
			}
			if !sensitive {
				continue
			}
			if sf.Type == secretType || sf.Type == secretPtrType || sf.Type == reflect.TypeFor[*mautic.UserPasswordInput]() {
				continue
			}
			key := st.Name() + "." + sf.Name
			if _, ok := allow[key]; ok {
				continue
			}
			t.Errorf("exported field %s has type %s, want mautic.Secret", key, sf.Type)
		}
	}
}
