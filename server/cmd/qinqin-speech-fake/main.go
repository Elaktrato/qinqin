// Command qinqin-speech-fake is a test-only stand-in for the speech sidecar
// qinqin-speech (docs/contracts/speech/engine.json). It is never built into
// the image: the engine tests build it with `go build`, and the browser
// end-to-end tests point QINQIN_SPEECH_ENGINE at it.
//
// It speaks the protocol as speech-engine/src/protocol.rs does: hello, load
// (absolute paths without .., the files must open and the dictionary's folder
// exist: the server names them /proc/self/fd/N, which opens with the file's
// own mode; a dict-only load loads
// the dictionary alone; a vits load loads a Piper model), njd (canned NJD
// lines, needs the dictionary), phonemize (each clause of the text, cut at
// . ? ! , : ;, read as its lowercase ASCII letters and spaces, so that any
// Piper id map takes it; needs no load), synth (a 220 Hz sine of 0.5 s,
// whatever the ids: 12,000 samples at Kokoro's 24 kHz, or with scales on a
// Piper model 11,025 at 22.05 kHz; api.json's seconds 0.5; needs a model)
// and unload; refused
// requests get the contract's error frames, a stated request payload is
// skipped, and the exit statuses are 0 (end of input), 1 (input ended inside
// a frame) and 2 (a header above 64 KiB, or a stated payload above 32 MiB).
//
// Flags make it misbehave, for the manager's tests. The server starts the
// sidecar without arguments, so the flags may also come from a file next to
// the program as it was called: <argv[0]>.flags, one flag or value per line
// (a test symlinks the fake to a new name and writes that file):
//
//	--version              print the hello line and exit 0
//	--protocol N           say protocol N in hello
//	--no-ort               say ortVersion null in hello (ONNX Runtime did not load)
//	--no-espeak            say espeak null in hello (espeak-ng did not load; phonemize answers no_phonemizer)
//	--version-exit N       exit N on --version without printing
//	--crash-once FILE      on the first synth (FILE absent: create it), exit 3 without answering
//	--hang-once FILE       on the first synth (FILE absent: create it), never answer
//	--hang                 never answer a synth
//	--oversize header|payload  answer synth with a header length above 64 KiB, or a payload above 32 MiB
//	--nan-once             the first synth answers only NaN samples
//	--slow DURATION        wait before answering each synth
//	--ignore-eof           keep running at the end of input (to be killed)
//	--load-fails           answer every load with a load_failed error frame
//	--log FILE             append one JSON line per start (its environment and uid) and per request (its type; a
//	                       load's paths and the files they lead to)
//	--stderr-lines N       write N lines to stderr at start
//	--echo-stderr          write each njd request's text to stderr (a chatty engine; the server must never echo it)
package main

import (
	"bufio"
	"encoding/binary"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"strings"
	"time"
)

const (
	maxHeader  = 64 * 1024
	maxPayload = 32 * 1024 * 1024
	// sineSamples is every synth's length: 0.5 s at 24 kHz (api.json).
	sineSamples = 12000
	// vitsSamples is a Piper synth's length: 0.5 s at 22.05 kHz.
	vitsSamples = 11025
)

var (
	protocol    = flag.Int("protocol", 2, "protocol stated in hello")
	noORT       = flag.Bool("no-ort", false, "ortVersion null in hello")
	noEspeak    = flag.Bool("no-espeak", false, "espeak null in hello")
	version     = flag.Bool("version", false, "print hello and exit")
	versionExit = flag.Int("version-exit", 0, "exit status of --version without output (0: print hello)")
	crashOnce   = flag.String("crash-once", "", "marker file: crash on the first synth")
	hangOnce    = flag.String("hang-once", "", "marker file: hang on the first synth")
	hang        = flag.Bool("hang", false, "never answer a synth")
	oversize    = flag.String("oversize", "", "header or payload: answer synth with an oversize frame")
	nanOnce     = flag.Bool("nan-once", false, "the first synth answers NaN")
	slow        = flag.Duration("slow", 0, "delay before each synth answer")
	ignoreEOF   = flag.Bool("ignore-eof", false, "keep running at end of input")
	loadFails   = flag.Bool("load-fails", false, "refuse every load with load_failed")
	logFile     = flag.String("log", "", "append JSON lines of starts and requests")
	stderrLines = flag.Int("stderr-lines", 0, "lines written to stderr at start")
	echoStderr  = flag.Bool("echo-stderr", false, "write each njd text to stderr")
)

