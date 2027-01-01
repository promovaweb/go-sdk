package herdrcore

import (
	"bufio"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"sync"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/connectors/herdr/internal/rpctest"
)

// contractMap is a shorthand alias for decoded OpenRPC JSON objects.
type contractMap = map[string]any

// contractExceptions lists the only accepted divergences between the SDK and
// openrpc/openrpc.json. Every entry must explain why it is intentional.
var contractExceptions = map[string]string{
	// rpc.discover returns an opaque OpenRPC document (arbitrary JSON object)
	// represented as json.RawMessage so every upstream field is preserved.
	"response_opaque:rpc.discover": "rpc.discover returns raw OpenRPC JSON document as json.RawMessage",
}

// TestOpenRPCContract exercises all 36 OpenRPC methods across every service on
// Client against synthetic JSON-RPC servers driven directly by
// openrpc/openrpc.json. For each method it verifies:
//   - method name exists in openrpc/openrpc.json;
//   - every sent parameter name is declared in OpenRPC and all required
//     parameters are sent;
//   - every declared response property synthesized from OpenRPC survives
//     unmarshaling into the SDK response struct and re-marshaling with json.Marshal;
//   - all 36 methods in openrpc/openrpc.json are exercised (zero unimplemented).
func TestOpenRPCContract(t *testing.T) {
	t.Parallel()

	rawSpec, err := os.ReadFile(filepath.Join("openrpc", "openrpc.json"))
	if err != nil {
		t.Fatalf("read openrpc/openrpc.json: %v", err)
	}
	var spec contractMap
	if err = json.Unmarshal(rawSpec, &spec); err != nil {
		t.Fatalf("parse openrpc/openrpc.json: %v", err)
	}

	methodsByName := loadOpenRPCMethods(spec)
	if len(methodsByName) != 36 {
		t.Fatalf("loaded %d methods from openrpc/openrpc.json, want 36", len(methodsByName))
	}

	var (
		mu           sync.Mutex
		hit          = make(map[string]bool, len(methodsByName))
		findings     []string
		lastResponse any
	)
	markHit := func(method string) {
		mu.Lock()
		hit[method] = true
		mu.Unlock()
	}
	record := func(excKey, format string, args ...any) {
		if excKey != "" {
			if _, ok := contractExceptions[excKey]; ok {
				return
			}
		}
		mu.Lock()
		findings = append(findings, fmt.Sprintf(format, args...))
		mu.Unlock()
	}

	srv := rpctest.NewMemoryServer(t)
	for name, methodObj := range methodsByName {
		mName := name
		mObj := methodObj
		srv.Handle(mName, func(_ context.Context, params json.RawMessage) (any, error) {
			markHit(mName)
			checkOpenRPCParams(mName, mObj, params, record)
			resp := synthesizeOpenRPCResult(spec, mName, mObj)
			if mName == "machine.exec" {
				if m, ok := resp.(map[string]any); ok {
					m["stdout"] = base64.StdEncoding.EncodeToString([]byte("sample"))
					m["stderr"] = base64.StdEncoding.EncodeToString([]byte("sample"))
				}
			}
			mu.Lock()
			lastResponse = resp
			mu.Unlock()
			return resp, nil
		})
	}

	client, err := NewClient(
		WithAutoHello(false),
		WithDialFunc(func(_ context.Context) (net.Conn, error) {
			return srv.ClientConn(), nil
		}),
	)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	defer func() { _ = client.Close() }()

	ctx := context.Background()
	verify := func(callName, method string, got any, callErr error) {
		t.Helper()
		if callErr != nil {
			record("", "%s (%s): unexpected error: %v", callName, method, callErr)
			return
		}
		if _, opaque := contractExceptions["response_opaque:"+method]; opaque {
			return
		}
		mu.Lock()
		want := lastResponse
		mu.Unlock()
		checkResponseRoundTrip(callName, got, want, record)
	}

	gen := ProtocolGeneration
	framed := false
	callsYou := "peer"
	s := "sample"
	b := true
	lines := uint64(50)
	dur := 5 * time.Second
	ifIdle := IfIdle
	childrenAll := ChildrenAll

	{
		res, err := client.Hello(ctx, &HelloOptions{
			Generation: &gen,
			Framed:     &framed,
			Core:       &CoreInfo{ID: "c1", Name: "host"},
			CallsYou:   &callsYou,
			Features:   []string{"automatic_input"},
		})
		verify("Client.Hello", "hello", res, err)
	}
	{
		res, err := client.Discover(ctx)
		verify("Client.Discover", "rpc.discover", res, err)
	}
	{
		res, err := client.Server.Status(ctx)
		verify("Server.Status", "server.status", res, err)
	}
	{
		res, err := client.Server.Stop(ctx)
		verify("Server.Stop", "server.stop", res, err)
	}
	{
		res, err := client.Server.Restart(ctx, &RestartOptions{
			Environment: map[string]string{"PATH": "/usr/bin"},
		})
		verify("Server.Restart", "server.restart", res, err)
	}
	{
		res, err := client.Templates.List(ctx)
		verify("Templates.List", "templates.list", res, err)
	}
	{
		res, err := client.Terminals.Run(ctx, &RunOptions{
			Argv:          []string{"sh"},
			Caller:        &s,
			Cwd:           &s,
			DieWithParent: &b,
			Display:       &Display{BG: &s, FG: &s, Cursor: &s, Cell: &[2]uint32{8, 16}},
			Env:           map[string]string{"K": "V"},
			Keep:          &b,
			Labels:        map[string]string{"role": "test"},
			Line:          &s,
			Name:          &s,
			NoNotify:      &b,
			NoParent:      &b,
			On:            &s,
			OutliveParent: &b,
			Parent:        &s,
			RemoveOnExit:  &b,
			Size:          &InitialSize{Cols: 80, Rows: 24},
			Timeout:       &dur,
			Wait:          &b,
		})
		verify("Terminals.Run", "terminal.run", res, err)
	}
	{
		res, err := client.Terminals.List(ctx, &ListOptions{
			All:    &b,
			Labels: map[string]string{"role": "test"},
		})
		verify("Terminals.List", "terminal.list", res, err)
	}
	{
		res, err := client.Terminals.Get(ctx, "t1", &GetOptions{Caller: &s})
		verify("Terminals.Get", "terminal.get", res, err)
	}
	{
		res, err := client.Terminals.Kill(ctx, "t1", &KillOptions{Caller: &s})
		verify("Terminals.Kill", "terminal.kill", res, err)
	}
	{
		res, err := client.Terminals.Remove(ctx, "t1", &RemoveOptions{Caller: &s})
		verify("Terminals.Remove", "terminal.rm", res, err)
	}
	{
		res, err := client.Terminals.Keep(ctx, "t1", true)
		verify("Terminals.Keep", "terminal.keep", res, err)
	}
	{
		res, err := client.Terminals.Label(ctx, "t1", map[string]string{"env": "dev"})
		verify("Terminals.Label", "terminal.label", res, err)
	}
	{
		res, err := client.Terminals.Read(ctx, "t1", &ReadOptions{Lines: &lines, Caller: &s})
		verify("Terminals.Read", "terminal.read", res, err)
	}
	{
		res, err := client.Terminals.Send(ctx, "t1", "hello", &SendOptions{
			Caller:  &s,
			Force:   &b,
			If:      &ifIdle,
			Wait:    &b,
			Timeout: &dur,
		})
		verify("Terminals.Send", "terminal.send", res, err)
	}
	{
		res, err := client.Terminals.Wait(ctx, &WaitOptions{
			Terminal: &s,
			Caller:   &s,
			Children: &childrenAll,
			Output:   &s,
			Timeout:  &dur,
		})
		verify("Terminals.Wait", "terminal.wait", res, err)
	}
	{
		res, err := client.Terminals.Keys(ctx, "t1", []string{"enter"}, &KeysOptions{Caller: &s})
		verify("Terminals.Keys", "terminal.keys", res, err)
	}
	{
		res, err := client.Terminals.Interrupt(ctx, "t1", &InterruptOptions{Timeout: &dur})
		verify("Terminals.Interrupt", "terminal.interrupt", res, err)
	}
	{
		// events.subscribe opens a dedicated connection, so give it its own
		// in-memory rpctest server rather than sharing srv's single net.Pipe.
		evMethod := methodsByName["events.subscribe"]
		evSrv := rpctest.NewMemoryServer(t)
		evSrv.Handle("events.subscribe", func(_ context.Context, params json.RawMessage) (any, error) {
			markHit("events.subscribe")
			checkOpenRPCParams("events.subscribe", evMethod, params, record)
			return synthesizeOpenRPCResult(spec, "events.subscribe", evMethod), nil
		})
		evClient, evClientErr := NewClient(
			WithAutoHello(false),
			WithDialFunc(func(_ context.Context) (net.Conn, error) {
				return evSrv.ClientConn(), nil
			}),
		)
		if evClientErr != nil {
			t.Fatalf("NewClient(events contract) error = %v", evClientErr)
		}
		defer func() { _ = evClient.Close() }()

		var snap *SnapshotEvent
		var subErr error
		for ev, err := range evClient.Events.Subscribe(ctx, SubscribeParams{
			Terminal:   &s,
			ChildrenOf: &s,
			Labels:     map[string]string{"env": "dev"},
			Docs:       []string{"app-*"},
		}) {
			if err != nil {
				subErr = err
				break
			}
			snap = ev.Snapshot
			break
		}
		if subErr != nil {
			record("", "Events.Subscribe (events.subscribe): unexpected error: %v", subErr)
		} else if snap == nil {
			record("", "Events.Subscribe (events.subscribe): missing initial snapshot")
		}
	}
	{
		// terminal.attach requires framed binary mode on channel 0.
		attMethod := methodsByName["terminal.attach"]
		attClient, attClientErr := NewClient(WithDialFunc(func(_ context.Context) (net.Conn, error) {
			a, b := net.Pipe()
			go func() {
				defer func() { _ = b.Close() }()
				br := bufio.NewReader(b)
				line, rErr := br.ReadBytes('\n')
				if rErr != nil {
					return
				}
				var hReq struct {
					ID json.RawMessage `json:"id"`
				}
				_ = json.Unmarshal(line, &hReq)
				hResp, _ := json.Marshal(map[string]any{
					"jsonrpc": "2.0",
					"id":      hReq.ID,
					"result": HelloResult{
						Generation: ProtocolGeneration,
						Version:    "0.1.23-contract",
						Core:       CoreInfo{ID: "c", Name: "c"},
						Framed:     true,
						Methods:    []string{"hello", "terminal.attach"},
						Features:   []string{"automatic_input", "resize_notifications"},
					},
				})
				_, _ = b.Write(append(hResp, '\n'))

				_, _, p, fErr := readBinaryFrame(br, MaxAttachFrameBytes)
				if fErr != nil {
					return
				}
				var aReq struct {
					ID     json.RawMessage `json:"id"`
					Method string          `json:"method"`
					Params json.RawMessage `json:"params"`
				}
				_ = json.Unmarshal(p, &aReq)
				markHit("terminal.attach")
				checkOpenRPCParams("terminal.attach", attMethod, aReq.Params, record)
				synth := synthesizeOpenRPCResult(spec, "terminal.attach", attMethod)
				aResp, _ := json.Marshal(map[string]any{
					"jsonrpc": "2.0",
					"id":      aReq.ID,
					"result":  synth,
				})
				_ = writeBinaryFrame(b, 0, FrameData, aResp)
				// Wait for client CLOSE frame on detach.
				for {
					ch, kind, _, dErr := readBinaryFrame(br, MaxAttachFrameBytes)
					if dErr != nil {
						return
					}
					if kind == FrameClose {
						_ = writeBinaryFrame(b, ch, FrameClose, nil)
						return
					}
				}
			}()
			return a, nil
		}))
		if attClientErr != nil {
			t.Fatalf("NewClient(attach contract) error = %v", attClientErr)
		}
		defer func() { _ = attClient.Close() }()

		hist := uint(10)
		sess, attErr := attClient.Terminals.Attach(ctx, AttachParams{
			Terminal:            "t1",
			Cols:                80,
			Rows:                24,
			Caller:              &s,
			Display:             &Display{FG: &s, BG: &s, Cursor: &s, Cell: &[2]uint32{8, 16}},
			History:             &hist,
			Observe:             &b,
			ResizeNotifications: &b,
			Resumed:             &b,
		})
		if attErr != nil {
			record("", "Terminals.Attach (terminal.attach): unexpected error: %v", attErr)
		} else {
			_ = sess.Close()
		}
	}
	{
		// Plain-mode file, document, put, exec, and machine methods.
		u := uint64(1)
		{
			res, callErr := client.Files.Read(ctx, "a.txt", &FileReadOptions{Cwd: &s, Offset: &u, Limit: &u, On: &s})
			verify("Files.Read", "file.read", res, callErr)
		}
		{
			res, callErr := client.Files.Write(ctx, "a.txt", []byte("hi"), &FileWriteOptions{Cwd: &s, On: &s})
			verify("Files.Write", "file.write", res, callErr)
		}
		{
			res, callErr := client.Files.Edit(ctx, "a.txt", []FileEdit{{Old: "a", New: "b"}}, &FileEditOptions{Cwd: &s, On: &s})
			verify("Files.Edit", "file.edit", res, callErr)
		}
		{
			res, callErr := client.Documents.Get(ctx, "state", &DocGetOptions{On: &s})
			verify("Documents.Get", "doc.get", res, callErr)
		}
		{
			res, callErr := client.Documents.Set(ctx, "state", map[string]string{"k": "v"}, 0, &DocSetOptions{On: &s})
			verify("Documents.Set", "doc.set", res, callErr)
		}
		{
			res, callErr := client.Terminals.Put(ctx, "t1", "a.png", []byte("png"))
			verify("Terminals.Put", "terminal.put", res, callErr)
		}
		{
			res, callErr := client.Machines.Exec(ctx, []string{"echo", "hi"}, &ExecOptions{
				Cwd:     &s,
				Env:     map[string]string{"K": "V"},
				Input:   []byte("in"),
				On:      &s,
				Timeout: &dur,
			})
			verify("Machines.Exec", "machine.exec", res, callErr)
		}
		{
			res, callErr := client.Machines.Add(ctx, &MachineAddOptions{
				Name:      &s,
				Session:   &s,
				Target:    &s,
				Temporary: &b,
				Via:       &s,
			})
			verify("Machines.Add", "machine.add", res, callErr)
		}
		{
			res, callErr := client.Machines.List(ctx)
			verify("Machines.List", "machine.list", res, callErr)
		}
		{
			res, callErr := client.Machines.Connect(ctx, "vps")
			verify("Machines.Connect", "machine.connect", res, callErr)
		}
		{
			res, callErr := client.Machines.Rename(ctx, "vps", "prod")
			verify("Machines.Rename", "machine.rename", res, callErr)
		}
		{
			res, callErr := client.Machines.Remove(ctx, "prod")
			verify("Machines.Remove", "machine.rm", res, callErr)
		}
	}
	{
		// The four chunked upload methods require framed binary mode on a
		// dedicated connection per upload session.
		transferID := "0123456789abcdef"
		var framedLast any
		upClient, upClientErr := NewClient(WithDialFunc(func(_ context.Context) (net.Conn, error) {
			a, bConn := net.Pipe()
			go func() {
				defer func() { _ = bConn.Close() }()
				br := bufio.NewReader(bConn)
				line, rErr := readBoundedPlainLine(br, MaxAttachFrameBytes)
				if rErr != nil {
					return
				}
				var hReq struct {
					ID json.RawMessage `json:"id"`
				}
				_ = json.Unmarshal(line, &hReq)
				hResp, _ := json.Marshal(map[string]any{
					"jsonrpc": "2.0",
					"id":      hReq.ID,
					"result": HelloResult{
						Generation: ProtocolGeneration,
						Version:    "0.1.23-contract",
						Core:       CoreInfo{ID: "c", Name: "c"},
						Framed:     true,
						Methods:    []string{"hello", "terminal.put_begin", "terminal.put_chunk", "terminal.put_finish", "terminal.put_abort"},
						Features:   []string{},
					},
				})
				if writeFull(bConn, append(hResp, '\n')) != nil {
					return
				}

				for {
					ch, kind, body, fErr := readBinaryFrame(br, MaxAttachFrameBytes)
					if fErr != nil {
						return
					}
					if ch != 0 || kind != FrameData {
						continue
					}
					var req struct {
						ID     json.RawMessage `json:"id"`
						Method string          `json:"method"`
						Params json.RawMessage `json:"params"`
					}
					if json.Unmarshal(body, &req) != nil {
						return
					}
					mObj, ok := methodsByName[req.Method]
					if !ok {
						record("", "unknown framed method %q", req.Method)
						return
					}
					markHit(req.Method)
					checkOpenRPCParams(req.Method, mObj, req.Params, record)
					resp := synthesizeOpenRPCResult(spec, req.Method, mObj)
					switch req.Method {
					case "terminal.put_begin":
						if m, ok := resp.(map[string]any); ok {
							m["transfer"] = transferID
						}
					case "terminal.put_chunk", "terminal.put_finish":
						if m, ok := resp.(map[string]any); ok {
							m["bytes"] = float64(3)
						}
					}
					mu.Lock()
					framedLast = resp
					mu.Unlock()
					reply, _ := json.Marshal(map[string]any{
						"jsonrpc": "2.0",
						"id":      req.ID,
						"result":  resp,
					})
					if writeBinaryFrame(bConn, 0, FrameData, reply) != nil {
						return
					}
				}
			}()
			return a, nil
		}))
		if upClientErr != nil {
			t.Fatalf("NewClient(upload contract) error = %v", upClientErr)
		}
		defer func() { _ = upClient.Close() }()

		up, openErr := upClient.Terminals.OpenUpload(ctx, "t1", "a.png", 3, &UploadOptions{TransferID: transferID})
		if openErr != nil {
			record("", "Terminals.OpenUpload (terminal.put_begin): unexpected error: %v", openErr)
		} else {
			piece, chunkErr := up.WriteChunk(ctx, []byte("png"))
			if chunkErr != nil {
				record("", "Upload.WriteChunk (terminal.put_chunk): unexpected error: %v", chunkErr)
			} else {
				mu.Lock()
				want := framedLast
				mu.Unlock()
				checkResponseRoundTrip("Upload.WriteChunk", piece, want, record)
			}
			fin, finErr := up.Finish(ctx)
			if finErr != nil {
				record("", "Upload.Finish (terminal.put_finish): unexpected error: %v", finErr)
			} else {
				mu.Lock()
				want := framedLast
				mu.Unlock()
				checkResponseRoundTrip("Upload.Finish", fin, want, record)
			}
		}
		up2, openErr2 := upClient.Terminals.OpenUpload(ctx, "t1", "b.png", 3, &UploadOptions{TransferID: transferID})
		if openErr2 != nil {
			record("", "Terminals.OpenUpload (for abort): unexpected error: %v", openErr2)
		} else if abortErr := up2.Abort(ctx); abortErr != nil {
			record("", "Upload.Abort (terminal.put_abort): unexpected error: %v", abortErr)
		}
	}

	// Verify all 36 OpenRPC methods were exercised.
	var names []string
	for name := range methodsByName {
		names = append(names, name)
	}
	sort.Strings(names)
	mu.Lock()
	for _, name := range names {
		if !hit[name] {
			findings = append(findings, fmt.Sprintf("openrpc method %q was not exercised by TestOpenRPCContract", name))
		}
	}
	mu.Unlock()

	if len(findings) > 0 {
		for _, f := range findings {
			t.Error(f)
		}
	}
}

