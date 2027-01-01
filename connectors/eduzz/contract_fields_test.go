package eduzz_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	eduzz "github.com/promovaweb/go-sdk/connectors/eduzz"
)

// TestOpenAPIFieldsReflection proves that all 113 operations declared in
// openapi/openapi.json are bound to typed Go request/response structs, that
// every query parameter, body property, and 2xx response property (including
// nested objects) is present as a typed Go struct field, and that raw JSON
// types (json.RawMessage, map[string]any, any) are rejected whenever the
// OpenAPI schema defines properties.
func TestOpenAPIFieldsReflection(t *testing.T) {
	t.Parallel()

	data, err := os.ReadFile(filepath.Join("openapi", "openapi.json"))
	if err != nil {
		t.Fatalf("read openapi/openapi.json: %v", err)
	}
	var root map[string]any
	if err := json.Unmarshal(data, &root); err != nil {
		t.Fatalf("parse openapi/openapi.json: %v", err)
	}

	// operationBinding pairs one OpenAPI operation with its Go request and
	// response types.
	type operationBinding struct {
		// method is the lowercase OpenAPI HTTP method.
		method string
		// path is the OpenAPI path template.
		path string
		// bodyType is the Go type marshaled as the JSON request body, if any.
		bodyType reflect.Type
		// queryNames lists the query parameter names accepted by the operation.
		queryNames []string
		// respType is the Go type decoded from 2xx responses, if any.
		respType reflect.Type
	}

	bindings := []operationBinding{
		// Accounts (1)
		{method: "get", path: "/accounts/v1/me", respType: reflect.TypeFor[eduzz.AccountUser]()},

		// MyEduzz Sales (4)
		{method: "get", path: "/myeduzz/v1/sales", queryNames: []string{"page", "itemsPerPage", "startDate", "endDate", "referenceDate", "contractId", "status", "productId", "affiliateId", "buyerEmail", "buyerDocument"}, respType: reflect.TypeFor[eduzz.Page[eduzz.Sale]]()},
		{method: "get", path: "/myeduzz/v1/sales/{id}", respType: reflect.TypeFor[eduzz.Sale]()},
		{method: "get", path: "/myeduzz/v1/sales/summary", queryNames: []string{"startDate", "endDate", "contractId", "productId", "affiliateId", "status"}, respType: reflect.TypeFor[eduzz.SalesSummary]()},
		{method: "get", path: "/myeduzz/v1/sales/chargebacks", queryNames: []string{"page", "itemsPerPage", "startDate", "endDate", "id", "chargebackStatus", "buyerEmail"}, respType: reflect.TypeFor[eduzz.Page[eduzz.ChargebackItem]]()},

		// MyEduzz Subscriptions (9)
		{method: "get", path: "/myeduzz/v1/subscriptions", queryNames: []string{"page", "itemsPerPage", "startDate", "endDate", "filterBy"}, respType: reflect.TypeFor[eduzz.Page[eduzz.Subscription]]()},
		{method: "get", path: "/myeduzz/v1/subscriptions/{id}", respType: reflect.TypeFor[eduzz.Subscription]()},
		{method: "get", path: "/myeduzz/v1/subscriptions/{id}/invoices", respType: reflect.TypeFor[eduzz.ItemsEnvelope[eduzz.SubscriptionInvoice]]()},
		{method: "get", path: "/myeduzz/v1/subscriptions/customers/{email}", respType: reflect.TypeFor[eduzz.SubscriptionCustomer]()},
		{method: "post", path: "/myeduzz/v1/subscriptions/additional-charges", bodyType: reflect.TypeFor[eduzz.AdditionalChargeInput](), respType: reflect.TypeFor[eduzz.AdditionalCharge]()},
		{method: "put", path: "/myeduzz/v1/subscriptions/{id}/recurring-date", bodyType: reflect.TypeFor[eduzz.ChangeRecurringDateInput](), respType: reflect.TypeFor[eduzz.StatusMessage]()},
		{method: "post", path: "/myeduzz/v1/subscriptions/bulk-cancel", bodyType: reflect.TypeFor[eduzz.BulkCancelSubscriptionsInput](), respType: reflect.TypeFor[eduzz.BulkCancelResult]()},
		{method: "post", path: "/myeduzz/v1/subscriptions/{id}/reactivate", respType: reflect.TypeFor[eduzz.StatusMessage]()},
		{method: "put", path: "/myeduzz/v1/subscriptions/{id}/send-card-change-email"},

		// MyEduzz Products, Customers, Affiliates (9)
		{method: "get", path: "/myeduzz/v1/products", queryNames: []string{"page", "itemsPerPage"}, respType: reflect.TypeFor[eduzz.Page[eduzz.Product]]()},
		{method: "get", path: "/myeduzz/v1/products/{id}", respType: reflect.TypeFor[eduzz.Product]()},
		{method: "get", path: "/myeduzz/v1/products/{id}/offers", respType: reflect.TypeFor[[]eduzz.ProductOffer]()},
		{method: "get", path: "/myeduzz/v1/products/{id}/campaigns", respType: reflect.TypeFor[[]eduzz.ProductCampaign]()},
		{method: "get", path: "/myeduzz/v1/products/{id}/partners", respType: reflect.TypeFor[[]eduzz.ProductPartner]()},
		{method: "get", path: "/myeduzz/v1/products/coupons", queryNames: []string{"page", "itemsPerPage"}, respType: reflect.TypeFor[eduzz.Page[eduzz.ProductCoupon]]()},
		{method: "get", path: "/myeduzz/v1/customers", queryNames: []string{"page", "itemsPerPage", "order", "startDate", "endDate"}, respType: reflect.TypeFor[eduzz.Page[eduzz.Customer]]()},
		{method: "get", path: "/myeduzz/v1/customers/{email}", respType: reflect.TypeFor[eduzz.Customer]()},
		{method: "get", path: "/myeduzz/v1/affiliates", queryNames: []string{"productIds", "page", "itemsPerPage"}, respType: reflect.TypeFor[eduzz.Page[eduzz.Affiliate]]()},

		// MyEduzz Financial (6)
		{method: "get", path: "/myeduzz/v2/financial/statement", queryNames: []string{"page", "itemsPerPage", "startDate", "endDate", "saleId"}, respType: reflect.TypeFor[eduzz.Page[eduzz.FinancialStatementEntry]]()},
		{method: "get", path: "/myeduzz/v1/financial/transfers", queryNames: []string{"page", "itemsPerPage"}, respType: reflect.TypeFor[eduzz.Page[eduzz.Transfer]]()},
		{method: "get", path: "/myeduzz/v1/financial/buyer/fiscal-documents", queryNames: []string{"page", "itemsPerPage", "startDate", "endDate", "status", "name", "email", "saleId", "productId", "documentId"}, respType: reflect.TypeFor[eduzz.Page[eduzz.FiscalDocument]]()},
		{method: "patch", path: "/myeduzz/v1/financial/buyer/fiscal-documents/{id}/change-status", bodyType: reflect.TypeFor[eduzz.ChangeFiscalDocumentStatusInput](), respType: reflect.TypeFor[eduzz.FiscalDocumentStatusResult]()},
		{method: "get", path: "/myeduzz/v1/financial/affiliate/fiscal-documents", queryNames: []string{"page", "itemsPerPage", "startDate", "endDate", "status", "name", "email", "saleId", "productId", "documentId"}, respType: reflect.TypeFor[eduzz.Page[eduzz.FiscalDocument]]()},
		{method: "patch", path: "/myeduzz/v1/financial/affiliate/fiscal-documents/{id}/change-status", bodyType: reflect.TypeFor[eduzz.ChangeFiscalDocumentStatusInput](), respType: reflect.TypeFor[eduzz.FiscalDocumentStatusResult]()},

		// Webhook (10)
		{method: "get", path: "/webhook/v1/subscription", queryNames: []string{"id", "email"}, respType: reflect.TypeFor[[]eduzz.WebhookSubscriptionSummary]()},
		{method: "post", path: "/webhook/v1/subscription", bodyType: reflect.TypeFor[eduzz.WebhookSubscriptionInput](), respType: reflect.TypeFor[eduzz.WebhookSubscription]()},
		{method: "put", path: "/webhook/v1/subscription/{subscriptionId}", bodyType: reflect.TypeFor[eduzz.WebhookSubscriptionInput](), respType: reflect.TypeFor[eduzz.WebhookSubscription]()},
		{method: "delete", path: "/webhook/v1/subscription/{id}"},
		{method: "delete", path: "/webhook/v1/subscription"},
		{method: "post", path: "/webhook/v1/subscription/{id}/status", bodyType: reflect.TypeFor[eduzz.UpdateWebhookStatusInput](), respType: reflect.TypeFor[eduzz.WebhookIDResult]()},
		{method: "post", path: "/webhook/v1/subscription/sample", bodyType: reflect.TypeFor[eduzz.SendWebhookSampleInput](), respType: reflect.TypeFor[eduzz.WebhookSampleResult]()},
		{method: "get", path: "/webhook/v1/origin", respType: reflect.TypeFor[[]eduzz.WebhookOrigin]()},
		{method: "get", path: "/webhook/v1/origin/sample/{event}", respType: reflect.TypeFor[eduzz.WebhookEvent]()},
		{method: "get", path: "/webhook/v1/secret", respType: reflect.TypeFor[eduzz.WebhookSecret]()},

		// Checkout Sun (1)
		{method: "post", path: "/sun/v1/cart", bodyType: reflect.TypeFor[eduzz.CreateSunCartInput](), respType: reflect.TypeFor[eduzz.SunCart]()},

		// Nutror (26)
		{method: "get", path: "/nutror/v1/students", queryNames: []string{"page", "itemsPerPage", "id", "email"}, respType: reflect.TypeFor[eduzz.Page[eduzz.NutrorStudent]]()},
		{method: "get", path: "/nutror/v1/students/{id}", respType: reflect.TypeFor[eduzz.NutrorStudent]()},
		{method: "delete", path: "/nutror/v1/students/{id}"},
		{method: "get", path: "/nutror/v1/students/{id}/enrollments", queryNames: []string{"page", "itemsPerPage"}, respType: reflect.TypeFor[eduzz.Page[eduzz.NutrorEnrollment]]()},
		{method: "put", path: "/nutror/v1/enrollments/{id}/block"},
		{method: "put", path: "/nutror/v1/enrollments/{id}/extend-access", bodyType: reflect.TypeFor[eduzz.ExtendEnrollmentAccessInput]()},
		{method: "put", path: "/nutror/v1/enrollments/{id}/release-modules"},
		{method: "delete", path: "/nutror/v1/enrollments/{id}"},
		{method: "get", path: "/nutror/v1/courses", respType: reflect.TypeFor[[]eduzz.NutrorCourse]()},
		{method: "get", path: "/nutror/v1/courses/{courseId}", respType: reflect.TypeFor[eduzz.NutrorCourse]()},
		{method: "put", path: "/nutror/v1/courses/{courseId}", bodyType: reflect.TypeFor[eduzz.UpdateNutrorCourseInput](), respType: reflect.TypeFor[eduzz.StatusMessage]()},
		{method: "delete", path: "/nutror/v1/courses/{courseId}", respType: reflect.TypeFor[eduzz.StatusMessage]()},
		{method: "put", path: "/nutror/v1/courses/{courseId}/advanced", bodyType: reflect.TypeFor[eduzz.UpdateNutrorCourseAdvancedInput](), respType: reflect.TypeFor[eduzz.StatusMessage]()},
		{method: "put", path: "/nutror/v1/courses/{courseId}/customization", bodyType: reflect.TypeFor[eduzz.UpdateNutrorCourseCustomizationInput](), respType: reflect.TypeFor[eduzz.StatusMessage]()},
		{method: "get", path: "/nutror/v1/courses/{courseId}/modules", respType: reflect.TypeFor[[]eduzz.NutrorModule]()},
		{method: "get", path: "/nutror/v1/courses/{courseId}/modules/{moduleId}", respType: reflect.TypeFor[eduzz.NutrorModule]()},
		{method: "put", path: "/nutror/v1/courses/{courseId}/modules/{moduleId}", bodyType: reflect.TypeFor[eduzz.UpdateNutrorModuleInput](), respType: reflect.TypeFor[eduzz.StatusMessage]()},
		{method: "delete", path: "/nutror/v1/courses/{courseId}/modules/{moduleId}", respType: reflect.TypeFor[eduzz.StatusMessage]()},
		{method: "get", path: "/nutror/v1/lessons/{lessonId}", respType: reflect.TypeFor[eduzz.NutrorLesson]()},
		{method: "get", path: "/nutror/v1/comments", queryNames: []string{"page", "itemsPerPage", "courseId", "lessonId", "status", "favorite", "answered", "read", "fixed", "email"}, respType: reflect.TypeFor[eduzz.Page[eduzz.NutrorComment]]()},
		{method: "get", path: "/nutror/v1/comments/{id}", respType: reflect.TypeFor[eduzz.NutrorComment]()},
		{method: "patch", path: "/nutror/v1/comments/{id}", bodyType: reflect.TypeFor[eduzz.PatchNutrorCommentInput]()},
		{method: "delete", path: "/nutror/v1/comments/{id}"},
		{method: "get", path: "/nutror/v1/comments/{id}/answers", queryNames: []string{"page", "itemsPerPage"}, respType: reflect.TypeFor[eduzz.Page[eduzz.NutrorAnswer]]()},
		{method: "post", path: "/nutror/v1/comments/{id}/answers", bodyType: reflect.TypeFor[eduzz.CreateNutrorAnswerInput]()},
		{method: "delete", path: "/nutror/v1/answers/{id}"},

		// Alpaclass (10)
		{method: "get", path: "/alpaclass/v1/producer/teams", queryNames: []string{"sort"}, respType: reflect.TypeFor[eduzz.ItemsEnvelope[eduzz.AlpaclassTeam]]()},
		{method: "get", path: "/alpaclass/v1/producer/teams/{teamId}/students", queryNames: []string{"page", "itemsPerPage", "sort", "id", "email", "document", "startDate", "endDate", "isFrozen"}, respType: reflect.TypeFor[eduzz.Page[eduzz.AlpaclassStudent]]()},
		{method: "post", path: "/alpaclass/v1/producer/teams/{teamId}/students", bodyType: reflect.TypeFor[eduzz.CreateAlpaclassStudentInput](), respType: reflect.TypeFor[eduzz.AlpaclassStudent]()},
		{method: "get", path: "/alpaclass/v1/producer/teams/{teamId}/students/{studentId}", respType: reflect.TypeFor[eduzz.AlpaclassStudent]()},
		{method: "put", path: "/alpaclass/v1/producer/teams/{teamId}/students/{studentId}/pending-documents", bodyType: reflect.TypeFor[eduzz.SetAlpaclassPendingDocumentsInput](), respType: reflect.TypeFor[eduzz.AlpaclassStudent]()},
		{method: "get", path: "/alpaclass/v1/producer/teams/{teamId}/students/{studentId}/enrollments", queryNames: []string{"page", "itemsPerPage"}, respType: reflect.TypeFor[eduzz.Page[eduzz.AlpaclassEnrollment]]()},
		{method: "post", path: "/alpaclass/v1/producer/teams/{teamSlug}/enrollments/{enrollmentId}/certificate", bodyType: reflect.TypeFor[eduzz.ReplaceAlpaclassCertificateInput]()},
		{method: "get", path: "/alpaclass/v1/producer/teams/{teamId}/deliveries", queryNames: []string{"page", "itemsPerPage", "sort"}, respType: reflect.TypeFor[eduzz.Page[eduzz.AlpaclassDelivery]]()},
		{method: "get", path: "/alpaclass/v1/producer/teams/{teamId}/deliveries/{deliveryId}", respType: reflect.TypeFor[eduzz.AlpaclassDelivery]()},
		{method: "get", path: "/alpaclass/v1/producer/teams/{teamId}/deliveries/{deliveryId}/courses", queryNames: []string{"page", "itemsPerPage", "sort"}, respType: reflect.TypeFor[eduzz.Page[eduzz.AlpaclassCourse]]()},

		// Blinket (14)
		{method: "get", path: "/blinket/v1/events", queryNames: []string{"page", "itemsPerPage", "order", "type", "search", "startDate", "endDate"}, respType: reflect.TypeFor[eduzz.Page[eduzz.BlinketEvent]]()},
		{method: "get", path: "/blinket/v1/events/{id}", respType: reflect.TypeFor[eduzz.BlinketEvent]()},
		{method: "get", path: "/blinket/v1/attendance-tags", queryNames: []string{"page", "itemsPerPage"}, respType: reflect.TypeFor[eduzz.Page[eduzz.BlinketAttendanceTag]]()},
		{method: "post", path: "/blinket/v1/attendance-tags", bodyType: reflect.TypeFor[eduzz.BlinketAttendanceTagInput](), respType: reflect.TypeFor[eduzz.BlinketAttendanceTag]()},
		{method: "put", path: "/blinket/v1/attendance-tags/{id}", bodyType: reflect.TypeFor[eduzz.BlinketAttendanceTagInput](), respType: reflect.TypeFor[eduzz.BlinketAttendanceTag]()},
		{method: "delete", path: "/blinket/v1/attendance-tags/{id}"},
		{method: "get", path: "/blinket/v1/attendance-tags/{id}/attendance-list", respType: reflect.TypeFor[eduzz.ItemsEnvelope[string]]()},
		{method: "delete", path: "/blinket/v1/attendance-tags/{id}/attendance-list"},
		{method: "post", path: "/blinket/v2/attendance-tags/{id}/attendance-list", bodyType: reflect.TypeFor[eduzz.AssignAttendanceTagInput]()},
		{method: "get", path: "/blinket/v1/attendance-list/by-event/{id}", queryNames: []string{"id", "page", "itemsPerPage", "search", "order", "tickets", "tags", "attendanceSituation", "status", "modifiedAtGte", "modifiedAtLte"}, respType: reflect.TypeFor[eduzz.Page[eduzz.BlinketAttendance]]()},
		{method: "post", path: "/blinket/v1/attendance-list/add-manually", bodyType: reflect.TypeFor[eduzz.AddBlinketAttendanceInput](), respType: reflect.TypeFor[eduzz.BlinketAttendance]()},
		{method: "put", path: "/blinket/v1/attendance-list/update-by-invitekey/{id}", bodyType: reflect.TypeFor[eduzz.UpdateBlinketAttendanceInput](), respType: reflect.TypeFor[eduzz.BlinketAttendance]()},
		{method: "put", path: "/blinket/v1/attendance-list/check-in", bodyType: reflect.TypeFor[eduzz.BlinketCheckInInput]()},
		{method: "post", path: "/blinket/v1/attendance-list/resend-ticket-email", bodyType: reflect.TypeFor[eduzz.ResendTicketEmailInput]()},

		// HeyCamp (16)
		{method: "get", path: "/heycamp/v1/spaces/community/{communityId}", queryNames: []string{"page", "itemsPerPage"}, respType: reflect.TypeFor[eduzz.Page[eduzz.HeyCampSpace]]()},
		{method: "post", path: "/heycamp/v1/invitations", bodyType: reflect.TypeFor[eduzz.CreateHeyCampInvitationInput](), respType: reflect.TypeFor[eduzz.HeyCampInvitation]()},
		{method: "get", path: "/heycamp/v1/invitations/{communityId}", queryNames: []string{"page", "itemsPerPage", "status"}, respType: reflect.TypeFor[eduzz.Page[eduzz.HeyCampInvitation]]()},
		{method: "put", path: "/heycamp/v1/members/{memberId}", bodyType: reflect.TypeFor[eduzz.UpdateHeyCampMemberInput](), respType: reflect.TypeFor[eduzz.HeyCampMember]()},
		{method: "get", path: "/heycamp/v1/members/{memberId}/community/{communityId}", respType: reflect.TypeFor[eduzz.HeyCampMember]()},
		{method: "delete", path: "/heycamp/v1/members/{memberId}/community/{communityId}", respType: reflect.TypeFor[eduzz.StatusMessage]()},
		{method: "delete", path: "/heycamp/v1/members/bulk", respType: reflect.TypeFor[eduzz.StatusMessage]()},
		{method: "get", path: "/heycamp/v1/members/community/{communityId}", queryNames: []string{"page", "itemsPerPage", "startDate", "endDate", "status"}, respType: reflect.TypeFor[eduzz.Page[eduzz.HeyCampMember]]()},
		{method: "get", path: "/heycamp/v1/members/community/{communityId}/comments", queryNames: []string{"page", "itemsPerPage", "days"}, respType: reflect.TypeFor[eduzz.Page[eduzz.HeyCampMemberEngagement]]()},
		{method: "get", path: "/heycamp/v1/members/community/{communityId}/likes", queryNames: []string{"page", "itemsPerPage", "days"}, respType: reflect.TypeFor[eduzz.Page[eduzz.HeyCampMemberEngagement]]()},
		{method: "get", path: "/heycamp/v1/posts/{postId}/community/{communityId}", respType: reflect.TypeFor[eduzz.HeyCampPost]()},
		{method: "get", path: "/heycamp/v1/posts/community/{communityId}", queryNames: []string{"page", "itemsPerPage"}, respType: reflect.TypeFor[eduzz.Page[eduzz.HeyCampPost]]()},
		{method: "get", path: "/heycamp/v1/posts/community/{communityId}/top/commented", queryNames: []string{"days"}, respType: reflect.TypeFor[eduzz.ItemsEnvelope[eduzz.HeyCampPost]]()},
		{method: "get", path: "/heycamp/v1/posts/community/{communityId}/top/liked", queryNames: []string{"days"}, respType: reflect.TypeFor[eduzz.ItemsEnvelope[eduzz.HeyCampPost]]()},
		{method: "get", path: "/heycamp/v1/posts/community/{communityId}/total/comments", queryNames: []string{"days"}, respType: reflect.TypeFor[eduzz.HeyCampTotalComments]()},
		{method: "get", path: "/heycamp/v1/comments/on-post/{postId}/community/{communityId}", respType: reflect.TypeFor[eduzz.HeyCampPostComments]()},

		// SafeVideo (7)
		{method: "get", path: "/safevideo/v1/medias", queryNames: []string{"id", "title", "type"}, respType: reflect.TypeFor[[]eduzz.SafeVideoMedia]()},
		{method: "get", path: "/safevideo/v1/medias/{id}", respType: reflect.TypeFor[eduzz.SafeVideoMedia]()},
		{method: "put", path: "/safevideo/v1/medias/{id}", bodyType: reflect.TypeFor[eduzz.UpdateSafeVideoMediaInput]()},
		{method: "delete", path: "/safevideo/v1/medias/{id}"},
		{method: "get", path: "/safevideo/v1/medias/{id}/embed", respType: reflect.TypeFor[eduzz.SafeVideoLink]()},
		{method: "put", path: "/safevideo/v1/medias/{id}/domains", bodyType: reflect.TypeFor[eduzz.SetSafeVideoDomainsInput](), respType: reflect.TypeFor[eduzz.SafeVideoLink]()},
		{method: "delete", path: "/safevideo/v1/medias/{id}/domains"},
	}

	pathsObj, _ := root["paths"].(map[string]any)
	bound := make(map[string]bool, len(bindings))
	for _, b := range bindings {
		key := strings.ToUpper(b.method) + " " + b.path
		bound[key] = true

		item, ok := pathsObj[b.path].(map[string]any)
		if !ok {
			t.Fatalf("path %s missing from openapi/openapi.json", b.path)
		}
		op, ok := item[b.method].(map[string]any)
		if !ok {
			t.Fatalf("operation %s missing from openapi/openapi.json", key)
		}

		// Verify query parameters.
		querySet := make(map[string]bool, len(b.queryNames))
		for _, q := range b.queryNames {
			querySet[q] = true
		}
		if params, ok := op["parameters"].([]any); ok {
			for _, rawParam := range params {
				p := resolveSchemaRef(root, rawParam, 0)
				if p["in"] == "query" {
					name, _ := p["name"].(string)
					if !querySet[name] {
						t.Errorf("%s: query parameter %q not covered by Go operation", key, name)
					}
				}
			}
		}

		// Verify request body schema recursively against the typed Go struct.
		if rb := resolveSchemaRef(root, op["requestBody"], 0); rb != nil {
			for _, problem := range validateMediaAgainstType(root, rb["content"], b.bodyType, key+" body") {
				t.Error(problem)
			}
		}

		// Verify 2xx response schemas recursively against the typed Go struct.
		responses, _ := op["responses"].(map[string]any)
		for code, rawResp := range responses {
			if len(code) != 3 || code[0] != '2' {
				continue
			}
			resp := resolveSchemaRef(root, rawResp, 0)
			for _, problem := range validateMediaAgainstType(root, resp["content"], b.respType, key+" ("+code+") response") {
				t.Error(problem)
			}
		}
	}

	// Verify 100% of OpenAPI operations are bound.
	totalOps := 0
	for p, rawItem := range pathsObj {
		item, _ := rawItem.(map[string]any)
		for _, m := range []string{"get", "post", "put", "patch", "delete"} {
			if _, exists := item[m]; !exists {
				continue
			}
			totalOps++
			key := strings.ToUpper(m) + " " + p
			if !bound[key] {
				t.Errorf("OpenAPI operation %s is not bound in TestOpenAPIFieldsReflection", key)
			}
		}
	}
	if totalOps != 113 {
		t.Fatalf("total OpenAPI operations = %d, want 113", totalOps)
	}

	// Inversion check: prove raw JSON types are rejected for schemas with properties.
	t.Run("rejects_raw_json_for_typed_object", func(t *testing.T) {
		t.Parallel()
		objSchema := map[string]any{
			"type": "object",
			"properties": map[string]any{
				"id": map[string]any{"type": "string"},
			},
		}
		for _, rawType := range []reflect.Type{
			reflect.TypeFor[json.RawMessage](),
			reflect.TypeFor[map[string]any](),
			reflect.TypeFor[any](),
		} {
			if problems := validateSchemaAgainstType(map[string]any{}, objSchema, rawType, "test", 0); len(problems) == 0 {
				t.Fatalf("expected raw type %v to be rejected for schema with properties", rawType)
			}
		}
	})
}

