package api

import (
	"context"
	"errors"
	"log"
	"time"

	"qinqin/internal/ai"
	"qinqin/internal/aibudget"
	"qinqin/internal/permissions"
)

// Admin-provided AI (#342, docs/contracts/ai-server/): whose key a person's
// AI request goes with, the budget check before it is sent and the
// spending recorded after it.

// aiSource decides whose key a person's AI requests go with. A person who
// may use their own key (aiOwnKey) and has one selected uses it. Otherwise,
// a person whose groups allow aiServerKey uses the server's key when one
// is stored and usable. Otherwise their own key is tried as before #342:
// 403 permission_denied (aiOwnKey) when it is denied, else the usual
// no_key or no_selection.
func (s *server) aiSource(ctx context.Context, userID int64) (ai.Source, error) {
	own, err := permissions.AllowedUser(ctx, s.db, userID, permissions.AIOwnKey)
	if err != nil {
		return "", err
	}
	if own.Allowed && s.ai != nil && s.ai.Selection != nil && s.ai.Keys != nil {
		// A selection whose key is gone (a forgotten unreadable key) counts
		// as none, as the status reports it (no_key).
		id, err := s.ai.Selection.Active(ctx, userID)
		if err == nil {
			// A selection of a provider that is turned off stays the
			// person's (its own error), as the status reports it; one of a
			// provider that is gone counts as none.
			_, err = s.ai.Lookup(ctx, id)
			switch {
			case errors.Is(err, ai.ErrUnknownProvider):
				err = ai.ErrNoSelection // the status clears it: none
			case err != nil:
				return ai.SourceOwn, nil
			default:
				_, err = s.ai.Keys.Info(ctx, userID, id)
			}
		}
		if err == nil {
			return ai.SourceOwn, nil
		}
		if !errors.Is(err, ai.ErrNoSelection) && !errors.Is(err, ai.ErrNoKey) {
			return "", err
		}
	}
	server, err := s.serverAIAllowed(ctx, userID)
	if err != nil {
		return "", err
	}
	if server {
		return ai.SourceServer, nil
	}
	if !own.Allowed {
		return "", &errPermissionDenied{key: permissions.AIOwnKey}
	}
	return ai.SourceOwn, nil
}

// activeSpec is the provider and model a person's next AI request goes to:
// the server's key when aiSource picks it, else their own selection. Errors
// are the ones the request itself would meet; callers that only check a
// capability (photo reading) skip the check on any error and let runAI
// answer it.
func (s *server) activeSpec(ctx context.Context, userID int64) (ai.ProviderSpec, string, error) {
	src, err := s.aiSource(ctx, userID)
	if err != nil {
		return ai.ProviderSpec{}, "", err
	}
	if src == ai.SourceServer {
		spec, info, err := s.ai.ServerSpec(ctx)
		if err != nil {
			return ai.ProviderSpec{}, "", err
		}
		return spec, info.Model, nil
	}
	return s.ai.ActiveSpec(ctx, userID)
}

// speechSource is aiSource for an AI voice (#301), which speaks with the
// voice's provider rather than the selected one: the person's own key for
// that provider when aiOwnKey allows it, else the server's key when
// aiServerKey allows it and the server's key is for that provider.
func (s *server) speechSource(ctx context.Context, userID int64, provider string) (ai.Source, error) {
	own, err := permissions.AllowedUser(ctx, s.db, userID, permissions.AIOwnKey)
	if err != nil {
		return "", err
	}
	if own.Allowed {
		info, err := s.ai.Keys.Info(ctx, userID, provider)
		switch {
		case err == nil && info.State == ai.KeyOK:
			return ai.SourceOwn, nil
		case err == nil:
			// Unreadable: the server's key may stand in; else the own
			// key's own error answers below.
		case !errors.Is(err, ai.ErrNoKey):
			return "", err
		}
	}
	server, err := s.serverAIAllowed(ctx, userID)
	if err != nil {
		return "", err
	}
	if server {
		desc, _, err := s.ai.ServerDescription(ctx)
		if err != nil {
			return "", err
		}
		if desc.Provider == provider {
			return ai.SourceServer, nil
		}
	}
	if !own.Allowed {
		return "", &errPermissionDenied{key: permissions.AIOwnKey}
	}
	return ai.SourceOwn, nil
}

// aiVoiceAllowed is nil when the person may hear AI voices at all: their
// groups allow aiOwnKey or aiServerKey; else 403 permission_denied
// (aiOwnKey), as the route answered before #342.
func (s *server) aiVoiceAllowed(ctx context.Context, userID int64) error {
	for _, k := range []permissions.Key{permissions.AIOwnKey, permissions.AIServerKey} {
		d, err := permissions.AllowedUser(ctx, s.db, userID, k)
		if err != nil || d.Allowed {
			return err
		}
	}
	return &errPermissionDenied{key: permissions.AIOwnKey}
}

// serverAIAllowed reports whether the person may use the server's key and
// one is stored and usable now.
func (s *server) serverAIAllowed(ctx context.Context, userID int64) (bool, error) {
	d, err := permissions.AllowedUser(ctx, s.db, userID, permissions.AIServerKey)
	if err != nil || !d.Allowed {
		return false, err
	}
	_, ok, err := s.ai.ServerDescription(ctx)
	return ok, err
}

// budgetNow reads what a budget check needs: the person's and the total
// limits, and what the person and everyone spent this month.
type budgetNow struct {
	now           time.Time
	person, total aibudget.Effective
	spent, all    aibudget.Spent
}

