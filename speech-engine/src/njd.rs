//! Japanese NJD lines from jpreprocess with the pack's naist-jdic directory (read from files, memory-mapped).

use std::path::Path;

use jpreprocess::{DefaultTokenizer, JPreprocess, SystemDictionaryConfig};

use crate::protocol::{Code, Failure};

pub struct Njd {
    jpp: JPreprocess<DefaultTokenizer>,
}

impl Njd {
    /// Loads the dictionary directory (the nine naist-jdic files of the pack).
    pub fn load(dir: &Path) -> Result<Self, Failure> {
        if !dir.is_dir() {
            return Err(Failure::new(
                Code::LoadFailed,
                "the dictionary is not a directory",
            ));
        }
        let dict = SystemDictionaryConfig::File(dir.to_path_buf())
            .load()
            .map_err(|e| {
                eprintln!("qinqin-speech: dictionary: {e}");
                Failure::new(Code::LoadFailed, "the dictionary cannot be loaded")
            })?;
        Ok(Njd {
            jpp: JPreprocess::with_dictionaries(dict, None),
        })
    }

    /// The NJD lines of one text (`surface,pos,…,chain_flag`, see ja-g2p.json `fields`).
    pub fn lines(&self, text: &str) -> Result<Vec<String>, Failure> {
        // The error never quotes the text: it may be a learner's sentence.
        self.jpp
            .run_frontend(text)
            .map_err(|_| Failure::new(Code::BadRequest, "the text cannot be analysed"))
    }
}
