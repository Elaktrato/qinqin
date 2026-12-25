import { describe, expect, it } from 'vitest';
import de from './de.json';
import { CASE_SLOTS, meaningLanguage, parseGermanDrillData, WORD_ORDER_RULES } from './german';
import { dativePlural } from './germanNouns';

const copy = () => JSON.parse(JSON.stringify(de)) as Record<string, unknown> & typeof de;

describe('parseGermanDrillData', () => {
	it('reads the committed file', () => {
		const data = parseGermanDrillData(de);
		expect(data).not.toBeNull();
		for (const c of CASE_SLOTS) expect(data!.caseFrames.some((f) => f.case === c)).toBe(true);
		expect(data!.verbs.length).toBeGreaterThan(30);
		expect(data!.verbs.some((v) => !v.separable)).toBe(true);
		// Every topic has sentences.
		for (const r of WORD_ORDER_RULES) expect(data!.wordOrder.some((s) => s.rule === r)).toBe(true);
		expect(data!.noPlural.has('Reis')).toBe(true);
		expect(data!.pluralOnly.has('Leute')).toBe(true);
	});

	it('refuses a file with a problem', () => {
		const bad: ((d: ReturnType<typeof copy>) => void)[] = [
			(d) => (d.humanReviewed = true as never),
			(d) => (d.language = 'ru'),
			(d) => (d.cases.frames = d.cases.frames.filter((f) => f.case !== 'genitive')),
			(d) => (d.cases.frames[0].text = 'Es geht um.'),
			(d) => (d.adjectiveEndings.phrases = d.adjectiveEndings.phrases.filter((p) => !('mass' in p))),
			// A separable verb whose present form keeps its prefix; an inseparable one without it.
			(d) => (d.separableVerbs.verbs[0].finite = 'anrufe'),
			(d) => (d.separableVerbs.verbs.at(-1)!.finite = 'klärt'),
			(d) => (d.separableVerbs.verbs[1].verb = d.separableVerbs.verbs[0].verb),
			(d) => (d.wordOrder[1].id = d.wordOrder[0].id),
			(d) => (d.wordOrder[0].rule = 'other'),
			// An accepted order with other blocks, or another fixed start.
			(d) => ((d.wordOrder[0] as { accept?: string[][] }).accept = [['heute', 'gehe', 'du', 'ins Kino']]),
			(d) => ((d.wordOrder[0] as { accept?: string[][] }).accept = [['ich', 'gehe', 'heute', 'ins Kino']])
		];
		for (const change of bad) {
			const d = copy();
			change(d);
			expect(parseGermanDrillData(d)).toBeNull();
		}
	});

	it('shows Croatian meanings to a Croatian interface, English to every other', () => {
		expect(meaningLanguage('hr')).toBe('hr');
		expect(meaningLanguage('de')).toBe('en');
		expect(meaningLanguage('en')).toBe('en');
	});
});

describe('dativePlural', () => {
	it('adds -n after -e, -el and -er only', () => {
		expect(['Hunde', 'Vögel', 'Kinder', 'Frauen', 'Autos', 'Praktika', 'Fräulein'].map(dativePlural)).toEqual([
			'Hunden',
			'Vögeln',
			'Kindern',
			'Frauen',
			'Autos',
			'Praktika',
			'Fräulein'
		]);
	});
});
