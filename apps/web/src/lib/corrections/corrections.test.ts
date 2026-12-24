import { describe, expect, it } from 'vitest';
import api from '../../../../../docs/contracts/corrections/api.json';
import rules from '../../../../../docs/contracts/corrections/rules.json';
import { CORRECTION_KINDS, type Correction } from '#lib/api/corrections.ts';
import type { SenseGroup } from '#lib/api/types.ts';
import { buildPatch, CORRECTION_LIMITS, entryLicense, licenseFor, senseChoices, valueText } from './corrections';

// docs/contracts/corrections/ (replayed by Go too): kinds, limits, the licence; every answer has exactly the
// members the client's Correction type reads.
const keys = (o: object) => Object.keys(o).sort();

function group(dictionaryId: number, license: string, glosses: string[], extra: Partial<SenseGroup> = {}): SenseGroup {
	return {
		dictionaryId,
		dictionaryName: `D${dictionaryId}`,
		packId: `d${dictionaryId}`,
		license,
		attribution: '',
		pos: [],
		tags: [],
		glosses,
		xrefs: [],
		...extra
	};
}

describe('corrections contract', () => {
	it('kinds and limits', () => {
		expect([...CORRECTION_KINDS]).toEqual(api.kinds);
		expect(CORRECTION_LIMITS).toEqual({
			reason: api.limits.maxReason,
			source: api.limits.maxSource,
			note: api.limits.maxNote
		});
	});

	it('answers have the members Correction reads', () => {
		const members = [
			'id',
			'entry',
			'kind',
			'group',
			'before',
			'after',
			'conflict',
			'reason',
			'source',
			'license',
			'status',
			'note',
			'createdAt',
			'decidedAt'
		];
		expect(keys(api.suggest.answer)).toEqual([...members].sort());
		expect(keys(api.mine.answer.corrections[0])).toEqual([...members].sort());
		expect(keys(api.queue.answer.corrections[0])).toEqual([...members, 'author', 'now'].sort());
		const c = api.queue.answer.corrections[0] as Correction;
		expect(valueText(c.kind, c.before)).toBe('wrong sense');
		expect(valueText(c.kind, c.now)).toBe('upstream sense');
		expect(valueText(c.kind, c.after)).toBe('right sense');
	});

	it('licence', () => {
		for (const c of rules.license) expect(licenseFor(c.dictionary)).toBe(c.want);
	});

	it('every kind builds the patch the contract shows', () => {
		const form = {
			readings: [{ type: 'pinyin', value: ' māo ' }],
			sense: '1:1',
			glosses: 'right sense\n\n',
			pos: '',
			exampleText: '我家有一只猫。',
			exampleTranslation: 'We have a cat.'
		};
		expect(buildPatch('reading', form)).toEqual(api.patches.reading);
		expect(buildPatch('meaning', form)).toEqual(api.patches.meaning);
		expect(
			buildPatch('partOfSpeech', {
				...form,
				sense: '1:0',
				glosses: 'cat',
				pos: ' n '
			})
		).toEqual(api.patches.partOfSpeech);
		expect(
			buildPatch('measureWord', {
				...form,
				sense: '1:-1',
				glosses: 'CL:隻|只[zhi1]'
			})
		).toEqual(api.patches.measureWord);
		expect(buildPatch('example', form)).toEqual(api.patches.example);
	});
});

describe('corrections rules', () => {
	it('value text per kind', () => {
		expect(
			valueText('reading', {
				readings: [
					{ type: 'pinyin', value: 'māo' },
					{ type: 'bopomofo', value: 'ㄇㄠ' }
				]
			})
		).toBe('māo · ㄇㄠ');
		expect(
			valueText('partOfSpeech', {
				sense: { pos: ['n', 'mw'], glosses: ['cat', 'feline'] }
			})
		).toBe('(n, mw) cat; feline');
		expect(valueText('meaning', { sense: null })).toBe('');
		expect(
			valueText('example', {
				example: { text: '猫。', translation: 'A cat.' }
			})
		).toBe('猫。 — A cat.');
		expect(valueText('example', {})).toBe('');
	});

	it('sense choices: each sense of a dictionary by its order, one add per dictionary, no personal ones', () => {
		const groups = [
			group(1, 'CC BY-SA 4.0', ['cat']),
			group(1, 'CC BY-SA 4.0', ['wrong']),
			group(2, 'CC BY 4.0', ['Katze']),
			group(3, '', ['mine'], { scope: 'personal' })
		];
		const choices = senseChoices(groups);
		expect(choices.map((c) => c.key)).toEqual(['1:0', '1:1', '2:0', '1:-1', '2:-1']);
		expect(choices[1]).toMatchObject({
			dictionaryId: 1,
			ord: 1,
			glosses: ['wrong']
		});
	});

	it('the licence of a suggestion', () => {
		const groups = [group(2, 'CC BY 4.0', ['Katze']), group(1, 'CC BY-SA 4.0', ['cat'])];
		expect(entryLicense('meaning', '2:0', groups)).toBe('CC BY-SA 4.0');
		expect(entryLicense('meaning', '1:0', groups)).toBe('CC BY-SA 4.0');
		expect(entryLicense('reading', '', groups)).toBe('CC BY-SA 4.0');
		expect(entryLicense('example', '', [group(2, 'CC BY 4.0', ['x'])])).toBe('CC BY-SA 4.0');
	});
});
