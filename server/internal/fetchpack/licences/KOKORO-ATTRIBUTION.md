# Kokoro speech packs: attribution

This file is written by the Qinqin project. It is copied into every Kokoro speech pack the server fetches
(`kokoro-ja`, `kokoro-zh`) as `ATTRIBUTION.md`, next to the Apache License 2.0 text (`LICENSE`).

## The models

- **Kokoro-82M v1.0** (pack `kokoro-ja`): model weights, voices `jf_alpha` and `jm_kumo`, and the tokenizer by
  hexgrad, in the ONNX conversion by onnx-community (`onnx-community/Kokoro-82M-v1.0-ONNX` on Hugging Face, commit
  `1939ad2a8e416c0acfeecc08a694d14ef25f2231`). Licence: Apache License 2.0.
- **Kokoro-82M v1.1-zh** (pack `kokoro-zh`): model weights, voices `zf_001` and `zm_010`, and the tokenizer by
  hexgrad, in the ONNX conversion by onnx-community (`onnx-community/Kokoro-82M-v1.1-zh-ONNX` on Hugging Face, commit
  `6cc0f0d2ebe369a68b0df87c2b65c1af8c0ac3e3`). Licence: Apache License 2.0. The model card credits LongMaoData for
  the Chinese training data.

The server fetches the int8 file `onnx/model_quantized.onnx` of each conversion, unchanged.

## Training data credited by the model card (Kokoro-82M v1.0)

The Kokoro-82M v1.0 model card credits these CC BY audio sources among its training data:

- **Koniwa** (`tnc`): CC BY 3.0.
- **SIWIS**: CC BY 4.0.

The model card also states that part of the training audio is synthetic, made with closed text-to-speech models.
That is a note on provenance, not a licence term on users of the model.

## The Japanese dictionary (pack `kokoro-ja`)

The `naist-jdic/` files are jpreprocess's build of naist-jdic (Nara Institute of Science and Technology), from the
jpreprocess v0.17.0 release asset `naist-jdic-jpreprocess.tar.gz`, unchanged. Its copyright notices are in
`NOTICE-naist-jdic.txt`.
