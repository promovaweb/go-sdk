# Conectar a conta Gmail no Composio

O pacote `gmail` executa todas as operações pela plataforma [Composio](https://composio.dev). Antes de chamar as ferramentas, conecte uma conta Gmail na Composio.

- **Fonte oficial do toolkit**: <https://docs.composio.dev/toolkits/gmail>
- **Autenticação suportada**: `OAUTH2` e `S2S_OAUTH2`
- **Aplicativo gerenciado pelo Composio**: disponível (`Yes`)

## Opção 1: aplicativo OAuth gerenciado pelo Composio

Para desenvolvimento e testes rápidos, use o Auth Config padrão de Gmail no painel da Composio:

1. Crie uma conexão para o toolkit `GMAIL` e conclua o consentimento OAuth da conta Google.
2. Anote o `connected_account_id` (`ca_...`) e configure `COMPOSIO_GMAIL_CONNECTED_ACCOUNT_ID` ou `gmail.WithConnectedAccountID(...)`.

Por padrão, o app gerenciado solicita acesso amplo (`https://mail.google.com/`), perfil (`userinfo.email`, `userinfo.profile`) e leitura de contatos na People API (`contacts.readonly`, `contacts.other.readonly`, `user.emails.read`).

## Opção 2: OAuth próprio no Google Cloud Console (produção)

Para cota dedicada e controle de escopos em produção:

1. Crie um aplicativo Web no Google Cloud Console e ative a **Gmail API** (e a **People API**, caso use `GetContacts`, `GetPeople` ou `SearchPeople`).
2. Configure a URL de redirecionamento: `https://backend.composio.dev/api/v1/auth-apps/add`.
3. Informe o Client ID e o Client Secret no Custom Auth Config do Gmail na Composio.

Atenção: em apps no modo **Testing** no Google Cloud, autorizações OAuth expiram em aproximadamente **7 dias**. Para uso contínuo sem reautorização semanal, publique o app (escopos restritos como `mail.google.com` exigem verificação do Google).

## Escopos menores

Quando sua aplicação não precisa de acesso total à caixa, prefira escopos menores no seu Auth Config:

- `gmail.readonly`: leitura de mensagens, threads, rascunhos e anexos.
- `gmail.modify`: leitura, marcadores, rascunhos e lixeira (sem exclusão definitiva).
- `gmail.settings.basic`: gestão de filtros e configurações básicas.

O escopo `gmail.metadata` não combina com escopos de conteúdo completo.
