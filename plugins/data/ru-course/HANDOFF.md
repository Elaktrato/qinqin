# Handoff: R16 Russian course (#725), paused 2026-12-21

Paused at the owner's usage limit. Branch `feature/725-ru-course`, draft PR.

## Done
- Engine (contract 244): `text.titleReading`/`text.reading`, stressed example readings (stress languages only, checked
  to strip to the text), `skip` (written forms the fill leaves out), `grammarLanguages` → grammar lesson `in`.
  Fixtures in `docs/contracts/courses/{pack,fill}.json` (seen red against develop), README, CHANGELOG, version 244.
- Web: StressedText in NotePage and ReadingStep (no ruby for in-word readings, text lines kept with pre-line, study
  font from `lang`), `grammarIn` (German grammar lesson in a German interface), "≈ A1" said once on the roadmap. Tests
  added (flow, readingText, NotePage DOM, roadmap, courses decoder); svelte-check and eslint clean.
- `plugins/data/ru-course`: manifest, LICENSE, ATTRIBUTION.md, REVIEW.md (rounds 1–3 written up), course.json.
- Tests: `TestBundledCourses` entry for ru-course (en+de everywhere), `TestBundledCoursesRealFill` covers Russian
  (form index reload; an unknown word counts once; capitals deduped). Real fill passes after round 3: 0 unplaced,
  every A1/A2 text ≤ 4 new words.
- Docs: plan rulings R16.1–R16.8 (end of §8), sources.md, plugins/data/README.md, wiki Courses.md, NEXT.md, Dockerfile.
- e2e spec `apps/web/e2e/screenshots/russian-course.spec.ts` + fixtures `e2e/fixtures/russian-course`.

## Review rounds (teachers ×2, German reviewers ×2, adjudicator; scripts in the builder's scratchpad, not committed)
- Round 1: many points, all applied; Round 2: 13 blocking applied; Round 3: 3 blocking applied, open: only
  "добрый вечер" unstressed (ru-words data follow-up, not a course point).
- Round 4 was started but NOT applied (results may be lost with the scratchpad).

## Left / next steps
1. Run one more review round on the whole course (round 4) with the same personas (plan §4); apply; repeat until no
   blocking point. The course source is `course.json` itself now (edit it directly; keep `reading` = text + U+0301).
2. After any course change: rebuild a local DB (russianpacks build/forms/frequency/levels from the OpenRussian clone at
   `50e210c` + `data-2026-12-21/words-levels.csv`, then `qinqin seed`) and run
   `QINQIN_COURSE_DB=<db> go test -run 'TestBundledCoursesRealFill/ru-course' -v ./internal/courses/`.
3. Regenerate the 18 screenshot baselines (`ru-course-{roadmap,note,reading}`; Day/Night phone/desktop en, Day phone
   de/ja) with CfT 160: `QINQIN_E2E_CHROMIUM=.../chrome-headless-shell npx playwright test -c e2e --project=screenshots
   screenshots/russian-course.spec.ts --update-snapshots=missing`. Baselines are not committed yet (course changed after
   the last run).
4. Update REVIEW.md with the final round, re-check ContractVersion 244 is still free, merge origin/develop, push, mark
   the PR ready, wait for CI.
