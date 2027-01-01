# Limites e permissões do LinkedIn

## Escopos OAuth e tipos de conta

- **Perfil pessoal (`urn:li:person:...`)**: atendido pelo aplicativo OAuth gerenciado da Composio (`openid`, `profile`, `email`, `w_member_social`).
- **Company Pages (`urn:li:organization:...`) e estatísticas**: exigem `w_organization_social` e `r_organization_admin` aprovados na **Community Management API** do LinkedIn, em um **Custom Auth Config** na Composio. O usuário conectado precisa ter papel `ADMINISTRATOR`, `DIRECT_SPONSORED_CONTENT_POSTER` ou `CONTENT_ADMIN` na página.
- **Segmentação de anúncios (`GetAdTargetingFacets`, `GetAudienceCounts`, `SearchAdTargetingEntities`)**: exigem permissões da Marketing API no aplicativo LinkedIn.

## Mídias e formatos

- **Imagens em `CreatePost`**: o campo `Images` aceita de 1 a 20 itens via `ImageFromURN` (URN gerado por `InitializeImageUpload`) ou `ImageFromFile` (objeto de arquivo enviado ao armazenamento da Composio).
- **Documentos (PDF, PPTX, DOCX)**: `UploadDocumentAndWait` envia o documento e aguarda `AVAILABLE`, mas não publica o post porque o toolkit LinkedIn na Composio ainda não expõe parâmetro para publicar post com `urn:li:document:...`.
- **Vídeos**: `PublishVideoPost` aguarda o processamento atingir `AVAILABLE` antes de chamar `CreateVideoPost`. Vídeos grandes podem exigir aumentar `WithMaxPollAttempts` ou `WithPollInterval`.
- **Estados de mídia**: `AVAILABLE` (pronto), `PROCESSING` (em processamento), `WAITING_UPLOAD` (aguardando bytes) e `PROCESSING_FAILED` (falha terminal).

## Versão fixada do toolkit

Na Composio Platform API v3.1, omitir o campo `version` executa `latest`, que pode alterar parâmetros sem aviso. Por isso, toda chamada envia `DefaultVersion` (`"20261225_00"`). Para atualizar ou fixar outra versão, use `WithVersion("...")` ou `COMPOSIO_LINKEDIN_VERSION`.

## Ações marcadas como `Deprecated`

Dois slugs marcados como legados na documentação do toolkit LinkedIn existem por compatibilidade e trazem comentário `Deprecated:`:

- `DeleteUGCPost` (`LINKEDIN_DELETE_UGC_POST`): prefira `DeletePost` (`LINKEDIN_DELETE_POST`).
- `RegisterImageUpload` (`LINKEDIN_REGISTER_IMAGE_UPLOAD`): prefira `InitializeImageUpload` (`LINKEDIN_INITIALIZE_IMAGE_UPLOAD`) ou `PublishImagePost`.

Os atalhos multi-etapa do pacote usam apenas os slugs atuais.
