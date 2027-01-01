# Domains (Supabase SDK para Go)

Configuração, verificação DNS e ativação de domínios personalizados e subdomínios vanity.

### Domains.ActivateCustomHostname

Ativa o domínio personalizado configurado depois que a verificação DNS é concluída.

**Quando usar:** Chame após VerifyDNSConfig confirmar que o CNAME e os registros TXT estão propagados.

**Rota da API:** `POST /v1/projects/{ref}/custom-hostname/activate`

```go
func (s *DomainsService) ActivateCustomHostname(ctx context.Context, ref string) (*UpdateCustomHostnameResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |

**Retorno:** `(*UpdateCustomHostnameResponse, *Response, error)`. UpdateCustomHostnameResponse com status atualizado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `CustomHostname` | `string` | Domínio próprio configurado para o projeto. |
| `Data` | `UpdateCustomHostnameResponseData` | Campo de configuração ou resposta referente a data em update custom hostname. |
| `Status` | `string` | Estado operacional atual em update custom hostname. |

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
res, _, err := mgmt.Domains.ActivateCustomHostname(ctx, "proj_ref_exemplo")
if err != nil {
	return err
}
fmt.Println(res.Status, res.CustomHostname)
```

### Domains.ActivateVanitySubdomainConfig

Ativa um subdomínio personalizado (<nome>.supabase.co) previamente verificado para o projeto.

**Quando usar:** Chame após CheckVanitySubdomainAvailability confirmar disponibilidade.

**Rota da API:** `POST /v1/projects/{ref}/vanity-subdomain/activate`

```go
func (s *DomainsService) ActivateVanitySubdomainConfig(ctx context.Context, ref string, body VanitySubdomainBody) (*ActivateVanitySubdomainResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `body.VanitySubdomain` | `string` | Sim | Subdomínio personalizado escolhido em <nome>.supabase.co. |

**Retorno:** `(*ActivateVanitySubdomainResponse, *Response, error)`. ActivateVanitySubdomainResponse com o endereço CustomDomain ativo.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `CustomDomain` | `string` | Domínio customizado ou subdomínio vanity atribuído ao projeto. |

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
res, _, err := mgmt.Domains.ActivateVanitySubdomainConfig(ctx, "proj_ref_exemplo", supabase.VanitySubdomainBody{VanitySubdomain: "minha-empresa"})
if err != nil {
	return err
}
fmt.Println(res.CustomDomain)
```

### Domains.CheckVanitySubdomainAvailability

Verifica se um subdomínio personalizado desejado está livre para uso.

**Quando usar:** Valide disponibilidade antes de chamar ActivateVanitySubdomainConfig.

**Rota da API:** `POST /v1/projects/{ref}/vanity-subdomain/check-availability`

