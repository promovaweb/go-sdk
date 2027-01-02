package memory

import (
	"embed"
	"io/fs"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

// Migrations retorna o sistema de arquivos embutido contendo as migrations SQL
// das tabelas ai_memory_items e ai_memory_corrections.
func Migrations() fs.FS {
	sub, err := fs.Sub(migrationsFS, "migrations")
	if err != nil {
		return migrationsFS
	}
	return sub
}
