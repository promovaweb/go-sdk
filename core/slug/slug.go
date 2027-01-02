package slug

import (
	"crypto/rand"
	"strings"
	"unicode"
)

// Mode define o modo de geração de slugs do Generator.
type Mode int

const (
	// ModeText gera um slug apenas a partir do texto de entrada.
	ModeText Mode = iota
	// ModeTextWithSuffix gera um slug a partir do texto seguido de um sufixo aleatório.
	ModeTextWithSuffix
	// ModeRandom gera um código curto aleatório (ShortID), com prefixo opcional.
	ModeRandom
)

// CollisionStrategy define como resolver colisões em GenerateUnique.
type CollisionStrategy int

const (
	// CollisionSequential adiciona sufixos numéricos sequenciais (ex.: post-2, post-3).
	CollisionSequential CollisionStrategy = iota
	// CollisionRandomSuffix adiciona um sufixo aleatório curto (ex.: post-k7x9).
	CollisionRandomSuffix
)

// DefaultAlphabet é o alfabeto padrão para códigos curtos aleatórios,
// removendo caracteres visualmente ambíguos (0, 1, i, l, o).
const DefaultAlphabet = "23456789abcdefghjkmnpqrstuvwxyz"

var defaultReservedWords = []string{
	"admin",
	"api",
	"app",
	"auth",
	"billing",
	"dashboard",
	"delete",
	"docs",
	"edit",
	"health",
	"healthz",
	"help",
	"login",
	"logout",
	"new",
	"oauth",
	"register",
	"root",
	"settings",
	"signup",
	"static",
	"status",
	"support",
	"system",
	"webhooks",
	"www",
}

// DefaultReserved retorna uma cópia da lista padrão de palavras reservadas.
func DefaultReserved() []string {
	out := make([]string, len(defaultReservedWords))
	copy(out, defaultReservedWords)
	return out
}

type config struct {
	mode              Mode
	separator         rune
	maxLength         int
	minLength         int
	lowercase         bool
	suffixLength      int
	randomLength      int
	alphabet          string
	prefix            string
	reserved          map[string]struct{}
	useDefaultReserve bool
	collisionStrategy CollisionStrategy
	maxAttempts       int
}

func defaultConfig() config {
	cfg := config{
		mode:              ModeText,
		separator:         '-',
		maxLength:         0,
		minLength:         1,
		lowercase:         true,
		suffixLength:      6,
		randomLength:      8,
		alphabet:          DefaultAlphabet,
		useDefaultReserve: true,
		collisionStrategy: CollisionSequential,
		maxAttempts:       20,
		reserved:          make(map[string]struct{}, len(defaultReservedWords)),
	}
	for _, w := range defaultReservedWords {
		cfg.reserved[w] = struct{}{}
	}
	return cfg
}

// Option configura o comportamento de Slugify, Validate e Generator.
type Option func(*config)

// WithMode define o modo de geração do Generator.
func WithMode(mode Mode) Option {
	return func(c *config) {
		c.mode = mode
	}
}

// WithSeparator define o separador de palavras ('-' ou '_').
// Valores diferentes de '-' e '_' são ignorados.
func WithSeparator(sep rune) Option {
	return func(c *config) {
		if sep == '-' || sep == '_' {
			c.separator = sep
		}
	}
}

// WithMaxLength define o comprimento máximo do slug (0 desativa o limite).
func WithMaxLength(n int) Option {
	return func(c *config) {
		if n >= 0 {
			c.maxLength = n
		}
	}
}

// WithMinLength define o comprimento mínimo aceito na validação.
func WithMinLength(n int) Option {
	return func(c *config) {
		if n >= 1 {
			c.minLength = n
		}
	}
}

// WithLowercase controla se o slug é convertido para letras minúsculas.
func WithLowercase(v bool) Option {
	return func(c *config) {
		c.lowercase = v
	}
}

// WithSuffixLength define o tamanho do sufixo aleatório usado em
// ModeTextWithSuffix e CollisionRandomSuffix.
func WithSuffixLength(n int) Option {
	return func(c *config) {
		if n > 0 {
			c.suffixLength = n
		}
	}
}

// WithRandomLength define o tamanho do código aleatório usado em ModeRandom.
func WithRandomLength(n int) Option {
	return func(c *config) {
		if n > 0 {
			c.randomLength = n
		}
	}
}

