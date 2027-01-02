package redis

import (
	"bufio"
	"cmp"
	"fmt"
	"io"
	"math"
	"net"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
)

type zsetEntry struct {
	member string
	score  float64
}

type mockDB struct {
	lists  map[string][]string
	zsets  map[string]map[string]float64
	hashes map[string]map[string]string
}

func newMockDB() *mockDB {
	return &mockDB{
		lists:  make(map[string][]string),
		zsets:  make(map[string]map[string]float64),
		hashes: make(map[string]map[string]string),
	}
}

type mockRedisServer struct {
	ln       net.Listener
	username string
	password string

	mu    sync.Mutex
	dbs   map[int]*mockDB
	conns map[net.Conn]struct{}
	wg    sync.WaitGroup
}

func startMockRedis(t *testing.T, username, password string) *mockRedisServer {
	t.Helper()

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen mock redis: %v", err)
	}

	s := &mockRedisServer{
		ln:       ln,
		username: username,
		password: password,
		dbs:      map[int]*mockDB{0: newMockDB()},
		conns:    make(map[net.Conn]struct{}),
	}

	s.wg.Add(1)
	go s.acceptLoop()

	t.Cleanup(func() {
		s.Close()
	})
	return s
}

func (s *mockRedisServer) Addr() string {
	return s.ln.Addr().String()
}

func (s *mockRedisServer) Close() {
	_ = s.ln.Close()
	s.mu.Lock()
	for c := range s.conns {
		_ = c.Close()
	}
	s.mu.Unlock()
	s.wg.Wait()
}

func (s *mockRedisServer) dbLocked(idx int) *mockDB {
	db, ok := s.dbs[idx]
	if !ok {
		db = newMockDB()
		s.dbs[idx] = db
	}
	return db
}

func (s *mockRedisServer) acceptLoop() {
	defer s.wg.Done()
	for {
		conn, err := s.ln.Accept()
		if err != nil {
			return
		}
		s.mu.Lock()
		s.conns[conn] = struct{}{}
		s.mu.Unlock()

		s.wg.Add(1)
		go s.serveConn(conn)
	}
}

func (s *mockRedisServer) serveConn(conn net.Conn) {
	defer s.wg.Done()
	defer func() {
		s.mu.Lock()
		delete(s.conns, conn)
		s.mu.Unlock()
		_ = conn.Close()
	}()

	br := bufio.NewReader(conn)
	bw := bufio.NewWriter(conn)

	authed := s.password == ""
	dbIdx := 0

	for {
		args, err := readRESPCommand(br)
		if err != nil {
			return
		}
		if len(args) == 0 {
			continue
		}

		cmd := strings.ToUpper(args[0])
		if cmd == "AUTH" {
			if s.handleAuth(bw, args[1:], &authed) != nil {
				return
			}
			continue
		}

		if !authed {
			if writeRESPError(bw, "NOAUTH Authentication required.") != nil {
				return
			}
			continue
		}

		if cmd == "SELECT" {
			if len(args) != 2 {
				if writeRESPError(bw, "ERR wrong number of arguments for 'SELECT' command") != nil {
					return
				}
				continue
			}
			idx, err := strconv.Atoi(args[1])
			if err != nil || idx < 0 {
				if writeRESPError(bw, "ERR invalid DB index") != nil {
					return
				}
				continue
			}
			dbIdx = idx
			if writeRESPSimple(bw, "OK") != nil {
				return
			}
			continue
		}

		if err := s.execCommand(bw, dbIdx, cmd, args[1:]); err != nil {
			return
		}
	}
}

func (s *mockRedisServer) handleAuth(bw *bufio.Writer, args []string, authed *bool) error {
	switch len(args) {
	case 1:
		if s.username == "" && args[0] == s.password {
			*authed = true
			return writeRESPSimple(bw, "OK")
		}
	case 2:
		if (s.username == "" || args[0] == s.username) && args[1] == s.password {
			*authed = true
			return writeRESPSimple(bw, "OK")
		}
	default:
		return writeRESPError(bw, "ERR wrong number of arguments for 'AUTH' command")
	}
	return writeRESPError(bw, "WRONGPASS invalid username-password pair")
}

