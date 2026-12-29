import { existsSync, mkdirSync, mkdtempSync, readdirSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join, resolve } from 'node:path';
import { describe, expect, it } from 'vitest';
import retired from '../../../../../docs/contracts/i18n/retired-keys.json';
import { catalogueModule, readCatalogue } from '../../../scripts/catalogue.mjs';
import { KEY_AREAS, keyProblem } from './keys';
import { callSiteProblems, literalKeys, parityProblems } from './catalogueCheck';
import { parseMessage } from './message';

// The catalogue checks (spec "Catalogue tests"): key scheme and area list, one file per key area (#477), every
// message parses, sorted keys, no retired key, non-en parity, every en key used as a literal in non-test src/, every
// literal key exists, call-site arguments match, no dynamic keys.

const src = resolve(__dirname, '../..');
const dir = resolve(__dirname, 'messages');
/** `messages/<lang>/` per language, and `messages/notes/` for the translator notes (#477). */
const folders = readdirSync(dir, { withFileTypes: true })
	.filter((e) => e.isDirectory())
	.map((e) => e.name);
const areaFiles = (folder: string): string[] =>
	readdirSync(join(dir, folder))
		.filter((f) => f.endsWith('.json'))
		.sort();
const en = readCatalogue(join(dir, 'en'));
const notes = readCatalogue(join(dir, 'notes'));
const languages = folders.filter((f) => f !== 'notes');

function walk(d: string): string[] {
	const out: string[] = [];
	for (const e of readdirSync(d, { withFileTypes: true })) {
		const p = join(d, e.name);
		if (e.isDirectory()) out.push(...walk(p));
		else if (/\.(svelte|ts)$/.test(e.name) && !/\.test\.(ts|svelte)$/.test(e.name)) out.push(p);
	}
	return out;
}
/** The runtime and its checks document keys in comments and messages; they use none. */
const RUNTIME = ['lib/i18n/index.ts', 'lib/ui/Msg.svelte', 'lib/i18n/catalogueCheck.ts', 'lib/i18n/lint.ts'];
const sources = walk(src)
	.map((p) => ({ path: p.slice(src.length + 1), text: readFileSync(p, 'utf8') }))
	.filter((s) => !RUNTIME.includes(s.path));

describe('key scheme', () => {
	it('the README lists exactly the key areas', () => {
		const readme = readFileSync(resolve(src, '../../../docs/contracts/i18n/README.md'), 'utf8');
		const block = readme.slice(readme.indexOf('<!-- areas:start -->'), readme.indexOf('<!-- areas:end -->'));
		expect([...block.matchAll(/`([a-zA-Z]+)`/g)].map((m) => m[1])).toEqual([...KEY_AREAS]);
	});

	it('keyProblem accepts the scheme and names what is wrong', () => {
		expect(keyProblem('settings.account.interfaceLanguage.label')).toBeNull();
		expect(keyProblem('app.name')).toBeNull();
		expect(keyProblem('app')).toBe('segments');
		expect(keyProblem('app.a.b.c.d.e.f')).toBe('segments');
		expect(keyProblem('app.snake_case')).toBe('segment');
		expect(keyProblem('app.kebab-case')).toBe('segment');
		expect(keyProblem('app.1st')).toBe('segment');
		expect(keyProblem('App.name')).toBe('segment');
		expect(keyProblem('unknown.name')).toBe('area');
		expect(keyProblem(`app.${'a'.repeat(120)}`)).toBe('length');
	});
});

