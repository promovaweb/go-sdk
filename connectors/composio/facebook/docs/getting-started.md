# Primeiros passos

O pacote `facebook` cobre todas as 146 ações do toolkit Facebook na Composio e oferece seis atalhos de alto nível voltados exclusivamente para **Páginas do Facebook** (perfis pessoais não são suportados).

## Instalação

```bash
go get github.com/promovaweb/go-sdk/connectors/composio/facebook@latest
```

## Criar o cliente

### A partir de variáveis de ambiente

```go
client, err := facebook.NewClientFromEnv()
```

Variáveis lidas:

- `COMPOSIO_API_KEY` (obrigatória, lida pelo `composio-sdk-go`)
- `COMPOSIO_FACEBOOK_CONNECTED_ACCOUNT_ID` (opcional, ex.: `ca_...`)
- `COMPOSIO_FACEBOOK_USER_ID` (opcional)
- `COMPOSIO_FACEBOOK_VERSION` (opcional, padrão `"20261228_00"`)

### Compartilhando um `*composio.Client`

Se o seu programa usa mais de um serviço pelo Composio, crie uma única conexão base e compartilhe entre os pacotes:

```go
base, err := composio.NewClientFromEnv()
if err != nil {
	log.Fatal(err)
}

fb, err := facebook.NewClient(
	base,
	facebook.WithConnectedAccountID("ca_sua_conta"),
)
```

## Listar Páginas gerenciadas (e cuidado com `Raw`)

```go
res, err := client.ListPages(ctx, facebook.ListPagesInput{
	MaxPages: 5,
	MaxItems: 50,
})
```

> **Segurança:** três ações do toolkit podem retornar o **token de acesso da Página** (`access_token`) no JSON da Meta: `ListManagedPages` (`FACEBOOK_LIST_MANAGED_PAGES`), `GetPageDetails` (`FACEBOOK_GET_PAGE_DETAILS`) e `GetUserPages` (`FACEBOOK_GET_USER_PAGES`, obsoleta). Por isso, `ManagedPage` **não** inclui campo de token e nem `String()`, `GoString()`, `%v`, `%+v` ou `%#v` de `ManagedPage` e `ListPagesResult` imprimem tokens. Porém, `ListPagesResult.Raw`, `ListPagesResult.PageRaw` e `ToolResult.Data` nessas três ações preservam o JSON original devolvido pela API e **podem conter o token da Página** — trate esses campos como dado sensível e nunca os registre em logs nem em respostas públicas.

`ListPages` percorre páginas até `MaxPages` (padrão 10) ou até acumular ao menos `MaxItems` Páginas — sem descartar Páginas já lidas da última página buscada, para que `NextCursor` nunca pule registros. Cada página buscada é registrada em `LogIDs` e `PageRaw`.

## Ações de anúncios

O toolkit da Composio inclui 16 ações de anúncios (`CreateAd`, `CreateAdSet`, `CreateAdCreative`, `ListAdAccounts`, `GetAdInsights` e relacionadas), marcadas na categoria **Anúncios** em [Lista de ferramentas](tools.md). Elas exigem a permissão `ads_management` e podem ativar gasto real quando `status` é `ACTIVE`. Um pacote separado e dedicado a Meta Ads atenderá esse fluxo com atalhos próprios.
