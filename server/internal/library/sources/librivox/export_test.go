package librivox

import (
	"net/url"

	"qinqin/internal/library/sources"
)

// NewAt is New with the archive.org items under base and no host check (a test server).
func NewAt(c *sources.HTTPClient, base string) *Source {
	return &Source{c: c, base: base, inFlight: map[string]*fetch{}}
}

// HostAllowed is hostAllowed of a raw address.
func HostAllowed(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && hostAllowed(u)
}
