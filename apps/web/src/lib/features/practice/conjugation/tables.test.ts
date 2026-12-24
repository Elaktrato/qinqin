// The conjugation drill in a table language (docs/contracts/conjugation/tables.json): the tenses and their defaults,
// the typed check, the verbs read from their tables and the next question of a verb × tense.
import { describe, expect, it } from 'vitest';
import fixture from '../../../../../../../docs/contracts/conjugation/tables.json';
import type { EntryBaseRow } from '#lib/api/types.ts';
import { TABLE_FAMILIES, enabledFamilies, conjugationFamiliesOf } from '#lib/exercises/conjugationSettings.ts';
import type { DrillAnswer } from '#lib/studycore/drills.ts';
import {
	checkTableTyped,
	tableItems,
	tableProduceChoices,
	tableQuestionOf,
	tableRecogniseChoices,
	tableWord,
	type TableWord
} from './tables';

type Entry = { written: string; readings: { type: string; value: string }[]; attrs: Record<string, string> };

function base(id: number, e: Entry): EntryBaseRow {
	const readings = e.readings.map((r, ord) => ({ ...r, plain: r.value, ord }));
	return { id, language: 'x', kind: 'word', radicalId: null, ...e, readings };
}

function answer(n: number, item: string, grade: 1 | 2 | 3 | 4): DrillAnswer {
	return { id: `a${n}`, workspaceId: 1, ts: '', at: n, drill: 'conjugation', item, mode: 'produce', grade };
}

describe('conjugation in table languages (docs/contracts/conjugation/tables.json)', () => {
	it('lists the contract tenses and defaults', () => {
		expect(TABLE_FAMILIES).toEqual(fixture.families);
		for (const [language, f] of Object.entries(fixture.families)) {
			expect(conjugationFamiliesOf(language)).toEqual(f.families);
			expect(enabledFamilies({}, language)).toEqual(f.defaults);
		}
	});

	for (const c of fixture.parse) {
		it(`parse: ${c.name}`, () => {
			expect(enabledFamilies(c.settings as Record<string, unknown>, c.language)).toEqual(c.on);
		});
	}

	for (const c of fixture.check) {
		it(`check: ${c.name}`, () => {
			expect(checkTableTyped(c.language, c.typed, c.forms)).toBe(c.verdict);
		});
	}

	for (const c of fixture.words) {
		it(`word: ${c.name}`, () => {
			const w = tableWord(1, base(1, c.entry as Entry), c.language, c.families, '');
			if (c.expect === null) {
				expect(w).toBeNull();
				return;
			}
			expect(w?.written).toBe(c.expect.written);
			const persons = Object.fromEntries(
				Object.entries(w?.tenses ?? {}).map(([tense, rows]) => [tense, (rows ?? []).map((r) => r.person)])
			);
			expect(persons).toEqual(c.expect.tenses);
		});
	}

	const speak = fixture.words[0];
	const word = tableWord(5, base(5, speak.entry as Entry), 'ru', speak.families, 'to speak') as TableWord;
	for (const c of fixture.questions) {
		it(`question: ${c.name}`, () => {
			const answers = c.answers.map((g, i) => answer(i, '5:present', g as 1 | 3));
			expect(tableQuestionOf(word, 'present', answers)).toEqual({ person: c.person, mode: c.mode });
		});
	}
});

describe('table items and choices', () => {
	const rng = () => 0.5;
	const speak = fixture.words[0];
	const word = tableWord(5, base(5, speak.entry as Entry), 'ru', speak.families, '') as TableWord;

	it('asks verb × tense in the order of the tenses switched on, keyed as the Japanese families', () => {
		const items = tableItems([9, 5], new Map([[5, word]]), ['past', 'future', 'present'], []);
		expect(items.map((i) => i.key)).toEqual(['5:past', '5:present']);
		expect(items[0].data).toMatchObject({ kind: 'table', tense: 'past', person: 'masculine', mode: 'recognise' });
	});

	it('offers the right form and other persons with other forms', () => {
		const choices = tableProduceChoices(word, 'present', '1s', rng);
		expect(choices).toHaveLength(4);
		expect(choices).toContain('говорю́');
		expect(new Set(choices).size).toBe(4);
	});

	it('counts every person with the same form right when recognising (German wir and sie gehen)', () => {
		const gehen = tableWord(
			7,
			base(7, {
				written: 'gehen',
				readings: [],
				attrs: {
					conjugation:
						'{"present":{"1s":["gehe"],"2s":["gehst"],"3s":["geht"],"1p":["gehen"],"2p":["geht"],"3p":["gehen"]}}'
				}
			}),
			'de',
			['present'],
			''
		) as TableWord;
		const r = tableRecogniseChoices(gehen, 'present', '3p', rng);
		expect(r.right).toEqual(['3p', '1p']);
		expect(r.options).toContain('3p');
		expect(r.options).not.toContain('1p');
		expect(r.options.length).toBeLessThanOrEqual(4);
	});

	it('produces at once where every person has the same form', () => {
		const one = tableWord(
			8,
			base(8, { written: 'x', readings: [], attrs: { conjugation: '{"present":{"1s":["a"],"3s":["a"]}}' } }),
			'de',
			['present'],
			''
		) as TableWord;
		expect(tableQuestionOf(one, 'present', [])?.mode).toBe('produce');
	});
});
