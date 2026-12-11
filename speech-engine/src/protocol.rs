//! The sidecar protocol (docs/contracts/speech/engine.json): frames, requests and answers.
//!
//! A frame is a u32 little-endian length n, n bytes of a UTF-8 JSON object (the header) and, when the header states
//! `payload` p > 0, p bytes of binary payload. Requests never carry a payload; only the `samples` answer does.

use std::io::{self, Read, Write};
use std::path::PathBuf;

use serde::Serialize;
use serde_json::{Map, Value};

pub const PROTOCOL: u32 = 1;
pub const MAX_HEADER_BYTES: usize = 64 * 1024;
pub const MAX_PAYLOAD_BYTES: usize = 32 * 1024 * 1024;
pub const JPREPROCESS_VERSION: &str = "0.17.0";

pub const THREADS: std::ops::RangeInclusive<u64> = 1..=8;
pub const IDS_LEN: std::ops::RangeInclusive<usize> = 2..=512;
pub const MAX_ID: u64 = 255;
pub const SPEED: std::ops::RangeInclusive<f64> = 0.5..=2.0;
pub const TEXT_BYTES: std::ops::RangeInclusive<usize> = 1..=1024;

/// The error codes of engine.json `errorCodes`.
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum Code {
    BadFrame,
    HeaderTooLarge,
    UnknownType,
    BadRequest,
    PathNotAbsolute,
    LoadFailed,
    NotLoaded,
    NoDict,
    UnknownVoice,
    SynthFailed,
}

impl Code {
    pub fn as_str(self) -> &'static str {
        match self {
            Code::BadFrame => "bad_frame",
            Code::HeaderTooLarge => "header_too_large",
            Code::UnknownType => "unknown_type",
            Code::BadRequest => "bad_request",
            Code::PathNotAbsolute => "path_not_absolute",
            Code::LoadFailed => "load_failed",
            Code::NotLoaded => "not_loaded",
            Code::NoDict => "no_dict",
            Code::UnknownVoice => "unknown_voice",
            Code::SynthFailed => "synth_failed",
        }
    }
}

/// An error answer: a code and a short message that never quotes file contents or the request's text.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Failure {
    pub code: Code,
    pub message: String,
}

impl Failure {
    pub fn new(code: Code, message: impl Into<String>) -> Self {
        Failure {
            code,
            message: message.into(),
        }
    }
}

/// An answer header (the `samples` payload is written after it by [`write_frame`]).
#[derive(Debug, Serialize)]
#[serde(
    tag = "type",
    rename_all = "lowercase",
    rename_all_fields = "camelCase"
)]
pub enum Answer {
    Hello {
        protocol: u32,
        ort_version: Option<String>,
        jpreprocess: &'static str,
    },
    Loaded {
        ms: u64,
    },
    Njd {
        lines: Vec<String>,
    },
    Samples {
        samples: usize,
        non_finite: usize,
        payload: usize,
    },
    Unloaded,
    Error {
        error: &'static str,
        message: String,
    },
}

impl From<Failure> for Answer {
    fn from(f: Failure) -> Self {
        Answer::Error {
            error: f.code.as_str(),
            message: f.message,
        }
    }
}

/// The voices of a loaded model, by role.
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum Voice {
    Female,
    Male,
}

#[derive(Debug, Clone, PartialEq)]
pub struct ModelFiles {
    pub model: PathBuf,
    pub female: PathBuf,
    pub male: PathBuf,
    pub threads: usize,
}

#[derive(Debug, Clone, PartialEq)]
pub enum Request {
    Hello,
    /// At least one of `model` and `dict`; a load with only `dict` loads the dictionary alone (for `njd`).
    Load {
        model: Option<ModelFiles>,
        dict: Option<PathBuf>,
    },
    Njd {
        text: String,
    },
    Synth {
        voice: Voice,
        ids: Vec<i64>,
        speed: f32,
    },
    Unload,
}

/// What one read from the input gives.
#[derive(Debug, PartialEq, Eq)]
pub enum Incoming {
    /// The input ended cleanly at a frame boundary.
    Eof,
    /// The input ended inside a frame: the stream is lost.
    Truncated,
    /// A header length above [`MAX_HEADER_BYTES`]: the stream cannot be resynchronised.
    TooLarge,
    /// A complete header (not yet parsed).
    Header(Vec<u8>),
}

