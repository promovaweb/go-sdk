# Exemplos executáveis

Todos os exemplos usam `drive.NewClientFromEnv()`. Antes de executar qualquer um deles, configure:

```bash
export COMPOSIO_API_KEY="sua-chave-composio"
export COMPOSIO_GOOGLEDRIVE_CONNECTED_ACCOUNT_ID="ca_sua_conta_drive"
```

Exemplos que criam pastas, enviam arquivos, movem itens ou revogam permissões exigem também `COMPOSIO_CONFIRM_WRITE=yes`.

## 1. Organizador automático de pasta (`organize-pdfs`)

Localiza PDFs soltos na raiz do Google Drive, cria uma pasta com o mês atual (`AAAA-MM`) e move os arquivos para ela.

```bash
export COMPOSIO_CONFIRM_WRITE=yes
go run ./examples/organize-pdfs
```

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

## 2. Auditoria de links públicos (`audit-public-links`)

Lista arquivos compartilhados com qualquer pessoa (`type=anyone`). Por padrão roda em modo somente leitura; com `COMPOSIO_CONFIRM_WRITE=yes`, revoga as permissões públicas encontradas.

```bash
go run ./examples/audit-public-links
# Para revogar de fato:
COMPOSIO_CONFIRM_WRITE=yes go run ./examples/audit-public-links
```

## 3. Backup de URL direto para o Drive (`backup-from-url`)

Baixa um arquivo remoto no servidor e salva direto numa pasta do Google Drive com `UploadFromURL`.

```bash
export COMPOSIO_CONFIRM_WRITE=yes
export DRIVE_SOURCE_URL="https://exemplo.com/relatorio.pdf"
export DRIVE_FILE_NAME="relatorio.pdf"
export DRIVE_FOLDER_ID="id_da_pasta_opcional"
go run ./examples/backup-from-url
```

## 4. Kit de pastas por cliente (`client-folder-kit`)

Cria a pasta raiz do cliente, três subpastas padrão (`01-Contratos`, `02-Entregas`, `03-Financeiro`) e concede acesso de edição ao e-mail informado.

```bash
export COMPOSIO_CONFIRM_WRITE=yes
export DRIVE_CLIENT_NAME="Acme"
export DRIVE_SHARE_EMAIL="equipe@exemplo.com"
go run ./examples/client-folder-kit
```

## 5. Monitor de novos documentos (`watch-new-docs`)

Obtém o cursor inicial de alterações (`GetChangesStartPageToken`) e lista mudanças posteriores (`ListChanges`), em modo somente leitura. Para disparo contínuo por webhook no Composio, use o gatilho `GOOGLEDRIVE_FILE_CREATED_TRIGGER`.

```bash
go run ./examples/watch-new-docs
# Na execução seguinte, passe o cursor retornado:
DRIVE_PAGE_TOKEN="12345" go run ./examples/watch-new-docs
```

