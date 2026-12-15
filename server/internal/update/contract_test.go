package update

import (
	"encoding/json"
	"os"
	"slices"
	"testing"
	"time"
)

type applyContract struct {
	Providers []string `json:"providers"`
	Problems  []string `json:"problems"`
	Failures  []string `json:"failures"`
	States    []string `json:"states"`
	Maint     []string `json:"maintenance"`
	Pinning   []string `json:"pinning"`
	Images    []struct {
		Env, Repo, Tag, Pinning string
	} `json:"images"`
	AgentTags []struct {
		Pinning, Target, Tag string
	} `json:"agentTags"`
	Limits struct {
		BackupMaxAgeSeconds, WaitSeconds, ProviderAnswerSeconds, KeepAttempts, ListedAttempts int
	} `json:"limits"`
	Answer struct {
		Attempts []Attempt `json:"attempts"`
	} `json:"answer"`
	AgentRequest agentRequest `json:"agentRequest"`
	AgentStatus  AgentStatus  `json:"agentStatus"`
	AgentStates  []string     `json:"agentStates"`
}

func readApplyContract(t *testing.T) applyContract {
	t.Helper()
	b, err := os.ReadFile("../../../docs/contracts/updates/apply.json")
	if err != nil {
		t.Fatal(err)
	}
	var c applyContract
	if err := json.Unmarshal(b, &c); err != nil {
		t.Fatal(err)
	}
	return c
}

func TestApplyContractMatchesTheServer(t *testing.T) {
	c := readApplyContract(t)
	for name, pair := range map[string][2][]string{
		"providers": {c.Providers, {KindManual, KindPortainer, KindWatchtower, KindAgent}},
		"problems":  {c.Problems, {ProblemUnknownProvider, ProblemMissingURL, ProblemBadURL, ProblemInsecureURL, ProblemBlockedURL, ProblemMissingToken, ProblemAmbiguous, ProblemBadDir}},
		"failures":  {c.Failures, {FailUnreachable, FailBlocked, FailTimeout, FailUnauthorized, FailRejected, FailNotWritable}},
		"states":    {c.States, {AttemptRequested, AttemptSent, AttemptRejected, AttemptCompleted, AttemptOlder, AttemptTimedOut}},
		"pinning":   {c.Pinning, {PinUnknown, PinMoving, PinRelease, PinOther}},
		"agent":     {c.AgentStates, {AgentRunning, AgentDone, AgentFailed}},
		"maint":     {c.Maint, {MaintUntouched, MaintOn, MaintEnded, MaintHeld}},
	} {
		if !slices.Equal(pair[0], pair[1]) {
			t.Errorf("%s: contract %v, server %v", name, pair[0], pair[1])
		}
	}
	for _, im := range c.Images {
		got := ParseImage(im.Env)
		if got.Repo != im.Repo || got.Tag != im.Tag || got.Pinning != im.Pinning {
			t.Errorf("image %q: %+v", im.Env, got)
		}
	}
	for _, a := range c.AgentTags {
		if got := (Image{Pinning: a.Pinning}).TargetTag(a.Target); got != a.Tag {
			t.Errorf("agent tag for %s: %q, want %q", a.Pinning, got, a.Tag)
		}
	}
	if c.Limits.WaitSeconds != int(WaitLimit/time.Second) || c.Limits.KeepAttempts != KeepAttempts {
		t.Errorf("limits %+v", c.Limits)
	}
	for _, a := range c.Answer.Attempts {
		if !slices.Contains(c.States, a.State) || (a.Error != "" && !slices.Contains(append(c.Failures, AttemptOlder, AttemptTimedOut), a.Error)) {
			t.Errorf("attempt %+v", a)
		}
	}
	if c.AgentRequest.Version != 1 || !releaseTag.MatchString(c.AgentRequest.Tag) {
		t.Errorf("agent request %+v", c.AgentRequest)
	}
	if !slices.Contains(c.AgentStates, c.AgentStatus.State) {
		t.Errorf("agent status %+v", c.AgentStatus)
	}
}
