package ai

import (
	"context"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/metrics"
)

// Every recorded provider call is counted by provider and result; a custom
// endpoint's id (an admin's choice) is "custom" (#158).
func TestRecordCountsCallsInTheMetrics(t *testing.T) {
	l := &Limiter{DB: dbtest.Open(t), PerHour: 100}
	val := func(p, r string) float64 {
		return metrics.Value("qinqin_ai_calls_total", map[string]string{"provider": p, "result": r})
	}
	openaiOK, customErr, defaultOK := val("openai", "ok"), val("custom", "error"), val("anthropic", "ok")
	ctx := context.Background()
	for _, c := range []Call{
		{UserID: 1, Kind: "review", Provider: "openai", OK: true},
		{UserID: 1, Kind: "review", Provider: customIDPrefix + "my-home-llm", OK: false},
		{UserID: 1, Kind: "review", Provider: "", OK: true},
	} {
		if err := l.Record(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	if got := val("openai", "ok"); got < openaiOK+1 {
		t.Errorf("openai ok = %v", got)
	}
	if got := val("custom", "error"); got < customErr+1 {
		t.Errorf("custom error = %v", got)
	}
	if got := val("anthropic", "ok"); got < defaultOK+1 {
		t.Errorf("the default provider = %v", got)
	}
}

// The metrics' fixed provider list names every built-in provider.
func TestMetricsKnowEveryBuiltinProvider(t *testing.T) {
	for _, p := range Builtins() {
		before := metrics.Value("qinqin_ai_calls_total", map[string]string{"provider": p.ID, "result": "ok"})
		metrics.AICall(p.ID, true)
		if metrics.Value("qinqin_ai_calls_total", map[string]string{"provider": p.ID, "result": "ok"}) != before+1 {
			t.Errorf("provider %q is reported as other; add it to internal/metrics' aiProviders", p.ID)
		}
	}
}
