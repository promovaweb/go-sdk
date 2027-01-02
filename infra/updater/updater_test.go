package updater_test

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/infra/updater"
)

func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func generateKeyPair(t *testing.T) (ed25519.PublicKey, ed25519.PrivateKey) {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate ed25519 key: %v", err)
	}
	return pub, priv
}

func TestParseAndCompareSemver(t *testing.T) {
	t.Parallel()

	cases := []struct {
		a, b string
		want int
	}{
		{"v1.0.0", "1.0.0", 0},
		{"1.2.3", "1.2.4", -1},
		{"1.10.0", "1.2.0", 1},
		{"2.0.0-alpha.1", "2.0.0", -1},
		{"2.0.0-alpha.1", "2.0.0-alpha.2", -1},
		{"2.0.0-alpha.2", "2.0.0-alpha.10", -1},
		{"2.0.0-alpha.1", "2.0.0-beta.1", -1},
		{"2.0.0-1", "2.0.0-alpha", -1},
		{"1.0.0+build.1", "1.0.0+build.2", 0},
	}

	for _, tc := range cases {
		got, err := updater.CompareSemver(tc.a, tc.b)
		if err != nil {
			t.Fatalf("CompareSemver(%q, %q) unexpected error: %v", tc.a, tc.b, err)
		}
		if got != tc.want {
			t.Errorf("CompareSemver(%q, %q) = %d, want %d", tc.a, tc.b, got, tc.want)
		}
	}

	for _, bad := range []string{"", "1.2", "v1.2.x", "1.2.3-", "1.2.3+"} {
		if _, err := updater.ParseSemver(bad); !errors.Is(err, updater.ErrInvalidSemver) {
			t.Errorf("ParseSemver(%q) err = %v, want ErrInvalidSemver", bad, err)
		}
	}
}

func TestGitHubReleaseSourceChannelsAndChecksums(t *testing.T) {
	t.Parallel()

	payload := []byte("new-binary-linux-amd64-v1.2.0")
	checksum := sha256Hex(payload)

	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/promovaweb/demo/releases":
			releases := []map[string]any{
				{
					"tag_name":     "v1.3.0-beta.1",
					"draft":        false,
					"prerelease":   true,
					"body":         "beta notes",
					"published_at": time.Now().UTC().Format(time.RFC3339),
					"assets": []map[string]any{
						{"name": "demo_linux_amd64.tar.gz", "browser_download_url": srv.URL + "/dl/beta"},
					},
				},
				{
					"tag_name":     "v1.2.0",
					"draft":        false,
					"prerelease":   false,
					"body":         "stable notes",
					"published_at": time.Now().UTC().Format(time.RFC3339),
					"assets": []map[string]any{
						{"name": "demo_linux_amd64", "browser_download_url": srv.URL + "/dl/stable"},
						{"name": "checksums.txt", "browser_download_url": srv.URL + "/dl/checksums.txt"},
					},
				},
				{
					"tag_name":   "v2.0.0",
					"draft":      true,
					"prerelease": false,
					"assets":     []map[string]any{},
				},
			}
			_ = json.NewEncoder(w).Encode(releases)
		case "/dl/checksums.txt":
			_, _ = fmt.Fprintf(w, "%s  demo_linux_amd64\n", checksum)
		case "/dl/stable":
			_, _ = w.Write(payload)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	src := &updater.GitHubReleaseSource{
		Owner:      "promovaweb",
		Repo:       "demo",
		BaseURL:    srv.URL,
		GOOS:       "linux",
		GOARCH:     "amd64",
		HTTPClient: srv.Client(),
	}

	u := updater.New(src, updater.WithHTTPClient(srv.Client()))
	check, err := u.CheckUpdate(context.Background(), "v1.0.0")
	if err != nil {
		t.Fatalf("CheckUpdate stable: %v", err)
	}
	if !check.UpdateAvailable || check.LatestVersion != "v1.2.0" {
		t.Fatalf("unexpected check: %+v", check)
	}
	if check.Release.SHA256 != checksum {
		t.Fatalf("got checksum %q, want %q", check.Release.SHA256, checksum)
	}

	// Prerelease channel should pick v1.3.0-beta.1.
	uBeta := updater.New(src, updater.WithChannel(updater.ChannelPrerelease), updater.WithHTTPClient(srv.Client()))
	checkBeta, err := uBeta.CheckUpdate(context.Background(), "v1.2.0")
	if err != nil {
		t.Fatalf("CheckUpdate prerelease: %v", err)
	}
	if !checkBeta.UpdateAvailable || checkBeta.LatestVersion != "v1.3.0-beta.1" {
		t.Fatalf("unexpected beta check: %+v", checkBeta)
	}
}