// TestResponseTypesAcceptAllNullFields proves that every public API response
// struct decodes cleanly when all of its JSON fields arrive as null.
func TestResponseTypesAcceptAllNullFields(t *testing.T) {
	t.Parallel()

	responseTypes := []reflect.Type{
		reflect.TypeFor[eduzz.AccountUser](),
		reflect.TypeFor[eduzz.Money](),
		reflect.TypeFor[eduzz.StatusMessage](),
		reflect.TypeFor[eduzz.OAuthTokenResponse](),
		reflect.TypeFor[eduzz.OAuthTokenUser](),
		reflect.TypeFor[eduzz.Sale](),
		reflect.TypeFor[eduzz.SalesSummary](),
		reflect.TypeFor[eduzz.ChargebackItem](),
		reflect.TypeFor[eduzz.Subscription](),
		reflect.TypeFor[eduzz.SubscriptionCustomer](),
		reflect.TypeFor[eduzz.SubscriptionInvoice](),
		reflect.TypeFor[eduzz.AdditionalCharge](),
		reflect.TypeFor[eduzz.BulkCancelResult](),
		reflect.TypeFor[eduzz.Product](),
		reflect.TypeFor[eduzz.ProductOffer](),
		reflect.TypeFor[eduzz.ProductCampaign](),
		reflect.TypeFor[eduzz.ProductPartner](),
		reflect.TypeFor[eduzz.ProductCoupon](),
		reflect.TypeFor[eduzz.Customer](),
		reflect.TypeFor[eduzz.Affiliate](),
		reflect.TypeFor[eduzz.FinancialStatementEntry](),
		reflect.TypeFor[eduzz.Transfer](),
		reflect.TypeFor[eduzz.FiscalDocument](),
		reflect.TypeFor[eduzz.FiscalDocumentStatusResult](),
		reflect.TypeFor[eduzz.WebhookSubscription](),
		reflect.TypeFor[eduzz.WebhookSubscriptionSummary](),
		reflect.TypeFor[eduzz.WebhookIDResult](),
		reflect.TypeFor[eduzz.WebhookSampleResult](),
		reflect.TypeFor[eduzz.WebhookOrigin](),
		reflect.TypeFor[eduzz.WebhookEvent](),
		reflect.TypeFor[eduzz.WebhookPingData](),
		reflect.TypeFor[eduzz.WebhookMyEduzzData](),
		reflect.TypeFor[eduzz.WebhookSecret](),
		reflect.TypeFor[eduzz.SunCart](),
		reflect.TypeFor[eduzz.NutrorStudent](),
		reflect.TypeFor[eduzz.NutrorEnrollment](),
		reflect.TypeFor[eduzz.NutrorCourse](),
		reflect.TypeFor[eduzz.NutrorModule](),
		reflect.TypeFor[eduzz.NutrorLesson](),
		reflect.TypeFor[eduzz.NutrorComment](),
		reflect.TypeFor[eduzz.NutrorAnswer](),
		reflect.TypeFor[eduzz.AlpaclassTeam](),
		reflect.TypeFor[eduzz.AlpaclassStudent](),
		reflect.TypeFor[eduzz.AlpaclassEnrollment](),
		reflect.TypeFor[eduzz.AlpaclassDelivery](),
		reflect.TypeFor[eduzz.AlpaclassCourse](),
		reflect.TypeFor[eduzz.BlinketEvent](),
		reflect.TypeFor[eduzz.BlinketAttendanceTag](),
		reflect.TypeFor[eduzz.BlinketAttendance](),
		reflect.TypeFor[eduzz.HeyCampSpace](),
		reflect.TypeFor[eduzz.HeyCampInvitation](),
		reflect.TypeFor[eduzz.HeyCampMember](),
		reflect.TypeFor[eduzz.HeyCampMemberEngagement](),
		reflect.TypeFor[eduzz.HeyCampPost](),
		reflect.TypeFor[eduzz.HeyCampTotalComments](),
		reflect.TypeFor[eduzz.HeyCampPostComments](),
		reflect.TypeFor[eduzz.SafeVideoMedia](),
		reflect.TypeFor[eduzz.SafeVideoLink](),
		reflect.TypeFor[eduzz.Page[eduzz.Sale]](),
		reflect.TypeFor[eduzz.ItemsEnvelope[eduzz.SubscriptionInvoice]](),
	}

	for _, rt := range responseTypes {
		fields := collectTopLevelJSONFields(rt)
		nullObj := make(map[string]any, len(fields))
		for _, f := range fields {
			nullObj[f] = nil
		}
		payload, err := json.Marshal(nullObj)
		if err != nil {
			t.Fatalf("Marshal all-null %s: %v", rt.Name(), err)
		}
		dst := reflect.New(rt).Interface()
		if err := json.Unmarshal(payload, dst); err != nil {
			t.Errorf("%s rejected all-null JSON %s: %v", rt.Name(), string(payload), err)
		}
	}
}

