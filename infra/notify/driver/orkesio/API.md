# Referência Completa de API — `github.com/promovaweb/go-sdk/infra/notify/driver/orkesio`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 2 tipo(s), 1 função(ões), 2 método(s), 0 constante(s), 2 variável(is)

## Pacote `notifyorkesio`

```go
import "github.com/promovaweb/go-sdk/infra/notify/driver/orkesio"
```

Package notifyorkesio implementa um driver de canal [notify.Channel] sobre a
API da Orkesio (*.orkesio.dev) utilizando [connectors/orkesio].

O canal formata título, severidade e corpo da notificação e envia mensagens
de texto para WhatsApp e futuros canais suportados pela Orkesio, autenticando
via headers "token" e "inboxid" configurados no [*orkesio.Client].

### Variáveis e Erros

- `ErrMissingRecipient`: ErrMissingRecipient é retornado quando nenhum número ou identificador de
- `ErrNilClient`: ErrNilClient é retornado quando Config.Client não é informado.

### Tipos

#### `type Channel` (struct)

```go
type Channel struct {
	client        *orkesio.Client
	defaultNumber string
	name          string
}
```

Channel implementa [notify.Channel] enviando notificações através da API da Orkesio.

**Construtores:**

```go
func New(cfg Config) (*Channel, error)
```

- **Parâmetros:** `cfg Config`
- **Retornos:** `*Channel`, `error`

New cria um novo [Channel] da Orkesio a partir de cfg.

**Métodos:**

```go
func (c *Channel) Name() string
```

- **Retornos:** `string`

Name retorna o nome do canal.

```go
func (c *Channel) Send(ctx context.Context, recipient notify.Recipient, n notify.Notification) error
```

- **Parâmetros:** `ctx context.Context`, `recipient notify.Recipient`, `n notify.Notification`
- **Retornos:** `error`

Send formata a notificação (severidade, título e corpo) e a envia via API da
Orkesio para o destinatário resolvido.

Ordem de resolução do destinatário:
 1. n.Metadata["phone"]
 2. n.Metadata["number"]
 3. recipient.Phone
 4. recipient.Address[c.Name()], recipient.Address["orkesio"] ou recipient.Address["whatsapp"]
 5. Config.DefaultNumber

#### `type Config` (struct)

```go
type Config struct {
	// Client é o cliente HTTP da Orkesio já configurado com base URL (*.orkesio.dev),
	// token e inboxid. Obrigatório.
	Client *orkesio.Client

	// DefaultNumber é o número de telefone (ou chat_id) padrão utilizado quando
	// a notificação e o Recipient não informam um destinatário específico.
	DefaultNumber string

	// Name define o nome do canal registrado no notify.Router.
	// Quando vazio, assume "orkesio".
	Name string
}
```

Config configura o canal de notificações da Orkesio.

**Campos:**

- `Client` (`*orkesio.Client`): Client é o cliente HTTP da Orkesio já configurado com base URL (*.orkesio.dev),
- `DefaultNumber` (`string`): DefaultNumber é o número de telefone (ou chat_id) padrão utilizado quando
- `Name` (`string`): Name define o nome do canal registrado no notify.Router.

