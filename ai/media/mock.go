package media

import (
	"context"
	"sync"
)

// MockClient e uma implementacao thread-safe em memoria das interfaces
// ImageGenerator, VisionAnalyzer, AudioTranscriber e SpeechSynthesizer
// para testes offline de aplicacoes consumidoras.
type MockClient struct {
	mu sync.Mutex

	imageResult      ImageResult
	imageEditResult  ImageResult
	visionResult     VisionResult
	transcribeResult TranscribeResult
	speechResult     SpeechResult
	err              error

	generateFunc   func(ctx context.Context, req ImageRequest) (ImageResult, error)
	editFunc       func(ctx context.Context, req ImageEditRequest) (ImageResult, error)
	analyzeFunc    func(ctx context.Context, req VisionRequest) (VisionResult, error)
	transcribeFunc func(ctx context.Context, req TranscribeRequest) (TranscribeResult, error)
	synthesizeFunc func(ctx context.Context, req SpeechRequest) (SpeechResult, error)

	generateCalls   []ImageRequest
	editCalls       []ImageEditRequest
	analyzeCalls    []VisionRequest
	transcribeCalls []TranscribeRequest
	synthesizeCalls []SpeechRequest
}

var (
	_ ImageGenerator    = (*MockClient)(nil)
	_ VisionAnalyzer    = (*MockClient)(nil)
	_ AudioTranscriber  = (*MockClient)(nil)
	_ SpeechSynthesizer = (*MockClient)(nil)
)

// NewMockClient cria um novo MockClient vazio pronto para configuracao fluente.
func NewMockClient() *MockClient {
	return &MockClient{}
}

// WithImageResult configura o resultado padrao de Generate.
func (m *MockClient) WithImageResult(res ImageResult) *MockClient {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.imageResult = res.Clone()
	return m
}

// WithImageEditResult configura o resultado padrao de Edit.
func (m *MockClient) WithImageEditResult(res ImageResult) *MockClient {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.imageEditResult = res.Clone()
	return m
}

// WithVisionResult configura o resultado padrao de Analyze.
func (m *MockClient) WithVisionResult(res VisionResult) *MockClient {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.visionResult = res
	return m
}

// WithTranscribeResult configura o resultado padrao de Transcribe.
func (m *MockClient) WithTranscribeResult(res TranscribeResult) *MockClient {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.transcribeResult = res.Clone()
	return m
}

// WithSpeechResult configura o resultado padrao de Synthesize.
func (m *MockClient) WithSpeechResult(res SpeechResult) *MockClient {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.speechResult = res.Clone()
	return m
}

// WithError configura um erro padrao retornado por qualquer metodo sem callback.
func (m *MockClient) WithError(err error) *MockClient {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.err = err
	return m
}

// WithGenerateFunc define um callback customizado para Generate.
func (m *MockClient) WithGenerateFunc(fn func(ctx context.Context, req ImageRequest) (ImageResult, error)) *MockClient {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.generateFunc = fn
	return m
}

// WithEditFunc define um callback customizado para Edit.
func (m *MockClient) WithEditFunc(fn func(ctx context.Context, req ImageEditRequest) (ImageResult, error)) *MockClient {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.editFunc = fn
	return m
}

// WithAnalyzeFunc define um callback customizado para Analyze.
func (m *MockClient) WithAnalyzeFunc(fn func(ctx context.Context, req VisionRequest) (VisionResult, error)) *MockClient {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.analyzeFunc = fn
	return m
}

// WithTranscribeFunc define um callback customizado para Transcribe.
func (m *MockClient) WithTranscribeFunc(fn func(ctx context.Context, req TranscribeRequest) (TranscribeResult, error)) *MockClient {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.transcribeFunc = fn
	return m
}

// WithSynthesizeFunc define um callback customizado para Synthesize.
func (m *MockClient) WithSynthesizeFunc(fn func(ctx context.Context, req SpeechRequest) (SpeechResult, error)) *MockClient {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.synthesizeFunc = fn
	return m
}

