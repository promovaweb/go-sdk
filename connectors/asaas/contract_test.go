package asaas

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
)

// contractMap is a shorthand alias for decoded OpenAPI and JSON objects.
type contractMap = map[string]any

// contractOperation represents one HTTP method and path template from
// openapi/openapi.json.
type contractOperation struct {
	// method is the uppercase HTTP verb (GET, POST, PUT, DELETE, PATCH).
	method string
	// segments holds path split by "/" for template matching.
	segments []string
	// raw is the raw OpenAPI operation object.
	raw contractMap
	// path is the full OpenAPI path template (e.g. "/v3/payments/{id}").
	path string
}

// contractExceptions lists the only accepted divergences between the SDK and
// Asaas's OpenAPI specification. Every entry must explain why the divergence is
// intentional.
var contractExceptions = map[string]string{
	// These five list endpoints return paginated list envelopes (hasMore,
	// totalCount, limit, offset) in production, but Asaas's OpenAPI omits the
	// limit and offset query parameters from their parameter lists.
	"unknown_query:GET /v3/customers/{id}/notifications:limit":       "paginated list endpoint omits limit in OpenAPI",
	"unknown_query:GET /v3/customers/{id}/notifications:offset":      "paginated list endpoint omits offset in OpenAPI",
	"unknown_query:GET /v3/installments/{id}/payments:limit":         "paginated list endpoint omits limit in OpenAPI",
	"unknown_query:GET /v3/installments/{id}/payments:offset":        "paginated list endpoint omits offset in OpenAPI",
	"unknown_query:GET /v3/pix/automatic/paymentInstructions:limit":  "paginated list endpoint omits limit in OpenAPI",
	"unknown_query:GET /v3/pix/automatic/paymentInstructions:offset": "paginated list endpoint omits offset in OpenAPI",
	"unknown_query:GET /v3/subscriptions/{id}/payments:limit":        "paginated list endpoint omits limit in OpenAPI",
	"unknown_query:GET /v3/subscriptions/{id}/payments:offset":       "paginated list endpoint omits offset in OpenAPI",
	"unknown_query:GET /v3/transfers:limit":                          "paginated list endpoint omits limit in OpenAPI",
	"unknown_query:GET /v3/transfers:offset":                         "paginated list endpoint omits offset in OpenAPI",
	// InstallmentPaymentDeletedDTO declares type "string" with integer example 1;
	// the live API returns an integer installment number.
	"value_changed:c.Installments.DeletePayments:.deletedPayments[].installmentNumber": `OpenAPI declares type "string" with integer example 1`,
}

