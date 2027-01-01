# Lista de ferramentas do toolkit YouTube (113 ações)

Referência das 113 ferramentas do toolkit YouTube na Composio cobertas pelo pacote `youtube`.

- **Fonte oficial**: <https://docs.composio.dev/toolkits/youtube>
- **Versão fixada padrão (`DefaultVersion`)**: `20261221_00`
- **Data da conferência**: 01/01/2027

| Método Go | Slug Composio | Categoria | Observação |
| --- | --- | --- | --- |
| `AddVideoToPlaylist` | `YOUTUBE_ADD_VIDEO_TO_PLAYLIST` | Playlists | Escrita, sem retry |
| `BatchGetVideoStats` | `YOUTUBE_BATCH_GET_VIDEO_STATS` | Vídeos | Leitura |
| `BindLiveBroadcast` | `YOUTUBE_BIND_LIVE_BROADCAST` | Lives | Escrita, sem retry |
| `CreateAbuseReport` | `YOUTUBE_CREATE_ABUSE_REPORT` | Moderação | Escrita irreversível, sem retry |
| `CreateAnalyticsGroup` | `YOUTUBE_CREATE_ANALYTICS_GROUP` | Analytics | Escrita, sem retry |
| `CreateAnalyticsGroupItem` | `YOUTUBE_CREATE_ANALYTICS_GROUP_ITEM` | Analytics | Escrita, sem retry |
| `CreateChannelSection` | `YOUTUBE_CREATE_CHANNEL_SECTION` | Canal | Escrita, sem retry |
| `CreateComment` | `YOUTUBE_POST_COMMENT` | Comentários | Escrita irreversível, sem retry |
| `CreateCommentReply` | `YOUTUBE_CREATE_COMMENT_REPLY` | Comentários | Escrita irreversível, sem retry |
| `CreateLiveBroadcast` | `YOUTUBE_CREATE_LIVE_BROADCAST` | Lives | Escrita, sem retry |
| `CreateLiveChatBan` | `YOUTUBE_CREATE_LIVE_CHAT_BAN` | Lives | Escrita irreversível, sem retry |
| `CreateLiveChatMessage` | `YOUTUBE_CREATE_LIVE_CHAT_MESSAGE` | Lives | Escrita irreversível, sem retry |
| `CreateLiveChatModerator` | `YOUTUBE_CREATE_LIVE_CHAT_MODERATOR` | Lives | Escrita, sem retry |
| `CreateLiveStream` | `YOUTUBE_CREATE_LIVE_STREAM` | Lives | Escrita, sem retry |
| `CreatePlaylist` | `YOUTUBE_CREATE_PLAYLIST` | Playlists | Escrita, sem retry |
| `CreatePlaylistImage` | `YOUTUBE_CREATE_PLAYLIST_IMAGE` | Playlists | Escrita, sem retry |
| `CreatePost` | `YOUTUBE_CREATE_POST` | Posts (Piloto) | Escrita irreversível, sem retry |
| `CreateReportingJob` | `YOUTUBE_CREATE_REPORTING_JOB` | Relatórios | Escrita, sem retry |
| `CreateTestItem` | `YOUTUBE_CREATE_TEST_ITEM` | Testes | Escrita, sem retry |
| `CreateThirdPartyLink` | `YOUTUBE_CREATE_THIRD_PARTY_LINK` | Canal | Escrita, sem retry |
| `DeleteAnalyticsGroup` | `YOUTUBE_DELETE_ANALYTICS_GROUP` | Analytics | Exclusão definitiva, sem retry |
| `DeleteAnalyticsGroupItem` | `YOUTUBE_DELETE_ANALYTICS_GROUP_ITEM` | Analytics | Exclusão definitiva, sem retry |
| `DeleteCaptionTrack` | `YOUTUBE_DELETE_CAPTION_TRACK` | Legendas | Exclusão definitiva, sem retry |
| `DeleteChannelSection` | `YOUTUBE_DELETE_CHANNEL_SECTION` | Canal | Exclusão definitiva, sem retry |
| `DeleteComment` | `YOUTUBE_DELETE_COMMENT` | Comentários | Exclusão definitiva, sem retry |
| `DeleteLiveBroadcast` | `YOUTUBE_DELETE_LIVE_BROADCAST` | Lives | Exclusão definitiva, sem retry |
| `DeleteLiveChatBan` | `YOUTUBE_DELETE_LIVE_CHAT_BAN` | Lives | Exclusão definitiva, sem retry |
| `DeleteLiveChatMessage` | `YOUTUBE_DELETE_LIVE_CHAT_MESSAGE` | Lives | Exclusão definitiva, sem retry |
| `DeleteLiveChatModerator` | `YOUTUBE_DELETE_LIVE_CHAT_MODERATOR` | Lives | Exclusão definitiva, sem retry |
| `DeleteLiveStream` | `YOUTUBE_DELETE_LIVE_STREAM` | Lives | Exclusão definitiva, sem retry |
| `DeletePlaylist` | `YOUTUBE_DELETE_PLAYLIST` | Playlists | Exclusão definitiva, sem retry |
| `DeletePlaylistImage` | `YOUTUBE_DELETE_PLAYLIST_IMAGE` | Playlists | Exclusão definitiva, sem retry |
| `DeletePlaylistItem` | `YOUTUBE_DELETE_PLAYLIST_ITEM` | Playlists | Exclusão definitiva, sem retry |
| `DeletePost` | `YOUTUBE_DELETE_POST` | Posts (Piloto) | Exclusão definitiva, sem retry |
| `DeleteReportingJob` | `YOUTUBE_DELETE_REPORTING_JOB` | Relatórios | Exclusão definitiva, sem retry |
| `DeleteThirdPartyLink` | `YOUTUBE_DELETE_THIRD_PARTY_LINK` | Canal | Exclusão definitiva, sem retry |
| `DeleteVideo` | `YOUTUBE_DELETE_VIDEO` | Vídeos | Exclusão definitiva, sem retry |
| `DownloadReportingMedia` | `YOUTUBE_DOWNLOAD_REPORTING_MEDIA` | Relatórios | Leitura |
| `GetChannelActivities` | `YOUTUBE_GET_CHANNEL_ACTIVITIES` | Canal | Leitura |
| `GetChannelIDByHandle` | `YOUTUBE_GET_CHANNEL_ID_BY_HANDLE` | Canal | Leitura |
| `GetChannelStatistics` | `YOUTUBE_GET_CHANNEL_STATISTICS` | Canal | Leitura |
| `GetJobReport` | `YOUTUBE_GET_JOB_REPORT` | Relatórios | Leitura |
| `GetPlaylistsByID` | `YOUTUBE_GET_PLAYLISTS_BY_ID` | Playlists | Leitura |
| `GetReportingJob` | `YOUTUBE_GET_REPORTING_JOB` | Relatórios | Leitura |
| `GetVideoDetailsBatch` | `YOUTUBE_GET_VIDEO_DETAILS_BATCH` | Vídeos | Leitura |
| `GetVideoRating` | `YOUTUBE_GET_VIDEO_RATING` | Vídeos | Leitura |
| `GetVideoTrainability` | `YOUTUBE_GET_VIDEO_TRAINABILITY` | Vídeos | Leitura |
| `InsertLiveBroadcastCuepoint` | `YOUTUBE_INSERT_LIVE_BROADCAST_CUEPOINT` | Lives | Escrita irreversível, sem retry |
| `ListAnalyticsGroupItems` | `YOUTUBE_LIST_ANALYTICS_GROUP_ITEMS` | Analytics | Leitura |
| `ListAnalyticsGroups` | `YOUTUBE_LIST_ANALYTICS_GROUPS` | Analytics | Leitura |
| `ListCaptionTracks` | `YOUTUBE_LIST_CAPTION_TRACK` | Legendas | Leitura |
| `ListChannelMembers` | `YOUTUBE_LIST_CHANNEL_MEMBERS` | Membros | Leitura |
| `ListChannelSections` | `YOUTUBE_LIST_CHANNEL_SECTIONS` | Canal | Leitura |
| `ListChannelVideos` | `YOUTUBE_LIST_CHANNEL_VIDEOS` | Vídeos | Leitura |
| `ListChannels` | `YOUTUBE_LIST_CHANNELS` | Canal | Leitura |
| `ListCommentReplies` | `YOUTUBE_LIST_COMMENTS` | Comentários | Leitura |
| `ListCommentThreads` | `YOUTUBE_LIST_COMMENT_THREADS2` | Comentários | Leitura |
| `ListCommentThreadsLegacy` | `YOUTUBE_LIST_COMMENT_THREADS` | Comentários | `Deprecated`, prefira `ListCommentThreads`; Leitura |
| `ListI18nLanguages` | `YOUTUBE_LIST_I18N_LANGUAGES` | Metadados | Leitura |
| `ListI18nRegions` | `YOUTUBE_LIST_I18N_REGIONS` | Metadados | Leitura |
| `ListJobReports` | `YOUTUBE_LIST_JOB_REPORTS` | Relatórios | Leitura |
| `ListLiveBroadcasts` | `YOUTUBE_LIST_LIVE_BROADCASTS` | Lives | Leitura |
| `ListLiveChatMessages` | `YOUTUBE_LIST_LIVE_CHAT_MESSAGES` | Lives | Leitura |
| `ListLiveChatModerators` | `YOUTUBE_LIST_LIVE_CHAT_MODERATORS` | Lives | Leitura |
| `ListLiveStreams` | `YOUTUBE_LIST_LIVE_STREAMS` | Lives | Leitura |
| `ListMembershipLevels` | `YOUTUBE_LIST_MEMBERSHIP_LEVELS` | Membros | Leitura |
| `ListMostPopularVideos` | `YOUTUBE_LIST_MOST_POPULAR_VIDEOS` | Vídeos | Leitura |
| `ListPlaylistImages` | `YOUTUBE_LIST_PLAYLIST_IMAGES` | Playlists | Leitura |
| `ListPlaylistItems` | `YOUTUBE_LIST_PLAYLIST_ITEMS` | Playlists | Leitura |
| `ListPosts` | `YOUTUBE_LIST_POSTS` | Posts (Piloto) | Leitura |
| `ListRatedVideos` | `YOUTUBE_LIST_RATED_VIDEOS` | Vídeos | Leitura |
| `ListReportTypes` | `YOUTUBE_LIST_REPORT_TYPES` | Relatórios | Leitura |
| `ListReportingJobs` | `YOUTUBE_LIST_REPORTING_JOBS` | Relatórios | Leitura |
| `ListSuperChatEvents` | `YOUTUBE_LIST_SUPER_CHAT_EVENTS` | Lives | Leitura |
| `ListThirdPartyLinks` | `YOUTUBE_LIST_THIRD_PARTY_LINKS` | Canal | Leitura |
| `ListUserPlaylists` | `YOUTUBE_LIST_USER_PLAYLISTS` | Playlists | Leitura |
| `ListUserSubscriptions` | `YOUTUBE_LIST_USER_SUBSCRIPTIONS` | Canal | Leitura |
| `ListVideoAbuseReportReasons` | `YOUTUBE_LIST_VIDEO_ABUSE_REPORT_REASONS` | Moderação | Leitura |
| `ListVideoCategories` | `YOUTUBE_LIST_VIDEO_CATEGORIES` | Metadados | Leitura |
| `LoadCaptions` | `YOUTUBE_LOAD_CAPTIONS` | Legendas | Leitura |
| `MarkCommentAsSpam` | `YOUTUBE_MARK_COMMENT_AS_SPAM` | Comentários | `Deprecated`, prefira `SetCommentModerationStatus`; Escrita irreversível, sem retry |
| `MultipartUploadVideo` | `YOUTUBE_MULTIPART_UPLOAD_VIDEO` | Vídeos | Escrita irreversível, sem retry |
| `QueryAnalytics` | `YOUTUBE_QUERY_ANALYTICS` | Analytics | Leitura |
| `RateVideo` | `YOUTUBE_RATE_VIDEO` | Vídeos | Escrita, sem retry |
| `ReportVideoAbuse` | `YOUTUBE_REPORT_VIDEO_ABUSE` | Moderação | Escrita irreversível, sem retry |
| `Search` | `YOUTUBE_SEARCH_YOU_TUBE` | Busca | Leitura |
| `SetChannelWatermark` | `YOUTUBE_SET_CHANNEL_WATERMARK` | Canal | Escrita, sem retry |
| `SetCommentModerationStatus` | `YOUTUBE_SET_COMMENT_MODERATION_STATUS` | Comentários | Escrita, sem retry |
| `StreamLiveChatMessages` | `YOUTUBE_STREAM_LIVE_CHAT_MESSAGES` | Lives | Leitura |
| `SubscribeChannel` | `YOUTUBE_SUBSCRIBE_CHANNEL` | Canal | Escrita, sem retry |
| `TransitionLiveBroadcast` | `YOUTUBE_TRANSITION_LIVE_BROADCAST` | Lives | Escrita irreversível, sem retry |
| `TransitionLiveChatMessage` | `YOUTUBE_TRANSITION_LIVE_CHAT_MESSAGE` | Lives | Escrita irreversível, sem retry |
| `UnsetChannelWatermark` | `YOUTUBE_UNSET_CHANNEL_WATERMARK` | Canal | Escrita, sem retry |
| `UnsubscribeChannel` | `YOUTUBE_UNSUBSCRIBE_CHANNEL` | Canal | Escrita, sem retry |
| `UpdateAnalyticsGroup` | `YOUTUBE_UPDATE_ANALYTICS_GROUP` | Analytics | Escrita, sem retry |
| `UpdateCaption` | `YOUTUBE_UPDATE_CAPTION` | Legendas | Escrita, sem retry |
| `UpdateChannel` | `YOUTUBE_UPDATE_CHANNEL` | Canal | Escrita, sem retry |
| `UpdateChannelSection` | `YOUTUBE_UPDATE_CHANNEL_SECTION` | Canal | Escrita, sem retry |
| `UpdateComment` | `YOUTUBE_UPDATE_COMMENT` | Comentários | Escrita, sem retry |
| `UpdateLiveBroadcast` | `YOUTUBE_UPDATE_LIVE_BROADCAST` | Lives | Escrita, sem retry |
| `UpdateLiveStream` | `YOUTUBE_UPDATE_LIVE_STREAM` | Lives | Escrita, sem retry |
| `UpdatePlaylist` | `YOUTUBE_UPDATE_PLAYLIST` | Playlists | Escrita, sem retry |
| `UpdatePlaylistImage` | `YOUTUBE_UPDATE_PLAYLIST_IMAGE` | Playlists | Escrita, sem retry |
| `UpdatePlaylistItem` | `YOUTUBE_UPDATE_PLAYLIST_ITEM` | Playlists | Escrita, sem retry |
| `UpdatePost` | `YOUTUBE_UPDATE_POST` | Posts (Piloto) | Escrita, sem retry |
| `UpdateThirdPartyLink` | `YOUTUBE_UPDATE_THIRD_PARTY_LINK` | Canal | Escrita, sem retry |
| `UpdateThumbnail` | `YOUTUBE_UPDATE_THUMBNAIL` | Vídeos | Escrita, sem retry |
| `UpdateVideo` | `YOUTUBE_UPDATE_VIDEO` | Vídeos | Escrita, sem retry |
| `UploadCaptionMedia` | `YOUTUBE_UPLOAD_CAPTION_MEDIA` | Legendas | Escrita, sem retry |
| `UploadCaptionTrack` | `YOUTUBE_UPLOAD_CAPTION_TRACK` | Legendas | Escrita, sem retry |
| `UploadChannelBanner` | `YOUTUBE_UPLOAD_CHANNEL_BANNER` | Canal | Escrita, sem retry |
| `UploadPostImage` | `YOUTUBE_UPLOAD_POST_IMAGE` | Posts (Piloto) | Escrita, sem retry |
| `UploadVideo` | `YOUTUBE_UPLOAD_VIDEO` | Vídeos | Escrita irreversível, sem retry |
