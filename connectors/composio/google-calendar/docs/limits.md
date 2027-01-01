# Limites e permissões do Google Agenda

## Permissões (OAuth)

- **Leitura e escrita padrão:** `https://www.googleapis.com/auth/calendar` e `https://www.googleapis.com/auth/calendar.events`.
- **Somente leitura:** `https://www.googleapis.com/auth/calendar.events.readonly`.
- **Recursos de Google Workspace:** `ListBuildings` e `ListCalendarResources` dependem da Admin SDK Directory API e de uma conta Google Workspace com permissão adequada.

## Limites conhecidos

- **Lotes (`BatchEvents`):** até **1.000 operações** por chamada HTTP em lote. Lotes vazios são recusados antes do envio.
- **Todos os calendários (`ListEventsAllCalendars`):** até **50 calendários** por consulta e janela temporal limitada (máximo de 400 dias conforme a documentação da ferramenta).
- **Canais `watch` (`WatchEvents`, `WatchACLs`, `WatchCalendarList`, `WatchSettings`):** canais de notificação expiram e precisam ser renovados; guarde o `id` e o `resourceId` para encerrar com `StopChannel`.
- **Tokens OAuth:** contas Google têm limite aproximado de ~50 refresh tokens por cliente OAuth, e apps em modo Testing expiram autorizações em ~7 dias.
- **Dados pessoais nas respostas:** as respostas contêm e-mails, nomes, status RSVP, títulos, descrições, links de reunião e regras de ACL. Evite gravar `res.Raw` inteiro em logs públicos.
