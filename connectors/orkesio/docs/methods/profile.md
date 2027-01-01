# Profile (Orkesio SDK para Go)

Atualização do nome de exibição, foto, recado e @username do perfil WhatsApp da caixa de entrada.

### Profile.Update

Atualiza o nome de exibição, foto, recado ou @username do perfil WhatsApp da caixa de entrada. Alterações ficam visíveis para os contatos. Nunca é repetida automaticamente.

**Quando usar:** Use para alterar o nome, a foto, o recado ou o @username exibidos pela conta WhatsApp.

**Rota da API:** `PATCH /inbox/profile` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *ProfileService) Update(ctx context.Context, params InboxProfileUpdateParams) (Inbox, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.Name` | `*string` | Não | Novo nome de exibição do perfil. |
| `params.Picture.URL` | `string` | Não | Endereço público HTTP(S) da nova imagem. |
| `params.Picture.Base64` | `string` | Não | Conteúdo da imagem em base64 (aceita data URI). |
| `params.About` | `*string` | Não | Novo texto de recado do perfil. |
| `params.Username` | `*string` | Não | Novo @username no WhatsApp. |
| `params.UsernameKey` | `*string` | Não | Chave de confirmação para alteração de @username. |

**Retorno:** `(Inbox, *Response, error)`. Devolve o objeto Inbox atualizado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador da caixa enviado no cabeçalho inboxid. |
| `Name` | `string` | Nome de exibição da caixa de entrada. |
| `Token` | `Secret` | Token principal da caixa (presente na criação e na listagem administrativa). |
| `Status` | `string` | Estado de conexão ("connected", "connecting", "disconnected", entre outros). |
| `Channel` | `string` | Tipo de canal (por exemplo, whatsapp_web). |
| `Phone` | `string` | Número de telefone pareado, quando disponível. |
| `AccountID` | `string` | Identificador da conta WhatsApp pareada. |
| `ProfileName` | `string` | Nome de exibição no perfil WhatsApp. |
| `ProfilePictureURL` | `string` | URL da foto de perfil no WhatsApp. |
| `IsBusiness` | `bool` | Indica se a conta pareada é WhatsApp Business. |
| `Platform` | `string` | Plataforma do aparelho pareado. |
| `SystemName` | `string` | Rótulo de sistema ou dispositivo configurado. |
| `AdminField01` | `string` | Primeiro campo livre reservado para administração. |
| `AdminField02` | `string` | Segundo campo livre reservado para administração. |
| `LastDisconnectAt` | `string` | Data e hora em UTC da última desconexão. |
| `LastDisconnectReason` | `string` | Motivo registrado da última desconexão. |
| `CreatedAt` | `string` | Data e hora em UTC de criação da caixa. |
| `UpdatedAt` | `string` | Data e hora em UTC da última atualização da caixa. |
| `Presence` | `string` | Presença configurada ("available" ou "unavailable"). |
| `Reason` | `string` | Motivo atual de conexão ou desconexão. |
| `BannedUntil` | `string` | Data e hora em UTC de término de banimento temporário, quando houver. |
| `QRCode` | `string` | Conteúdo do QR Code atual quando aguardando leitura. |
| `PairCode` | `string` | Código de pareamento atual ao conectar por número de telefone. |
| `HistoryRequestID` | `string` | Identificador da última solicitação de sincronização inicial de histórico. |
| `WebhookURL` | `string` | URL de webhook configurada quando exposta pelo servidor. |
| `VerifyToken` | `Secret` | Token de verificação de webhook quando exposto pelo servidor. |
| `Resetting` | `bool` | Indica se um reinício de conexão está em andamento. |
| `Queue` | `*QueueSettings` | Configurações de intervalo da fila de envio, quando retornadas. |
| `LeadFields` | `[]LeadFieldDefinition` | Definições de nomes dos campos personalizados de lead, quando retornadas. |

**Erros para tratar:**

- `ErrBadRequest`: A API recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, o formato dos identificadores e o campo Field do *APIError antes de tentar novamente.
- `ErrUnauthorized`: O token informado está ausente, vencido ou inválido (HTTP 401). Verifique ORKESIO_TOKEN, ORKESIO_ADMIN_TOKEN e o cabeçalho esperado pela rota.
- `ErrForbidden`: O token não tem permissão para esta operação ou para esta caixa de entrada (HTTP 403). Use um token com nível de acesso suficiente ou confira o inboxid configurado.
- `ErrNotFound`: O recurso informado não existe na conta ou na caixa de entrada (HTTP 404). Confirme o identificador antes de repetir a chamada.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso (HTTP 409). Consulte o estado atual antes de tentar novamente.
- `ErrRateLimited`: O servidor limitou a frequência de chamadas (HTTP 429). Aguarde o tempo informado em APIError.RetryAfter ou RateLimit.Reset antes de enviar novas requisições.
- `ErrDisconnected`: A caixa de entrada está desconectada do WhatsApp (HTTP 503 com código disconnected). Consulte Inbox.Status e reconecte com Inbox.Connect antes de operar.
- `ErrNotImplemented`: O recurso não é suportado pelo canal desta caixa de entrada (HTTP 501). Evite repetir a chamada para este canal.
- `ErrServer`: O servidor da Orkesio retornou erro interno (HTTP 5xx). Leituras repetem sozinhas conforme a política de retry; em escritas, consulte o recurso antes de tentar de novo.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com status 2xx, mas a resposta veio corrompida ou acima do limite configurado. Não repita a escrita sem consultar o recurso primeiro para evitar duplicidade.

**Exemplo:**

```go
about := "Atendimento de segunda a sexta."
inb, _, err := client.Profile.Update(ctx, orkesio.InboxProfileUpdateParams{
	About: &about,
})
if err != nil {
	return err
}
fmt.Println(inb.ProfileName)
```

