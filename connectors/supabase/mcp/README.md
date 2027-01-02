# Supabase MCP (`github.com/promovaweb/go-sdk/connectors/supabase/mcp`)

Servidor MCP isolado do conector Supabase, construído sobre `github.com/promovaweb/go-sdk/runtime/mcp` para consultar organizações, projetos, migrações, backups, SQL somente leitura, Edge Functions, branches, buckets e advisors do Supabase diretamente no seu assistente de IA.

## Segurança por padrão (fail-closed)

- **Somente leitura por padrão**: ferramentas de escrita, SQL mutável e ações administrativas ficam desligadas por padrão e só são registradas quando `supabasemcp.WithEnableWriteTools(true)` é informado explicitamente.
- **Proteção de segredos**: credenciais de conta (`SUPABASE_ACCESS_TOKEN`) nunca são expostas em respostas ou mensagens de erro HTTP.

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

## Instalação

```bash
go get github.com/promovaweb/go-sdk/connectors/supabase/mcp
```

## Uso básico

```go
package main

import (
	"context"
	"log"

	supabase "github.com/promovaweb/go-sdk/connectors/supabase"
	supabasemcp "github.com/promovaweb/go-sdk/connectors/supabase/mcp"
)

func main() {
	client, err := supabase.NewManagementClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	// Perfil padrão somente leitura (fail-closed).
	// Para habilitar escrita, passe supabasemcp.WithEnableWriteTools(true).
	srv, err := supabasemcp.NewServer(client)
	if err != nil {
		log.Fatal(err)
	}

	if err := srv.RunStdio(context.Background()); err != nil {
		log.Fatal(err)
	}
}
```

## Ferramentas disponíveis

### Leitura (sempre habilitadas)

| Ferramenta | Descrição |
| --- | --- |
| `supabase_list_organizations` | Lista organizações acessíveis pela conta |
| `supabase_get_organization` | Obtém detalhes de uma organização por slug |
| `supabase_list_projects` | Lista projetos da conta |
| `supabase_get_project` | Obtém detalhes de um projeto por ref |
| `supabase_get_services_health` | Verifica a saúde dos serviços de um projeto |
| `supabase_list_migrations` | Lista histórico de migrações aplicadas |
| `supabase_list_backups` | Lista backups e status de PITR do banco |
| `supabase_query_readonly` | Executa consulta SQL somente leitura |
| `supabase_list_functions` | Lista Edge Functions do projeto |
| `supabase_get_function` | Obtém metadados de uma Edge Function por slug |
| `supabase_list_branches` | Lista preview branches do projeto |
| `supabase_list_storage_buckets` | Lista buckets de Storage do projeto |
| `supabase_get_security_advisors` | Obtém recomendações de segurança do projeto |
| `supabase_get_performance_advisors` | Obtém recomendações de performance do projeto |

### Escrita (somente com `WithEnableWriteTools(true)`)

| Ferramenta | Descrição |
| --- | --- |
| `supabase_update_project` | Renomeia um projeto |
| `supabase_pause_project` | Pausa um projeto |
| `supabase_restore_project` | Restaura um projeto pausado |
| `supabase_restart_project` | Reinicia um projeto |
| `supabase_apply_migration` | Aplica uma migração SQL no banco do projeto |
| `supabase_run_query` | Executa consulta SQL com suporte a escrita/DDL |
| `supabase_create_branch` | Cria um preview branch no projeto |
| `supabase_delete_branch` | Remove um preview branch por ID ou ref |

## Licença

Distribuído sob a licença MIT. Veja [LICENSE](../../../LICENSE).