// TestOpenAPIContract calls every non-iterator method across all services on
// Client against a synthetic HTTP server driven by openapi/openapi.json. For
// each operation it verifies:
//   - HTTP method and path template match an OpenAPI operation;
//   - query parameters match the operation's declared query parameters;
//   - JSON and multipart request bodies contain every declared property and no
//     undeclared response-only fields;
//   - decoded Go responses preserve every declared response property;
//   - every operation in openapi/openapi.json is exercised by at least one
//     service method.
func TestOpenAPIContract(t *testing.T) {
	t.Parallel()

	rawSpec, err := os.ReadFile(filepath.Join("openapi", "openapi.json"))
	if err != nil {
		t.Fatalf("read openapi/openapi.json: %v", err)
	}
	var spec contractMap
	if err = json.Unmarshal(rawSpec, &spec); err != nil {
		t.Fatalf("parse openapi/openapi.json: %v", err)
	}

	ops := loadContractOperations(spec)
	if len(ops) == 0 {
		t.Fatal("loaded 0 operations from openapi/openapi.json")
	}

	hit := make(map[string]bool, len(ops))
	var (
		currentCall  string
		lastResponse any
		findings     []string
	)
	record := func(excKey, format string, args ...any) {
		if excKey != "" {
			if _, ok := contractExceptions[excKey]; ok {
				return
			}
		}
		findings = append(findings, fmt.Sprintf(format, args...))
	}

	var nullOptionalMode bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		lastResponse = nil
		op := matchContractOperation(ops, r.Method, r.URL.Path)
		if op == nil {
			record("", "unmatched route %s: %s %s", currentCall, r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		opKey := op.method + " " + op.path
		hit[opKey] = true

		checkContractQuery(spec, op, r, currentCall, opKey, record)
		checkContractRequestBody(spec, op, r, currentCall, opKey, record)
		if nullOptionalMode {
			writeContractNullOptionalResponse(spec, op, w)
			return
		}
		lastResponse = writeContractResponse(spec, op, w)
	}))
	defer srv.Close()

	cl, err := NewClient(
		WithBaseURL(srv.URL+"/v3"),
		WithEnvironment(Sandbox),
		WithRetry(NoRetry()),
		WithAuth(APIKeyAuth(NewSecret("$aact_hmlg_contract_test_key"))),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	tempDir := t.TempDir()
	called := 0
	var walkService func(v reflect.Value, prefix string)
	walkService = func(v reflect.Value, prefix string) {
		for i := range v.NumMethod() {
			m := v.Method(i)
			name := v.Type().Method(i).Name
			mt := m.Type()
			if mt.NumOut() < 2 || mt.NumIn() == 0 || strings.HasPrefix(name, "All") {
				continue
			}
			currentCall = prefix + "." + name
			args := buildContractCallArgs(mt, name, prefix, tempDir)
			lastResponse = nil
			out := m.Call(args)
			called++

			if errVal := out[len(out)-1].Interface(); errVal != nil {
				record("", "call error %s: %v", currentCall, errVal)
				continue
			}
			if lastResponse != nil && len(out) == 3 {
				compareContractResponse(lastResponse, out[0].Interface(), currentCall, record)
			}

			// Second pass: verify the operation decodes a response where all
			// optional OpenAPI fields are JSON null.
			nullOptionalMode = true
			nullArgs := buildContractCallArgs(mt, name, prefix, t.TempDir())
			nullOut := m.Call(nullArgs)
			nullOptionalMode = false
			if errVal := nullOut[len(nullOut)-1].Interface(); errVal != nil {
				record("", "null-optionals call error %s: %v", currentCall, errVal)
			}
		}

		elem := v.Elem()
		for i := range elem.NumField() {
			f := elem.Type().Field(i)
			if f.IsExported() && f.Type.Kind() == reflect.Pointer && strings.HasSuffix(f.Type.Elem().Name(), "Service") {
				walkService(elem.Field(i), prefix+"."+f.Name)
			}
		}
	}

	walkService(reflect.ValueOf(cl), "c")

	for _, op := range ops {
		opKey := op.method + " " + op.path
		if !hit[opKey] {
			record("", "unreached OpenAPI operation: %s", opKey)
		}
	}

	if called == 0 {
		t.Fatal("called 0 service methods")
	}

	if len(findings) > 0 {
		sort.Strings(findings)
		prev := ""
		for _, line := range findings {
			if line != prev {
				t.Error(line)
				prev = line
			}
		}
	}
}

// loadContractOperations extracts all HTTP operations from the parsed OpenAPI
// spec.
func loadContractOperations(spec contractMap) []contractOperation {
	paths, _ := spec["paths"].(contractMap)
	var ops []contractOperation
	for path, rawMethods := range paths {
		methods, _ := rawMethods.(contractMap)
		for verb, rawOp := range methods {
			opMap, ok := rawOp.(contractMap)
			if !ok || opMap["responses"] == nil {
				continue
			}
			ops = append(ops, contractOperation{
				method:   strings.ToUpper(verb),
				segments: strings.Split(path, "/"),
				raw:      opMap,
				path:     path,
			})
		}
	}
	return ops
}

// matchContractOperation selects the best-matching OpenAPI operation for
// method and urlPath, preferring literal path segments over "{param}" templates.
func matchContractOperation(ops []contractOperation, method, urlPath string) *contractOperation {
	segs := strings.Split(urlPath, "/")
	var best *contractOperation
	bestScore := -1
	for i := range ops {
		op := &ops[i]
		if op.method != method || len(op.segments) != len(segs) {
			continue
		}
		score := 0
		for j := range segs {
			switch {
			case op.segments[j] == segs[j]:
				score += 2
			case strings.HasPrefix(op.segments[j], "{"):
				score++
			default:
				score = -99
			}
			if score < 0 {
				break
			}
		}
		if score > bestScore {
			bestScore = score
			best = op
		}
	}
	if bestScore < 0 {
		return nil
	}
	return best
}

