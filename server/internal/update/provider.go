package update

import (
	"fmt"
	"net/netip"
	"net/url"
	"path/filepath"
	"regexp"
	"strings"

	"qinqin/internal/netguard"
)

// Provider kinds (docs/contracts/updates/apply.json). Manual is the default:
// qinqin then only shows the steps. The others are switched on by the
// administrator through the environment (or files), never through the UI.
const (
	KindManual     = "manual"
	KindPortainer  = "portainer"
	KindWatchtower = "watchtower"
	KindAgent      = "agent"
)

// Reasons a configured provider cannot be used. They name the problem, never
// the value.
const (
	ProblemUnknownProvider = "unknown_provider"
	ProblemMissingURL      = "missing_url"
	ProblemBadURL          = "bad_url"
	ProblemInsecureURL     = "insecure_url"
	ProblemBlockedURL      = "blocked_url"
	ProblemMissingToken    = "missing_token"
	ProblemAmbiguous       = "ambiguous_secret"
	ProblemBadDir          = "bad_dir"
)

// maxSecretFile caps a *_FILE secret.
const maxSecretFile = 4 << 10

// ProviderConfig is the deployment provider the administrator configured. The
// URL and the token are secrets: they are unexported, and every string form
// of the config leaves them out.
type ProviderConfig struct {
	Kind         string
	Problem      string // non-empty: set but unusable (a Problem* code)
	AllowPrivate bool

	url      *url.URL
	token    string
	agentDir string
}

// ProviderStatus is what an administrator may see of the provider: its kind,
// whether it can be used and why not. Never the URL or the token.
type ProviderStatus struct {
	Kind         string `json:"kind"`
	Configured   bool   `json:"configured"`
	Problem      string `json:"problem,omitempty"`
	AllowPrivate bool   `json:"allowPrivate"`
}

// Configured reports whether a provider other than manual is set and usable.
func (c ProviderConfig) Configured() bool { return c.Kind != KindManual && c.Problem == "" }

// Status is the administrator's view.
func (c ProviderConfig) Status() ProviderStatus {
	return ProviderStatus{Kind: c.Kind, Configured: c.Configured(), Problem: c.Problem, AllowPrivate: c.AllowPrivate}
}

// AgentDir is the host agent's directory (agent only).
func (c ProviderConfig) AgentDir() string { return c.agentDir }

// String, GoString and Format keep the secrets out of every log line and
// %v/%+v/%#v.
func (c ProviderConfig) String() string { return c.LogLine() }

// GoString wraps the log line, so %#v shows no secret either.
func (c ProviderConfig) GoString() string { return "update.ProviderConfig{" + c.LogLine() + "}" }

// Format prints the log line for every verb, so no fmt verb shows a secret.
func (c ProviderConfig) Format(f fmt.State, verb rune) {
	if verb == 'v' && f.Flag('#') {
		fmt.Fprint(f, c.GoString())
		return
	}
	fmt.Fprint(f, c.String())
}

// LogLine is the start-up log line: the kind and the problem only.
func (c ProviderConfig) LogLine() string {
	s := "update provider: " + c.Kind
	if c.Problem != "" {
		s += " (not usable: " + c.Problem + ")"
	}
	return s
}

// ProviderSettings are the update provider's variables as set (config.Load
// reads them): QINQIN_UPDATE_PROVIDER (manual, portainer, watchtower,
// agent), QINQIN_UPDATE_URL or QINQIN_UPDATE_URL_FILE,
// QINQIN_UPDATE_PROVIDER_TOKEN or QINQIN_UPDATE_PROVIDER_TOKEN_FILE,
// QINQIN_UPDATE_AGENT_DIR and QINQIN_UPDATE_ALLOW_PRIVATE. NewProviderConfig
// resolves them; a problem is shown on Server admin → Updates, never a start
// failure.
type ProviderSettings struct {
	Provider     string
	URL, URLFile string
	Token        string // QINQIN_UPDATE_PROVIDER_TOKEN
	TokenFile    string // QINQIN_UPDATE_PROVIDER_TOKEN_FILE
	AgentDir     string
	AllowPrivate string // 1, true, yes or on (any case)
}

// String, GoString and Format keep the secrets out of every log line and
// %v/%+v/%#v: the provider kind only.
func (s ProviderSettings) String() string { return "update.ProviderSettings{" + s.Provider + "}" }

// GoString is String, so %#v shows the provider kind only.
func (s ProviderSettings) GoString() string { return s.String() }

// Format prints String for every verb.
func (s ProviderSettings) Format(f fmt.State, _ rune) { fmt.Fprint(f, s.String()) }

// NewProviderConfig resolves the provider settings. readFile reads a *_FILE
// (os.ReadFile); the agent's directory defaults to <dataDir>/updates.
func NewProviderConfig(s ProviderSettings, readFile func(string) ([]byte, error), dataDir string) ProviderConfig {
	c := ProviderConfig{Kind: KindManual, AllowPrivate: truthy(s.AllowPrivate)}
	switch k := strings.ToLower(strings.TrimSpace(s.Provider)); k {
	case "", KindManual:
		return c
	case KindPortainer, KindWatchtower, KindAgent:
		c.Kind = k
	default:
		c.Problem = ProblemUnknownProvider
		return c
	}
	if c.Kind == KindAgent {
		dir := strings.TrimSpace(s.AgentDir)
		if dir == "" {
			dir = filepath.Join(dataDir, "updates")
		}
		if !filepath.IsAbs(dir) {
			c.Problem = ProblemBadDir
			return c
		}
		c.agentDir = filepath.Clean(dir)
		return c
	}
	raw, problem := secretFrom(readFile, s.URL, s.URLFile)
	switch {
	case problem == ProblemAmbiguous:
		c.Problem = problem
		return c
	case raw == "":
		c.Problem = ProblemMissingURL
		return c
	}
	u, problem := checkProviderURL(raw, c.AllowPrivate)
	if problem != "" {
		c.Problem = problem
		return c
	}
	c.url = u
	if c.Kind == KindWatchtower {
		tok, problem := secretFrom(readFile, s.Token, s.TokenFile)
		switch {
		case problem == ProblemAmbiguous:
			c.Problem = problem
			return c
		case tok == "":
			c.Problem = ProblemMissingToken
			return c
		}
		c.token = tok
	}
	return c
}

