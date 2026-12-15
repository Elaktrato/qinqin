package api

import (
	"context"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"

	"qinqin/internal/ai"
	"qinqin/internal/auth"
	"qinqin/internal/dbtest"
	"qinqin/internal/groups"
	"qinqin/internal/permissions"
)

// TestEveryAICallNeedsAIOwnKey: runAI refuses a user without aiOwnKey
// before anything else, whichever route calls it (the photo transcription's
// AI engine is a part of a route, not in gatedRoutes), and writeAIError
// answers it as permission_denied.
func TestEveryAICallNeedsAIOwnKey(t *testing.T) {
	ctx := context.Background()
	db := dbtest.Open(t)
	s := newServer(db, t.TempDir(), nil)
	root, err := auth.CreateUser(ctx, db, "root", "Secret-pass-1-root", true)
	if err != nil {
		t.Fatal(err)
	}
	ben, err := auth.CreateUser(ctx, db, "ben", "Secret-pass-1-ben", false)
	if err != nil {
		t.Fatal(err)
	}
	gs := &groups.Store{DB: db}
	g, err := gs.Create(ctx, root.ID, "Class", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := gs.SetMember(ctx, root.ID, g.ID, ben.ID, groups.RoleMember); err != nil {
		t.Fatal(err)
	}
	called := false
	call := func(context.Context, ai.Provider, ai.ProviderSpec, ai.Credentials) (ai.CallResult, error) {
		called = true
		return ai.CallResult{}, nil
	}
	req := httptest.NewRequest("POST", "/api/journal/transcribe", nil)
	// Granted: runAI goes on (and stops at the missing AI setup).
	if _, err := s.runAI(req, ben.ID, "transcribe", call); errors.As(err, new(*errPermissionDenied)) {
		t.Fatalf("granted user refused: %v", err)
	}
	ps := &permissions.Store{DB: db}
	if err := ps.SetGroupValues(ctx, root.ID, g.ID, map[permissions.Key]string{permissions.AIOwnKey: permissions.ValueDeny}); err != nil {
		t.Fatal(err)
	}
	_, err = s.runAI(req, ben.ID, "transcribe", call)
	var pd *errPermissionDenied
	if !errors.As(err, &pd) || pd.key != permissions.AIOwnKey || called {
		t.Fatalf("denied user: err %v, called %v", err, called)
	}
	rec := httptest.NewRecorder()
	writeAIError(rec, req, err)
	if rec.Code != 403 || !strings.Contains(rec.Body.String(), `"error":"permission_denied"`) || !strings.Contains(rec.Body.String(), `"permission":"aiOwnKey"`) {
		t.Errorf("answer %d %s", rec.Code, rec.Body.String())
	}
	// The server admin is always granted.
	if _, err := s.runAI(req, root.ID, "transcribe", call); errors.As(err, new(*errPermissionDenied)) {
		t.Errorf("server admin refused: %v", err)
	}
}
