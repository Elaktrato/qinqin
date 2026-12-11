package main

import "testing"

func TestImportPolicy(t *testing.T) {
	for v, want := range map[string]bool{"": false, "0": false, "yes": false, "1": true, "true": true, " TRUE ": true} {
		logged := false
		p := importPolicy(envConfig(t, map[string]string{"QINQIN_IMPORT_ALLOW_PRIVATE": v}).ImportAllowPrivate, func(string, ...any) { logged = true })
		if p.AllowPrivate != want || logged != want {
			t.Errorf("%q: allow %v, logged %v", v, p.AllowPrivate, logged)
		}
	}
}
