# Conectar conta do TikTok no Composio

Todas as chamadas deste pacote passam pela plataforma Composio usando autenticação OAuth2 gerenciada.

## Passo a passo

1. Acesse o painel da [Composio](https://composio.dev) e abra **Toolkits > TikTok**.
2. Crie ou selecione a configuração OAuth2 (o TikTok possui aplicativo gerenciado pela Composio).
3. Conecte a conta do criador via **Log in with TikTok** e anote o identificador da conta conectada (`ca_...`).
4. Exporte as variáveis no ambiente:

```bash
export COMPOSIO_API_KEY="sua-chave-composio"
export COMPOSIO_TIKTOK_CONNECTED_ACCOUNT_ID="ca_sua_conta"
```

## Permissões por grupo de ferramentas

- **Perfil e vídeos públicos:** `user.info.basic`, `user.info.profile`, `user.info.stats`, `video.list`.
- **Envio de vídeos e fotos (Content Posting API):** `video.upload` (rascunho/inbox) e `video.publish` (publicação direta). Aplicativos não auditados pelo TikTok só podem publicar direto com `SELF_ONLY`.
- **Colaborações (collabs):** `video.collab` junto com `video.publish`.
- **Portabilidade de dados (Data Portability API):** escopos `portability.*` aprovados pelo TikTok para o aplicativo.
- **Embed público (`GetOEmbed`):** funciona sem escopos de conta para vídeos e perfis públicos.
