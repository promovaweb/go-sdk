package redis

import (
	"bufio"
	"context"
	"errors"
	"strings"
	"testing"
)

func TestRESPParserTypes(t *testing.T) {
	tests := []struct {
		name    string
		wire    string
		want    any
		wantErr bool
	}{
		{name: "simple string", wire: "+OK\r\n", want: "OK"},
		{name: "error", wire: "-ERR boom\r\n", wantErr: true},
		{name: "integer", wire: ":42\r\n", want: int64(42)},
		{name: "bulk string", wire: "$5\r\nhello\r\n", want: "hello"},
		{name: "empty bulk", wire: "$0\r\n\r\n", want: ""},
		{name: "null bulk", wire: "$-1\r\n", want: nil},
		{name: "null array", wire: "*-1\r\n", want: nil},
		{name: "resp3 null", wire: "_\r\n", want: nil},
		{name: "resp3 bool true", wire: "#t\r\n", want: true},
		{name: "resp3 bool false", wire: "#f\r\n", want: false},
		{name: "resp3 double", wire: ",3.14\r\n", want: 3.14},
		{name: "resp3 blob error", wire: "!8\r\nERR fail\r\n", wantErr: true},
		{name: "resp3 verbatim", wire: "=9\r\ntxt:hello\r\n", want: "hello"},
		{name: "malformed prefix", wire: "?wat\r\n", wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := readReply(bufio.NewReader(strings.NewReader(tc.wire)))
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got %v", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %#v (%T), want %#v (%T)", got, got, tc.want, tc.want)
			}
		})
	}
}

func TestRESPParserArrayAndMap(t *testing.T) {
	arr, err := readReply(bufio.NewReader(strings.NewReader("*3\r\n$3\r\nfoo\r\n:7\r\n$-1\r\n")))
	if err != nil {
		t.Fatalf("read array: %v", err)
	}
	slice, ok := arr.([]any)
	if !ok || len(slice) != 3 {
		t.Fatalf("unexpected array: %#v", arr)
	}
	if slice[0] != "foo" || slice[1] != int64(7) || slice[2] != nil {
		t.Fatalf("unexpected elements: %#v", slice)
	}

	mVal, err := readReply(bufio.NewReader(strings.NewReader("%1\r\n$1\r\na\r\n:9\r\n")))
	if err != nil {
		t.Fatalf("read map: %v", err)
	}
	m, ok := mVal.(map[string]any)
	if !ok || m["a"] != int64(9) {
		t.Fatalf("unexpected map: %#v", mVal)
	}
}

func TestRESPClientAuthSelectAndClosed(t *testing.T) {
	srv := startMockRedis(t, "admin", "secret")

	// Wrong password must fail during DialClient.
	if _, err := DialClient(Config{
		Addr:     srv.Addr(),
		Username: "admin",
		Password: "wrong",
	}); err == nil {
		t.Fatal("expected auth failure with wrong password")
	}

	// Valid ACL auth + SELECT DB 2.
	client, err := DialClient(Config{
		Addr:     srv.Addr(),
		Username: "admin",
		Password: "secret",
		DB:       2,
	})
	if err != nil {
		t.Fatalf("dial client: %v", err)
	}

	ctx := t.Context()
	pong, err := client.Do(ctx, "PING")
	if err != nil || pong != "PONG" {
		t.Fatalf("PING = %v, %v; want PONG, nil", pong, err)
	}

	// Server error keeps connection usable.
	_, err = client.Do(ctx, "NO_SUCH_CMD")
	var replyErr *ReplyError
	if !errors.As(err, &replyErr) {
		t.Fatalf("expected ReplyError, got %v", err)
	}
	if pong, err := client.Do(ctx, "PING", "ok"); err != nil || pong != "ok" {
		t.Fatalf("PING after error = %v, %v; want ok, nil", pong, err)
	}

	// Cancelled context returns context.Canceled.
	cctx, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := client.Do(cctx, "PING"); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}

	// Close prevents further commands.
	if err := client.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	if _, err := client.Do(ctx, "PING"); !errors.Is(err, ErrClientClosed) {
		t.Fatalf("expected ErrClientClosed, got %v", err)
	}
}
