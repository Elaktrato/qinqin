package ai

import (
	"context"
	"database/sql"
	"encoding/base32"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"

	"qinqin/internal/auth"
	"qinqin/internal/randx"
)

const customIDPrefix = "custom-"

// ErrInvalidEndpoint wraps every refusal of a custom endpoint's fields
// (a blocked URL is ErrEndpointBlocked instead).
var ErrInvalidEndpoint = errors.New("ai: invalid custom endpoint")

func invalid(format string, a ...any) error {
	return fmt.Errorf("%w: %s", ErrInvalidEndpoint, fmt.Sprintf(format, a...))
}

// CustomInput creates an admin-registered OpenAI-compatible endpoint.
type CustomInput struct {
	Name, BaseURL, DefaultModel string
	Vision, KeyRequired         bool
	// HearingModel is the endpoint's transcription model (#430; "" none):
	// an OpenAI-compatible POST /audio/transcriptions such as a Whisper
	// server.
	HearingModel    string
	Structured      Structured // empty means json_object
	MaxOutputTokens *int
}

// CustomPatch changes the mutable fields; the URL, name and key-required
// flag are fixed at creation so an endpoint cannot be swapped under keys.
type CustomPatch struct {
	DefaultModel    *string
	Vision          *bool
	HearingModel    *string // "" removes it
	Structured      *Structured
	MaxOutputTokens *int
	// ClearMaxOutputTokens removes the cap (a JSON null in the PATCH body).
	ClearMaxOutputTokens bool
}

// CustomStore keeps the custom endpoints. Policy decides which URLs Create
// accepts (QINQIN_AI_ALLOW_PRIVATE).
type CustomStore struct {
	DB     *sql.DB
	Now    func() time.Time
	Policy GuardPolicy
}

const maxCustomTokens = 1_000_000

var idEncoding = base32.StdEncoding.WithPadding(base32.NoPadding)

func newCustomID() string {
	return customIDPrefix + strings.ToLower(idEncoding.EncodeToString(randx.Bytes(7)))[:10]
}

// confusables maps letters that look like Latin ones (Cyrillic, Greek, small
// capitals, a few others) to the Latin letter, after lower-casing.
var confusables = map[rune]rune{
	'а': 'a', 'е': 'e', 'о': 'o', 'р': 'p', 'с': 'c', 'у': 'y', 'х': 'x', 'і': 'i', 'ј': 'j', 'ѕ': 's',
	'ԁ': 'd', 'һ': 'h', 'к': 'k', 'м': 'm', 'н': 'h', 'т': 't', 'в': 'b', 'ѵ': 'v', 'ԛ': 'q', 'ԝ': 'w',
	'α': 'a', 'ο': 'o', 'ν': 'v', 'ι': 'i', 'κ': 'k', 'ρ': 'p', 'τ': 't', 'υ': 'u', 'χ': 'x', 'ε': 'e',
	'β': 'b', 'γ': 'y', 'η': 'n', 'μ': 'u', 'ϲ': 'c', 'ϳ': 'j',
	'ɡ': 'g', 'ɑ': 'a', 'ɩ': 'i', 'ᴏ': 'o', 'ᴀ': 'a', 'ɪ': 'i', 'ʀ': 'r', 'ᴅ': 'd', 'ᴇ': 'e', 'ᴍ': 'm', 'ᴛ': 't', 'ᴜ': 'u',
	'ı': 'i', 'ℓ': 'l', 'ǀ': 'l', 'ꓲ': 'l',
}

// foldName normalises a name for comparison: NFKC (fullwidth and compatibility
// forms), lower case, look-alike letters to Latin, and everything that is not
// a letter or digit dropped. tokens keeps the word boundaries.
func foldName(name string) (squashed string, tokens []string) {
	var cur, all strings.Builder
	flush := func() {
		if cur.Len() > 0 {
			tokens = append(tokens, cur.String())
			cur.Reset()
		}
	}
	for _, r := range norm.NFKC.String(name) {
		r = unicode.ToLower(r)
		if m, ok := confusables[r]; ok {
			r = m
		}
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			cur.WriteRune(r)
			all.WriteRune(r)
		} else {
			flush()
		}
	}
	flush()
	return all.String(), tokens
}

// brands may not appear in a custom endpoint's name: it could pose as the
// provider to collect keys. Short ones only count as a whole word.
var brands = []string{"openai", "anthropic", "gemini", "google", "deepseek", "mistral", "xai", "groq", "openrouter", "ollama", "chatgpt", "claude"}

func containsBrand(squashed string, tokens []string) bool {
	for _, b := range brands {
		if len(b) <= 3 {
			if squashed == b {
				return true
			}
			for _, t := range tokens {
				if t == b {
					return true
				}
			}
			continue
		}
		if strings.Contains(squashed, b) {
			return true
		}
	}
	return false
}

