package herdrcore_test

import (
	"errors"
	"testing"
	"time"

	herdrcore "github.com/promovaweb/go-sdk/connectors/herdr"
)

// TestOptionsValidation verifies invalid options are rejected at NewClient time.
func TestOptionsValidation(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		opt  herdrcore.Option
	}{
		{"nil_option", nil},
		{"empty_socket_path", herdrcore.WithSocketPath("   ")},
		{"empty_session", herdrcore.WithSession("")},
		{"traversal_session", herdrcore.WithSession("../other")},
		{"slash_session", herdrcore.WithSession("a/b")},
		{"empty_command", herdrcore.WithCommand("")},
		{"empty_ssh_target", herdrcore.WithSSH("")},
		{"dash_ssh_target", herdrcore.WithSSH("-oProxyCommand=evil")},
		{"space_ssh_target", herdrcore.WithSSH("user@host extra")},
		{"bad_ssh_port", herdrcore.WithSSH("box", herdrcore.WithSSHPort(70000))},
		{"percent_ssh_identity", herdrcore.WithSSH("box", herdrcore.WithSSHIdentityFile("/home/%u/id"))},
		{"space_ssh_known_hosts", herdrcore.WithSSH("box", herdrcore.WithSSHKnownHostsFile("/tmp/my hosts"))},
		{"bad_ssh_remote_hc", herdrcore.WithSSH("box", herdrcore.WithSSHRemoteHC("hc;id"))},
		{"bad_ssh_session", herdrcore.WithSSH("box", herdrcore.WithSSHSession("../x"))},
		{"bad_ssh_timeout", herdrcore.WithSSH("box", herdrcore.WithSSHConnectTimeout(100*time.Millisecond))},
		{"zero_timeout", herdrcore.WithTimeout(0)},
		{"zero_max_message", herdrcore.WithMaxMessageBytes(0)},
		{"nil_dial_func", herdrcore.WithDialFunc(nil)},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if _, err := herdrcore.NewClient(tc.opt); err == nil {
				t.Fatalf("NewClient(%s) error = nil, want error", tc.name)
			}
		})
	}
}

// TestValidSSHOptions verifies WithSSH accepts valid host, port, identity,
// known hosts, remote hc name, session, and connect timeout.
func TestValidSSHOptions(t *testing.T) {
	t.Parallel()

	c, err := herdrcore.NewClient(
		herdrcore.WithSSH("deploy@vps.staycloud.example",
			herdrcore.WithSSHBinary("ssh"),
			herdrcore.WithSSHPort(2222),
			herdrcore.WithSSHIdentityFile("/home/user/.ssh/id_ed25519"),
			herdrcore.WithSSHKnownHostsFile("/home/user/.ssh/known_hosts"),
			herdrcore.WithSSHRemoteHC("hc"),
			herdrcore.WithSSHSession("prod"),
			herdrcore.WithSSHConnectTimeout(5*time.Second),
		),
	)
	if err != nil {
		t.Fatalf("NewClient(WithSSH) error = %v", err)
	}
	if err := c.Close(); err != nil && !errors.Is(err, herdrcore.ErrClosed) {
		t.Fatalf("Close() error = %v", err)
	}
}
