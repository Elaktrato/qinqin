//! The sidecar protocol against docs/contracts/speech/engine.json, through the built binary.

mod common;

use std::process::Command;

use common::{Sidecar, contract, env_dir, unhex};
use serde_json::{Value, json};

fn hello_is_valid(answer: &Value) {
    assert_eq!(answer["type"], "hello");
    assert_eq!(answer["protocol"], 2);
    assert_eq!(answer["jpreprocess"], "0.17.0");
    // A string when espeak-ng loads, null when it cannot (the server then offers no Piper voice).
    assert!(
        answer["espeak"].is_string() || answer["espeak"].is_null(),
        "{answer}"
    );
    // A string when ONNX Runtime loads, null when it cannot (the server then hides the feature).
    assert!(
        answer["ortVersion"].is_string() || answer["ortVersion"].is_null(),
        "{answer}"
    );
}

#[test]
fn version_prints_the_hello_answer_as_one_line() {
    let out = Command::new(env!("CARGO_BIN_EXE_qinqin-speech"))
        .arg("--version")
        .env_clear()
        .output()
        .unwrap();
    assert!(out.status.success());
    let text = String::from_utf8(out.stdout).unwrap();
    assert_eq!(text.lines().count(), 1, "{text}");
    assert!(text.ends_with('\n'));
    hello_is_valid(&serde_json::from_str(&text).unwrap());
}

#[test]
fn an_unknown_argument_is_a_usage_error() {
    let out = Command::new(env!("CARGO_BIN_EXE_qinqin-speech"))
        .arg("--serve")
        .env_clear()
        .output()
        .unwrap();
    assert_eq!(out.status.code(), Some(2));
    assert!(out.stdout.is_empty());
}

#[test]
fn end_of_input_is_a_clean_exit() {
    let s = Sidecar::start();
    assert!(s.finish().success());
}

#[test]
fn the_valid_request_frames() {
    let engine = contract("engine.json");
    let mut s = Sidecar::start();
    for f in engine["frames"]["valid"].as_array().unwrap() {
        if f["header"]["type"] == "samples" {
            continue; // an answer frame; the framing unit test writes it byte for byte
        }
        s.write(&unhex(f["hex"].as_str().unwrap()));
        let (answer, payload) = s.read().unwrap();
        assert!(payload.is_empty());
        match f["header"]["type"].as_str().unwrap() {
            "hello" => hello_is_valid(&answer),
            "unload" => assert_eq!(answer, json!({"type": "unloaded"})),
            other => panic!("no expectation for {other}"),
        }
    }
    assert!(s.finish().success());
}

#[test]
fn the_invalid_frames() {
    let engine = contract("engine.json");
    for f in engine["frames"]["invalid"].as_array().unwrap() {
        let name = f["name"].as_str().unwrap();
        let mut s = Sidecar::start();
        s.write(&unhex(f["hex"].as_str().unwrap()));
        if f["fatal"] == true {
            // An answer when the contract names an error, none for a truncated frame; then a non-zero exit.
            if let Some(code) = f["error"].as_str() {
                let (answer, _) = s.read().unwrap_or_else(|| panic!("{name}: no answer"));
                assert_eq!(answer["type"], "error", "{name}");
                assert_eq!(answer["error"], code, "{name}");
            }
            let status = s.finish();
            assert!(!status.success(), "{name}: exits non-zero");
        } else {
            let (answer, _) = s.read().unwrap_or_else(|| panic!("{name}: no answer"));
            assert_eq!(answer["type"], "error", "{name}");
            assert_eq!(answer["error"], f["error"], "{name}");
            assert!(answer["message"].is_string(), "{name}");
            // The stream is still in step: the next request is answered.
            hello_is_valid(&s.ask(&json!({"type": "hello"})));
            assert!(s.finish().success(), "{name}: clean exit");
        }
    }
}

