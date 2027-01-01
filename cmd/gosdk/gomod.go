package main

import (
	"bufio"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// goModInfo holds metadata parsed from a single go.mod file.
type goModInfo struct {
	Path        string   `json:"path"`
	Module      string   `json:"module"`
	GoVersion   string   `json:"go_version"`
	Category    string   `json:"category"`
	StdlibOnly  bool     `json:"stdlib_only"`
	HasReplace  bool     `json:"-"`
	Replaces    []string `json:"-"`
	RequireCnt  int      `json:"-"`
	FileAbsPath string   `json:"-"`
}

var skipDirs = map[string]bool{
	".git":         true,
	"node_modules": true,
	"vendor":       true,
}

// discoverGoMods walks rootDir and parses every go.mod file found.
func discoverGoMods(rootDir string) ([]goModInfo, error) {
	absRoot, err := filepath.Abs(rootDir)
	if err != nil {
		return nil, fmt.Errorf("resolve root %q: %w", rootDir, err)
	}
	info, err := os.Stat(absRoot)
	if err != nil {
		return nil, fmt.Errorf("stat root %q: %w", rootDir, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("root %q is not a directory", rootDir)
	}

	var mods []goModInfo
	err = filepath.WalkDir(absRoot, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			name := d.Name()
			if path != absRoot && (skipDirs[name] || strings.HasPrefix(name, ".")) {
				return filepath.SkipDir
			}
			return nil
		}
		if d.Name() != "go.mod" {
			return nil
		}
		modDir := filepath.Dir(path)
		relDir, err := filepath.Rel(absRoot, modDir)
		if err != nil {
			return err
		}
		relDir = filepath.ToSlash(relDir)
		parsed, err := parseGoModFile(path, relDir)
		if err != nil {
			return err
		}
		mods = append(mods, parsed)
		return nil
	})
	if err != nil {
		return nil, err
	}

	sort.Slice(mods, func(i, j int) bool {
		ci, cj := categoryRank(mods[i].Category), categoryRank(mods[j].Category)
		if ci != cj {
			return ci < cj
		}
		return mods[i].Path < mods[j].Path
	})
	return mods, nil
}

func parseGoModFile(filePath, relDir string) (goModInfo, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return goModInfo{}, fmt.Errorf("open %s: %w", filePath, err)
	}
	defer f.Close()

	info := goModInfo{
		Path:        relDir,
		Category:    classifyModule(relDir),
		FileAbsPath: filePath,
	}

	inRequire := false
	inReplace := false

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := stripGoModComment(scanner.Text())
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		if inRequire {
			if line == ")" {
				inRequire = false
				continue
			}
			info.RequireCnt++
			continue
		}

		if inReplace {
			if line == ")" {
				inReplace = false
				continue
			}
			info.HasReplace = true
			info.Replaces = append(info.Replaces, line)
			continue
		}

		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}

		switch fields[0] {
		case "module":
			if len(fields) >= 2 {
				info.Module = strings.Trim(fields[1], `"`)
			}
		case "go":
			if len(fields) >= 2 {
				info.GoVersion = fields[1]
			}
		case "require":
			if len(fields) >= 2 && fields[1] == "(" {
				inRequire = true
			} else if len(fields) >= 2 {
				info.RequireCnt++
			}
		case "replace":
			info.HasReplace = true
			if len(fields) >= 2 && fields[1] == "(" {
				inReplace = true
			} else {
				info.Replaces = append(info.Replaces, strings.TrimSpace(strings.TrimPrefix(line, "replace")))
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return goModInfo{}, fmt.Errorf("read %s: %w", filePath, err)
	}

	info.StdlibOnly = info.RequireCnt == 0
	return info, nil
}

func stripGoModComment(line string) string {
	if idx := strings.Index(line, "//"); idx >= 0 {
		return line[:idx]
	}
	return line
}

func classifyModule(relDir string) string {
	switch {
	case relDir == "cmd" || strings.HasPrefix(relDir, "cmd/"):
		return "cmd"
	case strings.HasPrefix(relDir, "connectors/") && strings.HasSuffix(relDir, "/mcp"):
		return "connector-mcp"
	case strings.HasPrefix(relDir, "connectors/"):
		return "connector"
	case relDir == "modules" || strings.HasPrefix(relDir, "modules/"):
		return "module"
	default:
		return "foundation"
	}
}

func categoryRank(cat string) int {
	switch cat {
	case "foundation":
		return 0
	case "module":
		return 1
	case "connector":
		return 2
	case "connector-mcp":
		return 3
	case "cmd":
		return 4
	default:
		return 5
	}
}
