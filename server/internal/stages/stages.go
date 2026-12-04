// Package stages maps study state to the five study stages and "not
// studied" (docs/contracts/stages/README.md, #354). The web's
// lib/stages/stages.ts holds the same rule; both decode
// docs/contracts/stages/stages.json. The server computes no stage for a
// screen today; this is the rule for server-side counts (notifications,
// character stats) when they need one.
package stages

// Stage is one of None, New, Learning, Young, Mature, Mastered.
type Stage string

// The stages, from not studied to mastered.
const (
	None     Stage = "none"
	New      Stage = "new"
	Learning Stage = "learning"
	Young    Stage = "young"
	Mature   Stage = "mature"
	Mastered Stage = "mastered"
)

// Order lists every stage, from not studied to mastered.
var Order = []Stage{None, New, Learning, Young, Mature, Mastered}

// Word thresholds: stability in days of a word in review.
const (
	MatureStabilityDays   = 21
	MasteredStabilityDays = 180
)

// CharFrom is the lowest character score of each studied stage.
var CharFrom = map[Stage]float64{New: 1, Learning: 25, Young: 50, Mature: 65, Mastered: 80}

// MasteryThreshold is the score from which a character (or a card, for the
// deck "mastered" number) counts as mastered.
const MasteryThreshold = 80

// FSRS states (ts-fsrs): 0 new, 1 learning, 2 review, 3 relearning.
const (
	stateNew    = 0
	stateReview = 2
)

// Word is the stage of a word that has a card, from its derived schedule
// (reviewed false = never reviewed). A word without a card is None.
func Word(reviewed bool, state int, stability float64) Stage {
	switch {
	case !reviewed || state == stateNew:
		return New
	case state != stateReview:
		return Learning
	case stability >= MasteredStabilityDays:
		return Mastered
	case stability >= MatureStabilityDays:
		return Mature
	default:
		return Young
	}
}

// Char is the stage of a character's 0-100 mastery score (below 1, or not
// a number: None).
func Char(score float64) Stage {
	switch {
	case !(score >= CharFrom[New]):
		return None
	case score < CharFrom[Learning]:
		return New
	case score < CharFrom[Young]:
		return Learning
	case score < CharFrom[Mature]:
		return Young
	case score < CharFrom[Mastered]:
		return Mature
	default:
		return Mastered
	}
}

// MatureOrBeyond reports Mature or Mastered.
func MatureOrBeyond(s Stage) bool { return s == Mature || s == Mastered }

// Token is the CSS custom property of a stage's colour.
func Token(s Stage) string { return "--stage-" + string(s) }
