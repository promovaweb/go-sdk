# AuthConfig (Supabase SDK para Go)

Configuração do Supabase Auth, chaves de assinatura JWT, provedores SSO SAML e integrações Third-Party Auth.

### AuthConfig.CreateLegacySigningKey

Importa o segredo JWT legado do projeto como uma chave de assinatura ativa (rota sujeita a remoção futura; trate HTTP 404).

**Quando usar:** Use durante a migração do segredo JWT antigo para o modelo de chaves de assinatura rotacionáveis.

**Rota da API:** `POST /v1/projects/{ref}/config/auth/signing-keys/legacy`

```go
func (s *AuthConfigService) CreateLegacySigningKey(ctx context.Context, ref string) (*SigningKeyResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |

**Retorno:** `(*SigningKeyResponse, *Response, error)`. SigningKeyResponse descrevendo a chave importada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Algorithm` | `string` | Campo de configuração ou resposta referente a algorithm em signing key. |
| `CreatedAt` | `string` | Data e hora de criação registrada em signing key. |
| `ID` | `string` | Identificador único no contexto de signing key. |
| `PublicJWK` | `json.RawMessage` | Campo de configuração ou resposta referente a public JWKS em signing key. |
| `Status` | `string` | Estado operacional atual em signing key. |
| `UpdatedAt` | `string` | Data e hora da última atualização em signing key. |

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
key, _, err := mgmt.Auth.CreateLegacySigningKey(ctx, "proj_ref_exemplo")
if err != nil {
	return err
}
fmt.Println(key.ID, key.Status)
```

### AuthConfig.CreateProjectSigningKey

Cria uma nova chave de assinatura JWT em estado standby para rotação sem indisponibilidade.

**Quando usar:** Prepare uma nova chave antes de promovê-la a ativa com AuthConfig.UpdateProjectSigningKey.

**Rota da API:** `POST /v1/projects/{ref}/config/auth/signing-keys`

```go
func (s *AuthConfigService) CreateProjectSigningKey(ctx context.Context, ref string, body CreateSigningKeyBody) (*SigningKeyResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `body.Algorithm` | `string` | Sim | Campo de configuração ou resposta referente a algorithm em create signing key. |
| `body.PrivateJWK.Alg` | `*string` | Não | Campo de configuração ou resposta referente a alg em create signing key body private jwk. |
| `body.PrivateJWK.D` | `*string` | Não | Campo de configuração ou resposta referente a d em create signing key body private jwk. |
| `body.PrivateJWK.Dp` | `*string` | Não | Campo de configuração ou resposta referente a dp em create signing key body private jwk. |
| `body.PrivateJWK.Dq` | `*string` | Não | Campo de configuração ou resposta referente a dq em create signing key body private jwk. |
| `body.PrivateJWK.E` | `*string` | Não | Campo de configuração ou resposta referente a e em create signing key body private jwk. |
| `body.PrivateJWK.Ext` | `*bool` | Não | Campo de configuração ou resposta referente a ext em create signing key body private jwk. |
| `body.PrivateJWK.KeyOps` | `[]string` | Não | Campo de configuração ou resposta referente a key ops em create signing key body private jwk. |
| `body.PrivateJWK.Kid` | `*string` | Não | Campo de configuração ou resposta referente a kid em create signing key body private jwk. |
| `body.PrivateJWK.Kty` | `*string` | Não | Campo de configuração ou resposta referente a kty em create signing key body private jwk. |
| `body.PrivateJWK.N` | `*string` | Não | Campo de configuração ou resposta referente a n em create signing key body private jwk. |
| `body.PrivateJWK.P` | `*string` | Não | Campo de configuração ou resposta referente a p em create signing key body private jwk. |
| `body.PrivateJWK.Q` | `*string` | Não | Campo de configuração ou resposta referente a q em create signing key body private jwk. |
| `body.PrivateJWK.Qi` | `*string` | Não | Campo de configuração ou resposta referente a qi em create signing key body private jwk. |
| `body.PrivateJWK.Use` | `*string` | Não | Campo de configuração ou resposta referente a use em create signing key body private jwk. |
| `body.PrivateJWK.Crv` | `*string` | Não | Campo de configuração ou resposta referente a crv em create signing key body private jwk. |
| `body.PrivateJWK.X` | `*string` | Não | Campo de configuração ou resposta referente a x em create signing key body private jwk. |
| `body.PrivateJWK.Y` | `*string` | Não | Campo de configuração ou resposta referente a y em create signing key body private jwk. |
| `body.PrivateJWK.K` | `*string` | Não | Campo de configuração ou resposta referente a k em create signing key body private jwk. |
| `body.Status` | `*string` | Não | Estado operacional atual em create signing key. |

**Retorno:** `(*SigningKeyResponse, *Response, error)`. SigningKeyResponse da nova chave criada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Algorithm` | `string` | Campo de configuração ou resposta referente a algorithm em signing key. |
| `CreatedAt` | `string` | Data e hora de criação registrada em signing key. |
| `ID` | `string` | Identificador único no contexto de signing key. |
| `PublicJWK` | `json.RawMessage` | Campo de configuração ou resposta referente a public JWKS em signing key. |
| `Status` | `string` | Estado operacional atual em signing key. |
| `UpdatedAt` | `string` | Data e hora da última atualização em signing key. |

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
key, _, err := mgmt.Auth.CreateProjectSigningKey(ctx, "proj_ref_exemplo", supabase.CreateSigningKeyBody{Algorithm: "ES256"})
if err != nil {
	return err
}
fmt.Println(key.ID)
```

### AuthConfig.CreateProjectTPAIntegration

Cadastra uma integração de autenticação de terceiros (Third-Party Auth via OIDC ou JWKS).

**Quando usar:** Permita que tokens emitidos por provedores como Clerk, Auth0 ou Firebase acessem seu projeto Supabase.

**Rota da API:** `POST /v1/projects/{ref}/config/auth/third-party-auth`

```go
func (s *AuthConfigService) CreateProjectTPAIntegration(ctx context.Context, ref string, body CreateThirdPartyAuthBody) (*ThirdPartyAuth, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `body.CustomJWKS` | `json.RawMessage` | Não | Campo de configuração ou resposta referente a custom JWKS em create third party auth. |
| `body.JWKSURL` | `*string` | Não | Campo de configuração ou resposta referente a jwksurl em create third party auth. |
| `body.OIDCIssuerURL` | `*string` | Não | Campo de configuração ou resposta referente a oidc issuer URL em create third party auth. |

**Retorno:** `(*ThirdPartyAuth, *Response, error)`. ThirdPartyAuth criada com ID.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `CustomJWKS` | `json.RawMessage` | Campo de configuração ou resposta referente a custom JWKS em third party auth. |
| `ID` | `string` | Identificador único no contexto de third party auth. |
| `InsertedAt` | `string` | Instante de inserção inicial em third party auth. |
| `JWKSURL` | `string` | Campo de configuração ou resposta referente a jwksurl em third party auth. |
| `OIDCIssuerURL` | `string` | Campo de configuração ou resposta referente a oidc issuer URL em third party auth. |
| `ResolvedAt` | `string` | Campo de configuração ou resposta referente a resolved at em third party auth. |
| `ResolvedJWKS` | `json.RawMessage` | Campo de configuração ou resposta referente a resolved JWKS em third party auth. |
| `Type` | `string` | Tipo ou categoria classificada em third party auth. |
| `UpdatedAt` | `string` | Data e hora da última atualização em third party auth. |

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
issuer := "https://auth.example.com"
tpa, _, err := mgmt.Auth.CreateProjectTPAIntegration(ctx, "proj_ref_exemplo", supabase.CreateThirdPartyAuthBody{OIDCIssuerURL: &issuer})
if err != nil {
	return err
}
fmt.Println(tpa.ID)
```

### AuthConfig.CreateSSOProvider

Cria um novo provedor de Single Sign-On (SAML 2.0) no Auth do projeto.

**Quando usar:** Configure login corporativo SAML vinculando domínios e metadados XML/URL.

**Rota da API:** `POST /v1/projects/{ref}/config/auth/sso/providers`

```go
func (s *AuthConfigService) CreateSSOProvider(ctx context.Context, ref string, body CreateProviderBody) (*CreateProviderResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `body.AttributeMapping.Keys` | `map[string]CreateProviderBodyAttributeMappingKeysValue` | Sim | Campo de configuração ou resposta referente a keys em create provider body attribute mapping. |
| `body.DedicatedScope` | `*bool` | Não | Campo de configuração ou resposta referente a dedicated scope em create provider. |
| `body.Domains` | `[]string` | Não | Campo de configuração ou resposta referente a domains em create provider. |
| `body.MetadataURL` | `*string` | Não | Campo de configuração ou resposta referente a metadata URL em create provider. |
| `body.MetadataXML` | `*string` | Não | Campo de configuração ou resposta referente a metadata xml em create provider. |
| `body.NameIDFormat` | `*string` | Não | Campo de configuração ou resposta referente a name identificador format em create provider. |
| `body.Type` | `string` | Sim | Tipo ou categoria classificada em create provider. |

**Retorno:** `(*CreateProviderResponse, *Response, error)`. CreateProviderResponse com o UUID e configuração SAML do provedor.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `CreatedAt` | `string` | Data e hora de criação registrada em create provider. |
| `Domains` | `[]CreateProviderResponseDomainsItem` | Campo de configuração ou resposta referente a domains em create provider. |
| `ID` | `string` | Identificador único no contexto de create provider. |
| `SAML` | `*CreateProviderResponseSAML` | Campo de configuração ou resposta referente a SAML em create provider. |
| `UpdatedAt` | `string` | Data e hora da última atualização em create provider. |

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
metaURL := "https://idp.example.com/saml/metadata.xml"
prov, _, err := mgmt.Auth.CreateSSOProvider(ctx, "proj_ref_exemplo", supabase.CreateProviderBody{
	Type:        "saml",
	MetadataURL: &metaURL,
	Domains:     []string{"example.com"},
})
if err != nil {
	return err
}
fmt.Println(prov.ID)
```

### AuthConfig.DeleteProjectTPAIntegration

Remove permanentemente uma integração Third-Party Auth do projeto.

**Quando usar:** Desative a aceitação de tokens de um provedor de identidade externo.

**Rota da API:** `DELETE /v1/projects/{ref}/config/auth/third-party-auth/{tpa_id}`

```go
func (s *AuthConfigService) DeleteProjectTPAIntegration(ctx context.Context, ref string, tPAID string) (*ThirdPartyAuth, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `tPAID` | `string` | Sim | Identificador da integração Third-Party Auth. |

**Retorno:** `(*ThirdPartyAuth, *Response, error)`. ThirdPartyAuth removida.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `CustomJWKS` | `json.RawMessage` | Campo de configuração ou resposta referente a custom JWKS em third party auth. |
| `ID` | `string` | Identificador único no contexto de third party auth. |
| `InsertedAt` | `string` | Instante de inserção inicial em third party auth. |
| `JWKSURL` | `string` | Campo de configuração ou resposta referente a jwksurl em third party auth. |
| `OIDCIssuerURL` | `string` | Campo de configuração ou resposta referente a oidc issuer URL em third party auth. |
| `ResolvedAt` | `string` | Campo de configuração ou resposta referente a resolved at em third party auth. |
| `ResolvedJWKS` | `json.RawMessage` | Campo de configuração ou resposta referente a resolved JWKS em third party auth. |
| `Type` | `string` | Tipo ou categoria classificada em third party auth. |
| `UpdatedAt` | `string` | Data e hora da última atualização em third party auth. |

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
tpa, _, err := mgmt.Auth.DeleteProjectTPAIntegration(ctx, "proj_ref_exemplo", "tpa_exemplo_001")
if err != nil {
	return err
}
fmt.Println(tpa.ID)
```

### AuthConfig.DeleteSSOProvider

Remove permanentemente um provedor SSO SAML pelo seu UUID.

**Quando usar:** Encerre o login corporativo SAML de um domínio no projeto.

**Rota da API:** `DELETE /v1/projects/{ref}/config/auth/sso/providers/{provider_id}`

```go
func (s *AuthConfigService) DeleteSSOProvider(ctx context.Context, ref string, providerID string) (*DeleteProviderResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `providerID` | `string` | Sim | UUID do provedor SSO. |

**Retorno:** `(*DeleteProviderResponse, *Response, error)`. DeleteProviderResponse confirmando o provedor excluído.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `CreatedAt` | `string` | Data e hora de criação registrada em delete provider. |
| `Domains` | `[]DeleteProviderResponseDomainsItem` | Campo de configuração ou resposta referente a domains em delete provider. |
| `ID` | `string` | Identificador único no contexto de delete provider. |
| `SAML` | `*DeleteProviderResponseSAML` | Campo de configuração ou resposta referente a SAML em delete provider. |
| `UpdatedAt` | `string` | Data e hora da última atualização em delete provider. |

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
del, _, err := mgmt.Auth.DeleteSSOProvider(ctx, "proj_ref_exemplo", "prov_exemplo_001")
if err != nil {
	return err
}
fmt.Println(del.ID)
```

### AuthConfig.GetAuthServiceConfig

Lê todas as configurações do Supabase Auth (provedores OAuth, SMTP, MFA, hooks, senhas e limites).

**Quando usar:** Audite ou faça backup das configurações de autenticação do projeto.

**Rota da API:** `GET /v1/projects/{ref}/config/auth`

```go
func (s *AuthConfigService) GetAuthServiceConfig(ctx context.Context, ref string) (*AuthConfigResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |

**Retorno:** `(*AuthConfigResponse, *Response, error)`. AuthConfigResponse com todos os parâmetros ativos do Auth.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `APIMaxRequestDuration` | `int64` | Campo de configuração ou resposta referente a API max request duration em auth config. |
| `CustomOAUTHEnabled` | `bool` | Campo de configuração ou resposta referente a custom OAuth enabled em auth config. |
| `CustomOAUTHMaxProviders` | `int64` | Campo de configuração ou resposta referente a custom OAuth max providers em auth config. |
| `DBMaxPoolSize` | `int64` | Campo de configuração ou resposta referente a do banco max pool size em auth config. |
| `DBMaxPoolSizeUnit` | `string` | Campo de configuração ou resposta referente a do banco max pool size unit em auth config. |
| `DisableSignup` | `bool` | Quando true, bloqueia novos cadastros públicos no Supabase Auth. |
| `ExternalAnonymousUsersEnabled` | `bool` | Habilita ou desabilita autenticação via usuários anônimos no projeto. |
| `ExternalAppleAdditionalClientIDS` | `string` | Lista adicional de Client IDs aceitos para Apple. |
| `ExternalAppleClientID` | `string` | Identificador Client ID OAuth do provedor Apple. |
| `ExternalAppleEmailOptional` | `bool` | Permite login via Apple mesmo sem e-mail verificado. |
| `ExternalAppleEnabled` | `bool` | Habilita ou desabilita autenticação via Apple no projeto. |
| `ExternalAppleSecret` | `Secret` | Segredo OAuth do provedor Apple protegido em Secret. |
| `ExternalAzureClientID` | `string` | Identificador Client ID OAuth do provedor Azure AD. |
| `ExternalAzureEmailOptional` | `bool` | Permite login via Azure AD mesmo sem e-mail verificado. |
| `ExternalAzureEnabled` | `bool` | Habilita ou desabilita autenticação via Azure AD no projeto. |
| `ExternalAzureSecret` | `Secret` | Segredo OAuth do provedor Azure AD protegido em Secret. |
| `ExternalAzureURL` | `string` | URL base do servidor Azure AD configurado para login. |
| `ExternalBitbucketClientID` | `string` | Identificador Client ID OAuth do provedor Bitbucket. |
| `ExternalBitbucketEmailOptional` | `bool` | Permite login via Bitbucket mesmo sem e-mail verificado. |
| `ExternalBitbucketEnabled` | `bool` | Habilita ou desabilita autenticação via Bitbucket no projeto. |
| `ExternalBitbucketSecret` | `Secret` | Segredo OAuth do provedor Bitbucket protegido em Secret. |
| `ExternalDiscordClientID` | `string` | Identificador Client ID OAuth do provedor Discord. |
| `ExternalDiscordEmailOptional` | `bool` | Permite login via Discord mesmo sem e-mail verificado. |
| `ExternalDiscordEnabled` | `bool` | Habilita ou desabilita autenticação via Discord no projeto. |
| `ExternalDiscordSecret` | `Secret` | Segredo OAuth do provedor Discord protegido em Secret. |
| `ExternalEmailEnabled` | `bool` | Habilita ou desabilita autenticação via E-mail no projeto. |
| `ExternalEmailMagicLinkDisabled` | `bool` | Desativa login por link mágico no fluxo de E-mail. |
| `ExternalFacebookClientID` | `string` | Identificador Client ID OAuth do provedor Facebook. |
| `ExternalFacebookEmailOptional` | `bool` | Permite login via Facebook mesmo sem e-mail verificado. |
| `ExternalFacebookEnabled` | `bool` | Habilita ou desabilita autenticação via Facebook no projeto. |
| `ExternalFacebookSecret` | `Secret` | Segredo OAuth do provedor Facebook protegido em Secret. |
| `ExternalFigmaClientID` | `string` | Identificador Client ID OAuth do provedor Figma. |
| `ExternalFigmaEmailOptional` | `bool` | Permite login via Figma mesmo sem e-mail verificado. |
| `ExternalFigmaEnabled` | `bool` | Habilita ou desabilita autenticação via Figma no projeto. |
| `ExternalFigmaSecret` | `Secret` | Segredo OAuth do provedor Figma protegido em Secret. |
| `ExternalGithubClientID` | `string` | Identificador Client ID OAuth do provedor GitHub. |
| `ExternalGithubEmailOptional` | `bool` | Permite login via GitHub mesmo sem e-mail verificado. |
| `ExternalGithubEnabled` | `bool` | Habilita ou desabilita autenticação via GitHub no projeto. |
| `ExternalGithubSecret` | `Secret` | Segredo OAuth do provedor GitHub protegido em Secret. |
| `ExternalGitlabClientID` | `string` | Identificador Client ID OAuth do provedor GitLab. |
| `ExternalGitlabEmailOptional` | `bool` | Permite login via GitLab mesmo sem e-mail verificado. |
| `ExternalGitlabEnabled` | `bool` | Habilita ou desabilita autenticação via GitLab no projeto. |
| `ExternalGitlabSecret` | `Secret` | Segredo OAuth do provedor GitLab protegido em Secret. |
| `ExternalGitlabURL` | `string` | URL base do servidor GitLab configurado para login. |
| `ExternalGoogleAdditionalClientIDS` | `string` | Lista adicional de Client IDs aceitos para Google. |
| `ExternalGoogleClientID` | `string` | Identificador Client ID OAuth do provedor Google. |
| `ExternalGoogleEmailOptional` | `bool` | Permite login via Google mesmo sem e-mail verificado. |
| `ExternalGoogleEnabled` | `bool` | Habilita ou desabilita autenticação via Google no projeto. |
| `ExternalGoogleSecret` | `Secret` | Segredo OAuth do provedor Google protegido em Secret. |
| `ExternalGoogleSkipNonceCheck` | `bool` | Ignora a checagem de nonce em tokens OIDC do Google. |
| `ExternalKakaoClientID` | `string` | Identificador Client ID OAuth do provedor Kakao. |
| `ExternalKakaoEmailOptional` | `bool` | Permite login via Kakao mesmo sem e-mail verificado. |
| `ExternalKakaoEnabled` | `bool` | Habilita ou desabilita autenticação via Kakao no projeto. |
| `ExternalKakaoSecret` | `Secret` | Segredo OAuth do provedor Kakao protegido em Secret. |
| `ExternalKeycloakClientID` | `string` | Identificador Client ID OAuth do provedor Keycloak. |
| `ExternalKeycloakEmailOptional` | `bool` | Permite login via Keycloak mesmo sem e-mail verificado. |
| `ExternalKeycloakEnabled` | `bool` | Habilita ou desabilita autenticação via Keycloak no projeto. |
| `ExternalKeycloakSecret` | `Secret` | Segredo OAuth do provedor Keycloak protegido em Secret. |
| `ExternalKeycloakURL` | `string` | URL base do servidor Keycloak configurado para login. |
| `ExternalLinkedinOIDCClientID` | `string` | Identificador Client ID OAuth do provedor LinkedIn OIDC. |
| `ExternalLinkedinOIDCEmailOptional` | `bool` | Permite login via LinkedIn OIDC mesmo sem e-mail verificado. |
| `ExternalLinkedinOIDCEnabled` | `bool` | Habilita ou desabilita autenticação via LinkedIn OIDC no projeto. |
| `ExternalLinkedinOIDCSecret` | `Secret` | Segredo OAuth do provedor LinkedIn OIDC protegido em Secret. |
| `ExternalNotionClientID` | `string` | Identificador Client ID OAuth do provedor Notion. |
| `ExternalNotionEmailOptional` | `bool` | Permite login via Notion mesmo sem e-mail verificado. |
| `ExternalNotionEnabled` | `bool` | Habilita ou desabilita autenticação via Notion no projeto. |
| `ExternalNotionSecret` | `Secret` | Segredo OAuth do provedor Notion protegido em Secret. |
| `ExternalPhoneEnabled` | `bool` | Habilita ou desabilita autenticação via Telefone no projeto. |
| `ExternalSlackClientID` | `string` | Identificador Client ID OAuth do provedor Slack. |
| `ExternalSlackEmailOptional` | `bool` | Permite login via Slack mesmo sem e-mail verificado. |
| `ExternalSlackEnabled` | `bool` | Habilita ou desabilita autenticação via Slack no projeto. |
| `ExternalSlackOIDCClientID` | `string` | Identificador Client ID OAuth do provedor Slack OIDC. |
| `ExternalSlackOIDCEmailOptional` | `bool` | Permite login via Slack OIDC mesmo sem e-mail verificado. |
| `ExternalSlackOIDCEnabled` | `bool` | Habilita ou desabilita autenticação via Slack OIDC no projeto. |
| `ExternalSlackOIDCSecret` | `Secret` | Segredo OAuth do provedor Slack OIDC protegido em Secret. |
| `ExternalSlackSecret` | `Secret` | Segredo OAuth do provedor Slack protegido em Secret. |
| `ExternalSpotifyClientID` | `string` | Identificador Client ID OAuth do provedor Spotify. |
| `ExternalSpotifyEmailOptional` | `bool` | Permite login via Spotify mesmo sem e-mail verificado. |
| `ExternalSpotifyEnabled` | `bool` | Habilita ou desabilita autenticação via Spotify no projeto. |
| `ExternalSpotifySecret` | `Secret` | Segredo OAuth do provedor Spotify protegido em Secret. |
| `ExternalTwitchClientID` | `string` | Identificador Client ID OAuth do provedor Twitch. |
| `ExternalTwitchEmailOptional` | `bool` | Permite login via Twitch mesmo sem e-mail verificado. |
| `ExternalTwitchEnabled` | `bool` | Habilita ou desabilita autenticação via Twitch no projeto. |
| `ExternalTwitchSecret` | `Secret` | Segredo OAuth do provedor Twitch protegido em Secret. |
| `ExternalTwitterClientID` | `string` | Identificador Client ID OAuth do provedor Twitter. |
| `ExternalTwitterEmailOptional` | `bool` | Permite login via Twitter mesmo sem e-mail verificado. |
| `ExternalTwitterEnabled` | `bool` | Habilita ou desabilita autenticação via Twitter no projeto. |
| `ExternalTwitterSecret` | `Secret` | Segredo OAuth do provedor Twitter protegido em Secret. |
| `ExternalWeb3EthereumEnabled` | `bool` | Habilita ou desabilita autenticação via Web3 Ethereum no projeto. |
| `ExternalWeb3SolanaEnabled` | `bool` | Habilita ou desabilita autenticação via Web3 Solana no projeto. |
| `ExternalWorkosClientID` | `string` | Identificador Client ID OAuth do provedor WorkOS. |
| `ExternalWorkosEnabled` | `bool` | Habilita ou desabilita autenticação via WorkOS no projeto. |
| `ExternalWorkosSecret` | `Secret` | Segredo OAuth do provedor WorkOS protegido em Secret. |
| `ExternalWorkosURL` | `string` | URL base do servidor WorkOS configurado para login. |
| `ExternalXClientID` | `string` | Identificador Client ID OAuth do provedor X. |
| `ExternalXEmailOptional` | `bool` | Permite login via X mesmo sem e-mail verificado. |
| `ExternalXEnabled` | `bool` | Habilita ou desabilita autenticação via X no projeto. |
| `ExternalXSecret` | `Secret` | Segredo OAuth do provedor X protegido em Secret. |
| `ExternalZoomClientID` | `string` | Identificador Client ID OAuth do provedor Zoom. |
| `ExternalZoomEmailOptional` | `bool` | Permite login via Zoom mesmo sem e-mail verificado. |
| `ExternalZoomEnabled` | `bool` | Habilita ou desabilita autenticação via Zoom no projeto. |
| `ExternalZoomSecret` | `Secret` | Segredo OAuth do provedor Zoom protegido em Secret. |
| `HookAfterUserCreatedEnabled` | `bool` | Ativa o Auth Hook de após criação de usuário. |
| `HookAfterUserCreatedSecrets` | `Secret` | Segredo de assinatura do Auth Hook de após criação de usuário protegido em Secret. |
| `HookAfterUserCreatedURI` | `string` | Endereço HTTP ou função Postgres do Auth Hook de após criação de usuário. |
| `HookBeforeUserCreatedEnabled` | `bool` | Ativa o Auth Hook de antes da criação de usuário. |
| `HookBeforeUserCreatedSecrets` | `Secret` | Segredo de assinatura do Auth Hook de antes da criação de usuário protegido em Secret. |
| `HookBeforeUserCreatedURI` | `string` | Endereço HTTP ou função Postgres do Auth Hook de antes da criação de usuário. |
| `HookCustomAccessTokenEnabled` | `bool` | Ativa o Auth Hook de personalização de access token JWT. |
| `HookCustomAccessTokenSecrets` | `Secret` | Segredo de assinatura do Auth Hook de personalização de access token JWT protegido em Secret. |
| `HookCustomAccessTokenURI` | `string` | Endereço HTTP ou função Postgres do Auth Hook de personalização de access token JWT. |
| `HookMFAVerificationAttemptEnabled` | `bool` | Ativa o Auth Hook de tentativa de verificação MFA. |
| `HookMFAVerificationAttemptSecrets` | `Secret` | Segredo de assinatura do Auth Hook de tentativa de verificação MFA protegido em Secret. |
| `HookMFAVerificationAttemptURI` | `string` | Endereço HTTP ou função Postgres do Auth Hook de tentativa de verificação MFA. |
| `HookPasswordVerificationAttemptEnabled` | `bool` | Ativa o Auth Hook de tentativa de verificação de senha. |
| `HookPasswordVerificationAttemptSecrets` | `Secret` | Segredo de assinatura do Auth Hook de tentativa de verificação de senha protegido em Secret. |
| `HookPasswordVerificationAttemptURI` | `string` | Endereço HTTP ou função Postgres do Auth Hook de tentativa de verificação de senha. |
| `HookSendEmailEnabled` | `bool` | Ativa o Auth Hook de envio de e-mail. |
| `HookSendEmailSecrets` | `Secret` | Segredo de assinatura do Auth Hook de envio de e-mail protegido em Secret. |
| `HookSendEmailURI` | `string` | Endereço HTTP ou função Postgres do Auth Hook de envio de e-mail. |
| `HookSendSMSEnabled` | `bool` | Ativa o Auth Hook de envio de SMS. |
| `HookSendSMSSecrets` | `Secret` | Segredo de assinatura do Auth Hook de envio de SMS protegido em Secret. |
| `HookSendSMSURI` | `string` | Endereço HTTP ou função Postgres do Auth Hook de envio de SMS. |
| `JWTExp` | `int64` | Tempo de vida padrão dos tokens JWT do Auth em segundos. |
| `MailerAllowUnverifiedEmailSignIns` | `bool` | Permite login com contas cujo e-mail ainda não foi verificado. |
| `MailerAutoconfirm` | `bool` | Confirma automaticamente novos e-mails sem exigir clique no link. |
| `MailerNotificationsEmailChangedEnabled` | `bool` | Ativa o envio de e-mail de notificação de e-mail alterado. |
| `MailerNotificationsIdentityLinkedEnabled` | `bool` | Ativa o envio de e-mail de vínculo de identidade. |
| `MailerNotificationsIdentityUnlinkedEnabled` | `bool` | Ativa o envio de e-mail de desvínculo de identidade. |
| `MailerNotificationsMFAFactorEnrolledEnabled` | `bool` | Ativa o envio de e-mail de cadastro de fator MFA. |
| `MailerNotificationsMFAFactorUnenrolledEnabled` | `bool` | Ativa o envio de e-mail de remoção de fator MFA. |
| `MailerNotificationsPasswordChangedEnabled` | `bool` | Ativa o envio de e-mail de alteração de senha. |
| `MailerNotificationsPhoneChangedEnabled` | `bool` | Ativa o envio de e-mail de alteração de telefone. |
| `MailerOTPExp` | `int64` | Validade do código OTP por e-mail em segundos. |
| `MailerOTPLength` | `int64` | Quantidade de dígitos do código OTP por e-mail. |
| `MailerSecureEmailChangeEnabled` | `bool` | Exige confirmação nos endereços antigo e novo ao trocar de e-mail. |
| `MailerSubjectsConfirmation` | `string` | Assunto do e-mail de confirmação de cadastro. |
| `MailerSubjectsEmailChange` | `string` | Assunto do e-mail de alteração de e-mail. |
| `MailerSubjectsEmailChangedNotification` | `string` | Assunto do e-mail de notificação de e-mail alterado. |
| `MailerSubjectsIdentityLinkedNotification` | `string` | Assunto do e-mail de vínculo de identidade. |
| `MailerSubjectsIdentityUnlinkedNotification` | `string` | Assunto do e-mail de desvínculo de identidade. |
| `MailerSubjectsInvite` | `string` | Assunto do e-mail de convite de usuário. |
| `MailerSubjectsMagicLink` | `string` | Assunto do e-mail de link mágico de login. |
| `MailerSubjectsMFAFactorEnrolledNotification` | `string` | Assunto do e-mail de cadastro de fator MFA. |
| `MailerSubjectsMFAFactorUnenrolledNotification` | `string` | Assunto do e-mail de remoção de fator MFA. |
| `MailerSubjectsPasswordChangedNotification` | `string` | Assunto do e-mail de alteração de senha. |
| `MailerSubjectsPhoneChangedNotification` | `string` | Assunto do e-mail de alteração de telefone. |
| `MailerSubjectsReauthentication` | `string` | Assunto do e-mail de reautenticação. |
| `MailerSubjectsRecovery` | `string` | Assunto do e-mail de recuperação de senha. |
| `MailerTemplatesConfirmationContent` | `string` | Corpo HTML do template de e-mail de confirmação de cadastro. |
| `MailerTemplatesEmailChangeContent` | `string` | Corpo HTML do template de e-mail de alteração de e-mail. |
| `MailerTemplatesEmailChangedNotificationContent` | `string` | Corpo HTML do template de e-mail de notificação de e-mail alterado. |
| `MailerTemplatesIdentityLinkedNotificationContent` | `string` | Corpo HTML do template de e-mail de vínculo de identidade. |
| `MailerTemplatesIdentityUnlinkedNotificationContent` | `string` | Corpo HTML do template de e-mail de desvínculo de identidade. |
| `MailerTemplatesInviteContent` | `string` | Corpo HTML do template de e-mail de convite de usuário. |
| `MailerTemplatesMagicLinkContent` | `string` | Corpo HTML do template de e-mail de link mágico de login. |
| `MailerTemplatesMFAFactorEnrolledNotificationContent` | `string` | Corpo HTML do template de e-mail de cadastro de fator MFA. |
| `MailerTemplatesMFAFactorUnenrolledNotificationContent` | `string` | Corpo HTML do template de e-mail de remoção de fator MFA. |
| `MailerTemplatesPasswordChangedNotificationContent` | `string` | Corpo HTML do template de e-mail de alteração de senha. |
| `MailerTemplatesPhoneChangedNotificationContent` | `string` | Corpo HTML do template de e-mail de alteração de telefone. |
| `MailerTemplatesReauthenticationContent` | `string` | Corpo HTML do template de e-mail de reautenticação. |
| `MailerTemplatesRecoveryContent` | `string` | Corpo HTML do template de e-mail de recuperação de senha. |
| `MFAMaxEnrolledFactors` | `int64` | Campo de configuração ou resposta referente a MFA max enrolled factors em auth config. |
| `MFAPhoneEnrollEnabled` | `bool` | Campo de configuração ou resposta referente a MFA phone enroll enabled em auth config. |
| `MFAPhoneMaxFrequency` | `int64` | Campo de configuração ou resposta referente a MFA phone max frequency em auth config. |
| `MFAPhoneOTPLength` | `int64` | Campo de configuração ou resposta referente a MFA phone otp length em auth config. |
| `MFAPhoneTemplate` | `string` | Campo de configuração ou resposta referente a MFA phone template em auth config. |
| `MFAPhoneVerifyEnabled` | `bool` | Campo de configuração ou resposta referente a MFA phone verify enabled em auth config. |
| `MFATOTPEnrollEnabled` | `bool` | Campo de configuração ou resposta referente a mfatotp enroll enabled em auth config. |
| `MFATOTPVerifyEnabled` | `bool` | Campo de configuração ou resposta referente a mfatotp verify enabled em auth config. |
| `MFAWebAuthnEnrollEnabled` | `bool` | Campo de configuração ou resposta referente a MFA web authn enroll enabled em auth config. |
| `MFAWebAuthnVerifyEnabled` | `bool` | Campo de configuração ou resposta referente a MFA web authn verify enabled em auth config. |
| `NimbusOAUTHClientID` | `string` | Campo de configuração ou resposta referente a nimbus OAuth client identificador em auth config. |
| `NimbusOAUTHClientSecret` | `Secret` | Campo de configuração ou resposta referente a nimbus OAuth client secret em auth config. |
| `NimbusOAUTHEmailOptional` | `bool` | Campo de configuração ou resposta referente a nimbus OAuth email optional em auth config. |
| `OAUTHServerAllowDynamicRegistration` | `bool` | Campo de configuração ou resposta referente a OAuth server allow dynamic registration em auth config. |
| `OAUTHServerAuthorizationPath` | `string` | Campo de configuração ou resposta referente a OAuth server authorization path em auth config. |
| `OAUTHServerEnabled` | `bool` | Campo de configuração ou resposta referente a OAuth server enabled em auth config. |
| `PasskeyEnabled` | `bool` | Habilita autenticação sem senha por Passkey. |
| `PasswordHibpEnabled` | `bool` | Bloqueia senhas vazadas consultando Have I Been Pwned. |
| `PasswordMinLength` | `int64` | Tamanho mínimo exigido para senhas de usuários. |
| `PasswordRequiredCharacters` | `string` | Conjunto de caracteres obrigatórios na política de senha. |
| `RateLimitAnonymousUsers` | `int64` | Campo de configuração ou resposta referente a rate limit anonymous users em auth config. |
| `RateLimitEmailSent` | `int64` | Campo de configuração ou resposta referente a rate limit email sent em auth config. |
| `RateLimitOTP` | `int64` | Campo de configuração ou resposta referente a rate limit otp em auth config. |
| `RateLimitSMSSent` | `int64` | Campo de configuração ou resposta referente a rate limit SMS sent em auth config. |
| `RateLimitTokenRefresh` | `int64` | Campo de configuração ou resposta referente a rate limit token refresh em auth config. |
| `RateLimitVerify` | `int64` | Campo de configuração ou resposta referente a rate limit verify em auth config. |
| `RateLimitWeb3` | `int64` | Campo de configuração ou resposta referente a rate limit web3 em auth config. |
| `RefreshTokenRotationEnabled` | `bool` | Ativa rotação automática de refresh tokens do Auth. |
| `SAMLAllowEncryptedAssertions` | `bool` | Campo de configuração ou resposta referente a SAML allow encrypted assertions em auth config. |
| `SAMLEnabled` | `bool` | Habilita provedores SSO SAML 2.0 no Supabase Auth. |
| `SAMLExternalURL` | `string` | URL externa utilizada nas asserções SAML. |
| `SecurityCaptchaEnabled` | `bool` | Campo de configuração ou resposta referente a security captcha enabled em auth config. |
| `SecurityCaptchaProvider` | `string` | Campo de configuração ou resposta referente a security captcha provider em auth config. |
| `SecurityCaptchaSecret` | `Secret` | Campo de configuração ou resposta referente a security captcha secret em auth config. |
| `SecurityManualLinkingEnabled` | `bool` | Campo de configuração ou resposta referente a security manual linking enabled em auth config. |
| `SecurityRefreshTokenReuseInterval` | `int64` | Campo de configuração ou resposta referente a security refresh token reuse interval em auth config. |
| `SecuritySbForwardedForEnabled` | `bool` | Campo de configuração ou resposta referente a security sb forwarded for enabled em auth config. |
| `SecurityUpdatePasswordRequireCurrentPassword` | `bool` | Campo de configuração ou resposta referente a security update password require current password em auth config. |
| `SecurityUpdatePasswordRequireReauthentication` | `bool` | Campo de configuração ou resposta referente a security update password require reauthentication em auth config. |
| `SessionsInactivityTimeout` | `float64` | Campo de configuração ou resposta referente a sessions inactivity timeout em auth config. |
| `SessionsSinglePerUser` | `bool` | Campo de configuração ou resposta referente a sessions single per user em auth config. |
| `SessionsTags` | `string` | Campo de configuração ou resposta referente a sessions tags em auth config. |
| `SessionsTimebox` | `float64` | Campo de configuração ou resposta referente a sessions timebox em auth config. |
| `SiteURL` | `string` | URL principal da aplicação usada pelo Supabase Auth em redirecionamentos. |
| `SMSAutoconfirm` | `bool` | Confirma automaticamente telefones cadastrados sem exigir OTP. |
| `SMSMaxFrequency` | `int64` | Intervalo mínimo em segundos entre envios de SMS ao mesmo número. |
| `SMSMessagebirdAccessKey` | `Secret` | Campo de configuração ou resposta referente a SMS messagebird access key em auth config. |
| `SMSMessagebirdOriginator` | `string` | Campo de configuração ou resposta referente a SMS messagebird originator em auth config. |
| `SMSOTPExp` | `int64` | Validade do código OTP por SMS em segundos. |
| `SMSOTPLength` | `int64` | Quantidade de dígitos do código OTP por SMS. |
| `SMSProvider` | `string` | Provedor de SMS configurado no Auth (Twilio, Vonage, MessageBird, etc.). |
| `SMSTemplate` | `string` | Modelo de mensagem SMS enviado com o código OTP. |
| `SMSTestOTP` | `string` | Campo de configuração ou resposta referente a SMS test otp em auth config. |
| `SMSTestOTPValidUntil` | `string` | Campo de configuração ou resposta referente a SMS test otp valid until em auth config. |
| `SMSTextlocalAPIKey` | `Secret` | Campo de configuração ou resposta referente a SMS textlocal API key em auth config. |
| `SMSTextlocalSender` | `string` | Campo de configuração ou resposta referente a SMS textlocal sender em auth config. |
| `SMSTwilioAccountSid` | `string` | Campo de configuração ou resposta referente a SMS twilio account sid em auth config. |
| `SMSTwilioAuthToken` | `Secret` | Campo de configuração ou resposta referente a SMS twilio auth token em auth config. |
| `SMSTwilioContentSid` | `string` | Campo de configuração ou resposta referente a SMS twilio content sid em auth config. |
| `SMSTwilioMessageServiceSid` | `string` | Campo de configuração ou resposta referente a SMS twilio message service sid em auth config. |
| `SMSTwilioVerifyAccountSid` | `string` | Campo de configuração ou resposta referente a SMS twilio verify account sid em auth config. |
| `SMSTwilioVerifyAuthToken` | `Secret` | Campo de configuração ou resposta referente a SMS twilio verify auth token em auth config. |
| `SMSTwilioVerifyMessageServiceSid` | `string` | Campo de configuração ou resposta referente a SMS twilio verify message service sid em auth config. |
| `SMSVonageAPIKey` | `Secret` | Campo de configuração ou resposta referente a SMS vonage API key em auth config. |
| `SMSVonageAPISecret` | `Secret` | Campo de configuração ou resposta referente a SMS vonage API secret em auth config. |
| `SMSVonageFrom` | `string` | Campo de configuração ou resposta referente a SMS vonage from em auth config. |
| `SMTPAdminEmail` | `string` | E-mail remetente configurado no SMTP do Auth. |
| `SMTPHost` | `string` | Servidor SMTP customizado para envio de e-mails do Auth. |
| `SMTPMaxFrequency` | `int64` | Intervalo mínimo em segundos entre envios de e-mail para o mesmo usuário. |
| `SMTPPass` | `Secret` | Senha SMTP protegida em Secret. |
| `SMTPPort` | `string` | Porta do servidor SMTP customizado. |
| `SMTPSenderName` | `string` | Nome de exibição do remetente SMTP. |
| `SMTPUser` | `string` | Usuário de autenticação SMTP. |
| `URIAllowList` | `string` | Lista de URLs de redirecionamento liberadas após login ou recuperação. |
| `WebauthnRpDisplayName` | `string` | Campo de configuração ou resposta referente a webauthn rp display name em auth config. |
| `WebauthnRpID` | `string` | Campo de configuração ou resposta referente a webauthn rp identificador em auth config. |
| `WebauthnRpOrigins` | `string` | Campo de configuração ou resposta referente a webauthn rp origins em auth config. |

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
cfg, _, err := mgmt.Auth.GetAuthServiceConfig(ctx, "proj_ref_exemplo")
if err != nil {
	return err
}
fmt.Println(cfg.SiteURL, cfg.JWTExp)
```

### AuthConfig.GetLegacySigningKey

Consulta o estado da chave de assinatura criada a partir do segredo JWT legado (trate HTTP 404).

**Quando usar:** Verifique se o segredo JWT legado já foi importado como signing key.

**Rota da API:** `GET /v1/projects/{ref}/config/auth/signing-keys/legacy`

```go
func (s *AuthConfigService) GetLegacySigningKey(ctx context.Context, ref string) (*SigningKeyResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |

**Retorno:** `(*SigningKeyResponse, *Response, error)`. SigningKeyResponse correspondente à chave legada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Algorithm` | `string` | Campo de configuração ou resposta referente a algorithm em signing key. |
| `CreatedAt` | `string` | Data e hora de criação registrada em signing key. |
| `ID` | `string` | Identificador único no contexto de signing key. |
| `PublicJWK` | `json.RawMessage` | Campo de configuração ou resposta referente a public JWKS em signing key. |
| `Status` | `string` | Estado operacional atual em signing key. |
| `UpdatedAt` | `string` | Data e hora da última atualização em signing key. |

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
key, _, err := mgmt.Auth.GetLegacySigningKey(ctx, "proj_ref_exemplo")
if err != nil {
	return err
}
fmt.Println(key.Status)
```

### AuthConfig.GetProjectSigningKey

Consulta algoritmo, situação e chave pública JWK de uma chave de assinatura JWT específica.

**Quando usar:** Inspecione uma chave de assinatura JWT individual pelo ID.

**Rota da API:** `GET /v1/projects/{ref}/config/auth/signing-keys/{id}`

```go
func (s *AuthConfigService) GetProjectSigningKey(ctx context.Context, iD string, ref string) (*SigningKeyResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `iD` | `string` | Sim | Identificador da chave de assinatura. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |

**Retorno:** `(*SigningKeyResponse, *Response, error)`. SigningKeyResponse encontrada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Algorithm` | `string` | Campo de configuração ou resposta referente a algorithm em signing key. |
| `CreatedAt` | `string` | Data e hora de criação registrada em signing key. |
| `ID` | `string` | Identificador único no contexto de signing key. |
| `PublicJWK` | `json.RawMessage` | Campo de configuração ou resposta referente a public JWKS em signing key. |
| `Status` | `string` | Estado operacional atual em signing key. |
| `UpdatedAt` | `string` | Data e hora da última atualização em signing key. |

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
key, _, err := mgmt.Auth.GetProjectSigningKey(ctx, "key_exemplo_001", "proj_ref_exemplo")
if err != nil {
	return err
}
fmt.Println(key.Algorithm, key.Status)
```

### AuthConfig.GetProjectSigningKeys

Lista todas as chaves de assinatura JWT do projeto (ativas, standby e revogadas).

**Quando usar:** Acompanhe o ciclo de rotação das chaves JWT do Supabase Auth.

**Rota da API:** `GET /v1/projects/{ref}/config/auth/signing-keys`

```go
func (s *AuthConfigService) GetProjectSigningKeys(ctx context.Context, ref string) (*SigningKeysResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |

**Retorno:** `(*SigningKeysResponse, *Response, error)`. SigningKeysResponse contendo o slice Keys.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Keys` | `[]SigningKeysResponseKeysItem` | Campo de configuração ou resposta referente a keys em signing keys. |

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
res, _, err := mgmt.Auth.GetProjectSigningKeys(ctx, "proj_ref_exemplo")
if err != nil {
	return err
}
fmt.Println(len(res.Keys))
```

### AuthConfig.GetProjectTPAIntegration

Consulta detalhes e JWKS resolvido de uma integração Third-Party Auth.

**Quando usar:** Verifique se o emissor OIDC ou a URL JWKS foi resolvida corretamente.

**Rota da API:** `GET /v1/projects/{ref}/config/auth/third-party-auth/{tpa_id}`

```go
func (s *AuthConfigService) GetProjectTPAIntegration(ctx context.Context, ref string, tPAID string) (*ThirdPartyAuth, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `tPAID` | `string` | Sim | Identificador da integração Third-Party Auth. |

**Retorno:** `(*ThirdPartyAuth, *Response, error)`. ThirdPartyAuth encontrada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `CustomJWKS` | `json.RawMessage` | Campo de configuração ou resposta referente a custom JWKS em third party auth. |
| `ID` | `string` | Identificador único no contexto de third party auth. |
| `InsertedAt` | `string` | Instante de inserção inicial em third party auth. |
| `JWKSURL` | `string` | Campo de configuração ou resposta referente a jwksurl em third party auth. |
| `OIDCIssuerURL` | `string` | Campo de configuração ou resposta referente a oidc issuer URL em third party auth. |
| `ResolvedAt` | `string` | Campo de configuração ou resposta referente a resolved at em third party auth. |
| `ResolvedJWKS` | `json.RawMessage` | Campo de configuração ou resposta referente a resolved JWKS em third party auth. |
| `Type` | `string` | Tipo ou categoria classificada em third party auth. |
| `UpdatedAt` | `string` | Data e hora da última atualização em third party auth. |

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
tpa, _, err := mgmt.Auth.GetProjectTPAIntegration(ctx, "proj_ref_exemplo", "tpa_exemplo_001")
if err != nil {
	return err
}
fmt.Println(tpa.Type, tpa.OIDCIssuerURL)
```

### AuthConfig.GetSSOProvider

Busca domínios e metadados SAML de um provedor SSO específico.

**Quando usar:** Inspecione a configuração de um provedor SSO pelo UUID.

**Rota da API:** `GET /v1/projects/{ref}/config/auth/sso/providers/{provider_id}`

```go
func (s *AuthConfigService) GetSSOProvider(ctx context.Context, ref string, providerID string) (*GetProviderResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `providerID` | `string` | Sim | UUID do provedor SSO. |

**Retorno:** `(*GetProviderResponse, *Response, error)`. GetProviderResponse com os dados do provedor.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `CreatedAt` | `string` | Data e hora de criação registrada em get provider. |
| `Domains` | `[]GetProviderResponseDomainsItem` | Campo de configuração ou resposta referente a domains em get provider. |
| `ID` | `string` | Identificador único no contexto de get provider. |
| `SAML` | `*GetProviderResponseSAML` | Campo de configuração ou resposta referente a SAML em get provider. |
| `UpdatedAt` | `string` | Data e hora da última atualização em get provider. |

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
prov, _, err := mgmt.Auth.GetSSOProvider(ctx, "proj_ref_exemplo", "prov_exemplo_001")
if err != nil {
	return err
}
fmt.Println(prov.ID)
```

### AuthConfig.ListProjectTPAIntegrations

Lista todas as integrações Third-Party Auth configuradas no projeto.

**Quando usar:** Confira quais provedores externos de identidade estão habilitados.

**Rota da API:** `GET /v1/projects/{ref}/config/auth/third-party-auth`

```go
func (s *AuthConfigService) ListProjectTPAIntegrations(ctx context.Context, ref string) ([]ThirdPartyAuth, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |

**Retorno:** `([]ThirdPartyAuth, *Response, error)`. Slice de ThirdPartyAuth do projeto.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `CustomJWKS` | `json.RawMessage` | Campo de configuração ou resposta referente a custom JWKS em third party auth. |
| `ID` | `string` | Identificador único no contexto de third party auth. |
| `InsertedAt` | `string` | Instante de inserção inicial em third party auth. |
| `JWKSURL` | `string` | Campo de configuração ou resposta referente a jwksurl em third party auth. |
| `OIDCIssuerURL` | `string` | Campo de configuração ou resposta referente a oidc issuer URL em third party auth. |
| `ResolvedAt` | `string` | Campo de configuração ou resposta referente a resolved at em third party auth. |
| `ResolvedJWKS` | `json.RawMessage` | Campo de configuração ou resposta referente a resolved JWKS em third party auth. |
| `Type` | `string` | Tipo ou categoria classificada em third party auth. |
| `UpdatedAt` | `string` | Data e hora da última atualização em third party auth. |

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
items, _, err := mgmt.Auth.ListProjectTPAIntegrations(ctx, "proj_ref_exemplo")
if err != nil {
	return err
}
fmt.Println(len(items))
```

### AuthConfig.ListSSOProvider

Lista todos os provedores SSO SAML configurados no projeto.

**Quando usar:** Audite quais domínios corporativos possuem login SAML ativo.

**Rota da API:** `GET /v1/projects/{ref}/config/auth/sso/providers`

```go
func (s *AuthConfigService) ListSSOProvider(ctx context.Context, ref string) (*ListProvidersResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |

**Retorno:** `(*ListProvidersResponse, *Response, error)`. ListProvidersResponse com o slice Items.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Items` | `[]ListProvidersResponseItemsItem` | Campo de configuração ou resposta referente a items em list providers. |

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
res, _, err := mgmt.Auth.ListSSOProvider(ctx, "proj_ref_exemplo")
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### AuthConfig.RemoveProjectSigningKey

Apaga definitivamente uma chave de assinatura JWT que já esteja revogada há tempo suficiente.

**Quando usar:** Limpe chaves antigas após concluir a rotação e revogação.

**Rota da API:** `DELETE /v1/projects/{ref}/config/auth/signing-keys/{id}`

```go
func (s *AuthConfigService) RemoveProjectSigningKey(ctx context.Context, iD string, ref string) (*SigningKeyResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `iD` | `string` | Sim | Identificador da chave revogada. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |

**Retorno:** `(*SigningKeyResponse, *Response, error)`. SigningKeyResponse confirmando a remoção.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Algorithm` | `string` | Campo de configuração ou resposta referente a algorithm em signing key. |
| `CreatedAt` | `string` | Data e hora de criação registrada em signing key. |
| `ID` | `string` | Identificador único no contexto de signing key. |
| `PublicJWK` | `json.RawMessage` | Campo de configuração ou resposta referente a public JWKS em signing key. |
| `Status` | `string` | Estado operacional atual em signing key. |
| `UpdatedAt` | `string` | Data e hora da última atualização em signing key. |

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
key, _, err := mgmt.Auth.RemoveProjectSigningKey(ctx, "key_exemplo_001", "proj_ref_exemplo")
if err != nil {
	return err
}
fmt.Println(key.ID)
```

### AuthConfig.UpdateAuthServiceConfig

Atualiza parcialmente configurações do Supabase Auth (URL do site, provedores OAuth, SMTP, MFA, hooks ou políticas de senha).

**Quando usar:** Automatize ajustes de autenticação como SiteURL, URIAllowList ou SMTP sem usar o painel.

**Rota da API:** `PATCH /v1/projects/{ref}/config/auth`

```go
func (s *AuthConfigService) UpdateAuthServiceConfig(ctx context.Context, ref string, body UpdateAuthConfigBody) (*AuthConfigResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `body.APIMaxRequestDuration` | `*int64` | Não | Campo de configuração ou resposta referente a API max request duration em update auth config. |
| `body.CustomOAUTHEnabled` | `*bool` | Não | Campo de configuração ou resposta referente a custom OAuth enabled em update auth config. |
| `body.DBMaxPoolSize` | `*int64` | Não | Campo de configuração ou resposta referente a do banco max pool size em update auth config. |
| `body.DBMaxPoolSizeUnit` | `*string` | Não | Campo de configuração ou resposta referente a do banco max pool size unit em update auth config. |
| `body.DisableSignup` | `*bool` | Não | Quando true, bloqueia novos cadastros públicos no Supabase Auth. |
| `body.ExternalAnonymousUsersEnabled` | `*bool` | Não | Habilita ou desabilita autenticação via usuários anônimos no projeto. |
| `body.ExternalAppleAdditionalClientIDS` | `*string` | Não | Lista adicional de Client IDs aceitos para Apple. |
| `body.ExternalAppleClientID` | `*string` | Não | Identificador Client ID OAuth do provedor Apple. |
| `body.ExternalAppleEmailOptional` | `*bool` | Não | Permite login via Apple mesmo sem e-mail verificado. |
| `body.ExternalAppleEnabled` | `*bool` | Não | Habilita ou desabilita autenticação via Apple no projeto. |
| `body.ExternalAppleSecret` | `Secret` | Não | Segredo OAuth do provedor Apple protegido em Secret. |
| `body.ExternalAzureClientID` | `*string` | Não | Identificador Client ID OAuth do provedor Azure AD. |
| `body.ExternalAzureEmailOptional` | `*bool` | Não | Permite login via Azure AD mesmo sem e-mail verificado. |
| `body.ExternalAzureEnabled` | `*bool` | Não | Habilita ou desabilita autenticação via Azure AD no projeto. |
| `body.ExternalAzureSecret` | `Secret` | Não | Segredo OAuth do provedor Azure AD protegido em Secret. |
| `body.ExternalAzureURL` | `*string` | Não | URL base do servidor Azure AD configurado para login. |
| `body.ExternalBitbucketClientID` | `*string` | Não | Identificador Client ID OAuth do provedor Bitbucket. |
| `body.ExternalBitbucketEmailOptional` | `*bool` | Não | Permite login via Bitbucket mesmo sem e-mail verificado. |
| `body.ExternalBitbucketEnabled` | `*bool` | Não | Habilita ou desabilita autenticação via Bitbucket no projeto. |
| `body.ExternalBitbucketSecret` | `Secret` | Não | Segredo OAuth do provedor Bitbucket protegido em Secret. |
| `body.ExternalDiscordClientID` | `*string` | Não | Identificador Client ID OAuth do provedor Discord. |
| `body.ExternalDiscordEmailOptional` | `*bool` | Não | Permite login via Discord mesmo sem e-mail verificado. |
| `body.ExternalDiscordEnabled` | `*bool` | Não | Habilita ou desabilita autenticação via Discord no projeto. |
| `body.ExternalDiscordSecret` | `Secret` | Não | Segredo OAuth do provedor Discord protegido em Secret. |
| `body.ExternalEmailEnabled` | `*bool` | Não | Habilita ou desabilita autenticação via E-mail no projeto. |
| `body.ExternalEmailMagicLinkDisabled` | `*bool` | Não | Desativa login por link mágico no fluxo de E-mail. |
| `body.ExternalFacebookClientID` | `*string` | Não | Identificador Client ID OAuth do provedor Facebook. |
| `body.ExternalFacebookEmailOptional` | `*bool` | Não | Permite login via Facebook mesmo sem e-mail verificado. |
| `body.ExternalFacebookEnabled` | `*bool` | Não | Habilita ou desabilita autenticação via Facebook no projeto. |
| `body.ExternalFacebookSecret` | `Secret` | Não | Segredo OAuth do provedor Facebook protegido em Secret. |
| `body.ExternalFigmaClientID` | `*string` | Não | Identificador Client ID OAuth do provedor Figma. |
| `body.ExternalFigmaEmailOptional` | `*bool` | Não | Permite login via Figma mesmo sem e-mail verificado. |
| `body.ExternalFigmaEnabled` | `*bool` | Não | Habilita ou desabilita autenticação via Figma no projeto. |
| `body.ExternalFigmaSecret` | `Secret` | Não | Segredo OAuth do provedor Figma protegido em Secret. |
| `body.ExternalGithubClientID` | `*string` | Não | Identificador Client ID OAuth do provedor GitHub. |
| `body.ExternalGithubEmailOptional` | `*bool` | Não | Permite login via GitHub mesmo sem e-mail verificado. |
| `body.ExternalGithubEnabled` | `*bool` | Não | Habilita ou desabilita autenticação via GitHub no projeto. |
| `body.ExternalGithubSecret` | `Secret` | Não | Segredo OAuth do provedor GitHub protegido em Secret. |
| `body.ExternalGitlabClientID` | `*string` | Não | Identificador Client ID OAuth do provedor GitLab. |
| `body.ExternalGitlabEmailOptional` | `*bool` | Não | Permite login via GitLab mesmo sem e-mail verificado. |
| `body.ExternalGitlabEnabled` | `*bool` | Não | Habilita ou desabilita autenticação via GitLab no projeto. |
| `body.ExternalGitlabSecret` | `Secret` | Não | Segredo OAuth do provedor GitLab protegido em Secret. |
| `body.ExternalGitlabURL` | `*string` | Não | URL base do servidor GitLab configurado para login. |
| `body.ExternalGoogleAdditionalClientIDS` | `*string` | Não | Lista adicional de Client IDs aceitos para Google. |
| `body.ExternalGoogleClientID` | `*string` | Não | Identificador Client ID OAuth do provedor Google. |
| `body.ExternalGoogleEmailOptional` | `*bool` | Não | Permite login via Google mesmo sem e-mail verificado. |
| `body.ExternalGoogleEnabled` | `*bool` | Não | Habilita ou desabilita autenticação via Google no projeto. |
| `body.ExternalGoogleSecret` | `Secret` | Não | Segredo OAuth do provedor Google protegido em Secret. |
| `body.ExternalGoogleSkipNonceCheck` | `*bool` | Não | Ignora a checagem de nonce em tokens OIDC do Google. |
| `body.ExternalKakaoClientID` | `*string` | Não | Identificador Client ID OAuth do provedor Kakao. |
| `body.ExternalKakaoEmailOptional` | `*bool` | Não | Permite login via Kakao mesmo sem e-mail verificado. |
| `body.ExternalKakaoEnabled` | `*bool` | Não | Habilita ou desabilita autenticação via Kakao no projeto. |
| `body.ExternalKakaoSecret` | `Secret` | Não | Segredo OAuth do provedor Kakao protegido em Secret. |
| `body.ExternalKeycloakClientID` | `*string` | Não | Identificador Client ID OAuth do provedor Keycloak. |
| `body.ExternalKeycloakEmailOptional` | `*bool` | Não | Permite login via Keycloak mesmo sem e-mail verificado. |
| `body.ExternalKeycloakEnabled` | `*bool` | Não | Habilita ou desabilita autenticação via Keycloak no projeto. |
| `body.ExternalKeycloakSecret` | `Secret` | Não | Segredo OAuth do provedor Keycloak protegido em Secret. |
| `body.ExternalKeycloakURL` | `*string` | Não | URL base do servidor Keycloak configurado para login. |
| `body.ExternalLinkedinOIDCClientID` | `*string` | Não | Identificador Client ID OAuth do provedor LinkedIn OIDC. |
| `body.ExternalLinkedinOIDCEmailOptional` | `*bool` | Não | Permite login via LinkedIn OIDC mesmo sem e-mail verificado. |
| `body.ExternalLinkedinOIDCEnabled` | `*bool` | Não | Habilita ou desabilita autenticação via LinkedIn OIDC no projeto. |
| `body.ExternalLinkedinOIDCSecret` | `Secret` | Não | Segredo OAuth do provedor LinkedIn OIDC protegido em Secret. |
| `body.ExternalNotionClientID` | `*string` | Não | Identificador Client ID OAuth do provedor Notion. |
| `body.ExternalNotionEmailOptional` | `*bool` | Não | Permite login via Notion mesmo sem e-mail verificado. |
| `body.ExternalNotionEnabled` | `*bool` | Não | Habilita ou desabilita autenticação via Notion no projeto. |
| `body.ExternalNotionSecret` | `Secret` | Não | Segredo OAuth do provedor Notion protegido em Secret. |
| `body.ExternalPhoneEnabled` | `*bool` | Não | Habilita ou desabilita autenticação via Telefone no projeto. |
| `body.ExternalSlackClientID` | `*string` | Não | Identificador Client ID OAuth do provedor Slack. |
| `body.ExternalSlackEmailOptional` | `*bool` | Não | Permite login via Slack mesmo sem e-mail verificado. |
| `body.ExternalSlackEnabled` | `*bool` | Não | Habilita ou desabilita autenticação via Slack no projeto. |
| `body.ExternalSlackOIDCClientID` | `*string` | Não | Identificador Client ID OAuth do provedor Slack OIDC. |
| `body.ExternalSlackOIDCEmailOptional` | `*bool` | Não | Permite login via Slack OIDC mesmo sem e-mail verificado. |
| `body.ExternalSlackOIDCEnabled` | `*bool` | Não | Habilita ou desabilita autenticação via Slack OIDC no projeto. |
| `body.ExternalSlackOIDCSecret` | `Secret` | Não | Segredo OAuth do provedor Slack OIDC protegido em Secret. |
| `body.ExternalSlackSecret` | `Secret` | Não | Segredo OAuth do provedor Slack protegido em Secret. |
| `body.ExternalSpotifyClientID` | `*string` | Não | Identificador Client ID OAuth do provedor Spotify. |
| `body.ExternalSpotifyEmailOptional` | `*bool` | Não | Permite login via Spotify mesmo sem e-mail verificado. |
| `body.ExternalSpotifyEnabled` | `*bool` | Não | Habilita ou desabilita autenticação via Spotify no projeto. |
| `body.ExternalSpotifySecret` | `Secret` | Não | Segredo OAuth do provedor Spotify protegido em Secret. |
| `body.ExternalTwitchClientID` | `*string` | Não | Identificador Client ID OAuth do provedor Twitch. |
| `body.ExternalTwitchEmailOptional` | `*bool` | Não | Permite login via Twitch mesmo sem e-mail verificado. |
| `body.ExternalTwitchEnabled` | `*bool` | Não | Habilita ou desabilita autenticação via Twitch no projeto. |
| `body.ExternalTwitchSecret` | `Secret` | Não | Segredo OAuth do provedor Twitch protegido em Secret. |
| `body.ExternalTwitterClientID` | `*string` | Não | Identificador Client ID OAuth do provedor Twitter. |
| `body.ExternalTwitterEmailOptional` | `*bool` | Não | Permite login via Twitter mesmo sem e-mail verificado. |
| `body.ExternalTwitterEnabled` | `*bool` | Não | Habilita ou desabilita autenticação via Twitter no projeto. |
| `body.ExternalTwitterSecret` | `Secret` | Não | Segredo OAuth do provedor Twitter protegido em Secret. |
| `body.ExternalWeb3EthereumEnabled` | `*bool` | Não | Habilita ou desabilita autenticação via Web3 Ethereum no projeto. |
| `body.ExternalWeb3SolanaEnabled` | `*bool` | Não | Habilita ou desabilita autenticação via Web3 Solana no projeto. |
| `body.ExternalWorkosClientID` | `*string` | Não | Identificador Client ID OAuth do provedor WorkOS. |
| `body.ExternalWorkosEnabled` | `*bool` | Não | Habilita ou desabilita autenticação via WorkOS no projeto. |
| `body.ExternalWorkosSecret` | `Secret` | Não | Segredo OAuth do provedor WorkOS protegido em Secret. |
| `body.ExternalWorkosURL` | `*string` | Não | URL base do servidor WorkOS configurado para login. |
| `body.ExternalXClientID` | `*string` | Não | Identificador Client ID OAuth do provedor X. |
| `body.ExternalXEmailOptional` | `*bool` | Não | Permite login via X mesmo sem e-mail verificado. |
| `body.ExternalXEnabled` | `*bool` | Não | Habilita ou desabilita autenticação via X no projeto. |
| `body.ExternalXSecret` | `Secret` | Não | Segredo OAuth do provedor X protegido em Secret. |
| `body.ExternalZoomClientID` | `*string` | Não | Identificador Client ID OAuth do provedor Zoom. |
| `body.ExternalZoomEmailOptional` | `*bool` | Não | Permite login via Zoom mesmo sem e-mail verificado. |
| `body.ExternalZoomEnabled` | `*bool` | Não | Habilita ou desabilita autenticação via Zoom no projeto. |
| `body.ExternalZoomSecret` | `Secret` | Não | Segredo OAuth do provedor Zoom protegido em Secret. |
| `body.HookAfterUserCreatedEnabled` | `*bool` | Não | Ativa o Auth Hook de após criação de usuário. |
| `body.HookAfterUserCreatedSecrets` | `Secret` | Não | Segredo de assinatura do Auth Hook de após criação de usuário protegido em Secret. |
| `body.HookAfterUserCreatedURI` | `*string` | Não | Endereço HTTP ou função Postgres do Auth Hook de após criação de usuário. |
| `body.HookBeforeUserCreatedEnabled` | `*bool` | Não | Ativa o Auth Hook de antes da criação de usuário. |
| `body.HookBeforeUserCreatedSecrets` | `Secret` | Não | Segredo de assinatura do Auth Hook de antes da criação de usuário protegido em Secret. |
| `body.HookBeforeUserCreatedURI` | `*string` | Não | Endereço HTTP ou função Postgres do Auth Hook de antes da criação de usuário. |
| `body.HookCustomAccessTokenEnabled` | `*bool` | Não | Ativa o Auth Hook de personalização de access token JWT. |
| `body.HookCustomAccessTokenSecrets` | `Secret` | Não | Segredo de assinatura do Auth Hook de personalização de access token JWT protegido em Secret. |
| `body.HookCustomAccessTokenURI` | `*string` | Não | Endereço HTTP ou função Postgres do Auth Hook de personalização de access token JWT. |
| `body.HookMFAVerificationAttemptEnabled` | `*bool` | Não | Ativa o Auth Hook de tentativa de verificação MFA. |
| `body.HookMFAVerificationAttemptSecrets` | `Secret` | Não | Segredo de assinatura do Auth Hook de tentativa de verificação MFA protegido em Secret. |
| `body.HookMFAVerificationAttemptURI` | `*string` | Não | Endereço HTTP ou função Postgres do Auth Hook de tentativa de verificação MFA. |
| `body.HookPasswordVerificationAttemptEnabled` | `*bool` | Não | Ativa o Auth Hook de tentativa de verificação de senha. |
| `body.HookPasswordVerificationAttemptSecrets` | `Secret` | Não | Segredo de assinatura do Auth Hook de tentativa de verificação de senha protegido em Secret. |
| `body.HookPasswordVerificationAttemptURI` | `*string` | Não | Endereço HTTP ou função Postgres do Auth Hook de tentativa de verificação de senha. |
| `body.HookSendEmailEnabled` | `*bool` | Não | Ativa o Auth Hook de envio de e-mail. |
| `body.HookSendEmailSecrets` | `Secret` | Não | Segredo de assinatura do Auth Hook de envio de e-mail protegido em Secret. |
| `body.HookSendEmailURI` | `*string` | Não | Endereço HTTP ou função Postgres do Auth Hook de envio de e-mail. |
| `body.HookSendSMSEnabled` | `*bool` | Não | Ativa o Auth Hook de envio de SMS. |
| `body.HookSendSMSSecrets` | `Secret` | Não | Segredo de assinatura do Auth Hook de envio de SMS protegido em Secret. |
| `body.HookSendSMSURI` | `*string` | Não | Endereço HTTP ou função Postgres do Auth Hook de envio de SMS. |
| `body.JWTExp` | `*int64` | Não | Tempo de vida padrão dos tokens JWT do Auth em segundos. |
| `body.MailerAllowUnverifiedEmailSignIns` | `*bool` | Não | Permite login com contas cujo e-mail ainda não foi verificado. |
| `body.MailerAutoconfirm` | `*bool` | Não | Confirma automaticamente novos e-mails sem exigir clique no link. |
| `body.MailerNotificationsEmailChangedEnabled` | `*bool` | Não | Ativa o envio de e-mail de notificação de e-mail alterado. |
| `body.MailerNotificationsIdentityLinkedEnabled` | `*bool` | Não | Ativa o envio de e-mail de vínculo de identidade. |
| `body.MailerNotificationsIdentityUnlinkedEnabled` | `*bool` | Não | Ativa o envio de e-mail de desvínculo de identidade. |
| `body.MailerNotificationsMFAFactorEnrolledEnabled` | `*bool` | Não | Ativa o envio de e-mail de cadastro de fator MFA. |
| `body.MailerNotificationsMFAFactorUnenrolledEnabled` | `*bool` | Não | Ativa o envio de e-mail de remoção de fator MFA. |
| `body.MailerNotificationsPasswordChangedEnabled` | `*bool` | Não | Ativa o envio de e-mail de alteração de senha. |
| `body.MailerNotificationsPhoneChangedEnabled` | `*bool` | Não | Ativa o envio de e-mail de alteração de telefone. |
| `body.MailerOTPExp` | `*int64` | Não | Validade do código OTP por e-mail em segundos. |
| `body.MailerOTPLength` | `*int64` | Não | Quantidade de dígitos do código OTP por e-mail. |
| `body.MailerSecureEmailChangeEnabled` | `*bool` | Não | Exige confirmação nos endereços antigo e novo ao trocar de e-mail. |
| `body.MailerSubjectsConfirmation` | `*string` | Não | Assunto do e-mail de confirmação de cadastro. |
| `body.MailerSubjectsEmailChange` | `*string` | Não | Assunto do e-mail de alteração de e-mail. |
| `body.MailerSubjectsEmailChangedNotification` | `*string` | Não | Assunto do e-mail de notificação de e-mail alterado. |
| `body.MailerSubjectsIdentityLinkedNotification` | `*string` | Não | Assunto do e-mail de vínculo de identidade. |
| `body.MailerSubjectsIdentityUnlinkedNotification` | `*string` | Não | Assunto do e-mail de desvínculo de identidade. |
| `body.MailerSubjectsInvite` | `*string` | Não | Assunto do e-mail de convite de usuário. |
| `body.MailerSubjectsMagicLink` | `*string` | Não | Assunto do e-mail de link mágico de login. |
| `body.MailerSubjectsMFAFactorEnrolledNotification` | `*string` | Não | Assunto do e-mail de cadastro de fator MFA. |
| `body.MailerSubjectsMFAFactorUnenrolledNotification` | `*string` | Não | Assunto do e-mail de remoção de fator MFA. |
| `body.MailerSubjectsPasswordChangedNotification` | `*string` | Não | Assunto do e-mail de alteração de senha. |
| `body.MailerSubjectsPhoneChangedNotification` | `*string` | Não | Assunto do e-mail de alteração de telefone. |
| `body.MailerSubjectsReauthentication` | `*string` | Não | Assunto do e-mail de reautenticação. |
| `body.MailerSubjectsRecovery` | `*string` | Não | Assunto do e-mail de recuperação de senha. |
| `body.MailerTemplatesConfirmationContent` | `*string` | Não | Corpo HTML do template de e-mail de confirmação de cadastro. |
| `body.MailerTemplatesEmailChangeContent` | `*string` | Não | Corpo HTML do template de e-mail de alteração de e-mail. |
| `body.MailerTemplatesEmailChangedNotificationContent` | `*string` | Não | Corpo HTML do template de e-mail de notificação de e-mail alterado. |
| `body.MailerTemplatesIdentityLinkedNotificationContent` | `*string` | Não | Corpo HTML do template de e-mail de vínculo de identidade. |
| `body.MailerTemplatesIdentityUnlinkedNotificationContent` | `*string` | Não | Corpo HTML do template de e-mail de desvínculo de identidade. |
| `body.MailerTemplatesInviteContent` | `*string` | Não | Corpo HTML do template de e-mail de convite de usuário. |
| `body.MailerTemplatesMagicLinkContent` | `*string` | Não | Corpo HTML do template de e-mail de link mágico de login. |
| `body.MailerTemplatesMFAFactorEnrolledNotificationContent` | `*string` | Não | Corpo HTML do template de e-mail de cadastro de fator MFA. |
| `body.MailerTemplatesMFAFactorUnenrolledNotificationContent` | `*string` | Não | Corpo HTML do template de e-mail de remoção de fator MFA. |
| `body.MailerTemplatesPasswordChangedNotificationContent` | `*string` | Não | Corpo HTML do template de e-mail de alteração de senha. |
| `body.MailerTemplatesPhoneChangedNotificationContent` | `*string` | Não | Corpo HTML do template de e-mail de alteração de telefone. |
| `body.MailerTemplatesReauthenticationContent` | `*string` | Não | Corpo HTML do template de e-mail de reautenticação. |
| `body.MailerTemplatesRecoveryContent` | `*string` | Não | Corpo HTML do template de e-mail de recuperação de senha. |
| `body.MFAMaxEnrolledFactors` | `*int64` | Não | Campo de configuração ou resposta referente a MFA max enrolled factors em update auth config. |
| `body.MFAPhoneEnrollEnabled` | `*bool` | Não | Campo de configuração ou resposta referente a MFA phone enroll enabled em update auth config. |
| `body.MFAPhoneMaxFrequency` | `*int64` | Não | Campo de configuração ou resposta referente a MFA phone max frequency em update auth config. |
| `body.MFAPhoneOTPLength` | `*int64` | Não | Campo de configuração ou resposta referente a MFA phone otp length em update auth config. |
| `body.MFAPhoneTemplate` | `*string` | Não | Campo de configuração ou resposta referente a MFA phone template em update auth config. |
| `body.MFAPhoneVerifyEnabled` | `*bool` | Não | Campo de configuração ou resposta referente a MFA phone verify enabled em update auth config. |
| `body.MFATOTPEnrollEnabled` | `*bool` | Não | Campo de configuração ou resposta referente a mfatotp enroll enabled em update auth config. |
| `body.MFATOTPVerifyEnabled` | `*bool` | Não | Campo de configuração ou resposta referente a mfatotp verify enabled em update auth config. |
| `body.MFAWebAuthnEnrollEnabled` | `*bool` | Não | Campo de configuração ou resposta referente a MFA web authn enroll enabled em update auth config. |
| `body.MFAWebAuthnVerifyEnabled` | `*bool` | Não | Campo de configuração ou resposta referente a MFA web authn verify enabled em update auth config. |
| `body.NimbusOAUTHClientID` | `*string` | Não | Campo de configuração ou resposta referente a nimbus OAuth client identificador em update auth config. |
| `body.NimbusOAUTHClientSecret` | `Secret` | Não | Campo de configuração ou resposta referente a nimbus OAuth client secret em update auth config. |
| `body.OAUTHServerAllowDynamicRegistration` | `*bool` | Não | Campo de configuração ou resposta referente a OAuth server allow dynamic registration em update auth config. |
| `body.OAUTHServerAuthorizationPath` | `*string` | Não | Campo de configuração ou resposta referente a OAuth server authorization path em update auth config. |
| `body.OAUTHServerEnabled` | `*bool` | Não | Campo de configuração ou resposta referente a OAuth server enabled em update auth config. |
| `body.PasskeyEnabled` | `*bool` | Não | Habilita autenticação sem senha por Passkey. |
| `body.PasswordHibpEnabled` | `*bool` | Não | Bloqueia senhas vazadas consultando Have I Been Pwned. |
| `body.PasswordMinLength` | `*int64` | Não | Tamanho mínimo exigido para senhas de usuários. |
| `body.PasswordRequiredCharacters` | `*string` | Não | Conjunto de caracteres obrigatórios na política de senha. |
| `body.RateLimitAnonymousUsers` | `*int64` | Não | Campo de configuração ou resposta referente a rate limit anonymous users em update auth config. |
| `body.RateLimitEmailSent` | `*int64` | Não | Campo de configuração ou resposta referente a rate limit email sent em update auth config. |
| `body.RateLimitOTP` | `*int64` | Não | Campo de configuração ou resposta referente a rate limit otp em update auth config. |
| `body.RateLimitSMSSent` | `*int64` | Não | Campo de configuração ou resposta referente a rate limit SMS sent em update auth config. |
| `body.RateLimitTokenRefresh` | `*int64` | Não | Campo de configuração ou resposta referente a rate limit token refresh em update auth config. |
| `body.RateLimitVerify` | `*int64` | Não | Campo de configuração ou resposta referente a rate limit verify em update auth config. |
| `body.RateLimitWeb3` | `*int64` | Não | Campo de configuração ou resposta referente a rate limit web3 em update auth config. |
| `body.RefreshTokenRotationEnabled` | `*bool` | Não | Ativa rotação automática de refresh tokens do Auth. |
| `body.SAMLEnabled` | `*bool` | Não | Habilita provedores SSO SAML 2.0 no Supabase Auth. |
| `body.SAMLExternalURL` | `*string` | Não | URL externa utilizada nas asserções SAML. |
| `body.SecurityCaptchaEnabled` | `*bool` | Não | Campo de configuração ou resposta referente a security captcha enabled em update auth config. |
| `body.SecurityCaptchaProvider` | `*string` | Não | Campo de configuração ou resposta referente a security captcha provider em update auth config. |
| `body.SecurityCaptchaSecret` | `Secret` | Não | Campo de configuração ou resposta referente a security captcha secret em update auth config. |
| `body.SecurityManualLinkingEnabled` | `*bool` | Não | Campo de configuração ou resposta referente a security manual linking enabled em update auth config. |
| `body.SecurityRefreshTokenReuseInterval` | `*int64` | Não | Campo de configuração ou resposta referente a security refresh token reuse interval em update auth config. |
| `body.SecuritySbForwardedForEnabled` | `*bool` | Não | Campo de configuração ou resposta referente a security sb forwarded for enabled em update auth config. |
| `body.SecurityUpdatePasswordRequireCurrentPassword` | `*bool` | Não | Campo de configuração ou resposta referente a security update password require current password em update auth config. |
| `body.SecurityUpdatePasswordRequireReauthentication` | `*bool` | Não | Campo de configuração ou resposta referente a security update password require reauthentication em update auth config. |
| `body.SessionsInactivityTimeout` | `*float64` | Não | Campo de configuração ou resposta referente a sessions inactivity timeout em update auth config. |
| `body.SessionsSinglePerUser` | `*bool` | Não | Campo de configuração ou resposta referente a sessions single per user em update auth config. |
| `body.SessionsTags` | `*string` | Não | Campo de configuração ou resposta referente a sessions tags em update auth config. |
| `body.SessionsTimebox` | `*float64` | Não | Campo de configuração ou resposta referente a sessions timebox em update auth config. |
| `body.SiteURL` | `*string` | Não | URL principal da aplicação usada pelo Supabase Auth em redirecionamentos. |
| `body.SMSAutoconfirm` | `*bool` | Não | Confirma automaticamente telefones cadastrados sem exigir OTP. |
| `body.SMSMaxFrequency` | `*int64` | Não | Intervalo mínimo em segundos entre envios de SMS ao mesmo número. |
| `body.SMSMessagebirdAccessKey` | `Secret` | Não | Campo de configuração ou resposta referente a SMS messagebird access key em update auth config. |
| `body.SMSMessagebirdOriginator` | `*string` | Não | Campo de configuração ou resposta referente a SMS messagebird originator em update auth config. |
| `body.SMSOTPExp` | `*int64` | Não | Validade do código OTP por SMS em segundos. |
| `body.SMSOTPLength` | `*int64` | Não | Quantidade de dígitos do código OTP por SMS. |
| `body.SMSProvider` | `*string` | Não | Provedor de SMS configurado no Auth (Twilio, Vonage, MessageBird, etc.). |
| `body.SMSTemplate` | `*string` | Não | Modelo de mensagem SMS enviado com o código OTP. |
| `body.SMSTestOTP` | `*string` | Não | Campo de configuração ou resposta referente a SMS test otp em update auth config. |
| `body.SMSTestOTPValidUntil` | `*string` | Não | Campo de configuração ou resposta referente a SMS test otp valid until em update auth config. |
| `body.SMSTextlocalAPIKey` | `Secret` | Não | Campo de configuração ou resposta referente a SMS textlocal API key em update auth config. |
| `body.SMSTextlocalSender` | `*string` | Não | Campo de configuração ou resposta referente a SMS textlocal sender em update auth config. |
| `body.SMSTwilioAccountSid` | `*string` | Não | Campo de configuração ou resposta referente a SMS twilio account sid em update auth config. |
| `body.SMSTwilioAuthToken` | `Secret` | Não | Campo de configuração ou resposta referente a SMS twilio auth token em update auth config. |
| `body.SMSTwilioContentSid` | `*string` | Não | Campo de configuração ou resposta referente a SMS twilio content sid em update auth config. |
| `body.SMSTwilioMessageServiceSid` | `*string` | Não | Campo de configuração ou resposta referente a SMS twilio message service sid em update auth config. |
| `body.SMSTwilioVerifyAccountSid` | `*string` | Não | Campo de configuração ou resposta referente a SMS twilio verify account sid em update auth config. |
| `body.SMSTwilioVerifyAuthToken` | `Secret` | Não | Campo de configuração ou resposta referente a SMS twilio verify auth token em update auth config. |
| `body.SMSTwilioVerifyMessageServiceSid` | `*string` | Não | Campo de configuração ou resposta referente a SMS twilio verify message service sid em update auth config. |
| `body.SMSVonageAPIKey` | `Secret` | Não | Campo de configuração ou resposta referente a SMS vonage API key em update auth config. |
| `body.SMSVonageAPISecret` | `Secret` | Não | Campo de configuração ou resposta referente a SMS vonage API secret em update auth config. |
| `body.SMSVonageFrom` | `*string` | Não | Campo de configuração ou resposta referente a SMS vonage from em update auth config. |
| `body.SMTPAdminEmail` | `*string` | Não | E-mail remetente configurado no SMTP do Auth. |
| `body.SMTPHost` | `*string` | Não | Servidor SMTP customizado para envio de e-mails do Auth. |
| `body.SMTPMaxFrequency` | `*int64` | Não | Intervalo mínimo em segundos entre envios de e-mail para o mesmo usuário. |
| `body.SMTPPass` | `Secret` | Não | Senha SMTP protegida em Secret. |
| `body.SMTPPort` | `*string` | Não | Porta do servidor SMTP customizado. |
| `body.SMTPSenderName` | `*string` | Não | Nome de exibição do remetente SMTP. |
| `body.SMTPUser` | `*string` | Não | Usuário de autenticação SMTP. |
| `body.URIAllowList` | `*string` | Não | Lista de URLs de redirecionamento liberadas após login ou recuperação. |
| `body.WebauthnRpDisplayName` | `*string` | Não | Campo de configuração ou resposta referente a webauthn rp display name em update auth config. |
| `body.WebauthnRpID` | `*string` | Não | Campo de configuração ou resposta referente a webauthn rp identificador em update auth config. |
| `body.WebauthnRpOrigins` | `*string` | Não | Campo de configuração ou resposta referente a webauthn rp origins em update auth config. |

**Retorno:** `(*AuthConfigResponse, *Response, error)`. AuthConfigResponse com a configuração resultante.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `APIMaxRequestDuration` | `int64` | Campo de configuração ou resposta referente a API max request duration em auth config. |
| `CustomOAUTHEnabled` | `bool` | Campo de configuração ou resposta referente a custom OAuth enabled em auth config. |
| `CustomOAUTHMaxProviders` | `int64` | Campo de configuração ou resposta referente a custom OAuth max providers em auth config. |
| `DBMaxPoolSize` | `int64` | Campo de configuração ou resposta referente a do banco max pool size em auth config. |
| `DBMaxPoolSizeUnit` | `string` | Campo de configuração ou resposta referente a do banco max pool size unit em auth config. |
| `DisableSignup` | `bool` | Quando true, bloqueia novos cadastros públicos no Supabase Auth. |
| `ExternalAnonymousUsersEnabled` | `bool` | Habilita ou desabilita autenticação via usuários anônimos no projeto. |
| `ExternalAppleAdditionalClientIDS` | `string` | Lista adicional de Client IDs aceitos para Apple. |
| `ExternalAppleClientID` | `string` | Identificador Client ID OAuth do provedor Apple. |
| `ExternalAppleEmailOptional` | `bool` | Permite login via Apple mesmo sem e-mail verificado. |
| `ExternalAppleEnabled` | `bool` | Habilita ou desabilita autenticação via Apple no projeto. |
| `ExternalAppleSecret` | `Secret` | Segredo OAuth do provedor Apple protegido em Secret. |
| `ExternalAzureClientID` | `string` | Identificador Client ID OAuth do provedor Azure AD. |
| `ExternalAzureEmailOptional` | `bool` | Permite login via Azure AD mesmo sem e-mail verificado. |
| `ExternalAzureEnabled` | `bool` | Habilita ou desabilita autenticação via Azure AD no projeto. |
| `ExternalAzureSecret` | `Secret` | Segredo OAuth do provedor Azure AD protegido em Secret. |
| `ExternalAzureURL` | `string` | URL base do servidor Azure AD configurado para login. |
| `ExternalBitbucketClientID` | `string` | Identificador Client ID OAuth do provedor Bitbucket. |
| `ExternalBitbucketEmailOptional` | `bool` | Permite login via Bitbucket mesmo sem e-mail verificado. |
| `ExternalBitbucketEnabled` | `bool` | Habilita ou desabilita autenticação via Bitbucket no projeto. |
| `ExternalBitbucketSecret` | `Secret` | Segredo OAuth do provedor Bitbucket protegido em Secret. |
| `ExternalDiscordClientID` | `string` | Identificador Client ID OAuth do provedor Discord. |
| `ExternalDiscordEmailOptional` | `bool` | Permite login via Discord mesmo sem e-mail verificado. |
| `ExternalDiscordEnabled` | `bool` | Habilita ou desabilita autenticação via Discord no projeto. |
| `ExternalDiscordSecret` | `Secret` | Segredo OAuth do provedor Discord protegido em Secret. |
| `ExternalEmailEnabled` | `bool` | Habilita ou desabilita autenticação via E-mail no projeto. |
| `ExternalEmailMagicLinkDisabled` | `bool` | Desativa login por link mágico no fluxo de E-mail. |
| `ExternalFacebookClientID` | `string` | Identificador Client ID OAuth do provedor Facebook. |
| `ExternalFacebookEmailOptional` | `bool` | Permite login via Facebook mesmo sem e-mail verificado. |
| `ExternalFacebookEnabled` | `bool` | Habilita ou desabilita autenticação via Facebook no projeto. |
| `ExternalFacebookSecret` | `Secret` | Segredo OAuth do provedor Facebook protegido em Secret. |
| `ExternalFigmaClientID` | `string` | Identificador Client ID OAuth do provedor Figma. |
| `ExternalFigmaEmailOptional` | `bool` | Permite login via Figma mesmo sem e-mail verificado. |
| `ExternalFigmaEnabled` | `bool` | Habilita ou desabilita autenticação via Figma no projeto. |
| `ExternalFigmaSecret` | `Secret` | Segredo OAuth do provedor Figma protegido em Secret. |
| `ExternalGithubClientID` | `string` | Identificador Client ID OAuth do provedor GitHub. |
| `ExternalGithubEmailOptional` | `bool` | Permite login via GitHub mesmo sem e-mail verificado. |
| `ExternalGithubEnabled` | `bool` | Habilita ou desabilita autenticação via GitHub no projeto. |
| `ExternalGithubSecret` | `Secret` | Segredo OAuth do provedor GitHub protegido em Secret. |
| `ExternalGitlabClientID` | `string` | Identificador Client ID OAuth do provedor GitLab. |
| `ExternalGitlabEmailOptional` | `bool` | Permite login via GitLab mesmo sem e-mail verificado. |
| `ExternalGitlabEnabled` | `bool` | Habilita ou desabilita autenticação via GitLab no projeto. |
| `ExternalGitlabSecret` | `Secret` | Segredo OAuth do provedor GitLab protegido em Secret. |
| `ExternalGitlabURL` | `string` | URL base do servidor GitLab configurado para login. |
| `ExternalGoogleAdditionalClientIDS` | `string` | Lista adicional de Client IDs aceitos para Google. |
| `ExternalGoogleClientID` | `string` | Identificador Client ID OAuth do provedor Google. |
| `ExternalGoogleEmailOptional` | `bool` | Permite login via Google mesmo sem e-mail verificado. |
| `ExternalGoogleEnabled` | `bool` | Habilita ou desabilita autenticação via Google no projeto. |
| `ExternalGoogleSecret` | `Secret` | Segredo OAuth do provedor Google protegido em Secret. |
| `ExternalGoogleSkipNonceCheck` | `bool` | Ignora a checagem de nonce em tokens OIDC do Google. |
| `ExternalKakaoClientID` | `string` | Identificador Client ID OAuth do provedor Kakao. |
| `ExternalKakaoEmailOptional` | `bool` | Permite login via Kakao mesmo sem e-mail verificado. |
| `ExternalKakaoEnabled` | `bool` | Habilita ou desabilita autenticação via Kakao no projeto. |
| `ExternalKakaoSecret` | `Secret` | Segredo OAuth do provedor Kakao protegido em Secret. |
| `ExternalKeycloakClientID` | `string` | Identificador Client ID OAuth do provedor Keycloak. |
| `ExternalKeycloakEmailOptional` | `bool` | Permite login via Keycloak mesmo sem e-mail verificado. |
| `ExternalKeycloakEnabled` | `bool` | Habilita ou desabilita autenticação via Keycloak no projeto. |
| `ExternalKeycloakSecret` | `Secret` | Segredo OAuth do provedor Keycloak protegido em Secret. |
| `ExternalKeycloakURL` | `string` | URL base do servidor Keycloak configurado para login. |
| `ExternalLinkedinOIDCClientID` | `string` | Identificador Client ID OAuth do provedor LinkedIn OIDC. |
| `ExternalLinkedinOIDCEmailOptional` | `bool` | Permite login via LinkedIn OIDC mesmo sem e-mail verificado. |
| `ExternalLinkedinOIDCEnabled` | `bool` | Habilita ou desabilita autenticação via LinkedIn OIDC no projeto. |
| `ExternalLinkedinOIDCSecret` | `Secret` | Segredo OAuth do provedor LinkedIn OIDC protegido em Secret. |
| `ExternalNotionClientID` | `string` | Identificador Client ID OAuth do provedor Notion. |
| `ExternalNotionEmailOptional` | `bool` | Permite login via Notion mesmo sem e-mail verificado. |
| `ExternalNotionEnabled` | `bool` | Habilita ou desabilita autenticação via Notion no projeto. |
| `ExternalNotionSecret` | `Secret` | Segredo OAuth do provedor Notion protegido em Secret. |
| `ExternalPhoneEnabled` | `bool` | Habilita ou desabilita autenticação via Telefone no projeto. |
| `ExternalSlackClientID` | `string` | Identificador Client ID OAuth do provedor Slack. |
| `ExternalSlackEmailOptional` | `bool` | Permite login via Slack mesmo sem e-mail verificado. |
| `ExternalSlackEnabled` | `bool` | Habilita ou desabilita autenticação via Slack no projeto. |
| `ExternalSlackOIDCClientID` | `string` | Identificador Client ID OAuth do provedor Slack OIDC. |
| `ExternalSlackOIDCEmailOptional` | `bool` | Permite login via Slack OIDC mesmo sem e-mail verificado. |
| `ExternalSlackOIDCEnabled` | `bool` | Habilita ou desabilita autenticação via Slack OIDC no projeto. |
| `ExternalSlackOIDCSecret` | `Secret` | Segredo OAuth do provedor Slack OIDC protegido em Secret. |
| `ExternalSlackSecret` | `Secret` | Segredo OAuth do provedor Slack protegido em Secret. |
| `ExternalSpotifyClientID` | `string` | Identificador Client ID OAuth do provedor Spotify. |
| `ExternalSpotifyEmailOptional` | `bool` | Permite login via Spotify mesmo sem e-mail verificado. |
| `ExternalSpotifyEnabled` | `bool` | Habilita ou desabilita autenticação via Spotify no projeto. |
| `ExternalSpotifySecret` | `Secret` | Segredo OAuth do provedor Spotify protegido em Secret. |
| `ExternalTwitchClientID` | `string` | Identificador Client ID OAuth do provedor Twitch. |
| `ExternalTwitchEmailOptional` | `bool` | Permite login via Twitch mesmo sem e-mail verificado. |
| `ExternalTwitchEnabled` | `bool` | Habilita ou desabilita autenticação via Twitch no projeto. |
| `ExternalTwitchSecret` | `Secret` | Segredo OAuth do provedor Twitch protegido em Secret. |
| `ExternalTwitterClientID` | `string` | Identificador Client ID OAuth do provedor Twitter. |
| `ExternalTwitterEmailOptional` | `bool` | Permite login via Twitter mesmo sem e-mail verificado. |
| `ExternalTwitterEnabled` | `bool` | Habilita ou desabilita autenticação via Twitter no projeto. |
| `ExternalTwitterSecret` | `Secret` | Segredo OAuth do provedor Twitter protegido em Secret. |
| `ExternalWeb3EthereumEnabled` | `bool` | Habilita ou desabilita autenticação via Web3 Ethereum no projeto. |
| `ExternalWeb3SolanaEnabled` | `bool` | Habilita ou desabilita autenticação via Web3 Solana no projeto. |
| `ExternalWorkosClientID` | `string` | Identificador Client ID OAuth do provedor WorkOS. |
| `ExternalWorkosEnabled` | `bool` | Habilita ou desabilita autenticação via WorkOS no projeto. |
| `ExternalWorkosSecret` | `Secret` | Segredo OAuth do provedor WorkOS protegido em Secret. |
| `ExternalWorkosURL` | `string` | URL base do servidor WorkOS configurado para login. |
| `ExternalXClientID` | `string` | Identificador Client ID OAuth do provedor X. |
| `ExternalXEmailOptional` | `bool` | Permite login via X mesmo sem e-mail verificado. |
| `ExternalXEnabled` | `bool` | Habilita ou desabilita autenticação via X no projeto. |
| `ExternalXSecret` | `Secret` | Segredo OAuth do provedor X protegido em Secret. |
| `ExternalZoomClientID` | `string` | Identificador Client ID OAuth do provedor Zoom. |
| `ExternalZoomEmailOptional` | `bool` | Permite login via Zoom mesmo sem e-mail verificado. |
| `ExternalZoomEnabled` | `bool` | Habilita ou desabilita autenticação via Zoom no projeto. |
| `ExternalZoomSecret` | `Secret` | Segredo OAuth do provedor Zoom protegido em Secret. |
| `HookAfterUserCreatedEnabled` | `bool` | Ativa o Auth Hook de após criação de usuário. |
| `HookAfterUserCreatedSecrets` | `Secret` | Segredo de assinatura do Auth Hook de após criação de usuário protegido em Secret. |
| `HookAfterUserCreatedURI` | `string` | Endereço HTTP ou função Postgres do Auth Hook de após criação de usuário. |
| `HookBeforeUserCreatedEnabled` | `bool` | Ativa o Auth Hook de antes da criação de usuário. |
| `HookBeforeUserCreatedSecrets` | `Secret` | Segredo de assinatura do Auth Hook de antes da criação de usuário protegido em Secret. |
| `HookBeforeUserCreatedURI` | `string` | Endereço HTTP ou função Postgres do Auth Hook de antes da criação de usuário. |
| `HookCustomAccessTokenEnabled` | `bool` | Ativa o Auth Hook de personalização de access token JWT. |
| `HookCustomAccessTokenSecrets` | `Secret` | Segredo de assinatura do Auth Hook de personalização de access token JWT protegido em Secret. |
| `HookCustomAccessTokenURI` | `string` | Endereço HTTP ou função Postgres do Auth Hook de personalização de access token JWT. |
| `HookMFAVerificationAttemptEnabled` | `bool` | Ativa o Auth Hook de tentativa de verificação MFA. |
| `HookMFAVerificationAttemptSecrets` | `Secret` | Segredo de assinatura do Auth Hook de tentativa de verificação MFA protegido em Secret. |
| `HookMFAVerificationAttemptURI` | `string` | Endereço HTTP ou função Postgres do Auth Hook de tentativa de verificação MFA. |
| `HookPasswordVerificationAttemptEnabled` | `bool` | Ativa o Auth Hook de tentativa de verificação de senha. |
| `HookPasswordVerificationAttemptSecrets` | `Secret` | Segredo de assinatura do Auth Hook de tentativa de verificação de senha protegido em Secret. |
| `HookPasswordVerificationAttemptURI` | `string` | Endereço HTTP ou função Postgres do Auth Hook de tentativa de verificação de senha. |
| `HookSendEmailEnabled` | `bool` | Ativa o Auth Hook de envio de e-mail. |
| `HookSendEmailSecrets` | `Secret` | Segredo de assinatura do Auth Hook de envio de e-mail protegido em Secret. |
| `HookSendEmailURI` | `string` | Endereço HTTP ou função Postgres do Auth Hook de envio de e-mail. |
| `HookSendSMSEnabled` | `bool` | Ativa o Auth Hook de envio de SMS. |
| `HookSendSMSSecrets` | `Secret` | Segredo de assinatura do Auth Hook de envio de SMS protegido em Secret. |
| `HookSendSMSURI` | `string` | Endereço HTTP ou função Postgres do Auth Hook de envio de SMS. |
| `JWTExp` | `int64` | Tempo de vida padrão dos tokens JWT do Auth em segundos. |
| `MailerAllowUnverifiedEmailSignIns` | `bool` | Permite login com contas cujo e-mail ainda não foi verificado. |
| `MailerAutoconfirm` | `bool` | Confirma automaticamente novos e-mails sem exigir clique no link. |
| `MailerNotificationsEmailChangedEnabled` | `bool` | Ativa o envio de e-mail de notificação de e-mail alterado. |
| `MailerNotificationsIdentityLinkedEnabled` | `bool` | Ativa o envio de e-mail de vínculo de identidade. |
| `MailerNotificationsIdentityUnlinkedEnabled` | `bool` | Ativa o envio de e-mail de desvínculo de identidade. |
| `MailerNotificationsMFAFactorEnrolledEnabled` | `bool` | Ativa o envio de e-mail de cadastro de fator MFA. |
| `MailerNotificationsMFAFactorUnenrolledEnabled` | `bool` | Ativa o envio de e-mail de remoção de fator MFA. |
| `MailerNotificationsPasswordChangedEnabled` | `bool` | Ativa o envio de e-mail de alteração de senha. |
| `MailerNotificationsPhoneChangedEnabled` | `bool` | Ativa o envio de e-mail de alteração de telefone. |
| `MailerOTPExp` | `int64` | Validade do código OTP por e-mail em segundos. |
| `MailerOTPLength` | `int64` | Quantidade de dígitos do código OTP por e-mail. |
| `MailerSecureEmailChangeEnabled` | `bool` | Exige confirmação nos endereços antigo e novo ao trocar de e-mail. |
| `MailerSubjectsConfirmation` | `string` | Assunto do e-mail de confirmação de cadastro. |
| `MailerSubjectsEmailChange` | `string` | Assunto do e-mail de alteração de e-mail. |
| `MailerSubjectsEmailChangedNotification` | `string` | Assunto do e-mail de notificação de e-mail alterado. |
| `MailerSubjectsIdentityLinkedNotification` | `string` | Assunto do e-mail de vínculo de identidade. |
| `MailerSubjectsIdentityUnlinkedNotification` | `string` | Assunto do e-mail de desvínculo de identidade. |
| `MailerSubjectsInvite` | `string` | Assunto do e-mail de convite de usuário. |
| `MailerSubjectsMagicLink` | `string` | Assunto do e-mail de link mágico de login. |
| `MailerSubjectsMFAFactorEnrolledNotification` | `string` | Assunto do e-mail de cadastro de fator MFA. |
| `MailerSubjectsMFAFactorUnenrolledNotification` | `string` | Assunto do e-mail de remoção de fator MFA. |
| `MailerSubjectsPasswordChangedNotification` | `string` | Assunto do e-mail de alteração de senha. |
| `MailerSubjectsPhoneChangedNotification` | `string` | Assunto do e-mail de alteração de telefone. |
| `MailerSubjectsReauthentication` | `string` | Assunto do e-mail de reautenticação. |
| `MailerSubjectsRecovery` | `string` | Assunto do e-mail de recuperação de senha. |
| `MailerTemplatesConfirmationContent` | `string` | Corpo HTML do template de e-mail de confirmação de cadastro. |
| `MailerTemplatesEmailChangeContent` | `string` | Corpo HTML do template de e-mail de alteração de e-mail. |
| `MailerTemplatesEmailChangedNotificationContent` | `string` | Corpo HTML do template de e-mail de notificação de e-mail alterado. |
| `MailerTemplatesIdentityLinkedNotificationContent` | `string` | Corpo HTML do template de e-mail de vínculo de identidade. |
| `MailerTemplatesIdentityUnlinkedNotificationContent` | `string` | Corpo HTML do template de e-mail de desvínculo de identidade. |
| `MailerTemplatesInviteContent` | `string` | Corpo HTML do template de e-mail de convite de usuário. |
| `MailerTemplatesMagicLinkContent` | `string` | Corpo HTML do template de e-mail de link mágico de login. |
| `MailerTemplatesMFAFactorEnrolledNotificationContent` | `string` | Corpo HTML do template de e-mail de cadastro de fator MFA. |
| `MailerTemplatesMFAFactorUnenrolledNotificationContent` | `string` | Corpo HTML do template de e-mail de remoção de fator MFA. |
| `MailerTemplatesPasswordChangedNotificationContent` | `string` | Corpo HTML do template de e-mail de alteração de senha. |
| `MailerTemplatesPhoneChangedNotificationContent` | `string` | Corpo HTML do template de e-mail de alteração de telefone. |
| `MailerTemplatesReauthenticationContent` | `string` | Corpo HTML do template de e-mail de reautenticação. |
| `MailerTemplatesRecoveryContent` | `string` | Corpo HTML do template de e-mail de recuperação de senha. |
| `MFAMaxEnrolledFactors` | `int64` | Campo de configuração ou resposta referente a MFA max enrolled factors em auth config. |
| `MFAPhoneEnrollEnabled` | `bool` | Campo de configuração ou resposta referente a MFA phone enroll enabled em auth config. |
| `MFAPhoneMaxFrequency` | `int64` | Campo de configuração ou resposta referente a MFA phone max frequency em auth config. |
| `MFAPhoneOTPLength` | `int64` | Campo de configuração ou resposta referente a MFA phone otp length em auth config. |
| `MFAPhoneTemplate` | `string` | Campo de configuração ou resposta referente a MFA phone template em auth config. |
| `MFAPhoneVerifyEnabled` | `bool` | Campo de configuração ou resposta referente a MFA phone verify enabled em auth config. |
| `MFATOTPEnrollEnabled` | `bool` | Campo de configuração ou resposta referente a mfatotp enroll enabled em auth config. |
| `MFATOTPVerifyEnabled` | `bool` | Campo de configuração ou resposta referente a mfatotp verify enabled em auth config. |
| `MFAWebAuthnEnrollEnabled` | `bool` | Campo de configuração ou resposta referente a MFA web authn enroll enabled em auth config. |
| `MFAWebAuthnVerifyEnabled` | `bool` | Campo de configuração ou resposta referente a MFA web authn verify enabled em auth config. |
| `NimbusOAUTHClientID` | `string` | Campo de configuração ou resposta referente a nimbus OAuth client identificador em auth config. |
| `NimbusOAUTHClientSecret` | `Secret` | Campo de configuração ou resposta referente a nimbus OAuth client secret em auth config. |
| `NimbusOAUTHEmailOptional` | `bool` | Campo de configuração ou resposta referente a nimbus OAuth email optional em auth config. |
| `OAUTHServerAllowDynamicRegistration` | `bool` | Campo de configuração ou resposta referente a OAuth server allow dynamic registration em auth config. |
| `OAUTHServerAuthorizationPath` | `string` | Campo de configuração ou resposta referente a OAuth server authorization path em auth config. |
| `OAUTHServerEnabled` | `bool` | Campo de configuração ou resposta referente a OAuth server enabled em auth config. |
| `PasskeyEnabled` | `bool` | Habilita autenticação sem senha por Passkey. |
| `PasswordHibpEnabled` | `bool` | Bloqueia senhas vazadas consultando Have I Been Pwned. |
| `PasswordMinLength` | `int64` | Tamanho mínimo exigido para senhas de usuários. |
| `PasswordRequiredCharacters` | `string` | Conjunto de caracteres obrigatórios na política de senha. |
| `RateLimitAnonymousUsers` | `int64` | Campo de configuração ou resposta referente a rate limit anonymous users em auth config. |
| `RateLimitEmailSent` | `int64` | Campo de configuração ou resposta referente a rate limit email sent em auth config. |
| `RateLimitOTP` | `int64` | Campo de configuração ou resposta referente a rate limit otp em auth config. |
| `RateLimitSMSSent` | `int64` | Campo de configuração ou resposta referente a rate limit SMS sent em auth config. |
| `RateLimitTokenRefresh` | `int64` | Campo de configuração ou resposta referente a rate limit token refresh em auth config. |
| `RateLimitVerify` | `int64` | Campo de configuração ou resposta referente a rate limit verify em auth config. |
| `RateLimitWeb3` | `int64` | Campo de configuração ou resposta referente a rate limit web3 em auth config. |
| `RefreshTokenRotationEnabled` | `bool` | Ativa rotação automática de refresh tokens do Auth. |
| `SAMLAllowEncryptedAssertions` | `bool` | Campo de configuração ou resposta referente a SAML allow encrypted assertions em auth config. |
| `SAMLEnabled` | `bool` | Habilita provedores SSO SAML 2.0 no Supabase Auth. |
| `SAMLExternalURL` | `string` | URL externa utilizada nas asserções SAML. |
| `SecurityCaptchaEnabled` | `bool` | Campo de configuração ou resposta referente a security captcha enabled em auth config. |
| `SecurityCaptchaProvider` | `string` | Campo de configuração ou resposta referente a security captcha provider em auth config. |
| `SecurityCaptchaSecret` | `Secret` | Campo de configuração ou resposta referente a security captcha secret em auth config. |
| `SecurityManualLinkingEnabled` | `bool` | Campo de configuração ou resposta referente a security manual linking enabled em auth config. |
| `SecurityRefreshTokenReuseInterval` | `int64` | Campo de configuração ou resposta referente a security refresh token reuse interval em auth config. |
| `SecuritySbForwardedForEnabled` | `bool` | Campo de configuração ou resposta referente a security sb forwarded for enabled em auth config. |
| `SecurityUpdatePasswordRequireCurrentPassword` | `bool` | Campo de configuração ou resposta referente a security update password require current password em auth config. |
| `SecurityUpdatePasswordRequireReauthentication` | `bool` | Campo de configuração ou resposta referente a security update password require reauthentication em auth config. |
| `SessionsInactivityTimeout` | `float64` | Campo de configuração ou resposta referente a sessions inactivity timeout em auth config. |
| `SessionsSinglePerUser` | `bool` | Campo de configuração ou resposta referente a sessions single per user em auth config. |
| `SessionsTags` | `string` | Campo de configuração ou resposta referente a sessions tags em auth config. |
| `SessionsTimebox` | `float64` | Campo de configuração ou resposta referente a sessions timebox em auth config. |
| `SiteURL` | `string` | URL principal da aplicação usada pelo Supabase Auth em redirecionamentos. |
| `SMSAutoconfirm` | `bool` | Confirma automaticamente telefones cadastrados sem exigir OTP. |
| `SMSMaxFrequency` | `int64` | Intervalo mínimo em segundos entre envios de SMS ao mesmo número. |
| `SMSMessagebirdAccessKey` | `Secret` | Campo de configuração ou resposta referente a SMS messagebird access key em auth config. |
| `SMSMessagebirdOriginator` | `string` | Campo de configuração ou resposta referente a SMS messagebird originator em auth config. |
| `SMSOTPExp` | `int64` | Validade do código OTP por SMS em segundos. |
| `SMSOTPLength` | `int64` | Quantidade de dígitos do código OTP por SMS. |
| `SMSProvider` | `string` | Provedor de SMS configurado no Auth (Twilio, Vonage, MessageBird, etc.). |
| `SMSTemplate` | `string` | Modelo de mensagem SMS enviado com o código OTP. |
| `SMSTestOTP` | `string` | Campo de configuração ou resposta referente a SMS test otp em auth config. |
| `SMSTestOTPValidUntil` | `string` | Campo de configuração ou resposta referente a SMS test otp valid until em auth config. |
| `SMSTextlocalAPIKey` | `Secret` | Campo de configuração ou resposta referente a SMS textlocal API key em auth config. |
| `SMSTextlocalSender` | `string` | Campo de configuração ou resposta referente a SMS textlocal sender em auth config. |
| `SMSTwilioAccountSid` | `string` | Campo de configuração ou resposta referente a SMS twilio account sid em auth config. |
| `SMSTwilioAuthToken` | `Secret` | Campo de configuração ou resposta referente a SMS twilio auth token em auth config. |
| `SMSTwilioContentSid` | `string` | Campo de configuração ou resposta referente a SMS twilio content sid em auth config. |
| `SMSTwilioMessageServiceSid` | `string` | Campo de configuração ou resposta referente a SMS twilio message service sid em auth config. |
| `SMSTwilioVerifyAccountSid` | `string` | Campo de configuração ou resposta referente a SMS twilio verify account sid em auth config. |
| `SMSTwilioVerifyAuthToken` | `Secret` | Campo de configuração ou resposta referente a SMS twilio verify auth token em auth config. |
| `SMSTwilioVerifyMessageServiceSid` | `string` | Campo de configuração ou resposta referente a SMS twilio verify message service sid em auth config. |
| `SMSVonageAPIKey` | `Secret` | Campo de configuração ou resposta referente a SMS vonage API key em auth config. |
| `SMSVonageAPISecret` | `Secret` | Campo de configuração ou resposta referente a SMS vonage API secret em auth config. |
| `SMSVonageFrom` | `string` | Campo de configuração ou resposta referente a SMS vonage from em auth config. |
| `SMTPAdminEmail` | `string` | E-mail remetente configurado no SMTP do Auth. |
| `SMTPHost` | `string` | Servidor SMTP customizado para envio de e-mails do Auth. |
| `SMTPMaxFrequency` | `int64` | Intervalo mínimo em segundos entre envios de e-mail para o mesmo usuário. |
| `SMTPPass` | `Secret` | Senha SMTP protegida em Secret. |
| `SMTPPort` | `string` | Porta do servidor SMTP customizado. |
| `SMTPSenderName` | `string` | Nome de exibição do remetente SMTP. |
| `SMTPUser` | `string` | Usuário de autenticação SMTP. |
| `URIAllowList` | `string` | Lista de URLs de redirecionamento liberadas após login ou recuperação. |
| `WebauthnRpDisplayName` | `string` | Campo de configuração ou resposta referente a webauthn rp display name em auth config. |
| `WebauthnRpID` | `string` | Campo de configuração ou resposta referente a webauthn rp identificador em auth config. |
| `WebauthnRpOrigins` | `string` | Campo de configuração ou resposta referente a webauthn rp origins em auth config. |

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
site := "https://app.example.com"
cfg, _, err := mgmt.Auth.UpdateAuthServiceConfig(ctx, "proj_ref_exemplo", supabase.UpdateAuthConfigBody{SiteURL: &site})
if err != nil {
	return err
}
fmt.Println(cfg.SiteURL)
```

### AuthConfig.UpdateProjectSigningKey

Altera o status de uma chave de assinatura JWT (por exemplo, promovendo standby para in_use ou revogando).

**Quando usar:** Execute a virada de chave durante a rotação de assinatura JWT.

**Rota da API:** `PATCH /v1/projects/{ref}/config/auth/signing-keys/{id}`

```go
func (s *AuthConfigService) UpdateProjectSigningKey(ctx context.Context, iD string, ref string, body UpdateSigningKeyBody) (*SigningKeyResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `iD` | `string` | Sim | Identificador da chave de assinatura. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `body.Status` | `string` | Sim | Estado operacional atual em update signing key. |

**Retorno:** `(*SigningKeyResponse, *Response, error)`. SigningKeyResponse atualizada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Algorithm` | `string` | Campo de configuração ou resposta referente a algorithm em signing key. |
| `CreatedAt` | `string` | Data e hora de criação registrada em signing key. |
| `ID` | `string` | Identificador único no contexto de signing key. |
| `PublicJWK` | `json.RawMessage` | Campo de configuração ou resposta referente a public JWKS em signing key. |
| `Status` | `string` | Estado operacional atual em signing key. |
| `UpdatedAt` | `string` | Data e hora da última atualização em signing key. |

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
key, _, err := mgmt.Auth.UpdateProjectSigningKey(ctx, "key_exemplo_001", "proj_ref_exemplo", supabase.UpdateSigningKeyBody{Status: "in_use"})
if err != nil {
	return err
}
fmt.Println(key.Status)
```

### AuthConfig.UpdateSSOProvider

Atualiza domínios, metadados XML/URL ou mapeamento de atributos de um provedor SSO SAML.

**Quando usar:** Renove o certificado ou ajuste os domínios de um provedor SAML existente.

**Rota da API:** `PUT /v1/projects/{ref}/config/auth/sso/providers/{provider_id}`

```go
func (s *AuthConfigService) UpdateSSOProvider(ctx context.Context, ref string, providerID string, body UpdateProviderBody) (*UpdateProviderResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `providerID` | `string` | Sim | UUID do provedor SSO. |
| `body.AttributeMapping.Keys` | `map[string]UpdateProviderBodyAttributeMappingKeysValue` | Sim | Campo de configuração ou resposta referente a keys em update provider body attribute mapping. |
| `body.Domains` | `[]string` | Não | Campo de configuração ou resposta referente a domains em update provider. |
| `body.MetadataURL` | `*string` | Não | Campo de configuração ou resposta referente a metadata URL em update provider. |
| `body.MetadataXML` | `*string` | Não | Campo de configuração ou resposta referente a metadata xml em update provider. |
| `body.NameIDFormat` | `*string` | Não | Campo de configuração ou resposta referente a name identificador format em update provider. |

**Retorno:** `(*UpdateProviderResponse, *Response, error)`. UpdateProviderResponse com a nova configuração.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `CreatedAt` | `string` | Data e hora de criação registrada em update provider. |
| `Domains` | `[]UpdateProviderResponseDomainsItem` | Campo de configuração ou resposta referente a domains em update provider. |
| `ID` | `string` | Identificador único no contexto de update provider. |
| `SAML` | `*UpdateProviderResponseSAML` | Campo de configuração ou resposta referente a SAML em update provider. |
| `UpdatedAt` | `string` | Data e hora da última atualização em update provider. |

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
metaURL := "https://idp.example.com/saml/metadata-v2.xml"
prov, _, err := mgmt.Auth.UpdateSSOProvider(ctx, "proj_ref_exemplo", "prov_exemplo_001", supabase.UpdateProviderBody{MetadataURL: &metaURL})
if err != nil {
	return err
}
fmt.Println(prov.ID)
```

