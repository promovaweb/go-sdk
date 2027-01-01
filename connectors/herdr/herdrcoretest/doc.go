// Package herdrcoretest provides an in-memory fake herdr-core server for
// deterministic testing of applications built with
// [github.com/promovaweb/go-sdk/connectors/herdr].
//
// The fake server communicates strictly over in-memory [net.Pipe] connections
// in plain JSON-RPC 2.0 mode and never opens a real Unix socket or starts an
// external `hc` process. It implements all 31 plain-mode RPC methods (hello,
// rpc.discover, server.*, templates.list, terminal.* including terminal.put,
// events.subscribe, file.*, doc.* with optimistic version conflicts, and
// machine.* including machine.exec). Binary-framed methods (terminal.attach
// and chunked uploads terminal.put_begin/put_chunk/put_finish/put_abort) are
// outside plain-mode rpctest and return [herdrcore.ErrNeedsFramed].
package herdrcoretest
