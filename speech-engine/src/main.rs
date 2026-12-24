//! qinqin-speech: the speech sidecar of the qinqin server (docs/contracts/speech/engine.json).
//!
//!   qinqin-speech --version   prints the hello answer as one JSON line and exits 0
//!   qinqin-speech             serves request frames on stdin, answer frames on stdout, until end of input
//!
//! It opens no socket, reads no environment variable except ORT_DYLIB_PATH, takes only absolute paths and holds one
//! model (and one dictionary) at a time. espeak-ng (for the Piper voices' phonemes) is the system library, loaded by
//! its soname on first need. Every bad input gets an error frame; the stream ends only on end of input
//! (exit 0), a truncated frame (exit 1, no answer) or a frame it cannot resynchronise after (an error frame, exit 2).

mod espeak;
mod njd;
mod protocol;
mod synth;

use std::io::{self, BufReader, BufWriter, Write};
use std::process::ExitCode;
use std::time::Instant;

use protocol::{
    Answer, Code, Failure, Incoming, JPREPROCESS_VERSION, MAX_PAYLOAD_BYTES, PROTOCOL, Parsed,
    Request,
};

/// The loaded model: a Kokoro model with its voices, or a Piper voice.
enum Loaded {
    Kokoro(synth::Model),
    Vits(synth::VitsModel),
}

#[derive(Default)]
struct Engine {
    /// ONNX Runtime, loaded on first need (hello or a model load); an error is kept and reported again.
    runtime: Option<Result<synth::Runtime, String>>,
    /// espeak-ng, loaded on first need (hello or a phonemize); an error is kept and reported again.
    espeak: Option<Result<espeak::Espeak, String>>,
    model: Option<Loaded>,
    njd: Option<njd::Njd>,
}

impl Engine {
    fn runtime(&mut self) -> &Result<synth::Runtime, String> {
        self.runtime.get_or_insert_with(|| {
            let r = synth::Runtime::load(&synth::dylib_path());
            if let Err(e) = &r {
                eprintln!("qinqin-speech: onnxruntime: {e}");
            }
            r
        })
    }

    fn espeak(&mut self) -> &mut Result<espeak::Espeak, String> {
        self.espeak.get_or_insert_with(|| {
            let r = espeak::Espeak::load();
            if let Err(e) = &r {
                eprintln!("qinqin-speech: espeak-ng: {e}");
            }
            r
        })
    }

    fn hello(&mut self) -> Answer {
        Answer::Hello {
            protocol: PROTOCOL,
            ort_version: self.runtime().as_ref().ok().map(|r| r.version.clone()),
            jpreprocess: JPREPROCESS_VERSION,
            espeak: self.espeak().as_ref().ok().map(|e| e.version.clone()),
        }
    }

    fn ort(&mut self) -> Result<&synth::Runtime, Failure> {
        self.runtime()
            .as_ref()
            .map_err(|_| Failure::new(Code::LoadFailed, "onnxruntime cannot be loaded"))
    }

    fn samples(out: synth::Samples) -> Result<(Answer, Vec<f32>), Failure> {
        let payload = out.samples.len() * 4;
        if payload > MAX_PAYLOAD_BYTES {
            return Err(Failure::new(
                Code::SynthFailed,
                "the samples would exceed maxPayloadBytes",
            ));
        }
        let answer = Answer::Samples {
            samples: out.samples.len(),
            non_finite: out.non_finite,
            payload,
        };
        Ok((answer, out.samples))
    }

    /// Handles one request: the answer and, for `samples`, the samples.
    fn handle(&mut self, request: Request) -> (Answer, Vec<f32>) {
        match self.answer(request) {
            Ok(a) => a,
            Err(f) => (f.into(), Vec::new()),
        }
    }

