// Package companycontext fornece o contexto institucional e operacional da empresa
// para agentes de IA e equipes de atendimento, com isolamento multi-tenant fail-closed.
//
// O módulo estrutura quatro blocos complementares por tenant:
//
//   - CompanyProfile: identidade, contato, horário de atendimento, tom de voz,
//     regras de escrita e afirmações proibidas.
//   - BusinessPolicy: políticas e regras de negócio categorizadas por tema
//     (troca/garantia, pagamento, entrega, suporte, privacidade, comercial ou custom).
//   - OwnershipRule: matriz "quem cuida de quê", permitindo rotear mensagens,
//     tickets ou dúvidas para a pessoa, time, agente ou canal adequado via ResolveOwner.
//   - StandardReply: biblioteca de respostas padrão com placeholders simples ({{nome}})
//     e renderização segura via RenderStandardReply.
//
// O método BuildAgentContext compila perfil, tom de voz, políticas filtradas e
// matriz de responsáveis em um bloco Markdown pronto para injetar no system prompt
// de agentes de IA, respeitando o limite configurado em ContextOptions.MaxChars.
//
// A persistência suporta MemoryStore (thread-safe em memória) e SQLStore (sobre
// *sql.DB, zero CGO, compatível com SQLite/MySQL usando ? e PostgreSQL usando $1
// via WithPostgresPlaceholders), acompanhados de Migrations() fs.FS embutido.
package companycontext
