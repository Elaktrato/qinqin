package config

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"qinqin/internal/api"
	"qinqin/internal/update"
)

const serverRoot = "../.." // server/

// goFiles calls fn for every non-test Go file under dir (testdata, hidden
// and _ directories skipped), with its path relative to server/.
func goFiles(t *testing.T, dir string, fn func(rel string, f *ast.File)) {
	t.Helper()
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if n := d.Name(); path != dir && (n == "testdata" || strings.HasPrefix(n, ".") || strings.HasPrefix(n, "_")) {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		f, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(serverRoot, path)
		fn(filepath.ToSlash(rel), f)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

var varName = regexp.MustCompile(`^QINQIN_[A-Z0-9_]+$`)

// namesInCode maps every QINQIN_* name the server's non-test Go code holds
// as a whole string literal to the places that hold it ("config" for
// internal/config, "cmd" for cmd/qinqin, else the file), and reads to the
// places that pass it straight to getenv, os.Getenv or os.LookupEnv.
func namesInCode(t *testing.T) (names, reads map[string][]string) {
	t.Helper()
	names, reads = map[string][]string{}, map[string][]string{}
	add := func(m map[string][]string, name, where string) {
		if !slices.Contains(m[name], where) {
			m[name] = append(m[name], where)
		}
	}
	goFiles(t, serverRoot, func(rel string, f *ast.File) {
		if rel == "internal/config/reference.go" {
			return // the reference itself
		}
		where := rel
		switch {
		case strings.HasPrefix(rel, "internal/config/"):
			where = "config"
		case strings.HasPrefix(rel, "cmd/qinqin/"):
			where = "cmd"
		}
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.BasicLit:
				if s := literalName(n); s != "" {
					add(names, s, where)
				}
			case *ast.CallExpr:
				if len(n.Args) > 0 && isEnvRead(n.Fun) {
					if lit, ok := n.Args[0].(*ast.BasicLit); ok {
						if s := literalName(lit); s != "" {
							add(reads, s, where)
						}
					}
				}
			}
			return true
		})
	})
	return names, reads
}

func literalName(lit *ast.BasicLit) string {
	if lit.Kind != token.STRING {
		return ""
	}
	s, err := strconv.Unquote(lit.Value)
	if err != nil || !varName.MatchString(s) {
		return ""
	}
	return s
}

// isEnvRead reports whether fun is getenv (the function config.Load and the
// commands take), os.Getenv or os.LookupEnv.
func isEnvRead(fun ast.Expr) bool {
	switch f := fun.(type) {
	case *ast.Ident:
		return f.Name == "getenv"
	case *ast.SelectorExpr:
		x, ok := f.X.(*ast.Ident)
		return ok && x.Name == "os" && (f.Sel.Name == "Getenv" || f.Sel.Name == "LookupEnv")
	}
	return false
}

func reference() map[string]Var {
	m := map[string]Var{}
	for _, v := range Reference {
		m[v.Name] = v
	}
	return m
}

func readRepo(t *testing.T, rel string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(serverRoot, "..", rel))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// wikiTables splits the configuration reference into its "## " sections.
func wikiTables(t *testing.T) map[string]string {
	t.Helper()
	page := readRepo(t, "docs/wiki/Admin-environment-variables.md")
	out := map[string]string{}
	for _, part := range strings.Split(page, "\n## ")[1:] {
		heading, body, _ := strings.Cut(part, "\n")
		heading, _, _ = strings.Cut(heading, " (") // "Stack variables (read by Docker Compose)"
		out[strings.TrimSpace(heading)] = body
	}
	return out
}

var wikiRow = regexp.MustCompile("(?m)^\\| `(QINQIN_[A-Z0-9_]+)` \\|.*$")

// Every QINQIN_* name the server's code holds is in the reference; every
// read is by the reader the reference names (config.Load for the server's
// variables, cmd/qinqin for the commands' own); and every variable of the
// reference is still named by its reader. Nothing is read without being
// documented, and nothing documented is silently dropped. (No package under
// internal/ but config reads the environment at all: TestNoEnvironmentReads.)
func TestEveryVariableReadIsInTheReference(t *testing.T) {
	ref := reference()
	if len(ref) != len(Reference) {
		t.Fatalf("the reference names a variable twice")
	}
	names, reads := namesInCode(t)
	for name, where := range names {
		if _, ok := ref[name]; !ok {
			t.Errorf("%s is named in %v but is not in config.Reference or the wiki's configuration reference", name, where)
		}
	}
	for name, where := range reads {
		v := ref[name]
		for _, w := range where {
			if w != v.Reader {
				t.Errorf("%s is read in %s; the reference says %q reads it", name, w, v.Reader)
			}
		}
	}
	for _, v := range Reference {
		switch v.Reader {
		case "compose":
			if len(names[v.Name]) > 0 {
				t.Errorf("%s is compose-only in the reference but the Go code names it (%v)", v.Name, names[v.Name])
			}
		default:
			if !slices.Contains(names[v.Name], v.Reader) {
				t.Errorf("%s: the reference says %s reads it, but it names it nowhere (named in %v): was it dropped?", v.Name, v.Reader, names[v.Name])
			}
		}
	}
	if len(reads) < 30 {
		t.Errorf("found only %d variables read; is the scan broken?", len(reads))
	}
}

