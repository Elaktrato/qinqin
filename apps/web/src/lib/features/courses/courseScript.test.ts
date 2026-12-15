import { describe, expect, it } from 'vitest';
import { romanisationView } from '#lib/languages/useRomanisation.ts';
import { convertGaps, scriptConverter, scriptVariant, testReading, type Convert } from './courseScript';
import type { Step } from './flow';

const traditional = (text: string) => text.replaceAll('学', '學').replaceAll('个', '個');

describe('convertGaps', () => {
	it('converts a gap question with its answer and choices alike, and leaves other steps', () => {
		const gap: Step = {
			kind: 'question',
			question: {
				id: 'text:1',
				type: 'text',
				word: 'k',
				prompt: '',
				answer: '学',
				choices: ['学', '个'],
				gap: { before: '我', after: '中文。', translation: null }
			}
		};
		const meaning: Step = {
			kind: 'question',
			question: { id: 'm', type: 'meaning', word: 'k', prompt: '学', answer: 'study', choices: ['study'] }
		};
		const [g, m] = convertGaps([gap, meaning], traditional);
		expect(g).toMatchObject({
			question: { answer: '學', choices: ['學', '個'], gap: { before: '我', after: '中文。', translation: null } }
		});
		expect(m).toBe(meaning);
	});
});

describe('scriptConverter', () => {
	it('names the script it converts to, for the lang attribute', async () => {
		const traditional = await scriptConverter('zh', 'traditional');
		expect(traditional('吃饭')).toBe('吃飯');
		expect(scriptVariant(traditional)).toBe('traditional');
		expect(scriptVariant(await scriptConverter('zh', 'simplified'))).toBeUndefined();
		expect(scriptVariant(await scriptConverter('ja', 'traditional'))).toBeUndefined();
	});
});

describe('testReading (#567)', () => {
	const word = { key: '星期', form: '星期', reading: 'xīng qī', taiwan: 'xīng qí', entryId: 1, gloss: null };
	const simplified: Convert = (text) => text;
	const trad: Convert = Object.assign((text: string) => text, { variant: 'traditional' as const });
	const view = (pinyin: 'always' | 'never') =>
		romanisationView(() => ({ pinyin, bopomofo: 'always', romaji: 'always' }));

	it("asks a Taiwan learner the Taiwan reading, others the dictionary's", () => {
		expect(testReading(word, 'zh', trad, view('always'))).toBe('xīng qí');
		expect(testReading(word, 'zh', simplified, view('always'))).toBe('xīng qī');
	});

	it('asks nothing when the learner hides pinyin', () => {
		expect(testReading(word, 'zh', trad, view('never'))).toBe('');
	});
});
