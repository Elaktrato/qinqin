# Prompt for the local agent: finish v0.9.0

Paste everything below the line into a Claude Code session started in the qinqin checkout on the owner's machine.

---

You are finishing qinqin's v0.9.0 milestone (GitHub milestone 8) on the owner's machine. A cloud run built most of it;
the owner stopped that run to finish the rest here, where the real devices, Docker and the owner's own files are.

**Read first, completely:**
1. `docs/superpowers/handoffs/2026-11-29-v090.md`: the state, the rulings, the open decisions, the local follow-up
   list and the builder brief (§8). Follow that brief for every change.
2. `docs/superpowers/plans/2026-11-26-v0.9.0-plan.md`: the milestone plan and the owner's decisions.
3. The plan of any issue you touch (`docs/superpowers/plans/2026-11-2[78]-<issue>-*.md`), and the issue on GitHub with
   all its comments. "Owner decisions" comments override the issue body.

**Branches:** `feature/v0.9.0` is the integration branch. Work in one branch per issue made from it, merge back with
`--no-ff` once the full gates pass on the merged state, and push `feature/v0.9.0`; PR #344 runs CI. Never force-push and
never touch `main` except through the release steps. Ask the owner before anything that is hard to undo.

**Gates on the merged state before every push:**
- Go: `cd server && gofmt -l . ; go vet ./... && go test -count=1 ./...`.
- Web (in `apps/web`): `npm ci`, `npm run check` (0 errors), `npm run build`, `npx vitest run` and
  `npm run e2e -- --trace off`. The repo forbids retries, so a flaky test is fixed, never retried.
- Scripts: `node --test scripts/*.test.mjs`, `node scripts/gen-api-docs.mjs --check` and
  `git grep -n '^<<<<<<< '` (it must be empty).
- After every merge, check that the CHANGELOG top heading equals `ContractVersion` in `server/internal/api/version.go`.

**Do, in this order:**
1. **#299 Yomitan import.** If it is still open (see the handoff, §6), finish and merge it.
   - Then test it with the owner's real Yomitan dictionary: ask the owner for the file and follow the plan's "Local follow-up".
   - Report what passed. Fix what didn't, with a test.
2. **#58 browser add-on.** Check out `feature/v090-58-browser-addon` (head `8a2d3598`, partly done) and merge `feature/v0.9.0` into it.
   - Finish it per its plan and the issue's owner decisions:
     - MV3 for Chrome and Firefox;
     - a revocable token, never the password, and a narrow CORS rule;
     - hover lookup that follows the reader's rules, and add to deck with the page sentence;
     - only the hovered sentence is sent;
     - no page overlay, no store publishing, a zip artifact.
   - Test what you can in headless Chromium, then load it in real Chrome and Firefox with the owner. Renumber its contract on merge.
3. **#144 German, then #145 Japanese interface catalogues.**
   - German: du, standard German, `de`. Japanese: です/ます, standard kanji (復習).
   - FSRS, Anki and PWA stay in English.
   - Translate every string in `apps/web/src/lib/i18n/messages/en.json`, the strings of #58 included.
   - Review: two native-teacher reviewer agents per language, at high reasoning, acting as experienced teachers. Apply their findings and keep the notes.
   - Check every screen at 360 px in both languages for overflow.
   - Only one text-heavy task at a time.
4. **The local follow-up list** (handoff §5). Work through it with the owner: Android APK and emulator, the two CI
   artifacts, Docker, phone hand checks, seeded checks, real AI keys and the JLPT base list licence. Record each result
   (passed, fixed, or why not) in a new section of the handoff.
5. **Independent review** of the whole `feature/v0.9.0` branch against `develop`, by the strongest available model. Use
   fresh reviewer agents that get the code, not this summary. Verify each finding, then fix the confirmed ones in a fix
   wave with tests.
6. **Release notes.** Write `docs/releases/v0.9.0.md` from `docs/releases/NEXT.md`: what's new, the upgrade note
   (`qinqin seed` after upgrading; old Starter cards have no pinned reading) and what an upgrade wipes.
7. **Release.** When CI on PR #344 is green, and only with the owner's go-ahead:
   1. Merge PR #344 into `develop`.
   2. Branch `release/0.9.0`, bump the version, and merge `--no-ff` into `main`.
   3. Tag `v0.9.0` and merge back into `develop`.
   4. Let the owner push the tag if they prefer.

**Always:**
- Close each issue with a short summary comment once its merge is green in CI.
- Content and translations are reviewed by teacher agents, never left for the owner. The owner reviews later.
- No secrets, tokens or passwords in logs, commits or fixtures.
- Licensing first.
- Phone first.
- Report honestly: what was verified, what wasn't, and anything not done test-first.

When v0.9.0 is released, stop. The owner is taking a break before v0.10.0.
