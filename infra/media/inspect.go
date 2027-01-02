package media

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"strings"
	"unicode"
)

// FileInfo descreve os metadados extraídos de um arquivo em memória via Go nativo.
type FileInfo struct {
	MIME      string
	Extension string
	Size      int64
	SHA256    string
	Width     int
	Height    int
}

// Inspect inspeciona os bytes de um arquivo usando detecção segura por magic bytes,
// calcula tamanho e hash SHA-256 em hexadecimal e extrai dimensões para PNG, JPEG e GIF.
func Inspect(data []byte) (FileInfo, error) {
	if len(data) == 0 {
		return FileInfo{}, ErrEmptyData
	}

	mimeType, ext, ok := detectMagic(data)
	if !ok {
		return FileInfo{}, ErrUnsupportedFormat
	}

	sum := sha256.Sum256(data)
	info := FileInfo{
		MIME:      mimeType,
		Extension: ext,
		Size:      int64(len(data)),
		SHA256:    hex.EncodeToString(sum[:]),
	}

	if mimeType == "image/png" || mimeType == "image/jpeg" || mimeType == "image/gif" {
		if cfg, _, err := image.DecodeConfig(bytes.NewReader(data)); err == nil {
			info.Width = cfg.Width
			info.Height = cfg.Height
		}
	}

	return info, nil
}

func detectMagic(data []byte) (mimeType, ext string, ok bool) {
	n := len(data)

	// PNG: 89 50 4E 47 0D 0A 1A 0A
	if n >= 8 && bytes.Equal(data[:8], []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}) {
		return "image/png", ".png", true
	}

	// JPEG: FF D8 FF
	if n >= 3 && data[0] == 0xFF && data[1] == 0xD8 && data[2] == 0xFF {
		return "image/jpeg", ".jpg", true
	}

	// GIF: GIF87a ou GIF89a
	if n >= 6 && (bytes.Equal(data[:6], []byte("GIF87a")) || bytes.Equal(data[:6], []byte("GIF89a"))) {
		return "image/gif", ".gif", true
	}

	// RIFF container: WebP ou WAV
	if n >= 12 && bytes.Equal(data[:4], []byte("RIFF")) {
		if bytes.Equal(data[8:12], []byte("WEBP")) {
			return "image/webp", ".webp", true
		}
		if bytes.Equal(data[8:12], []byte("WAVE")) {
			return "audio/wav", ".wav", true
		}
	}

	// PDF: %PDF-
	if n >= 5 && bytes.Equal(data[:5], []byte("%PDF-")) {
		return "application/pdf", ".pdf", true
	}

	// MP4: ISO Base Media File Format (ftyp no offset 4)
	if n >= 12 && bytes.Equal(data[4:8], []byte("ftyp")) {
		return "video/mp4", ".mp4", true
	}

	// MP3: cabeçalho ID3 ou frame sync MPEG
	if n >= 3 && bytes.Equal(data[:3], []byte("ID3")) {
		return "audio/mpeg", ".mp3", true
	}
	if n >= 2 && data[0] == 0xFF && (data[1]&0xE0) == 0xE0 {
		return "audio/mpeg", ".mp3", true
	}

	// SVG: XML/SVG textual
	if isSVG(data) {
		return "image/svg+xml", ".svg", true
	}

	return "", "", false
}

func isSVG(data []byte) bool {
	limit := len(data)
	if limit > 512 {
		limit = 512
	}
	head := bytes.TrimPrefix(data[:limit], []byte{0xEF, 0xBB, 0xBF})
	lower := strings.ToLower(strings.TrimSpace(string(head)))
	if strings.HasPrefix(lower, "<svg") {
		return true
	}
	if strings.HasPrefix(lower, "<?xml") && strings.Contains(lower, "<svg") {
		return true
	}
	return false
}

// SanitizeFilename remove caminhos de diretório, caracteres de controle e símbolos
// inseguros, devolvendo um nome de arquivo seguro para persistência e URLs.
func SanitizeFilename(name string) string {
	name = strings.ReplaceAll(name, "\x00", "")
	name = strings.ReplaceAll(name, "\\", "/")
	if idx := strings.LastIndex(name, "/"); idx >= 0 {
		name = name[idx+1:]
	}
	name = strings.TrimSpace(name)

	var b strings.Builder
	b.Grow(len(name))
	lastUnderscore := false
	for _, r := range name {
		if unicode.IsControl(r) {
			continue
		}
		isSafe := (r >= 'a' && r <= 'z') ||
			(r >= 'A' && r <= 'Z') ||
			(r >= '0' && r <= '9') ||
			r == '.' || r == '-' || r == '_'
		if isSafe {
			if r == '_' {
				if lastUnderscore {
					continue
				}
				lastUnderscore = true
			} else {
				lastUnderscore = false
			}
			b.WriteRune(r)
		} else {
			if !lastUnderscore {
				b.WriteByte('_')
				lastUnderscore = true
			}
		}
	}

	out := b.String()
	for strings.Contains(out, "..") {
		out = strings.ReplaceAll(out, "..", ".")
	}
	for strings.Contains(out, "_.") {
		out = strings.ReplaceAll(out, "_.", ".")
	}
	for strings.Contains(out, "._") {
		out = strings.ReplaceAll(out, "._", ".")
	}
	out = strings.Trim(out, "._- ")
	if out == "" {
		return "file"
	}
	return out
}
