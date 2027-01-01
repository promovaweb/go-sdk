# Arquivos e pastas

Além dos 105 métodos diretos de ferramenta, o pacote oferece atalhos para os fluxos mais frequentes, devolvendo campos reconhecidos com tolerância e preservando o retorno bruto em `Raw`.

## Enviar arquivo em fluxo (`UploadStream`)

`UploadStream` solicita um slot em `Files.RequestUpload`, transmite o conteúdo via `Files.PutPresigned` (sem enviar chaves da Composio) e cria o arquivo no Google Drive com `UploadFile` ou `ResumableUpload`.

- **Troca automática acima de 5 MiB (`MaxSimpleUploadBytes`):** como `GOOGLEDRIVE_UPLOAD_FILE` aceita no máximo 5 MB, quando o tamanho conhecido do envio passa de 5 MiB o `UploadStream` escolhe sozinho `GOOGLEDRIVE_RESUMABLE_UPLOAD` antes mesmo de solicitar o upload (também pode ser forçado com `Resumable: true`).
- **Sem buffer integral na memória:** se você informar `MD5` e `ContentLength`, o `io.Reader` é transmitido direto; se faltar `MD5` ou `ContentLength`, o tamanho exato (e o hash, quando necessário) é obtido via `io.ReadSeeker` ou gravado em arquivo temporário removido ao final via `defer`, mesmo em erro.
- **Conferência de tamanho:** se `ContentLength` for informado e divergir da quantidade real de bytes lidos, o envio falha antes de chamar a API.
- **URL de envio obrigatória:** se a resposta de `RequestUpload` vier sem URL assinada, o método devolve erro em vez de pular o envio.

```go
f, err := os.Open("relatorio.pdf")
if err != nil {
	return err
}
defer f.Close()

up, err := client.UploadStream(ctx, drive.UploadStreamRequest{
	Name:     "relatorio.pdf",
	MIMEType: "application/pdf",
	Body:     f,
	FolderID: "id_da_pasta",
})
```

## Baixar arquivo em fluxo (`Download` e `DownloadTo`)

`Download` busca o link assinado ou conteúdo inline (`DownloadFile` para arquivos binários, ou `ExportWorkspaceFile` quando `ExportMIMEType` é informado):

- **Conteúdo preservado sem alterar espaços:** o texto ou conteúdo embutido é entregue exatamente como veio, sem remover espaços ou quebras de linha no início ou no fim. Uma chave de conteúdo presente com string vazia representa um arquivo válido de zero byte.
- **Base64 apenas quando indicado:** se a resposta sinalizar explicitamente codificação base64 (`encoding: "base64"` ou `is_base64: true`), o conteúdo é decodificado (com ou sem padding); sem essa indicação, os bytes originais são entregues como vieram.

`DownloadTo(ctx, req, w)` grava os bytes direto no `io.Writer`:

- aceita somente URLs `https` (`http` apenas para endereços locais de teste como `localhost` ou `127.0.0.1`), sem enviar chaves da Composio e sem seguir redirecionamentos;
- aplica timeout de inatividade (`IdleTimeout`, padrão 30s) cobrindo conexão, espera pelos cabeçalhos e leitura da rede — o tempo gasto pelo destino gravando em `w` não conta como inatividade;
- retorna `ErrIncompleteDownload` se o envio terminar com menos bytes que o `Content-Length`, e `io.ErrShortWrite` se `w.Write` gravar menos bytes sem erro;
- nunca inclui a URL assinada em mensagens de erro nem em `DownloadResult.String()`.

```go
out, err := os.Create("baixado.pdf")
if err != nil {
	return err
}
defer out.Close()

res, err := client.DownloadTo(ctx, drive.DownloadRequest{
	FileID: "id_do_arquivo",
}, out)
```

Para exportar um Google Docs, Sheets ou Slides, preencha `ExportMIMEType` (por exemplo, `"application/pdf"` ou `"text/csv"`).

## Buscar arquivos (`Search`) e criar pastas (`MakeFolder`)

```go
found, err := client.Search(ctx, drive.SearchRequest{
	Query:    "mimeType = 'application/pdf' and trashed = false",
	PageSize: 20,
})

folder, err := client.MakeFolder(ctx, drive.MakeFolderRequest{
	Name:     "Faturas 2027",
	ParentID: "id_pasta_pai",
})
```
