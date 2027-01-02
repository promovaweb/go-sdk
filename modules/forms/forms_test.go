package forms_test

import (
	"bytes"
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/forms"
	"github.com/promovaweb/go-sdk/runtime/events"
)

func testCtx(tenantID, userID string) context.Context {
	ctx := tenant.MustWithTenant(context.Background(), tenantID)
	if userID != "" {
		ctx = identity.WithActor(ctx, identity.Actor{
			ID:       userID,
			Type:     identity.TypeUser,
			TenantID: tenantID,
		})
	}
	return ctx
}

func TestMultiStepFormConditionalShowWhenAndValidation(t *testing.T) {
	t.Parallel()

	ctx := testCtx("acme", "usr_admin")
	svc := forms.NewService(forms.NewMemoryStore())

	form, err := svc.CreateForm(ctx, forms.CreateFormInput{
		Slug:        "diagnostico-lead",
		Title:       "Diagnóstico de Lead Multi-Step",
		Description: "Formulário em 3 etapas com ShowWhen condicional",
		Steps: []forms.FormStep{
			{Step: 1, Title: "Identificação"},
			{Step: 2, Title: "Qualificação"},
			{Step: 3, Title: "Detalhes Técnicos"},
		},
		Fields: []forms.FormField{
			{Key: "name", Label: "Nome", Type: forms.FieldText, Step: 1, Required: true},
			{Key: "email", Label: "E-mail", Type: forms.FieldEmail, Step: 1, Required: true},
			{Key: "phone", Label: "Telefone", Type: forms.FieldPhone, Step: 1, Required: false},
			{
				Key:      "segment",
				Label:    "Segmento",
				Type:     forms.FieldSelect,
				Step:     2,
				Required: true,
				Options:  []string{"saas", "agency", "ecommerce", "other"},
			},
			{
				Key:      "other_segment",
				Label:    "Qual outro segmento?",
				Type:     forms.FieldText,
				Step:     2,
				Required: true,
				ShowWhen: &forms.ShowCondition{
					FieldKey: "segment",
					Operator: forms.OpEq,
					Value:    "other",
				},
			},
			{
				Key:      "channels",
				Label:    "Canais utilizados",
				Type:     forms.FieldMultiSelect,
				Step:     2,
				Required: true,
				Options:  []string{"whatsapp", "email", "instagram"},
			},
			{
				Key:      "whatsapp_volume",
				Label:    "Volume mensal no WhatsApp",
				Type:     forms.FieldNumber,
				Step:     3,
				Required: true,
				ShowWhen: &forms.ShowCondition{
					FieldKey: "channels",
					Operator: forms.OpContains,
					Value:    "whatsapp",
				},
			},
			{
				Key:      "enterprise_budget",
				Label:    "Código de orçamento (ORG-NNN)",
				Type:     forms.FieldText,
				Step:     3,
				Required: true,
				Regex:    `^ORG-[0-9]{3}$`,
				ShowWhen: &forms.ShowCondition{
					FieldKey: "segment",
					Operator: forms.OpIn,
					Value:    "saas, ecommerce",
				},
			},
			{
				Key:      "followup_notes",
				Label:    "Observações de contato telefônico",
				Type:     forms.FieldTextarea,
				Step:     3,
				Required: true,
				ShowWhen: &forms.ShowCondition{
					FieldKey: "phone",
					Operator: forms.OpNotEmpty,
				},
			},
			{
				Key:      "non_agency_goal",
				Label:    "Objetivo principal",
				Type:     forms.FieldText,
				Step:     3,
				Required: false,
				ShowWhen: &forms.ShowCondition{
					FieldKey: "segment",
					Operator: forms.OpNeq,
					Value:    "agency",
				},
			},
			{Key: "launch_date", Label: "Data prevista", Type: forms.FieldDate, Step: 3, Required: false},
			{Key: "accept_terms", Label: "Aceito os termos", Type: forms.FieldCheckbox, Step: 3, Required: true},
			{Key: "campaign_code", Type: forms.FieldHidden, Step: 1},
		},
	})
	if err != nil {
		t.Fatalf("CreateForm: %v", err)
	}
	if form.Status != forms.FormStatusDraft {
		t.Fatalf("expected default draft status, got %s", form.Status)
	}

	// Submitting while draft must return ErrFormClosed.
	if _, err := svc.Submit(ctx, form.ID, forms.SubmitInput{
		Answers: map[string]any{"name": "Ana"},
	}); !errors.Is(err, forms.ErrFormClosed) {
		t.Fatalf("expected ErrFormClosed on draft form, got %v", err)
	}

	form, err = svc.PublishForm(ctx, form.ID)
	if err != nil || form.Status != forms.FormStatusPublished {
		t.Fatalf("PublishForm: status=%s err=%v", form.Status, err)
	}

	// Case 1: segment="agency", channels=["email"], no phone.
	// Hidden required fields (other_segment, whatsapp_volume, enterprise_budget, followup_notes) MUST NOT be required!
	sub1, err := svc.Submit(ctx, form.ID, forms.SubmitInput{
		Answers: map[string]any{
			"name":          "Carlos Mendes",
			"email":         "CARLOS@Example.com",
			"segment":       "agency",
			"channels":      []string{"email"},
			"launch_date":   "2027-05-20",
			"accept_terms":  true,
			"campaign_code": "q1-2027",
			// Even if caller passes hidden field garbage, hidden fields are ignored.
			"other_segment": "ignored",
		},
		UTMSource:   "linkedin",
		UTMMedium:   "cpc",
		UTMCampaign: "diagnostico",
		Referrer:    "https://linkedin.com",
		IP:          "203.0.113.10",
	})
	if err != nil {
		t.Fatalf("Submit agency (hidden fields omitted): %v", err)
	}
	if sub1.Answers["email"] != "carlos@example.com" {
		t.Fatalf("expected normalized lowercase email, got %v", sub1.Answers["email"])
	}
	if _, exists := sub1.Answers["other_segment"]; exists {
		t.Fatalf("hidden field other_segment should not be persisted in answers")
	}

	// Case 2: segment="other" without other_segment -> must fail ErrValidation.
	_, err = svc.Submit(ctx, form.ID, forms.SubmitInput{
		Answers: map[string]any{
			"name":         "Joana",
			"email":        "joana@example.com",
			"segment":      "other",
			"channels":     []string{"email"},
			"accept_terms": true,
		},
	})
	if !errors.Is(err, forms.ErrValidation) {
		t.Fatalf("expected ErrValidation when visible conditional field other_segment is missing, got %v", err)
	}

	// Case 3: segment="saas", channels=["whatsapp"], phone filled -> whatsapp_volume, enterprise_budget (regex), followup_notes become required.
	_, err = svc.Submit(ctx, form.ID, forms.SubmitInput{
		Answers: map[string]any{
			"name":              "Pedro",
			"email":             "pedro@example.com",
			"phone":             "+55 11 98888-7777",
			"segment":           "saas",
			"channels":          []string{"whatsapp"},
			"whatsapp_volume":   5000,
			"enterprise_budget": "INVALID-CODE",
			"followup_notes":    "Ligar à tarde",
			"accept_terms":      true,
		},
	})
	if !errors.Is(err, forms.ErrValidation) {
		t.Fatalf("expected regex ErrValidation on enterprise_budget, got %v", err)
	}

	sub3, err := svc.Submit(ctx, form.ID, forms.SubmitInput{
		Answers: map[string]any{
			"name":              "Pedro",
			"email":             "pedro@example.com",
			"phone":             "+55 11 98888-7777",
			"segment":           "saas",
			"channels":          []string{"whatsapp", "email"},
			"whatsapp_volume":   5000,
			"enterprise_budget": "ORG-420",
			"followup_notes":    "Ligar à tarde",
			"non_agency_goal":   "Escalar atendimento",
			"accept_terms":      true,
		},
	})
	if err != nil {
		t.Fatalf("Submit saas valid: %v", err)
	}
	if sub3.Answers["enterprise_budget"] != "ORG-420" {
		t.Fatalf("unexpected enterprise_budget: %v", sub3.Answers["enterprise_budget"])
	}

	// Invalid email, invalid phone, invalid date, unchecked required checkbox.
	invalidPayloads := []map[string]any{
		{"name": "A", "email": "not-an-email", "segment": "agency", "channels": []string{"email"}, "accept_terms": true},
		{"name": "A", "email": "a@b.com", "phone": "abc", "segment": "agency", "channels": []string{"email"}, "accept_terms": true},
		{"name": "A", "email": "a@b.com", "segment": "agency", "channels": []string{"email"}, "launch_date": "20/05/2027", "accept_terms": true},
		{"name": "A", "email": "a@b.com", "segment": "agency", "channels": []string{"email"}, "accept_terms": false},
		{"name": "A", "email": "a@b.com", "segment": "unknown_opt", "channels": []string{"email"}, "accept_terms": true},
	}
	for idx, ans := range invalidPayloads {
		if _, err := svc.Submit(ctx, form.ID, forms.SubmitInput{Answers: ans}); !errors.Is(err, forms.ErrValidation) {
			t.Fatalf("invalidPayload[%d] expected ErrValidation, got %v", idx, err)
		}
	}
}

