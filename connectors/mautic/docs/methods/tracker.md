# Tracker (Mautic SDK para Go)

Rastreamento público server-side sem credenciais REST (page views, pixel, identificação, formulários públicos, redirecionamentos e conteúdo dinâmico).

### Tracker.DynamicContent

Solicita o HTML personalizado de um slot de Dynamic Web Content (GET /dwc/{slotAlias}) para a sessão do visitante.

**Quando usar:** Renderize blocos personalizados do Mautic no backend sem depender de JavaScript no navegador.

**Rota da API:** `GET /dwc/{slotAlias}`

```go
func (t *Tracker) DynamicContent(ctx context.Context, session *TrackingSession, slotAlias string, req DynamicContentRequest) (*DynamicContentResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `session.ContactID` | `int` | Não | ID numérico do contato identificado pelo Mautic (mtc_id). |
| `session.DeviceID` | `Secret` | Não | Identificador do dispositivo (mautic_device_id) protegido em Secret. |
| `session.RefererID` | `Secret` | Não | ID do último hit de página (mautic_referer_id) protegido em Secret. |
| `session.Blocked` | `bool` | Não | Indica se o Mautic sinalizou Blocked-Tracking para este visitante. |
| `session.ExtraCookies.Name` | `string` | Não | Nome do cookie HTTP (ex.: "mautic_device_id"). |
| `session.ExtraCookies.Value` | `Secret` | Não | Valor opaco do cookie encapsulado em Secret. |
| `slotAlias` | `string` | Sim | Identificador do slot DWC configurado no Mautic. |
| `req.PageURL` | `string` | Não | URL HTTP/HTTPS da página onde o slot será exibido. |
| `req.Fields` | `map[string]string` | Não | Campos publicamente atualizáveis do contato. |
| `req.Visitor.IP` | `string` | Não | Endereço IPv4 ou IPv6 validado do visitante enviado em X-Forwarded-For. |
| `req.Visitor.UserAgent` | `string` | Não | User-Agent do navegador do visitante. |
| `req.Visitor.Origin` | `string` | Não | Cabeçalho Origin específico desta requisição (sobrescreve o padrão do Tracker). |
| `req.Visitor.Referer` | `string` | Não | URL HTTP/HTTPS de referência opcional. |
| `req.Visitor.RespectDoNotTrack` | `bool` | Não | Envia DNT: 1 quando true (respeitado no Mautic 7+). |
| `req.Visitor.GlobalPrivacyControl` | `bool` | Não | Envia Sec-GPC: 1 quando true (respeitado no Mautic 7+). |

**Retorno:** `(*DynamicContentResult, *Response, error)`. DynamicContentResult indicando se houve conteúdo (Found) e o HTML devolvido.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Found` | `bool` | True em HTTP 200 quando há conteúdo aplicável e false em HTTP 204. |
| `Content` | `string` | HTML ou texto retornado para o slot. |
| `ContactID` | `int` | ID numérico do contato identificado (0 se não rastreado). |
| `SessionID` | `Secret` | Identificador "sid" protegido em Secret. |
| `DeviceID` | `Secret` | Identificador "device_id" protegido em Secret. |

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
tr, err := mautic.NewTracker(mautic.WithTrackerBaseURL("https://mautic.example.com"))
if err != nil {
	return err
}
sess := mautic.NewTrackingSession()
res, _, err := tr.DynamicContent(ctx, sess, "banner-home", mautic.DynamicContentRequest{PageURL: "https://app.example.com"})
if err != nil {
	return err
}
fmt.Println(res.Found, res.Content)
```

### Tracker.GetContact

Consulta em GET /mtc qual contato e dispositivo o Mautic reconhece para a sessão atual.

**Quando usar:** Sincronize o ID de contato e os cookies de rastreamento sem registrar um novo page hit.

**Rota da API:** `GET /mtc`

```go
func (t *Tracker) GetContact(ctx context.Context, session *TrackingSession, visitor VisitorContext) (*TrackedContact, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `session.ContactID` | `int` | Não | ID numérico do contato identificado pelo Mautic (mtc_id). |
| `session.DeviceID` | `Secret` | Não | Identificador do dispositivo (mautic_device_id) protegido em Secret. |
| `session.RefererID` | `Secret` | Não | ID do último hit de página (mautic_referer_id) protegido em Secret. |
| `session.Blocked` | `bool` | Não | Indica se o Mautic sinalizou Blocked-Tracking para este visitante. |
| `session.ExtraCookies.Name` | `string` | Não | Nome do cookie HTTP (ex.: "mautic_device_id"). |
| `session.ExtraCookies.Value` | `Secret` | Não | Valor opaco do cookie encapsulado em Secret. |
| `visitor.IP` | `string` | Não | Endereço IPv4 ou IPv6 validado do visitante enviado em X-Forwarded-For. |
| `visitor.UserAgent` | `string` | Não | User-Agent do navegador do visitante. |
| `visitor.Origin` | `string` | Não | Cabeçalho Origin específico desta requisição (sobrescreve o padrão do Tracker). |
| `visitor.Referer` | `string` | Não | URL HTTP/HTTPS de referência opcional. |
| `visitor.RespectDoNotTrack` | `bool` | Não | Envia DNT: 1 quando true (respeitado no Mautic 7+). |
| `visitor.GlobalPrivacyControl` | `bool` | Não | Envia Sec-GPC: 1 quando true (respeitado no Mautic 7+). |

**Retorno:** `(*TrackedContact, *Response, error)`. TrackedContact com ContactID, SessionID e DeviceID.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ContactID` | `int` | ID numérico do contato associado à sessão (0 se anônimo). |
| `SessionID` | `Secret` | Identificador "sid" da sessão protegido em Secret. |
| `DeviceID` | `Secret` | Identificador "device_id" protegido em Secret. |

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
tr, err := mautic.NewTracker(mautic.WithTrackerBaseURL("https://mautic.example.com"))
if err != nil {
	return err
}
sess := mautic.NewTrackingSession()
tc, _, err := tr.GetContact(ctx, sess, mautic.VisitorContext{UserAgent: "Mozilla/5.0"})
if err != nil {
	return err
}
fmt.Println(tc.ContactID)
```

### Tracker.Identify

Identifica ou atualiza um visitante em POST /mtc/event usando campos marcados como publicamente atualizáveis no Mautic.

**Quando usar:** Associe email, nome ou tags ao visitante anônimo logo após login ou cadastro no seu site.

**Rota da API:** `POST /mtc/event`

```go
func (t *Tracker) Identify(ctx context.Context, session *TrackingSession, req IdentifyRequest) (*TrackEventResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `session.ContactID` | `int` | Não | ID numérico do contato identificado pelo Mautic (mtc_id). |
| `session.DeviceID` | `Secret` | Não | Identificador do dispositivo (mautic_device_id) protegido em Secret. |
| `session.RefererID` | `Secret` | Não | ID do último hit de página (mautic_referer_id) protegido em Secret. |
| `session.Blocked` | `bool` | Não | Indica se o Mautic sinalizou Blocked-Tracking para este visitante. |
| `session.ExtraCookies.Name` | `string` | Não | Nome do cookie HTTP (ex.: "mautic_device_id"). |
| `session.ExtraCookies.Value` | `Secret` | Não | Valor opaco do cookie encapsulado em Secret. |
| `req.PageURL` | `string` | Sim | URL HTTP/HTTPS associada à identificação (obrigatório). |
| `req.PageTitle` | `string` | Não | Título opcional da página. |
| `req.Email` | `string` | Não | Atalho para o campo publicamente atualizável "email". |
| `req.FirstName` | `string` | Não | Atalho para o campo publicamente atualizável "firstname". |
| `req.LastName` | `string` | Não | Atalho para o campo publicamente atualizável "lastname". |
| `req.Tags` | `[]string` | Não | Tags a acrescentar ou remover do contato. |
| `req.Fields` | `map[string]string` | Não | Campos adicionais publicamente atualizáveis. |
| `req.Visitor.IP` | `string` | Não | Endereço IPv4 ou IPv6 validado do visitante enviado em X-Forwarded-For. |
| `req.Visitor.UserAgent` | `string` | Não | User-Agent do navegador do visitante. |
| `req.Visitor.Origin` | `string` | Não | Cabeçalho Origin específico desta requisição (sobrescreve o padrão do Tracker). |
| `req.Visitor.Referer` | `string` | Não | URL HTTP/HTTPS de referência opcional. |
| `req.Visitor.RespectDoNotTrack` | `bool` | Não | Envia DNT: 1 quando true (respeitado no Mautic 7+). |
| `req.Visitor.GlobalPrivacyControl` | `bool` | Não | Envia Sec-GPC: 1 quando true (respeitado no Mautic 7+). |

**Retorno:** `(*TrackEventResult, *Response, error)`. TrackEventResult confirmando rastreamento e ID do contato.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Success` | `bool` | Indica se o Mautic retornou success=1. |
| `Tracked` | `bool` | Indica se o visitante recebeu ID de contato ou dispositivo ativo. |
| `ContactID` | `int` | ID numérico do contato rastreado (0 quando não identificado). |
| `SessionID` | `Secret` | Identificador "sid" devolvido pelo Mautic protegido em Secret. |
| `DeviceID` | `Secret` | Identificador "device_id" protegido em Secret. |
| `Events` | `json.RawMessage` | Payload JSON bruto de eventos retornados pelo Mautic. |

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
tr, err := mautic.NewTracker(mautic.WithTrackerBaseURL("https://mautic.example.com"))
if err != nil {
	return err
}
sess := mautic.NewTrackingSession()
res, _, err := tr.Identify(ctx, sess, mautic.IdentifyRequest{
	PageURL:   "https://app.example.com/conta",
	Email:     "ana@example.com",
	FirstName: "Ana",
})
if err != nil {
	return err
}
fmt.Println(res.ContactID)
```

### Tracker.ResolveRedirect

Consulta um link rastreado GET /r/{redirectID} e devolve o destino do redirecionamento 3xx sem segui-lo automaticamente.

**Quando usar:** Registre cliques server-side e obtenha a URL final Location com segurança contra SSRF.

**Rota da API:** `GET /r/{redirectID}`

```go
func (t *Tracker) ResolveRedirect(ctx context.Context, session *TrackingSession, redirectID string, req RedirectRequest) (*RedirectResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `session.ContactID` | `int` | Não | ID numérico do contato identificado pelo Mautic (mtc_id). |
| `session.DeviceID` | `Secret` | Não | Identificador do dispositivo (mautic_device_id) protegido em Secret. |
| `session.RefererID` | `Secret` | Não | ID do último hit de página (mautic_referer_id) protegido em Secret. |
| `session.Blocked` | `bool` | Não | Indica se o Mautic sinalizou Blocked-Tracking para este visitante. |
| `session.ExtraCookies.Name` | `string` | Não | Nome do cookie HTTP (ex.: "mautic_device_id"). |
| `session.ExtraCookies.Value` | `Secret` | Não | Valor opaco do cookie encapsulado em Secret. |
| `redirectID` | `string` | Sim | Identificador do link rastreado no Mautic. |
| `req.Clickthrough` | `string` | Não | Token clickthrough (ct) opcional. |
| `req.Query` | `map[string]string` | Não | Parâmetros extras de query encaminhados na requisição. |
| `req.Visitor.IP` | `string` | Não | Endereço IPv4 ou IPv6 validado do visitante enviado em X-Forwarded-For. |
| `req.Visitor.UserAgent` | `string` | Não | User-Agent do navegador do visitante. |
| `req.Visitor.Origin` | `string` | Não | Cabeçalho Origin específico desta requisição (sobrescreve o padrão do Tracker). |
| `req.Visitor.Referer` | `string` | Não | URL HTTP/HTTPS de referência opcional. |
| `req.Visitor.RespectDoNotTrack` | `bool` | Não | Envia DNT: 1 quando true (respeitado no Mautic 7+). |
| `req.Visitor.GlobalPrivacyControl` | `bool` | Não | Envia Sec-GPC: 1 quando true (respeitado no Mautic 7+). |

**Retorno:** `(*RedirectResult, *Response, error)`. RedirectResult com StatusCode, Location sanitizado e sinalizador TrackingBlocked.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `StatusCode` | `int` | Código HTTP 3xx recebido (normalmente 302). |
| `Location` | `string` | URL de destino sanitizada lida do cabeçalho Location. |
| `TrackingBlocked` | `bool` | Indica se o Mautic definiu o cookie Blocked-Tracking. |

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
tr, err := mautic.NewTracker(mautic.WithTrackerBaseURL("https://mautic.example.com"))
if err != nil {
	return err
}
sess := mautic.NewTrackingSession()
res, _, err := tr.ResolveRedirect(ctx, sess, "abc123", mautic.RedirectRequest{Clickthrough: "ct_exemplo"})
if err != nil {
	return err
}
fmt.Println(res.StatusCode, res.Location)
```

### Tracker.SubmitForm

Envia uma submissão pública de formulário para POST /form/submit?ajax=1 sem precisar de credenciais REST.

**Quando usar:** Encaminhe formulários do seu frontend pelo backend mantendo cookies de rastreamento e IP do visitante.

**Rota da API:** `POST /form/submit`

```go
func (t *Tracker) SubmitForm(ctx context.Context, session *TrackingSession, req PublicFormSubmission) (*PublicFormResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `session.ContactID` | `int` | Não | ID numérico do contato identificado pelo Mautic (mtc_id). |
| `session.DeviceID` | `Secret` | Não | Identificador do dispositivo (mautic_device_id) protegido em Secret. |
| `session.RefererID` | `Secret` | Não | ID do último hit de página (mautic_referer_id) protegido em Secret. |
| `session.Blocked` | `bool` | Não | Indica se o Mautic sinalizou Blocked-Tracking para este visitante. |
| `session.ExtraCookies.Name` | `string` | Não | Nome do cookie HTTP (ex.: "mautic_device_id"). |
| `session.ExtraCookies.Value` | `Secret` | Não | Valor opaco do cookie encapsulado em Secret. |
| `req.FormID` | `int` | Não | ID numérico do formulário no Mautic (obrigatório, maior que zero). |
| `req.FormName` | `string` | Não | Alias opcional do formulário (mauticform[formName]). |
| `req.ReturnURL` | `string` | Não | URL HTTP/HTTPS opcional de retorno após envio. |
| `req.Fields` | `map[string]string` | Não | Mapa de alias para valor textual dos campos simples. |
| `req.MultiFields` | `map[string][]string` | Não | Mapa de alias para listas de valores em checkboxes ou multi-select. |
| `req.Visitor.IP` | `string` | Não | Endereço IPv4 ou IPv6 validado do visitante enviado em X-Forwarded-For. |
| `req.Visitor.UserAgent` | `string` | Não | User-Agent do navegador do visitante. |
| `req.Visitor.Origin` | `string` | Não | Cabeçalho Origin específico desta requisição (sobrescreve o padrão do Tracker). |
| `req.Visitor.Referer` | `string` | Não | URL HTTP/HTTPS de referência opcional. |
| `req.Visitor.RespectDoNotTrack` | `bool` | Não | Envia DNT: 1 quando true (respeitado no Mautic 7+). |
| `req.Visitor.GlobalPrivacyControl` | `bool` | Não | Envia Sec-GPC: 1 quando true (respeitado no Mautic 7+). |

**Retorno:** `(*PublicFormResult, *Response, error)`. PublicFormResult com sucesso, mensagem, redirecionamento ou erros de validação por campo.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Success` | `bool` | Indica se o Mautic aceitou a submissão (success=1). |
| `FormName` | `string` | Alias do formulário ecoado na resposta. |
| `Redirect` | `string` | URL de redirecionamento pós-envio configurada no formulário. |
| `HideForm` | `bool` | Indica se o Mautic orienta ocultar o formulário após o envio. |
| `SuccessMessage` | `string` | Mensagem de agradecimento renderizada pelo Mautic. |
| `ErrorMessage` | `string` | Mensagem geral de erro da submissão, quando houver. |
| `ValidationErrors` | `map[string]string` | Erros de validação indexados pelo alias do campo. |
| `Results` | `map[string]FlexValue` | Valores submetidos ecoados pelo Mautic. |

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
tr, err := mautic.NewTracker(mautic.WithTrackerBaseURL("https://mautic.example.com"))
if err != nil {
	return err
}
sess := mautic.NewTrackingSession()
res, _, err := tr.SubmitForm(ctx, sess, mautic.PublicFormSubmission{
	FormID: 8,
	Fields: map[string]string{"email": "ana@example.com", "nome": "Ana"},
})
if err != nil {
	return err
}
fmt.Println(res.Success)
```

### Tracker.TrackEmailOpen

Aciona o pixel de abertura de e-mail GET /email/{idHash}.gif para registrar leitura de mensagem.

**Quando usar:** Registre aberturas de e-mail pelo backend quando o seu aplicativo intermediar o carregamento do pixel.

**Rota da API:** `GET /email/{idHash}.gif`

```go
func (t *Tracker) TrackEmailOpen(ctx context.Context, idHash string, visitor VisitorContext) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `idHash` | `string` | Sim | Hash de rastreamento presente no link do pixel do e-mail. |
| `visitor.IP` | `string` | Não | Endereço IPv4 ou IPv6 validado do visitante enviado em X-Forwarded-For. |
| `visitor.UserAgent` | `string` | Não | User-Agent do navegador do visitante. |
| `visitor.Origin` | `string` | Não | Cabeçalho Origin específico desta requisição (sobrescreve o padrão do Tracker). |
| `visitor.Referer` | `string` | Não | URL HTTP/HTTPS de referência opcional. |
| `visitor.RespectDoNotTrack` | `bool` | Não | Envia DNT: 1 quando true (respeitado no Mautic 7+). |
| `visitor.GlobalPrivacyControl` | `bool` | Não | Envia Sec-GPC: 1 quando true (respeitado no Mautic 7+). |

**Retorno:** `(*Response, error)`. Retorna o *Response HTTP confirmando o registro do pixel.

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
tr, err := mautic.NewTracker(mautic.WithTrackerBaseURL("https://mautic.example.com"))
if err != nil {
	return err
}
if _, err := tr.TrackEmailOpen(ctx, "hash_exemplo_001", mautic.VisitorContext{UserAgent: "Mozilla/5.0"}); err != nil {
	return err
}
```

### Tracker.TrackPageView

Registra uma visualização de página ou evento do visitante via POST /mtc/event atualizando os cookies da sessão.

**Quando usar:** Envie page views server-side com metadados do visitante sem depender de scripts de terceiros no navegador.

**Rota da API:** `POST /mtc/event`

```go
func (t *Tracker) TrackPageView(ctx context.Context, session *TrackingSession, event PageViewEvent) (*TrackEventResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `session.ContactID` | `int` | Não | ID numérico do contato identificado pelo Mautic (mtc_id). |
| `session.DeviceID` | `Secret` | Não | Identificador do dispositivo (mautic_device_id) protegido em Secret. |
| `session.RefererID` | `Secret` | Não | ID do último hit de página (mautic_referer_id) protegido em Secret. |
| `session.Blocked` | `bool` | Não | Indica se o Mautic sinalizou Blocked-Tracking para este visitante. |
| `session.ExtraCookies.Name` | `string` | Não | Nome do cookie HTTP (ex.: "mautic_device_id"). |
| `session.ExtraCookies.Value` | `Secret` | Não | Valor opaco do cookie encapsulado em Secret. |
| `event.PageURL` | `string` | Sim | URL HTTP/HTTPS completa da página visitada (obrigatório). |
| `event.PageTitle` | `string` | Não | Título da página exibido no navegador. |
| `event.PageLanguage` | `string` | Não | Idioma BCP 47 do visitante (ex.: "pt-BR"). |
| `event.PreferredLocale` | `string` | Não | Locale no formato Mautic (ex.: "pt_BR"). |
| `event.PageReferrer` | `string` | Não | Host ou URL de origem do acesso. |
| `event.Counter` | `*int` | Não | Contador sequencial de visualizações na sessão. |
| `event.TimezoneOffset` | `*int` | Não | Deslocamento UTC em minutos. |
| `event.Timezone` | `string` | Não | Nome IANA do fuso horário (ex.: "America/Sao_Paulo"). |
| `event.Resolution` | `string` | Não | Resolução de tela (ex.: "1920x1080"). |
| `event.Platform` | `string` | Não | Sistema operacional do visitante (ex.: "Linux"). |
| `event.DoNotTrack` | `*bool` | Não | Valor explícito do parâmetro do_not_track. |
| `event.Tags` | `[]string` | Não | Etiquetas a adicionar ou remover do contato (prefixo "-" remove). |
| `event.Clickthrough` | `string` | Não | Token clickthrough (ct) vindo de link de campanha. |
| `event.Fields` | `map[string]string` | Não | Campos de contato marcados como publicamente atualizáveis. |
| `event.UseEncodedData` | `bool` | Não | Quando true, envia o payload codificado no parâmetro legado "d" em TrackPixel. |
| `event.Visitor.IP` | `string` | Não | Endereço IPv4 ou IPv6 validado do visitante enviado em X-Forwarded-For. |
| `event.Visitor.UserAgent` | `string` | Não | User-Agent do navegador do visitante. |
| `event.Visitor.Origin` | `string` | Não | Cabeçalho Origin específico desta requisição (sobrescreve o padrão do Tracker). |
| `event.Visitor.Referer` | `string` | Não | URL HTTP/HTTPS de referência opcional. |
| `event.Visitor.RespectDoNotTrack` | `bool` | Não | Envia DNT: 1 quando true (respeitado no Mautic 7+). |
| `event.Visitor.GlobalPrivacyControl` | `bool` | Não | Envia Sec-GPC: 1 quando true (respeitado no Mautic 7+). |

**Retorno:** `(*TrackEventResult, *Response, error)`. TrackEventResult com status de rastreamento, ContactID e eventos retornados.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Success` | `bool` | Indica se o Mautic retornou success=1. |
| `Tracked` | `bool` | Indica se o visitante recebeu ID de contato ou dispositivo ativo. |
| `ContactID` | `int` | ID numérico do contato rastreado (0 quando não identificado). |
| `SessionID` | `Secret` | Identificador "sid" devolvido pelo Mautic protegido em Secret. |
| `DeviceID` | `Secret` | Identificador "device_id" protegido em Secret. |
| `Events` | `json.RawMessage` | Payload JSON bruto de eventos retornados pelo Mautic. |

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
tr, err := mautic.NewTracker(mautic.WithTrackerBaseURL("https://mautic.example.com"))
if err != nil {
	return err
}
sess := mautic.NewTrackingSession()
res, _, err := tr.TrackPageView(ctx, sess, mautic.PageViewEvent{
	PageURL:   "https://app.example.com/planos",
	PageTitle: "Planos",
})
if err != nil {
	return err
}
fmt.Println(res.Tracked, res.ContactID)
```

### Tracker.TrackPixel

Registra uma visualização de página pelo pixel legado GET /mtracking.gif (com suporte opcional ao parâmetro codificado "d").

**Quando usar:** Use quando precisar de compatibilidade com o fluxo de pixel GIF do Mautic.

**Rota da API:** `GET /mtracking.gif`

```go
func (t *Tracker) TrackPixel(ctx context.Context, session *TrackingSession, event PageViewEvent) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `session.ContactID` | `int` | Não | ID numérico do contato identificado pelo Mautic (mtc_id). |
| `session.DeviceID` | `Secret` | Não | Identificador do dispositivo (mautic_device_id) protegido em Secret. |
| `session.RefererID` | `Secret` | Não | ID do último hit de página (mautic_referer_id) protegido em Secret. |
| `session.Blocked` | `bool` | Não | Indica se o Mautic sinalizou Blocked-Tracking para este visitante. |
| `session.ExtraCookies.Name` | `string` | Não | Nome do cookie HTTP (ex.: "mautic_device_id"). |
| `session.ExtraCookies.Value` | `Secret` | Não | Valor opaco do cookie encapsulado em Secret. |
| `event.PageURL` | `string` | Sim | URL HTTP/HTTPS completa da página visitada (obrigatório). |
| `event.PageTitle` | `string` | Não | Título da página exibido no navegador. |
| `event.PageLanguage` | `string` | Não | Idioma BCP 47 do visitante (ex.: "pt-BR"). |
| `event.PreferredLocale` | `string` | Não | Locale no formato Mautic (ex.: "pt_BR"). |
| `event.PageReferrer` | `string` | Não | Host ou URL de origem do acesso. |
| `event.Counter` | `*int` | Não | Contador sequencial de visualizações na sessão. |
| `event.TimezoneOffset` | `*int` | Não | Deslocamento UTC em minutos. |
| `event.Timezone` | `string` | Não | Nome IANA do fuso horário (ex.: "America/Sao_Paulo"). |
| `event.Resolution` | `string` | Não | Resolução de tela (ex.: "1920x1080"). |
| `event.Platform` | `string` | Não | Sistema operacional do visitante (ex.: "Linux"). |
| `event.DoNotTrack` | `*bool` | Não | Valor explícito do parâmetro do_not_track. |
| `event.Tags` | `[]string` | Não | Etiquetas a adicionar ou remover do contato (prefixo "-" remove). |
| `event.Clickthrough` | `string` | Não | Token clickthrough (ct) vindo de link de campanha. |
| `event.Fields` | `map[string]string` | Não | Campos de contato marcados como publicamente atualizáveis. |
| `event.UseEncodedData` | `bool` | Não | Quando true, envia o payload codificado no parâmetro legado "d" em TrackPixel. |
| `event.Visitor.IP` | `string` | Não | Endereço IPv4 ou IPv6 validado do visitante enviado em X-Forwarded-For. |
| `event.Visitor.UserAgent` | `string` | Não | User-Agent do navegador do visitante. |
| `event.Visitor.Origin` | `string` | Não | Cabeçalho Origin específico desta requisição (sobrescreve o padrão do Tracker). |
| `event.Visitor.Referer` | `string` | Não | URL HTTP/HTTPS de referência opcional. |
| `event.Visitor.RespectDoNotTrack` | `bool` | Não | Envia DNT: 1 quando true (respeitado no Mautic 7+). |
| `event.Visitor.GlobalPrivacyControl` | `bool` | Não | Envia Sec-GPC: 1 quando true (respeitado no Mautic 7+). |

**Retorno:** `(*Response, error)`. Retorna o *Response HTTP confirmando o carregamento do pixel.

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
tr, err := mautic.NewTracker(mautic.WithTrackerBaseURL("https://mautic.example.com"))
if err != nil {
	return err
}
sess := mautic.NewTrackingSession()
if _, err := tr.TrackPixel(ctx, sess, mautic.PageViewEvent{PageURL: "https://app.example.com/blog"}); err != nil {
	return err
}
```

