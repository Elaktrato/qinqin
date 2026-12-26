//! Shared helpers of the integration tests: run the built sidecar, write frames, read answers.
#![allow(dead_code)]

use std::io::{Read, Write};
use std::path::PathBuf;
use std::process::{Child, ChildStdin, ChildStdout, Command, ExitStatus, Stdio};

use serde_json::Value;

/// A fixture of docs/contracts/speech/.
pub fn contract(name: &str) -> Value {
    let path = PathBuf::from(env!("CARGO_MANIFEST_DIR"))
        .join("../docs/contracts/speech")
        .join(name);
    let text = std::fs::read_to_string(&path).unwrap_or_else(|e| panic!("{}: {e}", path.display()));
    serde_json::from_str(&text).unwrap()
}

pub fn unhex(s: &str) -> Vec<u8> {
    (0..s.len())
        .step_by(2)
        .map(|i| u8::from_str_radix(&s[i..i + 2], 16).unwrap())
        .collect()
}

pub fn frame(header: &Value) -> Vec<u8> {
    let h = serde_json::to_vec(header).unwrap();
    let mut out = (h.len() as u32).to_le_bytes().to_vec();
    out.extend(h);
    out
}

/// The test's environment variable, or None (the caller then skips with a message).
pub fn env_dir(name: &str) -> Option<PathBuf> {
    match std::env::var_os(name) {
        Some(v) if !v.is_empty() => Some(PathBuf::from(v)),
        _ => {
            eprintln!("skipped: {name} is not set");
            None
        }
    }
}

pub struct Sidecar {
    child: Child,
    stdin: Option<ChildStdin>,
    stdout: ChildStdout,
}

impl Sidecar {
    /// Starts the sidecar with an empty environment (as the server does), keeping only ORT_DYLIB_PATH when the
    /// test run sets it, and LD_LIBRARY_PATH, which lets a developer's run find an espeak-ng built into a folder of
    /// its own (the server never sets it).
    pub fn start() -> Self {
        let mut cmd = Command::new(env!("CARGO_BIN_EXE_qinqin-speech"));
        cmd.env_clear()
            .stdin(Stdio::piped())
            .stdout(Stdio::piped())
            .stderr(Stdio::inherit());
        for name in ["ORT_DYLIB_PATH", "LD_LIBRARY_PATH"] {
            if let Some(p) = std::env::var_os(name) {
                cmd.env(name, p);
            }
        }
        let mut child = cmd.spawn().expect("start qinqin-speech");
        let stdin = child.stdin.take();
        let stdout = child.stdout.take().unwrap();
        Sidecar {
            child,
            stdin,
            stdout,
        }
    }

    pub fn write(&mut self, bytes: &[u8]) {
        let stdin = self.stdin.as_mut().expect("stdin is open");
        stdin.write_all(bytes).unwrap();
        stdin.flush().unwrap();
    }

    pub fn send(&mut self, header: &Value) {
        self.write(&frame(header));
    }

    /// The next answer frame and its payload, or None at end of output.
    pub fn read(&mut self) -> Option<(Value, Vec<u8>)> {
        let mut len = [0u8; 4];
        let mut got = 0;
        while got < 4 {
            let n = self.stdout.read(&mut len[got..]).unwrap();
            if n == 0 {
                assert_eq!(got, 0, "the output ended inside a length");
                return None;
            }
            got += n;
        }
        let n = u32::from_le_bytes(len) as usize;
        assert!(n <= 64 * 1024, "answer header of {n} bytes");
        let mut header = vec![0u8; n];
        self.stdout.read_exact(&mut header).unwrap();
        let header: Value = serde_json::from_slice(&header).expect("the answer header is JSON");
        assert!(header.is_object(), "the answer header is an object");
        let p = header.get("payload").and_then(Value::as_u64).unwrap_or(0) as usize;
        assert!(p <= 32 * 1024 * 1024);
        let mut payload = vec![0u8; p];
        self.stdout.read_exact(&mut payload).unwrap();
        Some((header, payload))
    }

    /// Sends a request and returns the answer header.
    pub fn ask(&mut self, header: &Value) -> Value {
        self.send(header);
        self.read().expect("an answer").0
    }

    /// Closes stdin, checks there is no further output and returns the exit status.
    pub fn finish(mut self) -> ExitStatus {
        drop(self.stdin.take());
        assert!(self.read().is_none(), "no output after the last answer");
        self.child.wait().unwrap()
    }
}
