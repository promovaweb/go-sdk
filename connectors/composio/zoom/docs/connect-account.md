# Conectar conta Zoom no Composio

O toolkit Zoom na Composio usa autenticação **OAuth 2.0** e oferece aplicativo gerenciado pela própria Composio.

## Opção 1: aplicativo gerenciado pela Composio (mais rápido)

1. No painel da Composio, crie ou selecione uma Auth Config do toolkit **Zoom** usando o aplicativo gerenciado.
2. Conecte a conta Zoom do usuário desejado pelo fluxo OAuth da Composio.
3. Copie o identificador da conta conectada (`ca_...`) e defina em `COMPOSIO_ZOOM_CONNECTED_ACCOUNT_ID` (ou passe em `zoom.WithConnectedAccountID`).

## Opção 2: aplicativo OAuth próprio no Zoom App Marketplace

1. Acesse o Zoom App Marketplace e crie um aplicativo do tipo **General**.
2. Adicione a URL de redirecionamento:
   `https://backend.composio.dev/api/v1/auth-apps/add`
3. Habilite manualmente cada escopo necessário na aba de permissões — o Zoom não marca escopos por padrão. Exemplos comuns:
   - Reuniões: `meeting:read:meeting`, `meeting:write:meeting`, `meeting:read:list_meetings`, `meeting:read:past_meeting`, `meeting:read:list_past_participants`
   - Gravações e transcrições: `cloud_recording:read:list_recording_files`, `cloud_recording:read:list_user_recordings`, `cloud_recording:delete:meeting_recording`
   - Resumos IA: `meeting:read:summary`
   - Webinars: `webinar:read:list_webinars`, `webinar:write:registrant`, `webinar:read:list_registrants`, `webinar:read:list_past_participants`
   - Usuários e relatórios: `user:read:user`, `user:read:list_users`, `report:read:daily_usage`
4. Informe o `Client ID` e o `Client Secret` na Auth Config da Composio e conclua a conexão da conta.

## Requisitos de plano do Zoom

- **Reuniões agendadas e listagem**: disponíveis em contas gratuitas e pagas.
- **Gravação em nuvem, participantes de reuniões passadas e resumos IA**: exigem plano **Pro** ou superior com o recurso habilitado na conta.
- **Webinars**: exigem plano **Pro** ou superior com o add-on de **Webinar**.
- **ZRA (Zoom Revenue Accelerator)**: exige licença do Zoom Revenue Accelerator.
