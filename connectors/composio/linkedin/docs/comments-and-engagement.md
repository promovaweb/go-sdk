# Comentários e reações

## Criar comentário (`CreateComment`)

Para comentar em um post ou responder a um comentário existente:

```go
res, _, err := li.CreateComment(ctx, linkedin.CreateCommentParams{
	Actor:     "urn:li:person:abc123",
	Object:    "urn:li:share:987654321",
	TargetURN: "urn:li:share:987654321",
	Message:   json.RawMessage(`{"text":"Ótimo resumo!"}`),
})
```

Para responder a outro comentário (comentário aninhado), informe também `ParentComment` com o URN do comentário pai.

## Apagar comentário (`DeleteComment`)

```go
_, _, err := li.DeleteComment(ctx, linkedin.DeleteCommentParams{
	CommentID: "comment_123",
	EntityURN: "urn:li:share:987654321",
	Actor:     "urn:li:organization:777", // opcional: informe ao apagar em nome de organização
})
```

## Listar reações (`ListReactions`)

```go
count := int64(50)
res, _, err := li.ListReactions(ctx, linkedin.ListReactionsParams{
	Entity: "urn:li:share:987654321",
	Sort:   "CHRONOLOGICAL",
	Count:  &count,
})
```

## Ler post e estatísticas

- `GetPostContent`: recupera o conteúdo de um post (`urn:li:share:...` ou `urn:li:ugcPost:...`).
- `GetShareStats`: estatísticas de compartilhamentos de uma organização.
- `GetOrgPageStats`: estatísticas de página de organização por granularidade (`DAY` ou `MONTH`).
- `GetNetworkSize`: tamanho da rede/seguidores de uma organização.

Essas consultas de organização exigem Custom Auth Config com `r_organization_admin` (veja [Conectar a conta no Composio](connect-account.md)).

## Sobre mensagens diretas (InMail / DMs)

O toolkit LinkedIn publicado pela Composio (versão fixada `20261225_00`, 31 ferramentas) **não inclui** ações para enviar ou ler mensagens diretas (DMs/InMail). A cobertura de interação social do toolkit é composta por posts, artigos, mídias, comentários, reações, perfis, organizações e segmentação de anúncios. Consulte a [lista completa de ferramentas](tools.md).
