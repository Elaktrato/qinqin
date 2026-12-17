# Security policy

## Reporting a vulnerability

Please report security problems **privately**, never in a public issue, discussion or pull request.

Use GitHub's private vulnerability reporting: on [Elaktrato/qinqin](https://github.com/Elaktrato/qinqin), open the
**Security** tab and choose **Report a vulnerability**. Only the maintainers see the report.

A good report names the version (Settings → Admin → Updates, or `GET /api/version` while signed in), what an attacker needs (no
account, a user account, a group admin, an administrator, a crafted file), the steps or a proof of concept, and
what it gives them. Please test only against an instance you run yourself, and do not read or change other people's
data.

## Supported versions

Only the **latest release line** gets security fixes: the newest `v*` release on the
[Releases page](https://github.com/Elaktrato/qinqin/releases) and its image `ghcr.io/elaktrato/qinqin:v<version>`.
A fix ships as a new release; older releases are not patched. Builds of `develop` and `main` between releases are
covered in the sense that the fix lands there first.

## What to expect

- **Acknowledgement** of your report, usually within a week.
- **Assessment and fix**: we confirm the problem with a reproducer or a failing test, fix it with a regression test
  and agree a disclosure date with you.
- **Advisory and credit**: a GitHub security advisory is published with the fixed release, and the release notes list
  the fix. You are credited by the name you choose, unless you prefer not to be.

## Out of scope

- Problems that need the instance's `QINQIN_SECRET`, its data volume or a shell in its container.
- An administrator using powers the role is meant to have (see the threat model below).
- Self-hosting choices outside qinqin: the reverse proxy, TLS, the host and its Docker daemon (the
  [hardening guide](docs/wiki/Admin-hardening.md) says what qinqin expects of them).
- Volumetric denial of service, missing best-practice headers without a demonstrated impact, and reports from
  automated scanners without a working attack.
- Third-party services qinqin talks to (AI providers, identity providers, mail, push, storage) themselves.
- A compromised client device or browser, or physical access to an unlocked phone.
- Self-builds with changed code or with build arguments other than the documented `WITH_*` switches, and forks.
- Licence questions about data packs: open a normal issue.

What qinqin protects, from whom, and where the boundaries are: [docs/security/threat-model.md](docs/security/threat-model.md).
