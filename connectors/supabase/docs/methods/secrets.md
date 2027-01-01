# Secrets (Supabase SDK para Go)

Gestão de segredos do projeto, chaves de API novas e legadas e configuração da chave raiz do pgsodium.

### Secrets.BulkCreateSecrets

Cria ou sobrescreve em lote variáveis secretas usadas pelas Edge Functions do projeto (valores protegidos em Secret).

**Quando usar:** Sincronize chaves de APIs externas de forma segura durante deploys.

**Rota da API:** `POST /v1/projects/{ref}/secrets`

```go
func (s *SecretsService) BulkCreateSecrets(ctx context.Context, ref string, body []SecretInput) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `body.Name` | `string` | Sim | Nome exibido em secret input. |
| `body.Value` | `Secret` | Sim | Campo de configuração ou resposta referente a value em secret input. |

**Retorno:** `(*Response, error)`. Retorna o *Response HTTP confirmando o cadastro dos segredos.

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
if _, err := mgmt.Secrets.BulkCreateSecrets(ctx, "proj_ref_exemplo", []supabase.SecretInput{
	{Name: "STRIPE_KEY", Value: supabase.NewSecret("sk_test_exemplo")},
}); err != nil {
	return err
}
```

### Secrets.BulkDeleteSecrets

Apaga permanentemente os segredos de Edge Functions cujos nomes são informados, sem retry.

**Quando usar:** Exclua chaves obsoletas após rotacionar credenciais das funções.

**Rota da API:** `DELETE /v1/projects/{ref}/secrets`

```go
func (s *SecretsService) BulkDeleteSecrets(ctx context.Context, ref string, body []string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `body` | `[]string` | Sim | Nomes exatos das variáveis secretas a apagar. |

**Retorno:** `(*Response, error)`. Retorna o *Response HTTP confirmando a remoção.

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
if _, err := mgmt.Secrets.BulkDeleteSecrets(ctx, "proj_ref_exemplo", []string{"OLD_API_KEY"}); err != nil {
	return err
}
```

### Secrets.CreateProjectAPIKey

Cria uma nova chave de API do projeto (publishable ou secret) com valor retornado protegido em Secret.

**Quando usar:** Emita chaves separadas por serviço ou ambiente para facilitar rotação.

**Rota da API:** `POST /v1/projects/{ref}/api-keys`

```go
func (s *SecretsService) CreateProjectAPIKey(ctx context.Context, ref string, body CreateAPIKeyBody, params *SecretsCreateProjectAPIKeyParams) (*APIKeyResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `body.Description` | `*string` | Não | Texto explicativo associado a create apikey. |
| `body.Name` | `string` | Sim | Nome exibido em create apikey. |
| `body.SecretJWTTemplate` | `map[string]json.RawMessage` | Não | Campo de configuração ou resposta referente a secret JWT template em create apikey. |
| `body.Type` | `string` | Sim | Tipo ou categoria classificada em create apikey. |
| `params.Reveal` | `string` | Não | Quando "true", solicita o retorno do valor completo da chave de API. |

**Retorno:** `(*APIKeyResponse, *Response, error)`. APIKeyResponse da chave criada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `APIKey` | `Secret` | Valor da chave de API do projeto protegido em Secret. |
| `Description` | `string` | Texto explicativo associado a apikey. |
| `Hash` | `string` | Campo de configuração ou resposta referente a hash em apikey. |
| `ID` | `string` | Identificador único no contexto de apikey. |
| `InsertedAt` | `string` | Instante de inserção inicial em apikey. |
| `Name` | `string` | Nome exibido em apikey. |
| `Prefix` | `string` | Campo de configuração ou resposta referente a prefix em apikey. |
| `SecretJWTTemplate` | `map[string]json.RawMessage` | Campo de configuração ou resposta referente a secret JWT template em apikey. |
| `Type` | `string` | Tipo ou categoria classificada em apikey. |
| `UpdatedAt` | `string` | Data e hora da última atualização em apikey. |

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
key, _, err := mgmt.Secrets.CreateProjectAPIKey(ctx, "proj_ref_exemplo", supabase.CreateAPIKeyBody{
	Name: "worker-filas",
	Type: "secret",
}, &supabase.SecretsCreateProjectAPIKeyParams{Reveal: "true"})
if err != nil {
	return err
}
fmt.Println(key.ID, key.Prefix)
```

### Secrets.DeleteProjectAPIKey