func (s *server) readBudget(ctx context.Context, userID int64) (budgetNow, error) {
	b := budgetNow{now: s.now()}
	month := aibudget.Month(b.now)
	var err error
	if b.person, b.total, err = aibudget.EffectiveFor(ctx, s.db, userID); err != nil {
		return b, err
	}
	if b.spent, err = aibudget.SpentBy(ctx, s.db, userID, month); err != nil {
		return b, err
	}
	b.all, err = aibudget.SpentTotal(ctx, s.db, month)
	return b, err
}

func (b budgetNow) check() error { return aibudget.Check(b.person, b.spent, b.total, b.all, b.now) }

// budgetStatus is the person's monthly budget of the server's key now.
func (s *server) budgetStatus(ctx context.Context, userID int64) (*ai.BudgetStatus, error) {
	b, err := s.readBudget(ctx, userID)
	if err != nil {
		return nil, err
	}
	st := &ai.BudgetStatus{
		Month: aibudget.Month(b.now), ResetsAt: aibudget.NextMonth(b.now),
		Calls:  ai.BudgetMeter{Used: b.spent.Calls, Limit: b.person.Calls},
		Tokens: ai.BudgetMeter{Used: b.spent.Tokens(), Limit: b.person.Tokens},
	}
	var ex *aibudget.ExhaustedError
	if errors.As(b.check(), &ex) {
		st.Exhausted = ex.Scope
	}
	return st, nil
}

// checkBudget refuses a request with the server's key when a budget is
// used up (an *aibudget.ExhaustedError, 429 budget_exhausted).
func (s *server) checkBudget(ctx context.Context, userID int64) error {
	b, err := s.readBudget(ctx, userID)
	if err != nil {
		return err
	}
	return b.check()
}

// recordServerSpend adds the provider calls a request made with the
// server's key to the person's month. A row that cannot be written is
// logged, not returned: the answer was paid for already (#408).
// recordTimeout bounds recording a call after its own context ended.
const recordTimeout = 10 * time.Second

func (s *server) recordServerSpend(ctx context.Context, userID int64, calls []ai.CallUsage) {
	month := aibudget.Month(s.now())
	for _, c := range calls {
		if err := aibudget.Record(ctx, s.db, userID, month, c.Usage.InputTokens, c.Usage.OutputTokens); err != nil {
			log.Printf("ai: record a call with the server's key: %v", err)
		}
	}
}

// resolveAI resolves the provider, spec and credentials of one call for a
// source: the person's own (ai.Service.For) or the server's, after the
// budget check.
func (s *server) resolveAI(ctx context.Context, userID int64, source ai.Source) (ai.Provider, ai.ProviderSpec, ai.Credentials, error) {
	if source != ai.SourceServer {
		return s.ai.For(ctx, userID)
	}
	if err := s.checkBudget(ctx, userID); err != nil {
		return nil, ai.ProviderSpec{}, ai.Credentials{}, err
	}
	return s.ai.ServerFor(ctx)
}

// aiStatus is the caller's AI status. #319: without aiOwnKey the person's
// own key is not available (reason permission_denied). #342: a person
// without a key of their own selected, or without aiOwnKey, whose groups
// allow aiServerKey sees the server's key as their source, with their
// budget; it is available while the budget lasts.
func (s *server) aiStatus(ctx context.Context, userID int64) (ai.Status, error) {
	st, err := s.ai.Status(ctx, userID)
	if err != nil {
		return st, err
	}
	d, err := permissions.AllowedUser(ctx, s.db, userID, permissions.AIOwnKey)
	if err != nil {
		return st, err
	}
	if !d.Allowed {
		st.Available, st.Reason = false, "permission_denied"
	}
	allowed, err := permissions.AllowedUser(ctx, s.db, userID, permissions.AIServerKey)
	if err != nil {
		return st, err
	}
	var desc ai.ServerAI
	if allowed.Allowed {
		var ok bool
		if desc, ok, err = s.ai.ServerDescription(ctx); err != nil {
			return st, err
		}
		allowed.Allowed = ok
	}
	// An AI voice may speak with the server's key beside a key of one's own
	// (speechSource), so server is shown whenever the person may use it.
	if allowed.Allowed {
		st.Server = &desc
		// The budget too: AI voices may spend it beside an own key.
		if st.Budget, err = s.budgetStatus(ctx, userID); err != nil {
			return st, err
		}
	}
	if st.Available {
		st.Source = ai.SourceOwn
		return st, nil
	}
	// The server's key stands in only where aiSource would send a request
	// with it: no own selection, or aiOwnKey denied.
	if (d.Allowed && st.Reason != "no_key" && st.Reason != "no_selection") || !allowed.Allowed {
		return st, nil
	}
	budget := st.Budget
	st.Source = ai.SourceServer
	st.Provider = desc.Provider
	if s.ai.Fake {
		st.Provider = "fake"
	}
	st.Active = &ai.ActiveInfo{Provider: desc.Provider, Name: desc.Name, Model: desc.Model, Vision: desc.Vision, Structured: desc.Structured}
	st.Models = []ai.ModelInfo{}
	st.Key = nil // the person's own key is not the one in use
	st.Available, st.Reason = true, ""
	if budget.Exhausted != "" {
		st.Available, st.Reason = false, "budget_exhausted"
	}
	return st, nil
}