/// Reads as many bytes as fit into `buf`; returns how many (fewer only at end of input).
fn read_full(r: &mut impl Read, buf: &mut [u8]) -> io::Result<usize> {
    let mut got = 0;
    while got < buf.len() {
        match r.read(&mut buf[got..]) {
            Ok(0) => break,
            Ok(n) => got += n,
            Err(e) if e.kind() == io::ErrorKind::Interrupted => {}
            Err(e) => return Err(e),
        }
    }
    Ok(got)
}

/// Reads the next frame's header.
pub fn read_header(r: &mut impl Read) -> io::Result<Incoming> {
    let mut len = [0u8; 4];
    match read_full(r, &mut len)? {
        0 => return Ok(Incoming::Eof),
        4 => {}
        _ => return Ok(Incoming::Truncated),
    }
    let n = u32::from_le_bytes(len) as usize;
    if n > MAX_HEADER_BYTES {
        return Ok(Incoming::TooLarge);
    }
    let mut header = vec![0u8; n];
    if read_full(r, &mut header)? < n {
        return Ok(Incoming::Truncated);
    }
    Ok(Incoming::Header(header))
}

/// Reads and drops `n` payload bytes; false when the input ends first.
pub fn skip_payload(r: &mut impl Read, n: usize) -> io::Result<bool> {
    let copied = io::copy(&mut r.take(n as u64), &mut io::sink())?;
    Ok(copied == n as u64)
}

/// What the header of one request frame says.
#[derive(Debug, PartialEq)]
pub enum Parsed {
    Request(Request),
    /// Answer with the failure and read on; when `skip` > 0, first drop that many stated payload bytes.
    Refused {
        failure: Failure,
        skip: usize,
    },
    /// A stated payload above [`MAX_PAYLOAD_BYTES`]: answer bad_frame, then stop (the stream is lost).
    Fatal(Failure),
}

/// Parses one request header.
pub fn parse_request(header: &[u8]) -> Parsed {
    let object = match serde_json::from_slice::<Value>(header) {
        Ok(Value::Object(o)) => o,
        _ => {
            return Parsed::Refused {
                failure: Failure::new(Code::BadFrame, "the header is not a JSON object"),
                skip: 0,
            };
        }
    };
    if let Some(p) = object.get("payload") {
        match p.as_u64() {
            Some(0) => {}
            Some(n) if n as usize <= MAX_PAYLOAD_BYTES => {
                return Parsed::Refused {
                    failure: Failure::new(Code::BadFrame, "a request carries no payload"),
                    skip: n as usize,
                };
            }
            Some(_) => {
                return Parsed::Fatal(Failure::new(
                    Code::BadFrame,
                    "a request carries no payload, and this one is above maxPayloadBytes",
                ));
            }
            None => {
                return Parsed::Refused {
                    failure: Failure::new(Code::BadFrame, "payload is not a length"),
                    skip: 0,
                };
            }
        }
    }
    match request(&object) {
        Ok(r) => Parsed::Request(r),
        Err(failure) => Parsed::Refused { failure, skip: 0 },
    }
}

fn bad(message: impl Into<String>) -> Failure {
    Failure::new(Code::BadRequest, message)
}

fn request(o: &Map<String, Value>) -> Result<Request, Failure> {
    let kind = o.get("type").and_then(Value::as_str).unwrap_or("");
    match kind {
        "hello" => Ok(Request::Hello),
        "unload" => Ok(Request::Unload),
        "load" => load(o),
        "njd" => {
            let text = o
                .get("text")
                .and_then(Value::as_str)
                .ok_or_else(|| bad("text must be a string"))?;
            if !TEXT_BYTES.contains(&text.len()) {
                return Err(bad("text must be 1 to 1024 bytes"));
            }
            Ok(Request::Njd {
                text: text.to_owned(),
            })
        }
        "synth" => synth(o),
        _ => Err(Failure::new(
            Code::UnknownType,
            "type is missing or not a request type",
        )),
    }
}

