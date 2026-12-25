// Explain this sentence's state: the explanation language comes from the workspace's journal settings, a saved
// answer is asked for first and Ask again asks anew, an answer to an older request is dropped, a failure says why.
import { describe, expect, it, vi } from 'vitest';
import type { SentenceExplanation } from '#lib/api/explain.ts';
import { SentenceExplainer } from './sentenceExplainer.svelte';

const answer = (over: Partial<SentenceExplanation> = {}): SentenceExplanation => ({
	translation: 'I drink water.',
	words: [{ text: '水', reading: 'みず', meaning: 'water', role: 'object' }],
	grammar: [],
	provider: 'anthropic',
	model: 'm',
	createdAt: '2026-12-25T10:00:00Z',
	saved: false,
	...over
});

function make(ask = vi.fn(async () => answer()), ws: number | null = 4) {
	const settings = vi.fn(async () => ({ guidance: '', explanationLanguage: 'de' }));
	const ex = new SentenceExplainer({
		language: () => 'ja',
		textLang: () => 'ja',
		workspaceId: () => ws,
		ask,
		settings
	});
	return { ex, ask, settings };
}

describe('SentenceExplainer', () => {
	it('asks in the journal explanation language, then again on request', async () => {
		const { ex, ask, settings } = make();
		ex.open('  私は\n水を飲みます。 ');
		expect(ex.sentence).toBe('私は 水を飲みます。');
		expect(ex.textLang).toBe('ja');
		expect(ex.busy).toBe(true);
		await vi.waitFor(() => expect(ex.answer?.translation).toBe('I drink water.'));
		expect(ex.busy).toBe(false);
		expect(settings).toHaveBeenCalledWith(4);
		expect(ask).toHaveBeenLastCalledWith('ja', '私は 水を飲みます。', 'de', false);
		ex.again();
		await vi.waitFor(() => expect(ask).toHaveBeenLastCalledWith('ja', '私は 水を飲みます。', 'de', true));
		// The old answer stays up while the new one is written.
		expect(ex.answer).not.toBeNull();
	});

	it('is English without a workspace, and an empty sentence opens nothing', async () => {
		const { ex, ask, settings } = make(undefined, null);
		ex.open('   ');
		expect(ex.sentence).toBeNull();
		ex.open('水。');
		await vi.waitFor(() => expect(ask).toHaveBeenCalledWith('ja', '水。', 'en', false));
		expect(settings).not.toHaveBeenCalled();
	});

	it('drops an answer that arrives after closing, and says why one failed', async () => {
		let resolve: (a: SentenceExplanation) => void = () => {};
		const slow = vi.fn(() => new Promise<SentenceExplanation>((r) => (resolve = r)));
		const { ex } = make(slow);
		ex.open('水。');
		await vi.waitFor(() => expect(slow).toHaveBeenCalled());
		ex.close();
		resolve(answer());
		await Promise.resolve();
		expect(ex.answer).toBeNull();
		expect(ex.busy).toBe(false);

		const failing = make(vi.fn(async () => Promise.reject(new Error('boom'))));
		failing.ex.open('水。');
		await vi.waitFor(() => expect(failing.ex.error).toBe('Could not explain this sentence.'));
		expect(failing.ex.busy).toBe(false);
		// Try again repeats the open: the saved answer is still asked for first, nothing is spent anew.
		failing.ex.retry();
		await vi.waitFor(() => expect(failing.ask).toHaveBeenCalledTimes(2));
		expect(failing.ask).toHaveBeenLastCalledWith('ja', '水。', 'de', false);
	});

	it('is available only when the AI status says so', async () => {
		const ex = new SentenceExplainer({
			language: () => 'ja',
			workspaceId: () => null,
			status: vi.fn(async () => ({ available: true }) as never)
		});
		await ex.check();
		expect(ex.available).toBe(true);
		const off = new SentenceExplainer({
			language: () => 'ja',
			workspaceId: () => null,
			status: vi.fn(async () => Promise.reject(new Error('offline')))
		});
		await off.check();
		expect(off.available).toBe(false);
	});
});

describe('SentenceExplainer without the journal settings', () => {
	it('says it failed instead of asking in English', async () => {
		const ask = vi.fn(async () => answer());
		const ex = new SentenceExplainer({
			language: () => 'ja',
			workspaceId: () => 4,
			ask,
			settings: vi.fn(async () => Promise.reject(new Error('offline')))
		});
		ex.open('水。');
		await vi.waitFor(() => expect(ex.error).toBe('Could not explain this sentence.'));
		expect(ask).not.toHaveBeenCalled();
	});
});
