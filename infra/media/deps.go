package media

import "os/exec"

// InstallHints reúne comandos de instalação por sistema operacional para dependências externas.
type InstallHints struct {
	DebianUbuntu string
	Alpine       string
	MacOS        string
}

// DependencyStatus informa a disponibilidade de um binário externo no servidor.
type DependencyStatus struct {
	Name         string
	Installed    bool
	Path         string
	Purpose      string
	InstallHints InstallHints
}

// CheckDependencies verifica se ffmpeg, ffprobe e magick estão disponíveis no servidor.
// Quando lookPath é nil, utiliza exec.LookPath.
func CheckDependencies(lookPath func(string) (string, error)) []DependencyStatus {
	if lookPath == nil {
		lookPath = exec.LookPath
	}

	specs := []struct {
		name    string
		purpose string
		hints   InstallHints
	}{
		{
			name:    "ffmpeg",
			purpose: "Processamento de vídeo e áudio (trim, transcode, conversão, normalização)",
			hints: InstallHints{
				DebianUbuntu: "sudo apt-get update && sudo apt-get install -y ffmpeg",
				Alpine:       "apk add --no-cache ffmpeg",
				MacOS:        "brew install ffmpeg",
			},
		},
		{
			name:    "ffprobe",
			purpose: "Inspeção de metadados de vídeo e áudio em JSON",
			hints: InstallHints{
				DebianUbuntu: "sudo apt-get update && sudo apt-get install -y ffmpeg",
				Alpine:       "apk add --no-cache ffmpeg",
				MacOS:        "brew install ffmpeg",
			},
		},
		{
			name:    "magick",
			purpose: "Conversão avançada de imagens (WebP, AVIF, rasterização de PDF/SVG)",
			hints: InstallHints{
				DebianUbuntu: "sudo apt-get update && sudo apt-get install -y imagemagick",
				Alpine:       "apk add --no-cache imagemagick",
				MacOS:        "brew install imagemagick",
			},
		},
	}

	statuses := make([]DependencyStatus, 0, len(specs))
	for _, spec := range specs {
		p, err := lookPath(spec.name)
		statuses = append(statuses, DependencyStatus{
			Name:         spec.name,
			Installed:    err == nil && p != "",
			Path:         p,
			Purpose:      spec.purpose,
			InstallHints: spec.hints,
		})
	}
	return statuses
}