// WithAlphabet define o alfabeto usado na geração de códigos aleatórios.
func WithAlphabet(alphabet string) Option {
	return func(c *config) {
		if alphabet != "" {
			c.alphabet = alphabet
		}
	}
}

// WithPrefix define um prefixo opcional para ModeRandom e ModeTextWithSuffix
// (ex.: "usr_" produz "usr_k7x9m2p4").
func WithPrefix(prefix string) Option {
	return func(c *config) {
		c.prefix = prefix
	}
}

// WithReserved adiciona palavras reservadas extras à lista atual.
func WithReserved(words ...string) Option {
	return func(c *config) {
		for _, w := range words {
			w = strings.ToLower(strings.TrimSpace(w))
			if w != "" {
				c.reserved[w] = struct{}{}
			}
		}
	}
}

// WithoutDefaultReserved remove a lista padrão de palavras reservadas.
func WithoutDefaultReserved() Option {
	return func(c *config) {
		c.useDefaultReserve = false
		for _, w := range defaultReservedWords {
			delete(c.reserved, w)
		}
	}
}

// WithCollisionStrategy define a estratégia de resolução de colisões em GenerateUnique.
func WithCollisionStrategy(s CollisionStrategy) Option {
	return func(c *config) {
		c.collisionStrategy = s
	}
}

// WithMaxAttempts define o número máximo de tentativas em GenerateUnique.
func WithMaxAttempts(n int) Option {
	return func(c *config) {
		if n > 0 {
			c.maxAttempts = n
		}
	}
}

func applyOptions(opts []Option) config {
	cfg := defaultConfig()
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	return cfg
}

// latinTranslit mapeia caracteres acentuados PT-BR e latinos comuns para ASCII.
var latinTranslit = map[rune]string{
	'á': "a", 'à': "a", 'â': "a", 'ã': "a", 'ä': "a", 'å': "a", 'ā': "a", 'ă': "a", 'ą': "a",
	'Á': "A", 'À': "A", 'Â': "A", 'Ã': "A", 'Ä': "A", 'Å': "A", 'Ā': "A", 'Ă': "A", 'Ą': "A",
	'é': "e", 'è': "e", 'ê': "e", 'ë': "e", 'ē': "e", 'ĕ': "e", 'ė': "e", 'ę': "e", 'ě': "e",
	'É': "E", 'È': "E", 'Ê': "E", 'Ë': "E", 'Ē': "E", 'Ĕ': "E", 'Ė': "E", 'Ę': "E", 'Ě': "E",
	'í': "i", 'ì': "i", 'î': "i", 'ï': "i", 'ĩ': "i", 'ī': "i", 'ĭ': "i", 'į': "i", 'ı': "i",
	'Í': "I", 'Ì': "I", 'Î': "I", 'Ï': "I", 'Ĩ': "I", 'Ī': "I", 'Ĭ': "I", 'Į': "I", 'İ': "I",
	'ó': "o", 'ò': "o", 'ô': "o", 'õ': "o", 'ö': "o", 'ø': "o", 'ō': "o", 'ŏ': "o", 'ő': "o",
	'Ó': "O", 'Ò': "O", 'Ô': "O", 'Õ': "O", 'Ö': "O", 'Ø': "O", 'Ō': "O", 'Ŏ': "O", 'Ő': "O",
	'ú': "u", 'ù': "u", 'û': "u", 'ü': "u", 'ũ': "u", 'ū': "u", 'ŭ': "u", 'ů': "u", 'ű': "u", 'ų': "u",
	'Ú': "U", 'Ù': "U", 'Û': "U", 'Ü': "U", 'Ũ': "U", 'Ū': "U", 'Ŭ': "U", 'Ů': "U", 'Ű': "U", 'Ų': "U",
	'ç': "c", 'ć': "c", 'ĉ': "c", 'ċ': "c", 'č': "c",
	'Ç': "C", 'Ć': "C", 'Ĉ': "C", 'Ċ': "C", 'Č': "C",
	'ñ': "n", 'ń': "n", 'ņ': "n", 'ň': "n",
	'Ñ': "N", 'Ń': "N", 'Ņ': "N", 'Ň': "N",
	'ý': "y", 'ÿ': "y", 'ŷ': "y",
	'Ý': "Y", 'Ÿ': "Y", 'Ŷ': "Y",
	'ž': "z", 'ź': "z", 'ż': "z",
	'Ž': "Z", 'Ź': "Z", 'Ż': "Z",
	'š': "s", 'ś': "s", 'ŝ': "s", 'ş': "s", 'ß': "ss",
	'Š': "S", 'Ś': "S", 'Ŝ': "S", 'Ş': "S",
	'ř': "r", 'ŕ': "r", 'ŗ': "r",
	'Ř': "R", 'Ŕ': "R", 'Ŗ': "R",
	'ł': "l", 'ĺ': "l", 'ļ': "l", 'ľ': "l",
	'Ł': "L", 'Ĺ': "L", 'Ļ': "L", 'Ľ': "L",
	'đ': "d", 'ď': "d", 'ð': "d",
	'Đ': "D", 'Ď': "D", 'Ð': "D",
	'ť': "t", 'ţ': "t", 'þ': "th",
	'Ť': "T", 'Ţ': "T", 'Þ': "TH",
	'ğ': "g", 'ĝ': "g", 'ġ': "g", 'ģ': "g",
	'Ğ': "G", 'Ĝ': "G", 'Ġ': "G", 'Ģ': "G",
	'æ': "ae", 'Æ': "AE",
	'œ': "oe", 'Œ': "OE",
}