#[test]
fn a_header_of_exactly_the_cap_is_read() {
    let mut header = br#"{"type":"hello"}"#.to_vec();
    header.resize(64 * 1024, b' ');
    let mut bytes = (header.len() as u32).to_le_bytes().to_vec();
    bytes.extend(header);
    let mut s = Sidecar::start();
    s.write(&bytes);
    hello_is_valid(&s.read().unwrap().0);
    assert!(s.finish().success());
}

#[test]
fn the_refused_requests_keep_the_sidecar_running() {
    let engine = contract("engine.json");
    let mut s = Sidecar::start();
    for r in engine["requests"]["invalid"].as_array().unwrap() {
        let answer = s.ask(&r["request"]);
        assert_eq!(answer["type"], "error", "{}", r["name"]);
        assert_eq!(answer["error"], r["error"], "{}", r["name"]);
    }
    hello_is_valid(&s.ask(&json!({"type": "hello"})));
    assert!(s.finish().success());
}

#[test]
fn the_messages_that_need_no_files() {
    let engine = contract("engine.json");
    let mut s = Sidecar::start();
    for m in engine["messages"].as_array().unwrap() {
        let kind = m["request"]["type"].as_str().unwrap();
        match kind {
            "hello" => hello_is_valid(&s.ask(&m["request"])),
            "unload" => assert_eq!(s.ask(&m["request"]), m["answer"]),
            "synth" if m["answer"]["type"] == "error" => {
                // "before any load"
                assert_eq!(s.ask(&m["request"]), m["answer"]);
            }
            _ => {} // load, njd and synth need the pack's files: tests/njd.rs and synth_with_a_real_model
        }
    }
    let answer = s.ask(&json!({"type": "njd", "text": "学校"}));
    assert_eq!(answer["error"], "no_dict");
    // A Piper synth before any load.
    let answer = s.ask(&json!({"type": "synth", "ids": [1, 0, 2], "scales": [0.5, 1, 0.333]}));
    assert_eq!(answer["error"], "not_loaded");
    assert!(s.finish().success());
}

/// espeak-ng's clauses, against the contract's phonemize messages, when the system library is there (CI installs
/// Alpine's espeak-ng; without it the answer is no_phonemizer and hello's espeak is null).
#[test]
fn phonemize_reads_clauses_with_espeak() {
    let engine = contract("engine.json");
    let mut s = Sidecar::start();
    let hello = s.ask(&json!({"type": "hello"}));
    for m in engine["messages"].as_array().unwrap() {
        if m["request"]["type"] != "phonemize" {
            continue;
        }
        let answer = s.ask(&m["request"]);
        if hello["espeak"].is_null() {
            assert_eq!(answer["error"], "no_phonemizer", "{answer}");
            continue;
        }
        assert_eq!(answer["type"], "phonemes", "{answer}");
        let got = answer["clauses"].as_array().unwrap();
        let want = m["answer"]["clauses"].as_array().unwrap();
        assert_eq!(got.len(), want.len(), "{answer}");
        for (g, w) in got.iter().zip(want) {
            // The marks and sentence ends are the library's reading of punctuation, the same in every version;
            // the IPA itself may differ by a symbol between espeak-ng versions (ʃtɾ / ʃtr), so only its presence
            // is checked here.
            assert_eq!(g["terminator"], w["terminator"], "{answer}");
            assert_eq!(g["sentence"], w["sentence"], "{answer}");
            assert!(!g["phonemes"].as_str().unwrap().is_empty(), "{answer}");
        }
    }
    if hello["espeak"].is_string() {
        let answer = s.ask(&json!({"type": "phonemize", "voice": "xx-nonexistent", "text": "a"}));
        assert_eq!(answer["error"], "unknown_voice", "{answer}");
    }
    assert!(s.finish().success());
}