// The reference and the wiki agree: each variable is documented in its
// table, the default the reference states is in its row, and every variable
// the wiki documents in a table is in the reference.
func TestReferenceMatchesTheWiki(t *testing.T) {
	tables := wikiTables(t)
	ref := reference()
	for _, v := range Reference {
		body, ok := tables[v.Table]
		if !ok {
			t.Fatalf("the wiki has no %q section", v.Table)
		}
		if !strings.Contains(body, "`"+v.Name+"`") {
			t.Errorf("%s is not documented in the wiki's %q", v.Name, v.Table)
			continue
		}
		if v.Default == "" {
			continue
		}
		row := ""
		for _, m := range wikiRow.FindAllStringSubmatch(body, -1) {
			if m[1] == v.Name {
				row = m[0]
			}
		}
		if row == "" {
			t.Errorf("%s has a default (%s) but no row of its own in the wiki's %q", v.Name, v.Default, v.Table)
		} else if !strings.Contains(row, v.Default) {
			t.Errorf("the wiki's row for %s does not state its default %q:\n%s", v.Name, v.Default, row)
		}
	}
	for table, body := range tables {
		for _, m := range wikiRow.FindAllStringSubmatch(body, -1) {
			if v, ok := ref[m[1]]; !ok {
				t.Errorf("the wiki documents %s (%q) but config.Reference does not list it", m[1], table)
			} else if v.Table != table {
				t.Errorf("the wiki documents %s in %q, the reference in %q", m[1], table, v.Table)
			}
		}
	}
}

// The stack variables' defaults are docker-compose.yml's.
func TestStackDefaultsAreTheComposeFiles(t *testing.T) {
	compose := readRepo(t, "docker-compose.yml")
	for _, v := range Reference {
		if v.Table == TableStack && !strings.Contains(compose, "${"+v.Name+":-"+v.Default+"}") {
			t.Errorf("docker-compose.yml does not use ${%s:-%s}", v.Name, v.Default)
		}
	}
}

