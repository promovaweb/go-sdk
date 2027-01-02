package tools

import (
	"context"
	"fmt"
	"maps"
	"strconv"
	"strings"
)

func ensureRunner(runner CommandRunner) CommandRunner {
	if runner == nil {
		return NewExecRunner()
	}
	return runner
}

func ensureBinary(runner CommandRunner, toolName, binary string) error {
	if _, err := runner.LookPath(binary); err != nil {
		var hints map[string]string
		if spec, ok := DefaultRegistry().Get(toolName); ok == nil {
			hints = maps.Clone(spec.InstallHints)
		}
		return &BinaryNotFoundError{
			Tool:         toolName,
			Binary:       binary,
			InstallHints: hints,
		}
	}
	return nil
}

// WhisperTool encapsula a transcricao de audio via binario whisper.
type WhisperTool struct {
	runner CommandRunner
}

// NewWhisperTool cria um wrapper para o binario whisper.
func NewWhisperTool(runner CommandRunner) *WhisperTool {
	return &WhisperTool{runner: ensureRunner(runner)}
}

// Transcribe transcreve inputPath para txt, srt ou json usando o modelo e idioma informados.
func (w *WhisperTool) Transcribe(ctx context.Context, inputPath, model, language, outputFormat string) (RunResult, error) {
	if strings.TrimSpace(inputPath) == "" {
		return RunResult{}, fmt.Errorf("%w: inputPath is required", ErrInvalidInput)
	}
	if outputFormat == "" {
		outputFormat = "txt"
	}
	switch outputFormat {
	case "txt", "srt", "json":
	default:
		return RunResult{}, fmt.Errorf("%w: unsupported outputFormat %q (allowed: txt, srt, json)", ErrInvalidInput, outputFormat)
	}

	if err := ensureBinary(w.runner, "whisper", "whisper"); err != nil {
		return RunResult{}, err
	}

	args := []string{inputPath, "--output_format", outputFormat}
	if strings.TrimSpace(model) != "" {
		args = append(args, "--model", model)
	}
	if strings.TrimSpace(language) != "" {
		args = append(args, "--language", language)
	}

	return w.runner.Run(ctx, RunRequest{
		Binary: "whisper",
		Args:   args,
	})
}

// LibreOfficeTool encapsula conversoes headless via soffice.
type LibreOfficeTool struct {
	runner CommandRunner
}

// NewLibreOfficeTool cria um wrapper para o binario soffice.
func NewLibreOfficeTool(runner CommandRunner) *LibreOfficeTool {
	return &LibreOfficeTool{runner: ensureRunner(runner)}
}

// ConvertTo converte inputPath para pdf, docx ou xlsx gravando o resultado em outDir.
func (l *LibreOfficeTool) ConvertTo(ctx context.Context, inputPath, targetFormat, outDir string) (RunResult, error) {
	if strings.TrimSpace(inputPath) == "" {
		return RunResult{}, fmt.Errorf("%w: inputPath is required", ErrInvalidInput)
	}
	if strings.TrimSpace(outDir) == "" {
		return RunResult{}, fmt.Errorf("%w: outDir is required", ErrInvalidInput)
	}
	switch targetFormat {
	case "pdf", "docx", "xlsx":
	default:
		return RunResult{}, fmt.Errorf("%w: unsupported targetFormat %q (allowed: pdf, docx, xlsx)", ErrInvalidInput, targetFormat)
	}

	if err := ensureBinary(l.runner, "soffice", "soffice"); err != nil {
		return RunResult{}, err
	}

	return l.runner.Run(ctx, RunRequest{
		Binary: "soffice",
		Args:   []string{"--headless", "--convert-to", targetFormat, "--outdir", outDir, inputPath},
	})
}

// PandocTool encapsula conversoes de documentos via pandoc.
type PandocTool struct {
	runner CommandRunner
}

// NewPandocTool cria um wrapper para o binario pandoc.
func NewPandocTool(runner CommandRunner) *PandocTool {
	return &PandocTool{runner: ensureRunner(runner)}
}

