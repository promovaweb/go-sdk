// Package redis implements github.com/promovaweb/go-sdk/queue.Queue backed by
// Redis (or compatible servers such as Valkey and Dragonfly) using a native,
// zero-dependency RESP2/RESP3 client over net.Conn.
package redis

import (
	"bufio"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	defaultAddr         = "127.0.0.1:6379"
	defaultDialTimeout  = 5 * time.Second
	defaultReadTimeout  = 5 * time.Second
	defaultWriteTimeout = 5 * time.Second

	// DefaultKeyPrefix is the default Redis key namespace used by Store.
	DefaultKeyPrefix = "gosdk:queue"
)

var (
	// ErrNilCommander is returned by New when Commander is nil.
	ErrNilCommander = errors.New("redis: nil commander")

	// ErrClientClosed is returned when executing commands on a closed RESPClient.
	ErrClientClosed = errors.New("redis: client closed")

	// ErrProtocol is returned when the server sends a malformed RESP frame.
	ErrProtocol = errors.New("redis: protocol error")
)

// ReplyError represents a Redis server error reply (RESP '-' or '!' frame).
type ReplyError struct {
	Message string
}

// Error implements the error interface.
func (e *ReplyError) Error() string {
	return "redis: " + e.Message
}

// Commander executes Redis commands and returns the decoded RESP value.
//
// Implementations return:
//   - string for Simple Strings, Bulk Strings, and Verbatim Strings
//   - int64 for Integers
//   - float64 for RESP3 Doubles
//   - bool for RESP3 Booleans
//   - []any for Arrays and Sets
//   - map[string]any for RESP3 Maps
//   - nil for Null replies
//   - error for server error replies or transport failures
type Commander interface {
	Do(ctx context.Context, args ...any) (any, error)
}

// Config configures a native RESP TCP/TLS connection and optional Store defaults.
type Config struct {
	Addr         string
	Username     string
	Password     string
	DB           int
	DialTimeout  time.Duration
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	TLSConfig    *tls.Config
	KeyPrefix    string
}

func (c Config) withDefaults() Config {
	if strings.TrimSpace(c.Addr) == "" {
		c.Addr = defaultAddr
	}
	if c.DialTimeout <= 0 {
		c.DialTimeout = defaultDialTimeout
	}
	if c.ReadTimeout <= 0 {
		c.ReadTimeout = defaultReadTimeout
	}
	if c.WriteTimeout <= 0 {
		c.WriteTimeout = defaultWriteTimeout
	}
	if strings.TrimSpace(c.KeyPrefix) == "" {
		c.KeyPrefix = DefaultKeyPrefix
	}
	return c
}

// RESPClient is a lightweight, thread-safe RESP2/RESP3 client over net.Conn.
type RESPClient struct {
	cfg    Config
	mu     sync.Mutex
	conn   net.Conn
	br     *bufio.Reader
	bw     *bufio.Writer
	closed bool
}

// DialClient connects to a Redis-compatible server using cfg, authenticating
// with AUTH and selecting DB when configured.
func DialClient(cfg Config) (*RESPClient, error) {
	return DialClientContext(context.Background(), cfg)
}

// DialClientContext connects to a Redis-compatible server respecting ctx,
// authenticating with AUTH and selecting DB when configured.
func DialClientContext(ctx context.Context, cfg Config) (*RESPClient, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	c := &RESPClient{cfg: cfg.withDefaults()}
	if err := c.connectLocked(ctx); err != nil {
		return nil, err
	}
	return c, nil
}

// Do sends a Redis command encoded as a RESP array of bulk strings and returns
// the decoded reply. It is safe for concurrent use and respects ctx cancellation
// and configured read/write timeouts.
func (c *RESPClient) Do(ctx context.Context, args ...any) (any, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(args) == 0 {
		return nil, fmt.Errorf("%w: empty command", ErrProtocol)
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if c.closed {
		return nil, ErrClientClosed
	}
	if c.conn == nil {
		if err := c.connectLocked(ctx); err != nil {
			return nil, err
		}
	}

	return c.doLocked(ctx, args...)
}

// Close closes the underlying network connection.
func (c *RESPClient) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.closed {
		return nil
	}
	c.closed = true
	return c.closeConnLocked()
}

