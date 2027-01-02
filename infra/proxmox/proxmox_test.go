package proxmox

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

const (
	testTokenID     = "automation@pam!gosdk"
	testTokenSecret = "7f8b3c2a-91d4-4e5f-a812-secret998877"
	expectedAuthHdr = "PVEAPIToken=automation@pam!gosdk=7f8b3c2a-91d4-4e5f-a812-secret998877"
)

func writePVEData(t *testing.T, w http.ResponseWriter, data any) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	payload := map[string]any{"data": data}
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		t.Fatalf("encode response: %v", err)
	}
}

func TestNewClientValidationAndTLS(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		cfg  Config
	}{
		{name: "empty base url", cfg: Config{TokenID: testTokenID, TokenSecret: testTokenSecret}},
		{name: "relative base url", cfg: Config{BaseURL: "/api2/json", TokenID: testTokenID, TokenSecret: testTokenSecret}},
		{name: "ftp scheme", cfg: Config{BaseURL: "ftp://pve.local:8006", TokenID: testTokenID, TokenSecret: testTokenSecret}},
		{name: "embedded userinfo", cfg: Config{BaseURL: "https://root:pass@pve.local:8006", TokenID: testTokenID, TokenSecret: testTokenSecret}},
		{name: "missing token id", cfg: Config{BaseURL: "https://pve.local:8006", TokenSecret: testTokenSecret}},
		{name: "malformed token id no bang", cfg: Config{BaseURL: "https://pve.local:8006", TokenID: "root@pam", TokenSecret: testTokenSecret}},
		{name: "malformed token id no realm", cfg: Config{BaseURL: "https://pve.local:8006", TokenID: "root!tok", TokenSecret: testTokenSecret}},
		{name: "token id with equals", cfg: Config{BaseURL: "https://pve.local:8006", TokenID: "root@pam!a=b", TokenSecret: testTokenSecret}},
		{name: "missing token secret", cfg: Config{BaseURL: "https://pve.local:8006", TokenID: testTokenID}},
		{name: "token secret with newline", cfg: Config{BaseURL: "https://pve.local:8006", TokenID: testTokenID, TokenSecret: "sec\nret"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewClient(tc.cfg)
			if !errors.Is(err, ErrInvalidConfig) {
				t.Fatalf("expected ErrInvalidConfig, got %v", err)
			}
		})
	}

	// Custom TLS CA verification using httptest.NewTLSServer
	tlsSrv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != expectedAuthHdr {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		writePVEData(t, w, []NodeSummary{{Node: "pve-tls", Status: "online"}})
	}))
	defer tlsSrv.Close()

	caPool := x509.NewCertPool()
	caPool.AddCert(tlsSrv.Certificate())

	client, err := NewClient(Config{
		BaseURL:     tlsSrv.URL + "/api2/json/",
		TokenID:     testTokenID,
		TokenSecret: testTokenSecret,
		TLSConfig: &tls.Config{
			RootCAs:    caPool,
			MinVersion: tls.VersionTLS12,
		},
	})
	if err != nil {
		t.Fatalf("NewClient TLS: %v", err)
	}

	if strings.Contains(client.String(), testTokenSecret) {
		t.Fatalf("Client.String() leaked TokenSecret: %s", client.String())
	}
	cfg := Config{BaseURL: tlsSrv.URL, TokenID: testTokenID, TokenSecret: testTokenSecret}
	if strings.Contains(cfg.String(), testTokenSecret) {
		t.Fatalf("Config.String() leaked TokenSecret: %s", cfg.String())
	}

	nodes, err := client.ListNodes(context.Background())
	if err != nil {
		t.Fatalf("ListNodes over TLS: %v", err)
	}
	if len(nodes) != 1 || nodes[0].Node != "pve-tls" {
		t.Fatalf("unexpected nodes: %+v", nodes)
	}
}

type failingRoundTripper struct {
	err error
}

func (f failingRoundTripper) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, f.err
}

