# Publicar conteúdo

O pacote oferece tanto as chamadas diretas das 31 ferramentas quanto atalhos multi-etapa que cuidam de upload pré-assinado, espera até `AVAILABLE` e publicação sem risco de envio duplicado.

## Post de texto (`CreatePost`)

```go
res, _, err := li.CreatePost(ctx, linkedin.CreatePostParams{
	Author:     "urn:li:person:abc123",
	Commentary: "Lançamento da nova versão do nosso serviço.",
	Visibility: "PUBLIC",
})
```

Valores aceitos em `Visibility`: `PUBLIC`, `CONNECTIONS` ou `LOGGED_IN`. Para impedir compartilhamento, passe um ponteiro `true` em `IsReshareDisabledByAuthor`.

### Caracteres reservados no formato "little text" (`EscapeLittleText`)

O campo `Commentary` da Posts API usa o formato ["little text"](https://learn.microsoft.com/en-us/linkedin/marketing/community-management/shares/little-text-format), em que os caracteres `| { } @ [ ] ( ) < > # \ * _ ~` são reservados pelo LinkedIn.

O SDK **não** escapa o texto automaticamente, para preservar menções (`@[Nome](urn:li:...)`) e hashtags que você montar de propósito. Quando quiser enviar texto comum sem risco de o LinkedIn interpretar esses símbolos como formatação, use `linkedin.EscapeLittleText`:

```go
texto := linkedin.EscapeLittleText("Preço (R$ 100) * 2 | [promo]")
res, _, err := li.CreatePost(ctx, linkedin.CreatePostParams{
	Author:     "urn:li:person:abc123",
	Commentary: texto,
	Visibility: "CONNECTIONS",
})
```

Essa regra vale para o `Commentary` de posts da Posts API; a documentação do LinkedIn não aplica esse formato a comentários nem ao compartilhamento de artigos.

## Compartilhar artigo ou URL (`CreateArticleShare`)

```go
res, _, err := li.CreateArticleShare(ctx, linkedin.CreateArticleShareParams{
	Author:     "urn:li:person:abc123",
	Visibility: json.RawMessage(`{"com.linkedin.ugc.MemberNetworkVisibility":"PUBLIC"}`),
	SpecificContent: json.RawMessage(`{
		"com.linkedin.ugc.ShareContent": {
			"shareCommentary": {"text": "Leia nosso guia completo."},
			"shareMediaCategory": "ARTICLE",
			"media": [{"status": "READY", "originalUrl": "https://example.com/guia"}]
		}
	}`),
})
```

## Post com imagem (`PublishImagePost`)

`PublishImagePost` executa todo o fluxo em ordem:

1. Chama `InitializeImageUpload` (`LINKEDIN_INITIALIZE_IMAGE_UPLOAD`) para obter o `ImageURN` e a URL pré-assinada.
2. Envia os bytes da imagem via `Files.PutPresigned` **sem enviar nenhuma chave da Composio** e sem expor a URL pré-assinada em erros ou logs.
3. Consulta `GetImage` (`LINKEDIN_GET_IMAGE`) até o estado chegar a `AVAILABLE`.
4. Publica o post via `CreatePost` anexando `ImageFromURN(res.ImageURN)`.

```go
res, err := li.PublishImagePost(ctx, linkedin.PublishImagePostRequest{
	Author:      "urn:li:person:abc123",
	Commentary:  "Novo diagrama de arquitetura.",
	Body:        imageReader,
	ContentType: "image/png",
})
if err != nil {
	// res.ImageURN e res.Status preservam o progresso parcial.
	return err
}
fmt.Println(res.PostID)
```

### Anexar imagens manualmente com `ImageAttachment`

Em `CreatePostParams.Images`, use `ImageFromURN("urn:li:image:...")` para URNs gerados por `InitializeImageUpload`, ou `ImageFromFile(name, mimeType, s3Key)` para arquivos enviados ao armazenamento da Composio.

## Post com vídeo (`PublishVideoPost`)

`PublishVideoPost` executa `UploadVideo`, aguarda o estado `AVAILABLE` em `GetVideos` e publica via `CreateVideoPost`:

```go
res, err := li.PublishVideoPost(ctx, linkedin.PublishVideoPostRequest{
	Title:      "Demonstração do produto",
	Commentary: "Confira como configurar em 2 minutos.",
	UploadParams: linkedin.UploadVideoParams{
		VideoURL: "https://cdn.example.com/demo.mp4",
	},
})
if err != nil {
	// res.VideoURN e res.Status preservam o progresso parcial.
	return err
}
fmt.Println(res.PostID)
```

## Documentos PDF/PPTX/DOCX (`UploadDocumentAndWait`)

O toolkit LinkedIn da Composio ainda não expõe um parâmetro para publicar um post referenciando um URN de documento (`urn:li:document:...`). Por isso, `UploadDocumentAndWait` inicializa o upload, envia os bytes sem chaves da Composio, aguarda `AVAILABLE` em `GetDocument` e devolve o `DocumentURN` **sem publicar**:

```go
res, err := li.UploadDocumentAndWait(ctx, linkedin.UploadDocumentRequest{
	Owner:       "urn:li:organization:777",
	Body:        pdfReader,
	ContentType: "application/pdf",
})
if err != nil {
	return err
}
fmt.Println(res.DocumentURN, res.Status)
```

## Apagar posts

O toolkit oferece três ações de exclusão; prefira sempre `DeletePost`:

- `DeletePost` (`LINKEDIN_DELETE_POST`): padrão recomendado, aceita URN completo (`urn:li:share:...` ou `urn:li:ugcPost:...`).
- `DeleteSharePost` (`LINKEDIN_DELETE_LINKED_IN_POST`): use somente quando possuir um `share_id` sem prefixo URN.
- `DeleteUGCPost` (`LINKEDIN_DELETE_UGC_POST`): marcada como `Deprecated:` por usar a API legada de UGC Posts.

## Controle de polling

Os intervalos e tentativas de espera em `PublishImagePost`, `PublishVideoPost` e `UploadDocumentAndWait` são configuráveis na criação do cliente:

- `WithPollInterval(d)` (padrão: `3s`, `DefaultPollInterval`)
- `WithMaxPollAttempts(n)` (padrão: `20`, `DefaultMaxPollAttempts`)
