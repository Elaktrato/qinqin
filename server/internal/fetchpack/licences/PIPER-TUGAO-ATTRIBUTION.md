# Piper voice "tugão" (Portuguese, Portugal): attribution

This file is written by the Qinqin project. It is copied into the speech pack `piper-pt-tugao` as `ATTRIBUTION.md`,
next to the CC0 1.0 text (`LICENSE-CC0-1.0.txt`), the CC BY 4.0 text (`LICENSE-CC-BY-4.0.txt`) and the voice's own
model card (`ATTRIBUTION-MODEL_CARD.md`).

## The voice

- **pt_PT-tugão-medium**, a Piper voice (VITS, 22,050 Hz, one speaker), from the Hugging Face repository
  `rhasspy/piper-voices` at commit `6f75de497640247e030d7607ac2a5fe335b6f8e9`: the model
  `pt/pt_PT/tugão/medium/pt_PT-tugão-medium.onnx`, its config `pt_PT-tugão-medium.onnx.json` and its `MODEL_CARD`,
  unchanged. In the pack the model and config are named `pt_PT-tugao-medium.onnx` and `pt_PT-tugao-medium.onnx.json`
  (pack file names are ASCII); their bytes are unchanged. Only the copy of this commit or a later retrain qualifies:
  its model card names the hifi_tts_92 base.
- **Recordings:** the tugão dataset of the Open Home Foundation's voice datasets
  (https://github.com/OHF-Voice/voice-datasets), CC0.
- **Base model:** fine-tuned from Piper's hifi_tts_92 base model, trained on the recordings of Cori Samuel, reader 92
  of the Hi-Fi Multi-Speaker English TTS Dataset (Hi-Fi TTS) by NVIDIA Corporation (https://www.openslr.org/109/),
  licensed under CC BY 4.0. Hi-Fi TTS is built from LibriVox public-domain audiobook recordings. Paper: Bakhturina,
  Lavrukhin, Ginsburg and Zhang, "Hi-Fi Multi-Speaker English TTS Dataset", Interspeech 2021
  (https://arxiv.org/abs/2104.01497).
- **Piper:** the voice was trained with Piper (OHF-Voice/piper1-gpl, the Open Home Foundation). Piper's
  `docs/COMMERCIAL_USE.md` lists it among the voices whose whole training chain permits commercial use.

## Licence

The voice's own recordings are CC0 1.0 (`LICENSE-CC0-1.0.txt`); its base model's recordings are CC BY 4.0
(`LICENSE-CC-BY-4.0.txt`), credited above. The Hugging Face repository is tagged MIT. The Piper project grants no
licence over voice models of its own; it takes no position on whether a model is a derivative work of its recordings,
and neither does this file.

## How Qinqin uses it

The server reads text with the system's espeak-ng (GPL-3.0-or-later, not part of this pack) into phonemes, maps them
to the ids of the config, and runs the model in its speech engine. Generated clips are kept in the server's clip cache
and are never redistributed by the project.