func TestAuthHeaderAndSecretRedactionOn401And500(t *testing.T) {
	t.Parallel()

	var logMu sync.Mutex
	var logs []string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != expectedAuthHdr {
			t.Errorf("unexpected Authorization header: %q", got)
		}
		switch r.URL.Path {
		case "/api2/json/unauthorized":
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			// Simulate a buggy upstream/proxy echoing the raw token secret in JSON error and body
			_ = json.NewEncoder(w).Encode(map[string]any{
				"message": "authentication failure for token " + testTokenSecret,
				"errors": map[string]string{
					"Authorization": "invalid secret " + testTokenSecret,
				},
			})
		case "/api2/json/internal-error":
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = fmt.Fprintf(w, "upstream crash with header PVEAPIToken=%s=%s", testTokenID, testTokenSecret)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	client, err := NewClient(Config{
		BaseURL:     srv.URL,
		TokenID:     testTokenID,
		TokenSecret: testTokenSecret,
		Logger: func(msg string) {
			logMu.Lock()
			logs = append(logs, msg)
			logMu.Unlock()
		},
	})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	// Inject echo warning into log via internal helper to verify Logger redaction
	client.logf("debug auth=%s", expectedAuthHdr)

	// 401 test
	err = client.doJSON(context.Background(), http.MethodGet, "/unauthorized", nil, nil, nil)
	if err == nil {
		t.Fatal("expected 401 error, got nil")
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %T: %v", err, err)
	}
	if apiErr.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d", apiErr.StatusCode)
	}
	if strings.Contains(apiErr.Error(), testTokenSecret) ||
		strings.Contains(apiErr.Message, testTokenSecret) ||
		strings.Contains(apiErr.Body, testTokenSecret) ||
		strings.Contains(apiErr.Errors["Authorization"], testTokenSecret) {
		t.Fatalf("401 APIError leaked secret: %+v / %s", apiErr, apiErr.Error())
	}

	// 500 test
	err = client.doJSON(context.Background(), http.MethodGet, "/internal-error", nil, nil, nil)
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusInternalServerError {
		t.Fatalf("expected 500 *APIError, got %v", err)
	}
	if strings.Contains(apiErr.Error(), testTokenSecret) || strings.Contains(apiErr.Body, testTokenSecret) {
		t.Fatalf("500 APIError leaked secret: %s", apiErr.Error())
	}

	// Transport error redaction test
	transportClient, err := NewClient(Config{
		BaseURL:     "https://pve.example.invalid:8006",
		TokenID:     testTokenID,
		TokenSecret: testTokenSecret,
		HTTPClient: &http.Client{
			Transport: failingRoundTripper{
				err: fmt.Errorf("proxy tunnel rejected header %s", expectedAuthHdr),
			},
		},
		Logger: func(msg string) {
			logMu.Lock()
			logs = append(logs, msg)
			logMu.Unlock()
		},
	})
	if err != nil {
		t.Fatalf("NewClient transport: %v", err)
	}
	_, err = transportClient.ListNodes(context.Background())
	if err == nil {
		t.Fatal("expected transport error, got nil")
	}
	if strings.Contains(err.Error(), testTokenSecret) {
		t.Fatalf("transport error leaked secret: %v", err)
	}

	logMu.Lock()
	defer logMu.Unlock()
	if len(logs) == 0 {
		t.Fatal("expected diagnostic logs to be recorded")
	}
	for _, entry := range logs {
		if strings.Contains(entry, testTokenSecret) {
			t.Fatalf("log entry leaked secret: %s", entry)
		}
	}
}

