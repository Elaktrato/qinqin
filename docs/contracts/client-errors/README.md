# Client error reports (#490)

When a page breaks in the browser (a load or a component throws while SvelteKit renders it), the web app shows its
own error page ("Something went wrong on this page", Reload, Home) and reports the error to the server, which writes
one line to its log. Before #490 such a page was a bare "500 / Internal Error" with nothing in the server log.

## `POST /api/client-errors`

- **Who:** a full session (`access: user`, no access token). Signed out, the app sends nothing.
- **Body** (JSON, at most 2 KiB, decoded strictly: an unknown member or trailing data is 400 `bad_request`):

  | Field | Form |
  |---|---|
  | `route` | the SvelteKit route id, `^/[A-Za-z0-9_\-/\[\]().=]{0,199}$` (`/grammar/[...rest]`); never the address, so no ids and no query. `/[unknown]` when no route matched |
  | `name` | the error's name, `^[A-Za-z][A-Za-z0-9_]{0,63}$` (`TypeError`); `Error` for an odd one, `NonError` for a thrown value that is not an error |
  | `message` | the error's message, scrubbed (below), at most 300 characters; `""` for a thrown value that is not an error |
  | `version` | the web app's build id, `^[A-Za-z0-9._+-]{1,64}$` |
  | `client` | `web`, or `android` inside the Android app |

  A field out of its form is 400 `bad_request` (the whole report is refused). Over 2 KiB is 413 `too_large`.
- **Rate:** at most 20 reports an account in a rolling hour (a refused body does not count); the 21st is 429
  `rate_limited` with `Retry-After`.
  The app itself sends at most 5 a page load and the same error once.
- **Answer:** 204, no body. The server writes one line, nothing else of the request (no address, no account):

  ```
  client error: TypeError on /grammar/[...rest] (android 8701c119.mio2k3x1): "Cannot read properties of undefined (reading 'best')"
  ```

- **Maintenance:** class `allow` (it only writes a log line).

## Scrubbing (`scrub.json`)

The message may hold what the person was looking at, so both sides scrub it (the server again, whatever the client
sent): addresses become `<url>`, email addresses `<email>`, every run of digits `#`, every run of characters
outside printable ASCII one `…` (the learner's text: a sentence, a name), control characters and white space one
space; trimmed; at most 300 characters (trimmed again after the cut). Scrubbing a scrubbed message changes nothing.

## Fixtures

- `scrub.json`: messages and what they become. Go: `server/internal/clienterror/clienterror_test.go`; web:
  `apps/web/src/lib/errors/report.test.ts`.
- `reports.json`: bodies the server takes (with their log line) and refuses. Go:
  `server/internal/api/handlers_client_errors_test.go`; web: `report.test.ts` (the app builds only this shape).

The web side: `apps/web/src/hooks.client.ts` (`handleError`: no report for a 404 or a failed start the boot retry
reloads), `lib/errors/report.ts`, `routes/+error.svelte`.
