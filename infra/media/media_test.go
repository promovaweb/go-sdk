package media_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"image"
	"image/color"
	"image/gif"
	"os/exec"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/infra/media"
)

func makeTestRGBA(w, h int, c color.RGBA) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			img.SetRGBA(x, y, c)
		}
	}
	return img
}

func TestInspectMagicBytesAndMetadata(t *testing.T) {
	t.Parallel()

	pngBytes, err := media.EncodePNG(makeTestRGBA(32, 16, color.RGBA{R: 10, G: 20, B: 30, A: 255}))
	if err != nil {
		t.Fatalf("EncodePNG failed: %v", err)
	}

	jpegBytes, err := media.EncodeJPEG(makeTestRGBA(24, 12, color.RGBA{R: 200, G: 100, B: 50, A: 255}), 90)
	if err != nil {
		t.Fatalf("EncodeJPEG failed: %v", err)
	}

	var gifBuf bytes.Buffer
	paletted := image.NewPaletted(image.Rect(0, 0, 10, 8), color.Palette{color.Black, color.White})
	if err := gif.Encode(&gifBuf, paletted, nil); err != nil {
		t.Fatalf("gif.Encode failed: %v", err)
	}

	tests := []struct {
		name      string
		data      []byte
		wantMIME  string
		wantExt   string
		wantW     int
		wantH     int
		wantError error
	}{
		{
			name:     "PNG com dimensoes",
			data:     pngBytes,
			wantMIME: "image/png",
			wantExt:  ".png",
			wantW:    32,
			wantH:    16,
		},
		{
			name:     "JPEG com dimensoes",
			data:     jpegBytes,
			wantMIME: "image/jpeg",
			wantExt:  ".jpg",
			wantW:    24,
			wantH:    12,
		},
		{
			name:     "GIF com dimensoes",
			data:     gifBuf.Bytes(),
			wantMIME: "image/gif",
			wantExt:  ".gif",
			wantW:    10,
			wantH:    8,
		},
		{
			name:     "WebP magic bytes",
			data:     []byte("RIFF\x24\x00\x00\x00WEBPVP8 "),
			wantMIME: "image/webp",
			wantExt:  ".webp",
		},
		{
			name:     "SVG direto",
			data:     []byte(`  <svg xmlns="http://www.w3.org/2000/svg" width="10" height="10"></svg>`),
			wantMIME: "image/svg+xml",
			wantExt:  ".svg",
		},
		{
			name:     "SVG com cabecalho XML",
			data:     []byte(`<?xml version="1.0" encoding="UTF-8"?><svg width="5" height="5"></svg>`),
			wantMIME: "image/svg+xml",
			wantExt:  ".svg",
		},
		{
			name:     "PDF magic bytes",
			data:     []byte("%PDF-1.7\n%sample"),
			wantMIME: "application/pdf",
			wantExt:  ".pdf",
		},
		{
			name:     "MP3 ID3",
			data:     []byte("ID3\x03\x00\x00\x00\x00\x00\x00"),
			wantMIME: "audio/mpeg",
			wantExt:  ".mp3",
		},
		{
			name:     "MP3 MPEG sync",
			data:     []byte{0xFF, 0xFB, 0x90, 0x64},
			wantMIME: "audio/mpeg",
			wantExt:  ".mp3",
		},
		{
			name:     "WAV magic bytes",
			data:     []byte("RIFF\x24\x00\x00\x00WAVEfmt "),
			wantMIME: "audio/wav",
			wantExt:  ".wav",
		},
		{
			name:     "MP4 ftyp",
			data:     []byte{0x00, 0x00, 0x00, 0x18, 'f', 't', 'y', 'p', 'i', 's', 'o', 'm'},
			wantMIME: "video/mp4",
			wantExt:  ".mp4",
		},
		{
			name:      "vazio",
			data:      nil,
			wantError: media.ErrEmptyData,
		},
		{
			name:      "formato desconhecido",
			data:      []byte("conteudo aleatorio nao suportado"),
			wantError: media.ErrUnsupportedFormat,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			info, err := media.Inspect(tc.data)
			if tc.wantError != nil {
				if !errors.Is(err, tc.wantError) {
					t.Fatalf("Inspect() err = %v, want %v", err, tc.wantError)
				}
				return
			}
			if err != nil {
				t.Fatalf("Inspect() unexpected err: %v", err)
			}

			sum := sha256.Sum256(tc.data)
			wantHash := hex.EncodeToString(sum[:])

			if info.MIME != tc.wantMIME {
				t.Errorf("MIME = %q, want %q", info.MIME, tc.wantMIME)
			}
			if info.Extension != tc.wantExt {
				t.Errorf("Extension = %q, want %q", info.Extension, tc.wantExt)
			}
			if info.Size != int64(len(tc.data)) {
				t.Errorf("Size = %d, want %d", info.Size, len(tc.data))
			}
			if info.SHA256 != wantHash {
				t.Errorf("SHA256 = %q, want %q", info.SHA256, wantHash)
			}
			if info.Width != tc.wantW || info.Height != tc.wantH {
				t.Errorf("Dimensions = %dx%d, want %dx%d", info.Width, info.Height, tc.wantW, tc.wantH)
			}
		})
	}
}

