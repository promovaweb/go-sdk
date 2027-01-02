package id

import (
	"bytes"
	"crypto/rand"
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"io"
	"sync"
	"time"
)

const crockfordAlphabet = "0123456789ABCDEFGHJKMNPQRSTVWXYZ"

// crockfordDecode mapeia bytes ASCII para valores 0..31 do Crockford Base32.
// Valores 0xFF indicam caractere inválido. Aliases suportados: I/L->1, O->0.
var crockfordDecode = func() [256]byte {
	var table [256]byte
	for i := range table {
		table[i] = 0xFF
	}
	for i := 0; i < len(crockfordAlphabet); i++ {
		c := crockfordAlphabet[i]
		table[c] = byte(i)
		if c >= 'A' && c <= 'Z' {
			table[c-'A'+'a'] = byte(i)
		}
	}
	// Aliases Crockford Base32
	table['I'] = 1
	table['i'] = 1
	table['L'] = 1
	table['l'] = 1
	table['O'] = 0
	table['o'] = 0
	return table
}()

// ULID é um identificador ordenável lexicograficamente de 128 bits
// (48 bits timestamp em milissegundos + 80 bits de entropia criptográfica).
type ULID [16]byte

// Generator gera ULIDs monotônicos e ordenáveis de forma segura entre goroutines.
type Generator struct {
	mu       sync.Mutex
	entropy  io.Reader
	lastTime uint64
	lastRand [10]byte
}

// NewGenerator cria um novo Generator usando crypto/rand por padrão quando
// entropy for nil.
func NewGenerator(entropy io.Reader) *Generator {
	if entropy == nil {
		entropy = rand.Reader
	}
	return &Generator{entropy: entropy}
}

var defaultGenerator = NewGenerator(rand.Reader)

// NewULID gera um novo ULID monotônico usando o instante atual (UTC).
func NewULID() (ULID, error) {
	return defaultGenerator.NewULID()
}

// NewULIDAt gera um novo ULID monotônico para o instante fornecido.
func NewULIDAt(t time.Time) (ULID, error) {
	return defaultGenerator.NewULIDAt(t)
}

// MustNewULID gera um novo ULID monotônico e entra em panic em caso de erro.
func MustNewULID() ULID {
	u, err := NewULID()
	if err != nil {
		panic(err)
	}
	return u
}

// NewULID gera um novo ULID monotônico no Generator usando time.Now().
func (g *Generator) NewULID() (ULID, error) {
	return g.NewULIDAt(time.Now())
}

// NewULIDAt gera um novo ULID monotônico no Generator para o instante t.
// Se t <= lastTime (mesmo milissegundo ou regressão de relógio), incrementa
// os 80 bits de entropia para preservar a ordem lexicográfica estrita.
func (g *Generator) NewULIDAt(t time.Time) (ULID, error) {
	ms := uint64(t.UnixMilli())
	if ms > (1<<48)-1 {
		ms = (1 << 48) - 1
	}

	g.mu.Lock()
	defer g.mu.Unlock()

	var u ULID
	if ms > g.lastTime || (g.lastTime == 0 && g.lastRand == [10]byte{}) {
		if _, err := io.ReadFull(g.entropy, g.lastRand[:]); err != nil {
			return ULID{}, err
		}
		g.lastTime = ms
	} else {
		// Incrementa os 80 bits de entropia em big-endian.
		overflow := true
		for i := len(g.lastRand) - 1; i >= 0; i-- {
			g.lastRand[i]++
			if g.lastRand[i] != 0 {
				overflow = false
				break
			}
		}
		if overflow {
			return ULID{}, ErrEntropyOverflow
		}
		ms = g.lastTime
	}

	// Timestamp 48 bits big-endian.
	u[0] = byte(ms >> 40)
	u[1] = byte(ms >> 32)
	u[2] = byte(ms >> 24)
	u[3] = byte(ms >> 16)
	u[4] = byte(ms >> 8)
	u[5] = byte(ms)

	// Entropia 80 bits.
	copy(u[6:], g.lastRand[:])
	return u, nil
}

// String retorna a representação canônica Crockford Base32 de 26 caracteres.
func (u ULID) String() string {
	var dst [26]byte
	// Timestamp (48 bits -> 10 chars)
	dst[0] = crockfordAlphabet[(u[0]&224)>>5]
	dst[1] = crockfordAlphabet[u[0]&31]
	dst[2] = crockfordAlphabet[(u[1]&248)>>3]
	dst[3] = crockfordAlphabet[((u[1]&7)<<2)|((u[2]&192)>>6)]
	dst[4] = crockfordAlphabet[(u[2]&62)>>1]
	dst[5] = crockfordAlphabet[((u[2]&1)<<4)|((u[3]&240)>>4)]
	dst[6] = crockfordAlphabet[((u[3]&15)<<1)|((u[4]&128)>>7)]
	dst[7] = crockfordAlphabet[(u[4]&124)>>2]
	dst[8] = crockfordAlphabet[((u[4]&3)<<3)|((u[5]&224)>>5)]
	dst[9] = crockfordAlphabet[u[5]&31]

	// Entropia (80 bits -> 16 chars)
	dst[10] = crockfordAlphabet[(u[6]&248)>>3]
	dst[11] = crockfordAlphabet[((u[6]&7)<<2)|((u[7]&192)>>6)]
	dst[12] = crockfordAlphabet[(u[7]&62)>>1]
	dst[13] = crockfordAlphabet[((u[7]&1)<<4)|((u[8]&240)>>4)]
	dst[14] = crockfordAlphabet[((u[8]&15)<<1)|((u[9]&128)>>7)]
	dst[15] = crockfordAlphabet[(u[9]&124)>>2]
	dst[16] = crockfordAlphabet[((u[9]&3)<<3)|((u[10]&224)>>5)]
	dst[17] = crockfordAlphabet[u[10]&31]
	dst[18] = crockfordAlphabet[(u[11]&248)>>3]
	dst[19] = crockfordAlphabet[((u[11]&7)<<2)|((u[12]&192)>>6)]
	dst[20] = crockfordAlphabet[(u[12]&62)>>1]
	dst[21] = crockfordAlphabet[((u[12]&1)<<4)|((u[13]&240)>>4)]
	dst[22] = crockfordAlphabet[((u[13]&15)<<1)|((u[14]&128)>>7)]
	dst[23] = crockfordAlphabet[(u[14]&124)>>2]
	dst[24] = crockfordAlphabet[((u[14]&3)<<3)|((u[15]&224)>>5)]
	dst[25] = crockfordAlphabet[u[15]&31]

	return string(dst[:])
}

