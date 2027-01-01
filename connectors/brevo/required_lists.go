package brevo

import "encoding/json"

// MarshalJSON encodes [CorporateUnlinkGroupSubAccountsParams] ensuring required
// array fields marshal as [] instead of null without mutating the caller's
// value.
func (p CorporateUnlinkGroupSubAccountsParams) MarshalJSON() ([]byte, error) {
	type alias CorporateUnlinkGroupSubAccountsParams
	p.SubAccountIDs = nonNilSlice(p.SubAccountIDs)
	return json.Marshal(alias(p))
}

// MarshalJSON encodes [AssociateSubAccountIPParams] ensuring required array
// fields marshal as [] instead of null without mutating the caller's value.
func (p AssociateSubAccountIPParams) MarshalJSON() ([]byte, error) {
	type alias AssociateSubAccountIPParams
	p.IDs = nonNilSlice(p.IDs)
	return json.Marshal(alias(p))
}

// MarshalJSON encodes [DissociateSubAccountIPParams] ensuring required array
// fields marshal as [] instead of null without mutating the caller's value.
func (p DissociateSubAccountIPParams) MarshalJSON() ([]byte, error) {
	type alias DissociateSubAccountIPParams
	p.IDs = nonNilSlice(p.IDs)
	return json.Marshal(alias(p))
}

// MarshalJSON encodes [CorporateInviteUserParams] ensuring required array
// fields marshal as [] instead of null without mutating the caller's value.
func (p CorporateInviteUserParams) MarshalJSON() ([]byte, error) {
	type alias CorporateInviteUserParams
	p.Privileges = nonNilSlice(p.Privileges)
	return json.Marshal(alias(p))
}

// MarshalJSON encodes [CorporateUpdateUserPermissionsParams] ensuring required
// array fields marshal as [] instead of null without mutating the caller's
// value.
func (p CorporateUpdateUserPermissionsParams) MarshalJSON() ([]byte, error) {
	type alias CorporateUpdateUserPermissionsParams
	p.Privileges = nonNilSlice(p.Privileges)
	return json.Marshal(alias(p))
}

// MarshalJSON encodes [CustomRoleParamsPrivilegeItem] ensuring required array
// fields marshal as [] instead of null without mutating the caller's value.
func (p CustomRoleParamsPrivilegeItem) MarshalJSON() ([]byte, error) {
	type alias CustomRoleParamsPrivilegeItem
	p.Permissions = nonNilSlice(p.Permissions)
	return json.Marshal(alias(p))
}

// MarshalJSON encodes [CustomObjectUpsertBatchParams] ensuring required array
// fields marshal as [] instead of null without mutating the caller's value.
func (p CustomObjectUpsertBatchParams) MarshalJSON() ([]byte, error) {
	type alias CustomObjectUpsertBatchParams
	p.Records = nonNilSlice(p.Records)
	return json.Marshal(alias(p))
}

// MarshalJSON encodes [CustomObjectUpsertBatchItemAssociationItem] ensuring
// required array fields marshal as [] instead of null without mutating the
// caller's value.
func (p CustomObjectUpsertBatchItemAssociationItem) MarshalJSON() ([]byte, error) {
	type alias CustomObjectUpsertBatchItemAssociationItem
	p.Records = nonNilSlice(p.Records)
	return json.Marshal(alias(p))
}

// MarshalJSON encodes [CreateDOIContactParams] ensuring required array fields
// marshal as [] instead of null without mutating the caller's value.
func (p CreateDOIContactParams) MarshalJSON() ([]byte, error) {
	type alias CreateDOIContactParams
	p.IncludeListIDs = nonNilSlice(p.IncludeListIDs)
	return json.Marshal(alias(p))
}

// MarshalJSON encodes [EcommerceUpsertCategoriesBatchParams] ensuring required
// array fields marshal as [] instead of null without mutating the caller's
// value.
func (p EcommerceUpsertCategoriesBatchParams) MarshalJSON() ([]byte, error) {
	type alias EcommerceUpsertCategoriesBatchParams
	p.Categories = nonNilSlice(p.Categories)
	return json.Marshal(alias(p))
}

// MarshalJSON encodes [CouponsCreateParams] ensuring required array fields
// marshal as [] instead of null without mutating the caller's value.
func (p CouponsCreateParams) MarshalJSON() ([]byte, error) {
	type alias CouponsCreateParams
	p.Coupons = nonNilSlice(p.Coupons)
	return json.Marshal(alias(p))
}

// MarshalJSON encodes [OrderParams] ensuring required array fields marshal as
// [] instead of null without mutating the caller's value.
func (p OrderParams) MarshalJSON() ([]byte, error) {
	type alias OrderParams
	p.Products = nonNilSlice(p.Products)
	return json.Marshal(alias(p))
}

// MarshalJSON encodes [EcommerceCreateOrdersBatchParams] ensuring required
// array fields marshal as [] instead of null without mutating the caller's
// value.
func (p EcommerceCreateOrdersBatchParams) MarshalJSON() ([]byte, error) {
	type alias EcommerceCreateOrdersBatchParams
	p.Orders = nonNilSlice(p.Orders)
	return json.Marshal(alias(p))
}

// MarshalJSON encodes [EcommerceUpsertProductsBatchParams] ensuring required
// array fields marshal as [] instead of null without mutating the caller's
// value.
func (p EcommerceUpsertProductsBatchParams) MarshalJSON() ([]byte, error) {
	type alias EcommerceUpsertProductsBatchParams
	p.Products = nonNilSlice(p.Products)
	return json.Marshal(alias(p))
}

