# Conectar a conta no Composio

O LinkedIn exige autenticação OAuth 2.0 gerenciada pela Composio. O tipo de configuração depende do destino das suas publicações: perfil pessoal ou Company Page.

## 1. Perfil pessoal (`urn:li:person:...`)

O aplicativo OAuth gerenciado da própria Composio solicita os escopos `openid`, `profile`, `email` e `w_member_social`. Isso é suficiente para:

- consultar seu perfil (`GetMyInfo`, `WhoAmI`);
- publicar posts de texto, imagem, vídeo e links no seu perfil pessoal;
- comentar e consultar reações em posts do perfil.

Passo a passo:

1. No painel da Composio, abra **Toolkits** e selecione **LinkedIn**.
2. Crie ou use o **Auth Config** gerenciado do LinkedIn.
3. Conecte a conta do usuário (pelo painel ou pela API de `ConnectedAccounts` do `composio-sdk-go`).
4. Copie o identificador `ca_...` da conta conectada e configure `COMPOSIO_LINKEDIN_CONNECTED_ACCOUNT_ID` (ou passe `linkedin.WithConnectedAccountID("ca_...")`).
5. Use `GetMyInfo` ou `WhoAmI` para obter o `sub` do membro e montar o URN `urn:li:person:<sub_ou_id>`.

## 2. Company Pages (`urn:li:organization:...`) e estatísticas

O aplicativo OAuth gerenciado da Composio **não** possui escopos de organização. Chamar ações de Company Page ou estatísticas com ele resulta em erro `403 Forbidden` da API do LinkedIn (`*linkedin.ProviderError`, compatível com `linkedin.ErrProviderAPI`).

Para publicar em páginas de empresa, listar organizações ou ler estatísticas (`GetCompanyInfo`, `GetOrgPageStats`, `GetShareStats`, `GetNetworkSize`), você precisa de um **Custom Auth Config**:

1. Crie um aplicativo no [LinkedIn Developer Portal](https://www.linkedin.com/developers/).
2. Solicite aprovação para o produto **Community Management API** (que habilita `w_organization_social` e `r_organization_admin`).
3. Configure a URL de callback OAuth do seu aplicativo LinkedIn para:
   `https://backend.composio.dev/api/v3/toolkits/auth/callback`
4. Na Composio, cadastre um **Custom Auth Config** para o toolkit `linkedin` informando o Client ID, Client Secret e os escopos aprovados.
5. Conecte a conta de um usuário que tenha papel `ADMINISTRATOR`, `DIRECT_SPONSORED_CONTENT_POSTER` ou `CONTENT_ADMIN` na organização desejada.

## Descobrir seu URN de autor

```go
res, _, err := li.GetMyInfo(ctx, linkedin.GetMyInfoParams{})
if err != nil {
	return err
}
var me struct {
	Sub string `json:"sub"`
}
if err := res.Decode(&me); err != nil {
	return err
}
authorURN := "urn:li:person:" + me.Sub
```

Para organizações administradas pela conta autenticada, use `GetCompanyInfo`:

```go
orgs, _, err := li.GetCompanyInfo(ctx, linkedin.GetCompanyInfoParams{
	Role:  "ADMINISTRATOR",
	State: "APPROVED",
})
```