func TestPathTraversalValidation(t *testing.T) {
	t.Parallel()

	client, err := NewClient(Config{
		BaseURL:     "https://pve.local:8006",
		TokenID:     testTokenID,
		TokenSecret: testTokenSecret,
		HTTPClient: &http.Client{
			Transport: failingRoundTripper{err: errors.New("network must not be called")},
		},
	})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	badSegments := []string{"", ".", "..", "../cluster", "pve1/../../access", "node\\evil", "node?x=1", "node#frag", "node name"}
	for _, bad := range badSegments {
		if _, err := client.NodeStatus(context.Background(), bad); !errors.Is(err, ErrInvalidIdentifier) {
			t.Fatalf("NodeStatus(%q): expected ErrInvalidIdentifier, got %v", bad, err)
		}
		if _, err := client.ListStorageContent(context.Background(), "pve1", bad, ""); !errors.Is(err, ErrInvalidIdentifier) {
			t.Fatalf("ListStorageContent(storage=%q): expected ErrInvalidIdentifier, got %v", bad, err)
		}
		if _, err := client.RollbackSnapshot(context.Background(), "pve1", 100, bad); !errors.Is(err, ErrInvalidIdentifier) {
			t.Fatalf("RollbackSnapshot(snap=%q): expected ErrInvalidIdentifier, got %v", bad, err)
		}
	}

	if _, err := client.GetVMStatus(context.Background(), "pve1", 0); !errors.Is(err, ErrInvalidVMID) {
		t.Fatalf("expected ErrInvalidVMID, got %v", err)
	}
	if _, err := client.GetTaskStatus(context.Background(), "pve1", "../bad/upid"); !errors.Is(err, ErrInvalidUPID) {
		t.Fatalf("expected ErrInvalidUPID, got %v", err)
	}
}

