package auth_test

import (
	"context"
	"strings"
	"testing"

	"qinqin/internal/auth"
	"qinqin/internal/dbtest"
)

// A failing user query never carries the username into the error string.
func TestUserErrorsLeaveOutTheUsername(t *testing.T) {
	sqlDB := dbtest.Open(t)
	sqlDB.Close()
	ctx := context.Background()
	const typed = "typed-name-marker"
	for name, call := range map[string]func() error{
		"CreateUser":     func() error { _, err := auth.CreateUser(ctx, sqlDB, typed, "pw-123456789", false); return err },
		"CreateUserWith": func() error { _, err := auth.CreateUserWith(ctx, sqlDB, auth.NewUser{Username: typed}); return err },
		"LoginWith":      func() error { _, err := auth.LoginWith(ctx, sqlDB, typed, "pw", auth.LoginOptions{}); return err },
		"BootstrapAdmin": func() error { _, err := auth.BootstrapAdmin(ctx, sqlDB, typed, "pw-123456789"); return err },
	} {
		err := call()
		if err == nil {
			t.Errorf("%s: no error on a closed database", name)
			continue
		}
		if strings.Contains(err.Error(), typed) {
			t.Errorf("%s: error %q carries the username", name, err)
		}
	}
}