fn path_member(o: &Map<String, Value>, key: &str, what: &str) -> Result<Option<String>, Failure> {
    match o.get(key) {
        None => Ok(None),
        Some(Value::String(s)) => Ok(Some(s.clone())),
        Some(_) => Err(bad(format!("{what} must be a string"))),
    }
}

/// An absolute path without a `..` segment (and without a NUL byte, which no file name holds).
fn checked_path(p: String, what: &str) -> Result<PathBuf, Failure> {
    if !p.starts_with('/') || p.split('/').any(|s| s == "..") || p.contains('\0') {
        return Err(Failure::new(
            Code::PathNotAbsolute,
            format!("the {what} path is not absolute or contains a .. segment"),
        ));
    }
    Ok(PathBuf::from(p))
}

fn load(o: &Map<String, Value>) -> Result<Request, Failure> {
    let model = path_member(o, "model", "model")?;
    let dict = path_member(o, "dict", "dict")?;
    let voices = o.get("voices");
    let threads = o.get("threads");
    let model = match model {
        Some(model) => {
            let voices = voices
                .and_then(Value::as_object)
                .ok_or_else(|| bad("voices must be an object with female and male"))?;
            let female = path_member(voices, "female", "voices.female")?
                .ok_or_else(|| bad("voices.female is missing"))?;
            let male = path_member(voices, "male", "voices.male")?
                .ok_or_else(|| bad("voices.male is missing"))?;
            let threads = threads
                .and_then(Value::as_u64)
                .filter(|t| THREADS.contains(t))
                .ok_or_else(|| bad("threads must be an integer from 1 to 8"))?;
            Some((model, female, male, threads as usize))
        }
        None => {
            if voices.is_some() || threads.is_some() {
                return Err(bad("voices and threads come with a model"));
            }
            if dict.is_none() {
                return Err(bad("load needs a model or a dict"));
            }
            None
        }
    };
    let model = match model {
        Some((model, female, male, threads)) => Some(ModelFiles {
            model: checked_path(model, "model")?,
            female: checked_path(female, "female voice")?,
            male: checked_path(male, "male voice")?,
            threads,
        }),
        None => None,
    };
    let dict = match dict {
        Some(d) => Some(checked_path(d, "dictionary")?),
        None => None,
    };
    Ok(Request::Load { model, dict })
}

fn synth(o: &Map<String, Value>) -> Result<Request, Failure> {
    let voice = match o.get("voice") {
        Some(Value::String(v)) if v == "female" => Voice::Female,
        Some(Value::String(v)) if v == "male" => Voice::Male,
        Some(Value::String(_)) => {
            return Err(Failure::new(
                Code::UnknownVoice,
                "voice must be female or male",
            ));
        }
        _ => return Err(bad("voice must be a string")),
    };
    let ids = o
        .get("ids")
        .and_then(Value::as_array)
        .ok_or_else(|| bad("ids must be an array"))?;
    if !IDS_LEN.contains(&ids.len()) {
        return Err(bad("ids must hold 2 to 512 ids"));
    }
    let ids = ids
        .iter()
        .map(|v| {
            v.as_u64()
                .filter(|&id| id <= MAX_ID)
                .map(|id| id as i64)
                .ok_or_else(|| bad("every id must be an integer from 0 to 255"))
        })
        .collect::<Result<Vec<_>, _>>()?;
    let speed = o
        .get("speed")
        .and_then(Value::as_f64)
        .filter(|s| SPEED.contains(s))
        .ok_or_else(|| bad("speed must be a number from 0.5 to 2"))?;
    Ok(Request::Synth {
        voice,
        ids,
        speed: speed as f32,
    })
}

/// Writes one answer frame: the header and, for `samples`, the samples as float32 little-endian.
/// A header that would exceed [`MAX_HEADER_BYTES`] becomes a bad_request error frame.
pub fn write_frame(w: &mut impl Write, answer: &Answer, samples: &[f32]) -> io::Result<()> {
    let mut header = serde_json::to_vec(answer).map_err(io::Error::other)?;
    let mut samples = samples;
    if header.len() > MAX_HEADER_BYTES {
        let refusal = Answer::from(bad("the answer would exceed maxHeaderBytes"));
        header = serde_json::to_vec(&refusal).map_err(io::Error::other)?;
        samples = &[];
    }
    w.write_all(&(header.len() as u32).to_le_bytes())?;
    w.write_all(&header)?;
    if !samples.is_empty() {
        let mut payload = Vec::with_capacity(samples.len() * 4);
        for s in samples {
            payload.extend_from_slice(&s.to_le_bytes());
        }
        w.write_all(&payload)?;
    }
    w.flush()
}