// Slugify converte uma string arbitrária em um slug limpo compatível com URLs,
// aplicando transliteração PT-BR/Latin, separador configurável e truncamento
// inteligente em MaxLength.
func Slugify(input string, opts ...Option) string {
	cfg := applyOptions(opts)
	return slugifyWithConfig(input, cfg)
}

func slugifyWithConfig(input string, cfg config) string {
	var b strings.Builder
	b.Grow(len(input))

	prevSep := true // evita separador inicial

	writeASCII := func(s string) {
		for i := 0; i < len(s); i++ {
			ch := s[i]
			if cfg.lowercase && ch >= 'A' && ch <= 'Z' {
				ch += 'a' - 'A'
			}
			b.WriteByte(ch)
			prevSep = false
		}
	}

	for _, r := range input {
		if rep, ok := latinTranslit[r]; ok {
			writeASCII(rep)
			continue
		}
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			prevSep = false
			continue
		}
		if r >= 'A' && r <= 'Z' {
			if cfg.lowercase {
				r += 'a' - 'A'
			}
			b.WriteRune(r)
			prevSep = false
			continue
		}
		// Ignora marcas combinantes Unicode (diacríticos soltos).
		if unicode.Is(unicode.Mn, r) {
			continue
		}
		if !prevSep {
			b.WriteRune(cfg.separator)
			prevSep = true
		}
	}

	out := strings.Trim(b.String(), string(cfg.separator))
	if cfg.maxLength > 0 && len(out) > cfg.maxLength {
		out = smartTruncate(out, cfg.maxLength, cfg.separator)
	}
	return out
}

// smartTruncate trunca o slug respeitando fronteiras de palavras quando possível
// e sem deixar separadores pendentes no final.
func smartTruncate(s string, maxLen int, sep rune) string {
	if len(s) <= maxLen {
		return s
	}
	if maxLen <= 0 {
		return ""
	}
	cut := s[:maxLen]
	sepStr := string(sep)
	// Se o próximo caractere já é separador, o corte atual já termina em palavra inteira.
	if s[maxLen] == byte(sep) {
		return strings.TrimRight(cut, sepStr)
	}
	if idx := strings.LastIndexByte(cut, byte(sep)); idx > 0 {
		return strings.TrimRight(cut[:idx], sepStr)
	}
	return strings.TrimRight(cut, sepStr)
}

// RandomCode gera um código aleatório criptograficamente seguro usando crypto/rand.
// Se alphabet for vazio, usa DefaultAlphabet.
func RandomCode(length int, alphabet string) (string, error) {
	if length <= 0 {
		return "", ErrInvalidSlug
	}
	if alphabet == "" {
		alphabet = DefaultAlphabet
	}
	alphaLen := len(alphabet)
	if alphaLen == 0 || alphaLen > 256 {
		return "", ErrInvalidSlug
	}

	// Rejection sampling para evitar viés de módulo.
	maxByte := 256 - (256 % alphaLen)
	out := make([]byte, length)
	buf := make([]byte, length*2)

	filled := 0
	for filled < length {
		if _, err := rand.Read(buf); err != nil {
			return "", err
		}
		for _, b := range buf {
			if int(b) >= maxByte {
				continue
			}
			out[filled] = alphabet[int(b)%alphaLen]
			filled++
			if filled == length {
				break
			}
		}
	}
	return string(out), nil
}

