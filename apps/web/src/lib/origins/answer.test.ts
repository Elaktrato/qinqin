import { describe, expect, it } from 'vitest';
import fixture from '../../../../../docs/contracts/origins/answer.json';
import { decodeOriginAnswer, mayHaveOrigin, originView } from './answer';

// Contract 74 (docs/contracts/origins/answer.json): GET /api/entries/{id}/origin.
describe('origins/answer', () => {
	for (const a of fixture.answers) {
		it(`decodes: ${a.name}`, () => {
			expect(decodeOriginAnswer(a.answer)).toEqual(a.origin);
		});
	}

	it('links the page of the record', () => {
		for (const a of fixture.answers) {
			const origin = decodeOriginAnswer(a.answer);
			if (origin === null || !('page' in a)) continue;
			expect(originView(origin, { written: origin.char, language: 'zh' }).page).toBe(a.page);
		}
	});
});

describe('originView', () => {
	const ma = decodeOriginAnswer(fixture.answers[0].answer)!;
	const variant = decodeOriginAnswer(fixture.answers[2].answer)!;
	const men = decodeOriginAnswer(fixture.answers[3].answer)!;

	it('labels the kind and roles and links components with an entry', () => {
		const view = originView(ma, { written: '媽', language: 'zh' });
		expect(view.kindKey).toBe('entry.origin.kind.phonoSemanticCompound');
		expect(view.components).toEqual([
			{ char: '女', roleKey: 'entry.origin.role.semantic', gloss: 'woman', href: '/entry/12' },
			{ char: '馬', roleKey: 'entry.origin.role.phonetic', gloss: undefined, href: '/entry/13' }
		]);
		expect(view.shownFor).toBeNull();
		expect(view.otherLanguage).toBeNull();
		expect(view.license).toBe('CC BY-SA 4.0');
	});

	it('leaves links out when asked (a course card) and for a component without an entry', () => {
		expect(
			originView(ma, { written: '媽', language: 'zh' }, { links: false }).components.every((c) => c.href === null)
		).toBe(true);
		expect(originView(men, { written: '门', language: 'zh' }).components[0].href).toBeNull();
		expect(originView(men, { written: '门', language: 'zh' }).kindKey).toBe('entry.origin.kind.simplified');
	});

	it("names the variant whose origin stands in, and another language's entry", () => {
		expect(originView(variant, { written: '妈', language: 'zh' }).shownFor).toBe('媽');
		expect(originView(ma, { written: '媽', language: 'zh-TW' }).otherLanguage).toBeNull();
		expect(originView(ma, { written: '媽', language: 'ja' }).otherLanguage).toBe('zh');
	});
});

describe('mayHaveOrigin', () => {
	it('is one Han character', () => {
		expect(mayHaveOrigin('媽')).toBe(true);
		expect(mayHaveOrigin('𠮷')).toBe(true);
		expect(mayHaveOrigin('好人')).toBe(false);
		expect(mayHaveOrigin('か')).toBe(false);
		expect(mayHaveOrigin('')).toBe(false);
	});
});
