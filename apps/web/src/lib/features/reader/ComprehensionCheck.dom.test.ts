import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('#lib/api/comprehension.ts', () => ({ askQuestions: vi.fn(), judgeAnswer: vi.fn() }));
vi.mock('#lib/features/journal/store.ts', () => ({ getJournalSettings: vi.fn() }));
vi.mock('#lib/api/ai.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/api/ai.ts')>()),
	getAiStatus: vi.fn()
}));

import { getAiStatus } from '#lib/api/ai.ts';
import { askQuestions, judgeAnswer } from '#lib/api/comprehension.ts';
import { getJournalSettings } from '#lib/features/journal/store.ts';
import ComprehensionCheck from './ComprehensionCheck.svelte';

const passage = '他昨天去了北京。他很高兴。';
let ctx: TestContext = testContext();
beforeEach(() => {
	ctx = testContext();
	vi.mocked(getAiStatus).mockResolvedValue({ available: true } as never);
	vi.mocked(getJournalSettings).mockResolvedValue({ guidance: '', explanationLanguage: 'en' });
	vi.mocked(askQuestions).mockResolvedValue({
		provider: 'openai',
		model: 'gpt-x',
		questions: [
			{
				kind: 'choice',
				question: '他去哪儿了？',
				translation: 'Where did he go?',
				options: ['北京', '上海'],
				correct: 0,
				answer: '',
				quote: '他昨天去了北京。'
			},
			{
				kind: 'short',
				question: '他高兴吗？',
				translation: 'Was he happy?',
				options: [],
				correct: null,
				answer: '很高兴',
				quote: '他很高兴。'
			}
		]
	});
	vi.mocked(judgeAnswer).mockResolvedValue({ correct: true, explanation: 'He was very happy.', quote: '他很高兴。' });
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

const show = (workspaceId: number | null = 7) =>
	render(ComprehensionCheck, {
		props: { language: 'zh', text: passage, textLang: 'zh', workspaceId },
		context: ctx.context
	});

describe('ComprehensionCheck (#235)', () => {
	it('asks about the chapter, grades a choice on the device and a short answer by the AI', async () => {
		show();
		await fireEvent.click(await screen.findByRole('button', { name: 'Check my understanding' }));
		expect(askQuestions).toHaveBeenCalledWith('zh', 'beginner', passage, 'en');
		expect(await screen.findByText('他去哪儿了？')).toBeTruthy();
		expect(screen.getByText(/gpt-x · openai/)).toBeTruthy();

		await fireEvent.click(screen.getAllByRole('button', { name: 'Show translation' })[0]);
		expect(screen.getByText('Where did he go?').getAttribute('lang')).toBe('en');

		await fireEvent.click(screen.getByRole('button', { name: '上海' }));
		expect(screen.getByText('Not quite: the answer is “北京”.')).toBeTruthy();
		expect(judgeAnswer).not.toHaveBeenCalled();

		await fireEvent.input(screen.getByLabelText('Your answer'), { target: { value: '很高兴' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Check' }));
		expect(judgeAnswer).toHaveBeenCalledWith(
			'zh',
			passage,
			expect.objectContaining({ answer: '很高兴' }),
			'很高兴',
			'en'
		);
		expect(await screen.findByText(/He was very happy\./)).toBeTruthy();
		expect(screen.getByText('1 of 2 right')).toBeTruthy();
	});

	it('asks for the translations and the verdict in the journal explanation language of the workspace', async () => {
		vi.mocked(getJournalSettings).mockResolvedValue({ guidance: '', explanationLanguage: 'de' });
		show();
		await fireEvent.click(await screen.findByRole('button', { name: 'Check my understanding' }));
		expect(getJournalSettings).toHaveBeenCalledWith(7);
		expect(askQuestions).toHaveBeenCalledWith('zh', 'beginner', passage, 'de');
		await fireEvent.click((await screen.findAllByRole('button', { name: 'Show translation' }))[0]);
		expect(screen.getByText('Where did he go?').getAttribute('lang')).toBe('de');
	});

	it('asks in English without a workspace', async () => {
		show(null);
		await fireEvent.click(await screen.findByRole('button', { name: 'Check my understanding' }));
		expect(getJournalSettings).not.toHaveBeenCalled();
		expect(askQuestions).toHaveBeenCalledWith('zh', 'beginner', passage, 'en');
	});

	it("stays hidden while the learner's AI switch is off, even with a usable key", async () => {
		ctx.session.features.set({ list: [{ id: 'ai', enabled: false }], status: 'ready' });
		show();
		await Promise.resolve();
		await Promise.resolve();
		expect(screen.queryByRole('button', { name: 'Check my understanding' })).toBeNull();
	});

	it('stays hidden without a usable AI key', async () => {
		vi.mocked(getAiStatus).mockResolvedValue({ available: false } as never);
		show();
		await Promise.resolve();
		await Promise.resolve();
		expect(screen.queryByRole('button', { name: 'Check my understanding' })).toBeNull();
	});
});