func TestClusterNodesAndWaitTask(t *testing.T) {
	t.Parallel()

	const okUPID = "UPID:pve1:00001A2B:0009F123:6776A000:qmstart:101:automation@pam!gosdk:"
	const failUPID = "UPID:pve1:00001A2C:0009F124:6776A001:qmclone:102:automation@pam!gosdk:"
	const slowUPID = "UPID:pve1:00001A2D:0009F125:6776A002:vzdump:103:automation@pam!gosdk:"

	var okPolls atomic.Int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != expectedAuthHdr {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		// Use EscapedPath/RawPath aware routing for UPIDs containing colons and bangs
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api2/json/cluster/status":
			writePVEData(t, w, []ClusterStatusEntry{
				{ID: "cluster", Name: "prod-pve", Type: "cluster", Quorate: 1, Nodes: 2},
				{ID: "node/pve1", Name: "pve1", Type: "node", Online: 1, Local: 1, IP: "10.0.10.11"},
			})
		case r.Method == http.MethodGet && r.URL.Path == "/api2/json/nodes":
			writePVEData(t, w, []NodeSummary{
				{Node: "pve1", Status: "online", CPU: 0.14, MaxCPU: 16, Mem: 8 << 30, MaxMem: 64 << 30, Uptime: 86400},
			})
		case r.Method == http.MethodGet && r.URL.Path == "/api2/json/nodes/pve1/status":
			writePVEData(t, w, NodeStatus{
				CPU:        0.18,
				Uptime:     86400,
				PVEVersion: "pve-manager/8.3.2",
				Memory:     MemoryUsage{Total: 64 << 30, Used: 12 << 30, Free: 52 << 30},
				CPUInfo:    CPUInfo{Cores: 8, CPUs: 16, Sockets: 1, Model: "AMD EPYC"},
			})
		case r.Method == http.MethodGet && r.URL.Path == "/api2/json/nodes/pve1/tasks":
			if r.URL.Query().Get("vmid") != "101" || r.URL.Query().Get("limit") != "10" || r.URL.Query().Get("errors") != "1" {
				t.Errorf("unexpected task query params: %s", r.URL.RawQuery)
			}
			writePVEData(t, w, []TaskSummary{
				{UPID: okUPID, Node: "pve1", Type: "qmstart", ID: "101", Status: "stopped", ExitStatus: "OK"},
			})
		case r.Method == http.MethodGet && r.URL.Path == "/api2/json/nodes/pve1/tasks/"+okUPID+"/status":
			n := okPolls.Add(1)
			if n < 3 {
				writePVEData(t, w, TaskStatus{UPID: okUPID, Node: "pve1", Status: "running"})
				return
			}
			writePVEData(t, w, TaskStatus{UPID: okUPID, Node: "pve1", Status: "stopped", ExitStatus: "OK"})
		case r.Method == http.MethodGet && r.URL.Path == "/api2/json/nodes/pve1/tasks/"+failUPID+"/status":
			writePVEData(t, w, TaskStatus{UPID: failUPID, Node: "pve1", Status: "stopped", ExitStatus: "storage lock timeout"})
		case r.Method == http.MethodGet && r.URL.Path == "/api2/json/nodes/pve1/tasks/"+slowUPID+"/status":
			writePVEData(t, w, TaskStatus{UPID: slowUPID, Node: "pve1", Status: "running"})
		default:
			t.Errorf("unhandled route: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	client, err := NewClient(Config{
		BaseURL:      srv.URL,
		TokenID:      testTokenID,
		TokenSecret:  testTokenSecret,
		PollInterval: 5 * time.Millisecond,
	})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	ctx := context.Background()

	cluster, err := client.ClusterStatus(ctx)
	if err != nil || len(cluster) != 2 || cluster[0].Quorate != 1 {
		t.Fatalf("ClusterStatus: %+v, err=%v", cluster, err)
	}

	nodes, err := client.ListNodes(ctx)
	if err != nil || len(nodes) != 1 || nodes[0].Node != "pve1" {
		t.Fatalf("ListNodes: %+v, err=%v", nodes, err)
	}

	st, err := client.NodeStatus(ctx, "pve1")
	if err != nil || st.CPUInfo.CPUs != 16 {
		t.Fatalf("NodeStatus: %+v, err=%v", st, err)
	}

	tasks, err := client.ListTasks(ctx, "pve1", &TaskListOptions{
		VMID:       101,
		Limit:      10,
		ErrorsOnly: true,
	})
	if err != nil || len(tasks) != 1 || tasks[0].UPID != okUPID {
		t.Fatalf("ListTasks: %+v, err=%v", tasks, err)
	}

	// WaitTask success after 3 polls
	finalStatus, err := client.WaitTask(ctx, "pve1", okUPID)
	if err != nil {
		t.Fatalf("WaitTask(okUPID): %v", err)
	}
	if finalStatus.ExitStatus != "OK" || okPolls.Load() < 3 {
		t.Fatalf("unexpected finalStatus=%+v polls=%d", finalStatus, okPolls.Load())
	}

	// WaitTask failure (non-OK exitstatus)
	_, err = client.WaitTask(ctx, "pve1", failUPID)
	if !errors.Is(err, ErrTaskFailed) {
		t.Fatalf("expected ErrTaskFailed, got %v", err)
	}
	var taskErr *TaskError
	if !errors.As(err, &taskErr) || taskErr.ExitStatus != "storage lock timeout" {
		t.Fatalf("expected *TaskError with exitstatus, got %+v", err)
	}

	// WaitTask context cancellation
	cancelCtx, cancel := context.WithTimeout(ctx, 20*time.Millisecond)
	defer cancel()
	_, err = client.WaitTask(cancelCtx, "pve1", slowUPID)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected context.DeadlineExceeded, got %v", err)
	}
}

