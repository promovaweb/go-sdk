// Package slug fornece um framework completo de geração, validação, unicidade
// e histórico de slugs em Go puro (apenas biblioteca padrão).
//
// Principais recursos:
//   - Transliteração PT-BR e Unicode/Latin para slugs amigáveis a URLs;
//   - Modos de geração: texto (ModeText), texto com sufixo aleatório
//     (ModeTextWithSuffix) e códigos curtos aleatórios (ModeRandom / ShortID);
//   - Lista padrão e customizável de palavras reservadas;
//   - Unicidade plugável via interface Checker, CheckerFunc e SQLChecker com
//     proteção estrita contra SQL injection;
//   - Histórico de slugs (HistoryStore e MemoryHistoryStore) para suporte a
//     redirecionamentos HTTP 301 em cadeias de renomeações.
package slug