func TestHoneypotIdempotencyMaxSubmissionsAndDateWindows(t *testing.T) {
	t.Parallel()

	now := time.Date(2027, 4, 15, 14, 0, 0, 0, time.UTC)
	current := now
	bus := events.NewBus()
	defer bus.Close()

	ctx := testCtx("tenant-guard", "usr_1")
	subCh, err := bus.Subscribe(ctx, forms.TopicSubmissionCreated)
	if err != nil {
		t.Fatalf("Subscribe: %v", err)
	}
	defer subCh.Close()

	svc := forms.NewService(
		forms.NewMemoryStore(),
		forms.WithEventBus(bus),
		forms.WithClock(func() time.Time { return current }),
	)

	opens := now.Add(10 * time.Minute)
	closes := now.Add(2 * time.Hour)

	form, err := svc.CreateForm(ctx, forms.CreateFormInput{
		Slug:           "lista-vip",
		Title:          "Lista VIP",
		Status:         forms.FormStatusPublished,
		MaxSubmissions: 2,
		OpensAt:        &opens,
		ClosesAt:       &closes,
		HoneypotField:  "website_url_trap",
		Fields: []forms.FormField{
			{Key: "email", Label: "E-mail", Type: forms.FieldEmail, Required: true},
		},
	})
	if err != nil {
		t.Fatalf("CreateForm: %v", err)
	}

	// 1. Before OpensAt -> ErrFormClosed.
	if _, err := svc.Submit(ctx, form.ID, forms.SubmitInput{
		Answers: map[string]any{"email": "early@example.com"},
	}); !errors.Is(err, forms.ErrFormClosed) {
		t.Fatalf("expected ErrFormClosed before OpensAt, got %v", err)
	}

	// Advance clock inside active window.
	current = opens.Add(5 * time.Minute)

	// 2. Bot triggers honeypot via Answers[HoneypotField] (even with invalid required email!):
	// Must silently record Status="spam", NOT emit forms.submission.created, and NOT consume MaxSubmissions!
	spamSub, err := svc.Submit(ctx, form.ID, forms.SubmitInput{
		Answers: map[string]any{
			"email":            "broken-bot-email",
			"website_url_trap": "http://spammer.invalid",
		},
		IP: "198.51.100.99",
	})
	if err != nil {
		t.Fatalf("honeypot submission must not fail with error, got %v", err)
	}
	if spamSub.Status != forms.SubmissionStatusSpam {
		t.Fatalf("expected spam status, got %s", spamSub.Status)
	}

	// 3. Valid submission #1 with SubmissionKey.
	s1, err := svc.Submit(ctx, form.ID, forms.SubmitInput{
		SubmissionKey: "idem-key-001",
		Answers:       map[string]any{"email": "lead1@example.com"},
	})
	if err != nil || s1.Status != forms.SubmissionStatusSubmitted {
		t.Fatalf("Submit #1 failed: sub=%+v err=%v", s1, err)
	}

	// 4. Duplicate SubmissionKey returns existing submission + ErrDuplicateSubmission.
	dup, err := svc.Submit(ctx, form.ID, forms.SubmitInput{
		SubmissionKey: "idem-key-001",
		Answers:       map[string]any{"email": "lead1@example.com"},
	})
	if !errors.Is(err, forms.ErrDuplicateSubmission) || dup.ID != s1.ID {
		t.Fatalf("expected ErrDuplicateSubmission with original ID %s, got id=%s err=%v", s1.ID, dup.ID, err)
	}

	// 5. Valid submission #2 reaches MaxSubmissions=2.
	s2, err := svc.Submit(ctx, form.ID, forms.SubmitInput{
		SubmissionKey: "idem-key-002",
		Answers:       map[string]any{"email": "lead2@example.com"},
	})
	if err != nil || s2.Status != forms.SubmissionStatusSubmitted {
		t.Fatalf("Submit #2 failed: sub=%+v err=%v", s2, err)
	}

	// 6. Third valid submission exceeds MaxSubmissions -> ErrMaxSubmissionsReached.
	if _, err := svc.Submit(ctx, form.ID, forms.SubmitInput{
		Answers: map[string]any{"email": "lead3@example.com"},
	}); !errors.Is(err, forms.ErrMaxSubmissionsReached) {
		t.Fatalf("expected ErrMaxSubmissionsReached, got %v", err)
	}

	// Verify only 2 events were published (spam did not emit).
	received := 0
	for i := 0; i < 2; i++ {
		select {
		case ev := <-subCh.Events():
			if ev.Topic != forms.TopicSubmissionCreated {
				t.Fatalf("unexpected topic: %s", ev.Topic)
			}
			var decoded forms.Submission
			if err := json.Unmarshal(ev.Payload, &decoded); err != nil {
				t.Fatalf("unmarshal event payload: %v", err)
			}
			if decoded.Status == forms.SubmissionStatusSpam {
				t.Fatal("spam submission should never be emitted to runtime/events")
			}
			received++
		case <-time.After(time.Second):
			t.Fatal("timed out waiting for submission event")
		}
	}
	select {
	case extra := <-subCh.Events():
		t.Fatalf("unexpected 3rd event: %+v", extra)
	default:
	}
	if received != 2 {
		t.Fatalf("expected 2 events, got %d", received)
	}

	// 7. After ClosesAt -> ErrFormClosed.
	current = closes.Add(time.Minute)
	if _, err := svc.Submit(ctx, form.ID, forms.SubmitInput{
		Answers: map[string]any{"email": "late@example.com"},
	}); !errors.Is(err, forms.ErrFormClosed) {
		t.Fatalf("expected ErrFormClosed after ClosesAt, got %v", err)
	}

	// 8. CloseForm explicitly and check GetFormBySlug / ListSubmissions filtering.
	closedForm, err := svc.CloseForm(ctx, form.ID)
	if err != nil || closedForm.Status != forms.FormStatusClosed {
		t.Fatalf("CloseForm: %+v err=%v", closedForm, err)
	}
	bySlug, err := svc.GetFormBySlug(ctx, "lista-vip")
	if err != nil || bySlug.ID != form.ID {
		t.Fatalf("GetFormBySlug: %+v err=%v", bySlug, err)
	}

	nonSpam, err := svc.ListSubmissions(ctx, form.ID, forms.ListSubmissionsFilter{})
	if err != nil || len(nonSpam) != 2 {
		t.Fatalf("expected 2 non-spam submissions, got %d err=%v", len(nonSpam), err)
	}
	withSpam, err := svc.ListSubmissions(ctx, form.ID, forms.ListSubmissionsFilter{IncludeSpam: true})
	if err != nil || len(withSpam) != 3 {
		t.Fatalf("expected 3 total submissions with spam, got %d err=%v", len(withSpam), err)
	}
}