func TestQEMUVMsAndLXCLifecycle(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != expectedAuthHdr {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if r.Method == http.MethodPost || r.Method == http.MethodPut {
			_ = r.ParseForm()
		}

		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api2/json/nodes/pve1/qemu":
			writePVEData(t, w, []VMSummary{
				{VMID: 100, Name: "ubuntu-template", Status: "stopped", Template: 1},
				{VMID: 101, Name: "app-prod-01", Status: "running", CPUs: 4, MaxMem: 8 << 30},
			})
		case r.Method == http.MethodGet && r.URL.Path == "/api2/json/nodes/pve1/qemu/101/status/current":
			writePVEData(t, w, VMStatus{VMID: 101, Name: "app-prod-01", Status: "running", QMPStatus: "running", Agent: 1})
		case r.Method == http.MethodPost && r.URL.Path == "/api2/json/nodes/pve1/qemu/101/status/start":
			writePVEData(t, w, "UPID:pve1:start:101")
		case r.Method == http.MethodPost && r.URL.Path == "/api2/json/nodes/pve1/qemu/101/status/stop":
			writePVEData(t, w, "UPID:pve1:stop:101")
		case r.Method == http.MethodPost && r.URL.Path == "/api2/json/nodes/pve1/qemu/101/status/shutdown":
			if r.Form.Get("timeout") != "45" || r.Form.Get("forceStop") != "1" {
				t.Errorf("unexpected shutdown form: %v", r.Form)
			}
			writePVEData(t, w, "UPID:pve1:shutdown:101")
		case r.Method == http.MethodPost && r.URL.Path == "/api2/json/nodes/pve1/qemu/101/status/reboot":
			writePVEData(t, w, "UPID:pve1:reboot:101")
		case r.Method == http.MethodPost && r.URL.Path == "/api2/json/nodes/pve1/qemu/100/clone":
			if r.Form.Get("newid") != "205" || r.Form.Get("name") != "worker-01" || r.Form.Get("full") != "1" || r.Form.Get("storage") != "local-zfs" {
				t.Errorf("unexpected clone form: %v", r.Form)
			}
			writePVEData(t, w, "UPID:pve1:clone:205")
		case r.Method == http.MethodPut && r.URL.Path == "/api2/json/nodes/pve1/qemu/205/resize":
			if r.Form.Get("disk") != "scsi0" || r.Form.Get("size") != "+40G" {
				t.Errorf("unexpected resize form: %v", r.Form)
			}
			writePVEData(t, w, "UPID:pve1:resize:205")
		case r.Method == http.MethodPut && r.URL.Path == "/api2/json/nodes/pve1/qemu/205/config":
			if r.Form.Get("ciuser") != "ubuntu" || r.Form.Get("ipconfig0") != "ip=10.0.10.50/24,gw=10.0.10.1" {
				t.Errorf("unexpected cloud-init form: %v", r.Form)
			}
			decodedSSH, err := url.QueryUnescape(r.Form.Get("sshkeys"))
			if err != nil || !strings.Contains(decodedSSH, "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAI test@promovaweb") {
				t.Errorf("sshkeys was not properly percent-encoded for Proxmox: raw=%q decoded=%q err=%v", r.Form.Get("sshkeys"), decodedSSH, err)
			}
			writePVEData(t, w, nil)
		case r.Method == http.MethodGet && r.URL.Path == "/api2/json/nodes/pve1/lxc":
			writePVEData(t, w, []LXCSummary{
				{VMID: 300, Name: "dns-cache", Status: "running", CPUs: 2},
			})
		case r.Method == http.MethodPost && r.URL.Path == "/api2/json/nodes/pve1/lxc/300/status/start":
			writePVEData(t, w, "UPID:pve1:vzstart:300")
		case r.Method == http.MethodPost && r.URL.Path == "/api2/json/nodes/pve1/lxc/300/status/stop":
			writePVEData(t, w, "UPID:pve1:vzstop:300")
		default:
			t.Errorf("unhandled route: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	client, err := NewClient(Config{
		BaseURL:     srv.URL,
		TokenID:     testTokenID,
		TokenSecret: testTokenSecret,
	})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	ctx := context.Background()

	vms, err := client.ListVMs(ctx, "pve1")
	if err != nil || len(vms) != 2 {
		t.Fatalf("ListVMs: %+v, err=%v", vms, err)
	}

	vmSt, err := client.GetVMStatus(ctx, "pve1", 101)
	if err != nil || vmSt.QMPStatus != "running" {
		t.Fatalf("GetVMStatus: %+v, err=%v", vmSt, err)
	}

	if upid, err := client.StartVM(ctx, "pve1", 101); err != nil || upid != "UPID:pve1:start:101" {
		t.Fatalf("StartVM: upid=%q err=%v", upid, err)
	}
	if upid, err := client.ShutdownVM(ctx, "pve1", 101, &ShutdownOptions{TimeoutSeconds: 45, ForceStop: true}); err != nil || upid != "UPID:pve1:shutdown:101" {
		t.Fatalf("ShutdownVM: upid=%q err=%v", upid, err)
	}
	if upid, err := client.RebootVM(ctx, "pve1", 101); err != nil || upid != "UPID:pve1:reboot:101" {
		t.Fatalf("RebootVM: upid=%q err=%v", upid, err)
	}
	if upid, err := client.StopVM(ctx, "pve1", 101); err != nil || upid != "UPID:pve1:stop:101" {
		t.Fatalf("StopVM: upid=%q err=%v", upid, err)
	}

	cloneUPID, err := client.CloneVM(ctx, "pve1", 100, CloneVMRequest{
		NewID:   205,
		Name:    "worker-01",
		Storage: "local-zfs",
		Full:    true,
	})
	if err != nil || cloneUPID != "UPID:pve1:clone:205" {
		t.Fatalf("CloneVM: upid=%q err=%v", cloneUPID, err)
	}

	resizeUPID, err := client.ResizeDisk(ctx, "pve1", 205, "scsi0", "+40G")
	if err != nil || resizeUPID != "UPID:pve1:resize:205" {
		t.Fatalf("ResizeDisk: upid=%q err=%v", resizeUPID, err)
	}

	upgrade := true
	err = client.SetCloudInit(ctx, "pve1", 205, CloudInitConfig{
		CIUser:     "ubuntu",
		CIUpgrade:  &upgrade,
		SSHKeys:    "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAI test@promovaweb",
		IPConfig0:  "ip=10.0.10.50/24,gw=10.0.10.1",
		Nameserver: "1.1.1.1",
	})
	if err != nil {
		t.Fatalf("SetCloudInit: %v", err)
	}

	lxcs, err := client.ListLXCs(ctx, "pve1")
	if err != nil || len(lxcs) != 1 || lxcs[0].VMID != 300 {
		t.Fatalf("ListLXCs: %+v, err=%v", lxcs, err)
	}
	if upid, err := client.StartLXC(ctx, "pve1", 300); err != nil || upid != "UPID:pve1:vzstart:300" {
		t.Fatalf("StartLXC: upid=%q err=%v", upid, err)
	}
	if upid, err := client.StopLXC(ctx, "pve1", 300); err != nil || upid != "UPID:pve1:vzstop:300" {
		t.Fatalf("StopLXC: upid=%q err=%v", upid, err)
	}
}

