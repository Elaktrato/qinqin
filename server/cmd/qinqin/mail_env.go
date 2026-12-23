package main

import (
	"database/sql"

	"qinqin/internal/config"
	"qinqin/internal/mail"
	"qinqin/internal/netguard"
)

// newMailService builds the mail service: the SMTP settings live in the
// database; QINQIN_SECRET seals the password and allowPrivate
// (QINQIN_SMTP_ALLOW_PRIVATE) lets the server reach loopback and private networks (a relay container, a
// LAN host). publicURL (QINQIN_PUBLIC_URL, normalised) wins over the email
// settings' public URL for links (#578). It never fails: without a usable secret a password simply cannot
// be stored. It logs state words only.
func newMailService(sqlDB *sql.DB, sec config.Secrets, allowPrivate bool, publicURL string, logf func(string, ...any)) *mail.Service {
	policy := netguard.GuardPolicy{AllowPrivate: allowPrivate}
	store := &mail.Store{DB: sqlDB, Policy: policy, Current: sec.Current, Previous: sec.Previous}
	if policy.AllowPrivate {
		logf("mail: SMTP servers may be on private addresses")
	}
	return &mail.Service{Store: store, Secret: sec.State, Policy: policy, Address: publicURL, Logf: logf}
}
