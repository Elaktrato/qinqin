//! espeak-ng phonemization for the Piper voices (docs/contracts/speech/engine.json `phonemize`).
//!
//! The system library is loaded at run time by its soname (`libespeak-ng.so.1`, Alpine's `espeak-ng` package,
//! GPL-3.0-or-later), as ONNX Runtime is: nothing is linked at build time, and without the library the sidecar still
//! serves Kokoro (hello's `espeak` is then null). The data comes from the library's own compiled-in folder
//! (`/usr/share/espeak-ng-data` on Alpine); the sidecar reads no variable for it.
//!
//! This is what Piper's `espeakbridge.c` does (OHF-Voice/piper1-gpl): `espeak_TextToPhonemesWithTerminator` in IPA
//! mode, clause by clause, each clause with its terminator (`.` `?` `!` `,` `:` `;` or none) and whether it ends a
//! sentence. The Go server does the rest (server/internal/speech/piper).

use std::ffi::{CStr, CString, c_char, c_int, c_void};

use crate::protocol::{Code, Failure};

/// The soname the system loader resolves (no path: the default library folders, no environment needed).
pub const SONAME: &str = "libespeak-ng.so.1";

const AUDIO_OUTPUT_SYNCHRONOUS: c_int = 2;
/// espeakINITIALIZE_DONT_EXIT: without it, espeak_Initialize calls exit(1) when its data cannot be read.
const INITIALIZE_DONT_EXIT: c_int = 0x8000;
const CHARS_UTF8: c_int = 1;
const PHONEMES_IPA: c_int = 0x02;
const EE_OK: c_int = 0;

// espeakbridge.c's clause codes (the low 20 bits of the terminator).
const INTONATION_FULL_STOP: c_int = 0x0000_0000;
const INTONATION_COMMA: c_int = 0x0000_1000;
const INTONATION_QUESTION: c_int = 0x0000_2000;
const INTONATION_EXCLAMATION: c_int = 0x0000_3000;
const TYPE_CLAUSE: c_int = 0x0004_0000;
const TYPE_SENTENCE: c_int = 0x0008_0000;
const PERIOD: c_int = 40 | INTONATION_FULL_STOP | TYPE_SENTENCE;
const COMMA: c_int = 20 | INTONATION_COMMA | TYPE_CLAUSE;
const QUESTION: c_int = 40 | INTONATION_QUESTION | TYPE_SENTENCE;
const EXCLAMATION: c_int = 45 | INTONATION_EXCLAMATION | TYPE_SENTENCE;
const COLON: c_int = 30 | INTONATION_FULL_STOP | TYPE_CLAUSE;
const SEMICOLON: c_int = 30 | INTONATION_COMMA | TYPE_CLAUSE;

/// At most this many clauses per text (a 1024-byte text has far fewer); a guard against a library that never ends.
const MAX_CLAUSES: usize = 1024;

type InitializeFn = unsafe extern "C" fn(c_int, c_int, *const c_char, c_int) -> c_int;
type InfoFn = unsafe extern "C" fn(*mut *const c_char) -> *const c_char;
type SetVoiceFn = unsafe extern "C" fn(*const c_char) -> c_int;
type ToPhonemesFn =
    unsafe extern "C" fn(*mut *const c_void, c_int, c_int, *mut c_int) -> *const c_char;
type ToPhonemesPlainFn = unsafe extern "C" fn(*mut *const c_void, c_int, c_int) -> *const c_char;

/// How the clauses' terminators are found.
enum Reader {
    /// espeak-ng newer than 1.52.0, and Alpine's 1.52.0, which patches the function in: the library says (Piper's own
    /// path).
    WithTerminator(ToPhonemesFn),
    /// An unpatched espeak-ng 1.52.0 and older: the clause's own text says, by its last marks.
    Plain(ToPhonemesPlainFn),
}

/// One clause: its IPA, its terminator and whether it ends a sentence.
#[derive(Debug, Clone, PartialEq, Eq, serde::Serialize)]
pub struct Clause {
    pub phonemes: String,
    pub terminator: &'static str,
    pub sentence: bool,
}

/// The loaded library (kept loaded for the process's life).
pub struct Espeak {
    _lib: libloading::Library,
    initialize: InitializeFn,
    set_voice: SetVoiceFn,
    reader: Reader,
    pub version: String,
    initialized: bool,
}

