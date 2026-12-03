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

// oidcPolicyFromEnv is the network guard of the sign-in provider client
// (#337): QINQIN_OIDC_ALLOW_PRIVATE lets discovery, keys and the token
// exchange reach loopback and private networks (a self-hosted Authentik,
// Authelia or Keycloak on the LAN). Link-local and metadata addresses are
// never reachable. It logs a state word only.
func oidcPolicyFromEnv(getenv func(string) string, logf func(string, ...any)) netguard.GuardPolicy {
	p := netguard.GuardPolicy{AllowPrivate: truthy(getenv("QINQIN_OIDC_ALLOW_PRIVATE"))}
	if p.AllowPrivate {
		logf("auth: sign-in providers may be reached at private addresses")
	}
	return p
}