// checkName validates a name and returns it with its comparison key.
func checkName(name string) (string, string, error) {
	name = strings.TrimSpace(name)
	if n := utf8.RuneCountInString(name); n < 1 || n > 40 {
		return "", "", invalid("name must be 1 to 40 characters")
	}
	for _, r := range name {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != ' ' && r != '-' && r != '_' && r != '.' {
			return "", "", invalid("name may contain letters, digits, spaces, - _ and . only")
		}
	}
	key, tokens := foldName(name)
	if key == "" {
		return "", "", invalid("name must contain a letter or digit")
	}
	if containsBrand(key, tokens) {
		return "", "", invalid("name must not contain the name of a built-in provider or a well-known AI brand")
	}
	for _, b := range Builtins() {
		bid, _ := foldName(b.ID)
		bname, _ := foldName(b.Name)
		if key == bid || key == bname {
			return "", "", invalid("name is too close to the built-in provider %s", b.Name)
		}
	}
	return name, key, nil
}

func checkTokens(n *int) error {
	if n != nil && (*n < 1 || *n > maxCustomTokens) {
		return invalid("max output tokens must be between 1 and %d", maxCustomTokens)
	}
	return nil
}

func (c *CustomStore) now() time.Time {
	if c.Now != nil {
		return c.Now().UTC()
	}
	return time.Now().UTC()
}

const customColumns = `id, name, base_url, default_model, vision, structured, max_output_tokens, key_required, hearing_model`

func scanCustom(s rowScanner) (ProviderSpec, error) {
	var sp ProviderSpec
	var vision, keyReq int
	var max sql.NullInt64
	var structured, hearing string
	if err := s.Scan(&sp.ID, &sp.Name, &sp.BaseURL, &sp.DefaultModel, &vision, &structured, &max, &keyReq, &hearing); err != nil {
		return sp, err
	}
	sp.Kind, sp.Vision, sp.KeyRequired = KindOpenAI, vision != 0, keyReq != 0
	sp.Custom = true
	sp.Structured = Structured(structured)
	sp.Models = []ModelSpec{{ID: sp.DefaultModel, Label: sp.DefaultModel}}
	sp.TokenField = "max_tokens"
	sp.ValidateBy = "models"
	if max.Valid {
		sp.MaxOutputTokens = int(max.Int64)
	}
	if hearing != "" {
		sp.Hearing = customHearing(hearing)
	}
	return sp, nil
}

