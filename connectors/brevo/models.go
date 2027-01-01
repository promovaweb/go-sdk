package brevo

import (
	"bytes"
	"encoding/json"
)

// AccountAddress defines the API response data: Address informations.
type AccountAddress struct {
	// City maps to "city": City information.
	City string `json:"city"`
	// Country maps to "country": Country information.
	Country string `json:"country"`
	// Street maps to "street": Street information.
	Street string `json:"street"`
	// ZipCode maps to "zipCode": Zip Code information.
	ZipCode string `json:"zipCode"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasAccountAddress prevents recursion during JSON marshaling and unmarshaling.
type aliasAccountAddress AccountAddress

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *AccountAddress) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasAccountAddress
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = AccountAddress(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v AccountAddress) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasAccountAddress(v), v.Extra)
}

// AccountMarketingAutomation holds structured API response data with 2 typed fields.
type AccountMarketingAutomation struct {
	// Enabled maps to "enabled": Status of Marketing Automation Plateform activation for your account (true=enabled, false=disabled)
	Enabled bool `json:"enabled"`
	// Key maps to "key": Marketing Automation Tracker ID.
	Key Secret `json:"key,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasAccountMarketingAutomation prevents recursion during JSON marshaling and unmarshaling.
type aliasAccountMarketingAutomation AccountMarketingAutomation

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *AccountMarketingAutomation) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasAccountMarketingAutomation
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = AccountMarketingAutomation(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v AccountMarketingAutomation) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasAccountMarketingAutomation(v), v.Extra)
}

// AccountPlanItem holds structured API response data with 5 typed fields.
type AccountPlanItem struct {
	// Credits maps to "credits": Remaining credits of the user.
	Credits Decimal `json:"credits"`
	// CreditsType maps to "creditsType": This is the type of the credit, "Send Limit" is one of the possible types of credit of a user.
	CreditsType string `json:"creditsType"`
	// EndDate maps to "endDate": Date of the period from which the plan will end (Unix timestamp format)
	EndDate string `json:"endDate,omitzero"`
	// StartDate maps to "startDate": Date of the period from which the plan will start (Unix timestamp format)
	StartDate string `json:"startDate,omitzero"`
	// Type maps to "type": Displays the plan type of the user.
	Type string `json:"type"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasAccountPlanItem prevents recursion during JSON marshaling and unmarshaling.
type aliasAccountPlanItem AccountPlanItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *AccountPlanItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasAccountPlanItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = AccountPlanItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v AccountPlanItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasAccountPlanItem(v), v.Extra)
}

// AccountPlanVerticalItemUsers defines the API response data: User seat information for the plan.
type AccountPlanVerticalItemUsers struct {
	// PurchasedSeats maps to "purchasedSeats": Number of purchased user seats.
	PurchasedSeats string `json:"purchasedSeats"`
	// UsedSeats maps to "usedSeats": Number of used user seats.
	UsedSeats string `json:"usedSeats"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasAccountPlanVerticalItemUsers prevents recursion during JSON marshaling and unmarshaling.
type aliasAccountPlanVerticalItemUsers AccountPlanVerticalItemUsers

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *AccountPlanVerticalItemUsers) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasAccountPlanVerticalItemUsers
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = AccountPlanVerticalItemUsers(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v AccountPlanVerticalItemUsers) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasAccountPlanVerticalItemUsers(v), v.Extra)
}

// AccountPlanVerticalItem holds structured API response data with 8 typed fields.
type AccountPlanVerticalItem struct {
	// PlanCategory maps to "planCategory": Category of the plan.
	PlanCategory string `json:"planCategory"`
	// PlanType maps to "planType": Type of plan within the category.
	PlanType string `json:"planType"`
	// Name maps to "name": Name of the plan.
	Name string `json:"name"`
	// Status maps to "status": Current status of the plan.
	Status string `json:"status"`
	// StartDate maps to "startDate": Plan start date (Unix timestamp)
	StartDate string `json:"startDate,omitzero"`
	// EndDate maps to "endDate": Plan end date (Unix timestamp)
	EndDate string `json:"endDate,omitzero"`
	// Users maps to "users": User seat information for the plan.
	Users *AccountPlanVerticalItemUsers `json:"users,omitzero"`
	// Credits maps to "credits": Credits allocated for this plan category (optional, may not be present for all plan categories)
	Credits string `json:"credits,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasAccountPlanVerticalItem prevents recursion during JSON marshaling and unmarshaling.
type aliasAccountPlanVerticalItem AccountPlanVerticalItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *AccountPlanVerticalItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasAccountPlanVerticalItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = AccountPlanVerticalItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v AccountPlanVerticalItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasAccountPlanVerticalItem(v), v.Extra)
}

// AccountRelayData defines the API response data: Data regarding the transactional email account.
type AccountRelayData struct {
	// Port maps to "port": Port used for SMTP Relay.
	Port int64 `json:"port"`
	// Relay maps to "relay": URL of the SMTP Relay.
	Relay string `json:"relay"`
	// UserName maps to "userName": Email to use as login on transactional platform.
	UserName string `json:"userName"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasAccountRelayData prevents recursion during JSON marshaling and unmarshaling.
type aliasAccountRelayData AccountRelayData

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *AccountRelayData) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasAccountRelayData
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = AccountRelayData(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v AccountRelayData) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasAccountRelayData(v), v.Extra)
}

// AccountRelay defines the API response data: Information about your transactional email account.
type AccountRelay struct {
	// Data maps to "data": Data regarding the transactional email account.
	Data AccountRelayData `json:"data"`
	// Enabled maps to "enabled": Status of your transactional email Account (true=Enabled, false=Disabled)
	Enabled bool `json:"enabled"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasAccountRelay prevents recursion during JSON marshaling and unmarshaling.
type aliasAccountRelay AccountRelay

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *AccountRelay) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasAccountRelay
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = AccountRelay(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v AccountRelay) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasAccountRelay(v), v.Extra)
}

// Account defines the API response data: Get account details.
type Account struct {
	// OrganizationID maps to "organization_id": Unique identifier for the organization.
	OrganizationID string `json:"organization_id"`
	// UserID maps to "user_id": Unique identifier for the user.
	UserID int64 `json:"user_id"`
	// Enterprise maps to "enterprise": Indicates if the account has enterprise features.
	Enterprise bool `json:"enterprise"`
	// CompanyName maps to "companyName": Name of the company.
	CompanyName string `json:"companyName"`
	// Email maps to "email": Login Email.
	Email string `json:"email"`
	// FirstName maps to "firstName": First Name.
	FirstName string `json:"firstName"`
	// LastName maps to "lastName": Last Name.
	LastName string `json:"lastName"`
	// Address maps to "address": Address informations.
	Address *AccountAddress `json:"address,omitzero"`
	// MarketingAutomation holds the "marketingAutomation" field value.
	MarketingAutomation *AccountMarketingAutomation `json:"marketingAutomation,omitzero"`
	// Plan maps to "plan": Information about your plans and credits.
	Plan []AccountPlanItem `json:"plan"`
	// PlanVerticals maps to "planVerticals": Detailed information about different plan categories.
	PlanVerticals []AccountPlanVerticalItem `json:"planVerticals,omitzero"`
	// Relay maps to "relay": Information about your transactional email account.
	Relay AccountRelay `json:"relay"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasAccount prevents recursion during JSON marshaling and unmarshaling.
type aliasAccount Account

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *Account) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasAccount
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = Account(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v Account) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasAccount(v), v.Extra)
}

// UpdateBrandWebsiteParams defines the request payload: Set the website of the brand kit.
type UpdateBrandWebsiteParams struct {
	// Website maps to "website": Website the brand kit belongs to, for example `acme.com` or `https://www.acme.com`.
	Website string `json:"website"`
}

// MessageResult defines the shared API response data: Set the website of the brand kit.
type MessageResult struct {
	// Message holds the "message" field value.
	Message string `json:"message,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasMessageResult prevents recursion during JSON marshaling and unmarshaling.
type aliasMessageResult MessageResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *MessageResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasMessageResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = MessageResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v MessageResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasMessageResult(v), v.Extra)
}

// BrandingGetResultBrandingFontItem holds structured API response data with 5 typed fields.
type BrandingGetResultBrandingFontItem struct {
	// Name holds the "name" field value.
	Name string `json:"name,omitzero"`
	// Role holds the "role" field value.
	Role string `json:"role,omitzero"`
	// Type holds the "type" field value.
	Type string `json:"type,omitzero"`
	// Fallback holds the "fallback" field value.
	Fallback string `json:"fallback,omitzero"`
	// ID holds the "id" field value.
	ID string `json:"id,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasBrandingGetResultBrandingFontItem prevents recursion during JSON marshaling and unmarshaling.
type aliasBrandingGetResultBrandingFontItem BrandingGetResultBrandingFontItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *BrandingGetResultBrandingFontItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasBrandingGetResultBrandingFontItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = BrandingGetResultBrandingFontItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v BrandingGetResultBrandingFontItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasBrandingGetResultBrandingFontItem(v), v.Extra)
}

// BrandingGetResultBrandingSocialMediaLinkItem holds structured API response data with 5 typed fields.
type BrandingGetResultBrandingSocialMediaLinkItem struct {
	// ID holds the "id" field value.
	ID string `json:"id,omitzero"`
	// Name holds the "name" field value.
	Name string `json:"name,omitzero"`
	// URL holds the "url" field value.
	URL string `json:"url,omitzero"`
	// Title holds the "title" field value.
	Title string `json:"title,omitzero"`
	// ThumbnailURL holds the "thumbnailUrl" field value.
	ThumbnailURL string `json:"thumbnailUrl,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasBrandingGetResultBrandingSocialMediaLinkItem prevents recursion during JSON marshaling and unmarshaling.
type aliasBrandingGetResultBrandingSocialMediaLinkItem BrandingGetResultBrandingSocialMediaLinkItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *BrandingGetResultBrandingSocialMediaLinkItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasBrandingGetResultBrandingSocialMediaLinkItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = BrandingGetResultBrandingSocialMediaLinkItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v BrandingGetResultBrandingSocialMediaLinkItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasBrandingGetResultBrandingSocialMediaLinkItem(v), v.Extra)
}

// BrandingGetResultBrandingSocialMediaIconItem holds structured API response data with 3 typed fields.
type BrandingGetResultBrandingSocialMediaIconItem struct {
	// ID holds the "id" field value.
	ID string `json:"id,omitzero"`
	// Title holds the "title" field value.
	Title string `json:"title,omitzero"`
	// ThumbnailURL holds the "thumbnailUrl" field value.
	ThumbnailURL string `json:"thumbnailUrl,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasBrandingGetResultBrandingSocialMediaIconItem prevents recursion during JSON marshaling and unmarshaling.
type aliasBrandingGetResultBrandingSocialMediaIconItem BrandingGetResultBrandingSocialMediaIconItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *BrandingGetResultBrandingSocialMediaIconItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasBrandingGetResultBrandingSocialMediaIconItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = BrandingGetResultBrandingSocialMediaIconItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v BrandingGetResultBrandingSocialMediaIconItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasBrandingGetResultBrandingSocialMediaIconItem(v), v.Extra)
}

// BrandingGetResultBranding defines the API response data: The brand kit.
type BrandingGetResultBranding struct {
	// Name holds the "name" field value.
	Name string `json:"name,omitzero"`
	// Domain holds the "domain" field value.
	Domain string `json:"domain,omitzero"`
	// Description holds the "description" field value.
	Description string `json:"description,omitzero"`
	// Logo maps to "logo": URL of the logo.
	Logo string `json:"logo,omitzero"`
	// Colors maps to "colors": Brand colors, as `#RRGGBB`.
	Colors []string `json:"colors,omitzero"`
	// Fonts holds the "fonts" field value.
	Fonts []BrandingGetResultBrandingFontItem `json:"fonts,omitzero"`
	// SocialMediaLinks holds the "socialMediaLinks" field value.
	SocialMediaLinks []BrandingGetResultBrandingSocialMediaLinkItem `json:"socialMediaLinks,omitzero"`
	// SocialMediaIcons holds the "socialMediaIcons" field value.
	SocialMediaIcons []BrandingGetResultBrandingSocialMediaIconItem `json:"socialMediaIcons,omitzero"`
	// Fetched maps to "fetched": The kit was filled from a website lookup.
	Fetched bool `json:"fetched,omitzero"`
	// UpdatedAt holds the "updatedAt" field value.
	UpdatedAt string `json:"updatedAt,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasBrandingGetResultBranding prevents recursion during JSON marshaling and unmarshaling.
type aliasBrandingGetResultBranding BrandingGetResultBranding

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *BrandingGetResultBranding) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasBrandingGetResultBranding
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = BrandingGetResultBranding(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v BrandingGetResultBranding) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasBrandingGetResultBranding(v), v.Extra)
}

// BrandingGetResult defines the API response data: Get the brand kit.
type BrandingGetResult struct {
	// Website maps to "website": Website of the brand kit.
	Website string `json:"website,omitzero"`
	// Branding maps to "branding": The brand kit.
	Branding *BrandingGetResultBranding `json:"branding,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasBrandingGetResult prevents recursion during JSON marshaling and unmarshaling.
type aliasBrandingGetResult BrandingGetResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *BrandingGetResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasBrandingGetResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = BrandingGetResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v BrandingGetResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasBrandingGetResult(v), v.Extra)
}

// BrandingUpdateParamsFontItem holds structured request payload with 5 typed fields.
type BrandingUpdateParamsFontItem struct {
	// Name holds the "name" field value.
	Name string `json:"name"`
	// Role holds the "role" field value.
	Role string `json:"role"`
	// Type holds the "type" field value.
	Type string `json:"type"`
	// Fallback holds the "fallback" field value.
	Fallback string `json:"fallback,omitzero"`
	// ID holds the "id" field value.
	ID string `json:"id,omitzero"`
}

// BrandingUpdateParamsSocialMediaLinkItem holds structured request payload with 3 typed fields.
type BrandingUpdateParamsSocialMediaLinkItem struct {
	// ID holds the "id" field value.
	ID string `json:"id,omitzero"`
	// Name holds the "name" field value.
	Name string `json:"name"`
	// URL holds the "url" field value.
	URL string `json:"url"`
}

// BrandingUpdateParams defines the request payload: Update the brand kit.
type BrandingUpdateParams struct {
	// PartialUpdateField maps to "partialUpdateField": The one part of the kit to change: `logo`, `colors`, `socialMediaLinks` or `fonts`.
	PartialUpdateField string `json:"partialUpdateField,omitzero"`
	// Logo maps to "logo": URL of the logo image, or an empty string for no logo.
	Logo string `json:"logo,omitzero"`
	// Colors maps to "colors": Brand colors.
	Colors []string `json:"colors,omitzero"`
	// Fonts maps to "fonts": Brand fonts.
	Fonts []BrandingUpdateParamsFontItem `json:"fonts,omitzero"`
	// SocialMediaLinks maps to "socialMediaLinks": Social links.
	SocialMediaLinks []BrandingUpdateParamsSocialMediaLinkItem `json:"socialMediaLinks,omitzero"`
}

// FetchBrandParams defines the request payload: Suggest a brand kit from a website.
type FetchBrandParams struct {
	// Website maps to "website": Website to look up, for example `acme.com`.
	Website string `json:"website"`
}

// BrandingFetchFromWebsiteResult defines the API response data: Suggest a brand kit from a website.
type BrandingFetchFromWebsiteResult struct {
	// Domain maps to "domain": Domain that was looked up.
	Domain string `json:"domain,omitzero"`
	// Branding maps to "branding": Suggested brand kit, in the same shape as `GET /branding/brand` returns.
	Branding map[string]any `json:"branding,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasBrandingFetchFromWebsiteResult prevents recursion during JSON marshaling and unmarshaling.
type aliasBrandingFetchFromWebsiteResult BrandingFetchFromWebsiteResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *BrandingFetchFromWebsiteResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasBrandingFetchFromWebsiteResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = BrandingFetchFromWebsiteResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v BrandingFetchFromWebsiteResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasBrandingFetchFromWebsiteResult(v), v.Extra)
}

// BrandingListSocialIconsResult defines the API response data: List custom social icons.
type BrandingListSocialIconsResult struct {
	// SocialMediaIcons holds the "socialMediaIcons" field value.
	SocialMediaIcons []BrandingGetResultBrandingSocialMediaIconItem `json:"socialMediaIcons,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasBrandingListSocialIconsResult prevents recursion during JSON marshaling and unmarshaling.
type aliasBrandingListSocialIconsResult BrandingListSocialIconsResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *BrandingListSocialIconsResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasBrandingListSocialIconsResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = BrandingListSocialIconsResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v BrandingListSocialIconsResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasBrandingListSocialIconsResult(v), v.Extra)
}

// BrandingUpsertSocialIconParams defines the request payload: Add or update a custom social icon.
type BrandingUpsertSocialIconParams struct {
	// ID maps to "id": ID of an existing custom icon to update.
	ID string `json:"id,omitzero"`
	// Title maps to "title": Name of the icon.
	Title string `json:"title"`
	// ThumbnailURL maps to "thumbnailUrl": URL of the icon image.
	ThumbnailURL string `json:"thumbnailUrl"`
}

// CreateCorporateGroupParams defines the request payload: Create a new group of sub-accounts.
type CreateCorporateGroupParams struct {
	// GroupName maps to "groupName": The name of the group of sub-accounts.
	GroupName string `json:"groupName"`
	// SubAccountIDs maps to "subAccountIds": Pass the list of sub-account Ids to be included in the group.
	SubAccountIDs []int64 `json:"subAccountIds,omitzero"`
}

// StringIDResult defines the shared API response data: Create a new group of sub-accounts.
type StringIDResult struct {
	// ID holds the "id" field value.
	ID string `json:"id,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasStringIDResult prevents recursion during JSON marshaling and unmarshaling.
type aliasStringIDResult StringIDResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *StringIDResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasStringIDResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = StringIDResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v StringIDResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasStringIDResult(v), v.Extra)
}

// CorporateUnlinkGroupSubAccountsParams defines the request payload: Delete sub-account from group.
type CorporateUnlinkGroupSubAccountsParams struct {
	// SubAccountIDs maps to "subAccountIds": List of sub-account ids.
	SubAccountIDs []int64 `json:"subAccountIds"`
}

// CorporateGetGroupResultGroup holds structured API response data with 3 typed fields.
type CorporateGetGroupResultGroup struct {
	// CreatedAt maps to "createdAt": Group creation date.
	CreatedAt string `json:"createdAt,omitzero"`
	// GroupName maps to "groupName": Name of the group.
	GroupName string `json:"groupName,omitzero"`
	// ID maps to "id": Group id.
	ID string `json:"id,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasCorporateGetGroupResultGroup prevents recursion during JSON marshaling and unmarshaling.
type aliasCorporateGetGroupResultGroup CorporateGetGroupResultGroup

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *CorporateGetGroupResultGroup) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasCorporateGetGroupResultGroup
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = CorporateGetGroupResultGroup(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v CorporateGetGroupResultGroup) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasCorporateGetGroupResultGroup(v), v.Extra)
}

// CorporateGetGroupResultSubAccountItem holds structured API response data with 3 typed fields.
type CorporateGetGroupResultSubAccountItem struct {
	// CompanyName maps to "companyName": Name of the sub-account organzation.
	CompanyName string `json:"companyName,omitzero"`
	// CreatedAt maps to "createdAt": Creation date of the sub-account organzation.
	CreatedAt string `json:"createdAt,omitzero"`
	// ID maps to "id": Id of the sub-account organzation.
	ID int64 `json:"id,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasCorporateGetGroupResultSubAccountItem prevents recursion during JSON marshaling and unmarshaling.
type aliasCorporateGetGroupResultSubAccountItem CorporateGetGroupResultSubAccountItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *CorporateGetGroupResultSubAccountItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasCorporateGetGroupResultSubAccountItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = CorporateGetGroupResultSubAccountItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v CorporateGetGroupResultSubAccountItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasCorporateGetGroupResultSubAccountItem(v), v.Extra)
}

// CorporateGetGroupResultUserItem holds structured API response data with 3 typed fields.
type CorporateGetGroupResultUserItem struct {
	// Email maps to "email": Email address of the user.
	Email string `json:"email,omitzero"`
	// FirstName maps to "firstName": First name of the user.
	FirstName string `json:"firstName,omitzero"`
	// LastName maps to "lastName": Last name of the user.
	LastName string `json:"lastName,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasCorporateGetGroupResultUserItem prevents recursion during JSON marshaling and unmarshaling.
type aliasCorporateGetGroupResultUserItem CorporateGetGroupResultUserItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *CorporateGetGroupResultUserItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasCorporateGetGroupResultUserItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = CorporateGetGroupResultUserItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v CorporateGetGroupResultUserItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasCorporateGetGroupResultUserItem(v), v.Extra)
}

// CorporateGetGroupResult defines the API response data: GET a group details.
type CorporateGetGroupResult struct {
	// Group holds the "group" field value.
	Group *CorporateGetGroupResultGroup `json:"group,omitzero"`
	// SubAccounts holds the "sub-accounts" field value.
	SubAccounts []CorporateGetGroupResultSubAccountItem `json:"sub-accounts,omitzero"`
	// Users holds the "users" field value.
	Users []CorporateGetGroupResultUserItem `json:"users,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasCorporateGetGroupResult prevents recursion during JSON marshaling and unmarshaling.
type aliasCorporateGetGroupResult CorporateGetGroupResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *CorporateGetGroupResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasCorporateGetGroupResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = CorporateGetGroupResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v CorporateGetGroupResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasCorporateGetGroupResult(v), v.Extra)
}

// UpdateCorporateGroupParams defines the request payload: Update a group of sub-accounts.
type UpdateCorporateGroupParams struct {
	// GroupName maps to "groupName": The name of the group of sub-accounts.
	GroupName string `json:"groupName,omitzero"`
	// SubAccountIDs maps to "subAccountIds": Pass the list of sub-account Ids to be included in the group.
	SubAccountIDs []int64 `json:"subAccountIds,omitzero"`
}

// CorporateListGroupsResultItem holds structured API response data with 2 typed fields.
type CorporateListGroupsResultItem struct {
	// GroupName maps to "groupName": The name of the group of sub-accounts.
	GroupName string `json:"groupName,omitzero"`
	// ID maps to "id": Unique id of the group.
	ID string `json:"id,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasCorporateListGroupsResultItem prevents recursion during JSON marshaling and unmarshaling.
type aliasCorporateListGroupsResultItem CorporateListGroupsResultItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *CorporateListGroupsResultItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasCorporateListGroupsResultItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = CorporateListGroupsResultItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v CorporateListGroupsResultItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasCorporateListGroupsResultItem(v), v.Extra)
}

// CorporateListInvitedUsersUserItemFeatureAccess defines the API response data: Feature accessiblity given to the user.
type CorporateListInvitedUsersUserItemFeatureAccess struct {
	// Analytics maps to "analytics": Analytics dashboard accessibility.
	Analytics []string `json:"analytics,omitzero"`
	// APIKeys maps to "api_keys": Api keys accessiblity.
	APIKeys []string `json:"api_keys,omitzero"`
	// AppsManagement maps to "apps_management": Apps management accessiblity | Not available in ENTv2.
	AppsManagement []string `json:"apps_management,omitzero"`
	// CreateSubOrganizations maps to "create_sub_organizations": Authorization to create sub-organization in the admin account.
	CreateSubOrganizations []string `json:"create_sub_organizations,omitzero"`
	// ManageSubOrganizations maps to "manage_sub_organizations": Authorization to manage and access sub-organizations in the admin account.
	ManageSubOrganizations []string `json:"manage_sub_organizations,omitzero"`
	// MyPlan maps to "my_plan": My plan accessiblity.
	MyPlan []string `json:"my_plan,omitzero"`
	// SubOrganizationGroups maps to "sub_organization_groups": Group creation, modification or deletion accessibility.
	SubOrganizationGroups []string `json:"sub_organization_groups,omitzero"`
	// UserManagement maps to "user_management": User management accessiblity.
	UserManagement []string `json:"user_management,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasCorporateListInvitedUsersUserItemFeatureAccess prevents recursion during JSON marshaling and unmarshaling.
type aliasCorporateListInvitedUsersUserItemFeatureAccess CorporateListInvitedUsersUserItemFeatureAccess

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *CorporateListInvitedUsersUserItemFeatureAccess) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasCorporateListInvitedUsersUserItemFeatureAccess
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = CorporateListInvitedUsersUserItemFeatureAccess(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v CorporateListInvitedUsersUserItemFeatureAccess) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasCorporateListInvitedUsersUserItemFeatureAccess(v), v.Extra)
}

// CorporateListInvitedUsersResultUserItemGroups defines the API response data: Admin user groups list.
type CorporateListInvitedUsersResultUserItemGroups struct {
	// ID maps to "id": group id.
	ID string `json:"id,omitzero"`
	// Name maps to "name": group name.
	Name string `json:"name,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasCorporateListInvitedUsersResultUserItemGroups prevents recursion during JSON marshaling and unmarshaling.
type aliasCorporateListInvitedUsersResultUserItemGroups CorporateListInvitedUsersResultUserItemGroups

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *CorporateListInvitedUsersResultUserItemGroups) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasCorporateListInvitedUsersResultUserItemGroups
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = CorporateListInvitedUsersResultUserItemGroups(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v CorporateListInvitedUsersResultUserItemGroups) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasCorporateListInvitedUsersResultUserItemGroups(v), v.Extra)
}

// CorporateListInvitedUsersResultUserItem holds structured API response data with 5 typed fields.
type CorporateListInvitedUsersResultUserItem struct {
	// Email maps to "email": Email address of the user.
	Email string `json:"email"`
	// FeatureAccess maps to "feature_access": Feature accessiblity given to the user.
	FeatureAccess CorporateListInvitedUsersUserItemFeatureAccess `json:"feature_access"`
	// Groups maps to "groups": Admin user groups list.
	Groups CorporateListInvitedUsersResultUserItemGroups `json:"groups"`
	// IsOwner maps to "is_owner": Flag for indicating is user owner of the organization.
	IsOwner string `json:"is_owner"`
	// Status maps to "status": Status of the invited user.
	Status string `json:"status"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasCorporateListInvitedUsersResultUserItem prevents recursion during JSON marshaling and unmarshaling.
type aliasCorporateListInvitedUsersResultUserItem CorporateListInvitedUsersResultUserItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *CorporateListInvitedUsersResultUserItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasCorporateListInvitedUsersResultUserItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = CorporateListInvitedUsersResultUserItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v CorporateListInvitedUsersResultUserItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasCorporateListInvitedUsersResultUserItem(v), v.Extra)
}

// CorporateListInvitedUsersResult defines the API response data: Get the list of all admin users.
type CorporateListInvitedUsersResult struct {
	// Users maps to "users": Get invited users list.
	Users []CorporateListInvitedUsersResultUserItem `json:"users,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasCorporateListInvitedUsersResult prevents recursion during JSON marshaling and unmarshaling.
type aliasCorporateListInvitedUsersResult CorporateListInvitedUsersResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *CorporateListInvitedUsersResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasCorporateListInvitedUsersResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = CorporateListInvitedUsersResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v CorporateListInvitedUsersResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasCorporateListInvitedUsersResult(v), v.Extra)
}

// CorporateListIPsResultItem holds structured API response data with 3 typed fields.
type CorporateListIPsResultItem struct {
	// Domain holds the "domain" field value.
	Domain string `json:"domain,omitzero"`
	// IP holds the "ip" field value.
	IP string `json:"ip,omitzero"`
	// Transactional holds the "transactional" field value.
	Transactional bool `json:"transactional,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasCorporateListIPsResultItem prevents recursion during JSON marshaling and unmarshaling.
type aliasCorporateListIPsResultItem CorporateListIPsResultItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *CorporateListIPsResultItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasCorporateListIPsResultItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = CorporateListIPsResultItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v CorporateListIPsResultItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasCorporateListIPsResultItem(v), v.Extra)
}

// CorporateGetResultBillingInfoAddress defines the API response data: Billing address of master account.
type CorporateGetResultBillingInfoAddress struct {
	// CountryCode maps to "countryCode": Country code.
	CountryCode string `json:"countryCode,omitzero"`
	// Locality maps to "locality": Locality.
	Locality string `json:"locality,omitzero"`
	// PostalCode maps to "postalCode": Postal code.
	PostalCode string `json:"postalCode,omitzero"`
	// StateCode maps to "stateCode": State code.
	StateCode string `json:"stateCode,omitzero"`
	// StreetAddress maps to "streetAddress": Street address.
	StreetAddress string `json:"streetAddress,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasCorporateGetResultBillingInfoAddress prevents recursion during JSON marshaling and unmarshaling.
type aliasCorporateGetResultBillingInfoAddress CorporateGetResultBillingInfoAddress

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *CorporateGetResultBillingInfoAddress) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasCorporateGetResultBillingInfoAddress
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = CorporateGetResultBillingInfoAddress(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v CorporateGetResultBillingInfoAddress) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasCorporateGetResultBillingInfoAddress(v), v.Extra)
}

// CorporateGetResultBillingInfoName defines the API response data: Billing name of master account holder.
type CorporateGetResultBillingInfoName struct {
	// FamilyName maps to "familyName": Last name for billing.
	FamilyName string `json:"familyName,omitzero"`
	// GivenName maps to "givenName": First name for billing.
	GivenName string `json:"givenName,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasCorporateGetResultBillingInfoName prevents recursion during JSON marshaling and unmarshaling.
type aliasCorporateGetResultBillingInfoName CorporateGetResultBillingInfoName

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *CorporateGetResultBillingInfoName) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasCorporateGetResultBillingInfoName
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = CorporateGetResultBillingInfoName(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v CorporateGetResultBillingInfoName) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasCorporateGetResultBillingInfoName(v), v.Extra)
}

// CorporateGetResultBillingInfo defines the API response data: Billing details of the master account organization.
type CorporateGetResultBillingInfo struct {
	// Address maps to "address": Billing address of master account.
	Address *CorporateGetResultBillingInfoAddress `json:"address,omitzero"`
	// CompanyName maps to "companyName": Company name of master account.
	CompanyName string `json:"companyName,omitzero"`
	// Email maps to "email": Billing email id of master account.
	Email string `json:"email,omitzero"`
	// Name maps to "name": Billing name of master account holder.
	Name *CorporateGetResultBillingInfoName `json:"name,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasCorporateGetResultBillingInfo prevents recursion during JSON marshaling and unmarshaling.
type aliasCorporateGetResultBillingInfo CorporateGetResultBillingInfo

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *CorporateGetResultBillingInfo) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasCorporateGetResultBillingInfo
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = CorporateGetResultBillingInfo(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v CorporateGetResultBillingInfo) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasCorporateGetResultBillingInfo(v), v.Extra)
}

// CorporateGetResultPlanInfoFeatureItem holds structured API response data with 7 typed fields.
type CorporateGetResultPlanInfoFeatureItem struct {
	// Name maps to "name": Name of the feature.
	Name string `json:"name,omitzero"`
	// Quantity maps to "quantity": Quantity provided in the plan.
	Quantity int64 `json:"quantity,omitzero"`
	// QuantityWithOverages maps to "quantityWithOverages": Quantity with overages provided in the plan (only applicable on ENTv2)
	QuantityWithOverages int64 `json:"quantityWithOverages,omitzero"`
	// Remaining maps to "remaining": Quantity remaining in the plan.
	Remaining int64 `json:"remaining,omitzero"`
	// UnitValue maps to "unitValue": Unit value of the feature.
	UnitValue string `json:"unitValue,omitzero"`
	// Used maps to "used": Quantity consumed by master.
	Used int64 `json:"used,omitzero"`
	// UsedOverages maps to "usedOverages": Quantity consumed by sub-organizations over the admin plan limit (only applicable on ENTv2)
	UsedOverages int64 `json:"usedOverages,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasCorporateGetResultPlanInfoFeatureItem prevents recursion during JSON marshaling and unmarshaling.
type aliasCorporateGetResultPlanInfoFeatureItem CorporateGetResultPlanInfoFeatureItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *CorporateGetResultPlanInfoFeatureItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasCorporateGetResultPlanInfoFeatureItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = CorporateGetResultPlanInfoFeatureItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v CorporateGetResultPlanInfoFeatureItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasCorporateGetResultPlanInfoFeatureItem(v), v.Extra)
}

// CorporateGetResultPlanInfo defines the API response data: Plan details.
type CorporateGetResultPlanInfo struct {
	// CurrencyCode maps to "currencyCode": Plan currency.
	CurrencyCode string `json:"currencyCode,omitzero"`
	// Features maps to "features": List of provided features in the plan.
	Features []CorporateGetResultPlanInfoFeatureItem `json:"features,omitzero"`
	// NextBillingAt maps to "nextBillingAt": Timestamp of next billing date.
	NextBillingAt int64 `json:"nextBillingAt,omitzero"`
	// PlanPeriod maps to "planPeriod": Plan period type.
	PlanPeriod string `json:"planPeriod,omitzero"`
	// Price maps to "price": Plan amount.
	Price Decimal `json:"price,omitzero"`
	// SubAccounts maps to "subAccounts": Number of sub-accounts.
	SubAccounts int64 `json:"subAccounts,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasCorporateGetResultPlanInfo prevents recursion during JSON marshaling and unmarshaling.
type aliasCorporateGetResultPlanInfo CorporateGetResultPlanInfo

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *CorporateGetResultPlanInfo) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasCorporateGetResultPlanInfo
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = CorporateGetResultPlanInfo(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v CorporateGetResultPlanInfo) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasCorporateGetResultPlanInfo(v), v.Extra)
}

// CorporateGetResult defines the API response data: Get the details of requested master account.
type CorporateGetResult struct {
	// BillingInfo maps to "billingInfo": Billing details of the master account organization.
	BillingInfo *CorporateGetResultBillingInfo `json:"billingInfo,omitzero"`
	// CompanyName maps to "companyName": Company name of master account organization.
	CompanyName string `json:"companyName,omitzero"`
	// CurrencyCode maps to "currencyCode": Currency code of the master account organization.
	CurrencyCode string `json:"currencyCode,omitzero"`
	// Email maps to "email": Email id of master account.
	Email string `json:"email,omitzero"`
	// ID maps to "id": Unique identifier of the master account organization.
	ID int64 `json:"id,omitzero"`
	// PlanInfo maps to "planInfo": Plan details.
	PlanInfo *CorporateGetResultPlanInfo `json:"planInfo,omitzero"`
	// Timezone maps to "timezone": Timezone of the master account organization.
	Timezone string `json:"timezone,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasCorporateGetResult prevents recursion during JSON marshaling and unmarshaling.
type aliasCorporateGetResult CorporateGetResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *CorporateGetResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasCorporateGetResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = CorporateGetResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v CorporateGetResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasCorporateGetResult(v), v.Extra)
}

// CorporateCreateSSOTokenParams defines the request payload: Generate SSO token to access admin account.
type CorporateCreateSSOTokenParams struct {
	// Email maps to "email": User email of admin account.
	Email string `json:"email"`
}

// SSOToken defines the API response data: Generate SSO token to access admin account.
type SSOToken struct {
	// Token maps to "token": Session token, it will remain valid for 15 days.
	Token Secret `json:"token"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasSSOToken prevents recursion during JSON marshaling and unmarshaling.
type aliasSSOToken SSOToken

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *SSOToken) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasSSOToken
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = SSOToken(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v SSOToken) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasSSOToken(v), v.Extra)
}

// CorporateListSubAccountsResultSubAccountItem holds structured API response data with 5 typed fields.
type CorporateListSubAccountsResultSubAccountItem struct {
	// Active maps to "active": Whether the sub-account is active or not.
	Active bool `json:"active"`
	// CompanyName maps to "companyName": Name of the sub-account company.
	CompanyName string `json:"companyName"`
	// CreatedAt maps to "createdAt": Timestamp when the sub-account was created.
	CreatedAt int64 `json:"createdAt"`
	// Groups maps to "groups": Group details.
	Groups []CorporateListInvitedUsersResultUserItemGroups `json:"groups"`
	// ID maps to "id": id of the sub-account.
	ID int64 `json:"id"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasCorporateListSubAccountsResultSubAccountItem prevents recursion during JSON marshaling and unmarshaling.
type aliasCorporateListSubAccountsResultSubAccountItem CorporateListSubAccountsResultSubAccountItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *CorporateListSubAccountsResultSubAccountItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasCorporateListSubAccountsResultSubAccountItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = CorporateListSubAccountsResultSubAccountItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v CorporateListSubAccountsResultSubAccountItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasCorporateListSubAccountsResultSubAccountItem(v), v.Extra)
}

// CorporateListSubAccountsResult defines the API response data: Get the list of all the sub-accounts of the master account.
type CorporateListSubAccountsResult struct {
	// Count maps to "count": Total number of subaccounts.
	Count int64 `json:"count,omitzero"`
	// SubAccounts holds the "subAccounts" field value.
	SubAccounts []CorporateListSubAccountsResultSubAccountItem `json:"subAccounts,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasCorporateListSubAccountsResult prevents recursion during JSON marshaling and unmarshaling.
type aliasCorporateListSubAccountsResult CorporateListSubAccountsResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *CorporateListSubAccountsResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasCorporateListSubAccountsResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = CorporateListSubAccountsResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v CorporateListSubAccountsResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasCorporateListSubAccountsResult(v), v.Extra)
}

// CorporateCreateSubAccountParams defines the request payload: Create a new sub-account under a master account.
type CorporateCreateSubAccountParams struct {
	// CompanyName maps to "companyName": Set the name of the sub-account company.
	CompanyName string `json:"companyName"`
	// Email maps to "email": Email address for the organization.
	Email string `json:"email"`
	// GroupIDs maps to "groupIds": Set the group(s) for the sub-account.
	GroupIDs []string `json:"groupIds,omitzero"`
	// Language maps to "language": Set the language of the sub-account.
	Language string `json:"language,omitzero"`
	// Timezone maps to "timezone": Set the timezone of the sub-account.
	Timezone string `json:"timezone,omitzero"`
}

// IDResult defines the shared API response data: Create a new sub-account under a master account.
type IDResult struct {
	// ID maps to "id": ID of the sub-account created.
	ID int64 `json:"id"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasIDResult prevents recursion during JSON marshaling and unmarshaling.
type aliasIDResult IDResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *IDResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasIDResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = IDResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v IDResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasIDResult(v), v.Extra)
}

// AssociateSubAccountIPParams defines the request payload: Associate an IP to sub-accounts.
type AssociateSubAccountIPParams struct {
	// IDs maps to "ids": Pass the list of sub-account Ids to be associated with the IP address.
	IDs []int64 `json:"ids"`
	// IP maps to "ip": IP address.
	IP string `json:"ip"`
}

// DissociateSubAccountIPParams defines the request payload: Dissociate an IP to sub-accounts.
type DissociateSubAccountIPParams struct {
	// IDs maps to "ids": Pass the list of sub-account Ids to be dissociated from the IP address.
	IDs []int64 `json:"ids"`
	// IP maps to "ip": IP address.
	IP string `json:"ip"`
}

// CorporateCreateSubAccountKeyParams defines the request payload: Create an API key for a sub-account.
type CorporateCreateSubAccountKeyParams struct {
	// ID maps to "id": Id of the sub-account organization.
	ID int64 `json:"id"`
	// Name maps to "name": Name of the API key.
	Name string `json:"name"`
}

// CorporateCreateSubAccountKeyResult defines the API response data: Create an API key for a sub-account.
type CorporateCreateSubAccountKeyResult struct {
	// Key maps to "key": API key.
	Key Secret `json:"key"`
	// Status maps to "status": Status of the API operation.
	Status string `json:"status"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasCorporateCreateSubAccountKeyResult prevents recursion during JSON marshaling and unmarshaling.
type aliasCorporateCreateSubAccountKeyResult CorporateCreateSubAccountKeyResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *CorporateCreateSubAccountKeyResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasCorporateCreateSubAccountKeyResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = CorporateCreateSubAccountKeyResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v CorporateCreateSubAccountKeyResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasCorporateCreateSubAccountKeyResult(v), v.Extra)
}

// CorporateCreateSubAccountSSOTokenParams defines the request payload: Generate SSO token to access sub-account.
type CorporateCreateSubAccountSSOTokenParams struct {
	// Email maps to "email": User email of sub-account organization.
	Email string `json:"email,omitzero"`
	// ID maps to "id": Id of the sub-account organization.
	ID int64 `json:"id"`
	// Target maps to "target": Target holds the "target" field value.
	Target string `json:"target,omitzero"`
	// URL maps to "url": Set the full target URL after login success.
	URL string `json:"url,omitzero"`
}

// CorporateGetSubAccountPlanInfoCreditsEmails defines the API response data: Email credits remaining on the sub-account.
type CorporateGetSubAccountPlanInfoCreditsEmails struct {
	// Quantity maps to "quantity": Quantity of email messaging limits provided.
	Quantity int64 `json:"quantity,omitzero"`
	// Remaining maps to "remaining": Available email messaging limits for use.
	Remaining int64 `json:"remaining,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasCorporateGetSubAccountPlanInfoCreditsEmails prevents recursion during JSON marshaling and unmarshaling.
type aliasCorporateGetSubAccountPlanInfoCreditsEmails CorporateGetSubAccountPlanInfoCreditsEmails

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *CorporateGetSubAccountPlanInfoCreditsEmails) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasCorporateGetSubAccountPlanInfoCreditsEmails
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = CorporateGetSubAccountPlanInfoCreditsEmails(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v CorporateGetSubAccountPlanInfoCreditsEmails) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasCorporateGetSubAccountPlanInfoCreditsEmails(v), v.Extra)
}

// CorporateGetSubAccountResultPlanInfoCredits defines the API response data: Credits quota and remaining credits on the sub-account.
type CorporateGetSubAccountResultPlanInfoCredits struct {
	// Emails maps to "emails": Email credits remaining on the sub-account.
	Emails *CorporateGetSubAccountPlanInfoCreditsEmails `json:"emails,omitzero"`
	// ExternalFeeds maps to "externalFeeds": externalFeeds credits remaining on the sub-account.
	ExternalFeeds *CorporateGetSubAccountPlanInfoCreditsEmails `json:"externalFeeds,omitzero"`
	// SMS maps to "sms": SMS credits remaining on the sub-account.
	SMS *CorporateGetSubAccountPlanInfoCreditsEmails `json:"sms,omitzero"`
	// WhatsApp maps to "whatsapp": Whatsapp credits remaining on the sub-account.
	WhatsApp *CorporateGetSubAccountPlanInfoCreditsEmails `json:"whatsapp,omitzero"`
	// WpSubscribers maps to "wpSubscribers": Push credits remaining on the sub-account.
	WpSubscribers *CorporateGetSubAccountPlanInfoCreditsEmails `json:"wpSubscribers,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasCorporateGetSubAccountResultPlanInfoCredits prevents recursion during JSON marshaling and unmarshaling.
type aliasCorporateGetSubAccountResultPlanInfoCredits CorporateGetSubAccountResultPlanInfoCredits

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *CorporateGetSubAccountResultPlanInfoCredits) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasCorporateGetSubAccountResultPlanInfoCredits
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = CorporateGetSubAccountResultPlanInfoCredits(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v CorporateGetSubAccountResultPlanInfoCredits) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasCorporateGetSubAccountResultPlanInfoCredits(v), v.Extra)
}

// CorporateGetSubAccountResultPlanInfoFeatures defines the API response data: Features available on the sub-account.
type CorporateGetSubAccountResultPlanInfoFeatures struct {
	// Inbox maps to "inbox": Inbox details / Not applicable on ENTv2.
	Inbox *CorporateGetSubAccountPlanInfoCreditsEmails `json:"inbox,omitzero"`
	// LandingPage maps to "landingPage": Landing page details / Not applicable on ENTv2.
	LandingPage *CorporateGetSubAccountPlanInfoCreditsEmails `json:"landingPage,omitzero"`
	// SalesUsers maps to "salesUsers": Sales and service users to use phone, sales and conversations.
	SalesUsers *CorporateGetSubAccountPlanInfoCreditsEmails `json:"salesUsers,omitzero"`
	// Users maps to "users": Marketing users to manage the marketing channels.
	Users *CorporateGetSubAccountPlanInfoCreditsEmails `json:"users,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasCorporateGetSubAccountResultPlanInfoFeatures prevents recursion during JSON marshaling and unmarshaling.
type aliasCorporateGetSubAccountResultPlanInfoFeatures CorporateGetSubAccountResultPlanInfoFeatures

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *CorporateGetSubAccountResultPlanInfoFeatures) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasCorporateGetSubAccountResultPlanInfoFeatures
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = CorporateGetSubAccountResultPlanInfoFeatures(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v CorporateGetSubAccountResultPlanInfoFeatures) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasCorporateGetSubAccountResultPlanInfoFeatures(v), v.Extra)
}

// CorporateGetSubAccountResultPlanInfo defines the API response data: Sub-account plan details.
type CorporateGetSubAccountResultPlanInfo struct {
	// Credits maps to "credits": Credits quota and remaining credits on the sub-account.
	Credits *CorporateGetSubAccountResultPlanInfoCredits `json:"credits,omitzero"`
	// Features maps to "features": Features available on the sub-account.
	Features *CorporateGetSubAccountResultPlanInfoFeatures `json:"features,omitzero"`
	// PlanType maps to "planType": type of the plan.
	PlanType string `json:"planType,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasCorporateGetSubAccountResultPlanInfo prevents recursion during JSON marshaling and unmarshaling.
type aliasCorporateGetSubAccountResultPlanInfo CorporateGetSubAccountResultPlanInfo

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *CorporateGetSubAccountResultPlanInfo) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasCorporateGetSubAccountResultPlanInfo
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = CorporateGetSubAccountResultPlanInfo(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v CorporateGetSubAccountResultPlanInfo) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasCorporateGetSubAccountResultPlanInfo(v), v.Extra)
}

// CorporateGetSubAccountResult defines the API response data: Get sub-account details.
type CorporateGetSubAccountResult struct {
	// CompanyName maps to "companyName": Sub-account company name.
	CompanyName string `json:"companyName,omitzero"`
	// Email maps to "email": Email id of the sub-account organization.
	Email string `json:"email,omitzero"`
	// Groups maps to "groups": List of groups associated with the sub-account.
	Groups []CorporateListInvitedUsersResultUserItemGroups `json:"groups,omitzero"`
	// Name maps to "name": Name of the sub-account user.
	Name string `json:"name,omitzero"`
	// PlanInfo maps to "planInfo": Sub-account plan details.
	PlanInfo *CorporateGetSubAccountResultPlanInfo `json:"planInfo,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasCorporateGetSubAccountResult prevents recursion during JSON marshaling and unmarshaling.
type aliasCorporateGetSubAccountResult CorporateGetSubAccountResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *CorporateGetSubAccountResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasCorporateGetSubAccountResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = CorporateGetSubAccountResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v CorporateGetSubAccountResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasCorporateGetSubAccountResult(v), v.Extra)
}

// CorporateToggleSubAccountAppsParams defines the request payload: List of enable/disable applications on the sub-account.
type CorporateToggleSubAccountAppsParams struct {
	// Analytics maps to "analytics": Set this field to enable or disable Analytics on the sub-account.
	Analytics *bool `json:"analytics,omitzero"`
	// Automation maps to "automation": Set this field to enable or disable Automation on the sub-account.
	Automation *bool `json:"automation,omitzero"`
	// Conversations maps to "conversations": Set this field to enable or disable Conversations on the sub-account.
	Conversations *bool `json:"conversations,omitzero"`
	// CRM maps to "crm": Set this field to enable or disable Sales CRM on the sub-account.
	CRM *bool `json:"crm,omitzero"`
	// EmailCampaigns maps to "email-campaigns": Set this field to enable or disable Email Campaigns on the sub-account.
	EmailCampaigns *bool `json:"email-campaigns,omitzero"`
	// FacebookAds maps to "facebook-ads": Set this field to enable or disable Facebook ads on the sub-account.
	FacebookAds *bool `json:"facebook-ads,omitzero"`
	// Inbox maps to "inbox": Set this field to enable or disable Inbox on the sub-account / Not applicable on ENTv2.
	Inbox *bool `json:"inbox,omitzero"`
	// LandingPages maps to "landing-pages": Set this field to enable or disable Landing pages on the sub-account.
	LandingPages *bool `json:"landing-pages,omitzero"`
	// Meetings maps to "meetings": Set this field to enable or disable Meetings on the sub-account.
	Meetings *bool `json:"meetings,omitzero"`
	// SMSCampaigns maps to "sms-campaigns": Set this field to enable or disable SMS Marketing on the sub-account.
	SMSCampaigns *bool `json:"sms-campaigns,omitzero"`
	// TransactionalEmails maps to "transactional-emails": Set this field to enable or disable Transactional Email on the sub-account.
	TransactionalEmails *bool `json:"transactional-emails,omitzero"`
	// TransactionalSMS maps to "transactional-sms": Set this field to enable or disable Transactional SMS on the sub-account.
	TransactionalSMS *bool `json:"transactional-sms,omitzero"`
	// WebPush maps to "web-push": Set this field to enable or disable Web Push on the sub-account.
	WebPush *bool `json:"web-push,omitzero"`
	// WhatsApp maps to "whatsapp": Set this field to enable or disable Whatsapp campaigns on the sub-account.
	WhatsApp *bool `json:"whatsapp,omitzero"`
}

// CorporateUpdateSubAccountPlanParamsCredits defines the request payload: Credit details to update.
type CorporateUpdateSubAccountPlanParamsCredits struct {
	// Email maps to "email": Number of email credits | Pass the value -1 for unlimited emails in ENTv2 only.
	Email *int64 `json:"email,omitzero"`
	// ExternalFeeds maps to "externalFeeds": Number of externalFeeds credits, possible values are 0 or 1 |available in ENTv2 only.
	ExternalFeeds Decimal `json:"externalFeeds,omitzero"`
	// SMS maps to "sms": Number of SMS credits | Pass the value -1 for unlimited SMS in ENTv2 only.
	SMS Decimal `json:"sms,omitzero"`
	// WhatsApp maps to "whatsapp": Number of whatsapp credits | Pass the value -1 for unlimited whatsapp in ENTv2 only.
	WhatsApp Decimal `json:"whatsapp,omitzero"`
	// WpSubscribers maps to "wpSubscribers": Number of Push credits, possible value is 0 and -1 | available in ENT-v2 only.
	WpSubscribers *int64 `json:"wpSubscribers,omitzero"`
}

// CorporateUpdateSubAccountPlanParamsFeatures defines the request payload: Features details to update.
type CorporateUpdateSubAccountPlanParamsFeatures struct {
	// Inbox maps to "inbox": Number of inboxes / Not required on ENTv2.
	Inbox *int64 `json:"inbox,omitzero"`
	// LandingPage maps to "landingPage": Number of landing pages.
	LandingPage *int64 `json:"landingPage,omitzero"`
	// SalesUsers maps to "salesUsers": Number of sales and service users | only available in ENT-V2.
	SalesUsers *int64 `json:"salesUsers,omitzero"`
	// Users maps to "users": Number of multi-users.
	Users *int64 `json:"users,omitzero"`
}

// CorporateUpdateSubAccountPlanParams defines the request payload: Details of the plan to be changed.
type CorporateUpdateSubAccountPlanParams struct {
	// Credits maps to "credits": Credit details to update.
	Credits *CorporateUpdateSubAccountPlanParamsCredits `json:"credits,omitzero"`
	// Features maps to "features": Features details to update.
	Features *CorporateUpdateSubAccountPlanParamsFeatures `json:"features,omitzero"`
}

// CorporateSubAccountAPIKeyPrivilegeItem holds structured API response data with 2 typed fields.
type CorporateSubAccountAPIKeyPrivilegeItem struct {
	// Resource holds the "resource" field value.
	Resource string `json:"resource,omitzero"`
	// Action holds the "action" field value.
	Action string `json:"action,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasCorporateSubAccountAPIKeyPrivilegeItem prevents recursion during JSON marshaling and unmarshaling.
type aliasCorporateSubAccountAPIKeyPrivilegeItem CorporateSubAccountAPIKeyPrivilegeItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *CorporateSubAccountAPIKeyPrivilegeItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasCorporateSubAccountAPIKeyPrivilegeItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = CorporateSubAccountAPIKeyPrivilegeItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v CorporateSubAccountAPIKeyPrivilegeItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasCorporateSubAccountAPIKeyPrivilegeItem(v), v.Extra)
}

// CorporateSubAccountAPIKey defines the API response data: Schema for corporateSubAccountApiKey.
type CorporateSubAccountAPIKey struct {
	// Key maps to "key": API key value.
	Key Secret `json:"key,omitzero"`
	// Name maps to "name": Name of the API key.
	Name string `json:"name,omitzero"`
	// Identifier maps to "identifier": 6-character alphanumeric key identifier, used as `keyId` in the key endpoints.
	Identifier *string `json:"identifier,omitzero"`
	// Status maps to "status": Status of the API key.
	Status string `json:"status,omitzero"`
	// Email maps to "email": Email of the account that created the key.
	Email *string `json:"email,omitzero"`
	// IsMCP maps to "is_mcp": Whether this is an MCP key.
	IsMCP bool `json:"is_mcp,omitzero"`
	// MCPKey maps to "mcp_key": MCP key value, only set for MCP keys.
	MCPKey Secret `json:"mcp_key,omitzero"`
	// CreatedDate maps to "created_date": Creation timestamp.
	CreatedDate *string `json:"created_date,omitzero"`
	// UpdatedDate maps to "updated_date": Last update timestamp.
	UpdatedDate *string `json:"updated_date,omitzero"`
	// LastUsedDate maps to "last_used_date": Last usage timestamp.
	LastUsedDate *string `json:"last_used_date,omitzero"`
	// ExpiryAt maps to "expiry_at": Expiry timestamp, null if the key never expires.
	ExpiryAt *string `json:"expiry_at,omitzero"`
	// AccessMode maps to "access_mode": Only set when the key has a privileges document configured.
	AccessMode *string `json:"access_mode,omitzero"`
	// Privileges maps to "privileges": Only set when `access_mode` is `restricted`.
	Privileges []CorporateSubAccountAPIKeyPrivilegeItem `json:"privileges,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasCorporateSubAccountAPIKey prevents recursion during JSON marshaling and unmarshaling.
type aliasCorporateSubAccountAPIKey CorporateSubAccountAPIKey

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *CorporateSubAccountAPIKey) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasCorporateSubAccountAPIKey
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = CorporateSubAccountAPIKey(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v CorporateSubAccountAPIKey) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasCorporateSubAccountAPIKey(v), v.Extra)
}

// CorporateSubAccountAPIKeyList defines the API response data: List sub-account API keys.
type CorporateSubAccountAPIKeyList struct {
	// Keys maps to "keys": API keys of the sub-account.
	Keys []CorporateSubAccountAPIKey `json:"keys,omitzero"`
	// Count maps to "count": Number of keys returned.
	Count int64 `json:"count,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasCorporateSubAccountAPIKeyList prevents recursion during JSON marshaling and unmarshaling.
type aliasCorporateSubAccountAPIKeyList CorporateSubAccountAPIKeyList

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *CorporateSubAccountAPIKeyList) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasCorporateSubAccountAPIKeyList
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = CorporateSubAccountAPIKeyList(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v CorporateSubAccountAPIKeyList) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasCorporateSubAccountAPIKeyList(v), v.Extra)
}

// CorporateCreateSubAccountParamsPrivilegeItem holds structured request payload with 2 typed fields.
type CorporateCreateSubAccountParamsPrivilegeItem struct {
	// Resource holds the "resource" field value.
	Resource string `json:"resource,omitzero"`
	// Action holds the "action" field value.
	Action string `json:"action,omitzero"`
}

// CorporateCreateSubAccountAPIKeyParams defines the request payload: Create a sub-account API key.
type CorporateCreateSubAccountAPIKeyParams struct {
	// Name maps to "name": Name of the API key, unique on the sub-account.
	Name string `json:"name"`
	// ExpiryAt maps to "expiry_at": Optional expiry timestamp.
	ExpiryAt string `json:"expiry_at,omitzero"`
	// AccessMode maps to "access_mode": Access mode of the key.
	AccessMode string `json:"access_mode,omitzero"`
	// Privileges maps to "privileges": Privileges to grant when `access_mode` is `restricted`, where the list must not be empty.
	Privileges []CorporateCreateSubAccountParamsPrivilegeItem `json:"privileges,omitzero"`
}

// CorporateUpdateSubAccountParamsPrivilegeItem holds structured request payload with 2 typed fields.
type CorporateUpdateSubAccountParamsPrivilegeItem struct {
	// Resource holds the "resource" field value.
	Resource string `json:"resource,omitzero"`
	// Action holds the "action" field value.
	Action string `json:"action,omitzero"`
}

// CorporateUpdateSubAccountKeyParams defines the request payload: Update a sub-account API key.
type CorporateUpdateSubAccountKeyParams struct {
	// Name maps to "name": New name of the key, unique on the sub-account.
	Name string `json:"name,omitzero"`
	// ExpiryAt maps to "expiry_at": New expiry timestamp, between 7 and 365 days from now.
	ExpiryAt string `json:"expiry_at,omitzero"`
	// AccessMode maps to "access_mode": Access mode of the key.
	AccessMode string `json:"access_mode,omitzero"`
	// Privileges maps to "privileges": Privileges of the key, applied only when `access_mode` is sent.
	Privileges []CorporateUpdateSubAccountParamsPrivilegeItem `json:"privileges,omitzero"`
	// Status maps to "status": New status of the key.
	Status string `json:"status,omitzero"`
}

// CorporateDeleteSubAccountKeyResult defines the API response data: Delete a sub-account API key.
type CorporateDeleteSubAccountKeyResult struct {
	// Status holds the "status" field value.
	Status string `json:"status,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasCorporateDeleteSubAccountKeyResult prevents recursion during JSON marshaling and unmarshaling.
type aliasCorporateDeleteSubAccountKeyResult CorporateDeleteSubAccountKeyResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *CorporateDeleteSubAccountKeyResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasCorporateDeleteSubAccountKeyResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = CorporateDeleteSubAccountKeyResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v CorporateDeleteSubAccountKeyResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasCorporateDeleteSubAccountKeyResult(v), v.Extra)
}

// CorporateUpdateSubAccountsPlanParamsCredits defines the request payload: Credit details to update.
type CorporateUpdateSubAccountsPlanParamsCredits struct {
	// Email maps to "email": Number of email credits | Pass the value -1 for unlimited emails in ENTv2 only.
	Email *int64 `json:"email,omitzero"`
	// ExternalFeeds maps to "externalFeeds": Number of externalFeeds credits, possible values are 0 or 1 |available in ENTv2 only.
	ExternalFeeds Decimal `json:"externalFeeds,omitzero"`
	// SMS maps to "sms": Number of SMS credits | Pass the value -1 for unlimited SMS in ENTv2 only.
	SMS Decimal `json:"sms,omitzero"`
	// WhatsApp maps to "whatsapp": Number of whatsapp credits | Pass the value -1 for unlimited whatsapp in ENTv2 only.
	WhatsApp Decimal `json:"whatsapp,omitzero"`
	// WpSubscribers maps to "wpSubscribers": Number of Push credits, possible value is 0 and -1 | available in ENT-v2 only.
	WpSubscribers *int64 `json:"wpSubscribers,omitzero"`
}

// CorporateUpdateSubAccountsPlanParamsFeatures defines the request payload: Features details to update.
type CorporateUpdateSubAccountsPlanParamsFeatures struct {
	// LandingPage maps to "landingPage": Number of landing pages.
	LandingPage *int64 `json:"landingPage,omitzero"`
	// SalesUsers maps to "salesUsers": Number of sales and service users | only available in ENT-V2.
	SalesUsers *int64 `json:"salesUsers,omitzero"`
	// Users maps to "users": Number of multi-users.
	Users *int64 `json:"users,omitzero"`
}

// CorporateUpdateSubAccountsPlanParams defines the request payload: Details of the plan to be changed.
type CorporateUpdateSubAccountsPlanParams struct {
	// Credits maps to "credits": Credit details to update.
	Credits *CorporateUpdateSubAccountsPlanParamsCredits `json:"credits,omitzero"`
	// Features maps to "features": Features details to update.
	Features *CorporateUpdateSubAccountsPlanParamsFeatures `json:"features,omitzero"`
	// SubAccountIDs maps to "subAccountIds": List of sub-account ids.
	SubAccountIDs []int64 `json:"subAccountIds,omitzero"`
}

// CorporateInviteUserParamsPrivilegeItem defines the request payload: Privileges given to the user.
type CorporateInviteUserParamsPrivilegeItem struct {
	// Feature maps to "feature": Feature name.
	Feature string `json:"feature,omitzero"`
	// Permissions maps to "permissions": Permissions for a given feature.
	Permissions []string `json:"permissions,omitzero"`
}

// CorporateInviteUserParams defines the request payload: Send invitation to an admin user.
type CorporateInviteUserParams struct {
	// AllFeaturesAccess maps to "all_features_access": All access to the features.
	AllFeaturesAccess bool `json:"all_features_access"`
	// Email maps to "email": Email address for the organization.
	Email string `json:"email"`
	// GroupIDs maps to "groupIds": Ids of Group.
	GroupIDs []string `json:"groupIds,omitzero"`
	// Privileges holds the "privileges" field value.
	Privileges []CorporateInviteUserParamsPrivilegeItem `json:"privileges"`
}

// CorporateGetUserPermissionsResult defines the API response data: Check admin user permissions.
type CorporateGetUserPermissionsResult struct {
	// Email maps to "email": Email address of the user.
	Email string `json:"email"`
	// FeatureAccess maps to "feature_access": Granular feature permissions given to the user.
	FeatureAccess CorporateListInvitedUsersUserItemFeatureAccess `json:"feature_access"`
	// Groups holds the "groups" field value.
	Groups []CorporateListInvitedUsersResultUserItemGroups `json:"groups"`
	// Status maps to "status": Status of the invited user.
	Status string `json:"status"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasCorporateGetUserPermissionsResult prevents recursion during JSON marshaling and unmarshaling.
type aliasCorporateGetUserPermissionsResult CorporateGetUserPermissionsResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *CorporateGetUserPermissionsResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasCorporateGetUserPermissionsResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = CorporateGetUserPermissionsResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v CorporateGetUserPermissionsResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasCorporateGetUserPermissionsResult(v), v.Extra)
}

// CorporateUpdateUserParamsPrivilegeItem defines the request payload: Permission on features.
type CorporateUpdateUserParamsPrivilegeItem struct {
	// Feature maps to "feature": feature name.
	Feature string `json:"feature,omitzero"`
	// Permissions maps to "permissions": Permission for the feature.
	Permissions []string `json:"permissions,omitzero"`
}

// CorporateUpdateUserPermissionsParams defines the request payload: Change admin user permissions.
type CorporateUpdateUserPermissionsParams struct {
	// AllFeaturesAccess maps to "all_features_access": All access to the features.
	AllFeaturesAccess bool `json:"all_features_access"`
	// Privileges holds the "privileges" field value.
	Privileges []CorporateUpdateUserParamsPrivilegeItem `json:"privileges"`
}

// AccountListActivitiesResultLogItem holds structured API response data with 5 typed fields.
type AccountListActivitiesResultLogItem struct {
	// Action maps to "action": Type of activity in the account.
	Action string `json:"action"`
	// Date maps to "date": Time of the activity.
	Date string `json:"date"`
	// UserAgent maps to "user_agent": Browser details of the user who performed the activity.
	UserAgent string `json:"user_agent"`
	// UserEmail maps to "user_email": Email address of the user who performed activity in the account.
	UserEmail string `json:"user_email"`
	// UserIP maps to "user_ip": IP address of the user who performed activity in the account.
	UserIP string `json:"user_ip"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasAccountListActivitiesResultLogItem prevents recursion during JSON marshaling and unmarshaling.
type aliasAccountListActivitiesResultLogItem AccountListActivitiesResultLogItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *AccountListActivitiesResultLogItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasAccountListActivitiesResultLogItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = AccountListActivitiesResultLogItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v AccountListActivitiesResultLogItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasAccountListActivitiesResultLogItem(v), v.Extra)
}

// AccountListActivitiesResult defines the API response data: Get user activity logs.
type AccountListActivitiesResult struct {
	// Logs maps to "logs": Get user activity logs.
	Logs []AccountListActivitiesResultLogItem `json:"logs,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasAccountListActivitiesResult prevents recursion during JSON marshaling and unmarshaling.
type aliasAccountListActivitiesResult AccountListActivitiesResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *AccountListActivitiesResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasAccountListActivitiesResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = AccountListActivitiesResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v AccountListActivitiesResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasAccountListActivitiesResult(v), v.Extra)
}

// UsersListInvitedResultUserItemFeatureAccess defines the API response data: Feature accessiblity given to the user.
type UsersListInvitedResultUserItemFeatureAccess struct {
	// Conversations maps to "conversations": Conversations features accessiblity.
	Conversations string `json:"conversations,omitzero"`
	// CRM maps to "crm": CRM features accessiblity.
	CRM string `json:"crm,omitzero"`
	// Marketing maps to "marketing": Marketing features accessiblity.
	Marketing string `json:"marketing,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasUsersListInvitedResultUserItemFeatureAccess prevents recursion during JSON marshaling and unmarshaling.
type aliasUsersListInvitedResultUserItemFeatureAccess UsersListInvitedResultUserItemFeatureAccess

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *UsersListInvitedResultUserItemFeatureAccess) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasUsersListInvitedResultUserItemFeatureAccess
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = UsersListInvitedResultUserItemFeatureAccess(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v UsersListInvitedResultUserItemFeatureAccess) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasUsersListInvitedResultUserItemFeatureAccess(v), v.Extra)
}

// UsersListInvitedResultUserItem holds structured API response data with 4 typed fields.
type UsersListInvitedResultUserItem struct {
	// Email maps to "email": Email address of the user.
	Email string `json:"email"`
	// FeatureAccess maps to "feature_access": Feature accessiblity given to the user.
	FeatureAccess UsersListInvitedResultUserItemFeatureAccess `json:"feature_access"`
	// IsOwner maps to "is_owner": Flag for indicating is user owner of the organization.
	IsOwner string `json:"is_owner"`
	// Status maps to "status": Status of the invited user.
	Status string `json:"status"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasUsersListInvitedResultUserItem prevents recursion during JSON marshaling and unmarshaling.
type aliasUsersListInvitedResultUserItem UsersListInvitedResultUserItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *UsersListInvitedResultUserItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasUsersListInvitedResultUserItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = UsersListInvitedResultUserItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v UsersListInvitedResultUserItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasUsersListInvitedResultUserItem(v), v.Extra)
}

// UsersListInvitedResult defines the API response data: Get the list of all your users.
type UsersListInvitedResult struct {
	// Users maps to "users": Get invited users list.
	Users []UsersListInvitedResultUserItem `json:"users,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasUsersListInvitedResult prevents recursion during JSON marshaling and unmarshaling.
type aliasUsersListInvitedResult UsersListInvitedResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *UsersListInvitedResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasUsersListInvitedResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = UsersListInvitedResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v UsersListInvitedResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasUsersListInvitedResult(v), v.Extra)
}

// UsersListCustomRolesResultRoleItem holds structured API response data with 4 typed fields.
type UsersListCustomRolesResultRoleItem struct {
	// ID holds the "id" field value.
	ID string `json:"id"`
	// Name holds the "name" field value.
	Name string `json:"name"`
	// UsersCount maps to "users_count": Number of users assigned to the role.
	UsersCount int64 `json:"users_count"`
	// VerticalAccess maps to "vertical_access": Access level per product area (for example `marketing`, `crm`, `conversation`).
	VerticalAccess map[string]string `json:"vertical_access,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasUsersListCustomRolesResultRoleItem prevents recursion during JSON marshaling and unmarshaling.
type aliasUsersListCustomRolesResultRoleItem UsersListCustomRolesResultRoleItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *UsersListCustomRolesResultRoleItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasUsersListCustomRolesResultRoleItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = UsersListCustomRolesResultRoleItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v UsersListCustomRolesResultRoleItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasUsersListCustomRolesResultRoleItem(v), v.Extra)
}

// UsersListCustomRolesResult defines the API response data: Get custom roles.
type UsersListCustomRolesResult struct {
	// Count maps to "count": Total number of roles.
	Count int64 `json:"count"`
	// CurrentPage holds the "current_page" field value.
	CurrentPage int64 `json:"current_page"`
	// TotalPages holds the "total_pages" field value.
	TotalPages int64 `json:"total_pages"`
	// Roles holds the "roles" field value.
	Roles []UsersListCustomRolesResultRoleItem `json:"roles"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasUsersListCustomRolesResult prevents recursion during JSON marshaling and unmarshaling.
type aliasUsersListCustomRolesResult UsersListCustomRolesResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *UsersListCustomRolesResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasUsersListCustomRolesResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = UsersListCustomRolesResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v UsersListCustomRolesResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasUsersListCustomRolesResult(v), v.Extra)
}

// CustomRoleParamsPrivilegeItem holds structured request payload with 2 typed fields.
type CustomRoleParamsPrivilegeItem struct {
	// Feature holds the "feature" field value.
	Feature string `json:"feature"`
	// Permissions holds the "permissions" field value.
	Permissions []string `json:"permissions"`
}

// CustomRoleParams defines the request payload: Create a custom role.
type CustomRoleParams struct {
	// Name maps to "name": Name of the role.
	Name string `json:"name"`
	// AllFeaturesAccess maps to "all_features_access": Grant every feature available to the organization.
	AllFeaturesAccess *bool `json:"all_features_access,omitzero"`
	// Privileges maps to "privileges": Feature permissions of the role.
	Privileges []CustomRoleParamsPrivilegeItem `json:"privileges,omitzero"`
}

// UsersGetCustomRoleResultPrivilegeItem holds structured API response data with 2 typed fields.
type UsersGetCustomRoleResultPrivilegeItem struct {
	// Feature holds the "feature" field value.
	Feature string `json:"feature"`
	// Permissions holds the "permissions" field value.
	Permissions []string `json:"permissions"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasUsersGetCustomRoleResultPrivilegeItem prevents recursion during JSON marshaling and unmarshaling.
type aliasUsersGetCustomRoleResultPrivilegeItem UsersGetCustomRoleResultPrivilegeItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *UsersGetCustomRoleResultPrivilegeItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasUsersGetCustomRoleResultPrivilegeItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = UsersGetCustomRoleResultPrivilegeItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v UsersGetCustomRoleResultPrivilegeItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasUsersGetCustomRoleResultPrivilegeItem(v), v.Extra)
}

// UsersGetCustomRoleResult defines the API response data: Get a custom role.
type UsersGetCustomRoleResult struct {
	// ID holds the "id" field value.
	ID string `json:"id"`
	// Name holds the "name" field value.
	Name string `json:"name"`
	// UsersCount holds the "users_count" field value.
	UsersCount int64 `json:"users_count"`
	// Privileges holds the "privileges" field value.
	Privileges []UsersGetCustomRoleResultPrivilegeItem `json:"privileges"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasUsersGetCustomRoleResult prevents recursion during JSON marshaling and unmarshaling.
type aliasUsersGetCustomRoleResult UsersGetCustomRoleResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *UsersGetCustomRoleResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasUsersGetCustomRoleResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = UsersGetCustomRoleResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v UsersGetCustomRoleResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasUsersGetCustomRoleResult(v), v.Extra)
}

// UsersRevokePermissionResult defines the API response data: Revoke user permission.
type UsersRevokePermissionResult struct {
	// CreditNotes maps to "credit_notes": Credit note.
	CreditNotes []string `json:"credit_notes,omitzero"`
	// Status maps to "status": Status of the API operation.
	Status string `json:"status"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasUsersRevokePermissionResult prevents recursion during JSON marshaling and unmarshaling.
type aliasUsersRevokePermissionResult UsersRevokePermissionResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *UsersRevokePermissionResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasUsersRevokePermissionResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = UsersRevokePermissionResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v UsersRevokePermissionResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasUsersRevokePermissionResult(v), v.Extra)
}

// InviteUserParamsPrivilegeItem defines the request payload: Privileges given to the user.
type InviteUserParamsPrivilegeItem struct {
	// Feature maps to "feature": Feature name.
	Feature string `json:"feature,omitzero"`
	// Permissions maps to "permissions": Permissions for a given feature.
	Permissions []string `json:"permissions,omitzero"`
}

// InviteUserParams defines the request payload: Send `role_id`, or `all_features_access` with `privileges` when it is `false`.
type InviteUserParams struct {
	// AllFeaturesAccess maps to "all_features_access": All access to the features.
	AllFeaturesAccess *bool `json:"all_features_access,omitzero"`
	// Email maps to "email": Email address for the organization.
	Email string `json:"email"`
	// Privileges holds the "privileges" field value.
	Privileges []InviteUserParamsPrivilegeItem `json:"privileges,omitzero"`
	// RoleID maps to "role_id": ID of a custom role, from `GET /organization/roles`.
	RoleID string `json:"role_id,omitzero"`
}

// UsersSendInvitationResult defines the API response data: Send invitation to user.
type UsersSendInvitationResult struct {
	// InvoiceID maps to "invoice_id": Invoice id.
	InvoiceID []string `json:"invoice_id,omitzero"`
	// Status maps to "status": Status of the API operation.
	Status string `json:"status"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasUsersSendInvitationResult prevents recursion during JSON marshaling and unmarshaling.
type aliasUsersSendInvitationResult UsersSendInvitationResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *UsersSendInvitationResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasUsersSendInvitationResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = UsersSendInvitationResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v UsersSendInvitationResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasUsersSendInvitationResult(v), v.Extra)
}

// UsersUpdatePermissionResult defines the API response data: Update permission for a user.
type UsersUpdatePermissionResult struct {
	// CreditNotes maps to "credit_notes": Credit note.
	CreditNotes []string `json:"credit_notes,omitzero"`
	// InvoiceID maps to "invoice_id": Invoice id.
	InvoiceID []string `json:"invoice_id,omitzero"`
	// Status maps to "status": Status of the API operation.
	Status string `json:"status"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasUsersUpdatePermissionResult prevents recursion during JSON marshaling and unmarshaling.
type aliasUsersUpdatePermissionResult UsersUpdatePermissionResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *UsersUpdatePermissionResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasUsersUpdatePermissionResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = UsersUpdatePermissionResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v UsersUpdatePermissionResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasUsersUpdatePermissionResult(v), v.Extra)
}

// UsersGetPermissionsResultRole defines the API response data: Custom role the user is linked to.
type UsersGetPermissionsResultRole struct {
	// ID maps to "id": ID of the custom role.
	ID string `json:"id"`
	// Name maps to "name": Name of the custom role.
	Name string `json:"name"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasUsersGetPermissionsResultRole prevents recursion during JSON marshaling and unmarshaling.
type aliasUsersGetPermissionsResultRole UsersGetPermissionsResultRole

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *UsersGetPermissionsResultRole) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasUsersGetPermissionsResultRole
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = UsersGetPermissionsResultRole(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v UsersGetPermissionsResultRole) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasUsersGetPermissionsResultRole(v), v.Extra)
}

// UsersGetPermissionsResult defines the API response data: Check user permission.
type UsersGetPermissionsResult struct {
	// Email maps to "email": Email address of the user.
	Email string `json:"email"`
	// Role maps to "role": Custom role the user is linked to.
	Role *UsersGetPermissionsResultRole `json:"role,omitzero"`
	// Privileges maps to "privileges": Granular feature permissions given to the user.
	Privileges []UsersGetCustomRoleResultPrivilegeItem `json:"privileges"`
	// Status maps to "status": Status of the invited user.
	Status string `json:"status"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasUsersGetPermissionsResult prevents recursion during JSON marshaling and unmarshaling.
type aliasUsersGetPermissionsResult UsersGetPermissionsResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *UsersGetPermissionsResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasUsersGetPermissionsResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = UsersGetPermissionsResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v UsersGetPermissionsResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasUsersGetPermissionsResult(v), v.Extra)
}

// ProcessInfoImport defines the API response data: Import process details with URLs to CSV reports.
type ProcessInfoImport struct {
	// InvalidEmails maps to "invalid_emails": URL to CSV file containing invalid email addresses, or null if none.
	InvalidEmails *string `json:"invalid_emails,omitzero"`
	// DuplicateContactID maps to "duplicate_contact_id": URL to CSV file containing duplicate contact IDs, or null if none.
	DuplicateContactID *string `json:"duplicate_contact_id,omitzero"`
	// DuplicateExtID maps to "duplicate_ext_id": URL to CSV file containing duplicate external IDs, or null if none.
	DuplicateExtID *string `json:"duplicate_ext_id,omitzero"`
	// DuplicateEmailID maps to "duplicate_email_id": URL to CSV file containing duplicate email IDs, or null if none.
	DuplicateEmailID *string `json:"duplicate_email_id,omitzero"`
	// DuplicatePhoneID maps to "duplicate_phone_id": URL to CSV file containing duplicate phone numbers, or null if none.
	DuplicatePhoneID *string `json:"duplicate_phone_id,omitzero"`
	// DuplicateWhatsAppID maps to "duplicate_whatsapp_id": URL to CSV file containing duplicate WhatsApp numbers, or null if none.
	DuplicateWhatsAppID *string `json:"duplicate_whatsapp_id,omitzero"`
	// DuplicateLandlineNumberID maps to "duplicate_landline_number_id": URL to CSV file containing duplicate landline numbers, or null if none.
	DuplicateLandlineNumberID *string `json:"duplicate_landline_number_id,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasProcessInfoImport prevents recursion during JSON marshaling and unmarshaling.
type aliasProcessInfoImport ProcessInfoImport

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *ProcessInfoImport) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasProcessInfoImport
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = ProcessInfoImport(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v ProcessInfoImport) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasProcessInfoImport(v), v.Extra)
}

// ProcessInfo defines the API response data: Additional process information, only returned for completed IMPORTUSER processes.
type ProcessInfo struct {
	// Import maps to "import": Import process details with URLs to CSV reports.
	Import *ProcessInfoImport `json:"import,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasProcessInfo prevents recursion during JSON marshaling and unmarshaling.
type aliasProcessInfo ProcessInfo

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *ProcessInfo) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasProcessInfo
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = ProcessInfo(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v ProcessInfo) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasProcessInfo(v), v.Extra)
}

// Process holds structured API response data with 5 typed fields.
type Process struct {
	// ID maps to "id": Unique identifier of the process.
	ID int64 `json:"id"`
	// Name maps to "name": Name/type of the process.
	Name string `json:"name"`
	// Status maps to "status": Current status of the process.
	Status string `json:"status"`
	// Info maps to "info": Additional process information, only returned for completed IMPORTUSER processes.
	Info *ProcessInfo `json:"info,omitzero"`
	// ExportURL maps to "export_url": Download URL for completed export processes (returned for SEARCH_EXPORT_USERS, SEARCH_EXPORT_USERS_API, CAMPAIGN_USER_DETAILS, and EXPORT_WEBHOOK process types)
	ExportURL string `json:"export_url,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasProcess prevents recursion during JSON marshaling and unmarshaling.
type aliasProcess Process

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *Process) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasProcess
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = Process(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v Process) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasProcess(v), v.Extra)
}

// ProcessList defines the API response data: Get background processes.
type ProcessList struct {
	// Count maps to "count": Total number of processes available on your account.
	Count int64 `json:"count"`
	// Processes maps to "processes": List of background processes on your account.
	Processes []Process `json:"processes"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasProcessList prevents recursion during JSON marshaling and unmarshaling.
type aliasProcessList ProcessList

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *ProcessList) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasProcessList
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = ProcessList(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v ProcessList) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasProcessList(v), v.Extra)
}

// SendersListResultSenderItemIPsItem holds structured API response data with 3 typed fields.
type SendersListResultSenderItemIPsItem struct {
	// Domain maps to "domain": Domain of the IP.
	Domain string `json:"domain"`
	// IP maps to "ip": Dedicated IP available in your account.
	IP string `json:"ip"`
	// Weight maps to "weight": Weight of the IP for this sender.
	Weight int64 `json:"weight"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasSendersListResultSenderItemIPsItem prevents recursion during JSON marshaling and unmarshaling.
type aliasSendersListResultSenderItemIPsItem SendersListResultSenderItemIPsItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *SendersListResultSenderItemIPsItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasSendersListResultSenderItemIPsItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = SendersListResultSenderItemIPsItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v SendersListResultSenderItemIPsItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasSendersListResultSenderItemIPsItem(v), v.Extra)
}

// SendersListResultSenderItem holds structured API response data with 5 typed fields.
type SendersListResultSenderItem struct {
	// Active maps to "active": Status of sender (true=activated, false=deactivated)
	Active bool `json:"active"`
	// Email maps to "email": From Email associated to the sender.
	Email string `json:"email"`
	// ID maps to "id": Id of the sender.
	ID int64 `json:"id"`
	// IPs maps to "ips": List of dedicated IP(s) available in the account.
	IPs []SendersListResultSenderItemIPsItem `json:"ips"`
	// Name maps to "name": From Name associated to the sender.
	Name string `json:"name"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasSendersListResultSenderItem prevents recursion during JSON marshaling and unmarshaling.
type aliasSendersListResultSenderItem SendersListResultSenderItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *SendersListResultSenderItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasSendersListResultSenderItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = SendersListResultSenderItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v SendersListResultSenderItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasSendersListResultSenderItem(v), v.Extra)
}

// SendersListResult defines the API response data: Get email senders.
type SendersListResult struct {
	// Senders maps to "senders": List of the senders available in your account.
	Senders []SendersListResultSenderItem `json:"senders,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasSendersListResult prevents recursion during JSON marshaling and unmarshaling.
type aliasSendersListResult SendersListResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *SendersListResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasSendersListResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = SendersListResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v SendersListResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasSendersListResult(v), v.Extra)
}

// CreateSenderParamsIPsItem holds structured request payload with 3 typed fields.
type CreateSenderParamsIPsItem struct {
	// Domain maps to "domain": Domain of the IP.
	Domain string `json:"domain"`
	// IP maps to "ip": Dedicated IP available in your account.
	IP string `json:"ip"`
	// Weight maps to "weight": Weight to apply to the IP.
	Weight *int64 `json:"weight,omitzero"`
}

// CreateSenderParams defines the request payload: Create email sender.
type CreateSenderParams struct {
	// Email maps to "email": From email to use for the sender.
	Email string `json:"email"`
	// IPs maps to "ips": **Mandatory in case of dedicated IP**.
	IPs []CreateSenderParamsIPsItem `json:"ips,omitzero"`
	// Name maps to "name": From Name to use for the sender.
	Name string `json:"name"`
}

// SendersCreateResult defines the API response data: Create email sender.
type SendersCreateResult struct {
	// DKIMError maps to "dkimError": Status of DKIM configuration for the sender (true = DKIM not well configured, false = DKIM well configured)
	DKIMError bool `json:"dkimError,omitzero"`
	// ID maps to "id": ID of the Sender created.
	ID int64 `json:"id"`
	// SPFError maps to "spfError": Status of SPF configuration for the sender (true = SPF not well configured, false = SPF well configured)
	SPFError bool `json:"spfError,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasSendersCreateResult prevents recursion during JSON marshaling and unmarshaling.
type aliasSendersCreateResult SendersCreateResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *SendersCreateResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasSendersCreateResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = SendersCreateResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v SendersCreateResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasSendersCreateResult(v), v.Extra)
}

// DomainsListResultDomainItemCreator defines the API response data: Information about who created the domain.
type DomainsListResultDomainItemCreator struct {
	// ID maps to "id": Creator's user ID.
	ID string `json:"id"`
	// Email maps to "email": Creator's email address.
	Email string `json:"email"`
	// CreationDate maps to "creationDate": Domain creation date.
	CreationDate string `json:"creationDate"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasDomainsListResultDomainItemCreator prevents recursion during JSON marshaling and unmarshaling.
type aliasDomainsListResultDomainItemCreator DomainsListResultDomainItemCreator

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *DomainsListResultDomainItemCreator) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasDomainsListResultDomainItemCreator
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = DomainsListResultDomainItemCreator(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v DomainsListResultDomainItemCreator) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasDomainsListResultDomainItemCreator(v), v.Extra)
}

// DomainsListResultDomainItem holds structured API response data with 7 typed fields.
type DomainsListResultDomainItem struct {
	// ID maps to "id": Unique identifier of the domain.
	ID string `json:"id"`
	// DomainName maps to "domain_name": Domain name.
	DomainName string `json:"domain_name"`
	// Authenticated maps to "authenticated": Status of domain authentication (true=authenticated, false=non authenticated)
	Authenticated bool `json:"authenticated"`
	// Verified maps to "verified": Status of domain verification (true=verified, false=non verified)
	Verified bool `json:"verified"`
	// IP maps to "ip": Dedicated IP associated with domain (null if none)
	IP *string `json:"ip,omitzero"`
	// Provider maps to "provider": DNS provider for the domain.
	Provider string `json:"provider"`
	// Creator maps to "creator": Information about who created the domain.
	Creator DomainsListResultDomainItemCreator `json:"creator"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasDomainsListResultDomainItem prevents recursion during JSON marshaling and unmarshaling.
type aliasDomainsListResultDomainItem DomainsListResultDomainItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *DomainsListResultDomainItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasDomainsListResultDomainItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = DomainsListResultDomainItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v DomainsListResultDomainItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasDomainsListResultDomainItem(v), v.Extra)
}

// DomainsListResult defines the API response data: Get the list of all sender domains.
type DomainsListResult struct {
	// Domains maps to "domains": List of the domains available in your account.
	Domains []DomainsListResultDomainItem `json:"domains"`
	// Count maps to "count": Total number of domains.
	Count int64 `json:"count"`
	// CurrentPage maps to "current_page": Current page number.
	CurrentPage int64 `json:"current_page"`
	// TotalPages maps to "total_pages": Total number of pages.
	TotalPages int64 `json:"total_pages"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasDomainsListResult prevents recursion during JSON marshaling and unmarshaling.
type aliasDomainsListResult DomainsListResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *DomainsListResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasDomainsListResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = DomainsListResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v DomainsListResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasDomainsListResult(v), v.Extra)
}

// CreateDomainParams defines the request payload: Create a new sender domain.
type CreateDomainParams struct {
	// Name maps to "name": Domain name to be added.
	Name string `json:"name"`
}

// DomainsCreateResultDNSRecordsBrevoCode defines the API response data: Brevo verification code record.
type DomainsCreateResultDNSRecordsBrevoCode struct {
	// HostName maps to "host_name": DNS record hostname.
	HostName string `json:"host_name"`
	// Type maps to "type": DNS record type.
	Type string `json:"type"`
	// Value maps to "value": DNS record value.
	Value string `json:"value"`
	// Status maps to "status": Whether the record is properly configured.
	Status bool `json:"status"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasDomainsCreateResultDNSRecordsBrevoCode prevents recursion during JSON marshaling and unmarshaling.
type aliasDomainsCreateResultDNSRecordsBrevoCode DomainsCreateResultDNSRecordsBrevoCode

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *DomainsCreateResultDNSRecordsBrevoCode) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasDomainsCreateResultDNSRecordsBrevoCode
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = DomainsCreateResultDNSRecordsBrevoCode(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v DomainsCreateResultDNSRecordsBrevoCode) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasDomainsCreateResultDNSRecordsBrevoCode(v), v.Extra)
}

// DomainsCreateResultDNSRecords defines the API response data: DNS records required for domain authentication.
type DomainsCreateResultDNSRecords struct {
	// BrevoCode maps to "brevo_code": Brevo verification code record.
	BrevoCode DomainsCreateResultDNSRecordsBrevoCode `json:"brevo_code"`
	// DKIMRecord maps to "dkim_record": DKIM authentication record.
	DKIMRecord DomainsCreateResultDNSRecordsBrevoCode `json:"dkim_record"`
	// DMARCRecord maps to "dmarc_record": DMARC policy record.
	DMARCRecord DomainsCreateResultDNSRecordsBrevoCode `json:"dmarc_record"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasDomainsCreateResultDNSRecords prevents recursion during JSON marshaling and unmarshaling.
type aliasDomainsCreateResultDNSRecords DomainsCreateResultDNSRecords

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *DomainsCreateResultDNSRecords) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasDomainsCreateResultDNSRecords
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = DomainsCreateResultDNSRecords(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v DomainsCreateResultDNSRecords) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasDomainsCreateResultDNSRecords(v), v.Extra)
}

// DomainsCreateResult defines the API response data: Create a new sender domain.
type DomainsCreateResult struct {
	// ID maps to "id": ID of the Domain created.
	ID int64 `json:"id"`
	// DomainName maps to "domain_name": Domain name.
	DomainName string `json:"domain_name"`
	// DomainProvider maps to "domain_provider": Detected domain provider.
	DomainProvider string `json:"domain_provider,omitzero"`
	// Message maps to "message": Success message with next steps.
	Message string `json:"message"`
	// DNSRecords maps to "dns_records": DNS records required for domain authentication.
	DNSRecords *DomainsCreateResultDNSRecords `json:"dns_records,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasDomainsCreateResult prevents recursion during JSON marshaling and unmarshaling.
type aliasDomainsCreateResult DomainsCreateResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *DomainsCreateResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasDomainsCreateResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = DomainsCreateResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v DomainsCreateResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasDomainsCreateResult(v), v.Extra)
}

// DomainsGetResult defines the API response data: Get a sender domain configuration.
type DomainsGetResult struct {
	// Domain maps to "domain": Domain name.
	Domain string `json:"domain"`
	// Verified maps to "verified": Status of domain verification (true=verified, false=non verified)
	Verified bool `json:"verified"`
	// Authenticated maps to "authenticated": Status of domain authentication (true=authenticated, false=non authenticated)
	Authenticated bool `json:"authenticated"`
	// DNSRecords maps to "dns_records": DNS records configuration and status.
	DNSRecords DomainsCreateResultDNSRecords `json:"dns_records"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasDomainsGetResult prevents recursion during JSON marshaling and unmarshaling.
type aliasDomainsGetResult DomainsGetResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *DomainsGetResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasDomainsGetResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = DomainsGetResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v DomainsGetResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasDomainsGetResult(v), v.Extra)
}

// DomainsAuthenticateResult defines the API response data: Authenticate a sender domain.
type DomainsAuthenticateResult struct {
	// DomainName maps to "domain_name": Domain name that was authenticated.
	DomainName string `json:"domain_name"`
	// Message maps to "message": Success message confirming authentication.
	Message string `json:"message"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasDomainsAuthenticateResult prevents recursion during JSON marshaling and unmarshaling.
type aliasDomainsAuthenticateResult DomainsAuthenticateResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *DomainsAuthenticateResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasDomainsAuthenticateResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = DomainsAuthenticateResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v DomainsAuthenticateResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasDomainsAuthenticateResult(v), v.Extra)
}

// SendersListAllIPsResultIPsItem holds structured API response data with 4 typed fields.
type SendersListAllIPsResultIPsItem struct {
	// ID maps to "id": ID of the dedicated IP.
	ID int64 `json:"id"`
	// Active maps to "active": Status of the IP (true=active, false=inactive)
	Active bool `json:"active"`
	// Domain maps to "domain": Domain associated to the IP.
	Domain string `json:"domain"`
	// IP maps to "ip": Dedicated IP address.
	IP string `json:"ip"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasSendersListAllIPsResultIPsItem prevents recursion during JSON marshaling and unmarshaling.
type aliasSendersListAllIPsResultIPsItem SendersListAllIPsResultIPsItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *SendersListAllIPsResultIPsItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasSendersListAllIPsResultIPsItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = SendersListAllIPsResultIPsItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v SendersListAllIPsResultIPsItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasSendersListAllIPsResultIPsItem(v), v.Extra)
}

// SendersListAllIPsResult defines the API response data: Get all the dedicated IPs for your account.
type SendersListAllIPsResult struct {
	// IPs maps to "ips": Dedicated IP(s) available on your account.
	IPs []SendersListAllIPsResultIPsItem `json:"ips"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasSendersListAllIPsResult prevents recursion during JSON marshaling and unmarshaling.
type aliasSendersListAllIPsResult SendersListAllIPsResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *SendersListAllIPsResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasSendersListAllIPsResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = SendersListAllIPsResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v SendersListAllIPsResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasSendersListAllIPsResult(v), v.Extra)
}

// UpdateSenderParamsIPsItem holds structured request payload with 3 typed fields.
type UpdateSenderParamsIPsItem struct {
	// Domain maps to "domain": Domain of the IP.
	Domain string `json:"domain"`
	// IP maps to "ip": Dedicated IP available in your account.
	IP string `json:"ip"`
	// Weight maps to "weight": Weight to apply to the IP.
	Weight *int64 `json:"weight,omitzero"`
}

// UpdateSenderParams defines the request payload: Update a sender.
type UpdateSenderParams struct {
	// Email maps to "email": From Email to update the sender.
	Email string `json:"email,omitzero"`
	// IPs maps to "ips": **Only in case of dedicated IP**.
	IPs []UpdateSenderParamsIPsItem `json:"ips,omitzero"`
	// Name maps to "name": From Name to update the sender.
	Name string `json:"name,omitzero"`
}

// SendersListIPsResultIPsItem holds structured API response data with 4 typed fields.
type SendersListIPsResultIPsItem struct {
	// Domain maps to "domain": Domain associated to the IP.
	Domain string `json:"domain"`
	// ID maps to "id": ID of the dedicated IP.
	ID int64 `json:"id"`
	// IP maps to "ip": Dedicated IP address.
	IP string `json:"ip"`
	// Weight maps to "weight": Weight of the IP for this sender.
	Weight int64 `json:"weight"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasSendersListIPsResultIPsItem prevents recursion during JSON marshaling and unmarshaling.
type aliasSendersListIPsResultIPsItem SendersListIPsResultIPsItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *SendersListIPsResultIPsItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasSendersListIPsResultIPsItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = SendersListIPsResultIPsItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v SendersListIPsResultIPsItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasSendersListIPsResultIPsItem(v), v.Extra)
}

// SendersListIPsResult defines the API response data: Get all the dedicated IPs for a specific sender.
type SendersListIPsResult struct {
	// IPs maps to "ips": Dedicated IP(s) linked to a sender.
	IPs []SendersListIPsResultIPsItem `json:"ips"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasSendersListIPsResult prevents recursion during JSON marshaling and unmarshaling.
type aliasSendersListIPsResult SendersListIPsResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *SendersListIPsResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasSendersListIPsResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = SendersListIPsResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v SendersListIPsResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasSendersListIPsResult(v), v.Extra)
}

// SendersValidateOTPParams defines the request payload: Validate a sender using OTP.
type SendersValidateOTPParams struct {
	// OTP maps to "otp": 6 digit OTP received on email.
	OTP int64 `json:"otp"`
}

// WebhookAuth defines the shared API response data: Authentication details configured for the webhook.
type WebhookAuth struct {
	// Type maps to "type": Type of authentication (for example, bearer).
	Type string `json:"type,omitzero"`
	// Token maps to "token": Authentication token sent by Brevo.
	Token Secret `json:"token,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasWebhookAuth prevents recursion during JSON marshaling and unmarshaling.
type aliasWebhookAuth WebhookAuth

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *WebhookAuth) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasWebhookAuth
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = WebhookAuth(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v WebhookAuth) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasWebhookAuth(v), v.Extra)
}

// KeyValue holds shared API response data with 2 typed fields.
type KeyValue struct {
	// Key maps to "key": Header name.
	Key string `json:"key,omitzero"`
	// Value maps to "value": Header value.
	Value string `json:"value,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasKeyValue prevents recursion during JSON marshaling and unmarshaling.
type aliasKeyValue KeyValue

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *KeyValue) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasKeyValue
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = KeyValue(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v KeyValue) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasKeyValue(v), v.Extra)
}

// Webhook holds structured API response data with 11 typed fields.
type Webhook struct {
	// Auth maps to "auth": Authentication details configured for the webhook.
	Auth *WebhookAuth `json:"auth,omitzero"`
	// Batched maps to "batched": Batching configuration of the webhook, we send batched webhooks if its true.
	Batched bool `json:"batched,omitzero"`
	// CreatedAt maps to "createdAt": Creation UTC date-time of the webhook (YYYY-MM-DDTHH:mm:ss.SSSZ)
	CreatedAt string `json:"createdAt"`
	// Description maps to "description": Description of the webhook.
	Description string `json:"description"`
	// Events holds the "events" field value.
	Events []string `json:"events"`
	// Headers maps to "headers": Custom HTTP headers configured on the webhook.
	Headers []KeyValue `json:"headers,omitzero"`
	// ID maps to "id": ID of the webhook.
	ID int64 `json:"id"`
	// ModifiedAt maps to "modifiedAt": Last modification UTC date-time of the webhook (YYYY-MM-DDTHH:mm:ss.SSSZ)
	ModifiedAt string `json:"modifiedAt"`
	// Type maps to "type": Type of webhook (marketing, transactional, or inbound)
	Type string `json:"type"`
	// Domain maps to "domain": Inbound domain of the webhook, only returned for inbound type webhooks.
	Domain string `json:"domain,omitzero"`
	// URL maps to "url": URL of the webhook.
	URL string `json:"url"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasWebhook prevents recursion during JSON marshaling and unmarshaling.
type aliasWebhook Webhook

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *Webhook) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasWebhook
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = Webhook(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v Webhook) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasWebhook(v), v.Extra)
}

// WebhookList defines the API response data: Get all webhooks.
type WebhookList struct {
	// Webhooks holds the "webhooks" field value.
	Webhooks []Webhook `json:"webhooks"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasWebhookList prevents recursion during JSON marshaling and unmarshaling.
type aliasWebhookList WebhookList

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *WebhookList) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasWebhookList
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = WebhookList(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v WebhookList) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasWebhookList(v), v.Extra)
}

// WebhookAuthParams defines the shared request payload: Add authentication on webhook url.
type WebhookAuthParams struct {
	// Token maps to "token": Webhook authentication token.
	Token Secret `json:"token,omitzero"`
	// Type maps to "type": Type of authentication.
	Type string `json:"type,omitzero"`
}

// KeyValueParams holds shared request payload with 2 typed fields.
type KeyValueParams struct {
	// Key maps to "key": Header key name.
	Key string `json:"key,omitzero"`
	// Value maps to "value": Header value.
	Value string `json:"value,omitzero"`
}

// CreateWebhookParams defines the request payload: Create a webhook.
type CreateWebhookParams struct {
	// Auth maps to "auth": Add authentication on webhook url.
	Auth *WebhookAuthParams `json:"auth,omitzero"`
	// Batched maps to "batched": To send batched webhooks.
	Batched *bool `json:"batched,omitzero"`
	// Channel maps to "channel": Channel of the webhook.
	Channel string `json:"channel,omitzero"`
	// Description maps to "description": Description of the webhook.
	Description string `json:"description,omitzero"`
	// Domain maps to "domain": Inbound domain of webhook, required in case of event type `inbound`.
	Domain string `json:"domain,omitzero"`
	// Events maps to "events": Events triggering the webhook.
	Events []string `json:"events,omitzero"`
	// Headers maps to "headers": Custom headers to be send with webhooks.
	Headers []KeyValueParams `json:"headers,omitzero"`
	// Type maps to "type": Type of the webhook.
	Type string `json:"type,omitzero"`
	// URL maps to "url": URL of the webhook.
	URL string `json:"url"`
}

// WebhooksExportParams defines the request payload: Export webhook event history as CSV file.
type WebhooksExportParams struct {
	// Days maps to "days": Number of days in the past including today (positive integer).
	Days *int64 `json:"days,omitzero"`
	// Email maps to "email": Filter the history for a specific email.
	Email string `json:"email,omitzero"`
	// EndDate maps to "endDate": Mandatory if startDate is used.
	EndDate string `json:"endDate,omitzero"`
	// Event maps to "event": Filter the history for a specific event type.
	Event string `json:"event,omitzero"`
	// MessageID maps to "messageId": Filter the history for a specific message id.
	MessageID string `json:"messageId,omitzero"`
	// NotifyURL maps to "notifyURL": Webhook URL to receive CSV file link.
	NotifyURL string `json:"notifyURL,omitzero"`
	// Sort maps to "sort": Sorting order of records (asc or desc)
	Sort string `json:"sort,omitzero"`
	// StartDate maps to "startDate": Mandatory if endDate is used.
	StartDate string `json:"startDate,omitzero"`
	// Type maps to "type": Filter the history based on webhook type.
	Type string `json:"type,omitzero"`
	// WebhookID maps to "webhookId": Filter the history for a specific webhook id.
	WebhookID *int64 `json:"webhookId,omitzero"`
}

// ProcessIDResult defines the shared API response data: Export webhook event history as CSV file.
type ProcessIDResult struct {
	// ProcessID maps to "processId": Id of the process created.
	ProcessID int64 `json:"processId"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasProcessIDResult prevents recursion during JSON marshaling and unmarshaling.
type aliasProcessIDResult ProcessIDResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *ProcessIDResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasProcessIDResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = ProcessIDResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v ProcessIDResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasProcessIDResult(v), v.Extra)
}

// UpdateWebhookParams defines the request payload: Update a webhook.
type UpdateWebhookParams struct {
	// Auth maps to "auth": Add authentication on webhook url.
	Auth *WebhookAuthParams `json:"auth,omitzero"`
	// Batched maps to "batched": To send batched webhooks.
	Batched *bool `json:"batched,omitzero"`
	// Description maps to "description": Description of the webhook.
	Description string `json:"description,omitzero"`
	// Domain maps to "domain": Inbound domain of webhook, used in case of event type `inbound`.
	Domain string `json:"domain,omitzero"`
	// Events maps to "events": - Events triggering the webhook.
	Events []string `json:"events,omitzero"`
	// Headers maps to "headers": Custom headers to be send with webhooks.
	Headers []KeyValueParams `json:"headers,omitzero"`
	// URL maps to "url": URL of the webhook.
	URL string `json:"url,omitzero"`
}

// FeedListResultFeedItemHeaderItem holds structured API response data with 2 typed fields.
type FeedListResultFeedItemHeaderItem struct {
	// Name maps to "name": Header name.
	Name string `json:"name"`
	// Value maps to "value": Header value.
	Value string `json:"value"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasFeedListResultFeedItemHeaderItem prevents recursion during JSON marshaling and unmarshaling.
type aliasFeedListResultFeedItemHeaderItem FeedListResultFeedItemHeaderItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *FeedListResultFeedItemHeaderItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasFeedListResultFeedItemHeaderItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = FeedListResultFeedItemHeaderItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v FeedListResultFeedItemHeaderItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasFeedListResultFeedItemHeaderItem(v), v.Extra)
}

// FeedListResultFeedItem holds structured API response data with 12 typed fields.
type FeedListResultFeedItem struct {
	// ID maps to "id": Unique identifier of the feed.
	ID string `json:"id"`
	// Name maps to "name": Name of the feed.
	Name string `json:"name"`
	// URL maps to "url": URL of the external data source.
	URL string `json:"url"`
	// AuthType maps to "authType": Authentication type for accessing the feed.
	AuthType string `json:"authType"`
	// Username maps to "username": Username for basic authentication.
	Username string `json:"username,omitzero"`
	// Password maps to "password": Password for basic authentication.
	Password Secret `json:"password,omitzero"`
	// Token maps to "token": Token for token-based authentication.
	Token Secret `json:"token,omitzero"`
	// MaxRetries maps to "maxRetries": Maximum number of retry attempts for failed requests.
	MaxRetries int64 `json:"maxRetries"`
	// Cache maps to "cache": Whether to cache the feed response.
	Cache bool `json:"cache"`
	// Headers maps to "headers": Custom HTTP headers for the feed request.
	Headers []FeedListResultFeedItemHeaderItem `json:"headers,omitzero"`
	// CreatedAt maps to "createdAt": Feed creation timestamp.
	CreatedAt string `json:"createdAt"`
	// ModifiedAt maps to "modifiedAt": Feed last modification timestamp.
	ModifiedAt string `json:"modifiedAt"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasFeedListResultFeedItem prevents recursion during JSON marshaling and unmarshaling.
type aliasFeedListResultFeedItem FeedListResultFeedItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *FeedListResultFeedItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasFeedListResultFeedItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = FeedListResultFeedItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v FeedListResultFeedItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasFeedListResultFeedItem(v), v.Extra)
}

// FeedListResult defines the API response data: Get all external feeds.
type FeedListResult struct {
	// Count maps to "count": Total number of feeds.
	Count int64 `json:"count"`
	// Feeds maps to "feeds": List of external feeds.
	Feeds []FeedListResultFeedItem `json:"feeds"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasFeedListResult prevents recursion during JSON marshaling and unmarshaling.
type aliasFeedListResult FeedListResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *FeedListResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasFeedListResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = FeedListResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v FeedListResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasFeedListResult(v), v.Extra)
}

// CreateFeedParamsHeaderItem holds structured request payload with 2 typed fields.
type CreateFeedParamsHeaderItem struct {
	// Name maps to "name": Header name.
	Name string `json:"name"`
	// Value maps to "value": Header value.
	Value string `json:"value"`
}

// CreateFeedParams defines the request payload: Create external feed.
type CreateFeedParams struct {
	// Name maps to "name": Name of the feed.
	Name string `json:"name"`
	// URL maps to "url": URL of the external data source.
	URL string `json:"url"`
	// AuthType maps to "authType": Authentication type for accessing the feed.
	AuthType string `json:"authType,omitzero"`
	// Username maps to "username": Username for basic authentication (required if authType is 'basic')
	Username string `json:"username,omitzero"`
	// Password maps to "password": Password for basic authentication (required if authType is 'basic')
	Password Secret `json:"password,omitzero"`
	// Token maps to "token": Token for token-based authentication (required if authType is 'token')
	Token Secret `json:"token,omitzero"`
	// MaxRetries maps to "maxRetries": Maximum number of retry attempts for failed requests.
	MaxRetries *int64 `json:"maxRetries,omitzero"`
	// Cache maps to "cache": Whether to cache the feed response.
	Cache *bool `json:"cache,omitzero"`
	// Headers maps to "headers": Custom HTTP headers for the feed request.
	Headers []CreateFeedParamsHeaderItem `json:"headers,omitzero"`
}

// FeedGetResult defines the API response data: Get external feed details.
type FeedGetResult struct {
	// ID maps to "id": Unique identifier of the feed.
	ID string `json:"id"`
	// Name maps to "name": Name of the feed.
	Name string `json:"name"`
	// URL maps to "url": URL of the external data source.
	URL string `json:"url"`
	// AuthType maps to "authType": Authentication type for accessing the feed.
	AuthType string `json:"authType"`
	// Username maps to "username": Username for basic authentication.
	Username *string `json:"username,omitzero"`
	// Password maps to "password": Password for basic authentication.
	Password Secret `json:"password,omitzero"`
	// Token maps to "token": Token for token-based authentication.
	Token Secret `json:"token,omitzero"`
	// Headers maps to "headers": Custom HTTP headers for the feed request.
	Headers []FeedListResultFeedItemHeaderItem `json:"headers,omitzero"`
	// MaxRetries maps to "maxRetries": Maximum number of retry attempts for failed requests.
	MaxRetries int64 `json:"maxRetries"`
	// Cache maps to "cache": Whether to cache the feed response.
	Cache bool `json:"cache"`
	// CreatedAt maps to "createdAt": Feed creation timestamp.
	CreatedAt string `json:"createdAt"`
	// ModifiedAt maps to "modifiedAt": Feed last modification timestamp.
	ModifiedAt string `json:"modifiedAt"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasFeedGetResult prevents recursion during JSON marshaling and unmarshaling.
type aliasFeedGetResult FeedGetResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *FeedGetResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasFeedGetResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = FeedGetResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v FeedGetResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasFeedGetResult(v), v.Extra)
}

// UpdateFeedParamsHeaderItem holds structured request payload with 2 typed fields.
type UpdateFeedParamsHeaderItem struct {
	// Name maps to "name": Header name.
	Name string `json:"name"`
	// Value maps to "value": Header value.
	Value string `json:"value"`
}

// UpdateFeedParams defines the request payload: Update external feed.
type UpdateFeedParams struct {
	// Name maps to "name": Name of the feed.
	Name string `json:"name,omitzero"`
	// URL maps to "url": URL of the external data source.
	URL string `json:"url,omitzero"`
	// AuthType maps to "authType": Authentication type for accessing the feed.
	AuthType string `json:"authType,omitzero"`
	// Username maps to "username": Username for basic authentication.
	Username string `json:"username,omitzero"`
	// Password maps to "password": Password for basic authentication.
	Password Secret `json:"password,omitzero"`
	// Token maps to "token": Token for token-based authentication.
	Token Secret `json:"token,omitzero"`
	// Headers maps to "headers": Custom HTTP headers for the feed request.
	Headers []UpdateFeedParamsHeaderItem `json:"headers,omitzero"`
	// MaxRetries maps to "maxRetries": Maximum number of retry attempts for failed requests.
	MaxRetries *int64 `json:"maxRetries,omitzero"`
	// Cache maps to "cache": Whether to cache the feed response.
	Cache *bool `json:"cache,omitzero"`
}

// CustomObjectAssocIdentifiers defines the request payload: Identifiers for the associated object record.
type CustomObjectAssocIdentifiers struct {
	// ExtID maps to "ext_id": External ID of the associated record in your system.
	ExtID string `json:"ext_id,omitzero"`
	// ID maps to "id": Internal ID of the associated object record generated by Brevo.
	ID *int64 `json:"id,omitzero"`
}

// CustomObjectUpsertBatchItemRecordItem holds structured request payload with 1 typed fields.
type CustomObjectUpsertBatchItemRecordItem struct {
	// Identifiers maps to "identifiers": Identifiers for the associated object record.
	Identifiers *CustomObjectAssocIdentifiers `json:"identifiers,omitzero"`
}

// CustomObjectUpsertBatchItemAssociationItem holds structured request payload with 3 typed fields.
type CustomObjectUpsertBatchItemAssociationItem struct {
	// ObjectType maps to "object_type": Type of the associated object.
	ObjectType string `json:"object_type"`
	// Action maps to "action": Action to perform on the association.
	Action string `json:"action,omitzero"`
	// Records holds the "records" field value.
	Records []CustomObjectUpsertBatchItemRecordItem `json:"records"`
}

// CustomObjectUpsertBatchRecordItemIdentifiers defines the request payload: Identifiers for the object record.
type CustomObjectUpsertBatchRecordItemIdentifiers struct {
	// ExtID maps to "ext_id": ext_id is ID of record in the external system that client wants to store in the object system.
	ExtID string `json:"ext_id,omitzero"`
	// ID maps to "id": Internal ID of the object record generated by Brevo.
	ID *int64 `json:"id,omitzero"`
}

// CustomObjectUpsertBatchParamsRecordItem holds structured request payload with 3 typed fields.
type CustomObjectUpsertBatchParamsRecordItem struct {
	// Associations maps to "associations": List of associations for the object record.
	Associations []CustomObjectUpsertBatchItemAssociationItem `json:"associations,omitzero"`
	// Attributes maps to "attributes": Key-value pairs of attribute data for the object record.
	Attributes map[string]any `json:"attributes,omitzero"`
	// Identifiers maps to "identifiers": Identifiers for the object record.
	Identifiers *CustomObjectUpsertBatchRecordItemIdentifiers `json:"identifiers,omitzero"`
}

// CustomObjectUpsertBatchParams defines the request payload: Create/Update object records in bulk.
type CustomObjectUpsertBatchParams struct {
	// Records maps to "records": List of object records to be upsert.
	Records []CustomObjectUpsertBatchParamsRecordItem `json:"records"`
}

// CustomObjectUpsertBatchResult defines the API response data: Create/Update object records in bulk.
type CustomObjectUpsertBatchResult struct {
	// Message holds the "message" field value.
	Message string `json:"message,omitzero"`
	// ProcessID maps to "processId": Unique Id for the batch process used to track the status of the batch.
	ProcessID int64 `json:"processId,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasCustomObjectUpsertBatchResult prevents recursion during JSON marshaling and unmarshaling.
type aliasCustomObjectUpsertBatchResult CustomObjectUpsertBatchResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *CustomObjectUpsertBatchResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasCustomObjectUpsertBatchResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = CustomObjectUpsertBatchResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v CustomObjectUpsertBatchResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasCustomObjectUpsertBatchResult(v), v.Extra)
}

// CustomObjectListRecordsItemRecordItem holds structured API response data with 1 typed fields.
type CustomObjectListRecordsItemRecordItem struct {
	// Identifiers maps to "identifiers": Identifiers attached with the associated object record.
	Identifiers *IDResult `json:"identifiers,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasCustomObjectListRecordsItemRecordItem prevents recursion during JSON marshaling and unmarshaling.
type aliasCustomObjectListRecordsItemRecordItem CustomObjectListRecordsItemRecordItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *CustomObjectListRecordsItemRecordItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasCustomObjectListRecordsItemRecordItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = CustomObjectListRecordsItemRecordItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v CustomObjectListRecordsItemRecordItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasCustomObjectListRecordsItemRecordItem(v), v.Extra)
}

// CustomObjectListRecordsItemAssociationItem holds structured API response data with 2 typed fields.
type CustomObjectListRecordsItemAssociationItem struct {
	// ObjectType maps to "object_type": Type of the associated object.
	ObjectType string `json:"object_type,omitzero"`
	// Records holds the "records" field value.
	Records []CustomObjectListRecordsItemRecordItem `json:"records,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasCustomObjectListRecordsItemAssociationItem prevents recursion during JSON marshaling and unmarshaling.
type aliasCustomObjectListRecordsItemAssociationItem CustomObjectListRecordsItemAssociationItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *CustomObjectListRecordsItemAssociationItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasCustomObjectListRecordsItemAssociationItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = CustomObjectListRecordsItemAssociationItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v CustomObjectListRecordsItemAssociationItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasCustomObjectListRecordsItemAssociationItem(v), v.Extra)
}

// CustomObjectListRecordsRecordItemIdentifiers defines the API response data: Identifiers for the object record.
type CustomObjectListRecordsRecordItemIdentifiers struct {
	// ExtID maps to "ext_id": External ID of the record in your system.
	ExtID string `json:"ext_id,omitzero"`
	// ID maps to "id": Internal ID of the object record generated by Brevo.
	ID int64 `json:"id,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasCustomObjectListRecordsRecordItemIdentifiers prevents recursion during JSON marshaling and unmarshaling.
type aliasCustomObjectListRecordsRecordItemIdentifiers CustomObjectListRecordsRecordItemIdentifiers

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *CustomObjectListRecordsRecordItemIdentifiers) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasCustomObjectListRecordsRecordItemIdentifiers
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = CustomObjectListRecordsRecordItemIdentifiers(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v CustomObjectListRecordsRecordItemIdentifiers) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasCustomObjectListRecordsRecordItemIdentifiers(v), v.Extra)
}

// CustomObjectListRecordsResultRecordItem holds structured API response data with 5 typed fields.
type CustomObjectListRecordsResultRecordItem struct {
	// Associations maps to "associations": List of associations for the object record.
	Associations []CustomObjectListRecordsItemAssociationItem `json:"associations,omitzero"`
	// Attributes maps to "attributes": Key-value pairs of attribute data for the object record.
	Attributes map[string]any `json:"attributes,omitzero"`
	// CreatedAt maps to "createdAt": Timestamp when the object record was created.
	CreatedAt string `json:"createdAt,omitzero"`
	// Identifiers maps to "identifiers": Identifiers for the object record.
	Identifiers *CustomObjectListRecordsRecordItemIdentifiers `json:"identifiers,omitzero"`
	// UpdatedAt maps to "updatedAt": Timestamp when the object record was last updated.
	UpdatedAt string `json:"updatedAt,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasCustomObjectListRecordsResultRecordItem prevents recursion during JSON marshaling and unmarshaling.
type aliasCustomObjectListRecordsResultRecordItem CustomObjectListRecordsResultRecordItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *CustomObjectListRecordsResultRecordItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasCustomObjectListRecordsResultRecordItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = CustomObjectListRecordsResultRecordItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v CustomObjectListRecordsResultRecordItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasCustomObjectListRecordsResultRecordItem(v), v.Extra)
}

// CustomObjectListRecordsResult defines the API response data: Get the list of object records and total records count for an object.
type CustomObjectListRecordsResult struct {
	// Count maps to "count": Total number of object records for an object type.
	Count int64 `json:"count,omitzero"`
	// Records holds the "records" field value.
	Records []CustomObjectListRecordsResultRecordItem `json:"records,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasCustomObjectListRecordsResult prevents recursion during JSON marshaling and unmarshaling.
type aliasCustomObjectListRecordsResult CustomObjectListRecordsResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *CustomObjectListRecordsResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasCustomObjectListRecordsResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = CustomObjectListRecordsResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v CustomObjectListRecordsResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasCustomObjectListRecordsResult(v), v.Extra)
}

// CustomObjectDeleteBatchParamsIdentifiers defines the request payload: Either `ids` or `ext_ids` must be provided, but not both in the same request.
type CustomObjectDeleteBatchParamsIdentifiers struct {
	// IDs maps to "ids": List of object record IDs.
	IDs []int64 `json:"ids,omitzero"`
	// ExtIDs maps to "ext_ids": List of external record identifiers.
	ExtIDs []string `json:"ext_ids,omitzero"`
}

// CustomObjectDeleteBatchParams defines the request payload: Delete multiple object records (up to 1000) asynchronously.
type CustomObjectDeleteBatchParams struct {
	// Identifiers maps to "identifiers": Either `ids` or `ext_ids` must be provided, but not both in the same request.
	Identifiers *CustomObjectDeleteBatchParamsIdentifiers `json:"identifiers,omitzero"`
}

// CustomObjectListAssociatedResultItemSource defines the API response data: The source record this associated record belongs to.
type CustomObjectListAssociatedResultItemSource struct {
	// ID maps to "id": Internal Brevo ID of the source record.
	ID int64 `json:"id,omitzero"`
	// Identifier maps to "identifier": The value of `identifier` that names the source record, exactly as it was sent.
	Identifier string `json:"identifier,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasCustomObjectListAssociatedResultItemSource prevents recursion during JSON marshaling and unmarshaling.
type aliasCustomObjectListAssociatedResultItemSource CustomObjectListAssociatedResultItemSource

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *CustomObjectListAssociatedResultItemSource) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasCustomObjectListAssociatedResultItemSource
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = CustomObjectListAssociatedResultItemSource(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v CustomObjectListAssociatedResultItemSource) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasCustomObjectListAssociatedResultItemSource(v), v.Extra)
}

// CustomObjectListAssociatedResultItemObject defines the API response data: The associated record.
type CustomObjectListAssociatedResultItemObject struct {
	// Attributes maps to "attributes": Key-value pairs of attribute data for the associated record.
	Attributes map[string]any `json:"attributes,omitzero"`
	// CreatedAt maps to "created_at": Timestamp when the associated record was created.
	CreatedAt string `json:"created_at,omitzero"`
	// ExtID maps to "ext_id": External ID of the associated record in your system.
	ExtID string `json:"ext_id,omitzero"`
	// ID maps to "id": Internal ID of the associated record generated by Brevo.
	ID int64 `json:"id,omitzero"`
	// UpdatedAt maps to "updated_at": Timestamp when the associated record was last updated.
	UpdatedAt string `json:"updated_at,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasCustomObjectListAssociatedResultItemObject prevents recursion during JSON marshaling and unmarshaling.
type aliasCustomObjectListAssociatedResultItemObject CustomObjectListAssociatedResultItemObject

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *CustomObjectListAssociatedResultItemObject) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasCustomObjectListAssociatedResultItemObject
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = CustomObjectListAssociatedResultItemObject(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v CustomObjectListAssociatedResultItemObject) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasCustomObjectListAssociatedResultItemObject(v), v.Extra)
}

// CustomObjectListAssociatedRecordsResultItem holds structured API response data with 3 typed fields.
type CustomObjectListAssociatedRecordsResultItem struct {
	// Source maps to "source": The source record this associated record belongs to.
	Source *CustomObjectListAssociatedResultItemSource `json:"source,omitzero"`
	// Object maps to "object": The associated record.
	Object *CustomObjectListAssociatedResultItemObject `json:"object,omitzero"`
	// Type maps to "type": Object type of the associated record.
	Type string `json:"type,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasCustomObjectListAssociatedRecordsResultItem prevents recursion during JSON marshaling and unmarshaling.
type aliasCustomObjectListAssociatedRecordsResultItem CustomObjectListAssociatedRecordsResultItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *CustomObjectListAssociatedRecordsResultItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasCustomObjectListAssociatedRecordsResultItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = CustomObjectListAssociatedRecordsResultItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v CustomObjectListAssociatedRecordsResultItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasCustomObjectListAssociatedRecordsResultItem(v), v.Extra)
}

// CustomObjectListAssociatedResultErrorItem holds structured API response data with 3 typed fields.
type CustomObjectListAssociatedResultErrorItem struct {
	// Identifier maps to "identifier": The value of `identifier` as it was sent.
	Identifier string `json:"identifier,omitzero"`
	// Code maps to "code": `not_found`: no record of `object_type` matches the identifier.
	Code string `json:"code,omitzero"`
	// Message maps to "message": Human-readable explanation of the error.
	Message string `json:"message,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasCustomObjectListAssociatedResultErrorItem prevents recursion during JSON marshaling and unmarshaling.
type aliasCustomObjectListAssociatedResultErrorItem CustomObjectListAssociatedResultErrorItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *CustomObjectListAssociatedResultErrorItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasCustomObjectListAssociatedResultErrorItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = CustomObjectListAssociatedResultErrorItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v CustomObjectListAssociatedResultErrorItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasCustomObjectListAssociatedResultErrorItem(v), v.Extra)
}

// CustomObjectListAssociatedRecordsResult defines the API response data: Get the records associated with an object record.
type CustomObjectListAssociatedRecordsResult struct {
	// HasMore maps to "has_more": `true` when at least one more associated record exists after this page.
	HasMore bool `json:"has_more,omitzero"`
	// Items maps to "items": Associated records for this page, up to 20 per page (up to `limit` with `identifier_type`).
	Items []CustomObjectListAssociatedRecordsResultItem `json:"items,omitzero"`
	// Offset maps to "offset": The offset that was requested.
	Offset int64 `json:"offset,omitzero"`
	// Errors maps to "errors": Only returned with `identifier_type`, and then always present: the identifiers that return no records, in request order.
	Errors []CustomObjectListAssociatedResultErrorItem `json:"errors,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasCustomObjectListAssociatedRecordsResult prevents recursion during JSON marshaling and unmarshaling.
type aliasCustomObjectListAssociatedRecordsResult CustomObjectListAssociatedRecordsResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *CustomObjectListAssociatedRecordsResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasCustomObjectListAssociatedRecordsResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = CustomObjectListAssociatedRecordsResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v CustomObjectListAssociatedRecordsResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasCustomObjectListAssociatedRecordsResult(v), v.Extra)
}

// ConsentGroupItem defines the API response data: A contact's membership status in a single consent group.
type ConsentGroupItem struct {
	// ID maps to "id": ID of the consent group.
	ID int64 `json:"id"`
	// Status maps to "status": The contact's subscription status within this consent group.
	Status string `json:"status"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasConsentGroupItem prevents recursion during JSON marshaling and unmarshaling.
type aliasConsentGroupItem ConsentGroupItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *ConsentGroupItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasConsentGroupItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = ConsentGroupItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v ConsentGroupItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasConsentGroupItem(v), v.Extra)
}

// ContactListContactItem holds structured API response data with 11 typed fields.
type ContactListContactItem struct {
	// Attributes maps to "attributes": Set of attributes of the contact.
	Attributes map[string]any `json:"attributes"`
	// CreatedAt maps to "createdAt": Creation UTC date-time of the contact (YYYY-MM-DDTHH:mm:ss.SSSZ)
	CreatedAt string `json:"createdAt"`
	// Email maps to "email": Email address of the contact for which you requested the details.
	Email string `json:"email,omitzero"`
	// EmailBlacklisted maps to "emailBlacklisted": Blacklist status for email campaigns (true=blacklisted, false=not blacklisted)
	EmailBlacklisted bool `json:"emailBlacklisted"`
	// ID maps to "id": ID of the contact for which you requested the details.
	ID int64 `json:"id"`
	// ListIDs holds the "listIds" field value.
	ListIDs []int64 `json:"listIds"`
	// ListUnsubscribed holds the "listUnsubscribed" field value.
	ListUnsubscribed []int64 `json:"listUnsubscribed,omitzero"`
	// ModifiedAt maps to "modifiedAt": Last modification UTC date-time of the contact (YYYY-MM-DDTHH:mm:ss.SSSZ)
	ModifiedAt string `json:"modifiedAt"`
	// SMSBlacklisted maps to "smsBlacklisted": Blacklist status for SMS campaigns (true=blacklisted, false=not blacklisted)
	SMSBlacklisted bool `json:"smsBlacklisted"`
	// WhatsAppBlacklisted maps to "whatsappBlacklisted": Blacklist status for WhatsApp campaigns (true=blacklisted, false=not blacklisted)
	WhatsAppBlacklisted bool `json:"whatsappBlacklisted"`
	// ConsentGroups maps to "consentGroups": Consent groups the contact belongs to, with their subscription status.
	ConsentGroups []ConsentGroupItem `json:"consentGroups,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasContactListContactItem prevents recursion during JSON marshaling and unmarshaling.
type aliasContactListContactItem ContactListContactItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *ContactListContactItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasContactListContactItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = ContactListContactItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v ContactListContactItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasContactListContactItem(v), v.Extra)
}

// ContactList defines the API response data: Get all the contacts.
type ContactList struct {
	// Contacts holds the "contacts" field value.
	Contacts []ContactListContactItem `json:"contacts"`
	// Count maps to "count": Number of contacts.
	Count int64 `json:"count"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasContactList prevents recursion during JSON marshaling and unmarshaling.
type aliasContactList ContactList

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *ContactList) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasContactList
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = ContactList(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v ContactList) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasContactList(v), v.Extra)
}

// CreateContactParams defines the request payload: Create a contact.
type CreateContactParams struct {
	// Attributes maps to "attributes": Pass the set of attributes and their values.
	Attributes map[string]json.RawMessage `json:"attributes,omitzero"`
	// Email maps to "email": Email address of the user.
	Email string `json:"email,omitzero"`
	// EmailBlacklisted maps to "emailBlacklisted": Set this field to blacklist the contact for emails (emailBlacklisted = true)
	EmailBlacklisted *bool `json:"emailBlacklisted,omitzero"`
	// ExtID maps to "ext_id": Pass your own Id to create a contact.
	ExtID string `json:"ext_id,omitzero"`
	// ListIDs maps to "listIds": Ids of the lists to add the contact to.
	ListIDs []int64 `json:"listIds,omitzero"`
	// SMSBlacklisted maps to "smsBlacklisted": Set this field to blacklist the contact for SMS (smsBlacklisted = true)
	SMSBlacklisted *bool `json:"smsBlacklisted,omitzero"`
	// SMTPBlacklistSender maps to "smtpBlacklistSender": transactional email forbidden sender for contact.
	SMTPBlacklistSender []string `json:"smtpBlacklistSender,omitzero"`
	// UpdateEnabled maps to "updateEnabled": Facilitate to update the existing contact in the same request (updateEnabled = true)
	UpdateEnabled *bool `json:"updateEnabled,omitzero"`
	// ForceMerge maps to "forceMerge": When true, if the contact being created shares an identifier (email, SMS, ext_id, whatsapp, landline) with an existing contact, the two contacts are force-merged.
	ForceMerge *bool `json:"forceMerge,omitzero"`
	// GetID maps to "getId": When true, the response returns the `id` of the surviving contact after merge.
	GetID *bool `json:"getId,omitzero"`
}

// ContactsListAttributesItemEnumerationItem holds structured API response data with 3 typed fields.
type ContactsListAttributesItemEnumerationItem struct {
	// Label maps to "label": Label of the "category" type attribute.
	Label string `json:"label"`
	// Value maps to "value": Numeric ID of the "category" type attribute value.
	Value int64 `json:"value"`
	// ValueStr maps to "valueStr": String representation of the "category" type attribute value.
	ValueStr string `json:"valueStr"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasContactsListAttributesItemEnumerationItem prevents recursion during JSON marshaling and unmarshaling.
type aliasContactsListAttributesItemEnumerationItem ContactsListAttributesItemEnumerationItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *ContactsListAttributesItemEnumerationItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasContactsListAttributesItemEnumerationItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = ContactsListAttributesItemEnumerationItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v ContactsListAttributesItemEnumerationItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasContactsListAttributesItemEnumerationItem(v), v.Extra)
}

// ContactsListAttributesResultAttributeItem holds structured API response data with 6 typed fields.
type ContactsListAttributesResultAttributeItem struct {
	// CalculatedValue maps to "calculatedValue": Calculated value formula.
	CalculatedValue string `json:"calculatedValue,omitzero"`
	// Category maps to "category": Category of the attribute.
	Category string `json:"category"`
	// Enumeration maps to "enumeration": Parameter only available for "category" type attributes.
	Enumeration []ContactsListAttributesItemEnumerationItem `json:"enumeration,omitzero"`
	// MultiCategoryOptions maps to "multiCategoryOptions": Parameter only available for "multiple-choice" type attributes.
	MultiCategoryOptions []string `json:"multiCategoryOptions,omitzero"`
	// Name maps to "name": Name of the attribute.
	Name string `json:"name"`
	// Type maps to "type": Type of the attribute.
	Type string `json:"type,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasContactsListAttributesResultAttributeItem prevents recursion during JSON marshaling and unmarshaling.
type aliasContactsListAttributesResultAttributeItem ContactsListAttributesResultAttributeItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *ContactsListAttributesResultAttributeItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasContactsListAttributesResultAttributeItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = ContactsListAttributesResultAttributeItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v ContactsListAttributesResultAttributeItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasContactsListAttributesResultAttributeItem(v), v.Extra)
}

// ContactsListAttributesResult defines the API response data: List all attributes.
type ContactsListAttributesResult struct {
	// Attributes maps to "attributes": Listing of available contact attributes in your account.
	Attributes []ContactsListAttributesResultAttributeItem `json:"attributes"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasContactsListAttributesResult prevents recursion during JSON marshaling and unmarshaling.
type aliasContactsListAttributesResult ContactsListAttributesResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *ContactsListAttributesResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasContactsListAttributesResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = ContactsListAttributesResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v ContactsListAttributesResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasContactsListAttributesResult(v), v.Extra)
}

// ContactsCreateAttributeParamsEnumerationItem holds structured request payload with 2 typed fields.
type ContactsCreateAttributeParamsEnumerationItem struct {
	// Label maps to "label": Label of the value.
	Label string `json:"label"`
	// Value maps to "value": Id of the value.
	Value int64 `json:"value"`
}

// ContactsCreateAttributeParams defines the request payload: Create contact attribute.
type ContactsCreateAttributeParams struct {
	// Enumeration maps to "enumeration": List of values and labels that the attribute can take.
	Enumeration []ContactsCreateAttributeParamsEnumerationItem `json:"enumeration,omitzero"`
	// IsRecurring maps to "isRecurring": Type of the attribute.
	IsRecurring *bool `json:"isRecurring,omitzero"`
	// MultiCategoryOptions maps to "multiCategoryOptions": List of options you want to add for multiple-choice attribute.
	MultiCategoryOptions []string `json:"multiCategoryOptions,omitzero"`
	// Type maps to "type": Type of the attribute.
	Type string `json:"type,omitzero"`
	// Value maps to "value": Value of the attribute.
	Value string `json:"value,omitzero"`
}

// ContactsUpdateAttributeParamsEnumerationItem holds structured request payload with 2 typed fields.
type ContactsUpdateAttributeParamsEnumerationItem struct {
	// Label maps to "label": Label of the value.
	Label string `json:"label"`
	// Value maps to "value": Id of the value.
	Value int64 `json:"value"`
}

// ContactsUpdateAttributeParams defines the request payload: Update contact attribute.
type ContactsUpdateAttributeParams struct {
	// Enumeration maps to "enumeration": List of the values and labels that the attribute can take.
	Enumeration []ContactsUpdateAttributeParamsEnumerationItem `json:"enumeration,omitzero"`
	// MultiCategoryOptions maps to "multiCategoryOptions": Use this option to add multiple-choice attributes options only if the attribute's category is "normal".
	MultiCategoryOptions []string `json:"multiCategoryOptions,omitzero"`
	// Value maps to "value": Value of the attribute to update.
	Value string `json:"value,omitzero"`
}

// BatchUpdateContactsParamsContactItem holds structured request payload with 10 typed fields.
type BatchUpdateContactsParamsContactItem struct {
	// Attributes maps to "attributes": Pass the set of attributes to be updated.
	Attributes map[string]any `json:"attributes,omitzero"`
	// Email maps to "email": Email address of the user to be updated (For each operation only pass one of the supported contact identifiers.
	Email string `json:"email,omitzero"`
	// EmailBlacklisted maps to "emailBlacklisted": Set/unset this field to blacklist/allow the contact for emails (emailBlacklisted = true)
	EmailBlacklisted *bool `json:"emailBlacklisted,omitzero"`
	// ExtID maps to "ext_id": Pass your own Id to update ext_id of a contact.
	ExtID string `json:"ext_id,omitzero"`
	// ID maps to "id": id of the user to be updated (For each operation only pass one of the supported contact identifiers.
	ID *int64 `json:"id,omitzero"`
	// ListIDs maps to "listIds": Ids of the lists to add the contact to.
	ListIDs []int64 `json:"listIds,omitzero"`
	// SMS maps to "sms": SMS of the user to be updated (For each operation only pass one of the supported contact identifiers.
	SMS string `json:"sms,omitzero"`
	// SMSBlacklisted maps to "smsBlacklisted": Set/unset this field to blacklist/allow the contact for SMS (smsBlacklisted = true)
	SMSBlacklisted *bool `json:"smsBlacklisted,omitzero"`
	// SMTPBlacklistSender maps to "smtpBlacklistSender": transactional email forbidden sender for contact.
	SMTPBlacklistSender []string `json:"smtpBlacklistSender,omitzero"`
	// UnlinkListIDs maps to "unlinkListIds": Ids of the lists to remove the contact from.
	UnlinkListIDs []int64 `json:"unlinkListIds,omitzero"`
}

// BatchUpdateContactsParams defines the request payload: Update multiple contacts.
type BatchUpdateContactsParams struct {
	// Contacts maps to "contacts": List of contacts to be updated.
	Contacts []BatchUpdateContactsParamsContactItem `json:"contacts,omitzero"`
}

// CreateDOIContactParams defines the request payload: Create Contact via DOI (Double-Opt-In) Flow.
type CreateDOIContactParams struct {
	// Attributes maps to "attributes": Pass the set of attributes and their values.
	Attributes map[string]json.RawMessage `json:"attributes,omitzero"`
	// ContactPixelTrackingConsent maps to "contactPixelTrackingConsent": Consent of the DOI recipient for open (pixel) and click tracking in the double opt-in confirmation email, resolved by the sender at send time.
	ContactPixelTrackingConsent *bool `json:"contactPixelTrackingConsent,omitzero"`
	// Email maps to "email": Email address where the confirmation email will be sent.
	Email string `json:"email"`
	// ExcludeListIDs maps to "excludeListIds": Lists under user account where contact should not be added.
	ExcludeListIDs []int64 `json:"excludeListIds,omitzero"`
	// IncludeListIDs maps to "includeListIds": Lists under user account where contact should be added.
	IncludeListIDs []int64 `json:"includeListIds"`
	// RedirectionURL maps to "redirectionUrl": URL of the web page that user will be redirected to after clicking on the double opt in URL.
	RedirectionURL string `json:"redirectionUrl"`
	// TemplateID maps to "templateId": Id of the Double opt-in (DOI) template.
	TemplateID int64 `json:"templateId"`
}

// ExportContactsParamsCustomContactFilter defines the request payload: Set the filter for the contacts to be exported.
type ExportContactsParamsCustomContactFilter struct {
	// ActionForContacts maps to "actionForContacts": ActionForContacts holds the "actionForContacts" field value.
	ActionForContacts string `json:"actionForContacts,omitzero"`
	// ActionForEmailCampaigns maps to "actionForEmailCampaigns": **Mandatory if neither actionForContacts nor actionForSmsCampaigns is passed.** This will export the contacts on the basis of provided action applied on email campaigns.
	ActionForEmailCampaigns string `json:"actionForEmailCampaigns,omitzero"`
	// ActionForSMSCampaigns maps to "actionForSmsCampaigns": **Mandatory if neither actionForContacts nor actionForEmailCampaigns is passed.** This will export the contacts on the basis of provided action applied on sms campaigns.
	ActionForSMSCampaigns string `json:"actionForSmsCampaigns,omitzero"`
	// CreatedSince maps to "createdSince": Considered only if **actionForContacts** is passed, ignored otherwise.
	CreatedSince string `json:"createdSince,omitzero"`
	// EmailCampaignID maps to "emailCampaignId": Considered only if **actionForEmailCampaigns** is passed, ignored otherwise.
	EmailCampaignID *int64 `json:"emailCampaignId,omitzero"`
	// ListID maps to "listId": ID of the list.
	ListID *int64 `json:"listId,omitzero"`
	// ModifiedSince maps to "modifiedSince": Considered only if **actionForContacts** is passed, ignored otherwise.
	ModifiedSince string `json:"modifiedSince,omitzero"`
	// SegmentID maps to "segmentId": ID of the segment.
	SegmentID *int64 `json:"segmentId,omitzero"`
	// SMSCampaignID maps to "smsCampaignId": Considered only if **actionForSmsCampaigns** is passed, ignored otherwise.
	SMSCampaignID *int64 `json:"smsCampaignId,omitzero"`
}

// ExportContactsParams defines the request payload: Export contacts.
type ExportContactsParams struct {
	// CustomContactFilter maps to "customContactFilter": Set the filter for the contacts to be exported.
	CustomContactFilter ExportContactsParamsCustomContactFilter `json:"customContactFilter"`
	// DisableNotification maps to "disableNotification": To avoid generating the email notification upon contact export, pass **true**.
	DisableNotification *bool `json:"disableNotification,omitzero"`
	// ExportAttributes maps to "exportAttributes": List of all the attributes that you want to export.
	ExportAttributes []string `json:"exportAttributes,omitzero"`
	// ExportMandatoryAttributes maps to "exportMandatoryAttributes": To export mandatory attributes like EMAIL, ADDED_TIME, MODIFIED_TIME.
	ExportMandatoryAttributes *bool `json:"exportMandatoryAttributes,omitzero"`
	// ExportMetadata maps to "exportMetadata": Export metadata of contacts such as _listIds, ADDED_TIME, MODIFIED_TIME.
	ExportMetadata []string `json:"exportMetadata,omitzero"`
	// ExportDateInUtc maps to "exportDateInUTC": Specifies whether the date fields createdAt, modifiedAt in the exported data should be returned in UTC format.
	ExportDateInUtc *bool `json:"exportDateInUTC,omitzero"`
	// ExportSubscriptionStatus maps to "exportSubscriptionStatus": Export subscription status of contacts for email & sms marketing.
	ExportSubscriptionStatus []string `json:"exportSubscriptionStatus,omitzero"`
	// NotifyURL maps to "notifyUrl": Webhook that will be called once the export process is finished.
	NotifyURL string `json:"notifyUrl,omitzero"`
}

// FolderItem holds structured API response data with 5 typed fields.
type FolderItem struct {
	// ID maps to "id": ID of the folder.
	ID int64 `json:"id"`
	// Name maps to "name": Name of the folder.
	Name string `json:"name"`
	// TotalBlacklisted maps to "totalBlacklisted": Number of blacklisted contacts in the folder.
	TotalBlacklisted int64 `json:"totalBlacklisted"`
	// TotalSubscribers maps to "totalSubscribers": Number of contacts in the folder.
	TotalSubscribers int64 `json:"totalSubscribers"`
	// UniqueSubscribers maps to "uniqueSubscribers": Number of unique contacts in the folder.
	UniqueSubscribers int64 `json:"uniqueSubscribers"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasFolderItem prevents recursion during JSON marshaling and unmarshaling.
type aliasFolderItem FolderItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *FolderItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasFolderItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = FolderItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v FolderItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasFolderItem(v), v.Extra)
}

// ContactsListFoldersResult defines the API response data: Get all folders.
type ContactsListFoldersResult struct {
	// Count maps to "count": Number of folders available in your account.
	Count int64 `json:"count,omitzero"`
	// Folders holds the "folders" field value.
	Folders []FolderItem `json:"folders,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasContactsListFoldersResult prevents recursion during JSON marshaling and unmarshaling.
type aliasContactsListFoldersResult ContactsListFoldersResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *ContactsListFoldersResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasContactsListFoldersResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = ContactsListFoldersResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v ContactsListFoldersResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasContactsListFoldersResult(v), v.Extra)
}

// CreateUpdateFolderParams defines the request payload: Create a folder.
type CreateUpdateFolderParams struct {
	// Name maps to "name": Name of the folder.
	Name string `json:"name,omitzero"`
}

// Folder defines the API response data: Returns a folder's details.
type Folder struct {
	// ID maps to "id": ID of the folder.
	ID int64 `json:"id"`
	// Name maps to "name": Name of the folder.
	Name string `json:"name"`
	// TotalBlacklisted maps to "totalBlacklisted": Number of blacklisted contacts in the folder.
	TotalBlacklisted int64 `json:"totalBlacklisted"`
	// TotalSubscribers maps to "totalSubscribers": Number of contacts in the folder.
	TotalSubscribers int64 `json:"totalSubscribers"`
	// UniqueSubscribers maps to "uniqueSubscribers": Number of unique contacts in the folder.
	UniqueSubscribers int64 `json:"uniqueSubscribers"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasFolder prevents recursion during JSON marshaling and unmarshaling.
type aliasFolder Folder

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *Folder) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasFolder
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = Folder(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v Folder) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasFolder(v), v.Extra)
}

// ContactsListFolderListsResult defines the API response data: Get lists in a folder.
type ContactsListFolderListsResult struct {
	// Count maps to "count": Number of lists in the folder.
	Count int64 `json:"count,omitzero"`
	// Lists holds the "lists" field value.
	Lists []Folder `json:"lists,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasContactsListFolderListsResult prevents recursion during JSON marshaling and unmarshaling.
type aliasContactsListFolderListsResult ContactsListFolderListsResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *ContactsListFolderListsResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasContactsListFolderListsResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = ContactsListFolderListsResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v ContactsListFolderListsResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasContactsListFolderListsResult(v), v.Extra)
}

// ImportContactsParamsJSONBodyItem holds structured request payload with 2 typed fields.
type ImportContactsParamsJSONBodyItem struct {
	// Attributes maps to "attributes": List of attributes to be imported.
	Attributes map[string]any `json:"attributes,omitzero"`
	// Email holds the "email" field value.
	Email string `json:"email,omitzero"`
}

// ImportContactsParamsNewList defines the request payload: To create a new list and import the contacts into it, pass the listName and an optional folderId.
type ImportContactsParamsNewList struct {
	// FolderID maps to "folderId": Id of the folder where this new list shall be created.
	FolderID *int64 `json:"folderId,omitzero"`
	// ListName maps to "listName": List with listName will be created first and users will be imported in it.
	ListName string `json:"listName,omitzero"`
}

// ImportContactsParams defines the request payload: Import contacts.
type ImportContactsParams struct {
	// DisableNotification maps to "disableNotification": To disable email notification.
	DisableNotification *bool `json:"disableNotification,omitzero"`
	// EmailBlacklist maps to "emailBlacklist": To blacklist all the contacts for email.
	EmailBlacklist *bool `json:"emailBlacklist,omitzero"`
	// EmptyContactsAttributes maps to "emptyContactsAttributes": To facilitate the choice to erase any attribute of the existing contacts with empty value.
	EmptyContactsAttributes *bool `json:"emptyContactsAttributes,omitzero"`
	// FileBody maps to "fileBody": **Mandatory if fileUrl and jsonBody is not defined.** CSV content to be imported.
	FileBody string `json:"fileBody,omitzero"`
	// FileURL maps to "fileUrl": **Mandatory if fileBody and jsonBody is not defined.** URL of the file to be imported (**no local file**).
	FileURL string `json:"fileUrl,omitzero"`
	// JSONBody maps to "jsonBody": **Mandatory if fileUrl and fileBody is not defined.** JSON content to be imported.
	JSONBody []ImportContactsParamsJSONBodyItem `json:"jsonBody,omitzero"`
	// ListIDs maps to "listIds": **Mandatory if newList is not defined.** Ids of the lists in which the contacts shall be imported.
	ListIDs []int64 `json:"listIds,omitzero"`
	// ConsentGroupIDs maps to "consentGroupIds": **Optional.** Ids of the consent groups to which all imported contacts will be added.
	ConsentGroupIDs []int64 `json:"consentGroupIds,omitzero"`
	// NewList maps to "newList": To create a new list and import the contacts into it, pass the listName and an optional folderId.
	NewList *ImportContactsParamsNewList `json:"newList,omitzero"`
	// NotifyURL maps to "notifyUrl": URL that will be called once the import process is finished.
	NotifyURL string `json:"notifyUrl,omitzero"`
	// SMSBlacklist maps to "smsBlacklist": To blacklist all the contacts for sms.
	SMSBlacklist *bool `json:"smsBlacklist,omitzero"`
	// UpdateExistingContacts maps to "updateExistingContacts": To facilitate the choice to update the existing contacts.
	UpdateExistingContacts *bool `json:"updateExistingContacts,omitzero"`
}

// ContactsListListsResultListItem holds structured API response data with 6 typed fields.
type ContactsListListsResultListItem struct {
	// ID maps to "id": ID of the list.
	ID int64 `json:"id"`
	// Name maps to "name": Name of the list.
	Name string `json:"name"`
	// TotalBlacklisted maps to "totalBlacklisted": Number of blacklisted contacts in the list.
	TotalBlacklisted int64 `json:"totalBlacklisted"`
	// TotalSubscribers maps to "totalSubscribers": Number of contacts in the list.
	TotalSubscribers int64 `json:"totalSubscribers"`
	// UniqueSubscribers maps to "uniqueSubscribers": Number of unique contacts in the list.
	UniqueSubscribers int64 `json:"uniqueSubscribers"`
	// FolderID maps to "folderId": ID of the folder.
	FolderID int64 `json:"folderId"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasContactsListListsResultListItem prevents recursion during JSON marshaling and unmarshaling.
type aliasContactsListListsResultListItem ContactsListListsResultListItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *ContactsListListsResultListItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasContactsListListsResultListItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = ContactsListListsResultListItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v ContactsListListsResultListItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasContactsListListsResultListItem(v), v.Extra)
}

// ContactsListListsResult defines the API response data: Get all the lists.
type ContactsListListsResult struct {
	// Count maps to "count": Number of lists in your account.
	Count int64 `json:"count,omitzero"`
	// Lists maps to "lists": Listing of all the lists available in your account.
	Lists []ContactsListListsResultListItem `json:"lists,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasContactsListListsResult prevents recursion during JSON marshaling and unmarshaling.
type aliasContactsListListsResult ContactsListListsResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *ContactsListListsResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasContactsListListsResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = ContactsListListsResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v ContactsListListsResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasContactsListListsResult(v), v.Extra)
}

// ContactsCreateListParams defines the request payload: Create a list.
type ContactsCreateListParams struct {
	// FolderID maps to "folderId": Id of the parent folder in which this list is to be created.
	FolderID int64 `json:"folderId"`
	// Name maps to "name": Name of the list.
	Name string `json:"name"`
}

// CampaignStats defines the API response data: Schema for getCampaignStats.
type CampaignStats struct {
	// AppleMppOpens maps to "appleMppOpens": Numbers of times your email has been opened automatically through Apple MPP.
	AppleMppOpens int64 `json:"appleMppOpens"`
	// Clickers maps to "clickers": Number of total clicks for the campaign.
	Clickers int64 `json:"clickers"`
	// Complaints maps to "complaints": Number of complaints (Spam reports) for the campaign.
	Complaints int64 `json:"complaints"`
	// Deferred maps to "deferred": Number of deferred emails for the campaign.
	Deferred int64 `json:"deferred,omitzero"`
	// Delivered maps to "delivered": Number of delivered emails for the campaign.
	Delivered int64 `json:"delivered"`
	// EstimatedViews maps to "estimatedViews": Rate of recipients without any privacy protection option enabled in their email client, applied to all delivered emails.
	EstimatedViews int64 `json:"estimatedViews,omitzero"`
	// HardBounces maps to "hardBounces": Number of hard bounces for the campaign.
	HardBounces int64 `json:"hardBounces"`
	// ListID maps to "listId": List Id of email campaign (only in case of get email campaign(s)(not for global stats))
	ListID int64 `json:"listId,omitzero"`
	// OpensRate maps to "opensRate": Percentage of recipients who open the email out of your total number of recipients.
	OpensRate Decimal `json:"opensRate"`
	// ReturnBounce maps to "returnBounce": Total number of non-delivered campaigns for a particular campaign id.
	ReturnBounce int64 `json:"returnBounce,omitzero"`
	// Sent maps to "sent": Number of sent emails for the campaign.
	Sent int64 `json:"sent"`
	// SoftBounces maps to "softBounces": Number of softbounce for the campaign.
	SoftBounces int64 `json:"softBounces"`
	// TrackableViews maps to "trackableViews": Recipients without any privacy protection option enabled in their email email client.
	TrackableViews int64 `json:"trackableViews"`
	// TrackableViewsRate maps to "trackableViewsRate": Rate of recipients without any privacy protection option enabled in their email client.
	TrackableViewsRate Decimal `json:"trackableViewsRate,omitzero"`
	// UniqueClicks maps to "uniqueClicks": Number of unique clicks for the campaign.
	UniqueClicks int64 `json:"uniqueClicks"`
	// UniqueViews maps to "uniqueViews": Number of unique openings for the campaign.
	UniqueViews int64 `json:"uniqueViews"`
	// Unsubscriptions maps to "unsubscriptions": Number of unsubscription for the campaign.
	Unsubscriptions int64 `json:"unsubscriptions"`
	// Viewed maps to "viewed": Number of openings for the campaign.
	Viewed int64 `json:"viewed"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasCampaignStats prevents recursion during JSON marshaling and unmarshaling.
type aliasCampaignStats CampaignStats

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *CampaignStats) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasCampaignStats
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = CampaignStats(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v CampaignStats) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasCampaignStats(v), v.Extra)
}

// ContactsGetListResultCampaignStatItem holds structured API response data with 2 typed fields.
type ContactsGetListResultCampaignStatItem struct {
	// CampaignID maps to "campaignId": ID of the campaign.
	CampaignID int64 `json:"campaignId"`
	// Stats holds the "stats" field value.
	Stats CampaignStats `json:"stats"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasContactsGetListResultCampaignStatItem prevents recursion during JSON marshaling and unmarshaling.
type aliasContactsGetListResultCampaignStatItem ContactsGetListResultCampaignStatItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *ContactsGetListResultCampaignStatItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasContactsGetListResultCampaignStatItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = ContactsGetListResultCampaignStatItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v ContactsGetListResultCampaignStatItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasContactsGetListResultCampaignStatItem(v), v.Extra)
}

// ContactsGetListResult defines the API response data: Get a list's details.
type ContactsGetListResult struct {
	// ID maps to "id": ID of the list.
	ID int64 `json:"id"`
	// Name maps to "name": Name of the list.
	Name string `json:"name"`
	// TotalBlacklisted maps to "totalBlacklisted": Number of blacklisted contacts in the list.
	TotalBlacklisted int64 `json:"totalBlacklisted"`
	// TotalSubscribers maps to "totalSubscribers": Number of contacts in the list.
	TotalSubscribers int64 `json:"totalSubscribers"`
	// UniqueSubscribers maps to "uniqueSubscribers": Number of unique contacts in the list.
	UniqueSubscribers int64 `json:"uniqueSubscribers"`
	// CampaignStats holds the "campaignStats" field value.
	CampaignStats []ContactsGetListResultCampaignStatItem `json:"campaignStats,omitzero"`
	// CreatedAt maps to "createdAt": Creation UTC date-time of the list (YYYY-MM-DDTHH:mm:ss.SSSZ)
	CreatedAt string `json:"createdAt"`
	// DynamicList maps to "dynamicList": Status telling if the list is dynamic or not (true=dynamic, false=not dynamic)
	DynamicList bool `json:"dynamicList,omitzero"`
	// FolderID maps to "folderId": ID of the folder.
	FolderID int64 `json:"folderId"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasContactsGetListResult prevents recursion during JSON marshaling and unmarshaling.
type aliasContactsGetListResult ContactsGetListResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *ContactsGetListResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasContactsGetListResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = ContactsGetListResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v ContactsGetListResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasContactsGetListResult(v), v.Extra)
}

// ContactsUpdateListParams defines the request payload: Update a list.
type ContactsUpdateListParams struct {
	// FolderID maps to "folderId": Id of the folder in which the list is to be moved.
	FolderID *int64 `json:"folderId,omitzero"`
	// Name maps to "name": Name of the list.
	Name string `json:"name,omitzero"`
}

// ContactsAddContactsToListParams defines the request payload: Add existing contacts to a list.
type ContactsAddContactsToListParams struct {
	// Emails maps to "emails": Emails to add to a list.
	Emails []string `json:"emails,omitzero"`
	// IDs maps to "ids": IDs to add to a list.
	IDs []int64 `json:"ids,omitzero"`
	// ExtIDs maps to "extIds": EXT_ID attributes to add to a list.
	ExtIDs []string `json:"extIds,omitzero"`
}

// ContactListChangeResultContacts holds structured API response data with 4 typed fields.
type ContactListChangeResultContacts struct {
	// Failure holds the "failure" field value.
	Failure json.RawMessage `json:"failure,omitzero"`
	// ProcessID maps to "processId": Id of the process created to remove contacts from list when user opts for "all" option.
	ProcessID int64 `json:"processId,omitzero"`
	// Success holds the "success" field value.
	Success json.RawMessage `json:"success,omitzero"`
	// Total maps to "total": Displays the count of total number of contacts removed from list when user opts for "all" option.
	Total int64 `json:"total,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasContactListChangeResultContacts prevents recursion during JSON marshaling and unmarshaling.
type aliasContactListChangeResultContacts ContactListChangeResultContacts

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *ContactListChangeResultContacts) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasContactListChangeResultContacts
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = ContactListChangeResultContacts(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v ContactListChangeResultContacts) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasContactListChangeResultContacts(v), v.Extra)
}

// ContactListChangeResult defines the API response data: Add existing contacts to a list.
type ContactListChangeResult struct {
	// Contacts holds the "contacts" field value.
	Contacts ContactListChangeResultContacts `json:"contacts"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasContactListChangeResult prevents recursion during JSON marshaling and unmarshaling.
type aliasContactListChangeResult ContactListChangeResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *ContactListChangeResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasContactListChangeResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = ContactListChangeResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v ContactListChangeResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasContactListChangeResult(v), v.Extra)
}

// ContactsRemoveContactsFromListParams defines the request payload: Delete a contact from a list.
type ContactsRemoveContactsFromListParams struct {
	// Emails maps to "emails": **Required if 'all' is false and 'ids', 'extIds' are empty.** Emails to remove from a list.
	Emails []string `json:"emails,omitzero"`
	// IDs maps to "ids": **Required if 'all' is false and 'emails', 'extIds' are empty.** IDs to remove from a list.
	IDs []int64 `json:"ids,omitzero"`
	// All maps to "all": **Required if 'emails', 'extIds' and 'ids' are empty.** Remove all existing contacts from a list.
	All *bool `json:"all,omitzero"`
	// ExtIDs maps to "extIds": **Required if 'all' is false, 'ids' and 'emails' are empty.** EXT_ID attributes to remove from a list.
	ExtIDs []string `json:"extIds,omitzero"`
}

// ContactsListSegmentsResultSegmentItem holds structured API response data with 4 typed fields.
type ContactsListSegmentsResultSegmentItem struct {
	// CategoryName maps to "categoryName": Name of the Segment Category.
	CategoryName string `json:"categoryName"`
	// ID maps to "id": ID of the segment.
	ID int64 `json:"id"`
	// SegmentName maps to "segmentName": Name of the Segment.
	SegmentName string `json:"segmentName"`
	// UpdatedAt maps to "updatedAt": Last update UTC date-time of the segment (YYYY-MM-DDTHH:mm:ss.SSSZ)
	UpdatedAt string `json:"updatedAt,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasContactsListSegmentsResultSegmentItem prevents recursion during JSON marshaling and unmarshaling.
type aliasContactsListSegmentsResultSegmentItem ContactsListSegmentsResultSegmentItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *ContactsListSegmentsResultSegmentItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasContactsListSegmentsResultSegmentItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = ContactsListSegmentsResultSegmentItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v ContactsListSegmentsResultSegmentItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasContactsListSegmentsResultSegmentItem(v), v.Extra)
}

// ContactsListSegmentsResult defines the API response data: Get all the segments.
type ContactsListSegmentsResult struct {
	// Count maps to "count": Number of Segments in your account.
	Count int64 `json:"count,omitzero"`
	// Segments maps to "segments": Listing of all the segments available in your account.
	Segments []ContactsListSegmentsResultSegmentItem `json:"segments,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasContactsListSegmentsResult prevents recursion during JSON marshaling and unmarshaling.
type aliasContactsListSegmentsResult ContactsListSegmentsResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *ContactsListSegmentsResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasContactsListSegmentsResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = ContactsListSegmentsResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v ContactsListSegmentsResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasContactsListSegmentsResult(v), v.Extra)
}

// ConsentGroup defines the API response data: A consent group representing a category of contact opt-in/opt-out preferences.
type ConsentGroup struct {
	// ID maps to "id": Unique identifier for the consent group.
	ID int64 `json:"id"`
	// Name maps to "name": Display name of the consent group.
	Name string `json:"name"`
	// Description maps to "description": Optional description of the consent group.
	Description string `json:"description,omitzero"`
	// SignupMode maps to "signupMode": Controls how contacts are added to the group.
	SignupMode string `json:"signupMode"`
	// ContactsCount maps to "contactsCount": Number of contacts currently in this consent group.
	ContactsCount int64 `json:"contactsCount"`
	// IsDefault maps to "isDefault": Whether this is a system-created default consent group.
	IsDefault bool `json:"isDefault"`
	// CreatedAt maps to "createdAt": UTC date-time when the consent group was created (YYYY-MM-DDTHH:mm:ss.SSSZ)
	CreatedAt string `json:"createdAt"`
	// UpdatedAt maps to "updatedAt": UTC date-time when the consent group was last updated (YYYY-MM-DDTHH:mm:ss.SSSZ)
	UpdatedAt string `json:"updatedAt"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasConsentGroup prevents recursion during JSON marshaling and unmarshaling.
type aliasConsentGroup ConsentGroup

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *ConsentGroup) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasConsentGroup
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = ConsentGroup(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v ConsentGroup) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasConsentGroup(v), v.Extra)
}

// ConsentGroupListResult defines the API response data: Paginated list of consent groups.
type ConsentGroupListResult struct {
	// ConsentGroups maps to "consentGroups": List of consent groups matching the filter.
	ConsentGroups []ConsentGroup `json:"consentGroups"`
	// Total maps to "total": Total number of consent groups matching the filter.
	Total int64 `json:"total"`
	// Limit maps to "limit": Maximum number of results returned.
	Limit int64 `json:"limit"`
	// Offset maps to "offset": Number of results skipped.
	Offset int64 `json:"offset"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasConsentGroupListResult prevents recursion during JSON marshaling and unmarshaling.
type aliasConsentGroupListResult ConsentGroupListResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *ConsentGroupListResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasConsentGroupListResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = ConsentGroupListResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v ConsentGroupListResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasConsentGroupListResult(v), v.Extra)
}

// CreateConsentGroupParams defines the request payload: Request body for creating a consent group.
type CreateConsentGroupParams struct {
	// Name maps to "name": Unique name for the consent group (max 255 characters)
	Name string `json:"name"`
	// Description maps to "description": Optional description (max 500 characters)
	Description string `json:"description,omitzero"`
	// SignupMode maps to "signupMode": Controls how contacts are added to the group.
	SignupMode string `json:"signupMode"`
	// ListIDs maps to "listIds": Optional list of contact list IDs.
	ListIDs []int64 `json:"listIds,omitzero"`
}

// UpdateConsentGroupParams defines the request payload: Request body for updating a consent group.
type UpdateConsentGroupParams struct {
	// Name maps to "name": New name for the consent group (max 255 characters)
	Name string `json:"name,omitzero"`
	// Description maps to "description": New description (max 500 characters)
	Description string `json:"description,omitzero"`
	// SignupMode maps to "signupMode": New signup mode.
	SignupMode string `json:"signupMode,omitzero"`
}

// ContactStatisticsClickedItemLinkItem holds structured API response data with 4 typed fields.
type ContactStatisticsClickedItemLinkItem struct {
	// Count maps to "count": Number of clicks on this link for the campaign.
	Count int64 `json:"count"`
	// EventTime maps to "eventTime": UTC date-time of the event.
	EventTime string `json:"eventTime"`
	// IP maps to "ip": IP from which the user has clicked on the link.
	IP string `json:"ip"`
	// URL maps to "url": URL of the clicked link.
	URL string `json:"url"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasContactStatisticsClickedItemLinkItem prevents recursion during JSON marshaling and unmarshaling.
type aliasContactStatisticsClickedItemLinkItem ContactStatisticsClickedItemLinkItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *ContactStatisticsClickedItemLinkItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasContactStatisticsClickedItemLinkItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = ContactStatisticsClickedItemLinkItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v ContactStatisticsClickedItemLinkItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasContactStatisticsClickedItemLinkItem(v), v.Extra)
}

// ContactStatisticsClickedItem holds structured API response data with 2 typed fields.
type ContactStatisticsClickedItem struct {
	// CampaignID maps to "campaignId": ID of the campaign which generated the event.
	CampaignID int64 `json:"campaignId"`
	// Links maps to "links": Listing of the clicked links for the campaign.
	Links []ContactStatisticsClickedItemLinkItem `json:"links"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasContactStatisticsClickedItem prevents recursion during JSON marshaling and unmarshaling.
type aliasContactStatisticsClickedItem ContactStatisticsClickedItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *ContactStatisticsClickedItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasContactStatisticsClickedItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = ContactStatisticsClickedItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v ContactStatisticsClickedItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasContactStatisticsClickedItem(v), v.Extra)
}

// ContactStatisticsComplaintItem holds structured API response data with 2 typed fields.
type ContactStatisticsComplaintItem struct {
	// CampaignID maps to "campaignId": ID of the campaign which generated the event.
	CampaignID int64 `json:"campaignId"`
	// EventTime maps to "eventTime": UTC date-time of the event.
	EventTime string `json:"eventTime"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasContactStatisticsComplaintItem prevents recursion during JSON marshaling and unmarshaling.
type aliasContactStatisticsComplaintItem ContactStatisticsComplaintItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *ContactStatisticsComplaintItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasContactStatisticsComplaintItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = ContactStatisticsComplaintItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v ContactStatisticsComplaintItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasContactStatisticsComplaintItem(v), v.Extra)
}

// ContactStatisticsOpenedItem holds structured API response data with 4 typed fields.
type ContactStatisticsOpenedItem struct {
	// CampaignID maps to "campaignId": ID of the campaign which generated the event.
	CampaignID int64 `json:"campaignId"`
	// Count maps to "count": Number of openings for the campaign.
	Count int64 `json:"count"`
	// EventTime maps to "eventTime": UTC date-time of the event.
	EventTime string `json:"eventTime"`
	// IP maps to "ip": IP from which the user has opened the email.
	IP string `json:"ip"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasContactStatisticsOpenedItem prevents recursion during JSON marshaling and unmarshaling.
type aliasContactStatisticsOpenedItem ContactStatisticsOpenedItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *ContactStatisticsOpenedItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasContactStatisticsOpenedItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = ContactStatisticsOpenedItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v ContactStatisticsOpenedItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasContactStatisticsOpenedItem(v), v.Extra)
}

// ContactAdminUnsubscriptionItem holds structured API response data with 2 typed fields.
type ContactAdminUnsubscriptionItem struct {
	// EventTime maps to "eventTime": UTC date-time of the event.
	EventTime string `json:"eventTime"`
	// IP maps to "ip": IP from which the user has been unsubscribed.
	IP string `json:"ip,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasContactAdminUnsubscriptionItem prevents recursion during JSON marshaling and unmarshaling.
type aliasContactAdminUnsubscriptionItem ContactAdminUnsubscriptionItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *ContactAdminUnsubscriptionItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasContactAdminUnsubscriptionItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = ContactAdminUnsubscriptionItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v ContactAdminUnsubscriptionItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasContactAdminUnsubscriptionItem(v), v.Extra)
}

// ContactUserUnsubscriptionItem holds structured API response data with 3 typed fields.
type ContactUserUnsubscriptionItem struct {
	// CampaignID maps to "campaignId": ID of the campaign which generated the event.
	CampaignID int64 `json:"campaignId"`
	// EventTime maps to "eventTime": UTC date-time of the event.
	EventTime string `json:"eventTime"`
	// IP maps to "ip": IP from which the user has unsubscribed.
	IP string `json:"ip,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasContactUserUnsubscriptionItem prevents recursion during JSON marshaling and unmarshaling.
type aliasContactUserUnsubscriptionItem ContactUserUnsubscriptionItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *ContactUserUnsubscriptionItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasContactUserUnsubscriptionItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = ContactUserUnsubscriptionItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v ContactUserUnsubscriptionItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasContactUserUnsubscriptionItem(v), v.Extra)
}

// ContactStatisticsUnsubscriptions defines the API response data: Listing of the unsubscription for the contact.
type ContactStatisticsUnsubscriptions struct {
	// AdminUnsubscription maps to "adminUnsubscription": Contact has been unsubscribed from the administrator.
	AdminUnsubscription []ContactAdminUnsubscriptionItem `json:"adminUnsubscription"`
	// UserUnsubscription maps to "userUnsubscription": Contact unsubscribe via unsubscription link in a campaign.
	UserUnsubscription []ContactUserUnsubscriptionItem `json:"userUnsubscription"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasContactStatisticsUnsubscriptions prevents recursion during JSON marshaling and unmarshaling.
type aliasContactStatisticsUnsubscriptions ContactStatisticsUnsubscriptions

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *ContactStatisticsUnsubscriptions) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasContactStatisticsUnsubscriptions
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = ContactStatisticsUnsubscriptions(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v ContactStatisticsUnsubscriptions) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasContactStatisticsUnsubscriptions(v), v.Extra)
}

// ContactStatistics defines the API response data: Campaign statistics of the contact.
type ContactStatistics struct {
	// Clicked maps to "clicked": Listing of the clicks generated by the contact.
	Clicked []ContactStatisticsClickedItem `json:"clicked,omitzero"`
	// Complaints maps to "complaints": Listing of the complaints generated by the contact.
	Complaints []ContactStatisticsComplaintItem `json:"complaints,omitzero"`
	// Delivered maps to "delivered": Listing of the delivered campaign for the contact.
	Delivered []ContactStatisticsComplaintItem `json:"delivered,omitzero"`
	// HardBounces maps to "hardBounces": Listing of the hard bounces generated by the contact.
	HardBounces []ContactStatisticsComplaintItem `json:"hardBounces,omitzero"`
	// MessagesSent maps to "messagesSent": Listing of the sent campaign for the contact.
	MessagesSent []ContactStatisticsComplaintItem `json:"messagesSent,omitzero"`
	// Opened maps to "opened": Listing of the openings generated by the contact.
	Opened []ContactStatisticsOpenedItem `json:"opened,omitzero"`
	// SoftBounces maps to "softBounces": Listing of the soft bounces generated by the contact.
	SoftBounces []ContactStatisticsComplaintItem `json:"softBounces,omitzero"`
	// TransactionalAttributes maps to "transacAttributes": Listing of the transactional attributes for the contact.
	TransactionalAttributes []map[string]any `json:"transacAttributes,omitzero"`
	// Unsubscriptions maps to "unsubscriptions": Listing of the unsubscription for the contact.
	Unsubscriptions *ContactStatisticsUnsubscriptions `json:"unsubscriptions,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasContactStatistics prevents recursion during JSON marshaling and unmarshaling.
type aliasContactStatistics ContactStatistics

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *ContactStatistics) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasContactStatistics
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = ContactStatistics(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v ContactStatistics) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasContactStatistics(v), v.Extra)
}

// Contact defines the API response data: Get a contact's details.
type Contact struct {
	// Attributes maps to "attributes": Set of attributes of the contact.
	Attributes map[string]any `json:"attributes"`
	// CreatedAt maps to "createdAt": Creation UTC date-time of the contact (YYYY-MM-DDTHH:mm:ss.SSSZ)
	CreatedAt string `json:"createdAt"`
	// Email maps to "email": Email address of the contact for which you requested the details.
	Email string `json:"email,omitzero"`
	// EmailBlacklisted maps to "emailBlacklisted": Blacklist status for email campaigns (true=blacklisted, false=not blacklisted)
	EmailBlacklisted bool `json:"emailBlacklisted"`
	// ID maps to "id": ID of the contact for which you requested the details.
	ID int64 `json:"id"`
	// ListIDs holds the "listIds" field value.
	ListIDs []int64 `json:"listIds"`
	// ListUnsubscribed holds the "listUnsubscribed" field value.
	ListUnsubscribed []int64 `json:"listUnsubscribed,omitzero"`
	// ModifiedAt maps to "modifiedAt": Last modification UTC date-time of the contact (YYYY-MM-DDTHH:mm:ss.SSSZ)
	ModifiedAt string `json:"modifiedAt"`
	// SMSBlacklisted maps to "smsBlacklisted": Blacklist status for SMS campaigns (true=blacklisted, false=not blacklisted)
	SMSBlacklisted bool `json:"smsBlacklisted"`
	// WhatsAppBlacklisted maps to "whatsappBlacklisted": Blacklist status for WhatsApp campaigns (true=blacklisted, false=not blacklisted)
	WhatsAppBlacklisted bool `json:"whatsappBlacklisted"`
	// ConsentGroups maps to "consentGroups": Consent groups the contact belongs to, with their subscription status.
	ConsentGroups []ConsentGroupItem `json:"consentGroups,omitzero"`
	// Statistics maps to "statistics": Campaign statistics of the contact.
	Statistics ContactStatistics `json:"statistics"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasContact prevents recursion during JSON marshaling and unmarshaling.
type aliasContact Contact

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *Contact) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasContact
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = Contact(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v Contact) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasContact(v), v.Extra)
}

// UpdateContactParams defines the request payload: Update a contact.
type UpdateContactParams struct {
	// Attributes maps to "attributes": Pass the set of attributes to be updated.
	Attributes map[string]json.RawMessage `json:"attributes,omitzero"`
	// EmailBlacklisted maps to "emailBlacklisted": Set/unset this field to blacklist/allow the contact for emails (emailBlacklisted = true)
	EmailBlacklisted *bool `json:"emailBlacklisted,omitzero"`
	// ExtID maps to "ext_id": Pass your own Id to update ext_id of a contact.
	ExtID string `json:"ext_id,omitzero"`
	// ListIDs maps to "listIds": Ids of the lists to add the contact to.
	ListIDs []int64 `json:"listIds,omitzero"`
	// SMSBlacklisted maps to "smsBlacklisted": Set/unset this field to blacklist/allow the contact for SMS (smsBlacklisted = true)
	SMSBlacklisted *bool `json:"smsBlacklisted,omitzero"`
	// SMTPBlacklistSender maps to "smtpBlacklistSender": transactional email forbidden sender for contact.
	SMTPBlacklistSender []string `json:"smtpBlacklistSender,omitzero"`
	// UnlinkListIDs maps to "unlinkListIds": Ids of the lists to remove the contact from.
	UnlinkListIDs []int64 `json:"unlinkListIds,omitzero"`
	// ForceMerge maps to "forceMerge": When true, if the contact being updated shares an identifier (email, SMS, ext_id, whatsapp, landline) with an existing contact, the two contacts are force-merged.
	ForceMerge *bool `json:"forceMerge,omitzero"`
}

// ContactsGetCampaignTransactionalAttributeItem holds structured API response data with 3 typed fields.
type ContactsGetCampaignTransactionalAttributeItem struct {
	// OrderDate maps to "orderDate": Date of the order.
	OrderDate string `json:"orderDate"`
	// OrderID maps to "orderId": ID of the order.
	OrderID int64 `json:"orderId"`
	// OrderPrice maps to "orderPrice": Price of the order.
	OrderPrice Decimal `json:"orderPrice"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasContactsGetCampaignTransactionalAttributeItem prevents recursion during JSON marshaling and unmarshaling.
type aliasContactsGetCampaignTransactionalAttributeItem ContactsGetCampaignTransactionalAttributeItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *ContactsGetCampaignTransactionalAttributeItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasContactsGetCampaignTransactionalAttributeItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = ContactsGetCampaignTransactionalAttributeItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v ContactsGetCampaignTransactionalAttributeItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasContactsGetCampaignTransactionalAttributeItem(v), v.Extra)
}

// ContactsGetCampaignStatsResult defines the API response data: Campaign Statistics for the contact.
type ContactsGetCampaignStatsResult struct {
	// Clicked holds the "clicked" field value.
	Clicked []ContactStatisticsClickedItem `json:"clicked,omitzero"`
	// Complaints holds the "complaints" field value.
	Complaints []ContactStatisticsComplaintItem `json:"complaints,omitzero"`
	// Delivered holds the "delivered" field value.
	Delivered []ContactStatisticsComplaintItem `json:"delivered,omitzero"`
	// HardBounces holds the "hardBounces" field value.
	HardBounces []ContactStatisticsComplaintItem `json:"hardBounces,omitzero"`
	// MessagesSent holds the "messagesSent" field value.
	MessagesSent []ContactStatisticsComplaintItem `json:"messagesSent,omitzero"`
	// Opened holds the "opened" field value.
	Opened []ContactStatisticsOpenedItem `json:"opened,omitzero"`
	// SoftBounces holds the "softBounces" field value.
	SoftBounces []ContactStatisticsComplaintItem `json:"softBounces,omitzero"`
	// TransactionalAttributes holds the "transacAttributes" field value.
	TransactionalAttributes []ContactsGetCampaignTransactionalAttributeItem `json:"transacAttributes,omitzero"`
	// Unsubscriptions holds the "unsubscriptions" field value.
	Unsubscriptions *ContactStatisticsUnsubscriptions `json:"unsubscriptions,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasContactsGetCampaignStatsResult prevents recursion during JSON marshaling and unmarshaling.
type aliasContactsGetCampaignStatsResult ContactsGetCampaignStatsResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *ContactsGetCampaignStatsResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasContactsGetCampaignStatsResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = ContactsGetCampaignStatsResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v ContactsGetCampaignStatsResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasContactsGetCampaignStatsResult(v), v.Extra)
}

// ConversationAgentOnlinePingParams defines the request payload: Sets agent's status to online for 2-3 minutes.
type ConversationAgentOnlinePingParams struct {
	// AgentEmail maps to "agentEmail": Agent's email address.
	AgentEmail string `json:"agentEmail,omitzero"`
	// AgentID maps to "agentId": Agent ID.
	AgentID string `json:"agentId,omitzero"`
	// AgentName maps to "agentName": Agent's name.
	AgentName string `json:"agentName,omitzero"`
	// ReceivedFrom maps to "receivedFrom": Mark your messages to distinguish messages created by you from the others.
	ReceivedFrom string `json:"receivedFrom,omitzero"`
}

// ConversationCreateMessageParams defines the request payload: Send a message as an agent.
type ConversationCreateMessageParams struct {
	// AgentEmail maps to "agentEmail": Agent's email address.
	AgentEmail string `json:"agentEmail,omitzero"`
	// AgentID maps to "agentId": Agent ID.
	AgentID string `json:"agentId,omitzero"`
	// AgentName maps to "agentName": Agent's name.
	AgentName string `json:"agentName,omitzero"`
	// ReceivedFrom maps to "receivedFrom": Mark your messages to distinguish messages created by you from the others.
	ReceivedFrom string `json:"receivedFrom,omitzero"`
	// Text maps to "text": Message text.
	Text string `json:"text"`
	// VisitorID maps to "visitorId": VisitorID holds the "visitorId" field value.
	VisitorID string `json:"visitorId"`
}

// ConversationMessageAttachmentItemImageInfo defines the API response data: Image information (only present for image files).
type ConversationMessageAttachmentItemImageInfo struct {
	// Width maps to "width": Width of the image in pixels.
	Width int64 `json:"width,omitzero"`
	// Height maps to "height": Height of the image in pixels.
	Height int64 `json:"height,omitzero"`
	// PreviewLink maps to "previewLink": URL of the image preview.
	PreviewLink string `json:"previewLink,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasConversationMessageAttachmentItemImageInfo prevents recursion during JSON marshaling and unmarshaling.
type aliasConversationMessageAttachmentItemImageInfo ConversationMessageAttachmentItemImageInfo

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *ConversationMessageAttachmentItemImageInfo) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasConversationMessageAttachmentItemImageInfo
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = ConversationMessageAttachmentItemImageInfo(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v ConversationMessageAttachmentItemImageInfo) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasConversationMessageAttachmentItemImageInfo(v), v.Extra)
}

// ConversationMessageAttachmentItem holds structured API response data with 10 typed fields.
type ConversationMessageAttachmentItem struct {
	// Name maps to "name": The name of the file.
	Name string `json:"name,omitzero"`
	// Link maps to "link": The URL of the file.
	Link string `json:"link,omitzero"`
	// MimeType maps to "mimeType": The MIME type of the file.
	MimeType string `json:"mimeType,omitzero"`
	// IsImage maps to "isImage": `true` for images.
	IsImage bool `json:"isImage,omitzero"`
	// IsSticker maps to "isSticker": `true` for sticker files.
	IsSticker bool `json:"isSticker,omitzero"`
	// IsInline maps to "isInline": `true` for inline files.
	IsInline bool `json:"isInline,omitzero"`
	// InlineID maps to "inlineId": The ID of the inline file.
	InlineID string `json:"inlineId,omitzero"`
	// Size maps to "size": The size of the file in bytes.
	Size int64 `json:"size,omitzero"`
	// ImageInfo maps to "imageInfo": Image information (only present for image files).
	ImageInfo *ConversationMessageAttachmentItemImageInfo `json:"imageInfo,omitzero"`
	// IsAllowedFileType maps to "isAllowedFileType": Whether the file extension is allowed for download.
	IsAllowedFileType bool `json:"isAllowedFileType,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasConversationMessageAttachmentItem prevents recursion during JSON marshaling and unmarshaling.
type aliasConversationMessageAttachmentItem ConversationMessageAttachmentItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *ConversationMessageAttachmentItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasConversationMessageAttachmentItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = ConversationMessageAttachmentItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v ConversationMessageAttachmentItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasConversationMessageAttachmentItem(v), v.Extra)
}

// EmailAddressResult holds shared API response data with 2 typed fields.
type EmailAddressResult struct {
	// Email holds the "email" field value.
	Email string `json:"email,omitzero"`
	// Name holds the "name" field value.
	Name string `json:"name,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasEmailAddressResult prevents recursion during JSON marshaling and unmarshaling.
type aliasEmailAddressResult EmailAddressResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *EmailAddressResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasEmailAddressResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = EmailAddressResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v EmailAddressResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasEmailAddressResult(v), v.Extra)
}

// ConversationMessageForwardedToSourceStatus defines the API response data: Status of the message forwarding to the source.
type ConversationMessageForwardedToSourceStatus struct {
	// Error holds the "error" field value.
	Error string `json:"error,omitzero"`
	// IsSuccess holds the "isSuccess" field value.
	IsSuccess bool `json:"isSuccess,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasConversationMessageForwardedToSourceStatus prevents recursion during JSON marshaling and unmarshaling.
type aliasConversationMessageForwardedToSourceStatus ConversationMessageForwardedToSourceStatus

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *ConversationMessageForwardedToSourceStatus) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasConversationMessageForwardedToSourceStatus
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = ConversationMessageForwardedToSourceStatus(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v ConversationMessageForwardedToSourceStatus) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasConversationMessageForwardedToSourceStatus(v), v.Extra)
}

// ConversationMessage defines the API response data: a Conversations message.
type ConversationMessage struct {
	// AgentID maps to "agentId": ID of the agent on whose behalf the message was sent (only in messages sent by an agent).
	AgentID string `json:"agentId,omitzero"`
	// AgentName maps to "agentName": Agent’s name as displayed to the visitor.
	AgentName string `json:"agentName,omitzero"`
	// AgentUserpic maps to "agentUserpic": Only set if the agent has uploaded a profile picture.
	AgentUserpic string `json:"agentUserpic,omitzero"`
	// Attachments maps to "attachments": An array of file attachments.
	Attachments []ConversationMessageAttachmentItem `json:"attachments,omitzero"`
	// Bcc maps to "bcc": An array containing details of the blind carbon copy (BCC) recipients (applicable only to messages in email threads).
	Bcc []EmailAddressResult `json:"bcc,omitzero"`
	// Cc maps to "cc": An array containing details of the carbon copy (CC) recipients (applicable only to messages in email threads).
	Cc []EmailAddressResult `json:"cc,omitzero"`
	// CreatedAt maps to "createdAt": Timestamp in milliseconds.
	CreatedAt int64 `json:"createdAt,omitzero"`
	// File holds the "file" field value.
	File *ConversationMessageAttachmentItem `json:"file,omitzero"`
	// ForwardedToSourceStatus maps to "forwardedToSourceStatus": Status of the message forwarding to the source.
	ForwardedToSourceStatus *ConversationMessageForwardedToSourceStatus `json:"forwardedToSourceStatus,omitzero"`
	// From maps to "from": An object containing details about the email sender (applicable only to messages in email threads).
	From *EmailAddressResult `json:"from,omitzero"`
	// HTML maps to "html": The HTML content of the message.
	HTML string `json:"html,omitzero"`
	// ID maps to "id": Message ID.
	ID string `json:"id,omitzero"`
	// Integrations maps to "integrations": Integration details.
	Integrations map[string]any `json:"integrations,omitzero"`
	// IsBot maps to "isBot": `true` for automated messages generated by an AI bot.
	IsBot bool `json:"isBot,omitzero"`
	// IsMissed maps to "isMissed": `true` for missed and offline messages.
	IsMissed bool `json:"isMissed,omitzero"`
	// IsMissedByVisitor maps to "isMissedByVisitor": `true` for unread agent’s messages in finished chats.
	IsMissedByVisitor bool `json:"isMissedByVisitor,omitzero"`
	// IsPushed maps to "isPushed": `true` for pushed messages.
	IsPushed bool `json:"isPushed,omitzero"`
	// IsTrigger maps to "isTrigger": `true` for automatic messages from “Targeted chats & triggers” and API (https://developers.brevo.com/docs/javascript-api-reference#sendautomessage)
	IsTrigger bool `json:"isTrigger,omitzero"`
	// RawUnsafeHTML maps to "rawUnsafeHtml": Unescaped HTML content of the message (may include unsafe HTML).
	RawUnsafeHTML string `json:"rawUnsafeHtml,omitzero"`
	// ReceivedFrom maps to "receivedFrom": In two-way integrations, messages sent via REST API can be marked with receivedFrom property and then filtered out when received in a webhook to avoid infinite loop.
	ReceivedFrom string `json:"receivedFrom,omitzero"`
	// ReplyTo maps to "replyTo": An object containing details of the reply-to email address (applicable only to messages in email threads).
	ReplyTo *EmailAddressResult `json:"replyTo,omitzero"`
	// SourceMessageID maps to "sourceMessageId": The ID of the message assigned by the integration source.
	SourceMessageID string `json:"sourceMessageId,omitzero"`
	// Subject maps to "subject": The subject line of the email message (only for messages sent to email threads).
	Subject string `json:"subject,omitzero"`
	// Text maps to "text": Message text or name of the attached file.
	Text string `json:"text,omitzero"`
	// To maps to "to": An array containing details of the recipients (applicable only to messages in email threads).
	To []EmailAddressResult `json:"to,omitzero"`
	// Type maps to "type": `"agent"` for agents’ messages, `"visitor"` for visitors’ messages.
	Type string `json:"type,omitzero"`
	// IsSentViaJsAPI maps to "isSentViaJsApi": ‘`true` if the message was sent via JavaScript API.’.
	IsSentViaJsAPI bool `json:"isSentViaJsApi,omitzero"`
	// MessageType maps to "messageType": The type of message content (e.g.
	MessageType string `json:"messageType,omitzero"`
	// IsForward maps to "isForward": ‘`true` if the message is a forwarded message.’.
	IsForward bool `json:"isForward,omitzero"`
	// Source maps to "source": Source information for the message.
	Source map[string]any `json:"source,omitzero"`
	// VisitorID maps to "visitorId": visitor’s ID.
	VisitorID string `json:"visitorId,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasConversationMessage prevents recursion during JSON marshaling and unmarshaling.
type aliasConversationMessage ConversationMessage

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *ConversationMessage) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasConversationMessage
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = ConversationMessage(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v ConversationMessage) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasConversationMessage(v), v.Extra)
}

// ConversationUpdateMessageParams defines the request payload: Update a message sent by an agent.
type ConversationUpdateMessageParams struct {
	// Text maps to "text": The new message text.
	Text string `json:"text"`
}

// ConversationCreatePushedMessageParams defines the request payload: Send an automated message to a visitor.
type ConversationCreatePushedMessageParams struct {
	// AgentID maps to "agentId": Agent ID.
	AgentID string `json:"agentId,omitzero"`
	// GroupID maps to "groupId": Group ID.
	GroupID string `json:"groupId,omitzero"`
	// Text maps to "text": Message text.
	Text string `json:"text"`
	// VisitorID maps to "visitorId": VisitorID holds the "visitorId" field value.
	VisitorID string `json:"visitorId"`
}

// ConversationUpdatePushedMessageParams defines the request payload: Update an automated message.
type ConversationUpdatePushedMessageParams struct {
	// Text maps to "text": The new message text.
	Text string `json:"text"`
}

// ConversationAssignVisitorGroupParams defines the request payload: Set visitor group assignment.
type ConversationAssignVisitorGroupParams struct {
	// GroupID maps to "groupId": Group ID.
	GroupID json.RawMessage `json:"groupId"`
}

// ConversationAssignVisitorGroupResult defines the API response data: Set visitor group assignment.
type ConversationAssignVisitorGroupResult struct {
	// GroupID maps to "groupId": group ID the visitor was assigned to.
	GroupID json.RawMessage `json:"groupId,omitzero"`
	// VisitorID maps to "visitorId": visitor ID.
	VisitorID json.RawMessage `json:"visitorId,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasConversationAssignVisitorGroupResult prevents recursion during JSON marshaling and unmarshaling.
type aliasConversationAssignVisitorGroupResult ConversationAssignVisitorGroupResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *ConversationAssignVisitorGroupResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasConversationAssignVisitorGroupResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = ConversationAssignVisitorGroupResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v ConversationAssignVisitorGroupResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasConversationAssignVisitorGroupResult(v), v.Extra)
}

// Category holds structured API response data with 6 typed fields.
type Category struct {
	// CreatedAt maps to "createdAt": Creation UTC date-time of the category (YYYY-MM-DDTHH:mm:ss.SSSZ)
	CreatedAt string `json:"createdAt"`
	// ID maps to "id": Category ID for which you requested the details.
	ID string `json:"id"`
	// IsDeleted maps to "isDeleted": category deleted from the shop's database.
	IsDeleted bool `json:"isDeleted"`
	// ModifiedAt maps to "modifiedAt": Last modification UTC date-time of the category (YYYY-MM-DDTHH:mm:ss.SSSZ)
	ModifiedAt string `json:"modifiedAt"`
	// Name maps to "name": Name of the category for which you requested the details.
	Name string `json:"name"`
	// URL maps to "url": URL to the category.
	URL string `json:"url,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasCategory prevents recursion during JSON marshaling and unmarshaling.
type aliasCategory Category

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *Category) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasCategory
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = Category(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v Category) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasCategory(v), v.Extra)
}

// EcommerceListCategoriesResult defines the API response data: Return all your categories.
type EcommerceListCategoriesResult struct {
	// Categories holds the "categories" field value.
	Categories []Category `json:"categories"`
	// Count maps to "count": Number of categories.
	Count int64 `json:"count"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasEcommerceListCategoriesResult prevents recursion during JSON marshaling and unmarshaling.
type aliasEcommerceListCategoriesResult EcommerceListCategoriesResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *EcommerceListCategoriesResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasEcommerceListCategoriesResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = EcommerceListCategoriesResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v EcommerceListCategoriesResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasEcommerceListCategoriesResult(v), v.Extra)
}

// EcommerceUpsertCategoryParams defines the request payload: Create/Update a category.
type EcommerceUpsertCategoryParams struct {
	// DeletedAt maps to "deletedAt": UTC date-time (YYYY-MM-DDTHH:mm:ss.SSSZ) of the category deleted from the shop's database.
	DeletedAt string `json:"deletedAt,omitzero"`
	// ID maps to "id": Unique Category ID as saved in the shop.
	ID string `json:"id"`
	// IsDeleted maps to "isDeleted": category deleted from the shop's database.
	IsDeleted *bool `json:"isDeleted,omitzero"`
	// Name maps to "name": **Mandatory in case of creation**.
	Name string `json:"name,omitzero"`
	// UpdateEnabled maps to "updateEnabled": Facilitate to update the existing category in the same request (updateEnabled = true)
	UpdateEnabled *bool `json:"updateEnabled,omitzero"`
	// URL maps to "url": URL to the category.
	URL string `json:"url,omitzero"`
}

// EcommerceUpsertCategoriesParamsCategoryItem holds structured request payload with 5 typed fields.
type EcommerceUpsertCategoriesParamsCategoryItem struct {
	// DeletedAt maps to "deletedAt": UTC date-time (YYYY-MM-DDTHH:mm:ss.SSSZ) of the category deleted from the shop's database.
	DeletedAt string `json:"deletedAt,omitzero"`
	// ID maps to "id": Unique Category ID as saved in the shop.
	ID string `json:"id"`
	// IsDeleted maps to "isDeleted": category deleted from the shop's database.
	IsDeleted *bool `json:"isDeleted,omitzero"`
	// Name maps to "name": **Mandatory in case of creation**.
	Name string `json:"name,omitzero"`
	// URL maps to "url": URL to the category.
	URL string `json:"url,omitzero"`
}

// EcommerceUpsertCategoriesBatchParams defines the request payload: Create categories in batch.
type EcommerceUpsertCategoriesBatchParams struct {
	// Categories maps to "categories": array of categories objects.
	Categories []EcommerceUpsertCategoriesParamsCategoryItem `json:"categories"`
	// UpdateEnabled maps to "updateEnabled": Facilitate to update the existing categories in the same request (updateEnabled = true)
	UpdateEnabled *bool `json:"updateEnabled,omitzero"`
}

// EcommerceUpsertCategoriesBatchResult defines the API response data: Create categories in batch.
type EcommerceUpsertCategoriesBatchResult struct {
	// CreatedCount maps to "createdCount": Number of the new created categories.
	CreatedCount int64 `json:"createdCount,omitzero"`
	// UpdatedCount maps to "updatedCount": Number of the existing categories updated.
	UpdatedCount int64 `json:"updatedCount,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasEcommerceUpsertCategoriesBatchResult prevents recursion during JSON marshaling and unmarshaling.
type aliasEcommerceUpsertCategoriesBatchResult EcommerceUpsertCategoriesBatchResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *EcommerceUpsertCategoriesBatchResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasEcommerceUpsertCategoriesBatchResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = EcommerceUpsertCategoriesBatchResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v EcommerceUpsertCategoriesBatchResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasEcommerceUpsertCategoriesBatchResult(v), v.Extra)
}

// CouponCollection defines the API response data: Get all your coupon collections.
type CouponCollection struct {
	// CreatedAt maps to "createdAt": Datetime on which the collection was created.
	CreatedAt string `json:"createdAt"`
	// DefaultCoupon maps to "defaultCoupon": The default coupon of the collection.
	DefaultCoupon string `json:"defaultCoupon"`
	// ExpirationDate maps to "expirationDate": Expiration date for the coupon collection in RFC3339 format.
	ExpirationDate string `json:"expirationDate,omitzero"`
	// ID maps to "id": The id of the collection.
	ID string `json:"id"`
	// Name maps to "name": The name of the collection.
	Name string `json:"name"`
	// RemainingCoupons maps to "remainingCoupons": Number of coupons that have not been sent yet.
	RemainingCoupons int64 `json:"remainingCoupons"`
	// RemainingCouponsAlert maps to "remainingCouponsAlert": If present, an email notification is going to be sent when the total number of available coupons falls below the defined threshold.
	RemainingCouponsAlert int64 `json:"remainingCouponsAlert,omitzero"`
	// RemainingDaysAlert maps to "remainingDaysAlert": If present, an email notification is going to be sent the defined amount of days before to the expiration date.
	RemainingDaysAlert int64 `json:"remainingDaysAlert,omitzero"`
	// TotalCoupons maps to "totalCoupons": Total number of coupons in the collection.
	TotalCoupons int64 `json:"totalCoupons"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasCouponCollection prevents recursion during JSON marshaling and unmarshaling.
type aliasCouponCollection CouponCollection

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *CouponCollection) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasCouponCollection
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = CouponCollection(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v CouponCollection) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasCouponCollection(v), v.Extra)
}

// CouponsCreateCollectionParams defines the request payload: Create а coupon collection.
type CouponsCreateCollectionParams struct {
	// DefaultCoupon maps to "defaultCoupon": Default coupons collection name.
	DefaultCoupon string `json:"defaultCoupon"`
	// ExpirationDate maps to "expirationDate": Specify an expiration date for the coupon collection in RFC3339 format.
	ExpirationDate string `json:"expirationDate,omitzero"`
	// Name maps to "name": Name of the coupons collection.
	Name string `json:"name"`
	// RemainingCouponsAlert maps to "remainingCouponsAlert": Send a notification alert (email) when the remaining coupons count is equal or fall bellow this number.
	RemainingCouponsAlert *int64 `json:"remainingCouponsAlert,omitzero"`
	// RemainingDaysAlert maps to "remainingDaysAlert": Send a notification alert (email) when the remaining days until the expiration date are equal or fall bellow this number.
	RemainingDaysAlert *int64 `json:"remainingDaysAlert,omitzero"`
}

// CouponsUpdateCollectionParams defines the request payload: Update a coupon collection by id.
type CouponsUpdateCollectionParams struct {
	// DefaultCoupon maps to "defaultCoupon": A default coupon to be used in case there are no coupons left.
	DefaultCoupon string `json:"defaultCoupon,omitzero"`
	// ExpirationDate maps to "expirationDate": Specify an expiration date for the coupon collection in RFC3339 format.
	ExpirationDate string `json:"expirationDate,omitzero"`
	// RemainingCouponsAlert maps to "remainingCouponsAlert": Send a notification alert (email) when the remaining coupons count is equal or fall bellow this number.
	RemainingCouponsAlert *int64 `json:"remainingCouponsAlert,omitzero"`
	// RemainingDaysAlert maps to "remainingDaysAlert": Send a notification alert (email) when the remaining days until the expiration date are equal or fall bellow this number.
	RemainingDaysAlert *int64 `json:"remainingDaysAlert,omitzero"`
}

// CouponsUpdateCollectionResult defines the API response data: Update a coupon collection by id.
type CouponsUpdateCollectionResult struct {
	// DefaultCoupon maps to "defaultCoupon": The default coupon of the collection.
	DefaultCoupon string `json:"defaultCoupon"`
	// ID maps to "id": The id of the collection.
	ID string `json:"id"`
	// Name maps to "name": The name of the collection.
	Name string `json:"name"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasCouponsUpdateCollectionResult prevents recursion during JSON marshaling and unmarshaling.
type aliasCouponsUpdateCollectionResult CouponsUpdateCollectionResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *CouponsUpdateCollectionResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasCouponsUpdateCollectionResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = CouponsUpdateCollectionResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v CouponsUpdateCollectionResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasCouponsUpdateCollectionResult(v), v.Extra)
}

// CouponsCreateParams defines the request payload: Create coupons for a coupon collection.
type CouponsCreateParams struct {
	// CollectionID maps to "collectionId": The id of the coupon collection for which the coupons will be created.
	CollectionID string `json:"collectionId"`
	// Coupons holds the "coupons" field value.
	Coupons []string `json:"coupons"`
}

// ConversionSourceMetrics defines the API response data: Schema for ConversionSourceMetrics.
type ConversionSourceMetrics struct {
	// AverageBasket holds the "averageBasket" field value.
	AverageBasket Decimal `json:"averageBasket"`
	// ConversionSource holds the "conversionSource" field value.
	ConversionSource string `json:"conversionSource"`
	// ID holds the "id" field value.
	ID Decimal `json:"id"`
	// OrdersCount holds the "ordersCount" field value.
	OrdersCount Decimal `json:"ordersCount"`
	// Revenue holds the "revenue" field value.
	Revenue Decimal `json:"revenue"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasConversionSourceMetrics prevents recursion during JSON marshaling and unmarshaling.
type aliasConversionSourceMetrics ConversionSourceMetrics

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *ConversionSourceMetrics) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasConversionSourceMetrics
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = ConversionSourceMetrics(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v ConversionSourceMetrics) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasConversionSourceMetrics(v), v.Extra)
}

// EcommerceGetAttributionMetricsResultTotals defines the API response data: Attribution list aggregated totals.
type EcommerceGetAttributionMetricsResultTotals struct {
	// AverageBasket holds the "averageBasket" field value.
	AverageBasket Decimal `json:"averageBasket"`
	// OrdersCount holds the "ordersCount" field value.
	OrdersCount Decimal `json:"ordersCount"`
	// Revenue holds the "revenue" field value.
	Revenue Decimal `json:"revenue"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasEcommerceGetAttributionMetricsResultTotals prevents recursion during JSON marshaling and unmarshaling.
type aliasEcommerceGetAttributionMetricsResultTotals EcommerceGetAttributionMetricsResultTotals

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *EcommerceGetAttributionMetricsResultTotals) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasEcommerceGetAttributionMetricsResultTotals
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = EcommerceGetAttributionMetricsResultTotals(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v EcommerceGetAttributionMetricsResultTotals) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasEcommerceGetAttributionMetricsResultTotals(v), v.Extra)
}

// EcommerceGetAttributionMetricsResult defines the API response data: Get attribution metrics for one or more Brevo campaigns or workflows.
type EcommerceGetAttributionMetricsResult struct {
	// Results maps to "results": List of conversion attribution metrics.
	Results []ConversionSourceMetrics `json:"results"`
	// Totals maps to "totals": Attribution list aggregated totals.
	Totals EcommerceGetAttributionMetricsResultTotals `json:"totals"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasEcommerceGetAttributionMetricsResult prevents recursion during JSON marshaling and unmarshaling.
type aliasEcommerceGetAttributionMetricsResult EcommerceGetAttributionMetricsResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *EcommerceGetAttributionMetricsResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasEcommerceGetAttributionMetricsResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = EcommerceGetAttributionMetricsResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v EcommerceGetAttributionMetricsResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasEcommerceGetAttributionMetricsResult(v), v.Extra)
}

// EcommerceGetSourceMetricsResult defines the API response data: Get detailed attribution metrics for a single Brevo campaign or workflow.
type EcommerceGetSourceMetricsResult struct {
	// AverageBasket holds the "averageBasket" field value.
	AverageBasket Decimal `json:"averageBasket"`
	// ConversionSource holds the "conversionSource" field value.
	ConversionSource string `json:"conversionSource"`
	// ID holds the "id" field value.
	ID Decimal `json:"id"`
	// OrdersCount holds the "ordersCount" field value.
	OrdersCount Decimal `json:"ordersCount"`
	// Revenue holds the "revenue" field value.
	Revenue Decimal `json:"revenue"`
	// NewCustomersCount holds the "newCustomersCount" field value.
	NewCustomersCount Decimal `json:"newCustomersCount"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasEcommerceGetSourceMetricsResult prevents recursion during JSON marshaling and unmarshaling.
type aliasEcommerceGetSourceMetricsResult EcommerceGetSourceMetricsResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *EcommerceGetSourceMetricsResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasEcommerceGetSourceMetricsResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = EcommerceGetSourceMetricsResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v EcommerceGetSourceMetricsResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasEcommerceGetSourceMetricsResult(v), v.Extra)
}

// EcommerceGetSourceProductsResultProductItem holds structured API response data with 8 typed fields.
type EcommerceGetSourceProductsResultProductItem struct {
	// ID holds the "id" field value.
	ID string `json:"id"`
	// ImageURL holds the "imageUrl" field value.
	ImageURL string `json:"imageUrl,omitzero"`
	// Name holds the "name" field value.
	Name string `json:"name,omitzero"`
	// OrdersCount holds the "ordersCount" field value.
	OrdersCount int64 `json:"ordersCount,omitzero"`
	// Price holds the "price" field value.
	Price Decimal `json:"price,omitzero"`
	// Revenue holds the "revenue" field value.
	Revenue Decimal `json:"revenue,omitzero"`
	// SKU holds the "sku" field value.
	SKU string `json:"sku,omitzero"`
	// URL holds the "url" field value.
	URL string `json:"url,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasEcommerceGetSourceProductsResultProductItem prevents recursion during JSON marshaling and unmarshaling.
type aliasEcommerceGetSourceProductsResultProductItem EcommerceGetSourceProductsResultProductItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *EcommerceGetSourceProductsResultProductItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasEcommerceGetSourceProductsResultProductItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = EcommerceGetSourceProductsResultProductItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v EcommerceGetSourceProductsResultProductItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasEcommerceGetSourceProductsResultProductItem(v), v.Extra)
}

// EcommerceGetSourceProductsResult defines the API response data: Get attributed product sales for a single Brevo campaign or workflow.
type EcommerceGetSourceProductsResult struct {
	// Products maps to "products": List of attributed products.
	Products []EcommerceGetSourceProductsResultProductItem `json:"products"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasEcommerceGetSourceProductsResult prevents recursion during JSON marshaling and unmarshaling.
type aliasEcommerceGetSourceProductsResult EcommerceGetSourceProductsResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *EcommerceGetSourceProductsResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasEcommerceGetSourceProductsResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = EcommerceGetSourceProductsResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v EcommerceGetSourceProductsResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasEcommerceGetSourceProductsResult(v), v.Extra)
}

// EcommerceGetDisplayCurrencyResult defines the API response data: Get the ISO 4217 compliant display currency code for your Brevo account.
type EcommerceGetDisplayCurrencyResult struct {
	// Code maps to "code": ISO 4217 compliant display currency code.
	Code string `json:"code"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasEcommerceGetDisplayCurrencyResult prevents recursion during JSON marshaling and unmarshaling.
type aliasEcommerceGetDisplayCurrencyResult EcommerceGetDisplayCurrencyResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *EcommerceGetDisplayCurrencyResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasEcommerceGetDisplayCurrencyResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = EcommerceGetDisplayCurrencyResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v EcommerceGetDisplayCurrencyResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasEcommerceGetDisplayCurrencyResult(v), v.Extra)
}

// EcommerceSetDisplayCurrencyParams defines the request payload: Set the ISO 4217 compliant display currency code for your Brevo account.
type EcommerceSetDisplayCurrencyParams struct {
	// Code maps to "code": ISO 4217 compliant display currency code.
	Code string `json:"code"`
}

// OrderSummaryBilling holds structured API response data with 8 typed fields.
type OrderSummaryBilling struct {
	// Address holds the "address" field value.
	Address string `json:"address,omitzero"`
	// City holds the "city" field value.
	City string `json:"city,omitzero"`
	// Country holds the "country" field value.
	Country string `json:"country,omitzero"`
	// CountryCode holds the "countryCode" field value.
	CountryCode string `json:"countryCode,omitzero"`
	// PaymentMethod holds the "paymentMethod" field value.
	PaymentMethod string `json:"paymentMethod,omitzero"`
	// Phone holds the "phone" field value.
	Phone int64 `json:"phone,omitzero"`
	// PostCode holds the "postCode" field value.
	PostCode int64 `json:"postCode,omitzero"`
	// Region holds the "region" field value.
	Region string `json:"region,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasOrderSummaryBilling prevents recursion during JSON marshaling and unmarshaling.
type aliasOrderSummaryBilling OrderSummaryBilling

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *OrderSummaryBilling) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasOrderSummaryBilling
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = OrderSummaryBilling(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v OrderSummaryBilling) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasOrderSummaryBilling(v), v.Extra)
}

// OrderSummaryIdentifiers holds structured API response data with 2 typed fields.
type OrderSummaryIdentifiers struct {
	// ExtID holds the "ext_id" field value.
	ExtID string `json:"ext_id,omitzero"`
	// LoyaltySubscriptionID holds the "loyalty_subscription_id" field value.
	LoyaltySubscriptionID string `json:"loyalty_subscription_id,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasOrderSummaryIdentifiers prevents recursion during JSON marshaling and unmarshaling.
type aliasOrderSummaryIdentifiers OrderSummaryIdentifiers

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *OrderSummaryIdentifiers) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasOrderSummaryIdentifiers
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = OrderSummaryIdentifiers(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v OrderSummaryIdentifiers) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasOrderSummaryIdentifiers(v), v.Extra)
}

// OrderSummaryProductItem holds structured API response data with 5 typed fields.
type OrderSummaryProductItem struct {
	// Price holds the "price" field value.
	Price int64 `json:"price,omitzero"`
	// ProductID holds the "productId" field value.
	ProductID int64 `json:"productId,omitzero"`
	// Quantity holds the "quantity" field value.
	Quantity int64 `json:"quantity,omitzero"`
	// QuantityFloat holds the "quantityFloat" field value.
	QuantityFloat int64 `json:"quantityFloat,omitzero"`
	// VariantID holds the "variantId" field value.
	VariantID string `json:"variantId,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasOrderSummaryProductItem prevents recursion during JSON marshaling and unmarshaling.
type aliasOrderSummaryProductItem OrderSummaryProductItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *OrderSummaryProductItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasOrderSummaryProductItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = OrderSummaryProductItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v OrderSummaryProductItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasOrderSummaryProductItem(v), v.Extra)
}

// OrderSummary holds structured API response data with 12 typed fields.
type OrderSummary struct {
	// Amount holds the "amount" field value.
	Amount int64 `json:"amount,omitzero"`
	// Billing holds the "billing" field value.
	Billing *OrderSummaryBilling `json:"billing,omitzero"`
	// ContactID holds the "contact_id" field value.
	ContactID int64 `json:"contact_id,omitzero"`
	// Coupons holds the "coupons" field value.
	Coupons []string `json:"coupons,omitzero"`
	// CreatedAt holds the "createdAt" field value.
	CreatedAt string `json:"createdAt,omitzero"`
	// Email holds the "email" field value.
	Email string `json:"email,omitzero"`
	// ID holds the "id" field value.
	ID string `json:"id,omitzero"`
	// Identifiers holds the "identifiers" field value.
	Identifiers *OrderSummaryIdentifiers `json:"identifiers,omitzero"`
	// Products holds the "products" field value.
	Products []OrderSummaryProductItem `json:"products,omitzero"`
	// Status holds the "status" field value.
	Status string `json:"status,omitzero"`
	// StoreID holds the "storeId" field value.
	StoreID string `json:"storeId,omitzero"`
	// UpdatedAt holds the "updatedAt" field value.
	UpdatedAt string `json:"updatedAt,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasOrderSummary prevents recursion during JSON marshaling and unmarshaling.
type aliasOrderSummary OrderSummary

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *OrderSummary) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasOrderSummary
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = OrderSummary(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v OrderSummary) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasOrderSummary(v), v.Extra)
}

// OrderList defines the API response data: Get order details.
type OrderList struct {
	// Count holds the "count" field value.
	Count int64 `json:"count,omitzero"`
	// Orders holds the "orders" field value.
	Orders []OrderSummary `json:"orders,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasOrderList prevents recursion during JSON marshaling and unmarshaling.
type aliasOrderList OrderList

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *OrderList) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasOrderList
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = OrderList(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v OrderList) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasOrderList(v), v.Extra)
}

// OrderParamsBilling defines the request payload: Billing details of an order.
type OrderParamsBilling struct {
	// Address maps to "address": Full billing address.
	Address string `json:"address,omitzero"`
	// City maps to "city": Exact city of the address.
	City string `json:"city,omitzero"`
	// Country maps to "country": Billing country name.
	Country string `json:"country,omitzero"`
	// CountryCode maps to "countryCode": Billing country 2-letter ISO code.
	CountryCode string `json:"countryCode,omitzero"`
	// PaymentMethod maps to "paymentMethod": How the visitor will pay for the item(s), e.g.
	PaymentMethod string `json:"paymentMethod,omitzero"`
	// Phone maps to "phone": Billing phone number.
	Phone string `json:"phone,omitzero"`
	// PostCode maps to "postCode": Postcode for delivery and billing.
	PostCode string `json:"postCode,omitzero"`
	// Region maps to "region": Exact region (state/province) for delivery and billing.
	Region string `json:"region,omitzero"`
}

// OrderParamsIdentifiers defines the request payload: Identifies the contact associated with the order.
type OrderParamsIdentifiers struct {
	// EmailID maps to "email_id": Email of the contact associated with the order.
	EmailID string `json:"email_id,omitzero"`
	// ExtID maps to "ext_id": ext_id associated with the order.
	ExtID string `json:"ext_id,omitzero"`
	// LoyaltySubscriptionID maps to "loyalty_subscription_id": loyalty_subscription_id associated with the order.
	LoyaltySubscriptionID string `json:"loyalty_subscription_id,omitzero"`
	// PhoneID maps to "phone_id": Phone number of the contact associated with the order.
	PhoneID string `json:"phone_id,omitzero"`
}

// OrderParamsProductItem defines the request payload: Details for the Products in an order.
type OrderParamsProductItem struct {
	// Price maps to "price": The price of a unit of product.
	Price Decimal `json:"price"`
	// ProductID maps to "productId": ID of the product.
	ProductID string `json:"productId"`
	// VariantID maps to "variantId": Product ID of the red color shirts.
	VariantID string `json:"variantId,omitzero"`
	// Quantity maps to "quantity": **Required if quantityFloat is empty.** Number of product units added to the cart (whole numbers only, e.g., 10)
	Quantity *int64 `json:"quantity,omitzero"`
	// QuantityFloat maps to "quantityFloat": **Required if quantity is empty.** Number of product units added to the cart(supports decimals, e.g., 20.52)
	QuantityFloat Decimal `json:"quantityFloat,omitzero"`
}

// OrderParams defines the request payload: Managing the status of the order.
type OrderParams struct {
	// Amount maps to "amount": Total amount of the order, including all shipping expenses, tax and the price of items.
	Amount Decimal `json:"amount"`
	// Billing maps to "billing": Billing details of an order.
	Billing *OrderParamsBilling `json:"billing,omitzero"`
	// Coupons maps to "coupons": Coupons applied to the order.
	Coupons []string `json:"coupons,omitzero"`
	// CreatedAt maps to "createdAt": Event occurrence UTC date-time (YYYY-MM-DDTHH:mm:ssZ), when order is actually created.
	CreatedAt string `json:"createdAt"`
	// ID maps to "id": Unique ID of the order.
	ID string `json:"id"`
	// Identifiers maps to "identifiers": Identifies the contact associated with the order.
	Identifiers *OrderParamsIdentifiers `json:"identifiers,omitzero"`
	// MetaInfo maps to "metaInfo": Meta data of order to store additional detail such as custom message, customer type, source.
	MetaInfo map[string]json.RawMessage `json:"metaInfo,omitzero"`
	// Products holds the "products" field value.
	Products []OrderParamsProductItem `json:"products"`
	// Status maps to "status": State of the order.
	Status string `json:"status"`
	// StoreID maps to "storeId": ID of store where the order is placed.
	StoreID string `json:"storeId,omitzero"`
	// UpdatedAt maps to "updatedAt": Event updated UTC date-time (YYYY-MM-DDTHH:mm:ssZ), when the status of the order is actually changed/updated.
	UpdatedAt string `json:"updatedAt"`
}

// EcommerceCreateOrdersBatchParams defines the request payload: Create orders in batch.
type EcommerceCreateOrdersBatchParams struct {
	// Historical maps to "historical": Defines whether you want your orders to be considered as live data or as historical data (import of past data, synchronising data).
	Historical *bool `json:"historical,omitzero"`
	// NotifyURL maps to "notifyUrl": Webhook URL to receive the status of the batch request.
	NotifyURL string `json:"notifyUrl,omitzero"`
	// Orders maps to "orders": array of order objects.
	Orders []OrderParams `json:"orders"`
}

// EcommerceCreateOrdersBatchResult defines the API response data: Create orders in batch.
type EcommerceCreateOrdersBatchResult struct {
	// BatchID maps to "batchId": Batch ID of the request.
	BatchID Decimal `json:"batchId"`
	// Count maps to "count": Number of orders.
	Count int64 `json:"count,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasEcommerceCreateOrdersBatchResult prevents recursion during JSON marshaling and unmarshaling.
type aliasEcommerceCreateOrdersBatchResult EcommerceCreateOrdersBatchResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *EcommerceCreateOrdersBatchResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasEcommerceCreateOrdersBatchResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = EcommerceCreateOrdersBatchResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v EcommerceCreateOrdersBatchResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasEcommerceCreateOrdersBatchResult(v), v.Extra)
}

// CartParams defines the request payload: Specify the payment currency and amount.
type CartParams struct {
	// Currency maps to "currency": Currency code for the payment amount.
	Currency string `json:"currency"`
	// SpecificAmount maps to "specificAmount": Payment amount, in cents.
	SpecificAmount int64 `json:"specificAmount"`
}

// ConfigurationParams defines the request payload: Optional.
type ConfigurationParams struct {
	// CustomSuccessURL maps to "customSuccessUrl": Absolute URL of the custom success page.
	CustomSuccessURL string `json:"customSuccessUrl"`
}

// NotificationParams defines the request payload: Optional.
type NotificationParams struct {
	// Channel maps to "channel": Channel used to send the notifications.
	Channel string `json:"channel"`
	// Text maps to "text": Use this field if you want to give more context to your contact about the payment request.
	Text string `json:"text"`
}

// PaymentsCreateParams defines the request payload: Create a payment request.
type PaymentsCreateParams struct {
	// Cart maps to "cart": Specify the payment currency and amount.
	Cart CartParams `json:"cart"`
	// Configuration maps to "configuration": Optional.
	Configuration *ConfigurationParams `json:"configuration,omitzero"`
	// ContactID maps to "contactId": Brevo ID of the contact requested to pay.
	ContactID int64 `json:"contactId"`
	// Description maps to "description": Description of payment request.
	Description string `json:"description,omitzero"`
	// Notification maps to "notification": Optional.
	Notification *NotificationParams `json:"notification,omitzero"`
	// Reference maps to "reference": Reference of the payment request, it will appear on the payment page.
	Reference string `json:"reference"`
}

// PaymentsCreateResult defines the API response data: Create a payment request.
type PaymentsCreateResult struct {
	// ID maps to "id": ID of the object created.
	ID int64 `json:"id"`
	// URL maps to "url": URL of the payment request created.
	URL string `json:"url,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasPaymentsCreateResult prevents recursion during JSON marshaling and unmarshaling.
type aliasPaymentsCreateResult PaymentsCreateResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *PaymentsCreateResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasPaymentsCreateResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = PaymentsCreateResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v PaymentsCreateResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasPaymentsCreateResult(v), v.Extra)
}

// Cart defines the API response data: Specify the payment currency and amount.
type Cart struct {
	// Currency maps to "currency": Currency code for the payment amount.
	Currency string `json:"currency"`
	// SpecificAmount maps to "specificAmount": Payment amount, in cents.
	SpecificAmount int64 `json:"specificAmount"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasCart prevents recursion during JSON marshaling and unmarshaling.
type aliasCart Cart

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *Cart) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasCart
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = Cart(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v Cart) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasCart(v), v.Extra)
}

// Configuration defines the API response data: Optional.
type Configuration struct {
	// CustomSuccessURL maps to "customSuccessUrl": Absolute URL of the custom success page.
	CustomSuccessURL string `json:"customSuccessUrl"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasConfiguration prevents recursion during JSON marshaling and unmarshaling.
type aliasConfiguration Configuration

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *Configuration) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasConfiguration
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = Configuration(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v Configuration) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasConfiguration(v), v.Extra)
}

// Notification defines the API response data: Optional.
type Notification struct {
	// Channel maps to "channel": Channel used to send the notifications.
	Channel string `json:"channel"`
	// Text maps to "text": Use this field if you want to give more context to your contact about the payment request.
	Text string `json:"text"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasNotification prevents recursion during JSON marshaling and unmarshaling.
type aliasNotification Notification

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *Notification) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasNotification
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = Notification(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v Notification) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasNotification(v), v.Extra)
}

// PaymentsGetResult defines the API response data: Get payment request details.
type PaymentsGetResult struct {
	// Cart maps to "cart": Specify the payment currency and amount.
	Cart Cart `json:"cart"`
	// Configuration maps to "configuration": Optional.
	Configuration *Configuration `json:"configuration,omitzero"`
	// ContactID maps to "contactId": Brevo ID of the contact requested to pay.
	ContactID int64 `json:"contactId,omitzero"`
	// Notification maps to "notification": Optional.
	Notification Notification `json:"notification"`
	// NumberOfRemindersSent maps to "numberOfRemindersSent": number of reminders sent.
	NumberOfRemindersSent int64 `json:"numberOfRemindersSent,omitzero"`
	// Reference maps to "reference": Reference of the payment request, it will appear on the payment page.
	Reference string `json:"reference"`
	// Status maps to "status": Status of the payment request.
	Status string `json:"status"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasPaymentsGetResult prevents recursion during JSON marshaling and unmarshaling.
type aliasPaymentsGetResult PaymentsGetResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *PaymentsGetResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasPaymentsGetResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = PaymentsGetResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v PaymentsGetResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasPaymentsGetResult(v), v.Extra)
}

// Product holds structured API response data with 19 typed fields.
type Product struct {
	// Brand maps to "brand": Brand of the product.
	Brand string `json:"brand,omitzero"`
	// Categories maps to "categories": Category ID-s of the product.
	Categories []string `json:"categories,omitzero"`
	// CreatedAt maps to "createdAt": Creation UTC date-time of the product (YYYY-MM-DDTHH:mm:ss.SSSZ)
	CreatedAt string `json:"createdAt"`
	// Description maps to "description": Description of the product.
	Description string `json:"description,omitzero"`
	// ID maps to "id": Product ID for which you requested the details.
	ID string `json:"id"`
	// ImageURL maps to "imageUrl": Absolute URL to the cover image of the product.
	ImageURL string `json:"imageUrl,omitzero"`
	// IsDeleted maps to "isDeleted": Product deleted from the shop's database but not from Brevo.
	IsDeleted bool `json:"isDeleted,omitzero"`
	// MetaInfo maps to "metaInfo": Meta data of product such as description, vendor, producer, stock level, etc.
	MetaInfo map[string]any `json:"metaInfo,omitzero"`
	// ModifiedAt maps to "modifiedAt": Last modification UTC date-time of the product (YYYY-MM-DDTHH:mm:ss.SSSZ)
	ModifiedAt string `json:"modifiedAt"`
	// Name maps to "name": Name of the product for which you requested the details.
	Name string `json:"name"`
	// ParentID maps to "parentId": Parent product id of the product.
	ParentID string `json:"parentId,omitzero"`
	// Price maps to "price": Price of the product.
	Price Decimal `json:"price,omitzero"`
	// AlternativePrice maps to "alternativePrice": Alternative price of the product.
	AlternativePrice Decimal `json:"alternativePrice,omitzero"`
	// S3Original maps to "s3Original": S3 url of original image.
	S3Original string `json:"s3Original,omitzero"`
	// S3ThumbAnalytics maps to "s3ThumbAnalytics": S3 thumbnail url of original image in 120x120 dimension for analytics section.
	S3ThumbAnalytics string `json:"s3ThumbAnalytics"`
	// S3ThumbEditor maps to "s3ThumbEditor": S3 thumbnail url of original image in 600x400 dimension for editor section.
	S3ThumbEditor string `json:"s3ThumbEditor"`
	// SKU maps to "sku": Product identifier from the shop.
	SKU string `json:"sku,omitzero"`
	// Stock maps to "stock": Current stock value of the product from the shop's database.
	Stock Decimal `json:"stock,omitzero"`
	// URL maps to "url": URL to the product.
	URL string `json:"url,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasProduct prevents recursion during JSON marshaling and unmarshaling.
type aliasProduct Product

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *Product) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasProduct
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = Product(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v Product) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasProduct(v), v.Extra)
}

// EcommerceListProductsResult defines the API response data: Return all your products.
type EcommerceListProductsResult struct {
	// Count maps to "count": Number of products.
	Count int64 `json:"count"`
	// Products holds the "products" field value.
	Products []Product `json:"products"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasEcommerceListProductsResult prevents recursion during JSON marshaling and unmarshaling.
type aliasEcommerceListProductsResult EcommerceListProductsResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *EcommerceListProductsResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasEcommerceListProductsResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = EcommerceListProductsResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v EcommerceListProductsResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasEcommerceListProductsResult(v), v.Extra)
}

// EcommerceUpsertProductParams defines the request payload: Create/Update a product.
type EcommerceUpsertProductParams struct {
	// Brand maps to "brand": Brand of the product.
	Brand string `json:"brand,omitzero"`
	// Categories maps to "categories": Category ID-s of the product.
	Categories []string `json:"categories,omitzero"`
	// DeletedAt maps to "deletedAt": UTC date-time (YYYY-MM-DDTHH:mm:ss.SSSZ) of the product deleted from the shop's database.
	DeletedAt string `json:"deletedAt,omitzero"`
	// Description maps to "description": Description of the product.
	Description string `json:"description,omitzero"`
	// ID maps to "id": Product ID for which you requested the details.
	ID string `json:"id"`
	// ImageURL maps to "imageUrl": Absolute URL to the cover image of the product.
	ImageURL string `json:"imageUrl,omitzero"`
	// IsDeleted maps to "isDeleted": product deleted from the shop's database.
	IsDeleted *bool `json:"isDeleted,omitzero"`
	// MetaInfo maps to "metaInfo": Meta data of product such as description, vendor, producer, stock level.
	MetaInfo map[string]json.RawMessage `json:"metaInfo,omitzero"`
	// Name maps to "name": **Mandatory in case of creation**.
	Name string `json:"name"`
	// ParentID maps to "parentId": Parent product id of the product.
	ParentID string `json:"parentId,omitzero"`
	// Price maps to "price": Price of the product.
	Price Decimal `json:"price,omitzero"`
	// AlternativePrice maps to "alternativePrice": Alternative price of the product.
	AlternativePrice Decimal `json:"alternativePrice,omitzero"`
	// SKU maps to "sku": Product identifier from the shop.
	SKU string `json:"sku,omitzero"`
	// Stock maps to "stock": Current stock value of the product from the shop's database.
	Stock Decimal `json:"stock,omitzero"`
	// UpdateEnabled maps to "updateEnabled": Facilitate to update the existing product in the same request (updateEnabled = true)
	UpdateEnabled *bool `json:"updateEnabled,omitzero"`
	// URL maps to "url": URL to the product.
	URL string `json:"url,omitzero"`
}

// EcommerceUpsertProductsBatchParamsProductItem holds structured request payload with 15 typed fields.
type EcommerceUpsertProductsBatchParamsProductItem struct {
	// Brand maps to "brand": Brand of the product.
	Brand string `json:"brand,omitzero"`
	// Categories maps to "categories": Category ID-s of the product.
	Categories []string `json:"categories,omitzero"`
	// DeletedAt maps to "deletedAt": UTC date-time (YYYY-MM-DDTHH:mm:ss.SSSZ) of the product deleted from the shop's database.
	DeletedAt string `json:"deletedAt,omitzero"`
	// Description maps to "description": Description of the product.
	Description string `json:"description,omitzero"`
	// ID maps to "id": Product ID for which you requested the details.
	ID string `json:"id"`
	// ImageURL maps to "imageUrl": Absolute URL to the cover image of the product.
	ImageURL string `json:"imageUrl,omitzero"`
	// IsDeleted maps to "isDeleted": product deleted from the shop's database.
	IsDeleted *bool `json:"isDeleted,omitzero"`
	// MetaInfo maps to "metaInfo": Meta data of product such as description, vendor, producer, stock level.
	MetaInfo map[string]json.RawMessage `json:"metaInfo,omitzero"`
	// Name maps to "name": **Mandatory in case of creation**.
	Name string `json:"name"`
	// ParentID maps to "parentId": Parent product id of the product.
	ParentID string `json:"parentId,omitzero"`
	// Price maps to "price": Price of the product.
	Price Decimal `json:"price,omitzero"`
	// AlternativePrice maps to "alternativePrice": Alternative price of the product.
	AlternativePrice Decimal `json:"alternativePrice,omitzero"`
	// SKU maps to "sku": Product identifier from the shop.
	SKU string `json:"sku,omitzero"`
	// Stock maps to "stock": Current stock value of the product from the shop's database.
	Stock Decimal `json:"stock,omitzero"`
	// URL maps to "url": URL to the product.
	URL string `json:"url,omitzero"`
}

// EcommerceUpsertProductsBatchParams defines the request payload: Create products in batch.
type EcommerceUpsertProductsBatchParams struct {
	// Products maps to "products": array of products objects.
	Products []EcommerceUpsertProductsBatchParamsProductItem `json:"products"`
	// UpdateEnabled maps to "updateEnabled": Facilitate to update the existing products in the same request (updateEnabled = true)
	UpdateEnabled *bool `json:"updateEnabled,omitzero"`
}

// EcommerceCreateProductParamsContactIdentifiers holds structured request payload with 3 typed fields.
type EcommerceCreateProductParamsContactIdentifiers struct {
	// Email maps to "email": Email address of the contact.
	Email string `json:"email,omitzero"`
	// ExtID maps to "ext_id": Contact ID in your system.
	ExtID string `json:"ext_id,omitzero"`
	// SMS maps to "sms": Sms of the contact.
	SMS string `json:"sms,omitzero"`
}

// EcommerceCreateProductAlertParams defines the request payload: Create a product alert for a contact.
type EcommerceCreateProductAlertParams struct {
	// ContactIdentifiers holds the "contactIdentifiers" field value.
	ContactIdentifiers *EcommerceCreateProductParamsContactIdentifiers `json:"contactIdentifiers,omitzero"`
}

// WishlistItem defines the API response data: Schema for wishlistItem.
type WishlistItem struct {
	// AddedAt maps to "addedAt": UTC date-time (YYYY-MM-DDTHH:mm:ssZ) when the product was added to the wishlist.
	AddedAt string `json:"addedAt,omitzero"`
	// ProductID maps to "productId": Product ID as saved in the shop.
	ProductID string `json:"productId"`
	// Quantity maps to "quantity": Wished quantity.
	Quantity int64 `json:"quantity,omitzero"`
	// VariantID maps to "variantId": ID of the wished variant, as saved in the shop.
	VariantID string `json:"variantId,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasWishlistItem prevents recursion during JSON marshaling and unmarshaling.
type aliasWishlistItem WishlistItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *WishlistItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasWishlistItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = WishlistItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v WishlistItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasWishlistItem(v), v.Extra)
}

// EcommerceListWishlistsResultWishlistItem holds structured API response data with 5 typed fields.
type EcommerceListWishlistsResultWishlistItem struct {
	// ID maps to "id": Wishlist ID as saved in the shop.
	ID string `json:"id,omitzero"`
	// Items holds the "items" field value.
	Items []WishlistItem `json:"items,omitzero"`
	// Name holds the "name" field value.
	Name string `json:"name,omitzero"`
	// StoreID holds the "storeId" field value.
	StoreID string `json:"storeId,omitzero"`
	// UpdatedAt holds the "updatedAt" field value.
	UpdatedAt string `json:"updatedAt,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasEcommerceListWishlistsResultWishlistItem prevents recursion during JSON marshaling and unmarshaling.
type aliasEcommerceListWishlistsResultWishlistItem EcommerceListWishlistsResultWishlistItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *EcommerceListWishlistsResultWishlistItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasEcommerceListWishlistsResultWishlistItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = EcommerceListWishlistsResultWishlistItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v EcommerceListWishlistsResultWishlistItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasEcommerceListWishlistsResultWishlistItem(v), v.Extra)
}

// EcommerceListWishlistsResult defines the API response data: Return the wishlists of a contact.
type EcommerceListWishlistsResult struct {
	// Count maps to "count": Number of wishlists of the contact.
	Count int64 `json:"count,omitzero"`
	// Wishlists holds the "wishlists" field value.
	Wishlists []EcommerceListWishlistsResultWishlistItem `json:"wishlists,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasEcommerceListWishlistsResult prevents recursion during JSON marshaling and unmarshaling.
type aliasEcommerceListWishlistsResult EcommerceListWishlistsResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *EcommerceListWishlistsResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasEcommerceListWishlistsResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = EcommerceListWishlistsResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v EcommerceListWishlistsResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasEcommerceListWishlistsResult(v), v.Extra)
}

// WishlistContactIdentifiersParams defines the request payload: Identifiers of the contact who owns the wishlist.
type WishlistContactIdentifiersParams struct {
	// EmailID maps to "email_id": Email address of the contact.
	EmailID string `json:"email_id,omitzero"`
	// ExtID maps to "ext_id": Contact ID in your system.
	ExtID string `json:"ext_id,omitzero"`
	// PhoneID maps to "phone_id": Phone number of the contact, with country code.
	PhoneID string `json:"phone_id,omitzero"`
}

// WishlistItemParams defines the request payload: Schema for wishlistItem.
type WishlistItemParams struct {
	// AddedAt maps to "addedAt": UTC date-time (YYYY-MM-DDTHH:mm:ssZ) when the product was added to the wishlist.
	AddedAt string `json:"addedAt,omitzero"`
	// ProductID maps to "productId": Product ID as saved in the shop.
	ProductID string `json:"productId"`
	// Quantity maps to "quantity": Wished quantity.
	Quantity *int64 `json:"quantity,omitzero"`
	// VariantID maps to "variantId": ID of the wished variant, as saved in the shop.
	VariantID string `json:"variantId,omitzero"`
}

// EcommerceUpsertWishlistsParamsWishlistItem holds structured request payload with 7 typed fields.
type EcommerceUpsertWishlistsParamsWishlistItem struct {
	// ID maps to "id": Wishlist ID as saved in the shop.
	ID string `json:"id"`
	// Historical maps to "historical": Set to `true` when importing past data, so that no `wishlist_item_added` or `wishlist_item_removed` event is generated.
	Historical *bool `json:"historical,omitzero"`
	// Identifiers maps to "identifiers": Identifiers of the contact who owns the wishlist.
	Identifiers WishlistContactIdentifiersParams `json:"identifiers"`
	// Items maps to "items": Complete list of the products in the wishlist (maximum 500).
	Items []WishlistItemParams `json:"items,omitzero"`
	// Name maps to "name": Name of the wishlist.
	Name string `json:"name"`
	// StoreID maps to "storeId": ID of the store the wishlist belongs to.
	StoreID string `json:"storeId,omitzero"`
	// UpdatedAt maps to "updatedAt": UTC date-time (YYYY-MM-DDTHH:mm:ssZ) of the last change of the wishlist in the shop.
	UpdatedAt string `json:"updatedAt,omitzero"`
}

// EcommerceUpsertWishlistsBatchParams defines the request payload: Create or replace wishlists in batch.
type EcommerceUpsertWishlistsBatchParams struct {
	// Wishlists maps to "wishlists": Array of wishlists (1 to 100)
	Wishlists []EcommerceUpsertWishlistsParamsWishlistItem `json:"wishlists"`
}

// WishlistParams defines the request payload: Create or replace a wishlist.
type WishlistParams struct {
	// Historical maps to "historical": Set to `true` when importing past data, so that no `wishlist_item_added` or `wishlist_item_removed` event is generated.
	Historical *bool `json:"historical,omitzero"`
	// Identifiers maps to "identifiers": Identifiers of the contact who owns the wishlist.
	Identifiers WishlistContactIdentifiersParams `json:"identifiers"`
	// Items maps to "items": Complete list of the products in the wishlist (maximum 500).
	Items []WishlistItemParams `json:"items,omitzero"`
	// Name maps to "name": Name of the wishlist.
	Name string `json:"name"`
	// StoreID maps to "storeId": ID of the store the wishlist belongs to.
	StoreID string `json:"storeId,omitzero"`
	// UpdatedAt maps to "updatedAt": UTC date-time (YYYY-MM-DDTHH:mm:ssZ) of the last change of the wishlist in the shop.
	UpdatedAt string `json:"updatedAt,omitzero"`
}

// EcommerceAddWishlistItemParams defines the request payload: Add a product to a wishlist.
type EcommerceAddWishlistItemParams struct {
	// AddedAt maps to "addedAt": UTC date-time (YYYY-MM-DDTHH:mm:ssZ) when the product was added to the wishlist.
	AddedAt string `json:"addedAt,omitzero"`
	// ProductID maps to "productId": Product ID as saved in the shop.
	ProductID string `json:"productId"`
	// Quantity maps to "quantity": Wished quantity.
	Quantity *int64 `json:"quantity,omitzero"`
	// VariantID maps to "variantId": ID of the wished variant, as saved in the shop.
	VariantID string `json:"variantId,omitzero"`
	// Identifiers maps to "identifiers": Identifiers of the contact who owns the wishlist.
	Identifiers WishlistContactIdentifiersParams `json:"identifiers"`
	// Name maps to "name": Name of the wishlist.
	Name string `json:"name,omitzero"`
	// StoreID maps to "storeId": ID of the store the wishlist belongs to.
	StoreID string `json:"storeId,omitzero"`
}

// EventListEventItem holds structured API response data with 7 typed fields.
type EventListEventItem struct {
	// ContactID maps to "contact_id": Contact ID associated with the event.
	ContactID int64 `json:"contact_id,omitzero"`
	// EventDate maps to "event_date": Date and time of the event.
	EventDate string `json:"event_date,omitzero"`
	// EventName maps to "event_name": Name of the event.
	EventName string `json:"event_name,omitzero"`
	// EventFilterID maps to "event_filter_id": Filter ID of the event.
	EventFilterID string `json:"event_filter_id,omitzero"`
	// ObjectType maps to "object_type": Object type associated with the event.
	ObjectType string `json:"object_type,omitzero"`
	// EventProperties maps to "event_properties": Event-level custom properties.
	EventProperties map[string]any `json:"event_properties,omitzero"`
	// ContactProperties maps to "contact_properties": Contact-level properties at time of event.
	ContactProperties map[string]any `json:"contact_properties,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasEventListEventItem prevents recursion during JSON marshaling and unmarshaling.
type aliasEventListEventItem EventListEventItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *EventListEventItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasEventListEventItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = EventListEventItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v EventListEventItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasEventListEventItem(v), v.Extra)
}

// EventList defines the API response data: Response containing a list of events and the total count for pagination.
type EventList struct {
	// Events maps to "events": List of matching events ordered by event_date descending.
	Events []EventListEventItem `json:"events,omitzero"`
	// Count maps to "count": Total count of events matching the filters (use for pagination)
	Count int64 `json:"count"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasEventList prevents recursion during JSON marshaling and unmarshaling.
type aliasEventList EventList

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *EventList) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasEventList
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = EventList(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v EventList) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasEventList(v), v.Extra)
}

// TrackEventParamsIdentifiers defines the request payload: Identifies the contact associated with the event.
type TrackEventParamsIdentifiers struct {
	// ContactID maps to "contact_id": Internal unique contact ID.
	ContactID *int64 `json:"contact_id,omitzero"`
	// EmailID maps to "email_id": Email Id associated with the event.
	EmailID string `json:"email_id,omitzero"`
	// ExtID maps to "ext_id": ext_id associated with the event.
	ExtID string `json:"ext_id,omitzero"`
	// LandlineNumberID maps to "landline_number_id": landline_number associated with the event.
	LandlineNumberID string `json:"landline_number_id,omitzero"`
	// PhoneID maps to "phone_id": SMS associated with the event.
	PhoneID string `json:"phone_id,omitzero"`
	// WhatsAppID maps to "whatsapp_id": whatsapp associated with the event.
	WhatsAppID string `json:"whatsapp_id,omitzero"`
}

// TrackEventParamsObjectIdentifiers defines the request payload: Identifiers for the object.
type TrackEventParamsObjectIdentifiers struct {
	// ExtID maps to "ext_id": External object ID.
	ExtID string `json:"ext_id,omitzero"`
	// ID maps to "id": Internal object ID.
	ID string `json:"id,omitzero"`
}

// TrackEventParamsObject defines the request payload: Identifiers of the object record associated with this event.
type TrackEventParamsObject struct {
	// Identifiers maps to "identifiers": Identifiers for the object.
	Identifiers *TrackEventParamsObjectIdentifiers `json:"identifiers,omitzero"`
	// Type maps to "type": Type of object (e.g., subscription, vehicle, etc.)
	Type string `json:"type,omitzero"`
}

// TrackEventParams defines the request payload: Create an event.
type TrackEventParams struct {
	// ContactProperties maps to "contact_properties": Properties defining the state of the contact associated to this event.
	ContactProperties map[string]json.RawMessage `json:"contact_properties,omitzero"`
	// EventDate maps to "event_date": ISO 8601 timestamp of when the event occurred (e.g.
	EventDate string `json:"event_date,omitzero"`
	// EventName maps to "event_name": The name of the event that occurred.
	EventName string `json:"event_name"`
	// EventProperties maps to "event_properties": Properties of the event.
	EventProperties map[string]json.RawMessage `json:"event_properties,omitzero"`
	// Identifiers maps to "identifiers": Identifies the contact associated with the event.
	Identifiers TrackEventParamsIdentifiers `json:"identifiers"`
	// Object maps to "object": Identifiers of the object record associated with this event.
	Object *TrackEventParamsObject `json:"object,omitzero"`
}

// TrackEventsBatchParamsEventItemIdentifiers defines the request payload: Identifies the contact associated with the event.
type TrackEventsBatchParamsEventItemIdentifiers struct {
	// ContactID maps to "contact_id": Internal unique contact ID.
	ContactID *int64 `json:"contact_id,omitzero"`
	// EmailID maps to "email_id": Email Id associated with the event.
	EmailID string `json:"email_id,omitzero"`
	// ExtID maps to "ext_id": ext_id associated with the event.
	ExtID string `json:"ext_id,omitzero"`
	// LandlineNumberID maps to "landline_number_id": landline_number associated with the event.
	LandlineNumberID string `json:"landline_number_id,omitzero"`
	// PhoneID maps to "phone_id": SMS associated with the event.
	PhoneID string `json:"phone_id,omitzero"`
	// WhatsAppID maps to "whatsapp_id": whatsapp associated with the event.
	WhatsAppID string `json:"whatsapp_id,omitzero"`
}

// TrackEventsBatchParamsItemObjectIdentifiers defines the request payload: Identifiers for the object.
type TrackEventsBatchParamsItemObjectIdentifiers struct {
	// ExtID maps to "ext_id": External object ID.
	ExtID string `json:"ext_id,omitzero"`
	// ID maps to "id": Internal object ID.
	ID string `json:"id,omitzero"`
}

// TrackEventsBatchParamsEventItemObject defines the request payload: Identifiers of the object record associated with this event.
type TrackEventsBatchParamsEventItemObject struct {
	// Identifiers maps to "identifiers": Identifiers for the object.
	Identifiers *TrackEventsBatchParamsItemObjectIdentifiers `json:"identifiers,omitzero"`
	// Type maps to "type": Type of object (e.g., subscription, vehicle, etc.)
	Type string `json:"type,omitzero"`
}

// TrackEventsBatchParamsEventItem holds structured request payload with 6 typed fields.
type TrackEventsBatchParamsEventItem struct {
	// ContactProperties maps to "contact_properties": Properties defining the state of the contact associated to this event.
	ContactProperties map[string]json.RawMessage `json:"contact_properties,omitzero"`
	// EventDate maps to "event_date": Timestamp of when the event occurred (e.g.
	EventDate string `json:"event_date,omitzero"`
	// EventName maps to "event_name": The name of the event that occurred.
	EventName string `json:"event_name"`
	// EventProperties maps to "event_properties": Properties of the event.
	EventProperties map[string]json.RawMessage `json:"event_properties,omitzero"`
	// Identifiers maps to "identifiers": Identifies the contact associated with the event.
	Identifiers TrackEventsBatchParamsEventItemIdentifiers `json:"identifiers"`
	// Object maps to "object": Identifiers of the object record associated with this event.
	Object *TrackEventsBatchParamsEventItemObject `json:"object,omitzero"`
}

// TrackEventsBatchParams defines the request payload: Create events in batch.
type TrackEventsBatchParams struct {
	// Events holds the "events" field value.
	Events []TrackEventsBatchParamsEventItem `json:"events"`
}

// EventsTrackBatchResultErrorItem holds structured API response data with 2 typed fields.
type EventsTrackBatchResultErrorItem struct {
	// EventIndex maps to "eventIndex": Index positions (0-based) of the events that caused the error.
	EventIndex []int64 `json:"eventIndex,omitzero"`
	// Message maps to "message": Description of the error.
	Message string `json:"message,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasEventsTrackBatchResultErrorItem prevents recursion during JSON marshaling and unmarshaling.
type aliasEventsTrackBatchResultErrorItem EventsTrackBatchResultErrorItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *EventsTrackBatchResultErrorItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasEventsTrackBatchResultErrorItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = EventsTrackBatchResultErrorItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v EventsTrackBatchResultErrorItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasEventsTrackBatchResultErrorItem(v), v.Extra)
}

// EventsTrackBatchResult defines the API response data: Create events in batch.
type EventsTrackBatchResult struct {
	// Message maps to "message": Confirmation message indicating the batch was accepted.
	Message string `json:"message,omitzero"`
	// Count maps to "count": Number of events queued for processing.
	Count int64 `json:"count,omitzero"`
	// Status maps to "status": Status of the batch request.
	Status string `json:"status,omitzero"`
	// TotalEvents maps to "total_events": Total number of events submitted in the batch.
	TotalEvents int64 `json:"total_events,omitzero"`
	// SuccessfulEvents maps to "successful_events": Number of events that were successfully processed.
	SuccessfulEvents int64 `json:"successful_events,omitzero"`
	// FailedEvents maps to "failed_events": Number of events that failed to be processed.
	FailedEvents int64 `json:"failed_events,omitzero"`
	// Errors maps to "errors": List of errors for the failed events.
	Errors []EventsTrackBatchResultErrorItem `json:"errors,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasEventsTrackBatchResult prevents recursion during JSON marshaling and unmarshaling.
type aliasEventsTrackBatchResult EventsTrackBatchResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *EventsTrackBatchResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasEventsTrackBatchResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = EventsTrackBatchResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v EventsTrackBatchResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasEventsTrackBatchResult(v), v.Extra)
}

// InboundListEventsResultEventItem holds structured API response data with 4 typed fields.
type InboundListEventsResultEventItem struct {
	// Date maps to "date": Date when email was received on SMTP relay.
	Date string `json:"date"`
	// Recipient maps to "recipient": Recipient’s email address.
	Recipient string `json:"recipient"`
	// Sender maps to "sender": Sender’s email address.
	Sender string `json:"sender"`
	// UUID maps to "uuid": UUID that can be used to fetch additional data.
	UUID string `json:"uuid"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasInboundListEventsResultEventItem prevents recursion during JSON marshaling and unmarshaling.
type aliasInboundListEventsResultEventItem InboundListEventsResultEventItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *InboundListEventsResultEventItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasInboundListEventsResultEventItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = InboundListEventsResultEventItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v InboundListEventsResultEventItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasInboundListEventsResultEventItem(v), v.Extra)
}

// InboundListEventsResult defines the API response data: Get the list of all the events for the received emails.
type InboundListEventsResult struct {
	// Events holds the "events" field value.
	Events []InboundListEventsResultEventItem `json:"events,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasInboundListEventsResult prevents recursion during JSON marshaling and unmarshaling.
type aliasInboundListEventsResult InboundListEventsResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *InboundListEventsResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasInboundListEventsResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = InboundListEventsResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v InboundListEventsResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasInboundListEventsResult(v), v.Extra)
}

// InboundGetEventResultAttachmentItem holds structured API response data with 4 typed fields.
type InboundGetEventResultAttachmentItem struct {
	// ContentID maps to "contentId": value of the Content-ID header of the attachment.
	ContentID string `json:"contentId,omitzero"`
	// ContentLength maps to "contentLength": size of the attachment in bytes.
	ContentLength int64 `json:"contentLength,omitzero"`
	// ContentType maps to "contentType": value of the Content-Type header of the attachment.
	ContentType string `json:"contentType,omitzero"`
	// Name maps to "name": filename specified in the Content-Disposition header of the attachment.
	Name string `json:"name,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasInboundGetEventResultAttachmentItem prevents recursion during JSON marshaling and unmarshaling.
type aliasInboundGetEventResultAttachmentItem InboundGetEventResultAttachmentItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *InboundGetEventResultAttachmentItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasInboundGetEventResultAttachmentItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = InboundGetEventResultAttachmentItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v InboundGetEventResultAttachmentItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasInboundGetEventResultAttachmentItem(v), v.Extra)
}

// InboundGetEventResultLogItem holds structured API response data with 2 typed fields.
type InboundGetEventResultLogItem struct {
	// Date maps to "date": Date of the event.
	Date string `json:"date,omitzero"`
	// Type maps to "type": Type of the event.
	Type string `json:"type,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasInboundGetEventResultLogItem prevents recursion during JSON marshaling and unmarshaling.
type aliasInboundGetEventResultLogItem InboundGetEventResultLogItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *InboundGetEventResultLogItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasInboundGetEventResultLogItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = InboundGetEventResultLogItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v InboundGetEventResultLogItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasInboundGetEventResultLogItem(v), v.Extra)
}

// InboundGetEventResult defines the API response data: Fetch all events history for one particular received email.
type InboundGetEventResult struct {
	// Attachments maps to "attachments": List of attachments of the email.
	Attachments []InboundGetEventResultAttachmentItem `json:"attachments,omitzero"`
	// DeliveredAt maps to "deliveredAt": Date when email was delivered successfully to the client’s webhook.
	DeliveredAt *string `json:"deliveredAt,omitzero"`
	// Logs maps to "logs": List of events/logs that describe the lifecycle of the email on the Brevo platform.
	Logs []InboundGetEventResultLogItem `json:"logs,omitzero"`
	// MessageID maps to "messageId": Value of the Message-ID header.
	MessageID string `json:"messageId,omitzero"`
	// ReceivedAt maps to "receivedAt": Date when email was received on SMTP relay.
	ReceivedAt string `json:"receivedAt,omitzero"`
	// Recipient maps to "recipient": Recipient’s email address.
	Recipient string `json:"recipient,omitzero"`
	// Sender maps to "sender": Sender’s email address.
	Sender string `json:"sender,omitzero"`
	// Subject maps to "subject": Value of the Subject header.
	Subject string `json:"subject,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasInboundGetEventResult prevents recursion during JSON marshaling and unmarshaling.
type aliasInboundGetEventResult InboundGetEventResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *InboundGetEventResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasInboundGetEventResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = InboundGetEventResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v InboundGetEventResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasInboundGetEventResult(v), v.Extra)
}

// BalanceGetActiveResultActiveBalanceItem holds structured API response data with 4 typed fields.
type BalanceGetActiveResultActiveBalanceItem struct {
	// ID maps to "id": Unique identifier of the balance entry.
	ID string `json:"id,omitzero"`
	// Amount maps to "amount": Current balance amount.
	Amount Decimal `json:"amount,omitzero"`
	// CreatedAt maps to "createdAt": Timestamp when the balance was created.
	CreatedAt string `json:"createdAt,omitzero"`
	// ExpiresAt maps to "expiresAt": Timestamp when the balance expires (if applicable).
	ExpiresAt string `json:"expiresAt,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasBalanceGetActiveResultActiveBalanceItem prevents recursion during JSON marshaling and unmarshaling.
type aliasBalanceGetActiveResultActiveBalanceItem BalanceGetActiveResultActiveBalanceItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *BalanceGetActiveResultActiveBalanceItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasBalanceGetActiveResultActiveBalanceItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = BalanceGetActiveResultActiveBalanceItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v BalanceGetActiveResultActiveBalanceItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasBalanceGetActiveResultActiveBalanceItem(v), v.Extra)
}

// BalanceGetActiveResult defines the API response data: Active balance response for a specific contact and balance definition.
type BalanceGetActiveResult struct {
	// Count maps to "count": Total number of active balances.
	Count int64 `json:"count,omitzero"`
	// LoyaltyProgramID maps to "loyaltyProgramId": Unique identifier of the loyalty program.
	LoyaltyProgramID string `json:"loyaltyProgramId,omitzero"`
	// ContactID maps to "contactId": Unique identifier of the contact.
	ContactID int64 `json:"contactId,omitzero"`
	// BalanceDefinitionID maps to "balanceDefinitionId": Unique identifier of the balance definition.
	BalanceDefinitionID string `json:"balanceDefinitionId,omitzero"`
	// ActiveBalances maps to "activeBalances": List of active balances.
	ActiveBalances []BalanceGetActiveResultActiveBalanceItem `json:"activeBalances,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasBalanceGetActiveResult prevents recursion during JSON marshaling and unmarshaling.
type aliasBalanceGetActiveResult BalanceGetActiveResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *BalanceGetActiveResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasBalanceGetActiveResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = BalanceGetActiveResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v BalanceGetActiveResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasBalanceGetActiveResult(v), v.Extra)
}

// BalanceDefinition defines the API response data: Schema for balanceDefinition.
type BalanceDefinition struct {
	// ID maps to "id": Unique identifier for the balance definition.
	ID string `json:"id,omitzero"`
	// Name maps to "name": Name of the balance definition.
	Name string `json:"name,omitzero"`
	// Description maps to "description": Short description of the balance definition.
	Description string `json:"description,omitzero"`
	// ImageRef maps to "imageRef": Optional image reference URL.
	ImageRef string `json:"imageRef,omitzero"`
	// Meta maps to "meta": Additional metadata for the balance definition.
	Meta map[string]any `json:"meta,omitzero"`
	// Unit maps to "unit": Unit of balance measurement.
	Unit string `json:"unit,omitzero"`
	// MinAmount maps to "minAmount": Minimum allowable balance.
	MinAmount Decimal `json:"minAmount,omitzero"`
	// MaxAmount maps to "maxAmount": Maximum allowable balance.
	MaxAmount Decimal `json:"maxAmount,omitzero"`
	// MaxCreditAmountLimit maps to "maxCreditAmountLimit": Maximum credit allowed per operation.
	MaxCreditAmountLimit Decimal `json:"maxCreditAmountLimit,omitzero"`
	// MaxDebitAmountLimit maps to "maxDebitAmountLimit": Maximum debit allowed per operation.
	MaxDebitAmountLimit Decimal `json:"maxDebitAmountLimit,omitzero"`
	// BalanceOptionAmountOvertakingStrategy maps to "balanceOptionAmountOvertakingStrategy": Partial enables partial credit of balance if maximum balance limit is reached.
	BalanceOptionAmountOvertakingStrategy string `json:"balanceOptionAmountOvertakingStrategy,omitzero"`
	// BalanceOptionCreditRounding maps to "balanceOptionCreditRounding": Rounding strategy for credit transactions.
	BalanceOptionCreditRounding string `json:"balanceOptionCreditRounding,omitzero"`
	// BalanceOptionDebitRounding maps to "balanceOptionDebitRounding": Rounding strategy for debit transactions.
	BalanceOptionDebitRounding string `json:"balanceOptionDebitRounding,omitzero"`
	// BalanceAvailabilityDurationValue maps to "balanceAvailabilityDurationValue": Number of time units before the balance expires.
	BalanceAvailabilityDurationValue int64 `json:"balanceAvailabilityDurationValue,omitzero"`
	// BalanceAvailabilityDurationUnit maps to "balanceAvailabilityDurationUnit": Unit of time for the balance availability duration.
	BalanceAvailabilityDurationUnit string `json:"balanceAvailabilityDurationUnit,omitzero"`
	// BalanceAvailabilityDurationModifier maps to "balanceAvailabilityDurationModifier": Modifier for balance availability duration.
	BalanceAvailabilityDurationModifier string `json:"balanceAvailabilityDurationModifier,omitzero"`
	// BalanceExpirationDate maps to "balanceExpirationDate": Fixed expiration date in dd/mm format.
	BalanceExpirationDate string `json:"balanceExpirationDate,omitzero"`
	// CreatedAt maps to "createdAt": Timestamp of balance definition creation.
	CreatedAt string `json:"createdAt,omitzero"`
	// UpdatedAt maps to "updatedAt": Timestamp of the last update.
	UpdatedAt string `json:"updatedAt,omitzero"`
	// DeletedAt maps to "deletedAt": Timestamp of balance definition deletion (nullable).
	DeletedAt string `json:"deletedAt,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasBalanceDefinition prevents recursion during JSON marshaling and unmarshaling.
type aliasBalanceDefinition BalanceDefinition

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *BalanceDefinition) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasBalanceDefinition
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = BalanceDefinition(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v BalanceDefinition) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasBalanceDefinition(v), v.Extra)
}

// BalanceListDefinitionsResult defines the API response data: Get balance definition list.
type BalanceListDefinitionsResult struct {
	// Items maps to "items": list of balance definitions.
	Items []BalanceDefinition `json:"items,omitzero"`
	// Code maps to "code": Error code displayed in case of a failure.
	Code string `json:"code,omitzero"`
	// Message maps to "message": Readable message associated to the failure.
	Message string `json:"message,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasBalanceListDefinitionsResult prevents recursion during JSON marshaling and unmarshaling.
type aliasBalanceListDefinitionsResult BalanceListDefinitionsResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *BalanceListDefinitionsResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasBalanceListDefinitionsResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = BalanceListDefinitionsResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v BalanceListDefinitionsResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasBalanceListDefinitionsResult(v), v.Extra)
}

// BalanceCreateDefinitionParamsMeta defines the request payload: Additional metadata for the balance definition.
type BalanceCreateDefinitionParamsMeta struct {
	// IsInternal maps to "isInternal": Indicates whether the balance definition is internal.
	IsInternal *bool `json:"isInternal,omitzero"`
}

// BalanceCreateDefinitionParams defines the request payload: Payload for creating a new balance definition, specifying expiration rules, rounding strategies, and constraints.
type BalanceCreateDefinitionParams struct {
	// BalanceAvailabilityDurationModifier maps to "balanceAvailabilityDurationModifier": Defines when the balance expires within the selected duration.
	BalanceAvailabilityDurationModifier string `json:"balanceAvailabilityDurationModifier,omitzero"`
	// BalanceAvailabilityDurationUnit maps to "balanceAvailabilityDurationUnit": Unit of time for balance validity.
	BalanceAvailabilityDurationUnit string `json:"balanceAvailabilityDurationUnit,omitzero"`
	// BalanceAvailabilityDurationValue maps to "balanceAvailabilityDurationValue": Number of time units before the balance expires.
	BalanceAvailabilityDurationValue *int64 `json:"balanceAvailabilityDurationValue,omitzero"`
	// BalanceExpirationDate maps to "balanceExpirationDate": Fixed expiration date (`dd/mm` format) as an alternative to duration-based expiry.
	BalanceExpirationDate string `json:"balanceExpirationDate,omitzero"`
	// BalanceOptionAmountOvertakingStrategy maps to "balanceOptionAmountOvertakingStrategy": Defines whether partial credit is allowed when reaching max balance.
	BalanceOptionAmountOvertakingStrategy string `json:"balanceOptionAmountOvertakingStrategy,omitzero"`
	// BalanceOptionCreditRounding maps to "balanceOptionCreditRounding": Defines rounding strategy for credit transactions.
	BalanceOptionCreditRounding string `json:"balanceOptionCreditRounding,omitzero"`
	// BalanceOptionDebitRounding maps to "balanceOptionDebitRounding": Defines rounding strategy for debit transactions.
	BalanceOptionDebitRounding string `json:"balanceOptionDebitRounding,omitzero"`
	// Description maps to "description": Short description of the balance definition.
	Description string `json:"description,omitzero"`
	// ImageRef maps to "imageRef": URL of an optional image reference.
	ImageRef string `json:"imageRef,omitzero"`
	// MaxAmount maps to "maxAmount": Maximum allowable balance amount.
	MaxAmount Decimal `json:"maxAmount,omitzero"`
	// MaxCreditAmountLimit maps to "maxCreditAmountLimit": Maximum credit allowed per operation.
	MaxCreditAmountLimit Decimal `json:"maxCreditAmountLimit,omitzero"`
	// MaxDebitAmountLimit maps to "maxDebitAmountLimit": Maximum debit allowed per operation.
	MaxDebitAmountLimit Decimal `json:"maxDebitAmountLimit,omitzero"`
	// Meta maps to "meta": Additional metadata for the balance definition.
	Meta *BalanceCreateDefinitionParamsMeta `json:"meta,omitzero"`
	// MinAmount maps to "minAmount": Minimum allowable balance amount.
	MinAmount Decimal `json:"minAmount,omitzero"`
	// Name maps to "name": Name of the balance definition.
	Name string `json:"name"`
	// Unit maps to "unit": Unit of balance measurement.
	Unit string `json:"unit"`
}

// BalanceUpdateDefinitionParamsMeta defines the request payload: Optional metadata for the balance definition.
type BalanceUpdateDefinitionParamsMeta struct {
	// IsInternal maps to "isInternal": Indicates whether the balance definition is internal.
	IsInternal *bool `json:"isInternal,omitzero"`
}

// BalanceUpdateDefinitionParams defines the request payload: Payload for updating an existing balance definition, including expiry rules, rounding strategies, and constraints.
type BalanceUpdateDefinitionParams struct {
	// BalanceAvailabilityDurationModifier maps to "balanceAvailabilityDurationModifier": Defines when the balance expires within the selected duration.
	BalanceAvailabilityDurationModifier string `json:"balanceAvailabilityDurationModifier,omitzero"`
	// BalanceAvailabilityDurationUnit maps to "balanceAvailabilityDurationUnit": Unit of time for balance validity.
	BalanceAvailabilityDurationUnit string `json:"balanceAvailabilityDurationUnit,omitzero"`
	// BalanceAvailabilityDurationValue maps to "balanceAvailabilityDurationValue": Number of time units before the balance expires.
	BalanceAvailabilityDurationValue *int64 `json:"balanceAvailabilityDurationValue,omitzero"`
	// BalanceExpirationDate maps to "balanceExpirationDate": Expiration date (`dd/mm` format) or empty if not applicable.
	BalanceExpirationDate string `json:"balanceExpirationDate,omitzero"`
	// BalanceOptionAmountOvertakingStrategy maps to "balanceOptionAmountOvertakingStrategy": Defines whether partial credit is allowed when reaching max balance.
	BalanceOptionAmountOvertakingStrategy string `json:"balanceOptionAmountOvertakingStrategy,omitzero"`
	// BalanceOptionCreditRounding maps to "balanceOptionCreditRounding": Rounding strategy for credit transactions.
	BalanceOptionCreditRounding string `json:"balanceOptionCreditRounding,omitzero"`
	// BalanceOptionDebitRounding maps to "balanceOptionDebitRounding": Rounding strategy for debit transactions.
	BalanceOptionDebitRounding string `json:"balanceOptionDebitRounding,omitzero"`
	// Description maps to "description": Short description of the balance definition.
	Description string `json:"description,omitzero"`
	// ImageRef maps to "imageRef": URL of an optional image reference.
	ImageRef string `json:"imageRef,omitzero"`
	// MaxAmount maps to "maxAmount": Maximum allowable balance amount.
	MaxAmount Decimal `json:"maxAmount,omitzero"`
	// MaxCreditAmountLimit maps to "maxCreditAmountLimit": Maximum credit allowed per operation.
	MaxCreditAmountLimit Decimal `json:"maxCreditAmountLimit,omitzero"`
	// MaxDebitAmountLimit maps to "maxDebitAmountLimit": Maximum debit allowed per operation.
	MaxDebitAmountLimit Decimal `json:"maxDebitAmountLimit,omitzero"`
	// Meta maps to "meta": Optional metadata for the balance definition.
	Meta *BalanceUpdateDefinitionParamsMeta `json:"meta,omitzero"`
	// MinAmount maps to "minAmount": Minimum allowable balance amount.
	MinAmount Decimal `json:"minAmount,omitzero"`
	// Name maps to "name": Name of the balance definition.
	Name string `json:"name"`
	// Unit maps to "unit": Unit of balance measurement.
	Unit string `json:"unit"`
}

// BalanceCreateLimitParams defines the request payload: Payload for setting transaction or amount-based limits on a balance.
type BalanceCreateLimitParams struct {
	// ConstraintType maps to "constraintType": Defines whether the limit applies to transaction count or amount.
	ConstraintType string `json:"constraintType"`
	// DurationUnit maps to "durationUnit": Unit of time for which the limit is applicable.
	DurationUnit string `json:"durationUnit"`
	// DurationValue maps to "durationValue": Number of time units for the balance limit.
	DurationValue int64 `json:"durationValue"`
	// SlidingSchedule maps to "slidingSchedule": Determines if the limit resets on a rolling schedule.
	SlidingSchedule *bool `json:"slidingSchedule,omitzero"`
	// TransactionType maps to "transactionType": Specifies whether the limit applies to credit or debit transactions.
	TransactionType string `json:"transactionType"`
	// Value maps to "value": Maximum allowed value for the specified constraint type.
	Value int64 `json:"value"`
}

// BalanceLimit defines the API response data: Create balance limits.
type BalanceLimit struct {
	// ID maps to "id": Unique identifier for the balance limit.
	ID string `json:"id,omitzero"`
	// BalanceDefinitionID maps to "balanceDefinitionId": Balance definition ID.
	BalanceDefinitionID string `json:"balanceDefinitionId,omitzero"`
	// TransactionType maps to "transactionType": Specifies whether the limit applies to credit or debit transactions.
	TransactionType string `json:"transactionType,omitzero"`
	// ConstraintType maps to "constraintType": Defines the type of constraint (transaction count or amount).
	ConstraintType string `json:"constraintType,omitzero"`
	// DurationValue maps to "durationValue": Number of time units the balance limit applies to.
	DurationValue int64 `json:"durationValue,omitzero"`
	// DurationUnit maps to "durationUnit": Time unit for the balance limit.
	DurationUnit string `json:"durationUnit,omitzero"`
	// Value maps to "value": The maximum allowed value for the defined constraint.
	Value Decimal `json:"value,omitzero"`
	// SlidingSchedule maps to "slidingSchedule": Indicates if the limit resets periodically based on a sliding schedule.
	SlidingSchedule bool `json:"slidingSchedule,omitzero"`
	// CreatedAt maps to "createdAt": Timestamp of when the balance limit was created.
	CreatedAt string `json:"createdAt,omitzero"`
	// UpdatedAt maps to "updatedAt": Timestamp of the last update to the balance limit.
	UpdatedAt string `json:"updatedAt,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasBalanceLimit prevents recursion during JSON marshaling and unmarshaling.
type aliasBalanceLimit BalanceLimit

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *BalanceLimit) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasBalanceLimit
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = BalanceLimit(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v BalanceLimit) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasBalanceLimit(v), v.Extra)
}

// BalanceUpdateLimitParams defines the request payload: Payload for updating an existing balance limit, specifying constraints on transactions or amounts.
type BalanceUpdateLimitParams struct {
	// ConstraintType maps to "constraintType": Defines whether the limit applies to transaction count or amount.
	ConstraintType string `json:"constraintType"`
	// DurationUnit maps to "durationUnit": Unit of time for which the limit is applicable.
	DurationUnit string `json:"durationUnit"`
	// DurationValue maps to "durationValue": Number of time units for the balance limit.
	DurationValue int64 `json:"durationValue"`
	// SlidingSchedule maps to "slidingSchedule": Determines if the limit resets on a rolling schedule.
	SlidingSchedule *bool `json:"slidingSchedule,omitzero"`
	// TransactionType maps to "transactionType": Specifies whether the limit applies to credit or debit transactions.
	TransactionType string `json:"transactionType"`
	// Value maps to "value": Maximum allowed value for the specified constraint type.
	Value int64 `json:"value"`
}

// BalanceListContactBalancesResultBalanceItem holds structured API response data with 4 typed fields.
type BalanceListContactBalancesResultBalanceItem struct {
	// ContactID holds the "contactId" field value.
	ContactID int64 `json:"contactId,omitzero"`
	// LoyaltySubscriptionID holds the "loyaltySubscriptionId" field value.
	LoyaltySubscriptionID string `json:"loyaltySubscriptionId,omitzero"`
	// UpdatedAt holds the "updatedAt" field value.
	UpdatedAt string `json:"updatedAt,omitzero"`
	// Value holds the "value" field value.
	Value Decimal `json:"value,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasBalanceListContactBalancesResultBalanceItem prevents recursion during JSON marshaling and unmarshaling.
type aliasBalanceListContactBalancesResultBalanceItem BalanceListContactBalancesResultBalanceItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *BalanceListContactBalancesResultBalanceItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasBalanceListContactBalancesResultBalanceItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = BalanceListContactBalancesResultBalanceItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v BalanceListContactBalancesResultBalanceItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasBalanceListContactBalancesResultBalanceItem(v), v.Extra)
}

// BalanceListContactBalancesResult defines the API response data: Get balance list.
type BalanceListContactBalancesResult struct {
	// BalanceDefinitionID holds the "balanceDefinitionId" field value.
	BalanceDefinitionID string `json:"balanceDefinitionId,omitzero"`
	// Balances holds the "balances" field value.
	Balances []BalanceListContactBalancesResultBalanceItem `json:"balances,omitzero"`
	// Count holds the "count" field value.
	Count int64 `json:"count,omitzero"`
	// LoyaltyProgramID holds the "loyaltyProgramId" field value.
	LoyaltyProgramID string `json:"loyaltyProgramId,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasBalanceListContactBalancesResult prevents recursion during JSON marshaling and unmarshaling.
type aliasBalanceListContactBalancesResult BalanceListContactBalancesResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *BalanceListContactBalancesResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasBalanceListContactBalancesResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = BalanceListContactBalancesResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v BalanceListContactBalancesResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasBalanceListContactBalancesResult(v), v.Extra)
}

// BalanceCreateOrderParams defines the request payload: Payload for creating an order linked to a balance definition.
type BalanceCreateOrderParams struct {
	// Amount maps to "amount": Order amount (must be non-zero).
	Amount Decimal `json:"amount"`
	// BalanceDefinitionID maps to "balanceDefinitionId": Unique identifier (UUID) of the associated balance definition.
	BalanceDefinitionID string `json:"balanceDefinitionId"`
	// ContactID maps to "contactId": Unique identifier of the contact placing the order (must be ≥ 1).
	ContactID int64 `json:"contactId"`
	// DueAt maps to "dueAt": RFC3339 timestamp specifying when the order is due.
	DueAt string `json:"dueAt"`
	// ExpiresAt maps to "expiresAt": Optional RFC3339 timestamp defining order expiration.
	ExpiresAt string `json:"expiresAt,omitzero"`
	// Meta maps to "meta": Optional metadata associated with the order.
	Meta map[string]any `json:"meta,omitzero"`
	// Source maps to "source": Specifies the origin of the order.
	Source string `json:"source"`
}

// BalanceCreateOrderResult defines the API response data: Represents an order linked to a balance definition, including amount, due date, and transaction details.
type BalanceCreateOrderResult struct {
	// Amount maps to "amount": Order amount (must not be zero).
	Amount Decimal `json:"amount"`
	// BalanceDefinitionID maps to "balanceDefinitionId": Optional unique identifier (UUID) of the associated balance definition.
	BalanceDefinitionID string `json:"balanceDefinitionId,omitzero"`
	// ContactID maps to "contactId": Unique identifier of the contact placing the order (must be ≥ 1).
	ContactID int64 `json:"contactId"`
	// CreatedAt maps to "createdAt": RFC3339 timestamp indicating when the order was created.
	CreatedAt string `json:"createdAt"`
	// DueAt maps to "dueAt": RFC3339 timestamp specifying when the order is due in the future.
	DueAt string `json:"dueAt"`
	// ExpiresAt maps to "expiresAt": Optional RFC3339 timestamp defining order expiration in the future.
	ExpiresAt string `json:"expiresAt,omitzero"`
	// ID maps to "id": Unique identifier for the balance order.
	ID string `json:"id,omitzero"`
	// LoyaltyProgramID maps to "loyaltyProgramId": Unique identifier of the loyalty program associated with the order.
	LoyaltyProgramID string `json:"loyaltyProgramId"`
	// Meta maps to "meta": Optional metadata associated with the order.
	Meta map[string]any `json:"meta,omitzero"`
	// ProcessedAt maps to "processedAt": Optional RFC3339 timestamp indicating when the order was processed.
	ProcessedAt string `json:"processedAt,omitzero"`
	// TransactionID maps to "transactionid": Optional reference to the associated transaction ID.
	TransactionID string `json:"transactionid,omitzero"`
	// UpdatedAt maps to "updatedAt": RFC3339 timestamp indicating the last update to the order.
	UpdatedAt string `json:"updatedAt"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasBalanceCreateOrderResult prevents recursion during JSON marshaling and unmarshaling.
type aliasBalanceCreateOrderResult BalanceCreateOrderResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *BalanceCreateOrderResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasBalanceCreateOrderResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = BalanceCreateOrderResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v BalanceCreateOrderResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasBalanceCreateOrderResult(v), v.Extra)
}

// BalanceListSubscriptionResultBalanceItem holds structured API response data with 2 typed fields.
type BalanceListSubscriptionResultBalanceItem struct {
	// BalanceDefinitionID maps to "balanceDefinitionId": Balance definition ID.
	BalanceDefinitionID string `json:"balanceDefinitionId,omitzero"`
	// Value maps to "value": Aggregate balance value for this definition.
	Value Decimal `json:"value,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasBalanceListSubscriptionResultBalanceItem prevents recursion during JSON marshaling and unmarshaling.
type aliasBalanceListSubscriptionResultBalanceItem BalanceListSubscriptionResultBalanceItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *BalanceListSubscriptionResultBalanceItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasBalanceListSubscriptionResultBalanceItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = BalanceListSubscriptionResultBalanceItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v BalanceListSubscriptionResultBalanceItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasBalanceListSubscriptionResultBalanceItem(v), v.Extra)
}

// BalanceListSubscriptionBalancesResult defines the API response data: Get subscription balances.
type BalanceListSubscriptionBalancesResult struct {
	// LoyaltyProgramID maps to "loyaltyProgramId": Unique identifier of the loyalty program.
	LoyaltyProgramID string `json:"loyaltyProgramId,omitzero"`
	// ContactID maps to "contactId": Unique identifier of the contact.
	ContactID int64 `json:"contactId,omitzero"`
	// Balance maps to "balance": Aggregate balance per balance definition.
	Balance []BalanceListSubscriptionResultBalanceItem `json:"balance,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasBalanceListSubscriptionBalancesResult prevents recursion during JSON marshaling and unmarshaling.
type aliasBalanceListSubscriptionBalancesResult BalanceListSubscriptionBalancesResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *BalanceListSubscriptionBalancesResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasBalanceListSubscriptionBalancesResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = BalanceListSubscriptionBalancesResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v BalanceListSubscriptionBalancesResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasBalanceListSubscriptionBalancesResult(v), v.Extra)
}

// BalanceCreateSubscriptionParams defines the request payload: Payload for creating a new balance linked to a specific balance definition.
type BalanceCreateSubscriptionParams struct {
	// BalanceDefinitionID maps to "balanceDefinitionId": Unique identifier (UUID) of the balance definition associated with the new balance.
	BalanceDefinitionID string `json:"balanceDefinitionId"`
}

// BalanceCreateSubscriptionResult defines the API response data: Create subscription balances.
type BalanceCreateSubscriptionResult struct {
	// ID maps to "id": Unique identifier for the balance.
	ID string `json:"id,omitzero"`
	// Amount maps to "amount": The current amount available in the balance.
	Amount Decimal `json:"amount,omitzero"`
	// LoyaltyProgramID maps to "loyaltyProgramId": Loyalty program ID.
	LoyaltyProgramID string `json:"loyaltyProgramId,omitzero"`
	// OrganizationID maps to "organizationId": Organization ID.
	OrganizationID int64 `json:"organizationId,omitzero"`
	// ContactID maps to "contactId": Contact ID.
	ContactID int64 `json:"contactId,omitzero"`
	// BalanceDefinitionID maps to "balanceDefinitionId": Balance definition ID.
	BalanceDefinitionID string `json:"balanceDefinitionId,omitzero"`
	// CreatedAt maps to "createdAt": Timestamp of when the balance was created.
	CreatedAt string `json:"createdAt,omitzero"`
	// ExpiresAt maps to "expiresAt": Expiration timestamp of the balance.
	ExpiresAt string `json:"expiresAt,omitzero"`
	// ConsumedAt maps to "consumedAt": Timestamp of when the balance was last consumed.
	ConsumedAt string `json:"consumedAt,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasBalanceCreateSubscriptionResult prevents recursion during JSON marshaling and unmarshaling.
type aliasBalanceCreateSubscriptionResult BalanceCreateSubscriptionResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *BalanceCreateSubscriptionResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasBalanceCreateSubscriptionResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = BalanceCreateSubscriptionResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v BalanceCreateSubscriptionResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasBalanceCreateSubscriptionResult(v), v.Extra)
}

// BalanceListTransactionHistoryItem defines the API response data: Represents a record of a past transaction, including status and key timestamps.
type BalanceListTransactionHistoryItem struct {
	// Amount maps to "amount": The transaction amount.
	Amount Decimal `json:"amount,omitzero"`
	// TransactionType maps to "transactionType": The type of the transaction.
	TransactionType string `json:"transactionType,omitzero"`
	// BalanceExpirationDate maps to "balanceExpirationDate": Expiration date of the balance associated with this transaction.
	BalanceExpirationDate string `json:"balanceExpirationDate,omitzero"`
	// CancelledAt maps to "cancelledAt": Timestamp when the transaction was canceled, if applicable.
	CancelledAt string `json:"cancelledAt,omitzero"`
	// CompletedAt maps to "completedAt": Timestamp when the transaction was successfully completed.
	CompletedAt string `json:"completedAt,omitzero"`
	// CreatedAt maps to "createdAt": Timestamp when the transaction was initiated.
	CreatedAt string `json:"createdAt,omitzero"`
	// ID maps to "id": Unique identifier of the transaction.
	ID string `json:"id,omitzero"`
	// Meta maps to "meta": Optional metadata associated with the transaction.
	Meta map[string]any `json:"meta,omitzero"`
	// RejectReason maps to "rejectReason": Reason for rejection, if the transaction was declined.
	RejectReason string `json:"rejectReason,omitzero"`
	// RejectedAt maps to "rejectedAt": Timestamp when the transaction was rejected.
	RejectedAt string `json:"rejectedAt,omitzero"`
	// Status maps to "status": Current status of the transaction (e.g., pending, completed, rejected).
	Status string `json:"status,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasBalanceListTransactionHistoryItem prevents recursion during JSON marshaling and unmarshaling.
type aliasBalanceListTransactionHistoryItem BalanceListTransactionHistoryItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *BalanceListTransactionHistoryItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasBalanceListTransactionHistoryItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = BalanceListTransactionHistoryItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v BalanceListTransactionHistoryItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasBalanceListTransactionHistoryItem(v), v.Extra)
}

// BalanceListTransactionHistoryResult defines the API response data: Response containing transaction history details for a specific balance and contact.
type BalanceListTransactionHistoryResult struct {
	// BalanceDefinitionID maps to "balanceDefinitionId": Unique identifier of the associated balance definition.
	BalanceDefinitionID string `json:"balanceDefinitionId,omitzero"`
	// ContactID maps to "contactId": Unique identifier of the contact related to the transactions.
	ContactID int64 `json:"contactId,omitzero"`
	// Count maps to "count": Total number of transactions in the history.
	Count int64 `json:"count,omitzero"`
	// LoyaltyProgramID maps to "loyaltyProgramId": Unique identifier of the associated loyalty program.
	LoyaltyProgramID string `json:"loyaltyProgramId,omitzero"`
	// TransactionHistory maps to "transactionHistory": List of past transactions associated with the balance.
	TransactionHistory []BalanceListTransactionHistoryItem `json:"transactionHistory,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasBalanceListTransactionHistoryResult prevents recursion during JSON marshaling and unmarshaling.
type aliasBalanceListTransactionHistoryResult BalanceListTransactionHistoryResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *BalanceListTransactionHistoryResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasBalanceListTransactionHistoryResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = BalanceListTransactionHistoryResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v BalanceListTransactionHistoryResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasBalanceListTransactionHistoryResult(v), v.Extra)
}

// BalanceBeginTransactionParams defines the request payload: Payload for creating a transaction, specifying balance details and optional expiration.
type BalanceBeginTransactionParams struct {
	// Amount maps to "amount": Transaction amount.
	Amount Decimal `json:"amount"`
	// TransactionType maps to "transactionType": Explicit transaction type.
	TransactionType string `json:"transactionType,omitzero"`
	// BalanceDefinitionID maps to "balanceDefinitionId": Unique identifier (UUID) of the associated balance definition.
	BalanceDefinitionID string `json:"balanceDefinitionId"`
	// ContactID maps to "contactId": Unique identifier of the contact involved in the transaction.
	ContactID *int64 `json:"contactId,omitzero"`
	// LoyaltySubscriptionID maps to "LoyaltySubscriptionId": Unique identifier for the loyalty subscription.
	LoyaltySubscriptionID string `json:"LoyaltySubscriptionId,omitzero"`
	// Meta maps to "meta": Optional metadata associated with the transaction.
	Meta map[string]any `json:"meta,omitzero"`
	// Ttl maps to "ttl": Time-to-live for the transaction in seconds.
	Ttl *int64 `json:"ttl,omitzero"`
	// EventTime maps to "eventTime": Timestamp specifying when the transaction event occurred (ISO 8601 / RFC 3339 format).
	EventTime string `json:"eventTime,omitzero"`
	// AutoComplete maps to "autoComplete": Whether the transaction should be automatically completed.
	AutoComplete *bool `json:"autoComplete,omitzero"`
	// BalanceExpiryInMinutes maps to "balanceExpiryInMinutes": Expiry time for the balance in minutes.
	BalanceExpiryInMinutes *int64 `json:"balanceExpiryInMinutes,omitzero"`
}

// Transaction defines the API response data: Represents a transaction involving a balance, including status and timestamps.
type Transaction struct {
	// ID maps to "id": Unique identifier (UUID) of the transaction.
	ID string `json:"id,omitzero"`
	// Amount maps to "amount": The transaction amount.
	Amount Decimal `json:"amount,omitzero"`
	// Balance maps to "balance": The contact's total balance for this balance definition after the transaction was applied.
	Balance Decimal `json:"balance,omitzero"`
	// TransactionType maps to "transactionType": The type of the transaction.
	TransactionType string `json:"transactionType,omitzero"`
	// Meta maps to "meta": Optional metadata associated with the transaction.
	Meta map[string]any `json:"meta,omitzero"`
	// Status maps to "status": The current status of the transaction.
	Status string `json:"status,omitzero"`
	// LoyaltyProgramID maps to "loyaltyProgramId": Unique identifier (UUID) of the associated loyalty program.
	LoyaltyProgramID string `json:"loyaltyProgramId,omitzero"`
	// BalanceDefinitionID maps to "balanceDefinitionId": Unique identifier (UUID) of the associated balance definition.
	BalanceDefinitionID string `json:"balanceDefinitionId,omitzero"`
	// ContactID maps to "contactId": Unique identifier of the contact associated with the transaction.
	ContactID int64 `json:"contactId,omitzero"`
	// EventTime maps to "eventTime": Optional timestamp indicating when the transaction event occurred (ISO 8601 format).
	EventTime string `json:"eventTime,omitzero"`
	// RejectReason maps to "rejectReason": Reason for rejection if the transaction was declined (nullable).
	RejectReason string `json:"rejectReason,omitzero"`
	// RejectedAt maps to "rejectedAt": Timestamp when the transaction was rejected (nullable).
	RejectedAt string `json:"rejectedAt,omitzero"`
	// ExpirationDate maps to "expirationDate": Expiry date of the transaction (nullable).
	ExpirationDate string `json:"expirationDate,omitzero"`
	// CompletedAt maps to "completedAt": Timestamp when the transaction was completed (nullable).
	CompletedAt string `json:"completedAt,omitzero"`
	// CancelledAt maps to "cancelledAt": Timestamp when the transaction was canceled (nullable).
	CancelledAt string `json:"cancelledAt,omitzero"`
	// CreatedAt maps to "createdAt": Timestamp when the transaction was created.
	CreatedAt string `json:"createdAt,omitzero"`
	// UpdatedAt maps to "updatedAt": Timestamp when the transaction was last updated.
	UpdatedAt string `json:"updatedAt,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasTransaction prevents recursion during JSON marshaling and unmarshaling.
type aliasTransaction Transaction

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *Transaction) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasTransaction
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = Transaction(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v Transaction) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasTransaction(v), v.Extra)
}

// LoyaltyProgram defines the API response data: Schema for loyaltyProgram.
type LoyaltyProgram struct {
	// ID maps to "id": Loyalty Program unique identifier.
	ID string `json:"id,omitzero"`
	// Name maps to "name": Loyalty Program name.
	Name string `json:"name,omitzero"`
	// Description maps to "description": Loyalty Program description.
	Description string `json:"description,omitzero"`
	// Meta maps to "meta": Loyalty Program metadata.
	Meta map[string]any `json:"meta,omitzero"`
	// State maps to "state": Current state of the loyalty program.
	State string `json:"state,omitzero"`
	// SubscriptionPoolID maps to "subscriptionPoolId": Loyalty Program subscription pool ID.
	SubscriptionPoolID string `json:"subscriptionPoolId,omitzero"`
	// SubscriptionGeneratorID maps to "subscriptionGeneratorId": Loyalty Program subscription generator ID.
	SubscriptionGeneratorID string `json:"subscriptionGeneratorId,omitzero"`
	// Pattern maps to "pattern": Subscription code pattern.
	Pattern string `json:"pattern,omitzero"`
	// CodeCount maps to "codeCount": Number of available subscription codes.
	CodeCount int64 `json:"codeCount,omitzero"`
	// DocumentID maps to "documentId": Associated document identifier.
	DocumentID string `json:"documentId,omitzero"`
	// BirthdayAttribute maps to "birthdayAttribute": Contact attribute name used for birthday tracking.
	BirthdayAttribute string `json:"birthdayAttribute,omitzero"`
	// CreatedAt maps to "createdAt": Timestamp when the loyalty program was created.
	CreatedAt string `json:"createdAt,omitzero"`
	// UpdatedAt maps to "updatedAt": Timestamp when the loyalty program was last modified.
	UpdatedAt string `json:"updatedAt,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasLoyaltyProgram prevents recursion during JSON marshaling and unmarshaling.
type aliasLoyaltyProgram LoyaltyProgram

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *LoyaltyProgram) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasLoyaltyProgram
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = LoyaltyProgram(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v LoyaltyProgram) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasLoyaltyProgram(v), v.Extra)
}

// ProgramListResult defines the API response data: Get loyalty program list.
type ProgramListResult struct {
	// Items maps to "items": Loyalty Program list.
	Items []LoyaltyProgram `json:"items,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasProgramListResult prevents recursion during JSON marshaling and unmarshaling.
type aliasProgramListResult ProgramListResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *ProgramListResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasProgramListResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = ProgramListResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v ProgramListResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasProgramListResult(v), v.Extra)
}

// ProgramCreateParams defines the request payload: Create loyalty program.
type ProgramCreateParams struct {
	// Description maps to "description": Optional description of the loyalty program (max 256 chars).
	Description string `json:"description,omitzero"`
	// DocumentID maps to "documentId": Optional unique document ID.
	DocumentID string `json:"documentId,omitzero"`
	// Meta maps to "meta": Optional metadata related to the loyalty program.
	Meta map[string]any `json:"meta,omitzero"`
	// Name maps to "name": Required name of the loyalty program (max 128 chars).
	Name string `json:"name"`
}

// ProgramUpdateParams defines the request payload: Update loyalty program.
type ProgramUpdateParams struct {
	// Description maps to "description": Loyalty Program description.
	Description string `json:"description,omitzero"`
	// Meta maps to "meta": Loyalty Program meta data.
	Meta map[string]any `json:"meta,omitzero"`
	// Name maps to "name": Loyalty Program name.
	Name string `json:"name"`
}

// ProgramUpdatePartialParams defines the request payload: Partially update loyalty program.
type ProgramUpdatePartialParams struct {
	// Description maps to "description": Loyalty Program description.
	Description string `json:"description,omitzero"`
	// Meta maps to "meta": Loyalty Program meta data.
	Meta map[string]any `json:"meta,omitzero"`
	// Name maps to "name": Loyalty Program name.
	Name string `json:"name,omitzero"`
}

// ProgramGetAccountInfoResultBalanceItem holds structured API response data with 3 typed fields.
type ProgramGetAccountInfoResultBalanceItem struct {
	// BalanceDefinitionID maps to "balanceDefinitionId": Unique identifier for the balance definition).
	BalanceDefinitionID string `json:"balanceDefinitionId,omitzero"`
	// BalanceDefinitionName maps to "balanceDefinitionName": Name of the balance definition.
	BalanceDefinitionName string `json:"balanceDefinitionName,omitzero"`
	// Value maps to "value": The amount of the balance.
	Value Decimal `json:"value,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasProgramGetAccountInfoResultBalanceItem prevents recursion during JSON marshaling and unmarshaling.
type aliasProgramGetAccountInfoResultBalanceItem ProgramGetAccountInfoResultBalanceItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *ProgramGetAccountInfoResultBalanceItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasProgramGetAccountInfoResultBalanceItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = ProgramGetAccountInfoResultBalanceItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v ProgramGetAccountInfoResultBalanceItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasProgramGetAccountInfoResultBalanceItem(v), v.Extra)
}

// ProgramGetAccountInfoResultBalance defines the API response data: Balance details for the subscription.
type ProgramGetAccountInfoResultBalance struct {
	// Balances maps to "balances": List of balance details associated with the contact.
	Balances []ProgramGetAccountInfoResultBalanceItem `json:"balances,omitzero"`
	// ContactID maps to "contactId": Unique identifier of the contact.
	ContactID int64 `json:"contactId,omitzero"`
	// LoyaltyProgramID maps to "loyaltyProgramId": Unique identifier of the loyalty program.
	LoyaltyProgramID string `json:"loyaltyProgramId,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasProgramGetAccountInfoResultBalance prevents recursion during JSON marshaling and unmarshaling.
type aliasProgramGetAccountInfoResultBalance ProgramGetAccountInfoResultBalance

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *ProgramGetAccountInfoResultBalance) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasProgramGetAccountInfoResultBalance
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = ProgramGetAccountInfoResultBalance(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v ProgramGetAccountInfoResultBalance) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasProgramGetAccountInfoResultBalance(v), v.Extra)
}

// ProgramGetAccountInfoResultMemberItem holds structured API response data with 3 typed fields.
type ProgramGetAccountInfoResultMemberItem struct {
	// CreatedAt maps to "createdAt": Timestamp when the member was created.
	CreatedAt string `json:"createdAt,omitzero"`
	// MemberContactID maps to "memberContactId": Unique identifier of the member.
	MemberContactID int64 `json:"memberContactId,omitzero"`
	// UpdatedAt maps to "updatedAt": Timestamp when the member was last updated.
	UpdatedAt string `json:"updatedAt,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasProgramGetAccountInfoResultMemberItem prevents recursion during JSON marshaling and unmarshaling.
type aliasProgramGetAccountInfoResultMemberItem ProgramGetAccountInfoResultMemberItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *ProgramGetAccountInfoResultMemberItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasProgramGetAccountInfoResultMemberItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = ProgramGetAccountInfoResultMemberItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v ProgramGetAccountInfoResultMemberItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasProgramGetAccountInfoResultMemberItem(v), v.Extra)
}

// ProgramGetAccountInfoResultMembership defines the API response data: Membership details of the subscription.
type ProgramGetAccountInfoResultMembership struct {
	// CreatedAt maps to "createdAt": Timestamp when the subscription was created.
	CreatedAt string `json:"createdAt,omitzero"`
	// LoyaltySubscriptionID maps to "loyaltySubscriptionId": Unique identifier of the loyalty subscription.
	LoyaltySubscriptionID string `json:"loyaltySubscriptionId,omitzero"`
	// UpdatedAt maps to "updatedAt": Timestamp when the subscription was last updated.
	UpdatedAt string `json:"updatedAt,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasProgramGetAccountInfoResultMembership prevents recursion during JSON marshaling and unmarshaling.
type aliasProgramGetAccountInfoResultMembership ProgramGetAccountInfoResultMembership

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *ProgramGetAccountInfoResultMembership) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasProgramGetAccountInfoResultMembership
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = ProgramGetAccountInfoResultMembership(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v ProgramGetAccountInfoResultMembership) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasProgramGetAccountInfoResultMembership(v), v.Extra)
}

// ProgramGetAccountInfoResultRewardItem holds structured API response data with 14 typed fields.
type ProgramGetAccountInfoResultRewardItem struct {
	// Code maps to "code": Reward code assigned to the contact.
	Code string `json:"code,omitzero"`
	// ContactID maps to "contactId": Unique identifier of the contact.
	ContactID int64 `json:"contactId,omitzero"`
	// CreatedAt maps to "createdAt": Timestamp when the reward was created.
	CreatedAt string `json:"createdAt,omitzero"`
	// ExpirationDate maps to "expirationDate": Expiration date of the reward.
	ExpirationDate string `json:"expirationDate,omitzero"`
	// ID maps to "id": Unique identifier of the reward.
	ID string `json:"id,omitzero"`
	// LoyaltyProgramID maps to "loyaltyProgramId": Unique identifier of the loyalty program.
	LoyaltyProgramID string `json:"loyaltyProgramId,omitzero"`
	// Meta maps to "meta": Additional metadata related to the reward.
	Meta map[string]any `json:"meta,omitzero"`
	// PublicDescription maps to "publicDescription": Customer-facing description of the reward, as configured on the reward definition.
	PublicDescription string `json:"publicDescription,omitzero"`
	// RewardID maps to "rewardId": Unique identifier of the reward definition.
	RewardID string `json:"rewardId,omitzero"`
	// RewardName maps to "rewardName": Customer-facing name of the reward.
	RewardName string `json:"rewardName,omitzero"`
	// Unit maps to "unit": Unit the reward's value is expressed in — one of the currency codes listed below, or PERCENT.
	Unit string `json:"unit,omitzero"`
	// UpdatedAt maps to "updatedAt": Timestamp when the reward was last updated.
	UpdatedAt string `json:"updatedAt,omitzero"`
	// ValidFrom maps to "validFrom": Date from which the voucher becomes valid.
	ValidFrom string `json:"validFrom,omitzero"`
	// Value maps to "value": The value recorded when this reward was attributed to the contact — a snapshot, not necessarily the reward's current configured value.
	Value Decimal `json:"value,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasProgramGetAccountInfoResultRewardItem prevents recursion during JSON marshaling and unmarshaling.
type aliasProgramGetAccountInfoResultRewardItem ProgramGetAccountInfoResultRewardItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *ProgramGetAccountInfoResultRewardItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasProgramGetAccountInfoResultRewardItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = ProgramGetAccountInfoResultRewardItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v ProgramGetAccountInfoResultRewardItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasProgramGetAccountInfoResultRewardItem(v), v.Extra)
}

// ProgramGetAccountInfoResultTierItem holds structured API response data with 9 typed fields.
type ProgramGetAccountInfoResultTierItem struct {
	// ContactID maps to "contactId": Unique identifier of the contact.
	ContactID int64 `json:"contactId,omitzero"`
	// CreatedAt maps to "createdAt": Timestamp when the tier was assigned.
	CreatedAt string `json:"createdAt,omitzero"`
	// GroupID maps to "groupId": Unique identifier of the group associated with the tier.
	GroupID string `json:"groupId,omitzero"`
	// GroupName maps to "groupName": Name of the group associated with the tier.
	GroupName string `json:"groupName,omitzero"`
	// LoyaltyProgramID maps to "loyaltyProgramId": Unique identifier of the loyalty program.
	LoyaltyProgramID string `json:"loyaltyProgramId,omitzero"`
	// Meta maps to "meta": Additional metadata related to the tier.
	Meta map[string]any `json:"meta,omitzero"`
	// TierID maps to "tierId": Unique identifier of the tier.
	TierID string `json:"tierId,omitzero"`
	// TierName maps to "tierName": Name of the tier.
	TierName string `json:"tierName,omitzero"`
	// UpdatedAt maps to "updatedAt": Timestamp when the tier was last updated.
	UpdatedAt string `json:"updatedAt,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasProgramGetAccountInfoResultTierItem prevents recursion during JSON marshaling and unmarshaling.
type aliasProgramGetAccountInfoResultTierItem ProgramGetAccountInfoResultTierItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *ProgramGetAccountInfoResultTierItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasProgramGetAccountInfoResultTierItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = ProgramGetAccountInfoResultTierItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v ProgramGetAccountInfoResultTierItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasProgramGetAccountInfoResultTierItem(v), v.Extra)
}

// ProgramGetAccountInfoResult defines the API response data: Get Subscription Data.
type ProgramGetAccountInfoResult struct {
	// Balance maps to "balance": Balance details for the subscription.
	Balance *ProgramGetAccountInfoResultBalance `json:"balance,omitzero"`
	// LoyaltyProgramName maps to "loyaltyProgramName": Name of the loyalty program.
	LoyaltyProgramName string `json:"loyaltyProgramName,omitzero"`
	// Members maps to "members": List of members associated with the subscription.
	Members []ProgramGetAccountInfoResultMemberItem `json:"members,omitzero"`
	// Membership maps to "membership": Membership details of the subscription.
	Membership *ProgramGetAccountInfoResultMembership `json:"membership,omitzero"`
	// Reward maps to "reward": List of rewards associated with the subscription.
	Reward []ProgramGetAccountInfoResultRewardItem `json:"reward,omitzero"`
	// Tier maps to "tier": List of tier assignments for the subscription.
	Tier []ProgramGetAccountInfoResultTierItem `json:"tier,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasProgramGetAccountInfoResult prevents recursion during JSON marshaling and unmarshaling.
type aliasProgramGetAccountInfoResult ProgramGetAccountInfoResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *ProgramGetAccountInfoResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasProgramGetAccountInfoResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = ProgramGetAccountInfoResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v ProgramGetAccountInfoResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasProgramGetAccountInfoResult(v), v.Extra)
}

// ProgramAddSubscriptionMemberParams defines the request payload: Create subscription member.
type ProgramAddSubscriptionMemberParams struct {
	// ContactID maps to "contactId": Required if LoyaltySubscriptionId is not provided, must be greater than 0.
	ContactID *int64 `json:"contactId,omitzero"`
	// LoyaltySubscriptionID maps to "loyaltySubscriptionId": Required if ContactId is not provided, max length 64.
	LoyaltySubscriptionID string `json:"loyaltySubscriptionId,omitzero"`
	// MemberContactIDs maps to "memberContactIds": Required, each item must be greater than or equal to 1.
	MemberContactIDs []int64 `json:"memberContactIds"`
}

// ProgramAddSubscriptionMemberResult defines the API response data: Create subscription member.
type ProgramAddSubscriptionMemberResult struct {
	// OrganizationID maps to "organizationId": Unique identifier of the organization.
	OrganizationID int64 `json:"organizationId,omitzero"`
	// OwnerContactID maps to "ownerContactId": Unique identifier of the subscription owner.
	OwnerContactID int64 `json:"ownerContactId,omitzero"`
	// MemberContactIDs maps to "memberContactIds": List of unique member contact IDs.
	MemberContactIDs []int64 `json:"memberContactIds,omitzero"`
	// CreatedAt maps to "createdAt": Timestamp when the subscription member was created.
	CreatedAt string `json:"createdAt,omitzero"`
	// UpdatedAt maps to "updatedAt": Timestamp when the subscription member was last updated.
	UpdatedAt string `json:"updatedAt,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasProgramAddSubscriptionMemberResult prevents recursion during JSON marshaling and unmarshaling.
type aliasProgramAddSubscriptionMemberResult ProgramAddSubscriptionMemberResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *ProgramAddSubscriptionMemberResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasProgramAddSubscriptionMemberResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = ProgramAddSubscriptionMemberResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v ProgramAddSubscriptionMemberResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasProgramAddSubscriptionMemberResult(v), v.Extra)
}

// ProgramCreateSubscriptionParams defines the request payload: Create subscription.
type ProgramCreateSubscriptionParams struct {
	// ContactID maps to "contactId": Required contact ID; must be greater than 0.
	ContactID int64 `json:"contactId"`
	// LoyaltySubscriptionID maps to "loyaltySubscriptionId": Optional subscription ID (max length 64).
	LoyaltySubscriptionID string `json:"loyaltySubscriptionId,omitzero"`
	// CreationDate maps to "creationDate": Optional creation date in ISO 8601 format (YYYY-MM-DDThh:mm:ss.ffffff+HH:MM).
	CreationDate string `json:"creationDate,omitzero"`
	// Meta maps to "meta": Optional metadata associated with the subscription.
	Meta map[string]any `json:"meta,omitzero"`
}

// ProgramCreateSubscriptionResult defines the API response data: Create subscription.
type ProgramCreateSubscriptionResult struct {
	// OrganizationID maps to "organizationId": Unique identifier of the organization.
	OrganizationID int64 `json:"organizationId,omitzero"`
	// LoyaltyProgramID maps to "loyaltyProgramId": Unique identifier of the loyalty program.
	LoyaltyProgramID string `json:"loyaltyProgramId,omitzero"`
	// VersionID maps to "versionId": Version number of the subscription.
	VersionID int64 `json:"versionId,omitzero"`
	// ContactID maps to "contactId": Unique identifier of the contact.
	ContactID int64 `json:"contactId,omitzero"`
	// LoyaltySubscriptionID maps to "loyaltySubscriptionId": Unique identifier of the subscription.
	LoyaltySubscriptionID string `json:"loyaltySubscriptionId,omitzero"`
	// Meta maps to "meta": Metadata associated with the subscription.
	Meta map[string]any `json:"meta,omitzero"`
	// CreatedAt maps to "createdAt": Timestamp when the subscription was created.
	CreatedAt string `json:"createdAt,omitzero"`
	// UpdatedAt maps to "updatedAt": Timestamp when the subscription was last updated.
	UpdatedAt string `json:"updatedAt,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasProgramCreateSubscriptionResult prevents recursion during JSON marshaling and unmarshaling.
type aliasProgramCreateSubscriptionResult ProgramCreateSubscriptionResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *ProgramCreateSubscriptionResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasProgramCreateSubscriptionResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = ProgramCreateSubscriptionResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v ProgramCreateSubscriptionResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasProgramCreateSubscriptionResult(v), v.Extra)
}

// RewardGetCodeCountResult defines the API response data: Get code count.
type RewardGetCodeCountResult struct {
	// Count maps to "count": Number of codes.
	Count int64 `json:"count,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasRewardGetCodeCountResult prevents recursion during JSON marshaling and unmarshaling.
type aliasRewardGetCodeCountResult RewardGetCodeCountResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *RewardGetCodeCountResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasRewardGetCodeCountResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = RewardGetCodeCountResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v RewardGetCodeCountResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasRewardGetCodeCountResult(v), v.Extra)
}

// RewardListOffersResultItem holds structured API response data with 9 typed fields.
type RewardListOffersResultItem struct {
	// CreatedAt maps to "createdAt": Timestamp for when this reward was created.
	CreatedAt string `json:"createdAt,omitzero"`
	// EndDate maps to "endDate": Timestamp for when this reward attribution ended.
	EndDate string `json:"endDate,omitzero"`
	// ID maps to "id": Unique identifier for the reward.
	ID string `json:"id,omitzero"`
	// LoyaltyProgramID maps to "loyaltyProgramId": Loyalty Program to which current reward is associated.
	LoyaltyProgramID string `json:"loyaltyProgramId,omitzero"`
	// Name maps to "name": Name of the reward.
	Name string `json:"name,omitzero"`
	// PublicImage maps to "publicImage": Public image of the reward.
	PublicImage string `json:"publicImage,omitzero"`
	// StartDate maps to "startDate": Timestamp for when this reward attribution started.
	StartDate string `json:"startDate,omitzero"`
	// State maps to "state": State of the reward.
	State string `json:"state,omitzero"`
	// UpdatedAt maps to "updatedAt": Timestamp for when this reward attribution was updated.
	UpdatedAt string `json:"updatedAt,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasRewardListOffersResultItem prevents recursion during JSON marshaling and unmarshaling.
type aliasRewardListOffersResultItem RewardListOffersResultItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *RewardListOffersResultItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasRewardListOffersResultItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = RewardListOffersResultItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v RewardListOffersResultItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasRewardListOffersResultItem(v), v.Extra)
}

// RewardListOffersResult defines the API response data: Get Reward Page API.
type RewardListOffersResult struct {
	// Items maps to "items": Items for the current reward.
	Items []RewardListOffersResultItem `json:"items,omitzero"`
	// TotalCount maps to "totalCount": Count of the associated parameter in current reward.
	TotalCount int64 `json:"totalCount,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasRewardListOffersResult prevents recursion during JSON marshaling and unmarshaling.
type aliasRewardListOffersResult RewardListOffersResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *RewardListOffersResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasRewardListOffersResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = RewardListOffersResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v RewardListOffersResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasRewardListOffersResult(v), v.Extra)
}

// RewardCreateOfferParams defines the request payload: Create a reward.
type RewardCreateOfferParams struct {
	// Name maps to "name": Internal name of the reward.
	Name string `json:"name"`
	// PublicDescription maps to "publicDescription": Public facing description of the reward.
	PublicDescription string `json:"publicDescription,omitzero"`
	// PublicImage maps to "publicImage": URL of the public image for the reward.
	PublicImage string `json:"publicImage,omitzero"`
	// PublicName maps to "publicName": Public facing name of the reward.
	PublicName string `json:"publicName,omitzero"`
}

// RewardCreateOfferResult defines the API response data: Create a reward.
type RewardCreateOfferResult struct {
	// ID maps to "id": Unique identifier for the reward.
	ID string `json:"id,omitzero"`
	// LoyaltyProgramID maps to "loyaltyProgramId": Loyalty program to which the reward belongs.
	LoyaltyProgramID string `json:"loyaltyProgramId,omitzero"`
	// Name maps to "name": Name of the reward.
	Name string `json:"name,omitzero"`
	// PublicDescription maps to "publicDescription": Public description of the reward.
	PublicDescription string `json:"publicDescription,omitzero"`
	// PublicImage maps to "publicImage": Public image URL of the reward.
	PublicImage string `json:"publicImage,omitzero"`
	// PublicName maps to "publicName": Public name of the reward.
	PublicName string `json:"publicName,omitzero"`
	// CreatedAt maps to "createdAt": Timestamp when the reward was created.
	CreatedAt string `json:"createdAt,omitzero"`
	// UpdatedAt maps to "updatedAt": Timestamp when the reward was last updated.
	UpdatedAt string `json:"updatedAt,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasRewardCreateOfferResult prevents recursion during JSON marshaling and unmarshaling.
type aliasRewardCreateOfferResult RewardCreateOfferResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *RewardCreateOfferResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasRewardCreateOfferResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = RewardCreateOfferResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v RewardCreateOfferResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasRewardCreateOfferResult(v), v.Extra)
}

// RewardCreateVoucherParams defines the request payload: Create a voucher.
type RewardCreateVoucherParams struct {
	// Code maps to "code": Code generated to attribute reward to a contact.
	Code string `json:"code,omitzero"`
	// ContactID maps to "contactId": Contact to attribute the reward.
	ContactID *int64 `json:"contactId,omitzero"`
	// ExpirationDate maps to "expirationDate": Reward expiration date.
	ExpirationDate string `json:"expirationDate,omitzero"`
	// LoyaltySubscriptionID maps to "loyaltySubscriptionId": One of contactId or loyaltySubscriptionId is required.
	LoyaltySubscriptionID string `json:"loyaltySubscriptionId,omitzero"`
	// Meta maps to "meta": Offer meta information (key/value object)
	Meta map[string]any `json:"meta,omitzero"`
	// RewardID maps to "rewardId": Reward id.
	RewardID string `json:"rewardId"`
	// Value maps to "value": Value of the selected reward config.
	Value Decimal `json:"value,omitzero"`
	// ValidFrom maps to "validFrom": Date from which the voucher becomes valid.
	ValidFrom string `json:"validFrom,omitzero"`
}

// RewardCreateVoucherResult defines the API response data: Create a voucher.
type RewardCreateVoucherResult struct {
	// Code maps to "code": Generated code.
	Code string `json:"code,omitzero"`
	// ConsumedAt maps to "consumedAt": Timestamp for when this reward was consumed.
	ConsumedAt string `json:"consumedAt,omitzero"`
	// ContactID maps to "contactId": Id of the contact that attributed the reward.
	ContactID int64 `json:"contactId,omitzero"`
	// CreatedAt maps to "createdAt": Timestamp for when this reward was created.
	CreatedAt string `json:"createdAt,omitzero"`
	// ExpirationDate maps to "expirationDate": Expiration date of the reward.
	ExpirationDate string `json:"expirationDate,omitzero"`
	// ID maps to "id": Unique identifier.
	ID string `json:"id,omitzero"`
	// LoyaltyProgramID maps to "loyaltyProgramId": Loyalty Program Id to which attributed reward belongs.
	LoyaltyProgramID string `json:"loyaltyProgramId,omitzero"`
	// Meta maps to "meta": Additional data to define the reward.
	Meta map[string]any `json:"meta,omitzero"`
	// RewardID maps to "rewardId": Unique identifier for the reward.
	RewardID string `json:"rewardId,omitzero"`
	// UpdatedAt maps to "updatedAt": Timestamp for when this reward was updated.
	UpdatedAt string `json:"updatedAt,omitzero"`
	// Value maps to "value": Value of the selected reward config.
	Value Decimal `json:"value,omitzero"`
	// ValidFrom maps to "validFrom": Date from which the voucher becomes valid.
	ValidFrom string `json:"validFrom,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasRewardCreateVoucherResult prevents recursion during JSON marshaling and unmarshaling.
type aliasRewardCreateVoucherResult RewardCreateVoucherResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *RewardCreateVoucherResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasRewardCreateVoucherResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = RewardCreateVoucherResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v RewardCreateVoucherResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasRewardCreateVoucherResult(v), v.Extra)
}

// RewardRedeemVoucherParamsOrderBilling defines the request payload: Billing information for the order.
type RewardRedeemVoucherParamsOrderBilling struct {
	// Address maps to "address": Address of the user.
	Address string `json:"address,omitzero"`
	// City maps to "city": City of the user.
	City string `json:"city,omitzero"`
	// CountryCode maps to "countryCode": Country code of the user.
	CountryCode string `json:"countryCode,omitzero"`
	// PaymentMethod maps to "paymentMethod": Payment method opted by the user.
	PaymentMethod string `json:"paymentMethod,omitzero"`
	// Phone maps to "phone": Phone number of the user.
	Phone *int64 `json:"phone,omitzero"`
	// PostCode maps to "postCode": Postal Code of user's location.
	PostCode *int64 `json:"postCode,omitzero"`
	// Region maps to "region": Region where user resides.
	Region string `json:"region,omitzero"`
}

// RewardRedeemVoucherParamsOrderIdentifiers defines the request payload: Additional identifiers for the order.
type RewardRedeemVoucherParamsOrderIdentifiers struct {
	// ExtID maps to "ext_id": External identifier for the order.
	ExtID string `json:"ext_id,omitzero"`
	// LoyaltySubscriptionID maps to "loyalty_subscription_id": Identifier for the loyalty subscription.
	LoyaltySubscriptionID string `json:"loyalty_subscription_id,omitzero"`
}

// RewardRedeemVoucherParamsOrderProductItem holds structured request payload with 5 typed fields.
type RewardRedeemVoucherParamsOrderProductItem struct {
	// Category maps to "category": List of categories the product belongs to.
	Category []string `json:"category,omitzero"`
	// Price maps to "price": Price of the product.
	Price Decimal `json:"price,omitzero"`
	// ProductID maps to "productId": Unique identifier for the product.
	ProductID string `json:"productId,omitzero"`
	// Quantity maps to "quantity": Quantity of the product.
	Quantity Decimal `json:"quantity,omitzero"`
	// VariantID maps to "variantId": Identifier for the product variant.
	VariantID string `json:"variantId,omitzero"`
}

// RewardRedeemVoucherParamsOrder defines the request payload: Order details for the redemption.
type RewardRedeemVoucherParamsOrder struct {
	// Amount maps to "amount": Total amount of the order.
	Amount Decimal `json:"amount,omitzero"`
	// Billing maps to "billing": Billing information for the order.
	Billing *RewardRedeemVoucherParamsOrderBilling `json:"billing,omitzero"`
	// ContactID maps to "contact_id": Unique identifier for the contact.
	ContactID *int64 `json:"contact_id,omitzero"`
	// Coupons maps to "coupons": List of coupon codes applied to the order.
	Coupons []string `json:"coupons,omitzero"`
	// CreatedAt maps to "createdAt": Timestamp when the order was created.
	CreatedAt string `json:"createdAt,omitzero"`
	// Email maps to "email": Email address associated with the order.
	Email string `json:"email,omitzero"`
	// ID maps to "id": Unique identifier for the order.
	ID string `json:"id,omitzero"`
	// Identifiers maps to "identifiers": Additional identifiers for the order.
	Identifiers *RewardRedeemVoucherParamsOrderIdentifiers `json:"identifiers,omitzero"`
	// Products maps to "products": List of products in the order.
	Products []RewardRedeemVoucherParamsOrderProductItem `json:"products,omitzero"`
	// Status maps to "status": Current status of the order.
	Status string `json:"status,omitzero"`
	// StoreID maps to "storeId": Identifier for the store where the order was placed.
	StoreID string `json:"storeId,omitzero"`
	// UpdatedAt maps to "updatedAt": Timestamp when the order was last updated.
	UpdatedAt string `json:"updatedAt,omitzero"`
}

// RewardRedeemVoucherParams defines the request payload: Create redeem voucher request.
type RewardRedeemVoucherParams struct {
	// AttributedRewardID maps to "attributedRewardId": Unique identifier for the attributed reward.
	AttributedRewardID string `json:"attributedRewardId,omitzero"`
	// Code maps to "code": Redemption code for the reward.
	Code string `json:"code,omitzero"`
	// ContactID maps to "contactId": Unique identifier for the contact.
	ContactID *int64 `json:"contactId,omitzero"`
	// LoyaltySubscriptionID maps to "loyaltySubscriptionId": Identifier for the loyalty subscription.
	LoyaltySubscriptionID string `json:"loyaltySubscriptionId,omitzero"`
	// Meta maps to "meta": Additional metadata associated with the redeem request.
	Meta map[string]any `json:"meta,omitzero"`
	// Order maps to "order": Order details for the redemption.
	Order *RewardRedeemVoucherParamsOrder `json:"order,omitzero"`
	// RewardID maps to "rewardId": Unique identifier for the reward.
	RewardID string `json:"rewardId,omitzero"`
	// Ttl maps to "ttl": Time to live in seconds for the redemption request.
	Ttl *int64 `json:"ttl,omitzero"`
	// AutoComplete maps to "autoComplete": Whether the redemption should be automatically completed.
	AutoComplete *bool `json:"autoComplete,omitzero"`
}

// Redeem defines the API response data: Create redeem voucher request.
type Redeem struct {
	// CancelledAt maps to "cancelledAt": Timestamp when the redemption was cancelled.
	CancelledAt string `json:"cancelledAt,omitzero"`
	// CompletedAt maps to "completedAt": Timestamp when the redemption was completed.
	CompletedAt string `json:"completedAt,omitzero"`
	// ContactID maps to "contactId": Unique identifier for the contact.
	ContactID int64 `json:"contactId,omitzero"`
	// CreatedAt maps to "createdAt": Timestamp when the redemption was created.
	CreatedAt string `json:"createdAt,omitzero"`
	// DebitTransactionID maps to "debitTransactionId": Unique identifier for the debit transaction.
	DebitTransactionID string `json:"debitTransactionId,omitzero"`
	// ExpiresAt maps to "expiresAt": Timestamp when the redemption expires.
	ExpiresAt string `json:"expiresAt,omitzero"`
	// ID maps to "id": Unique identifier for the redemption.
	ID string `json:"id,omitzero"`
	// LoyaltyProgramID maps to "loyaltyProgramId": Unique identifier for the loyalty program.
	LoyaltyProgramID string `json:"loyaltyProgramId,omitzero"`
	// Meta maps to "meta": Additional metadata associated with the redemption.
	Meta map[string]any `json:"meta,omitzero"`
	// RejectReason maps to "rejectReason": Reason for rejection if the redemption was rejected.
	RejectReason string `json:"rejectReason,omitzero"`
	// RejectedAt maps to "rejectedAt": Timestamp when the redemption was rejected.
	RejectedAt string `json:"rejectedAt,omitzero"`
	// RewardAttributionID maps to "rewardAttributionId": Unique identifier for the reward attribution.
	RewardAttributionID string `json:"rewardAttributionId,omitzero"`
	// Status maps to "status": Current status of the redemption.
	Status string `json:"status,omitzero"`
	// UpdatedAt maps to "updatedAt": Timestamp when the redemption was last updated.
	UpdatedAt string `json:"updatedAt,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasRedeem prevents recursion during JSON marshaling and unmarshaling.
type aliasRedeem Redeem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *Redeem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasRedeem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = Redeem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v Redeem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasRedeem(v), v.Extra)
}

// RewardValidateParams defines the request payload: Validate a reward.
type RewardValidateParams struct {
	// AttributedRewardID maps to "attributedRewardId": Unique identifier for the attributed reward.
	AttributedRewardID string `json:"attributedRewardId,omitzero"`
	// Code maps to "code": Validation code for the reward.
	Code string `json:"code,omitzero"`
	// ContactID maps to "contactId": Unique identifier for the contact.
	ContactID *int64 `json:"contactId,omitzero"`
	// LoyaltySubscriptionID maps to "loyaltySubscriptionId": Identifier for the loyalty subscription.
	LoyaltySubscriptionID string `json:"loyaltySubscriptionId,omitzero"`
	// PointOfSellID maps to "pointOfSellId": Identifier for the point of sale.
	PointOfSellID string `json:"pointOfSellId,omitzero"`
	// RewardID maps to "rewardId": Unique identifier for the reward.
	RewardID string `json:"rewardId,omitzero"`
}

// RewardValidateResult defines the API response data: Validate a reward.
type RewardValidateResult struct {
	// Authorize maps to "authorize": Boolean value to authorize a reward or not.
	Authorize bool `json:"authorize,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasRewardValidateResult prevents recursion during JSON marshaling and unmarshaling.
type aliasRewardValidateResult RewardValidateResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *RewardValidateResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasRewardValidateResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = RewardValidateResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v RewardValidateResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasRewardValidateResult(v), v.Extra)
}

// RewardGetResultGenerator defines the API response data: object.
type RewardGetResultGenerator struct {
	// CreatedAt maps to "createdAt": Timestamp when the reward was created.
	CreatedAt string `json:"createdAt,omitzero"`
	// Description maps to "description": Public facing description of the reward.
	Description string `json:"description,omitzero"`
	// ID maps to "id": Unique identifier for the reward.
	ID string `json:"id,omitzero"`
	// Name maps to "name": Name of the reward.
	Name string `json:"name,omitzero"`
	// Pattern maps to "pattern": Generated pattern.
	Pattern string `json:"pattern,omitzero"`
	// UpdatedAt maps to "updatedAt": Timestamp when the reward was created.
	UpdatedAt string `json:"updatedAt,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasRewardGetResultGenerator prevents recursion during JSON marshaling and unmarshaling.
type aliasRewardGetResultGenerator RewardGetResultGenerator

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *RewardGetResultGenerator) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasRewardGetResultGenerator
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = RewardGetResultGenerator(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v RewardGetResultGenerator) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasRewardGetResultGenerator(v), v.Extra)
}

// RewardGetResultLimitItem holds structured API response data with 8 typed fields.
type RewardGetResultLimitItem struct {
	// CreatedAt maps to "createdAt": Timestamp when the reward limit was created.
	CreatedAt string `json:"createdAt,omitzero"`
	// DurationUnit maps to "durationUnit": Unit of time for the reward limit's availability (e.g., day/week/month/year).
	DurationUnit string `json:"durationUnit,omitzero"`
	// DurationValue maps to "durationValue": Number of days/weeks/month/year for reward limit.
	DurationValue int64 `json:"durationValue,omitzero"`
	// LimitValue maps to "limitValue": Value of the limit.
	LimitValue int64 `json:"limitValue,omitzero"`
	// RewardLimitID maps to "rewardLimitId": Unique identifier for the reward limit.
	RewardLimitID string `json:"rewardLimitId,omitzero"`
	// SlidingSchedule maps to "slidingSchedule": Select true to calculate all redeems/attributions from the previous value of selected durationUnit to the current time.
	SlidingSchedule bool `json:"slidingSchedule,omitzero"`
	// Type maps to "type": Type of reward.
	Type string `json:"type,omitzero"`
	// UpdatedAt maps to "updatedAt": Timestamp when the reward limit was created.
	UpdatedAt string `json:"updatedAt,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasRewardGetResultLimitItem prevents recursion during JSON marshaling and unmarshaling.
type aliasRewardGetResultLimitItem RewardGetResultLimitItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *RewardGetResultLimitItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasRewardGetResultLimitItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = RewardGetResultLimitItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v RewardGetResultLimitItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasRewardGetResultLimitItem(v), v.Extra)
}

// RewardGetResultProductItem holds structured API response data with 4 typed fields.
type RewardGetResultProductItem struct {
	// CreatedAt maps to "createdAt": Timestamp when the product was created.
	CreatedAt string `json:"createdAt,omitzero"`
	// ImageRef maps to "imageRef": URL of the product image.
	ImageRef string `json:"imageRef,omitzero"`
	// ProductID maps to "productId": Unique identifier for the product.
	ProductID string `json:"productId,omitzero"`
	// Value maps to "value": string.
	Value string `json:"value,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasRewardGetResultProductItem prevents recursion during JSON marshaling and unmarshaling.
type aliasRewardGetResultProductItem RewardGetResultProductItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *RewardGetResultProductItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasRewardGetResultProductItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = RewardGetResultProductItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v RewardGetResultProductItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasRewardGetResultProductItem(v), v.Extra)
}

// RewardGetResultRewardConfigs defines the API response data: object.
type RewardGetResultRewardConfigs struct {
	// Attribution maps to "attribution": Attribution config of the reward.
	Attribution string `json:"attribution,omitzero"`
	// Code maps to "code": Code config of the reward.
	Code string `json:"code,omitzero"`
	// Value maps to "value": Value config of the reward.
	Value string `json:"value,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasRewardGetResultRewardConfigs prevents recursion during JSON marshaling and unmarshaling.
type aliasRewardGetResultRewardConfigs RewardGetResultRewardConfigs

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *RewardGetResultRewardConfigs) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasRewardGetResultRewardConfigs
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = RewardGetResultRewardConfigs(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v RewardGetResultRewardConfigs) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasRewardGetResultRewardConfigs(v), v.Extra)
}

// NodeResult defines the API response data: Schema for nodeResponse.
type NodeResult struct {
	// Args maps to "args": array[object].
	Args []NodeResult `json:"args,omitzero"`
	// Array maps to "array": Array values for rule definition.
	Array []NodeResult `json:"array,omitzero"`
	// Boolean maps to "boolean": Boolean values for rule definition.
	Boolean bool `json:"boolean,omitzero"`
	// Description maps to "description": Description for rule definition.
	Description string `json:"description,omitzero"`
	// Float maps to "float": Float values for rule definition.
	Float Decimal `json:"float,omitzero"`
	// Int maps to "int": int64.
	Int int64 `json:"int,omitzero"`
	// Op maps to "op": Operator selected for rule definition.
	Op string `json:"op,omitzero"`
	// String maps to "string": Boolean values for rule definition.
	String string `json:"string,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasNodeResult prevents recursion during JSON marshaling and unmarshaling.
type aliasNodeResult NodeResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *NodeResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasNodeResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = NodeResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v NodeResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasNodeResult(v), v.Extra)
}

// ValueResult defines the API response data: Schema for valueResponse.
type ValueResult struct {
	// Array maps to "array": Array values to define the rule.
	Array []ValueResult `json:"array,omitzero"`
	// Boolean maps to "boolean": Boolean values for rule definition.
	Boolean bool `json:"boolean,omitzero"`
	// ContactProperty maps to "contactProperty": string.
	ContactProperty string `json:"contactProperty,omitzero"`
	// Date maps to "date": Selected date for rule definition.
	Date string `json:"date,omitzero"`
	// EventProperty maps to "eventProperty": Selected event property for rule definition.
	EventProperty string `json:"eventProperty,omitzero"`
	// Expression maps to "expression": Created expression for rule definition.
	Expression *NodeResult `json:"expression,omitzero"`
	// Number maps to "number": Boolean values for rule definition.
	Number Decimal `json:"number,omitzero"`
	// String maps to "string": String values for rule definition.
	String string `json:"string,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasValueResult prevents recursion during JSON marshaling and unmarshaling.
type aliasValueResult ValueResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *ValueResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasValueResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = ValueResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v ValueResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasValueResult(v), v.Extra)
}

// RuleConditionResult defines the API response data: Schema for ruleConditionResponse.
type RuleConditionResult struct {
	// And maps to "and": Metric to indicate AND between rules.
	And []RuleConditionResult `json:"and,omitzero"`
	// Lhs maps to "lhs": Condition of the rule.
	Lhs *ValueResult `json:"lhs,omitzero"`
	// Op maps to "op": Selected operator for the rule.
	Op string `json:"op,omitzero"`
	// Or maps to "or": Metric to indicate OR between rules.
	Or []RuleConditionResult `json:"or,omitzero"`
	// Rhs maps to "rhs": Action of the rule.
	Rhs *ValueResult `json:"rhs,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasRuleConditionResult prevents recursion during JSON marshaling and unmarshaling.
type aliasRuleConditionResult RuleConditionResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *RuleConditionResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasRuleConditionResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = RuleConditionResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v RuleConditionResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasRuleConditionResult(v), v.Extra)
}

// RewardGetResultRuleEvent defines the API response data: Selected event in the rule.
type RewardGetResultRuleEvent struct {
	// Name maps to "name": Name of the event.
	Name string `json:"name,omitzero"`
	// Source maps to "source": Source of the event.
	Source string `json:"source,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasRewardGetResultRuleEvent prevents recursion during JSON marshaling and unmarshaling.
type aliasRewardGetResultRuleEvent RewardGetResultRuleEvent

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *RewardGetResultRuleEvent) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasRewardGetResultRuleEvent
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = RewardGetResultRuleEvent(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v RewardGetResultRuleEvent) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasRewardGetResultRuleEvent(v), v.Extra)
}

// RewardGetResultRuleResultItemParameterItem holds structured API response data with 2 typed fields.
type RewardGetResultRuleResultItemParameterItem struct {
	// Name maps to "name": Name of the rule.
	Name string `json:"name,omitzero"`
	// Value maps to "value": Selected value of the parameter to define the rule.
	Value *ValueResult `json:"value,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasRewardGetResultRuleResultItemParameterItem prevents recursion during JSON marshaling and unmarshaling.
type aliasRewardGetResultRuleResultItemParameterItem RewardGetResultRuleResultItemParameterItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *RewardGetResultRuleResultItemParameterItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasRewardGetResultRuleResultItemParameterItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = RewardGetResultRuleResultItemParameterItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v RewardGetResultRuleResultItemParameterItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasRewardGetResultRuleResultItemParameterItem(v), v.Extra)
}

// RewardGetResultRuleResultItem holds structured API response data with 3 typed fields.
type RewardGetResultRuleResultItem struct {
	// Action maps to "action": Action for the defined rule.
	Action string `json:"action,omitzero"`
	// Parameters maps to "parameters": Parameters to define the reward.
	Parameters []RewardGetResultRuleResultItemParameterItem `json:"parameters,omitzero"`
	// Service maps to "service": Selected service to define the reward.
	Service string `json:"service,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasRewardGetResultRuleResultItem prevents recursion during JSON marshaling and unmarshaling.
type aliasRewardGetResultRuleResultItem RewardGetResultRuleResultItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *RewardGetResultRuleResultItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasRewardGetResultRuleResultItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = RewardGetResultRuleResultItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v RewardGetResultRuleResultItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasRewardGetResultRuleResultItem(v), v.Extra)
}

// RewardGetResultRule defines the API response data: Rule to define the reward.
type RewardGetResultRule struct {
	// Condition maps to "condition": Selected rule condition.
	Condition *RuleConditionResult `json:"condition,omitzero"`
	// CreatedAt maps to "createdAt": Timestamp when the rule was created.
	CreatedAt string `json:"createdAt,omitzero"`
	// Description maps to "description": Description of the rule.
	Description string `json:"description,omitzero"`
	// Event maps to "event": Selected event in the rule.
	Event *RewardGetResultRuleEvent `json:"event,omitzero"`
	// IsInternal maps to "isInternal": Metric to identify if it's an internal rule or not.
	IsInternal bool `json:"isInternal,omitzero"`
	// LoyaltyProgramID maps to "loyaltyProgramId": Loyalty Program id to which current rule is associated.
	LoyaltyProgramID string `json:"loyaltyProgramId,omitzero"`
	// LoyaltyVersionID maps to "loyaltyVersionId": Loyalty Version id to which current rule is associated.
	LoyaltyVersionID int64 `json:"loyaltyVersionId,omitzero"`
	// Meta maps to "meta": Additional data to define the rule.
	Meta map[string]any `json:"meta,omitzero"`
	// Name maps to "name": Rule name.
	Name string `json:"name,omitzero"`
	// Results maps to "results": Results of the rule definition.
	Results []RewardGetResultRuleResultItem `json:"results,omitzero"`
	// RuleID maps to "ruleId": Unique identifier for the rule.
	RuleID string `json:"ruleId,omitzero"`
	// RuleType maps to "ruleType": Type of the rule.
	RuleType string `json:"ruleType,omitzero"`
	// UpdatedAt maps to "updatedAt": Timestamp when the rule was updated.
	UpdatedAt string `json:"updatedAt,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasRewardGetResultRule prevents recursion during JSON marshaling and unmarshaling.
type aliasRewardGetResultRule RewardGetResultRule

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *RewardGetResultRule) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasRewardGetResultRule
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = RewardGetResultRule(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v RewardGetResultRule) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasRewardGetResultRule(v), v.Extra)
}

// RewardGetResult defines the API response data: Get reward information.
type RewardGetResult struct {
	// AttributionPerConsumer maps to "attributionPerConsumer": Maximum number of times a consumer can be attributed this reward.
	AttributionPerConsumer int64 `json:"attributionPerConsumer,omitzero"`
	// BalanceDefinitionID maps to "balanceDefinitionId": Unique identifier for the balance definition.
	BalanceDefinitionID string `json:"balanceDefinitionId,omitzero"`
	// Code maps to "code": Unique code for the reward.
	Code string `json:"code,omitzero"`
	// CodeCount maps to "codeCount": Total number of codes generated.
	CodeCount int64 `json:"codeCount,omitzero"`
	// CodeGeneratorID maps to "codeGeneratorId": Unique identifier for the code generator.
	CodeGeneratorID string `json:"codeGeneratorId,omitzero"`
	// CodePoolID maps to "codePoolId": Unique identifier for the code pool.
	CodePoolID string `json:"codePoolId,omitzero"`
	// Config maps to "config": Configuration settings for the reward.
	Config string `json:"config,omitzero"`
	// CreatedAt maps to "createdAt": Timestamp when the reward was created.
	CreatedAt string `json:"createdAt,omitzero"`
	// DisabledAt maps to "disabledAt": Disabled date of the reward.
	DisabledAt string `json:"disabledAt,omitzero"`
	// EndDate maps to "endDate": End date of the reward validity.
	EndDate string `json:"endDate,omitzero"`
	// ExpirationDate maps to "expirationDate": Expiration date of the reward.
	ExpirationDate string `json:"expirationDate,omitzero"`
	// ExpirationModifier maps to "expirationModifier": Select startOfPeriod to configure rewards expiry on start of day/week/month/year.
	ExpirationModifier string `json:"expirationModifier,omitzero"`
	// ExpirationUnit maps to "expirationUnit": Unit of time for the rewards's availability (e.g., day/week/month/year).
	ExpirationUnit string `json:"expirationUnit,omitzero"`
	// ExpirationValue maps to "expirationValue": Number of days/weeks/month/year for reward expiry.
	ExpirationValue int64 `json:"expirationValue,omitzero"`
	// Generator maps to "generator": object.
	Generator *RewardGetResultGenerator `json:"generator,omitzero"`
	// ID maps to "id": Unique identifier for the reward.
	ID string `json:"id,omitzero"`
	// Limits maps to "limits": Attribution / Redeem Limits for the reward.
	Limits []RewardGetResultLimitItem `json:"limits,omitzero"`
	// LoyaltyProgramID maps to "loyaltyProgramId": Id of the loyalty program to which the current reward belongs to.
	LoyaltyProgramID string `json:"loyaltyProgramId,omitzero"`
	// Meta maps to "meta": Additional data for reward definition.
	Meta map[string]any `json:"meta,omitzero"`
	// Name maps to "name": Name of the reward.
	Name string `json:"name,omitzero"`
	// Products maps to "products": Selected products for reward definition.
	Products []RewardGetResultProductItem `json:"products,omitzero"`
	// PublicDescription maps to "publicDescription": Public description for the reward.
	PublicDescription string `json:"publicDescription,omitzero"`
	// PublicImage maps to "publicImage": Public Image for the reward.
	PublicImage string `json:"publicImage,omitzero"`
	// PublicName maps to "publicName": Public name for the reward.
	PublicName string `json:"publicName,omitzero"`
	// RedeemPerConsumer maps to "redeemPerConsumer": Defines the redeem limit for the consumer.
	RedeemPerConsumer int64 `json:"redeemPerConsumer,omitzero"`
	// RedeemRules maps to "redeemRules": Rules defined to redeem a reward.
	RedeemRules []string `json:"redeemRules,omitzero"`
	// RewardConfigs maps to "rewardConfigs": object.
	RewardConfigs *RewardGetResultRewardConfigs `json:"rewardConfigs,omitzero"`
	// Rule maps to "rule": Rule to define the reward.
	Rule *RewardGetResultRule `json:"rule,omitzero"`
	// StartDate maps to "startDate": Start date of attribution of the reward.
	StartDate string `json:"startDate,omitzero"`
	// SubtractBalanceDefinitionID maps to "subtractBalanceDefinitionId": Id of the selected balance while redeeming / attributing a reward.
	SubtractBalanceDefinitionID string `json:"subtractBalanceDefinitionId,omitzero"`
	// SubtractBalanceStrategy maps to "subtractBalanceStrategy": Strategy of the Balance while redeeming / attributing a reward.
	SubtractBalanceStrategy string `json:"subtractBalanceStrategy,omitzero"`
	// SubtractBalanceValue maps to "subtractBalanceValue": Amount of balance to be selected while redeeming / attributing a reward.
	SubtractBalanceValue int64 `json:"subtractBalanceValue,omitzero"`
	// SubtractTotalBalance maps to "subtractTotalBalance": Value to indicate to subtract full balance or not.
	SubtractTotalBalance bool `json:"subtractTotalBalance,omitzero"`
	// TotalAttribution maps to "totalAttribution": Defines the limit to which a consumer can attribute a reward.
	TotalAttribution int64 `json:"totalAttribution,omitzero"`
	// TotalRedeem maps to "totalRedeem": Defines the limit to which a consumer can redeem a reward.
	TotalRedeem int64 `json:"totalRedeem,omitzero"`
	// TriggerID maps to "triggerId": Id of the Rule to be updated for that reward.
	TriggerID string `json:"triggerId,omitzero"`
	// Unit maps to "unit": Selected unit of the balance.
	Unit string `json:"unit,omitzero"`
	// UpdatedAt maps to "updatedAt": Timestamp for when this reward was last updated.
	UpdatedAt string `json:"updatedAt,omitzero"`
	// Value maps to "value": Value of metric in selected config for reward definition.
	Value Decimal `json:"value,omitzero"`
	// ValueType maps to "valueType": Type of config selected for reward definition.
	ValueType string `json:"valueType,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasRewardGetResult prevents recursion during JSON marshaling and unmarshaling.
type aliasRewardGetResult RewardGetResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *RewardGetResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasRewardGetResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = RewardGetResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v RewardGetResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasRewardGetResult(v), v.Extra)
}

// RewardListVouchersResultContactRewardItem holds structured API response data with 11 typed fields.
type RewardListVouchersResultContactRewardItem struct {
	// Code maps to "code": Generated code.
	Code string `json:"code,omitzero"`
	// ConsumedAt maps to "consumedAt": Timestamp when the reward limit was consumed.
	ConsumedAt string `json:"consumedAt,omitzero"`
	// CreatedAt maps to "createdAt": Timestamp when the reward limit was created.
	CreatedAt string `json:"createdAt,omitzero"`
	// ExpirationDate maps to "expirationDate": Reward expiration date.
	ExpirationDate string `json:"expirationDate,omitzero"`
	// ID maps to "id": Unique identifier for the contact.
	ID string `json:"id,omitzero"`
	// Meta maps to "meta": Additional data for the reward.
	Meta map[string]any `json:"meta,omitzero"`
	// RewardID maps to "rewardId": Unique identifier for the reward.
	RewardID string `json:"rewardId,omitzero"`
	// Unit maps to "unit": Unit of the balance selected in the reward definition.
	Unit string `json:"unit,omitzero"`
	// UpdatedAt maps to "updatedAt": Timestamp when the reward limit was updated.
	UpdatedAt string `json:"updatedAt,omitzero"`
	// Value maps to "value": Value of the selected reward config.
	Value Decimal `json:"value,omitzero"`
	// ValidFrom maps to "validFrom": Date from which the voucher becomes valid.
	ValidFrom string `json:"validFrom,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasRewardListVouchersResultContactRewardItem prevents recursion during JSON marshaling and unmarshaling.
type aliasRewardListVouchersResultContactRewardItem RewardListVouchersResultContactRewardItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *RewardListVouchersResultContactRewardItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasRewardListVouchersResultContactRewardItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = RewardListVouchersResultContactRewardItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v RewardListVouchersResultContactRewardItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasRewardListVouchersResultContactRewardItem(v), v.Extra)
}

// RewardListVouchersResult defines the API response data: Get voucher for a contact.
type RewardListVouchersResult struct {
	// ContactID maps to "contactId": Contact id associated with the current reward.
	ContactID int64 `json:"contactId,omitzero"`
	// ContactRewards maps to "contactRewards": List of all the rewards for current contact.
	ContactRewards []RewardListVouchersResultContactRewardItem `json:"contactRewards,omitzero"`
	// Count maps to "count": Count of the rewards associated with the current contact.
	Count int64 `json:"count,omitzero"`
	// LoyaltyProgramID maps to "loyaltyProgramId": Loyalty Program Id for the contact.
	LoyaltyProgramID string `json:"loyaltyProgramId,omitzero"`
	// LoyaltySubscriptionID maps to "loyaltySubscriptionId": Loyalty Subscription Id for the contact.
	LoyaltySubscriptionID string `json:"loyaltySubscriptionId,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasRewardListVouchersResult prevents recursion during JSON marshaling and unmarshaling.
type aliasRewardListVouchersResult RewardListVouchersResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *RewardListVouchersResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasRewardListVouchersResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = RewardListVouchersResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v RewardListVouchersResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasRewardListVouchersResult(v), v.Extra)
}

// TierAssignSubscriptionResult defines the API response data: Assign a tier.
type TierAssignSubscriptionResult struct {
	// ContactID maps to "contactId": Contact to which the tier is assigned.
	ContactID int64 `json:"contactId,omitzero"`
	// CreatedAt holds the "createdAt" field value.
	CreatedAt string `json:"createdAt,omitzero"`
	// GroupID maps to "groupId": Group Id to which the tier is associated.
	GroupID string `json:"groupId,omitzero"`
	// ID maps to "id": Unique identifier for the assigned tier.
	ID string `json:"id,omitzero"`
	// LoyaltyProgramID maps to "loyaltyProgramId": Associated loyalty program Id.
	LoyaltyProgramID string `json:"loyaltyProgramId,omitzero"`
	// Meta maps to "meta": object.
	Meta map[string]any `json:"meta,omitzero"`
	// UpdatedAt holds the "updatedAt" field value.
	UpdatedAt string `json:"updatedAt,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasTierAssignSubscriptionResult prevents recursion during JSON marshaling and unmarshaling.
type aliasTierAssignSubscriptionResult TierAssignSubscriptionResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *TierAssignSubscriptionResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasTierAssignSubscriptionResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = TierAssignSubscriptionResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v TierAssignSubscriptionResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasTierAssignSubscriptionResult(v), v.Extra)
}

// TierGroupUpgradeSchedule defines the API response data: Schedule configuration for tier upgrades.
type TierGroupUpgradeSchedule struct {
	// Strategy maps to "strategy": Schedule strategy type.
	Strategy string `json:"strategy,omitzero"`
	// DurationValue maps to "durationValue": Duration value for the schedule.
	DurationValue int64 `json:"durationValue,omitzero"`
	// DurationUnit maps to "durationUnit": Duration unit for the schedule.
	DurationUnit string `json:"durationUnit,omitzero"`
	// DurationModifier maps to "durationModifier": Modifier for the duration.
	DurationModifier string `json:"durationModifier,omitzero"`
	// ScheduledDate maps to "scheduledDate": Scheduled date in DD/MM format.
	ScheduledDate string `json:"scheduledDate,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasTierGroupUpgradeSchedule prevents recursion during JSON marshaling and unmarshaling.
type aliasTierGroupUpgradeSchedule TierGroupUpgradeSchedule

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *TierGroupUpgradeSchedule) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasTierGroupUpgradeSchedule
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = TierGroupUpgradeSchedule(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v TierGroupUpgradeSchedule) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasTierGroupUpgradeSchedule(v), v.Extra)
}

// TierGroup defines the API response data: Schema for tierGroup.
type TierGroup struct {
	// CreatedAt maps to "createdAt": Timestamp when the tier group was created.
	CreatedAt string `json:"createdAt,omitzero"`
	// DowngradeStrategy maps to "downgradeStrategy": Select real_time to downgrade tier on real time balance updates.
	DowngradeStrategy string `json:"downgradeStrategy,omitzero"`
	// ID maps to "id": Tier group unique identifier.
	ID string `json:"id,omitzero"`
	// LoyaltyProgramID maps to "loyaltyProgramId": Associated loyalty program Id.
	LoyaltyProgramID string `json:"loyaltyProgramId,omitzero"`
	// Name maps to "name": Tier group name.
	Name string `json:"name,omitzero"`
	// TierOrder maps to "tierOrder": Order of the tiers in the group in ascending order.
	TierOrder []string `json:"tierOrder,omitzero"`
	// UpdatedAt maps to "updatedAt": Timestamp when the tier group was last updated.
	UpdatedAt string `json:"updatedAt,omitzero"`
	// UpgradeStrategy maps to "upgradeStrategy": Select real_time to upgrade tier on real time balance updates.
	UpgradeStrategy string `json:"upgradeStrategy,omitzero"`
	// UpgradeSchedule maps to "upgradeSchedule": Schedule configuration for tier upgrades.
	UpgradeSchedule *TierGroupUpgradeSchedule `json:"upgradeSchedule,omitzero"`
	// DowngradeSchedule maps to "downgradeSchedule": Schedule configuration for tier downgrades.
	DowngradeSchedule *TierGroupUpgradeSchedule `json:"downgradeSchedule,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasTierGroup prevents recursion during JSON marshaling and unmarshaling.
type aliasTierGroup TierGroup

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *TierGroup) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasTierGroup
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = TierGroup(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v TierGroup) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasTierGroup(v), v.Extra)
}

// TierListGroupsResult defines the API response data: List tier groups.
type TierListGroupsResult struct {
	// Items holds the "items" field value.
	Items []TierGroup `json:"items,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasTierListGroupsResult prevents recursion during JSON marshaling and unmarshaling.
type aliasTierListGroupsResult TierListGroupsResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *TierListGroupsResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasTierListGroupsResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = TierListGroupsResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v TierListGroupsResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasTierListGroupsResult(v), v.Extra)
}

// TierCreateGroupParamsMeta defines the request payload: Additional metadata for the tier group.
type TierCreateGroupParamsMeta struct {
	// IsInternal maps to "isInternal": Indicates whether the tier group is internal.
	IsInternal *bool `json:"isInternal,omitzero"`
}

// TierCreateGroupParamsUpgradeSchedule defines the request payload: Schedule configuration for tier upgrades.
type TierCreateGroupParamsUpgradeSchedule struct {
	// DurationValue maps to "durationValue": Duration value for the schedule.
	DurationValue *int64 `json:"durationValue,omitzero"`
	// DurationUnit maps to "durationUnit": Duration unit for the schedule.
	DurationUnit string `json:"durationUnit,omitzero"`
	// DurationModifier maps to "durationModifier": Modifier for the duration.
	DurationModifier string `json:"durationModifier,omitzero"`
	// ScheduledDate maps to "scheduledDate": Scheduled date in DD/MM format.
	ScheduledDate string `json:"scheduledDate,omitzero"`
}

// TierCreateGroupParamsDowngradeSchedule defines the request payload: Schedule configuration for tier downgrades.
type TierCreateGroupParamsDowngradeSchedule struct {
	// DurationValue maps to "durationValue": Duration value for the schedule.
	DurationValue *int64 `json:"durationValue,omitzero"`
	// DurationUnit maps to "durationUnit": Duration unit for the schedule.
	DurationUnit string `json:"durationUnit,omitzero"`
	// DurationModifier maps to "durationModifier": Modifier for the duration.
	DurationModifier string `json:"durationModifier,omitzero"`
	// ScheduledDate maps to "scheduledDate": Scheduled date in DD/MM format.
	ScheduledDate string `json:"scheduledDate,omitzero"`
}

// TierCreateGroupParams defines the request payload: Create a tier group.
type TierCreateGroupParams struct {
	// DowngradeStrategy maps to "downgradeStrategy": Select real_time to downgrade tier on real time balance updates.
	DowngradeStrategy string `json:"downgradeStrategy,omitzero"`
	// Name maps to "name": Name of the tier group.
	Name string `json:"name"`
	// Meta maps to "meta": Additional metadata for the tier group.
	Meta *TierCreateGroupParamsMeta `json:"meta,omitzero"`
	// TierOrder maps to "tierOrder": Order of the tiers in the group in ascending order.
	TierOrder []string `json:"tierOrder,omitzero"`
	// UpgradeStrategy maps to "upgradeStrategy": Select real_time to upgrade tier on real time balance updates.
	UpgradeStrategy string `json:"upgradeStrategy,omitzero"`
	// UpgradeSchedule maps to "upgradeSchedule": Schedule configuration for tier upgrades.
	UpgradeSchedule *TierCreateGroupParamsUpgradeSchedule `json:"upgradeSchedule,omitzero"`
	// DowngradeSchedule maps to "downgradeSchedule": Schedule configuration for tier downgrades.
	DowngradeSchedule *TierCreateGroupParamsDowngradeSchedule `json:"downgradeSchedule,omitzero"`
}

// TierUpdateGroupParamsMeta defines the request payload: Additional metadata for the tier group.
type TierUpdateGroupParamsMeta struct {
	// IsInternal maps to "isInternal": Indicates whether the tier group is internal.
	IsInternal *bool `json:"isInternal,omitzero"`
}

// TierUpdateGroupParams defines the request payload: Update tier group.
type TierUpdateGroupParams struct {
	// DowngradeStrategy maps to "downgradeStrategy": Select real_time to downgrade tier on real time balance updates.
	DowngradeStrategy string `json:"downgradeStrategy"`
	// Name maps to "name": Name of the tier group.
	Name string `json:"name"`
	// Meta maps to "meta": Additional metadata for the tier group.
	Meta *TierUpdateGroupParamsMeta `json:"meta,omitzero"`
	// TierOrder maps to "tierOrder": Order of the tiers in the group in ascending order.
	TierOrder []string `json:"tierOrder"`
	// UpgradeStrategy maps to "upgradeStrategy": Select real_time to upgrade tier on real time balance updates.
	UpgradeStrategy string `json:"upgradeStrategy"`
}

// TierCreateParamsAccessConditionItem holds structured request payload with 2 typed fields.
type TierCreateParamsAccessConditionItem struct {
	// BalanceDefinitionID maps to "balanceDefinitionId": Balance definition identifier for accessing the tier.
	BalanceDefinitionID string `json:"balanceDefinitionId,omitzero"`
	// MinimumValue maps to "minimumValue": Minimum value required to access the tier.
	MinimumValue *int64 `json:"minimumValue,omitzero"`
}

// TierCreateParamsTierRewardItem holds structured request payload with 1 typed fields.
type TierCreateParamsTierRewardItem struct {
	// RewardID maps to "rewardId": Reward unique identifier.
	RewardID string `json:"rewardId,omitzero"`
}

// TierCreateParams defines the request payload: Create a tier.
type TierCreateParams struct {
	// AccessConditions holds the "accessConditions" field value.
	AccessConditions []TierCreateParamsAccessConditionItem `json:"accessConditions"`
	// ImageRef maps to "imageRef": Image of the tier.
	ImageRef string `json:"imageRef,omitzero"`
	// Name maps to "name": Name of the tier to be created.
	Name string `json:"name"`
	// TierRewards holds the "tierRewards" field value.
	TierRewards []TierCreateParamsTierRewardItem `json:"tierRewards,omitzero"`
}

// TierAccessConditionItem holds structured API response data with 4 typed fields.
type TierAccessConditionItem struct {
	// BalanceDefinitionID maps to "balanceDefinitionId": Balance definition identifier.
	BalanceDefinitionID string `json:"balanceDefinitionId,omitzero"`
	// CreatedAt holds the "createdAt" field value.
	CreatedAt string `json:"createdAt,omitzero"`
	// MinimumValue maps to "minimumValue": Minimum value required to access this tier.
	MinimumValue int64 `json:"minimumValue,omitzero"`
	// UpdatedAt holds the "updatedAt" field value.
	UpdatedAt string `json:"updatedAt,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasTierAccessConditionItem prevents recursion during JSON marshaling and unmarshaling.
type aliasTierAccessConditionItem TierAccessConditionItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *TierAccessConditionItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasTierAccessConditionItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = TierAccessConditionItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v TierAccessConditionItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasTierAccessConditionItem(v), v.Extra)
}

// TierRewardItem holds structured API response data with 3 typed fields.
type TierRewardItem struct {
	// CreatedAt holds the "createdAt" field value.
	CreatedAt string `json:"createdAt,omitzero"`
	// RewardID maps to "rewardId": Reward to be attributed on tier assignment.
	RewardID string `json:"rewardId,omitzero"`
	// UpdatedAt holds the "updatedAt" field value.
	UpdatedAt string `json:"updatedAt,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasTierRewardItem prevents recursion during JSON marshaling and unmarshaling.
type aliasTierRewardItem TierRewardItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *TierRewardItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasTierRewardItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = TierRewardItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v TierRewardItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasTierRewardItem(v), v.Extra)
}

// Tier defines the API response data: Create a tier.
type Tier struct {
	// AccessConditions maps to "accessConditions": Conditions required to access this tier.
	AccessConditions []TierAccessConditionItem `json:"accessConditions,omitzero"`
	// CreatedAt holds the "createdAt" field value.
	CreatedAt string `json:"createdAt,omitzero"`
	// GroupID maps to "groupId": Associated group Id.
	GroupID string `json:"groupId,omitzero"`
	// ImageRef maps to "imageRef": Tier image reference.
	ImageRef string `json:"imageRef,omitzero"`
	// LoyaltyProgramID maps to "loyaltyProgramId": Associated loyalty program Id.
	LoyaltyProgramID string `json:"loyaltyProgramId,omitzero"`
	// Name maps to "name": Tier name.
	Name string `json:"name,omitzero"`
	// TierID maps to "tierId": Tier id.
	TierID string `json:"tierId,omitzero"`
	// TierRewards maps to "tierRewards": Rewards associated with this tier.
	TierRewards []TierRewardItem `json:"tierRewards,omitzero"`
	// UpdatedAt holds the "updatedAt" field value.
	UpdatedAt string `json:"updatedAt,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasTier prevents recursion during JSON marshaling and unmarshaling.
type aliasTier Tier

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *Tier) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasTier
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = Tier(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v Tier) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasTier(v), v.Extra)
}

// TierListResult defines the API response data: List tiers.
type TierListResult struct {
	// Items holds the "items" field value.
	Items []Tier `json:"items,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasTierListResult prevents recursion during JSON marshaling and unmarshaling.
type aliasTierListResult TierListResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *TierListResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasTierListResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = TierListResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v TierListResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasTierListResult(v), v.Extra)
}

// TierUpdateParamsAccessConditionItem holds structured request payload with 2 typed fields.
type TierUpdateParamsAccessConditionItem struct {
	// BalanceDefinitionID maps to "balanceDefinitionId": Balance definition identifier for accessing the tier.
	BalanceDefinitionID string `json:"balanceDefinitionId,omitzero"`
	// MinimumValue maps to "minimumValue": Minimum value required to access the tier.
	MinimumValue *int64 `json:"minimumValue,omitzero"`
}

// TierUpdateParamsTierRewardItem holds structured request payload with 1 typed fields.
type TierUpdateParamsTierRewardItem struct {
	// RewardID maps to "rewardId": Reward unique identifier.
	RewardID string `json:"rewardId,omitzero"`
}

// TierUpdateParams defines the request payload: Update tier.
type TierUpdateParams struct {
	// AccessConditions holds the "accessConditions" field value.
	AccessConditions []TierUpdateParamsAccessConditionItem `json:"accessConditions"`
	// ImageRef maps to "imageRef": Image of the tier.
	ImageRef string `json:"imageRef,omitzero"`
	// Name maps to "name": Name of the tier to be created.
	Name string `json:"name"`
	// TierRewards holds the "tierRewards" field value.
	TierRewards []TierUpdateParamsTierRewardItem `json:"tierRewards"`
}

// WalletPassInstallURL defines the API response data: Get a pass installation URL for a contact.
type WalletPassInstallURL struct {
	// URL maps to "url": The wallet installation URL for the contact.
	URL string `json:"url"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasWalletPassInstallURL prevents recursion during JSON marshaling and unmarshaling.
type aliasWalletPassInstallURL WalletPassInstallURL

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *WalletPassInstallURL) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasWalletPassInstallURL
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = WalletPassInstallURL(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v WalletPassInstallURL) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasWalletPassInstallURL(v), v.Extra)
}

// WalletPassRedeemParams defines the request payload: Redeem a wallet pass.
type WalletPassRedeemParams struct {
	// AmountSpent maps to "amountSpent": Amount spent during the visit or transaction.
	AmountSpent Decimal `json:"amountSpent,omitzero"`
	// CustomData maps to "customData": Arbitrary key/value pairs merged into the scan event's properties, for use in automations and segmentation (e.g.
	CustomData map[string]any `json:"customData,omitzero"`
	// EventTag maps to "eventTag": Free-form tag identifying the event or context of the scan (e.g.
	EventTag string `json:"eventTag,omitzero"`
	// Location maps to "location": Location where the scan occurred.
	Location string `json:"location,omitzero"`
}

// WalletPassRedeemResult defines the API response data: Redeem a wallet pass.
type WalletPassRedeemResult struct {
	// Message maps to "message": Human-readable confirmation message.
	Message string `json:"message"`
	// Success maps to "success": Indicates whether the scan/redemption was recorded.
	Success bool `json:"success"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasWalletPassRedeemResult prevents recursion during JSON marshaling and unmarshaling.
type aliasWalletPassRedeemResult WalletPassRedeemResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *WalletPassRedeemResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasWalletPassRedeemResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = WalletPassRedeemResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v WalletPassRedeemResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasWalletPassRedeemResult(v), v.Extra)
}

// AutomationGetCatalogResultTriggerItem holds structured API response data with 5 typed fields.
type AutomationGetCatalogResultTriggerItem struct {
	// Type maps to "type": The trigger type, as used in `triggers[].type`.
	Type string `json:"type,omitzero"`
	// Category maps to "category": Category of the type, as accepted by the `category` parameter.
	Category string `json:"category,omitzero"`
	// Description holds the "description" field value.
	Description string `json:"description,omitzero"`
	// EventNames maps to "event_names": custom_event only.
	EventNames []string `json:"event_names,omitzero"`
	// Readiness maps to "readiness": no_event_yet for order_created or cart_updated when eCommerce is active but the account has not received such an event yet; the automation starts with the first one.
	Readiness string `json:"readiness,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasAutomationGetCatalogResultTriggerItem prevents recursion during JSON marshaling and unmarshaling.
type aliasAutomationGetCatalogResultTriggerItem AutomationGetCatalogResultTriggerItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *AutomationGetCatalogResultTriggerItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasAutomationGetCatalogResultTriggerItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = AutomationGetCatalogResultTriggerItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v AutomationGetCatalogResultTriggerItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasAutomationGetCatalogResultTriggerItem(v), v.Extra)
}

// AutomationGetCatalogUnavailableTriggerItem holds structured API response data with 4 typed fields.
type AutomationGetCatalogUnavailableTriggerItem struct {
	// Type maps to "type": The trigger type.
	Type string `json:"type,omitzero"`
	// Category maps to "category": Category of the type, as accepted by the `category` parameter.
	Category string `json:"category,omitzero"`
	// Requires maps to "requires": What is missing, for example ecommerce_activation.
	Requires string `json:"requires,omitzero"`
	// Message maps to "message": What must be set up in Brevo before the trigger can be used.
	Message string `json:"message,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasAutomationGetCatalogUnavailableTriggerItem prevents recursion during JSON marshaling and unmarshaling.
type aliasAutomationGetCatalogUnavailableTriggerItem AutomationGetCatalogUnavailableTriggerItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *AutomationGetCatalogUnavailableTriggerItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasAutomationGetCatalogUnavailableTriggerItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = AutomationGetCatalogUnavailableTriggerItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v AutomationGetCatalogUnavailableTriggerItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasAutomationGetCatalogUnavailableTriggerItem(v), v.Extra)
}

// AutomationGetCatalogResultStepItem holds structured API response data with 4 typed fields.
type AutomationGetCatalogResultStepItem struct {
	// Type maps to "type": The step type, as used in `steps[].type`.
	Type string `json:"type,omitzero"`
	// Category maps to "category": Category of the type, as accepted by the `category` parameter.
	Category string `json:"category,omitzero"`
	// Description holds the "description" field value.
	Description string `json:"description,omitzero"`
	// UnavailableFields maps to "unavailable_fields": UnavailableFields holds the "unavailable_fields" field value.
	UnavailableFields []string `json:"unavailable_fields,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasAutomationGetCatalogResultStepItem prevents recursion during JSON marshaling and unmarshaling.
type aliasAutomationGetCatalogResultStepItem AutomationGetCatalogResultStepItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *AutomationGetCatalogResultStepItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasAutomationGetCatalogResultStepItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = AutomationGetCatalogResultStepItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v AutomationGetCatalogResultStepItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasAutomationGetCatalogResultStepItem(v), v.Extra)
}

// AutomationGetCatalogResult defines the API response data: The trigger types and step types this account can use, each with its name and a short description.
type AutomationGetCatalogResult struct {
	// Triggers maps to "triggers": Trigger types this account can use.
	Triggers []AutomationGetCatalogResultTriggerItem `json:"triggers,omitzero"`
	// UnavailableTriggers maps to "unavailable_triggers": Triggers this account cannot use yet, with what they need.
	UnavailableTriggers []AutomationGetCatalogUnavailableTriggerItem `json:"unavailable_triggers,omitzero"`
	// Steps maps to "steps": Step types this account can use.
	Steps []AutomationGetCatalogResultStepItem `json:"steps,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasAutomationGetCatalogResult prevents recursion during JSON marshaling and unmarshaling.
type aliasAutomationGetCatalogResult AutomationGetCatalogResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *AutomationGetCatalogResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasAutomationGetCatalogResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = AutomationGetCatalogResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v AutomationGetCatalogResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasAutomationGetCatalogResult(v), v.Extra)
}

// AutomationGetStepSchemaResult holds structured API response data with 7 typed fields.
type AutomationGetStepSchemaResult struct {
	// Title maps to "title": The type name.
	Title string `json:"title,omitzero"`
	// Description maps to "description": What the trigger or step does.
	Description string `json:"description,omitzero"`
	// XKind maps to "x-kind": trigger or step.
	XKind string `json:"x-kind,omitzero"`
	// Type maps to "type": Always object.
	Type string `json:"type,omitzero"`
	// Properties maps to "properties": The fields of the trigger or step object, as JSON Schema.
	Properties map[string]any `json:"properties,omitzero"`
	// Required maps to "required": Fields that must be sent.
	Required []string `json:"required,omitzero"`
	// AdditionalProperties maps to "additionalProperties": Always false.
	AdditionalProperties bool `json:"additionalProperties,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasAutomationGetStepSchemaResult prevents recursion during JSON marshaling and unmarshaling.
type aliasAutomationGetStepSchemaResult AutomationGetStepSchemaResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *AutomationGetStepSchemaResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasAutomationGetStepSchemaResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = AutomationGetStepSchemaResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v AutomationGetStepSchemaResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasAutomationGetStepSchemaResult(v), v.Extra)
}

// AutomationListWorkflowsResultWorkflowItem holds structured API response data with 3 typed fields.
type AutomationListWorkflowsResultWorkflowItem struct {
	// ID maps to "id": ID of the automation, for `GET /automation/workflows/{workflowId}` and `PUT /automation/workflows/{workflowId}`.
	ID int64 `json:"id,omitzero"`
	// Name maps to "name": Name of the automation, as shown in Brevo.
	Name string `json:"name,omitzero"`
	// Status maps to "status": active, pause, or inactive (a draft or a stopped automation)
	Status string `json:"status,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasAutomationListWorkflowsResultWorkflowItem prevents recursion during JSON marshaling and unmarshaling.
type aliasAutomationListWorkflowsResultWorkflowItem AutomationListWorkflowsResultWorkflowItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *AutomationListWorkflowsResultWorkflowItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasAutomationListWorkflowsResultWorkflowItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = AutomationListWorkflowsResultWorkflowItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v AutomationListWorkflowsResultWorkflowItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasAutomationListWorkflowsResultWorkflowItem(v), v.Extra)
}

// AutomationListWorkflowsResult defines the API response data: List automation workflows.
type AutomationListWorkflowsResult struct {
	// TotalWorkflowsCount maps to "total_workflows_count": Number of automations that match the filters, whatever `limit` and `offset`.
	TotalWorkflowsCount int64 `json:"total_workflows_count,omitzero"`
	// Workflows maps to "workflows": The matching automations, newest first.
	Workflows []AutomationListWorkflowsResultWorkflowItem `json:"workflows,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasAutomationListWorkflowsResult prevents recursion during JSON marshaling and unmarshaling.
type aliasAutomationListWorkflowsResult AutomationListWorkflowsResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *AutomationListWorkflowsResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasAutomationListWorkflowsResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = AutomationListWorkflowsResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v AutomationListWorkflowsResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasAutomationListWorkflowsResult(v), v.Extra)
}

// AutomationCreateWorkflowParamsReentry defines the request payload: Optional.
type AutomationCreateWorkflowParamsReentry struct {
	// Allowed maps to "allowed": Contacts can enter the automation again.
	Allowed *bool `json:"allowed,omitzero"`
	// Delay maps to "delay": Minimum time before a contact can enter again, one ISO 8601 unit such as P1D.
	Delay string `json:"delay,omitzero"`
}

// AutomationCreateWorkflowParamsItemListItem holds structured request payload with 2 typed fields.
type AutomationCreateWorkflowParamsItemListItem struct {
	// ID maps to "id": List ID.
	ID int64 `json:"id"`
	// Name maps to "name": List name.
	Name string `json:"name"`
}

// AutomationCreateWorkflowTriggerItemSegment defines the request payload: contact_match_one_segment only.
type AutomationCreateWorkflowTriggerItemSegment struct {
	// ID maps to "id": Segment ID.
	ID int64 `json:"id"`
	// Name maps to "name": Segment name.
	Name string `json:"name"`
}

// AutomationCreateWorkflowTriggerItemOffset defines the request payload: anniversary only.
type AutomationCreateWorkflowTriggerItemOffset struct {
	// Duration maps to "duration": How many units before or after the date.
	Duration int64 `json:"duration"`
	// Unit maps to "unit": Unit of duration.
	Unit string `json:"unit"`
}

// AutomationCreateWorkflowParamsTriggerItem holds structured request payload with 8 typed fields.
type AutomationCreateWorkflowParamsTriggerItem struct {
	// Type maps to "type": Trigger type, as listed by `GET /automation/catalog`.
	Type string `json:"type"`
	// Lists maps to "lists": added_to_lists and removed_from_lists only.
	Lists []AutomationCreateWorkflowParamsItemListItem `json:"lists,omitzero"`
	// EventName maps to "event_name": custom_event only.
	EventName string `json:"event_name,omitzero"`
	// Segment maps to "segment": contact_match_one_segment only.
	Segment *AutomationCreateWorkflowTriggerItemSegment `json:"segment,omitzero"`
	// Schedule maps to "schedule": contact_match_one_segment and anniversary.
	Schedule map[string]any `json:"schedule,omitzero"`
	// Attribute maps to "attribute": anniversary only.
	Attribute string `json:"attribute,omitzero"`
	// When maps to "when": anniversary only.
	When string `json:"when,omitzero"`
	// Offset maps to "offset": anniversary only.
	Offset *AutomationCreateWorkflowTriggerItemOffset `json:"offset,omitzero"`
}

// AutomationCreateWorkflowParamsStepItem holds structured request payload with 15 typed fields.
type AutomationCreateWorkflowParamsStepItem struct {
	// ID maps to "id": Your label for this step, unique in the request.
	ID string `json:"id"`
	// Type maps to "type": Step type, as listed by `GET /automation/catalog`.
	Type string `json:"type"`
	// Next maps to "next": The id of the step that runs after this one, or null for the last step.
	Next string `json:"next"`
	// SendEmail maps to "send_email": SendEmail holds the "send_email" field value.
	SendEmail map[string]any `json:"send_email,omitzero"`
	// TimeDelay maps to "time_delay": time_delay steps only: `{"duration": "P2D"}`.
	TimeDelay map[string]any `json:"time_delay,omitzero"`
	// AddToList maps to "add_to_list": add_to_list steps only: `{"lists": [{"id": <list ID>, "name": "<list name>"}]}`.
	AddToList map[string]any `json:"add_to_list,omitzero"`
	// RemoveFromList maps to "remove_from_list": remove_from_list steps only: `{"lists": [{"id": <list ID>, "name": "<list name>"}]}`.
	RemoveFromList map[string]any `json:"remove_from_list,omitzero"`
	// UpdateContactAttribute maps to "update_contact_attribute": update_contact_attribute steps only: `{"attribute", "action": "set" or "clear", "type": "text", "boolean", "category", "date", "number" or "multiple_choice"}`.
	UpdateContactAttribute map[string]any `json:"update_contact_attribute,omitzero"`
	// CallWebhook maps to "call_webhook": CallWebhook holds the "call_webhook" field value.
	CallWebhook map[string]any `json:"call_webhook,omitzero"`
	// SendSMS maps to "send_sms": SendSMS holds the "send_sms" field value.
	SendSMS map[string]any `json:"send_sms,omitzero"`
	// DeleteContact maps to "delete_contact": delete_contact steps only: `{}` (no fields).
	DeleteContact map[string]any `json:"delete_contact,omitzero"`
	// BlocklistContact maps to "blocklist_contact": blocklist_contact steps only: `{"scope": "transactional", "marketing" or "both", "senders": [sender email addresses]}`.
	BlocklistContact map[string]any `json:"blocklist_contact,omitzero"`
	// StartAnotherWorkflow maps to "start_another_workflow": start_another_workflow steps only: `{"workflow_id": <ID of another automation of the account>, "step_id": <optional step ID of that automation>}`.
	StartAnotherWorkflow map[string]any `json:"start_another_workflow,omitzero"`
	// GoToStep maps to "go_to_step": go_to_step steps only: `{"step": <id or label of another step of this automation>}`.
	GoToStep map[string]any `json:"go_to_step,omitzero"`
	// PercentageSplit maps to "percentage_split": percentage_split steps only: `{"variants": [{"percentage": <above 0, at most one decimal>, "next": <first step of the path, or null>}]}`.
	PercentageSplit map[string]any `json:"percentage_split,omitzero"`
}

// AutomationCreateWorkflowParams defines the request payload: Create an automation workflow.
type AutomationCreateWorkflowParams struct {
	// Name maps to "name": Name of the automation, as shown in Brevo.
	Name string `json:"name"`
	// Description maps to "description": Optional internal description of the automation.
	Description string `json:"description,omitzero"`
	// Reentry maps to "reentry": Optional.
	Reentry *AutomationCreateWorkflowParamsReentry `json:"reentry,omitzero"`
	// Triggers maps to "triggers": What starts the automation: 1 to 3 trigger objects, each type at most once.
	Triggers []AutomationCreateWorkflowParamsTriggerItem `json:"triggers"`
	// Steps maps to "steps": Steps holds the "steps" field value.
	Steps []AutomationCreateWorkflowParamsStepItem `json:"steps"`
}

// AutomationCreateWorkflowResultWarningItem holds structured API response data with 4 typed fields.
type AutomationCreateWorkflowResultWarningItem struct {
	// Path maps to "path": Where the problem is, for example steps[1].send_email.template_id or triggers[0].
	Path string `json:"path,omitzero"`
	// Code maps to "code": template_inactive, template_no_sender, reentry_recommended, event_data_unavailable, list_name_replaced, segment_name_replaced, unicode_needed or us_compliance_off.
	Code string `json:"code,omitzero"`
	// Message maps to "message": What the warning means and how to resolve it.
	Message string `json:"message,omitzero"`
	// TemplateID maps to "template_id": The template concerned (template warnings only)
	TemplateID int64 `json:"template_id,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasAutomationCreateWorkflowResultWarningItem prevents recursion during JSON marshaling and unmarshaling.
type aliasAutomationCreateWorkflowResultWarningItem AutomationCreateWorkflowResultWarningItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *AutomationCreateWorkflowResultWarningItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasAutomationCreateWorkflowResultWarningItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = AutomationCreateWorkflowResultWarningItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v AutomationCreateWorkflowResultWarningItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasAutomationCreateWorkflowResultWarningItem(v), v.Extra)
}

// AutomationCreateWorkflowTriggerItemReentry defines the API response data: Whether a contact can enter the automation again.
type AutomationCreateWorkflowTriggerItemReentry struct {
	// Allowed maps to "allowed": False: each contact runs the workflow at most once, ever.
	Allowed bool `json:"allowed,omitzero"`
	// Delay maps to "delay": Minimum time before a contact can enter again, ISO 8601; left out when none.
	Delay string `json:"delay,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasAutomationCreateWorkflowTriggerItemReentry prevents recursion during JSON marshaling and unmarshaling.
type aliasAutomationCreateWorkflowTriggerItemReentry AutomationCreateWorkflowTriggerItemReentry

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *AutomationCreateWorkflowTriggerItemReentry) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasAutomationCreateWorkflowTriggerItemReentry
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = AutomationCreateWorkflowTriggerItemReentry(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v AutomationCreateWorkflowTriggerItemReentry) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasAutomationCreateWorkflowTriggerItemReentry(v), v.Extra)
}

// AutomationCreateWorkflowDefinitionTriggerItem holds structured API response data with 12 typed fields.
type AutomationCreateWorkflowDefinitionTriggerItem struct {
	// ID maps to "id": Trigger id.
	ID int64 `json:"id,omitzero"`
	// Type maps to "type": Trigger type; `custom_event` for a custom event, whatever editor made it.
	Type string `json:"type,omitzero"`
	// Source maps to "source": Where the event comes from, for example custom.
	Source string `json:"source,omitzero"`
	// Reentry maps to "reentry": Whether a contact can enter the automation again.
	Reentry *AutomationCreateWorkflowTriggerItemReentry `json:"reentry,omitzero"`
	// EventName maps to "event_name": custom_event only.
	EventName string `json:"event_name,omitzero"`
	// Lists maps to "lists": Lists that start the automation, each `{"id", "name"}`.
	Lists []map[string]any `json:"lists,omitzero"`
	// Segment maps to "segment": The segment `{"id", "name"}`.
	Segment map[string]any `json:"segment,omitzero"`
	// Schedule maps to "schedule": When the trigger runs, as written to `POST /automation/workflows` (day_of_week is ISO, 1=Monday ...
	Schedule map[string]any `json:"schedule,omitzero"`
	// Attribute maps to "attribute": anniversary only.
	Attribute string `json:"attribute,omitzero"`
	// When maps to "when": anniversary only.
	When string `json:"when,omitzero"`
	// Offset maps to "offset": anniversary only.
	Offset map[string]any `json:"offset,omitzero"`
	// Incomplete maps to "incomplete": True when the trigger was saved in the editor without its required choice (a custom event with no event, a list trigger with no list).
	Incomplete bool `json:"incomplete,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasAutomationCreateWorkflowDefinitionTriggerItem prevents recursion during JSON marshaling and unmarshaling.
type aliasAutomationCreateWorkflowDefinitionTriggerItem AutomationCreateWorkflowDefinitionTriggerItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *AutomationCreateWorkflowDefinitionTriggerItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasAutomationCreateWorkflowDefinitionTriggerItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = AutomationCreateWorkflowDefinitionTriggerItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v AutomationCreateWorkflowDefinitionTriggerItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasAutomationCreateWorkflowDefinitionTriggerItem(v), v.Extra)
}

// AutomationCreateWorkflowDefinitionStepItem holds structured API response data with 3 typed fields.
type AutomationCreateWorkflowDefinitionStepItem struct {
	// ID maps to "id": Step id assigned by Brevo.
	ID int64 `json:"id"`
	// Type maps to "type": Step type.
	Type string `json:"type"`
	// Next maps to "next": Id of the step that runs after this one; null at the end of a path, and for a step that branches.
	Next *int64 `json:"next"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasAutomationCreateWorkflowDefinitionStepItem prevents recursion during JSON marshaling and unmarshaling.
type aliasAutomationCreateWorkflowDefinitionStepItem AutomationCreateWorkflowDefinitionStepItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *AutomationCreateWorkflowDefinitionStepItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasAutomationCreateWorkflowDefinitionStepItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = AutomationCreateWorkflowDefinitionStepItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v AutomationCreateWorkflowDefinitionStepItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasAutomationCreateWorkflowDefinitionStepItem(v), v.Extra)
}

// AutomationCreateWorkflowResultDefinition defines the API response data: The new workflow, as `GET /automation/workflows/{workflowId}` returns it, with `editor_url`.
type AutomationCreateWorkflowResultDefinition struct {
	// ID maps to "id": ID of the automation.
	ID int64 `json:"id"`
	// Name maps to "name": Name of the automation.
	Name string `json:"name"`
	// Description maps to "description": Internal description of the automation, when it has one.
	Description string `json:"description,omitzero"`
	// Version maps to "version": Identifies the current content of the automation; `PUT /automation/workflows/{workflowId}` needs it.
	Version string `json:"version"`
	// Status maps to "status": active, pause, or inactive (a draft or a stopped automation)
	Status string `json:"status"`
	// Editor maps to "editor": Editor the automation was built with.
	Editor string `json:"editor,omitzero"`
	// EditorURL maps to "editor_url": Link that opens the automation in the Brevo automation editor; left out when not available.
	EditorURL string `json:"editor_url,omitzero"`
	// Triggers maps to "triggers": Triggers holds the "triggers" field value.
	Triggers []AutomationCreateWorkflowDefinitionTriggerItem `json:"triggers"`
	// Steps maps to "steps": Steps in path order, each with `id`, `type` and `next` (the following step id, or null).
	Steps []AutomationCreateWorkflowDefinitionStepItem `json:"steps"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasAutomationCreateWorkflowResultDefinition prevents recursion during JSON marshaling and unmarshaling.
type aliasAutomationCreateWorkflowResultDefinition AutomationCreateWorkflowResultDefinition

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *AutomationCreateWorkflowResultDefinition) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasAutomationCreateWorkflowResultDefinition
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = AutomationCreateWorkflowResultDefinition(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v AutomationCreateWorkflowResultDefinition) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasAutomationCreateWorkflowResultDefinition(v), v.Extra)
}

// AutomationCreateWorkflowResult defines the API response data: Create an automation workflow.
type AutomationCreateWorkflowResult struct {
	// ID maps to "id": ID of the new automation.
	ID int64 `json:"id,omitzero"`
	// Status maps to "status": Status of the new automation.
	Status string `json:"status,omitzero"`
	// Warnings maps to "warnings": Warnings holds the "warnings" field value.
	Warnings []AutomationCreateWorkflowResultWarningItem `json:"warnings,omitzero"`
	// Definition maps to "definition": The new workflow, as `GET /automation/workflows/{workflowId}` returns it, with `editor_url`.
	Definition *AutomationCreateWorkflowResultDefinition `json:"definition,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasAutomationCreateWorkflowResult prevents recursion during JSON marshaling and unmarshaling.
type aliasAutomationCreateWorkflowResult AutomationCreateWorkflowResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *AutomationCreateWorkflowResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasAutomationCreateWorkflowResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = AutomationCreateWorkflowResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v AutomationCreateWorkflowResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasAutomationCreateWorkflowResult(v), v.Extra)
}

// ValidateWorkflowParamsReentry defines the request payload: Optional.
type ValidateWorkflowParamsReentry struct {
	// Allowed maps to "allowed": Contacts can enter the automation again.
	Allowed *bool `json:"allowed,omitzero"`
	// Delay maps to "delay": Minimum time before a contact can enter again, one ISO 8601 unit such as P1D.
	Delay string `json:"delay,omitzero"`
}

// ValidateWorkflowParamsTriggerItemListItem holds structured request payload with 2 typed fields.
type ValidateWorkflowParamsTriggerItemListItem struct {
	// ID maps to "id": List ID.
	ID int64 `json:"id"`
	// Name maps to "name": List name.
	Name string `json:"name"`
}

// ValidateWorkflowParamsTriggerItemSegment defines the request payload: contact_match_one_segment only.
type ValidateWorkflowParamsTriggerItemSegment struct {
	// ID maps to "id": Segment ID.
	ID int64 `json:"id"`
	// Name maps to "name": Segment name.
	Name string `json:"name"`
}

// ValidateWorkflowParamsTriggerItemOffset defines the request payload: anniversary only.
type ValidateWorkflowParamsTriggerItemOffset struct {
	// Duration maps to "duration": How many units before or after the date.
	Duration int64 `json:"duration"`
	// Unit maps to "unit": Unit of duration.
	Unit string `json:"unit"`
}

// ValidateWorkflowParamsTriggerItem holds structured request payload with 9 typed fields.
type ValidateWorkflowParamsTriggerItem struct {
	// ID maps to "id": Only with `workflow_id` (a dry run of an edit).
	ID json.RawMessage `json:"id,omitzero"`
	// Type maps to "type": Trigger type, as listed by `GET /automation/catalog`.
	Type string `json:"type"`
	// Lists maps to "lists": added_to_lists and removed_from_lists only.
	Lists []ValidateWorkflowParamsTriggerItemListItem `json:"lists,omitzero"`
	// EventName maps to "event_name": custom_event only.
	EventName string `json:"event_name,omitzero"`
	// Segment maps to "segment": contact_match_one_segment only.
	Segment *ValidateWorkflowParamsTriggerItemSegment `json:"segment,omitzero"`
	// Schedule maps to "schedule": contact_match_one_segment and anniversary.
	Schedule map[string]any `json:"schedule,omitzero"`
	// Attribute maps to "attribute": anniversary only.
	Attribute string `json:"attribute,omitzero"`
	// When maps to "when": anniversary only.
	When string `json:"when,omitzero"`
	// Offset maps to "offset": anniversary only.
	Offset *ValidateWorkflowParamsTriggerItemOffset `json:"offset,omitzero"`
}

// ValidateWorkflowParamsStepItem holds structured request payload with 15 typed fields.
type ValidateWorkflowParamsStepItem struct {
	// ID maps to "id": Your label for this step, unique in the request.
	ID json.RawMessage `json:"id"`
	// Type maps to "type": Step type, as listed by `GET /automation/catalog`.
	Type string `json:"type"`
	// Next maps to "next": The id or label of the step that runs after this one, or null for the last step.
	Next json.RawMessage `json:"next"`
	// SendEmail maps to "send_email": SendEmail holds the "send_email" field value.
	SendEmail map[string]any `json:"send_email,omitzero"`
	// TimeDelay maps to "time_delay": time_delay steps only: `{"duration": "P2D"}`.
	TimeDelay map[string]any `json:"time_delay,omitzero"`
	// AddToList maps to "add_to_list": add_to_list steps only: `{"lists": [{"id": <list ID>, "name": "<list name>"}]}`.
	AddToList map[string]any `json:"add_to_list,omitzero"`
	// RemoveFromList maps to "remove_from_list": remove_from_list steps only: `{"lists": [{"id": <list ID>, "name": "<list name>"}]}`.
	RemoveFromList map[string]any `json:"remove_from_list,omitzero"`
	// UpdateContactAttribute maps to "update_contact_attribute": update_contact_attribute steps only: `{"attribute", "action": "set" or "clear", "type": "text", "boolean", "category", "date", "number" or "multiple_choice"}`.
	UpdateContactAttribute map[string]any `json:"update_contact_attribute,omitzero"`
	// CallWebhook maps to "call_webhook": CallWebhook holds the "call_webhook" field value.
	CallWebhook map[string]any `json:"call_webhook,omitzero"`
	// SendSMS maps to "send_sms": SendSMS holds the "send_sms" field value.
	SendSMS map[string]any `json:"send_sms,omitzero"`
	// DeleteContact maps to "delete_contact": delete_contact steps only: `{}` (no fields).
	DeleteContact map[string]any `json:"delete_contact,omitzero"`
	// BlocklistContact maps to "blocklist_contact": blocklist_contact steps only: `{"scope": "transactional", "marketing" or "both", "senders": [sender email addresses]}`.
	BlocklistContact map[string]any `json:"blocklist_contact,omitzero"`
	// StartAnotherWorkflow maps to "start_another_workflow": start_another_workflow steps only: `{"workflow_id": <ID of another automation of the account>, "step_id": <optional step ID of that automation>}`.
	StartAnotherWorkflow map[string]any `json:"start_another_workflow,omitzero"`
	// GoToStep maps to "go_to_step": go_to_step steps only: `{"step": <id or label of another step of this automation>}`.
	GoToStep map[string]any `json:"go_to_step,omitzero"`
	// PercentageSplit maps to "percentage_split": percentage_split steps only: `{"variants": [{"percentage": <above 0, at most one decimal>, "next": <first step of the path, or null>}]}`.
	PercentageSplit map[string]any `json:"percentage_split,omitzero"`
}

// ValidateWorkflowParams defines the request payload: Validate an automation workflow.
type ValidateWorkflowParams struct {
	// Name maps to "name": Name of the automation, as shown in Brevo.
	Name string `json:"name"`
	// Description maps to "description": Optional internal description of the automation.
	Description string `json:"description,omitzero"`
	// Reentry maps to "reentry": Optional.
	Reentry *ValidateWorkflowParamsReentry `json:"reentry,omitzero"`
	// Triggers maps to "triggers": What starts the automation: 1 to 3 trigger objects, each type at most once.
	Triggers []ValidateWorkflowParamsTriggerItem `json:"triggers"`
	// Steps maps to "steps": Steps holds the "steps" field value.
	Steps []ValidateWorkflowParamsStepItem `json:"steps"`
	// Version maps to "version": Only with `workflow_id`, and then required.
	Version string `json:"version,omitzero"`
	// ConfirmContactExit maps to "confirm_contact_exit": Only with `workflow_id`.
	ConfirmContactExit *bool `json:"confirm_contact_exit,omitzero"`
}

// AutomationValidateWorkflowResultErrorItem holds structured API response data with 3 typed fields.
type AutomationValidateWorkflowResultErrorItem struct {
	// Path holds the "path" field value.
	Path string `json:"path,omitzero"`
	// Code holds the "code" field value.
	Code string `json:"code,omitzero"`
	// Message holds the "message" field value.
	Message string `json:"message,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasAutomationValidateWorkflowResultErrorItem prevents recursion during JSON marshaling and unmarshaling.
type aliasAutomationValidateWorkflowResultErrorItem AutomationValidateWorkflowResultErrorItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *AutomationValidateWorkflowResultErrorItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasAutomationValidateWorkflowResultErrorItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = AutomationValidateWorkflowResultErrorItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v AutomationValidateWorkflowResultErrorItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasAutomationValidateWorkflowResultErrorItem(v), v.Extra)
}

// AutomationValidateWorkflowResult defines the API response data: Validate an automation workflow.
type AutomationValidateWorkflowResult struct {
	// Valid maps to "valid": True when `POST /automation/workflows` would accept this body.
	Valid bool `json:"valid,omitzero"`
	// Errors maps to "errors": Errors holds the "errors" field value.
	Errors []AutomationValidateWorkflowResultErrorItem `json:"errors,omitzero"`
	// Warnings maps to "warnings": Warnings holds the "warnings" field value.
	Warnings []AutomationCreateWorkflowResultWarningItem `json:"warnings,omitzero"`
	// Definition maps to "definition": When valid, the automation as it would be created or, with `workflow_id`, as it would be after the edit.
	Definition *AutomationCreateWorkflowResultDefinition `json:"definition,omitzero"`
	// Changes maps to "changes": With `workflow_id` only.
	Changes map[string]any `json:"changes,omitzero"`
	// Impact maps to "impact": With `workflow_id` only.
	Impact map[string]any `json:"impact,omitzero"`
	// CurrentVersion maps to "current_version": With `workflow_id`, always (valid or not).
	CurrentVersion string `json:"current_version,omitzero"`
	// Unsupported maps to "unsupported": With `workflow_id`, on an unsupported_workflow error only.
	Unsupported []map[string]any `json:"unsupported,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasAutomationValidateWorkflowResult prevents recursion during JSON marshaling and unmarshaling.
type aliasAutomationValidateWorkflowResult AutomationValidateWorkflowResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *AutomationValidateWorkflowResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasAutomationValidateWorkflowResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = AutomationValidateWorkflowResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v AutomationValidateWorkflowResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasAutomationValidateWorkflowResult(v), v.Extra)
}

// AutomationGetWorkflowResultTemplatesValue holds structured API response data with 4 typed fields.
type AutomationGetWorkflowResultTemplatesValue struct {
	// TemplateID maps to "template_id": The template the step sends (its copy)
	TemplateID int64 `json:"template_id,omitzero"`
	// Name maps to "name": Left out when the template is missing.
	Name string `json:"name,omitzero"`
	// Subject maps to "subject": Left out when the template is missing.
	Subject string `json:"subject,omitzero"`
	// SourceTemplateID maps to "source_template_id": The template it was copied from, when known.
	SourceTemplateID int64 `json:"source_template_id,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasAutomationGetWorkflowResultTemplatesValue prevents recursion during JSON marshaling and unmarshaling.
type aliasAutomationGetWorkflowResultTemplatesValue AutomationGetWorkflowResultTemplatesValue

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *AutomationGetWorkflowResultTemplatesValue) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasAutomationGetWorkflowResultTemplatesValue
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = AutomationGetWorkflowResultTemplatesValue(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v AutomationGetWorkflowResultTemplatesValue) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasAutomationGetWorkflowResultTemplatesValue(v), v.Extra)
}

// AutomationGetWorkflowResultUnsupportedItem holds structured API response data with 4 typed fields.
type AutomationGetWorkflowResultUnsupportedItem struct {
	// Kind maps to "kind": trigger, step, condition or workflow.
	Kind string `json:"kind,omitzero"`
	// ID holds the "id" field value.
	ID int64 `json:"id,omitzero"`
	// Type holds the "type" field value.
	Type string `json:"type,omitzero"`
	// Reason holds the "reason" field value.
	Reason string `json:"reason,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasAutomationGetWorkflowResultUnsupportedItem prevents recursion during JSON marshaling and unmarshaling.
type aliasAutomationGetWorkflowResultUnsupportedItem AutomationGetWorkflowResultUnsupportedItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *AutomationGetWorkflowResultUnsupportedItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasAutomationGetWorkflowResultUnsupportedItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = AutomationGetWorkflowResultUnsupportedItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v AutomationGetWorkflowResultUnsupportedItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasAutomationGetWorkflowResultUnsupportedItem(v), v.Extra)
}

// AutomationGetWorkflowPreservedConditionItem holds structured API response data with 3 typed fields.
type AutomationGetWorkflowPreservedConditionItem struct {
	// Kind holds the "kind" field value.
	Kind string `json:"kind,omitzero"`
	// ID holds the "id" field value.
	ID int64 `json:"id,omitzero"`
	// Type maps to "type": The condition's stored event name.
	Type string `json:"type,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasAutomationGetWorkflowPreservedConditionItem prevents recursion during JSON marshaling and unmarshaling.
type aliasAutomationGetWorkflowPreservedConditionItem AutomationGetWorkflowPreservedConditionItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *AutomationGetWorkflowPreservedConditionItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasAutomationGetWorkflowPreservedConditionItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = AutomationGetWorkflowPreservedConditionItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v AutomationGetWorkflowPreservedConditionItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasAutomationGetWorkflowPreservedConditionItem(v), v.Extra)
}

// AutomationGetWorkflowPreservedSettingItem holds structured API response data with 3 typed fields.
type AutomationGetWorkflowPreservedSettingItem struct {
	// Path maps to "path": Path of the trigger or step in `request`, for example steps[2].
	Path string `json:"path,omitzero"`
	// ID holds the "id" field value.
	ID int64 `json:"id,omitzero"`
	// Fields holds the "fields" field value.
	Fields []string `json:"fields,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasAutomationGetWorkflowPreservedSettingItem prevents recursion during JSON marshaling and unmarshaling.
type aliasAutomationGetWorkflowPreservedSettingItem AutomationGetWorkflowPreservedSettingItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *AutomationGetWorkflowPreservedSettingItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasAutomationGetWorkflowPreservedSettingItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = AutomationGetWorkflowPreservedSettingItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v AutomationGetWorkflowPreservedSettingItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasAutomationGetWorkflowPreservedSettingItem(v), v.Extra)
}

// AutomationGetWorkflowResultPreserved defines the API response data: Stored settings that `request` does not show and that an update keeps.
type AutomationGetWorkflowResultPreserved struct {
	// Conditions maps to "conditions": Exit and reset conditions of the workflow.
	Conditions []AutomationGetWorkflowPreservedConditionItem `json:"conditions,omitzero"`
	// Settings maps to "settings": For each trigger or step of `request`, the stored settings it does not show.
	Settings []AutomationGetWorkflowPreservedSettingItem `json:"settings,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasAutomationGetWorkflowResultPreserved prevents recursion during JSON marshaling and unmarshaling.
type aliasAutomationGetWorkflowResultPreserved AutomationGetWorkflowResultPreserved

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *AutomationGetWorkflowResultPreserved) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasAutomationGetWorkflowResultPreserved
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = AutomationGetWorkflowResultPreserved(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v AutomationGetWorkflowResultPreserved) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasAutomationGetWorkflowResultPreserved(v), v.Extra)
}

// AutomationGetWorkflowResult defines the API response data: Get an automation workflow.
type AutomationGetWorkflowResult struct {
	// ID maps to "id": ID of the automation.
	ID int64 `json:"id,omitzero"`
	// Name maps to "name": Name of the automation.
	Name string `json:"name,omitzero"`
	// Description maps to "description": Internal description of the automation, when it has one.
	Description string `json:"description,omitzero"`
	// Version maps to "version": Identifies the current content of the automation; `PUT /automation/workflows/{workflowId}` needs it.
	Version string `json:"version,omitzero"`
	// Status maps to "status": active, pause, or inactive (a draft or a stopped automation)
	Status string `json:"status,omitzero"`
	// Editor maps to "editor": Editor the automation was built with.
	Editor string `json:"editor,omitzero"`
	// EditorURL maps to "editor_url": Link that opens the automation in the Brevo automation editor; left out when not available.
	EditorURL string `json:"editor_url,omitzero"`
	// Triggers maps to "triggers": Triggers holds the "triggers" field value.
	Triggers []AutomationCreateWorkflowDefinitionTriggerItem `json:"triggers,omitzero"`
	// Steps maps to "steps": Steps in path order, each with `id`, `type` and `next` (the following step id, or null).
	Steps []AutomationCreateWorkflowDefinitionStepItem `json:"steps,omitzero"`
	// Request maps to "request": The body of `PUT /automation/workflows/{workflowId}`, with `version`, ready to edit.
	Request map[string]any `json:"request,omitzero"`
	// Templates maps to "templates": For each send_email step, keyed by its id in `request`: the email it sends.
	Templates map[string]AutomationGetWorkflowResultTemplatesValue `json:"templates,omitzero"`
	// Unsupported maps to "unsupported": Parts of the workflow the API cannot express.
	Unsupported []AutomationGetWorkflowResultUnsupportedItem `json:"unsupported,omitzero"`
	// Preserved maps to "preserved": Stored settings that `request` does not show and that an update keeps.
	Preserved *AutomationGetWorkflowResultPreserved `json:"preserved,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasAutomationGetWorkflowResult prevents recursion during JSON marshaling and unmarshaling.
type aliasAutomationGetWorkflowResult AutomationGetWorkflowResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *AutomationGetWorkflowResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasAutomationGetWorkflowResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = AutomationGetWorkflowResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v AutomationGetWorkflowResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasAutomationGetWorkflowResult(v), v.Extra)
}

// UpdateWorkflowParamsReentry defines the request payload: Optional.
type UpdateWorkflowParamsReentry struct {
	// Allowed maps to "allowed": Contacts can enter the automation again.
	Allowed *bool `json:"allowed,omitzero"`
	// Delay maps to "delay": Minimum time before a contact can enter again, one ISO 8601 unit such as P1D.
	Delay string `json:"delay,omitzero"`
}

// UpdateWorkflowParamsTriggerItemListItem holds structured request payload with 2 typed fields.
type UpdateWorkflowParamsTriggerItemListItem struct {
	// ID maps to "id": List ID.
	ID int64 `json:"id"`
	// Name maps to "name": List name.
	Name string `json:"name"`
}

// UpdateWorkflowParamsTriggerItemSegment defines the request payload: contact_match_one_segment only.
type UpdateWorkflowParamsTriggerItemSegment struct {
	// ID maps to "id": Segment ID.
	ID int64 `json:"id"`
	// Name maps to "name": Segment name.
	Name string `json:"name"`
}

// UpdateWorkflowParamsTriggerItemOffset defines the request payload: anniversary only.
type UpdateWorkflowParamsTriggerItemOffset struct {
	// Duration maps to "duration": How many units before or after the date.
	Duration int64 `json:"duration"`
	// Unit maps to "unit": Unit of duration.
	Unit string `json:"unit"`
}

// UpdateWorkflowParamsTriggerItem holds structured request payload with 9 typed fields.
type UpdateWorkflowParamsTriggerItem struct {
	// ID maps to "id": Optional.
	ID json.RawMessage `json:"id,omitzero"`
	// Type maps to "type": Trigger type, as listed by `GET /automation/catalog`.
	Type string `json:"type"`
	// Lists maps to "lists": added_to_lists and removed_from_lists only.
	Lists []UpdateWorkflowParamsTriggerItemListItem `json:"lists,omitzero"`
	// EventName maps to "event_name": custom_event only.
	EventName string `json:"event_name,omitzero"`
	// Segment maps to "segment": contact_match_one_segment only.
	Segment *UpdateWorkflowParamsTriggerItemSegment `json:"segment,omitzero"`
	// Schedule maps to "schedule": contact_match_one_segment and anniversary.
	Schedule map[string]any `json:"schedule,omitzero"`
	// Attribute maps to "attribute": anniversary only.
	Attribute string `json:"attribute,omitzero"`
	// When maps to "when": anniversary only.
	When string `json:"when,omitzero"`
	// Offset maps to "offset": anniversary only.
	Offset *UpdateWorkflowParamsTriggerItemOffset `json:"offset,omitzero"`
}

// UpdateWorkflowParamsStepItem holds structured request payload with 15 typed fields.
type UpdateWorkflowParamsStepItem struct {
	// ID maps to "id": The integer id of an existing step, as `GET /automation/workflows/{workflowId}` returns it, keeps that step; a text label (1 to 32 letters, digits, _ or -) adds a new step.
	ID json.RawMessage `json:"id"`
	// Type maps to "type": Step type, as listed by `GET /automation/catalog`.
	Type string `json:"type"`
	// Next maps to "next": The id (integer) or label (text) of the step that runs after this one, or null for the last step.
	Next json.RawMessage `json:"next"`
	// SendEmail maps to "send_email": SendEmail holds the "send_email" field value.
	SendEmail map[string]any `json:"send_email,omitzero"`
	// TimeDelay maps to "time_delay": time_delay steps only: `{"duration": "P2D"}`.
	TimeDelay map[string]any `json:"time_delay,omitzero"`
	// AddToList maps to "add_to_list": add_to_list steps only: `{"lists": [{"id": <list ID>, "name": "<list name>"}]}`.
	AddToList map[string]any `json:"add_to_list,omitzero"`
	// RemoveFromList maps to "remove_from_list": remove_from_list steps only: `{"lists": [{"id": <list ID>, "name": "<list name>"}]}`.
	RemoveFromList map[string]any `json:"remove_from_list,omitzero"`
	// UpdateContactAttribute maps to "update_contact_attribute": update_contact_attribute steps only: `{"attribute", "action": "set" or "clear", "type": "text", "boolean", "category", "date", "number" or "multiple_choice"}`.
	UpdateContactAttribute map[string]any `json:"update_contact_attribute,omitzero"`
	// CallWebhook maps to "call_webhook": CallWebhook holds the "call_webhook" field value.
	CallWebhook map[string]any `json:"call_webhook,omitzero"`
	// SendSMS maps to "send_sms": SendSMS holds the "send_sms" field value.
	SendSMS map[string]any `json:"send_sms,omitzero"`
	// DeleteContact maps to "delete_contact": delete_contact steps only: `{}` (no fields).
	DeleteContact map[string]any `json:"delete_contact,omitzero"`
	// BlocklistContact maps to "blocklist_contact": blocklist_contact steps only: `{"scope": "transactional", "marketing" or "both", "senders": [sender email addresses]}`.
	BlocklistContact map[string]any `json:"blocklist_contact,omitzero"`
	// StartAnotherWorkflow maps to "start_another_workflow": start_another_workflow steps only: `{"workflow_id": <ID of another automation of the account>, "step_id": <optional step ID of that automation>}`.
	StartAnotherWorkflow map[string]any `json:"start_another_workflow,omitzero"`
	// GoToStep maps to "go_to_step": go_to_step steps only: `{"step": <id or label of another step of this automation>}`.
	GoToStep map[string]any `json:"go_to_step,omitzero"`
	// PercentageSplit maps to "percentage_split": percentage_split steps only: `{"variants": [{"percentage": <above 0, at most one decimal>, "next": <first step of the path, or null>}]}`.
	PercentageSplit map[string]any `json:"percentage_split,omitzero"`
}

// UpdateWorkflowParams defines the request payload: Update an automation workflow.
type UpdateWorkflowParams struct {
	// Name maps to "name": Name of the automation, as shown in Brevo.
	Name string `json:"name"`
	// Description maps to "description": Optional internal description of the automation.
	Description string `json:"description,omitzero"`
	// Reentry maps to "reentry": Optional.
	Reentry *UpdateWorkflowParamsReentry `json:"reentry,omitzero"`
	// Triggers maps to "triggers": The whole new list of triggers, 1 to 3 trigger objects, each type at most once.
	Triggers []UpdateWorkflowParamsTriggerItem `json:"triggers"`
	// Steps maps to "steps": The whole new chain of steps, 1 to 50 step objects: `{"id": <id or label>, "type": "<step type>", "<step type>": {<fields>}, "next": <id or label of the next step> or null}`.
	Steps []UpdateWorkflowParamsStepItem `json:"steps"`
	// Version maps to "version": Required.
	Version string `json:"version"`
	// ConfirmContactExit maps to "confirm_contact_exit": Optional.
	ConfirmContactExit *bool `json:"confirm_contact_exit,omitzero"`
}

// AutomationUpdateWorkflowResult defines the API response data: Update an automation workflow.
type AutomationUpdateWorkflowResult struct {
	// ID maps to "id": ID of the automation.
	ID int64 `json:"id,omitzero"`
	// Status maps to "status": Status of the automation, unchanged by the edit.
	Status string `json:"status,omitzero"`
	// Version maps to "version": The new version, the one `GET /automation/workflows/{workflowId}` now returns; send it with the next edit.
	Version string `json:"version,omitzero"`
	// Warnings maps to "warnings": Problems that do not block, each with `path`, `code`, `message` and, for template warnings, `template_id`.
	Warnings []AutomationCreateWorkflowResultWarningItem `json:"warnings,omitzero"`
	// Changes maps to "changes": Changes holds the "changes" field value.
	Changes map[string]any `json:"changes,omitzero"`
	// Impact maps to "impact": `{"waiting_contacts", "steps": [{id, type, waiting_contacts}]}`: the contacts that were waiting on removed steps of an active or paused automation.
	Impact map[string]any `json:"impact,omitzero"`
	// Definition maps to "definition": The workflow after the edit, as `GET /automation/workflows/{workflowId}` returns it.
	Definition *AutomationCreateWorkflowResultDefinition `json:"definition,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasAutomationUpdateWorkflowResult prevents recursion during JSON marshaling and unmarshaling.
type aliasAutomationUpdateWorkflowResult AutomationUpdateWorkflowResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *AutomationUpdateWorkflowResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasAutomationUpdateWorkflowResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = AutomationUpdateWorkflowResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v AutomationUpdateWorkflowResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasAutomationUpdateWorkflowResult(v), v.Extra)
}

// AutomationWorkflowMetricsDateRange defines the API response data: The date range the metrics cover.
type AutomationWorkflowMetricsDateRange struct {
	// Period maps to "period": The `date_range` preset used, `custom` for `from_date` and `to_date`, or `all_time` when neither was given.
	Period string `json:"period,omitzero"`
	// From maps to "from": Start of the range, UTC (`YYYY-MM-DDThh:mm:ssZ`).
	From string `json:"from,omitzero"`
	// To maps to "to": End of the range, UTC.
	To string `json:"to,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasAutomationWorkflowMetricsDateRange prevents recursion during JSON marshaling and unmarshaling.
type aliasAutomationWorkflowMetricsDateRange AutomationWorkflowMetricsDateRange

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *AutomationWorkflowMetricsDateRange) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasAutomationWorkflowMetricsDateRange
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = AutomationWorkflowMetricsDateRange(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v AutomationWorkflowMetricsDateRange) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasAutomationWorkflowMetricsDateRange(v), v.Extra)
}

// AutomationWorkflowMetricsThroughputActiveNow defines the API response data: Contacts in the workflow when the request was served.
type AutomationWorkflowMetricsThroughputActiveNow struct {
	// Count holds the "count" field value.
	Count int64 `json:"count,omitzero"`
	// AsOf maps to "as_of": When the count was taken.
	AsOf string `json:"as_of,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasAutomationWorkflowMetricsThroughputActiveNow prevents recursion during JSON marshaling and unmarshaling.
type aliasAutomationWorkflowMetricsThroughputActiveNow AutomationWorkflowMetricsThroughputActiveNow

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *AutomationWorkflowMetricsThroughputActiveNow) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasAutomationWorkflowMetricsThroughputActiveNow
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = AutomationWorkflowMetricsThroughputActiveNow(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v AutomationWorkflowMetricsThroughputActiveNow) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasAutomationWorkflowMetricsThroughputActiveNow(v), v.Extra)
}

// AutomationWorkflowMetricsEntryBreakdown defines the API response data: Contacts that started the workflow through the triggers it has now, and through triggers that were deleted since.
type AutomationWorkflowMetricsEntryBreakdown struct {
	// ThroughDisplayedTriggers holds the "through_displayed_triggers" field value.
	ThroughDisplayedTriggers int64 `json:"through_displayed_triggers,omitzero"`
	// ThroughDeletedTriggers holds the "through_deleted_triggers" field value.
	ThroughDeletedTriggers int64 `json:"through_deleted_triggers,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasAutomationWorkflowMetricsEntryBreakdown prevents recursion during JSON marshaling and unmarshaling.
type aliasAutomationWorkflowMetricsEntryBreakdown AutomationWorkflowMetricsEntryBreakdown

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *AutomationWorkflowMetricsEntryBreakdown) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasAutomationWorkflowMetricsEntryBreakdown
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = AutomationWorkflowMetricsEntryBreakdown(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v AutomationWorkflowMetricsEntryBreakdown) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasAutomationWorkflowMetricsEntryBreakdown(v), v.Extra)
}

// AutomationWorkflowMetricsThroughput defines the API response data: Contacts over the date range, except `active_now`, which is a snapshot.
type AutomationWorkflowMetricsThroughput struct {
	// Started maps to "started": Contacts that started the workflow.
	Started int64 `json:"started,omitzero"`
	// Finished maps to "finished": Contacts that reached the end of the workflow.
	Finished int64 `json:"finished,omitzero"`
	// Suspended maps to "suspended": Contacts that left the workflow before its end.
	Suspended int64 `json:"suspended,omitzero"`
	// ActiveNow maps to "active_now": Contacts in the workflow when the request was served.
	ActiveNow *AutomationWorkflowMetricsThroughputActiveNow `json:"active_now,omitzero"`
	// EntryBreakdown maps to "entry_breakdown": Contacts that started the workflow through the triggers it has now, and through triggers that were deleted since.
	EntryBreakdown *AutomationWorkflowMetricsEntryBreakdown `json:"entry_breakdown,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasAutomationWorkflowMetricsThroughput prevents recursion during JSON marshaling and unmarshaling.
type aliasAutomationWorkflowMetricsThroughput AutomationWorkflowMetricsThroughput

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *AutomationWorkflowMetricsThroughput) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasAutomationWorkflowMetricsThroughput
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = AutomationWorkflowMetricsThroughput(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v AutomationWorkflowMetricsThroughput) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasAutomationWorkflowMetricsThroughput(v), v.Extra)
}

// AutomationWorkflowMetricsConversionsEventItem holds structured API response data with 4 typed fields.
type AutomationWorkflowMetricsConversionsEventItem struct {
	// ID maps to "id": ID of the conversion event.
	ID int64 `json:"id,omitzero"`
	// Name maps to "name": Name of the conversion event.
	Name string `json:"name,omitzero"`
	// Count maps to "count": Number of conversions.
	Count int64 `json:"count,omitzero"`
	// Revenue maps to "revenue": Revenue of the conversions.
	Revenue Decimal `json:"revenue,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasAutomationWorkflowMetricsConversionsEventItem prevents recursion during JSON marshaling and unmarshaling.
type aliasAutomationWorkflowMetricsConversionsEventItem AutomationWorkflowMetricsConversionsEventItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *AutomationWorkflowMetricsConversionsEventItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasAutomationWorkflowMetricsConversionsEventItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = AutomationWorkflowMetricsConversionsEventItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v AutomationWorkflowMetricsConversionsEventItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasAutomationWorkflowMetricsConversionsEventItem(v), v.Extra)
}

// AutomationWorkflowMetricsConversions defines the API response data: Conversion events attributed to the workflow's message steps, each summed over the steps.
type AutomationWorkflowMetricsConversions struct {
	// Currency maps to "currency": Currency of `revenue`.
	Currency string `json:"currency,omitzero"`
	// Events holds the "events" field value.
	Events []AutomationWorkflowMetricsConversionsEventItem `json:"events,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasAutomationWorkflowMetricsConversions prevents recursion during JSON marshaling and unmarshaling.
type aliasAutomationWorkflowMetricsConversions AutomationWorkflowMetricsConversions

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *AutomationWorkflowMetricsConversions) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasAutomationWorkflowMetricsConversions
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = AutomationWorkflowMetricsConversions(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v AutomationWorkflowMetricsConversions) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasAutomationWorkflowMetricsConversions(v), v.Extra)
}

// AutomationChannelMetrics defines the API response data: Message metrics of a channel or step.
type AutomationChannelMetrics struct {
	// Sent holds the "sent" field value.
	Sent int64 `json:"sent,omitzero"`
	// Delivered holds the "delivered" field value.
	Delivered int64 `json:"delivered,omitzero"`
	// DeliverabilityRate holds the "deliverability_rate" field value.
	DeliverabilityRate Decimal `json:"deliverability_rate,omitzero"`
	// Opens holds the "opens" field value.
	Opens *int64 `json:"opens,omitzero"`
	// UniqueOpens holds the "unique_opens" field value.
	UniqueOpens *int64 `json:"unique_opens,omitzero"`
	// OpenRate holds the "open_rate" field value.
	OpenRate Decimal `json:"open_rate,omitzero"`
	// Clicks holds the "clicks" field value.
	Clicks *int64 `json:"clicks,omitzero"`
	// UniqueClicks holds the "unique_clicks" field value.
	UniqueClicks *int64 `json:"unique_clicks,omitzero"`
	// ClickThroughRate holds the "click_through_rate" field value.
	ClickThroughRate Decimal `json:"click_through_rate,omitzero"`
	// ClickToOpenRate holds the "click_to_open_rate" field value.
	ClickToOpenRate Decimal `json:"click_to_open_rate,omitzero"`
	// SoftBounces holds the "soft_bounces" field value.
	SoftBounces *int64 `json:"soft_bounces,omitzero"`
	// HardBounces holds the "hard_bounces" field value.
	HardBounces *int64 `json:"hard_bounces,omitzero"`
	// Unsubscribes holds the "unsubscribes" field value.
	Unsubscribes *int64 `json:"unsubscribes,omitzero"`
	// UnsubscribeRate holds the "unsubscribe_rate" field value.
	UnsubscribeRate Decimal `json:"unsubscribe_rate,omitzero"`
	// SpamComplaints holds the "spam_complaints" field value.
	SpamComplaints *int64 `json:"spam_complaints,omitzero"`
	// SpamComplaintRate holds the "spam_complaint_rate" field value.
	SpamComplaintRate Decimal `json:"spam_complaint_rate,omitzero"`
	// UntrackableContacts maps to "untrackable_contacts": Contacts whose opens cannot be tracked (email only)
	UntrackableContacts *int64 `json:"untrackable_contacts,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasAutomationChannelMetrics prevents recursion during JSON marshaling and unmarshaling.
type aliasAutomationChannelMetrics AutomationChannelMetrics

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *AutomationChannelMetrics) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasAutomationChannelMetrics
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = AutomationChannelMetrics(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v AutomationChannelMetrics) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasAutomationChannelMetrics(v), v.Extra)
}

// AutomationWorkflowMetricsStepItem holds structured API response data with 5 typed fields.
type AutomationWorkflowMetricsStepItem struct {
	// ID maps to "id": ID of the step.
	ID int64 `json:"id,omitzero"`
	// Type maps to "type": Type of the step.
	Type string `json:"type,omitzero"`
	// Channel maps to "channel": Channel of a message step (`email`, `sms`, `whatsapp` or `push`), `null` otherwise.
	Channel *string `json:"channel,omitzero"`
	// Contacts maps to "contacts": Contacts that went through the step over the date range.
	Contacts int64 `json:"contacts,omitzero"`
	// Metrics maps to "metrics": Message metrics of a message step, `null` otherwise.
	Metrics *AutomationChannelMetrics `json:"metrics,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasAutomationWorkflowMetricsStepItem prevents recursion during JSON marshaling and unmarshaling.
type aliasAutomationWorkflowMetricsStepItem AutomationWorkflowMetricsStepItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *AutomationWorkflowMetricsStepItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasAutomationWorkflowMetricsStepItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = AutomationWorkflowMetricsStepItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v AutomationWorkflowMetricsStepItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasAutomationWorkflowMetricsStepItem(v), v.Extra)
}

// AutomationWorkflowMetrics defines the API response data: Get the metrics of an automation workflow.
type AutomationWorkflowMetrics struct {
	// ID maps to "id": ID of the automation workflow.
	ID int64 `json:"id,omitzero"`
	// Name maps to "name": Name of the automation workflow.
	Name string `json:"name,omitzero"`
	// Status maps to "status": Current status of the workflow.
	Status string `json:"status,omitzero"`
	// DateRange maps to "date_range": The date range the metrics cover.
	DateRange *AutomationWorkflowMetricsDateRange `json:"date_range,omitzero"`
	// Throughput maps to "throughput": Contacts over the date range, except `active_now`, which is a snapshot.
	Throughput *AutomationWorkflowMetricsThroughput `json:"throughput,omitzero"`
	// Conversions maps to "conversions": Conversion events attributed to the workflow's message steps, each summed over the steps.
	Conversions *AutomationWorkflowMetricsConversions `json:"conversions,omitzero"`
	// Channels maps to "channels": Message metrics summed per channel, keyed by channel (`email`, `sms`, `whatsapp`, `push`).
	Channels map[string]AutomationChannelMetrics `json:"channels,omitzero"`
	// Steps maps to "steps": Only with `include=steps`.
	Steps []AutomationWorkflowMetricsStepItem `json:"steps,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasAutomationWorkflowMetrics prevents recursion during JSON marshaling and unmarshaling.
type aliasAutomationWorkflowMetrics AutomationWorkflowMetrics

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *AutomationWorkflowMetrics) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasAutomationWorkflowMetrics
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = AutomationWorkflowMetrics(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v AutomationWorkflowMetrics) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasAutomationWorkflowMetrics(v), v.Extra)
}

// UpdateWorkflowStatusParams defines the request payload: Update the status of an automation workflow.
type UpdateWorkflowStatusParams struct {
	// Status maps to "status": Status holds the "status" field value.
	Status string `json:"status"`
}

// AutomationUpdateWorkflowStatusResult defines the API response data: Update the status of an automation workflow.
type AutomationUpdateWorkflowStatusResult struct {
	// Status maps to "status": True when the status changed.
	Status bool `json:"status,omitzero"`
	// Reason maps to "reason": Why the status was not changed, when it was not.
	Reason string `json:"reason,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasAutomationUpdateWorkflowStatusResult prevents recursion during JSON marshaling and unmarshaling.
type aliasAutomationUpdateWorkflowStatusResult AutomationUpdateWorkflowStatusResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *AutomationUpdateWorkflowStatusResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasAutomationUpdateWorkflowStatusResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = AutomationUpdateWorkflowStatusResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v AutomationUpdateWorkflowStatusResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasAutomationUpdateWorkflowStatusResult(v), v.Extra)
}

// EmailCampaignListResultItemEmailExpirationDate defines the API response data: Expiration date configuration for the email campaign, if set.
type EmailCampaignListResultItemEmailExpirationDate struct {
	// Duration maps to "duration": Duration of the email expiry.
	Duration int64 `json:"duration,omitzero"`
	// Unit maps to "unit": Unit of the duration.
	Unit string `json:"unit,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasEmailCampaignListResultItemEmailExpirationDate prevents recursion during JSON marshaling and unmarshaling.
type aliasEmailCampaignListResultItemEmailExpirationDate EmailCampaignListResultItemEmailExpirationDate

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *EmailCampaignListResultItemEmailExpirationDate) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasEmailCampaignListResultItemEmailExpirationDate
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = EmailCampaignListResultItemEmailExpirationDate(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v EmailCampaignListResultItemEmailExpirationDate) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasEmailCampaignListResultItemEmailExpirationDate(v), v.Extra)
}

// EmailSenderResult holds shared API response data with 3 typed fields.
type EmailSenderResult struct {
	// Email maps to "email": Sender email of the campaign.
	Email string `json:"email,omitzero"`
	// ID maps to "id": Sender id of the campaign.
	ID int64 `json:"id,omitzero"`
	// Name maps to "name": Sender name of the campaign.
	Name string `json:"name,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasEmailSenderResult prevents recursion during JSON marshaling and unmarshaling.
type aliasEmailSenderResult EmailSenderResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *EmailSenderResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasEmailSenderResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = EmailSenderResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v EmailSenderResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasEmailSenderResult(v), v.Extra)
}

// EmailCampaignListResultCampaignItemRecipients holds structured API response data with 4 typed fields.
type EmailCampaignListResultCampaignItemRecipients struct {
	// ExcludedSegments maps to "excludedSegments": Segment IDs excluded from the campaign.
	ExcludedSegments []int64 `json:"excludedSegments,omitzero"`
	// ExclusionLists holds the "exclusionLists" field value.
	ExclusionLists []int64 `json:"exclusionLists"`
	// Lists holds the "lists" field value.
	Lists []int64 `json:"lists"`
	// Segments maps to "segments": Segment IDs included in the campaign.
	Segments []int64 `json:"segments,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasEmailCampaignListResultCampaignItemRecipients prevents recursion during JSON marshaling and unmarshaling.
type aliasEmailCampaignListResultCampaignItemRecipients EmailCampaignListResultCampaignItemRecipients

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *EmailCampaignListResultCampaignItemRecipients) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasEmailCampaignListResultCampaignItemRecipients
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = EmailCampaignListResultCampaignItemRecipients(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v EmailCampaignListResultCampaignItemRecipients) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasEmailCampaignListResultCampaignItemRecipients(v), v.Extra)
}

// EmailCampaignListResultCampaignStatItem holds structured API response data with 18 typed fields.
type EmailCampaignListResultCampaignStatItem struct {
	// AppleMppOpens maps to "appleMppOpens": Numbers of times your email has been opened automatically through Apple MPP.
	AppleMppOpens int64 `json:"appleMppOpens"`
	// Clickers maps to "clickers": Number of total clicks for the campaign.
	Clickers int64 `json:"clickers"`
	// Complaints maps to "complaints": Number of complaints (Spam reports) for the campaign.
	Complaints int64 `json:"complaints"`
	// Deferred maps to "deferred": Number of deferred emails for the campaign.
	Deferred int64 `json:"deferred,omitzero"`
	// Delivered maps to "delivered": Number of delivered emails for the campaign.
	Delivered int64 `json:"delivered"`
	// EstimatedViews maps to "estimatedViews": Rate of recipients without any privacy protection option enabled in their email client, applied to all delivered emails.
	EstimatedViews int64 `json:"estimatedViews,omitzero"`
	// HardBounces maps to "hardBounces": Number of hard bounces for the campaign.
	HardBounces int64 `json:"hardBounces"`
	// ListID maps to "listId": List Id of email campaign (only in case of get email campaign(s)(not for global stats))
	ListID int64 `json:"listId,omitzero"`
	// OpensRate maps to "opensRate": Percentage of recipients who open the email out of your total number of recipients.
	OpensRate Decimal `json:"opensRate"`
	// ReturnBounce maps to "returnBounce": Total number of non-delivered campaigns for a particular campaign id.
	ReturnBounce int64 `json:"returnBounce,omitzero"`
	// Sent maps to "sent": Number of sent emails for the campaign.
	Sent int64 `json:"sent"`
	// SoftBounces maps to "softBounces": Number of softbounce for the campaign.
	SoftBounces int64 `json:"softBounces"`
	// TrackableViews maps to "trackableViews": Recipients without any privacy protection option enabled in their email email client.
	TrackableViews int64 `json:"trackableViews"`
	// TrackableViewsRate maps to "trackableViewsRate": Rate of recipients without any privacy protection option enabled in their email client.
	TrackableViewsRate Decimal `json:"trackableViewsRate,omitzero"`
	// UniqueClicks maps to "uniqueClicks": Number of unique clicks for the campaign.
	UniqueClicks int64 `json:"uniqueClicks"`
	// UniqueViews maps to "uniqueViews": Number of unique openings for the campaign.
	UniqueViews int64 `json:"uniqueViews"`
	// Unsubscriptions maps to "unsubscriptions": Number of unsubscription for the campaign.
	Unsubscriptions int64 `json:"unsubscriptions"`
	// Viewed maps to "viewed": Number of openings for the campaign.
	Viewed int64 `json:"viewed"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasEmailCampaignListResultCampaignStatItem prevents recursion during JSON marshaling and unmarshaling.
type aliasEmailCampaignListResultCampaignStatItem EmailCampaignListResultCampaignStatItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *EmailCampaignListResultCampaignStatItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasEmailCampaignListResultCampaignStatItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = EmailCampaignListResultCampaignStatItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v EmailCampaignListResultCampaignStatItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasEmailCampaignListResultCampaignStatItem(v), v.Extra)
}

// DeviceBrowserStats defines the API response data: Schema for getDeviceBrowserStats.
type DeviceBrowserStats struct {
	// Clickers maps to "clickers": Number of total clicks for the campaign using the particular browser.
	Clickers int64 `json:"clickers"`
	// UniqueClicks maps to "uniqueClicks": Number of unique clicks for the campaign using the particular browser.
	UniqueClicks int64 `json:"uniqueClicks"`
	// UniqueViews maps to "uniqueViews": Number of unique openings for the campaign using the particular browser.
	UniqueViews int64 `json:"uniqueViews"`
	// Viewed maps to "viewed": Number of openings for the campaign using the particular browser.
	Viewed int64 `json:"viewed"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasDeviceBrowserStats prevents recursion during JSON marshaling and unmarshaling.
type aliasDeviceBrowserStats DeviceBrowserStats

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *DeviceBrowserStats) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasDeviceBrowserStats
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = DeviceBrowserStats(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v DeviceBrowserStats) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasDeviceBrowserStats(v), v.Extra)
}

// EmailCampaignListResultStatisticsStatsByDevice holds structured API response data with 4 typed fields.
type EmailCampaignListResultStatisticsStatsByDevice struct {
	// Desktop maps to "desktop": Statistics of the campaign on the basis of desktop devices.
	Desktop map[string]DeviceBrowserStats `json:"desktop,omitzero"`
	// Mobile maps to "mobile": Statistics of the campaign on the basis of mobile devices.
	Mobile map[string]DeviceBrowserStats `json:"mobile,omitzero"`
	// Tablet maps to "tablet": Statistics of the campaign on the basis of tablet devices.
	Tablet map[string]DeviceBrowserStats `json:"tablet,omitzero"`
	// Unknown maps to "unknown": Statistics of the campaign on the basis of unknown devices.
	Unknown map[string]DeviceBrowserStats `json:"unknown,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasEmailCampaignListResultStatisticsStatsByDevice prevents recursion during JSON marshaling and unmarshaling.
type aliasEmailCampaignListResultStatisticsStatsByDevice EmailCampaignListResultStatisticsStatsByDevice

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *EmailCampaignListResultStatisticsStatsByDevice) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasEmailCampaignListResultStatisticsStatsByDevice
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = EmailCampaignListResultStatisticsStatsByDevice(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v EmailCampaignListResultStatisticsStatsByDevice) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasEmailCampaignListResultStatisticsStatsByDevice(v), v.Extra)
}

// EmailCampaignListResultCampaignItemStatistics holds structured API response data with 8 typed fields.
type EmailCampaignListResultCampaignItemStatistics struct {
	// CampaignStats maps to "campaignStats": List-wise statistics of the campaign.
	CampaignStats []EmailCampaignListResultCampaignStatItem `json:"campaignStats"`
	// GlobalStats maps to "globalStats": Overall statistics of the campaign.
	GlobalStats EmailCampaignListResultCampaignStatItem `json:"globalStats"`
	// LinksStats maps to "linksStats": Statistics about the number of clicks for each link in the campaign.
	LinksStats map[string]int64 `json:"linksStats"`
	// MirrorClick maps to "mirrorClick": Number of clicks on mirror link.
	MirrorClick int64 `json:"mirrorClick"`
	// Remaining maps to "remaining": Number of remaining emails to send.
	Remaining int64 `json:"remaining"`
	// StatsByBrowser maps to "statsByBrowser": Statistics of the campaign grouped by browser.
	StatsByBrowser map[string]DeviceBrowserStats `json:"statsByBrowser,omitzero"`
	// StatsByDevice holds the "statsByDevice" field value.
	StatsByDevice *EmailCampaignListResultStatisticsStatsByDevice `json:"statsByDevice,omitzero"`
	// StatsByDomain maps to "statsByDomain": Statistics of the campaign grouped by email domain.
	StatsByDomain map[string]CampaignStats `json:"statsByDomain,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasEmailCampaignListResultCampaignItemStatistics prevents recursion during JSON marshaling and unmarshaling.
type aliasEmailCampaignListResultCampaignItemStatistics EmailCampaignListResultCampaignItemStatistics

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *EmailCampaignListResultCampaignItemStatistics) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasEmailCampaignListResultCampaignItemStatistics
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = EmailCampaignListResultCampaignItemStatistics(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v EmailCampaignListResultCampaignItemStatistics) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasEmailCampaignListResultCampaignItemStatistics(v), v.Extra)
}

// EmailCampaignListResultCampaignItem holds structured API response data with 43 typed fields.
type EmailCampaignListResultCampaignItem struct {
	// AttachmentFile maps to "attachmentFile": Url of the attachment file.
	AttachmentFile string `json:"attachmentFile,omitzero"`
	// ABTesting maps to "abTesting": Status of A/B Test for the campaign.
	ABTesting bool `json:"abTesting,omitzero"`
	// ID maps to "id": ID of the campaign.
	ID int64 `json:"id"`
	// Name maps to "name": Name of the campaign.
	Name string `json:"name"`
	// PreviewText maps to "previewText": Preview text or preheader of the email campaign.
	PreviewText string `json:"previewText,omitzero"`
	// ScheduledAt maps to "scheduledAt": UTC date-time on which campaign is scheduled (YYYY-MM-DDTHH:mm:ss.SSSZ)
	ScheduledAt string `json:"scheduledAt,omitzero"`
	// SendAtBestTime maps to "sendAtBestTime": It is true if you have chosen to send your campaign at best time, otherwise it is false.
	SendAtBestTime bool `json:"sendAtBestTime,omitzero"`
	// SplitRule maps to "splitRule": The size of your ab-test groups.
	SplitRule int64 `json:"splitRule,omitzero"`
	// Status maps to "status": Status of the campaign.
	Status string `json:"status"`
	// Subject maps to "subject": Subject of the campaign.
	Subject string `json:"subject,omitzero"`
	// SubjectA maps to "subjectA": Subject A of the ab-test campaign.
	SubjectA string `json:"subjectA,omitzero"`
	// SubjectB maps to "subjectB": Subject B of the ab-test campaign.
	SubjectB string `json:"subjectB,omitzero"`
	// Type maps to "type": Type of campaign.
	Type string `json:"type"`
	// WinnerCriteria maps to "winnerCriteria": Criteria for the winning version.
	WinnerCriteria string `json:"winnerCriteria,omitzero"`
	// WinnerDelay maps to "winnerDelay": The duration of the test in hours at the end of which the winning version will be sent.
	WinnerDelay int64 `json:"winnerDelay,omitzero"`
	// AttachmentURL maps to "attachmentUrl": URL of the attachment file associated with the campaign.
	AttachmentURL string `json:"attachmentUrl,omitzero"`
	// CreatedAt maps to "createdAt": Creation UTC date-time of the campaign (YYYY-MM-DDTHH:mm:ss.SSSZ)
	CreatedAt string `json:"createdAt"`
	// EmailExpirationDate maps to "emailExpirationDate": Expiration date configuration for the email campaign, if set.
	EmailExpirationDate *EmailCampaignListResultItemEmailExpirationDate `json:"emailExpirationDate,omitzero"`
	// Footer maps to "footer": Footer of the campaign.
	Footer string `json:"footer"`
	// Header maps to "header": Header of the campaign.
	Header string `json:"header"`
	// HTMLContent maps to "htmlContent": HTML content of the campaign.
	HTMLContent string `json:"htmlContent"`
	// InlineImageActivation maps to "inlineImageActivation": Status of inline image.
	InlineImageActivation bool `json:"inlineImageActivation,omitzero"`
	// MirrorActive maps to "mirrorActive": Status of mirror links in campaign.
	MirrorActive bool `json:"mirrorActive,omitzero"`
	// ModifiedAt maps to "modifiedAt": UTC date-time of last modification of the campaign (YYYY-MM-DDTHH:mm:ss.SSSZ)
	ModifiedAt string `json:"modifiedAt"`
	// Recurring maps to "recurring": FOR TRIGGER ONLY !
	Recurring bool `json:"recurring,omitzero"`
	// ReplyTo maps to "replyTo": Email defined as the "Reply to" of the campaign.
	ReplyTo string `json:"replyTo"`
	// ReturnBounce maps to "returnBounce": Total number of non-delivered campaigns for a particular campaign id.
	ReturnBounce int64 `json:"returnBounce,omitzero"`
	// Sender holds the "sender" field value.
	Sender EmailSenderResult `json:"sender"`
	// SentDate maps to "sentDate": Sent UTC date-time of the campaign (YYYY-MM-DDTHH:mm:ss.SSSZ).
	SentDate string `json:"sentDate,omitzero"`
	// ShareLink maps to "shareLink": Link to share the campaign on social medias.
	ShareLink string `json:"shareLink,omitzero"`
	// Tag maps to "tag": Tag of the campaign.
	Tag string `json:"tag,omitzero"`
	// Tags maps to "tags": List of tags of the campaign.
	Tags []string `json:"tags,omitzero"`
	// TestSent maps to "testSent": Retrieved the status of test email sending.
	TestSent bool `json:"testSent"`
	// ToField maps to "toField": Customisation of the "to" field of the campaign.
	ToField string `json:"toField,omitzero"`
	// UTMCampaignValue maps to "utmCampaignValue": The utm_campaign value applied to the campaign's tracking links.
	UTMCampaignValue string `json:"utmCampaignValue,omitzero"`
	// UTMContent maps to "utmContent": The utm_content value applied to the campaign's tracking links.
	UTMContent string `json:"utmContent,omitzero"`
	// UTMID maps to "utmID": Legacy numeric utm_id value applied to the campaign's tracking links.
	UTMID int64 `json:"utmID,omitzero"`
	// UTMID2 maps to "utmId": The utm_id value applied to the campaign's tracking links, returned verbatim as a string.
	UTMID2 string `json:"utmId,omitzero"`
	// UTMMedium maps to "utmMedium": The utm_medium value applied to the campaign's tracking links.
	UTMMedium string `json:"utmMedium,omitzero"`
	// UTMSource maps to "utmSource": The utm_source value applied to the campaign's tracking links.
	UTMSource string `json:"utmSource,omitzero"`
	// UTMTerm maps to "utmTerm": The utm_term value applied to the campaign's tracking links.
	UTMTerm string `json:"utmTerm,omitzero"`
	// Recipients holds the "recipients" field value.
	Recipients EmailCampaignListResultCampaignItemRecipients `json:"recipients"`
	// Statistics holds the "statistics" field value.
	Statistics EmailCampaignListResultCampaignItemStatistics `json:"statistics"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasEmailCampaignListResultCampaignItem prevents recursion during JSON marshaling and unmarshaling.
type aliasEmailCampaignListResultCampaignItem EmailCampaignListResultCampaignItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *EmailCampaignListResultCampaignItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasEmailCampaignListResultCampaignItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = EmailCampaignListResultCampaignItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v EmailCampaignListResultCampaignItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasEmailCampaignListResultCampaignItem(v), v.Extra)
}

// EmailCampaignListResult defines the API response data: Return all your created email campaigns.
type EmailCampaignListResult struct {
	// Campaigns holds the "campaigns" field value.
	Campaigns []EmailCampaignListResultCampaignItem `json:"campaigns,omitzero"`
	// Count maps to "count": Number of Email campaigns retrieved.
	Count int64 `json:"count,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasEmailCampaignListResult prevents recursion during JSON marshaling and unmarshaling.
type aliasEmailCampaignListResult EmailCampaignListResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *EmailCampaignListResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasEmailCampaignListResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = EmailCampaignListResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v EmailCampaignListResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasEmailCampaignListResult(v), v.Extra)
}

// EmailCampaignCreateParamsEmailExpirationDate defines the request payload: To reduce your carbon footprint, set an expiration date for your email.
type EmailCampaignCreateParamsEmailExpirationDate struct {
	// Duration maps to "duration": Duration of the email expiry.
	Duration *int64 `json:"duration,omitzero"`
	// Unit maps to "unit": unit of the duration.
	Unit string `json:"unit,omitzero"`
}

// EmailCampaignCreateParamsRecipients defines the request payload: Segment ids and List ids to include/exclude from campaign.
type EmailCampaignCreateParamsRecipients struct {
	// ExclusionListIDs maps to "exclusionListIds": List ids to exclude from the campaign.
	ExclusionListIDs []int64 `json:"exclusionListIds,omitzero"`
	// ExclusionSegmentIDs maps to "exclusionSegmentIds": Segment ids which have to be excluded from a campaign.
	ExclusionSegmentIDs []int64 `json:"exclusionSegmentIds,omitzero"`
	// ListIDs maps to "listIds": **Mandatory if scheduledAt is not empty**.
	ListIDs []int64 `json:"listIds,omitzero"`
	// SegmentIDs maps to "segmentIds": **Mandatory if listIds are not used**.
	SegmentIDs []int64 `json:"segmentIds,omitzero"`
}

// EmailSender defines the shared request payload: Sender details including id or email and name (optional).
type EmailSender struct {
	// Email maps to "email": Sender email.
	Email string `json:"email,omitzero"`
	// ID maps to "id": Select the sender for the campaign on the basis of sender id.
	ID *int64 `json:"id,omitzero"`
	// Name maps to "name": Sender Name.
	Name string `json:"name,omitzero"`
}

// EmailCampaignCreateParams defines the request payload: Create an email campaign.
type EmailCampaignCreateParams struct {
	// ABTesting maps to "abTesting": Status of A/B Test.
	ABTesting *bool `json:"abTesting,omitzero"`
	// AttachmentURL maps to "attachmentUrl": Absolute url of the attachment (no local file).
	AttachmentURL string `json:"attachmentUrl,omitzero"`
	// EmailExpirationDate maps to "emailExpirationDate": To reduce your carbon footprint, set an expiration date for your email.
	EmailExpirationDate *EmailCampaignCreateParamsEmailExpirationDate `json:"emailExpirationDate,omitzero"`
	// Footer maps to "footer": Footer of the email campaign.
	Footer string `json:"footer,omitzero"`
	// Header maps to "header": Header of the email campaign.
	Header string `json:"header,omitzero"`
	// HTMLContent maps to "htmlContent": **Mandatory if htmlUrl and templateId are empty.** Body of the message (HTML).
	HTMLContent string `json:"htmlContent,omitzero"`
	// HTMLURL maps to "htmlUrl": **Mandatory if htmlContent and templateId are empty.** URL to the message (HTML).
	HTMLURL string `json:"htmlUrl,omitzero"`
	// IncreaseRate maps to "increaseRate": **Mandatory if ipWarmupEnable is set to true**.
	IncreaseRate *int64 `json:"increaseRate,omitzero"`
	// InitialQuota maps to "initialQuota": **Mandatory if ipWarmupEnable is set to true**.
	InitialQuota *int64 `json:"initialQuota,omitzero"`
	// InlineImageActivation maps to "inlineImageActivation": Use true to embedded the images in your email.
	InlineImageActivation *bool `json:"inlineImageActivation,omitzero"`
	// IPWarmupEnable maps to "ipWarmupEnable": **Available for dedicated ip clients**.
	IPWarmupEnable *bool `json:"ipWarmupEnable,omitzero"`
	// MirrorActive maps to "mirrorActive": Use true to enable the mirror link.
	MirrorActive *bool `json:"mirrorActive,omitzero"`
	// Name maps to "name": Name of the campaign.
	Name string `json:"name"`
	// Params maps to "params": Pass the set of attributes to customize the type classic campaign.
	Params map[string]any `json:"params,omitzero"`
	// PreviewText maps to "previewText": Preview text or preheader of the email campaign.
	PreviewText string `json:"previewText,omitzero"`
	// Recipients maps to "recipients": Segment ids and List ids to include/exclude from campaign.
	Recipients *EmailCampaignCreateParamsRecipients `json:"recipients,omitzero"`
	// ReplyTo maps to "replyTo": Email on which the campaign recipients will be able to reply to.
	ReplyTo string `json:"replyTo,omitzero"`
	// ScheduledAt maps to "scheduledAt": Sending UTC date-time (YYYY-MM-DDTHH:mm:ss.SSSZ).
	ScheduledAt string `json:"scheduledAt,omitzero"`
	// SendAtBestTime maps to "sendAtBestTime": Set this to true if you want to send your campaign at best time.
	SendAtBestTime *bool `json:"sendAtBestTime,omitzero"`
	// Sender maps to "sender": Sender details including id or email and name (optional).
	Sender EmailSender `json:"sender"`
	// SplitRule maps to "splitRule": Add the size of your test groups.
	SplitRule *int64 `json:"splitRule,omitzero"`
	// Subject maps to "subject": Subject of the campaign.
	Subject string `json:"subject,omitzero"`
	// SubjectA maps to "subjectA": Subject A of the campaign.
	SubjectA string `json:"subjectA,omitzero"`
	// SubjectB maps to "subjectB": Subject B of the campaign.
	SubjectB string `json:"subjectB,omitzero"`
	// Tag maps to "tag": Tag of the campaign.
	Tag string `json:"tag,omitzero"`
	// TemplateID maps to "templateId": **Mandatory if htmlContent and htmlUrl are empty.** Id of the transactional email template with status _active_.
	TemplateID *int64 `json:"templateId,omitzero"`
	// ToField maps to "toField": To personalize the **To** Field.
	ToField string `json:"toField,omitzero"`
	// UnsubscriptionPageID maps to "unsubscriptionPageId": Enter an unsubscription page id.
	UnsubscriptionPageID string `json:"unsubscriptionPageId,omitzero"`
	// UpdateFormID maps to "updateFormId": **Mandatory if templateId is used containing the {{ update_profile }} tag**.
	UpdateFormID string `json:"updateFormId,omitzero"`
	// UTMCampaign maps to "utmCampaign": Customize the utm_campaign value.
	UTMCampaign string `json:"utmCampaign,omitzero"`
	// UTMContent maps to "utmContent": Customize the utm_content value.
	UTMContent string `json:"utmContent,omitzero"`
	// UTMID maps to "utmId": Customize the utm_id value.
	UTMID string `json:"utmId,omitzero"`
	// UTMMedium maps to "utmMedium": Customize the utm_medium value.
	UTMMedium string `json:"utmMedium,omitzero"`
	// UTMSource maps to "utmSource": Customize the utm_source value.
	UTMSource string `json:"utmSource,omitzero"`
	// UTMTerm maps to "utmTerm": Customize the utm_term value.
	UTMTerm string `json:"utmTerm,omitzero"`
	// WinnerCriteria maps to "winnerCriteria": Choose the metrics that will determinate the winning version.
	WinnerCriteria string `json:"winnerCriteria,omitzero"`
	// WinnerDelay maps to "winnerDelay": Choose the duration of the test in hours.
	WinnerDelay *int64 `json:"winnerDelay,omitzero"`
}

// UploadCampaignImageParams defines the request payload: Upload an image to your account's image gallery.
type UploadCampaignImageParams struct {
	// ImageURL maps to "imageUrl": The absolute url of the image (**no local file**).
	ImageURL string `json:"imageUrl"`
	// Name maps to "name": Name shown in your Brevo image gallery.
	Name string `json:"name,omitzero"`
}

// UploadCampaignImageResult defines the API response data: Upload an image to your account's image gallery.
type UploadCampaignImageResult struct {
	// URL maps to "url": URL of the image uploaded.
	URL string `json:"url,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasUploadCampaignImageResult prevents recursion during JSON marshaling and unmarshaling.
type aliasUploadCampaignImageResult UploadCampaignImageResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *UploadCampaignImageResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasUploadCampaignImageResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = UploadCampaignImageResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v UploadCampaignImageResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasUploadCampaignImageResult(v), v.Extra)
}

// EmailCampaignUpdateParamsEmailExpirationDate defines the request payload: To reduce your carbon footprint, set an expiration date for your email.
type EmailCampaignUpdateParamsEmailExpirationDate struct {
	// Duration maps to "duration": Duration of the email expiry.
	Duration *int64 `json:"duration,omitzero"`
	// Unit maps to "unit": unit of the duration.
	Unit string `json:"unit,omitzero"`
}

// EmailCampaignUpdateParamsRecipients defines the request payload: Segment ids and List ids to include/exclude from campaign.
type EmailCampaignUpdateParamsRecipients struct {
	// ExclusionListIDs maps to "exclusionListIds": List ids which have to be excluded from a campaign.
	ExclusionListIDs []int64 `json:"exclusionListIds,omitzero"`
	// ExclusionSegmentIDs maps to "exclusionSegmentIds": Segment ids which have to be excluded from a campaign.
	ExclusionSegmentIDs []int64 `json:"exclusionSegmentIds,omitzero"`
	// ListIDs maps to "listIds": Lists Ids to send the campaign to.
	ListIDs []int64 `json:"listIds,omitzero"`
	// SegmentIDs maps to "segmentIds": **Mandatory if listIds are not used.
	SegmentIDs []int64 `json:"segmentIds,omitzero"`
}

// EmailCampaignUpdateParams defines the request payload: Update an email campaign.
type EmailCampaignUpdateParams struct {
	// ABTesting maps to "abTesting": Status of A/B Test.
	ABTesting *bool `json:"abTesting,omitzero"`
	// AttachmentURL maps to "attachmentUrl": Absolute url of the attachment (no local file).
	AttachmentURL string `json:"attachmentUrl,omitzero"`
	// EmailExpirationDate maps to "emailExpirationDate": To reduce your carbon footprint, set an expiration date for your email.
	EmailExpirationDate *EmailCampaignUpdateParamsEmailExpirationDate `json:"emailExpirationDate,omitzero"`
	// Footer maps to "footer": Footer of the email campaign.
	Footer string `json:"footer,omitzero"`
	// Header maps to "header": Header of the email campaign.
	Header string `json:"header,omitzero"`
	// HTMLContent maps to "htmlContent": Body of the message (HTML version).
	HTMLContent string `json:"htmlContent,omitzero"`
	// HTMLURL maps to "htmlUrl": Url which contents the body of the email message.
	HTMLURL string `json:"htmlUrl,omitzero"`
	// IncreaseRate maps to "increaseRate": Set a percentage increase rate for warming up your ip.
	IncreaseRate *int64 `json:"increaseRate,omitzero"`
	// InitialQuota maps to "initialQuota": Set an initial quota greater than 1 for warming up your ip.
	InitialQuota *int64 `json:"initialQuota,omitzero"`
	// InlineImageActivation maps to "inlineImageActivation": Status of inline image.
	InlineImageActivation *bool `json:"inlineImageActivation,omitzero"`
	// IPWarmupEnable maps to "ipWarmupEnable": **Available for dedicated ip clients**.
	IPWarmupEnable *bool `json:"ipWarmupEnable,omitzero"`
	// MirrorActive maps to "mirrorActive": Status of mirror links in campaign.
	MirrorActive *bool `json:"mirrorActive,omitzero"`
	// Name maps to "name": Name of the campaign.
	Name string `json:"name,omitzero"`
	// Params maps to "params": Pass the set of attributes to customize the type classic campaign.
	Params map[string]any `json:"params,omitzero"`
	// PreviewText maps to "previewText": Preview text or preheader of the email campaign.
	PreviewText string `json:"previewText,omitzero"`
	// Recipients maps to "recipients": Segment ids and List ids to include/exclude from campaign.
	Recipients *EmailCampaignUpdateParamsRecipients `json:"recipients,omitzero"`
	// Recurring maps to "recurring": Recurring holds the "recurring" field value.
	Recurring *bool `json:"recurring,omitzero"`
	// ReplyTo maps to "replyTo": Email on which campaign recipients will be able to reply to.
	ReplyTo string `json:"replyTo,omitzero"`
	// ScheduledAt maps to "scheduledAt": UTC date-time on which the campaign has to run (YYYY-MM-DDTHH:mm:ss.SSSZ).
	ScheduledAt string `json:"scheduledAt,omitzero"`
	// SendAtBestTime maps to "sendAtBestTime": Set this to true if you want to send your campaign at best time.
	SendAtBestTime *bool `json:"sendAtBestTime,omitzero"`
	// Sender maps to "sender": Sender details including id or email and name (optional).
	Sender *EmailSender `json:"sender,omitzero"`
	// SplitRule maps to "splitRule": Add the size of your test groups.
	SplitRule *int64 `json:"splitRule,omitzero"`
	// Subject maps to "subject": Subject of the campaign.
	Subject string `json:"subject,omitzero"`
	// SubjectA maps to "subjectA": Subject A of the campaign.
	SubjectA string `json:"subjectA,omitzero"`
	// SubjectB maps to "subjectB": Subject B of the campaign.
	SubjectB string `json:"subjectB,omitzero"`
	// Tag maps to "tag": Tag of the campaign.
	Tag string `json:"tag,omitzero"`
	// ToField maps to "toField": To personalize the **To** Field.
	ToField string `json:"toField,omitzero"`
	// UnsubscriptionPageID maps to "unsubscriptionPageId": Enter an unsubscription page id.
	UnsubscriptionPageID string `json:"unsubscriptionPageId,omitzero"`
	// UpdateFormID maps to "updateFormId": **Mandatory if templateId is used containing the {{ update_profile }} tag**.
	UpdateFormID string `json:"updateFormId,omitzero"`
	// UTMCampaign maps to "utmCampaign": Customize the utm_campaign value.
	UTMCampaign string `json:"utmCampaign,omitzero"`
	// UTMContent maps to "utmContent": Customize the utm_content value.
	UTMContent string `json:"utmContent,omitzero"`
	// UTMID maps to "utmId": Customize the utm_id value.
	UTMID string `json:"utmId,omitzero"`
	// UTMMedium maps to "utmMedium": Customize the utm_medium value.
	UTMMedium string `json:"utmMedium,omitzero"`
	// UTMSource maps to "utmSource": Customize the utm_source value.
	UTMSource string `json:"utmSource,omitzero"`
	// UTMTerm maps to "utmTerm": Customize the utm_term value.
	UTMTerm string `json:"utmTerm,omitzero"`
	// WinnerCriteria maps to "winnerCriteria": Choose the metrics that will determinate the winning version.
	WinnerCriteria string `json:"winnerCriteria,omitzero"`
	// WinnerDelay maps to "winnerDelay": Choose the duration of the test in hours.
	WinnerDelay *int64 `json:"winnerDelay,omitzero"`
}

// ABTestVersionClickItem holds structured API response data with 3 typed fields.
type ABTestVersionClickItem struct {
	// ClickRate maps to "clickRate": Percentage of clicks of link with respect to total clicks.
	ClickRate string `json:"clickRate"`
	// ClicksCount maps to "clicksCount": Number of times a link is clicked.
	ClicksCount int64 `json:"clicksCount"`
	// Link maps to "link": URL of the link.
	Link string `json:"link"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasABTestVersionClickItem prevents recursion during JSON marshaling and unmarshaling.
type aliasABTestVersionClickItem ABTestVersionClickItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *ABTestVersionClickItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasABTestVersionClickItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = ABTestVersionClickItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v ABTestVersionClickItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasABTestVersionClickItem(v), v.Extra)
}

// EmailCampaignGetABTestResultClickedLinks holds structured API response data with 2 typed fields.
type EmailCampaignGetABTestResultClickedLinks struct {
	// VersionA maps to "Version A": Information on clicked links for a particular version.
	VersionA []ABTestVersionClickItem `json:"Version A"`
	// VersionB maps to "Version B": Information on clicked links for a particular version.
	VersionB []ABTestVersionClickItem `json:"Version B"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasEmailCampaignGetABTestResultClickedLinks prevents recursion during JSON marshaling and unmarshaling.
type aliasEmailCampaignGetABTestResultClickedLinks EmailCampaignGetABTestResultClickedLinks

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *EmailCampaignGetABTestResultClickedLinks) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasEmailCampaignGetABTestResultClickedLinks
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = EmailCampaignGetABTestResultClickedLinks(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v EmailCampaignGetABTestResultClickedLinks) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasEmailCampaignGetABTestResultClickedLinks(v), v.Extra)
}

// ABTestVersionStats defines the API response data: Percentage of a particular event for both versions.
type ABTestVersionStats struct {
	// VersionA maps to "Version A": percentage of an event for version A.
	VersionA string `json:"Version A"`
	// VersionB maps to "Version B": percentage of an event for version B.
	VersionB string `json:"Version B"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasABTestVersionStats prevents recursion during JSON marshaling and unmarshaling.
type aliasABTestVersionStats ABTestVersionStats

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *ABTestVersionStats) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasABTestVersionStats
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = ABTestVersionStats(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v ABTestVersionStats) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasABTestVersionStats(v), v.Extra)
}

// EmailCampaignGetABTestResultStatistics holds structured API response data with 6 typed fields.
type EmailCampaignGetABTestResultStatistics struct {
	// Clicks maps to "clicks": Percentage of a particular event for both versions.
	Clicks ABTestVersionStats `json:"clicks"`
	// Complaints maps to "complaints": Percentage of a particular event for both versions.
	Complaints ABTestVersionStats `json:"complaints"`
	// HardBounces maps to "hardBounces": Percentage of a particular event for both versions.
	HardBounces ABTestVersionStats `json:"hardBounces"`
	// Openers maps to "openers": Percentage of a particular event for both versions.
	Openers ABTestVersionStats `json:"openers"`
	// SoftBounces maps to "softBounces": Percentage of a particular event for both versions.
	SoftBounces ABTestVersionStats `json:"softBounces"`
	// Unsubscribed maps to "unsubscribed": Percentage of a particular event for both versions.
	Unsubscribed ABTestVersionStats `json:"unsubscribed"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasEmailCampaignGetABTestResultStatistics prevents recursion during JSON marshaling and unmarshaling.
type aliasEmailCampaignGetABTestResultStatistics EmailCampaignGetABTestResultStatistics

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *EmailCampaignGetABTestResultStatistics) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasEmailCampaignGetABTestResultStatistics
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = EmailCampaignGetABTestResultStatistics(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v EmailCampaignGetABTestResultStatistics) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasEmailCampaignGetABTestResultStatistics(v), v.Extra)
}

// EmailCampaignGetABTestResult defines the API response data: Get an A/B test email campaign results.
type EmailCampaignGetABTestResult struct {
	// ClickRate maps to "clickRate": Click rate for current winning version.
	ClickRate string `json:"clickRate,omitzero"`
	// ClickedLinks holds the "clickedLinks" field value.
	ClickedLinks *EmailCampaignGetABTestResultClickedLinks `json:"clickedLinks,omitzero"`
	// OpenRate maps to "openRate": Open rate for current winning version.
	OpenRate string `json:"openRate,omitzero"`
	// Statistics holds the "statistics" field value.
	Statistics *EmailCampaignGetABTestResultStatistics `json:"statistics,omitzero"`
	// WinningCriteria maps to "winningCriteria": Criteria chosen for winning version (Open/Click)
	WinningCriteria string `json:"winningCriteria,omitzero"`
	// WinningSubjectLine maps to "winningSubjectLine": Subject Line of current winning version.
	WinningSubjectLine string `json:"winningSubjectLine,omitzero"`
	// WinningVersion maps to "winningVersion": Winning Campaign Info.
	WinningVersion string `json:"winningVersion,omitzero"`
	// WinningVersionRate maps to "winningVersionRate": Open/Click rate for the winner version.
	WinningVersionRate string `json:"winningVersionRate,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasEmailCampaignGetABTestResult prevents recursion during JSON marshaling and unmarshaling.
type aliasEmailCampaignGetABTestResult EmailCampaignGetABTestResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *EmailCampaignGetABTestResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasEmailCampaignGetABTestResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = EmailCampaignGetABTestResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v EmailCampaignGetABTestResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasEmailCampaignGetABTestResult(v), v.Extra)
}

// EmailCampaignExportRecipientsParams defines the request payload: Export the recipients of an email campaign.
type EmailCampaignExportRecipientsParams struct {
	// NotifyURL maps to "notifyURL": Webhook called once the export process is finished.
	NotifyURL string `json:"notifyURL,omitzero"`
	// RecipientsType maps to "recipientsType": Type of recipients to export for a campaign.
	RecipientsType string `json:"recipientsType"`
}

// SendReportParamsEmail defines the request payload: Custom attributes for the report email.
type SendReportParamsEmail struct {
	// Body maps to "body": Custom text message to be presented in the report email.
	Body string `json:"body"`
	// To maps to "to": Email addresses of the recipients.
	To []string `json:"to"`
}

// SendReportParams defines the request payload: Send the report of a campaign.
type SendReportParams struct {
	// Email maps to "email": Custom attributes for the report email.
	Email SendReportParamsEmail `json:"email"`
	// Language maps to "language": Language of email content for campaign report sending.
	Language string `json:"language,omitzero"`
}

// SendTestEmailParams defines the request payload: Send an email campaign to your test list.
type SendTestEmailParams struct {
	// EmailTo maps to "emailTo": List of the email addresses of the recipients whom you wish to send the test mail.
	EmailTo []string `json:"emailTo,omitzero"`
}

// EmailCampaignGetSharedURLResult defines the API response data: Get a shared template url.
type EmailCampaignGetSharedURLResult struct {
	// SharedURL maps to "sharedUrl": A unique URL for the email campaign or transactional template.
	SharedURL string `json:"sharedUrl"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasEmailCampaignGetSharedURLResult prevents recursion during JSON marshaling and unmarshaling.
type aliasEmailCampaignGetSharedURLResult EmailCampaignGetSharedURLResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *EmailCampaignGetSharedURLResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasEmailCampaignGetSharedURLResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = EmailCampaignGetSharedURLResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v EmailCampaignGetSharedURLResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasEmailCampaignGetSharedURLResult(v), v.Extra)
}

// UpdateCampaignStatusParams defines the request payload: Status of the campaign.
type UpdateCampaignStatusParams struct {
	// Status maps to "status": Note:- **replicateTemplate** status will be available **only for template type campaigns.**.
	Status string `json:"status,omitzero"`
}

// SMSCampaignListResultCampaignItemRecipients holds structured API response data with 4 typed fields.
type SMSCampaignListResultCampaignItemRecipients struct {
	// ExcludedSegments maps to "excludedSegments": Segment IDs excluded from the campaign.
	ExcludedSegments []int64 `json:"excludedSegments,omitzero"`
	// ExclusionLists holds the "exclusionLists" field value.
	ExclusionLists []int64 `json:"exclusionLists"`
	// Lists holds the "lists" field value.
	Lists []int64 `json:"lists"`
	// Segments maps to "segments": Segment IDs included in the campaign.
	Segments []int64 `json:"segments,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasSMSCampaignListResultCampaignItemRecipients prevents recursion during JSON marshaling and unmarshaling.
type aliasSMSCampaignListResultCampaignItemRecipients SMSCampaignListResultCampaignItemRecipients

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *SMSCampaignListResultCampaignItemRecipients) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasSMSCampaignListResultCampaignItemRecipients
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = SMSCampaignListResultCampaignItemRecipients(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v SMSCampaignListResultCampaignItemRecipients) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasSMSCampaignListResultCampaignItemRecipients(v), v.Extra)
}

// SMSCampaignListResultCampaignItemStatistics holds structured API response data with 7 typed fields.
type SMSCampaignListResultCampaignItemStatistics struct {
	// Answered maps to "answered": Number of replies to the SMS.
	Answered int64 `json:"answered"`
	// Delivered maps to "delivered": Number of delivered SMS.
	Delivered int64 `json:"delivered"`
	// HardBounces maps to "hardBounces": Number of hardbounced SMS.
	HardBounces int64 `json:"hardBounces"`
	// Processing maps to "processing": Number of processing SMS.
	Processing int64 `json:"processing"`
	// Sent maps to "sent": Number of sent SMS.
	Sent int64 `json:"sent"`
	// SoftBounces maps to "softBounces": Number of softbounced SMS.
	SoftBounces int64 `json:"softBounces"`
	// Unsubscriptions maps to "unsubscriptions": Number of unsubscription SMS.
	Unsubscriptions int64 `json:"unsubscriptions"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasSMSCampaignListResultCampaignItemStatistics prevents recursion during JSON marshaling and unmarshaling.
type aliasSMSCampaignListResultCampaignItemStatistics SMSCampaignListResultCampaignItemStatistics

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *SMSCampaignListResultCampaignItemStatistics) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasSMSCampaignListResultCampaignItemStatistics
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = SMSCampaignListResultCampaignItemStatistics(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v SMSCampaignListResultCampaignItemStatistics) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasSMSCampaignListResultCampaignItemStatistics(v), v.Extra)
}

// SMSCampaignListResultCampaignItem holds structured API response data with 13 typed fields.
type SMSCampaignListResultCampaignItem struct {
	// Content maps to "content": Content of the SMS Campaign.
	Content string `json:"content"`
	// CreatedAt maps to "createdAt": Creation UTC date-time of the SMS campaign (YYYY-MM-DDTHH:mm:ss.SSSZ)
	CreatedAt string `json:"createdAt"`
	// ID maps to "id": ID of the SMS Campaign.
	ID int64 `json:"id"`
	// ModifiedAt maps to "modifiedAt": UTC date-time of last modification of the SMS campaign (YYYY-MM-DDTHH:mm:ss.SSSZ)
	ModifiedAt string `json:"modifiedAt"`
	// Name maps to "name": Name of the SMS Campaign.
	Name string `json:"name"`
	// OrganisationPrefix maps to "organisationPrefix": A recognizable prefix added as the Brand Name before the message content.
	OrganisationPrefix string `json:"organisationPrefix,omitzero"`
	// ScheduledAt maps to "scheduledAt": UTC date-time on which SMS campaign is scheduled.
	ScheduledAt string `json:"scheduledAt,omitzero"`
	// Sender maps to "sender": Sender of the SMS Campaign.
	Sender string `json:"sender"`
	// SentDate maps to "sentDate": UTC date-time on which the SMS campaign was sent (YYYY-MM-DDTHH:mm:ss.SSSZ).
	SentDate string `json:"sentDate,omitzero"`
	// Status maps to "status": Status of the SMS Campaign.
	Status string `json:"status"`
	// UnsubscribeInstruction maps to "unsubscribeInstruction": Instructions to unsubscribe from future communications.
	UnsubscribeInstruction string `json:"unsubscribeInstruction,omitzero"`
	// Recipients holds the "recipients" field value.
	Recipients SMSCampaignListResultCampaignItemRecipients `json:"recipients"`
	// Statistics holds the "statistics" field value.
	Statistics SMSCampaignListResultCampaignItemStatistics `json:"statistics"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasSMSCampaignListResultCampaignItem prevents recursion during JSON marshaling and unmarshaling.
type aliasSMSCampaignListResultCampaignItem SMSCampaignListResultCampaignItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *SMSCampaignListResultCampaignItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasSMSCampaignListResultCampaignItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = SMSCampaignListResultCampaignItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v SMSCampaignListResultCampaignItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasSMSCampaignListResultCampaignItem(v), v.Extra)
}

// SMSCampaignListResult defines the API response data: Returns the information for all your created SMS campaigns.
type SMSCampaignListResult struct {
	// Campaigns holds the "campaigns" field value.
	Campaigns []SMSCampaignListResultCampaignItem `json:"campaigns,omitzero"`
	// Count maps to "count": Number of SMS campaigns retrieved.
	Count int64 `json:"count,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasSMSCampaignListResult prevents recursion during JSON marshaling and unmarshaling.
type aliasSMSCampaignListResult SMSCampaignListResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *SMSCampaignListResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasSMSCampaignListResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = SMSCampaignListResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v SMSCampaignListResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasSMSCampaignListResult(v), v.Extra)
}

// SMSCampaignCreateParamsRecipients holds structured request payload with 2 typed fields.
type SMSCampaignCreateParamsRecipients struct {
	// ExclusionListIDs maps to "exclusionListIds": List ids which have to be excluded from a campaign.
	ExclusionListIDs []int64 `json:"exclusionListIds,omitzero"`
	// ListIDs maps to "listIds": Lists Ids to send the campaign to.
	ListIDs []int64 `json:"listIds"`
}

// SMSCampaignCreateParams defines the request payload: Creates an SMS campaign.
type SMSCampaignCreateParams struct {
	// Content maps to "content": Content of the message.
	Content string `json:"content"`
	// Name maps to "name": Name of the campaign.
	Name string `json:"name"`
	// OrganisationPrefix maps to "organisationPrefix": A recognizable prefix will ensure your audience knows who you are.
	OrganisationPrefix string `json:"organisationPrefix,omitzero"`
	// Recipients holds the "recipients" field value.
	Recipients *SMSCampaignCreateParamsRecipients `json:"recipients,omitzero"`
	// ScheduledAt maps to "scheduledAt": UTC date-time on which the campaign has to run (YYYY-MM-DDTHH:mm:ss.SSSZ).
	ScheduledAt string `json:"scheduledAt,omitzero"`
	// Sender maps to "sender": Name of the sender.
	Sender string `json:"sender"`
	// UnicodeEnabled maps to "unicodeEnabled": Format of the message.
	UnicodeEnabled *bool `json:"unicodeEnabled,omitzero"`
	// UnsubscribeInstruction maps to "unsubscribeInstruction": Instructions to unsubscribe from future communications.
	UnsubscribeInstruction string `json:"unsubscribeInstruction,omitzero"`
}

// SMSCampaignGetResultExclusionListItem holds structured API response data with 2 typed fields.
type SMSCampaignGetResultExclusionListItem struct {
	// ID maps to "id": ID of the exclusion list.
	ID int64 `json:"id,omitzero"`
	// Name maps to "name": Name of the exclusion list.
	Name string `json:"name,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasSMSCampaignGetResultExclusionListItem prevents recursion during JSON marshaling and unmarshaling.
type aliasSMSCampaignGetResultExclusionListItem SMSCampaignGetResultExclusionListItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *SMSCampaignGetResultExclusionListItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasSMSCampaignGetResultExclusionListItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = SMSCampaignGetResultExclusionListItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v SMSCampaignGetResultExclusionListItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasSMSCampaignGetResultExclusionListItem(v), v.Extra)
}

// SMSCampaignGetResultRecipients defines the API response data: Recipients of the SMS campaign.
type SMSCampaignGetResultRecipients struct {
	// ExclusionLists holds the "exclusionLists" field value.
	ExclusionLists []SMSCampaignGetResultExclusionListItem `json:"exclusionLists,omitzero"`
	// Lists holds the "lists" field value.
	Lists []SMSCampaignGetResultExclusionListItem `json:"lists,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasSMSCampaignGetResultRecipients prevents recursion during JSON marshaling and unmarshaling.
type aliasSMSCampaignGetResultRecipients SMSCampaignGetResultRecipients

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *SMSCampaignGetResultRecipients) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasSMSCampaignGetResultRecipients
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = SMSCampaignGetResultRecipients(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v SMSCampaignGetResultRecipients) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasSMSCampaignGetResultRecipients(v), v.Extra)
}

// SMSCampaignGetResult defines the API response data: Get an SMS campaign.
type SMSCampaignGetResult struct {
	// Content maps to "content": Content of the SMS Campaign.
	Content string `json:"content"`
	// CreatedAt maps to "createdAt": Creation UTC date-time of the SMS campaign (YYYY-MM-DDTHH:mm:ss.SSSZ)
	CreatedAt string `json:"createdAt"`
	// ID maps to "id": ID of the SMS Campaign.
	ID int64 `json:"id"`
	// ModifiedAt maps to "modifiedAt": UTC date-time of last modification of the SMS campaign (YYYY-MM-DDTHH:mm:ss.SSSZ)
	ModifiedAt string `json:"modifiedAt"`
	// Name maps to "name": Name of the SMS Campaign.
	Name string `json:"name"`
	// OrganisationPrefix maps to "organisationPrefix": A recognizable prefix added as the Brand Name before the message content.
	OrganisationPrefix string `json:"organisationPrefix,omitzero"`
	// ScheduledAt maps to "scheduledAt": UTC date-time on which SMS campaign is scheduled.
	ScheduledAt string `json:"scheduledAt,omitzero"`
	// Sender maps to "sender": Sender of the SMS Campaign.
	Sender string `json:"sender"`
	// SentDate maps to "sentDate": UTC date-time on which the SMS campaign was sent (YYYY-MM-DDTHH:mm:ss.SSSZ).
	SentDate string `json:"sentDate,omitzero"`
	// Status maps to "status": Status of the SMS Campaign.
	Status string `json:"status"`
	// UnsubscribeInstruction maps to "unsubscribeInstruction": Instructions to unsubscribe from future communications.
	UnsubscribeInstruction string `json:"unsubscribeInstruction,omitzero"`
	// Recipients maps to "recipients": Recipients of the SMS campaign.
	Recipients SMSCampaignGetResultRecipients `json:"recipients"`
	// Statistics holds the "statistics" field value.
	Statistics SMSCampaignListResultCampaignItemStatistics `json:"statistics"`
	// Tags maps to "tags": Tags (labels) associated with the SMS campaign.
	Tags []string `json:"tags,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasSMSCampaignGetResult prevents recursion during JSON marshaling and unmarshaling.
type aliasSMSCampaignGetResult SMSCampaignGetResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *SMSCampaignGetResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasSMSCampaignGetResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = SMSCampaignGetResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v SMSCampaignGetResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasSMSCampaignGetResult(v), v.Extra)
}

// SMSCampaignUpdateParamsRecipients holds structured request payload with 2 typed fields.
type SMSCampaignUpdateParamsRecipients struct {
	// ExclusionListIDs maps to "exclusionListIds": List ids which have to be excluded from a campaign.
	ExclusionListIDs []int64 `json:"exclusionListIds,omitzero"`
	// ListIDs maps to "listIds": Lists Ids to send the campaign to.
	ListIDs []int64 `json:"listIds"`
}

// SMSCampaignUpdateParams defines the request payload: Update an SMS campaign.
type SMSCampaignUpdateParams struct {
	// Content maps to "content": Content of the message.
	Content string `json:"content,omitzero"`
	// Name maps to "name": Name of the campaign.
	Name string `json:"name,omitzero"`
	// OrganisationPrefix maps to "organisationPrefix": A recognizable prefix will ensure your audience knows who you are.
	OrganisationPrefix string `json:"organisationPrefix,omitzero"`
	// Recipients holds the "recipients" field value.
	Recipients *SMSCampaignUpdateParamsRecipients `json:"recipients,omitzero"`
	// ScheduledAt maps to "scheduledAt": UTC date-time on which the campaign has to run (YYYY-MM-DDTHH:mm:ss.SSSZ).
	ScheduledAt string `json:"scheduledAt,omitzero"`
	// Sender maps to "sender": Name of the sender.
	Sender string `json:"sender,omitzero"`
	// UnicodeEnabled maps to "unicodeEnabled": Format of the message.
	UnicodeEnabled *bool `json:"unicodeEnabled,omitzero"`
	// UnsubscribeInstruction maps to "unsubscribeInstruction": Instructions to unsubscribe from future communications.
	UnsubscribeInstruction string `json:"unsubscribeInstruction,omitzero"`
}

// SMSCampaignExportRecipientsParams defines the request payload: Export an SMS campaign's recipients.
type SMSCampaignExportRecipientsParams struct {
	// NotifyURL maps to "notifyURL": URL that will be called once the export process is finished.
	NotifyURL string `json:"notifyURL,omitzero"`
	// RecipientsType maps to "recipientsType": Filter the recipients based on how they interacted with the campaign.
	RecipientsType string `json:"recipientsType"`
}

// SMSCampaignSendTestParams defines the request payload: Send a test SMS campaign.
type SMSCampaignSendTestParams struct {
	// PhoneNumber maps to "phoneNumber": Mobile number of the recipient with the country code.
	PhoneNumber string `json:"phoneNumber,omitzero"`
}

// WhatsAppCampStats defines the API response data: Schema for WhatsappCampStats.
type WhatsAppCampStats struct {
	// Delivered holds the "delivered" field value.
	Delivered int64 `json:"delivered"`
	// NotSent holds the "notSent" field value.
	NotSent int64 `json:"notSent"`
	// Read holds the "read" field value.
	Read int64 `json:"read"`
	// Sent holds the "sent" field value.
	Sent int64 `json:"sent"`
	// Unsubscribe holds the "unsubscribe" field value.
	Unsubscribe int64 `json:"unsubscribe"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasWhatsAppCampStats prevents recursion during JSON marshaling and unmarshaling.
type aliasWhatsAppCampStats WhatsAppCampStats

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *WhatsAppCampStats) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasWhatsAppCampStats
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = WhatsAppCampStats(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v WhatsAppCampStats) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasWhatsAppCampStats(v), v.Extra)
}

// WhatsAppCampaignListResultCampaignItem holds structured API response data with 11 typed fields.
type WhatsAppCampaignListResultCampaignItem struct {
	// CampaignName maps to "campaignName": Name of the WhatsApp Campaign.
	CampaignName string `json:"campaignName"`
	// CampaignStatus maps to "campaignStatus": Status of the Whatsapp Campaign.
	CampaignStatus string `json:"campaignStatus"`
	// CreatedAt maps to "createdAt": Creation UTC date-time of the WhatsApp campaign (YYYY-MM-DDTHH:mm:ss.SSSZ)
	CreatedAt string `json:"createdAt"`
	// ErrorReason maps to "errorReason": Error Reason associated with the WhatsApp campaign sending.
	ErrorReason string `json:"errorReason,omitzero"`
	// ID maps to "id": ID of the WhatsApp Campaign.
	ID int64 `json:"id"`
	// InvalidatedContacts maps to "invalidatedContacts": Count of invalidated contacts.
	InvalidatedContacts int64 `json:"invalidatedContacts,omitzero"`
	// ModifiedAt maps to "modifiedAt": UTC date-time of last modification of the WhatsApp campaign (YYYY-MM-DDTHH:mm:ss.SSSZ)
	ModifiedAt string `json:"modifiedAt"`
	// ReadPercentage maps to "readPercentage": Read percentage of the the whatsapp campaign created.
	ReadPercentage Decimal `json:"readPercentage,omitzero"`
	// ScheduledAt maps to "scheduledAt": UTC date-time on which WhatsApp campaign is scheduled.
	ScheduledAt string `json:"scheduledAt"`
	// Stats holds the "stats" field value.
	Stats *WhatsAppCampStats `json:"stats,omitzero"`
	// TemplateID maps to "templateId": Id of the WhatsApp template.
	TemplateID string `json:"templateId"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasWhatsAppCampaignListResultCampaignItem prevents recursion during JSON marshaling and unmarshaling.
type aliasWhatsAppCampaignListResultCampaignItem WhatsAppCampaignListResultCampaignItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *WhatsAppCampaignListResultCampaignItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasWhatsAppCampaignListResultCampaignItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = WhatsAppCampaignListResultCampaignItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v WhatsAppCampaignListResultCampaignItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasWhatsAppCampaignListResultCampaignItem(v), v.Extra)
}

// WhatsAppCampaignListResult defines the API response data: Return all your created WhatsApp campaigns.
type WhatsAppCampaignListResult struct {
	// Campaigns holds the "campaigns" field value.
	Campaigns []WhatsAppCampaignListResultCampaignItem `json:"campaigns,omitzero"`
	// Count maps to "count": Number of WhatsApp campaigns retrieved.
	Count int64 `json:"count,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasWhatsAppCampaignListResult prevents recursion during JSON marshaling and unmarshaling.
type aliasWhatsAppCampaignListResult WhatsAppCampaignListResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *WhatsAppCampaignListResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasWhatsAppCampaignListResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = WhatsAppCampaignListResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v WhatsAppCampaignListResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasWhatsAppCampaignListResult(v), v.Extra)
}

// WhatsAppCampaignCreateParamsRecipients defines the request payload: Segment ids and List ids to include/exclude from campaign.
type WhatsAppCampaignCreateParamsRecipients struct {
	// ExcludedListIDs maps to "excludedListIds": List ids to exclude from the campaign.
	ExcludedListIDs []int64 `json:"excludedListIds,omitzero"`
	// ListIDs maps to "listIds": **Mandatory if scheduledAt is not empty**.
	ListIDs []int64 `json:"listIds,omitzero"`
	// Segments maps to "segments": **Mandatory if listIds are not used**.
	Segments []int64 `json:"segments,omitzero"`
}

// WhatsAppCampaignCreateParams defines the request payload: Create and Send a WhatsApp campaign.
type WhatsAppCampaignCreateParams struct {
	// Name maps to "name": Name of the WhatsApp campaign creation.
	Name string `json:"name"`
	// Recipients maps to "recipients": Segment ids and List ids to include/exclude from campaign.
	Recipients WhatsAppCampaignCreateParamsRecipients `json:"recipients"`
	// ScheduledAt maps to "scheduledAt": Sending UTC date-time (YYYY-MM-DDTHH:mm:ss.SSSZ).
	ScheduledAt string `json:"scheduledAt"`
	// TemplateID maps to "templateId": Id of the WhatsApp template in **approved** state.
	TemplateID int64 `json:"templateId"`
}

// WhatsAppCampaignGetConfigResult defines the API response data: Get your WhatsApp API account information.
type WhatsAppCampaignGetConfigResult struct {
	// BusinessStatus maps to "businessStatus": Verification status information of the Business account.
	BusinessStatus string `json:"businessStatus,omitzero"`
	// PhoneNumberNameStatus maps to "phoneNumberNameStatus": Status of the name associated with WhatsApp Phone number.
	PhoneNumberNameStatus string `json:"phoneNumberNameStatus,omitzero"`
	// PhoneNumberQuality maps to "phoneNumberQuality": Quality status of phone number associated with WhatsApp account.
	PhoneNumberQuality string `json:"phoneNumberQuality,omitzero"`
	// SendingLimit maps to "sendingLimit": Sending limit of the WhatsApp account.
	SendingLimit string `json:"sendingLimit,omitzero"`
	// WhatsAppBusinessAccountID maps to "whatsappBusinessAccountId": Id of the WhatsApp business account.
	WhatsAppBusinessAccountID string `json:"whatsappBusinessAccountId,omitzero"`
	// WhatsAppBusinessAccountStatus maps to "whatsappBusinessAccountStatus": Status information related to WhatsApp Api account.
	WhatsAppBusinessAccountStatus string `json:"whatsappBusinessAccountStatus,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasWhatsAppCampaignGetConfigResult prevents recursion during JSON marshaling and unmarshaling.
type aliasWhatsAppCampaignGetConfigResult WhatsAppCampaignGetConfigResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *WhatsAppCampaignGetConfigResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasWhatsAppCampaignGetConfigResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = WhatsAppCampaignGetConfigResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v WhatsAppCampaignGetConfigResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasWhatsAppCampaignGetConfigResult(v), v.Extra)
}

// WhatsAppCampaignCreateTemplateParams defines the request payload: Create a WhatsApp template.
type WhatsAppCampaignCreateTemplateParams struct {
	// BodyText maps to "bodyText": Body of the template.
	BodyText string `json:"bodyText"`
	// Category maps to "category": Category of the template.
	Category string `json:"category"`
	// HeaderText maps to "headerText": Text content of the header in the template.
	HeaderText string `json:"headerText,omitzero"`
	// Language maps to "language": Language of the template.
	Language string `json:"language"`
	// MediaURL maps to "mediaUrl": Absolute url of the media file **(no local file)** for the header.
	MediaURL string `json:"mediaUrl,omitzero"`
	// Name maps to "name": Name of the template.
	Name string `json:"name"`
	// Source maps to "source": source of the template.
	Source string `json:"source,omitzero"`
}

// WhatsAppCampaignListResultTemplateItem holds structured API response data with 9 typed fields.
type WhatsAppCampaignListResultTemplateItem struct {
	// Category maps to "category": category of the template.
	Category string `json:"category"`
	// CreatedAt maps to "createdAt": Creation UTC date-time of the whatsApp template (YYYY-MM-DDTHH:mm:ss.SSSZ)
	CreatedAt string `json:"createdAt"`
	// ErrorReason maps to "errorReason": Error reason in the template creation.
	ErrorReason string `json:"errorReason,omitzero"`
	// ID maps to "id": ID of the whatsApp template.
	ID int64 `json:"id"`
	// Language maps to "language": Language in which template exists.
	Language string `json:"language"`
	// ModifiedAt maps to "modifiedAt": UTC date-time of last modification of the whatsApp template (YYYY-MM-DDTHH:mm:ss.SSSZ)
	ModifiedAt string `json:"modifiedAt"`
	// Name maps to "name": Name of the whatsApp template.
	Name string `json:"name"`
	// Status maps to "status": Status of the whatsApp template.
	Status string `json:"status"`
	// Type maps to "type": Type of the whatsApp template.
	Type string `json:"type"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasWhatsAppCampaignListResultTemplateItem prevents recursion during JSON marshaling and unmarshaling.
type aliasWhatsAppCampaignListResultTemplateItem WhatsAppCampaignListResultTemplateItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *WhatsAppCampaignListResultTemplateItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasWhatsAppCampaignListResultTemplateItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = WhatsAppCampaignListResultTemplateItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v WhatsAppCampaignListResultTemplateItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasWhatsAppCampaignListResultTemplateItem(v), v.Extra)
}

// WhatsAppCampaignListTemplatesResult defines the API response data: Return all your created WhatsApp templates.
type WhatsAppCampaignListTemplatesResult struct {
	// Count maps to "count": Number of whatsApp templates retrieved.
	Count int64 `json:"count,omitzero"`
	// Templates holds the "templates" field value.
	Templates []WhatsAppCampaignListResultTemplateItem `json:"templates,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasWhatsAppCampaignListTemplatesResult prevents recursion during JSON marshaling and unmarshaling.
type aliasWhatsAppCampaignListTemplatesResult WhatsAppCampaignListTemplatesResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *WhatsAppCampaignListTemplatesResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasWhatsAppCampaignListTemplatesResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = WhatsAppCampaignListTemplatesResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v WhatsAppCampaignListTemplatesResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasWhatsAppCampaignListTemplatesResult(v), v.Extra)
}

// WhatsAppCampaignGetResultRecipients defines the API response data: Recipients of the WhatsApp Campaign.
type WhatsAppCampaignGetResultRecipients struct {
	// ExcludedLists maps to "excludedLists": List of excluded list IDs.
	ExcludedLists []int64 `json:"excludedLists,omitzero"`
	// IncludedLists maps to "includedLists": List of included list IDs.
	IncludedLists []int64 `json:"includedLists,omitzero"`
	// Segments maps to "segments": List of segment IDs.
	Segments []int64 `json:"segments,omitzero"`
	// Type maps to "type": Type of recipients (list or segment)
	Type string `json:"type,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasWhatsAppCampaignGetResultRecipients prevents recursion during JSON marshaling and unmarshaling.
type aliasWhatsAppCampaignGetResultRecipients WhatsAppCampaignGetResultRecipients

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *WhatsAppCampaignGetResultRecipients) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasWhatsAppCampaignGetResultRecipients
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = WhatsAppCampaignGetResultRecipients(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v WhatsAppCampaignGetResultRecipients) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasWhatsAppCampaignGetResultRecipients(v), v.Extra)
}

// VariablesItems defines the API response data: Schema for variablesItems.
type VariablesItems struct {
	// Datatype holds the "datatype" field value.
	Datatype string `json:"datatype,omitzero"`
	// Default holds the "default" field value.
	Default string `json:"default,omitzero"`
	// Name holds the "name" field value.
	Name string `json:"name,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasVariablesItems prevents recursion during JSON marshaling and unmarshaling.
type aliasVariablesItems VariablesItems

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *VariablesItems) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasVariablesItems
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = VariablesItems(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v VariablesItems) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasVariablesItems(v), v.Extra)
}

// WhatsAppCampaignGetResultTemplateComponentItem holds structured API response data with 2 typed fields.
type WhatsAppCampaignGetResultTemplateComponentItem struct {
	// Text holds the "text" field value.
	Text string `json:"text,omitzero"`
	// Type holds the "type" field value.
	Type string `json:"type,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasWhatsAppCampaignGetResultTemplateComponentItem prevents recursion during JSON marshaling and unmarshaling.
type aliasWhatsAppCampaignGetResultTemplateComponentItem WhatsAppCampaignGetResultTemplateComponentItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *WhatsAppCampaignGetResultTemplateComponentItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasWhatsAppCampaignGetResultTemplateComponentItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = WhatsAppCampaignGetResultTemplateComponentItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v WhatsAppCampaignGetResultTemplateComponentItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasWhatsAppCampaignGetResultTemplateComponentItem(v), v.Extra)
}

// WhatsAppCampaignGetResultTemplate holds structured API response data with 11 typed fields.
type WhatsAppCampaignGetResultTemplate struct {
	// BodyVariables maps to "body_variables": array of variables item variables.
	BodyVariables []VariablesItems `json:"body_variables,omitzero"`
	// ButtonType holds the "button_type" field value.
	ButtonType string `json:"button_type,omitzero"`
	// Category maps to "category": description of the template.
	Category string `json:"category,omitzero"`
	// Components maps to "components": array of component item objects.
	Components []WhatsAppCampaignGetResultTemplateComponentItem `json:"components,omitzero"`
	// ContainsButton holds the "contains_button" field value.
	ContainsButton bool `json:"contains_button,omitzero"`
	// DisplayHeader holds the "display_header" field value.
	DisplayHeader bool `json:"display_header,omitzero"`
	// HeaderType maps to "header_type": type of header.
	HeaderType string `json:"header_type,omitzero"`
	// HeaderVariables maps to "header_variables": array of variables item object.
	HeaderVariables []VariablesItems `json:"header_variables,omitzero"`
	// HideFooter holds the "hide_footer" field value.
	HideFooter bool `json:"hide_footer,omitzero"`
	// Language maps to "language": language of the template.
	Language string `json:"language,omitzero"`
	// Name maps to "name": name of the template.
	Name string `json:"name,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasWhatsAppCampaignGetResultTemplate prevents recursion during JSON marshaling and unmarshaling.
type aliasWhatsAppCampaignGetResultTemplate WhatsAppCampaignGetResultTemplate

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *WhatsAppCampaignGetResultTemplate) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasWhatsAppCampaignGetResultTemplate
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = WhatsAppCampaignGetResultTemplate(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v WhatsAppCampaignGetResultTemplate) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasWhatsAppCampaignGetResultTemplate(v), v.Extra)
}

// WhatsAppCampaignGetResult defines the API response data: Get a WhatsApp campaign.
type WhatsAppCampaignGetResult struct {
	// CampaignName maps to "campaignName": Name of the WhatsApp Campaign.
	CampaignName string `json:"campaignName"`
	// CampaignStatus maps to "campaignStatus": Status of the WhatsApp Campaign.
	CampaignStatus string `json:"campaignStatus"`
	// CreatedAt maps to "createdAt": Creation UTC date-time of the WhatsApp campaign (YYYY-MM-DDTHH:mm:ss.SSSZ)
	CreatedAt string `json:"createdAt"`
	// ID maps to "id": ID of the WhatsApp Campaign.
	ID int64 `json:"id"`
	// ModifiedAt maps to "modifiedAt": UTC date-time of last modification of the WhatsApp campaign (YYYY-MM-DDTHH:mm:ss.SSSZ)
	ModifiedAt string `json:"modifiedAt"`
	// ScheduledAt maps to "scheduledAt": UTC date-time on which WhatsApp campaign is scheduled.
	ScheduledAt string `json:"scheduledAt,omitzero"`
	// Recipients maps to "recipients": Recipients of the WhatsApp Campaign.
	Recipients WhatsAppCampaignGetResultRecipients `json:"recipients"`
	// SenderNumber maps to "senderNumber": Sender of the WhatsApp Campaign.
	SenderNumber string `json:"senderNumber"`
	// Stats holds the "stats" field value.
	Stats *WhatsAppCampStats `json:"stats,omitzero"`
	// Template holds the "template" field value.
	Template WhatsAppCampaignGetResultTemplate `json:"template"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasWhatsAppCampaignGetResult prevents recursion during JSON marshaling and unmarshaling.
type aliasWhatsAppCampaignGetResult WhatsAppCampaignGetResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *WhatsAppCampaignGetResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasWhatsAppCampaignGetResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = WhatsAppCampaignGetResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v WhatsAppCampaignGetResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasWhatsAppCampaignGetResult(v), v.Extra)
}

// WhatsAppCampaignUpdateParamsRecipients defines the request payload: Segment ids and List ids to include/exclude from campaign.
type WhatsAppCampaignUpdateParamsRecipients struct {
	// ExcludedListIDs maps to "excludedListIds": List ids to exclude from the campaign.
	ExcludedListIDs []int64 `json:"excludedListIds,omitzero"`
	// ListIDs maps to "listIds": **Mandatory if scheduledAt is not empty**.
	ListIDs []int64 `json:"listIds,omitzero"`
	// Segments maps to "segments": **Mandatory if listIds are not used**.
	Segments []int64 `json:"segments,omitzero"`
}

// WhatsAppCampaignUpdateParams defines the request payload: Update a WhatsApp campaign.
type WhatsAppCampaignUpdateParams struct {
	// CampaignName maps to "campaignName": Name of the campaign.
	CampaignName string `json:"campaignName,omitzero"`
	// CampaignStatus maps to "campaignStatus": Status of the campaign.
	CampaignStatus string `json:"campaignStatus,omitzero"`
	// Recipients maps to "recipients": Segment ids and List ids to include/exclude from campaign.
	Recipients *WhatsAppCampaignUpdateParamsRecipients `json:"recipients,omitzero"`
	// RescheduleFor maps to "rescheduleFor": Reschedule the sending UTC date-time (YYYY-MM-DDTHH:mm:ss.SSSZ) of campaign.
	RescheduleFor string `json:"rescheduleFor,omitzero"`
}

// Company defines the API response data: Company Details.
type Company struct {
	// Attributes maps to "attributes": Company attributes with values.
	Attributes map[string]any `json:"attributes,omitzero"`
	// ID maps to "id": Unique company id.
	ID string `json:"id,omitzero"`
	// LinkedContactsIDs maps to "linkedContactsIds": Contact ids for contacts linked to this company.
	LinkedContactsIDs []int64 `json:"linkedContactsIds,omitzero"`
	// LinkedDealsIDs maps to "linkedDealsIds": Deal ids for deals linked to this company.
	LinkedDealsIDs []string `json:"linkedDealsIds,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasCompany prevents recursion during JSON marshaling and unmarshaling.
type aliasCompany Company

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *Company) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasCompany
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = Company(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v Company) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasCompany(v), v.Extra)
}

// CompaniesListResult defines the API response data: List of companies.
type CompaniesListResult struct {
	// Items maps to "items": List of companies.
	Items []Company `json:"items,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasCompaniesListResult prevents recursion during JSON marshaling and unmarshaling.
type aliasCompaniesListResult CompaniesListResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *CompaniesListResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasCompaniesListResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = CompaniesListResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v CompaniesListResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasCompaniesListResult(v), v.Extra)
}

// CreateCompanyParams defines the request payload: Create a company.
type CreateCompanyParams struct {
	// Attributes maps to "attributes": Attributes for company creation.
	Attributes map[string]any `json:"attributes,omitzero"`
	// CountryCode maps to "countryCode": Country code if phone_number is passed in attributes.
	CountryCode *int64 `json:"countryCode,omitzero"`
	// LinkedContactsIDs maps to "linkedContactsIds": Contact ids to be linked with company.
	LinkedContactsIDs []int64 `json:"linkedContactsIds,omitzero"`
	// LinkedDealsIDs maps to "linkedDealsIds": Deal ids to be linked with company.
	LinkedDealsIDs []string `json:"linkedDealsIds,omitzero"`
	// Name maps to "name": Name of company.
	Name string `json:"name"`
}

// CompaniesLinkUnlinkParams defines the request payload: Link and Unlink company with contact and deal.
type CompaniesLinkUnlinkParams struct {
	// LinkContactIDs maps to "linkContactIds": Contact ids for contacts to be linked with company.
	LinkContactIDs []int64 `json:"linkContactIds,omitzero"`
	// LinkDealsIDs maps to "linkDealsIds": Deal ids for deals to be linked with company.
	LinkDealsIDs []string `json:"linkDealsIds,omitzero"`
	// UnlinkContactIDs maps to "unlinkContactIds": Contact ids for contacts to be unlinked from company.
	UnlinkContactIDs []int64 `json:"unlinkContactIds,omitzero"`
	// UnlinkDealsIDs maps to "unlinkDealsIds": Deal ids for deals to be unlinked from company.
	UnlinkDealsIDs []string `json:"unlinkDealsIds,omitzero"`
}

// UpdateCompanyParams defines the request payload: Update a company.
type UpdateCompanyParams struct {
	// Attributes maps to "attributes": Attributes for company update.
	Attributes map[string]any `json:"attributes,omitzero"`
	// CountryCode maps to "countryCode": Country code if phone_number is passed in attributes.
	CountryCode *int64 `json:"countryCode,omitzero"`
	// LinkedContactsIDs maps to "linkedContactsIds": Warning - Using PATCH on linkedContactIds replaces the list of linked contacts.
	LinkedContactsIDs []int64 `json:"linkedContactsIds,omitzero"`
	// LinkedDealsIDs maps to "linkedDealsIds": Warning - Using PATCH on linkedDealsIds replaces the list of linked deals.
	LinkedDealsIDs []string `json:"linkedDealsIds,omitzero"`
	// Name maps to "name": Name of company.
	Name string `json:"name,omitzero"`
}

// CompaniesCreateAttributeParams defines the request payload: Create a company/deal attribute.
type CompaniesCreateAttributeParams struct {
	// AttributeType maps to "attributeType": The type of attribute (must be one of the defined enums)
	AttributeType string `json:"attributeType"`
	// Description maps to "description": A description of the attribute.
	Description string `json:"description,omitzero"`
	// Label maps to "label": The label for the attribute (max 50 characters, cannot be empty)
	Label string `json:"label"`
	// ObjectType maps to "objectType": The type of object the attribute belongs to.
	ObjectType string `json:"objectType"`
	// OptionsLabels maps to "optionsLabels": Options for multi-choice or single-select attributes.
	OptionsLabels []string `json:"optionsLabels,omitzero"`
}

// CompaniesUpdateAttributeParams defines the request payload: Update an attribute.
type CompaniesUpdateAttributeParams struct {
	// Label maps to "label": Attribute display label.
	Label string `json:"label,omitzero"`
	// OptionsLabels maps to "optionsLabels": Updated labels for selectable options.
	OptionsLabels []KeyValueParams `json:"optionsLabels,omitzero"`
	// ObjectType maps to "objectType": The type of object the attribute belongs to, it cannot be updated after creation.
	ObjectType string `json:"objectType,omitzero"`
}

// CRMAttribute defines the API response data: Company attribute details.
type CRMAttribute struct {
	// InternalName maps to "internalName": Internal name of the attribute.
	InternalName string `json:"internalName,omitzero"`
	// AttributeTypeName maps to "attributeTypeName": Type of the attribute.
	AttributeTypeName string `json:"attributeTypeName,omitzero"`
	// Label maps to "label": Display label of the attribute.
	Label string `json:"label,omitzero"`
	// AttributeOptions maps to "attributeOptions": Options for single-select or multi-choice attributes.
	AttributeOptions []KeyValue `json:"attributeOptions,omitzero"`
	// IsRequired maps to "isRequired": Whether this attribute is required.
	IsRequired bool `json:"isRequired,omitzero"`
	// IsValueReadonly maps to "isValueReadonly": Whether this attribute value is read-only.
	IsValueReadonly bool `json:"isValueReadonly,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasCRMAttribute prevents recursion during JSON marshaling and unmarshaling.
type aliasCRMAttribute CRMAttribute

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *CRMAttribute) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasCRMAttribute
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = CRMAttribute(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v CRMAttribute) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasCRMAttribute(v), v.Extra)
}

// Deal defines the API response data: Deal Details.
type Deal struct {
	// ID maps to "id": Unique deal id.
	ID string `json:"id,omitzero"`
	// Attributes maps to "attributes": Deal attributes with values.
	Attributes map[string]any `json:"attributes,omitzero"`
	// LinkedContactsIDs maps to "linkedContactsIds": Contact ids for contacts linked to this deal.
	LinkedContactsIDs []int64 `json:"linkedContactsIds,omitzero"`
	// LinkedCompaniesIDs maps to "linkedCompaniesIds": Companies ids for companies linked to this deal.
	LinkedCompaniesIDs []string `json:"linkedCompaniesIds,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasDeal prevents recursion during JSON marshaling and unmarshaling.
type aliasDeal Deal

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *Deal) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasDeal
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = Deal(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v Deal) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasDeal(v), v.Extra)
}

// DealsListResult defines the API response data: List of Deals.
type DealsListResult struct {
	// Items maps to "items": List of deals.
	Items []Deal `json:"items,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasDealsListResult prevents recursion during JSON marshaling and unmarshaling.
type aliasDealsListResult DealsListResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *DealsListResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasDealsListResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = DealsListResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v DealsListResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasDealsListResult(v), v.Extra)
}

// CreateDealParams defines the request payload: Create a deal.
type CreateDealParams struct {
	// Attributes maps to "attributes": Attributes for deal creation To assign owner of a Deal you can send attributes.deal_owner and utilize the account email or ID.
	Attributes map[string]any `json:"attributes,omitzero"`
	// LinkedCompaniesIDs maps to "linkedCompaniesIds": Company ids to be linked with deal.
	LinkedCompaniesIDs []string `json:"linkedCompaniesIds,omitzero"`
	// LinkedContactsIDs maps to "linkedContactsIds": Contact ids to be linked with deal.
	LinkedContactsIDs []int64 `json:"linkedContactsIds,omitzero"`
	// Name maps to "name": Name of deal.
	Name string `json:"name"`
}

// DealsLinkUnlinkParams defines the request payload: Link and Unlink a deal with contacts and companies.
type DealsLinkUnlinkParams struct {
	// LinkCompanyIDs maps to "linkCompanyIds": Company ids to be linked with deal.
	LinkCompanyIDs []string `json:"linkCompanyIds,omitzero"`
	// LinkContactIDs maps to "linkContactIds": Contact ids for contacts to be linked with deal.
	LinkContactIDs []int64 `json:"linkContactIds,omitzero"`
	// UnlinkCompanyIDs maps to "unlinkCompanyIds": Company ids to be unlinked from deal.
	UnlinkCompanyIDs []string `json:"unlinkCompanyIds,omitzero"`
	// UnlinkContactIDs maps to "unlinkContactIds": Contact ids for contacts to be unlinked from deal.
	UnlinkContactIDs []int64 `json:"unlinkContactIds,omitzero"`
}

// UpdateDealParams defines the request payload: Update a deal.
type UpdateDealParams struct {
	// Attributes maps to "attributes": Attributes for deal update To assign owner of a Deal you can send attributes.deal_owner and utilize the account email or ID.
	Attributes map[string]any `json:"attributes,omitzero"`
	// LinkedCompaniesIDs maps to "linkedCompaniesIds": Warning - Using PATCH on linkedCompaniesIds replaces the list of linked companies.
	LinkedCompaniesIDs []string `json:"linkedCompaniesIds,omitzero"`
	// LinkedContactsIDs maps to "linkedContactsIds": Warning - Using PATCH on linkedContactIds replaces the list of linked contacts.
	LinkedContactsIDs []int64 `json:"linkedContactsIds,omitzero"`
	// Name maps to "name": Name of deal.
	Name string `json:"name,omitzero"`
}

// FileData defines the API response data: File data that is uploaded.
type FileData struct {
	// ID maps to "id": Unique file id.
	ID string `json:"id,omitzero"`
	// Name maps to "name": Name of uploaded file.
	Name string `json:"name,omitzero"`
	// AuthorID maps to "authorId": Account id of user which created the file.
	AuthorID string `json:"authorId,omitzero"`
	// ContactID maps to "contactId": Contact id of contact on which file is uploaded.
	ContactID int64 `json:"contactId,omitzero"`
	// DealID maps to "dealId": Deal id linked to a file.
	DealID string `json:"dealId,omitzero"`
	// CompanyID maps to "companyId": Company id linked to a file.
	CompanyID string `json:"companyId,omitzero"`
	// Size maps to "size": Size of file in bytes.
	Size int64 `json:"size,omitzero"`
	// CreatedAt maps to "createdAt": File created date/time.
	CreatedAt string `json:"createdAt,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasFileData prevents recursion during JSON marshaling and unmarshaling.
type aliasFileData FileData

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *FileData) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasFileData
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = FileData(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v FileData) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasFileData(v), v.Extra)
}

// FilesDownloadLinkResult defines the API response data: Downloadable file link.
type FilesDownloadLinkResult struct {
	// FileURL maps to "fileUrl": A unique link to download the requested file.
	FileURL string `json:"fileUrl,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasFilesDownloadLinkResult prevents recursion during JSON marshaling and unmarshaling.
type aliasFilesDownloadLinkResult FilesDownloadLinkResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *FilesDownloadLinkResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasFilesDownloadLinkResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = FilesDownloadLinkResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v FilesDownloadLinkResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasFilesDownloadLinkResult(v), v.Extra)
}

// Note defines the API response data: Note Details.
type Note struct {
	// ID maps to "id": Unique note Id.
	ID string `json:"id,omitzero"`
	// Text maps to "text": Content of the note.
	Text string `json:"text"`
	// ContactIDs maps to "contactIds": Contact ids linked to a note.
	ContactIDs []int64 `json:"contactIds,omitzero"`
	// CompanyIDs maps to "companyIds": Company ids linked to a note.
	CompanyIDs []string `json:"companyIds,omitzero"`
	// DealIDs maps to "dealIds": Deal ids linked to a note.
	DealIDs []string `json:"dealIds,omitzero"`
	// AuthorID maps to "authorId": Account details of user which created the note.
	AuthorID map[string]any `json:"authorId,omitzero"`
	// CreatedAt maps to "createdAt": Note created date/time.
	CreatedAt string `json:"createdAt,omitzero"`
	// UpdatedAt maps to "updatedAt": Note updated date/time.
	UpdatedAt string `json:"updatedAt,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasNote prevents recursion during JSON marshaling and unmarshaling.
type aliasNote Note

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *Note) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasNote
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = Note(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v Note) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasNote(v), v.Extra)
}

// NoteDataParams defines the request payload: Note data to be saved.
type NoteDataParams struct {
	// CompanyIDs maps to "companyIds": Company Ids linked to a note.
	CompanyIDs []string `json:"companyIds,omitzero"`
	// ContactIDs maps to "contactIds": Contact Ids linked to a note.
	ContactIDs []int64 `json:"contactIds,omitzero"`
	// DealIDs maps to "dealIds": Deal Ids linked to a note.
	DealIDs []string `json:"dealIds,omitzero"`
	// Text maps to "text": Content of the note.
	Text string `json:"text"`
}

// PipelineStageItem defines the API response data: Stage details.
type PipelineStageItem struct {
	// ID maps to "id": Stage id.
	ID string `json:"id,omitzero"`
	// Name maps to "name": Stage name.
	Name string `json:"name,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasPipelineStageItem prevents recursion during JSON marshaling and unmarshaling.
type aliasPipelineStageItem PipelineStageItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *PipelineStageItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasPipelineStageItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = PipelineStageItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v PipelineStageItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasPipelineStageItem(v), v.Extra)
}

// Pipeline defines the API response data: Pipeline details with stages.
type Pipeline struct {
	// Pipeline maps to "pipeline": Pipeline id.
	Pipeline string `json:"pipeline,omitzero"`
	// PipelineName maps to "pipeline_name": Pipeline Name.
	PipelineName string `json:"pipeline_name,omitzero"`
	// Stages maps to "stages": List of pipeline stages.
	Stages []PipelineStageItem `json:"stages,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasPipeline prevents recursion during JSON marshaling and unmarshaling.
type aliasPipeline Pipeline

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *Pipeline) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasPipeline
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = Pipeline(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v Pipeline) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasPipeline(v), v.Extra)
}

// Task defines the API response data: Task Details.
type Task struct {
	// ID maps to "id": Unique task id.
	ID string `json:"id,omitzero"`
	// TaskTypeID maps to "taskTypeId": Id for type of task e.g Call / Email / Meeting etc.
	TaskTypeID string `json:"taskTypeId"`
	// Name maps to "name": Name of task.
	Name string `json:"name"`
	// CompaniesIDs maps to "companiesIds": Companies ids for companies a task is linked to.
	CompaniesIDs []string `json:"companiesIds,omitzero"`
	// DealsIDs maps to "dealsIds": Deal ids for deals a task is linked to.
	DealsIDs []string `json:"dealsIds,omitzero"`
	// ContactsIDs maps to "contactsIds": Contact ids for contacts linked to this task.
	ContactsIDs []int64 `json:"contactsIds,omitzero"`
	// AssignToID maps to "assignToId": Account id of the user assigned to this task.
	AssignToID string `json:"assignToId,omitzero"`
	// Date maps to "date": Task due date and time.
	Date string `json:"date"`
	// Notes maps to "notes": Notes added to a task.
	Notes string `json:"notes,omitzero"`
	// Done maps to "done": Whether the task is marked as done.
	Done bool `json:"done,omitzero"`
	// CreatedAt maps to "createdAt": Task creation date/time.
	CreatedAt string `json:"createdAt,omitzero"`
	// UpdatedAt maps to "updatedAt": Task last update date/time.
	UpdatedAt string `json:"updatedAt,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasTask prevents recursion during JSON marshaling and unmarshaling.
type aliasTask Task

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *Task) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasTask
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = Task(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v Task) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasTask(v), v.Extra)
}

// TasksListResult defines the API response data: List of tasks.
type TasksListResult struct {
	// Items maps to "items": List of tasks.
	Items []Task `json:"items,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasTasksListResult prevents recursion during JSON marshaling and unmarshaling.
type aliasTasksListResult TasksListResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *TasksListResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasTasksListResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = TasksListResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v TasksListResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasTasksListResult(v), v.Extra)
}

// TaskReminderParams defines the request payload: Task reminder date/time for a task.
type TaskReminderParams struct {
	// Types maps to "types": Type of task reminder e.g email, push.
	Types []string `json:"types"`
	// Unit maps to "unit": Unit of time before reminder is to be sent.
	Unit string `json:"unit"`
	// Value maps to "value": Value of time unit before reminder is to be sent.
	Value int64 `json:"value"`
}

// CreateTaskParams defines the request payload: Create a task.
type CreateTaskParams struct {
	// AssignToID maps to "assignToId": To assign a task to a user you can use either the account email or ID.
	AssignToID string `json:"assignToId,omitzero"`
	// CompaniesIDs maps to "companiesIds": Companies ids for companies a task is linked to.
	CompaniesIDs []string `json:"companiesIds,omitzero"`
	// ContactsIDs maps to "contactsIds": Contact ids for contacts linked to this task.
	ContactsIDs []int64 `json:"contactsIds,omitzero"`
	// Date maps to "date": Task due date and time.
	Date string `json:"date"`
	// DealsIDs maps to "dealsIds": Deal ids for deals a task is linked to.
	DealsIDs []string `json:"dealsIds,omitzero"`
	// Done maps to "done": Task marked as done.
	Done *bool `json:"done,omitzero"`
	// Duration maps to "duration": Duration of task in milliseconds [1 minute = 60000 ms].
	Duration *int64 `json:"duration,omitzero"`
	// Name maps to "name": Name of task.
	Name string `json:"name"`
	// Notes maps to "notes": Notes added to a task.
	Notes string `json:"notes,omitzero"`
	// Reminder maps to "reminder": Task reminder date/time for a task.
	Reminder *TaskReminderParams `json:"reminder,omitzero"`
	// TaskTypeID maps to "taskTypeId": Id for type of task e.g Call / Email / Meeting etc.
	TaskTypeID string `json:"taskTypeId"`
}

// UpdateTaskParams defines the request payload: Update a task.
type UpdateTaskParams struct {
	// AssignToID maps to "assignToId": To assign a task to a user you can use either the account email or ID.
	AssignToID string `json:"assignToId,omitzero"`
	// CompaniesIDs maps to "companiesIds": Companies ids for companies a task is linked to.
	CompaniesIDs []string `json:"companiesIds,omitzero"`
	// ContactsIDs maps to "contactsIds": Contact ids for contacts linked to this task.
	ContactsIDs []int64 `json:"contactsIds,omitzero"`
	// Date maps to "date": Task date/time.
	Date string `json:"date,omitzero"`
	// DealsIDs maps to "dealsIds": Deal ids for deals a task is linked to.
	DealsIDs []string `json:"dealsIds,omitzero"`
	// Done maps to "done": Task marked as done.
	Done *bool `json:"done,omitzero"`
	// Duration maps to "duration": Duration of task in milliseconds [1 minute = 60000 ms].
	Duration *int64 `json:"duration,omitzero"`
	// Name maps to "name": Name of task.
	Name string `json:"name,omitzero"`
	// Notes maps to "notes": Notes added to a task.
	Notes string `json:"notes,omitzero"`
	// Reminder maps to "reminder": Task reminder date/time for a task.
	Reminder *TaskReminderParams `json:"reminder,omitzero"`
	// TaskTypeID maps to "taskTypeId": Id for type of task e.g Call / Email / Meeting etc.
	TaskTypeID string `json:"taskTypeId,omitzero"`
}

// TasksListTypesResultItem holds structured API response data with 2 typed fields.
type TasksListTypesResultItem struct {
	// ID maps to "id": Id of task type.
	ID string `json:"id,omitzero"`
	// Title maps to "title": Title of task type.
	Title string `json:"title,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasTasksListTypesResultItem prevents recursion during JSON marshaling and unmarshaling.
type aliasTasksListTypesResultItem TasksListTypesResultItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *TasksListTypesResultItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasTasksListTypesResultItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = TasksListTypesResultItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v TasksListTypesResultItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasTasksListTypesResultItem(v), v.Extra)
}

// SendWhatsAppParams defines the request payload: Send a WhatsApp message.
type SendWhatsAppParams struct {
	// ContactNumbers maps to "contactNumbers": List of phone numbers of the contacts.
	ContactNumbers []string `json:"contactNumbers"`
	// Params maps to "params": Pass the set of attributes to customize the template.
	Params map[string]any `json:"params,omitzero"`
	// SenderNumber maps to "senderNumber": WhatsApp Number with country code.
	SenderNumber string `json:"senderNumber,omitzero"`
	// TemplateID maps to "templateId": ID of the template to send.
	TemplateID *int64 `json:"templateId,omitzero"`
	// Text maps to "text": Text to be sent as message body (will be overridden if templateId is passed in the same request)
	Text string `json:"text,omitzero"`
}

// MessageIDResult defines the shared API response data: Send a WhatsApp message.
type MessageIDResult struct {
	// MessageID maps to "messageId": messageId of sent message.
	MessageID string `json:"messageId"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasMessageIDResult prevents recursion during JSON marshaling and unmarshaling.
type aliasMessageIDResult MessageIDResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *MessageIDResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasMessageIDResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = MessageIDResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v MessageIDResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasMessageIDResult(v), v.Extra)
}

// WhatsAppListEventsResultEventItem holds structured API response data with 8 typed fields.
type WhatsAppListEventsResultEventItem struct {
	// Body maps to "body": Text of the reply (will be there only in case of `reply` event with text)
	Body string `json:"body,omitzero"`
	// ContactNumber maps to "contactNumber": WhatsApp Number with country code.
	ContactNumber string `json:"contactNumber"`
	// Date maps to "date": UTC date-time on which the event has been generated.
	Date string `json:"date"`
	// Event maps to "event": Event which occurred.
	Event string `json:"event"`
	// MediaURL maps to "mediaUrl": Url of the media reply (will be there only in case of `reply` event with media)
	MediaURL string `json:"mediaUrl,omitzero"`
	// MessageID maps to "messageId": Message ID which generated the event.
	MessageID string `json:"messageId"`
	// Reason maps to "reason": Reason for the event (will be there in case of `error` and `soft-bounce` events)
	Reason string `json:"reason,omitzero"`
	// SenderNumber maps to "senderNumber": WhatsApp Number with country code.
	SenderNumber string `json:"senderNumber"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasWhatsAppListEventsResultEventItem prevents recursion during JSON marshaling and unmarshaling.
type aliasWhatsAppListEventsResultEventItem WhatsAppListEventsResultEventItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *WhatsAppListEventsResultEventItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasWhatsAppListEventsResultEventItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = WhatsAppListEventsResultEventItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v WhatsAppListEventsResultEventItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasWhatsAppListEventsResultEventItem(v), v.Extra)
}

// WhatsAppListEventsResult defines the API response data: Get all your WhatsApp activity (unaggregated events)
type WhatsAppListEventsResult struct {
	// Events holds the "events" field value.
	Events []WhatsAppListEventsResultEventItem `json:"events,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasWhatsAppListEventsResult prevents recursion during JSON marshaling and unmarshaling.
type aliasWhatsAppListEventsResult WhatsAppListEventsResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *WhatsAppListEventsResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasWhatsAppListEventsResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = WhatsAppListEventsResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v WhatsAppListEventsResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasWhatsAppListEventsResult(v), v.Extra)
}

// EmailListBlockedContactsContactItemReason defines the API response data: Reason for blocking / unsubscribing.
type EmailListBlockedContactsContactItemReason struct {
	// Code maps to "code": Reason code for blocking / unsubscribing (This code is safe for comparison)
	Code string `json:"code,omitzero"`
	// Message maps to "message": Reason for blocking / unsubscribing (This string is not safe for comparison)
	Message string `json:"message,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasEmailListBlockedContactsContactItemReason prevents recursion during JSON marshaling and unmarshaling.
type aliasEmailListBlockedContactsContactItemReason EmailListBlockedContactsContactItemReason

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *EmailListBlockedContactsContactItemReason) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasEmailListBlockedContactsContactItemReason
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = EmailListBlockedContactsContactItemReason(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v EmailListBlockedContactsContactItemReason) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasEmailListBlockedContactsContactItemReason(v), v.Extra)
}

// EmailListBlockedContactsResultContactItem holds structured API response data with 4 typed fields.
type EmailListBlockedContactsResultContactItem struct {
	// BlockedAt maps to "blockedAt": Date when the contact was blocked or unsubscribed on.
	BlockedAt string `json:"blockedAt"`
	// Email maps to "email": Email address of the blocked or unsubscribed contact.
	Email string `json:"email"`
	// Reason maps to "reason": Reason for blocking / unsubscribing.
	Reason EmailListBlockedContactsContactItemReason `json:"reason"`
	// SenderEmail maps to "senderEmail": Sender email address of the blocked or unsubscribed contact.
	SenderEmail string `json:"senderEmail"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasEmailListBlockedContactsResultContactItem prevents recursion during JSON marshaling and unmarshaling.
type aliasEmailListBlockedContactsResultContactItem EmailListBlockedContactsResultContactItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *EmailListBlockedContactsResultContactItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasEmailListBlockedContactsResultContactItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = EmailListBlockedContactsResultContactItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v EmailListBlockedContactsResultContactItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasEmailListBlockedContactsResultContactItem(v), v.Extra)
}

// EmailListBlockedContactsResult defines the API response data: Get the list of blocked or unsubscribed transactional contacts.
type EmailListBlockedContactsResult struct {
	// Contacts holds the "contacts" field value.
	Contacts []EmailListBlockedContactsResultContactItem `json:"contacts,omitzero"`
	// Count maps to "count": Count of blocked or unsubscribed contact.
	Count int64 `json:"count,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasEmailListBlockedContactsResult prevents recursion during JSON marshaling and unmarshaling.
type aliasEmailListBlockedContactsResult EmailListBlockedContactsResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *EmailListBlockedContactsResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasEmailListBlockedContactsResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = EmailListBlockedContactsResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v EmailListBlockedContactsResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasEmailListBlockedContactsResult(v), v.Extra)
}

// EmailListBlockedDomainsResult defines the API response data: Get the list of blocked domains.
type EmailListBlockedDomainsResult struct {
	// Domains maps to "domains": List of all blocked domains.
	Domains []string `json:"domains"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasEmailListBlockedDomainsResult prevents recursion during JSON marshaling and unmarshaling.
type aliasEmailListBlockedDomainsResult EmailListBlockedDomainsResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *EmailListBlockedDomainsResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasEmailListBlockedDomainsResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = EmailListBlockedDomainsResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v EmailListBlockedDomainsResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasEmailListBlockedDomainsResult(v), v.Extra)
}

// EmailBlockDomainParams defines the request payload: Add a new domain to the list of blocked domains.
type EmailBlockDomainParams struct {
	// Domain maps to "domain": name of the domain to be blocked.
	Domain string `json:"domain"`
}

// EmailDeleteHardBouncesParams defines the request payload: Delete hardbounces.
type EmailDeleteHardBouncesParams struct {
	// ContactEmail maps to "contactEmail": Target a specific email address.
	ContactEmail string `json:"contactEmail,omitzero"`
	// EndDate maps to "endDate": Ending date (YYYY-MM-DD) of the time period for deletion.
	EndDate string `json:"endDate,omitzero"`
	// StartDate maps to "startDate": Starting date (YYYY-MM-DD) of the time period for deletion.
	StartDate string `json:"startDate,omitzero"`
}

// EmailAttachment holds shared request payload with 3 typed fields.
type EmailAttachment struct {
	// Content maps to "content": Base64-encoded attachment data.
	Content string `json:"content,omitzero"`
	// Name maps to "name": Attachment filename.
	Name string `json:"name,omitzero"`
	// URL maps to "url": Absolute URL of the attachment.
	URL string `json:"url,omitzero"`
}

// EmailRecipient holds shared request payload with 4 typed fields.
type EmailRecipient struct {
	// ContactPixelTrackingConsent maps to "contactPixelTrackingConsent": Consent of the recipient in bcc for open (pixel) and click tracking, resolved by the sender at send time.
	ContactPixelTrackingConsent *bool `json:"contactPixelTrackingConsent,omitzero"`
	// Email maps to "email": BCC recipient email address.
	Email string `json:"email"`
	// Name maps to "name": Display name of the BCC recipient.
	Name string `json:"name,omitzero"`
	// RemoveTrackingPixel maps to "removeTrackingPixel": Pass `true` to send the recipient in bcc no open pixel, so no open is recorded for them, not even in aggregate statistics.
	RemoveTrackingPixel *bool `json:"removeTrackingPixel,omitzero"`
}

// EmailAddress defines the shared request payload: Reply-to email address (required) and optional display name.
type EmailAddress struct {
	// Email maps to "email": Email address in reply to.
	Email string `json:"email"`
	// Name maps to "name": Display name for the reply-to address.
	Name string `json:"name,omitzero"`
}

// SendEmailParamsMessageVersionItem holds structured request payload with 8 typed fields.
type SendEmailParamsMessageVersionItem struct {
	// Bcc maps to "bcc": Array of BCC recipient objects.
	Bcc []EmailRecipient `json:"bcc,omitzero"`
	// Cc maps to "cc": Array of CC recipient objects.
	Cc []EmailRecipient `json:"cc,omitzero"`
	// HTMLContent maps to "htmlContent": HTML body content of the email.
	HTMLContent string `json:"htmlContent,omitzero"`
	// Params maps to "params": Key-value pairs for template variable substitution.
	Params map[string]any `json:"params,omitzero"`
	// ReplyTo maps to "replyTo": Reply-to email address (required) and optional display name.
	ReplyTo *EmailAddress `json:"replyTo,omitzero"`
	// Subject maps to "subject": Email subject line for this message version.
	Subject string `json:"subject,omitzero"`
	// TextContent maps to "textContent": Plain text body content of the email.
	TextContent string `json:"textContent,omitzero"`
	// To maps to "to": Array of recipient objects.
	To []EmailRecipient `json:"to"`
}

// SendEmailParams defines the request payload: Send a transactional email.
type SendEmailParams struct {
	// IdempotencyKey sets the idempotencyKey inside the JSON headers map (TTL 15-30 minutes). Only when non-empty may Send retry transient failures with the same key.
	IdempotencyKey string `json:"-"`
	// Attachment maps to "attachment": Array of attachment objects.
	Attachment []EmailAttachment `json:"attachment,omitzero"`
	// BatchID maps to "batchId": UUIDv4 identifier for the scheduled batch of transactional emails.
	BatchID string `json:"batchId,omitzero"`
	// Bcc maps to "bcc": Array of BCC recipient objects.
	Bcc []EmailRecipient `json:"bcc,omitzero"`
	// Cc maps to "cc": Array of CC recipient objects.
	Cc []EmailRecipient `json:"cc,omitzero"`
	// Headers maps to "headers": Custom email headers (non-standard headers) to include in the email.
	Headers map[string]any `json:"headers,omitzero"`
	// HTMLContent maps to "htmlContent": HTML body content of the email.
	HTMLContent string `json:"htmlContent,omitzero"`
	// MessageVersions maps to "messageVersions": Array of message version objects for sending customized email variants.
	MessageVersions []SendEmailParamsMessageVersionItem `json:"messageVersions,omitzero"`
	// Params maps to "params": Key-value pairs for template variable substitution.
	Params map[string]any `json:"params,omitzero"`
	// ReplyTo maps to "replyTo": Reply-to email address (required) and optional display name.
	ReplyTo *EmailAddress `json:"replyTo,omitzero"`
	// ScheduledAt maps to "scheduledAt": UTC date-time when the email should be sent (format: YYYY-MM-DDTHH:mm:ss.SSSZ).
	ScheduledAt string `json:"scheduledAt,omitzero"`
	// Sender maps to "sender": Sender information.
	Sender *EmailSender `json:"sender,omitzero"`
	// Subject maps to "subject": Email subject line.
	Subject string `json:"subject,omitzero"`
	// Tags maps to "tags": Array of tags for categorizing and filtering emails.
	Tags []string `json:"tags,omitzero"`
	// TemplateID maps to "templateId": Template identifier.
	TemplateID *int64 `json:"templateId,omitzero"`
	// TextContent maps to "textContent": Plain text body content of the email.
	TextContent string `json:"textContent,omitzero"`
	// To maps to "to": Array of recipient objects.
	To []EmailRecipient `json:"to,omitzero"`
}

// SendEmailResult defines the API response data: Send a transactional email.
type SendEmailResult struct {
	// MessageID maps to "messageId": Message ID of the transactional email sent.
	MessageID string `json:"messageId,omitzero"`
	// MessageIDs holds the "messageIds" field value.
	MessageIDs []string `json:"messageIds,omitzero"`
	// BatchID maps to "batchId": Batch identifier for the scheduled transactional email.
	BatchID string `json:"batchId,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasSendEmailResult prevents recursion during JSON marshaling and unmarshaling.
type aliasSendEmailResult SendEmailResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *SendEmailResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasSendEmailResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = SendEmailResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v SendEmailResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasSendEmailResult(v), v.Extra)
}

// EmailListScheduledStatusResultBatchItem holds structured API response data with 3 typed fields.
type EmailListScheduledStatusResultBatchItem struct {
	// CreatedAt maps to "createdAt": Datetime on which the batch was scheduled.
	CreatedAt string `json:"createdAt"`
	// ScheduledAt maps to "scheduledAt": Datetime for which the batch was scheduled.
	ScheduledAt string `json:"scheduledAt"`
	// Status maps to "status": Current status of the scheduled batch.
	Status string `json:"status"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasEmailListScheduledStatusResultBatchItem prevents recursion during JSON marshaling and unmarshaling.
type aliasEmailListScheduledStatusResultBatchItem EmailListScheduledStatusResultBatchItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *EmailListScheduledStatusResultBatchItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasEmailListScheduledStatusResultBatchItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = EmailListScheduledStatusResultBatchItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v EmailListScheduledStatusResultBatchItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasEmailListScheduledStatusResultBatchItem(v), v.Extra)
}

// EmailListScheduledStatusResult defines the API response data: Fetch scheduled emails by batchId or messageId.
type EmailListScheduledStatusResult struct {
	// Batches holds the "batches" field value.
	Batches []EmailListScheduledStatusResultBatchItem `json:"batches,omitzero"`
	// Count maps to "count": Total number of batches.
	Count int64 `json:"count,omitzero"`
	// CreatedAt maps to "createdAt": Datetime on which the email was scheduled.
	CreatedAt string `json:"createdAt,omitzero"`
	// ScheduledAt maps to "scheduledAt": Datetime for which the email was scheduled.
	ScheduledAt string `json:"scheduledAt,omitzero"`
	// Status maps to "status": Current status of the scheduled email.
	Status string `json:"status,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasEmailListScheduledStatusResult prevents recursion during JSON marshaling and unmarshaling.
type aliasEmailListScheduledStatusResult EmailListScheduledStatusResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *EmailListScheduledStatusResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasEmailListScheduledStatusResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = EmailListScheduledStatusResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v EmailListScheduledStatusResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasEmailListScheduledStatusResult(v), v.Extra)
}

// EmailListResultTransactionalEmailItem holds structured API response data with 8 typed fields.
type EmailListResultTransactionalEmailItem struct {
	// Date maps to "date": Date on which transactional email was sent.
	Date string `json:"date"`
	// Email maps to "email": Email address to which transactional email has been sent.
	Email string `json:"email"`
	// From maps to "from": Email address of the sender from which the email was sent.
	From string `json:"from,omitzero"`
	// MessageID maps to "messageId": Message Id of the sent email.
	MessageID string `json:"messageId"`
	// Subject maps to "subject": Subject of the sent email.
	Subject string `json:"subject"`
	// Tags maps to "tags": Tags used for your email.
	Tags []string `json:"tags,omitzero"`
	// TemplateID maps to "templateId": Id of the template.
	TemplateID int64 `json:"templateId,omitzero"`
	// UUID maps to "uuid": Unique id of the email sent to a particular contact.
	UUID string `json:"uuid"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasEmailListResultTransactionalEmailItem prevents recursion during JSON marshaling and unmarshaling.
type aliasEmailListResultTransactionalEmailItem EmailListResultTransactionalEmailItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *EmailListResultTransactionalEmailItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasEmailListResultTransactionalEmailItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = EmailListResultTransactionalEmailItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v EmailListResultTransactionalEmailItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasEmailListResultTransactionalEmailItem(v), v.Extra)
}

// EmailListResult defines the API response data: Get the list of transactional emails on the basis of allowed filters.
type EmailListResult struct {
	// Count maps to "count": Total number of transactional emails available on your account according to the passed filter.
	Count int64 `json:"count,omitzero"`
	// TransactionalEmails holds the "transactionalEmails" field value.
	TransactionalEmails []EmailListResultTransactionalEmailItem `json:"transactionalEmails,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasEmailListResult prevents recursion during JSON marshaling and unmarshaling.
type aliasEmailListResult EmailListResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *EmailListResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasEmailListResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = EmailListResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v EmailListResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasEmailListResult(v), v.Extra)
}

// EmailGetResultEventItem holds structured API response data with 2 typed fields.
type EmailGetResultEventItem struct {
	// Name maps to "name": Name of the event that occurred on the sent email.
	Name string `json:"name"`
	// Time maps to "time": Time at which the event occurred.
	Time string `json:"time"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasEmailGetResultEventItem prevents recursion during JSON marshaling and unmarshaling.
type aliasEmailGetResultEventItem EmailGetResultEventItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *EmailGetResultEventItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasEmailGetResultEventItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = EmailGetResultEventItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v EmailGetResultEventItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasEmailGetResultEventItem(v), v.Extra)
}

// EmailGetResult defines the API response data: Get the personalized content of a sent transactional email.
type EmailGetResult struct {
	// AttachmentCount maps to "attachmentCount": Count of the attachments that were sent in the email.
	AttachmentCount int64 `json:"attachmentCount,omitzero"`
	// Body maps to "body": Actual content of the transactional email that has been sent.
	Body string `json:"body,omitzero"`
	// Date maps to "date": Date on which transactional email was sent.
	Date string `json:"date"`
	// Email maps to "email": Email address to which transactional email has been sent.
	Email string `json:"email"`
	// Events maps to "events": Series of events which occurred on the transactional email.
	Events []EmailGetResultEventItem `json:"events"`
	// Subject maps to "subject": Subject of the sent email.
	Subject string `json:"subject"`
	// TemplateID maps to "templateId": Id of the template.
	TemplateID int64 `json:"templateId,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasEmailGetResult prevents recursion during JSON marshaling and unmarshaling.
type aliasEmailGetResult EmailGetResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *EmailGetResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasEmailGetResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = EmailGetResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v EmailGetResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasEmailGetResult(v), v.Extra)
}

// EmailGetAggregatedReportResult defines the API response data: Get your transactional email activity aggregated over a period of time.
type EmailGetAggregatedReportResult struct {
	// Blocked maps to "blocked": Number of blocked contact emails for the timeframe.
	Blocked int64 `json:"blocked,omitzero"`
	// Clicks maps to "clicks": Number of clicks for the timeframe.
	Clicks int64 `json:"clicks,omitzero"`
	// Delivered maps to "delivered": Number of delivered emails for the timeframe.
	Delivered int64 `json:"delivered,omitzero"`
	// HardBounces maps to "hardBounces": Number of hardbounces for the timeframe.
	HardBounces int64 `json:"hardBounces,omitzero"`
	// Invalid maps to "invalid": Number of invalid emails for the timeframe.
	Invalid int64 `json:"invalid,omitzero"`
	// Opens maps to "opens": Number of openings for the timeframe.
	Opens int64 `json:"opens,omitzero"`
	// Range maps to "range": Time frame of the report.
	Range string `json:"range,omitzero"`
	// Requests maps to "requests": Number of requests for the timeframe.
	Requests int64 `json:"requests,omitzero"`
	// SoftBounces maps to "softBounces": Number of softbounces for the timeframe.
	SoftBounces int64 `json:"softBounces,omitzero"`
	// SpamReports maps to "spamReports": Number of complaint (spam report) for the timeframe.
	SpamReports int64 `json:"spamReports,omitzero"`
	// UniqueClicks maps to "uniqueClicks": Number of unique clicks for the timeframe.
	UniqueClicks int64 `json:"uniqueClicks,omitzero"`
	// UniqueOpens maps to "uniqueOpens": Number of unique openings for the timeframe.
	UniqueOpens int64 `json:"uniqueOpens,omitzero"`
	// Unsubscribed maps to "unsubscribed": Number of unsubscribed emails for the timeframe.
	Unsubscribed int64 `json:"unsubscribed,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasEmailGetAggregatedReportResult prevents recursion during JSON marshaling and unmarshaling.
type aliasEmailGetAggregatedReportResult EmailGetAggregatedReportResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *EmailGetAggregatedReportResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasEmailGetAggregatedReportResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = EmailGetAggregatedReportResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v EmailGetAggregatedReportResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasEmailGetAggregatedReportResult(v), v.Extra)
}

// EmailListEventsResultEventItem holds structured API response data with 11 typed fields.
type EmailListEventsResultEventItem struct {
	// Date maps to "date": UTC date-time on which the event has been generated.
	Date string `json:"date"`
	// Email maps to "email": Email address which generates the event.
	Email string `json:"email"`
	// Event maps to "event": Event which occurred.
	Event string `json:"event"`
	// From maps to "from": Sender email from which the emails are sent.
	From string `json:"from,omitzero"`
	// IP maps to "ip": IP from which the user has opened the email or clicked on the link (only available if the event is opened or clicks)
	IP string `json:"ip,omitzero"`
	// Link maps to "link": The link which is sent to the user (only available if the event is requests or opened or clicks)
	Link string `json:"link,omitzero"`
	// MessageID maps to "messageId": Message ID which generated the event.
	MessageID string `json:"messageId"`
	// Reason maps to "reason": Reason of bounce (only available if the event is hardbounce or softbounce)
	Reason string `json:"reason,omitzero"`
	// Subject maps to "subject": Subject of the event.
	Subject string `json:"subject,omitzero"`
	// Tag maps to "tag": Tag of the email which generated the event.
	Tag string `json:"tag,omitzero"`
	// TemplateID maps to "templateId": ID of the template (only available if the email is template based)
	TemplateID int64 `json:"templateId,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasEmailListEventsResultEventItem prevents recursion during JSON marshaling and unmarshaling.
type aliasEmailListEventsResultEventItem EmailListEventsResultEventItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *EmailListEventsResultEventItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasEmailListEventsResultEventItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = EmailListEventsResultEventItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v EmailListEventsResultEventItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasEmailListEventsResultEventItem(v), v.Extra)
}

// EmailListEventsResult defines the API response data: Get all your transactional email activity (unaggregated events)
type EmailListEventsResult struct {
	// Events holds the "events" field value.
	Events []EmailListEventsResultEventItem `json:"events,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasEmailListEventsResult prevents recursion during JSON marshaling and unmarshaling.
type aliasEmailListEventsResult EmailListEventsResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *EmailListEventsResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasEmailListEventsResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = EmailListEventsResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v EmailListEventsResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasEmailListEventsResult(v), v.Extra)
}

// EmailListReportsResultReportItem holds structured API response data with 13 typed fields.
type EmailListReportsResultReportItem struct {
	// Blocked maps to "blocked": Number of blocked emails for the date.
	Blocked int64 `json:"blocked"`
	// Clicks maps to "clicks": Number of clicks for the date.
	Clicks int64 `json:"clicks"`
	// Date maps to "date": Date of the statistics.
	Date string `json:"date"`
	// Delivered maps to "delivered": Number of delivered emails for the date.
	Delivered int64 `json:"delivered"`
	// HardBounces maps to "hardBounces": Number of hardbounces for the date.
	HardBounces int64 `json:"hardBounces"`
	// Invalid maps to "invalid": Number of invalid emails for the date.
	Invalid int64 `json:"invalid"`
	// Opens maps to "opens": Number of openings for the date.
	Opens int64 `json:"opens"`
	// Requests maps to "requests": Number of requests for the date.
	Requests int64 `json:"requests"`
	// SoftBounces maps to "softBounces": Number of softbounces for the date.
	SoftBounces int64 `json:"softBounces"`
	// SpamReports maps to "spamReports": Number of complaints (spam reports) for the date.
	SpamReports int64 `json:"spamReports"`
	// UniqueClicks maps to "uniqueClicks": Number of unique clicks for the date.
	UniqueClicks int64 `json:"uniqueClicks"`
	// UniqueOpens maps to "uniqueOpens": Number of unique openings for the date.
	UniqueOpens int64 `json:"uniqueOpens"`
	// Unsubscribed maps to "unsubscribed": Number of unsubscribed emails for the date.
	Unsubscribed int64 `json:"unsubscribed"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasEmailListReportsResultReportItem prevents recursion during JSON marshaling and unmarshaling.
type aliasEmailListReportsResultReportItem EmailListReportsResultReportItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *EmailListReportsResultReportItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasEmailListReportsResultReportItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = EmailListReportsResultReportItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v EmailListReportsResultReportItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasEmailListReportsResultReportItem(v), v.Extra)
}

// EmailListReportsResult defines the API response data: Get your transactional email activity aggregated per day.
type EmailListReportsResult struct {
	// Reports holds the "reports" field value.
	Reports []EmailListReportsResultReportItem `json:"reports,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasEmailListReportsResult prevents recursion during JSON marshaling and unmarshaling.
type aliasEmailListReportsResult EmailListReportsResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *EmailListReportsResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasEmailListReportsResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = EmailListReportsResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v EmailListReportsResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasEmailListReportsResult(v), v.Extra)
}

// EditorConvertHTMLParams defines the request payload: Convert HTML into a drag-and-drop design.
type EditorConvertHTMLParams struct {
	// HTML maps to "html": The email HTML to convert.
	HTML string `json:"html"`
	// Normalize maps to "normalize": Rewrite the HTML into shapes the converter understands before converting it.
	Normalize *bool `json:"normalize,omitzero"`
	// Format maps to "format": Shape of `design` in the response.
	Format string `json:"format,omitzero"`
	// Subject maps to "subject": Email subject stored on the design.
	Subject string `json:"subject,omitzero"`
	// Name maps to "name": Template name stored on the design.
	Name string `json:"name,omitzero"`
}

// EditorConvertHTMLResultNormalizerChangeItem holds structured API response data with 4 typed fields.
type EditorConvertHTMLResultNormalizerChangeItem struct {
	// Rule holds the "rule" field value.
	Rule string `json:"rule,omitzero"`
	// Where maps to "where": Path to the element in the HTML.
	Where string `json:"where,omitzero"`
	// What holds the "what" field value.
	What string `json:"what,omitzero"`
	// Dropped maps to "dropped": Present and true when the rewrite removed content.
	Dropped bool `json:"dropped,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasEditorConvertHTMLResultNormalizerChangeItem prevents recursion during JSON marshaling and unmarshaling.
type aliasEditorConvertHTMLResultNormalizerChangeItem EditorConvertHTMLResultNormalizerChangeItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *EditorConvertHTMLResultNormalizerChangeItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasEditorConvertHTMLResultNormalizerChangeItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = EditorConvertHTMLResultNormalizerChangeItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v EditorConvertHTMLResultNormalizerChangeItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasEditorConvertHTMLResultNormalizerChangeItem(v), v.Extra)
}

// EditorConvertHTMLResultNormalizerDroppedItem holds structured API response data with 3 typed fields.
type EditorConvertHTMLResultNormalizerDroppedItem struct {
	// Rule holds the "rule" field value.
	Rule string `json:"rule,omitzero"`
	// Where holds the "where" field value.
	Where string `json:"where,omitzero"`
	// What holds the "what" field value.
	What string `json:"what,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasEditorConvertHTMLResultNormalizerDroppedItem prevents recursion during JSON marshaling and unmarshaling.
type aliasEditorConvertHTMLResultNormalizerDroppedItem EditorConvertHTMLResultNormalizerDroppedItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *EditorConvertHTMLResultNormalizerDroppedItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasEditorConvertHTMLResultNormalizerDroppedItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = EditorConvertHTMLResultNormalizerDroppedItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v EditorConvertHTMLResultNormalizerDroppedItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasEditorConvertHTMLResultNormalizerDroppedItem(v), v.Extra)
}

// EditorConvertHTMLResultNormalizerRemainingItem holds structured API response data with 3 typed fields.
type EditorConvertHTMLResultNormalizerRemainingItem struct {
	// Rule holds the "rule" field value.
	Rule string `json:"rule,omitzero"`
	// Where holds the "where" field value.
	Where string `json:"where,omitzero"`
	// Problem holds the "problem" field value.
	Problem string `json:"problem,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasEditorConvertHTMLResultNormalizerRemainingItem prevents recursion during JSON marshaling and unmarshaling.
type aliasEditorConvertHTMLResultNormalizerRemainingItem EditorConvertHTMLResultNormalizerRemainingItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *EditorConvertHTMLResultNormalizerRemainingItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasEditorConvertHTMLResultNormalizerRemainingItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = EditorConvertHTMLResultNormalizerRemainingItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v EditorConvertHTMLResultNormalizerRemainingItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasEditorConvertHTMLResultNormalizerRemainingItem(v), v.Extra)
}

// EditorConvertHTMLResultNormalizer defines the API response data: What the normalizer did.
type EditorConvertHTMLResultNormalizer struct {
	// Applied maps to "applied": The HTML was rewritten.
	Applied bool `json:"applied,omitzero"`
	// Changes maps to "changes": Every rewrite, in order.
	Changes []EditorConvertHTMLResultNormalizerChangeItem `json:"changes,omitzero"`
	// Dropped maps to "dropped": Content the normalizer removed while rewriting the HTML, such as an image or a second link inside a button.
	Dropped []EditorConvertHTMLResultNormalizerDroppedItem `json:"dropped,omitzero"`
	// Remaining maps to "remaining": Problems still found after rewriting.
	Remaining []EditorConvertHTMLResultNormalizerRemainingItem `json:"remaining,omitzero"`
	// Warning maps to "warning": Why the original HTML was used (larger than 128 KiB, or the normalizer failed)
	Warning string `json:"warning,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasEditorConvertHTMLResultNormalizer prevents recursion during JSON marshaling and unmarshaling.
type aliasEditorConvertHTMLResultNormalizer EditorConvertHTMLResultNormalizer

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *EditorConvertHTMLResultNormalizer) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasEditorConvertHTMLResultNormalizer
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = EditorConvertHTMLResultNormalizer(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v EditorConvertHTMLResultNormalizer) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasEditorConvertHTMLResultNormalizer(v), v.Extra)
}

// EditorConvertHTMLResultNotRulesNotCopiedItem holds structured API response data with 3 typed fields.
type EditorConvertHTMLResultNotRulesNotCopiedItem struct {
	// Reason maps to "reason": - `mobile`: an `@media` rule for a screen size or device (`max-width`, `orientation`, ...).
	Reason string `json:"reason"`
	// Count maps to "count": Number of distinct rules.
	Count int64 `json:"count"`
	// Examples maps to "examples": The first two rules seen, a selector (`.btn:hover`) or an at-rule with its condition (`@media (max-width:600px)`).
	Examples []string `json:"examples"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasEditorConvertHTMLResultNotRulesNotCopiedItem prevents recursion during JSON marshaling and unmarshaling.
type aliasEditorConvertHTMLResultNotRulesNotCopiedItem EditorConvertHTMLResultNotRulesNotCopiedItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *EditorConvertHTMLResultNotRulesNotCopiedItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasEditorConvertHTMLResultNotRulesNotCopiedItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = EditorConvertHTMLResultNotRulesNotCopiedItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v EditorConvertHTMLResultNotRulesNotCopiedItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasEditorConvertHTMLResultNotRulesNotCopiedItem(v), v.Extra)
}

// EditorConvertHTMLResultNotKeptStyleRules defines the API response data: `<style>` rules that could not be copied onto the elements, when the reader can notice it.
type EditorConvertHTMLResultNotKeptStyleRules struct {
	// NotCopied maps to "notCopied": One group per reason, in the order of `reason`.
	NotCopied []EditorConvertHTMLResultNotRulesNotCopiedItem `json:"notCopied"`
	// Warning maps to "warning": Why no rule at all was copied, a fixed sentence; absent when rules were copied.
	Warning string `json:"warning,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasEditorConvertHTMLResultNotKeptStyleRules prevents recursion during JSON marshaling and unmarshaling.
type aliasEditorConvertHTMLResultNotKeptStyleRules EditorConvertHTMLResultNotKeptStyleRules

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *EditorConvertHTMLResultNotKeptStyleRules) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasEditorConvertHTMLResultNotKeptStyleRules
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = EditorConvertHTMLResultNotKeptStyleRules(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v EditorConvertHTMLResultNotKeptStyleRules) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasEditorConvertHTMLResultNotKeptStyleRules(v), v.Extra)
}

// EditorConvertHTMLResultNotKept defines the API response data: What the drag-and-drop editor cannot hold, so the design leaves it out on purpose.
type EditorConvertHTMLResultNotKept struct {
	// StyleRules maps to "styleRules": `<style>` rules that could not be copied onto the elements, when the reader can notice it.
	StyleRules EditorConvertHTMLResultNotKeptStyleRules `json:"styleRules"`
	// Hidden maps to "hidden": Hidden text, usually the inbox preview line (preheader); the converter removes elements hidden with `display:none`.
	Hidden []string `json:"hidden"`
	// OutlookOnly maps to "outlookOnly": Content shown only in Outlook, in conditional comments such as `<!--[if mso]>...<![endif]-->`; the converter removes every comment.
	OutlookOnly []string `json:"outlookOnly"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasEditorConvertHTMLResultNotKept prevents recursion during JSON marshaling and unmarshaling.
type aliasEditorConvertHTMLResultNotKept EditorConvertHTMLResultNotKept

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *EditorConvertHTMLResultNotKept) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasEditorConvertHTMLResultNotKept
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = EditorConvertHTMLResultNotKept(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v EditorConvertHTMLResultNotKept) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasEditorConvertHTMLResultNotKept(v), v.Extra)
}

// EditorConvertHTMLResult defines the API response data: Convert HTML into a drag-and-drop design.
type EditorConvertHTMLResult struct {
	// Format maps to "format": Format of `design`, as requested.
	Format string `json:"format,omitzero"`
	// Design maps to "design": The drag-and-drop design.
	Design json.RawMessage `json:"design,omitzero"`
	// Normalizer maps to "normalizer": What the normalizer did.
	Normalizer *EditorConvertHTMLResultNormalizer `json:"normalizer,omitzero"`
	// NotKept maps to "notKept": What the drag-and-drop editor cannot hold, so the design leaves it out on purpose.
	NotKept *EditorConvertHTMLResultNotKept `json:"notKept,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasEditorConvertHTMLResult prevents recursion during JSON marshaling and unmarshaling.
type aliasEditorConvertHTMLResult EditorConvertHTMLResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *EditorConvertHTMLResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasEditorConvertHTMLResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = EditorConvertHTMLResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v EditorConvertHTMLResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasEditorConvertHTMLResult(v), v.Extra)
}

// PreviewTemplateParams defines the request payload: Generate the rendered preview of transactional template.
type PreviewTemplateParams struct {
	// Email maps to "email": Email of the contact.(Required if params not provided)
	Email string `json:"email,omitzero"`
	// Params maps to "params": Key-value pairs for template variable substitution.
	Params map[string]any `json:"params,omitzero"`
	// TemplateID maps to "templateId": Id of the template.
	TemplateID int64 `json:"templateId"`
}

// EmailPreviewTemplateResult defines the API response data: Generate the rendered preview of transactional template.
type EmailPreviewTemplateResult struct {
	// FromEmail maps to "fromEmail": Sender email address.
	FromEmail string `json:"fromEmail,omitzero"`
	// FromName maps to "fromName": Sender Name.
	FromName string `json:"fromName,omitzero"`
	// HTML maps to "html": Html content of the template.
	HTML string `json:"html,omitzero"`
	// PreviewText maps to "previewText": Preview text of the template.
	PreviewText string `json:"previewText,omitzero"`
	// Subject maps to "subject": subject of the template.
	Subject string `json:"subject,omitzero"`
	// UsedFeedNames holds the "usedFeedNames" field value.
	UsedFeedNames []string `json:"usedFeedNames,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasEmailPreviewTemplateResult prevents recursion during JSON marshaling and unmarshaling.
type aliasEmailPreviewTemplateResult EmailPreviewTemplateResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *EmailPreviewTemplateResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasEmailPreviewTemplateResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = EmailPreviewTemplateResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v EmailPreviewTemplateResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasEmailPreviewTemplateResult(v), v.Extra)
}

// EditorCreateTemplateParams defines the request payload: Create a drag-and-drop email template.
type EditorCreateTemplateParams struct {
	// Name maps to "name": Name of the template, as shown in the templates list.
	Name string `json:"name"`
	// Type maps to "type": Kind of template to create.
	Type string `json:"type,omitzero"`
	// Subject maps to "subject": Subject line of the template.
	Subject string `json:"subject,omitzero"`
	// PreviewText maps to "previewText": Preview text (pre-header) shown next to the subject in the inbox.
	PreviewText string `json:"previewText,omitzero"`
	// SenderID maps to "senderId": ID of a sender of the account (see `GET /senders`).
	SenderID *int64 `json:"senderId,omitzero"`
	// SenderName maps to "senderName": Name shown as the sender.
	SenderName string `json:"senderName,omitzero"`
	// Locale maps to "locale": Locale of the editor for this template.
	Locale string `json:"locale,omitzero"`
	// NewsletterContent maps to "newsletterContent": Design of the template in the drag-and-drop editor format, as returned by the HTML conversion.
	NewsletterContent map[string]any `json:"newsletterContent,omitzero"`
	// HTML maps to "html": Email HTML to save as the template design.
	HTML string `json:"html,omitzero"`
	// Normalize maps to "normalize": Only used with `html`.
	Normalize *bool `json:"normalize,omitzero"`
}

// EditorCreateTemplateResultConversionLost defines the API response data: Safety net: what the HTML sent has and the HTML saved does not, found by comparing the two.
type EditorCreateTemplateResultConversionLost struct {
	// Texts maps to "texts": Visible text, with whitespace collapsed.
	Texts []string `json:"texts,omitzero"`
	// Links maps to "links": Link addresses (`href`)
	Links []string `json:"links,omitzero"`
	// Images maps to "images": Image addresses (`src`)
	Images []string `json:"images,omitzero"`
	// Tags maps to "tags": Template tags such as `{{ params.NAME }}` or `{% if ...
	Tags []string `json:"tags,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasEditorCreateTemplateResultConversionLost prevents recursion during JSON marshaling and unmarshaling.
type aliasEditorCreateTemplateResultConversionLost EditorCreateTemplateResultConversionLost

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *EditorCreateTemplateResultConversionLost) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasEditorCreateTemplateResultConversionLost
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = EditorCreateTemplateResultConversionLost(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v EditorCreateTemplateResultConversionLost) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasEditorCreateTemplateResultConversionLost(v), v.Extra)
}

// EditorCreateTemplateResultConversion defines the API response data: How `html` was converted.
type EditorCreateTemplateResultConversion struct {
	// Normalizer maps to "normalizer": What the normalizer did, as in the HTML conversion.
	Normalizer *EditorConvertHTMLResultNormalizer `json:"normalizer,omitzero"`
	// Lost maps to "lost": Safety net: what the HTML sent has and the HTML saved does not, found by comparing the two.
	Lost *EditorCreateTemplateResultConversionLost `json:"lost,omitzero"`
	// NotKept maps to "notKept": What the drag-and-drop editor cannot hold, so the design leaves it out on purpose.
	NotKept *EditorConvertHTMLResultNotKept `json:"notKept,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasEditorCreateTemplateResultConversion prevents recursion during JSON marshaling and unmarshaling.
type aliasEditorCreateTemplateResultConversion EditorCreateTemplateResultConversion

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *EditorCreateTemplateResultConversion) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasEditorCreateTemplateResultConversion
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = EditorCreateTemplateResultConversion(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v EditorCreateTemplateResultConversion) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasEditorCreateTemplateResultConversion(v), v.Extra)
}

// EditorCreateTemplateResult defines the API response data: Create a drag-and-drop email template.
type EditorCreateTemplateResult struct {
	// ID maps to "id": ID of the created template.
	ID int64 `json:"id"`
	// ThumbnailURL maps to "thumbnailUrl": URL of the template thumbnail.
	ThumbnailURL string `json:"thumbnailUrl,omitzero"`
	// Sender maps to "sender": Sender stored on the template.
	Sender *EmailSenderResult `json:"sender,omitzero"`
	// Conversion maps to "conversion": How `html` was converted.
	Conversion *EditorCreateTemplateResultConversion `json:"conversion,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasEditorCreateTemplateResult prevents recursion during JSON marshaling and unmarshaling.
type aliasEditorCreateTemplateResult EditorCreateTemplateResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *EditorCreateTemplateResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasEditorCreateTemplateResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = EditorCreateTemplateResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v EditorCreateTemplateResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasEditorCreateTemplateResult(v), v.Extra)
}

// EditorUpdateTemplateParams defines the request payload: Only the fields sent are changed; send at least one.
type EditorUpdateTemplateParams struct {
	// Name maps to "name": New name of the template, as shown in the templates list.
	Name string `json:"name,omitzero"`
	// Subject maps to "subject": New subject line of the template.
	Subject string `json:"subject,omitzero"`
	// PreviewText maps to "previewText": New preview text (pre-header) shown next to the subject in the inbox.
	PreviewText string `json:"previewText,omitzero"`
	// SenderID maps to "senderId": ID of a sender of the account (see `GET /senders`)
	SenderID *int64 `json:"senderId,omitzero"`
	// SenderName maps to "senderName": New name shown as the sender.
	SenderName string `json:"senderName,omitzero"`
	// Locale maps to "locale": Locale of the editor for this template.
	Locale string `json:"locale,omitzero"`
	// NewsletterContent maps to "newsletterContent": New design of the template in the drag-and-drop editor format, as returned by the HTML conversion.
	NewsletterContent map[string]any `json:"newsletterContent,omitzero"`
	// HTML maps to "html": Email HTML to save as the template design.
	HTML string `json:"html,omitzero"`
	// Normalize maps to "normalize": Only used with `html`.
	Normalize *bool `json:"normalize,omitzero"`
}

// SMTPTemplateSender holds structured API response data with 3 typed fields.
type SMTPTemplateSender struct {
	// Email maps to "email": From email for the template.
	Email string `json:"email,omitzero"`
	// ID maps to "id": Sender id of the template.
	ID string `json:"id,omitzero"`
	// Name maps to "name": Sender name for the template.
	Name string `json:"name,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasSMTPTemplateSender prevents recursion during JSON marshaling and unmarshaling.
type aliasSMTPTemplateSender SMTPTemplateSender

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *SMTPTemplateSender) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasSMTPTemplateSender
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = SMTPTemplateSender(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v SMTPTemplateSender) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasSMTPTemplateSender(v), v.Extra)
}

// SMTPTemplate defines the API response data: Schema for getSmtpTemplateOverview.
type SMTPTemplate struct {
	// CreatedAt maps to "createdAt": Creation UTC date-time of the template (YYYY-MM-DDTHH:mm:ss.SSSZ)
	CreatedAt string `json:"createdAt"`
	// DOITemplate maps to "doiTemplate": It is true if template is a valid Double opt-in (DOI) template, otherwise it is false.
	DOITemplate bool `json:"doiTemplate,omitzero"`
	// HTMLContent maps to "htmlContent": HTML content of the template.
	HTMLContent string `json:"htmlContent"`
	// ID maps to "id": ID of the template.
	ID int64 `json:"id"`
	// IsActive maps to "isActive": Status of template (true=active, false=inactive)
	IsActive bool `json:"isActive"`
	// ModifiedAt maps to "modifiedAt": Last modification UTC date-time of the template (YYYY-MM-DDTHH:mm:ss.SSSZ)
	ModifiedAt string `json:"modifiedAt"`
	// Name maps to "name": Name of the template.
	Name string `json:"name"`
	// ReplyTo maps to "replyTo": Email defined as the "Reply to" for the template.
	ReplyTo string `json:"replyTo"`
	// Sender holds the "sender" field value.
	Sender SMTPTemplateSender `json:"sender"`
	// Subject maps to "subject": Subject of the template.
	Subject string `json:"subject"`
	// Tag maps to "tag": Tag of the template.
	Tag string `json:"tag"`
	// TestSent maps to "testSent": Status of test sending for the template (true=test email has been sent, false=test email has not been sent)
	TestSent bool `json:"testSent"`
	// ToField maps to "toField": Customisation of the "to" field for the template.
	ToField string `json:"toField"`
	// CustomTemplateID maps to "customTemplateId": Custom template identifier, if one was assigned during template creation.
	CustomTemplateID string `json:"customTemplateId,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasSMTPTemplate prevents recursion during JSON marshaling and unmarshaling.
type aliasSMTPTemplate SMTPTemplate

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *SMTPTemplate) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasSMTPTemplate
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = SMTPTemplate(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v SMTPTemplate) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasSMTPTemplate(v), v.Extra)
}

// EmailListTemplatesResult defines the API response data: Get the list of email templates.
type EmailListTemplatesResult struct {
	// Count maps to "count": Count of transactional email templates.
	Count int64 `json:"count,omitzero"`
	// Templates holds the "templates" field value.
	Templates []SMTPTemplate `json:"templates,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasEmailListTemplatesResult prevents recursion during JSON marshaling and unmarshaling.
type aliasEmailListTemplatesResult EmailListTemplatesResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *EmailListTemplatesResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasEmailListTemplatesResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = EmailListTemplatesResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v EmailListTemplatesResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasEmailListTemplatesResult(v), v.Extra)
}

// EmailCreateTemplateParams defines the request payload: Create an email template.
type EmailCreateTemplateParams struct {
	// AttachmentURL maps to "attachmentUrl": Absolute url of the attachment (**no local file**).
	AttachmentURL string `json:"attachmentUrl,omitzero"`
	// HTMLContent maps to "htmlContent": Body of the message (HTML version).
	HTMLContent string `json:"htmlContent,omitzero"`
	// HTMLURL maps to "htmlUrl": Url which contents the body of the email message.
	HTMLURL string `json:"htmlUrl,omitzero"`
	// IsActive maps to "isActive": Status of template.
	IsActive *bool `json:"isActive,omitzero"`
	// ReplyTo maps to "replyTo": Email on which campaign recipients will be able to reply to.
	ReplyTo string `json:"replyTo,omitzero"`
	// Sender maps to "sender": Sender details including id or email and name (_optional_).
	Sender EmailSender `json:"sender"`
	// Subject maps to "subject": Subject of the template.
	Subject string `json:"subject"`
	// Tag maps to "tag": Tag of the template.
	Tag string `json:"tag,omitzero"`
	// TemplateName maps to "templateName": Name of the template.
	TemplateName string `json:"templateName"`
	// ToField maps to "toField": To personalize the **To** Field.
	ToField string `json:"toField,omitzero"`
}

// EmailUpdateTemplateParams defines the request payload: Update an email template.
type EmailUpdateTemplateParams struct {
	// AttachmentURL maps to "attachmentUrl": Absolute url of the attachment (**no local file**).
	AttachmentURL string `json:"attachmentUrl,omitzero"`
	// HTMLContent maps to "htmlContent": **Required if htmlUrl is empty**.
	HTMLContent string `json:"htmlContent,omitzero"`
	// HTMLURL maps to "htmlUrl": **Required if htmlContent is empty**.
	HTMLURL string `json:"htmlUrl,omitzero"`
	// IsActive maps to "isActive": Status of the template.
	IsActive *bool `json:"isActive,omitzero"`
	// ReplyTo maps to "replyTo": Email on which campaign recipients will be able to reply to.
	ReplyTo string `json:"replyTo,omitzero"`
	// Sender maps to "sender": Sender details including id or email and name (_optional_).
	Sender *EmailSender `json:"sender,omitzero"`
	// Subject maps to "subject": Subject of the email.
	Subject string `json:"subject,omitzero"`
	// Tag maps to "tag": Tag of the template.
	Tag string `json:"tag,omitzero"`
	// TemplateName maps to "templateName": Name of the template.
	TemplateName string `json:"templateName,omitzero"`
	// ToField maps to "toField": To personalize the **To** Field.
	ToField string `json:"toField,omitzero"`
}

// SendSMSParams defines the request payload: Send SMS message asynchronously to a mobile number.
type SendSMSParams struct {
	// OrganisationPrefix maps to "organisationPrefix": A recognizable prefix will ensure your audience knows who you are.
	OrganisationPrefix string `json:"organisationPrefix,omitzero"`
	// Recipient maps to "recipient": Mobile number to send SMS with the country code.
	Recipient string `json:"recipient"`
	// Sender maps to "sender": Name of the sender.
	Sender string `json:"sender"`
	// Tag maps to "tag": Tag of the message.
	Tag json.RawMessage `json:"tag,omitzero"`
	// Type maps to "type": Type of the SMS.
	Type string `json:"type,omitzero"`
	// UnicodeEnabled maps to "unicodeEnabled": Format of the message.
	UnicodeEnabled *bool `json:"unicodeEnabled,omitzero"`
	// WebURL maps to "webUrl": Webhook to call for each event triggered by the message (delivered etc.)
	WebURL string `json:"webUrl,omitzero"`
	// Params maps to "params": Pass the set of attributes to customize the template.
	Params map[string]any `json:"params,omitzero"`
	// TemplateID maps to "templateId": Template ID to send SMS with the template.
	TemplateID *int64 `json:"templateId,omitzero"`
	// Content holds the "content" field value.
	Content json.RawMessage `json:"content,omitzero"`
}

// SMSSendResult defines the API response data: Send SMS message asynchronously to a mobile number.
type SMSSendResult struct {
	// MessageID holds the "messageId" field value.
	MessageID int64 `json:"messageId"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasSMSSendResult prevents recursion during JSON marshaling and unmarshaling.
type aliasSMSSendResult SMSSendResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *SMSSendResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasSMSSendResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = SMSSendResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v SMSSendResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasSMSSendResult(v), v.Extra)
}

// SMSSendAsyncResult defines the API response data: Send SMS message to a mobile number.
type SMSSendAsyncResult struct {
	// MessageID holds the "messageId" field value.
	MessageID int64 `json:"messageId"`
	// Reference holds the "reference" field value.
	Reference string `json:"reference"`
	// RemainingCredits maps to "remainingCredits": Remaining SMS credits of the user.
	RemainingCredits Decimal `json:"remainingCredits,omitzero"`
	// SMSCount maps to "smsCount": Count of SMS's to send multiple text messages.
	SMSCount int64 `json:"smsCount,omitzero"`
	// UsedCredits maps to "usedCredits": SMS credits used per text message.
	UsedCredits Decimal `json:"usedCredits,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasSMSSendAsyncResult prevents recursion during JSON marshaling and unmarshaling.
type aliasSMSSendAsyncResult SMSSendAsyncResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *SMSSendAsyncResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasSMSSendAsyncResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = SMSSendAsyncResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v SMSSendAsyncResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasSMSSendAsyncResult(v), v.Extra)
}

// SMSGetAggregatedReportResult defines the API response data: Get your SMS activity aggregated over a period of time.
type SMSGetAggregatedReportResult struct {
	// Accepted maps to "accepted": Number of accepted SMS for the timeframe.
	Accepted int64 `json:"accepted,omitzero"`
	// Blocked maps to "blocked": Number of blocked contact for the timeframe.
	Blocked int64 `json:"blocked,omitzero"`
	// Delivered maps to "delivered": Number of delivered SMS for the timeframe.
	Delivered int64 `json:"delivered,omitzero"`
	// HardBounces maps to "hardBounces": Number of hardbounces for the timeframe.
	HardBounces int64 `json:"hardBounces,omitzero"`
	// Range maps to "range": Time frame of the report.
	Range string `json:"range,omitzero"`
	// Rejected maps to "rejected": Number of rejected SMS for the timeframe.
	Rejected int64 `json:"rejected,omitzero"`
	// Replied maps to "replied": Number of answered SMS for the timeframe.
	Replied int64 `json:"replied,omitzero"`
	// Requests maps to "requests": Number of requests for the timeframe.
	Requests int64 `json:"requests,omitzero"`
	// Skipped maps to "skipped": Number of skipped SMS for the timeframe.
	Skipped int64 `json:"skipped,omitzero"`
	// SoftBounces maps to "softBounces": Number of softbounces for the timeframe.
	SoftBounces int64 `json:"softBounces,omitzero"`
	// Unsubscribed maps to "unsubscribed": Number of unsubscription for the timeframe.
	Unsubscribed int64 `json:"unsubscribed,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasSMSGetAggregatedReportResult prevents recursion during JSON marshaling and unmarshaling.
type aliasSMSGetAggregatedReportResult SMSGetAggregatedReportResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *SMSGetAggregatedReportResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasSMSGetAggregatedReportResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = SMSGetAggregatedReportResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v SMSGetAggregatedReportResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasSMSGetAggregatedReportResult(v), v.Extra)
}

// SMSListEventsResultEventItem holds structured API response data with 7 typed fields.
type SMSListEventsResultEventItem struct {
	// Date maps to "date": UTC date-time on which the event has been generated.
	Date string `json:"date,omitzero"`
	// Event maps to "event": Event which occurred.
	Event string `json:"event,omitzero"`
	// MessageID maps to "messageId": Message ID which generated the event.
	MessageID string `json:"messageId,omitzero"`
	// PhoneNumber maps to "phoneNumber": Phone number which has generated the event.
	PhoneNumber string `json:"phoneNumber,omitzero"`
	// Reason maps to "reason": Reason of bounce (only available if the event is hardbounce or softbounce)
	Reason string `json:"reason,omitzero"`
	// Reply holds the "reply" field value.
	Reply string `json:"reply,omitzero"`
	// Tag maps to "tag": Tag of the SMS which generated the event.
	Tag string `json:"tag,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasSMSListEventsResultEventItem prevents recursion during JSON marshaling and unmarshaling.
type aliasSMSListEventsResultEventItem SMSListEventsResultEventItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *SMSListEventsResultEventItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasSMSListEventsResultEventItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = SMSListEventsResultEventItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v SMSListEventsResultEventItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasSMSListEventsResultEventItem(v), v.Extra)
}

// SMSListEventsResult defines the API response data: Get all your SMS activity (unaggregated events)
type SMSListEventsResult struct {
	// Events holds the "events" field value.
	Events []SMSListEventsResultEventItem `json:"events,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasSMSListEventsResult prevents recursion during JSON marshaling and unmarshaling.
type aliasSMSListEventsResult SMSListEventsResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *SMSListEventsResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasSMSListEventsResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = SMSListEventsResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v SMSListEventsResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasSMSListEventsResult(v), v.Extra)
}

// SMSListReportsResultReportItem holds structured API response data with 11 typed fields.
type SMSListReportsResultReportItem struct {
	// Accepted maps to "accepted": Number of accepted SMS for the date.
	Accepted int64 `json:"accepted,omitzero"`
	// Blocked maps to "blocked": Number of blocked contact for the date.
	Blocked int64 `json:"blocked,omitzero"`
	// Date maps to "date": Date for which statistics are retrieved.
	Date string `json:"date,omitzero"`
	// Delivered maps to "delivered": Number of delivered SMS for the date.
	Delivered int64 `json:"delivered,omitzero"`
	// HardBounces maps to "hardBounces": Number of hardbounces for the date.
	HardBounces int64 `json:"hardBounces,omitzero"`
	// Rejected maps to "rejected": Number of rejected SMS for the date.
	Rejected int64 `json:"rejected,omitzero"`
	// Replied maps to "replied": Number of answered SMS for the date.
	Replied int64 `json:"replied,omitzero"`
	// Requests maps to "requests": Number of requests for the date.
	Requests int64 `json:"requests,omitzero"`
	// Skipped maps to "skipped": Number of skipped SMS for the date.
	Skipped int64 `json:"skipped,omitzero"`
	// SoftBounces maps to "softBounces": Number of softbounces for the date.
	SoftBounces int64 `json:"softBounces,omitzero"`
	// Unsubscribed maps to "unsubscribed": Number of unsubscription for the date.
	Unsubscribed int64 `json:"unsubscribed,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasSMSListReportsResultReportItem prevents recursion during JSON marshaling and unmarshaling.
type aliasSMSListReportsResultReportItem SMSListReportsResultReportItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *SMSListReportsResultReportItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasSMSListReportsResultReportItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = SMSListReportsResultReportItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v SMSListReportsResultReportItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasSMSListReportsResultReportItem(v), v.Extra)
}

// SMSListReportsResult defines the API response data: Get your SMS activity aggregated per day.
type SMSListReportsResult struct {
	// Reports holds the "reports" field value.
	Reports []SMSListReportsResultReportItem `json:"reports,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasSMSListReportsResult prevents recursion during JSON marshaling and unmarshaling.
type aliasSMSListReportsResult SMSListReportsResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *SMSListReportsResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasSMSListReportsResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = SMSListReportsResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v SMSListReportsResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasSMSListReportsResult(v), v.Extra)
}

// SMSTemplateListResultTemplateItemCompliance defines the API response data: Manage US compliance.
type SMSTemplateListResultTemplateItemCompliance struct {
	// ComplianceToggle maps to "compliance_toggle": US compliance is enabled.
	ComplianceToggle bool `json:"compliance_toggle,omitzero"`
	// OrganisationPrefix maps to "organisation_prefix": A recognizable prefix will ensure your audience knows who you are.
	OrganisationPrefix string `json:"organisation_prefix,omitzero"`
	// StopKeyword maps to "stop_keyword": Instructions to unsubscribe from future communications.
	StopKeyword string `json:"stop_keyword,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasSMSTemplateListResultTemplateItemCompliance prevents recursion during JSON marshaling and unmarshaling.
type aliasSMSTemplateListResultTemplateItemCompliance SMSTemplateListResultTemplateItemCompliance

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *SMSTemplateListResultTemplateItemCompliance) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasSMSTemplateListResultTemplateItemCompliance
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = SMSTemplateListResultTemplateItemCompliance(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v SMSTemplateListResultTemplateItemCompliance) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasSMSTemplateListResultTemplateItemCompliance(v), v.Extra)
}

// SMSTemplateListResultTemplateItem holds structured API response data with 12 typed fields.
type SMSTemplateListResultTemplateItem struct {
	// ID maps to "id": ID of the template.
	ID int64 `json:"id,omitzero"`
	// Name maps to "name": Name of the template.
	Name string `json:"name,omitzero"`
	// ShortURLEnabled maps to "short_url_enabled": URL shortening is enabled.
	ShortURLEnabled bool `json:"short_url_enabled,omitzero"`
	// Message maps to "message": message content for the sms.
	Message string `json:"message,omitzero"`
	// Compliance maps to "compliance": Manage US compliance.
	Compliance *SMSTemplateListResultTemplateItemCompliance `json:"compliance,omitzero"`
	// Encryption maps to "encryption": Enable Unicode encryption.
	Encryption bool `json:"encryption,omitzero"`
	// UnicodeSMS maps to "unicode_sms": Support unicode characters in the sms.
	UnicodeSMS bool `json:"unicode_sms,omitzero"`
	// MediaFile maps to "media_file": file name of the media.
	MediaFile string `json:"media_file,omitzero"`
	// MediaFileSize maps to "media_file_size": file size in bytes.
	MediaFileSize string `json:"media_file_size,omitzero"`
	// MediaURL maps to "media_url": URL of the image.
	MediaURL string `json:"media_url,omitzero"`
	// CreatedAt maps to "createdAt": Creation UTC date-time of the template (YYYY-MM-DDTHH:mm:ss.SSSZ)
	CreatedAt string `json:"createdAt,omitzero"`
	// UpdatedAt maps to "updatedAt": Creation UTC date-time of the template (YYYY-MM-DDTHH:mm:ss.SSSZ)
	UpdatedAt string `json:"updatedAt,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasSMSTemplateListResultTemplateItem prevents recursion during JSON marshaling and unmarshaling.
type aliasSMSTemplateListResultTemplateItem SMSTemplateListResultTemplateItem

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *SMSTemplateListResultTemplateItem) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasSMSTemplateListResultTemplateItem
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = SMSTemplateListResultTemplateItem(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v SMSTemplateListResultTemplateItem) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasSMSTemplateListResultTemplateItem(v), v.Extra)
}

// SMSTemplateListResult defines the API response data: Return all your created SMS templates.
type SMSTemplateListResult struct {
	// Count maps to "count": Count of transactional sms templates.
	Count int64 `json:"count,omitzero"`
	// Templates holds the "templates" field value.
	Templates []SMSTemplateListResultTemplateItem `json:"templates,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the Brevo API.
	Extra map[string]json.RawMessage `json:"-"`
}

// aliasSMSTemplateListResult prevents recursion during JSON marshaling and unmarshaling.
type aliasSMSTemplateListResult SMSTemplateListResult

// UnmarshalJSON decodes JSON data into v, treating JSON null as a no-op and
// preserving any unknown top-level keys in Extra.
func (v *SMSTemplateListResult) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias aliasSMSTemplateListResult
	if err := unmarshalWithExtra(data, &alias, &v.Extra); err != nil {
		return err
	}
	extra := v.Extra
	*v = SMSTemplateListResult(alias)
	v.Extra = extra
	return nil
}

// MarshalJSON encodes v merged with any unknown fields preserved in Extra.
func (v SMSTemplateListResult) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(aliasSMSTemplateListResult(v), v.Extra)
}