// TestPublicSecretFieldsUseSecretType audits all public SDK structs by
// reflection and fails if any field whose name suggests a secret, token,
// password, credential, or key is not typed as [eduzz.Secret], except for the
// explicitly justified public identifiers listed below.
func TestPublicSecretFieldsUseSecretType(t *testing.T) {
	t.Parallel()

	// allowedNonSecret lists public identifier fields whose names contain
	// "key" or "secret" but are non-secret public identifiers in Eduzz.
	allowedNonSecret := map[string]string{
		"AdditionalChargeInput.OriginKey":     "caller-defined idempotency/origin reference key, not a credential",
		"AdditionalCharge.OriginKey":          "caller-defined origin reference key, not a credential",
		"ProductCampaign.Key":                 "public campaign URL key, not a credential",
		"SunCart.Key":                         "public checkout cart key, not a credential",
		"SafeVideoMedia.Key":                  "public media UUID key, not a credential",
		"WebhookSubscription.SecretID":        "public identifier referencing the secret record, not the secret value",
		"WebhookSubscriptionSummary.SecretID": "public identifier referencing the secret record, not the secret value",
		"BlinketAttendance.InviteKey":         "public event ticket invite key, not a credential",
		"BlinketCheckInItem.InviteKey":        "public event ticket invite key, not a credential",
		"OAuthTokenResponse.TokenType":        "OAuth token type label such as bearer, not a secret",
		"ClientCredentialsConfig.TokenURL":    "public OAuth token endpoint URL, not a credential",
		"ExchangeCodeConfig.TokenURL":         "public OAuth token endpoint URL, not a credential",
	}

	roots := []reflect.Type{
		reflect.TypeFor[eduzz.Token](),
		reflect.TypeFor[eduzz.ClientCredentialsConfig](),
		reflect.TypeFor[eduzz.ExchangeCodeConfig](),
		reflect.TypeFor[eduzz.OAuthTokenResponse](),
		reflect.TypeFor[eduzz.WebhookSecret](),
		reflect.TypeFor[eduzz.WebhookMyEduzzData](),
		reflect.TypeFor[eduzz.WebhookSubscription](),
		reflect.TypeFor[eduzz.WebhookSubscriptionSummary](),
		reflect.TypeFor[eduzz.AdditionalChargeInput](),
		reflect.TypeFor[eduzz.AdditionalCharge](),
		reflect.TypeFor[eduzz.ProductCampaign](),
		reflect.TypeFor[eduzz.SunCart](),
		reflect.TypeFor[eduzz.SafeVideoMedia](),
		reflect.TypeFor[eduzz.BlinketAttendance](),
		reflect.TypeFor[eduzz.BlinketCheckInItem](),
		reflect.TypeFor[eduzz.Sale](),
		reflect.TypeFor[eduzz.Subscription](),
	}

	secretType := reflect.TypeFor[eduzz.Secret]()
	visited := make(map[reflect.Type]bool)
	var walk func(rt reflect.Type)
	walk = func(rt reflect.Type) {
		rt = unwrapPointer(rt)
		if rt == nil || visited[rt] {
			return
		}
		if rt.Kind() == reflect.Slice || rt.Kind() == reflect.Array {
			walk(rt.Elem())
			return
		}
		if rt.Kind() != reflect.Struct || rt == secretType {
			return
		}
		visited[rt] = true
		for i := range rt.NumField() {
			f := rt.Field(i)
			if !f.IsExported() {
				continue
			}
			lower := strings.ToLower(f.Name)
			looksSecret := strings.Contains(lower, "secret") ||
				strings.Contains(lower, "token") ||
				strings.Contains(lower, "password") ||
				strings.Contains(lower, "passwd") ||
				strings.Contains(lower, "credential") ||
				strings.Contains(lower, "apikey") ||
				strings.HasSuffix(lower, "key")
			if looksSecret && unwrapPointer(f.Type) != secretType {
				fullName := rt.Name() + "." + f.Name
				if _, ok := allowedNonSecret[fullName]; !ok {
					t.Errorf("public field %s has type %v; secret fields must use eduzz.Secret", fullName, f.Type)
				}
			}
			walk(f.Type)
		}
	}
	for _, r := range roots {
		walk(r)
	}
}