Exclui permanentemente uma chave de API do projeto (com opção de registrar comprometimento), sem retry.

**Quando usar:** Revogue imediatamente uma chave vazada ou encerrada.

**Rota da API:** `DELETE /v1/projects/{ref}/api-keys/{id}`

```go
func (s *SecretsService) DeleteProjectAPIKey(ctx context.Context, ref string, iD string, params *SecretsDeleteProjectAPIKeyParams) (*APIKeyResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `iD` | `string` | Sim | Identificador da chave de API a remover. |
| `params.Reveal` | `string` | Não | Quando "true", solicita o retorno do valor completo da chave de API. |
| `params.WasCompromised` | `string` | Não | Marca como "true" se a chave excluída foi comprometida. |
| `params.Reason` | `string` | Não | Motivo registrado para a revogação da chave. |

**Retorno:** `(*APIKeyResponse, *Response, error)`. APIKeyResponse confirmando a chave removida.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `APIKey` | `Secret` | Valor da chave de API do projeto protegido em Secret. |
| `Description` | `string` | Texto explicativo associado a apikey. |
| `Hash` | `string` | Campo de configuração ou resposta referente a hash em apikey. |
| `ID` | `string` | Identificador único no contexto de apikey. |
| `InsertedAt` | `string` | Instante de inserção inicial em apikey. |
| `Name` | `string` | Nome exibido em apikey. |
| `Prefix` | `string` | Campo de configuração ou resposta referente a prefix em apikey. |
| `SecretJWTTemplate` | `map[string]json.RawMessage` | Campo de configuração ou resposta referente a secret JWT template em apikey. |
| `Type` | `string` | Tipo ou categoria classificada em apikey. |
| `UpdatedAt` | `string` | Data e hora da última atualização em apikey. |

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
key, _, err := mgmt.Secrets.DeleteProjectAPIKey(ctx, "proj_ref_exemplo", "key_exemplo_001", &supabase.SecretsDeleteProjectAPIKeyParams{
	WasCompromised: "true",
	Reason:         "Rotação preventiva",
})
if err != nil {
	return err
}
fmt.Println(key.ID)
```

### Secrets.GetPgsodiumConfig

Consulta o estado da chave raiz do pgsodium configurada no projeto (protegida em Secret).

**Quando usar:** Verifique a configuração do cofre de criptografia pgsodium.

**Rota da API:** `GET /v1/projects/{ref}/pgsodium`

```go
func (s *SecretsService) GetPgsodiumConfig(ctx context.Context, ref string) (*PgsodiumConfigResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |

**Retorno:** `(*PgsodiumConfigResponse, *Response, error)`. PgsodiumConfigResponse com RootKey em Secret.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `RootKey` | `Secret` | Chave raiz do pgsodium protegida em Secret. |

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
cfg, _, err := mgmt.Secrets.GetPgsodiumConfig(ctx, "proj_ref_exemplo")
if err != nil {
	return err
}
fmt.Println(cfg.RootKey.String())
```

### Secrets.GetProjectAPIKey

Consulta metadados (e opcionalmente o valor em Secret se reveal=true) de uma chave de API do projeto.

**Quando usar:** Inspecione prefixo, tipo e descrição de uma chave específica.

**Rota da API:** `GET /v1/projects/{ref}/api-keys/{id}`

```go
func (s *SecretsService) GetProjectAPIKey(ctx context.Context, ref string, iD string, params *SecretsGetProjectAPIKeyParams) (*APIKeyResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `iD` | `string` | Sim | Identificador da chave de API. |
| `params.Reveal` | `string` | Não | Quando "true", solicita o retorno do valor completo da chave de API. |

**Retorno:** `(*APIKeyResponse, *Response, error)`. APIKeyResponse encontrada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `APIKey` | `Secret` | Valor da chave de API do projeto protegido em Secret. |
| `Description` | `string` | Texto explicativo associado a apikey. |
| `Hash` | `string` | Campo de configuração ou resposta referente a hash em apikey. |
| `ID` | `string` | Identificador único no contexto de apikey. |
| `InsertedAt` | `string` | Instante de inserção inicial em apikey. |
| `Name` | `string` | Nome exibido em apikey. |
| `Prefix` | `string` | Campo de configuração ou resposta referente a prefix em apikey. |
| `SecretJWTTemplate` | `map[string]json.RawMessage` | Campo de configuração ou resposta referente a secret JWT template em apikey. |
| `Type` | `string` | Tipo ou categoria classificada em apikey. |
| `UpdatedAt` | `string` | Data e hora da última atualização em apikey. |

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
key, _, err := mgmt.Secrets.GetProjectAPIKey(ctx, "proj_ref_exemplo", "key_exemplo_001", &supabase.SecretsGetProjectAPIKeyParams{Reveal: "false"})
if err != nil {
	return err
}
fmt.Println(key.Name, key.Type)
```

