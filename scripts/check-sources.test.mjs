// Tests of the sources consistency check, on synthetic repositories:
//   node --test scripts/check-sources.test.mjs
import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { dirname, join } from 'node:path';
import { after, test } from 'node:test';
import { fileURLToPath } from 'node:url';
import {
	FETCHED_PACKS,
	GENERATED_PACKS,
	LOCAL_ONLY_PACKS,
	PORTUGUESE_PACKS,
	MALAY_PACKS,
	KOREAN_PACKS,
	LITHUANIAN_PACKS,
	RUSSIAN_PACKS,
	SPANISH_PACKS,
	checkSources,
	docPackIds,
	noticeProblems,
	derivedProblems
} from './check-sources.mjs';

const script = fileURLToPath(new URL('./check-sources.mjs', import.meta.url));
const dirs = [];
after(() => dirs.forEach((d) => rmSync(d, { recursive: true, force: true })));

const GOOD = { license: 'MIT', attribution: 'someone' };
const DOC = [
	'# Sources',
	'| Pack | Provides |',
	'|---|---|',
	'| **A** (`pack-a`) | x |',
	'Optional: **H** (`hsk30-words`).',
	'- **B** (`pack-b`, unit `word`): list item',
	''
].join('\n');

/** repo builds a temp repository: packs maps "plugins/data/x" to a manifest (or null for none). */
function repo(packs, doc = DOC) {
	const root = mkdtempSync(join(tmpdir(), 'check-sources-'));
	dirs.push(root);
	for (const [rel, manifest] of Object.entries(packs)) {
		mkdirSync(join(root, rel), { recursive: true });
		if (manifest) writeFileSync(join(root, rel, 'manifest.json'), JSON.stringify(manifest));
	}
	mkdirSync(join(root, 'docs'), { recursive: true });
	if (doc !== null) writeFileSync(join(root, 'docs/sources.md'), doc);
	return root;
}

const okPacks = () => ({
	'plugins/data/pack-a': { id: 'pack-a', ...GOOD },
	'plugins/data/pack-b': { id: 'pack-b', ...GOOD, notice: 'Fine. [Site](https://example.org/x)' },
	'plugins/samples/mini': { id: 'mini', ...GOOD }
});

test('a consistent repository passes', () => {
	assert.deepEqual(checkSources(repo(okPacks())), []);
});

test('a pack without manifest, or with empty license/attribution, is reported', () => {
	const p = okPacks();
	p['plugins/samples/none'] = null;
	p['plugins/samples/mini'] = { id: 'mini', license: ' ', attribution: '' };
	const out = checkSources(repo(p)).join('\n');
	assert.match(out, /plugins\/samples\/none: no manifest\.json/);
	assert.match(out, /plugins\/samples\/mini\/manifest\.json: "license" is missing or empty/);
	assert.match(out, /plugins\/samples\/mini\/manifest\.json: "attribution" is missing or empty/);
});

test('a pinned remote pack that is not fetched is one problem naming make data (#421)', () => {
	const root = repo(okPacks());
	writeFileSync(
		join(root, 'plugins/data/remote-packs.tsv'),
		'# id\tversion\n' + 'pack-a\t1\t1\tx\ty\nghost\t1\t1\tx\ty\n'
	);
	assert.deepEqual(checkSources(root), ['plugins/data: the remote packs ghost are missing; run make data']);
});

test("a dot-folder under plugins/data is a tool's state, not a pack (#421)", () => {
	const p = okPacks();
	p['plugins/data/.fetched'] = null;
	assert.deepEqual(checkSources(repo(p)), []);
});

test('a bundled pack missing from the docs is reported; a sample need not be', () => {
	const p = okPacks();
	p['plugins/data/pack-c'] = { id: 'pack-c', ...GOOD };
	const out = checkSources(repo(p)).join('\n');
	assert.match(out, /bundled pack "pack-c"/);
	assert.doesNotMatch(out, /"mini"/);
});

test('a doc id that matches no pack is reported unless allow-listed', () => {
	const doc =
		DOC + '| Pack | Provides |\n|---|---|\n| **Gone** (`ghost-pack`) | x |\n- **L** (`hsk30-words`, local)\n';
	const out = checkSources(repo(okPacks(), doc));
	assert.equal(out.length, 1);
	assert.match(out[0], /names pack "ghost-pack"/);
});

test('generated sentence packs may be named while absent, and are checked once present', () => {
	assert.deepEqual([...GENERATED_PACKS].sort(), [
		'de-frequency',
		'de-hr-ai',
		'de-sentences-tatoeba-en',
		'de-sentences-tatoeba-hr',
		'dewiktionary-hr',
		'enwiktionary-de-en',
		'han-origins-wiktionary',
		'handedict',
		'ja-sentences-tatoeba',
		'jmdict-de',
		'jmdict-es',
		'wiktionary-pitch',
		'zh-sentences-tatoeba'
	]);
	const doc =
		DOC +
		'| Pack | Provides |\n|---|---|\n| **T** (`zh-sentences-tatoeba`) | x |\n| **U** (`ja-sentences-tatoeba`) | x |\n';
	// Before server/tools/tatoeba ran: the docs describe them, nothing is wrong.
	assert.deepEqual(checkSources(repo(okPacks(), doc)), []);
	// Generated (and pinned): they are bundled packs like any other.
	const p = okPacks();
	p['plugins/data/zh-sentences-tatoeba'] = {
		id: 'zh-sentences-tatoeba',
		version: '2000-01-02',
		...GOOD,
		notice: 'From [Tatoeba](https://tatoeba.org).'
	};
	p['plugins/data/ja-sentences-tatoeba'] = {
		id: 'ja-sentences-tatoeba',
		version: '2000-01-02',
		license: '',
		attribution: 'x'
	};
	const pinned = (root) => {
		mkdirSync(join(root, 'server/tools/tatoeba'), { recursive: true });
		writeFileSync(
			join(root, 'server/tools/tatoeba/pin.json'),
			JSON.stringify({ exportDate: '2000-01-02', archives: [{ sha256: 'cd'.repeat(32) }] })
		);
		return root;
	};
	const out = checkSources(pinned(repo(p, doc))).join('\n');
	assert.match(out, /ja-sentences-tatoeba\/manifest\.json: "license" is missing or empty/);
	assert.doesNotMatch(out, /zh-sentences-tatoeba/);
	// Present but not in the docs: reported.
	assert.match(checkSources(pinned(repo(p))).join('\n'), /bundled pack "zh-sentences-tatoeba"/);
});

test('generated packs follow server/tools/tatoeba/pin.json', () => {
	const doc =
		DOC +
		'| Pack | Provides |\n|---|---|\n| **T** (`zh-sentences-tatoeba`) | x |\n| **U** (`ja-sentences-tatoeba`) | x |\n';
	const pin = (pinned, date = '2000-01-02') => ({
		exportDate: pinned ? date : '',
		archives: [{ name: 'a', sha256: pinned ? 'ab'.repeat(32) : '' }]
	});
	const withPin = (packs, p) => {
		const root = repo(packs, doc);
		mkdirSync(join(root, 'server/tools/tatoeba'), { recursive: true });
		writeFileSync(join(root, 'server/tools/tatoeba/pin.json'), JSON.stringify(p));
		return root;
	};
	const gen = (version) => ({
		...okPacks(),
		'plugins/data/zh-sentences-tatoeba': { id: 'zh-sentences-tatoeba', version, ...GOOD },
		'plugins/data/ja-sentences-tatoeba': { id: 'ja-sentences-tatoeba', version, ...GOOD }
	});
	// Not pinned: absence is fine; packs without a pin are not.
	assert.deepEqual(checkSources(withPin(okPacks(), pin(false))), []);
	assert.match(
		checkSources(withPin(gen('2000-01-02'), pin(false))).join('\n'),
		/zh-sentences-tatoeba.*pin\.json is not pinned/
	);
	// Pinned: both packs must exist, at the pinned export date.
	const missing = checkSources(withPin(okPacks(), pin(true))).join('\n');
	assert.match(
		missing,
		/zh-sentences-tatoeba: server\/tools\/tatoeba\/pin\.json pins the export of 2000-01-02 but plugins\/data\/zh-sentences-tatoeba is missing/
	);
	assert.match(missing, /ja-sentences-tatoeba: server\/tools\/tatoeba\/pin\.json pins/);
	assert.deepEqual(checkSources(withPin(gen('2000-01-02'), pin(true))), []);
	assert.match(
		checkSources(withPin(gen('1999-12-31'), pin(true))).join('\n'),
		/version "1999-12-31".*export date 2000-01-02/
	);
});

