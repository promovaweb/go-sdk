package companycontext

import (
	"embed"
	"io/fs"
)

//go:embed migrations/*.sql
var embeddedMigrations embed.FS

// Migrations retorna o sistema de arquivos embutido contendo os scripts SQL
// de migração do módulo companycontext em migrations/*.sql.
func Migrations() fs.FS {
	sub, err := fs.Sub(embeddedMigrations, "migrations")
	if err != nil {
		return embeddedMigrations
	}
	return sub
}
