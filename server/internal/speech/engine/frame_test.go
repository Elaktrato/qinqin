package engine

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"reflect"
	"strings"
	"testing"
)

// engineContract is docs/contracts/speech/engine.json, the parts these
// tests read.
type engineContract struct {
	Protocol        int `json:"protocol"`
	MaxHeaderBytes  int `json:"maxHeaderBytes"`
	MaxPayloadBytes int `json:"maxPayloadBytes"`
	Messages        []struct {
		Name          string          `json:"name"`
		Request       json.RawMessage `json:"request"`
		Answer        json.RawMessage `json:"answer"`
		PayloadHex    string          `json:"payloadHex"`
		PayloadValues []float32       `json:"payloadValues"`
	} `json:"messages"`
	Frames struct {
		Valid []struct {
			Name          string         `json:"name"`
			Hex           string         `json:"hex"`
			Header        map[string]any `json:"header"`
			PayloadValues []float32      `json:"payloadValues"`
		} `json:"valid"`
	} `json:"frames"`
}

func readContract(t *testing.T) engineContract {
	t.Helper()
	b, err := os.ReadFile("../../../../docs/contracts/speech/engine.json")
	if err != nil {
		t.Fatal(err)
	}
	var c engineContract
	if err := json.Unmarshal(b, &c); err != nil {
		t.Fatal(err)
	}
	return c
}

func TestTheConstantsAreTheContracts(t *testing.T) {
	c := readContract(t)
	if c.Protocol != Protocol || c.MaxHeaderBytes != MaxHeaderBytes || c.MaxPayloadBytes != MaxPayloadBytes {
		t.Errorf("contract protocol %d, caps %d/%d; Go %d, %d/%d", c.Protocol, c.MaxHeaderBytes, c.MaxPayloadBytes, Protocol, MaxHeaderBytes, MaxPayloadBytes)
	}
}

// The hello and unload requests are byte for byte the contract's frames.
func TestRequestFramesAreTheContracts(t *testing.T) {
	c := readContract(t)
	want := map[string]any{"hello request": helloRequest{Type: "hello"}, "unload request": helloRequest{Type: "unload"}}
	seen := 0
	for _, f := range c.Frames.Valid {
		req, ok := want[f.Name]
		if !ok {
			continue
		}
		seen++
		var buf bytes.Buffer
		if err := writeFrame(&buf, req); err != nil {
			t.Fatal(err)
		}
		if got := hex.EncodeToString(buf.Bytes()); got != f.Hex {
			t.Errorf("%s: %s, want %s", f.Name, got, f.Hex)
		}
	}
	if seen != len(want) {
		t.Fatalf("found %d of the %d request frames in the contract", seen, len(want))
	}
}

// The requests the manager builds are the contract's messages, member for
// member.
func TestRequestsAreTheContractsMessages(t *testing.T) {
	c := readContract(t)
	pk := Pack{Dir: "/data/packs/speech/kokoro-ja/1.0-1939ad2a", Model: "model_quantized.onnx", Female: "jf_alpha.bin", Male: "jm_kumo.bin", Dict: "naist-jdic"}
	jaLoad, err := pk.load(2)
	if err != nil {
		t.Fatal(err)
	}
	zh := Pack{Dir: "/data/packs/speech/kokoro-zh/1.1-zh-6cc0f0d2", Model: "model_quantized.onnx", Female: "zf_001.bin", Male: "zm_010.bin"}
	zhLoad, err := zh.load(2)
	if err != nil {
		t.Fatal(err)
	}
	built := map[string]any{
		"hello": helloRequest{Type: "hello"},
		"load a Japanese model with its dictionary": jaLoad,
		"load a Chinese model (no dictionary)":      zhLoad,
		"njd":                                       njdRequest{Type: "njd", Text: "学校"},
		"synth: the header, then samples x 4 bytes of float32 LE": synthRequest{Type: "synth", Voice: "female", IDs: []int{0, 92, 43, 148, 53, 57, 158, 0}, Speed: 1},
		"unload": helloRequest{Type: "unload"},
	}
	for _, msg := range c.Messages {
		req, ok := built[msg.Name]
		if !ok {
			continue
		}
		delete(built, msg.Name)
		got, _ := json.Marshal(req)
		var g, w any
		_ = json.Unmarshal(got, &g)
		_ = json.Unmarshal(msg.Request, &w)
		if !reflect.DeepEqual(g, w) {
			t.Errorf("%s: %s, want %s", msg.Name, got, msg.Request)
		}
	}
	if len(built) > 0 {
		t.Errorf("messages missing from the contract: %v", built)
	}
}

