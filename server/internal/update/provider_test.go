package update

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fakeSecret is a stand-in value; tests assert it never appears in any view,
// string form or error.
const fakeSecret = "s3cr3t-webhook-id-0000"

// settingsOf maps an environment, by variable name, to the settings
// config.Load reads from it (the config package tests that mapping).
func settingsOf(m map[string]string) ProviderSettings {
	return ProviderSettings{
		Provider: m["QINQIN_UPDATE_PROVIDER"], URL: m["QINQIN_UPDATE_URL"], URLFile: m["QINQIN_UPDATE_URL_FILE"],
		Token: m["QINQIN_UPDATE_PROVIDER_TOKEN"], TokenFile: m["QINQIN_UPDATE_PROVIDER_TOKEN_FILE"],
		AgentDir: m["QINQIN_UPDATE_AGENT_DIR"], AllowPrivate: m["QINQIN_UPDATE_ALLOW_PRIVATE"],
	}
}

func noFile(string) ([]byte, error) { return nil, os.ErrNotExist }

func TestNewProviderConfigDefaultsToManual(t *testing.T) {
	c := NewProviderConfig(settingsOf(nil), noFile, "/data")
	if c.Kind != KindManual || c.Problem != "" || c.Configured() {
		t.Fatalf("default = %+v, want manual, no problem, not configured", c.Status())
	}
}

func TestNewProviderConfigKinds(t *testing.T) {
	cases := []struct {
		name    string
		env     map[string]string
		kind    string
		problem string
	}{
		{"manual", map[string]string{"QINQIN_UPDATE_PROVIDER": "manual"}, KindManual, ""},
		{"unknown", map[string]string{"QINQIN_UPDATE_PROVIDER": "docker-socket"}, KindManual, ProblemUnknownProvider},
		{"portainer ok", map[string]string{"QINQIN_UPDATE_PROVIDER": "Portainer", "QINQIN_UPDATE_URL": "https://portainer.example.org/api/stacks/webhooks/" + fakeSecret}, KindPortainer, ""},
		{"portainer missing url", map[string]string{"QINQIN_UPDATE_PROVIDER": "portainer"}, KindPortainer, ProblemMissingURL},
		{"portainer userinfo", map[string]string{"QINQIN_UPDATE_PROVIDER": "portainer", "QINQIN_UPDATE_URL": "https://u:" + fakeSecret + "@portainer.example.org/x"}, KindPortainer, ProblemBadURL},
		{"portainer ftp", map[string]string{"QINQIN_UPDATE_PROVIDER": "portainer", "QINQIN_UPDATE_URL": "ftp://portainer.example.org/x"}, KindPortainer, ProblemBadURL},
		{"portainer http public", map[string]string{"QINQIN_UPDATE_PROVIDER": "portainer", "QINQIN_UPDATE_URL": "http://portainer.example.org/x"}, KindPortainer, ProblemInsecureURL},
		{"portainer http private ok", map[string]string{"QINQIN_UPDATE_PROVIDER": "portainer", "QINQIN_UPDATE_URL": "http://192.168.1.5:9000/x", "QINQIN_UPDATE_ALLOW_PRIVATE": "1"}, KindPortainer, ""},
		{"portainer http public ip with private", map[string]string{"QINQIN_UPDATE_PROVIDER": "portainer", "QINQIN_UPDATE_URL": "http://8.8.8.8/x", "QINQIN_UPDATE_ALLOW_PRIVATE": "1"}, KindPortainer, ProblemInsecureURL},
		{"portainer private ip without opt-in", map[string]string{"QINQIN_UPDATE_PROVIDER": "portainer", "QINQIN_UPDATE_URL": "https://192.168.1.5:9443/x"}, KindPortainer, ProblemBlockedURL},
		{"portainer metadata always blocked", map[string]string{"QINQIN_UPDATE_PROVIDER": "portainer", "QINQIN_UPDATE_URL": "https://169.254.169.254/x", "QINQIN_UPDATE_ALLOW_PRIVATE": "1"}, KindPortainer, ProblemBlockedURL},
		{"watchtower ok", map[string]string{"QINQIN_UPDATE_PROVIDER": "watchtower", "QINQIN_UPDATE_URL": "http://watchtower:8080", "QINQIN_UPDATE_ALLOW_PRIVATE": "true", "QINQIN_UPDATE_PROVIDER_TOKEN": fakeSecret}, KindWatchtower, ""},
		{"watchtower no token", map[string]string{"QINQIN_UPDATE_PROVIDER": "watchtower", "QINQIN_UPDATE_URL": "https://wt.example.org"}, KindWatchtower, ProblemMissingToken},
		{"agent default dir", map[string]string{"QINQIN_UPDATE_PROVIDER": "agent"}, KindAgent, ""},
		{"agent relative dir", map[string]string{"QINQIN_UPDATE_PROVIDER": "agent", "QINQIN_UPDATE_AGENT_DIR": "updates"}, KindAgent, ProblemBadDir},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := NewProviderConfig(settingsOf(c.env), noFile, "/data")
			if got.Kind != c.kind || got.Problem != c.problem {
				t.Fatalf("got kind %q problem %q, want %q %q", got.Kind, got.Problem, c.kind, c.problem)
			}
			if got.Configured() != (c.problem == "" && c.kind != KindManual) {
				t.Errorf("Configured() = %v", got.Configured())
			}
			forms := []string{fmt.Sprintf("%v", got.Status())}
			// Every verb, also those a Stringer does not cover (%d prints a struct's fields).
			for _, verb := range []string{"%v", "%+v", "%#v", "%s", "%d", "%x"} {
				forms = append(forms, fmt.Sprintf(verb, got))
			}
			for _, s := range forms {
				if strings.Contains(s, fakeSecret) {
					t.Errorf("a string form holds the secret: %s", s)
				}
			}
		})
	}
}

