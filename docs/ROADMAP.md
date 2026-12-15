# Roadmap

Issues are the source of truth for work; this file is the narrative index. Milestones
group issues by release, labels by area (`backend`, `web`, `mobile`, `flashcards`,
`plugin`, `data`, `ci`, `dx`, `deferred`, `blocked`). The release notes are in
[`releases/`](releases/); notes for the next release collect in [`releases/NEXT.md`](releases/NEXT.md).

## Shipped

- **v0.13.0** — photo lookup, PDFs and videos with subtitles in the Reader, the Android widget and Android 17,
  new starts for the Chinese and Japanese courses, the group dashboard, maintenance around updates, comprehension
  questions and the fixes of the second security review (#424) ([notes](releases/v0.13.0.md)).
- **v0.12.1** — v0.12.0 built with Go 1.27.5 and golang.org/x/net v0.64.0 (six security fixes)
  ([notes](releases/v0.12.1.md)).
- **v0.12.0** — the natural voice (the server speaks Japanese and Chinese with the Kokoro models from packs an
  administrator installs), Say it's sound waves, a faster Home and a round of fixes from daily use
  ([notes](releases/v0.12.0.md)).
- **v0.11.0** — the phone-first redesign (five places, the Day and Night themes, a shared component
  library), speaking and sound, pitch accent, Anki import, profiles, a notifications inbox, a Server admin area and
  offline dictionaries and cards ([notes](releases/v0.11.0.md)).
- **v0.10.1** — the v0.10.0 content with the release build fixed; the first published release of the v0.10 line
  ([notes](releases/v0.10.1.md)).
- **v0.10.0** — learning together (groups, friends, shared decks, journals, books and mnemonics, corrections, classes,
  challenges, activity feed) and running a server for others (permissions, safety, sign-in services, passkeys,
  backups, updates, health, quotas, metrics, the security review #330); tagged, but no GitHub Release of its own
  ([notes](releases/v0.10.0.md)).
- **v0.9.0** — courses, drills, graded readers, the browser add-on, own Yomitan dictionaries, German and Japanese
  interface ([notes](releases/v0.9.0.md)).
- **v0.8.0** — the beginner experience and the first Android app: placement, the writing-system trainer, Starter mode,
  hints and pictures, example sentences, study reminders and the version check ([notes](releases/v0.8.0.md)). The
  pre-releases `v0.8.0-alpha.1` and `v0.8.0-alpha.2` came before it.
- **v0.7.0** — not released separately; its Android work shipped in v0.8.0 (the only artifact is the unpublished draft
  `v0.7.0-alpha.1`) ([notes](releases/v0.7.0.md)).
- **v0.6.0** — the architecture clean-up (#190): one pack system, domain packages, the study data layer, one state
  model, core features with language profiles; AI conversation and example sentences ([notes](releases/v0.6.0.md)).
- **v0.5.0** — study improvements, the Japanese lemmatizer, the grammar packs, the phone bottom bar and the wiki
  ([notes](releases/v0.5.0.md)).
- **v0.4.1** — one compose file, a GitHub Release for every tag, the bundled packs installed at the first start
  ([release](https://github.com/Elaktrato/qinqin/releases/tag/v0.4.1); no notes file).
- **v0.4.0** — web and server ready for Android: data packages and the paged sync pull, the contracts, a translatable
  interface, weekly milestones, a bootstrap administrator ([tag](https://github.com/Elaktrato/qinqin/tree/v0.4.0); no
  notes file).
- **v0.3.0** — accounts, backup, offline study and the shared-data contracts ([notes](releases/v0.3.0.md)).
- **v0.2.0** — the study experience and the journal with AI ([notes](releases/v0.2.0.md)).
- **v0.1.0** — the Go backend with the bundled dictionaries and the SvelteKit web app
  ([release](https://github.com/Elaktrato/qinqin/releases/tag/v0.1.0); no notes file).

## History

How the early releases came together; the release notes and the handoffs in `docs/superpowers/handoffs/` hold the
detail.

- **After v0.1.0** the flashcards grew in three rounds (decks, FSRS from review events, level sessions, the mastery
  map, Word Salad, writing and tone cards, streaks; #25), beside the reader and library with hover lookup, the
  activity heatmap, the Sources page, the Stats page and the HSK 3.0 and JLPT level lists.
- **v0.2.0 and v0.3.0** were planned as two milestones (study experience; journal and AI) and shipped together as
  v0.2.0. v0.3.0 then added accounts (#64), login rate limiting (#86), the learner's local day (#84), backup (#61),
  the installable app (#79), reverse and cloze cards (#65), the first `docs/contracts/` for the Android client, a
  stretch batch (daily goals, notes, radicals, unknown-word highlighting, tokens, the weekly summary, lookup history)
  and the wiki (#80).
- **v0.4.0** prepared the web app and the server for Android (#85, #93, #109, #73, #94); the earlier "Future" list
  (the plugin SDK #39, pack and language management #40 #41, level packs #42, audio packs #43, the FSRS optimizer
  #44, grammar lessons #47, activity statistics #48) was done by then.
- **v0.5.0** was the visual rework (#95: themes, fonts, base components, every page rebuilt), with the study batch
  (#131, #132, #165) and the pre-Android hardening (#166) on develop before v0.6.0.
- **v0.6.0** was the architecture clean-up (#190) in three phases, with the decision records in
  `docs/architecture/`.
- **v0.7.0** (Android, #200) moved into v0.8.0; the Android app is the web app in a Capacitor shell
  (`docs/superpowers/specs/2026-11-23-android-shell-design.md`).
- **v0.10.0** was once the v1.0.0 milestone; the owner renamed it on 2026-11-27: v1.0.0 comes when the owner is
  satisfied, not at a fixed point.

## The road ahead

The GitHub milestones are the plan; this section names their themes (checked 2026-12-15). Order inside a milestone
is not a commitment.

### v0.14.0

Hardening and speed, already on develop: the server as a non-root user with text recognition as a helper user (#574),
the host agent's signature check (#582), Android data kept out of device transfer (#581), the audit log gaps (#583),
all-or-nothing sync (#587), `QINQIN_PUBLIC_URL` everywhere and restored backups that leave the old off-site schedule
alone (#578, #579), and the first refactors from the 2026-12-14 audit (#585, #588, #589, #591, #596). In progress or
planned beside them (2026-12-15): the speech engine as the helper user (#622), the rest of the audit's refactors (#586,
#590, #592–#595), provider sign-ups through the approval queue and OIDC group mapping (#379), branding and legal pages
(#339), API types generated from the route table for the remaining routes (#458), the web app inside the APK (#456), the
bundled data as release assets instead of in the repository (#421) and AI provided by the administrator (#342, first an
idea), with the v1.0 checks an agent can run (an update from the previous release, the German and Japanese interface,
the licences page).

### Maintenance

Technical debt and docs from the survey of 2026-12-04, worked through between the owner's own fixes while daily
driving, before v1.0:

- The owner's drawings: lotus stages, level badges and day markers (#107).
- Privacy clean-up (no issue yet; found while building the natural voice): the lexicon errors that still quote a
  form or a search text (`server/internal/lexicon`: `search.go`, the best-entry lookups in `lexicon.go`,
  `compounds.go`) should name a count instead, as `Store.Pinyin`'s errors now do.

### v1.0 — ready to show others

Done when the owner has daily-driven qinqin long enough to trust it and every item on the checklist
[#425](https://github.com/Elaktrato/qinqin/issues/425) is ticked: six weeks of daily study on the phone and the
desktop, the security review and the post-quantum work done, backup and restore tested for real, a fresh server set
up from the docs alone, the Maintenance milestone empty, CI green, and a current README, roadmap, licences page and
interface in German and Japanese. Then v1.0.0 is cut.

### After v1.0

Planned, not scheduled; each issue holds the detail.

- New study languages (#201: Russian, Lithuanian, Spanish, European Portuguese, Korean, Malay), frequency lists and
  CEFR estimates (#203), gender and case colours (#429).
- Interface languages: Chinese (#143, #146).
- Study and reading: pronunciation feedback stages 3 and 4 (#430), ancient script forms (#312), Mandarin recordings
  (#237).
- Accounts: more sign-in providers (#343).
- Security: post-quantum signatures, a watch list (#423).
- Store presence: Play Store and F-Droid (#149).

Design documents: `docs/superpowers/specs/`; plans: `docs/superpowers/plans/`.
Branching and releases: `docs/git-flow.md`; contributing: [`CONTRIBUTING.md`](../CONTRIBUTING.md).
