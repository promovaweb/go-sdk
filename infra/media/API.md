# Referência Completa de API — `github.com/promovaweb/go-sdk/infra/media`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 15 tipo(s), 16 função(ões), 13 método(s), 0 constante(s), 6 variável(is)

## Pacote `media`

```go
import "github.com/promovaweb/go-sdk/infra/media"
```

### Variáveis e Erros

- `ErrBinaryNotFound`: ErrBinaryNotFound indica que um binário externo obrigatório (ffmpeg, ffprobe ou magick) não foi encontrado no PATH.
- `ErrCommandFailed`: ErrCommandFailed indica falha na execução de um comando externo.
- `ErrEmptyData`: ErrEmptyData indica que os bytes fornecidos estão vazios.
- `ErrInvalidDimensions`: ErrInvalidDimensions indica que as dimensões ou retângulo informados são inválidos.
- `ErrInvalidInput`: ErrInvalidInput indica que um parâmetro obrigatório (como imagem ou caminho) é inválido.
- `ErrUnsupportedFormat`: ErrUnsupportedFormat indica que o formato de mídia não foi reconhecido ou não é suportado.

### Funções

```go
func Crop(img image.Image, rect image.Rectangle) (image.Image, error)
```

- **Parâmetros:** `img image.Image`, `rect image.Rectangle`
- **Retornos:** `image.Image`, `error`

Crop recorta a imagem segundo o retângulo rect, normalizando a origem para (0, 0).

```go
func DecodeImage(r io.Reader) (image.Image, string, error)
```

- **Parâmetros:** `r io.Reader`
- **Retornos:** `image.Image`, `string`, `error`

DecodeImage decodifica uma imagem a partir de um io.Reader usando os codecs nativos do Go (PNG, JPEG, GIF).

```go
func EncodeJPEG(img image.Image, quality int) ([]byte, error)
```

- **Parâmetros:** `img image.Image`, `quality int`
- **Retornos:** `[]byte`, `error`

EncodeJPEG codifica a imagem em formato JPEG com qualidade entre 1 e 100 (padrão 85 se <= 0).

```go
func EncodePNG(img image.Image) ([]byte, error)
```

- **Parâmetros:** `img image.Image`
- **Retornos:** `[]byte`, `error`

EncodePNG codifica a imagem em formato PNG.

```go
func Fit(img image.Image, maxW, maxH int) (image.Image, error)
```

- **Parâmetros:** `img image.Image`, `maxW int`, `maxH int`
- **Retornos:** `image.Image`, `error`

Fit redimensiona a imagem proporcionalmente para caber dentro de maxW x maxH sem distorção.
Se a imagem já couber nos limites, retorna uma cópia com as dimensões originais.

```go
func FlipHorizontal(img image.Image) (image.Image, error)
```

- **Parâmetros:** `img image.Image`
- **Retornos:** `image.Image`, `error`

FlipHorizontal espelha a imagem horizontalmente.

```go
func Overlay(base, watermark image.Image, pos Position) (image.Image, error)
```

- **Parâmetros:** `base image.Image`, `watermark image.Image`, `pos Position`
- **Retornos:** `image.Image`, `error`

Overlay aplica watermark sobre base respeitando transparência alfa na posição indicada.

```go
func Resize(img image.Image, w, h int) (image.Image, error)
```

- **Parâmetros:** `img image.Image`, `w int`, `h int`
- **Retornos:** `image.Image`, `error`

Resize redimensiona a imagem para exatamente w x h pixels usando interpolação bilinear.

```go
func Rotate90(img image.Image) (image.Image, error)
```

- **Parâmetros:** `img image.Image`
- **Retornos:** `image.Image`, `error`

Rotate90 rotaciona a imagem em 90 graus no sentido horário.

```go
func SanitizeFilename(name string) string
```

- **Parâmetros:** `name string`
- **Retornos:** `string`

SanitizeFilename remove caminhos de diretório, caracteres de controle e símbolos
inseguros, devolvendo um nome de arquivo seguro para persistência e URLs.

```go
func Thumbnail(img image.Image, size int) (image.Image, error)
```

- **Parâmetros:** `img image.Image`, `size int`
- **Retornos:** `image.Image`, `error`

Thumbnail gera uma miniatura quadrada de size x size recortando o centro da imagem.

### Tipos

#### `type AudioConvertOptions` (struct)

```go
type AudioConvertOptions struct {
	Format     string
	SampleRate int
	Channels   int
	BitRate    string
}
```

AudioConvertOptions define parâmetros de conversão de áudio via ffmpeg.

**Campos:**

- `Format` (`string`)
- `SampleRate` (`int`)
- `Channels` (`int`)
- `BitRate` (`string`)

#### `type AudioProcessor` (struct)

```go
type AudioProcessor struct {
	runner CommandRunner
}
```

AudioProcessor encapsula operações de áudio sobre ffmpeg e ffprobe.

**Construtores:**

```go
func NewAudioProcessor(runner CommandRunner) *AudioProcessor
```

- **Parâmetros:** `runner CommandRunner`
- **Retornos:** `*AudioProcessor`