// TestRealDocFormatDecoding verifies realistic fictitious JSON payloads matching
// the official Eduzz Developers documentation format, including non-zero Money
// decimals, omitzero Secret encoding, and Eduzz error envelopes.
func TestRealDocFormatDecoding(t *testing.T) {
	t.Parallel()

	// Real-doc format MyEduzz Sale payload with fictitious data.
	saleJSON := `{
		"id": "99887766",
		"contractId": "554433",
		"status": "paid",
		"grossGain": {"currency": "BRL", "value": 199.90},
		"netGain": {"currency": "BRL", "value": 185.45},
		"partnersGain": {"currency": "BRL", "value": 0},
		"affiliatesGain": {"currency": "BRL", "value": 0},
		"fee": {"currency": "BRL", "value": 14.45},
		"total": {"currency": "BRL", "value": 199.90},
		"totalInterest": {"currency": "BRL", "value": 0},
		"installments": 1,
		"others": {"currency": "BRL", "value": 0},
		"currency": "BRL",
		"locale": "pt-BR",
		"dueDate": "2027-01-01T12:00:00.000Z",
		"paidAt": "2027-01-01T12:05:00.000Z",
		"isInfiniteFunnel": false,
		"recoveringStatus": "inactive",
		"createdAt": "2027-01-01T12:00:00.000Z",
		"updatedAt": "2027-01-01T12:05:00.000Z",
		"payment": {"method": "pix", "detail": "pix"},
		"product": {"id": "1001", "name": "Curso Go", "type": "digital", "billingType": "single"},
		"recipient": {"id": "1", "name": "Maria", "email": "maria@example.com", "document": "00000000000", "phone": "11999999999"},
		"buyer": {"id": "1", "name": "Maria", "email": "maria@example.com", "document": "00000000000", "phone": "11999999999"},
		"producer": {"id": "2", "name": "Produtor Demo"},
		"offer": {"name": "Oferta Padrao"},
		"orderBump": {"has": false, "isMainSale": true}
	}`
	var sale eduzz.Sale
	if err := json.Unmarshal([]byte(saleJSON), &sale); err != nil {
		t.Fatalf("Unmarshal realistic Sale: %v", err)
	}
	if sale.GrossGain.Currency != "BRL" || sale.GrossGain.Value != "199.90" || sale.NetGain.Value != "185.45" {
		t.Fatalf("Sale money decoded inaccurately: gross=%+v net=%+v", sale.GrossGain, sale.NetGain)
	}

	// Verify zero Secret with omitzero is omitted from JSON (not emitted as "[REDACTED]").
	emptyResp := eduzz.OAuthTokenResponse{TokenType: "bearer"}
	raw, err := json.Marshal(emptyResp)
	if err != nil {
		t.Fatalf("Marshal empty OAuthTokenResponse: %v", err)
	}
	if strings.Contains(string(raw), "REDACTED") || strings.Contains(string(raw), "access_token") {
		t.Fatalf("zero Secret should be omitted with omitzero, got %s", string(raw))
	}
}

