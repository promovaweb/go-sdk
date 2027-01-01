package n8n

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"sort"
	"strings"
	"testing"
)

// openAPIDoc is the minimal subset of OpenAPI 3.0 decoded by
// TestOpenAPIContractFieldsByReflection.
type openAPIDoc struct {
	// Paths maps path templates to HTTP methods and operation objects.
	Paths map[string]map[string]*openAPIOp `json:"paths"`
	// Components holds reusable OpenAPI component schemas.
	Components struct {
		// Schemas maps schema names to schema definitions.
		Schemas map[string]*openAPISchema `json:"schemas"`
	} `json:"components"`
}

// openAPIOp models an OpenAPI operation.
type openAPIOp struct {
	// OperationID is the unique operation identifier.
	OperationID string `json:"operationId"`
	// Parameters lists path, query, and header parameters.
	Parameters []struct {
		// Name is the parameter name.
		Name string `json:"name"`
		// In is the parameter location.
		In string `json:"in"`
	} `json:"parameters"`
	// RequestBody describes the JSON request payload, if any.
	RequestBody *struct {
		// Content maps media types to schema wrappers.
		Content map[string]struct {
			// Schema is the request payload schema.
			Schema *openAPISchema `json:"schema"`
		} `json:"content"`
	} `json:"requestBody"`
	// Responses maps HTTP status codes to response objects.
	Responses map[string]struct {
		// Content maps media types to schema wrappers.
		Content map[string]struct {
			// Schema is the response payload schema.
			Schema *openAPISchema `json:"schema"`
		} `json:"content"`
	} `json:"responses"`
}

// openAPISchema models an OpenAPI schema node.
type openAPISchema struct {
	// Ref is a local JSON Pointer reference to a component schema.
	Ref string `json:"$ref"`
	// Type is the OpenAPI primitive or container type.
	Type string `json:"type"`
	// Properties maps object property names to sub-schemas.
	Properties map[string]*openAPISchema `json:"properties"`
	// Items is the element schema for array types.
	Items *openAPISchema `json:"items"`
	// AllOf lists schemas combined by intersection.
	AllOf []*openAPISchema `json:"allOf"`
	// OneOf lists mutually exclusive schema variants.
	OneOf []*openAPISchema `json:"oneOf"`
	// AnyOf lists alternative schema variants.
	AnyOf []*openAPISchema `json:"anyOf"`
}

// resolveOpenAPISchema expands local $ref pointers with cycle protection.
func resolveOpenAPISchema(doc *openAPIDoc, s *openAPISchema, seen map[string]bool) *openAPISchema {
	if s == nil {
		return nil
	}
	if s.Ref != "" {
		name := strings.TrimPrefix(s.Ref, "#/components/schemas/")
		if seen[name] {
			return nil
		}
		next := make(map[string]bool, len(seen)+1)
		for k, v := range seen {
			next[k] = v
		}
		next[name] = true
		return resolveOpenAPISchema(doc, doc.Components.Schemas[name], next)
	}
	return s
}

// collectSchemaProps extracts all top-level property names of an object or
// array-of-objects schema, expanding $ref, allOf, oneOf, and anyOf.
func collectSchemaProps(doc *openAPIDoc, s *openAPISchema, seen map[string]bool) map[string]*openAPISchema {
	out := make(map[string]*openAPISchema)
	var walk func(sc *openAPISchema, vis map[string]bool)
	walk = func(sc *openAPISchema, vis map[string]bool) {
		sc = resolveOpenAPISchema(doc, sc, vis)
		if sc == nil {
			return
		}
		for k, v := range sc.Properties {
			out[k] = v
		}
		if sc.Items != nil && len(sc.Properties) == 0 {
			walk(sc.Items, vis)
		}
		for _, sub := range sc.AllOf {
			walk(sub, vis)
		}
		for _, sub := range sc.OneOf {
			walk(sub, vis)
		}
		for _, sub := range sc.AnyOf {
			walk(sub, vis)
		}
	}
	walk(s, seen)
	return out
}

