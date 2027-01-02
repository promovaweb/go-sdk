# Documentação do herdr-core SDK para Go

- [Primeiros passos](getting-started.md): instalação, conexão local, SSH e comportamento no Windows.
- [Terminais e operações](terminals.md): guia prático dos métodos de servidor, templates e terminais (`hello`, `rpc.discover`, `server.*`, `templates.list` e `terminal.*`).
- [Eventos ao vivo](events.md): `events.subscribe`, filtros, ordenação, leitor lento, timeout de inatividade e reconexão.
- [Tela ao vivo (attach)](attach.md): `terminal.attach`, enquadramento binário, controle de fluxo e detach.
- [Arquivos e envio para terminais](files.md): `file.read`, `file.write`, `file.edit`, `terminal.put` e envio em partes via `OpenUpload` / `PutReader`.
- [Documentos versionados](documents.md): `doc.get` e `doc.set` com controle otimista de versão e `*DocConflictError`.
- [Máquinas remotas e execução direta](machines.md): `machine.exec` sem terminal e gerenciamento de máquinas (`machine.add`, `list`, `connect`, `rename`, `rm`).
- [Configuração e conexão](configuration.md): opções do `Client`, variáveis de ambiente e ordem de descoberta do socket.
- [Erros e resultado desconhecido](errors.md): sentinelas `data.kind`, `*CoreError`, `*ProtocolVersionError`, `*DocConflictError` e `*UnknownOutcomeError`.
- [Testes com herdrcoretest](testing.md): servidor falso em memória, isolamento de ambiente e teste de contrato OpenRPC.
- [Segurança](security.md): limites de confiança do socket, SSH seguro, operações reais na máquina alvo e proteção de dados sensíveis.
- [Arquitetura](architecture.md): organização de pacotes, transporte local e contrato OpenRPC.
- [Referência de métodos](methods.md): todos os métodos, parâmetros, constantes e erros.
- [Servidor MCP](../mcp/README.md): servidor MCP em Go (`mcp/`), segurança, exemplos STDIO/HTTP e [referência de ferramentas](../mcp/docs/tools.md).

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