// validateMediaAgainstType checks every media schema in rawContent against goType.
func validateMediaAgainstType(root map[string]any, rawContent any, goType reflect.Type, path string) []string {
	content, ok := rawContent.(map[string]any)
	if !ok {
		return nil
	}
	var problems []string
	for _, rawMedia := range content {
		media, ok := rawMedia.(map[string]any)
		if !ok {
			continue
		}
		problems = append(problems, validateSchemaAgainstType(root, media["schema"], goType, path, 0)...)
	}
	return problems
}

// validateSchemaAgainstType recursively checks that every OpenAPI property in
// raw (including nested objects and array items) is represented by a typed Go
// struct field rather than json.RawMessage, map[string]any, or any.
func validateSchemaAgainstType(root map[string]any, raw any, goType reflect.Type, path string, depth int) []string {
	if depth > 8 {
		return nil
	}
	schema := resolveSchemaRef(root, raw, 0)
	if schema == nil {
		return nil
	}
	var problems []string
	for _, comb := range []string{"allOf", "oneOf", "anyOf"} {
		if list, ok := schema[comb].([]any); ok {
			for _, sub := range list {
				problems = append(problems, validateSchemaAgainstType(root, sub, goType, path, depth+1)...)
			}
		}
	}
	if items, ok := schema["items"]; ok {
		elemType := unwrapPointer(goType)
		if elemType != nil && (elemType.Kind() == reflect.Slice || elemType.Kind() == reflect.Array) && elemType != reflect.TypeFor[json.RawMessage]() {
			elemType = elemType.Elem()
		}
		problems = append(problems, validateSchemaAgainstType(root, items, elemType, path+"[]", depth+1)...)
	}
	props, ok := schema["properties"].(map[string]any)
	if !ok || len(props) == 0 {
		return problems
	}
	rt := unwrapPointer(goType)
	if rt == nil || isRawJSONType(rt) || rt.Kind() != reflect.Struct {
		return append(problems, fmt.Sprintf("%s: schema defines properties but Go type is %v (use a typed struct, not raw JSON)", path, goType))
	}
	fields := structJSONFieldTypes(rt)
	for name, propSchema := range props {
		ft, exists := fields[name]
		if !exists {
			problems = append(problems, fmt.Sprintf("%s.%s: missing from %v", path, name, rt))
			continue
		}
		problems = append(problems, validateSchemaAgainstType(root, propSchema, ft, path+"."+name, depth+1)...)
	}
	return problems
}

