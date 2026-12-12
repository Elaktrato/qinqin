import { describe, expect, it } from 'vitest';

import fixture from '../../../../../../../docs/contracts/cards/speaking.json';
import { speakingAdvice, speakingFeedback, speakingPinyin, type TakeOutcome } from './speaking';

// docs/contracts/cards/speaking.json: what a take is compared with and judged on, and the line of advice (#136).
describe('speaking cards (docs/contracts/cards/speaking.json)', () => {
	for (const c of fixture.feedback) {
		it(`feedback: ${c.name}`, () => {
			const got = speakingFeedback({
				language: c.language,
				model: c.model as 'clip' | 'voice' | 'none',
				readings: c.readings,
				accents: c.accents,
				...('voiceAudio' in c ? { voiceAudio: c.voiceAudio as boolean } : {})
			});
			expect(got).toEqual(c.expect);
		});
	}

	for (const c of fixture.advice) {
		it(`advice: ${c.name}`, () => {
			expect(speakingAdvice(c.take as TakeOutcome | null)).toEqual(c.expect);
		});
	}

	it('the pinyin the tones are judged against is the first clean toned reading', () => {
		expect(
			speakingPinyin([
				{ type: 'pinyin', value: 'zhong1' },
				{ type: 'pinyin', value: 'zhōng' }
			])
		).toBe('zhōng');
		expect(speakingPinyin([{ type: 'kana', value: 'はし' }])).toBeNull();
	});
});
