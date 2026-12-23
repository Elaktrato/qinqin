#!/usr/bin/env node
// The coverage report of the topic labels (#220): per level, the share of a
// level list's words that have a topic (the lookup rule of
// docs/contracts/topics/README.md), on the shipped labels files.
//
//   node scripts/topic-coverage.mjs [--ja-list <levels.json>] [--ru <dir>] [--pt <dir>] [--es <dir>] [--ko <dir>] [--missing]
//
// Chinese: HSK 1-4 of plugins/data/hsk-words. Japanese: ≈ N5-N3 of
// plugins/data/jlpt-words (#219) or --ja-list. Russian (#723): A1-B1 of
// ru-levels from --ru <dir> (a russianpacks build with ru-words and
// ru-levels; neither is in git), each row counted through the ru-words
// entry it resolves to (the first of its written form), as the course
// fill reads the labels. Portuguese (#747): ≈ A1-≈ B1 of pt-levels from
// --pt <dir> (a portuguesepacks build with pt-words and pt-levels), counted
// through the pt-words entry each row resolves to. Spanish (#207): ≈ A1-≈ B1
// of es-levels from --es <dir> (a spanishpacks build with es-words and
// es-levels), the same rule. Korean (#209): Beginner
// and Intermediate of ko-levels from --ko <dir> (a directory with the
// unpacked ko-words and ko-levels packs), each row counted through a
// ko-words entry of its form and reading, a beginner or intermediate one
// first. --missing prints the words without a topic.
// Rerun it whenever a list or the labels change.
import { existsSync, readFileSync } from 'node:fs';
import { dirname, join, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';
import { KO_LEVELS, coverage } from './topics-lib.mjs';

const root = resolve(dirname(fileURLToPath(import.meta.url)), '..');
export const LEVELS = { zh: ['HSK 1', 'HSK 2', 'HSK 3', 'HSK 4'], ja: ['≈ N5', '≈ N4', '≈ N3'], ru: ['A1', 'A2', 'B1'], pt: ['≈ A1', '≈ A2', '≈ B1'], es: ['≈ A1', '≈ A2', '≈ B1'], ko: ['Beginner', 'Intermediate'] };
export const LISTS = { zh: join(root, 'plugins/data/hsk-words/levels.json'), ja: join(root, 'plugins/data/jlpt-words/levels.json') };

/** Russian: the ru-levels file of a russianpacks build and the key of the ru-words entry each row resolves to (Portuguese:
 * pt-levels and pt-words of a portuguesepacks build, the same rule). */
function fromBuild(dir, words = join(dir, 'ru-words', 'dictionary.json'), list = join(dir, 'ru-levels', 'levels.json')) {
	if (!existsSync(list) || !existsSync(words)) return null;
	const first = new Map();
	for (const w of JSON.parse(readFileSync(words, 'utf8')).entries) if (!first.has(w.written)) first.set(w.written, w.key);
	return { list, keyOf: (e) => first.get(e.form) ?? '' };
}

/** Korean: the ko-levels file and, for a row, the ko-words entry of its form (and standard pronunciation, when the row
 * gives one), a beginner or intermediate entry first, as the labels name them; the server ranks homographs itself. */
function koBuild(dir) {
	const list = join(dir, 'ko-levels', 'levels.json');
	const words = join(dir, 'ko-words', 'dictionary.json');
	if (!existsSync(list) || !existsSync(words)) return null;
	const byForm = new Map();
	for (const w of JSON.parse(readFileSync(words, 'utf8')).entries) byForm.set(w.written, [...(byForm.get(w.written) ?? []), w]);
	const pron = (w) => w.readings?.find((r) => r.type === 'pron')?.value;
	const keyOf = (e) => {
		const ws = (byForm.get(e.form) ?? []).filter((w) => !e.reading || pron(w) === e.reading);
		return (ws.find((w) => KO_LEVELS.includes(w.attrs?.level)) ?? ws[0])?.key ?? '';
	};
	return { list, keyOf };
}

/** The coverage rows of one language's shipped labels against a levels file (Russian, and Portuguese with `build`: a
 * build directory), or null when the list is missing. */
export function report(lang, listPath = LISTS[lang], { build = ['ru', 'pt', 'es', 'ko'].includes(lang) } = {}) {
	if (!listPath) return null;
	const ru = !build ? null : lang === 'ko' ? koBuild(listPath) : lang === 'ru' ? fromBuild(listPath) : fromBuild(listPath, join(listPath, `${lang}-words`, 'dictionary.json'), join(listPath, `${lang}-levels`, 'levels.json'));
	if (build && !ru) return null;
	const path = ru ? ru.list : listPath;
	if (!existsSync(path)) return null;
	const file = JSON.parse(readFileSync(join(root, 'server/internal/topics/labels', `${lang}.json`), 'utf8'));
	const levels = JSON.parse(readFileSync(path, 'utf8'));
	levels.levels = levels.levels.filter((l) => LEVELS[lang].includes(l.name));
	return coverage(levels, file, ru?.keyOf);
}

function main() {
	const a = process.argv.slice(2);
	const i = a.indexOf('--ja-list');
	const r = a.indexOf('--ru');
	const p = a.indexOf('--pt');
	const e = a.indexOf('--es');
	const k = a.indexOf('--ko');
	const paths = { zh: LISTS.zh, ja: i >= 0 ? a[i + 1] : LISTS.ja, ru: r >= 0 ? a[r + 1] : '', pt: p >= 0 ? a[p + 1] : '', es: e >= 0 ? a[e + 1] : '', ko: k >= 0 ? a[k + 1] : '' };
	for (const lang of ['zh', 'ja', 'ru', 'pt', 'es', 'ko']) {
		const rows = report(lang, paths[lang]);
		if (!rows) {
			console.log(`${lang}: no list at ${paths[lang] || '(none)'} (pass --ja-list for Japanese, --ru <russianpacks build> for Russian, --pt <portuguesepacks build> for Portuguese, --es <spanishpacks build> for Spanish, --ko <dir with ko-words and ko-levels> for Korean)`);
			continue;
		}
		let words = 0;
		let labelled = 0;
		for (const r of rows) {
			words += r.words;
			labelled += r.labelled;
			console.log(`${lang}\t${r.level}\t${r.labelled}/${r.words}\t${(100 * r.share).toFixed(1)} %`);
			if (a.includes('--missing') && r.missing.length) console.log(`\tmissing: ${r.missing.join(' ')}`);
		}
		console.log(`${lang}\tall\t${labelled}/${words}\t${((100 * labelled) / words).toFixed(1)} %`);
	}
}

if (process.argv[1] === fileURLToPath(import.meta.url)) main();