// resolveSchema resolves JSON Pointer $ref references within spec.
func resolveSchema(spec contractMap, x any) contractMap {
	m, _ := x.(contractMap)
	if m == nil {
		return nil
	}
	if ref, ok := m["$ref"].(string); ok {
		var cur any = spec
		for _, part := range strings.Split(ref, "/")[1:] {
			cur = cur.(contractMap)[part]
		}
		return resolveSchema(spec, cur)
	}
	return m
}

// schemaProperties returns the merged property map for a schema (including
// allOf compositions).
func schemaProperties(spec contractMap, x any) contractMap {
	m := resolveSchema(spec, x)
	out := contractMap{}
	if m == nil {
		return out
	}
	if allOf, ok := m["allOf"].([]any); ok {
		for _, item := range allOf {
			for k, v := range schemaProperties(spec, item) {
				out[k] = v
			}
		}
	}
	if props, ok := m["properties"].(contractMap); ok {
		for k, v := range props {
			out[k] = v
		}
	}
	return out
}

// schemaContent extracts the first media type and its schema from an OpenAPI
// requestBody or response object.
func schemaContent(spec contractMap, x any) (contractMap, string) {
	m := resolveSchema(spec, x)
	if m == nil {
		return nil, ""
	}
	content, _ := m["content"].(contractMap)
	for ct, v := range content {
		vm, _ := v.(contractMap)
		return contractMap{"s": vm["schema"]}, ct
	}
	return nil, ""
}

// synthesizeValue generates a representative JSON value matching schema x.
func synthesizeValue(spec contractMap, x any, depth int) any {
	m := resolveSchema(spec, x)
	if m == nil || depth > 7 {
		return nil
	}
	if props := schemaProperties(spec, x); len(props) > 0 {
		obj := contractMap{}
		for k, v := range props {
			if val := synthesizeValue(spec, v, depth+1); val != nil {
				obj[k] = val
			}
		}
		return obj
	}
	switch m["type"] {
	case "array":
		item := synthesizeValue(spec, m["items"], depth+1)
		if item == nil {
			return []any{}
		}
		return []any{item}
	case "object":
		return contractMap{}
	case "boolean":
		return true
	case "integer":
		return 3
	case "number":
		return 7.25
	}
	if enum, ok := m["enum"].([]any); ok && len(enum) > 0 {
		return enum[0]
	}
	ex := fmt.Sprint(m["example"])
	if m["format"] == "date" {
		if len(ex) >= 10 && ex[4] == '-' {
			return ex[:10]
		}
		return "2027-01-10"
	}
	if m["format"] == "date-time" {
		return "2027-01-10 10:00:00"
	}
	if m["example"] != nil && ex != "" {
		return ex
	}
	return "txt"
}

// checkContractQuery verifies that every sent query parameter is declared by
// op and every declared query parameter is sent.
func checkContractQuery(spec contractMap, op *contractOperation, r *http.Request, call, opKey string, record func(string, string, ...any)) {
	declared := make(map[string]bool)
	params, _ := op.raw["parameters"].([]any)
	for _, rawParam := range params {
		p := resolveSchema(spec, rawParam)
		if p != nil && p["in"] == "query" {
			declared[p["name"].(string)] = true
		}
	}
	for q := range r.URL.Query() {
		if !declared[q] {
			record("unknown_query:"+opKey+":"+q, "unknown query param %s %s: %s", call, opKey, q)
		}
		delete(declared, q)
	}
	for q := range declared {
		record("missing_query:"+opKey+":"+q, "missing query param %s %s: %s", call, opKey, q)
	}
}