// goStructJSONFields collects the JSON field names exposed by Go type t
// (unwrapping pointers, slices, and embedded structs).
func goStructJSONFields(t reflect.Type) map[string]reflect.Type {
	out := make(map[string]reflect.Type)
	for t.Kind() == reflect.Pointer || t.Kind() == reflect.Slice {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct {
		return out
	}
	for i := range t.NumField() {
		f := t.Field(i)
		if !f.IsExported() {
			continue
		}
		if f.Anonymous {
			for k, v := range goStructJSONFields(f.Type) {
				out[k] = v
			}
			continue
		}
		name, _, _, skip := parseJSONTag(f)
		if skip {
			continue
		}
		out[name] = f.Type
	}
	return out
}

// isRawGoType reports whether t is json.RawMessage, map[string]any, or any.
func isRawGoType(t reflect.Type) bool {
	for t.Kind() == reflect.Pointer || t.Kind() == reflect.Slice {
		if t == reflect.TypeOf(json.RawMessage(nil)) {
			return true
		}
		t = t.Elem()
	}
	if t.Kind() == reflect.Interface {
		return true
	}
	if t.Kind() == reflect.Map && t.Key().Kind() == reflect.String && t.Elem().Kind() == reflect.Interface {
		return true
	}
	return false
}

// opContract maps one OpenAPI operation to its Go body and response types.
type opContract struct {
	// body is the Go request payload type, if any.
	body reflect.Type
	// resp is the Go 2xx response payload type, if any.
	resp reflect.Type
}

// typeOf returns the [reflect.Type] of T.
func typeOf[T any]() reflect.Type {
	return reflect.TypeOf((*T)(nil)).Elem()
}

// TestOpenAPIContractFieldsByReflection verifies that every single one of the
// 227 operations in openapi/decorator-routes.json is mapped to Go types whose
// JSON-tagged fields cover the operation's request body and 2xx response
// schemas (including nested objects with defined properties).
func TestOpenAPIContractFieldsByReflection(t *testing.T) {
	t.Parallel()

	raw, err := os.ReadFile("openapi/decorator-routes.json")
	if err != nil {
		t.Fatalf("ReadFile(openapi/decorator-routes.json): %v", err)
	}
	var doc openAPIDoc
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("Unmarshal OpenAPI: %v", err)
	}

	contracts := map[string]opContract{
		// Workflows (19)
		"GET /workflows":                                           {resp: typeOf[Page[Workflow]]()},
		"POST /workflows":                                          {body: typeOf[Workflow](), resp: typeOf[Workflow]()},
		"GET /workflows/{workflowId}":                              {resp: typeOf[Workflow]()},
		"PUT /workflows/{workflowId}":                              {body: typeOf[Workflow](), resp: typeOf[Workflow]()},
		"DELETE /workflows/{workflowId}":                           {resp: typeOf[Workflow]()},
		"POST /workflows/{workflowId}/publish":                     {body: typeOf[WorkflowPublishRequest](), resp: typeOf[Workflow]()},
		"POST /workflows/{workflowId}/unpublish":                   {resp: typeOf[Workflow]()},
		"POST /workflows/{workflowId}/activate":                    {body: typeOf[WorkflowPublishRequest](), resp: typeOf[Workflow]()},
		"POST /workflows/{workflowId}/deactivate":                  {resp: typeOf[Workflow]()},
		"GET /workflows/{workflowId}/publication-status":           {resp: typeOf[WorkflowPublicationStatus]()},
		"POST /workflows/{workflowId}/archive":                     {resp: typeOf[Workflow]()},
		"POST /workflows/{workflowId}/unarchive":                   {resp: typeOf[Workflow]()},
		"PUT /workflows/{workflowId}/transfer":                     {body: typeOf[TransferRequest]()},
		"GET /workflows/{workflowId}/tags":                         {resp: typeOf[[]Tag]()},
		"PUT /workflows/{workflowId}/tags":                         {body: typeOf[[]TagRef](), resp: typeOf[[]Tag]()},
		"GET /workflows/{workflowId}/history":                      {resp: typeOf[Page[WorkflowVersion]]()},
		"GET /workflows/{workflowId}/versions/{workflowVersionId}": {resp: typeOf[WorkflowVersion]()},
		"GET /workflows/{workflowId}/{workflowVersionId}":          {resp: typeOf[WorkflowVersion]()},
		"GET /workflows/{workflowId}/dependencies":                 {resp: typeOf[DependencyList]()},
		// Evaluation (5)
		"GET /workflows/{workflowId}/test-runs":                    {resp: typeOf[Page[WorkflowTestRun]]()},
		"POST /workflows/{workflowId}/test-runs":                   {resp: typeOf[WorkflowTestRun]()},
		"GET /workflows/{workflowId}/test-runs/{runId}":            {resp: typeOf[WorkflowTestRun]()},
		"POST /workflows/{workflowId}/test-runs/{runId}/cancel":    {resp: typeOf[WorkflowTestRun]()},
		"GET /workflows/{workflowId}/test-runs/{runId}/test-cases": {resp: typeOf[Page[WorkflowTestCase]]()},
		// Executions (8)
		"GET /executions":                      {resp: typeOf[Page[Execution]]()},
		"GET /executions/{executionId}":        {resp: typeOf[Execution]()},
		"DELETE /executions/{executionId}":     {resp: typeOf[Execution]()},
		"POST /executions/{executionId}/retry": {body: typeOf[ExecutionRetryRequest](), resp: typeOf[Execution]()},
		"POST /executions/{executionId}/stop":  {resp: typeOf[Execution]()},
		"POST /executions/stop":                {body: typeOf[ExecutionStopManyRequest](), resp: typeOf[ExecutionStopManyResult]()},
		"GET /executions/{executionId}/tags":   {resp: typeOf[[]Tag]()},
		"PUT /executions/{executionId}/tags":   {body: typeOf[[]TagRef](), resp: typeOf[[]Tag]()},
		// Credentials (9)
		"GET /credentials":                             {resp: typeOf[Page[Credential]]()},
		"POST /credentials":                            {body: typeOf[CredentialCreate](), resp: typeOf[Credential]()},
		"GET /credentials/{credentialId}":              {resp: typeOf[Credential]()},
		"PATCH /credentials/{credentialId}":            {body: typeOf[CredentialUpdate](), resp: typeOf[Credential]()},
		"DELETE /credentials/{credentialId}":           {resp: typeOf[Credential]()},
		"GET /credentials/schema/{credentialTypeName}": {resp: typeOf[CredentialSchema]()},
		"POST /credentials/{credentialId}/test":        {resp: typeOf[CredentialTestResult]()},
		"PUT /credentials/{credentialId}/transfer":     {body: typeOf[TransferRequest]()},
		"GET /credentials/{credentialId}/dependencies": {resp: typeOf[DependencyList]()},
		// DataTables (16)
		"GET /data-tables":                                     {resp: typeOf[Page[DataTable]]()},
		"POST /data-tables":                                    {body: typeOf[DataTableCreate](), resp: typeOf[DataTable]()},
		"GET /data-tables/{dataTableId}":                       {resp: typeOf[DataTable]()},
		"PATCH /data-tables/{dataTableId}":                     {body: typeOf[DataTableUpdate](), resp: typeOf[DataTable]()},
		"DELETE /data-tables/{dataTableId}":                    {},
		"GET /data-tables/{dataTableId}/dependencies":          {resp: typeOf[DependencyList]()},
		"GET /data-tables/{dataTableId}/columns":               {resp: typeOf[[]DataTableColumn]()},
		"POST /data-tables/{dataTableId}/columns":              {body: typeOf[DataTableColumnCreate](), resp: typeOf[DataTableColumn]()},
		"PATCH /data-tables/{dataTableId}/columns/{columnId}":  {body: typeOf[DataTableColumnUpdate](), resp: typeOf[DataTableColumn]()},
		"DELETE /data-tables/{dataTableId}/columns/{columnId}": {},
		"GET /data-tables/{dataTableId}/rows":                  {resp: typeOf[Page[DataTableRow]]()},
		"POST /data-tables/{dataTableId}/rows":                 {body: typeOf[DataTableRowsInsertRequest](), resp: typeOf[DataTableRowsInsertResult]()},
		"POST /data-tables/{dataTableId}/rows/upsert":          {body: typeOf[DataTableRowsMutationRequest](), resp: typeOf[DataTableRowsMutationResult]()},
		"PATCH /data-tables/{dataTableId}/rows/update":         {body: typeOf[DataTableRowsMutationRequest](), resp: typeOf[DataTableRowsMutationResult]()},
		"DELETE /data-tables/{dataTableId}/rows/delete":        {resp: typeOf[DataTableRowsMutationResult]()},
		"DELETE /data-tables/{dataTableId}/rows/clear":         {resp: typeOf[DataTableClearResult]()},
		// Users (5)
		"GET /users":                 {resp: typeOf[Page[User]]()},
		"POST /users":                {body: typeOf[[]UserCreateItem](), resp: typeOf[[]UserCreateResult]()},
		"GET /users/{userId}":        {resp: typeOf[User]()},
		"DELETE /users/{userId}":     {},
		"PATCH /users/{userId}/role": {body: typeOf[UserRoleChangeRequest]()},
		// Projects & Folders (13)
		"GET /projects":                                   {resp: typeOf[Page[Project]]()},
		"POST /projects":                                  {body: typeOf[Project](), resp: typeOf[Project]()},
		"PUT /projects/{projectId}":                       {body: typeOf[Project]()},
		"DELETE /projects/{projectId}":                    {},
		"GET /projects/{projectId}/users":                 {resp: typeOf[Page[User]]()},
		"POST /projects/{projectId}/users":                {body: typeOf[ProjectAddUsersRequest]()},
		"PATCH /projects/{projectId}/users/{userId}":      {body: typeOf[ProjectUserRoleRequest]()},
		"DELETE /projects/{projectId}/users/{userId}":     {},
		"GET /projects/{projectId}/folders":               {resp: typeOf[FolderList]()},
		"POST /projects/{projectId}/folders":              {body: typeOf[FolderUpsert](), resp: typeOf[Folder]()},
		"GET /projects/{projectId}/folders/{folderId}":    {resp: typeOf[Folder]()},
		"PATCH /projects/{projectId}/folders/{folderId}":  {body: typeOf[FolderUpsert](), resp: typeOf[Folder]()},
		"DELETE /projects/{projectId}/folders/{folderId}": {},
		// Tags (5)
		"GET /tags":            {resp: typeOf[Page[Tag]]()},
		"POST /tags":           {body: typeOf[Tag](), resp: typeOf[Tag]()},
		"GET /tags/{tagId}":    {resp: typeOf[Tag]()},
		"PUT /tags/{tagId}":    {body: typeOf[Tag](), resp: typeOf[Tag]()},
		"DELETE /tags/{tagId}": {resp: typeOf[Tag]()},
		// Variables (4)
		"GET /variables":         {resp: typeOf[Page[Variable]]()},
		"POST /variables":        {body: typeOf[Variable]()},
		"PUT /variables/{id}":    {body: typeOf[Variable]()},
		"DELETE /variables/{id}": {},
		// Audit (1)
		"POST /audit": {body: typeOf[AuditRequest](), resp: typeOf[AuditReport]()},
		// SourceControl (3)
		"GET /source-control/status": {resp: typeOf[SourceControlStatusResponse]()},
		"POST /source-control/pull":  {body: typeOf[SourceControlPullRequest](), resp: typeOf[[]SourceControlFileStatus]()},
		"POST /source-control/push":  {body: typeOf[SourceControlPushRequest](), resp: typeOf[SourceControlStatusResponse]()},
		// CommunityPackages (4)
		"GET /community-packages":           {resp: typeOf[[]CommunityPackage]()},
		"POST /community-packages":          {body: typeOf[CommunityPackageInstallRequest](), resp: typeOf[CommunityPackage]()},
		"PATCH /community-packages/{name}":  {body: typeOf[CommunityPackageUpdateRequest](), resp: typeOf[CommunityPackage]()},
		"DELETE /community-packages/{name}": {},
		// N8nPackages (3)
		"POST /n8n-packages/export":           {body: typeOf[PackageExportRequest]()},
		"POST /n8n-packages/import":           {resp: typeOf[PackageImportResult]()},
		"POST /n8n-packages/import-selection": {resp: typeOf[PackageImportResult]()},
		// Insights & Discover (2)
		"GET /insights/summary": {resp: typeOf[InsightsSummary]()},
		"GET /discover":         {resp: typeOf[DiscoverResponse]()},
		// Agents (14)
		"GET /agents":                                          {resp: typeOf[Page[Agent]]()},
		"POST /agents":                                         {body: typeOf[AgentCreate](), resp: typeOf[Agent]()},
		"GET /agents/{agentId}":                                {resp: typeOf[Agent]()},
		"PUT /agents/{agentId}":                                {body: typeOf[Agent](), resp: typeOf[Agent]()},
		"DELETE /agents/{agentId}":                             {resp: typeOf[Agent]()},
		"POST /agents/{agentId}/archive":                       {resp: typeOf[Agent]()},
		"POST /agents/{agentId}/unarchive":                     {resp: typeOf[Agent]()},
		"POST /agents/{agentId}/publish":                       {body: typeOf[AgentPublishRequest](), resp: typeOf[Agent]()},
		"POST /agents/{agentId}/unpublish":                     {resp: typeOf[Agent]()},
		"POST /agents/{agentId}/run":                           {body: typeOf[AgentRunRequest](), resp: typeOf[AgentRunResponse]()},
		"GET /agents/{agentId}/executions":                     {resp: typeOf[Page[AgentExecution]]()},
		"POST /agents/{agentId}/executions/{executionId}/stop": {resp: typeOf[AgentStopExecutionResponse]()},
		"GET /agents/{agentId}/versions":                       {resp: typeOf[Page[AgentVersion]]()},
		"GET /agents/{agentId}/versions/{versionId}":           {resp: typeOf[AgentVersion]()},
		// Skills (5)
		"GET /skills":              {resp: typeOf[Page[Skill]]()},
		"POST /skills":             {body: typeOf[Skill](), resp: typeOf[Skill]()},
		"GET /skills/{skillId}":    {resp: typeOf[Skill]()},
		"PUT /skills/{skillId}":    {body: typeOf[Skill](), resp: typeOf[Skill]()},
		"DELETE /skills/{skillId}": {},
		// AI Preferences (5)
		"GET /ai-preferences":                     {resp: typeOf[Page[AIPreference]]()},
		"POST /ai-preferences":                    {body: typeOf[AIPreference](), resp: typeOf[AIPreference]()},
		"GET /ai-preferences/{aiPreferenceId}":    {resp: typeOf[AIPreference]()},
		"PUT /ai-preferences/{aiPreferenceId}":    {body: typeOf[AIPreference](), resp: typeOf[AIPreference]()},
		"DELETE /ai-preferences/{aiPreferenceId}": {},
		// Execution Limits (19)
		"GET /execution-limits/instance":                        {resp: typeOf[InstanceExecutionLimit]()},
		"PUT /execution-limits/instance":                        {body: typeOf[InstanceExecutionLimit](), resp: typeOf[InstanceExecutionLimit]()},
		"GET /execution-limits/instance/usage":                  {resp: typeOf[ExecutionLimitUsage]()},
		"GET /execution-limits/policies":                        {resp: typeOf[Page[ExecutionLimitPolicy]]()},
		"POST /execution-limits/policies":                       {body: typeOf[ExecutionLimitPolicy](), resp: typeOf[ExecutionLimitPolicy]()},
		"GET /execution-limits/policies/{policyId}":             {resp: typeOf[ExecutionLimitPolicy]()},
		"PATCH /execution-limits/policies/{policyId}":           {body: typeOf[ExecutionLimitPolicy](), resp: typeOf[ExecutionLimitPolicy]()},
		"DELETE /execution-limits/policies/{policyId}":          {},
		"POST /execution-limits/policies/{policyId}/duplicate":  {body: typeOf[ExecutionLimitPolicyDuplicateRequest](), resp: typeOf[ExecutionLimitPolicy]()},
		"GET /execution-limits/policies/{policyId}/projects":    {resp: typeOf[Page[ExecutionLimitPolicyProject]]()},
		"POST /execution-limits/policies/{policyId}/projects":   {body: typeOf[ExecutionLimitPolicyProjectsRequest]()},
		"DELETE /execution-limits/policies/{policyId}/projects": {},
		"GET /execution-limits/projects/usage":                  {resp: typeOf[Page[ExecutionLimitUsage]]()},
		"GET /execution-limits/projects/{projectId}":            {resp: typeOf[ProjectExecutionLimit]()},
		"PUT /execution-limits/projects/{projectId}":            {body: typeOf[ProjectExecutionLimit](), resp: typeOf[ProjectExecutionLimit]()},
		"DELETE /execution-limits/projects/{projectId}":         {},
		"GET /execution-limits/projects/{projectId}/usage":      {resp: typeOf[ExecutionLimitUsage]()},
		"GET /execution-limits/scopes/{scope}":                  {resp: typeOf[ExecutionLimitScopePolicy]()},
		"PUT /execution-limits/scopes/{scope}":                  {body: typeOf[ExecutionLimitScopePolicy](), resp: typeOf[ExecutionLimitScopePolicy]()},
		// Policies (22)
		"GET /node-type-policies/instance":                           {resp: typeOf[PolicyEffective]()},
		"PUT /node-type-policies/instance":                           {body: typeOf[PolicyEffective](), resp: typeOf[PolicyEffective]()},
		"GET /node-type-policies/policies":                           {resp: typeOf[Page[PolicyDocument]]()},
		"POST /node-type-policies/policies":                          {body: typeOf[PolicyDocument](), resp: typeOf[PolicyDocumentWriteResult]()},
		"GET /node-type-policies/policies/{policyId}":                {resp: typeOf[PolicyDocument]()},
		"PUT /node-type-policies/policies/{policyId}":                {body: typeOf[PolicyDocument](), resp: typeOf[PolicyDocumentWriteResult]()},
		"DELETE /node-type-policies/policies/{policyId}":             {},
		"GET /node-type-policies/projects/{projectId}":               {resp: typeOf[PolicyEffective]()},
		"PUT /node-type-policies/projects/{projectId}":               {body: typeOf[PolicyEffective](), resp: typeOf[PolicyEffective]()},
		"GET /node-type-policies/scopes/{scopeId}/attachments":       {resp: typeOf[PolicyAttachments]()},
		"PUT /node-type-policies/scopes/{scopeId}/attachments":       {body: typeOf[PolicyAttachments](), resp: typeOf[PolicyAttachments]()},
		"GET /credential-type-policies/instance":                     {resp: typeOf[PolicyEffective]()},
		"PUT /credential-type-policies/instance":                     {body: typeOf[PolicyEffective](), resp: typeOf[PolicyEffective]()},
		"GET /credential-type-policies/policies":                     {resp: typeOf[Page[PolicyDocument]]()},
		"POST /credential-type-policies/policies":                    {body: typeOf[PolicyDocument](), resp: typeOf[PolicyDocumentWriteResult]()},
		"GET /credential-type-policies/policies/{policyId}":          {resp: typeOf[PolicyDocument]()},
		"PUT /credential-type-policies/policies/{policyId}":          {body: typeOf[PolicyDocument](), resp: typeOf[PolicyDocumentWriteResult]()},
		"DELETE /credential-type-policies/policies/{policyId}":       {},
		"GET /credential-type-policies/projects/{projectId}":         {resp: typeOf[PolicyEffective]()},
		"PUT /credential-type-policies/projects/{projectId}":         {body: typeOf[PolicyEffective](), resp: typeOf[PolicyEffective]()},
		"GET /credential-type-policies/scopes/{scopeId}/attachments": {resp: typeOf[PolicyAttachments]()},
		"PUT /credential-type-policies/scopes/{scopeId}/attachments": {body: typeOf[PolicyAttachments](), resp: typeOf[PolicyAttachments]()},
		// Settings (22)
		"GET /settings/rate-limits":                                      {resp: typeOf[RateLimitSettings]()},
		"PUT /settings/rate-limits":                                      {body: typeOf[RateLimitSettings](), resp: typeOf[RateLimitSettings]()},
		"GET /settings/security-policy":                                  {resp: typeOf[SecurityPolicy]()},
		"PUT /settings/security-policy":                                  {body: typeOf[SecurityPolicy](), resp: typeOf[SecurityPolicy]()},
		"GET /settings/ldap":                                             {resp: typeOf[LDAPConfiguration]()},
		"PUT /settings/ldap":                                             {body: typeOf[LDAPConfiguration](), resp: typeOf[LDAPConfiguration]()},
		"GET /settings/ldap/sync":                                        {resp: typeOf[Page[LDAPSyncRun]]()},
		"POST /settings/ldap/sync":                                       {body: typeOf[LDAPSyncRequest](), resp: typeOf[LDAPSyncRun]()},
		"GET /settings/otel":                                             {resp: typeOf[OTelSettings]()},
		"PUT /settings/otel":                                             {body: typeOf[OTelSettings](), resp: typeOf[OTelSettings]()},
		"POST /settings/otel/test-trace":                                 {body: typeOf[OTelTestTraceRequest](), resp: typeOf[OTelTestTraceResult]()},
		"GET /settings/sso/oidc":                                         {resp: typeOf[OIDCConfiguration]()},
		"PUT /settings/sso/oidc":                                         {body: typeOf[OIDCConfiguration](), resp: typeOf[OIDCConfiguration]()},
		"GET /settings/sso/saml":                                         {resp: typeOf[SAMLConfiguration]()},
		"PUT /settings/sso/saml":                                         {body: typeOf[SAMLConfiguration](), resp: typeOf[SAMLConfiguration]()},
		"GET /settings/log-streaming/destinations":                       {resp: typeOf[LogStreamingDestinationsResponse]()},
		"POST /settings/log-streaming/destinations":                      {body: typeOf[LogStreamingDestination](), resp: typeOf[LogStreamingDestination]()},
		"GET /settings/log-streaming/destinations/{destinationId}":       {resp: typeOf[LogStreamingDestination]()},
		"PUT /settings/log-streaming/destinations/{destinationId}":       {body: typeOf[LogStreamingDestination](), resp: typeOf[LogStreamingDestination]()},
		"DELETE /settings/log-streaming/destinations/{destinationId}":    {resp: typeOf[LogStreamingDestination]()},
		"POST /settings/log-streaming/destinations/{destinationId}/test": {resp: typeOf[LogStreamingTestResult]()},
		"GET /settings/log-streaming/event-types":                        {resp: typeOf[LogStreamingEventTypesResponse]()},
		// Roles & Mapping Rules (10)
		"GET /roles":                                        {resp: typeOf[RolesListResponse]()},
		"POST /roles":                                       {body: typeOf[Role](), resp: typeOf[Role]()},
		"GET /roles/{roleSlug}":                             {resp: typeOf[Role]()},
		"PUT /roles/{roleSlug}":                             {body: typeOf[RoleUpdate](), resp: typeOf[Role]()},
		"DELETE /roles/{roleSlug}":                          {resp: typeOf[Role]()},
		"GET /role-mapping-rules":                           {resp: typeOf[Page[RoleMappingRule]]()},
		"POST /role-mapping-rules":                          {body: typeOf[RoleMappingRule](), resp: typeOf[RoleMappingRule]()},
		"PATCH /role-mapping-rules/{roleMappingRuleId}":     {body: typeOf[RoleMappingRuleUpdate](), resp: typeOf[RoleMappingRule]()},
		"DELETE /role-mapping-rules/{roleMappingRuleId}":    {resp: typeOf[RoleMappingRule]()},
		"POST /role-mapping-rules/{roleMappingRuleId}/move": {body: typeOf[RoleMappingRuleMoveRequest](), resp: typeOf[RoleMappingRule]()},
		// Promotions (33)
		"GET /promotions/environments":                                                         {resp: typeOf[Page[PromotionEnvironment]]()},
		"POST /promotions/environments":                                                        {body: typeOf[PromotionEnvironment](), resp: typeOf[PromotionEnvironment]()},
		"GET /promotions/environments/{promotionEnvironmentId}":                                {resp: typeOf[PromotionEnvironment]()},
		"PUT /promotions/environments/{promotionEnvironmentId}":                                {body: typeOf[PromotionEnvironment](), resp: typeOf[PromotionEnvironment]()},
		"DELETE /promotions/environments/{promotionEnvironmentId}":                             {},
		"POST /promotions/environments/{promotionEnvironmentId}/apply":                         {body: typeOf[PromotionApplyRequest](), resp: typeOf[PromotionApplyResult]()},
		"POST /promotions/environments/{promotionEnvironmentId}/apply/continue":                {body: typeOf[PromotionApplyRequest](), resp: typeOf[PromotionApplyResult]()},
		"GET /promotions/environments/{promotionEnvironmentId}/changes":                        {resp: typeOf[PromotionChangesResponse]()},
		"POST /promotions/environments/{promotionEnvironmentId}/changes/details":               {body: typeOf[PromotionChangeDetailsRequest](), resp: typeOf[PromotionResourceDetailsResponse]()},
		"POST /promotions/environments/{promotionEnvironmentId}/connect":                       {resp: typeOf[PromotionCheckoutStatus]()},
		"POST /promotions/environments/{promotionEnvironmentId}/disconnect":                    {resp: typeOf[PromotionCheckoutStatus]()},
		"GET /promotions/environments/{promotionEnvironmentId}/missing-projects":               {resp: typeOf[PromotionMissingProjectsResponse]()},
		"GET /promotions/environments/{promotionEnvironmentId}/projects":                       {resp: typeOf[PromotionEnvironmentProjectsResponse]()},
		"POST /promotions/environments/{promotionEnvironmentId}/projects/{projectId}":          {resp: typeOf[PromotionEnvironmentProjectBinding]()},
		"DELETE /promotions/environments/{promotionEnvironmentId}/projects/{projectId}":        {},
		"POST /promotions/environments/{promotionEnvironmentId}/promote":                       {body: typeOf[PromotionPromoteRequest](), resp: typeOf[PromotionPromoteResult]()},
		"GET /promotions/environments/{promotionEnvironmentId}/promote/check":                  {resp: typeOf[PromotionPromoteCheckResponse]()},
		"POST /promotions/projects/{projectId}/apply":                                          {body: typeOf[PromotionApplyRequest](), resp: typeOf[PromotionApplyResult]()},
		"POST /promotions/projects/{projectId}/apply/continue":                                 {body: typeOf[PromotionApplyRequest](), resp: typeOf[PromotionApplyResult]()},
		"GET /promotions/projects/{projectId}/changes/{direction}":                             {resp: typeOf[PromotionChangesResponse]()},
		"POST /promotions/projects/{projectId}/changes/{direction}/details":                    {body: typeOf[PromotionChangeDetailsRequest](), resp: typeOf[PromotionResourceDetailsResponse]()},
		"POST /promotions/projects/{projectId}/promote":                                        {body: typeOf[PromotionPromoteRequest](), resp: typeOf[PromotionPromoteResult]()},
		"GET /promotions/providers":                                                            {resp: typeOf[Page[PromotionProvider]]()},
		"POST /promotions/providers":                                                           {body: typeOf[PromotionProviderCreate](), resp: typeOf[PromotionProviderCreateResponse]()},
		"GET /promotions/providers/{promotionProviderId}":                                      {resp: typeOf[PromotionProvider]()},
		"PUT /promotions/providers/{promotionProviderId}":                                      {body: typeOf[PromotionProviderUpdate](), resp: typeOf[PromotionProvider]()},
		"DELETE /promotions/providers/{promotionProviderId}":                                   {},
		"GET /promotions/providers/{promotionProviderId}/repositories":                         {resp: typeOf[Page[PromotionRepository]]()},
		"GET /promotions/providers/{promotionProviderId}/repositories/{repositoryId}/branches": {resp: typeOf[Page[PromotionBranch]]()},
		"GET /promotions/reviews":                                                              {resp: typeOf[Page[PromotionReview]]()},
		"GET /promotions/reviews/{promotionReviewId}":                                          {resp: typeOf[PromotionReview]()},
		"GET /promotions/settings":                                                             {resp: typeOf[PromotionSettings]()},
		"PATCH /promotions/settings":                                                           {body: typeOf[PromotionSettings](), resp: typeOf[PromotionSettings]()},
	}

	// Narrow, field-by-field exceptions for polymorphic DataTable row results
	// decoded via custom UnmarshalJSON into DataTableRow.
	exceptions := map[string]string{
		"POST /data-tables/{dataTableId}/rows resp:id":                   "Decoded via custom UnmarshalJSON into DataTableRowsInsertResult.Rows.",
		"POST /data-tables/{dataTableId}/rows resp:createdAt":            "Decoded via custom UnmarshalJSON into DataTableRowsInsertResult.Rows.",
		"POST /data-tables/{dataTableId}/rows resp:updatedAt":            "Decoded via custom UnmarshalJSON into DataTableRowsInsertResult.Rows.",
		"POST /data-tables/{dataTableId}/rows/upsert resp:id":            "Decoded via custom UnmarshalJSON into DataTableRowsMutationResult.Rows.",
		"POST /data-tables/{dataTableId}/rows/upsert resp:createdAt":     "Decoded via custom UnmarshalJSON into DataTableRowsMutationResult.Rows.",
		"POST /data-tables/{dataTableId}/rows/upsert resp:updatedAt":     "Decoded via custom UnmarshalJSON into DataTableRowsMutationResult.Rows.",
		"POST /data-tables/{dataTableId}/rows/upsert resp:dryRunState":   "Decoded via custom UnmarshalJSON into DataTableRowsMutationResult.Rows.",
		"PATCH /data-tables/{dataTableId}/rows/update resp:id":           "Decoded via custom UnmarshalJSON into DataTableRowsMutationResult.Rows.",
		"PATCH /data-tables/{dataTableId}/rows/update resp:createdAt":    "Decoded via custom UnmarshalJSON into DataTableRowsMutationResult.Rows.",
		"PATCH /data-tables/{dataTableId}/rows/update resp:updatedAt":    "Decoded via custom UnmarshalJSON into DataTableRowsMutationResult.Rows.",
		"PATCH /data-tables/{dataTableId}/rows/update resp:dryRunState":  "Decoded via custom UnmarshalJSON into DataTableRowsMutationResult.Rows.",
		"DELETE /data-tables/{dataTableId}/rows/delete resp:id":          "Decoded via custom UnmarshalJSON into DataTableRowsMutationResult.Rows.",
		"DELETE /data-tables/{dataTableId}/rows/delete resp:createdAt":   "Decoded via custom UnmarshalJSON into DataTableRowsMutationResult.Rows.",
		"DELETE /data-tables/{dataTableId}/rows/delete resp:updatedAt":   "Decoded via custom UnmarshalJSON into DataTableRowsMutationResult.Rows.",
		"DELETE /data-tables/{dataTableId}/rows/delete resp:dryRunState": "Decoded via custom UnmarshalJSON into DataTableRowsMutationResult.Rows.",
	}

	var opKeys []string
	for p, methods := range doc.Paths {
		for m := range methods {
			switch strings.ToLower(m) {
			case "get", "post", "put", "patch", "delete":
				opKeys = append(opKeys, strings.ToUpper(m)+" "+p)
			}
		}
	}
	sort.Strings(opKeys)
	if len(opKeys) != 227 {
		t.Fatalf("OpenAPI operation count = %d, want 227", len(opKeys))
	}

	var failures []string
	checkSchemaAgainstType := func(opKey, kind string, sc *openAPISchema, gt reflect.Type) {
		props := collectSchemaProps(&doc, sc, nil)
		if len(props) == 0 {
			return
		}
		if gt == nil {
			failures = append(failures, fmt.Sprintf("%s: missing Go %s type for %d schema fields", opKey, kind, len(props)))
			return
		}
		fields := goStructJSONFields(gt)
		for name, sub := range props {
			if exceptions[opKey+" "+kind+":"+name] != "" {
				continue
			}
			ft, ok := fields[name]
			if !ok {
				failures = append(failures, fmt.Sprintf("%s: %s field %q missing from %s", opKey, kind, name, gt))
				continue
			}
			subProps := collectSchemaProps(&doc, sub, nil)
			if len(subProps) > 0 && isRawGoType(ft) {
				failures = append(failures, fmt.Sprintf("%s: %s field %q uses raw type %s despite schema defining %d properties", opKey, kind, name, ft, len(subProps)))
			}
		}
	}

	for _, opKey := range opKeys {
		parts := strings.SplitN(opKey, " ", 2)
		op := doc.Paths[parts[1]][strings.ToLower(parts[0])]
		c, ok := contracts[opKey]
		if !ok {
			failures = append(failures, fmt.Sprintf("%s: missing from contract map", opKey))
			continue
		}
		if op.RequestBody != nil {
			if media, ok := op.RequestBody.Content["application/json"]; ok && media.Schema != nil {
				checkSchemaAgainstType(opKey, "body", media.Schema, c.body)
			}
		}
		for code, resp := range op.Responses {
			if !strings.HasPrefix(code, "2") {
				continue
			}
			if media, ok := resp.Content["application/json"]; ok && media.Schema != nil {
				checkSchemaAgainstType(opKey, "resp", media.Schema, c.resp)
			}
		}
	}

	if len(failures) > 0 {
		t.Fatalf("OpenAPI reflection contract failures (%d):\n%s", len(failures), strings.Join(failures, "\n"))
	}
}

