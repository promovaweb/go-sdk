# Família `core/` — Fundação e Utilitários Puros

Módulos de fundação leve e utilitários puros do **Promovaweb Go SDK**, com isolamento estrito de `go.mod` e foco em segurança, identidade, multi-tenancy, configuração e autorização.

## Módulos disponíveis

- **[`core/identity`](identity/README.md)** — Modelo imutável de ator (`Actor`), papéis, escopos e propagação segura em `context.Context`. *(stdlib pura)*
- **[`core/tenant`](tenant/README.md)** — Isolamento multi-tenant *fail-closed* com validação estrita de ID e middleware `net/http`. *(stdlib pura)*
- **[`core/vault`](vault/README.md)** — Cofre cifrado AES-256-GCM multiconta, rotação de chave mestra, mascaramento em logs e `settings.toml`.
- **[`core/authz`](authz/README.md)** — Autorização avançada com `Scope` polimórfico (global/account/resource), `Allow` + `Deny` explícito, herança de papéis, `PermissionCatalog`, `Decide` explicável, auditoria, `EffectivePermissions` e pontes para `accounts`/`billing`/`mcp`.
- **[`core/config`](config/README.md)** — Configuração em camadas (defaults → `.env` → variáveis de ambiente → banco por tenant) com redação de `Secret`.
- **[`core/spec`](spec/README.md)** — Parser, validador e renderizador de especificações Markdown + frontmatter YAML com cálculo de progresso de checklists. *(stdlib pura)*
- **[`core/doctor`](doctor/README.md)** — Motor de diagnóstico de ambiente com checks embutidos (`EnvCheck`, `BinaryCheck`, `DirWritableCheck`, `HTTPCheck`) e saída JSON/Texto. *(stdlib pura)*
- **[`core/brand`](brand/README.md)** — Tokens de marca, cálculo de contraste WCAG AA/AAA e exportação determinística para CSS `:root` e JSON. *(stdlib pura)*
- **[`core/scaffold`](scaffold/README.md)** — Motor de geração de arquivos/projetos sobre `fs.FS` + `text/template` com `DryRun`, helpers de casing e gravação atômica. *(stdlib pura)*
- **[`core/collections`](collections/README.md)** — Estruturas de dados genéricas (`Queue[T]`, `Stack[T]`, `List[T]`, `Deque[T]`, `PriorityQueue[T]`, `RingBuffer[T]`, `Set[T]`) com variantes thread-safe e zero dependências. *(stdlib pura)*
- **[`core/slug`](slug/README.md)** — Framework de slugs PT-BR/Unicode, códigos curtos aleatórios (`ShortID`), palavras reservadas, unicidade plugável (`SQLChecker` anti-SQLi) e histórico para redirects HTTP 301. *(stdlib pura)*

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

