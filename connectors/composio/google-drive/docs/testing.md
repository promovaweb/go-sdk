# Testes com servidor falso

Nenhum teste precisa falar com a API real do Google Drive ou da Composio. Use `net/http/httptest` apontando o `*composio.Client` para o servidor local com `composio.WithBaseURL(srv.URL)`:

```go
srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(`{"successful":true,"data":{"id":"fld_1","name":"Projetos"},"log_id":"log_test"}`))
}))
defer srv.Close()

base, err := composio.NewClient(
	composio.WithAPIKey(composio.NewSecret("test-key")),
	composio.WithBaseURL(srv.URL),
)
if err != nil {
	t.Fatal(err)
}

client, err := drive.NewClient(base)
if err != nil {
	t.Fatal(err)
}

folder, err := client.MakeFolder(context.Background(), drive.MakeFolderRequest{Name: "Projetos"})
```

## Conferência por reflexão contra o catálogo

O teste `TestCatalogReflection` (`catalog_reflect_test.go`) confere todos os 105 métodos e structs `*Params` contra o catálogo JSON do toolkit (nome, tipo, obrigatoriedade e ausência de `null` em campos omitidos) quando `COMPOSIO_TOOLKIT_CATALOG` é definido.