func (s *mockRedisServer) execCommand(bw *bufio.Writer, dbIdx int, cmd string, args []string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	db := s.dbLocked(dbIdx)

	switch cmd {
	case "PING":
		if len(args) == 1 {
			return writeRESPBulk(bw, args[0])
		}
		return writeRESPSimple(bw, "PONG")

	case "RPUSH":
		if len(args) < 2 {
			return writeRESPError(bw, "ERR wrong number of arguments for 'RPUSH' command")
		}
		key := args[0]
		db.lists[key] = append(db.lists[key], args[1:]...)
		return writeRESPInt(bw, int64(len(db.lists[key])))

	case "LPOP":
		if len(args) != 1 {
			return writeRESPError(bw, "ERR wrong number of arguments for 'LPOP' command")
		}
		key := args[0]
		list := db.lists[key]
		if len(list) == 0 {
			return writeRESPNull(bw)
		}
		val := list[0]
		db.lists[key] = list[1:]
		return writeRESPBulk(bw, val)

	case "LRANGE":
		if len(args) != 3 {
			return writeRESPError(bw, "ERR wrong number of arguments for 'LRANGE' command")
		}
		list := db.lists[args[0]]
		start, err1 := strconv.Atoi(args[1])
		stop, err2 := strconv.Atoi(args[2])
		if err1 != nil || err2 != nil {
			return writeRESPError(bw, "ERR value is not an integer or out of range")
		}
		n := len(list)
		if start < 0 {
			start = n + start
		}
		if stop < 0 {
			stop = n + stop
		}
		if start < 0 {
			start = 0
		}
		if stop >= n {
			stop = n - 1
		}
		if start > stop || n == 0 {
			return writeRESPArray(bw, nil)
		}
		return writeRESPArray(bw, list[start:stop+1])

	case "ZADD":
		if len(args) < 3 || (len(args)-1)%2 != 0 {
			return writeRESPError(bw, "ERR wrong number of arguments for 'ZADD' command")
		}
		key := args[0]
		zs, ok := db.zsets[key]
		if !ok {
			zs = make(map[string]float64)
			db.zsets[key] = zs
		}
		var added int64
		for i := 1; i < len(args); i += 2 {
			score, err := strconv.ParseFloat(args[i], 64)
			if err != nil {
				return writeRESPError(bw, "ERR value is not a valid float")
			}
			member := args[i+1]
			if _, exists := zs[member]; !exists {
				added++
			}
			zs[member] = score
		}
		return writeRESPInt(bw, added)

	case "ZRANGEBYSCORE":
		if len(args) != 3 {
			return writeRESPError(bw, "ERR wrong number of arguments for 'ZRANGEBYSCORE' command")
		}
		minScore, err1 := parseScoreBound(args[1])
		maxScore, err2 := parseScoreBound(args[2])
		if err1 != nil || err2 != nil {
			return writeRESPError(bw, "ERR min or max is not a float")
		}
		zs := db.zsets[args[0]]
		entries := make([]zsetEntry, 0, len(zs))
		for member, score := range zs {
			if score >= minScore && score <= maxScore {
				entries = append(entries, zsetEntry{member: member, score: score})
			}
		}
		slices.SortFunc(entries, func(a, b zsetEntry) int {
			if c := cmp.Compare(a.score, b.score); c != 0 {
				return c
			}
			return cmp.Compare(a.member, b.member)
		})
		out := make([]string, len(entries))
		for i, e := range entries {
			out[i] = e.member
		}
		return writeRESPArray(bw, out)

	case "ZREM":
		if len(args) < 2 {
			return writeRESPError(bw, "ERR wrong number of arguments for 'ZREM' command")
		}
		zs := db.zsets[args[0]]
		var removed int64
		for _, member := range args[1:] {
			if _, exists := zs[member]; exists {
				delete(zs, member)
				removed++
			}
		}
		return writeRESPInt(bw, removed)

	case "HSET":
		if len(args) < 3 || (len(args)-1)%2 != 0 {
			return writeRESPError(bw, "ERR wrong number of arguments for 'HSET' command")
		}
		key := args[0]
		h, ok := db.hashes[key]
		if !ok {
			h = make(map[string]string)
			db.hashes[key] = h
		}
		var added int64
		for i := 1; i < len(args); i += 2 {
			if _, exists := h[args[i]]; !exists {
				added++
			}
			h[args[i]] = args[i+1]
		}
		return writeRESPInt(bw, added)

	case "HGET":
		if len(args) != 2 {
			return writeRESPError(bw, "ERR wrong number of arguments for 'HGET' command")
		}
		h := db.hashes[args[0]]
		val, ok := h[args[1]]
		if !ok {
			return writeRESPNull(bw)
		}
		return writeRESPBulk(bw, val)

	case "HDEL":
		if len(args) < 2 {
			return writeRESPError(bw, "ERR wrong number of arguments for 'HDEL' command")
		}
		h := db.hashes[args[0]]
		var removed int64
		for _, field := range args[1:] {
			if _, exists := h[field]; exists {
				delete(h, field)
				removed++
			}
		}
		return writeRESPInt(bw, removed)

	default:
		return writeRESPError(bw, fmt.Sprintf("ERR unknown command '%s'", cmd))
	}
}