#[cfg(test)]
mod tests {
    use super::*;

    fn refused(header: &str) -> Code {
        match parse_request(header.as_bytes()) {
            Parsed::Refused { failure, .. } => failure.code,
            other => panic!("not refused: {other:?}"),
        }
    }

    #[test]
    fn reads_a_header_then_eof() {
        let mut input: &[u8] = b"\x02\x00\x00\x00{}";
        assert_eq!(
            read_header(&mut input).unwrap(),
            Incoming::Header(b"{}".to_vec())
        );
        assert_eq!(read_header(&mut input).unwrap(), Incoming::Eof);
    }

    #[test]
    fn a_short_length_or_header_is_truncated() {
        let mut input: &[u8] = b"\x02\x00";
        assert_eq!(read_header(&mut input).unwrap(), Incoming::Truncated);
        let mut input: &[u8] = b"\x05\x00\x00\x00{}";
        assert_eq!(read_header(&mut input).unwrap(), Incoming::Truncated);
    }

    #[test]
    fn the_header_cap_is_inclusive() {
        let mut ok = (MAX_HEADER_BYTES as u32).to_le_bytes().to_vec();
        ok.extend(vec![b' '; MAX_HEADER_BYTES]);
        assert!(matches!(
            read_header(&mut ok.as_slice()).unwrap(),
            Incoming::Header(_)
        ));
        let over = ((MAX_HEADER_BYTES + 1) as u32).to_le_bytes();
        assert_eq!(
            read_header(&mut over.as_slice()).unwrap(),
            Incoming::TooLarge
        );
    }

