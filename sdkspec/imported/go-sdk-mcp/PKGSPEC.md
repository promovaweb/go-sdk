# go-sdk-mcp

Framework Go para construir servidores MCP (Model Context Protocol) a partir dos SDKs em Go da Promovaweb.

## Pacote

| Campo | Valor |
| --- | --- |
| Módulo | `github.com/promovaweb/go-sdk-mcp` |
| Package | `sdkmcp` |
| Tipo | `framework` |
| Go mínimo | `1.26.0` |
| Dependências | `github.com/modelcontextprotocol/go-sdk` |
| Licença | MIT |

## Objetivo

Oferecer uma base reutilizável para expor SDKs em Go como servidores MCP com permissões seguras por padrão, anotações obrigatórias, confirmação de ações perigosas, respostas enxutas, erros acionáveis, auditoria sem dados sensíveis e testes em memória.

## Requisitos

- P1: o módulo raiz não depende de SQLite nem de servidor HTTP, para quem usa apenas STDIO manter o binário enxuto.
- P2: toda ferramenta registrada declara `ToolAnnotations` válidas e coerentes com sua permissão.
- P3: somente leitura vem ativada por padrão; escrita, exclusão e exclusão em massa exigem opt-in explícito e são conferidas em `tools/list` e `tools/call`.
- P4: ações destrutivas usam MCP Elicitation quando o cliente suporta e caem no fallback de prévia com `confirm_token` curto e de uso único caso contrário.
- P5: respostas respeitam teto de tamanho com aviso de corte e erros explicam causa e como resolver.
- P6: registros de uso nunca contêm argumentos, dados pessoais, cabeçalhos ou credenciais.
- P7: no transporte STDIO, apenas frames do protocolo saem em `stdout`; logs vão para `stderr`.

## Fora do escopo

- Transporte Streamable HTTP e servidor OAuth 2.1 (etapa 2).
- Armazenamento em SQLite em submódulo separado `store/sqlite` (etapa 2).
- Painel web de administração ou cobrança.

## URLs

Nenhuma na etapa 1 (somente transporte STDIO em memória ou stdin/stdout).

## Autenticação

Na etapa 1, STDIO usa identidade local (`auth.MethodEnv`). O pacote `auth` define `Identity`, escopos, verificadores (`TokenVerifier`, `APIKeyValidator`, `SessionAuthenticator`) e a interface `Store` para OAuth 2.1 e chaves de acesso na etapa 2.

## Variáveis

Nenhuma variável de ambiente é lida diretamente pela biblioteca na etapa 1; cada servidor configura opções via `sdkmcp.Option`.

## Endpoints

| Método e caminho | Função | Spec | Status |
| --- | --- | --- | --- |
| `STDIO tools/list` | `Server.RunStdio` | 0001 | pronto |
| `STDIO tools/call` | `Server.RunStdio` | 0001 | pronto |

## Specs

| ID | Título | Status |
| --- | --- | --- |
| 0001 | Base, permissões e STDIO | done |
| 0002 | HTTP e autenticação | done |
| 0003 | Ergonomia, segurança e testes para módulos SDK | done |
| 0004 | Confirmação vinculada ao conteúdo da prévia | done |
| 0005 | Confirmação inteira sem corte e sem repetição | done |
| 0006 | Prévias gravadas no tooldocs, divisão de páginas e redação ampliada | done |
| 0007 | Documentação, marca, Apoio, colaboração por issue e CI Linux | in_progress |
| 0008 | Guia Comece com seu agente | done |

## Notas
