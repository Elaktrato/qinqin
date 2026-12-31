#!/usr/bin/env node
// Checks that the packs, docs/sources.md and the manifests' notices agree.
//
//   node scripts/check-sources.mjs [repo-root]
//
// The Sources page (/sources) is built from the pack manifests; this check
// keeps the repository honest about them:
//   a. every pack directory under plugins/data, plugins/samples and
//      server/internal/themes/builtin (the theme packs built into the
//      binary) has a manifest.json with a non-empty `license` and
//      `attribution`; a built-in theme pack also a non-empty LICENSE file
//      (the upstream licence text, shipped in the binary);
//   b. every bundled pack (plugins/data, the built-in theme packs) has its
//      manifest `id` mentioned, in backticks, in docs/sources.md;
//   c. every pack id docs/sources.md names in a "Pack" table row or in a
//      "- **Name** (`id`" list item exists under plugins/data or
//      plugins/samples, or is one of the optional local-only packs the docs
//      describe (LOCAL_ONLY_PACKS), a fetched, redistributable pack (FETCHED_PACKS)
//      or a pack a tool generates into plugins/data, before it ran (GENERATED_PACKS,
//      tied to server/tools/tatoeba/pin.json, server/tools/wiktionary/pin.json and
//      scripts/wiktionary-pitch.pin.json);
//   d. a manifest `notice` follows the server's rules (dict.ValidateNotice,
//      after the loader trims it): at most 4,000 bytes, no control
//      characters but \n and \t, no bidi embedding/override/isolate
//      characters, links written [text](https://host/...) that Go's
//      url.Parse accepts, and nothing else; plus no U+FFFD (broken UTF-8);
//   e. every font file bundled with the web app (.woff2, .woff, .ttf, .otf
//      under apps/web/src or apps/web/static) is named, in backticks, in
//      docs/sources.md, and the section (## heading) naming it also names
//      its licence text as `apps/web/static/<NAME>.TXT`, which must exist;
//   f. every vendored icon set (a non-test .ts module under
//      apps/web/src/lib/ui/icons) is named, in backticks, in docs/sources.md,
//      in a section that also names its licence text the same way.
//   g. the packs the project writes itself (PROJECT_PACKS) state licence
//      exactly CC-BY-SA-4.0 (optionally followed by " (qualifier)"), carry the credit "qinqin contributors, CC BY-SA 4.0" in their
//      attribution and ship the CC BY-SA 4.0 legal code as LICENSE (#217).
//   i. the project-written data embedded in the code (the script charts under
//      apps/web/src/lib/features/scripts/data, the Starter lists under
//      server/internal/starter/sets, the counters table under server/internal/counters/table, the look-alike sets
//      under apps/web/src/lib/features/practice/lookAlikes/data, the grammar drills' data under
//      apps/web/src/lib/features/practice/grammarData, the sound pairs under
//      apps/web/src/lib/features/practice/soundPairs, the similar words under
//      apps/web/src/lib/features/practice/similarWords and the JLPT word lists
//      under scripts/jlpt-words) state license "CC-BY-SA-4.0" (Starter lists also carry
//      the credit) and have a NOTICE beside them; there is no CC0 exception (LICENSING.md).
//   j. every font pack under plugins/data (type font; #234's Latin reading faces)
//      ships LICENSE, the SIL Open Font License 1.1, and the copyright notice at its
//      head (oflCopyright: the text before "This Font Software is licensed", white
//      space collapsed) is quoted verbatim in docs/sources.md and in the manifest's
//      attribution.
//   h. the images packs (#216; only when scripts/images/pins.json exists): each has its committed
//      mapping, and docs/sources.md names the pack, its pinned version and its licence.
//   k. the speech packs (the natural voice; only when server/internal/fetchpack/recipes.json exists): the
//      "## Speech packs" section of docs/sources.md names each recipe's id in backticks, its licence as stated, and
//      every pinned commit and release tag of its downloads.
//   l. the Russian packs (#705, RUSSIAN_PACKS): docs/sources.md may name them before they exist. Once a pack
//      with "language": "ru" is under plugins/data or pinned in remote-packs.tsv, it must be declared in
//      RUSSIAN_PACKS, and its manifest and pin row follow its kind: one meaning language per pack (a
//      language-only pack has no "glossLanguage" and pins gloss "-"; a German one has "de" in both), its licence
//      keeps the source's licence, and a local-only pack is never pinned.
//   m. the Portuguese packs (#732, PORTUGUESE_PACKS): rule l for "language": "pt" (docs/sources.md, "Portuguese
//      (European)").
//   n. the Malay packs (#210, MALAY_PACKS): rule l for "language": "ms" (docs/sources.md, "Malay (#210)").
//   o. the Korean packs (#209, KOREAN_PACKS): rule l for "language": "ko" (docs/sources.md, "Korean").
//   p. the Spanish packs (#207, SPANISH_PACKS): rule l for "language": "es" (docs/sources.md, "Spanish (#207)").
//   q. the Lithuanian packs (#206, LITHUANIAN_PACKS): rule l for "language": "lt" (docs/sources.md, "Lithuanian
//      (#206)").
//   r. a pack built from another bundled pack (DERIVED_PACKS: zh-sentences-tatoeba-chars) carries its source's
//      version (derivedProblems).
//   s. the English packs (ENGLISH_PACKS): rule l for "language": "en" (docs/sources.md, "English"); an English pack
//      with English definitions states no "glossLanguage", as every English meaning pack.
//   t. the French packs (FRENCH_PACKS): rule l for "language": "fr" (docs/sources.md, "French").
//   u. the Italian packs (ITALIAN_PACKS): rule l for "language": "it" (docs/sources.md, "Italian").
//
// Exit code 0 when everything agrees, 1 with one message per problem.
import { existsSync, readdirSync, readFileSync, statSync } from 'node:fs';
import { join, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';
import { oflCopyright } from './fonts/faces.mjs';

/** Packs whose content the qinqin project writes: CC BY-SA 4.0, credited "qinqin contributors, CC BY-SA 4.0". */
export const PROJECT_PACKS = [
	'zh-grammar',
	'zh-grammar-de',
	'zh-grammar-hr',
	'zh-grammar-ja',
	'zh-grammar-ko',
	'zh-grammar-es',
	'zh-grammar-ru',
	'ja-grammar',
	'ja-grammar-de',
	'ja-grammar-hr',
	'ja-grammar-zh',
	'ja-grammar-ko',
	'ja-grammar-es',
	'ja-grammar-ru',
	'de-grammar-hr',
	'de-grammar-en',
	'ru-grammar',
	'ru-grammar-de',
	'ru-decks',
	'pt-grammar',
	'pt-grammar-de',
	'ms-grammar',
	'ms-course',
	'lt-grammar',
	'it-grammar',
	'it-grammar-de',
	'it-decks',
	'it-course',
	'fr-grammar',
	'fr-grammar-de',
	'fr-decks',
	'fr-course',
	'lt-decks',
	'lt-course',
	'pt-decks',
	'ko-grammar',
	'ko-grammar-de',
	'ko-grammar-hr',
	'ko-grammar-ja',
	'ko-grammar-zh',
	'ko-grammar-es',
	'ko-grammar-ms',
	'ko-grammar-lt',
	'ko-grammar-pt',
	'ko-grammar-it',
	'ko-grammar-fr',
	'ko-grammar-ru',
	'ms-decks',
	'ko-decks',
	'ko-course',
	'es-grammar',
	'es-grammar-de',
	'es-grammar-hr',
	'es-grammar-fr',
	'es-grammar-it',
	'es-grammar-pt',
	'es-grammar-ru',
	'es-grammar-zh',
	'es-grammar-ja',
	'es-grammar-ko',
	'pt-grammar-hr',
	'pt-grammar-es',
	'pt-grammar-fr',
	'pt-grammar-it',
	'pt-grammar-ru',
	'pt-grammar-zh',
	'pt-grammar-ja',
	'pt-grammar-ko',
	'fr-grammar-hr',
	'fr-grammar-es',
	'fr-grammar-it',
	'fr-grammar-pt',
	'fr-grammar-ru',
	'fr-grammar-zh',
	'fr-grammar-ja',
	'fr-grammar-ko',
	'it-grammar-hr',
	'it-grammar-es',
	'it-grammar-fr',
	'it-grammar-pt',
	'it-grammar-ru',
	'it-grammar-zh',
	'it-grammar-ja',
	'it-grammar-ko',
	'es-decks',
	'ja-lemma',
	'zh-course',
	'ja-course',
	'ja-keigo',
	'ja-travel',
	'zh-travel',
	'es-travel',
	'de-travel',
	'ko-travel',
	'pt-travel',
	'ru-travel',
	'lt-travel',
	'ms-travel',
	'fr-travel',
	'it-travel',
	'en-travel',
	'ja-culture',
	'ja-yakuwarigo',
	'ja-goroawase',
	'ja-kansai',
	'ja-decks',
	'zh-culture',
	'zh-business',
	'es-culture',
	'de-culture',
	'de-work',
	'ko-culture',
	'pt-culture',
	'pt-paperwork',
	'ru-culture',
	'lt-culture',
	'ms-culture',
	'fr-culture',
	'it-culture',
	'en-culture',
	'ja-phrasebook',
	'zh-phrasebook',
	'es-phrasebook',
	'de-phrasebook',
	'ko-phrasebook',
	'pt-phrasebook',
	'ru-phrasebook',
	'lt-phrasebook',
	'ms-phrasebook',
	'fr-phrasebook',
	'it-phrasebook',
	'en-phrasebook',
	'ja-exam-n1',
	'ja-exam-n2',
	'ja-exam-n3',
	'ja-exam-n4',
	'ja-exam-n5',
	'zh-exam-hsk1',
	'zh-exam-hsk2',
	'zh-exam-hsk3',
	'zh-exam-hsk4',
	'zh-exam-hsk5',
	'zh-exam-hsk6',
	'de-exam-a1',
	'de-exam-a2',
	'de-exam-b1',
	'de-exam-b2',
	'es-exam-a1',
	'es-exam-a2',
	'es-exam-b1',
	'es-exam-b2',
	'fr-exam-a1',
	'fr-exam-a2',
	'fr-exam-b1',
	'fr-exam-b2',
	'it-exam-a1',
	'it-exam-a2',
	'it-exam-b1',
	'it-exam-b2',
	'en-exam-a1',
	'en-exam-a2',
	'en-exam-b1',
	'en-exam-b2',
	'ru-exam-a1',
	'ru-exam-a2',
	'ru-exam-b1',
	'ru-exam-b2',
	'ko-exam-topik1',
	'ko-exam-topik2',
	'ru-course',
	'de-course',
	'pt-course',
	'es-course',
	'qinqin',
	'qinqin-extras',
	'en-grammar-de',
	'en-grammar-hr',
	'ru-grammar-hr',
	'lt-grammar-de',
	'lt-grammar-hr',
	'lt-grammar-es',
	'lt-grammar-fr',
	'lt-grammar-it',
	'lt-grammar-pt',
	'ms-grammar-de',
	'ms-grammar-hr',
	'de-grammar-ru',
	'de-grammar-es',
	'de-grammar-it',
	'en-grammar-es',
	'en-grammar-zh',
	'en-grammar-ja',
	'ru-grammar-zh',
	'ru-grammar-lt',
	'ru-grammar-es',
	'ru-grammar-fr',
	'ru-grammar-it',
	'ru-grammar-pt',
	'ms-grammar-zh',
	'ms-grammar-es',
	'ms-grammar-fr',
	'ms-grammar-it',
	'ms-grammar-pt',
	'en-grammar-ko',
	'de-grammar-fr',
	'en-grammar-pt',
	'de-grammar-pt',
	'de-grammar-zh',
	'en-grammar-ru',
	'en-grammar-fr',
	'en-grammar-it',
	'de-grammar-ja',
	'de-grammar-ko',
	'en-decks',
	'en-course'
];
export const PROJECT_CREDIT = 'qinqin contributors, CC BY-SA 4.0';

/** Optional packs the docs describe that are never in the repository. */
export const LOCAL_ONLY_PACKS = ['hsk30-chars', 'hsk30-words', 'commons-audio-zh', 'commons-audio-ja', 'zh-components'];
/**
 * Packs with a clear, redistributable licence that are fetched by a script
 * instead of being committed, because of their size: the docs may name them
 * like a bundled pack. The audio and strokes packs are baked into the
 * Docker image; the font packs (scripts/prepare-font-pack.mjs, one per
 * pinned source) are built on demand and installed by an administrator.
 */
export const FETCHED_PACKS = [
	'kanjialive-audio',
	'hanzi-writer-strokes',
	'noto-sans-sc',
	'noto-sans-tc',
	'noto-sans-jp',
	'noto-serif-sc',
	'noto-serif-tc',
	'noto-serif-jp',
	'lxgw-wenkai',
	'klee-one',
	'images-openmoji',
	'images-mulberry',
	'kanjivg-strokes',
	// The speech packs (the natural voice): the server fetches them from pinned upstream files when an administrator
	// asks (server/internal/fetchpack/recipes.json, rule k); nothing of them is committed or baked into the image.
	'kokoro-ja',
	'kokoro-zh',
	'piper-de-kerstin',
	'piper-de-thorsten',
	'piper-en-cori',
	'piper-es-davefx',
	'piper-pt-tugao',
	'piper-ru-denis',
	'piper-ru-natasha'
];

/** Where the server's pinned speech-pack recipes live (rule k). */
export const SPEECH_RECIPES = 'server/internal/fetchpack/recipes.json';

/**
 * speechProblems checks rule k: when the recipes exist, docs/sources.md has a "## Speech packs" section that names
 * each recipe's id (in backticks), its licence as stated, and every pinned commit (`/resolve/<sha>/`) and release tag
 * (`/releases/download/<tag>/`) of its downloads, so the docs follow the pins.
 */
function speechProblems(root, doc) {
	const file = join(root, SPEECH_RECIPES);
	if (!existsSync(file)) return [];
	let recipes;
	try {
		recipes = JSON.parse(readFileSync(file, 'utf8')).recipes;
	} catch (e) {
		return [`${SPEECH_RECIPES}: not valid JSON (${e.message})`];
	}
	if (!Array.isArray(recipes)) return [`${SPEECH_RECIPES}: no recipes list`];
	const start = doc.search(/^## Speech packs/m);
	if (start < 0)
		return [
			'docs/sources.md: no "## Speech packs" section; add one naming each speech pack, its licence and its pins'
		];
	const rest = doc.slice(start + 3);
	const next = rest.search(/^## /m);
	const section = next < 0 ? rest : rest.slice(0, next);
	const problems = [];
	for (const r of recipes) {
		const id = typeof r?.id === 'string' ? r.id : '';
		if (!id) {
			problems.push(`${SPEECH_RECIPES}: a recipe has no id`);
			continue;
		}
		if (!section.includes('`' + id + '`'))
			problems.push(
				`docs/sources.md: the "Speech packs" section does not name the speech pack "${id}" in backticks`
			);
		if (typeof r.license === 'string' && !section.includes(r.license)) {
			problems.push(
				`docs/sources.md: ${id}: the licence "${r.license}" is not stated in the "Speech packs" section`
			);
		}
		const urls = [...(r.files ?? []), ...(r.archives ?? [])].map((f) => (typeof f?.url === 'string' ? f.url : ''));
		const commits = new Set(urls.flatMap((u) => [...u.matchAll(/\/resolve\/([0-9a-f]{40})\//g)].map((m) => m[1])));
		const tags = new Set(urls.flatMap((u) => [...u.matchAll(/\/releases\/download\/([^/]+)\//g)].map((m) => m[1])));
		for (const c of commits)
			if (!section.includes(c))
				problems.push(
					`docs/sources.md: ${id}: the pinned commit ${c} is not named in the "Speech packs" section`
				);
		for (const tag of tags)
			if (!section.includes('`' + tag + '`'))
				problems.push(
					`docs/sources.md: ${id}: the pinned release tag ${tag} is not named, in backticks, in the "Speech packs" section`
				);
	}
	return problems;
}

/**
 * The images packs (#216) are built from pinned upstream releases and the committed mappings
 * (scripts/images/pins.json, scripts/images/<pack>/map.tsv). When the pins exist, each pack needs its
 * mapping, and docs/sources.md must name the pack, its pinned version and its licence.
 */
export const IMAGES_PACKS = {
	'images-openmoji': ['openmoji', 'CC BY-SA 4.0'],
	'images-mulberry': ['mulberry', 'CC BY-SA 4.0']
};

/** Embedded project-written data: [directory, files carry a credit]. */
const EMBEDDED_PROJECT_DATA = [
	['apps/web/src/lib/features/scripts/data', false],
	['server/internal/starter/sets', true],
	// The counters table and the Chinese measure-word corrections (#179).
	['server/internal/counters/table', true],
	// The look-alike character sets (#228), bundled in the web app.
	['apps/web/src/lib/features/practice/lookAlikes/data', true],
	// The Russian grammar drills' aspect pairs, sentence frames and skip list (#722) and the Portuguese and Spanish ones'
	// articles, person cues and skip lists (#746, #207), and the Korean drills' frames, verbs and counters (#209),
	// bundled in the web app.
	['apps/web/src/lib/features/practice/grammarData', true],
	// The sound-pair drill's contrasts and word sets, bundled in the web app.
	['apps/web/src/lib/features/practice/soundPairs', true],
	// The similar-words drill's groups, glosses, notes and examples, bundled in the web app.
	['apps/web/src/lib/features/practice/similarWords', true],
	// The estimated JLPT word list's project lists (#219): TSV files, so only their NOTICE is checked.
	['scripts/jlpt-words', false]
];

/** embeddedDataProblems checks rule i; a directory that does not exist is skipped. */
function embeddedDataProblems(root) {
	const problems = [];
	for (const [dir, credited] of EMBEDDED_PROJECT_DATA) {
		const abs = join(root, dir);
		if (!existsSync(abs)) continue;
		for (const name of readdirSync(abs)
			.filter((n) => n.endsWith('.json'))
			.sort()) {
			let m;
			try {
				m = JSON.parse(readFileSync(join(abs, name), 'utf8'));
			} catch (e) {
				problems.push(`${dir}/${name}: not valid JSON (${e.message})`);
				continue;
			}
			if (m.license !== 'CC-BY-SA-4.0')
				problems.push(`${dir}/${name}: license must be "CC-BY-SA-4.0", got ${JSON.stringify(m.license)}`);
			if (credited && !(typeof m.attribution === 'string' && m.attribution.includes(PROJECT_CREDIT))) {
				problems.push(`${dir}/${name}: attribution must carry the credit "${PROJECT_CREDIT}"`);
			}
		}
		const notice = join(abs, 'NOTICE');
		if (!existsSync(notice) || !readFileSync(notice, 'utf8').includes('Attribution-ShareAlike 4.0 International')) {
			problems.push(
				`${dir}/NOTICE: missing or not the CC BY-SA 4.0 notice (see server/internal/lemma/tables/NOTICE)`
			);
		}
	}
	return problems;
}

function imagesProblems(root, doc) {
	const pinFile = join(root, 'scripts/images/pins.json');
	if (!existsSync(pinFile)) return [];
	let pins;
	try {
		pins = JSON.parse(readFileSync(pinFile, 'utf8'));
	} catch (e) {
		return [`scripts/images/pins.json: not valid JSON (${e.message})`];
	}
	const problems = [];
	for (const [id, [dir, licence]] of Object.entries(IMAGES_PACKS)) {
		if (!existsSync(join(root, 'scripts/images', dir, 'map.tsv')))
			problems.push(`scripts/images/${dir}/map.tsv: the mapping of ${id} is missing`);
		const version = pins[dir]?.version;
		if (!version) problems.push(`scripts/images/pins.json: no pinned version of ${dir}`);
		if (!doc.includes('`' + id + '`'))
			problems.push(`docs/sources.md: images pack "${id}" is not mentioned; add it, in backticks`);
		else if (version && !doc.includes(version))
			problems.push(`docs/sources.md: the pinned ${dir} version ${version} is not mentioned`);
		if (!doc.includes(licence)) problems.push(`docs/sources.md: the licence ${licence} of ${id} is not stated`);
	}
	return problems;
}
/**
 * The dictionaries in other meaning languages that server/tools/glosspacks builds in the gloss-packs workflow
 * (upstream is not reachable from every sandbox). No pin file: they are documented before the first CI build and
 * become remote packs once their zips are pinned in plugins/data/remote-packs.tsv.
 */
export const GLOSS_PACKS = ['jmdict-es', 'jmdict-de', 'handedict'];
/**
 * The German packs (Croatian and English meanings) that server/tools/germanpacks builds in the german-packs workflow; like the
 * gloss packs, documented before their zips are pinned.
 */
export const GERMAN_PACKS = [
	'dewiktionary-hr',
	'de-frequency',
	'de-sentences-tatoeba-hr',
	'de-sentences-tatoeba-en',
	'de-hr-ai',
	'enwiktionary-de-en'
];
/**
 * Packs a maintainer tool generates into plugins/data, documented before
 * they exist: server/tools/tatoeba writes the example sentence packs from a
 * pinned Tatoeba export, server/tools/wiktionary the character origins from
 * a pinned kaikki.org extract (#202) and scripts/fetch-wiktionary-pitch.sh the
 * Wiktionary pitch accents from a pinned Wikimedia dump of English Wiktionary
 * (#451, scripts/wiktionary-pitch.pin.json), and the gloss packs (GLOSS_PACKS). The docs may name them while they are
 * absent; once generated they are bundled packs and every rule applies, and
 * they must match their tool's pin (generatedProblems).
 */
export const GENERATED_PACKS = [
	'zh-sentences-tatoeba',
	'ja-sentences-tatoeba',
	'han-origins-wiktionary',
	'wiktionary-pitch',
	...GLOSS_PACKS,
	...GERMAN_PACKS
];
/** The pin file of server/tools/tatoeba. */
export const TATOEBA_PIN = 'server/tools/tatoeba/pin.json';
/** The pin file of server/tools/wiktionary. */
export const WIKTIONARY_PIN = 'server/tools/wiktionary/pin.json';
/** The pin file of scripts/fetch-wiktionary-pitch.sh (the Wikimedia dump). */
export const WIKTIONARY_PITCH_PIN = 'scripts/wiktionary-pitch.pin.json';

const SHA256 = /^[0-9a-f]{64}$/;

/**
 * The generated packs each pin speaks for: { id: { pinned, version, pin, build } }.
 * Tatoeba: the export is pinned when every archive hash is recorded, and both
 * sentence packs then carry the export date. Wiktionary: each extract names the
 * packs built from it (`packs`); it is pinned when its hash and extract date are
 * recorded, and its packs then carry the extract date. Wiktionary pitch: the
 * dump is pinned when its hash and date are recorded, and the packs the pin
 * names (`packs`) then carry the dump date. A missing pin file pins nothing.
 */
const GENERATORS = [
	{
		pin: TATOEBA_PIN,
		build: '`go run ./tools/tatoeba build`',
		words: { unpinned: 'is not pinned', pins: 'pins the export of', date: 'export date' },
		states(pin) {
			const archives = Array.isArray(pin.archives) ? pin.archives : [];
			const pinned = archives.length > 0 && archives.every((a) => SHA256.test(a?.sha256 ?? ''));
			const st = { pinned, version: pin.exportDate ?? '' };
			return { 'zh-sentences-tatoeba': st, 'ja-sentences-tatoeba': st };
		}
	},
	{
		pin: WIKTIONARY_PIN,
		build: '`go run ./tools/wiktionary origins`',
		words: { unpinned: 'does not pin it', pins: 'pins', date: 'date' },
		states(pin) {
			const out = {};
			for (const e of Array.isArray(pin.extracts) ? pin.extracts : []) {
				const pinned = SHA256.test(e?.sha256 ?? '') && Boolean(e?.extractDate);
				for (const id of Array.isArray(e?.packs) ? e.packs : [])
					out[id] = { pinned, version: e.extractDate ?? '' };
			}
			return out;
		}
	},
	{
		pin: WIKTIONARY_PITCH_PIN,
		build: '`scripts/fetch-wiktionary-pitch.sh`',
		words: { unpinned: 'does not pin the dump', pins: 'pins the dump of', date: 'dump date' },
		states(pin) {
			const d = pin.dump ?? {};
			const st = { pinned: SHA256.test(d.sha256 ?? '') && Boolean(d.date), version: d.date ?? '' };
			return Object.fromEntries((Array.isArray(pin.packs) ? pin.packs : []).map((id) => [id, st]));
		}
	}
];

/**
 * generatedProblems ties GENERATED_PACKS to their tools' pins: a pinned
 * source needs its packs with manifest version = the pinned date; an
 * unpinned one needs them absent. versions maps pack id to manifest version
 * (absent packs are not in it).
 */
function generatedProblems(root, versions) {
	const out = [];
	for (const g of GENERATORS) {
		const file = join(root, g.pin);
		let pin = {};
		if (existsSync(file)) {
			try {
				pin = JSON.parse(readFileSync(file, 'utf8'));
			} catch (e) {
				out.push(`${g.pin}: not valid JSON (${e.message})`);
				continue;
			}
		}
		for (const [id, st] of Object.entries(g.states(pin))) {
			const present = versions.has(id);
			if (!GENERATED_PACKS.includes(id)) {
				out.push(`${id}: ${g.pin} builds it but it is not in GENERATED_PACKS (scripts/check-sources.mjs)`);
			} else if (!st.pinned && present) {
				out.push(
					`${id}: plugins/data/${id} exists but ${g.pin} ${g.words.unpinned}; run the tool's pin step (or remove the pack)`
				);
			} else if (st.pinned && !present) {
				out.push(
					`${id}: ${g.pin} ${g.words.pins} ${st.version} but plugins/data/${id} is missing; run ${g.build} and publish it as a remote pack (or run make data)`
				);
			} else if (st.pinned && versions.get(id) !== st.version) {
				out.push(
					`${id}: manifest version "${versions.get(id)}" is not the pinned ${g.words.date} ${st.version}; rebuild the pack`
				);
			}
		}
	}
	return out;
}
// ---- Rule l: the Russian packs (#705, #708) ----

/**
 * The Russian packs the plan names (docs/superpowers/plans/2026-12-20-russian-plan.md, §4 and ruling 8.1), each
 * with its kind, its one meaning language and the licence it must keep (see docs/sources.md, "Russian"):
 *   language  — shared, language-only data (stressed headwords, part of speech, gender, aspect, tables, the form
 *               index, frequency, levels): no meanings, no "glossLanguage", pinned with gloss "-";
 *   meanings  — the meanings of exactly one pair (ru→en or ru→de) and nothing else;
 *   sentences — Tatoeba sentences with the translations of exactly one language;
 *   project   — content qinqin writes (CC BY-SA 4.0, rule g), in one explanation language;
 *   local     — local-only, never committed or pinned.
 * `gloss` is the pack's meaning (or translation, or explanation) language: "en" means none or English, which the
 * manifest states by leaving "glossLanguage" out and remote-packs.tsv by "-". The docs may name every pack here
 * before it exists; rule l checks each one that does.
 */
export const RUSSIAN_PACKS = {
	'ru-words': { kind: 'language', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'ru-words-wiktionary': { kind: 'language', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'ru-forms': { kind: 'language', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'ru-frequency': { kind: 'language', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'ru-levels': { kind: 'language', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'ru-families': { kind: 'language', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'openrussian-en': { kind: 'meanings', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'openrussian-de': { kind: 'meanings', gloss: 'de', licence: 'CC BY-SA 4.0' },
	'enwiktionary-ru-en': { kind: 'meanings', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'dewiktionary-ru-de': { kind: 'meanings', gloss: 'de', licence: 'CC BY-SA 4.0' },
	'ru-sentences-tatoeba-en': { kind: 'sentences', gloss: 'en', licence: 'CC BY 2.0 FR' },
	'ru-sentences-tatoeba-de': { kind: 'sentences', gloss: 'de', licence: 'CC BY 2.0 FR' },
	'ru-grammar': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'ru-grammar-de': { kind: 'project', gloss: 'de', licence: 'CC BY-SA 4.0' },
	'ru-course': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'ru-travel': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'ru-phrasebook': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'ru-culture': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'ru-decks': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'commons-audio-ru': { kind: 'local', gloss: 'en', licence: 'per file' },
	'ru-sayings': { kind: 'language', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'ru-exam-a1': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'ru-exam-a2': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'ru-collocations': { kind: 'language', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'ru-exam-b1': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'ru-exam-b2': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'ru-grammar-hr': { kind: 'project', gloss: 'hr', licence: 'CC BY-SA 4.0' },
	'ru-grammar-zh': { kind: 'project', gloss: 'zh', licence: 'CC BY-SA 4.0' },
	'ru-grammar-lt': { kind: 'project', gloss: 'lt', licence: 'CC BY-SA 4.0' },
	'ru-grammar-es': { kind: 'project', gloss: 'es', licence: 'CC BY-SA 4.0' },
	'ru-grammar-fr': { kind: 'project', gloss: 'fr', licence: 'CC BY-SA 4.0' },
	'ru-grammar-it': { kind: 'project', gloss: 'it', licence: 'CC BY-SA 4.0' },
	'ru-grammar-pt': { kind: 'project', gloss: 'pt', licence: 'CC BY-SA 4.0' }
};

/** A licence written as SPDX or in words compares alike: "CC-BY-SA-4.0" and "CC BY-SA 4.0". */
const licenceWords = (s) => s.toUpperCase().replace(/[-_\s]+/g, ' ');

/**
 * Packs built from another bundled pack, with no source of their own: { derived: source }. The derived pack carries
 * its source's version, so a new source (a re-pinned Tatoeba export) is caught until the derived one is rebuilt.
 */
export const DERIVED_PACKS = { 'zh-sentences-tatoeba-chars': 'zh-sentences-tatoeba' };

/** derivedProblems: a derived pack whose version is not its source's (`versions`: pack id → manifest version). */
export function derivedProblems(versions) {
	const problems = [];
	for (const [id, source] of Object.entries(DERIVED_PACKS)) {
		if (!versions.has(id) || !versions.has(source)) continue;
		if (versions.get(id) !== versions.get(source)) {
			problems.push(
				`${id}: version ${versions.get(id)} is not its source ${source}'s ${versions.get(source)}; rebuild it (go run ./tools/tatoeba chars, from server/)`
			);
		}
	}
	return problems;
}

/** remoteRows reads remote-packs.tsv rows as [id, language, gloss]; none without the file. */
function remoteRows(root) {
	const file = join(root, 'plugins/data/remote-packs.tsv');
	if (!existsSync(file)) return [];
	return readFileSync(file, 'utf8')
		.split('\n')
		.filter((l) => l.trim() !== '' && !l.startsWith('#'))
		.map((l) => l.split('\t'))
		.map((f) => [f[0], f[5] ?? '', f[6] ?? '']);
}

// ---- Rule m: the Portuguese packs (#732, #736) ----

/**
 * The Portuguese packs the plan names (docs/superpowers/plans/2026-12-20-portuguese-plan.md, §4, owner decisions 2
 * and 3), with the kinds, meaning languages and licences of rule l (see docs/sources.md, "Portuguese (European)").
 * `pt-lemma` (the clitic rules qinqin writes) is a project pack with no meanings.
 */
export const PORTUGUESE_PACKS = {
	'pt-words': { kind: 'language', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'pt-forms': { kind: 'language', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'pt-frequency': { kind: 'language', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'pt-levels': { kind: 'language', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'pt-families': { kind: 'language', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'enwiktionary-pt-en': { kind: 'meanings', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'dewiktionary-pt-de': { kind: 'meanings', gloss: 'de', licence: 'CC BY-SA 4.0' },
	'pt-sentences-tatoeba-en': { kind: 'sentences', gloss: 'en', licence: 'CC BY 2.0 FR' },
	'pt-sentences-tatoeba-de': { kind: 'sentences', gloss: 'de', licence: 'CC BY 2.0 FR' },
	'pt-lemma': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'pt-grammar': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'pt-grammar-de': { kind: 'project', gloss: 'de', licence: 'CC BY-SA 4.0' },
	'pt-grammar-hr': { kind: 'project', gloss: 'hr', licence: 'CC BY-SA 4.0' },
	'pt-grammar-es': { kind: 'project', gloss: 'es', licence: 'CC BY-SA 4.0' },
	'pt-grammar-fr': { kind: 'project', gloss: 'fr', licence: 'CC BY-SA 4.0' },
	'pt-grammar-it': { kind: 'project', gloss: 'it', licence: 'CC BY-SA 4.0' },
	'pt-grammar-ru': { kind: 'project', gloss: 'ru', licence: 'CC BY-SA 4.0' },
	'pt-grammar-zh': { kind: 'project', gloss: 'zh', licence: 'CC BY-SA 4.0' },
	'pt-grammar-ja': { kind: 'project', gloss: 'ja', licence: 'CC BY-SA 4.0' },
	'pt-grammar-ko': { kind: 'project', gloss: 'ko', licence: 'CC BY-SA 4.0' },
	'pt-course': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'pt-travel': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'pt-phrasebook': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'pt-culture': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'pt-paperwork': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'pt-decks': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'commons-audio-pt': { kind: 'local', gloss: 'en', licence: 'per file' },
	'pt-sayings': { kind: 'language', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'pt-collocations': { kind: 'language', gloss: 'en', licence: 'CC BY-SA 4.0' }
};

/**
 * The Spanish packs the plan names (docs/superpowers/plans/2026-12-23-spanish-plan.md), with the kinds, meaning
 * languages and licences of rule l (see docs/sources.md, "Spanish (#207)").
 */
export const SPANISH_PACKS = {
	'es-words': { kind: 'language', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'es-forms': { kind: 'language', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'es-frequency': { kind: 'language', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'es-levels': { kind: 'language', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'es-families': { kind: 'language', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'enwiktionary-es-en': { kind: 'meanings', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'dewiktionary-es-de': { kind: 'meanings', gloss: 'de', licence: 'CC BY-SA 4.0' },
	'es-sentences-tatoeba-en': { kind: 'sentences', gloss: 'en', licence: 'CC BY 2.0 FR' },
	'es-sentences-tatoeba-de': { kind: 'sentences', gloss: 'de', licence: 'CC BY 2.0 FR' },
	'es-grammar': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'es-grammar-de': { kind: 'project', gloss: 'de', licence: 'CC BY-SA 4.0' },
	'es-grammar-hr': { kind: 'project', gloss: 'hr', licence: 'CC BY-SA 4.0' },
	'es-grammar-fr': { kind: 'project', gloss: 'fr', licence: 'CC BY-SA 4.0' },
	'es-grammar-it': { kind: 'project', gloss: 'it', licence: 'CC BY-SA 4.0' },
	'es-grammar-pt': { kind: 'project', gloss: 'pt', licence: 'CC BY-SA 4.0' },
	'es-grammar-ru': { kind: 'project', gloss: 'ru', licence: 'CC BY-SA 4.0' },
	'es-grammar-zh': { kind: 'project', gloss: 'zh', licence: 'CC BY-SA 4.0' },
	'es-grammar-ja': { kind: 'project', gloss: 'ja', licence: 'CC BY-SA 4.0' },
	'es-grammar-ko': { kind: 'project', gloss: 'ko', licence: 'CC BY-SA 4.0' },
	'es-decks': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'es-course': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'es-travel': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'es-phrasebook': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'es-culture': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'es-sayings': { kind: 'language', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'es-exam-a1': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'es-exam-a2': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'es-collocations': { kind: 'language', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'es-exam-b1': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'es-exam-b2': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' }
};

/** The Malay packs (#210): rule l for "language": "ms" (docs/sources.md, "Malay (#210)"); rule n. */
export const MALAY_PACKS = {
	'enwiktionary-ms-en': { kind: 'meanings', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'ms-forms': { kind: 'language', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'ms-frequency': { kind: 'language', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'ms-levels': { kind: 'language', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'ms-decks': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'ms-grammar': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'ms-course': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'ms-travel': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'ms-phrasebook': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'ms-culture': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'ms-en-ai': { kind: 'meanings', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'ms-sentences-tatoeba-en': { kind: 'sentences', gloss: 'en', licence: 'CC BY 2.0 FR' },
	'ms-sayings': { kind: 'language', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'ms-grammar-de': { kind: 'project', gloss: 'de', licence: 'CC BY-SA 4.0' },
	'ms-grammar-hr': { kind: 'project', gloss: 'hr', licence: 'CC BY-SA 4.0' },
	'ms-grammar-zh': { kind: 'project', gloss: 'zh', licence: 'CC BY-SA 4.0' },
	'ms-grammar-es': { kind: 'project', gloss: 'es', licence: 'CC BY-SA 4.0' },
	'ms-grammar-fr': { kind: 'project', gloss: 'fr', licence: 'CC BY-SA 4.0' },
	'ms-grammar-it': { kind: 'project', gloss: 'it', licence: 'CC BY-SA 4.0' },
	'ms-grammar-pt': { kind: 'project', gloss: 'pt', licence: 'CC BY-SA 4.0' }
};

// ---- Rule o: the Korean packs (#209, Korean plan K0) ----

/**
 * The Korean packs the plan names (docs/superpowers/plans/2026-12-22-korean-plan.md, §5; owner answers Q1 a, Q2 b,
 * Q4 b), with the kinds, meaning languages and licences of rule l (see docs/sources.md, "Korean"). The packs built
 * from the Basic Korean Dictionary (krdict) keep CC BY-SA 2.0 KR (owner, 2026-12-22: plan ruling 8.2), the AI German
 * meanings written from it too; `ko-hanja` (the education Hanja from Unihan) keeps the Unicode License.
 */
export const KOREAN_PACKS = {
	'ko-words': { kind: 'language', gloss: 'en', licence: 'CC BY-SA 2.0 KR' },
	'ko-words-wiktionary': { kind: 'language', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'ko-frequency': { kind: 'language', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'ko-levels': { kind: 'language', gloss: 'en', licence: 'CC BY-SA 2.0 KR' },
	'ko-hanja': { kind: 'language', gloss: 'en', licence: 'Unicode' },
	'ko-hanja-chars': { kind: 'language', gloss: 'en', licence: 'Unicode' },
	'krdict-en': { kind: 'meanings', gloss: 'en', licence: 'CC BY-SA 2.0 KR' },
	'krdict-es': { kind: 'meanings', gloss: 'es', licence: 'CC BY-SA 2.0 KR' },
	'ko-de-ai': { kind: 'meanings', gloss: 'de', licence: 'CC BY-SA 2.0 KR' },
	'enwiktionary-ko-en': { kind: 'meanings', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'ko-sentences-tatoeba-en': { kind: 'sentences', gloss: 'en', licence: 'CC BY 2.0 FR' },
	'ko-sentences-tatoeba-de': { kind: 'sentences', gloss: 'de', licence: 'CC BY 2.0 FR' },
	'ko-lemma': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'ko-grammar': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'ko-grammar-de': { kind: 'project', gloss: 'de', licence: 'CC BY-SA 4.0' },
	'ko-grammar-hr': { kind: 'project', gloss: 'hr', licence: 'CC BY-SA 4.0' },
	'ko-grammar-ja': { kind: 'project', gloss: 'ja', licence: 'CC BY-SA 4.0' },
	'ko-grammar-zh': { kind: 'project', gloss: 'zh', licence: 'CC BY-SA 4.0' },
	'ko-grammar-es': { kind: 'project', gloss: 'es', licence: 'CC BY-SA 4.0' },
	'ko-grammar-ms': { kind: 'project', gloss: 'ms', licence: 'CC BY-SA 4.0' },
	'ko-grammar-lt': { kind: 'project', gloss: 'lt', licence: 'CC BY-SA 4.0' },
	'ko-grammar-pt': { kind: 'project', gloss: 'pt', licence: 'CC BY-SA 4.0' },
	'ko-grammar-it': { kind: 'project', gloss: 'it', licence: 'CC BY-SA 4.0' },
	'ko-grammar-fr': { kind: 'project', gloss: 'fr', licence: 'CC BY-SA 4.0' },
	'ko-grammar-ru': { kind: 'project', gloss: 'ru', licence: 'CC BY-SA 4.0' },
	'ko-course': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'ko-travel': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'ko-phrasebook': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'ko-culture': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'ko-decks': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'ko-exam-topik1': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'ko-exam-topik2': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'commons-audio-ko': { kind: 'local', gloss: 'en', licence: 'per file' },
	'ko-sayings': { kind: 'language', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'ko-collocations': { kind: 'language', gloss: 'en', licence: 'CC BY-SA 4.0' }
};

// ---- Rule q: the Lithuanian packs (#206) ----

/**
 * The Lithuanian packs server/tools/lithuanianpacks builds (#206; docs/sources.md, "Lithuanian (#206)"), with the
 * kinds, meaning languages and licences of rule l.
 */
export const LITHUANIAN_PACKS = {
	'lt-words': { kind: 'language', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'lt-forms': { kind: 'language', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'lt-frequency': { kind: 'language', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'enwiktionary-lt-en': { kind: 'meanings', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'dewiktionary-lt-de': { kind: 'meanings', gloss: 'de', licence: 'CC BY-SA 4.0' },
	'lt-words-ai': { kind: 'language', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'lt-forms-ai': { kind: 'language', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'lt-en-ai': { kind: 'meanings', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'lt-de-ai': { kind: 'meanings', gloss: 'de', licence: 'CC BY-SA 4.0' },
	'lt-sentences-tatoeba-en': { kind: 'sentences', gloss: 'en', licence: 'CC BY 2.0 FR' },
	'lt-sentences-tatoeba-de': { kind: 'sentences', gloss: 'de', licence: 'CC BY 2.0 FR' },
	'lt-levels': { kind: 'language', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'lt-grammar': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'lt-decks': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'lt-course': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'lt-travel': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'lt-phrasebook': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'lt-culture': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'lt-sayings': { kind: 'language', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'lt-collocations': { kind: 'language', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'lt-grammar-de': { kind: 'project', gloss: 'de', licence: 'CC BY-SA 4.0' },
	'lt-grammar-hr': { kind: 'project', gloss: 'hr', licence: 'CC BY-SA 4.0' },
	'lt-grammar-es': { kind: 'project', gloss: 'es', licence: 'CC BY-SA 4.0' },
	'lt-grammar-fr': { kind: 'project', gloss: 'fr', licence: 'CC BY-SA 4.0' },
	'lt-grammar-it': { kind: 'project', gloss: 'it', licence: 'CC BY-SA 4.0' },
	'lt-grammar-pt': { kind: 'project', gloss: 'pt', licence: 'CC BY-SA 4.0' }
};

// ---- Rule s: the English packs (English plan) ----

/**
 * The English packs server/tools/englishpacks builds (docs/superpowers/plans/2026-12-24-english-plan.md; docs/sources.md,
 * "English"), with the kinds, meaning languages and licences of rule l. enwiktionary-en-en holds English definitions,
 * so its meaning language is English like every other English meaning pack's.
 */
export const ENGLISH_PACKS = {
	'en-words': { kind: 'language', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'en-forms': { kind: 'language', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'enwiktionary-en-en': { kind: 'meanings', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'dewiktionary-en-de': { kind: 'meanings', gloss: 'de', licence: 'CC BY-SA 4.0' },
	'enwiktionary-en-hr': { kind: 'meanings', gloss: 'hr', licence: 'CC BY-SA 4.0' },
	'en-frequency': { kind: 'language', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'en-levels': { kind: 'language', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'en-hr-ai': { kind: 'meanings', gloss: 'hr', licence: 'CC BY-SA 4.0' },
	'en-sentences-tatoeba-de': { kind: 'sentences', gloss: 'de', licence: 'CC BY 2.0 FR' },
	'en-sentences-tatoeba-hr': { kind: 'sentences', gloss: 'hr', licence: 'CC BY 2.0 FR' },
	'en-grammar-de': { kind: 'project', gloss: 'de', licence: 'CC BY-SA 4.0' },
	'en-grammar-hr': { kind: 'project', gloss: 'hr', licence: 'CC BY-SA 4.0' },
	'en-sayings': { kind: 'language', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'en-decks': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'en-course': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'en-exam-a1': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'en-exam-a2': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'en-travel': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'en-culture': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'en-phrasebook': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'en-collocations': { kind: 'language', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'en-exam-b1': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'en-exam-b2': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'en-grammar-es': { kind: 'project', gloss: 'es', licence: 'CC BY-SA 4.0' },
	'en-grammar-zh': { kind: 'project', gloss: 'zh', licence: 'CC BY-SA 4.0' },
	'en-grammar-ja': { kind: 'project', gloss: 'ja', licence: 'CC BY-SA 4.0' },
	'en-grammar-ko': { kind: 'project', gloss: 'ko', licence: 'CC BY-SA 4.0' },
	'en-grammar-pt': { kind: 'project', gloss: 'pt', licence: 'CC BY-SA 4.0' },
	'en-grammar-ru': { kind: 'project', gloss: 'ru', licence: 'CC BY-SA 4.0' },
	'en-grammar-fr': { kind: 'project', gloss: 'fr', licence: 'CC BY-SA 4.0' },
	'en-grammar-it': { kind: 'project', gloss: 'it', licence: 'CC BY-SA 4.0' }
};

// ---- Rule t: the French packs ----

/**
 * The French packs server/tools/romancepacks builds (docs/sources.md, "French"), with the kinds, meaning languages and
 * licences of rule l.
 */
export const FRENCH_PACKS = {
	'fr-words': { kind: 'language', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'fr-forms': { kind: 'language', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'enwiktionary-fr-en': { kind: 'meanings', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'dewiktionary-fr-de': { kind: 'meanings', gloss: 'de', licence: 'CC BY-SA 4.0' },
	'fr-frequency': { kind: 'language', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'fr-levels': { kind: 'language', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'fr-sentences-tatoeba-en': { kind: 'sentences', gloss: 'en', licence: 'CC BY 2.0 FR' },
	'fr-sentences-tatoeba-de': { kind: 'sentences', gloss: 'de', licence: 'CC BY 2.0 FR' },
	'fr-grammar': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'fr-grammar-de': { kind: 'project', gloss: 'de', licence: 'CC BY-SA 4.0' },
	'fr-grammar-hr': { kind: 'project', gloss: 'hr', licence: 'CC BY-SA 4.0' },
	'fr-grammar-es': { kind: 'project', gloss: 'es', licence: 'CC BY-SA 4.0' },
	'fr-grammar-it': { kind: 'project', gloss: 'it', licence: 'CC BY-SA 4.0' },
	'fr-grammar-pt': { kind: 'project', gloss: 'pt', licence: 'CC BY-SA 4.0' },
	'fr-grammar-ru': { kind: 'project', gloss: 'ru', licence: 'CC BY-SA 4.0' },
	'fr-grammar-zh': { kind: 'project', gloss: 'zh', licence: 'CC BY-SA 4.0' },
	'fr-grammar-ja': { kind: 'project', gloss: 'ja', licence: 'CC BY-SA 4.0' },
	'fr-grammar-ko': { kind: 'project', gloss: 'ko', licence: 'CC BY-SA 4.0' },
	'fr-decks': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'fr-course': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'fr-exam-a1': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'fr-exam-a2': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'fr-travel': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'fr-culture': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'fr-phrasebook': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'fr-sayings': { kind: 'language', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'fr-families': { kind: 'language', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'fr-collocations': { kind: 'language', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'fr-exam-b1': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'fr-exam-b2': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' }
};

/** The Italian packs (rule u): built by server/tools/romancepacks --language it (docs/sources.md, "Italian"). */
export const ITALIAN_PACKS = {
	'it-words': { kind: 'language', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'it-forms': { kind: 'language', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'enwiktionary-it-en': { kind: 'meanings', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'dewiktionary-it-de': { kind: 'meanings', gloss: 'de', licence: 'CC BY-SA 4.0' },
	'it-frequency': { kind: 'language', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'it-levels': { kind: 'language', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'it-sentences-tatoeba-en': { kind: 'sentences', gloss: 'en', licence: 'CC BY 2.0 FR' },
	'it-sentences-tatoeba-de': { kind: 'sentences', gloss: 'de', licence: 'CC BY 2.0 FR' },
	'it-grammar': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'it-grammar-de': { kind: 'project', gloss: 'de', licence: 'CC BY-SA 4.0' },
	'it-grammar-hr': { kind: 'project', gloss: 'hr', licence: 'CC BY-SA 4.0' },
	'it-grammar-es': { kind: 'project', gloss: 'es', licence: 'CC BY-SA 4.0' },
	'it-grammar-fr': { kind: 'project', gloss: 'fr', licence: 'CC BY-SA 4.0' },
	'it-grammar-pt': { kind: 'project', gloss: 'pt', licence: 'CC BY-SA 4.0' },
	'it-grammar-ru': { kind: 'project', gloss: 'ru', licence: 'CC BY-SA 4.0' },
	'it-grammar-zh': { kind: 'project', gloss: 'zh', licence: 'CC BY-SA 4.0' },
	'it-grammar-ja': { kind: 'project', gloss: 'ja', licence: 'CC BY-SA 4.0' },
	'it-grammar-ko': { kind: 'project', gloss: 'ko', licence: 'CC BY-SA 4.0' },
	'it-decks': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'it-course': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'it-exam-a1': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'it-exam-a2': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'it-travel': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'it-culture': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'it-phrasebook': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'it-sayings': { kind: 'language', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'it-families': { kind: 'language', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'it-collocations': { kind: 'language', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'it-exam-b1': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' },
	'it-exam-b2': { kind: 'project', gloss: 'en', licence: 'CC BY-SA 4.0' }
};

/** The languages whose packs follow the one-pair rule, each with its table (rules l, m, n, o, p, q, s, t and u). */
const ONE_PAIR_LANGUAGES = [
	{ lang: 'ru', name: 'Russian', table: RUSSIAN_PACKS, tableName: 'RUSSIAN_PACKS', section: 'Russian' },
	{
		lang: 'pt',
		name: 'Portuguese',
		table: PORTUGUESE_PACKS,
		tableName: 'PORTUGUESE_PACKS',
		section: 'Portuguese (European)'
	},
	{ lang: 'ms', name: 'Malay', table: MALAY_PACKS, tableName: 'MALAY_PACKS', section: 'Malay (#210)' },
	{ lang: 'ko', name: 'Korean', table: KOREAN_PACKS, tableName: 'KOREAN_PACKS', section: 'Korean' },
	{ lang: 'es', name: 'Spanish', table: SPANISH_PACKS, tableName: 'SPANISH_PACKS', section: 'Spanish (#207)' },
	{
		lang: 'lt',
		name: 'Lithuanian',
		table: LITHUANIAN_PACKS,
		tableName: 'LITHUANIAN_PACKS',
		section: 'Lithuanian (#206)'
	},
	{ lang: 'en', name: 'English', table: ENGLISH_PACKS, tableName: 'ENGLISH_PACKS', section: 'English' },
	{ lang: 'fr', name: 'French', table: FRENCH_PACKS, tableName: 'FRENCH_PACKS', section: 'French' },
	{ lang: 'it', name: 'Italian', table: ITALIAN_PACKS, tableName: 'ITALIAN_PACKS', section: 'Italian' }
];

/**
 * russianProblems checks rule l, and the same rule for Portuguese (rule m), Malay (rule n), Korean (rule o) and Spanish (rule p). manifests maps the id of each pack under
 * plugins/data to [dir, manifest].
 */
function russianProblems(root, manifests) {
	return ONE_PAIR_LANGUAGES.flatMap((l) => onePairProblems(root, manifests, l));
}

/** onePairProblems checks the packs of one language against its table (rules l and m). */
function onePairProblems(root, manifests, { lang, name, table, tableName, section }) {
	const problems = [];
	const undeclared = `a ${name} pack ("language": "${lang}") that is not in ${tableName} (scripts/check-sources.mjs); declare its kind, meaning language and licence there and in docs/sources.md, "${section}"`;
	for (const [id, [rel, m]] of manifests) {
		const declared = table[id];
		if (!declared) {
			if (m.language === lang && m.type !== 'font') problems.push(`${rel}/manifest.json: ${id}: ${undeclared}`);
			continue;
		}
		const where = `${rel}/manifest.json: ${id}`;
		if (m.language !== lang) problems.push(`${where}: a ${name} pack must state "language": "${lang}"`);
		const gloss = m.glossLanguage;
		// A project pack in German (the German grammar) may leave "glossLanguage" out: it then comes with every choice.
		const unmarkedProject = declared.kind === 'project' && gloss === undefined;
		if (declared.kind === 'language') {
			if (gloss !== undefined)
				problems.push(`${where}: a language-only ${name} pack has no meanings, so no "glossLanguage"`);
		} else if (declared.gloss === 'en') {
			if (gloss !== undefined && gloss !== 'en')
				problems.push(`${where}: one language pair per pack: "glossLanguage" must be absent (English)`);
		} else if (gloss !== declared.gloss && !unmarkedProject) {
			problems.push(`${where}: one language pair per pack: "glossLanguage" must be "${declared.gloss}"`);
		}
		if (
			declared.kind !== 'local' &&
			!(typeof m.license === 'string' && licenceWords(m.license).includes(licenceWords(declared.licence)))
		)
			problems.push(`${where}: the licence must keep ${declared.licence}, got ${JSON.stringify(m.license)}`);
	}
	for (const [id, language, gloss] of remoteRows(root)) {
		const declared = table[id];
		const where = `plugins/data/remote-packs.tsv: ${id}`;
		if (!declared) {
			if (language === lang) problems.push(`${where}: ${undeclared}`);
			continue;
		}
		if (declared.kind === 'local') {
			problems.push(`${where}: a local-only pack is never pinned as a remote pack`);
			continue;
		}
		if (language !== lang) problems.push(`${where}: language must be "${lang}", got "${language}"`);
		const want = declared.gloss === 'en' ? '-' : declared.gloss;
		if (gloss !== want) problems.push(`${where}: gloss must be "${want}", got "${gloss}"`);
	}
	return problems;
}

export const MAX_NOTICE_BYTES = 4000;
/** The theme packs built into the server binary (server/internal/themes). */
export const BUILTIN_THEMES = 'server/internal/themes/builtin';

// Go's RE2 `\s` is ASCII whitespace only ([\t\n\f\r ]), so the URL part
// spells it out: a no-break space in a URL is part of the URL, as on the
// server.
const NOTICE_LINK = /\[([^[\]\n]+)\]\(([^()\t\n\f\r ]*)\)/g;
const PACK_ID = /^[a-z][a-z0-9]*(?:-[a-z0-9]+)*$/;

// What Go's strings.TrimSpace removes (unicode.IsSpace): unlike JS trim(),
// it includes U+0085 and excludes U+FEFF.
const GO_SPACE = '[\\t\\n\\v\\f\\r \\u0085\\u00a0\\u1680\\u2000-\\u200a\\u2028\\u2029\\u202f\\u205f\\u3000]';
const GO_TRIM = new RegExp(`^${GO_SPACE}+|${GO_SPACE}+$`, 'g');

const isHex = (c) => /^[0-9a-fA-F]$/.test(c ?? '');
const hexString = (s) => s.slice(0, 3);

/**
 * goUnescapeProblem mirrors the checks of net/url's unescape: every `%`
 * starts a two-hex-digit escape; in a host an escape below %80 other
 * than %25 is refused, and so is any ASCII character Go would escape
 * there. Returns a message or ''.
 */
function goUnescapeProblem(s, host) {
	for (let i = 0; i < s.length;) {
		const c = s[i];
		if (c === '%') {
			if (i + 2 >= s.length || !isHex(s[i + 1]) || !isHex(s[i + 2])) {
				return `invalid URL escape "${hexString(s.slice(i))}"`;
			}
			if (host && parseInt(s[i + 1], 16) < 8 && s.slice(i, i + 3) !== '%25') {
				return `invalid URL escape "${s.slice(i, i + 3)}"`;
			}
			i += 3;
			continue;
		}
		if (host && c.charCodeAt(0) < 0x80 && !/[A-Za-z0-9\-_.~!$&'()*+,;=:[\]<>"]/.test(c)) {
			return `invalid character "${c}" in host name`;
		}
		i++;
	}
	return '';
}

/** validOptionalPort mirrors net/url: '' or ':' followed by digits only. */
const validOptionalPort = (p) => p === '' || /^:[0-9]*$/.test(p);

/**
 * goURLProblem mirrors dict.validateNoticeURL, which uses Go's url.Parse:
 * the fragment and path must hold valid escapes (the query is not
 * checked), the authority must carry no user information, the host
 * follows Go's host rules, and the host name must not be empty. The
 * port check (at most 65535) is the server's own. Returns a message or ''.
 */
function goURLProblem(raw) {
	if (!raw.startsWith('https://')) return 'only https:// links are allowed';
	const hash = raw.indexOf('#');
	const beforeFragment = hash < 0 ? raw : raw.slice(0, hash);
	const fragment = hash < 0 ? '' : raw.slice(hash + 1);
	let rest = beforeFragment.slice('https:'.length);
	if (!(rest.endsWith('?') && rest.split('?').length === 2)) {
		const q = rest.indexOf('?');
		if (q >= 0) rest = rest.slice(0, q);
	}
	let authority = rest.slice(2);
	let path = '';
	const slash = authority.indexOf('/');
	if (slash >= 0) [authority, path] = [authority.slice(0, slash), authority.slice(slash)];

	let problem = '';
	let host = authority;
	const at = authority.lastIndexOf('@');
	if (at >= 0) host = authority.slice(at + 1);
	if (host.startsWith('[')) {
		const close = host.lastIndexOf(']');
		if (close < 0) problem = "missing ']' in host";
		else if (!validOptionalPort(host.slice(close + 1)))
			problem = `invalid port "${host.slice(close + 1)}" after host`;
	} else {
		const colon = host.lastIndexOf(':');
		if (colon >= 0 && !validOptionalPort(host.slice(colon)))
			problem = `invalid port "${host.slice(colon)}" after host`;
	}
	problem ||= goUnescapeProblem(host, true) || goUnescapeProblem(path, false) || goUnescapeProblem(fragment, false);
	if (problem) return `invalid URL: ${problem}`;
	if (at >= 0) return 'the URL must not carry user information';

	// Hostname and Port, as Go splits them.
	let hostname = host;
	let port = '';
	const colon = host.lastIndexOf(':');
	if (colon >= 0 && validOptionalPort(host.slice(colon)))
		[hostname, port] = [host.slice(0, colon), host.slice(colon + 1)];
	if (hostname.startsWith('[') && hostname.endsWith(']')) hostname = hostname.slice(1, -1);
	if (host === '' || hostname === '') return 'the URL has no host';
	if (port !== '' && !(Number(port) <= 65535)) return `the URL port ${port} is out of range`;
	return '';
}

const isBidiControl = (c) => (c >= 0x202a && c <= 0x202e) || (c >= 0x2066 && c <= 0x2069);

/**
 * noticeProblems mirrors the server's check of a manifest notice: the
 * pack loader trims it (strings.TrimSpace) and dict.ValidateNotice then
 * checks it. The shared vectors in scripts/testdata/notice-vectors.json
 * hold both to the same answers. Returns messages.
 */
export function noticeProblems(raw) {
	const s = raw.replace(GO_TRIM, '');
	const out = [];
	const bytes = Buffer.byteLength(s, 'utf8');
	if (bytes > MAX_NOTICE_BYTES) out.push(`notice is ${bytes} bytes, at most ${MAX_NOTICE_BYTES} allowed`);
	for (const ch of s) {
		const c = ch.codePointAt(0);
		if (ch !== '\n' && ch !== '\t' && (c < 0x20 || c === 0x7f || (c >= 0x80 && c < 0xa0))) {
			out.push(`notice contains the control character ${codePoint(c)} (only line breaks and tabs are allowed)`);
			break;
		}
		if (isBidiControl(c)) {
			out.push(
				`notice contains the bidirectional control character ${codePoint(c)}, which can reorder the displayed text`
			);
			break;
		}
	}
	for (const [, text, url] of s.matchAll(NOTICE_LINK)) {
		const reason = goURLProblem(url);
		if (reason) out.push(`notice link [${text}](${url}): ${reason}`);
	}
	const rest = s.replace(NOTICE_LINK, '');
	const i = rest.indexOf('](');
	if (i >= 0) {
		out.push(
			`notice has a malformed link near "${rest.slice(Math.max(0, i - 20), i + 20).replace(/\n/g, ' ')}": write links as [text](https://...), with no brackets in the text and no parentheses or spaces in the URL`
		);
	}
	return out;
}

const codePoint = (c) => `U+${c.toString(16).toUpperCase().padStart(4, '0')}`;

/** remotePackIds lists the packs plugins/data/remote-packs.tsv pins (#421); none without the file. */
export function remotePackIds(root) {
	const file = join(root, 'plugins/data/remote-packs.tsv');
	if (!existsSync(file)) return [];
	return readFileSync(file, 'utf8')
		.split('\n')
		.filter((l) => l.trim() !== '' && !l.startsWith('#'))
		.map((l) => l.split('\t')[0]);
}

/** packDirs lists the subdirectories of dir (none when dir is missing). */
function packDirs(dir) {
	if (!existsSync(dir)) return [];
	// A dot-folder is a tool's state, not a pack (plugins/data/.fetched, server/tools/datapacks, #421).
	return readdirSync(dir)
		.sort()
		.filter((n) => !n.startsWith('.') && statSync(join(dir, n)).isDirectory());
}

/**
 * docPackIds extracts the pack ids docs/sources.md names per pack: in the
 * first cell of a table whose header's first cell is "Pack", and in a
 * "- **Name** (`id`" list item. Other tables (field lists and the like)
 * are not about packs.
 */
export function docPackIds(text) {
	const ids = new Set();
	let packTable = false;
	let inTable = false;
	for (const line of text.split('\n')) {
		let scope = '';
		if (line.startsWith('|')) {
			const first = line.split('|')[1] ?? '';
			if (!inTable)
				packTable = first.trim() === 'Pack'; // the header row
			else if (packTable) scope = first;
			inTable = true;
		} else {
			inTable = false;
			scope = line.match(/^\s*- \*\*[^*]+\*\* \((`[^`]+`)/)?.[1] ?? '';
		}
		for (const [, id] of scope.matchAll(/`([^`]+)`/g)) if (PACK_ID.test(id)) ids.add(id);
	}
	return ids;
}

const FONT_FILE = /\.(woff2?|ttf|otf)$/i;
const FONT_ROOTS = ['apps/web/src', 'apps/web/static'];

/** fontFiles lists the font files under the web app's source and static roots (repo-relative). */
function fontFiles(root) {
	const out = [];
	const walk = (rel) => {
		for (const e of readdirSync(join(root, rel), { withFileTypes: true })) {
			const child = `${rel}/${e.name}`;
			if (e.isDirectory()) walk(child);
			else if (FONT_FILE.test(e.name)) out.push(child);
		}
	};
	for (const base of FONT_ROOTS) if (existsSync(join(root, base))) walk(base);
	return out.sort();
}

/** docSections splits docs/sources.md at its `## ` headings. */
const docSections = (doc) => doc.split(/^## /m);

const ICON_DIR = 'apps/web/src/lib/ui/icons';

/** iconFiles lists the vendored icon modules (rule f). */
function iconFiles(root) {
	if (!existsSync(join(root, ICON_DIR))) return [];
	return readdirSync(join(root, ICON_DIR))
		.filter((name) => name.endsWith('.ts') && !name.endsWith('.test.ts') && !name.endsWith('.d.ts'))
		.map((name) => `${ICON_DIR}/${name}`)
		.sort();
}

/** namedWithLicence checks rules e and f: each file is named in a docs section that names an existing licence text. */
function namedWithLicence(root, doc, files, what) {
	const problems = [];
	for (const rel of files) {
		const name = '`' + rel.split('/').pop() + '`';
		const sections = docSections(doc).filter((s) => s.includes(name));
		if (sections.length === 0) {
			problems.push(
				`${rel}: ${what} is not named in docs/sources.md; name the file, in backticks, in a section that also names its licence text (\`apps/web/static/<NAME>.TXT\`)`
			);
			continue;
		}
		const licensed = sections.some((s) =>
			[...s.matchAll(/`apps\/web\/static\/([A-Za-z0-9._-]+\.TXT)`/g)].some(([, f]) =>
				existsSync(join(root, 'apps/web/static', f))
			)
		);
		if (!licensed)
			problems.push(
				`${rel}: the docs/sources.md section naming it names no licence text that exists under apps/web/static`
			);
	}
	return problems;
}

/** fontProblems checks rule e for every bundled font file. */
const fontProblems = (root, doc) => namedWithLicence(root, doc, fontFiles(root), 'bundled font');

/** fontPackProblems checks rule j: fonts maps a committed font pack's id to [dir, manifest]. */
function fontPackProblems(root, doc, fonts) {
	const problems = [];
	// A quote inside a Markdown table escapes its pipes (\|).
	const flat = doc.replace(/\\\|/g, '|').replace(/\s+/g, ' ');
	for (const [id, [rel, m]] of fonts) {
		const lic = join(root, rel, 'LICENSE');
		const text = existsSync(lic) ? readFileSync(lic, 'utf8') : '';
		if (!/SIL OPEN FONT LICENSE Version 1\.1/.test(text)) {
			problems.push(
				`${rel}: LICENSE must be the SIL Open Font License 1.1 (the upstream OFL.txt byte for byte) for font pack ${id}`
			);
			continue;
		}
		const copyright = oflCopyright(text);
		if (copyright === '') {
			problems.push(`${rel}: LICENSE has no copyright notice before "This Font Software is licensed"`);
			continue;
		}
		if (!flat.includes(copyright))
			problems.push(`${rel}: docs/sources.md does not quote its copyright notice "${copyright}"`);
		if (typeof m.attribution !== 'string' || !m.attribution.includes(copyright)) {
			problems.push(`${rel}/manifest.json: the attribution does not carry its copyright notice "${copyright}"`);
		}
	}
	return problems;
}

/** checkSources returns the list of problems under repo root `root`. */
export function checkSources(root) {
	const problems = [];
	const bundled = new Map(); // manifest id -> dir (plugins/data)
	const versions = new Map(); // manifest id -> version (plugins/data)
	const fonts = new Map(); // manifest id -> [dir, manifest] of a font pack (plugins/data)
	const known = new Set([
		...LOCAL_ONLY_PACKS,
		...FETCHED_PACKS,
		...GENERATED_PACKS,
		...Object.keys(RUSSIAN_PACKS),
		...Object.keys(PORTUGUESE_PACKS),
		...Object.keys(MALAY_PACKS),
		...Object.keys(KOREAN_PACKS),
		...Object.keys(SPANISH_PACKS),
		...Object.keys(LITHUANIAN_PACKS),
		...Object.keys(ENGLISH_PACKS),
		...Object.keys(FRENCH_PACKS),
		...Object.keys(ITALIAN_PACKS)
	]);
	const manifests = new Map(); // manifest id -> [dir, manifest] (plugins/data), for rule l

	for (const base of ['plugins/data', 'plugins/samples', BUILTIN_THEMES]) {
		for (const name of packDirs(join(root, base))) {
			const rel = `${base}/${name}`;
			const file = join(root, rel, 'manifest.json');
			if (!existsSync(file)) {
				problems.push(`${rel}: no manifest.json; add one with id, license and attribution`);
				continue;
			}
			let m;
			try {
				m = JSON.parse(readFileSync(file, 'utf8'));
			} catch (e) {
				problems.push(`${rel}/manifest.json: not valid JSON (${e.message})`);
				continue;
			}
			const id = typeof m.id === 'string' ? m.id : '';
			if (!id) problems.push(`${rel}/manifest.json: missing "id"`);
			else {
				known.add(id);
				if (base !== 'plugins/samples') bundled.set(id, rel);
				if (base === 'plugins/data') versions.set(id, m.version);
				if (base === 'plugins/data' && m.type === 'font') fonts.set(id, [rel, m]);
				if (base === 'plugins/data') manifests.set(id, [rel, m]);
			}
			if (base === BUILTIN_THEMES) {
				const lic = join(root, rel, 'LICENSE');
				if (!existsSync(lic) || readFileSync(lic, 'utf8').trim() === '') {
					problems.push(
						`${rel}: LICENSE is missing or empty; copy the palette's licence text verbatim from upstream`
					);
				}
			}
			for (const f of ['license', 'attribution']) {
				if (typeof m[f] !== 'string' || m[f].trim() === '') {
					problems.push(`${rel}/manifest.json: "${f}" is missing or empty; state it as the publisher does`);
				}
			}
			if (PROJECT_PACKS.includes(id) && base !== 'plugins/samples') {
				if (typeof m.license !== 'string' || !/^CC-BY-SA-4\.0( \(.*)?$/.test(m.license)) {
					problems.push(
						`${rel}/manifest.json: project-written pack must state license "CC-BY-SA-4.0" (SPDX), got ${JSON.stringify(m.license)}`
					);
				}
				if (typeof m.attribution !== 'string' || !m.attribution.includes(PROJECT_CREDIT)) {
					problems.push(`${rel}/manifest.json: attribution must carry the credit "${PROJECT_CREDIT}"`);
				}
				const lic = join(root, rel, 'LICENSE');
				if (
					!existsSync(lic) ||
					!readFileSync(lic, 'utf8').includes('Attribution-ShareAlike 4.0 International')
				) {
					problems.push(
						`${rel}: LICENSE must be the CC BY-SA 4.0 legal code (verbatim from creativecommons.org)`
					);
				}
			}
			if (m.notice !== undefined) {
				if (typeof m.notice !== 'string') problems.push(`${rel}/manifest.json: "notice" must be a string`);
				else {
					for (const p of noticeProblems(m.notice)) problems.push(`${rel}/manifest.json: ${p}`);
					// Beyond the server: Go's JSON decoding turns invalid UTF-8 into
					// U+FFFD silently, so a broken encoding is caught here.
					if (m.notice.includes('\ufffd')) {
						problems.push(
							`${rel}/manifest.json: notice holds U+FFFD; the file is probably not valid UTF-8`
						);
					}
				}
			}
		}
	}

	// The remote packs (#421) are checked like the others once `make data` put them in place; an absent one is one
	// problem that says so, not a problem for every rule that needs it.
	const missingRemote = remotePackIds(root).filter((id) => !versions.has(id));
	if (missingRemote.length > 0) {
		problems.push(`plugins/data: the remote packs ${missingRemote.join(', ')} are missing; run make data`);
		return problems;
	}

	problems.push(...generatedProblems(root, versions));
	problems.push(...derivedProblems(versions));

	const docFile = join(root, 'docs/sources.md');
	if (!existsSync(docFile)) {
		problems.push('docs/sources.md: file is missing');
		return problems;
	}
	const doc = readFileSync(docFile, 'utf8');
	for (const [id, rel] of bundled) {
		if (!doc.includes('`' + id + '`')) {
			problems.push(
				`docs/sources.md: bundled pack "${id}" (${rel}) is not mentioned; add it, in backticks, to the tables`
			);
		}
	}
	problems.push(...embeddedDataProblems(root));
	problems.push(...imagesProblems(root, doc));
	problems.push(...speechProblems(root, doc));
	problems.push(...fontProblems(root, doc));
	problems.push(...fontPackProblems(root, doc, fonts));
	problems.push(...namedWithLicence(root, doc, iconFiles(root), 'vendored icon set'));
	problems.push(...russianProblems(root, manifests));
	for (const id of docPackIds(doc)) {
		if (!known.has(id)) {
			problems.push(
				`docs/sources.md: names pack "${id}", which is not under plugins/data or plugins/samples; remove the row, or add it to LOCAL_ONLY_PACKS in scripts/check-sources.mjs if it is an optional local-only pack`
			);
		}
	}
	return problems;
}

function main() {
	const root = resolve(process.argv[2] ?? fileURLToPath(new URL('..', import.meta.url)));
	const problems = checkSources(root);
	if (problems.length) {
		console.error(`check-sources: ${problems.length} problem(s)`);
		for (const p of problems) console.error(`  - ${p}`);
		process.exit(1);
	}
	console.log('check-sources: packs, docs/sources.md and notices agree');
}

if (process.argv[1] && resolve(process.argv[1]) === fileURLToPath(import.meta.url)) main();