impl Espeak {
    /// Loads the library and reads its version; it is initialized on the first phonemize.
    pub fn load() -> Result<Self, String> {
        // SAFETY: loading the system's espeak-ng library, whose constructors have no preconditions. The symbols are
        // espeak-ng's public C API (speak_lib.h, 1.52 or newer for TextToPhonemesWithTerminator), typed as declared.
        unsafe {
            let lib = libloading::Library::new(SONAME).map_err(|e| e.to_string())?;
            let initialize = *lib
                .get::<InitializeFn>(b"espeak_Initialize")
                .map_err(|e| e.to_string())?;
            let info = *lib
                .get::<InfoFn>(b"espeak_Info")
                .map_err(|e| e.to_string())?;
            let set_voice = *lib
                .get::<SetVoiceFn>(b"espeak_SetVoiceByName")
                .map_err(|e| e.to_string())?;
            let reader = match lib.get::<ToPhonemesFn>(b"espeak_TextToPhonemesWithTerminator") {
                Ok(f) => Reader::WithTerminator(*f),
                Err(_) => Reader::Plain(
                    *lib.get::<ToPhonemesPlainFn>(b"espeak_TextToPhonemes")
                        .map_err(|e| e.to_string())?,
                ),
            };
            // espeak_Info needs no initialization; a null data path argument is allowed.
            let v = info(std::ptr::null_mut());
            if v.is_null() {
                return Err("espeak_Info returned null".into());
            }
            let version = CStr::from_ptr(v).to_string_lossy().into_owned();
            Ok(Espeak {
                _lib: lib,
                initialize,
                set_voice,
                reader,
                version,
                initialized: false,
            })
        }
    }

    fn ensure_initialized(&mut self) -> Result<(), Failure> {
        if self.initialized {
            return Ok(());
        }
        // SAFETY: a null path means the library's own data folder; DONT_EXIT makes a failure a return value.
        let rate = unsafe {
            (self.initialize)(
                AUDIO_OUTPUT_SYNCHRONOUS,
                0,
                std::ptr::null(),
                INITIALIZE_DONT_EXIT,
            )
        };
        if rate < 0 {
            return Err(Failure::new(
                Code::NoPhonemizer,
                "espeak-ng cannot read its data",
            ));
        }
        self.initialized = true;
        Ok(())
    }

    /// The clauses of `text` read with the espeak-ng voice `voice`.
    pub fn phonemize(&mut self, voice: &str, text: &str) -> Result<Vec<Clause>, Failure> {
        self.ensure_initialized()?;
        let voice_c = CString::new(voice).map_err(|_| Failure::new(Code::BadRequest, "voice"))?;
        // SAFETY: a NUL-terminated voice name; the library copies what it needs.
        if unsafe { (self.set_voice)(voice_c.as_ptr()) } != EE_OK {
            return Err(Failure::new(
                Code::UnknownVoice,
                "espeak-ng has no such voice",
            ));
        }
        // The request's text holds no NUL (JSON strings may, so it is refused here rather than cut short).
        let text_c = CString::new(text)
            .map_err(|_| Failure::new(Code::BadRequest, "text must not contain NUL"))?;
        let mut ptr: *const c_void = text_c.as_ptr().cast();
        let mut clauses = Vec::new();
        while !ptr.is_null() {
            if clauses.len() >= MAX_CLAUSES {
                return Err(Failure::new(
                    Code::BadRequest,
                    "the text has too many clauses",
                ));
            }
            let mut terminator: c_int = 0;
            let start = ptr as usize - text_c.as_ptr() as usize;
            // SAFETY: ptr points into text_c (alive for the loop) or is advanced by the library within it; the
            // library sets it to null after the last clause. The returned string is the library's static buffer,
            // copied before the next call.
            let ph = unsafe {
                match self.reader {
                    Reader::WithTerminator(f) => {
                        f(&mut ptr, CHARS_UTF8, PHONEMES_IPA, &mut terminator)
                    }
                    Reader::Plain(f) => f(&mut ptr, CHARS_UTF8, PHONEMES_IPA),
                }
            };
            if let Reader::Plain(_) = self.reader {
                let bytes = text_c.as_bytes();
                let end = if ptr.is_null() {
                    bytes.len()
                } else {
                    (ptr as usize - text_c.as_ptr() as usize).min(bytes.len())
                };
                terminator = terminator_of(&bytes[start.min(end)..end], ptr.is_null());
            }
            let phonemes = if ph.is_null() {
                String::new()
            } else {
                // SAFETY: a NUL-terminated string from the library (see above).
                unsafe { CStr::from_ptr(ph) }.to_string_lossy().into_owned()
            };
            clauses.push(clause(phonemes, terminator));
        }
        Ok(clauses)
    }
}