func truthy(s string) bool {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "1", "true", "yes", "on":
		return true
	}
	return false
}

// secretFrom reads a value or the file named by its _FILE twin (not both).
// An unreadable or oversized file reads as empty.
func secretFrom(readFile func(string) ([]byte, error), value, file string) (string, string) {
	v := strings.TrimSpace(value)
	file = strings.TrimSpace(file)
	if v != "" && file != "" {
		return "", ProblemAmbiguous
	}
	if file == "" {
		return v, ""
	}
	b, err := readFile(file)
	if err != nil || len(b) > maxSecretFile {
		return "", ""
	}
	return strings.TrimSpace(string(b)), ""
}

// checkProviderURL accepts https always and http only with allowPrivate (the
// dialer then also refuses any public address for it). No user info, no
// fragment; the host passes netguard's policy.
func checkProviderURL(raw string, allowPrivate bool) (*url.URL, string) {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || u.User != nil || u.Fragment != "" || u.Opaque != "" {
		return nil, ProblemBadURL
	}
	switch u.Scheme {
	case "https":
	case "http":
		if !allowPrivate {
			return nil, ProblemInsecureURL
		}
		if a, err := netip.ParseAddr(strings.Trim(u.Hostname(), "[]")); err == nil && !netguard.PrivateClass(a.Unmap()) {
			return nil, ProblemInsecureURL
		}
	default:
		return nil, ProblemBadURL
	}
	if err := netguard.CheckHost(u.Hostname(), netguard.GuardPolicy{AllowPrivate: allowPrivate}); err != nil {
		return nil, ProblemBlockedURL
	}
	return u, ""
}

// Image pinning (docs/contracts/updates/apply.json).
const (
	PinUnknown = "unknown" // QINQIN_IMAGE not passed in, or unreadable
	PinMoving  = "moving"  // latest or no tag: a redeploy pulls the newest
	PinRelease = "release" // a v* tag
	PinOther   = "other"   // a sha-* tag, a digest or another fixed tag
)

// Image is the image reference the container runs (QINQIN_IMAGE, passed in
// by compose).
type Image struct {
	Ref     string `json:"ref"`
	Repo    string `json:"repo"`
	Tag     string `json:"tag"`
	Pinning string `json:"pinning"`
}

var (
	imageRepoRE = regexp.MustCompile(`^[a-z0-9]+([._-][a-z0-9]+)*(:[0-9]+)?(/[a-z0-9]+([._-]+[a-z0-9]+)*)*$`)
	imageTagRE  = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_.-]{0,127}$`)
	digestRE    = regexp.MustCompile(`^sha256:[a-f0-9]{64}$`)
	releaseTag  = regexp.MustCompile(`^v[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.]+)?$`)
)

// ParseImage reads an image reference; anything that is not a plain
// repository[:tag] or repository@sha256:digest is unknown.
func ParseImage(s string) Image {
	s = strings.TrimSpace(s)
	unknown := Image{Pinning: PinUnknown}
	if s == "" {
		return unknown
	}
	if repo, dig, ok := strings.Cut(s, "@"); ok {
		if !imageRepoRE.MatchString(repo) || !digestRE.MatchString(dig) {
			return unknown
		}
		return Image{Ref: s, Repo: repo, Pinning: PinOther}
	}
	repo, tag := s, ""
	if i := strings.LastIndexByte(s, ':'); i > strings.LastIndexByte(s, '/') {
		repo, tag = s[:i], s[i+1:]
		if !imageTagRE.MatchString(tag) {
			return unknown
		}
	}
	if !imageRepoRE.MatchString(repo) {
		return unknown
	}
	im := Image{Ref: s, Repo: repo, Tag: tag}
	switch {
	case tag == "" || tag == "latest":
		im.Pinning = PinMoving
	case releaseTag.MatchString(tag):
		im.Pinning = PinRelease
	default:
		im.Pinning = PinOther
	}
	return im
}

// TargetTag is the tag the host agent should run for version: the moving tag
// stays moving; any pinned or unknown tag becomes v<version>.
func (im Image) TargetTag(version string) string {
	if im.Pinning == PinMoving {
		return "latest"
	}
	return "v" + version
}

// Provider failure kinds (docs/contracts/updates/apply.json): never the Go
// error text, which can carry the URL.
const (
	FailUnreachable  = "unreachable"
	FailBlocked      = "blocked"
	FailTimeout      = "timeout"
	FailUnauthorized = "unauthorized"
	FailRejected     = "rejected"
	FailNotWritable  = "not_writable"
)

// ProviderError is a provider call that failed, by kind.
type ProviderError struct{ Kind string }

// Error names the failure kind only.
func (e *ProviderError) Error() string { return "update provider: " + e.Kind }

func fail(kind string) error { return &ProviderError{Kind: kind} }
