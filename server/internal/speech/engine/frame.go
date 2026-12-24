package engine

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
)

// The protocol of docs/contracts/speech/engine.json.
const (
	// Protocol is the only protocol version this server speaks.
	Protocol = 2
	// MaxHeaderBytes caps a frame's JSON header, in both directions.
	MaxHeaderBytes = 64 * 1024
	// MaxPayloadBytes caps a frame's binary payload (only a samples answer
	// has one).
	MaxPayloadBytes = 32 * 1024 * 1024
)

// errProtocol is an answer the server cannot read: too large, truncated, not
// a JSON object, or a payload that does not match its header. The sidecar
// is killed after it, since the stream cannot be trusted any more.
var errProtocol = errors.New("speech engine: protocol violation")

// The request headers. Field order is the contract's (type first), so a
// hello request is exactly engine.json's frame.
type (
	helloRequest struct {
		Type string `json:"type"`
	}
	loadVoices struct {
		Female string `json:"female"`
		Male   string `json:"male"`
	}
	loadRequest struct {
		Type    string      `json:"type"`
		Model   string      `json:"model,omitempty"`
		Voices  *loadVoices `json:"voices,omitempty"`
		Dict    string      `json:"dict,omitempty"`
		Vits    string      `json:"vits,omitempty"`
		Threads int         `json:"threads,omitempty"`
	}
	njdRequest struct {
		Type string `json:"type"`
		Text string `json:"text"`
	}
	synthRequest struct {
		Type  string  `json:"type"`
		Voice string  `json:"voice"`
		IDs   []int   `json:"ids"`
		Speed float64 `json:"speed"`
	}
	phonemizeRequest struct {
		Type  string `json:"type"`
		Voice string `json:"voice"`
		Text  string `json:"text"`
	}
	vitsSynthRequest struct {
		Type   string     `json:"type"`
		IDs    []int      `json:"ids"`
		Scales [3]float64 `json:"scales"`
	}
)

// Clause is one clause of a phonemize answer: espeak-ng's IPA, the
// punctuation that ended it ("" for none) and whether it ends a sentence.
type Clause struct {
	Phonemes   string `json:"phonemes"`
	Terminator string `json:"terminator"`
	Sentence   bool   `json:"sentence"`
}

// answer is every answer header's members (engine.json messages).
type answer struct {
	Type        string   `json:"type"`
	Protocol    *int     `json:"protocol"`
	ORTVersion  *string  `json:"ortVersion"`
	JPreprocess string   `json:"jpreprocess"`
	Espeak      *string  `json:"espeak"`
	Clauses     []Clause `json:"clauses"`
	MS          int64    `json:"ms"`
	Lines       []string `json:"lines"`
	Samples     int      `json:"samples"`
	NonFinite   int      `json:"nonFinite"`
	Payload     int64    `json:"payload"`
	Error       string   `json:"error"`
	Message     string   `json:"message"`
}

// writeFrame writes one request frame: the u32 little-endian length and the
// JSON header. A header above MaxHeaderBytes is refused before anything is
// written, so the stream stays in step.
func writeFrame(w io.Writer, header any) error {
	b, err := json.Marshal(header)
	if err != nil {
		return err
	}
	if len(b) > MaxHeaderBytes {
		return fmt.Errorf("speech engine: a request header of %d bytes is above %d", len(b), MaxHeaderBytes)
	}
	buf := make([]byte, 4, 4+len(b))
	binary.LittleEndian.PutUint32(buf, uint32(len(b)))
	_, err = w.Write(append(buf, b...))
	return err
}

// readFrame reads one answer frame: its header (at most MaxHeaderBytes, a
// JSON object) and the payload the header states (at most MaxPayloadBytes).
// Any violation is errProtocol; the end of the stream before a frame is
// io.EOF, inside one io.ErrUnexpectedEOF (both wrapped in errProtocol when
// mid-frame).
func readFrame(r io.Reader) (answer, []byte, error) {
	var n [4]byte
	if _, err := io.ReadFull(r, n[:]); err != nil {
		if errors.Is(err, io.ErrUnexpectedEOF) {
			return answer{}, nil, fmt.Errorf("%w: a truncated length", errProtocol)
		}
		return answer{}, nil, err
	}
	size := binary.LittleEndian.Uint32(n[:])
	if size > MaxHeaderBytes {
		return answer{}, nil, fmt.Errorf("%w: an answer header of %d bytes is above %d", errProtocol, size, MaxHeaderBytes)
	}
	header := make([]byte, size)
	if _, err := io.ReadFull(r, header); err != nil {
		return answer{}, nil, fmt.Errorf("%w: a truncated header", errProtocol)
	}
	a, payload, err := parseAnswer(header)
	if err != nil {
		return answer{}, nil, err
	}
	if payload == 0 {
		return a, nil, nil
	}
	body := make([]byte, payload)
	if _, err := io.ReadFull(r, body); err != nil {
		return answer{}, nil, fmt.Errorf("%w: a truncated payload", errProtocol)
	}
	return a, body, nil
}

// parseAnswer reads an answer header: a JSON object whose payload member,
// when present, is a whole number from 0 to MaxPayloadBytes.
func parseAnswer(header []byte) (answer, int64, error) {
	trimmed := bytes.TrimSpace(header)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return answer{}, 0, fmt.Errorf("%w: the answer header is not a JSON object", errProtocol)
	}
	var raw struct {
		Payload *json.Number `json:"payload"`
	}
	if err := json.Unmarshal(header, &raw); err != nil {
		return answer{}, 0, fmt.Errorf("%w: the answer header is not a JSON object", errProtocol)
	}
	var payload int64
	if raw.Payload != nil {
		p, err := raw.Payload.Int64()
		if err != nil || p < 0 {
			return answer{}, 0, fmt.Errorf("%w: payload is not a length", errProtocol)
		}
		if p > MaxPayloadBytes {
			return answer{}, 0, fmt.Errorf("%w: an answer payload of %d bytes is above %d", errProtocol, p, MaxPayloadBytes)
		}
		payload = p
	}
	var a answer
	if err := json.Unmarshal(header, &a); err != nil {
		return answer{}, 0, fmt.Errorf("%w: the answer header has a member of the wrong type", errProtocol)
	}
	if a.Type == "" {
		return answer{}, 0, fmt.Errorf("%w: the answer has no type", errProtocol)
	}
	return a, payload, nil
}

// float32s decodes a samples payload (float32 little-endian). Its length
// must be samples × 4.
func float32s(body []byte, samples int) ([]float32, error) {
	if samples < 0 || len(body) != samples*4 {
		return nil, fmt.Errorf("%w: a samples payload of %d bytes for %d samples", errProtocol, len(body), samples)
	}
	out := make([]float32, samples)
	for i := range out {
		out[i] = math.Float32frombits(binary.LittleEndian.Uint32(body[i*4:]))
	}
	return out, nil
}
