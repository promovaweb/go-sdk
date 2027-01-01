package hubspot_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	hubspot "github.com/promovaweb/go-sdk/connectors/hubspot"
)

// TestOpenAPIFieldsReflection proves that every body, query, and 2xx/207
// response field declared across all covered official HubSpot OpenAPI specs
// (including nested objects) is present as a typed Go struct field on the
// operation's request/response types, and that raw JSON types
// (json.RawMessage, map[string]any, any) are rejected whenever the OpenAPI
// schema defines explicit properties.
func TestOpenAPIFieldsReflection(t *testing.T) {
	t.Parallel()

	// operationBinding pairs one OpenAPI operation in a specific official spec
	// file with its Go request, query, and response types.
	type operationBinding struct {
		// specFile is the path to the official OpenAPI JSON file.
		specFile string
		// method is the lowercase OpenAPI HTTP method.
		method string
		// path is the OpenAPI path template.
		path string
		// bodyType is the Go type marshaled as the JSON/form request body, if any.
		bodyType reflect.Type
		// queryNames lists the query parameter names accepted by the operation.
		queryNames []string
		// respType is the Go type decoded from 2xx/207 responses, if any.
		respType reflect.Type
		// skipBodyCheck skips JSON schema body comparison for multipart/form endpoints
		// whose fields are verified by dedicated unit tests.
		skipBodyCheck bool
	}

	type pipelinesResp struct {
		Results []hubspot.Pipeline `json:"results"`
	}
	type stagesResp struct {
		Results []hubspot.PipelineStage `json:"results"`
	}
	type propertiesResp struct {
		Results []hubspot.Property `json:"results"`
	}
	type webhookSubsResp struct {
		Results []hubspot.WebhookSubscription `json:"results"`
	}

	bindings := []operationBinding{
		// CRM Objects v3 (openapi/openapi.json)
		{
			specFile:   filepath.Join("openapi", "openapi.json"),
			method:     "get",
			path:       "/crm/v3/objects/{objectType}",
			queryNames: []string{"limit", "after", "properties", "propertiesWithHistory", "associations", "archived"},
			respType:   reflect.TypeFor[hubspot.Page[hubspot.Object]](),
		},
		{
			specFile: filepath.Join("openapi", "openapi.json"),
			method:   "post",
			path:     "/crm/v3/objects/{objectType}",
			bodyType: reflect.TypeFor[hubspot.CreateObjectParams](),
			respType: reflect.TypeFor[hubspot.Object](),
		},
		{
			specFile:   filepath.Join("openapi", "openapi.json"),
			method:     "get",
			path:       "/crm/v3/objects/{objectType}/{objectId}",
			queryNames: []string{"properties", "propertiesWithHistory", "associations", "archived", "idProperty"},
			respType:   reflect.TypeFor[hubspot.Object](),
		},
		{
			specFile:   filepath.Join("openapi", "openapi.json"),
			method:     "patch",
			path:       "/crm/v3/objects/{objectType}/{objectId}",
			queryNames: []string{"idProperty"},
			bodyType:   reflect.TypeFor[hubspot.UpdateObjectParams](),
			respType:   reflect.TypeFor[hubspot.Object](),
		},
		{
			specFile: filepath.Join("openapi", "openapi.json"),
			method:   "delete",
			path:     "/crm/v3/objects/{objectType}/{objectId}",
		},
		{
			specFile: filepath.Join("openapi", "openapi.json"),
			method:   "post",
			path:     "/crm/v3/objects/{objectType}/batch/create",
			bodyType: reflect.TypeFor[hubspot.BatchCreateObjectsParams](),
			respType: reflect.TypeFor[hubspot.BatchResult[hubspot.Object]](),
		},
		{
			specFile:   filepath.Join("openapi", "openapi.json"),
			method:     "post",
			path:       "/crm/v3/objects/{objectType}/batch/read",
			queryNames: []string{"archived"},
			bodyType:   reflect.TypeFor[hubspot.BatchReadObjectsParams](),
			respType:   reflect.TypeFor[hubspot.BatchResult[hubspot.Object]](),
		},
		{
			specFile: filepath.Join("openapi", "openapi.json"),
			method:   "post",
			path:     "/crm/v3/objects/{objectType}/batch/update",
			bodyType: reflect.TypeFor[hubspot.BatchUpdateObjectsParams](),
			respType: reflect.TypeFor[hubspot.BatchResult[hubspot.Object]](),
		},
		{
			specFile: filepath.Join("openapi", "openapi.json"),
			method:   "post",
			path:     "/crm/v3/objects/{objectType}/batch/upsert",
			bodyType: reflect.TypeFor[hubspot.BatchUpsertObjectsParams](),
			respType: reflect.TypeFor[hubspot.BatchResult[hubspot.Object]](),
		},
		{
			specFile: filepath.Join("openapi", "openapi.json"),
			method:   "post",
			path:     "/crm/v3/objects/{objectType}/batch/archive",
			bodyType: reflect.TypeFor[hubspot.BatchArchiveObjectsParams](),
		},
		{
			specFile: filepath.Join("openapi", "openapi.json"),
			method:   "post",
			path:     "/crm/v3/objects/{objectType}/search",
			bodyType: reflect.TypeFor[hubspot.SearchObjectsParams](),
			respType: reflect.TypeFor[hubspot.SearchObjectsResult](),
		},
		// CRM Contacts v3 (merge & gdpr-delete)
		{
			specFile: filepath.Join("openapi", "specs", "crm-contacts-v3.json"),
			method:   "post",
			path:     "/crm/v3/objects/contacts/merge",
			bodyType: reflect.TypeFor[hubspot.MergeObjectsParams](),
			respType: reflect.TypeFor[hubspot.Object](),
		},
		{
			specFile: filepath.Join("openapi", "specs", "crm-contacts-v3.json"),
			method:   "post",
			path:     "/crm/v3/objects/contacts/gdpr-delete",
			bodyType: reflect.TypeFor[hubspot.GDPRDeleteParams](),
		},
		// CRM Associations v4
		{
			specFile:   filepath.Join("openapi", "specs", "crm-associations-v4.json"),
			method:     "get",
			path:       "/crm/v4/objects/{objectType}/{objectId}/associations/{toObjectType}",
			queryNames: []string{"after", "limit"},
			respType:   reflect.TypeFor[hubspot.Page[hubspot.AssociationTarget]](),
		},
		{
			specFile: filepath.Join("openapi", "specs", "crm-associations-v4.json"),
			method:   "put",
			path:     "/crm/v4/objects/{fromObjectType}/{fromObjectId}/associations/default/{toObjectType}/{toObjectId}",
			respType: reflect.TypeFor[hubspot.BatchResult[hubspot.DefaultAssociationItem]](),
		},
		{
			specFile: filepath.Join("openapi", "specs", "crm-associations-v4.json"),
			method:   "put",
			path:     "/crm/v4/objects/{objectType}/{objectId}/associations/{toObjectType}/{toObjectId}",
			bodyType: reflect.TypeFor[[]hubspot.AssociationSpec](),
			respType: reflect.TypeFor[hubspot.AssociationRecord](),
		},
		{
			specFile: filepath.Join("openapi", "specs", "crm-associations-v4.json"),
			method:   "delete",
			path:     "/crm/v4/objects/{objectType}/{objectId}/associations/{toObjectType}/{toObjectId}",
		},
		{
			specFile: filepath.Join("openapi", "specs", "crm-associations-v4.json"),
			method:   "post",
			path:     "/crm/v4/associations/{fromObjectType}/{toObjectType}/batch/read",
			bodyType: reflect.TypeFor[hubspot.BatchReadAssociationsParams](),
			respType: reflect.TypeFor[hubspot.BatchResult[hubspot.BatchReadAssociationResult]](),
		},
		{
			specFile: filepath.Join("openapi", "specs", "crm-associations-v4.json"),
			method:   "post",
			path:     "/crm/v4/associations/{fromObjectType}/{toObjectType}/batch/create",
			bodyType: reflect.TypeFor[hubspot.BatchCreateAssociationsParams](),
			respType: reflect.TypeFor[hubspot.BatchResult[hubspot.AssociationRecord]](),
		},
		{
			specFile: filepath.Join("openapi", "specs", "crm-associations-v4.json"),
			method:   "post",
			path:     "/crm/v4/associations/{fromObjectType}/{toObjectType}/batch/archive",
			bodyType: reflect.TypeFor[hubspot.BatchArchiveAssociationsParams](),
			respType: reflect.TypeFor[hubspot.BatchResult[json.RawMessage]](),
		},
		{
			specFile: filepath.Join("openapi", "specs", "crm-associations-schema-v4.json"),
			method:   "get",
			path:     "/crm/associations/v4/{fromObjectType}/{toObjectType}/labels",
			respType: reflect.TypeFor[hubspot.AssociationLabelsResult](),
		},
		// CRM Pipelines v3
		{
			specFile: filepath.Join("openapi", "specs", "crm-pipelines-v3.json"),
			method:   "get",
			path:     "/crm/v3/pipelines/{objectType}",
			respType: reflect.TypeFor[pipelinesResp](),
		},
		{
			specFile: filepath.Join("openapi", "specs", "crm-pipelines-v3.json"),
			method:   "post",
			path:     "/crm/v3/pipelines/{objectType}",
			bodyType: reflect.TypeFor[hubspot.CreatePipelineParams](),
			respType: reflect.TypeFor[hubspot.Pipeline](),
		},
		{
			specFile: filepath.Join("openapi", "specs", "crm-pipelines-v3.json"),
			method:   "get",
			path:     "/crm/v3/pipelines/{objectType}/{pipelineId}",
			respType: reflect.TypeFor[hubspot.Pipeline](),
		},
		{
			specFile:   filepath.Join("openapi", "specs", "crm-pipelines-v3.json"),
			method:     "patch",
			path:       "/crm/v3/pipelines/{objectType}/{pipelineId}",
			queryNames: []string{"validateReferencesBeforeDelete", "validateDealStageUsagesBeforeDelete"},
			bodyType:   reflect.TypeFor[hubspot.UpdatePipelineParams](),
			respType:   reflect.TypeFor[hubspot.Pipeline](),
		},
		{
			specFile:   filepath.Join("openapi", "specs", "crm-pipelines-v3.json"),
			method:     "delete",
			path:       "/crm/v3/pipelines/{objectType}/{pipelineId}",
			queryNames: []string{"validateReferencesBeforeDelete", "validateDealStageUsagesBeforeDelete"},
		},
		{
			specFile: filepath.Join("openapi", "specs", "crm-pipelines-v3.json"),
			method:   "get",
			path:     "/crm/v3/pipelines/{objectType}/{pipelineId}/stages",
			respType: reflect.TypeFor[stagesResp](),
		},
		{
			specFile: filepath.Join("openapi", "specs", "crm-pipelines-v3.json"),
			method:   "post",
			path:     "/crm/v3/pipelines/{objectType}/{pipelineId}/stages",
			bodyType: reflect.TypeFor[hubspot.CreateStageParams](),
			respType: reflect.TypeFor[hubspot.PipelineStage](),
		},
		{
			specFile: filepath.Join("openapi", "specs", "crm-pipelines-v3.json"),
			method:   "patch",
			path:     "/crm/v3/pipelines/{objectType}/{pipelineId}/stages/{stageId}",
			bodyType: reflect.TypeFor[hubspot.UpdateStageParams](),
			respType: reflect.TypeFor[hubspot.PipelineStage](),
		},
		{
			specFile:   filepath.Join("openapi", "specs", "crm-pipelines-v3.json"),
			method:     "delete",
			path:       "/crm/v3/pipelines/{objectType}/{pipelineId}/stages/{stageId}",
			queryNames: []string{"validateReferencesBeforeDelete"},
		},
		// CRM Owners v3
		{
			specFile:   filepath.Join("openapi", "specs", "crm-owners-v3.json"),
			method:     "get",
			path:       "/crm/v3/owners",
			queryNames: []string{"email", "after", "limit", "archived"},
			respType:   reflect.TypeFor[hubspot.Page[hubspot.Owner]](),
		},
		{
			specFile:   filepath.Join("openapi", "specs", "crm-owners-v3.json"),
			method:     "get",
			path:       "/crm/v3/owners/{ownerId}",
			queryNames: []string{"idProperty", "archived"},
			respType:   reflect.TypeFor[hubspot.Owner](),
		},
		// CRM Properties v3
		{
			specFile:   filepath.Join("openapi", "specs", "crm-properties-v3.json"),
			method:     "get",
			path:       "/crm/v3/properties/{objectType}",
			queryNames: []string{"archived", "properties", "dataSensitivity", "locale"},
			respType:   reflect.TypeFor[propertiesResp](),
		},
		{
			specFile: filepath.Join("openapi", "specs", "crm-properties-v3.json"),
			method:   "post",
			path:     "/crm/v3/properties/{objectType}",
			bodyType: reflect.TypeFor[hubspot.CreatePropertyParams](),
			respType: reflect.TypeFor[hubspot.Property](),
		},
		{
			specFile:   filepath.Join("openapi", "specs", "crm-properties-v3.json"),
			method:     "get",
			path:       "/crm/v3/properties/{objectType}/{propertyName}",
			queryNames: []string{"archived", "properties", "dataSensitivity", "locale"},
			respType:   reflect.TypeFor[hubspot.Property](),
		},
		{
			specFile: filepath.Join("openapi", "specs", "crm-properties-v3.json"),
			method:   "patch",
			path:     "/crm/v3/properties/{objectType}/{propertyName}",
			bodyType: reflect.TypeFor[hubspot.UpdatePropertyParams](),
			respType: reflect.TypeFor[hubspot.Property](),
		},
		{
			specFile: filepath.Join("openapi", "specs", "crm-properties-v3.json"),
			method:   "delete",
			path:     "/crm/v3/properties/{objectType}/{propertyName}",
		},
		// Files v3
		{
			specFile:      filepath.Join("openapi", "specs", "files-v3.json"),
			method:        "post",
			path:          "/files/v3/files",
			skipBodyCheck: true,
			respType:      reflect.TypeFor[hubspot.File](),
		},
		{
			specFile: filepath.Join("openapi", "specs", "files-v3.json"),
			method:   "get",
			path:     "/files/v3/files/search",
			queryNames: []string{
				"properties", "after", "before", "limit", "sort", "ids", "idGte", "idLte",
				"createdAt", "createdAtLte", "createdAtGte", "updatedAt", "updatedAtLte", "updatedAtGte",
				"name", "path", "parentFolderIds", "size", "sizeGte", "sizeLte",
				"height", "heightGte", "heightLte", "width", "widthGte", "widthLte",
				"encoding", "type", "extension", "url", "isUsableInContent", "allowsAnonymousAccess",
				"fileMd5", "expiresAt", "expiresAtGte", "expiresAtLte",
			},
			respType: reflect.TypeFor[hubspot.Page[hubspot.File]](),
		},
		{
			specFile:   filepath.Join("openapi", "specs", "files-v3.json"),
			method:     "get",
			path:       "/files/v3/files/{fileId}",
			queryNames: []string{"properties"},
			respType:   reflect.TypeFor[hubspot.File](),
		},
		{
			specFile: filepath.Join("openapi", "specs", "files-v3.json"),
			method:   "patch",
			path:     "/files/v3/files/{fileId}",
			bodyType: reflect.TypeFor[hubspot.UpdateFileParams](),
			respType: reflect.TypeFor[hubspot.File](),
		},
		{
			specFile: filepath.Join("openapi", "specs", "files-v3.json"),
			method:   "delete",
			path:     "/files/v3/files/{fileId}",
		},
		{
			specFile:   filepath.Join("openapi", "specs", "files-v3.json"),
			method:     "get",
			path:       "/files/v3/files/{fileId}/signed-url",
			queryNames: []string{"size", "expirationSeconds", "upscale"},
			respType:   reflect.TypeFor[hubspot.SignedURL](),
		},
		// OAuth v1
		{
			specFile:      filepath.Join("openapi", "specs", "oauth-v1.json"),
			method:        "post",
			path:          "/oauth/v1/token",
			queryNames:    []string{"client_secret", "refresh_token"},
			skipBodyCheck: true,
			respType:      reflect.TypeFor[hubspot.OAuthTokenResult](),
		},
		{
			specFile: filepath.Join("openapi", "specs", "oauth-v1.json"),
			method:   "get",
			path:     "/oauth/v1/access-tokens/{token}",
			respType: reflect.TypeFor[hubspot.AccessTokenInfo](),
		},
		{
			specFile: filepath.Join("openapi", "specs", "oauth-v1.json"),
			method:   "get",
			path:     "/oauth/v1/refresh-tokens/{token}",
			respType: reflect.TypeFor[hubspot.RefreshTokenInfo](),
		},
		{
			specFile: filepath.Join("openapi", "specs", "oauth-v1.json"),
			method:   "delete",
			path:     "/oauth/v1/refresh-tokens/{token}",
		},
		// Webhooks v3
		{
			specFile: filepath.Join("openapi", "specs", "webhooks-v3.json"),
			method:   "get",
			path:     "/webhooks/v3/{appId}/settings",
			respType: reflect.TypeFor[hubspot.WebhookSettings](),
		},
		{
			specFile: filepath.Join("openapi", "specs", "webhooks-v3.json"),
			method:   "put",
			path:     "/webhooks/v3/{appId}/settings",
			bodyType: reflect.TypeFor[hubspot.UpdateWebhookSettingsParams](),
			respType: reflect.TypeFor[hubspot.WebhookSettings](),
		},
		{
			specFile: filepath.Join("openapi", "specs", "webhooks-v3.json"),
			method:   "get",
			path:     "/webhooks/v3/{appId}/subscriptions",
			respType: reflect.TypeFor[webhookSubsResp](),
		},
		{
			specFile: filepath.Join("openapi", "specs", "webhooks-v3.json"),
			method:   "post",
			path:     "/webhooks/v3/{appId}/subscriptions",
			bodyType: reflect.TypeFor[hubspot.CreateWebhookSubscriptionParams](),
			respType: reflect.TypeFor[hubspot.WebhookSubscription](),
		},
		{
			specFile: filepath.Join("openapi", "specs", "webhooks-v3.json"),
			method:   "patch",
			path:     "/webhooks/v3/{appId}/subscriptions/{subscriptionId}",
			bodyType: reflect.TypeFor[hubspot.UpdateWebhookSubscriptionParams](),
			respType: reflect.TypeFor[hubspot.WebhookSubscription](),
		},
		{
			specFile: filepath.Join("openapi", "specs", "webhooks-v3.json"),
			method:   "delete",
			path:     "/webhooks/v3/{appId}/subscriptions/{subscriptionId}",
		},
	}

	cache := make(map[string]map[string]any)
	loadSpec := func(file string) map[string]any {
		if doc, ok := cache[file]; ok {
			return doc
		}
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatalf("read %s: %v", file, err)
		}
		var doc map[string]any
		if err := json.Unmarshal(data, &doc); err != nil {
			t.Fatalf("parse %s: %v", file, err)
		}
		cache[file] = doc
		return doc
	}

	for _, b := range bindings {
		root := loadSpec(b.specFile)
		pathsObj, _ := root["paths"].(map[string]any)
		item, ok := pathsObj[b.path].(map[string]any)
		if !ok {
			t.Fatalf("path %s missing from %s", b.path, b.specFile)
		}
		op, ok := item[b.method].(map[string]any)
		if !ok {
			t.Fatalf("operation %s %s missing from %s", strings.ToUpper(b.method), b.path, b.specFile)
		}
		label := strings.ToUpper(b.method) + " " + b.path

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
						t.Errorf("%s: query parameter %q not covered by Go operation", label, name)
					}
				}
			}
		}

		if !b.skipBodyCheck {
			if rb := resolveSchemaRef(root, op["requestBody"], 0); rb != nil {
				for _, problem := range validateMediaAgainstType(root, rb["content"], b.bodyType, label+" body") {
					t.Error(problem)
				}
			}
		}

		responses, _ := op["responses"].(map[string]any)
		for code, rawResp := range responses {
			if len(code) != 3 || code[0] != '2' {
				continue
			}
			resp := resolveSchemaRef(root, rawResp, 0)
			for _, problem := range validateMediaAgainstType(root, resp["content"], b.respType, label+" ("+code+") response") {
				t.Error(problem)
			}
		}
	}

	// Inversion check: prove raw JSON types are rejected when a schema defines properties.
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
			problems := validateSchemaAgainstType(map[string]any{}, objSchema, rawType, "test", 0)
			if len(problems) == 0 {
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
		reflect.TypeFor[hubspot.Object](),
		reflect.TypeFor[hubspot.PropertyHistoryEntry](),
		reflect.TypeFor[hubspot.ObjectWarning](),
		reflect.TypeFor[hubspot.ObjectAssociationCollection](),
		reflect.TypeFor[hubspot.ObjectAssociationItem](),
		reflect.TypeFor[hubspot.SearchObjectsResult](),
		reflect.TypeFor[hubspot.Page[hubspot.Object]](),
		reflect.TypeFor[hubspot.BatchResult[hubspot.Object]](),
		reflect.TypeFor[hubspot.BatchError](),
		reflect.TypeFor[hubspot.ErrorItem](),
		reflect.TypeFor[hubspot.AssociationType](),
		reflect.TypeFor[hubspot.AssociationTarget](),
		reflect.TypeFor[hubspot.AssociationRecord](),
		reflect.TypeFor[hubspot.DefaultAssociationItem](),
		reflect.TypeFor[hubspot.BatchReadAssociationResult](),
		reflect.TypeFor[hubspot.AssociationLabelsResult](),
		reflect.TypeFor[hubspot.Pipeline](),
		reflect.TypeFor[hubspot.PipelineStage](),
		reflect.TypeFor[hubspot.Owner](),
		reflect.TypeFor[hubspot.OwnerTeam](),
		reflect.TypeFor[hubspot.Property](),
		reflect.TypeFor[hubspot.PropertyOption](),
		reflect.TypeFor[hubspot.PropertyModificationMetadata](),
		reflect.TypeFor[hubspot.File](),
		reflect.TypeFor[hubspot.SignedURL](),
		reflect.TypeFor[hubspot.OAuthTokenResult](),
		reflect.TypeFor[hubspot.AccessTokenInfo](),
		reflect.TypeFor[hubspot.SignedAccessToken](),
		reflect.TypeFor[hubspot.RefreshTokenInfo](),
		reflect.TypeFor[hubspot.WebhookSettings](),
		reflect.TypeFor[hubspot.WebhookThrottling](),
		reflect.TypeFor[hubspot.WebhookSubscription](),
		reflect.TypeFor[hubspot.WebhookEvent](),
		reflect.TypeFor[hubspot.Token](),
		reflect.TypeFor[hubspot.Paging](),
		reflect.TypeFor[hubspot.PagingLink](),
		reflect.TypeFor[hubspot.PrevPagingLink](),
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
		// Top-level null must also succeed.
		dstNull := reflect.New(rt).Interface()
		if err := json.Unmarshal([]byte("null"), dstNull); err != nil {
			t.Errorf("%s rejected top-level null: %v", rt.Name(), err)
		}
	}
}

