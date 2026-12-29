# qinqin: next release

Notes collected for the next release; they move into its `vX.Y.Z.md` when it is cut. v0.15.0's are in
[`v0.15.0.md`](v0.15.0.md).

## Upgrading

(nothing yet)

## Fixed

- Changing the interface language, or switching to a workspace in another interface language, no longer flickers:
  the app reloads once, straight away, and draws its first screen only when the bottom bar and the workspace are
  known (no bar of two items, no "Workspace: none" for a moment). After saving a new language, the page opens again
  where you were on it. A start could also reload a second time into the old language from an outdated saved copy of
  your account; it now waits for the server's answer.
