package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const testMetricsToken = "metrics-token-0123456789abcdefghijklmnop"

func envOf(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

func TestLoadMetrics(t *testing.T) {
	dir := t.TempDir()
	tokenFile := filepath.Join(dir, "token")
	os.WriteFile(tokenFile, []byte(testMetricsToken+"\n"), 0o600)
	short := filepath.Join(dir, "short")
	os.WriteFile(short, []byte("short\n"), 0o600)
	empty := filepath.Join(dir, "empty")
	os.WriteFile(empty, nil, 0o600)

	for _, tc := range []struct {
		name      string
		env       map[string]string
		wantOn    bool
		wantToken string
		wantErr   string
	}{
		{name: "off by default", env: map[string]string{}},
		{name: "a token alone does not switch it on", env: map[string]string{"QINQIN_METRICS_TOKEN": testMetricsToken}},
		{name: "loopback without token", env: map[string]string{"QINQIN_METRICS_ADDR": "127.0.0.1:9090"}, wantOn: true},
		{name: "ipv6 loopback", env: map[string]string{"QINQIN_METRICS_ADDR": "[::1]:9090"}, wantOn: true},
		{name: "localhost", env: map[string]string{"QINQIN_METRICS_ADDR": "localhost:9090"}, wantOn: true},
		{name: "loopback with token", env: map[string]string{"QINQIN_METRICS_ADDR": "127.0.0.1:9090", "QINQIN_METRICS_TOKEN": testMetricsToken}, wantOn: true, wantToken: testMetricsToken},
		{name: "all interfaces need a token", env: map[string]string{"QINQIN_METRICS_ADDR": ":9090"}, wantErr: "QINQIN_METRICS_TOKEN"},
		{name: "0.0.0.0 needs a token", env: map[string]string{"QINQIN_METRICS_ADDR": "0.0.0.0:9090"}, wantErr: "QINQIN_METRICS_TOKEN"},
		{name: "a LAN address needs a token", env: map[string]string{"QINQIN_METRICS_ADDR": "192.168.1.5:9090"}, wantErr: "QINQIN_METRICS_TOKEN"},
		{name: "a host name needs a token", env: map[string]string{"QINQIN_METRICS_ADDR": "qinqin:9090"}, wantErr: "QINQIN_METRICS_TOKEN"},
		{name: "all interfaces with token", env: map[string]string{"QINQIN_METRICS_ADDR": ":9090", "QINQIN_METRICS_TOKEN": testMetricsToken}, wantOn: true, wantToken: testMetricsToken},
		{name: "token file", env: map[string]string{"QINQIN_METRICS_ADDR": ":9090", "QINQIN_METRICS_TOKEN_FILE": tokenFile}, wantOn: true, wantToken: testMetricsToken},
		{name: "both token and file", env: map[string]string{"QINQIN_METRICS_ADDR": ":9090", "QINQIN_METRICS_TOKEN": testMetricsToken, "QINQIN_METRICS_TOKEN_FILE": tokenFile}, wantErr: "not both"},
		{name: "missing token file", env: map[string]string{"QINQIN_METRICS_ADDR": ":9090", "QINQIN_METRICS_TOKEN_FILE": filepath.Join(dir, "nope")}, wantErr: "QINQIN_METRICS_TOKEN_FILE"},
		{name: "empty token file", env: map[string]string{"QINQIN_METRICS_ADDR": ":9090", "QINQIN_METRICS_TOKEN_FILE": empty}, wantErr: "at least 32"},
		{name: "short token", env: map[string]string{"QINQIN_METRICS_ADDR": "127.0.0.1:9090", "QINQIN_METRICS_TOKEN": "short"}, wantErr: "at least 32"},
		{name: "short token file", env: map[string]string{"QINQIN_METRICS_ADDR": "127.0.0.1:9090", "QINQIN_METRICS_TOKEN_FILE": short}, wantErr: "at least 32"},
		{name: "token with a space", env: map[string]string{"QINQIN_METRICS_ADDR": "127.0.0.1:9090", "QINQIN_METRICS_TOKEN": testMetricsToken + " x"}, wantErr: "printable"},
		{name: "no port", env: map[string]string{"QINQIN_METRICS_ADDR": "127.0.0.1"}, wantErr: "QINQIN_METRICS_ADDR"},
		{name: "bad port", env: map[string]string{"QINQIN_METRICS_ADDR": "127.0.0.1:http"}, wantErr: "QINQIN_METRICS_ADDR"},
		{name: "a URL", env: map[string]string{"QINQIN_METRICS_ADDR": "http://127.0.0.1:9090"}, wantErr: "QINQIN_METRICS_ADDR"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, err := Load(envOf(tc.env), os.ReadFile)
			cfg := c.Metrics
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("err = %v, want one containing %q", err, tc.wantErr)
				}
				if strings.Contains(err.Error(), testMetricsToken) {
					t.Errorf("the error shows the token: %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if cfg.On() != tc.wantOn || cfg.Token != tc.wantToken {
				t.Errorf("cfg = on %v token %q, want on %v token %q", cfg.On(), cfg.Token, tc.wantOn, tc.wantToken)
			}
		})
	}
}