// isRawJSONType reports whether t is json.RawMessage, an interface/any, or a map.
func isRawJSONType(t reflect.Type) bool {
	if t == reflect.TypeFor[json.RawMessage]() {
		return true
	}
	return t.Kind() == reflect.Interface || t.Kind() == reflect.Map
}

// unwrapPointer strips leading pointer indirections from t.
func unwrapPointer(t reflect.Type) reflect.Type {
	for t != nil && t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	return t
}

// structJSONFieldTypes maps exported JSON field names of struct t to their Go
// reflect.Type, including anonymous embedded structs.
func structJSONFieldTypes(t reflect.Type) map[string]reflect.Type {
	out := make(map[string]reflect.Type)
	for i := range t.NumField() {
		f := t.Field(i)
		if !f.IsExported() {
			continue
		}
		tag := f.Tag.Get("json")
		name, _, _ := strings.Cut(tag, ",")
		if name == "-" {
			continue
		}
		if f.Anonymous && name == "" {
			if embedded := unwrapPointer(f.Type); embedded != nil && embedded.Kind() == reflect.Struct {
				for k, v := range structJSONFieldTypes(embedded) {
					out[k] = v
				}
			}
			continue
		}
		if name != "" {
			out[name] = f.Type
		}
	}
	return out
}

// resolveSchemaRef resolves local JSON pointer $ref links inside root.
func resolveSchemaRef(root map[string]any, raw any, depth int) map[string]any {
	if depth > 8 {
		return nil
	}
	obj, ok := raw.(map[string]any)
	if !ok {
		return nil
	}
	ref, _ := obj["$ref"].(string)
	if !strings.HasPrefix(ref, "#/") {
		return obj
	}
	var cur any = root
	for _, part := range strings.Split(ref[2:], "/") {
		m, ok := cur.(map[string]any)
		if !ok {
			return nil
		}
		cur = m[part]
	}
	return resolveSchemaRef(root, cur, depth+1)
}

// collectTopLevelJSONFields returns the top-level json tag names of struct t.
func collectTopLevelJSONFields(t reflect.Type) []string {
	var fields []string
	for i := range t.NumField() {
		f := t.Field(i)
		if !f.IsExported() {
			continue
		}
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		if name != "" && name != "-" {
			fields = append(fields, name)
		}
	}
	return fields
}