// TestAllResponseTypesAcceptNullFields verifies via reflection that every
// public response struct in package n8n decodes cleanly when every JSON field
// is set to JSON null, and that custom UnmarshalJSON implementations accept
// top-level JSON null.
func TestAllResponseTypesAcceptNullFields(t *testing.T) {
	t.Parallel()

	responseTypes := []reflect.Type{
		typeOf[Workflow](),
		typeOf[WorkflowVersion](),
		typeOf[WorkflowPublicationStatus](),
		typeOf[WorkflowTestRun](),
		typeOf[WorkflowTestCase](),
		typeOf[Execution](),
		typeOf[ExecutionStopManyResult](),
		typeOf[Credential](),
		typeOf[CredentialSchema](),
		typeOf[CredentialTestResult](),
		typeOf[DependencyList](),
		typeOf[DataTable](),
		typeOf[DataTableColumn](),
		typeOf[DataTableRow](),
		typeOf[DataTableRowsInsertResult](),
		typeOf[DataTableRowsMutationResult](),
		typeOf[DataTableClearResult](),
		typeOf[User](),
		typeOf[UserCreateResult](),
		typeOf[Project](),
		typeOf[Folder](),
		typeOf[FolderList](),
		typeOf[Tag](),
		typeOf[Variable](),
		typeOf[AuditReport](),
		typeOf[SourceControlFileStatus](),
		typeOf[SourceControlStatusResponse](),
		typeOf[CommunityPackage](),
		typeOf[PackageImportResult](),
		typeOf[InsightsSummary](),
		typeOf[DiscoverResponse](),
		typeOf[Agent](),
		typeOf[AgentRunResponse](),
		typeOf[AgentExecution](),
		typeOf[AgentStopExecutionResponse](),
		typeOf[AgentVersion](),
		typeOf[Skill](),
		typeOf[AIPreference](),
		typeOf[InstanceExecutionLimit](),
		typeOf[ExecutionLimitUsage](),
		typeOf[ExecutionLimitPolicy](),
		typeOf[ExecutionLimitPolicyProject](),
		typeOf[ProjectExecutionLimit](),
		typeOf[ExecutionLimitScopePolicy](),
		typeOf[PolicyEffective](),
		typeOf[PolicyDocument](),
		typeOf[PolicyDocumentWriteResult](),
		typeOf[PolicyAttachments](),
		typeOf[RateLimitSettings](),
		typeOf[SecurityPolicy](),
		typeOf[LDAPConfiguration](),
		typeOf[LDAPSyncRun](),
		typeOf[OTelSettings](),
		typeOf[OTelTestTraceResult](),
		typeOf[OIDCConfiguration](),
		typeOf[SAMLConfiguration](),
		typeOf[LogStreamingDestination](),
		typeOf[LogStreamingDestinationsResponse](),
		typeOf[LogStreamingTestResult](),
		typeOf[LogStreamingEventTypesResponse](),
		typeOf[Role](),
		typeOf[RolesListResponse](),
		typeOf[RoleMappingRule](),
		typeOf[PromotionEnvironment](),
		typeOf[PromotionProvider](),
		typeOf[PromotionProviderCreateResponse](),
		typeOf[PromotionRepository](),
		typeOf[PromotionBranch](),
		typeOf[PromotionCheckoutStatus](),
		typeOf[PromotionMissingProjectsResponse](),
		typeOf[PromotionEnvironmentProjectsResponse](),
		typeOf[PromotionEnvironmentProjectBinding](),
		typeOf[PromotionChangesResponse](),
		typeOf[PromotionResourceDetailsResponse](),
		typeOf[PromotionApplyResult](),
		typeOf[PromotionPromoteResult](),
		typeOf[PromotionPromoteCheckResponse](),
		typeOf[PromotionReview](),
		typeOf[PromotionSettings](),
	}

	for _, rt := range responseTypes {
		// 1. Top-level JSON null
		vNull := reflect.New(rt).Interface()
		if err := json.Unmarshal([]byte("null"), vNull); err != nil {
			t.Fatalf("Unmarshal(null) into %s failed: %v", rt.Name(), err)
		}

		// 2. JSON object with every field set to null (skip types whose wire format is non-object, e.g. bool/array)
		fields := goStructJSONFields(rt)
		if len(fields) == 0 {
			continue
		}
		nullMap := make(map[string]any, len(fields))
		for k := range fields {
			nullMap[k] = nil
		}
		payload, err := json.Marshal(nullMap)
		if err != nil {
			t.Fatalf("Marshal null map for %s: %v", rt.Name(), err)
		}
		vObj := reflect.New(rt).Interface()
		if err := json.Unmarshal(payload, vObj); err != nil {
			t.Fatalf("Unmarshal(all-null fields) into %s failed: %v\npayload: %s", rt.Name(), err, string(payload))
		}
	}
}

