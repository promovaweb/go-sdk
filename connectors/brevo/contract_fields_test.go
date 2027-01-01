package brevo_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	brevo "github.com/promovaweb/go-sdk/connectors/brevo"
)

// brevoOperationBinding pairs each OpenAPI operation with its Go request and
// response types.
type brevoOperationBinding struct {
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
	// isMultipart marks multipart/form-data upload endpoints.
	isMultipart bool
	// isBinary marks application/octet-stream download endpoints.
	isBinary bool
}

// brevoOperationBindings returns the full mapping of all Brevo OpenAPI
// operations to their Go request and response types.
func brevoOperationBindings() []brevoOperationBinding {
	return []brevoOperationBinding{
		{
			method:   "get",
			path:     "/account",
			respType: reflect.TypeFor[brevo.Account](),
		},
		{
			method:   "put",
			path:     "/branding/account/website",
			bodyType: reflect.TypeFor[brevo.UpdateBrandWebsiteParams](),
			respType: reflect.TypeFor[brevo.MessageResult](),
		},
		{
			method:   "get",
			path:     "/branding/brand",
			respType: reflect.TypeFor[brevo.BrandingGetResult](),
		},
		{
			method:   "post",
			path:     "/branding/brand",
			bodyType: reflect.TypeFor[brevo.BrandingUpdateParams](),
			respType: reflect.TypeFor[brevo.MessageResult](),
		},
		{
			method:   "post",
			path:     "/branding/brand-fetch",
			bodyType: reflect.TypeFor[brevo.FetchBrandParams](),
			respType: reflect.TypeFor[brevo.BrandingFetchFromWebsiteResult](),
		},
		{
			method:   "get",
			path:     "/branding/social-icons",
			respType: reflect.TypeFor[brevo.BrandingListSocialIconsResult](),
		},
		{
			method:   "post",
			path:     "/branding/social-icons",
			bodyType: reflect.TypeFor[brevo.BrandingUpsertSocialIconParams](),
			respType: reflect.TypeFor[brevo.BrandingGetResultBrandingSocialMediaIconItem](),
		},
		{
			method:   "post",
			path:     "/corporate/group",
			bodyType: reflect.TypeFor[brevo.CreateCorporateGroupParams](),
			respType: reflect.TypeFor[brevo.StringIDResult](),
		},
		{
			method:   "put",
			path:     "/corporate/group/unlink/{groupId}/subAccounts",
			bodyType: reflect.TypeFor[brevo.CorporateUnlinkGroupSubAccountsParams](),
		},
		{
			method:   "get",
			path:     "/corporate/group/{id}",
			respType: reflect.TypeFor[brevo.CorporateGetGroupResult](),
		},
		{
			method:   "put",
			path:     "/corporate/group/{id}",
			bodyType: reflect.TypeFor[brevo.UpdateCorporateGroupParams](),
		},
		{
			method: "delete",
			path:   "/corporate/group/{id}",
		},
		{
			method:   "get",
			path:     "/corporate/groups",
			respType: reflect.TypeFor[[]brevo.CorporateListGroupsResultItem](),
		},
		{
			method:     "get",
			path:       "/corporate/invited/users",
			queryNames: []string{"type", "offset", "limit"},
			respType:   reflect.TypeFor[brevo.CorporateListInvitedUsersResult](),
		},
		{
			method:   "get",
			path:     "/corporate/ip",
			respType: reflect.TypeFor[[]brevo.CorporateListIPsResultItem](),
		},
		{
			method:   "get",
			path:     "/corporate/masterAccount",
			respType: reflect.TypeFor[brevo.CorporateGetResult](),
		},
		{
			method:   "post",
			path:     "/corporate/ssoToken",
			bodyType: reflect.TypeFor[brevo.CorporateCreateSSOTokenParams](),
			respType: reflect.TypeFor[brevo.SSOToken](),
		},
		{
			method:     "get",
			path:       "/corporate/subAccount",
			queryNames: []string{"offset", "limit"},
			respType:   reflect.TypeFor[brevo.CorporateListSubAccountsResult](),
		},
		{
			method:   "post",
			path:     "/corporate/subAccount",
			bodyType: reflect.TypeFor[brevo.CorporateCreateSubAccountParams](),
			respType: reflect.TypeFor[brevo.IDResult](),
		},
		{
			method:   "post",
			path:     "/corporate/subAccount/ip/associate",
			bodyType: reflect.TypeFor[brevo.AssociateSubAccountIPParams](),
			respType: reflect.TypeFor[map[string]any](),
		},
		{
			method:   "put",
			path:     "/corporate/subAccount/ip/dissociate",
			bodyType: reflect.TypeFor[brevo.DissociateSubAccountIPParams](),
		},
		{
			method:   "post",
			path:     "/corporate/subAccount/key",
			bodyType: reflect.TypeFor[brevo.CorporateCreateSubAccountKeyParams](),
			respType: reflect.TypeFor[brevo.CorporateCreateSubAccountKeyResult](),
		},
		{
			method:   "post",
			path:     "/corporate/subAccount/ssoToken",
			bodyType: reflect.TypeFor[brevo.CorporateCreateSubAccountSSOTokenParams](),
			respType: reflect.TypeFor[brevo.SSOToken](),
		},
		{
			method:   "get",
			path:     "/corporate/subAccount/{id}",
			respType: reflect.TypeFor[brevo.CorporateGetSubAccountResult](),
		},
		{
			method: "delete",
			path:   "/corporate/subAccount/{id}",
		},
		{
			method:   "put",
			path:     "/corporate/subAccount/{id}/applications/toggle",
			bodyType: reflect.TypeFor[brevo.CorporateToggleSubAccountAppsParams](),
		},
		{
			method:   "put",
			path:     "/corporate/subAccount/{id}/plan",
			bodyType: reflect.TypeFor[brevo.CorporateUpdateSubAccountPlanParams](),
		},
		{
			method:   "get",
			path:     "/corporate/subAccount/{subAccountId}/key",
			respType: reflect.TypeFor[brevo.CorporateSubAccountAPIKeyList](),
		},
		{
			method:   "post",
			path:     "/corporate/subAccount/{subAccountId}/key",
			bodyType: reflect.TypeFor[brevo.CorporateCreateSubAccountAPIKeyParams](),
			respType: reflect.TypeFor[brevo.CorporateSubAccountAPIKey](),
		},
		{
			method:   "get",
			path:     "/corporate/subAccount/{subAccountId}/key/{keyId}",
			respType: reflect.TypeFor[brevo.CorporateSubAccountAPIKey](),
		},
		{
			method:   "put",
			path:     "/corporate/subAccount/{subAccountId}/key/{keyId}",
			bodyType: reflect.TypeFor[brevo.CorporateUpdateSubAccountKeyParams](),
			respType: reflect.TypeFor[brevo.CorporateSubAccountAPIKey](),
		},
		{
			method:   "delete",
			path:     "/corporate/subAccount/{subAccountId}/key/{keyId}",
			respType: reflect.TypeFor[brevo.CorporateDeleteSubAccountKeyResult](),
		},
		{
			method:   "put",
			path:     "/corporate/subAccounts/plan",
			bodyType: reflect.TypeFor[brevo.CorporateUpdateSubAccountsPlanParams](),
		},
		{
			method:   "post",
			path:     "/corporate/user/invitation/send",
			bodyType: reflect.TypeFor[brevo.CorporateInviteUserParams](),
			respType: reflect.TypeFor[brevo.StringIDResult](),
		},
		{
			method:   "put",
			path:     "/corporate/user/invitation/{action}/{email}",
			respType: reflect.TypeFor[brevo.MessageResult](),
		},
		{
			method: "delete",
			path:   "/corporate/user/revoke/{email}",
		},
		{
			method:   "get",
			path:     "/corporate/user/{email}/permissions",
			respType: reflect.TypeFor[brevo.CorporateGetUserPermissionsResult](),
		},
		{
			method:   "put",
			path:     "/corporate/user/{email}/permissions",
			bodyType: reflect.TypeFor[brevo.CorporateUpdateUserPermissionsParams](),
		},
		{
			method:     "get",
			path:       "/organization/activities",
			queryNames: []string{"startDate", "endDate", "email", "limit", "offset"},
			respType:   reflect.TypeFor[brevo.AccountListActivitiesResult](),
		},
		{
			method:   "get",
			path:     "/organization/invited/users",
			respType: reflect.TypeFor[brevo.UsersListInvitedResult](),
		},
		{
			method:     "get",
			path:       "/organization/roles",
			queryNames: []string{"page", "limit", "search"},
			respType:   reflect.TypeFor[brevo.UsersListCustomRolesResult](),
		},
		{
			method:   "post",
			path:     "/organization/roles",
			bodyType: reflect.TypeFor[brevo.CustomRoleParams](),
			respType: reflect.TypeFor[brevo.StringIDResult](),
		},
		{
			method:   "get",
			path:     "/organization/roles/{roleId}",
			respType: reflect.TypeFor[brevo.UsersGetCustomRoleResult](),
		},
		{
			method:   "put",
			path:     "/organization/roles/{roleId}",
			bodyType: reflect.TypeFor[brevo.CustomRoleParams](),
		},
		{
			method: "delete",
			path:   "/organization/roles/{roleId}",
		},
		{
			method:   "put",
			path:     "/organization/user/invitation/revoke/{email}",
			respType: reflect.TypeFor[brevo.UsersRevokePermissionResult](),
		},
		{
			method:   "post",
			path:     "/organization/user/invitation/send",
			bodyType: reflect.TypeFor[brevo.InviteUserParams](),
			respType: reflect.TypeFor[brevo.UsersSendInvitationResult](),
		},
		{
			method:   "put",
			path:     "/organization/user/invitation/{action}/{email}",
			respType: reflect.TypeFor[brevo.UsersRevokePermissionResult](),
		},
		{
			method:   "post",
			path:     "/organization/user/update/permissions",
			bodyType: reflect.TypeFor[brevo.InviteUserParams](),
			respType: reflect.TypeFor[brevo.UsersUpdatePermissionResult](),
		},
		{
			method:   "get",
			path:     "/organization/user/{email}/permissions",
			respType: reflect.TypeFor[brevo.UsersGetPermissionsResult](),
		},
		{
			method:     "get",
			path:       "/processes",
			queryNames: []string{"limit", "offset", "sort"},
			respType:   reflect.TypeFor[brevo.ProcessList](),
		},
		{
			method:   "get",
			path:     "/processes/{processId}",
			respType: reflect.TypeFor[brevo.Process](),
		},
		{
			method:     "get",
			path:       "/senders",
			queryNames: []string{"ip", "domain"},
			respType:   reflect.TypeFor[brevo.SendersListResult](),
		},
		{
			method:   "post",
			path:     "/senders",
			bodyType: reflect.TypeFor[brevo.CreateSenderParams](),
			respType: reflect.TypeFor[brevo.SendersCreateResult](),
		},
		{
			method:   "get",
			path:     "/senders/domains",
			respType: reflect.TypeFor[brevo.DomainsListResult](),
		},
		{
			method:   "post",
			path:     "/senders/domains",
			bodyType: reflect.TypeFor[brevo.CreateDomainParams](),
			respType: reflect.TypeFor[brevo.DomainsCreateResult](),
		},
		{
			method:   "get",
			path:     "/senders/domains/{domainName}",
			respType: reflect.TypeFor[brevo.DomainsGetResult](),
		},
		{
			method: "delete",
			path:   "/senders/domains/{domainName}",
		},
		{
			method:   "put",
			path:     "/senders/domains/{domainName}/authenticate",
			respType: reflect.TypeFor[brevo.DomainsAuthenticateResult](),
		},
		{
			method:   "get",
			path:     "/senders/ips",
			respType: reflect.TypeFor[brevo.SendersListAllIPsResult](),
		},
		{
			method:   "put",
			path:     "/senders/{senderId}",
			bodyType: reflect.TypeFor[brevo.UpdateSenderParams](),
		},
		{
			method: "delete",
			path:   "/senders/{senderId}",
		},
		{
			method:   "get",
			path:     "/senders/{senderId}/ips",
			respType: reflect.TypeFor[brevo.SendersListIPsResult](),
		},
		{
			method:   "put",
			path:     "/senders/{senderId}/validate",
			bodyType: reflect.TypeFor[brevo.SendersValidateOTPParams](),
		},
		{
			method:     "get",
			path:       "/webhooks",
			queryNames: []string{"type", "sort"},
			respType:   reflect.TypeFor[brevo.WebhookList](),
		},
		{
			method:   "post",
			path:     "/webhooks",
			bodyType: reflect.TypeFor[brevo.CreateWebhookParams](),
			respType: reflect.TypeFor[brevo.IDResult](),
		},
		{
			method:   "post",
			path:     "/webhooks/export",
			bodyType: reflect.TypeFor[brevo.WebhooksExportParams](),
			respType: reflect.TypeFor[brevo.ProcessIDResult](),
		},
		{
			method:   "get",
			path:     "/webhooks/{webhookId}",
			respType: reflect.TypeFor[brevo.Webhook](),
		},
		{
			method:   "put",
			path:     "/webhooks/{webhookId}",
			bodyType: reflect.TypeFor[brevo.UpdateWebhookParams](),
		},
		{
			method: "delete",
			path:   "/webhooks/{webhookId}",
		},
		{
			method:     "get",
			path:       "/feeds",
			queryNames: []string{"search", "startDate", "endDate", "sort", "authType", "limit", "offset"},
			respType:   reflect.TypeFor[brevo.FeedListResult](),
		},
		{
			method:   "post",
			path:     "/feeds",
			bodyType: reflect.TypeFor[brevo.CreateFeedParams](),
			respType: reflect.TypeFor[brevo.StringIDResult](),
		},
		{
			method:   "get",
			path:     "/feeds/{uuid}",
			respType: reflect.TypeFor[brevo.FeedGetResult](),
		},
		{
			method:   "put",
			path:     "/feeds/{uuid}",
			bodyType: reflect.TypeFor[brevo.UpdateFeedParams](),
		},
		{
			method: "delete",
			path:   "/feeds/{uuid}",
		},
		{
			method:   "post",
			path:     "/objects/{object_type}/batch/upsert",
			bodyType: reflect.TypeFor[brevo.CustomObjectUpsertBatchParams](),
			respType: reflect.TypeFor[brevo.CustomObjectUpsertBatchResult](),
		},
		{
			method:     "get",
			path:       "/objects/{object_type}/records",
			queryNames: []string{"limit", "page_num", "sort", "association"},
			respType:   reflect.TypeFor[brevo.CustomObjectListRecordsResult](),
		},
		{
			method:   "post",
			path:     "/objects/{object_type}/batch/delete",
			bodyType: reflect.TypeFor[brevo.CustomObjectDeleteBatchParams](),
			respType: reflect.TypeFor[brevo.CustomObjectUpsertBatchResult](),
		},
		{
			method:     "get",
			path:       "/objects/{object_type}/associated-records",
			queryNames: []string{"id", "ext_id", "email", "sms", "identifier_type", "identifier", "type", "limit", "offset"},
			respType:   reflect.TypeFor[brevo.CustomObjectListAssociatedRecordsResult](),
		},
		{
			method:     "get",
			path:       "/contacts",
			queryNames: []string{"limit", "offset", "modifiedSince", "createdSince", "sort", "ids", "segmentId", "listIds", "filter"},
			respType:   reflect.TypeFor[brevo.ContactList](),
		},
		{
			method:   "post",
			path:     "/contacts",
			bodyType: reflect.TypeFor[brevo.CreateContactParams](),
			respType: reflect.TypeFor[brevo.IDResult](),
		},
		{
			method:   "get",
			path:     "/contacts/attributes",
			respType: reflect.TypeFor[brevo.ContactsListAttributesResult](),
		},
		{
			method:   "post",
			path:     "/contacts/attributes/{attributeCategory}/{attributeName}",
			bodyType: reflect.TypeFor[brevo.ContactsCreateAttributeParams](),
		},
		{
			method:   "put",
			path:     "/contacts/attributes/{attributeCategory}/{attributeName}",
			bodyType: reflect.TypeFor[brevo.ContactsUpdateAttributeParams](),
		},
		{
			method: "delete",
			path:   "/contacts/attributes/{attributeCategory}/{attributeName}",
		},
		{
			method: "delete",
			path:   "/contacts/attributes/{attributeType}/{multipleChoiceAttribute}/{multipleChoiceAttributeOption}",
		},
		{
			method:   "post",
			path:     "/contacts/batch",
			bodyType: reflect.TypeFor[brevo.BatchUpdateContactsParams](),
		},
		{
			method:   "post",
			path:     "/contacts/doubleOptinConfirmation",
			bodyType: reflect.TypeFor[brevo.CreateDOIContactParams](),
		},
		{
			method:   "post",
			path:     "/contacts/export",
			bodyType: reflect.TypeFor[brevo.ExportContactsParams](),
			respType: reflect.TypeFor[brevo.ProcessIDResult](),
		},
		{
			method:     "get",
			path:       "/contacts/folders",
			queryNames: []string{"limit", "offset", "sort"},
			respType:   reflect.TypeFor[brevo.ContactsListFoldersResult](),
		},
		{
			method:   "post",
			path:     "/contacts/folders",
			bodyType: reflect.TypeFor[brevo.CreateUpdateFolderParams](),
			respType: reflect.TypeFor[brevo.IDResult](),
		},
		{
			method:   "get",
			path:     "/contacts/folders/{folderId}",
			respType: reflect.TypeFor[brevo.Folder](),
		},
		{
			method:   "put",
			path:     "/contacts/folders/{folderId}",
			bodyType: reflect.TypeFor[brevo.CreateUpdateFolderParams](),
		},
		{
			method: "delete",
			path:   "/contacts/folders/{folderId}",
		},
		{
			method:     "get",
			path:       "/contacts/folders/{folderId}/lists",
			queryNames: []string{"limit", "offset", "sort"},
			respType:   reflect.TypeFor[brevo.ContactsListFolderListsResult](),
		},
		{
			method:   "post",
			path:     "/contacts/import",
			bodyType: reflect.TypeFor[brevo.ImportContactsParams](),
			respType: reflect.TypeFor[brevo.ProcessIDResult](),
		},
		{
			method:     "get",
			path:       "/contacts/lists",
			queryNames: []string{"limit", "offset", "sort"},
			respType:   reflect.TypeFor[brevo.ContactsListListsResult](),
		},
		{
			method:   "post",
			path:     "/contacts/lists",
			bodyType: reflect.TypeFor[brevo.ContactsCreateListParams](),
			respType: reflect.TypeFor[brevo.IDResult](),
		},
		{
			method:     "get",
			path:       "/contacts/lists/{listId}",
			queryNames: []string{"startDate", "endDate"},
			respType:   reflect.TypeFor[brevo.ContactsGetListResult](),
		},
		{
			method:   "put",
			path:     "/contacts/lists/{listId}",
			bodyType: reflect.TypeFor[brevo.ContactsUpdateListParams](),
		},
		{
			method: "delete",
			path:   "/contacts/lists/{listId}",
		},
		{
			method:     "get",
			path:       "/contacts/lists/{listId}/contacts",
			queryNames: []string{"modifiedSince", "limit", "offset", "sort"},
			respType:   reflect.TypeFor[brevo.ContactList](),
		},
		{
			method:   "post",
			path:     "/contacts/lists/{listId}/contacts/add",
			bodyType: reflect.TypeFor[brevo.ContactsAddContactsToListParams](),
			respType: reflect.TypeFor[brevo.ContactListChangeResult](),
		},
		{
			method:   "post",
			path:     "/contacts/lists/{listId}/contacts/remove",
			bodyType: reflect.TypeFor[brevo.ContactsRemoveContactsFromListParams](),
			respType: reflect.TypeFor[brevo.ContactListChangeResult](),
		},
		{
			method:     "get",
			path:       "/contacts/segments",
			queryNames: []string{"limit", "offset", "sort"},
			respType:   reflect.TypeFor[brevo.ContactsListSegmentsResult](),
		},
		{
			method:     "get",
			path:       "/contacts/consent-groups",
			queryNames: []string{"limit", "offset", "id", "name", "signupMode"},
			respType:   reflect.TypeFor[brevo.ConsentGroupListResult](),
		},
		{
			method:   "post",
			path:     "/contacts/consent-groups",
			bodyType: reflect.TypeFor[brevo.CreateConsentGroupParams](),
			respType: reflect.TypeFor[brevo.ConsentGroup](),
		},
		{
			method:   "get",
			path:     "/contacts/consent-groups/{id}",
			respType: reflect.TypeFor[brevo.ConsentGroup](),
		},
		{
			method:   "put",
			path:     "/contacts/consent-groups/{id}",
			bodyType: reflect.TypeFor[brevo.UpdateConsentGroupParams](),
			respType: reflect.TypeFor[brevo.ConsentGroup](),
		},
		{
			method: "delete",
			path:   "/contacts/consent-groups/{id}",
		},
		{
			method:     "get",
			path:       "/contacts/{identifier}",
			queryNames: []string{"identifierType", "startDate", "endDate"},
			respType:   reflect.TypeFor[brevo.Contact](),
		},
		{
			method:     "put",
			path:       "/contacts/{identifier}",
			bodyType:   reflect.TypeFor[brevo.UpdateContactParams](),
			queryNames: []string{"identifierType"},
		},
		{
			method:     "delete",
			path:       "/contacts/{identifier}",
			queryNames: []string{"identifierType"},
		},
		{
			method:     "get",
			path:       "/contacts/{identifier}/campaignStats",
			queryNames: []string{"startDate", "endDate"},
			respType:   reflect.TypeFor[brevo.ContactsGetCampaignStatsResult](),
		},
		{
			method:   "post",
			path:     "/conversations/agentOnlinePing",
			bodyType: reflect.TypeFor[brevo.ConversationAgentOnlinePingParams](),
		},
		{
			method:   "post",
			path:     "/conversations/messages",
			bodyType: reflect.TypeFor[brevo.ConversationCreateMessageParams](),
			respType: reflect.TypeFor[brevo.ConversationMessage](),
		},
		{
			method:   "get",
			path:     "/conversations/messages/{id}",
			respType: reflect.TypeFor[brevo.ConversationMessage](),
		},
		{
			method:   "put",
			path:     "/conversations/messages/{id}",
			bodyType: reflect.TypeFor[brevo.ConversationUpdateMessageParams](),
			respType: reflect.TypeFor[brevo.ConversationMessage](),
		},
		{
			method: "delete",
			path:   "/conversations/messages/{id}",
		},
		{
			method:   "post",
			path:     "/conversations/pushedMessages",
			bodyType: reflect.TypeFor[brevo.ConversationCreatePushedMessageParams](),
			respType: reflect.TypeFor[brevo.ConversationMessage](),
		},
		{
			method:   "get",
			path:     "/conversations/pushedMessages/{id}",
			respType: reflect.TypeFor[brevo.ConversationMessage](),
		},
		{
			method:   "put",
			path:     "/conversations/pushedMessages/{id}",
			bodyType: reflect.TypeFor[brevo.ConversationUpdatePushedMessageParams](),
			respType: reflect.TypeFor[brevo.ConversationMessage](),
		},
		{
			method: "delete",
			path:   "/conversations/pushedMessages/{id}",
		},
		{
			method:   "put",
			path:     "/conversations/visitorGroup",
			bodyType: reflect.TypeFor[brevo.ConversationAssignVisitorGroupParams](),
			respType: reflect.TypeFor[brevo.ConversationAssignVisitorGroupResult](),
		},
		{
			method:     "get",
			path:       "/categories",
			queryNames: []string{"limit", "offset", "sort", "ids", "name", "modifiedSince", "createdSince", "isDeleted"},
			respType:   reflect.TypeFor[brevo.EcommerceListCategoriesResult](),
		},
		{
			method:   "post",
			path:     "/categories",
			bodyType: reflect.TypeFor[brevo.EcommerceUpsertCategoryParams](),
			respType: reflect.TypeFor[brevo.StringIDResult](),
		},
		{
			method:   "post",
			path:     "/categories/batch",
			bodyType: reflect.TypeFor[brevo.EcommerceUpsertCategoriesBatchParams](),
			respType: reflect.TypeFor[brevo.EcommerceUpsertCategoriesBatchResult](),
		},
		{
			method:   "get",
			path:     "/categories/{id}",
			respType: reflect.TypeFor[brevo.Category](),
		},
		{
			method:     "get",
			path:       "/couponCollections",
			queryNames: []string{"limit", "offset", "sort", "sortBy"},
			respType:   reflect.TypeFor[brevo.CouponCollection](),
		},
		{
			method:   "post",
			path:     "/couponCollections",
			bodyType: reflect.TypeFor[brevo.CouponsCreateCollectionParams](),
			respType: reflect.TypeFor[brevo.StringIDResult](),
		},
		{
			method:   "get",
			path:     "/couponCollections/{id}",
			respType: reflect.TypeFor[brevo.CouponCollection](),
		},
		{
			method:   "patch",
			path:     "/couponCollections/{id}",
			bodyType: reflect.TypeFor[brevo.CouponsUpdateCollectionParams](),
			respType: reflect.TypeFor[brevo.CouponsUpdateCollectionResult](),
		},
		{
			method:   "post",
			path:     "/coupons",
			bodyType: reflect.TypeFor[brevo.CouponsCreateParams](),
		},
		{
			method: "post",
			path:   "/ecommerce/activate",
		},
		{
			method:     "get",
			path:       "/ecommerce/attribution/metrics",
			queryNames: []string{"periodFrom", "periodTo", "emailCampaignId[]", "smsCampaignId[]", "automationWorkflowEmailId[]", "automationWorkflowSmsId[]"},
			respType:   reflect.TypeFor[brevo.EcommerceGetAttributionMetricsResult](),
		},
		{
			method:   "get",
			path:     "/ecommerce/attribution/metrics/{conversionSource}/{conversionSourceId}",
			respType: reflect.TypeFor[brevo.EcommerceGetSourceMetricsResult](),
		},
		{
			method:   "get",
			path:     "/ecommerce/attribution/products/{conversionSource}/{conversionSourceId}",
			respType: reflect.TypeFor[brevo.EcommerceGetSourceProductsResult](),
		},
		{
			method:   "get",
			path:     "/ecommerce/config/displayCurrency",
			respType: reflect.TypeFor[brevo.EcommerceGetDisplayCurrencyResult](),
		},
		{
			method:   "post",
			path:     "/ecommerce/config/displayCurrency",
			bodyType: reflect.TypeFor[brevo.EcommerceSetDisplayCurrencyParams](),
			respType: reflect.TypeFor[brevo.EcommerceGetDisplayCurrencyResult](),
		},
		{
			method:     "get",
			path:       "/orders",
			queryNames: []string{"limit", "offset", "sort", "secondarySortByModifiedAt", "modifiedSince", "createdSince"},
			respType:   reflect.TypeFor[brevo.OrderList](),
		},
		{
			method:   "post",
			path:     "/orders/status",
			bodyType: reflect.TypeFor[brevo.OrderParams](),
		},
		{
			method:   "post",
			path:     "/orders/status/batch",
			bodyType: reflect.TypeFor[brevo.EcommerceCreateOrdersBatchParams](),
			respType: reflect.TypeFor[brevo.EcommerceCreateOrdersBatchResult](),
		},
		{
			method:   "post",
			path:     "/payments/requests",
			bodyType: reflect.TypeFor[brevo.PaymentsCreateParams](),
			respType: reflect.TypeFor[brevo.PaymentsCreateResult](),
		},
		{
			method:   "get",
			path:     "/payments/requests/{id}",
			respType: reflect.TypeFor[brevo.PaymentsGetResult](),
		},
		{
			method: "delete",
			path:   "/payments/requests/{id}",
		},
		{
			method:     "get",
			path:       "/products",
			queryNames: []string{"limit", "offset", "sort", "ids", "search", "name", "price[lte]", "price[gte]", "price[lt]", "price[gt]", "price[eq]", "price[ne]", "alternativePrice[lte]", "alternativePrice[gte]", "alternativePrice[lt]", "alternativePrice[gt]", "alternativePrice[eq]", "alternativePrice[ne]", "categories", "modifiedSince", "createdSince", "sortByField", "isDeleted"},
			respType:   reflect.TypeFor[brevo.EcommerceListProductsResult](),
		},
		{
			method:   "post",
			path:     "/products",
			bodyType: reflect.TypeFor[brevo.EcommerceUpsertProductParams](),
			respType: reflect.TypeFor[brevo.StringIDResult](),
		},
		{
			method:   "post",
			path:     "/products/batch",
			bodyType: reflect.TypeFor[brevo.EcommerceUpsertProductsBatchParams](),
			respType: reflect.TypeFor[brevo.EcommerceUpsertCategoriesBatchResult](),
		},
		{
			method:   "get",
			path:     "/products/{id}",
			respType: reflect.TypeFor[brevo.Product](),
		},
		{
			method:   "post",
			path:     "/products/{id}/alerts/{type}",
			bodyType: reflect.TypeFor[brevo.EcommerceCreateProductAlertParams](),
		},
		{
			method:     "get",
			path:       "/wishlists",
			queryNames: []string{"email_id", "phone_id", "ext_id", "storeId"},
			respType:   reflect.TypeFor[brevo.EcommerceListWishlistsResult](),
		},
		{
			method:   "post",
			path:     "/wishlists/batch",
			bodyType: reflect.TypeFor[brevo.EcommerceUpsertWishlistsBatchParams](),
		},
		{
			method:   "put",
			path:     "/wishlists/{id}",
			bodyType: reflect.TypeFor[brevo.WishlistParams](),
		},
		{
			method:     "delete",
			path:       "/wishlists/{id}",
			queryNames: []string{"storeId"},
		},
		{
			method:   "post",
			path:     "/wishlists/{id}/items",
			bodyType: reflect.TypeFor[brevo.EcommerceAddWishlistItemParams](),
		},
		{
			method:     "delete",
			path:       "/wishlists/{id}/items/{productId}",
			queryNames: []string{"variantId", "storeId"},
		},
		{
			method:     "get",
			path:       "/events",
			queryNames: []string{"contact_id", "event_name", "object_type", "startDate", "endDate", "limit", "offset"},
			respType:   reflect.TypeFor[brevo.EventList](),
		},
		{
			method:   "post",
			path:     "/events",
			bodyType: reflect.TypeFor[brevo.TrackEventParams](),
		},
		{
			method:   "post",
			path:     "/events/batch",
			bodyType: reflect.TypeFor[brevo.TrackEventsBatchParams](),
			respType: reflect.TypeFor[brevo.EventsTrackBatchResult](),
		},
		{
			method:     "get",
			path:       "/inbound/events",
			queryNames: []string{"sender", "startDate", "endDate", "limit", "offset", "sort"},
			respType:   reflect.TypeFor[brevo.InboundListEventsResult](),
		},
		{
			method:   "get",
			path:     "/inbound/events/{uuid}",
			respType: reflect.TypeFor[brevo.InboundGetEventResult](),
		},
		{
			method:   "get",
			path:     "/inbound/attachments/{downloadToken}",
			isBinary: true,
		},
		{
			method:     "get",
			path:       "/loyalty/balance/programs/{pid}/active-balance",
			queryNames: []string{"limit", "offset", "sortField", "sort", "contactId", "balanceDefinitionId", "includeInternal"},
			respType:   reflect.TypeFor[brevo.BalanceGetActiveResult](),
		},
		{
			method:     "get",
			path:       "/loyalty/balance/programs/{pid}/balance-definitions",
			queryNames: []string{"limit", "offset", "sortField", "sort", "version"},
			respType:   reflect.TypeFor[brevo.BalanceListDefinitionsResult](),
		},
		{
			method:   "post",
			path:     "/loyalty/balance/programs/{pid}/balance-definitions",
			bodyType: reflect.TypeFor[brevo.BalanceCreateDefinitionParams](),
			respType: reflect.TypeFor[brevo.BalanceDefinition](),
		},
		{
			method:     "get",
			path:       "/loyalty/balance/programs/{pid}/balance-definitions/{bdid}",
			queryNames: []string{"version"},
			respType:   reflect.TypeFor[brevo.BalanceDefinition](),
		},
		{
			method:   "put",
			path:     "/loyalty/balance/programs/{pid}/balance-definitions/{bdid}",
			bodyType: reflect.TypeFor[brevo.BalanceUpdateDefinitionParams](),
			respType: reflect.TypeFor[brevo.BalanceDefinition](),
		},
		{
			method: "delete",
			path:   "/loyalty/balance/programs/{pid}/balance-definitions/{bdid}",
		},
		{
			method:   "post",
			path:     "/loyalty/balance/programs/{pid}/balance-definitions/{bdid}/limits",
			bodyType: reflect.TypeFor[brevo.BalanceCreateLimitParams](),
			respType: reflect.TypeFor[brevo.BalanceLimit](),
		},
		{
			method:     "get",
			path:       "/loyalty/balance/programs/{pid}/balance-definitions/{bdid}/limits/{blid}",
			queryNames: []string{"version"},
			respType:   reflect.TypeFor[brevo.BalanceLimit](),
		},
		{
			method:   "put",
			path:     "/loyalty/balance/programs/{pid}/balance-definitions/{bdid}/limits/{blid}",
			bodyType: reflect.TypeFor[brevo.BalanceUpdateLimitParams](),
			respType: reflect.TypeFor[brevo.BalanceLimit](),
		},
		{
			method: "delete",
			path:   "/loyalty/balance/programs/{pid}/balance-definitions/{bdid}/limits/{blid}",
		},
		{
			method:     "get",
			path:       "/loyalty/balance/programs/{pid}/contact-balances",
			queryNames: []string{"includeInternal", "limit", "offset", "sort", "sortField", "balanceDefinitionId"},
			respType:   reflect.TypeFor[brevo.BalanceListContactBalancesResult](),
		},
		{
			method:   "post",
			path:     "/loyalty/balance/programs/{pid}/create-order",
			bodyType: reflect.TypeFor[brevo.BalanceCreateOrderParams](),
			respType: reflect.TypeFor[brevo.BalanceCreateOrderResult](),
		},
		{
			method:     "get",
			path:       "/loyalty/balance/programs/{pid}/subscriptions/{cid}/balances",
			queryNames: []string{"includeInternal"},
			respType:   reflect.TypeFor[brevo.BalanceListSubscriptionBalancesResult](),
		},
		{
			method:   "post",
			path:     "/loyalty/balance/programs/{pid}/subscriptions/{cid}/balances",
			bodyType: reflect.TypeFor[brevo.BalanceCreateSubscriptionParams](),
			respType: reflect.TypeFor[brevo.BalanceCreateSubscriptionResult](),
		},
		{
			method:     "get",
			path:       "/loyalty/balance/programs/{pid}/transaction-history",
			queryNames: []string{"limit", "offset", "sortField", "sort", "contactId", "balanceDefinitionId", "status", "transactionType", "loyaltySubscriptionId"},
			respType:   reflect.TypeFor[brevo.BalanceListTransactionHistoryResult](),
		},
		{
			method:   "post",
			path:     "/loyalty/balance/programs/{pid}/transactions",
			bodyType: reflect.TypeFor[brevo.BalanceBeginTransactionParams](),
			respType: reflect.TypeFor[brevo.Transaction](),
		},
		{
			method:   "post",
			path:     "/loyalty/balance/programs/{pid}/transactions/{tid}/cancel",
			respType: reflect.TypeFor[brevo.Transaction](),
		},
		{
			method:   "post",
			path:     "/loyalty/balance/programs/{pid}/transactions/{tid}/complete",
			respType: reflect.TypeFor[brevo.Transaction](),
		},
		{
			method:     "get",
			path:       "/loyalty/config/programs",
			queryNames: []string{"limit", "offset", "sort_field", "sort"},
			respType:   reflect.TypeFor[brevo.ProgramListResult](),
		},
		{
			method:   "post",
			path:     "/loyalty/config/programs",
			bodyType: reflect.TypeFor[brevo.ProgramCreateParams](),
			respType: reflect.TypeFor[brevo.LoyaltyProgram](),
		},
		{
			method:   "get",
			path:     "/loyalty/config/programs/{pid}",
			respType: reflect.TypeFor[brevo.LoyaltyProgram](),
		},
		{
			method:   "put",
			path:     "/loyalty/config/programs/{pid}",
			bodyType: reflect.TypeFor[brevo.ProgramUpdateParams](),
			respType: reflect.TypeFor[brevo.LoyaltyProgram](),
		},
		{
			method:   "patch",
			path:     "/loyalty/config/programs/{pid}",
			bodyType: reflect.TypeFor[brevo.ProgramUpdatePartialParams](),
			respType: reflect.TypeFor[brevo.LoyaltyProgram](),
		},
		{
			method: "delete",
			path:   "/loyalty/config/programs/{pid}",
		},
		{
			method:     "get",
			path:       "/loyalty/config/programs/{pid}/account-info",
			queryNames: []string{"contactId", "params", "loyaltySubscriptionId", "includeInternal"},
			respType:   reflect.TypeFor[brevo.ProgramGetAccountInfoResult](),
		},
		{
			method: "delete",
			path:   "/loyalty/config/programs/{pid}/contact/{cid}",
		},
		{
			method: "post",
			path:   "/loyalty/config/programs/{pid}/publish",
		},
		{
			method:   "post",
			path:     "/loyalty/config/programs/{pid}/subscription-members",
			bodyType: reflect.TypeFor[brevo.ProgramAddSubscriptionMemberParams](),
			respType: reflect.TypeFor[brevo.ProgramAddSubscriptionMemberResult](),
		},
		{
			method:     "delete",
			path:       "/loyalty/config/programs/{pid}/subscription-members",
			queryNames: []string{"memberContactIds"},
		},
		{
			method:   "post",
			path:     "/loyalty/config/programs/{pid}/subscriptions",
			bodyType: reflect.TypeFor[brevo.ProgramCreateSubscriptionParams](),
			respType: reflect.TypeFor[brevo.ProgramCreateSubscriptionResult](),
		},
		{
			method:   "get",
			path:     "/loyalty/offer/programs/{pid}/code-pools/{cpid}/codes-count",
			respType: reflect.TypeFor[brevo.RewardGetCodeCountResult](),
		},
		{
			method:     "get",
			path:       "/loyalty/offer/programs/{pid}/offers",
			queryNames: []string{"limit", "offset", "state", "version"},
			respType:   reflect.TypeFor[brevo.RewardListOffersResult](),
		},
		{
			method:   "post",
			path:     "/loyalty/offer/programs/{pid}/offers",
			bodyType: reflect.TypeFor[brevo.RewardCreateOfferParams](),
			respType: reflect.TypeFor[brevo.RewardCreateOfferResult](),
		},
		{
			method:   "post",
			path:     "/loyalty/offer/programs/{pid}/rewards/attribute",
			bodyType: reflect.TypeFor[brevo.RewardCreateVoucherParams](),
			respType: reflect.TypeFor[brevo.RewardCreateVoucherResult](),
		},
		{
			method:   "post",
			path:     "/loyalty/offer/programs/{pid}/rewards/redeem",
			bodyType: reflect.TypeFor[brevo.RewardRedeemVoucherParams](),
			respType: reflect.TypeFor[brevo.Redeem](),
		},
		{
			method:   "post",
			path:     "/loyalty/offer/programs/{pid}/rewards/redeem/{tid}/complete",
			respType: reflect.TypeFor[brevo.Redeem](),
		},
		{
			method:     "delete",
			path:       "/loyalty/offer/programs/{pid}/rewards/revoke",
			queryNames: []string{"attributedRewardIds"},
		},
		{
			method:   "post",
			path:     "/loyalty/offer/programs/{pid}/rewards/validate",
			bodyType: reflect.TypeFor[brevo.RewardValidateParams](),
			respType: reflect.TypeFor[brevo.RewardValidateResult](),
		},
		{
			method:     "get",
			path:       "/loyalty/offer/programs/{pid}/rewards/{rid}",
			queryNames: []string{"version"},
			respType:   reflect.TypeFor[brevo.RewardGetResult](),
		},
		{
			method:     "get",
			path:       "/loyalty/offer/programs/{pid}/vouchers",
			queryNames: []string{"limit", "offset", "sort", "sortField", "contactId", "metadata_key_value", "rewardId"},
			respType:   reflect.TypeFor[brevo.RewardListVouchersResult](),
		},
		{
			method:   "post",
			path:     "/loyalty/tier/programs/{pid}/contacts/{cid}/tiers/{tid}",
			respType: reflect.TypeFor[brevo.TierAssignSubscriptionResult](),
		},
		{
			method:     "get",
			path:       "/loyalty/tier/programs/{pid}/tier-groups",
			queryNames: []string{"version"},
			respType:   reflect.TypeFor[brevo.TierListGroupsResult](),
		},
		{
			method:   "post",
			path:     "/loyalty/tier/programs/{pid}/tier-groups",
			bodyType: reflect.TypeFor[brevo.TierCreateGroupParams](),
			respType: reflect.TypeFor[brevo.TierGroup](),
		},
		{
			method:     "get",
			path:       "/loyalty/tier/programs/{pid}/tier-groups/{gid}",
			queryNames: []string{"version"},
			respType:   reflect.TypeFor[brevo.TierGroup](),
		},
		{
			method:   "put",
			path:     "/loyalty/tier/programs/{pid}/tier-groups/{gid}",
			bodyType: reflect.TypeFor[brevo.TierUpdateGroupParams](),
			respType: reflect.TypeFor[brevo.TierGroup](),
		},
		{
			method:   "delete",
			path:     "/loyalty/tier/programs/{pid}/tier-groups/{gid}",
			respType: reflect.TypeFor[string](),
		},
		{
			method:   "post",
			path:     "/loyalty/tier/programs/{pid}/tier-groups/{gid}/tiers",
			bodyType: reflect.TypeFor[brevo.TierCreateParams](),
			respType: reflect.TypeFor[brevo.Tier](),
		},
		{
			method:     "get",
			path:       "/loyalty/tier/programs/{pid}/tiers",
			queryNames: []string{"version"},
			respType:   reflect.TypeFor[brevo.TierListResult](),
		},
		{
			method:   "put",
			path:     "/loyalty/tier/programs/{pid}/tiers/{tid}",
			bodyType: reflect.TypeFor[brevo.TierUpdateParams](),
			respType: reflect.TypeFor[brevo.Tier](),
		},
		{
			method:   "delete",
			path:     "/loyalty/tier/programs/{pid}/tiers/{tid}",
			respType: reflect.TypeFor[string](),
		},
		{
			method:     "get",
			path:       "/wallet/passes/{passId}/installUrl/{contactId}",
			queryNames: []string{"byExtId"},
			respType:   reflect.TypeFor[brevo.WalletPassInstallURL](),
		},
		{
			method:   "post",
			path:     "/wallet/passes/{installationId}/redeem",
			bodyType: reflect.TypeFor[brevo.WalletPassRedeemParams](),
			respType: reflect.TypeFor[brevo.WalletPassRedeemResult](),
		},
		{
			method:     "get",
			path:       "/automation/catalog",
			queryNames: []string{"category"},
			respType:   reflect.TypeFor[brevo.AutomationGetCatalogResult](),
		},
		{
			method:   "get",
			path:     "/automation/catalog/{type}/schema",
			respType: reflect.TypeFor[brevo.AutomationGetStepSchemaResult](),
		},
		{
			method:     "get",
			path:       "/automation/workflows",
			queryNames: []string{"name", "status", "limit", "offset", "triggerTypes"},
			respType:   reflect.TypeFor[brevo.AutomationListWorkflowsResult](),
		},
		{
			method:   "post",
			path:     "/automation/workflows",
			bodyType: reflect.TypeFor[brevo.AutomationCreateWorkflowParams](),
			respType: reflect.TypeFor[brevo.AutomationCreateWorkflowResult](),
		},
		{
			method:     "post",
			path:       "/automation/workflows/validate",
			bodyType:   reflect.TypeFor[brevo.ValidateWorkflowParams](),
			queryNames: []string{"workflow_id"},
			respType:   reflect.TypeFor[brevo.AutomationValidateWorkflowResult](),
		},
		{
			method:     "get",
			path:       "/automation/workflows/{workflowId}",
			queryNames: []string{"format"},
			respType:   reflect.TypeFor[brevo.AutomationGetWorkflowResult](),
		},
		{
			method:   "put",
			path:     "/automation/workflows/{workflowId}",
			bodyType: reflect.TypeFor[brevo.UpdateWorkflowParams](),
			respType: reflect.TypeFor[brevo.AutomationUpdateWorkflowResult](),
		},
		{
			method:     "get",
			path:       "/automation/workflows/{workflowId}/metrics",
			queryNames: []string{"date_range", "from_date", "to_date", "include"},
			respType:   reflect.TypeFor[brevo.AutomationWorkflowMetrics](),
		},
		{
			method:   "put",
			path:     "/automation/workflows/{workflowId}/status",
			bodyType: reflect.TypeFor[brevo.UpdateWorkflowStatusParams](),
			respType: reflect.TypeFor[brevo.AutomationUpdateWorkflowStatusResult](),
		},
		{
			method:     "get",
			path:       "/emailCampaigns",
			queryNames: []string{"type", "status", "statistics", "startDate", "endDate", "limit", "offset", "sort", "excludeHtmlContent", "excludePdfAttachment"},
			respType:   reflect.TypeFor[brevo.EmailCampaignListResult](),
		},
		{
			method:   "post",
			path:     "/emailCampaigns",
			bodyType: reflect.TypeFor[brevo.EmailCampaignCreateParams](),
			respType: reflect.TypeFor[brevo.IDResult](),
		},
		{
			method:   "post",
			path:     "/emailCampaigns/images",
			bodyType: reflect.TypeFor[brevo.UploadCampaignImageParams](),
			respType: reflect.TypeFor[brevo.UploadCampaignImageResult](),
		},
		{
			method:     "get",
			path:       "/emailCampaigns/{campaignId}",
			queryNames: []string{"statistics", "excludeHtmlContent"},
			respType:   reflect.TypeFor[brevo.EmailCampaignListResultCampaignItem](),
		},
		{
			method:   "put",
			path:     "/emailCampaigns/{campaignId}",
			bodyType: reflect.TypeFor[brevo.EmailCampaignUpdateParams](),
		},
		{
			method: "delete",
			path:   "/emailCampaigns/{campaignId}",
		},
		{
			method:   "get",
			path:     "/emailCampaigns/{campaignId}/abTestCampaignResult",
			respType: reflect.TypeFor[brevo.EmailCampaignGetABTestResult](),
		},
		{
			method:   "post",
			path:     "/emailCampaigns/{campaignId}/exportRecipients",
			bodyType: reflect.TypeFor[brevo.EmailCampaignExportRecipientsParams](),
			respType: reflect.TypeFor[brevo.ProcessIDResult](),
		},
		{
			method: "post",
			path:   "/emailCampaigns/{campaignId}/sendNow",
		},
		{
			method:   "post",
			path:     "/emailCampaigns/{campaignId}/sendReport",
			bodyType: reflect.TypeFor[brevo.SendReportParams](),
		},
		{
			method:   "post",
			path:     "/emailCampaigns/{campaignId}/sendTest",
			bodyType: reflect.TypeFor[brevo.SendTestEmailParams](),
		},
		{
			method:   "get",
			path:     "/emailCampaigns/{campaignId}/sharedUrl",
			respType: reflect.TypeFor[brevo.EmailCampaignGetSharedURLResult](),
		},
		{
			method:   "put",
			path:     "/emailCampaigns/{campaignId}/status",
			bodyType: reflect.TypeFor[brevo.UpdateCampaignStatusParams](),
		},
		{
			method:     "get",
			path:       "/smsCampaigns",
			queryNames: []string{"status", "startDate", "endDate", "limit", "offset", "sort"},
			respType:   reflect.TypeFor[brevo.SMSCampaignListResult](),
		},
		{
			method:   "post",
			path:     "/smsCampaigns",
			bodyType: reflect.TypeFor[brevo.SMSCampaignCreateParams](),
			respType: reflect.TypeFor[brevo.IDResult](),
		},
		{
			method:   "get",
			path:     "/smsCampaigns/{campaignId}",
			respType: reflect.TypeFor[brevo.SMSCampaignGetResult](),
		},
		{
			method:   "put",
			path:     "/smsCampaigns/{campaignId}",
			bodyType: reflect.TypeFor[brevo.SMSCampaignUpdateParams](),
		},
		{
			method: "delete",
			path:   "/smsCampaigns/{campaignId}",
		},
		{
			method:   "post",
			path:     "/smsCampaigns/{campaignId}/exportRecipients",
			bodyType: reflect.TypeFor[brevo.SMSCampaignExportRecipientsParams](),
			respType: reflect.TypeFor[brevo.ProcessIDResult](),
		},
		{
			method: "post",
			path:   "/smsCampaigns/{campaignId}/sendNow",
		},
		{
			method:   "post",
			path:     "/smsCampaigns/{campaignId}/sendReport",
			bodyType: reflect.TypeFor[brevo.SendReportParams](),
		},
		{
			method:   "post",
			path:     "/smsCampaigns/{campaignId}/sendTest",
			bodyType: reflect.TypeFor[brevo.SMSCampaignSendTestParams](),
		},
		{
			method:   "put",
			path:     "/smsCampaigns/{campaignId}/status",
			bodyType: reflect.TypeFor[brevo.UpdateCampaignStatusParams](),
		},
		{
			method:     "get",
			path:       "/whatsappCampaigns",
			queryNames: []string{"startDate", "endDate", "limit", "offset", "sort"},
			respType:   reflect.TypeFor[brevo.WhatsAppCampaignListResult](),
		},
		{
			method:   "post",
			path:     "/whatsappCampaigns",
			bodyType: reflect.TypeFor[brevo.WhatsAppCampaignCreateParams](),
			respType: reflect.TypeFor[brevo.IDResult](),
		},
		{
			method:   "get",
			path:     "/whatsappCampaigns/config",
			respType: reflect.TypeFor[brevo.WhatsAppCampaignGetConfigResult](),
		},
		{
			method:   "post",
			path:     "/whatsappCampaigns/template",
			bodyType: reflect.TypeFor[brevo.WhatsAppCampaignCreateTemplateParams](),
			respType: reflect.TypeFor[brevo.IDResult](),
		},
		{
			method:     "get",
			path:       "/whatsappCampaigns/template-list",
			queryNames: []string{"startDate", "endDate", "limit", "offset", "sort", "source"},
			respType:   reflect.TypeFor[brevo.WhatsAppCampaignListTemplatesResult](),
		},
		{
			method: "post",
			path:   "/whatsappCampaigns/template/approval/{templateId}",
		},
		{
			method:   "get",
			path:     "/whatsappCampaigns/{campaignId}",
			respType: reflect.TypeFor[brevo.WhatsAppCampaignGetResult](),
		},
		{
			method:   "put",
			path:     "/whatsappCampaigns/{campaignId}",
			bodyType: reflect.TypeFor[brevo.WhatsAppCampaignUpdateParams](),
		},
		{
			method: "delete",
			path:   "/whatsappCampaigns/{campaignId}",
		},
		{
			method:     "get",
			path:       "/companies",
			queryNames: []string{"filters[attributes.name]", "linkedContactsIds", "linkedDealsIds", "modifiedSince", "createdSince", "page", "limit", "sort", "sortBy"},
			respType:   reflect.TypeFor[brevo.CompaniesListResult](),
		},
		{
			method:   "post",
			path:     "/companies",
			bodyType: reflect.TypeFor[brevo.CreateCompanyParams](),
			respType: reflect.TypeFor[brevo.StringIDResult](),
		},
		{
			method:      "post",
			path:        "/companies/import",
			respType:    reflect.TypeFor[brevo.ProcessIDResult](),
			isMultipart: true,
		},
		{
			method:   "patch",
			path:     "/companies/link-unlink/{id}",
			bodyType: reflect.TypeFor[brevo.CompaniesLinkUnlinkParams](),
		},
		{
			method:   "get",
			path:     "/companies/{id}",
			respType: reflect.TypeFor[brevo.Company](),
		},
		{
			method:   "patch",
			path:     "/companies/{id}",
			bodyType: reflect.TypeFor[brevo.UpdateCompanyParams](),
			respType: reflect.TypeFor[brevo.Company](),
		},
		{
			method: "delete",
			path:   "/companies/{id}",
		},
		{
			method:   "post",
			path:     "/crm/attributes",
			bodyType: reflect.TypeFor[brevo.CompaniesCreateAttributeParams](),
			respType: reflect.TypeFor[brevo.StringIDResult](),
		},
		{
			method:   "patch",
			path:     "/crm/attributes/{id}",
			bodyType: reflect.TypeFor[brevo.CompaniesUpdateAttributeParams](),
		},
		{
			method: "delete",
			path:   "/crm/attributes/{id}",
		},
		{
			method:   "get",
			path:     "/crm/attributes/companies",
			respType: reflect.TypeFor[[]brevo.CRMAttribute](),
		},
		{
			method:   "get",
			path:     "/crm/attributes/deals",
			respType: reflect.TypeFor[[]brevo.CRMAttribute](),
		},
		{
			method:     "get",
			path:       "/crm/deals",
			queryNames: []string{"filters[attributes.deal_name]", "filters[attributes.deal_owner]", "filters[attributes.deal_stage]", "filters[attributes.pipeline]", "filters[linkedCompaniesIds]", "filters[linkedContactsIds]", "modifiedSince", "createdSince", "offset", "limit", "sort", "sortBy"},
			respType:   reflect.TypeFor[brevo.DealsListResult](),
		},
		{
			method:   "post",
			path:     "/crm/deals",
			bodyType: reflect.TypeFor[brevo.CreateDealParams](),
			respType: reflect.TypeFor[brevo.StringIDResult](),
		},
		{
			method:      "post",
			path:        "/crm/deals/import",
			respType:    reflect.TypeFor[brevo.ProcessIDResult](),
			isMultipart: true,
		},
		{
			method:   "patch",
			path:     "/crm/deals/link-unlink/{id}",
			bodyType: reflect.TypeFor[brevo.DealsLinkUnlinkParams](),
		},
		{
			method:   "get",
			path:     "/crm/deals/{id}",
			respType: reflect.TypeFor[brevo.Deal](),
		},
		{
			method:   "patch",
			path:     "/crm/deals/{id}",
			bodyType: reflect.TypeFor[brevo.UpdateDealParams](),
		},
		{
			method: "delete",
			path:   "/crm/deals/{id}",
		},
		{
			method:     "get",
			path:       "/crm/files",
			queryNames: []string{"entity", "entityIds", "dateFrom", "dateTo", "offset", "limit", "sort"},
			respType:   reflect.TypeFor[[]brevo.FileData](),
		},
		{
			method:      "post",
			path:        "/crm/files",
			respType:    reflect.TypeFor[brevo.FileData](),
			isMultipart: true,
		},
		{
			method:   "get",
			path:     "/crm/files/{id}",
			respType: reflect.TypeFor[brevo.FilesDownloadLinkResult](),
		},
		{
			method: "delete",
			path:   "/crm/files/{id}",
		},
		{
			method:   "get",
			path:     "/crm/files/{id}/data",
			respType: reflect.TypeFor[brevo.FileData](),
		},
		{
			method:     "get",
			path:       "/crm/notes",
			queryNames: []string{"entity", "entityIds", "dateFrom", "dateTo", "offset", "limit", "sort"},
			respType:   reflect.TypeFor[[]brevo.Note](),
		},
		{
			method:   "post",
			path:     "/crm/notes",
			bodyType: reflect.TypeFor[brevo.NoteDataParams](),
			respType: reflect.TypeFor[brevo.StringIDResult](),
		},
		{
			method:   "get",
			path:     "/crm/notes/{id}",
			respType: reflect.TypeFor[brevo.Note](),
		},
		{
			method:   "patch",
			path:     "/crm/notes/{id}",
			bodyType: reflect.TypeFor[brevo.NoteDataParams](),
		},
		{
			method: "delete",
			path:   "/crm/notes/{id}",
		},
		{
			method:   "get",
			path:     "/crm/pipeline/details",
			respType: reflect.TypeFor[brevo.Pipeline](),
		},
		{
			method:   "get",
			path:     "/crm/pipeline/details/all",
			respType: reflect.TypeFor[[]brevo.Pipeline](),
		},
		{
			method:   "get",
			path:     "/crm/pipeline/details/{pipelineID}",
			respType: reflect.TypeFor[[]brevo.Pipeline](),
		},
		{
			method:     "get",
			path:       "/crm/tasks",
			queryNames: []string{"filter[type]", "filter[status]", "filter[date]", "filter[assignTo]", "filter[contacts]", "filter[deals]", "filter[companies]", "dateFrom", "dateTo", "offset", "limit", "sort", "sortBy"},
			respType:   reflect.TypeFor[brevo.TasksListResult](),
		},
		{
			method:   "post",
			path:     "/crm/tasks",
			bodyType: reflect.TypeFor[brevo.CreateTaskParams](),
			respType: reflect.TypeFor[brevo.StringIDResult](),
		},
		{
			method:   "get",
			path:     "/crm/tasks/{id}",
			respType: reflect.TypeFor[brevo.Task](),
		},
		{
			method:   "patch",
			path:     "/crm/tasks/{id}",
			bodyType: reflect.TypeFor[brevo.UpdateTaskParams](),
		},
		{
			method: "delete",
			path:   "/crm/tasks/{id}",
		},
		{
			method:   "get",
			path:     "/crm/tasktypes",
			respType: reflect.TypeFor[[]brevo.TasksListTypesResultItem](),
		},
		{
			method:   "post",
			path:     "/whatsapp/sendMessage",
			bodyType: reflect.TypeFor[brevo.SendWhatsAppParams](),
			respType: reflect.TypeFor[brevo.MessageIDResult](),
		},
		{
			method:     "get",
			path:       "/whatsapp/statistics/events",
			queryNames: []string{"limit", "offset", "startDate", "endDate", "days", "contactNumber", "event", "sort"},
			respType:   reflect.TypeFor[brevo.WhatsAppListEventsResult](),
		},
		{
			method:     "get",
			path:       "/smtp/blockedContacts",
			queryNames: []string{"startDate", "endDate", "limit", "offset", "senders", "sort"},
			respType:   reflect.TypeFor[brevo.EmailListBlockedContactsResult](),
		},
		{
			method: "delete",
			path:   "/smtp/blockedContacts/{email}",
		},
		{
			method:   "get",
			path:     "/smtp/blockedDomains",
			respType: reflect.TypeFor[brevo.EmailListBlockedDomainsResult](),
		},
		{
			method:   "post",
			path:     "/smtp/blockedDomains",
			bodyType: reflect.TypeFor[brevo.EmailBlockDomainParams](),
		},
		{
			method: "delete",
			path:   "/smtp/blockedDomains/{domain}",
		},
		{
			method:   "post",
			path:     "/smtp/deleteHardbounces",
			bodyType: reflect.TypeFor[brevo.EmailDeleteHardBouncesParams](),
		},
		{
			method:   "post",
			path:     "/smtp/email",
			bodyType: reflect.TypeFor[brevo.SendEmailParams](),
			respType: reflect.TypeFor[brevo.SendEmailResult](),
		},
		{
			method: "delete",
			path:   "/smtp/email/{identifier}",
		},
		{
			method:     "get",
			path:       "/smtp/emailStatus/{identifier}",
			queryNames: []string{"startDate", "endDate", "sort", "status", "limit", "offset"},
			respType:   reflect.TypeFor[brevo.EmailListScheduledStatusResult](),
		},
		{
			method:     "get",
			path:       "/smtp/emails",
			queryNames: []string{"email", "templateId", "messageId", "startDate", "endDate", "sort", "limit", "offset"},
			respType:   reflect.TypeFor[brevo.EmailListResult](),
		},
		{
			method:   "get",
			path:     "/smtp/emails/{uuid}",
			respType: reflect.TypeFor[brevo.EmailGetResult](),
		},
		{
			method:     "delete",
			path:       "/smtp/log/{identifier}",
			queryNames: []string{"from_date", "to_date"},
		},
		{
			method:     "get",
			path:       "/smtp/statistics/aggregatedReport",
			queryNames: []string{"startDate", "endDate", "days", "tag"},
			respType:   reflect.TypeFor[brevo.EmailGetAggregatedReportResult](),
		},
		{
			method:     "get",
			path:       "/smtp/statistics/events",
			queryNames: []string{"limit", "offset", "startDate", "endDate", "days", "email", "event", "tags", "messageId", "templateId", "sort"},
			respType:   reflect.TypeFor[brevo.EmailListEventsResult](),
		},
		{
			method:     "get",
			path:       "/smtp/statistics/reports",
			queryNames: []string{"limit", "offset", "startDate", "endDate", "days", "tag", "sort"},
			respType:   reflect.TypeFor[brevo.EmailListReportsResult](),
		},
		{
			method:   "post",
			path:     "/smtp/template/convert-html",
			bodyType: reflect.TypeFor[brevo.EditorConvertHTMLParams](),
			respType: reflect.TypeFor[brevo.EditorConvertHTMLResult](),
		},
		{
			method:   "post",
			path:     "/smtp/template/preview",
			bodyType: reflect.TypeFor[brevo.PreviewTemplateParams](),
			respType: reflect.TypeFor[brevo.EmailPreviewTemplateResult](),
		},
		{
			method:   "post",
			path:     "/smtp/template/user-templates",
			bodyType: reflect.TypeFor[brevo.EditorCreateTemplateParams](),
			respType: reflect.TypeFor[brevo.EditorCreateTemplateResult](),
		},
		{
			method:   "put",
			path:     "/smtp/template/user-templates/{templateId}",
			bodyType: reflect.TypeFor[brevo.EditorUpdateTemplateParams](),
			respType: reflect.TypeFor[brevo.EditorCreateTemplateResult](),
		},
		{
			method:     "get",
			path:       "/smtp/templates",
			queryNames: []string{"templateStatus", "limit", "offset", "sort", "editorType"},
			respType:   reflect.TypeFor[brevo.EmailListTemplatesResult](),
		},
		{
			method:   "post",
			path:     "/smtp/templates",
			bodyType: reflect.TypeFor[brevo.EmailCreateTemplateParams](),
			respType: reflect.TypeFor[brevo.IDResult](),
		},
		{
			method:   "get",
			path:     "/smtp/templates/{templateId}",
			respType: reflect.TypeFor[brevo.SMTPTemplate](),
		},
		{
			method:   "put",
			path:     "/smtp/templates/{templateId}",
			bodyType: reflect.TypeFor[brevo.EmailUpdateTemplateParams](),
		},
		{
			method: "delete",
			path:   "/smtp/templates/{templateId}",
		},
		{
			method:   "post",
			path:     "/smtp/templates/{templateId}/sendTest",
			bodyType: reflect.TypeFor[brevo.SendTestEmailParams](),
		},
		{
			method:   "post",
			path:     "/transactionalSMS/send",
			bodyType: reflect.TypeFor[brevo.SendSMSParams](),
			respType: reflect.TypeFor[brevo.SMSSendResult](),
		},
		{
			method:   "post",
			path:     "/transactionalSMS/sms",
			bodyType: reflect.TypeFor[brevo.SendSMSParams](),
			respType: reflect.TypeFor[brevo.SMSSendAsyncResult](),
		},
		{
			method:     "get",
			path:       "/transactionalSMS/statistics/aggregatedReport",
			queryNames: []string{"startDate", "endDate", "days", "tag"},
			respType:   reflect.TypeFor[brevo.SMSGetAggregatedReportResult](),
		},
		{
			method:     "get",
			path:       "/transactionalSMS/statistics/events",
			queryNames: []string{"limit", "startDate", "endDate", "offset", "days", "phoneNumber", "event", "tags", "sort"},
			respType:   reflect.TypeFor[brevo.SMSListEventsResult](),
		},
		{
			method:     "get",
			path:       "/transactionalSMS/statistics/reports",
			queryNames: []string{"startDate", "endDate", "days", "tag", "sort"},
			respType:   reflect.TypeFor[brevo.SMSListReportsResult](),
		},
		{
			method:     "get",
			path:       "/transactionalSMS/templates",
			queryNames: []string{"limit", "offset", "sort"},
			respType:   reflect.TypeFor[brevo.SMSTemplateListResult](),
		},
	}
}