/// Loads a real Piper voice: QQ_PIPER_MODEL is a Piper .onnx (single speaker). Skipped without the variable.
#[test]
fn synth_with_a_real_piper_voice() {
    let Some(model) = env_dir("QQ_PIPER_MODEL") else {
        return;
    };
    let mut s = Sidecar::start();
    let loaded = s.ask(&json!({"type": "load", "vits": model, "threads": 2}));
    assert_eq!(loaded["type"], "loaded", "{loaded}");
    // "der Hund" in thorsten's ids (BOS, pads, EOS): any Piper voice of the default id map reads them.
    let ids = json!([
        1, 0, 17, 0, 61, 0, 92, 0, 3, 0, 20, 0, 120, 0, 100, 0, 26, 0, 32, 0, 2
    ]);
    s.send(&json!({"type": "synth", "ids": ids, "scales": [0.5, 1, 0.333]}));
    let (answer, payload) = s.read().unwrap();
    assert_eq!(answer["type"], "samples", "{answer}");
    let n = answer["samples"].as_u64().unwrap() as usize;
    assert!(n > 4410, "a word lasts more than 0.2 s: {n} samples");
    assert_eq!(payload.len(), 4 * n);
    // Slower speech (a larger length scale) is longer.
    let slow = s.ask(&json!({"type": "synth", "ids": ids, "scales": [0, 2, 0]}));
    let fast = s.ask(&json!({"type": "synth", "ids": ids, "scales": [0, 0.5, 0]}));
    assert!(slow["samples"].as_u64().unwrap() > fast["samples"].as_u64().unwrap());
    // A Kokoro synth on a Piper model is refused, and the model stays loaded.
    let wrong = s.ask(&json!({"type": "synth", "voice": "female", "ids": [0, 1, 0], "speed": 1}));
    assert_eq!(wrong["error"], "bad_request");
    assert_eq!(
        s.ask(&json!({"type": "synth", "ids": ids, "scales": [0.5, 1, 0.333]}))["type"],
        "samples"
    );
    assert_eq!(s.ask(&json!({"type": "unload"}))["type"], "unloaded");
    assert!(s.finish().success());
}

#[test]
fn a_load_that_cannot_read_its_files_leaves_nothing_loaded() {
    let mut s = Sidecar::start();
    let missing = "/nonexistent/qinqin-speech-test";
    let answer = s.ask(&json!({"type": "load", "dict": format!("{missing}/naist-jdic")}));
    assert_eq!(answer["error"], "load_failed");
    let answer = s.ask(&json!({"type": "load", "model": format!("{missing}/model.onnx"),
        "voices": {"female": format!("{missing}/f.bin"), "male": format!("{missing}/m.bin")}, "threads": 1}));
    assert_eq!(answer["error"], "load_failed");
    // The message names the file's role, never a path or contents.
    assert!(!answer["message"].as_str().unwrap().contains(missing));
    assert_eq!(
        s.ask(&json!({"type": "njd", "text": "学校"}))["error"],
        "no_dict"
    );
    assert_eq!(
        s.ask(&json!({"type": "synth", "voice": "female", "ids": [0, 1, 0], "speed": 1}))["error"],
        "not_loaded"
    );
    assert!(s.finish().success());
}

#[test]
fn a_voice_file_of_the_wrong_size_is_refused() {
    let dir = std::env::temp_dir().join(format!("qinqin-speech-test-{}", std::process::id()));
    std::fs::create_dir_all(&dir).unwrap();
    let voice = dir.join("short.bin");
    std::fs::write(&voice, vec![0u8; 1024]).unwrap();
    let mut s = Sidecar::start();
    let answer = s.ask(&json!({"type": "load", "model": dir.join("model.onnx"),
        "voices": {"female": voice, "male": voice}, "threads": 1}));
    assert_eq!(answer["error"], "load_failed");
    assert!(answer["message"].as_str().unwrap().contains("female voice"));
    assert!(s.finish().success());
    std::fs::remove_dir_all(&dir).unwrap();
}

