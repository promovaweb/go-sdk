# Lista de ferramentas do toolkit LinkedIn (31 ações)

Referência das 31 ferramentas do toolkit LinkedIn na Composio cobertas pelo pacote `linkedin`.

- **Fonte oficial**: <https://docs.composio.dev/toolkits/linkedin>
- **Versão fixada padrão (`DefaultVersion`)**: `20261225_00`
- **Data da conferência**: 01/01/2027

| Método Go | Slug Composio | Categoria | Observação |
| --- | --- | --- | --- |
| `CreateArticleShare` | `LINKEDIN_CREATE_ARTICLE_OR_URL_SHARE` | Publicação | Escrita, sem retry |
| `CreateComment` | `LINKEDIN_CREATE_COMMENT_ON_POST` | Comentários | Escrita, sem retry |
| `CreatePost` | `LINKEDIN_CREATE_LINKED_IN_POST` | Publicação | Escrita, sem retry |
| `CreateVideoPost` | `LINKEDIN_CREATE_VIDEO_POST` | Publicação | Escrita, sem retry |
| `DeleteComment` | `LINKEDIN_DELETE_COMMENT` | Comentários | Escrita, sem retry |
| `DeleteSharePost` | `LINKEDIN_DELETE_LINKED_IN_POST` | Exclusão | Usa `share_id` |
| `DeletePost` | `LINKEDIN_DELETE_POST` | Exclusão | Padrão recomendado (`post_urn`) |
| `DeleteUGCPost` | `LINKEDIN_DELETE_UGC_POST` | Exclusão | `Deprecated`, prefira `DeletePost` |
| `GetAdTargetingFacets` | `LINKEDIN_GET_AD_TARGETING_FACETS` | Anúncios | Leitura |
| `GetAudienceCounts` | `LINKEDIN_GET_AUDIENCE_COUNTS` | Anúncios | Leitura |
| `GetCompanyInfo` | `LINKEDIN_GET_COMPANY_INFO` | Organização | Exige escopo de organização |
| `GetDocument` | `LINKEDIN_GET_DOCUMENT` | Mídia | Status de documento |
| `GetGroupDefinition` | `LINKEDIN_GET_GROUP_DEFINITION` | Grupos | Leitura |
| `GetImage` | `LINKEDIN_GET_IMAGE` | Mídia | Status de imagem |
| `GetImages` | `LINKEDIN_GET_IMAGES` | Mídia | Consulta em lote |
| `GetMyInfo` | `LINKEDIN_GET_MY_INFO` | Perfil | Perfil autenticado |
| `GetNetworkSize` | `LINKEDIN_GET_NETWORK_SIZE` | Organização | Exige escopo de organização |
| `GetOrgPageStats` | `LINKEDIN_GET_ORG_PAGE_STATS` | Estatísticas | Exige `r_organization_admin` |
| `GetPerson` | `LINKEDIN_GET_PERSON` | Perfil | Perfil por `person_id` |
| `GetPostContent` | `LINKEDIN_GET_POST_CONTENT` | Publicação | Leitura de post |
| `GetShareStats` | `LINKEDIN_GET_SHARE_STATS` | Estatísticas | Exige `r_organization_admin` |
| `GetVideos` | `LINKEDIN_GET_VIDEOS` | Mídia | Status de vídeo(s) |
| `InitializeDocumentUpload` | `LINKEDIN_INITIALIZE_DOCUMENT_UPLOAD` | Mídia | Escrita, sem retry |
| `InitializeImageUpload` | `LINKEDIN_INITIALIZE_IMAGE_UPLOAD` | Mídia | Escrita, sem retry |
| `ListReactions` | `LINKEDIN_LIST_REACTIONS` | Engajamento | Reações em post/comentário |
| `RegisterImageUpload` | `LINKEDIN_REGISTER_IMAGE_UPLOAD` | Mídia | `Deprecated`, prefira `InitializeImageUpload` |
| `SearchAdTargetingEntities` | `LINKEDIN_SEARCH_AD_TARGETING_ENTITIES` | Anúncios | Leitura |
| `UploadDocument` | `LINKEDIN_UPLOAD_DOCUMENT` | Mídia | Escrita, sem retry |
| `UploadImage` | `LINKEDIN_UPLOAD_IMAGE` | Mídia | Escrita, sem retry |
| `UploadVideo` | `LINKEDIN_UPLOAD_VIDEO` | Mídia | Escrita, sem retry |
| `WhoAmI` | `LINKEDIN_WHO_AM_I` | Perfil | Identidade autenticada |

## Atalhos multi-etapa

Além das 31 ações diretas, o cliente oferece três fluxos completos:

- `PublishImagePost`: `InitializeImageUpload` -> `Files.PutPresigned` -> polling `GetImage` até `AVAILABLE` -> `CreatePost` com `ImageFromURN`.
- `PublishVideoPost`: `UploadVideo` -> polling `GetVideos` até `AVAILABLE` -> `CreateVideoPost`.
- `UploadDocumentAndWait`: `InitializeDocumentUpload` -> `Files.PutPresigned` -> polling `GetDocument` até `AVAILABLE` (sem publicar).
