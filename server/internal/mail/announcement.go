package mail

import (
	"context"
	"crypto/rand"
	"errors"
)

// SendAnnouncement renders and sends one announcement mail (#320) to `to`
// now; the caller is the announcements' mail run, which keeps its own
// cursor. The mail's language is the recipient's stored interface language
// (else en); pick returns the announcement's title and text for that stored
// setting (its translation, else the main text). It counts against the
// hourly cap (ErrCapped); the address is never logged.
func (s *Service) SendAnnouncement(ctx context.Context, userID int64, to, link string, pick func(setting string) (title, text string)) error {
	if s == nil || s.Store == nil {
		return ErrNotConfigured
	}
	t, cfg, err := s.Store.Stored(ctx)
	if err != nil || cfg == nil {
		return ErrNotConfigured
	}
	cfg = s.withAddress(cfg)
	if !s.underCap(KindAnnouncement) {
		s.logf("mail: dropped kind=%s user=%d reason=hourly_cap", KindAnnouncement, userID)
		return ErrCapped
	}
	setting := s.accountSetting(ctx, userID)
	title, text := pick(setting)
	msg, err := Render(KindAnnouncement, Language(setting, ""), TemplateData{Site: s.site(ctx, cfg), Link: link, Title: title, Text: text})
	if err != nil {
		s.logf("mail: failed kind=%s user=%d category=template", KindAnnouncement, userID)
		return err
	}
	msg.To = to
	raw, err := Compose(Sender{Address: cfg.FromAddress, Name: cfg.FromName}, msg, s.clock(), rand.Reader)
	if err != nil {
		s.logf("mail: failed kind=%s user=%d category=compose", KindAnnouncement, userID)
		return err
	}
	if err := s.tune(t).Send(ctx, cfg.FromAddress, to, raw); err != nil {
		var se *SendError
		cat := "internal"
		if errors.As(err, &se) {
			cat = se.Category
		}
		s.logf("mail: failed kind=%s user=%d category=%s", KindAnnouncement, userID, cat)
		return err
	}
	s.logf("mail: sent kind=%s user=%d", KindAnnouncement, userID)
	return nil
}