test('generated packs follow server/tools/wiktionary/pin.json: the packs each extract names', () => {
	const doc = DOC + '| Pack | Provides |\n|---|---|\n| **O** (`han-origins-wiktionary`) | x |\n';
	const extract = (pinned, date = '2000-01-03') => ({
		name: 'Chinese',
		language: 'zh',
		extractDate: pinned ? date : '',
		sha256: pinned ? 'ab'.repeat(32) : '',
		packs: ['han-origins-wiktionary']
	});
	const withPin = (packs, extracts) => {
		const root = repo(packs, doc);
		if (extracts) {
			mkdirSync(join(root, 'server/tools/wiktionary'), { recursive: true });
			writeFileSync(join(root, 'server/tools/wiktionary/pin.json'), JSON.stringify({ extracts }));
		}
		return root;
	};
	const gen = (version) => ({
		...okPacks(),
		'plugins/data/han-origins-wiktionary': { id: 'han-origins-wiktionary', version, ...GOOD }
	});
	// No pin file, or not pinned: absence is fine, presence is not.
	assert.deepEqual(checkSources(withPin(okPacks())), []);
	assert.deepEqual(checkSources(withPin(okPacks(), [extract(false)])), []);
	assert.match(
		checkSources(withPin(gen('2000-01-03'), [extract(false)])).join('\n'),
		/han-origins-wiktionary: plugins\/data\/han-origins-wiktionary exists but server\/tools\/wiktionary\/pin\.json does not pin it/
	);
	// Pinned: the pack must exist at the extract date.
	assert.match(
		checkSources(withPin(okPacks(), [extract(true)])).join('\n'),
		/han-origins-wiktionary: server\/tools\/wiktionary\/pin\.json pins 2000-01-03 but plugins\/data\/han-origins-wiktionary is missing; run `go run \.\/tools\/wiktionary origins`/
	);
	assert.deepEqual(checkSources(withPin(gen('2000-01-03'), [extract(true)])), []);
	assert.match(
		checkSources(withPin(gen('2000-01-02'), [extract(true)])).join('\n'),
		/version "2000-01-02" is not the pinned date 2000-01-03/
	);
	// An extract without packs (a local dictionary) asks for nothing; a pack no list knows is reported.
	const local = { name: 'Spanish', language: 'es', extractDate: '2000-01-03', sha256: 'cd'.repeat(32) };
	assert.deepEqual(checkSources(withPin(okPacks(), [extract(false), local])), []);
	assert.match(
		checkSources(withPin(okPacks(), [{ ...local, packs: ['es-wiktionary'] }])).join('\n'),
		/es-wiktionary: .*not in GENERATED_PACKS/
	);
});

test('wiktionary-pitch follows scripts/wiktionary-pitch.pin.json: the pinned Wikimedia dump', () => {
	const doc = DOC + '| Pack | Provides |\n|---|---|\n| **P** (`wiktionary-pitch`) | x |\n';
	const pin = (date, sha256, packs = ['wiktionary-pitch']) => ({ dump: { date, url: '', sha1: '', sha256 }, packs });
	const withPin = (packs, p) => {
		const root = repo(packs, doc);
		if (p) {
			mkdirSync(join(root, 'scripts'), { recursive: true });
			writeFileSync(join(root, 'scripts/wiktionary-pitch.pin.json'), JSON.stringify(p));
		}
		return root;
	};
	const gen = (version) => ({
		...okPacks(),
		'plugins/data/wiktionary-pitch': { id: 'wiktionary-pitch', version, ...GOOD }
	});
	const sum = 'ef'.repeat(32);
	// No pin file, or not pinned (a hash without a date pins nothing): absence is fine, presence is not.
	assert.deepEqual(checkSources(withPin(okPacks())), []);
	assert.deepEqual(checkSources(withPin(okPacks(), pin('', ''))), []);
	assert.deepEqual(checkSources(withPin(okPacks(), pin('', sum))), []);
	assert.match(
		checkSources(withPin(gen('2000-01-04'), pin('', ''))).join('\n'),
		/wiktionary-pitch: plugins\/data\/wiktionary-pitch exists but scripts\/wiktionary-pitch\.pin\.json does not pin the dump/
	);
	// Pinned: the pack must exist at the dump date, built by the fetch script.
	assert.match(
		checkSources(withPin(okPacks(), pin('2000-01-04', sum))).join('\n'),
		/wiktionary-pitch: scripts\/wiktionary-pitch\.pin\.json pins the dump of 2000-01-04 but plugins\/data\/wiktionary-pitch is missing; run `scripts\/fetch-wiktionary-pitch\.sh`/
	);
	assert.deepEqual(checkSources(withPin(gen('2000-01-04'), pin('2000-01-04', sum))), []);
	assert.match(
		checkSources(withPin(gen('2000-01-03'), pin('2000-01-04', sum))).join('\n'),
		/version "2000-01-03" is not the pinned dump date 2000-01-04/
	);
	// A pack no list knows is reported.
	assert.match(
		checkSources(withPin(okPacks(), pin('2000-01-04', sum, ['other-pitch']))).join('\n'),
		/other-pitch: .*not in GENERATED_PACKS/
	);
});

test('fetched and local-only audio packs the docs name are accepted', () => {
	assert.ok(FETCHED_PACKS.includes('kanjialive-audio'));
	assert.ok(LOCAL_ONLY_PACKS.includes('commons-audio-zh') && LOCAL_ONLY_PACKS.includes('commons-audio-ja'));
	const doc =
		DOC +
		'| Pack | Provides |\n|---|---|\n| **K** (`kanjialive-audio`) | x |\n- **C** (`commons-audio-zh`, local)\n- **D** (`commons-audio-ja`, local)\n';
	assert.deepEqual(checkSources(repo(okPacks(), doc)), []);
});

test('the fetched strokes pack the docs name is accepted', () => {
	assert.ok(FETCHED_PACKS.includes('hanzi-writer-strokes'));
	const doc = DOC + '- **Hanzi Writer stroke data** (`hanzi-writer-strokes`, fetched at build time)\n';
	assert.deepEqual(checkSources(repo(okPacks(), doc)), []);
});

test('the fetched font packs are exactly the sources of prepare-font-pack.mjs, and the docs may name them', async () => {
	const { SOURCES } = await import('./prepare-font-pack.mjs');
	// Whole-file sources (the Latin reading faces, #234; the Cyrillic faces, #713) and the one-slice IPA subset (#739)
	// are committed under plugins/data instead.
	const committed = (id) => SOURCES[id].whole || SOURCES[id].subset;
	const fetched = Object.keys(SOURCES).filter((id) => !committed(id));
	for (const id of fetched) assert.ok(FETCHED_PACKS.includes(id), `${id} is not in FETCHED_PACKS`);
	for (const id of Object.keys(SOURCES).filter(committed))
		assert.ok(!FETCHED_PACKS.includes(id), `${id} is committed`);
	const doc =
		DOC + '| Pack | Provides |\n|---|---|\n' + fetched.map((id) => `| **F** (\`${id}\`) | x |`).join('\n') + '\n';
	assert.deepEqual(checkSources(repo(okPacks(), doc)), []);
});

