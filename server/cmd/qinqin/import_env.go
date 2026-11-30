package main

import "qinqin/internal/netguard"

// importPolicyFromEnv is the network guard of the reader's text import
// when it fetches a web page (#69): QINQIN_IMPORT_ALLOW_PRIVATE lets it
// reach loopback and private networks (an intranet wiki). Link-local and
// cloud-metadata addresses are never reachable. It logs a state word only.
func importPolicyFromEnv(getenv func(string) string, logf func(string, ...any)) netguard.GuardPolicy {
	p := netguard.GuardPolicy{AllowPrivate: truthy(getenv("QINQIN_IMPORT_ALLOW_PRIVATE"))}
	if p.AllowPrivate {
		logf("library: text import may fetch pages from private addresses")
	}
	return p
}