// loadOpenRPCMethods indexes OpenRPC methods by name.
func loadOpenRPCMethods(spec contractMap) map[string]contractMap {
	rawMethods, _ := spec["methods"].([]any)
	out := make(map[string]contractMap, len(rawMethods))
	for _, item := range rawMethods {
		m, ok := item.(contractMap)
		if !ok {
			continue
		}
		if name, ok := m["name"].(string); ok {
			out[name] = m
		}
	}
	return out
}

// checkOpenRPCParams validates sent parameter names and required parameters
// against the OpenRPC method descriptor.
func checkOpenRPCParams(method string, mObj contractMap, raw json.RawMessage, record func(string, string, ...any)) {
	declared := map[string]bool{}
	required := map[string]bool{}
	if params, ok := mObj["params"].([]any); ok {
		for _, p := range params {
			pm, ok := p.(contractMap)
			if !ok {
				continue
			}
			name, _ := pm["name"].(string)
			declared[name] = true
			if req, _ := pm["required"].(bool); req {
				required[name] = true
			}
		}
	}

	sent := map[string]any{}
	if len(raw) > 0 && string(raw) != "null" {
		if err := json.Unmarshal(raw, &sent); err != nil {
			record("", "method %s: params is not a JSON object: %v", method, err)
			return
		}
	}

	for name := range sent {
		if !declared[name] {
			record("unknown_param:"+method+":"+name, "method %s: sent undeclared param %q", method, name)
		}
	}
	for name := range required {
		if _, ok := sent[name]; !ok {
			record("missing_param:"+method+":"+name, "method %s: missing required param %q", method, name)
		}
	}
}

