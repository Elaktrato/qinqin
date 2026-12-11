//! `njd` against docs/contracts/speech/ja-g2p.json: each case's text (and reading) gives the recorded NJD lines.
//! Needs the unpacked naist-jdic directory of the kokoro-ja pack in QQ_NAIST_JDIC_DIR; skipped without it.

mod common;

use common::{Sidecar, contract, env_dir};
use serde_json::{Value, json};

fn njd(s: &mut Sidecar, text: &str) -> Value {
    let answer = s.ask(&json!({"type": "njd", "text": text}));
    assert_eq!(answer["type"], "njd", "{answer}");
    answer["lines"].clone()
}

#[test]
fn njd_gives_the_contract_lines() {
    let Some(dict) = env_dir("QQ_NAIST_JDIC_DIR") else {
        return;
    };
    let fixture = contract("ja-g2p.json");
    let mut s = Sidecar::start();
    // The dictionary alone, without a model.
    let loaded = s.ask(&json!({"type": "load", "dict": dict}));
    assert_eq!(loaded["type"], "loaded", "{loaded}");
    let cases = fixture["cases"].as_array().unwrap();
    assert!(cases.len() >= 30);
    for c in cases {
        let name = c["name"].as_str().unwrap();
        assert_eq!(njd(&mut s, c["text"].as_str().unwrap()), c["njd"], "{name}");
        if let Some(reading) = c["reading"].as_str() {
            let lines = njd(&mut s, reading);
            if c["path"] == "reading" {
                assert_eq!(lines, c["readingNjd"], "{name}: the reading's NJD");
            }
        }
    }
    // unload drops the dictionary too.
    assert_eq!(s.ask(&json!({"type": "unload"}))["type"], "unloaded");
    assert_eq!(
        s.ask(&json!({"type": "njd", "text": "学校"}))["error"],
        "no_dict"
    );
    assert!(s.finish().success());
}

#[test]
fn njd_answers_every_text_without_failing() {
    let Some(dict) = env_dir("QQ_NAIST_JDIC_DIR") else {
        return;
    };
    let mut s = Sidecar::start();
    assert_eq!(
        s.ask(&json!({"type": "load", "dict": dict}))["type"],
        "loaded"
    );
    // Odd but valid input: symbols only, Latin, emoji, a control character, mixed scripts, the longest text.
    let long = "あ".repeat(341);
    for text in [
        "。",
        "？！",
        "abc def",
        "😀",
        "\u{7}",
        "漢字とひらがなとカタカナとABC123",
        " ",
        long.as_str(),
    ] {
        let answer = s.ask(&json!({"type": "njd", "text": text}));
        assert!(
            answer["type"] == "njd" || answer["error"] == "bad_request",
            "{answer}"
        );
    }
    assert!(s.finish().success());
}
