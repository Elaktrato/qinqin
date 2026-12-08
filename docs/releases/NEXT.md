# qinqin: next release

Notes collected for the next release; they move into its `vX.Y.Z.md` when it is cut. v0.11.0's are in
[`v0.11.0.md`](v0.11.0.md).

## Upgrading

(nothing yet)

## Fixed

- Home no longer waits for the server every time the app opens: the app and Home show at once from what the device
  saved last time for your sign-in (account, workspaces, features, study data and history) and refresh behind it;
  the installed app also opens its pages without asking the network first. On a slow phone connection Home appears
  in a fraction of the time it took before (#485).
