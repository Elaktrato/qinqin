# docs/superpowers: working documents

This folder holds the dated working documents of past work: design specs, plans, handoffs and directions. Each one
was written for one piece of work at one point in time and is kept as history. They are **not** the current state of
the code, and they are not updated when the code changes: a spec or plan may describe something that was built
differently, renamed or removed later.

## Where the current state lives

- **The wiki** ([`docs/wiki/`](../wiki/)): how qinqin works for users, administrators, client builders and
  developers. Start with [Architecture overview](../wiki/Architecture-overview.md),
  [Project layout](../wiki/Project-layout.md) and [Development](../wiki/Development.md).
- **The architecture records** ([`docs/architecture/`](../architecture/README.md)): the rules of the code's
  structure and how each is enforced.
- **The contracts** ([`docs/contracts/`](../contracts/README.md), entry point
  [`overview.md`](../contracts/overview.md)): the rules every client and the server share, with JSON fixtures the
  tests decode.
- **The release notes** ([`docs/releases/`](../releases/)): what each version changed.

When a document here and one of those disagree, the code, the architecture records, the contracts and the wiki are
right.

## Searching

The root [`.ignore`](../../.ignore) leaves this folder out of ripgrep and the search tools built on it (the coding
agents' included), so a search for a name finds the code and the current docs, not a stale plan (#477). `git grep`
and GitHub's search still find these files, and `rg --no-ignore-dot` searches them too. Do not follow a plan found
here unless an issue points to it ([`AGENTS.md`](../../AGENTS.md)).

## Writing here

New specs, plans and handoffs may still be written here, under the folder and file names below. They are history from
the day they are written: what stays true moves into the wiki, the architecture records or the contracts.

## What is in this folder

| Folder | Contents |
| --- | --- |
| [`specs/`](specs/) | Design specs: what a feature or a milestone should be, agreed with the owner before it was built (`<date>-<topic>-design.md`). `specs/assets/` holds their mock-ups. |
| [`plans/`](plans/) | Implementation plans: milestone plans (`<date>-v<version>-plan.md`) and one plan per issue (`<date>-<issue>-<topic>.md`), written against the code as it was when the work started. |
| [`handoffs/`](handoffs/) | Handoffs between runs: where a run stopped, what was left and the rules the next run followed. |
| [`directions/`](directions/) | Briefs for early runs (v0.3.0 to the visual rework). |
| [`checklists/`](checklists/), [`measurements/`](measurements/), [`screenshots/`](screenshots/) | Device checklists, measurements and screenshots taken for one piece of work. |

The date in a file name is the day it was written. A file can say at its top that it was later renamed, renumbered
or folded into another milestone: that note wins over its name.

## The latest documents per version

The milestone spec, the milestone plan and the last handoff of each recent version. The per-issue plans of a version
are the plans dated between its milestone plan and its final handoff.

| Version | Spec | Plan | Handoff |
| --- | --- | --- | --- |
| v0.9.0 (courses) | [`2026-11-24-courses-design.md`](specs/2026-11-24-courses-design.md): the courses design the milestone plan builds on | [`2026-11-26-v0.9.0-plan.md`](plans/2026-11-26-v0.9.0-plan.md) | [`2026-11-29-v090.md`](handoffs/2026-11-29-v090.md), with the prompt for the local run that finished it, [`2026-11-29-v090-local-prompt.md`](handoffs/2026-11-29-v090-local-prompt.md) |
| v0.10.0 (daily use, your own material, community, administration and security) | None: the milestone had no design spec; its plans and the issues carry the decisions | [`2026-11-27-v0.10.0-plan.md`](plans/2026-11-27-v0.10.0-plan.md), and [`2026-11-27-v0.11.0-plan.md`](plans/2026-11-27-v0.11.0-plan.md), the former v0.11.0 milestone, folded into v0.10.0 on 2026-12-01 | [`2026-12-03-v0100.md`](handoffs/2026-12-03-v0100.md) (final); the run's progress record is [`2026-12-02-v0100-progress.md`](handoffs/2026-12-02-v0100-progress.md) |
| v0.11.0 (the phone-first redesign, speaking and sound) | [`2026-11-30-v0.11.0-redesign-design.md`](specs/2026-11-30-v0.11.0-redesign-design.md), with its canvas in [`specs/assets/2026-11-30-v0.11.0-canvas/`](specs/assets/2026-11-30-v0.11.0-canvas/) | [`2026-11-30-v0.11.0-plan.md`](plans/2026-11-30-v0.11.0-plan.md) (written as v0.12.0, renumbered on 2026-12-01) | [`2026-12-08-v0110.md`](handoffs/2026-12-08-v0110.md) (final, the release prep); the run's record is [`2026-12-05-v0110.md`](handoffs/2026-12-05-v0110.md), with its addendum |
| v0.12.0 (the natural voice, Say it's sound waves, fixes from daily use) | None: the decisions are in [record 0012](../architecture/0012-server-speech-engine.md) and the plan | [`2026-12-09-kokoro-speech-pack.md`](plans/2026-12-09-kokoro-speech-pack.md) (the natural voice); the fixes have per-issue plans dated 2026-12-08 | [`2026-12-10-v0120.md`](handoffs/2026-12-10-v0120.md) (final, the release prep) |
| v0.13.0 (clean code, photo lookup, PDF, video and the widget) | None: the issues and the plan carry the decisions | [`2026-12-12-v0.13.0-plan.md`](plans/2026-12-12-v0.13.0-plan.md) | [`2026-12-13-v0130.md`](handoffs/2026-12-13-v0130.md) (the run) and [`2026-12-15-v0130-release.md`](handoffs/2026-12-15-v0130-release.md) (the release prep) |
| v0.14.0 (Russian, European Portuguese and German; Croatian, Spanish and Simplified Chinese interfaces; running a server) | None: the issues and the plan carry the decisions | The milestone's issues | [`2026-12-23-v0140-release.md`](handoffs/2026-12-23-v0140-release.md) (the release prep) |
| v0.15.0 (Korean, Spanish, Lithuanian, Malay, English, French and Italian; practice exams; specialised courses) | None: the issues and the plan carry the decisions | The issues #206, #209, #210, #659 | [`2026-12-26-v0150-release.md`](handoffs/2026-12-26-v0150-release.md) (the release prep) |

v0.10.1 is v0.10.0 with a build fix and has no documents of its own here ([release notes](../releases/v0.10.1.md)).