// MarshalJSON encodes [EcommerceUpsertWishlistsBatchParams] ensuring required
// array fields marshal as [] instead of null without mutating the caller's
// value.
func (p EcommerceUpsertWishlistsBatchParams) MarshalJSON() ([]byte, error) {
	type alias EcommerceUpsertWishlistsBatchParams
	p.Wishlists = nonNilSlice(p.Wishlists)
	return json.Marshal(alias(p))
}

// MarshalJSON encodes [TrackEventsBatchParams] ensuring required array fields
// marshal as [] instead of null without mutating the caller's value.
func (p TrackEventsBatchParams) MarshalJSON() ([]byte, error) {
	type alias TrackEventsBatchParams
	p.Events = nonNilSlice(p.Events)
	return json.Marshal(alias(p))
}

// MarshalJSON encodes [ProgramAddSubscriptionMemberParams] ensuring required
// array fields marshal as [] instead of null without mutating the caller's
// value.
func (p ProgramAddSubscriptionMemberParams) MarshalJSON() ([]byte, error) {
	type alias ProgramAddSubscriptionMemberParams
	p.MemberContactIDs = nonNilSlice(p.MemberContactIDs)
	return json.Marshal(alias(p))
}

// MarshalJSON encodes [TierUpdateGroupParams] ensuring required array fields
// marshal as [] instead of null without mutating the caller's value.
func (p TierUpdateGroupParams) MarshalJSON() ([]byte, error) {
	type alias TierUpdateGroupParams
	p.TierOrder = nonNilSlice(p.TierOrder)
	return json.Marshal(alias(p))
}

// MarshalJSON encodes [TierCreateParams] ensuring required array fields
// marshal as [] instead of null without mutating the caller's value.
func (p TierCreateParams) MarshalJSON() ([]byte, error) {
	type alias TierCreateParams
	p.AccessConditions = nonNilSlice(p.AccessConditions)
	return json.Marshal(alias(p))
}

// MarshalJSON encodes [TierUpdateParams] ensuring required array fields
// marshal as [] instead of null without mutating the caller's value.
func (p TierUpdateParams) MarshalJSON() ([]byte, error) {
	type alias TierUpdateParams
	p.AccessConditions = nonNilSlice(p.AccessConditions)
	p.TierRewards = nonNilSlice(p.TierRewards)
	return json.Marshal(alias(p))
}

// MarshalJSON encodes [AutomationCreateWorkflowParams] ensuring required array
// fields marshal as [] instead of null without mutating the caller's value.
func (p AutomationCreateWorkflowParams) MarshalJSON() ([]byte, error) {
	type alias AutomationCreateWorkflowParams
	p.Triggers = nonNilSlice(p.Triggers)
	p.Steps = nonNilSlice(p.Steps)
	return json.Marshal(alias(p))
}

// MarshalJSON encodes [ValidateWorkflowParams] ensuring required array fields
// marshal as [] instead of null without mutating the caller's value.
func (p ValidateWorkflowParams) MarshalJSON() ([]byte, error) {
	type alias ValidateWorkflowParams
	p.Triggers = nonNilSlice(p.Triggers)
	p.Steps = nonNilSlice(p.Steps)
	return json.Marshal(alias(p))
}

// MarshalJSON encodes [UpdateWorkflowParams] ensuring required array fields
// marshal as [] instead of null without mutating the caller's value.
func (p UpdateWorkflowParams) MarshalJSON() ([]byte, error) {
	type alias UpdateWorkflowParams
	p.Triggers = nonNilSlice(p.Triggers)
	p.Steps = nonNilSlice(p.Steps)
	return json.Marshal(alias(p))
}

// MarshalJSON encodes [SendReportParamsEmail] ensuring required array fields
// marshal as [] instead of null without mutating the caller's value.
func (p SendReportParamsEmail) MarshalJSON() ([]byte, error) {
	type alias SendReportParamsEmail
	p.To = nonNilSlice(p.To)
	return json.Marshal(alias(p))
}

// MarshalJSON encodes [SMSCampaignCreateParamsRecipients] ensuring required
// array fields marshal as [] instead of null without mutating the caller's
// value.
func (p SMSCampaignCreateParamsRecipients) MarshalJSON() ([]byte, error) {
	type alias SMSCampaignCreateParamsRecipients
	p.ListIDs = nonNilSlice(p.ListIDs)
	return json.Marshal(alias(p))
}

// MarshalJSON encodes [SMSCampaignUpdateParamsRecipients] ensuring required
// array fields marshal as [] instead of null without mutating the caller's
// value.
func (p SMSCampaignUpdateParamsRecipients) MarshalJSON() ([]byte, error) {
	type alias SMSCampaignUpdateParamsRecipients
	p.ListIDs = nonNilSlice(p.ListIDs)
	return json.Marshal(alias(p))
}

// MarshalJSON encodes [TaskReminderParams] ensuring required array fields
// marshal as [] instead of null without mutating the caller's value.
func (p TaskReminderParams) MarshalJSON() ([]byte, error) {
	type alias TaskReminderParams
	p.Types = nonNilSlice(p.Types)
	return json.Marshal(alias(p))
}

// MarshalJSON encodes [SendWhatsAppParams] ensuring required array fields
// marshal as [] instead of null without mutating the caller's value.
func (p SendWhatsAppParams) MarshalJSON() ([]byte, error) {
	type alias SendWhatsAppParams
	p.ContactNumbers = nonNilSlice(p.ContactNumbers)
	return json.Marshal(alias(p))
}

// MarshalJSON encodes [SendEmailParamsMessageVersionItem] ensuring required
// array fields marshal as [] instead of null without mutating the caller's
// value.
func (p SendEmailParamsMessageVersionItem) MarshalJSON() ([]byte, error) {
	type alias SendEmailParamsMessageVersionItem
	p.To = nonNilSlice(p.To)
	return json.Marshal(alias(p))
}
