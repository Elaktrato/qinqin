// The conjugation drill in Korean (docs/contracts/conjugation/tables.json `korean`): the families and defaults, the
// forms by class, a studied word's class, the typed check and the slots asked.
import { describe, expect, it } from 'vitest';
import fixture from '../../../../../../../docs/contracts/conjugation/tables.json';
import { KOREAN_FAMILIES, conjugationFamiliesOf, enabledFamilies } from '#lib/exercises/conjugationSettings.ts';
import type { VerbClass } from '../politeForms/conjugate';
import { koreanAccepted, koreanClassOf, koreanForms, koreanWord } from './korean';
import type { DrillAnswer } from '#lib/studycore/drills.ts';
import { checkTableTyped, tableProduceChoices, tableQuestionOf, type TableWord } from './tables';
import { loadKoreanDrillData } from '../grammarData/korean';

const ko = fixture.korean;

describe('conjugation in Korean (docs/contracts/conjugation/tables.json korean)', () => {
	it('lists the contract families and defaults', () => {
		expect([...KOREAN_FAMILIES]).toEqual(ko.families);
		expect(conjugationFamiliesOf('ko')).toEqual(ko.families);
		expect(enabledFamilies({}, 'ko')).toEqual(ko.defaults);
	});

	for (const c of ko.forms) {
		it(`forms: ${c.verb} (${c.class})`, () => {
			expect(koreanForms(c.verb, c.class as VerbClass)).toEqual(c.forms);
		});
	}

	for (const c of ko.accepted) {
		it(`accepted: ${c.name}`, () => {
			expect(koreanAccepted(c.verb, c.class as VerbClass)).toEqual(c.accepted);
			const w = koreanWord(1, c.verb, c.class as VerbClass, ko.families, '');
			for (const [family, slots] of Object.entries(c.accepted)) {
				for (const [slot, forms] of Object.entries(slots as Record<string, string[]>)) {
					const shown = koreanForms(c.verb, c.class as VerbClass)?.[family as 'polite'][slot] ?? '';
					for (const f of forms) expect(checkTableTyped('ko', f, [shown, ...forms])).toBe('accepted');
					expect(w?.tenses[family]?.find((r) => r.person === slot)?.forms).toEqual([shown, ...forms]);
				}
			}
		});
	}

	for (const c of ko.classOf) {
		it(`class: ${c.name}`, () => {
			const listed = new Map(Object.entries(c.listed) as [string, VerbClass][]);
			expect(koreanClassOf(c.written, listed)).toBe(c.class);
		});
	}

	for (const c of ko.check) {
		it(`check: ${c.name}`, () => {
			expect(checkTableTyped('ko', c.typed, c.forms)).toBe(c.verdict);
		});
	}

	for (const c of ko.words) {
		it(`word: ${c.name}`, () => {
			const w = koreanWord(1, c.verb, c.class as VerbClass, c.families, '');
			if (c.expect === null) {
				expect(w).toBeNull();
				return;
			}
			const slots = Object.fromEntries(
				Object.entries(w?.tenses ?? {}).map(([family, rows]) => [family, (rows ?? []).map((r) => r.person)])
			);
			expect(slots).toEqual(c.expect);
			expect(w?.language).toBe('ko');
		});
	}
});

describe('the Korean drill data', () => {
	it('gives every listed verb its forms', async () => {
		const data = await loadKoreanDrillData('ko');
		expect(data?.verbs.length).toBeGreaterThan(60);
		for (const v of data?.verbs ?? []) {
			const forms = koreanForms(v.verb, v.class);
			expect(forms, v.verb).not.toBeNull();
			// The polite forms are the polite-form drill's own (grammarData/ko.json).
			expect(forms?.polite, v.verb).toEqual({ present: v.present, past: v.past });
		}
	});
});

const dub = (n: number, item: string, grade: 1 | 2 | 3 | 4): DrillAnswer => ({
	id: `a${n}`,
	workspaceId: 1,
	ts: '',
	at: n,
	drill: 'conjugation',
	item,
	mode: 'produce',
	grade
});

describe('Korean questions and choices (docs/contracts/conjugation/tables.json korean)', () => {
	const all = ['polite', 'formal', 'connective'];
	for (const c of ko.questions) {
		it(`question: ${c.name}`, () => {
			const w = koreanWord(7, '먹다', 'regular', all, '') as TableWord;
			const answers = c.answers.map((g, i) => dub(i, `7:${c.family}`, g as 1 | 3));
			expect(tableQuestionOf(w, c.family, answers)).toEqual({ person: c.slot, mode: c.mode });
		});
	}
	for (const c of ko.choices) {
		it(`choices: ${c.name}`, () => {
			const w = koreanWord(7, c.verb, c.class as VerbClass, all, '', c.otherVerbForms) as TableWord;
			const seen = new Set<string>();
			// Up to four of the candidates each time; enough draws see every one.
			for (let seed = 0; seed < 40; seed++) {
				let x = seed / 40;
				const choices = tableProduceChoices(w, c.family, c.slot, () => (x = (x * 9301 + 0.49297) % 1));
				expect(choices.length).toBeLessThanOrEqual(4);
				expect(choices).toContain(koreanForms(c.verb, c.class as VerbClass)?.[c.family as 'polite'][c.slot]);
				for (const f of choices) seen.add(f);
			}
			for (const f of c.includes) expect(seen).toContain(f);
			for (const f of c.excludes) expect(seen).not.toContain(f);
		});
	}
});