// An empty environment loads the defaults the reference (and so the wiki)
// states. Every variable config.Load reads for the server has a check here.
func TestEmptyEnvironmentLoadsTheDocumentedDefaults(t *testing.T) {
	c, err := Load(envOf(nil), os.ReadFile)
	if err != nil {
		t.Fatal(err)
	}
	onOff := func(b bool) string {
		if b {
			return "on"
		}
		return ""
	}
	private, _ := api.ParseTrustedProxies("private")
	agent := c.Update.Provider
	agent.Provider = update.KindAgent
	effective := map[string]func() string{
		"QINQIN_SECRET":          func() string { return string(c.Secrets.State) },
		"QINQIN_SECRET_PREVIOUS": func() string { return onOff(c.Secrets.Previous != nil || c.Secrets.PreviousInvalid) },
		"QINQIN_TOKEN_DAYS":      func() string { return strconv.Itoa(c.Tokens.Policy.DefaultDays) },
		"QINQIN_TOKEN_MAX_DAYS":  func() string { return strconv.Itoa(c.Tokens.Policy.MaxDays) },
		"QINQIN_BOOTSTRAP_ADMIN": func() string {
			if c.Bootstrap.Admin == "" {
				return DefaultBootstrapAdmin // the bootstrap's name for an empty value
			}
			return c.Bootstrap.Admin
		},
		"QINQIN_BOOTSTRAP_PASSWORD":         func() string { return c.Bootstrap.Password },
		"QINQIN_COMMON_PASSWORDS_FILE":      func() string { return onOff(c.CommonPasswords != nil) },
		"QINQIN_PUBLIC_URL":                 func() string { return c.PublicURL },
		"QINQIN_VAPID_SUBJECT":              func() string { return c.VAPIDSubject },
		"QINQIN_UPDATE_TOKEN":               func() string { return c.Update.Token },
		"QINQIN_UPDATE_PROVIDER":            func() string { return update.NewProviderConfig(c.Update.Provider, nil, "/data").Kind },
		"QINQIN_UPDATE_URL":                 func() string { return c.Update.Provider.URL },
		"QINQIN_UPDATE_URL_FILE":            func() string { return c.Update.Provider.URLFile },
		"QINQIN_UPDATE_PROVIDER_TOKEN":      func() string { return c.Update.Provider.Token },
		"QINQIN_UPDATE_PROVIDER_TOKEN_FILE": func() string { return c.Update.Provider.TokenFile },
		"QINQIN_UPDATE_ALLOW_PRIVATE":       func() string { return onOff(update.NewProviderConfig(c.Update.Provider, nil, "/data").AllowPrivate) },
		"QINQIN_UPDATE_AGENT_DIR":           func() string { return update.NewProviderConfig(agent, nil, "/data").AgentDir() },
		"QINQIN_TRUSTED_PROXIES": func() string {
			if slices.Equal(c.TrustedProxies, private) {
				return "private"
			}
			return ""
		},
		"QINQIN_EXTENSION_ORIGINS":    func() string { return strings.Join(c.ExtensionOrigins, ",") },
		"QINQIN_APP_ORIGINS":          func() string { return strings.Join(c.AppOrigins, ",") },
		"QINQIN_SMTP_ALLOW_PRIVATE":   func() string { return onOff(c.SMTPAllowPrivate) },
		"QINQIN_OIDC_ALLOW_PRIVATE":   func() string { return onOff(c.OIDCAllowPrivate) },
		"QINQIN_IMPORT_ALLOW_PRIVATE": func() string { return onOff(c.ImportAllowPrivate) },
		"QINQIN_BACKUP_LOCAL_DIR":     func() string { return c.Backup.LocalDir },
		"QINQIN_BACKUP_ALLOW_PRIVATE": func() string { return onOff(c.Backup.AllowPrivate) },
		"QINQIN_AI_PROVIDERS":         func() string { return onOff(c.AI.Providers != nil) },
		"QINQIN_AI_ALLOW_PRIVATE":     func() string { return onOff(c.AI.AllowPrivate) },
		"QINQIN_AI_PROVIDER":          func() string { return c.AI.Provider },
		"QINQIN_TESSERACT":            func() string { return c.Tesseract.Path },
		"QINQIN_MAINTENANCE":          func() string { return onOff(c.Maintenance != nil) },
		"QINQIN_MAINTENANCE_MESSAGE":  func() string { return onOff(c.Maintenance != nil) },
		"QINQIN_METRICS_ADDR":         func() string { return c.Metrics.Addr },
		"QINQIN_METRICS_TOKEN":        func() string { return c.Metrics.Token },
		"QINQIN_METRICS_TOKEN_FILE":   func() string { return c.Metrics.Token },
		"QINQIN_AUTO_SEED":            func() string { return onOff(c.AutoSeed) },
		"QINQIN_SEED_LANGUAGES":       func() string { return strings.Join(c.SeedChoice.Languages, ",") },
		"QINQIN_SEED_MEANINGS":        func() string { return strings.Join(c.SeedChoice.Meanings, ",") },
		"QINQIN_SPEECH_ENGINE":        func() string { return c.Speech.Engine },
		"QINQIN_SPEECH_THREADS":       func() string { return strconv.Itoa(c.Speech.Threads) },
		"QINQIN_SPEECH_IDLE":          func() string { return shortDuration(c.Speech.Idle) },
		"QINQIN_SPEECH_CACHE_MB":      func() string { return strconv.Itoa(c.Speech.CacheMB) },
		"QINQIN_PACK_FETCH":           func() string { return onOff(c.Speech.PackFetch) },
	}
	// QINQIN_SECRET unset is the state "missing", which the wiki words as
	// "empty means ... unavailable".
	want := func(v Var) string {
		if v.Name == "QINQIN_SECRET" {
			return "missing"
		}
		return v.Default
	}
	for _, v := range Reference {
		if v.Table != TableServer {
			continue
		}
		get, ok := effective[v.Name]
		if !ok {
			t.Errorf("%s: no check of its default in this test", v.Name)
			continue
		}
		if got := get(); got != want(v) {
			t.Errorf("%s unset: %q, want the documented default %q", v.Name, got, want(v))
		}
	}
	// Load also hands the doctor nothing set and TESSDATA_PREFIX through.
	if c.Doctor != (LoadDoctor(envOf(nil))) || c.Tesseract.DataPrefix != "" || c.Speech.ORTDylib != "" || c.Speech.Warnings != nil {
		t.Errorf("doctor %v, tessdata %q, speech %+v", c.Doctor, c.Tesseract.DataPrefix, c.Speech)
	}
}