// Convert converte inputPath de fromFormat (opcional) para toFormat gravando em outputPath.
func (p *PandocTool) Convert(ctx context.Context, inputPath, fromFormat, toFormat, outputPath string) (RunResult, error) {
	if strings.TrimSpace(inputPath) == "" || strings.TrimSpace(toFormat) == "" || strings.TrimSpace(outputPath) == "" {
		return RunResult{}, fmt.Errorf("%w: inputPath, toFormat and outputPath are required", ErrInvalidInput)
	}

	if err := ensureBinary(p.runner, "pandoc", "pandoc"); err != nil {
		return RunResult{}, err
	}

	args := []string{inputPath}
	if strings.TrimSpace(fromFormat) != "" {
		args = append(args, "-f", fromFormat)
	}
	args = append(args, "-t", toFormat, "-o", outputPath)

	return p.runner.Run(ctx, RunRequest{
		Binary: "pandoc",
		Args:   args,
	})
}

// GhostscriptTool encapsula compressao e mesclagem de PDFs via gs.
type GhostscriptTool struct {
	runner CommandRunner
}

// NewGhostscriptTool cria um wrapper para o binario gs.
func NewGhostscriptTool(runner CommandRunner) *GhostscriptTool {
	return &GhostscriptTool{runner: ensureRunner(runner)}
}

// CompressPDF comprime inputPath para outputPath usando quality (screen, ebook, printer ou prepress).
func (g *GhostscriptTool) CompressPDF(ctx context.Context, inputPath, outputPath, quality string) (RunResult, error) {
	if strings.TrimSpace(inputPath) == "" || strings.TrimSpace(outputPath) == "" {
		return RunResult{}, fmt.Errorf("%w: inputPath and outputPath are required", ErrInvalidInput)
	}
	if quality == "" {
		quality = "ebook"
	}
	switch quality {
	case "screen", "ebook", "printer", "prepress":
	default:
		return RunResult{}, fmt.Errorf("%w: unsupported quality %q (allowed: screen, ebook, printer, prepress)", ErrInvalidInput, quality)
	}

	if err := ensureBinary(g.runner, "gs", "gs"); err != nil {
		return RunResult{}, err
	}

	return g.runner.Run(ctx, RunRequest{
		Binary: "gs",
		Args: []string{
			"-sDEVICE=pdfwrite",
			"-dCompatibilityLevel=1.4",
			"-dPDFSETTINGS=/" + quality,
			"-dNOPAUSE",
			"-dQUIET",
			"-dBATCH",
			"-sOutputFile=" + outputPath,
			inputPath,
		},
	})
}

// MergePDFs mescla dois ou mais PDFs em outputPath.
func (g *GhostscriptTool) MergePDFs(ctx context.Context, inputs []string, outputPath string) (RunResult, error) {
	if len(inputs) < 2 || strings.TrimSpace(outputPath) == "" {
		return RunResult{}, fmt.Errorf("%w: at least two inputs and outputPath are required", ErrInvalidInput)
	}
	for _, in := range inputs {
		if strings.TrimSpace(in) == "" {
			return RunResult{}, fmt.Errorf("%w: empty input path in inputs", ErrInvalidInput)
		}
	}

	if err := ensureBinary(g.runner, "gs", "gs"); err != nil {
		return RunResult{}, err
	}

	args := make([]string, 0, 5+len(inputs))
	args = append(args,
		"-dBATCH",
		"-dNOPAUSE",
		"-q",
		"-sDEVICE=pdfwrite",
		"-sOutputFile="+outputPath,
	)
	args = append(args, inputs...)

	return g.runner.Run(ctx, RunRequest{
		Binary: "gs",
		Args:   args,
	})
}

// PopplerTool encapsula extracao de texto e metadados de PDFs via pdftotext e pdfinfo.
type PopplerTool struct {
	runner CommandRunner
}

// NewPopplerTool cria um wrapper para os binarios pdftotext e pdfinfo.
func NewPopplerTool(runner CommandRunner) *PopplerTool {
	return &PopplerTool{runner: ensureRunner(runner)}
}

