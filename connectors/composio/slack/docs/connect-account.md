# Conectar conta do Slack no Composio

Este SDK executa ações pela API v3.1 da [Composio](https://composio.dev). Antes de rodar chamadas reais, conecte uma conta do Slack no painel da Composio.

## Aplicativo gerenciado pela Composio

A Composio oferece duas variantes do aplicativo gerenciado para o toolkit `slack` (autenticação `OAUTH2` com **User Token**):

- **Standard**: aprovado no Slack Marketplace, com limites maiores, porém **não recebe** os 4 gatilhos de mensagem (`SLACK_CHANNEL_MESSAGE_RECEIVED`, `SLACK_DIRECT_MESSAGE_RECEIVED` e legados).
- **Legacy**: não listado no Marketplace, com limites menores, recebe todos os gatilhos e pode exigir aprovação de administrador ou proprietário do workspace.

Workspaces com *Require apps from Slack Marketplace* ou *Require approved apps* podem bloquear a instalação por membros comuns.

## OAuth próprio (Custom Auth)

Para usar seu próprio aplicativo do Slack:

1. Crie um app em `api.slack.com/apps`.
2. Cadastre a URL de redirecionamento `https://backend.composio.dev/api/v1/auth-apps/add`.
3. Configure os **User Token Scopes** desejados (este toolkit atua como usuário, não como bot; por exemplo, `search:read` só existe como User Scope).
4. Informe Client ID, Client Secret e Verification Token na configuração de autenticação da Composio.

## Usando a conta conectada no SDK

Copie o identificador da conta conectada (`ca_...`) e configure:

```bash
export COMPOSIO_API_KEY="sua-chave-composio"
export COMPOSIO_SLACK_CONNECTED_ACCOUNT_ID="ca_sua_conta"
```

Ou passe explicitamente via `slack.WithConnectedAccountID("ca_sua_conta")` em `slack.NewClient`.