// checkContractRequestBody verifies JSON and multipart request bodies against
// op's requestBody schema.
func checkContractRequestBody(spec contractMap, op *contractOperation, r *http.Request, call, opKey string, record func(string, string, ...any)) {
	c, ct := schemaContent(spec, op.raw["requestBody"])
	bodyBytes, _ := io.ReadAll(r.Body)
	if c == nil {
		return
	}
	want := schemaProperties(spec, c["s"])
	if strings.Contains(r.Header.Get("Content-Type"), "multipart") {
		if !strings.Contains(ct, "multipart") {
			record("", "unexpected multipart request %s %s", call, opKey)
		}
		for k := range want {
			if !bytes.Contains(bodyBytes, []byte(`name="`+k)) {
				record("missing_field:"+opKey+":"+k, "missing multipart field %s %s: %s", call, opKey, k)
			}
		}
		return
	}

	var got any
	_ = json.Unmarshal(bodyBytes, &got)
	var compare func(schema any, val any, path string, depth int)
	compare = func(schema any, val any, path string, depth int) {
		if depth > 6 {
			return
		}
		if m := resolveSchema(spec, schema); m != nil && m["type"] == "array" {
			if arr, ok := val.([]any); ok && len(arr) > 0 {
				compare(m["items"], arr[0], path+"[]", depth+1)
			}
			return
		}
		props := schemaProperties(spec, schema)
		gotMap, ok := val.(contractMap)
		if len(props) > 0 && !ok {
			if len(bodyBytes) == 0 && depth == 0 {
				record("", "empty request body %s %s", call, opKey)
			} else if val != nil {
				record("", "request type mismatch %s %s: %s", call, opKey, path)
			}
			return
		}
		for k, v := range props {
			if gotVal, present := gotMap[k]; !present {
				record("missing_field:"+opKey+":"+path+"."+k, "missing request field %s %s: %s.%s", call, opKey, path, k)
			} else {
				compare(v, gotVal, path+"."+k, depth+1)
			}
		}
		for k := range gotMap {
			if len(props) > 0 && props[k] == nil {
				record("extra_field:"+opKey+":"+path+"."+k, "extra request field %s %s: %s.%s", call, opKey, path, k)
			}
		}
	}
	compare(c["s"], got, "", 0)
}

// writeContractResponse writes a synthetic HTTP 200 response derived from op's
// 200/201 OpenAPI schema and returns the synthesized JSON value (or nil for
// empty/binary responses).
func writeContractResponse(spec contractMap, op *contractOperation, w http.ResponseWriter) any {
	responses, _ := op.raw["responses"].(contractMap)
	rc, rct := schemaContent(spec, responses["200"])
	if rc == nil {
		rc, rct = schemaContent(spec, responses["201"])
	}
	if rc == nil {
		w.WriteHeader(http.StatusOK)
		return nil
	}
	if !strings.Contains(rct, "json") {
		w.Header().Set("Content-Type", rct)
		_, _ = fmt.Fprint(w, "%PDF-1.4")
		return nil
	}
	val := synthesizeValue(spec, rc["s"], 0)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(val)
	return val
}