func parseScoreBound(s string) (float64, error) {
	switch strings.ToLower(s) {
	case "-inf":
		return math.Inf(-1), nil
	case "+inf", "inf":
		return math.Inf(1), nil
	default:
		return strconv.ParseFloat(s, 64)
	}
}

func readRESPCommand(r *bufio.Reader) ([]string, error) {
	b, err := r.ReadByte()
	if err != nil {
		return nil, err
	}
	if b != '*' {
		return nil, fmt.Errorf("expected '*', got %q", b)
	}
	line, err := readLine(r)
	if err != nil {
		return nil, err
	}
	count, err := strconv.Atoi(line)
	if err != nil || count < 0 {
		return nil, fmt.Errorf("invalid array count %q", line)
	}
	args := make([]string, count)
	for i := range count {
		p, err := r.ReadByte()
		if err != nil {
			return nil, err
		}
		if p != '$' {
			return nil, fmt.Errorf("expected '$', got %q", p)
		}
		lenLine, err := readLine(r)
		if err != nil {
			return nil, err
		}
		n, err := strconv.Atoi(lenLine)
		if err != nil || n < 0 {
			return nil, fmt.Errorf("invalid bulk length %q", lenLine)
		}
		buf := make([]byte, n+2)
		if _, err := io.ReadFull(r, buf); err != nil {
			return nil, err
		}
		args[i] = string(buf[:n])
	}
	return args, nil
}

func writeRESPSimple(bw *bufio.Writer, s string) error {
	if _, err := fmt.Fprintf(bw, "+%s\r\n", s); err != nil {
		return err
	}
	return bw.Flush()
}

func writeRESPError(bw *bufio.Writer, msg string) error {
	if _, err := fmt.Fprintf(bw, "-%s\r\n", msg); err != nil {
		return err
	}
	return bw.Flush()
}

func writeRESPInt(bw *bufio.Writer, n int64) error {
	if _, err := fmt.Fprintf(bw, ":%d\r\n", n); err != nil {
		return err
	}
	return bw.Flush()
}

func writeRESPNull(bw *bufio.Writer) error {
	if _, err := bw.WriteString("$-1\r\n"); err != nil {
		return err
	}
	return bw.Flush()
}

func writeRESPBulk(bw *bufio.Writer, s string) error {
	if _, err := fmt.Fprintf(bw, "$%d\r\n%s\r\n", len(s), s); err != nil {
		return err
	}
	return bw.Flush()
}

func writeRESPArray(bw *bufio.Writer, items []string) error {
	if _, err := fmt.Fprintf(bw, "*%d\r\n", len(items)); err != nil {
		return err
	}
	for _, s := range items {
		if _, err := fmt.Fprintf(bw, "$%d\r\n%s\r\n", len(s), s); err != nil {
			return err
		}
	}
	return bw.Flush()
}