describe('the catalogue folders (#477)', () => {
	it('holds en, de, ja, zh-Hans, zh-Hant, es, hr, ko, lt, ms, fr, it, pt, ru and notes, and nothing but folders', () => {
		expect(folders).toEqual(
			expect.arrayContaining([
				'en',
				'de',
				'ja',
				'zh-Hans',
				'zh-Hant',
				'es',
				'hr',
				'ko',
				'lt',
				'ms',
				'fr',
				'it',
				'pt',
				'ru',
				'notes'
			])
		);
		expect(readdirSync(dir).filter((f) => !folders.includes(f))).toEqual([]);
	});

	it('every language folder has the index.ts that merges it (without one the language is never offered)', () => {
		expect(languages.filter((lang) => !existsSync(join(dir, lang, 'index.ts')))).toEqual([]);
	});

	// The build writes each index.ts as its folder merged into one object (scripts/catalogue.mjs); tests and the dev
	// server run index.ts itself. Both must be the same catalogue.
	const indexes = import.meta.glob<Readonly<Record<string, string>>>('./messages/*/index.ts', {
		eager: true,
		import: 'default'
	});
	it.each(languages)('%s/index.ts merges to the catalogue the build writes', (lang) => {
		const merged = indexes[`./messages/${lang}/index.ts`];
		expect(Object.keys(merged).length).toBeGreaterThan(1000);
		expect(merged).toEqual(readCatalogue(join(dir, lang)));
		const english = readCatalogue(join(dir, 'en'));
		const missing = Object.keys(english).filter((k) => !(k in merged)).length;
		expect(catalogueModule(join(dir, lang))).toBe(
			`export default ${JSON.stringify(readCatalogue(join(dir, lang)))};\nexport const missing = ${missing};\n`
		);
	});

	it('the build counts the English keys a catalogue lacks: English loads only for a language that lacks some (#592)', () => {
		const root = mkdtempSync(join(tmpdir(), 'catalogue-'));
		try {
			mkdirSync(join(root, 'en'));
			mkdirSync(join(root, 'xx'));
			writeFileSync(join(root, 'en', 'app.json'), JSON.stringify({ 'app.a': 'A', 'app.b': 'B' }));
			writeFileSync(join(root, 'xx', 'app.json'), JSON.stringify({ 'app.a': 'Ä' }));
			expect(catalogueModule(join(root, 'en'))).toMatch(/export const missing = 0;\n$/);
			expect(catalogueModule(join(root, 'xx'))).toMatch(/export const missing = 1;\n$/);
		} finally {
			rmSync(root, { recursive: true, force: true });
		}
	});

	it('en/index.ts imports exactly the area files of en/ (MessageKey comes from it)', () => {
		const index = readFileSync(join(dir, 'en', 'index.ts'), 'utf8');
		const imported = [...index.matchAll(/^import (\w+) from '\.\/(\w+)\.json';$/gm)];
		expect(imported.map((m) => `${m[2]}.json`).sort()).toEqual(areaFiles('en'));
		for (const m of imported) {
			expect(m[1], m[2]).toBe(m[2]);
			expect(index, m[1]).toContain(`\t...${m[1]}`);
		}
	});
});

describe.each(folders)('messages/%s/', (folder) => {
	it.each(areaFiles(folder))('%s is one key area: a flat object of strings, keys sorted, each <area>.*', (file) => {
		const area = file.replace(/\.json$/, '');
		const raw = readFileSync(join(dir, folder, file), 'utf8');
		const part: Record<string, unknown> = JSON.parse(raw);
		const keys = Object.keys(part);
		expect(KEY_AREAS as readonly string[]).toContain(area);
		expect(keys.length).toBeGreaterThan(0);
		expect(keys.filter((k) => !k.startsWith(`${area}.`))).toEqual([]);
		expect(keys).toEqual([...keys].sort());
		for (const v of Object.values(part)) expect(typeof v).toBe('string');
		expect(raw.endsWith('\n')).toBe(true);
	});
});

describe.each(languages)('messages/%s', (lang) => {
	const catalogue = readCatalogue(join(dir, lang));

	it('every key matches the scheme', () => {
		expect(Object.keys(catalogue).filter((k) => keyProblem(k) !== null)).toEqual([]);
	});

	it('every message parses', () => {
		const bad = Object.entries(catalogue).flatMap(([k, m]) => {
			try {
				parseMessage(m);
				return [];
			} catch (e) {
				return [`${k}: ${(e as Error).message}`];
			}
		});
		expect(bad).toEqual([]);
	});

	it('holds no retired key', () => {
		expect(Object.keys(catalogue).filter((k) => (retired.keys as string[]).includes(k))).toEqual([]);
	});

	// #540 (the owner's decision): a learner never reads the server secret's name. Only the Server admin pages
	// (admin.*) name QINQIN_SECRET; every other message says the server is not set up and to ask its administrator.
	it('names the server secret only on the admin pages', () => {
		expect(
			Object.keys(catalogue).filter((k) => !k.startsWith('admin.') && catalogue[k].includes('QINQIN_SECRET'))
		).toEqual([]);
	});

	it.runIf(lang !== 'en')('matches en: keys, arguments, tags, plural categories', () => {
		expect(parityProblems(lang, catalogue, en)).toEqual([]);
	});
});

