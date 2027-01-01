package eduzz

// UnmarshalJSON decodes a [AccountUser] and preserves unknown JSON keys in Extra.
func (v *AccountUser) UnmarshalJSON(data []byte) error {
	type alias AccountUser
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes [AccountUser] merged with any unknown fields preserved in Extra.
func (v AccountUser) MarshalJSON() ([]byte, error) {
	type alias AccountUser
	return marshalWithExtra(alias(v), v.Extra)
}

// UnmarshalJSON decodes a [Sale] and preserves unknown JSON keys in Extra.
func (v *Sale) UnmarshalJSON(data []byte) error {
	type alias Sale
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes [Sale] merged with any unknown fields preserved in Extra.
func (v Sale) MarshalJSON() ([]byte, error) {
	type alias Sale
	return marshalWithExtra(alias(v), v.Extra)
}

// UnmarshalJSON decodes a [SalesSummary] and preserves unknown JSON keys in Extra.
func (v *SalesSummary) UnmarshalJSON(data []byte) error {
	type alias SalesSummary
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes [SalesSummary] merged with any unknown fields preserved in Extra.
func (v SalesSummary) MarshalJSON() ([]byte, error) {
	type alias SalesSummary
	return marshalWithExtra(alias(v), v.Extra)
}

// UnmarshalJSON decodes a [ChargebackItem] and preserves unknown JSON keys in Extra.
func (v *ChargebackItem) UnmarshalJSON(data []byte) error {
	type alias ChargebackItem
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes [ChargebackItem] merged with any unknown fields preserved in Extra.
func (v ChargebackItem) MarshalJSON() ([]byte, error) {
	type alias ChargebackItem
	return marshalWithExtra(alias(v), v.Extra)
}

// UnmarshalJSON decodes a [Subscription] and preserves unknown JSON keys in Extra.
func (v *Subscription) UnmarshalJSON(data []byte) error {
	type alias Subscription
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes [Subscription] merged with any unknown fields preserved in Extra.
func (v Subscription) MarshalJSON() ([]byte, error) {
	type alias Subscription
	return marshalWithExtra(alias(v), v.Extra)
}

// UnmarshalJSON decodes a [SubscriptionCustomer] and preserves unknown JSON keys in Extra.
func (v *SubscriptionCustomer) UnmarshalJSON(data []byte) error {
	type alias SubscriptionCustomer
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes [SubscriptionCustomer] merged with any unknown fields preserved in Extra.
func (v SubscriptionCustomer) MarshalJSON() ([]byte, error) {
	type alias SubscriptionCustomer
	return marshalWithExtra(alias(v), v.Extra)
}

// UnmarshalJSON decodes a [SubscriptionInvoice] and preserves unknown JSON keys in Extra.
func (v *SubscriptionInvoice) UnmarshalJSON(data []byte) error {
	type alias SubscriptionInvoice
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes [SubscriptionInvoice] merged with any unknown fields preserved in Extra.
func (v SubscriptionInvoice) MarshalJSON() ([]byte, error) {
	type alias SubscriptionInvoice
	return marshalWithExtra(alias(v), v.Extra)
}

// UnmarshalJSON decodes a [AdditionalCharge] and preserves unknown JSON keys in Extra.
func (v *AdditionalCharge) UnmarshalJSON(data []byte) error {
	type alias AdditionalCharge
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes [AdditionalCharge] merged with any unknown fields preserved in Extra.
func (v AdditionalCharge) MarshalJSON() ([]byte, error) {
	type alias AdditionalCharge
	return marshalWithExtra(alias(v), v.Extra)
}

// UnmarshalJSON decodes a [BulkCancelResult] and preserves unknown JSON keys in Extra.
func (v *BulkCancelResult) UnmarshalJSON(data []byte) error {
	type alias BulkCancelResult
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes [BulkCancelResult] merged with any unknown fields preserved in Extra.
func (v BulkCancelResult) MarshalJSON() ([]byte, error) {
	type alias BulkCancelResult
	return marshalWithExtra(alias(v), v.Extra)
}

// UnmarshalJSON decodes a [Product] and preserves unknown JSON keys in Extra.
func (v *Product) UnmarshalJSON(data []byte) error {
	type alias Product
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes [Product] merged with any unknown fields preserved in Extra.
func (v Product) MarshalJSON() ([]byte, error) {
	type alias Product
	return marshalWithExtra(alias(v), v.Extra)
}

// UnmarshalJSON decodes a [ProductOffer] and preserves unknown JSON keys in Extra.
func (v *ProductOffer) UnmarshalJSON(data []byte) error {
	type alias ProductOffer
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes [ProductOffer] merged with any unknown fields preserved in Extra.
func (v ProductOffer) MarshalJSON() ([]byte, error) {
	type alias ProductOffer
	return marshalWithExtra(alias(v), v.Extra)
}

// UnmarshalJSON decodes a [ProductCampaign] and preserves unknown JSON keys in Extra.
func (v *ProductCampaign) UnmarshalJSON(data []byte) error {
	type alias ProductCampaign
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes [ProductCampaign] merged with any unknown fields preserved in Extra.
func (v ProductCampaign) MarshalJSON() ([]byte, error) {
	type alias ProductCampaign
	return marshalWithExtra(alias(v), v.Extra)
}

// UnmarshalJSON decodes a [ProductPartner] and preserves unknown JSON keys in Extra.
func (v *ProductPartner) UnmarshalJSON(data []byte) error {
	type alias ProductPartner
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes [ProductPartner] merged with any unknown fields preserved in Extra.
func (v ProductPartner) MarshalJSON() ([]byte, error) {
	type alias ProductPartner
	return marshalWithExtra(alias(v), v.Extra)
}

// UnmarshalJSON decodes a [ProductCoupon] and preserves unknown JSON keys in Extra.
func (v *ProductCoupon) UnmarshalJSON(data []byte) error {
	type alias ProductCoupon
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes [ProductCoupon] merged with any unknown fields preserved in Extra.
func (v ProductCoupon) MarshalJSON() ([]byte, error) {
	type alias ProductCoupon
	return marshalWithExtra(alias(v), v.Extra)
}

// UnmarshalJSON decodes a [Customer] and preserves unknown JSON keys in Extra.
func (v *Customer) UnmarshalJSON(data []byte) error {
	type alias Customer
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes [Customer] merged with any unknown fields preserved in Extra.
func (v Customer) MarshalJSON() ([]byte, error) {
	type alias Customer
	return marshalWithExtra(alias(v), v.Extra)
}

// UnmarshalJSON decodes a [Affiliate] and preserves unknown JSON keys in Extra.
func (v *Affiliate) UnmarshalJSON(data []byte) error {
	type alias Affiliate
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes [Affiliate] merged with any unknown fields preserved in Extra.
func (v Affiliate) MarshalJSON() ([]byte, error) {
	type alias Affiliate
	return marshalWithExtra(alias(v), v.Extra)
}

// UnmarshalJSON decodes a [FinancialStatementEntry] and preserves unknown JSON keys in Extra.
func (v *FinancialStatementEntry) UnmarshalJSON(data []byte) error {
	type alias FinancialStatementEntry
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes [FinancialStatementEntry] merged with any unknown fields preserved in Extra.
func (v FinancialStatementEntry) MarshalJSON() ([]byte, error) {
	type alias FinancialStatementEntry
	return marshalWithExtra(alias(v), v.Extra)
}

// UnmarshalJSON decodes a [Transfer] and preserves unknown JSON keys in Extra.
func (v *Transfer) UnmarshalJSON(data []byte) error {
	type alias Transfer
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes [Transfer] merged with any unknown fields preserved in Extra.
func (v Transfer) MarshalJSON() ([]byte, error) {
	type alias Transfer
	return marshalWithExtra(alias(v), v.Extra)
}

// UnmarshalJSON decodes a [FiscalDocument] and preserves unknown JSON keys in Extra.
func (v *FiscalDocument) UnmarshalJSON(data []byte) error {
	type alias FiscalDocument
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes [FiscalDocument] merged with any unknown fields preserved in Extra.
func (v FiscalDocument) MarshalJSON() ([]byte, error) {
	type alias FiscalDocument
	return marshalWithExtra(alias(v), v.Extra)
}

// UnmarshalJSON decodes a [WebhookSubscription] and preserves unknown JSON keys in Extra.
func (v *WebhookSubscription) UnmarshalJSON(data []byte) error {
	type alias WebhookSubscription
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes [WebhookSubscription] merged with any unknown fields preserved in Extra.
func (v WebhookSubscription) MarshalJSON() ([]byte, error) {
	type alias WebhookSubscription
	return marshalWithExtra(alias(v), v.Extra)
}

// UnmarshalJSON decodes a [WebhookSubscriptionSummary] and preserves unknown JSON keys in Extra.
func (v *WebhookSubscriptionSummary) UnmarshalJSON(data []byte) error {
	type alias WebhookSubscriptionSummary
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes [WebhookSubscriptionSummary] merged with any unknown fields preserved in Extra.
func (v WebhookSubscriptionSummary) MarshalJSON() ([]byte, error) {
	type alias WebhookSubscriptionSummary
	return marshalWithExtra(alias(v), v.Extra)
}

// UnmarshalJSON decodes a [WebhookOrigin] and preserves unknown JSON keys in Extra.
func (v *WebhookOrigin) UnmarshalJSON(data []byte) error {
	type alias WebhookOrigin
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes [WebhookOrigin] merged with any unknown fields preserved in Extra.
func (v WebhookOrigin) MarshalJSON() ([]byte, error) {
	type alias WebhookOrigin
	return marshalWithExtra(alias(v), v.Extra)
}

// UnmarshalJSON decodes a [WebhookSecret] and preserves unknown JSON keys in Extra.
func (v *WebhookSecret) UnmarshalJSON(data []byte) error {
	type alias WebhookSecret
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes [WebhookSecret] merged with any unknown fields preserved in Extra.
func (v WebhookSecret) MarshalJSON() ([]byte, error) {
	type alias WebhookSecret
	return marshalWithExtra(alias(v), v.Extra)
}

// UnmarshalJSON decodes a [WebhookEvent] and preserves unknown JSON keys in Extra.
func (v *WebhookEvent) UnmarshalJSON(data []byte) error {
	type alias WebhookEvent
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes [WebhookEvent] merged with any unknown fields preserved in Extra.
func (v WebhookEvent) MarshalJSON() ([]byte, error) {
	type alias WebhookEvent
	return marshalWithExtra(alias(v), v.Extra)
}

// UnmarshalJSON decodes a [WebhookMyEduzzProducer] and preserves unknown JSON keys in Extra.
func (v *WebhookMyEduzzProducer) UnmarshalJSON(data []byte) error {
	type alias WebhookMyEduzzProducer
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes [WebhookMyEduzzProducer] merged with any unknown fields preserved in Extra.
func (v WebhookMyEduzzProducer) MarshalJSON() ([]byte, error) {
	type alias WebhookMyEduzzProducer
	return marshalWithExtra(alias(v), v.Extra)
}

// UnmarshalJSON decodes a [WebhookMyEduzzData] and preserves unknown JSON keys in Extra.
func (v *WebhookMyEduzzData) UnmarshalJSON(data []byte) error {
	type alias WebhookMyEduzzData
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes [WebhookMyEduzzData] merged with any unknown fields preserved in Extra.
func (v WebhookMyEduzzData) MarshalJSON() ([]byte, error) {
	type alias WebhookMyEduzzData
	return marshalWithExtra(alias(v), v.Extra)
}

// UnmarshalJSON decodes a [SunCart] and preserves unknown JSON keys in Extra.
func (v *SunCart) UnmarshalJSON(data []byte) error {
	type alias SunCart
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes [SunCart] merged with any unknown fields preserved in Extra.
func (v SunCart) MarshalJSON() ([]byte, error) {
	type alias SunCart
	return marshalWithExtra(alias(v), v.Extra)
}

// UnmarshalJSON decodes a [NutrorStudent] and preserves unknown JSON keys in Extra.
func (v *NutrorStudent) UnmarshalJSON(data []byte) error {
	type alias NutrorStudent
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes [NutrorStudent] merged with any unknown fields preserved in Extra.
func (v NutrorStudent) MarshalJSON() ([]byte, error) {
	type alias NutrorStudent
	return marshalWithExtra(alias(v), v.Extra)
}

// UnmarshalJSON decodes a [NutrorEnrollment] and preserves unknown JSON keys in Extra.
func (v *NutrorEnrollment) UnmarshalJSON(data []byte) error {
	type alias NutrorEnrollment
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes [NutrorEnrollment] merged with any unknown fields preserved in Extra.
func (v NutrorEnrollment) MarshalJSON() ([]byte, error) {
	type alias NutrorEnrollment
	return marshalWithExtra(alias(v), v.Extra)
}

// UnmarshalJSON decodes a [NutrorCourse] and preserves unknown JSON keys in Extra.
func (v *NutrorCourse) UnmarshalJSON(data []byte) error {
	type alias NutrorCourse
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes [NutrorCourse] merged with any unknown fields preserved in Extra.
func (v NutrorCourse) MarshalJSON() ([]byte, error) {
	type alias NutrorCourse
	return marshalWithExtra(alias(v), v.Extra)
}

// UnmarshalJSON decodes a [NutrorModule] and preserves unknown JSON keys in Extra.
func (v *NutrorModule) UnmarshalJSON(data []byte) error {
	type alias NutrorModule
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes [NutrorModule] merged with any unknown fields preserved in Extra.
func (v NutrorModule) MarshalJSON() ([]byte, error) {
	type alias NutrorModule
	return marshalWithExtra(alias(v), v.Extra)
}

// UnmarshalJSON decodes a [NutrorLesson] and preserves unknown JSON keys in Extra.
func (v *NutrorLesson) UnmarshalJSON(data []byte) error {
	type alias NutrorLesson
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes [NutrorLesson] merged with any unknown fields preserved in Extra.
func (v NutrorLesson) MarshalJSON() ([]byte, error) {
	type alias NutrorLesson
	return marshalWithExtra(alias(v), v.Extra)
}

// UnmarshalJSON decodes a [NutrorComment] and preserves unknown JSON keys in Extra.
func (v *NutrorComment) UnmarshalJSON(data []byte) error {
	type alias NutrorComment
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes [NutrorComment] merged with any unknown fields preserved in Extra.
func (v NutrorComment) MarshalJSON() ([]byte, error) {
	type alias NutrorComment
	return marshalWithExtra(alias(v), v.Extra)
}

// UnmarshalJSON decodes a [NutrorAnswer] and preserves unknown JSON keys in Extra.
func (v *NutrorAnswer) UnmarshalJSON(data []byte) error {
	type alias NutrorAnswer
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes [NutrorAnswer] merged with any unknown fields preserved in Extra.
func (v NutrorAnswer) MarshalJSON() ([]byte, error) {
	type alias NutrorAnswer
	return marshalWithExtra(alias(v), v.Extra)
}

// UnmarshalJSON decodes a [AlpaclassTeam] and preserves unknown JSON keys in Extra.
func (v *AlpaclassTeam) UnmarshalJSON(data []byte) error {
	type alias AlpaclassTeam
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes [AlpaclassTeam] merged with any unknown fields preserved in Extra.
func (v AlpaclassTeam) MarshalJSON() ([]byte, error) {
	type alias AlpaclassTeam
	return marshalWithExtra(alias(v), v.Extra)
}

// UnmarshalJSON decodes a [AlpaclassStudent] and preserves unknown JSON keys in Extra.
func (v *AlpaclassStudent) UnmarshalJSON(data []byte) error {
	type alias AlpaclassStudent
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes [AlpaclassStudent] merged with any unknown fields preserved in Extra.
func (v AlpaclassStudent) MarshalJSON() ([]byte, error) {
	type alias AlpaclassStudent
	return marshalWithExtra(alias(v), v.Extra)
}

// UnmarshalJSON decodes a [AlpaclassEnrollment] and preserves unknown JSON keys in Extra.
func (v *AlpaclassEnrollment) UnmarshalJSON(data []byte) error {
	type alias AlpaclassEnrollment
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes [AlpaclassEnrollment] merged with any unknown fields preserved in Extra.
func (v AlpaclassEnrollment) MarshalJSON() ([]byte, error) {
	type alias AlpaclassEnrollment
	return marshalWithExtra(alias(v), v.Extra)
}

// UnmarshalJSON decodes a [AlpaclassDelivery] and preserves unknown JSON keys in Extra.
func (v *AlpaclassDelivery) UnmarshalJSON(data []byte) error {
	type alias AlpaclassDelivery
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes [AlpaclassDelivery] merged with any unknown fields preserved in Extra.
func (v AlpaclassDelivery) MarshalJSON() ([]byte, error) {
	type alias AlpaclassDelivery
	return marshalWithExtra(alias(v), v.Extra)
}

// UnmarshalJSON decodes a [AlpaclassCourse] and preserves unknown JSON keys in Extra.
func (v *AlpaclassCourse) UnmarshalJSON(data []byte) error {
	type alias AlpaclassCourse
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes [AlpaclassCourse] merged with any unknown fields preserved in Extra.
func (v AlpaclassCourse) MarshalJSON() ([]byte, error) {
	type alias AlpaclassCourse
	return marshalWithExtra(alias(v), v.Extra)
}

// UnmarshalJSON decodes a [BlinketEvent] and preserves unknown JSON keys in Extra.
func (v *BlinketEvent) UnmarshalJSON(data []byte) error {
	type alias BlinketEvent
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes [BlinketEvent] merged with any unknown fields preserved in Extra.
func (v BlinketEvent) MarshalJSON() ([]byte, error) {
	type alias BlinketEvent
	return marshalWithExtra(alias(v), v.Extra)
}

// UnmarshalJSON decodes a [BlinketAttendanceTag] and preserves unknown JSON keys in Extra.
func (v *BlinketAttendanceTag) UnmarshalJSON(data []byte) error {
	type alias BlinketAttendanceTag
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes [BlinketAttendanceTag] merged with any unknown fields preserved in Extra.
func (v BlinketAttendanceTag) MarshalJSON() ([]byte, error) {
	type alias BlinketAttendanceTag
	return marshalWithExtra(alias(v), v.Extra)
}

// UnmarshalJSON decodes a [BlinketAttendance] and preserves unknown JSON keys in Extra.
func (v *BlinketAttendance) UnmarshalJSON(data []byte) error {
	type alias BlinketAttendance
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes [BlinketAttendance] merged with any unknown fields preserved in Extra.
func (v BlinketAttendance) MarshalJSON() ([]byte, error) {
	type alias BlinketAttendance
	return marshalWithExtra(alias(v), v.Extra)
}

// UnmarshalJSON decodes a [HeyCampSpace] and preserves unknown JSON keys in Extra.
func (v *HeyCampSpace) UnmarshalJSON(data []byte) error {
	type alias HeyCampSpace
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes [HeyCampSpace] merged with any unknown fields preserved in Extra.
func (v HeyCampSpace) MarshalJSON() ([]byte, error) {
	type alias HeyCampSpace
	return marshalWithExtra(alias(v), v.Extra)
}

// UnmarshalJSON decodes a [HeyCampInvitation] and preserves unknown JSON keys in Extra.
func (v *HeyCampInvitation) UnmarshalJSON(data []byte) error {
	type alias HeyCampInvitation
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes [HeyCampInvitation] merged with any unknown fields preserved in Extra.
func (v HeyCampInvitation) MarshalJSON() ([]byte, error) {
	type alias HeyCampInvitation
	return marshalWithExtra(alias(v), v.Extra)
}

// UnmarshalJSON decodes a [HeyCampMember] and preserves unknown JSON keys in Extra.
func (v *HeyCampMember) UnmarshalJSON(data []byte) error {
	type alias HeyCampMember
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes [HeyCampMember] merged with any unknown fields preserved in Extra.
func (v HeyCampMember) MarshalJSON() ([]byte, error) {
	type alias HeyCampMember
	return marshalWithExtra(alias(v), v.Extra)
}

// UnmarshalJSON decodes a [HeyCampMemberEngagement] and preserves unknown JSON keys in Extra.
func (v *HeyCampMemberEngagement) UnmarshalJSON(data []byte) error {
	type alias HeyCampMemberEngagement
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes [HeyCampMemberEngagement] merged with any unknown fields preserved in Extra.
func (v HeyCampMemberEngagement) MarshalJSON() ([]byte, error) {
	type alias HeyCampMemberEngagement
	return marshalWithExtra(alias(v), v.Extra)
}

// UnmarshalJSON decodes a [HeyCampPost] and preserves unknown JSON keys in Extra.
func (v *HeyCampPost) UnmarshalJSON(data []byte) error {
	type alias HeyCampPost
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes [HeyCampPost] merged with any unknown fields preserved in Extra.
func (v HeyCampPost) MarshalJSON() ([]byte, error) {
	type alias HeyCampPost
	return marshalWithExtra(alias(v), v.Extra)
}

// UnmarshalJSON decodes a [HeyCampPostComments] and preserves unknown JSON keys in Extra.
func (v *HeyCampPostComments) UnmarshalJSON(data []byte) error {
	type alias HeyCampPostComments
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes [HeyCampPostComments] merged with any unknown fields preserved in Extra.
func (v HeyCampPostComments) MarshalJSON() ([]byte, error) {
	type alias HeyCampPostComments
	return marshalWithExtra(alias(v), v.Extra)
}

// UnmarshalJSON decodes a [SafeVideoMedia] and preserves unknown JSON keys in Extra.
func (v *SafeVideoMedia) UnmarshalJSON(data []byte) error {
	type alias SafeVideoMedia
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes [SafeVideoMedia] merged with any unknown fields preserved in Extra.
func (v SafeVideoMedia) MarshalJSON() ([]byte, error) {
	type alias SafeVideoMedia
	return marshalWithExtra(alias(v), v.Extra)
}
