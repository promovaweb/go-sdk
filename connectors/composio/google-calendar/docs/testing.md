# Testes com servidor falso

Use `composiotest.NewServer(t)` de `github.com/promovaweb/go-sdk/connectors/composio/composiotest` para testar integrações com o Google Agenda sem acessar a rede, sem chave real e sem criar eventos em contas reais.

## Exemplo básico

```go
func TestMinhaAgenda(t *testing.T) {
	srv := composiotest.NewServer(t)
	srv.HandleFunc("POST /api/v3.1/tools/execute/{slug}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(composio.ToolExecuteResponse{
			Successful: true,
			LogID:      "log_test_1",
			Data: json.RawMessage(`{
				"items": [{
					"id": "evt_1",
					"summary": "Revisão",
					"start": {"dateTime": "2027-01-15T10:00:00-03:00"},
					"end": {"dateTime": "2027-01-15T11:00:00-03:00"}
				}]
			}`),
		})
	})

	cal, err := calendar.NewClient(srv.Client(), calendar.WithConnectedAccountID("ca_test"))
	if err != nil {
		t.Fatal(err)
	}

	res, err := cal.UpcomingEvents(t.Context(), calendar.UpcomingEventsRequest{
		From: time.Date(2027, 1, 15, 0, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Events) != 1 || res.Events[0].ID != "evt_1" {
		t.Fatalf("eventos inesperados: %+v", res.Events)
	}
}
```

## O que testar na sua aplicação

- Conversão de fuso horário (`America/Sao_Paulo` e horários de verão de outros fusos).
- Eventos de dia inteiro (`AllDay: true`) sem virar o dia.
- Falhas da API do Google Calendar (`errors.Is(err, calendar.ErrProviderAPI)`) e calendários com erro em `FreeSlots` (`errors.Is(err, calendar.ErrFreeSlotsUnavailable)`).
- Ausência de reenvio automático em escritas (`CreateMeeting`, `RescheduleEvent`, `BatchEvents`).
