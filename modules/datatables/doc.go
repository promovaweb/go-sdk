// Package datatables fornece tabelas dinâmicas e coleções JSON em tempo real
// com isolamento multi-tenant fail-closed para usuários e agentes de IA.
//
// O módulo suporta dois modos complementares de operação sobre um schema SQL
// fixo e 100% portável (PostgreSQL, SQLite, MySQL/MariaDB e Cloudflare D1):
//
//   - ModeStructured: schema tipado definido em Columns ([]Column) com 14 tipos
//     de dados (text, textarea, integer, number, money_cents em int64, boolean,
//     date, datetime, select, multi_select, email, url, json e relation),
//     validação estrita (Required, Unique, Options, DefaultValue), evolução ao
//     vivo de colunas (AddColumn, UpdateColumn, RemoveColumn, ReorderColumns) e
//     importação/exportação CSV segura via infra/csv.
//   - ModeDocument: coleção JSON livre sem necessidade de declarar colunas
//     previamente, aceitando documentos aninhados arbitrários, validação parcial
//     opcional por JSONSchema, atualização incremental via JSON Merge Patch
//     (RFC 7396) em PatchRow e inferência automática de schema estruturado a
//     partir dos documentos existentes com InferColumns.
//
// Além do CRUD completo (InsertRow, InsertRows, GetRow, UpdateRow, PatchRow,
// UpsertRow, DeleteRow e DeleteRows), o pacote inclui um motor de consultas e
// agregações com suporte a caminhos dot-notation (ex.: customer.address.city),
// filtros compostos AND/OR, busca textual, ordenação multi-campo, paginação,
// agregações (count, sum, avg, min, max) com GroupBy, exportação de JSON Schema,
// emissão de eventos em runtime/events e persistência em MemoryStore ou SQLStore
// com pushdown SQL opcional por dialeto (WithDialect).
package datatables
