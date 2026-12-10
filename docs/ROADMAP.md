# Roadmap

Issues are the source of truth for work; this file is the narrative index. Milestones
group issues by release, labels by area (`backend`, `web`, `mobile`, `flashcards`,
`plugin`, `data`, `ci`, `dx`, `deferred`, `blocked`). The release notes are in
[`releases/`](releases/); notes for the next release collect in [`releases/NEXT.md`](releases/NEXT.md).

## Shipped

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

The GitHub milestones are the plan; this section names their themes (checked 2026-12-07). Order inside a milestone
is not a commitment.

### Next release

- **The natural voice** (owner decisions 2026-12-09; [record 0012](architecture/0012-server-speech-engine.md)): the
  server speaks Japanese and Chinese with the Kokoro models in a speech sidecar, from packs an administrator installs
  from pinned sources; learners choose the voice in Settings → Sound and speaking, and it reads every play button that
  would otherwise use the device voice, on Android before the phone's own voice. The engine, the packs, the API, the
  settings, the admin pages, Say it's model wave from the natural voice (Play the model playing the same clip) and the
  play buttons are built; the branch carries #519 (Say it waveforms) merged in until #519 lands in `develop`. Spanish
  stays on the device voice (every Spanish front end is GPL espeak-ng).

### Maintenance

Technical debt and docs from the survey of 2026-12-04, worked through between the owner's own fixes while daily
driving, before v1.0:

- Checks: lint, format and race checks in CI (#410); the add-on and Android unit tests and a coverage report (#416).
- Docs: an architecture overview (#412), this roadmap and the contributor files (#414).
- Security and platform: a second independent security review (#424); Capacitor 9 and Gradle 9 for Android (#426).
- Data: review the short card meanings from JMdict (#383) and OpenJLPT's JMdict corrections (#374).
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
- Study and reading: pronunciation feedback stages 3 and 4 (#430), AI comprehension questions (#235), ancient script
  forms (#312), Mandarin recordings (#237).
- Accounts and administration: more sign-in providers (#343), OIDC group mapping (#379), maintenance mode around an
  update (#380), a group dashboard (#382), branding and legal pages (#339), dictionary scope follow-ups (#381),
  admin-provided AI (#342, an idea).
- Code: split the API package and the large screens (#417, #418), contract checks and generated types (#419), one
  server config (#420), bundled data out of the git history (#421), post-quantum signatures (#423).
- Store presence: Play Store and F-Droid (#149).

Design documents: `docs/superpowers/specs/`; plans: `docs/superpowers/plans/`.
Branching and releases: `docs/git-flow.md`; contributing: [`CONTRIBUTING.md`](../CONTRIBUTING.md).
