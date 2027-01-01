# Auth (Composio SDK para Go)

Consulta de sessão autenticada, chaves de transferência do keyring e revogação de chaves de API.

### Auth.KeyringTransferKeys

Obtém as chaves de transferência do keyring da conta autenticada na Composio.

**Quando usar:** Use em fluxos de migração ou transferência segura de credenciais suportados pela Composio.

**Rota da API:** `GET /api/v3.1/keyring/transfer_keys`

```go
func (s *AuthService) KeyringTransferKeys(ctx context.Context) (KeyringTransferKeysResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |

**Retorno:** `(KeyringTransferKeysResponse, *Response, error)`. Devolve as chaves de transferência do keyring (KeyringTransferKeysResponse) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ActiveKid` | `string` | Identificação de active k vinculada a KeyringTransferKeysResponse. |
| `Keys` | `[]KeyringTransferKeysResponseKeysItem` | Propriedade keys usada no objeto KeyringTransferKeysResponse da API Composio. |
| `Success` | `bool` | Indica se a operação foi concluída com sucesso. |

**Erros para tratar:**

- `ErrBadRequest`: A Composio recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, slugs e JSON antes de repetir.
- `ErrUnauthorized`: Chave de API ausente, inválida ou revogada (HTTP 401). Verifique se a chave corresponde ao esquema exigido pela rota.
- `ErrForbidden`: A chave configurada não tem acesso a esta rota (HTTP 403). Confirme o uso de WithAPIKey, WithOrgAPIKey ou WithUserAPIKey.
- `ErrNotFound`: Recurso não encontrado (HTTP 404). Confira o identificador, nanoID ou slug informado.
- `ErrRateLimited`: Limite de taxa atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter.
- `ErrServer`: Falha interna temporária da Composio (HTTP 5xx). Leituras repetem conforme o retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou execução com HTTP 2xx, mas a resposta não pôde ser lida. Confira o estado antes de tentar de novo.

**Exemplo:**

```go
res, _, err := client.Auth.KeyringTransferKeys(ctx)
if err != nil {
	return err
}
fmt.Println(res)
```

### Auth.RevokeAPIKey

Revoga imediatamente uma ou mais chaves de API da Composio (rota sem cabeçalho de autenticação). Atenção: não pode ser desfeita e interrompe qualquer integração usando as chaves revogadas.

**Quando usar:** Use ao detectar vazamento de chave ou encerrar definitivamente uma credencial.

**Rota da API:** `POST /api/v3.1/api_key_revocation`

```go
func (s *AuthService) RevokeAPIKey(ctx context.Context, in RevokeAPIKeyRequest) (RevokeAPIKeyResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `in.APIKeys` | `[]string` | Sim | Lista de chaves de API. |

**Retorno:** `(RevokeAPIKeyResponse, *Response, error)`. Devolve a confirmação da revogação (RevokeAPIKeyResponse) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Received` | `bool` | Propriedade received usada no objeto RevokeAPIKeyResponse da API Composio. |

**Erros para tratar:**

- `ErrBadRequest`: A Composio recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, slugs e JSON antes de repetir.
- `ErrUnauthorized`: Chave de API ausente, inválida ou revogada (HTTP 401). Verifique se a chave corresponde ao esquema exigido pela rota.
- `ErrForbidden`: A chave configurada não tem acesso a esta rota (HTTP 403). Confirme o uso de WithAPIKey, WithOrgAPIKey ou WithUserAPIKey.
- `ErrNotFound`: Recurso não encontrado (HTTP 404). Confira o identificador, nanoID ou slug informado.
- `ErrRateLimited`: Limite de taxa atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter.
- `ErrServer`: Falha interna temporária da Composio (HTTP 5xx). Leituras repetem conforme o retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou execução com HTTP 2xx, mas a resposta não pôde ser lida. Confira o estado antes de tentar de novo.

**Exemplo:**

```go
res, _, err := client.Auth.RevokeAPIKey(ctx, composio.RevokeAPIKeyRequest{
	APIKeys: []string{"ak-ficticia-001"},
})
if err != nil {
	return err
}
fmt.Println(res)
```

### Auth.SessionInfo

Consulta os dados da sessão, organização e projeto associados à chave autenticada.

**Quando usar:** Use para verificar qual conta e projeto estão ativos com a chave configurada.

**Rota da API:** `GET /api/v3.1/auth/session/info`

```go
func (s *AuthService) SessionInfo(ctx context.Context) (SessionInfoResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |

**Retorno:** `(SessionInfoResponse, *Response, error)`. Devolve os dados da sessão autenticada (SessionInfoResponse) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `APIKey` | `*SessionInfoResponseAPIKey` | Chave de API protegida em Secret. |
| `OrgMember` | `*SessionInfoResponseOrgMember` | Propriedade org member usada no objeto SessionInfoResponse da API Composio. |
| `Project` | `*SessionInfoResponseProject` | Propriedade project usada no objeto SessionInfoResponse da API Composio. |

**Erros para tratar:**

- `ErrBadRequest`: A Composio recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, slugs e JSON antes de repetir.
- `ErrUnauthorized`: Chave de API ausente, inválida ou revogada (HTTP 401). Verifique se a chave corresponde ao esquema exigido pela rota.
- `ErrForbidden`: A chave configurada não tem acesso a esta rota (HTTP 403). Confirme o uso de WithAPIKey, WithOrgAPIKey ou WithUserAPIKey.
- `ErrNotFound`: Recurso não encontrado (HTTP 404). Confira o identificador, nanoID ou slug informado.
- `ErrRateLimited`: Limite de taxa atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter.
- `ErrServer`: Falha interna temporária da Composio (HTTP 5xx). Leituras repetem conforme o retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou execução com HTTP 2xx, mas a resposta não pôde ser lida. Confira o estado antes de tentar de novo.

**Exemplo:**

```go
info, _, err := client.Auth.SessionInfo(ctx)
if err != nil {
	return err
}
fmt.Println(info.OrgMember)
```