    #[test]
    fn payload_handling() {
        assert!(matches!(
            parse_request(br#"{"type":"hello","payload":0}"#),
            Parsed::Request(Request::Hello)
        ));
        assert!(matches!(
            parse_request(br#"{"type":"hello","payload":4}"#),
            Parsed::Refused { skip: 4, .. }
        ));
        let over = format!(r#"{{"type":"hello","payload":{}}}"#, MAX_PAYLOAD_BYTES + 1);
        assert!(matches!(parse_request(over.as_bytes()), Parsed::Fatal(_)));
        assert_eq!(refused(r#"{"type":"hello","payload":"4"}"#), Code::BadFrame);
    }

    #[test]
    fn load_shapes() {
        let full = r#"{"type":"load","model":"/p/m.onnx","voices":{"female":"/p/f.bin","male":"/p/m.bin"},"dict":"/p/d","threads":2}"#;
        match parse_request(full.as_bytes()) {
            Parsed::Request(Request::Load {
                model: Some(m),
                dict: Some(d),
            }) => {
                assert_eq!(m.threads, 2);
                assert_eq!(d, PathBuf::from("/p/d"));
            }
            other => panic!("{other:?}"),
        }
        assert!(matches!(
            parse_request(br#"{"type":"load","dict":"/p/d"}"#),
            Parsed::Request(Request::Load {
                model: None,
                dict: Some(_)
            })
        ));
        assert_eq!(refused(r#"{"type":"load"}"#), Code::BadRequest);
        assert_eq!(
            refused(r#"{"type":"load","dict":"/p/d","threads":2}"#),
            Code::BadRequest
        );
        assert_eq!(
            refused(
                r#"{"type":"load","model":"/m","voices":{"female":"/f","male":"/m"},"threads":9}"#
            ),
            Code::BadRequest
        );
        assert_eq!(
            refused(r#"{"type":"load","model":"/m","voices":{"female":"/f"},"threads":2}"#),
            Code::BadRequest
        );
        assert_eq!(
            refused(
                r#"{"type":"load","model":"/m","voices":{"female":"f.bin","male":"/m"},"threads":2}"#
            ),
            Code::PathNotAbsolute
        );
        assert_eq!(
            refused(r#"{"type":"load","dict":"/a/../b"}"#),
            Code::PathNotAbsolute
        );
        assert_eq!(
            refused(r#"{"type":"load","dict":"/a/.."}"#),
            Code::PathNotAbsolute
        );
    }

    #[test]
    fn synth_ranges() {
        let ok = |s: &str| {
            matches!(
                parse_request(s.as_bytes()),
                Parsed::Request(Request::Synth { .. })
            )
        };
        assert!(ok(
            r#"{"type":"synth","voice":"male","ids":[0,255],"speed":0.5}"#
        ));
        assert!(ok(
            r#"{"type":"synth","voice":"male","ids":[0,0],"speed":2}"#
        ));
        let long: Vec<String> = (0..512).map(|_| "0".to_string()).collect();
        assert!(ok(&format!(
            r#"{{"type":"synth","voice":"male","ids":[{}],"speed":1}}"#,
            long.join(",")
        )));
        assert_eq!(
            refused(&format!(
                r#"{{"type":"synth","voice":"male","ids":[0,{}],"speed":1}}"#,
                long.join(",")
            )),
            Code::BadRequest
        );
        assert_eq!(
            refused(r#"{"type":"synth","voice":"male","ids":[0,1.5],"speed":1}"#),
            Code::BadRequest
        );
        assert_eq!(
            refused(r#"{"type":"synth","voice":"male","ids":[0,-1],"speed":1}"#),
            Code::BadRequest
        );
        assert_eq!(
            refused(r#"{"type":"synth","voice":"male","ids":[0,1],"speed":2.01}"#),
            Code::BadRequest
        );
        assert_eq!(
            refused(r#"{"type":"synth","voice":1,"ids":[0,1],"speed":1}"#),
            Code::BadRequest
        );
    }

    #[test]
    fn njd_text_bytes() {
        let t = "あ".repeat(341); // 1023 bytes
        assert!(matches!(
            parse_request(format!(r#"{{"type":"njd","text":"{t}"}}"#).as_bytes()),
            Parsed::Request(Request::Njd { .. })
        ));
        let t = "あ".repeat(342); // 1026 bytes
        assert_eq!(
            refused(&format!(r#"{{"type":"njd","text":"{t}"}}"#)),
            Code::BadRequest
        );
    }

    #[test]
    fn answers_serialise_as_the_contract_says() {
        let s = |a: &Answer| serde_json::to_string(a).unwrap();
        assert_eq!(
            s(&Answer::Hello {
                protocol: 1,
                ort_version: Some("1.30.0".into()),
                jpreprocess: JPREPROCESS_VERSION
            }),
            r#"{"type":"hello","protocol":1,"ortVersion":"1.30.0","jpreprocess":"0.17.0"}"#
        );
        assert_eq!(
            s(&Answer::Samples {
                samples: 2,
                non_finite: 0,
                payload: 8
            }),
            r#"{"type":"samples","samples":2,"nonFinite":0,"payload":8}"#
        );
        assert_eq!(s(&Answer::Unloaded), r#"{"type":"unloaded"}"#);
        assert_eq!(
            s(&Failure::new(Code::NotLoaded, "no model is loaded").into()),
            r#"{"type":"error","error":"not_loaded","message":"no model is loaded"}"#
        );
    }

    #[test]
    fn writes_the_samples_frame_of_the_contract() {
        let mut out = Vec::new();
        let answer = Answer::Samples {
            samples: 2,
            non_finite: 0,
            payload: 8,
        };
        write_frame(&mut out, &answer, &[0.5, -0.25]).unwrap();
        let hex: String = out.iter().map(|b| format!("{b:02x}")).collect();
        assert_eq!(
            hex,
            "380000007b2274797065223a2273616d706c6573222c2273616d706c6573223a322c226e6f6e46696e697465223a302c227061796c6f6164223a387d0000003f000080be"
        );
    }

    #[test]
    fn an_oversize_answer_header_becomes_an_error() {
        let mut out = Vec::new();
        let lines = vec!["x".repeat(MAX_HEADER_BYTES)];
        write_frame(&mut out, &Answer::Njd { lines }, &[]).unwrap();
        let n = u32::from_le_bytes(out[..4].try_into().unwrap()) as usize;
        let v: Value = serde_json::from_slice(&out[4..4 + n]).unwrap();
        assert_eq!(v["error"], "bad_request");
    }
}
