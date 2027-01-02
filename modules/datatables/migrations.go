package datatables

import (
	"embed"
	"io/fs"
)

//go:embed migrations/*.sql
var embeddedMigrations embed.FS

// Migrations retorna o sistema de arquivos embutido contendo os scripts SQL
// de migração do módulo datatables (0001_create_datatables_tables.sql).
func Migrations() fs.FS {
	sub, err := fs.Sub(embeddedMigrations, "migrations")
	if err != nil {
		return embeddedMigrations
	}
	return sub
}