NewAudioProcessor cria um AudioProcessor usando o runner fornecido (ou ExecRunner se nil).

**Métodos:**

```go
func (p *AudioProcessor) Convert(ctx context.Context, in, out string, opts AudioConvertOptions) error
```

- **Parâmetros:** `ctx context.Context`, `in string`, `out string`, `opts AudioConvertOptions`
- **Retornos:** `error`

Convert converte um arquivo de áudio aplicando formato, taxa de amostragem, canais e bitrate.

```go
func (p *AudioProcessor) Normalize(ctx context.Context, in, out string) error
```

- **Parâmetros:** `ctx context.Context`, `in string`, `out string`
- **Retornos:** `error`

Normalize aplica normalização de volume (loudnorm) em um arquivo de áudio.

```go
func (p *AudioProcessor) Probe(ctx context.Context, path string) (MediaMetadata, error)
```

- **Parâmetros:** `ctx context.Context`, `path string`
- **Retornos:** `MediaMetadata`, `error`

Probe inspeciona metadados de um arquivo de áudio via ffprobe.

```go
func (p *AudioProcessor) Trim(ctx context.Context, in, out string, start, duration time.Duration) error
```

- **Parâmetros:** `ctx context.Context`, `in string`, `out string`, `start time.Duration`, `duration time.Duration`
- **Retornos:** `error`

Trim recorta um trecho de áudio a partir de start com a duração informada.

#### `type CommandRunner` (interface)

```go
type CommandRunner interface {
	Run(ctx context.Context, name string, args ...string) ([]byte, error)
}
```

CommandRunner abstrai a execução de binários externos do servidor (ffmpeg, ffprobe, magick).

**Métodos da interface:**

- `Run` (`func(ctx context.Context, name string, args ...string) ([]byte, error)`)

#### `type DependencyStatus` (struct)

```go
type DependencyStatus struct {
	Name         string
	Installed    bool
	Path         string
	Purpose      string
	InstallHints InstallHints
}
```

DependencyStatus informa a disponibilidade de um binário externo no servidor.

**Campos:**

- `Name` (`string`)
- `Installed` (`bool`)
- `Path` (`string`)
- `Purpose` (`string`)
- `InstallHints` (`InstallHints`)

**Construtores:**

```go
func CheckDependencies(lookPath func(string) (string, error)) []DependencyStatus
```

- **Parâmetros:** `lookPath func(string) (string, error)`
- **Retornos:** `[]DependencyStatus`

CheckDependencies verifica se ffmpeg, ffprobe e magick estão disponíveis no servidor.
Quando lookPath é nil, utiliza exec.LookPath.

#### `type ExecRunner` (struct)

```go
type ExecRunner struct{}
```

ExecRunner executa comandos reais no sistema operacional via os/exec.

**Métodos:**

```go
func (ExecRunner) Run(ctx context.Context, name string, args ...string) ([]byte, error)
```

- **Parâmetros:** `ctx context.Context`, `name string`, `args ...string`
- **Retornos:** `[]byte`, `error`

Run executa o binário informado com contexto e devolve stdout.

#### `type FakeRunner` (struct)

```go
type FakeRunner struct {
	mu      sync.Mutex
	calls   []RecordedCommand
	Output  []byte
	Err     error
	Handler func(ctx context.Context, name string, args ...string) ([]byte, error)
}
```

FakeRunner é uma implementação determinística de CommandRunner para testes 100% offline.

**Campos:**

- `Output` (`[]byte`)
- `Err` (`error`)
- `Handler` (`func(ctx context.Context, name string, args ...string) ([]byte, error)`)

**Métodos:**

```go
func (f *FakeRunner) Calls() []RecordedCommand
```

- **Retornos:** `[]RecordedCommand`

Calls devolve uma cópia de todas as chamadas registradas.

```go
func (f *FakeRunner) Run(ctx context.Context, name string, args ...string) ([]byte, error)
```

- **Parâmetros:** `ctx context.Context`, `name string`, `args ...string`
- **Retornos:** `[]byte`, `error`

Run registra a chamada e devolve a resposta configurada.

#### `type FileInfo` (struct)

```go
type FileInfo struct {
	MIME      string
	Extension string
	Size      int64
	SHA256    string
	Width     int
	Height    int
}
```

FileInfo descreve os metadados extraídos de um arquivo em memória via Go nativo.

**Campos:**

- `MIME` (`string`)
- `Extension` (`string`)
- `Size` (`int64`)
- `SHA256` (`string`)
- `Width` (`int`)
- `Height` (`int`)

**Construtores:**

```go
func Inspect(data []byte) (FileInfo, error)
```

- **Parâmetros:** `data []byte`
- **Retornos:** `FileInfo`, `error`

Inspect inspeciona os bytes de um arquivo usando detecção segura por magic bytes,
calcula tamanho e hash SHA-256 em hexadecimal e extrai dimensões para PNG, JPEG e GIF.

#### `type ImageConvertOptions` (struct)

```go
type ImageConvertOptions struct {
	Format  string
	Quality int
	Width   int
	Height  int
	Density int
}
```