func main() {
	args := os.Args[1:]
	if b, err := os.ReadFile(os.Args[0] + ".flags"); err == nil {
		var file []string
		for _, line := range strings.Split(string(b), "\n") {
			if line != "" {
				file = append(file, line)
			}
		}
		args = append(file, args...)
	}
	if err := flag.CommandLine.Parse(args); err != nil {
		os.Exit(2)
	}
	if *version {
		if *versionExit != 0 {
			os.Exit(*versionExit)
		}
		b, _ := json.Marshal(hello())
		fmt.Println(string(b))
		return
	}
	record(map[string]any{"start": true, "env": os.Environ(), "pid": os.Getpid(), "uid": os.Getuid()})
	for i := 0; i < *stderrLines; i++ {
		fmt.Fprintf(os.Stderr, "qinqin-speech-fake: diagnostic line %d\n", i)
	}
	os.Exit(serve(bufio.NewReader(os.Stdin), bufio.NewWriter(os.Stdout)))
}

func hello() map[string]any {
	var ort any = "1.30.0"
	if *noORT {
		ort = nil
	}
	var espeak any = "1.52.0"
	if *noEspeak {
		espeak = nil
	}
	return map[string]any{"type": "hello", "protocol": *protocol, "ortVersion": ort, "jpreprocess": "0.17.0", "espeak": espeak}
}

