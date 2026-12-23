package config

import "testing"

func TestHostDirs(t *testing.T) {
	env := func(m map[string]string) func(string) string { return func(k string) string { return m[k] } }
	b, a := HostDirs(env(map[string]string{"QINQIN_BACKUP_LOCAL_DIR": " /b ", "QINQIN_UPDATE_PROVIDER": " Agent "}), "/data")
	if b != "/b" || a != "/data/updates" {
		t.Fatalf("got %q %q: the agent's directory defaults to <data>/updates", b, a)
	}
	_, a = HostDirs(env(map[string]string{"QINQIN_UPDATE_PROVIDER": "agent", "QINQIN_UPDATE_AGENT_DIR": "/srv/u"}), "/data")
	if a != "/srv/u" {
		t.Fatalf("got %q", a)
	}
	_, a = HostDirs(env(map[string]string{"QINQIN_UPDATE_PROVIDER": "watchtower", "QINQIN_UPDATE_AGENT_DIR": "/srv/u"}), "/data")
	if a != "" {
		t.Fatalf("another provider has no agent directory, got %q", a)
	}
}