```go
func (s *DomainsService) CheckVanitySubdomainAvailability(ctx context.Context, ref string, body VanitySubdomainBody) (*SubdomainAvailabilityResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `body.VanitySubdomain` | `string` | Sim | Subdomínio personalizado escolhido em <nome>.supabase.co. |

**Retorno:** `(*SubdomainAvailabilityResponse, *Response, error)`. SubdomainAvailabilityResponse indicando Available.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Available` | `bool` | Campo de configuração ou resposta referente a available em subdomain availability. |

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
res, _, err := mgmt.Domains.CheckVanitySubdomainAvailability(ctx, "proj_ref_exemplo", supabase.VanitySubdomainBody{VanitySubdomain: "minha-empresa"})
if err != nil {
	return err
}
fmt.Println(res.Available)
```

### Domains.DeactivateVanitySubdomainConfig

Exclui a configuração de subdomínio personalizado do projeto, voltando ao endereço padrão.

**Quando usar:** Desative o subdomínio vanity quando migrar para domínio próprio ou encerrar o alias.

**Rota da API:** `DELETE /v1/projects/{ref}/vanity-subdomain`

```go
func (s *DomainsService) DeactivateVanitySubdomainConfig(ctx context.Context, ref string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |

**Retorno:** `(*Response, error)`. Retorna o *Response HTTP confirmando a desativação.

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
if _, err := mgmt.Domains.DeactivateVanitySubdomainConfig(ctx, "proj_ref_exemplo"); err != nil {
	return err
}
```

### Domains.DeleteHostnameConfig

Remove a configuração de domínio personalizado do projeto (e opcionalmente cancela o add-on).

**Quando usar:** Desconecte um domínio próprio antes de trocá-lo ou voltar ao endpoint padrão.

**Rota da API:** `DELETE /v1/projects/{ref}/custom-hostname`

```go
func (s *DomainsService) DeleteHostnameConfig(ctx context.Context, ref string, params *DomainsDeleteHostnameConfigParams) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `params.RemoveAddon` | `string` | Não | Quando "true", remove também o add-on de domínio personalizado da assinatura. |

**Retorno:** `(*Response, error)`. Retorna o *Response HTTP confirmando a remoção do domínio.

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
if _, err := mgmt.Domains.DeleteHostnameConfig(ctx, "proj_ref_exemplo", &supabase.DomainsDeleteHostnameConfigParams{RemoveAddon: "false"}); err != nil {
	return err
}
```

### Domains.GetHostnameConfig

Consulta o estado atual, status SSL e registros DNS exigidos do domínio personalizado.

**Quando usar:** Inspecione o progresso da validação de certificado e DNS.

**Rota da API:** `GET /v1/projects/{ref}/custom-hostname`

```go
func (s *DomainsService) GetHostnameConfig(ctx context.Context, ref string) (*UpdateCustomHostnameResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |

**Retorno:** `(*UpdateCustomHostnameResponse, *Response, error)`. UpdateCustomHostnameResponse com status e dados do certificado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `CustomHostname` | `string` | Domínio próprio configurado para o projeto. |
| `Data` | `UpdateCustomHostnameResponseData` | Campo de configuração ou resposta referente a data em update custom hostname. |
| `Status` | `string` | Estado operacional atual em update custom hostname. |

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
res, _, err := mgmt.Domains.GetHostnameConfig(ctx, "proj_ref_exemplo")
if err != nil {
	return err
}
fmt.Println(res.Status, res.CustomHostname)
```

### Domains.GetVanitySubdomainConfig

Consulta o subdomínio personalizado configurado atualmente no projeto.

**Quando usar:** Verifique qual subdomínio vanity está ativo.

**Rota da API:** `GET /v1/projects/{ref}/vanity-subdomain`

```go
func (s *DomainsService) GetVanitySubdomainConfig(ctx context.Context, ref string) (*VanitySubdomainConfigResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |

**Retorno:** `(*VanitySubdomainConfigResponse, *Response, error)`. VanitySubdomainConfigResponse com CustomDomain e Status.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `CustomDomain` | `string` | Domínio customizado ou subdomínio vanity atribuído ao projeto. |
| `Status` | `string` | Estado operacional atual em vanity subdomain config. |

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
res, _, err := mgmt.Domains.GetVanitySubdomainConfig(ctx, "proj_ref_exemplo")
if err != nil {
	return err
}
fmt.Println(res.Status, res.CustomDomain)
```

### Domains.UpdateHostnameConfig

Inicializa ou altera o domínio personalizado desejado para o projeto.

**Quando usar:** Inicie o processo de emissão de certificado e validação DNS para um novo hostname.

**Rota da API:** `POST /v1/projects/{ref}/custom-hostname/initialize`

```go
func (s *DomainsService) UpdateHostnameConfig(ctx context.Context, ref string, body UpdateCustomHostnameBody) (*UpdateCustomHostnameResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `body.CustomHostname` | `string` | Sim | Domínio próprio configurado para o projeto. |

**Retorno:** `(*UpdateCustomHostnameResponse, *Response, error)`. UpdateCustomHostnameResponse com os registros DNS a publicar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `CustomHostname` | `string` | Domínio próprio configurado para o projeto. |
| `Data` | `UpdateCustomHostnameResponseData` | Campo de configuração ou resposta referente a data em update custom hostname. |
| `Status` | `string` | Estado operacional atual em update custom hostname. |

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
res, _, err := mgmt.Domains.UpdateHostnameConfig(ctx, "proj_ref_exemplo", supabase.UpdateCustomHostnameBody{CustomHostname: "api.example.com"})
if err != nil {
	return err
}
fmt.Println(res.Status)
```

### Domains.VerifyDNSConfig

Solicita nova verificação dos registros DNS configurados para o domínio personalizado.

**Quando usar:** Chame depois de propagar os registros DNS no seu provedor para liberar a ativação.

**Rota da API:** `POST /v1/projects/{ref}/custom-hostname/reverify`

```go
func (s *DomainsService) VerifyDNSConfig(ctx context.Context, ref string) (*UpdateCustomHostnameResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |

**Retorno:** `(*UpdateCustomHostnameResponse, *Response, error)`. UpdateCustomHostnameResponse com o estado atualizado da validação.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `CustomHostname` | `string` | Domínio próprio configurado para o projeto. |
| `Data` | `UpdateCustomHostnameResponseData` | Campo de configuração ou resposta referente a data em update custom hostname. |
| `Status` | `string` | Estado operacional atual em update custom hostname. |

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
res, _, err := mgmt.Domains.VerifyDNSConfig(ctx, "proj_ref_exemplo")
if err != nil {
	return err
}
fmt.Println(res.Status)
```