describe('messages/notes', () => {
	it('notes only keys of en', () => {
		expect(Object.keys(notes).filter((k) => !(k in en))).toEqual([]);
	});
});

describe('parityProblems (a test-only translation)', () => {
	const base = {
		'app.name': 'qinqin',
		'study.due': '{count, plural, one {# card due} other {# cards due}}',
		'sources.intro': 'Read <link>this</link>, {name}'
	};
	it('a faithful translation has no problems', () => {
		expect(
			parityProblems(
				'ru',
				{
					'study.due':
						'{count, plural, one {# карточка} few {# карточки} many {# карточек} other {# карточки}}',
					'sources.intro': '{name}, <link>прочтите</link>'
				},
				base
			)
		).toEqual([]);
	});
	it('names each kind of drift', () => {
		expect(
			parityProblems(
				'ru',
				{
					'app.extra': 'x',
					'study.due': '{count, plural, one {# карточка} other {# карточки}}',
					'sources.intro': 'Read <b>this</b>, {nom}'
				},
				base
			)
		).toEqual([
			'app.extra: not in en',
			'sources.intro: arguments name != nom',
			'sources.intro: tags link != b',
			'study.due: plural categories few,many,one,other != one,other'
		]);
		expect(parityProblems('ja', { 'study.due': 'カード {count} 枚' }, base)).toEqual([
			'study.due: plural in en, not here'
		]);
		expect(parityProblems('ja', { 'app.name': '{x, plural, other {#}}' }, base)).toEqual([
			'app.name: arguments  != x',
			'app.name: plural here, not in en'
		]);
		expect(parityProblems('ja', { 'app.name': 'a {' }, base)).toEqual(['app.name: does not parse (unbalanced)']);
	});
});

describe('usage in src/', () => {
	const literals = literalKeys(sources.map((s) => s.text).join('\n'));
	it('finds the sources', () => {
		expect(sources.length).toBeGreaterThan(300);
	});
	it('every en key is used as a literal in non-test src/', () => {
		expect(Object.keys(en).filter((k) => !literals.has(k))).toEqual([]);
	});
	it('every literal key and its arguments match en; no dynamic keys', () => {
		expect(sources.flatMap((s) => callSiteProblems(s.path, s.text, en))).toEqual([]);
	});
});

describe('callSiteProblems', () => {
	const cat = {
		'app.name': 'qinqin',
		'study.due': '{count, plural, one {# card} other {# cards}}',
		'a.b': 'Hi {name} {x}'
	};
	it('accepts matching calls and calls it cannot parse', () => {
		const text = `t('app.name'); t("study.due", { count: n }); t('a.b', { name, x: 1 }); t('a.b', args); t(KEYS[k]);
<Msg key="a.b" args={{ name: 'n', x }} /> tParts('app.name')`;
		expect(callSiteProblems('f.ts', text, cat)).toEqual([]);
	});
	it('names unknown keys, argument drift and dynamic keys', () => {
		const text = `t('app.nope'); t('study.due'); t('a.b', { name: 1 }); t('app.name', { x: 1 });
t(\`study.\${k}\`); <Msg key={\`a.\${b}\`} /> <Msg key="a.b" args={{ name, x, y }} />`;
		expect(callSiteProblems('f.ts', text, cat)).toEqual([
			'f.ts:1: unknown key app.nope',
			'f.ts:1: study.due arguments  != count',
			'f.ts:1: a.b arguments name != name,x',
			'f.ts:1: app.name arguments x != ',
			'f.ts:2: dynamic key',
			'f.ts:2: dynamic key',
			'f.ts:2: a.b arguments name,x,y != name,x'
		]);
	});
	it('literalKeys collects every quoted string', () => {
		expect([...literalKeys(`const M = { a: 'study.due', b: "app.name" }; x(\`a.b\`)`)].sort()).toEqual([
			'a.b',
			'app.name',
			'study.due'
		]);
	});
});
