# Piper voice "davefx" (Spanish, Spain): attribution

This file is written by the Qinqin project. It is copied into the speech pack `piper-es-davefx` as `ATTRIBUTION.md`,
next to the CC0 1.0 text (`LICENSE-CC0-1.0.txt`) and the voice's own model card (`ATTRIBUTION-MODEL_CARD.md`).

## The voice

- **es_ES-davefx-medium**, a Piper voice (VITS, 22,050 Hz, one speaker), from the Hugging Face repository
  `rhasspy/piper-voices` at commit `6f75de497640247e030d7607ac2a5fe335b6f8e9`: the model
  `es/es_ES/davefx/medium/es_ES-davefx-medium.onnx`, its config `es_ES-davefx-medium.onnx.json` and its `MODEL_CARD`,
  unchanged. Only the copy of this commit or a later retrain qualifies: its model card names the rdh base.
- **Recordings:** the davefx dataset of the Open Home Foundation's voice datasets
  (https://github.com/OHF-Voice/voice-datasets), CC0.
- **Base model:** fine-tuned from Piper's rdh base model (nl_BE, one Flemish speaker, trained from scratch on CC0
  recordings).
- **Piper:** the voice was trained with Piper (OHF-Voice/piper1-gpl, the Open Home Foundation). Piper's
  `docs/COMMERCIAL_USE.md` lists it among the voices whose whole training chain permits commercial use.

## Licence

Every dataset in the voice's chain is CC0 1.0 (`LICENSE-CC0-1.0.txt`). The Hugging Face repository is tagged MIT. The
Piper project grants no licence over voice models of its own; it takes no position on whether a model is a derivative
work of its recordings, and neither does this file.

## How Qinqin uses it

The server reads text with the system's espeak-ng (GPL-3.0-or-later, not part of this pack) into phonemes, maps them
to the ids of the config, and runs the model in its speech engine. Generated clips are kept in the server's clip cache
and are never redistributed by the project.