// Every valid frame of the contract reads as its header and payload.
func TestReadsTheContractsValidFrames(t *testing.T) {
	c := readContract(t)
	for _, f := range c.Frames.Valid {
		raw, err := hex.DecodeString(f.Hex)
		if err != nil {
			t.Fatal(err)
		}
		a, payload, err := readFrame(bytes.NewReader(raw))
		if err != nil {
			t.Errorf("%s: %v", f.Name, err)
			continue
		}
		if a.Type != f.Header["type"] {
			t.Errorf("%s: type %q", f.Name, a.Type)
		}
		if f.PayloadValues != nil {
			got, err := float32s(payload, a.Samples)
			if err != nil || !reflect.DeepEqual(got, f.PayloadValues) {
				t.Errorf("%s: samples %v (%v), want %v", f.Name, got, err, f.PayloadValues)
			}
		}
	}
	// The messages' answers read too, the samples one with its payload.
	for _, msg := range c.Messages {
		var buf bytes.Buffer
		frame(&buf, msg.Answer)
		if msg.PayloadHex != "" {
			p, _ := hex.DecodeString(msg.PayloadHex)
			buf.Write(p)
		}
		a, payload, err := readFrame(&buf)
		if err != nil {
			t.Errorf("%s: %v", msg.Name, err)
			continue
		}
		if msg.PayloadValues != nil {
			if got, err := float32s(payload, a.Samples); err != nil || !reflect.DeepEqual(got, msg.PayloadValues) {
				t.Errorf("%s: %v %v", msg.Name, got, err)
			}
		}
	}
}

// frame writes a raw header as a frame.
func frame(w io.Writer, header []byte) {
	n := len(header)
	w.Write([]byte{byte(n), byte(n >> 8), byte(n >> 16), byte(n >> 24)})
	w.Write(header)
}

// The answer caps (engine.json _answerCap) and the other violations.
func TestReadFrameRefusesWhatBreaksTheProtocol(t *testing.T) {
	big := make([]byte, MaxHeaderBytes)
	copy(big, `{"type":"njd","lines":[]}`)
	for i := len(`{"type":"njd","lines":[]}`); i < len(big); i++ {
		big[i] = ' '
	}
	var exact bytes.Buffer
	frame(&exact, big)
	if a, _, err := readFrame(&exact); err != nil || a.Type != "njd" {
		t.Errorf("a header of exactly 64 KiB: %v %v", a, err)
	}

	cases := map[string][]byte{
		"a header length above 64 KiB": {0x01, 0x00, 0x01, 0x00},
		"a truncated length":           {0x10, 0x00},
		"a truncated header":           {0x10, 0x00, 0x00, 0x00, '{'},
	}
	add := func(name, header string, tail []byte) {
		var b bytes.Buffer
		frame(&b, []byte(header))
		b.Write(tail)
		cases[name] = b.Bytes()
	}
	add("not JSON", `{"type":`, nil)
	add("a JSON array", `[]`, nil)
	add("no type", `{"samples":1}`, nil)
	add("a payload above 32 MiB", `{"type":"samples","samples":8388609,"payload":33554436}`, nil)
	add("a negative payload", `{"type":"samples","payload":-4}`, nil)
	add("a payload that is not a number", `{"type":"samples","payload":"8"}`, nil)
	add("a truncated payload", `{"type":"samples","samples":2,"payload":8}`, []byte{0, 0, 0})
	add("a member of the wrong type", `{"type":"njd","lines":"x"}`, nil)
	for name, raw := range cases {
		if _, _, err := readFrame(bytes.NewReader(raw)); !errors.Is(err, errProtocol) {
			t.Errorf("%s: %v, want a protocol violation", name, err)
		}
	}
	if _, _, err := readFrame(bytes.NewReader(nil)); err != io.EOF {
		t.Errorf("end of input at a frame boundary: %v", err)
	}
	if _, err := float32s(make([]byte, 7), 2); !errors.Is(err, errProtocol) {
		t.Errorf("a payload that is not samples x 4: %v", err)
	}
}

func TestWriteFrameRefusesAnOversizeHeader(t *testing.T) {
	var buf bytes.Buffer
	err := writeFrame(&buf, njdRequest{Type: "njd", Text: strings.Repeat("x", MaxHeaderBytes)})
	if err == nil || buf.Len() != 0 {
		t.Errorf("err %v, wrote %d bytes", err, buf.Len())
	}
}