// Generate implementa ImageGenerator.
func (m *MockClient) Generate(ctx context.Context, req ImageRequest) (ImageResult, error) {
	m.mu.Lock()
	m.generateCalls = append(m.generateCalls, req.Clone())
	fn := m.generateFunc
	res := m.imageResult.Clone()
	err := m.err
	m.mu.Unlock()

	if fn != nil {
		return fn(ctx, req)
	}
	if err != nil {
		return ImageResult{}, err
	}
	return res, nil
}

// Edit implementa ImageGenerator.
func (m *MockClient) Edit(ctx context.Context, req ImageEditRequest) (ImageResult, error) {
	m.mu.Lock()
	m.editCalls = append(m.editCalls, req.Clone())
	fn := m.editFunc
	res := m.imageEditResult.Clone()
	err := m.err
	m.mu.Unlock()

	if fn != nil {
		return fn(ctx, req)
	}
	if err != nil {
		return ImageResult{}, err
	}
	return res, nil
}

// Analyze implementa VisionAnalyzer.
func (m *MockClient) Analyze(ctx context.Context, req VisionRequest) (VisionResult, error) {
	m.mu.Lock()
	m.analyzeCalls = append(m.analyzeCalls, req.Clone())
	fn := m.analyzeFunc
	res := m.visionResult
	err := m.err
	m.mu.Unlock()

	if fn != nil {
		return fn(ctx, req)
	}
	if err != nil {
		return VisionResult{}, err
	}
	return res, nil
}

// Transcribe implementa AudioTranscriber.
func (m *MockClient) Transcribe(ctx context.Context, req TranscribeRequest) (TranscribeResult, error) {
	m.mu.Lock()
	m.transcribeCalls = append(m.transcribeCalls, req.Clone())
	fn := m.transcribeFunc
	res := m.transcribeResult.Clone()
	err := m.err
	m.mu.Unlock()

	if fn != nil {
		return fn(ctx, req)
	}
	if err != nil {
		return TranscribeResult{}, err
	}
	return res, nil
}

// Synthesize implementa SpeechSynthesizer.
func (m *MockClient) Synthesize(ctx context.Context, req SpeechRequest) (SpeechResult, error) {
	m.mu.Lock()
	m.synthesizeCalls = append(m.synthesizeCalls, req.Clone())
	fn := m.synthesizeFunc
	res := m.speechResult.Clone()
	err := m.err
	m.mu.Unlock()

	if fn != nil {
		return fn(ctx, req)
	}
	if err != nil {
		return SpeechResult{}, err
	}
	return res, nil
}

// GenerateCalls retorna uma copia das chamadas registradas em Generate.
func (m *MockClient) GenerateCalls() []ImageRequest {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]ImageRequest, len(m.generateCalls))
	for i, c := range m.generateCalls {
		out[i] = c.Clone()
	}
	return out
}

// EditCalls retorna uma copia das chamadas registradas em Edit.
func (m *MockClient) EditCalls() []ImageEditRequest {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]ImageEditRequest, len(m.editCalls))
	for i, c := range m.editCalls {
		out[i] = c.Clone()
	}
	return out
}

// AnalyzeCalls retorna uma copia das chamadas registradas em Analyze.
func (m *MockClient) AnalyzeCalls() []VisionRequest {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]VisionRequest, len(m.analyzeCalls))
	for i, c := range m.analyzeCalls {
		out[i] = c.Clone()
	}
	return out
}

// TranscribeCalls retorna uma copia das chamadas registradas em Transcribe.
func (m *MockClient) TranscribeCalls() []TranscribeRequest {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]TranscribeRequest, len(m.transcribeCalls))
	for i, c := range m.transcribeCalls {
		out[i] = c.Clone()
	}
	return out
}

// SynthesizeCalls retorna uma copia das chamadas registradas em Synthesize.
func (m *MockClient) SynthesizeCalls() []SpeechRequest {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]SpeechRequest, len(m.synthesizeCalls))
	for i, c := range m.synthesizeCalls {
		out[i] = c.Clone()
	}
	return out
}

// Reset limpa o historico de chamadas registradas.
func (m *MockClient) Reset() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.generateCalls = nil
	m.editCalls = nil
	m.analyzeCalls = nil
	m.transcribeCalls = nil
	m.synthesizeCalls = nil
}
