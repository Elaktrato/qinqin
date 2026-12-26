#!/usr/bin/env node
// Build the topic labels of the words (#220):
//
//   node scripts/build-topic-labels.mjs [--check]
//       the labels files server/internal/topics/labels/<lang>.json from the
//       committed inputs (no network, no agent): the batches in
//       scripts/topics/<lang>/batch-NN.json (zh, ja, ru, de, pt, es, ms, ko, lt, en, it, fr), the picture mapping
//       scripts/images/openmoji/map.tsv, the concept groups
//       scripts/topics/openmoji-groups.tsv, the group -> topic table
//       scripts/topics/openmoji-topics.tsv and, for Korean, the tables from the
//       Basic Korean Dictionary's categories and topics to topics
//       (scripts/topics/ko-categories.tsv, ko-krdict-topics.tsv). --check fails
//       when a committed file differs from a fresh build.
//   node scripts/build-topic-labels.mjs --groups <openmoji.json>
//       rewrites scripts/topics/openmoji-groups.tsv from the pinned OpenMoji
//       data file (scripts/images/pins.json, checked by SHA-256 here).
//
// The batches are written by the agent step, scripts/topic-agents.mjs.
import { readFileSync, readdirSync, writeFileSync, existsSync } from 'node:fs';
import { createHash } from 'node:crypto';
import { dirname, join, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';
import { formatTsv, parseTsv, MAP_HEADER } from './images-lib.mjs';
import {
	GROUPS_HEADER,
	GROUP_TOPICS_HEADER,
	KO_CATEGORIES_HEADER,
	KO_TOPICS_HEADER,
	buildLabels,
	formatLabels,
	groupRows,
	groupTopics,
	koSuggest,
	koTopics,
	pictureTopics,
	topicIds
} from './topics-lib.mjs';

export const root = resolve(dirname(fileURLToPath(import.meta.url)), '..');
export const LANGS = ['zh', 'ja', 'ru', 'de', 'pt', 'es', 'ms', 'ko', 'lt', 'en', 'it', 'fr'];
const OUT = (lang) => join(root, 'server/internal/topics/labels', `${lang}.json`);

/** Everything the build and the agent step read, from the committed files. */
export function inputs() {
	const ids = topicIds(JSON.parse(readFileSync(join(root, 'docs/contracts/topics/topics.json'), 'utf8')));
	const groups = parseTsv(readFileSync(join(root, 'scripts/topics/openmoji-groups.tsv'), 'utf8'), GROUPS_HEADER);
	const table = parseTsv(readFileSync(join(root, 'scripts/topics/openmoji-topics.tsv'), 'utf8'), GROUP_TOPICS_HEADER);
	const map = parseTsv(readFileSync(join(root, 'scripts/images/openmoji/map.tsv'), 'utf8'), MAP_HEADER);
	const reviewers = JSON.parse(readFileSync(join(root, 'scripts/topics/reviewers.json'), 'utf8'));
	const topicOf = groupTopics(table, ids);
	// Portuguese labels come only from the reviewed batches (ruling P13.3); 852's picture rows are for cards. Spanish
	// labels likewise (#207): the Starter set's picture rows label no word. Malay's labels come only from the reviewed
	// batches too (#210), as do Lithuanian's (#206), English's, Italian's and French's; Korean's from its batches (#209): its Starter pictures are for cards.
	// Russian's and German's likewise: their picture rows (Starter set, the 2026-12-24 picture review) are for cards.
	const batchOnly = new Set(['pt', 'es', 'ms', 'ko', 'lt', 'ru', 'de', 'en', 'it', 'fr']);
	const picture = (lang) => (batchOnly.has(lang) ? new Map() : pictureTopics(map, lang, groups, topicOf));
	const koTable = (name, header) => parseTsv(readFileSync(join(root, 'scripts/topics', name), 'utf8'), header);
	const koTopicOf = koTopics(koTable('ko-categories.tsv', KO_CATEGORIES_HEADER), koTable('ko-krdict-topics.tsv', KO_TOPICS_HEADER), ids);
	return { ids, picture, reviewers, koTopicOf };
}

export function batchFiles(lang) {
	const dir = join(root, 'scripts/topics', lang);
	if (!existsSync(dir)) return [];
	return readdirSync(dir)
		.filter((n) => /^batch-\d+\.json$/.test(n))
		.sort()
		.map((n) => join(dir, n));
}

/** build's answer for a language whose batches no agent has answered yet (a new language before its first agent run):
 * no labels file, since one needs at least one label. */
export const NOT_YET = null;

export function build(lang, { ids, picture, reviewers, koTopicOf }) {
	// Korean batches hold only the labeller's own answers; the tables give the rest of the suggestion
	const batches = batchFiles(lang).map((f) => JSON.parse(readFileSync(f, 'utf8'))).map((b) => (lang === 'ko' ? koSuggest(b, koTopicOf) : b));
	if (!batches.some((b) => (b.suggest ?? []).length) && picture(lang).size === 0) return NOT_YET;
	const meta = reviewers[lang];
	return formatLabels(
		buildLabels(lang, batches, picture(lang), ids, { license: meta.license, attribution: meta.attribution, reviewers: meta.reviewers })
	);
}

function main() {
	const a = process.argv.slice(2);
	if (a[0] === '--groups') {
		const buf = readFileSync(a[1]);
		const pin = JSON.parse(readFileSync(join(root, 'scripts/images/pins.json'), 'utf8')).openmoji.data;
		const got = createHash('sha256').update(buf).digest('hex');
		if (got !== pin.sha256) throw new Error(`${a[1]}: SHA-256 ${got}, the pin says ${pin.sha256}`);
		const map = parseTsv(readFileSync(join(root, 'scripts/images/openmoji/map.tsv'), 'utf8'), MAP_HEADER);
		const rows = groupRows(JSON.parse(buf.toString('utf8')), new Set(map.map((r) => r.concept)));
		writeFileSync(join(root, 'scripts/topics/openmoji-groups.tsv'), formatTsv(GROUPS_HEADER, rows));
		console.log(`openmoji-groups.tsv: ${rows.length} concepts`);
		return;
	}
	const check = a.includes('--check');
	const ins = inputs();
	let stale = 0;
	for (const lang of LANGS) {
		const text = build(lang, ins);
		if (text === NOT_YET) {
			// no answers yet: no file (a stale one is an error)
			if (existsSync(OUT(lang))) {
				console.error(`${OUT(lang)}: the ${lang} batches have no answers yet, so no labels file is built: remove it`);
				stale++;
			} else if (!check) console.log(`${lang}: no answers yet, no labels file`);
			continue;
		}
		const n = JSON.parse(text).labels.length;
		if (check) {
			const have = existsSync(OUT(lang)) ? readFileSync(OUT(lang), 'utf8') : '';
			if (have !== text) {
				console.error(`${OUT(lang)} is not what the inputs build: run node scripts/build-topic-labels.mjs`);
				stale++;
			}
			continue;
		}
		writeFileSync(OUT(lang), text);
		console.log(`${lang}: ${n} labels -> ${OUT(lang)}`);
	}
	if (stale) process.exit(1);
}

if (process.argv[1] === fileURLToPath(import.meta.url)) main();
