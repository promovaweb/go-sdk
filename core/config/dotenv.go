package config

import (
	"bufio"
	"fmt"
	"io"
	"strings"
)

// ParseDotEnv parses a .env formatted stream into a key-value map.
//
// Supported syntax:
//   - Blank lines and lines starting with '#' are ignored.
//   - Optional leading "export " prefix.
//   - Leading and trailing whitespace around keys and unquoted values is trimmed.
//   - Single-quoted values ('...') are taken literally (no escape expansion).
//   - Double-quoted values ("...") expand \n, \r, \t, \" and \\.
//   - Inline comments (# ...) are stripped for unquoted values and after closing quotes.
func ParseDotEnv(r io.Reader) (map[string]string, error) {
	if r == nil {
		return map[string]string{}, nil
	}

	result := make(map[string]string)
	scanner := bufio.NewScanner(r)
	lineNum := 0

	for scanner.Scan() {
		lineNum++
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		if strings.HasPrefix(line, "export ") || strings.HasPrefix(line, "export\t") {
			line = strings.TrimSpace(line[len("export"):])
		}

		idx := strings.IndexByte(line, '=')
		if idx < 0 {
			return nil, fmt.Errorf("%w: line %d: missing '='", ErrInvalidDotEnv, lineNum)
		}

		key := strings.TrimSpace(line[:idx])
		if key == "" {
			return nil, fmt.Errorf("%w: line %d: empty key", ErrInvalidDotEnv, lineNum)
		}

		rawVal := strings.TrimSpace(line[idx+1:])
		val, err := parseDotEnvValue(rawVal, lineNum)
		if err != nil {
			return nil, err
		}
		result[key] = val
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("config: reading dotenv: %w", err)
	}

	return result, nil
}

func parseDotEnvValue(raw string, lineNum int) (string, error) {
	if raw == "" {
		return "", nil
	}

	quote := raw[0]
	if quote == '\'' || quote == '"' {
		var sb strings.Builder
		escaped := false
		closed := false
		endIdx := 0

		for i := 1; i < len(raw); i++ {
			ch := raw[i]
			if quote == '"' && escaped {
				switch ch {
				case 'n':
					sb.WriteByte('\n')
				case 'r':
					sb.WriteByte('\r')
				case 't':
					sb.WriteByte('\t')
				case '"':
					sb.WriteByte('"')
				case '\\':
					sb.WriteByte('\\')
				default:
					sb.WriteByte('\\')
					sb.WriteByte(ch)
				}
				escaped = false
				continue
			}

			if quote == '"' && ch == '\\' {
				escaped = true
				continue
			}

			if ch == quote {
				closed = true
				endIdx = i + 1
				break
			}

			sb.WriteByte(ch)
		}

		if !closed {
			return "", fmt.Errorf("%w: line %d: unterminated quote", ErrInvalidDotEnv, lineNum)
		}

		rest := strings.TrimSpace(raw[endIdx:])
		if rest != "" && !strings.HasPrefix(rest, "#") {
			return "", fmt.Errorf("%w: line %d: unexpected trailing characters %q", ErrInvalidDotEnv, lineNum, rest)
		}

		return sb.String(), nil
	}

	// Unquoted value: strip inline comment when '#' is preceded by whitespace.
	for i := 0; i < len(raw); i++ {
		if raw[i] == '#' && (i == 0 || raw[i-1] == ' ' || raw[i-1] == '\t') {
			return strings.TrimSpace(raw[:i]), nil
		}
	}

	return strings.TrimSpace(raw), nil
}