func TestNPSQuizScoringAttachmentsAndCSVExportFormulaSanitization(t *testing.T) {
	t.Parallel()

	ctx := testCtx("tenant-nps", "usr_analyst")
	var hooked []string

	uploader := forms.AttachmentUploaderFunc(func(_ context.Context, tenantID, formID string, file forms.AttachmentUpload) (forms.UploadedAttachment, error) {
		data, err := io.ReadAll(file.Reader)
		if err != nil {
			return forms.UploadedAttachment{}, err
		}
		return forms.UploadedAttachment{
			FieldKey:    file.FieldKey,
			Filename:    file.Filename,
			ContentType: file.ContentType,
			Size:        int64(len(data)),
			URL:         fmt.Sprintf("https://cdn.example.com/%s/%s/%s", tenantID, formID, file.Filename),
		}, nil
	})

	svc := forms.NewService(
		forms.NewMemoryStore(),
		forms.WithAttachmentUploader(uploader),
		forms.WithOnSubmission(func(_ context.Context, _ forms.Form, sub forms.Submission) {
			hooked = append(hooked, sub.ID)
		}),
	)

	form, err := svc.CreateForm(ctx, forms.CreateFormInput{
		Slug:          "pesquisa-nps-quiz",
		Title:         "Pesquisa NPS + Maturidade",
		Status:        forms.FormStatusPublished,
		HoneypotField: "hp_trap",
		Fields: []forms.FormField{
			{Key: "respondent", Label: "Respondente", Type: forms.FieldText, Required: true},
			{Key: "nps", Label: "De 0 a 10, quanto recomendaria?", Type: forms.FieldNPS10, Required: true},
			{Key: "csat", Label: "Satisfação com suporte (1..5)", Type: forms.FieldRating5, Required: true},
			{
				Key:      "maturity",
				Label:    "Nível de automação",
				Type:     forms.FieldSelect,
				Required: true,
				Options:  []string{"manual", "parcial", "total"},
				ScoreMap: map[string]int64{
					"manual":  10,
					"parcial": 25,
					"total":   50,
				},
			},
			{
				Key:      "stack",
				Label:    "Ferramentas atuais",
				Type:     forms.FieldMultiSelect,
				Required: false,
				Options:  []string{"crm", "whatsapp", "bi"},
				ScoreMap: map[string]int64{
					"crm":      15,
					"whatsapp": 20,
					"bi":       15,
				},
			},
			{Key: "evidence", Label: "Anexo opcional", Type: forms.FieldFile, Required: false},
		},
	})
	if err != nil {
		t.Fatalf("CreateForm: %v", err)
	}

	// 4 non-spam responses:
	// 1) NPS 10 (Promoter), CSAT 5, maturity=total (50) + stack=[crm,whatsapp] (35) => score 85
	// 2) NPS 9  (Promoter), CSAT 4, maturity=parcial (25) + stack=[crm] (15)        => score 40
	// 3) NPS 8  (Passive),  CSAT 4, maturity=parcial (25)                           => score 25
	// 4) NPS 4  (Detractor),CSAT 3, maturity=manual (10), malicious formula name    => score 10
	// Plus 1 spam submission that must be excluded from NPS/averages/CSV!
	responses := []forms.SubmitInput{
		{
			Answers: map[string]any{
				"respondent": "Alice",
				"nps":        10,
				"csat":       5,
				"maturity":   "total",
				"stack":      []string{"crm", "whatsapp"},
			},
			Files: []forms.AttachmentUpload{{
				FieldKey:    "evidence",
				Filename:    "relatorio.pdf",
				ContentType: "application/pdf",
				Reader:      strings.NewReader("PDF-DATA"),
			}},
			UTMSource: "email",
		},
		{
			Answers: map[string]any{
				"respondent": "Bruno",
				"nps":        9,
				"csat":       4,
				"maturity":   "parcial",
				"stack":      []string{"crm"},
			},
			UTMSource: "whatsapp",
		},
		{
			Answers: map[string]any{
				"respondent": "Carla",
				"nps":        8,
				"csat":       4,
				"maturity":   "parcial",
			},
		},
		{
			Answers: map[string]any{
				"respondent": "=CMD|' /C calc'!A0",
				"nps":        4,
				"csat":       3,
				"maturity":   "manual",
			},
		},
		{
			HoneypotValue: "i-am-a-bot",
			Answers: map[string]any{
				"respondent": "SpamBot",
				"nps":        0,
				"csat":       1,
				"maturity":   "manual",
			},
		},
	}

	for i, in := range responses {
		sub, err := svc.Submit(ctx, form.ID, in)
		if err != nil {
			t.Fatalf("Submit[%d]: %v", i, err)
		}
		if i == 0 && (sub.TotalScore != 85 || len(sub.Attachments) != 1) {
			t.Fatalf("Submit[0] expected score=85 and 1 attachment, got score=%d att=%+v", sub.TotalScore, sub.Attachments)
		}
	}

	if len(hooked) != 4 {
		t.Fatalf("expected 4 post-submission hook invocations (excluding spam), got %d", len(hooked))
	}

	analytics, err := svc.GetFormAnalytics(ctx, form.ID)
	if err != nil {
		t.Fatalf("GetFormAnalytics: %v", err)
	}
	// Official NPS: ((2 promoters - 1 detractor) * 100) / 4 = 25
	if analytics.TotalSubmissions != 4 || analytics.SpamSubmissions != 1 {
		t.Fatalf("unexpected totals: %+v", analytics)
	}
	if analytics.NPSScore == nil || *analytics.NPSScore != 25 {
		t.Fatalf("expected NPSScore=25, got %v", analytics.NPSScore)
	}
	if analytics.NPSPromoters != 2 || analytics.NPSPassives != 1 || analytics.NPSDetractors != 1 {
		t.Fatalf("unexpected NPS breakdown: %+v", analytics)
	}
	// AvgRating = (5+4+4+3)/4 = 4.0; AvgScore = (85+40+25+10)/4 = 40.0
	if analytics.AvgRating != 4.0 || analytics.AvgScore != 40.0 {
		t.Fatalf("expected AvgRating=4.0 and AvgScore=40.0, got rating=%v score=%v", analytics.AvgRating, analytics.AvgScore)
	}
	if analytics.OptionCounts["maturity"]["parcial"] != 2 || analytics.OptionCounts["stack"]["crm"] != 2 {
		t.Fatalf("unexpected OptionCounts: %+v", analytics.OptionCounts)
	}

	// CSV Export with formula injection protection via infra/csv.
	var csvBuf bytes.Buffer
	if err := svc.ExportSubmissionsCSV(ctx, form.ID, &csvBuf); err != nil {
		t.Fatalf("ExportSubmissionsCSV: %v", err)
	}
	csvText := csvBuf.String()
	if !strings.Contains(csvText, "id,form_id,submission_key,status,total_score,utm_source,utm_medium,utm_campaign,referrer,ip,created_at,respondent,nps,csat,maturity,stack,evidence") {
		t.Fatalf("unexpected CSV header:\n%s", csvText)
	}
	if !strings.Contains(csvText, "'=CMD|' /C calc'!A0") {
		t.Fatalf("expected formula injection cell to be sanitized with leading apostrophe:\n%s", csvText)
	}
	if strings.Contains(csvText, "SpamBot") {
		t.Fatalf("spam submissions must not be exported to CSV:\n%s", csvText)
	}
}