// synthesizeOpenRPCResult builds a deterministic synthetic JSON response
// matching the OpenRPC method's result schema.
func synthesizeOpenRPCResult(spec contractMap, method string, mObj contractMap) any {
	if method == "rpc.discover" {
		return map[string]any{"openrpc": "1.3.2", "info": map[string]any{"title": "herdr-core", "version": "0.1.23"}, "methods": []any{}}
	}
	resObj, _ := mObj["result"].(contractMap)
	schema, _ := resObj["schema"].(contractMap)
	val := synthesizeSchema(spec, schema, 0)
	if method == "hello" {
		if m, ok := val.(map[string]any); ok {
			m["generation"] = float64(ProtocolGeneration)
			allMethods := make([]any, 0, 36)
			for name := range loadOpenRPCMethods(spec) {
				allMethods = append(allMethods, name)
			}
			m["methods"] = allMethods
		}
	}
	return val
}

// synthesizeSchema recursively generates a representative JSON value for a
// JSON Schema node, resolving local $ref and anyOf.
func synthesizeSchema(spec contractMap, schema contractMap, depth int) any {
	if schema == nil || depth > 8 {
		return nil
	}
	if ref, ok := schema["$ref"].(string); ok {
		return synthesizeSchema(spec, resolveRef(spec, ref), depth+1)
	}
	if anyOf, ok := schema["anyOf"].([]any); ok && len(anyOf) > 0 {
		for _, item := range anyOf {
			sub, ok := item.(contractMap)
			if !ok {
				continue
			}
			if t, _ := sub["type"].(string); t == "null" {
				continue
			}
			return synthesizeSchema(spec, sub, depth+1)
		}
	}
	if enum, ok := schema["enum"].([]any); ok && len(enum) > 0 {
		return enum[0]
	}

	typ := primarySchemaType(schema["type"])
	switch typ {
	case "object":
		out := map[string]any{}
		if props, ok := schema["properties"].(contractMap); ok {
			for k, rawProp := range props {
				propSchema, _ := rawProp.(contractMap)
				out[k] = synthesizeSchema(spec, propSchema, depth+1)
			}
		} else if addProps, ok := schema["additionalProperties"].(contractMap); ok {
			out["sample_key"] = synthesizeSchema(spec, addProps, depth+1)
		}
		return out
	case "array":
		if depth >= 6 {
			return []any{}
		}
		itemSchema, _ := schema["items"].(contractMap)
		minItems := 1
		if mi, ok := schema["minItems"].(float64); ok && int(mi) > minItems {
			minItems = int(mi)
		}
		arr := make([]any, minItems)
		for i := range arr {
			arr[i] = synthesizeSchema(spec, itemSchema, depth+1)
		}
		return arr
	case "string":
		return "sample"
	case "integer":
		return float64(1)
	case "number":
		return float64(1.5)
	case "boolean":
		return true
	default:
		return "sample"
	}
}

