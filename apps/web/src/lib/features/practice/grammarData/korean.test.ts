import { describe, expect, it } from 'vitest';
import raw from './ko.json';
import { loadKoreanDrillData, parseKoreanDrillData, particleFor } from './korean';
import { particleItems } from '../particles/items';
import { politeFormItems } from '../politeForms/items';
import { numberItems } from '../numberReadings/items';

type RawFile = typeof raw & {
	language: string;
	verbs: { class: string }[];
	particles: { role: string; notOffered?: string[] }[];
	otherVerbs: string[];
};
type RawCounter = { counter: string; system: string; numbers: number[] };
const clone = (): RawFile => JSON.parse(JSON.stringify(raw));

describe('the Korean drill data', () => {
	it('parses the bundled file, every verb with the forms of its class', () => {
		const data = parseKoreanDrillData(raw);
		expect(data).not.toBeNull();
		expect(data!.particles.length).toBeGreaterThanOrEqual(12);
		expect(new Set(data!.particles.map((f) => f.role))).toEqual(new Set(['subject', 'topic', 'object']));
		expect(data!.verbs.length).toBeGreaterThanOrEqual(40);
		expect(new Set(data!.verbs.map((v) => v.class)).size).toBe(9);
		expect(data!.counters.filter((c) => c.system === 'native').length).toBeGreaterThan(0);
		expect(data!.counters.filter((c) => c.system === 'sino').length).toBeGreaterThan(0);
	});

	it('gives every item of the three drills at least three choices (two for a number), one of them right', () => {
		const data = parseKoreanDrillData(raw)!;
		for (const item of particleItems(data)) {
			expect(item.data!.choices).toHaveLength(4);
			expect(item.data!.choices).toContain(item.data!.answer);
		}
		for (const item of politeFormItems(data)) {
			expect(item.data!.choices.length, item.key).toBeGreaterThanOrEqual(3);
			expect(new Set(item.data!.choices).size).toBe(item.data!.choices.length);
			expect(item.data!.choices).toContain(item.data!.answer);
		}
		const numbers = numberItems(data);
		expect(numbers.length).toBe(data.counters.reduce((n, c) => n + c.numbers.length, 0));
		for (const item of numbers) {
			expect(item.data!.choices.length).toBeGreaterThanOrEqual(2);
			expect(item.data!.choices).toContain(item.data!.answer);
		}
	});

	it('never asks 년 (its native misreadings 한 년, 두 년 read as a slur)', () => {
		expect(parseKoreanDrillData(raw)!.counters.map((c) => c.counter)).not.toContain('년');
	});

	it('offers 에, not 은/는, where the frame allows a contrastive topic (오늘은 시간은 없어요, 의사는 되고 싶어요)', () => {
		const data = parseKoreanDrillData(raw)!;
		const items = particleItems(data);
		for (const id of ['no-time', 'become']) {
			const frame = data.particles.find((f) => f.id === id)!;
			expect(frame.notOffered).toEqual(['topic']);
			for (const item of items.filter((i) => i.key.startsWith(`${id}:`))) {
				expect(item.data!.choices).toContain('에');
				expect(item.data!.choices).not.toContain('은');
				expect(item.data!.choices).not.toContain('는');
			}
		}
	});

	it("never offers another common verb's real form as a wrong polite form", () => {
		const data = parseKoreanDrillData(raw)!;
		expect(data.otherVerbForms).toEqual(['나요', '났어요', '져요', '졌어요', '달아요', '달았어요']);
		for (const item of politeFormItems(data))
			for (const c of item.data!.choices)
				if (c !== item.data!.answer) expect(data.otherVerbForms).not.toContain(c);
	});

	it('asks 개월 only from 6 months up', () => {
		const months = parseKoreanDrillData(raw)!.counters.find((c) => c.counter === '개월')!;
		expect(Math.min(...months.numbers)).toBeGreaterThanOrEqual(6);
	});

	it('mixes nouns with and without a final consonant in each frame', () => {
		for (const frame of parseKoreanDrillData(raw)!.particles) {
			const forms = new Set(frame.nouns.map((n) => particleFor(frame.role, n)));
			expect(forms.size, frame.id).toBe(2);
		}
	});

	it('refuses a file with a problem', () => {
		const broken = (edit: (d: RawFile) => void) => {
			const d = clone();
			edit(d);
			return parseKoreanDrillData(d);
		};
		expect(broken((d) => (d.language = 'ja'))).toBeNull();
		expect(broken((d) => (d.verbs[0].present = '먹아요'))).toBeNull();
		expect(broken((d) => (d.verbs[0].class = 'ㅂ'))).toBeNull();
		expect(broken((d) => d.verbs.push({ ...d.verbs[0] }))).toBeNull();
		expect(broken((d) => (d.particles[0].text = '누가 왔어요?'))).toBeNull();
		expect(broken((d) => (d.particles[0].text = '{n} {n}'))).toBeNull();
		expect(broken((d) => (d.particles[0].role = 'dative'))).toBeNull();
		expect(broken((d) => (d.particles[0].nouns = ['친 구']))).toBeNull();
		expect(broken((d) => (d.particles[0].notOffered = ['subject']))).toBeNull();
		expect(broken((d) => (d.particles[0].notOffered = ['topic', 'object']))).toBeNull();
		expect(broken((d) => (d.particles[0].notOffered = ['dative']))).toBeNull();
		expect(broken((d) => (d.otherVerbs = ['먹 다']))).toBeNull();
		expect(broken((d) => (d.otherVerbs = ['바쁘다']))).toBeNull();
		expect(broken((d) => (d.numbers[0].numbers = [100]))).toBeNull();
		expect(broken((d) => ((d.numbers[0] as RawCounter).system = 'both'))).toBeNull();
		expect(broken((d) => d.numbers.find((c) => c.counter === '월')?.numbers.push(13))).toBeNull();
	});

	it('loads only for Korean', async () => {
		expect(await loadKoreanDrillData('ko-KR')).not.toBeNull();
		expect(await loadKoreanDrillData('ja')).toBeNull();
	});
});
