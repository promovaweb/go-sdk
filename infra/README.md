# Família `infra/` — Infraestrutura e Drivers Plugáveis

Serviços de infraestrutura do **Promovaweb Go SDK** com núcleos em biblioteca padrão pura e drivers opcionais isolados em submódulos dedicados.

## Módulos disponíveis

- **[`infra/db`](db/README.md)** — Migrador SQL (`Migrator`), `WithTx`, `HealthCheck` e `TenantScope` *fail-closed*. Drivers: [`cloudflare` (D1)](db/driver/cloudflare/README.md) · [`supabase` (Postgres + PostgREST API)](db/driver/supabase/README.md).
- **[`infra/cache`](cache/README.md)** — `Store`, `MemoryStore` com TTL/LRU, `NamespacedStore` e `Remember[T]`. Driver: [`cloudflare` (Workers KV)](cache/store/cloudflare/README.md).
- **[`infra/csv`](csv/README.md)** — Importação e exportação CSV em streaming (`Import[T]`, `Export[T]`) com detecção automática de delimitador, BOM UTF-8 e proteção contra CSV Formula Injection. *(stdlib pura)*
- **[`infra/queue`](queue/README.md)** — Fila `Queue`, `MemoryQueue` com agendamento/DLQ e `WorkerPool`. Drivers: [`sql`](queue/store/sql/README.md) · [`redis`](queue/store/redis/README.md) · [`rabbitmq`](queue/store/rabbitmq/README.md) · [`cloudflare`](queue/store/cloudflare/README.md) · [`supabase`](queue/store/supabase/README.md).
- **[`infra/jobs`](jobs/README.md)** — `Dispatcher`, `Chain` e `Batch` (`Then`/`Catch`/`Finally`) sobre `infra/queue`.
- **[`infra/mail`](mail/README.md)** — E-mails transacionais com `Message`, `BuildMIME`, `TemplateRenderer`, `MemoryMailer` e `SMTPMailer`. Drivers: [`resend`](mail/driver/resend/README.md) · [`mailersend`](mail/driver/mailersend/README.md) · [`ses` (AWS SES v2)](mail/driver/ses/README.md).
- **[`infra/media`](media/README.md)** — Validação por magic bytes, edição nativa de imagens em Go (`Resize`, `Fit`, `Thumbnail`, `Crop`, `Overlay`) e wrappers de vídeo/áudio/imagem (`ffmpeg`, `ffprobe`, `magick`) com `CheckDependencies()` e documentação de instalação no servidor. *(stdlib pura)*
- **[`infra/notify`](notify/README.md)** — Central de notificações multi-canal com `NotificationStore` SQL (`Migrations() fs.FS`), sino in-app (`ReadAt`/`UnreadCount`) e entregas por canal. Drivers: [`mail`](notify/driver/mail/README.md) · [`orkesio`](notify/driver/orkesio/README.md) · [`discord`](notify/driver/discord/README.md) · [`googlechat`](notify/driver/googlechat/README.md).
- **[`infra/pdf`](pdf/README.md)** — Motor programático de PDF (`Cover`, `Header`, `Footer`, `Section`, `Columns`, `Table`, `Image`, `Callout`, `PageBreak`) + layouts HTML/CSS customizáveis. Renderers: [`browserless`](pdf/renderer/browserless/README.md) · [`chromium` (Chrome/Playwright/Puppeteer)](pdf/renderer/chromium/README.md) · [`cloudflare`](pdf/renderer/cloudflare/README.md).
- **[`infra/reports`](reports/README.md)** — Composição de relatórios HTML (`Composer`, `DefaultFuncMap`, `@page` CSS, `PDFOptions`, `ScreenshotOptions`, `Service`, `MemoryRenderer`). Driver: [`cloudflare` (Browser Rendering PDF/PNG)](reports/renderer/cloudflare/README.md).
- **[`infra/scheduler`](scheduler/README.md)** — Agendador cron com parser de 5 campos, fuso horário, locks distribuídos, histórico de execuções em banco (`SQLExecutionStore` + `Migrations() fs.FS`), `GetTaskStats`, `Pause`/`TriggerNow`, retries e alertas `OnFailure`/`OnRecovery`.
- **[`infra/storage`](storage/README.md)** — Armazenamento multi-tenant (`Store`, `MemoryStore`, `TenantStore`) com validação de chave e `MaxBytes`. Drivers: [`local`](storage/driver/local/README.md) · [`cloudflare` (R2)](storage/driver/cloudflare/README.md) · [`supabase` (Storage)](storage/driver/supabase/README.md).
- **[`infra/tempdir`](tempdir/README.md)** — Gestão automática de diretórios temporários em disco com limpeza em 4 camadas (`Close`/`WithScope`, contexto, `runtime.AddCleanup` no GC e `Sweep`/Reaper pós-crash) e limite de espaço. *(stdlib pura)*
- **[`infra/tools`](tools/README.md)** — Camada unificada e segura para ferramentas CLI de servidor Linux (`Whisper`, `LibreOffice`, `Pandoc`, `Ghostscript`, `Poppler`, `WebP`/`AVIF`) com `Registry`, `CheckAll` e `FakeRunner`. *(stdlib pura)*
- **[`infra/workflow`](workflow/README.md)** — Workflows sequenciais e paralelos com compensação Saga (`Compensate`) e `StateStore`. Driver: [`cloudflare`](workflow/store/cloudflare/README.md).

<!-- apoio:inicio -->
<!-- markdownlint-capture -->
<!-- markdownlint-disable MD013 MD033 -->

## Apoio

Este projeto é aberto e gratuito. Obrigado às empresas que apoiam o trabalho da Promovaweb e ajudam a manter este repositório.

<table>
  <tr>
    <td width="50%" align="center" valign="top">
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=go-sdk" rel="sponsored noopener"><img src="https://media.promovaweb.com/apoiadores/staycloud.png" alt="StayCloud: feche o notebook, seus agentes continuam no servidor. VPS em São Paulo, com acesso root e NVMe."></a><br><br>
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=go-sdk" rel="sponsored noopener"><strong>StayCloud</strong></a><br>
      VPS no Brasil para aplicações e agentes de código.<br>
      <sub>Link de afiliado: a Promovaweb recebe comissão pelas contratações.</sub>
    </td>
    <td width="50%" align="center" valign="top">
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=go-sdk"><img src="https://media.promovaweb.com/apoiadores/orkesio.png" alt="Orkesio: uma chamada de API, mensagem entregue no WhatsApp. API de WhatsApp com suporte humano."></a><br><br>
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=go-sdk"><strong>Orkesio</strong></a><br>
      API para integrar o seu sistema ao WhatsApp.
    </td>
  </tr>
</table>

<!-- markdownlint-restore -->
<!-- apoio:fim -->

## Licença

Distribuído sob a licença [MIT](../LICENSE). Copyright (c) 2027 Promovaweb.