// primarySchemaType extracts the primary non-null JSON Schema type string.
func primarySchemaType(raw any) string {
	switch v := raw.(type) {
	case string:
		return v
	case []any:
		for _, item := range v {
			if s, ok := item.(string); ok && s != "null" {
				return s
			}
		}
	}
	return ""
}

// resolveRef resolves a local JSON Pointer (#/components/schemas/Name).
func resolveRef(spec contractMap, ref string) contractMap {
	const prefix = "#/components/schemas/"
	if len(ref) <= len(prefix) || ref[:len(prefix)] != prefix {
		return nil
	}
	name := ref[len(prefix):]
	comps, _ := spec["components"].(contractMap)
	schemas, _ := comps["schemas"].(contractMap)
	target, _ := schemas[name].(contractMap)
	return target
}

// checkResponseRoundTrip compares the re-marshaled Go struct against the
// synthetic OpenRPC response to ensure no declared fields were dropped.
func checkResponseRoundTrip(callName string, got, want any, record func(string, string, ...any)) {
	gotBytes, err := json.Marshal(got)
	if err != nil {
		record("", "%s: json.Marshal(got) error: %v", callName, err)
		return
	}
	wantBytes, err := json.Marshal(want)
	if err != nil {
		record("", "%s: json.Marshal(want) error: %v", callName, err)
		return
	}
	var gotVal, wantVal any
	_ = json.Unmarshal(gotBytes, &gotVal)
	_ = json.Unmarshal(wantBytes, &wantVal)
	compareJSONTree(callName, "", gotVal, wantVal, record)
}

// compareJSONTree recursively checks that every key present in want also
// appears with a matching value in got.
func compareJSONTree(callName, path string, got, want any, record func(string, string, ...any)) {
	switch w := want.(type) {
	case map[string]any:
		g, ok := got.(map[string]any)
		if !ok {
			record("", "%s %s: got %T, want object", callName, path, got)
			return
		}
		for k, wv := range w {
			childPath := path + "." + k
			gv, exists := g[k]
			if !exists {
				record("missing_field:"+callName+":"+childPath, "%s: response dropped OpenRPC field %s", callName, childPath)
				continue
			}
			compareJSONTree(callName, childPath, gv, wv, record)
		}
	case []any:
		g, ok := got.([]any)
		if !ok {
			record("", "%s %s: got %T, want array", callName, path, got)
			return
		}
		if len(w) > 0 && len(g) > 0 {
			compareJSONTree(callName, path+"[]", g[0], w[0], record)
		}
	default:
		if !reflect.DeepEqual(got, want) {
			record("value_changed:"+callName+":"+path, "%s %s: got %#v, want %#v", callName, path, got, want)
		}
	}
}
