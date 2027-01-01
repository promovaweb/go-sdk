package sdkmcp

import (
	"context"
	"fmt"
	"os"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// RunStdio serves the MCP server over standard input and output until ctx is
// cancelled or the client closes stdin.
//
// Only MCP JSON-RPC protocol frames are written to stdout; startup diagnostics
// and usage logs go exclusively to stderr.
func (s *Server) RunStdio(ctx context.Context) error {
	return s.RunTransport(ctx, &mcp.StdioTransport{})
}

// ConnectStdio connects a local STDIO transport session and marks it as local
// so it may operate without an external auth.Identity.
//
// Sessions connected directly via MCPServer().Connect are NOT marked local and
// require a valid, non-expired auth.Identity in the request context.
func (s *Server) ConnectStdio(ctx context.Context, transport mcp.Transport) (*mcp.ServerSession, error) {
	ss, err := s.mcpServer.Connect(ctx, transport, nil)
	if err != nil {
		return nil, err
	}
	s.markLocalSession(ss)
	return ss, nil
}

// RunTransport serves the MCP server over the provided local mcp.Transport
// until ctx is cancelled or the transport closes.
//
// Startup diagnostics are written to the configured stderr writer, never stdout.
func (s *Server) RunTransport(ctx context.Context, transport mcp.Transport) error {
	fmt.Fprintf(s.stderr, "%s %s: mcp server running over stdio (pid %d)\n", s.branding.Name, s.branding.Version, os.Getpid())
	ss, err := s.ConnectStdio(ctx, transport)
	if err != nil {
		if ctx.Err() != nil {
			return nil //nolint:nilerr // context cancellation shuts down STDIO cleanly
		}
		return err
	}
	defer s.unmarkLocalSession(ss)

	var waitErr error
	waitDone := make(chan struct{})
	go func() {
		waitErr = ss.Wait()
		close(waitDone)
	}()

	select {
	case <-ctx.Done():
		_ = ss.Close()
		<-waitDone
		return nil
	case <-waitDone:
		return waitErr
	}
}