/// Loads a real Kokoro model: QQ_KOKORO_DIR holds `model_quantized.onnx` and `voices/` with the pack's two voice
/// files (the first two `.bin` names in order are used as female and male). Skipped without the variable.
#[test]
fn synth_with_a_real_model() {
    let Some(dir) = env_dir("QQ_KOKORO_DIR") else {
        return;
    };
    let model = dir.join("model_quantized.onnx");
    let mut voices: Vec<_> = std::fs::read_dir(dir.join("voices"))
        .unwrap()
        .map(|e| e.unwrap().path())
        .filter(|p| p.extension().is_some_and(|x| x == "bin"))
        .collect();
    voices.sort();
    assert!(
        voices.len() >= 2,
        "QQ_KOKORO_DIR/voices needs two voice files"
    );
    let load = json!({"type": "load", "model": model, "voices": {"female": voices[0], "male": voices[1]}, "threads": 2});

    let mut s = Sidecar::start();
    let hello = s.ask(&json!({"type": "hello"}));
    assert!(
        hello["ortVersion"].is_string(),
        "ONNX Runtime must load for this test: {hello}"
    );

    let loaded = s.ask(&load);
    assert_eq!(loaded["type"], "loaded", "{loaded}");
    assert!(loaded["ms"].is_u64());

    // The contract's synth request: ids of ɡaʔkoː with the pads.
    let ids = json!([0, 92, 43, 148, 53, 57, 158, 0]);
    for voice in ["female", "male"] {
        s.send(&json!({"type": "synth", "voice": voice, "ids": ids, "speed": 1}));
        let (answer, payload) = s.read().unwrap();
        assert_eq!(answer["type"], "samples", "{answer}");
        let n = answer["samples"].as_u64().unwrap() as usize;
        assert!(n > 2400, "a word lasts more than 0.1 s: {n} samples");
        assert_eq!(answer["payload"].as_u64().unwrap() as usize, 4 * n);
        assert_eq!(payload.len(), 4 * n);
        let samples: Vec<f32> = payload
            .as_chunks::<4>()
            .0
            .iter()
            .map(|c| f32::from_le_bytes(*c))
            .collect();
        let non_finite = samples.iter().filter(|x| !x.is_finite()).count();
        assert_eq!(answer["nonFinite"].as_u64().unwrap() as usize, non_finite);
        let finite: Vec<f64> = samples
            .iter()
            .filter(|x| x.is_finite())
            .map(|&x| x as f64)
            .collect();
        let rms = (finite.iter().map(|x| x * x).sum::<f64>() / finite.len() as f64).sqrt();
        assert!(rms >= 1e-4, "{voice}: not silent (rms {rms})");
    }

    // Faster speech is shorter.
    let slow = s.ask(&json!({"type": "synth", "voice": "female", "ids": ids, "speed": 0.5}));
    let fast = s.ask(&json!({"type": "synth", "voice": "female", "ids": ids, "speed": 2}));
    assert!(slow["samples"].as_u64().unwrap() > fast["samples"].as_u64().unwrap());

    // Ids above the model's vocabulary are the model's problem: an answer either way, never a crash.
    let odd =
        s.ask(&json!({"type": "synth", "voice": "female", "ids": [0, 255, 255, 0], "speed": 1}));
    assert!(
        odd["type"] == "samples" || odd["error"] == "synth_failed",
        "{odd}"
    );

    // A second load replaces the first; unload drops it.
    assert_eq!(s.ask(&load)["type"], "loaded");
    assert_eq!(
        s.ask(&json!({"type": "synth", "voice": "male", "ids": ids, "speed": 1}))["type"],
        "samples"
    );
    assert_eq!(
        s.ask(&json!({"type": "unload"})),
        json!({"type": "unloaded"})
    );
    assert_eq!(
        s.ask(&json!({"type": "synth", "voice": "male", "ids": ids, "speed": 1}))["error"],
        "not_loaded"
    );
    assert!(s.finish().success());
}