func TestFailClosedMultiTenantIsolationAndConcurrencyRace(t *testing.T) {
	t.Parallel()

	svc := forms.NewService(forms.NewMemoryStore())
	bg := context.Background()

	// Missing tenant in context must fail-closed everywhere.
	if _, err := svc.CreateForm(bg, forms.CreateFormInput{Slug: "a", Title: "A"}); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("expected ErrMissingTenant on CreateForm, got %v", err)
	}
	if _, err := svc.ListForms(bg, forms.ListFormsFilter{}); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("expected ErrMissingTenant on ListForms, got %v", err)
	}
	if _, err := svc.Submit(bg, "frm_1", forms.SubmitInput{}); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("expected ErrMissingTenant on Submit, got %v", err)
	}
	if _, err := svc.GetFormAnalytics(bg, "frm_1"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("expected ErrMissingTenant on GetFormAnalytics, got %v", err)
	}

	ctxA := testCtx("tenant-a", "usr_a")
	ctxB := testCtx("tenant-b", "usr_b")

	formA, err := svc.CreateForm(ctxA, forms.CreateFormInput{
		Slug:           "cap-concorrente",
		Title:          "Captação Concorrente",
		Status:         forms.FormStatusPublished,
		MaxSubmissions: 10,
		Fields: []forms.FormField{
			{Key: "email", Label: "E-mail", Type: forms.FieldEmail, Required: true},
		},
	})
	if err != nil {
		t.Fatalf("CreateForm tenant A: %v", err)
	}

	// Tenant B cannot access Tenant A's form and can create the same slug independently.
	if _, err := svc.GetForm(ctxB, formA.ID); !errors.Is(err, forms.ErrNotFound) {
		t.Fatalf("tenant B should not see tenant A form, got %v", err)
	}
	if _, err := svc.Submit(ctxB, formA.ID, forms.SubmitInput{
		Answers: map[string]any{"email": "intruder@example.com"},
	}); !errors.Is(err, forms.ErrNotFound) {
		t.Fatalf("tenant B should not submit to tenant A form, got %v", err)
	}
	if _, err := svc.CreateForm(ctxB, forms.CreateFormInput{
		Slug:   "cap-concorrente",
		Title:  "Captação B",
		Status: forms.FormStatusPublished,
	}); err != nil {
		t.Fatalf("tenant B should be allowed identical slug: %v", err)
	}

	// RequireAuth check.
	authForm, err := svc.CreateForm(ctxA, forms.CreateFormInput{
		Slug:        "interno-autenticado",
		Title:       "Formulário Interno",
		Status:      forms.FormStatusPublished,
		RequireAuth: true,
		Fields:      []forms.FormField{{Key: "note", Label: "Nota", Type: forms.FieldText, Required: true}},
	})
	if err != nil {
		t.Fatalf("CreateForm RequireAuth: %v", err)
	}
	anonTenantA := tenant.MustWithTenant(context.Background(), "tenant-a")
	if _, err := svc.Submit(anonTenantA, authForm.ID, forms.SubmitInput{
		Answers: map[string]any{"note": "sem login"},
	}); !errors.Is(err, forms.ErrValidation) {
		t.Fatalf("expected ErrValidation for anonymous caller on RequireAuth form, got %v", err)
	}

	// Concurrent race test: 30 goroutines submitting against MaxSubmissions=10.
	const workers = 30
	var wg sync.WaitGroup
	var mu sync.Mutex
	var accepted, capped int

	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func(idx int) {
			defer wg.Done()
			_, err := svc.Submit(ctxA, formA.ID, forms.SubmitInput{
				SubmissionKey: fmt.Sprintf("key-%d", idx),
				Answers: map[string]any{
					"email": fmt.Sprintf("user%d@example.com", idx),
				},
			})
			mu.Lock()
			defer mu.Unlock()
			if err == nil {
				accepted++
			} else if errors.Is(err, forms.ErrMaxSubmissionsReached) {
				capped++
			} else {
				t.Errorf("unexpected error in race worker %d: %v", idx, err)
			}
		}(i)
	}
	wg.Wait()

	if accepted != 10 || capped != 20 {
		t.Fatalf("expected exact MaxSubmissions=10 enforcement (10 accepted, 20 capped), got accepted=%d capped=%d", accepted, capped)
	}
}