test('ids outside table rows and list items are not pack names', () => {
	assert.deepEqual(
		[
			...docPackIds(
				'See `some-flag` and `freq-csv`.\n| Pack | x |\n|---|---|\n| **A** (`pack-a`) | `other-thing` |\n'
			)
		],
		['pack-a']
	);
});

test('notice rules', () => {
	assert.deepEqual(noticeProblems('Plain.\n\nSecond [a](https://example.org/p?q=1) paragraph.'), []);
	assert.match(noticeProblems('x'.repeat(4001))[0], /4001 bytes/);
	assert.deepEqual(noticeProblems('語'.repeat(1333)), []); // 3,999 bytes
	assert.match(noticeProblems('語'.repeat(1334))[0], /4002 bytes/);
	assert.match(noticeProblems('[a](http://example.org)')[0], /only https/);
	assert.match(noticeProblems('[a](javascript:alert(1))').join(), /malformed link|only https/);
	assert.match(noticeProblems('[](https://example.org)')[0], /malformed link/);
	assert.match(noticeProblems('[a](https://user@example.org/)')[0], /user information/);
	assert.match(noticeProblems('[a](https:///path)')[0], /no host|invalid/);
	assert.match(noticeProblems('a\rb')[0], /control character U\+000D/);
});

// The vectors are shared with server/internal/pack/notice_vectors_test.go:
// the server validator and this mirror must agree on each.
test('noticeProblems agrees with the server on the shared vectors', () => {
	const vectors = JSON.parse(readFileSync(new URL('./testdata/notice-vectors.json', import.meta.url), 'utf8'));
	assert.ok(vectors.length > 30);
	for (const v of vectors) {
		const problems = noticeProblems(v.notice);
		assert.equal(problems.length === 0, v.ok, `${v.name}: ${problems.join('; ') || 'no problems'}`);
	}
});

test('the mirror explains percent escapes, ports, user information and bidi controls', () => {
	assert.match(noticeProblems('[a](https://a.com/%zz)')[0], /invalid URL escape "%zz"/);
	assert.match(noticeProblems('[a](https://a.com:99999/)')[0], /port 99999 is out of range/);
	assert.match(noticeProblems('[a](https://@a.com/)')[0], /user information/);
	assert.match(noticeProblems('a\u202eb')[0], /bidirectional control character U\+202E/);
});

test('a manifest notice with a replacement character (broken encoding) is reported', () => {
	const p = okPacks();
	p['plugins/data/pack-b'].notice = 'Broken \ufffd text.';
	assert.match(checkSources(repo(p)).join(), /U\+FFFD/);
});

test('a field table naming `notice` in its first cell is not a pack table', () => {
	const doc = DOC + '\n| Field | Meaning |\n|---|---|\n| `notice` | caveats |\n| `ghost-field` | x |\n';
	assert.deepEqual(checkSources(repo(okPacks(), doc)), []);
	assert.deepEqual([...docPackIds(doc)].sort(), ['pack-a', 'pack-b']);
});

test('a bad notice in a manifest is reported with its file', () => {
	const p = okPacks();
	p['plugins/data/pack-b'].notice = '[x](http://example.org)';
	const out = checkSources(repo(p));
	assert.equal(out.length, 1);
	assert.match(out[0], /^plugins\/data\/pack-b\/manifest\.json: notice link/);
});

test('the CLI exits 1 with messages on failure and 0 on success', () => {
	const bad = spawnSync(process.execPath, [script, repo({ 'plugins/data/x': { id: 'x' } })], { encoding: 'utf8' });
	assert.equal(bad.status, 1);
	assert.match(bad.stderr, /"license" is missing or empty/);
	const good = spawnSync(process.execPath, [script, repo(okPacks())], { encoding: 'utf8' });
	assert.equal(good.status, 0, good.stderr);
});

test('missing docs/sources.md is one clear error', () => {
	assert.deepEqual(checkSources(repo(okPacks(), null)), ['docs/sources.md: file is missing']);
});

test('the local-only zh components pack the docs name is accepted', () => {
	assert.ok(LOCAL_ONLY_PACKS.includes('zh-components'));
	const doc = DOC + '- **Chinese components** (`zh-components`, local)\n';
	assert.deepEqual(checkSources(repo(okPacks(), doc)), []);
});

test('built-in theme packs are bundled packs that need a LICENSE and a docs entry', () => {
	const p = okPacks();
	p['server/internal/themes/builtin/night'] = { id: 'night', ...GOOD };
	p['server/internal/themes/builtin/day'] = { id: 'day', ...GOOD };
	const root = repo(p, DOC + '- **Night** (`night`, built in)\n');
	writeFileSync(join(root, 'server/internal/themes/builtin/night/LICENSE'), 'MIT License\n');
	writeFileSync(join(root, 'server/internal/themes/builtin/day/LICENSE'), '  \n');
	const out = checkSources(root).join('\n');
	assert.match(out, /server\/internal\/themes\/builtin\/day: LICENSE is missing or empty/);
	assert.match(out, /bundled pack "day"/);
	assert.doesNotMatch(out, /"night"/);
	assert.doesNotMatch(out, /builtin\/night/);
});

test('rule g: a project-written pack must be CC BY-SA 4.0 with the qinqin credit and its legal code', () => {
	const bad = okPacks();
	bad['plugins/data/ja-grammar'] = {
		id: 'ja-grammar',
		license: 'CC0-1.0',
		attribution: 'written for qinqin; CC0 1.0'
	};
	const out = checkSources(repo(bad, DOC + '- **J** (`ja-grammar`)\n')).join('\n');
	assert.match(out, /plugins\/data\/ja-grammar\/manifest.json: project-written pack must state license "CC-BY-SA-4.0"/);
	assert.match(
		out,
		/plugins\/data\/ja-grammar\/manifest.json: attribution must carry the credit "qinqin contributors, CC BY-SA 4.0"/
	);
	assert.match(out, /plugins\/data\/ja-grammar: LICENSE must be the CC BY-SA 4.0 legal code/);

	const good = okPacks();
	good['plugins/data/ja-grammar'] = {
		id: 'ja-grammar',
		license: 'CC-BY-SA-4.0 (the lessons); the syllabus is referenced',
		attribution: 'x; qinqin contributors, CC BY-SA 4.0 (https://github.com/Elaktrato/qinqin)'
	};
	const root = repo(good, DOC + '- **J** (`ja-grammar`)\n');
	writeFileSync(join(root, 'plugins/data/ja-grammar/LICENSE'), 'Attribution-ShareAlike 4.0 International\n');
	assert.deepEqual(checkSources(root), []);
});

test('rule g: the licence is exactly CC-BY-SA-4.0, optionally with a parenthesised qualifier', () => {
	const make = (license) => {
		const p = okPacks();
		p['plugins/data/ja-grammar'] = { id: 'ja-grammar', license, attribution: 'qinqin contributors, CC BY-SA 4.0' };
		const root = repo(p, DOC + '- **J** (`ja-grammar`)\n');
		writeFileSync(join(root, 'plugins/data/ja-grammar/LICENSE'), 'Attribution-ShareAlike 4.0 International\n');
		return checkSources(root).join('\n');
	};
	assert.equal(make('CC-BY-SA-4.0'), '');
	assert.equal(make('CC-BY-SA-4.0 (the lessons)'), '');
	for (const bad of ['CC-BY-SA-4.0-or-later', 'CC-BY-SA-4.0X', 'CC-BY-SA-4.01', 'CC-BY-SA-4.0; plus other terms', 'cc-by-sa-4.0'])
		assert.match(make(bad), /must state license "CC-BY-SA-4\.0"/, bad);
});

