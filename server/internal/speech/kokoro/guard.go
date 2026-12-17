package kokoro

import (
	"errors"
	"math"
)

const (
	// RMSMin is the RMS (over the finite samples) below which a synthesis
	// counts as silent.
	RMSMin = 1e-4
	// maxNonFinitePercent is the share of non-finite samples (in percent)
	// that is zeroed; more is a failure.
	maxNonFinitePercent = 1
)

// ErrFailed is speech_failed: the synthesis failed the guard twice.
var ErrFailed = errors.New("speech_failed")

// Verdict is the guard's judgement of one synthesis.
type Verdict int

const (
	// OK: finite (at most 1 % non-finite, zeroed) and not silent.
	OK Verdict = iota
	// NonFinite: all samples, or more than 1 %, are NaN or ±Inf.
	NonFinite
	// Silent: no samples, or the RMS of the finite ones is below RMSMin.
	Silent
)

// String returns "ok", "nan" or "silent", for logs.
func (v Verdict) String() string {
	switch v {
	case OK:
		return "ok"
	case NonFinite:
		return "nan"
	}
	return "silent"
}

func finite(x float32) bool {
	f := float64(x)
	return !math.IsNaN(f) && !math.IsInf(f, 0)
}

// Guard judges one synthesis. When it is OK, the result is a copy of
// samples with the non-finite ones set to 0; otherwise nil.
func Guard(samples []float32) (Verdict, []float32) {
	bad := 0
	sum := 0.0
	for _, x := range samples {
		if !finite(x) {
			bad++
			continue
		}
		sum += float64(x) * float64(x)
	}
	n := len(samples)
	if n == 0 {
		return Silent, nil
	}
	if bad == n || bad*100 > maxNonFinitePercent*n {
		return NonFinite, nil
	}
	if math.Sqrt(sum/float64(n-bad)) < RMSMin {
		return Silent, nil
	}
	out := make([]float32, n)
	for i, x := range samples {
		if finite(x) {
			out[i] = x
		}
	}
	return OK, out
}

// GuardWithRetry runs synth, and once more with retry true (the caller
// appends "." to the phonemes) when the guard refuses the first result. A
// second refusal is ErrFailed; an error of synth is returned as it is.
func GuardWithRetry(synth func(retry bool) ([]float32, error)) (samples []float32, retried bool, err error) {
	for _, retry := range []bool{false, true} {
		raw, err := synth(retry)
		if err != nil {
			return nil, retry, err
		}
		if v, out := Guard(raw); v == OK {
			return out, retry, nil
		}
	}
	return nil, true, ErrFailed
}