// --- Offline fake database/sql driver (zero CGO) testing '?' and '$1' placeholders ---

type fakeSQLDriver struct {
	mu      sync.Mutex
	queries []string
}

func (d *fakeSQLDriver) Open(string) (driver.Conn, error) {
	return &fakeSQLConn{d: d}, nil
}

type fakeSQLConn struct {
	d *fakeSQLDriver
}

func (c *fakeSQLConn) Prepare(string) (driver.Stmt, error) { return nil, errors.New("not used") }
func (c *fakeSQLConn) Close() error                        { return nil }
func (c *fakeSQLConn) Begin() (driver.Tx, error)           { return nil, errors.New("not used") }

func (c *fakeSQLConn) ExecContext(_ context.Context, query string, _ []driver.NamedValue) (driver.Result, error) {
	c.d.mu.Lock()
	c.d.queries = append(c.d.queries, query)
	c.d.mu.Unlock()
	return driver.RowsAffected(1), nil
}

func (c *fakeSQLConn) QueryContext(_ context.Context, query string, _ []driver.NamedValue) (driver.Rows, error) {
	c.d.mu.Lock()
	c.d.queries = append(c.d.queries, query)
	c.d.mu.Unlock()

	now := time.Date(2027, 1, 2, 12, 0, 0, 0, time.UTC)
	switch {
	case strings.Contains(query, "SELECT COUNT(1) FROM form_submissions"):
		return &fakeSQLRows{
			cols: []string{"cnt"},
			rows: [][]driver.Value{{int64(2)}},
		}, nil
	case strings.Contains(query, "FROM forms"):
		return &fakeSQLRows{
			cols: []string{
				"id", "tenant_id", "slug", "title", "description", "status",
				"steps_json", "fields_json", "max_submissions", "opens_at", "closes_at",
				"require_auth", "honeypot_field", "redirect_url", "thank_you_message",
				"metadata_json", "created_by", "created_at", "updated_at",
			},
			rows: [][]driver.Value{{
				"frm_1", "t1", "nps-2027", "NPS 2027", "Pesquisa", "published",
				`[{"step":1,"title":"Etapa 1"}]`,
				`[{"key":"nps","label":"NPS","type":"nps_10","step":1,"required":true}]`,
				int64(100), nil, nil,
				false, "hp", "https://acme.com/obrigado", "Obrigado!",
				`{"team":"cx"}`, "usr_1", now, now,
			}},
		}, nil
	case strings.Contains(query, "FROM form_submissions"):
		return &fakeSQLRows{
			cols: []string{
				"id", "tenant_id", "form_id", "submission_key", "status",
				"answers_json", "attachments_json", "total_score",
				"utm_source", "utm_medium", "utm_campaign", "referrer", "ip",
				"submitted_by", "created_at",
			},
			rows: [][]driver.Value{{
				"sub_1", "t1", "frm_1", "k1", "submitted",
				`{"nps":10}`, `[]`, int64(50),
				"google", "cpc", "brand", "https://google.com", "192.0.2.1",
				"usr_1", now,
			}},
		}, nil
	default:
		return &fakeSQLRows{cols: []string{"id"}}, nil
	}
}

