import { describe, expect, it } from 'vitest';
import { pinyinOf, taiwanFirst, voiceLangOf } from './taiwan';

const both = { pinyin: 'always', bopomofo: 'always' } as const;
const pinyinOnly = { pinyin: 'always', bopomofo: 'never' } as const;
const bopomofoOnly = { pinyin: 'never', bopomofo: 'always' } as const;

describe("Taiwan's Mandarin in the course (#567, #568)", () => {
	it('is for a Chinese learner of traditional characters or of bopomofo alone', () => {
		expect(taiwanFirst('zh', 'traditional', pinyinOnly)).toBe(true);
		expect(taiwanFirst('zh', undefined, bopomofoOnly)).toBe(true);
		expect(taiwanFirst('zh', undefined, both)).toBe(false);
		expect(taiwanFirst('zh', undefined, pinyinOnly)).toBe(false);
		expect(taiwanFirst('ja', 'traditional', bopomofoOnly)).toBe(false);
	});

	it("shows a line's Taiwan reading where it has one", () => {
		expect(pinyinOf({ reading: 'xīngqī', taiwan: 'xīngqí' }, true)).toBe('xīngqí');
		expect(pinyinOf({ reading: 'xīngqī', taiwan: 'xīngqí' }, false)).toBe('xīngqī');
		expect(pinyinOf({ reading: 'jīntiān', taiwan: '' }, true)).toBe('jīntiān');
		expect(pinyinOf({ reading: 'rén' }, true)).toBe('rén');
	});

	it('speaks Chinese with a Taiwan voice', () => {
		expect(voiceLangOf('zh', true)).toBe('zh-TW');
		expect(voiceLangOf('zh', false)).toBe('zh');
		expect(voiceLangOf('ja', true)).toBe('ja');
	});
});