// buildContractCallArgs constructs populated arguments for invoking a service
// method via reflection.
func buildContractCallArgs(mt reflect.Type, methodName, prefix, tempDir string) []reflect.Value {
	mon, _ := ParseMoney("7.25", BRL)
	dt, _ := ParseDate("2027-01-10")
	dec, _ := ParseDecimal("2.5")

	var fill func(v reflect.Value, depth int)
	fill = func(v reflect.Value, depth int) {
		if !v.CanSet() || depth > 7 {
			return
		}
		switch v.Interface().(type) {
		case Money:
			v.Set(reflect.ValueOf(mon))
			return
		case Date:
			v.Set(reflect.ValueOf(dt))
			return
		case Decimal:
			v.Set(reflect.ValueOf(dec))
			return
		case Secret:
			v.Set(reflect.ValueOf(NewSecret("sec")))
			return
		case DownloadOptions:
			v.Set(reflect.ValueOf(DownloadOptions{MaxBytes: 1024}))
			return
		case UploadFile:
			v.Set(reflect.ValueOf(UploadFile{
				FileName:    "sample.pdf",
				Size:        3,
				ContentType: "application/pdf",
				Open: func() (io.ReadCloser, error) {
					return io.NopCloser(strings.NewReader("abc")), nil
				},
			}))
			return
		}
		if v.Type() == reflect.TypeFor[io.Reader]() {
			v.Set(reflect.ValueOf(strings.NewReader("abc")))
			return
		}
		if v.Type() == reflect.TypeFor[io.Writer]() {
			v.Set(reflect.ValueOf(io.Discard))
			return
		}
		switch v.Kind() {
		case reflect.String:
			v.SetString("x")
		case reflect.Bool:
			v.SetBool(true)
		case reflect.Int, reflect.Int64, reflect.Int32:
			v.SetInt(3)
		case reflect.Pointer:
			ptr := reflect.New(v.Type().Elem())
			fill(ptr.Elem(), depth+1)
			v.Set(ptr)
		case reflect.Struct:
			for i := range v.NumField() {
				fill(v.Field(i), depth+1)
			}
		case reflect.Slice:
			if v.Type().Elem().Kind() == reflect.Uint8 {
				v.SetBytes([]byte("abc"))
				return
			}
			slice := reflect.MakeSlice(v.Type(), 1, 1)
			fill(slice.Index(0), depth+1)
			v.Set(slice)
		}
	}

	args := []reflect.Value{reflect.ValueOf(context.Background())}
	for j := 1; j < mt.NumIn(); j++ {
		arg := reflect.New(mt.In(j)).Elem()
		fill(arg, 0)
		if methodName == "SavePaymentBook" && j == mt.NumIn()-1 {
			arg.SetString(filepath.Join(tempDir, prefix+".pdf"))
		}
		args = append(args, arg)
	}
	return args
}

// compareContractResponse verifies that marshaling the decoded Go response
// preserves every field and value from the synthesized OpenAPI response
// (allowing "[REDACTED]" for Secret fields).
func compareContractResponse(wantRaw, gotStruct any, call string, record func(string, string, ...any)) {
	gotBytes, _ := json.Marshal(gotStruct)
	var got any
	_ = json.Unmarshal(gotBytes, &got)

	wantBytes, _ := json.Marshal(wantRaw)
	var want any
	_ = json.Unmarshal(wantBytes, &want)

	var diff func(w, g any, path string)
	diff = func(w, g any, path string) {
		switch wm := w.(type) {
		case contractMap:
			gm, ok := g.(contractMap)
			if !ok {
				record("", "response lost object %s: %s", call, path)
				return
			}
			for k, v := range wm {
				if gv, present := gm[k]; !present {
					record("response_lost:"+call+":"+path+"."+k, "response lost field %s: %s.%s", call, path, k)
				} else {
					diff(v, gv, path+"."+k)
				}
			}
		case []any:
			ga, ok := g.([]any)
			if !ok || len(ga) != len(wm) {
				record("", "response lost list %s: %s", call, path)
				return
			}
			for i := range wm {
				diff(wm[i], ga[i], path+"[]")
			}
		default:
			a, _ := json.Marshal(w)
			b, _ := json.Marshal(g)
			if string(a) != string(b) && string(b) != `"[REDACTED]"` {
				record("value_changed:"+call+":"+path, "response value changed %s: %s %s => %s", call, path, a, b)
			}
		}
	}
	diff(want, got, "")
}

// parseMarkdownTableOps parses a Markdown table under heading and returns a map
// of "`METHOD /path`|`Service.Method`" keys to their remaining columns.
func parseMarkdownTableOps(content, heading string) (map[string][]string, []string) {
	lines := strings.Split(content, "\n")
	inSection := false
	seen := make(map[string][]string)
	var dupes []string
	for _, line := range lines {
		if strings.HasPrefix(line, "## ") {
			if strings.TrimSpace(line) == heading {
				inSection = true
				continue
			}
			if inSection {
				break
			}
		}
		if !inSection || !strings.HasPrefix(line, "| `") {
			continue
		}
		parts := strings.Split(line, "|")
		if len(parts) < 5 {
			continue
		}
		endpoint := strings.Trim(strings.TrimSpace(parts[1]), "`")
		fn := strings.Trim(strings.TrimSpace(parts[2]), "`")
		key := endpoint + " -> " + fn
		if _, exists := seen[key]; exists {
			dupes = append(dupes, key)
		}
		cols := make([]string, 0, len(parts)-4)
		for _, p := range parts[3 : len(parts)-1] {
			cols = append(cols, strings.Trim(strings.TrimSpace(p), "`"))
		}
		seen[key] = cols
	}
	return seen, dupes
}

