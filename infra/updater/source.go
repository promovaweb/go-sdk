package updater

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"runtime"
	"strings"
	"time"
)

const (
	// ChannelStable selects only non-prerelease releases.
	ChannelStable = "stable"
	// ChannelPrerelease selects both prerelease and stable releases.
	ChannelPrerelease = "prerelease"

	defaultGitHubBaseURL = "https://api.github.com"
)

var (
	// ErrNoReleaseFound is returned when a source has no eligible release for the requested channel.
	ErrNoReleaseFound = errors.New("updater: no matching release found")
	// ErrNoMatchingAsset is returned when a release has no asset matching GOOS/GOARCH.
	ErrNoMatchingAsset = errors.New("updater: no matching asset for platform")
)

// ReleaseInfo describes a single downloadable binary release and its integrity metadata.
type ReleaseInfo struct {
	Version      string    `json:"version"`
	Channel      string    `json:"channel"`
	AssetName    string    `json:"asset_name"`
	DownloadURL  string    `json:"download_url"`
	SHA256       string    `json:"sha256"`
	SignatureHex string    `json:"signature_hex,omitempty"`
	ReleaseNotes string    `json:"release_notes,omitempty"`
	PublishedAt  time.Time `json:"published_at,omitempty"`
}

// ReleaseSource fetches the latest eligible ReleaseInfo for a given channel.
type ReleaseSource interface {
	Latest(ctx context.Context, channel string) (ReleaseInfo, error)
}

// GitHubReleaseSource queries the GitHub Releases API for a repository and
// selects an asset matching the target GOOS/GOARCH.
type GitHubReleaseSource struct {
	Owner        string
	Repo         string
	BaseURL      string
	Token        string
	Channel      string
	GOOS         string
	GOARCH       string
	HTTPClient   *http.Client
	AssetMatcher func(name, goos, goarch string) bool
}

type githubRelease struct {
	TagName     string        `json:"tag_name"`
	Body        string        `json:"body"`
	Draft       bool          `json:"draft"`
	Prerelease  bool          `json:"prerelease"`
	PublishedAt time.Time     `json:"published_at"`
	Assets      []githubAsset `json:"assets"`
}

type githubAsset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
}

// Latest fetches the highest-semver eligible release from GitHub Releases.
func (s *GitHubReleaseSource) Latest(ctx context.Context, channel string) (ReleaseInfo, error) {
	if s.Owner == "" || s.Repo == "" {
		return ReleaseInfo{}, errors.New("updater: github owner and repo are required")
	}
	ch := normalizeChannel(channel, s.Channel)
	goos := s.GOOS
	if goos == "" {
		goos = runtime.GOOS
	}
	goarch := s.GOARCH
	if goarch == "" {
		goarch = runtime.GOARCH
	}
	baseURL := strings.TrimRight(s.BaseURL, "/")
	if baseURL == "" {
		baseURL = defaultGitHubBaseURL
	}
	client := s.HTTPClient
	if client == nil {
		client = http.DefaultClient
	}

	url := fmt.Sprintf("%s/repos/%s/%s/releases", baseURL, s.Owner, s.Repo)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return ReleaseInfo{}, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	if s.Token != "" {
		req.Header.Set("Authorization", "Bearer "+s.Token)
	}

	resp, err := client.Do(req)
	if err != nil {
		return ReleaseInfo{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return ReleaseInfo{}, fmt.Errorf("updater: github api returned status %d", resp.StatusCode)
	}

	var releases []githubRelease
	if err := json.NewDecoder(resp.Body).Decode(&releases); err != nil {
		return ReleaseInfo{}, fmt.Errorf("updater: decode github releases: %w", err)
	}

	var (
		best    *githubRelease
		bestVer Semver
	)
	for i := range releases {
		r := &releases[i]
		if r.Draft {
			continue
		}
		if ch == ChannelStable && r.Prerelease {
			continue
		}
		ver, err := ParseSemver(r.TagName)
		if err != nil {
			continue
		}
		if best == nil || ver.Compare(bestVer) > 0 {
			best = r
			bestVer = ver
		}
	}

	if best == nil {
		return ReleaseInfo{}, fmt.Errorf("%w: channel %q", ErrNoReleaseFound, ch)
	}

	matcher := s.AssetMatcher
	if matcher == nil {
		matcher = defaultAssetMatcher
	}

	var (
		chosenAsset   *githubAsset
		checksumAsset *githubAsset
	)
	for i := range best.Assets {
		a := &best.Assets[i]
		lower := strings.ToLower(a.Name)
		if lower == "checksums.txt" || lower == "sha256sums" || lower == "sha256sums.txt" {
			checksumAsset = a
			continue
		}
		if chosenAsset == nil && matcher(a.Name, goos, goarch) {
			chosenAsset = a
		}
	}

	if chosenAsset == nil {
		return ReleaseInfo{}, fmt.Errorf("%w: %s/%s in %s", ErrNoMatchingAsset, goos, goarch, best.TagName)
	}

	var sha string
	if checksumAsset != nil {
		sha, err = fetchChecksum(ctx, client, checksumAsset.BrowserDownloadURL, chosenAsset.Name)
		if err != nil {
			return ReleaseInfo{}, err
		}
	}

	releaseChannel := ChannelStable
	if best.Prerelease {
		releaseChannel = ChannelPrerelease
	}

	return ReleaseInfo{
		Version:      best.TagName,
		Channel:      releaseChannel,
		AssetName:    chosenAsset.Name,
		DownloadURL:  chosenAsset.BrowserDownloadURL,
		SHA256:       sha,
		ReleaseNotes: best.Body,
		PublishedAt:  best.PublishedAt,
	}, nil
}

func defaultAssetMatcher(name, goos, goarch string) bool {
	lower := strings.ToLower(name)
	if strings.HasSuffix(lower, ".txt") || strings.HasSuffix(lower, ".sig") || strings.HasSuffix(lower, ".json") {
		return false
	}
	return strings.Contains(lower, strings.ToLower(goos)) && strings.Contains(lower, strings.ToLower(goarch))
}

func fetchChecksum(ctx context.Context, client *http.Client, url, assetName string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("updater: checksums download returned status %d", resp.StatusCode)
	}

	return parseChecksums(resp.Body, assetName)
}