func TestSanitizeFilename(t *testing.T) {
	t.Parallel()

	tests := []struct {
		in   string
		want string
	}{
		{in: "../../etc/passwd", want: "passwd"},
		{in: `C:\Users\luiz\Minha Foto (Final)!!.png`, want: "Minha_Foto_Final.png"},
		{in: "relatorio\x00..2027.pdf", want: "relatorio.2027.pdf"},
		{in: "   ...   ", want: "file"},
		{in: "", want: "file"},
		{in: "video-aula_01.mp4", want: "video-aula_01.mp4"},
	}

	for _, tc := range tests {
		if got := media.SanitizeFilename(tc.in); got != tc.want {
			t.Errorf("SanitizeFilename(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestNativeImageEditing(t *testing.T) {
	t.Parallel()

	// Imagem 4x2 com pixels distintos para validar rotação e espelhamento.
	src := image.NewRGBA(image.Rect(0, 0, 4, 2))
	red := color.RGBA{R: 255, G: 0, B: 0, A: 255}
	green := color.RGBA{R: 0, G: 255, B: 0, A: 255}
	blue := color.RGBA{R: 0, G: 0, B: 255, A: 255}
	white := color.RGBA{R: 255, G: 255, B: 255, A: 255}
	src.SetRGBA(0, 0, red)
	src.SetRGBA(3, 0, green)
	src.SetRGBA(0, 1, blue)
	src.SetRGBA(3, 1, white)

	// EncodePNG + DecodeImage round-trip
	pngData, err := media.EncodePNG(src)
	if err != nil {
		t.Fatalf("EncodePNG: %v", err)
	}
	decoded, format, err := media.DecodeImage(bytes.NewReader(pngData))
	if err != nil || format != "png" {
		t.Fatalf("DecodeImage(png) = (%v, %q, %v)", decoded, format, err)
	}

	// EncodeJPEG + DecodeImage round-trip
	jpegData, err := media.EncodeJPEG(src, 80)
	if err != nil {
		t.Fatalf("EncodeJPEG: %v", err)
	}
	_, jFormat, err := media.DecodeImage(bytes.NewReader(jpegData))
	if err != nil || jFormat != "jpeg" {
		t.Fatalf("DecodeImage(jpeg) = (%q, %v)", jFormat, err)
	}

	// Resize
	resized, err := media.Resize(src, 8, 4)
	if err != nil {
		t.Fatalf("Resize: %v", err)
	}
	if resized.Bounds().Dx() != 8 || resized.Bounds().Dy() != 4 {
		t.Fatalf("Resize bounds = %v, want 8x4", resized.Bounds())
	}

	// Fit (mantém proporção 2:1 dentro de 100x20 -> 40x20)
	big := makeTestRGBA(200, 100, red)
	fitted, err := media.Fit(big, 100, 20)
	if err != nil {
		t.Fatalf("Fit: %v", err)
	}
	if fitted.Bounds().Dx() != 40 || fitted.Bounds().Dy() != 20 {
		t.Fatalf("Fit bounds = %v, want 40x20", fitted.Bounds())
	}

	// Thumbnail (quadrado 16x16)
	thumb, err := media.Thumbnail(big, 16)
	if err != nil {
		t.Fatalf("Thumbnail: %v", err)
	}
	if thumb.Bounds().Dx() != 16 || thumb.Bounds().Dy() != 16 {
		t.Fatalf("Thumbnail bounds = %v, want 16x16", thumb.Bounds())
	}

	// Crop
	cropped, err := media.Crop(src, image.Rect(1, 0, 4, 2))
	if err != nil {
		t.Fatalf("Crop: %v", err)
	}
	if cropped.Bounds().Dx() != 3 || cropped.Bounds().Dy() != 2 {
		t.Fatalf("Crop bounds = %v, want 3x2", cropped.Bounds())
	}

	// Rotate90: (0,0) red -> (srcH-1-0, 0) = (1, 0)
	rotated, err := media.Rotate90(src)
	if err != nil {
		t.Fatalf("Rotate90: %v", err)
	}
	if rotated.Bounds().Dx() != 2 || rotated.Bounds().Dy() != 4 {
		t.Fatalf("Rotate90 bounds = %v, want 2x4", rotated.Bounds())
	}
	if got := color.RGBAModel.Convert(rotated.At(1, 0)).(color.RGBA); got != red {
		t.Fatalf("Rotate90 pixel (1,0) = %v, want %v", got, red)
	}

	// FlipHorizontal: (0,0) red -> (3,0)
	flipped, err := media.FlipHorizontal(src)
	if err != nil {
		t.Fatalf("FlipHorizontal: %v", err)
	}
	if got := color.RGBAModel.Convert(flipped.At(3, 0)).(color.RGBA); got != red {
		t.Fatalf("FlipHorizontal pixel (3,0) = %v, want %v", got, red)
	}
	if got := color.RGBAModel.Convert(flipped.At(0, 0)).(color.RGBA); got != green {
		t.Fatalf("FlipHorizontal pixel (0,0) = %v, want %v", got, green)
	}

	// Overlay com marca d'água no canto inferior direito
	base := makeTestRGBA(10, 10, color.RGBA{R: 0, G: 0, B: 0, A: 255})
	wm := makeTestRGBA(2, 2, color.RGBA{R: 255, G: 0, B: 0, A: 255})
	overlaid, err := media.Overlay(base, wm, media.PositionBottomRight)
	if err != nil {
		t.Fatalf("Overlay: %v", err)
	}
	if got := color.RGBAModel.Convert(overlaid.At(9, 9)).(color.RGBA); got != red {
		t.Fatalf("Overlay pixel (9,9) = %v, want %v", got, red)
	}
	if got := color.RGBAModel.Convert(overlaid.At(0, 0)).(color.RGBA); got != (color.RGBA{A: 255}) {
		t.Fatalf("Overlay pixel (0,0) = %v, want black", got)
	}
}

func TestVideoProcessorWithFakeRunner(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	probeJSON := `{
		"format": {
			"format_name": "mov,mp4,m4a,3gp,3g2,mj2",
			"duration": "12.500",
			"size": "1048576",
			"bit_rate": "671088"
		},
		"streams": [
			{"codec_type": "video", "codec_name": "h264", "width": 1920, "height": 1080},
			{"codec_type": "audio", "codec_name": "aac", "sample_rate": "48000", "channels": 2}
		]
	}`

	runner := &media.FakeRunner{Output: []byte(probeJSON)}
	vp := media.NewVideoProcessor(runner)

	meta, err := vp.Probe(ctx, "input.mp4")
	if err != nil {
		t.Fatalf("Probe: %v", err)
	}
	if meta.VideoCodec != "h264" || meta.Width != 1920 || meta.Height != 1080 || meta.AudioCodec != "aac" || meta.SampleRate != 48000 || meta.Channels != 2 || meta.Duration != 12.5 {
		t.Fatalf("unexpected metadata: %+v", meta)
	}

	if err := vp.Trim(ctx, "in.mp4", "out.mp4", 2*time.Second, 5*time.Second); err != nil {
		t.Fatalf("Trim: %v", err)
	}
	if err := vp.ExtractFrame(ctx, "in.mp4", "thumb.jpg", 1500*time.Millisecond); err != nil {
		t.Fatalf("ExtractFrame: %v", err)
	}
	if err := vp.Transcode(ctx, "in.mp4", "hd.mp4", media.TranscodeOptions{
		VideoCodec: "libx264",
		AudioCodec: "aac",
		Width:      1280,
		Height:     720,
		CRF:        23,
		BitRate:    "2M",
		Preset:     "fast",
	}); err != nil {
		t.Fatalf("Transcode: %v", err)
	}
	if err := vp.ExtractAudio(ctx, "in.mp4", "audio.mp3", "mp3"); err != nil {
		t.Fatalf("ExtractAudio: %v", err)
	}

	calls := runner.Calls()
	if len(calls) != 5 {
		t.Fatalf("got %d calls, want 5", len(calls))
	}

	wantCalls := []media.RecordedCommand{
		{
			Name: "ffprobe",
			Args: []string{"-v", "quiet", "-print_format", "json", "-show_format", "-show_streams", "input.mp4"},
		},
		{
			Name: "ffmpeg",
			Args: []string{"-y", "-ss", "2.000", "-i", "in.mp4", "-t", "5.000", "-c", "copy", "out.mp4"},
		},
		{
			Name: "ffmpeg",
			Args: []string{"-y", "-ss", "1.500", "-i", "in.mp4", "-frames:v", "1", "thumb.jpg"},
		},
		{
			Name: "ffmpeg",
			Args: []string{"-y", "-i", "in.mp4", "-c:v", "libx264", "-c:a", "aac", "-vf", "scale=1280:720", "-crf", "23", "-b:v", "2M", "-preset", "fast", "hd.mp4"},
		},
		{
			Name: "ffmpeg",
			Args: []string{"-y", "-i", "in.mp4", "-vn", "-f", "mp3", "audio.mp3"},
		},
	}

	for i, want := range wantCalls {
		if calls[i].Name != want.Name || !reflect.DeepEqual(calls[i].Args, want.Args) {
			t.Errorf("call[%d] = %+v, want %+v", i, calls[i], want)
		}
	}
}

func TestAudioAndImageMagickProcessorsWithFakeRunner(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	runner := &media.FakeRunner{
		Output: []byte(`{"format":{"format_name":"mp3","duration":"3.0"},"streams":[{"codec_type":"audio","codec_name":"mp3","sample_rate":"44100","channels":2}]}`),
	}

	ap := media.NewAudioProcessor(runner)
	meta, err := ap.Probe(ctx, "voice.mp3")
	if err != nil {
		t.Fatalf("AudioProcessor.Probe: %v", err)
	}
	if meta.AudioCodec != "mp3" || meta.SampleRate != 44100 || meta.Channels != 2 {
		t.Fatalf("unexpected audio metadata: %+v", meta)
	}

	if err := ap.Trim(ctx, "voice.mp3", "clip.mp3", time.Second, 2*time.Second); err != nil {
		t.Fatalf("AudioProcessor.Trim: %v", err)
	}
	if err := ap.Convert(ctx, "voice.mp3", "whisper.wav", media.AudioConvertOptions{
		Format:     "wav",
		SampleRate: 16000,
		Channels:   1,
		BitRate:    "64k",
	}); err != nil {
		t.Fatalf("AudioProcessor.Convert: %v", err)
	}
	if err := ap.Normalize(ctx, "voice.mp3", "norm.mp3"); err != nil {
		t.Fatalf("AudioProcessor.Normalize: %v", err)
	}

	im := media.NewImageMagickProcessor(runner)
	if err := im.Convert(ctx, "doc.pdf[0]", "page1.webp", media.ImageConvertOptions{
		Format:  "webp",
		Quality: 82,
		Width:   1200,
		Height:  1600,
		Density: 150,
	}); err != nil {
		t.Fatalf("ImageMagickProcessor.Convert: %v", err)
	}

	calls := runner.Calls()
	if len(calls) != 5 {
		t.Fatalf("got %d calls, want 5", len(calls))
	}

	wantCalls := []media.RecordedCommand{
		{
			Name: "ffprobe",
			Args: []string{"-v", "quiet", "-print_format", "json", "-show_format", "-show_streams", "voice.mp3"},
		},
		{
			Name: "ffmpeg",
			Args: []string{"-y", "-ss", "1.000", "-i", "voice.mp3", "-t", "2.000", "-c", "copy", "clip.mp3"},
		},
		{
			Name: "ffmpeg",
			Args: []string{"-y", "-i", "voice.mp3", "-ar", "16000", "-ac", "1", "-b:a", "64k", "-f", "wav", "whisper.wav"},
		},
		{
			Name: "ffmpeg",
			Args: []string{"-y", "-i", "voice.mp3", "-af", "loudnorm", "norm.mp3"},
		},
		{
			Name: "magick",
			Args: []string{"-density", "150", "doc.pdf[0]", "-resize", "1200x1600", "-quality", "82", "webp:page1.webp"},
		},
	}

	for i, want := range wantCalls {
		if calls[i].Name != want.Name || !reflect.DeepEqual(calls[i].Args, want.Args) {
			t.Errorf("call[%d] = %+v, want %+v", i, calls[i], want)
		}
	}
}

func TestCheckDependenciesAndRaceSafety(t *testing.T) {
	t.Parallel()

	fakeLookPath := func(bin string) (string, error) {
		switch bin {
		case "ffmpeg":
			return "/usr/bin/ffmpeg", nil
		case "ffprobe":
			return "/usr/bin/ffprobe", nil
		default:
			return "", exec.ErrNotFound
		}
	}

	deps := media.CheckDependencies(fakeLookPath)
	if len(deps) != 3 {
		t.Fatalf("len(deps) = %d, want 3", len(deps))
	}

	if deps[0].Name != "ffmpeg" || !deps[0].Installed || deps[0].Path != "/usr/bin/ffmpeg" {
		t.Errorf("unexpected ffmpeg status: %+v", deps[0])
	}
	if deps[1].Name != "ffprobe" || !deps[1].Installed || deps[1].Path != "/usr/bin/ffprobe" {
		t.Errorf("unexpected ffprobe status: %+v", deps[1])
	}
	if deps[2].Name != "magick" || deps[2].Installed || deps[2].Path != "" {
		t.Errorf("unexpected magick status: %+v", deps[2])
	}
	for _, d := range deps {
		if d.InstallHints.DebianUbuntu == "" || d.InstallHints.Alpine == "" || d.InstallHints.MacOS == "" {
			t.Errorf("missing install hints for %s: %+v", d.Name, d.InstallHints)
		}
	}

	// Teste de concorrência no FakeRunner para validar -race.
	runner := &media.FakeRunner{}
	ap := media.NewAudioProcessor(runner)
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = ap.Normalize(context.Background(), "a.mp3", "b.mp3")
		}()
	}
	wg.Wait()
	if got := len(runner.Calls()); got != 8 {
		t.Fatalf("concurrent calls = %d, want 8", got)
	}
}