// TestSandboxCoverageDocCompleteness verifies without network access that every
// contract operation in openapi/openapi.json is documented in
// docs/sandbox-coverage.md with one of the allowed statuses ("testada",
// "depende de permissão", or "não executada") and a non-empty reason.
func TestSandboxCoverageDocCompleteness(t *testing.T) {
	t.Parallel()

	rawSpec, err := os.ReadFile(filepath.Join("openapi", "openapi.json"))
	if err != nil {
		t.Fatalf("read openapi/openapi.json: %v", err)
	}
	var spec contractMap
	if err = json.Unmarshal(rawSpec, &spec); err != nil {
		t.Fatalf("parse openapi/openapi.json: %v", err)
	}
	ops := loadContractOperations(spec)
	if len(ops) == 0 {
		t.Fatal("loaded 0 operations from openapi/openapi.json")
	}
	specOps := make(map[string]bool, len(ops))
	for _, op := range ops {
		specOps[op.method+" "+op.path] = true
	}

	covBytes, err := os.ReadFile(filepath.Join("docs", "sandbox-coverage.md"))
	if err != nil {
		t.Fatalf("read docs/sandbox-coverage.md: %v", err)
	}

	covOps, covDupes := parseMarkdownTableOps(string(covBytes), "## Matriz das 224 operações")
	if len(covDupes) > 0 {
		t.Errorf("duplicate operations in docs/sandbox-coverage.md: %v", covDupes)
	}

	validStatus := map[string]bool{
		"testada":              true,
		"depende de permissão": true,
		"não executada":        true,
	}

	for key, cols := range covOps {
		if len(cols) < 2 {
			t.Errorf("operation %s missing status/reason columns in docs/sandbox-coverage.md", key)
			continue
		}
		if !validStatus[cols[0]] {
			t.Errorf("operation %s has invalid status %q in docs/sandbox-coverage.md", key, cols[0])
		}
		if strings.TrimSpace(cols[1]) == "" {
			t.Errorf("operation %s has empty reason in docs/sandbox-coverage.md", key)
		}
	}
	if len(covOps) != len(specOps) {
		t.Errorf("docs/sandbox-coverage.md documents %d operations, want %d from openapi/openapi.json", len(covOps), len(specOps))
	}
}

// writeContractNullOptionalResponse writes a synthetic HTTP 200 JSON response
// where every non-required property in the OpenAPI schema is set to null.
func writeContractNullOptionalResponse(spec contractMap, op *contractOperation, w http.ResponseWriter) {
	responses, _ := op.raw["responses"].(contractMap)
	rc, rct := schemaContent(spec, responses["200"])
	if rc == nil {
		rc, rct = schemaContent(spec, responses["201"])
	}
	if rc == nil {
		w.WriteHeader(http.StatusOK)
		return
	}
	if !strings.Contains(rct, "json") {
		w.Header().Set("Content-Type", rct)
		_, _ = fmt.Fprint(w, "%PDF-1.4")
		return
	}
	val := synthesizeNullOptionalValue(spec, rc["s"], 0)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(val)
}

// synthesizeNullOptionalValue builds a JSON value from an OpenAPI schema where
// all optional (non-required) object properties are JSON null.
func synthesizeNullOptionalValue(spec contractMap, schema any, depth int) any {
	if depth > 6 {
		return nil
	}
	m := resolveSchema(spec, schema)
	if m == nil {
		return nil
	}
	if m["type"] == "array" {
		item := synthesizeNullOptionalValue(spec, m["items"], depth+1)
		return []any{item}
	}
	props := schemaProperties(spec, m)
	if len(props) > 0 || m["type"] == "object" {
		req := make(map[string]bool)
		if reqList, ok := m["required"].([]any); ok {
			for _, r := range reqList {
				if s, ok := r.(string); ok {
					req[s] = true
				}
			}
		}
		obj := make(contractMap, len(props))
		for k, propSchema := range props {
			if req[k] || k == "id" {
				obj[k] = synthesizeValue(spec, propSchema, depth+1)
			} else {
				obj[k] = nil
			}
		}
		return obj
	}
	return synthesizeValue(spec, m, depth+1)
}