// TestRequestZeroValuesNeverMarshalRequiredListsAsNull proves by reflection
// against the official OpenAPI contracts in openapi/ that marshaling the zero
// value of every request struct (including nested element structs) never emits
// JSON null for any required array property, and never mutates the caller's
// value.
func TestRequestZeroValuesNeverMarshalRequiredListsAsNull(t *testing.T) {
	t.Parallel()

	// reqBinding pairs a request schema in an official OpenAPI spec with the
	// zero-value Go request struct to marshal.
	type reqBinding struct {
		// specFile is the path to the official OpenAPI JSON file.
		specFile string
		// method is the lowercase OpenAPI HTTP method.
		method string
		// path is the OpenAPI path template.
		path string
		// zeroVal is the zero-value Go request struct to marshal.
		zeroVal any
	}

	bindings := []reqBinding{
		{filepath.Join("openapi", "openapi.json"), "post", "/crm/v3/objects/{objectType}", hubspot.CreateObjectParams{}},
		{filepath.Join("openapi", "openapi.json"), "post", "/crm/v3/objects/{objectType}", hubspot.CreateObjectParams{Associations: []hubspot.CreateAssociationInput{{}}}},
		{filepath.Join("openapi", "openapi.json"), "patch", "/crm/v3/objects/{objectType}/{objectId}", hubspot.UpdateObjectParams{}},
		{filepath.Join("openapi", "openapi.json"), "post", "/crm/v3/objects/{objectType}/batch/create", hubspot.BatchCreateObjectsParams{}},
		{filepath.Join("openapi", "openapi.json"), "post", "/crm/v3/objects/{objectType}/batch/create", hubspot.BatchCreateObjectsParams{Inputs: []hubspot.BatchCreateObjectInput{{Associations: []hubspot.CreateAssociationInput{{}}}}}},
		{filepath.Join("openapi", "openapi.json"), "post", "/crm/v3/objects/{objectType}/batch/read", hubspot.BatchReadObjectsParams{}},
		{filepath.Join("openapi", "openapi.json"), "post", "/crm/v3/objects/{objectType}/batch/update", hubspot.BatchUpdateObjectsParams{}},
		{filepath.Join("openapi", "openapi.json"), "post", "/crm/v3/objects/{objectType}/batch/upsert", hubspot.BatchUpsertObjectsParams{}},
		{filepath.Join("openapi", "openapi.json"), "post", "/crm/v3/objects/{objectType}/batch/archive", hubspot.BatchArchiveObjectsParams{}},
		{filepath.Join("openapi", "openapi.json"), "post", "/crm/v3/objects/{objectType}/search", hubspot.SearchObjectsParams{}},
		{filepath.Join("openapi", "openapi.json"), "post", "/crm/v3/objects/{objectType}/search", hubspot.SearchObjectsParams{FilterGroups: []hubspot.SearchFilterGroup{{}}}},
		{filepath.Join("openapi", "specs", "crm-contacts-v3.json"), "post", "/crm/v3/objects/contacts/merge", hubspot.MergeObjectsParams{}},
		{filepath.Join("openapi", "specs", "crm-contacts-v3.json"), "post", "/crm/v3/objects/contacts/gdpr-delete", hubspot.GDPRDeleteParams{}},
		{filepath.Join("openapi", "specs", "crm-associations-v4.json"), "post", "/crm/v4/associations/{fromObjectType}/{toObjectType}/batch/read", hubspot.BatchReadAssociationsParams{}},
		{filepath.Join("openapi", "specs", "crm-associations-v4.json"), "post", "/crm/v4/associations/{fromObjectType}/{toObjectType}/batch/create", hubspot.BatchCreateAssociationsParams{}},
		{filepath.Join("openapi", "specs", "crm-associations-v4.json"), "post", "/crm/v4/associations/{fromObjectType}/{toObjectType}/batch/create", hubspot.BatchCreateAssociationsParams{Inputs: []hubspot.BatchCreateAssociationInput{{}}}},
		{filepath.Join("openapi", "specs", "crm-associations-v4.json"), "post", "/crm/v4/associations/{fromObjectType}/{toObjectType}/batch/archive", hubspot.BatchArchiveAssociationsParams{}},
		{filepath.Join("openapi", "specs", "crm-associations-v4.json"), "post", "/crm/v4/associations/{fromObjectType}/{toObjectType}/batch/archive", hubspot.BatchArchiveAssociationsParams{Inputs: []hubspot.BatchArchiveAssociationInput{{}}}},
		{filepath.Join("openapi", "specs", "crm-pipelines-v3.json"), "post", "/crm/v3/pipelines/{objectType}", hubspot.CreatePipelineParams{}},
		{filepath.Join("openapi", "specs", "crm-pipelines-v3.json"), "patch", "/crm/v3/pipelines/{objectType}/{pipelineId}", hubspot.UpdatePipelineParams{}},
		{filepath.Join("openapi", "specs", "crm-pipelines-v3.json"), "post", "/crm/v3/pipelines/{objectType}/{pipelineId}/stages", hubspot.CreateStageParams{}},
		{filepath.Join("openapi", "specs", "crm-pipelines-v3.json"), "patch", "/crm/v3/pipelines/{objectType}/{pipelineId}/stages/{stageId}", hubspot.UpdateStageParams{}},
		{filepath.Join("openapi", "specs", "crm-properties-v3.json"), "post", "/crm/v3/properties/{objectType}", hubspot.CreatePropertyParams{}},
		{filepath.Join("openapi", "specs", "crm-properties-v3.json"), "patch", "/crm/v3/properties/{objectType}/{propertyName}", hubspot.UpdatePropertyParams{}},
		{filepath.Join("openapi", "specs", "files-v3.json"), "patch", "/files/v3/files/{fileId}", hubspot.UpdateFileParams{}},
		{filepath.Join("openapi", "specs", "webhooks-v3.json"), "put", "/webhooks/v3/{appId}/settings", hubspot.UpdateWebhookSettingsParams{}},
		{filepath.Join("openapi", "specs", "webhooks-v3.json"), "post", "/webhooks/v3/{appId}/subscriptions", hubspot.CreateWebhookSubscriptionParams{}},
		{filepath.Join("openapi", "specs", "webhooks-v3.json"), "patch", "/webhooks/v3/{appId}/subscriptions/{subscriptionId}", hubspot.UpdateWebhookSubscriptionParams{}},
	}

	cache := make(map[string]map[string]any)
	loadSpec := func(file string) map[string]any {
		if doc, ok := cache[file]; ok {
			return doc
		}
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatalf("read %s: %v", file, err)
		}
		var doc map[string]any
		if err := json.Unmarshal(data, &doc); err != nil {
			t.Fatalf("parse %s: %v", file, err)
		}
		cache[file] = doc
		return doc
	}

	for _, b := range bindings {
		root := loadSpec(b.specFile)
		pathsObj, _ := root["paths"].(map[string]any)
		item, _ := pathsObj[b.path].(map[string]any)
		op, _ := item[b.method].(map[string]any)
		rb := resolveSchemaRef(root, op["requestBody"], 0)
		content, _ := rb["content"].(map[string]any)
		media, _ := content["application/json"].(map[string]any)
		schema := resolveSchemaRef(root, media["schema"], 0)

		raw, err := json.Marshal(b.zeroVal)
		if err != nil {
			t.Fatalf("Marshal(%T): %v", b.zeroVal, err)
		}
		var decoded any
		if err := json.Unmarshal(raw, &decoded); err != nil {
			t.Fatalf("Unmarshal(%T): %v", b.zeroVal, err)
		}
		label := strings.ToUpper(b.method) + " " + b.path
		for _, problem := range checkRequiredArraysNonNull(root, schema, decoded, label, 0) {
			t.Error(problem)
		}
	}

	// Verify marshaling never mutates the caller's nil slices.
	caller := hubspot.BatchReadObjectsParams{}
	if _, err := json.Marshal(caller); err != nil {
		t.Fatalf("Marshal(BatchReadObjectsParams): %v", err)
	}
	if caller.Properties != nil || caller.PropertiesWithHistory != nil || caller.Inputs != nil {
		t.Fatalf("Marshal mutated caller slices: %+v", caller)
	}
}