// ParseULID faz o parse de uma string Crockford Base32 de 26 caracteres.
// Aceita maiúsculas, minúsculas e os aliases I/L->1 e O->0.
func ParseULID(s string) (ULID, error) {
	if len(s) != 26 {
		return ULID{}, fmt.Errorf("%w: length must be 26, got %d", ErrInvalidULID, len(s))
	}

	var v [26]byte
	for i := 0; i < 26; i++ {
		d := crockfordDecode[s[i]]
		if d == 0xFF {
			return ULID{}, fmt.Errorf("%w: invalid character %q at index %d", ErrInvalidULID, s[i], i)
		}
		v[i] = d
	}

	// O primeiro caractere de um ULID de 128 bits só pode ir de 0 a 7 (evita overflow de 2 bits).
	if v[0] > 7 {
		return ULID{}, fmt.Errorf("%w: timestamp overflow", ErrInvalidULID)
	}

	var u ULID
	u[0] = (v[0] << 5) | v[1]
	u[1] = (v[2] << 3) | (v[3] >> 2)
	u[2] = (v[3] << 6) | (v[4] << 1) | (v[5] >> 4)
	u[3] = (v[5] << 4) | (v[6] >> 1)
	u[4] = (v[6] << 7) | (v[7] << 2) | (v[8] >> 3)
	u[5] = (v[8] << 5) | v[9]

	u[6] = (v[10] << 3) | (v[11] >> 2)
	u[7] = (v[11] << 6) | (v[12] << 1) | (v[13] >> 4)
	u[8] = (v[13] << 4) | (v[14] >> 1)
	u[9] = (v[14] << 7) | (v[15] << 2) | (v[16] >> 3)
	u[10] = (v[16] << 5) | v[17]
	u[11] = (v[18] << 3) | (v[19] >> 2)
	u[12] = (v[19] << 6) | (v[20] << 1) | (v[21] >> 4)
	u[13] = (v[21] << 4) | (v[22] >> 1)
	u[14] = (v[22] << 7) | (v[23] << 2) | (v[24] >> 3)
	u[15] = (v[24] << 5) | v[25]

	return u, nil
}

// MustParseULID faz o parse de um ULID e entra em panic em caso de erro.
func MustParseULID(s string) ULID {
	u, err := ParseULID(s)
	if err != nil {
		panic(err)
	}
	return u
}

// Time retorna o timestamp UTC embutido nos 48 bits iniciais do ULID.
func (u ULID) Time() time.Time {
	ms := (int64(u[0]) << 40) |
		(int64(u[1]) << 32) |
		(int64(u[2]) << 24) |
		(int64(u[3]) << 16) |
		(int64(u[4]) << 8) |
		int64(u[5])
	return time.UnixMilli(ms).UTC()
}

// IsZero indica se todos os 16 bytes do ULID são zero.
func (u ULID) IsZero() bool {
	return u == ULID{}
}

// Compare compara u com other lexicograficamente (-1, 0 ou +1).
func (u ULID) Compare(other ULID) int {
	return bytes.Compare(u[:], other[:])
}

// MarshalText implementa encoding.TextMarshaler.
func (u ULID) MarshalText() ([]byte, error) {
	return []byte(u.String()), nil
}

// UnmarshalText implementa encoding.TextUnmarshaler.
func (u *ULID) UnmarshalText(text []byte) error {
	parsed, err := ParseULID(string(text))
	if err != nil {
		return err
	}
	*u = parsed
	return nil
}

// MarshalJSON implementa json.Marshaler.
func (u ULID) MarshalJSON() ([]byte, error) {
	return json.Marshal(u.String())
}

// UnmarshalJSON implementa json.Unmarshaler.
func (u *ULID) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidULID, err)
	}
	parsed, err := ParseULID(s)
	if err != nil {
		return err
	}
	*u = parsed
	return nil
}

// Value implementa database/sql/driver.Valuer.
func (u ULID) Value() (driver.Value, error) {
	return u.String(), nil
}

// Scan implementa database/sql.Scanner.
func (u *ULID) Scan(src any) error {
	switch v := src.(type) {
	case nil:
		*u = ULID{}
		return nil
	case string:
		parsed, err := ParseULID(v)
		if err != nil {
			return err
		}
		*u = parsed
		return nil
	case []byte:
		if len(v) == 16 {
			copy(u[:], v)
			return nil
		}
		parsed, err := ParseULID(string(v))
		if err != nil {
			return err
		}
		*u = parsed
		return nil
	default:
		return fmt.Errorf("%w: unsupported scan type %T", ErrInvalidULID, src)
	}
}