func TestNewProviderConfigAgentDir(t *testing.T) {
	c := NewProviderConfig(settingsOf(map[string]string{"QINQIN_UPDATE_PROVIDER": "agent"}), noFile, "/srv/q")
	if c.AgentDir() != "/srv/q/updates" {
		t.Errorf("default agent dir %q", c.AgentDir())
	}
	c = NewProviderConfig(settingsOf(map[string]string{"QINQIN_UPDATE_PROVIDER": "agent", "QINQIN_UPDATE_AGENT_DIR": "/run/qq/../updates/"}), noFile, "/srv/q")
	if c.AgentDir() != "/run/updates" {
		t.Errorf("cleaned agent dir %q", c.AgentDir())
	}
}

func TestNewProviderConfigReadsFiles(t *testing.T) {
	dir := t.TempDir()
	urlFile := filepath.Join(dir, "url")
	tokFile := filepath.Join(dir, "tok")
	os.WriteFile(urlFile, []byte("https://wt.example.org\n"), 0o600)
	os.WriteFile(tokFile, []byte(fakeSecret+"\n"), 0o600)
	env := map[string]string{"QINQIN_UPDATE_PROVIDER": "watchtower", "QINQIN_UPDATE_URL_FILE": urlFile, "QINQIN_UPDATE_PROVIDER_TOKEN_FILE": tokFile}
	c := NewProviderConfig(settingsOf(env), os.ReadFile, "/data")
	if c.Problem != "" || c.token != fakeSecret || c.url.Host != "wt.example.org" {
		t.Fatalf("from files: problem %q host %q", c.Problem, c.url.Host)
	}
	// Both forms at once is ambiguous.
	env["QINQIN_UPDATE_PROVIDER_TOKEN"] = "other"
	if c := NewProviderConfig(settingsOf(env), os.ReadFile, "/data"); c.Problem != ProblemAmbiguous {
		t.Errorf("both set: problem %q", c.Problem)
	}
	delete(env, "QINQIN_UPDATE_PROVIDER_TOKEN")
	// An unreadable or oversized file is a problem, and the error never names the content.
	env["QINQIN_UPDATE_PROVIDER_TOKEN_FILE"] = filepath.Join(dir, "missing")
	if c := NewProviderConfig(settingsOf(env), os.ReadFile, "/data"); c.Problem != ProblemMissingToken {
		t.Errorf("missing file: problem %q", c.Problem)
	}
	big := filepath.Join(dir, "big")
	os.WriteFile(big, []byte(strings.Repeat("x", 5000)), 0o600)
	env["QINQIN_UPDATE_PROVIDER_TOKEN_FILE"] = big
	if c := NewProviderConfig(settingsOf(env), os.ReadFile, "/data"); c.Problem != ProblemMissingToken {
		t.Errorf("oversized file: problem %q", c.Problem)
	}
}