// checkRequiredArraysNonNull recursively verifies that no required array
// property in schema was marshaled as JSON null in val.
func checkRequiredArraysNonNull(root, schema map[string]any, val any, path string, depth int) []string {
	if schema == nil || depth > 8 {
		return nil
	}
	var problems []string
	obj, ok := val.(map[string]any)
	if !ok {
		return nil
	}
	reqSet := make(map[string]bool)
	if reqList, ok := schema["required"].([]any); ok {
		for _, r := range reqList {
			if s, ok := r.(string); ok {
				reqSet[s] = true
			}
		}
	}
	props, _ := schema["properties"].(map[string]any)
	for name, rawProp := range props {
		propSchema := resolveSchemaRef(root, rawProp, 0)
		if propSchema == nil {
			continue
		}
		v, present := obj[name]
		if propSchema["type"] == "array" {
			if reqSet[name] && present && v == nil {
				problems = append(problems, fmt.Sprintf("%s.%s: required array marshaled as null (must be [] or omitted)", path, name))
			}
			if arr, ok := v.([]any); ok {
				itemSchema := resolveSchemaRef(root, propSchema["items"], 0)
				for idx, elem := range arr {
					problems = append(problems, checkRequiredArraysNonNull(root, itemSchema, elem, fmt.Sprintf("%s.%s[%d]", path, name, idx), depth+1)...)
				}
			}
		} else if present && v != nil {
			problems = append(problems, checkRequiredArraysNonNull(root, propSchema, v, path+"."+name, depth+1)...)
		}
	}
	return problems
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

// isRawJSONType reports whether t is json.RawMessage, an interface/any, or a
// map (which must not stand in for an OpenAPI object with explicit properties).
func isRawJSONType(t reflect.Type) bool {
	if t == reflect.TypeFor[json.RawMessage]() {
		return true
	}
	return t.Kind() == reflect.Interface || t.Kind() == reflect.Map
}

// unwrapPointer strips leading pointer indirections.
func unwrapPointer(t reflect.Type) reflect.Type {
	for t != nil && t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	return t
}

// structJSONFieldTypes maps exported JSON field names of struct t to their
// Go reflect.Type, including anonymous embedded structs.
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