// ExtractText extrai o texto completo de pdfPath usando pdftotext.
func (p *PopplerTool) ExtractText(ctx context.Context, pdfPath string) (string, error) {
	if strings.TrimSpace(pdfPath) == "" {
		return "", fmt.Errorf("%w: pdfPath is required", ErrInvalidInput)
	}
	if err := ensureBinary(p.runner, "pdftotext", "pdftotext"); err != nil {
		return "", err
	}

	res, err := p.runner.Run(ctx, RunRequest{
		Binary: "pdftotext",
		Args:   []string{pdfPath, "-"},
	})
	if err != nil {
		return "", err
	}
	return string(res.Stdout), nil
}

// Info extrai os metadados chave/valor de pdfPath usando pdfinfo.
func (p *PopplerTool) Info(ctx context.Context, pdfPath string) (map[string]string, error) {
	if strings.TrimSpace(pdfPath) == "" {
		return nil, fmt.Errorf("%w: pdfPath is required", ErrInvalidInput)
	}
	if err := ensureBinary(p.runner, "pdfinfo", "pdfinfo"); err != nil {
		return nil, err
	}

	res, err := p.runner.Run(ctx, RunRequest{
		Binary: "pdfinfo",
		Args:   []string{pdfPath},
	})
	if err != nil {
		return nil, err
	}

	info := make(map[string]string)
	for _, line := range strings.Split(string(res.Stdout), "\n") {
		key, val, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		val = strings.TrimSpace(val)
		if key != "" {
			info[key] = val
		}
	}
	return info, nil
}

// ImageOptTool encapsula conversao de imagens para WebP e AVIF via cwebp e avifenc.
type ImageOptTool struct {
	runner CommandRunner
}

// NewImageOptTool cria um wrapper para cwebp e avifenc.
func NewImageOptTool(runner CommandRunner) *ImageOptTool {
	return &ImageOptTool{runner: ensureRunner(runner)}
}

// ToWebP converte inputPath para WebP em outputPath com qualidade entre 1 e 100 (0 usa 80).
func (i *ImageOptTool) ToWebP(ctx context.Context, inputPath, outputPath string, quality int) (RunResult, error) {
	if strings.TrimSpace(inputPath) == "" || strings.TrimSpace(outputPath) == "" {
		return RunResult{}, fmt.Errorf("%w: inputPath and outputPath are required", ErrInvalidInput)
	}
	if quality == 0 {
		quality = 80
	}
	if quality < 1 || quality > 100 {
		return RunResult{}, fmt.Errorf("%w: quality must be between 1 and 100", ErrInvalidInput)
	}

	if err := ensureBinary(i.runner, "cwebp", "cwebp"); err != nil {
		return RunResult{}, err
	}

	return i.runner.Run(ctx, RunRequest{
		Binary: "cwebp",
		Args:   []string{"-q", strconv.Itoa(quality), inputPath, "-o", outputPath},
	})
}

// ToAVIF converte inputPath para AVIF em outputPath com qualidade entre 1 e 100 (0 usa 60).
func (i *ImageOptTool) ToAVIF(ctx context.Context, inputPath, outputPath string, quality int) (RunResult, error) {
	if strings.TrimSpace(inputPath) == "" || strings.TrimSpace(outputPath) == "" {
		return RunResult{}, fmt.Errorf("%w: inputPath and outputPath are required", ErrInvalidInput)
	}
	if quality == 0 {
		quality = 60
	}
	if quality < 1 || quality > 100 {
		return RunResult{}, fmt.Errorf("%w: quality must be between 1 and 100", ErrInvalidInput)
	}

	if err := ensureBinary(i.runner, "avifenc", "avifenc"); err != nil {
		return RunResult{}, err
	}

	return i.runner.Run(ctx, RunRequest{
		Binary: "avifenc",
		Args:   []string{"-q", strconv.Itoa(quality), inputPath, outputPath},
	})
}
