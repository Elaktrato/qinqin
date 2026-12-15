# Branding and legal pages (#339)

An administrator may give the server its own name, logo and accent colour, write its legal pages (terms of use,
privacy policy, imprint), and ask every person to accept the terms of use. The qinqin name and the licences stay on
About and Sources. Server: `server/internal/branding` (the stored row, the pages, the acceptances, the logo),
`server/internal/api/handlers_branding.go` (routes); migration 130.

File: `branding.json` (limits, the public answer of an unbranded server, the page kinds, the error codes, the
restriction, the audit actions, and the Markdown cases). Go: `api/contract_branding_test.go`; web:
`lib/branding/markdown.test.ts`.

## Branding

| Field | Rule |
|---|---|
| `name` | trimmed, at most 60 characters, no control characters; empty means none |
| `accentColor` | `#rrggbb` (stored lower case) or empty |
| logo | JPEG, PNG or WebP up to 5 MB, drawn again as a PNG at most 512 px on its longer side; the source bytes are never kept |

`GET /api/branding` is public: `{name, accentColor, logoUrl, pages, termsRequired, termsVersion}`. `logoUrl` is
`/api/branding/logo?v=<hash>` (cached for a year, the hash changes with the picture) or null; `pages` lists the legal
pages that have a text, in the order terms, privacy, imprint. Where the server shows its name: the sign-in screens,
the browser tab (`<page> · <name> · qinqin`; `<page> · qinqin` without a name) and the mails, which name the server
by its branded name, else by the host of its public address.

Admin routes: `GET /api/admin/branding` (the branding plus every page's translations and version),
`PATCH /api/admin/branding` (`name`, `accentColor`, `termsRequired`), `POST`/`DELETE /api/admin/branding/logo`,
`PUT /api/admin/legal/{kind}` (`translations: [{lang, body}]`, `newVersion` for the terms only; an empty list removes
the page). Each change writes `branding_changed` (with the field) or `legal_page_changed` (with the kind, the
number of languages and the terms version).

## Legal pages

A page has up to 8 translations, one per interface language tag, each 1 to 50,000 characters of Markdown (CRLF read
as LF). `GET /api/legal/{kind}?lang=<tag>` is public and answers `{kind, lang, body, updatedAt, langs, version}`:
the reader's language, else its base language, else English, else the first one written; 404 when the page has no
text.

Clients draw the text with the small Markdown subset in `branding.json` "markdown" and never as HTML: headings
(moved one level down), paragraphs with line breaks, lists, quotes, rules, strong, emphasis, code and links. A link
keeps its address only when it is `http:`, `https:`, `mailto:` or a same-site path; any other link is its text.

## Terms of use and their versions

The first text of the terms is version 1. A later save keeps the version unless the admin ticks `newVersion`;
writing the terms again after they were removed also starts a new version. Acceptance cannot be required without
terms (409 `terms_missing`), and the terms cannot be removed while it is required (same code).

When `termsRequired` is on:

- **Sign-up**: `POST /api/auth/register` carries `acceptTerms` with the current version (422 `terms_not_accepted`
  otherwise). The acceptance is recorded with the account; a sign-up waiting for approval keeps the version and is
  recorded at approval with the time of the request, if the version is still current.
- **Everyone else, administrators too**: a session whose person has not accepted the current version is restricted
  (`terms_acceptance`, 403 `terms_acceptance_required`, home `/account/terms`), after a forced password change and
  two-step enrolment. It may only sign out, read `/api/auth/me`, move its session to the cookie
  (`POST /api/auth/session/cookie`), `POST /api/account/terms {version}` (204; 409
  `terms_changed` for an old version, 409 `terms_not_required` when nothing is asked), and, for a person who declines,
  download their data (`POST /api/account/export`) and delete their account (`GET /api/account/deletion-preview`,
  `DELETE /api/account`, the passkey confirmation routes, `POST /api/account/confirm/code` for an emailed second step). Access tokens are refused while the acceptance is open.

Each acceptance is kept as `(user, version, time)`, is part of the person's backup (`account.json` `termsAccepted`)
and is deleted with the account.
