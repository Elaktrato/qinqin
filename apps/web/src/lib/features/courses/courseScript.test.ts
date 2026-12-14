import { describe, expect, it } from 'vitest';
import { convertGaps, scriptConverter, scriptVariant } from './courseScript';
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