/** withFont adds a font file (and optionally a licence text) to a temp repository. */
function withFont(root, rel, licence) {
	mkdirSync(dirname(join(root, rel)), { recursive: true });
	writeFileSync(join(root, rel), 'wOF2');
	if (licence) {
		mkdirSync(join(root, 'apps/web/static'), { recursive: true });
		writeFileSync(join(root, 'apps/web/static', licence), 'SIL OPEN FONT LICENSE Version 1.1');
	}
	return root;
}

const FONT_DOC =
	DOC +
	'\n## Interface font\n\nFigtree (`Figtree-Variable.woff2`), licence text `apps/web/static/FONT-OFL.TXT`.\n\n## Other\n';

test('a bundled font named in the docs with an existing licence text passes', () => {
	const root = withFont(
		repo(okPacks(), FONT_DOC),
		'apps/web/src/lib/assets/fonts/Figtree-Variable.woff2',
		'FONT-OFL.TXT'
	);
	assert.deepEqual(checkSources(root), []);
});

test('a bundled font the docs do not name is reported', () => {
	const root = withFont(repo(okPacks()), 'apps/web/static/fonts/Other.ttf', 'FONT-OFL.TXT');
	assert.deepEqual(checkSources(root), [
		'apps/web/static/fonts/Other.ttf: bundled font is not named in docs/sources.md; name the file, in backticks, in a section that also names its licence text (`apps/web/static/<NAME>.TXT`)'
	]);
});

test('a bundled font whose docs section names no existing licence text is reported', () => {
	const missing = withFont(repo(okPacks(), FONT_DOC), 'apps/web/src/lib/assets/fonts/Figtree-Variable.woff2');
	assert.deepEqual(checkSources(missing), [
		'apps/web/src/lib/assets/fonts/Figtree-Variable.woff2: the docs/sources.md section naming it names no licence text that exists under apps/web/static'
	]);
	// A licence text in another section does not count.
	const doc =
		DOC +
		'\n## Interface font\n\nFigtree (`Figtree-Variable.woff2`).\n\n## Other\n\n`apps/web/static/FONT-OFL.TXT`\n';
	const elsewhere = withFont(
		repo(okPacks(), doc),
		'apps/web/src/lib/assets/fonts/Figtree-Variable.woff2',
		'FONT-OFL.TXT'
	);
	assert.equal(checkSources(elsewhere).length, 1);
});

test('node_modules and build output are not scanned for fonts', () => {
	const root = withFont(repo(okPacks()), 'apps/web/node_modules/x/a.woff2');
	withFont(root, 'apps/web/build/_app/immutable/assets/abc.woff2');
	assert.deepEqual(checkSources(root), []);
});

/** withIcons adds a vendored icon module (and optionally a licence text) to a temp repository. */
function withIcons(root, name, licence) {
	const dir = join(root, 'apps/web/src/lib/ui/icons');
	mkdirSync(dir, { recursive: true });
	writeFileSync(join(dir, name), 'export const ICONS = {};');
	writeFileSync(join(dir, name.replace(/\.ts$/, '.test.ts')), '// a test, never named');
	if (licence) {
		mkdirSync(join(root, 'apps/web/static'), { recursive: true });
		writeFileSync(join(root, 'apps/web/static', licence), 'ISC License');
	}
	return root;
}

const ICON_DOC =
	DOC + '\n## Icons\n\nLucide (`lucide.ts`), licence text `apps/web/static/LUCIDE-LICENSE.TXT`.\n\n## Other\n';

test('rule f: a vendored icon set named in the docs with an existing licence text passes', () => {
	const root = withIcons(repo(okPacks(), ICON_DOC), 'lucide.ts', 'LUCIDE-LICENSE.TXT');
	assert.deepEqual(checkSources(root), []);
});

test('rule f: a vendored icon set the docs do not name, or name without a licence text, is reported', () => {
	const unnamed = withIcons(repo(okPacks()), 'lucide.ts', 'LUCIDE-LICENSE.TXT');
	assert.deepEqual(checkSources(unnamed), [
		'apps/web/src/lib/ui/icons/lucide.ts: vendored icon set is not named in docs/sources.md; name the file, in backticks, in a section that also names its licence text (`apps/web/static/<NAME>.TXT`)'
	]);
	const unlicensed = withIcons(repo(okPacks(), ICON_DOC), 'lucide.ts');
	assert.deepEqual(checkSources(unlicensed), [
		'apps/web/src/lib/ui/icons/lucide.ts: the docs/sources.md section naming it names no licence text that exists under apps/web/static'
	]);
});

test('rule h: the images packs need their mapping and a docs section with pack id, version and licence', () => {
	const withPins = (doc, maps = ['openmoji', 'mulberry']) => {
		const root = repo(okPacks(), doc);
		mkdirSync(join(root, 'scripts/images'), { recursive: true });
		writeFileSync(
			join(root, 'scripts/images/pins.json'),
			JSON.stringify({ openmoji: { version: '17.0.0' }, mulberry: { version: '3.6.1' } })
		);
		for (const m of maps) {
			mkdirSync(join(root, 'scripts/images', m), { recursive: true });
			writeFileSync(join(root, 'scripts/images', m, 'map.tsv'), 'x\n');
		}
		return root;
	};
	const good =
		DOC + '\n`images-openmoji` OpenMoji 17.0.0 CC BY-SA 4.0; `images-mulberry` Mulberry 3.6.1 CC BY-SA 4.0\n';
	assert.deepEqual(checkSources(withPins(good)), []);
	assert.match(
		checkSources(withPins(good, ['openmoji'])).join('\n'),
		/scripts\/images\/mulberry\/map\.tsv: the mapping of images-mulberry is missing/
	);
	assert.match(checkSources(withPins(DOC)).join('\n'), /images pack "images-openmoji" is not mentioned/);
	assert.match(
		checkSources(withPins(good.replace('17.0.0', '16'))).join('\n'),
		/pinned openmoji version 17\.0\.0 is not mentioned/
	);
	assert.match(
		checkSources(withPins(DOC + '`images-openmoji` 17.0.0 `images-mulberry` 3.6.1')).join('\n'),
		/licence CC BY-SA 4\.0 of images-openmoji is not stated/
	);
	assert.deepEqual(checkSources(repo(okPacks())), [], 'without the pins the rule does not apply');
});

test('the fetched KanjiVG strokes pack the docs name is accepted', () => {
	assert.ok(FETCHED_PACKS.includes('kanjivg-strokes'));
	const doc = DOC + '- **KanjiVG strokes** (`kanjivg-strokes`, fetched at build time)\n';
	assert.deepEqual(checkSources(repo(okPacks(), doc)), []);
});

