// Package notifyorkesio implementa um driver de canal [notify.Channel] sobre a
// API da Orkesio (*.orkesio.dev) utilizando [connectors/orkesio].
//
// O canal formata título, severidade e corpo da notificação e envia mensagens
// de texto para WhatsApp e futuros canais suportados pela Orkesio, autenticando
// via headers "token" e "inboxid" configurados no [*orkesio.Client].
package notifyorkesio
