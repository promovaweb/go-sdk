# Atalhos do Notion

Além das 62 ferramentas diretas em `tools.go`, o pacote oferece cinco atalhos de alto nível para as tarefas mais frequentes, sem exigir JSON montado à mão. Todos preservam o conteúdo informado pela pessoa sem `TrimSpace`, devolvem o payload original em `Raw` (inclusive em erro) e retornam `ErrUnrecognizedResponse` quando a resposta não tem formato reconhecido.

## 1. `CreateMarkdownPage`

Cria uma página com conteúdo em Notion-flavored Markdown usando `NOTION_CREATE_NOTION_PAGE`. A documentação do toolkit Notion na Composio não define um limite numérico de tamanho para o campo `markdown` (apenas que ele é mutuamente exclusivo com `children`/`content`); o texto é enviado como informado, sem cortes.

```go
res, _, err := client.CreateMarkdownPage(ctx, notion.CreateMarkdownPageInput{
	ParentID: "59833787-2cf9-4fdf-8782-e53db20768a5",
	Title:    "Plano de release",
	Icon:     "🚀",
	Markdown: "# Plano\n\n- Validar testes\n- Publicar tag\n",
})
```

Se a resposta vier sem ID da página, o método retorna o resultado parcial (com `LogID` e `Raw`) e `ErrPageCreateUncertain`, sem repetir a escrita automaticamente.

## 2. `AppendContent`

Acrescenta texto simples ou uma lista de parágrafos a uma página ou bloco usando `NOTION_APPEND_TEXT_BLOCKS`.

- Textos maiores que `MaxBlockTextUnits` (`2000` unidades UTF-16, onde emojis contam como 2 unidades) são divididos automaticamente em blocos consecutivos **sem perder nem cortar nenhum caractere**. **Um parágrafo longo vira mais de um bloco no Notion.**
- Listas com mais de 100 blocos são enviadas em lotes de até 100 blocos por chamada.
- Quando `After` é usado em mais de um lote, o atalho encadeia o último ID de bloco devolvido pelo lote anterior para não inverter a ordem; se a resposta não trouxer esse identificador, interrompe imediatamente com `ErrAppendCursorMissing` e devolve o progresso parcial.
- Se um lote falhar no meio, o `AppendContentResult` devolve quantos blocos já entraram nesta chamada (`Chunks`), o índice absoluto do próximo bloco (`NextIndex`), `LastBlockID`, `LogIDs` e `Raw`. Para retomar sem duplicar, passe os mesmos `Text`, `Paragraphs` e `MaxChunkUnits` com `StartIndex: res.NextIndex` (e, se o envio original usou `After`, passe `After: res.LastBlockID`). `StartIndex` igual ao total retorna sucesso sem nenhuma chamada HTTP.

```go
in := notion.AppendContentInput{
	ParentID: pageID,
	Text:     textoLongoComMaisDe2000UnidadesUTF16,
	After:    afterBlockID,
}
res, _, err := client.AppendContent(ctx, in)
if err != nil && res.NextIndex > 0 {
	// Retoma apenas os blocos que faltam, preservando a ordem após LastBlockID.
	in.StartIndex = res.NextIndex
	if in.After != "" {
		in.After = res.LastBlockID
	}
	res, _, err = client.AppendContent(ctx, in)
}
```

## 3. `QueryDatabaseSimple`

Consulta uma base de dados com filtro simples de propriedade e ordenação opcional. Quando `Filter` é informado, chama `NOTION_QUERY_DATABASE_WITH_FILTER`; sem filtro, chama `NOTION_QUERY_DATABASE`. Se a resposta não trouxer uma lista `results` reconhecida ou algum item não decodificar como objeto JSON, retorna `ErrUnrecognizedResponse` com `LogID` e `Raw`.

```go
res, _, err := client.QueryDatabaseSimple(ctx, notion.QueryDatabaseSimpleInput{
	DatabaseID: dbID,
	Filter: &notion.DatabaseFilter{
		Property:     "Status",
		PropertyType: "select",
		Operator:     "equals",
		Value:        "Em andamento",
	},
	SortProperty:  "last_edited_time",
	SortDirection: "descending",
})
```

## 4. `CreateDatabaseItem`

Insere uma linha em uma base de dados usando `NOTION_INSERT_ROW_DATABASE`, aceitando propriedades tipadas (`PropertyValue`) e conteúdo opcional (`Content`), também dividido automaticamente em blocos de até 2.000 unidades UTF-16 (um parágrafo longo vira mais de um bloco).

- Os formatos dos tipos conhecidos seguem a documentação de `NOTION_INSERT_ROW_DATABASE` (`title`, `rich_text`, `number`, `select`, `multi_select`, `date`, `people`, `relation`, `checkbox`, `url`, `files`, `email`, `phone_number`).
- Propriedades `title` ou `rich_text` acima de 2.000 unidades UTF-16 são recusadas antes do envio com `ErrTextTooLong`.
- Tipos desconhecidos são encaminhados exatamente como informados, sem inventar formato.

```go
res, _, err := client.CreateDatabaseItem(ctx, notion.CreateDatabaseItemInput{
	DatabaseID: dbID,
	Properties: []notion.PropertyValue{
		{Name: "Name", Type: "title", Value: "Novo cliente"},
		{Name: "Stage", Type: "select", Value: "Qualificado"},
	},
	Content: "Notas iniciais da conta.",
})
```

## 5. `Search`

Busca páginas e bases de dados acessíveis via `NOTION_SEARCH_NOTION_PAGE`, com filtro opcional por tipo (`"page"` ou `"database"`) e ordenação por `last_edited_time`. Respostas sem `results` reconhecido ou com itens inválidos retornam `ErrUnrecognizedResponse` com `LogID` e `Raw`.

```go
res, _, err := client.Search(ctx, notion.SearchInput{
	Query:         "CRM",
	ObjectType:    "database",
	SortDirection: "descending",
})
```
