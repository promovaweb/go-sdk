# Conectar conta Google Tasks no Composio

O pacote executa todas as ações por meio de uma conta conectada (`connected_account_id`) na Composio.

## Aplicativo gerenciado pelo Composio

O toolkit `googletasks` possui aplicativo OAuth2 gerenciado pela Composio (`Yes`). Para começar rápido:

1. No painel da Composio, adicione o toolkit **Google Tasks** (`googletasks`).
2. Conecte a conta Google desejada pelo fluxo OAuth2 padrão.
3. Copie o `connected_account_id` (ex.: `ca_...`) para `COMPOSIO_GOOGLETASKS_CONNECTED_ACCOUNT_ID` ou informe em `tasks.WithConnectedAccountID(...)`.

## Aplicativo OAuth próprio (Google Cloud Console)

Para ter cota dedicada ou controle completo do consentimento OAuth:

1. Ative a **Google Tasks API** no Google Cloud Console.
2. Crie credenciais OAuth 2.0 com a URL de redirecionamento:
   `https://backend.composio.dev/api/v1/auth-apps/add`
3. Cadastre o Client ID e o Client Secret no Auth Config da Composio.

> **Atenção:** aplicativos Google em modo **Testing** têm autorizações que expiram em cerca de 7 dias. Publique o app no Google Cloud quando precisar de acesso contínuo.

## Permissões (escopos)

- **Padrão do Composio (`https://www.googleapis.com/auth/tasks`)**: leitura, criação, edição, movimentação e exclusão de tarefas e listas.
- **Somente leitura (`https://www.googleapis.com/auth/tasks.readonly`)**: permite listar e ler tarefas e listas; tentativas de escrita retornam `*ProviderError` de permissão negada.

## Gatilhos disponíveis na Composio

O toolkit disponibiliza 5 gatilhos do tipo `poll` (configurados na plataforma Composio):

- `GOOGLETASKS_NEW_TASK_CREATED_TRIGGER`
- `GOOGLETASKS_TASK_UPDATED_TRIGGER`
- `GOOGLETASKS_TASK_DETAILS_CHANGED_TRIGGER`
- `GOOGLETASKS_NEW_TASK_LIST_CREATED_TRIGGER`
- `GOOGLETASKS_TASK_LIST_CHANGED_TRIGGER`
