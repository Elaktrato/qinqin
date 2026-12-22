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

The GitHub milestones are the plan; this section names their themes (checked 2026-12-22). Order inside a milestone
is not a commitment.

### v0.14.0

Everything planned for v0.14.0 is on develop except the last of Russian and European Portuguese, which are being
finished (2026-12-22); its issues close when develop reaches `main`. [`releases/NEXT.md`](releases/NEXT.md) has the full list.

- **Hardening and speed:** the server as a non-root user with text recognition and the speech engine as helper users
  (#574, #622), the host agent's signature check (#582), Android data kept out of device transfer (#581), the audit
  log gaps (#583), all-or-nothing sync (#587), `QINQIN_PUBLIC_URL` everywhere and restored backups that leave the old
  off-site schedule alone (#578, #579), the refactors of the 2026-12-14 audit (#585, #586, #588–#596), post-quantum
  passkeys (#423, #637) and the third security review.
- **Running a server:** provider sign-ups through the approval queue and OIDC group mapping (#379), sign-in with
  GitHub, Discord and X (#343), branding and legal pages (#339), AI provided by the administrator with monthly budgets
  (#342), problem reports from the app, API types and reference pages generated from the route table (#458), the web
  app inside the APK (#456) and the bundled data as release assets instead of in the repository (#421).
- **Languages:** the interface in Spanish, Croatian and Simplified Chinese (#146), German and Japanese checked again,
  translation review through pull requests, and dictionaries with German or Spanish meanings (JMdict, HanDeDict).
  New study languages: German for Croatian speakers (dictionary with inflection tables and separable verbs, estimated levels,
  grammar in Croatian, a course, der/die/das, whole-word lookup in the reader and the add-on, news feeds), Russian (#705: stress everywhere, the Cyrillic
  trainer, grammar, a course, theme decks, gender, aspect and case drills, the form index in the reader) and European
  Portuguese (#732: the IPA of Portugal, accent-tolerant answers, grammar, a course, theme decks, drills, the reader), with gender
  and case colours (#429), a grammar explanation language per workspace (#766) and rude meanings shown last (#789).
- **Studying:** ancient script forms of characters (#312), "Was it understood?" (#430), Kanji Kentei levels,
  tone-ranked pinyin search, typed writing cards, leech rescue, setup by study goal, listening drills (hear the tones,
  hear the pitch), sentence dictation, talking out loud with the AI partner, news feeds in the reader, audio with
  automatic subtitles, stories from your due words, recall by card type, words known over time, the weekly coach, a
  full achievement list, community achievements and a weekly group board.

### Maintenance

Technical debt and docs from the survey of 2026-12-04, worked through between the owner's own fixes while daily
driving, before v1.0:

- The owner's drawings: lotus stages, level badges and day markers (#107).

### v1.0 — ready to show others

Done when the owner has daily-driven qinqin long enough to trust it and every item on the checklist
[#425](https://github.com/Elaktrato/qinqin/issues/425) is ticked: six weeks of daily study on the phone and the
desktop, the security review and the post-quantum work done, backup and restore tested for real, a fresh server set
up from the docs alone, the Maintenance milestone empty, CI green, and a current README, roadmap, licences page and
interface in German and Japanese. Then v1.0.0 is cut.

### After v1.0

Planned, not scheduled; each issue holds the detail.

- More study languages (#201: Lithuanian, Spanish, Korean, Malay), frequency lists and CEFR estimates (#203).
- Interface languages: Chinese beyond Simplified Chinese (#143).
- Security: post-quantum signatures beyond passkeys, a watch list (#423).
- Store presence: Play Store and F-Droid (#149).

Design documents: `docs/superpowers/specs/`; plans: `docs/superpowers/plans/`.
Branching and releases: `docs/git-flow.md`; contributing: [`CONTRIBUTING.md`](../CONTRIBUTING.md).
