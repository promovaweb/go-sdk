# Referência Completa de API — `github.com/promovaweb/go-sdk/connectors/composio/meta-ads`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 6 pacote(s), 343 tipo(s), 11 função(ões), 335 método(s), 315 constante(s), 15 variável(is)

## Pacote `metaads`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/meta-ads"
```

Package metaads provides a typed Go client for the Composio Meta Ads
toolkit actions built on top of [github.com/promovaweb/go-sdk/connectors/composio].

A Composio account, API key, and a connected Meta Ads account are required.

# Quick Start

Use [NewClientFromEnv] to create both the Composio base connection and the
Meta Ads client from environment variables, or pass an existing
[*composio.Client] to [NewClient] when sharing one Composio connection
across multiple toolkits.

# Pinned Toolkit Version

By default, every call pins [DefaultVersion] ("20261230_00"). Use
[WithVersion] or COMPOSIO_METAADS_VERSION to override the toolkit version.

# Errors and Safety

Upstream Meta Ads API failures returned through Composio are wrapped in
[*ProviderError] (matching [ErrProviderAPI] and [composio.ErrProviderError]),
while Composio platform failures remain [*composio.ToolExecutionError]
(matching [composio.ErrToolExecution]). Write and destructive actions are
never retried automatically.

### Constantes

- `DefaultVersion` = `"20261230_00"`: DefaultVersion is the pinned Composio Meta Ads toolkit version used by
- `MaxSafeMoneyUnits` (`int64`) = `1 << 53`: MaxSafeMoneyUnits is the largest integer (2^53 = 9007199254740992) that
- `MetaCurrenciesDocURL` = `"https://developers.facebook.com/docs/marketing-api/currencies"`: MetaCurrenciesDocURL is the official Meta Marketing API reference for
- `SlugAcceptAdAccountCustomAudienceTerms` = `"METAADS_ACCEPT_AD_ACCOUNT_CUSTOM_AUDIENCE_TERMS"`: SlugAcceptAdAccountCustomAudienceTerms is the Composio tool slug for Accept Ad Account Custom Audience Terms.
- `SlugAcceptBusinessPixelTOS` = `"METAADS_ACCEPT_BUSINESS_PIXEL_TOS"`: SlugAcceptBusinessPixelTOS is the Composio tool slug for Accept Business Pixel Tos.
- `SlugAddBusinessPhoneNumbers` = `"METAADS_ADD_BUSINESS_PHONE_NUMBERS"`: SlugAddBusinessPhoneNumbers is the Composio tool slug for Add Business Phone Numbers.
- `SlugApplyAdAccountRecommendations` = `"METAADS_APPLY_AD_ACCOUNT_RECOMMENDATIONS"`: SlugApplyAdAccountRecommendations is the Composio tool slug for Apply Ad Account Recommendations.
- `SlugAssignAdAccountAgencies` = `"METAADS_ASSIGN_AD_ACCOUNT_AGENCIES"`: SlugAssignAdAccountAgencies is the Composio tool slug for Assign Ad Account Agencies.
- `SlugAssignAdAccountAssignedUsers` = `"METAADS_ASSIGN_AD_ACCOUNT_ASSIGNED_USERS"`: SlugAssignAdAccountAssignedUsers is the Composio tool slug for Assign Ad Account Assigned Users.
- `SlugAssignAdObjectLabels` = `"METAADS_ASSIGN_AD_OBJECT_LABELS"`: SlugAssignAdObjectLabels is the Composio tool slug for Assign Ad Object Labels.
- `SlugAssignAdVideoCollaborators` = `"METAADS_ASSIGN_AD_VIDEO_COLLABORATORS"`: SlugAssignAdVideoCollaborators is the Composio tool slug for Assign Ad Video Collaborators.
- `SlugAssignPixelAgencies` = `"METAADS_ASSIGN_PIXEL_AGENCIES"`: SlugAssignPixelAgencies is the Composio tool slug for Assign Pixel Agencies.
- `SlugAssignPixelAssignedUsers` = `"METAADS_ASSIGN_PIXEL_ASSIGNED_USERS"`: SlugAssignPixelAssignedUsers is the Composio tool slug for Assign Pixel Assigned Users.
- `SlugAssociateBusinessClientApps` = `"METAADS_ASSOCIATE_BUSINESS_CLIENT_APPS"`: SlugAssociateBusinessClientApps is the Composio tool slug for Associate Business Client Apps.
- `SlugBrowseAdAccountTargetingOptions` = `"METAADS_BROWSE_AD_ACCOUNT_TARGETING_OPTIONS"`: SlugBrowseAdAccountTargetingOptions is the Composio tool slug for Browse Ad Account Targeting Options.
- `SlugClaimBusinessCustomConversions` = `"METAADS_CLAIM_BUSINESS_CUSTOM_CONVERSIONS"`: SlugClaimBusinessCustomConversions is the Composio tool slug for Claim Business Custom Conversions.
- `SlugClaimBusinessOwnedAdAccounts` = `"METAADS_CLAIM_BUSINESS_OWNED_AD_ACCOUNTS"`: SlugClaimBusinessOwnedAdAccounts is the Composio tool slug for Claim Business Owned Ad Accounts.
- `SlugClaimBusinessOwnedApps` = `"METAADS_CLAIM_BUSINESS_OWNED_APPS"`: SlugClaimBusinessOwnedApps is the Composio tool slug for Claim Business Owned Apps.
- `SlugClaimBusinessOwnedPages` = `"METAADS_CLAIM_BUSINESS_OWNED_PAGES"`: SlugClaimBusinessOwnedPages is the Composio tool slug for Claim Business Owned Pages.
- `SlugCopyAdObject` = `"METAADS_COPY_AD_OBJECT"`: SlugCopyAdObject is the Composio tool slug for Copy Ad Object.
- `SlugCreateAd` = `"METAADS_CREATE_AD"`: SlugCreateAd is the Composio tool slug for Create Ad.
- `SlugCreateAdAccountAdPlacePageSets` = `"METAADS_CREATE_AD_ACCOUNT_AD_PLACE_PAGE_SETS"`: SlugCreateAdAccountAdPlacePageSets is the Composio tool slug for Create Ad Account Ad Place Page Sets.
- `SlugCreateAdAccountAdPlacePageSetsAsync` = `"METAADS_CREATE_AD_ACCOUNT_AD_PLACE_PAGE_SETS_ASYNC"`: SlugCreateAdAccountAdPlacePageSetsAsync is the Composio tool slug for Create Ad Account Ad Place Page Sets Async.
- `SlugCreateAdAccountAsyncCreatives` = `"METAADS_CREATE_AD_ACCOUNT_ASYNC_CREATIVES"`: SlugCreateAdAccountAsyncCreatives is the Composio tool slug for Create Ad Account Async Creatives.
- `SlugCreateAdAccountBlockListDrafts` = `"METAADS_CREATE_AD_ACCOUNT_BLOCK_LIST_DRAFTS"`: SlugCreateAdAccountBlockListDrafts is the Composio tool slug for Create Ad Account Block List Drafts.
- `SlugCreateAdAccountLabels` = `"METAADS_CREATE_AD_ACCOUNT_LABELS"`: SlugCreateAdAccountLabels is the Composio tool slug for Create Ad Account Labels.
- `SlugCreateAdAccountMessageCampaign` = `"METAADS_CREATE_AD_ACCOUNT_MESSAGE_CAMPAIGN"`: SlugCreateAdAccountMessageCampaign is the Composio tool slug for Create Ad Account Message Campaign.
- `SlugCreateAdAccountMessages` = `"METAADS_CREATE_AD_ACCOUNT_MESSAGES"`: SlugCreateAdAccountMessages is the Composio tool slug for Create Ad Account Messages.
- `SlugCreateAdAccountPixels` = `"METAADS_CREATE_AD_ACCOUNT_PIXELS"`: SlugCreateAdAccountPixels is the Composio tool slug for Create Ad Account Pixels.
- `SlugCreateAdAccountPlayables` = `"METAADS_CREATE_AD_ACCOUNT_PLAYABLES"`: SlugCreateAdAccountPlayables is the Composio tool slug for Create Ad Account Playables.
- `SlugCreateAdAccountProductAudiences` = `"METAADS_CREATE_AD_ACCOUNT_PRODUCT_AUDIENCES"`: SlugCreateAdAccountProductAudiences is the Composio tool slug for Create Ad Account Product Audiences.
- `SlugCreateAdAccountPublisherBlockLists` = `"METAADS_CREATE_AD_ACCOUNT_PUBLISHER_BLOCK_LISTS"`: SlugCreateAdAccountPublisherBlockLists is the Composio tool slug for Create Ad Account Publisher Block Lists.
- `SlugCreateAdAccountReachFrequencyPredictions` = `"METAADS_CREATE_AD_ACCOUNT_REACH_FREQUENCY_PREDICTIONS"`: SlugCreateAdAccountReachFrequencyPredictions is the Composio tool slug for Create Ad Account Reach Frequency Predictions.
- `SlugCreateAdAccountRules` = `"METAADS_CREATE_AD_ACCOUNT_RULES"`: SlugCreateAdAccountRules is the Composio tool slug for Create Ad Account Rules.
- `SlugCreateAdAccountValueRuleSet` = `"METAADS_CREATE_AD_ACCOUNT_VALUE_RULE_SET"`: SlugCreateAdAccountValueRuleSet is the Composio tool slug for Create Ad Account Value Rule Set.
- `SlugCreateAdCreative` = `"METAADS_CREATE_AD_CREATIVE"`: SlugCreateAdCreative is the Composio tool slug for Create Ad Creative.
- `SlugCreateAdObjectBudgetSchedule` = `"METAADS_CREATE_AD_OBJECT_BUDGET_SCHEDULE"`: SlugCreateAdObjectBudgetSchedule is the Composio tool slug for Create Ad Object Budget Schedule.
- `SlugCreateAdSet` = `"METAADS_CREATE_AD_SET"`: SlugCreateAdSet is the Composio tool slug for Create Ad Set.
- `SlugCreateAdStudy` = `"METAADS_CREATE_AD_STUDY"`: SlugCreateAdStudy is the Composio tool slug for Create Ad Study.
- `SlugCreateAdVideo` = `"METAADS_CREATE_AD_VIDEO"`: SlugCreateAdVideo is the Composio tool slug for Create Ad Video.
- `SlugCreateAdVideoComments` = `"METAADS_CREATE_AD_VIDEO_COMMENTS"`: SlugCreateAdVideoComments is the Composio tool slug for Create Ad Video Comments.
- `SlugCreateAdVideoPolls` = `"METAADS_CREATE_AD_VIDEO_POLLS"`: SlugCreateAdVideoPolls is the Composio tool slug for Create Ad Video Polls.
- `SlugCreateBusinessAdAccount` = `"METAADS_CREATE_BUSINESS_AD_ACCOUNT"`: SlugCreateBusinessAdAccount is the Composio tool slug for Create Business Ad Account.
- `SlugCreateBusinessAdsDataset` = `"METAADS_CREATE_BUSINESS_ADS_DATASET"`: SlugCreateBusinessAdsDataset is the Composio tool slug for Create Business Ads Dataset.
- `SlugCreateBusinessAudienceNetworkApplication` = `"METAADS_CREATE_BUSINESS_AUDIENCE_NETWORK_APPLICATION"`: SlugCreateBusinessAudienceNetworkApplication is the Composio tool slug for Create Business Audience Network Application.
- `SlugCreateBusinessBlockListDrafts` = `"METAADS_CREATE_BUSINESS_BLOCK_LIST_DRAFTS"`: SlugCreateBusinessBlockListDrafts is the Composio tool slug for Create Business Block List Drafts.
- `SlugCreateBusinessCreativeFolders` = `"METAADS_CREATE_BUSINESS_CREATIVE_FOLDERS"`: SlugCreateBusinessCreativeFolders is the Composio tool slug for Create Business Creative Folders.
- `SlugCreateBusinessEventSourceGroups` = `"METAADS_CREATE_BUSINESS_EVENT_SOURCE_GROUPS"`: SlugCreateBusinessEventSourceGroups is the Composio tool slug for Create Business Event Source Groups.
- `SlugCreateBusinessManagedBusinesses` = `"METAADS_CREATE_BUSINESS_MANAGED_BUSINESSES"`: SlugCreateBusinessManagedBusinesses is the Composio tool slug for Create Business Managed Businesses.
- `SlugCreateBusinessManagedPartnerBusinesses` = `"METAADS_CREATE_BUSINESS_MANAGED_PARTNER_BUSINESSES"`: SlugCreateBusinessManagedPartnerBusinesses is the Composio tool slug for Create Business Managed Partner Businesses.
- `SlugCreateBusinessOwnedBusinesses` = `"METAADS_CREATE_BUSINESS_OWNED_BUSINESSES"`: SlugCreateBusinessOwnedBusinesses is the Composio tool slug for Create Business Owned Businesses.
- `SlugCreateBusinessOwnedProductCatalogs` = `"METAADS_CREATE_BUSINESS_OWNED_PRODUCT_CATALOGS"`: SlugCreateBusinessOwnedProductCatalogs is the Composio tool slug for Create Business Owned Product Catalogs.
- `SlugCreateBusinessPixels` = `"METAADS_CREATE_BUSINESS_PIXELS"`: SlugCreateBusinessPixels is the Composio tool slug for Create Business Pixels.
- `SlugCreateBusinessSystemUser` = `"METAADS_CREATE_BUSINESS_SYSTEM_USER"`: SlugCreateBusinessSystemUser is the Composio tool slug for Create Business System User.
- `SlugCreateBusinessUser` = `"METAADS_CREATE_BUSINESS_USER"`: SlugCreateBusinessUser is the Composio tool slug for Create Business User.
- `SlugCreateCampaign` = `"METAADS_CREATE_CAMPAIGN"`: SlugCreateCampaign is the Composio tool slug for Create Campaign.
- `SlugCreateCatalogProductSet` = `"METAADS_CREATE_CATALOG_PRODUCT_SET"`: SlugCreateCatalogProductSet is the Composio tool slug for Create Catalog Product Set.
- `SlugCreateCustomAudience` = `"METAADS_CREATE_CUSTOM_AUDIENCE"`: SlugCreateCustomAudience is the Composio tool slug for Create Custom Audience.
- `SlugCreateCustomConversion` = `"METAADS_CREATE_CUSTOM_CONVERSION"`: SlugCreateCustomConversion is the Composio tool slug for Create Custom Conversion.
- `SlugCreateLeadForm` = `"METAADS_CREATE_LEAD_FORM"`: SlugCreateLeadForm is the Composio tool slug for Create Lead Form.
- `SlugCreateTestLead` = `"METAADS_CREATE_TEST_LEAD"`: SlugCreateTestLead is the Composio tool slug for Create Test Lead.
- `SlugCreateUserBusinesses` = `"METAADS_CREATE_USER_BUSINESSES"`: SlugCreateUserBusinesses is the Composio tool slug for Create User Businesses.
- `SlugCreateUserPage` = `"METAADS_CREATE_USER_PAGE"`: SlugCreateUserPage is the Composio tool slug for Create User Page.
- `SlugDeleteAdAccountCampaigns` = `"METAADS_DELETE_AD_ACCOUNT_CAMPAIGNS"`: SlugDeleteAdAccountCampaigns is the Composio tool slug for Delete Ad Account Campaigns.
- `SlugDeleteAdAccountVideos` = `"METAADS_DELETE_AD_ACCOUNT_VIDEOS"`: SlugDeleteAdAccountVideos is the Composio tool slug for Delete Ad Account Videos.
- `SlugDeleteAdImage` = `"METAADS_DELETE_AD_IMAGE"`: SlugDeleteAdImage is the Composio tool slug for Delete Ad Image.
- `SlugDeleteAdObject` = `"METAADS_DELETE_AD_OBJECT"`: SlugDeleteAdObject is the Composio tool slug for Delete Ad Object.
- `SlugDeleteAdVideo` = `"METAADS_DELETE_AD_VIDEO"`: SlugDeleteAdVideo is the Composio tool slug for Delete Ad Video.
- `SlugDeleteBusinessUser` = `"METAADS_DELETE_BUSINESS_USER"`: SlugDeleteBusinessUser is the Composio tool slug for Delete Business User.
- `SlugDeleteCampaign` = `"METAADS_DELETE_CAMPAIGN"`: SlugDeleteCampaign is the Composio tool slug for Delete Campaign.
- `SlugDeleteChildBusiness` = `"METAADS_DELETE_CHILD_BUSINESS"`: SlugDeleteChildBusiness is the Composio tool slug for Delete Child Business.
- `SlugDeleteCustomAudience` = `"METAADS_DELETE_CUSTOM_AUDIENCE"`: SlugDeleteCustomAudience is the Composio tool slug for Delete Custom Audience.
- `SlugDeleteCustomConversion` = `"METAADS_DELETE_CUSTOM_CONVERSION"`: SlugDeleteCustomConversion is the Composio tool slug for Delete Custom Conversion.
- `SlugDeleteLead` = `"METAADS_DELETE_LEAD"`: SlugDeleteLead is the Composio tool slug for Delete Lead.
- `SlugDeleteManagedPartnerBusiness` = `"METAADS_DELETE_MANAGED_PARTNER_BUSINESS"`: SlugDeleteManagedPartnerBusiness is the Composio tool slug for Delete Managed Partner Business.
- `SlugEstimateAdAccountMessageDelivery` = `"METAADS_ESTIMATE_AD_ACCOUNT_MESSAGE_DELIVERY"`: SlugEstimateAdAccountMessageDelivery is the Composio tool slug for Estimate Ad Account Message Delivery.
- `SlugEstimateAdDelivery` = `"METAADS_ESTIMATE_AD_DELIVERY"`: SlugEstimateAdDelivery is the Composio tool slug for Estimate Ad Delivery.
- `SlugEstimateAdSetDelivery` = `"METAADS_ESTIMATE_AD_SET_DELIVERY"`: SlugEstimateAdSetDelivery is the Composio tool slug for Estimate Ad Set Delivery.
- `SlugEstimateAdSetMessageDelivery` = `"METAADS_ESTIMATE_AD_SET_MESSAGE_DELIVERY"`: SlugEstimateAdSetMessageDelivery is the Composio tool slug for Estimate Ad Set Message Delivery.
- `SlugEstimateTargetingReach` = `"METAADS_ESTIMATE_TARGETING_REACH"`: SlugEstimateTargetingReach is the Composio tool slug for Estimate Targeting Reach.
- `SlugFindAdAccountDeprecatedTargetingAdSets` = `"METAADS_FIND_AD_ACCOUNT_DEPRECATED_TARGETING_AD_SETS"`: SlugFindAdAccountDeprecatedTargetingAdSets is the Composio tool slug for Find Ad Account Deprecated Targeting Ad Sets.
- `SlugFindAdAccountMatchedSearchApplications` = `"METAADS_FIND_AD_ACCOUNT_MATCHED_SEARCH_APPLICATIONS"`: SlugFindAdAccountMatchedSearchApplications is the Composio tool slug for Find Ad Account Matched Search Applications.
- `SlugFindAdObjectsByLabels` = `"METAADS_FIND_AD_OBJECTS_BY_LABELS"`: SlugFindAdObjectsByLabels is the Composio tool slug for Find Ad Objects By Labels.
- `SlugGenerateAdPreviews` = `"METAADS_GENERATE_AD_PREVIEWS"`: SlugGenerateAdPreviews is the Composio tool slug for Generate Ad Previews.
- `SlugGetAdAccountAdSavedKeywords` = `"METAADS_GET_AD_ACCOUNT_AD_SAVED_KEYWORDS"`: SlugGetAdAccountAdSavedKeywords is the Composio tool slug for Get Ad Account Ad Saved Keywords.
- `SlugGetAdAccountAdsVolume` = `"METAADS_GET_AD_ACCOUNT_ADS_VOLUME"`: SlugGetAdAccountAdsVolume is the Composio tool slug for Get Ad Account Ads Volume.
- `SlugGetAdAccountAffectedAdSets` = `"METAADS_GET_AD_ACCOUNT_AFFECTEDADSETS"`: SlugGetAdAccountAffectedAdSets is the Composio tool slug for Get Ad Account Affectedadsets.
- `SlugGetAdAccountAsyncRequests` = `"METAADS_GET_AD_ACCOUNT_ASYNC_REQUESTS"`: SlugGetAdAccountAsyncRequests is the Composio tool slug for Get Ad Account Async Requests.
- `SlugGetAdAccountAudienceFunnel` = `"METAADS_GET_AD_ACCOUNT_AUDIENCE_FUNNEL"`: SlugGetAdAccountAudienceFunnel is the Composio tool slug for Get Ad Account Audience Funnel.
- `SlugGetAdAccountControls` = `"METAADS_GET_AD_ACCOUNT_ACCOUNT_CONTROLS"`: SlugGetAdAccountControls is the Composio tool slug for Get Ad Account Account Controls.
- `SlugGetAdAccountCustomAudienceTerms` = `"METAADS_GET_AD_ACCOUNT_CUSTOM_AUDIENCE_TERMS"`: SlugGetAdAccountCustomAudienceTerms is the Composio tool slug for Get Ad Account Custom Audience Terms.
- `SlugGetAdAccountDSARecommendations` = `"METAADS_GET_AD_ACCOUNT_DSA_RECOMMENDATIONS"`: SlugGetAdAccountDSARecommendations is the Composio tool slug for Get Ad Account Dsa Recommendations.
- `SlugGetAdAccountIOSFourteenCampaignLimits` = `"METAADS_GET_AD_ACCOUNT_IOS_FOURTEEN_CAMPAIGN_LIMITS"`: SlugGetAdAccountIOSFourteenCampaignLimits is the Composio tool slug for Get Ad Account Ios Fourteen Campaign Limits.
- `SlugGetAdAccountInstagramAccountsWithIABP` = `"METAADS_GET_AD_ACCOUNT_INSTAGRAM_ACCOUNTS_WITH_IABP"`: SlugGetAdAccountInstagramAccountsWithIABP is the Composio tool slug for Get Ad Account Instagram Accounts With Iabp.
- `SlugGetAdAccountMCMEConversions` = `"METAADS_GET_AD_ACCOUNT_MCME_CONVERSIONS"`: SlugGetAdAccountMCMEConversions is the Composio tool slug for Get Ad Account Mcme Conversions.
- `SlugGetAdAccountMaxBid` = `"METAADS_GET_AD_ACCOUNT_MAX_BID"`: SlugGetAdAccountMaxBid is the Composio tool slug for Get Ad Account Max Bid.
- `SlugGetAdAccountMinimumBudgets` = `"METAADS_GET_AD_ACCOUNT_MINIMUM_BUDGETS"`: SlugGetAdAccountMinimumBudgets is the Composio tool slug for Get Ad Account Minimum Budgets.
- `SlugGetAdAccountReachFrequencyPredictions` = `"METAADS_GET_AD_ACCOUNT_REACH_FREQUENCY_PREDICTIONS"`: SlugGetAdAccountReachFrequencyPredictions is the Composio tool slug for Get Ad Account Reach Frequency Predictions.
- `SlugGetAdAccountRuleHistory` = `"METAADS_GET_AD_ACCOUNT_RULE_HISTORY"`: SlugGetAdAccountRuleHistory is the Composio tool slug for Get Ad Account Rule History.
- `SlugGetAdAccountTargetingSentences` = `"METAADS_GET_AD_ACCOUNT_TARGETING_SENTENCES"`: SlugGetAdAccountTargetingSentences is the Composio tool slug for Get Ad Account Targeting Sentences.
- `SlugGetAdAccountTracking` = `"METAADS_GET_AD_ACCOUNT_TRACKING"`: SlugGetAdAccountTracking is the Composio tool slug for Get Ad Account Tracking.
- `SlugGetAdAccountValueRuleSet` = `"METAADS_GET_AD_ACCOUNT_VALUE_RULE_SET"`: SlugGetAdAccountValueRuleSet is the Composio tool slug for Get Ad Account Value Rule Set.
- `SlugGetAdAccounts` = `"METAADS_GET_AD_ACCOUNTS"`: SlugGetAdAccounts is the Composio tool slug for Get Ad Accounts.
- `SlugGetAdCreative` = `"METAADS_GET_AD_CREATIVE"`: SlugGetAdCreative is the Composio tool slug for Get Ad Creative.
- `SlugGetAdObjectTargetingSentences` = `"METAADS_GET_AD_OBJECT_TARGETING_SENTENCES"`: SlugGetAdObjectTargetingSentences is the Composio tool slug for Get Ad Object Targeting Sentences.
- `SlugGetAdPreview` = `"METAADS_GET_AD_PREVIEW"`: SlugGetAdPreview is the Composio tool slug for Get Ad Preview.
- `SlugGetAdSetAsyncAdRequests` = `"METAADS_GET_AD_SET_ASYNC_AD_REQUESTS"`: SlugGetAdSetAsyncAdRequests is the Composio tool slug for Get Ad Set Async Ad Requests.
- `SlugGetAdStudy` = `"METAADS_GET_AD_STUDY"`: SlugGetAdStudy is the Composio tool slug for Get Ad Study.
- `SlugGetAdVideoBoostAdsList` = `"METAADS_GET_AD_VIDEO_BOOST_ADS_LIST"`: SlugGetAdVideoBoostAdsList is the Composio tool slug for Get Ad Video Boost Ads List.
- `SlugGetAdVideoCaptions` = `"METAADS_GET_AD_VIDEO_CAPTIONS"`: SlugGetAdVideoCaptions is the Composio tool slug for Get Ad Video Captions.
- `SlugGetAdVideoCrosspostSharedPages` = `"METAADS_GET_AD_VIDEO_CROSSPOST_SHARED_PAGES"`: SlugGetAdVideoCrosspostSharedPages is the Composio tool slug for Get Ad Video Crosspost Shared Pages.
- `SlugGetAdVideoInsights` = `"METAADS_GET_AD_VIDEO_INSIGHTS"`: SlugGetAdVideoInsights is the Composio tool slug for Get Ad Video Insights.
- `SlugGetAdVideoLikes` = `"METAADS_GET_AD_VIDEO_LIKES"`: SlugGetAdVideoLikes is the Composio tool slug for Get Ad Video Likes.
- `SlugGetAdVideoPollSettings` = `"METAADS_GET_AD_VIDEO_POLL_SETTINGS"`: SlugGetAdVideoPollSettings is the Composio tool slug for Get Ad Video Poll Settings.
- `SlugGetAdVideoPolls` = `"METAADS_GET_AD_VIDEO_POLLS"`: SlugGetAdVideoPolls is the Composio tool slug for Get Ad Video Polls.
- `SlugGetAdVideoSponsorTags` = `"METAADS_GET_AD_VIDEO_SPONSOR_TAGS"`: SlugGetAdVideoSponsorTags is the Composio tool slug for Get Ad Video Sponsor Tags.
- `SlugGetBusinessAdAccountInfos` = `"METAADS_GET_BUSINESS_AD_ACCOUNT_INFOS"`: SlugGetBusinessAdAccountInfos is the Composio tool slug for Get Business Ad Account Infos.
- `SlugGetBusinessAdCustomDerivedMetrics` = `"METAADS_GET_BUSINESS_AD_CUSTOM_DERIVED_METRICS"`: SlugGetBusinessAdCustomDerivedMetrics is the Composio tool slug for Get Business Ad Custom Derived Metrics.
- `SlugGetBusinessAdsDataset` = `"METAADS_GET_BUSINESS_ADS_DATASET"`: SlugGetBusinessAdsDataset is the Composio tool slug for Get Business Ads Dataset.
- `SlugGetBusinessAdsReportingMMMReports` = `"METAADS_GET_BUSINESS_ADS_REPORTING_MMM_REPORTS"`: SlugGetBusinessAdsReportingMMMReports is the Composio tool slug for Get Business Ads Reporting Mmm Reports.
- `SlugGetBusinessAdsReportingMMMSchedulers` = `"METAADS_GET_BUSINESS_ADS_REPORTING_MMM_SCHEDULERS"`: SlugGetBusinessAdsReportingMMMSchedulers is the Composio tool slug for Get Business Ads Reporting Mmm Schedulers.
- `SlugGetBusinessAudienceNetworkPlacements` = `"METAADS_GET_BUSINESS_AUDIENCE_NETWORK_PLACEMENTS"`: SlugGetBusinessAudienceNetworkPlacements is the Composio tool slug for Get Business Audience Network Placements.
- `SlugGetBusinessCPASBusinessSetupConfig` = `"METAADS_GET_BUSINESS_CPAS_BUSINESS_SETUP_CONFIG"`: SlugGetBusinessCPASBusinessSetupConfig is the Composio tool slug for Get Business Cpas Business Setup Config.
- `SlugGetBusinessCPASMerchantConfig` = `"METAADS_GET_BUSINESS_CPAS_MERCHANT_CONFIG"`: SlugGetBusinessCPASMerchantConfig is the Composio tool slug for Get Business Cpas Merchant Config.
- `SlugGetBusinessCommerceMerchantSettings` = `"METAADS_GET_BUSINESS_COMMERCE_MERCHANT_SETTINGS"`: SlugGetBusinessCommerceMerchantSettings is the Composio tool slug for Get Business Commerce Merchant Settings.
- `SlugGetBusinessCreditCards` = `"METAADS_GET_BUSINESS_CREDIT_CARDS"`: SlugGetBusinessCreditCards is the Composio tool slug for Get Business Credit Cards.
- `SlugGetBusinessExtendedCredit` = `"METAADS_GET_BUSINESS_EXTENDED_CREDIT"`: SlugGetBusinessExtendedCredit is the Composio tool slug for Get Business Extended Credit.
- `SlugGetBusinessExtendedCreditApplications` = `"METAADS_GET_BUSINESS_EXTENDED_CREDIT_APPLICATIONS"`: SlugGetBusinessExtendedCreditApplications is the Composio tool slug for Get Business Extended Credit Applications.
- `SlugGetBusinessMeasurementReportDataset` = `"METAADS_GET_BUSINESS_THIRD_PARTY_MEASUREMENT_REPORT_DATASET"`: SlugGetBusinessMeasurementReportDataset is the Composio tool slug for Get Business Third Party Measurement Report Dataset.
- `SlugGetBusinessOpenbridgeConfigurations` = `"METAADS_GET_BUSINESS_OPENBRIDGE_CONFIGURATIONS"`: SlugGetBusinessOpenbridgeConfigurations is the Composio tool slug for Get Business Openbridge Configurations.
- `SlugGetBusinessPartnerAccountLinking` = `"METAADS_GET_BUSINESS_PARTNER_ACCOUNT_LINKING"`: SlugGetBusinessPartnerAccountLinking is the Composio tool slug for Get Business Partner Account Linking.
- `SlugGetBusinessPicture` = `"METAADS_GET_BUSINESS_PICTURE"`: SlugGetBusinessPicture is the Composio tool slug for Get Business Picture.
- `SlugGetBusinessPreverifiedNumbers` = `"METAADS_GET_BUSINESS_PREVERIFIED_NUMBERS"`: SlugGetBusinessPreverifiedNumbers is the Composio tool slug for Get Business Preverified Numbers.
- `SlugGetBusinessResellerGuidances` = `"METAADS_GET_BUSINESS_RESELLER_GUIDANCES"`: SlugGetBusinessResellerGuidances is the Composio tool slug for Get Business Reseller Guidances.
- `SlugGetCatalogEventStats` = `"METAADS_GET_CATALOG_EVENT_STATS"`: SlugGetCatalogEventStats is the Composio tool slug for Get Catalog Event Stats.
- `SlugGetCurrentApp` = `"METAADS_GET_CURRENT_APP"`: SlugGetCurrentApp is the Composio tool slug for Get Current Meta App.
- `SlugGetCustomAudienceHealth` = `"METAADS_GET_CUSTOM_AUDIENCE_HEALTH"`: SlugGetCustomAudienceHealth is the Composio tool slug for Get Custom Audience Health.
- `SlugGetCustomAudienceSessions` = `"METAADS_GET_CUSTOM_AUDIENCE_SESSIONS"`: SlugGetCustomAudienceSessions is the Composio tool slug for Get Custom Audience Sessions.
- `SlugGetCustomAudienceSharedAccountInfo` = `"METAADS_GET_CUSTOM_AUDIENCE_SHARED_ACCOUNT_INFO"`: SlugGetCustomAudienceSharedAccountInfo is the Composio tool slug for Get Custom Audience Shared Account Info.
- `SlugGetInsights` = `"METAADS_GET_INSIGHTS"`: SlugGetInsights is the Composio tool slug for Get Insights.
- `SlugGetLeadFormTestLeads` = `"METAADS_GET_LEAD_FORM_TEST_LEADS"`: SlugGetLeadFormTestLeads is the Composio tool slug for Get Lead Form Test Leads.
- `SlugGetMultipleObjects` = `"METAADS_GET_MULTIPLE_OBJECTS"`: SlugGetMultipleObjects is the Composio tool slug for Get Multiple Meta Objects.
- `SlugGetObject` = `"METAADS_GET_OBJECT"`: SlugGetObject is the Composio tool slug for Get Meta Object.
- `SlugGetPageAccounts` = `"METAADS_GET_PAGE_ACCOUNTS"`: SlugGetPageAccounts is the Composio tool slug for Get Page Accounts.
- `SlugGetPixelDaChecks` = `"METAADS_GET_PIXEL_DA_CHECKS"`: SlugGetPixelDaChecks is the Composio tool slug for Get Pixel Da Checks.
- `SlugGetPixelEventStats` = `"METAADS_GET_PIXEL_EVENT_STATS"`: SlugGetPixelEventStats is the Composio tool slug for Get Pixel Event Stats.
- `SlugGetPixelOfflineEventUploads` = `"METAADS_GET_PIXEL_OFFLINE_EVENT_UPLOADS"`: SlugGetPixelOfflineEventUploads is the Composio tool slug for Get Pixel Offline Event Uploads.
- `SlugGetPixelOpenbridgeConfigurations` = `"METAADS_GET_PIXEL_OPENBRIDGE_CONFIGURATIONS"`: SlugGetPixelOpenbridgeConfigurations is the Composio tool slug for Get Pixel Openbridge Configurations.
- `SlugGetUser` = `"METAADS_GET_USER"`: SlugGetUser is the Composio tool slug for Get User.
- `SlugGetVideoLegacy` = `"METAADS_GET_VIDEO"`: SlugGetVideoLegacy is the Composio tool slug for Get Video.
- `SlugListActivities` = `"METAADS_LIST_ACTIVITIES"`: SlugListActivities is the Composio tool slug for List Activities.
- `SlugListAdAccountAdPlacePageSets` = `"METAADS_LIST_AD_ACCOUNT_AD_PLACE_PAGE_SETS"`: SlugListAdAccountAdPlacePageSets is the Composio tool slug for List Ad Account Ad Place Page Sets.
- `SlugListAdAccountAdsReportingMMMReports` = `"METAADS_LIST_AD_ACCOUNT_ADS_REPORTING_MMM_REPORTS"`: SlugListAdAccountAdsReportingMMMReports is the Composio tool slug for List Ad Account Ads Reporting Mmm Reports.
- `SlugListAdAccountAdsReportingMMMSchedulers` = `"METAADS_LIST_AD_ACCOUNT_ADS_REPORTING_MMM_SCHEDULERS"`: SlugListAdAccountAdsReportingMMMSchedulers is the Composio tool slug for List Ad Account Ads Reporting Mmm Schedulers.
- `SlugListAdAccountAdvertisableApplications` = `"METAADS_LIST_AD_ACCOUNT_ADVERTISABLE_APPLICATIONS"`: SlugListAdAccountAdvertisableApplications is the Composio tool slug for List Ad Account Advertisable Applications.
- `SlugListAdAccountApplications` = `"METAADS_LIST_AD_ACCOUNT_APPLICATIONS"`: SlugListAdAccountApplications is the Composio tool slug for List Ad Account Applications.
- `SlugListAdAccountAsyncAdRequestSets` = `"METAADS_LIST_AD_ACCOUNT_ASYNC_AD_REQUEST_SETS"`: SlugListAdAccountAsyncAdRequestSets is the Composio tool slug for List Ad Account Async Ad Request Sets.
- `SlugListAdAccountAsyncCreatives` = `"METAADS_LIST_AD_ACCOUNT_ASYNC_CREATIVES"`: SlugListAdAccountAsyncCreatives is the Composio tool slug for List Ad Account Async Creatives.
- `SlugListAdAccountBroadTargetingCategories` = `"METAADS_LIST_AD_ACCOUNT_BROAD_TARGETING_CATEGORIES"`: SlugListAdAccountBroadTargetingCategories is the Composio tool slug for List Ad Account Broad Targeting Categories.
- `SlugListAdAccountCloudPlayables` = `"METAADS_LIST_AD_ACCOUNT_CLOUD_PLAYABLES"`: SlugListAdAccountCloudPlayables is the Composio tool slug for List Ad Account Cloud Playables.
- `SlugListAdAccountConnectedInstagramAccounts` = `"METAADS_LIST_AD_ACCOUNT_CONNECTED_INSTAGRAM_ACCOUNTS"`: SlugListAdAccountConnectedInstagramAccounts is the Composio tool slug for List Ad Account Connected Instagram Accounts.
- `SlugListAdAccountConversionGoals` = `"METAADS_LIST_AD_ACCOUNT_CONVERSION_GOALS"`: SlugListAdAccountConversionGoals is the Composio tool slug for List Ad Account Conversion Goals.
- `SlugListAdAccountImpactingAdStudies` = `"METAADS_LIST_AD_ACCOUNT_IMPACTING_AD_STUDIES"`: SlugListAdAccountImpactingAdStudies is the Composio tool slug for List Ad Account Impacting Ad Studies.
- `SlugListAdAccountInstagramAccounts` = `"METAADS_LIST_AD_ACCOUNT_INSTAGRAM_ACCOUNTS"`: SlugListAdAccountInstagramAccounts is the Composio tool slug for List Ad Account Instagram Accounts.
- `SlugListAdAccountLabels` = `"METAADS_LIST_AD_ACCOUNT_LABELS"`: SlugListAdAccountLabels is the Composio tool slug for List Ad Account Labels.
- `SlugListAdAccountOnBehalfRequests` = `"METAADS_LIST_AD_ACCOUNT_ON_BEHALF_REQUESTS"`: SlugListAdAccountOnBehalfRequests is the Composio tool slug for List Ad Account On Behalf Requests.
- `SlugListAdAccountPixels` = `"METAADS_LIST_AD_ACCOUNT_PIXELS"`: SlugListAdAccountPixels is the Composio tool slug for List Ad Account Pixels.
- `SlugListAdAccountPlayables` = `"METAADS_LIST_AD_ACCOUNT_PLAYABLES"`: SlugListAdAccountPlayables is the Composio tool slug for List Ad Account Playables.
- `SlugListAdAccountProjects` = `"METAADS_LIST_AD_ACCOUNT_PROJECTS"`: SlugListAdAccountProjects is the Composio tool slug for List Ad Account Projects.
- `SlugListAdAccountPublisherBlockLists` = `"METAADS_LIST_AD_ACCOUNT_PUBLISHER_BLOCK_LISTS"`: SlugListAdAccountPublisherBlockLists is the Composio tool slug for List Ad Account Publisher Block Lists.
- `SlugListAdAccountRecommendations` = `"METAADS_LIST_AD_ACCOUNT_RECOMMENDATIONS"`: SlugListAdAccountRecommendations is the Composio tool slug for List Ad Account Recommendations.
- `SlugListAdAccountRules` = `"METAADS_LIST_AD_ACCOUNT_RULES"`: SlugListAdAccountRules is the Composio tool slug for List Ad Account Rules.
- `SlugListAdAccountSavedAudiences` = `"METAADS_LIST_AD_ACCOUNT_SAVED_AUDIENCES"`: SlugListAdAccountSavedAudiences is the Composio tool slug for List Ad Account Saved Audiences.
- `SlugListAdAccountUsers` = `"METAADS_LIST_AD_ACCOUNT_USERS"`: SlugListAdAccountUsers is the Composio tool slug for List Ad Account Users.
- `SlugListAdAccountVideoUploads` = `"METAADS_LIST_AD_ACCOUNT_VIDEO_UPLOADS"`: SlugListAdAccountVideoUploads is the Composio tool slug for List Ad Account Video Uploads.
- `SlugListAdCreatives` = `"METAADS_LIST_AD_CREATIVES"`: SlugListAdCreatives is the Composio tool slug for List Ad Creatives.
- `SlugListAdImages` = `"METAADS_LIST_AD_IMAGES"`: SlugListAdImages is the Composio tool slug for List Ad Images.
- `SlugListAdNetworkAnalytics` = `"METAADS_LIST_AD_NETWORK_ANALYTICS"`: SlugListAdNetworkAnalytics is the Composio tool slug for List Ad Network Analytics.
- `SlugListAdNetworkAnalyticsResults` = `"METAADS_LIST_AD_NETWORK_ANALYTICS_RESULTS"`: SlugListAdNetworkAnalyticsResults is the Composio tool slug for List Ad Network Analytics Results.
- `SlugListAdObjectBudgetSchedules` = `"METAADS_LIST_AD_OBJECT_BUDGET_SCHEDULES"`: SlugListAdObjectBudgetSchedules is the Composio tool slug for List Ad Object Budget Schedules.
- `SlugListAdObjectCopies` = `"METAADS_LIST_AD_OBJECT_COPIES"`: SlugListAdObjectCopies is the Composio tool slug for List Ad Object Copies.
- `SlugListAdObjectStudies` = `"METAADS_LIST_AD_OBJECT_STUDIES"`: SlugListAdObjectStudies is the Composio tool slug for List Ad Object Studies.
- `SlugListAdRuleHistory` = `"METAADS_LIST_AD_RULE_HISTORY"`: SlugListAdRuleHistory is the Composio tool slug for List Ad Rule History.
- `SlugListAdSets` = `"METAADS_READ_ADSETS"`: SlugListAdSets is the Composio tool slug for Read Ad Sets.
- `SlugListAdStudies` = `"METAADS_LIST_AD_STUDIES"`: SlugListAdStudies is the Composio tool slug for List Ad Studies.
- `SlugListAdVideoCollaborators` = `"METAADS_LIST_AD_VIDEO_COLLABORATORS"`: SlugListAdVideoCollaborators is the Composio tool slug for List Ad Video Collaborators.
- `SlugListAdVideos` = `"METAADS_LIST_AD_VIDEOS"`: SlugListAdVideos is the Composio tool slug for List Ad Videos.
- `SlugListAds` = `"METAADS_LIST_ADS"`: SlugListAds is the Composio tool slug for List Ads.
- `SlugListAgencies` = `"METAADS_LIST_AGENCIES"`: SlugListAgencies is the Composio tool slug for List Agencies.
- `SlugListAssignedPages` = `"METAADS_LIST_ASSIGNED_PAGES"`: SlugListAssignedPages is the Composio tool slug for List Assigned Pages.
- `SlugListAssignedUsers` = `"METAADS_LIST_ASSIGNED_USERS"`: SlugListAssignedUsers is the Composio tool slug for List Assigned Users.
- `SlugListBusinessAdAccounts` = `"METAADS_LIST_BUSINESS_AD_ACCOUNTS"`: SlugListBusinessAdAccounts is the Composio tool slug for List Business Ad Accounts.
- `SlugListBusinessAssetGroups` = `"METAADS_LIST_BUSINESS_ASSET_GROUPS"`: SlugListBusinessAssetGroups is the Composio tool slug for List Business Asset Groups.
- `SlugListBusinessClientPixels` = `"METAADS_LIST_BUSINESS_CLIENT_PIXELS"`: SlugListBusinessClientPixels is the Composio tool slug for List Business Client Pixels.
- `SlugListBusinessClientProductCatalogs` = `"METAADS_LIST_BUSINESS_CLIENT_PRODUCT_CATALOGS"`: SlugListBusinessClientProductCatalogs is the Composio tool slug for List Business Client Product Catalogs.
- `SlugListBusinessClientWhatsAppBusinessAccounts` = `"METAADS_LIST_BUSINESS_CLIENT_WHATSAPP_BUSINESS_ACCOUNTS"`: SlugListBusinessClientWhatsAppBusinessAccounts is the Composio tool slug for List Business Client Whatsapp Business Accounts.
- `SlugListBusinessEventSourceGroups` = `"METAADS_LIST_BUSINESS_EVENT_SOURCE_GROUPS"`: SlugListBusinessEventSourceGroups is the Composio tool slug for List Business Event Source Groups.
- `SlugListBusinessInstagramAccounts` = `"METAADS_LIST_BUSINESS_INSTAGRAM_ACCOUNTS"`: SlugListBusinessInstagramAccounts is the Composio tool slug for List Business Instagram Accounts.
- `SlugListBusinessInstagramBusinessAccounts` = `"METAADS_LIST_BUSINESS_INSTAGRAM_BUSINESS_ACCOUNTS"`: SlugListBusinessInstagramBusinessAccounts is the Composio tool slug for List Business Instagram Business Accounts.
- `SlugListBusinessInvoices` = `"METAADS_LIST_BUSINESS_INVOICES"`: SlugListBusinessInvoices is the Composio tool slug for List Business Invoices.
- `SlugListBusinessOwnedInstagramAccounts` = `"METAADS_LIST_BUSINESS_OWNED_INSTAGRAM_ACCOUNTS"`: SlugListBusinessOwnedInstagramAccounts is the Composio tool slug for List Business Owned Instagram Accounts.
- `SlugListBusinessOwnedPixels` = `"METAADS_LIST_BUSINESS_OWNED_PIXELS"`: SlugListBusinessOwnedPixels is the Composio tool slug for List Business Owned Pixels.
- `SlugListBusinessOwnedWhatsAppBusinessAccounts` = `"METAADS_LIST_BUSINESS_OWNED_WHATSAPP_BUSINESS_ACCOUNTS"`: SlugListBusinessOwnedWhatsAppBusinessAccounts is the Composio tool slug for List Business Owned Whatsapp Business Accounts.
- `SlugListBusinessPixels` = `"METAADS_LIST_BUSINESS_PIXELS"`: SlugListBusinessPixels is the Composio tool slug for List Business Pixels.
- `SlugListBusinessUsers` = `"METAADS_LIST_BUSINESS_USERS"`: SlugListBusinessUsers is the Composio tool slug for List Business Users.
- `SlugListBusinessWhatsAppCertifications` = `"METAADS_LIST_BUSINESS_WHATSAPP_CERTIFICATIONS"`: SlugListBusinessWhatsAppCertifications is the Composio tool slug for List Business Whatsapp Certifications.
- `SlugListBusinesses` = `"METAADS_LIST_BUSINESSES"`: SlugListBusinesses is the Composio tool slug for List Businesses.
- `SlugListCampaigns` = `"METAADS_LIST_CAMPAIGNS"`: SlugListCampaigns is the Composio tool slug for List Campaigns.
- `SlugListCatalogProductFeeds` = `"METAADS_LIST_CATALOG_PRODUCT_FEEDS"`: SlugListCatalogProductFeeds is the Composio tool slug for List Catalog Product Feeds.
- `SlugListCatalogProductSets` = `"METAADS_LIST_CATALOG_PRODUCT_SETS"`: SlugListCatalogProductSets is the Composio tool slug for List Catalog Product Sets.
- `SlugListCatalogProducts` = `"METAADS_LIST_CATALOG_PRODUCTS"`: SlugListCatalogProducts is the Composio tool slug for List Catalog Products.
- `SlugListClientAdAccounts` = `"METAADS_LIST_CLIENT_AD_ACCOUNTS"`: SlugListClientAdAccounts is the Composio tool slug for List Client Ad Accounts.
- `SlugListClientApps` = `"METAADS_LIST_CLIENT_APPS"`: SlugListClientApps is the Composio tool slug for List Client Apps.
- `SlugListClientInstagramAssets` = `"METAADS_LIST_CLIENT_INSTAGRAM_ASSETS"`: SlugListClientInstagramAssets is the Composio tool slug for List Client Instagram Assets.
- `SlugListClientOffsiteSignalContainers` = `"METAADS_LIST_CLIENT_OFFSITE_SIGNAL_CONTAINERS"`: SlugListClientOffsiteSignalContainers is the Composio tool slug for List Client Offsite Signal Container Business Objects.
- `SlugListClientPages` = `"METAADS_LIST_CLIENT_PAGES"`: SlugListClientPages is the Composio tool slug for List Client Pages.
- `SlugListClients` = `"METAADS_LIST_CLIENTS"`: SlugListClients is the Composio tool slug for List Clients.
- `SlugListCollaborativeAdsCollaborationRequests` = `"METAADS_LIST_COLLABORATIVE_ADS_COLLABORATION_REQUESTS"`: SlugListCollaborativeAdsCollaborationRequests is the Composio tool slug for List Collaborative Ads Collaboration Requests.
- `SlugListCollaborativeAdsSuggestedPartners` = `"METAADS_LIST_COLLABORATIVE_ADS_SUGGESTED_PARTNERS"`: SlugListCollaborativeAdsSuggestedPartners is the Composio tool slug for List Collaborative Ads Suggested Partners.
- `SlugListComments` = `"METAADS_LIST_COMMENTS"`: SlugListComments is the Composio tool slug for List Comments.
- `SlugListCustomAudienceAdAccounts` = `"METAADS_LIST_CUSTOM_AUDIENCE_AD_ACCOUNTS"`: SlugListCustomAudienceAdAccounts is the Composio tool slug for List Custom Audience Ad Accounts.
- `SlugListCustomAudiences` = `"METAADS_LIST_CUSTOM_AUDIENCES"`: SlugListCustomAudiences is the Composio tool slug for List Custom Audiences.
- `SlugListCustomConversions` = `"METAADS_LIST_CUSTOM_CONVERSIONS"`: SlugListCustomConversions is the Composio tool slug for List Custom Conversions.
- `SlugListGoverningAdRules` = `"METAADS_LIST_GOVERNING_AD_RULES"`: SlugListGoverningAdRules is the Composio tool slug for List Governing Ad Rules.
- `SlugListInitiatedAudienceSharingRequests` = `"METAADS_LIST_INITIATED_AUDIENCE_SHARING_REQUESTS"`: SlugListInitiatedAudienceSharingRequests is the Composio tool slug for List Initiated Audience Sharing Requests.
- `SlugListLeads` = `"METAADS_LIST_LEADS"`: SlugListLeads is the Composio tool slug for List Leads.
- `SlugListManagedPartnerAdsFundingSourceDetails` = `"METAADS_LIST_MANAGED_PARTNER_ADS_FUNDING_SOURCE_DETAILS"`: SlugListManagedPartnerAdsFundingSourceDetails is the Composio tool slug for List Managed Partner Ads Funding Source Details.
- `SlugListOwnedApps` = `"METAADS_LIST_OWNED_APPS"`: SlugListOwnedApps is the Composio tool slug for List Owned Apps.
- `SlugListOwnedBusinesses` = `"METAADS_LIST_OWNED_BUSINESSES"`: SlugListOwnedBusinesses is the Composio tool slug for List Owned Businesses.
- `SlugListOwnedInstagramAssets` = `"METAADS_LIST_OWNED_INSTAGRAM_ASSETS"`: SlugListOwnedInstagramAssets is the Composio tool slug for List Owned Instagram Assets.
- `SlugListOwnedOffsiteSignalObjects` = `"METAADS_LIST_OWNED_OFFSITE_SIGNAL_CONTAINER_BUSINESS_OBJECTS"`: SlugListOwnedOffsiteSignalObjects is the Composio tool slug for List Owned Offsite Signal Container Business Objects.
- `SlugListOwnedPages` = `"METAADS_LIST_OWNED_PAGES"`: SlugListOwnedPages is the Composio tool slug for List Owned Pages.
- `SlugListOwnedProductCatalogs` = `"METAADS_LIST_OWNED_PRODUCT_CATALOGS"`: SlugListOwnedProductCatalogs is the Composio tool slug for List Owned Product Catalogs.
- `SlugListPendingClientAdAccounts` = `"METAADS_LIST_PENDING_CLIENT_AD_ACCOUNTS"`: SlugListPendingClientAdAccounts is the Composio tool slug for List Pending Client Ad Accounts.
- `SlugListPendingClientApps` = `"METAADS_LIST_PENDING_CLIENT_APPS"`: SlugListPendingClientApps is the Composio tool slug for List Pending Client Apps.
- `SlugListPendingClientPages` = `"METAADS_LIST_PENDING_CLIENT_PAGES"`: SlugListPendingClientPages is the Composio tool slug for List Pending Client Pages.
- `SlugListPendingOffsiteSignalContainers` = `"METAADS_LIST_PENDING_OFFSITE_SIGNAL_CONTAINERS"`: SlugListPendingOffsiteSignalContainers is the Composio tool slug for List Pending Shared Offsite Signal Container Business Objects.
- `SlugListPendingOwnedAdAccounts` = `"METAADS_LIST_PENDING_OWNED_AD_ACCOUNTS"`: SlugListPendingOwnedAdAccounts is the Composio tool slug for List Pending Owned Ad Accounts.
- `SlugListPendingOwnedPages` = `"METAADS_LIST_PENDING_OWNED_PAGES"`: SlugListPendingOwnedPages is the Composio tool slug for List Pending Owned Pages.
- `SlugListPendingUsers` = `"METAADS_LIST_PENDING_USERS"`: SlugListPendingUsers is the Composio tool slug for List Pending Users.
- `SlugListPixelAdAccounts` = `"METAADS_LIST_PIXEL_AD_ACCOUNTS"`: SlugListPixelAdAccounts is the Composio tool slug for List Pixel Ad Accounts.
- `SlugListPixelSharedAccounts` = `"METAADS_LIST_PIXEL_SHARED_ACCOUNTS"`: SlugListPixelSharedAccounts is the Composio tool slug for List Pixel Shared Accounts.
- `SlugListPixelSharedAgencies` = `"METAADS_LIST_PIXEL_SHARED_AGENCIES"`: SlugListPixelSharedAgencies is the Composio tool slug for List Pixel Shared Agencies.
- `SlugListPromotablePages` = `"METAADS_LIST_PROMOTABLE_PAGES"`: SlugListPromotablePages is the Composio tool slug for List Promotable Pages.
- `SlugListReceivedAudienceSharingRequests` = `"METAADS_LIST_RECEIVED_AUDIENCE_SHARING_REQUESTS"`: SlugListReceivedAudienceSharingRequests is the Composio tool slug for List Received Audience Sharing Requests.
- `SlugListSubscribedApps` = `"METAADS_LIST_SUBSCRIBED_APPS"`: SlugListSubscribedApps is the Composio tool slug for List Subscribed Apps.
- `SlugListSystemUsers` = `"METAADS_LIST_SYSTEM_USERS"`: SlugListSystemUsers is the Composio tool slug for List System Users.
- `SlugListTargetingSearch` = `"METAADS_LIST_TARGETING_SEARCH"`: SlugListTargetingSearch is the Composio tool slug for List Targeting Search.
- `SlugListTargetingSuggestions` = `"METAADS_LIST_TARGETING_SUGGESTIONS"`: SlugListTargetingSuggestions is the Composio tool slug for List Targeting Suggestions.
- `SlugListUserAssignedAssets` = `"METAADS_LIST_USER_ASSIGNED_ASSETS"`: SlugListUserAssignedAssets is the Composio tool slug for List User Assigned Assets.
- `SlugListUserPermissions` = `"METAADS_LIST_USER_PERMISSIONS"`: SlugListUserPermissions is the Composio tool slug for List User Permissions.
- `SlugListVideoTags` = `"METAADS_LIST_VIDEO_TAGS"`: SlugListVideoTags is the Composio tool slug for List Video Tags.
- `SlugListVideoThumbnails` = `"METAADS_LIST_VIDEO_THUMBNAILS"`: SlugListVideoThumbnails is the Composio tool slug for List Video Thumbnails.
- `SlugPreviewAdCreative` = `"METAADS_PREVIEW_AD_CREATIVE"`: SlugPreviewAdCreative is the Composio tool slug for Preview Ad Creative.
- `SlugRemoveAdAccountAgencies` = `"METAADS_REMOVE_AD_ACCOUNT_AGENCIES"`: SlugRemoveAdAccountAgencies is the Composio tool slug for Remove Ad Account Agencies.
- `SlugRemoveAdAccountAssignedUsers` = `"METAADS_REMOVE_AD_ACCOUNT_ASSIGNED_USERS"`: SlugRemoveAdAccountAssignedUsers is the Composio tool slug for Remove Ad Account Assigned Users.
- `SlugRemoveAdAccountAudienceUsers` = `"METAADS_REMOVE_AD_ACCOUNT_AUDIENCE_USERS"`: SlugRemoveAdAccountAudienceUsers is the Composio tool slug for Remove Ad Account Audience Users.
- `SlugRemoveAdAccountSubscribedApps` = `"METAADS_REMOVE_AD_ACCOUNT_SUBSCRIBED_APPS"`: SlugRemoveAdAccountSubscribedApps is the Composio tool slug for Remove Ad Account Subscribed Apps.
- `SlugRemoveAdSetLabels` = `"METAADS_REMOVE_AD_SET_LABELS"`: SlugRemoveAdSetLabels is the Composio tool slug for Remove Ad Set Labels.
- `SlugRemoveBusinessAdAccounts` = `"METAADS_REMOVE_BUSINESS_AD_ACCOUNTS"`: SlugRemoveBusinessAdAccounts is the Composio tool slug for Remove Business Ad Accounts.
- `SlugRemoveBusinessAgencies` = `"METAADS_REMOVE_BUSINESS_AGENCIES"`: SlugRemoveBusinessAgencies is the Composio tool slug for Remove Business Agencies.
- `SlugRemoveBusinessClients` = `"METAADS_REMOVE_BUSINESS_CLIENTS"`: SlugRemoveBusinessClients is the Composio tool slug for Remove Business Clients.
- `SlugRemoveBusinessInstagramAccounts` = `"METAADS_REMOVE_BUSINESS_INSTAGRAM_ACCOUNTS"`: SlugRemoveBusinessInstagramAccounts is the Composio tool slug for Remove Business Instagram Accounts.
- `SlugRemoveBusinessPages` = `"METAADS_REMOVE_BUSINESS_PAGES"`: SlugRemoveBusinessPages is the Composio tool slug for Remove Business Pages.
- `SlugRemoveCustomAudienceUsers` = `"METAADS_REMOVE_CUSTOM_AUDIENCE_USERS"`: SlugRemoveCustomAudienceUsers is the Composio tool slug for Remove Custom Audience Users.
- `SlugRemovePixelAgencies` = `"METAADS_REMOVE_PIXEL_AGENCIES"`: SlugRemovePixelAgencies is the Composio tool slug for Remove Pixel Agencies.
- `SlugRemoveUserBusinesses` = `"METAADS_REMOVE_USER_BUSINESSES"`: SlugRemoveUserBusinesses is the Composio tool slug for Remove User Businesses.
- `SlugRenameAdObject` = `"METAADS_RENAME_AD_OBJECT"`: SlugRenameAdObject is the Composio tool slug for Rename Ad Object.
- `SlugReplaceCustomAudienceUsers` = `"METAADS_REPLACE_CUSTOM_AUDIENCE_USERS"`: SlugReplaceCustomAudienceUsers is the Composio tool slug for Replace Custom Audience Users.
- `SlugRevokePixelSharedAccounts` = `"METAADS_REVOKE_PIXEL_SHARED_ACCOUNTS"`: SlugRevokePixelSharedAccounts is the Composio tool slug for Revoke Pixel Shared Accounts.
- `SlugSearchAdAccountTargeting` = `"METAADS_SEARCH_AD_ACCOUNT_TARGETING"`: SlugSearchAdAccountTargeting is the Composio tool slug for Search Ad Account Targeting.
- `SlugSelfCertifyWhatsAppBusiness` = `"METAADS_SELF_CERTIFY_WHATSAPP_BUSINESS"`: SlugSelfCertifyWhatsAppBusiness is the Composio tool slug for Self Certify Whatsapp Business.
- `SlugSendConversionEvents` = `"METAADS_SEND_CONVERSION_EVENTS"`: SlugSendConversionEvents is the Composio tool slug for Send Conversion Events.
- `SlugSetAdObjectStatus` = `"METAADS_SET_AD_OBJECT_STATUS"`: SlugSetAdObjectStatus is the Composio tool slug for Set Ad Object Status.
- `SlugShareBusinessPreverifiedNumbers` = `"METAADS_SHARE_BUSINESS_PREVERIFIED_NUMBERS"`: SlugShareBusinessPreverifiedNumbers is the Composio tool slug for Share Business Preverified Numbers.
- `SlugShareCustomAudienceAdAccounts` = `"METAADS_SHARE_CUSTOM_AUDIENCE_AD_ACCOUNTS"`: SlugShareCustomAudienceAdAccounts is the Composio tool slug for Share Custom Audience Ad Accounts.
- `SlugSharePixelSharedAccounts` = `"METAADS_SHARE_PIXEL_SHARED_ACCOUNTS"`: SlugSharePixelSharedAccounts is the Composio tool slug for Share Pixel Shared Accounts.
- `SlugStartAsyncInsightsReport` = `"METAADS_START_ASYNC_INSIGHTS_REPORT"`: SlugStartAsyncInsightsReport is the Composio tool slug for Start Async Insights Report.
- `SlugSubmitAdAccountAsyncAdRequestSets` = `"METAADS_SUBMIT_AD_ACCOUNT_ASYNC_AD_REQUEST_SETS"`: SlugSubmitAdAccountAsyncAdRequestSets is the Composio tool slug for Submit Ad Account Async Ad Request Sets.
- `SlugSubmitAdAccountAsyncBatchRequests` = `"METAADS_SUBMIT_AD_ACCOUNT_ASYNC_BATCH_REQUESTS"`: SlugSubmitAdAccountAsyncBatchRequests is the Composio tool slug for Submit Ad Account Async Batch Requests.
- `SlugSubmitBusinessAdReviewRequests` = `"METAADS_SUBMIT_BUSINESS_AD_REVIEW_REQUESTS"`: SlugSubmitBusinessAdReviewRequests is the Composio tool slug for Submit Business Ad Review Requests.
- `SlugSubmitBusinessAudienceNetworkReport` = `"METAADS_SUBMIT_BUSINESS_AUDIENCE_NETWORK_REPORT"`: SlugSubmitBusinessAudienceNetworkReport is the Composio tool slug for Submit Business Audience Network Report.
- `SlugSubmitBusinessBMReviewRequests` = `"METAADS_SUBMIT_BUSINESS_BM_REVIEW_REQUESTS"`: SlugSubmitBusinessBMReviewRequests is the Composio tool slug for Submit Business Bm Review Requests.
- `SlugSubmitCatalogItemBatch` = `"METAADS_SUBMIT_CATALOG_ITEM_BATCH"`: SlugSubmitCatalogItemBatch is the Composio tool slug for Submit Catalog Item Batch.
- `SlugSubscribeAdAccountSubscribedApps` = `"METAADS_SUBSCRIBE_AD_ACCOUNT_SUBSCRIBED_APPS"`: SlugSubscribeAdAccountSubscribedApps is the Composio tool slug for Subscribe Ad Account Subscribed Apps.
- `SlugTranslateAdAccountValueRules` = `"METAADS_TRANSLATE_AD_ACCOUNT_VALUE_RULES"`: SlugTranslateAdAccountValueRules is the Composio tool slug for Translate Ad Account Value Rules.
- `SlugUnshareCustomAudienceAdAccounts` = `"METAADS_UNSHARE_CUSTOM_AUDIENCE_AD_ACCOUNTS"`: SlugUnshareCustomAudienceAdAccounts is the Composio tool slug for Unshare Custom Audience Ad Accounts.
- `SlugUpdateAdAccount` = `"METAADS_UPDATE_AD_ACCOUNT"`: SlugUpdateAdAccount is the Composio tool slug for Update Ad Account.
- `SlugUpdateAdAccountBrandSafetyFilters` = `"METAADS_UPDATE_AD_ACCOUNT_BRAND_SAFETY_CONTENT_FILTER_LEVELS"`: SlugUpdateAdAccountBrandSafetyFilters is the Composio tool slug for Update Ad Account Brand Safety Content Filter Levels.
- `SlugUpdateAdAccountControls` = `"METAADS_UPDATE_AD_ACCOUNT_ACCOUNT_CONTROLS"`: SlugUpdateAdAccountControls is the Composio tool slug for Update Ad Account Account Controls.
- `SlugUpdateAdAccountTracking` = `"METAADS_UPDATE_AD_ACCOUNT_TRACKING"`: SlugUpdateAdAccountTracking is the Composio tool slug for Update Ad Account Tracking.
- `SlugUpdateAdCreative` = `"METAADS_UPDATE_AD_CREATIVE"`: SlugUpdateAdCreative is the Composio tool slug for Update Ad Creative.
- `SlugUpdateAdSetTargeting` = `"METAADS_UPDATE_AD_SET_TARGETING"`: SlugUpdateAdSetTargeting is the Composio tool slug for Update Ad Set Targeting.
- `SlugUpdateAdStudy` = `"METAADS_UPDATE_AD_STUDY"`: SlugUpdateAdStudy is the Composio tool slug for Update Ad Study.
- `SlugUpdateAdVideo` = `"METAADS_UPDATE_AD_VIDEO"`: SlugUpdateAdVideo is the Composio tool slug for Update Ad Video.
- `SlugUpdateBusiness` = `"METAADS_UPDATE_BUSINESS"`: SlugUpdateBusiness is the Composio tool slug for Update Business.
- `SlugUpdateBusinessCPASBusinessSetupConfig` = `"METAADS_UPDATE_BUSINESS_CPAS_BUSINESS_SETUP_CONFIG"`: SlugUpdateBusinessCPASBusinessSetupConfig is the Composio tool slug for Update Business Cpas Business Setup Config.
- `SlugUpdateBusinessManagedPartnerBusinessSetup` = `"METAADS_UPDATE_BUSINESS_MANAGED_PARTNER_BUSINESS_SETUP"`: SlugUpdateBusinessManagedPartnerBusinessSetup is the Composio tool slug for Update Business Managed Partner Business Setup.
- `SlugUpdateBusinessPartnerPremiumOptions` = `"METAADS_UPDATE_BUSINESS_PARTNER_PREMIUM_OPTIONS"`: SlugUpdateBusinessPartnerPremiumOptions is the Composio tool slug for Update Business Partner Premium Options.
- `SlugUpdateBusinessUser` = `"METAADS_UPDATE_BUSINESS_USER"`: SlugUpdateBusinessUser is the Composio tool slug for Update Business User.
- `SlugUpdateCampaign` = `"METAADS_UPDATE_CAMPAIGN"`: SlugUpdateCampaign is the Composio tool slug for Update Campaign.
- `SlugUpdateCustomAudience` = `"METAADS_UPDATE_CUSTOM_AUDIENCE"`: SlugUpdateCustomAudience is the Composio tool slug for Update Custom Audience.
- `SlugUpdateCustomConversion` = `"METAADS_UPDATE_CUSTOM_CONVERSION"`: SlugUpdateCustomConversion is the Composio tool slug for Update Custom Conversion.
- `SlugUpdateLeadForm` = `"METAADS_UPDATE_LEAD_FORM"`: SlugUpdateLeadForm is the Composio tool slug for Update Lead Form.
- `SlugUpdatePixel` = `"METAADS_UPDATE_PIXEL"`: SlugUpdatePixel is the Composio tool slug for Update Pixel.
- `SlugUpdatePixelAHPConfigs` = `"METAADS_UPDATE_PIXEL_AHP_CONFIGS"`: SlugUpdatePixelAHPConfigs is the Composio tool slug for Update Pixel Ahp Configs.
- `SlugUploadAdImage` = `"METAADS_UPLOAD_AD_IMAGE"`: SlugUploadAdImage is the Composio tool slug for Upload Ad Image.
- `SlugUploadAdVideoCaptions` = `"METAADS_UPLOAD_AD_VIDEO_CAPTIONS"`: SlugUploadAdVideoCaptions is the Composio tool slug for Upload Ad Video Captions.
- `SlugUploadAdVideoThumbnails` = `"METAADS_UPLOAD_AD_VIDEO_THUMBNAILS"`: SlugUploadAdVideoThumbnails is the Composio tool slug for Upload Ad Video Thumbnails.
- `SlugUploadBusinessImages` = `"METAADS_UPLOAD_BUSINESS_IMAGES"`: SlugUploadBusinessImages is the Composio tool slug for Upload Business Images.
- `SlugUploadBusinessVideos` = `"METAADS_UPLOAD_BUSINESS_VIDEOS"`: SlugUploadBusinessVideos is the Composio tool slug for Upload Business Videos.
- `SlugUploadCustomAudienceUsers` = `"METAADS_UPLOAD_CUSTOM_AUDIENCE_USERS"`: SlugUploadCustomAudienceUsers is the Composio tool slug for Upload Custom Audience Users.
- `SlugUpsertCatalogProduct` = `"METAADS_UPSERT_CATALOG_PRODUCT"`: SlugUpsertCatalogProduct is the Composio tool slug for Upsert Catalog Product.
- `SlugValidateAdAccountTargeting` = `"METAADS_VALIDATE_AD_ACCOUNT_TARGETING"`: SlugValidateAdAccountTargeting is the Composio tool slug for Validate Ad Account Targeting.
- `Version` = `"0.2.1"`: Version is the semantic version of the meta-ads-composio-sdk-go module.

### Variáveis e Erros

- `ErrAccountMismatch`: ErrAccountMismatch is returned when an explicit AccountID differs from the
- `ErrActivationConfirmationRequired`: ErrActivationConfirmationRequired is returned by [Client.ActivateObject]
- `ErrBudgetChangeConfirmationRequired`: ErrBudgetChangeConfirmationRequired is returned by [Client.AdjustBudget]
- `ErrCurrencyMismatch`: ErrCurrencyMismatch is returned when a [Money] currency does not match the
- `ErrDeleteConfirmationRequired`: ErrDeleteConfirmationRequired is returned by [Client.DeleteObject] when
- `ErrIncompleteActivationPreview`: ErrIncompleteActivationPreview is returned by [Client.ActivateObject] when
- `ErrInvalidMoney`: ErrInvalidMoney is returned when a [Money] value has a non-positive amount
- `ErrInvalidPhone`: ErrInvalidPhone is returned when a phone number for a custom audience does
- `ErrProviderAPI`: ErrProviderAPI matches any [*ProviderError] returned when a Meta Ads tool
- `ErrRepeatedCursor`: ErrRepeatedCursor is returned by paginated helpers when Meta Ads returns a
- `ErrUnknownCurrency`: ErrUnknownCurrency is returned when a currency code is not in the supported
- `ErrUnrecognizedResponse`: ErrUnrecognizedResponse is returned by high-level helpers when a tool
- `ErrUnsupportedAdSetBudgetUpdate`: ErrUnsupportedAdSetBudgetUpdate is returned by [Client.AdjustBudget] when a
- `ErrWriteRejected`: ErrWriteRejected is returned when a write action returned HTTP 200 with
- `ErrWriteResultUncertain`: ErrWriteResultUncertain is returned when a write action succeeded without

### Funções

```go
func CurrencyOffset(code string) (int64, error)
```

- **Parâmetros:** `code string`
- **Retornos:** `int64`, `error`

CurrencyOffset returns the Meta Marketing API currency offset (1 for
zero-decimal currencies, 100 for standard two-decimal currencies).
Unknown currencies return [ErrUnknownCurrency].

```go
func HashSHA256(normalized string) string
```

- **Parâmetros:** `normalized string`
- **Retornos:** `string`

HashSHA256 returns the lowercase 64-character hexadecimal SHA-256 digest of
a normalized UTF-8 string. Empty strings return "".

```go
func NormalizeEmail(email string) string
```

- **Parâmetros:** `email string`
- **Retornos:** `string`

NormalizeEmail normalizes an email address according to Meta Custom Audience
rules: trim whitespace and convert to lowercase UTF-8 (preserving dots and
'+' sub-addressing).

```go
func NormalizeName(name string) string
```

- **Parâmetros:** `name string`
- **Retornos:** `string`

NormalizeName normalizes a first or last name according to Meta Custom
Audience UTF-8 rules: converts to lowercase UTF-8 and keeps Unicode letters
(preserving accented characters such as á, é, ç, ñ), stripping spaces,
punctuation, digits, and symbols.

```go
func NormalizePhone(phone string) (string, error)
```

- **Parâmetros:** `phone string`
- **Retornos:** `string`, `error`

NormalizePhone normalizes a phone number according to Meta Custom Audience
rules: requires an explicit leading '+' country code (never guesses a
country code), strips formatting symbols/spaces, and returns digits only.
Rejects numbers without '+' or outside the E.164 digit length (8-15).

### Tipos

#### `type AcceptAdAccountCustomAudienceTermsParams` (struct)

```go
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
```

AcceptAdAccountCustomAudienceTermsParams holds input parameters for [Client.AcceptAdAccountCustomAudienceTerms] (METAADS_ACCEPT_AD_ACCOUNT_CUSTOM_AUDIENCE_TERMS).

**Campos:**

- `TosID` (`string`) — tag ``json:"tos_id"``: TosID: The current Meta terms identifier explicitly supplied and approved by the account owner or their approved Meta integration for this...
- `BusinessID` (`string`) — tag ``json:"business_id,omitzero"``: BusinessID: Optional identifier of the business accepting the terms for this ad account; use an existing business ID.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.
- `ConfirmAcceptance` (`bool`) — tag ``json:"confirm_acceptance"``: ConfirmAcceptance: Set true only after the owner explicitly approves this legal action.

#### `type AcceptBusinessPixelTOSParams` (struct)

```go
type AcceptBusinessPixelTOSParams struct {
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
	// ConfirmAcceptance: Set true only after the owner explicitly approves this legal action.
	ConfirmAcceptance bool `json:"confirm_acceptance"`
}
```

AcceptBusinessPixelTOSParams holds input parameters for [Client.AcceptBusinessPixelTOS] (METAADS_ACCEPT_BUSINESS_PIXEL_TOS).

**Campos:**

- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Numeric ID of the business.
- `ConfirmAcceptance` (`bool`) — tag ``json:"confirm_acceptance"``: ConfirmAcceptance: Set true only after the owner explicitly approves this legal action.

#### `type ActionMetric` (struct)

```go
type ActionMetric struct {
	// ActionType is the Meta action type name (for example, "lead" or "purchase").
	ActionType string
	// Value is the exact numeric string returned by Meta without float64 conversion.
	Value string
}
```

ActionMetric holds a single conversion/action count returned in an insights
row without converting decimal text through float64.

**Campos:**

- `ActionType` (`string`): ActionType is the Meta action type name (for example, "lead" or "purchase").
- `Value` (`string`): Value is the exact numeric string returned by Meta without float64 conversion.

#### `type ActivateObjectRequest` (struct)

```go
type ActivateObjectRequest struct {
	// ObjectID is the numeric ID of the campaign, ad set, or ad.
	ObjectID string
	// ObjectType must be "CAMPAIGN", "AD_SET", or "AD".
	ObjectType string
	// AccountID is optional; if omitted, it is resolved from the object's account_id.
	AccountID string
	// DryRun previews budgets, schedule, and child spend impact without activating.
	DryRun bool
	// ConfirmActivation must be true when DryRun is false.
	ConfirmActivation bool
}
```

ActivateObjectRequest is the input for [Client.ActivateObject].

**Campos:**

- `ObjectID` (`string`): ObjectID is the numeric ID of the campaign, ad set, or ad.
- `ObjectType` (`string`): ObjectType must be "CAMPAIGN", "AD_SET", or "AD".
- `AccountID` (`string`): AccountID is optional; if omitted, it is resolved from the object's account_id.
- `DryRun` (`bool`): DryRun previews budgets, schedule, and child spend impact without activating.
- `ConfirmActivation` (`bool`): ConfirmActivation must be true when DryRun is false.

#### `type ActivationResult` (struct)

```go
type ActivationResult struct {
	// ObjectID is the target Meta object ID.
	ObjectID string
	// ObjectType is "CAMPAIGN", "AD_SET", or "AD".
	ObjectType string
	// Name is the target object name.
	Name string
	// PreviousStatus is the status before activation.
	PreviousStatus string
	// NewStatus is the status after the call ("ACTIVE" when activated).
	NewStatus string
	// Currency is the ad account currency code.
	Currency string
	// Timezone is the ad account timezone name.
	Timezone string
	// DailyBudget is the object-level daily budget, if configured.
	DailyBudget *Money
	// LifetimeBudget is the object-level lifetime budget, if configured.
	LifetimeBudget *Money
	// SpendCap is the object-level spend cap, if configured.
	SpendCap *Money
	// StartTime is the object start time, if configured.
	StartTime string
	// EndTime is the object end/stop time, if configured.
	EndTime string
	// ChildAdSets lists child ad sets and their budgets when ObjectType is CAMPAIGN.
	ChildAdSets []ChildAdSetBudget
	// ChildAds lists child ads when ObjectType is AD_SET.
	ChildAds []ChildAdSummary
	// ParentCampaign holds the parent campaign summary when ObjectType is AD.
	ParentCampaign *ParentObjectSummary
	// ParentAdSet holds the parent ad set summary when ObjectType is AD.
	ParentAdSet *ParentObjectSummary
	// EffectiveBudgetSource is "ad_set" or "campaign" for standalone AD activations.
	EffectiveBudgetSource string
	// EffectiveDailyBudget is the daily budget feeding a standalone AD, if any.
	EffectiveDailyBudget *Money
	// EffectiveLifetimeBudget is the lifetime budget feeding a standalone AD, if any.
	EffectiveLifetimeBudget *Money
	// WillSpendIDs lists IDs of child ad sets/ads (or the ad itself) that will start spending.
	WillSpendIDs []string
	// PausedChildren lists IDs of child ad sets/ads (or paused parents for AD) that prevent spend.
	PausedChildren []string
	// Activated reports whether SetAdObjectStatus(ACTIVE) succeeded with confirmation.
	Activated bool
	// LogIDs records every Composio log ID produced during the call.
	LogIDs []string
	// Raw holds the last raw JSON payload returned.
	Raw json.RawMessage
	// Raws holds all raw JSON payloads returned in order.
	Raws []json.RawMessage
}
```

ActivationResult holds the pre-activation budget/schedule preview and the
activation status from [Client.ActivateObject].

**Campos:**

- `ObjectID` (`string`): ObjectID is the target Meta object ID.
- `ObjectType` (`string`): ObjectType is "CAMPAIGN", "AD_SET", or "AD".
- `Name` (`string`): Name is the target object name.
- `PreviousStatus` (`string`): PreviousStatus is the status before activation.
- `NewStatus` (`string`): NewStatus is the status after the call ("ACTIVE" when activated).
- `Currency` (`string`): Currency is the ad account currency code.
- `Timezone` (`string`): Timezone is the ad account timezone name.
- `DailyBudget` (`*Money`): DailyBudget is the object-level daily budget, if configured.
- `LifetimeBudget` (`*Money`): LifetimeBudget is the object-level lifetime budget, if configured.
- `SpendCap` (`*Money`): SpendCap is the object-level spend cap, if configured.
- `StartTime` (`string`): StartTime is the object start time, if configured.
- `EndTime` (`string`): EndTime is the object end/stop time, if configured.
- `ChildAdSets` (`[]ChildAdSetBudget`): ChildAdSets lists child ad sets and their budgets when ObjectType is CAMPAIGN.
- `ChildAds` (`[]ChildAdSummary`): ChildAds lists child ads when ObjectType is AD_SET.
- `ParentCampaign` (`*ParentObjectSummary`): ParentCampaign holds the parent campaign summary when ObjectType is AD.
- `ParentAdSet` (`*ParentObjectSummary`): ParentAdSet holds the parent ad set summary when ObjectType is AD.
- `EffectiveBudgetSource` (`string`): EffectiveBudgetSource is "ad_set" or "campaign" for standalone AD activations.
- `EffectiveDailyBudget` (`*Money`): EffectiveDailyBudget is the daily budget feeding a standalone AD, if any.
- `EffectiveLifetimeBudget` (`*Money`): EffectiveLifetimeBudget is the lifetime budget feeding a standalone AD, if any.
- `WillSpendIDs` (`[]string`): WillSpendIDs lists IDs of child ad sets/ads (or the ad itself) that will start spending.
- `PausedChildren` (`[]string`): PausedChildren lists IDs of child ad sets/ads (or paused parents for AD) that prevent spend.
- `Activated` (`bool`): Activated reports whether SetAdObjectStatus(ACTIVE) succeeded with confirmation.
- `LogIDs` (`[]string`): LogIDs records every Composio log ID produced during the call.
- `Raw` (`json.RawMessage`): Raw holds the last raw JSON payload returned.
- `Raws` (`[]json.RawMessage`): Raws holds all raw JSON payloads returned in order.

#### `type AddBusinessPhoneNumbersParams` (struct)

```go
type AddBusinessPhoneNumbersParams struct {
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
	// PhoneNumber: Phone number to add, with country code, for example +14155550123.
	PhoneNumber string `json:"phone_number"`
}
```

AddBusinessPhoneNumbersParams holds input parameters for [Client.AddBusinessPhoneNumbers] (METAADS_ADD_BUSINESS_PHONE_NUMBERS).

**Campos:**

- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Numeric ID of the business.
- `PhoneNumber` (`string`) — tag ``json:"phone_number"``: PhoneNumber: Phone number to add, with country code, for example +14155550123.

#### `type AdjustBudgetRequest` (struct)

```go
type AdjustBudgetRequest struct {
	// ObjectID is the numeric ID of the campaign or ad set.
	ObjectID string
	// ObjectType must be "CAMPAIGN" or "AD_SET".
	ObjectType string
	// AccountID is optional; if omitted, it is resolved from the object's account_id.
	AccountID string
	// DailyBudget updates the campaign's daily budget (CAMPAIGN only; mutually exclusive with LifetimeBudget).
	DailyBudget *Money
	// LifetimeBudget updates the campaign's lifetime budget (CAMPAIGN only; mutually exclusive with DailyBudget).
	LifetimeBudget *Money
	// SpendCap updates the campaign's spend cap (CAMPAIGN only).
	// Removing a campaign spend cap is not supported by UpdateCampaign (which
	// accepts only a positive number); see docs/guia.md.
	SpendCap *Money
	// TemporarySchedule schedules a temporary budget increase on a CBO campaign or AD_SET.
	TemporarySchedule *BudgetScheduleInput
	// ConfirmBudgetChange must be true when increasing any budget, switching between
	// daily and lifetime budgets, or scheduling a temporary increase.
	ConfirmBudgetChange bool
}
```

AdjustBudgetRequest is the input for [Client.AdjustBudget].

**Campos:**

- `ObjectID` (`string`): ObjectID is the numeric ID of the campaign or ad set.
- `ObjectType` (`string`): ObjectType must be "CAMPAIGN" or "AD_SET".
- `AccountID` (`string`): AccountID is optional; if omitted, it is resolved from the object's account_id.
- `DailyBudget` (`*Money`): DailyBudget updates the campaign's daily budget (CAMPAIGN only; mutually exclusive with LifetimeBudget).
- `LifetimeBudget` (`*Money`): LifetimeBudget updates the campaign's lifetime budget (CAMPAIGN only; mutually exclusive with DailyBudget).
- `SpendCap` (`*Money`): SpendCap updates the campaign's spend cap (CAMPAIGN only).
- `TemporarySchedule` (`*BudgetScheduleInput`): TemporarySchedule schedules a temporary budget increase on a CBO campaign or AD_SET.
- `ConfirmBudgetChange` (`bool`): ConfirmBudgetChange must be true when increasing any budget, switching between

#### `type AdjustBudgetResult` (struct)

```go
type AdjustBudgetResult struct {
	// ObjectID is the campaign or ad set ID.
	ObjectID string
	// ObjectType is "CAMPAIGN" or "AD_SET".
	ObjectType string
	// Currency is the ad account currency code.
	Currency string
	// PreviousDailyBudget is the daily budget before the change, if set.
	PreviousDailyBudget *Money
	// PreviousLifetimeBudget is the lifetime budget before the change, if set.
	PreviousLifetimeBudget *Money
	// PreviousSpendCap is the spend cap before the change, if set.
	PreviousSpendCap *Money
	// NewDailyBudget is the new daily budget, populated only after write confirmation.
	NewDailyBudget *Money
	// NewLifetimeBudget is the new lifetime budget, populated only after write confirmation.
	NewLifetimeBudget *Money
	// NewSpendCap is the new spend cap, populated only after write confirmation.
	NewSpendCap *Money
	// ScheduleID is the created budget schedule ID when TemporarySchedule was used.
	ScheduleID string
	// ConfirmationReasons lists why explicit confirmation was required, if any.
	ConfirmationReasons []string
	// LogIDs records every Composio log ID produced during the call.
	LogIDs []string
	// Raw holds the last raw JSON payload returned.
	Raw json.RawMessage
	// Raws holds all raw JSON payloads returned in order.
	Raws []json.RawMessage
}
```

AdjustBudgetResult holds the before/after budget details from [Client.AdjustBudget].

**Campos:**

- `ObjectID` (`string`): ObjectID is the campaign or ad set ID.
- `ObjectType` (`string`): ObjectType is "CAMPAIGN" or "AD_SET".
- `Currency` (`string`): Currency is the ad account currency code.
- `PreviousDailyBudget` (`*Money`): PreviousDailyBudget is the daily budget before the change, if set.
- `PreviousLifetimeBudget` (`*Money`): PreviousLifetimeBudget is the lifetime budget before the change, if set.
- `PreviousSpendCap` (`*Money`): PreviousSpendCap is the spend cap before the change, if set.
- `NewDailyBudget` (`*Money`): NewDailyBudget is the new daily budget, populated only after write confirmation.
- `NewLifetimeBudget` (`*Money`): NewLifetimeBudget is the new lifetime budget, populated only after write confirmation.
- `NewSpendCap` (`*Money`): NewSpendCap is the new spend cap, populated only after write confirmation.
- `ScheduleID` (`string`): ScheduleID is the created budget schedule ID when TemporarySchedule was used.
- `ConfirmationReasons` (`[]string`): ConfirmationReasons lists why explicit confirmation was required, if any.
- `LogIDs` (`[]string`): LogIDs records every Composio log ID produced during the call.
- `Raw` (`json.RawMessage`): Raw holds the last raw JSON payload returned.
- `Raws` (`[]json.RawMessage`): Raws holds all raw JSON payloads returned in order.

#### `type ApplyAdAccountRecommendationsParams` (struct)

```go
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
```

ApplyAdAccountRecommendationsParams holds input parameters for [Client.ApplyAdAccountRecommendations] (METAADS_APPLY_AD_ACCOUNT_RECOMMENDATIONS).

**Campos:**

- `ExtraData` (`json.RawMessage`) — tag ``json:"extra_data,omitzero"``: ExtraData: Optional supplementary recommendation data; Meta does not document its member format; usually omit.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.
- `MusicParameters` (`json.RawMessage`) — tag ``json:"music_parameters,omitzero"``: MusicParameters: Optional music recommendation options; Meta does not document their member format; usually omit.
- `AutoflowParameters` (`json.RawMessage`) — tag ``json:"autoflow_parameters,omitzero"``: AutoflowParameters: Optional autoflow recommendation options; Meta does not document their member format; usually omit.
- `FragmentationParameters` (`json.RawMessage`) — tag ``json:"fragmentation_parameters,omitzero"``: FragmentationParameters: Optional campaign-fragmentation options; Meta does not document their member format; usually omit.
- `RecommendationSignature` (`string`) — tag ``json:"recommendation_signature"``: RecommendationSignature: recommendation_signature of the recommendation to apply, returned by METAADS_LIST_AD_ACCOUNT_RECOMMENDATIONS.
- `AscFragmentationParameters` (`json.RawMessage`) — tag ``json:"asc_fragmentation_parameters,omitzero"``: AscFragmentationParameters: Optional Advantage+ campaign-fragmentation options; Meta does not document their member format; usually omit.
- `ScaleGoodCampaignParameters` (`json.RawMessage`) — tag ``json:"scale_good_campaign_parameters,omitzero"``: ScaleGoodCampaignParameters: Optional options for scaling a recommended campaign; Meta does not document their member format; usually omit.

#### `type AssignAdAccountAgenciesParams` (struct)

```go
type AssignAdAccountAgenciesParams struct {
	// Business: Numeric business ID of the agency that gets access (not the business that owns the account).
	Business string `json:"business"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
	// PermittedTasks: List of ad account tasks to grant the agency.
	PermittedTasks []string `json:"permitted_tasks,omitzero"`
}
```

AssignAdAccountAgenciesParams holds input parameters for [Client.AssignAdAccountAgencies] (METAADS_ASSIGN_AD_ACCOUNT_AGENCIES).

**Campos:**

- `Business` (`string`) — tag ``json:"business"``: Business: Numeric business ID of the agency that gets access (not the business that owns the account).
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.
- `PermittedTasks` (`[]string`) — tag ``json:"permitted_tasks,omitzero"``: PermittedTasks: List of ad account tasks to grant the agency.

#### `type AssignAdAccountAssignedUsersParams` (struct)

```go
type AssignAdAccountAssignedUsersParams struct {
	// User: Business user id or system user id.
	User string `json:"user"`
	// Tasks: AdAccount permission tasks to assign this user.
	Tasks []string `json:"tasks,omitzero"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
}
```

AssignAdAccountAssignedUsersParams holds input parameters for [Client.AssignAdAccountAssignedUsers] (METAADS_ASSIGN_AD_ACCOUNT_ASSIGNED_USERS).

**Campos:**

- `User` (`string`) — tag ``json:"user"``: User: Business user id or system user id.
- `Tasks` (`[]string`) — tag ``json:"tasks,omitzero"``: Tasks: AdAccount permission tasks to assign this user.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.

#### `type AssignAdObjectLabelsParams` (struct)

```go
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
```

AssignAdObjectLabelsParams holds input parameters for [Client.AssignAdObjectLabels] (METAADS_ASSIGN_AD_OBJECT_LABELS).

**Campos:**

- `Adlabels` (`[]json.RawMessage`) — tag ``json:"adlabels"``: Adlabels: Label association specifications.
- `ObjectID` (`string`) — tag ``json:"object_id"``: ObjectID: Numeric ID of the existing ad, ad set, campaign, or ad creative.
- `ObjectType` (`string`) — tag ``json:"object_type"``: ObjectType: Target type for local option validation; not sent to Meta.
- `ExecutionOptions` (`[]string`) — tag ``json:"execution_options,omitzero"``: ExecutionOptions: Optional validate_only for ads, ad sets, and campaigns.

#### `type AssignAdVideoCollaboratorsParams` (struct)

```go
type AssignAdVideoCollaboratorsParams struct {
	// TargetID: Numeric ID of the Page to invite as collaborator.
	TargetID string `json:"target_id"`
	// AdVideoID: Numeric ID of the ad video.
	AdVideoID string `json:"ad_video_id"`
}
```

AssignAdVideoCollaboratorsParams holds input parameters for [Client.AssignAdVideoCollaborators] (METAADS_ASSIGN_AD_VIDEO_COLLABORATORS).

**Campos:**

- `TargetID` (`string`) — tag ``json:"target_id"``: TargetID: Numeric ID of the Page to invite as collaborator.
- `AdVideoID` (`string`) — tag ``json:"ad_video_id"``: AdVideoID: Numeric ID of the ad video.

#### `type AssignPixelAgenciesParams` (struct)

```go
type AssignPixelAgenciesParams struct {
	// Business: Numeric business ID of the existing agency that gets access to the Pixel.
	Business string `json:"business"`
	// AdsPixelID: Numeric ID of the pixel.
	AdsPixelID string `json:"ads_pixel_id"`
	// PermittedTasks: Array of tasks granted to the agency on this Pixel: ADVERTISE, ANALYZE, EDIT or UPLOAD.
	PermittedTasks []string `json:"permitted_tasks"`
}
```

AssignPixelAgenciesParams holds input parameters for [Client.AssignPixelAgencies] (METAADS_ASSIGN_PIXEL_AGENCIES).

**Campos:**

- `Business` (`string`) — tag ``json:"business"``: Business: Numeric business ID of the existing agency that gets access to the Pixel.
- `AdsPixelID` (`string`) — tag ``json:"ads_pixel_id"``: AdsPixelID: Numeric ID of the pixel.
- `PermittedTasks` (`[]string`) — tag ``json:"permitted_tasks"``: PermittedTasks: Array of tasks granted to the agency on this Pixel: ADVERTISE, ANALYZE, EDIT or UPLOAD.

#### `type AssignPixelAssignedUsersParams` (struct)

```go
type AssignPixelAssignedUsersParams struct {
	// User: Business user ID or system user ID, from METAADS_LIST_BUSINESS_USERS or METAADS_LIST_SYSTEM_USERS.
	User string `json:"user"`
	// Tasks: List of Pixel tasks to grant, such as ANALYZE for analysis, EDIT for management or UPLOAD for event uploads.
	Tasks []string `json:"tasks"`
	// AdsPixelID: Numeric ID of the pixel.
	AdsPixelID string `json:"ads_pixel_id"`
}
```

AssignPixelAssignedUsersParams holds input parameters for [Client.AssignPixelAssignedUsers] (METAADS_ASSIGN_PIXEL_ASSIGNED_USERS).

**Campos:**

- `User` (`string`) — tag ``json:"user"``: User: Business user ID or system user ID, from METAADS_LIST_BUSINESS_USERS or METAADS_LIST_SYSTEM_USERS.
- `Tasks` (`[]string`) — tag ``json:"tasks"``: Tasks: List of Pixel tasks to grant, such as ANALYZE for analysis, EDIT for management or UPLOAD for event uploads.
- `AdsPixelID` (`string`) — tag ``json:"ads_pixel_id"``: AdsPixelID: Numeric ID of the pixel.

#### `type AssociateBusinessClientAppsParams` (struct)

```go
type AssociateBusinessClientAppsParams struct {
	// AppID: Meta App ID as a string, not an object.
	AppID string `json:"app_id"`
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
}
```

AssociateBusinessClientAppsParams holds input parameters for [Client.AssociateBusinessClientApps] (METAADS_ASSOCIATE_BUSINESS_CLIENT_APPS).

**Campos:**

- `AppID` (`string`) — tag ``json:"app_id"``: AppID: Meta App ID as a string, not an object.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Numeric ID of the business.

#### `type AudienceMember` (struct)

```go
type AudienceMember struct {
	// Email is the contact email address (normalized and SHA-256 hashed by the SDK).
	Email string
	// Phone is the international phone number starting with '+' (normalized and SHA-256 hashed by the SDK).
	Phone string
	// FirstName is the contact first name (normalized UTF-8 and SHA-256 hashed by the SDK).
	FirstName string
	// LastName is the contact last name (normalized UTF-8 and SHA-256 hashed by the SDK).
	LastName string
	// ExternalID is an advertiser external identifier (sent unhashed per Meta documentation).
	ExternalID string
}
```

AudienceMember represents one person to add to a Meta Custom Audience.
Personal identifiers are masked in [AudienceMember.String] and
[AudienceMember.GoString].

**Campos:**

- `Email` (`string`): Email is the contact email address (normalized and SHA-256 hashed by the SDK).
- `Phone` (`string`): Phone is the international phone number starting with '+' (normalized and SHA-256 hashed by the SDK).
- `FirstName` (`string`): FirstName is the contact first name (normalized UTF-8 and SHA-256 hashed by the SDK).
- `LastName` (`string`): LastName is the contact last name (normalized UTF-8 and SHA-256 hashed by the SDK).
- `ExternalID` (`string`): ExternalID is an advertiser external identifier (sent unhashed per Meta documentation).

**Métodos:**

```go
func (m AudienceMember) GoString() string
```

- **Retornos:** `string`

GoString redacts all personal identifiers.

```go
func (m AudienceMember) String() string
```

- **Retornos:** `string`

String redacts all personal identifiers.

#### `type BrowseAdAccountTargetingOptionsParams` (struct)

```go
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
```

BrowseAdAccountTargetingOptionsParams holds input parameters for [Client.BrowseAdAccountTargetingOptions] (METAADS_BROWSE_AD_ACCOUNT_TARGETING_OPTIONS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `LimitType` (`string`) — tag ``json:"limit_type,omitzero"``: LimitType: Limit the type of audience to retrieve.
- `IsReserved` (`*bool`) — tag ``json:"is_reserved,omitzero"``: IsReserved: Optional reserved-buying targeting flag.
- `IsExclusion` (`*bool`) — tag ``json:"is_exclusion,omitzero"``: IsExclusion: Optional flag for browsing exclusion targeting.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.
- `IncludeNodes` (`*bool`) — tag ``json:"include_nodes,omitzero"``: IncludeNodes: Include searchable nodes, for example work or education entries.
- `ExcludedCategory` (`string`) — tag ``json:"excluded_category,omitzero"``: ExcludedCategory: Optional category string to exclude from browsing.
- `OptimizationGoal` (`string`) — tag ``json:"optimization_goal,omitzero"``: OptimizationGoal: Ad delivery optimization goal used when browsing targeting options; choose a supported uppercase value.
- `WhitelistedTypes` (`[]string`) — tag ``json:"whitelisted_types,omitzero"``: WhitelistedTypes: Array of targeting type names to allow in results, selected from the supported values.
- `RegulatedCountries` (`[]string`) — tag ``json:"regulated_countries,omitzero"``: RegulatedCountries: Array of two-letter country codes relevant to regulated advertising categories, such as US.
- `RegulatedCategories` (`[]string`) — tag ``json:"regulated_categories,omitzero"``: RegulatedCategories: The regulated categories of the campaign.

#### `type BudgetScheduleInput` (struct)

```go
type BudgetScheduleInput struct {
	// StartTime must be in the future and aligned to a 15-minute boundary.
	StartTime time.Time
	// EndTime must be aligned to a 15-minute boundary and at least 3 hours after StartTime.
	EndTime time.Time
	// AbsoluteIncrease increases the budget by a fixed Money amount (mutually exclusive with MultiplierPercent).
	AbsoluteIncrease *Money
	// MultiplierPercent increases the budget by a positive integer percentage (mutually exclusive with AbsoluteIncrease).
	MultiplierPercent *int64
}
```

BudgetScheduleInput configures a temporary budget increase via
[Client.CreateAdObjectBudgetSchedule] (supported for CBO campaigns and ad sets).

**Campos:**

- `StartTime` (`time.Time`): StartTime must be in the future and aligned to a 15-minute boundary.
- `EndTime` (`time.Time`): EndTime must be aligned to a 15-minute boundary and at least 3 hours after StartTime.
- `AbsoluteIncrease` (`*Money`): AbsoluteIncrease increases the budget by a fixed Money amount (mutually exclusive with MultiplierPercent).
- `MultiplierPercent` (`*int64`): MultiplierPercent increases the budget by a positive integer percentage (mutually exclusive with AbsoluteIncrease).

#### `type ChildAdSetBudget` (struct)

```go
type ChildAdSetBudget struct {
	// ID is the child ad set ID.
	ID string
	// Name is the child ad set name.
	Name string
	// Status is the configured ad set status.
	Status string
	// EffectiveStatus is the effective delivery status.
	EffectiveStatus string
	// DailyBudget is the ad set daily budget, if configured.
	DailyBudget *Money
	// LifetimeBudget is the ad set lifetime budget, if configured.
	LifetimeBudget *Money
	// StartTime is the ad set start time, if configured.
	StartTime string
	// EndTime is the ad set end time, if configured.
	EndTime string
	// WillSpend reports whether activating the parent campaign causes this ad set to spend.
	WillSpend bool
	// Ads lists the child ads belonging to this ad set.
	Ads []ChildAdSummary
}
```

ChildAdSetBudget describes a child ad set and its budget/ads inspected
during a campaign activation preview.

**Campos:**

- `ID` (`string`): ID is the child ad set ID.
- `Name` (`string`): Name is the child ad set name.
- `Status` (`string`): Status is the configured ad set status.
- `EffectiveStatus` (`string`): EffectiveStatus is the effective delivery status.
- `DailyBudget` (`*Money`): DailyBudget is the ad set daily budget, if configured.
- `LifetimeBudget` (`*Money`): LifetimeBudget is the ad set lifetime budget, if configured.
- `StartTime` (`string`): StartTime is the ad set start time, if configured.
- `EndTime` (`string`): EndTime is the ad set end time, if configured.
- `WillSpend` (`bool`): WillSpend reports whether activating the parent campaign causes this ad set to spend.
- `Ads` (`[]ChildAdSummary`): Ads lists the child ads belonging to this ad set.

#### `type ChildAdSummary` (struct)

```go
type ChildAdSummary struct {
	// ID is the child ad ID.
	ID string
	// Name is the child ad name.
	Name string
	// Status is the configured ad status.
	Status string
	// EffectiveStatus is the effective delivery status.
	EffectiveStatus string
	// WillSpend reports whether activating the parent causes this ad to spend.
	WillSpend bool
}
```

ChildAdSummary describes a child ad inspected during an activation preview.

**Campos:**

- `ID` (`string`): ID is the child ad ID.
- `Name` (`string`): Name is the child ad name.
- `Status` (`string`): Status is the configured ad status.
- `EffectiveStatus` (`string`): EffectiveStatus is the effective delivery status.
- `WillSpend` (`bool`): WillSpend reports whether activating the parent causes this ad to spend.

#### `type ClaimBusinessCustomConversionsParams` (struct)

```go
type ClaimBusinessCustomConversionsParams struct {
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
	// CustomConversionID: Custom conversion ID the business claims.
	CustomConversionID string `json:"custom_conversion_id"`
}
```

ClaimBusinessCustomConversionsParams holds input parameters for [Client.ClaimBusinessCustomConversions] (METAADS_CLAIM_BUSINESS_CUSTOM_CONVERSIONS).

**Campos:**

- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Numeric ID of the business.
- `CustomConversionID` (`string`) — tag ``json:"custom_conversion_id"``: CustomConversionID: Custom conversion ID the business claims.

#### `type ClaimBusinessOwnedAdAccountsParams` (struct)

```go
type ClaimBusinessOwnedAdAccountsParams struct {
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
	// AdaccountID: Ad account to claim, in the form act_<AD_ACCOUNT_ID>.
	AdaccountID string `json:"adaccount_id"`
}
```

ClaimBusinessOwnedAdAccountsParams holds input parameters for [Client.ClaimBusinessOwnedAdAccounts] (METAADS_CLAIM_BUSINESS_OWNED_AD_ACCOUNTS).

**Campos:**

- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Numeric ID of the business.
- `AdaccountID` (`string`) — tag ``json:"adaccount_id"``: AdaccountID: Ad account to claim, in the form act_<AD_ACCOUNT_ID>.

#### `type ClaimBusinessOwnedAppsParams` (struct)

```go
type ClaimBusinessOwnedAppsParams struct {
	// AppID: Meta App ID as a string, not an object.
	AppID string `json:"app_id"`
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
}
```

ClaimBusinessOwnedAppsParams holds input parameters for [Client.ClaimBusinessOwnedApps] (METAADS_CLAIM_BUSINESS_OWNED_APPS).

**Campos:**

- `AppID` (`string`) — tag ``json:"app_id"``: AppID: Meta App ID as a string, not an object.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Numeric ID of the business.

#### `type ClaimBusinessOwnedPagesParams` (struct)

```go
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
```

ClaimBusinessOwnedPagesParams holds input parameters for [Client.ClaimBusinessOwnedPages] (METAADS_CLAIM_BUSINESS_OWNED_PAGES).

**Campos:**

- `Code` (`string`) — tag ``json:"code,omitzero"``: Code: Optional Page-claim code; Meta does not document its value format; usually omit.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Numeric ID of the Facebook Page to claim.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Numeric ID of the business.
- `EntryPoint` (`string`) — tag ``json:"entry_point,omitzero"``: EntryPoint: Optional entry point label for the request; usually omit.

#### `type Client` (struct)

```go
type Client struct {
	// composio is the underlying Platform API v3.1 client.
	composio *composio.Client
	// version is the pinned Meta Ads toolkit version.
	version string
	// connectedAccountID is the optional default connected account ID.
	connectedAccountID string
	// userID is the optional default Composio user ID.
	userID string
	// now returns the current time; replaceable in tests.
	now func() time.Time
}
```

Client executes typed Meta Ads toolkit actions through a parent
[*composio.Client]. It is safe for concurrent use.

**Construtores:**

```go
func NewClient(base *composio.Client, opts ...Option) (*Client, error)
```

- **Parâmetros:** `base *composio.Client`, `opts ...Option`
- **Retornos:** `*Client`, `error`

NewClient constructs a typed Meta Ads [Client] backed by base.

```go
func NewClientFromEnv(opts ...Option) (*Client, error)
```

- **Parâmetros:** `opts ...Option`
- **Retornos:** `*Client`, `error`

NewClientFromEnv creates a Composio connection via
[composio.NewClientFromEnv] (reading COMPOSIO_API_KEY and related Composio
environment variables) and returns a configured Meta Ads [Client].

It also reads optional Meta Ads defaults from
COMPOSIO_METAADS_CONNECTED_ACCOUNT_ID, COMPOSIO_METAADS_USER_ID, and
COMPOSIO_METAADS_VERSION. Explicit [Option] values passed in opts take
precedence over environment variables.

**Métodos:**

```go
func (c *Client) AcceptAdAccountCustomAudienceTerms(ctx context.Context, in AcceptAdAccountCustomAudienceTermsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in AcceptAdAccountCustomAudienceTermsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

AcceptAdAccountCustomAudienceTerms executes METAADS_ACCEPT_AD_ACCOUNT_CUSTOM_AUDIENCE_TERMS (Accept Ad Account Custom Audience Terms).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) AcceptBusinessPixelTOS(ctx context.Context, in AcceptBusinessPixelTOSParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in AcceptBusinessPixelTOSParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

AcceptBusinessPixelTOS executes METAADS_ACCEPT_BUSINESS_PIXEL_TOS (Accept Business Pixel Tos).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) ActivateObject(ctx context.Context, req ActivateObjectRequest) (ActivationResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req ActivateObjectRequest`
- **Retornos:** `ActivationResult`, `error`

ActivateObject previews the object's budget, schedule, and child ad sets/ads
(reporting which children will actually start spending and which remain
paused) before setting its status to ACTIVE.

When DryRun is false, ConfirmActivation must be true. If child ad sets or
ads cannot be read completely (for example, truncated pagination), activation
is refused with [ErrIncompleteActivationPreview].

```go
func (c *Client) AddBusinessPhoneNumbers(ctx context.Context, in AddBusinessPhoneNumbersParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in AddBusinessPhoneNumbersParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

AddBusinessPhoneNumbers executes METAADS_ADD_BUSINESS_PHONE_NUMBERS (Add Business Phone Numbers).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) AdjustBudget(ctx context.Context, req AdjustBudgetRequest) (AdjustBudgetResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req AdjustBudgetRequest`
- **Retornos:** `AdjustBudgetResult`, `error`

AdjustBudget updates a campaign's budget/spend cap or schedules a temporary
budget increase on a CBO campaign or ad set.

Any budget increase, switch between daily and lifetime budgets, or temporary
budget schedule requires ConfirmBudgetChange=true.

```go
func (c *Client) ApplyAdAccountRecommendations(ctx context.Context, in ApplyAdAccountRecommendationsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ApplyAdAccountRecommendationsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ApplyAdAccountRecommendations executes METAADS_APPLY_AD_ACCOUNT_RECOMMENDATIONS (Apply Ad Account Recommendations).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) AssignAdAccountAgencies(ctx context.Context, in AssignAdAccountAgenciesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in AssignAdAccountAgenciesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

AssignAdAccountAgencies executes METAADS_ASSIGN_AD_ACCOUNT_AGENCIES (Assign Ad Account Agencies).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) AssignAdAccountAssignedUsers(ctx context.Context, in AssignAdAccountAssignedUsersParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in AssignAdAccountAssignedUsersParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

AssignAdAccountAssignedUsers executes METAADS_ASSIGN_AD_ACCOUNT_ASSIGNED_USERS (Assign Ad Account Assigned Users).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) AssignAdObjectLabels(ctx context.Context, in AssignAdObjectLabelsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in AssignAdObjectLabelsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

AssignAdObjectLabels executes METAADS_ASSIGN_AD_OBJECT_LABELS (Assign Ad Object Labels).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) AssignAdVideoCollaborators(ctx context.Context, in AssignAdVideoCollaboratorsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in AssignAdVideoCollaboratorsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

AssignAdVideoCollaborators executes METAADS_ASSIGN_AD_VIDEO_COLLABORATORS (Assign Ad Video Collaborators).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) AssignPixelAgencies(ctx context.Context, in AssignPixelAgenciesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in AssignPixelAgenciesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

AssignPixelAgencies executes METAADS_ASSIGN_PIXEL_AGENCIES (Assign Pixel Agencies).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) AssignPixelAssignedUsers(ctx context.Context, in AssignPixelAssignedUsersParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in AssignPixelAssignedUsersParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

AssignPixelAssignedUsers executes METAADS_ASSIGN_PIXEL_ASSIGNED_USERS (Assign Pixel Assigned Users).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) AssociateBusinessClientApps(ctx context.Context, in AssociateBusinessClientAppsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in AssociateBusinessClientAppsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

AssociateBusinessClientApps executes METAADS_ASSOCIATE_BUSINESS_CLIENT_APPS (Associate Business Client Apps).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) BrowseAdAccountTargetingOptions(ctx context.Context, in BrowseAdAccountTargetingOptionsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in BrowseAdAccountTargetingOptionsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

BrowseAdAccountTargetingOptions executes METAADS_BROWSE_AD_ACCOUNT_TARGETING_OPTIONS (Browse Ad Account Targeting Options).

```go
func (c *Client) ClaimBusinessCustomConversions(ctx context.Context, in ClaimBusinessCustomConversionsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ClaimBusinessCustomConversionsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ClaimBusinessCustomConversions executes METAADS_CLAIM_BUSINESS_CUSTOM_CONVERSIONS (Claim Business Custom Conversions).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) ClaimBusinessOwnedAdAccounts(ctx context.Context, in ClaimBusinessOwnedAdAccountsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ClaimBusinessOwnedAdAccountsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ClaimBusinessOwnedAdAccounts executes METAADS_CLAIM_BUSINESS_OWNED_AD_ACCOUNTS (Claim Business Owned Ad Accounts).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) ClaimBusinessOwnedApps(ctx context.Context, in ClaimBusinessOwnedAppsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ClaimBusinessOwnedAppsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ClaimBusinessOwnedApps executes METAADS_CLAIM_BUSINESS_OWNED_APPS (Claim Business Owned Apps).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) ClaimBusinessOwnedPages(ctx context.Context, in ClaimBusinessOwnedPagesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ClaimBusinessOwnedPagesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ClaimBusinessOwnedPages executes METAADS_CLAIM_BUSINESS_OWNED_PAGES (Claim Business Owned Pages).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) CopyAdObject(ctx context.Context, in CopyAdObjectParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CopyAdObjectParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CopyAdObject executes METAADS_COPY_AD_OBJECT (Copy Ad Object).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateAd(ctx context.Context, in CreateAdParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateAdParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateAd executes METAADS_CREATE_AD (Create Ad).

WARNING: Calling this low-level method directly with Status "ACTIVE" (or
omitting Status when the account defaults to active) can create a live ad
that immediately incurs ad spend. Prefer [Client.CreatePausedCampaign] to
guarantee PAUSED creation.

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateAdAccountAdPlacePageSets(ctx context.Context, in CreateAdAccountAdPlacePageSetsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateAdAccountAdPlacePageSetsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateAdAccountAdPlacePageSets executes METAADS_CREATE_AD_ACCOUNT_AD_PLACE_PAGE_SETS (Create Ad Account Ad Place Page Sets).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateAdAccountAdPlacePageSetsAsync(ctx context.Context, in CreateAdAccountAdPlacePageSetsAsyncParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateAdAccountAdPlacePageSetsAsyncParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateAdAccountAdPlacePageSetsAsync executes METAADS_CREATE_AD_ACCOUNT_AD_PLACE_PAGE_SETS_ASYNC (Create Ad Account Ad Place Page Sets Async).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateAdAccountAsyncCreatives(ctx context.Context, in CreateAdAccountAsyncCreativesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateAdAccountAsyncCreativesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateAdAccountAsyncCreatives executes METAADS_CREATE_AD_ACCOUNT_ASYNC_CREATIVES (Create Ad Account Async Creatives).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateAdAccountBlockListDrafts(ctx context.Context, in CreateAdAccountBlockListDraftsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateAdAccountBlockListDraftsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateAdAccountBlockListDrafts executes METAADS_CREATE_AD_ACCOUNT_BLOCK_LIST_DRAFTS (Create Ad Account Block List Drafts).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateAdAccountLabels(ctx context.Context, in CreateAdAccountLabelsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateAdAccountLabelsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateAdAccountLabels executes METAADS_CREATE_AD_ACCOUNT_LABELS (Create Ad Account Labels).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateAdAccountMessageCampaign(ctx context.Context, in CreateAdAccountMessageCampaignParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateAdAccountMessageCampaignParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateAdAccountMessageCampaign executes METAADS_CREATE_AD_ACCOUNT_MESSAGE_CAMPAIGN (Create Ad Account Message Campaign).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) CreateAdAccountMessages(ctx context.Context, in CreateAdAccountMessagesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateAdAccountMessagesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateAdAccountMessages executes METAADS_CREATE_AD_ACCOUNT_MESSAGES (Create Ad Account Messages).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) CreateAdAccountPixels(ctx context.Context, in CreateAdAccountPixelsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateAdAccountPixelsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateAdAccountPixels executes METAADS_CREATE_AD_ACCOUNT_PIXELS (Create Ad Account Pixels).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateAdAccountPlayables(ctx context.Context, in CreateAdAccountPlayablesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateAdAccountPlayablesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateAdAccountPlayables executes METAADS_CREATE_AD_ACCOUNT_PLAYABLES (Create Ad Account Playables).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateAdAccountProductAudiences(ctx context.Context, in CreateAdAccountProductAudiencesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateAdAccountProductAudiencesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateAdAccountProductAudiences executes METAADS_CREATE_AD_ACCOUNT_PRODUCT_AUDIENCES (Create Ad Account Product Audiences).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateAdAccountPublisherBlockLists(ctx context.Context, in CreateAdAccountPublisherBlockListsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateAdAccountPublisherBlockListsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateAdAccountPublisherBlockLists executes METAADS_CREATE_AD_ACCOUNT_PUBLISHER_BLOCK_LISTS (Create Ad Account Publisher Block Lists).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateAdAccountReachFrequencyPredictions(ctx context.Context, in CreateAdAccountReachFrequencyPredictionsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateAdAccountReachFrequencyPredictionsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateAdAccountReachFrequencyPredictions executes METAADS_CREATE_AD_ACCOUNT_REACH_FREQUENCY_PREDICTIONS (Create Ad Account Reach Frequency Predictions).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateAdAccountRules(ctx context.Context, in CreateAdAccountRulesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateAdAccountRulesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateAdAccountRules executes METAADS_CREATE_AD_ACCOUNT_RULES (Create Ad Account Rules).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateAdAccountValueRuleSet(ctx context.Context, in CreateAdAccountValueRuleSetParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateAdAccountValueRuleSetParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateAdAccountValueRuleSet executes METAADS_CREATE_AD_ACCOUNT_VALUE_RULE_SET (Create Ad Account Value Rule Set).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateAdCreative(ctx context.Context, in CreateAdCreativeParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateAdCreativeParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateAdCreative executes METAADS_CREATE_AD_CREATIVE (Create Ad Creative).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateAdObjectBudgetSchedule(ctx context.Context, in CreateAdObjectBudgetScheduleParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateAdObjectBudgetScheduleParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateAdObjectBudgetSchedule executes METAADS_CREATE_AD_OBJECT_BUDGET_SCHEDULE (Create Ad Object Budget Schedule).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) CreateAdSet(ctx context.Context, in CreateAdSetParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateAdSetParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateAdSet executes METAADS_CREATE_AD_SET (Create Ad Set).

WARNING: Calling this low-level method directly with Status "ACTIVE" (or
omitting Status when the account defaults to active) can create a live ad
set that immediately incurs ad spend. Prefer [Client.CreatePausedCampaign]
to guarantee PAUSED creation.

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateAdStudy(ctx context.Context, in CreateAdStudyParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateAdStudyParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateAdStudy executes METAADS_CREATE_AD_STUDY (Create Ad Study).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateAdVideo(ctx context.Context, in CreateAdVideoParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateAdVideoParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateAdVideo executes METAADS_CREATE_AD_VIDEO (Create Ad Video).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateAdVideoComments(ctx context.Context, in CreateAdVideoCommentsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateAdVideoCommentsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateAdVideoComments executes METAADS_CREATE_AD_VIDEO_COMMENTS (Create Ad Video Comments).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateAdVideoPolls(ctx context.Context, in CreateAdVideoPollsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateAdVideoPollsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateAdVideoPolls executes METAADS_CREATE_AD_VIDEO_POLLS (Create Ad Video Polls).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateBusinessAdAccount(ctx context.Context, in CreateBusinessAdAccountParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateBusinessAdAccountParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateBusinessAdAccount executes METAADS_CREATE_BUSINESS_AD_ACCOUNT (Create Business Ad Account).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) CreateBusinessAdsDataset(ctx context.Context, in CreateBusinessAdsDatasetParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateBusinessAdsDatasetParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateBusinessAdsDataset executes METAADS_CREATE_BUSINESS_ADS_DATASET (Create Business Ads Dataset).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateBusinessAudienceNetworkApplication(ctx context.Context, in CreateBusinessAudienceNetworkApplicationParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateBusinessAudienceNetworkApplicationParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateBusinessAudienceNetworkApplication executes METAADS_CREATE_BUSINESS_AUDIENCE_NETWORK_APPLICATION (Create Business Audience Network Application).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateBusinessBlockListDrafts(ctx context.Context, in CreateBusinessBlockListDraftsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateBusinessBlockListDraftsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateBusinessBlockListDrafts executes METAADS_CREATE_BUSINESS_BLOCK_LIST_DRAFTS (Create Business Block List Drafts).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateBusinessCreativeFolders(ctx context.Context, in CreateBusinessCreativeFoldersParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateBusinessCreativeFoldersParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateBusinessCreativeFolders executes METAADS_CREATE_BUSINESS_CREATIVE_FOLDERS (Create Business Creative Folders).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateBusinessEventSourceGroups(ctx context.Context, in CreateBusinessEventSourceGroupsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateBusinessEventSourceGroupsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateBusinessEventSourceGroups executes METAADS_CREATE_BUSINESS_EVENT_SOURCE_GROUPS (Create Business Event Source Groups).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateBusinessManagedBusinesses(ctx context.Context, in CreateBusinessManagedBusinessesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateBusinessManagedBusinessesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateBusinessManagedBusinesses executes METAADS_CREATE_BUSINESS_MANAGED_BUSINESSES (Create Business Managed Businesses).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateBusinessManagedPartnerBusinesses(ctx context.Context, in CreateBusinessManagedPartnerBusinessesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateBusinessManagedPartnerBusinessesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateBusinessManagedPartnerBusinesses executes METAADS_CREATE_BUSINESS_MANAGED_PARTNER_BUSINESSES (Create Business Managed Partner Businesses).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateBusinessOwnedBusinesses(ctx context.Context, in CreateBusinessOwnedBusinessesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateBusinessOwnedBusinessesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateBusinessOwnedBusinesses executes METAADS_CREATE_BUSINESS_OWNED_BUSINESSES (Create Business Owned Businesses).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateBusinessOwnedProductCatalogs(ctx context.Context, in CreateBusinessOwnedProductCatalogsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateBusinessOwnedProductCatalogsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateBusinessOwnedProductCatalogs executes METAADS_CREATE_BUSINESS_OWNED_PRODUCT_CATALOGS (Create Business Owned Product Catalogs).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateBusinessPixels(ctx context.Context, in CreateBusinessPixelsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateBusinessPixelsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateBusinessPixels executes METAADS_CREATE_BUSINESS_PIXELS (Create Business Pixels).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateBusinessSystemUser(ctx context.Context, in CreateBusinessSystemUserParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateBusinessSystemUserParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateBusinessSystemUser executes METAADS_CREATE_BUSINESS_SYSTEM_USER (Create Business System User).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateBusinessUser(ctx context.Context, in CreateBusinessUserParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateBusinessUserParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateBusinessUser executes METAADS_CREATE_BUSINESS_USER (Create Business User).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateCampaign(ctx context.Context, in CreateCampaignParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateCampaignParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateCampaign executes METAADS_CREATE_CAMPAIGN (Create Campaign).

WARNING: Calling this low-level method directly with Status "ACTIVE" (or
omitting Status when the account defaults to active) can create a live
campaign that immediately incurs ad spend. Prefer
[Client.CreatePausedCampaign] to guarantee PAUSED creation.

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateCatalogProductSet(ctx context.Context, in CreateCatalogProductSetParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateCatalogProductSetParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateCatalogProductSet executes METAADS_CREATE_CATALOG_PRODUCT_SET (Create Catalog Product Set).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateCustomAudience(ctx context.Context, in CreateCustomAudienceParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateCustomAudienceParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateCustomAudience executes METAADS_CREATE_CUSTOM_AUDIENCE (Create Custom Audience).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateCustomConversion(ctx context.Context, in CreateCustomConversionParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateCustomConversionParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateCustomConversion executes METAADS_CREATE_CUSTOM_CONVERSION (Create Custom Conversion).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateCustomerAudience(ctx context.Context, req CreateAudienceRequest) (CreateAudienceResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req CreateAudienceRequest`
- **Retornos:** `CreateAudienceResult`, `error`

CreateCustomerAudience creates a customer-list Custom Audience
(subtype="CUSTOM") and optionally uploads normalized SHA-256 hashed members
in batches of up to 10,000.

NOTICE (LGPD / data protection): You must have explicit authorization and a
valid legal basis from the contacts before uploading personal data to Meta.

```go
func (c *Client) CreateLeadForm(ctx context.Context, in CreateLeadFormParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateLeadFormParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateLeadForm executes METAADS_CREATE_LEAD_FORM (Create Lead Form).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreatePausedCampaign(ctx context.Context, req CreatePausedCampaignRequest) (PausedCampaignResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req CreatePausedCampaignRequest`
- **Retornos:** `PausedCampaignResult`, `error`

CreatePausedCampaign creates a campaign (and optionally an ad set and an ad)
strictly in PAUSED status so no money is spent until explicitly activated
with [Client.ActivateObject].

All [Money] values are validated against the ad account's currency before
any write call is executed. Each write runs once without automatic retry.

```go
func (c *Client) CreateTestLead(ctx context.Context, in CreateTestLeadParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateTestLeadParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateTestLead executes METAADS_CREATE_TEST_LEAD (Create Test Lead).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) CreateUserBusinesses(ctx context.Context, in CreateUserBusinessesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateUserBusinessesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateUserBusinesses executes METAADS_CREATE_USER_BUSINESSES (Create User Businesses).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) CreateUserPage(ctx context.Context, in CreateUserPageParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateUserPageParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

CreateUserPage executes METAADS_CREATE_USER_PAGE (Create User Page).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) DeleteAdAccountCampaigns(ctx context.Context, in DeleteAdAccountCampaignsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteAdAccountCampaignsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteAdAccountCampaigns executes METAADS_DELETE_AD_ACCOUNT_CAMPAIGNS (Delete Ad Account Campaigns).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DeleteAdAccountVideos(ctx context.Context, in DeleteAdAccountVideosParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteAdAccountVideosParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteAdAccountVideos executes METAADS_DELETE_AD_ACCOUNT_VIDEOS (Delete Ad Account Videos).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DeleteAdImage(ctx context.Context, in DeleteAdImageParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteAdImageParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteAdImage executes METAADS_DELETE_AD_IMAGE (Delete Ad Image).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DeleteAdObject(ctx context.Context, in DeleteAdObjectParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteAdObjectParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteAdObject executes METAADS_DELETE_AD_OBJECT (Delete Ad Object).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DeleteAdVideo(ctx context.Context, in DeleteAdVideoParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteAdVideoParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteAdVideo executes METAADS_DELETE_AD_VIDEO (Delete Ad Video).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DeleteBusinessUser(ctx context.Context, in DeleteBusinessUserParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteBusinessUserParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteBusinessUser executes METAADS_DELETE_BUSINESS_USER (Delete Business User).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DeleteCampaign(ctx context.Context, in DeleteCampaignParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteCampaignParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteCampaign executes METAADS_DELETE_CAMPAIGN (Delete Campaign).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DeleteChildBusiness(ctx context.Context, in DeleteChildBusinessParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteChildBusinessParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteChildBusiness executes METAADS_DELETE_CHILD_BUSINESS (Delete Child Business).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DeleteCustomAudience(ctx context.Context, in DeleteCustomAudienceParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteCustomAudienceParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteCustomAudience executes METAADS_DELETE_CUSTOM_AUDIENCE (Delete Custom Audience).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DeleteCustomConversion(ctx context.Context, in DeleteCustomConversionParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteCustomConversionParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteCustomConversion executes METAADS_DELETE_CUSTOM_CONVERSION (Delete Custom Conversion).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DeleteLead(ctx context.Context, in DeleteLeadParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteLeadParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteLead executes METAADS_DELETE_LEAD (Delete Lead).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DeleteManagedPartnerBusiness(ctx context.Context, in DeleteManagedPartnerBusinessParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeleteManagedPartnerBusinessParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

DeleteManagedPartnerBusiness executes METAADS_DELETE_MANAGED_PARTNER_BUSINESS (Delete Managed Partner Business).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) DeleteObject(ctx context.Context, req DeleteObjectRequest) (DeleteObjectResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req DeleteObjectRequest`
- **Retornos:** `DeleteObjectResult`, `error`

DeleteObject deletes a campaign, ad set, ad, ad creative, or custom audience
in a single attempt. Requires ConfirmDelete=true.

```go
func (c *Client) EstimateAdAccountMessageDelivery(ctx context.Context, in EstimateAdAccountMessageDeliveryParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in EstimateAdAccountMessageDeliveryParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

EstimateAdAccountMessageDelivery executes METAADS_ESTIMATE_AD_ACCOUNT_MESSAGE_DELIVERY (Estimate Ad Account Message Delivery).

```go
func (c *Client) EstimateAdDelivery(ctx context.Context, in EstimateAdDeliveryParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in EstimateAdDeliveryParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

EstimateAdDelivery executes METAADS_ESTIMATE_AD_DELIVERY (Estimate Ad Delivery).

```go
func (c *Client) EstimateAdSetDelivery(ctx context.Context, in EstimateAdSetDeliveryParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in EstimateAdSetDeliveryParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

EstimateAdSetDelivery executes METAADS_ESTIMATE_AD_SET_DELIVERY (Estimate Ad Set Delivery).

```go
func (c *Client) EstimateAdSetMessageDelivery(ctx context.Context, in EstimateAdSetMessageDeliveryParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in EstimateAdSetMessageDeliveryParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

EstimateAdSetMessageDelivery executes METAADS_ESTIMATE_AD_SET_MESSAGE_DELIVERY (Estimate Ad Set Message Delivery).

```go
func (c *Client) EstimateTargetingReach(ctx context.Context, in EstimateTargetingReachParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in EstimateTargetingReachParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

EstimateTargetingReach executes METAADS_ESTIMATE_TARGETING_REACH (Estimate Targeting Reach).

```go
func (c *Client) FetchLeads(ctx context.Context, req FetchLeadsRequest) (LeadsResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req FetchLeadsRequest`
- **Retornos:** `LeadsResult`, `error`

FetchLeads downloads paginated leads for a Meta Ad or Leadgen Form.

```go
func (c *Client) FindAdAccountDeprecatedTargetingAdSets(ctx context.Context, in FindAdAccountDeprecatedTargetingAdSetsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in FindAdAccountDeprecatedTargetingAdSetsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

FindAdAccountDeprecatedTargetingAdSets executes METAADS_FIND_AD_ACCOUNT_DEPRECATED_TARGETING_AD_SETS (Find Ad Account Deprecated Targeting Ad Sets).

Deprecated: Marked deprecated in the Composio Meta Ads toolkit documentation. Prefer the non-deprecated replacement action.

```go
func (c *Client) FindAdAccountMatchedSearchApplications(ctx context.Context, in FindAdAccountMatchedSearchApplicationsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in FindAdAccountMatchedSearchApplicationsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

FindAdAccountMatchedSearchApplications executes METAADS_FIND_AD_ACCOUNT_MATCHED_SEARCH_APPLICATIONS (Find Ad Account Matched Search Applications).

```go
func (c *Client) FindAdObjectsByLabels(ctx context.Context, in FindAdObjectsByLabelsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in FindAdObjectsByLabelsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

FindAdObjectsByLabels executes METAADS_FIND_AD_OBJECTS_BY_LABELS (Find Ad Objects By Labels).

```go
func (c *Client) GenerateAdPreviews(ctx context.Context, in GenerateAdPreviewsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GenerateAdPreviewsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GenerateAdPreviews executes METAADS_GENERATE_AD_PREVIEWS (Generate Ad Previews).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) GetAdAccountAdSavedKeywords(ctx context.Context, in GetAdAccountAdSavedKeywordsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetAdAccountAdSavedKeywordsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetAdAccountAdSavedKeywords executes METAADS_GET_AD_ACCOUNT_AD_SAVED_KEYWORDS (Get Ad Account Ad Saved Keywords).

```go
func (c *Client) GetAdAccountAdsVolume(ctx context.Context, in GetAdAccountAdsVolumeParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetAdAccountAdsVolumeParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetAdAccountAdsVolume executes METAADS_GET_AD_ACCOUNT_ADS_VOLUME (Get Ad Account Ads Volume).

```go
func (c *Client) GetAdAccountAffectedAdSets(ctx context.Context, in GetAdAccountAffectedAdSetsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetAdAccountAffectedAdSetsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetAdAccountAffectedAdSets executes METAADS_GET_AD_ACCOUNT_AFFECTEDADSETS (Get Ad Account Affectedadsets).

```go
func (c *Client) GetAdAccountAsyncRequests(ctx context.Context, in GetAdAccountAsyncRequestsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetAdAccountAsyncRequestsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetAdAccountAsyncRequests executes METAADS_GET_AD_ACCOUNT_ASYNC_REQUESTS (Get Ad Account Async Requests).

```go
func (c *Client) GetAdAccountAudienceFunnel(ctx context.Context, in GetAdAccountAudienceFunnelParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetAdAccountAudienceFunnelParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetAdAccountAudienceFunnel executes METAADS_GET_AD_ACCOUNT_AUDIENCE_FUNNEL (Get Ad Account Audience Funnel).

```go
func (c *Client) GetAdAccountControls(ctx context.Context, in GetAdAccountControlsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetAdAccountControlsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetAdAccountControls executes METAADS_GET_AD_ACCOUNT_ACCOUNT_CONTROLS (Get Ad Account Account Controls).

```go
func (c *Client) GetAdAccountCustomAudienceTerms(ctx context.Context, in GetAdAccountCustomAudienceTermsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetAdAccountCustomAudienceTermsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetAdAccountCustomAudienceTerms executes METAADS_GET_AD_ACCOUNT_CUSTOM_AUDIENCE_TERMS (Get Ad Account Custom Audience Terms).

```go
func (c *Client) GetAdAccountDSARecommendations(ctx context.Context, in GetAdAccountDSARecommendationsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetAdAccountDSARecommendationsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetAdAccountDSARecommendations executes METAADS_GET_AD_ACCOUNT_DSA_RECOMMENDATIONS (Get Ad Account Dsa Recommendations).

```go
func (c *Client) GetAdAccountIOSFourteenCampaignLimits(ctx context.Context, in GetAdAccountIOSFourteenCampaignLimitsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetAdAccountIOSFourteenCampaignLimitsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetAdAccountIOSFourteenCampaignLimits executes METAADS_GET_AD_ACCOUNT_IOS_FOURTEEN_CAMPAIGN_LIMITS (Get Ad Account Ios Fourteen Campaign Limits).

```go
func (c *Client) GetAdAccountInstagramAccountsWithIABP(ctx context.Context, in GetAdAccountInstagramAccountsWithIABPParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetAdAccountInstagramAccountsWithIABPParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetAdAccountInstagramAccountsWithIABP executes METAADS_GET_AD_ACCOUNT_INSTAGRAM_ACCOUNTS_WITH_IABP (Get Ad Account Instagram Accounts With Iabp).

```go
func (c *Client) GetAdAccountMCMEConversions(ctx context.Context, in GetAdAccountMCMEConversionsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetAdAccountMCMEConversionsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetAdAccountMCMEConversions executes METAADS_GET_AD_ACCOUNT_MCME_CONVERSIONS (Get Ad Account Mcme Conversions).

```go
func (c *Client) GetAdAccountMaxBid(ctx context.Context, in GetAdAccountMaxBidParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetAdAccountMaxBidParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetAdAccountMaxBid executes METAADS_GET_AD_ACCOUNT_MAX_BID (Get Ad Account Max Bid).

```go
func (c *Client) GetAdAccountMinimumBudgets(ctx context.Context, in GetAdAccountMinimumBudgetsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetAdAccountMinimumBudgetsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetAdAccountMinimumBudgets executes METAADS_GET_AD_ACCOUNT_MINIMUM_BUDGETS (Get Ad Account Minimum Budgets).

```go
func (c *Client) GetAdAccountReachFrequencyPredictions(ctx context.Context, in GetAdAccountReachFrequencyPredictionsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetAdAccountReachFrequencyPredictionsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetAdAccountReachFrequencyPredictions executes METAADS_GET_AD_ACCOUNT_REACH_FREQUENCY_PREDICTIONS (Get Ad Account Reach Frequency Predictions).

```go
func (c *Client) GetAdAccountRuleHistory(ctx context.Context, in GetAdAccountRuleHistoryParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetAdAccountRuleHistoryParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetAdAccountRuleHistory executes METAADS_GET_AD_ACCOUNT_RULE_HISTORY (Get Ad Account Rule History).

```go
func (c *Client) GetAdAccountTargetingSentences(ctx context.Context, in GetAdAccountTargetingSentencesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetAdAccountTargetingSentencesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetAdAccountTargetingSentences executes METAADS_GET_AD_ACCOUNT_TARGETING_SENTENCES (Get Ad Account Targeting Sentences).

```go
func (c *Client) GetAdAccountTracking(ctx context.Context, in GetAdAccountTrackingParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetAdAccountTrackingParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetAdAccountTracking executes METAADS_GET_AD_ACCOUNT_TRACKING (Get Ad Account Tracking).

```go
func (c *Client) GetAdAccountValueRuleSet(ctx context.Context, in GetAdAccountValueRuleSetParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetAdAccountValueRuleSetParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetAdAccountValueRuleSet executes METAADS_GET_AD_ACCOUNT_VALUE_RULE_SET (Get Ad Account Value Rule Set).

```go
func (c *Client) GetAdAccounts(ctx context.Context, in GetAdAccountsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetAdAccountsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetAdAccounts executes METAADS_GET_AD_ACCOUNTS (Get Ad Accounts).

```go
func (c *Client) GetAdCreative(ctx context.Context, in GetAdCreativeParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetAdCreativeParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetAdCreative executes METAADS_GET_AD_CREATIVE (Get Ad Creative).

```go
func (c *Client) GetAdObjectTargetingSentences(ctx context.Context, in GetAdObjectTargetingSentencesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetAdObjectTargetingSentencesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetAdObjectTargetingSentences executes METAADS_GET_AD_OBJECT_TARGETING_SENTENCES (Get Ad Object Targeting Sentences).

```go
func (c *Client) GetAdPreview(ctx context.Context, in GetAdPreviewParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetAdPreviewParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetAdPreview executes METAADS_GET_AD_PREVIEW (Get Ad Preview).

```go
func (c *Client) GetAdSetAsyncAdRequests(ctx context.Context, in GetAdSetAsyncAdRequestsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetAdSetAsyncAdRequestsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetAdSetAsyncAdRequests executes METAADS_GET_AD_SET_ASYNC_AD_REQUESTS (Get Ad Set Async Ad Requests).

```go
func (c *Client) GetAdStudy(ctx context.Context, in GetAdStudyParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetAdStudyParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetAdStudy executes METAADS_GET_AD_STUDY (Get Ad Study).

```go
func (c *Client) GetAdVideoBoostAdsList(ctx context.Context, in GetAdVideoBoostAdsListParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetAdVideoBoostAdsListParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetAdVideoBoostAdsList executes METAADS_GET_AD_VIDEO_BOOST_ADS_LIST (Get Ad Video Boost Ads List).

```go
func (c *Client) GetAdVideoCaptions(ctx context.Context, in GetAdVideoCaptionsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetAdVideoCaptionsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetAdVideoCaptions executes METAADS_GET_AD_VIDEO_CAPTIONS (Get Ad Video Captions).

```go
func (c *Client) GetAdVideoCrosspostSharedPages(ctx context.Context, in GetAdVideoCrosspostSharedPagesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetAdVideoCrosspostSharedPagesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetAdVideoCrosspostSharedPages executes METAADS_GET_AD_VIDEO_CROSSPOST_SHARED_PAGES (Get Ad Video Crosspost Shared Pages).

```go
func (c *Client) GetAdVideoInsights(ctx context.Context, in GetAdVideoInsightsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetAdVideoInsightsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetAdVideoInsights executes METAADS_GET_AD_VIDEO_INSIGHTS (Get Ad Video Insights).

```go
func (c *Client) GetAdVideoLikes(ctx context.Context, in GetAdVideoLikesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetAdVideoLikesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetAdVideoLikes executes METAADS_GET_AD_VIDEO_LIKES (Get Ad Video Likes).

```go
func (c *Client) GetAdVideoPollSettings(ctx context.Context, in GetAdVideoPollSettingsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetAdVideoPollSettingsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetAdVideoPollSettings executes METAADS_GET_AD_VIDEO_POLL_SETTINGS (Get Ad Video Poll Settings).

```go
func (c *Client) GetAdVideoPolls(ctx context.Context, in GetAdVideoPollsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetAdVideoPollsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetAdVideoPolls executes METAADS_GET_AD_VIDEO_POLLS (Get Ad Video Polls).

```go
func (c *Client) GetAdVideoSponsorTags(ctx context.Context, in GetAdVideoSponsorTagsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetAdVideoSponsorTagsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetAdVideoSponsorTags executes METAADS_GET_AD_VIDEO_SPONSOR_TAGS (Get Ad Video Sponsor Tags).

```go
func (c *Client) GetBusinessAdAccountInfos(ctx context.Context, in GetBusinessAdAccountInfosParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetBusinessAdAccountInfosParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetBusinessAdAccountInfos executes METAADS_GET_BUSINESS_AD_ACCOUNT_INFOS (Get Business Ad Account Infos).

```go
func (c *Client) GetBusinessAdCustomDerivedMetrics(ctx context.Context, in GetBusinessAdCustomDerivedMetricsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetBusinessAdCustomDerivedMetricsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetBusinessAdCustomDerivedMetrics executes METAADS_GET_BUSINESS_AD_CUSTOM_DERIVED_METRICS (Get Business Ad Custom Derived Metrics).

```go
func (c *Client) GetBusinessAdsDataset(ctx context.Context, in GetBusinessAdsDatasetParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetBusinessAdsDatasetParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetBusinessAdsDataset executes METAADS_GET_BUSINESS_ADS_DATASET (Get Business Ads Dataset).

```go
func (c *Client) GetBusinessAdsReportingMMMReports(ctx context.Context, in GetBusinessAdsReportingMMMReportsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetBusinessAdsReportingMMMReportsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetBusinessAdsReportingMMMReports executes METAADS_GET_BUSINESS_ADS_REPORTING_MMM_REPORTS (Get Business Ads Reporting Mmm Reports).

```go
func (c *Client) GetBusinessAdsReportingMMMSchedulers(ctx context.Context, in GetBusinessAdsReportingMMMSchedulersParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetBusinessAdsReportingMMMSchedulersParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetBusinessAdsReportingMMMSchedulers executes METAADS_GET_BUSINESS_ADS_REPORTING_MMM_SCHEDULERS (Get Business Ads Reporting Mmm Schedulers).

```go
func (c *Client) GetBusinessAudienceNetworkPlacements(ctx context.Context, in GetBusinessAudienceNetworkPlacementsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetBusinessAudienceNetworkPlacementsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetBusinessAudienceNetworkPlacements executes METAADS_GET_BUSINESS_AUDIENCE_NETWORK_PLACEMENTS (Get Business Audience Network Placements).

```go
func (c *Client) GetBusinessCPASBusinessSetupConfig(ctx context.Context, in GetBusinessCPASBusinessSetupConfigParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetBusinessCPASBusinessSetupConfigParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetBusinessCPASBusinessSetupConfig executes METAADS_GET_BUSINESS_CPAS_BUSINESS_SETUP_CONFIG (Get Business Cpas Business Setup Config).

```go
func (c *Client) GetBusinessCPASMerchantConfig(ctx context.Context, in GetBusinessCPASMerchantConfigParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetBusinessCPASMerchantConfigParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetBusinessCPASMerchantConfig executes METAADS_GET_BUSINESS_CPAS_MERCHANT_CONFIG (Get Business Cpas Merchant Config).

```go
func (c *Client) GetBusinessCommerceMerchantSettings(ctx context.Context, in GetBusinessCommerceMerchantSettingsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetBusinessCommerceMerchantSettingsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetBusinessCommerceMerchantSettings executes METAADS_GET_BUSINESS_COMMERCE_MERCHANT_SETTINGS (Get Business Commerce Merchant Settings).

```go
func (c *Client) GetBusinessCreditCards(ctx context.Context, in GetBusinessCreditCardsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetBusinessCreditCardsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetBusinessCreditCards executes METAADS_GET_BUSINESS_CREDIT_CARDS (Get Business Credit Cards).

```go
func (c *Client) GetBusinessExtendedCredit(ctx context.Context, in GetBusinessExtendedCreditParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetBusinessExtendedCreditParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetBusinessExtendedCredit executes METAADS_GET_BUSINESS_EXTENDED_CREDIT (Get Business Extended Credit).

```go
func (c *Client) GetBusinessExtendedCreditApplications(ctx context.Context, in GetBusinessExtendedCreditApplicationsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetBusinessExtendedCreditApplicationsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetBusinessExtendedCreditApplications executes METAADS_GET_BUSINESS_EXTENDED_CREDIT_APPLICATIONS (Get Business Extended Credit Applications).

```go
func (c *Client) GetBusinessMeasurementReportDataset(ctx context.Context, in GetBusinessMeasurementReportDatasetParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetBusinessMeasurementReportDatasetParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetBusinessMeasurementReportDataset executes METAADS_GET_BUSINESS_THIRD_PARTY_MEASUREMENT_REPORT_DATASET (Get Business Third Party Measurement Report Dataset).

```go
func (c *Client) GetBusinessOpenbridgeConfigurations(ctx context.Context, in GetBusinessOpenbridgeConfigurationsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetBusinessOpenbridgeConfigurationsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetBusinessOpenbridgeConfigurations executes METAADS_GET_BUSINESS_OPENBRIDGE_CONFIGURATIONS (Get Business Openbridge Configurations).

```go
func (c *Client) GetBusinessPartnerAccountLinking(ctx context.Context, in GetBusinessPartnerAccountLinkingParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetBusinessPartnerAccountLinkingParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetBusinessPartnerAccountLinking executes METAADS_GET_BUSINESS_PARTNER_ACCOUNT_LINKING (Get Business Partner Account Linking).

```go
func (c *Client) GetBusinessPicture(ctx context.Context, in GetBusinessPictureParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetBusinessPictureParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetBusinessPicture executes METAADS_GET_BUSINESS_PICTURE (Get Business Picture).

```go
func (c *Client) GetBusinessPreverifiedNumbers(ctx context.Context, in GetBusinessPreverifiedNumbersParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetBusinessPreverifiedNumbersParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetBusinessPreverifiedNumbers executes METAADS_GET_BUSINESS_PREVERIFIED_NUMBERS (Get Business Preverified Numbers).

```go
func (c *Client) GetBusinessResellerGuidances(ctx context.Context, in GetBusinessResellerGuidancesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetBusinessResellerGuidancesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetBusinessResellerGuidances executes METAADS_GET_BUSINESS_RESELLER_GUIDANCES (Get Business Reseller Guidances).

```go
func (c *Client) GetCatalogEventStats(ctx context.Context, in GetCatalogEventStatsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetCatalogEventStatsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetCatalogEventStats executes METAADS_GET_CATALOG_EVENT_STATS (Get Catalog Event Stats).

```go
func (c *Client) GetCurrentApp(ctx context.Context, in GetCurrentAppParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetCurrentAppParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetCurrentApp executes METAADS_GET_CURRENT_APP (Get Current Meta App).

```go
func (c *Client) GetCustomAudienceHealth(ctx context.Context, in GetCustomAudienceHealthParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetCustomAudienceHealthParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetCustomAudienceHealth executes METAADS_GET_CUSTOM_AUDIENCE_HEALTH (Get Custom Audience Health).

```go
func (c *Client) GetCustomAudienceSessions(ctx context.Context, in GetCustomAudienceSessionsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetCustomAudienceSessionsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetCustomAudienceSessions executes METAADS_GET_CUSTOM_AUDIENCE_SESSIONS (Get Custom Audience Sessions).

```go
func (c *Client) GetCustomAudienceSharedAccountInfo(ctx context.Context, in GetCustomAudienceSharedAccountInfoParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetCustomAudienceSharedAccountInfoParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetCustomAudienceSharedAccountInfo executes METAADS_GET_CUSTOM_AUDIENCE_SHARED_ACCOUNT_INFO (Get Custom Audience Shared Account Info).

```go
func (c *Client) GetInsights(ctx context.Context, in GetInsightsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetInsightsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetInsights executes METAADS_GET_INSIGHTS (Get Insights).

```go
func (c *Client) GetLeadFormTestLeads(ctx context.Context, in GetLeadFormTestLeadsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetLeadFormTestLeadsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetLeadFormTestLeads executes METAADS_GET_LEAD_FORM_TEST_LEADS (Get Lead Form Test Leads).

```go
func (c *Client) GetMultipleObjects(ctx context.Context, in GetMultipleObjectsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetMultipleObjectsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetMultipleObjects executes METAADS_GET_MULTIPLE_OBJECTS (Get Multiple Meta Objects).

```go
func (c *Client) GetObject(ctx context.Context, in GetObjectParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetObjectParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetObject executes METAADS_GET_OBJECT (Get Meta Object).

```go
func (c *Client) GetPageAccounts(ctx context.Context, in GetPageAccountsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetPageAccountsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetPageAccounts executes METAADS_GET_PAGE_ACCOUNTS (Get Page Accounts).

```go
func (c *Client) GetPixelDaChecks(ctx context.Context, in GetPixelDaChecksParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetPixelDaChecksParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetPixelDaChecks executes METAADS_GET_PIXEL_DA_CHECKS (Get Pixel Da Checks).

```go
func (c *Client) GetPixelEventStats(ctx context.Context, in GetPixelEventStatsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetPixelEventStatsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetPixelEventStats executes METAADS_GET_PIXEL_EVENT_STATS (Get Pixel Event Stats).

```go
func (c *Client) GetPixelOfflineEventUploads(ctx context.Context, in GetPixelOfflineEventUploadsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetPixelOfflineEventUploadsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetPixelOfflineEventUploads executes METAADS_GET_PIXEL_OFFLINE_EVENT_UPLOADS (Get Pixel Offline Event Uploads).

```go
func (c *Client) GetPixelOpenbridgeConfigurations(ctx context.Context, in GetPixelOpenbridgeConfigurationsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetPixelOpenbridgeConfigurationsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetPixelOpenbridgeConfigurations executes METAADS_GET_PIXEL_OPENBRIDGE_CONFIGURATIONS (Get Pixel Openbridge Configurations).

```go
func (c *Client) GetUser(ctx context.Context, in GetUserParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetUserParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetUser executes METAADS_GET_USER (Get User).

```go
func (c *Client) GetVideoLegacy(ctx context.Context, in GetVideoLegacyParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in GetVideoLegacyParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

GetVideoLegacy executes METAADS_GET_VIDEO (Get Video).

Deprecated: Marked deprecated in the Composio Meta Ads toolkit documentation. Prefer [Client.GetObject].

```go
func (c *Client) InsightsReport(ctx context.Context, req InsightsReportRequest) (InsightsReportResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req InsightsReportRequest`
- **Retornos:** `InsightsReportResult`, `error`

InsightsReport fetches paginated performance metrics for an ad account,
campaign, ad set, or ad, preserving decimal strings without float64.

By default, it uses the ad account's configured attribution setting
(use_account_attribution_setting=true), matching Meta Ads Manager, and
reports the account currency, timezone, and attribution mode used.

```go
func (c *Client) ListActivities(ctx context.Context, in ListActivitiesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListActivitiesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListActivities executes METAADS_LIST_ACTIVITIES (List Activities).

```go
func (c *Client) ListAdAccountAdPlacePageSets(ctx context.Context, in ListAdAccountAdPlacePageSetsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListAdAccountAdPlacePageSetsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListAdAccountAdPlacePageSets executes METAADS_LIST_AD_ACCOUNT_AD_PLACE_PAGE_SETS (List Ad Account Ad Place Page Sets).

```go
func (c *Client) ListAdAccountAdsReportingMMMReports(ctx context.Context, in ListAdAccountAdsReportingMMMReportsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListAdAccountAdsReportingMMMReportsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListAdAccountAdsReportingMMMReports executes METAADS_LIST_AD_ACCOUNT_ADS_REPORTING_MMM_REPORTS (List Ad Account Ads Reporting Mmm Reports).

```go
func (c *Client) ListAdAccountAdsReportingMMMSchedulers(ctx context.Context, in ListAdAccountAdsReportingMMMSchedulersParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListAdAccountAdsReportingMMMSchedulersParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListAdAccountAdsReportingMMMSchedulers executes METAADS_LIST_AD_ACCOUNT_ADS_REPORTING_MMM_SCHEDULERS (List Ad Account Ads Reporting Mmm Schedulers).

```go
func (c *Client) ListAdAccountAdvertisableApplications(ctx context.Context, in ListAdAccountAdvertisableApplicationsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListAdAccountAdvertisableApplicationsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListAdAccountAdvertisableApplications executes METAADS_LIST_AD_ACCOUNT_ADVERTISABLE_APPLICATIONS (List Ad Account Advertisable Applications).

```go
func (c *Client) ListAdAccountApplications(ctx context.Context, in ListAdAccountApplicationsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListAdAccountApplicationsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListAdAccountApplications executes METAADS_LIST_AD_ACCOUNT_APPLICATIONS (List Ad Account Applications).

```go
func (c *Client) ListAdAccountAsyncAdRequestSets(ctx context.Context, in ListAdAccountAsyncAdRequestSetsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListAdAccountAsyncAdRequestSetsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListAdAccountAsyncAdRequestSets executes METAADS_LIST_AD_ACCOUNT_ASYNC_AD_REQUEST_SETS (List Ad Account Async Ad Request Sets).

```go
func (c *Client) ListAdAccountAsyncCreatives(ctx context.Context, in ListAdAccountAsyncCreativesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListAdAccountAsyncCreativesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListAdAccountAsyncCreatives executes METAADS_LIST_AD_ACCOUNT_ASYNC_CREATIVES (List Ad Account Async Creatives).

```go
func (c *Client) ListAdAccountBroadTargetingCategories(ctx context.Context, in ListAdAccountBroadTargetingCategoriesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListAdAccountBroadTargetingCategoriesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListAdAccountBroadTargetingCategories executes METAADS_LIST_AD_ACCOUNT_BROAD_TARGETING_CATEGORIES (List Ad Account Broad Targeting Categories).

```go
func (c *Client) ListAdAccountCloudPlayables(ctx context.Context, in ListAdAccountCloudPlayablesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListAdAccountCloudPlayablesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListAdAccountCloudPlayables executes METAADS_LIST_AD_ACCOUNT_CLOUD_PLAYABLES (List Ad Account Cloud Playables).

```go
func (c *Client) ListAdAccountConnectedInstagramAccounts(ctx context.Context, in ListAdAccountConnectedInstagramAccountsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListAdAccountConnectedInstagramAccountsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListAdAccountConnectedInstagramAccounts executes METAADS_LIST_AD_ACCOUNT_CONNECTED_INSTAGRAM_ACCOUNTS (List Ad Account Connected Instagram Accounts).

```go
func (c *Client) ListAdAccountConversionGoals(ctx context.Context, in ListAdAccountConversionGoalsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListAdAccountConversionGoalsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListAdAccountConversionGoals executes METAADS_LIST_AD_ACCOUNT_CONVERSION_GOALS (List Ad Account Conversion Goals).

```go
func (c *Client) ListAdAccountImpactingAdStudies(ctx context.Context, in ListAdAccountImpactingAdStudiesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListAdAccountImpactingAdStudiesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListAdAccountImpactingAdStudies executes METAADS_LIST_AD_ACCOUNT_IMPACTING_AD_STUDIES (List Ad Account Impacting Ad Studies).

```go
func (c *Client) ListAdAccountInstagramAccounts(ctx context.Context, in ListAdAccountInstagramAccountsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListAdAccountInstagramAccountsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListAdAccountInstagramAccounts executes METAADS_LIST_AD_ACCOUNT_INSTAGRAM_ACCOUNTS (List Ad Account Instagram Accounts).

```go
func (c *Client) ListAdAccountLabels(ctx context.Context, in ListAdAccountLabelsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListAdAccountLabelsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListAdAccountLabels executes METAADS_LIST_AD_ACCOUNT_LABELS (List Ad Account Labels).

```go
func (c *Client) ListAdAccountOnBehalfRequests(ctx context.Context, in ListAdAccountOnBehalfRequestsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListAdAccountOnBehalfRequestsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListAdAccountOnBehalfRequests executes METAADS_LIST_AD_ACCOUNT_ON_BEHALF_REQUESTS (List Ad Account On Behalf Requests).

```go
func (c *Client) ListAdAccountPixels(ctx context.Context, in ListAdAccountPixelsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListAdAccountPixelsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListAdAccountPixels executes METAADS_LIST_AD_ACCOUNT_PIXELS (List Ad Account Pixels).

```go
func (c *Client) ListAdAccountPlayables(ctx context.Context, in ListAdAccountPlayablesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListAdAccountPlayablesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListAdAccountPlayables executes METAADS_LIST_AD_ACCOUNT_PLAYABLES (List Ad Account Playables).

```go
func (c *Client) ListAdAccountProjects(ctx context.Context, in ListAdAccountProjectsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListAdAccountProjectsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListAdAccountProjects executes METAADS_LIST_AD_ACCOUNT_PROJECTS (List Ad Account Projects).

```go
func (c *Client) ListAdAccountPublisherBlockLists(ctx context.Context, in ListAdAccountPublisherBlockListsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListAdAccountPublisherBlockListsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListAdAccountPublisherBlockLists executes METAADS_LIST_AD_ACCOUNT_PUBLISHER_BLOCK_LISTS (List Ad Account Publisher Block Lists).

```go
func (c *Client) ListAdAccountRecommendations(ctx context.Context, in ListAdAccountRecommendationsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListAdAccountRecommendationsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListAdAccountRecommendations executes METAADS_LIST_AD_ACCOUNT_RECOMMENDATIONS (List Ad Account Recommendations).

```go
func (c *Client) ListAdAccountRules(ctx context.Context, in ListAdAccountRulesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListAdAccountRulesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListAdAccountRules executes METAADS_LIST_AD_ACCOUNT_RULES (List Ad Account Rules).

```go
func (c *Client) ListAdAccountSavedAudiences(ctx context.Context, in ListAdAccountSavedAudiencesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListAdAccountSavedAudiencesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListAdAccountSavedAudiences executes METAADS_LIST_AD_ACCOUNT_SAVED_AUDIENCES (List Ad Account Saved Audiences).

```go
func (c *Client) ListAdAccountUsers(ctx context.Context, in ListAdAccountUsersParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListAdAccountUsersParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListAdAccountUsers executes METAADS_LIST_AD_ACCOUNT_USERS (List Ad Account Users).

```go
func (c *Client) ListAdAccountVideoUploads(ctx context.Context, in ListAdAccountVideoUploadsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListAdAccountVideoUploadsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListAdAccountVideoUploads executes METAADS_LIST_AD_ACCOUNT_VIDEO_UPLOADS (List Ad Account Video Uploads).

```go
func (c *Client) ListAdCreatives(ctx context.Context, in ListAdCreativesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListAdCreativesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListAdCreatives executes METAADS_LIST_AD_CREATIVES (List Ad Creatives).

```go
func (c *Client) ListAdImages(ctx context.Context, in ListAdImagesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListAdImagesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListAdImages executes METAADS_LIST_AD_IMAGES (List Ad Images).

```go
func (c *Client) ListAdNetworkAnalytics(ctx context.Context, in ListAdNetworkAnalyticsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListAdNetworkAnalyticsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListAdNetworkAnalytics executes METAADS_LIST_AD_NETWORK_ANALYTICS (List Ad Network Analytics).

```go
func (c *Client) ListAdNetworkAnalyticsResults(ctx context.Context, in ListAdNetworkAnalyticsResultsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListAdNetworkAnalyticsResultsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListAdNetworkAnalyticsResults executes METAADS_LIST_AD_NETWORK_ANALYTICS_RESULTS (List Ad Network Analytics Results).

```go
func (c *Client) ListAdObjectBudgetSchedules(ctx context.Context, in ListAdObjectBudgetSchedulesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListAdObjectBudgetSchedulesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListAdObjectBudgetSchedules executes METAADS_LIST_AD_OBJECT_BUDGET_SCHEDULES (List Ad Object Budget Schedules).

```go
func (c *Client) ListAdObjectCopies(ctx context.Context, in ListAdObjectCopiesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListAdObjectCopiesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListAdObjectCopies executes METAADS_LIST_AD_OBJECT_COPIES (List Ad Object Copies).

```go
func (c *Client) ListAdObjectStudies(ctx context.Context, in ListAdObjectStudiesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListAdObjectStudiesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListAdObjectStudies executes METAADS_LIST_AD_OBJECT_STUDIES (List Ad Object Studies).

```go
func (c *Client) ListAdRuleHistory(ctx context.Context, in ListAdRuleHistoryParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListAdRuleHistoryParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListAdRuleHistory executes METAADS_LIST_AD_RULE_HISTORY (List Ad Rule History).

```go
func (c *Client) ListAdSets(ctx context.Context, in ListAdSetsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListAdSetsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListAdSets executes METAADS_READ_ADSETS (Read Ad Sets).

```go
func (c *Client) ListAdStudies(ctx context.Context, in ListAdStudiesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListAdStudiesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListAdStudies executes METAADS_LIST_AD_STUDIES (List Ad Studies).

```go
func (c *Client) ListAdVideoCollaborators(ctx context.Context, in ListAdVideoCollaboratorsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListAdVideoCollaboratorsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListAdVideoCollaborators executes METAADS_LIST_AD_VIDEO_COLLABORATORS (List Ad Video Collaborators).

```go
func (c *Client) ListAdVideos(ctx context.Context, in ListAdVideosParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListAdVideosParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListAdVideos executes METAADS_LIST_AD_VIDEOS (List Ad Videos).

```go
func (c *Client) ListAds(ctx context.Context, in ListAdsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListAdsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListAds executes METAADS_LIST_ADS (List Ads).

```go
func (c *Client) ListAgencies(ctx context.Context, in ListAgenciesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListAgenciesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListAgencies executes METAADS_LIST_AGENCIES (List Agencies).

```go
func (c *Client) ListAssignedPages(ctx context.Context, in ListAssignedPagesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListAssignedPagesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListAssignedPages executes METAADS_LIST_ASSIGNED_PAGES (List Assigned Pages).

```go
func (c *Client) ListAssignedUsers(ctx context.Context, in ListAssignedUsersParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListAssignedUsersParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListAssignedUsers executes METAADS_LIST_ASSIGNED_USERS (List Assigned Users).

```go
func (c *Client) ListBusinessAdAccounts(ctx context.Context, in ListBusinessAdAccountsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListBusinessAdAccountsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListBusinessAdAccounts executes METAADS_LIST_BUSINESS_AD_ACCOUNTS (List Business Ad Accounts).

```go
func (c *Client) ListBusinessAssetGroups(ctx context.Context, in ListBusinessAssetGroupsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListBusinessAssetGroupsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListBusinessAssetGroups executes METAADS_LIST_BUSINESS_ASSET_GROUPS (List Business Asset Groups).

```go
func (c *Client) ListBusinessClientPixels(ctx context.Context, in ListBusinessClientPixelsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListBusinessClientPixelsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListBusinessClientPixels executes METAADS_LIST_BUSINESS_CLIENT_PIXELS (List Business Client Pixels).

```go
func (c *Client) ListBusinessClientProductCatalogs(ctx context.Context, in ListBusinessClientProductCatalogsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListBusinessClientProductCatalogsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListBusinessClientProductCatalogs executes METAADS_LIST_BUSINESS_CLIENT_PRODUCT_CATALOGS (List Business Client Product Catalogs).

```go
func (c *Client) ListBusinessClientWhatsAppBusinessAccounts(ctx context.Context, in ListBusinessClientWhatsAppBusinessAccountsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListBusinessClientWhatsAppBusinessAccountsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListBusinessClientWhatsAppBusinessAccounts executes METAADS_LIST_BUSINESS_CLIENT_WHATSAPP_BUSINESS_ACCOUNTS (List Business Client Whatsapp Business Accounts).

```go
func (c *Client) ListBusinessEventSourceGroups(ctx context.Context, in ListBusinessEventSourceGroupsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListBusinessEventSourceGroupsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListBusinessEventSourceGroups executes METAADS_LIST_BUSINESS_EVENT_SOURCE_GROUPS (List Business Event Source Groups).

```go
func (c *Client) ListBusinessInstagramAccounts(ctx context.Context, in ListBusinessInstagramAccountsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListBusinessInstagramAccountsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListBusinessInstagramAccounts executes METAADS_LIST_BUSINESS_INSTAGRAM_ACCOUNTS (List Business Instagram Accounts).

```go
func (c *Client) ListBusinessInstagramBusinessAccounts(ctx context.Context, in ListBusinessInstagramBusinessAccountsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListBusinessInstagramBusinessAccountsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListBusinessInstagramBusinessAccounts executes METAADS_LIST_BUSINESS_INSTAGRAM_BUSINESS_ACCOUNTS (List Business Instagram Business Accounts).

```go
func (c *Client) ListBusinessInvoices(ctx context.Context, in ListBusinessInvoicesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListBusinessInvoicesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListBusinessInvoices executes METAADS_LIST_BUSINESS_INVOICES (List Business Invoices).

```go
func (c *Client) ListBusinessOwnedInstagramAccounts(ctx context.Context, in ListBusinessOwnedInstagramAccountsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListBusinessOwnedInstagramAccountsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListBusinessOwnedInstagramAccounts executes METAADS_LIST_BUSINESS_OWNED_INSTAGRAM_ACCOUNTS (List Business Owned Instagram Accounts).

```go
func (c *Client) ListBusinessOwnedPixels(ctx context.Context, in ListBusinessOwnedPixelsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListBusinessOwnedPixelsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListBusinessOwnedPixels executes METAADS_LIST_BUSINESS_OWNED_PIXELS (List Business Owned Pixels).

```go
func (c *Client) ListBusinessOwnedWhatsAppBusinessAccounts(ctx context.Context, in ListBusinessOwnedWhatsAppBusinessAccountsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListBusinessOwnedWhatsAppBusinessAccountsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListBusinessOwnedWhatsAppBusinessAccounts executes METAADS_LIST_BUSINESS_OWNED_WHATSAPP_BUSINESS_ACCOUNTS (List Business Owned Whatsapp Business Accounts).

```go
func (c *Client) ListBusinessPixels(ctx context.Context, in ListBusinessPixelsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListBusinessPixelsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListBusinessPixels executes METAADS_LIST_BUSINESS_PIXELS (List Business Pixels).

```go
func (c *Client) ListBusinessUsers(ctx context.Context, in ListBusinessUsersParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListBusinessUsersParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListBusinessUsers executes METAADS_LIST_BUSINESS_USERS (List Business Users).

```go
func (c *Client) ListBusinessWhatsAppCertifications(ctx context.Context, in ListBusinessWhatsAppCertificationsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListBusinessWhatsAppCertificationsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListBusinessWhatsAppCertifications executes METAADS_LIST_BUSINESS_WHATSAPP_CERTIFICATIONS (List Business Whatsapp Certifications).

```go
func (c *Client) ListBusinesses(ctx context.Context, in ListBusinessesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListBusinessesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListBusinesses executes METAADS_LIST_BUSINESSES (List Businesses).

```go
func (c *Client) ListCampaigns(ctx context.Context, in ListCampaignsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListCampaignsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListCampaigns executes METAADS_LIST_CAMPAIGNS (List Campaigns).

```go
func (c *Client) ListCatalogProductFeeds(ctx context.Context, in ListCatalogProductFeedsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListCatalogProductFeedsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListCatalogProductFeeds executes METAADS_LIST_CATALOG_PRODUCT_FEEDS (List Catalog Product Feeds).

```go
func (c *Client) ListCatalogProductSets(ctx context.Context, in ListCatalogProductSetsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListCatalogProductSetsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListCatalogProductSets executes METAADS_LIST_CATALOG_PRODUCT_SETS (List Catalog Product Sets).

```go
func (c *Client) ListCatalogProducts(ctx context.Context, in ListCatalogProductsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListCatalogProductsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListCatalogProducts executes METAADS_LIST_CATALOG_PRODUCTS (List Catalog Products).

```go
func (c *Client) ListClientAdAccounts(ctx context.Context, in ListClientAdAccountsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListClientAdAccountsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListClientAdAccounts executes METAADS_LIST_CLIENT_AD_ACCOUNTS (List Client Ad Accounts).

```go
func (c *Client) ListClientApps(ctx context.Context, in ListClientAppsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListClientAppsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListClientApps executes METAADS_LIST_CLIENT_APPS (List Client Apps).

```go
func (c *Client) ListClientInstagramAssets(ctx context.Context, in ListClientInstagramAssetsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListClientInstagramAssetsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListClientInstagramAssets executes METAADS_LIST_CLIENT_INSTAGRAM_ASSETS (List Client Instagram Assets).

```go
func (c *Client) ListClientOffsiteSignalContainers(ctx context.Context, in ListClientOffsiteSignalContainersParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListClientOffsiteSignalContainersParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListClientOffsiteSignalContainers executes METAADS_LIST_CLIENT_OFFSITE_SIGNAL_CONTAINERS (List Client Offsite Signal Container Business Objects).

```go
func (c *Client) ListClientPages(ctx context.Context, in ListClientPagesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListClientPagesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListClientPages executes METAADS_LIST_CLIENT_PAGES (List Client Pages).

```go
func (c *Client) ListClients(ctx context.Context, in ListClientsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListClientsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListClients executes METAADS_LIST_CLIENTS (List Clients).

```go
func (c *Client) ListCollaborativeAdsCollaborationRequests(ctx context.Context, in ListCollaborativeAdsCollaborationRequestsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListCollaborativeAdsCollaborationRequestsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListCollaborativeAdsCollaborationRequests executes METAADS_LIST_COLLABORATIVE_ADS_COLLABORATION_REQUESTS (List Collaborative Ads Collaboration Requests).

```go
func (c *Client) ListCollaborativeAdsSuggestedPartners(ctx context.Context, in ListCollaborativeAdsSuggestedPartnersParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListCollaborativeAdsSuggestedPartnersParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListCollaborativeAdsSuggestedPartners executes METAADS_LIST_COLLABORATIVE_ADS_SUGGESTED_PARTNERS (List Collaborative Ads Suggested Partners).

```go
func (c *Client) ListComments(ctx context.Context, in ListCommentsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListCommentsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListComments executes METAADS_LIST_COMMENTS (List Comments).

```go
func (c *Client) ListCustomAudienceAdAccounts(ctx context.Context, in ListCustomAudienceAdAccountsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListCustomAudienceAdAccountsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListCustomAudienceAdAccounts executes METAADS_LIST_CUSTOM_AUDIENCE_AD_ACCOUNTS (List Custom Audience Ad Accounts).

```go
func (c *Client) ListCustomAudiences(ctx context.Context, in ListCustomAudiencesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListCustomAudiencesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListCustomAudiences executes METAADS_LIST_CUSTOM_AUDIENCES (List Custom Audiences).

```go
func (c *Client) ListCustomConversions(ctx context.Context, in ListCustomConversionsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListCustomConversionsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListCustomConversions executes METAADS_LIST_CUSTOM_CONVERSIONS (List Custom Conversions).

```go
func (c *Client) ListGoverningAdRules(ctx context.Context, in ListGoverningAdRulesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListGoverningAdRulesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListGoverningAdRules executes METAADS_LIST_GOVERNING_AD_RULES (List Governing Ad Rules).

```go
func (c *Client) ListInitiatedAudienceSharingRequests(ctx context.Context, in ListInitiatedAudienceSharingRequestsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListInitiatedAudienceSharingRequestsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListInitiatedAudienceSharingRequests executes METAADS_LIST_INITIATED_AUDIENCE_SHARING_REQUESTS (List Initiated Audience Sharing Requests).

```go
func (c *Client) ListLeads(ctx context.Context, in ListLeadsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListLeadsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListLeads executes METAADS_LIST_LEADS (List Leads).

```go
func (c *Client) ListManagedPartnerAdsFundingSourceDetails(ctx context.Context, in ListManagedPartnerAdsFundingSourceDetailsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListManagedPartnerAdsFundingSourceDetailsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListManagedPartnerAdsFundingSourceDetails executes METAADS_LIST_MANAGED_PARTNER_ADS_FUNDING_SOURCE_DETAILS (List Managed Partner Ads Funding Source Details).

```go
func (c *Client) ListOwnedApps(ctx context.Context, in ListOwnedAppsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListOwnedAppsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListOwnedApps executes METAADS_LIST_OWNED_APPS (List Owned Apps).

```go
func (c *Client) ListOwnedBusinesses(ctx context.Context, in ListOwnedBusinessesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListOwnedBusinessesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListOwnedBusinesses executes METAADS_LIST_OWNED_BUSINESSES (List Owned Businesses).

```go
func (c *Client) ListOwnedInstagramAssets(ctx context.Context, in ListOwnedInstagramAssetsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListOwnedInstagramAssetsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListOwnedInstagramAssets executes METAADS_LIST_OWNED_INSTAGRAM_ASSETS (List Owned Instagram Assets).

```go
func (c *Client) ListOwnedOffsiteSignalObjects(ctx context.Context, in ListOwnedOffsiteSignalObjectsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListOwnedOffsiteSignalObjectsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListOwnedOffsiteSignalObjects executes METAADS_LIST_OWNED_OFFSITE_SIGNAL_CONTAINER_BUSINESS_OBJECTS (List Owned Offsite Signal Container Business Objects).

```go
func (c *Client) ListOwnedPages(ctx context.Context, in ListOwnedPagesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListOwnedPagesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListOwnedPages executes METAADS_LIST_OWNED_PAGES (List Owned Pages).

```go
func (c *Client) ListOwnedProductCatalogs(ctx context.Context, in ListOwnedProductCatalogsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListOwnedProductCatalogsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListOwnedProductCatalogs executes METAADS_LIST_OWNED_PRODUCT_CATALOGS (List Owned Product Catalogs).

```go
func (c *Client) ListPendingClientAdAccounts(ctx context.Context, in ListPendingClientAdAccountsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListPendingClientAdAccountsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListPendingClientAdAccounts executes METAADS_LIST_PENDING_CLIENT_AD_ACCOUNTS (List Pending Client Ad Accounts).

```go
func (c *Client) ListPendingClientApps(ctx context.Context, in ListPendingClientAppsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListPendingClientAppsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListPendingClientApps executes METAADS_LIST_PENDING_CLIENT_APPS (List Pending Client Apps).

```go
func (c *Client) ListPendingClientPages(ctx context.Context, in ListPendingClientPagesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListPendingClientPagesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListPendingClientPages executes METAADS_LIST_PENDING_CLIENT_PAGES (List Pending Client Pages).

```go
func (c *Client) ListPendingOffsiteSignalContainers(ctx context.Context, in ListPendingOffsiteSignalContainersParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListPendingOffsiteSignalContainersParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListPendingOffsiteSignalContainers executes METAADS_LIST_PENDING_OFFSITE_SIGNAL_CONTAINERS (List Pending Shared Offsite Signal Container Business Objects).

```go
func (c *Client) ListPendingOwnedAdAccounts(ctx context.Context, in ListPendingOwnedAdAccountsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListPendingOwnedAdAccountsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListPendingOwnedAdAccounts executes METAADS_LIST_PENDING_OWNED_AD_ACCOUNTS (List Pending Owned Ad Accounts).

```go
func (c *Client) ListPendingOwnedPages(ctx context.Context, in ListPendingOwnedPagesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListPendingOwnedPagesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListPendingOwnedPages executes METAADS_LIST_PENDING_OWNED_PAGES (List Pending Owned Pages).

```go
func (c *Client) ListPendingUsers(ctx context.Context, in ListPendingUsersParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListPendingUsersParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListPendingUsers executes METAADS_LIST_PENDING_USERS (List Pending Users).

```go
func (c *Client) ListPixelAdAccounts(ctx context.Context, in ListPixelAdAccountsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListPixelAdAccountsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListPixelAdAccounts executes METAADS_LIST_PIXEL_AD_ACCOUNTS (List Pixel Ad Accounts).

```go
func (c *Client) ListPixelSharedAccounts(ctx context.Context, in ListPixelSharedAccountsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListPixelSharedAccountsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListPixelSharedAccounts executes METAADS_LIST_PIXEL_SHARED_ACCOUNTS (List Pixel Shared Accounts).

```go
func (c *Client) ListPixelSharedAgencies(ctx context.Context, in ListPixelSharedAgenciesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListPixelSharedAgenciesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListPixelSharedAgencies executes METAADS_LIST_PIXEL_SHARED_AGENCIES (List Pixel Shared Agencies).

```go
func (c *Client) ListPromotablePages(ctx context.Context, in ListPromotablePagesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListPromotablePagesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListPromotablePages executes METAADS_LIST_PROMOTABLE_PAGES (List Promotable Pages).

```go
func (c *Client) ListReceivedAudienceSharingRequests(ctx context.Context, in ListReceivedAudienceSharingRequestsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListReceivedAudienceSharingRequestsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListReceivedAudienceSharingRequests executes METAADS_LIST_RECEIVED_AUDIENCE_SHARING_REQUESTS (List Received Audience Sharing Requests).

```go
func (c *Client) ListSubscribedApps(ctx context.Context, in ListSubscribedAppsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListSubscribedAppsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListSubscribedApps executes METAADS_LIST_SUBSCRIBED_APPS (List Subscribed Apps).

```go
func (c *Client) ListSystemUsers(ctx context.Context, in ListSystemUsersParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListSystemUsersParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListSystemUsers executes METAADS_LIST_SYSTEM_USERS (List System Users).

```go
func (c *Client) ListTargetingSearch(ctx context.Context, in ListTargetingSearchParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListTargetingSearchParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListTargetingSearch executes METAADS_LIST_TARGETING_SEARCH (List Targeting Search).

```go
func (c *Client) ListTargetingSuggestions(ctx context.Context, in ListTargetingSuggestionsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListTargetingSuggestionsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListTargetingSuggestions executes METAADS_LIST_TARGETING_SUGGESTIONS (List Targeting Suggestions).

```go
func (c *Client) ListUserAssignedAssets(ctx context.Context, in ListUserAssignedAssetsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListUserAssignedAssetsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListUserAssignedAssets executes METAADS_LIST_USER_ASSIGNED_ASSETS (List User Assigned Assets).

```go
func (c *Client) ListUserPermissions(ctx context.Context, in ListUserPermissionsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListUserPermissionsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListUserPermissions executes METAADS_LIST_USER_PERMISSIONS (List User Permissions).

```go
func (c *Client) ListVideoTags(ctx context.Context, in ListVideoTagsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListVideoTagsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListVideoTags executes METAADS_LIST_VIDEO_TAGS (List Video Tags).

```go
func (c *Client) ListVideoThumbnails(ctx context.Context, in ListVideoThumbnailsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ListVideoThumbnailsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ListVideoThumbnails executes METAADS_LIST_VIDEO_THUMBNAILS (List Video Thumbnails).

```go
func (c *Client) PauseObject(ctx context.Context, req PauseObjectRequest) (StatusChangeResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req PauseObjectRequest`
- **Retornos:** `StatusChangeResult`, `error`

PauseObject sets a campaign, ad set, or ad to PAUSED in a single attempt.

```go
func (c *Client) PreviewAdCreative(ctx context.Context, in PreviewAdCreativeParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in PreviewAdCreativeParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

PreviewAdCreative executes METAADS_PREVIEW_AD_CREATIVE (Preview Ad Creative).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) RemoveAdAccountAgencies(ctx context.Context, in RemoveAdAccountAgenciesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in RemoveAdAccountAgenciesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

RemoveAdAccountAgencies executes METAADS_REMOVE_AD_ACCOUNT_AGENCIES (Remove Ad Account Agencies).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) RemoveAdAccountAssignedUsers(ctx context.Context, in RemoveAdAccountAssignedUsersParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in RemoveAdAccountAssignedUsersParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

RemoveAdAccountAssignedUsers executes METAADS_REMOVE_AD_ACCOUNT_ASSIGNED_USERS (Remove Ad Account Assigned Users).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) RemoveAdAccountAudienceUsers(ctx context.Context, in RemoveAdAccountAudienceUsersParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in RemoveAdAccountAudienceUsersParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

RemoveAdAccountAudienceUsers executes METAADS_REMOVE_AD_ACCOUNT_AUDIENCE_USERS (Remove Ad Account Audience Users).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) RemoveAdAccountSubscribedApps(ctx context.Context, in RemoveAdAccountSubscribedAppsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in RemoveAdAccountSubscribedAppsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

RemoveAdAccountSubscribedApps executes METAADS_REMOVE_AD_ACCOUNT_SUBSCRIBED_APPS (Remove Ad Account Subscribed Apps).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) RemoveAdSetLabels(ctx context.Context, in RemoveAdSetLabelsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in RemoveAdSetLabelsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

RemoveAdSetLabels executes METAADS_REMOVE_AD_SET_LABELS (Remove Ad Set Labels).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) RemoveBusinessAdAccounts(ctx context.Context, in RemoveBusinessAdAccountsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in RemoveBusinessAdAccountsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

RemoveBusinessAdAccounts executes METAADS_REMOVE_BUSINESS_AD_ACCOUNTS (Remove Business Ad Accounts).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) RemoveBusinessAgencies(ctx context.Context, in RemoveBusinessAgenciesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in RemoveBusinessAgenciesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

RemoveBusinessAgencies executes METAADS_REMOVE_BUSINESS_AGENCIES (Remove Business Agencies).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) RemoveBusinessClients(ctx context.Context, in RemoveBusinessClientsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in RemoveBusinessClientsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

RemoveBusinessClients executes METAADS_REMOVE_BUSINESS_CLIENTS (Remove Business Clients).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) RemoveBusinessInstagramAccounts(ctx context.Context, in RemoveBusinessInstagramAccountsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in RemoveBusinessInstagramAccountsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

RemoveBusinessInstagramAccounts executes METAADS_REMOVE_BUSINESS_INSTAGRAM_ACCOUNTS (Remove Business Instagram Accounts).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) RemoveBusinessPages(ctx context.Context, in RemoveBusinessPagesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in RemoveBusinessPagesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

RemoveBusinessPages executes METAADS_REMOVE_BUSINESS_PAGES (Remove Business Pages).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) RemoveCustomAudienceUsers(ctx context.Context, in RemoveCustomAudienceUsersParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in RemoveCustomAudienceUsersParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

RemoveCustomAudienceUsers executes METAADS_REMOVE_CUSTOM_AUDIENCE_USERS (Remove Custom Audience Users).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) RemovePixelAgencies(ctx context.Context, in RemovePixelAgenciesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in RemovePixelAgenciesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

RemovePixelAgencies executes METAADS_REMOVE_PIXEL_AGENCIES (Remove Pixel Agencies).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) RemoveUserBusinesses(ctx context.Context, in RemoveUserBusinessesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in RemoveUserBusinessesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

RemoveUserBusinesses executes METAADS_REMOVE_USER_BUSINESSES (Remove User Businesses).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) RenameAdObject(ctx context.Context, in RenameAdObjectParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in RenameAdObjectParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

RenameAdObject executes METAADS_RENAME_AD_OBJECT (Rename Ad Object).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) ReplaceCustomAudienceUsers(ctx context.Context, in ReplaceCustomAudienceUsersParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ReplaceCustomAudienceUsersParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ReplaceCustomAudienceUsers executes METAADS_REPLACE_CUSTOM_AUDIENCE_USERS (Replace Custom Audience Users).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) RevokePixelSharedAccounts(ctx context.Context, in RevokePixelSharedAccountsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in RevokePixelSharedAccountsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

RevokePixelSharedAccounts executes METAADS_REVOKE_PIXEL_SHARED_ACCOUNTS (Revoke Pixel Shared Accounts).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) SearchAdAccountTargeting(ctx context.Context, in SearchAdAccountTargetingParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SearchAdAccountTargetingParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SearchAdAccountTargeting executes METAADS_SEARCH_AD_ACCOUNT_TARGETING (Search Ad Account Targeting).

```go
func (c *Client) SelfCertifyWhatsAppBusiness(ctx context.Context, in SelfCertifyWhatsAppBusinessParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SelfCertifyWhatsAppBusinessParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SelfCertifyWhatsAppBusiness executes METAADS_SELF_CERTIFY_WHATSAPP_BUSINESS (Self Certify Whatsapp Business).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) SendConversionEvents(ctx context.Context, in SendConversionEventsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SendConversionEventsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SendConversionEvents executes METAADS_SEND_CONVERSION_EVENTS (Send Conversion Events).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) SetAdObjectStatus(ctx context.Context, in SetAdObjectStatusParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SetAdObjectStatusParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SetAdObjectStatus executes METAADS_SET_AD_OBJECT_STATUS (Set Ad Object Status).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) ShareBusinessPreverifiedNumbers(ctx context.Context, in ShareBusinessPreverifiedNumbersParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ShareBusinessPreverifiedNumbersParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ShareBusinessPreverifiedNumbers executes METAADS_SHARE_BUSINESS_PREVERIFIED_NUMBERS (Share Business Preverified Numbers).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) ShareCustomAudienceAdAccounts(ctx context.Context, in ShareCustomAudienceAdAccountsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ShareCustomAudienceAdAccountsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ShareCustomAudienceAdAccounts executes METAADS_SHARE_CUSTOM_AUDIENCE_AD_ACCOUNTS (Share Custom Audience Ad Accounts).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) SharePixelSharedAccounts(ctx context.Context, in SharePixelSharedAccountsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SharePixelSharedAccountsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SharePixelSharedAccounts executes METAADS_SHARE_PIXEL_SHARED_ACCOUNTS (Share Pixel Shared Accounts).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) StartAsyncInsightsReport(ctx context.Context, in StartAsyncInsightsReportParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in StartAsyncInsightsReportParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

StartAsyncInsightsReport executes METAADS_START_ASYNC_INSIGHTS_REPORT (Start Async Insights Report).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) SubmitAdAccountAsyncAdRequestSets(ctx context.Context, in SubmitAdAccountAsyncAdRequestSetsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SubmitAdAccountAsyncAdRequestSetsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SubmitAdAccountAsyncAdRequestSets executes METAADS_SUBMIT_AD_ACCOUNT_ASYNC_AD_REQUEST_SETS (Submit Ad Account Async Ad Request Sets).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) SubmitAdAccountAsyncBatchRequests(ctx context.Context, in SubmitAdAccountAsyncBatchRequestsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SubmitAdAccountAsyncBatchRequestsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SubmitAdAccountAsyncBatchRequests executes METAADS_SUBMIT_AD_ACCOUNT_ASYNC_BATCH_REQUESTS (Submit Ad Account Async Batch Requests).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) SubmitBusinessAdReviewRequests(ctx context.Context, in SubmitBusinessAdReviewRequestsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SubmitBusinessAdReviewRequestsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SubmitBusinessAdReviewRequests executes METAADS_SUBMIT_BUSINESS_AD_REVIEW_REQUESTS (Submit Business Ad Review Requests).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) SubmitBusinessAudienceNetworkReport(ctx context.Context, in SubmitBusinessAudienceNetworkReportParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SubmitBusinessAudienceNetworkReportParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SubmitBusinessAudienceNetworkReport executes METAADS_SUBMIT_BUSINESS_AUDIENCE_NETWORK_REPORT (Submit Business Audience Network Report).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) SubmitBusinessBMReviewRequests(ctx context.Context, in SubmitBusinessBMReviewRequestsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SubmitBusinessBMReviewRequestsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SubmitBusinessBMReviewRequests executes METAADS_SUBMIT_BUSINESS_BM_REVIEW_REQUESTS (Submit Business Bm Review Requests).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) SubmitCatalogItemBatch(ctx context.Context, in SubmitCatalogItemBatchParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SubmitCatalogItemBatchParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SubmitCatalogItemBatch executes METAADS_SUBMIT_CATALOG_ITEM_BATCH (Submit Catalog Item Batch).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) SubscribeAdAccountSubscribedApps(ctx context.Context, in SubscribeAdAccountSubscribedAppsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SubscribeAdAccountSubscribedAppsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

SubscribeAdAccountSubscribedApps executes METAADS_SUBSCRIBE_AD_ACCOUNT_SUBSCRIBED_APPS (Subscribe Ad Account Subscribed Apps).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) TranslateAdAccountValueRules(ctx context.Context, in TranslateAdAccountValueRulesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in TranslateAdAccountValueRulesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

TranslateAdAccountValueRules executes METAADS_TRANSLATE_AD_ACCOUNT_VALUE_RULES (Translate Ad Account Value Rules).

```go
func (c *Client) UnshareCustomAudienceAdAccounts(ctx context.Context, in UnshareCustomAudienceAdAccountsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UnshareCustomAudienceAdAccountsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UnshareCustomAudienceAdAccounts executes METAADS_UNSHARE_CUSTOM_AUDIENCE_AD_ACCOUNTS (Unshare Custom Audience Ad Accounts).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) UpdateAdAccount(ctx context.Context, in UpdateAdAccountParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateAdAccountParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateAdAccount executes METAADS_UPDATE_AD_ACCOUNT (Update Ad Account).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) UpdateAdAccountBrandSafetyFilters(ctx context.Context, in UpdateAdAccountBrandSafetyFiltersParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateAdAccountBrandSafetyFiltersParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateAdAccountBrandSafetyFilters executes METAADS_UPDATE_AD_ACCOUNT_BRAND_SAFETY_CONTENT_FILTER_LEVELS (Update Ad Account Brand Safety Content Filter Levels).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateAdAccountControls(ctx context.Context, in UpdateAdAccountControlsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateAdAccountControlsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateAdAccountControls executes METAADS_UPDATE_AD_ACCOUNT_ACCOUNT_CONTROLS (Update Ad Account Account Controls).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateAdAccountTracking(ctx context.Context, in UpdateAdAccountTrackingParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateAdAccountTrackingParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateAdAccountTracking executes METAADS_UPDATE_AD_ACCOUNT_TRACKING (Update Ad Account Tracking).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateAdCreative(ctx context.Context, in UpdateAdCreativeParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateAdCreativeParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateAdCreative executes METAADS_UPDATE_AD_CREATIVE (Update Ad Creative).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateAdSetTargeting(ctx context.Context, in UpdateAdSetTargetingParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateAdSetTargetingParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateAdSetTargeting executes METAADS_UPDATE_AD_SET_TARGETING (Update Ad Set Targeting).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateAdStudy(ctx context.Context, in UpdateAdStudyParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateAdStudyParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateAdStudy executes METAADS_UPDATE_AD_STUDY (Update Ad Study).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateAdVideo(ctx context.Context, in UpdateAdVideoParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateAdVideoParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateAdVideo executes METAADS_UPDATE_AD_VIDEO (Update Ad Video).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateBusiness(ctx context.Context, in UpdateBusinessParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateBusinessParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateBusiness executes METAADS_UPDATE_BUSINESS (Update Business).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateBusinessCPASBusinessSetupConfig(ctx context.Context, in UpdateBusinessCPASBusinessSetupConfigParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateBusinessCPASBusinessSetupConfigParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateBusinessCPASBusinessSetupConfig executes METAADS_UPDATE_BUSINESS_CPAS_BUSINESS_SETUP_CONFIG (Update Business Cpas Business Setup Config).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) UpdateBusinessManagedPartnerBusinessSetup(ctx context.Context, in UpdateBusinessManagedPartnerBusinessSetupParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateBusinessManagedPartnerBusinessSetupParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateBusinessManagedPartnerBusinessSetup executes METAADS_UPDATE_BUSINESS_MANAGED_PARTNER_BUSINESS_SETUP (Update Business Managed Partner Business Setup).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateBusinessPartnerPremiumOptions(ctx context.Context, in UpdateBusinessPartnerPremiumOptionsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateBusinessPartnerPremiumOptionsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateBusinessPartnerPremiumOptions executes METAADS_UPDATE_BUSINESS_PARTNER_PREMIUM_OPTIONS (Update Business Partner Premium Options).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateBusinessUser(ctx context.Context, in UpdateBusinessUserParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateBusinessUserParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateBusinessUser executes METAADS_UPDATE_BUSINESS_USER (Update Business User).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateCampaign(ctx context.Context, in UpdateCampaignParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateCampaignParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateCampaign executes METAADS_UPDATE_CAMPAIGN (Update Campaign).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateCustomAudience(ctx context.Context, in UpdateCustomAudienceParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateCustomAudienceParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateCustomAudience executes METAADS_UPDATE_CUSTOM_AUDIENCE (Update Custom Audience).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateCustomConversion(ctx context.Context, in UpdateCustomConversionParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateCustomConversionParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateCustomConversion executes METAADS_UPDATE_CUSTOM_CONVERSION (Update Custom Conversion).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdateLeadForm(ctx context.Context, in UpdateLeadFormParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdateLeadFormParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdateLeadForm executes METAADS_UPDATE_LEAD_FORM (Update Lead Form).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) UpdatePixel(ctx context.Context, in UpdatePixelParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdatePixelParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdatePixel executes METAADS_UPDATE_PIXEL (Update Pixel).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpdatePixelAHPConfigs(ctx context.Context, in UpdatePixelAHPConfigsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpdatePixelAHPConfigsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpdatePixelAHPConfigs executes METAADS_UPDATE_PIXEL_AHP_CONFIGS (Update Pixel Ahp Configs).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UploadAdImage(ctx context.Context, in UploadAdImageParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UploadAdImageParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UploadAdImage executes METAADS_UPLOAD_AD_IMAGE (Upload Ad Image).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UploadAdVideoCaptions(ctx context.Context, in UploadAdVideoCaptionsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UploadAdVideoCaptionsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UploadAdVideoCaptions executes METAADS_UPLOAD_AD_VIDEO_CAPTIONS (Upload Ad Video Captions).

This action cannot be undone and is never retried automatically. If it
returns [composio.ErrWriteResponseUnreadable], check whether the action
succeeded before retrying.

```go
func (c *Client) UploadAdVideoThumbnails(ctx context.Context, in UploadAdVideoThumbnailsParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UploadAdVideoThumbnailsParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UploadAdVideoThumbnails executes METAADS_UPLOAD_AD_VIDEO_THUMBNAILS (Upload Ad Video Thumbnails).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UploadBusinessImages(ctx context.Context, in UploadBusinessImagesParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UploadBusinessImagesParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UploadBusinessImages executes METAADS_UPLOAD_BUSINESS_IMAGES (Upload Business Images).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UploadBusinessVideos(ctx context.Context, in UploadBusinessVideosParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UploadBusinessVideosParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UploadBusinessVideos executes METAADS_UPLOAD_BUSINESS_VIDEOS (Upload Business Videos).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UploadCustomAudienceUsers(ctx context.Context, in UploadCustomAudienceUsersParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UploadCustomAudienceUsersParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UploadCustomAudienceUsers executes METAADS_UPLOAD_CUSTOM_AUDIENCE_USERS (Upload Custom Audience Users).

NOTICE (LGPD / data protection): You must have explicit authorization and
a valid legal basis from the contacts before uploading personal data to
Meta. Prefer [Client.CreateCustomerAudience] to normalize and SHA-256 hash
personal identifiers locally before upload.

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) UpsertCatalogProduct(ctx context.Context, in UpsertCatalogProductParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UpsertCatalogProductParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

UpsertCatalogProduct executes METAADS_UPSERT_CATALOG_PRODUCT (Upsert Catalog Product).

This write operation is never retried automatically. If it returns
[composio.ErrWriteResponseUnreadable], check whether the action succeeded
before retrying.

```go
func (c *Client) ValidateAdAccountTargeting(ctx context.Context, in ValidateAdAccountTargetingParams) (ToolResult, *composio.Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ValidateAdAccountTargetingParams`
- **Retornos:** `ToolResult`, `*composio.Response`, `error`

ValidateAdAccountTargeting executes METAADS_VALIDATE_AD_ACCOUNT_TARGETING (Validate Ad Account Targeting).

```go
func (c *Client) Version() string
```

- **Retornos:** `string`

Version returns the active pinned Meta Ads toolkit version.

#### `type CopyAdObjectParams` (struct)

```go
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
```

CopyAdObjectParams holds input parameters for [Client.CopyAdObject] (METAADS_COPY_AD_OBJECT).

**Campos:**

- `EndTime` (`string`) — tag ``json:"end_time,omitzero"``: EndTime: ISO 8601 end time for the copy.
- `DeepCopy` (`*bool`) — tag ``json:"deep_copy,omitzero"``: DeepCopy: Whether to copy nested children.
- `ObjectID` (`string`) — tag ``json:"object_id"``: ObjectID: ID of the source Campaign, Ad Set, or Ad.
- `StartTime` (`string`) — tag ``json:"start_time,omitzero"``: StartTime: ISO 8601 start time for the copy.
- `ObjectType` (`string`) — tag ``json:"object_type"``: ObjectType: Source resource type, which selects Meta's typed copy contract.
- `StatusOption` (`string`) — tag ``json:"status_option,omitzero"``: StatusOption: Status to assign to copied objects.
- `RenameOptions` (`json.RawMessage`) — tag ``json:"rename_options,omitzero"``: RenameOptions: Meta rename strategy and options for the copied objects.
- `CreateDcoAdset` (`*bool`) — tag ``json:"create_dco_adset,omitzero"``: CreateDcoAdset: Whether to create a dynamic-creative Ad Set; supported only for Ad Set copies.
- `CreativeParameters` (`json.RawMessage`) — tag ``json:"creative_parameters,omitzero"``: CreativeParameters: Ad creative parameter overrides; supported only for Ad copies.
- `ParameterOverrides` (`json.RawMessage`) — tag ``json:"parameter_overrides,omitzero"``: ParameterOverrides: Campaign parameter overrides; supported only for Campaign copies.
- `DestinationParentID` (`string`) — tag ``json:"destination_parent_id,omitzero"``: DestinationParentID: Destination campaign ID for an Ad Set copy or destination ad set ID for an Ad copy.
- `MigrateToAdvantagePlus` (`*bool`) — tag ``json:"migrate_to_advantage_plus,omitzero"``: MigrateToAdvantagePlus: Whether to migrate the copy to Advantage+; supported only for Campaign copies.

#### `type CreateAdAccountAdPlacePageSetsAsyncParams` (struct)

```go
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
```

CreateAdAccountAdPlacePageSetsAsyncParams holds input parameters for [Client.CreateAdAccountAdPlacePageSetsAsync] (METAADS_CREATE_AD_ACCOUNT_AD_PLACE_PAGE_SETS_ASYNC).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: Display name for the new place Page set, as text.
- `ParentPage` (`string`) — tag ``json:"parent_page"``: ParentPage: Numeric ID of the existing parent Facebook Page whose locations form the Page set, from data[].id in METAADS_LIST_OWNED_PAGES.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.
- `LocationTypes` (`[]string`) — tag ``json:"location_types,omitzero"``: LocationTypes: Array of location categories to target: home or recent.
- `TargetedAreaType` (`string`) — tag ``json:"targeted_area_type,omitzero"``: TargetedAreaType: Area selection for the Page set: CUSTOM_RADIUS, MARKETING_AREA or NONE.

#### `type CreateAdAccountAdPlacePageSetsParams` (struct)

```go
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
```

CreateAdAccountAdPlacePageSetsParams holds input parameters for [Client.CreateAdAccountAdPlacePageSets] (METAADS_CREATE_AD_ACCOUNT_AD_PLACE_PAGE_SETS).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: Name of The Place PageSet.
- `ParentPage` (`string`) — tag ``json:"parent_page"``: ParentPage: The parent page ID for all the locations pages.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.
- `LocationTypes` (`[]string`) — tag ``json:"location_types,omitzero"``: LocationTypes: Type of user location the page set targets (e.g., 'recent', 'home').
- `TargetedAreaType` (`string`) — tag ``json:"targeted_area_type,omitzero"``: TargetedAreaType: Optional targeted-area setting for the Page set.

#### `type CreateAdAccountAsyncCreativesParams` (struct)

```go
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
```

CreateAdAccountAsyncCreativesParams holds input parameters for [Client.CreateAdAccountAsyncCreatives] (METAADS_CREATE_AD_ACCOUNT_ASYNC_CREATIVES).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: Name of async job.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.
- `CreativeSpec` (`json.RawMessage`) — tag ``json:"creative_spec"``: CreativeSpec: Specs for ad creative.
- `NotificationURI` (`string`) — tag ``json:"notification_uri,omitzero"``: NotificationURI: If notifications are enabled, specify the URL to send them.
- `NotificationMode` (`string`) — tag ``json:"notification_mode,omitzero"``: NotificationMode: OFF for no notifications, or ON_COMPLETE to be notified at notification_uri when the job finishes.

#### `type CreateAdAccountBlockListDraftsParams` (struct)

```go
type CreateAdAccountBlockListDraftsParams struct {
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
	// PublisherURLsFile: File containing publisher URLs to include in the blocklist draft.
	PublisherURLsFile json.RawMessage `json:"publisher_urls_file"`
}
```

CreateAdAccountBlockListDraftsParams holds input parameters for [Client.CreateAdAccountBlockListDrafts] (METAADS_CREATE_AD_ACCOUNT_BLOCK_LIST_DRAFTS).

**Campos:**

- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.
- `PublisherURLsFile` (`json.RawMessage`) — tag ``json:"publisher_urls_file"``: PublisherURLsFile: File containing publisher URLs to include in the blocklist draft.

#### `type CreateAdAccountLabelsParams` (struct)

```go
type CreateAdAccountLabelsParams struct {
	// Name: AdLabel name.
	Name string `json:"name"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
}
```

CreateAdAccountLabelsParams holds input parameters for [Client.CreateAdAccountLabels] (METAADS_CREATE_AD_ACCOUNT_LABELS).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: AdLabel name.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.

#### `type CreateAdAccountMessageCampaignParams` (struct)

```go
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
```

CreateAdAccountMessageCampaignParams holds input parameters for [Client.CreateAdAccountMessageCampaign] (METAADS_CREATE_AD_ACCOUNT_MESSAGE_CAMPAIGN).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: Display name for the new messaging campaign, as text.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Numeric ID of the existing Facebook Page sending the campaign's messages, from data[].id in METAADS_GET_PAGE_ACCOUNTS.
- `EndTime` (`string`) — tag ``json:"end_time,omitzero"``: EndTime: Campaign stop time as a datetime string or Unix timestamp; must be after start_time.
- `PixelID` (`string`) — tag ``json:"pixel_id,omitzero"``: PixelID: Numeric ID of an active existing Meta Pixel for offsite conversion attribution, supplied as a decimal string from pixels[].id in...
- `BidAmount` (`*int64`) — tag ``json:"bid_amount,omitzero"``: BidAmount: Bid amount in the smallest unit of the account currency (cents for USD).
- `StartTime` (`string`) — tag ``json:"start_time,omitzero"``: StartTime: Campaign delivery start time as a datetime string or Unix timestamp.
- `DailyBudget` (`*int64`) — tag ``json:"daily_budget,omitzero"``: DailyBudget: Daily budget in the smallest unit of the account currency (cents for USD).
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.
- `LifetimeBudget` (`*int64`) — tag ``json:"lifetime_budget,omitzero"``: LifetimeBudget: Lifetime budget in the smallest unit of the account currency (cents for USD).

#### `type CreateAdAccountMessagesParams` (struct)

```go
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
```

CreateAdAccountMessagesParams holds input parameters for [Client.CreateAdAccountMessages] (METAADS_CREATE_AD_ACCOUNT_MESSAGES).

**Campos:**

- `Message` (`json.RawMessage`) — tag ``json:"message"``: Message: Message object containing the attachment to send.
- `TestSend` (`*bool`) — tag ``json:"test_send,omitzero"``: TestSend: Set true to send a free test to a subscribed person who manages the Page instead of a regular marketing message.
- `MessageID` (`string`) — tag ``json:"message_id"``: MessageID: Numeric marketing message campaign ID returned as result.id by METAADS_CREATE_AD_ACCOUNT_MESSAGE_CAMPAIGN.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.
- `CustomAudienceID` (`string`) — tag ``json:"custom_audience_id,omitzero"``: CustomAudienceID: Optional audience identifier; does not replace the required recipient subscription token.
- `MessengerDeliveryData` (`json.RawMessage`) — tag ``json:"messenger_delivery_data"``: MessengerDeliveryData: Messenger delivery data containing the recipient subscription token.
- `MinConversationGapSeconds` (`*int64`) — tag ``json:"min_conversation_gap_seconds,omitzero"``: MinConversationGapSeconds: Optional minimum gap in seconds since organic Messenger activity between the Page and recipient.

#### `type CreateAdAccountPixelsParams` (struct)

```go
type CreateAdAccountPixelsParams struct {
	// Name: Name of the pixel.
	Name string `json:"name,omitzero"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
}
```

CreateAdAccountPixelsParams holds input parameters for [Client.CreateAdAccountPixels] (METAADS_CREATE_AD_ACCOUNT_PIXELS).

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitzero"``: Name: Name of the pixel.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.

#### `type CreateAdAccountPlayablesParams` (struct)

```go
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
```

CreateAdAccountPlayablesParams holds input parameters for [Client.CreateAdAccountPlayables] (METAADS_CREATE_AD_ACCOUNT_PLAYABLES).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: The name of the playable asset.
- `AppID` (`string`) — tag ``json:"app_id,omitzero"``: AppID: Numeric ID of an existing app associated with the playable asset, from data[].id in METAADS_LIST_OWNED_APPS for a business-owned app.
- `Source` (`json.RawMessage`) — tag ``json:"source,omitzero"``: Source: HTML playable asset file to upload.
- `SessionID` (`string`) — tag ``json:"session_id,omitzero"``: SessionID: Existing playable upload session identifier.
- `SourceURL` (`string`) — tag ``json:"source_url,omitzero"``: SourceURL: URL of the playable asset to upload.
- `SourceZip` (`json.RawMessage`) — tag ``json:"source_zip,omitzero"``: SourceZip: ZIP archive file containing the playable asset to upload.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.

#### `type CreateAdAccountProductAudiencesParams` (struct)

```go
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
```

CreateAdAccountProductAudiencesParams holds input parameters for [Client.CreateAdAccountProductAudiences] (METAADS_CREATE_AD_ACCOUNT_PRODUCT_AUDIENCES).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: Name of the audience.
- `Subtype` (`string`) — tag ``json:"subtype,omitzero"``: Subtype: Audience subtype.
- `Exclusions` (`[]json.RawMessage`) — tag ``json:"exclusions,omitzero"``: Exclusions: Product-audience exclusion rules as provider objects.
- `Inclusions` (`[]json.RawMessage`) — tag ``json:"inclusions,omitzero"``: Inclusions: Product-audience inclusion rules as provider objects.
- `Description` (`string`) — tag ``json:"description,omitzero"``: Description: Optional human-readable notes describing this audience's purpose.
- `IsSnapshot` (`*bool`) — tag ``json:"is_snapshot,omitzero"``: IsSnapshot: Optional audience snapshot setting; Meta does not document its effect for this operation; usually omit.
- `ContentType` (`string`) — tag ``json:"content_type,omitzero"``: ContentType: Catalog item type used for the audience, such as PRODUCT, HOTEL or VEHICLE; match the product set's content.
- `OptOutLink` (`string`) — tag ``json:"opt_out_link,omitzero"``: OptOutLink: Optional URL where people can opt out of the audience.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.
- `EventSources` (`[]json.RawMessage`) — tag ``json:"event_sources,omitzero"``: EventSources: Array of {"id": event source ID, "type": APP, OFFLINE_EVENTS, PAGE or PIXEL}.
- `IsValueBased` (`*bool`) — tag ``json:"is_value_based,omitzero"``: IsValueBased: Optional flag for a value-based audience whose members carry customer values; omit unless using a value-based audience setup.
- `ProductSetID` (`string`) — tag ``json:"product_set_id"``: ProductSetID: Product set ID from METAADS_LIST_CATALOG_PRODUCT_SETS.
- `AllowedDomains` (`[]string`) — tag ``json:"allowed_domains,omitzero"``: AllowedDomains: Optional domain restrictions for the audience; Meta does not document the domain value format for this operation; usually omit.
- `ClaimObjective` (`string`) — tag ``json:"claim_objective,omitzero"``: ClaimObjective: Optional audience claim category, such as PRODUCT or COLLABORATIVE_ADS.
- `CreationParams` (`json.RawMessage`) — tag ``json:"creation_params,omitzero"``: CreationParams: Optional additional audience-creation settings; Meta does not document their member format; usually omit.
- `EventSourceGroup` (`string`) — tag ``json:"event_source_group,omitzero"``: EventSourceGroup: Optional existing event source group identifier for the audience.
- `InclusionOperator` (`string`) — tag ``json:"inclusion_operator,omitzero"``: InclusionOperator: Operator combining audience inclusion rules; sent as Meta's inclusionOperator.
- `ParentAudienceID` (`string`) — tag ``json:"parent_audience_id,omitzero"``: ParentAudienceID: Optional existing parent audience identifier; Meta does not document parent-child setup rules here; usually omit.
- `RevSharePolicyID` (`string`) — tag ``json:"rev_share_policy_id,omitzero"``: RevSharePolicyID: Optional existing revenue-sharing policy identifier; Meta does not document its use for this operation; usually omit.
- `AssociatedAudienceID` (`string`) — tag ``json:"associated_audience_id,omitzero"``: AssociatedAudienceID: Optional existing audience identifier to associate; Meta does not document the association rules for this operation; usually omit.
- `EnableFetchOrCreate` (`*bool`) — tag ``json:"enable_fetch_or_create,omitzero"``: EnableFetchOrCreate: Optional reuse flag for audience creation; Meta does not document its matching criteria for this operation; usually omit.

#### `type CreateAdAccountPublisherBlockListsParams` (struct)

```go
type CreateAdAccountPublisherBlockListsParams struct {
	// Name: Name of the block list.
	Name string `json:"name,omitzero"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
}
```

CreateAdAccountPublisherBlockListsParams holds input parameters for [Client.CreateAdAccountPublisherBlockLists] (METAADS_CREATE_AD_ACCOUNT_PUBLISHER_BLOCK_LISTS).

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitzero"``: Name: Name of the block list.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.

#### `type CreateAdAccountReachFrequencyPredictionsParams` (struct)

```go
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
```

CreateAdAccountReachFrequencyPredictionsParams holds input parameters for [Client.CreateAdAccountReachFrequencyPredictions] (METAADS_CREATE_AD_ACCOUNT_REACH_FREQUENCY_PREDICTIONS).

**Campos:**

- `Reach` (`*int64`) — tag ``json:"reach,omitzero"``: Reach: The desired reach of the set, must be at least the minimum reach for the target country.
- `Action` (`string`) — tag ``json:"action,omitzero"``: Action: Prediction operation: quote for an estimate, reserve to reserve inventory, or cancel to cancel a reservation.
- `Budget` (`*int64`) — tag ``json:"budget,omitzero"``: Budget: Expected lifetime budget in cents in the currency for the ad account.
- `DealID` (`string`) — tag ``json:"deal_id,omitzero"``: DealID: The ID of the deal which this prediction belongs to.
- `EndTime` (`*int64`) — tag ``json:"end_time,omitzero"``: EndTime: Same as stop_time.
- `Objective` (`string`) — tag ``json:"objective,omitzero"``: Objective: Default value: REACH.
- `StopTime` (`*int64`) — tag ``json:"stop_time,omitzero"``: StopTime: Unix timestamp for the set stop time.
- `AdFormats` (`[]json.RawMessage`) — tag ``json:"ad_formats,omitzero"``: AdFormats: Optional array of ad-format objects.
- `Exceptions` (`*bool`) — tag ``json:"exceptions,omitzero"``: Exceptions: Optional exceptions flag.
- `GrpBuying` (`*bool`) — tag ``json:"grp_buying,omitzero"``: GrpBuying: Optional GRP-buying flag.
- `Impression` (`*int64`) — tag ``json:"impression,omitzero"``: Impression: Optional impression count as a nonnegative integer.
- `StartTime` (`*int64`) — tag ``json:"start_time,omitzero"``: StartTime: Unix timestamp for the set start time.
- `TargetCpm` (`*int64`) — tag ``json:"target_cpm,omitzero"``: TargetCpm: Optional target cost per thousand impressions.
- `BuyingType` (`string`) — tag ``json:"buying_type,omitzero"``: BuyingType: Buying model for the prediction; choose a supported value such as AUCTION or RESERVED.
- `TargetSpec` (`json.RawMessage`) — tag ``json:"target_spec,omitzero"``: TargetSpec: Targeting spec object, at most 65000 characters when serialized.
- `IsFullView` (`*bool`) — tag ``json:"is_full_view,omitzero"``: IsFullView: Optional full-view flag.
- `ProductType` (`string`) — tag ``json:"product_type,omitzero"``: ProductType: Prediction product: ADS_BURST, ADS_SUPER_BURST, REELS_TRENDING_ADS or STANDARD.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.
- `FrequencyCap` (`*int64`) — tag ``json:"frequency_cap,omitzero"``: FrequencyCap: Frequency cap for interval_frequency_cap_reset_period when supplied, otherwise for the campaign lifetime.
- `DestinationID` (`string`) — tag ``json:"destination_id,omitzero"``: DestinationID: ID of the promoted Page or app, used for Page- or app-specific reach and cost predictions.
- `IsBonusMedia` (`*bool`) — tag ``json:"is_bonus_media,omitzero"``: IsBonusMedia: Optional bonus-media flag.
- `DestinationIDs` (`[]json.RawMessage`) — tag ``json:"destination_ids,omitzero"``: DestinationIDs: Array of ID's of the Facebook Page or App which the ad promotes.
- `ExpirationTime` (`*int64`) — tag ``json:"expiration_time,omitzero"``: ExpirationTime: Optional prediction expiration time.
- `PredictionMode` (`*int64`) — tag ``json:"prediction_mode,omitzero"``: PredictionMode: Set 0 to create a prediction of budget based on expected reach.
- `NumCurvePoints` (`*int64`) — tag ``json:"num_curve_points,omitzero"``: NumCurvePoints: Number of curve points to return, at most 800; omit to use Meta's default.
- `RfPredictionID` (`string`) — tag ``json:"rf_prediction_id,omitzero"``: RfPredictionID: ID of an existing reach-and-frequency prediction from result.data[].id in METAADS_GET_AD_ACCOUNT_REACH_FREQUENCY_PREDICTIONS; request...
- `StoryEventType` (`*int64`) — tag ``json:"story_event_type,omitzero"``: StoryEventType: Mobile-device ad-format flag, required when targeting all mobile devices: 0 for neither video nor canvas, 128 for video, 256 for canvas,...
- `TargetFrequency` (`*int64`) — tag ``json:"target_frequency,omitzero"``: TargetFrequency: Target number of impressions per person for the frequency period; the Target Frequency counterpart of frequency_cap.
- `CampaignGroupID` (`string`) — tag ``json:"campaign_group_id,omitzero"``: CampaignGroupID: The ID of the campaign which this prediction belongs to.
- `InstreamPackages` (`[]json.RawMessage`) — tag ``json:"instream_packages,omitzero"``: InstreamPackages: Instream package of the campaign.
- `OptimizationGoal` (`string`) — tag ``json:"optimization_goal,omitzero"``: OptimizationGoal: Optimization goal for the prediction, as a string.
- `IsConversionGoal` (`*bool`) — tag ``json:"is_conversion_goal,omitzero"``: IsConversionGoal: Optional conversion-goal flag.
- `IsReservedBuying` (`*bool`) — tag ``json:"is_reserved_buying,omitzero"``: IsReservedBuying: Optional reserved-buying flag.
- `DayPartingSchedule` (`[]json.RawMessage`) — tag ``json:"day_parting_schedule,omitzero"``: DayPartingSchedule: Daily delivery schedules as provider objects requiring start_minute and end_minute (zero-based integer minutes of the day) and days...
- `ExistingCampaignID` (`string`) — tag ``json:"existing_campaign_id,omitzero"``: ExistingCampaignID: Numeric ID of an existing campaign associated with the prediction, from data[].id in METAADS_LIST_CAMPAIGNS.
- `TrendingTopicsSpec` (`json.RawMessage`) — tag ``json:"trending_topics_spec,omitzero"``: TrendingTopicsSpec: Reels Trending Ads object with is_all_trending (boolean, default false), is_special_budget_alloc (boolean, default false) and...
- `IsBalancedFrequency` (`*bool`) — tag ``json:"is_balanced_frequency,omitzero"``: IsBalancedFrequency: Set true when using frequency_cap or interval_frequency_cap_reset_period to enable balanced-frequency controls.
- `RfPredictionIDToShare` (`string`) — tag ``json:"rf_prediction_id_to_share,omitzero"``: RfPredictionIDToShare: ID of a previously created prediction.
- `AuctionEntryOptionIndex` (`*int64`) — tag ``json:"auction_entry_option_index,omitzero"``: AuctionEntryOptionIndex: Optional auction-entry option index as a nonnegative integer.
- `IsHigherAverageFrequency` (`*bool`) — tag ``json:"is_higher_average_frequency,omitzero"``: IsHigherAverageFrequency: Optional higher-average-frequency flag.
- `RfPredictionIDToRelease` (`string`) — tag ``json:"rf_prediction_id_to_release,omitzero"``: RfPredictionIDToRelease: ID of an existing reach-and-frequency prediction to release, from result.data[].id in...
- `VideoViewLengthConstraint` (`*int64`) — tag ``json:"video_view_length_constraint,omitzero"``: VideoViewLengthConstraint: Optional video-view length constraint.
- `TargetFrequencyResetPeriod` (`*int64`) — tag ``json:"target_frequency_reset_period,omitzero"``: TargetFrequencyResetPeriod: Target Frequency reset period, the counterpart of interval_frequency_cap_reset_period.
- `IsReachAndFrequencyIoBuying` (`*bool`) — tag ``json:"is_reach_and_frequency_io_buying,omitzero"``: IsReachAndFrequencyIoBuying: Optional reach-and-frequency insertion-order buying flag.
- `IntervalFrequencyCapResetPeriod` (`*int64`) — tag ``json:"interval_frequency_cap_reset_period,omitzero"``: IntervalFrequencyCapResetPeriod: Custom period to reset frequency cap.

#### `type CreateAdAccountRulesParams` (struct)

```go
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
```

CreateAdAccountRulesParams holds input parameters for [Client.CreateAdAccountRules] (METAADS_CREATE_AD_ACCOUNT_RULES).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: Name of the rule.
- `Status` (`string`) — tag ``json:"status,omitzero"``: Status: The status of a rule.
- `AccountID` (`string`) — tag ``json:"account_id,omitzero"``: AccountID: Leave empty. The account comes from ad_account_id.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.
- `ScheduleSpec` (`json.RawMessage`) — tag ``json:"schedule_spec,omitzero"``: ScheduleSpec: Object with schedule_type (DAILY, HOURLY, SEMI_HOURLY, CUSTOM) and, for CUSTOM, schedule: a list of {start_minute, end_minute, days}.
- `ExecutionSpec` (`json.RawMessage`) — tag ``json:"execution_spec"``: ExecutionSpec: Provider rule-execution object requiring execution_type.
- `EvaluationSpec` (`json.RawMessage`) — tag ``json:"evaluation_spec"``: EvaluationSpec: Provider rule-evaluation object requiring evaluation_type (SCHEDULE or TRIGGER) and filters.
- `UiCreationSource` (`string`) — tag ``json:"ui_creation_source,omitzero"``: UiCreationSource: Optional enum identifying the Meta interface where the rule was created, such as RULES_MANAGEMENT_PAGE_TOP_NAV; usually omit for...
- `RecommendedRuleKey` (`string`) — tag ``json:"recommended_rule_key,omitzero"``: RecommendedRuleKey: Provider key identifying the recommended rule.

#### `type CreateAdAccountValueRuleSetParams` (struct)

```go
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
```

CreateAdAccountValueRuleSetParams holds input parameters for [Client.CreateAdAccountValueRuleSet] (METAADS_CREATE_AD_ACCOUNT_VALUE_RULE_SET).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: Display name for the new value rule set.
- `Rules` (`[]json.RawMessage`) — tag ``json:"rules"``: Rules: Value rules. Each needs name, adjust_sign (INCREASE or DECREASE), adjust_value (percent: 1-1000 to increase, 1-90 to decrease) and...
- `Origin` (`string`) — tag ``json:"origin,omitzero"``: Origin: Origin of the value-rule set.
- `EntryPoint` (`string`) — tag ``json:"entry_point,omitzero"``: EntryPoint: Optional entry-point label for rule-set creation.
- `ProductType` (`string`) — tag ``json:"product_type,omitzero"``: ProductType: Optional product category for the rule set; choose one of the listed values, or omit for Meta's default.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.

#### `type CreateAdCreativeParams` (struct)

```go
type CreateAdCreativeParams struct {
	// Name: Name of your ad creative.
	Name string `json:"name"`
	// Creative: The creative specifications for your ad.
	Creative json.RawMessage `json:"creative"`
	// AccountID: The ad account ID where you want to create the creative.
	AccountID string `json:"account_id"`
}
```

CreateAdCreativeParams holds input parameters for [Client.CreateAdCreative] (METAADS_CREATE_AD_CREATIVE).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: Name of your ad creative.
- `Creative` (`json.RawMessage`) — tag ``json:"creative"``: Creative: The creative specifications for your ad.
- `AccountID` (`string`) — tag ``json:"account_id"``: AccountID: The ad account ID where you want to create the creative.

#### `type CreateAdObjectBudgetScheduleParams` (struct)

```go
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
```

CreateAdObjectBudgetScheduleParams holds input parameters for [Client.CreateAdObjectBudgetSchedule] (METAADS_CREATE_AD_OBJECT_BUDGET_SCHEDULE).

**Campos:**

- `TimeEnd` (`int64`) — tag ``json:"time_end"``: TimeEnd: End time as Unix seconds, on a 15-minute boundary and at least three hours after time_start.
- `ObjectID` (`string`) — tag ``json:"object_id"``: ObjectID: Numeric ID of a campaign using campaign budget optimization (CBO), or an ad set.
- `TimeStart` (`int64`) — tag ``json:"time_start"``: TimeStart: Future start time as Unix seconds, aligned to a 15-minute boundary (divisible by 900).
- `BudgetValue` (`int64`) — tag ``json:"budget_value"``: BudgetValue: Amount of budget increase during the high-demand period, not the total budget.
- `BudgetValueType` (`string`) — tag ``json:"budget_value_type"``: BudgetValueType: Whether budget_value increases the budget by an absolute amount (ABSOLUTE) or a multiplier value (MULTIPLIER).

#### `type CreateAdParams` (struct)

```go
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
```

CreateAdParams holds input parameters for [Client.CreateAd] (METAADS_CREATE_AD).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: Name of the ad.
- `Status` (`string`) — tag ``json:"status,omitzero"``: Status: Initial status of the ad.
- `Creative` (`json.RawMessage`) — tag ``json:"creative"``: Creative: Creative specifications for the ad.
- `AdSetID` (`string`) — tag ``json:"ad_set_id"``: AdSetID: ID of the ad set to create the ad in.
- `BidAmount` (`*int64`) — tag ``json:"bid_amount,omitzero"``: BidAmount: Bid amount in cents (overrides ad set bid).
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: ID of the ad account (e.g.
- `TrackingSpecs` (`[]json.RawMessage`) — tag ``json:"tracking_specs,omitzero"``: TrackingSpecs: Tracking specifications for the ad.

#### `type CreateAdSetParams` (struct)

```go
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
```

CreateAdSetParams holds input parameters for [Client.CreateAdSet] (METAADS_CREATE_AD_SET).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: Name of the ad set.
- `Status` (`string`) — tag ``json:"status,omitzero"``: Status: Initial status of the ad set.
- `EndTime` (`string`) — tag ``json:"end_time,omitzero"``: EndTime: End time in ISO 8601 format.
- `Targeting` (`json.RawMessage`) — tag ``json:"targeting"``: Targeting: Targeting specifications for the ad set.
- `AccountID` (`string`) — tag ``json:"account_id"``: AccountID: ID of the ad account to create the ad set in.
- `BidAmount` (`*int64`) — tag ``json:"bid_amount,omitzero"``: BidAmount: Bid amount in cents.
- `StartTime` (`string`) — tag ``json:"start_time,omitzero"``: StartTime: Start time in ISO 8601 format.
- `CampaignID` (`string`) — tag ``json:"campaign_id"``: CampaignID: ID of the campaign to create the ad set in.
- `BidStrategy` (`string`) — tag ``json:"bid_strategy,omitzero"``: BidStrategy: Bid strategy for the ad set.
- `DailyBudget` (`*float64`) — tag ``json:"daily_budget,omitzero"``: DailyBudget: Average daily budget for this ad set in account currency.
- `BillingEvent` (`string`) — tag ``json:"billing_event"``: BillingEvent: The billing event for the ad set.
- `BidConstraints` (`json.RawMessage`) — tag ``json:"bid_constraints,omitzero"``: BidConstraints: Bid constraint values for bid strategies that require them.
- `LifetimeBudget` (`*float64`) — tag ``json:"lifetime_budget,omitzero"``: LifetimeBudget: Lifetime budget limit for this ad set in account currency.
- `PromotedObject` (`json.RawMessage`) — tag ``json:"promoted_object,omitzero"``: PromotedObject: Object promoted by the ad set.
- `OptimizationGoal` (`string`) — tag ``json:"optimization_goal"``: OptimizationGoal: The optimization goal for the ad set.

#### `type CreateAdStudyParams` (struct)

```go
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
```

CreateAdStudyParams holds input parameters for [Client.CreateAdStudy] (METAADS_CREATE_AD_STUDY).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: Name of the ad study.
- `Type` (`string`) — tag ``json:"type,omitzero"``: Type: Meta ad-study type.
- `Cells` (`[]json.RawMessage`) — tag ``json:"cells"``: Cells: Study cells and the campaigns, ad sets, ads, or ad accounts each tests.
- `Viewers` (`[]string`) — tag ``json:"viewers,omitzero"``: Viewers: Positive numeric Meta user IDs allowed to view the study.
- `EndTime` (`int64`) — tag ``json:"end_time"``: EndTime: Study end time as a Unix timestamp in seconds.
- `Objectives` (`[]json.RawMessage`) — tag ``json:"objectives,omitzero"``: Objectives: Meta study objective objects.
- `StartTime` (`int64`) — tag ``json:"start_time"``: StartTime: Study start time as a Unix timestamp in seconds.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Numeric ID of the Meta business that will own the ad study.
- `Description` (`string`) — tag ``json:"description,omitzero"``: Description: Optional description of the ad study.
- `ClientBusiness` (`string`) — tag ``json:"client_business,omitzero"``: ClientBusiness: Numeric ID of the client business.
- `ConfidenceLevel` (`*float64`) — tag ``json:"confidence_level,omitzero"``: ConfidenceLevel: Statistical confidence level for the study.
- `CooldownStartTime` (`*int64`) — tag ``json:"cooldown_start_time,omitzero"``: CooldownStartTime: Cooldown start time as a Unix timestamp in seconds.
- `CreativeTestConfig` (`json.RawMessage`) — tag ``json:"creative_test_config,omitzero"``: CreativeTestConfig: Meta creative-test configuration object.
- `ObservationEndTime` (`*int64`) — tag ``json:"observation_end_time,omitzero"``: ObservationEndTime: Observation end time as a Unix timestamp in seconds.

#### `type CreateAdVideoCommentsParams` (struct)

```go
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
```

CreateAdVideoCommentsParams holds input parameters for [Client.CreateAdVideoComments] (METAADS_CREATE_AD_VIDEO_COMMENTS).

**Campos:**

- `Text` (`string`) — tag ``json:"text,omitzero"``: Text: Same as message. Supply message (or an attachment input).
- `Message` (`string`) — tag ``json:"message,omitzero"``: Message: Comment text. Supply message (or an attachment input).
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Numeric ID of the Page owning the video.
- `Tracking` (`string`) — tag ``json:"tracking,omitzero"``: Tracking: Optional comment-tracking string.
- `ObjectID` (`string`) — tag ``json:"object_id,omitzero"``: ObjectID: Optional existing Meta object ID associated with the comment.
- `IsOffline` (`*bool`) — tag ``json:"is_offline,omitzero"``: IsOffline: Optional offline-comment flag.
- `AdVideoID` (`string`) — tag ``json:"ad_video_id"``: AdVideoID: Numeric ID of the ad video.
- `AttachmentID` (`string`) — tag ``json:"attachment_id,omitzero"``: AttachmentID: ID of an existing uploaded attachment to include in the comment.
- `NectarModule` (`string`) — tag ``json:"nectar_module,omitzero"``: NectarModule: Optional module label for the comment.
- `AttachmentURL` (`string`) — tag ``json:"attachment_url,omitzero"``: AttachmentURL: URL of the image or other attachment to include in the comment.
- `FeedbackSource` (`string`) — tag ``json:"feedback_source,omitzero"``: FeedbackSource: Optional feedback-source string.
- `ParentCommentID` (`string`) — tag ``json:"parent_comment_id,omitzero"``: ParentCommentID: ID of the comment to reply to, exactly as returned by Meta.
- `AttachmentShareURL` (`string`) — tag ``json:"attachment_share_url,omitzero"``: AttachmentShareURL: URL to share as the comment attachment.
- `CommentPrivacyValue` (`string`) — tag ``json:"comment_privacy_value,omitzero"``: CommentPrivacyValue: Privacy setting for the new comment; choose a supported value.
- `FacepileMentionedIDs` (`[]string`) — tag ``json:"facepile_mentioned_ids,omitzero"``: FacepileMentionedIDs: Optional array of existing Meta IDs for mentioned people.

#### `type CreateAdVideoParams` (struct)

```go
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
```

CreateAdVideoParams holds input parameters for [Client.CreateAdVideo] (METAADS_CREATE_AD_VIDEO).

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitzero"``: Name: Optional internal name for the ad video.
- `Title` (`string`) — tag ``json:"title,omitzero"``: Title: Optional title for the ad video.
- `Video` (`json.RawMessage`) — tag ``json:"video,omitzero"``: Video: One local video file to upload directly, up to 100 MiB.
- `FileURL` (`string`) — tag ``json:"file_url,omitzero"``: FileURL: Public HTTP(S) URL that Meta can fetch for the video.
- `Description` (`string`) — tag ``json:"description,omitzero"``: Description: Optional description for the ad video.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ad account ID, with or without the act_ prefix.

#### `type CreateAdVideoPollsParams` (struct)

```go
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
```

CreateAdVideoPollsParams holds input parameters for [Client.CreateAdVideoPolls] (METAADS_CREATE_AD_VIDEO_POLLS).

**Campos:**

- `Options` (`[]string`) — tag ``json:"options"``: Options: Answer choices shown to viewers, as an array of strings, for example ["Yes", "No"].
- `Question` (`string`) — tag ``json:"question"``: Question: Question text viewers will answer in the video poll.
- `AdVideoID` (`string`) — tag ``json:"ad_video_id"``: AdVideoID: Numeric ID of the ad video.
- `DefaultOpen` (`*bool`) — tag ``json:"default_open,omitzero"``: DefaultOpen: Optional initial poll-open setting; Meta does not document its display behavior; usually omit.
- `ShowResults` (`*bool`) — tag ``json:"show_results,omitzero"``: ShowResults: Optional poll-results display setting; Meta does not document when results become visible; usually omit.
- `ShowGradient` (`*bool`) — tag ``json:"show_gradient,omitzero"``: ShowGradient: Optional poll gradient-display setting; Meta does not document its display behavior; usually omit.
- `CorrectOption` (`*int64`) — tag ``json:"correct_option,omitzero"``: CorrectOption: Number of the correct answer in options, counting from 1.
- `CloseAfterVoting` (`*bool`) — tag ``json:"close_after_voting,omitzero"``: CloseAfterVoting: Optional control for closing the poll after a vote; Meta does not document its display behavior; usually omit.

#### `type CreateAudienceRequest` (struct)

```go
type CreateAudienceRequest struct {
	// AccountID is the ad account ID (with or without "act_" prefix).
	AccountID string
	// Name is the audience name (passed without TrimSpace).
	Name string
	// Description is an optional description (passed without TrimSpace).
	Description string
	// CustomerFileSource is required: USER_PROVIDED_ONLY, PARTNER_PROVIDED_ONLY,
	// or BOTH_USER_AND_PARTNER_PROVIDED.
	CustomerFileSource string
	// RetentionDays is optional (> 0 if set).
	RetentionDays *int64
	// Members is the optional list of people to normalize, hash (SHA-256), and
	// upload in batches of up to 10,000.
	Members []AudienceMember
}
```

CreateAudienceRequest is the input for [Client.CreateCustomerAudience].
Personal member data is redacted in [CreateAudienceRequest.String] and
[CreateAudienceRequest.GoString].

**Campos:**

- `AccountID` (`string`): AccountID is the ad account ID (with or without "act_" prefix).
- `Name` (`string`): Name is the audience name (passed without TrimSpace).
- `Description` (`string`): Description is an optional description (passed without TrimSpace).
- `CustomerFileSource` (`string`): CustomerFileSource is required: USER_PROVIDED_ONLY, PARTNER_PROVIDED_ONLY,
- `RetentionDays` (`*int64`): RetentionDays is optional (> 0 if set).
- `Members` (`[]AudienceMember`): Members is the optional list of people to normalize, hash (SHA-256), and

**Métodos:**

```go
func (r CreateAudienceRequest) GoString() string
```

- **Retornos:** `string`

GoString redacts member personal data.

```go
func (r CreateAudienceRequest) String() string
```

- **Retornos:** `string`

String redacts member personal data.

#### `type CreateAudienceResult` (struct)

```go
type CreateAudienceResult struct {
	// AudienceID is the created Custom Audience ID.
	AudienceID string
	// AccountID is the normalized ad account ID.
	AccountID string
	// Name is the created audience name.
	Name string
	// UploadedCount is the total number of members successfully uploaded.
	UploadedCount int
	// BatchesSent is the number of upload batches successfully sent.
	BatchesSent int
	// LogIDs records every Composio log ID produced during the call.
	LogIDs []string
	// Raw holds the last raw JSON payload returned.
	Raw json.RawMessage
	// Raws holds all raw JSON payloads returned in order.
	Raws []json.RawMessage
}
```

CreateAudienceResult holds the created audience ID and upload progress from
[Client.CreateCustomerAudience].

**Campos:**

- `AudienceID` (`string`): AudienceID is the created Custom Audience ID.
- `AccountID` (`string`): AccountID is the normalized ad account ID.
- `Name` (`string`): Name is the created audience name.
- `UploadedCount` (`int`): UploadedCount is the total number of members successfully uploaded.
- `BatchesSent` (`int`): BatchesSent is the number of upload batches successfully sent.
- `LogIDs` (`[]string`): LogIDs records every Composio log ID produced during the call.
- `Raw` (`json.RawMessage`): Raw holds the last raw JSON payload returned.
- `Raws` (`[]json.RawMessage`): Raws holds all raw JSON payloads returned in order.

#### `type CreateBusinessAdAccountParams` (struct)

```go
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
```

CreateBusinessAdAccountParams holds input parameters for [Client.CreateBusinessAdAccount] (METAADS_CREATE_BUSINESS_AD_ACCOUNT).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: The name of the ad account.
- `Invoice` (`*bool`) — tag ``json:"invoice,omitzero"``: Invoice: If business manager has Business Manager Owned Normal Credit Line on file on the FB CRM, it will attach the ad account to that credit line.
- `Partner` (`string`) — tag ``json:"partner"``: Partner: The advertising partner for this account, if there is one.
- `Currency` (`string`) — tag ``json:"currency"``: Currency: The currency used for the account.
- `PoNumber` (`string`) — tag ``json:"po_number,omitzero"``: PoNumber: Purchase order number.
- `FundingID` (`string`) — tag ``json:"funding_id,omitzero"``: FundingID: ID of the payment method.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Numeric ID of the business.
- `TimezoneID` (`int64`) — tag ``json:"timezone_id"``: TimezoneID: Numeric Meta timezone ID, from https://developers.facebook.com/docs/marketing-api/reference/ad-account/timezone-ids/ (for example 1 =...
- `MediaAgency` (`string`) — tag ``json:"media_agency"``: MediaAgency: The agency, this could be your own business.
- `EndAdvertiser` (`string`) — tag ``json:"end_advertiser"``: EndAdvertiser: End advertiser Page alias/ID or App ID, or NONE or UNFOUND.
- `IsDirectSales` (`*bool`) — tag ``json:"is_direct_sales,omitzero"``: IsDirectSales: Whether the corporate sales channel is direct sales; sent as Meta's io field.
- `InvoiceGroupID` (`string`) — tag ``json:"invoice_group_id,omitzero"``: InvoiceGroupID: The ID of the invoice group this adaccount should be enrolled in.
- `InvoicingEmails` (`[]string`) — tag ``json:"invoicing_emails,omitzero"``: InvoicingEmails: Emails addressed where invoices will be sent.
- `AdAccountCreatedFromBmFlag` (`*bool`) — tag ``json:"ad_account_created_from_bm_flag,omitzero"``: AdAccountCreatedFromBmFlag: Optional Business Manager account-creation flag.

#### `type CreateBusinessAdsDatasetParams` (struct)

```go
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
```

CreateBusinessAdsDatasetParams holds input parameters for [Client.CreateBusinessAdsDataset] (METAADS_CREATE_BUSINESS_ADS_DATASET).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: Display name for the new advertising dataset, as text.
- `AppID` (`string`) — tag ``json:"app_id,omitzero"``: AppID: Numeric ID of an existing app to associate with the dataset, from data[].id in METAADS_LIST_OWNED_APPS for a business-owned app.
- `IsCRM` (`*bool`) — tag ``json:"is_crm,omitzero"``: IsCRM: Whether this is a CRM dataset.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Numeric ID of the business.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id,omitzero"``: AdAccountID: ID of an existing ad account to associate with the dataset, from data[].id in METAADS_LIST_BUSINESS_AD_ACCOUNTS.

#### `type CreateBusinessAudienceNetworkApplicationParams` (struct)

```go
type CreateBusinessAudienceNetworkApplicationParams struct {
	// Name: Display name for the new Audience Network application.
	Name string `json:"name"`
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
}
```

CreateBusinessAudienceNetworkApplicationParams holds input parameters for [Client.CreateBusinessAudienceNetworkApplication] (METAADS_CREATE_BUSINESS_AUDIENCE_NETWORK_APPLICATION).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: Display name for the new Audience Network application.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Numeric ID of the business.

#### `type CreateBusinessBlockListDraftsParams` (struct)

```go
type CreateBusinessBlockListDraftsParams struct {
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
	// PublisherURLsFile: File containing publisher URLs to include in a draft block list.
	PublisherURLsFile json.RawMessage `json:"publisher_urls_file"`
}
```

CreateBusinessBlockListDraftsParams holds input parameters for [Client.CreateBusinessBlockListDrafts] (METAADS_CREATE_BUSINESS_BLOCK_LIST_DRAFTS).

**Campos:**

- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Numeric ID of the business.
- `PublisherURLsFile` (`json.RawMessage`) — tag ``json:"publisher_urls_file"``: PublisherURLsFile: File containing publisher URLs to include in a draft block list.

#### `type CreateBusinessCreativeFoldersParams` (struct)

```go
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
```

CreateBusinessCreativeFoldersParams holds input parameters for [Client.CreateBusinessCreativeFolders] (METAADS_CREATE_BUSINESS_CREATIVE_FOLDERS).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: Display name for the new creative-library folder.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Numeric ID of the business.
- `Description` (`string`) — tag ``json:"description,omitzero"``: Description: Text describing the creative folder's contents or purpose.
- `ParentFolderID` (`string`) — tag ``json:"parent_folder_id,omitzero"``: ParentFolderID: ID of an existing creative folder to contain the new folder, returned by METAADS_CREATE_BUSINESS_CREATIVE_FOLDERS.

#### `type CreateBusinessEventSourceGroupsParams` (struct)

```go
type CreateBusinessEventSourceGroupsParams struct {
	// Name: Name of the event source group.
	Name string `json:"name"`
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
	// EventSources: Event sources associated with this event source group, such as IDs for pixels.
	EventSources []json.RawMessage `json:"event_sources"`
}
```

CreateBusinessEventSourceGroupsParams holds input parameters for [Client.CreateBusinessEventSourceGroups] (METAADS_CREATE_BUSINESS_EVENT_SOURCE_GROUPS).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: Name of the event source group.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Numeric ID of the business.
- `EventSources` (`[]json.RawMessage`) — tag ``json:"event_sources"``: EventSources: Event sources associated with this event source group, such as IDs for pixels.

#### `type CreateBusinessManagedBusinessesParams` (struct)

```go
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
```

CreateBusinessManagedBusinessesParams holds input parameters for [Client.CreateBusinessManagedBusinesses] (METAADS_CREATE_BUSINESS_MANAGED_BUSINESSES).

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitzero"``: Name: Client business name that's managed by the aggregator business.
- `Vertical` (`string`) — tag ``json:"vertical,omitzero"``: Vertical: Business vertical of business that's managed by the aggregator business.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Numeric ID of the business.
- `TimezoneID` (`string`) — tag ``json:"timezone_id,omitzero"``: TimezoneID: Timezone id of business that's managed by the aggregator business.
- `SalesRepEmail` (`string`) — tag ``json:"sales_rep_email,omitzero"``: SalesRepEmail: Email of sales representative of the business that's managed by the aggregator business.
- `SurveyNumAssets` (`*int64`) — tag ``json:"survey_num_assets,omitzero"``: SurveyNumAssets: Number of assets surveyed of business that's managed by the aggregator business.
- `SurveyNumPeople` (`*int64`) — tag ``json:"survey_num_people,omitzero"``: SurveyNumPeople: Number of people surveyed of business that's managed by the aggregator business.
- `SurveyBusinessType` (`string`) — tag ``json:"survey_business_type,omitzero"``: SurveyBusinessType: Business type of surveyed business that's managed by the aggregator business.
- `ChildBusinessExternalID` (`string`) — tag ``json:"child_business_external_id,omitzero"``: ChildBusinessExternalID: Optional identifier your integration uses for the managed child business; this is not a Meta business ID.
- `ExistingClientBusinessID` (`string`) — tag ``json:"existing_client_business_id,omitzero"``: ExistingClientBusinessID: Existing client business id provided by the client.

#### `type CreateBusinessManagedPartnerBusinessesParams` (struct)

```go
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
```

CreateBusinessManagedPartnerBusinessesParams holds input parameters for [Client.CreateBusinessManagedPartnerBusinesses] (METAADS_CREATE_BUSINESS_MANAGED_PARTNER_BUSINESSES).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: Name of the new managed partner business, as text.
- `Vertical` (`string`) — tag ``json:"vertical"``: Vertical: Industry category of the managed partner business; choose one of the listed values.
- `PageName` (`string`) — tag ``json:"page_name,omitzero"``: PageName: Text name for the partner's Page; omit unless a Page is part of the partner setup.
- `CatalogID` (`string`) — tag ``json:"catalog_id"``: CatalogID: Numeric ID of the product catalog to use for the partner, from METAADS_LIST_OWNED_PRODUCT_CATALOGS.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Numeric ID of the business.
- `TimezoneID` (`string`) — tag ``json:"timezone_id,omitzero"``: TimezoneID: Meta timezone ID as a numeric string; use https://developers.facebook.com/docs/marketing-api/reference/ad-account/timezone-ids/ rather...
- `CreditLimit` (`*int64`) — tag ``json:"credit_limit,omitzero"``: CreditLimit: Optional credit limit as an integer.
- `NoAdAccount` (`*bool`) — tag ``json:"no_ad_account,omitzero"``: NoAdAccount: Optional boolean for ad account creation.
- `PartitionType` (`string`) — tag ``json:"partition_type,omitzero"``: PartitionType: Optional partition setting.
- `SalesRepEmail` (`string`) — tag ``json:"sales_rep_email,omitzero"``: SalesRepEmail: Email address of the sales representative for the partner setup.
- `LineOfCreditID` (`string`) — tag ``json:"line_of_credit_id,omitzero"``: LineOfCreditID: Numeric ID of an existing line of credit.
- `SurveyNumAssets` (`*int64`) — tag ``json:"survey_num_assets,omitzero"``: SurveyNumAssets: Optional asset count for the setup survey, as an integer.
- `SurveyNumPeople` (`*int64`) — tag ``json:"survey_num_people,omitzero"``: SurveyNumPeople: Optional people count for the setup survey, as an integer.
- `AdAccountCurrency` (`string`) — tag ``json:"ad_account_currency,omitzero"``: AdAccountCurrency: Optional ad account currency string.
- `SurveyBusinessType` (`string`) — tag ``json:"survey_business_type,omitzero"``: SurveyBusinessType: Business category for the setup survey; choose one of the listed values.
- `PageProfileImageURL` (`string`) — tag ``json:"page_profile_image_url,omitzero"``: PageProfileImageURL: URI of the profile image for the partner's Page.
- `PartnerFacebookPageURL` (`string`) — tag ``json:"partner_facebook_page_url,omitzero"``: PartnerFacebookPageURL: URL of the partner's Facebook Page, rather than its numeric Page ID.
- `ChildBusinessExternalID` (`string`) — tag ``json:"child_business_external_id,omitzero"``: ChildBusinessExternalID: Your aggregator-assigned identifier for the managed partner business, as a string; not a Meta business ID.
- `SellerTargetingCountries` (`[]string`) — tag ``json:"seller_targeting_countries"``: SellerTargetingCountries: Array of strings identifying the countries the seller targets.
- `SkipPartnerPageCreation` (`*bool`) — tag ``json:"skip_partner_page_creation,omitzero"``: SkipPartnerPageCreation: Optional boolean controlling partner Page creation.
- `SellerExternalWebsiteURL` (`string`) — tag ``json:"seller_external_website_url"``: SellerExternalWebsiteURL: URI of the seller's external website, not a Facebook Page URL.
- `PartnerRegistrationCountries` (`[]string`) — tag ``json:"partner_registration_countries,omitzero"``: PartnerRegistrationCountries: Optional array of strings identifying partner registration countries.

#### `type CreateBusinessOwnedBusinessesParams` (struct)

```go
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
```

CreateBusinessOwnedBusinessesParams holds input parameters for [Client.CreateBusinessOwnedBusinesses] (METAADS_CREATE_BUSINESS_OWNED_BUSINESSES).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: Public display name of the new business.
- `Vertical` (`string`) — tag ``json:"vertical"``: Vertical: Industry category of the new child business; choose a supported uppercase value such as RETAIL or TECHNOLOGY.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Numeric ID of the business.
- `TimezoneID` (`string`) — tag ``json:"timezone_id,omitzero"``: TimezoneID: Meta timezone ID as a decimal string from https://developers.facebook.com/docs/marketing-api/reference/ad-account/timezone-ids/.
- `SharedPageID` (`string`) — tag ``json:"shared_page_id,omitzero"``: SharedPageID: Numeric ID of an existing Page to share with the new child business, from data[].id in METAADS_LIST_OWNED_PAGES.
- `SalesRepEmail` (`string`) — tag ``json:"sales_rep_email,omitzero"``: SalesRepEmail: Email address of the sales representative associated with the child business.
- `SurveyNumAssets` (`*int64`) — tag ``json:"survey_num_assets,omitzero"``: SurveyNumAssets: Nonnegative integer asset count for the business survey.
- `SurveyNumPeople` (`*int64`) — tag ``json:"survey_num_people,omitzero"``: SurveyNumPeople: Nonnegative integer people count for the business survey.
- `PagePermittedTasks` (`[]string`) — tag ``json:"page_permitted_tasks,omitzero"``: PagePermittedTasks: Array of supported Page tasks the new child business gets on the shared Page; use with shared_page_id.
- `ShouldGenerateName` (`*bool`) — tag ``json:"should_generate_name,omitzero"``: ShouldGenerateName: Optional flag to generate a business name.
- `SurveyBusinessType` (`string`) — tag ``json:"survey_business_type,omitzero"``: SurveyBusinessType: Business-type survey answer: ADVERTISER, AGENCY, APP_DEVELOPER or PUBLISHER.
- `ChildBusinessExternalID` (`string`) — tag ``json:"child_business_external_id,omitzero"``: ChildBusinessExternalID: (Optional) An external id that allows you to specify a key for your app to identify the child business.

#### `type CreateBusinessOwnedProductCatalogsParams` (struct)

```go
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
```

CreateBusinessOwnedProductCatalogsParams holds input parameters for [Client.CreateBusinessOwnedProductCatalogs] (METAADS_CREATE_BUSINESS_OWNED_PRODUCT_CATALOGS).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: Name of the catalog.
- `Vertical` (`string`) — tag ``json:"vertical,omitzero"``: Vertical: Default value: commerce.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Numeric ID of the business.
- `BusinessMetadata` (`json.RawMessage`) — tag ``json:"business_metadata,omitzero"``: BusinessMetadata: Object with page_id and external_business_id.
- `ParentCatalogID` (`string`) — tag ``json:"parent_catalog_id,omitzero"``: ParentCatalogID: Optional numeric identifier of the existing parent product catalog for a catalog segment.
- `DaDisplaySettings` (`json.RawMessage`) — tag ``json:"da_display_settings,omitzero"``: DaDisplaySettings: Object: carousel_ad and single_ad, each with transformation_type (background_cropping_and_padding, background_padding, none).
- `PartnerIntegration` (`json.RawMessage`) — tag ``json:"partner_integration,omitzero"``: PartnerIntegration: Partner integration merchant identifier; credential-bearing settings are not accepted.
- `CatalogSegmentFilter` (`json.RawMessage`) — tag ``json:"catalog_segment_filter,omitzero"``: CatalogSegmentFilter: Provide filter for catalog to create a catalog segment.
- `StoreCatalogSettings` (`json.RawMessage`) — tag ``json:"store_catalog_settings,omitzero"``: StoreCatalogSettings: Object with page_id.
- `FlightCatalogSettings` (`json.RawMessage`) — tag ``json:"flight_catalog_settings,omitzero"``: FlightCatalogSettings: Object with generate_items_from_events (default false).
- `AdditionalVerticalOption` (`string`) — tag ``json:"additional_vertical_option,omitzero"``: AdditionalVerticalOption: Additional catalog configurations that does not introduce either new verticals or subverticals.
- `DestinationCatalogSettings` (`json.RawMessage`) — tag ``json:"destination_catalog_settings,omitzero"``: DestinationCatalogSettings: Object with generate_items_from_pages (default false).
- `CatalogSegmentProductSetID` (`string`) — tag ``json:"catalog_segment_product_set_id,omitzero"``: CatalogSegmentProductSetID: Optional existing product set identifier for the new catalog segment; Meta does not document additional selection rules here; usually omit.

#### `type CreateBusinessPixelsParams` (struct)

```go
type CreateBusinessPixelsParams struct {
	// Name: Display name for the new business Pixel.
	Name string `json:"name"`
	// IsCRM: Optional CRM flag for the new Pixel; usually omit unless your setup calls for it.
	IsCRM *bool `json:"is_crm,omitzero"`
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
}
```

CreateBusinessPixelsParams holds input parameters for [Client.CreateBusinessPixels] (METAADS_CREATE_BUSINESS_PIXELS).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: Display name for the new business Pixel.
- `IsCRM` (`*bool`) — tag ``json:"is_crm,omitzero"``: IsCRM: Optional CRM flag for the new Pixel; usually omit unless your setup calls for it.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Numeric ID of the business.

#### `type CreateBusinessSystemUserParams` (struct)

```go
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
```

CreateBusinessSystemUserParams holds input parameters for [Client.CreateBusinessSystemUser] (METAADS_CREATE_BUSINESS_SYSTEM_USER).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: Name of system user to be added to this business.
- `Role` (`string`) — tag ``json:"role,omitzero"``: Role: Role of system user to be added to this business.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Numeric ID of the business.
- `SystemUserID` (`string`) — tag ``json:"system_user_id,omitzero"``: SystemUserID: App-scoped ID of an existing system user.

#### `type CreateBusinessUserParams` (struct)

```go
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
```

CreateBusinessUserParams holds input parameters for [Client.CreateBusinessUser] (METAADS_CREATE_BUSINESS_USER).

**Campos:**

- `Role` (`string`) — tag ``json:"role,omitzero"``: Role: Role of user to add to this business.
- `Email` (`string`) — tag ``json:"email"``: Email: Email of user to be added to this business.
- `Tasks` (`[]string`) — tag ``json:"tasks,omitzero"``: Tasks: Optional business tasks to grant on invitation, as a list of the allowed task names.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Numeric ID of the business.
- `InvitedUserType` (`[]json.RawMessage`) — tag ``json:"invited_user_type,omitzero"``: InvitedUserType: Not passing a value will default to 'FB'.

#### `type CreateCampaignParams` (struct)

```go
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
```

CreateCampaignParams holds input parameters for [Client.CreateCampaign] (METAADS_CREATE_CAMPAIGN).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: Name of the campaign.
- `Status` (`string`) — tag ``json:"status,omitzero"``: Status: Initial status of the campaign.
- `Objective` (`string`) — tag ``json:"objective"``: Objective: The objective of the campaign.
- `AccountID` (`string`) — tag ``json:"account_id"``: AccountID: The ID of the ad account to create the campaign in.
- `BidStrategy` (`string`) — tag ``json:"bid_strategy,omitzero"``: BidStrategy: Bidding strategy for the campaign.
- `DailyBudget` (`*float64`) — tag ``json:"daily_budget,omitzero"``: DailyBudget: Average daily budget in account currency.
- `LifetimeBudget` (`*float64`) — tag ``json:"lifetime_budget,omitzero"``: LifetimeBudget: Lifetime budget limit in account currency.
- `SpecialAdCategories` (`[]string`) — tag ``json:"special_ad_categories,omitzero"``: SpecialAdCategories: List of special ad categories that apply to this campaign.
- `IsAdsetBudgetSharingEnabled` (`*bool`) — tag ``json:"is_adset_budget_sharing_enabled,omitzero"``: IsAdsetBudgetSharingEnabled: Ad set budget sharing allows up to 20% of your budget to be shared with other ad sets in the same campaign for improved performance.

#### `type CreateCatalogProductSetParams` (struct)

```go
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
```

CreateCatalogProductSetParams holds input parameters for [Client.CreateCatalogProductSet] (METAADS_CREATE_CATALOG_PRODUCT_SET).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: Nonblank display name for the product set.
- `Filter` (`json.RawMessage`) — tag ``json:"filter,omitzero"``: Filter: Optional Meta product-selection filter object.
- `CatalogID` (`string`) — tag ``json:"catalog_id"``: CatalogID: Numeric ID of the Meta product catalog in which to create the set.
- `RetailerID` (`string`) — tag ``json:"retailer_id,omitzero"``: RetailerID: Optional merchant-defined identifier for the product set.
- `OrderingInfo` (`[]json.RawMessage`) — tag ``json:"ordering_info,omitzero"``: OrderingInfo: Optional provider ordering values; every value must be nonnegative.
- `PublishToShops` (`[]json.RawMessage`) — tag ``json:"publish_to_shops,omitzero"``: PublishToShops: Optional provider shop-publication setting objects.

#### `type CreateCustomAudienceParams` (struct)

```go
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
```

CreateCustomAudienceParams holds input parameters for [Client.CreateCustomAudience] (METAADS_CREATE_CUSTOM_AUDIENCE).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: Name of the custom audience.
- `Rule` (`json.RawMessage`) — tag ``json:"rule,omitzero"``: Rule: Rule for website/app custom audiences.
- `Prefill` (`*bool`) — tag ``json:"prefill,omitzero"``: Prefill: Whether to prefill the audience with available data.
- `Subtype` (`string`) — tag ``json:"subtype,omitzero"``: Subtype: Use CUSTOM for customer-list audiences and VIDEO for video engagement.
- `AccountID` (`string`) — tag ``json:"account_id"``: AccountID: The ID of the ad account to create the custom audience in.
- `Description` (`string`) — tag ``json:"description,omitzero"``: Description: Description of the custom audience.
- `ContentType` (`string`) — tag ``json:"content_type,omitzero"``: ContentType: Content type for dynamic product catalog audiences.
- `RetentionDays` (`*int64`) — tag ``json:"retention_days,omitzero"``: RetentionDays: Number of days to keep the audience data.
- `CustomerFileSource` (`string`) — tag ``json:"customer_file_source,omitzero"``: CustomerFileSource: Source of the customer file data.

#### `type CreateCustomConversionParams` (struct)

```go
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
```

CreateCustomConversionParams holds input parameters for [Client.CreateCustomConversion] (METAADS_CREATE_CUSTOM_CONVERSION).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: Name of the custom conversion.
- `Rule` (`json.RawMessage`) — tag ``json:"rule,omitzero"``: Rule: Matching rule as a JSON object.
- `Description` (`string`) — tag ``json:"description,omitzero"``: Description: Optional description of the custom conversion.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ad account ID, with or without the act_ prefix.
- `AdvancedRule` (`json.RawMessage`) — tag ``json:"advanced_rule,omitzero"``: AdvancedRule: Advanced multi-source matching rule as a JSON object.
- `EventSourceID` (`string`) — tag ``json:"event_source_id,omitzero"``: EventSourceID: Numeric ID of the Pixel, offline event set, or other event source.
- `CustomEventType` (`string`) — tag ``json:"custom_event_type,omitzero"``: CustomEventType: Standard event category assigned to the custom conversion.
- `ActionSourceType` (`string`) — tag ``json:"action_source_type,omitzero"``: ActionSourceType: Source from which conversion actions originate.
- `DefaultConversionValue` (`*float64`) — tag ``json:"default_conversion_value,omitzero"``: DefaultConversionValue: Default monetary value assigned to matching conversions.

#### `type CreateLeadFormParams` (struct)

```go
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
```

CreateLeadFormParams holds input parameters for [Client.CreateLeadForm] (METAADS_CREATE_LEAD_FORM).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: Internal name for the lead form.
- `Locale` (`string`) — tag ``json:"locale,omitzero"``: Locale: Locale used to render the form.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Numeric Facebook Page ID that will own the lead form.
- `Questions` (`[]json.RawMessage`) — tag ``json:"questions"``: Questions: Questions shown in the form, in display order.
- `ContextCard` (`json.RawMessage`) — tag ``json:"context_card,omitzero"``: ContextCard: Introductory context card shown before the questions.
- `PrivacyPolicy` (`json.RawMessage`) — tag ``json:"privacy_policy,omitzero"``: PrivacyPolicy: Privacy-policy link displayed by the form.
- `ThankYouPage` (`json.RawMessage`) — tag ``json:"thank_you_page,omitzero"``: ThankYouPage: Page shown after the form is submitted.
- `CustomDisclaimer` (`json.RawMessage`) — tag ``json:"custom_disclaimer,omitzero"``: CustomDisclaimer: Additional disclaimer and consent checkboxes.
- `TrackingParameters` (`json.RawMessage`) — tag ``json:"tracking_parameters,omitzero"``: TrackingParameters: String key-value metadata returned with leads for attribution.
- `FollowUpActionURL` (`string`) — tag ``json:"follow_up_action_url,omitzero"``: FollowUpActionURL: URL used for the form's follow-up action.
- `IsOptimizedForQuality` (`*bool`) — tag ``json:"is_optimized_for_quality,omitzero"``: IsOptimizedForQuality: Whether to add a review step that favors higher-intent leads.
- `ShouldEnforceWorkEmail` (`*bool`) — tag ``json:"should_enforce_work_email,omitzero"``: ShouldEnforceWorkEmail: Whether email questions should require a work email address.
- `BlockDisplayForNonTargetedViewer` (`*bool`) — tag ``json:"block_display_for_non_targeted_viewer,omitzero"``: BlockDisplayForNonTargetedViewer: Whether people outside the ad's target audience are blocked.

#### `type CreatePausedCampaignRequest` (struct)

```go
type CreatePausedCampaignRequest struct {
	// AccountID is the ad account ID (with or without "act_" prefix).
	AccountID string
	// Campaign holds the required campaign configuration (always created PAUSED).
	Campaign PausedCampaignSpec
	// AdSet holds the optional ad set configuration (always created PAUSED).
	AdSet *PausedAdSetSpec
	// Ad holds the optional ad configuration (always created PAUSED; requires AdSet).
	Ad *PausedAdSpec
}
```

CreatePausedCampaignRequest is the input for [Client.CreatePausedCampaign].

**Campos:**

- `AccountID` (`string`): AccountID is the ad account ID (with or without "act_" prefix).
- `Campaign` (`PausedCampaignSpec`): Campaign holds the required campaign configuration (always created PAUSED).
- `AdSet` (`*PausedAdSetSpec`): AdSet holds the optional ad set configuration (always created PAUSED).
- `Ad` (`*PausedAdSpec`): Ad holds the optional ad configuration (always created PAUSED; requires AdSet).

#### `type CreateTestLeadParams` (struct)

```go
type CreateTestLeadParams struct {
	// FieldData: Form answers as field names and one or more string values.
	FieldData []json.RawMessage `json:"field_data,omitzero"`
	// LeadgenFormID: Numeric ID of the target Meta lead-generation form.
	LeadgenFormID string `json:"leadgen_form_id"`
	// CustomDisclaimerResponses: Checked states for custom disclaimer checkboxes on the form.
	CustomDisclaimerResponses []json.RawMessage `json:"custom_disclaimer_responses,omitzero"`
}
```

CreateTestLeadParams holds input parameters for [Client.CreateTestLead] (METAADS_CREATE_TEST_LEAD).

**Campos:**

- `FieldData` (`[]json.RawMessage`) — tag ``json:"field_data,omitzero"``: FieldData: Form answers as field names and one or more string values.
- `LeadgenFormID` (`string`) — tag ``json:"leadgen_form_id"``: LeadgenFormID: Numeric ID of the target Meta lead-generation form.
- `CustomDisclaimerResponses` (`[]json.RawMessage`) — tag ``json:"custom_disclaimer_responses,omitzero"``: CustomDisclaimerResponses: Checked states for custom disclaimer checkboxes on the form.

#### `type CreateUserBusinessesParams` (struct)

```go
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
```

CreateUserBusinessesParams holds input parameters for [Client.CreateUserBusinesses] (METAADS_CREATE_USER_BUSINESSES).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: Display name of the new Meta business portfolio, as text.
- `Email` (`string`) — tag ``json:"email,omitzero"``: Email: Business email address of the business admin.
- `UserID` (`string`) — tag ``json:"user_id"``: UserID: Numeric ID of the user.
- `Vertical` (`string`) — tag ``json:"vertical"``: Vertical: Industry category of the new business; choose one of the listed values.
- `TimezoneID` (`string`) — tag ``json:"timezone_id,omitzero"``: TimezoneID: Meta timezone ID as a numeric string; use https://developers.facebook.com/docs/marketing-api/reference/ad-account/timezone-ids/ rather...
- `PrimaryPage` (`string`) — tag ``json:"primary_page,omitzero"``: PrimaryPage: Numeric ID of the Facebook Page to use as the business's primary Page.
- `SalesRepEmail` (`string`) — tag ``json:"sales_rep_email,omitzero"``: SalesRepEmail: Email address of the sales representative associated with the business setup.
- `SurveyNumAssets` (`*int64`) — tag ``json:"survey_num_assets,omitzero"``: SurveyNumAssets: Number of assets in the business, as an integer, for the setup survey.
- `SurveyNumPeople` (`*int64`) — tag ``json:"survey_num_people,omitzero"``: SurveyNumPeople: Number of people who will work on the business, as an integer, for the setup survey.
- `SurveyBusinessType` (`string`) — tag ``json:"survey_business_type,omitzero"``: SurveyBusinessType: Business category for the setup survey; choose one of the listed values.
- `ChildBusinessExternalID` (`string`) — tag ``json:"child_business_external_id,omitzero"``: ChildBusinessExternalID: Optional external identifier string for the business.

#### `type CreateUserPageParams` (struct)

```go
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
```

CreateUserPageParams holds input parameters for [Client.CreateUserPage] (METAADS_CREATE_USER_PAGE).

**Campos:**

- `Zip` (`string`) — tag ``json:"zip,omitzero"``: Zip: Postal or ZIP code for the Page's address, as text.
- `Name` (`string`) — tag ``json:"name"``: Name: Public display name for the new Facebook Page, as text.
- `About` (`string`) — tag ``json:"about,omitzero"``: About: Short about text for the new Page.
- `Phone` (`string`) — tag ``json:"phone,omitzero"``: Phone: Contact telephone number for the Page, as text.
- `Address` (`string`) — tag ``json:"address,omitzero"``: Address: Street address for the business represented by the Page, as text.
- `CityID` (`string`) — tag ``json:"city_id,omitzero"``: CityID: ID of an existing Meta city object for the Page's address.
- `Picture` (`string`) — tag ``json:"picture,omitzero"``: Picture: Optional Page picture string.
- `UserID` (`string`) — tag ``json:"user_id"``: UserID: Numeric ID of the user.
- `Website` (`string`) — tag ``json:"website,omitzero"``: Website: Website URL for the business represented by the Page.
- `Category` (`*int64`) — tag ``json:"category,omitzero"``: Category: Numeric Page category identifier.
- `Location` (`json.RawMessage`) — tag ``json:"location,omitzero"``: Location: Page location as an object.
- `Coordinates` (`[]json.RawMessage`) — tag ``json:"coordinates,omitzero"``: Coordinates: Geographic coordinates as a numeric array.
- `CoverPhoto` (`json.RawMessage`) — tag ``json:"cover_photo,omitzero"``: CoverPhoto: Cover photo settings as an object.
- `Description` (`string`) — tag ``json:"description,omitzero"``: Description: Description text for the new Page.
- `CategoryEnum` (`string`) — tag ``json:"category_enum,omitzero"``: CategoryEnum: Page category from the Pages Categories API.
- `CategoryList` (`[]string`) — tag ``json:"category_list,omitzero"``: CategoryList: Array of existing Page category IDs as strings.
- `IgnoreCoordinateWarnings` (`*bool`) — tag ``json:"ignore_coordinate_warnings,omitzero"``: IgnoreCoordinateWarnings: Whether to ignore warnings about the supplied Page coordinates.

#### `type DeleteAdAccountCampaignsParams` (struct)

```go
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
```

DeleteAdAccountCampaignsParams holds input parameters for [Client.DeleteAdAccountCampaigns] (METAADS_DELETE_AD_ACCOUNT_CAMPAIGNS).

**Campos:**

- `BeforeDate` (`string`) — tag ``json:"before_date,omitzero"``: BeforeDate: Set a before date to delete campaigns before this date.
- `ObjectCount` (`*int64`) — tag ``json:"object_count,omitzero"``: ObjectCount: Optional number of campaigns to delete in this request; omit to use Meta's default batch size.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.
- `DeleteOffset` (`*int64`) — tag ``json:"delete_offset,omitzero"``: DeleteOffset: Optional nonnegative deletion offset; Meta does not document its selection semantics; usually omit.
- `DeleteStrategy` (`string`) — tag ``json:"delete_strategy"``: DeleteStrategy: How to select campaigns for bulk deletion: DELETE_ANY, DELETE_OLDEST or DELETE_ARCHIVED_BEFORE.

#### `type DeleteAdAccountVideosParams` (struct)

```go
type DeleteAdAccountVideosParams struct {
	// VideoID: Ad account library video ID.
	VideoID string `json:"video_id"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
}
```

DeleteAdAccountVideosParams holds input parameters for [Client.DeleteAdAccountVideos] (METAADS_DELETE_AD_ACCOUNT_VIDEOS).

**Campos:**

- `VideoID` (`string`) — tag ``json:"video_id"``: VideoID: Ad account library video ID.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.

#### `type DeleteAdImageParams` (struct)

```go
type DeleteAdImageParams struct {
	// ImageHash: Hash of the image asset to delete from the ad account.
	ImageHash string `json:"image_hash"`
	// AdAccountID: Numeric ad account ID, with or without the act_ prefix.
	AdAccountID string `json:"ad_account_id"`
}
```

DeleteAdImageParams holds input parameters for [Client.DeleteAdImage] (METAADS_DELETE_AD_IMAGE).

**Campos:**

- `ImageHash` (`string`) — tag ``json:"image_hash"``: ImageHash: Hash of the image asset to delete from the ad account.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ad account ID, with or without the act_ prefix.

#### `type DeleteAdObjectParams` (struct)

```go
type DeleteAdObjectParams struct {
	// ObjectID: ID of the Ad Set, Ad, or Ad Creative to delete.
	ObjectID string `json:"object_id"`
	// ObjectType: Type of ad object identified by object_id.
	ObjectType string `json:"object_type"`
}
```

DeleteAdObjectParams holds input parameters for [Client.DeleteAdObject] (METAADS_DELETE_AD_OBJECT).

**Campos:**

- `ObjectID` (`string`) — tag ``json:"object_id"``: ObjectID: ID of the Ad Set, Ad, or Ad Creative to delete.
- `ObjectType` (`string`) — tag ``json:"object_type"``: ObjectType: Type of ad object identified by object_id.

#### `type DeleteAdVideoParams` (struct)

```go
type DeleteAdVideoParams struct {
	// AdVideoID: Numeric ID of the ad video.
	AdVideoID string `json:"ad_video_id"`
}
```

DeleteAdVideoParams holds input parameters for [Client.DeleteAdVideo] (METAADS_DELETE_AD_VIDEO).

**Campos:**

- `AdVideoID` (`string`) — tag ``json:"ad_video_id"``: AdVideoID: Numeric ID of the ad video.

#### `type DeleteBusinessUserParams` (struct)

```go
type DeleteBusinessUserParams struct {
	// BusinessUserID: Numeric ID of the business user.
	BusinessUserID string `json:"business_user_id"`
}
```

DeleteBusinessUserParams holds input parameters for [Client.DeleteBusinessUser] (METAADS_DELETE_BUSINESS_USER).

**Campos:**

- `BusinessUserID` (`string`) — tag ``json:"business_user_id"``: BusinessUserID: Numeric ID of the business user.

#### `type DeleteCampaignParams` (struct)

```go
type DeleteCampaignParams struct {
	// CampaignID: ID of the campaign to delete.
	CampaignID string `json:"campaign_id"`
}
```

DeleteCampaignParams holds input parameters for [Client.DeleteCampaign] (METAADS_DELETE_CAMPAIGN).

**Campos:**

- `CampaignID` (`string`) — tag ``json:"campaign_id"``: CampaignID: ID of the campaign to delete.

#### `type DeleteChildBusinessParams` (struct)

```go
type DeleteChildBusinessParams struct {
	// ClientID: Numeric ID of the child business to delete.
	ClientID string `json:"client_id"`
	// BusinessID: Numeric ID of the parent business that owns the child business.
	BusinessID string `json:"business_id"`
	// ConfirmDeletion: Set true only after the owner explicitly approves deleting this business.
	ConfirmDeletion bool `json:"confirm_deletion"`
}
```

DeleteChildBusinessParams holds input parameters for [Client.DeleteChildBusiness] (METAADS_DELETE_CHILD_BUSINESS).

**Campos:**

- `ClientID` (`string`) — tag ``json:"client_id"``: ClientID: Numeric ID of the child business to delete.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Numeric ID of the parent business that owns the child business.
- `ConfirmDeletion` (`bool`) — tag ``json:"confirm_deletion"``: ConfirmDeletion: Set true only after the owner explicitly approves deleting this business.

#### `type DeleteCustomAudienceParams` (struct)

```go
type DeleteCustomAudienceParams struct {
	// CustomAudienceID: Numeric ID of the existing custom audience to delete.
	CustomAudienceID string `json:"custom_audience_id"`
}
```

DeleteCustomAudienceParams holds input parameters for [Client.DeleteCustomAudience] (METAADS_DELETE_CUSTOM_AUDIENCE).

**Campos:**

- `CustomAudienceID` (`string`) — tag ``json:"custom_audience_id"``: CustomAudienceID: Numeric ID of the existing custom audience to delete.

#### `type DeleteCustomConversionParams` (struct)

```go
type DeleteCustomConversionParams struct {
	// CustomConversionID: Numeric ID of the custom conversion.
	CustomConversionID string `json:"custom_conversion_id"`
}
```

DeleteCustomConversionParams holds input parameters for [Client.DeleteCustomConversion] (METAADS_DELETE_CUSTOM_CONVERSION).

**Campos:**

- `CustomConversionID` (`string`) — tag ``json:"custom_conversion_id"``: CustomConversionID: Numeric ID of the custom conversion.

#### `type DeleteLeadParams` (struct)

```go
type DeleteLeadParams struct {
	// LeadID: Numeric ID of the lead.
	LeadID string `json:"lead_id"`
	// PageID: Numeric ID of the Page owning the test lead's form.
	PageID string `json:"page_id"`
}
```

DeleteLeadParams holds input parameters for [Client.DeleteLead] (METAADS_DELETE_LEAD).

**Campos:**

- `LeadID` (`string`) — tag ``json:"lead_id"``: LeadID: Numeric ID of the lead.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Numeric ID of the Page owning the test lead's form.

#### `type DeleteManagedPartnerBusinessParams` (struct)

```go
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
```

DeleteManagedPartnerBusinessParams holds input parameters for [Client.DeleteManagedPartnerBusiness] (METAADS_DELETE_MANAGED_PARTNER_BUSINESS).

**Campos:**

- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Numeric ID of the business.
- `ConfirmDeletion` (`bool`) — tag ``json:"confirm_deletion"``: ConfirmDeletion: Set true only after the owner explicitly approves deleting this business.
- `ChildBusinessID` (`string`) — tag ``json:"child_business_id,omitzero"``: ChildBusinessID: The ID of the managed partner business.
- `ChildBusinessExternalID` (`string`) — tag ``json:"child_business_external_id,omitzero"``: ChildBusinessExternalID: The identifier assigned to the managed partner by the aggregator business.

#### `type DeleteObjectRequest` (struct)

```go
type DeleteObjectRequest struct {
	// ObjectType must be "CAMPAIGN", "AD_SET", "AD", "AD_CREATIVE", or
	// "CUSTOM_AUDIENCE".
	ObjectType string
	// ObjectID is the numeric Meta object ID to delete.
	ObjectID string
	// ConfirmDelete must be explicitly set to true.
	ConfirmDelete bool
}
```

DeleteObjectRequest is the input for [Client.DeleteObject].

**Campos:**

- `ObjectType` (`string`): ObjectType must be "CAMPAIGN", "AD_SET", "AD", "AD_CREATIVE", or
- `ObjectID` (`string`): ObjectID is the numeric Meta object ID to delete.
- `ConfirmDelete` (`bool`): ConfirmDelete must be explicitly set to true.

#### `type DeleteObjectResult` (struct)

```go
type DeleteObjectResult struct {
	// ObjectType is the deleted Meta object type.
	ObjectType string
	// ObjectID is the deleted Meta object ID.
	ObjectID string
	// Deleted reports whether the deletion call succeeded.
	Deleted bool
	// LogID is the Composio execution log ID.
	LogID string
	// Raw is the raw JSON response payload.
	Raw json.RawMessage
}
```

DeleteObjectResult is returned by [Client.DeleteObject].

**Campos:**

- `ObjectType` (`string`): ObjectType is the deleted Meta object type.
- `ObjectID` (`string`): ObjectID is the deleted Meta object ID.
- `Deleted` (`bool`): Deleted reports whether the deletion call succeeded.
- `LogID` (`string`): LogID is the Composio execution log ID.
- `Raw` (`json.RawMessage`): Raw is the raw JSON response payload.

#### `type EstimateAdAccountMessageDeliveryParams` (struct)

```go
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
```

EstimateAdAccountMessageDeliveryParams holds input parameters for [Client.EstimateAdAccountMessageDelivery] (METAADS_ESTIMATE_AD_ACCOUNT_MESSAGE_DELIVERY).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `BidAmount` (`*int64`) — tag ``json:"bid_amount,omitzero"``: BidAmount: bid amount of campaign set up.
- `PacingType` (`string`) — tag ``json:"pacing_type,omitzero"``: PacingType: pacing type of the marketing message campaign.
- `DailyBudget` (`*int64`) — tag ``json:"daily_budget,omitzero"``: DailyBudget: Daily campaign budget for the estimate, in the smallest unit of the account currency (cents for USD).
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.
- `TargetingSpec` (`json.RawMessage`) — tag ``json:"targeting_spec"``: TargetingSpec: targeting setup of the campaign.
- `LifetimeBudget` (`*int64`) — tag ``json:"lifetime_budget,omitzero"``: LifetimeBudget: campaign's budget to spend in lifetime.
- `PromotedObject` (`json.RawMessage`) — tag ``json:"promoted_object"``: PromotedObject: Provider promoted-object configuration for the messaging estimate.
- `LifetimeInDays` (`*int64`) — tag ``json:"lifetime_in_days,omitzero"``: LifetimeInDays: campaign's life time duration in days.
- `OptimizationGoal` (`string`) — tag ``json:"optimization_goal,omitzero"``: OptimizationGoal: the optimization goal of the marketing message campaign.
- `IsDirectSendCampaign` (`*bool`) — tag ``json:"is_direct_send_campaign,omitzero"``: IsDirectSendCampaign: Optional direct-send campaign flag.

#### `type EstimateAdDeliveryParams` (struct)

```go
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
```

EstimateAdDeliveryParams holds input parameters for [Client.EstimateAdDelivery] (METAADS_ESTIMATE_AD_DELIVERY).

**Campos:**

- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ad account ID, with or without the act_ prefix.
- `TargetingSpec` (`json.RawMessage`) — tag ``json:"targeting_spec"``: TargetingSpec: Provider-native Meta targeting specification.
- `PromotedObject` (`json.RawMessage`) — tag ``json:"promoted_object,omitzero"``: PromotedObject: Optional provider-native promoted object required by some optimization goals.
- `OptimizationGoal` (`string`) — tag ``json:"optimization_goal"``: OptimizationGoal: Meta optimization goal used to calculate delivery.

#### `type EstimateAdSetDeliveryParams` (struct)

```go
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
```

EstimateAdSetDeliveryParams holds input parameters for [Client.EstimateAdSetDelivery] (METAADS_ESTIMATE_AD_SET_DELIVERY).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `AdSetID` (`string`) — tag ``json:"ad_set_id"``: AdSetID: Numeric ID of the ad set.
- `TargetingSpec` (`json.RawMessage`) — tag ``json:"targeting_spec,omitzero"``: TargetingSpec: The targeting specification for delivery estimate.
- `PromotedObject` (`json.RawMessage`) — tag ``json:"promoted_object,omitzero"``: PromotedObject: Provider promoted-object configuration for the ad-set estimate, in the same format used to create an ad set.
- `OptimizationGoal` (`string`) — tag ``json:"optimization_goal,omitzero"``: OptimizationGoal: The optimization goal that you want the estimate for.

#### `type EstimateAdSetMessageDeliveryParams` (struct)

```go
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
```

EstimateAdSetMessageDeliveryParams holds input parameters for [Client.EstimateAdSetMessageDelivery] (METAADS_ESTIMATE_AD_SET_MESSAGE_DELIVERY).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `AdSetID` (`string`) — tag ``json:"ad_set_id"``: AdSetID: Numeric ID of the ad set.
- `BidAmount` (`*int64`) — tag ``json:"bid_amount,omitzero"``: BidAmount: The bid amount of this campaign.
- `PacingType` (`string`) — tag ``json:"pacing_type,omitzero"``: PacingType: The pacing type of this campaign.
- `DailyBudget` (`*int64`) — tag ``json:"daily_budget,omitzero"``: DailyBudget: Daily budget override for the estimate, in the smallest unit of the ad account currency (cents for USD); does not change the live budget.
- `TargetingSpec` (`json.RawMessage`) — tag ``json:"targeting_spec,omitzero"``: TargetingSpec: The targeting setup of this campaign.
- `LifetimeBudget` (`*int64`) — tag ``json:"lifetime_budget,omitzero"``: LifetimeBudget: The lifetime budget of this campaign.
- `PromotedObject` (`json.RawMessage`) — tag ``json:"promoted_object,omitzero"``: PromotedObject: Provider promoted-object configuration for the messaging estimate.
- `LifetimeInDays` (`*int64`) — tag ``json:"lifetime_in_days,omitzero"``: LifetimeInDays: The campaign lifetime duration in days.
- `OptimizationGoal` (`string`) — tag ``json:"optimization_goal,omitzero"``: OptimizationGoal: The optimization goal of this campaign.
- `IsDirectSendCampaign` (`*bool`) — tag ``json:"is_direct_send_campaign,omitzero"``: IsDirectSendCampaign: Optional flag indicating a direct-send messaging campaign; Meta does not document further eligibility rules for this estimate; usually omit.

#### `type EstimateTargetingReachParams` (struct)

```go
type EstimateTargetingReachParams struct {
	// AdAccountID: Numeric ad account ID, with or without the act_ prefix.
	AdAccountID string `json:"ad_account_id"`
	// TargetingSpec: Structured Meta targeting specification used to estimate audience reach.
	TargetingSpec json.RawMessage `json:"targeting_spec"`
	// ObjectStoreURL: App-store URL for reach estimates for a mobile app campaign.
	ObjectStoreURL string `json:"object_store_url,omitzero"`
}
```

EstimateTargetingReachParams holds input parameters for [Client.EstimateTargetingReach] (METAADS_ESTIMATE_TARGETING_REACH).

**Campos:**

- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ad account ID, with or without the act_ prefix.
- `TargetingSpec` (`json.RawMessage`) — tag ``json:"targeting_spec"``: TargetingSpec: Structured Meta targeting specification used to estimate audience reach.
- `ObjectStoreURL` (`string`) — tag ``json:"object_store_url,omitzero"``: ObjectStoreURL: App-store URL for reach estimates for a mobile app campaign.

#### `type FetchLeadsRequest` (struct)

```go
type FetchLeadsRequest struct {
	// SourceObjectID is the Ad ID or Leadgen Form ID (required).
	SourceObjectID string
	// Fields overrides the comma-separated lead fields requested.
	Fields string
	// PageSize limits leads per page (optional, > 0 if set).
	PageSize int64
	// MaxPages limits pages fetched (defaults to 50, > 0 if set).
	MaxPages int
	// MaxLeads stops after collecting at most MaxLeads leads (optional, > 0 if set).
	MaxLeads int
}
```

FetchLeadsRequest is the input for [Client.FetchLeads].

**Campos:**

- `SourceObjectID` (`string`): SourceObjectID is the Ad ID or Leadgen Form ID (required).
- `Fields` (`string`): Fields overrides the comma-separated lead fields requested.
- `PageSize` (`int64`): PageSize limits leads per page (optional, > 0 if set).
- `MaxPages` (`int`): MaxPages limits pages fetched (defaults to 50, > 0 if set).
- `MaxLeads` (`int`): MaxLeads stops after collecting at most MaxLeads leads (optional, > 0 if set).

#### `type FindAdAccountDeprecatedTargetingAdSetsParams` (struct)

```go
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
```

FindAdAccountDeprecatedTargetingAdSetsParams holds input parameters for [Client.FindAdAccountDeprecatedTargetingAdSets] (METAADS_FIND_AD_ACCOUNT_DEPRECATED_TARGETING_AD_SETS).

**Campos:**

- `Type` (`string`) — tag ``json:"type,omitzero"``: Type: Default value: deprecating.
- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.

#### `type FindAdAccountMatchedSearchApplicationsParams` (struct)

```go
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
```

FindAdAccountMatchedSearchApplicationsParams holds input parameters for [Client.FindAdAccountMatchedSearchApplications] (METAADS_FIND_AD_ACCOUNT_MATCHED_SEARCH_APPLICATIONS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `AppStore` (`string`) — tag ``json:"app_store"``: AppStore: Store to search for applications; use a supported store name such as GOOGLE_PLAY or ITUNES.
- `QueryTerm` (`string`) — tag ``json:"query_term"``: QueryTerm: Text search query for matching applications, such as an app name.
- `BusinessID` (`string`) — tag ``json:"business_id,omitzero"``: BusinessID: Numeric ID of an existing business used to scope the application search.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.
- `StoresToFilter` (`[]string`) — tag ``json:"stores_to_filter,omitzero"``: StoresToFilter: Array of supported app-store names to filter matching applications.
- `AppStoreCountry` (`string`) — tag ``json:"app_store_country,omitzero"``: AppStoreCountry: Optional app-store country string.
- `AllowIncompleteApp` (`*bool`) — tag ``json:"allow_incomplete_app,omitzero"``: AllowIncompleteApp: Whether to allow incomplete app records in search results.
- `IsSkadnetworkSearch` (`*bool`) — tag ``json:"is_skadnetwork_search,omitzero"``: IsSkadnetworkSearch: Whether to search in the SKAdNetwork context.
- `OnlyAppsWithPermission` (`*bool`) — tag ``json:"only_apps_with_permission,omitzero"``: OnlyAppsWithPermission: Whether to restrict results to apps with permission.

#### `type FindAdObjectsByLabelsParams` (struct)

```go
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
```

FindAdObjectsByLabelsParams holds input parameters for [Client.FindAdObjectsByLabels] (METAADS_FIND_AD_OBJECTS_BY_LABELS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return as a list or CSV; omitted leaves Meta's default projection unchanged.
- `Operator` (`string`) — tag ``json:"operator,omitzero"``: Operator: Match ALL or ANY of the supplied labels; omit to use Meta's default.
- `ObjectType` (`string`) — tag ``json:"object_type"``: ObjectType: Type of labeled objects to find within the ad account; selects the Graph edge locally.
- `AdLabelIDs` (`[]string`) — tag ``json:"ad_label_ids"``: AdLabelIDs: Ad label IDs to match.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.

#### `type GenerateAdPreviewsParams` (struct)

```go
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
```

GenerateAdPreviewsParams holds input parameters for [Client.GenerateAdPreviews] (METAADS_GENERATE_AD_PREVIEWS).

**Campos:**

- `Post` (`json.RawMessage`) — tag ``json:"post,omitzero"``: Post: Provider-native Page post specification used when creative contains only a Page ID as object_id; unsupported with RIGHT_COLUMN_STANDARD.
- `Width` (`*int64`) — tag ``json:"width,omitzero"``: Width: Optional preview viewport width in pixels.
- `Height` (`*int64`) — tag ``json:"height,omitzero"``: Height: Optional preview viewport height in pixels.
- `Locale` (`string`) — tag ``json:"locale,omitzero"``: Locale: Optional locale used to render localized preview content.
- `Creative` (`json.RawMessage`) — tag ``json:"creative"``: Creative: Provider-native Meta AdCreative specification.
- `EndDate` (`string`) — tag ``json:"end_date,omitzero"``: EndDate: End date-time used by trip-related fields in the creative.
- `AdFormat` (`string`) — tag ``json:"ad_format"``: AdFormat: Placement format in which Meta renders the ad preview.
- `StartDate` (`string`) — tag ``json:"start_date,omitzero"``: StartDate: Start date-time used by trip-related fields in the creative.
- `RenderType` (`string`) — tag ``json:"render_type,omitzero"``: RenderType: Optional Meta SDK render mode; currently only FALLBACK is supported.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ad account ID, with or without the act_ prefix.
- `PlacePageID` (`string`) — tag ``json:"place_page_id,omitzero"``: PlacePageID: Place Page ID used to render a dynamic local ad preview.
- `CreativeFeature` (`string`) — tag ``json:"creative_feature,omitzero"``: CreativeFeature: Optional Meta creative feature to apply while rendering the preview.
- `ProductItemIDs` (`[]string`) — tag ``json:"product_item_ids,omitzero"``: ProductItemIDs: Product Item IDs used to render a dynamic ad preview.
- `DynamicAssetLabel` (`string`) — tag ``json:"dynamic_asset_label,omitzero"``: DynamicAssetLabel: Asset label selecting a specific dynamic asset customization variation.
- `DynamicCreativeSpec` (`json.RawMessage`) — tag ``json:"dynamic_creative_spec,omitzero"``: DynamicCreativeSpec: Provider-native dynamic creative specification for a dynamic ad.
- `DynamicCustomization` (`json.RawMessage`) — tag ``json:"dynamic_customization,omitzero"``: DynamicCustomization: Provider-native multilingual customization for a dynamic ad.

#### `type GetAdAccountAdSavedKeywordsParams` (struct)

```go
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
```

GetAdAccountAdSavedKeywordsParams holds input parameters for [Client.GetAdAccountAdSavedKeywords] (METAADS_GET_AD_ACCOUNT_AD_SAVED_KEYWORDS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph field projection.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.

#### `type GetAdAccountAdsVolumeParams` (struct)

```go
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
```

GetAdAccountAdsVolumeParams holds input parameters for [Client.GetAdAccountAdsVolume] (METAADS_GET_AD_ACCOUNT_ADS_VOLUME).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `PageID` (`string`) — tag ``json:"page_id,omitzero"``: PageID: Optional existing Facebook Page identifier to scope advertising-volume information.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.
- `RecommendationType` (`string`) — tag ``json:"recommendation_type,omitzero"``: RecommendationType: Optional recommendation category for the volume query; select an allowed enum value.
- `ShowBreakdownByActor` (`*bool`) — tag ``json:"show_breakdown_by_actor,omitzero"``: ShowBreakdownByActor: Optional flag requesting volume broken down by advertising actor; Meta does not document the actor grouping here; usually omit.

#### `type GetAdAccountAffectedAdSetsParams` (struct)

```go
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
```

GetAdAccountAffectedAdSetsParams holds input parameters for [Client.GetAdAccountAffectedAdSets] (METAADS_GET_AD_ACCOUNT_AFFECTEDADSETS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.

#### `type GetAdAccountAsyncRequestsParams` (struct)

```go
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
```

GetAdAccountAsyncRequestsParams holds input parameters for [Client.GetAdAccountAsyncRequests] (METAADS_GET_AD_ACCOUNT_ASYNC_REQUESTS).

**Campos:**

- `Type` (`string`) — tag ``json:"type,omitzero"``: Type: Return requests of this type: ASYNC_ADGROUP_CREATION, BATCH_API or DRAFTS.
- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `Status` (`string`) — tag ``json:"status,omitzero"``: Status: Return requests in this processing state: ERROR, EXECUTING, FINISHED or INITIALIZED.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.

#### `type GetAdAccountAudienceFunnelParams` (struct)

```go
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
```

GetAdAccountAudienceFunnelParams holds input parameters for [Client.GetAdAccountAudienceFunnel] (METAADS_GET_AD_ACCOUNT_AUDIENCE_FUNNEL).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.

#### `type GetAdAccountControlsParams` (struct)

```go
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
```

GetAdAccountControlsParams holds input parameters for [Client.GetAdAccountControls] (METAADS_GET_AD_ACCOUNT_ACCOUNT_CONTROLS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.

#### `type GetAdAccountCustomAudienceTermsParams` (struct)

```go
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
```

GetAdAccountCustomAudienceTermsParams holds input parameters for [Client.GetAdAccountCustomAudienceTerms] (METAADS_GET_AD_ACCOUNT_CUSTOM_AUDIENCE_TERMS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.

#### `type GetAdAccountDSARecommendationsParams` (struct)

```go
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
```

GetAdAccountDSARecommendationsParams holds input parameters for [Client.GetAdAccountDSARecommendations] (METAADS_GET_AD_ACCOUNT_DSA_RECOMMENDATIONS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.

#### `type GetAdAccountIOSFourteenCampaignLimitsParams` (struct)

```go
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
```

GetAdAccountIOSFourteenCampaignLimitsParams holds input parameters for [Client.GetAdAccountIOSFourteenCampaignLimits] (METAADS_GET_AD_ACCOUNT_IOS_FOURTEEN_CAMPAIGN_LIMITS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `AppID` (`string`) — tag ``json:"app_id"``: AppID: Numeric Meta App ID of the application whose iOS campaign limits to retrieve; not its app-store listing ID.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return, as a list or comma-separated string; omitted leaves Meta's default projection unchanged.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.

#### `type GetAdAccountInstagramAccountsWithIABPParams` (struct)

```go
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
```

GetAdAccountInstagramAccountsWithIABPParams holds input parameters for [Client.GetAdAccountInstagramAccountsWithIABP] (METAADS_GET_AD_ACCOUNT_INSTAGRAM_ACCOUNTS_WITH_IABP).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `BusinessID` (`string`) — tag ``json:"business_id,omitzero"``: BusinessID: Optional existing business identifier for the connected Instagram account query; Meta does not document further filtering rules here;...
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.

#### `type GetAdAccountMCMEConversionsParams` (struct)

```go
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
```

GetAdAccountMCMEConversionsParams holds input parameters for [Client.GetAdAccountMCMEConversions] (METAADS_GET_AD_ACCOUNT_MCME_CONVERSIONS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.

#### `type GetAdAccountMaxBidParams` (struct)

```go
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
```

GetAdAccountMaxBidParams holds input parameters for [Client.GetAdAccountMaxBid] (METAADS_GET_AD_ACCOUNT_MAX_BID).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.

#### `type GetAdAccountMinimumBudgetsParams` (struct)

```go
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
```

GetAdAccountMinimumBudgetsParams holds input parameters for [Client.GetAdAccountMinimumBudgets] (METAADS_GET_AD_ACCOUNT_MINIMUM_BUDGETS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `BidAmount` (`*int64`) — tag ``json:"bid_amount,omitzero"``: BidAmount: Provide this value if you want to get values for manual bid.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.

#### `type GetAdAccountReachFrequencyPredictionsParams` (struct)

```go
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
```

GetAdAccountReachFrequencyPredictionsParams holds input parameters for [Client.GetAdAccountReachFrequencyPredictions] (METAADS_GET_AD_ACCOUNT_REACH_FREQUENCY_PREDICTIONS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.

#### `type GetAdAccountRuleHistoryParams` (struct)

```go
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
```

GetAdAccountRuleHistoryParams holds input parameters for [Client.GetAdAccountRuleHistory] (METAADS_GET_AD_ACCOUNT_RULE_HISTORY).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Action` (`string`) — tag ``json:"action,omitzero"``: Action: Filter history by the recorded rule action, using an allowed enum value, such as PAUSED or CHANGED_BUDGET.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `ObjectID` (`string`) — tag ``json:"object_id,omitzero"``: ObjectID: Optional identifier of an existing ad, ad set or campaign whose rule history to retrieve.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.
- `EvaluationType` (`string`) — tag ``json:"evaluation_type,omitzero"``: EvaluationType: Filter rule evaluations by how they ran: SCHEDULE for scheduled evaluation or TRIGGER for event-triggered evaluation.
- `HideNoChanges` (`*bool`) — tag ``json:"hide_no_changes,omitzero"``: HideNoChanges: If true, exclude history entries in which rule execution made no changes.

#### `type GetAdAccountTargetingSentencesParams` (struct)

```go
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
```

GetAdAccountTargetingSentencesParams holds input parameters for [Client.GetAdAccountTargetingSentences] (METAADS_GET_AD_ACCOUNT_TARGETING_SENTENCES).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `DiscardAges` (`*bool`) — tag ``json:"discard_ages,omitzero"``: DiscardAges: Optional age-discard flag for targeting sentences; usually omit.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.
- `TargetingSpec` (`json.RawMessage`) — tag ``json:"targeting_spec"``: TargetingSpec: Meta targeting spec object, for example {"geo_locations":{"countries":["US"]},"age_min":18}.
- `DiscardPlacements` (`*bool`) — tag ``json:"discard_placements,omitzero"``: DiscardPlacements: Optional placement-discard flag for targeting sentences; usually omit.
- `HideTargetingSpecFromReturn` (`*bool`) — tag ``json:"hide_targeting_spec_from_return,omitzero"``: HideTargetingSpecFromReturn: Optional flag for hiding the targeting specification from the response; usually omit.

#### `type GetAdAccountTrackingParams` (struct)

```go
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
```

GetAdAccountTrackingParams holds input parameters for [Client.GetAdAccountTracking] (METAADS_GET_AD_ACCOUNT_TRACKING).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.

#### `type GetAdAccountValueRuleSetParams` (struct)

```go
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
```

GetAdAccountValueRuleSetParams holds input parameters for [Client.GetAdAccountValueRuleSet] (METAADS_GET_AD_ACCOUNT_VALUE_RULE_SET).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `Status` (`string`) — tag ``json:"status,omitzero"``: Status: Filter value-rule sets by lifecycle state: ACTIVE, DELETED or DRAFT.
- `ProductType` (`string`) — tag ``json:"product_type,omitzero"``: ProductType: Filter value-rule sets by their advertising use: AUDIENCE, LEADGEN_ADS or OMNI_CHANNEL.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.

#### `type GetAdAccountsParams` (struct)

```go
type GetAdAccountsParams struct {
	// Limit: Maximum number of ad accounts to return (default 25).
	Limit *int64 `json:"limit,omitzero"`
	// Fields: Comma-separated list of fields to retrieve.
	Fields string `json:"fields,omitzero"`
}
```

GetAdAccountsParams holds input parameters for [Client.GetAdAccounts] (METAADS_GET_AD_ACCOUNTS).

**Campos:**

- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of ad accounts to return (default 25).
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated list of fields to retrieve.

#### `type GetAdCreativeParams` (struct)

```go
type GetAdCreativeParams struct {
	// Fields: List of fields to include in the response.
	Fields string `json:"fields,omitzero"`
	// CreativeID: The ID of the ad creative to retrieve.
	CreativeID string `json:"creative_id"`
}
```

GetAdCreativeParams holds input parameters for [Client.GetAdCreative] (METAADS_GET_AD_CREATIVE).

**Campos:**

- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: List of fields to include in the response.
- `CreativeID` (`string`) — tag ``json:"creative_id"``: CreativeID: The ID of the ad creative to retrieve.

#### `type GetAdObjectTargetingSentencesParams` (struct)

```go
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
```

GetAdObjectTargetingSentencesParams holds input parameters for [Client.GetAdObjectTargetingSentences] (METAADS_GET_AD_OBJECT_TARGETING_SENTENCES).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `ObjectID` (`string`) — tag ``json:"object_id"``: ObjectID: Numeric ID of an existing ad or ad set, not an ad account.

#### `type GetAdPreviewParams` (struct)

```go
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
```

GetAdPreviewParams holds input parameters for [Client.GetAdPreview] (METAADS_GET_AD_PREVIEW).

**Campos:**

- `Post` (`json.RawMessage`) — tag ``json:"post,omitzero"``: Post: JSON object describing the post to render.
- `Width` (`*int64`) — tag ``json:"width,omitzero"``: Width: Preview width in pixels, when a custom size is needed.
- `Height` (`*int64`) — tag ``json:"height,omitzero"``: Height: Preview height in pixels, when a custom size is needed.
- `Locale` (`string`) — tag ``json:"locale,omitzero"``: Locale: Locale in which to render the preview, such as en_US.
- `EndDate` (`string`) — tag ``json:"end_date,omitzero"``: EndDate: Preview end date as a Meta-compatible datetime string.
- `AdFormat` (`string`) — tag ``json:"ad_format"``: AdFormat: Meta ad placement format to render.
- `ObjectID` (`string`) — tag ``json:"object_id"``: ObjectID: Numeric ID of the existing Meta Ad or Ad Creative to preview.
- `StartDate` (`string`) — tag ``json:"start_date,omitzero"``: StartDate: Preview start date as a Meta-compatible datetime string.
- `RenderType` (`string`) — tag ``json:"render_type,omitzero"``: RenderType: Meta preview rendering mode.
- `PlacePageID` (`*int64`) — tag ``json:"place_page_id,omitzero"``: PlacePageID: Numeric ID of the Place Page to use in the preview.
- `CreativeFeature` (`string`) — tag ``json:"creative_feature,omitzero"``: CreativeFeature: Meta creative feature to apply while rendering the preview.
- `ProductItemIDs` (`[]string`) — tag ``json:"product_item_ids,omitzero"``: ProductItemIDs: Product item IDs to include in the preview.
- `DynamicAssetLabel` (`string`) — tag ``json:"dynamic_asset_label,omitzero"``: DynamicAssetLabel: Dynamic asset label to select for the preview.
- `DynamicCreativeSpec` (`json.RawMessage`) — tag ``json:"dynamic_creative_spec,omitzero"``: DynamicCreativeSpec: JSON object describing the dynamic creative configuration.
- `DynamicCustomization` (`json.RawMessage`) — tag ``json:"dynamic_customization,omitzero"``: DynamicCustomization: JSON object describing dynamic preview customization.

#### `type GetAdSetAsyncAdRequestsParams` (struct)

```go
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
```

GetAdSetAsyncAdRequestsParams holds input parameters for [Client.GetAdSetAsyncAdRequests] (METAADS_GET_AD_SET_ASYNC_AD_REQUESTS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `Statuses` (`[]json.RawMessage`) — tag ``json:"statuses,omitzero"``: Statuses: Only return requests with these statuses, supplied as an array of supported status values.
- `AdSetID` (`string`) — tag ``json:"ad_set_id"``: AdSetID: Numeric ID of the ad set.

#### `type GetAdStudyParams` (struct)

```go
type GetAdStudyParams struct {
	// Fields: Ad-study fields to return.
	Fields string `json:"fields,omitzero"`
	// StudyID: Numeric Meta ad-study ID.
	StudyID string `json:"study_id"`
}
```

GetAdStudyParams holds input parameters for [Client.GetAdStudy] (METAADS_GET_AD_STUDY).

**Campos:**

- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Ad-study fields to return.
- `StudyID` (`string`) — tag ``json:"study_id"``: StudyID: Numeric Meta ad-study ID.

#### `type GetAdVideoBoostAdsListParams` (struct)

```go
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
```

GetAdVideoBoostAdsListParams holds input parameters for [Client.GetAdVideoBoostAdsList] (METAADS_GET_AD_VIDEO_BOOST_ADS_LIST).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `AdVideoID` (`string`) — tag ``json:"ad_video_id"``: AdVideoID: Numeric ID of the ad video.

#### `type GetAdVideoCaptionsParams` (struct)

```go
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
```

GetAdVideoCaptionsParams holds input parameters for [Client.GetAdVideoCaptions] (METAADS_GET_AD_VIDEO_CAPTIONS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `AdVideoID` (`string`) — tag ``json:"ad_video_id"``: AdVideoID: Numeric ID of the ad video.

#### `type GetAdVideoCrosspostSharedPagesParams` (struct)

```go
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
```

GetAdVideoCrosspostSharedPagesParams holds input parameters for [Client.GetAdVideoCrosspostSharedPages] (METAADS_GET_AD_VIDEO_CROSSPOST_SHARED_PAGES).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `AdVideoID` (`string`) — tag ``json:"ad_video_id"``: AdVideoID: Numeric ID of the ad video.

#### `type GetAdVideoInsightsParams` (struct)

```go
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
```

GetAdVideoInsightsParams holds input parameters for [Client.GetAdVideoInsights] (METAADS_GET_AD_VIDEO_INSIGHTS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Since` (`string`) — tag ``json:"since,omitzero"``: Since: Lower bound of the insight time range, as a Unix timestamp in seconds or an ISO 8601 date/time string.
- `Until` (`string`) — tag ``json:"until,omitzero"``: Until: Upper bound of the insight time range, as a Unix timestamp in seconds or an ISO 8601 date/time string.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `Metric` (`[]string`) — tag ``json:"metric,omitzero"``: Metric: Video insight metric names, such as total_video_views, as a list of strings.
- `Period` (`string`) — tag ``json:"period,omitzero"``: Period: Aggregation period for the selected metrics, such as day or lifetime; choose a period supported by each metric.
- `AdVideoID` (`string`) — tag ``json:"ad_video_id"``: AdVideoID: Numeric ID of the ad video.

#### `type GetAdVideoLikesParams` (struct)

```go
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
```

GetAdVideoLikesParams holds input parameters for [Client.GetAdVideoLikes] (METAADS_GET_AD_VIDEO_LIKES).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `AdVideoID` (`string`) — tag ``json:"ad_video_id"``: AdVideoID: Numeric ID of the ad video.

#### `type GetAdVideoPollSettingsParams` (struct)

```go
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
```

GetAdVideoPollSettingsParams holds input parameters for [Client.GetAdVideoPollSettings] (METAADS_GET_AD_VIDEO_POLL_SETTINGS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return, as a list or comma-separated string; omitted leaves Meta's default projection unchanged.
- `AdVideoID` (`string`) — tag ``json:"ad_video_id"``: AdVideoID: Numeric ID of the ad video.

#### `type GetAdVideoPollsParams` (struct)

```go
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
```

GetAdVideoPollsParams holds input parameters for [Client.GetAdVideoPolls] (METAADS_GET_AD_VIDEO_POLLS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return, as a list or comma-separated string; omitted leaves Meta's default projection unchanged.
- `AdVideoID` (`string`) — tag ``json:"ad_video_id"``: AdVideoID: Numeric ID of the ad video.

#### `type GetAdVideoSponsorTagsParams` (struct)

```go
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
```

GetAdVideoSponsorTagsParams holds input parameters for [Client.GetAdVideoSponsorTags] (METAADS_GET_AD_VIDEO_SPONSOR_TAGS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `AdVideoID` (`string`) — tag ``json:"ad_video_id"``: AdVideoID: Numeric ID of the ad video.

#### `type GetBusinessAdAccountInfosParams` (struct)

```go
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
```

GetBusinessAdAccountInfosParams holds input parameters for [Client.GetBusinessAdAccountInfos] (METAADS_GET_BUSINESS_AD_ACCOUNT_INFOS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `UserID` (`string`) — tag ``json:"user_id,omitzero"``: UserID: Numeric ID of an existing user to filter the business's ad-account information.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Numeric ID of the business.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id,omitzero"``: AdAccountID: ID of an existing ad account to filter the business information.
- `ParentAdvertiserID` (`string`) — tag ``json:"parent_advertiser_id,omitzero"``: ParentAdvertiserID: ID of an existing parent advertiser to filter account information.

#### `type GetBusinessAdCustomDerivedMetricsParams` (struct)

```go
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
```

GetBusinessAdCustomDerivedMetricsParams holds input parameters for [Client.GetBusinessAdCustomDerivedMetrics] (METAADS_GET_BUSINESS_AD_CUSTOM_DERIVED_METRICS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Scope` (`string`) — tag ``json:"scope,omitzero"``: Scope: Level at which to retrieve custom metric definitions: ACCOUNT, BUSINESS or BUSINESS_ASSET_GROUP.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Numeric ID of the business.
- `AdhocCustomMetrics` (`[]string`) — tag ``json:"adhoc_custom_metrics,omitzero"``: AdhocCustomMetrics: Optional ad hoc metric definitions as strings; Meta does not document their value format for this operation; usually omit.

#### `type GetBusinessAdsDatasetParams` (struct)

```go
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
```

GetBusinessAdsDatasetParams holds input parameters for [Client.GetBusinessAdsDataset] (METAADS_GET_BUSINESS_ADS_DATASET).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `SortBy` (`string`) — tag ``json:"sort_by,omitzero"``: SortBy: Sort datasets by LAST_FIRED_TIME or NAME.
- `IDFilter` (`string`) — tag ``json:"id_filter,omitzero"``: IDFilter: Dataset ID string used to retrieve matching datasets; use id from METAADS_GET_BUSINESS_ADS_DATASET.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Numeric ID of the business.
- `NameFilter` (`string`) — tag ``json:"name_filter,omitzero"``: NameFilter: Dataset name to match, as text.

#### `type GetBusinessAdsReportingMMMReportsParams` (struct)

```go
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
```

GetBusinessAdsReportingMMMReportsParams holds input parameters for [Client.GetBusinessAdsReportingMMMReports] (METAADS_GET_BUSINESS_ADS_REPORTING_MMM_REPORTS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `Filtering` (`[]json.RawMessage`) — tag ``json:"filtering,omitzero"``: Filtering: Array of filters, each {"field": string, "operator": a supported operator such as EQUAL, IN, CONTAIN or GREATER_THAN, "value": string}.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Numeric ID of the business.

#### `type GetBusinessAdsReportingMMMSchedulersParams` (struct)

```go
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
```

GetBusinessAdsReportingMMMSchedulersParams holds input parameters for [Client.GetBusinessAdsReportingMMMSchedulers] (METAADS_GET_BUSINESS_ADS_REPORTING_MMM_SCHEDULERS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Numeric ID of the business.

#### `type GetBusinessAudienceNetworkPlacementsParams` (struct)

```go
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
```

GetBusinessAudienceNetworkPlacementsParams holds input parameters for [Client.GetBusinessAudienceNetworkPlacements] (METAADS_GET_BUSINESS_AUDIENCE_NETWORK_PLACEMENTS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Numeric ID of the business.

#### `type GetBusinessCPASBusinessSetupConfigParams` (struct)

```go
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
```

GetBusinessCPASBusinessSetupConfigParams holds input parameters for [Client.GetBusinessCPASBusinessSetupConfig] (METAADS_GET_BUSINESS_CPAS_BUSINESS_SETUP_CONFIG).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return, as a list or comma-separated string; omitted leaves Meta's default projection unchanged.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Numeric ID of the business.

#### `type GetBusinessCPASMerchantConfigParams` (struct)

```go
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
```

GetBusinessCPASMerchantConfigParams holds input parameters for [Client.GetBusinessCPASMerchantConfig] (METAADS_GET_BUSINESS_CPAS_MERCHANT_CONFIG).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return, as a list or comma-separated string; omitted leaves Meta's default projection unchanged.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Numeric ID of the business.

#### `type GetBusinessCommerceMerchantSettingsParams` (struct)

```go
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
```

GetBusinessCommerceMerchantSettingsParams holds input parameters for [Client.GetBusinessCommerceMerchantSettings] (METAADS_GET_BUSINESS_COMMERCE_MERCHANT_SETTINGS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Numeric ID of the business.

#### `type GetBusinessCreditCardsParams` (struct)

```go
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
```

GetBusinessCreditCardsParams holds input parameters for [Client.GetBusinessCreditCards] (METAADS_GET_BUSINESS_CREDIT_CARDS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return, as a list or comma-separated string; omitted leaves Meta's default projection unchanged.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Numeric ID of the business.

#### `type GetBusinessExtendedCreditApplicationsParams` (struct)

```go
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
```

GetBusinessExtendedCreditApplicationsParams holds input parameters for [Client.GetBusinessExtendedCreditApplications] (METAADS_GET_BUSINESS_EXTENDED_CREDIT_APPLICATIONS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return, as a list or comma-separated string; omitted leaves Meta's default projection unchanged.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Numeric ID of the business.
- `OnlyShowPending` (`*bool`) — tag ``json:"only_show_pending,omitzero"``: OnlyShowPending: Optional pending-application filter; usually omit unless you need pending applications only.

#### `type GetBusinessExtendedCreditParams` (struct)

```go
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
```

GetBusinessExtendedCreditParams holds input parameters for [Client.GetBusinessExtendedCredit] (METAADS_GET_BUSINESS_EXTENDED_CREDIT).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return, as a list or comma-separated string; omitted leaves Meta's default projection unchanged.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Numeric ID of the business.
- `OrderByIsOwnedCredential` (`*bool`) — tag ``json:"order_by_is_owned_credential,omitzero"``: OrderByIsOwnedCredential: Optional ordering by whether the business owns the credit credential; Meta does not document the sort direction; usually omit.

#### `type GetBusinessMeasurementReportDatasetParams` (struct)

```go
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
```

GetBusinessMeasurementReportDatasetParams holds input parameters for [Client.GetBusinessMeasurementReportDataset] (METAADS_GET_BUSINESS_THIRD_PARTY_MEASUREMENT_REPORT_DATASET).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return, as a list or comma-separated string; omitted leaves Meta's default projection unchanged.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Numeric ID of the business.

#### `type GetBusinessOpenbridgeConfigurationsParams` (struct)

```go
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
```

GetBusinessOpenbridgeConfigurationsParams holds input parameters for [Client.GetBusinessOpenbridgeConfigurations] (METAADS_GET_BUSINESS_OPENBRIDGE_CONFIGURATIONS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return, as a list or comma-separated string; omitted leaves Meta's default projection unchanged.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Numeric ID of the business.

#### `type GetBusinessPartnerAccountLinkingParams` (struct)

```go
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
```

GetBusinessPartnerAccountLinkingParams holds input parameters for [Client.GetBusinessPartnerAccountLinking] (METAADS_GET_BUSINESS_PARTNER_ACCOUNT_LINKING).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return, as a list or comma-separated string; omitted leaves Meta's default projection unchanged.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Numeric ID of the business.

#### `type GetBusinessPictureParams` (struct)

```go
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
```

GetBusinessPictureParams holds input parameters for [Client.GetBusinessPicture] (METAADS_GET_BUSINESS_PICTURE).

**Campos:**

- `Type` (`string`) — tag ``json:"type,omitzero"``: Type: Picture-size preset; choose one of the listed values, or omit for Meta's default.
- `Width` (`*int64`) — tag ``json:"width,omitzero"``: Width: Requested image width, as an integer.
- `Height` (`*int64`) — tag ``json:"height,omitzero"``: Height: Requested image height, as an integer.
- `Redirect` (`*bool`) — tag ``json:"redirect,omitzero"``: Redirect: Must be false: return JSON picture metadata instead of redirecting to image bytes.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Numeric ID of the business.

#### `type GetBusinessPreverifiedNumbersParams` (struct)

```go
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
```

GetBusinessPreverifiedNumbersParams holds input parameters for [Client.GetBusinessPreverifiedNumbers] (METAADS_GET_BUSINESS_PREVERIFIED_NUMBERS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return, as a list or comma-separated string; omitted leaves Meta's default projection unchanged.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Numeric ID of the business.
- `PhoneNumber` (`string`) — tag ``json:"phone_number,omitzero"``: PhoneNumber: The business pre-verified phone number's display phone number.
- `CodeVerificationStatus` (`string`) — tag ``json:"code_verification_status,omitzero"``: CodeVerificationStatus: EXPIRED (verified more than 14 days ago), NOT_VERIFIED (never verified) or VERIFIED (verified in the last 14 days).

#### `type GetBusinessResellerGuidancesParams` (struct)

```go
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
```

GetBusinessResellerGuidancesParams holds input parameters for [Client.GetBusinessResellerGuidances] (METAADS_GET_BUSINESS_RESELLER_GUIDANCES).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return, as a list or comma-separated string; omitted leaves Meta's default projection unchanged.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Numeric ID of the business.

#### `type GetCatalogEventStatsParams` (struct)

```go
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
```

GetCatalogEventStatsParams holds input parameters for [Client.GetCatalogEventStats] (METAADS_GET_CATALOG_EVENT_STATS).

**Campos:**

- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum event-stat rows to return in this page (1-100).
- `Cursor` (`string`) — tag ``json:"cursor,omitzero"``: Cursor: Opaque next_cursor from a previous call.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Product event-stat fields to return.
- `Breakdowns` (`[]string`) — tag ``json:"breakdowns,omitzero"``: Breakdowns: Optional device-type breakdown.
- `CatalogID` (`string`) — tag ``json:"catalog_id"``: CatalogID: Numeric ID of the Meta product catalog whose event statistics to read.

#### `type GetCurrentAppParams` (struct)

```go
type GetCurrentAppParams struct {
	// Fields: Application fields to return, as a CSV string or a list of individual Graph API field names.
	Fields string `json:"fields,omitzero"`
}
```

GetCurrentAppParams holds input parameters for [Client.GetCurrentApp] (METAADS_GET_CURRENT_APP).

**Campos:**

- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Application fields to return, as a CSV string or a list of individual Graph API field names.

#### `type GetCustomAudienceHealthParams` (struct)

```go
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
```

GetCustomAudienceHealthParams holds input parameters for [Client.GetCustomAudienceHealth] (METAADS_GET_CUSTOM_AUDIENCE_HEALTH).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `ValueCountry` (`string`) — tag ``json:"value_country,omitzero"``: ValueCountry: The country associated to the value field.
- `ValueVersion` (`*int64`) — tag ``json:"value_version,omitzero"``: ValueVersion: The value version of this calculation (e.g.
- `ProcessedDate` (`string`) — tag ``json:"processed_date,omitzero"``: ProcessedDate: The UTC date on which the data was received, this will be a string in the format YYYY-MM-DD i.e.
- `ValueCurrency` (`string`) — tag ``json:"value_currency,omitzero"``: ValueCurrency: The currency associated to the value field.
- `CalculatedDate` (`string`) — tag ``json:"calculated_date,omitzero"``: CalculatedDate: The UTC calculated date / click date associated with this information, this will be a string in the format YYYY-MM-DD i.e.
- `CustomAudienceID` (`string`) — tag ``json:"custom_audience_id"``: CustomAudienceID: Numeric ID of the custom audience.
- `ValueAggregationDuration` (`*int64`) — tag ``json:"value_aggregation_duration,omitzero"``: ValueAggregationDuration: The duration over which this value type was calculated.

#### `type GetCustomAudienceSessionsParams` (struct)

```go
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
```

GetCustomAudienceSessionsParams holds input parameters for [Client.GetCustomAudienceSessions] (METAADS_GET_CUSTOM_AUDIENCE_SESSIONS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `SessionID` (`string`) — tag ``json:"session_id,omitzero"``: SessionID: Optional integer upload-session identifier to inspect, matching the session_id used when uploading audience members; omit to retrieve...
- `CustomAudienceID` (`string`) — tag ``json:"custom_audience_id"``: CustomAudienceID: Numeric ID of the custom audience.

#### `type GetCustomAudienceSharedAccountInfoParams` (struct)

```go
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
```

GetCustomAudienceSharedAccountInfoParams holds input parameters for [Client.GetCustomAudienceSharedAccountInfo] (METAADS_GET_CUSTOM_AUDIENCE_SHARED_ACCOUNT_INFO).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `CustomAudienceID` (`string`) — tag ``json:"custom_audience_id"``: CustomAudienceID: Numeric ID of the custom audience.

#### `type GetInsightsParams` (struct)

```go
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
```

GetInsightsParams holds input parameters for [Client.GetInsights] (METAADS_GET_INSIGHTS).

**Campos:**

- `Sort` (`[]string`) — tag ``json:"sort,omitzero"``: Sort: Field to sort by, with optional _ascending or _descending suffix (default ascending).
- `After` (`string`) — tag ``json:"after,omitzero"``: After: Cursor for the next page of results, usually taken from paging.cursors.after in the previous response.
- `Level` (`string`) — tag ``json:"level,omitzero"``: Level: Result aggregation level: account, campaign, adset, or ad.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of insight rows to return for this page.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Cursor for the previous page of results, usually taken from paging.cursors.before in the previous response.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: List of metric fields to include in the response.
- `Summary` (`[]string`) — tag ``json:"summary,omitzero"``: Summary: Metric fields to include in the aggregate summary response object.
- `Filtering` (`[]json.RawMessage`) — tag ``json:"filtering,omitzero"``: Filtering: Filters to apply to the data.
- `ObjectID` (`string`) — tag ``json:"object_id"``: ObjectID: ID of the object to get insights for (ad account, campaign, ad set, or ad).
- `Breakdowns` (`[]string`) — tag ``json:"breakdowns,omitzero"``: Breakdowns: List of breakdown dimensions to apply to the data, such as publisher_platform, platform_position, impression_device, age, gender,...
- `TimeRange` (`json.RawMessage`) — tag ``json:"time_range,omitzero"``: TimeRange: Custom inclusive date range with since and until in YYYY-MM-DD format.
- `DatePreset` (`string`) — tag ``json:"date_preset,omitzero"``: DatePreset: Relative reporting date range.
- `ExportName` (`string`) — tag ``json:"export_name,omitzero"``: ExportName: Provider-native export name preference forwarded on the Insights GET; no file is returned by this action.
- `TimeRanges` (`[]json.RawMessage`) — tag ``json:"time_ranges,omitzero"``: TimeRanges: One or more inclusive since/until date ranges in YYYY-MM-DD format.
- `ExportFormat` (`string`) — tag ``json:"export_format,omitzero"``: ExportFormat: Provider-native xls/csv export preference forwarded on the Insights GET.
- `ExportColumns` (`[]string`) — tag ``json:"export_columns,omitzero"``: ExportColumns: Provider-native export column preference forwarded on the Insights GET.
- `TimeIncrement` (`string`) — tag ``json:"time_increment,omitzero"``: TimeIncrement: How to divide the selected date range into result periods.
- `DefaultSummary` (`*bool`) — tag ``json:"default_summary,omitzero"``: DefaultSummary: Include an aggregate summary with the selected fields.
- `ProductIDLimit` (`*int64`) — tag ``json:"product_id_limit,omitzero"``: ProductIDLimit: Maximum product IDs returned per ad when using the product_id breakdown.
- `ActionBreakdowns` (`[]string`) — tag ``json:"action_breakdowns,omitzero"``: ActionBreakdowns: Action dimensions such as action_type, action_device, or action_destination.
- `DateRangeDefaulted` (`*bool`) — tag ``json:"date_range_defaulted,omitzero"``: DateRangeDefaulted: Internal field to track if date_preset was defaulted.
- `FieldTransformations` (`[]json.RawMessage`) — tag ``json:"field_transformations,omitzero"``: FieldTransformations: Internal field to track any field transformations made.
- `BreakdownTransformations` (`[]json.RawMessage`) — tag ``json:"breakdown_transformations,omitzero"``: BreakdownTransformations: Internal field to track breakdown fields moved out of fields.
- `SummaryActionBreakdowns` (`[]string`) — tag ``json:"summary_action_breakdowns,omitzero"``: SummaryActionBreakdowns: Action breakdown dimensions for the aggregate summary; Meta defaults to action_type.
- `ActionAttributionWindows` (`[]string`) — tag ``json:"action_attribution_windows,omitzero"``: ActionAttributionWindows: Attribution windows for conversion metrics.
- `UseAccountAttributionSetting` (`*bool`) — tag ``json:"use_account_attribution_setting,omitzero"``: UseAccountAttributionSetting: Use attribution settings defined on the ad account when true.

#### `type GetLeadFormTestLeadsParams` (struct)

```go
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
```

GetLeadFormTestLeadsParams holds input parameters for [Client.GetLeadFormTestLeads] (METAADS_GET_LEAD_FORM_TEST_LEADS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `LeadgenFormID` (`string`) — tag ``json:"leadgen_form_id"``: LeadgenFormID: Numeric ID of the lead form.

#### `type GetMultipleObjectsParams` (struct)

```go
type GetMultipleObjectsParams struct {
	// Fields: Graph API fields to request for every object.
	Fields string `json:"fields"`
	// ObjectIDs: Distinct Meta Marketing API object IDs to retrieve (up to 50), such as ad accounts, campaigns, ad sets, ads, or ad creatives.
	ObjectIDs []string `json:"object_ids"`
}
```

GetMultipleObjectsParams holds input parameters for [Client.GetMultipleObjects] (METAADS_GET_MULTIPLE_OBJECTS).

**Campos:**

- `Fields` (`string`) — tag ``json:"fields"``: Fields: Graph API fields to request for every object.
- `ObjectIDs` (`[]string`) — tag ``json:"object_ids"``: ObjectIDs: Distinct Meta Marketing API object IDs to retrieve (up to 50), such as ad accounts, campaigns, ad sets, ads, or ad creatives.

#### `type GetObjectParams` (struct)

```go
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
```

GetObjectParams holds input parameters for [Client.GetObject] (METAADS_GET_OBJECT).

**Campos:**

- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: List of specific fields to retrieve from the object.
- `ObjectID` (`string`) — tag ``json:"object_id"``: ObjectID: The numeric ID of the Facebook Graph API object (e.g., '123456789012345').
- `TimeRange` (`json.RawMessage`) — tag ``json:"time_range,omitzero"``: TimeRange: Custom date range for aggregating insights metrics.
- `DatePreset` (`string`) — tag ``json:"date_preset,omitzero"``: DatePreset: Predefined date range options for aggregating insights metrics.
- `UpdatedSince` (`*int64`) — tag ``json:"updated_since,omitzero"``: UpdatedSince: Unix timestamp to retrieve only objects updated since this time.

#### `type GetPageAccountsParams` (struct)

```go
type GetPageAccountsParams struct {
	// After: Opaque cursor from paging.cursors.after in a previous response.
	After string `json:"after,omitzero"`
	// Limit: Maximum number of managed pages to return in this page of results.
	Limit *int64 `json:"limit,omitzero"`
	// Fields: Comma-separated list of fields to return for each page.
	Fields string `json:"fields,omitzero"`
}
```

GetPageAccountsParams holds input parameters for [Client.GetPageAccounts] (METAADS_GET_PAGE_ACCOUNTS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from paging.cursors.after in a previous response.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of managed pages to return in this page of results.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated list of fields to return for each page.

#### `type GetPixelDaChecksParams` (struct)

```go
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
```

GetPixelDaChecksParams holds input parameters for [Client.GetPixelDaChecks] (METAADS_GET_PIXEL_DA_CHECKS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Checks` (`[]json.RawMessage`) — tag ``json:"checks,omitzero"``: Checks: Dynamic Ads checks to run: pixel_missing_param_in_events, pixel_decline.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `AdsPixelID` (`string`) — tag ``json:"ads_pixel_id"``: AdsPixelID: Numeric ID of the pixel.
- `ConnectionMethod` (`string`) — tag ``json:"connection_method,omitzero"``: ConnectionMethod: Connection method of pixel/app event to check.

#### `type GetPixelEventStatsParams` (struct)

```go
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
```

GetPixelEventStatsParams holds input parameters for [Client.GetPixelEventStats] (METAADS_GET_PIXEL_EVENT_STATS).

**Campos:**

- `Agent` (`string`) — tag ``json:"agent,omitzero"``: Agent: Partner-agent identifier used when the events were submitted.
- `Cursor` (`string`) — tag ``json:"cursor,omitzero"``: Cursor: Opaque next_cursor from a previous stats page; omit for the first page.
- `EndTime` (`*int64`) — tag ``json:"end_time,omitzero"``: EndTime: Exclusive Unix timestamp in seconds; must be after start_time.
- `PixelID` (`string`) — tag ``json:"pixel_id"``: PixelID: Numeric Pixel ID whose recent event statistics should be read.
- `EventName` (`string`) — tag ``json:"event_name,omitzero"``: EventName: Standard or custom event name to filter, such as Purchase.
- `StartTime` (`*int64`) — tag ``json:"start_time,omitzero"``: StartTime: Inclusive Unix timestamp in seconds.
- `Aggregation` (`string`) — tag ``json:"aggregation,omitzero"``: Aggregation: Grouping used for the returned statistics.
- `EventSource` (`string`) — tag ``json:"event_source,omitzero"``: EventSource: Restrict statistics to browser/web or server-side event delivery.

#### `type GetPixelOfflineEventUploadsParams` (struct)

```go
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
```

GetPixelOfflineEventUploadsParams holds input parameters for [Client.GetPixelOfflineEventUploads] (METAADS_GET_PIXEL_OFFLINE_EVENT_UPLOADS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Order` (`string`) — tag ``json:"order,omitzero"``: Order: Upload result sort direction: ASCENDING or DESCENDING.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `SortBy` (`string`) — tag ``json:"sort_by,omitzero"``: SortBy: Upload field to sort on; choose one of the listed values.
- `EndTime` (`string`) — tag ``json:"end_time,omitzero"``: EndTime: Optional end-time filter, accepted as a string or integer.
- `StartTime` (`string`) — tag ``json:"start_time,omitzero"``: StartTime: Optional start-time filter, accepted as a string or integer.
- `UploadTag` (`string`) — tag ``json:"upload_tag,omitzero"``: UploadTag: Optional upload tag string; usually omit unless filtering by a known upload tag.
- `AdsPixelID` (`string`) — tag ``json:"ads_pixel_id"``: AdsPixelID: Numeric ID of the pixel.

#### `type GetPixelOpenbridgeConfigurationsParams` (struct)

```go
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
```

GetPixelOpenbridgeConfigurationsParams holds input parameters for [Client.GetPixelOpenbridgeConfigurations] (METAADS_GET_PIXEL_OPENBRIDGE_CONFIGURATIONS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `AdsPixelID` (`string`) — tag ``json:"ads_pixel_id"``: AdsPixelID: Numeric ID of the pixel.

#### `type GetUserParams` (struct)

```go
type GetUserParams struct {
	// Fields: Comma-separated list of fields to retrieve about the authenticated user.
	Fields string `json:"fields,omitzero"`
}
```

GetUserParams holds input parameters for [Client.GetUser] (METAADS_GET_USER).

**Campos:**

- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated list of fields to retrieve about the authenticated user.

#### `type GetVideoLegacyParams` (struct)

```go
type GetVideoLegacyParams struct {
	// Fields: Comma-separated list of fields to retrieve from the video object.
	Fields string `json:"fields,omitzero"`
	// VideoID: The ID of the video to retrieve from Meta's Graph API.
	VideoID string `json:"video_id"`
}
```

GetVideoLegacyParams holds input parameters for [Client.GetVideoLegacy] (METAADS_GET_VIDEO).

**Campos:**

- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated list of fields to retrieve from the video object.
- `VideoID` (`string`) — tag ``json:"video_id"``: VideoID: The ID of the video to retrieve from Meta's Graph API.

#### `type InsightRow` (struct)

```go
type InsightRow struct {
	// AccountID is the ad account ID for this row.
	AccountID string
	// AccountName is the ad account name for this row.
	AccountName string
	// CampaignID is the campaign ID for this row.
	CampaignID string
	// CampaignName is the campaign name for this row.
	CampaignName string
	// AdSetID is the ad set ID for this row.
	AdSetID string
	// AdSetName is the ad set name for this row.
	AdSetName string
	// AdID is the ad ID for this row.
	AdID string
	// AdName is the ad name for this row.
	AdName string
	// DateStart is the inclusive start date of the row period.
	DateStart string
	// DateStop is the inclusive end date of the row period.
	DateStop string
	// Spend is the exact decimal string reported by Meta, or nil if absent.
	Spend *string
	// Impressions is the impression count, or nil if absent.
	Impressions *int64
	// Clicks is the click count, or nil if absent.
	Clicks *int64
	// Reach is the unique reach count, or nil if absent.
	Reach *int64
	// Results lists conversion/action metrics returned in the actions array.
	Results []ActionMetric
	// Raw is the raw JSON row payload.
	Raw json.RawMessage
}
```

InsightRow represents a single row returned by [Client.InsightsReport].
Absent metrics are nil rather than zero.

**Campos:**

- `AccountID` (`string`): AccountID is the ad account ID for this row.
- `AccountName` (`string`): AccountName is the ad account name for this row.
- `CampaignID` (`string`): CampaignID is the campaign ID for this row.
- `CampaignName` (`string`): CampaignName is the campaign name for this row.
- `AdSetID` (`string`): AdSetID is the ad set ID for this row.
- `AdSetName` (`string`): AdSetName is the ad set name for this row.
- `AdID` (`string`): AdID is the ad ID for this row.
- `AdName` (`string`): AdName is the ad name for this row.
- `DateStart` (`string`): DateStart is the inclusive start date of the row period.
- `DateStop` (`string`): DateStop is the inclusive end date of the row period.
- `Spend` (`*string`): Spend is the exact decimal string reported by Meta, or nil if absent.
- `Impressions` (`*int64`): Impressions is the impression count, or nil if absent.
- `Clicks` (`*int64`): Clicks is the click count, or nil if absent.
- `Reach` (`*int64`): Reach is the unique reach count, or nil if absent.
- `Results` (`[]ActionMetric`): Results lists conversion/action metrics returned in the actions array.
- `Raw` (`json.RawMessage`): Raw is the raw JSON row payload.

#### `type InsightsReportRequest` (struct)

```go
type InsightsReportRequest struct {
	// ObjectID is the ad account ("act_..."), campaign, ad set, or ad ID.
	ObjectID string
	// AccountID is optional; used to fetch currency and timezone when ObjectID
	// is not an ad account ID. If omitted, it is resolved via GetObject.
	AccountID string
	// Level selects aggregation level ("account", "campaign", "adset", "ad").
	Level string
	// Since is the inclusive start date (YYYY-MM-DD), mutually exclusive with DatePreset.
	Since string
	// Until is the inclusive end date (YYYY-MM-DD), mutually exclusive with DatePreset.
	Until string
	// DatePreset selects a predefined Meta date range (mutually exclusive with Since/Until).
	DatePreset string
	// TimeIncrement splits the range ("1"-"90", "monthly", or "all_days").
	TimeIncrement string
	// Fields overrides the default metric fields requested from GetInsights.
	Fields string
	// Breakdowns requests optional breakdown dimensions.
	Breakdowns []string
	// AttributionWindows overrides account attribution with explicit windows
	// (for example, []string{"7d_click", "1d_view"}). Mutually exclusive with
	// UseAccountAttribution=true.
	AttributionWindows []string
	// UseAccountAttribution explicitly selects or disables the ad account's
	// attribution setting. When nil and AttributionWindows is empty, defaults
	// to true (matching Meta Ads Manager).
	UseAccountAttribution *bool
	// PageSize limits rows per page (optional, must be > 0 if set).
	PageSize int64
	// MaxPages limits pages fetched (defaults to 50, must be > 0 if set).
	MaxPages int
	// MaxRows stops after collecting at most MaxRows rows (optional, > 0 if set).
	MaxRows int
}
```

InsightsReportRequest is the input for [Client.InsightsReport].

**Campos:**

- `ObjectID` (`string`): ObjectID is the ad account ("act_..."), campaign, ad set, or ad ID.
- `AccountID` (`string`): AccountID is optional; used to fetch currency and timezone when ObjectID
- `Level` (`string`): Level selects aggregation level ("account", "campaign", "adset", "ad").
- `Since` (`string`): Since is the inclusive start date (YYYY-MM-DD), mutually exclusive with DatePreset.
- `Until` (`string`): Until is the inclusive end date (YYYY-MM-DD), mutually exclusive with DatePreset.
- `DatePreset` (`string`): DatePreset selects a predefined Meta date range (mutually exclusive with Since/Until).
- `TimeIncrement` (`string`): TimeIncrement splits the range ("1"-"90", "monthly", or "all_days").
- `Fields` (`string`): Fields overrides the default metric fields requested from GetInsights.
- `Breakdowns` (`[]string`): Breakdowns requests optional breakdown dimensions.
- `AttributionWindows` (`[]string`): AttributionWindows overrides account attribution with explicit windows
- `UseAccountAttribution` (`*bool`): UseAccountAttribution explicitly selects or disables the ad account's
- `PageSize` (`int64`): PageSize limits rows per page (optional, must be > 0 if set).
- `MaxPages` (`int`): MaxPages limits pages fetched (defaults to 50, must be > 0 if set).
- `MaxRows` (`int`): MaxRows stops after collecting at most MaxRows rows (optional, > 0 if set).

#### `type InsightsReportResult` (struct)

```go
type InsightsReportResult struct {
	// ObjectID is the queried Meta object ID.
	ObjectID string
	// AccountID is the resolved ad account ID.
	AccountID string
	// Currency is the ad account currency code.
	Currency string
	// Timezone is the ad account timezone name.
	Timezone string
	// UseAccountAttribution reports whether use_account_attribution_setting was true.
	UseAccountAttribution bool
	// AttributionSource is "account", "custom", or "default_7d_click".
	AttributionSource string
	// AttributionWindowsUsed lists explicit attribution windows when sent.
	AttributionWindowsUsed []string
	// AccountAttributionSpec is the account's attribution_spec JSON, when returned.
	AccountAttributionSpec json.RawMessage
	// Rows holds all collected insights rows.
	Rows []InsightRow
	// NextCursor is the next pagination cursor when stopped at MaxPages (empty on MaxRows cut).
	NextCursor string
	// PagesRead is the number of pages fetched.
	PagesRead int
	// Truncated reports whether additional rows/pages remain unfetched.
	Truncated bool
	// LogIDs records every Composio log ID produced during the call.
	LogIDs []string
	// Raw holds the last raw JSON payload returned.
	Raw json.RawMessage
	// Raws holds all raw JSON payloads returned in order.
	Raws []json.RawMessage
}
```

InsightsReportResult holds paginated insights rows along with the ad
account's currency, timezone, and the attribution setting applied.

**Campos:**

- `ObjectID` (`string`): ObjectID is the queried Meta object ID.
- `AccountID` (`string`): AccountID is the resolved ad account ID.
- `Currency` (`string`): Currency is the ad account currency code.
- `Timezone` (`string`): Timezone is the ad account timezone name.
- `UseAccountAttribution` (`bool`): UseAccountAttribution reports whether use_account_attribution_setting was true.
- `AttributionSource` (`string`): AttributionSource is "account", "custom", or "default_7d_click".
- `AttributionWindowsUsed` (`[]string`): AttributionWindowsUsed lists explicit attribution windows when sent.
- `AccountAttributionSpec` (`json.RawMessage`): AccountAttributionSpec is the account's attribution_spec JSON, when returned.
- `Rows` (`[]InsightRow`): Rows holds all collected insights rows.
- `NextCursor` (`string`): NextCursor is the next pagination cursor when stopped at MaxPages (empty on MaxRows cut).
- `PagesRead` (`int`): PagesRead is the number of pages fetched.
- `Truncated` (`bool`): Truncated reports whether additional rows/pages remain unfetched.
- `LogIDs` (`[]string`): LogIDs records every Composio log ID produced during the call.
- `Raw` (`json.RawMessage`): Raw holds the last raw JSON payload returned.
- `Raws` (`[]json.RawMessage`): Raws holds all raw JSON payloads returned in order.

#### `type Lead` (struct)

```go
type Lead struct {
	// ID is the lead ID.
	ID string
	// CreatedTime is the lead submission timestamp.
	CreatedTime string
	// FormID is the Leadgen Form ID.
	FormID string
	// AdID is the originating ad ID, if available.
	AdID string
	// AdSetID is the originating ad set ID, if available.
	AdSetID string
	// CampaignID is the originating campaign ID, if available.
	CampaignID string
	// IsOrganic reports whether the lead was organic, or nil if absent.
	IsOrganic *bool
	// Platform is the originating platform (for example, "fb" or "ig").
	Platform string
	// Fields maps form question names to submitted values (redacted in String/GoString).
	Fields map[string][]string
}
```

Lead represents a single lead submitted to a Meta Ad or Leadgen Form.
Personal fields are masked in [Lead.String] and [Lead.GoString].

**Campos:**

- `ID` (`string`): ID is the lead ID.
- `CreatedTime` (`string`): CreatedTime is the lead submission timestamp.
- `FormID` (`string`): FormID is the Leadgen Form ID.
- `AdID` (`string`): AdID is the originating ad ID, if available.
- `AdSetID` (`string`): AdSetID is the originating ad set ID, if available.
- `CampaignID` (`string`): CampaignID is the originating campaign ID, if available.
- `IsOrganic` (`*bool`): IsOrganic reports whether the lead was organic, or nil if absent.
- `Platform` (`string`): Platform is the originating platform (for example, "fb" or "ig").
- `Fields` (`map[string][]string`): Fields maps form question names to submitted values (redacted in String/GoString).

**Métodos:**

```go
func (l Lead) GoString() string
```

- **Retornos:** `string`

GoString redacts personal lead form answers.

```go
func (l Lead) String() string
```

- **Retornos:** `string`

String redacts personal lead form answers.

#### `type LeadsResult` (struct)

```go
type LeadsResult struct {
	// SourceObjectID is the queried Ad or Leadgen Form ID.
	SourceObjectID string
	// Leads holds all collected leads.
	Leads []Lead
	// NextCursor is the next cursor when stopped at MaxPages (empty on MaxLeads cut).
	NextCursor string
	// PagesRead is the number of pages fetched.
	PagesRead int
	// Truncated reports whether additional leads remain unfetched.
	Truncated bool
	// LogIDs records every Composio log ID produced during the call.
	LogIDs []string
	// Raw holds the last raw JSON payload returned.
	Raw json.RawMessage
	// Raws holds all raw JSON payloads returned in order.
	Raws []json.RawMessage
}
```

LeadsResult holds paginated leads from [Client.FetchLeads]. Personal data is
redacted from [LeadsResult.String] and [LeadsResult.GoString].

**Campos:**

- `SourceObjectID` (`string`): SourceObjectID is the queried Ad or Leadgen Form ID.
- `Leads` (`[]Lead`): Leads holds all collected leads.
- `NextCursor` (`string`): NextCursor is the next cursor when stopped at MaxPages (empty on MaxLeads cut).
- `PagesRead` (`int`): PagesRead is the number of pages fetched.
- `Truncated` (`bool`): Truncated reports whether additional leads remain unfetched.
- `LogIDs` (`[]string`): LogIDs records every Composio log ID produced during the call.
- `Raw` (`json.RawMessage`): Raw holds the last raw JSON payload returned.
- `Raws` (`[]json.RawMessage`): Raws holds all raw JSON payloads returned in order.

**Métodos:**

```go
func (r LeadsResult) GoString() string
```

- **Retornos:** `string`

GoString redacts personal lead data and raw payloads.

```go
func (r LeadsResult) String() string
```

- **Retornos:** `string`

String redacts personal lead data and raw payloads.

#### `type ListActivitiesParams` (struct)

```go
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
```

ListActivitiesParams holds input parameters for [Client.ListActivities] (METAADS_LIST_ACTIVITIES).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque after cursor from the previous response's paging.cursors.after value.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of activities to return in this page.
- `Since` (`string`) — tag ``json:"since,omitzero"``: Since: Optional lower datetime bound accepted by Meta for activity event times.
- `Until` (`string`) — tag ``json:"until,omitzero"``: Until: Optional upper datetime bound accepted by Meta for activity event times.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Activity fields to return.
- `ObjectID` (`string`) — tag ``json:"object_id"``: ObjectID: ID of the object whose activity history to list.

#### `type ListAdAccountAdPlacePageSetsParams` (struct)

```go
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
```

ListAdAccountAdPlacePageSetsParams holds input parameters for [Client.ListAdAccountAdPlacePageSets] (METAADS_LIST_AD_ACCOUNT_AD_PLACE_PAGE_SETS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.

#### `type ListAdAccountAdsReportingMMMReportsParams` (struct)

```go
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
```

ListAdAccountAdsReportingMMMReportsParams holds input parameters for [Client.ListAdAccountAdsReportingMMMReports] (METAADS_LIST_AD_ACCOUNT_ADS_REPORTING_MMM_REPORTS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `Filtering` (`[]json.RawMessage`) — tag ``json:"filtering,omitzero"``: Filtering: Array of filters, each {"field": string, "operator": a supported operator such as EQUAL, IN, CONTAIN or GREATER_THAN, "value": string}.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.

#### `type ListAdAccountAdsReportingMMMSchedulersParams` (struct)

```go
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
```

ListAdAccountAdsReportingMMMSchedulersParams holds input parameters for [Client.ListAdAccountAdsReportingMMMSchedulers] (METAADS_LIST_AD_ACCOUNT_ADS_REPORTING_MMM_SCHEDULERS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.

#### `type ListAdAccountAdvertisableApplicationsParams` (struct)

```go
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
```

ListAdAccountAdvertisableApplicationsParams holds input parameters for [Client.ListAdAccountAdvertisableApplications] (METAADS_LIST_AD_ACCOUNT_ADVERTISABLE_APPLICATIONS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `AppID` (`string`) — tag ``json:"app_id,omitzero"``: AppID: Optional identifier of an existing Meta app to check for advertising eligibility.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `BusinessID` (`string`) — tag ``json:"business_id,omitzero"``: BusinessID: Optional existing business identifier for the app-eligibility query; Meta does not document further filtering rules here; usually omit.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.

#### `type ListAdAccountApplicationsParams` (struct)

```go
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
```

ListAdAccountApplicationsParams holds input parameters for [Client.ListAdAccountApplications] (METAADS_LIST_AD_ACCOUNT_APPLICATIONS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.

#### `type ListAdAccountAsyncAdRequestSetsParams` (struct)

```go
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
```

ListAdAccountAsyncAdRequestSetsParams holds input parameters for [Client.ListAdAccountAsyncAdRequestSets] (METAADS_LIST_AD_ACCOUNT_ASYNC_AD_REQUEST_SETS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `IsCompleted` (`*bool`) — tag ``json:"is_completed,omitzero"``: IsCompleted: If true, we only return completed ad request sets.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.

#### `type ListAdAccountAsyncCreativesParams` (struct)

```go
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
```

ListAdAccountAsyncCreativesParams holds input parameters for [Client.ListAdAccountAsyncCreatives] (METAADS_LIST_AD_ACCOUNT_ASYNC_CREATIVES).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `IsCompleted` (`*bool`) — tag ``json:"is_completed,omitzero"``: IsCompleted: If true, only return completed creative requests.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.

#### `type ListAdAccountBroadTargetingCategoriesParams` (struct)

```go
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
```

ListAdAccountBroadTargetingCategoriesParams holds input parameters for [Client.ListAdAccountBroadTargetingCategories] (METAADS_LIST_AD_ACCOUNT_BROAD_TARGETING_CATEGORIES).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.
- `CustomCategoriesOnly` (`*bool`) — tag ``json:"custom_categories_only,omitzero"``: CustomCategoriesOnly: If true, we return only custom categories.

#### `type ListAdAccountCloudPlayablesParams` (struct)

```go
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
```

ListAdAccountCloudPlayablesParams holds input parameters for [Client.ListAdAccountCloudPlayables] (METAADS_LIST_AD_ACCOUNT_CLOUD_PLAYABLES).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.

#### `type ListAdAccountConnectedInstagramAccountsParams` (struct)

```go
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
```

ListAdAccountConnectedInstagramAccountsParams holds input parameters for [Client.ListAdAccountConnectedInstagramAccounts] (METAADS_LIST_AD_ACCOUNT_CONNECTED_INSTAGRAM_ACCOUNTS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.

#### `type ListAdAccountConversionGoalsParams` (struct)

```go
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
```

ListAdAccountConversionGoalsParams holds input parameters for [Client.ListAdAccountConversionGoals] (METAADS_LIST_AD_ACCOUNT_CONVERSION_GOALS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.

#### `type ListAdAccountImpactingAdStudiesParams` (struct)

```go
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
```

ListAdAccountImpactingAdStudiesParams holds input parameters for [Client.ListAdAccountImpactingAdStudies] (METAADS_LIST_AD_ACCOUNT_IMPACTING_AD_STUDIES).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.

#### `type ListAdAccountInstagramAccountsParams` (struct)

```go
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
```

ListAdAccountInstagramAccountsParams holds input parameters for [Client.ListAdAccountInstagramAccounts] (METAADS_LIST_AD_ACCOUNT_INSTAGRAM_ACCOUNTS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.

#### `type ListAdAccountLabelsParams` (struct)

```go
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
```

ListAdAccountLabelsParams holds input parameters for [Client.ListAdAccountLabels] (METAADS_LIST_AD_ACCOUNT_LABELS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.

#### `type ListAdAccountOnBehalfRequestsParams` (struct)

```go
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
```

ListAdAccountOnBehalfRequestsParams holds input parameters for [Client.ListAdAccountOnBehalfRequests] (METAADS_LIST_AD_ACCOUNT_ON_BEHALF_REQUESTS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `Status` (`string`) — tag ``json:"status,omitzero"``: Status: Filter on-behalf requests by one supported request-status value.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.

#### `type ListAdAccountPixelsParams` (struct)

```go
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
```

ListAdAccountPixelsParams holds input parameters for [Client.ListAdAccountPixels] (METAADS_LIST_AD_ACCOUNT_PIXELS).

**Campos:**

- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum Pixels to return in this page (1-100).
- `Cursor` (`string`) — tag ``json:"cursor,omitzero"``: Cursor: Opaque next_cursor from a previous call.
- `SortBy` (`string`) — tag ``json:"sort_by,omitzero"``: SortBy: Sort Pixels by name or by their most recent fired event time.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ad account ID, with or without the act_ prefix.

#### `type ListAdAccountPlayablesParams` (struct)

```go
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
```

ListAdAccountPlayablesParams holds input parameters for [Client.ListAdAccountPlayables] (METAADS_LIST_AD_ACCOUNT_PLAYABLES).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.

#### `type ListAdAccountProjectsParams` (struct)

```go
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
```

ListAdAccountProjectsParams holds input parameters for [Client.ListAdAccountProjects] (METAADS_LIST_AD_ACCOUNT_PROJECTS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `Business` (`string`) — tag ``json:"business,omitzero"``: Business: Optional business ID string for the project listing; usually omit.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.

#### `type ListAdAccountPublisherBlockListsParams` (struct)

```go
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
```

ListAdAccountPublisherBlockListsParams holds input parameters for [Client.ListAdAccountPublisherBlockLists] (METAADS_LIST_AD_ACCOUNT_PUBLISHER_BLOCK_LISTS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.

#### `type ListAdAccountRecommendationsParams` (struct)

```go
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
```

ListAdAccountRecommendationsParams holds input parameters for [Client.ListAdAccountRecommendations] (METAADS_LIST_AD_ACCOUNT_RECOMMENDATIONS).

**Campos:**

- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum recommendation records to return in this page.
- `Cursor` (`string`) — tag ``json:"cursor,omitzero"``: Cursor: Opaque next_cursor from a previous call.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Recommendation fields to return.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ad account ID, with or without the act_ prefix.
- `RecommendationNames` (`[]string`) — tag ``json:"recommendation_names,omitzero"``: RecommendationNames: Meta recommendation names to include, such as ACCOUNT_ERROR, AUTOMATIC_PLACEMENTS, or CREATIVE_FATIGUE.
- `RecommendationStages` (`[]json.RawMessage`) — tag ``json:"recommendation_stages,omitzero"``: RecommendationStages: Recommendation stages to include: MFR, PCR, or PFR.

#### `type ListAdAccountRulesParams` (struct)

```go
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
```

ListAdAccountRulesParams holds input parameters for [Client.ListAdAccountRules] (METAADS_LIST_AD_ACCOUNT_RULES).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.

#### `type ListAdAccountSavedAudiencesParams` (struct)

```go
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
```

ListAdAccountSavedAudiencesParams holds input parameters for [Client.ListAdAccountSavedAudiences] (METAADS_LIST_AD_ACCOUNT_SAVED_AUDIENCES).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph field projection.
- `Filtering` (`[]json.RawMessage`) — tag ``json:"filtering,omitzero"``: Filtering: Array of filters, each {"field": string, "operator": a supported operator such as EQUAL, IN, CONTAIN or GREATER_THAN, "value": string}.
- `BusinessID` (`string`) — tag ``json:"business_id,omitzero"``: BusinessID: optional param assist with filters such as recently used.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.

#### `type ListAdAccountUsersParams` (struct)

```go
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
```

ListAdAccountUsersParams holds input parameters for [Client.ListAdAccountUsers] (METAADS_LIST_AD_ACCOUNT_USERS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.

#### `type ListAdAccountVideoUploadsParams` (struct)

```go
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
```

ListAdAccountVideoUploadsParams holds input parameters for [Client.ListAdAccountVideoUploads] (METAADS_LIST_AD_ACCOUNT_VIDEO_UPLOADS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Since` (`string`) — tag ``json:"since,omitzero"``: Since: Optional lower time bound for video upload records; Meta does not document its value format for this operation; usually omit.
- `Until` (`string`) — tag ``json:"until,omitzero"``: Until: Optional upper time bound for video upload records; Meta does not document its value format for this operation; usually omit.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.

#### `type ListAdCreativesParams` (struct)

```go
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
```

ListAdCreativesParams holds input parameters for [Client.ListAdCreatives] (METAADS_LIST_AD_CREATIVES).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from paging.cursors.after for the next page.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of ad creatives to return per page (default 25).
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor from paging.cursors.before for the previous page.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated list of fields to return for each ad creative.
- `Summary` (`string`) — tag ``json:"summary,omitzero"``: Summary: Comma-separated summary fields to request, such as total_count (the total number of creatives in the ad account).
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: The ad account ID to list ad creatives from.

#### `type ListAdImagesParams` (struct)

```go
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
```

ListAdImagesParams holds input parameters for [Client.ListAdImages] (METAADS_LIST_AD_IMAGES).

**Campos:**

- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum ad images to return in this page.
- `Cursor` (`string`) — tag ``json:"cursor,omitzero"``: Cursor: Opaque next_cursor from a previous call.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Image fields to return.
- `Hashes` (`[]json.RawMessage`) — tag ``json:"hashes,omitzero"``: Hashes: Optional image hashes to match exactly in this ad account.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ad account ID, with or without the act_ prefix.

#### `type ListAdNetworkAnalyticsParams` (struct)

```go
type ListAdNetworkAnalyticsParams struct {
	// ID: The Business ID to query ad network analytics for.
	ID string `json:"id"`
	// Limit: Maximum number of results to return per request (default 25, API default 2000).
	Limit *int64 `json:"limit,omitzero"`
	// Metrics: Comma-separated list of metrics to retrieve.
	Metrics string `json:"metrics"`
}
```

ListAdNetworkAnalyticsParams holds input parameters for [Client.ListAdNetworkAnalytics] (METAADS_LIST_AD_NETWORK_ANALYTICS).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: The Business ID to query ad network analytics for.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of results to return per request (default 25, API default 2000).
- `Metrics` (`string`) — tag ``json:"metrics"``: Metrics: Comma-separated list of metrics to retrieve.

#### `type ListAdNetworkAnalyticsResultsParams` (struct)

```go
type ListAdNetworkAnalyticsResultsParams struct {
	// Fields: Comma-separated list of fields to retrieve in the response.
	Fields string `json:"fields,omitzero"`
	// QueryID: The query ID returned from a previous adnetworkanalytics request.
	QueryID string `json:"query_id,omitzero"`
	// ObjectID: Business ID, App ID, or Property ID that uses Facebook Audience Network.
	ObjectID string `json:"object_id"`
}
```

ListAdNetworkAnalyticsResultsParams holds input parameters for [Client.ListAdNetworkAnalyticsResults] (METAADS_LIST_AD_NETWORK_ANALYTICS_RESULTS).

**Campos:**

- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated list of fields to retrieve in the response.
- `QueryID` (`string`) — tag ``json:"query_id,omitzero"``: QueryID: The query ID returned from a previous adnetworkanalytics request.
- `ObjectID` (`string`) — tag ``json:"object_id"``: ObjectID: Business ID, App ID, or Property ID that uses Facebook Audience Network.

#### `type ListAdObjectBudgetSchedulesParams` (struct)

```go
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
```

ListAdObjectBudgetSchedulesParams holds input parameters for [Client.ListAdObjectBudgetSchedules] (METAADS_LIST_AD_OBJECT_BUDGET_SCHEDULES).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields as a CSV string or list; omit to keep Meta's default projection.
- `ObjectID` (`string`) — tag ``json:"object_id"``: ObjectID: Numeric ID of the campaign or ad set whose budget schedules to list.
- `TimeStop` (`string`) — tag ``json:"time_stop,omitzero"``: TimeStop: Search period stop as a Graph datetime string or Unix timestamp.
- `TimeStart` (`string`) — tag ``json:"time_start,omitzero"``: TimeStart: Search period start as a Graph datetime string or Unix timestamp.

#### `type ListAdObjectCopiesParams` (struct)

```go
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
```

ListAdObjectCopiesParams holds input parameters for [Client.ListAdObjectCopies] (METAADS_LIST_AD_OBJECT_COPIES).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `ObjectID` (`string`) — tag ``json:"object_id"``: ObjectID: Numeric ID of the source ad, campaign, or ad set (adset).
- `TimeRange` (`json.RawMessage`) — tag ``json:"time_range,omitzero"``: TimeRange: Time range object {"since":"YYYY-MM-DD","until":"YYYY-MM-DD"} for aggregating insights metrics.
- `DatePreset` (`string`) — tag ``json:"date_preset,omitzero"``: DatePreset: Date preset for copies of any supported resource.
- `ObjectType` (`string`) — tag ``json:"object_type"``: ObjectType: Source resource type, used locally to validate filters; not sent to Meta.
- `IsCompleted` (`*bool`) — tag ``json:"is_completed,omitzero"``: IsCompleted: Completion filter for campaign and ad-set copies only; omit for ads.
- `UpdatedSince` (`*int64`) — tag ``json:"updated_since,omitzero"``: UpdatedSince: Filter ads by updated since time.
- `EffectiveStatus` (`[]json.RawMessage`) — tag ``json:"effective_status,omitzero"``: EffectiveStatus: Effective status filter.

#### `type ListAdObjectStudiesParams` (struct)

```go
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
```

ListAdObjectStudiesParams holds input parameters for [Client.ListAdObjectStudies] (METAADS_LIST_AD_OBJECT_STUDIES).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `ObjectID` (`string`) — tag ``json:"object_id"``: ObjectID: Ad account, campaign, or ad set ID.

#### `type ListAdRuleHistoryParams` (struct)

```go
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
```

ListAdRuleHistoryParams holds input parameters for [Client.ListAdRuleHistory] (METAADS_LIST_AD_RULE_HISTORY).

**Campos:**

- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum history entries to return in this page (1-100).
- `Action` (`string`) — tag ``json:"action,omitzero"``: Action: Optional Meta Automated Rule history action to filter by.
- `Cursor` (`string`) — tag ``json:"cursor,omitzero"``: Cursor: Opaque next_cursor from a previous call.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: History fields to return.
- `ObjectID` (`string`) — tag ``json:"object_id,omitzero"``: ObjectID: Optional ID of an affected ad object whose rule history should be returned.
- `AdRuleID` (`string`) — tag ``json:"ad_rule_id"``: AdRuleID: Numeric ID of the Meta Automated Rule whose history should be listed.
- `HideNoChanges` (`*bool`) — tag ``json:"hide_no_changes,omitzero"``: HideNoChanges: Whether to omit history entries where the rule made no change.

#### `type ListAdSetsParams` (struct)

```go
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
```

ListAdSetsParams holds input parameters for [Client.ListAdSets] (METAADS_READ_ADSETS).

**Campos:**

- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of adsets to return.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Fields to return for each ad set.
- `DatePreset` (`string`) — tag ``json:"date_preset,omitzero"``: DatePreset: Predefined date range used to aggregate insights metrics.
- `IsCompleted` (`*bool`) — tag ``json:"is_completed,omitzero"``: IsCompleted: Filter adsets by completed status.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: ID of the ad account to fetch adsets from.
- `UpdatedSince` (`*int64`) — tag ``json:"updated_since,omitzero"``: UpdatedSince: Time since the Adset has been updated (in seconds).
- `EffectiveStatus` (`[]string`) — tag ``json:"effective_status,omitzero"``: EffectiveStatus: Filter adsets by their effective status.
- `TimeRangeSince` (`string`) — tag ``json:"time_range_since,omitzero"``: TimeRangeSince: Start date in YYYY-MM-DD format for custom date range.
- `TimeRangeUntil` (`string`) — tag ``json:"time_range_until,omitzero"``: TimeRangeUntil: End date in YYYY-MM-DD format for custom date range.

#### `type ListAdStudiesParams` (struct)

```go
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
```

ListAdStudiesParams holds input parameters for [Client.ListAdStudies] (METAADS_LIST_AD_STUDIES).

**Campos:**

- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum ad studies to return in this page.
- `Cursor` (`string`) — tag ``json:"cursor,omitzero"``: Cursor: Opaque next_cursor from a previous call.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Ad-study fields to return.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Numeric ID of the Meta business that owns the ad studies.

#### `type ListAdVideoCollaboratorsParams` (struct)

```go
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
```

ListAdVideoCollaboratorsParams holds input parameters for [Client.ListAdVideoCollaborators] (METAADS_LIST_AD_VIDEO_COLLABORATORS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `AdVideoID` (`string`) — tag ``json:"ad_video_id"``: AdVideoID: Numeric ID of the ad video.

#### `type ListAdVideosParams` (struct)

```go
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
```

ListAdVideosParams holds input parameters for [Client.ListAdVideos] (METAADS_LIST_AD_VIDEOS).

**Campos:**

- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum ad videos to return in this page.
- `Title` (`string`) — tag ``json:"title,omitzero"``: Title: Optional video title to use in Meta's video-name filter.
- `Cursor` (`string`) — tag ``json:"cursor,omitzero"``: Cursor: Opaque next_cursor from a previous call.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Video fields to return.
- `MaxWidth` (`*int64`) — tag ``json:"max_width,omitzero"``: MaxWidth: Optional maximum video width in pixels.
- `MinWidth` (`*int64`) — tag ``json:"min_width,omitzero"``: MinWidth: Optional minimum video width in pixels.
- `MaxHeight` (`*int64`) — tag ``json:"max_height,omitzero"``: MaxHeight: Optional maximum video height in pixels.
- `MaxLength` (`*int64`) — tag ``json:"max_length,omitzero"``: MaxLength: Optional maximum video duration for the filter.
- `MinHeight` (`*int64`) — tag ``json:"min_height,omitzero"``: MinHeight: Optional minimum video height in pixels.
- `MinLength` (`*int64`) — tag ``json:"min_length,omitzero"``: MinLength: Optional minimum video duration for the filter.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ad account ID, with or without the act_ prefix.
- `MaxAspectRatio` (`*float64`) — tag ``json:"max_aspect_ratio,omitzero"``: MaxAspectRatio: Optional maximum video width-to-height ratio.
- `MinAspectRatio` (`*float64`) — tag ``json:"min_aspect_ratio,omitzero"``: MinAspectRatio: Optional minimum video width-to-height ratio.
- `IncludeTotalCount` (`*bool`) — tag ``json:"include_total_count,omitzero"``: IncludeTotalCount: Set true to ask Meta for the total matching video count.

#### `type ListAdsParams` (struct)

```go
type ListAdsParams struct {
	// Limit: Maximum number of ads to return per page (default 25, max 100).
	Limit *int64 `json:"limit,omitzero"`
	// Fields: Comma-separated list of fields to return.
	Fields string `json:"fields,omitzero"`
	// AdAccountID: The ad account ID (with or without 'act_' prefix, e.g., 'act_123456789' or '123456789').
	AdAccountID string `json:"ad_account_id"`
}
```

ListAdsParams holds input parameters for [Client.ListAds] (METAADS_LIST_ADS).

**Campos:**

- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of ads to return per page (default 25, max 100).
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated list of fields to return.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: The ad account ID (with or without 'act_' prefix, e.g., 'act_123456789' or '123456789').

#### `type ListAgenciesParams` (struct)

```go
type ListAgenciesParams struct {
	// ID: The ID of the Business or Ad Account to fetch agencies from.
	ID string `json:"id"`
	// Limit: Maximum number of agencies to return (default 25).
	Limit *int64 `json:"limit,omitzero"`
	// Fields: Comma-separated list of fields to retrieve for each agency.
	Fields string `json:"fields,omitzero"`
}
```

ListAgenciesParams holds input parameters for [Client.ListAgencies] (METAADS_LIST_AGENCIES).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: The ID of the Business or Ad Account to fetch agencies from.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of agencies to return (default 25).
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated list of fields to retrieve for each agency.

#### `type ListAssignedPagesParams` (struct)

```go
type ListAssignedPagesParams struct {
	// BusinessUserID: The ID of the business user.
	BusinessUserID string `json:"business_user_id"`
}
```

ListAssignedPagesParams holds input parameters for [Client.ListAssignedPages] (METAADS_LIST_ASSIGNED_PAGES).

**Campos:**

- `BusinessUserID` (`string`) — tag ``json:"business_user_id"``: BusinessUserID: The ID of the business user.

#### `type ListAssignedUsersParams` (struct)

```go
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
```

ListAssignedUsersParams holds input parameters for [Client.ListAssignedUsers] (METAADS_LIST_ASSIGNED_USERS).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: The ID of the Page or Ad Account to list assigned users for.
- `After` (`string`) — tag ``json:"after,omitzero"``: After: Cursor for forward pagination.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of results to return per page.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Cursor for backward pagination.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated list of fields to retrieve for each assigned user.
- `Business` (`string`) — tag ``json:"business"``: Business: Business ID to filter assigned users by business context.

#### `type ListBusinessAdAccountsParams` (struct)

```go
type ListBusinessAdAccountsParams struct {
	// Limit: Maximum number of ad accounts to return (default 25).
	Limit *int64 `json:"limit,omitzero"`
	// Fields: Comma-separated list of fields to retrieve.
	Fields string `json:"fields,omitzero"`
	// BusinessID: The ID of the business to retrieve owned ad accounts for.
	BusinessID string `json:"business_id"`
}
```

ListBusinessAdAccountsParams holds input parameters for [Client.ListBusinessAdAccounts] (METAADS_LIST_BUSINESS_AD_ACCOUNTS).

**Campos:**

- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of ad accounts to return (default 25).
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated list of fields to retrieve.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: The ID of the business to retrieve owned ad accounts for.

#### `type ListBusinessAssetGroupsParams` (struct)

```go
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
```

ListBusinessAssetGroupsParams holds input parameters for [Client.ListBusinessAssetGroups] (METAADS_LIST_BUSINESS_ASSET_GROUPS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Numeric ID of the business.

#### `type ListBusinessClientPixelsParams` (struct)

```go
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
```

ListBusinessClientPixelsParams holds input parameters for [Client.ListBusinessClientPixels] (METAADS_LIST_BUSINESS_CLIENT_PIXELS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Numeric ID of the business.

#### `type ListBusinessClientProductCatalogsParams` (struct)

```go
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
```

ListBusinessClientProductCatalogsParams holds input parameters for [Client.ListBusinessClientProductCatalogs] (METAADS_LIST_BUSINESS_CLIENT_PRODUCT_CATALOGS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Numeric ID of the business.

#### `type ListBusinessClientWhatsAppBusinessAccountsParams` (struct)

```go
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
```

ListBusinessClientWhatsAppBusinessAccountsParams holds input parameters for [Client.ListBusinessClientWhatsAppBusinessAccounts] (METAADS_LIST_BUSINESS_CLIENT_WHATSAPP_BUSINESS_ACCOUNTS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return, as a list or comma-separated string; omitted leaves Meta's default projection unchanged.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Numeric ID of the business.

#### `type ListBusinessEventSourceGroupsParams` (struct)

```go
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
```

ListBusinessEventSourceGroupsParams holds input parameters for [Client.ListBusinessEventSourceGroups] (METAADS_LIST_BUSINESS_EVENT_SOURCE_GROUPS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Numeric ID of the business.

#### `type ListBusinessInstagramAccountsParams` (struct)

```go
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
```

ListBusinessInstagramAccountsParams holds input parameters for [Client.ListBusinessInstagramAccounts] (METAADS_LIST_BUSINESS_INSTAGRAM_ACCOUNTS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Numeric ID of the business.

#### `type ListBusinessInstagramBusinessAccountsParams` (struct)

```go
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
```

ListBusinessInstagramBusinessAccountsParams holds input parameters for [Client.ListBusinessInstagramBusinessAccounts] (METAADS_LIST_BUSINESS_INSTAGRAM_BUSINESS_ACCOUNTS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Numeric ID of the business.

#### `type ListBusinessInvoicesParams` (struct)

```go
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
```

ListBusinessInvoicesParams holds input parameters for [Client.ListBusinessInvoices] (METAADS_LIST_BUSINESS_INVOICES).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: ID of the business to retrieve invoices for.
- `Type` (`string`) — tag ``json:"type,omitzero"``: Type: Type of invoice from OmegaCustomerTrx.Type enum.
- `After` (`string`) — tag ``json:"after,omitzero"``: After: Cursor for forward pagination.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of results to return per page.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Cursor for backward pagination.
- `RootID` (`string`) — tag ``json:"root_id,omitzero"``: RootID: Root ID for filtering invoices.
- `EndDate` (`string`) — tag ``json:"end_date,omitzero"``: EndDate: End date for filtering invoices (YYYY-MM-DD format).
- `InvoiceID` (`string`) — tag ``json:"invoice_id,omitzero"``: InvoiceID: Specific invoice ID to retrieve.
- `StartDate` (`string`) — tag ``json:"start_date,omitzero"``: StartDate: Start date for filtering invoices (YYYY-MM-DD format).
- `IssueEndDate` (`string`) — tag ``json:"issue_end_date,omitzero"``: IssueEndDate: Issue end date for filtering invoices (YYYY-MM-DD format).
- `IssueStartDate` (`string`) — tag ``json:"issue_start_date,omitzero"``: IssueStartDate: Issue start date for filtering invoices (YYYY-MM-DD format).

#### `type ListBusinessOwnedInstagramAccountsParams` (struct)

```go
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
```

ListBusinessOwnedInstagramAccountsParams holds input parameters for [Client.ListBusinessOwnedInstagramAccounts] (METAADS_LIST_BUSINESS_OWNED_INSTAGRAM_ACCOUNTS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return, as a list or comma-separated string; omitted leaves Meta's default projection unchanged.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Numeric ID of the business.

#### `type ListBusinessOwnedPixelsParams` (struct)

```go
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
```

ListBusinessOwnedPixelsParams holds input parameters for [Client.ListBusinessOwnedPixels] (METAADS_LIST_BUSINESS_OWNED_PIXELS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return, as a list or comma-separated string; omitted leaves Meta's default projection unchanged.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Numeric ID of the business.

#### `type ListBusinessOwnedWhatsAppBusinessAccountsParams` (struct)

```go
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
```

ListBusinessOwnedWhatsAppBusinessAccountsParams holds input parameters for [Client.ListBusinessOwnedWhatsAppBusinessAccounts] (METAADS_LIST_BUSINESS_OWNED_WHATSAPP_BUSINESS_ACCOUNTS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return, as a list or comma-separated string; omitted leaves Meta's default projection unchanged.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Numeric ID of the business.

#### `type ListBusinessPixelsParams` (struct)

```go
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
```

ListBusinessPixelsParams holds input parameters for [Client.ListBusinessPixels] (METAADS_LIST_BUSINESS_PIXELS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `SortBy` (`string`) — tag ``json:"sort_by,omitzero"``: SortBy: Optional Pixel ordering: NAME for name order or LAST_FIRED_TIME for last event activity.
- `IDFilter` (`string`) — tag ``json:"id_filter,omitzero"``: IDFilter: Retrieve a list of matching pixels based on the pixel ID.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Numeric ID of the business.
- `NameFilter` (`string`) — tag ``json:"name_filter,omitzero"``: NameFilter: Retrieve a list of matching pixels based on the pixel name.

#### `type ListBusinessUsersParams` (struct)

```go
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
```

ListBusinessUsersParams holds input parameters for [Client.ListBusinessUsers] (METAADS_LIST_BUSINESS_USERS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from a previous response's paging.cursors.after value.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of business users to return in this page.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated BusinessUser fields to return.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Business Manager ID whose active human users should be listed.

#### `type ListBusinessWhatsAppCertificationsParams` (struct)

```go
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
```

ListBusinessWhatsAppCertificationsParams holds input parameters for [Client.ListBusinessWhatsAppCertifications] (METAADS_LIST_BUSINESS_WHATSAPP_CERTIFICATIONS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return, as a list or comma-separated string; omitted leaves Meta's default projection unchanged.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Numeric ID of the business.
- `EndBusinessID` (`string`) — tag ``json:"end_business_id,omitzero"``: EndBusinessID: Numeric ID of the end client business whose WhatsApp certification submissions to retrieve.

#### `type ListBusinessesParams` (struct)

```go
type ListBusinessesParams struct {
	// After: Pagination cursor.
	After string `json:"after,omitzero"`
	// Limit: Maximum number of businesses to return per page (default 25).
	Limit *int64 `json:"limit,omitzero"`
	// Fields: Comma-separated list of fields to retrieve for each business.
	Fields string `json:"fields,omitzero"`
}
```

ListBusinessesParams holds input parameters for [Client.ListBusinesses] (METAADS_LIST_BUSINESSES).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Pagination cursor.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of businesses to return per page (default 25).
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated list of fields to retrieve for each business.

#### `type ListCampaignsParams` (struct)

```go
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
```

ListCampaignsParams holds input parameters for [Client.ListCampaigns] (METAADS_LIST_CAMPAIGNS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from paging.cursors.after in a previous response.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of campaigns to return on this page.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Campaign fields to return.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Ad account ID, with or without the 'act_' prefix.
- `EffectiveStatus` (`[]string`) — tag ``json:"effective_status,omitzero"``: EffectiveStatus: Return campaigns matching any supplied effective status.

#### `type ListCatalogProductFeedsParams` (struct)

```go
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
```

ListCatalogProductFeedsParams holds input parameters for [Client.ListCatalogProductFeeds] (METAADS_LIST_CATALOG_PRODUCT_FEEDS).

**Campos:**

- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum product feeds to return in this page (1-100).
- `Cursor` (`string`) — tag ``json:"cursor,omitzero"``: Cursor: Opaque next_cursor from a previous call.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Product-feed fields to return.
- `CatalogID` (`string`) — tag ``json:"catalog_id"``: CatalogID: Numeric ID of the Meta product catalog whose product feeds to list.

#### `type ListCatalogProductSetsParams` (struct)

```go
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
```

ListCatalogProductSetsParams holds input parameters for [Client.ListCatalogProductSets] (METAADS_LIST_CATALOG_PRODUCT_SETS).

**Campos:**

- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum product sets to return in this page (1-100).
- `Cursor` (`string`) — tag ``json:"cursor,omitzero"``: Cursor: Opaque next_cursor from a previous call.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Product-set fields to return.
- `ParentID` (`string`) — tag ``json:"parent_id,omitzero"``: ParentID: Return direct children of this numeric product-set ID.
- `CatalogID` (`string`) — tag ``json:"catalog_id"``: CatalogID: Numeric ID of the Meta product catalog whose product sets to list.
- `AncestorID` (`string`) — tag ``json:"ancestor_id,omitzero"``: AncestorID: Return descendants of this numeric product-set ID.
- `RetailerID` (`string`) — tag ``json:"retailer_id,omitzero"``: RetailerID: Filter product sets by their retailer identifier.
- `HasChildren` (`*bool`) — tag ``json:"has_children,omitzero"``: HasChildren: Filter by whether product sets have child sets.

#### `type ListCatalogProductsParams` (struct)

```go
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
```

ListCatalogProductsParams holds input parameters for [Client.ListCatalogProducts] (METAADS_LIST_CATALOG_PRODUCTS).

**Campos:**

- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum products to return in this page (1-500).
- `Cursor` (`string`) — tag ``json:"cursor,omitzero"``: Cursor: Opaque next_cursor from a previous call.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Product fields to return.
- `Filter` (`json.RawMessage`) — tag ``json:"filter,omitzero"``: Filter: Meta Product Catalog filter object, encoded as JSON on the wire.
- `Summary` (`*bool`) — tag ``json:"summary,omitzero"``: Summary: Whether Meta should include collection summary metadata.
- `CatalogID` (`string`) — tag ``json:"catalog_id"``: CatalogID: Numeric Meta product catalog ID.
- `ErrorType` (`string`) — tag ``json:"error_type,omitzero"``: ErrorType: Provider-defined catalog error code used to filter products.
- `ErrorPriority` (`string`) — tag ``json:"error_priority,omitzero"``: ErrorPriority: Return products associated with catalog errors of this priority.
- `BulkPagination` (`*bool`) — tag ``json:"bulk_pagination,omitzero"``: BulkPagination: Whether Meta should use bulk pagination for the product collection.
- `ReturnOnlyApprovedProducts` (`*bool`) — tag ``json:"return_only_approved_products,omitzero"``: ReturnOnlyApprovedProducts: Whether to return only products approved by Meta.

#### `type ListClientAdAccountsParams` (struct)

```go
type ListClientAdAccountsParams struct {
	// Limit: Maximum number of ad accounts to return (default 25).
	Limit *int64 `json:"limit,omitzero"`
	// Fields: Comma-separated list of fields to retrieve.
	Fields string `json:"fields,omitzero"`
	// BusinessID: The business ID to fetch client ad accounts from.
	BusinessID string `json:"business_id"`
}
```

ListClientAdAccountsParams holds input parameters for [Client.ListClientAdAccounts] (METAADS_LIST_CLIENT_AD_ACCOUNTS).

**Campos:**

- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of ad accounts to return (default 25).
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated list of fields to retrieve.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: The business ID to fetch client ad accounts from.

#### `type ListClientAppsParams` (struct)

```go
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
```

ListClientAppsParams holds input parameters for [Client.ListClientApps] (METAADS_LIST_CLIENT_APPS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Cursor for forward pagination.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of results to return per page.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Cursor for backward pagination.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: The ID of the Business object.

#### `type ListClientInstagramAssetsParams` (struct)

```go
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
```

ListClientInstagramAssetsParams holds input parameters for [Client.ListClientInstagramAssets] (METAADS_LIST_CLIENT_INSTAGRAM_ASSETS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Cursor for pagination.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of Instagram assets to return per page (default 25).
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated list of fields to retrieve for each Instagram asset.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: The business ID whose client Instagram assets to retrieve.

#### `type ListClientOffsiteSignalContainersParams` (struct)

```go
type ListClientOffsiteSignalContainersParams struct {
	// ID: Business ID - The ID of the business to query for client offsite signal container business objects.
	ID string `json:"id"`
	// Limit: Maximum number of client offsite signal container business objects to return (default 25).
	Limit *int64 `json:"limit,omitzero"`
	// Fields: Comma-separated list of fields to retrieve from the client offsite signal container business objects.
	Fields string `json:"fields,omitzero"`
}
```

ListClientOffsiteSignalContainersParams holds input parameters for [Client.ListClientOffsiteSignalContainers] (METAADS_LIST_CLIENT_OFFSITE_SIGNAL_CONTAINERS).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: Business ID - The ID of the business to query for client offsite signal container business objects.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of client offsite signal container business objects to return (default 25).
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated list of fields to retrieve from the client offsite signal container business objects.

#### `type ListClientPagesParams` (struct)

```go
type ListClientPagesParams struct {
	// ID: The ID of the business to retrieve client pages for.
	ID string `json:"id"`
	// Limit: Maximum number of client pages to return per request.
	Limit *int64 `json:"limit,omitzero"`
	// Fields: List of fields to retrieve for each client page.
	Fields string `json:"fields,omitzero"`
}
```

ListClientPagesParams holds input parameters for [Client.ListClientPages] (METAADS_LIST_CLIENT_PAGES).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: The ID of the business to retrieve client pages for.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of client pages to return per request.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: List of fields to retrieve for each client page.

#### `type ListClientsParams` (struct)

```go
type ListClientsParams struct {
	// ID: Business Manager ID to fetch client businesses from.
	ID string `json:"id"`
	// Limit: Maximum number of client businesses to return (default 25).
	Limit *int64 `json:"limit,omitzero"`
	// Fields: Comma-separated list of fields to retrieve for each client business.
	Fields string `json:"fields,omitzero"`
}
```

ListClientsParams holds input parameters for [Client.ListClients] (METAADS_LIST_CLIENTS).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: Business Manager ID to fetch client businesses from.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of client businesses to return (default 25).
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated list of fields to retrieve for each client business.

#### `type ListCollaborativeAdsCollaborationRequestsParams` (struct)

```go
type ListCollaborativeAdsCollaborationRequestsParams struct {
	// ID: The Business ID to retrieve collaborative ads collaboration requests for.
	ID string `json:"id"`
	// Limit: Maximum number of collaboration requests to return per page (default 25).
	Limit *int64 `json:"limit,omitzero"`
	// Fields: Comma-separated list of fields to retrieve for each collaboration request.
	Fields string `json:"fields,omitzero"`
}
```

ListCollaborativeAdsCollaborationRequestsParams holds input parameters for [Client.ListCollaborativeAdsCollaborationRequests] (METAADS_LIST_COLLABORATIVE_ADS_COLLABORATION_REQUESTS).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: The Business ID to retrieve collaborative ads collaboration requests for.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of collaboration requests to return per page (default 25).
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated list of fields to retrieve for each collaboration request.

#### `type ListCollaborativeAdsSuggestedPartnersParams` (struct)

```go
type ListCollaborativeAdsSuggestedPartnersParams struct {
	// Limit: Maximum number of suggested partners to return (default 25).
	Limit *int64 `json:"limit,omitzero"`
	// Fields: Comma-separated list of fields to retrieve for each suggested partner.
	Fields string `json:"fields,omitzero"`
	// BusinessID: Business ID to retrieve collaborative ads suggested partners for.
	BusinessID string `json:"business_id"`
}
```

ListCollaborativeAdsSuggestedPartnersParams holds input parameters for [Client.ListCollaborativeAdsSuggestedPartners] (METAADS_LIST_COLLABORATIVE_ADS_SUGGESTED_PARTNERS).

**Campos:**

- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of suggested partners to return (default 25).
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated list of fields to retrieve for each suggested partner.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Business ID to retrieve collaborative ads suggested partners for.

#### `type ListCommentsParams` (struct)

```go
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
```

ListCommentsParams holds input parameters for [Client.ListComments] (METAADS_LIST_COMMENTS).

**Campos:**

- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum comments to return in this page (1-100).
- `Order` (`string`) — tag ``json:"order,omitzero"``: Order: Order in which Meta returns comments.
- `Cursor` (`string`) — tag ``json:"cursor,omitzero"``: Cursor: Opaque next_cursor from a previous call.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comment fields to return.
- `Filter` (`string`) — tag ``json:"filter,omitzero"``: Filter: Comment level filter.
- `ObjectID` (`string`) — tag ``json:"object_id"``: ObjectID: Graph ID of a Page-owned post, photo, video, comment, or comment reply whose comments edge is readable.

#### `type ListCustomAudienceAdAccountsParams` (struct)

```go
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
```

ListCustomAudienceAdAccountsParams holds input parameters for [Client.ListCustomAudienceAdAccounts] (METAADS_LIST_CUSTOM_AUDIENCE_AD_ACCOUNTS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `Permissions` (`string`) — tag ``json:"permissions,omitzero"``: Permissions: Optional permission filter for the shared ad account IDs.
- `CustomAudienceID` (`string`) — tag ``json:"custom_audience_id"``: CustomAudienceID: Numeric ID of the custom audience.

#### `type ListCustomAudiencesParams` (struct)

```go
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
```

ListCustomAudiencesParams holds input parameters for [Client.ListCustomAudiences] (METAADS_LIST_CUSTOM_AUDIENCES).

**Campos:**

- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum custom audiences to return in this page (1-100).
- `Cursor` (`string`) — tag ``json:"cursor,omitzero"``: Cursor: Opaque next_cursor from a previous call.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Custom-audience fields to return.
- `PixelID` (`string`) — tag ``json:"pixel_id,omitzero"``: PixelID: Return custom audiences associated with this Pixel ID.
- `BusinessID` (`string`) — tag ``json:"business_id,omitzero"``: BusinessID: Return audiences associated with this Meta business ID.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ad account ID, with or without the act_ prefix.
- `FetchPrimaryAudience` (`*bool`) — tag ``json:"fetch_primary_audience,omitzero"``: FetchPrimaryAudience: Whether Meta should include each audience's primary audience data.

#### `type ListCustomConversionsParams` (struct)

```go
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
```

ListCustomConversionsParams holds input parameters for [Client.ListCustomConversions] (METAADS_LIST_CUSTOM_CONVERSIONS).

**Campos:**

- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum custom conversions to return in this page.
- `Cursor` (`string`) — tag ``json:"cursor,omitzero"``: Cursor: Opaque next_cursor from a previous call.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Custom-conversion fields to return.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ad account ID, with or without the act_ prefix.

#### `type ListGoverningAdRulesParams` (struct)

```go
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
```

ListGoverningAdRulesParams holds input parameters for [Client.ListGoverningAdRules] (METAADS_LIST_GOVERNING_AD_RULES).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return as a list or comma-separated string; omitted leaves Meta's default projection unchanged.
- `ObjectID` (`string`) — tag ``json:"object_id"``: ObjectID: Numeric ID of the ad, ad set, or campaign whose governing automation rules to list.
- `PassEvaluation` (`*bool`) — tag ``json:"pass_evaluation,omitzero"``: PassEvaluation: Filter to rules for which the ad, ad set, or campaign would evaluate to this boolean value; omit to return rules regardless of evaluation.

#### `type ListInitiatedAudienceSharingRequestsParams` (struct)

```go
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
```

ListInitiatedAudienceSharingRequestsParams holds input parameters for [Client.ListInitiatedAudienceSharingRequests] (METAADS_LIST_INITIATED_AUDIENCE_SHARING_REQUESTS).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: Business ID to retrieve initiated audience sharing requests for.
- `After` (`string`) — tag ``json:"after,omitzero"``: After: Cursor for pagination - use the 'after' cursor from the previous response to fetch the next page.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of sharing requests to return per page (default 25).
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated list of fields to retrieve for each sharing request.

#### `type ListLeadsParams` (struct)

```go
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
```

ListLeadsParams holds input parameters for [Client.ListLeads] (METAADS_LIST_LEADS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque paging cursor from paging.cursors.after in a previous response.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of leads to return in this page.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Lead fields to return.
- `SourceObjectID` (`string`) — tag ``json:"source_object_id"``: SourceObjectID: ID of the Meta Ad or Leadgen Form whose leads should be listed.

#### `type ListManagedPartnerAdsFundingSourceDetailsParams` (struct)

```go
type ListManagedPartnerAdsFundingSourceDetailsParams struct {
	// ID: Business ID - The ID of the business to retrieve managed partner ads funding source details for.
	ID string `json:"id"`
	// Limit: Maximum number of results to return per request (default 25).
	Limit *int64 `json:"limit,omitzero"`
}
```

ListManagedPartnerAdsFundingSourceDetailsParams holds input parameters for [Client.ListManagedPartnerAdsFundingSourceDetails] (METAADS_LIST_MANAGED_PARTNER_ADS_FUNDING_SOURCE_DETAILS).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: Business ID - The ID of the business to retrieve managed partner ads funding source details for.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of results to return per request (default 25).

#### `type ListOwnedAppsParams` (struct)

```go
type ListOwnedAppsParams struct {
	// Limit: Maximum number of owned apps to return (default 25).
	Limit *int64 `json:"limit,omitzero"`
	// Fields: Comma-separated list of fields to retrieve.
	Fields string `json:"fields,omitzero"`
	// BusinessID: The ID of the business to retrieve owned apps for.
	BusinessID string `json:"business_id"`
}
```

ListOwnedAppsParams holds input parameters for [Client.ListOwnedApps] (METAADS_LIST_OWNED_APPS).

**Campos:**

- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of owned apps to return (default 25).
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated list of fields to retrieve.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: The ID of the business to retrieve owned apps for.

#### `type ListOwnedBusinessesParams` (struct)

```go
type ListOwnedBusinessesParams struct {
	// Limit: Maximum number of owned businesses to return (default 25).
	Limit *int64 `json:"limit,omitzero"`
	// Fields: Comma-separated list of fields to retrieve for each owned business.
	Fields string `json:"fields,omitzero"`
	// BusinessID: The ID of the parent Business Manager to retrieve owned businesses from.
	BusinessID string `json:"business_id"`
}
```

ListOwnedBusinessesParams holds input parameters for [Client.ListOwnedBusinesses] (METAADS_LIST_OWNED_BUSINESSES).

**Campos:**

- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of owned businesses to return (default 25).
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated list of fields to retrieve for each owned business.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: The ID of the parent Business Manager to retrieve owned businesses from.

#### `type ListOwnedInstagramAssetsParams` (struct)

```go
type ListOwnedInstagramAssetsParams struct {
	// Limit: Maximum number of Instagram assets to return (default 25).
	Limit *int64 `json:"limit,omitzero"`
	// Fields: Comma-separated list of fields to return for each Instagram asset (e.g., id,username).
	Fields string `json:"fields,omitzero"`
	// BusinessID: Business ID - can be obtained from /me/businesses endpoint.
	BusinessID string `json:"business_id"`
}
```

ListOwnedInstagramAssetsParams holds input parameters for [Client.ListOwnedInstagramAssets] (METAADS_LIST_OWNED_INSTAGRAM_ASSETS).

**Campos:**

- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of Instagram assets to return (default 25).
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated list of fields to return for each Instagram asset (e.g., id,username).
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Business ID - can be obtained from /me/businesses endpoint.

#### `type ListOwnedOffsiteSignalObjectsParams` (struct)

```go
type ListOwnedOffsiteSignalObjectsParams struct {
	// ID: Business ID - The ID of the business to query for owned offsite signal container business objects.
	ID string `json:"id"`
	// Limit: Maximum number of owned offsite signal container business objects to return (default 25).
	Limit *int64 `json:"limit,omitzero"`
	// Fields: Comma-separated list of fields to retrieve from the owned offsite signal container business objects.
	Fields string `json:"fields,omitzero"`
}
```

ListOwnedOffsiteSignalObjectsParams holds input parameters for [Client.ListOwnedOffsiteSignalObjects] (METAADS_LIST_OWNED_OFFSITE_SIGNAL_CONTAINER_BUSINESS_OBJECTS).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: Business ID - The ID of the business to query for owned offsite signal container business objects.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of owned offsite signal container business objects to return (default 25).
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated list of fields to retrieve from the owned offsite signal container business objects.

#### `type ListOwnedPagesParams` (struct)

```go
type ListOwnedPagesParams struct {
	// Limit: Maximum number of pages to return per request (default 25).
	Limit *int64 `json:"limit,omitzero"`
	// Fields: Comma-separated list of Page fields to return.
	Fields string `json:"fields,omitzero"`
	// BusinessID: The ID of the Business Manager to list owned pages for.
	BusinessID string `json:"business_id"`
}
```

ListOwnedPagesParams holds input parameters for [Client.ListOwnedPages] (METAADS_LIST_OWNED_PAGES).

**Campos:**

- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of pages to return per request (default 25).
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated list of Page fields to return.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: The ID of the Business Manager to list owned pages for.

#### `type ListOwnedProductCatalogsParams` (struct)

```go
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
```

ListOwnedProductCatalogsParams holds input parameters for [Client.ListOwnedProductCatalogs] (METAADS_LIST_OWNED_PRODUCT_CATALOGS).

**Campos:**

- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum product catalogs to return in this page (1-100).
- `Cursor` (`string`) — tag ``json:"cursor,omitzero"``: Cursor: Opaque next_cursor from a previous call.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Product catalog fields to return.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Numeric ID of the Meta Business Manager that owns the catalogs.

#### `type ListPendingClientAdAccountsParams` (struct)

```go
type ListPendingClientAdAccountsParams struct {
	// Limit: Maximum number of pending client ad accounts to return (default 25).
	Limit *int64 `json:"limit,omitzero"`
	// Fields: Comma-separated list of fields to retrieve.
	Fields string `json:"fields,omitzero"`
	// BusinessID: The ID of the Business Manager to retrieve pending client ad account access requests from.
	BusinessID string `json:"business_id"`
}
```

ListPendingClientAdAccountsParams holds input parameters for [Client.ListPendingClientAdAccounts] (METAADS_LIST_PENDING_CLIENT_AD_ACCOUNTS).

**Campos:**

- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of pending client ad accounts to return (default 25).
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated list of fields to retrieve.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: The ID of the Business Manager to retrieve pending client ad account access requests from.

#### `type ListPendingClientAppsParams` (struct)

```go
type ListPendingClientAppsParams struct {
	// Limit: Maximum number of pending client apps to return (default 25).
	Limit *int64 `json:"limit,omitzero"`
	// Fields: Comma-separated list of fields to retrieve for each pending client app.
	Fields string `json:"fields,omitzero"`
	// BusinessID: The Business ID to retrieve pending client apps for.
	BusinessID string `json:"business_id"`
}
```

ListPendingClientAppsParams holds input parameters for [Client.ListPendingClientApps] (METAADS_LIST_PENDING_CLIENT_APPS).

**Campos:**

- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of pending client apps to return (default 25).
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated list of fields to retrieve for each pending client app.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: The Business ID to retrieve pending client apps for.

#### `type ListPendingClientPagesParams` (struct)

```go
type ListPendingClientPagesParams struct {
	// Limit: Maximum number of pages to return per request (default 25).
	Limit *int64 `json:"limit,omitzero"`
	// BusinessID: The Business Manager ID to retrieve pending client pages for.
	BusinessID string `json:"business_id"`
}
```

ListPendingClientPagesParams holds input parameters for [Client.ListPendingClientPages] (METAADS_LIST_PENDING_CLIENT_PAGES).

**Campos:**

- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of pages to return per request (default 25).
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: The Business Manager ID to retrieve pending client pages for.

#### `type ListPendingOffsiteSignalContainersParams` (struct)

```go
type ListPendingOffsiteSignalContainersParams struct {
	// ID: Business ID to retrieve pending shared offsite signal container business objects for.
	ID string `json:"id"`
	// Limit: Maximum number of items to return (default 25).
	Limit *int64 `json:"limit,omitzero"`
	// Fields: Comma-separated list of fields to retrieve from the pending shared offsite signal container business objects.
	Fields string `json:"fields,omitzero"`
}
```

ListPendingOffsiteSignalContainersParams holds input parameters for [Client.ListPendingOffsiteSignalContainers] (METAADS_LIST_PENDING_OFFSITE_SIGNAL_CONTAINERS).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: Business ID to retrieve pending shared offsite signal container business objects for.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of items to return (default 25).
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated list of fields to retrieve from the pending shared offsite signal container business objects.

#### `type ListPendingOwnedAdAccountsParams` (struct)

```go
type ListPendingOwnedAdAccountsParams struct {
	// Limit: Maximum number of pending ad accounts to return per page (default 25).
	Limit *int64 `json:"limit,omitzero"`
	// Fields: Comma-separated list of fields to retrieve for each pending ad account.
	Fields string `json:"fields,omitzero"`
	// BusinessID: The Business ID to retrieve pending owned ad accounts for.
	BusinessID string `json:"business_id"`
}
```

ListPendingOwnedAdAccountsParams holds input parameters for [Client.ListPendingOwnedAdAccounts] (METAADS_LIST_PENDING_OWNED_AD_ACCOUNTS).

**Campos:**

- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of pending ad accounts to return per page (default 25).
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated list of fields to retrieve for each pending ad account.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: The Business ID to retrieve pending owned ad accounts for.

#### `type ListPendingOwnedPagesParams` (struct)

```go
type ListPendingOwnedPagesParams struct {
	// Limit: Maximum number of pages to return per request (default 25).
	Limit *int64 `json:"limit,omitzero"`
	// Fields: Comma-separated list of Page fields to return.
	Fields string `json:"fields,omitzero"`
	// BusinessID: The ID of the Business Manager to list pending owned pages for.
	BusinessID string `json:"business_id"`
}
```

ListPendingOwnedPagesParams holds input parameters for [Client.ListPendingOwnedPages] (METAADS_LIST_PENDING_OWNED_PAGES).

**Campos:**

- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of pages to return per request (default 25).
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated list of Page fields to return.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: The ID of the Business Manager to list pending owned pages for.

#### `type ListPendingUsersParams` (struct)

```go
type ListPendingUsersParams struct {
	// ID: The Business Manager ID to retrieve pending users from.
	ID string `json:"id"`
	// Limit: Maximum number of pending users to return per request (default 25).
	Limit *int64 `json:"limit,omitzero"`
	// Fields: Comma-separated list of fields to return.
	Fields string `json:"fields,omitzero"`
}
```

ListPendingUsersParams holds input parameters for [Client.ListPendingUsers] (METAADS_LIST_PENDING_USERS).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: The Business Manager ID to retrieve pending users from.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of pending users to return per request (default 25).
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated list of fields to return.

#### `type ListPixelAdAccountsParams` (struct)

```go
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
```

ListPixelAdAccountsParams holds input parameters for [Client.ListPixelAdAccounts] (METAADS_LIST_PIXEL_AD_ACCOUNTS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `Business` (`string`) — tag ``json:"business"``: Business: Numeric business ID whose ad accounts linked to the Pixel are listed.
- `AdsPixelID` (`string`) — tag ``json:"ads_pixel_id"``: AdsPixelID: Numeric ID of the pixel.

#### `type ListPixelSharedAccountsParams` (struct)

```go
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
```

ListPixelSharedAccountsParams holds input parameters for [Client.ListPixelSharedAccounts] (METAADS_LIST_PIXEL_SHARED_ACCOUNTS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `Business` (`string`) — tag ``json:"business"``: Business: ID of the business whose ad accounts the pixel was shared.
- `AdsPixelID` (`string`) — tag ``json:"ads_pixel_id"``: AdsPixelID: Numeric ID of the pixel.

#### `type ListPixelSharedAgenciesParams` (struct)

```go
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
```

ListPixelSharedAgenciesParams holds input parameters for [Client.ListPixelSharedAgencies] (METAADS_LIST_PIXEL_SHARED_AGENCIES).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `AdsPixelID` (`string`) — tag ``json:"ads_pixel_id"``: AdsPixelID: Numeric ID of the pixel.

#### `type ListPromotablePagesParams` (struct)

```go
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
```

ListPromotablePagesParams holds input parameters for [Client.ListPromotablePages] (METAADS_LIST_PROMOTABLE_PAGES).

**Campos:**

- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum promotable Pages to return in this page.
- `Cursor` (`string`) — tag ``json:"cursor,omitzero"``: Cursor: Opaque next_cursor from a previous call.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Page fields to return.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ad account ID, with or without the act_ prefix.

#### `type ListReceivedAudienceSharingRequestsParams` (struct)

```go
type ListReceivedAudienceSharingRequestsParams struct {
	// ID: The Business ID to retrieve received audience sharing requests for.
	ID string `json:"id"`
	// Limit: Maximum number of audience sharing requests to return (default 25).
	Limit *int64 `json:"limit,omitzero"`
}
```

ListReceivedAudienceSharingRequestsParams holds input parameters for [Client.ListReceivedAudienceSharingRequests] (METAADS_LIST_RECEIVED_AUDIENCE_SHARING_REQUESTS).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: The Business ID to retrieve received audience sharing requests for.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of audience sharing requests to return (default 25).

#### `type ListSubscribedAppsParams` (struct)

```go
type ListSubscribedAppsParams struct {
	// Limit: Maximum subscribed applications to return in this page.
	Limit *int64 `json:"limit,omitzero"`
	// Cursor: Opaque next_cursor from a previous call.
	Cursor string `json:"cursor,omitzero"`
	// AdAccountID: Numeric ad account ID, with or without the act_ prefix.
	AdAccountID string `json:"ad_account_id"`
}
```

ListSubscribedAppsParams holds input parameters for [Client.ListSubscribedApps] (METAADS_LIST_SUBSCRIBED_APPS).

**Campos:**

- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum subscribed applications to return in this page.
- `Cursor` (`string`) — tag ``json:"cursor,omitzero"``: Cursor: Opaque next_cursor from a previous call.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ad account ID, with or without the act_ prefix.

#### `type ListSystemUsersParams` (struct)

```go
type ListSystemUsersParams struct {
	// Limit: Maximum number of system users to return per page (default 25).
	Limit *int64 `json:"limit,omitzero"`
	// Fields: Comma-separated list of fields to retrieve for each system user.
	Fields string `json:"fields,omitzero"`
	// BusinessID: The ID of the business to retrieve system users for.
	BusinessID string `json:"business_id"`
}
```

ListSystemUsersParams holds input parameters for [Client.ListSystemUsers] (METAADS_LIST_SYSTEM_USERS).

**Campos:**

- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of system users to return per page (default 25).
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Comma-separated list of fields to retrieve for each system user.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: The ID of the business to retrieve system users for.

#### `type ListTargetingSearchParams` (struct)

```go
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
```

ListTargetingSearchParams holds input parameters for [Client.ListTargetingSearch] (METAADS_LIST_TARGETING_SEARCH).

**Campos:**

- `Q` (`string`) — tag ``json:"q"``: Q: The search query string to find current targeting options.
- `Type` (`string`) — tag ``json:"type"``: Type: The targeting search type to query.
- `Class` (`string`) — tag ``json:"class,omitzero"``: Class: The demographic class for refined searches.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of results to return.
- `LocationTypes` (`[]string`) — tag ``json:"location_types,omitzero"``: LocationTypes: For geolocation searches (type='adgeolocation'), specify location types to filter results.

#### `type ListTargetingSuggestionsParams` (struct)

```go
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
```

ListTargetingSuggestionsParams holds input parameters for [Client.ListTargetingSuggestions] (METAADS_LIST_TARGETING_SUGGESTIONS).

**Campos:**

- `Mode` (`string`) — tag ``json:"mode,omitzero"``: Mode: Meta SDK suggestion mode controlling how seed entries are expanded.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of related targeting suggestions to return.
- `Objects` (`json.RawMessage`) — tag ``json:"objects,omitzero"``: Objects: Provider-native Meta object context.
- `AppStore` (`string`) — tag ``json:"app_store,omitzero"``: AppStore: Meta app store used to contextualize app-related suggestions.
- `Countries` (`[]string`) — tag ``json:"countries,omitzero"``: Countries: Country codes used by Meta to contextualize targeting suggestions.
- `Objective` (`string`) — tag ``json:"objective,omitzero"``: Objective: Campaign objective used by Meta to rank or filter suggestions.
- `LimitType` (`string`) — tag ``json:"limit_type,omitzero"``: LimitType: Meta targeting category to which suggestions should be limited.
- `SessionID` (`*int64`) — tag ``json:"session_id,omitzero"``: SessionID: Unsigned Meta SDK session identifier for suggestion requests.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ad account ID, with or without the act_ prefix.
- `TargetingList` (`[]json.RawMessage`) — tag ``json:"targeting_list"``: TargetingList: Provider-native seed targeting entries.
- `WhitelistedTypes` (`[]string`) — tag ``json:"whitelisted_types,omitzero"``: WhitelistedTypes: Meta SDK targeting field names allowed in the suggestions, such as interests, behaviors, or geo_locations.
- `RegulatedCountries` (`[]string`) — tag ``json:"regulated_countries,omitzero"``: RegulatedCountries: Meta regulated country codes applied to the suggestions.
- `RegulatedCategories` (`[]string`) — tag ``json:"regulated_categories,omitzero"``: RegulatedCategories: Meta regulated ad categories applied to the suggestions.

#### `type ListUserAssignedAssetsParams` (struct)

```go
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
```

ListUserAssignedAssetsParams holds input parameters for [Client.ListUserAssignedAssets] (METAADS_LIST_USER_ASSIGNED_ASSETS).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque result.paging.cursors.after; use only when paging.next exists.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque backwards pagination cursor; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields as a list or comma-separated string; omit to keep Meta's default projection.
- `UserID` (`string`) — tag ``json:"user_id"``: UserID: Numeric ID of a BusinessUser or SystemUser, not a personal user ID.
- `AssetType` (`string`) — tag ``json:"asset_type"``: AssetType: Assigned asset collection to list; selects the edge, not a wire parameter.
- `ContainedAssetID` (`string`) — tag ``json:"contained_asset_id,omitzero"``: ContainedAssetID: Filter groups containing this asset.

#### `type ListUserPermissionsParams` (struct)

```go
type ListUserPermissionsParams struct {
	// Status: Grant status to filter by.
	Status string `json:"status,omitzero"`
	// Permission: Permission name to filter by, such as ads_read.
	Permission string `json:"permission,omitzero"`
}
```

ListUserPermissionsParams holds input parameters for [Client.ListUserPermissions] (METAADS_LIST_USER_PERMISSIONS).

**Campos:**

- `Status` (`string`) — tag ``json:"status,omitzero"``: Status: Grant status to filter by.
- `Permission` (`string`) — tag ``json:"permission,omitzero"``: Permission: Permission name to filter by, such as ads_read.

#### `type ListVideoTagsParams` (struct)

```go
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
```

ListVideoTagsParams holds input parameters for [Client.ListVideoTags] (METAADS_LIST_VIDEO_TAGS).

**Campos:**

- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum video tags to return in this page (1-100).
- `Cursor` (`string`) — tag ``json:"cursor,omitzero"``: Cursor: Opaque next_cursor from a previous call.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Video-tag fields to return.
- `VideoID` (`string`) — tag ``json:"video_id"``: VideoID: Graph ID of the Video whose tags should be read.

#### `type ListVideoThumbnailsParams` (struct)

```go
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
```

ListVideoThumbnailsParams holds input parameters for [Client.ListVideoThumbnails] (METAADS_LIST_VIDEO_THUMBNAILS).

**Campos:**

- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum video thumbnails to return in this page (1-100).
- `Cursor` (`string`) — tag ``json:"cursor,omitzero"``: Cursor: Opaque next_cursor from a previous call.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Thumbnail fields to return.
- `VideoID` (`string`) — tag ``json:"video_id"``: VideoID: Numeric ID of the Meta video whose thumbnail variants should be listed.

#### `type Money` (struct)

```go
type Money struct {
	// MinorUnits is the positive integer amount in the currency's smallest
	// unit (for example, 5000 for BRL 50.00, or 2000 for JPY 2000).
	MinorUnits int64
	// Currency is the 3-letter ISO-4217 currency code (for example, "BRL",
	// "USD", or "JPY").
	Currency string
}
```

Money represents a monetary budget or bid amount in the smallest unit
(minor units) of a supported Meta Ads currency, avoiding floating-point
rounding errors.

**Campos:**

- `MinorUnits` (`int64`): MinorUnits is the positive integer amount in the currency's smallest
- `Currency` (`string`): Currency is the 3-letter ISO-4217 currency code (for example, "BRL",

**Construtores:**

```go
func NewMoney(minorUnits int64, currency string) (Money, error)
```

- **Parâmetros:** `minorUnits int64`, `currency string`
- **Retornos:** `Money`, `error`

NewMoney validates and constructs a [Money] value.

**Métodos:**

```go
func (m Money) Offset() (int64, error)
```

- **Retornos:** `int64`, `error`

Offset returns the Meta currency offset (1 or 100) for m.Currency.

```go
func (m Money) String() string
```

- **Retornos:** `string`

String formats m as a human-readable amount using integer arithmetic.

```go
func (m Money) Validate() error
```

- **Retornos:** `error`

Validate checks that m has a known Meta Ads currency and a positive amount.

#### `type Option` (named)

```go
type Option func(*Client) error
```

Option configures a Meta Ads [Client] created by [NewClient].

**Construtores:**

```go
func WithConnectedAccountID(id string) Option
```

- **Parâmetros:** `id string`
- **Retornos:** `Option`

WithConnectedAccountID sets the default Composio connected account ID
(for example, "ca_...") sent with every Meta Ads tool execution.

```go
func WithUserID(id string) Option
```

- **Parâmetros:** `id string`
- **Retornos:** `Option`

WithUserID sets the default Composio end-user ID sent with every Meta Ads
tool execution.

```go
func WithVersion(version string) Option
```

- **Parâmetros:** `version string`
- **Retornos:** `Option`

WithVersion overrides the pinned Composio Meta Ads toolkit version
(default [DefaultVersion]).

#### `type ParentObjectSummary` (struct)

```go
type ParentObjectSummary struct {
	// ID is the parent object ID.
	ID string
	// Name is the parent object name.
	Name string
	// Status is the configured parent status.
	Status string
	// EffectiveStatus is the effective delivery status.
	EffectiveStatus string
	// DailyBudget is the parent daily budget, if configured.
	DailyBudget *Money
	// LifetimeBudget is the parent lifetime budget, if configured.
	LifetimeBudget *Money
	// SpendCap is the parent spend cap (campaign only), if configured.
	SpendCap *Money
	// StartTime is the parent start time, if configured.
	StartTime string
	// EndTime is the parent end/stop time, if configured.
	EndTime string
}
```

ParentObjectSummary describes a parent campaign or ad set inspected when
previewing a standalone ad activation.

**Campos:**

- `ID` (`string`): ID is the parent object ID.
- `Name` (`string`): Name is the parent object name.
- `Status` (`string`): Status is the configured parent status.
- `EffectiveStatus` (`string`): EffectiveStatus is the effective delivery status.
- `DailyBudget` (`*Money`): DailyBudget is the parent daily budget, if configured.
- `LifetimeBudget` (`*Money`): LifetimeBudget is the parent lifetime budget, if configured.
- `SpendCap` (`*Money`): SpendCap is the parent spend cap (campaign only), if configured.
- `StartTime` (`string`): StartTime is the parent start time, if configured.
- `EndTime` (`string`): EndTime is the parent end/stop time, if configured.

#### `type PauseObjectRequest` (struct)

```go
type PauseObjectRequest struct {
	// ObjectID is the numeric ID of the campaign, ad set, or ad to pause.
	ObjectID string
}
```

PauseObjectRequest is the input for [Client.PauseObject].

**Campos:**

- `ObjectID` (`string`): ObjectID is the numeric ID of the campaign, ad set, or ad to pause.

#### `type PausedAdSetSpec` (struct)

```go
type PausedAdSetSpec struct {
	// Name is the ad set name (passed without TrimSpace).
	Name string
	// Targeting is the Meta targeting specification JSON object (required).
	Targeting json.RawMessage
	// BillingEvent is the billing event (for example, "IMPRESSIONS").
	BillingEvent string
	// OptimizationGoal is the optimization goal (for example, "LINK_CLICKS").
	OptimizationGoal string
	// BidStrategy is the optional ad set bid strategy.
	BidStrategy string
	// BidAmount is the optional bid cap in account currency minor units.
	BidAmount *Money
	// BidConstraints holds optional bid constraint JSON.
	BidConstraints json.RawMessage
	// PromotedObject holds optional promoted object JSON.
	PromotedObject json.RawMessage
	// DailyBudget is the optional ad set daily budget (mutually exclusive with LifetimeBudget).
	DailyBudget *Money
	// LifetimeBudget is the optional ad set lifetime budget (mutually exclusive with DailyBudget).
	LifetimeBudget *Money
	// StartTime is the optional ISO-8601 start timestamp.
	StartTime string
	// EndTime is the optional ISO-8601 end timestamp.
	EndTime string
}
```

PausedAdSetSpec configures the optional ad set created in PAUSED status by
[Client.CreatePausedCampaign].

**Campos:**

- `Name` (`string`): Name is the ad set name (passed without TrimSpace).
- `Targeting` (`json.RawMessage`): Targeting is the Meta targeting specification JSON object (required).
- `BillingEvent` (`string`): BillingEvent is the billing event (for example, "IMPRESSIONS").
- `OptimizationGoal` (`string`): OptimizationGoal is the optimization goal (for example, "LINK_CLICKS").
- `BidStrategy` (`string`): BidStrategy is the optional ad set bid strategy.
- `BidAmount` (`*Money`): BidAmount is the optional bid cap in account currency minor units.
- `BidConstraints` (`json.RawMessage`): BidConstraints holds optional bid constraint JSON.
- `PromotedObject` (`json.RawMessage`): PromotedObject holds optional promoted object JSON.
- `DailyBudget` (`*Money`): DailyBudget is the optional ad set daily budget (mutually exclusive with LifetimeBudget).
- `LifetimeBudget` (`*Money`): LifetimeBudget is the optional ad set lifetime budget (mutually exclusive with DailyBudget).
- `StartTime` (`string`): StartTime is the optional ISO-8601 start timestamp.
- `EndTime` (`string`): EndTime is the optional ISO-8601 end timestamp.

#### `type PausedAdSpec` (struct)

```go
type PausedAdSpec struct {
	// Name is the ad name (passed without TrimSpace).
	Name string
	// Creative is the Meta creative specification JSON object (required).
	Creative json.RawMessage
	// BidAmount is the optional ad-level bid override in account currency minor units.
	BidAmount *Money
	// TrackingSpecs holds optional tracking specification objects.
	TrackingSpecs []json.RawMessage
}
```

PausedAdSpec configures the optional ad created in PAUSED status by
[Client.CreatePausedCampaign].

**Campos:**

- `Name` (`string`): Name is the ad name (passed without TrimSpace).
- `Creative` (`json.RawMessage`): Creative is the Meta creative specification JSON object (required).
- `BidAmount` (`*Money`): BidAmount is the optional ad-level bid override in account currency minor units.
- `TrackingSpecs` (`[]json.RawMessage`): TrackingSpecs holds optional tracking specification objects.

#### `type PausedCampaignResult` (struct)

```go
type PausedCampaignResult struct {
	// AccountID is the normalized ad account ID.
	AccountID string
	// Currency is the ad account currency code.
	Currency string
	// Timezone is the ad account timezone name.
	Timezone string
	// CampaignID is the created campaign ID.
	CampaignID string
	// AdSetID is the created ad set ID, if requested.
	AdSetID string
	// AdID is the created ad ID, if requested.
	AdID string
	// Status is always "PAUSED".
	Status string
	// LogIDs records every Composio log ID produced during the call.
	LogIDs []string
	// Raw holds the last raw JSON payload returned.
	Raw json.RawMessage
	// Raws holds all raw JSON payloads returned in order.
	Raws []json.RawMessage
}
```

PausedCampaignResult holds the IDs and metadata created by
[Client.CreatePausedCampaign].

**Campos:**

- `AccountID` (`string`): AccountID is the normalized ad account ID.
- `Currency` (`string`): Currency is the ad account currency code.
- `Timezone` (`string`): Timezone is the ad account timezone name.
- `CampaignID` (`string`): CampaignID is the created campaign ID.
- `AdSetID` (`string`): AdSetID is the created ad set ID, if requested.
- `AdID` (`string`): AdID is the created ad ID, if requested.
- `Status` (`string`): Status is always "PAUSED".
- `LogIDs` (`[]string`): LogIDs records every Composio log ID produced during the call.
- `Raw` (`json.RawMessage`): Raw holds the last raw JSON payload returned.
- `Raws` (`[]json.RawMessage`): Raws holds all raw JSON payloads returned in order.

#### `type PausedCampaignSpec` (struct)

```go
type PausedCampaignSpec struct {
	// Name is the campaign name (passed without TrimSpace).
	Name string
	// Objective is the Meta campaign objective (for example, "OUTCOME_LEADS").
	Objective string
	// BidStrategy is the optional campaign bid strategy.
	BidStrategy string
	// DailyBudget is the optional daily budget (mutually exclusive with LifetimeBudget).
	DailyBudget *Money
	// LifetimeBudget is the optional lifetime budget (mutually exclusive with DailyBudget).
	LifetimeBudget *Money
	// SpecialAdCategories lists any applicable special ad categories.
	SpecialAdCategories []string
	// AdSetBudgetSharing controls ad set budget sharing when no campaign budget is set.
	AdSetBudgetSharing *bool
}
```

PausedCampaignSpec configures the campaign created in PAUSED status by
[Client.CreatePausedCampaign].

**Campos:**

- `Name` (`string`): Name is the campaign name (passed without TrimSpace).
- `Objective` (`string`): Objective is the Meta campaign objective (for example, "OUTCOME_LEADS").
- `BidStrategy` (`string`): BidStrategy is the optional campaign bid strategy.
- `DailyBudget` (`*Money`): DailyBudget is the optional daily budget (mutually exclusive with LifetimeBudget).
- `LifetimeBudget` (`*Money`): LifetimeBudget is the optional lifetime budget (mutually exclusive with DailyBudget).
- `SpecialAdCategories` (`[]string`): SpecialAdCategories lists any applicable special ad categories.
- `AdSetBudgetSharing` (`*bool`): AdSetBudgetSharing controls ad set budget sharing when no campaign budget is set.

#### `type PreviewAdCreativeParams` (struct)

```go
type PreviewAdCreativeParams struct {
	// CreativeID: ID of the ad creative to preview.
	CreativeID string `json:"creative_id"`
	// ThumbnailWidth: Width of the preview thumbnail in pixels.
	ThumbnailWidth *int64 `json:"thumbnail_width,omitzero"`
	// ThumbnailHeight: Height of the preview thumbnail in pixels.
	ThumbnailHeight *int64 `json:"thumbnail_height,omitzero"`
}
```

PreviewAdCreativeParams holds input parameters for [Client.PreviewAdCreative] (METAADS_PREVIEW_AD_CREATIVE).

**Campos:**

- `CreativeID` (`string`) — tag ``json:"creative_id"``: CreativeID: ID of the ad creative to preview.
- `ThumbnailWidth` (`*int64`) — tag ``json:"thumbnail_width,omitzero"``: ThumbnailWidth: Width of the preview thumbnail in pixels.
- `ThumbnailHeight` (`*int64`) — tag ``json:"thumbnail_height,omitzero"``: ThumbnailHeight: Height of the preview thumbnail in pixels.

#### `type ProviderError` (struct)

```go
type ProviderError struct {
	// ToolSlug is the executed Meta Ads tool slug.
	ToolSlug string
	// LogID is the Composio execution log identifier for debugging.
	LogID string
	// Message is the sanitized error message reported by the execution.
	Message string
	// Code is the upstream error code or reason extracted from the provider
	// payload when available.
	Code string
	// Status is the upstream HTTP status code when reported.
	Status int
	// Data holds the raw JSON data payload returned alongside the failure,
	// already redacted of request secrets by the Composio base client.
	Data json.RawMessage
	// Err is the underlying [*composio.ToolExecutionError].
	Err *composio.ToolExecutionError
}
```

ProviderError represents a failure that originated in the Meta Ads API
while executing a Composio Meta Ads tool. It wraps the underlying
[*composio.ToolExecutionError] (which already redacts request secrets and
personal data) and adds upstream provider fields such as Code and Status.

**Campos:**

- `ToolSlug` (`string`): ToolSlug is the executed Meta Ads tool slug.
- `LogID` (`string`): LogID is the Composio execution log identifier for debugging.
- `Message` (`string`): Message is the sanitized error message reported by the execution.
- `Code` (`string`): Code is the upstream error code or reason extracted from the provider
- `Status` (`int`): Status is the upstream HTTP status code when reported.
- `Data` (`json.RawMessage`): Data holds the raw JSON data payload returned alongside the failure,
- `Err` (`*composio.ToolExecutionError`): Err is the underlying [*composio.ToolExecutionError].

**Métodos:**

```go
func (e *ProviderError) Error() string
```

- **Retornos:** `string`

Error implements the error interface with bounded length and sanitized text.

```go
func (e *ProviderError) Is(target error) bool
```

- **Parâmetros:** `target error`
- **Retornos:** `bool`

Is reports whether target matches [ErrProviderAPI] or
[composio.ErrProviderError].

```go
func (e *ProviderError) Unwrap() error
```

- **Retornos:** `error`

Unwrap returns the underlying [*composio.ToolExecutionError] so callers can
inspect it with [errors.Is] and [errors.As].

#### `type RemoveAdAccountAgenciesParams` (struct)

```go
type RemoveAdAccountAgenciesParams struct {
	// Business: Numeric business ID of the agency whose access is removed, from data[].id in METAADS_LIST_AGENCIES for this ad account.
	Business string `json:"business"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
}
```

RemoveAdAccountAgenciesParams holds input parameters for [Client.RemoveAdAccountAgencies] (METAADS_REMOVE_AD_ACCOUNT_AGENCIES).

**Campos:**

- `Business` (`string`) — tag ``json:"business"``: Business: Numeric business ID of the agency whose access is removed, from data[].id in METAADS_LIST_AGENCIES for this ad account.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.

#### `type RemoveAdAccountAssignedUsersParams` (struct)

```go
type RemoveAdAccountAssignedUsersParams struct {
	// User: Business user id or system user id.
	User string `json:"user"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
}
```

RemoveAdAccountAssignedUsersParams holds input parameters for [Client.RemoveAdAccountAssignedUsers] (METAADS_REMOVE_AD_ACCOUNT_ASSIGNED_USERS).

**Campos:**

- `User` (`string`) — tag ``json:"user"``: User: Business user id or system user id.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.

#### `type RemoveAdAccountAudienceUsersParams` (struct)

```go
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
```

RemoveAdAccountAudienceUsersParams holds input parameters for [Client.RemoveAdAccountAudienceUsers] (METAADS_REMOVE_AD_ACCOUNT_AUDIENCE_USERS).

**Campos:**

- `Payload` (`json.RawMessage`) — tag ``json:"payload,omitzero"``: Payload: People to remove from all custom audiences in the account: an object with schema (matching key or ordered array of keys, such as EMAIL...
- `Session` (`json.RawMessage`) — tag ``json:"session,omitzero"``: Session: Optional batch tracking object: session_id (advertiser-generated integer unique within the ad account), batch_seq (1-based batch...
- `Namespace` (`string`) — tag ``json:"namespace,omitzero"``: Namespace: Optional identifier namespace string for account-wide audience removal; usually omit.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.

#### `type RemoveAdAccountSubscribedAppsParams` (struct)

```go
type RemoveAdAccountSubscribedAppsParams struct {
	// AppID: the id of app to be unsubscribed from ad account.
	AppID string `json:"app_id,omitzero"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
}
```

RemoveAdAccountSubscribedAppsParams holds input parameters for [Client.RemoveAdAccountSubscribedApps] (METAADS_REMOVE_AD_ACCOUNT_SUBSCRIBED_APPS).

**Campos:**

- `AppID` (`string`) — tag ``json:"app_id,omitzero"``: AppID: the id of app to be unsubscribed from ad account.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.

#### `type RemoveAdSetLabelsParams` (struct)

```go
type RemoveAdSetLabelsParams struct {
	// Adlabels: Label removal specifications.
	Adlabels []json.RawMessage `json:"adlabels"`
	// AdSetID: Numeric ID of the ad set.
	AdSetID string `json:"ad_set_id"`
	// ExecutionOptions: Use ["validate_only"] to validate the removal request without changing label assignments; omit to perform the removal.
	ExecutionOptions []string `json:"execution_options,omitzero"`
}
```

RemoveAdSetLabelsParams holds input parameters for [Client.RemoveAdSetLabels] (METAADS_REMOVE_AD_SET_LABELS).

**Campos:**

- `Adlabels` (`[]json.RawMessage`) — tag ``json:"adlabels"``: Adlabels: Label removal specifications.
- `AdSetID` (`string`) — tag ``json:"ad_set_id"``: AdSetID: Numeric ID of the ad set.
- `ExecutionOptions` (`[]string`) — tag ``json:"execution_options,omitzero"``: ExecutionOptions: Use ["validate_only"] to validate the removal request without changing label assignments; omit to perform the removal.

#### `type RemoveBusinessAdAccountsParams` (struct)

```go
type RemoveBusinessAdAccountsParams struct {
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
	// AdaccountID: Ad account to remove, in the form act_<AD_ACCOUNT_ID>.
	AdaccountID string `json:"adaccount_id"`
}
```

RemoveBusinessAdAccountsParams holds input parameters for [Client.RemoveBusinessAdAccounts] (METAADS_REMOVE_BUSINESS_AD_ACCOUNTS).

**Campos:**

- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Numeric ID of the business.
- `AdaccountID` (`string`) — tag ``json:"adaccount_id"``: AdaccountID: Ad account to remove, in the form act_<AD_ACCOUNT_ID>.

#### `type RemoveBusinessAgenciesParams` (struct)

```go
type RemoveBusinessAgenciesParams struct {
	// Business: The agency's business.
	Business string `json:"business"`
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
}
```

RemoveBusinessAgenciesParams holds input parameters for [Client.RemoveBusinessAgencies] (METAADS_REMOVE_BUSINESS_AGENCIES).

**Campos:**

- `Business` (`string`) — tag ``json:"business"``: Business: The agency's business.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Numeric ID of the business.

#### `type RemoveBusinessClientsParams` (struct)

```go
type RemoveBusinessClientsParams struct {
	// Business: The client's business.
	Business string `json:"business"`
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
}
```

RemoveBusinessClientsParams holds input parameters for [Client.RemoveBusinessClients] (METAADS_REMOVE_BUSINESS_CLIENTS).

**Campos:**

- `Business` (`string`) — tag ``json:"business"``: Business: The client's business.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Numeric ID of the business.

#### `type RemoveBusinessInstagramAccountsParams` (struct)

```go
type RemoveBusinessInstagramAccountsParams struct {
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
	// InstagramAccount: Numeric Instagram account ID to remove, from METAADS_LIST_BUSINESS_INSTAGRAM_ACCOUNTS.
	InstagramAccount string `json:"instagram_account"`
}
```

RemoveBusinessInstagramAccountsParams holds input parameters for [Client.RemoveBusinessInstagramAccounts] (METAADS_REMOVE_BUSINESS_INSTAGRAM_ACCOUNTS).

**Campos:**

- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Numeric ID of the business.
- `InstagramAccount` (`string`) — tag ``json:"instagram_account"``: InstagramAccount: Numeric Instagram account ID to remove, from METAADS_LIST_BUSINESS_INSTAGRAM_ACCOUNTS.

#### `type RemoveBusinessPagesParams` (struct)

```go
type RemoveBusinessPagesParams struct {
	// PageID: Numeric Facebook Page ID to remove, from METAADS_LIST_OWNED_PAGES or METAADS_LIST_CLIENT_PAGES.
	PageID string `json:"page_id"`
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
}
```

RemoveBusinessPagesParams holds input parameters for [Client.RemoveBusinessPages] (METAADS_REMOVE_BUSINESS_PAGES).

**Campos:**

- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Numeric Facebook Page ID to remove, from METAADS_LIST_OWNED_PAGES or METAADS_LIST_CLIENT_PAGES.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Numeric ID of the business.

#### `type RemoveCustomAudienceUsersParams` (struct)

```go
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
```

RemoveCustomAudienceUsersParams holds input parameters for [Client.RemoveCustomAudienceUsers] (METAADS_REMOVE_CUSTOM_AUDIENCE_USERS).

**Campos:**

- `Payload` (`json.RawMessage`) — tag ``json:"payload,omitzero"``: Payload: Provider payload identifying audience members to remove.
- `Session` (`json.RawMessage`) — tag ``json:"session,omitzero"``: Session: Provider session object for multi-batch membership requests, with at most 10,000 users per request.
- `Namespace` (`string`) — tag ``json:"namespace,omitzero"``: Namespace: Optional namespace string for the audience identifiers.
- `CustomAudienceID` (`string`) — tag ``json:"custom_audience_id"``: CustomAudienceID: Numeric ID of the custom audience.

#### `type RemovePixelAgenciesParams` (struct)

```go
type RemovePixelAgenciesParams struct {
	// Business: Numeric business ID of the agency to remove, from METAADS_LIST_PIXEL_SHARED_AGENCIES.
	Business string `json:"business"`
	// AdsPixelID: Numeric ID of the pixel.
	AdsPixelID string `json:"ads_pixel_id"`
}
```

RemovePixelAgenciesParams holds input parameters for [Client.RemovePixelAgencies] (METAADS_REMOVE_PIXEL_AGENCIES).

**Campos:**

- `Business` (`string`) — tag ``json:"business"``: Business: Numeric business ID of the agency to remove, from METAADS_LIST_PIXEL_SHARED_AGENCIES.
- `AdsPixelID` (`string`) — tag ``json:"ads_pixel_id"``: AdsPixelID: Numeric ID of the pixel.

#### `type RemoveUserBusinessesParams` (struct)

```go
type RemoveUserBusinessesParams struct {
	// UserID: Numeric ID of the user.
	UserID string `json:"user_id"`
	// Business: ID of the business to remove the user from.
	Business string `json:"business,omitzero"`
}
```

RemoveUserBusinessesParams holds input parameters for [Client.RemoveUserBusinesses] (METAADS_REMOVE_USER_BUSINESSES).

**Campos:**

- `UserID` (`string`) — tag ``json:"user_id"``: UserID: Numeric ID of the user.
- `Business` (`string`) — tag ``json:"business,omitzero"``: Business: ID of the business to remove the user from.

#### `type RenameAdObjectParams` (struct)

```go
type RenameAdObjectParams struct {
	// Name: Non-empty new display name.
	Name string `json:"name"`
	// ObjectID: Numeric ID of the existing campaign, ad set, ad, or ad creative.
	ObjectID string `json:"object_id"`
	// ObjectType: Advertising object type for the node being renamed.
	ObjectType string `json:"object_type"`
}
```

RenameAdObjectParams holds input parameters for [Client.RenameAdObject] (METAADS_RENAME_AD_OBJECT).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: Non-empty new display name.
- `ObjectID` (`string`) — tag ``json:"object_id"``: ObjectID: Numeric ID of the existing campaign, ad set, ad, or ad creative.
- `ObjectType` (`string`) — tag ``json:"object_type"``: ObjectType: Advertising object type for the node being renamed.

#### `type ReplaceCustomAudienceUsersParams` (struct)

```go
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
```

ReplaceCustomAudienceUsersParams holds input parameters for [Client.ReplaceCustomAudienceUsers] (METAADS_REPLACE_CUSTOM_AUDIENCE_USERS).

**Campos:**

- `Payload` (`json.RawMessage`) — tag ``json:"payload"``: Payload: Provider payload defining replacement audience members.
- `Session` (`json.RawMessage`) — tag ``json:"session"``: Session: Provider replacement-session object.
- `Namespace` (`string`) — tag ``json:"namespace,omitzero"``: Namespace: Optional namespace string for the audience identifiers.
- `CustomAudienceID` (`string`) — tag ``json:"custom_audience_id"``: CustomAudienceID: Numeric ID of the custom audience.

#### `type RevokePixelSharedAccountsParams` (struct)

```go
type RevokePixelSharedAccountsParams struct {
	// Business: Numeric business ID used when the Pixel was shared.
	Business string `json:"business"`
	// AccountID: Numeric ad account ID (without act_) to remove, from METAADS_LIST_PIXEL_SHARED_ACCOUNTS.
	AccountID string `json:"account_id"`
	// AdsPixelID: Numeric ID of the pixel.
	AdsPixelID string `json:"ads_pixel_id"`
}
```

RevokePixelSharedAccountsParams holds input parameters for [Client.RevokePixelSharedAccounts] (METAADS_REVOKE_PIXEL_SHARED_ACCOUNTS).

**Campos:**

- `Business` (`string`) — tag ``json:"business"``: Business: Numeric business ID used when the Pixel was shared.
- `AccountID` (`string`) — tag ``json:"account_id"``: AccountID: Numeric ad account ID (without act_) to remove, from METAADS_LIST_PIXEL_SHARED_ACCOUNTS.
- `AdsPixelID` (`string`) — tag ``json:"ads_pixel_id"``: AdsPixelID: Numeric ID of the pixel.

#### `type SearchAdAccountTargetingParams` (struct)

```go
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
```

SearchAdAccountTargetingParams holds input parameters for [Client.SearchAdAccountTargeting] (METAADS_SEARCH_AD_ACCOUNT_TARGETING).

**Campos:**

- `Q` (`string`) — tag ``json:"q"``: Q: Search query.
- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `AppStore` (`string`) — tag ``json:"app_store,omitzero"``: AppStore: The app store for which this ad is being promoted.
- `Countries` (`[]string`) — tag ``json:"countries,omitzero"``: Countries: Optional array of country strings for the search.
- `Objective` (`string`) — tag ``json:"objective,omitzero"``: Objective: The objective of the ad campaign.
- `LimitType` (`string`) — tag ``json:"limit_type,omitzero"``: LimitType: Limit the type of audience to retrieve.
- `SessionID` (`string`) — tag ``json:"session_id,omitzero"``: SessionID: Optional numeric search session ID.
- `IsReserved` (`*bool`) — tag ``json:"is_reserved,omitzero"``: IsReserved: Optional reserved-targeting flag.
- `IsExclusion` (`*bool`) — tag ``json:"is_exclusion,omitzero"``: IsExclusion: Optional exclusion-search flag.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.
- `TargetingList` (`[]json.RawMessage`) — tag ``json:"targeting_list,omitzero"``: TargetingList: Optional list of targeting objects as a JSON array; usually omit.
- `PromotedObject` (`json.RawMessage`) — tag ``json:"promoted_object,omitzero"``: PromotedObject: Optional promoted object as a JSON object; usually omit.
- `OptimizationGoal` (`string`) — tag ``json:"optimization_goal,omitzero"``: OptimizationGoal: Optional campaign optimization goal for the search; choose a listed value.
- `WhitelistedTypes` (`[]string`) — tag ``json:"whitelisted_types,omitzero"``: WhitelistedTypes: Optional list of targeting type names for the search; choose listed values.
- `RegulatedCountries` (`[]string`) — tag ``json:"regulated_countries,omitzero"``: RegulatedCountries: Optional array of country codes for regulated targeting; choose listed values.
- `RegulatedCategories` (`[]string`) — tag ``json:"regulated_categories,omitzero"``: RegulatedCategories: The regulated categories of the campaign.
- `AllowOnlyFatHeadInterests` (`*bool`) — tag ``json:"allow_only_fat_head_interests,omitzero"``: AllowOnlyFatHeadInterests: If true, return only interests pre-vetted by Meta.
- `IsAccountLevelEmployerExclusion` (`*bool`) — tag ``json:"is_account_level_employer_exclusion,omitzero"``: IsAccountLevelEmployerExclusion: Optional account-level employer exclusion flag.
- `IsAccountLevelBrandSafetyExclusion` (`*bool`) — tag ``json:"is_account_level_brand_safety_exclusion,omitzero"``: IsAccountLevelBrandSafetyExclusion: Optional account-level brand-safety exclusion flag.

#### `type SelfCertifyWhatsAppBusinessParams` (struct)

```go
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
```

SelfCertifyWhatsAppBusinessParams holds input parameters for [Client.SelfCertifyWhatsAppBusiness] (METAADS_SELF_CERTIFY_WHATSAPP_BUSINESS).

**Campos:**

- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Numeric ID of the business.
- `EndBusinessID` (`string`) — tag ``json:"end_business_id"``: EndBusinessID: Numeric ID of the existing customer business being certified.
- `BusinessVertical` (`string`) — tag ``json:"business_vertical,omitzero"``: BusinessVertical: Customer business industry category; choose one supported uppercase value.
- `BusinessDocuments` (`[]string`) — tag ``json:"business_documents"``: BusinessDocuments: Array of files proving the customer business's identity, such as a registration certificate.
- `EndBusinessAddress` (`json.RawMessage`) — tag ``json:"end_business_address,omitzero"``: EndBusinessAddress: Customer business address as an object.
- `EndBusinessWebsite` (`string`) — tag ``json:"end_business_website,omitzero"``: EndBusinessWebsite: Website URL of the customer business being certified.
- `ConfirmCertification` (`bool`) — tag ``json:"confirm_certification"``: ConfirmCertification: Set true only after the owner explicitly approves this legal action.
- `EndBusinessLegalName` (`string`) — tag ``json:"end_business_legal_name,omitzero"``: EndBusinessLegalName: Customer business's registered legal name, as text.
- `EndBusinessTradeNames` (`[]string`) — tag ``json:"end_business_trade_names,omitzero"``: EndBusinessTradeNames: Array of trading names used by the customer business, as strings.
- `NumBillingCyclesWithPartner` (`*int64`) — tag ``json:"num_billing_cycles_with_partner,omitzero"``: NumBillingCyclesWithPartner: Nonnegative integer count of the customer's billing cycles with the partner.
- `AverageMonthlyRevenueSpendWithPartner` (`json.RawMessage`) — tag ``json:"average_monthly_revenue_spend_with_partner,omitzero"``: AverageMonthlyRevenueSpendWithPartner: Optional average monthly revenue/spend object for the partner relationship.

#### `type SendConversionEventsParams` (struct)

```go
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
```

SendConversionEventsParams holds input parameters for [Client.SendConversionEvents] (METAADS_SEND_CONVERSION_EVENTS).

**Campos:**

- `Events` (`[]json.RawMessage`) — tag ``json:"events"``: Events: Batch of 1-1,000 server events.
- `UploadID` (`string`) — tag ``json:"upload_id,omitzero"``: UploadID: ASCII-digit identifier shared by events in one offline upload.
- `UploadTag` (`string`) — tag ``json:"upload_tag,omitzero"``: UploadTag: Caller-defined offline upload tag.
- `NamespaceID` (`string`) — tag ``json:"namespace_id,omitzero"``: NamespaceID: ASCII-digit namespace ID for applicable offline uploads.
- `PartnerAgent` (`string`) — tag ``json:"partner_agent,omitzero"``: PartnerAgent: Stable lowercase integration or partner identifier sent with the events.
- `UploadSource` (`string`) — tag ``json:"upload_source,omitzero"``: UploadSource: Source label for an offline upload.
- `TestEventCode` (`string`) — tag ``json:"test_event_code,omitzero"``: TestEventCode: Current Events Manager Test Events code.
- `ConfirmProduction` (`*bool`) — tag ``json:"confirm_production,omitzero"``: ConfirmProduction: Set true only to submit without test_event_code.
- `PixelOrDatasetID` (`string`) — tag ``json:"pixel_or_dataset_id"``: PixelOrDatasetID: Numeric Pixel ID for website events or dataset ID for offline/multi-source events.

#### `type SetAdObjectStatusParams` (struct)

```go
type SetAdObjectStatusParams struct {
	// Status: Configured status to set.
	Status string `json:"status"`
	// ObjectID: Numeric ID of the existing Meta Ad, Ad Set, or Campaign.
	ObjectID string `json:"object_id"`
}
```

SetAdObjectStatusParams holds input parameters for [Client.SetAdObjectStatus] (METAADS_SET_AD_OBJECT_STATUS).

**Campos:**

- `Status` (`string`) — tag ``json:"status"``: Status: Configured status to set.
- `ObjectID` (`string`) — tag ``json:"object_id"``: ObjectID: Numeric ID of the existing Meta Ad, Ad Set, or Campaign.

#### `type ShareBusinessPreverifiedNumbersParams` (struct)

```go
type ShareBusinessPreverifiedNumbersParams struct {
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
	// PreverifiedID: ID of the preverified number, from METAADS_GET_BUSINESS_PREVERIFIED_NUMBERS.
	PreverifiedID string `json:"preverified_id"`
	// PartnerBusinessID: Numeric business ID of the partner receiving the number.
	PartnerBusinessID string `json:"partner_business_id"`
}
```

ShareBusinessPreverifiedNumbersParams holds input parameters for [Client.ShareBusinessPreverifiedNumbers] (METAADS_SHARE_BUSINESS_PREVERIFIED_NUMBERS).

**Campos:**

- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Numeric ID of the business.
- `PreverifiedID` (`string`) — tag ``json:"preverified_id"``: PreverifiedID: ID of the preverified number, from METAADS_GET_BUSINESS_PREVERIFIED_NUMBERS.
- `PartnerBusinessID` (`string`) — tag ``json:"partner_business_id"``: PartnerBusinessID: Numeric business ID of the partner receiving the number.

#### `type ShareCustomAudienceAdAccountsParams` (struct)

```go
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
```

ShareCustomAudienceAdAccountsParams holds input parameters for [Client.ShareCustomAudienceAdAccounts] (METAADS_SHARE_CUSTOM_AUDIENCE_AD_ACCOUNTS).

**Campos:**

- `Replace` (`*bool`) — tag ``json:"replace,omitzero"``: Replace: If true, the accounts in this call replace every account the audience is shared with now, so all others lose access.
- `Adaccounts` (`[]string`) — tag ``json:"adaccounts,omitzero"``: Adaccounts: Array of numeric ad account ID strings to share the audience with.
- `Permissions` (`string`) — tag ``json:"permissions,omitzero"``: Permissions: Optional sharing-permissions string; usually omit unless you have the permission value required for this sharing setup.
- `RelationshipType` (`[]string`) — tag ``json:"relationship_type,omitzero"``: RelationshipType: Optional array of relationship-type strings; usually omit unless your sharing setup calls for them.
- `CustomAudienceID` (`string`) — tag ``json:"custom_audience_id"``: CustomAudienceID: Numeric ID of the custom audience.

#### `type SharePixelSharedAccountsParams` (struct)

```go
type SharePixelSharedAccountsParams struct {
	// Business: Numeric ID of the existing business associated with the ad account being given the Pixel.
	Business string `json:"business"`
	// AccountID: Numeric ID of an existing ad account (without act_) to share the Pixel with.
	AccountID string `json:"account_id"`
	// AdsPixelID: Numeric ID of the pixel.
	AdsPixelID string `json:"ads_pixel_id"`
}
```

SharePixelSharedAccountsParams holds input parameters for [Client.SharePixelSharedAccounts] (METAADS_SHARE_PIXEL_SHARED_ACCOUNTS).

**Campos:**

- `Business` (`string`) — tag ``json:"business"``: Business: Numeric ID of the existing business associated with the ad account being given the Pixel.
- `AccountID` (`string`) — tag ``json:"account_id"``: AccountID: Numeric ID of an existing ad account (without act_) to share the Pixel with.
- `AdsPixelID` (`string`) — tag ``json:"ads_pixel_id"``: AdsPixelID: Numeric ID of the pixel.

#### `type StartAsyncInsightsReportParams` (struct)

```go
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
```

StartAsyncInsightsReportParams holds input parameters for [Client.StartAsyncInsightsReport] (METAADS_START_ASYNC_INSIGHTS_REPORT).

**Campos:**

- `Sort` (`string`) — tag ``json:"sort,omitzero"``: Sort: Insight fields and directions used to sort report rows.
- `Level` (`string`) — tag ``json:"level,omitzero"``: Level: Aggregation level: account, campaign, adset, or ad.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum insight rows Meta should process for the report.
- `Fields` (`string`) — tag ``json:"fields"``: Fields: Insight metrics and dimensions to include.
- `Summary` (`string`) — tag ``json:"summary,omitzero"``: Summary: Insight fields to aggregate in the report summary.
- `Filtering` (`[]json.RawMessage`) — tag ``json:"filtering,omitzero"``: Filtering: Provider-native Insights filters applied to the report.
- `ObjectID` (`string`) — tag ``json:"object_id"``: ObjectID: Ad account ID with the act_ prefix, or numeric campaign, ad-set, or ad ID.
- `Breakdowns` (`string`) — tag ``json:"breakdowns,omitzero"``: Breakdowns: Insight breakdown dimensions, such as publisher_platform or country.
- `TimeRange` (`json.RawMessage`) — tag ``json:"time_range,omitzero"``: TimeRange: One inclusive since/until date range, mutually exclusive with other date selectors.
- `DatePreset` (`string`) — tag ``json:"date_preset,omitzero"``: DatePreset: Preset date window.
- `ExportName` (`string`) — tag ``json:"export_name,omitzero"``: ExportName: Name assigned to the exported report.
- `GraphCache` (`*bool`) — tag ``json:"graph_cache,omitzero"``: GraphCache: Whether Meta may use its Graph cache for this report request.
- `TimeRanges` (`[]json.RawMessage`) — tag ``json:"time_ranges,omitzero"``: TimeRanges: One or more since/until date ranges, mutually exclusive with other date selectors.
- `ExportFormat` (`string`) — tag ``json:"export_format,omitzero"``: ExportFormat: Provider-supported export format for the asynchronous report.
- `ExportColumns` (`string`) — tag ``json:"export_columns,omitzero"``: ExportColumns: Columns to include when Meta prepares an exported report.
- `TimeIncrement` (`string`) — tag ``json:"time_increment,omitzero"``: TimeIncrement: Reporting bucket: an integer from 1 to 90 days, monthly, or all_days.
- `DefaultSummary` (`*bool`) — tag ``json:"default_summary,omitzero"``: DefaultSummary: Whether Meta should include its default summary fields.
- `ProductIDLimit` (`*int64`) — tag ``json:"product_id_limit,omitzero"``: ProductIDLimit: Maximum product IDs included in product-level insight results.
- `ActionBreakdowns` (`string`) — tag ``json:"action_breakdowns,omitzero"``: ActionBreakdowns: Action dimensions to break down, such as action_type or action_device.
- `ActionReportTime` (`string`) — tag ``json:"action_report_time,omitzero"``: ActionReportTime: Time basis for reporting actions: conversion, impression, lifetime, or mixed.
- `SummaryActionBreakdowns` (`string`) — tag ``json:"summary_action_breakdowns,omitzero"``: SummaryActionBreakdowns: Action dimensions to apply to summary metrics.
- `ActionAttributionWindows` (`string`) — tag ``json:"action_attribution_windows,omitzero"``: ActionAttributionWindows: Attribution windows for action metrics, such as 1d_view or 7d_click.
- `UseAccountAttributionSetting` (`*bool`) — tag ``json:"use_account_attribution_setting,omitzero"``: UseAccountAttributionSetting: Use the ad account attribution setting for the report.
- `UseUnifiedAttributionSetting` (`*bool`) — tag ``json:"use_unified_attribution_setting,omitzero"``: UseUnifiedAttributionSetting: Use each reporting object's unified attribution setting.

#### `type StatusChangeResult` (struct)

```go
type StatusChangeResult struct {
	// ObjectID is the updated Meta object ID.
	ObjectID string
	// Status is the new status ("PAUSED").
	Status string
	// LogID is the Composio execution log ID.
	LogID string
	// Raw is the raw JSON response payload.
	Raw json.RawMessage
}
```

StatusChangeResult is returned by [Client.PauseObject].

**Campos:**

- `ObjectID` (`string`): ObjectID is the updated Meta object ID.
- `Status` (`string`): Status is the new status ("PAUSED").
- `LogID` (`string`): LogID is the Composio execution log ID.
- `Raw` (`json.RawMessage`): Raw is the raw JSON response payload.

#### `type SubmitAdAccountAsyncAdRequestSetsParams` (struct)

```go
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
```

SubmitAdAccountAsyncAdRequestSetsParams holds input parameters for [Client.SubmitAdAccountAsyncAdRequestSets] (METAADS_SUBMIT_AD_ACCOUNT_ASYNC_AD_REQUEST_SETS).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: Name of the request set.
- `AdSpecs` (`[]json.RawMessage`) — tag ``json:"ad_specs"``: AdSpecs: Specs for ads in the request set.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.
- `NotificationURI` (`string`) — tag ``json:"notification_uri,omitzero"``: NotificationURI: If notifications are enabled, specify the URL to send them.
- `NotificationMode` (`string`) — tag ``json:"notification_mode,omitzero"``: NotificationMode: OFF for no notifications, or ON_COMPLETE to be notified at notification_uri when the job finishes.

#### `type SubmitAdAccountAsyncBatchRequestsParams` (struct)

```go
type SubmitAdAccountAsyncBatchRequestsParams struct {
	// Name: Name of the batch request for tracking purposes.
	Name string `json:"name"`
	// Adbatch: Array of requests, each {"name": string, "relative_url": Graph path, "body": URL-encoded parameter string}.
	Adbatch []json.RawMessage `json:"adbatch"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
}
```

SubmitAdAccountAsyncBatchRequestsParams holds input parameters for [Client.SubmitAdAccountAsyncBatchRequests] (METAADS_SUBMIT_AD_ACCOUNT_ASYNC_BATCH_REQUESTS).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: Name of the batch request for tracking purposes.
- `Adbatch` (`[]json.RawMessage`) — tag ``json:"adbatch"``: Adbatch: Array of requests, each {"name": string, "relative_url": Graph path, "body": URL-encoded parameter string}.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.

#### `type SubmitBusinessAdReviewRequestsParams` (struct)

```go
type SubmitBusinessAdReviewRequestsParams struct {
	// App: Partner app ID. Meta's appeals guide marks this as required.
	App string `json:"app,omitzero"`
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
	// AdAccountIDs: IDs of the banned child ad accounts to appeal, at most 50 per call.
	AdAccountIDs []string `json:"ad_account_ids"`
}
```

SubmitBusinessAdReviewRequestsParams holds input parameters for [Client.SubmitBusinessAdReviewRequests] (METAADS_SUBMIT_BUSINESS_AD_REVIEW_REQUESTS).

**Campos:**

- `App` (`string`) — tag ``json:"app,omitzero"``: App: Partner app ID. Meta's appeals guide marks this as required.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Numeric ID of the business.
- `AdAccountIDs` (`[]string`) — tag ``json:"ad_account_ids"``: AdAccountIDs: IDs of the banned child ad accounts to appeal, at most 50 per call.

#### `type SubmitBusinessAudienceNetworkReportParams` (struct)

```go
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
```

SubmitBusinessAudienceNetworkReportParams holds input parameters for [Client.SubmitBusinessAudienceNetworkReport] (METAADS_SUBMIT_BUSINESS_AUDIENCE_NETWORK_REPORT).

**Campos:**

- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Default value: 20000.
- `Since` (`string`) — tag ``json:"since,omitzero"``: Since: A unix timestamp or strtotime data value that indicates the start of the data range.
- `Until` (`string`) — tag ``json:"until,omitzero"``: Until: A unix timestamp or strtotime data value that indicates the end of the data range.
- `Filters` (`[]string`) — tag ``json:"filters,omitzero"``: Filters: Additional report filters as provider objects requiring field, operator, and values.
- `Metrics` (`[]string`) — tag ``json:"metrics"``: Metrics: Metrics to return.
- `Breakdowns` (`[]string`) — tag ``json:"breakdowns,omitzero"``: Breakdowns: Optional breakdowns for results.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Numeric ID of the business.
- `OrderingType` (`string`) — tag ``json:"ordering_type,omitzero"``: OrderingType: Default value: DESCENDING.
- `OrderingColumn` (`string`) — tag ``json:"ordering_column,omitzero"``: OrderingColumn: Default value: TIME.
- `AggregationPeriod` (`string`) — tag ``json:"aggregation_period,omitzero"``: AggregationPeriod: Default value: DAY.

#### `type SubmitBusinessBMReviewRequestsParams` (struct)

```go
type SubmitBusinessBMReviewRequestsParams struct {
	// BusinessID: Numeric ID of the business.
	BusinessID string `json:"business_id"`
	// BusinessManagerIDs: Array of numeric Business Manager ID strings to submit for review.
	BusinessManagerIDs []string `json:"business_manager_ids"`
}
```

SubmitBusinessBMReviewRequestsParams holds input parameters for [Client.SubmitBusinessBMReviewRequests] (METAADS_SUBMIT_BUSINESS_BM_REVIEW_REQUESTS).

**Campos:**

- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Numeric ID of the business.
- `BusinessManagerIDs` (`[]string`) — tag ``json:"business_manager_ids"``: BusinessManagerIDs: Array of numeric Business Manager ID strings to submit for review.

#### `type SubmitCatalogItemBatchParams` (struct)

```go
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
```

SubmitCatalogItemBatchParams holds input parameters for [Client.SubmitCatalogItemBatch] (METAADS_SUBMIT_CATALOG_ITEM_BATCH).

**Campos:**

- `Version` (`*int64`) — tag ``json:"version,omitzero"``: Version: Optional unsigned catalog item schema version.
- `Requests` (`[]json.RawMessage`) — tag ``json:"requests"``: Requests: One to 5,000 catalog item create, update, or delete requests.
- `ItemType` (`string`) — tag ``json:"item_type"``: ItemType: Meta catalog item type shared by every request in this batch.
- `CatalogID` (`string`) — tag ``json:"catalog_id"``: CatalogID: Numeric Meta product catalog ID.
- `AllowUpsert` (`*bool`) — tag ``json:"allow_upsert,omitzero"``: AllowUpsert: Whether Meta may create missing items for update requests.
- `ItemSubType` (`string`) — tag ``json:"item_sub_type,omitzero"``: ItemSubType: Optional Meta product category subtype applied to this batch.

#### `type SubscribeAdAccountSubscribedAppsParams` (struct)

```go
type SubscribeAdAccountSubscribedAppsParams struct {
	// AppID: the id of app to be subscribed from ad account.
	AppID string `json:"app_id,omitzero"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
}
```

SubscribeAdAccountSubscribedAppsParams holds input parameters for [Client.SubscribeAdAccountSubscribedApps] (METAADS_SUBSCRIBE_AD_ACCOUNT_SUBSCRIBED_APPS).

**Campos:**

- `AppID` (`string`) — tag ``json:"app_id,omitzero"``: AppID: the id of app to be subscribed from ad account.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.

#### `type ToolResult` (struct)

```go
type ToolResult struct {
	// LogID is the Composio execution log identifier.
	LogID string
	// Data holds the raw JSON data returned by the tool.
	Data json.RawMessage
	// SessionInfo holds any session metadata returned alongside the execution.
	SessionInfo json.RawMessage
}
```

ToolResult holds the structured output returned by a Composio Meta Ads
tool execution.

**Campos:**

- `LogID` (`string`): LogID is the Composio execution log identifier.
- `Data` (`json.RawMessage`): Data holds the raw JSON data returned by the tool.
- `SessionInfo` (`json.RawMessage`): SessionInfo holds any session metadata returned alongside the execution.

**Métodos:**

```go
func (r ToolResult) Decode(dst any) error
```

- **Parâmetros:** `dst any`
- **Retornos:** `error`

Decode unmarshals r.Data (handling both JSON objects and JSON-encoded
strings) into dst.

#### `type TranslateAdAccountValueRulesParams` (struct)

```go
type TranslateAdAccountValueRulesParams struct {
	// Source: What to translate.
	Source json.RawMessage `json:"source"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
}
```

TranslateAdAccountValueRulesParams holds input parameters for [Client.TranslateAdAccountValueRules] (METAADS_TRANSLATE_AD_ACCOUNT_VALUE_RULES).

**Campos:**

- `Source` (`json.RawMessage`) — tag ``json:"source"``: Source: What to translate.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.

#### `type UnshareCustomAudienceAdAccountsParams` (struct)

```go
type UnshareCustomAudienceAdAccountsParams struct {
	// Adaccounts: Array of numeric ad account ID strings to stop sharing with.
	Adaccounts []string `json:"adaccounts"`
	// CustomAudienceID: Numeric ID of the custom audience.
	CustomAudienceID string `json:"custom_audience_id"`
}
```

UnshareCustomAudienceAdAccountsParams holds input parameters for [Client.UnshareCustomAudienceAdAccounts] (METAADS_UNSHARE_CUSTOM_AUDIENCE_AD_ACCOUNTS).

**Campos:**

- `Adaccounts` (`[]string`) — tag ``json:"adaccounts"``: Adaccounts: Array of numeric ad account ID strings to stop sharing with.
- `CustomAudienceID` (`string`) — tag ``json:"custom_audience_id"``: CustomAudienceID: Numeric ID of the custom audience.

#### `type UpdateAdAccountBrandSafetyFiltersParams` (struct)

```go
type UpdateAdAccountBrandSafetyFiltersParams struct {
	// BusinessID: Optional business ID string for the filter update; usually omit unless required by your business setup.
	BusinessID string `json:"business_id,omitzero"`
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
	// BrandSafetyContentFilterLevels: Array of Meta brand-safety filter setting names to apply to the ad account; choose listed values approved by the account owner.
	BrandSafetyContentFilterLevels []string `json:"brand_safety_content_filter_levels"`
}
```

UpdateAdAccountBrandSafetyFiltersParams holds input parameters for [Client.UpdateAdAccountBrandSafetyFilters] (METAADS_UPDATE_AD_ACCOUNT_BRAND_SAFETY_CONTENT_FILTER_LEVELS).

**Campos:**

- `BusinessID` (`string`) — tag ``json:"business_id,omitzero"``: BusinessID: Optional business ID string for the filter update; usually omit unless required by your business setup.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.
- `BrandSafetyContentFilterLevels` (`[]string`) — tag ``json:"brand_safety_content_filter_levels"``: BrandSafetyContentFilterLevels: Array of Meta brand-safety filter setting names to apply to the ad account; choose listed values approved by the account owner.

#### `type UpdateAdAccountControlsParams` (struct)

```go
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
```

UpdateAdAccountControlsParams holds input parameters for [Client.UpdateAdAccountControls] (METAADS_UPDATE_AD_ACCOUNT_ACCOUNT_CONTROLS).

**Campos:**

- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.
- `AudienceControls` (`json.RawMessage`) — tag ``json:"audience_controls"``: AudienceControls: Object with optional age_min, geo_locations, excluded_geo_locations and exclusions.
- `PlacementControls` (`json.RawMessage`) — tag ``json:"placement_controls,omitzero"``: PlacementControls: Provider placement-controls object with placement_exclusions, an array of publisher_platform_position strings; all other placements...
- `PlacementControlsPerObjective` (`json.RawMessage`) — tag ``json:"placement_controls_per_objective,omitzero"``: PlacementControlsPerObjective: Optional per-objective placement controls; usually omit.

#### `type UpdateAdAccountParams` (struct)

```go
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
```

UpdateAdAccountParams holds input parameters for [Client.UpdateAdAccount] (METAADS_UPDATE_AD_ACCOUNT).

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitzero"``: Name: The name of the ad account.
- `Partner` (`string`) — tag ``json:"partner,omitzero"``: Partner: The ID of a Facebook Page or Facebook App.
- `Currency` (`string`) — tag ``json:"currency,omitzero"``: Currency: Three-letter account currency code, such as USD.
- `SpendCap` (`*float64`) — tag ``json:"spend_cap,omitzero"``: SpendCap: The total amount that this account can spend, after which all campaigns will be paused, based on amount_spent.
- `TimezoneID` (`*int64`) — tag ``json:"timezone_id,omitzero"``: TimezoneID: Numeric Meta timezone ID from https://developers.facebook.com/docs/marketing-api/reference/ad-account/timezone-ids/, supplied as an...
- `MediaAgency` (`string`) — tag ``json:"media_agency,omitzero"``: MediaAgency: The ID of a Facebook Page or Facebook App.
- `TosAccepted` (`json.RawMessage`) — tag ``json:"tos_accepted,omitzero"``: TosAccepted: Terms-acceptance object.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.
- `BusinessInfo` (`json.RawMessage`) — tag ``json:"business_info,omitzero"``: BusinessInfo: Optional business-information object.
- `EndAdvertiser` (`string`) — tag ``json:"end_advertiser,omitzero"``: EndAdvertiser: Page alias, Page ID or App ID of the entity the ads promote.
- `AttributionSpec` (`[]json.RawMessage`) — tag ``json:"attribution_spec,omitzero"``: AttributionSpec: Array of {"event_type": CLICK_THROUGH, VIEW_THROUGH or ENGAGED_VIDEO_VIEW, "window_days": integer}.
- `SpendCapAction` (`string`) — tag ``json:"spend_cap_action,omitzero"``: SpendCapAction: reset sets amount_spent back to 0, so the account can spend up to the cap again; delete removes the spend cap entirely.
- `DefaultDsaPayor` (`string`) — tag ``json:"default_dsa_payor,omitzero"``: DefaultDsaPayor: This is the default value for creating L2 targeting EU's payor.
- `ExistingCustomers` (`[]string`) — tag ``json:"existing_customers,omitzero"``: ExistingCustomers: Optional list of existing-customer strings.
- `CustomAudienceInfo` (`json.RawMessage`) — tag ``json:"custom_audience_info,omitzero"``: CustomAudienceInfo: Object with new_customer_tag, existing_customer_tag and audience_type_param_name: URL parameter settings for Advantage+ shopping ads.
- `DefaultDsaBeneficiary` (`string`) — tag ``json:"default_dsa_beneficiary,omitzero"``: DefaultDsaBeneficiary: This is the default value for creating L2 targeting EU's beneficiary.
- `IsNotificationsEnabled` (`*bool`) — tag ``json:"is_notifications_enabled,omitzero"``: IsNotificationsEnabled: If notifications are enabled or not for this account.
- `AgencyClientDeclaration` (`json.RawMessage`) — tag ``json:"agency_client_declaration,omitzero"``: AgencyClientDeclaration: Details of the agency advertising on behalf of this client account, if applicable.
- `IsBaSkipDelayedEligible` (`*bool`) — tag ``json:"is_ba_skip_delayed_eligible,omitzero"``: IsBaSkipDelayedEligible: Optional eligibility flag for skipping a delay.
- `ConfirmIrreversibleChanges` (`*bool`) — tag ``json:"confirm_irreversible_changes,omitzero"``: ConfirmIrreversibleChanges: Set true only after the owner approves.

#### `type UpdateAdAccountTrackingParams` (struct)

```go
type UpdateAdAccountTrackingParams struct {
	// AdAccountID: Numeric ID of the ad account.
	AdAccountID string `json:"ad_account_id"`
	// TrackingSpecs: Meta tracking specification object to add at ad-account level.
	TrackingSpecs json.RawMessage `json:"tracking_specs"`
}
```

UpdateAdAccountTrackingParams holds input parameters for [Client.UpdateAdAccountTracking] (METAADS_UPDATE_AD_ACCOUNT_TRACKING).

**Campos:**

- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.
- `TrackingSpecs` (`json.RawMessage`) — tag ``json:"tracking_specs"``: TrackingSpecs: Meta tracking specification object to add at ad-account level.

#### `type UpdateAdCreativeParams` (struct)

```go
type UpdateAdCreativeParams struct {
	// Name: New name for the ad creative.
	Name string `json:"name,omitzero"`
	// Status: New status for the ad creative.
	Status string `json:"status,omitzero"`
	// CreativeID: The ID of the ad creative to update.
	CreativeID string `json:"creative_id"`
}
```

UpdateAdCreativeParams holds input parameters for [Client.UpdateAdCreative] (METAADS_UPDATE_AD_CREATIVE).

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitzero"``: Name: New name for the ad creative.
- `Status` (`string`) — tag ``json:"status,omitzero"``: Status: New status for the ad creative.
- `CreativeID` (`string`) — tag ``json:"creative_id"``: CreativeID: The ID of the ad creative to update.

#### `type UpdateAdSetTargetingParams` (struct)

```go
type UpdateAdSetTargetingParams struct {
	// AdSetID: Numeric ID of the existing Meta Ad Set to update.
	AdSetID string `json:"ad_set_id"`
	// Targeting: Nonempty provider-native targeting specification that replaces the Ad Set's current targeting.
	Targeting json.RawMessage `json:"targeting"`
}
```

UpdateAdSetTargetingParams holds input parameters for [Client.UpdateAdSetTargeting] (METAADS_UPDATE_AD_SET_TARGETING).

**Campos:**

- `AdSetID` (`string`) — tag ``json:"ad_set_id"``: AdSetID: Numeric ID of the existing Meta Ad Set to update.
- `Targeting` (`json.RawMessage`) — tag ``json:"targeting"``: Targeting: Nonempty provider-native targeting specification that replaces the Ad Set's current targeting.

#### `type UpdateAdStudyParams` (struct)

```go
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
```

UpdateAdStudyParams holds input parameters for [Client.UpdateAdStudy] (METAADS_UPDATE_AD_STUDY).

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitzero"``: Name: Updated study name.
- `Type` (`string`) — tag ``json:"type,omitzero"``: Type: Updated Meta ad-study type.
- `Cells` (`[]json.RawMessage`) — tag ``json:"cells,omitzero"``: Cells: Replacement study cells and the ad entities assigned to each cell.
- `Viewers` (`[]string`) — tag ``json:"viewers,omitzero"``: Viewers: Numeric Meta user IDs allowed to view the study.
- `EndTime` (`*int64`) — tag ``json:"end_time,omitzero"``: EndTime: Unix timestamp when the study ends.
- `StudyID` (`string`) — tag ``json:"study_id"``: StudyID: Numeric Meta ad-study ID.
- `Objectives` (`[]json.RawMessage`) — tag ``json:"objectives,omitzero"``: Objectives: Updated objective definitions for the study.
- `StartTime` (`*int64`) — tag ``json:"start_time,omitzero"``: StartTime: Unix timestamp when the study starts.
- `Description` (`string`) — tag ``json:"description,omitzero"``: Description: Updated study description.
- `ClientBusiness` (`string`) — tag ``json:"client_business,omitzero"``: ClientBusiness: Client business ID associated with the study.
- `ConfidenceLevel` (`*float64`) — tag ``json:"confidence_level,omitzero"``: ConfidenceLevel: Confidence level to use when evaluating the study.
- `CooldownStartTime` (`*int64`) — tag ``json:"cooldown_start_time,omitzero"``: CooldownStartTime: Unix timestamp when the study cooldown starts.
- `CreativeTestConfig` (`json.RawMessage`) — tag ``json:"creative_test_config,omitzero"``: CreativeTestConfig: Creative-test configuration for the study.
- `ObservationEndTime` (`*int64`) — tag ``json:"observation_end_time,omitzero"``: ObservationEndTime: Unix timestamp when post-study observation ends.

#### `type UpdateAdVideoParams` (struct)

```go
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
```

UpdateAdVideoParams holds input parameters for [Client.UpdateAdVideo] (METAADS_UPDATE_AD_VIDEO).

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitzero"``: Name: New name for the video, as text.
- `Tags` (`[]string`) — tag ``json:"tags,omitzero"``: Tags: Optional array of video tag strings.
- `Target` (`string`) — tag ``json:"target,omitzero"``: Target: Optional video target string.
- `Privacy` (`string`) — tag ``json:"privacy,omitzero"``: Privacy: Video privacy setting as a string.
- `AdBreaks` (`[]int64`) — tag ``json:"ad_breaks,omitzero"``: AdBreaks: Ad-break time offsets in milliseconds, as a JSON array of integers, not configuration objects.
- `Published` (`*bool`) — tag ``json:"published,omitzero"``: Published: Whether the video is published.
- `Embeddable` (`*bool`) — tag ``json:"embeddable,omitzero"``: Embeddable: Whether the video can be embedded on other websites.
- `Expiration` (`json.RawMessage`) — tag ``json:"expiration,omitzero"``: Expiration: Video expiration settings as an object.
- `ExpireNow` (`*bool`) — tag ``json:"expire_now,omitzero"``: ExpireNow: Whether to expire the video immediately, removing it from normal viewing.
- `SponsorID` (`string`) — tag ``json:"sponsor_id,omitzero"``: SponsorID: ID of an existing video sponsor.
- `AdVideoID` (`string`) — tag ``json:"ad_video_id"``: AdVideoID: Numeric ID of the ad video.
- `Description` (`string`) — tag ``json:"description,omitzero"``: Description: New description text for the video.
- `ContentTags` (`[]string`) — tag ``json:"content_tags,omitzero"``: ContentTags: Optional array of video content-tag strings.
- `CustomLabels` (`[]string`) — tag ``json:"custom_labels,omitzero"``: CustomLabels: Optional array of custom label strings for the video.
- `BackdatedTime` (`string`) — tag ``json:"backdated_time,omitzero"``: BackdatedTime: Time to display for a backdated video.
- `CallToAction` (`json.RawMessage`) — tag ``json:"call_to_action,omitzero"``: CallToAction: Call-to-action object for the video.
- `SocialActions` (`*bool`) — tag ``json:"social_actions,omitzero"``: SocialActions: Optional flag controlling video social actions.
- `ContentCategory` (`string`) — tag ``json:"content_category,omitzero"``: ContentCategory: Topic category for the video; choose one supported category value.
- `UniversalVideoID` (`string`) — tag ``json:"universal_video_id,omitzero"``: UniversalVideoID: Existing universal video identifier.
- `ConfirmPublication` (`*bool`) — tag ``json:"confirm_publication,omitzero"``: ConfirmPublication: Set true only after the user approves publishing or scheduling.
- `DirectShareStatus` (`*int64`) — tag ``json:"direct_share_status,omitzero"``: DirectShareStatus: Optional direct-sharing status code.
- `IncrementPlayCount` (`*bool`) — tag ``json:"increment_play_count,omitzero"``: IncrementPlayCount: Optional flag to increment the video's play count.
- `PublishToNewsFeed` (`*bool`) — tag ``json:"publish_to_news_feed,omitzero"``: PublishToNewsFeed: Whether to publish the video to the news feed.
- `SponsorRelationship` (`*int64`) — tag ``json:"sponsor_relationship,omitzero"``: SponsorRelationship: Optional sponsor-relationship code.
- `AllowBmCrossposting` (`*bool`) — tag ``json:"allow_bm_crossposting,omitzero"``: AllowBmCrossposting: Whether to allow crossposting through Business Manager.
- `PublishToVideosTab` (`*bool`) — tag ``json:"publish_to_videos_tab,omitzero"``: PublishToVideosTab: Whether to publish the video to the Page's videos tab.
- `PreferredThumbnailID` (`string`) — tag ``json:"preferred_thumbnail_id,omitzero"``: PreferredThumbnailID: ID of an existing thumbnail to use for this video, from thumbnails[].id in METAADS_LIST_VIDEO_THUMBNAILS when present.
- `ScheduledPublishTime` (`*int64`) — tag ``json:"scheduled_publish_time,omitzero"``: ScheduledPublishTime: Scheduled publication time as a nonnegative integer.
- `BackdatedTimeGranularity` (`string`) — tag ``json:"backdated_time_granularity,omitzero"``: BackdatedTimeGranularity: Precision of backdated_time: year, month, day, hour or min; none disables a granularity setting.
- `AllowCrosspostingForPages` (`[]json.RawMessage`) — tag ``json:"allow_crossposting_for_pages,omitzero"``: AllowCrosspostingForPages: Array of Page crossposting settings.

#### `type UpdateBusinessCPASBusinessSetupConfigParams` (struct)

```go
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
```

UpdateBusinessCPASBusinessSetupConfigParams holds input parameters for [Client.UpdateBusinessCPASBusinessSetupConfig] (METAADS_UPDATE_BUSINESS_CPAS_BUSINESS_SETUP_CONFIG).

**Campos:**

- `AdAccounts` (`[]string`) — tag ``json:"ad_accounts,omitzero"``: AdAccounts: Array of existing ad account IDs for collaborative-ad setup.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Numeric ID of the business.
- `AcceptedCollabAdsTos` (`*bool`) — tag ``json:"accepted_collab_ads_tos,omitzero"``: AcceptedCollabAdsTos: Set true to accept collaborative-ad terms for the business.
- `ConfirmTermsAcceptance` (`*bool`) — tag ``json:"confirm_terms_acceptance,omitzero"``: ConfirmTermsAcceptance: Set true only after the business owner approves.
- `BusinessCapabilitiesStatus` (`json.RawMessage`) — tag ``json:"business_capabilities_status,omitzero"``: BusinessCapabilitiesStatus: Optional business-capability status object.
- `CapabilitiesComplianceStatus` (`json.RawMessage`) — tag ``json:"capabilities_compliance_status,omitzero"``: CapabilitiesComplianceStatus: Optional capability-compliance status object.

#### `type UpdateBusinessManagedPartnerBusinessSetupParams` (struct)

```go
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
```

UpdateBusinessManagedPartnerBusinessSetupParams holds input parameters for [Client.UpdateBusinessManagedPartnerBusinessSetup] (METAADS_UPDATE_BUSINESS_MANAGED_PARTNER_BUSINESS_SETUP).

**Campos:**

- `Template` (`[]json.RawMessage`) — tag ``json:"template,omitzero"``: Template: Optional list of partner-setup template objects; Meta does not document their member format; usually omit.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Numeric ID of the business.
- `ActivePageID` (`string`) — tag ``json:"active_page_id,omitzero"``: ActivePageID: Optional numeric identifier of the existing Facebook Page to select for the managed partner setup.
- `ActiveAdAccountID` (`string`) — tag ``json:"active_ad_account_id,omitzero"``: ActiveAdAccountID: Optional existing ad account identifier to select for the managed partner setup; Meta does not document whether act_ is accepted here;...
- `SellerEmailAddress` (`string`) — tag ``json:"seller_email_address,omitzero"``: SellerEmailAddress: Optional contact email address for the seller in the managed partner setup.
- `PartnerFacebookPageURL` (`string`) — tag ``json:"partner_facebook_page_url,omitzero"``: PartnerFacebookPageURL: Optional URL of the partner's Facebook Page, not its numeric Page ID.
- `SellerExternalWebsiteURL` (`string`) — tag ``json:"seller_external_website_url,omitzero"``: SellerExternalWebsiteURL: Optional URL of the seller's external business website.
- `PartnerRegistrationCountries` (`[]string`) — tag ``json:"partner_registration_countries,omitzero"``: PartnerRegistrationCountries: Optional list of countries where the partner is registered; Meta does not document the country value format here; usually omit.

#### `type UpdateBusinessParams` (struct)

```go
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
```

UpdateBusinessParams holds input parameters for [Client.UpdateBusiness] (METAADS_UPDATE_BUSINESS).

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitzero"``: Name: Business's name.
- `Vertical` (`string`) — tag ``json:"vertical,omitzero"``: Vertical: Vertical type of the business.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Numeric ID of the business.
- `EntryPoint` (`string`) — tag ``json:"entry_point,omitzero"``: EntryPoint: Optional entry point label for the request; usually omit.
- `TimezoneID` (`*int64`) — tag ``json:"timezone_id,omitzero"``: TimezoneID: Timezone id of this business.
- `PrimaryPage` (`string`) — tag ``json:"primary_page,omitzero"``: PrimaryPage: Primary page of this business.
- `TwoFactorType` (`string`) — tag ``json:"two_factor_type,omitzero"``: TwoFactorType: Two-factor type of the business.

#### `type UpdateBusinessPartnerPremiumOptionsParams` (struct)

```go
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
```

UpdateBusinessPartnerPremiumOptionsParams holds input parameters for [Client.UpdateBusinessPartnerPremiumOptions] (METAADS_UPDATE_BUSINESS_PARTNER_PREMIUM_OPTIONS).

**Campos:**

- `VendorID` (`string`) — tag ``json:"vendor_id,omitzero"``: VendorID: Optional vendor identifier string from the retailer/partner setup.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Numeric ID of the business.
- `CatalogSegmentID` (`string`) — tag ``json:"catalog_segment_id,omitzero"``: CatalogSegmentID: Optional catalog segment ID string.
- `PartnerBusinessID` (`string`) — tag ``json:"partner_business_id"``: PartnerBusinessID: Meta business ID string of the partner whose premium options are being configured; not the retailer's business_id.
- `EnableBasketInsight` (`bool`) — tag ``json:"enable_basket_insight"``: EnableBasketInsight: Boolean setting for basket insights in the retailer/partner configuration.
- `ConfirmPartnerChange` (`bool`) — tag ``json:"confirm_partner_change"``: ConfirmPartnerChange: Explicit authorization to change this retailer/partner data-sharing configuration.
- `RetailerCustomAudienceConfig` (`json.RawMessage`) — tag ``json:"retailer_custom_audience_config"``: RetailerCustomAudienceConfig: Retailer custom-audience configuration as a JSON object.
- `EnableExtendedAudienceRetargeting` (`bool`) — tag ``json:"enable_extended_audience_retargeting"``: EnableExtendedAudienceRetargeting: Boolean setting for extended audience retargeting in the retailer/partner configuration.

#### `type UpdateBusinessUserParams` (struct)

```go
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
```

UpdateBusinessUserParams holds input parameters for [Client.UpdateBusinessUser] (METAADS_UPDATE_BUSINESS_USER).

**Campos:**

- `Role` (`string`) — tag ``json:"role,omitzero"``: Role: The role of the user at this business, such as ADMIN and so on.
- `Email` (`string`) — tag ``json:"email,omitzero"``: Email: The email of the user at this business.
- `Tasks` (`[]string`) — tag ``json:"tasks,omitzero"``: Tasks: Array of supported business-user tasks to assign.
- `Title` (`string`) — tag ``json:"title,omitzero"``: Title: Job title for the business user, as text.
- `LastName` (`string`) — tag ``json:"last_name,omitzero"``: LastName: Last name for this business user.
- `FirstName` (`string`) — tag ``json:"first_name,omitzero"``: FirstName: First name for this business user.
- `PendingEmail` (`string`) — tag ``json:"pending_email,omitzero"``: PendingEmail: New email address pending verification for this business user.
- `BusinessUserID` (`string`) — tag ``json:"business_user_id"``: BusinessUserID: Numeric ID of the business user.
- `ClearPendingEmail` (`*bool`) — tag ``json:"clear_pending_email,omitzero"``: ClearPendingEmail: Whether to clear the business user's pending email address.
- `SkipVerificationEmail` (`*bool`) — tag ``json:"skip_verification_email,omitzero"``: SkipVerificationEmail: Whether to skip sending the verification email.

#### `type UpdateCampaignParams` (struct)

```go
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
```

UpdateCampaignParams holds input parameters for [Client.UpdateCampaign] (METAADS_UPDATE_CAMPAIGN).

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitzero"``: Name: New name for the campaign.
- `Status` (`string`) — tag ``json:"status,omitzero"``: Status: Updated status of the campaign.
- `SpendCap` (`*float64`) — tag ``json:"spend_cap,omitzero"``: SpendCap: Updated spend cap for the campaign in account currency (minimum value $100 USD).
- `CampaignID` (`string`) — tag ``json:"campaign_id"``: CampaignID: ID of the campaign to update.
- `BidStrategy` (`string`) — tag ``json:"bid_strategy,omitzero"``: BidStrategy: Updated bidding strategy for the campaign.
- `DailyBudget` (`*float64`) — tag ``json:"daily_budget,omitzero"``: DailyBudget: Updated average daily budget in account currency.
- `LifetimeBudget` (`*float64`) — tag ``json:"lifetime_budget,omitzero"``: LifetimeBudget: Updated lifetime budget limit in account currency.
- `SpecialAdCategories` (`[]string`) — tag ``json:"special_ad_categories,omitzero"``: SpecialAdCategories: Updated list of special ad categories that apply to this campaign.

#### `type UpdateCustomAudienceParams` (struct)

```go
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
```

UpdateCustomAudienceParams holds input parameters for [Client.UpdateCustomAudience] (METAADS_UPDATE_CUSTOM_AUDIENCE).

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitzero"``: Name: The name of this custom audience.
- `Rule` (`string`) — tag ``json:"rule,omitzero"``: Rule: Audience rule to be applied on the referrer URL.
- `Tags` (`[]string`) — tag ``json:"tags,omitzero"``: Tags: Optional audience tag strings; Meta does not document their value format or effect for this operation; usually omit.
- `Countries` (`string`) — tag ``json:"countries,omitzero"``: Countries: Optional country setting for the audience; Meta does not document this string's value format for audience updates; usually omit.
- `Exclusions` (`[]json.RawMessage`) — tag ``json:"exclusions,omitzero"``: Exclusions: Array of audience exclusion rule objects.
- `Inclusions` (`[]json.RawMessage`) — tag ``json:"inclusions,omitzero"``: Inclusions: Array of audience inclusion rule objects.
- `Description` (`string`) — tag ``json:"description,omitzero"``: Description: The description for this custom audience.
- `ContentType` (`string`) — tag ``json:"content_type,omitzero"``: ContentType: Specifies a mandatory content type for claim_objective: TRAVEL, AUTO_OFFER, HOME_LISTING, VEHICLE.
- `OptOutLink` (`string`) — tag ``json:"opt_out_link,omitzero"``: OptOutLink: Your opt-out URL so people can choose not to be targeted.
- `EventSources` (`[]json.RawMessage`) — tag ``json:"event_sources,omitzero"``: EventSources: Event sources the audience is built from: objects with id and type (APP, OFFLINE_EVENTS, PAGE or PIXEL).
- `LookalikeSpec` (`string`) — tag ``json:"lookalike_spec,omitzero"``: LookalikeSpec: Specification for creating a lookalike audience.
- `ProductSetID` (`string`) — tag ``json:"product_set_id,omitzero"``: ProductSetID: The Product Set to target with this audience.
- `RetentionDays` (`*int64`) — tag ``json:"retention_days,omitzero"``: RetentionDays: Number of days to retain audience members.
- `AllowedDomains` (`[]string`) — tag ``json:"allowed_domains,omitzero"``: AllowedDomains: A list of domains that the audience is restricted to.
- `AudienceLabels` (`[]string`) — tag ``json:"audience_labels,omitzero"``: AudienceLabels: Audience lifecycle or customer-segment labels, such as CART_ABANDONERS, RECENT_PURCHASERS or HIGH_VALUE_CUSTOMERS.
- `ClaimObjective` (`string`) — tag ``json:"claim_objective,omitzero"``: ClaimObjective: Specifies the objective of audiences with subtype=CLAIM.
- `RuleAggregation` (`string`) — tag ``json:"rule_aggregation,omitzero"``: RuleAggregation: Optional aggregation applied over the audience rule, such as count or sum; Meta does not document the full expression format; usually omit.
- `UseForProducts` (`[]string`) — tag ``json:"use_for_products,omitzero"``: UseForProducts: Meta products in which the audience is intended to be used: ADS, MARKETING_MESSAGES or both.
- `UseInCampaigns` (`*bool`) — tag ``json:"use_in_campaigns,omitzero"``: UseInCampaigns: Optional campaign-use setting for the audience; Meta does not document its eligibility effects here; usually omit.
- `ActingAccountID` (`string`) — tag ``json:"acting_account_id,omitzero"``: ActingAccountID: Optional numeric ad account identifier used to act on this audience, without act_; Meta does not document further account-selection...
- `CustomAudienceID` (`string`) — tag ``json:"custom_audience_id"``: CustomAudienceID: Numeric ID of the custom audience.
- `EventSourceGroup` (`string`) — tag ``json:"event_source_group,omitzero"``: EventSourceGroup: ID of the event source group the audience is built from.
- `InclusionOperator` (`string`) — tag ``json:"inclusion_operator,omitzero"``: InclusionOperator: Operator combining audience inclusion rules; sent as Meta's inclusionOperator.
- `ParentAudienceID` (`string`) — tag ``json:"parent_audience_id,omitzero"``: ParentAudienceID: Optional existing parent audience identifier; Meta does not document parent-child update rules here; usually omit.
- `RevSharePolicyID` (`string`) — tag ``json:"rev_share_policy_id,omitzero"``: RevSharePolicyID: Optional existing revenue-sharing policy identifier; Meta does not document its use for audience updates; usually omit.
- `CustomerFileSource` (`string`) — tag ``json:"customer_file_source,omitzero"``: CustomerFileSource: Source of customer information in the uploaded file.
- `EnableFetchOrCreate` (`*bool`) — tag ``json:"enable_fetch_or_create,omitzero"``: EnableFetchOrCreate: Optional fetch-or-create flag meant for audience creation.

#### `type UpdateCustomConversionParams` (struct)

```go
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
```

UpdateCustomConversionParams holds input parameters for [Client.UpdateCustomConversion] (METAADS_UPDATE_CUSTOM_CONVERSION).

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitzero"``: Name: New display name for the custom conversion.
- `Description` (`string`) — tag ``json:"description,omitzero"``: Description: New descriptive text for the custom conversion.
- `CustomConversionID` (`string`) — tag ``json:"custom_conversion_id"``: CustomConversionID: Numeric ID of the custom conversion.
- `DefaultConversionValue` (`*float64`) — tag ``json:"default_conversion_value,omitzero"``: DefaultConversionValue: Default value to assign to a conversion, as a number.

#### `type UpdateLeadFormParams` (struct)

```go
type UpdateLeadFormParams struct {
	// Status: Desired form state: ACTIVE, ARCHIVED, DELETED or DRAFT.
	Status string `json:"status,omitzero"`
	// LeadgenFormID: Numeric ID of the lead form.
	LeadgenFormID string `json:"leadgen_form_id"`
}
```

UpdateLeadFormParams holds input parameters for [Client.UpdateLeadForm] (METAADS_UPDATE_LEAD_FORM).

**Campos:**

- `Status` (`string`) — tag ``json:"status,omitzero"``: Status: Desired form state: ACTIVE, ARCHIVED, DELETED or DRAFT.
- `LeadgenFormID` (`string`) — tag ``json:"leadgen_form_id"``: LeadgenFormID: Numeric ID of the lead form.

#### `type UpdatePixelAHPConfigsParams` (struct)

```go
type UpdatePixelAHPConfigsParams struct {
	// AdsPixelID: Numeric ID of the pixel.
	AdsPixelID string `json:"ads_pixel_id"`
	// ApplinkAutosetup: Boolean setting for app-link automatic setup on the Pixel.
	ApplinkAutosetup bool `json:"applink_autosetup"`
}
```

UpdatePixelAHPConfigsParams holds input parameters for [Client.UpdatePixelAHPConfigs] (METAADS_UPDATE_PIXEL_AHP_CONFIGS).

**Campos:**

- `AdsPixelID` (`string`) — tag ``json:"ads_pixel_id"``: AdsPixelID: Numeric ID of the pixel.
- `ApplinkAutosetup` (`bool`) — tag ``json:"applink_autosetup"``: ApplinkAutosetup: Boolean setting for app-link automatic setup on the Pixel.

#### `type UpdatePixelParams` (struct)

```go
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
```

UpdatePixelParams holds input parameters for [Client.UpdatePixel] (METAADS_UPDATE_PIXEL).

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitzero"``: Name: Name of the pixel.
- `AdsPixelID` (`string`) — tag ``json:"ads_pixel_id"``: AdsPixelID: Numeric ID of the pixel.
- `DataUseSetting` (`string`) — tag ``json:"data_use_setting,omitzero"``: DataUseSetting: Setting to capture how pixel data should be used.
- `AutomaticMatchingFields` (`[]string`) — tag ``json:"automatic_matching_fields,omitzero"``: AutomaticMatchingFields: Advanced matching fields for which automatic advanced matching should be enabled.
- `EnableAutomaticMatching` (`*bool`) — tag ``json:"enable_automatic_matching,omitzero"``: EnableAutomaticMatching: Enable automatic advanced matching for the pixel for identity matching purposes.
- `FirstPartyCookieStatus` (`string`) — tag ``json:"first_party_cookie_status,omitzero"``: FirstPartyCookieStatus: First party cookie status to indicate whether first party cookies can be set for this pixel.
- `ServerEventsBusinessIDs` (`[]json.RawMessage`) — tag ``json:"server_events_business_ids,omitzero"``: ServerEventsBusinessIDs: Optional list of existing business IDs for the Pixel's server-events configuration; Meta does not document whether this replaces the...
- `ServerEventsBusinessIDsAdd` (`[]json.RawMessage`) — tag ``json:"server_events_business_ids_add,omitzero"``: ServerEventsBusinessIDsAdd: Optional existing business IDs to add to the Pixel's server-events configuration; Meta does not document the resulting access privileges...
- `ServerEventsBusinessIDsRemove` (`[]json.RawMessage`) — tag ``json:"server_events_business_ids_remove,omitzero"``: ServerEventsBusinessIDsRemove: Optional existing business IDs to remove from the Pixel's server-events configuration; Meta does not document the resulting access...

#### `type UploadAdImageParams` (struct)

```go
type UploadAdImageParams struct {
	// Image: Image to upload. Provide it through this action's file input; the file's name, media type, and bytes are sent to Meta.
	Image json.RawMessage `json:"image"`
	// AdAccountID: ID of the ad account to upload the image to.
	AdAccountID string `json:"ad_account_id"`
}
```

UploadAdImageParams holds input parameters for [Client.UploadAdImage] (METAADS_UPLOAD_AD_IMAGE).

**Campos:**

- `Image` (`json.RawMessage`) — tag ``json:"image"``: Image: Image to upload. Provide it through this action's file input; the file's name, media type, and bytes are sent to Meta.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: ID of the ad account to upload the image to.

#### `type UploadAdVideoCaptionsParams` (struct)

```go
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
```

UploadAdVideoCaptionsParams holds input parameters for [Client.UploadAdVideoCaptions] (METAADS_UPLOAD_AD_VIDEO_CAPTIONS).

**Campos:**

- `AdVideoID` (`string`) — tag ``json:"ad_video_id"``: AdVideoID: Numeric ID of the ad video.
- `CaptionsFile` (`json.RawMessage`) — tag ``json:"captions_file,omitzero"``: CaptionsFile: SubRip (.srt) caption file.
- `DefaultLocale` (`string`) — tag ``json:"default_locale,omitzero"``: DefaultLocale: Default caption locale code, such as en_US.
- `LocalesToDelete` (`[]json.RawMessage`) — tag ``json:"locales_to_delete,omitzero"``: LocalesToDelete: Array of caption locale codes to delete, such as [en_US].

#### `type UploadAdVideoThumbnailsParams` (struct)

```go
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
```

UploadAdVideoThumbnailsParams holds input parameters for [Client.UploadAdVideoThumbnails] (METAADS_UPLOAD_AD_VIDEO_THUMBNAILS).

**Campos:**

- `Source` (`json.RawMessage`) — tag ``json:"source"``: Source: Thumbnail image file to upload.
- `PageID` (`string`) — tag ``json:"page_id"``: PageID: Numeric ID of the Page owning the video.
- `AdVideoID` (`string`) — tag ``json:"ad_video_id"``: AdVideoID: Numeric ID of the ad video.
- `IsPreferred` (`*bool`) — tag ``json:"is_preferred,omitzero"``: IsPreferred: If true, select the uploaded image as the video's preferred thumbnail.

#### `type UploadBusinessImagesParams` (struct)

```go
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
```

UploadBusinessImagesParams holds input parameters for [Client.UploadBusinessImages] (METAADS_UPLOAD_BUSINESS_IMAGES).

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitzero"``: Name: Display name to assign to the uploaded business image.
- `Bytes` (`string`) — tag ``json:"bytes,omitzero"``: Bytes: Base64-encoded image content.
- `Image` (`json.RawMessage`) — tag ``json:"image,omitzero"``: Image: Image file to upload.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Numeric ID of the business.
- `CreativeFolderID` (`string`) — tag ``json:"creative_folder_id"``: CreativeFolderID: Creative folder ID for the uploaded image, returned by METAADS_CREATE_BUSINESS_CREATIVE_FOLDERS.
- `ValidationAdPlacements` (`[]string`) — tag ``json:"validation_ad_placements,omitzero"``: ValidationAdPlacements: Optional array of placement names for image validation; choose listed values.
- `AdPlacementsValidationOnly` (`*bool`) — tag ``json:"ad_placements_validation_only,omitzero"``: AdPlacementsValidationOnly: Optional placement-validation-only flag for the image upload; usually omit.

#### `type UploadBusinessVideosParams` (struct)

```go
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
```

UploadBusinessVideosParams holds input parameters for [Client.UploadBusinessVideos] (METAADS_UPLOAD_BUSINESS_VIDEOS).

**Campos:**

- `Fov` (`*int64`) — tag ``json:"fov,omitzero"``: Fov: Optional video field of view.
- `Guide` (`[]json.RawMessage`) — tag ``json:"guide,omitzero"``: Guide: Optional spherical-video guide as nested integer arrays.
- `Thumb` (`json.RawMessage`) — tag ``json:"thumb,omitzero"``: Thumb: Thumbnail image file to upload with the video.
- `Title` (`string`) — tag ``json:"title,omitzero"``: Title: Title text for the uploaded video.
- `Source` (`json.RawMessage`) — tag ``json:"source,omitzero"``: Source: Video file to upload, supplied as a file input.
- `FileURL` (`string`) — tag ``json:"file_url,omitzero"``: FileURL: Publicly fetchable video URL for Meta to upload.
- `FileSize` (`*int64`) — tag ``json:"file_size,omitzero"``: FileSize: Optional video file size as a nonnegative integer.
- `OgPhrase` (`string`) — tag ``json:"og_phrase,omitzero"``: OgPhrase: Optional Open Graph phrase text.
- `Spherical` (`*bool`) — tag ``json:"spherical,omitzero"``: Spherical: Whether the uploaded video is spherical (360-degree) media.
- `SwapMode` (`string`) — tag ``json:"swap_mode,omitzero"``: SwapMode: Replacement mode; the only supported value is replace.
- `Embeddable` (`*bool`) — tag ``json:"embeddable,omitzero"``: Embeddable: Whether to allow embedding the video.
- `EndOffset` (`*int64`) — tag ``json:"end_offset,omitzero"``: EndOffset: Optional upload end offset as a nonnegative integer.
- `Formatting` (`string`) — tag ``json:"formatting,omitzero"``: Formatting: Video text formatting: MARKDOWN or PLAINTEXT.
- `OgIconID` (`string`) — tag ``json:"og_icon_id,omitzero"``: OgIconID: ID of an existing Open Graph icon.
- `BusinessID` (`string`) — tag ``json:"business_id"``: BusinessID: Numeric ID of the business.
- `Description` (`string`) — tag ``json:"description,omitzero"``: Description: Description text for the uploaded video.
- `OgObjectID` (`string`) — tag ``json:"og_object_id,omitzero"``: OgObjectID: ID of an existing Open Graph object.
- `OriginalFov` (`*int64`) — tag ``json:"original_fov,omitzero"``: OriginalFov: Optional original video field of view.
- `StartOffset` (`*int64`) — tag ``json:"start_offset,omitzero"``: StartOffset: Optional upload start offset as a nonnegative integer.
- `UploadPhase` (`string`) — tag ``json:"upload_phase,omitzero"``: UploadPhase: Upload phase: start, transfer, finish or cancel.
- `WaterfallID` (`string`) — tag ``json:"waterfall_id,omitzero"``: WaterfallID: Existing upload waterfall identifier.
- `ComposerType` (`string`) — tag ``json:"composer_type,omitzero"``: ComposerType: Optional composer type string.
- `GuideEnabled` (`*bool`) — tag ``json:"guide_enabled,omitzero"``: GuideEnabled: Whether to enable the spherical-video guide.
- `InitialPitch` (`*int64`) — tag ``json:"initial_pitch,omitzero"``: InitialPitch: Optional initial spherical-video pitch.
- `IsVoiceClip` (`*bool`) — tag ``json:"is_voice_clip,omitzero"``: IsVoiceClip: Whether the uploaded media is a voice clip.
- `ApplicationID` (`string`) — tag ``json:"application_id,omitzero"``: ApplicationID: ID of an existing Meta app associated with the upload.
- `ContainerType` (`string`) — tag ``json:"container_type,omitzero"``: ContainerType: Video container category, selected from the supported values.
- `CreativeTools` (`string`) — tag ``json:"creative_tools,omitzero"``: CreativeTools: Optional creative-tools string.
- `SlideshowSpec` (`json.RawMessage`) — tag ``json:"slideshow_spec,omitzero"``: SlideshowSpec: Optional slideshow configuration object.
- `InitialHeading` (`*int64`) — tag ``json:"initial_heading,omitzero"``: InitialHeading: Optional initial spherical-video heading.
- `IsAiGenerated` (`*bool`) — tag ``json:"is_ai_generated,omitzero"``: IsAiGenerated: Whether the video is AI-generated.
- `ChunkSessionID` (`string`) — tag ``json:"chunk_session_id,omitzero"``: ChunkSessionID: Existing chunk-upload session identifier.
- `ContentCategory` (`string`) — tag ``json:"content_category,omitzero"``: ContentCategory: Video topic category, selected from the supported values.
- `FrontZRotation` (`*float64`) — tag ``json:"front_z_rotation,omitzero"``: FrontZRotation: Optional front-axis rotation value.
- `PublishEventID` (`string`) — tag ``json:"publish_event_id,omitzero"``: PublishEventID: Existing publish-event ID as a decimal string.
- `ReplaceVideoID` (`string`) — tag ``json:"replace_video_id,omitzero"``: ReplaceVideoID: ID of an existing video to replace rather than create a new asset.
- `VideoFileChunk` (`string`) — tag ``json:"video_file_chunk,omitzero"``: VideoFileChunk: Optional video-chunk string.
- `IsBoostIntended` (`*bool`) — tag ``json:"is_boost_intended,omitzero"``: IsBoostIntended: Whether the video is intended for boosting.
- `IsPartnershipAd` (`*bool`) — tag ``json:"is_partnership_ad,omitzero"``: IsPartnershipAd: Whether the video is for a partnership ad.
- `OgActionTypeID` (`string`) — tag ``json:"og_action_type_id,omitzero"``: OgActionTypeID: ID of an existing Open Graph action type.
- `UploadSessionID` (`string`) — tag ``json:"upload_session_id,omitzero"``: UploadSessionID: Existing video upload session identifier returned by Meta.
- `VideoIDOriginal` (`string`) — tag ``json:"video_id_original,omitzero"``: VideoIDOriginal: ID of an existing original video.
- `CreativeFolderID` (`string`) — tag ``json:"creative_folder_id"``: CreativeFolderID: ID of the destination creative folder, returned in result.id by METAADS_CREATE_BUSINESS_CREATIVE_FOLDERS.
- `FunFactPromptID` (`string`) — tag ``json:"fun_fact_prompt_id,omitzero"``: FunFactPromptID: ID of an existing fun-fact prompt.
- `LocationSourceID` (`string`) — tag ``json:"location_source_id,omitzero"``: LocationSourceID: ID of an existing location source.
- `ComposerEntryTime` (`*int64`) — tag ``json:"composer_entry_time,omitzero"``: ComposerEntryTime: Optional composer entry time.
- `ComposerSessionID` (`string`) — tag ``json:"composer_session_id,omitzero"``: ComposerSessionID: Existing composer session identifier.
- `FunFactToasteeID` (`string`) — tag ``json:"fun_fact_toastee_id,omitzero"``: FunFactToasteeID: Existing fun-fact recipient ID as a decimal string.
- `SelectedAudioSpec` (`json.RawMessage`) — tag ``json:"selected_audio_spec,omitzero"``: SelectedAudioSpec: Optional selected-audio configuration object.
- `VideoStartTimeMs` (`*int64`) — tag ``json:"video_start_time_ms,omitzero"``: VideoStartTimeMs: Optional video start-time value.
- `ComposerEntryPoint` (`string`) — tag ``json:"composer_entry_point,omitzero"``: ComposerEntryPoint: Optional composer entry-point label.
- `TextFormatMetadata` (`string`) — tag ``json:"text_format_metadata,omitzero"``: TextFormatMetadata: Optional text-formatting metadata string.
- `ComposerEntryPicker` (`string`) — tag ``json:"composer_entry_picker,omitzero"``: ComposerEntryPicker: Optional composer entry-picker string.
- `EditDescriptionSpec` (`json.RawMessage`) — tag ``json:"edit_description_spec,omitzero"``: EditDescriptionSpec: Optional description-editing settings object.
- `FisheyeVideoCropped` (`*bool`) — tag ``json:"fisheye_video_cropped,omitzero"``: FisheyeVideoCropped: Optional flag indicating a cropped fisheye video.
- `IsGroupLinkingPost` (`*bool`) — tag ``json:"is_group_linking_post,omitzero"``: IsGroupLinkingPost: Optional group-linking-post flag.
- `ReferencedStickerID` (`string`) — tag ``json:"referenced_sticker_id,omitzero"``: ReferencedStickerID: ID of an existing sticker referenced by the video.
- `PartnershipAdCode` (`string`) — tag ``json:"partnership_ad_ad_code,omitzero"``: PartnershipAdCode: Existing partnership-ad authorization code.
- `ComposerSourceSurface` (`string`) — tag ``json:"composer_source_surface,omitzero"``: ComposerSourceSurface: Optional composer source-surface label.
- `OgSuggestionMechanism` (`string`) — tag ``json:"og_suggestion_mechanism,omitzero"``: OgSuggestionMechanism: Optional Open Graph suggestion-mechanism string.
- `AskedFunFactPromptID` (`string`) — tag ``json:"asked_fun_fact_prompt_id,omitzero"``: AskedFunFactPromptID: Existing fun-fact prompt ID as a decimal string.
- `OriginalProjectionType` (`string`) — tag ``json:"original_projection_type,omitzero"``: OriginalProjectionType: Original spherical-video projection: cubemap, equirectangular or half_equirectangular.
- `TimeSinceOriginalPost` (`*int64`) — tag ``json:"time_since_original_post,omitzero"``: TimeSinceOriginalPost: Optional elapsed time since the original post.
- `UnpublishedContentType` (`string`) — tag ``json:"unpublished_content_type,omitzero"``: UnpublishedContentType: Publication-state category for the content, selected from supported values.
- `ValidationAdPlacements` (`[]string`) — tag ``json:"validation_ad_placements,omitzero"``: ValidationAdPlacements: Array of supported ad-placement names to validate for the video.
- `SourceInstagramMediaID` (`string`) — tag ``json:"source_instagram_media_id,omitzero"``: SourceInstagramMediaID: ID of existing Instagram media used as a source.
- `UploadSettingProperties` (`string`) — tag ``json:"upload_setting_properties,omitzero"``: UploadSettingProperties: Optional upload settings as a string.
- `ComposerSessionEventsLog` (`string`) — tag ``json:"composer_session_events_log,omitzero"``: ComposerSessionEventsLog: Optional composer session log as a string.
- `FbuploaderVideoFileChunk` (`string`) — tag ``json:"fbuploader_video_file_chunk,omitzero"``: FbuploaderVideoFileChunk: Optional uploader video-chunk string.
- `TranscodeSettingProperties` (`string`) — tag ``json:"transcode_setting_properties,omitzero"``: TranscodeSettingProperties: Optional transcoding settings as a string.
- `AdPlacementsValidationOnly` (`*bool`) — tag ``json:"ad_placements_validation_only,omitzero"``: AdPlacementsValidationOnly: Optional flag to validate ad placements only.
- `InstantGameEntryPointData` (`string`) — tag ``json:"instant_game_entry_point_data,omitzero"``: InstantGameEntryPointData: Optional instant-game entry-point data as a string.
- `AudioStoryWaveAnimationHandle` (`string`) — tag ``json:"audio_story_wave_animation_handle,omitzero"``: AudioStoryWaveAnimationHandle: Optional audio-story animation handle.

#### `type UploadCustomAudienceUsersParams` (struct)

```go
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
```

UploadCustomAudienceUsersParams holds input parameters for [Client.UploadCustomAudienceUsers] (METAADS_UPLOAD_CUSTOM_AUDIENCE_USERS).

**Campos:**

- `Payload` (`json.RawMessage`) — tag ``json:"payload,omitzero"``: Payload: Provider payload identifying audience members to add.
- `Session` (`json.RawMessage`) — tag ``json:"session,omitzero"``: Session: Provider session object for multi-batch membership requests, with at most 10,000 users per request.
- `Namespace` (`string`) — tag ``json:"namespace,omitzero"``: Namespace: Optional namespace for audience identifiers; Meta does not document its value format for this upload operation; usually omit.
- `CustomAudienceID` (`string`) — tag ``json:"custom_audience_id"``: CustomAudienceID: Numeric ID of the custom audience.

#### `type UpsertCatalogProductParams` (struct)

```go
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
```

UpsertCatalogProductParams holds input parameters for [Client.UpsertCatalogProduct] (METAADS_UPSERT_CATALOG_PRODUCT).

**Campos:**

- `Mpn` (`string`) — tag ``json:"mpn,omitzero"``: Mpn: Manufacturer part number.
- `URL` (`string`) — tag ``json:"url,omitzero"``: URL: Canonical HTTP or HTTPS product URL, when available.
- `Gtin` (`string`) — tag ``json:"gtin,omitzero"``: Gtin: Global Trade Item Number.
- `Name` (`string`) — tag ``json:"name"``: Name: Product title.
- `Brand` (`string`) — tag ``json:"brand,omitzero"``: Brand: Product brand. Provide brand, gtin, or mpn.
- `Price` (`int64`) — tag ``json:"price"``: Price: Product price as a nonnegative integer in the currency's minor unit.
- `Currency` (`string`) — tag ``json:"currency"``: Currency: Three-letter ISO 4217 currency code.
- `Condition` (`string`) — tag ``json:"condition,omitzero"``: Condition: Product condition.
- `ImageURL` (`string`) — tag ``json:"image_url"``: ImageURL: Primary HTTP or HTTPS product image URL.
- `CatalogID` (`string`) — tag ``json:"catalog_id"``: CatalogID: Numeric Meta product catalog ID.
- `Description` (`string`) — tag ``json:"description,omitzero"``: Description: Product description.
- `RetailerID` (`string`) — tag ``json:"retailer_id"``: RetailerID: Merchant-defined stable product identifier.
- `AllowUpsert` (`*bool`) — tag ``json:"allow_upsert,omitzero"``: AllowUpsert: Whether an existing item with the same retailer_id may be updated.
- `Availability` (`string`) — tag ``json:"availability,omitzero"``: Availability: Product availability.

#### `type ValidateAdAccountTargetingParams` (struct)

```go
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
```

ValidateAdAccountTargetingParams holds input parameters for [Client.ValidateAdAccountTargeting] (METAADS_VALIDATE_AD_ACCOUNT_TARGETING).

**Campos:**

- `After` (`string`) — tag ``json:"after,omitzero"``: After: Opaque cursor from result.paging.cursors.after when result.paging.next is present.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum entries in this page, subject to Meta's endpoint limits.
- `Before` (`string`) — tag ``json:"before,omitzero"``: Before: Opaque cursor for backwards pagination; omit when using after.
- `Fields` (`string`) — tag ``json:"fields,omitzero"``: Fields: Graph fields to return; omitted leaves Meta's default projection unchanged.
- `IDList` (`[]string`) — tag ``json:"id_list,omitzero"``: IDList: List of IDs to validate.
- `NameList` (`[]string`) — tag ``json:"name_list,omitzero"``: NameList: List of names to validate.
- `IsExclusion` (`*bool`) — tag ``json:"is_exclusion,omitzero"``: IsExclusion: Default value: false.
- `AdAccountID` (`string`) — tag ``json:"ad_account_id"``: AdAccountID: Numeric ID of the ad account.
- `TargetingList` (`[]json.RawMessage`) — tag ``json:"targeting_list,omitzero"``: TargetingList: Array of {"type": targeting category such as interests, behaviors or work_employers, "id": integer}.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/meta-ads/examples/campanha-pausada"
```

Command campanha-pausada creates a paused campaign and previews activation.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/meta-ads/examples/coletor-leads"
```

Command coletor-leads downloads paginated leads from a Meta Leadgen Form.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/meta-ads/examples/guardiao-verba"
```

Command guardiao-verba pauses a Meta Ad safely with PauseObject.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/meta-ads/examples/relatorio-cpa-roas"
```

Command relatorio-cpa-roas fetches a 7-day Meta Ads performance report.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/meta-ads/examples/simulador-publico"
```

Command simulador-publico estimates reach for a Meta Ads targeting spec.

