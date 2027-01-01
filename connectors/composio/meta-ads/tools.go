package metaads

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
)

// Tool slug constants for the Meta Ads toolkit.
const (
	// SlugAcceptAdAccountCustomAudienceTerms is the Composio tool slug for Accept Ad Account Custom Audience Terms.
	SlugAcceptAdAccountCustomAudienceTerms = "METAADS_ACCEPT_AD_ACCOUNT_CUSTOM_AUDIENCE_TERMS"
	// SlugAcceptBusinessPixelTOS is the Composio tool slug for Accept Business Pixel Tos.
	SlugAcceptBusinessPixelTOS = "METAADS_ACCEPT_BUSINESS_PIXEL_TOS"
	// SlugAddBusinessPhoneNumbers is the Composio tool slug for Add Business Phone Numbers.
	SlugAddBusinessPhoneNumbers = "METAADS_ADD_BUSINESS_PHONE_NUMBERS"
	// SlugApplyAdAccountRecommendations is the Composio tool slug for Apply Ad Account Recommendations.
	SlugApplyAdAccountRecommendations = "METAADS_APPLY_AD_ACCOUNT_RECOMMENDATIONS"
	// SlugAssignAdAccountAgencies is the Composio tool slug for Assign Ad Account Agencies.
	SlugAssignAdAccountAgencies = "METAADS_ASSIGN_AD_ACCOUNT_AGENCIES"
	// SlugAssignAdAccountAssignedUsers is the Composio tool slug for Assign Ad Account Assigned Users.
	SlugAssignAdAccountAssignedUsers = "METAADS_ASSIGN_AD_ACCOUNT_ASSIGNED_USERS"
	// SlugAssignAdObjectLabels is the Composio tool slug for Assign Ad Object Labels.
	SlugAssignAdObjectLabels = "METAADS_ASSIGN_AD_OBJECT_LABELS"
	// SlugAssignAdVideoCollaborators is the Composio tool slug for Assign Ad Video Collaborators.
	SlugAssignAdVideoCollaborators = "METAADS_ASSIGN_AD_VIDEO_COLLABORATORS"
	// SlugAssignPixelAgencies is the Composio tool slug for Assign Pixel Agencies.
	SlugAssignPixelAgencies = "METAADS_ASSIGN_PIXEL_AGENCIES"
	// SlugAssignPixelAssignedUsers is the Composio tool slug for Assign Pixel Assigned Users.
	SlugAssignPixelAssignedUsers = "METAADS_ASSIGN_PIXEL_ASSIGNED_USERS"
	// SlugAssociateBusinessClientApps is the Composio tool slug for Associate Business Client Apps.
	SlugAssociateBusinessClientApps = "METAADS_ASSOCIATE_BUSINESS_CLIENT_APPS"
	// SlugBrowseAdAccountTargetingOptions is the Composio tool slug for Browse Ad Account Targeting Options.
	SlugBrowseAdAccountTargetingOptions = "METAADS_BROWSE_AD_ACCOUNT_TARGETING_OPTIONS"
	// SlugClaimBusinessCustomConversions is the Composio tool slug for Claim Business Custom Conversions.
	SlugClaimBusinessCustomConversions = "METAADS_CLAIM_BUSINESS_CUSTOM_CONVERSIONS"
	// SlugClaimBusinessOwnedAdAccounts is the Composio tool slug for Claim Business Owned Ad Accounts.
	SlugClaimBusinessOwnedAdAccounts = "METAADS_CLAIM_BUSINESS_OWNED_AD_ACCOUNTS"
	// SlugClaimBusinessOwnedApps is the Composio tool slug for Claim Business Owned Apps.
	SlugClaimBusinessOwnedApps = "METAADS_CLAIM_BUSINESS_OWNED_APPS"
	// SlugClaimBusinessOwnedPages is the Composio tool slug for Claim Business Owned Pages.
	SlugClaimBusinessOwnedPages = "METAADS_CLAIM_BUSINESS_OWNED_PAGES"
	// SlugCopyAdObject is the Composio tool slug for Copy Ad Object.
	SlugCopyAdObject = "METAADS_COPY_AD_OBJECT"
	// SlugCreateAd is the Composio tool slug for Create Ad.
	SlugCreateAd = "METAADS_CREATE_AD"
	// SlugCreateAdAccountAdPlacePageSets is the Composio tool slug for Create Ad Account Ad Place Page Sets.
	SlugCreateAdAccountAdPlacePageSets = "METAADS_CREATE_AD_ACCOUNT_AD_PLACE_PAGE_SETS"
	// SlugCreateAdAccountAdPlacePageSetsAsync is the Composio tool slug for Create Ad Account Ad Place Page Sets Async.
	SlugCreateAdAccountAdPlacePageSetsAsync = "METAADS_CREATE_AD_ACCOUNT_AD_PLACE_PAGE_SETS_ASYNC"
	// SlugCreateAdAccountAsyncCreatives is the Composio tool slug for Create Ad Account Async Creatives.
	SlugCreateAdAccountAsyncCreatives = "METAADS_CREATE_AD_ACCOUNT_ASYNC_CREATIVES"
	// SlugCreateAdAccountBlockListDrafts is the Composio tool slug for Create Ad Account Block List Drafts.
	SlugCreateAdAccountBlockListDrafts = "METAADS_CREATE_AD_ACCOUNT_BLOCK_LIST_DRAFTS"
	// SlugCreateAdAccountLabels is the Composio tool slug for Create Ad Account Labels.
	SlugCreateAdAccountLabels = "METAADS_CREATE_AD_ACCOUNT_LABELS"
	// SlugCreateAdAccountMessageCampaign is the Composio tool slug for Create Ad Account Message Campaign.
	SlugCreateAdAccountMessageCampaign = "METAADS_CREATE_AD_ACCOUNT_MESSAGE_CAMPAIGN"
	// SlugCreateAdAccountMessages is the Composio tool slug for Create Ad Account Messages.
	SlugCreateAdAccountMessages = "METAADS_CREATE_AD_ACCOUNT_MESSAGES"
	// SlugCreateAdAccountPixels is the Composio tool slug for Create Ad Account Pixels.
	SlugCreateAdAccountPixels = "METAADS_CREATE_AD_ACCOUNT_PIXELS"
	// SlugCreateAdAccountPlayables is the Composio tool slug for Create Ad Account Playables.
	SlugCreateAdAccountPlayables = "METAADS_CREATE_AD_ACCOUNT_PLAYABLES"
	// SlugCreateAdAccountProductAudiences is the Composio tool slug for Create Ad Account Product Audiences.
	SlugCreateAdAccountProductAudiences = "METAADS_CREATE_AD_ACCOUNT_PRODUCT_AUDIENCES"
	// SlugCreateAdAccountPublisherBlockLists is the Composio tool slug for Create Ad Account Publisher Block Lists.
	SlugCreateAdAccountPublisherBlockLists = "METAADS_CREATE_AD_ACCOUNT_PUBLISHER_BLOCK_LISTS"
	// SlugCreateAdAccountReachFrequencyPredictions is the Composio tool slug for Create Ad Account Reach Frequency Predictions.
	SlugCreateAdAccountReachFrequencyPredictions = "METAADS_CREATE_AD_ACCOUNT_REACH_FREQUENCY_PREDICTIONS"
	// SlugCreateAdAccountRules is the Composio tool slug for Create Ad Account Rules.
	SlugCreateAdAccountRules = "METAADS_CREATE_AD_ACCOUNT_RULES"
	// SlugCreateAdAccountValueRuleSet is the Composio tool slug for Create Ad Account Value Rule Set.
	SlugCreateAdAccountValueRuleSet = "METAADS_CREATE_AD_ACCOUNT_VALUE_RULE_SET"
	// SlugCreateAdCreative is the Composio tool slug for Create Ad Creative.
	SlugCreateAdCreative = "METAADS_CREATE_AD_CREATIVE"
	// SlugCreateAdObjectBudgetSchedule is the Composio tool slug for Create Ad Object Budget Schedule.
	SlugCreateAdObjectBudgetSchedule = "METAADS_CREATE_AD_OBJECT_BUDGET_SCHEDULE"
	// SlugCreateAdSet is the Composio tool slug for Create Ad Set.
	SlugCreateAdSet = "METAADS_CREATE_AD_SET"
	// SlugCreateAdStudy is the Composio tool slug for Create Ad Study.
	SlugCreateAdStudy = "METAADS_CREATE_AD_STUDY"
	// SlugCreateAdVideo is the Composio tool slug for Create Ad Video.
	SlugCreateAdVideo = "METAADS_CREATE_AD_VIDEO"
	// SlugCreateAdVideoComments is the Composio tool slug for Create Ad Video Comments.
	SlugCreateAdVideoComments = "METAADS_CREATE_AD_VIDEO_COMMENTS"
	// SlugCreateAdVideoPolls is the Composio tool slug for Create Ad Video Polls.
	SlugCreateAdVideoPolls = "METAADS_CREATE_AD_VIDEO_POLLS"
	// SlugCreateBusinessAdAccount is the Composio tool slug for Create Business Ad Account.
	SlugCreateBusinessAdAccount = "METAADS_CREATE_BUSINESS_AD_ACCOUNT"
	// SlugCreateBusinessAdsDataset is the Composio tool slug for Create Business Ads Dataset.
	SlugCreateBusinessAdsDataset = "METAADS_CREATE_BUSINESS_ADS_DATASET"
	// SlugCreateBusinessAudienceNetworkApplication is the Composio tool slug for Create Business Audience Network Application.
	SlugCreateBusinessAudienceNetworkApplication = "METAADS_CREATE_BUSINESS_AUDIENCE_NETWORK_APPLICATION"
	// SlugCreateBusinessBlockListDrafts is the Composio tool slug for Create Business Block List Drafts.
	SlugCreateBusinessBlockListDrafts = "METAADS_CREATE_BUSINESS_BLOCK_LIST_DRAFTS"
	// SlugCreateBusinessCreativeFolders is the Composio tool slug for Create Business Creative Folders.
	SlugCreateBusinessCreativeFolders = "METAADS_CREATE_BUSINESS_CREATIVE_FOLDERS"
	// SlugCreateBusinessEventSourceGroups is the Composio tool slug for Create Business Event Source Groups.
	SlugCreateBusinessEventSourceGroups = "METAADS_CREATE_BUSINESS_EVENT_SOURCE_GROUPS"
	// SlugCreateBusinessManagedBusinesses is the Composio tool slug for Create Business Managed Businesses.
	SlugCreateBusinessManagedBusinesses = "METAADS_CREATE_BUSINESS_MANAGED_BUSINESSES"
	// SlugCreateBusinessManagedPartnerBusinesses is the Composio tool slug for Create Business Managed Partner Businesses.
	SlugCreateBusinessManagedPartnerBusinesses = "METAADS_CREATE_BUSINESS_MANAGED_PARTNER_BUSINESSES"
	// SlugCreateBusinessOwnedBusinesses is the Composio tool slug for Create Business Owned Businesses.
	SlugCreateBusinessOwnedBusinesses = "METAADS_CREATE_BUSINESS_OWNED_BUSINESSES"
	// SlugCreateBusinessOwnedProductCatalogs is the Composio tool slug for Create Business Owned Product Catalogs.
	SlugCreateBusinessOwnedProductCatalogs = "METAADS_CREATE_BUSINESS_OWNED_PRODUCT_CATALOGS"
	// SlugCreateBusinessPixels is the Composio tool slug for Create Business Pixels.
	SlugCreateBusinessPixels = "METAADS_CREATE_BUSINESS_PIXELS"
	// SlugCreateBusinessSystemUser is the Composio tool slug for Create Business System User.
	SlugCreateBusinessSystemUser = "METAADS_CREATE_BUSINESS_SYSTEM_USER"
	// SlugCreateBusinessUser is the Composio tool slug for Create Business User.
	SlugCreateBusinessUser = "METAADS_CREATE_BUSINESS_USER"
	// SlugCreateCampaign is the Composio tool slug for Create Campaign.
	SlugCreateCampaign = "METAADS_CREATE_CAMPAIGN"
	// SlugCreateCatalogProductSet is the Composio tool slug for Create Catalog Product Set.
	SlugCreateCatalogProductSet = "METAADS_CREATE_CATALOG_PRODUCT_SET"
	// SlugCreateCustomAudience is the Composio tool slug for Create Custom Audience.
	SlugCreateCustomAudience = "METAADS_CREATE_CUSTOM_AUDIENCE"
	// SlugCreateCustomConversion is the Composio tool slug for Create Custom Conversion.
	SlugCreateCustomConversion = "METAADS_CREATE_CUSTOM_CONVERSION"
	// SlugCreateLeadForm is the Composio tool slug for Create Lead Form.
	SlugCreateLeadForm = "METAADS_CREATE_LEAD_FORM"
	// SlugCreateTestLead is the Composio tool slug for Create Test Lead.
	SlugCreateTestLead = "METAADS_CREATE_TEST_LEAD"
	// SlugCreateUserBusinesses is the Composio tool slug for Create User Businesses.
	SlugCreateUserBusinesses = "METAADS_CREATE_USER_BUSINESSES"
	// SlugCreateUserPage is the Composio tool slug for Create User Page.
	SlugCreateUserPage = "METAADS_CREATE_USER_PAGE"
	// SlugDeleteAdAccountCampaigns is the Composio tool slug for Delete Ad Account Campaigns.
	SlugDeleteAdAccountCampaigns = "METAADS_DELETE_AD_ACCOUNT_CAMPAIGNS"
	// SlugDeleteAdAccountVideos is the Composio tool slug for Delete Ad Account Videos.
	SlugDeleteAdAccountVideos = "METAADS_DELETE_AD_ACCOUNT_VIDEOS"
	// SlugDeleteAdImage is the Composio tool slug for Delete Ad Image.
	SlugDeleteAdImage = "METAADS_DELETE_AD_IMAGE"
	// SlugDeleteAdObject is the Composio tool slug for Delete Ad Object.
	SlugDeleteAdObject = "METAADS_DELETE_AD_OBJECT"
	// SlugDeleteAdVideo is the Composio tool slug for Delete Ad Video.
	SlugDeleteAdVideo = "METAADS_DELETE_AD_VIDEO"
	// SlugDeleteBusinessUser is the Composio tool slug for Delete Business User.
	SlugDeleteBusinessUser = "METAADS_DELETE_BUSINESS_USER"
	// SlugDeleteCampaign is the Composio tool slug for Delete Campaign.
	SlugDeleteCampaign = "METAADS_DELETE_CAMPAIGN"
	// SlugDeleteChildBusiness is the Composio tool slug for Delete Child Business.
	SlugDeleteChildBusiness = "METAADS_DELETE_CHILD_BUSINESS"
	// SlugDeleteCustomAudience is the Composio tool slug for Delete Custom Audience.
	SlugDeleteCustomAudience = "METAADS_DELETE_CUSTOM_AUDIENCE"
	// SlugDeleteCustomConversion is the Composio tool slug for Delete Custom Conversion.
	SlugDeleteCustomConversion = "METAADS_DELETE_CUSTOM_CONVERSION"
	// SlugDeleteLead is the Composio tool slug for Delete Lead.
	SlugDeleteLead = "METAADS_DELETE_LEAD"
	// SlugDeleteManagedPartnerBusiness is the Composio tool slug for Delete Managed Partner Business.
	SlugDeleteManagedPartnerBusiness = "METAADS_DELETE_MANAGED_PARTNER_BUSINESS"
	// SlugEstimateAdAccountMessageDelivery is the Composio tool slug for Estimate Ad Account Message Delivery.
	SlugEstimateAdAccountMessageDelivery = "METAADS_ESTIMATE_AD_ACCOUNT_MESSAGE_DELIVERY"
	// SlugEstimateAdDelivery is the Composio tool slug for Estimate Ad Delivery.
	SlugEstimateAdDelivery = "METAADS_ESTIMATE_AD_DELIVERY"
	// SlugEstimateAdSetDelivery is the Composio tool slug for Estimate Ad Set Delivery.
	SlugEstimateAdSetDelivery = "METAADS_ESTIMATE_AD_SET_DELIVERY"
	// SlugEstimateAdSetMessageDelivery is the Composio tool slug for Estimate Ad Set Message Delivery.
	SlugEstimateAdSetMessageDelivery = "METAADS_ESTIMATE_AD_SET_MESSAGE_DELIVERY"
	// SlugEstimateTargetingReach is the Composio tool slug for Estimate Targeting Reach.
	SlugEstimateTargetingReach = "METAADS_ESTIMATE_TARGETING_REACH"
	// SlugFindAdAccountDeprecatedTargetingAdSets is the Composio tool slug for Find Ad Account Deprecated Targeting Ad Sets.
	SlugFindAdAccountDeprecatedTargetingAdSets = "METAADS_FIND_AD_ACCOUNT_DEPRECATED_TARGETING_AD_SETS"
	// SlugFindAdAccountMatchedSearchApplications is the Composio tool slug for Find Ad Account Matched Search Applications.
	SlugFindAdAccountMatchedSearchApplications = "METAADS_FIND_AD_ACCOUNT_MATCHED_SEARCH_APPLICATIONS"
	// SlugFindAdObjectsByLabels is the Composio tool slug for Find Ad Objects By Labels.
	SlugFindAdObjectsByLabels = "METAADS_FIND_AD_OBJECTS_BY_LABELS"
	// SlugGenerateAdPreviews is the Composio tool slug for Generate Ad Previews.
	SlugGenerateAdPreviews = "METAADS_GENERATE_AD_PREVIEWS"
	// SlugGetAdAccountAdSavedKeywords is the Composio tool slug for Get Ad Account Ad Saved Keywords.
	SlugGetAdAccountAdSavedKeywords = "METAADS_GET_AD_ACCOUNT_AD_SAVED_KEYWORDS"
	// SlugGetAdAccountAdsVolume is the Composio tool slug for Get Ad Account Ads Volume.
	SlugGetAdAccountAdsVolume = "METAADS_GET_AD_ACCOUNT_ADS_VOLUME"
	// SlugGetAdAccountAffectedAdSets is the Composio tool slug for Get Ad Account Affectedadsets.
	SlugGetAdAccountAffectedAdSets = "METAADS_GET_AD_ACCOUNT_AFFECTEDADSETS"
	// SlugGetAdAccountAsyncRequests is the Composio tool slug for Get Ad Account Async Requests.
	SlugGetAdAccountAsyncRequests = "METAADS_GET_AD_ACCOUNT_ASYNC_REQUESTS"
	// SlugGetAdAccountAudienceFunnel is the Composio tool slug for Get Ad Account Audience Funnel.
	SlugGetAdAccountAudienceFunnel = "METAADS_GET_AD_ACCOUNT_AUDIENCE_FUNNEL"
	// SlugGetAdAccountControls is the Composio tool slug for Get Ad Account Account Controls.
	SlugGetAdAccountControls = "METAADS_GET_AD_ACCOUNT_ACCOUNT_CONTROLS"
	// SlugGetAdAccountCustomAudienceTerms is the Composio tool slug for Get Ad Account Custom Audience Terms.
	SlugGetAdAccountCustomAudienceTerms = "METAADS_GET_AD_ACCOUNT_CUSTOM_AUDIENCE_TERMS"
	// SlugGetAdAccountDSARecommendations is the Composio tool slug for Get Ad Account Dsa Recommendations.
	SlugGetAdAccountDSARecommendations = "METAADS_GET_AD_ACCOUNT_DSA_RECOMMENDATIONS"
	// SlugGetAdAccountIOSFourteenCampaignLimits is the Composio tool slug for Get Ad Account Ios Fourteen Campaign Limits.
	SlugGetAdAccountIOSFourteenCampaignLimits = "METAADS_GET_AD_ACCOUNT_IOS_FOURTEEN_CAMPAIGN_LIMITS"
	// SlugGetAdAccountInstagramAccountsWithIABP is the Composio tool slug for Get Ad Account Instagram Accounts With Iabp.
	SlugGetAdAccountInstagramAccountsWithIABP = "METAADS_GET_AD_ACCOUNT_INSTAGRAM_ACCOUNTS_WITH_IABP"
	// SlugGetAdAccountMCMEConversions is the Composio tool slug for Get Ad Account Mcme Conversions.
	SlugGetAdAccountMCMEConversions = "METAADS_GET_AD_ACCOUNT_MCME_CONVERSIONS"
	// SlugGetAdAccountMaxBid is the Composio tool slug for Get Ad Account Max Bid.
	SlugGetAdAccountMaxBid = "METAADS_GET_AD_ACCOUNT_MAX_BID"
	// SlugGetAdAccountMinimumBudgets is the Composio tool slug for Get Ad Account Minimum Budgets.
	SlugGetAdAccountMinimumBudgets = "METAADS_GET_AD_ACCOUNT_MINIMUM_BUDGETS"
	// SlugGetAdAccountReachFrequencyPredictions is the Composio tool slug for Get Ad Account Reach Frequency Predictions.
	SlugGetAdAccountReachFrequencyPredictions = "METAADS_GET_AD_ACCOUNT_REACH_FREQUENCY_PREDICTIONS"
	// SlugGetAdAccountRuleHistory is the Composio tool slug for Get Ad Account Rule History.
	SlugGetAdAccountRuleHistory = "METAADS_GET_AD_ACCOUNT_RULE_HISTORY"
	// SlugGetAdAccountTargetingSentences is the Composio tool slug for Get Ad Account Targeting Sentences.
	SlugGetAdAccountTargetingSentences = "METAADS_GET_AD_ACCOUNT_TARGETING_SENTENCES"
	// SlugGetAdAccountTracking is the Composio tool slug for Get Ad Account Tracking.
	SlugGetAdAccountTracking = "METAADS_GET_AD_ACCOUNT_TRACKING"
	// SlugGetAdAccountValueRuleSet is the Composio tool slug for Get Ad Account Value Rule Set.
	SlugGetAdAccountValueRuleSet = "METAADS_GET_AD_ACCOUNT_VALUE_RULE_SET"
	// SlugGetAdAccounts is the Composio tool slug for Get Ad Accounts.
	SlugGetAdAccounts = "METAADS_GET_AD_ACCOUNTS"
	// SlugGetAdCreative is the Composio tool slug for Get Ad Creative.
	SlugGetAdCreative = "METAADS_GET_AD_CREATIVE"
	// SlugGetAdObjectTargetingSentences is the Composio tool slug for Get Ad Object Targeting Sentences.
	SlugGetAdObjectTargetingSentences = "METAADS_GET_AD_OBJECT_TARGETING_SENTENCES"
	// SlugGetAdPreview is the Composio tool slug for Get Ad Preview.
	SlugGetAdPreview = "METAADS_GET_AD_PREVIEW"
	// SlugGetAdSetAsyncAdRequests is the Composio tool slug for Get Ad Set Async Ad Requests.
	SlugGetAdSetAsyncAdRequests = "METAADS_GET_AD_SET_ASYNC_AD_REQUESTS"
	// SlugGetAdStudy is the Composio tool slug for Get Ad Study.
	SlugGetAdStudy = "METAADS_GET_AD_STUDY"
	// SlugGetAdVideoBoostAdsList is the Composio tool slug for Get Ad Video Boost Ads List.
	SlugGetAdVideoBoostAdsList = "METAADS_GET_AD_VIDEO_BOOST_ADS_LIST"
	// SlugGetAdVideoCaptions is the Composio tool slug for Get Ad Video Captions.
	SlugGetAdVideoCaptions = "METAADS_GET_AD_VIDEO_CAPTIONS"
	// SlugGetAdVideoCrosspostSharedPages is the Composio tool slug for Get Ad Video Crosspost Shared Pages.
	SlugGetAdVideoCrosspostSharedPages = "METAADS_GET_AD_VIDEO_CROSSPOST_SHARED_PAGES"
	// SlugGetAdVideoInsights is the Composio tool slug for Get Ad Video Insights.
	SlugGetAdVideoInsights = "METAADS_GET_AD_VIDEO_INSIGHTS"
	// SlugGetAdVideoLikes is the Composio tool slug for Get Ad Video Likes.
	SlugGetAdVideoLikes = "METAADS_GET_AD_VIDEO_LIKES"
	// SlugGetAdVideoPollSettings is the Composio tool slug for Get Ad Video Poll Settings.
	SlugGetAdVideoPollSettings = "METAADS_GET_AD_VIDEO_POLL_SETTINGS"
	// SlugGetAdVideoPolls is the Composio tool slug for Get Ad Video Polls.
	SlugGetAdVideoPolls = "METAADS_GET_AD_VIDEO_POLLS"
	// SlugGetAdVideoSponsorTags is the Composio tool slug for Get Ad Video Sponsor Tags.
	SlugGetAdVideoSponsorTags = "METAADS_GET_AD_VIDEO_SPONSOR_TAGS"
	// SlugGetBusinessAdAccountInfos is the Composio tool slug for Get Business Ad Account Infos.
	SlugGetBusinessAdAccountInfos = "METAADS_GET_BUSINESS_AD_ACCOUNT_INFOS"
	// SlugGetBusinessAdCustomDerivedMetrics is the Composio tool slug for Get Business Ad Custom Derived Metrics.
	SlugGetBusinessAdCustomDerivedMetrics = "METAADS_GET_BUSINESS_AD_CUSTOM_DERIVED_METRICS"
	// SlugGetBusinessAdsDataset is the Composio tool slug for Get Business Ads Dataset.
	SlugGetBusinessAdsDataset = "METAADS_GET_BUSINESS_ADS_DATASET"
	// SlugGetBusinessAdsReportingMMMReports is the Composio tool slug for Get Business Ads Reporting Mmm Reports.
	SlugGetBusinessAdsReportingMMMReports = "METAADS_GET_BUSINESS_ADS_REPORTING_MMM_REPORTS"
	// SlugGetBusinessAdsReportingMMMSchedulers is the Composio tool slug for Get Business Ads Reporting Mmm Schedulers.
	SlugGetBusinessAdsReportingMMMSchedulers = "METAADS_GET_BUSINESS_ADS_REPORTING_MMM_SCHEDULERS"
	// SlugGetBusinessAudienceNetworkPlacements is the Composio tool slug for Get Business Audience Network Placements.
	SlugGetBusinessAudienceNetworkPlacements = "METAADS_GET_BUSINESS_AUDIENCE_NETWORK_PLACEMENTS"
	// SlugGetBusinessCPASBusinessSetupConfig is the Composio tool slug for Get Business Cpas Business Setup Config.
	SlugGetBusinessCPASBusinessSetupConfig = "METAADS_GET_BUSINESS_CPAS_BUSINESS_SETUP_CONFIG"
	// SlugGetBusinessCPASMerchantConfig is the Composio tool slug for Get Business Cpas Merchant Config.
	SlugGetBusinessCPASMerchantConfig = "METAADS_GET_BUSINESS_CPAS_MERCHANT_CONFIG"
	// SlugGetBusinessCommerceMerchantSettings is the Composio tool slug for Get Business Commerce Merchant Settings.
	SlugGetBusinessCommerceMerchantSettings = "METAADS_GET_BUSINESS_COMMERCE_MERCHANT_SETTINGS"
	// SlugGetBusinessCreditCards is the Composio tool slug for Get Business Credit Cards.
	SlugGetBusinessCreditCards = "METAADS_GET_BUSINESS_CREDIT_CARDS" //nolint:gosec // Composio tool slug, not a credential.
	// SlugGetBusinessExtendedCredit is the Composio tool slug for Get Business Extended Credit.
	SlugGetBusinessExtendedCredit = "METAADS_GET_BUSINESS_EXTENDED_CREDIT" //nolint:gosec // Composio tool slug, not a credential.
	// SlugGetBusinessExtendedCreditApplications is the Composio tool slug for Get Business Extended Credit Applications.
	SlugGetBusinessExtendedCreditApplications = "METAADS_GET_BUSINESS_EXTENDED_CREDIT_APPLICATIONS" //nolint:gosec // Composio tool slug, not a credential.
	// SlugGetBusinessMeasurementReportDataset is the Composio tool slug for Get Business Third Party Measurement Report Dataset.
	SlugGetBusinessMeasurementReportDataset = "METAADS_GET_BUSINESS_THIRD_PARTY_MEASUREMENT_REPORT_DATASET"
	// SlugGetBusinessOpenbridgeConfigurations is the Composio tool slug for Get Business Openbridge Configurations.
	SlugGetBusinessOpenbridgeConfigurations = "METAADS_GET_BUSINESS_OPENBRIDGE_CONFIGURATIONS"
	// SlugGetBusinessPartnerAccountLinking is the Composio tool slug for Get Business Partner Account Linking.
	SlugGetBusinessPartnerAccountLinking = "METAADS_GET_BUSINESS_PARTNER_ACCOUNT_LINKING"
	// SlugGetBusinessPicture is the Composio tool slug for Get Business Picture.
	SlugGetBusinessPicture = "METAADS_GET_BUSINESS_PICTURE"
	// SlugGetBusinessPreverifiedNumbers is the Composio tool slug for Get Business Preverified Numbers.
	SlugGetBusinessPreverifiedNumbers = "METAADS_GET_BUSINESS_PREVERIFIED_NUMBERS"
	// SlugGetBusinessResellerGuidances is the Composio tool slug for Get Business Reseller Guidances.
	SlugGetBusinessResellerGuidances = "METAADS_GET_BUSINESS_RESELLER_GUIDANCES"
	// SlugGetCatalogEventStats is the Composio tool slug for Get Catalog Event Stats.
	SlugGetCatalogEventStats = "METAADS_GET_CATALOG_EVENT_STATS"
	// SlugGetCurrentApp is the Composio tool slug for Get Current Meta App.
	SlugGetCurrentApp = "METAADS_GET_CURRENT_APP"
	// SlugGetCustomAudienceHealth is the Composio tool slug for Get Custom Audience Health.
	SlugGetCustomAudienceHealth = "METAADS_GET_CUSTOM_AUDIENCE_HEALTH"
	// SlugGetCustomAudienceSessions is the Composio tool slug for Get Custom Audience Sessions.
	SlugGetCustomAudienceSessions = "METAADS_GET_CUSTOM_AUDIENCE_SESSIONS"
	// SlugGetCustomAudienceSharedAccountInfo is the Composio tool slug for Get Custom Audience Shared Account Info.
	SlugGetCustomAudienceSharedAccountInfo = "METAADS_GET_CUSTOM_AUDIENCE_SHARED_ACCOUNT_INFO"
	// SlugGetInsights is the Composio tool slug for Get Insights.
	SlugGetInsights = "METAADS_GET_INSIGHTS"
	// SlugGetLeadFormTestLeads is the Composio tool slug for Get Lead Form Test Leads.
	SlugGetLeadFormTestLeads = "METAADS_GET_LEAD_FORM_TEST_LEADS"
	// SlugGetMultipleObjects is the Composio tool slug for Get Multiple Meta Objects.
	SlugGetMultipleObjects = "METAADS_GET_MULTIPLE_OBJECTS"
	// SlugGetObject is the Composio tool slug for Get Meta Object.
	SlugGetObject = "METAADS_GET_OBJECT"
	// SlugGetPageAccounts is the Composio tool slug for Get Page Accounts.
	SlugGetPageAccounts = "METAADS_GET_PAGE_ACCOUNTS"
	// SlugGetPixelDaChecks is the Composio tool slug for Get Pixel Da Checks.
	SlugGetPixelDaChecks = "METAADS_GET_PIXEL_DA_CHECKS"
	// SlugGetPixelEventStats is the Composio tool slug for Get Pixel Event Stats.
	SlugGetPixelEventStats = "METAADS_GET_PIXEL_EVENT_STATS"
	// SlugGetPixelOfflineEventUploads is the Composio tool slug for Get Pixel Offline Event Uploads.
	SlugGetPixelOfflineEventUploads = "METAADS_GET_PIXEL_OFFLINE_EVENT_UPLOADS"
	// SlugGetPixelOpenbridgeConfigurations is the Composio tool slug for Get Pixel Openbridge Configurations.
	SlugGetPixelOpenbridgeConfigurations = "METAADS_GET_PIXEL_OPENBRIDGE_CONFIGURATIONS"
	// SlugGetUser is the Composio tool slug for Get User.
	SlugGetUser = "METAADS_GET_USER"
	// SlugGetVideoLegacy is the Composio tool slug for Get Video.
	SlugGetVideoLegacy = "METAADS_GET_VIDEO"
	// SlugListActivities is the Composio tool slug for List Activities.
	SlugListActivities = "METAADS_LIST_ACTIVITIES"
	// SlugListAdAccountAdPlacePageSets is the Composio tool slug for List Ad Account Ad Place Page Sets.
	SlugListAdAccountAdPlacePageSets = "METAADS_LIST_AD_ACCOUNT_AD_PLACE_PAGE_SETS"
	// SlugListAdAccountAdsReportingMMMReports is the Composio tool slug for List Ad Account Ads Reporting Mmm Reports.
	SlugListAdAccountAdsReportingMMMReports = "METAADS_LIST_AD_ACCOUNT_ADS_REPORTING_MMM_REPORTS"
	// SlugListAdAccountAdsReportingMMMSchedulers is the Composio tool slug for List Ad Account Ads Reporting Mmm Schedulers.
	SlugListAdAccountAdsReportingMMMSchedulers = "METAADS_LIST_AD_ACCOUNT_ADS_REPORTING_MMM_SCHEDULERS"
	// SlugListAdAccountAdvertisableApplications is the Composio tool slug for List Ad Account Advertisable Applications.
	SlugListAdAccountAdvertisableApplications = "METAADS_LIST_AD_ACCOUNT_ADVERTISABLE_APPLICATIONS"
	// SlugListAdAccountApplications is the Composio tool slug for List Ad Account Applications.
	SlugListAdAccountApplications = "METAADS_LIST_AD_ACCOUNT_APPLICATIONS"
	// SlugListAdAccountAsyncAdRequestSets is the Composio tool slug for List Ad Account Async Ad Request Sets.
	SlugListAdAccountAsyncAdRequestSets = "METAADS_LIST_AD_ACCOUNT_ASYNC_AD_REQUEST_SETS"
	// SlugListAdAccountAsyncCreatives is the Composio tool slug for List Ad Account Async Creatives.
	SlugListAdAccountAsyncCreatives = "METAADS_LIST_AD_ACCOUNT_ASYNC_CREATIVES"
	// SlugListAdAccountBroadTargetingCategories is the Composio tool slug for List Ad Account Broad Targeting Categories.
	SlugListAdAccountBroadTargetingCategories = "METAADS_LIST_AD_ACCOUNT_BROAD_TARGETING_CATEGORIES"
	// SlugListAdAccountCloudPlayables is the Composio tool slug for List Ad Account Cloud Playables.
	SlugListAdAccountCloudPlayables = "METAADS_LIST_AD_ACCOUNT_CLOUD_PLAYABLES"
	// SlugListAdAccountConnectedInstagramAccounts is the Composio tool slug for List Ad Account Connected Instagram Accounts.
	SlugListAdAccountConnectedInstagramAccounts = "METAADS_LIST_AD_ACCOUNT_CONNECTED_INSTAGRAM_ACCOUNTS"
	// SlugListAdAccountConversionGoals is the Composio tool slug for List Ad Account Conversion Goals.
	SlugListAdAccountConversionGoals = "METAADS_LIST_AD_ACCOUNT_CONVERSION_GOALS"
	// SlugListAdAccountImpactingAdStudies is the Composio tool slug for List Ad Account Impacting Ad Studies.
	SlugListAdAccountImpactingAdStudies = "METAADS_LIST_AD_ACCOUNT_IMPACTING_AD_STUDIES"
	// SlugListAdAccountInstagramAccounts is the Composio tool slug for List Ad Account Instagram Accounts.
	SlugListAdAccountInstagramAccounts = "METAADS_LIST_AD_ACCOUNT_INSTAGRAM_ACCOUNTS"
	// SlugListAdAccountLabels is the Composio tool slug for List Ad Account Labels.
	SlugListAdAccountLabels = "METAADS_LIST_AD_ACCOUNT_LABELS"
	// SlugListAdAccountOnBehalfRequests is the Composio tool slug for List Ad Account On Behalf Requests.
	SlugListAdAccountOnBehalfRequests = "METAADS_LIST_AD_ACCOUNT_ON_BEHALF_REQUESTS"
	// SlugListAdAccountPixels is the Composio tool slug for List Ad Account Pixels.
	SlugListAdAccountPixels = "METAADS_LIST_AD_ACCOUNT_PIXELS"
	// SlugListAdAccountPlayables is the Composio tool slug for List Ad Account Playables.
	SlugListAdAccountPlayables = "METAADS_LIST_AD_ACCOUNT_PLAYABLES"
	// SlugListAdAccountProjects is the Composio tool slug for List Ad Account Projects.
	SlugListAdAccountProjects = "METAADS_LIST_AD_ACCOUNT_PROJECTS"
	// SlugListAdAccountPublisherBlockLists is the Composio tool slug for List Ad Account Publisher Block Lists.
	SlugListAdAccountPublisherBlockLists = "METAADS_LIST_AD_ACCOUNT_PUBLISHER_BLOCK_LISTS"
	// SlugListAdAccountRecommendations is the Composio tool slug for List Ad Account Recommendations.
	SlugListAdAccountRecommendations = "METAADS_LIST_AD_ACCOUNT_RECOMMENDATIONS"
	// SlugListAdAccountRules is the Composio tool slug for List Ad Account Rules.
	SlugListAdAccountRules = "METAADS_LIST_AD_ACCOUNT_RULES"
	// SlugListAdAccountSavedAudiences is the Composio tool slug for List Ad Account Saved Audiences.
	SlugListAdAccountSavedAudiences = "METAADS_LIST_AD_ACCOUNT_SAVED_AUDIENCES"
	// SlugListAdAccountUsers is the Composio tool slug for List Ad Account Users.
	SlugListAdAccountUsers = "METAADS_LIST_AD_ACCOUNT_USERS"
	// SlugListAdAccountVideoUploads is the Composio tool slug for List Ad Account Video Uploads.
	SlugListAdAccountVideoUploads = "METAADS_LIST_AD_ACCOUNT_VIDEO_UPLOADS"
	// SlugListAdCreatives is the Composio tool slug for List Ad Creatives.
	SlugListAdCreatives = "METAADS_LIST_AD_CREATIVES"
	// SlugListAdImages is the Composio tool slug for List Ad Images.
	SlugListAdImages = "METAADS_LIST_AD_IMAGES"
	// SlugListAdNetworkAnalytics is the Composio tool slug for List Ad Network Analytics.
	SlugListAdNetworkAnalytics = "METAADS_LIST_AD_NETWORK_ANALYTICS"
	// SlugListAdNetworkAnalyticsResults is the Composio tool slug for List Ad Network Analytics Results.
	SlugListAdNetworkAnalyticsResults = "METAADS_LIST_AD_NETWORK_ANALYTICS_RESULTS"
	// SlugListAdObjectBudgetSchedules is the Composio tool slug for List Ad Object Budget Schedules.
	SlugListAdObjectBudgetSchedules = "METAADS_LIST_AD_OBJECT_BUDGET_SCHEDULES"
	// SlugListAdObjectCopies is the Composio tool slug for List Ad Object Copies.
	SlugListAdObjectCopies = "METAADS_LIST_AD_OBJECT_COPIES"
	// SlugListAdObjectStudies is the Composio tool slug for List Ad Object Studies.
	SlugListAdObjectStudies = "METAADS_LIST_AD_OBJECT_STUDIES"
	// SlugListAdRuleHistory is the Composio tool slug for List Ad Rule History.
	SlugListAdRuleHistory = "METAADS_LIST_AD_RULE_HISTORY"
	// SlugListAdSets is the Composio tool slug for Read Ad Sets.
	SlugListAdSets = "METAADS_READ_ADSETS"
	// SlugListAdStudies is the Composio tool slug for List Ad Studies.
	SlugListAdStudies = "METAADS_LIST_AD_STUDIES"
	// SlugListAdVideoCollaborators is the Composio tool slug for List Ad Video Collaborators.
	SlugListAdVideoCollaborators = "METAADS_LIST_AD_VIDEO_COLLABORATORS"
	// SlugListAdVideos is the Composio tool slug for List Ad Videos.
	SlugListAdVideos = "METAADS_LIST_AD_VIDEOS"
	// SlugListAds is the Composio tool slug for List Ads.
	SlugListAds = "METAADS_LIST_ADS"
	// SlugListAgencies is the Composio tool slug for List Agencies.
	SlugListAgencies = "METAADS_LIST_AGENCIES"
	// SlugListAssignedPages is the Composio tool slug for List Assigned Pages.
	SlugListAssignedPages = "METAADS_LIST_ASSIGNED_PAGES"
	// SlugListAssignedUsers is the Composio tool slug for List Assigned Users.
	SlugListAssignedUsers = "METAADS_LIST_ASSIGNED_USERS"
	// SlugListBusinessAdAccounts is the Composio tool slug for List Business Ad Accounts.
	SlugListBusinessAdAccounts = "METAADS_LIST_BUSINESS_AD_ACCOUNTS"
	// SlugListBusinessAssetGroups is the Composio tool slug for List Business Asset Groups.
	SlugListBusinessAssetGroups = "METAADS_LIST_BUSINESS_ASSET_GROUPS"
	// SlugListBusinessClientPixels is the Composio tool slug for List Business Client Pixels.
	SlugListBusinessClientPixels = "METAADS_LIST_BUSINESS_CLIENT_PIXELS"
	// SlugListBusinessClientProductCatalogs is the Composio tool slug for List Business Client Product Catalogs.
	SlugListBusinessClientProductCatalogs = "METAADS_LIST_BUSINESS_CLIENT_PRODUCT_CATALOGS"
	// SlugListBusinessClientWhatsAppBusinessAccounts is the Composio tool slug for List Business Client Whatsapp Business Accounts.
	SlugListBusinessClientWhatsAppBusinessAccounts = "METAADS_LIST_BUSINESS_CLIENT_WHATSAPP_BUSINESS_ACCOUNTS"
	// SlugListBusinessEventSourceGroups is the Composio tool slug for List Business Event Source Groups.
	SlugListBusinessEventSourceGroups = "METAADS_LIST_BUSINESS_EVENT_SOURCE_GROUPS"
	// SlugListBusinessInstagramAccounts is the Composio tool slug for List Business Instagram Accounts.
	SlugListBusinessInstagramAccounts = "METAADS_LIST_BUSINESS_INSTAGRAM_ACCOUNTS"
	// SlugListBusinessInstagramBusinessAccounts is the Composio tool slug for List Business Instagram Business Accounts.
	SlugListBusinessInstagramBusinessAccounts = "METAADS_LIST_BUSINESS_INSTAGRAM_BUSINESS_ACCOUNTS"
	// SlugListBusinessInvoices is the Composio tool slug for List Business Invoices.
	SlugListBusinessInvoices = "METAADS_LIST_BUSINESS_INVOICES"
	// SlugListBusinessOwnedInstagramAccounts is the Composio tool slug for List Business Owned Instagram Accounts.
	SlugListBusinessOwnedInstagramAccounts = "METAADS_LIST_BUSINESS_OWNED_INSTAGRAM_ACCOUNTS"
	// SlugListBusinessOwnedPixels is the Composio tool slug for List Business Owned Pixels.
	SlugListBusinessOwnedPixels = "METAADS_LIST_BUSINESS_OWNED_PIXELS"
	// SlugListBusinessOwnedWhatsAppBusinessAccounts is the Composio tool slug for List Business Owned Whatsapp Business Accounts.
	SlugListBusinessOwnedWhatsAppBusinessAccounts = "METAADS_LIST_BUSINESS_OWNED_WHATSAPP_BUSINESS_ACCOUNTS"
	// SlugListBusinessPixels is the Composio tool slug for List Business Pixels.
	SlugListBusinessPixels = "METAADS_LIST_BUSINESS_PIXELS"
	// SlugListBusinessUsers is the Composio tool slug for List Business Users.
	SlugListBusinessUsers = "METAADS_LIST_BUSINESS_USERS"
	// SlugListBusinessWhatsAppCertifications is the Composio tool slug for List Business Whatsapp Certifications.
	SlugListBusinessWhatsAppCertifications = "METAADS_LIST_BUSINESS_WHATSAPP_CERTIFICATIONS"
	// SlugListBusinesses is the Composio tool slug for List Businesses.
	SlugListBusinesses = "METAADS_LIST_BUSINESSES"
	// SlugListCampaigns is the Composio tool slug for List Campaigns.
	SlugListCampaigns = "METAADS_LIST_CAMPAIGNS"
	// SlugListCatalogProductFeeds is the Composio tool slug for List Catalog Product Feeds.
	SlugListCatalogProductFeeds = "METAADS_LIST_CATALOG_PRODUCT_FEEDS"
	// SlugListCatalogProductSets is the Composio tool slug for List Catalog Product Sets.
	SlugListCatalogProductSets = "METAADS_LIST_CATALOG_PRODUCT_SETS"
	// SlugListCatalogProducts is the Composio tool slug for List Catalog Products.
	SlugListCatalogProducts = "METAADS_LIST_CATALOG_PRODUCTS"
	// SlugListClientAdAccounts is the Composio tool slug for List Client Ad Accounts.
	SlugListClientAdAccounts = "METAADS_LIST_CLIENT_AD_ACCOUNTS"
	// SlugListClientApps is the Composio tool slug for List Client Apps.
	SlugListClientApps = "METAADS_LIST_CLIENT_APPS"
	// SlugListClientInstagramAssets is the Composio tool slug for List Client Instagram Assets.
	SlugListClientInstagramAssets = "METAADS_LIST_CLIENT_INSTAGRAM_ASSETS"
	// SlugListClientOffsiteSignalContainers is the Composio tool slug for List Client Offsite Signal Container Business Objects.
	SlugListClientOffsiteSignalContainers = "METAADS_LIST_CLIENT_OFFSITE_SIGNAL_CONTAINERS"
	// SlugListClientPages is the Composio tool slug for List Client Pages.
	SlugListClientPages = "METAADS_LIST_CLIENT_PAGES"
	// SlugListClients is the Composio tool slug for List Clients.
	SlugListClients = "METAADS_LIST_CLIENTS"
	// SlugListCollaborativeAdsCollaborationRequests is the Composio tool slug for List Collaborative Ads Collaboration Requests.
	SlugListCollaborativeAdsCollaborationRequests = "METAADS_LIST_COLLABORATIVE_ADS_COLLABORATION_REQUESTS"
	// SlugListCollaborativeAdsSuggestedPartners is the Composio tool slug for List Collaborative Ads Suggested Partners.
	SlugListCollaborativeAdsSuggestedPartners = "METAADS_LIST_COLLABORATIVE_ADS_SUGGESTED_PARTNERS"
	// SlugListComments is the Composio tool slug for List Comments.
	SlugListComments = "METAADS_LIST_COMMENTS"
	// SlugListCustomAudienceAdAccounts is the Composio tool slug for List Custom Audience Ad Accounts.
	SlugListCustomAudienceAdAccounts = "METAADS_LIST_CUSTOM_AUDIENCE_AD_ACCOUNTS"
	// SlugListCustomAudiences is the Composio tool slug for List Custom Audiences.
	SlugListCustomAudiences = "METAADS_LIST_CUSTOM_AUDIENCES"
	// SlugListCustomConversions is the Composio tool slug for List Custom Conversions.
	SlugListCustomConversions = "METAADS_LIST_CUSTOM_CONVERSIONS"
	// SlugListGoverningAdRules is the Composio tool slug for List Governing Ad Rules.
	SlugListGoverningAdRules = "METAADS_LIST_GOVERNING_AD_RULES"
	// SlugListInitiatedAudienceSharingRequests is the Composio tool slug for List Initiated Audience Sharing Requests.
	SlugListInitiatedAudienceSharingRequests = "METAADS_LIST_INITIATED_AUDIENCE_SHARING_REQUESTS"
	// SlugListLeads is the Composio tool slug for List Leads.
	SlugListLeads = "METAADS_LIST_LEADS"
	// SlugListManagedPartnerAdsFundingSourceDetails is the Composio tool slug for List Managed Partner Ads Funding Source Details.
	SlugListManagedPartnerAdsFundingSourceDetails = "METAADS_LIST_MANAGED_PARTNER_ADS_FUNDING_SOURCE_DETAILS"
	// SlugListOwnedApps is the Composio tool slug for List Owned Apps.
	SlugListOwnedApps = "METAADS_LIST_OWNED_APPS"
	// SlugListOwnedBusinesses is the Composio tool slug for List Owned Businesses.
	SlugListOwnedBusinesses = "METAADS_LIST_OWNED_BUSINESSES"
	// SlugListOwnedInstagramAssets is the Composio tool slug for List Owned Instagram Assets.
	SlugListOwnedInstagramAssets = "METAADS_LIST_OWNED_INSTAGRAM_ASSETS"
	// SlugListOwnedOffsiteSignalObjects is the Composio tool slug for List Owned Offsite Signal Container Business Objects.
	SlugListOwnedOffsiteSignalObjects = "METAADS_LIST_OWNED_OFFSITE_SIGNAL_CONTAINER_BUSINESS_OBJECTS"
	// SlugListOwnedPages is the Composio tool slug for List Owned Pages.
	SlugListOwnedPages = "METAADS_LIST_OWNED_PAGES"
	// SlugListOwnedProductCatalogs is the Composio tool slug for List Owned Product Catalogs.
	SlugListOwnedProductCatalogs = "METAADS_LIST_OWNED_PRODUCT_CATALOGS"
	// SlugListPendingClientAdAccounts is the Composio tool slug for List Pending Client Ad Accounts.
	SlugListPendingClientAdAccounts = "METAADS_LIST_PENDING_CLIENT_AD_ACCOUNTS"
	// SlugListPendingClientApps is the Composio tool slug for List Pending Client Apps.
	SlugListPendingClientApps = "METAADS_LIST_PENDING_CLIENT_APPS"
	// SlugListPendingClientPages is the Composio tool slug for List Pending Client Pages.
	SlugListPendingClientPages = "METAADS_LIST_PENDING_CLIENT_PAGES"
	// SlugListPendingOffsiteSignalContainers is the Composio tool slug for List Pending Shared Offsite Signal Container Business Objects.
	SlugListPendingOffsiteSignalContainers = "METAADS_LIST_PENDING_OFFSITE_SIGNAL_CONTAINERS"
	// SlugListPendingOwnedAdAccounts is the Composio tool slug for List Pending Owned Ad Accounts.
	SlugListPendingOwnedAdAccounts = "METAADS_LIST_PENDING_OWNED_AD_ACCOUNTS"
	// SlugListPendingOwnedPages is the Composio tool slug for List Pending Owned Pages.
	SlugListPendingOwnedPages = "METAADS_LIST_PENDING_OWNED_PAGES"
	// SlugListPendingUsers is the Composio tool slug for List Pending Users.
	SlugListPendingUsers = "METAADS_LIST_PENDING_USERS"
	// SlugListPixelAdAccounts is the Composio tool slug for List Pixel Ad Accounts.
	SlugListPixelAdAccounts = "METAADS_LIST_PIXEL_AD_ACCOUNTS"
	// SlugListPixelSharedAccounts is the Composio tool slug for List Pixel Shared Accounts.
	SlugListPixelSharedAccounts = "METAADS_LIST_PIXEL_SHARED_ACCOUNTS"
	// SlugListPixelSharedAgencies is the Composio tool slug for List Pixel Shared Agencies.
	SlugListPixelSharedAgencies = "METAADS_LIST_PIXEL_SHARED_AGENCIES"
	// SlugListPromotablePages is the Composio tool slug for List Promotable Pages.
	SlugListPromotablePages = "METAADS_LIST_PROMOTABLE_PAGES"
	// SlugListReceivedAudienceSharingRequests is the Composio tool slug for List Received Audience Sharing Requests.
	SlugListReceivedAudienceSharingRequests = "METAADS_LIST_RECEIVED_AUDIENCE_SHARING_REQUESTS"
	// SlugListSubscribedApps is the Composio tool slug for List Subscribed Apps.
	SlugListSubscribedApps = "METAADS_LIST_SUBSCRIBED_APPS"
	// SlugListSystemUsers is the Composio tool slug for List System Users.
	SlugListSystemUsers = "METAADS_LIST_SYSTEM_USERS"
	// SlugListTargetingSearch is the Composio tool slug for List Targeting Search.
	SlugListTargetingSearch = "METAADS_LIST_TARGETING_SEARCH"
	// SlugListTargetingSuggestions is the Composio tool slug for List Targeting Suggestions.
	SlugListTargetingSuggestions = "METAADS_LIST_TARGETING_SUGGESTIONS"
	// SlugListUserAssignedAssets is the Composio tool slug for List User Assigned Assets.
	SlugListUserAssignedAssets = "METAADS_LIST_USER_ASSIGNED_ASSETS"
	// SlugListUserPermissions is the Composio tool slug for List User Permissions.
	SlugListUserPermissions = "METAADS_LIST_USER_PERMISSIONS"
	// SlugListVideoTags is the Composio tool slug for List Video Tags.
	SlugListVideoTags = "METAADS_LIST_VIDEO_TAGS"
	// SlugListVideoThumbnails is the Composio tool slug for List Video Thumbnails.
	SlugListVideoThumbnails = "METAADS_LIST_VIDEO_THUMBNAILS"
	// SlugPreviewAdCreative is the Composio tool slug for Preview Ad Creative.
	SlugPreviewAdCreative = "METAADS_PREVIEW_AD_CREATIVE"
	// SlugRemoveAdAccountAgencies is the Composio tool slug for Remove Ad Account Agencies.
	SlugRemoveAdAccountAgencies = "METAADS_REMOVE_AD_ACCOUNT_AGENCIES"
	// SlugRemoveAdAccountAssignedUsers is the Composio tool slug for Remove Ad Account Assigned Users.
	SlugRemoveAdAccountAssignedUsers = "METAADS_REMOVE_AD_ACCOUNT_ASSIGNED_USERS"
	// SlugRemoveAdAccountAudienceUsers is the Composio tool slug for Remove Ad Account Audience Users.
	SlugRemoveAdAccountAudienceUsers = "METAADS_REMOVE_AD_ACCOUNT_AUDIENCE_USERS"
	// SlugRemoveAdAccountSubscribedApps is the Composio tool slug for Remove Ad Account Subscribed Apps.
	SlugRemoveAdAccountSubscribedApps = "METAADS_REMOVE_AD_ACCOUNT_SUBSCRIBED_APPS"
	// SlugRemoveAdSetLabels is the Composio tool slug for Remove Ad Set Labels.
	SlugRemoveAdSetLabels = "METAADS_REMOVE_AD_SET_LABELS"
	// SlugRemoveBusinessAdAccounts is the Composio tool slug for Remove Business Ad Accounts.
	SlugRemoveBusinessAdAccounts = "METAADS_REMOVE_BUSINESS_AD_ACCOUNTS"
	// SlugRemoveBusinessAgencies is the Composio tool slug for Remove Business Agencies.
	SlugRemoveBusinessAgencies = "METAADS_REMOVE_BUSINESS_AGENCIES"
	// SlugRemoveBusinessClients is the Composio tool slug for Remove Business Clients.
	SlugRemoveBusinessClients = "METAADS_REMOVE_BUSINESS_CLIENTS"
	// SlugRemoveBusinessInstagramAccounts is the Composio tool slug for Remove Business Instagram Accounts.
	SlugRemoveBusinessInstagramAccounts = "METAADS_REMOVE_BUSINESS_INSTAGRAM_ACCOUNTS"
	// SlugRemoveBusinessPages is the Composio tool slug for Remove Business Pages.
	SlugRemoveBusinessPages = "METAADS_REMOVE_BUSINESS_PAGES"
	// SlugRemoveCustomAudienceUsers is the Composio tool slug for Remove Custom Audience Users.
	SlugRemoveCustomAudienceUsers = "METAADS_REMOVE_CUSTOM_AUDIENCE_USERS"
	// SlugRemovePixelAgencies is the Composio tool slug for Remove Pixel Agencies.
	SlugRemovePixelAgencies = "METAADS_REMOVE_PIXEL_AGENCIES"
	// SlugRemoveUserBusinesses is the Composio tool slug for Remove User Businesses.
	SlugRemoveUserBusinesses = "METAADS_REMOVE_USER_BUSINESSES"
	// SlugRenameAdObject is the Composio tool slug for Rename Ad Object.
	SlugRenameAdObject = "METAADS_RENAME_AD_OBJECT"
	// SlugReplaceCustomAudienceUsers is the Composio tool slug for Replace Custom Audience Users.
	SlugReplaceCustomAudienceUsers = "METAADS_REPLACE_CUSTOM_AUDIENCE_USERS"
	// SlugRevokePixelSharedAccounts is the Composio tool slug for Revoke Pixel Shared Accounts.
	SlugRevokePixelSharedAccounts = "METAADS_REVOKE_PIXEL_SHARED_ACCOUNTS"
	// SlugSearchAdAccountTargeting is the Composio tool slug for Search Ad Account Targeting.
	SlugSearchAdAccountTargeting = "METAADS_SEARCH_AD_ACCOUNT_TARGETING"
	// SlugSelfCertifyWhatsAppBusiness is the Composio tool slug for Self Certify Whatsapp Business.
	SlugSelfCertifyWhatsAppBusiness = "METAADS_SELF_CERTIFY_WHATSAPP_BUSINESS"
	// SlugSendConversionEvents is the Composio tool slug for Send Conversion Events.
	SlugSendConversionEvents = "METAADS_SEND_CONVERSION_EVENTS"
	// SlugSetAdObjectStatus is the Composio tool slug for Set Ad Object Status.
	SlugSetAdObjectStatus = "METAADS_SET_AD_OBJECT_STATUS"
	// SlugShareBusinessPreverifiedNumbers is the Composio tool slug for Share Business Preverified Numbers.
	SlugShareBusinessPreverifiedNumbers = "METAADS_SHARE_BUSINESS_PREVERIFIED_NUMBERS"
	// SlugShareCustomAudienceAdAccounts is the Composio tool slug for Share Custom Audience Ad Accounts.
	SlugShareCustomAudienceAdAccounts = "METAADS_SHARE_CUSTOM_AUDIENCE_AD_ACCOUNTS"
	// SlugSharePixelSharedAccounts is the Composio tool slug for Share Pixel Shared Accounts.
	SlugSharePixelSharedAccounts = "METAADS_SHARE_PIXEL_SHARED_ACCOUNTS"
	// SlugStartAsyncInsightsReport is the Composio tool slug for Start Async Insights Report.
	SlugStartAsyncInsightsReport = "METAADS_START_ASYNC_INSIGHTS_REPORT"
	// SlugSubmitAdAccountAsyncAdRequestSets is the Composio tool slug for Submit Ad Account Async Ad Request Sets.
	SlugSubmitAdAccountAsyncAdRequestSets = "METAADS_SUBMIT_AD_ACCOUNT_ASYNC_AD_REQUEST_SETS"
	// SlugSubmitAdAccountAsyncBatchRequests is the Composio tool slug for Submit Ad Account Async Batch Requests.
	SlugSubmitAdAccountAsyncBatchRequests = "METAADS_SUBMIT_AD_ACCOUNT_ASYNC_BATCH_REQUESTS"
	// SlugSubmitBusinessAdReviewRequests is the Composio tool slug for Submit Business Ad Review Requests.
	SlugSubmitBusinessAdReviewRequests = "METAADS_SUBMIT_BUSINESS_AD_REVIEW_REQUESTS"
	// SlugSubmitBusinessAudienceNetworkReport is the Composio tool slug for Submit Business Audience Network Report.
	SlugSubmitBusinessAudienceNetworkReport = "METAADS_SUBMIT_BUSINESS_AUDIENCE_NETWORK_REPORT"
	// SlugSubmitBusinessBMReviewRequests is the Composio tool slug for Submit Business Bm Review Requests.
	SlugSubmitBusinessBMReviewRequests = "METAADS_SUBMIT_BUSINESS_BM_REVIEW_REQUESTS"
	// SlugSubmitCatalogItemBatch is the Composio tool slug for Submit Catalog Item Batch.
	SlugSubmitCatalogItemBatch = "METAADS_SUBMIT_CATALOG_ITEM_BATCH"
	// SlugSubscribeAdAccountSubscribedApps is the Composio tool slug for Subscribe Ad Account Subscribed Apps.
	SlugSubscribeAdAccountSubscribedApps = "METAADS_SUBSCRIBE_AD_ACCOUNT_SUBSCRIBED_APPS"
	// SlugTranslateAdAccountValueRules is the Composio tool slug for Translate Ad Account Value Rules.
	SlugTranslateAdAccountValueRules = "METAADS_TRANSLATE_AD_ACCOUNT_VALUE_RULES"
	// SlugUnshareCustomAudienceAdAccounts is the Composio tool slug for Unshare Custom Audience Ad Accounts.
	SlugUnshareCustomAudienceAdAccounts = "METAADS_UNSHARE_CUSTOM_AUDIENCE_AD_ACCOUNTS"
	// SlugUpdateAdAccount is the Composio tool slug for Update Ad Account.
	SlugUpdateAdAccount = "METAADS_UPDATE_AD_ACCOUNT"
	// SlugUpdateAdAccountBrandSafetyFilters is the Composio tool slug for Update Ad Account Brand Safety Content Filter Levels.
	SlugUpdateAdAccountBrandSafetyFilters = "METAADS_UPDATE_AD_ACCOUNT_BRAND_SAFETY_CONTENT_FILTER_LEVELS"
	// SlugUpdateAdAccountControls is the Composio tool slug for Update Ad Account Account Controls.
	SlugUpdateAdAccountControls = "METAADS_UPDATE_AD_ACCOUNT_ACCOUNT_CONTROLS"
	// SlugUpdateAdAccountTracking is the Composio tool slug for Update Ad Account Tracking.
	SlugUpdateAdAccountTracking = "METAADS_UPDATE_AD_ACCOUNT_TRACKING"
	// SlugUpdateAdCreative is the Composio tool slug for Update Ad Creative.
	SlugUpdateAdCreative = "METAADS_UPDATE_AD_CREATIVE"
	// SlugUpdateAdSetTargeting is the Composio tool slug for Update Ad Set Targeting.
	SlugUpdateAdSetTargeting = "METAADS_UPDATE_AD_SET_TARGETING"
	// SlugUpdateAdStudy is the Composio tool slug for Update Ad Study.
	SlugUpdateAdStudy = "METAADS_UPDATE_AD_STUDY"
	// SlugUpdateAdVideo is the Composio tool slug for Update Ad Video.
	SlugUpdateAdVideo = "METAADS_UPDATE_AD_VIDEO"
	// SlugUpdateBusiness is the Composio tool slug for Update Business.
	SlugUpdateBusiness = "METAADS_UPDATE_BUSINESS"
	// SlugUpdateBusinessCPASBusinessSetupConfig is the Composio tool slug for Update Business Cpas Business Setup Config.
	SlugUpdateBusinessCPASBusinessSetupConfig = "METAADS_UPDATE_BUSINESS_CPAS_BUSINESS_SETUP_CONFIG"
	// SlugUpdateBusinessManagedPartnerBusinessSetup is the Composio tool slug for Update Business Managed Partner Business Setup.
	SlugUpdateBusinessManagedPartnerBusinessSetup = "METAADS_UPDATE_BUSINESS_MANAGED_PARTNER_BUSINESS_SETUP"
	// SlugUpdateBusinessPartnerPremiumOptions is the Composio tool slug for Update Business Partner Premium Options.
	SlugUpdateBusinessPartnerPremiumOptions = "METAADS_UPDATE_BUSINESS_PARTNER_PREMIUM_OPTIONS"
	// SlugUpdateBusinessUser is the Composio tool slug for Update Business User.
	SlugUpdateBusinessUser = "METAADS_UPDATE_BUSINESS_USER"
	// SlugUpdateCampaign is the Composio tool slug for Update Campaign.
	SlugUpdateCampaign = "METAADS_UPDATE_CAMPAIGN"
	// SlugUpdateCustomAudience is the Composio tool slug for Update Custom Audience.
	SlugUpdateCustomAudience = "METAADS_UPDATE_CUSTOM_AUDIENCE"
	// SlugUpdateCustomConversion is the Composio tool slug for Update Custom Conversion.
	SlugUpdateCustomConversion = "METAADS_UPDATE_CUSTOM_CONVERSION"
	// SlugUpdateLeadForm is the Composio tool slug for Update Lead Form.
	SlugUpdateLeadForm = "METAADS_UPDATE_LEAD_FORM"
	// SlugUpdatePixel is the Composio tool slug for Update Pixel.
	SlugUpdatePixel = "METAADS_UPDATE_PIXEL"
	// SlugUpdatePixelAHPConfigs is the Composio tool slug for Update Pixel Ahp Configs.
	SlugUpdatePixelAHPConfigs = "METAADS_UPDATE_PIXEL_AHP_CONFIGS"
	// SlugUploadAdImage is the Composio tool slug for Upload Ad Image.
	SlugUploadAdImage = "METAADS_UPLOAD_AD_IMAGE"
	// SlugUploadAdVideoCaptions is the Composio tool slug for Upload Ad Video Captions.
	SlugUploadAdVideoCaptions = "METAADS_UPLOAD_AD_VIDEO_CAPTIONS"
	// SlugUploadAdVideoThumbnails is the Composio tool slug for Upload Ad Video Thumbnails.
	SlugUploadAdVideoThumbnails = "METAADS_UPLOAD_AD_VIDEO_THUMBNAILS"
	// SlugUploadBusinessImages is the Composio tool slug for Upload Business Images.
	SlugUploadBusinessImages = "METAADS_UPLOAD_BUSINESS_IMAGES"
	// SlugUploadBusinessVideos is the Composio tool slug for Upload Business Videos.
	SlugUploadBusinessVideos = "METAADS_UPLOAD_BUSINESS_VIDEOS"
	// SlugUploadCustomAudienceUsers is the Composio tool slug for Upload Custom Audience Users.
	SlugUploadCustomAudienceUsers = "METAADS_UPLOAD_CUSTOM_AUDIENCE_USERS"
	// SlugUpsertCatalogProduct is the Composio tool slug for Upsert Catalog Product.
	SlugUpsertCatalogProduct = "METAADS_UPSERT_CATALOG_PRODUCT"
	// SlugValidateAdAccountTargeting is the Composio tool slug for Validate Ad Account Targeting.
	SlugValidateAdAccountTargeting = "METAADS_VALIDATE_AD_ACCOUNT_TARGETING"
)

// AcceptAdAccountCustomAudienceTermsParams holds input parameters for [Client.AcceptAdAccountCustomAudienceTerms] (METAADS_ACCEPT_AD_ACCOUNT_CUSTOM_AUDIENCE_TERMS).
type AcceptAdAccountCustomAudienceTermsParams struct {
	// TosID: The current Meta terms identifier explicitly supplied and approved by the account owner or their approved Meta integration for this...
	TosID string `json:"tos_id"`
	// BusinessID: Optional identifier of the business accepting the terms for this ad account; use an existing business ID.
	BusinessID string `json:"business_id,omitzero"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
	// ConfirmAcceptance: Set true only after the owner explicitly approves this legal action.
	ConfirmAcceptance bool `json:"confirm_acceptance"`
}

// AcceptAdAccountCustomAudienceTerms executes METAADS_ACCEPT_AD_ACCOUNT_CUSTOM_AUDIENCE_TERMS (Accept Ad Account Custom Audience Terms).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) AcceptAdAccountCustomAudienceTerms(ctx context.Context, in AcceptAdAccountCustomAudienceTermsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.TosID) == "" {
		return ToolResult{}, nil, errors.New("metaads: tos_id is required")
	}
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugAcceptAdAccountCustomAudienceTerms, in)
}

// AcceptBusinessPixelTOSParams holds input parameters for [Client.AcceptBusinessPixelTOS] (METAADS_ACCEPT_BUSINESS_PIXEL_TOS).
type AcceptBusinessPixelTOSParams struct {
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
	// ConfirmAcceptance: Set true only after the owner explicitly approves this legal action.
	ConfirmAcceptance bool `json:"confirm_acceptance"`
}

// AcceptBusinessPixelTOS executes METAADS_ACCEPT_BUSINESS_PIXEL_TOS (Accept Business Pixel Tos).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) AcceptBusinessPixelTOS(ctx context.Context, in AcceptBusinessPixelTOSParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	return c.execute(ctx, SlugAcceptBusinessPixelTOS, in)
}

// AddBusinessPhoneNumbersParams holds input parameters for [Client.AddBusinessPhoneNumbers] (METAADS_ADD_BUSINESS_PHONE_NUMBERS).
type AddBusinessPhoneNumbersParams struct {
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
	// PhoneNumber: Phone number to add, with country code, for example +14155550123.
	PhoneNumber string `json:"phone_number"`
}

// AddBusinessPhoneNumbers executes METAADS_ADD_BUSINESS_PHONE_NUMBERS (Add Business Phone Numbers).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) AddBusinessPhoneNumbers(ctx context.Context, in AddBusinessPhoneNumbersParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	if strings.TrimSpace(in.PhoneNumber) == "" {
		return ToolResult{}, nil, errors.New("metaads: phone_number is required")
	}
	return c.execute(ctx, SlugAddBusinessPhoneNumbers, in)
}

// ApplyAdAccountRecommendationsParams holds input parameters for [Client.ApplyAdAccountRecommendations] (METAADS_APPLY_AD_ACCOUNT_RECOMMENDATIONS).
type ApplyAdAccountRecommendationsParams struct {
	// ExtraData: Optional supplementary recommendation data; Meta does not document its member format; usually omit.
	ExtraData json.RawMessage `json:"extra_data,omitzero"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
	// MusicParameters: Optional music recommendation options; Meta does not document their member format; usually omit.
	MusicParameters json.RawMessage `json:"music_parameters,omitzero"`
	// AutoflowParameters: Optional autoflow recommendation options; Meta does not document their member format; usually omit.
	AutoflowParameters json.RawMessage `json:"autoflow_parameters,omitzero"`
	// FragmentationParameters: Optional campaign-fragmentation options; Meta does not document their member format; usually omit.
	FragmentationParameters json.RawMessage `json:"fragmentation_parameters,omitzero"`
	// RecommendationSignature: recommendation_signature of the recommendation to apply, returned by METAADS_LIST_AD_ACCOUNT_RECOMMENDATIONS.
	RecommendationSignature string `json:"recommendation_signature"`
	// AscFragmentationParameters: Optional Advantage+ campaign-fragmentation options; Meta does not document their member format; usually omit.
	AscFragmentationParameters json.RawMessage `json:"asc_fragmentation_parameters,omitzero"`
	// ScaleGoodCampaignParameters: Optional options for scaling a recommended campaign; Meta does not document their member format; usually omit.
	ScaleGoodCampaignParameters json.RawMessage `json:"scale_good_campaign_parameters,omitzero"`
}

// ApplyAdAccountRecommendations executes METAADS_APPLY_AD_ACCOUNT_RECOMMENDATIONS (Apply Ad Account Recommendations).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) ApplyAdAccountRecommendations(ctx context.Context, in ApplyAdAccountRecommendationsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	if strings.TrimSpace(in.RecommendationSignature) == "" {
		return ToolResult{}, nil, errors.New("metaads: recommendation_signature is required")
	}
	return c.execute(ctx, SlugApplyAdAccountRecommendations, in)
}

// AssignAdAccountAgenciesParams holds input parameters for [Client.AssignAdAccountAgencies] (METAADS_ASSIGN_AD_ACCOUNT_AGENCIES).
type AssignAdAccountAgenciesParams struct {
	// Business: Numeric business ID of the agency that gets access (not the business that owns the account).
	Business string `json:"business"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
	// PermittedTasks: List of ad account tasks to grant the agency.
	PermittedTasks []string `json:"permitted_tasks,omitzero"`
}

// AssignAdAccountAgencies executes METAADS_ASSIGN_AD_ACCOUNT_AGENCIES (Assign Ad Account Agencies).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) AssignAdAccountAgencies(ctx context.Context, in AssignAdAccountAgenciesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Business) == "" {
		return ToolResult{}, nil, errors.New("metaads: business is required")
	}
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugAssignAdAccountAgencies, in)
}

// AssignAdAccountAssignedUsersParams holds input parameters for [Client.AssignAdAccountAssignedUsers] (METAADS_ASSIGN_AD_ACCOUNT_ASSIGNED_USERS).
type AssignAdAccountAssignedUsersParams struct {
	// User: Business user id or system user id.
	User string `json:"user"`
	// Tasks: AdAccount permission tasks to assign this user.
	Tasks []string `json:"tasks,omitzero"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
}

// AssignAdAccountAssignedUsers executes METAADS_ASSIGN_AD_ACCOUNT_ASSIGNED_USERS (Assign Ad Account Assigned Users).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) AssignAdAccountAssignedUsers(ctx context.Context, in AssignAdAccountAssignedUsersParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.User) == "" {
		return ToolResult{}, nil, errors.New("metaads: user is required")
	}
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugAssignAdAccountAssignedUsers, in)
}

// AssignAdObjectLabelsParams holds input parameters for [Client.AssignAdObjectLabels] (METAADS_ASSIGN_AD_OBJECT_LABELS).
type AssignAdObjectLabelsParams struct {
	// Adlabels: Label association specifications.
	Adlabels []json.RawMessage `json:"adlabels"`
	// ObjectID: Numeric ID of the existing ad, ad set, campaign, or ad creative.
	ObjectID string `json:"object_id"`
	// ObjectType: Target type for local option validation; not sent to Meta.
	ObjectType string `json:"object_type"`
	// ExecutionOptions: Optional validate_only for ads, ad sets, and campaigns.
	ExecutionOptions []string `json:"execution_options,omitzero"`
}

// AssignAdObjectLabels executes METAADS_ASSIGN_AD_OBJECT_LABELS (Assign Ad Object Labels).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) AssignAdObjectLabels(ctx context.Context, in AssignAdObjectLabelsParams) (ToolResult, *composio.Response, error) {
	if in.Adlabels == nil {
		return ToolResult{}, nil, errors.New("metaads: adlabels is required")
	}
	if strings.TrimSpace(in.ObjectID) == "" {
		return ToolResult{}, nil, errors.New("metaads: object_id is required")
	}
	if strings.TrimSpace(in.ObjectType) == "" {
		return ToolResult{}, nil, errors.New("metaads: object_type is required")
	}
	return c.execute(ctx, SlugAssignAdObjectLabels, in)
}

// AssignAdVideoCollaboratorsParams holds input parameters for [Client.AssignAdVideoCollaborators] (METAADS_ASSIGN_AD_VIDEO_COLLABORATORS).
type AssignAdVideoCollaboratorsParams struct {
	// TargetID: Numeric ID of the Page to invite as collaborator.
	TargetID string `json:"target_id"`
	// AdVideoID: Numeric ID of the ad video.
	AdVideoID string `json:"ad_video_id"`
}

// AssignAdVideoCollaborators executes METAADS_ASSIGN_AD_VIDEO_COLLABORATORS (Assign Ad Video Collaborators).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) AssignAdVideoCollaborators(ctx context.Context, in AssignAdVideoCollaboratorsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.TargetID) == "" {
		return ToolResult{}, nil, errors.New("metaads: target_id is required")
	}
	if strings.TrimSpace(in.AdVideoID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_video_id is required")
	}
	return c.execute(ctx, SlugAssignAdVideoCollaborators, in)
}

// AssignPixelAgenciesParams holds input parameters for [Client.AssignPixelAgencies] (METAADS_ASSIGN_PIXEL_AGENCIES).
type AssignPixelAgenciesParams struct {
	// Business: Numeric business ID of the existing agency that gets access to the Pixel.
	Business string `json:"business"`
	// AdsPixelID: Numeric ID of the pixel.
	AdsPixelID string `json:"ads_pixel_id"`
	// PermittedTasks: Array of tasks granted to the agency on this Pixel: ADVERTISE, ANALYZE, EDIT or UPLOAD.
	PermittedTasks []string `json:"permitted_tasks"`
}

// AssignPixelAgencies executes METAADS_ASSIGN_PIXEL_AGENCIES (Assign Pixel Agencies).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) AssignPixelAgencies(ctx context.Context, in AssignPixelAgenciesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Business) == "" {
		return ToolResult{}, nil, errors.New("metaads: business is required")
	}
	if strings.TrimSpace(in.AdsPixelID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ads_pixel_id is required")
	}
	if in.PermittedTasks == nil {
		return ToolResult{}, nil, errors.New("metaads: permitted_tasks is required")
	}
	return c.execute(ctx, SlugAssignPixelAgencies, in)
}

// AssignPixelAssignedUsersParams holds input parameters for [Client.AssignPixelAssignedUsers] (METAADS_ASSIGN_PIXEL_ASSIGNED_USERS).
type AssignPixelAssignedUsersParams struct {
	// User: Business user ID or system user ID, from METAADS_LIST_BUSINESS_USERS or METAADS_LIST_SYSTEM_USERS.
	User string `json:"user"`
	// Tasks: List of Pixel tasks to grant, such as ANALYZE for analysis, EDIT for management or UPLOAD for event uploads.
	Tasks []string `json:"tasks"`
	// AdsPixelID: Numeric ID of the pixel.
	AdsPixelID string `json:"ads_pixel_id"`
}

// AssignPixelAssignedUsers executes METAADS_ASSIGN_PIXEL_ASSIGNED_USERS (Assign Pixel Assigned Users).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) AssignPixelAssignedUsers(ctx context.Context, in AssignPixelAssignedUsersParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.User) == "" {
		return ToolResult{}, nil, errors.New("metaads: user is required")
	}
	if in.Tasks == nil {
		return ToolResult{}, nil, errors.New("metaads: tasks is required")
	}
	if strings.TrimSpace(in.AdsPixelID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ads_pixel_id is required")
	}
	return c.execute(ctx, SlugAssignPixelAssignedUsers, in)
}

// AssociateBusinessClientAppsParams holds input parameters for [Client.AssociateBusinessClientApps] (METAADS_ASSOCIATE_BUSINESS_CLIENT_APPS).
type AssociateBusinessClientAppsParams struct {
	// AppID: Meta App ID as a string, not an object.
	AppID string `json:"app_id"`
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
}

// AssociateBusinessClientApps executes METAADS_ASSOCIATE_BUSINESS_CLIENT_APPS (Associate Business Client Apps).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) AssociateBusinessClientApps(ctx context.Context, in AssociateBusinessClientAppsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AppID) == "" {
		return ToolResult{}, nil, errors.New("metaads: app_id is required")
	}
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	return c.execute(ctx, SlugAssociateBusinessClientApps, in)
}

// BrowseAdAccountTargetingOptionsParams holds input parameters for [Client.BrowseAdAccountTargetingOptions] (METAADS_BROWSE_AD_ACCOUNT_TARGETING_OPTIONS).
type BrowseAdAccountTargetingOptionsParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// LimitType: Limit the type of audience to retrieve.
	LimitType string `json:"limit_type,omitzero"`
	// IsReserved: Optional reserved-buying targeting flag.
	IsReserved *bool `json:"is_reserved,omitzero"`
	// IsExclusion: Optional flag for browsing exclusion targeting.
	IsExclusion *bool `json:"is_exclusion,omitzero"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
	// IncludeNodes: Include searchable nodes, for example work or education entries.
	IncludeNodes *bool `json:"include_nodes,omitzero"`
	// ExcludedCategory: Optional category string to exclude from browsing.
	ExcludedCategory string `json:"excluded_category,omitzero"`
	// OptimizationGoal: Ad delivery optimization goal used when browsing targeting options; choose a supported uppercase value.
	OptimizationGoal string `json:"optimization_goal,omitzero"`
	// WhitelistedTypes: Array of targeting type names to allow in results, selected from the supported values.
	WhitelistedTypes []string `json:"whitelisted_types,omitzero"`
	// RegulatedCountries: Array of two-letter country codes relevant to regulated advertising categories, such as US.
	RegulatedCountries []string `json:"regulated_countries,omitzero"`
	// RegulatedCategories: The regulated categories of the campaign.
	RegulatedCategories []string `json:"regulated_categories,omitzero"`
}

// BrowseAdAccountTargetingOptions executes METAADS_BROWSE_AD_ACCOUNT_TARGETING_OPTIONS (Browse Ad Account Targeting Options).
func (c *Client) BrowseAdAccountTargetingOptions(ctx context.Context, in BrowseAdAccountTargetingOptionsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugBrowseAdAccountTargetingOptions, in)
}

// ClaimBusinessCustomConversionsParams holds input parameters for [Client.ClaimBusinessCustomConversions] (METAADS_CLAIM_BUSINESS_CUSTOM_CONVERSIONS).
type ClaimBusinessCustomConversionsParams struct {
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
	// CustomConversionID: Custom conversion ID the business claims.
	CustomConversionID string `json:"custom_conversion_id"`
}

// ClaimBusinessCustomConversions executes METAADS_CLAIM_BUSINESS_CUSTOM_CONVERSIONS (Claim Business Custom Conversions).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) ClaimBusinessCustomConversions(ctx context.Context, in ClaimBusinessCustomConversionsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	if strings.TrimSpace(in.CustomConversionID) == "" {
		return ToolResult{}, nil, errors.New("metaads: custom_conversion_id is required")
	}
	return c.execute(ctx, SlugClaimBusinessCustomConversions, in)
}

// ClaimBusinessOwnedAdAccountsParams holds input parameters for [Client.ClaimBusinessOwnedAdAccounts] (METAADS_CLAIM_BUSINESS_OWNED_AD_ACCOUNTS).
type ClaimBusinessOwnedAdAccountsParams struct {
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
	// AdaccountID: Ad account to claim, in the form act_<AD_ACCOUNT_ID>.
	AdaccountID string `json:"adaccount_id"`
}

// ClaimBusinessOwnedAdAccounts executes METAADS_CLAIM_BUSINESS_OWNED_AD_ACCOUNTS (Claim Business Owned Ad Accounts).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) ClaimBusinessOwnedAdAccounts(ctx context.Context, in ClaimBusinessOwnedAdAccountsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	if strings.TrimSpace(in.AdaccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: adaccount_id is required")
	}
	return c.execute(ctx, SlugClaimBusinessOwnedAdAccounts, in)
}

// ClaimBusinessOwnedAppsParams holds input parameters for [Client.ClaimBusinessOwnedApps] (METAADS_CLAIM_BUSINESS_OWNED_APPS).
type ClaimBusinessOwnedAppsParams struct {
	// AppID: Meta App ID as a string, not an object.
	AppID string `json:"app_id"`
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
}

// ClaimBusinessOwnedApps executes METAADS_CLAIM_BUSINESS_OWNED_APPS (Claim Business Owned Apps).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) ClaimBusinessOwnedApps(ctx context.Context, in ClaimBusinessOwnedAppsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AppID) == "" {
		return ToolResult{}, nil, errors.New("metaads: app_id is required")
	}
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	return c.execute(ctx, SlugClaimBusinessOwnedApps, in)
}

// ClaimBusinessOwnedPagesParams holds input parameters for [Client.ClaimBusinessOwnedPages] (METAADS_CLAIM_BUSINESS_OWNED_PAGES).
type ClaimBusinessOwnedPagesParams struct {
	// Code: Optional Page-claim code; Meta does not document its value format; usually omit.
	Code string `json:"code,omitzero"`
	// PageID: Numeric ID of the Facebook Page to claim.
	PageID string `json:"page_id"`
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
	// EntryPoint: Optional entry point label for the request; usually omit.
	EntryPoint string `json:"entry_point,omitzero"`
}

// ClaimBusinessOwnedPages executes METAADS_CLAIM_BUSINESS_OWNED_PAGES (Claim Business Owned Pages).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) ClaimBusinessOwnedPages(ctx context.Context, in ClaimBusinessOwnedPagesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("metaads: page_id is required")
	}
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	return c.execute(ctx, SlugClaimBusinessOwnedPages, in)
}

// CopyAdObjectParams holds input parameters for [Client.CopyAdObject] (METAADS_COPY_AD_OBJECT).
type CopyAdObjectParams struct {
	// EndTime: ISO 8601 end time for the copy.
	EndTime string `json:"end_time,omitzero"`
	// DeepCopy: Whether to copy nested children.
	DeepCopy *bool `json:"deep_copy,omitzero"`
	// ObjectID: ID of the source Campaign, Ad Set, or Ad.
	ObjectID string `json:"object_id"`
	// StartTime: ISO 8601 start time for the copy.
	StartTime string `json:"start_time,omitzero"`
	// ObjectType: Source resource type, which selects Meta's typed copy contract.
	ObjectType string `json:"object_type"`
	// StatusOption: Status to assign to copied objects.
	StatusOption string `json:"status_option,omitzero"`
	// RenameOptions: Meta rename strategy and options for the copied objects.
	RenameOptions json.RawMessage `json:"rename_options,omitzero"`
	// CreateDcoAdset: Whether to create a dynamic-creative Ad Set; supported only for Ad Set copies.
	CreateDcoAdset *bool `json:"create_dco_adset,omitzero"`
	// CreativeParameters: Ad creative parameter overrides; supported only for Ad copies.
	CreativeParameters json.RawMessage `json:"creative_parameters,omitzero"`
	// ParameterOverrides: Campaign parameter overrides; supported only for Campaign copies.
	ParameterOverrides json.RawMessage `json:"parameter_overrides,omitzero"`
	// DestinationParentID: Destination campaign ID for an Ad Set copy or destination ad set ID for an Ad copy.
	DestinationParentID string `json:"destination_parent_id,omitzero"`
	// MigrateToAdvantagePlus: Whether to migrate the copy to Advantage+; supported only for Campaign copies.
	MigrateToAdvantagePlus *bool `json:"migrate_to_advantage_plus,omitzero"`
}

// CopyAdObject executes METAADS_COPY_AD_OBJECT (Copy Ad Object).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CopyAdObject(ctx context.Context, in CopyAdObjectParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ObjectID) == "" {
		return ToolResult{}, nil, errors.New("metaads: object_id is required")
	}
	if strings.TrimSpace(in.ObjectType) == "" {
		return ToolResult{}, nil, errors.New("metaads: object_type is required")
	}
	return c.execute(ctx, SlugCopyAdObject, in)
}

// CreateAdParams holds input parameters for [Client.CreateAd] (METAADS_CREATE_AD).
type CreateAdParams struct {
	// Name: Name of the ad.
	Name string `json:"name"`
	// Status: Initial status of the ad.
	Status string `json:"status,omitzero"`
	// Creative: Creative specifications for the ad.
	Creative json.RawMessage `json:"creative"`
	// AdSetID: ID of the ad set to create the ad in.
	AdSetID string `json:"ad_set_id"`
	// BidAmount: Bid amount in cents (overrides ad set bid).
	BidAmount *int64 `json:"bid_amount,omitzero"`
	// AdAccountID: ID of the ad account (e.g.
	AdAccountID string `json:"ad_account_id"`
	// TrackingSpecs: Tracking specifications for the ad.
	TrackingSpecs []json.RawMessage `json:"tracking_specs,omitzero"`
}

// CreateAd executes METAADS_CREATE_AD (Create Ad).
//
// WARNING: Calling this low-level method directly with Status "ACTIVE" (or
// omitting Status when the account defaults to active) can create a live ad
// that immediately incurs ad spend. Prefer [Client.CreatePausedCampaign] to
// guarantee PAUSED creation.
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateAd(ctx context.Context, in CreateAdParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("metaads: name is required")
	}
	if raw := bytes.TrimSpace(in.Creative); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("metaads: creative is required")
	}
	if strings.TrimSpace(in.AdSetID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_set_id is required")
	}
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugCreateAd, in)
}

// CreateAdAccountAdPlacePageSetsParams holds input parameters for [Client.CreateAdAccountAdPlacePageSets] (METAADS_CREATE_AD_ACCOUNT_AD_PLACE_PAGE_SETS).
type CreateAdAccountAdPlacePageSetsParams struct {
	// Name: Name of The Place PageSet.
	Name string `json:"name"`
	// ParentPage: The parent page ID for all the locations pages.
	ParentPage string `json:"parent_page"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
	// LocationTypes: Type of user location the page set targets (e.g., 'recent', 'home').
	LocationTypes []string `json:"location_types,omitzero"`
	// TargetedAreaType: Optional targeted-area setting for the Page set.
	TargetedAreaType string `json:"targeted_area_type,omitzero"`
}

// CreateAdAccountAdPlacePageSets executes METAADS_CREATE_AD_ACCOUNT_AD_PLACE_PAGE_SETS (Create Ad Account Ad Place Page Sets).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateAdAccountAdPlacePageSets(ctx context.Context, in CreateAdAccountAdPlacePageSetsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("metaads: name is required")
	}
	if strings.TrimSpace(in.ParentPage) == "" {
		return ToolResult{}, nil, errors.New("metaads: parent_page is required")
	}
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugCreateAdAccountAdPlacePageSets, in)
}

// CreateAdAccountAdPlacePageSetsAsyncParams holds input parameters for [Client.CreateAdAccountAdPlacePageSetsAsync] (METAADS_CREATE_AD_ACCOUNT_AD_PLACE_PAGE_SETS_ASYNC).
type CreateAdAccountAdPlacePageSetsAsyncParams struct {
	// Name: Display name for the new place Page set, as text.
	Name string `json:"name"`
	// ParentPage: Numeric ID of the existing parent Facebook Page whose locations form the Page set, from data[].id in METAADS_LIST_OWNED_PAGES.
	ParentPage string `json:"parent_page"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
	// LocationTypes: Array of location categories to target: home or recent.
	LocationTypes []string `json:"location_types,omitzero"`
	// TargetedAreaType: Area selection for the Page set: CUSTOM_RADIUS, MARKETING_AREA or NONE.
	TargetedAreaType string `json:"targeted_area_type,omitzero"`
}

// CreateAdAccountAdPlacePageSetsAsync executes METAADS_CREATE_AD_ACCOUNT_AD_PLACE_PAGE_SETS_ASYNC (Create Ad Account Ad Place Page Sets Async).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateAdAccountAdPlacePageSetsAsync(ctx context.Context, in CreateAdAccountAdPlacePageSetsAsyncParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("metaads: name is required")
	}
	if strings.TrimSpace(in.ParentPage) == "" {
		return ToolResult{}, nil, errors.New("metaads: parent_page is required")
	}
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugCreateAdAccountAdPlacePageSetsAsync, in)
}

// CreateAdAccountAsyncCreativesParams holds input parameters for [Client.CreateAdAccountAsyncCreatives] (METAADS_CREATE_AD_ACCOUNT_ASYNC_CREATIVES).
type CreateAdAccountAsyncCreativesParams struct {
	// Name: Name of async job.
	Name string `json:"name"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
	// CreativeSpec: Specs for ad creative.
	CreativeSpec json.RawMessage `json:"creative_spec"`
	// NotificationURI: If notifications are enabled, specify the URL to send them.
	NotificationURI string `json:"notification_uri,omitzero"`
	// NotificationMode: OFF for no notifications, or ON_COMPLETE to be notified at notification_uri when the job finishes.
	NotificationMode string `json:"notification_mode,omitzero"`
}

// CreateAdAccountAsyncCreatives executes METAADS_CREATE_AD_ACCOUNT_ASYNC_CREATIVES (Create Ad Account Async Creatives).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateAdAccountAsyncCreatives(ctx context.Context, in CreateAdAccountAsyncCreativesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("metaads: name is required")
	}
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	if raw := bytes.TrimSpace(in.CreativeSpec); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("metaads: creative_spec is required")
	}
	return c.execute(ctx, SlugCreateAdAccountAsyncCreatives, in)
}

// CreateAdAccountBlockListDraftsParams holds input parameters for [Client.CreateAdAccountBlockListDrafts] (METAADS_CREATE_AD_ACCOUNT_BLOCK_LIST_DRAFTS).
type CreateAdAccountBlockListDraftsParams struct {
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
	// PublisherURLsFile: File containing publisher URLs to include in the blocklist draft.
	PublisherURLsFile json.RawMessage `json:"publisher_urls_file"`
}

// CreateAdAccountBlockListDrafts executes METAADS_CREATE_AD_ACCOUNT_BLOCK_LIST_DRAFTS (Create Ad Account Block List Drafts).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateAdAccountBlockListDrafts(ctx context.Context, in CreateAdAccountBlockListDraftsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	if raw := bytes.TrimSpace(in.PublisherURLsFile); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("metaads: publisher_urls_file is required")
	}
	return c.execute(ctx, SlugCreateAdAccountBlockListDrafts, in)
}

// CreateAdAccountLabelsParams holds input parameters for [Client.CreateAdAccountLabels] (METAADS_CREATE_AD_ACCOUNT_LABELS).
type CreateAdAccountLabelsParams struct {
	// Name: AdLabel name.
	Name string `json:"name"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
}

// CreateAdAccountLabels executes METAADS_CREATE_AD_ACCOUNT_LABELS (Create Ad Account Labels).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateAdAccountLabels(ctx context.Context, in CreateAdAccountLabelsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("metaads: name is required")
	}
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugCreateAdAccountLabels, in)
}

// CreateAdAccountMessageCampaignParams holds input parameters for [Client.CreateAdAccountMessageCampaign] (METAADS_CREATE_AD_ACCOUNT_MESSAGE_CAMPAIGN).
type CreateAdAccountMessageCampaignParams struct {
	// Name: Display name for the new messaging campaign, as text.
	Name string `json:"name"`
	// PageID: Numeric ID of the existing Facebook Page sending the campaign's messages, from data[].id in METAADS_GET_PAGE_ACCOUNTS.
	PageID string `json:"page_id"`
	// EndTime: Campaign stop time as a datetime string or Unix timestamp; must be after start_time.
	EndTime string `json:"end_time,omitzero"`
	// PixelID: Numeric ID of an active existing Meta Pixel for offsite conversion attribution, supplied as a decimal string from pixels[].id in...
	PixelID string `json:"pixel_id,omitzero"`
	// BidAmount: Bid amount in the smallest unit of the account currency (cents for USD).
	BidAmount *int64 `json:"bid_amount,omitzero"`
	// StartTime: Campaign delivery start time as a datetime string or Unix timestamp.
	StartTime string `json:"start_time,omitzero"`
	// DailyBudget: Daily budget in the smallest unit of the account currency (cents for USD).
	DailyBudget *int64 `json:"daily_budget,omitzero"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
	// LifetimeBudget: Lifetime budget in the smallest unit of the account currency (cents for USD).
	LifetimeBudget *int64 `json:"lifetime_budget,omitzero"`
}

// CreateAdAccountMessageCampaign executes METAADS_CREATE_AD_ACCOUNT_MESSAGE_CAMPAIGN (Create Ad Account Message Campaign).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) CreateAdAccountMessageCampaign(ctx context.Context, in CreateAdAccountMessageCampaignParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("metaads: name is required")
	}
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("metaads: page_id is required")
	}
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugCreateAdAccountMessageCampaign, in)
}

// CreateAdAccountMessagesParams holds input parameters for [Client.CreateAdAccountMessages] (METAADS_CREATE_AD_ACCOUNT_MESSAGES).
type CreateAdAccountMessagesParams struct {
	// Message: Message object containing the attachment to send.
	Message json.RawMessage `json:"message"`
	// TestSend: Set true to send a free test to a subscribed person who manages the Page instead of a regular marketing message.
	TestSend *bool `json:"test_send,omitzero"`
	// MessageID: Numeric marketing message campaign ID returned as result.id by METAADS_CREATE_AD_ACCOUNT_MESSAGE_CAMPAIGN.
	MessageID string `json:"message_id"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
	// CustomAudienceID: Optional audience identifier; does not replace the required recipient subscription token.
	CustomAudienceID string `json:"custom_audience_id,omitzero"`
	// MessengerDeliveryData: Messenger delivery data containing the recipient subscription token.
	MessengerDeliveryData json.RawMessage `json:"messenger_delivery_data"`
	// MinConversationGapSeconds: Optional minimum gap in seconds since organic Messenger activity between the Page and recipient.
	MinConversationGapSeconds *int64 `json:"min_conversation_gap_seconds,omitzero"`
}

// CreateAdAccountMessages executes METAADS_CREATE_AD_ACCOUNT_MESSAGES (Create Ad Account Messages).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) CreateAdAccountMessages(ctx context.Context, in CreateAdAccountMessagesParams) (ToolResult, *composio.Response, error) {
	if raw := bytes.TrimSpace(in.Message); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("metaads: message is required")
	}
	if strings.TrimSpace(in.MessageID) == "" {
		return ToolResult{}, nil, errors.New("metaads: message_id is required")
	}
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	if raw := bytes.TrimSpace(in.MessengerDeliveryData); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("metaads: messenger_delivery_data is required")
	}
	return c.execute(ctx, SlugCreateAdAccountMessages, in)
}

// CreateAdAccountPixelsParams holds input parameters for [Client.CreateAdAccountPixels] (METAADS_CREATE_AD_ACCOUNT_PIXELS).
type CreateAdAccountPixelsParams struct {
	// Name: Name of the pixel.
	Name string `json:"name,omitzero"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
}

// CreateAdAccountPixels executes METAADS_CREATE_AD_ACCOUNT_PIXELS (Create Ad Account Pixels).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateAdAccountPixels(ctx context.Context, in CreateAdAccountPixelsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugCreateAdAccountPixels, in)
}

// CreateAdAccountPlayablesParams holds input parameters for [Client.CreateAdAccountPlayables] (METAADS_CREATE_AD_ACCOUNT_PLAYABLES).
type CreateAdAccountPlayablesParams struct {
	// Name: The name of the playable asset.
	Name string `json:"name"`
	// AppID: Numeric ID of an existing app associated with the playable asset, from data[].id in METAADS_LIST_OWNED_APPS for a business-owned app.
	AppID string `json:"app_id,omitzero"`
	// Source: HTML playable asset file to upload.
	Source json.RawMessage `json:"source,omitzero"`
	// SessionID: Existing playable upload session identifier.
	SessionID string `json:"session_id,omitzero"`
	// SourceURL: URL of the playable asset to upload.
	SourceURL string `json:"source_url,omitzero"`
	// SourceZip: ZIP archive file containing the playable asset to upload.
	SourceZip json.RawMessage `json:"source_zip,omitzero"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
}

// CreateAdAccountPlayables executes METAADS_CREATE_AD_ACCOUNT_PLAYABLES (Create Ad Account Playables).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateAdAccountPlayables(ctx context.Context, in CreateAdAccountPlayablesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("metaads: name is required")
	}
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugCreateAdAccountPlayables, in)
}

// CreateAdAccountProductAudiencesParams holds input parameters for [Client.CreateAdAccountProductAudiences] (METAADS_CREATE_AD_ACCOUNT_PRODUCT_AUDIENCES).
type CreateAdAccountProductAudiencesParams struct {
	// Name: Name of the audience.
	Name string `json:"name"`
	// Subtype: Audience subtype.
	Subtype string `json:"subtype,omitzero"`
	// Exclusions: Product-audience exclusion rules as provider objects.
	Exclusions []json.RawMessage `json:"exclusions,omitzero"`
	// Inclusions: Product-audience inclusion rules as provider objects.
	Inclusions []json.RawMessage `json:"inclusions,omitzero"`
	// Description: Optional human-readable notes describing this audience's purpose.
	Description string `json:"description,omitzero"`
	// IsSnapshot: Optional audience snapshot setting; Meta does not document its effect for this operation; usually omit.
	IsSnapshot *bool `json:"is_snapshot,omitzero"`
	// ContentType: Catalog item type used for the audience, such as PRODUCT, HOTEL or VEHICLE; match the product set's content.
	ContentType string `json:"content_type,omitzero"`
	// OptOutLink: Optional URL where people can opt out of the audience.
	OptOutLink string `json:"opt_out_link,omitzero"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
	// EventSources: Array of {"id": event source ID, "type": APP, OFFLINE_EVENTS, PAGE or PIXEL}.
	EventSources []json.RawMessage `json:"event_sources,omitzero"`
	// IsValueBased: Optional flag for a value-based audience whose members carry customer values; omit unless using a value-based audience setup.
	IsValueBased *bool `json:"is_value_based,omitzero"`
	// ProductSetID: Product set ID from METAADS_LIST_CATALOG_PRODUCT_SETS.
	ProductSetID string `json:"product_set_id"`
	// AllowedDomains: Optional domain restrictions for the audience; Meta does not document the domain value format for this operation; usually omit.
	AllowedDomains []string `json:"allowed_domains,omitzero"`
	// ClaimObjective: Optional audience claim category, such as PRODUCT or COLLABORATIVE_ADS.
	ClaimObjective string `json:"claim_objective,omitzero"`
	// CreationParams: Optional additional audience-creation settings; Meta does not document their member format; usually omit.
	CreationParams json.RawMessage `json:"creation_params,omitzero"`
	// EventSourceGroup: Optional existing event source group identifier for the audience.
	EventSourceGroup string `json:"event_source_group,omitzero"`
	// InclusionOperator: Operator combining audience inclusion rules; sent as Meta's inclusionOperator.
	InclusionOperator string `json:"inclusion_operator,omitzero"`
	// ParentAudienceID: Optional existing parent audience identifier; Meta does not document parent-child setup rules here; usually omit.
	ParentAudienceID string `json:"parent_audience_id,omitzero"`
	// RevSharePolicyID: Optional existing revenue-sharing policy identifier; Meta does not document its use for this operation; usually omit.
	RevSharePolicyID string `json:"rev_share_policy_id,omitzero"`
	// AssociatedAudienceID: Optional existing audience identifier to associate; Meta does not document the association rules for this operation; usually omit.
	AssociatedAudienceID string `json:"associated_audience_id,omitzero"`
	// EnableFetchOrCreate: Optional reuse flag for audience creation; Meta does not document its matching criteria for this operation; usually omit.
	EnableFetchOrCreate *bool `json:"enable_fetch_or_create,omitzero"`
}

// CreateAdAccountProductAudiences executes METAADS_CREATE_AD_ACCOUNT_PRODUCT_AUDIENCES (Create Ad Account Product Audiences).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateAdAccountProductAudiences(ctx context.Context, in CreateAdAccountProductAudiencesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("metaads: name is required")
	}
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	if strings.TrimSpace(in.ProductSetID) == "" {
		return ToolResult{}, nil, errors.New("metaads: product_set_id is required")
	}
	return c.execute(ctx, SlugCreateAdAccountProductAudiences, in)
}

// CreateAdAccountPublisherBlockListsParams holds input parameters for [Client.CreateAdAccountPublisherBlockLists] (METAADS_CREATE_AD_ACCOUNT_PUBLISHER_BLOCK_LISTS).
type CreateAdAccountPublisherBlockListsParams struct {
	// Name: Name of the block list.
	Name string `json:"name,omitzero"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
}

// CreateAdAccountPublisherBlockLists executes METAADS_CREATE_AD_ACCOUNT_PUBLISHER_BLOCK_LISTS (Create Ad Account Publisher Block Lists).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateAdAccountPublisherBlockLists(ctx context.Context, in CreateAdAccountPublisherBlockListsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugCreateAdAccountPublisherBlockLists, in)
}

// CreateAdAccountReachFrequencyPredictionsParams holds input parameters for [Client.CreateAdAccountReachFrequencyPredictions] (METAADS_CREATE_AD_ACCOUNT_REACH_FREQUENCY_PREDICTIONS).
type CreateAdAccountReachFrequencyPredictionsParams struct {
	// Reach: The desired reach of the set, must be at least the minimum reach for the target country.
	Reach *int64 `json:"reach,omitzero"`
	// Action: Prediction operation: quote for an estimate, reserve to reserve inventory, or cancel to cancel a reservation.
	Action string `json:"action,omitzero"`
	// Budget: Expected lifetime budget in cents in the currency for the ad account.
	Budget *int64 `json:"budget,omitzero"`
	// DealID: The ID of the deal which this prediction belongs to.
	DealID string `json:"deal_id,omitzero"`
	// EndTime: Same as stop_time.
	EndTime *int64 `json:"end_time,omitzero"`
	// Objective: Default value: REACH.
	Objective string `json:"objective,omitzero"`
	// StopTime: Unix timestamp for the set stop time.
	StopTime *int64 `json:"stop_time,omitzero"`
	// AdFormats: Optional array of ad-format objects.
	AdFormats []json.RawMessage `json:"ad_formats,omitzero"`
	// Exceptions: Optional exceptions flag.
	Exceptions *bool `json:"exceptions,omitzero"`
	// GrpBuying: Optional GRP-buying flag.
	GrpBuying *bool `json:"grp_buying,omitzero"`
	// Impression: Optional impression count as a nonnegative integer.
	Impression *int64 `json:"impression,omitzero"`
	// StartTime: Unix timestamp for the set start time.
	StartTime *int64 `json:"start_time,omitzero"`
	// TargetCpm: Optional target cost per thousand impressions.
	TargetCpm *int64 `json:"target_cpm,omitzero"`
	// BuyingType: Buying model for the prediction; choose a supported value such as AUCTION or RESERVED.
	BuyingType string `json:"buying_type,omitzero"`
	// TargetSpec: Targeting spec object, at most 65000 characters when serialized.
	TargetSpec json.RawMessage `json:"target_spec,omitzero"`
	// IsFullView: Optional full-view flag.
	IsFullView *bool `json:"is_full_view,omitzero"`
	// ProductType: Prediction product: ADS_BURST, ADS_SUPER_BURST, REELS_TRENDING_ADS or STANDARD.
	ProductType string `json:"product_type,omitzero"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
	// FrequencyCap: Frequency cap for interval_frequency_cap_reset_period when supplied, otherwise for the campaign lifetime.
	FrequencyCap *int64 `json:"frequency_cap,omitzero"`
	// DestinationID: ID of the promoted Page or app, used for Page- or app-specific reach and cost predictions.
	DestinationID string `json:"destination_id,omitzero"`
	// IsBonusMedia: Optional bonus-media flag.
	IsBonusMedia *bool `json:"is_bonus_media,omitzero"`
	// DestinationIDs: Array of ID's of the Facebook Page or App which the ad promotes.
	DestinationIDs []json.RawMessage `json:"destination_ids,omitzero"`
	// ExpirationTime: Optional prediction expiration time.
	ExpirationTime *int64 `json:"expiration_time,omitzero"`
	// PredictionMode: Set 0 to create a prediction of budget based on expected reach.
	PredictionMode *int64 `json:"prediction_mode,omitzero"`
	// NumCurvePoints: Number of curve points to return, at most 800; omit to use Meta's default.
	NumCurvePoints *int64 `json:"num_curve_points,omitzero"`
	// RfPredictionID: ID of an existing reach-and-frequency prediction from result.data[].id in METAADS_GET_AD_ACCOUNT_REACH_FREQUENCY_PREDICTIONS; request...
	RfPredictionID string `json:"rf_prediction_id,omitzero"`
	// StoryEventType: Mobile-device ad-format flag, required when targeting all mobile devices: 0 for neither video nor canvas, 128 for video, 256 for canvas,...
	StoryEventType *int64 `json:"story_event_type,omitzero"`
	// TargetFrequency: Target number of impressions per person for the frequency period; the Target Frequency counterpart of frequency_cap.
	TargetFrequency *int64 `json:"target_frequency,omitzero"`
	// CampaignGroupID: The ID of the campaign which this prediction belongs to.
	CampaignGroupID string `json:"campaign_group_id,omitzero"`
	// InstreamPackages: Instream package of the campaign.
	InstreamPackages []json.RawMessage `json:"instream_packages,omitzero"`
	// OptimizationGoal: Optimization goal for the prediction, as a string.
	OptimizationGoal string `json:"optimization_goal,omitzero"`
	// IsConversionGoal: Optional conversion-goal flag.
	IsConversionGoal *bool `json:"is_conversion_goal,omitzero"`
	// IsReservedBuying: Optional reserved-buying flag.
	IsReservedBuying *bool `json:"is_reserved_buying,omitzero"`
	// DayPartingSchedule: Daily delivery schedules as provider objects requiring start_minute and end_minute (zero-based integer minutes of the day) and days...
	DayPartingSchedule []json.RawMessage `json:"day_parting_schedule,omitzero"`
	// ExistingCampaignID: Numeric ID of an existing campaign associated with the prediction, from data[].id in METAADS_LIST_CAMPAIGNS.
	ExistingCampaignID string `json:"existing_campaign_id,omitzero"`
	// TrendingTopicsSpec: Reels Trending Ads object with is_all_trending (boolean, default false), is_special_budget_alloc (boolean, default false) and...
	TrendingTopicsSpec json.RawMessage `json:"trending_topics_spec,omitzero"`
	// IsBalancedFrequency: Set true when using frequency_cap or interval_frequency_cap_reset_period to enable balanced-frequency controls.
	IsBalancedFrequency *bool `json:"is_balanced_frequency,omitzero"`
	// RfPredictionIDToShare: ID of a previously created prediction.
	RfPredictionIDToShare string `json:"rf_prediction_id_to_share,omitzero"`
	// AuctionEntryOptionIndex: Optional auction-entry option index as a nonnegative integer.
	AuctionEntryOptionIndex *int64 `json:"auction_entry_option_index,omitzero"`
	// IsHigherAverageFrequency: Optional higher-average-frequency flag.
	IsHigherAverageFrequency *bool `json:"is_higher_average_frequency,omitzero"`
	// RfPredictionIDToRelease: ID of an existing reach-and-frequency prediction to release, from result.data[].id in...
	RfPredictionIDToRelease string `json:"rf_prediction_id_to_release,omitzero"`
	// VideoViewLengthConstraint: Optional video-view length constraint.
	VideoViewLengthConstraint *int64 `json:"video_view_length_constraint,omitzero"`
	// TargetFrequencyResetPeriod: Target Frequency reset period, the counterpart of interval_frequency_cap_reset_period.
	TargetFrequencyResetPeriod *int64 `json:"target_frequency_reset_period,omitzero"`
	// IsReachAndFrequencyIoBuying: Optional reach-and-frequency insertion-order buying flag.
	IsReachAndFrequencyIoBuying *bool `json:"is_reach_and_frequency_io_buying,omitzero"`
	// IntervalFrequencyCapResetPeriod: Custom period to reset frequency cap.
	IntervalFrequencyCapResetPeriod *int64 `json:"interval_frequency_cap_reset_period,omitzero"`
}

// CreateAdAccountReachFrequencyPredictions executes METAADS_CREATE_AD_ACCOUNT_REACH_FREQUENCY_PREDICTIONS (Create Ad Account Reach Frequency Predictions).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateAdAccountReachFrequencyPredictions(ctx context.Context, in CreateAdAccountReachFrequencyPredictionsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugCreateAdAccountReachFrequencyPredictions, in)
}

// CreateAdAccountRulesParams holds input parameters for [Client.CreateAdAccountRules] (METAADS_CREATE_AD_ACCOUNT_RULES).
type CreateAdAccountRulesParams struct {
	// Name: Name of the rule.
	Name string `json:"name"`
	// Status: The status of a rule.
	Status string `json:"status,omitzero"`
	// AccountID: Leave empty. The account comes from ad_account_id.
	AccountID string `json:"account_id,omitzero"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
	// ScheduleSpec: Object with schedule_type (DAILY, HOURLY, SEMI_HOURLY, CUSTOM) and, for CUSTOM, schedule: a list of {start_minute, end_minute, days}.
	ScheduleSpec json.RawMessage `json:"schedule_spec,omitzero"`
	// ExecutionSpec: Provider rule-execution object requiring execution_type.
	ExecutionSpec json.RawMessage `json:"execution_spec"`
	// EvaluationSpec: Provider rule-evaluation object requiring evaluation_type (SCHEDULE or TRIGGER) and filters.
	EvaluationSpec json.RawMessage `json:"evaluation_spec"`
	// UiCreationSource: Optional enum identifying the Meta interface where the rule was created, such as RULES_MANAGEMENT_PAGE_TOP_NAV; usually omit for...
	UiCreationSource string `json:"ui_creation_source,omitzero"`
	// RecommendedRuleKey: Provider key identifying the recommended rule.
	RecommendedRuleKey string `json:"recommended_rule_key,omitzero"`
}

// CreateAdAccountRules executes METAADS_CREATE_AD_ACCOUNT_RULES (Create Ad Account Rules).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateAdAccountRules(ctx context.Context, in CreateAdAccountRulesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("metaads: name is required")
	}
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	if raw := bytes.TrimSpace(in.ExecutionSpec); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("metaads: execution_spec is required")
	}
	if raw := bytes.TrimSpace(in.EvaluationSpec); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("metaads: evaluation_spec is required")
	}
	return c.execute(ctx, SlugCreateAdAccountRules, in)
}

// CreateAdAccountValueRuleSetParams holds input parameters for [Client.CreateAdAccountValueRuleSet] (METAADS_CREATE_AD_ACCOUNT_VALUE_RULE_SET).
type CreateAdAccountValueRuleSetParams struct {
	// Name: Display name for the new value rule set.
	Name string `json:"name"`
	// Rules: Value rules. Each needs name, adjust_sign (INCREASE or DECREASE), adjust_value (percent: 1-1000 to increase, 1-90 to decrease) and...
	Rules []json.RawMessage `json:"rules"`
	// Origin: Origin of the value-rule set.
	Origin string `json:"origin,omitzero"`
	// EntryPoint: Optional entry-point label for rule-set creation.
	EntryPoint string `json:"entry_point,omitzero"`
	// ProductType: Optional product category for the rule set; choose one of the listed values, or omit for Meta's default.
	ProductType string `json:"product_type,omitzero"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
}

// CreateAdAccountValueRuleSet executes METAADS_CREATE_AD_ACCOUNT_VALUE_RULE_SET (Create Ad Account Value Rule Set).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateAdAccountValueRuleSet(ctx context.Context, in CreateAdAccountValueRuleSetParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("metaads: name is required")
	}
	if in.Rules == nil {
		return ToolResult{}, nil, errors.New("metaads: rules is required")
	}
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugCreateAdAccountValueRuleSet, in)
}

// CreateAdCreativeParams holds input parameters for [Client.CreateAdCreative] (METAADS_CREATE_AD_CREATIVE).
type CreateAdCreativeParams struct {
	// Name: Name of your ad creative.
	Name string `json:"name"`
	// Creative: The creative specifications for your ad.
	Creative json.RawMessage `json:"creative"`
	// AccountID: The ad account ID where you want to create the creative.
	AccountID string `json:"account_id"`
}

// CreateAdCreative executes METAADS_CREATE_AD_CREATIVE (Create Ad Creative).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateAdCreative(ctx context.Context, in CreateAdCreativeParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("metaads: name is required")
	}
	if raw := bytes.TrimSpace(in.Creative); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("metaads: creative is required")
	}
	if strings.TrimSpace(in.AccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: account_id is required")
	}
	return c.execute(ctx, SlugCreateAdCreative, in)
}

// CreateAdObjectBudgetScheduleParams holds input parameters for [Client.CreateAdObjectBudgetSchedule] (METAADS_CREATE_AD_OBJECT_BUDGET_SCHEDULE).
type CreateAdObjectBudgetScheduleParams struct {
	// TimeEnd: End time as Unix seconds, on a 15-minute boundary and at least three hours after time_start.
	TimeEnd int64 `json:"time_end"`
	// ObjectID: Numeric ID of a campaign using campaign budget optimization (CBO), or an ad set.
	ObjectID string `json:"object_id"`
	// TimeStart: Future start time as Unix seconds, aligned to a 15-minute boundary (divisible by 900).
	TimeStart int64 `json:"time_start"`
	// BudgetValue: Amount of budget increase during the high-demand period, not the total budget.
	BudgetValue int64 `json:"budget_value"`
	// BudgetValueType: Whether budget_value increases the budget by an absolute amount (ABSOLUTE) or a multiplier value (MULTIPLIER).
	BudgetValueType string `json:"budget_value_type"`
}

// CreateAdObjectBudgetSchedule executes METAADS_CREATE_AD_OBJECT_BUDGET_SCHEDULE (Create Ad Object Budget Schedule).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) CreateAdObjectBudgetSchedule(ctx context.Context, in CreateAdObjectBudgetScheduleParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ObjectID) == "" {
		return ToolResult{}, nil, errors.New("metaads: object_id is required")
	}
	if strings.TrimSpace(in.BudgetValueType) == "" {
		return ToolResult{}, nil, errors.New("metaads: budget_value_type is required")
	}
	return c.execute(ctx, SlugCreateAdObjectBudgetSchedule, in)
}

// CreateAdSetParams holds input parameters for [Client.CreateAdSet] (METAADS_CREATE_AD_SET).
type CreateAdSetParams struct {
	// Name: Name of the ad set.
	Name string `json:"name"`
	// Status: Initial status of the ad set.
	Status string `json:"status,omitzero"`
	// EndTime: End time in ISO 8601 format.
	EndTime string `json:"end_time,omitzero"`
	// Targeting: Targeting specifications for the ad set.
	Targeting json.RawMessage `json:"targeting"`
	// AccountID: ID of the ad account to create the ad set in.
	AccountID string `json:"account_id"`
	// BidAmount: Bid amount in cents.
	BidAmount *int64 `json:"bid_amount,omitzero"`
	// StartTime: Start time in ISO 8601 format.
	StartTime string `json:"start_time,omitzero"`
	// CampaignID: ID of the campaign to create the ad set in.
	CampaignID string `json:"campaign_id"`
	// BidStrategy: Bid strategy for the ad set.
	BidStrategy string `json:"bid_strategy,omitzero"`
	// DailyBudget: Average daily budget for this ad set in account currency.
	DailyBudget *float64 `json:"daily_budget,omitzero"`
	// BillingEvent: The billing event for the ad set.
	BillingEvent string `json:"billing_event"`
	// BidConstraints: Bid constraint values for bid strategies that require them.
	BidConstraints json.RawMessage `json:"bid_constraints,omitzero"`
	// LifetimeBudget: Lifetime budget limit for this ad set in account currency.
	LifetimeBudget *float64 `json:"lifetime_budget,omitzero"`
	// PromotedObject: Object promoted by the ad set.
	PromotedObject json.RawMessage `json:"promoted_object,omitzero"`
	// OptimizationGoal: The optimization goal for the ad set.
	OptimizationGoal string `json:"optimization_goal"`
}

// CreateAdSet executes METAADS_CREATE_AD_SET (Create Ad Set).
//
// WARNING: Calling this low-level method directly with Status "ACTIVE" (or
// omitting Status when the account defaults to active) can create a live ad
// set that immediately incurs ad spend. Prefer [Client.CreatePausedCampaign]
// to guarantee PAUSED creation.
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateAdSet(ctx context.Context, in CreateAdSetParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("metaads: name is required")
	}
	if raw := bytes.TrimSpace(in.Targeting); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("metaads: targeting is required")
	}
	if strings.TrimSpace(in.AccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: account_id is required")
	}
	if strings.TrimSpace(in.CampaignID) == "" {
		return ToolResult{}, nil, errors.New("metaads: campaign_id is required")
	}
	if strings.TrimSpace(in.BillingEvent) == "" {
		return ToolResult{}, nil, errors.New("metaads: billing_event is required")
	}
	if strings.TrimSpace(in.OptimizationGoal) == "" {
		return ToolResult{}, nil, errors.New("metaads: optimization_goal is required")
	}
	return c.execute(ctx, SlugCreateAdSet, in)
}

// CreateAdStudyParams holds input parameters for [Client.CreateAdStudy] (METAADS_CREATE_AD_STUDY).
type CreateAdStudyParams struct {
	// Name: Name of the ad study.
	Name string `json:"name"`
	// Type: Meta ad-study type.
	Type string `json:"type,omitzero"`
	// Cells: Study cells and the campaigns, ad sets, ads, or ad accounts each tests.
	Cells []json.RawMessage `json:"cells"`
	// Viewers: Positive numeric Meta user IDs allowed to view the study.
	Viewers []string `json:"viewers,omitzero"`
	// EndTime: Study end time as a Unix timestamp in seconds.
	EndTime int64 `json:"end_time"`
	// Objectives: Meta study objective objects.
	Objectives []json.RawMessage `json:"objectives,omitzero"`
	// StartTime: Study start time as a Unix timestamp in seconds.
	StartTime int64 `json:"start_time"`
	// BusinessID: Numeric ID of the Meta business that will own the ad study.
	BusinessID string `json:"business_id"`
	// Description: Optional description of the ad study.
	Description string `json:"description,omitzero"`
	// ClientBusiness: Numeric ID of the client business.
	ClientBusiness string `json:"client_business,omitzero"`
	// ConfidenceLevel: Statistical confidence level for the study.
	ConfidenceLevel *float64 `json:"confidence_level,omitzero"`
	// CooldownStartTime: Cooldown start time as a Unix timestamp in seconds.
	CooldownStartTime *int64 `json:"cooldown_start_time,omitzero"`
	// CreativeTestConfig: Meta creative-test configuration object.
	CreativeTestConfig json.RawMessage `json:"creative_test_config,omitzero"`
	// ObservationEndTime: Observation end time as a Unix timestamp in seconds.
	ObservationEndTime *int64 `json:"observation_end_time,omitzero"`
}

// CreateAdStudy executes METAADS_CREATE_AD_STUDY (Create Ad Study).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateAdStudy(ctx context.Context, in CreateAdStudyParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("metaads: name is required")
	}
	if in.Cells == nil {
		return ToolResult{}, nil, errors.New("metaads: cells is required")
	}
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	return c.execute(ctx, SlugCreateAdStudy, in)
}

// CreateAdVideoParams holds input parameters for [Client.CreateAdVideo] (METAADS_CREATE_AD_VIDEO).
type CreateAdVideoParams struct {
	// Name: Optional internal name for the ad video.
	Name string `json:"name,omitzero"`
	// Title: Optional title for the ad video.
	Title string `json:"title,omitzero"`
	// Video: One local video file to upload directly, up to 100 MiB.
	Video json.RawMessage `json:"video,omitzero"`
	// FileURL: Public HTTP(S) URL that Meta can fetch for the video.
	FileURL string `json:"file_url,omitzero"`
	// Description: Optional description for the ad video.
	Description string `json:"description,omitzero"`
	// AdAccountID: Numeric ad account ID, with or without the act_ prefix.
	AdAccountID string `json:"ad_account_id"`
}

// CreateAdVideo executes METAADS_CREATE_AD_VIDEO (Create Ad Video).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateAdVideo(ctx context.Context, in CreateAdVideoParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugCreateAdVideo, in)
}

// CreateAdVideoCommentsParams holds input parameters for [Client.CreateAdVideoComments] (METAADS_CREATE_AD_VIDEO_COMMENTS).
type CreateAdVideoCommentsParams struct {
	// Text: Same as message. Supply message (or an attachment input).
	Text string `json:"text,omitzero"`
	// Message: Comment text. Supply message (or an attachment input).
	Message string `json:"message,omitzero"`
	// PageID: Numeric ID of the Page owning the video.
	PageID string `json:"page_id"`
	// Tracking: Optional comment-tracking string.
	Tracking string `json:"tracking,omitzero"`
	// ObjectID: Optional existing Meta object ID associated with the comment.
	ObjectID string `json:"object_id,omitzero"`
	// IsOffline: Optional offline-comment flag.
	IsOffline *bool `json:"is_offline,omitzero"`
	// AdVideoID: Numeric ID of the ad video.
	AdVideoID string `json:"ad_video_id"`
	// AttachmentID: ID of an existing uploaded attachment to include in the comment.
	AttachmentID string `json:"attachment_id,omitzero"`
	// NectarModule: Optional module label for the comment.
	NectarModule string `json:"nectar_module,omitzero"`
	// AttachmentURL: URL of the image or other attachment to include in the comment.
	AttachmentURL string `json:"attachment_url,omitzero"`
	// FeedbackSource: Optional feedback-source string.
	FeedbackSource string `json:"feedback_source,omitzero"`
	// ParentCommentID: ID of the comment to reply to, exactly as returned by Meta.
	ParentCommentID string `json:"parent_comment_id,omitzero"`
	// AttachmentShareURL: URL to share as the comment attachment.
	AttachmentShareURL string `json:"attachment_share_url,omitzero"`
	// CommentPrivacyValue: Privacy setting for the new comment; choose a supported value.
	CommentPrivacyValue string `json:"comment_privacy_value,omitzero"`
	// FacepileMentionedIDs: Optional array of existing Meta IDs for mentioned people.
	FacepileMentionedIDs []string `json:"facepile_mentioned_ids,omitzero"`
}

// CreateAdVideoComments executes METAADS_CREATE_AD_VIDEO_COMMENTS (Create Ad Video Comments).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateAdVideoComments(ctx context.Context, in CreateAdVideoCommentsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("metaads: page_id is required")
	}
	if strings.TrimSpace(in.AdVideoID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_video_id is required")
	}
	return c.execute(ctx, SlugCreateAdVideoComments, in)
}

// CreateAdVideoPollsParams holds input parameters for [Client.CreateAdVideoPolls] (METAADS_CREATE_AD_VIDEO_POLLS).
type CreateAdVideoPollsParams struct {
	// Options: Answer choices shown to viewers, as an array of strings, for example ["Yes", "No"].
	Options []string `json:"options"`
	// Question: Question text viewers will answer in the video poll.
	Question string `json:"question"`
	// AdVideoID: Numeric ID of the ad video.
	AdVideoID string `json:"ad_video_id"`
	// DefaultOpen: Optional initial poll-open setting; Meta does not document its display behavior; usually omit.
	DefaultOpen *bool `json:"default_open,omitzero"`
	// ShowResults: Optional poll-results display setting; Meta does not document when results become visible; usually omit.
	ShowResults *bool `json:"show_results,omitzero"`
	// ShowGradient: Optional poll gradient-display setting; Meta does not document its display behavior; usually omit.
	ShowGradient *bool `json:"show_gradient,omitzero"`
	// CorrectOption: Number of the correct answer in options, counting from 1.
	CorrectOption *int64 `json:"correct_option,omitzero"`
	// CloseAfterVoting: Optional control for closing the poll after a vote; Meta does not document its display behavior; usually omit.
	CloseAfterVoting *bool `json:"close_after_voting,omitzero"`
}

// CreateAdVideoPolls executes METAADS_CREATE_AD_VIDEO_POLLS (Create Ad Video Polls).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateAdVideoPolls(ctx context.Context, in CreateAdVideoPollsParams) (ToolResult, *composio.Response, error) {
	if in.Options == nil {
		return ToolResult{}, nil, errors.New("metaads: options is required")
	}
	if strings.TrimSpace(in.Question) == "" {
		return ToolResult{}, nil, errors.New("metaads: question is required")
	}
	if strings.TrimSpace(in.AdVideoID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_video_id is required")
	}
	return c.execute(ctx, SlugCreateAdVideoPolls, in)
}

// CreateBusinessAdAccountParams holds input parameters for [Client.CreateBusinessAdAccount] (METAADS_CREATE_BUSINESS_AD_ACCOUNT).
type CreateBusinessAdAccountParams struct {
	// Name: The name of the ad account.
	Name string `json:"name"`
	// Invoice: If business manager has Business Manager Owned Normal Credit Line on file on the FB CRM, it will attach the ad account to that credit line.
	Invoice *bool `json:"invoice,omitzero"`
	// Partner: The advertising partner for this account, if there is one.
	Partner string `json:"partner"`
	// Currency: The currency used for the account.
	Currency string `json:"currency"`
	// PoNumber: Purchase order number.
	PoNumber string `json:"po_number,omitzero"`
	// FundingID: ID of the payment method.
	FundingID string `json:"funding_id,omitzero"`
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
	// TimezoneID: Numeric Meta timezone ID, from https://developers.facebook.com/docs/marketing-api/reference/ad-account/timezone-ids/ (for example 1 =...
	TimezoneID int64 `json:"timezone_id"`
	// MediaAgency: The agency, this could be your own business.
	MediaAgency string `json:"media_agency"`
	// EndAdvertiser: End advertiser Page alias/ID or App ID, or NONE or UNFOUND.
	EndAdvertiser string `json:"end_advertiser"`
	// IsDirectSales: Whether the corporate sales channel is direct sales; sent as Meta's io field.
	IsDirectSales *bool `json:"is_direct_sales,omitzero"`
	// InvoiceGroupID: The ID of the invoice group this adaccount should be enrolled in.
	InvoiceGroupID string `json:"invoice_group_id,omitzero"`
	// InvoicingEmails: Emails addressed where invoices will be sent.
	InvoicingEmails []string `json:"invoicing_emails,omitzero"`
	// AdAccountCreatedFromBmFlag: Optional Business Manager account-creation flag.
	AdAccountCreatedFromBmFlag *bool `json:"ad_account_created_from_bm_flag,omitzero"`
}

// CreateBusinessAdAccount executes METAADS_CREATE_BUSINESS_AD_ACCOUNT (Create Business Ad Account).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) CreateBusinessAdAccount(ctx context.Context, in CreateBusinessAdAccountParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("metaads: name is required")
	}
	if strings.TrimSpace(in.Partner) == "" {
		return ToolResult{}, nil, errors.New("metaads: partner is required")
	}
	if strings.TrimSpace(in.Currency) == "" {
		return ToolResult{}, nil, errors.New("metaads: currency is required")
	}
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	if strings.TrimSpace(in.MediaAgency) == "" {
		return ToolResult{}, nil, errors.New("metaads: media_agency is required")
	}
	if strings.TrimSpace(in.EndAdvertiser) == "" {
		return ToolResult{}, nil, errors.New("metaads: end_advertiser is required")
	}
	return c.execute(ctx, SlugCreateBusinessAdAccount, in)
}

// CreateBusinessAdsDatasetParams holds input parameters for [Client.CreateBusinessAdsDataset] (METAADS_CREATE_BUSINESS_ADS_DATASET).
type CreateBusinessAdsDatasetParams struct {
	// Name: Display name for the new advertising dataset, as text.
	Name string `json:"name"`
	// AppID: Numeric ID of an existing app to associate with the dataset, from data[].id in METAADS_LIST_OWNED_APPS for a business-owned app.
	AppID string `json:"app_id,omitzero"`
	// IsCRM: Whether this is a CRM dataset.
	IsCRM *bool `json:"is_crm,omitzero"`
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
	// AdAccountID: ID of an existing ad account to associate with the dataset, from data[].id in METAADS_LIST_BUSINESS_AD_ACCOUNTS.
	AdAccountID string `json:"ad_account_id,omitzero"`
}

// CreateBusinessAdsDataset executes METAADS_CREATE_BUSINESS_ADS_DATASET (Create Business Ads Dataset).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateBusinessAdsDataset(ctx context.Context, in CreateBusinessAdsDatasetParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("metaads: name is required")
	}
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	return c.execute(ctx, SlugCreateBusinessAdsDataset, in)
}

// CreateBusinessAudienceNetworkApplicationParams holds input parameters for [Client.CreateBusinessAudienceNetworkApplication] (METAADS_CREATE_BUSINESS_AUDIENCE_NETWORK_APPLICATION).
type CreateBusinessAudienceNetworkApplicationParams struct {
	// Name: Display name for the new Audience Network application.
	Name string `json:"name"`
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
}

// CreateBusinessAudienceNetworkApplication executes METAADS_CREATE_BUSINESS_AUDIENCE_NETWORK_APPLICATION (Create Business Audience Network Application).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateBusinessAudienceNetworkApplication(ctx context.Context, in CreateBusinessAudienceNetworkApplicationParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("metaads: name is required")
	}
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	return c.execute(ctx, SlugCreateBusinessAudienceNetworkApplication, in)
}

// CreateBusinessBlockListDraftsParams holds input parameters for [Client.CreateBusinessBlockListDrafts] (METAADS_CREATE_BUSINESS_BLOCK_LIST_DRAFTS).
type CreateBusinessBlockListDraftsParams struct {
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
	// PublisherURLsFile: File containing publisher URLs to include in a draft block list.
	PublisherURLsFile json.RawMessage `json:"publisher_urls_file"`
}

// CreateBusinessBlockListDrafts executes METAADS_CREATE_BUSINESS_BLOCK_LIST_DRAFTS (Create Business Block List Drafts).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateBusinessBlockListDrafts(ctx context.Context, in CreateBusinessBlockListDraftsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	if raw := bytes.TrimSpace(in.PublisherURLsFile); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("metaads: publisher_urls_file is required")
	}
	return c.execute(ctx, SlugCreateBusinessBlockListDrafts, in)
}

// CreateBusinessCreativeFoldersParams holds input parameters for [Client.CreateBusinessCreativeFolders] (METAADS_CREATE_BUSINESS_CREATIVE_FOLDERS).
type CreateBusinessCreativeFoldersParams struct {
	// Name: Display name for the new creative-library folder.
	Name string `json:"name"`
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
	// Description: Text describing the creative folder's contents or purpose.
	Description string `json:"description,omitzero"`
	// ParentFolderID: ID of an existing creative folder to contain the new folder, returned by METAADS_CREATE_BUSINESS_CREATIVE_FOLDERS.
	ParentFolderID string `json:"parent_folder_id,omitzero"`
}

// CreateBusinessCreativeFolders executes METAADS_CREATE_BUSINESS_CREATIVE_FOLDERS (Create Business Creative Folders).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateBusinessCreativeFolders(ctx context.Context, in CreateBusinessCreativeFoldersParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("metaads: name is required")
	}
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	return c.execute(ctx, SlugCreateBusinessCreativeFolders, in)
}

// CreateBusinessEventSourceGroupsParams holds input parameters for [Client.CreateBusinessEventSourceGroups] (METAADS_CREATE_BUSINESS_EVENT_SOURCE_GROUPS).
type CreateBusinessEventSourceGroupsParams struct {
	// Name: Name of the event source group.
	Name string `json:"name"`
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
	// EventSources: Event sources associated with this event source group, such as IDs for pixels.
	EventSources []json.RawMessage `json:"event_sources"`
}

// CreateBusinessEventSourceGroups executes METAADS_CREATE_BUSINESS_EVENT_SOURCE_GROUPS (Create Business Event Source Groups).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateBusinessEventSourceGroups(ctx context.Context, in CreateBusinessEventSourceGroupsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("metaads: name is required")
	}
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	if in.EventSources == nil {
		return ToolResult{}, nil, errors.New("metaads: event_sources is required")
	}
	return c.execute(ctx, SlugCreateBusinessEventSourceGroups, in)
}

// CreateBusinessManagedBusinessesParams holds input parameters for [Client.CreateBusinessManagedBusinesses] (METAADS_CREATE_BUSINESS_MANAGED_BUSINESSES).
type CreateBusinessManagedBusinessesParams struct {
	// Name: Client business name that's managed by the aggregator business.
	Name string `json:"name,omitzero"`
	// Vertical: Business vertical of business that's managed by the aggregator business.
	Vertical string `json:"vertical,omitzero"`
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
	// TimezoneID: Timezone id of business that's managed by the aggregator business.
	TimezoneID string `json:"timezone_id,omitzero"`
	// SalesRepEmail: Email of sales representative of the business that's managed by the aggregator business.
	SalesRepEmail string `json:"sales_rep_email,omitzero"`
	// SurveyNumAssets: Number of assets surveyed of business that's managed by the aggregator business.
	SurveyNumAssets *int64 `json:"survey_num_assets,omitzero"`
	// SurveyNumPeople: Number of people surveyed of business that's managed by the aggregator business.
	SurveyNumPeople *int64 `json:"survey_num_people,omitzero"`
	// SurveyBusinessType: Business type of surveyed business that's managed by the aggregator business.
	SurveyBusinessType string `json:"survey_business_type,omitzero"`
	// ChildBusinessExternalID: Optional identifier your integration uses for the managed child business; this is not a Meta business ID.
	ChildBusinessExternalID string `json:"child_business_external_id,omitzero"`
	// ExistingClientBusinessID: Existing client business id provided by the client.
	ExistingClientBusinessID string `json:"existing_client_business_id,omitzero"`
}

// CreateBusinessManagedBusinesses executes METAADS_CREATE_BUSINESS_MANAGED_BUSINESSES (Create Business Managed Businesses).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateBusinessManagedBusinesses(ctx context.Context, in CreateBusinessManagedBusinessesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	return c.execute(ctx, SlugCreateBusinessManagedBusinesses, in)
}

// CreateBusinessManagedPartnerBusinessesParams holds input parameters for [Client.CreateBusinessManagedPartnerBusinesses] (METAADS_CREATE_BUSINESS_MANAGED_PARTNER_BUSINESSES).
type CreateBusinessManagedPartnerBusinessesParams struct {
	// Name: Name of the new managed partner business, as text.
	Name string `json:"name"`
	// Vertical: Industry category of the managed partner business; choose one of the listed values.
	Vertical string `json:"vertical"`
	// PageName: Text name for the partner's Page; omit unless a Page is part of the partner setup.
	PageName string `json:"page_name,omitzero"`
	// CatalogID: Numeric ID of the product catalog to use for the partner, from METAADS_LIST_OWNED_PRODUCT_CATALOGS.
	CatalogID string `json:"catalog_id"`
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
	// TimezoneID: Meta timezone ID as a numeric string; use https://developers.facebook.com/docs/marketing-api/reference/ad-account/timezone-ids/ rather...
	TimezoneID string `json:"timezone_id,omitzero"`
	// CreditLimit: Optional credit limit as an integer.
	CreditLimit *int64 `json:"credit_limit,omitzero"`
	// NoAdAccount: Optional boolean for ad account creation.
	NoAdAccount *bool `json:"no_ad_account,omitzero"`
	// PartitionType: Optional partition setting.
	PartitionType string `json:"partition_type,omitzero"`
	// SalesRepEmail: Email address of the sales representative for the partner setup.
	SalesRepEmail string `json:"sales_rep_email,omitzero"`
	// LineOfCreditID: Numeric ID of an existing line of credit.
	LineOfCreditID string `json:"line_of_credit_id,omitzero"`
	// SurveyNumAssets: Optional asset count for the setup survey, as an integer.
	SurveyNumAssets *int64 `json:"survey_num_assets,omitzero"`
	// SurveyNumPeople: Optional people count for the setup survey, as an integer.
	SurveyNumPeople *int64 `json:"survey_num_people,omitzero"`
	// AdAccountCurrency: Optional ad account currency string.
	AdAccountCurrency string `json:"ad_account_currency,omitzero"`
	// SurveyBusinessType: Business category for the setup survey; choose one of the listed values.
	SurveyBusinessType string `json:"survey_business_type,omitzero"`
	// PageProfileImageURL: URI of the profile image for the partner's Page.
	PageProfileImageURL string `json:"page_profile_image_url,omitzero"`
	// PartnerFacebookPageURL: URL of the partner's Facebook Page, rather than its numeric Page ID.
	PartnerFacebookPageURL string `json:"partner_facebook_page_url,omitzero"`
	// ChildBusinessExternalID: Your aggregator-assigned identifier for the managed partner business, as a string; not a Meta business ID.
	ChildBusinessExternalID string `json:"child_business_external_id,omitzero"`
	// SellerTargetingCountries: Array of strings identifying the countries the seller targets.
	SellerTargetingCountries []string `json:"seller_targeting_countries"`
	// SkipPartnerPageCreation: Optional boolean controlling partner Page creation.
	SkipPartnerPageCreation *bool `json:"skip_partner_page_creation,omitzero"`
	// SellerExternalWebsiteURL: URI of the seller's external website, not a Facebook Page URL.
	SellerExternalWebsiteURL string `json:"seller_external_website_url"`
	// PartnerRegistrationCountries: Optional array of strings identifying partner registration countries.
	PartnerRegistrationCountries []string `json:"partner_registration_countries,omitzero"`
}

// CreateBusinessManagedPartnerBusinesses executes METAADS_CREATE_BUSINESS_MANAGED_PARTNER_BUSINESSES (Create Business Managed Partner Businesses).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateBusinessManagedPartnerBusinesses(ctx context.Context, in CreateBusinessManagedPartnerBusinessesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("metaads: name is required")
	}
	if strings.TrimSpace(in.Vertical) == "" {
		return ToolResult{}, nil, errors.New("metaads: vertical is required")
	}
	if strings.TrimSpace(in.CatalogID) == "" {
		return ToolResult{}, nil, errors.New("metaads: catalog_id is required")
	}
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	if in.SellerTargetingCountries == nil {
		return ToolResult{}, nil, errors.New("metaads: seller_targeting_countries is required")
	}
	if strings.TrimSpace(in.SellerExternalWebsiteURL) == "" {
		return ToolResult{}, nil, errors.New("metaads: seller_external_website_url is required")
	}
	return c.execute(ctx, SlugCreateBusinessManagedPartnerBusinesses, in)
}

// CreateBusinessOwnedBusinessesParams holds input parameters for [Client.CreateBusinessOwnedBusinesses] (METAADS_CREATE_BUSINESS_OWNED_BUSINESSES).
type CreateBusinessOwnedBusinessesParams struct {
	// Name: Public display name of the new business.
	Name string `json:"name"`
	// Vertical: Industry category of the new child business; choose a supported uppercase value such as RETAIL or TECHNOLOGY.
	Vertical string `json:"vertical"`
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
	// TimezoneID: Meta timezone ID as a decimal string from https://developers.facebook.com/docs/marketing-api/reference/ad-account/timezone-ids/.
	TimezoneID string `json:"timezone_id,omitzero"`
	// SharedPageID: Numeric ID of an existing Page to share with the new child business, from data[].id in METAADS_LIST_OWNED_PAGES.
	SharedPageID string `json:"shared_page_id,omitzero"`
	// SalesRepEmail: Email address of the sales representative associated with the child business.
	SalesRepEmail string `json:"sales_rep_email,omitzero"`
	// SurveyNumAssets: Nonnegative integer asset count for the business survey.
	SurveyNumAssets *int64 `json:"survey_num_assets,omitzero"`
	// SurveyNumPeople: Nonnegative integer people count for the business survey.
	SurveyNumPeople *int64 `json:"survey_num_people,omitzero"`
	// PagePermittedTasks: Array of supported Page tasks the new child business gets on the shared Page; use with shared_page_id.
	PagePermittedTasks []string `json:"page_permitted_tasks,omitzero"`
	// ShouldGenerateName: Optional flag to generate a business name.
	ShouldGenerateName *bool `json:"should_generate_name,omitzero"`
	// SurveyBusinessType: Business-type survey answer: ADVERTISER, AGENCY, APP_DEVELOPER or PUBLISHER.
	SurveyBusinessType string `json:"survey_business_type,omitzero"`
	// ChildBusinessExternalID: (Optional) An external id that allows you to specify a key for your app to identify the child business.
	ChildBusinessExternalID string `json:"child_business_external_id,omitzero"`
}

// CreateBusinessOwnedBusinesses executes METAADS_CREATE_BUSINESS_OWNED_BUSINESSES (Create Business Owned Businesses).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateBusinessOwnedBusinesses(ctx context.Context, in CreateBusinessOwnedBusinessesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("metaads: name is required")
	}
	if strings.TrimSpace(in.Vertical) == "" {
		return ToolResult{}, nil, errors.New("metaads: vertical is required")
	}
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	return c.execute(ctx, SlugCreateBusinessOwnedBusinesses, in)
}

// CreateBusinessOwnedProductCatalogsParams holds input parameters for [Client.CreateBusinessOwnedProductCatalogs] (METAADS_CREATE_BUSINESS_OWNED_PRODUCT_CATALOGS).
type CreateBusinessOwnedProductCatalogsParams struct {
	// Name: Name of the catalog.
	Name string `json:"name"`
	// Vertical: Default value: commerce.
	Vertical string `json:"vertical,omitzero"`
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
	// BusinessMetadata: Object with page_id and external_business_id.
	BusinessMetadata json.RawMessage `json:"business_metadata,omitzero"`
	// ParentCatalogID: Optional numeric identifier of the existing parent product catalog for a catalog segment.
	ParentCatalogID string `json:"parent_catalog_id,omitzero"`
	// DaDisplaySettings: Object: carousel_ad and single_ad, each with transformation_type (background_cropping_and_padding, background_padding, none).
	DaDisplaySettings json.RawMessage `json:"da_display_settings,omitzero"`
	// PartnerIntegration: Partner integration merchant identifier; credential-bearing settings are not accepted.
	PartnerIntegration json.RawMessage `json:"partner_integration,omitzero"`
	// CatalogSegmentFilter: Provide filter for catalog to create a catalog segment.
	CatalogSegmentFilter json.RawMessage `json:"catalog_segment_filter,omitzero"`
	// StoreCatalogSettings: Object with page_id.
	StoreCatalogSettings json.RawMessage `json:"store_catalog_settings,omitzero"`
	// FlightCatalogSettings: Object with generate_items_from_events (default false).
	FlightCatalogSettings json.RawMessage `json:"flight_catalog_settings,omitzero"`
	// AdditionalVerticalOption: Additional catalog configurations that does not introduce either new verticals or subverticals.
	AdditionalVerticalOption string `json:"additional_vertical_option,omitzero"`
	// DestinationCatalogSettings: Object with generate_items_from_pages (default false).
	DestinationCatalogSettings json.RawMessage `json:"destination_catalog_settings,omitzero"`
	// CatalogSegmentProductSetID: Optional existing product set identifier for the new catalog segment; Meta does not document additional selection rules here; usually omit.
	CatalogSegmentProductSetID string `json:"catalog_segment_product_set_id,omitzero"`
}

// CreateBusinessOwnedProductCatalogs executes METAADS_CREATE_BUSINESS_OWNED_PRODUCT_CATALOGS (Create Business Owned Product Catalogs).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateBusinessOwnedProductCatalogs(ctx context.Context, in CreateBusinessOwnedProductCatalogsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("metaads: name is required")
	}
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	return c.execute(ctx, SlugCreateBusinessOwnedProductCatalogs, in)
}

// CreateBusinessPixelsParams holds input parameters for [Client.CreateBusinessPixels] (METAADS_CREATE_BUSINESS_PIXELS).
type CreateBusinessPixelsParams struct {
	// Name: Display name for the new business Pixel.
	Name string `json:"name"`
	// IsCRM: Optional CRM flag for the new Pixel; usually omit unless your setup calls for it.
	IsCRM *bool `json:"is_crm,omitzero"`
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
}

// CreateBusinessPixels executes METAADS_CREATE_BUSINESS_PIXELS (Create Business Pixels).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateBusinessPixels(ctx context.Context, in CreateBusinessPixelsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("metaads: name is required")
	}
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	return c.execute(ctx, SlugCreateBusinessPixels, in)
}

// CreateBusinessSystemUserParams holds input parameters for [Client.CreateBusinessSystemUser] (METAADS_CREATE_BUSINESS_SYSTEM_USER).
type CreateBusinessSystemUserParams struct {
	// Name: Name of system user to be added to this business.
	Name string `json:"name"`
	// Role: Role of system user to be added to this business.
	Role string `json:"role,omitzero"`
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
	// SystemUserID: App-scoped ID of an existing system user.
	SystemUserID string `json:"system_user_id,omitzero"`
}

// CreateBusinessSystemUser executes METAADS_CREATE_BUSINESS_SYSTEM_USER (Create Business System User).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateBusinessSystemUser(ctx context.Context, in CreateBusinessSystemUserParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("metaads: name is required")
	}
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	return c.execute(ctx, SlugCreateBusinessSystemUser, in)
}

// CreateBusinessUserParams holds input parameters for [Client.CreateBusinessUser] (METAADS_CREATE_BUSINESS_USER).
type CreateBusinessUserParams struct {
	// Role: Role of user to add to this business.
	Role string `json:"role,omitzero"`
	// Email: Email of user to be added to this business.
	Email string `json:"email"`
	// Tasks: Optional business tasks to grant on invitation, as a list of the allowed task names.
	Tasks []string `json:"tasks,omitzero"`
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
	// InvitedUserType: Not passing a value will default to 'FB'.
	InvitedUserType []json.RawMessage `json:"invited_user_type,omitzero"`
}

// CreateBusinessUser executes METAADS_CREATE_BUSINESS_USER (Create Business User).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateBusinessUser(ctx context.Context, in CreateBusinessUserParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Email) == "" {
		return ToolResult{}, nil, errors.New("metaads: email is required")
	}
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	return c.execute(ctx, SlugCreateBusinessUser, in)
}

// CreateCampaignParams holds input parameters for [Client.CreateCampaign] (METAADS_CREATE_CAMPAIGN).
type CreateCampaignParams struct {
	// Name: Name of the campaign.
	Name string `json:"name"`
	// Status: Initial status of the campaign.
	Status string `json:"status,omitzero"`
	// Objective: The objective of the campaign.
	Objective string `json:"objective"`
	// AccountID: The ID of the ad account to create the campaign in.
	AccountID string `json:"account_id"`
	// BidStrategy: Bidding strategy for the campaign.
	BidStrategy string `json:"bid_strategy,omitzero"`
	// DailyBudget: Average daily budget in account currency.
	DailyBudget *float64 `json:"daily_budget,omitzero"`
	// LifetimeBudget: Lifetime budget limit in account currency.
	LifetimeBudget *float64 `json:"lifetime_budget,omitzero"`
	// SpecialAdCategories: List of special ad categories that apply to this campaign.
	SpecialAdCategories []string `json:"special_ad_categories,omitzero"`
	// IsAdsetBudgetSharingEnabled: Ad set budget sharing allows up to 20% of your budget to be shared with other ad sets in the same campaign for improved performance.
	IsAdsetBudgetSharingEnabled *bool `json:"is_adset_budget_sharing_enabled,omitzero"`
}

// CreateCampaign executes METAADS_CREATE_CAMPAIGN (Create Campaign).
//
// WARNING: Calling this low-level method directly with Status "ACTIVE" (or
// omitting Status when the account defaults to active) can create a live
// campaign that immediately incurs ad spend. Prefer
// [Client.CreatePausedCampaign] to guarantee PAUSED creation.
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateCampaign(ctx context.Context, in CreateCampaignParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("metaads: name is required")
	}
	if strings.TrimSpace(in.Objective) == "" {
		return ToolResult{}, nil, errors.New("metaads: objective is required")
	}
	if strings.TrimSpace(in.AccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: account_id is required")
	}
	return c.execute(ctx, SlugCreateCampaign, in)
}

// CreateCatalogProductSetParams holds input parameters for [Client.CreateCatalogProductSet] (METAADS_CREATE_CATALOG_PRODUCT_SET).
type CreateCatalogProductSetParams struct {
	// Name: Nonblank display name for the product set.
	Name string `json:"name"`
	// Filter: Optional Meta product-selection filter object.
	Filter json.RawMessage `json:"filter,omitzero"`
	// CatalogID: Numeric ID of the Meta product catalog in which to create the set.
	CatalogID string `json:"catalog_id"`
	// RetailerID: Optional merchant-defined identifier for the product set.
	RetailerID string `json:"retailer_id,omitzero"`
	// OrderingInfo: Optional provider ordering values; every value must be nonnegative.
	OrderingInfo []json.RawMessage `json:"ordering_info,omitzero"`
	// PublishToShops: Optional provider shop-publication setting objects.
	PublishToShops []json.RawMessage `json:"publish_to_shops,omitzero"`
}

// CreateCatalogProductSet executes METAADS_CREATE_CATALOG_PRODUCT_SET (Create Catalog Product Set).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateCatalogProductSet(ctx context.Context, in CreateCatalogProductSetParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("metaads: name is required")
	}
	if strings.TrimSpace(in.CatalogID) == "" {
		return ToolResult{}, nil, errors.New("metaads: catalog_id is required")
	}
	return c.execute(ctx, SlugCreateCatalogProductSet, in)
}

// CreateCustomAudienceParams holds input parameters for [Client.CreateCustomAudience] (METAADS_CREATE_CUSTOM_AUDIENCE).
type CreateCustomAudienceParams struct {
	// Name: Name of the custom audience.
	Name string `json:"name"`
	// Rule: Rule for website/app custom audiences.
	Rule json.RawMessage `json:"rule,omitzero"`
	// Prefill: Whether to prefill the audience with available data.
	Prefill *bool `json:"prefill,omitzero"`
	// Subtype: Use CUSTOM for customer-list audiences and VIDEO for video engagement.
	Subtype string `json:"subtype,omitzero"`
	// AccountID: The ID of the ad account to create the custom audience in.
	AccountID string `json:"account_id"`
	// Description: Description of the custom audience.
	Description string `json:"description,omitzero"`
	// ContentType: Content type for dynamic product catalog audiences.
	ContentType string `json:"content_type,omitzero"`
	// RetentionDays: Number of days to keep the audience data.
	RetentionDays *int64 `json:"retention_days,omitzero"`
	// CustomerFileSource: Source of the customer file data.
	CustomerFileSource string `json:"customer_file_source,omitzero"`
}

// CreateCustomAudience executes METAADS_CREATE_CUSTOM_AUDIENCE (Create Custom Audience).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateCustomAudience(ctx context.Context, in CreateCustomAudienceParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("metaads: name is required")
	}
	if strings.TrimSpace(in.AccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: account_id is required")
	}
	return c.execute(ctx, SlugCreateCustomAudience, in)
}

// CreateCustomConversionParams holds input parameters for [Client.CreateCustomConversion] (METAADS_CREATE_CUSTOM_CONVERSION).
type CreateCustomConversionParams struct {
	// Name: Name of the custom conversion.
	Name string `json:"name"`
	// Rule: Matching rule as a JSON object.
	Rule json.RawMessage `json:"rule,omitzero"`
	// Description: Optional description of the custom conversion.
	Description string `json:"description,omitzero"`
	// AdAccountID: Numeric ad account ID, with or without the act_ prefix.
	AdAccountID string `json:"ad_account_id"`
	// AdvancedRule: Advanced multi-source matching rule as a JSON object.
	AdvancedRule json.RawMessage `json:"advanced_rule,omitzero"`
	// EventSourceID: Numeric ID of the Pixel, offline event set, or other event source.
	EventSourceID string `json:"event_source_id,omitzero"`
	// CustomEventType: Standard event category assigned to the custom conversion.
	CustomEventType string `json:"custom_event_type,omitzero"`
	// ActionSourceType: Source from which conversion actions originate.
	ActionSourceType string `json:"action_source_type,omitzero"`
	// DefaultConversionValue: Default monetary value assigned to matching conversions.
	DefaultConversionValue *float64 `json:"default_conversion_value,omitzero"`
}

// CreateCustomConversion executes METAADS_CREATE_CUSTOM_CONVERSION (Create Custom Conversion).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateCustomConversion(ctx context.Context, in CreateCustomConversionParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("metaads: name is required")
	}
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugCreateCustomConversion, in)
}

// CreateLeadFormParams holds input parameters for [Client.CreateLeadForm] (METAADS_CREATE_LEAD_FORM).
type CreateLeadFormParams struct {
	// Name: Internal name for the lead form.
	Name string `json:"name"`
	// Locale: Locale used to render the form.
	Locale string `json:"locale,omitzero"`
	// PageID: Numeric Facebook Page ID that will own the lead form.
	PageID string `json:"page_id"`
	// Questions: Questions shown in the form, in display order.
	Questions []json.RawMessage `json:"questions"`
	// ContextCard: Introductory context card shown before the questions.
	ContextCard json.RawMessage `json:"context_card,omitzero"`
	// PrivacyPolicy: Privacy-policy link displayed by the form.
	PrivacyPolicy json.RawMessage `json:"privacy_policy,omitzero"`
	// ThankYouPage: Page shown after the form is submitted.
	ThankYouPage json.RawMessage `json:"thank_you_page,omitzero"`
	// CustomDisclaimer: Additional disclaimer and consent checkboxes.
	CustomDisclaimer json.RawMessage `json:"custom_disclaimer,omitzero"`
	// TrackingParameters: String key-value metadata returned with leads for attribution.
	TrackingParameters json.RawMessage `json:"tracking_parameters,omitzero"`
	// FollowUpActionURL: URL used for the form's follow-up action.
	FollowUpActionURL string `json:"follow_up_action_url,omitzero"`
	// IsOptimizedForQuality: Whether to add a review step that favors higher-intent leads.
	IsOptimizedForQuality *bool `json:"is_optimized_for_quality,omitzero"`
	// ShouldEnforceWorkEmail: Whether email questions should require a work email address.
	ShouldEnforceWorkEmail *bool `json:"should_enforce_work_email,omitzero"`
	// BlockDisplayForNonTargetedViewer: Whether people outside the ad's target audience are blocked.
	BlockDisplayForNonTargetedViewer *bool `json:"block_display_for_non_targeted_viewer,omitzero"`
}

// CreateLeadForm executes METAADS_CREATE_LEAD_FORM (Create Lead Form).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateLeadForm(ctx context.Context, in CreateLeadFormParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("metaads: name is required")
	}
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("metaads: page_id is required")
	}
	if in.Questions == nil {
		return ToolResult{}, nil, errors.New("metaads: questions is required")
	}
	return c.execute(ctx, SlugCreateLeadForm, in)
}

// CreateTestLeadParams holds input parameters for [Client.CreateTestLead] (METAADS_CREATE_TEST_LEAD).
type CreateTestLeadParams struct {
	// FieldData: Form answers as field names and one or more string values.
	FieldData []json.RawMessage `json:"field_data,omitzero"`
	// LeadgenFormID: Numeric ID of the target Meta lead-generation form.
	LeadgenFormID string `json:"leadgen_form_id"`
	// CustomDisclaimerResponses: Checked states for custom disclaimer checkboxes on the form.
	CustomDisclaimerResponses []json.RawMessage `json:"custom_disclaimer_responses,omitzero"`
}

// CreateTestLead executes METAADS_CREATE_TEST_LEAD (Create Test Lead).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateTestLead(ctx context.Context, in CreateTestLeadParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.LeadgenFormID) == "" {
		return ToolResult{}, nil, errors.New("metaads: leadgen_form_id is required")
	}
	return c.execute(ctx, SlugCreateTestLead, in)
}

// CreateUserBusinessesParams holds input parameters for [Client.CreateUserBusinesses] (METAADS_CREATE_USER_BUSINESSES).
type CreateUserBusinessesParams struct {
	// Name: Display name of the new Meta business portfolio, as text.
	Name string `json:"name"`
	// Email: Business email address of the business admin.
	Email string `json:"email,omitzero"`
	// UserID: Numeric ID of the user.
	UserID string `json:"user_id"`
	// Vertical: Industry category of the new business; choose one of the listed values.
	Vertical string `json:"vertical"`
	// TimezoneID: Meta timezone ID as a numeric string; use https://developers.facebook.com/docs/marketing-api/reference/ad-account/timezone-ids/ rather...
	TimezoneID string `json:"timezone_id,omitzero"`
	// PrimaryPage: Numeric ID of the Facebook Page to use as the business's primary Page.
	PrimaryPage string `json:"primary_page,omitzero"`
	// SalesRepEmail: Email address of the sales representative associated with the business setup.
	SalesRepEmail string `json:"sales_rep_email,omitzero"`
	// SurveyNumAssets: Number of assets in the business, as an integer, for the setup survey.
	SurveyNumAssets *int64 `json:"survey_num_assets,omitzero"`
	// SurveyNumPeople: Number of people who will work on the business, as an integer, for the setup survey.
	SurveyNumPeople *int64 `json:"survey_num_people,omitzero"`
	// SurveyBusinessType: Business category for the setup survey; choose one of the listed values.
	SurveyBusinessType string `json:"survey_business_type,omitzero"`
	// ChildBusinessExternalID: Optional external identifier string for the business.
	ChildBusinessExternalID string `json:"child_business_external_id,omitzero"`
}

// CreateUserBusinesses executes METAADS_CREATE_USER_BUSINESSES (Create User Businesses).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) CreateUserBusinesses(ctx context.Context, in CreateUserBusinessesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("metaads: name is required")
	}
	if strings.TrimSpace(in.UserID) == "" {
		return ToolResult{}, nil, errors.New("metaads: user_id is required")
	}
	if strings.TrimSpace(in.Vertical) == "" {
		return ToolResult{}, nil, errors.New("metaads: vertical is required")
	}
	return c.execute(ctx, SlugCreateUserBusinesses, in)
}

// CreateUserPageParams holds input parameters for [Client.CreateUserPage] (METAADS_CREATE_USER_PAGE).
type CreateUserPageParams struct {
	// Zip: Postal or ZIP code for the Page's address, as text.
	Zip string `json:"zip,omitzero"`
	// Name: Public display name for the new Facebook Page, as text.
	Name string `json:"name"`
	// About: Short about text for the new Page.
	About string `json:"about,omitzero"`
	// Phone: Contact telephone number for the Page, as text.
	Phone string `json:"phone,omitzero"`
	// Address: Street address for the business represented by the Page, as text.
	Address string `json:"address,omitzero"`
	// CityID: ID of an existing Meta city object for the Page's address.
	CityID string `json:"city_id,omitzero"`
	// Picture: Optional Page picture string.
	Picture string `json:"picture,omitzero"`
	// UserID: Numeric ID of the user.
	UserID string `json:"user_id"`
	// Website: Website URL for the business represented by the Page.
	Website string `json:"website,omitzero"`
	// Category: Numeric Page category identifier.
	Category *int64 `json:"category,omitzero"`
	// Location: Page location as an object.
	Location json.RawMessage `json:"location,omitzero"`
	// Coordinates: Geographic coordinates as a numeric array.
	Coordinates []json.RawMessage `json:"coordinates,omitzero"`
	// CoverPhoto: Cover photo settings as an object.
	CoverPhoto json.RawMessage `json:"cover_photo,omitzero"`
	// Description: Description text for the new Page.
	Description string `json:"description,omitzero"`
	// CategoryEnum: Page category from the Pages Categories API.
	CategoryEnum string `json:"category_enum,omitzero"`
	// CategoryList: Array of existing Page category IDs as strings.
	CategoryList []string `json:"category_list,omitzero"`
	// IgnoreCoordinateWarnings: Whether to ignore warnings about the supplied Page coordinates.
	IgnoreCoordinateWarnings *bool `json:"ignore_coordinate_warnings,omitzero"`
}

// CreateUserPage executes METAADS_CREATE_USER_PAGE (Create User Page).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) CreateUserPage(ctx context.Context, in CreateUserPageParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("metaads: name is required")
	}
	if strings.TrimSpace(in.UserID) == "" {
		return ToolResult{}, nil, errors.New("metaads: user_id is required")
	}
	return c.execute(ctx, SlugCreateUserPage, in)
}

// DeleteAdAccountCampaignsParams holds input parameters for [Client.DeleteAdAccountCampaigns] (METAADS_DELETE_AD_ACCOUNT_CAMPAIGNS).
type DeleteAdAccountCampaignsParams struct {
	// BeforeDate: Set a before date to delete campaigns before this date.
	BeforeDate string `json:"before_date,omitzero"`
	// ObjectCount: Optional number of campaigns to delete in this request; omit to use Meta's default batch size.
	ObjectCount *int64 `json:"object_count,omitzero"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
	// DeleteOffset: Optional nonnegative deletion offset; Meta does not document its selection semantics; usually omit.
	DeleteOffset *int64 `json:"delete_offset,omitzero"`
	// DeleteStrategy: How to select campaigns for bulk deletion: DELETE_ANY, DELETE_OLDEST or DELETE_ARCHIVED_BEFORE.
	DeleteStrategy string `json:"delete_strategy"`
}

// DeleteAdAccountCampaigns executes METAADS_DELETE_AD_ACCOUNT_CAMPAIGNS (Delete Ad Account Campaigns).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteAdAccountCampaigns(ctx context.Context, in DeleteAdAccountCampaignsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	if strings.TrimSpace(in.DeleteStrategy) == "" {
		return ToolResult{}, nil, errors.New("metaads: delete_strategy is required")
	}
	return c.execute(ctx, SlugDeleteAdAccountCampaigns, in)
}

// DeleteAdAccountVideosParams holds input parameters for [Client.DeleteAdAccountVideos] (METAADS_DELETE_AD_ACCOUNT_VIDEOS).
type DeleteAdAccountVideosParams struct {
	// VideoID: Ad account library video ID.
	VideoID string `json:"video_id"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
}

// DeleteAdAccountVideos executes METAADS_DELETE_AD_ACCOUNT_VIDEOS (Delete Ad Account Videos).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteAdAccountVideos(ctx context.Context, in DeleteAdAccountVideosParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.VideoID) == "" {
		return ToolResult{}, nil, errors.New("metaads: video_id is required")
	}
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugDeleteAdAccountVideos, in)
}

// DeleteAdImageParams holds input parameters for [Client.DeleteAdImage] (METAADS_DELETE_AD_IMAGE).
type DeleteAdImageParams struct {
	// ImageHash: Hash of the image asset to delete from the ad account.
	ImageHash string `json:"image_hash"`
	// AdAccountID: Numeric ad account ID, with or without the act_ prefix.
	AdAccountID string `json:"ad_account_id"`
}

// DeleteAdImage executes METAADS_DELETE_AD_IMAGE (Delete Ad Image).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteAdImage(ctx context.Context, in DeleteAdImageParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ImageHash) == "" {
		return ToolResult{}, nil, errors.New("metaads: image_hash is required")
	}
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugDeleteAdImage, in)
}

// DeleteAdObjectParams holds input parameters for [Client.DeleteAdObject] (METAADS_DELETE_AD_OBJECT).
type DeleteAdObjectParams struct {
	// ObjectID: ID of the Ad Set, Ad, or Ad Creative to delete.
	ObjectID string `json:"object_id"`
	// ObjectType: Type of ad object identified by object_id.
	ObjectType string `json:"object_type"`
}

// DeleteAdObject executes METAADS_DELETE_AD_OBJECT (Delete Ad Object).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteAdObject(ctx context.Context, in DeleteAdObjectParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ObjectID) == "" {
		return ToolResult{}, nil, errors.New("metaads: object_id is required")
	}
	if strings.TrimSpace(in.ObjectType) == "" {
		return ToolResult{}, nil, errors.New("metaads: object_type is required")
	}
	return c.execute(ctx, SlugDeleteAdObject, in)
}

// DeleteAdVideoParams holds input parameters for [Client.DeleteAdVideo] (METAADS_DELETE_AD_VIDEO).
type DeleteAdVideoParams struct {
	// AdVideoID: Numeric ID of the ad video.
	AdVideoID string `json:"ad_video_id"`
}

// DeleteAdVideo executes METAADS_DELETE_AD_VIDEO (Delete Ad Video).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteAdVideo(ctx context.Context, in DeleteAdVideoParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdVideoID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_video_id is required")
	}
	return c.execute(ctx, SlugDeleteAdVideo, in)
}

// DeleteBusinessUserParams holds input parameters for [Client.DeleteBusinessUser] (METAADS_DELETE_BUSINESS_USER).
type DeleteBusinessUserParams struct {
	// BusinessUserID: Numeric ID of the business user.
	BusinessUserID string `json:"business_user_id"`
}

// DeleteBusinessUser executes METAADS_DELETE_BUSINESS_USER (Delete Business User).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteBusinessUser(ctx context.Context, in DeleteBusinessUserParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessUserID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_user_id is required")
	}
	return c.execute(ctx, SlugDeleteBusinessUser, in)
}

// DeleteCampaignParams holds input parameters for [Client.DeleteCampaign] (METAADS_DELETE_CAMPAIGN).
type DeleteCampaignParams struct {
	// CampaignID: ID of the campaign to delete.
	CampaignID string `json:"campaign_id"`
}

// DeleteCampaign executes METAADS_DELETE_CAMPAIGN (Delete Campaign).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteCampaign(ctx context.Context, in DeleteCampaignParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.CampaignID) == "" {
		return ToolResult{}, nil, errors.New("metaads: campaign_id is required")
	}
	return c.execute(ctx, SlugDeleteCampaign, in)
}

// DeleteChildBusinessParams holds input parameters for [Client.DeleteChildBusiness] (METAADS_DELETE_CHILD_BUSINESS).
type DeleteChildBusinessParams struct {
	// ClientID: Numeric ID of the child business to delete.
	ClientID string `json:"client_id"`
	// BusinessID: Numeric ID of the parent business that owns the child business.
	BusinessID string `json:"business_id"`
	// ConfirmDeletion: Set true only after the owner explicitly approves deleting this business.
	ConfirmDeletion bool `json:"confirm_deletion"`
}

// DeleteChildBusiness executes METAADS_DELETE_CHILD_BUSINESS (Delete Child Business).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteChildBusiness(ctx context.Context, in DeleteChildBusinessParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ClientID) == "" {
		return ToolResult{}, nil, errors.New("metaads: client_id is required")
	}
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	return c.execute(ctx, SlugDeleteChildBusiness, in)
}

// DeleteCustomAudienceParams holds input parameters for [Client.DeleteCustomAudience] (METAADS_DELETE_CUSTOM_AUDIENCE).
type DeleteCustomAudienceParams struct {
	// CustomAudienceID: Numeric ID of the existing custom audience to delete.
	CustomAudienceID string `json:"custom_audience_id"`
}

// DeleteCustomAudience executes METAADS_DELETE_CUSTOM_AUDIENCE (Delete Custom Audience).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteCustomAudience(ctx context.Context, in DeleteCustomAudienceParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.CustomAudienceID) == "" {
		return ToolResult{}, nil, errors.New("metaads: custom_audience_id is required")
	}
	return c.execute(ctx, SlugDeleteCustomAudience, in)
}

// DeleteCustomConversionParams holds input parameters for [Client.DeleteCustomConversion] (METAADS_DELETE_CUSTOM_CONVERSION).
type DeleteCustomConversionParams struct {
	// CustomConversionID: Numeric ID of the custom conversion.
	CustomConversionID string `json:"custom_conversion_id"`
}

// DeleteCustomConversion executes METAADS_DELETE_CUSTOM_CONVERSION (Delete Custom Conversion).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteCustomConversion(ctx context.Context, in DeleteCustomConversionParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.CustomConversionID) == "" {
		return ToolResult{}, nil, errors.New("metaads: custom_conversion_id is required")
	}
	return c.execute(ctx, SlugDeleteCustomConversion, in)
}

// DeleteLeadParams holds input parameters for [Client.DeleteLead] (METAADS_DELETE_LEAD).
type DeleteLeadParams struct {
	// LeadID: Numeric ID of the lead.
	LeadID string `json:"lead_id"`
	// PageID: Numeric ID of the Page owning the test lead's form.
	PageID string `json:"page_id"`
}

// DeleteLead executes METAADS_DELETE_LEAD (Delete Lead).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteLead(ctx context.Context, in DeleteLeadParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.LeadID) == "" {
		return ToolResult{}, nil, errors.New("metaads: lead_id is required")
	}
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("metaads: page_id is required")
	}
	return c.execute(ctx, SlugDeleteLead, in)
}

// DeleteManagedPartnerBusinessParams holds input parameters for [Client.DeleteManagedPartnerBusiness] (METAADS_DELETE_MANAGED_PARTNER_BUSINESS).
type DeleteManagedPartnerBusinessParams struct {
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
	// ConfirmDeletion: Set true only after the owner explicitly approves deleting this business.
	ConfirmDeletion bool `json:"confirm_deletion"`
	// ChildBusinessID: The ID of the managed partner business.
	ChildBusinessID string `json:"child_business_id,omitzero"`
	// ChildBusinessExternalID: The identifier assigned to the managed partner by the aggregator business.
	ChildBusinessExternalID string `json:"child_business_external_id,omitzero"`
}

// DeleteManagedPartnerBusiness executes METAADS_DELETE_MANAGED_PARTNER_BUSINESS (Delete Managed Partner Business).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) DeleteManagedPartnerBusiness(ctx context.Context, in DeleteManagedPartnerBusinessParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	return c.execute(ctx, SlugDeleteManagedPartnerBusiness, in)
}

// EstimateAdAccountMessageDeliveryParams holds input parameters for [Client.EstimateAdAccountMessageDelivery] (METAADS_ESTIMATE_AD_ACCOUNT_MESSAGE_DELIVERY).
type EstimateAdAccountMessageDeliveryParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// BidAmount: bid amount of campaign set up.
	BidAmount *int64 `json:"bid_amount,omitzero"`
	// PacingType: pacing type of the marketing message campaign.
	PacingType string `json:"pacing_type,omitzero"`
	// DailyBudget: Daily campaign budget for the estimate, in the smallest unit of the account currency (cents for USD).
	DailyBudget *int64 `json:"daily_budget,omitzero"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
	// TargetingSpec: targeting setup of the campaign.
	TargetingSpec json.RawMessage `json:"targeting_spec"`
	// LifetimeBudget: campaign's budget to spend in lifetime.
	LifetimeBudget *int64 `json:"lifetime_budget,omitzero"`
	// PromotedObject: Provider promoted-object configuration for the messaging estimate.
	PromotedObject json.RawMessage `json:"promoted_object"`
	// LifetimeInDays: campaign's life time duration in days.
	LifetimeInDays *int64 `json:"lifetime_in_days,omitzero"`
	// OptimizationGoal: the optimization goal of the marketing message campaign.
	OptimizationGoal string `json:"optimization_goal,omitzero"`
	// IsDirectSendCampaign: Optional direct-send campaign flag.
	IsDirectSendCampaign *bool `json:"is_direct_send_campaign,omitzero"`
}

// EstimateAdAccountMessageDelivery executes METAADS_ESTIMATE_AD_ACCOUNT_MESSAGE_DELIVERY (Estimate Ad Account Message Delivery).
func (c *Client) EstimateAdAccountMessageDelivery(ctx context.Context, in EstimateAdAccountMessageDeliveryParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	if raw := bytes.TrimSpace(in.TargetingSpec); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("metaads: targeting_spec is required")
	}
	if raw := bytes.TrimSpace(in.PromotedObject); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("metaads: promoted_object is required")
	}
	return c.execute(ctx, SlugEstimateAdAccountMessageDelivery, in)
}

// EstimateAdDeliveryParams holds input parameters for [Client.EstimateAdDelivery] (METAADS_ESTIMATE_AD_DELIVERY).
type EstimateAdDeliveryParams struct {
	// AdAccountID: Numeric ad account ID, with or without the act_ prefix.
	AdAccountID string `json:"ad_account_id"`
	// TargetingSpec: Provider-native Meta targeting specification.
	TargetingSpec json.RawMessage `json:"targeting_spec"`
	// PromotedObject: Optional provider-native promoted object required by some optimization goals.
	PromotedObject json.RawMessage `json:"promoted_object,omitzero"`
	// OptimizationGoal: Meta optimization goal used to calculate delivery.
	OptimizationGoal string `json:"optimization_goal"`
}

// EstimateAdDelivery executes METAADS_ESTIMATE_AD_DELIVERY (Estimate Ad Delivery).
func (c *Client) EstimateAdDelivery(ctx context.Context, in EstimateAdDeliveryParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	if raw := bytes.TrimSpace(in.TargetingSpec); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("metaads: targeting_spec is required")
	}
	if strings.TrimSpace(in.OptimizationGoal) == "" {
		return ToolResult{}, nil, errors.New("metaads: optimization_goal is required")
	}
	return c.execute(ctx, SlugEstimateAdDelivery, in)
}

// EstimateAdSetDeliveryParams holds input parameters for [Client.EstimateAdSetDelivery] (METAADS_ESTIMATE_AD_SET_DELIVERY).
type EstimateAdSetDeliveryParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// AdSetID: Numeric ID of the ad set.
	AdSetID string `json:"ad_set_id"`
	// TargetingSpec: The targeting specification for delivery estimate.
	TargetingSpec json.RawMessage `json:"targeting_spec,omitzero"`
	// PromotedObject: Provider promoted-object configuration for the ad-set estimate, in the same format used to create an ad set.
	PromotedObject json.RawMessage `json:"promoted_object,omitzero"`
	// OptimizationGoal: The optimization goal that you want the estimate for.
	OptimizationGoal string `json:"optimization_goal,omitzero"`
}

// EstimateAdSetDelivery executes METAADS_ESTIMATE_AD_SET_DELIVERY (Estimate Ad Set Delivery).
func (c *Client) EstimateAdSetDelivery(ctx context.Context, in EstimateAdSetDeliveryParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdSetID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_set_id is required")
	}
	return c.execute(ctx, SlugEstimateAdSetDelivery, in)
}

// EstimateAdSetMessageDeliveryParams holds input parameters for [Client.EstimateAdSetMessageDelivery] (METAADS_ESTIMATE_AD_SET_MESSAGE_DELIVERY).
type EstimateAdSetMessageDeliveryParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// AdSetID: Numeric ID of the ad set.
	AdSetID string `json:"ad_set_id"`
	// BidAmount: The bid amount of this campaign.
	BidAmount *int64 `json:"bid_amount,omitzero"`
	// PacingType: The pacing type of this campaign.
	PacingType string `json:"pacing_type,omitzero"`
	// DailyBudget: Daily budget override for the estimate, in the smallest unit of the ad account currency (cents for USD); does not change the live budget.
	DailyBudget *int64 `json:"daily_budget,omitzero"`
	// TargetingSpec: The targeting setup of this campaign.
	TargetingSpec json.RawMessage `json:"targeting_spec,omitzero"`
	// LifetimeBudget: The lifetime budget of this campaign.
	LifetimeBudget *int64 `json:"lifetime_budget,omitzero"`
	// PromotedObject: Provider promoted-object configuration for the messaging estimate.
	PromotedObject json.RawMessage `json:"promoted_object,omitzero"`
	// LifetimeInDays: The campaign lifetime duration in days.
	LifetimeInDays *int64 `json:"lifetime_in_days,omitzero"`
	// OptimizationGoal: The optimization goal of this campaign.
	OptimizationGoal string `json:"optimization_goal,omitzero"`
	// IsDirectSendCampaign: Optional flag indicating a direct-send messaging campaign; Meta does not document further eligibility rules for this estimate; usually omit.
	IsDirectSendCampaign *bool `json:"is_direct_send_campaign,omitzero"`
}

// EstimateAdSetMessageDelivery executes METAADS_ESTIMATE_AD_SET_MESSAGE_DELIVERY (Estimate Ad Set Message Delivery).
func (c *Client) EstimateAdSetMessageDelivery(ctx context.Context, in EstimateAdSetMessageDeliveryParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdSetID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_set_id is required")
	}
	return c.execute(ctx, SlugEstimateAdSetMessageDelivery, in)
}

// EstimateTargetingReachParams holds input parameters for [Client.EstimateTargetingReach] (METAADS_ESTIMATE_TARGETING_REACH).
type EstimateTargetingReachParams struct {
	// AdAccountID: Numeric ad account ID, with or without the act_ prefix.
	AdAccountID string `json:"ad_account_id"`
	// TargetingSpec: Structured Meta targeting specification used to estimate audience reach.
	TargetingSpec json.RawMessage `json:"targeting_spec"`
	// ObjectStoreURL: App-store URL for reach estimates for a mobile app campaign.
	ObjectStoreURL string `json:"object_store_url,omitzero"`
}

// EstimateTargetingReach executes METAADS_ESTIMATE_TARGETING_REACH (Estimate Targeting Reach).
func (c *Client) EstimateTargetingReach(ctx context.Context, in EstimateTargetingReachParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	if raw := bytes.TrimSpace(in.TargetingSpec); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("metaads: targeting_spec is required")
	}
	return c.execute(ctx, SlugEstimateTargetingReach, in)
}

// FindAdAccountDeprecatedTargetingAdSetsParams holds input parameters for [Client.FindAdAccountDeprecatedTargetingAdSets] (METAADS_FIND_AD_ACCOUNT_DEPRECATED_TARGETING_AD_SETS).
type FindAdAccountDeprecatedTargetingAdSetsParams struct {
	// Type: Default value: deprecating.
	Type string `json:"type,omitzero"`
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
}

// FindAdAccountDeprecatedTargetingAdSets executes METAADS_FIND_AD_ACCOUNT_DEPRECATED_TARGETING_AD_SETS (Find Ad Account Deprecated Targeting Ad Sets).
//
// Deprecated: Marked deprecated in the Composio Meta Ads toolkit documentation. Prefer the non-deprecated replacement action.
func (c *Client) FindAdAccountDeprecatedTargetingAdSets(ctx context.Context, in FindAdAccountDeprecatedTargetingAdSetsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugFindAdAccountDeprecatedTargetingAdSets, in)
}

// FindAdAccountMatchedSearchApplicationsParams holds input parameters for [Client.FindAdAccountMatchedSearchApplications] (METAADS_FIND_AD_ACCOUNT_MATCHED_SEARCH_APPLICATIONS).
type FindAdAccountMatchedSearchApplicationsParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// AppStore: Store to search for applications; use a supported store name such as GOOGLE_PLAY or ITUNES.
	AppStore string `json:"app_store"`
	// QueryTerm: Text search query for matching applications, such as an app name.
	QueryTerm string `json:"query_term"`
	// BusinessID: Numeric ID of an existing business used to scope the application search.
	BusinessID string `json:"business_id,omitzero"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
	// StoresToFilter: Array of supported app-store names to filter matching applications.
	StoresToFilter []string `json:"stores_to_filter,omitzero"`
	// AppStoreCountry: Optional app-store country string.
	AppStoreCountry string `json:"app_store_country,omitzero"`
	// AllowIncompleteApp: Whether to allow incomplete app records in search results.
	AllowIncompleteApp *bool `json:"allow_incomplete_app,omitzero"`
	// IsSkadnetworkSearch: Whether to search in the SKAdNetwork context.
	IsSkadnetworkSearch *bool `json:"is_skadnetwork_search,omitzero"`
	// OnlyAppsWithPermission: Whether to restrict results to apps with permission.
	OnlyAppsWithPermission *bool `json:"only_apps_with_permission,omitzero"`
}

// FindAdAccountMatchedSearchApplications executes METAADS_FIND_AD_ACCOUNT_MATCHED_SEARCH_APPLICATIONS (Find Ad Account Matched Search Applications).
func (c *Client) FindAdAccountMatchedSearchApplications(ctx context.Context, in FindAdAccountMatchedSearchApplicationsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AppStore) == "" {
		return ToolResult{}, nil, errors.New("metaads: app_store is required")
	}
	if strings.TrimSpace(in.QueryTerm) == "" {
		return ToolResult{}, nil, errors.New("metaads: query_term is required")
	}
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugFindAdAccountMatchedSearchApplications, in)
}

// FindAdObjectsByLabelsParams holds input parameters for [Client.FindAdObjectsByLabels] (METAADS_FIND_AD_OBJECTS_BY_LABELS).
type FindAdObjectsByLabelsParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return as a list or CSV; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// Operator: Match ALL or ANY of the supplied labels; omit to use Meta's default.
	Operator string `json:"operator,omitzero"`
	// ObjectType: Type of labeled objects to find within the ad account; selects the Graph edge locally.
	ObjectType string `json:"object_type"`
	// AdLabelIDs: Ad label IDs to match.
	AdLabelIDs []string `json:"ad_label_ids"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
}

// FindAdObjectsByLabels executes METAADS_FIND_AD_OBJECTS_BY_LABELS (Find Ad Objects By Labels).
func (c *Client) FindAdObjectsByLabels(ctx context.Context, in FindAdObjectsByLabelsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ObjectType) == "" {
		return ToolResult{}, nil, errors.New("metaads: object_type is required")
	}
	if in.AdLabelIDs == nil {
		return ToolResult{}, nil, errors.New("metaads: ad_label_ids is required")
	}
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugFindAdObjectsByLabels, in)
}

// GenerateAdPreviewsParams holds input parameters for [Client.GenerateAdPreviews] (METAADS_GENERATE_AD_PREVIEWS).
type GenerateAdPreviewsParams struct {
	// Post: Provider-native Page post specification used when creative contains only a Page ID as object_id; unsupported with RIGHT_COLUMN_STANDARD.
	Post json.RawMessage `json:"post,omitzero"`
	// Width: Optional preview viewport width in pixels.
	Width *int64 `json:"width,omitzero"`
	// Height: Optional preview viewport height in pixels.
	Height *int64 `json:"height,omitzero"`
	// Locale: Optional locale used to render localized preview content.
	Locale string `json:"locale,omitzero"`
	// Creative: Provider-native Meta AdCreative specification.
	Creative json.RawMessage `json:"creative"`
	// EndDate: End date-time used by trip-related fields in the creative.
	EndDate string `json:"end_date,omitzero"`
	// AdFormat: Placement format in which Meta renders the ad preview.
	AdFormat string `json:"ad_format"`
	// StartDate: Start date-time used by trip-related fields in the creative.
	StartDate string `json:"start_date,omitzero"`
	// RenderType: Optional Meta SDK render mode; currently only FALLBACK is supported.
	RenderType string `json:"render_type,omitzero"`
	// AdAccountID: Numeric ad account ID, with or without the act_ prefix.
	AdAccountID string `json:"ad_account_id"`
	// PlacePageID: Place Page ID used to render a dynamic local ad preview.
	PlacePageID string `json:"place_page_id,omitzero"`
	// CreativeFeature: Optional Meta creative feature to apply while rendering the preview.
	CreativeFeature string `json:"creative_feature,omitzero"`
	// ProductItemIDs: Product Item IDs used to render a dynamic ad preview.
	ProductItemIDs []string `json:"product_item_ids,omitzero"`
	// DynamicAssetLabel: Asset label selecting a specific dynamic asset customization variation.
	DynamicAssetLabel string `json:"dynamic_asset_label,omitzero"`
	// DynamicCreativeSpec: Provider-native dynamic creative specification for a dynamic ad.
	DynamicCreativeSpec json.RawMessage `json:"dynamic_creative_spec,omitzero"`
	// DynamicCustomization: Provider-native multilingual customization for a dynamic ad.
	DynamicCustomization json.RawMessage `json:"dynamic_customization,omitzero"`
}

// GenerateAdPreviews executes METAADS_GENERATE_AD_PREVIEWS (Generate Ad Previews).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) GenerateAdPreviews(ctx context.Context, in GenerateAdPreviewsParams) (ToolResult, *composio.Response, error) {
	if raw := bytes.TrimSpace(in.Creative); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("metaads: creative is required")
	}
	if strings.TrimSpace(in.AdFormat) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_format is required")
	}
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugGenerateAdPreviews, in)
}

// GetAdAccountAdSavedKeywordsParams holds input parameters for [Client.GetAdAccountAdSavedKeywords] (METAADS_GET_AD_ACCOUNT_AD_SAVED_KEYWORDS).
type GetAdAccountAdSavedKeywordsParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph field projection.
	Fields string `json:"fields,omitzero"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
}

// GetAdAccountAdSavedKeywords executes METAADS_GET_AD_ACCOUNT_AD_SAVED_KEYWORDS (Get Ad Account Ad Saved Keywords).
func (c *Client) GetAdAccountAdSavedKeywords(ctx context.Context, in GetAdAccountAdSavedKeywordsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugGetAdAccountAdSavedKeywords, in)
}

// GetAdAccountAdsVolumeParams holds input parameters for [Client.GetAdAccountAdsVolume] (METAADS_GET_AD_ACCOUNT_ADS_VOLUME).
type GetAdAccountAdsVolumeParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// PageID: Optional existing Facebook Page identifier to scope advertising-volume information.
	PageID string `json:"page_id,omitzero"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
	// RecommendationType: Optional recommendation category for the volume query; select an allowed enum value.
	RecommendationType string `json:"recommendation_type,omitzero"`
	// ShowBreakdownByActor: Optional flag requesting volume broken down by advertising actor; Meta does not document the actor grouping here; usually omit.
	ShowBreakdownByActor *bool `json:"show_breakdown_by_actor,omitzero"`
}

// GetAdAccountAdsVolume executes METAADS_GET_AD_ACCOUNT_ADS_VOLUME (Get Ad Account Ads Volume).
func (c *Client) GetAdAccountAdsVolume(ctx context.Context, in GetAdAccountAdsVolumeParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugGetAdAccountAdsVolume, in)
}

// GetAdAccountAffectedAdSetsParams holds input parameters for [Client.GetAdAccountAffectedAdSets] (METAADS_GET_AD_ACCOUNT_AFFECTEDADSETS).
type GetAdAccountAffectedAdSetsParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
}

// GetAdAccountAffectedAdSets executes METAADS_GET_AD_ACCOUNT_AFFECTEDADSETS (Get Ad Account Affectedadsets).
func (c *Client) GetAdAccountAffectedAdSets(ctx context.Context, in GetAdAccountAffectedAdSetsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugGetAdAccountAffectedAdSets, in)
}

// GetAdAccountAsyncRequestsParams holds input parameters for [Client.GetAdAccountAsyncRequests] (METAADS_GET_AD_ACCOUNT_ASYNC_REQUESTS).
type GetAdAccountAsyncRequestsParams struct {
	// Type: Return requests of this type: ASYNC_ADGROUP_CREATION, BATCH_API or DRAFTS.
	Type string `json:"type,omitzero"`
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// Status: Return requests in this processing state: ERROR, EXECUTING, FINISHED or INITIALIZED.
	Status string `json:"status,omitzero"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
}

// GetAdAccountAsyncRequests executes METAADS_GET_AD_ACCOUNT_ASYNC_REQUESTS (Get Ad Account Async Requests).
func (c *Client) GetAdAccountAsyncRequests(ctx context.Context, in GetAdAccountAsyncRequestsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugGetAdAccountAsyncRequests, in)
}

// GetAdAccountAudienceFunnelParams holds input parameters for [Client.GetAdAccountAudienceFunnel] (METAADS_GET_AD_ACCOUNT_AUDIENCE_FUNNEL).
type GetAdAccountAudienceFunnelParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
}

// GetAdAccountAudienceFunnel executes METAADS_GET_AD_ACCOUNT_AUDIENCE_FUNNEL (Get Ad Account Audience Funnel).
func (c *Client) GetAdAccountAudienceFunnel(ctx context.Context, in GetAdAccountAudienceFunnelParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugGetAdAccountAudienceFunnel, in)
}

// GetAdAccountControlsParams holds input parameters for [Client.GetAdAccountControls] (METAADS_GET_AD_ACCOUNT_ACCOUNT_CONTROLS).
type GetAdAccountControlsParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
}

// GetAdAccountControls executes METAADS_GET_AD_ACCOUNT_ACCOUNT_CONTROLS (Get Ad Account Account Controls).
func (c *Client) GetAdAccountControls(ctx context.Context, in GetAdAccountControlsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugGetAdAccountControls, in)
}

// GetAdAccountCustomAudienceTermsParams holds input parameters for [Client.GetAdAccountCustomAudienceTerms] (METAADS_GET_AD_ACCOUNT_CUSTOM_AUDIENCE_TERMS).
type GetAdAccountCustomAudienceTermsParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
}

// GetAdAccountCustomAudienceTerms executes METAADS_GET_AD_ACCOUNT_CUSTOM_AUDIENCE_TERMS (Get Ad Account Custom Audience Terms).
func (c *Client) GetAdAccountCustomAudienceTerms(ctx context.Context, in GetAdAccountCustomAudienceTermsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugGetAdAccountCustomAudienceTerms, in)
}

// GetAdAccountDSARecommendationsParams holds input parameters for [Client.GetAdAccountDSARecommendations] (METAADS_GET_AD_ACCOUNT_DSA_RECOMMENDATIONS).
type GetAdAccountDSARecommendationsParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
}

// GetAdAccountDSARecommendations executes METAADS_GET_AD_ACCOUNT_DSA_RECOMMENDATIONS (Get Ad Account Dsa Recommendations).
func (c *Client) GetAdAccountDSARecommendations(ctx context.Context, in GetAdAccountDSARecommendationsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugGetAdAccountDSARecommendations, in)
}

// GetAdAccountIOSFourteenCampaignLimitsParams holds input parameters for [Client.GetAdAccountIOSFourteenCampaignLimits] (METAADS_GET_AD_ACCOUNT_IOS_FOURTEEN_CAMPAIGN_LIMITS).
type GetAdAccountIOSFourteenCampaignLimitsParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// AppID: Numeric Meta App ID of the application whose iOS campaign limits to retrieve; not its app-store listing ID.
	AppID string `json:"app_id"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return, as a list or comma-separated string; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
}

// GetAdAccountIOSFourteenCampaignLimits executes METAADS_GET_AD_ACCOUNT_IOS_FOURTEEN_CAMPAIGN_LIMITS (Get Ad Account Ios Fourteen Campaign Limits).
func (c *Client) GetAdAccountIOSFourteenCampaignLimits(ctx context.Context, in GetAdAccountIOSFourteenCampaignLimitsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AppID) == "" {
		return ToolResult{}, nil, errors.New("metaads: app_id is required")
	}
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugGetAdAccountIOSFourteenCampaignLimits, in)
}

// GetAdAccountInstagramAccountsWithIABPParams holds input parameters for [Client.GetAdAccountInstagramAccountsWithIABP] (METAADS_GET_AD_ACCOUNT_INSTAGRAM_ACCOUNTS_WITH_IABP).
type GetAdAccountInstagramAccountsWithIABPParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// BusinessID: Optional existing business identifier for the connected Instagram account query; Meta does not document further filtering rules here;...
	BusinessID string `json:"business_id,omitzero"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
}

// GetAdAccountInstagramAccountsWithIABP executes METAADS_GET_AD_ACCOUNT_INSTAGRAM_ACCOUNTS_WITH_IABP (Get Ad Account Instagram Accounts With Iabp).
func (c *Client) GetAdAccountInstagramAccountsWithIABP(ctx context.Context, in GetAdAccountInstagramAccountsWithIABPParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugGetAdAccountInstagramAccountsWithIABP, in)
}

// GetAdAccountMCMEConversionsParams holds input parameters for [Client.GetAdAccountMCMEConversions] (METAADS_GET_AD_ACCOUNT_MCME_CONVERSIONS).
type GetAdAccountMCMEConversionsParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
}

// GetAdAccountMCMEConversions executes METAADS_GET_AD_ACCOUNT_MCME_CONVERSIONS (Get Ad Account Mcme Conversions).
func (c *Client) GetAdAccountMCMEConversions(ctx context.Context, in GetAdAccountMCMEConversionsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugGetAdAccountMCMEConversions, in)
}

// GetAdAccountMaxBidParams holds input parameters for [Client.GetAdAccountMaxBid] (METAADS_GET_AD_ACCOUNT_MAX_BID).
type GetAdAccountMaxBidParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
}

// GetAdAccountMaxBid executes METAADS_GET_AD_ACCOUNT_MAX_BID (Get Ad Account Max Bid).
func (c *Client) GetAdAccountMaxBid(ctx context.Context, in GetAdAccountMaxBidParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugGetAdAccountMaxBid, in)
}

// GetAdAccountMinimumBudgetsParams holds input parameters for [Client.GetAdAccountMinimumBudgets] (METAADS_GET_AD_ACCOUNT_MINIMUM_BUDGETS).
type GetAdAccountMinimumBudgetsParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// BidAmount: Provide this value if you want to get values for manual bid.
	BidAmount *int64 `json:"bid_amount,omitzero"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
}

// GetAdAccountMinimumBudgets executes METAADS_GET_AD_ACCOUNT_MINIMUM_BUDGETS (Get Ad Account Minimum Budgets).
func (c *Client) GetAdAccountMinimumBudgets(ctx context.Context, in GetAdAccountMinimumBudgetsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugGetAdAccountMinimumBudgets, in)
}

// GetAdAccountReachFrequencyPredictionsParams holds input parameters for [Client.GetAdAccountReachFrequencyPredictions] (METAADS_GET_AD_ACCOUNT_REACH_FREQUENCY_PREDICTIONS).
type GetAdAccountReachFrequencyPredictionsParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
}

// GetAdAccountReachFrequencyPredictions executes METAADS_GET_AD_ACCOUNT_REACH_FREQUENCY_PREDICTIONS (Get Ad Account Reach Frequency Predictions).
func (c *Client) GetAdAccountReachFrequencyPredictions(ctx context.Context, in GetAdAccountReachFrequencyPredictionsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugGetAdAccountReachFrequencyPredictions, in)
}

// GetAdAccountRuleHistoryParams holds input parameters for [Client.GetAdAccountRuleHistory] (METAADS_GET_AD_ACCOUNT_RULE_HISTORY).
type GetAdAccountRuleHistoryParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Action: Filter history by the recorded rule action, using an allowed enum value, such as PAUSED or CHANGED_BUDGET.
	Action string `json:"action,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// ObjectID: Optional identifier of an existing ad, ad set or campaign whose rule history to retrieve.
	ObjectID string `json:"object_id,omitzero"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
	// EvaluationType: Filter rule evaluations by how they ran: SCHEDULE for scheduled evaluation or TRIGGER for event-triggered evaluation.
	EvaluationType string `json:"evaluation_type,omitzero"`
	// HideNoChanges: If true, exclude history entries in which rule execution made no changes.
	HideNoChanges *bool `json:"hide_no_changes,omitzero"`
}

// GetAdAccountRuleHistory executes METAADS_GET_AD_ACCOUNT_RULE_HISTORY (Get Ad Account Rule History).
func (c *Client) GetAdAccountRuleHistory(ctx context.Context, in GetAdAccountRuleHistoryParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugGetAdAccountRuleHistory, in)
}

// GetAdAccountTargetingSentencesParams holds input parameters for [Client.GetAdAccountTargetingSentences] (METAADS_GET_AD_ACCOUNT_TARGETING_SENTENCES).
type GetAdAccountTargetingSentencesParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// DiscardAges: Optional age-discard flag for targeting sentences; usually omit.
	DiscardAges *bool `json:"discard_ages,omitzero"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
	// TargetingSpec: Meta targeting spec object, for example {"geo_locations":{"countries":["US"]},"age_min":18}.
	TargetingSpec json.RawMessage `json:"targeting_spec"`
	// DiscardPlacements: Optional placement-discard flag for targeting sentences; usually omit.
	DiscardPlacements *bool `json:"discard_placements,omitzero"`
	// HideTargetingSpecFromReturn: Optional flag for hiding the targeting specification from the response; usually omit.
	HideTargetingSpecFromReturn *bool `json:"hide_targeting_spec_from_return,omitzero"`
}

// GetAdAccountTargetingSentences executes METAADS_GET_AD_ACCOUNT_TARGETING_SENTENCES (Get Ad Account Targeting Sentences).
func (c *Client) GetAdAccountTargetingSentences(ctx context.Context, in GetAdAccountTargetingSentencesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	if raw := bytes.TrimSpace(in.TargetingSpec); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("metaads: targeting_spec is required")
	}
	return c.execute(ctx, SlugGetAdAccountTargetingSentences, in)
}

// GetAdAccountTrackingParams holds input parameters for [Client.GetAdAccountTracking] (METAADS_GET_AD_ACCOUNT_TRACKING).
type GetAdAccountTrackingParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
}

// GetAdAccountTracking executes METAADS_GET_AD_ACCOUNT_TRACKING (Get Ad Account Tracking).
func (c *Client) GetAdAccountTracking(ctx context.Context, in GetAdAccountTrackingParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugGetAdAccountTracking, in)
}

// GetAdAccountValueRuleSetParams holds input parameters for [Client.GetAdAccountValueRuleSet] (METAADS_GET_AD_ACCOUNT_VALUE_RULE_SET).
type GetAdAccountValueRuleSetParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// Status: Filter value-rule sets by lifecycle state: ACTIVE, DELETED or DRAFT.
	Status string `json:"status,omitzero"`
	// ProductType: Filter value-rule sets by their advertising use: AUDIENCE, LEADGEN_ADS or OMNI_CHANNEL.
	ProductType string `json:"product_type,omitzero"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
}

// GetAdAccountValueRuleSet executes METAADS_GET_AD_ACCOUNT_VALUE_RULE_SET (Get Ad Account Value Rule Set).
func (c *Client) GetAdAccountValueRuleSet(ctx context.Context, in GetAdAccountValueRuleSetParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugGetAdAccountValueRuleSet, in)
}

// GetAdAccountsParams holds input parameters for [Client.GetAdAccounts] (METAADS_GET_AD_ACCOUNTS).
type GetAdAccountsParams struct {
	// Limit: Maximum number of ad accounts to return (default 25).
	Limit *int64 `json:"limit,omitzero"`
	// Fields: Comma-separated list of fields to retrieve.
	Fields string `json:"fields,omitzero"`
}

// GetAdAccounts executes METAADS_GET_AD_ACCOUNTS (Get Ad Accounts).
func (c *Client) GetAdAccounts(ctx context.Context, in GetAdAccountsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugGetAdAccounts, in)
}

// GetAdCreativeParams holds input parameters for [Client.GetAdCreative] (METAADS_GET_AD_CREATIVE).
type GetAdCreativeParams struct {
	// Fields: List of fields to include in the response.
	Fields string `json:"fields,omitzero"`
	// CreativeID: The ID of the ad creative to retrieve.
	CreativeID string `json:"creative_id"`
}

// GetAdCreative executes METAADS_GET_AD_CREATIVE (Get Ad Creative).
func (c *Client) GetAdCreative(ctx context.Context, in GetAdCreativeParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.CreativeID) == "" {
		return ToolResult{}, nil, errors.New("metaads: creative_id is required")
	}
	return c.execute(ctx, SlugGetAdCreative, in)
}

// GetAdObjectTargetingSentencesParams holds input parameters for [Client.GetAdObjectTargetingSentences] (METAADS_GET_AD_OBJECT_TARGETING_SENTENCES).
type GetAdObjectTargetingSentencesParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// ObjectID: Numeric ID of an existing ad or ad set, not an ad account.
	ObjectID string `json:"object_id"`
}

// GetAdObjectTargetingSentences executes METAADS_GET_AD_OBJECT_TARGETING_SENTENCES (Get Ad Object Targeting Sentences).
func (c *Client) GetAdObjectTargetingSentences(ctx context.Context, in GetAdObjectTargetingSentencesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ObjectID) == "" {
		return ToolResult{}, nil, errors.New("metaads: object_id is required")
	}
	return c.execute(ctx, SlugGetAdObjectTargetingSentences, in)
}

// GetAdPreviewParams holds input parameters for [Client.GetAdPreview] (METAADS_GET_AD_PREVIEW).
type GetAdPreviewParams struct {
	// Post: JSON object describing the post to render.
	Post json.RawMessage `json:"post,omitzero"`
	// Width: Preview width in pixels, when a custom size is needed.
	Width *int64 `json:"width,omitzero"`
	// Height: Preview height in pixels, when a custom size is needed.
	Height *int64 `json:"height,omitzero"`
	// Locale: Locale in which to render the preview, such as en_US.
	Locale string `json:"locale,omitzero"`
	// EndDate: Preview end date as a Meta-compatible datetime string.
	EndDate string `json:"end_date,omitzero"`
	// AdFormat: Meta ad placement format to render.
	AdFormat string `json:"ad_format"`
	// ObjectID: Numeric ID of the existing Meta Ad or Ad Creative to preview.
	ObjectID string `json:"object_id"`
	// StartDate: Preview start date as a Meta-compatible datetime string.
	StartDate string `json:"start_date,omitzero"`
	// RenderType: Meta preview rendering mode.
	RenderType string `json:"render_type,omitzero"`
	// PlacePageID: Numeric ID of the Place Page to use in the preview.
	PlacePageID *int64 `json:"place_page_id,omitzero"`
	// CreativeFeature: Meta creative feature to apply while rendering the preview.
	CreativeFeature string `json:"creative_feature,omitzero"`
	// ProductItemIDs: Product item IDs to include in the preview.
	ProductItemIDs []string `json:"product_item_ids,omitzero"`
	// DynamicAssetLabel: Dynamic asset label to select for the preview.
	DynamicAssetLabel string `json:"dynamic_asset_label,omitzero"`
	// DynamicCreativeSpec: JSON object describing the dynamic creative configuration.
	DynamicCreativeSpec json.RawMessage `json:"dynamic_creative_spec,omitzero"`
	// DynamicCustomization: JSON object describing dynamic preview customization.
	DynamicCustomization json.RawMessage `json:"dynamic_customization,omitzero"`
}

// GetAdPreview executes METAADS_GET_AD_PREVIEW (Get Ad Preview).
func (c *Client) GetAdPreview(ctx context.Context, in GetAdPreviewParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdFormat) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_format is required")
	}
	if strings.TrimSpace(in.ObjectID) == "" {
		return ToolResult{}, nil, errors.New("metaads: object_id is required")
	}
	return c.execute(ctx, SlugGetAdPreview, in)
}

// GetAdSetAsyncAdRequestsParams holds input parameters for [Client.GetAdSetAsyncAdRequests] (METAADS_GET_AD_SET_ASYNC_AD_REQUESTS).
type GetAdSetAsyncAdRequestsParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// Statuses: Only return requests with these statuses, supplied as an array of supported status values.
	Statuses []json.RawMessage `json:"statuses,omitzero"`
	// AdSetID: Numeric ID of the ad set.
	AdSetID string `json:"ad_set_id"`
}

// GetAdSetAsyncAdRequests executes METAADS_GET_AD_SET_ASYNC_AD_REQUESTS (Get Ad Set Async Ad Requests).
func (c *Client) GetAdSetAsyncAdRequests(ctx context.Context, in GetAdSetAsyncAdRequestsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdSetID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_set_id is required")
	}
	return c.execute(ctx, SlugGetAdSetAsyncAdRequests, in)
}

// GetAdStudyParams holds input parameters for [Client.GetAdStudy] (METAADS_GET_AD_STUDY).
type GetAdStudyParams struct {
	// Fields: Ad-study fields to return.
	Fields string `json:"fields,omitzero"`
	// StudyID: Numeric Meta ad-study ID.
	StudyID string `json:"study_id"`
}

// GetAdStudy executes METAADS_GET_AD_STUDY (Get Ad Study).
func (c *Client) GetAdStudy(ctx context.Context, in GetAdStudyParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.StudyID) == "" {
		return ToolResult{}, nil, errors.New("metaads: study_id is required")
	}
	return c.execute(ctx, SlugGetAdStudy, in)
}

// GetAdVideoBoostAdsListParams holds input parameters for [Client.GetAdVideoBoostAdsList] (METAADS_GET_AD_VIDEO_BOOST_ADS_LIST).
type GetAdVideoBoostAdsListParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// AdVideoID: Numeric ID of the ad video.
	AdVideoID string `json:"ad_video_id"`
}

// GetAdVideoBoostAdsList executes METAADS_GET_AD_VIDEO_BOOST_ADS_LIST (Get Ad Video Boost Ads List).
func (c *Client) GetAdVideoBoostAdsList(ctx context.Context, in GetAdVideoBoostAdsListParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdVideoID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_video_id is required")
	}
	return c.execute(ctx, SlugGetAdVideoBoostAdsList, in)
}

// GetAdVideoCaptionsParams holds input parameters for [Client.GetAdVideoCaptions] (METAADS_GET_AD_VIDEO_CAPTIONS).
type GetAdVideoCaptionsParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// AdVideoID: Numeric ID of the ad video.
	AdVideoID string `json:"ad_video_id"`
}

// GetAdVideoCaptions executes METAADS_GET_AD_VIDEO_CAPTIONS (Get Ad Video Captions).
func (c *Client) GetAdVideoCaptions(ctx context.Context, in GetAdVideoCaptionsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdVideoID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_video_id is required")
	}
	return c.execute(ctx, SlugGetAdVideoCaptions, in)
}

// GetAdVideoCrosspostSharedPagesParams holds input parameters for [Client.GetAdVideoCrosspostSharedPages] (METAADS_GET_AD_VIDEO_CROSSPOST_SHARED_PAGES).
type GetAdVideoCrosspostSharedPagesParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// AdVideoID: Numeric ID of the ad video.
	AdVideoID string `json:"ad_video_id"`
}

// GetAdVideoCrosspostSharedPages executes METAADS_GET_AD_VIDEO_CROSSPOST_SHARED_PAGES (Get Ad Video Crosspost Shared Pages).
func (c *Client) GetAdVideoCrosspostSharedPages(ctx context.Context, in GetAdVideoCrosspostSharedPagesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdVideoID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_video_id is required")
	}
	return c.execute(ctx, SlugGetAdVideoCrosspostSharedPages, in)
}

// GetAdVideoInsightsParams holds input parameters for [Client.GetAdVideoInsights] (METAADS_GET_AD_VIDEO_INSIGHTS).
type GetAdVideoInsightsParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Since: Lower bound of the insight time range, as a Unix timestamp in seconds or an ISO 8601 date/time string.
	Since string `json:"since,omitzero"`
	// Until: Upper bound of the insight time range, as a Unix timestamp in seconds or an ISO 8601 date/time string.
	Until string `json:"until,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// Metric: Video insight metric names, such as total_video_views, as a list of strings.
	Metric []string `json:"metric,omitzero"`
	// Period: Aggregation period for the selected metrics, such as day or lifetime; choose a period supported by each metric.
	Period string `json:"period,omitzero"`
	// AdVideoID: Numeric ID of the ad video.
	AdVideoID string `json:"ad_video_id"`
}

// GetAdVideoInsights executes METAADS_GET_AD_VIDEO_INSIGHTS (Get Ad Video Insights).
func (c *Client) GetAdVideoInsights(ctx context.Context, in GetAdVideoInsightsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdVideoID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_video_id is required")
	}
	return c.execute(ctx, SlugGetAdVideoInsights, in)
}

// GetAdVideoLikesParams holds input parameters for [Client.GetAdVideoLikes] (METAADS_GET_AD_VIDEO_LIKES).
type GetAdVideoLikesParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// AdVideoID: Numeric ID of the ad video.
	AdVideoID string `json:"ad_video_id"`
}

// GetAdVideoLikes executes METAADS_GET_AD_VIDEO_LIKES (Get Ad Video Likes).
func (c *Client) GetAdVideoLikes(ctx context.Context, in GetAdVideoLikesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdVideoID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_video_id is required")
	}
	return c.execute(ctx, SlugGetAdVideoLikes, in)
}

// GetAdVideoPollSettingsParams holds input parameters for [Client.GetAdVideoPollSettings] (METAADS_GET_AD_VIDEO_POLL_SETTINGS).
type GetAdVideoPollSettingsParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return, as a list or comma-separated string; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// AdVideoID: Numeric ID of the ad video.
	AdVideoID string `json:"ad_video_id"`
}

// GetAdVideoPollSettings executes METAADS_GET_AD_VIDEO_POLL_SETTINGS (Get Ad Video Poll Settings).
func (c *Client) GetAdVideoPollSettings(ctx context.Context, in GetAdVideoPollSettingsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdVideoID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_video_id is required")
	}
	return c.execute(ctx, SlugGetAdVideoPollSettings, in)
}

// GetAdVideoPollsParams holds input parameters for [Client.GetAdVideoPolls] (METAADS_GET_AD_VIDEO_POLLS).
type GetAdVideoPollsParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return, as a list or comma-separated string; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// AdVideoID: Numeric ID of the ad video.
	AdVideoID string `json:"ad_video_id"`
}

// GetAdVideoPolls executes METAADS_GET_AD_VIDEO_POLLS (Get Ad Video Polls).
func (c *Client) GetAdVideoPolls(ctx context.Context, in GetAdVideoPollsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdVideoID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_video_id is required")
	}
	return c.execute(ctx, SlugGetAdVideoPolls, in)
}

// GetAdVideoSponsorTagsParams holds input parameters for [Client.GetAdVideoSponsorTags] (METAADS_GET_AD_VIDEO_SPONSOR_TAGS).
type GetAdVideoSponsorTagsParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// AdVideoID: Numeric ID of the ad video.
	AdVideoID string `json:"ad_video_id"`
}

// GetAdVideoSponsorTags executes METAADS_GET_AD_VIDEO_SPONSOR_TAGS (Get Ad Video Sponsor Tags).
func (c *Client) GetAdVideoSponsorTags(ctx context.Context, in GetAdVideoSponsorTagsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdVideoID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_video_id is required")
	}
	return c.execute(ctx, SlugGetAdVideoSponsorTags, in)
}

// GetBusinessAdAccountInfosParams holds input parameters for [Client.GetBusinessAdAccountInfos] (METAADS_GET_BUSINESS_AD_ACCOUNT_INFOS).
type GetBusinessAdAccountInfosParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// UserID: Numeric ID of an existing user to filter the business's ad-account information.
	UserID string `json:"user_id,omitzero"`
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
	// AdAccountID: ID of an existing ad account to filter the business information.
	AdAccountID string `json:"ad_account_id,omitzero"`
	// ParentAdvertiserID: ID of an existing parent advertiser to filter account information.
	ParentAdvertiserID string `json:"parent_advertiser_id,omitzero"`
}

// GetBusinessAdAccountInfos executes METAADS_GET_BUSINESS_AD_ACCOUNT_INFOS (Get Business Ad Account Infos).
func (c *Client) GetBusinessAdAccountInfos(ctx context.Context, in GetBusinessAdAccountInfosParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	return c.execute(ctx, SlugGetBusinessAdAccountInfos, in)
}

// GetBusinessAdCustomDerivedMetricsParams holds input parameters for [Client.GetBusinessAdCustomDerivedMetrics] (METAADS_GET_BUSINESS_AD_CUSTOM_DERIVED_METRICS).
type GetBusinessAdCustomDerivedMetricsParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Scope: Level at which to retrieve custom metric definitions: ACCOUNT, BUSINESS or BUSINESS_ASSET_GROUP.
	Scope string `json:"scope,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
	// AdhocCustomMetrics: Optional ad hoc metric definitions as strings; Meta does not document their value format for this operation; usually omit.
	AdhocCustomMetrics []string `json:"adhoc_custom_metrics,omitzero"`
}

// GetBusinessAdCustomDerivedMetrics executes METAADS_GET_BUSINESS_AD_CUSTOM_DERIVED_METRICS (Get Business Ad Custom Derived Metrics).
func (c *Client) GetBusinessAdCustomDerivedMetrics(ctx context.Context, in GetBusinessAdCustomDerivedMetricsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	return c.execute(ctx, SlugGetBusinessAdCustomDerivedMetrics, in)
}

// GetBusinessAdsDatasetParams holds input parameters for [Client.GetBusinessAdsDataset] (METAADS_GET_BUSINESS_ADS_DATASET).
type GetBusinessAdsDatasetParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// SortBy: Sort datasets by LAST_FIRED_TIME or NAME.
	SortBy string `json:"sort_by,omitzero"`
	// IDFilter: Dataset ID string used to retrieve matching datasets; use id from METAADS_GET_BUSINESS_ADS_DATASET.
	IDFilter string `json:"id_filter,omitzero"`
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
	// NameFilter: Dataset name to match, as text.
	NameFilter string `json:"name_filter,omitzero"`
}

// GetBusinessAdsDataset executes METAADS_GET_BUSINESS_ADS_DATASET (Get Business Ads Dataset).
func (c *Client) GetBusinessAdsDataset(ctx context.Context, in GetBusinessAdsDatasetParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	return c.execute(ctx, SlugGetBusinessAdsDataset, in)
}

// GetBusinessAdsReportingMMMReportsParams holds input parameters for [Client.GetBusinessAdsReportingMMMReports] (METAADS_GET_BUSINESS_ADS_REPORTING_MMM_REPORTS).
type GetBusinessAdsReportingMMMReportsParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// Filtering: Array of filters, each {"field": string, "operator": a supported operator such as EQUAL, IN, CONTAIN or GREATER_THAN, "value": string}.
	Filtering []json.RawMessage `json:"filtering,omitzero"`
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
}

// GetBusinessAdsReportingMMMReports executes METAADS_GET_BUSINESS_ADS_REPORTING_MMM_REPORTS (Get Business Ads Reporting Mmm Reports).
func (c *Client) GetBusinessAdsReportingMMMReports(ctx context.Context, in GetBusinessAdsReportingMMMReportsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	return c.execute(ctx, SlugGetBusinessAdsReportingMMMReports, in)
}

// GetBusinessAdsReportingMMMSchedulersParams holds input parameters for [Client.GetBusinessAdsReportingMMMSchedulers] (METAADS_GET_BUSINESS_ADS_REPORTING_MMM_SCHEDULERS).
type GetBusinessAdsReportingMMMSchedulersParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
}

// GetBusinessAdsReportingMMMSchedulers executes METAADS_GET_BUSINESS_ADS_REPORTING_MMM_SCHEDULERS (Get Business Ads Reporting Mmm Schedulers).
func (c *Client) GetBusinessAdsReportingMMMSchedulers(ctx context.Context, in GetBusinessAdsReportingMMMSchedulersParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	return c.execute(ctx, SlugGetBusinessAdsReportingMMMSchedulers, in)
}

// GetBusinessAudienceNetworkPlacementsParams holds input parameters for [Client.GetBusinessAudienceNetworkPlacements] (METAADS_GET_BUSINESS_AUDIENCE_NETWORK_PLACEMENTS).
type GetBusinessAudienceNetworkPlacementsParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
}

// GetBusinessAudienceNetworkPlacements executes METAADS_GET_BUSINESS_AUDIENCE_NETWORK_PLACEMENTS (Get Business Audience Network Placements).
func (c *Client) GetBusinessAudienceNetworkPlacements(ctx context.Context, in GetBusinessAudienceNetworkPlacementsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	return c.execute(ctx, SlugGetBusinessAudienceNetworkPlacements, in)
}

// GetBusinessCPASBusinessSetupConfigParams holds input parameters for [Client.GetBusinessCPASBusinessSetupConfig] (METAADS_GET_BUSINESS_CPAS_BUSINESS_SETUP_CONFIG).
type GetBusinessCPASBusinessSetupConfigParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return, as a list or comma-separated string; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
}

// GetBusinessCPASBusinessSetupConfig executes METAADS_GET_BUSINESS_CPAS_BUSINESS_SETUP_CONFIG (Get Business Cpas Business Setup Config).
func (c *Client) GetBusinessCPASBusinessSetupConfig(ctx context.Context, in GetBusinessCPASBusinessSetupConfigParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	return c.execute(ctx, SlugGetBusinessCPASBusinessSetupConfig, in)
}

// GetBusinessCPASMerchantConfigParams holds input parameters for [Client.GetBusinessCPASMerchantConfig] (METAADS_GET_BUSINESS_CPAS_MERCHANT_CONFIG).
type GetBusinessCPASMerchantConfigParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return, as a list or comma-separated string; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
}

// GetBusinessCPASMerchantConfig executes METAADS_GET_BUSINESS_CPAS_MERCHANT_CONFIG (Get Business Cpas Merchant Config).
func (c *Client) GetBusinessCPASMerchantConfig(ctx context.Context, in GetBusinessCPASMerchantConfigParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	return c.execute(ctx, SlugGetBusinessCPASMerchantConfig, in)
}

// GetBusinessCommerceMerchantSettingsParams holds input parameters for [Client.GetBusinessCommerceMerchantSettings] (METAADS_GET_BUSINESS_COMMERCE_MERCHANT_SETTINGS).
type GetBusinessCommerceMerchantSettingsParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
}

// GetBusinessCommerceMerchantSettings executes METAADS_GET_BUSINESS_COMMERCE_MERCHANT_SETTINGS (Get Business Commerce Merchant Settings).
func (c *Client) GetBusinessCommerceMerchantSettings(ctx context.Context, in GetBusinessCommerceMerchantSettingsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	return c.execute(ctx, SlugGetBusinessCommerceMerchantSettings, in)
}

// GetBusinessCreditCardsParams holds input parameters for [Client.GetBusinessCreditCards] (METAADS_GET_BUSINESS_CREDIT_CARDS).
type GetBusinessCreditCardsParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return, as a list or comma-separated string; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
}

// GetBusinessCreditCards executes METAADS_GET_BUSINESS_CREDIT_CARDS (Get Business Credit Cards).
func (c *Client) GetBusinessCreditCards(ctx context.Context, in GetBusinessCreditCardsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	return c.execute(ctx, SlugGetBusinessCreditCards, in)
}

// GetBusinessExtendedCreditParams holds input parameters for [Client.GetBusinessExtendedCredit] (METAADS_GET_BUSINESS_EXTENDED_CREDIT).
type GetBusinessExtendedCreditParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return, as a list or comma-separated string; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
	// OrderByIsOwnedCredential: Optional ordering by whether the business owns the credit credential; Meta does not document the sort direction; usually omit.
	OrderByIsOwnedCredential *bool `json:"order_by_is_owned_credential,omitzero"`
}

// GetBusinessExtendedCredit executes METAADS_GET_BUSINESS_EXTENDED_CREDIT (Get Business Extended Credit).
func (c *Client) GetBusinessExtendedCredit(ctx context.Context, in GetBusinessExtendedCreditParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	return c.execute(ctx, SlugGetBusinessExtendedCredit, in)
}

// GetBusinessExtendedCreditApplicationsParams holds input parameters for [Client.GetBusinessExtendedCreditApplications] (METAADS_GET_BUSINESS_EXTENDED_CREDIT_APPLICATIONS).
type GetBusinessExtendedCreditApplicationsParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return, as a list or comma-separated string; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
	// OnlyShowPending: Optional pending-application filter; usually omit unless you need pending applications only.
	OnlyShowPending *bool `json:"only_show_pending,omitzero"`
}

// GetBusinessExtendedCreditApplications executes METAADS_GET_BUSINESS_EXTENDED_CREDIT_APPLICATIONS (Get Business Extended Credit Applications).
func (c *Client) GetBusinessExtendedCreditApplications(ctx context.Context, in GetBusinessExtendedCreditApplicationsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	return c.execute(ctx, SlugGetBusinessExtendedCreditApplications, in)
}

// GetBusinessMeasurementReportDatasetParams holds input parameters for [Client.GetBusinessMeasurementReportDataset] (METAADS_GET_BUSINESS_THIRD_PARTY_MEASUREMENT_REPORT_DATASET).
type GetBusinessMeasurementReportDatasetParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return, as a list or comma-separated string; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
}

// GetBusinessMeasurementReportDataset executes METAADS_GET_BUSINESS_THIRD_PARTY_MEASUREMENT_REPORT_DATASET (Get Business Third Party Measurement Report Dataset).
func (c *Client) GetBusinessMeasurementReportDataset(ctx context.Context, in GetBusinessMeasurementReportDatasetParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	return c.execute(ctx, SlugGetBusinessMeasurementReportDataset, in)
}

// GetBusinessOpenbridgeConfigurationsParams holds input parameters for [Client.GetBusinessOpenbridgeConfigurations] (METAADS_GET_BUSINESS_OPENBRIDGE_CONFIGURATIONS).
type GetBusinessOpenbridgeConfigurationsParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return, as a list or comma-separated string; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
}

// GetBusinessOpenbridgeConfigurations executes METAADS_GET_BUSINESS_OPENBRIDGE_CONFIGURATIONS (Get Business Openbridge Configurations).
func (c *Client) GetBusinessOpenbridgeConfigurations(ctx context.Context, in GetBusinessOpenbridgeConfigurationsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	return c.execute(ctx, SlugGetBusinessOpenbridgeConfigurations, in)
}

// GetBusinessPartnerAccountLinkingParams holds input parameters for [Client.GetBusinessPartnerAccountLinking] (METAADS_GET_BUSINESS_PARTNER_ACCOUNT_LINKING).
type GetBusinessPartnerAccountLinkingParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return, as a list or comma-separated string; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
}

// GetBusinessPartnerAccountLinking executes METAADS_GET_BUSINESS_PARTNER_ACCOUNT_LINKING (Get Business Partner Account Linking).
func (c *Client) GetBusinessPartnerAccountLinking(ctx context.Context, in GetBusinessPartnerAccountLinkingParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	return c.execute(ctx, SlugGetBusinessPartnerAccountLinking, in)
}

// GetBusinessPictureParams holds input parameters for [Client.GetBusinessPicture] (METAADS_GET_BUSINESS_PICTURE).
type GetBusinessPictureParams struct {
	// Type: Picture-size preset; choose one of the listed values, or omit for Meta's default.
	Type string `json:"type,omitzero"`
	// Width: Requested image width, as an integer.
	Width *int64 `json:"width,omitzero"`
	// Height: Requested image height, as an integer.
	Height *int64 `json:"height,omitzero"`
	// Redirect: Must be false: return JSON picture metadata instead of redirecting to image bytes.
	Redirect *bool `json:"redirect,omitzero"`
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
}

// GetBusinessPicture executes METAADS_GET_BUSINESS_PICTURE (Get Business Picture).
func (c *Client) GetBusinessPicture(ctx context.Context, in GetBusinessPictureParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	return c.execute(ctx, SlugGetBusinessPicture, in)
}

// GetBusinessPreverifiedNumbersParams holds input parameters for [Client.GetBusinessPreverifiedNumbers] (METAADS_GET_BUSINESS_PREVERIFIED_NUMBERS).
type GetBusinessPreverifiedNumbersParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return, as a list or comma-separated string; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
	// PhoneNumber: The business pre-verified phone number's display phone number.
	PhoneNumber string `json:"phone_number,omitzero"`
	// CodeVerificationStatus: EXPIRED (verified more than 14 days ago), NOT_VERIFIED (never verified) or VERIFIED (verified in the last 14 days).
	CodeVerificationStatus string `json:"code_verification_status,omitzero"`
}

// GetBusinessPreverifiedNumbers executes METAADS_GET_BUSINESS_PREVERIFIED_NUMBERS (Get Business Preverified Numbers).
func (c *Client) GetBusinessPreverifiedNumbers(ctx context.Context, in GetBusinessPreverifiedNumbersParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	return c.execute(ctx, SlugGetBusinessPreverifiedNumbers, in)
}

// GetBusinessResellerGuidancesParams holds input parameters for [Client.GetBusinessResellerGuidances] (METAADS_GET_BUSINESS_RESELLER_GUIDANCES).
type GetBusinessResellerGuidancesParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return, as a list or comma-separated string; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
}

// GetBusinessResellerGuidances executes METAADS_GET_BUSINESS_RESELLER_GUIDANCES (Get Business Reseller Guidances).
func (c *Client) GetBusinessResellerGuidances(ctx context.Context, in GetBusinessResellerGuidancesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	return c.execute(ctx, SlugGetBusinessResellerGuidances, in)
}

// GetCatalogEventStatsParams holds input parameters for [Client.GetCatalogEventStats] (METAADS_GET_CATALOG_EVENT_STATS).
type GetCatalogEventStatsParams struct {
	// Limit: Maximum event-stat rows to return in this page (1-100).
	Limit *int64 `json:"limit,omitzero"`
	// Cursor: Opaque next_cursor from a previous call.
	Cursor string `json:"cursor,omitzero"`
	// Fields: Product event-stat fields to return.
	Fields string `json:"fields,omitzero"`
	// Breakdowns: Optional device-type breakdown.
	Breakdowns []string `json:"breakdowns,omitzero"`
	// CatalogID: Numeric ID of the Meta product catalog whose event statistics to read.
	CatalogID string `json:"catalog_id"`
}

// GetCatalogEventStats executes METAADS_GET_CATALOG_EVENT_STATS (Get Catalog Event Stats).
func (c *Client) GetCatalogEventStats(ctx context.Context, in GetCatalogEventStatsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.CatalogID) == "" {
		return ToolResult{}, nil, errors.New("metaads: catalog_id is required")
	}
	return c.execute(ctx, SlugGetCatalogEventStats, in)
}

// GetCurrentAppParams holds input parameters for [Client.GetCurrentApp] (METAADS_GET_CURRENT_APP).
type GetCurrentAppParams struct {
	// Fields: Application fields to return, as a CSV string or a list of individual Graph API field names.
	Fields string `json:"fields,omitzero"`
}

// GetCurrentApp executes METAADS_GET_CURRENT_APP (Get Current Meta App).
func (c *Client) GetCurrentApp(ctx context.Context, in GetCurrentAppParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugGetCurrentApp, in)
}

// GetCustomAudienceHealthParams holds input parameters for [Client.GetCustomAudienceHealth] (METAADS_GET_CUSTOM_AUDIENCE_HEALTH).
type GetCustomAudienceHealthParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// ValueCountry: The country associated to the value field.
	ValueCountry string `json:"value_country,omitzero"`
	// ValueVersion: The value version of this calculation (e.g.
	ValueVersion *int64 `json:"value_version,omitzero"`
	// ProcessedDate: The UTC date on which the data was received, this will be a string in the format YYYY-MM-DD i.e.
	ProcessedDate string `json:"processed_date,omitzero"`
	// ValueCurrency: The currency associated to the value field.
	ValueCurrency string `json:"value_currency,omitzero"`
	// CalculatedDate: The UTC calculated date / click date associated with this information, this will be a string in the format YYYY-MM-DD i.e.
	CalculatedDate string `json:"calculated_date,omitzero"`
	// CustomAudienceID: Numeric ID of the custom audience.
	CustomAudienceID string `json:"custom_audience_id"`
	// ValueAggregationDuration: The duration over which this value type was calculated.
	ValueAggregationDuration *int64 `json:"value_aggregation_duration,omitzero"`
}

// GetCustomAudienceHealth executes METAADS_GET_CUSTOM_AUDIENCE_HEALTH (Get Custom Audience Health).
func (c *Client) GetCustomAudienceHealth(ctx context.Context, in GetCustomAudienceHealthParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.CustomAudienceID) == "" {
		return ToolResult{}, nil, errors.New("metaads: custom_audience_id is required")
	}
	return c.execute(ctx, SlugGetCustomAudienceHealth, in)
}

// GetCustomAudienceSessionsParams holds input parameters for [Client.GetCustomAudienceSessions] (METAADS_GET_CUSTOM_AUDIENCE_SESSIONS).
type GetCustomAudienceSessionsParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// SessionID: Optional integer upload-session identifier to inspect, matching the session_id used when uploading audience members; omit to retrieve...
	SessionID string `json:"session_id,omitzero"`
	// CustomAudienceID: Numeric ID of the custom audience.
	CustomAudienceID string `json:"custom_audience_id"`
}

// GetCustomAudienceSessions executes METAADS_GET_CUSTOM_AUDIENCE_SESSIONS (Get Custom Audience Sessions).
func (c *Client) GetCustomAudienceSessions(ctx context.Context, in GetCustomAudienceSessionsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.CustomAudienceID) == "" {
		return ToolResult{}, nil, errors.New("metaads: custom_audience_id is required")
	}
	return c.execute(ctx, SlugGetCustomAudienceSessions, in)
}

// GetCustomAudienceSharedAccountInfoParams holds input parameters for [Client.GetCustomAudienceSharedAccountInfo] (METAADS_GET_CUSTOM_AUDIENCE_SHARED_ACCOUNT_INFO).
type GetCustomAudienceSharedAccountInfoParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// CustomAudienceID: Numeric ID of the custom audience.
	CustomAudienceID string `json:"custom_audience_id"`
}

// GetCustomAudienceSharedAccountInfo executes METAADS_GET_CUSTOM_AUDIENCE_SHARED_ACCOUNT_INFO (Get Custom Audience Shared Account Info).
func (c *Client) GetCustomAudienceSharedAccountInfo(ctx context.Context, in GetCustomAudienceSharedAccountInfoParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.CustomAudienceID) == "" {
		return ToolResult{}, nil, errors.New("metaads: custom_audience_id is required")
	}
	return c.execute(ctx, SlugGetCustomAudienceSharedAccountInfo, in)
}

// GetInsightsParams holds input parameters for [Client.GetInsights] (METAADS_GET_INSIGHTS).
type GetInsightsParams struct {
	// Sort: Field to sort by, with optional _ascending or _descending suffix (default ascending).
	Sort []string `json:"sort,omitzero"`
	// After: Cursor for the next page of results, usually taken from paging.cursors.after in the previous response.
	After string `json:"after,omitzero"`
	// Level: Result aggregation level: account, campaign, adset, or ad.
	Level string `json:"level,omitzero"`
	// Limit: Maximum number of insight rows to return for this page.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Cursor for the previous page of results, usually taken from paging.cursors.before in the previous response.
	Before string `json:"before,omitzero"`
	// Fields: List of metric fields to include in the response.
	Fields string `json:"fields,omitzero"`
	// Summary: Metric fields to include in the aggregate summary response object.
	Summary []string `json:"summary,omitzero"`
	// Filtering: Filters to apply to the data.
	Filtering []json.RawMessage `json:"filtering,omitzero"`
	// ObjectID: ID of the object to get insights for (ad account, campaign, ad set, or ad).
	ObjectID string `json:"object_id"`
	// Breakdowns: List of breakdown dimensions to apply to the data, such as publisher_platform, platform_position, impression_device, age, gender,...
	Breakdowns []string `json:"breakdowns,omitzero"`
	// TimeRange: Custom inclusive date range with since and until in YYYY-MM-DD format.
	TimeRange json.RawMessage `json:"time_range,omitzero"`
	// DatePreset: Relative reporting date range.
	DatePreset string `json:"date_preset,omitzero"`
	// ExportName: Provider-native export name preference forwarded on the Insights GET; no file is returned by this action.
	ExportName string `json:"export_name,omitzero"`
	// TimeRanges: One or more inclusive since/until date ranges in YYYY-MM-DD format.
	TimeRanges []json.RawMessage `json:"time_ranges,omitzero"`
	// ExportFormat: Provider-native xls/csv export preference forwarded on the Insights GET.
	ExportFormat string `json:"export_format,omitzero"`
	// ExportColumns: Provider-native export column preference forwarded on the Insights GET.
	ExportColumns []string `json:"export_columns,omitzero"`
	// TimeIncrement: How to divide the selected date range into result periods.
	TimeIncrement string `json:"time_increment,omitzero"`
	// DefaultSummary: Include an aggregate summary with the selected fields.
	DefaultSummary *bool `json:"default_summary,omitzero"`
	// ProductIDLimit: Maximum product IDs returned per ad when using the product_id breakdown.
	ProductIDLimit *int64 `json:"product_id_limit,omitzero"`
	// ActionBreakdowns: Action dimensions such as action_type, action_device, or action_destination.
	ActionBreakdowns []string `json:"action_breakdowns,omitzero"`
	// DateRangeDefaulted: Internal field to track if date_preset was defaulted.
	DateRangeDefaulted *bool `json:"date_range_defaulted,omitzero"`
	// FieldTransformations: Internal field to track any field transformations made.
	FieldTransformations []json.RawMessage `json:"field_transformations,omitzero"`
	// BreakdownTransformations: Internal field to track breakdown fields moved out of fields.
	BreakdownTransformations []json.RawMessage `json:"breakdown_transformations,omitzero"`
	// SummaryActionBreakdowns: Action breakdown dimensions for the aggregate summary; Meta defaults to action_type.
	SummaryActionBreakdowns []string `json:"summary_action_breakdowns,omitzero"`
	// ActionAttributionWindows: Attribution windows for conversion metrics.
	ActionAttributionWindows []string `json:"action_attribution_windows,omitzero"`
	// UseAccountAttributionSetting: Use attribution settings defined on the ad account when true.
	UseAccountAttributionSetting *bool `json:"use_account_attribution_setting,omitzero"`
}

// GetInsights executes METAADS_GET_INSIGHTS (Get Insights).
func (c *Client) GetInsights(ctx context.Context, in GetInsightsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ObjectID) == "" {
		return ToolResult{}, nil, errors.New("metaads: object_id is required")
	}
	return c.execute(ctx, SlugGetInsights, in)
}

// GetLeadFormTestLeadsParams holds input parameters for [Client.GetLeadFormTestLeads] (METAADS_GET_LEAD_FORM_TEST_LEADS).
type GetLeadFormTestLeadsParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// LeadgenFormID: Numeric ID of the lead form.
	LeadgenFormID string `json:"leadgen_form_id"`
}

// GetLeadFormTestLeads executes METAADS_GET_LEAD_FORM_TEST_LEADS (Get Lead Form Test Leads).
func (c *Client) GetLeadFormTestLeads(ctx context.Context, in GetLeadFormTestLeadsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.LeadgenFormID) == "" {
		return ToolResult{}, nil, errors.New("metaads: leadgen_form_id is required")
	}
	return c.execute(ctx, SlugGetLeadFormTestLeads, in)
}

// GetMultipleObjectsParams holds input parameters for [Client.GetMultipleObjects] (METAADS_GET_MULTIPLE_OBJECTS).
type GetMultipleObjectsParams struct {
	// Fields: Graph API fields to request for every object.
	Fields string `json:"fields"`
	// ObjectIDs: Distinct Meta Marketing API object IDs to retrieve (up to 50), such as ad accounts, campaigns, ad sets, ads, or ad creatives.
	ObjectIDs []string `json:"object_ids"`
}

// GetMultipleObjects executes METAADS_GET_MULTIPLE_OBJECTS (Get Multiple Meta Objects).
func (c *Client) GetMultipleObjects(ctx context.Context, in GetMultipleObjectsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Fields) == "" {
		return ToolResult{}, nil, errors.New("metaads: fields is required")
	}
	if len(in.ObjectIDs) == 0 {
		return ToolResult{}, nil, errors.New("metaads: object_ids is required")
	}
	return c.execute(ctx, SlugGetMultipleObjects, in)
}

// GetObjectParams holds input parameters for [Client.GetObject] (METAADS_GET_OBJECT).
type GetObjectParams struct {
	// Fields: List of specific fields to retrieve from the object.
	Fields string `json:"fields,omitzero"`
	// ObjectID: The numeric ID of the Facebook Graph API object (e.g., '123456789012345').
	ObjectID string `json:"object_id"`
	// TimeRange: Custom date range for aggregating insights metrics.
	TimeRange json.RawMessage `json:"time_range,omitzero"`
	// DatePreset: Predefined date range options for aggregating insights metrics.
	DatePreset string `json:"date_preset,omitzero"`
	// UpdatedSince: Unix timestamp to retrieve only objects updated since this time.
	UpdatedSince *int64 `json:"updated_since,omitzero"`
}

// GetObject executes METAADS_GET_OBJECT (Get Meta Object).
func (c *Client) GetObject(ctx context.Context, in GetObjectParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ObjectID) == "" {
		return ToolResult{}, nil, errors.New("metaads: object_id is required")
	}
	return c.execute(ctx, SlugGetObject, in)
}

// GetPageAccountsParams holds input parameters for [Client.GetPageAccounts] (METAADS_GET_PAGE_ACCOUNTS).
type GetPageAccountsParams struct {
	// After: Opaque cursor from paging.cursors.after in a previous response.
	After string `json:"after,omitzero"`
	// Limit: Maximum number of managed pages to return in this page of results.
	Limit *int64 `json:"limit,omitzero"`
	// Fields: Comma-separated list of fields to return for each page.
	Fields string `json:"fields,omitzero"`
}

// GetPageAccounts executes METAADS_GET_PAGE_ACCOUNTS (Get Page Accounts).
func (c *Client) GetPageAccounts(ctx context.Context, in GetPageAccountsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugGetPageAccounts, in)
}

// GetPixelDaChecksParams holds input parameters for [Client.GetPixelDaChecks] (METAADS_GET_PIXEL_DA_CHECKS).
type GetPixelDaChecksParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Checks: Dynamic Ads checks to run: pixel_missing_param_in_events, pixel_decline.
	Checks []json.RawMessage `json:"checks,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// AdsPixelID: Numeric ID of the pixel.
	AdsPixelID string `json:"ads_pixel_id"`
	// ConnectionMethod: Connection method of pixel/app event to check.
	ConnectionMethod string `json:"connection_method,omitzero"`
}

// GetPixelDaChecks executes METAADS_GET_PIXEL_DA_CHECKS (Get Pixel Da Checks).
func (c *Client) GetPixelDaChecks(ctx context.Context, in GetPixelDaChecksParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdsPixelID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ads_pixel_id is required")
	}
	return c.execute(ctx, SlugGetPixelDaChecks, in)
}

// GetPixelEventStatsParams holds input parameters for [Client.GetPixelEventStats] (METAADS_GET_PIXEL_EVENT_STATS).
type GetPixelEventStatsParams struct {
	// Agent: Partner-agent identifier used when the events were submitted.
	Agent string `json:"agent,omitzero"`
	// Cursor: Opaque next_cursor from a previous stats page; omit for the first page.
	Cursor string `json:"cursor,omitzero"`
	// EndTime: Exclusive Unix timestamp in seconds; must be after start_time.
	EndTime *int64 `json:"end_time,omitzero"`
	// PixelID: Numeric Pixel ID whose recent event statistics should be read.
	PixelID string `json:"pixel_id"`
	// EventName: Standard or custom event name to filter, such as Purchase.
	EventName string `json:"event_name,omitzero"`
	// StartTime: Inclusive Unix timestamp in seconds.
	StartTime *int64 `json:"start_time,omitzero"`
	// Aggregation: Grouping used for the returned statistics.
	Aggregation string `json:"aggregation,omitzero"`
	// EventSource: Restrict statistics to browser/web or server-side event delivery.
	EventSource string `json:"event_source,omitzero"`
}

// GetPixelEventStats executes METAADS_GET_PIXEL_EVENT_STATS (Get Pixel Event Stats).
func (c *Client) GetPixelEventStats(ctx context.Context, in GetPixelEventStatsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PixelID) == "" {
		return ToolResult{}, nil, errors.New("metaads: pixel_id is required")
	}
	return c.execute(ctx, SlugGetPixelEventStats, in)
}

// GetPixelOfflineEventUploadsParams holds input parameters for [Client.GetPixelOfflineEventUploads] (METAADS_GET_PIXEL_OFFLINE_EVENT_UPLOADS).
type GetPixelOfflineEventUploadsParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Order: Upload result sort direction: ASCENDING or DESCENDING.
	Order string `json:"order,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// SortBy: Upload field to sort on; choose one of the listed values.
	SortBy string `json:"sort_by,omitzero"`
	// EndTime: Optional end-time filter, accepted as a string or integer.
	EndTime string `json:"end_time,omitzero"`
	// StartTime: Optional start-time filter, accepted as a string or integer.
	StartTime string `json:"start_time,omitzero"`
	// UploadTag: Optional upload tag string; usually omit unless filtering by a known upload tag.
	UploadTag string `json:"upload_tag,omitzero"`
	// AdsPixelID: Numeric ID of the pixel.
	AdsPixelID string `json:"ads_pixel_id"`
}

// GetPixelOfflineEventUploads executes METAADS_GET_PIXEL_OFFLINE_EVENT_UPLOADS (Get Pixel Offline Event Uploads).
func (c *Client) GetPixelOfflineEventUploads(ctx context.Context, in GetPixelOfflineEventUploadsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdsPixelID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ads_pixel_id is required")
	}
	return c.execute(ctx, SlugGetPixelOfflineEventUploads, in)
}

// GetPixelOpenbridgeConfigurationsParams holds input parameters for [Client.GetPixelOpenbridgeConfigurations] (METAADS_GET_PIXEL_OPENBRIDGE_CONFIGURATIONS).
type GetPixelOpenbridgeConfigurationsParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// AdsPixelID: Numeric ID of the pixel.
	AdsPixelID string `json:"ads_pixel_id"`
}

// GetPixelOpenbridgeConfigurations executes METAADS_GET_PIXEL_OPENBRIDGE_CONFIGURATIONS (Get Pixel Openbridge Configurations).
func (c *Client) GetPixelOpenbridgeConfigurations(ctx context.Context, in GetPixelOpenbridgeConfigurationsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdsPixelID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ads_pixel_id is required")
	}
	return c.execute(ctx, SlugGetPixelOpenbridgeConfigurations, in)
}

// GetUserParams holds input parameters for [Client.GetUser] (METAADS_GET_USER).
type GetUserParams struct {
	// Fields: Comma-separated list of fields to retrieve about the authenticated user.
	Fields string `json:"fields,omitzero"`
}

// GetUser executes METAADS_GET_USER (Get User).
func (c *Client) GetUser(ctx context.Context, in GetUserParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugGetUser, in)
}

// GetVideoLegacyParams holds input parameters for [Client.GetVideoLegacy] (METAADS_GET_VIDEO).
type GetVideoLegacyParams struct {
	// Fields: Comma-separated list of fields to retrieve from the video object.
	Fields string `json:"fields,omitzero"`
	// VideoID: The ID of the video to retrieve from Meta's Graph API.
	VideoID string `json:"video_id"`
}

// GetVideoLegacy executes METAADS_GET_VIDEO (Get Video).
//
// Deprecated: Marked deprecated in the Composio Meta Ads toolkit documentation. Prefer [Client.GetObject].
func (c *Client) GetVideoLegacy(ctx context.Context, in GetVideoLegacyParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.VideoID) == "" {
		return ToolResult{}, nil, errors.New("metaads: video_id is required")
	}
	return c.execute(ctx, SlugGetVideoLegacy, in)
}

// ListActivitiesParams holds input parameters for [Client.ListActivities] (METAADS_LIST_ACTIVITIES).
type ListActivitiesParams struct {
	// After: Opaque after cursor from the previous response's paging.cursors.after value.
	After string `json:"after,omitzero"`
	// Limit: Maximum number of activities to return in this page.
	Limit *int64 `json:"limit,omitzero"`
	// Since: Optional lower datetime bound accepted by Meta for activity event times.
	Since string `json:"since,omitzero"`
	// Until: Optional upper datetime bound accepted by Meta for activity event times.
	Until string `json:"until,omitzero"`
	// Fields: Activity fields to return.
	Fields string `json:"fields,omitzero"`
	// ObjectID: ID of the object whose activity history to list.
	ObjectID string `json:"object_id"`
}

// ListActivities executes METAADS_LIST_ACTIVITIES (List Activities).
func (c *Client) ListActivities(ctx context.Context, in ListActivitiesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ObjectID) == "" {
		return ToolResult{}, nil, errors.New("metaads: object_id is required")
	}
	return c.execute(ctx, SlugListActivities, in)
}

// ListAdAccountAdPlacePageSetsParams holds input parameters for [Client.ListAdAccountAdPlacePageSets] (METAADS_LIST_AD_ACCOUNT_AD_PLACE_PAGE_SETS).
type ListAdAccountAdPlacePageSetsParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
}

// ListAdAccountAdPlacePageSets executes METAADS_LIST_AD_ACCOUNT_AD_PLACE_PAGE_SETS (List Ad Account Ad Place Page Sets).
func (c *Client) ListAdAccountAdPlacePageSets(ctx context.Context, in ListAdAccountAdPlacePageSetsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugListAdAccountAdPlacePageSets, in)
}

// ListAdAccountAdsReportingMMMReportsParams holds input parameters for [Client.ListAdAccountAdsReportingMMMReports] (METAADS_LIST_AD_ACCOUNT_ADS_REPORTING_MMM_REPORTS).
type ListAdAccountAdsReportingMMMReportsParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// Filtering: Array of filters, each {"field": string, "operator": a supported operator such as EQUAL, IN, CONTAIN or GREATER_THAN, "value": string}.
	Filtering []json.RawMessage `json:"filtering,omitzero"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
}

// ListAdAccountAdsReportingMMMReports executes METAADS_LIST_AD_ACCOUNT_ADS_REPORTING_MMM_REPORTS (List Ad Account Ads Reporting Mmm Reports).
func (c *Client) ListAdAccountAdsReportingMMMReports(ctx context.Context, in ListAdAccountAdsReportingMMMReportsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugListAdAccountAdsReportingMMMReports, in)
}

// ListAdAccountAdsReportingMMMSchedulersParams holds input parameters for [Client.ListAdAccountAdsReportingMMMSchedulers] (METAADS_LIST_AD_ACCOUNT_ADS_REPORTING_MMM_SCHEDULERS).
type ListAdAccountAdsReportingMMMSchedulersParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
}

// ListAdAccountAdsReportingMMMSchedulers executes METAADS_LIST_AD_ACCOUNT_ADS_REPORTING_MMM_SCHEDULERS (List Ad Account Ads Reporting Mmm Schedulers).
func (c *Client) ListAdAccountAdsReportingMMMSchedulers(ctx context.Context, in ListAdAccountAdsReportingMMMSchedulersParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugListAdAccountAdsReportingMMMSchedulers, in)
}

// ListAdAccountAdvertisableApplicationsParams holds input parameters for [Client.ListAdAccountAdvertisableApplications] (METAADS_LIST_AD_ACCOUNT_ADVERTISABLE_APPLICATIONS).
type ListAdAccountAdvertisableApplicationsParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// AppID: Optional identifier of an existing Meta app to check for advertising eligibility.
	AppID string `json:"app_id,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// BusinessID: Optional existing business identifier for the app-eligibility query; Meta does not document further filtering rules here; usually omit.
	BusinessID string `json:"business_id,omitzero"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
}

// ListAdAccountAdvertisableApplications executes METAADS_LIST_AD_ACCOUNT_ADVERTISABLE_APPLICATIONS (List Ad Account Advertisable Applications).
func (c *Client) ListAdAccountAdvertisableApplications(ctx context.Context, in ListAdAccountAdvertisableApplicationsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugListAdAccountAdvertisableApplications, in)
}

// ListAdAccountApplicationsParams holds input parameters for [Client.ListAdAccountApplications] (METAADS_LIST_AD_ACCOUNT_APPLICATIONS).
type ListAdAccountApplicationsParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
}

// ListAdAccountApplications executes METAADS_LIST_AD_ACCOUNT_APPLICATIONS (List Ad Account Applications).
func (c *Client) ListAdAccountApplications(ctx context.Context, in ListAdAccountApplicationsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugListAdAccountApplications, in)
}

// ListAdAccountAsyncAdRequestSetsParams holds input parameters for [Client.ListAdAccountAsyncAdRequestSets] (METAADS_LIST_AD_ACCOUNT_ASYNC_AD_REQUEST_SETS).
type ListAdAccountAsyncAdRequestSetsParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// IsCompleted: If true, we only return completed ad request sets.
	IsCompleted *bool `json:"is_completed,omitzero"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
}

// ListAdAccountAsyncAdRequestSets executes METAADS_LIST_AD_ACCOUNT_ASYNC_AD_REQUEST_SETS (List Ad Account Async Ad Request Sets).
func (c *Client) ListAdAccountAsyncAdRequestSets(ctx context.Context, in ListAdAccountAsyncAdRequestSetsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugListAdAccountAsyncAdRequestSets, in)
}

// ListAdAccountAsyncCreativesParams holds input parameters for [Client.ListAdAccountAsyncCreatives] (METAADS_LIST_AD_ACCOUNT_ASYNC_CREATIVES).
type ListAdAccountAsyncCreativesParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// IsCompleted: If true, only return completed creative requests.
	IsCompleted *bool `json:"is_completed,omitzero"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
}

// ListAdAccountAsyncCreatives executes METAADS_LIST_AD_ACCOUNT_ASYNC_CREATIVES (List Ad Account Async Creatives).
func (c *Client) ListAdAccountAsyncCreatives(ctx context.Context, in ListAdAccountAsyncCreativesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugListAdAccountAsyncCreatives, in)
}

// ListAdAccountBroadTargetingCategoriesParams holds input parameters for [Client.ListAdAccountBroadTargetingCategories] (METAADS_LIST_AD_ACCOUNT_BROAD_TARGETING_CATEGORIES).
type ListAdAccountBroadTargetingCategoriesParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
	// CustomCategoriesOnly: If true, we return only custom categories.
	CustomCategoriesOnly *bool `json:"custom_categories_only,omitzero"`
}

// ListAdAccountBroadTargetingCategories executes METAADS_LIST_AD_ACCOUNT_BROAD_TARGETING_CATEGORIES (List Ad Account Broad Targeting Categories).
func (c *Client) ListAdAccountBroadTargetingCategories(ctx context.Context, in ListAdAccountBroadTargetingCategoriesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugListAdAccountBroadTargetingCategories, in)
}

// ListAdAccountCloudPlayablesParams holds input parameters for [Client.ListAdAccountCloudPlayables] (METAADS_LIST_AD_ACCOUNT_CLOUD_PLAYABLES).
type ListAdAccountCloudPlayablesParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
}

// ListAdAccountCloudPlayables executes METAADS_LIST_AD_ACCOUNT_CLOUD_PLAYABLES (List Ad Account Cloud Playables).
func (c *Client) ListAdAccountCloudPlayables(ctx context.Context, in ListAdAccountCloudPlayablesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugListAdAccountCloudPlayables, in)
}

// ListAdAccountConnectedInstagramAccountsParams holds input parameters for [Client.ListAdAccountConnectedInstagramAccounts] (METAADS_LIST_AD_ACCOUNT_CONNECTED_INSTAGRAM_ACCOUNTS).
type ListAdAccountConnectedInstagramAccountsParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
}

// ListAdAccountConnectedInstagramAccounts executes METAADS_LIST_AD_ACCOUNT_CONNECTED_INSTAGRAM_ACCOUNTS (List Ad Account Connected Instagram Accounts).
func (c *Client) ListAdAccountConnectedInstagramAccounts(ctx context.Context, in ListAdAccountConnectedInstagramAccountsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugListAdAccountConnectedInstagramAccounts, in)
}

// ListAdAccountConversionGoalsParams holds input parameters for [Client.ListAdAccountConversionGoals] (METAADS_LIST_AD_ACCOUNT_CONVERSION_GOALS).
type ListAdAccountConversionGoalsParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
}

// ListAdAccountConversionGoals executes METAADS_LIST_AD_ACCOUNT_CONVERSION_GOALS (List Ad Account Conversion Goals).
func (c *Client) ListAdAccountConversionGoals(ctx context.Context, in ListAdAccountConversionGoalsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugListAdAccountConversionGoals, in)
}

// ListAdAccountImpactingAdStudiesParams holds input parameters for [Client.ListAdAccountImpactingAdStudies] (METAADS_LIST_AD_ACCOUNT_IMPACTING_AD_STUDIES).
type ListAdAccountImpactingAdStudiesParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
}

// ListAdAccountImpactingAdStudies executes METAADS_LIST_AD_ACCOUNT_IMPACTING_AD_STUDIES (List Ad Account Impacting Ad Studies).
func (c *Client) ListAdAccountImpactingAdStudies(ctx context.Context, in ListAdAccountImpactingAdStudiesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugListAdAccountImpactingAdStudies, in)
}

// ListAdAccountInstagramAccountsParams holds input parameters for [Client.ListAdAccountInstagramAccounts] (METAADS_LIST_AD_ACCOUNT_INSTAGRAM_ACCOUNTS).
type ListAdAccountInstagramAccountsParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
}

// ListAdAccountInstagramAccounts executes METAADS_LIST_AD_ACCOUNT_INSTAGRAM_ACCOUNTS (List Ad Account Instagram Accounts).
func (c *Client) ListAdAccountInstagramAccounts(ctx context.Context, in ListAdAccountInstagramAccountsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugListAdAccountInstagramAccounts, in)
}

// ListAdAccountLabelsParams holds input parameters for [Client.ListAdAccountLabels] (METAADS_LIST_AD_ACCOUNT_LABELS).
type ListAdAccountLabelsParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
}

// ListAdAccountLabels executes METAADS_LIST_AD_ACCOUNT_LABELS (List Ad Account Labels).
func (c *Client) ListAdAccountLabels(ctx context.Context, in ListAdAccountLabelsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugListAdAccountLabels, in)
}

// ListAdAccountOnBehalfRequestsParams holds input parameters for [Client.ListAdAccountOnBehalfRequests] (METAADS_LIST_AD_ACCOUNT_ON_BEHALF_REQUESTS).
type ListAdAccountOnBehalfRequestsParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// Status: Filter on-behalf requests by one supported request-status value.
	Status string `json:"status,omitzero"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
}

// ListAdAccountOnBehalfRequests executes METAADS_LIST_AD_ACCOUNT_ON_BEHALF_REQUESTS (List Ad Account On Behalf Requests).
func (c *Client) ListAdAccountOnBehalfRequests(ctx context.Context, in ListAdAccountOnBehalfRequestsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugListAdAccountOnBehalfRequests, in)
}

// ListAdAccountPixelsParams holds input parameters for [Client.ListAdAccountPixels] (METAADS_LIST_AD_ACCOUNT_PIXELS).
type ListAdAccountPixelsParams struct {
	// Limit: Maximum Pixels to return in this page (1-100).
	Limit *int64 `json:"limit,omitzero"`
	// Cursor: Opaque next_cursor from a previous call.
	Cursor string `json:"cursor,omitzero"`
	// SortBy: Sort Pixels by name or by their most recent fired event time.
	SortBy string `json:"sort_by,omitzero"`
	// AdAccountID: Numeric ad account ID, with or without the act_ prefix.
	AdAccountID string `json:"ad_account_id"`
}

// ListAdAccountPixels executes METAADS_LIST_AD_ACCOUNT_PIXELS (List Ad Account Pixels).
func (c *Client) ListAdAccountPixels(ctx context.Context, in ListAdAccountPixelsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugListAdAccountPixels, in)
}

// ListAdAccountPlayablesParams holds input parameters for [Client.ListAdAccountPlayables] (METAADS_LIST_AD_ACCOUNT_PLAYABLES).
type ListAdAccountPlayablesParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
}

// ListAdAccountPlayables executes METAADS_LIST_AD_ACCOUNT_PLAYABLES (List Ad Account Playables).
func (c *Client) ListAdAccountPlayables(ctx context.Context, in ListAdAccountPlayablesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugListAdAccountPlayables, in)
}

// ListAdAccountProjectsParams holds input parameters for [Client.ListAdAccountProjects] (METAADS_LIST_AD_ACCOUNT_PROJECTS).
type ListAdAccountProjectsParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// Business: Optional business ID string for the project listing; usually omit.
	Business string `json:"business,omitzero"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
}

// ListAdAccountProjects executes METAADS_LIST_AD_ACCOUNT_PROJECTS (List Ad Account Projects).
func (c *Client) ListAdAccountProjects(ctx context.Context, in ListAdAccountProjectsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugListAdAccountProjects, in)
}

// ListAdAccountPublisherBlockListsParams holds input parameters for [Client.ListAdAccountPublisherBlockLists] (METAADS_LIST_AD_ACCOUNT_PUBLISHER_BLOCK_LISTS).
type ListAdAccountPublisherBlockListsParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
}

// ListAdAccountPublisherBlockLists executes METAADS_LIST_AD_ACCOUNT_PUBLISHER_BLOCK_LISTS (List Ad Account Publisher Block Lists).
func (c *Client) ListAdAccountPublisherBlockLists(ctx context.Context, in ListAdAccountPublisherBlockListsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugListAdAccountPublisherBlockLists, in)
}

// ListAdAccountRecommendationsParams holds input parameters for [Client.ListAdAccountRecommendations] (METAADS_LIST_AD_ACCOUNT_RECOMMENDATIONS).
type ListAdAccountRecommendationsParams struct {
	// Limit: Maximum recommendation records to return in this page.
	Limit *int64 `json:"limit,omitzero"`
	// Cursor: Opaque next_cursor from a previous call.
	Cursor string `json:"cursor,omitzero"`
	// Fields: Recommendation fields to return.
	Fields string `json:"fields,omitzero"`
	// AdAccountID: Numeric ad account ID, with or without the act_ prefix.
	AdAccountID string `json:"ad_account_id"`
	// RecommendationNames: Meta recommendation names to include, such as ACCOUNT_ERROR, AUTOMATIC_PLACEMENTS, or CREATIVE_FATIGUE.
	RecommendationNames []string `json:"recommendation_names,omitzero"`
	// RecommendationStages: Recommendation stages to include: MFR, PCR, or PFR.
	RecommendationStages []json.RawMessage `json:"recommendation_stages,omitzero"`
}

// ListAdAccountRecommendations executes METAADS_LIST_AD_ACCOUNT_RECOMMENDATIONS (List Ad Account Recommendations).
func (c *Client) ListAdAccountRecommendations(ctx context.Context, in ListAdAccountRecommendationsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugListAdAccountRecommendations, in)
}

// ListAdAccountRulesParams holds input parameters for [Client.ListAdAccountRules] (METAADS_LIST_AD_ACCOUNT_RULES).
type ListAdAccountRulesParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
}

// ListAdAccountRules executes METAADS_LIST_AD_ACCOUNT_RULES (List Ad Account Rules).
func (c *Client) ListAdAccountRules(ctx context.Context, in ListAdAccountRulesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugListAdAccountRules, in)
}

// ListAdAccountSavedAudiencesParams holds input parameters for [Client.ListAdAccountSavedAudiences] (METAADS_LIST_AD_ACCOUNT_SAVED_AUDIENCES).
type ListAdAccountSavedAudiencesParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph field projection.
	Fields string `json:"fields,omitzero"`
	// Filtering: Array of filters, each {"field": string, "operator": a supported operator such as EQUAL, IN, CONTAIN or GREATER_THAN, "value": string}.
	Filtering []json.RawMessage `json:"filtering,omitzero"`
	// BusinessID: optional param assist with filters such as recently used.
	BusinessID string `json:"business_id,omitzero"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
}

// ListAdAccountSavedAudiences executes METAADS_LIST_AD_ACCOUNT_SAVED_AUDIENCES (List Ad Account Saved Audiences).
func (c *Client) ListAdAccountSavedAudiences(ctx context.Context, in ListAdAccountSavedAudiencesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugListAdAccountSavedAudiences, in)
}

// ListAdAccountUsersParams holds input parameters for [Client.ListAdAccountUsers] (METAADS_LIST_AD_ACCOUNT_USERS).
type ListAdAccountUsersParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
}

// ListAdAccountUsers executes METAADS_LIST_AD_ACCOUNT_USERS (List Ad Account Users).
func (c *Client) ListAdAccountUsers(ctx context.Context, in ListAdAccountUsersParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugListAdAccountUsers, in)
}

// ListAdAccountVideoUploadsParams holds input parameters for [Client.ListAdAccountVideoUploads] (METAADS_LIST_AD_ACCOUNT_VIDEO_UPLOADS).
type ListAdAccountVideoUploadsParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Since: Optional lower time bound for video upload records; Meta does not document its value format for this operation; usually omit.
	Since string `json:"since,omitzero"`
	// Until: Optional upper time bound for video upload records; Meta does not document its value format for this operation; usually omit.
	Until string `json:"until,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
}

// ListAdAccountVideoUploads executes METAADS_LIST_AD_ACCOUNT_VIDEO_UPLOADS (List Ad Account Video Uploads).
func (c *Client) ListAdAccountVideoUploads(ctx context.Context, in ListAdAccountVideoUploadsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugListAdAccountVideoUploads, in)
}

// ListAdCreativesParams holds input parameters for [Client.ListAdCreatives] (METAADS_LIST_AD_CREATIVES).
type ListAdCreativesParams struct {
	// After: Opaque cursor from paging.cursors.after for the next page.
	After string `json:"after,omitzero"`
	// Limit: Maximum number of ad creatives to return per page (default 25).
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor from paging.cursors.before for the previous page.
	Before string `json:"before,omitzero"`
	// Fields: Comma-separated list of fields to return for each ad creative.
	Fields string `json:"fields,omitzero"`
	// Summary: Comma-separated summary fields to request, such as total_count (the total number of creatives in the ad account).
	Summary string `json:"summary,omitzero"`
	// AdAccountID: The ad account ID to list ad creatives from.
	AdAccountID string `json:"ad_account_id"`
}

// ListAdCreatives executes METAADS_LIST_AD_CREATIVES (List Ad Creatives).
func (c *Client) ListAdCreatives(ctx context.Context, in ListAdCreativesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugListAdCreatives, in)
}

// ListAdImagesParams holds input parameters for [Client.ListAdImages] (METAADS_LIST_AD_IMAGES).
type ListAdImagesParams struct {
	// Limit: Maximum ad images to return in this page.
	Limit *int64 `json:"limit,omitzero"`
	// Cursor: Opaque next_cursor from a previous call.
	Cursor string `json:"cursor,omitzero"`
	// Fields: Image fields to return.
	Fields string `json:"fields,omitzero"`
	// Hashes: Optional image hashes to match exactly in this ad account.
	Hashes []json.RawMessage `json:"hashes,omitzero"`
	// AdAccountID: Numeric ad account ID, with or without the act_ prefix.
	AdAccountID string `json:"ad_account_id"`
}

// ListAdImages executes METAADS_LIST_AD_IMAGES (List Ad Images).
func (c *Client) ListAdImages(ctx context.Context, in ListAdImagesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugListAdImages, in)
}

// ListAdNetworkAnalyticsParams holds input parameters for [Client.ListAdNetworkAnalytics] (METAADS_LIST_AD_NETWORK_ANALYTICS).
type ListAdNetworkAnalyticsParams struct {
	// ID: The Business ID to query ad network analytics for.
	ID string `json:"id"`
	// Limit: Maximum number of results to return per request (default 25, API default 2000).
	Limit *int64 `json:"limit,omitzero"`
	// Metrics: Comma-separated list of metrics to retrieve.
	Metrics string `json:"metrics"`
}

// ListAdNetworkAnalytics executes METAADS_LIST_AD_NETWORK_ANALYTICS (List Ad Network Analytics).
func (c *Client) ListAdNetworkAnalytics(ctx context.Context, in ListAdNetworkAnalyticsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("metaads: id is required")
	}
	if strings.TrimSpace(in.Metrics) == "" {
		return ToolResult{}, nil, errors.New("metaads: metrics is required")
	}
	return c.execute(ctx, SlugListAdNetworkAnalytics, in)
}

// ListAdNetworkAnalyticsResultsParams holds input parameters for [Client.ListAdNetworkAnalyticsResults] (METAADS_LIST_AD_NETWORK_ANALYTICS_RESULTS).
type ListAdNetworkAnalyticsResultsParams struct {
	// Fields: Comma-separated list of fields to retrieve in the response.
	Fields string `json:"fields,omitzero"`
	// QueryID: The query ID returned from a previous adnetworkanalytics request.
	QueryID string `json:"query_id,omitzero"`
	// ObjectID: Business ID, App ID, or Property ID that uses Facebook Audience Network.
	ObjectID string `json:"object_id"`
}

// ListAdNetworkAnalyticsResults executes METAADS_LIST_AD_NETWORK_ANALYTICS_RESULTS (List Ad Network Analytics Results).
func (c *Client) ListAdNetworkAnalyticsResults(ctx context.Context, in ListAdNetworkAnalyticsResultsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ObjectID) == "" {
		return ToolResult{}, nil, errors.New("metaads: object_id is required")
	}
	return c.execute(ctx, SlugListAdNetworkAnalyticsResults, in)
}

// ListAdObjectBudgetSchedulesParams holds input parameters for [Client.ListAdObjectBudgetSchedules] (METAADS_LIST_AD_OBJECT_BUDGET_SCHEDULES).
type ListAdObjectBudgetSchedulesParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields as a CSV string or list; omit to keep Meta's default projection.
	Fields string `json:"fields,omitzero"`
	// ObjectID: Numeric ID of the campaign or ad set whose budget schedules to list.
	ObjectID string `json:"object_id"`
	// TimeStop: Search period stop as a Graph datetime string or Unix timestamp.
	TimeStop string `json:"time_stop,omitzero"`
	// TimeStart: Search period start as a Graph datetime string or Unix timestamp.
	TimeStart string `json:"time_start,omitzero"`
}

// ListAdObjectBudgetSchedules executes METAADS_LIST_AD_OBJECT_BUDGET_SCHEDULES (List Ad Object Budget Schedules).
func (c *Client) ListAdObjectBudgetSchedules(ctx context.Context, in ListAdObjectBudgetSchedulesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ObjectID) == "" {
		return ToolResult{}, nil, errors.New("metaads: object_id is required")
	}
	return c.execute(ctx, SlugListAdObjectBudgetSchedules, in)
}

// ListAdObjectCopiesParams holds input parameters for [Client.ListAdObjectCopies] (METAADS_LIST_AD_OBJECT_COPIES).
type ListAdObjectCopiesParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// ObjectID: Numeric ID of the source ad, campaign, or ad set (adset).
	ObjectID string `json:"object_id"`
	// TimeRange: Time range object {"since":"YYYY-MM-DD","until":"YYYY-MM-DD"} for aggregating insights metrics.
	TimeRange json.RawMessage `json:"time_range,omitzero"`
	// DatePreset: Date preset for copies of any supported resource.
	DatePreset string `json:"date_preset,omitzero"`
	// ObjectType: Source resource type, used locally to validate filters; not sent to Meta.
	ObjectType string `json:"object_type"`
	// IsCompleted: Completion filter for campaign and ad-set copies only; omit for ads.
	IsCompleted *bool `json:"is_completed,omitzero"`
	// UpdatedSince: Filter ads by updated since time.
	UpdatedSince *int64 `json:"updated_since,omitzero"`
	// EffectiveStatus: Effective status filter.
	EffectiveStatus []json.RawMessage `json:"effective_status,omitzero"`
}

// ListAdObjectCopies executes METAADS_LIST_AD_OBJECT_COPIES (List Ad Object Copies).
func (c *Client) ListAdObjectCopies(ctx context.Context, in ListAdObjectCopiesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ObjectID) == "" {
		return ToolResult{}, nil, errors.New("metaads: object_id is required")
	}
	if strings.TrimSpace(in.ObjectType) == "" {
		return ToolResult{}, nil, errors.New("metaads: object_type is required")
	}
	return c.execute(ctx, SlugListAdObjectCopies, in)
}

// ListAdObjectStudiesParams holds input parameters for [Client.ListAdObjectStudies] (METAADS_LIST_AD_OBJECT_STUDIES).
type ListAdObjectStudiesParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// ObjectID: Ad account, campaign, or ad set ID.
	ObjectID string `json:"object_id"`
}

// ListAdObjectStudies executes METAADS_LIST_AD_OBJECT_STUDIES (List Ad Object Studies).
func (c *Client) ListAdObjectStudies(ctx context.Context, in ListAdObjectStudiesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ObjectID) == "" {
		return ToolResult{}, nil, errors.New("metaads: object_id is required")
	}
	return c.execute(ctx, SlugListAdObjectStudies, in)
}

// ListAdRuleHistoryParams holds input parameters for [Client.ListAdRuleHistory] (METAADS_LIST_AD_RULE_HISTORY).
type ListAdRuleHistoryParams struct {
	// Limit: Maximum history entries to return in this page (1-100).
	Limit *int64 `json:"limit,omitzero"`
	// Action: Optional Meta Automated Rule history action to filter by.
	Action string `json:"action,omitzero"`
	// Cursor: Opaque next_cursor from a previous call.
	Cursor string `json:"cursor,omitzero"`
	// Fields: History fields to return.
	Fields string `json:"fields,omitzero"`
	// ObjectID: Optional ID of an affected ad object whose rule history should be returned.
	ObjectID string `json:"object_id,omitzero"`
	// AdRuleID: Numeric ID of the Meta Automated Rule whose history should be listed.
	AdRuleID string `json:"ad_rule_id"`
	// HideNoChanges: Whether to omit history entries where the rule made no change.
	HideNoChanges *bool `json:"hide_no_changes,omitzero"`
}

// ListAdRuleHistory executes METAADS_LIST_AD_RULE_HISTORY (List Ad Rule History).
func (c *Client) ListAdRuleHistory(ctx context.Context, in ListAdRuleHistoryParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdRuleID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_rule_id is required")
	}
	return c.execute(ctx, SlugListAdRuleHistory, in)
}

// ListAdSetsParams holds input parameters for [Client.ListAdSets] (METAADS_READ_ADSETS).
type ListAdSetsParams struct {
	// Limit: Maximum number of adsets to return.
	Limit *int64 `json:"limit,omitzero"`
	// Fields: Fields to return for each ad set.
	Fields string `json:"fields,omitzero"`
	// DatePreset: Predefined date range used to aggregate insights metrics.
	DatePreset string `json:"date_preset,omitzero"`
	// IsCompleted: Filter adsets by completed status.
	IsCompleted *bool `json:"is_completed,omitzero"`
	// AdAccountID: ID of the ad account to fetch adsets from.
	AdAccountID string `json:"ad_account_id"`
	// UpdatedSince: Time since the Adset has been updated (in seconds).
	UpdatedSince *int64 `json:"updated_since,omitzero"`
	// EffectiveStatus: Filter adsets by their effective status.
	EffectiveStatus []string `json:"effective_status,omitzero"`
	// TimeRangeSince: Start date in YYYY-MM-DD format for custom date range.
	TimeRangeSince string `json:"time_range_since,omitzero"`
	// TimeRangeUntil: End date in YYYY-MM-DD format for custom date range.
	TimeRangeUntil string `json:"time_range_until,omitzero"`
}

// ListAdSets executes METAADS_READ_ADSETS (Read Ad Sets).
func (c *Client) ListAdSets(ctx context.Context, in ListAdSetsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugListAdSets, in)
}

// ListAdStudiesParams holds input parameters for [Client.ListAdStudies] (METAADS_LIST_AD_STUDIES).
type ListAdStudiesParams struct {
	// Limit: Maximum ad studies to return in this page.
	Limit *int64 `json:"limit,omitzero"`
	// Cursor: Opaque next_cursor from a previous call.
	Cursor string `json:"cursor,omitzero"`
	// Fields: Ad-study fields to return.
	Fields string `json:"fields,omitzero"`
	// BusinessID: Numeric ID of the Meta business that owns the ad studies.
	BusinessID string `json:"business_id"`
}

// ListAdStudies executes METAADS_LIST_AD_STUDIES (List Ad Studies).
func (c *Client) ListAdStudies(ctx context.Context, in ListAdStudiesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	return c.execute(ctx, SlugListAdStudies, in)
}

// ListAdVideoCollaboratorsParams holds input parameters for [Client.ListAdVideoCollaborators] (METAADS_LIST_AD_VIDEO_COLLABORATORS).
type ListAdVideoCollaboratorsParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// AdVideoID: Numeric ID of the ad video.
	AdVideoID string `json:"ad_video_id"`
}

// ListAdVideoCollaborators executes METAADS_LIST_AD_VIDEO_COLLABORATORS (List Ad Video Collaborators).
func (c *Client) ListAdVideoCollaborators(ctx context.Context, in ListAdVideoCollaboratorsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdVideoID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_video_id is required")
	}
	return c.execute(ctx, SlugListAdVideoCollaborators, in)
}

// ListAdVideosParams holds input parameters for [Client.ListAdVideos] (METAADS_LIST_AD_VIDEOS).
type ListAdVideosParams struct {
	// Limit: Maximum ad videos to return in this page.
	Limit *int64 `json:"limit,omitzero"`
	// Title: Optional video title to use in Meta's video-name filter.
	Title string `json:"title,omitzero"`
	// Cursor: Opaque next_cursor from a previous call.
	Cursor string `json:"cursor,omitzero"`
	// Fields: Video fields to return.
	Fields string `json:"fields,omitzero"`
	// MaxWidth: Optional maximum video width in pixels.
	MaxWidth *int64 `json:"max_width,omitzero"`
	// MinWidth: Optional minimum video width in pixels.
	MinWidth *int64 `json:"min_width,omitzero"`
	// MaxHeight: Optional maximum video height in pixels.
	MaxHeight *int64 `json:"max_height,omitzero"`
	// MaxLength: Optional maximum video duration for the filter.
	MaxLength *int64 `json:"max_length,omitzero"`
	// MinHeight: Optional minimum video height in pixels.
	MinHeight *int64 `json:"min_height,omitzero"`
	// MinLength: Optional minimum video duration for the filter.
	MinLength *int64 `json:"min_length,omitzero"`
	// AdAccountID: Numeric ad account ID, with or without the act_ prefix.
	AdAccountID string `json:"ad_account_id"`
	// MaxAspectRatio: Optional maximum video width-to-height ratio.
	MaxAspectRatio *float64 `json:"max_aspect_ratio,omitzero"`
	// MinAspectRatio: Optional minimum video width-to-height ratio.
	MinAspectRatio *float64 `json:"min_aspect_ratio,omitzero"`
	// IncludeTotalCount: Set true to ask Meta for the total matching video count.
	IncludeTotalCount *bool `json:"include_total_count,omitzero"`
}

// ListAdVideos executes METAADS_LIST_AD_VIDEOS (List Ad Videos).
func (c *Client) ListAdVideos(ctx context.Context, in ListAdVideosParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugListAdVideos, in)
}

// ListAdsParams holds input parameters for [Client.ListAds] (METAADS_LIST_ADS).
type ListAdsParams struct {
	// Limit: Maximum number of ads to return per page (default 25, max 100).
	Limit *int64 `json:"limit,omitzero"`
	// Fields: Comma-separated list of fields to return.
	Fields string `json:"fields,omitzero"`
	// AdAccountID: The ad account ID (with or without 'act_' prefix, e.g., 'act_123456789' or '123456789').
	AdAccountID string `json:"ad_account_id"`
}

// ListAds executes METAADS_LIST_ADS (List Ads).
func (c *Client) ListAds(ctx context.Context, in ListAdsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugListAds, in)
}

// ListAgenciesParams holds input parameters for [Client.ListAgencies] (METAADS_LIST_AGENCIES).
type ListAgenciesParams struct {
	// ID: The ID of the Business or Ad Account to fetch agencies from.
	ID string `json:"id"`
	// Limit: Maximum number of agencies to return (default 25).
	Limit *int64 `json:"limit,omitzero"`
	// Fields: Comma-separated list of fields to retrieve for each agency.
	Fields string `json:"fields,omitzero"`
}

// ListAgencies executes METAADS_LIST_AGENCIES (List Agencies).
func (c *Client) ListAgencies(ctx context.Context, in ListAgenciesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("metaads: id is required")
	}
	return c.execute(ctx, SlugListAgencies, in)
}

// ListAssignedPagesParams holds input parameters for [Client.ListAssignedPages] (METAADS_LIST_ASSIGNED_PAGES).
type ListAssignedPagesParams struct {
	// BusinessUserID: The ID of the business user.
	BusinessUserID string `json:"business_user_id"`
}

// ListAssignedPages executes METAADS_LIST_ASSIGNED_PAGES (List Assigned Pages).
func (c *Client) ListAssignedPages(ctx context.Context, in ListAssignedPagesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessUserID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_user_id is required")
	}
	return c.execute(ctx, SlugListAssignedPages, in)
}

// ListAssignedUsersParams holds input parameters for [Client.ListAssignedUsers] (METAADS_LIST_ASSIGNED_USERS).
type ListAssignedUsersParams struct {
	// ID: The ID of the Page or Ad Account to list assigned users for.
	ID string `json:"id"`
	// After: Cursor for forward pagination.
	After string `json:"after,omitzero"`
	// Limit: Maximum number of results to return per page.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Cursor for backward pagination.
	Before string `json:"before,omitzero"`
	// Fields: Comma-separated list of fields to retrieve for each assigned user.
	Fields string `json:"fields,omitzero"`
	// Business: Business ID to filter assigned users by business context.
	Business string `json:"business"`
}

// ListAssignedUsers executes METAADS_LIST_ASSIGNED_USERS (List Assigned Users).
func (c *Client) ListAssignedUsers(ctx context.Context, in ListAssignedUsersParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("metaads: id is required")
	}
	if strings.TrimSpace(in.Business) == "" {
		return ToolResult{}, nil, errors.New("metaads: business is required")
	}
	return c.execute(ctx, SlugListAssignedUsers, in)
}

// ListBusinessAdAccountsParams holds input parameters for [Client.ListBusinessAdAccounts] (METAADS_LIST_BUSINESS_AD_ACCOUNTS).
type ListBusinessAdAccountsParams struct {
	// Limit: Maximum number of ad accounts to return (default 25).
	Limit *int64 `json:"limit,omitzero"`
	// Fields: Comma-separated list of fields to retrieve.
	Fields string `json:"fields,omitzero"`
	// BusinessID: The ID of the business to retrieve owned ad accounts for.
	BusinessID string `json:"business_id"`
}

// ListBusinessAdAccounts executes METAADS_LIST_BUSINESS_AD_ACCOUNTS (List Business Ad Accounts).
func (c *Client) ListBusinessAdAccounts(ctx context.Context, in ListBusinessAdAccountsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	return c.execute(ctx, SlugListBusinessAdAccounts, in)
}

// ListBusinessAssetGroupsParams holds input parameters for [Client.ListBusinessAssetGroups] (METAADS_LIST_BUSINESS_ASSET_GROUPS).
type ListBusinessAssetGroupsParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
}

// ListBusinessAssetGroups executes METAADS_LIST_BUSINESS_ASSET_GROUPS (List Business Asset Groups).
func (c *Client) ListBusinessAssetGroups(ctx context.Context, in ListBusinessAssetGroupsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	return c.execute(ctx, SlugListBusinessAssetGroups, in)
}

// ListBusinessClientPixelsParams holds input parameters for [Client.ListBusinessClientPixels] (METAADS_LIST_BUSINESS_CLIENT_PIXELS).
type ListBusinessClientPixelsParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
}

// ListBusinessClientPixels executes METAADS_LIST_BUSINESS_CLIENT_PIXELS (List Business Client Pixels).
func (c *Client) ListBusinessClientPixels(ctx context.Context, in ListBusinessClientPixelsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	return c.execute(ctx, SlugListBusinessClientPixels, in)
}

// ListBusinessClientProductCatalogsParams holds input parameters for [Client.ListBusinessClientProductCatalogs] (METAADS_LIST_BUSINESS_CLIENT_PRODUCT_CATALOGS).
type ListBusinessClientProductCatalogsParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
}

// ListBusinessClientProductCatalogs executes METAADS_LIST_BUSINESS_CLIENT_PRODUCT_CATALOGS (List Business Client Product Catalogs).
func (c *Client) ListBusinessClientProductCatalogs(ctx context.Context, in ListBusinessClientProductCatalogsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	return c.execute(ctx, SlugListBusinessClientProductCatalogs, in)
}

// ListBusinessClientWhatsAppBusinessAccountsParams holds input parameters for [Client.ListBusinessClientWhatsAppBusinessAccounts] (METAADS_LIST_BUSINESS_CLIENT_WHATSAPP_BUSINESS_ACCOUNTS).
type ListBusinessClientWhatsAppBusinessAccountsParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return, as a list or comma-separated string; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
}

// ListBusinessClientWhatsAppBusinessAccounts executes METAADS_LIST_BUSINESS_CLIENT_WHATSAPP_BUSINESS_ACCOUNTS (List Business Client Whatsapp Business Accounts).
func (c *Client) ListBusinessClientWhatsAppBusinessAccounts(ctx context.Context, in ListBusinessClientWhatsAppBusinessAccountsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	return c.execute(ctx, SlugListBusinessClientWhatsAppBusinessAccounts, in)
}

// ListBusinessEventSourceGroupsParams holds input parameters for [Client.ListBusinessEventSourceGroups] (METAADS_LIST_BUSINESS_EVENT_SOURCE_GROUPS).
type ListBusinessEventSourceGroupsParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
}

// ListBusinessEventSourceGroups executes METAADS_LIST_BUSINESS_EVENT_SOURCE_GROUPS (List Business Event Source Groups).
func (c *Client) ListBusinessEventSourceGroups(ctx context.Context, in ListBusinessEventSourceGroupsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	return c.execute(ctx, SlugListBusinessEventSourceGroups, in)
}

// ListBusinessInstagramAccountsParams holds input parameters for [Client.ListBusinessInstagramAccounts] (METAADS_LIST_BUSINESS_INSTAGRAM_ACCOUNTS).
type ListBusinessInstagramAccountsParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
}

// ListBusinessInstagramAccounts executes METAADS_LIST_BUSINESS_INSTAGRAM_ACCOUNTS (List Business Instagram Accounts).
func (c *Client) ListBusinessInstagramAccounts(ctx context.Context, in ListBusinessInstagramAccountsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	return c.execute(ctx, SlugListBusinessInstagramAccounts, in)
}

// ListBusinessInstagramBusinessAccountsParams holds input parameters for [Client.ListBusinessInstagramBusinessAccounts] (METAADS_LIST_BUSINESS_INSTAGRAM_BUSINESS_ACCOUNTS).
type ListBusinessInstagramBusinessAccountsParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
}

// ListBusinessInstagramBusinessAccounts executes METAADS_LIST_BUSINESS_INSTAGRAM_BUSINESS_ACCOUNTS (List Business Instagram Business Accounts).
func (c *Client) ListBusinessInstagramBusinessAccounts(ctx context.Context, in ListBusinessInstagramBusinessAccountsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	return c.execute(ctx, SlugListBusinessInstagramBusinessAccounts, in)
}

// ListBusinessInvoicesParams holds input parameters for [Client.ListBusinessInvoices] (METAADS_LIST_BUSINESS_INVOICES).
type ListBusinessInvoicesParams struct {
	// ID: ID of the business to retrieve invoices for.
	ID string `json:"id"`
	// Type: Type of invoice from OmegaCustomerTrx.Type enum.
	Type string `json:"type,omitzero"`
	// After: Cursor for forward pagination.
	After string `json:"after,omitzero"`
	// Limit: Maximum number of results to return per page.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Cursor for backward pagination.
	Before string `json:"before,omitzero"`
	// RootID: Root ID for filtering invoices.
	RootID string `json:"root_id,omitzero"`
	// EndDate: End date for filtering invoices (YYYY-MM-DD format).
	EndDate string `json:"end_date,omitzero"`
	// InvoiceID: Specific invoice ID to retrieve.
	InvoiceID string `json:"invoice_id,omitzero"`
	// StartDate: Start date for filtering invoices (YYYY-MM-DD format).
	StartDate string `json:"start_date,omitzero"`
	// IssueEndDate: Issue end date for filtering invoices (YYYY-MM-DD format).
	IssueEndDate string `json:"issue_end_date,omitzero"`
	// IssueStartDate: Issue start date for filtering invoices (YYYY-MM-DD format).
	IssueStartDate string `json:"issue_start_date,omitzero"`
}

// ListBusinessInvoices executes METAADS_LIST_BUSINESS_INVOICES (List Business Invoices).
func (c *Client) ListBusinessInvoices(ctx context.Context, in ListBusinessInvoicesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("metaads: id is required")
	}
	return c.execute(ctx, SlugListBusinessInvoices, in)
}

// ListBusinessOwnedInstagramAccountsParams holds input parameters for [Client.ListBusinessOwnedInstagramAccounts] (METAADS_LIST_BUSINESS_OWNED_INSTAGRAM_ACCOUNTS).
type ListBusinessOwnedInstagramAccountsParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return, as a list or comma-separated string; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
}

// ListBusinessOwnedInstagramAccounts executes METAADS_LIST_BUSINESS_OWNED_INSTAGRAM_ACCOUNTS (List Business Owned Instagram Accounts).
func (c *Client) ListBusinessOwnedInstagramAccounts(ctx context.Context, in ListBusinessOwnedInstagramAccountsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	return c.execute(ctx, SlugListBusinessOwnedInstagramAccounts, in)
}

// ListBusinessOwnedPixelsParams holds input parameters for [Client.ListBusinessOwnedPixels] (METAADS_LIST_BUSINESS_OWNED_PIXELS).
type ListBusinessOwnedPixelsParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return, as a list or comma-separated string; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
}

// ListBusinessOwnedPixels executes METAADS_LIST_BUSINESS_OWNED_PIXELS (List Business Owned Pixels).
func (c *Client) ListBusinessOwnedPixels(ctx context.Context, in ListBusinessOwnedPixelsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	return c.execute(ctx, SlugListBusinessOwnedPixels, in)
}

// ListBusinessOwnedWhatsAppBusinessAccountsParams holds input parameters for [Client.ListBusinessOwnedWhatsAppBusinessAccounts] (METAADS_LIST_BUSINESS_OWNED_WHATSAPP_BUSINESS_ACCOUNTS).
type ListBusinessOwnedWhatsAppBusinessAccountsParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return, as a list or comma-separated string; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
}

// ListBusinessOwnedWhatsAppBusinessAccounts executes METAADS_LIST_BUSINESS_OWNED_WHATSAPP_BUSINESS_ACCOUNTS (List Business Owned Whatsapp Business Accounts).
func (c *Client) ListBusinessOwnedWhatsAppBusinessAccounts(ctx context.Context, in ListBusinessOwnedWhatsAppBusinessAccountsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	return c.execute(ctx, SlugListBusinessOwnedWhatsAppBusinessAccounts, in)
}

// ListBusinessPixelsParams holds input parameters for [Client.ListBusinessPixels] (METAADS_LIST_BUSINESS_PIXELS).
type ListBusinessPixelsParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// SortBy: Optional Pixel ordering: NAME for name order or LAST_FIRED_TIME for last event activity.
	SortBy string `json:"sort_by,omitzero"`
	// IDFilter: Retrieve a list of matching pixels based on the pixel ID.
	IDFilter string `json:"id_filter,omitzero"`
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
	// NameFilter: Retrieve a list of matching pixels based on the pixel name.
	NameFilter string `json:"name_filter,omitzero"`
}

// ListBusinessPixels executes METAADS_LIST_BUSINESS_PIXELS (List Business Pixels).
func (c *Client) ListBusinessPixels(ctx context.Context, in ListBusinessPixelsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	return c.execute(ctx, SlugListBusinessPixels, in)
}

// ListBusinessUsersParams holds input parameters for [Client.ListBusinessUsers] (METAADS_LIST_BUSINESS_USERS).
type ListBusinessUsersParams struct {
	// After: Opaque cursor from a previous response's paging.cursors.after value.
	After string `json:"after,omitzero"`
	// Limit: Maximum number of business users to return in this page.
	Limit *int64 `json:"limit,omitzero"`
	// Fields: Comma-separated BusinessUser fields to return.
	Fields string `json:"fields,omitzero"`
	// BusinessID: Business Manager ID whose active human users should be listed.
	BusinessID string `json:"business_id"`
}

// ListBusinessUsers executes METAADS_LIST_BUSINESS_USERS (List Business Users).
func (c *Client) ListBusinessUsers(ctx context.Context, in ListBusinessUsersParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	return c.execute(ctx, SlugListBusinessUsers, in)
}

// ListBusinessWhatsAppCertificationsParams holds input parameters for [Client.ListBusinessWhatsAppCertifications] (METAADS_LIST_BUSINESS_WHATSAPP_CERTIFICATIONS).
type ListBusinessWhatsAppCertificationsParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return, as a list or comma-separated string; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
	// EndBusinessID: Numeric ID of the end client business whose WhatsApp certification submissions to retrieve.
	EndBusinessID string `json:"end_business_id,omitzero"`
}

// ListBusinessWhatsAppCertifications executes METAADS_LIST_BUSINESS_WHATSAPP_CERTIFICATIONS (List Business Whatsapp Certifications).
func (c *Client) ListBusinessWhatsAppCertifications(ctx context.Context, in ListBusinessWhatsAppCertificationsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	return c.execute(ctx, SlugListBusinessWhatsAppCertifications, in)
}

// ListBusinessesParams holds input parameters for [Client.ListBusinesses] (METAADS_LIST_BUSINESSES).
type ListBusinessesParams struct {
	// After: Pagination cursor.
	After string `json:"after,omitzero"`
	// Limit: Maximum number of businesses to return per page (default 25).
	Limit *int64 `json:"limit,omitzero"`
	// Fields: Comma-separated list of fields to retrieve for each business.
	Fields string `json:"fields,omitzero"`
}

// ListBusinesses executes METAADS_LIST_BUSINESSES (List Businesses).
func (c *Client) ListBusinesses(ctx context.Context, in ListBusinessesParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListBusinesses, in)
}

// ListCampaignsParams holds input parameters for [Client.ListCampaigns] (METAADS_LIST_CAMPAIGNS).
type ListCampaignsParams struct {
	// After: Opaque cursor from paging.cursors.after in a previous response.
	After string `json:"after,omitzero"`
	// Limit: Maximum number of campaigns to return on this page.
	Limit *int64 `json:"limit,omitzero"`
	// Fields: Campaign fields to return.
	Fields string `json:"fields,omitzero"`
	// AdAccountID: Ad account ID, with or without the 'act_' prefix.
	AdAccountID string `json:"ad_account_id"`
	// EffectiveStatus: Return campaigns matching any supplied effective status.
	EffectiveStatus []string `json:"effective_status,omitzero"`
}

// ListCampaigns executes METAADS_LIST_CAMPAIGNS (List Campaigns).
func (c *Client) ListCampaigns(ctx context.Context, in ListCampaignsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugListCampaigns, in)
}

// ListCatalogProductFeedsParams holds input parameters for [Client.ListCatalogProductFeeds] (METAADS_LIST_CATALOG_PRODUCT_FEEDS).
type ListCatalogProductFeedsParams struct {
	// Limit: Maximum product feeds to return in this page (1-100).
	Limit *int64 `json:"limit,omitzero"`
	// Cursor: Opaque next_cursor from a previous call.
	Cursor string `json:"cursor,omitzero"`
	// Fields: Product-feed fields to return.
	Fields string `json:"fields,omitzero"`
	// CatalogID: Numeric ID of the Meta product catalog whose product feeds to list.
	CatalogID string `json:"catalog_id"`
}

// ListCatalogProductFeeds executes METAADS_LIST_CATALOG_PRODUCT_FEEDS (List Catalog Product Feeds).
func (c *Client) ListCatalogProductFeeds(ctx context.Context, in ListCatalogProductFeedsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.CatalogID) == "" {
		return ToolResult{}, nil, errors.New("metaads: catalog_id is required")
	}
	return c.execute(ctx, SlugListCatalogProductFeeds, in)
}

// ListCatalogProductSetsParams holds input parameters for [Client.ListCatalogProductSets] (METAADS_LIST_CATALOG_PRODUCT_SETS).
type ListCatalogProductSetsParams struct {
	// Limit: Maximum product sets to return in this page (1-100).
	Limit *int64 `json:"limit,omitzero"`
	// Cursor: Opaque next_cursor from a previous call.
	Cursor string `json:"cursor,omitzero"`
	// Fields: Product-set fields to return.
	Fields string `json:"fields,omitzero"`
	// ParentID: Return direct children of this numeric product-set ID.
	ParentID string `json:"parent_id,omitzero"`
	// CatalogID: Numeric ID of the Meta product catalog whose product sets to list.
	CatalogID string `json:"catalog_id"`
	// AncestorID: Return descendants of this numeric product-set ID.
	AncestorID string `json:"ancestor_id,omitzero"`
	// RetailerID: Filter product sets by their retailer identifier.
	RetailerID string `json:"retailer_id,omitzero"`
	// HasChildren: Filter by whether product sets have child sets.
	HasChildren *bool `json:"has_children,omitzero"`
}

// ListCatalogProductSets executes METAADS_LIST_CATALOG_PRODUCT_SETS (List Catalog Product Sets).
func (c *Client) ListCatalogProductSets(ctx context.Context, in ListCatalogProductSetsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.CatalogID) == "" {
		return ToolResult{}, nil, errors.New("metaads: catalog_id is required")
	}
	return c.execute(ctx, SlugListCatalogProductSets, in)
}

// ListCatalogProductsParams holds input parameters for [Client.ListCatalogProducts] (METAADS_LIST_CATALOG_PRODUCTS).
type ListCatalogProductsParams struct {
	// Limit: Maximum products to return in this page (1-500).
	Limit *int64 `json:"limit,omitzero"`
	// Cursor: Opaque next_cursor from a previous call.
	Cursor string `json:"cursor,omitzero"`
	// Fields: Product fields to return.
	Fields string `json:"fields,omitzero"`
	// Filter: Meta Product Catalog filter object, encoded as JSON on the wire.
	Filter json.RawMessage `json:"filter,omitzero"`
	// Summary: Whether Meta should include collection summary metadata.
	Summary *bool `json:"summary,omitzero"`
	// CatalogID: Numeric Meta product catalog ID.
	CatalogID string `json:"catalog_id"`
	// ErrorType: Provider-defined catalog error code used to filter products.
	ErrorType string `json:"error_type,omitzero"`
	// ErrorPriority: Return products associated with catalog errors of this priority.
	ErrorPriority string `json:"error_priority,omitzero"`
	// BulkPagination: Whether Meta should use bulk pagination for the product collection.
	BulkPagination *bool `json:"bulk_pagination,omitzero"`
	// ReturnOnlyApprovedProducts: Whether to return only products approved by Meta.
	ReturnOnlyApprovedProducts *bool `json:"return_only_approved_products,omitzero"`
}

// ListCatalogProducts executes METAADS_LIST_CATALOG_PRODUCTS (List Catalog Products).
func (c *Client) ListCatalogProducts(ctx context.Context, in ListCatalogProductsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.CatalogID) == "" {
		return ToolResult{}, nil, errors.New("metaads: catalog_id is required")
	}
	return c.execute(ctx, SlugListCatalogProducts, in)
}

// ListClientAdAccountsParams holds input parameters for [Client.ListClientAdAccounts] (METAADS_LIST_CLIENT_AD_ACCOUNTS).
type ListClientAdAccountsParams struct {
	// Limit: Maximum number of ad accounts to return (default 25).
	Limit *int64 `json:"limit,omitzero"`
	// Fields: Comma-separated list of fields to retrieve.
	Fields string `json:"fields,omitzero"`
	// BusinessID: The business ID to fetch client ad accounts from.
	BusinessID string `json:"business_id"`
}

// ListClientAdAccounts executes METAADS_LIST_CLIENT_AD_ACCOUNTS (List Client Ad Accounts).
func (c *Client) ListClientAdAccounts(ctx context.Context, in ListClientAdAccountsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	return c.execute(ctx, SlugListClientAdAccounts, in)
}

// ListClientAppsParams holds input parameters for [Client.ListClientApps] (METAADS_LIST_CLIENT_APPS).
type ListClientAppsParams struct {
	// After: Cursor for forward pagination.
	After string `json:"after,omitzero"`
	// Limit: Maximum number of results to return per page.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Cursor for backward pagination.
	Before string `json:"before,omitzero"`
	// BusinessID: The ID of the Business object.
	BusinessID string `json:"business_id"`
}

// ListClientApps executes METAADS_LIST_CLIENT_APPS (List Client Apps).
func (c *Client) ListClientApps(ctx context.Context, in ListClientAppsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	return c.execute(ctx, SlugListClientApps, in)
}

// ListClientInstagramAssetsParams holds input parameters for [Client.ListClientInstagramAssets] (METAADS_LIST_CLIENT_INSTAGRAM_ASSETS).
type ListClientInstagramAssetsParams struct {
	// After: Cursor for pagination.
	After string `json:"after,omitzero"`
	// Limit: Maximum number of Instagram assets to return per page (default 25).
	Limit *int64 `json:"limit,omitzero"`
	// Fields: Comma-separated list of fields to retrieve for each Instagram asset.
	Fields string `json:"fields,omitzero"`
	// BusinessID: The business ID whose client Instagram assets to retrieve.
	BusinessID string `json:"business_id"`
}

// ListClientInstagramAssets executes METAADS_LIST_CLIENT_INSTAGRAM_ASSETS (List Client Instagram Assets).
func (c *Client) ListClientInstagramAssets(ctx context.Context, in ListClientInstagramAssetsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	return c.execute(ctx, SlugListClientInstagramAssets, in)
}

// ListClientOffsiteSignalContainersParams holds input parameters for [Client.ListClientOffsiteSignalContainers] (METAADS_LIST_CLIENT_OFFSITE_SIGNAL_CONTAINERS).
type ListClientOffsiteSignalContainersParams struct {
	// ID: Business ID - The ID of the business to query for client offsite signal container business objects.
	ID string `json:"id"`
	// Limit: Maximum number of client offsite signal container business objects to return (default 25).
	Limit *int64 `json:"limit,omitzero"`
	// Fields: Comma-separated list of fields to retrieve from the client offsite signal container business objects.
	Fields string `json:"fields,omitzero"`
}

// ListClientOffsiteSignalContainers executes METAADS_LIST_CLIENT_OFFSITE_SIGNAL_CONTAINERS (List Client Offsite Signal Container Business Objects).
func (c *Client) ListClientOffsiteSignalContainers(ctx context.Context, in ListClientOffsiteSignalContainersParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("metaads: id is required")
	}
	return c.execute(ctx, SlugListClientOffsiteSignalContainers, in)
}

// ListClientPagesParams holds input parameters for [Client.ListClientPages] (METAADS_LIST_CLIENT_PAGES).
type ListClientPagesParams struct {
	// ID: The ID of the business to retrieve client pages for.
	ID string `json:"id"`
	// Limit: Maximum number of client pages to return per request.
	Limit *int64 `json:"limit,omitzero"`
	// Fields: List of fields to retrieve for each client page.
	Fields string `json:"fields,omitzero"`
}

// ListClientPages executes METAADS_LIST_CLIENT_PAGES (List Client Pages).
func (c *Client) ListClientPages(ctx context.Context, in ListClientPagesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("metaads: id is required")
	}
	return c.execute(ctx, SlugListClientPages, in)
}

// ListClientsParams holds input parameters for [Client.ListClients] (METAADS_LIST_CLIENTS).
type ListClientsParams struct {
	// ID: Business Manager ID to fetch client businesses from.
	ID string `json:"id"`
	// Limit: Maximum number of client businesses to return (default 25).
	Limit *int64 `json:"limit,omitzero"`
	// Fields: Comma-separated list of fields to retrieve for each client business.
	Fields string `json:"fields,omitzero"`
}

// ListClients executes METAADS_LIST_CLIENTS (List Clients).
func (c *Client) ListClients(ctx context.Context, in ListClientsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("metaads: id is required")
	}
	return c.execute(ctx, SlugListClients, in)
}

// ListCollaborativeAdsCollaborationRequestsParams holds input parameters for [Client.ListCollaborativeAdsCollaborationRequests] (METAADS_LIST_COLLABORATIVE_ADS_COLLABORATION_REQUESTS).
type ListCollaborativeAdsCollaborationRequestsParams struct {
	// ID: The Business ID to retrieve collaborative ads collaboration requests for.
	ID string `json:"id"`
	// Limit: Maximum number of collaboration requests to return per page (default 25).
	Limit *int64 `json:"limit,omitzero"`
	// Fields: Comma-separated list of fields to retrieve for each collaboration request.
	Fields string `json:"fields,omitzero"`
}

// ListCollaborativeAdsCollaborationRequests executes METAADS_LIST_COLLABORATIVE_ADS_COLLABORATION_REQUESTS (List Collaborative Ads Collaboration Requests).
func (c *Client) ListCollaborativeAdsCollaborationRequests(ctx context.Context, in ListCollaborativeAdsCollaborationRequestsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("metaads: id is required")
	}
	return c.execute(ctx, SlugListCollaborativeAdsCollaborationRequests, in)
}

// ListCollaborativeAdsSuggestedPartnersParams holds input parameters for [Client.ListCollaborativeAdsSuggestedPartners] (METAADS_LIST_COLLABORATIVE_ADS_SUGGESTED_PARTNERS).
type ListCollaborativeAdsSuggestedPartnersParams struct {
	// Limit: Maximum number of suggested partners to return (default 25).
	Limit *int64 `json:"limit,omitzero"`
	// Fields: Comma-separated list of fields to retrieve for each suggested partner.
	Fields string `json:"fields,omitzero"`
	// BusinessID: Business ID to retrieve collaborative ads suggested partners for.
	BusinessID string `json:"business_id"`
}

// ListCollaborativeAdsSuggestedPartners executes METAADS_LIST_COLLABORATIVE_ADS_SUGGESTED_PARTNERS (List Collaborative Ads Suggested Partners).
func (c *Client) ListCollaborativeAdsSuggestedPartners(ctx context.Context, in ListCollaborativeAdsSuggestedPartnersParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	return c.execute(ctx, SlugListCollaborativeAdsSuggestedPartners, in)
}

// ListCommentsParams holds input parameters for [Client.ListComments] (METAADS_LIST_COMMENTS).
type ListCommentsParams struct {
	// Limit: Maximum comments to return in this page (1-100).
	Limit *int64 `json:"limit,omitzero"`
	// Order: Order in which Meta returns comments.
	Order string `json:"order,omitzero"`
	// Cursor: Opaque next_cursor from a previous call.
	Cursor string `json:"cursor,omitzero"`
	// Fields: Comment fields to return.
	Fields string `json:"fields,omitzero"`
	// Filter: Comment level filter.
	Filter string `json:"filter,omitzero"`
	// ObjectID: Graph ID of a Page-owned post, photo, video, comment, or comment reply whose comments edge is readable.
	ObjectID string `json:"object_id"`
}

// ListComments executes METAADS_LIST_COMMENTS (List Comments).
func (c *Client) ListComments(ctx context.Context, in ListCommentsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ObjectID) == "" {
		return ToolResult{}, nil, errors.New("metaads: object_id is required")
	}
	return c.execute(ctx, SlugListComments, in)
}

// ListCustomAudienceAdAccountsParams holds input parameters for [Client.ListCustomAudienceAdAccounts] (METAADS_LIST_CUSTOM_AUDIENCE_AD_ACCOUNTS).
type ListCustomAudienceAdAccountsParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// Permissions: Optional permission filter for the shared ad account IDs.
	Permissions string `json:"permissions,omitzero"`
	// CustomAudienceID: Numeric ID of the custom audience.
	CustomAudienceID string `json:"custom_audience_id"`
}

// ListCustomAudienceAdAccounts executes METAADS_LIST_CUSTOM_AUDIENCE_AD_ACCOUNTS (List Custom Audience Ad Accounts).
func (c *Client) ListCustomAudienceAdAccounts(ctx context.Context, in ListCustomAudienceAdAccountsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.CustomAudienceID) == "" {
		return ToolResult{}, nil, errors.New("metaads: custom_audience_id is required")
	}
	return c.execute(ctx, SlugListCustomAudienceAdAccounts, in)
}

// ListCustomAudiencesParams holds input parameters for [Client.ListCustomAudiences] (METAADS_LIST_CUSTOM_AUDIENCES).
type ListCustomAudiencesParams struct {
	// Limit: Maximum custom audiences to return in this page (1-100).
	Limit *int64 `json:"limit,omitzero"`
	// Cursor: Opaque next_cursor from a previous call.
	Cursor string `json:"cursor,omitzero"`
	// Fields: Custom-audience fields to return.
	Fields string `json:"fields,omitzero"`
	// PixelID: Return custom audiences associated with this Pixel ID.
	PixelID string `json:"pixel_id,omitzero"`
	// BusinessID: Return audiences associated with this Meta business ID.
	BusinessID string `json:"business_id,omitzero"`
	// AdAccountID: Numeric ad account ID, with or without the act_ prefix.
	AdAccountID string `json:"ad_account_id"`
	// FetchPrimaryAudience: Whether Meta should include each audience's primary audience data.
	FetchPrimaryAudience *bool `json:"fetch_primary_audience,omitzero"`
}

// ListCustomAudiences executes METAADS_LIST_CUSTOM_AUDIENCES (List Custom Audiences).
func (c *Client) ListCustomAudiences(ctx context.Context, in ListCustomAudiencesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugListCustomAudiences, in)
}

// ListCustomConversionsParams holds input parameters for [Client.ListCustomConversions] (METAADS_LIST_CUSTOM_CONVERSIONS).
type ListCustomConversionsParams struct {
	// Limit: Maximum custom conversions to return in this page.
	Limit *int64 `json:"limit,omitzero"`
	// Cursor: Opaque next_cursor from a previous call.
	Cursor string `json:"cursor,omitzero"`
	// Fields: Custom-conversion fields to return.
	Fields string `json:"fields,omitzero"`
	// AdAccountID: Numeric ad account ID, with or without the act_ prefix.
	AdAccountID string `json:"ad_account_id"`
}

// ListCustomConversions executes METAADS_LIST_CUSTOM_CONVERSIONS (List Custom Conversions).
func (c *Client) ListCustomConversions(ctx context.Context, in ListCustomConversionsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugListCustomConversions, in)
}

// ListGoverningAdRulesParams holds input parameters for [Client.ListGoverningAdRules] (METAADS_LIST_GOVERNING_AD_RULES).
type ListGoverningAdRulesParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return as a list or comma-separated string; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// ObjectID: Numeric ID of the ad, ad set, or campaign whose governing automation rules to list.
	ObjectID string `json:"object_id"`
	// PassEvaluation: Filter to rules for which the ad, ad set, or campaign would evaluate to this boolean value; omit to return rules regardless of evaluation.
	PassEvaluation *bool `json:"pass_evaluation,omitzero"`
}

// ListGoverningAdRules executes METAADS_LIST_GOVERNING_AD_RULES (List Governing Ad Rules).
func (c *Client) ListGoverningAdRules(ctx context.Context, in ListGoverningAdRulesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ObjectID) == "" {
		return ToolResult{}, nil, errors.New("metaads: object_id is required")
	}
	return c.execute(ctx, SlugListGoverningAdRules, in)
}

// ListInitiatedAudienceSharingRequestsParams holds input parameters for [Client.ListInitiatedAudienceSharingRequests] (METAADS_LIST_INITIATED_AUDIENCE_SHARING_REQUESTS).
type ListInitiatedAudienceSharingRequestsParams struct {
	// ID: Business ID to retrieve initiated audience sharing requests for.
	ID string `json:"id"`
	// After: Cursor for pagination - use the 'after' cursor from the previous response to fetch the next page.
	After string `json:"after,omitzero"`
	// Limit: Maximum number of sharing requests to return per page (default 25).
	Limit *int64 `json:"limit,omitzero"`
	// Fields: Comma-separated list of fields to retrieve for each sharing request.
	Fields string `json:"fields,omitzero"`
}

// ListInitiatedAudienceSharingRequests executes METAADS_LIST_INITIATED_AUDIENCE_SHARING_REQUESTS (List Initiated Audience Sharing Requests).
func (c *Client) ListInitiatedAudienceSharingRequests(ctx context.Context, in ListInitiatedAudienceSharingRequestsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("metaads: id is required")
	}
	return c.execute(ctx, SlugListInitiatedAudienceSharingRequests, in)
}

// ListLeadsParams holds input parameters for [Client.ListLeads] (METAADS_LIST_LEADS).
type ListLeadsParams struct {
	// After: Opaque paging cursor from paging.cursors.after in a previous response.
	After string `json:"after,omitzero"`
	// Limit: Maximum number of leads to return in this page.
	Limit *int64 `json:"limit,omitzero"`
	// Fields: Lead fields to return.
	Fields string `json:"fields,omitzero"`
	// SourceObjectID: ID of the Meta Ad or Leadgen Form whose leads should be listed.
	SourceObjectID string `json:"source_object_id"`
}

// ListLeads executes METAADS_LIST_LEADS (List Leads).
func (c *Client) ListLeads(ctx context.Context, in ListLeadsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.SourceObjectID) == "" {
		return ToolResult{}, nil, errors.New("metaads: source_object_id is required")
	}
	return c.execute(ctx, SlugListLeads, in)
}

// ListManagedPartnerAdsFundingSourceDetailsParams holds input parameters for [Client.ListManagedPartnerAdsFundingSourceDetails] (METAADS_LIST_MANAGED_PARTNER_ADS_FUNDING_SOURCE_DETAILS).
type ListManagedPartnerAdsFundingSourceDetailsParams struct {
	// ID: Business ID - The ID of the business to retrieve managed partner ads funding source details for.
	ID string `json:"id"`
	// Limit: Maximum number of results to return per request (default 25).
	Limit *int64 `json:"limit,omitzero"`
}

// ListManagedPartnerAdsFundingSourceDetails executes METAADS_LIST_MANAGED_PARTNER_ADS_FUNDING_SOURCE_DETAILS (List Managed Partner Ads Funding Source Details).
func (c *Client) ListManagedPartnerAdsFundingSourceDetails(ctx context.Context, in ListManagedPartnerAdsFundingSourceDetailsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("metaads: id is required")
	}
	return c.execute(ctx, SlugListManagedPartnerAdsFundingSourceDetails, in)
}

// ListOwnedAppsParams holds input parameters for [Client.ListOwnedApps] (METAADS_LIST_OWNED_APPS).
type ListOwnedAppsParams struct {
	// Limit: Maximum number of owned apps to return (default 25).
	Limit *int64 `json:"limit,omitzero"`
	// Fields: Comma-separated list of fields to retrieve.
	Fields string `json:"fields,omitzero"`
	// BusinessID: The ID of the business to retrieve owned apps for.
	BusinessID string `json:"business_id"`
}

// ListOwnedApps executes METAADS_LIST_OWNED_APPS (List Owned Apps).
func (c *Client) ListOwnedApps(ctx context.Context, in ListOwnedAppsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	return c.execute(ctx, SlugListOwnedApps, in)
}

// ListOwnedBusinessesParams holds input parameters for [Client.ListOwnedBusinesses] (METAADS_LIST_OWNED_BUSINESSES).
type ListOwnedBusinessesParams struct {
	// Limit: Maximum number of owned businesses to return (default 25).
	Limit *int64 `json:"limit,omitzero"`
	// Fields: Comma-separated list of fields to retrieve for each owned business.
	Fields string `json:"fields,omitzero"`
	// BusinessID: The ID of the parent Business Manager to retrieve owned businesses from.
	BusinessID string `json:"business_id"`
}

// ListOwnedBusinesses executes METAADS_LIST_OWNED_BUSINESSES (List Owned Businesses).
func (c *Client) ListOwnedBusinesses(ctx context.Context, in ListOwnedBusinessesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	return c.execute(ctx, SlugListOwnedBusinesses, in)
}

// ListOwnedInstagramAssetsParams holds input parameters for [Client.ListOwnedInstagramAssets] (METAADS_LIST_OWNED_INSTAGRAM_ASSETS).
type ListOwnedInstagramAssetsParams struct {
	// Limit: Maximum number of Instagram assets to return (default 25).
	Limit *int64 `json:"limit,omitzero"`
	// Fields: Comma-separated list of fields to return for each Instagram asset (e.g., id,username).
	Fields string `json:"fields,omitzero"`
	// BusinessID: Business ID - can be obtained from /me/businesses endpoint.
	BusinessID string `json:"business_id"`
}

// ListOwnedInstagramAssets executes METAADS_LIST_OWNED_INSTAGRAM_ASSETS (List Owned Instagram Assets).
func (c *Client) ListOwnedInstagramAssets(ctx context.Context, in ListOwnedInstagramAssetsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	return c.execute(ctx, SlugListOwnedInstagramAssets, in)
}

// ListOwnedOffsiteSignalObjectsParams holds input parameters for [Client.ListOwnedOffsiteSignalObjects] (METAADS_LIST_OWNED_OFFSITE_SIGNAL_CONTAINER_BUSINESS_OBJECTS).
type ListOwnedOffsiteSignalObjectsParams struct {
	// ID: Business ID - The ID of the business to query for owned offsite signal container business objects.
	ID string `json:"id"`
	// Limit: Maximum number of owned offsite signal container business objects to return (default 25).
	Limit *int64 `json:"limit,omitzero"`
	// Fields: Comma-separated list of fields to retrieve from the owned offsite signal container business objects.
	Fields string `json:"fields,omitzero"`
}

// ListOwnedOffsiteSignalObjects executes METAADS_LIST_OWNED_OFFSITE_SIGNAL_CONTAINER_BUSINESS_OBJECTS (List Owned Offsite Signal Container Business Objects).
func (c *Client) ListOwnedOffsiteSignalObjects(ctx context.Context, in ListOwnedOffsiteSignalObjectsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("metaads: id is required")
	}
	return c.execute(ctx, SlugListOwnedOffsiteSignalObjects, in)
}

// ListOwnedPagesParams holds input parameters for [Client.ListOwnedPages] (METAADS_LIST_OWNED_PAGES).
type ListOwnedPagesParams struct {
	// Limit: Maximum number of pages to return per request (default 25).
	Limit *int64 `json:"limit,omitzero"`
	// Fields: Comma-separated list of Page fields to return.
	Fields string `json:"fields,omitzero"`
	// BusinessID: The ID of the Business Manager to list owned pages for.
	BusinessID string `json:"business_id"`
}

// ListOwnedPages executes METAADS_LIST_OWNED_PAGES (List Owned Pages).
func (c *Client) ListOwnedPages(ctx context.Context, in ListOwnedPagesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	return c.execute(ctx, SlugListOwnedPages, in)
}

// ListOwnedProductCatalogsParams holds input parameters for [Client.ListOwnedProductCatalogs] (METAADS_LIST_OWNED_PRODUCT_CATALOGS).
type ListOwnedProductCatalogsParams struct {
	// Limit: Maximum product catalogs to return in this page (1-100).
	Limit *int64 `json:"limit,omitzero"`
	// Cursor: Opaque next_cursor from a previous call.
	Cursor string `json:"cursor,omitzero"`
	// Fields: Product catalog fields to return.
	Fields string `json:"fields,omitzero"`
	// BusinessID: Numeric ID of the Meta Business Manager that owns the catalogs.
	BusinessID string `json:"business_id"`
}

// ListOwnedProductCatalogs executes METAADS_LIST_OWNED_PRODUCT_CATALOGS (List Owned Product Catalogs).
func (c *Client) ListOwnedProductCatalogs(ctx context.Context, in ListOwnedProductCatalogsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	return c.execute(ctx, SlugListOwnedProductCatalogs, in)
}

// ListPendingClientAdAccountsParams holds input parameters for [Client.ListPendingClientAdAccounts] (METAADS_LIST_PENDING_CLIENT_AD_ACCOUNTS).
type ListPendingClientAdAccountsParams struct {
	// Limit: Maximum number of pending client ad accounts to return (default 25).
	Limit *int64 `json:"limit,omitzero"`
	// Fields: Comma-separated list of fields to retrieve.
	Fields string `json:"fields,omitzero"`
	// BusinessID: The ID of the Business Manager to retrieve pending client ad account access requests from.
	BusinessID string `json:"business_id"`
}

// ListPendingClientAdAccounts executes METAADS_LIST_PENDING_CLIENT_AD_ACCOUNTS (List Pending Client Ad Accounts).
func (c *Client) ListPendingClientAdAccounts(ctx context.Context, in ListPendingClientAdAccountsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	return c.execute(ctx, SlugListPendingClientAdAccounts, in)
}

// ListPendingClientAppsParams holds input parameters for [Client.ListPendingClientApps] (METAADS_LIST_PENDING_CLIENT_APPS).
type ListPendingClientAppsParams struct {
	// Limit: Maximum number of pending client apps to return (default 25).
	Limit *int64 `json:"limit,omitzero"`
	// Fields: Comma-separated list of fields to retrieve for each pending client app.
	Fields string `json:"fields,omitzero"`
	// BusinessID: The Business ID to retrieve pending client apps for.
	BusinessID string `json:"business_id"`
}

// ListPendingClientApps executes METAADS_LIST_PENDING_CLIENT_APPS (List Pending Client Apps).
func (c *Client) ListPendingClientApps(ctx context.Context, in ListPendingClientAppsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	return c.execute(ctx, SlugListPendingClientApps, in)
}

// ListPendingClientPagesParams holds input parameters for [Client.ListPendingClientPages] (METAADS_LIST_PENDING_CLIENT_PAGES).
type ListPendingClientPagesParams struct {
	// Limit: Maximum number of pages to return per request (default 25).
	Limit *int64 `json:"limit,omitzero"`
	// BusinessID: The Business Manager ID to retrieve pending client pages for.
	BusinessID string `json:"business_id"`
}

// ListPendingClientPages executes METAADS_LIST_PENDING_CLIENT_PAGES (List Pending Client Pages).
func (c *Client) ListPendingClientPages(ctx context.Context, in ListPendingClientPagesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	return c.execute(ctx, SlugListPendingClientPages, in)
}

// ListPendingOffsiteSignalContainersParams holds input parameters for [Client.ListPendingOffsiteSignalContainers] (METAADS_LIST_PENDING_OFFSITE_SIGNAL_CONTAINERS).
type ListPendingOffsiteSignalContainersParams struct {
	// ID: Business ID to retrieve pending shared offsite signal container business objects for.
	ID string `json:"id"`
	// Limit: Maximum number of items to return (default 25).
	Limit *int64 `json:"limit,omitzero"`
	// Fields: Comma-separated list of fields to retrieve from the pending shared offsite signal container business objects.
	Fields string `json:"fields,omitzero"`
}

// ListPendingOffsiteSignalContainers executes METAADS_LIST_PENDING_OFFSITE_SIGNAL_CONTAINERS (List Pending Shared Offsite Signal Container Business Objects).
func (c *Client) ListPendingOffsiteSignalContainers(ctx context.Context, in ListPendingOffsiteSignalContainersParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("metaads: id is required")
	}
	return c.execute(ctx, SlugListPendingOffsiteSignalContainers, in)
}

// ListPendingOwnedAdAccountsParams holds input parameters for [Client.ListPendingOwnedAdAccounts] (METAADS_LIST_PENDING_OWNED_AD_ACCOUNTS).
type ListPendingOwnedAdAccountsParams struct {
	// Limit: Maximum number of pending ad accounts to return per page (default 25).
	Limit *int64 `json:"limit,omitzero"`
	// Fields: Comma-separated list of fields to retrieve for each pending ad account.
	Fields string `json:"fields,omitzero"`
	// BusinessID: The Business ID to retrieve pending owned ad accounts for.
	BusinessID string `json:"business_id"`
}

// ListPendingOwnedAdAccounts executes METAADS_LIST_PENDING_OWNED_AD_ACCOUNTS (List Pending Owned Ad Accounts).
func (c *Client) ListPendingOwnedAdAccounts(ctx context.Context, in ListPendingOwnedAdAccountsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	return c.execute(ctx, SlugListPendingOwnedAdAccounts, in)
}

// ListPendingOwnedPagesParams holds input parameters for [Client.ListPendingOwnedPages] (METAADS_LIST_PENDING_OWNED_PAGES).
type ListPendingOwnedPagesParams struct {
	// Limit: Maximum number of pages to return per request (default 25).
	Limit *int64 `json:"limit,omitzero"`
	// Fields: Comma-separated list of Page fields to return.
	Fields string `json:"fields,omitzero"`
	// BusinessID: The ID of the Business Manager to list pending owned pages for.
	BusinessID string `json:"business_id"`
}

// ListPendingOwnedPages executes METAADS_LIST_PENDING_OWNED_PAGES (List Pending Owned Pages).
func (c *Client) ListPendingOwnedPages(ctx context.Context, in ListPendingOwnedPagesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	return c.execute(ctx, SlugListPendingOwnedPages, in)
}

// ListPendingUsersParams holds input parameters for [Client.ListPendingUsers] (METAADS_LIST_PENDING_USERS).
type ListPendingUsersParams struct {
	// ID: The Business Manager ID to retrieve pending users from.
	ID string `json:"id"`
	// Limit: Maximum number of pending users to return per request (default 25).
	Limit *int64 `json:"limit,omitzero"`
	// Fields: Comma-separated list of fields to return.
	Fields string `json:"fields,omitzero"`
}

// ListPendingUsers executes METAADS_LIST_PENDING_USERS (List Pending Users).
func (c *Client) ListPendingUsers(ctx context.Context, in ListPendingUsersParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("metaads: id is required")
	}
	return c.execute(ctx, SlugListPendingUsers, in)
}

// ListPixelAdAccountsParams holds input parameters for [Client.ListPixelAdAccounts] (METAADS_LIST_PIXEL_AD_ACCOUNTS).
type ListPixelAdAccountsParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// Business: Numeric business ID whose ad accounts linked to the Pixel are listed.
	Business string `json:"business"`
	// AdsPixelID: Numeric ID of the pixel.
	AdsPixelID string `json:"ads_pixel_id"`
}

// ListPixelAdAccounts executes METAADS_LIST_PIXEL_AD_ACCOUNTS (List Pixel Ad Accounts).
func (c *Client) ListPixelAdAccounts(ctx context.Context, in ListPixelAdAccountsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Business) == "" {
		return ToolResult{}, nil, errors.New("metaads: business is required")
	}
	if strings.TrimSpace(in.AdsPixelID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ads_pixel_id is required")
	}
	return c.execute(ctx, SlugListPixelAdAccounts, in)
}

// ListPixelSharedAccountsParams holds input parameters for [Client.ListPixelSharedAccounts] (METAADS_LIST_PIXEL_SHARED_ACCOUNTS).
type ListPixelSharedAccountsParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// Business: ID of the business whose ad accounts the pixel was shared.
	Business string `json:"business"`
	// AdsPixelID: Numeric ID of the pixel.
	AdsPixelID string `json:"ads_pixel_id"`
}

// ListPixelSharedAccounts executes METAADS_LIST_PIXEL_SHARED_ACCOUNTS (List Pixel Shared Accounts).
func (c *Client) ListPixelSharedAccounts(ctx context.Context, in ListPixelSharedAccountsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Business) == "" {
		return ToolResult{}, nil, errors.New("metaads: business is required")
	}
	if strings.TrimSpace(in.AdsPixelID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ads_pixel_id is required")
	}
	return c.execute(ctx, SlugListPixelSharedAccounts, in)
}

// ListPixelSharedAgenciesParams holds input parameters for [Client.ListPixelSharedAgencies] (METAADS_LIST_PIXEL_SHARED_AGENCIES).
type ListPixelSharedAgenciesParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// AdsPixelID: Numeric ID of the pixel.
	AdsPixelID string `json:"ads_pixel_id"`
}

// ListPixelSharedAgencies executes METAADS_LIST_PIXEL_SHARED_AGENCIES (List Pixel Shared Agencies).
func (c *Client) ListPixelSharedAgencies(ctx context.Context, in ListPixelSharedAgenciesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdsPixelID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ads_pixel_id is required")
	}
	return c.execute(ctx, SlugListPixelSharedAgencies, in)
}

// ListPromotablePagesParams holds input parameters for [Client.ListPromotablePages] (METAADS_LIST_PROMOTABLE_PAGES).
type ListPromotablePagesParams struct {
	// Limit: Maximum promotable Pages to return in this page.
	Limit *int64 `json:"limit,omitzero"`
	// Cursor: Opaque next_cursor from a previous call.
	Cursor string `json:"cursor,omitzero"`
	// Fields: Page fields to return.
	Fields string `json:"fields,omitzero"`
	// AdAccountID: Numeric ad account ID, with or without the act_ prefix.
	AdAccountID string `json:"ad_account_id"`
}

// ListPromotablePages executes METAADS_LIST_PROMOTABLE_PAGES (List Promotable Pages).
func (c *Client) ListPromotablePages(ctx context.Context, in ListPromotablePagesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugListPromotablePages, in)
}

// ListReceivedAudienceSharingRequestsParams holds input parameters for [Client.ListReceivedAudienceSharingRequests] (METAADS_LIST_RECEIVED_AUDIENCE_SHARING_REQUESTS).
type ListReceivedAudienceSharingRequestsParams struct {
	// ID: The Business ID to retrieve received audience sharing requests for.
	ID string `json:"id"`
	// Limit: Maximum number of audience sharing requests to return (default 25).
	Limit *int64 `json:"limit,omitzero"`
}

// ListReceivedAudienceSharingRequests executes METAADS_LIST_RECEIVED_AUDIENCE_SHARING_REQUESTS (List Received Audience Sharing Requests).
func (c *Client) ListReceivedAudienceSharingRequests(ctx context.Context, in ListReceivedAudienceSharingRequestsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ID) == "" {
		return ToolResult{}, nil, errors.New("metaads: id is required")
	}
	return c.execute(ctx, SlugListReceivedAudienceSharingRequests, in)
}

// ListSubscribedAppsParams holds input parameters for [Client.ListSubscribedApps] (METAADS_LIST_SUBSCRIBED_APPS).
type ListSubscribedAppsParams struct {
	// Limit: Maximum subscribed applications to return in this page.
	Limit *int64 `json:"limit,omitzero"`
	// Cursor: Opaque next_cursor from a previous call.
	Cursor string `json:"cursor,omitzero"`
	// AdAccountID: Numeric ad account ID, with or without the act_ prefix.
	AdAccountID string `json:"ad_account_id"`
}

// ListSubscribedApps executes METAADS_LIST_SUBSCRIBED_APPS (List Subscribed Apps).
func (c *Client) ListSubscribedApps(ctx context.Context, in ListSubscribedAppsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugListSubscribedApps, in)
}

// ListSystemUsersParams holds input parameters for [Client.ListSystemUsers] (METAADS_LIST_SYSTEM_USERS).
type ListSystemUsersParams struct {
	// Limit: Maximum number of system users to return per page (default 25).
	Limit *int64 `json:"limit,omitzero"`
	// Fields: Comma-separated list of fields to retrieve for each system user.
	Fields string `json:"fields,omitzero"`
	// BusinessID: The ID of the business to retrieve system users for.
	BusinessID string `json:"business_id"`
}

// ListSystemUsers executes METAADS_LIST_SYSTEM_USERS (List System Users).
func (c *Client) ListSystemUsers(ctx context.Context, in ListSystemUsersParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	return c.execute(ctx, SlugListSystemUsers, in)
}

// ListTargetingSearchParams holds input parameters for [Client.ListTargetingSearch] (METAADS_LIST_TARGETING_SEARCH).
type ListTargetingSearchParams struct {
	// Q: The search query string to find current targeting options.
	Q string `json:"q"`
	// Type: The targeting search type to query.
	Type string `json:"type"`
	// Class: The demographic class for refined searches.
	Class string `json:"class,omitzero"`
	// Limit: Maximum number of results to return.
	Limit *int64 `json:"limit,omitzero"`
	// LocationTypes: For geolocation searches (type='adgeolocation'), specify location types to filter results.
	LocationTypes []string `json:"location_types,omitzero"`
}

// ListTargetingSearch executes METAADS_LIST_TARGETING_SEARCH (List Targeting Search).
func (c *Client) ListTargetingSearch(ctx context.Context, in ListTargetingSearchParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Q) == "" {
		return ToolResult{}, nil, errors.New("metaads: q is required")
	}
	if strings.TrimSpace(in.Type) == "" {
		return ToolResult{}, nil, errors.New("metaads: type is required")
	}
	return c.execute(ctx, SlugListTargetingSearch, in)
}

// ListTargetingSuggestionsParams holds input parameters for [Client.ListTargetingSuggestions] (METAADS_LIST_TARGETING_SUGGESTIONS).
type ListTargetingSuggestionsParams struct {
	// Mode: Meta SDK suggestion mode controlling how seed entries are expanded.
	Mode string `json:"mode,omitzero"`
	// Limit: Maximum number of related targeting suggestions to return.
	Limit *int64 `json:"limit,omitzero"`
	// Objects: Provider-native Meta object context.
	Objects json.RawMessage `json:"objects,omitzero"`
	// AppStore: Meta app store used to contextualize app-related suggestions.
	AppStore string `json:"app_store,omitzero"`
	// Countries: Country codes used by Meta to contextualize targeting suggestions.
	Countries []string `json:"countries,omitzero"`
	// Objective: Campaign objective used by Meta to rank or filter suggestions.
	Objective string `json:"objective,omitzero"`
	// LimitType: Meta targeting category to which suggestions should be limited.
	LimitType string `json:"limit_type,omitzero"`
	// SessionID: Unsigned Meta SDK session identifier for suggestion requests.
	SessionID *int64 `json:"session_id,omitzero"`
	// AdAccountID: Numeric ad account ID, with or without the act_ prefix.
	AdAccountID string `json:"ad_account_id"`
	// TargetingList: Provider-native seed targeting entries.
	TargetingList []json.RawMessage `json:"targeting_list"`
	// WhitelistedTypes: Meta SDK targeting field names allowed in the suggestions, such as interests, behaviors, or geo_locations.
	WhitelistedTypes []string `json:"whitelisted_types,omitzero"`
	// RegulatedCountries: Meta regulated country codes applied to the suggestions.
	RegulatedCountries []string `json:"regulated_countries,omitzero"`
	// RegulatedCategories: Meta regulated ad categories applied to the suggestions.
	RegulatedCategories []string `json:"regulated_categories,omitzero"`
}

// ListTargetingSuggestions executes METAADS_LIST_TARGETING_SUGGESTIONS (List Targeting Suggestions).
func (c *Client) ListTargetingSuggestions(ctx context.Context, in ListTargetingSuggestionsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	if in.TargetingList == nil {
		return ToolResult{}, nil, errors.New("metaads: targeting_list is required")
	}
	return c.execute(ctx, SlugListTargetingSuggestions, in)
}

// ListUserAssignedAssetsParams holds input parameters for [Client.ListUserAssignedAssets] (METAADS_LIST_USER_ASSIGNED_ASSETS).
type ListUserAssignedAssetsParams struct {
	// After: Opaque result.paging.cursors.after; use only when paging.next exists.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque backwards pagination cursor; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields as a list or comma-separated string; omit to keep Meta's default projection.
	Fields string `json:"fields,omitzero"`
	// UserID: Numeric ID of a BusinessUser or SystemUser, not a personal user ID.
	UserID string `json:"user_id"`
	// AssetType: Assigned asset collection to list; selects the edge, not a wire parameter.
	AssetType string `json:"asset_type"`
	// ContainedAssetID: Filter groups containing this asset.
	ContainedAssetID string `json:"contained_asset_id,omitzero"`
}

// ListUserAssignedAssets executes METAADS_LIST_USER_ASSIGNED_ASSETS (List User Assigned Assets).
func (c *Client) ListUserAssignedAssets(ctx context.Context, in ListUserAssignedAssetsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.UserID) == "" {
		return ToolResult{}, nil, errors.New("metaads: user_id is required")
	}
	if strings.TrimSpace(in.AssetType) == "" {
		return ToolResult{}, nil, errors.New("metaads: asset_type is required")
	}
	return c.execute(ctx, SlugListUserAssignedAssets, in)
}

// ListUserPermissionsParams holds input parameters for [Client.ListUserPermissions] (METAADS_LIST_USER_PERMISSIONS).
type ListUserPermissionsParams struct {
	// Status: Grant status to filter by.
	Status string `json:"status,omitzero"`
	// Permission: Permission name to filter by, such as ads_read.
	Permission string `json:"permission,omitzero"`
}

// ListUserPermissions executes METAADS_LIST_USER_PERMISSIONS (List User Permissions).
func (c *Client) ListUserPermissions(ctx context.Context, in ListUserPermissionsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugListUserPermissions, in)
}

// ListVideoTagsParams holds input parameters for [Client.ListVideoTags] (METAADS_LIST_VIDEO_TAGS).
type ListVideoTagsParams struct {
	// Limit: Maximum video tags to return in this page (1-100).
	Limit *int64 `json:"limit,omitzero"`
	// Cursor: Opaque next_cursor from a previous call.
	Cursor string `json:"cursor,omitzero"`
	// Fields: Video-tag fields to return.
	Fields string `json:"fields,omitzero"`
	// VideoID: Graph ID of the Video whose tags should be read.
	VideoID string `json:"video_id"`
}

// ListVideoTags executes METAADS_LIST_VIDEO_TAGS (List Video Tags).
func (c *Client) ListVideoTags(ctx context.Context, in ListVideoTagsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.VideoID) == "" {
		return ToolResult{}, nil, errors.New("metaads: video_id is required")
	}
	return c.execute(ctx, SlugListVideoTags, in)
}

// ListVideoThumbnailsParams holds input parameters for [Client.ListVideoThumbnails] (METAADS_LIST_VIDEO_THUMBNAILS).
type ListVideoThumbnailsParams struct {
	// Limit: Maximum video thumbnails to return in this page (1-100).
	Limit *int64 `json:"limit,omitzero"`
	// Cursor: Opaque next_cursor from a previous call.
	Cursor string `json:"cursor,omitzero"`
	// Fields: Thumbnail fields to return.
	Fields string `json:"fields,omitzero"`
	// VideoID: Numeric ID of the Meta video whose thumbnail variants should be listed.
	VideoID string `json:"video_id"`
}

// ListVideoThumbnails executes METAADS_LIST_VIDEO_THUMBNAILS (List Video Thumbnails).
func (c *Client) ListVideoThumbnails(ctx context.Context, in ListVideoThumbnailsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.VideoID) == "" {
		return ToolResult{}, nil, errors.New("metaads: video_id is required")
	}
	return c.execute(ctx, SlugListVideoThumbnails, in)
}

// PreviewAdCreativeParams holds input parameters for [Client.PreviewAdCreative] (METAADS_PREVIEW_AD_CREATIVE).
type PreviewAdCreativeParams struct {
	// CreativeID: ID of the ad creative to preview.
	CreativeID string `json:"creative_id"`
	// ThumbnailWidth: Width of the preview thumbnail in pixels.
	ThumbnailWidth *int64 `json:"thumbnail_width,omitzero"`
	// ThumbnailHeight: Height of the preview thumbnail in pixels.
	ThumbnailHeight *int64 `json:"thumbnail_height,omitzero"`
}

// PreviewAdCreative executes METAADS_PREVIEW_AD_CREATIVE (Preview Ad Creative).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) PreviewAdCreative(ctx context.Context, in PreviewAdCreativeParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.CreativeID) == "" {
		return ToolResult{}, nil, errors.New("metaads: creative_id is required")
	}
	return c.execute(ctx, SlugPreviewAdCreative, in)
}

// RemoveAdAccountAgenciesParams holds input parameters for [Client.RemoveAdAccountAgencies] (METAADS_REMOVE_AD_ACCOUNT_AGENCIES).
type RemoveAdAccountAgenciesParams struct {
	// Business: Numeric business ID of the agency whose access is removed, from data[].id in METAADS_LIST_AGENCIES for this ad account.
	Business string `json:"business"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
}

// RemoveAdAccountAgencies executes METAADS_REMOVE_AD_ACCOUNT_AGENCIES (Remove Ad Account Agencies).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) RemoveAdAccountAgencies(ctx context.Context, in RemoveAdAccountAgenciesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Business) == "" {
		return ToolResult{}, nil, errors.New("metaads: business is required")
	}
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugRemoveAdAccountAgencies, in)
}

// RemoveAdAccountAssignedUsersParams holds input parameters for [Client.RemoveAdAccountAssignedUsers] (METAADS_REMOVE_AD_ACCOUNT_ASSIGNED_USERS).
type RemoveAdAccountAssignedUsersParams struct {
	// User: Business user id or system user id.
	User string `json:"user"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
}

// RemoveAdAccountAssignedUsers executes METAADS_REMOVE_AD_ACCOUNT_ASSIGNED_USERS (Remove Ad Account Assigned Users).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) RemoveAdAccountAssignedUsers(ctx context.Context, in RemoveAdAccountAssignedUsersParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.User) == "" {
		return ToolResult{}, nil, errors.New("metaads: user is required")
	}
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugRemoveAdAccountAssignedUsers, in)
}

// RemoveAdAccountAudienceUsersParams holds input parameters for [Client.RemoveAdAccountAudienceUsers] (METAADS_REMOVE_AD_ACCOUNT_AUDIENCE_USERS).
type RemoveAdAccountAudienceUsersParams struct {
	// Payload: People to remove from all custom audiences in the account: an object with schema (matching key or ordered array of keys, such as EMAIL...
	Payload json.RawMessage `json:"payload,omitzero"`
	// Session: Optional batch tracking object: session_id (advertiser-generated integer unique within the ad account), batch_seq (1-based batch...
	Session json.RawMessage `json:"session,omitzero"`
	// Namespace: Optional identifier namespace string for account-wide audience removal; usually omit.
	Namespace string `json:"namespace,omitzero"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
}

// RemoveAdAccountAudienceUsers executes METAADS_REMOVE_AD_ACCOUNT_AUDIENCE_USERS (Remove Ad Account Audience Users).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) RemoveAdAccountAudienceUsers(ctx context.Context, in RemoveAdAccountAudienceUsersParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugRemoveAdAccountAudienceUsers, in)
}

// RemoveAdAccountSubscribedAppsParams holds input parameters for [Client.RemoveAdAccountSubscribedApps] (METAADS_REMOVE_AD_ACCOUNT_SUBSCRIBED_APPS).
type RemoveAdAccountSubscribedAppsParams struct {
	// AppID: the id of app to be unsubscribed from ad account.
	AppID string `json:"app_id,omitzero"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
}

// RemoveAdAccountSubscribedApps executes METAADS_REMOVE_AD_ACCOUNT_SUBSCRIBED_APPS (Remove Ad Account Subscribed Apps).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) RemoveAdAccountSubscribedApps(ctx context.Context, in RemoveAdAccountSubscribedAppsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugRemoveAdAccountSubscribedApps, in)
}

// RemoveAdSetLabelsParams holds input parameters for [Client.RemoveAdSetLabels] (METAADS_REMOVE_AD_SET_LABELS).
type RemoveAdSetLabelsParams struct {
	// Adlabels: Label removal specifications.
	Adlabels []json.RawMessage `json:"adlabels"`
	// AdSetID: Numeric ID of the ad set.
	AdSetID string `json:"ad_set_id"`
	// ExecutionOptions: Use ["validate_only"] to validate the removal request without changing label assignments; omit to perform the removal.
	ExecutionOptions []string `json:"execution_options,omitzero"`
}

// RemoveAdSetLabels executes METAADS_REMOVE_AD_SET_LABELS (Remove Ad Set Labels).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) RemoveAdSetLabels(ctx context.Context, in RemoveAdSetLabelsParams) (ToolResult, *composio.Response, error) {
	if len(in.Adlabels) == 0 {
		return ToolResult{}, nil, errors.New("metaads: adlabels is required")
	}
	if strings.TrimSpace(in.AdSetID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_set_id is required")
	}
	return c.execute(ctx, SlugRemoveAdSetLabels, in)
}

// RemoveBusinessAdAccountsParams holds input parameters for [Client.RemoveBusinessAdAccounts] (METAADS_REMOVE_BUSINESS_AD_ACCOUNTS).
type RemoveBusinessAdAccountsParams struct {
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
	// AdaccountID: Ad account to remove, in the form act_<AD_ACCOUNT_ID>.
	AdaccountID string `json:"adaccount_id"`
}

// RemoveBusinessAdAccounts executes METAADS_REMOVE_BUSINESS_AD_ACCOUNTS (Remove Business Ad Accounts).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) RemoveBusinessAdAccounts(ctx context.Context, in RemoveBusinessAdAccountsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	if strings.TrimSpace(in.AdaccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: adaccount_id is required")
	}
	return c.execute(ctx, SlugRemoveBusinessAdAccounts, in)
}

// RemoveBusinessAgenciesParams holds input parameters for [Client.RemoveBusinessAgencies] (METAADS_REMOVE_BUSINESS_AGENCIES).
type RemoveBusinessAgenciesParams struct {
	// Business: The agency's business.
	Business string `json:"business"`
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
}

// RemoveBusinessAgencies executes METAADS_REMOVE_BUSINESS_AGENCIES (Remove Business Agencies).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) RemoveBusinessAgencies(ctx context.Context, in RemoveBusinessAgenciesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Business) == "" {
		return ToolResult{}, nil, errors.New("metaads: business is required")
	}
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	return c.execute(ctx, SlugRemoveBusinessAgencies, in)
}

// RemoveBusinessClientsParams holds input parameters for [Client.RemoveBusinessClients] (METAADS_REMOVE_BUSINESS_CLIENTS).
type RemoveBusinessClientsParams struct {
	// Business: The client's business.
	Business string `json:"business"`
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
}

// RemoveBusinessClients executes METAADS_REMOVE_BUSINESS_CLIENTS (Remove Business Clients).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) RemoveBusinessClients(ctx context.Context, in RemoveBusinessClientsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Business) == "" {
		return ToolResult{}, nil, errors.New("metaads: business is required")
	}
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	return c.execute(ctx, SlugRemoveBusinessClients, in)
}

// RemoveBusinessInstagramAccountsParams holds input parameters for [Client.RemoveBusinessInstagramAccounts] (METAADS_REMOVE_BUSINESS_INSTAGRAM_ACCOUNTS).
type RemoveBusinessInstagramAccountsParams struct {
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
	// InstagramAccount: Numeric Instagram account ID to remove, from METAADS_LIST_BUSINESS_INSTAGRAM_ACCOUNTS.
	InstagramAccount string `json:"instagram_account"`
}

// RemoveBusinessInstagramAccounts executes METAADS_REMOVE_BUSINESS_INSTAGRAM_ACCOUNTS (Remove Business Instagram Accounts).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) RemoveBusinessInstagramAccounts(ctx context.Context, in RemoveBusinessInstagramAccountsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	if strings.TrimSpace(in.InstagramAccount) == "" {
		return ToolResult{}, nil, errors.New("metaads: instagram_account is required")
	}
	return c.execute(ctx, SlugRemoveBusinessInstagramAccounts, in)
}

// RemoveBusinessPagesParams holds input parameters for [Client.RemoveBusinessPages] (METAADS_REMOVE_BUSINESS_PAGES).
type RemoveBusinessPagesParams struct {
	// PageID: Numeric Facebook Page ID to remove, from METAADS_LIST_OWNED_PAGES or METAADS_LIST_CLIENT_PAGES.
	PageID string `json:"page_id"`
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
}

// RemoveBusinessPages executes METAADS_REMOVE_BUSINESS_PAGES (Remove Business Pages).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) RemoveBusinessPages(ctx context.Context, in RemoveBusinessPagesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("metaads: page_id is required")
	}
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	return c.execute(ctx, SlugRemoveBusinessPages, in)
}

// RemoveCustomAudienceUsersParams holds input parameters for [Client.RemoveCustomAudienceUsers] (METAADS_REMOVE_CUSTOM_AUDIENCE_USERS).
type RemoveCustomAudienceUsersParams struct {
	// Payload: Provider payload identifying audience members to remove.
	Payload json.RawMessage `json:"payload,omitzero"`
	// Session: Provider session object for multi-batch membership requests, with at most 10,000 users per request.
	Session json.RawMessage `json:"session,omitzero"`
	// Namespace: Optional namespace string for the audience identifiers.
	Namespace string `json:"namespace,omitzero"`
	// CustomAudienceID: Numeric ID of the custom audience.
	CustomAudienceID string `json:"custom_audience_id"`
}

// RemoveCustomAudienceUsers executes METAADS_REMOVE_CUSTOM_AUDIENCE_USERS (Remove Custom Audience Users).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) RemoveCustomAudienceUsers(ctx context.Context, in RemoveCustomAudienceUsersParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.CustomAudienceID) == "" {
		return ToolResult{}, nil, errors.New("metaads: custom_audience_id is required")
	}
	return c.execute(ctx, SlugRemoveCustomAudienceUsers, in)
}

// RemovePixelAgenciesParams holds input parameters for [Client.RemovePixelAgencies] (METAADS_REMOVE_PIXEL_AGENCIES).
type RemovePixelAgenciesParams struct {
	// Business: Numeric business ID of the agency to remove, from METAADS_LIST_PIXEL_SHARED_AGENCIES.
	Business string `json:"business"`
	// AdsPixelID: Numeric ID of the pixel.
	AdsPixelID string `json:"ads_pixel_id"`
}

// RemovePixelAgencies executes METAADS_REMOVE_PIXEL_AGENCIES (Remove Pixel Agencies).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) RemovePixelAgencies(ctx context.Context, in RemovePixelAgenciesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Business) == "" {
		return ToolResult{}, nil, errors.New("metaads: business is required")
	}
	if strings.TrimSpace(in.AdsPixelID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ads_pixel_id is required")
	}
	return c.execute(ctx, SlugRemovePixelAgencies, in)
}

// RemoveUserBusinessesParams holds input parameters for [Client.RemoveUserBusinesses] (METAADS_REMOVE_USER_BUSINESSES).
type RemoveUserBusinessesParams struct {
	// UserID: Numeric ID of the user.
	UserID string `json:"user_id"`
	// Business: ID of the business to remove the user from.
	Business string `json:"business,omitzero"`
}

// RemoveUserBusinesses executes METAADS_REMOVE_USER_BUSINESSES (Remove User Businesses).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) RemoveUserBusinesses(ctx context.Context, in RemoveUserBusinessesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.UserID) == "" {
		return ToolResult{}, nil, errors.New("metaads: user_id is required")
	}
	return c.execute(ctx, SlugRemoveUserBusinesses, in)
}

// RenameAdObjectParams holds input parameters for [Client.RenameAdObject] (METAADS_RENAME_AD_OBJECT).
type RenameAdObjectParams struct {
	// Name: Non-empty new display name.
	Name string `json:"name"`
	// ObjectID: Numeric ID of the existing campaign, ad set, ad, or ad creative.
	ObjectID string `json:"object_id"`
	// ObjectType: Advertising object type for the node being renamed.
	ObjectType string `json:"object_type"`
}

// RenameAdObject executes METAADS_RENAME_AD_OBJECT (Rename Ad Object).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) RenameAdObject(ctx context.Context, in RenameAdObjectParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("metaads: name is required")
	}
	if strings.TrimSpace(in.ObjectID) == "" {
		return ToolResult{}, nil, errors.New("metaads: object_id is required")
	}
	if strings.TrimSpace(in.ObjectType) == "" {
		return ToolResult{}, nil, errors.New("metaads: object_type is required")
	}
	return c.execute(ctx, SlugRenameAdObject, in)
}

// ReplaceCustomAudienceUsersParams holds input parameters for [Client.ReplaceCustomAudienceUsers] (METAADS_REPLACE_CUSTOM_AUDIENCE_USERS).
type ReplaceCustomAudienceUsersParams struct {
	// Payload: Provider payload defining replacement audience members.
	Payload json.RawMessage `json:"payload"`
	// Session: Provider replacement-session object.
	Session json.RawMessage `json:"session"`
	// Namespace: Optional namespace string for the audience identifiers.
	Namespace string `json:"namespace,omitzero"`
	// CustomAudienceID: Numeric ID of the custom audience.
	CustomAudienceID string `json:"custom_audience_id"`
}

// ReplaceCustomAudienceUsers executes METAADS_REPLACE_CUSTOM_AUDIENCE_USERS (Replace Custom Audience Users).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) ReplaceCustomAudienceUsers(ctx context.Context, in ReplaceCustomAudienceUsersParams) (ToolResult, *composio.Response, error) {
	if raw := bytes.TrimSpace(in.Payload); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("metaads: payload is required")
	}
	if raw := bytes.TrimSpace(in.Session); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("metaads: session is required")
	}
	if strings.TrimSpace(in.CustomAudienceID) == "" {
		return ToolResult{}, nil, errors.New("metaads: custom_audience_id is required")
	}
	return c.execute(ctx, SlugReplaceCustomAudienceUsers, in)
}

// RevokePixelSharedAccountsParams holds input parameters for [Client.RevokePixelSharedAccounts] (METAADS_REVOKE_PIXEL_SHARED_ACCOUNTS).
type RevokePixelSharedAccountsParams struct {
	// Business: Numeric business ID used when the Pixel was shared.
	Business string `json:"business"`
	// AccountID: Numeric ad account ID (without act_) to remove, from METAADS_LIST_PIXEL_SHARED_ACCOUNTS.
	AccountID string `json:"account_id"`
	// AdsPixelID: Numeric ID of the pixel.
	AdsPixelID string `json:"ads_pixel_id"`
}

// RevokePixelSharedAccounts executes METAADS_REVOKE_PIXEL_SHARED_ACCOUNTS (Revoke Pixel Shared Accounts).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) RevokePixelSharedAccounts(ctx context.Context, in RevokePixelSharedAccountsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Business) == "" {
		return ToolResult{}, nil, errors.New("metaads: business is required")
	}
	if strings.TrimSpace(in.AccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: account_id is required")
	}
	if strings.TrimSpace(in.AdsPixelID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ads_pixel_id is required")
	}
	return c.execute(ctx, SlugRevokePixelSharedAccounts, in)
}

// SearchAdAccountTargetingParams holds input parameters for [Client.SearchAdAccountTargeting] (METAADS_SEARCH_AD_ACCOUNT_TARGETING).
type SearchAdAccountTargetingParams struct {
	// Q: Search query.
	Q string `json:"q"`
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// AppStore: The app store for which this ad is being promoted.
	AppStore string `json:"app_store,omitzero"`
	// Countries: Optional array of country strings for the search.
	Countries []string `json:"countries,omitzero"`
	// Objective: The objective of the ad campaign.
	Objective string `json:"objective,omitzero"`
	// LimitType: Limit the type of audience to retrieve.
	LimitType string `json:"limit_type,omitzero"`
	// SessionID: Optional numeric search session ID.
	SessionID string `json:"session_id,omitzero"`
	// IsReserved: Optional reserved-targeting flag.
	IsReserved *bool `json:"is_reserved,omitzero"`
	// IsExclusion: Optional exclusion-search flag.
	IsExclusion *bool `json:"is_exclusion,omitzero"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
	// TargetingList: Optional list of targeting objects as a JSON array; usually omit.
	TargetingList []json.RawMessage `json:"targeting_list,omitzero"`
	// PromotedObject: Optional promoted object as a JSON object; usually omit.
	PromotedObject json.RawMessage `json:"promoted_object,omitzero"`
	// OptimizationGoal: Optional campaign optimization goal for the search; choose a listed value.
	OptimizationGoal string `json:"optimization_goal,omitzero"`
	// WhitelistedTypes: Optional list of targeting type names for the search; choose listed values.
	WhitelistedTypes []string `json:"whitelisted_types,omitzero"`
	// RegulatedCountries: Optional array of country codes for regulated targeting; choose listed values.
	RegulatedCountries []string `json:"regulated_countries,omitzero"`
	// RegulatedCategories: The regulated categories of the campaign.
	RegulatedCategories []string `json:"regulated_categories,omitzero"`
	// AllowOnlyFatHeadInterests: If true, return only interests pre-vetted by Meta.
	AllowOnlyFatHeadInterests *bool `json:"allow_only_fat_head_interests,omitzero"`
	// IsAccountLevelEmployerExclusion: Optional account-level employer exclusion flag.
	IsAccountLevelEmployerExclusion *bool `json:"is_account_level_employer_exclusion,omitzero"`
	// IsAccountLevelBrandSafetyExclusion: Optional account-level brand-safety exclusion flag.
	IsAccountLevelBrandSafetyExclusion *bool `json:"is_account_level_brand_safety_exclusion,omitzero"`
}

// SearchAdAccountTargeting executes METAADS_SEARCH_AD_ACCOUNT_TARGETING (Search Ad Account Targeting).
func (c *Client) SearchAdAccountTargeting(ctx context.Context, in SearchAdAccountTargetingParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Q) == "" {
		return ToolResult{}, nil, errors.New("metaads: q is required")
	}
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugSearchAdAccountTargeting, in)
}

// SelfCertifyWhatsAppBusinessParams holds input parameters for [Client.SelfCertifyWhatsAppBusiness] (METAADS_SELF_CERTIFY_WHATSAPP_BUSINESS).
type SelfCertifyWhatsAppBusinessParams struct {
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
	// EndBusinessID: Numeric ID of the existing customer business being certified.
	EndBusinessID string `json:"end_business_id"`
	// BusinessVertical: Customer business industry category; choose one supported uppercase value.
	BusinessVertical string `json:"business_vertical,omitzero"`
	// BusinessDocuments: Array of files proving the customer business's identity, such as a registration certificate.
	BusinessDocuments []string `json:"business_documents"`
	// EndBusinessAddress: Customer business address as an object.
	EndBusinessAddress json.RawMessage `json:"end_business_address,omitzero"`
	// EndBusinessWebsite: Website URL of the customer business being certified.
	EndBusinessWebsite string `json:"end_business_website,omitzero"`
	// ConfirmCertification: Set true only after the owner explicitly approves this legal action.
	ConfirmCertification bool `json:"confirm_certification"`
	// EndBusinessLegalName: Customer business's registered legal name, as text.
	EndBusinessLegalName string `json:"end_business_legal_name,omitzero"`
	// EndBusinessTradeNames: Array of trading names used by the customer business, as strings.
	EndBusinessTradeNames []string `json:"end_business_trade_names,omitzero"`
	// NumBillingCyclesWithPartner: Nonnegative integer count of the customer's billing cycles with the partner.
	NumBillingCyclesWithPartner *int64 `json:"num_billing_cycles_with_partner,omitzero"`
	// AverageMonthlyRevenueSpendWithPartner: Optional average monthly revenue/spend object for the partner relationship.
	AverageMonthlyRevenueSpendWithPartner json.RawMessage `json:"average_monthly_revenue_spend_with_partner,omitzero"`
}

// SelfCertifyWhatsAppBusiness executes METAADS_SELF_CERTIFY_WHATSAPP_BUSINESS (Self Certify Whatsapp Business).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) SelfCertifyWhatsAppBusiness(ctx context.Context, in SelfCertifyWhatsAppBusinessParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	if strings.TrimSpace(in.EndBusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: end_business_id is required")
	}
	if in.BusinessDocuments == nil {
		return ToolResult{}, nil, errors.New("metaads: business_documents is required")
	}
	return c.execute(ctx, SlugSelfCertifyWhatsAppBusiness, in)
}

// SendConversionEventsParams holds input parameters for [Client.SendConversionEvents] (METAADS_SEND_CONVERSION_EVENTS).
type SendConversionEventsParams struct {
	// Events: Batch of 1-1,000 server events.
	Events []json.RawMessage `json:"events"`
	// UploadID: ASCII-digit identifier shared by events in one offline upload.
	UploadID string `json:"upload_id,omitzero"`
	// UploadTag: Caller-defined offline upload tag.
	UploadTag string `json:"upload_tag,omitzero"`
	// NamespaceID: ASCII-digit namespace ID for applicable offline uploads.
	NamespaceID string `json:"namespace_id,omitzero"`
	// PartnerAgent: Stable lowercase integration or partner identifier sent with the events.
	PartnerAgent string `json:"partner_agent,omitzero"`
	// UploadSource: Source label for an offline upload.
	UploadSource string `json:"upload_source,omitzero"`
	// TestEventCode: Current Events Manager Test Events code.
	TestEventCode string `json:"test_event_code,omitzero"`
	// ConfirmProduction: Set true only to submit without test_event_code.
	ConfirmProduction *bool `json:"confirm_production,omitzero"`
	// PixelOrDatasetID: Numeric Pixel ID for website events or dataset ID for offline/multi-source events.
	PixelOrDatasetID string `json:"pixel_or_dataset_id"`
}

// SendConversionEvents executes METAADS_SEND_CONVERSION_EVENTS (Send Conversion Events).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) SendConversionEvents(ctx context.Context, in SendConversionEventsParams) (ToolResult, *composio.Response, error) {
	if len(in.Events) == 0 {
		return ToolResult{}, nil, errors.New("metaads: events is required")
	}
	if strings.TrimSpace(in.PixelOrDatasetID) == "" {
		return ToolResult{}, nil, errors.New("metaads: pixel_or_dataset_id is required")
	}
	return c.execute(ctx, SlugSendConversionEvents, in)
}

// SetAdObjectStatusParams holds input parameters for [Client.SetAdObjectStatus] (METAADS_SET_AD_OBJECT_STATUS).
type SetAdObjectStatusParams struct {
	// Status: Configured status to set.
	Status string `json:"status"`
	// ObjectID: Numeric ID of the existing Meta Ad, Ad Set, or Campaign.
	ObjectID string `json:"object_id"`
}

// SetAdObjectStatus executes METAADS_SET_AD_OBJECT_STATUS (Set Ad Object Status).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) SetAdObjectStatus(ctx context.Context, in SetAdObjectStatusParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Status) == "" {
		return ToolResult{}, nil, errors.New("metaads: status is required")
	}
	if strings.TrimSpace(in.ObjectID) == "" {
		return ToolResult{}, nil, errors.New("metaads: object_id is required")
	}
	return c.execute(ctx, SlugSetAdObjectStatus, in)
}

// ShareBusinessPreverifiedNumbersParams holds input parameters for [Client.ShareBusinessPreverifiedNumbers] (METAADS_SHARE_BUSINESS_PREVERIFIED_NUMBERS).
type ShareBusinessPreverifiedNumbersParams struct {
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
	// PreverifiedID: ID of the preverified number, from METAADS_GET_BUSINESS_PREVERIFIED_NUMBERS.
	PreverifiedID string `json:"preverified_id"`
	// PartnerBusinessID: Numeric business ID of the partner receiving the number.
	PartnerBusinessID string `json:"partner_business_id"`
}

// ShareBusinessPreverifiedNumbers executes METAADS_SHARE_BUSINESS_PREVERIFIED_NUMBERS (Share Business Preverified Numbers).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) ShareBusinessPreverifiedNumbers(ctx context.Context, in ShareBusinessPreverifiedNumbersParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	if strings.TrimSpace(in.PreverifiedID) == "" {
		return ToolResult{}, nil, errors.New("metaads: preverified_id is required")
	}
	if strings.TrimSpace(in.PartnerBusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: partner_business_id is required")
	}
	return c.execute(ctx, SlugShareBusinessPreverifiedNumbers, in)
}

// ShareCustomAudienceAdAccountsParams holds input parameters for [Client.ShareCustomAudienceAdAccounts] (METAADS_SHARE_CUSTOM_AUDIENCE_AD_ACCOUNTS).
type ShareCustomAudienceAdAccountsParams struct {
	// Replace: If true, the accounts in this call replace every account the audience is shared with now, so all others lose access.
	Replace *bool `json:"replace,omitzero"`
	// Adaccounts: Array of numeric ad account ID strings to share the audience with.
	Adaccounts []string `json:"adaccounts,omitzero"`
	// Permissions: Optional sharing-permissions string; usually omit unless you have the permission value required for this sharing setup.
	Permissions string `json:"permissions,omitzero"`
	// RelationshipType: Optional array of relationship-type strings; usually omit unless your sharing setup calls for them.
	RelationshipType []string `json:"relationship_type,omitzero"`
	// CustomAudienceID: Numeric ID of the custom audience.
	CustomAudienceID string `json:"custom_audience_id"`
}

// ShareCustomAudienceAdAccounts executes METAADS_SHARE_CUSTOM_AUDIENCE_AD_ACCOUNTS (Share Custom Audience Ad Accounts).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) ShareCustomAudienceAdAccounts(ctx context.Context, in ShareCustomAudienceAdAccountsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.CustomAudienceID) == "" {
		return ToolResult{}, nil, errors.New("metaads: custom_audience_id is required")
	}
	return c.execute(ctx, SlugShareCustomAudienceAdAccounts, in)
}

// SharePixelSharedAccountsParams holds input parameters for [Client.SharePixelSharedAccounts] (METAADS_SHARE_PIXEL_SHARED_ACCOUNTS).
type SharePixelSharedAccountsParams struct {
	// Business: Numeric ID of the existing business associated with the ad account being given the Pixel.
	Business string `json:"business"`
	// AccountID: Numeric ID of an existing ad account (without act_) to share the Pixel with.
	AccountID string `json:"account_id"`
	// AdsPixelID: Numeric ID of the pixel.
	AdsPixelID string `json:"ads_pixel_id"`
}

// SharePixelSharedAccounts executes METAADS_SHARE_PIXEL_SHARED_ACCOUNTS (Share Pixel Shared Accounts).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) SharePixelSharedAccounts(ctx context.Context, in SharePixelSharedAccountsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Business) == "" {
		return ToolResult{}, nil, errors.New("metaads: business is required")
	}
	if strings.TrimSpace(in.AccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: account_id is required")
	}
	if strings.TrimSpace(in.AdsPixelID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ads_pixel_id is required")
	}
	return c.execute(ctx, SlugSharePixelSharedAccounts, in)
}

// StartAsyncInsightsReportParams holds input parameters for [Client.StartAsyncInsightsReport] (METAADS_START_ASYNC_INSIGHTS_REPORT).
type StartAsyncInsightsReportParams struct {
	// Sort: Insight fields and directions used to sort report rows.
	Sort string `json:"sort,omitzero"`
	// Level: Aggregation level: account, campaign, adset, or ad.
	Level string `json:"level,omitzero"`
	// Limit: Maximum insight rows Meta should process for the report.
	Limit *int64 `json:"limit,omitzero"`
	// Fields: Insight metrics and dimensions to include.
	Fields string `json:"fields"`
	// Summary: Insight fields to aggregate in the report summary.
	Summary string `json:"summary,omitzero"`
	// Filtering: Provider-native Insights filters applied to the report.
	Filtering []json.RawMessage `json:"filtering,omitzero"`
	// ObjectID: Ad account ID with the act_ prefix, or numeric campaign, ad-set, or ad ID.
	ObjectID string `json:"object_id"`
	// Breakdowns: Insight breakdown dimensions, such as publisher_platform or country.
	Breakdowns string `json:"breakdowns,omitzero"`
	// TimeRange: One inclusive since/until date range, mutually exclusive with other date selectors.
	TimeRange json.RawMessage `json:"time_range,omitzero"`
	// DatePreset: Preset date window.
	DatePreset string `json:"date_preset,omitzero"`
	// ExportName: Name assigned to the exported report.
	ExportName string `json:"export_name,omitzero"`
	// GraphCache: Whether Meta may use its Graph cache for this report request.
	GraphCache *bool `json:"graph_cache,omitzero"`
	// TimeRanges: One or more since/until date ranges, mutually exclusive with other date selectors.
	TimeRanges []json.RawMessage `json:"time_ranges,omitzero"`
	// ExportFormat: Provider-supported export format for the asynchronous report.
	ExportFormat string `json:"export_format,omitzero"`
	// ExportColumns: Columns to include when Meta prepares an exported report.
	ExportColumns string `json:"export_columns,omitzero"`
	// TimeIncrement: Reporting bucket: an integer from 1 to 90 days, monthly, or all_days.
	TimeIncrement string `json:"time_increment,omitzero"`
	// DefaultSummary: Whether Meta should include its default summary fields.
	DefaultSummary *bool `json:"default_summary,omitzero"`
	// ProductIDLimit: Maximum product IDs included in product-level insight results.
	ProductIDLimit *int64 `json:"product_id_limit,omitzero"`
	// ActionBreakdowns: Action dimensions to break down, such as action_type or action_device.
	ActionBreakdowns string `json:"action_breakdowns,omitzero"`
	// ActionReportTime: Time basis for reporting actions: conversion, impression, lifetime, or mixed.
	ActionReportTime string `json:"action_report_time,omitzero"`
	// SummaryActionBreakdowns: Action dimensions to apply to summary metrics.
	SummaryActionBreakdowns string `json:"summary_action_breakdowns,omitzero"`
	// ActionAttributionWindows: Attribution windows for action metrics, such as 1d_view or 7d_click.
	ActionAttributionWindows string `json:"action_attribution_windows,omitzero"`
	// UseAccountAttributionSetting: Use the ad account attribution setting for the report.
	UseAccountAttributionSetting *bool `json:"use_account_attribution_setting,omitzero"`
	// UseUnifiedAttributionSetting: Use each reporting object's unified attribution setting.
	UseUnifiedAttributionSetting *bool `json:"use_unified_attribution_setting,omitzero"`
}

// StartAsyncInsightsReport executes METAADS_START_ASYNC_INSIGHTS_REPORT (Start Async Insights Report).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) StartAsyncInsightsReport(ctx context.Context, in StartAsyncInsightsReportParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Fields) == "" {
		return ToolResult{}, nil, errors.New("metaads: fields is required")
	}
	if strings.TrimSpace(in.ObjectID) == "" {
		return ToolResult{}, nil, errors.New("metaads: object_id is required")
	}
	return c.execute(ctx, SlugStartAsyncInsightsReport, in)
}

// SubmitAdAccountAsyncAdRequestSetsParams holds input parameters for [Client.SubmitAdAccountAsyncAdRequestSets] (METAADS_SUBMIT_AD_ACCOUNT_ASYNC_AD_REQUEST_SETS).
type SubmitAdAccountAsyncAdRequestSetsParams struct {
	// Name: Name of the request set.
	Name string `json:"name"`
	// AdSpecs: Specs for ads in the request set.
	AdSpecs []json.RawMessage `json:"ad_specs"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
	// NotificationURI: If notifications are enabled, specify the URL to send them.
	NotificationURI string `json:"notification_uri,omitzero"`
	// NotificationMode: OFF for no notifications, or ON_COMPLETE to be notified at notification_uri when the job finishes.
	NotificationMode string `json:"notification_mode,omitzero"`
}

// SubmitAdAccountAsyncAdRequestSets executes METAADS_SUBMIT_AD_ACCOUNT_ASYNC_AD_REQUEST_SETS (Submit Ad Account Async Ad Request Sets).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) SubmitAdAccountAsyncAdRequestSets(ctx context.Context, in SubmitAdAccountAsyncAdRequestSetsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("metaads: name is required")
	}
	if len(in.AdSpecs) == 0 {
		return ToolResult{}, nil, errors.New("metaads: ad_specs is required")
	}
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugSubmitAdAccountAsyncAdRequestSets, in)
}

// SubmitAdAccountAsyncBatchRequestsParams holds input parameters for [Client.SubmitAdAccountAsyncBatchRequests] (METAADS_SUBMIT_AD_ACCOUNT_ASYNC_BATCH_REQUESTS).
type SubmitAdAccountAsyncBatchRequestsParams struct {
	// Name: Name of the batch request for tracking purposes.
	Name string `json:"name"`
	// Adbatch: Array of requests, each {"name": string, "relative_url": Graph path, "body": URL-encoded parameter string}.
	Adbatch []json.RawMessage `json:"adbatch"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
}

// SubmitAdAccountAsyncBatchRequests executes METAADS_SUBMIT_AD_ACCOUNT_ASYNC_BATCH_REQUESTS (Submit Ad Account Async Batch Requests).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) SubmitAdAccountAsyncBatchRequests(ctx context.Context, in SubmitAdAccountAsyncBatchRequestsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("metaads: name is required")
	}
	if len(in.Adbatch) == 0 {
		return ToolResult{}, nil, errors.New("metaads: adbatch is required")
	}
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugSubmitAdAccountAsyncBatchRequests, in)
}

// SubmitBusinessAdReviewRequestsParams holds input parameters for [Client.SubmitBusinessAdReviewRequests] (METAADS_SUBMIT_BUSINESS_AD_REVIEW_REQUESTS).
type SubmitBusinessAdReviewRequestsParams struct {
	// App: Partner app ID. Meta's appeals guide marks this as required.
	App string `json:"app,omitzero"`
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
	// AdAccountIDs: IDs of the banned child ad accounts to appeal, at most 50 per call.
	AdAccountIDs []string `json:"ad_account_ids"`
}

// SubmitBusinessAdReviewRequests executes METAADS_SUBMIT_BUSINESS_AD_REVIEW_REQUESTS (Submit Business Ad Review Requests).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) SubmitBusinessAdReviewRequests(ctx context.Context, in SubmitBusinessAdReviewRequestsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	if in.AdAccountIDs == nil {
		return ToolResult{}, nil, errors.New("metaads: ad_account_ids is required")
	}
	return c.execute(ctx, SlugSubmitBusinessAdReviewRequests, in)
}

// SubmitBusinessAudienceNetworkReportParams holds input parameters for [Client.SubmitBusinessAudienceNetworkReport] (METAADS_SUBMIT_BUSINESS_AUDIENCE_NETWORK_REPORT).
type SubmitBusinessAudienceNetworkReportParams struct {
	// Limit: Default value: 20000.
	Limit *int64 `json:"limit,omitzero"`
	// Since: A unix timestamp or strtotime data value that indicates the start of the data range.
	Since string `json:"since,omitzero"`
	// Until: A unix timestamp or strtotime data value that indicates the end of the data range.
	Until string `json:"until,omitzero"`
	// Filters: Additional report filters as provider objects requiring field, operator, and values.
	Filters []string `json:"filters,omitzero"`
	// Metrics: Metrics to return.
	Metrics []string `json:"metrics"`
	// Breakdowns: Optional breakdowns for results.
	Breakdowns []string `json:"breakdowns,omitzero"`
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
	// OrderingType: Default value: DESCENDING.
	OrderingType string `json:"ordering_type,omitzero"`
	// OrderingColumn: Default value: TIME.
	OrderingColumn string `json:"ordering_column,omitzero"`
	// AggregationPeriod: Default value: DAY.
	AggregationPeriod string `json:"aggregation_period,omitzero"`
}

// SubmitBusinessAudienceNetworkReport executes METAADS_SUBMIT_BUSINESS_AUDIENCE_NETWORK_REPORT (Submit Business Audience Network Report).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) SubmitBusinessAudienceNetworkReport(ctx context.Context, in SubmitBusinessAudienceNetworkReportParams) (ToolResult, *composio.Response, error) {
	if in.Metrics == nil {
		return ToolResult{}, nil, errors.New("metaads: metrics is required")
	}
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	return c.execute(ctx, SlugSubmitBusinessAudienceNetworkReport, in)
}

// SubmitBusinessBMReviewRequestsParams holds input parameters for [Client.SubmitBusinessBMReviewRequests] (METAADS_SUBMIT_BUSINESS_BM_REVIEW_REQUESTS).
type SubmitBusinessBMReviewRequestsParams struct {
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
	// BusinessManagerIDs: Array of numeric Business Manager ID strings to submit for review.
	BusinessManagerIDs []string `json:"business_manager_ids"`
}

// SubmitBusinessBMReviewRequests executes METAADS_SUBMIT_BUSINESS_BM_REVIEW_REQUESTS (Submit Business Bm Review Requests).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) SubmitBusinessBMReviewRequests(ctx context.Context, in SubmitBusinessBMReviewRequestsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	if in.BusinessManagerIDs == nil {
		return ToolResult{}, nil, errors.New("metaads: business_manager_ids is required")
	}
	return c.execute(ctx, SlugSubmitBusinessBMReviewRequests, in)
}

// SubmitCatalogItemBatchParams holds input parameters for [Client.SubmitCatalogItemBatch] (METAADS_SUBMIT_CATALOG_ITEM_BATCH).
type SubmitCatalogItemBatchParams struct {
	// Version: Optional unsigned catalog item schema version.
	Version *int64 `json:"version,omitzero"`
	// Requests: One to 5,000 catalog item create, update, or delete requests.
	Requests []json.RawMessage `json:"requests"`
	// ItemType: Meta catalog item type shared by every request in this batch.
	ItemType string `json:"item_type"`
	// CatalogID: Numeric Meta product catalog ID.
	CatalogID string `json:"catalog_id"`
	// AllowUpsert: Whether Meta may create missing items for update requests.
	AllowUpsert *bool `json:"allow_upsert,omitzero"`
	// ItemSubType: Optional Meta product category subtype applied to this batch.
	ItemSubType string `json:"item_sub_type,omitzero"`
}

// SubmitCatalogItemBatch executes METAADS_SUBMIT_CATALOG_ITEM_BATCH (Submit Catalog Item Batch).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) SubmitCatalogItemBatch(ctx context.Context, in SubmitCatalogItemBatchParams) (ToolResult, *composio.Response, error) {
	if len(in.Requests) == 0 {
		return ToolResult{}, nil, errors.New("metaads: requests is required")
	}
	if strings.TrimSpace(in.ItemType) == "" {
		return ToolResult{}, nil, errors.New("metaads: item_type is required")
	}
	if strings.TrimSpace(in.CatalogID) == "" {
		return ToolResult{}, nil, errors.New("metaads: catalog_id is required")
	}
	return c.execute(ctx, SlugSubmitCatalogItemBatch, in)
}

// SubscribeAdAccountSubscribedAppsParams holds input parameters for [Client.SubscribeAdAccountSubscribedApps] (METAADS_SUBSCRIBE_AD_ACCOUNT_SUBSCRIBED_APPS).
type SubscribeAdAccountSubscribedAppsParams struct {
	// AppID: the id of app to be subscribed from ad account.
	AppID string `json:"app_id,omitzero"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
}

// SubscribeAdAccountSubscribedApps executes METAADS_SUBSCRIBE_AD_ACCOUNT_SUBSCRIBED_APPS (Subscribe Ad Account Subscribed Apps).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) SubscribeAdAccountSubscribedApps(ctx context.Context, in SubscribeAdAccountSubscribedAppsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugSubscribeAdAccountSubscribedApps, in)
}

// TranslateAdAccountValueRulesParams holds input parameters for [Client.TranslateAdAccountValueRules] (METAADS_TRANSLATE_AD_ACCOUNT_VALUE_RULES).
type TranslateAdAccountValueRulesParams struct {
	// Source: What to translate.
	Source json.RawMessage `json:"source"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
}

// TranslateAdAccountValueRules executes METAADS_TRANSLATE_AD_ACCOUNT_VALUE_RULES (Translate Ad Account Value Rules).
func (c *Client) TranslateAdAccountValueRules(ctx context.Context, in TranslateAdAccountValueRulesParams) (ToolResult, *composio.Response, error) {
	if raw := bytes.TrimSpace(in.Source); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("metaads: source is required")
	}
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugTranslateAdAccountValueRules, in)
}

// UnshareCustomAudienceAdAccountsParams holds input parameters for [Client.UnshareCustomAudienceAdAccounts] (METAADS_UNSHARE_CUSTOM_AUDIENCE_AD_ACCOUNTS).
type UnshareCustomAudienceAdAccountsParams struct {
	// Adaccounts: Array of numeric ad account ID strings to stop sharing with.
	Adaccounts []string `json:"adaccounts"`
	// CustomAudienceID: Numeric ID of the custom audience.
	CustomAudienceID string `json:"custom_audience_id"`
}

// UnshareCustomAudienceAdAccounts executes METAADS_UNSHARE_CUSTOM_AUDIENCE_AD_ACCOUNTS (Unshare Custom Audience Ad Accounts).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) UnshareCustomAudienceAdAccounts(ctx context.Context, in UnshareCustomAudienceAdAccountsParams) (ToolResult, *composio.Response, error) {
	if len(in.Adaccounts) == 0 {
		return ToolResult{}, nil, errors.New("metaads: adaccounts is required")
	}
	if strings.TrimSpace(in.CustomAudienceID) == "" {
		return ToolResult{}, nil, errors.New("metaads: custom_audience_id is required")
	}
	return c.execute(ctx, SlugUnshareCustomAudienceAdAccounts, in)
}

// UpdateAdAccountParams holds input parameters for [Client.UpdateAdAccount] (METAADS_UPDATE_AD_ACCOUNT).
type UpdateAdAccountParams struct {
	// Name: The name of the ad account.
	Name string `json:"name,omitzero"`
	// Partner: The ID of a Facebook Page or Facebook App.
	Partner string `json:"partner,omitzero"`
	// Currency: Three-letter account currency code, such as USD.
	Currency string `json:"currency,omitzero"`
	// SpendCap: The total amount that this account can spend, after which all campaigns will be paused, based on amount_spent.
	SpendCap *float64 `json:"spend_cap,omitzero"`
	// TimezoneID: Numeric Meta timezone ID from https://developers.facebook.com/docs/marketing-api/reference/ad-account/timezone-ids/, supplied as an...
	TimezoneID *int64 `json:"timezone_id,omitzero"`
	// MediaAgency: The ID of a Facebook Page or Facebook App.
	MediaAgency string `json:"media_agency,omitzero"`
	// TosAccepted: Terms-acceptance object.
	TosAccepted json.RawMessage `json:"tos_accepted,omitzero"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
	// BusinessInfo: Optional business-information object.
	BusinessInfo json.RawMessage `json:"business_info,omitzero"`
	// EndAdvertiser: Page alias, Page ID or App ID of the entity the ads promote.
	EndAdvertiser string `json:"end_advertiser,omitzero"`
	// AttributionSpec: Array of {"event_type": CLICK_THROUGH, VIEW_THROUGH or ENGAGED_VIDEO_VIEW, "window_days": integer}.
	AttributionSpec []json.RawMessage `json:"attribution_spec,omitzero"`
	// SpendCapAction: reset sets amount_spent back to 0, so the account can spend up to the cap again; delete removes the spend cap entirely.
	SpendCapAction string `json:"spend_cap_action,omitzero"`
	// DefaultDsaPayor: This is the default value for creating L2 targeting EU's payor.
	DefaultDsaPayor string `json:"default_dsa_payor,omitzero"`
	// ExistingCustomers: Optional list of existing-customer strings.
	ExistingCustomers []string `json:"existing_customers,omitzero"`
	// CustomAudienceInfo: Object with new_customer_tag, existing_customer_tag and audience_type_param_name: URL parameter settings for Advantage+ shopping ads.
	CustomAudienceInfo json.RawMessage `json:"custom_audience_info,omitzero"`
	// DefaultDsaBeneficiary: This is the default value for creating L2 targeting EU's beneficiary.
	DefaultDsaBeneficiary string `json:"default_dsa_beneficiary,omitzero"`
	// IsNotificationsEnabled: If notifications are enabled or not for this account.
	IsNotificationsEnabled *bool `json:"is_notifications_enabled,omitzero"`
	// AgencyClientDeclaration: Details of the agency advertising on behalf of this client account, if applicable.
	AgencyClientDeclaration json.RawMessage `json:"agency_client_declaration,omitzero"`
	// IsBaSkipDelayedEligible: Optional eligibility flag for skipping a delay.
	IsBaSkipDelayedEligible *bool `json:"is_ba_skip_delayed_eligible,omitzero"`
	// ConfirmIrreversibleChanges: Set true only after the owner approves.
	ConfirmIrreversibleChanges *bool `json:"confirm_irreversible_changes,omitzero"`
}

// UpdateAdAccount executes METAADS_UPDATE_AD_ACCOUNT (Update Ad Account).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) UpdateAdAccount(ctx context.Context, in UpdateAdAccountParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugUpdateAdAccount, in)
}

// UpdateAdAccountBrandSafetyFiltersParams holds input parameters for [Client.UpdateAdAccountBrandSafetyFilters] (METAADS_UPDATE_AD_ACCOUNT_BRAND_SAFETY_CONTENT_FILTER_LEVELS).
type UpdateAdAccountBrandSafetyFiltersParams struct {
	// BusinessID: Optional business ID string for the filter update; usually omit unless required by your business setup.
	BusinessID string `json:"business_id,omitzero"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
	// BrandSafetyContentFilterLevels: Array of Meta brand-safety filter setting names to apply to the ad account; choose listed values approved by the account owner.
	BrandSafetyContentFilterLevels []string `json:"brand_safety_content_filter_levels"`
}

// UpdateAdAccountBrandSafetyFilters executes METAADS_UPDATE_AD_ACCOUNT_BRAND_SAFETY_CONTENT_FILTER_LEVELS (Update Ad Account Brand Safety Content Filter Levels).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateAdAccountBrandSafetyFilters(ctx context.Context, in UpdateAdAccountBrandSafetyFiltersParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	if in.BrandSafetyContentFilterLevels == nil {
		return ToolResult{}, nil, errors.New("metaads: brand_safety_content_filter_levels is required")
	}
	return c.execute(ctx, SlugUpdateAdAccountBrandSafetyFilters, in)
}

// UpdateAdAccountControlsParams holds input parameters for [Client.UpdateAdAccountControls] (METAADS_UPDATE_AD_ACCOUNT_ACCOUNT_CONTROLS).
type UpdateAdAccountControlsParams struct {
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
	// AudienceControls: Object with optional age_min, geo_locations, excluded_geo_locations and exclusions.
	AudienceControls json.RawMessage `json:"audience_controls"`
	// PlacementControls: Provider placement-controls object with placement_exclusions, an array of publisher_platform_position strings; all other placements...
	PlacementControls json.RawMessage `json:"placement_controls,omitzero"`
	// PlacementControlsPerObjective: Optional per-objective placement controls; usually omit.
	PlacementControlsPerObjective json.RawMessage `json:"placement_controls_per_objective,omitzero"`
}

// UpdateAdAccountControls executes METAADS_UPDATE_AD_ACCOUNT_ACCOUNT_CONTROLS (Update Ad Account Account Controls).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateAdAccountControls(ctx context.Context, in UpdateAdAccountControlsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	if raw := bytes.TrimSpace(in.AudienceControls); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("metaads: audience_controls is required")
	}
	return c.execute(ctx, SlugUpdateAdAccountControls, in)
}

// UpdateAdAccountTrackingParams holds input parameters for [Client.UpdateAdAccountTracking] (METAADS_UPDATE_AD_ACCOUNT_TRACKING).
type UpdateAdAccountTrackingParams struct {
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
	// TrackingSpecs: Meta tracking specification object to add at ad-account level.
	TrackingSpecs json.RawMessage `json:"tracking_specs"`
}

// UpdateAdAccountTracking executes METAADS_UPDATE_AD_ACCOUNT_TRACKING (Update Ad Account Tracking).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateAdAccountTracking(ctx context.Context, in UpdateAdAccountTrackingParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	if raw := bytes.TrimSpace(in.TrackingSpecs); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("metaads: tracking_specs is required")
	}
	return c.execute(ctx, SlugUpdateAdAccountTracking, in)
}

// UpdateAdCreativeParams holds input parameters for [Client.UpdateAdCreative] (METAADS_UPDATE_AD_CREATIVE).
type UpdateAdCreativeParams struct {
	// Name: New name for the ad creative.
	Name string `json:"name,omitzero"`
	// Status: New status for the ad creative.
	Status string `json:"status,omitzero"`
	// CreativeID: The ID of the ad creative to update.
	CreativeID string `json:"creative_id"`
}

// UpdateAdCreative executes METAADS_UPDATE_AD_CREATIVE (Update Ad Creative).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateAdCreative(ctx context.Context, in UpdateAdCreativeParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.CreativeID) == "" {
		return ToolResult{}, nil, errors.New("metaads: creative_id is required")
	}
	return c.execute(ctx, SlugUpdateAdCreative, in)
}

// UpdateAdSetTargetingParams holds input parameters for [Client.UpdateAdSetTargeting] (METAADS_UPDATE_AD_SET_TARGETING).
type UpdateAdSetTargetingParams struct {
	// AdSetID: Numeric ID of the existing Meta Ad Set to update.
	AdSetID string `json:"ad_set_id"`
	// Targeting: Nonempty provider-native targeting specification that replaces the Ad Set's current targeting.
	Targeting json.RawMessage `json:"targeting"`
}

// UpdateAdSetTargeting executes METAADS_UPDATE_AD_SET_TARGETING (Update Ad Set Targeting).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateAdSetTargeting(ctx context.Context, in UpdateAdSetTargetingParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdSetID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_set_id is required")
	}
	if raw := bytes.TrimSpace(in.Targeting); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("metaads: targeting is required")
	}
	return c.execute(ctx, SlugUpdateAdSetTargeting, in)
}

// UpdateAdStudyParams holds input parameters for [Client.UpdateAdStudy] (METAADS_UPDATE_AD_STUDY).
type UpdateAdStudyParams struct {
	// Name: Updated study name.
	Name string `json:"name,omitzero"`
	// Type: Updated Meta ad-study type.
	Type string `json:"type,omitzero"`
	// Cells: Replacement study cells and the ad entities assigned to each cell.
	Cells []json.RawMessage `json:"cells,omitzero"`
	// Viewers: Numeric Meta user IDs allowed to view the study.
	Viewers []string `json:"viewers,omitzero"`
	// EndTime: Unix timestamp when the study ends.
	EndTime *int64 `json:"end_time,omitzero"`
	// StudyID: Numeric Meta ad-study ID.
	StudyID string `json:"study_id"`
	// Objectives: Updated objective definitions for the study.
	Objectives []json.RawMessage `json:"objectives,omitzero"`
	// StartTime: Unix timestamp when the study starts.
	StartTime *int64 `json:"start_time,omitzero"`
	// Description: Updated study description.
	Description string `json:"description,omitzero"`
	// ClientBusiness: Client business ID associated with the study.
	ClientBusiness string `json:"client_business,omitzero"`
	// ConfidenceLevel: Confidence level to use when evaluating the study.
	ConfidenceLevel *float64 `json:"confidence_level,omitzero"`
	// CooldownStartTime: Unix timestamp when the study cooldown starts.
	CooldownStartTime *int64 `json:"cooldown_start_time,omitzero"`
	// CreativeTestConfig: Creative-test configuration for the study.
	CreativeTestConfig json.RawMessage `json:"creative_test_config,omitzero"`
	// ObservationEndTime: Unix timestamp when post-study observation ends.
	ObservationEndTime *int64 `json:"observation_end_time,omitzero"`
}

// UpdateAdStudy executes METAADS_UPDATE_AD_STUDY (Update Ad Study).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateAdStudy(ctx context.Context, in UpdateAdStudyParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.StudyID) == "" {
		return ToolResult{}, nil, errors.New("metaads: study_id is required")
	}
	return c.execute(ctx, SlugUpdateAdStudy, in)
}

// UpdateAdVideoParams holds input parameters for [Client.UpdateAdVideo] (METAADS_UPDATE_AD_VIDEO).
type UpdateAdVideoParams struct {
	// Name: New name for the video, as text.
	Name string `json:"name,omitzero"`
	// Tags: Optional array of video tag strings.
	Tags []string `json:"tags,omitzero"`
	// Target: Optional video target string.
	Target string `json:"target,omitzero"`
	// Privacy: Video privacy setting as a string.
	Privacy string `json:"privacy,omitzero"`
	// AdBreaks: Ad-break time offsets in milliseconds, as a JSON array of integers, not configuration objects.
	AdBreaks []int64 `json:"ad_breaks,omitzero"`
	// Published: Whether the video is published.
	Published *bool `json:"published,omitzero"`
	// Embeddable: Whether the video can be embedded on other websites.
	Embeddable *bool `json:"embeddable,omitzero"`
	// Expiration: Video expiration settings as an object.
	Expiration json.RawMessage `json:"expiration,omitzero"`
	// ExpireNow: Whether to expire the video immediately, removing it from normal viewing.
	ExpireNow *bool `json:"expire_now,omitzero"`
	// SponsorID: ID of an existing video sponsor.
	SponsorID string `json:"sponsor_id,omitzero"`
	// AdVideoID: Numeric ID of the ad video.
	AdVideoID string `json:"ad_video_id"`
	// Description: New description text for the video.
	Description string `json:"description,omitzero"`
	// ContentTags: Optional array of video content-tag strings.
	ContentTags []string `json:"content_tags,omitzero"`
	// CustomLabels: Optional array of custom label strings for the video.
	CustomLabels []string `json:"custom_labels,omitzero"`
	// BackdatedTime: Time to display for a backdated video.
	BackdatedTime string `json:"backdated_time,omitzero"`
	// CallToAction: Call-to-action object for the video.
	CallToAction json.RawMessage `json:"call_to_action,omitzero"`
	// SocialActions: Optional flag controlling video social actions.
	SocialActions *bool `json:"social_actions,omitzero"`
	// ContentCategory: Topic category for the video; choose one supported category value.
	ContentCategory string `json:"content_category,omitzero"`
	// UniversalVideoID: Existing universal video identifier.
	UniversalVideoID string `json:"universal_video_id,omitzero"`
	// ConfirmPublication: Set true only after the user approves publishing or scheduling.
	ConfirmPublication *bool `json:"confirm_publication,omitzero"`
	// DirectShareStatus: Optional direct-sharing status code.
	DirectShareStatus *int64 `json:"direct_share_status,omitzero"`
	// IncrementPlayCount: Optional flag to increment the video's play count.
	IncrementPlayCount *bool `json:"increment_play_count,omitzero"`
	// PublishToNewsFeed: Whether to publish the video to the news feed.
	PublishToNewsFeed *bool `json:"publish_to_news_feed,omitzero"`
	// SponsorRelationship: Optional sponsor-relationship code.
	SponsorRelationship *int64 `json:"sponsor_relationship,omitzero"`
	// AllowBmCrossposting: Whether to allow crossposting through Business Manager.
	AllowBmCrossposting *bool `json:"allow_bm_crossposting,omitzero"`
	// PublishToVideosTab: Whether to publish the video to the Page's videos tab.
	PublishToVideosTab *bool `json:"publish_to_videos_tab,omitzero"`
	// PreferredThumbnailID: ID of an existing thumbnail to use for this video, from thumbnails[].id in METAADS_LIST_VIDEO_THUMBNAILS when present.
	PreferredThumbnailID string `json:"preferred_thumbnail_id,omitzero"`
	// ScheduledPublishTime: Scheduled publication time as a nonnegative integer.
	ScheduledPublishTime *int64 `json:"scheduled_publish_time,omitzero"`
	// BackdatedTimeGranularity: Precision of backdated_time: year, month, day, hour or min; none disables a granularity setting.
	BackdatedTimeGranularity string `json:"backdated_time_granularity,omitzero"`
	// AllowCrosspostingForPages: Array of Page crossposting settings.
	AllowCrosspostingForPages []json.RawMessage `json:"allow_crossposting_for_pages,omitzero"`
}

// UpdateAdVideo executes METAADS_UPDATE_AD_VIDEO (Update Ad Video).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateAdVideo(ctx context.Context, in UpdateAdVideoParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdVideoID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_video_id is required")
	}
	return c.execute(ctx, SlugUpdateAdVideo, in)
}

// UpdateBusinessParams holds input parameters for [Client.UpdateBusiness] (METAADS_UPDATE_BUSINESS).
type UpdateBusinessParams struct {
	// Name: Business's name.
	Name string `json:"name,omitzero"`
	// Vertical: Vertical type of the business.
	Vertical string `json:"vertical,omitzero"`
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
	// EntryPoint: Optional entry point label for the request; usually omit.
	EntryPoint string `json:"entry_point,omitzero"`
	// TimezoneID: Timezone id of this business.
	TimezoneID *int64 `json:"timezone_id,omitzero"`
	// PrimaryPage: Primary page of this business.
	PrimaryPage string `json:"primary_page,omitzero"`
	// TwoFactorType: Two-factor type of the business.
	TwoFactorType string `json:"two_factor_type,omitzero"`
}

// UpdateBusiness executes METAADS_UPDATE_BUSINESS (Update Business).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateBusiness(ctx context.Context, in UpdateBusinessParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	return c.execute(ctx, SlugUpdateBusiness, in)
}

// UpdateBusinessCPASBusinessSetupConfigParams holds input parameters for [Client.UpdateBusinessCPASBusinessSetupConfig] (METAADS_UPDATE_BUSINESS_CPAS_BUSINESS_SETUP_CONFIG).
type UpdateBusinessCPASBusinessSetupConfigParams struct {
	// AdAccounts: Array of existing ad account IDs for collaborative-ad setup.
	AdAccounts []string `json:"ad_accounts,omitzero"`
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
	// AcceptedCollabAdsTos: Set true to accept collaborative-ad terms for the business.
	AcceptedCollabAdsTos *bool `json:"accepted_collab_ads_tos,omitzero"`
	// ConfirmTermsAcceptance: Set true only after the business owner approves.
	ConfirmTermsAcceptance *bool `json:"confirm_terms_acceptance,omitzero"`
	// BusinessCapabilitiesStatus: Optional business-capability status object.
	BusinessCapabilitiesStatus json.RawMessage `json:"business_capabilities_status,omitzero"`
	// CapabilitiesComplianceStatus: Optional capability-compliance status object.
	CapabilitiesComplianceStatus json.RawMessage `json:"capabilities_compliance_status,omitzero"`
}

// UpdateBusinessCPASBusinessSetupConfig executes METAADS_UPDATE_BUSINESS_CPAS_BUSINESS_SETUP_CONFIG (Update Business Cpas Business Setup Config).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) UpdateBusinessCPASBusinessSetupConfig(ctx context.Context, in UpdateBusinessCPASBusinessSetupConfigParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	return c.execute(ctx, SlugUpdateBusinessCPASBusinessSetupConfig, in)
}

// UpdateBusinessManagedPartnerBusinessSetupParams holds input parameters for [Client.UpdateBusinessManagedPartnerBusinessSetup] (METAADS_UPDATE_BUSINESS_MANAGED_PARTNER_BUSINESS_SETUP).
type UpdateBusinessManagedPartnerBusinessSetupParams struct {
	// Template: Optional list of partner-setup template objects; Meta does not document their member format; usually omit.
	Template []json.RawMessage `json:"template,omitzero"`
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
	// ActivePageID: Optional numeric identifier of the existing Facebook Page to select for the managed partner setup.
	ActivePageID string `json:"active_page_id,omitzero"`
	// ActiveAdAccountID: Optional existing ad account identifier to select for the managed partner setup; Meta does not document whether act_ is accepted here;...
	ActiveAdAccountID string `json:"active_ad_account_id,omitzero"`
	// SellerEmailAddress: Optional contact email address for the seller in the managed partner setup.
	SellerEmailAddress string `json:"seller_email_address,omitzero"`
	// PartnerFacebookPageURL: Optional URL of the partner's Facebook Page, not its numeric Page ID.
	PartnerFacebookPageURL string `json:"partner_facebook_page_url,omitzero"`
	// SellerExternalWebsiteURL: Optional URL of the seller's external business website.
	SellerExternalWebsiteURL string `json:"seller_external_website_url,omitzero"`
	// PartnerRegistrationCountries: Optional list of countries where the partner is registered; Meta does not document the country value format here; usually omit.
	PartnerRegistrationCountries []string `json:"partner_registration_countries,omitzero"`
}

// UpdateBusinessManagedPartnerBusinessSetup executes METAADS_UPDATE_BUSINESS_MANAGED_PARTNER_BUSINESS_SETUP (Update Business Managed Partner Business Setup).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateBusinessManagedPartnerBusinessSetup(ctx context.Context, in UpdateBusinessManagedPartnerBusinessSetupParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	return c.execute(ctx, SlugUpdateBusinessManagedPartnerBusinessSetup, in)
}

// UpdateBusinessPartnerPremiumOptionsParams holds input parameters for [Client.UpdateBusinessPartnerPremiumOptions] (METAADS_UPDATE_BUSINESS_PARTNER_PREMIUM_OPTIONS).
type UpdateBusinessPartnerPremiumOptionsParams struct {
	// VendorID: Optional vendor identifier string from the retailer/partner setup.
	VendorID string `json:"vendor_id,omitzero"`
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
	// CatalogSegmentID: Optional catalog segment ID string.
	CatalogSegmentID string `json:"catalog_segment_id,omitzero"`
	// PartnerBusinessID: Meta business ID string of the partner whose premium options are being configured; not the retailer's business_id.
	PartnerBusinessID string `json:"partner_business_id"`
	// EnableBasketInsight: Boolean setting for basket insights in the retailer/partner configuration.
	EnableBasketInsight bool `json:"enable_basket_insight"`
	// ConfirmPartnerChange: Explicit authorization to change this retailer/partner data-sharing configuration.
	ConfirmPartnerChange bool `json:"confirm_partner_change"`
	// RetailerCustomAudienceConfig: Retailer custom-audience configuration as a JSON object.
	RetailerCustomAudienceConfig json.RawMessage `json:"retailer_custom_audience_config"`
	// EnableExtendedAudienceRetargeting: Boolean setting for extended audience retargeting in the retailer/partner configuration.
	EnableExtendedAudienceRetargeting bool `json:"enable_extended_audience_retargeting"`
}

// UpdateBusinessPartnerPremiumOptions executes METAADS_UPDATE_BUSINESS_PARTNER_PREMIUM_OPTIONS (Update Business Partner Premium Options).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateBusinessPartnerPremiumOptions(ctx context.Context, in UpdateBusinessPartnerPremiumOptionsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	if strings.TrimSpace(in.PartnerBusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: partner_business_id is required")
	}
	if raw := bytes.TrimSpace(in.RetailerCustomAudienceConfig); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("metaads: retailer_custom_audience_config is required")
	}
	return c.execute(ctx, SlugUpdateBusinessPartnerPremiumOptions, in)
}

// UpdateBusinessUserParams holds input parameters for [Client.UpdateBusinessUser] (METAADS_UPDATE_BUSINESS_USER).
type UpdateBusinessUserParams struct {
	// Role: The role of the user at this business, such as ADMIN and so on.
	Role string `json:"role,omitzero"`
	// Email: The email of the user at this business.
	Email string `json:"email,omitzero"`
	// Tasks: Array of supported business-user tasks to assign.
	Tasks []string `json:"tasks,omitzero"`
	// Title: Job title for the business user, as text.
	Title string `json:"title,omitzero"`
	// LastName: Last name for this business user.
	LastName string `json:"last_name,omitzero"`
	// FirstName: First name for this business user.
	FirstName string `json:"first_name,omitzero"`
	// PendingEmail: New email address pending verification for this business user.
	PendingEmail string `json:"pending_email,omitzero"`
	// BusinessUserID: Numeric ID of the business user.
	BusinessUserID string `json:"business_user_id"`
	// ClearPendingEmail: Whether to clear the business user's pending email address.
	ClearPendingEmail *bool `json:"clear_pending_email,omitzero"`
	// SkipVerificationEmail: Whether to skip sending the verification email.
	SkipVerificationEmail *bool `json:"skip_verification_email,omitzero"`
}

// UpdateBusinessUser executes METAADS_UPDATE_BUSINESS_USER (Update Business User).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateBusinessUser(ctx context.Context, in UpdateBusinessUserParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessUserID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_user_id is required")
	}
	return c.execute(ctx, SlugUpdateBusinessUser, in)
}

// UpdateCampaignParams holds input parameters for [Client.UpdateCampaign] (METAADS_UPDATE_CAMPAIGN).
type UpdateCampaignParams struct {
	// Name: New name for the campaign.
	Name string `json:"name,omitzero"`
	// Status: Updated status of the campaign.
	Status string `json:"status,omitzero"`
	// SpendCap: Updated spend cap for the campaign in account currency (minimum value $100 USD).
	SpendCap *float64 `json:"spend_cap,omitzero"`
	// CampaignID: ID of the campaign to update.
	CampaignID string `json:"campaign_id"`
	// BidStrategy: Updated bidding strategy for the campaign.
	BidStrategy string `json:"bid_strategy,omitzero"`
	// DailyBudget: Updated average daily budget in account currency.
	DailyBudget *float64 `json:"daily_budget,omitzero"`
	// LifetimeBudget: Updated lifetime budget limit in account currency.
	LifetimeBudget *float64 `json:"lifetime_budget,omitzero"`
	// SpecialAdCategories: Updated list of special ad categories that apply to this campaign.
	SpecialAdCategories []string `json:"special_ad_categories,omitzero"`
}

// UpdateCampaign executes METAADS_UPDATE_CAMPAIGN (Update Campaign).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateCampaign(ctx context.Context, in UpdateCampaignParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.CampaignID) == "" {
		return ToolResult{}, nil, errors.New("metaads: campaign_id is required")
	}
	return c.execute(ctx, SlugUpdateCampaign, in)
}

// UpdateCustomAudienceParams holds input parameters for [Client.UpdateCustomAudience] (METAADS_UPDATE_CUSTOM_AUDIENCE).
type UpdateCustomAudienceParams struct {
	// Name: The name of this custom audience.
	Name string `json:"name,omitzero"`
	// Rule: Audience rule to be applied on the referrer URL.
	Rule string `json:"rule,omitzero"`
	// Tags: Optional audience tag strings; Meta does not document their value format or effect for this operation; usually omit.
	Tags []string `json:"tags,omitzero"`
	// Countries: Optional country setting for the audience; Meta does not document this string's value format for audience updates; usually omit.
	Countries string `json:"countries,omitzero"`
	// Exclusions: Array of audience exclusion rule objects.
	Exclusions []json.RawMessage `json:"exclusions,omitzero"`
	// Inclusions: Array of audience inclusion rule objects.
	Inclusions []json.RawMessage `json:"inclusions,omitzero"`
	// Description: The description for this custom audience.
	Description string `json:"description,omitzero"`
	// ContentType: Specifies a mandatory content type for claim_objective: TRAVEL, AUTO_OFFER, HOME_LISTING, VEHICLE.
	ContentType string `json:"content_type,omitzero"`
	// OptOutLink: Your opt-out URL so people can choose not to be targeted.
	OptOutLink string `json:"opt_out_link,omitzero"`
	// EventSources: Event sources the audience is built from: objects with id and type (APP, OFFLINE_EVENTS, PAGE or PIXEL).
	EventSources []json.RawMessage `json:"event_sources,omitzero"`
	// LookalikeSpec: Specification for creating a lookalike audience.
	LookalikeSpec string `json:"lookalike_spec,omitzero"`
	// ProductSetID: The Product Set to target with this audience.
	ProductSetID string `json:"product_set_id,omitzero"`
	// RetentionDays: Number of days to retain audience members.
	RetentionDays *int64 `json:"retention_days,omitzero"`
	// AllowedDomains: A list of domains that the audience is restricted to.
	AllowedDomains []string `json:"allowed_domains,omitzero"`
	// AudienceLabels: Audience lifecycle or customer-segment labels, such as CART_ABANDONERS, RECENT_PURCHASERS or HIGH_VALUE_CUSTOMERS.
	AudienceLabels []string `json:"audience_labels,omitzero"`
	// ClaimObjective: Specifies the objective of audiences with subtype=CLAIM.
	ClaimObjective string `json:"claim_objective,omitzero"`
	// RuleAggregation: Optional aggregation applied over the audience rule, such as count or sum; Meta does not document the full expression format; usually omit.
	RuleAggregation string `json:"rule_aggregation,omitzero"`
	// UseForProducts: Meta products in which the audience is intended to be used: ADS, MARKETING_MESSAGES or both.
	UseForProducts []string `json:"use_for_products,omitzero"`
	// UseInCampaigns: Optional campaign-use setting for the audience; Meta does not document its eligibility effects here; usually omit.
	UseInCampaigns *bool `json:"use_in_campaigns,omitzero"`
	// ActingAccountID: Optional numeric ad account identifier used to act on this audience, without act_; Meta does not document further account-selection...
	ActingAccountID string `json:"acting_account_id,omitzero"`
	// CustomAudienceID: Numeric ID of the custom audience.
	CustomAudienceID string `json:"custom_audience_id"`
	// EventSourceGroup: ID of the event source group the audience is built from.
	EventSourceGroup string `json:"event_source_group,omitzero"`
	// InclusionOperator: Operator combining audience inclusion rules; sent as Meta's inclusionOperator.
	InclusionOperator string `json:"inclusion_operator,omitzero"`
	// ParentAudienceID: Optional existing parent audience identifier; Meta does not document parent-child update rules here; usually omit.
	ParentAudienceID string `json:"parent_audience_id,omitzero"`
	// RevSharePolicyID: Optional existing revenue-sharing policy identifier; Meta does not document its use for audience updates; usually omit.
	RevSharePolicyID string `json:"rev_share_policy_id,omitzero"`
	// CustomerFileSource: Source of customer information in the uploaded file.
	CustomerFileSource string `json:"customer_file_source,omitzero"`
	// EnableFetchOrCreate: Optional fetch-or-create flag meant for audience creation.
	EnableFetchOrCreate *bool `json:"enable_fetch_or_create,omitzero"`
}

// UpdateCustomAudience executes METAADS_UPDATE_CUSTOM_AUDIENCE (Update Custom Audience).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateCustomAudience(ctx context.Context, in UpdateCustomAudienceParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.CustomAudienceID) == "" {
		return ToolResult{}, nil, errors.New("metaads: custom_audience_id is required")
	}
	return c.execute(ctx, SlugUpdateCustomAudience, in)
}

// UpdateCustomConversionParams holds input parameters for [Client.UpdateCustomConversion] (METAADS_UPDATE_CUSTOM_CONVERSION).
type UpdateCustomConversionParams struct {
	// Name: New display name for the custom conversion.
	Name string `json:"name,omitzero"`
	// Description: New descriptive text for the custom conversion.
	Description string `json:"description,omitzero"`
	// CustomConversionID: Numeric ID of the custom conversion.
	CustomConversionID string `json:"custom_conversion_id"`
	// DefaultConversionValue: Default value to assign to a conversion, as a number.
	DefaultConversionValue *float64 `json:"default_conversion_value,omitzero"`
}

// UpdateCustomConversion executes METAADS_UPDATE_CUSTOM_CONVERSION (Update Custom Conversion).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdateCustomConversion(ctx context.Context, in UpdateCustomConversionParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.CustomConversionID) == "" {
		return ToolResult{}, nil, errors.New("metaads: custom_conversion_id is required")
	}
	return c.execute(ctx, SlugUpdateCustomConversion, in)
}

// UpdateLeadFormParams holds input parameters for [Client.UpdateLeadForm] (METAADS_UPDATE_LEAD_FORM).
type UpdateLeadFormParams struct {
	// Status: Desired form state: ACTIVE, ARCHIVED, DELETED or DRAFT.
	Status string `json:"status,omitzero"`
	// LeadgenFormID: Numeric ID of the lead form.
	LeadgenFormID string `json:"leadgen_form_id"`
}

// UpdateLeadForm executes METAADS_UPDATE_LEAD_FORM (Update Lead Form).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) UpdateLeadForm(ctx context.Context, in UpdateLeadFormParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.LeadgenFormID) == "" {
		return ToolResult{}, nil, errors.New("metaads: leadgen_form_id is required")
	}
	return c.execute(ctx, SlugUpdateLeadForm, in)
}

// UpdatePixelParams holds input parameters for [Client.UpdatePixel] (METAADS_UPDATE_PIXEL).
type UpdatePixelParams struct {
	// Name: Name of the pixel.
	Name string `json:"name,omitzero"`
	// AdsPixelID: Numeric ID of the pixel.
	AdsPixelID string `json:"ads_pixel_id"`
	// DataUseSetting: Setting to capture how pixel data should be used.
	DataUseSetting string `json:"data_use_setting,omitzero"`
	// AutomaticMatchingFields: Advanced matching fields for which automatic advanced matching should be enabled.
	AutomaticMatchingFields []string `json:"automatic_matching_fields,omitzero"`
	// EnableAutomaticMatching: Enable automatic advanced matching for the pixel for identity matching purposes.
	EnableAutomaticMatching *bool `json:"enable_automatic_matching,omitzero"`
	// FirstPartyCookieStatus: First party cookie status to indicate whether first party cookies can be set for this pixel.
	FirstPartyCookieStatus string `json:"first_party_cookie_status,omitzero"`
	// ServerEventsBusinessIDs: Optional list of existing business IDs for the Pixel's server-events configuration; Meta does not document whether this replaces the...
	ServerEventsBusinessIDs []json.RawMessage `json:"server_events_business_ids,omitzero"`
	// ServerEventsBusinessIDsAdd: Optional existing business IDs to add to the Pixel's server-events configuration; Meta does not document the resulting access privileges...
	ServerEventsBusinessIDsAdd []json.RawMessage `json:"server_events_business_ids_add,omitzero"`
	// ServerEventsBusinessIDsRemove: Optional existing business IDs to remove from the Pixel's server-events configuration; Meta does not document the resulting access...
	ServerEventsBusinessIDsRemove []json.RawMessage `json:"server_events_business_ids_remove,omitzero"`
}

// UpdatePixel executes METAADS_UPDATE_PIXEL (Update Pixel).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdatePixel(ctx context.Context, in UpdatePixelParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdsPixelID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ads_pixel_id is required")
	}
	return c.execute(ctx, SlugUpdatePixel, in)
}

// UpdatePixelAHPConfigsParams holds input parameters for [Client.UpdatePixelAHPConfigs] (METAADS_UPDATE_PIXEL_AHP_CONFIGS).
type UpdatePixelAHPConfigsParams struct {
	// AdsPixelID: Numeric ID of the pixel.
	AdsPixelID string `json:"ads_pixel_id"`
	// ApplinkAutosetup: Boolean setting for app-link automatic setup on the Pixel.
	ApplinkAutosetup bool `json:"applink_autosetup"`
}

// UpdatePixelAHPConfigs executes METAADS_UPDATE_PIXEL_AHP_CONFIGS (Update Pixel Ahp Configs).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpdatePixelAHPConfigs(ctx context.Context, in UpdatePixelAHPConfigsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdsPixelID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ads_pixel_id is required")
	}
	return c.execute(ctx, SlugUpdatePixelAHPConfigs, in)
}

// UploadAdImageParams holds input parameters for [Client.UploadAdImage] (METAADS_UPLOAD_AD_IMAGE).
type UploadAdImageParams struct {
	// Image: Image to upload. Provide it through this action's file input; the file's name, media type, and bytes are sent to Meta.
	Image json.RawMessage `json:"image"`
	// AdAccountID: ID of the ad account to upload the image to.
	AdAccountID string `json:"ad_account_id"`
}

// UploadAdImage executes METAADS_UPLOAD_AD_IMAGE (Upload Ad Image).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UploadAdImage(ctx context.Context, in UploadAdImageParams) (ToolResult, *composio.Response, error) {
	if raw := bytes.TrimSpace(in.Image); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("metaads: image is required")
	}
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugUploadAdImage, in)
}

// UploadAdVideoCaptionsParams holds input parameters for [Client.UploadAdVideoCaptions] (METAADS_UPLOAD_AD_VIDEO_CAPTIONS).
type UploadAdVideoCaptionsParams struct {
	// AdVideoID: Numeric ID of the ad video.
	AdVideoID string `json:"ad_video_id"`
	// CaptionsFile: SubRip (.srt) caption file.
	CaptionsFile json.RawMessage `json:"captions_file,omitzero"`
	// DefaultLocale: Default caption locale code, such as en_US.
	DefaultLocale string `json:"default_locale,omitzero"`
	// LocalesToDelete: Array of caption locale codes to delete, such as [en_US].
	LocalesToDelete []json.RawMessage `json:"locales_to_delete,omitzero"`
}

// UploadAdVideoCaptions executes METAADS_UPLOAD_AD_VIDEO_CAPTIONS (Upload Ad Video Captions).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *Client) UploadAdVideoCaptions(ctx context.Context, in UploadAdVideoCaptionsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdVideoID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_video_id is required")
	}
	return c.execute(ctx, SlugUploadAdVideoCaptions, in)
}

// UploadAdVideoThumbnailsParams holds input parameters for [Client.UploadAdVideoThumbnails] (METAADS_UPLOAD_AD_VIDEO_THUMBNAILS).
type UploadAdVideoThumbnailsParams struct {
	// Source: Thumbnail image file to upload.
	Source json.RawMessage `json:"source"`
	// PageID: Numeric ID of the Page owning the video.
	PageID string `json:"page_id"`
	// AdVideoID: Numeric ID of the ad video.
	AdVideoID string `json:"ad_video_id"`
	// IsPreferred: If true, select the uploaded image as the video's preferred thumbnail.
	IsPreferred *bool `json:"is_preferred,omitzero"`
}

// UploadAdVideoThumbnails executes METAADS_UPLOAD_AD_VIDEO_THUMBNAILS (Upload Ad Video Thumbnails).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UploadAdVideoThumbnails(ctx context.Context, in UploadAdVideoThumbnailsParams) (ToolResult, *composio.Response, error) {
	if raw := bytes.TrimSpace(in.Source); len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ToolResult{}, nil, errors.New("metaads: source is required")
	}
	if strings.TrimSpace(in.PageID) == "" {
		return ToolResult{}, nil, errors.New("metaads: page_id is required")
	}
	if strings.TrimSpace(in.AdVideoID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_video_id is required")
	}
	return c.execute(ctx, SlugUploadAdVideoThumbnails, in)
}

// UploadBusinessImagesParams holds input parameters for [Client.UploadBusinessImages] (METAADS_UPLOAD_BUSINESS_IMAGES).
type UploadBusinessImagesParams struct {
	// Name: Display name to assign to the uploaded business image.
	Name string `json:"name,omitzero"`
	// Bytes: Base64-encoded image content.
	Bytes string `json:"bytes,omitzero"`
	// Image: Image file to upload.
	Image json.RawMessage `json:"image,omitzero"`
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
	// CreativeFolderID: Creative folder ID for the uploaded image, returned by METAADS_CREATE_BUSINESS_CREATIVE_FOLDERS.
	CreativeFolderID string `json:"creative_folder_id"`
	// ValidationAdPlacements: Optional array of placement names for image validation; choose listed values.
	ValidationAdPlacements []string `json:"validation_ad_placements,omitzero"`
	// AdPlacementsValidationOnly: Optional placement-validation-only flag for the image upload; usually omit.
	AdPlacementsValidationOnly *bool `json:"ad_placements_validation_only,omitzero"`
}

// UploadBusinessImages executes METAADS_UPLOAD_BUSINESS_IMAGES (Upload Business Images).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UploadBusinessImages(ctx context.Context, in UploadBusinessImagesParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	if strings.TrimSpace(in.CreativeFolderID) == "" {
		return ToolResult{}, nil, errors.New("metaads: creative_folder_id is required")
	}
	return c.execute(ctx, SlugUploadBusinessImages, in)
}

// UploadBusinessVideosParams holds input parameters for [Client.UploadBusinessVideos] (METAADS_UPLOAD_BUSINESS_VIDEOS).
type UploadBusinessVideosParams struct {
	// Fov: Optional video field of view.
	Fov *int64 `json:"fov,omitzero"`
	// Guide: Optional spherical-video guide as nested integer arrays.
	Guide []json.RawMessage `json:"guide,omitzero"`
	// Thumb: Thumbnail image file to upload with the video.
	Thumb json.RawMessage `json:"thumb,omitzero"`
	// Title: Title text for the uploaded video.
	Title string `json:"title,omitzero"`
	// Source: Video file to upload, supplied as a file input.
	Source json.RawMessage `json:"source,omitzero"`
	// FileURL: Publicly fetchable video URL for Meta to upload.
	FileURL string `json:"file_url,omitzero"`
	// FileSize: Optional video file size as a nonnegative integer.
	FileSize *int64 `json:"file_size,omitzero"`
	// OgPhrase: Optional Open Graph phrase text.
	OgPhrase string `json:"og_phrase,omitzero"`
	// Spherical: Whether the uploaded video is spherical (360-degree) media.
	Spherical *bool `json:"spherical,omitzero"`
	// SwapMode: Replacement mode; the only supported value is replace.
	SwapMode string `json:"swap_mode,omitzero"`
	// Embeddable: Whether to allow embedding the video.
	Embeddable *bool `json:"embeddable,omitzero"`
	// EndOffset: Optional upload end offset as a nonnegative integer.
	EndOffset *int64 `json:"end_offset,omitzero"`
	// Formatting: Video text formatting: MARKDOWN or PLAINTEXT.
	Formatting string `json:"formatting,omitzero"`
	// OgIconID: ID of an existing Open Graph icon.
	OgIconID string `json:"og_icon_id,omitzero"`
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
	// Description: Description text for the uploaded video.
	Description string `json:"description,omitzero"`
	// OgObjectID: ID of an existing Open Graph object.
	OgObjectID string `json:"og_object_id,omitzero"`
	// OriginalFov: Optional original video field of view.
	OriginalFov *int64 `json:"original_fov,omitzero"`
	// StartOffset: Optional upload start offset as a nonnegative integer.
	StartOffset *int64 `json:"start_offset,omitzero"`
	// UploadPhase: Upload phase: start, transfer, finish or cancel.
	UploadPhase string `json:"upload_phase,omitzero"`
	// WaterfallID: Existing upload waterfall identifier.
	WaterfallID string `json:"waterfall_id,omitzero"`
	// ComposerType: Optional composer type string.
	ComposerType string `json:"composer_type,omitzero"`
	// GuideEnabled: Whether to enable the spherical-video guide.
	GuideEnabled *bool `json:"guide_enabled,omitzero"`
	// InitialPitch: Optional initial spherical-video pitch.
	InitialPitch *int64 `json:"initial_pitch,omitzero"`
	// IsVoiceClip: Whether the uploaded media is a voice clip.
	IsVoiceClip *bool `json:"is_voice_clip,omitzero"`
	// ApplicationID: ID of an existing Meta app associated with the upload.
	ApplicationID string `json:"application_id,omitzero"`
	// ContainerType: Video container category, selected from the supported values.
	ContainerType string `json:"container_type,omitzero"`
	// CreativeTools: Optional creative-tools string.
	CreativeTools string `json:"creative_tools,omitzero"`
	// SlideshowSpec: Optional slideshow configuration object.
	SlideshowSpec json.RawMessage `json:"slideshow_spec,omitzero"`
	// InitialHeading: Optional initial spherical-video heading.
	InitialHeading *int64 `json:"initial_heading,omitzero"`
	// IsAiGenerated: Whether the video is AI-generated.
	IsAiGenerated *bool `json:"is_ai_generated,omitzero"`
	// ChunkSessionID: Existing chunk-upload session identifier.
	ChunkSessionID string `json:"chunk_session_id,omitzero"`
	// ContentCategory: Video topic category, selected from the supported values.
	ContentCategory string `json:"content_category,omitzero"`
	// FrontZRotation: Optional front-axis rotation value.
	FrontZRotation *float64 `json:"front_z_rotation,omitzero"`
	// PublishEventID: Existing publish-event ID as a decimal string.
	PublishEventID string `json:"publish_event_id,omitzero"`
	// ReplaceVideoID: ID of an existing video to replace rather than create a new asset.
	ReplaceVideoID string `json:"replace_video_id,omitzero"`
	// VideoFileChunk: Optional video-chunk string.
	VideoFileChunk string `json:"video_file_chunk,omitzero"`
	// IsBoostIntended: Whether the video is intended for boosting.
	IsBoostIntended *bool `json:"is_boost_intended,omitzero"`
	// IsPartnershipAd: Whether the video is for a partnership ad.
	IsPartnershipAd *bool `json:"is_partnership_ad,omitzero"`
	// OgActionTypeID: ID of an existing Open Graph action type.
	OgActionTypeID string `json:"og_action_type_id,omitzero"`
	// UploadSessionID: Existing video upload session identifier returned by Meta.
	UploadSessionID string `json:"upload_session_id,omitzero"`
	// VideoIDOriginal: ID of an existing original video.
	VideoIDOriginal string `json:"video_id_original,omitzero"`
	// CreativeFolderID: ID of the destination creative folder, returned in result.id by METAADS_CREATE_BUSINESS_CREATIVE_FOLDERS.
	CreativeFolderID string `json:"creative_folder_id"`
	// FunFactPromptID: ID of an existing fun-fact prompt.
	FunFactPromptID string `json:"fun_fact_prompt_id,omitzero"`
	// LocationSourceID: ID of an existing location source.
	LocationSourceID string `json:"location_source_id,omitzero"`
	// ComposerEntryTime: Optional composer entry time.
	ComposerEntryTime *int64 `json:"composer_entry_time,omitzero"`
	// ComposerSessionID: Existing composer session identifier.
	ComposerSessionID string `json:"composer_session_id,omitzero"`
	// FunFactToasteeID: Existing fun-fact recipient ID as a decimal string.
	FunFactToasteeID string `json:"fun_fact_toastee_id,omitzero"`
	// SelectedAudioSpec: Optional selected-audio configuration object.
	SelectedAudioSpec json.RawMessage `json:"selected_audio_spec,omitzero"`
	// VideoStartTimeMs: Optional video start-time value.
	VideoStartTimeMs *int64 `json:"video_start_time_ms,omitzero"`
	// ComposerEntryPoint: Optional composer entry-point label.
	ComposerEntryPoint string `json:"composer_entry_point,omitzero"`
	// TextFormatMetadata: Optional text-formatting metadata string.
	TextFormatMetadata string `json:"text_format_metadata,omitzero"`
	// ComposerEntryPicker: Optional composer entry-picker string.
	ComposerEntryPicker string `json:"composer_entry_picker,omitzero"`
	// EditDescriptionSpec: Optional description-editing settings object.
	EditDescriptionSpec json.RawMessage `json:"edit_description_spec,omitzero"`
	// FisheyeVideoCropped: Optional flag indicating a cropped fisheye video.
	FisheyeVideoCropped *bool `json:"fisheye_video_cropped,omitzero"`
	// IsGroupLinkingPost: Optional group-linking-post flag.
	IsGroupLinkingPost *bool `json:"is_group_linking_post,omitzero"`
	// ReferencedStickerID: ID of an existing sticker referenced by the video.
	ReferencedStickerID string `json:"referenced_sticker_id,omitzero"`
	// PartnershipAdCode: Existing partnership-ad authorization code.
	PartnershipAdCode string `json:"partnership_ad_ad_code,omitzero"`
	// ComposerSourceSurface: Optional composer source-surface label.
	ComposerSourceSurface string `json:"composer_source_surface,omitzero"`
	// OgSuggestionMechanism: Optional Open Graph suggestion-mechanism string.
	OgSuggestionMechanism string `json:"og_suggestion_mechanism,omitzero"`
	// AskedFunFactPromptID: Existing fun-fact prompt ID as a decimal string.
	AskedFunFactPromptID string `json:"asked_fun_fact_prompt_id,omitzero"`
	// OriginalProjectionType: Original spherical-video projection: cubemap, equirectangular or half_equirectangular.
	OriginalProjectionType string `json:"original_projection_type,omitzero"`
	// TimeSinceOriginalPost: Optional elapsed time since the original post.
	TimeSinceOriginalPost *int64 `json:"time_since_original_post,omitzero"`
	// UnpublishedContentType: Publication-state category for the content, selected from supported values.
	UnpublishedContentType string `json:"unpublished_content_type,omitzero"`
	// ValidationAdPlacements: Array of supported ad-placement names to validate for the video.
	ValidationAdPlacements []string `json:"validation_ad_placements,omitzero"`
	// SourceInstagramMediaID: ID of existing Instagram media used as a source.
	SourceInstagramMediaID string `json:"source_instagram_media_id,omitzero"`
	// UploadSettingProperties: Optional upload settings as a string.
	UploadSettingProperties string `json:"upload_setting_properties,omitzero"`
	// ComposerSessionEventsLog: Optional composer session log as a string.
	ComposerSessionEventsLog string `json:"composer_session_events_log,omitzero"`
	// FbuploaderVideoFileChunk: Optional uploader video-chunk string.
	FbuploaderVideoFileChunk string `json:"fbuploader_video_file_chunk,omitzero"`
	// TranscodeSettingProperties: Optional transcoding settings as a string.
	TranscodeSettingProperties string `json:"transcode_setting_properties,omitzero"`
	// AdPlacementsValidationOnly: Optional flag to validate ad placements only.
	AdPlacementsValidationOnly *bool `json:"ad_placements_validation_only,omitzero"`
	// InstantGameEntryPointData: Optional instant-game entry-point data as a string.
	InstantGameEntryPointData string `json:"instant_game_entry_point_data,omitzero"`
	// AudioStoryWaveAnimationHandle: Optional audio-story animation handle.
	AudioStoryWaveAnimationHandle string `json:"audio_story_wave_animation_handle,omitzero"`
}

// UploadBusinessVideos executes METAADS_UPLOAD_BUSINESS_VIDEOS (Upload Business Videos).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UploadBusinessVideos(ctx context.Context, in UploadBusinessVideosParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.BusinessID) == "" {
		return ToolResult{}, nil, errors.New("metaads: business_id is required")
	}
	if strings.TrimSpace(in.CreativeFolderID) == "" {
		return ToolResult{}, nil, errors.New("metaads: creative_folder_id is required")
	}
	return c.execute(ctx, SlugUploadBusinessVideos, in)
}

// UploadCustomAudienceUsersParams holds input parameters for [Client.UploadCustomAudienceUsers] (METAADS_UPLOAD_CUSTOM_AUDIENCE_USERS).
type UploadCustomAudienceUsersParams struct {
	// Payload: Provider payload identifying audience members to add.
	Payload json.RawMessage `json:"payload,omitzero"`
	// Session: Provider session object for multi-batch membership requests, with at most 10,000 users per request.
	Session json.RawMessage `json:"session,omitzero"`
	// Namespace: Optional namespace for audience identifiers; Meta does not document its value format for this upload operation; usually omit.
	Namespace string `json:"namespace,omitzero"`
	// CustomAudienceID: Numeric ID of the custom audience.
	CustomAudienceID string `json:"custom_audience_id"`
}

// UploadCustomAudienceUsers executes METAADS_UPLOAD_CUSTOM_AUDIENCE_USERS (Upload Custom Audience Users).
//
// NOTICE (LGPD / data protection): You must have explicit authorization and
// a valid legal basis from the contacts before uploading personal data to
// Meta. Prefer [Client.CreateCustomerAudience] to normalize and SHA-256 hash
// personal identifiers locally before upload.
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UploadCustomAudienceUsers(ctx context.Context, in UploadCustomAudienceUsersParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.CustomAudienceID) == "" {
		return ToolResult{}, nil, errors.New("metaads: custom_audience_id is required")
	}
	return c.execute(ctx, SlugUploadCustomAudienceUsers, in)
}

// UpsertCatalogProductParams holds input parameters for [Client.UpsertCatalogProduct] (METAADS_UPSERT_CATALOG_PRODUCT).
type UpsertCatalogProductParams struct {
	// Mpn: Manufacturer part number.
	Mpn string `json:"mpn,omitzero"`
	// URL: Canonical HTTP or HTTPS product URL, when available.
	URL string `json:"url,omitzero"`
	// Gtin: Global Trade Item Number.
	Gtin string `json:"gtin,omitzero"`
	// Name: Product title.
	Name string `json:"name"`
	// Brand: Product brand. Provide brand, gtin, or mpn.
	Brand string `json:"brand,omitzero"`
	// Price: Product price as a nonnegative integer in the currency's minor unit.
	Price int64 `json:"price"`
	// Currency: Three-letter ISO 4217 currency code.
	Currency string `json:"currency"`
	// Condition: Product condition.
	Condition string `json:"condition,omitzero"`
	// ImageURL: Primary HTTP or HTTPS product image URL.
	ImageURL string `json:"image_url"`
	// CatalogID: Numeric Meta product catalog ID.
	CatalogID string `json:"catalog_id"`
	// Description: Product description.
	Description string `json:"description,omitzero"`
	// RetailerID: Merchant-defined stable product identifier.
	RetailerID string `json:"retailer_id"`
	// AllowUpsert: Whether an existing item with the same retailer_id may be updated.
	AllowUpsert *bool `json:"allow_upsert,omitzero"`
	// Availability: Product availability.
	Availability string `json:"availability,omitzero"`
}

// UpsertCatalogProduct executes METAADS_UPSERT_CATALOG_PRODUCT (Upsert Catalog Product).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *Client) UpsertCatalogProduct(ctx context.Context, in UpsertCatalogProductParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Name) == "" {
		return ToolResult{}, nil, errors.New("metaads: name is required")
	}
	if strings.TrimSpace(in.Currency) == "" {
		return ToolResult{}, nil, errors.New("metaads: currency is required")
	}
	if strings.TrimSpace(in.ImageURL) == "" {
		return ToolResult{}, nil, errors.New("metaads: image_url is required")
	}
	if strings.TrimSpace(in.CatalogID) == "" {
		return ToolResult{}, nil, errors.New("metaads: catalog_id is required")
	}
	if strings.TrimSpace(in.RetailerID) == "" {
		return ToolResult{}, nil, errors.New("metaads: retailer_id is required")
	}
	return c.execute(ctx, SlugUpsertCatalogProduct, in)
}

// ValidateAdAccountTargetingParams holds input parameters for [Client.ValidateAdAccountTargeting] (METAADS_VALIDATE_AD_ACCOUNT_TARGETING).
type ValidateAdAccountTargetingParams struct {
	// After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
	After string `json:"after,omitzero"`
	// Limit: Maximum entries in this page, subject to Meta's endpoint limits.
	Limit *int64 `json:"limit,omitzero"`
	// Before: Opaque cursor for backwards pagination; omit when using after.
	Before string `json:"before,omitzero"`
	// Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
	Fields string `json:"fields,omitzero"`
	// IDList: List of IDs to validate.
	IDList []string `json:"id_list,omitzero"`
	// NameList: List of names to validate.
	NameList []string `json:"name_list,omitzero"`
	// IsExclusion: Default value: false.
	IsExclusion *bool `json:"is_exclusion,omitzero"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
	// TargetingList: Array of {"type": targeting category such as interests, behaviors or work_employers, "id": integer}.
	TargetingList []json.RawMessage `json:"targeting_list,omitzero"`
}

// ValidateAdAccountTargeting executes METAADS_VALIDATE_AD_ACCOUNT_TARGETING (Validate Ad Account Targeting).
func (c *Client) ValidateAdAccountTargeting(ctx context.Context, in ValidateAdAccountTargetingParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.AdAccountID) == "" {
		return ToolResult{}, nil, errors.New("metaads: ad_account_id is required")
	}
	return c.execute(ctx, SlugValidateAdAccountTargeting, in)
}
