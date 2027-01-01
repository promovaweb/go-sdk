package n8n

import (
	"context"
	"net/http"
	"strings"
	"testing"
)

// TestAgentsSkillsAIPreferencesAndExecutionLimits exercises all 43 operations
// across Agents (14), Skills (5), AIPreferences (5), and ExecutionLimits (19).
func TestAgentsSkillsAIPreferencesAndExecutionLimits(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	c := newStubClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		p := r.URL.Path
		switch {
		case r.Method == http.MethodDelete && (strings.HasPrefix(p, "/api/v1/skills/") || strings.HasPrefix(p, "/api/v1/ai-preferences/") || strings.HasPrefix(p, "/api/v1/execution-limits/")):
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodPost && strings.HasSuffix(p, "/projects"):
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodGet && (p == "/api/v1/agents" || p == "/api/v1/skills" || p == "/api/v1/ai-preferences" ||
			p == "/api/v1/execution-limits/policies" || p == "/api/v1/execution-limits/projects/usage" ||
			strings.HasSuffix(p, "/executions") || strings.HasSuffix(p, "/versions") || strings.HasSuffix(p, "/projects")):
			_, _ = w.Write([]byte(`{"data":[{"id":"1","name":"item"}]}`))
		default:
			_, _ = w.Write([]byte(`{"id":"1","name":"ok","executionId":"e1","status":"success"}`))
		}
	})

	// Agents (14)
	if _, _, err := c.Agents.List(ctx, AgentListOptions{ProjectID: "p1"}); err != nil {
		t.Fatalf("Agents.List: %v", err)
	}
	for _, err := range c.Agents.All(ctx, AgentListOptions{}) {
		if err != nil {
			t.Fatalf("Agents.All: %v", err)
		}
	}
	if _, _, err := c.Agents.Create(ctx, AgentCreate{Name: "A"}); err != nil {
		t.Fatalf("Agents.Create: %v", err)
	}
	if _, _, err := c.Agents.Get(ctx, "a1"); err != nil {
		t.Fatalf("Agents.Get: %v", err)
	}
	if _, _, err := c.Agents.Update(ctx, "a1", Agent{Name: "A2"}); err != nil {
		t.Fatalf("Agents.Update: %v", err)
	}
	if _, _, err := c.Agents.Delete(ctx, "a1"); err != nil {
		t.Fatalf("Agents.Delete: %v", err)
	}
	if _, _, err := c.Agents.Archive(ctx, "a1"); err != nil {
		t.Fatalf("Agents.Archive: %v", err)
	}
	if _, _, err := c.Agents.Unarchive(ctx, "a1"); err != nil {
		t.Fatalf("Agents.Unarchive: %v", err)
	}
	if _, _, err := c.Agents.Publish(ctx, "a1", &AgentPublishRequest{VersionID: "v1"}); err != nil {
		t.Fatalf("Agents.Publish: %v", err)
	}
	if _, _, err := c.Agents.Unpublish(ctx, "a1"); err != nil {
		t.Fatalf("Agents.Unpublish: %v", err)
	}
	if _, _, err := c.Agents.Run(ctx, "a1", AgentRunRequest{Message: "hi", SessionID: "s1"}); err != nil {
		t.Fatalf("Agents.Run: %v", err)
	}
	if _, _, err := c.Agents.ListExecutions(ctx, "a1", AgentExecutionListOptions{SessionID: "s1", Status: "success"}); err != nil {
		t.Fatalf("Agents.ListExecutions: %v", err)
	}
	if _, _, err := c.Agents.StopExecution(ctx, "a1", "e1"); err != nil {
		t.Fatalf("Agents.StopExecution: %v", err)
	}
	if _, _, err := c.Agents.ListVersions(ctx, "a1", ListOptions{}); err != nil {
		t.Fatalf("Agents.ListVersions: %v", err)
	}
	if _, _, err := c.Agents.GetVersion(ctx, "a1", "v1"); err != nil {
		t.Fatalf("Agents.GetVersion: %v", err)
	}

	// Skills (5)
	if _, _, err := c.Skills.List(ctx, SkillListOptions{ProjectID: "p1"}); err != nil {
		t.Fatalf("Skills.List: %v", err)
	}
	for _, err := range c.Skills.All(ctx, SkillListOptions{}) {
		if err != nil {
			t.Fatalf("Skills.All: %v", err)
		}
	}
	if _, _, err := c.Skills.Create(ctx, Skill{Name: "S", Description: "D"}); err != nil {
		t.Fatalf("Skills.Create: %v", err)
	}
	if _, _, err := c.Skills.Get(ctx, "s1"); err != nil {
		t.Fatalf("Skills.Get: %v", err)
	}
	if _, _, err := c.Skills.Update(ctx, "s1", Skill{Name: "SkillUpdated"}); err != nil {
		t.Fatalf("Skills.Update: %v", err)
	}
	if _, err := c.Skills.Delete(ctx, "s1"); err != nil {
		t.Fatalf("Skills.Delete: %v", err)
	}

	// AIPreferences (5)
	if _, _, err := c.AIPreferences.List(ctx, AIPreferenceListOptions{Scope: "project", ProjectID: "p1"}); err != nil {
		t.Fatalf("AIPreferences.List: %v", err)
	}
	for _, err := range c.AIPreferences.All(ctx, AIPreferenceListOptions{}) {
		if err != nil {
			t.Fatalf("AIPreferences.All: %v", err)
		}
	}
	if _, _, err := c.AIPreferences.Create(ctx, AIPreference{Scope: "instance", Content: "c"}); err != nil {
		t.Fatalf("AIPreferences.Create: %v", err)
	}
	if _, _, err := c.AIPreferences.Get(ctx, "ap1"); err != nil {
		t.Fatalf("AIPreferences.Get: %v", err)
	}
	if _, _, err := c.AIPreferences.Update(ctx, "ap1", AIPreference{Scope: "instance", Content: "c2"}); err != nil {
		t.Fatalf("AIPreferences.Update: %v", err)
	}
	if _, err := c.AIPreferences.Delete(ctx, "ap1"); err != nil {
		t.Fatalf("AIPreferences.Delete: %v", err)
	}

	// ExecutionLimits (19)
	if _, _, err := c.ExecutionLimits.GetInstanceLimit(ctx); err != nil {
		t.Fatalf("GetInstanceLimit: %v", err)
	}
	if _, _, err := c.ExecutionLimits.PutInstanceLimit(ctx, InstanceExecutionLimit{PeriodUnit: "month", MaxExecutions: Value(1000)}); err != nil {
		t.Fatalf("PutInstanceLimit: %v", err)
	}
	if _, _, err := c.ExecutionLimits.GetInstanceUsage(ctx); err != nil {
		t.Fatalf("GetInstanceUsage: %v", err)
	}
	if _, _, err := c.ExecutionLimits.ListPolicies(ctx, ListOptions{}); err != nil {
		t.Fatalf("ListPolicies: %v", err)
	}
	if _, _, err := c.ExecutionLimits.CreatePolicy(ctx, ExecutionLimitPolicy{Name: "P", PeriodUnit: "day"}); err != nil {
		t.Fatalf("CreatePolicy: %v", err)
	}
	if _, _, err := c.ExecutionLimits.GetPolicy(ctx, "pol1"); err != nil {
		t.Fatalf("GetPolicy: %v", err)
	}
	if _, _, err := c.ExecutionLimits.UpdatePolicy(ctx, "pol1", ExecutionLimitPolicy{Name: "P2", PeriodUnit: "week"}); err != nil {
		t.Fatalf("UpdatePolicy: %v", err)
	}
	if _, err := c.ExecutionLimits.DeletePolicy(ctx, "pol1"); err != nil {
		t.Fatalf("DeletePolicy: %v", err)
	}
	if _, _, err := c.ExecutionLimits.DuplicatePolicy(ctx, "pol1", ExecutionLimitPolicyDuplicateRequest{Name: "Copy"}); err != nil {
		t.Fatalf("DuplicatePolicy: %v", err)
	}
	if _, _, err := c.ExecutionLimits.ListPolicyProjects(ctx, "pol1", ListOptions{}); err != nil {
		t.Fatalf("ListPolicyProjects: %v", err)
	}
	if _, err := c.ExecutionLimits.AssignPolicyProjects(ctx, "pol1", ExecutionLimitPolicyProjectsRequest{ProjectIDs: []string{"p1"}}); err != nil {
		t.Fatalf("AssignPolicyProjects: %v", err)
	}
	if _, err := c.ExecutionLimits.UnassignPolicyProjects(ctx, "pol1", []string{"p1", "p2"}); err != nil {
		t.Fatalf("UnassignPolicyProjects: %v", err)
	}
	if _, _, err := c.ExecutionLimits.ListProjectUsage(ctx, ListOptions{}); err != nil {
		t.Fatalf("ListProjectUsage: %v", err)
	}
	if _, _, err := c.ExecutionLimits.GetProjectLimit(ctx, "p1"); err != nil {
		t.Fatalf("GetProjectLimit: %v", err)
	}
	if _, _, err := c.ExecutionLimits.PutProjectLimit(ctx, "p1", ProjectExecutionLimit{Source: "policy", PolicyID: "pol1"}); err != nil {
		t.Fatalf("PutProjectLimit: %v", err)
	}
	if _, err := c.ExecutionLimits.DeleteProjectLimit(ctx, "p1"); err != nil {
		t.Fatalf("DeleteProjectLimit: %v", err)
	}
	if _, _, err := c.ExecutionLimits.GetProjectUsage(ctx, "p1"); err != nil {
		t.Fatalf("GetProjectUsage: %v", err)
	}
	if _, _, err := c.ExecutionLimits.GetScopePolicy(ctx, "newProjects"); err != nil {
		t.Fatalf("GetScopePolicy: %v", err)
	}
	if _, _, err := c.ExecutionLimits.PutScopePolicy(ctx, "newProjects", ExecutionLimitScopePolicy{PolicyID: Null[string]()}); err != nil {
		t.Fatalf("PutScopePolicy: %v", err)
	}
}

