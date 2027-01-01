# Testes com servidor falso

Todos os testes deste pacote rodam localmente com `net/http/httptest` apontando o cliente base da Composio (`composio.WithBaseURL`) para um servidor falso em memória, sem rede externa nem credenciais reais.

## Exemplo de teste

```go
srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(`{
		"successful": true,
		"log_id": "log_test_1",
		"data": {
			"meetings": [
				{"id": 83767991819, "topic": "Aula semanal", "start_time": "2027-02-10T14:00:00Z"}
			]
		}
	}`))
}))
defer srv.Close()

base, err := composio.NewClient(
	composio.WithAPIKey(composio.NewSecret("test-key")),
	composio.WithBaseURL(srv.URL),
)
if err != nil {
	t.Fatal(err)
}

client, err := zoom.NewClient(base)
if err != nil {
	t.Fatal(err)
}

res, err := client.UpcomingMeetings(context.Background(), zoom.UpcomingMeetingsRequest{})
```

## Rodando a suíte local

```bash
make test
make cover
make vet
```

O pacote mantém cobertura mínima de **100%** no pacote raiz (`make cover`).
