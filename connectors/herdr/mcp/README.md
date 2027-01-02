# herdr MCP (`github.com/promovaweb/go-sdk/connectors/herdr/mcp`)

Servidor MCP isolado do conector `herdr-core`, construído sobre `github.com/promovaweb/go-sdk/runtime/mcp` para consultar status do core, terminais, snapshots de tela, templates, máquinas e documentos versionados diretamente no seu assistente de IA.

## Segurança por padrão (fail-closed)

- **Somente leitura por padrão**: ferramentas de escrita e execução ficam desligadas por padrão e só são registradas quando `herdrmcp.WithEnableWriteTools(true)` é informado explicitamente.
- **Proteção de segredos**: erros do `herdr-core` são traduzidos para códigos estruturados sem expor tokens, variáveis de ambiente ou mensagens internas sensíveis.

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
go get github.com/promovaweb/go-sdk/connectors/herdr/mcp
```

## Uso básico

```go
package main

import (
	"context"
	"log"

	herdr "github.com/promovaweb/go-sdk/connectors/herdr"
	herdrmcp "github.com/promovaweb/go-sdk/connectors/herdr/mcp"
)

func main() {
	client, err := herdr.NewClient()
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Perfil padrão somente leitura (fail-closed).
	// Para habilitar escrita, passe herdrmcp.WithEnableWriteTools(true).
	srv, err := herdrmcp.NewServer(client)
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
| `herdr_server_status` | Consulta identidade, versão, PID, uptime, holders e terminais |
| `herdr_hello` | Executa handshake e lista métodos e recursos suportados |
| `herdr_list_terminals` | Lista terminais com filtros opcionais de finalizados e labels |
| `herdr_get_terminal` | Obtém detalhes e estado atual de um terminal |
| `herdr_read_terminal` | Lê o snapshot da tela e histórico opcional de um terminal |
| `herdr_list_templates` | Lista templates de execução configurados no core |
| `herdr_list_machines` | Lista máquinas remotas registradas e seu estado de conexão |
| `herdr_get_document` | Lê um documento JSON versionado por nome |

### Escrita (somente com `WithEnableWriteTools(true)`)

| Ferramenta | Descrição |
| --- | --- |
| `herdr_run_terminal` | Inicia programa, comando ou template em um novo terminal |
| `herdr_send_terminal` | Envia texto seguido de Enter para um terminal ativo |
| `herdr_send_keys` | Envia teclas nomeadas (`enter`, `esc`, `ctrl+c`) ao terminal |
| `herdr_interrupt_terminal` | Interrompe o programa em execução no terminal |
| `herdr_kill_terminal` | Encerra um terminal ativo |
| `herdr_remove_terminal` | Remove o registro de um terminal finalizado |
| `herdr_label_terminal` | Define ou remove labels de um terminal |
| `herdr_set_document` | Grava um documento JSON versionado com controle de versão |

## Licença

Distribuído sob a licença MIT. Veja [LICENSE](../../../LICENSE).

