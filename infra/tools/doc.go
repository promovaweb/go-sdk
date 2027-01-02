// Package tools fornece uma camada unificada, segura e 100% testavel offline
// para executar ferramentas CLI de servidor Linux (whisper, soffice, pandoc,
// gs, pdftotext, pdfinfo, cwebp e avifenc).
//
// Todos os comandos sao executados diretamente via os/exec sem invocar shell
// intermediario (sem sh -c), com suporte a timeout total, timeout de
// inatividade (idle timeout), limite de bytes de saida e injecao de
// CommandRunner para testes offline deterministicos.
package tools
