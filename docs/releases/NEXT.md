# qinqin: next release

Notes collected for the next release; they move into its `vX.Y.Z.md` when it is cut. v0.12.1's are in
[`v0.12.1.md`](v0.12.1.md).

## Upgrading

(nothing yet)

## Changed

- **Pitch accents from Wiktionary (#451):** a second Japanese pitch-accent pack, `wiktionary-pitch` (CC BY-SA 4.0,
  Wiktionary contributors), built from the kaikki.org Japanese extract by `scripts/fetch-wiktionary-pitch.sh` once a
  maintainer pins the extract. With both packs installed UniDic's accent is shown where UniDic has the reading, and
  Wiktionary fills the readings it lacks. Not bundled yet (see [Data and licences](https://github.com/Elaktrato/qinqin/wiki/Data-and-licences#pitch-accents-from-wiktionary)).
- **Natural voice wording.** Server admin's **Speech** tile is now called **Natural voice**, like its page, Settings and
  Sources (German „Natürliche Stimme", Japanese 「自然な音声」). After **Empty cache** the note reads "The clip cache has been
  emptied." In Japanese, Settings → Sound and speaking's section is now 「自然な音声（サーバーで作成）」; in German, Say it's
  model label is „Vorlage · natürliche Stimme" and its privacy line says the server „erzeugt" the voice.

## Dependencies

Every dependency at its newest version on 2026-12-11 (record: `docs/superpowers/plans/2026-12-11-deps-upgrade.md`);
no major version moved; two tests were adapted to jsdom 31.2, which now behaves like a browser (matchMedia, pointer capture).

- **Go modules:** anthropic-sdk-go 2.21.0, golang.org/x/net 0.65.0, x/crypto 0.61.0, x/image 0.49.0, x/text 0.45.0,
  x/sys 0.51.0; Go stays 1.27.5 (the newest release).
- **Web:** Playwright 1.66.0 (Chromium 160 for the end-to-end tests), SvelteKit 3.5.2, Vite 8.4.2, jsdom 31.2.0,
  @axe-core/playwright 4.14.1. TypeScript stays 6 (svelte-check 4 does not take 7 yet).
- **Android:** Capacitor 9.1.1, the Android Gradle Plugin 9.5.3, Gradle 9.9.4, androidx.webkit 1.18.0.
- **Speech engine:** siphasher 1.0.5 (`ort` 2.0.0-rc.15 and jpreprocess 0.17.0 are already the newest).
- **Image:** Node 26.15.0 for the web build stage; the Go build stage moves to `golang:1.27-alpine3.25`.
- **CI:** govulncheck v1.11.0. Every action was already at its newest release.
