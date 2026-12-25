// The similar-words data (drill id `similar-words`): every bundled file parses for its language, the files and the
// languages the drill applies to are the same, the Chinese file has its traditional forms, and a file with a problem
// is never used.
import { readdirSync, readFileSync } from 'node:fs';
import { join } from 'node:path';
import { describe, expect, it } from 'vitest';
import { DRILL_LANGUAGES, SIMILAR_WORD_LANGUAGES } from '../applies';
import { GAP, loadSimilarWords, parseSimilarWords, pick, SIMILAR_WORD_FILES } from './data';

const DIR = import.meta.dirname;
const files = readdirSync(DIR).filter((n) => n.endsWith('.json'));
const raw = (name: string): Record<string, unknown> => JSON.parse(readFileSync(join(DIR, name), 'utf8'));
type RawGroup = Record<string, unknown> & { words: Record<string, unknown>[]; examples: Record<string, unknown>[] };
const firstGroup = (d: Record<string, unknown>): RawGroup => (d.groups as RawGroup[])[0];

describe('the similar-word files', () => {
	it('are the languages the drill applies to, and every one loads', async () => {
		expect(files.map((n) => n.replace('.json', '')).sort()).toEqual([...SIMILAR_WORD_LANGUAGES].sort());
		expect(Object.keys(SIMILAR_WORD_FILES).sort()).toEqual([...SIMILAR_WORD_LANGUAGES].sort());
		for (const language of SIMILAR_WORD_LANGUAGES) {
			const data = await loadSimilarWords(language);
			expect(data, language).not.toBeNull();
			expect(data!.groups.length, language).toBeGreaterThanOrEqual(5);
		}
	});

	it('give every group at least four examples and never one word in two groups twice', async () => {
		for (const language of SIMILAR_WORD_LANGUAGES) {
			for (const g of (await loadSimilarWords(language))!.groups) {
				expect(g.examples.length, `${language} ${g.id}`).toBeGreaterThanOrEqual(4);
				const sentences = g.examples.map((e) => e.text);
				expect(new Set(sentences).size, `${language} ${g.id}`).toBe(sentences.length);
			}
		}
	});

	it('translate every example of a non-English language into English, and the English ones into German and Croatian', async () => {
		for (const language of SIMILAR_WORD_LANGUAGES) {
			for (const g of (await loadSimilarWords(language))!.groups) {
				for (const e of g.examples) {
					const want = language === 'en' ? ['de', 'hr'] : ['en'];
					for (const l of want) expect(e.meaning[l], `${language} ${e.text} ${l}`).toBeTruthy();
				}
			}
		}
	});

	it('explain German in Croatian too, every gloss, note and translation', async () => {
		for (const g of (await loadSimilarWords('de'))!.groups) {
			expect(g.note.hr, g.id).toBeTruthy();
			for (const w of g.words) expect(w.gloss.hr, w.text).toBeTruthy();
			for (const e of g.examples) expect(e.meaning.hr, e.text).toBeTruthy();
		}
	});

	it('give Chinese its pinyin and traditional forms, and Japanese its kanji words their kana', async () => {
		const zh = (await loadSimilarWords('zh'))!;
		for (const g of zh.groups) for (const w of g.words) expect(w.reading, w.text).toMatch(/[āáǎàēéěèīíǐìōóǒòūúǔù]/);
		const renshi = zh.groups[0].words.find((w) => w.text === '认识')!;
		expect(renshi.hant).toBe('認識');
		expect(zh.groups[0].examples[0].hant).toBe(`我不${GAP}他住在哪兒。`);
		const ja = (await loadSimilarWords('ja'))!;
		for (const g of ja.groups)
			for (const w of g.words) if (/\p{Script=Han}/u.test(w.text)) expect(w.reading, w.text).toBeTruthy();
	});

	it('apply to a regional tag of their language and to no other language', async () => {
		const applies = DRILL_LANGUAGES['similar-words'];
		expect(applies('zh-Hant')).toBe(true);
		expect(applies('pt-PT')).toBe(true);
		expect(applies('fr')).toBe(false);
		expect(await loadSimilarWords('fr')).toBeNull();
	});
});

describe('pick', () => {
	it('takes the interface language where the text has it, else English, else nothing', () => {
		expect(pick({ en: 'to know', hr: 'znati' }, 'hr')).toBe('znati');
		expect(pick({ en: 'to know', hr: 'znati' }, 'de-AT')).toBe('to know');
		expect(pick({ de: 'Er sagte', hr: 'Rekao je' }, 'en')).toBe('');
	});
});

describe('parseSimilarWords', () => {
	const good = () => raw('de.json');

	it('takes a good file', () => {
		const de = parseSimilarWords(good(), 'de')!;
		expect(de.groups[0].words.map((w) => w.text)).toEqual(['wissen', 'kennen']);
		expect(de.groups[0].examples[0]).toMatchObject({ word: 'wissen', fill: 'weiß' });
	});

	it('refuses a file with any problem', () => {
		const broken: [string, (d: Record<string, unknown>) => void][] = [
			['another language', (d) => (d.language = 'es')],
			['another licence', (d) => (d.license = 'CC-BY-4.0')],
			['another version', (d) => (d.version = 2)],
			['no groups', (d) => (d.groups = [])],
			['a bad id', (d) => (firstGroup(d).id = 'Wissen Kennen')],
			['a twice-used id', (d) => ((d.groups as RawGroup[])[1].id = firstGroup(d).id)],
			['one word', (d) => (firstGroup(d).words = firstGroup(d).words.slice(0, 1))],
			['a word twice', (d) => (firstGroup(d).words[1].text = 'wissen')],
			['a gloss without English', (d) => (firstGroup(d).words[0].gloss = { hr: 'znati' })],
			['a note without English', (d) => (firstGroup(d).note = { hr: 'x' })],
			['an example with no gap', (d) => (firstGroup(d).examples[0].text = 'Ich weiß nicht.')],
			['an example with two gaps', (d) => (firstGroup(d).examples[0].text = `${GAP} ${GAP}`)],
			['an example of another word', (d) => (firstGroup(d).examples[0].word = 'kennenlernen')],
			['an example with no translation', (d) => (firstGroup(d).examples[0].meaning = {})],
			['a bad language key', (d) => (firstGroup(d).examples[0].meaning = { English: 'x' })],
			[
				'a word never asked',
				(d) => (firstGroup(d).examples = firstGroup(d).examples.filter((e) => e.word !== 'wissen'))
			]
		];
		for (const [name, spoil] of broken) {
			const d = good();
			spoil(d);
			expect(parseSimilarWords(d, 'de'), name).toBeNull();
		}
		expect(parseSimilarWords(null, 'de')).toBeNull();
	});
});