func parseChecksums(r io.Reader, assetName string) (string, error) {
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		hash := strings.ToLower(fields[0])
		name := strings.TrimPrefix(fields[1], "*")
		if name == assetName {
			return hash, nil
		}
	}
	if err := scanner.Err(); err != nil {
		return "", err
	}
	return "", nil
}

// Manifest describes a self-hosted JSON update manifest.
type Manifest struct {
	Version      string                      `json:"version"`
	Channel      string                      `json:"channel,omitempty"`
	ReleaseNotes string                      `json:"release_notes,omitempty"`
	PublishedAt  time.Time                   `json:"published_at,omitempty"`
	Platforms    map[string]ManifestPlatform `json:"platforms"`
}

// ManifestPlatform describes the binary artifact for one GOOS/GOARCH target.
type ManifestPlatform struct {
	AssetName    string `json:"asset_name,omitempty"`
	URL          string `json:"url"`
	SHA256       string `json:"sha256"`
	SignatureHex string `json:"signature_hex,omitempty"`
}

// ManifestSource fetches release metadata from a JSON manifest hosted on a CDN or object store.
type ManifestSource struct {
	URL        string
	GOOS       string
	GOARCH     string
	HTTPClient *http.Client
	Headers    map[string]string
}

// Latest downloads and parses the JSON manifest and returns the artifact for GOOS/GOARCH.
func (s *ManifestSource) Latest(ctx context.Context, channel string) (ReleaseInfo, error) {
	if s.URL == "" {
		return ReleaseInfo{}, errors.New("updater: manifest url is required")
	}
	goos := s.GOOS
	if goos == "" {
		goos = runtime.GOOS
	}
	goarch := s.GOARCH
	if goarch == "" {
		goarch = runtime.GOARCH
	}
	client := s.HTTPClient
	if client == nil {
		client = http.DefaultClient
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.URL, nil)
	if err != nil {
		return ReleaseInfo{}, err
	}
	for k, v := range s.Headers {
		req.Header.Set(k, v)
	}

	resp, err := client.Do(req)
	if err != nil {
		return ReleaseInfo{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return ReleaseInfo{}, fmt.Errorf("updater: manifest returned status %d", resp.StatusCode)
	}

	var m Manifest
	if err := json.NewDecoder(resp.Body).Decode(&m); err != nil {
		return ReleaseInfo{}, fmt.Errorf("updater: decode manifest: %w", err)
	}

	ch := normalizeChannel(channel, m.Channel)
	platform, ok := lookupPlatform(m.Platforms, goos, goarch)
	if !ok {
		return ReleaseInfo{}, fmt.Errorf("%w: %s/%s in manifest %s", ErrNoMatchingAsset, goos, goarch, m.Version)
	}

	return ReleaseInfo{
		Version:      m.Version,
		Channel:      ch,
		AssetName:    platform.AssetName,
		DownloadURL:  platform.URL,
		SHA256:       strings.ToLower(strings.TrimSpace(platform.SHA256)),
		SignatureHex: strings.ToLower(strings.TrimSpace(platform.SignatureHex)),
		ReleaseNotes: m.ReleaseNotes,
		PublishedAt:  m.PublishedAt,
	}, nil
}

func lookupPlatform(platforms map[string]ManifestPlatform, goos, goarch string) (ManifestPlatform, bool) {
	keys := []string{
		goos + "/" + goarch,
		goos + "_" + goarch,
		goos + "-" + goarch,
	}
	for _, k := range keys {
		if p, ok := platforms[k]; ok {
			return p, true
		}
	}
	return ManifestPlatform{}, false
}

func normalizeChannel(requested, fallback string) string {
	ch := strings.ToLower(strings.TrimSpace(requested))
	if ch == "" {
		ch = strings.ToLower(strings.TrimSpace(fallback))
	}
	if ch == "" {
		return ChannelStable
	}
	return ch
}
