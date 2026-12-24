// The sound-pair data (drill id `sound-pairs`): every bundled file parses for its language, the files and the
// languages the drill applies to are the same, and a file with a problem is never used.
import { readdirSync, readFileSync } from 'node:fs';
import { join } from 'node:path';
import { describe, expect, it } from 'vitest';
import { DRILL_LANGUAGES, SOUND_PAIR_LANGUAGES } from '../applies';
import { askedIn, loadSoundPairs, parseSoundPairs, SOUND_PAIR_FILES, spoken } from './data';

const DIR = import.meta.dirname;
const files = readdirSync(DIR).filter((n) => n.endsWith('.json'));
const raw = (name: string): Record<string, unknown> => JSON.parse(readFileSync(join(DIR, name), 'utf8'));

describe('the sound-pair files', () => {
	it('are the languages the drill applies to, and every one loads', async () => {
		expect(files.map((n) => n.replace('.json', '')).sort()).toEqual([...SOUND_PAIR_LANGUAGES].sort());
		expect(Object.keys(SOUND_PAIR_FILES).sort()).toEqual([...SOUND_PAIR_LANGUAGES].sort());
		for (const language of SOUND_PAIR_LANGUAGES) {
			const data = await loadSoundPairs(language);
			expect(data, language).not.toBeNull();
			expect(data!.contrasts.length).toBeGreaterThan(0);
		}
	});

	it('give every contrast at least three sets, and never a word twice in a contrast', async () => {
		for (const language of SOUND_PAIR_LANGUAGES) {
			for (const c of (await loadSoundPairs(language))!.contrasts) {
				expect(c.sets.length, `${language} ${c.id}`).toBeGreaterThanOrEqual(3);
				const words = c.sets.flat().map(spoken);
				expect(new Set(words).size, `${language} ${c.id}`).toBe(words.length);
			}
		}
	});

	it('apply to a regional tag of their language and to no other language', async () => {
		const applies = DRILL_LANGUAGES['sound-pairs'];
		expect(applies('ko-KR')).toBe(true);
		expect(applies('pt-PT')).toBe(true);
		for (const language of ['zh', 'lt', 'ms', 'fr']) expect(applies(language)).toBe(false);
		expect(await loadSoundPairs('lt')).toBeNull();
	});
});

describe('askedIn', () => {
	it('asks a contrast of some regions only in those regions and where the language names none', async () => {
		const es = (await loadSoundPairs('es'))!;
		const sz = es.contrasts.find((c) => c.id === 's-th')!;
		expect(sz.regions).toEqual(['ES']);
		expect(askedIn(sz, 'es')).toBe(true);
		expect(askedIn(sz, 'es-ES')).toBe(true);
		expect(askedIn(sz, 'es-419')).toBe(false);
		expect(askedIn(sz, 'es-MX')).toBe(false);
		expect(askedIn({}, 'es-419')).toBe(true);
	});
});

describe('parseSoundPairs', () => {
	const good = () => raw('de.json');

	it('takes a good file and a Japanese word with its reading', () => {
		expect(parseSoundPairs(good(), 'de')?.contrasts[0].sets[0]).toEqual([{ text: 'Miete' }, { text: 'Mitte' }]);
		const ja = parseSoundPairs(raw('ja.json'), 'ja')!;
		expect(ja.contrasts.flatMap((c) => c.sets.flat()).find((w) => w.text === '病院')).toEqual({
			text: '病院',
			reading: 'びょういん'
		});
	});

	it('refuses a file with any problem', () => {
		const broken: [string, (d: Record<string, unknown>) => void][] = [
			['another language', (d) => (d.language = 'es')],
			['another licence', (d) => (d.license = 'CC-BY-4.0')],
			['another version', (d) => (d.version = 2)],
			['no contrasts', (d) => (d.contrasts = [])],
			['a bad id', (d) => ((d.contrasts as Record<string, unknown>[])[0].id = 'Vowel length')],
			['a twice-used id', (d) => ((d.contrasts as Record<string, unknown>[])[1].id = 'vowel-length')],
			['a set of one', (d) => ((d.contrasts as Record<string, unknown>[])[0].sets = [['Miete']])],
			['a set of four', (d) => ((d.contrasts as Record<string, unknown>[])[0].sets = [['a', 'b', 'c', 'd']])],
			[
				'a set that sounds alike',
				(d) => ((d.contrasts as Record<string, unknown>[])[0].sets = [['Bett', 'Bett']])
			],
			['an empty word', (d) => ((d.contrasts as Record<string, unknown>[])[0].sets = [['Bett', '']])],
			[
				'a word with spaces round it',
				(d) => ((d.contrasts as Record<string, unknown>[])[0].sets = [['Bett ', 'Beet']])
			],
			['an empty region list', (d) => ((d.contrasts as Record<string, unknown>[])[0].regions = [])],
			['a lower-case region', (d) => ((d.contrasts as Record<string, unknown>[])[0].regions = ['de'])],
			[
				'a reading alone',
				(d) => ((d.contrasts as Record<string, unknown>[])[0].sets = [[{ reading: 'x' }, 'Beet']])
			]
		];
		for (const [name, spoil] of broken) {
			const d = good();
			spoil(d);
			expect(parseSoundPairs(d, 'de'), name).toBeNull();
		}
		expect(parseSoundPairs(null, 'de')).toBeNull();
	});
});