func TestSnapshotsBackupsStoragesAndFirewall(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != expectedAuthHdr {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if r.Method == http.MethodPost {
			_ = r.ParseForm()
		}

		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api2/json/nodes/pve1/qemu/101/snapshot":
			writePVEData(t, w, []SnapshotSummary{
				{Name: "pre-deploy", Description: "Before v2 migration", SnapTime: 1735689600},
				{Name: "current", Description: "You are here!"},
			})
		case r.Method == http.MethodPost && r.URL.Path == "/api2/json/nodes/pve1/qemu/101/snapshot":
			if r.Form.Get("snapname") != "pre-deploy" || r.Form.Get("vmstate") != "1" {
				t.Errorf("unexpected snapshot form: %v", r.Form)
			}
			writePVEData(t, w, "UPID:pve1:qmsnapshot:101")
		case r.Method == http.MethodPost && r.URL.Path == "/api2/json/nodes/pve1/qemu/101/snapshot/pre-deploy/rollback":
			writePVEData(t, w, "UPID:pve1:qmrollback:101")
		case r.Method == http.MethodDelete && r.URL.Path == "/api2/json/nodes/pve1/qemu/101/snapshot/pre-deploy":
			writePVEData(t, w, "UPID:pve1:qmdelsnapshot:101")
		case r.Method == http.MethodPost && r.URL.Path == "/api2/json/nodes/pve1/vzdump":
			if r.Form.Get("vmid") != "101" || r.Form.Get("storage") != "pbs-prod" || r.Form.Get("mode") != "snapshot" || r.Form.Get("compress") != "zstd" || r.Form.Get("protected") != "1" {
				t.Errorf("unexpected vzdump form: %v", r.Form)
			}
			writePVEData(t, w, "UPID:pve1:vzdump:101")
		case r.Method == http.MethodGet && r.URL.Path == "/api2/json/nodes/pve1/storage":
			writePVEData(t, w, []StorageSummary{
				{Storage: "local-zfs", Type: "zfspool", Content: "images,rootdir", Active: 1, Enabled: 1},
				{Storage: "pbs-prod", Type: "pbs", Content: "backup", Active: 1, Enabled: 1, Shared: 1},
			})
		case r.Method == http.MethodGet && r.URL.Path == "/api2/json/nodes/pve1/storage/pbs-prod/content":
			if r.URL.Query().Get("content") != "backup" {
				t.Errorf("expected content=backup query filter, got %q", r.URL.RawQuery)
			}
			writePVEData(t, w, []StorageContentItem{
				{VolID: "pbs-prod:backup/vm/101/2027-01-02T10:00:00Z", Content: "backup", VMID: 101, Size: 4 << 30},
			})
		case r.Method == http.MethodGet && r.URL.Path == "/api2/json/nodes/pve1/firewall/rules":
			writePVEData(t, w, []FirewallRule{
				{Pos: 0, Type: "in", Action: "ACCEPT", Enable: 1, Proto: "tcp", Dport: "22,443", Source: "10.0.0.0/8"},
			})
		case r.Method == http.MethodPost && r.URL.Path == "/api2/json/nodes/pve1/firewall/rules":
			if r.Form.Get("type") != "in" || r.Form.Get("action") != "ACCEPT" || r.Form.Get("dport") != "8006" {
				t.Errorf("unexpected firewall form: %v", r.Form)
			}
			writePVEData(t, w, nil)
		case r.Method == http.MethodDelete && r.URL.Path == "/api2/json/nodes/pve1/firewall/rules/0":
			writePVEData(t, w, nil)
		default:
			t.Errorf("unhandled route: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	client, err := NewClient(Config{
		BaseURL:     srv.URL,
		TokenID:     testTokenID,
		TokenSecret: testTokenSecret,
	})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	ctx := context.Background()

	snaps, err := client.ListSnapshots(ctx, "pve1", 101)
	if err != nil || len(snaps) != 2 {
		t.Fatalf("ListSnapshots: %+v, err=%v", snaps, err)
	}
	if upid, err := client.CreateSnapshot(ctx, "pve1", 101, CreateSnapshotRequest{
		Name:        "pre-deploy",
		Description: "Before v2 migration",
		VMState:     true,
	}); err != nil || upid != "UPID:pve1:qmsnapshot:101" {
		t.Fatalf("CreateSnapshot: upid=%q err=%v", upid, err)
	}
	if upid, err := client.RollbackSnapshot(ctx, "pve1", 101, "pre-deploy"); err != nil || upid != "UPID:pve1:qmrollback:101" {
		t.Fatalf("RollbackSnapshot: upid=%q err=%v", upid, err)
	}
	if upid, err := client.DeleteSnapshot(ctx, "pve1", 101, "pre-deploy"); err != nil || upid != "UPID:pve1:qmdelsnapshot:101" {
		t.Fatalf("DeleteSnapshot: upid=%q err=%v", upid, err)
	}

	backupUPID, err := client.CreateBackup(ctx, "pve1", BackupRequest{
		VMID:      101,
		Storage:   "pbs-prod",
		Mode:      "snapshot",
		Compress:  "zstd",
		Protected: true,
	})
	if err != nil || backupUPID != "UPID:pve1:vzdump:101" {
		t.Fatalf("CreateBackup: upid=%q err=%v", backupUPID, err)
	}

	storages, err := client.ListStorages(ctx, "pve1")
	if err != nil || len(storages) != 2 {
		t.Fatalf("ListStorages: %+v, err=%v", storages, err)
	}

	items, err := client.ListStorageContent(ctx, "pve1", "pbs-prod", "backup")
	if err != nil || len(items) != 1 || items[0].VMID != 101 {
		t.Fatalf("ListStorageContent: %+v, err=%v", items, err)
	}

	rules, err := client.ListFirewallRules(ctx, "pve1")
	if err != nil || len(rules) != 1 || rules[0].Dport != "22,443" {
		t.Fatalf("ListFirewallRules: %+v, err=%v", rules, err)
	}

	err = client.AddFirewallRule(ctx, "pve1", FirewallRule{
		Type:    "in",
		Action:  "ACCEPT",
		Enable:  1,
		Proto:   "tcp",
		Dport:   "8006",
		Source:  "10.10.0.0/16",
		Comment: "Proxmox API management",
	})
	if err != nil {
		t.Fatalf("AddFirewallRule: %v", err)
	}

	if err := client.DeleteFirewallRule(ctx, "pve1", 0); err != nil {
		t.Fatalf("DeleteFirewallRule: %v", err)
	}
}