// record appends one JSON line to --log.
func record(v map[string]any) {
	if *logFile == "" {
		return
	}
	f, err := os.OpenFile(*logFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer f.Close()
	b, _ := json.Marshal(v)
	_, _ = f.Write(append(b, '\n'))
}

type engine struct {
	model bool
	dict  bool
	vits  bool
	synth int
}

func serve(in *bufio.Reader, out *bufio.Writer) int {
	e := &engine{}
	for {
		var n [4]byte
		got, err := io.ReadFull(in, n[:])
		if got == 0 && errors.Is(err, io.EOF) {
			return atEOF(0)
		}
		if err != nil {
			return atEOF(1)
		}
		size := binary.LittleEndian.Uint32(n[:])
		if size > maxHeader {
			write(out, errFrame("header_too_large", "the header length is above maxHeaderBytes"), nil)
			return 2
		}
		header := make([]byte, size)
		if _, err := io.ReadFull(in, header); err != nil {
			return atEOF(1)
		}
		var req map[string]any
		if json.Unmarshal(header, &req) != nil || req == nil {
			write(out, errFrame("bad_frame", "the header is not a JSON object"), nil)
			continue
		}
		if p, ok := req["payload"]; ok {
			f, isNum := p.(float64)
			switch {
			case !isNum || f < 0 || f != math.Trunc(f):
				write(out, errFrame("bad_frame", "payload is not a length"), nil)
				continue
			case f > maxPayload:
				write(out, errFrame("bad_frame", "a request carries no payload, and this one is above maxPayloadBytes"), nil)
				return 2
			case f > 0:
				if _, err := io.CopyN(io.Discard, in, int64(f)); err != nil {
					return atEOF(1)
				}
				write(out, errFrame("bad_frame", "a request carries no payload"), nil)
				continue
			}
		}
		kind, _ := req["type"].(string)
		record(map[string]any{"request": kind, "load": loadPaths(req)})
		if code := e.handle(kind, req, out); code >= 0 {
			return code
		}
	}
}

// loadPaths is what a load names, for the log (paths only, no text).
func loadPaths(req map[string]any) map[string]any {
	if req["type"] != "load" {
		return nil
	}
	targets := map[string]string{}
	add := func(p any) {
		if s, ok := p.(string); ok {
			if to, err := os.Readlink(s); err == nil {
				targets[s] = to
			}
		}
	}
	add(req["model"])
	add(req["dict"])
	add(req["vits"])
	if v, ok := req["voices"].(map[string]any); ok {
		add(v["female"])
		add(v["male"])
	}
	return map[string]any{"model": req["model"], "voices": req["voices"], "dict": req["dict"], "vits": req["vits"], "threads": req["threads"], "targets": targets}
}

func atEOF(code int) int {
	if *ignoreEOF {
		for {
			time.Sleep(time.Hour)
		}
	}
	return code
}

// handle answers one request; a status ≥ 0 ends the process with it.
func (e *engine) handle(kind string, req map[string]any, out *bufio.Writer) int {
	switch kind {
	case "hello":
		write(out, hello(), nil)
	case "unload":
		e.model, e.dict, e.vits = false, false, false
		write(out, map[string]any{"type": "unloaded"}, nil)
	case "load":
		write(out, e.load(req), nil)
	case "njd":
		text, ok := req["text"].(string)
		if ok && *echoStderr {
			fmt.Fprintf(os.Stderr, "qinqin-speech-fake: njd %s\n", text)
		}
		switch {
		case !ok || len(text) < 1 || len(text) > 1024:
			write(out, errFrame("bad_request", "text must be 1 to 1024 bytes"), nil)
		case !e.dict:
			write(out, errFrame("no_dict", "no dictionary is loaded"), nil)
		default:
			write(out, map[string]any{"type": "njd", "lines": []string{"学校,名詞,一般,*,*,*,*,学校,ガッコウ,ガッコー,0/4,C2,-1"}}, nil)
		}
	case "phonemize":
		write(out, phonemize(req), nil)
	case "synth":
		return e.synthesize(req, out)
	default:
		write(out, errFrame("unknown_type", "type is missing or not a request type"), nil)
	}
	return -1
}

// phonemize answers the fake's clauses: the text cut after each . ? ! , : ;
// and read as its lowercase ASCII letters and spaces.
func phonemize(req map[string]any) map[string]any {
	voice, _ := req["voice"].(string)
	text, ok := req["text"].(string)
	switch {
	case *noEspeak:
		return errFrame("no_phonemizer", "espeak-ng cannot be loaded")
	case len(voice) < 2 || len(voice) > 32 || strings.ContainsAny(voice, "/._ "):
		return errFrame("bad_request", "voice must be an espeak-ng voice name")
	case !ok || len(text) < 1 || len(text) > 1024:
		return errFrame("bad_request", "text must be 1 to 1024 bytes")
	}
	if *echoStderr {
		fmt.Fprintf(os.Stderr, "qinqin-speech-fake: phonemize %s\n", text)
	}
	clauses := []map[string]any{}
	var cur strings.Builder
	flush := func(term string, sentence bool) {
		clauses = append(clauses, map[string]any{"phonemes": strings.TrimSpace(cur.String()), "terminator": term, "sentence": sentence})
		cur.Reset()
	}
	for _, r := range strings.ToLower(text) {
		switch {
		case r >= 'a' && r <= 'z' || r == ' ':
			cur.WriteRune(r)
		case strings.ContainsRune(".?!", r):
			flush(string(r), true)
		case strings.ContainsRune(",:;", r):
			flush(string(r), false)
		}
	}
	if strings.TrimSpace(cur.String()) != "" || len(clauses) == 0 {
		flush("", true)
	}
	return map[string]any{"type": "phonemes", "clauses": clauses}
}

func (e *engine) load(req map[string]any) map[string]any {
	e.model, e.dict, e.vits = false, false, false
	if vits, ok := req["vits"]; ok {
		return e.loadVits(req, vits)
	}
	model, hasModel := req["model"]
	dict, hasDict := req["dict"]
	_, hasVoices := req["voices"]
	_, hasThreads := req["threads"]
	if !hasModel && (hasVoices || hasThreads) {
		return errFrame("bad_request", "voices and threads come with a model")
	}
	if !hasModel && !hasDict {
		return errFrame("bad_request", "load needs a model or a dict")
	}
	var paths []any
	if hasModel {
		voices, ok := req["voices"].(map[string]any)
		if !ok || voices["female"] == nil || voices["male"] == nil {
			return errFrame("bad_request", "voices must be an object with female and male")
		}
		t, ok := req["threads"].(float64)
		if !ok || t < 1 || t > 8 || t != math.Trunc(t) {
			return errFrame("bad_request", "threads must be an integer from 1 to 8")
		}
		paths = append(paths, model, voices["female"], voices["male"])
	}
	if hasDict {
		paths = append(paths, dict)
	}
	for _, p := range paths {
		s, ok := p.(string)
		if !ok {
			return errFrame("bad_request", "a path must be a string")
		}
		if !strings.HasPrefix(s, "/") || strings.Contains(s, "\x00") || containsDotDot(s) {
			return errFrame("path_not_absolute", "a path is not absolute or contains a .. segment")
		}
		// As the engine reads them: a file is opened, the dictionary's
		// folder only searched (its files are opened by name).
		st, err := os.Stat(s)
		if err == nil && !st.IsDir() {
			var f *os.File
			if f, err = os.Open(s); err == nil {
				f.Close()
			}
		}
		if err != nil {
			return errFrame("load_failed", "a file cannot be read")
		}
	}
	if *loadFails {
		return errFrame("load_failed", "the model cannot be loaded")
	}
	e.model, e.dict = hasModel, hasDict
	return map[string]any{"type": "loaded", "ms": 1}
}

// loadVits loads a Piper model: a vits path alone, with threads.
func (e *engine) loadVits(req map[string]any, vits any) map[string]any {
	_, hasModel := req["model"]
	_, hasVoices := req["voices"]
	_, hasDict := req["dict"]
	if hasModel || hasVoices || hasDict {
		return errFrame("bad_request", "vits comes alone, without model, voices or dict")
	}
	t, ok := req["threads"].(float64)
	if !ok || t < 1 || t > 8 || t != math.Trunc(t) {
		return errFrame("bad_request", "threads must be an integer from 1 to 8")
	}
	s, ok := vits.(string)
	if !ok {
		return errFrame("bad_request", "vits must be a string")
	}
	if !strings.HasPrefix(s, "/") || strings.Contains(s, "\x00") || containsDotDot(s) {
		return errFrame("path_not_absolute", "the vits path is not absolute or contains a .. segment")
	}
	f, err := os.Open(s)
	if err != nil {
		return errFrame("load_failed", "the model cannot be read")
	}
	f.Close()
	if *loadFails {
		return errFrame("load_failed", "the model cannot be loaded")
	}
	e.vits = true
	return map[string]any{"type": "loaded", "ms": 1}
}

func containsDotDot(p string) bool {
	for _, seg := range strings.Split(p, "/") {
		if seg == ".." {
			return true
		}
	}
	return false
}

// once reports whether the marker file was absent (and creates it).
func once(marker string) bool {
	if marker == "" {
		return false
	}
	f, err := os.OpenFile(marker, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return false
	}
	f.Close()
	return true
}

func (e *engine) synthesize(req map[string]any, out *bufio.Writer) int {
	voice, _ := req["voice"].(string)
	ids, _ := req["ids"].([]any)
	speed, _ := req["speed"].(float64)
	n, rate := sineSamples, 24000.0
	if scales, ok := req["scales"].([]any); ok {
		n, rate = vitsSamples, 22050
		switch {
		case len(scales) != 3 || len(ids) < 2 || len(ids) > 2048:
			write(out, errFrame("bad_request", "ids or scales out of range"), nil)
			return -1
		case e.model:
			write(out, errFrame("bad_request", "a Kokoro model takes a voice and speed, not scales"), nil)
			return -1
		case !e.vits:
			write(out, errFrame("not_loaded", "no model is loaded"), nil)
			return -1
		}
		return e.answerSynth(n, rate, out)
	}
	switch {
	case e.vits:
		write(out, errFrame("bad_request", "a Piper model takes scales, not a voice and speed"), nil)
		return -1
	case voice != "female" && voice != "male":
		write(out, errFrame("unknown_voice", "voice must be female or male"), nil)
		return -1
	case len(ids) < 2 || len(ids) > 512 || speed < 0.5 || speed > 2:
		write(out, errFrame("bad_request", "ids or speed out of range"), nil)
		return -1
	case !e.model:
		write(out, errFrame("not_loaded", "no model is loaded"), nil)
		return -1
	}
	return e.answerSynth(n, rate, out)
}

// answerSynth answers a synth with n samples of the sine at rate (or
// misbehaves as the flags say).
func (e *engine) answerSynth(n int, rate float64, out *bufio.Writer) int {
	e.synth++
	if once(*crashOnce) {
		return 3
	}
	if *hang || once(*hangOnce) {
		for {
			time.Sleep(time.Hour)
		}
	}
	time.Sleep(*slow)
	switch *oversize {
	case "header":
		var n [4]byte
		binary.LittleEndian.PutUint32(n[:], maxHeader+1)
		_, _ = out.Write(n[:])
		_, _ = out.Write(make([]byte, 64))
		out.Flush()
		return -1
	case "payload":
		write(out, map[string]any{"type": "samples", "samples": maxPayload/4 + 1, "nonFinite": 0, "payload": maxPayload + 4}, nil)
		return -1
	}
	// api.json speak: "seconds 0.5 is the fake engine's sine", so every
	// clip is 0.5 s, whatever the ids (nothing in it is silent enough to
	// trim).
	samples := make([]float32, n)
	nonFinite := 0
	for i := range samples {
		if *nanOnce && e.synth == 1 {
			samples[i] = float32(math.NaN())
			nonFinite++
			continue
		}
		samples[i] = float32(0.5 * math.Sin(2*math.Pi*220*float64(i)/rate))
	}
	payload := make([]byte, 4*n)
	for i, s := range samples {
		binary.LittleEndian.PutUint32(payload[i*4:], math.Float32bits(s))
	}
	write(out, map[string]any{"type": "samples", "samples": n, "nonFinite": nonFinite, "payload": len(payload)}, payload)
	return -1
}

func errFrame(code, message string) map[string]any {
	return map[string]any{"type": "error", "error": code, "message": message}
}

func write(out *bufio.Writer, header map[string]any, payload []byte) {
	b, _ := json.Marshal(header)
	var n [4]byte
	binary.LittleEndian.PutUint32(n[:], uint32(len(b)))
	_, _ = out.Write(n[:])
	_, _ = out.Write(b)
	_, _ = out.Write(payload)
	out.Flush()
}