func (c *RESPClient) closeConnLocked() error {
	if c.conn == nil {
		return nil
	}
	err := c.conn.Close()
	c.conn = nil
	c.br = nil
	c.bw = nil
	return err
}

func (c *RESPClient) connectLocked(ctx context.Context) error {
	dialer := &net.Dialer{Timeout: c.cfg.DialTimeout}
	var (
		conn net.Conn
		err  error
	)
	if c.cfg.TLSConfig != nil {
		tlsDialer := &tls.Dialer{
			NetDialer: dialer,
			Config:    c.cfg.TLSConfig.Clone(),
		}
		conn, err = tlsDialer.DialContext(ctx, "tcp", c.cfg.Addr)
	} else {
		conn, err = dialer.DialContext(ctx, "tcp", c.cfg.Addr)
	}
	if err != nil {
		return fmt.Errorf("redis: dial %s: %w", c.cfg.Addr, err)
	}

	c.conn = conn
	c.br = bufio.NewReader(conn)
	c.bw = bufio.NewWriter(conn)

	if c.cfg.Password != "" {
		var authErr error
		if c.cfg.Username != "" {
			_, authErr = c.doLocked(ctx, "AUTH", c.cfg.Username, c.cfg.Password)
		} else {
			_, authErr = c.doLocked(ctx, "AUTH", c.cfg.Password)
		}
		if authErr != nil {
			_ = c.closeConnLocked()
			return fmt.Errorf("redis: auth failed: %w", authErr)
		}
	}

	if c.cfg.DB > 0 {
		if _, err := c.doLocked(ctx, "SELECT", c.cfg.DB); err != nil {
			_ = c.closeConnLocked()
			return fmt.Errorf("redis: select db %d failed: %w", c.cfg.DB, err)
		}
	}

	return nil
}

func (c *RESPClient) doLocked(ctx context.Context, args ...any) (any, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	conn := c.conn
	stopCancel := context.AfterFunc(ctx, func() {
		_ = conn.SetDeadline(time.Now())
	})
	defer func() {
		stopCancel()
		if c.conn != nil {
			_ = c.conn.SetDeadline(time.Time{})
		}
	}()

	writeDeadline := effectiveDeadline(ctx, c.cfg.WriteTimeout)
	if err := conn.SetWriteDeadline(writeDeadline); err != nil {
		_ = c.closeConnLocked()
		return nil, err
	}

	if err := writeCommand(c.bw, args...); err != nil {
		_ = c.closeConnLocked()
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, ctxErr
		}
		return nil, err
	}
	if err := c.bw.Flush(); err != nil {
		_ = c.closeConnLocked()
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, ctxErr
		}
		return nil, err
	}

	readDeadline := effectiveDeadline(ctx, c.cfg.ReadTimeout)
	if err := conn.SetReadDeadline(readDeadline); err != nil {
		_ = c.closeConnLocked()
		return nil, err
	}

	val, err := readReply(c.br)
	if err != nil {
		// Server-level RESP errors leave the stream aligned; transport or
		// cancellation errors may leave partial frames, so drop the conn.
		var replyErr *ReplyError
		if !errors.As(err, &replyErr) {
			_ = c.closeConnLocked()
			if ctxErr := ctx.Err(); ctxErr != nil {
				return nil, ctxErr
			}
		}
		return nil, err
	}
	return val, nil
}

func effectiveDeadline(ctx context.Context, timeout time.Duration) time.Time {
	var dl time.Time
	if timeout > 0 {
		dl = time.Now().Add(timeout)
	}
	if ctxDL, ok := ctx.Deadline(); ok {
		if dl.IsZero() || ctxDL.Before(dl) {
			dl = ctxDL
		}
	}
	return dl
}

func writeCommand(w *bufio.Writer, args ...any) error {
	if _, err := fmt.Fprintf(w, "*%d\r\n", len(args)); err != nil {
		return err
	}
	for _, arg := range args {
		b := encodeArg(arg)
		if _, err := fmt.Fprintf(w, "$%d\r\n", len(b)); err != nil {
			return err
		}
		if _, err := w.Write(b); err != nil {
			return err
		}
		if _, err := w.WriteString("\r\n"); err != nil {
			return err
		}
	}
	return nil
}