// TestPoliciesSettingsRolesAndPromotions exercises all 87 operations across
// Policies (22), Settings (22), Roles (10), and Promotions (33).
func TestPoliciesSettingsRolesAndPromotions(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	boolTrue := true
	c := newStubClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		p := r.URL.Path
		switch {
		case r.Method == http.MethodDelete && (strings.Contains(p, "-type-policies/policies/") || strings.HasPrefix(p, "/api/v1/promotions/")):
			w.WriteHeader(http.StatusNoContent)
		case p == "/api/v1/settings/log-streaming/event-types":
			_, _ = w.Write([]byte(`{"data":["n8n.workflow.started"]}`))
		case p == "/api/v1/roles" && r.Method == http.MethodGet:
			_, _ = w.Write([]byte(`{"global":[],"project":[]}`))
		case p == "/api/v1/settings/ldap/sync":
			if r.Method == http.MethodGet {
				_, _ = w.Write([]byte(`{"data":[{"id":1,"runMode":"dry","status":"success"}]}`))
			} else {
				_, _ = w.Write([]byte(`{"id":1,"runMode":"dry","status":"success"}`))
			}
		case r.Method == http.MethodGet && (strings.HasSuffix(p, "/policies") ||
			p == "/api/v1/settings/log-streaming/destinations" || p == "/api/v1/role-mapping-rules" ||
			p == "/api/v1/promotions/environments" || p == "/api/v1/promotions/providers" ||
			strings.HasSuffix(p, "/repositories") || strings.HasSuffix(p, "/branches") ||
			p == "/api/v1/promotions/reviews" || strings.HasSuffix(p, "/missing-projects")):
			_, _ = w.Write([]byte(`{"data":[{"id":"1","name":"item"}]}`))
		default:
			_, _ = w.Write([]byte(`{"id":"1","name":"ok","status":"applied","success":true,"provider":{"id":"pr1","name":"git"}}`))
		}
	})

	// Policies (22)
	if _, _, err := c.Policies.GetNodeTypeInstancePolicy(ctx); err != nil {
		t.Fatalf("GetNodeTypeInstancePolicy: %v", err)
	}
	if _, _, err := c.Policies.PutNodeTypeInstancePolicy(ctx, PolicyEffective{DefaultAction: "allow"}); err != nil {
		t.Fatalf("PutNodeTypeInstancePolicy: %v", err)
	}
	if _, _, err := c.Policies.ListNodeTypePolicyDocuments(ctx, ListOptions{}); err != nil {
		t.Fatalf("ListNodeTypePolicyDocuments: %v", err)
	}
	if _, _, err := c.Policies.CreateNodeTypePolicyDocument(ctx, PolicyDocument{}); err != nil {
		t.Fatalf("CreateNodeTypePolicyDocument: %v", err)
	}
	if _, _, err := c.Policies.GetNodeTypePolicyDocument(ctx, "pol1"); err != nil {
		t.Fatalf("GetNodeTypePolicyDocument: %v", err)
	}
	if _, _, err := c.Policies.UpdateNodeTypePolicyDocument(ctx, "pol1", PolicyDocument{}); err != nil {
		t.Fatalf("UpdateNodeTypePolicyDocument: %v", err)
	}
	if _, err := c.Policies.DeleteNodeTypePolicyDocument(ctx, "pol1"); err != nil {
		t.Fatalf("DeleteNodeTypePolicyDocument: %v", err)
	}
	if _, _, err := c.Policies.GetNodeTypeProjectPolicy(ctx, "p1"); err != nil {
		t.Fatalf("GetNodeTypeProjectPolicy: %v", err)
	}
	if _, _, err := c.Policies.PutNodeTypeProjectPolicy(ctx, "p1", PolicyEffective{}); err != nil {
		t.Fatalf("PutNodeTypeProjectPolicy: %v", err)
	}
	if _, _, err := c.Policies.GetNodeTypePolicyAttachments(ctx, "s1"); err != nil {
		t.Fatalf("GetNodeTypePolicyAttachments: %v", err)
	}
	if _, _, err := c.Policies.ReplaceNodeTypePolicyAttachments(ctx, "s1", PolicyAttachments{}); err != nil {
		t.Fatalf("ReplaceNodeTypePolicyAttachments: %v", err)
	}
	if _, _, err := c.Policies.GetCredentialTypeInstancePolicy(ctx); err != nil {
		t.Fatalf("GetCredentialTypeInstancePolicy: %v", err)
	}
	if _, _, err := c.Policies.PutCredentialTypeInstancePolicy(ctx, PolicyEffective{}); err != nil {
		t.Fatalf("PutCredentialTypeInstancePolicy: %v", err)
	}
	if _, _, err := c.Policies.ListCredentialTypePolicyDocuments(ctx, ListOptions{}); err != nil {
		t.Fatalf("ListCredentialTypePolicyDocuments: %v", err)
	}
	if _, _, err := c.Policies.CreateCredentialTypePolicyDocument(ctx, PolicyDocument{}); err != nil {
		t.Fatalf("CreateCredentialTypePolicyDocument: %v", err)
	}
	if _, _, err := c.Policies.GetCredentialTypePolicyDocument(ctx, "pol1"); err != nil {
		t.Fatalf("GetCredentialTypePolicyDocument: %v", err)
	}
	if _, _, err := c.Policies.UpdateCredentialTypePolicyDocument(ctx, "pol1", PolicyDocument{}); err != nil {
		t.Fatalf("UpdateCredentialTypePolicyDocument: %v", err)
	}
	if _, err := c.Policies.DeleteCredentialTypePolicyDocument(ctx, "pol1"); err != nil {
		t.Fatalf("DeleteCredentialTypePolicyDocument: %v", err)
	}
	if _, _, err := c.Policies.GetCredentialTypeProjectPolicy(ctx, "p1"); err != nil {
		t.Fatalf("GetCredentialTypeProjectPolicy: %v", err)
	}
	if _, _, err := c.Policies.PutCredentialTypeProjectPolicy(ctx, "p1", PolicyEffective{}); err != nil {
		t.Fatalf("PutCredentialTypeProjectPolicy: %v", err)
	}
	if _, _, err := c.Policies.GetCredentialTypePolicyAttachments(ctx, "s1"); err != nil {
		t.Fatalf("GetCredentialTypePolicyAttachments: %v", err)
	}
	if _, _, err := c.Policies.ReplaceCredentialTypePolicyAttachments(ctx, "s1", PolicyAttachments{}); err != nil {
		t.Fatalf("ReplaceCredentialTypePolicyAttachments: %v", err)
	}

	// Settings (22)
	if _, _, err := c.Settings.GetRateLimits(ctx); err != nil {
		t.Fatalf("GetRateLimits: %v", err)
	}
	if _, _, err := c.Settings.UpdateRateLimits(ctx, RateLimitSettings{Enabled: true}); err != nil {
		t.Fatalf("UpdateRateLimits: %v", err)
	}
	if _, _, err := c.Settings.GetSecurityPolicy(ctx); err != nil {
		t.Fatalf("GetSecurityPolicy: %v", err)
	}
	if _, _, err := c.Settings.UpdateSecurityPolicy(ctx, SecurityPolicy{PersonalSpacePublishing: true}); err != nil {
		t.Fatalf("UpdateSecurityPolicy: %v", err)
	}
	if _, _, err := c.Settings.GetLDAP(ctx); err != nil {
		t.Fatalf("GetLDAP: %v", err)
	}
	if _, _, err := c.Settings.UpdateLDAP(ctx, LDAPConfiguration{LoginEnabled: true, BindingAdminPassword: NewSecret("ldap_secret_123")}); err != nil {
		t.Fatalf("UpdateLDAP: %v", err)
	}
	if _, _, err := c.Settings.ListLDAPSyncRuns(ctx, ListOptions{}); err != nil {
		t.Fatalf("ListLDAPSyncRuns: %v", err)
	}
	if _, _, err := c.Settings.RunLDAPSync(ctx, LDAPSyncRequest{Type: "dry"}); err != nil {
		t.Fatalf("RunLDAPSync: %v", err)
	}
	if _, _, err := c.Settings.GetOTel(ctx); err != nil {
		t.Fatalf("GetOTel: %v", err)
	}
	if _, _, err := c.Settings.UpdateOTel(ctx, OTelSettings{Enabled: true, ExporterHeaders: NewSecret("Authorization=Bearer tok")}); err != nil {
		t.Fatalf("UpdateOTel: %v", err)
	}
	if _, _, err := c.Settings.TestOTelTrace(ctx, OTelTestTraceRequest{ExporterEndpoint: "https://otel.example.com"}); err != nil {
		t.Fatalf("TestOTelTrace: %v", err)
	}
	if _, _, err := c.Settings.GetOIDC(ctx); err != nil {
		t.Fatalf("GetOIDC: %v", err)
	}
	if _, _, err := c.Settings.UpdateOIDC(ctx, OIDCConfiguration{LoginEnabled: true, ClientSecret: NewSecret("oidc_secret_123")}); err != nil {
		t.Fatalf("UpdateOIDC: %v", err)
	}
	if _, _, err := c.Settings.GetSAML(ctx); err != nil {
		t.Fatalf("GetSAML: %v", err)
	}
	if _, _, err := c.Settings.UpdateSAML(ctx, SAMLConfiguration{LoginEnabled: true, SigningPrivateKey: NewSecret("saml_privkey_123")}); err != nil {
		t.Fatalf("UpdateSAML: %v", err)
	}
	if _, _, err := c.Settings.ListLogStreamingDestinations(ctx); err != nil {
		t.Fatalf("ListLogStreamingDestinations: %v", err)
	}
	if _, _, err := c.Settings.CreateLogStreamingDestination(ctx, LogStreamingDestination{Type: "sentry", Label: "S", DSN: NewSecret("https://key@sentry.example/1")}); err != nil {
		t.Fatalf("CreateLogStreamingDestination: %v", err)
	}
	if _, _, err := c.Settings.GetLogStreamingDestination(ctx, "d1"); err != nil {
		t.Fatalf("GetLogStreamingDestination: %v", err)
	}
	if _, _, err := c.Settings.UpdateLogStreamingDestination(ctx, "d1", LogStreamingDestination{Type: "syslog", Label: "Sys"}); err != nil {
		t.Fatalf("UpdateLogStreamingDestination: %v", err)
	}
	if _, _, err := c.Settings.DeleteLogStreamingDestination(ctx, "d1"); err != nil {
		t.Fatalf("DeleteLogStreamingDestination: %v", err)
	}
	if _, _, err := c.Settings.TestLogStreamingDestination(ctx, "d1"); err != nil {
		t.Fatalf("TestLogStreamingDestination: %v", err)
	}
	if _, _, err := c.Settings.ListLogStreamingEventTypes(ctx); err != nil {
		t.Fatalf("ListLogStreamingEventTypes: %v", err)
	}

	// Roles (10)
	if _, _, err := c.Roles.List(ctx, &boolTrue); err != nil {
		t.Fatalf("Roles.List: %v", err)
	}
	if _, _, err := c.Roles.Create(ctx, Role{DisplayName: "Custom", RoleType: "project", Scopes: []string{"workflow:read"}}); err != nil {
		t.Fatalf("Roles.Create: %v", err)
	}
	if _, _, err := c.Roles.Get(ctx, "custom", &boolTrue); err != nil {
		t.Fatalf("Roles.Get: %v", err)
	}
	if _, _, err := c.Roles.Update(ctx, "custom", RoleUpdate{DisplayName: "Custom2"}); err != nil {
		t.Fatalf("Roles.Update: %v", err)
	}
	if _, _, err := c.Roles.Delete(ctx, "custom", "global:member"); err != nil {
		t.Fatalf("Roles.Delete: %v", err)
	}
	if _, _, err := c.Roles.ListMappingRules(ctx, RoleMappingRuleListOptions{Type: "instance"}); err != nil {
		t.Fatalf("Roles.ListMappingRules: %v", err)
	}
	if _, _, err := c.Roles.CreateMappingRule(ctx, RoleMappingRule{Type: "instance", Role: "global:admin", Expression: "true"}); err != nil {
		t.Fatalf("Roles.CreateMappingRule: %v", err)
	}
	if _, _, err := c.Roles.UpdateMappingRule(ctx, "rm1", RoleMappingRuleUpdate{Role: "global:member"}); err != nil {
		t.Fatalf("Roles.UpdateMappingRule: %v", err)
	}
	if _, _, err := c.Roles.DeleteMappingRule(ctx, "rm1"); err != nil {
		t.Fatalf("Roles.DeleteMappingRule: %v", err)
	}
	if _, _, err := c.Roles.MoveMappingRule(ctx, "rm1", RoleMappingRuleMoveRequest{TargetIndex: 0}); err != nil {
		t.Fatalf("Roles.MoveMappingRule: %v", err)
	}

	// Promotions (33)
	if _, _, err := c.Promotions.ListEnvironments(ctx, PromotionEnvironmentListOptions{Scope: "instance", Direction: "apply", ProviderID: "pr1"}); err != nil {
		t.Fatalf("ListEnvironments: %v", err)
	}
	if _, _, err := c.Promotions.CreateEnvironment(ctx, PromotionEnvironment{Name: "Prod"}); err != nil {
		t.Fatalf("CreateEnvironment: %v", err)
	}
	if _, _, err := c.Promotions.GetEnvironment(ctx, "env1"); err != nil {
		t.Fatalf("GetEnvironment: %v", err)
	}
	if _, _, err := c.Promotions.UpdateEnvironment(ctx, "env1", PromotionEnvironment{Name: "Prod2"}); err != nil {
		t.Fatalf("UpdateEnvironment: %v", err)
	}
	if _, err := c.Promotions.DeleteEnvironment(ctx, "env1"); err != nil {
		t.Fatalf("DeleteEnvironment: %v", err)
	}
	if _, _, err := c.Promotions.ApplyPackage(ctx, "env1", PromotionApplyRequest{ExpectedPreviewRevision: "r1"}); err != nil {
		t.Fatalf("ApplyPackage: %v", err)
	}
	if _, _, err := c.Promotions.ContinueApplyPackage(ctx, "env1", PromotionApplyRequest{ExpectedPreviewRevision: "r1"}); err != nil {
		t.Fatalf("ContinueApplyPackage: %v", err)
	}
	if _, _, err := c.Promotions.GetInstanceApplyChanges(ctx, "env1"); err != nil {
		t.Fatalf("GetInstanceApplyChanges: %v", err)
	}
	if _, _, err := c.Promotions.GetInstanceApplyChangeDetails(ctx, "env1", PromotionChangeDetailsRequest{Keys: []string{"k1"}}); err != nil {
		t.Fatalf("GetInstanceApplyChangeDetails: %v", err)
	}
	if _, _, err := c.Promotions.ConnectCheckout(ctx, "env1"); err != nil {
		t.Fatalf("ConnectCheckout: %v", err)
	}
	if _, _, err := c.Promotions.DisconnectCheckout(ctx, "env1"); err != nil {
		t.Fatalf("DisconnectCheckout: %v", err)
	}
	if _, _, err := c.Promotions.GetMissingProjects(ctx, "env1"); err != nil {
		t.Fatalf("GetMissingProjects: %v", err)
	}
	if _, _, err := c.Promotions.GetEnvironmentProjects(ctx, "env1"); err != nil {
		t.Fatalf("GetEnvironmentProjects: %v", err)
	}
	if _, _, err := c.Promotions.AddProjectToEnvironment(ctx, "env1", "p1"); err != nil {
		t.Fatalf("AddProjectToEnvironment: %v", err)
	}
	if _, err := c.Promotions.RemoveProjectFromEnvironment(ctx, "env1", "p1"); err != nil {
		t.Fatalf("RemoveProjectFromEnvironment: %v", err)
	}
	if _, _, err := c.Promotions.PromotePackage(ctx, "env1", PromotionPromoteRequest{CommitMessage: "promote"}); err != nil {
		t.Fatalf("PromotePackage: %v", err)
	}
	if _, _, err := c.Promotions.GetPromoteCheck(ctx, "env1"); err != nil {
		t.Fatalf("GetPromoteCheck: %v", err)
	}
	if _, _, err := c.Promotions.ApplyProjectSelection(ctx, "p1", PromotionApplyRequest{ExpectedPreviewRevision: "r1"}); err != nil {
		t.Fatalf("ApplyProjectSelection: %v", err)
	}
	if _, _, err := c.Promotions.ContinueApplyProjectSelection(ctx, "p1", PromotionApplyRequest{ExpectedPreviewRevision: "r1"}); err != nil {
		t.Fatalf("ContinueApplyProjectSelection: %v", err)
	}
	if _, _, err := c.Promotions.GetProjectChanges(ctx, "p1", "apply"); err != nil {
		t.Fatalf("GetProjectChanges: %v", err)
	}
	if _, _, err := c.Promotions.GetProjectChangeDetails(ctx, "p1", "apply", PromotionChangeDetailsRequest{Keys: []string{"k1"}}); err != nil {
		t.Fatalf("GetProjectChangeDetails: %v", err)
	}
	if _, _, err := c.Promotions.PromoteProjectSelection(ctx, "p1", PromotionPromoteRequest{CommitMessage: "promote"}); err != nil {
		t.Fatalf("PromoteProjectSelection: %v", err)
	}
	if _, _, err := c.Promotions.ListProviders(ctx, ListOptions{}); err != nil {
		t.Fatalf("ListProviders: %v", err)
	}
	if _, _, err := c.Promotions.CreateProvider(ctx, PromotionProviderCreate{
		Name: "Git", Type: "git",
		Auth: PromotionProviderAuth{AuthType: "token", Username: "bot", Password: NewSecret("git_token_12345")},
	}); err != nil {
		t.Fatalf("CreateProvider: %v", err)
	}
	if _, _, err := c.Promotions.GetProvider(ctx, "pr1"); err != nil {
		t.Fatalf("GetProvider: %v", err)
	}
	if _, _, err := c.Promotions.UpdateProvider(ctx, "pr1", PromotionProviderUpdate{Name: "Git2"}); err != nil {
		t.Fatalf("UpdateProvider: %v", err)
	}
	if _, err := c.Promotions.DeleteProvider(ctx, "pr1"); err != nil {
		t.Fatalf("DeleteProvider: %v", err)
	}
	if _, _, err := c.Promotions.ListProviderRepositories(ctx, "pr1", PromotionSearchOptions{Search: "n8n"}); err != nil {
		t.Fatalf("ListProviderRepositories: %v", err)
	}
	if _, _, err := c.Promotions.ListProviderRepositoryBranches(ctx, "pr1", "repo1", PromotionSearchOptions{Search: "main"}); err != nil {
		t.Fatalf("ListProviderRepositoryBranches: %v", err)
	}
	if _, _, err := c.Promotions.ListReviews(ctx, PromotionReviewListOptions{State: "open"}); err != nil {
		t.Fatalf("ListReviews: %v", err)
	}
	if _, _, err := c.Promotions.GetReview(ctx, "rev1"); err != nil {
		t.Fatalf("GetReview: %v", err)
	}
	if _, _, err := c.Promotions.GetSettings(ctx); err != nil {
		t.Fatalf("GetSettings: %v", err)
	}
	if _, _, err := c.Promotions.UpdateSettings(ctx, PromotionSettings{ReviewsEnabled: &boolTrue}); err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}
}
