# Autenticação

> **Atenção — um único token ativo por aplicativo:** na Eduzz, cada usuário ou
> aplicativo pode manter **apenas um `access_token` ativo por vez**. Gerar um
> novo token em `POST https://accounts-api.eduzz.com/oauth/token` invalida
> automaticamente todos os tokens anteriores daquela conta/aplicação. Em
> ambientes com múltiplos servidores ou workers, compartilhe um `TokenStore`
> (por exemplo em Redis ou banco de dados) para evitar que uma instância
> invalide o token da outra.

## Como o SDK coordena o token único

Ao usar `eduzz.ClientCredentials` com `eduzz.TokenAuth`:

1. O cliente guarda o token em memória e reutiliza-o entre goroutines.
2. Apenas uma renovação acontece por vez (single-flight); chamadores simultâneos aguardam respeitando seus próprios `context.Context`.
3. Quando um `TokenStore` é informado, depois de um HTTP `401` o cliente descarta o token recusado apenas se ele ainda for o token em cache (evitando que um `401` atrasado apague um token mais novo) e **relê o `TokenStore` antes de gerar outro token**. Se outro servidor já renovou e salvou um token novo, este servidor passa a usá-lo sem invalidá-lo.
4. Chamadas de leitura (`GET`) que recebem `401` repetem uma única vez com o token atualizado; chamadas de escrita nunca se repetem automaticamente.

```go
source, err := eduzz.ClientCredentials(eduzz.ClientCredentialsConfig{
	ClientID:     os.Getenv("EDUZZ_CLIENT_ID"),
	ClientSecret: eduzz.NewSecret(os.Getenv("EDUZZ_CLIENT_SECRET")),
	Scopes:       []string{"myeduzz_sales_read", "webhook_read"},
	Store:        sharedTokenStore, // recomendado em múltiplos servidores
})
if err != nil {
	return err
}

client, err := eduzz.NewClient(eduzz.WithAuth(eduzz.TokenAuth(source)))
```

### Exemplo de `TokenStore` compartilhado

> **Segurança do armazenamento:** nunca serialize `eduzz.Token` diretamente com
> `json.Marshal` — `eduzz.Secret` sempre emite `"[REDACTED]"` no JSON. Caso o
> `TokenStore` devolva `"[REDACTED]"`, o cliente interrompe a chamada com
> `eduzz.ErrRedactedTokenInStore` em vez de enviar o valor redatado ou emitir
> novos tokens em loop. Persista `token.AccessToken.Reveal()` em um
> armazenamento **cifrado** e com **acesso restrito** (como Redis com TLS/AUTH
> ou banco cifrado) e reconstrua com `eduzz.NewSecret` no `Load`.

```go
type storedToken struct {
	AccessToken string    `json:"access_token"`
	Expiry      time.Time `json:"expiry"`
}

// MemoryTokenStore ilustra o contrato de TokenStore usando Reveal e NewSecret.
// Em produção, substitua o buffer em memória por Redis ou banco cifrado com
// controle de acesso restrito.
type MemoryTokenStore struct {
	mu  sync.Mutex
	raw []byte
}

func (s *MemoryTokenStore) Load(_ context.Context) (eduzz.Token, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.raw) == 0 {
		return eduzz.Token{}, false, nil
	}
	var rec storedToken
	if err := json.Unmarshal(s.raw, &rec); err != nil {
		return eduzz.Token{}, false, err
	}
	return eduzz.Token{
		AccessToken: eduzz.NewSecret(rec.AccessToken),
		Expiry:      rec.Expiry,
	}, true, nil
}

func (s *MemoryTokenStore) Save(_ context.Context, tok eduzz.Token) error {
	b, err := json.Marshal(storedToken{
		AccessToken: tok.AccessToken.Reveal(),
		Expiry:      tok.Expiry,
	})
	if err != nil {
		return err
	}
	s.mu.Lock()
	s.raw = b
	s.mu.Unlock()
	return nil
}
```

## OAuth 2.0 — Authorization Code

Para aplicações que acessam contas de outros produtores:

1. Gere a URL de autorização com `eduzz.AuthorizeURL`:

```go
authURL, err := eduzz.AuthorizeURL(eduzz.AuthorizeURLConfig{
	ClientID:   os.Getenv("EDUZZ_CLIENT_ID"),
	RedirectTo: "https://seu-app.com/oauth/callback",
	Scope:      "myeduzz_sales_read",
	State:      csrfState,
})
```

2. Troque o código recebido no callback com `eduzz.ExchangeCode`:

```go
tokResp, err := eduzz.ExchangeCode(ctx, eduzz.ExchangeCodeConfig{
	ClientID:     os.Getenv("EDUZZ_CLIENT_ID"),
	ClientSecret: eduzz.NewSecret(os.Getenv("EDUZZ_CLIENT_SECRET")),
	Code:         eduzz.NewSecret(codeFromCallback),
	RedirectURI:  "https://seu-app.com/oauth/callback",
})
```

### Contradições registradas na documentação oficial da Eduzz

- **`response_type` vs `responseType`**: na página `GET /oauth/authorize`, a tabela de parâmetros exige `response_type=code`, enquanto o exemplo de URL acima da tabela usa `responseType=code`. O SDK segue a tabela de parâmetros (`response_type=code`).
- **`redirectTo` vs `redirect_uri`**: no `GET /oauth/authorize`, a tabela usa `redirectTo`; no `POST /oauth/token`, o corpo JSON usa `redirect_uri`. O SDK segue cada tabela exatamente.
- **`refresh_token` não utilizado**: o endpoint `POST /oauth/token` devolve `refresh_token`, mas a referência oficial informa que o campo não é utilizado. O SDK mantém o campo encapsulado em `Secret` para segurança.

## Token Pessoal (apenas desenvolvimento)

Para testes rápidos contra sua própria conta no Console da Eduzz:

```go
client, err := eduzz.NewClient(
	eduzz.WithAuth(eduzz.BearerAuth(eduzz.NewSecret(os.Getenv("EDUZZ_ACCESS_TOKEN")))),
)
```

## Proteção de segredos

- Credenciais trafegam encapsuladas em `eduzz.Secret`, que emite `[REDACTED]` em logs, `fmt` e JSON.
- Se o servidor da Eduzz (inclusive o endpoint `/oauth/token`) ecoar `client_secret`, `code` ou o token Bearer na resposta de erro, o SDK substitui automaticamente as variantes crua, escapada para URL e base64 por `[REDACTED]` (para segredos com pelo menos 6 caracteres).
