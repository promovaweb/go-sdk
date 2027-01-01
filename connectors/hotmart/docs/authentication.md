# Autenticação

## Produção e Sandbox usam credenciais diferentes

Na Hotmart, ao criar uma credencial no painel **Ferramentas > Credenciais Developers**, você escolhe se ela é de **Produção** ou **Sandbox**. Depois de criada, uma credencial não pode mudar de ambiente.

O endpoint de token (`DefaultTokenURL`, `https://api-sec-vlc.hotmart.com/security/oauth/token`) é o mesmo para os dois ambientes; o tipo da credencial determina o ambiente do `access_token` emitido.

## OAuth 2.0 `client_credentials` no formato da Hotmart

A Hotmart exige o cabeçalho `Authorization: Basic <base64>` **e** os parâmetros `grant_type=client_credentials`, `client_id` e `client_secret` na query string do `POST`, com `Content-Type: application/json` e corpo vazio.

```go
src, err := hotmart.ClientCredentials(hotmart.ClientCredentialsConfig{
	ClientID:     clientID,
	ClientSecret: hotmart.NewSecret(clientSecret),
	// Basic é opcional: se omitido, é calculado como Base64(client_id:client_secret).
	// TokenURL é opcional: padrão hotmart.DefaultTokenURL.
})
```

### Segurança e concorrência

- `ClientSecret`, `Basic`, `PaymentToken`, `Hottok` e credenciais de parceiro usam `hotmart.Secret` (mascarados em logs, `fmt` e JSON).
- Redirecionamentos no endpoint de token são sempre bloqueados para evitar envio da URL com segredos.
- Erros de rede, respostas de erro HTTP (`*APIError`) e avisos de escrita ilegível (`*WriteResponseError`) redigem valores sensíveis com pelo menos 6 caracteres (forma crua, `QueryEscape`, `PathEscape`, `Basic` e URL de token). Valores com menos de 6 caracteres não são substituídos para evitar corromper palavras comuns em mensagens de erro (por exemplo, um `client_id` curto `"id"` transformando `"invalid"` em `"inval[REDACTED]"`).
- Em `401 Unauthorized`, o token revogado é descartado da fonte interna (apenas se ainda for o mesmo em cache): chamadas `GET` tentam uma vez imediatamente com token novo; escritas não se repetem, mas a próxima chamada já renova.
- A renovação é **single-flight**: apenas uma chamada renova o token por vez. Cancelar o `context.Context` de um chamador não interrompe a renovação para os demais chamadores concorrentes.

## Token Bearer externo

Quem já obteve um `access_token` (por exemplo, via Hotmart Autenticação) pode usar `BearerAuth` diretamente:

```go
client, err := hotmart.NewClient(
	hotmart.WithAuth(hotmart.BearerAuth(hotmart.NewSecret(accessToken))),
)
```
