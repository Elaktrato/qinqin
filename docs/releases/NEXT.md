# qinqin: next release

Notes collected for the next release; they move into its `vX.Y.Z.md` when it is cut. v0.10.0's are in
[`v0.10.0.md`](v0.10.0.md).

## Upgrading

- A reverse proxy that sets its own `Permissions-Policy` must now allow `microphone=(self)` for speaking practice
  (#213); qinqin's own header does.

## Changes

- Speaking feedback groundwork (#213): the pitch of a recording is tracked on the device (nothing is uploaded) and
  compared with the model clip, Mandarin tones per syllable and the Japanese downstep. The card screens follow.
