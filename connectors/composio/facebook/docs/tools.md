# Lista de ferramentas do toolkit Facebook (146 ações)

Referência das 146 ferramentas do toolkit Facebook na Composio cobertas pelo pacote `facebook`.

- **Fonte oficial**: <https://docs.composio.dev/toolkits/facebook>
- **Versão fixada padrão (`DefaultVersion`)**: `20261228_00`
- **Data da conferência**: 01/01/2027

| Método Go | Slug Composio | Categoria | Observação |
| --- | --- | --- | --- |
| `AddPageLocation` | `FACEBOOK_ADD_PAGE_LOCATION` | Páginas | Escrita, sem retry |
| `AssignPageAgency` | `FACEBOOK_ASSIGN_PAGE_AGENCY` | Negócios e Permissões | Escrita, sem retry |
| `AssignPageTask` | `FACEBOOK_ASSIGN_PAGE_TASK` | Negócios e Permissões | Escrita, sem retry |
| `BlockPageUsers` | `FACEBOOK_BLOCK_PAGE_USERS` | Negócios e Permissões | Escrita, sem retry |
| `ConfigureMessengerNLP` | `FACEBOOK_CONFIGURE_MESSENGER_NLP` | Messenger | Escrita, sem retry |
| `CreateAd` | `FACEBOOK_CREATE_AD` | Anúncios | Escrita irreversível, sem retry |
| `CreateAdCreative` | `FACEBOOK_CREATE_AD_CREATIVE` | Anúncios | Escrita irreversível, sem retry |
| `CreateAdSet` | `FACEBOOK_CREATE_AD_SET` | Anúncios | Escrita irreversível, sem retry |
| `CreateBusiness` | `FACEBOOK_CREATE_BUSINESS` | Negócios e Permissões | Escrita, sem retry |
| `CreateComment` | `FACEBOOK_CREATE_COMMENT` | Comentários e Reações | Escrita irreversível, sem retry |
| `CreateMessengerPersona` | `FACEBOOK_CREATE_MESSENGER_PERSONA` | Messenger | Escrita, sem retry |
| `CreateMultiPhotoPost` | `FACEBOOK_CREATE_MULTI_PHOTO_POST` | Fotos e Álbuns | Escrita irreversível, sem retry |
| `CreatePageCanvas` | `FACEBOOK_CREATE_PAGE_CANVAS` | Páginas | Escrita, sem retry |
| `CreatePageCanvasElement` | `FACEBOOK_CREATE_PAGE_CANVAS_ELEMENT` | Páginas | Escrita, sem retry |
| `CreatePageImageCopyright` | `FACEBOOK_CREATE_PAGE_IMAGE_COPYRIGHT` | Fotos e Álbuns | Escrita, sem retry |
| `CreatePageLeadForm` | `FACEBOOK_CREATE_PAGE_LEAD_FORM` | Páginas | Escrita, sem retry |
| `CreatePageLiveVideo` | `FACEBOOK_CREATE_PAGE_LIVE_VIDEO` | Vídeos e Reels | Escrita irreversível, sem retry |
| `CreatePageMessageTemplate` | `FACEBOOK_CREATE_PAGE_MESSAGE_TEMPLATE` | Messenger | Escrita, sem retry |
| `CreatePhotoPost` | `FACEBOOK_CREATE_PHOTO_POST` | Fotos e Álbuns | Escrita irreversível, sem retry |
| `CreatePost` | `FACEBOOK_CREATE_POST` | Publicações | Escrita irreversível, sem retry |
| `CreateVideoPost` | `FACEBOOK_CREATE_VIDEO_POST` | Vídeos e Reels | Escrita irreversível, sem retry |
| `DeleteComment` | `FACEBOOK_DELETE_COMMENT` | Comentários e Reações | Exclusão definitiva, sem retry |
| `DeleteMessengerPersona` | `FACEBOOK_DELETE_MESSENGER_PERSONA` | Messenger | Exclusão definitiva, sem retry |
| `DeleteMessengerProfileProperties` | `FACEBOOK_DELETE_MESSENGER_PROFILE_PROPERTIES` | Messenger | Exclusão definitiva, sem retry |
| `DeletePageMessageTemplate` | `FACEBOOK_DELETE_PAGE_MESSAGE_TEMPLATE` | Messenger | Exclusão definitiva, sem retry |
| `DeletePost` | `FACEBOOK_DELETE_POST` | Publicações | Exclusão definitiva, sem retry |
| `ExtendMessengerThreadControl` | `FACEBOOK_EXTEND_MESSENGER_THREAD_CONTROL` | Messenger | Escrita, sem retry |
| `GenerateAdPreview` | `FACEBOOK_GENERATE_AD_PREVIEW` | Anúncios | Escrita, sem retry |
| `GetAdAccountDeliveryEstimate` | `FACEBOOK_GET_AD_ACCOUNT_DELIVERY_ESTIMATE` | Anúncios | Leitura |
| `GetAdInsights` | `FACEBOOK_GET_AD_INSIGHTS` | Anúncios | Leitura |
| `GetAdSetDeliveryEstimate` | `FACEBOOK_GET_AD_SET_DELIVERY_ESTIMATE` | Anúncios | Leitura |
| `GetComment` | `FACEBOOK_GET_COMMENT` | Comentários e Reações | Leitura |
| `GetComments` | `FACEBOOK_GET_COMMENTS` | Comentários e Reações | Leitura |
| `GetConversationMessages` | `FACEBOOK_GET_CONVERSATION_MESSAGES` | Messenger | Leitura |
| `GetCurrentUser` | `FACEBOOK_GET_CURRENT_USER` | Negócios e Permissões | Leitura |
| `GetGraphObject` | `FACEBOOK_GET_GRAPH_OBJECT` | Graph e Utilitários | Leitura |
| `GetGraphObjects` | `FACEBOOK_GET_GRAPH_OBJECTS` | Graph e Utilitários | Leitura |
| `GetMessageDetails` | `FACEBOOK_GET_MESSAGE_DETAILS` | Messenger | Leitura |
| `GetMessengerCallPermissions` | `FACEBOOK_GET_MESSENGER_CALL_PERMISSIONS` | Messenger | Leitura |
| `GetMessengerCallSettings` | `FACEBOOK_GET_MESSENGER_CALL_SETTINGS` | Messenger | Leitura |
| `GetMessengerPersona` | `FACEBOOK_GET_MESSENGER_PERSONA` | Messenger | Leitura |
| `GetMessengerProfile` | `FACEBOOK_GET_MESSENGER_PROFILE` | Messenger | Leitura |
| `GetMessengerThreadOwner` | `FACEBOOK_GET_MESSENGER_THREAD_OWNER` | Messenger | Leitura |
| `GetPageChatPlugin` | `FACEBOOK_GET_PAGE_CHAT_PLUGIN` | Messenger | Leitura |
| `GetPageConfiguration` | `FACEBOOK_GET_PAGE_CONFIGURATION` | Páginas | Leitura |
| `GetPageConversations` | `FACEBOOK_GET_PAGE_CONVERSATIONS` | Messenger | Leitura |
| `GetPageCustomUserSettings` | `FACEBOOK_GET_PAGE_CUSTOM_USER_SETTINGS` | Páginas | Leitura |
| `GetPageDetails` | `FACEBOOK_GET_PAGE_DETAILS` | Páginas | Leitura; resposta pode incluir `access_token` da Página |
| `GetPageInsights` | `FACEBOOK_GET_PAGE_INSIGHTS` | Métricas | Leitura |
| `GetPageMessagingFeatureReview` | `FACEBOOK_GET_PAGE_MESSAGING_FEATURE_REVIEW` | Páginas | Leitura |
| `GetPageMessagingOptimizationEligibility` | `FACEBOOK_GET_PAGE_MESSAGING_OPTIMIZATION_ELIGIBILITY` | Páginas | Leitura |
| `GetPagePhotos` | `FACEBOOK_GET_PAGE_PHOTOS` | Fotos e Álbuns | Leitura |
| `GetPagePosts` | `FACEBOOK_GET_PAGE_POSTS` | Publicações | Leitura |
| `GetPageProfilePicture` | `FACEBOOK_GET_PAGE_PROFILE_PICTURE` | Páginas | Leitura |
| `GetPageRoles` | `FACEBOOK_GET_PAGE_ROLES` | Negócios e Permissões | Leitura |
| `GetPageShopSetupStatus` | `FACEBOOK_GET_PAGE_SHOP_SETUP_STATUS` | Páginas | Leitura |
| `GetPageTaggedPosts` | `FACEBOOK_GET_PAGE_TAGGED_POSTS` | Publicações | Leitura |
| `GetPageVideos` | `FACEBOOK_GET_PAGE_VIDEOS` | Vídeos e Reels | Leitura |
| `GetPost` | `FACEBOOK_GET_POST` | Publicações | Leitura |
| `GetPostInsights` | `FACEBOOK_GET_POST_INSIGHTS` | Métricas | Leitura |
| `GetPostReactions` | `FACEBOOK_GET_POST_REACTIONS` | Comentários e Reações | Leitura |
| `GetResumableUploadOffset` | `FACEBOOK_GET_RESUMABLE_UPLOAD_OFFSET` | Vídeos e Reels | Leitura |
| `GetScheduledPosts` | `FACEBOOK_GET_SCHEDULED_POSTS` | Publicações | Leitura |
| `GetUserPages` | `FACEBOOK_GET_USER_PAGES` | Páginas | `Deprecated`, prefira `ListManagedPages`; Leitura; resposta pode incluir `access_token` da Página |
| `LikePostOrComment` | `FACEBOOK_LIKE_POST_OR_COMMENT` | Comentários e Reações | Escrita, sem retry |
| `ListAdAccountCampaigns` | `FACEBOOK_LIST_AD_ACCOUNT_CAMPAIGNS` | Anúncios | Leitura |
| `ListAdAccounts` | `FACEBOOK_LIST_AD_ACCOUNTS` | Anúncios | Leitura |
| `ListAds` | `FACEBOOK_LIST_ADS` | Anúncios | Leitura |
| `ListAlbumPhotos` | `FACEBOOK_LIST_ALBUM_PHOTOS` | Fotos e Álbuns | Leitura |
| `ListAssignedAdAccounts` | `FACEBOOK_LIST_ASSIGNED_AD_ACCOUNTS` | Anúncios | Leitura |
| `ListBusinessAdAccounts` | `FACEBOOK_LIST_BUSINESS_AD_ACCOUNTS` | Anúncios | Leitura |
| `ListBusinesses` | `FACEBOOK_LIST_BUSINESSES` | Negócios e Permissões | Leitura |
| `ListClientPages` | `FACEBOOK_LIST_CLIENT_PAGES` | Páginas | Leitura |
| `ListGlobalBrandChildPages` | `FACEBOOK_LIST_GLOBAL_BRAND_CHILD_PAGES` | Páginas | Leitura |
| `ListManagedPages` | `FACEBOOK_LIST_MANAGED_PAGES` | Páginas | Leitura; resposta pode incluir `access_token` da Página |
| `ListMessengerLeadForms` | `FACEBOOK_LIST_MESSENGER_LEAD_FORMS` | Messenger | Leitura |
| `ListMessengerPersonas` | `FACEBOOK_LIST_MESSENGER_PERSONAS` | Messenger | Leitura |
| `ListObjectAttachments` | `FACEBOOK_LIST_OBJECT_ATTACHMENTS` | Graph e Utilitários | Leitura |
| `ListObjectLikes` | `FACEBOOK_LIST_OBJECT_LIKES` | Graph e Utilitários | Leitura |
| `ListOwnedAdAccounts` | `FACEBOOK_LIST_OWNED_AD_ACCOUNTS` | Anúncios | Leitura |
| `ListOwnedPages` | `FACEBOOK_LIST_OWNED_PAGES` | Páginas | Leitura |
| `ListPageAdsPosts` | `FACEBOOK_LIST_PAGE_ADS_POSTS` | Anúncios | Leitura |
| `ListPageAgencies` | `FACEBOOK_LIST_PAGE_AGENCIES` | Páginas | Leitura |
| `ListPageAlbums` | `FACEBOOK_LIST_PAGE_ALBUMS` | Fotos e Álbuns | Leitura |
| `ListPageAssignedUsers` | `FACEBOOK_LIST_PAGE_ASSIGNED_USERS` | Negócios e Permissões | Leitura |
| `ListPageAuthoredPosts` | `FACEBOOK_LIST_PAGE_AUTHORED_POSTS` | Publicações | Leitura |
| `ListPageBlockedUsers` | `FACEBOOK_LIST_PAGE_BLOCKED_USERS` | Negócios e Permissões | Leitura |
| `ListPageCallToActions` | `FACEBOOK_LIST_PAGE_CALL_TO_ACTIONS` | Páginas | Leitura |
| `ListPageCanvasElements` | `FACEBOOK_LIST_PAGE_CANVAS_ELEMENTS` | Páginas | Leitura |
| `ListPageCanvases` | `FACEBOOK_LIST_PAGE_CANVASES` | Páginas | Leitura |
| `ListPageCrosspostPages` | `FACEBOOK_LIST_PAGE_CROSSPOST_PAGES` | Publicações | Leitura |
| `ListPageCustomLabels` | `FACEBOOK_LIST_PAGE_CUSTOM_LABELS` | Páginas | Leitura |
| `ListPageEvents` | `FACEBOOK_LIST_PAGE_EVENTS` | Páginas | Leitura |
| `ListPageImageCopyrights` | `FACEBOOK_LIST_PAGE_IMAGE_COPYRIGHTS` | Fotos e Álbuns | Leitura |
| `ListPageLeadgenForms` | `FACEBOOK_LIST_PAGE_LEADGEN_FORMS` | Páginas | Leitura |
| `ListPageLikedPages` | `FACEBOOK_LIST_PAGE_LIKED_PAGES` | Páginas | Leitura |
| `ListPageLocations` | `FACEBOOK_LIST_PAGE_LOCATIONS` | Páginas | Leitura |
| `ListPageMediaFingerprints` | `FACEBOOK_LIST_PAGE_MEDIA_FINGERPRINTS` | Páginas | Leitura |
| `ListPageMessageTemplates` | `FACEBOOK_LIST_PAGE_MESSAGE_TEMPLATES` | Messenger | Leitura |
| `ListPageProductCatalogs` | `FACEBOOK_LIST_PAGE_PRODUCT_CATALOGS` | Páginas | Leitura |
| `ListPageRecommendations` | `FACEBOOK_LIST_PAGE_RECOMMENDATIONS` | Páginas | Leitura |
| `ListPageReels` | `FACEBOOK_LIST_PAGE_REELS` | Vídeos e Reels | Leitura |
| `ListPageStories` | `FACEBOOK_LIST_PAGE_STORIES` | Publicações | Leitura |
| `ListPageSubscribedApps` | `FACEBOOK_LIST_PAGE_SUBSCRIBED_APPS` | Páginas | Leitura |
| `ListPageTabs` | `FACEBOOK_LIST_PAGE_TABS` | Páginas | Leitura |
| `ListPageVideoPlaylists` | `FACEBOOK_LIST_PAGE_VIDEO_PLAYLISTS` | Vídeos e Reels | Leitura |
| `ListPageVisitorPosts` | `FACEBOOK_LIST_PAGE_VISITOR_POSTS` | Publicações | Leitura |
| `ListPermissions` | `FACEBOOK_LIST_PERMISSIONS` | Negócios e Permissões | Leitura |
| `ListPublishedPagePosts` | `FACEBOOK_LIST_PUBLISHED_PAGE_POSTS` | Publicações | Leitura |
| `ListVideoCaptions` | `FACEBOOK_LIST_VIDEO_CAPTIONS` | Vídeos e Reels | Leitura |
| `ListVideoTags` | `FACEBOOK_LIST_VIDEO_TAGS` | Vídeos e Reels | Leitura |
| `ListVideoThumbnails` | `FACEBOOK_LIST_VIDEO_THUMBNAILS` | Vídeos e Reels | Leitura |
| `MarkMessageSeen` | `FACEBOOK_MARK_MESSAGE_SEEN` | Messenger | Escrita, sem retry |
| `PassMessengerThreadControl` | `FACEBOOK_PASS_MESSENGER_THREAD_CONTROL` | Messenger | Escrita, sem retry |
| `PublishPagePhotoStory` | `FACEBOOK_PUBLISH_PAGE_PHOTO_STORY` | Fotos e Álbuns | Escrita irreversível, sem retry |
| `PublishPageReel` | `FACEBOOK_PUBLISH_PAGE_REEL` | Vídeos e Reels | Escrita irreversível, sem retry |
| `PublishScheduledPost` | `FACEBOOK_PUBLISH_SCHEDULED_POST` | Publicações | Escrita irreversível, sem retry |
| `RefreshURLScrape` | `FACEBOOK_REFRESH_URL_SCRAPE` | Graph e Utilitários | Escrita, sem retry |
| `ReleaseMessengerThreadControl` | `FACEBOOK_RELEASE_MESSENGER_THREAD_CONTROL` | Messenger | Escrita, sem retry |
| `RemovePageLocation` | `FACEBOOK_REMOVE_PAGE_LOCATION` | Páginas | Exclusão definitiva, sem retry |
| `RemovePageTask` | `FACEBOOK_REMOVE_PAGE_TASK` | Negócios e Permissões | Exclusão definitiva, sem retry |
| `RequestMessengerThreadControl` | `FACEBOOK_REQUEST_MESSENGER_THREAD_CONTROL` | Messenger | Escrita, sem retry |
| `ReschedulePost` | `FACEBOOK_RESCHEDULE_POST` | Publicações | Escrita, sem retry |
| `SearchAdTargetingOptions` | `FACEBOOK_SEARCH_AD_TARGETING_OPTIONS` | Anúncios | Leitura |
| `SearchGeographicTargetingLocations` | `FACEBOOK_SEARCH_GEOGRAPHIC_TARGETING_LOCATIONS` | Anúncios | Leitura |
| `SearchPages` | `FACEBOOK_SEARCH_PAGES` | Páginas | Leitura |
| `SendMediaMessage` | `FACEBOOK_SEND_MEDIA_MESSAGE` | Messenger | Escrita irreversível, sem retry |
| `SendMessage` | `FACEBOOK_SEND_MESSAGE` | Messenger | Escrita irreversível, sem retry |
| `SetPageProfilePicture` | `FACEBOOK_SET_PAGE_PROFILE_PICTURE` | Páginas | Escrita, sem retry |
| `SetVideoThumbnail` | `FACEBOOK_SET_VIDEO_THUMBNAIL` | Vídeos e Reels | Escrita, sem retry |
| `StartResumableUpload` | `FACEBOOK_START_RESUMABLE_UPLOAD` | Vídeos e Reels | Escrita, sem retry |
| `SubscribePageApp` | `FACEBOOK_SUBSCRIBE_PAGE_APP` | Páginas | Escrita, sem retry |
| `TakeMessengerThreadControl` | `FACEBOOK_TAKE_MESSENGER_THREAD_CONTROL` | Messenger | Escrita, sem retry |
| `ToggleTypingIndicator` | `FACEBOOK_TOGGLE_TYPING_INDICATOR` | Messenger | Escrita, sem retry |
| `UnblockPageUser` | `FACEBOOK_UNBLOCK_PAGE_USER` | Negócios e Permissões | Escrita, sem retry |
| `UnlikePostOrComment` | `FACEBOOK_UNLIKE_POST_OR_COMMENT` | Comentários e Reações | Escrita, sem retry |
| `UpdateComment` | `FACEBOOK_UPDATE_COMMENT` | Comentários e Reações | Escrita, sem retry |
| `UpdateMessengerProfile` | `FACEBOOK_UPDATE_MESSENGER_PROFILE` | Messenger | Escrita, sem retry |
| `UpdatePageConfiguration` | `FACEBOOK_UPDATE_PAGE_CONFIGURATION` | Páginas | `Deprecated`, prefira `UpdatePageSettings`; Escrita, sem retry |
| `UpdatePageSettings` | `FACEBOOK_UPDATE_PAGE_SETTINGS` | Páginas | Escrita, sem retry |
| `UpdatePost` | `FACEBOOK_UPDATE_POST` | Publicações | Escrita, sem retry |
| `UploadAlbumPhoto` | `FACEBOOK_UPLOAD_ALBUM_PHOTO` | Fotos e Álbuns | Escrita irreversível, sem retry |
| `UploadPhoto` | `FACEBOOK_UPLOAD_PHOTO` | Fotos e Álbuns | `Deprecated`, prefira `CreatePhotoPost`; Escrita irreversível, sem retry |
| `UploadPhotosBatch` | `FACEBOOK_UPLOAD_PHOTOS_BATCH` | Fotos e Álbuns | Escrita irreversível, sem retry |
| `UploadResumableFile` | `FACEBOOK_UPLOAD_RESUMABLE_FILE` | Páginas | Escrita, sem retry |
| `UploadVideo` | `FACEBOOK_UPLOAD_VIDEO` | Vídeos e Reels | `Deprecated`, prefira `CreateVideoPost`; Escrita irreversível, sem retry |