// TestRealisticDocumentationPayloads decodes realistic fictitious payloads
// matching the official n8n API documentation format.
func TestRealisticDocumentationPayloads(t *testing.T) {
	t.Parallel()

	wfJSON := `{
		"id": "2tUt1wbLX592dmUB",
		"name": "Order Sync",
		"active": true,
		"isArchived": false,
		"createdAt": "2026-12-31T08:22:33.000Z",
		"updatedAt": "2026-12-31T08:22:33.000Z",
		"nodes": [
			{"id":"n1","name":"Webhook","type":"n8n-nodes-base.webhook","typeVersion":2,"position":[250,300],"parameters":{"path":"orders"}}
		],
		"connections": {},
		"settings": {
			"executionOrder": "v1",
			"saveExecutionProgress": "DEFAULT",
			"saveManualExecutions": true,
			"timezone": "America/Sao_Paulo"
		},
		"tags": [{"id":"t1","name":"production"}]
	}`
	var wf Workflow
	if err := json.Unmarshal([]byte(wfJSON), &wf); err != nil {
		t.Fatalf("Unmarshal realistic Workflow: %v", err)
	}
	if wf.ID != "2tUt1wbLX592dmUB" || !wf.Settings.SaveExecutionProgress.IsDefault || !wf.Settings.SaveManualExecutions.Bool {
		t.Fatalf("unexpected Workflow: %+v settings=%+v", wf, wf.Settings)
	}

	// Execution ID as string (GET) and as number (DELETE)
	var exStr, exNum Execution
	if err := json.Unmarshal([]byte(`{"id":"1042","finished":true,"mode":"webhook","status":"success","workflowId":"2tUt1wbLX592dmUB"}`), &exStr); err != nil {
		t.Fatalf("Unmarshal Execution string ID: %v", err)
	}
	if err := json.Unmarshal([]byte(`{"id":1042,"finished":true,"mode":"webhook","status":"success","workflowId":"2tUt1wbLX592dmUB"}`), &exNum); err != nil {
		t.Fatalf("Unmarshal Execution numeric ID: %v", err)
	}
	if exStr.ID != "1042" || exNum.ID != "1042" {
		t.Fatalf("FlexID mismatch: str=%q num=%q", exStr.ID, exNum.ID)
	}

	// DataTableRow preserves dynamic columns alongside typed metadata
	var row DataTableRow
	if err := json.Unmarshal([]byte(`{"id":7,"customer":"Acme","amount":42,"createdAt":"2026-12-31T08:22:33.000Z"}`), &row); err != nil {
		t.Fatalf("Unmarshal DataTableRow: %v", err)
	}
	if row.ID != 7 || row.Values["customer"] != "Acme" {
		t.Fatalf("unexpected DataTableRow: %+v", row)
	}
}
