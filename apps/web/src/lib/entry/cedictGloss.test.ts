import { describe, expect, it } from 'vitest';
import { measureNote, plainCedict, shownGloss } from './cedictGloss';

describe('cedictGloss', () => {
	it('shows a reference as its simplified word', () => {
		expect(plainCedict('variant of 雞|鸡[ji1]')).toBe('variant of 鸡');
		expect(plainCedict('see 本[ben3]')).toBe('see 本');
		expect(plainCedict('abbr. for 超級市場|超级市场[chao1 ji2 shi4 chang3]')).toBe('abbr. for 超级市场');
	});
	it('leaves text without references alone', () => {
		expect(plainCedict('to work; a job [informal]')).toBe('to work; a job [informal]');
		expect(plainCedict('(Tw) rental car')).toBe('(Tw) rental car');
	});
	it('reads a measure-word note', () => {
		expect(measureNote('CL:個|个[ge4],份[fen4],項|项[xiang4]')).toEqual(['个', '份', '项']);
		expect(measureNote('CL:本[ben3]')).toEqual(['本']);
		expect(measureNote('a cat')).toBeNull();
	});
	it('drops an inline measure-word note from a gloss', () => {
		expect(shownGloss('duck (CL:隻|只[zhi1])')).toBe('duck');
	});
});
