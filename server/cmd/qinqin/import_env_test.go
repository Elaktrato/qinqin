package main

import "testing"

func TestImportPolicyFromEnv(t *testing.T) {
	for v, want := range map[string]bool{"": false, "0": false, "yes": false, "1": true, "true": true, " TRUE ": true} {
		logged := false
		p := importPolicyFromEnv(func(k string) string {
			if k == "QINQIN_IMPORT_ALLOW_PRIVATE" {
				return v
			}
			return ""
		}, func(string, ...any) { logged = true })
		if p.AllowPrivate != want || logged != want {
			t.Errorf("%q: allow %v, logged %v", v, p.AllowPrivate, logged)
		}
	}
}