// Create registers an endpoint. A new id is drawn each time and never reused.
// It is audited ai_endpoint_created for adminID in the same transaction
// (#583), with the id only: never the name or the URL.
func (c *CustomStore) Create(ctx context.Context, adminID int64, in CustomInput) (ProviderSpec, error) {
	name, nameKey, err := checkName(in.Name)
	if err != nil {
		return ProviderSpec{}, err
	}
	u, err := CheckEndpointURL(in.BaseURL, c.Policy)
	if err != nil {
		return ProviderSpec{}, err
	}
	if !ValidModelID(in.DefaultModel) {
		return ProviderSpec{}, invalid("default model is not a valid model id")
	}
	if in.Structured == "" {
		in.Structured = StructuredObject
	}
	if !in.Structured.valid() {
		return ProviderSpec{}, invalid("structured mode must be json_schema, json_object or prompt")
	}
	if err := checkTokens(in.MaxOutputTokens); err != nil {
		return ProviderSpec{}, err
	}
	if in.HearingModel != "" && !ValidModelID(in.HearingModel) {
		return ProviderSpec{}, invalid("transcription model is not a valid model id")
	}
	var max any
	if in.MaxOutputTokens != nil {
		max = *in.MaxOutputTokens
	}
	for attempt := 0; attempt < 5; attempt++ {
		id := newCustomID()
		err := c.insertAudited(ctx, adminID, id, func(tx *sql.Tx) error {
			_, err := tx.ExecContext(ctx, `INSERT INTO ai_custom_providers (id, name, name_key, base_url, default_model, vision, structured, max_output_tokens, key_required, hearing_model, created_by, created_at)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
				id, name, nameKey, u.String(), in.DefaultModel, b2i(in.Vision), string(in.Structured), max, b2i(in.KeyRequired), in.HearingModel, adminID, stamp(c.now()))
			return err
		})
		if err != nil && strings.Contains(err.Error(), "UNIQUE") {
			if strings.Contains(err.Error(), "name_key") {
				return ProviderSpec{}, invalid("an endpoint with this name exists")
			}
			continue // an id collision: draw again
		}
		if err != nil {
			return ProviderSpec{}, err
		}
		return c.Get(ctx, id)
	}
	return ProviderSpec{}, errors.New("ai: could not draw a free custom id")
}

// insertAudited runs write and the ai_endpoint_created row in one transaction.
func (c *CustomStore) insertAudited(ctx context.Context, adminID int64, id string, write func(*sql.Tx) error) error {
	tx, err := c.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := write(tx); err != nil {
		return err
	}
	if err := auth.Audit(ctx, tx, auth.AuditEvent{Action: "ai_endpoint_created", ActorID: adminID,
		Detail: map[string]any{"provider": id}}); err != nil {
		return err
	}
	return tx.Commit()
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

// Update changes the mutable fields of an endpoint for adminID. A patch
// that changes a member is audited ai_endpoint_changed in the same
// transaction (#583), with the id and the members it changed in "field";
// one that changes nothing is not.
func (c *CustomStore) Update(ctx context.Context, adminID int64, id string, in CustomPatch) (ProviderSpec, error) {
	// Read and write in one transaction (they are immediate): two patches
	// at once apply one after the other, each against what the other left,
	// and each row names what it really changed.
	tx, err := c.DB.BeginTx(ctx, nil)
	if err != nil {
		return ProviderSpec{}, err
	}
	defer tx.Rollback()
	cur, err := scanCustom(tx.QueryRowContext(ctx, `SELECT `+customColumns+` FROM ai_custom_providers WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return ProviderSpec{}, ErrUnknownProvider
	}
	if err != nil {
		return ProviderSpec{}, err
	}
	was := cur
	if in.DefaultModel != nil {
		if !ValidModelID(*in.DefaultModel) {
			return ProviderSpec{}, invalid("default model is not a valid model id")
		}
		cur.DefaultModel = *in.DefaultModel
	}
	if in.Vision != nil {
		cur.Vision = *in.Vision
	}
	if in.HearingModel != nil {
		if *in.HearingModel == "" {
			cur.Hearing = nil
		} else if !ValidModelID(*in.HearingModel) {
			return ProviderSpec{}, invalid("transcription model is not a valid model id")
		} else {
			cur.Hearing = customHearing(*in.HearingModel)
		}
	}
	if in.Structured != nil {
		if !in.Structured.valid() {
			return ProviderSpec{}, invalid("structured mode must be json_schema, json_object or prompt")
		}
		cur.Structured = *in.Structured
	}
	if err := checkTokens(in.MaxOutputTokens); err != nil {
		return ProviderSpec{}, err
	}
	if in.MaxOutputTokens != nil {
		cur.MaxOutputTokens = *in.MaxOutputTokens
	}
	if in.ClearMaxOutputTokens {
		cur.MaxOutputTokens = 0
	}
	var max any
	if cur.MaxOutputTokens > 0 {
		max = cur.MaxOutputTokens
	}
	res, err := tx.ExecContext(ctx, `UPDATE ai_custom_providers SET default_model = ?, vision = ?, structured = ?, max_output_tokens = ?, hearing_model = ? WHERE id = ?`,
		cur.DefaultModel, b2i(cur.Vision), string(cur.Structured), max, hearingModel(cur), id)
	if err != nil {
		return ProviderSpec{}, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ProviderSpec{}, ErrUnknownProvider // removed since it was read: nothing changed, nothing recorded
	}
	if fields := changedMembers(was, cur); fields != "" {
		if err := auth.Audit(ctx, tx, auth.AuditEvent{Action: "ai_endpoint_changed", ActorID: adminID,
			Detail: map[string]any{"provider": id, "field": fields}}); err != nil {
			return ProviderSpec{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return ProviderSpec{}, err
	}
	return c.Get(ctx, id)
}

// changedMembers names the members that differ between was and now,
// sorted and comma-separated ("": none).
func changedMembers(was, now ProviderSpec) string {
	var m []string
	if was.DefaultModel != now.DefaultModel {
		m = append(m, "defaultModel")
	}
	if hearingModel(was) != hearingModel(now) {
		m = append(m, "hearingModel")
	}
	if was.MaxOutputTokens != now.MaxOutputTokens {
		m = append(m, "maxOutputTokens")
	}
	if was.Structured != now.Structured {
		m = append(m, "structured")
	}
	if was.Vision != now.Vision {
		m = append(m, "vision")
	}
	return strings.Join(m, ",")
}

// Delete removes an endpoint; the caller removes its keys and selections.
func (c *CustomStore) Delete(ctx context.Context, id string) error {
	res, err := c.DB.ExecContext(ctx, `DELETE FROM ai_custom_providers WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrUnknownProvider
	}
	return nil
}

// List returns every endpoint, oldest first.
func (c *CustomStore) List(ctx context.Context) ([]ProviderSpec, error) {
	rows, err := c.DB.QueryContext(ctx, `SELECT `+customColumns+` FROM ai_custom_providers ORDER BY created_at, rowid`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ProviderSpec
	for rows.Next() {
		sp, err := scanCustom(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, sp)
	}
	return out, rows.Err()
}

// Get returns one endpoint, or ErrUnknownProvider.
func (c *CustomStore) Get(ctx context.Context, id string) (ProviderSpec, error) {
	sp, err := scanCustom(c.DB.QueryRowContext(ctx, `SELECT `+customColumns+` FROM ai_custom_providers WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return ProviderSpec{}, ErrUnknownProvider
	}
	return sp, err
}

// hearingModel is a spec's transcription model ("" none).
func hearingModel(sp ProviderSpec) string {
	if sp.Hearing == nil {
		return ""
	}
	return sp.Hearing.DefaultModel
}

// customHearing is the hearing spec of a custom endpoint whose
// transcription model is model: that one model.
func customHearing(model string) *HearingSpec {
	return &HearingSpec{DefaultModel: model, Models: []ModelSpec{{ID: model, Label: model}}}
}
