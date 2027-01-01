# Limites do Google Drive

- **Upload simples vs resumível:** `UploadFile` (`GOOGLEDRIVE_UPLOAD_FILE`) aceita arquivos de até **5 MB**. Para arquivos maiores ou atualização de conteúdo, use `UploadStream` com `Resumable: true` (`GOOGLEDRIVE_RESUMABLE_UPLOAD`).
- **Exportação de Google Workspace:** arquivos nativos (Docs, Sheets, Slides) não são baixados em bytes brutos; informe `ExportMIMEType` em `Download`/`DownloadTo` (que usa `GOOGLEDRIVE_EXPORT_GOOGLE_WORKSPACE_FILE`). A ferramenta legada `ParseFile` tem limite de **10 MB**.
- **Cotas de API:** `GetPresentationPageThumbnail` consome cota cara da API do Google Slides; evite chamadas em lote sem controle.
- **Refresh tokens:** contas Google possuem limite aproximado de **50 refresh tokens** ativos por par conta/aplicativo; em aplicativos em modo Testing no Google Cloud Console, autorizações expiram em cerca de **7 dias**.
- **Dados sensíveis nas respostas:** respostas de arquivos, permissões, comentários e formulários (`ListFormResponses`) podem conter e-mails e dados pessoais. Evite gravar `ToolResult.Data` ou `Raw` em logs de produção.