test('rule i: the embedded project data (script charts, Starter lists) is CC BY-SA 4.0 with the credit and a notice', () => {
	const NOTICE = 'Attribution-ShareAlike 4.0 International, plugins/data/ja-lemma/LICENSE\n';
	const withData = ({
		scriptLicence = 'CC-BY-SA-4.0',
		starterLicence = 'CC-BY-SA-4.0',
		credit = 'qinqin contributors, CC BY-SA 4.0',
		notices = true
	} = {}) => {
		const root = repo(okPacks());
		const scripts = join(root, 'apps/web/src/lib/features/scripts/data');
		const sets = join(root, 'server/internal/starter/sets');
		mkdirSync(scripts, { recursive: true });
		mkdirSync(sets, { recursive: true });
		writeFileSync(join(scripts, 'kana.json'), JSON.stringify({ id: 'kana', license: scriptLicence }));
		writeFileSync(
			join(sets, 'starter-ja.json'),
			JSON.stringify({ id: 'starter-ja', license: starterLicence, attribution: `Words (${credit})` })
		);
		if (notices) {
			writeFileSync(join(scripts, 'NOTICE'), NOTICE);
			writeFileSync(join(sets, 'NOTICE'), NOTICE);
		}
		return root;
	};
	assert.deepEqual(checkSources(withData()), []);
	const bad = checkSources(
		withData({ scriptLicence: 'CC0-1.0', starterLicence: 'CC0-1.0', credit: 'anyone', notices: false })
	).join('\n');
	assert.match(bad, /scripts\/data\/kana\.json: license must be "CC-BY-SA-4\.0", got "CC0-1\.0"/);
	assert.match(bad, /starter\/sets\/starter-ja\.json: license must be "CC-BY-SA-4\.0", got "CC0-1\.0"/);
	assert.match(
		bad,
		/starter\/sets\/starter-ja\.json: attribution must carry the credit "qinqin contributors, CC BY-SA 4\.0"/
	);
	assert.match(bad, /scripts\/data\/NOTICE: missing or not the CC BY-SA 4\.0 notice/);
	assert.match(bad, /starter\/sets\/NOTICE: missing or not the CC BY-SA 4\.0 notice/);
	assert.deepEqual(checkSources(repo(okPacks())), [], 'without the directories the rule does not apply');
});

// Rule j (#234): a committed font pack carries the SIL OFL 1.1 as LICENSE, and its copyright notice (the OFL.txt
// head) is quoted in docs/sources.md and in the pack's attribution.
const OFL_HEAD = 'Copyright 2020 Some Foundry, Inc.,\nwith Reserved Font Name Some Face.';
const OFL_TEXT = `${OFL_HEAD}\nThis Font Software is licensed under the SIL Open Font License, Version 1.1.\n\nSIL OPEN FONT LICENSE Version 1.1 - 26 February 2007\n`;
const FACE_COPYRIGHT = 'Copyright 2020 Some Foundry, Inc., with Reserved Font Name Some Face.';

function fontPackRepo({
	license = OFL_TEXT,
	attribution = `Some Face by Some Foundry. ${FACE_COPYRIGHT}`,
	doc = DOC + `\n- **Some Face** (\`some-face\`): ${FACE_COPYRIGHT}\n`
} = {}) {
	const root = repo(
		{ ...okPacks(), 'plugins/data/some-face': { id: 'some-face', type: 'font', license: 'OFL-1.1', attribution } },
		doc
	);
	if (license !== null) writeFileSync(join(root, 'plugins/data/some-face/LICENSE'), license);
	return root;
}

test('rule j: a committed font pack with the OFL and its copyright notice in the docs and attribution passes', () => {
	assert.deepEqual(checkSources(fontPackRepo()), []);
});

test('rule j: a committed font pack without the OFL, or whose copyright notice is missing, is reported', () => {
	assert.match(
		checkSources(fontPackRepo({ license: null })).join('\n'),
		/some-face: LICENSE must be the SIL Open Font License 1\.1/
	);
	assert.match(
		checkSources(fontPackRepo({ license: 'MIT License\n' })).join('\n'),
		/some-face: LICENSE must be the SIL Open Font License 1\.1/
	);
	assert.match(
		checkSources(fontPackRepo({ doc: DOC + '\n- **Some Face** (`some-face`): no copyright here\n' })).join('\n'),
		/some-face: docs\/sources\.md does not quote its copyright notice "Copyright 2020 Some Foundry/
	);
	assert.match(
		checkSources(fontPackRepo({ attribution: 'Some Face by Some Foundry' })).join('\n'),
		/some-face\/manifest\.json: the attribution does not carry its copyright notice/
	);
	assert.match(
		checkSources(fontPackRepo({ license: 'SIL OPEN FONT LICENSE Version 1.1\n' })).join('\n'),
		/some-face: LICENSE has no copyright notice/
	);
});

// Rule k (the natural voice): the speech packs the server fetches from server/internal/fetchpack/recipes.json are
// fetched packs the docs may name, and docs/sources.md's "Speech packs" section names each recipe's id, its licence and
// every pinned commit and release tag of its downloads.
const SHA_JA = '1'.repeat(40);
const SHA_ZH = '2'.repeat(40);
const RECIPES = {
	version: 1,
	recipes: [
		{
			id: 'kokoro-ja',
			license: 'Apache-2.0 AND BSD-3-Clause',
			files: [
				{
					url: `https://huggingface.co/onnx-community/Kokoro-82M-v1.0-ONNX/resolve/${SHA_JA}/onnx/model_quantized.onnx`
				}
			],
			archives: [
				{
					url: 'https://github.com/jpreprocess/jpreprocess/releases/download/v0.17.0/naist-jdic-jpreprocess.tar.gz'
				}
			]
		},
		{
			id: 'kokoro-zh',
			license: 'Apache-2.0',
			files: [
				{
					url: `https://huggingface.co/onnx-community/Kokoro-82M-v1.1-zh-ONNX/resolve/${SHA_ZH}/tokenizer.json`
				}
			]
		}
	]
};
const SPEECH_DOC =
	DOC +
	'\n## Speech packs (natural voice)\n\n' +
	`- **Kokoro Japanese voice** (\`kokoro-ja\`): commit \`${SHA_JA}\`, jpreprocess \`v0.17.0\`; Apache-2.0 AND BSD-3-Clause\n` +
	`- **Kokoro Chinese voice** (\`kokoro-zh\`): commit \`${SHA_ZH}\`; Apache-2.0\n\n## Next\n`;

function speechRepo(doc = SPEECH_DOC, recipes = RECIPES) {
	const root = repo(okPacks(), doc);
	if (recipes !== null) {
		mkdirSync(join(root, 'server/internal/fetchpack'), { recursive: true });
		writeFileSync(join(root, 'server/internal/fetchpack/recipes.json'), JSON.stringify(recipes));
	}
	return root;
}

test('rule k: the speech packs are fetched packs, and a section naming each recipe, its licence and pins passes', () => {
	assert.ok(FETCHED_PACKS.includes('kokoro-ja') && FETCHED_PACKS.includes('kokoro-zh'));
	assert.deepEqual(checkSources(speechRepo()), []);
	assert.deepEqual(checkSources(speechRepo(DOC, null)), [], 'without recipes.json the rule does not apply');
});

test('rule k: every recipe of the real recipes.json is a fetched pack', () => {
	const real = JSON.parse(readFileSync(join(dirname(script), '../server/internal/fetchpack/recipes.json'), 'utf8'));
	assert.ok(real.recipes.length > 0);
	for (const r of real.recipes) assert.ok(FETCHED_PACKS.includes(r.id), `${r.id} is not in FETCHED_PACKS`);
});

test('rule k: a missing section, recipe, licence, commit or tag is reported', () => {
	assert.match(checkSources(speechRepo(DOC)).join('\n'), /docs\/sources\.md: no "## Speech packs" section/);
	const out = (doc) => checkSources(speechRepo(doc)).join('\n');
	assert.match(
		out(SPEECH_DOC.replace('`kokoro-zh`', 'kokoro-zh')),
		/"Speech packs" section does not name the speech pack "kokoro-zh"/
	);
	assert.match(
		out(SPEECH_DOC.replace(SHA_ZH, 'x')),
		new RegExp(`kokoro-zh: the pinned commit ${SHA_ZH} is not named`)
	);
	assert.match(
		out(SPEECH_DOC.replace('`v0.17.0`', 'v0')),
		/kokoro-ja: the pinned release tag v0\.17\.0 is not named/
	);
	assert.match(
		out(SPEECH_DOC.replace('Apache-2.0 AND BSD-3-Clause', 'Apache')),
		/kokoro-ja: the licence "Apache-2\.0 AND BSD-3-Clause" is not stated/
	);
	// Pins named only outside the section do not count.
	const outside = SPEECH_DOC.replace(`commit \`${SHA_ZH}\``, 'commit') + `\n${SHA_ZH}\n`;
	assert.match(out(outside), /kokoro-zh: the pinned commit/);
	assert.match(checkSources(speechRepo(SPEECH_DOC, { recipes: 'x' })).join('\n'), /recipes\.json: no recipes list/);
});

