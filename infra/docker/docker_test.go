package docker_test

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/infra/docker"
)

// encodeMuxFrame builds a single 8-byte Docker Engine multiplexed log frame.
func encodeMuxFrame(stream docker.StreamType, payload string) []byte {
	data := []byte(payload)
	buf := make([]byte, 8+len(data))
	buf[0] = byte(stream)
	binary.BigEndian.PutUint32(buf[4:8], uint32(len(data)))
	copy(buf[8:], data)
	return buf
}

type fakeContainerRecord struct {
	ID      string
	Name    string
	Image   string
	Cmd     []string
	Running bool
	Stopped bool
	Restarts int
	Labels  map[string]string
}

type fakeServiceRecord struct {
	ID       string
	Version  uint64
	Name     string
	Image    string
	Replicas *uint64
	Global   bool
	Labels   map[string]string
}

type fakeDockerDaemon struct {
	mu         sync.Mutex
	apiVersion string
	containers map[string]*fakeContainerRecord
	services   map[string]*fakeServiceRecord
	nextID     int
}

func newFakeDockerDaemon(apiVersion string) *fakeDockerDaemon {
	rep2 := uint64(2)
	return &fakeDockerDaemon{
		apiVersion: apiVersion,
		containers: map[string]*fakeContainerRecord{
			"c_initial": {
				ID:      "c_initial",
				Name:    "traefik-proxy",
				Image:   "traefik:v3.2",
				Cmd:     []string{"traefik"},
				Running: true,
				Labels:  map[string]string{"provider": "staycloud"},
			},
		},
		services: map[string]*fakeServiceRecord{
			"svc_api": {
				ID:       "svc_api",
				Version:  17,
				Name:     "app_api",
				Image:    "ghcr.io/promovaweb/api:v1.4.0",
				Replicas: &rep2,
				Labels:   map[string]string{"com.docker.stack.namespace": "app"},
			},
			"svc_agent": {
				ID:      "svc_agent",
				Version: 5,
				Name:    "infra_node_exporter",
				Image:   "prom/node-exporter:v1.8.2",
				Global:  true,
				Labels:  map[string]string{"com.docker.stack.namespace": "infra"},
			},
		},
		nextID: 100,
	}
}

func (d *fakeDockerDaemon) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/_ping" {
		w.Header().Set("Api-Version", strings.TrimPrefix(d.apiVersion, "v"))
		w.Header().Set("Ostype", "linux")
		w.Header().Set("Docker-Experimental", "false")
		w.Header().Set("Builder-Version", "2")
		w.Header().Set("Swarm", "active/manager")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("OK"))
		return
	}

	prefix := "/" + d.apiVersion
	if !strings.HasPrefix(r.URL.Path, prefix+"/") {
		writeDaemonError(w, http.StatusBadRequest, fmt.Sprintf("unexpected version prefix in %s (want %s)", r.URL.Path, prefix))
		return
	}
	subpath := strings.TrimPrefix(r.URL.Path, prefix)

	switch {
	case r.Method == http.MethodGet && subpath == "/info":
		d.handleSystemInfo(w)
	case r.Method == http.MethodGet && subpath == "/containers/json":
		d.handleListContainers(w, r)
	case r.Method == http.MethodPost && subpath == "/containers/create":
		d.handleCreateContainer(w, r)
	case strings.HasPrefix(subpath, "/containers/"):
		d.handleContainerRoute(w, r, strings.TrimPrefix(subpath, "/containers/"))
	case r.Method == http.MethodGet && subpath == "/images/json":
		d.handleListImages(w)
	case r.Method == http.MethodGet && subpath == "/networks":
		d.handleListNetworks(w)
	case r.Method == http.MethodGet && subpath == "/volumes":
		d.handleListVolumes(w)
	case r.Method == http.MethodGet && subpath == "/swarm":
		d.handleSwarmInfo(w)
	case r.Method == http.MethodGet && subpath == "/nodes":
		d.handleListNodes(w)
	case r.Method == http.MethodGet && subpath == "/services":
		d.handleListServices(w, r)
	case strings.HasPrefix(subpath, "/services/"):
		d.handleServiceRoute(w, r, strings.TrimPrefix(subpath, "/services/"))
	case r.Method == http.MethodGet && subpath == "/tasks":
		d.handleListTasks(w, r)
	default:
		writeDaemonError(w, http.StatusNotFound, "page not found: "+subpath)
	}
}

func writeDaemonError(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"message": msg})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func (d *fakeDockerDaemon) handleSystemInfo(w http.ResponseWriter) {
	d.mu.Lock()
	total := len(d.containers)
	running := 0
	for _, c := range d.containers {
		if c.Running {
			running++
		}
	}
	d.mu.Unlock()

	writeJSON(w, http.StatusOK, docker.SystemInfo{
		ID:                "STAYCLOUD-NODE-01",
		Name:              "vps-sp-01.staycloud.internal",
		ServerVersion:     "27.3.1",
		OperatingSystem:   "Debian GNU/Linux 12 (bookworm)",
		OSType:            "linux",
		Architecture:      "x86_64",
		NCPU:              8,
		MemTotal:          17179869184,
		Containers:        total,
		ContainersRunning: running,
		ContainersStopped: total - running,
		Images:            4,
		Driver:            "overlay2",
		Labels:            []string{"provider=staycloud", "region=br-sp"},
		Swarm: docker.SwarmStatus{
			NodeID:           "node_mgr_01",
			LocalNodeState:   "active",
			ControlAvailable: true,
			Nodes:            2,
			Managers:         1,
		},
	})
}

