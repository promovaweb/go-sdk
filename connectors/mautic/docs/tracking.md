# Rastreamento no servidor (Mautic 5, 6 e 7)

O `mautic.Tracker` permite registrar visitas de página, identificar contatos por
campos públicos (*publicly updatable*), enviar formulários públicos, consultar
conteúdo dinâmico (DWC), rastrear aberturas de e-mail e inspecionar links
rastreáveis diretamente do seu servidor Go, **sem usar credenciais da API REST**.

## Por que um cliente separado (`Tracker`)

As rotas públicas do Mautic (`/mtc/event`, `/mtracking.gif`, `/mtc`,
`/email/{idHash}.gif`, `/r/{redirectId}`, `/form/submit`, `/dwc/{objectAlias}`)
não usam autenticação de API — na prática, o Mautic ignora o rastreamento
quando recebe uma sessão autenticada. Por isso:

- `mautic.NewTracker` aceita apenas `TrackerOption` (nunca `WithAuth`).
- `WithTrackerHeader` rejeita `Authorization`, `Proxy-Authorization` e `Cookie`.
- Nenhuma chamada do `Tracker` repete sozinha (nem `GET`, nem `POST`), para não
  registrar visitas ou submissões duplicadas.
- Redirecionamentos HTTP 3xx são sempre bloqueados (`ErrTrackingRedirectBlocked`),
  exceto em `ResolveRedirect` (`/r/{redirectId}`), que devolve o `Location` sem
  seguir o destino automaticamente.

## Consentimento e LGPD

Antes de chamar qualquer método do `Tracker`, a sua aplicação precisa garantir
uma **base legal válida** (como consentimento livre, informado e inequívoco ou
outra hipótese aplicável da LGPD / GDPR) e **respeitar imediatamente a recusa**
ou revogação do visitante:

1. **Caminho sem rastreamento**: quando o visitante recusar cookies/rastreamento
   ou enviar sinais de privacidade do navegador (`DNT: 1` ou `Sec-GPC: 1`), não
   chame o `Tracker` e limpe a sessão local com `session.Clear()`. Veja o
   exemplo completo em [examples/tracking/main.go](../examples/tracking/main.go).
2. **Repasse opcional de IP e `User-Agent`**: o `Tracker` nunca inventa nem
   repassa IP ou `User-Agent` do visitante automaticamente. Informe
   `VisitorContext.IP` e `VisitorContext.UserAgent` somente quando você tiver
   base legal para compartilhar esses dados com o Mautic.
3. **Proteção de dados em logs e erros**: os cookies de sessão usam `Secret`, o
   logger de debug registra apenas método, rota (sem query string), status e
   duração, e os erros devolvidos pelo `Tracker` (`*APIError` e erros de
   transporte) substituem por `[REDACTED]` — nas formas crua, escapada para
   URL e Base64 — o IP, os cookies de sessão e o valor de todo campo sobre a
   pessoa enviado em `Identify`, `TrackPageView.Fields`, `SubmitForm` (`Fields`
   e `MultiFields`) e `DynamicContent.Fields` (com pelo menos 3 caracteres).
   Título e URL da página continuam legíveis para diagnóstico, removendo apenas
   eventual dado pessoal contido neles.
4. **Sinais de privacidade no Mautic 7**: você também pode repassar
   `VisitorContext.RespectDoNotTrack` (`DNT: 1`) e
   `VisitorContext.GlobalPrivacyControl` (`Sec-GPC: 1`), que o Mautic 7 honra
   em `/mtc/event`, `/mtc` e `/r/{redirectId}`.

## Sessão do visitante (`TrackingSession`)

Um único `*mautic.Tracker` é seguro para uso concorrente entre goroutines porque
não mantém `http.CookieJar` compartilhado. Cada visitante mantém o próprio
`*mautic.TrackingSession`, que você importa e exporta entre requisições:

```go
tracker, err := mautic.NewTracker(
	mautic.WithTrackerBaseURL("https://mautic.suaempresa.com.br"),
)
if err != nil {
	return err
}

// Importa apenas cookies reconhecidos do Mautic (mautic_device_id, mtc_id,
// mautic_referer_id, mautic_session_id, Blocked-Tracking), ignorando cookies
// de autenticação da sua aplicação.
session := mautic.ImportTrackingSessionFromHTTP(r.Cookies())

res, _, err := tracker.TrackPageView(ctx, session, mautic.PageViewEvent{
	PageURL:   "https://app.suaempresa.com.br/planos",
	PageTitle: "Planos",
	Visitor: mautic.VisitorContext{
		IP:        visitorIP,
		UserAgent: r.UserAgent(),
	},
})
if err != nil {
	return err
}

// Grava os cookies atualizados de volta na resposta HTTP ou persista via
// session.ExportCookies() (com valores em mautic.Secret).
for _, cookie := range session.ExportHTTPCookies() {
	http.SetCookie(w, cookie)
}
_ = res
```

> Nota sobre `mtc_sid`: conforme verificado no código-fonte oficial do Mautic
> (`UPGRADE-5.0.md`, tags `5.2.12`, `6.0.10` e `7.3.0`), o cookie antigo
> `mtc_sid` foi removido no Mautic 5.0. O Mautic usa `mautic_device_id` e
> `mtc_id` (e devolve `sid` no JSON com o mesmo valor de `device_id`).

## Identificação por campos públicos e formulários

- **`Tracker.Identify`**: envia `POST /mtc/event` com campos marcados como
  **"Publicly updatable"** no Mautic (por exemplo, `email`, `firstname`,
  `lastname` e campos customizados). Campos não marcados como públicos são
  ignorados pelo Mautic.
- **`Tracker.SubmitForm`**: envia `POST /form/submit?ajax=1` no formato
  `mauticform[formId]` + `mauticform[<alias>]` e devolve `PublicFormResult` com
  `Success`, `ValidationErrors`, `ErrorMessage`, `Redirect` e `Results`.
- **`Tracker.TrackPixel` e `EncodeTrackingData`**: envia `GET /mtracking.gif`
  com query plana ou com o parâmetro legado `d` (`UseEncodedData: true`,
  codificado em PHP `serialize()` + Base64).
- **`Tracker.DynamicContent`**: consulta `GET /dwc/{objectAlias}`, devolvendo
  `Found: false` em `204 No Content`.
- **`Tracker.TrackEmailOpen`** e **`Tracker.ResolveRedirect`**: acionam
  `GET /email/{idHash}.gif` e `GET /r/{redirectId}` (sem seguir o `302`).

## Testes sem rede com `mautictest`

O pacote `mautictest` simula todas as rotas públicas de rastreamento e fornece
`srv.Tracker()`:

```go
srv := mautictest.NewServer()
defer srv.Close()

tracker, err := srv.Tracker()
```