// ---- Rule l: the Russian packs (#705, #708) ----

/** A Russian pack's manifest as its kind wants it (rule l). */
const ruManifest = (id, extra = {}) => ({
	id,
	language: 'ru',
	license: 'CC BY-SA 4.0',
	attribution: 'OpenRussian',
	...extra
});

// The explanation languages a grammar twin (a project pack) may use: the interface languages (zh = Simplified).
const TWIN_GLOSSES = ['de', 'en', 'es', 'fr', 'hr', 'it', 'ja', 'ko', 'lt', 'ms', 'pt', 'ru', 'zh'];

const ruDoc = (ids) =>
	DOC + '| Pack | Provides |\n|---|---|\n' + ids.map((id) => `| **R** (\`${id}\`) | x |`).join('\n') + '\n';

test('rule l: every planned Russian pack may be named while absent', () => {
	assert.deepEqual(checkSources(repo(okPacks(), ruDoc(Object.keys(RUSSIAN_PACKS)))), []);
});

test('rule l: the planned Russian packs declare a kind, one meaning language and a licence', () => {
	const kinds = ['language', 'meanings', 'sentences', 'project', 'local'];
	for (const [id, p] of Object.entries(RUSSIAN_PACKS)) {
		assert.ok(kinds.includes(p.kind), `${id}: kind ${p.kind}`);
		// A project pack can explain its lessons in another interface language (the grammar twins).
		assert.ok(['en', 'de'].includes(p.gloss) || (p.kind === 'project' && TWIN_GLOSSES.includes(p.gloss)), `${id}: gloss ${p.gloss}`);
		assert.ok(typeof p.licence === 'string' && p.licence !== '', `${id}: licence`);
		if (p.kind === 'language') assert.equal(p.gloss, 'en', `${id}: a language-only pack has no meaning language`);
	}
	// One pair per meaning pack: each pair has its own pack, never one pack for both.
	assert.equal(RUSSIAN_PACKS['openrussian-en'].gloss, 'en');
	assert.equal(RUSSIAN_PACKS['openrussian-de'].gloss, 'de');
	assert.equal(RUSSIAN_PACKS['ru-words'].kind, 'language');
	assert.ok(!LOCAL_ONLY_PACKS.includes('commons-audio-ru') || RUSSIAN_PACKS['commons-audio-ru'].kind === 'local');
});

