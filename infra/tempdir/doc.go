// Package tempdir fornece gestão automática de diretórios temporários em disco
// com limpeza em quatro camadas:
//
//  1. Determinística: Scope.Close() e Manager.WithScope() (incluindo captura de panic).
//  2. Reativa: cancelamento automático quando o context.Context é cancelado (CloseOnCancel).
//  3. Coletor de lixo: runtime.AddCleanup (Go 1.27) caso um Scope seja coletado sem Close().
//  4. Pós-crash: Manager.Sweep() e Manager.StartReaper() removem diretórios expirados por TTL
//     ou órfãos cujo PID de origem não está mais ativo.
//
// O módulo utiliza apenas a biblioteca padrão do Go, sem dependências externas.
package tempdir
