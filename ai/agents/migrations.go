package agents

import (
	"embed"
	"io/fs"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

// Migrations retorna o sistema de arquivos embutido contendo as migrations SQL
// das tabelas agent_definitions, agent_sessions e agent_messages.
func Migrations() fs.FS {
	sub, err := fs.Sub(migrationsFS, "migrations")
	if err != nil {
		return migrationsFS
	}
	return sub
}