// QINQIN_COMMON_PASSWORDS_FILE: unset is no list, a missing file an error,
// a readable one loads (moved from auth's CommonPasswordsFromEnv test).
func TestCommonPasswords(t *testing.T) {
	if c, err := CommonPasswords(envOf(nil)); c != nil || err != nil {
		t.Errorf("unset = %v, %v", c, err)
	}
	if _, err := CommonPasswords(envOf(map[string]string{"QINQIN_COMMON_PASSWORDS_FILE": "/nonexistent/list.txt"})); err == nil || !strings.HasPrefix(err.Error(), "QINQIN_COMMON_PASSWORDS_FILE: ") {
		t.Errorf("a missing file: %v", err)
	}
	path := filepath.Join(t.TempDir(), "list.txt")
	os.WriteFile(path, []byte("password1234\n"), 0o600)
	if c, err := CommonPasswords(envOf(map[string]string{"QINQIN_COMMON_PASSWORDS_FILE": " " + path + " "})); err != nil || c.Len() != 1 {
		t.Errorf("file = %v, %v", c.Len(), err)
	}
	if _, err := Load(envOf(map[string]string{"QINQIN_COMMON_PASSWORDS_FILE": "/nonexistent/list.txt"}), os.ReadFile); err == nil {
		t.Error("Load accepted an unreadable list")
	}
}

// The start-up checks fail with the messages serve has always printed, in
// the order it has always checked them.
func TestLoadStartupChecks(t *testing.T) {
	for _, c := range []struct {
		env  map[string]string
		want string
	}{
		{map[string]string{"QINQIN_TRUSTED_PROXIES": "nonsense", "QINQIN_EXTENSION_ORIGINS": "nonsense"}, "QINQIN_TRUSTED_PROXIES: "},
		{map[string]string{"QINQIN_EXTENSION_ORIGINS": "nonsense", "QINQIN_APP_ORIGINS": "nonsense"}, "QINQIN_EXTENSION_ORIGINS: "},
		{map[string]string{"QINQIN_APP_ORIGINS": "nonsense", "QINQIN_PUBLIC_URL": "nonsense"}, "QINQIN_APP_ORIGINS: "},
		{map[string]string{"QINQIN_PUBLIC_URL": "https://x.example/path", "QINQIN_MAINTENANCE": "maybe"}, "QINQIN_PUBLIC_URL: use an address such as https://qinqin.example.org (no path, query or login)"},
		{map[string]string{"QINQIN_MAINTENANCE": "maybe", "QINQIN_METRICS_ADDR": ":1"}, "QINQIN_MAINTENANCE: want on or off"},
		{map[string]string{"QINQIN_MAINTENANCE": "on", "QINQIN_MAINTENANCE_MESSAGE": strings.Repeat("a", 501)}, "QINQIN_MAINTENANCE_MESSAGE: "},
		{map[string]string{"QINQIN_METRICS_ADDR": ":9090"}, "QINQIN_METRICS_ADDR \":9090\" is reachable from the network"},
	} {
		_, err := Load(envOf(c.env), os.ReadFile)
		if err == nil || !strings.HasPrefix(err.Error(), c.want) {
			t.Errorf("%v: err = %v, want %q...", c.env, err, c.want)
		}
	}
	c, err := Load(envOf(map[string]string{"QINQIN_PUBLIC_URL": "https://Qinqin.Example.org/", "QINQIN_MAINTENANCE": "on", "QINQIN_MAINTENANCE_MESSAGE": "back soon"}), os.ReadFile)
	if err != nil || c.PublicURL != "https://qinqin.example.org" || c.Maintenance == nil || c.Maintenance.Message != "back soon" {
		t.Errorf("Load = %+v, %v", c, err)
	}
}
