# Kokoro speech packs: attribution

This file is written by the Qinqin project. It is copied into every Kokoro speech pack the server fetches
(`kokoro-ja`, `kokoro-zh`) as `ATTRIBUTION.md`, next to the Apache License 2.0 text (`LICENSE`). The quotes below are
short, verbatim extracts from hexgrad's model cards on Hugging Face, at the commits named.

## The models

- **Kokoro-82M v1.0** (pack `kokoro-ja`): model weights, voices `jf_alpha` and `jm_kumo`, and the tokenizer by
  hexgrad, in the ONNX conversion by onnx-community (`onnx-community/Kokoro-82M-v1.0-ONNX` on Hugging Face, commit
  `1939ad2a8e416c0acfeecc08a694d14ef25f2231`).
- **Kokoro-82M v1.1-zh** (pack `kokoro-zh`): model weights, voices `zf_001` and `zm_010`, and the tokenizer by
  hexgrad, in the ONNX conversion by onnx-community (`onnx-community/Kokoro-82M-v1.1-zh-ONNX` on Hugging Face, commit
  `6cc0f0d2ebe369a68b0df87c2b65c1af8c0ac3e3`).

The server fetches the int8 file `onnx/model_quantized.onnx` of each conversion, unchanged.

**Licence:** both models are licensed under the Apache License, Version 2.0 (both model cards state
`license: apache-2.0`); the full text is in `LICENSE`.

The model cards quoted:

- Kokoro-82M v1.0: <https://huggingface.co/hexgrad/Kokoro-82M/blob/f3ff3571791e39611d31c381e3a41a3af07b4987/README.md>
- Kokoro-82M v1.1-zh:
  <https://huggingface.co/hexgrad/Kokoro-82M-v1.1-zh/blob/01e7505bd6a7a2ac4975463114c3a7650a9f7218/README.md>

## Training data credited by the Kokoro-82M v1.0 model card (pack `kokoro-ja`)

The card's "Creative Commons Attribution" section: "The following CC BY audio was part of the dataset used to train
Kokoro v1.0." Its table rows:

| Audio Data | Duration Used | License | Added to Training Set After |
| ---------- | ------------- | ------- | --------------------------- |
| [Koniwa](https://github.com/koniwa/koniwa) `tnc` | <1h | [CC BY 3.0](https://creativecommons.org/licenses/by/3.0/deed.ja) | v0.19 / 22 Nov 2024 |
| [SIWIS](https://datashare.ed.ac.uk/handle/10283/2353) | <11h | [CC BY 4.0](https://datashare.ed.ac.uk/bitstream/handle/10283/2353/license_text) | v0.19 / 22 Nov 2024 |

On synthetic data, the card's "Training Details" list the permissive audio as including: "Synthetic audio generated
by closed TTS models from large providers" (its footnote markers left out). That is a note on provenance, not a
licence term on users of the model.

## Training data credited by the Kokoro-82M v1.1-zh model card (pack `kokoro-zh`)

- "The Chinese data was freely and permissively granted to us by [LongMaoData](https://www.longmaosoft.com/), a
  professional dataset company."
- On synthetic data: "Separately, some crowdsourced synthetic English data also entered the training mix". Again a
  note on provenance, not a licence term.

## The Japanese dictionary (pack `kokoro-ja`)

The `naist-jdic/` files are jpreprocess's build of naist-jdic (Nara Institute of Science and Technology), from the
jpreprocess v0.17.0 release asset `naist-jdic-jpreprocess.tar.gz`, unchanged. Its copyright notices are in
`NOTICE-naist-jdic.txt`.
