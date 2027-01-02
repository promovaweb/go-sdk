package media

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"
)

// MediaMetadata consolida informações de vídeo e áudio retornadas pelo ffprobe.
type MediaMetadata struct {
	FormatName string
	Duration   float64
	Size       int64
	BitRate    int64
	Width      int
	Height     int
	VideoCodec string
	AudioCodec string
	SampleRate int
	Channels   int
}

type ffprobeOutput struct {
	Format struct {
		FormatName string `json:"format_name"`
		Duration   string `json:"duration"`
		Size       string `json:"size"`
		BitRate    string `json:"bit_rate"`
	} `json:"format"`
	Streams []struct {
		CodecType  string `json:"codec_type"`
		CodecName  string `json:"codec_name"`
		Width      int    `json:"width"`
		Height     int    `json:"height"`
		SampleRate string `json:"sample_rate"`
		Channels   int    `json:"channels"`
	} `json:"streams"`
}

func runProbe(ctx context.Context, runner CommandRunner, path string) (MediaMetadata, error) {
	if path == "" {
		return MediaMetadata{}, ErrInvalidInput
	}
	out, err := runner.Run(ctx, "ffprobe",
		"-v", "quiet",
		"-print_format", "json",
		"-show_format",
		"-show_streams",
		path,
	)
	if err != nil {
		return MediaMetadata{}, err
	}

	var parsed ffprobeOutput
	if err := json.Unmarshal(out, &parsed); err != nil {
		return MediaMetadata{}, fmt.Errorf("%w: invalid ffprobe json: %v", ErrCommandFailed, err)
	}

	meta := MediaMetadata{
		FormatName: parsed.Format.FormatName,
	}
	if v, err := strconv.ParseFloat(parsed.Format.Duration, 64); err == nil {
		meta.Duration = v
	}
	if v, err := strconv.ParseInt(parsed.Format.Size, 10, 64); err == nil {
		meta.Size = v
	}
	if v, err := strconv.ParseInt(parsed.Format.BitRate, 10, 64); err == nil {
		meta.BitRate = v
	}

	for _, s := range parsed.Streams {
		switch s.CodecType {
		case "video":
			if meta.VideoCodec == "" {
				meta.VideoCodec = s.CodecName
				meta.Width = s.Width
				meta.Height = s.Height
			}
		case "audio":
			if meta.AudioCodec == "" {
				meta.AudioCodec = s.CodecName
				meta.Channels = s.Channels
				if sr, err := strconv.Atoi(s.SampleRate); err == nil {
					meta.SampleRate = sr
				}
			}
		}
	}

	return meta, nil
}

func formatSeconds(d time.Duration) string {
	return strconv.FormatFloat(d.Seconds(), 'f', 3, 64)
}

// TranscodeOptions define parâmetros de transcodificação de vídeo via ffmpeg.
type TranscodeOptions struct {
	VideoCodec string
	AudioCodec string
	Width      int
	Height     int
	CRF        int
	BitRate    string
	Preset     string
}

// VideoProcessor encapsula operações de vídeo sobre ffmpeg e ffprobe.
type VideoProcessor struct {
	runner CommandRunner
}

// NewVideoProcessor cria um VideoProcessor usando o runner fornecido (ou ExecRunner se nil).
func NewVideoProcessor(runner CommandRunner) *VideoProcessor {
	if runner == nil {
		runner = ExecRunner{}
	}
	return &VideoProcessor{runner: runner}
}

// Probe inspeciona metadados de um arquivo de vídeo via ffprobe.
func (p *VideoProcessor) Probe(ctx context.Context, path string) (MediaMetadata, error) {
	return runProbe(ctx, p.runner, path)
}

// Trim recorta um trecho de vídeo a partir de start com a duração informada.
func (p *VideoProcessor) Trim(ctx context.Context, in, out string, start, duration time.Duration) error {
	if in == "" || out == "" || start < 0 || duration <= 0 {
		return ErrInvalidInput
	}
	_, err := p.runner.Run(ctx, "ffmpeg",
		"-y",
		"-ss", formatSeconds(start),
		"-i", in,
		"-t", formatSeconds(duration),
		"-c", "copy",
		out,
	)
	return err
}

// ExtractFrame extrai um único quadro (frame) do vídeo no instante at.
func (p *VideoProcessor) ExtractFrame(ctx context.Context, in, out string, at time.Duration) error {
	if in == "" || out == "" || at < 0 {
		return ErrInvalidInput
	}
	_, err := p.runner.Run(ctx, "ffmpeg",
		"-y",
		"-ss", formatSeconds(at),
		"-i", in,
		"-frames:v", "1",
		out,
	)
	return err
}

// Transcode recodifica um vídeo aplicando codecs, escala, CRF, bitrate e preset.
func (p *VideoProcessor) Transcode(ctx context.Context, in, out string, opts TranscodeOptions) error {
	if in == "" || out == "" {
		return ErrInvalidInput
	}
	args := []string{"-y", "-i", in}
	if opts.VideoCodec != "" {
		args = append(args, "-c:v", opts.VideoCodec)
	}
	if opts.AudioCodec != "" {
		args = append(args, "-c:a", opts.AudioCodec)
	}
	if opts.Width > 0 && opts.Height > 0 {
		args = append(args, "-vf", fmt.Sprintf("scale=%d:%d", opts.Width, opts.Height))
	}
	if opts.CRF > 0 {
		args = append(args, "-crf", strconv.Itoa(opts.CRF))
	}
	if opts.BitRate != "" {
		args = append(args, "-b:v", opts.BitRate)
	}
	if opts.Preset != "" {
		args = append(args, "-preset", opts.Preset)
	}
	args = append(args, out)
	_, err := p.runner.Run(ctx, "ffmpeg", args...)
	return err
}