// TestOpenAPIFieldsReflection proves that every body, query, and 2xx response
// field declared in openapi/openapi.json (including nested objects) is present
// as a typed Go struct field on the operation's request/response types, and
// that raw JSON types (json.RawMessage, map[string]any, any) are rejected
// whenever the OpenAPI schema defines properties.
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

	bindings := brevoOperationBindings()

	pathsObj, _ := root["paths"].(map[string]any)
	opCount := 0
	for _, rawItem := range pathsObj {
		item, _ := rawItem.(map[string]any)
		for _, m := range []string{"get", "post", "put", "patch", "delete", "head", "options"} {
			if _, ok := item[m]; ok {
				opCount++
			}
		}
	}
	if len(bindings) != opCount {
		t.Fatalf("bindings count %d != OpenAPI operations count %d", len(bindings), opCount)
	}

	for _, b := range bindings {
		item, ok := pathsObj[b.path].(map[string]any)
		if !ok {
			t.Fatalf("path %s missing from openapi/openapi.json", b.path)
		}
		op, ok := item[b.method].(map[string]any)
		if !ok {
			t.Fatalf("operation %s %s missing from openapi/openapi.json", strings.ToUpper(b.method), b.path)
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

		if !b.isMultipart {
			if rb := resolveSchemaRef(root, op["requestBody"], 0); rb != nil {
				for _, problem := range validateMediaAgainstType(root, rb["content"], b.bodyType, label+" body") {
					// Brevo's OpenAPI defines Firstname/Lastname as example keys inside the
					// free-form params map of POST /smtp/template/preview.
					if strings.HasPrefix(problem, "POST /smtp/template/preview body.params:") {
						continue
					}
					t.Error(problem)
				}
			}
		}

		if !b.isBinary {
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

// isRawJSONType reports whether t is json.RawMessage, an interface/any, or a
// map (which must not stand in for an OpenAPI object with explicit properties).
func isRawJSONType(t reflect.Type) bool {
	if t == reflect.TypeFor[json.RawMessage]() {
		return true
	}
	return t.Kind() == reflect.Interface || t.Kind() == reflect.Map
}

// unwrapPointer strips leading pointer indirections and unwraps optional or
// nullable wrapper structs (generic types with no JSON fields that carry an
// inner value via Get() (T, bool) or a value/Value field).
func unwrapPointer(t reflect.Type) reflect.Type {
	for t != nil {
		if t.Kind() == reflect.Pointer {
			t = t.Elem()
			continue
		}
		if t.Kind() == reflect.Struct && len(structJSONFieldTypes(t)) == 0 {
			if m, ok := t.MethodByName("Get"); ok && m.Type.NumIn() == 1 && m.Type.NumOut() == 2 && m.Type.Out(1).Kind() == reflect.Bool {
				t = m.Type.Out(0)
				continue
			}
			if f, ok := t.FieldByName("value"); ok && f.Type != t {
				t = f.Type
				continue
			}
			if f, ok := t.FieldByName("Value"); ok && f.Type != t {
				t = f.Type
				continue
			}
		}
		break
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