func (d *fakeDockerDaemon) handleListContainers(w http.ResponseWriter, r *http.Request) {
	includeAll := r.URL.Query().Get("all") == "true"

	d.mu.Lock()
	defer d.mu.Unlock()

	var out []docker.ContainerSummary
	for _, rec := range d.containers {
		if !includeAll && !rec.Running {
			continue
		}
		state := "exited"
		if rec.Running {
			state = "running"
		}
		out = append(out, docker.ContainerSummary{
			ID:      rec.ID,
			Names:   []string{"/" + rec.Name},
			Image:   rec.Image,
			Command: strings.Join(rec.Cmd, " "),
			Created: 1735689600,
			Labels:  rec.Labels,
			State:   state,
			Status:  state,
		})
	}
	writeJSON(w, http.StatusOK, out)
}

func (d *fakeDockerDaemon) handleCreateContainer(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Image  string            `json:"Image"`
		Cmd    []string          `json:"Cmd"`
		Labels map[string]string `json:"Labels"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeDaemonError(w, http.StatusBadRequest, "invalid json: "+err.Error())
		return
	}
	if strings.TrimSpace(body.Image) == "" {
		writeDaemonError(w, http.StatusBadRequest, "Config.Image is required")
		return
	}

	name := r.URL.Query().Get("name")
	d.mu.Lock()
	defer d.mu.Unlock()

	for _, existing := range d.containers {
		if name != "" && existing.Name == name {
			writeDaemonError(w, http.StatusConflict, fmt.Sprintf("Conflict. The container name %q is already in use.", name))
			return
		}
	}

	d.nextID++
	id := fmt.Sprintf("cnt_%d", d.nextID)
	if name == "" {
		name = id
	}
	d.containers[id] = &fakeContainerRecord{
		ID:     id,
		Name:   name,
		Image:  body.Image,
		Cmd:    body.Cmd,
		Labels: body.Labels,
	}

	writeJSON(w, http.StatusCreated, docker.CreateContainerResponse{
		ID:       id,
		Warnings: []string{},
	})
}

func (d *fakeDockerDaemon) handleContainerRoute(w http.ResponseWriter, r *http.Request, rest string) {
	parts := strings.SplitN(rest, "/", 2)
	id := parts[0]
	action := ""
	if len(parts) == 2 {
		action = parts[1]
	}

	d.mu.Lock()
	rec, exists := d.containers[id]
	if !exists {
		for _, candidate := range d.containers {
			if candidate.Name == id {
				rec = candidate
				exists = true
				break
			}
		}
	}

	if !exists {
		d.mu.Unlock()
		writeDaemonError(w, http.StatusNotFound, "No such container: "+id)
		return
	}

	switch {
	case r.Method == http.MethodGet && action == "json":
		detail := docker.ContainerDetail{
			ID:           rec.ID,
			Name:         "/" + rec.Name,
			Image:        rec.Image,
			RestartCount: rec.Restarts,
			State: docker.ContainerState{
				Running: rec.Running,
				Status: func() string {
					if rec.Running {
						return "running"
					}
					return "exited"
				}(),
			},
			Config: docker.ContainerConfig{
				Image:  rec.Image,
				Cmd:    rec.Cmd,
				Labels: rec.Labels,
			},
		}
		d.mu.Unlock()
		writeJSON(w, http.StatusOK, detail)

	case r.Method == http.MethodPost && action == "start":
		rec.Running = true
		rec.Stopped = false
		d.mu.Unlock()
		w.WriteHeader(http.StatusNoContent)

	case r.Method == http.MethodPost && action == "stop":
		rec.Running = false
		rec.Stopped = true
		d.mu.Unlock()
		w.WriteHeader(http.StatusNoContent)

	case r.Method == http.MethodPost && action == "restart":
		rec.Running = true
		rec.Restarts++
		d.mu.Unlock()
		w.WriteHeader(http.StatusNoContent)

	case r.Method == http.MethodDelete && action == "":
		force := r.URL.Query().Get("force") == "true"
		if rec.Running && !force {
			d.mu.Unlock()
			writeDaemonError(w, http.StatusConflict, "cannot remove a running container without force")
			return
		}
		delete(d.containers, rec.ID)
		d.mu.Unlock()
		w.WriteHeader(http.StatusNoContent)

	case r.Method == http.MethodGet && action == "logs":
		d.mu.Unlock()
		var stream bytes.Buffer
		if r.URL.Query().Get("stdout") == "true" {
			stream.Write(encodeMuxFrame(docker.StreamStdout, "listening on :8080\n"))
			stream.Write(encodeMuxFrame(docker.StreamStdout, "ready to serve requests\n"))
		}
		if r.URL.Query().Get("stderr") == "true" {
			stream.Write(encodeMuxFrame(docker.StreamStderr, "warn: slow query 120ms\n"))
		}
		w.Header().Set("Content-Type", "application/vnd.docker.multiplexed-stream")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(stream.Bytes())

	default:
		d.mu.Unlock()
		writeDaemonError(w, http.StatusNotFound, "unsupported container route")
	}
}

func (d *fakeDockerDaemon) handleListImages(w http.ResponseWriter) {
	writeJSON(w, http.StatusOK, []docker.ImageSummary{
		{
			ID:         "sha256:aaa111",
			RepoTags:   []string{"traefik:v3.2"},
			Size:       145000000,
			Containers: 1,
		},
		{
			ID:         "sha256:bbb222",
			RepoTags:   []string{"postgres:17-alpine"},
			Size:       256000000,
			Containers: 2,
		},
	})
}

func (d *fakeDockerDaemon) handleListNetworks(w http.ResponseWriter) {
	writeJSON(w, http.StatusOK, []docker.NetworkSummary{
		{
			ID:         "net_overlay_01",
			Name:       "traefik_public",
			Scope:      "swarm",
			Driver:     "overlay",
			Attachable: true,
		},
	})
}

func (d *fakeDockerDaemon) handleListVolumes(w http.ResponseWriter) {
	writeJSON(w, http.StatusOK, docker.VolumeListResponse{
		Volumes: []docker.VolumeSummary{
			{
				Name:       "pg_data",
				Driver:     "local",
				Mountpoint: "/var/lib/docker/volumes/pg_data/_data",
				Scope:      "local",
			},
		},
	})
}

func (d *fakeDockerDaemon) handleSwarmInfo(w http.ResponseWriter) {
	writeJSON(w, http.StatusOK, docker.SwarmInfo{
		ID:      "swarm_cluster_staycloud_sp",
		Version: docker.ObjectVersion{Index: 42},
		Spec: docker.SwarmSpec{
			Name:   "default",
			Labels: map[string]string{"provider": "staycloud"},
		},
	})
}

func (d *fakeDockerDaemon) handleListNodes(w http.ResponseWriter) {
	writeJSON(w, http.StatusOK, []docker.SwarmNode{
		{
			ID:      "node_mgr_01",
			Version: docker.ObjectVersion{Index: 10},
			Spec: docker.NodeSpec{
				Name:         "vps-mgr-01",
				Role:         "manager",
				Availability: "active",
				Labels:       map[string]string{"provider": "staycloud"},
			},
			Description: docker.NodeDescription{
				Hostname: "vps-mgr-01",
				Platform: docker.NodePlatform{OS: "linux", Architecture: "x86_64"},
			},
			Status:        docker.NodeStatus{State: "ready", Addr: "10.10.0.1"},
			ManagerStatus: &docker.ManagerStatus{Leader: true, Reachability: "reachable", Addr: "10.10.0.1:2377"},
		},
		{
			ID:      "node_wrk_01",
			Version: docker.ObjectVersion{Index: 11},
			Spec: docker.NodeSpec{
				Name:         "vps-wrk-01",
				Role:         "worker",
				Availability: "active",
				Labels:       map[string]string{"provider": "staycloud"},
			},
			Description: docker.NodeDescription{
				Hostname: "vps-wrk-01",
				Platform: docker.NodePlatform{OS: "linux", Architecture: "x86_64"},
			},
			Status: docker.NodeStatus{State: "ready", Addr: "10.10.0.2"},
		},
	})
}

func (d *fakeDockerDaemon) toSwarmService(rec *fakeServiceRecord, includeStatus bool) docker.SwarmService {
	var mode docker.ServiceMode
	var desired uint64 = 1
	if rec.Global {
		mode.Global = &struct{}{}
	} else if rec.Replicas != nil {
		rep := *rec.Replicas
		desired = rep
		mode.Replicated = &docker.ReplicatedService{Replicas: &rep}
	}

	svc := docker.SwarmService{
		ID:      rec.ID,
		Version: docker.ObjectVersion{Index: rec.Version},
		Spec: docker.ServiceSpec{
			Name:   rec.Name,
			Labels: rec.Labels,
			TaskTemplate: map[string]any{
				"ContainerSpec": map[string]any{
					"Image": rec.Image,
				},
				"Placement": map[string]any{
					"Constraints": []string{"node.labels.provider==staycloud"},
				},
			},
			Mode: mode,
		},
	}
	if includeStatus {
		svc.ServiceStatus = &docker.ServiceStatus{
			RunningTasks: desired,
			DesiredTasks: desired,
		}
	}
	return svc
}

func (d *fakeDockerDaemon) handleListServices(w http.ResponseWriter, r *http.Request) {
	includeStatus := r.URL.Query().Get("status") == "true"
	d.mu.Lock()
	defer d.mu.Unlock()

	out := make([]docker.SwarmService, 0, len(d.services))
	for _, rec := range d.services {
		out = append(out, d.toSwarmService(rec, includeStatus))
	}
	writeJSON(w, http.StatusOK, out)
}

func (d *fakeDockerDaemon) handleServiceRoute(w http.ResponseWriter, r *http.Request, rest string) {
	parts := strings.SplitN(rest, "/", 2)
	id := parts[0]
	action := ""
	if len(parts) == 2 {
		action = parts[1]
	}

	d.mu.Lock()
	rec, ok := d.services[id]
	if !ok {
		for _, candidate := range d.services {
			if candidate.Name == id {
				rec = candidate
				ok = true
				break
			}
		}
	}
	if !ok {
		d.mu.Unlock()
		writeDaemonError(w, http.StatusNotFound, "service "+id+" not found")
		return
	}

	switch {
	case r.Method == http.MethodGet && action == "":
		svc := d.toSwarmService(rec, true)
		d.mu.Unlock()
		writeJSON(w, http.StatusOK, svc)

	case r.Method == http.MethodPost && action == "update":
		verStr := r.URL.Query().Get("version")
		ver, err := strconv.ParseUint(verStr, 10, 64)
		if err != nil || ver != rec.Version {
			d.mu.Unlock()
			writeDaemonError(w, http.StatusConflict, "rpc error: code = Unknown desc = update out of sequence")
			return
		}

		var updatedSpec map[string]any
		if err := json.NewDecoder(r.Body).Decode(&updatedSpec); err != nil {
			d.mu.Unlock()
			writeDaemonError(w, http.StatusBadRequest, err.Error())
			return
		}

		// Verify placement constraints inside TaskTemplate were preserved lossless!
		tt, _ := updatedSpec["TaskTemplate"].(map[string]any)
		if tt == nil || tt["Placement"] == nil {
			d.mu.Unlock()
			writeDaemonError(w, http.StatusBadRequest, "TaskTemplate.Placement lost during scale update")
			return
		}

		mode, _ := updatedSpec["Mode"].(map[string]any)
		rep, _ := mode["Replicated"].(map[string]any)
		repFloat, ok := rep["Replicas"].(float64)
		if !ok {
			d.mu.Unlock()
			writeDaemonError(w, http.StatusBadRequest, "Mode.Replicated.Replicas missing")
			return
		}
		newCount := uint64(repFloat)
		rec.Replicas = &newCount
		rec.Version++
		d.mu.Unlock()

		writeJSON(w, http.StatusOK, docker.ServiceUpdateResponse{Warnings: nil})

	case r.Method == http.MethodGet && action == "logs":
		svcName := rec.Name
		d.mu.Unlock()
		var buf bytes.Buffer
		buf.Write(encodeMuxFrame(docker.StreamStdout, svcName+" task.1 started\n"))
		buf.Write(encodeMuxFrame(docker.StreamStderr, svcName+" task.2 healthcheck retry\n"))
		w.Header().Set("Content-Type", "application/vnd.docker.multiplexed-stream")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(buf.Bytes())

	default:
		d.mu.Unlock()
		writeDaemonError(w, http.StatusNotFound, "unknown service action")
	}
}

func (d *fakeDockerDaemon) handleListTasks(w http.ResponseWriter, r *http.Request) {
	allTasks := []docker.SwarmTask{
		{
			ID:           "task_app_1",
			ServiceID:    "svc_api",
			NodeID:       "node_mgr_01",
			Slot:         1,
			DesiredState: "running",
			Labels:       map[string]string{"com.docker.stack.namespace": "app"},
			Status: docker.TaskStatus{
				State:           "running",
				ContainerStatus: docker.TaskContainerStatus{ContainerID: "cnt_task_1", PID: 4120},
			},
		},
		{
			ID:           "task_app_2",
			ServiceID:    "svc_api",
			NodeID:       "node_wrk_01",
			Slot:         2,
			DesiredState: "running",
			Labels:       map[string]string{"com.docker.stack.namespace": "app"},
			Status: docker.TaskStatus{
				State:           "running",
				ContainerStatus: docker.TaskContainerStatus{ContainerID: "cnt_task_2", PID: 9811},
			},
		},
		{
			ID:           "task_infra_1",
			ServiceID:    "svc_agent",
			NodeID:       "node_mgr_01",
			DesiredState: "running",
			Labels:       map[string]string{"com.docker.stack.namespace": "infra"},
			Status: docker.TaskStatus{
				State: "running",
			},
		},
	}

	rawFilters := r.URL.Query().Get("filters")
	if rawFilters == "" {
		writeJSON(w, http.StatusOK, allTasks)
		return
	}

	var parsed map[string]map[string]bool
	if err := json.Unmarshal([]byte(rawFilters), &parsed); err != nil {
		writeDaemonError(w, http.StatusBadRequest, "bad filters: "+err.Error())
		return
	}

	var filtered []docker.SwarmTask
	for _, task := range allTasks {
		if svcMap, ok := parsed["service"]; ok && !svcMap[task.ServiceID] {
			continue
		}
		if stateMap, ok := parsed["desired-state"]; ok && !stateMap[task.DesiredState] {
			continue
		}
		if nodeMap, ok := parsed["node"]; ok && !nodeMap[task.NodeID] {
			continue
		}
		if lblMap, ok := parsed["label"]; ok {
			matchedAll := true
			for expr := range lblMap {
				kv := strings.SplitN(expr, "=", 2)
				if len(kv) == 2 {
					if task.Labels[kv[0]] != kv[1] {
						matchedAll = false
						break
					}
				} else if _, exists := task.Labels[kv[0]]; !exists {
					matchedAll = false
					break
				}
			}
			if !matchedAll {
				continue
			}
		}
		filtered = append(filtered, task)
	}
	writeJSON(w, http.StatusOK, filtered)
}

func TestUnixSocketClient_EndToEnd(t *testing.T) {
	t.Parallel()

	daemon := newFakeDockerDaemon("v1.45")
	sockPath := filepath.Join(t.TempDir(), "docker.sock")

	ln, err := net.Listen("unix", sockPath)
	if err != nil {
		t.Fatalf("listen unix socket: %v", err)
	}
	srv := &http.Server{
		Handler:           daemon,
		ReadHeaderTimeout: 5 * time.Second,
	}
	go func() {
		_ = srv.Serve(ln)
	}()
	t.Cleanup(func() {
		_ = srv.Close()
	})

	client := docker.NewUnixClient(sockPath)
	if client.SocketPath() != sockPath {
		t.Fatalf("SocketPath() = %q, want %q", client.SocketPath(), sockPath)
	}
	if client.APIVersion() != docker.DefaultAPIVersion {
		t.Fatalf("APIVersion() = %q, want %q", client.APIVersion(), docker.DefaultAPIVersion)
	}

	ctx := context.Background()
	ping, err := client.Ping(ctx)
	if err != nil {
		t.Fatalf("Ping over unix socket: %v", err)
	}
	if ping.Status != "OK" || ping.APIVersion != "1.45" || ping.OSType != "linux" {
		t.Fatalf("unexpected PingResponse: %+v", ping)
	}

	info, err := client.SystemInfo(ctx)
	if err != nil {
		t.Fatalf("SystemInfo over unix socket: %v", err)
	}
	if info.Name != "vps-sp-01.staycloud.internal" || info.NCPU != 8 {
		t.Fatalf("unexpected SystemInfo: %+v", info)
	}
}

func TestHTTPAndTLSClient_Options(t *testing.T) {
	t.Parallel()

	daemon := newFakeDockerDaemon("v1.46")
	tlsSrv := httptest.NewTLSServer(daemon)
	defer tlsSrv.Close()

	tlsHttpClient := tlsSrv.Client()
	tr := tlsHttpClient.Transport.(*http.Transport)

	tcpURL := strings.Replace(tlsSrv.URL, "https://", "tcp://", 1)
	client, err := docker.NewHTTPClient(
		tcpURL,
		docker.WithAPIVersion("1.46"),
		docker.WithTLSConfig(tr.TLSClientConfig),
		docker.WithUserAgent("staycloud-agent/2.0"),
	)
	if err != nil {
		t.Fatalf("NewHTTPClient with TLS: %v", err)
	}
	if client.APIVersion() != "v1.46" {
		t.Fatalf("APIVersion() = %q, want v1.46", client.APIVersion())
	}
	if !strings.HasPrefix(client.BaseURL(), "https://") {
		t.Fatalf("expected https:// upgrade when WithTLSConfig is set, got %q", client.BaseURL())
	}

	ping, err := client.Ping(context.Background())
	if err != nil {
		t.Fatalf("Ping over TLS: %v", err)
	}
	if ping.Status != "OK" || ping.APIVersion != "1.46" {
		t.Fatalf("unexpected TLS Ping: %+v", ping)
	}

	if _, err := docker.NewHTTPClient(""); !errors.Is(err, docker.ErrInvalidBaseURL) {
		t.Fatalf("expected ErrInvalidBaseURL on empty baseURL, got %v", err)
	}
	if _, err := docker.NewHTTPClient("ftp://example.com"); !errors.Is(err, docker.ErrInvalidBaseURL) {
		t.Fatalf("expected ErrInvalidBaseURL on unsupported scheme, got %v", err)
	}
	if _, err := docker.NewHTTPClient("http://127.0.0.1:2375", docker.WithHTTPClient(&http.Client{}), docker.WithTLSConfig(&tls.Config{MinVersion: tls.VersionTLS13})); err != nil {
		t.Fatalf("NewHTTPClient with custom HTTPClient + TLSConfig: %v", err)
	}
}

func TestContainerLifecycleAndLogs(t *testing.T) {
	t.Parallel()

	daemon := newFakeDockerDaemon("v1.45")
	srv := httptest.NewServer(daemon)
	defer srv.Close()

	client, err := docker.NewHTTPClient(srv.URL)
	if err != nil {
		t.Fatalf("NewHTTPClient: %v", err)
	}
	ctx := context.Background()

	// Create container
	created, err := client.CreateContainer(ctx, docker.CreateContainerRequest{
		Name: "redis-cache",
		Config: docker.ContainerConfig{
			Image:  "redis:7-alpine",
			Cmd:    []string{"redis-server", "--appendonly", "yes"},
			Labels: map[string]string{"provider": "staycloud"},
		},
	})
	if err != nil {
		t.Fatalf("CreateContainer: %v", err)
	}
	if created.ID == "" {
		t.Fatal("expected non-empty created container ID")
	}

	// Duplicate name returns 409 Conflict
	_, err = client.CreateContainer(ctx, docker.CreateContainerRequest{
		Name:   "redis-cache",
		Config: docker.ContainerConfig{Image: "redis:7-alpine"},
	})
	if !docker.IsConflict(err) {
		t.Fatalf("expected 409 IsConflict on duplicate name, got %v", err)
	}

	// List running only -> redis-cache is not running yet
	runningList, err := client.ListContainers(ctx, docker.ListContainersOptions{All: false})
	if err != nil {
		t.Fatalf("ListContainers(All:false): %v", err)
	}
	if len(runningList) != 1 {
		t.Fatalf("expected 1 running container before StartContainer, got %d", len(runningList))
	}

	// Start, Inspect, Restart, Logs, Stop, Remove
	if err := client.StartContainer(ctx, created.ID); err != nil {
		t.Fatalf("StartContainer: %v", err)
	}

	detail, err := client.InspectContainer(ctx, created.ID)
	if err != nil {
		t.Fatalf("InspectContainer: %v", err)
	}
	if !detail.State.Running || detail.Image != "redis:7-alpine" {
		t.Fatalf("unexpected ContainerDetail after start: %+v", detail)
	}

	timeout := 5
	if err := client.RestartContainer(ctx, created.ID, docker.StopContainerOptions{TimeoutSeconds: &timeout}); err != nil {
		t.Fatalf("RestartContainer: %v", err)
	}

	logs, err := client.ContainerLogs(ctx, created.ID, docker.LogOptions{Tail: "50", Timestamps: true})
	if err != nil {
		t.Fatalf("ContainerLogs: %v", err)
	}
	if len(logs) != 3 {
		t.Fatalf("expected 3 demultiplexed log frames, got %d", len(logs))
	}
	if logs[0].Stream != docker.StreamStdout || logs[0].Text() != "listening on :8080\n" {
		t.Fatalf("unexpected frame 0: stream=%s text=%q", logs[0].Stream, logs[0].Text())
	}
	if logs[2].Stream != docker.StreamStderr || logs[2].Text() != "warn: slow query 120ms\n" {
		t.Fatalf("unexpected frame 2: stream=%s text=%q", logs[2].Stream, logs[2].Text())
	}

	if err := client.StopContainer(ctx, created.ID, docker.StopContainerOptions{TimeoutSeconds: &timeout}); err != nil {
		t.Fatalf("StopContainer: %v", err)
	}

	if err := client.RemoveContainer(ctx, created.ID, docker.RemoveContainerOptions{RemoveVolumes: true}); err != nil {
		t.Fatalf("RemoveContainer: %v", err)
	}

	_, err = client.InspectContainer(ctx, created.ID)
	if !docker.IsNotFound(err) {
		t.Fatalf("expected 404 IsNotFound after RemoveContainer, got %v", err)
	}
	var apiErr *docker.APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusNotFound || !strings.Contains(apiErr.Error(), "404") {
		t.Fatalf("expected populated *docker.APIError, got %T: %v", err, err)
	}
}

func TestDemuxLogs_EdgeCases(t *testing.T) {
	t.Parallel()

	var raw bytes.Buffer
	raw.Write(encodeMuxFrame(docker.StreamStdout, "alpha"))
	raw.Write(encodeMuxFrame(docker.StreamStderr, "beta"))
	raw.Write(encodeMuxFrame(docker.StreamStdout, "")) // zero-length payload frame

	entries, err := docker.DemuxLogs(&raw)
	if err != nil {
		t.Fatalf("DemuxLogs valid stream: %v", err)
	}
	if len(entries) != 3 {
		t.Fatalf("expected 3 entries, got %d", len(entries))
	}
	if entries[0].Text() != "alpha" || entries[1].Text() != "beta" || len(entries[2].Payload) != 0 {
		t.Fatalf("unexpected entries: %+v", entries)
	}

	// Truncated header
	if _, err := docker.DemuxLogs(bytes.NewReader([]byte{1, 0, 0})); err == nil {
		t.Fatal("expected error on truncated 8-byte header")
	}

	// Corrupted padding bytes
	badPadding := []byte{1, 9, 0, 0, 0, 0, 0, 2, 'o', 'k'}
	if _, err := docker.DemuxLogs(bytes.NewReader(badPadding)); err == nil {
		t.Fatal("expected error on non-zero padding bytes")
	}

	// Truncated payload
	shortPayload := []byte{2, 0, 0, 0, 0, 0, 0, 10, 'a', 'b'}
	if _, err := docker.DemuxLogs(bytes.NewReader(shortPayload)); err == nil {
		t.Fatal("expected error on truncated frame payload")
	}
}

func TestImagesNetworksAndVolumes(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(newFakeDockerDaemon("v1.45"))
	defer srv.Close()

	client, err := docker.NewHTTPClient(srv.URL)
	if err != nil {
		t.Fatalf("NewHTTPClient: %v", err)
	}
	ctx := context.Background()

	images, err := client.ListImages(ctx, docker.ListImagesOptions{All: true})
	if err != nil {
		t.Fatalf("ListImages: %v", err)
	}
	if len(images) != 2 || images[0].RepoTags[0] != "traefik:v3.2" {
		t.Fatalf("unexpected images: %+v", images)
	}

	networks, err := client.ListNetworks(ctx, docker.ListNetworksOptions{})
	if err != nil {
		t.Fatalf("ListNetworks: %v", err)
	}
	if len(networks) != 1 || networks[0].Name != "traefik_public" || networks[0].Driver != "overlay" {
		t.Fatalf("unexpected networks: %+v", networks)
	}

	vols, err := client.ListVolumes(ctx, docker.ListVolumesOptions{})
	if err != nil {
		t.Fatalf("ListVolumes: %v", err)
	}
	if len(vols.Volumes) != 1 || vols.Volumes[0].Name != "pg_data" {
		t.Fatalf("unexpected volumes: %+v", vols)
	}
}

func TestSwarmOrchestration(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(newFakeDockerDaemon("v1.45"))
	defer srv.Close()

	client, err := docker.NewHTTPClient(srv.URL)
	if err != nil {
		t.Fatalf("NewHTTPClient: %v", err)
	}
	ctx := context.Background()

	swarmInfo, err := client.SwarmInfo(ctx)
	if err != nil {
		t.Fatalf("SwarmInfo: %v", err)
	}
	if swarmInfo.ID != "swarm_cluster_staycloud_sp" || swarmInfo.Spec.Labels["provider"] != "staycloud" {
		t.Fatalf("unexpected SwarmInfo: %+v", swarmInfo)
	}

	nodes, err := client.ListNodes(ctx, docker.ListNodesOptions{})
	if err != nil {
		t.Fatalf("ListNodes: %v", err)
	}
	if len(nodes) != 2 || nodes[0].ManagerStatus == nil || !nodes[0].ManagerStatus.Leader {
		t.Fatalf("unexpected SwarmNodes: %+v", nodes)
	}

	services, err := client.ListServices(ctx, docker.ListServicesOptions{Status: true})
	if err != nil {
		t.Fatalf("ListServices: %v", err)
	}
	if len(services) != 2 {
		t.Fatalf("expected 2 services, got %d", len(services))
	}

	svcBefore, err := client.InspectService(ctx, "svc_api")
	if err != nil {
		t.Fatalf("InspectService(svc_api): %v", err)
	}
	if svcBefore.Replicas() != 2 || svcBefore.Image() != "ghcr.io/promovaweb/api:v1.4.0" {
		t.Fatalf("unexpected InspectService before scale: replicas=%d image=%q", svcBefore.Replicas(), svcBefore.Image())
	}

	// Scale replicated service from 2 to 5 replicas
	if _, err := client.ScaleService(ctx, "svc_api", 5); err != nil {
		t.Fatalf("ScaleService(svc_api, 5): %v", err)
	}

	svcAfter, err := client.InspectService(ctx, "svc_api")
	if err != nil {
		t.Fatalf("InspectService after scale: %v", err)
	}
	if svcAfter.Replicas() != 5 || svcAfter.Version.Index != svcBefore.Version.Index+1 {
		t.Fatalf("expected replicas=5 and incremented Version.Index, got replicas=%d version=%d", svcAfter.Replicas(), svcAfter.Version.Index)
	}

	// Global service must reject ScaleService with ErrGlobalService
	if _, err := client.ScaleService(ctx, "svc_agent", 3); !errors.Is(err, docker.ErrGlobalService) {
		t.Fatalf("expected ErrGlobalService on global service, got %v", err)
	}

	// Empty ID validation across methods
	if _, err := client.InspectContainer(ctx, " "); !errors.Is(err, docker.ErrEmptyID) {
		t.Fatalf("expected ErrEmptyID on InspectContainer, got %v", err)
	}
	if err := client.StartContainer(ctx, ""); !errors.Is(err, docker.ErrEmptyID) {
		t.Fatalf("expected ErrEmptyID on StartContainer, got %v", err)
	}
	if err := client.StopContainer(ctx, "", docker.StopContainerOptions{}); !errors.Is(err, docker.ErrEmptyID) {
		t.Fatalf("expected ErrEmptyID on StopContainer, got %v", err)
	}
	if err := client.RestartContainer(ctx, "", docker.StopContainerOptions{}); !errors.Is(err, docker.ErrEmptyID) {
		t.Fatalf("expected ErrEmptyID on RestartContainer, got %v", err)
	}
	if err := client.RemoveContainer(ctx, "", docker.RemoveContainerOptions{}); !errors.Is(err, docker.ErrEmptyID) {
		t.Fatalf("expected ErrEmptyID on RemoveContainer, got %v", err)
	}
	if _, err := client.ContainerLogs(ctx, "", docker.LogOptions{}); !errors.Is(err, docker.ErrEmptyID) {
		t.Fatalf("expected ErrEmptyID on ContainerLogs, got %v", err)
	}
	if _, err := client.InspectService(ctx, ""); !errors.Is(err, docker.ErrEmptyID) {
		t.Fatalf("expected ErrEmptyID on InspectService, got %v", err)
	}
	if _, err := client.ScaleService(ctx, "", 1); !errors.Is(err, docker.ErrEmptyID) {
		t.Fatalf("expected ErrEmptyID on ScaleService, got %v", err)
	}
	if _, err := client.ServiceLogs(ctx, "", docker.LogOptions{}); !errors.Is(err, docker.ErrEmptyID) {
		t.Fatalf("expected ErrEmptyID on ServiceLogs, got %v", err)
	}

	// StreamType.String() coverage
	for _, tc := range []struct {
		st   docker.StreamType
		want string
	}{
		{docker.StreamStdin, "stdin"},
		{docker.StreamStdout, "stdout"},
		{docker.StreamStderr, "stderr"},
		{docker.StreamSystemErr, "systemerr"},
		{docker.StreamType(9), "unknown(9)"},
	} {
		if got := tc.st.String(); got != tc.want {
			t.Fatalf("StreamType(%d).String() = %q, want %q", tc.st, got, tc.want)
		}
	}

	// unix:// scheme via NewHTTPClient and default socket in NewUnixClient("")
	defaultUnix := docker.NewUnixClient("")
	if defaultUnix.SocketPath() != docker.DefaultUnixSocket {
		t.Fatalf("SocketPath() = %q, want %q", defaultUnix.SocketPath(), docker.DefaultUnixSocket)
	}
	unixViaHTTP, err := docker.NewHTTPClient("unix:///tmp/custom-docker.sock", docker.WithUnversionedAPI())
	if err != nil || unixViaHTTP.SocketPath() != "/tmp/custom-docker.sock" || unixViaHTTP.APIVersion() != "" {
		t.Fatalf("unexpected unix:// NewHTTPClient result: err=%v sock=%q ver=%q", err, unixViaHTTP.SocketPath(), unixViaHTTP.APIVersion())
	}

	// ServiceLogs demux
	svcLogs, err := client.ServiceLogs(ctx, "svc_api", docker.LogOptions{Tail: "20"})
	if err != nil {
		t.Fatalf("ServiceLogs: %v", err)
	}
	if len(svcLogs) != 2 || svcLogs[0].Stream != docker.StreamStdout || svcLogs[1].Stream != docker.StreamStderr {
		t.Fatalf("unexpected ServiceLogs: %+v", svcLogs)
	}

	// ListTasks filtered by Stack
	appTasks, err := client.ListTasks(ctx, docker.TaskFilter{
		Stack:        "app",
		DesiredState: "running",
	})
	if err != nil {
		t.Fatalf("ListTasks(stack=app): %v", err)
	}
	if len(appTasks) != 2 {
		t.Fatalf("expected 2 tasks in stack 'app', got %d", len(appTasks))
	}

	infraTasks, err := client.ListTasks(ctx, docker.TaskFilter{Stack: "infra"})
	if err != nil {
		t.Fatalf("ListTasks(stack=infra): %v", err)
	}
	if len(infraTasks) != 1 || infraTasks[0].ServiceID != "svc_agent" {
		t.Fatalf("unexpected infra tasks: %+v", infraTasks)
	}
}

func TestClientConcurrency_RaceSafe(t *testing.T) {
	t.Parallel()

	sockPath := filepath.Join(t.TempDir(), "swarm.sock")
	ln, err := net.Listen("unix", sockPath)
	if err != nil {
		t.Fatalf("listen unix: %v", err)
	}
	srv := &http.Server{
		Handler:           newFakeDockerDaemon("v1.45"),
		ReadHeaderTimeout: 5 * time.Second,
	}
	go func() { _ = srv.Serve(ln) }()
	t.Cleanup(func() { _ = srv.Close() })

	client := docker.NewUnixClient(sockPath)
	ctx := context.Background()

	const workers = 16
	var wg sync.WaitGroup
	errCh := make(chan error, workers*4)

	for i := range workers {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()

			if _, err := client.Ping(ctx); err != nil {
				errCh <- fmt.Errorf("worker %d Ping: %w", idx, err)
				return
			}
			if _, err := client.ListContainers(ctx, docker.ListContainersOptions{All: true}); err != nil {
				errCh <- fmt.Errorf("worker %d ListContainers: %w", idx, err)
				return
			}
			if _, err := client.ContainerLogs(ctx, "c_initial", docker.LogOptions{}); err != nil {
				errCh <- fmt.Errorf("worker %d ContainerLogs: %w", idx, err)
				return
			}
			if _, err := client.ListTasks(ctx, docker.TaskFilter{Stack: "app"}); err != nil {
				errCh <- fmt.Errorf("worker %d ListTasks: %w", idx, err)
				return
			}
		}(i)
	}

	wg.Wait()
	close(errCh)

	for err := range errCh {
		t.Errorf("concurrent operation error: %v", err)
	}
}