func TestConcurrentClientOperationsRaceSafe(t *testing.T) {
	t.Parallel()

	var totalReqs atomic.Int64

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		totalReqs.Add(1)
		if r.Header.Get("Authorization") != expectedAuthHdr {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		switch {
		case r.URL.Path == "/api2/json/nodes":
			writePVEData(t, w, []NodeSummary{{Node: "pve1", Status: "online"}})
		case strings.HasPrefix(r.URL.Path, "/api2/json/nodes/pve1/qemu/") && strings.HasSuffix(r.URL.Path, "/status/current"):
			writePVEData(t, w, VMStatus{VMID: 100, Name: "vm", Status: "running"})
		case strings.HasPrefix(r.URL.Path, "/api2/json/nodes/pve1/tasks/"):
			writePVEData(t, w, TaskStatus{UPID: "UPID:pve1:ok", Node: "pve1", Status: "stopped", ExitStatus: "OK"})
		default:
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = fmt.Fprintf(w, "boom %s", testTokenSecret)
		}
	}))
	defer srv.Close()

	client, err := NewClient(Config{
		BaseURL:      srv.URL,
		TokenID:      testTokenID,
		TokenSecret:  testTokenSecret,
		PollInterval: 2 * time.Millisecond,
		Logger:       func(string) {},
	})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	const workers = 24
	var wg sync.WaitGroup
	errCh := make(chan error, workers*4)

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			ctx := context.Background()

			if _, err := client.ListNodes(ctx); err != nil {
				errCh <- err
				return
			}
			if _, err := client.GetVMStatus(ctx, "pve1", 100+id); err != nil {
				errCh <- err
				return
			}
			if _, err := client.WaitTask(ctx, "pve1", fmt.Sprintf("UPID:pve1:%d:ok", id)); err != nil {
				errCh <- err
				return
			}
			// Trigger an intentional 500 to test concurrent error redaction under -race
			err := client.doJSON(ctx, http.MethodGet, "/boom", nil, nil, nil)
			if err == nil || strings.Contains(err.Error(), testTokenSecret) {
				errCh <- fmt.Errorf("expected redacted 500 error, got: %v", err)
			}
		}(i)
	}

	wg.Wait()
	close(errCh)

	for err := range errCh {
		t.Fatalf("concurrent worker error: %v", err)
	}
	if totalReqs.Load() < workers*4 {
		t.Fatalf("expected at least %d requests, got %d", workers*4, totalReqs.Load())
	}
}