func TestProviderStatusHoldsNoSecret(t *testing.T) {
	c := NewProviderConfig(settingsOf(map[string]string{"QINQIN_UPDATE_PROVIDER": "watchtower", "QINQIN_UPDATE_URL": "https://wt.example.org/" + fakeSecret, "QINQIN_UPDATE_PROVIDER_TOKEN": fakeSecret}), noFile, "/data")
	st := c.Status()
	if st.Kind != KindWatchtower || !st.Configured || st.Problem != "" {
		t.Fatalf("status %+v", st)
	}
	if err := c.LogLine(); strings.Contains(err, fakeSecret) {
		t.Errorf("log line holds the secret: %s", err)
	}
}

func TestParseImage(t *testing.T) {
	cases := []struct {
		in                 string
		repo, tag, pinning string
	}{
		{"", "", "", PinUnknown},
		{"ghcr.io/elaktrato/qinqin:latest", "ghcr.io/elaktrato/qinqin", "latest", PinMoving},
		{"ghcr.io/elaktrato/qinqin", "ghcr.io/elaktrato/qinqin", "", PinMoving},
		{"ghcr.io/elaktrato/qinqin:v0.9.0", "ghcr.io/elaktrato/qinqin", "v0.9.0", PinRelease},
		{"ghcr.io/elaktrato/qinqin:sha-abc1234", "ghcr.io/elaktrato/qinqin", "sha-abc1234", PinOther},
		{"registry.local:5000/qinqin:v1.0.0-rc1", "registry.local:5000/qinqin", "v1.0.0-rc1", PinRelease},
		{"registry.local:5000/qinqin", "registry.local:5000/qinqin", "", PinMoving},
		{"ghcr.io/elaktrato/qinqin@sha256:" + strings.Repeat("a", 64), "ghcr.io/elaktrato/qinqin", "", PinOther},
		{"bad image name!", "", "", PinUnknown},
		{"ghcr.io/x:$(reboot)", "", "", PinUnknown},
	}
	for _, c := range cases {
		im := ParseImage(c.in)
		if im.Repo != c.repo || im.Tag != c.tag || im.Pinning != c.pinning {
			t.Errorf("ParseImage(%q) = %+v, want %q %q %q", c.in, im, c.repo, c.tag, c.pinning)
		}
	}
}

func TestImageTargetTag(t *testing.T) {
	if got := ParseImage("ghcr.io/elaktrato/qinqin:v0.9.0").TargetTag("0.10.0"); got != "v0.10.0" {
		t.Errorf("pinned release: %q", got)
	}
	if got := ParseImage("ghcr.io/elaktrato/qinqin:latest").TargetTag("0.10.0"); got != "latest" {
		t.Errorf("moving: %q", got)
	}
	if got := ParseImage("ghcr.io/elaktrato/qinqin").TargetTag("0.10.0"); got != "latest" {
		t.Errorf("no tag: %q", got)
	}
	if got := ParseImage("ghcr.io/elaktrato/qinqin:sha-abc").TargetTag("0.10.0"); got != "v0.10.0" {
		t.Errorf("sha pin: %q", got)
	}
	if got := ParseImage("").TargetTag("0.10.0"); got != "v0.10.0" {
		t.Errorf("unknown: %q", got)
	}
}

func TestProviderErrorKinds(t *testing.T) {
	e := &ProviderError{Kind: FailUnauthorized}
	if !errors.As(error(e), new(*ProviderError)) || e.Error() != "update provider: unauthorized" {
		t.Errorf("error %q", e.Error())
	}
}