    fn answer(&mut self, request: Request) -> Result<(Answer, Vec<f32>), Failure> {
        match request {
            Request::Hello => Ok((self.hello(), Vec::new())),
            Request::Unload => {
                self.model = None;
                self.njd = None;
                Ok((Answer::Unloaded, Vec::new()))
            }
            Request::Load { model, dict } => {
                // A second load replaces the first: drop it before loading, so two models never share the memory.
                // A failed load leaves nothing loaded.
                self.model = None;
                self.njd = None;
                let start = Instant::now();
                let njd = dict.as_deref().map(njd::Njd::load).transpose()?;
                let model = match &model {
                    Some(files) => Some(Loaded::Kokoro(synth::Model::load(self.ort()?, files)?)),
                    None => None,
                };
                self.model = model;
                self.njd = njd;
                let ms = start.elapsed().as_millis() as u64;
                Ok((Answer::Loaded { ms }, Vec::new()))
            }
            Request::Njd { text } => {
                let njd = self
                    .njd
                    .as_ref()
                    .ok_or_else(|| Failure::new(Code::NoDict, "no dictionary is loaded"))?;
                Ok((
                    Answer::Njd {
                        lines: njd.lines(&text)?,
                    },
                    Vec::new(),
                ))
            }
            Request::LoadVits(files) => {
                self.model = None;
                self.njd = None;
                let start = Instant::now();
                let model = synth::VitsModel::load(self.ort()?, &files)?;
                self.model = Some(Loaded::Vits(model));
                let ms = start.elapsed().as_millis() as u64;
                Ok((Answer::Loaded { ms }, Vec::new()))
            }
            Request::Phonemize { voice, text } => {
                let espeak = self
                    .espeak()
                    .as_mut()
                    .map_err(|_| Failure::new(Code::NoPhonemizer, "espeak-ng cannot be loaded"))?;
                let clauses = espeak.phonemize(&voice, &text)?;
                Ok((Answer::Phonemes { clauses }, Vec::new()))
            }
            Request::Synth { voice, ids, speed } => match self.model.as_mut() {
                None => Err(Failure::new(Code::NotLoaded, "no model is loaded")),
                Some(Loaded::Kokoro(model)) => Self::samples(model.synth(voice, &ids, speed)?),
                Some(Loaded::Vits(_)) => Err(Failure::new(
                    Code::BadRequest,
                    "a Piper model takes scales, not a voice and speed",
                )),
            },
            Request::SynthVits { ids, scales } => match self.model.as_mut() {
                None => Err(Failure::new(Code::NotLoaded, "no model is loaded")),
                Some(Loaded::Vits(model)) => Self::samples(model.synth(&ids, scales)?),
                Some(Loaded::Kokoro(_)) => Err(Failure::new(
                    Code::BadRequest,
                    "a Kokoro model takes a voice and speed, not scales",
                )),
            },
        }
    }
}

fn serve() -> io::Result<ExitCode> {
    let mut input = BufReader::new(io::stdin().lock());
    let mut output = BufWriter::new(io::stdout().lock());
    let mut engine = Engine::default();
    loop {
        let header = match protocol::read_header(&mut input)? {
            Incoming::Eof => return Ok(ExitCode::SUCCESS),
            Incoming::Truncated => {
                eprintln!("qinqin-speech: the input ended inside a frame");
                return Ok(ExitCode::from(1));
            }
            Incoming::TooLarge => {
                let f = Failure::new(
                    Code::HeaderTooLarge,
                    "the header length is above maxHeaderBytes",
                );
                protocol::write_frame(&mut output, &f.into(), &[])?;
                return Ok(ExitCode::from(2));
            }
            Incoming::Header(h) => h,
        };
        match protocol::parse_request(&header) {
            Parsed::Request(r) => {
                let (answer, samples) = engine.handle(r);
                protocol::write_frame(&mut output, &answer, &samples)?;
            }
            Parsed::Refused { failure, skip } => {
                if skip > 0 && !protocol::skip_payload(&mut input, skip)? {
                    eprintln!("qinqin-speech: the input ended inside a frame");
                    return Ok(ExitCode::from(1));
                }
                protocol::write_frame(&mut output, &failure.into(), &[])?;
            }
            Parsed::Fatal(failure) => {
                protocol::write_frame(&mut output, &failure.into(), &[])?;
                return Ok(ExitCode::from(2));
            }
        }
    }
}

fn main() -> ExitCode {
    let args: Vec<String> = std::env::args().skip(1).collect();
    match args.as_slice() {
        [] => match serve() {
            Ok(code) => code,
            // A closed stdout (the server went away) or a failed read: nothing more can be answered.
            Err(e) => {
                eprintln!("qinqin-speech: {e}");
                ExitCode::from(1)
            }
        },
        [flag] if flag == "--version" => {
            let hello = Engine::default().hello();
            match serde_json::to_string(&hello) {
                Ok(line) => {
                    let mut out = io::stdout().lock();
                    if writeln!(out, "{line}").and_then(|_| out.flush()).is_err() {
                        return ExitCode::from(1);
                    }
                    ExitCode::SUCCESS
                }
                Err(_) => ExitCode::from(1),
            }
        }
        _ => {
            eprintln!(
                "usage: qinqin-speech [--version] (frames on stdin/stdout; docs/contracts/speech/engine.json)"
            );
            ExitCode::from(2)
        }
    }
}
