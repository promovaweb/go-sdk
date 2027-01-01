package herdrcore

import (
	"fmt"
	"os"
	"strings"
	"time"
)

const (
	// envSocket is the standard herdr-core socket override variable.
	envSocket = "HC_SOCKET"
	// envSession is the standard herdr-core session selector variable.
	envSession = "HC_SESSION"
	// envXDGRuntimeDir is the XDG runtime directory used for Unix sockets.
	envXDGRuntimeDir = "XDG_RUNTIME_DIR"
	// envXDGStateHome is the XDG state directory used as socket fallback.
	envXDGStateHome = "XDG_STATE_HOME"
	// envTimeout configures the default per-call SDK timeout as a Go duration.
	envTimeout = "HERDRCORE_TIMEOUT"
	// envHCPath configures an explicit hc binary path when using hc connect.
	envHCPath = "HERDRCORE_HC_PATH"
)

// NewClientFromEnv constructs a [Client] configured from environment variables,
// then applies any explicit opts (which override environment values).
//
// Recognized variables:
//   - HC_SOCKET: overrides the Unix socket path directly.
//   - HC_SESSION: selects the herdr-core session name (default "default").
//   - HERDRCORE_TIMEOUT: default per-call timeout as a Go duration (e.g. "30s").
//   - HERDRCORE_HC_PATH: when set (and HC_SOCKET is unset), configures
//     [WithHCConnect] with that executable path.
//
// Socket path discovery also consults XDG_RUNTIME_DIR and XDG_STATE_HOME on
// Unix when HC_SOCKET is not set.
func NewClientFromEnv(opts ...Option) (*Client, error) {
	var envOpts []Option

	if session := strings.TrimSpace(os.Getenv(envSession)); session != "" {
		envOpts = append(envOpts, WithSession(session))
	}

	if socket := strings.TrimSpace(os.Getenv(envSocket)); socket != "" {
		envOpts = append(envOpts, WithSocketPath(socket))
	} else if hcPath := strings.TrimSpace(os.Getenv(envHCPath)); hcPath != "" {
		envOpts = append(envOpts, WithHCConnect(hcPath))
	}

	if rawTimeout := strings.TrimSpace(os.Getenv(envTimeout)); rawTimeout != "" {
		d, err := time.ParseDuration(rawTimeout)
		if err != nil {
			return nil, fmt.Errorf("%w: invalid %s: %w", ErrInvalidParams, envTimeout, err)
		}
		envOpts = append(envOpts, WithTimeout(d))
	}

	return NewClient(append(envOpts, opts...)...)
}