type fakeSQLRows struct {
	cols []string
	rows [][]driver.Value
	idx  int
}

func (r *fakeSQLRows) Columns() []string { return r.cols }
func (r *fakeSQLRows) Close() error      { return nil }
func (r *fakeSQLRows) Next(dest []driver.Value) error {
	if r.idx >= len(r.rows) {
		return io.EOF
	}
	copy(dest, r.rows[r.idx])
	r.idx++
	return nil
}

func TestMigrationsFSAndSQLStoreBothPlaceholders(t *testing.T) {
	// 1. Verify embedded Migrations() fs.FS
	mfs := forms.Migrations()
	entries, err := fs.ReadDir(mfs, ".")
	if err != nil {
		t.Fatalf("ReadDir migrations: %v", err)
	}
	if len(entries) == 0 || entries[0].Name() != "0001_create_forms_tables.sql" {
		t.Fatalf("unexpected migration entries: %+v", entries)
	}
	rawSQL, err := fs.ReadFile(mfs, "0001_create_forms_tables.sql")
	if err != nil {
		t.Fatalf("ReadFile migration: %v", err)
	}
	ddl := string(rawSQL)
	for _, token := range []string{
		"CREATE TABLE IF NOT EXISTS forms",
		"CREATE TABLE IF NOT EXISTS form_submissions",
		"tenant_id TEXT NOT NULL",
	} {
		if !strings.Contains(ddl, token) {
			t.Fatalf("DDL missing %q", token)
		}
	}

	// 2. Nil DB check
	if _, err := forms.NewSQLStore(nil); !errors.Is(err, forms.ErrNilDB) {
		t.Fatalf("expected ErrNilDB, got %v", err)
	}

	// 3. Validate default '?' placeholders (SQLite/MySQL) and '$1' (PostgreSQL)
	drvQ := &fakeSQLDriver{}
	sql.Register("forms_fake_sqlite", drvQ)
	dbQ, err := sql.Open("forms_fake_sqlite", "")
	if err != nil {
		t.Fatalf("sql.Open sqlite: %v", err)
	}
	defer dbQ.Close()

	drvPG := &fakeSQLDriver{}
	sql.Register("forms_fake_postgres", drvPG)
	dbPG, err := sql.Open("forms_fake_postgres", "")
	if err != nil {
		t.Fatalf("sql.Open postgres: %v", err)
	}
	defer dbPG.Close()

	storeQ, err := forms.NewSQLStore(dbQ)
	if err != nil {
		t.Fatalf("NewSQLStore sqlite: %v", err)
	}
	storePG, err := forms.NewSQLStore(dbPG, forms.WithPostgresPlaceholders())
	if err != nil {
		t.Fatalf("NewSQLStore postgres: %v", err)
	}

	ctx := context.Background()
	now := time.Now().UTC()

	for _, st := range []*forms.SQLStore{storeQ, storePG} {
		sampleForm := forms.Form{
			ID:        "frm_1",
			TenantID:  "t1",
			Slug:      "nps-2027",
			Title:     "NPS 2027",
			Status:    forms.FormStatusPublished,
			Fields:    []forms.FormField{{Key: "nps", Label: "NPS", Type: forms.FieldNPS10, Step: 1, Required: true}},
			CreatedAt: now,
			UpdatedAt: now,
		}
		if err := st.CreateForm(ctx, sampleForm); err != nil {
			t.Fatalf("CreateForm: %v", err)
		}
		if _, err := st.GetForm(ctx, "t1", "frm_1"); err != nil {
			t.Fatalf("GetForm: %v", err)
		}
		if _, err := st.GetFormBySlug(ctx, "t1", "nps-2027"); err != nil {
			t.Fatalf("GetFormBySlug: %v", err)
		}
		if err := st.UpdateForm(ctx, sampleForm); err != nil {
			t.Fatalf("UpdateForm: %v", err)
		}
		if _, err := st.ListForms(ctx, "t1", forms.ListFormsFilter{Status: forms.FormStatusPublished, Query: "nps"}); err != nil {
			t.Fatalf("ListForms: %v", err)
		}

		sampleSub := forms.Submission{
			ID:            "sub_1",
			TenantID:      "t1",
			FormID:        "frm_1",
			SubmissionKey: "k1",
			Status:        forms.SubmissionStatusSubmitted,
			Answers:       map[string]any{"nps": int64(10)},
			TotalScore:    50,
			CreatedAt:     now,
		}
		if err := st.CreateSubmission(ctx, sampleSub); err != nil {
			t.Fatalf("CreateSubmission: %v", err)
		}
		if _, err := st.GetSubmission(ctx, "t1", "sub_1"); err != nil {
			t.Fatalf("GetSubmission: %v", err)
		}
		if _, err := st.GetSubmissionByKey(ctx, "t1", "frm_1", "k1"); err != nil {
			t.Fatalf("GetSubmissionByKey: %v", err)
		}
		if err := st.UpdateSubmissionStatus(ctx, "t1", "sub_1", forms.SubmissionStatusReviewed); err != nil {
			t.Fatalf("UpdateSubmissionStatus: %v", err)
		}
		if _, err := st.ListSubmissions(ctx, "t1", "frm_1", forms.ListSubmissionsFilter{}); err != nil {
			t.Fatalf("ListSubmissions: %v", err)
		}
		cnt, err := st.CountNonSpamSubmissions(ctx, "t1", "frm_1")
		if err != nil || cnt != 2 {
			t.Fatalf("CountNonSpamSubmissions: cnt=%d err=%v", cnt, err)
		}
	}

	drvQ.mu.Lock()
	defer drvQ.mu.Unlock()
	if len(drvQ.queries) == 0 || !strings.Contains(drvQ.queries[0], "?") || strings.Contains(drvQ.queries[0], "$1") {
		t.Fatalf("expected '?' placeholders in default SQLStore, got: %s", drvQ.queries[0])
	}

	drvPG.mu.Lock()
	defer drvPG.mu.Unlock()
	if len(drvPG.queries) == 0 || !strings.Contains(drvPG.queries[0], "$1") || strings.Contains(drvPG.queries[0], "?") {
		t.Fatalf("expected '$1' placeholders in PostgreSQL SQLStore, got: %s", drvPG.queries[0])
	}
}
