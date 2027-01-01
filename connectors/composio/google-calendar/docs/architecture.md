# Arquitetura

O pacote `calendar` (`github.com/promovaweb/go-sdk/connectors/composio/google-calendar`) é uma camada tipada sobre [composio-sdk-go](https://github.com/promovaweb/go-sdk/connectors/composio), sem dependências externas adicionais.

## Camadas

1. **Cliente (`client.go`, `env.go`):** encapsula um `*composio.Client`, fixa a versão do toolkit (`DefaultVersion = "20261221_00"`) e propaga `ConnectedAccountID` e `UserID` em todas as chamadas.
2. **Catálogo de ferramentas (`tools.go`):** 50 constantes `Slug*`, structs `*Params` com validação dos campos obrigatórios antes do envio e um método por ferramenta. Campos opcionais que aceitam `false` ou `0` usam ponteiros (`*bool`, `*int64`); estruturas sem esquema fixo usam `json.RawMessage`.
3. **Atalhos (`helpers.go`):** quatro fluxos de alto nível (`CreateMeeting`, `UpcomingEvents`, `FreeSlots`, `RescheduleEvent`) com conversão explícita de fuso horário, tratamento de dia inteiro (`AllDay`), validação de erros por calendário e preservação de `Raw`.
4. **Classificação de erros (`errors.go`):** separa falhas da API do Google Calendar (`*ProviderError` / `ErrProviderAPI`) de falhas da plataforma Composio, mantendo redação de segredos e limite de 512 bytes em `Error()`.