### Secrets.GetProjectAPIKeys

Lista todas as chaves de API do projeto (publishable, secret e legadas).

**Quando usar:** Audite todas as chaves emitidas para o projeto.

**Rota da API:** `GET /v1/projects/{ref}/api-keys`

```go
func (s *SecretsService) GetProjectAPIKeys(ctx context.Context, ref string, params *SecretsGetProjectAPIKeysParams) ([]APIKeyResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `params.Reveal` | `string` | Não | Quando "true", solicita o retorno do valor completo da chave de API. |

**Retorno:** `([]APIKeyResponse, *Response, error)`. Slice de APIKeyResponse.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `APIKey` | `Secret` | Valor da chave de API do projeto protegido em Secret. |
| `Description` | `string` | Texto explicativo associado a apikey. |
| `Hash` | `string` | Campo de configuração ou resposta referente a hash em apikey. |
| `ID` | `string` | Identificador único no contexto de apikey. |
| `InsertedAt` | `string` | Instante de inserção inicial em apikey. |
| `Name` | `string` | Nome exibido em apikey. |
| `Prefix` | `string` | Campo de configuração ou resposta referente a prefix em apikey. |
| `SecretJWTTemplate` | `map[string]json.RawMessage` | Campo de configuração ou resposta referente a secret JWT template em apikey. |
| `Type` | `string` | Tipo ou categoria classificada em apikey. |
| `UpdatedAt` | `string` | Data e hora da última atualização em apikey. |

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
keys, _, err := mgmt.Secrets.GetProjectAPIKeys(ctx, "proj_ref_exemplo", &supabase.SecretsGetProjectAPIKeysParams{Reveal: "false"})
if err != nil {
	return err
}
fmt.Println(len(keys))
```

### Secrets.GetProjectLegacyAPIKeys

Verifica se as chaves legadas baseadas em JWT (anon e service_role) ainda estão habilitadas (trate HTTP 404).

**Quando usar:** Confirme o status de desligamento das chaves JWT antigas durante a migração para sb_publishable/sb_secret.

**Rota da API:** `GET /v1/projects/{ref}/api-keys/legacy`

