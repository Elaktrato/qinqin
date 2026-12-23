import { describe, expect, it } from 'vitest';

import budget from '../../../../../docs/contracts/lemma/budget.json';
import deinflect from '../../../../../docs/contracts/lemma/deinflect.json';
import parse from '../../../../../docs/contracts/lemma/parse.json';
import jaRules from '../../../../../docs/contracts/lemma/ja.rules.json?raw';
import ptForms from '../../../../../docs/contracts/lemma/pt-forms.json';
import ptRules from '../../../../../plugins/data/pt-lemma/rules.json?raw';
import ko from '../../../../../docs/contracts/lemma/ko.json';
import koRules from '../../../../../plugins/data/ko-lemma/rules.json?raw';
import { compose, decompose } from './jamo';
import { LemmaTable, MAX_WORK, Work, inScript } from './lemma';

describe('docs/contracts/lemma/parse.json (LemmaTable.parse = lemma.Parse)', () => {
	for (const c of parse.cases as { name: string; text: string; valid: boolean; reason?: string }[]) {
		it(c.name, () => {
			if (c.valid) expect(() => LemmaTable.parse(c.text)).not.toThrow();
			else expect(() => LemmaTable.parse(c.text)).toThrow(c.reason);
		});
	}
});

describe('docs/contracts/lemma/deinflect.json (deinflect = lemma.Deinflect)', () => {
	expect(deinflect.table).toBe('ja.rules.json');
	const table = LemmaTable.parse(jaRules);
	for (const c of deinflect.cases as {
		name: string;
		surface: string;
		expect: { form: string; class: string; reasons: string[] }[];
		reject?: string[];
		none?: boolean;
	}[]) {
		it(c.name, () => {
			const got = table.deinflect(c.surface);
			for (const e of c.expect) expect(got).toContainEqual({ form: e.form, class: e.class, reasons: e.reasons });
			for (const f of c.reject ?? []) expect(got.map((g) => g.form)).not.toContain(f);
			if (c.none) expect(got).toEqual([]);
		});
	}
});

describe('docs/contracts/lemma/budget.json (deinflectBudget = lemma.DeinflectBudget)', () => {
	it("has the engine's budget", () => expect(budget.maxWork).toBe(MAX_WORK));
	for (const c of budget.cases as {
		name: string;
		surface: string;
		budget?: number;
		table: unknown;
		work: number;
		forms: string[];
	}[]) {
		it(c.name, () => {
			const { candidates, work } = LemmaTable.parse(JSON.stringify(c.table)).deinflectBudget(
				c.surface,
				c.budget || MAX_WORK
			);
			expect({ work, forms: candidates.map((x) => x.form) }).toEqual({ work: c.work, forms: c.forms });
		});
	}
});

describe('docs/contracts/lemma/pt-forms.json budget (the pt-lemma clitic rules, #741)', () => {
	// A device that keeps the pt-lemma package runs the same table: the same candidates for the same work.
	const table = LemmaTable.parse(ptRules);
	for (const c of ptForms.budget as { surface: string; work: number; forms: string[] }[]) {
		it(c.surface, () => {
			const { candidates, work } = table.deinflectBudget(c.surface, MAX_WORK);
			expect({ work, forms: candidates.map((x) => x.form) }).toEqual({ work: c.work, forms: c.forms });
		});
	}
});

describe('docs/contracts/lemma/ko.json (the jamo step and the ko-lemma table, #209)', () => {
	expect(ko.table).toBe('../../../plugins/data/ko-lemma/rules.json');
	const table = LemmaTable.parse(koRules);
	it('is a jamo table', () => expect(table.jamo).toBe(true));
	for (const c of ko.decompose) it(`decompose ${c.text}`, () => expect(decompose(c.text)).toBe(c.jamo));
	for (const c of ko.compose) it(`compose ${c.text}`, () => expect(compose(c.jamo)).toBe(c.text));
	for (const c of ko.deinflect as {
		surface: string;
		expect: { form: string; class: string; reasons: string[] }[];
		reject?: string[];
	}[]) {
		it(`deinflect ${c.surface}`, () => {
			const got = table.deinflect(c.surface);
			for (const e of c.expect) expect(got).toContainEqual({ form: e.form, class: e.class, reasons: e.reasons });
			for (const f of c.reject ?? []) expect(got.map((g) => g.form)).not.toContain(f);
		});
	}
	for (const c of ko.budget) {
		it(`budget ${c.surface}`, () => {
			const { candidates, work } = table.deinflectBudget(c.surface, MAX_WORK);
			expect({ work, forms: candidates.map((x) => x.form) }).toEqual({ work: c.work, forms: c.forms });
		});
	}
});

describe('the rest of the engine', () => {
	const table = LemmaTable.parse(jaRules);

	it('matches classes by tag and prefix, never an intermediate or unknown class', () => {
		expect(table.classMatches('v1', ['v1'])).toBe(true);
		expect(table.classMatches('v5', ['v5m'])).toBe(true);
		expect(table.classMatches('v1', ['n'])).toBe(false);
		expect(table.classMatches('nope', ['v1'])).toBe(false);
	});

	it('knows the scripts', () => {
		expect(inScript('kana', 'たべるー')).toBe(true);
		expect(inScript('kana', '食べる')).toBe(false);
		expect(inScript('kana', '')).toBe(false);
		expect(inScript('nope', 'a')).toBe(false);
	});

	it('checks a compound stem within the shared budget', () => {
		const suru = table.compounds.find((c) => c.suffix === 'する')!;
		expect(table.stemOK(suru, '勉強', new Work(4096))).toBe(true);
		expect(table.stemOK(suru, 'す', new Work(4096))).toBe(false);
		expect(table.stemOK(suru, '', new Work(4096))).toBe(false);
		expect(table.stemOK(suru, '勉強', new Work(0))).toBe(false);
	});

	it('refuses a table over a limit or with an unknown class', () => {
		const base = {
			format: 2,
			language: 'xb',
			version: 't',
			maxDepth: 1,
			classes: { w: { any: true } },
			hints: {},
			rules: [{ from: 'a', to: 'b', reason: 'r', out: 'w' }]
		};
		expect(() => LemmaTable.parse(JSON.stringify({ ...base, maxDepth: 9 }))).toThrow('maxDepth');
		expect(() =>
			LemmaTable.parse(JSON.stringify({ ...base, rules: [{ from: 'a', to: 'b', reason: 'r', out: 'x' }] }))
		).toThrow('unknown out class');
		expect(() =>
			LemmaTable.parse(JSON.stringify({ ...base, rules: Array.from({ length: 1025 }, () => base.rules[0]) }))
		).toThrow('too many rules');
		expect(() => LemmaTable.parse(JSON.stringify({ ...base, rules: [{ ...base.rules[0], stem: {} }] }))).toThrow(
			'empty stem predicate'
		);
	});
});