// TestAllResponseTypesAcceptAllNullFields walks every public response struct
// reachable from [Client] service methods and verifies that unmarshaling a JSON
// object with every field set to null (as well as top-level null) succeeds.
func TestAllResponseTypesAcceptAllNullFields(t *testing.T) {
	t.Parallel()

	cl, err := NewClient(
		WithEnvironment(Sandbox),
		WithAuth(APIKeyAuth(NewSecret("$aact_hmlg_null_test"))),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	seen := make(map[reflect.Type]bool)
	var collectType func(rt reflect.Type)
	collectType = func(rt reflect.Type) {
		if rt == nil {
			return
		}
		for rt.Kind() == reflect.Pointer || rt.Kind() == reflect.Slice || rt.Kind() == reflect.Array {
			rt = rt.Elem()
		}
		if rt.Kind() == reflect.Map {
			collectType(rt.Elem())
			return
		}
		if rt.Kind() != reflect.Struct || seen[rt] {
			return
		}
		if rt.PkgPath() != reflect.TypeFor[Client]().PkgPath() {
			return
		}
		seen[rt] = true
		for i := range rt.NumField() {
			f := rt.Field(i)
			if f.IsExported() {
				collectType(f.Type)
			}
		}
	}

	var walkSvc func(v reflect.Value)
	walkSvc = func(v reflect.Value) {
		for i := range v.NumMethod() {
			mt := v.Method(i).Type()
			if mt.NumOut() >= 2 {
				collectType(mt.Out(0))
			}
		}
		elem := v.Elem()
		for i := range elem.NumField() {
			f := elem.Type().Field(i)
			if f.IsExported() && f.Type.Kind() == reflect.Pointer && strings.HasSuffix(f.Type.Elem().Name(), "Service") {
				walkSvc(elem.Field(i))
			}
		}
	}
	walkSvc(reflect.ValueOf(cl))

	if len(seen) < 50 {
		t.Fatalf("collected only %d response types, want >= 50", len(seen))
	}

	for rt := range seen {
		// Skip primitive value types whose wire form is scalar, not object;
		// test top-level null on them directly.
		if rt == reflect.TypeFor[Money]() || rt == reflect.TypeFor[MoneyText]() ||
			rt == reflect.TypeFor[Decimal]() || rt == reflect.TypeFor[Date]() ||
			rt == reflect.TypeFor[Secret]() {
			dst := reflect.New(rt).Interface()
			if err := json.Unmarshal([]byte("null"), dst); err != nil {
				t.Errorf("%s: json.Unmarshal(null) failed: %v", rt.Name(), err)
			}
			continue
		}

		obj := make(map[string]any)
		for i := range rt.NumField() {
			f := rt.Field(i)
			if !f.IsExported() {
				continue
			}
			tag := f.Tag.Get("json")
			if tag == "-" {
				continue
			}
			name, _, _ := strings.Cut(tag, ",")
			if name == "" {
				name = f.Name
			}
			obj[name] = nil
		}
		raw, err := json.Marshal(obj)
		if err != nil {
			t.Fatalf("marshal all-null %s: %v", rt.Name(), err)
		}
		dst := reflect.New(rt).Interface()
		if err := json.Unmarshal(raw, dst); err != nil {
			t.Errorf("%s: json.Unmarshal(all-null fields) failed: %v", rt.Name(), err)
		}
		dstTop := reflect.New(rt).Interface()
		if err := json.Unmarshal([]byte("null"), dstTop); err != nil {
			t.Errorf("%s: json.Unmarshal(top-level null) failed: %v", rt.Name(), err)
		}
	}
}
