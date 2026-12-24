# Piper voice "cori" (British English): attribution

This file is written by the Qinqin project. It is copied into the speech pack `piper-en-cori` as `ATTRIBUTION.md`,
next to the CC BY 4.0 text (`LICENSE-CC-BY-4.0.txt`) and the voice's own model card (`ATTRIBUTION-MODEL_CARD.md`).

## The voice

- **en_GB-cori-medium**, a Piper voice (VITS, 22,050 Hz, one speaker, British English phonemes `en-gb-x-rp`), from
  the Hugging Face repository `rhasspy/piper-voices` at commit `6f75de497640247e030d7607ac2a5fe335b6f8e9`: the model
  `en/en_GB/cori/medium/en_GB-cori-medium.onnx`, its config `en_GB-cori-medium.onnx.json` and its `MODEL_CARD`,
  unchanged. Only the copy of this commit or a later retrain qualifies: its model card names the hifi_tts_92 base.
- **Recordings:** Cori Samuel, a volunteer reader for LibriVox (https://librivox.org), reader 92 of the Hi-Fi
  Multi-Speaker English TTS Dataset (Hi-Fi TTS) by NVIDIA Corporation (https://www.openslr.org/109/), licensed under
  CC BY 4.0. Hi-Fi TTS is built from LibriVox public-domain audiobook recordings. Paper: Bakhturina, Lavrukhin,
  Ginsburg and Zhang, "Hi-Fi Multi-Speaker English TTS Dataset", Interspeech 2021 (https://arxiv.org/abs/2104.01497).
- **Base model:** fine-tuned from Piper's hifi_tts_92 base model, trained from scratch on the same recordings.
- **Piper:** the voice was trained with Piper (OHF-Voice/piper1-gpl, the Open Home Foundation). Piper's
  `docs/COMMERCIAL_USE.md` lists it among the voices whose whole training chain permits commercial use.

## Licence

Every dataset in the voice's chain is CC BY 4.0 (`LICENSE-CC-BY-4.0.txt`), credited above. The Hugging Face
repository is tagged MIT. The Piper project grants no licence over voice models of its own; it takes no position on
whether a model is a derivative work of its recordings, and neither does this file.

## How Qinqin uses it

The server reads text with the system's espeak-ng (GPL-3.0-or-later, not part of this pack) into phonemes, maps them
to the ids of the config, and runs the model in its speech engine. Generated clips are kept in the server's clip
cache and are never redistributed by the project.
