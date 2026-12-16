package mail

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"strings"
	"time"

	"qinqin/internal/i18n"
)

// InactivityData is a mail of the inactive account policy (#341): the
// recipient's username, the sign-in page and the dates the mail names (nil:
// the step is off). The dates are written as YYYY-MM-DD in UTC.
type InactivityData struct {
	Username  string
	Link      string
	DisableOn *time.Time
	DeleteOn  *time.Time
}

// The body-only lines of the inactivity mails.
const (
	lineInactiveDisableOn Kind = "inactive_disable_on"
	lineInactiveDeleteOn  Kind = "inactive_delete_on"
	lineInactiveKept      Kind = "inactive_kept"
)

// RenderInactivity formats a warning (KindInactiveWarning) or a disabled
// notice (KindInactiveDisabled) in lang (en when the language or a key is
// missing). A warning names at least one date; a notice without a deletion
// date says the data is kept.
func RenderInactivity(kind Kind, lang string, site string, d InactivityData) (Message, error) {
	if kind != KindInactiveWarning && kind != KindInactiveDisabled {
		return Message{}, fmt.Errorf("mail: %q is not an inactivity mail", kind)
	}
	if _, ok := catalogues[lang]; !ok {
		lang = "en"
	}
	line := func(k Kind, date *time.Time) (string, error) {
		msg, ok := lookup(lang, catalogueKey(k, "body"))
		if !ok {
			return "", fmt.Errorf("mail: no line %q", k)
		}
		args := map[string]any{}
		if date != nil {
			args["date"] = date.UTC().Format(time.DateOnly)
		}
		return i18n.Format(msg, lang, args)
	}
	var lines []string
	if kind == KindInactiveWarning && d.DisableOn != nil {
		s, err := line(lineInactiveDisableOn, d.DisableOn)
		if err != nil {
			return Message{}, err
		}
		lines = append(lines, s)
	}
	if d.DeleteOn != nil {
		s, err := line(lineInactiveDeleteOn, d.DeleteOn)
		if err != nil {
			return Message{}, err
		}
		lines = append(lines, s)
	}
	if len(lines) == 0 {
		if kind == KindInactiveWarning {
			return Message{}, errors.New("mail: a warning names at least one date")
		}
		s, err := line(lineInactiveKept, nil)
		if err != nil {
			return Message{}, err
		}
		lines = append(lines, s)
	}
	return Render(kind, lang, TemplateData{Site: site, Link: d.Link, User: d.Username, Lines: strings.Join(lines, "\n")})
}

// SendInactivity renders and sends one inactivity mail to `to` now, in the
// user's stored interface language (the caller is the policy's hourly run,
// which records the warning only when this returns nil). It counts against
// the hourly cap (ErrCapped); the address is never logged.
func (s *Service) SendInactivity(ctx context.Context, kind Kind, userID int64, to string, d InactivityData) error {
	if s == nil || s.Store == nil {
		return ErrNotConfigured
	}
	t, cfg, err := s.Store.Stored(ctx)
	if err != nil || cfg == nil {
		return ErrNotConfigured
	}
	cfg = s.withAddress(cfg)
	if !s.underCap(kind) {
		s.logf("mail: dropped kind=%s user=%d reason=hourly_cap", kind, userID)
		return ErrCapped
	}
	msg, err := RenderInactivity(kind, Language(s.accountSetting(ctx, userID), ""), s.site(ctx, cfg), d)
	if err != nil {
		s.logf("mail: failed kind=%s user=%d category=template", kind, userID)
		return err
	}
	msg.To = to
	raw, err := Compose(Sender{Address: cfg.FromAddress, Name: cfg.FromName}, msg, s.clock(), rand.Reader)
	if err != nil {
		s.logf("mail: failed kind=%s user=%d category=compose", kind, userID)
		return err
	}
	if err := s.tune(t).Send(ctx, cfg.FromAddress, to, raw); err != nil {
		var se *SendError
		cat := "internal"
		if errors.As(err, &se) {
			cat = se.Category
		}
		s.logf("mail: failed kind=%s user=%d category=%s", kind, userID, cat)
		return err
	}
	s.logf("mail: sent kind=%s user=%d", kind, userID)
	return nil
}