func encodeArg(arg any) []byte {
	switch v := arg.(type) {
	case string:
		return []byte(v)
	case []byte:
		return v
	case int:
		return strconv.AppendInt(nil, int64(v), 10)
	case int64:
		return strconv.AppendInt(nil, v, 10)
	case int32:
		return strconv.AppendInt(nil, int64(v), 10)
	case uint:
		return strconv.AppendUint(nil, uint64(v), 10)
	case uint64:
		return strconv.AppendUint(nil, v, 10)
	case float64:
		return strconv.AppendFloat(nil, v, 'g', -1, 64)
	case bool:
		if v {
			return []byte("1")
		}
		return []byte("0")
	case nil:
		return nil
	default:
		return []byte(fmt.Sprint(v))
	}
}

func readReply(r *bufio.Reader) (any, error) {
	prefix, err := r.ReadByte()
	if err != nil {
		return nil, err
	}

	line, err := readLine(r)
	if err != nil {
		return nil, err
	}

	switch prefix {
	case '+': // Simple String
		return line, nil

	case '-': // Simple Error
		return nil, &ReplyError{Message: line}

	case ':': // Integer
		n, err := strconv.ParseInt(line, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("%w: invalid integer %q", ErrProtocol, line)
		}
		return n, nil

	case '$': // Bulk String
		n, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("%w: invalid bulk length %q", ErrProtocol, line)
		}
		if n < 0 {
			return nil, nil
		}
		buf := make([]byte, n+2)
		if _, err := io.ReadFull(r, buf); err != nil {
			return nil, err
		}
		if buf[n] != '\r' || buf[n+1] != '\n' {
			return nil, fmt.Errorf("%w: missing CRLF after bulk string", ErrProtocol)
		}
		return string(buf[:n]), nil

	case '*', '~': // Array (RESP2/RESP3) or Set (RESP3)
		n, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("%w: invalid array length %q", ErrProtocol, line)
		}
		if n < 0 {
			return nil, nil
		}
		items := make([]any, n)
		for i := range n {
			item, err := readReply(r)
			if err != nil {
				return nil, err
			}
			items[i] = item
		}
		return items, nil

	case '_': // RESP3 Null
		return nil, nil

	case '#': // RESP3 Boolean
		switch line {
		case "t":
			return true, nil
		case "f":
			return false, nil
		default:
			return nil, fmt.Errorf("%w: invalid boolean %q", ErrProtocol, line)
		}

	case ',': // RESP3 Double
		f, err := strconv.ParseFloat(line, 64)
		if err != nil {
			return nil, fmt.Errorf("%w: invalid double %q", ErrProtocol, line)
		}
		return f, nil

	case '!': // RESP3 Blob Error
		n, err := strconv.Atoi(line)
		if err != nil || n < 0 {
			return nil, fmt.Errorf("%w: invalid blob error length %q", ErrProtocol, line)
		}
		buf := make([]byte, n+2)
		if _, err := io.ReadFull(r, buf); err != nil {
			return nil, err
		}
		return nil, &ReplyError{Message: string(buf[:n])}

	case '=': // RESP3 Verbatim String
		n, err := strconv.Atoi(line)
		if err != nil || n < 0 {
			return nil, fmt.Errorf("%w: invalid verbatim length %q", ErrProtocol, line)
		}
		buf := make([]byte, n+2)
		if _, err := io.ReadFull(r, buf); err != nil {
			return nil, err
		}
		s := string(buf[:n])
		if len(s) >= 4 && s[3] == ':' {
			return s[4:], nil
		}
		return s, nil

	case '%': // RESP3 Map
		n, err := strconv.Atoi(line)
		if err != nil || n < 0 {
			return nil, fmt.Errorf("%w: invalid map length %q", ErrProtocol, line)
		}
		m := make(map[string]any, n)
		for range n {
			k, err := readReply(r)
			if err != nil {
				return nil, err
			}
			v, err := readReply(r)
			if err != nil {
				return nil, err
			}
			m[fmt.Sprint(k)] = v
		}
		return m, nil

	default:
		return nil, fmt.Errorf("%w: unknown RESP prefix %q", ErrProtocol, prefix)
	}
}

func readLine(r *bufio.Reader) (string, error) {
	line, err := r.ReadString('\n')
	if err != nil {
		return "", err
	}
	if len(line) < 2 || line[len(line)-2] != '\r' {
		return "", fmt.Errorf("%w: line missing CRLF", ErrProtocol)
	}
	return line[:len(line)-2], nil
}
