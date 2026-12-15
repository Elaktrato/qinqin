//go:build !race

package yomitan

// raceEnabled relaxes timing assertions under the race detector, which slows this code several times over (as
// lexicon's race_test.go does).
const raceEnabled = false