// Validate valida formato, tamanho mínimo/máximo e palavras reservadas de um slug.
func Validate(s string, opts ...Option) error {
	cfg := applyOptions(opts)
	return validateWithConfig(s, cfg)
}

func validateWithConfig(s string, cfg config) error {
	if s == "" {
		return ErrEmptySlug
	}
	if len(s) < cfg.minLength {
		return ErrInvalidSlug
	}
	if cfg.maxLength > 0 && len(s) > cfg.maxLength {
		return ErrInvalidSlug
	}

	sep := byte(cfg.separator)
	if s[0] == sep || s[len(s)-1] == sep {
		return ErrInvalidSlug
	}

	prevSep := false
	for i := 0; i < len(s); i++ {
		ch := s[i]
		if ch == sep {
			if prevSep {
				return ErrInvalidSlug
			}
			prevSep = true
			continue
		}
		prevSep = false
		isLower := ch >= 'a' && ch <= 'z'
		isUpper := ch >= 'A' && ch <= 'Z'
		isDigit := ch >= '0' && ch <= '9'
		if !isLower && !isDigit && !(isUpper && !cfg.lowercase) {
			return ErrInvalidSlug
		}
	}

	if _, reserved := cfg.reserved[strings.ToLower(s)]; reserved {
		return ErrReservedSlug
	}
	return nil
}

// IsValid retorna true se s passar por Validate com as opções informadas.
func IsValid(s string, opts ...Option) bool {
	return Validate(s, opts...) == nil
}

// Generator gera slugs configuráveis nos modos ModeText, ModeTextWithSuffix e ModeRandom.
type Generator struct {
	cfg config
}

// NewGenerator cria um novo Generator com as opções fornecidas.
func NewGenerator(opts ...Option) *Generator {
	return &Generator{cfg: applyOptions(opts)}
}

// Generate gera um slug de acordo com o Mode configurado.
func (g *Generator) Generate(input string) (string, error) {
	switch g.cfg.mode {
	case ModeRandom:
		return g.generateRandom()
	case ModeTextWithSuffix:
		return g.generateTextWithSuffix(input)
	default:
		return g.generateText(input)
	}
}

func (g *Generator) generateText(input string) (string, error) {
	s := slugifyWithConfig(input, g.cfg)
	if s == "" {
		return "", ErrEmptySlug
	}
	if _, reserved := g.cfg.reserved[strings.ToLower(s)]; reserved {
		return "", ErrReservedSlug
	}
	return s, nil
}

func (g *Generator) generateTextWithSuffix(input string) (string, error) {
	suffix, err := RandomCode(g.cfg.suffixLength, g.cfg.alphabet)
	if err != nil {
		return "", err
	}

	prefix := g.formattedPrefix()
	sepStr := string(g.cfg.separator)

	baseCfg := g.cfg
	if g.cfg.maxLength > 0 {
		reservedLen := len(prefix) + len(sepStr) + len(suffix)
		if reservedLen >= g.cfg.maxLength {
			return "", ErrInvalidSlug
		}
		baseCfg.maxLength = g.cfg.maxLength - reservedLen
	}

	base := slugifyWithConfig(input, baseCfg)
	if base == "" {
		return "", ErrEmptySlug
	}
	return prefix + base + sepStr + suffix, nil
}

func (g *Generator) generateRandom() (string, error) {
	code, err := RandomCode(g.cfg.randomLength, g.cfg.alphabet)
	if err != nil {
		return "", err
	}
	return g.formattedPrefix() + code, nil
}

func (g *Generator) formattedPrefix() string {
	if g.cfg.prefix == "" {
		return ""
	}
	last := g.cfg.prefix[len(g.cfg.prefix)-1]
	if last == '-' || last == '_' {
		return g.cfg.prefix
	}
	return g.cfg.prefix + string(g.cfg.separator)
}
