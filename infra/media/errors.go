package media

import "errors"

var (
	// ErrEmptyData indica que os bytes fornecidos estão vazios.
	ErrEmptyData = errors.New("media: empty data")

	// ErrUnsupportedFormat indica que o formato de mídia não foi reconhecido ou não é suportado.
	ErrUnsupportedFormat = errors.New("media: unsupported format")

	// ErrInvalidDimensions indica que as dimensões ou retângulo informados são inválidos.
	ErrInvalidDimensions = errors.New("media: invalid dimensions")

	// ErrInvalidInput indica que um parâmetro obrigatório (como imagem ou caminho) é inválido.
	ErrInvalidInput = errors.New("media: invalid input")

	// ErrBinaryNotFound indica que um binário externo obrigatório (ffmpeg, ffprobe ou magick) não foi encontrado no PATH.
	ErrBinaryNotFound = errors.New("media: required binary not found")

	// ErrCommandFailed indica falha na execução de um comando externo.
	ErrCommandFailed = errors.New("media: external command failed")
)