/// The terminator code of a clause from its own text, for a library without TextToPhonemesWithTerminator: the run of
/// marks it ends with, after closing quotes, brackets and spaces, as espeak-ng reads clause ends (checked against
/// piper-tts 1.9.2): `.` `?` `!` end a sentence and `,` `:` `;` a clause; an en or em dash is `;`; an ellipsis (`…` or
/// two dots or more) is a clause without a mark; of a run such as `?!` the first mark counts; the end of the text ends
/// a sentence. Any other clause end (a long clause espeak-ng cut) is neither. espeak-ng 1.52.0 leaves the text pointer one character into the next clause (it read it ahead and keeps
/// it for the next call), so before the last clause a final character that is no mark is that look-ahead and is
/// dropped.
pub fn terminator_of(clause: &[u8], last: bool) -> c_int {
    let text = String::from_utf8_lossy(clause);
    let mut text: &str = &text;
    if !last
        && let Some(c) = text.chars().last()
        && !is_mark(c)
    {
        text = &text[..text.len() - c.len_utf8()];
    }
    let tail = text.trim_end_matches(|c: char| {
        c.is_whitespace()
            || matches!(
                c,
                '"' | '\'' | ')' | ']' | '}' | '»' | '«' | '“' | '”' | '‘' | '’' | '„'
            )
    });
    let marks = &tail[tail.trim_end_matches(is_mark).len()..];
    let ellipsis = marks.contains('…') || marks.matches('.').count() >= 2;
    match marks.chars().next() {
        _ if ellipsis => {
            if last {
                TYPE_SENTENCE
            } else {
                0
            }
        }
        Some('.') => PERIOD,
        Some('?') => QUESTION,
        Some('!') => EXCLAMATION,
        Some(',') => COMMA,
        Some(':') => COLON,
        Some(';') | Some('–') | Some('—') => SEMICOLON,
        _ if last => TYPE_SENTENCE,
        _ => 0,
    }
}

/// A character espeak-ng may end a clause with.
fn is_mark(c: char) -> bool {
    matches!(c, '.' | '…' | '?' | '!' | ',' | ':' | ';' | '–' | '—')
}

/// A clause with its terminator read as espeakbridge.c reads it.
pub fn clause(phonemes: String, terminator: c_int) -> Clause {
    let t = terminator & 0x000F_FFFF;
    let mark = match t {
        PERIOD => ".",
        QUESTION => "?",
        EXCLAMATION => "!",
        COMMA => ",",
        COLON => ":",
        SEMICOLON => ";",
        _ => "",
    };
    Clause {
        phonemes,
        terminator: mark,
        sentence: t & TYPE_SENTENCE == TYPE_SENTENCE,
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn terminators_are_read_as_piper_reads_them() {
        let c = |t| {
            let k = clause(String::new(), t);
            (k.terminator, k.sentence)
        };
        assert_eq!(c(PERIOD), (".", true));
        assert_eq!(c(QUESTION | 0x0010_0000), ("?", true)); // high bits are dropped
        assert_eq!(c(EXCLAMATION), ("!", true));
        assert_eq!(c(COMMA), (",", false));
        assert_eq!(c(COLON), (":", false));
        assert_eq!(c(SEMICOLON), (";", false));
        // End of text without a mark: espeak-ng reports a sentence end with no punctuation.
        assert_eq!(c(TYPE_SENTENCE), ("", true));
        assert_eq!(c(0), ("", false));
    }

    #[test]
    fn a_plain_library_reads_the_terminator_from_the_clause() {
        let t = |s: &str, last| clause(String::new(), terminator_of(s.as_bytes(), last));
        // With 1.52.0's look-ahead character, and without it.
        assert_eq!(t("Guten Morgen, w", false).terminator, ",");
        assert_eq!(t("Guten Morgen, ", false).terminator, ",");
        assert_eq!(t("dog,", false).terminator, ",");
        assert_eq!(t("rger: 1", false).terminator, ":");
        assert_eq!(t("Straße (Weg), Ä", false).terminator, ",");
        assert_eq!(t("wie geht's? M", false).terminator, "?");
        assert!(t("wie geht's? M", false).sentence);
        assert_eq!(t("Er sagte: \"Ja.\" D", false).terminator, ".");
        assert_eq!(t("Mäuse!", true).terminator, "!");
        let end = t("der Hund", true);
        assert_eq!((end.terminator, end.sentence), ("", true));
        let cut = t("ein sehr langer Satz", false);
        assert_eq!((cut.terminator, cut.sentence), ("", false));
        // As piper-tts 1.9.2 reads them: an ellipsis is a clause without a mark, a dash is `;`, a run of marks counts
        // by its first.
        let pair = |s: &str, last| {
            let k = t(s, last);
            (k.terminator, k.sentence)
        };
        assert_eq!(pair("Wait... w", false), ("", false));
        assert_eq!(pair("So … y", false), ("", false));
        assert_eq!(pair("Wie... was", true), ("", true));
        assert_eq!(pair("He came – a", false), (";", false));
        assert_eq!(pair("Er kam — u", false), (";", false));
        assert_eq!(pair("Really?! N", false), ("?", true));
        assert_eq!(pair("Stop!? N", false), ("!", true));
    }
}