// Each variable reaches the field that holds it (the mapping update's and
// the API's tests assume), and the booleans keep each reader's rule.
func TestLoadMapsEachVariable(t *testing.T) {
	env := map[string]string{
		"QINQIN_UPDATE_PROVIDER": "watchtower", "QINQIN_UPDATE_URL": "u", "QINQIN_UPDATE_URL_FILE": "uf",
		"QINQIN_UPDATE_PROVIDER_TOKEN": "t", "QINQIN_UPDATE_PROVIDER_TOKEN_FILE": "tf", "QINQIN_UPDATE_AGENT_DIR": "/a",
		"QINQIN_UPDATE_ALLOW_PRIVATE": "yes", "QINQIN_UPDATE_TOKEN": "gh", "QINQIN_IMAGE": "img:v1",
		"QINQIN_BOOTSTRAP_ADMIN": "boss", "QINQIN_BOOTSTRAP_PASSWORD": "pw", "QINQIN_VAPID_SUBJECT": "mailto:a@b",
		"QINQIN_TESSERACT": "/bin/t", "TESSDATA_PREFIX": "/td", "QINQIN_BACKUP_LOCAL_DIR": "/b",
		"QINQIN_AI_PROVIDER": "fake", "QINQIN_AI_PROVIDERS": "openai, nope",
		"QINQIN_SMTP_ALLOW_PRIVATE": "TRUE", "QINQIN_OIDC_ALLOW_PRIVATE": " 1 ", "QINQIN_IMPORT_ALLOW_PRIVATE": "yes",
		"QINQIN_BACKUP_ALLOW_PRIVATE": "on", "QINQIN_AI_ALLOW_PRIVATE": "true", "QINQIN_AUTO_SEED": " Off ",
		"QINQIN_SECRET": "s", "QINQIN_SECRET_PREVIOUS": "p", "QINQIN_PUBLIC_URL": "https://q.example.org",
	}
	c, err := Load(envOf(env), os.ReadFile)
	if err != nil {
		t.Fatal(err)
	}
	wantUpdate := update.ProviderSettings{Provider: "watchtower", URL: "u", URLFile: "uf", Token: "t", TokenFile: "tf", AgentDir: "/a", AllowPrivate: "yes"}
	if c.Update.Provider != wantUpdate || c.Update.Token != "gh" || c.Update.Image != "img:v1" {
		t.Errorf("update: %#v %q %q", c.Update.Provider, c.Update.Token, c.Update.Image)
	}
	if !update.NewProviderConfig(c.Update.Provider, nil, "/data").AllowPrivate {
		t.Error("QINQIN_UPDATE_ALLOW_PRIVATE=yes is update's on")
	}
	if c.Bootstrap != (Bootstrap{Admin: "boss", Password: "pw"}) || c.VAPIDSubject != "mailto:a@b" || c.Backup.LocalDir != "/b" {
		t.Errorf("bootstrap %v, vapid %q, local dir %q", c.Bootstrap, c.VAPIDSubject, c.Backup.LocalDir)
	}
	if c.Tesseract != (Tesseract{Path: "/bin/t", DataPrefix: "/td"}) {
		t.Errorf("tesseract %+v", c.Tesseract)
	}
	if c.AI.Provider != "fake" || len(c.AI.Providers) != 1 || !c.AI.Providers["openai"] || len(c.AI.Warnings) != 1 || !c.AI.AllowPrivate {
		t.Errorf("AI %+v", c.AI)
	}
	// serve's switches are 1 or true; yes and on are not (update's are).
	if !c.SMTPAllowPrivate || !c.OIDCAllowPrivate || c.ImportAllowPrivate || c.Backup.AllowPrivate {
		t.Errorf("switches: smtp %v oidc %v import %v backup %v", c.SMTPAllowPrivate, c.OIDCAllowPrivate, c.ImportAllowPrivate, c.Backup.AllowPrivate)
	}
	if c.AutoSeed {
		t.Error("QINQIN_AUTO_SEED=Off left the auto-seed on")
	}
	if c.Doctor.Secret != "s" || c.Doctor.SecretPrevious != "p" || c.Doctor.PublicURL != "https://q.example.org" || c.Doctor.SMTPAllowPrivate != "TRUE" {
		t.Error("the doctor settings are not the variables as set")
	}
}
