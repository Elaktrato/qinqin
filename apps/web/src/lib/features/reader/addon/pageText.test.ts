import { describe, expect, it } from 'vitest';
import { cutSentence } from './pageText';

// The sentence the content script hands the frame (#58): the reader's sentence rule over the text of the block the
// hovered character is in, nothing more.
const runs = (...texts: string[]) => texts.map((text) => ({ text }));

describe('cutSentence', () => {
	it('cuts the hovered sentence and the offset in it', () => {
		expect(cutSentence(runs('我喜欢猫。你喜欢狗吗？'), 0, 8)).toEqual({
			sentence: '你喜欢狗吗？',
			offset: 3,
			start: 5
		});
	});
	it('reads across text nodes (a link or emphasis inside the sentence)', () => {
		expect(cutSentence(runs('昨日は', '東京', 'に行きました。次の文。'), 1, 1)).toEqual({
			sentence: '昨日は東京に行きました。',
			offset: 4,
			start: 0
		});
		expect(cutSentence(runs('昨日は', '東京', 'に行きました。次の文。'), 2, 8)).toEqual({
			sentence: '次の文。',
			offset: 1,
			start: 12
		});
	});
	it('counts code points (a character outside the BMP is one)', () => {
		expect(cutSentence(runs('𠮷野家で食べた。'), 0, 2)).toEqual({
			sentence: '𠮷野家で食べた。',
			offset: 1,
			start: 0
		});
	});
	it('leaves white space at the ends out', () => {
		expect(cutSentence(runs('\n    これはペンです。\n  '), 0, 7)).toEqual({
			sentence: 'これはペンです。',
			offset: 2,
			start: 5
		});
	});
	it('looks nothing up on punctuation, white space or digits', () => {
		expect(cutSentence(runs('猫。'), 0, 1)).toBeNull();
		expect(cutSentence(runs('猫 です'), 0, 1)).toBeNull();
		expect(cutSentence(runs('2026年'), 0, 0)).toBeNull();
	});
	it('cuts around a Latin letter: the page does not know the language, the frame checks it', () => {
		expect(cutSentence(runs('Der Hund schläft. Die Katze nicht.'), 0, 5)).toEqual({
			sentence: 'Der Hund schläft.',
			offset: 5,
			start: 0
		});
	});
	it('is null outside the runs', () => {
		expect(cutSentence(runs('猫'), 0, 1)).toBeNull();
		expect(cutSentence(runs('猫'), 3, 0)).toBeNull();
		expect(cutSentence([], 0, 0)).toBeNull();
	});
	it('keeps a long sentence to the reader’s window around the word', () => {
		const long = '猫'.repeat(500);
		const cut = cutSentence(runs(long), 0, 250);
		expect(cut).not.toBeNull();
		expect(Array.from(cut!.sentence)).toHaveLength(200);
		expect(cut!.start + cut!.offset).toBe(250);
	});
});