```go
func (s *SecretsService) GetProjectLegacyAPIKeys(ctx context.Context, ref string) (*LegacyAPIKeysResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |

**Retorno:** `(*LegacyAPIKeysResponse, *Response, error)`. LegacyAPIKeysResponse indicando Enabled.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Enabled` | `bool` | Indica se o recurso está habilitado em legacy apikeys. |

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
res, _, err := mgmt.Secrets.GetProjectLegacyAPIKeys(ctx, "proj_ref_exemplo")
if err != nil {
	return err
}
fmt.Println(res.Enabled)
```

### Secrets.ListSecrets

Lista os nomes e hashes dos segredos cadastrados para as Edge Functions do projeto.

**Quando usar:** Confira quais variáveis de ambiente secretas existem sem expor seus valores em claro.

**Rota da API:** `GET /v1/projects/{ref}/secrets`

```go
func (s *SecretsService) ListSecrets(ctx context.Context, ref string) ([]SecretResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |

**Retorno:** `([]SecretResponse, *Response, error)`. Slice de SecretResponse com nome e hash.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Name` | `string` | Nome exibido em secret. |
| `UpdatedAt` | `string` | Data e hora da última atualização em secret. |
| `Value` | `Secret` | Campo de configuração ou resposta referente a value em secret. |

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
secs, _, err := mgmt.Secrets.ListSecrets(ctx, "proj_ref_exemplo")
if err != nil {
	return err
}
fmt.Println(len(secs))
```

### Secrets.UpdatePgsodiumRootKey

Substitui a chave raiz do pgsodium. Atenção: trocar a chave pode tornar inacessíveis todos os dados já cifrados anteriormente; nunca repete sozinha.

**Quando usar:** Execute apenas em inicialização ou procedimento planejado de re-criptografia com backup completo.

**Rota da API:** `PUT /v1/projects/{ref}/pgsodium`

```go
func (s *SecretsService) UpdatePgsodiumRootKey(ctx context.Context, ref string, body UpdatePgsodiumConfigBody) (*PgsodiumConfigResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `body.RootKey` | `Secret` | Sim | Chave raiz do pgsodium protegida em Secret. |

**Retorno:** `(*PgsodiumConfigResponse, *Response, error)`. PgsodiumConfigResponse atualizada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `RootKey` | `Secret` | Chave raiz do pgsodium protegida em Secret. |

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
cfg, _, err := mgmt.Secrets.UpdatePgsodiumRootKey(ctx, "proj_ref_exemplo", supabase.UpdatePgsodiumConfigBody{
	RootKey: supabase.NewSecret("0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"),
})
if err != nil {
	return err
}
fmt.Println(cfg.RootKey.String())
```

### Secrets.UpdateProjectAPIKey

Atualiza nome, descrição ou template JWT de uma chave de API do projeto.

**Quando usar:** Renomeie ou documente uma chave existente sem rotacionar seu valor.

**Rota da API:** `PATCH /v1/projects/{ref}/api-keys/{id}`

```go
func (s *SecretsService) UpdateProjectAPIKey(ctx context.Context, ref string, iD string, body UpdateAPIKeyBody, params *SecretsUpdateProjectAPIKeyParams) (*APIKeyResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `iD` | `string` | Sim | Identificador da chave de API. |
| `body.Description` | `*string` | Não | Texto explicativo associado a update apikey. |
| `body.Name` | `*string` | Não | Nome exibido em update apikey. |
| `body.SecretJWTTemplate` | `map[string]json.RawMessage` | Não | Campo de configuração ou resposta referente a secret JWT template em update apikey. |
| `params.Reveal` | `string` | Não | Quando "true", solicita o retorno do valor completo da chave de API. |

**Retorno:** `(*APIKeyResponse, *Response, error)`. APIKeyResponse atualizada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `APIKey` | `Secret` | Valor da chave de API do projeto protegido em Secret. |
| `Description` | `string` | Texto explicativo associado a apikey. |
| `Hash` | `string` | Campo de configuração ou resposta referente a hash em apikey. |
| `ID` | `string` | Identificador único no contexto de apikey. |
| `InsertedAt` | `string` | Instante de inserção inicial em apikey. |
| `Name` | `string` | Nome exibido em apikey. |
| `Prefix` | `string` | Campo de configuração ou resposta referente a prefix em apikey. |
| `SecretJWTTemplate` | `map[string]json.RawMessage` | Campo de configuração ou resposta referente a secret JWT template em apikey. |
| `Type` | `string` | Tipo ou categoria classificada em apikey. |
| `UpdatedAt` | `string` | Data e hora da última atualização em apikey. |

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
desc := "Chave dedicada ao worker de filas"
key, _, err := mgmt.Secrets.UpdateProjectAPIKey(ctx, "proj_ref_exemplo", "key_exemplo_001", supabase.UpdateAPIKeyBody{Description: &desc}, nil)
if err != nil {
	return err
}
fmt.Println(key.Description)
```

### Secrets.UpdateProjectLegacyAPIKeys

Desativa ou reativa as chaves legadas anon e service_role baseadas em JWT (trate HTTP 404).

**Quando usar:** Desligue as chaves legadas depois que todos os clientes migrarem para as chaves novas.

**Rota da API:** `PUT /v1/projects/{ref}/api-keys/legacy`

```go
func (s *SecretsService) UpdateProjectLegacyAPIKeys(ctx context.Context, ref string, params *SecretsUpdateProjectLegacyAPIKeysParams) (*LegacyAPIKeysResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `params.Enabled` | `string` | Não | Indica se o recurso está habilitado em secrets update project legacy apikeys. |

**Retorno:** `(*LegacyAPIKeysResponse, *Response, error)`. LegacyAPIKeysResponse com o novo estado Enabled.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Enabled` | `bool` | Indica se o recurso está habilitado em legacy apikeys. |

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
res, _, err := mgmt.Secrets.UpdateProjectLegacyAPIKeys(ctx, "proj_ref_exemplo", &supabase.SecretsUpdateProjectLegacyAPIKeysParams{Enabled: "false"})
if err != nil {
	return err
}
fmt.Println(res.Enabled)
```

