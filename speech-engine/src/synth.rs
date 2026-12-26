//! Kokoro and Piper (VITS) synthesis through ONNX Runtime, loaded at run time from the system library (ort `load-dynamic`).

use std::path::{Path, PathBuf};

use ort::environment::Environment;
use ort::session::Session;
use ort::session::builder::GraphOptimizationLevel;
use ort::value::Tensor;

use crate::protocol::{Code, Failure, ModelFiles, VitsFiles, Voice};

/// Alpine's onnxruntime package: the runtime has only the versioned name (the unversioned `.so` is in `-dev`).
pub const DEFAULT_ORT_DYLIB_PATH: &str = "/usr/lib/libonnxruntime.so.1";
/// A voice file: 510 style rows of 256 little-endian float32.
pub const STYLE_ROWS: usize = 510;
pub const STYLE_DIM: usize = 256;
pub const VOICE_BYTES: usize = STYLE_ROWS * STYLE_DIM * 4;

/// The library path: `ORT_DYLIB_PATH` (the only variable the sidecar reads) or Alpine's path.
pub fn dylib_path() -> PathBuf {
    match std::env::var_os("ORT_DYLIB_PATH") {
        Some(p) if !p.is_empty() => PathBuf::from(p),
        _ => PathBuf::from(DEFAULT_ORT_DYLIB_PATH),
    }
}

/// ONNX Runtime, once per process (ort allows one environment per process).
pub struct Runtime {
    env: Environment,
    pub version: String,
}

impl Runtime {
    pub fn load(path: &Path) -> Result<Self, String> {
        let builder = ort::init_from(path).map_err(|e| e.to_string())?;
        let version = version_string(path)?;
        let env = builder
            .with_name("qinqin-speech")
            .build()
            .map_err(|e| e.to_string())?;
        Ok(Runtime { env, version })
    }
}

/// ONNX Runtime's own version (`OrtGetApiBase()->GetVersionString()`); ort checked it when it loaded the library.
fn version_string(path: &Path) -> Result<String, String> {
    // SAFETY: the same library ort has just loaded and checked; dlopen only adds a reference to it. OrtGetApiBase
    // takes no arguments and returns a pointer to a static struct; GetVersionString returns a static C string.
    unsafe {
        let lib = libloading::Library::new(path).map_err(|e| e.to_string())?;
        let get: libloading::Symbol<unsafe extern "C" fn() -> *const ort::sys::OrtApiBase> =
            lib.get(b"OrtGetApiBase").map_err(|e| e.to_string())?;
        let base = get();
        if base.is_null() {
            return Err("OrtGetApiBase returned null".into());
        }
        let s = ((*base).GetVersionString)();
        if s.is_null() {
            return Err("GetVersionString returned null".into());
        }
        Ok(std::ffi::CStr::from_ptr(s).to_string_lossy().into_owned())
    }
}

fn read_voice(path: &Path, role: &str) -> Result<Vec<f32>, Failure> {
    let failed = || Failure::new(Code::LoadFailed, format!("the {role} voice cannot be read"));
    let meta = std::fs::metadata(path).map_err(|_| failed())?;
    if !meta.is_file() || meta.len() != VOICE_BYTES as u64 {
        return Err(Failure::new(
            Code::LoadFailed,
            format!("the {role} voice is not 510 x 256 float32"),
        ));
    }
    let bytes = std::fs::read(path).map_err(|_| failed())?;
    if bytes.len() != VOICE_BYTES {
        return Err(failed());
    }
    let (chunks, _) = bytes.as_chunks::<4>();
    Ok(chunks.iter().map(|c| f32::from_le_bytes(*c)).collect())
}

/// One loaded model with its two voices.
pub struct Model {
    session: Session,
    female: Vec<f32>,
    male: Vec<f32>,
}

/// The samples of one synthesis.
pub struct Samples {
    pub samples: Vec<f32>,
    pub non_finite: usize,
}

impl Model {
    pub fn load(rt: &Runtime, files: &ModelFiles) -> Result<Self, Failure> {
        let female = read_voice(&files.female, "female")?;
        let male = read_voice(&files.male, "male")?;
        if !files.model.is_file() {
            return Err(Failure::new(Code::LoadFailed, "the model cannot be read"));
        }
        let model_failed = |e: String| {
            eprintln!("qinqin-speech: model: {e}");
            Failure::new(Code::LoadFailed, "the model cannot be loaded")
        };
        // Level3, never ORT's default (All): with All, model_q8f16.onnx segfaults in session creation on Alpine's
        // ORT 1.30 (S1). The int8 model works with either; Level3 stays pinned as the safe setting.
        let session = Session::builder(&rt.env)
            .map_err(|e| model_failed(e.to_string()))?
            .with_optimization_level(GraphOptimizationLevel::Level3)
            .map_err(|e| model_failed(e.to_string()))?
            .with_intra_threads(files.threads)
            .map_err(|e| model_failed(e.to_string()))?
            .with_inter_threads(1)
            .map_err(|e| model_failed(e.to_string()))?
            .commit_from_file(&files.model)
            .map_err(|e| model_failed(e.to_string()))?;
        let names: Vec<&str> = session.inputs().iter().map(|i| i.name()).collect();
        for want in ["input_ids", "style", "speed"] {
            if !names.contains(&want) {
                return Err(Failure::new(
                    Code::LoadFailed,
                    "the model does not take input_ids, style and speed",
                ));
            }
        }
        if !session.outputs().iter().any(|o| o.name() == "waveform") {
            return Err(Failure::new(
                Code::LoadFailed,
                "the model has no waveform output",
            ));
        }
        Ok(Model {
            session,
            female,
            male,
        })
    }

