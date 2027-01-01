# Primeiros passos

## Instalação

Requer Go 1.26.0 ou mais novo:

```bash
go get github.com/promovaweb/todoist-sdk-go
```

## Criar o cliente

```go
client, err := todoist.NewClient(
	todoist.WithToken(todoist.NewSecret(os.Getenv("TODOIST_API_TOKEN"))),
)
```

Ou carregando diretamente das variáveis de ambiente (`TODOIST_API_TOKEN`, `TODOIST_BASE_URL`, `TODOIST_TIMEOUT`):

```go
client, err := todoist.NewClientFromEnv()
```

## Prioridade invertida

Na API do Todoist os valores de prioridade são invertidos em relação à interface do aplicativo:

| Constante | Valor na API | Exibição no app Todoist |
| --- | :---: | --- |
| `todoist.Priority1` | `4` | P1 (urgente, bandeira vermelha) |
| `todoist.Priority2` | `3` | P2 (alta) |
| `todoist.Priority3` | `2` | P3 (média) |
| `todoist.Priority4` | `1` | P4 (normal, padrão) |

Use sempre as constantes nomeadas em vez de inteiros literais.

## Datas de vencimento e três estados (`Optional[T]`)

O tipo `Due` preserva os três formatos oficiais sem conversão silenciosa:

- Dia inteiro: `YYYY-MM-DD` (`DueDateFormatDate`);
- Horário flutuante: `YYYY-MM-DDTHH:MM:SS` (`DueDateFormatFloating`);
- Fuso fixo: `YYYY-MM-DDTHH:MM:SSZ` com `Timezone` IANA (`DueDateFormatFixedTimezone`).

Em atualizações (`TaskUpdate`, `ProjectUpdate`, etc.), `Optional[T]` distingue:

- campo omitido (valor zero): não enviado no JSON;
- `todoist.Null[T]()`: envia `null` para limpar o campo;
- `todoist.Some(v)`: envia o novo valor `v`.

## Preservação de campos desconhecidos (`Extra`)

Todo recurso público embute `ExtraFields` com o campo `Extra map[string]json.RawMessage`. Ao decodificar um objeto que contenha campos novos da API e serializá-lo novamente para JSON, esses campos retornam intactos.