ImageConvertOptions define parâmetros de conversão avançada de imagem via ImageMagick (magick).

**Campos:**

- `Format` (`string`)
- `Quality` (`int`)
- `Width` (`int`)
- `Height` (`int`)
- `Density` (`int`)

#### `type ImageMagickProcessor` (struct)

```go
type ImageMagickProcessor struct {
	runner CommandRunner
}
```

ImageMagickProcessor encapsula conversão avançada (WebP, AVIF, rasterização de PDF/SVG) via magick.

**Construtores:**

```go
func NewImageMagickProcessor(runner CommandRunner) *ImageMagickProcessor
```

- **Parâmetros:** `runner CommandRunner`
- **Retornos:** `*ImageMagickProcessor`

NewImageMagickProcessor cria um ImageMagickProcessor usando o runner fornecido (ou ExecRunner se nil).

**Métodos:**

```go
func (p *ImageMagickProcessor) Convert(ctx context.Context, in, out string, opts ImageConvertOptions) error
```

- **Parâmetros:** `ctx context.Context`, `in string`, `out string`, `opts ImageConvertOptions`
- **Retornos:** `error`

Convert converte ou rasteriza imagens usando o binário magick.

#### `type InstallHints` (struct)

```go
type InstallHints struct {
	DebianUbuntu string
	Alpine       string
	MacOS        string
}
```

InstallHints reúne comandos de instalação por sistema operacional para dependências externas.

**Campos:**

- `DebianUbuntu` (`string`)
- `Alpine` (`string`)
- `MacOS` (`string`)

#### `type MediaMetadata` (struct)

```go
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
```

MediaMetadata consolida informações de vídeo e áudio retornadas pelo ffprobe.

**Campos:**

- `FormatName` (`string`)
- `Duration` (`float64`)
- `Size` (`int64`)
- `BitRate` (`int64`)
- `Width` (`int`)
- `Height` (`int`)
- `VideoCodec` (`string`)
- `AudioCodec` (`string`)
- `SampleRate` (`int`)
- `Channels` (`int`)

#### `type Position` (named)

```go
type Position string
```

Position define o posicionamento de uma marca d'água em Overlay.

#### `type RecordedCommand` (struct)

```go
type RecordedCommand struct {
	Name string
	Args []string
}
```

RecordedCommand representa uma chamada registrada pelo FakeRunner.

**Campos:**

- `Name` (`string`)
- `Args` (`[]string`)

#### `type TranscodeOptions` (struct)

```go
type TranscodeOptions struct {
	VideoCodec string
	AudioCodec string
	Width      int
	Height     int
	CRF        int
	BitRate    string
	Preset     string
}
```

TranscodeOptions define parâmetros de transcodificação de vídeo via ffmpeg.

**Campos:**

- `VideoCodec` (`string`)
- `AudioCodec` (`string`)
- `Width` (`int`)
- `Height` (`int`)
- `CRF` (`int`)
- `BitRate` (`string`)
- `Preset` (`string`)

#### `type VideoProcessor` (struct)

```go
type VideoProcessor struct {
	runner CommandRunner
}
```

VideoProcessor encapsula operações de vídeo sobre ffmpeg e ffprobe.

**Construtores:**

```go
func NewVideoProcessor(runner CommandRunner) *VideoProcessor
```

- **Parâmetros:** `runner CommandRunner`
- **Retornos:** `*VideoProcessor`

NewVideoProcessor cria um VideoProcessor usando o runner fornecido (ou ExecRunner se nil).

**Métodos:**

```go
func (p *VideoProcessor) ExtractAudio(ctx context.Context, in, out, format string) error
```

- **Parâmetros:** `ctx context.Context`, `in string`, `out string`, `format string`
- **Retornos:** `error`

ExtractAudio extrai a trilha de áudio de um vídeo para o formato desejado.

```go
func (p *VideoProcessor) ExtractFrame(ctx context.Context, in, out string, at time.Duration) error
```

- **Parâmetros:** `ctx context.Context`, `in string`, `out string`, `at time.Duration`
- **Retornos:** `error`

ExtractFrame extrai um único quadro (frame) do vídeo no instante at.

```go
func (p *VideoProcessor) Probe(ctx context.Context, path string) (MediaMetadata, error)
```

- **Parâmetros:** `ctx context.Context`, `path string`
- **Retornos:** `MediaMetadata`, `error`

Probe inspeciona metadados de um arquivo de vídeo via ffprobe.

```go
func (p *VideoProcessor) Transcode(ctx context.Context, in, out string, opts TranscodeOptions) error
```

- **Parâmetros:** `ctx context.Context`, `in string`, `out string`, `opts TranscodeOptions`
- **Retornos:** `error`

Transcode recodifica um vídeo aplicando codecs, escala, CRF, bitrate e preset.

```go
func (p *VideoProcessor) Trim(ctx context.Context, in, out string, start, duration time.Duration) error
```

- **Parâmetros:** `ctx context.Context`, `in string`, `out string`, `start time.Duration`, `duration time.Duration`
- **Retornos:** `error`

Trim recorta um trecho de vídeo a partir de start com a duração informada.

