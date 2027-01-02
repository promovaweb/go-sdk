package prompts

import (
	"embed"
	"io/fs"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

// Migrations retorna o sistema de arquivos embutido contendo as migrations SQL
// das tabelas ai_prompt_templates, ai_prompt_versions, ai_prompt_experiments,
// ai_playbooks e ai_personas.
func Migrations() fs.FS {
	sub, err := fs.Sub(migrationsFS, "migrations")
	if err != nil {
		return migrationsFS
	}
	return sub
}
