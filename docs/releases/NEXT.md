# qinqin: next release

Notes collected for the next release; they move into its `vX.Y.Z.md` when it is cut. v0.12.0's are in
[`v0.12.0.md`](v0.12.0.md).

## Upgrading

(nothing yet)

## Security

- **Go 1.27.5.** The server is built with Go 1.27.5, which fixes six standard-library issues (GO-2026-7037, -7038,
  -7039, -7049, -7051 and -7052: excessive memory or CPU use in `net/http`, `mime/multipart` and `encoding/json`, and an
  HTTPS-proxy connection-pooling issue), and with golang.org/x/net v0.64.0, which fixes the same IDNA issue in that module. Building from source needs Go 1.27.5 or newer.
