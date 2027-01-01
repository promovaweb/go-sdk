# Atalhos de alto nível

Além dos 48 métodos tipados correspondentes às ferramentas do toolkit, o pacote oferece cinco atalhos para as operações mais comuns sem exigir JSON cru. Toda resposta tolera variações de estrutura da Composio e preserva o JSON original no campo `Raw`.

## 1. `CreateFromMarkdown`

Cria um Google Doc formatado a partir de Markdown (`GOOGLEDOCS_CREATE_DOCUMENT_MARKDOWN`).

```go
res, _, err := cli.CreateFromMarkdown(ctx, docs.CreateFromMarkdownInput{
	Title:    "Pauta da Semana",
	Markdown: "# Pauta\n\n- Revisar metas\n- Fechar cronograma",
})
```

- Retorna `DocumentID`, `Title`, `URL`, `LogID` e `Raw`.
- Se a ferramenta responder sucesso sem `DocumentID`, retorna `ErrCreateResultUncertain` junto com `LogID` e `Raw`.

## 2. `FillTemplate`

Copia um documento modelo (`TemplateID`) ou edita um documento existente (`DocumentID`) substituindo marcadores como `{{cliente}}`, `{{valor}}` e `{{prazo}}`.

```go
res, _, err := cli.FillTemplate(ctx, docs.FillTemplateInput{
	TemplateID: "id-do-modelo",
	Title:      "Proposta Acme",
	Values: map[string]string{
		"cliente": "Acme Ltda",
		"valor":   "R$ 15.000,00",
		"prazo":   "30 dias",
	},
})
if errors.Is(err, docs.ErrPlaceholdersUnmatched) {
	// res.DocumentID e res.Unmatched continuam preenchidos para inspeção.
	log.Printf("marcadores sem correspondência: %v", res.Unmatched)
}
```

- Chaves sem `{{...}}` são envolvidas automaticamente (defina `RawKeys: true` para busca literal).
- Antes de criar qualquer cópia, valores que contenham **outro** marcador da própria lista são recusados com `ErrConflictingPlaceholderValue` (sem expor o valor no erro), evitando que a chamada seguinte sobrescreva uma troca anterior. Valores que contenham apenas o próprio marcador (como trocar `"Ana"` por `"Ana Souza"` com `RawKeys: true`) são permitidos.
- As substituições executam em ordem determinística (ordem ASCII das chaves) e os valores são enviados exatamente como recebidos, sem `TrimSpace`.
- Se a cópia for criada e alguma troca falhar no meio, o método devolve o resultado parcial com `DocumentID`, `Replaced`, `Unmatched`, `Unverified`, `Remaining` (marcadores pendentes, incluindo o que falhou), `LogID` e `Raw` junto com o erro, para retomar sem criar outra cópia.
- Marcadores cuja resposta informe zero ocorrências (incluindo `replies[].replaceAllText` sem `occurrencesChanged`, formato usado pelo Google Docs para zero) entram em `res.Unmatched` e geram erro compatível com `ErrPlaceholdersUnmatched`.
- Marcadores cuja resposta não traga nenhuma informação de quantidade (nem `occurrencesChanged` nem `replies[].replaceAllText`) não interrompem as trocas restantes: entram em `res.Unverified` e geram erro compatível com `ErrReplacementsUnverified`. Quando os dois casos ocorrem juntos, o erro retornado casa com ambas as sentinelas via `errors.Is`, sem incluir os valores preenchidos na mensagem.

## 3. `AppendText`

Acrescenta texto ao final do documento (ou de uma aba/segmento específico) usando `GOOGLEDOCS_INSERT_TEXT_ACTION` com `append_to_end=true`.

`AppendText` **não acrescenta quebra de linha sozinho** nem remove espaços do texto: `in.Text` é enviado exatamente como recebido. Inclua `\n` explicitamente quando quiser iniciar um novo parágrafo.

```go
res, _, err := cli.AppendText(ctx, docs.AppendTextInput{
	DocumentID: "id-do-documento",
	Text:       "\nObservação final adicionada pelo sistema.\n",
})
```

## 4. `ReadText`

Extrai o texto simples do documento via `GOOGLEDOCS_GET_DOCUMENT_PLAINTEXT`.

```go
res, _, err := cli.ReadText(ctx, docs.ReadTextInput{
	DocumentID: "id-do-documento",
})
```

- Um documento realmente em branco (`{"text": ""}`) é aceito normalmente.
- Se a resposta não trouxer nenhum campo de texto reconhecível, retorna `ErrDocumentTextMissing`.

## 5. `ExportPDF` e `ExportPDFTo`

Exporta o documento em PDF via `GOOGLEDOCS_EXPORT_DOCUMENT_AS_PDF`.

- **`ExportPDF`** apenas chama a ferramenta na Composio e **nunca** faz download secundário de URL por conta própria. Quando o PDF vem inline em base64 (inclusive com prefixo `data:application/pdf;base64,`), os bytes ficam em `res.Data`; quando vem como referência, o link assinado fica em `res.DownloadURL` (omitido de `res.String()`) ou `res.FilePath`.
- **`ExportPDFTo`** grava os bytes diretamente em um `io.Writer`, baixando de `res.DownloadURL` quando necessário com as mesmas garantias de segurança de download assinado: apenas `https` (com `http` liberado só para loopback de teste), sem credenciais da Composio, recusa redirecionamentos, timeout de inatividade cobrindo conexão, cabeçalhos e leituras (pausado durante a gravação local), limite padrão de **10 MiB** (`MaxPDFExportBytes`, configurável via `MaxBytes`, retornando `ErrPDFTooLarge`), verificação de `Content-Length` (`ErrIncompleteDownload`) e `io.ErrShortWrite`.

```go
f, err := os.Create("contrato.pdf")
if err != nil {
	return err
}
defer f.Close()

res, _, err := cli.ExportPDFTo(ctx, docs.ExportPDFInput{
	DocumentID: "id-do-documento",
	Filename:   "contrato.pdf",
}, f)
```