    /// Runs the model on token ids (with their pads). The style vector is row min(n, 509) of the voice, n being the
    /// number of ids without the two pads.
    pub fn synth(&mut self, voice: Voice, ids: &[i64], speed: f32) -> Result<Samples, Failure> {
        let table = match voice {
            Voice::Female => &self.female,
            Voice::Male => &self.male,
        };
        let row = ids.len().saturating_sub(2).min(STYLE_ROWS - 1);
        let style = table[row * STYLE_DIM..(row + 1) * STYLE_DIM].to_vec();
        let failed = |e: ort::Error| {
            eprintln!("qinqin-speech: synth: {e}");
            Failure::new(Code::SynthFailed, "onnxruntime returned an error")
        };
        let input_ids =
            Tensor::from_array((vec![1i64, ids.len() as i64], ids.to_vec())).map_err(failed)?;
        let style = Tensor::from_array((vec![1i64, STYLE_DIM as i64], style)).map_err(failed)?;
        let speed = Tensor::from_array((vec![1i64], vec![speed])).map_err(failed)?;
        let outputs = self
            .session
            .run(ort::inputs!["input_ids" => input_ids, "style" => style, "speed" => speed])
            .map_err(failed)?;
        let waveform = outputs
            .get("waveform")
            .ok_or_else(|| Failure::new(Code::SynthFailed, "the model gave no waveform"))?;
        let (_, data) = waveform.try_extract_tensor::<f32>().map_err(failed)?;
        let samples = data.to_vec();
        let non_finite = samples.iter().filter(|x| !x.is_finite()).count();
        Ok(Samples {
            samples,
            non_finite,
        })
    }
}

/// A Piper voice: one VITS model, single-speaker (inputs `input`, `input_lengths`, `scales`; output `output`).
pub struct VitsModel {
    session: Session,
}

impl VitsModel {
    pub fn load(rt: &Runtime, files: &VitsFiles) -> Result<Self, Failure> {
        if !files.model.is_file() {
            return Err(Failure::new(Code::LoadFailed, "the model cannot be read"));
        }
        let model_failed = |e: String| {
            eprintln!("qinqin-speech: vits model: {e}");
            Failure::new(Code::LoadFailed, "the model cannot be loaded")
        };
        let session = Session::builder(&rt.env)
            .map_err(|e| model_failed(e.to_string()))?
            .with_optimization_level(GraphOptimizationLevel::Level3)
            .map_err(|e| model_failed(e.to_string()))?
            .with_intra_threads(files.threads)
            .map_err(|e| model_failed(e.to_string()))?
            .with_inter_threads(1)
            .map_err(|e| model_failed(e.to_string()))?
            .commit_from_file(&files.model)
            .map_err(|e| model_failed(e.to_string()))?;
        let names: Vec<&str> = session.inputs().iter().map(|i| i.name()).collect();
        if names.contains(&"sid") {
            return Err(Failure::new(
                Code::LoadFailed,
                "the model has several speakers (sid); only single-speaker voices are served",
            ));
        }
        for want in ["input", "input_lengths", "scales"] {
            if !names.contains(&want) {
                return Err(Failure::new(
                    Code::LoadFailed,
                    "the model does not take input, input_lengths and scales",
                ));
            }
        }
        if !session.outputs().iter().any(|o| o.name() == "output") {
            return Err(Failure::new(
                Code::LoadFailed,
                "the model has no output named output",
            ));
        }
        Ok(VitsModel { session })
    }

    /// Runs the model on phoneme ids (BOS, pads and EOS included, as the server made them).
    pub fn synth(&mut self, ids: &[i64], scales: [f32; 3]) -> Result<Samples, Failure> {
        let failed = |e: ort::Error| {
            eprintln!("qinqin-speech: vits synth: {e}");
            Failure::new(Code::SynthFailed, "onnxruntime returned an error")
        };
        let input =
            Tensor::from_array((vec![1i64, ids.len() as i64], ids.to_vec())).map_err(failed)?;
        let lengths = Tensor::from_array((vec![1i64], vec![ids.len() as i64])).map_err(failed)?;
        let scales = Tensor::from_array((vec![3i64], scales.to_vec())).map_err(failed)?;
        let outputs = self
            .session
            .run(ort::inputs!["input" => input, "input_lengths" => lengths, "scales" => scales])
            .map_err(failed)?;
        let output = outputs
            .get("output")
            .ok_or_else(|| Failure::new(Code::SynthFailed, "the model gave no output"))?;
        let (_, data) = output.try_extract_tensor::<f32>().map_err(failed)?;
        let samples = data.to_vec();
        let non_finite = samples.iter().filter(|x| !x.is_finite()).count();
        Ok(Samples {
            samples,
            non_finite,
        })
    }
}