func TestManifestSourceApplySignedAndBackup(t *testing.T) {
	t.Parallel()

	pub, priv := generateKeyPair(t)
	newBin := []byte("#!/bin/sh\necho v2.0.0\n")
	sum := sha256Hex(newBin)
	sigHex := hex.EncodeToString(ed25519.Sign(priv, newBin))

	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/manifest.json":
			m := updater.Manifest{
				Version:      "v2.0.0",
				Channel:      updater.ChannelStable,
				ReleaseNotes: "Major release",
				Platforms: map[string]updater.ManifestPlatform{
					"linux/amd64": {
						AssetName:    "app-linux-amd64",
						URL:          srv.URL + "/bin/app",
						SHA256:       sum,
						SignatureHex: sigHex,
					},
				},
			}
			_ = json.NewEncoder(w).Encode(m)
		case "/bin/app":
			_, _ = w.Write(newBin)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	dir := t.TempDir()
	target := filepath.Join(dir, "app")
	oldBin := []byte("#!/bin/sh\necho v1.0.0\n")
	if err := os.WriteFile(target, oldBin, 0o755); err != nil {
		t.Fatalf("write old binary: %v", err)
	}

	src := &updater.ManifestSource{
		URL:        srv.URL + "/manifest.json",
		GOOS:       "linux",
		GOARCH:     "amd64",
		HTTPClient: srv.Client(),
	}
	u := updater.New(src, updater.WithPublicKey(pub), updater.WithHTTPClient(srv.Client()))

	check, err := u.CheckUpdate(context.Background(), "v1.0.0")
	if err != nil {
		t.Fatalf("CheckUpdate: %v", err)
	}
	if !check.UpdateAvailable {
		t.Fatalf("expected update available")
	}

	// DryRun must not alter target.
	dryRes, err := u.Apply(context.Background(), check.Release, updater.ApplyOptions{
		TargetPath: target,
		DryRun:     true,
	})
	if err != nil {
		t.Fatalf("Apply DryRun: %v", err)
	}
	if !dryRes.DryRun || !dryRes.SignatureVerified {
		t.Fatalf("unexpected dryRun result: %+v", dryRes)
	}
	gotAfterDry, _ := os.ReadFile(target)
	if string(gotAfterDry) != string(oldBin) {
		t.Fatalf("DryRun modified target binary")
	}

	// Real Apply with OnProgress.
	var progressCalls atomic.Int64
	res, err := u.Apply(context.Background(), check.Release, updater.ApplyOptions{
		TargetPath: target,
		OnProgress: func(downloaded, total int64) {
			progressCalls.Add(1)
		},
	})
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if progressCalls.Load() == 0 {
		t.Errorf("expected OnProgress to be called")
	}
	if !res.SignatureVerified || res.BackupPath != target+".old" {
		t.Fatalf("unexpected ApplyResult: %+v", res)
	}

	gotNew, _ := os.ReadFile(target)
	if string(gotNew) != string(newBin) {
		t.Fatalf("target content mismatch")
	}
	gotOld, _ := os.ReadFile(res.BackupPath)
	if string(gotOld) != string(oldBin) {
		t.Fatalf("backup content mismatch")
	}
}

func TestApplyRejectsCorruptedChecksumAndInvalidSignature(t *testing.T) {
	t.Parallel()

	pub, priv := generateKeyPair(t)
	goodBin := []byte("valid-binary-data")
	goodSum := sha256Hex(goodBin)
	goodSig := hex.EncodeToString(ed25519.Sign(priv, goodBin))

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(goodBin)
	}))
	defer srv.Close()

	dir := t.TempDir()
	target := filepath.Join(dir, "tool")
	original := []byte("original-tool")
	if err := os.WriteFile(target, original, 0o755); err != nil {
		t.Fatalf("write target: %v", err)
	}

	u := updater.New(nil, updater.WithPublicKey(pub), updater.WithHTTPClient(srv.Client()))

	// Missing checksum (fail-closed).
	_, err := u.Apply(context.Background(), updater.ReleaseInfo{
		Version:     "v1.1.0",
		DownloadURL: srv.URL + "/bin",
	}, updater.ApplyOptions{TargetPath: target})
	if !errors.Is(err, updater.ErrMissingChecksum) {
		t.Errorf("missing checksum err = %v, want ErrMissingChecksum", err)
	}

	// Corrupted checksum.
	_, err = u.Apply(context.Background(), updater.ReleaseInfo{
		Version:      "v1.1.0",
		DownloadURL:  srv.URL + "/bin",
		SHA256:       "deadbeef",
		SignatureHex: goodSig,
	}, updater.ApplyOptions{TargetPath: target})
	if !errors.Is(err, updater.ErrChecksumMismatch) {
		t.Errorf("corrupted checksum err = %v, want ErrChecksumMismatch", err)
	}

	// Invalid Ed25519 signature.
	_, otherPriv := generateKeyPair(t)
	badSig := hex.EncodeToString(ed25519.Sign(otherPriv, goodBin))
	_, err = u.Apply(context.Background(), updater.ReleaseInfo{
		Version:      "v1.1.0",
		DownloadURL:  srv.URL + "/bin",
		SHA256:       goodSum,
		SignatureHex: badSig,
	}, updater.ApplyOptions{TargetPath: target})
	if !errors.Is(err, updater.ErrInvalidSignature) {
		t.Errorf("bad sig err = %v, want ErrInvalidSignature", err)
	}

	// Target must remain untouched.
	got, _ := os.ReadFile(target)
	if string(got) != string(original) {
		t.Fatalf("original binary was modified after failed verification")
	}
}

func TestApplyConcurrencyRace(t *testing.T) {
	t.Parallel()

	bin := []byte("concurrent-release-binary")
	sum := sha256Hex(bin)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(bin)
	}))
	defer srv.Close()

	u := updater.New(nil, updater.WithHTTPClient(srv.Client()))
	rel := updater.ReleaseInfo{
		Version:     "v1.2.3",
		DownloadURL: srv.URL + "/bin",
		SHA256:      sum,
	}

	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			target := filepath.Join(t.TempDir(), fmt.Sprintf("app-%d", idx))
			if _, err := u.Apply(context.Background(), rel, updater.ApplyOptions{TargetPath: target}); err != nil {
				t.Errorf("goroutine %d Apply failed: %v", idx, err)
			}
		}(i)
	}
	wg.Wait()
}
