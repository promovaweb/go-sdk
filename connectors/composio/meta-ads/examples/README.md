# Exemplos de uso do Meta Ads SDK para Go

Todos os exemplos leem `COMPOSIO_API_KEY` (e opcionalmente `COMPOSIO_METAADS_CONNECTED_ACCOUNT_ID`) do ambiente. Exemplos que alteram dados ou criam recursos exigem `COMPOSIO_CONFIRM_WRITE=yes`.

| Exemplo | Tipo | Descrição | Comando |
| --- | --- | --- | --- |
| [relatorio-cpa-roas](relatorio-cpa-roas/main.go) | Leitura | Puxa métricas dos últimos 7 dias com a atribuição configurada na conta. | `METAADS_ACCOUNT_ID=act_123 go run ./examples/relatorio-cpa-roas` |
| [guardiao-verba](guardiao-verba/main.go) | Escrita | Pausa um anúncio específico com `PauseObject`. | `COMPOSIO_CONFIRM_WRITE=yes METAADS_AD_ID=456 go run ./examples/guardiao-verba` |
| [campanha-pausada](campanha-pausada/main.go) | Escrita | Cria campanha e conjunto em `PAUSED` e exibe a prévia de ativação (`DryRun: true`). | `COMPOSIO_CONFIRM_WRITE=yes METAADS_ACCOUNT_ID=act_123 go run ./examples/campanha-pausada` |
| [simulador-publico](simulador-publico/main.go) | Leitura | Estima alcance de uma segmentação no Brasil sem criar anúncios. | `METAADS_ACCOUNT_ID=act_123 go run ./examples/simulador-publico` |
| [coletor-leads](coletor-leads/main.go) | Leitura | Baixa contatos paginados de um formulário de leads com proteção de PII no log. | `METAADS_LEAD_FORM_ID=789 go run ./examples/coletor-leads` |
