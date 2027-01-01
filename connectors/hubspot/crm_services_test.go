package hubspot

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestAssociationsPipelinesOwnersProperties exercises all Associations v4 (8),
// Pipelines & Stages v3 (9), Owners v3 (2), and Properties v3 (5) operations.
func TestAssociationsPipelinesOwnersProperties(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		// Associations v4
		case r.Method == http.MethodGet && r.URL.Path == "/crm/v4/objects/contacts/501/associations/companies":
			_, _ = w.Write([]byte(`{"results":[{"toObjectId":"701","associationTypes":[{"category":"HUBSPOT_DEFINED","typeId":1,"label":"Primary"}]}]}`))
		case r.Method == http.MethodPut && r.URL.Path == "/crm/v4/objects/contacts/501/associations/default/companies/701":
			_, _ = w.Write([]byte(`{"status":"COMPLETE","results":[{"from":{"id":"501"},"to":{"id":"701"},"associationSpec":{"associationCategory":"HUBSPOT_DEFINED","associationTypeId":1}}]}`))
		case r.Method == http.MethodPut && r.URL.Path == "/crm/v4/objects/contacts/501/associations/companies/701":
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"fromObjectTypeId":"0-1","fromObjectId":"501","toObjectTypeId":"0-2","toObjectId":"701","labels":["Primary"]}`))
		case r.Method == http.MethodDelete && r.URL.Path == "/crm/v4/objects/contacts/501/associations/companies/701":
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodPost && r.URL.Path == "/crm/v4/associations/contacts/companies/batch/read":
			_, _ = w.Write([]byte(`{"status":"COMPLETE","results":[{"from":{"id":"501"},"to":[{"toObjectId":"701","associationTypes":[{"category":"HUBSPOT_DEFINED","typeId":1}]}]}]}`))
		case r.Method == http.MethodPost && r.URL.Path == "/crm/v4/associations/contacts/companies/batch/create":
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"status":"COMPLETE","results":[{"fromObjectTypeId":"0-1","fromObjectId":"501","toObjectTypeId":"0-2","toObjectId":"701","labels":["Primary"]}]}`))
		case r.Method == http.MethodPost && r.URL.Path == "/crm/v4/associations/contacts/companies/batch/archive":
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodPost && r.URL.Path == "/crm/v4/associations/deals/companies/batch/archive":
			w.WriteHeader(http.StatusMultiStatus)
			_, _ = w.Write([]byte(`{"status":"COMPLETE","results":[],"numErrors":1,"errors":[{"status":"error","category":"VALIDATION_ERROR","message":"bad pair"}]}`))
		case r.Method == http.MethodGet && r.URL.Path == "/crm/associations/v4/contacts/companies/labels":
			_, _ = w.Write([]byte(`{"results":[{"category":"HUBSPOT_DEFINED","typeId":1,"label":"Primary"}]}`))

		// Pipelines & Stages v3
		case r.Method == http.MethodGet && r.URL.Path == "/crm/v3/pipelines/deals":
			_, _ = w.Write([]byte(`{"results":[{"id":"default","label":"Sales Pipeline","displayOrder":0,"stages":[{"id":"qualified","label":"Qualified","displayOrder":0,"metadata":{"probability":"0.2"},"extra_stage":"ok"}],"extra_pipe":"ok"}]}`))
		case r.Method == http.MethodPost && r.URL.Path == "/crm/v3/pipelines/deals":
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"id":"p1","label":"New Pipeline","displayOrder":1,"stages":[]}`))
		case r.Method == http.MethodGet && r.URL.Path == "/crm/v3/pipelines/deals/p1":
			_, _ = w.Write([]byte(`{"id":"p1","label":"New Pipeline","displayOrder":1,"stages":[]}`))
		case r.Method == http.MethodPatch && r.URL.Path == "/crm/v3/pipelines/deals/p1":
			_, _ = w.Write([]byte(`{"id":"p1","label":"Renamed","displayOrder":2,"stages":[]}`))
		case r.Method == http.MethodDelete && r.URL.Path == "/crm/v3/pipelines/deals/p1":
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodGet && r.URL.Path == "/crm/v3/pipelines/deals/p1/stages":
			_, _ = w.Write([]byte(`{"results":[{"id":"s1","label":"Stage 1","displayOrder":0,"metadata":{"probability":"0.5"}}]}`))
		case r.Method == http.MethodPost && r.URL.Path == "/crm/v3/pipelines/deals/p1/stages":
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"id":"s2","label":"Stage 2","displayOrder":1,"metadata":{}}`))
		case r.Method == http.MethodPatch && r.URL.Path == "/crm/v3/pipelines/deals/p1/stages/s2":
			_, _ = w.Write([]byte(`{"id":"s2","label":"Stage 2 Updated","displayOrder":1,"metadata":{}}`))
		case r.Method == http.MethodDelete && r.URL.Path == "/crm/v3/pipelines/deals/p1/stages/s2":
			w.WriteHeader(http.StatusNoContent)

		// Owners v3
		case r.Method == http.MethodGet && r.URL.Path == "/crm/v3/owners":
			_, _ = w.Write([]byte(`{"results":[{"id":"101","email":"owner@example.test","type":"PERSON","firstName":"Grace","lastName":"Hopper","teams":[{"id":"t1","name":"Sales","primary":true}],"extra_owner":"ok"}]}`))
		case r.Method == http.MethodGet && r.URL.Path == "/crm/v3/owners/101":
			_, _ = w.Write([]byte(`{"id":"101","email":"owner@example.test","type":"PERSON","firstName":"Grace"}`))

		// Properties v3
		case r.Method == http.MethodGet && r.URL.Path == "/crm/v3/properties/contacts":
			_, _ = w.Write([]byte(`{"results":[{"name":"favorite_food","label":"Favorite Food","type":"string","fieldType":"text","groupName":"contactinformation","description":"Food","options":[],"extra_prop":"ok"}]}`))
		case r.Method == http.MethodPost && r.URL.Path == "/crm/v3/properties/contacts":
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"name":"favorite_food","label":"Favorite Food","type":"string","fieldType":"text","groupName":"contactinformation","description":"Food","options":[]}`))
		case r.Method == http.MethodGet && r.URL.Path == "/crm/v3/properties/contacts/favorite_food":
			_, _ = w.Write([]byte(`{"name":"favorite_food","label":"Favorite Food","type":"string","fieldType":"text","groupName":"contactinformation","description":"Food","options":[]}`))
		case r.Method == http.MethodPatch && r.URL.Path == "/crm/v3/properties/contacts/favorite_food":
			_, _ = w.Write([]byte(`{"name":"favorite_food","label":"Updated Food","type":"string","fieldType":"text","groupName":"contactinformation","description":"Food","options":[]}`))
		case r.Method == http.MethodDelete && r.URL.Path == "/crm/v3/properties/contacts/favorite_food":
			w.WriteHeader(http.StatusNoContent)

		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	c, cErr := NewClient(WithBaseURL(srv.URL), WithAccessToken(NewSecret("pat-na1-test")), WithRetry(NoRetry()))
	if cErr != nil {
		t.Fatalf("NewClient: %v", cErr)
	}
	ctx := context.Background()

	// Associations v4
	var assocIDs []string
	for a, err := range c.Associations.All(ctx, "contacts", "501", "companies", ListOptions{Limit: 10}) {
		if err != nil {
			t.Fatalf("Associations.All: %v", err)
		}
		assocIDs = append(assocIDs, a.ToObjectID)
	}
	if strings.Join(assocIDs, ",") != "701" {
		t.Fatalf("assocIDs = %v", assocIDs)
	}
	if _, _, err := c.Associations.CreateDefault(ctx, "contacts", "501", "companies", "701"); err != nil {
		t.Fatalf("CreateDefault: %v", err)
	}
	if rec, _, cErr := c.Associations.Create(ctx, "contacts", "501", "companies", "701", []AssociationSpec{{AssociationCategory: "HUBSPOT_DEFINED", AssociationTypeID: 1}}); cErr != nil || rec.ToObjectID != "701" {
		t.Fatalf("Associations.Create: %+v, %v", rec, cErr)
	}
	if _, err := c.Associations.Delete(ctx, "contacts", "501", "companies", "701"); err != nil {
		t.Fatalf("Associations.Delete: %v", err)
	}
	if br, _, err := c.Associations.BatchRead(ctx, "contacts", "companies", BatchReadAssociationsParams{Inputs: []BatchReadAssociationInput{{ID: "501"}}}); err != nil || len(br.Results) != 1 {
		t.Fatalf("Associations.BatchRead: %+v, %v", br, err)
	}
	if br, _, err := c.Associations.BatchCreate(ctx, "contacts", "companies", BatchCreateAssociationsParams{
		Inputs: []BatchCreateAssociationInput{{From: ObjectIDRef{ID: "501"}, To: ObjectIDRef{ID: "701"}, Types: []AssociationSpec{{AssociationCategory: "HUBSPOT_DEFINED", AssociationTypeID: 1}}}},
	}); err != nil || len(br.Results) != 1 {
		t.Fatalf("Associations.BatchCreate: %+v, %v", br, err)
	}
	if _, _, err := c.Associations.BatchArchive(ctx, "contacts", "companies", BatchArchiveAssociationsParams{
		Inputs: []BatchArchiveAssociationInput{{From: ObjectIDRef{ID: "501"}, To: []ObjectIDRef{{ID: "701"}}}},
	}); err != nil {
		t.Fatalf("Associations.BatchArchive 204: %v", err)
	}
	if _, _, err := c.Associations.BatchArchive(ctx, "deals", "companies", BatchArchiveAssociationsParams{
		Inputs: []BatchArchiveAssociationInput{{From: ObjectIDRef{ID: "1"}, To: []ObjectIDRef{{ID: "2"}}}},
	}); !errors.Is(err, ErrPartialSuccess) {
		t.Fatalf("Associations.BatchArchive 207 = %v, want ErrPartialSuccess", err)
	}
	if labels, _, err := c.Associations.ListLabels(ctx, "contacts", "companies"); err != nil || len(labels) != 1 {
		t.Fatalf("ListLabels: %+v, %v", labels, err)
	}

	// Pipelines & Stages v3
	pipes, _, pErr := c.Pipelines.List(ctx, "deals")
	if pErr != nil || len(pipes) != 1 || string(pipes[0].Extra["extra_pipe"]) != `"ok"` || string(pipes[0].Stages[0].Extra["extra_stage"]) != `"ok"` {
		t.Fatalf("Pipelines.List: %+v, %v", pipes, pErr)
	}
	if b, err := json.Marshal(pipes[0]); err != nil || !strings.Contains(string(b), `"extra_pipe":"ok"`) {
		t.Fatalf("Marshal(Pipeline) lost Extra: %s %v", b, err)
	}
	if b, err := json.Marshal(pipes[0].Stages[0]); err != nil || !strings.Contains(string(b), `"extra_stage":"ok"`) {
		t.Fatalf("Marshal(PipelineStage) lost Extra: %s %v", b, err)
	}
	if _, _, err := c.Pipelines.Create(ctx, "deals", CreatePipelineParams{Label: "New Pipeline", DisplayOrder: 1}); err != nil {
		t.Fatalf("Pipelines.Create: %v", err)
	}
	if _, _, err := c.Pipelines.Get(ctx, "deals", "p1"); err != nil {
		t.Fatalf("Pipelines.Get: %v", err)
	}
	renamed := "Renamed"
	if _, _, err := c.Pipelines.Update(ctx, "deals", "p1", UpdatePipelineParams{
		Label:                               &renamed,
		ValidateReferencesBeforeDelete:      true,
		ValidateDealStageUsagesBeforeDelete: true,
	}); err != nil {
		t.Fatalf("Pipelines.Update: %v", err)
	}
	if _, err := c.Pipelines.Delete(ctx, "deals", "p1", DeletePipelineParams{
		ValidateReferencesBeforeDelete:      true,
		ValidateDealStageUsagesBeforeDelete: true,
	}); err != nil {
		t.Fatalf("Pipelines.Delete: %v", err)
	}
	if stages, _, err := c.Pipelines.ListStages(ctx, "deals", "p1"); err != nil || len(stages) != 1 {
		t.Fatalf("ListStages: %+v, %v", stages, err)
	}
	if _, _, err := c.Pipelines.CreateStage(ctx, "deals", "p1", CreateStageParams{Label: "Stage 2", DisplayOrder: 1}); err != nil {
		t.Fatalf("CreateStage: %v", err)
	}
	if _, _, err := c.Pipelines.UpdateStage(ctx, "deals", "p1", "s2", UpdateStageParams{Label: &renamed}); err != nil {
		t.Fatalf("UpdateStage: %v", err)
	}
	if _, err := c.Pipelines.DeleteStage(ctx, "deals", "p1", "s2", DeleteStageParams{ValidateReferencesBeforeDelete: true}); err != nil {
		t.Fatalf("DeleteStage: %v", err)
	}

	// Owners v3
	var owners []Owner
	for o, err := range c.Owners.All(ctx, OwnerListParams{Email: "owner@example.test", Archived: true, Limit: 10}) {
		if err != nil {
			t.Fatalf("Owners.All: %v", err)
		}
		owners = append(owners, o)
	}
	if len(owners) != 1 || string(owners[0].Extra["extra_owner"]) != `"ok"` {
		t.Fatalf("Owners.All = %+v", owners)
	}
	if b, err := json.Marshal(owners[0]); err != nil || !strings.Contains(string(b), `"extra_owner":"ok"`) {
		t.Fatalf("Marshal(Owner) lost Extra: %s %v", b, err)
	}
	if got, _, err := c.Owners.Get(ctx, "101", OwnerGetParams{IDProperty: "id", Archived: true}); err != nil || got.ID != "101" {
		t.Fatalf("Owners.Get = %+v, %v", got, err)
	}

	// Properties v3
	props, _, prErr := c.Properties.List(ctx, "contacts", PropertyListParams{Archived: true, Properties: "name", DataSensitivity: "non_sensitive", Locale: "en"})
	if prErr != nil || len(props) != 1 || string(props[0].Extra["extra_prop"]) != `"ok"` {
		t.Fatalf("Properties.List: %+v, %v", props, prErr)
	}
	if b, err := json.Marshal(props[0]); err != nil || !strings.Contains(string(b), `"extra_prop":"ok"`) {
		t.Fatalf("Marshal(Property) lost Extra: %s %v", b, err)
	}
	if _, _, err := c.Properties.Create(ctx, "contacts", CreatePropertyParams{Name: "favorite_food", Label: "Favorite Food", Type: "string", FieldType: "text", GroupName: "contactinformation"}); err != nil {
		t.Fatalf("Properties.Create: %v", err)
	}
	if _, _, err := c.Properties.Get(ctx, "contacts", "favorite_food", PropertyGetParams{Archived: true, Properties: "name", DataSensitivity: "non_sensitive", Locale: "en"}); err != nil {
		t.Fatalf("Properties.Get: %v", err)
	}
	if _, _, err := c.Properties.Update(ctx, "contacts", "favorite_food", UpdatePropertyParams{Label: &renamed}); err != nil {
		t.Fatalf("Properties.Update: %v", err)
	}
	if _, err := c.Properties.Delete(ctx, "contacts", "favorite_food"); err != nil {
		t.Fatalf("Properties.Delete: %v", err)
	}
}