test('rule l: the real docs/sources.md names every planned Russian pack in its Russian section, with its licence', () => {
	const doc = readFileSync(join(dirname(script), '../docs/sources.md'), 'utf8');
	const start = doc.search(/^## Russian/m);
	assert.ok(start >= 0, 'docs/sources.md has a "## Russian" section');
	const rest = doc.slice(start + 3);
	const next = rest.search(/^## /m);
	const section = next < 0 ? rest : rest.slice(0, next);
	for (const [id, p] of Object.entries(RUSSIAN_PACKS)) {
		const row = section.split('\n').find((l) => l.startsWith('|') && l.includes('`' + id + '`'));
		assert.ok(row, `the Russian section has a table row for ${id}`);
		assert.ok(row.includes(p.licence), `the row of ${id} states its licence ${p.licence}`);
	}
});

test('rule l: a Russian pack present under plugins/data passes when its manifest follows its kind', () => {
	const p = okPacks();
	p['plugins/data/ru-words'] = ruManifest('ru-words');
	p['plugins/data/openrussian-en'] = ruManifest('openrussian-en');
	p['plugins/data/openrussian-de'] = ruManifest('openrussian-de', { glossLanguage: 'de' });
	p['plugins/data/ru-grammar'] = ruManifest('ru-grammar', { license: 'CC-BY-SA-4.0' });
	const out = checkSources(repo(p, ruDoc(['ru-words', 'openrussian-en', 'openrussian-de', 'ru-grammar'])));
	// Rule g still applies to the project pack (its LICENSE file is missing here); rule l finds nothing.
	assert.deepEqual(
		out.filter((m) => !m.includes('LICENSE must be') && !m.includes('attribution must carry')),
		[]
	);
});

test('rule l: an undeclared Russian pack, a wrong language, a second meaning language or a lost licence is reported', () => {
	const p = okPacks();
	p['plugins/data/ru-other'] = ruManifest('ru-other');
	p['plugins/data/ru-words'] = ruManifest('ru-words', { glossLanguage: 'en' });
	p['plugins/data/ru-frequency'] = ruManifest('ru-frequency', { language: 'uk' });
	p['plugins/data/openrussian-de'] = ruManifest('openrussian-de');
	p['plugins/data/openrussian-en'] = ruManifest('openrussian-en', { glossLanguage: 'de' });
	p['plugins/data/ru-forms'] = ruManifest('ru-forms', { license: 'CC BY 4.0' });
	const out = checkSources(
		repo(p, ruDoc(['ru-other', 'ru-words', 'ru-frequency', 'openrussian-de', 'openrussian-en', 'ru-forms']))
	).join('\n');
	assert.match(out, /ru-other: a Russian pack .* not in RUSSIAN_PACKS/);
	assert.match(out, /ru-words: a language-only Russian pack has no meanings, so no "glossLanguage"/);
	assert.match(out, /ru-frequency: a Russian pack must state "language": "ru"/);
	assert.match(out, /openrussian-de: .*"glossLanguage" must be "de"/);
	assert.match(out, /openrussian-en: .*"glossLanguage" must be absent \(English\)/);
	assert.match(out, /ru-forms: the licence must keep CC BY-SA 4\.0/);
});

test('rule l: remote-packs.tsv pins Russian packs with language ru and gloss - or de', () => {
	const p = okPacks();
	const pins = {
		'openrussian-de': ruManifest('openrussian-de', { glossLanguage: 'de' }),
		'ru-words': ruManifest('ru-words'),
		'openrussian-en': ruManifest('openrussian-en'),
		'ru-oops': ruManifest('ru-oops')
	};
	for (const [id, m] of Object.entries(pins)) p[`plugins/data/${id}`] = m;
	const root = repo(p, ruDoc(Object.keys(pins)));
	const row = (id, lang, gloss) => [id, '1', '1', 'x', 'y', lang, gloss].join('\t');
	writeFileSync(
		join(root, 'plugins/data/remote-packs.tsv'),
		'# id\tversion\n' +
			[
				row('openrussian-de', 'ru', '-'),
				row('ru-words', 'ru', 'de'),
				row('openrussian-en', 'ru', '-'),
				row('ru-oops', 'ru', '-')
			].join('\n') +
			'\n'
	);
	const out = checkSources(root).join('\n');
	assert.match(out, /remote-packs\.tsv: openrussian-de: gloss must be "de", got "-"/);
	assert.match(out, /remote-packs\.tsv: ru-words: gloss must be "-", got "de"/);
	assert.doesNotMatch(out, /remote-packs\.tsv: openrussian-en/);
	assert.match(out, /remote-packs\.tsv: ru-oops: a Russian pack .* not in RUSSIAN_PACKS/);
});

test('rule l: a local-only Russian pack is never pinned as a remote pack', () => {
	const p = okPacks();
	p['plugins/data/commons-audio-ru'] = ruManifest('commons-audio-ru', { license: 'per file' });
	const root = repo(p, ruDoc(['commons-audio-ru']));
	writeFileSync(
		join(root, 'plugins/data/remote-packs.tsv'),
		'# id\n' + ['commons-audio-ru', '1', '1', 'x', 'y', 'ru', '-'].join('\t') + '\n'
	);
	assert.match(checkSources(root).join('\n'), /commons-audio-ru: a local-only pack is never pinned/);
});

// ---- Rule m: the Portuguese packs (#732, #736, #737) ----

const ptManifest = (id, extra = {}) => ({
	id,
	language: 'pt',
	license: 'CC BY-SA 4.0',
	attribution: 'Wiktionary contributors',
	...extra
});

test('rule m: the planned Portuguese packs declare a kind, one meaning language and a licence', () => {
	for (const [id, p] of Object.entries(PORTUGUESE_PACKS)) {
		assert.ok(['language', 'meanings', 'sentences', 'project', 'local'].includes(p.kind), `${id}: kind ${p.kind}`);
		// A project pack can explain its lessons in another interface language (the grammar twins).
		assert.ok(['en', 'de'].includes(p.gloss) || (p.kind === 'project' && ['hr', 'es', 'fr', 'it', 'pt', 'ru', 'zh', 'ja', 'ko'].includes(p.gloss)), `${id}: gloss ${p.gloss}`);
		if (p.kind === 'language') assert.equal(p.gloss, 'en', `${id}: a language-only pack has no meaning language`);
	}
	assert.equal(PORTUGUESE_PACKS['enwiktionary-pt-en'].gloss, 'en');
	assert.equal(PORTUGUESE_PACKS['dewiktionary-pt-de'].gloss, 'de');
	assert.equal(PORTUGUESE_PACKS['pt-words'].kind, 'language');
	assert.deepEqual(checkSources(repo(okPacks(), ruDoc(Object.keys(PORTUGUESE_PACKS)))), []);
});

test('rule m: the real docs/sources.md names every planned Portuguese pack in its Portuguese section, with its licence', () => {
	const doc = readFileSync(join(dirname(script), '../docs/sources.md'), 'utf8');
	const start = doc.search(/^## Portuguese \(European\)/m);
	assert.ok(start >= 0, 'docs/sources.md has a "## Portuguese (European)" section');
	const rest = doc.slice(start + 3);
	const next = rest.search(/^## /m);
	const section = next < 0 ? rest : rest.slice(0, next);
	for (const [id, p] of Object.entries(PORTUGUESE_PACKS)) {
		const row = section.split('\n').find((l) => l.startsWith('|') && l.includes('`' + id + '`'));
		assert.ok(row, `the Portuguese section has a table row for ${id}`);
		assert.ok(row.includes(p.licence), `the row of ${id} states its licence ${p.licence}`);
	}
});

test('rule m: Portuguese packs follow their kind under plugins/data and in remote-packs.tsv', () => {
	const p = okPacks();
	p['plugins/data/pt-words'] = ptManifest('pt-words');
	p['plugins/data/enwiktionary-pt-en'] = ptManifest('enwiktionary-pt-en', { glossLanguage: 'de' });
	p['plugins/data/dewiktionary-pt-de'] = ptManifest('dewiktionary-pt-de', { glossLanguage: 'de' });
	p['plugins/data/pt-other'] = ptManifest('pt-other');
	const root = repo(p, ruDoc(['pt-words', 'enwiktionary-pt-en', 'dewiktionary-pt-de', 'pt-other']));
	const row = (id, lang, gloss) => [id, '1', '1', 'x', 'y', lang, gloss].join('\t');
	writeFileSync(
		join(root, 'plugins/data/remote-packs.tsv'),
		'# id\n' + [row('pt-words', 'pt', '-'), row('dewiktionary-pt-de', 'pt', '-')].join('\n') + '\n'
	);
	const out = checkSources(root).join('\n');
	assert.match(out, /enwiktionary-pt-en: one language pair per pack: "glossLanguage" must be absent \(English\)/);
	assert.match(out, /pt-other: a Portuguese pack .* not in PORTUGUESE_PACKS/);
	assert.match(out, /remote-packs\.tsv: dewiktionary-pt-de: gloss must be "de", got "-"/);
	assert.doesNotMatch(out, /pt-words/);
	assert.doesNotMatch(out, /manifest\.json: dewiktionary-pt-de/);
});

test('rule m: a Portuguese pack follows its kind; an undeclared one, a meaning language or a lost licence is reported', () => {
	const ok = okPacks();
	ok['plugins/data/pt-frequency'] = ptManifest('pt-frequency');
	assert.deepEqual(checkSources(repo(ok, ruDoc(['pt-frequency']))), []);
	const p = okPacks();
	p['plugins/data/pt-other'] = ptManifest('pt-other');
	p['plugins/data/pt-frequency'] = ptManifest('pt-frequency', { glossLanguage: 'en', license: 'CC BY 4.0' });
	const out = checkSources(repo(p, ruDoc(['pt-other', 'pt-frequency']))).join('\n');
	assert.match(out, /pt-other: a Portuguese pack .* not in PORTUGUESE_PACKS/);
	assert.match(out, /pt-frequency: a language-only Portuguese pack has no meanings, so no "glossLanguage"/);
	assert.match(out, /pt-frequency: the licence must keep CC BY-SA 4\.0/);
});

test('rule m: remote-packs.tsv pins Portuguese packs with language pt and gloss -', () => {
	const p = okPacks();
	p['plugins/data/pt-frequency'] = ptManifest('pt-frequency');
	p['plugins/data/pt-oops'] = ptManifest('pt-oops');
	const root = repo(p, ruDoc(['pt-frequency', 'pt-oops']));
	const row = (id, lang, gloss) => [id, '1', '1', 'x', 'y', lang, gloss].join('\t');
	writeFileSync(
		join(root, 'plugins/data/remote-packs.tsv'),
		'# id\tversion\n' + [row('pt-frequency', 'pt', 'de'), row('pt-oops', 'pt', '-')].join('\n') + '\n'
	);
	const out = checkSources(root).join('\n');
	assert.match(out, /remote-packs\.tsv: pt-frequency: gloss must be "-", got "de"/);
	assert.match(out, /remote-packs\.tsv: pt-oops: a Portuguese pack .* not in PORTUGUESE_PACKS/);
});

test('rule n: the planned Malay packs declare a kind, English meanings and a licence', () => {
	for (const [id, p] of Object.entries(MALAY_PACKS)) {
		assert.ok(['language', 'meanings', 'sentences', 'project'].includes(p.kind), `${id}: kind ${p.kind}`);
		// A project pack can explain its lessons in another interface language (the grammar twins).
		if (p.kind === 'project') assert.ok(TWIN_GLOSSES.includes(p.gloss), `${id}: gloss ${p.gloss}`);
		else assert.equal(p.gloss, 'en', `${id}: gloss ${p.gloss}`);
	}
	assert.deepEqual(checkSources(repo(okPacks(), ruDoc(Object.keys(MALAY_PACKS)))), []);
});

const koManifest = (id, extra = {}) => ({
	id,
	language: 'ko',
	license: 'CC BY-SA 2.0 KR',
	attribution: 'National Institute of Korean Language',
	...extra
});

test('rule o: the planned Korean packs declare a kind, one meaning language and a licence', () => {
	for (const [id, p] of Object.entries(KOREAN_PACKS)) {
		assert.ok(['language', 'meanings', 'sentences', 'project', 'local'].includes(p.kind), `${id}: kind ${p.kind}`);
		assert.ok(['en', 'de', 'es', 'hr', 'ja', 'ru', 'zh'].includes(p.gloss), `${id}: gloss ${p.gloss}`);
		if (p.kind === 'language') assert.equal(p.gloss, 'en', `${id}: a language-only pack has no meaning language`);
	}
	assert.equal(KOREAN_PACKS['krdict-en'].licence, 'CC BY-SA 2.0 KR');
	assert.equal(KOREAN_PACKS['krdict-es'].gloss, 'es');
	assert.equal(KOREAN_PACKS['ko-de-ai'].gloss, 'de');
	assert.deepEqual(checkSources(repo(okPacks(), ruDoc(Object.keys(KOREAN_PACKS)))), []);
});

test('rule o: the real docs/sources.md names every planned Korean pack in its Korean section, with its licence', () => {
	const doc = readFileSync(join(dirname(script), '../docs/sources.md'), 'utf8');
	const start = doc.search(/^## Korean/m);
	assert.ok(start >= 0, 'docs/sources.md has a "## Korean" section');
	const rest = doc.slice(start + 3);
	const next = rest.search(/^## /m);
	const section = next < 0 ? rest : rest.slice(0, next);
	for (const [id, p] of Object.entries(KOREAN_PACKS)) {
		const row = section.split('\n').find((l) => l.startsWith('|') && l.includes('`' + id + '`'));
		assert.ok(row, `the Korean section has a table row for ${id}`);
		assert.ok(row.includes(p.licence), `the row of ${id} states its licence ${p.licence}`);
	}
});

test('rule o: Korean packs follow their kind under plugins/data and in remote-packs.tsv', () => {
	const p = okPacks();
	p['plugins/data/ko-words'] = koManifest('ko-words');
	p['plugins/data/krdict-es'] = koManifest('krdict-es', { glossLanguage: 'de' });
	p['plugins/data/ko-levels'] = koManifest('ko-levels', { license: 'CC BY-SA 4.0' });
	p['plugins/data/ko-other'] = koManifest('ko-other');
	p['plugins/data/krdict-en'] = koManifest('krdict-en');
	const root = repo(p, ruDoc(['ko-words', 'krdict-es', 'ko-levels', 'ko-other', 'krdict-en']));
	const row = (id, lang, gloss) => [id, '1', '1', 'x', 'y', lang, gloss].join('\t');
	writeFileSync(
		join(root, 'plugins/data/remote-packs.tsv'),
		'# id\n' + [row('ko-words', 'ko', '-'), row('krdict-en', 'ko', 'es')].join('\n') + '\n'
	);
	const out = checkSources(root).join('\n');
	assert.match(out, /krdict-es: one language pair per pack: "glossLanguage" must be "es"/);
	assert.match(out, /ko-levels: the licence must keep CC BY-SA 2\.0 KR/);
	assert.match(out, /ko-other: a Korean pack .* not in KOREAN_PACKS/);
	assert.match(out, /remote-packs\.tsv: krdict-en: gloss must be "-", got "es"/);
	assert.doesNotMatch(out, /ko-words/);
});

// ---- Rule p: the Spanish packs (#207) ----

const esManifest = (id, extra = {}) => ({
	id,
	language: 'es',
	license: 'CC BY-SA 4.0',
	attribution: 'Wiktionary contributors',
	...extra
});

test('rule p: the planned Spanish packs declare a kind, one meaning language and a licence', () => {
	for (const [id, p] of Object.entries(SPANISH_PACKS)) {
		assert.ok(['language', 'meanings', 'sentences', 'project', 'local'].includes(p.kind), `${id}: kind ${p.kind}`);
		// A project pack can explain its lessons in another interface language (the grammar twins).
		assert.ok(['en', 'de'].includes(p.gloss) || (p.kind === 'project' && ['hr', 'es', 'fr', 'it', 'pt', 'ru', 'zh', 'ja', 'ko'].includes(p.gloss)), `${id}: gloss ${p.gloss}`);
	}
	assert.equal(SPANISH_PACKS['dewiktionary-es-de'].gloss, 'de');
	assert.equal(SPANISH_PACKS['es-words'].kind, 'language');
	assert.deepEqual(checkSources(repo(okPacks(), ruDoc(Object.keys(SPANISH_PACKS)))), []);
});

test('rule p: the real docs/sources.md names every planned Spanish pack in its Spanish section, with its licence', () => {
	const doc = readFileSync(join(dirname(script), '../docs/sources.md'), 'utf8');
	const start = doc.search(/^## Spanish \(#207\)/m);
	assert.ok(start >= 0, 'docs/sources.md has a "## Spanish (#207)" section');
	const rest = doc.slice(start + 3);
	const next = rest.search(/^## /m);
	const section = next < 0 ? rest : rest.slice(0, next);
	for (const [id, p] of Object.entries(SPANISH_PACKS)) {
		const row = section.split('\n').find((l) => l.startsWith('|') && l.includes('`' + id + '`'));
		assert.ok(row, `the Spanish section has a table row for ${id}`);
		assert.ok(row.includes(p.licence), `the row of ${id} states its licence ${p.licence}`);
	}
});

test('rule p: Spanish packs follow their kind under plugins/data and in remote-packs.tsv', () => {
	const p = okPacks();
	p['plugins/data/es-words'] = esManifest('es-words', { glossLanguage: 'en' });
	p['plugins/data/dewiktionary-es-de'] = esManifest('dewiktionary-es-de', { glossLanguage: 'de' });
	p['plugins/data/es-other'] = esManifest('es-other');
	const root = repo(p, ruDoc(['es-words', 'dewiktionary-es-de', 'es-other']));
	const row = (id, lang, gloss) => [id, '1', '1', 'x', 'y', lang, gloss].join('\t');
	writeFileSync(
		join(root, 'plugins/data/remote-packs.tsv'),
		'# id\n' + [row('es-words', 'es', '-'), row('dewiktionary-es-de', 'es', '-')].join('\n') + '\n'
	);
	const out = checkSources(root).join('\n');
	assert.match(out, /es-words: a language-only Spanish pack has no meanings, so no "glossLanguage"/);
	assert.match(out, /es-other: a Spanish pack .* not in SPANISH_PACKS/);
	assert.match(out, /remote-packs\.tsv: dewiktionary-es-de: gloss must be "de", got "-"/);
	assert.doesNotMatch(out, /remote-packs\.tsv: es-words/);
	assert.doesNotMatch(out, /manifest\.json: dewiktionary-es-de/);
});
test('rule q: the real docs/sources.md names every Lithuanian pack in its Lithuanian section, with its licence', () => {
	const doc = readFileSync(join(dirname(script), '../docs/sources.md'), 'utf8');
	const start = doc.search(/^## Lithuanian \(#206\)/m);
	assert.ok(start >= 0, 'docs/sources.md has a "## Lithuanian (#206)" section');
	const rest = doc.slice(start + 3);
	const next = rest.search(/^## /m);
	const section = next < 0 ? rest : rest.slice(0, next);
	for (const [id, p] of Object.entries(LITHUANIAN_PACKS)) {
		assert.ok(['language', 'meanings', 'sentences', 'project', 'local'].includes(p.kind), `${id}: kind ${p.kind}`);
		const row = section.split('\n').find((l) => l.startsWith('|') && l.includes('`' + id + '`'));
		assert.ok(row, `the Lithuanian section has a table row for ${id}`);
		assert.ok(row.includes(p.licence), `the row of ${id} states its licence ${p.licence}`);
	}
});

test('a derived pack carries the version of its source pack', () => {
	const ok = new Map([
		['zh-sentences-tatoeba', '2026-11-21'],
		['zh-sentences-tatoeba-chars', '2026-11-21']
	]);
	assert.deepEqual(derivedProblems(ok), []);
	const stale = new Map([
		['zh-sentences-tatoeba', '2027-01-02'],
		['zh-sentences-tatoeba-chars', '2026-11-21']
	]);
	assert.match(derivedProblems(stale).join('\n'), /zh-sentences-tatoeba-chars: version 2026-11-21 is not its source/);
	assert.deepEqual(derivedProblems(new Map([['zh-sentences-tatoeba-chars', 'x']])), []);
});