// ExtractAudio extrai a trilha de áudio de um vídeo para o formato desejado.
func (p *VideoProcessor) ExtractAudio(ctx context.Context, in, out, format string) error {
	if in == "" || out == "" {
		return ErrInvalidInput
	}
	args := []string{"-y", "-i", in, "-vn"}
	if format != "" {
		args = append(args, "-f", format)
	}
	args = append(args, out)
	_, err := p.runner.Run(ctx, "ffmpeg", args...)
	return err
}

// AudioConvertOptions define parâmetros de conversão de áudio via ffmpeg.
type AudioConvertOptions struct {
	Format     string
	SampleRate int
	Channels   int
	BitRate    string
}

// AudioProcessor encapsula operações de áudio sobre ffmpeg e ffprobe.
type AudioProcessor struct {
	runner CommandRunner
}

// NewAudioProcessor cria um AudioProcessor usando o runner fornecido (ou ExecRunner se nil).
func NewAudioProcessor(runner CommandRunner) *AudioProcessor {
	if runner == nil {
		runner = ExecRunner{}
	}
	return &AudioProcessor{runner: runner}
}

// Probe inspeciona metadados de um arquivo de áudio via ffprobe.
func (p *AudioProcessor) Probe(ctx context.Context, path string) (MediaMetadata, error) {
	return runProbe(ctx, p.runner, path)
}

// Trim recorta um trecho de áudio a partir de start com a duração informada.
func (p *AudioProcessor) Trim(ctx context.Context, in, out string, start, duration time.Duration) error {
	if in == "" || out == "" || start < 0 || duration <= 0 {
		return ErrInvalidInput
	}
	_, err := p.runner.Run(ctx, "ffmpeg",
		"-y",
		"-ss", formatSeconds(start),
		"-i", in,
		"-t", formatSeconds(duration),
		"-c", "copy",
		out,
	)
	return err
}

// Convert converte um arquivo de áudio aplicando formato, taxa de amostragem, canais e bitrate.
func (p *AudioProcessor) Convert(ctx context.Context, in, out string, opts AudioConvertOptions) error {
	if in == "" || out == "" {
		return ErrInvalidInput
	}
	args := []string{"-y", "-i", in}
	if opts.SampleRate > 0 {
		args = append(args, "-ar", strconv.Itoa(opts.SampleRate))
	}
	if opts.Channels > 0 {
		args = append(args, "-ac", strconv.Itoa(opts.Channels))
	}
	if opts.BitRate != "" {
		args = append(args, "-b:a", opts.BitRate)
	}
	if opts.Format != "" {
		args = append(args, "-f", opts.Format)
	}
	args = append(args, out)
	_, err := p.runner.Run(ctx, "ffmpeg", args...)
	return err
}

// Normalize aplica normalização de volume (loudnorm) em um arquivo de áudio.
func (p *AudioProcessor) Normalize(ctx context.Context, in, out string) error {
	if in == "" || out == "" {
		return ErrInvalidInput
	}
	_, err := p.runner.Run(ctx, "ffmpeg",
		"-y",
		"-i", in,
		"-af", "loudnorm",
		out,
	)
	return err
}

// ImageConvertOptions define parâmetros de conversão avançada de imagem via ImageMagick (magick).
type ImageConvertOptions struct {
	Format  string
	Quality int
	Width   int
	Height  int
	Density int
}

// ImageMagickProcessor encapsula conversão avançada (WebP, AVIF, rasterização de PDF/SVG) via magick.
type ImageMagickProcessor struct {
	runner CommandRunner
}

// NewImageMagickProcessor cria um ImageMagickProcessor usando o runner fornecido (ou ExecRunner se nil).
func NewImageMagickProcessor(runner CommandRunner) *ImageMagickProcessor {
	if runner == nil {
		runner = ExecRunner{}
	}
	return &ImageMagickProcessor{runner: runner}
}

// Convert converte ou rasteriza imagens usando o binário magick.
func (p *ImageMagickProcessor) Convert(ctx context.Context, in, out string, opts ImageConvertOptions) error {
	if in == "" || out == "" {
		return ErrInvalidInput
	}
	var args []string
	if opts.Density > 0 {
		args = append(args, "-density", strconv.Itoa(opts.Density))
	}
	args = append(args, in)
	if opts.Width > 0 && opts.Height > 0 {
		args = append(args, "-resize", fmt.Sprintf("%dx%d", opts.Width, opts.Height))
	}
	if opts.Quality > 0 {
		args = append(args, "-quality", strconv.Itoa(opts.Quality))
	}
	target := out
	if opts.Format != "" {
		target = opts.Format + ":" + out
	}
	args = append(args, target)
	_, err := p.runner.Run(ctx, "magick", args...)
	return err
}
