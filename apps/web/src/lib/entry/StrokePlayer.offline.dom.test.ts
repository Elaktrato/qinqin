import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, render, screen } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

const writer = {
	animateCharacter: vi.fn(() => Promise.resolve()),
	animateStroke: vi.fn(() => Promise.resolve()),
	loopCharacterAnimation: vi.fn(() => Promise.resolve()),
	showCharacter: vi.fn(() => Promise.resolve()),
	hideCharacter: vi.fn(() => Promise.resolve()),
	pauseAnimation: vi.fn(() => Promise.resolve())
};
vi.mock('hanzi-writer', () => ({ default: { create: vi.fn(() => writer) } }));
vi.mock('#lib/writing/strokeData.ts', () => ({ fetchStrokeData: vi.fn() }));

import { fetchStrokeData } from '#lib/writing/strokeData.ts';
import StrokePlayer from './StrokePlayer.svelte';

// The stroke player when the server cannot be reached (#455): a kept stroke file answers.

let ctx: TestContext = testContext();
const stroke = vi.fn<(char: string, lang?: string) => Promise<unknown>>();
beforeEach(() => {
	ctx = testContext();
	Object.defineProperty(ctx.session, 'offlineDictionaries', { get: () => ({ stroke }), configurable: true });
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

describe('StrokePlayer offline (#455)', () => {
	it('plays the kept stroke data when the server cannot be reached', async () => {
		vi.mocked(fetchStrokeData).mockResolvedValue({ kind: 'error' });
		stroke.mockResolvedValue({ strokes: [{}, {}, {}, {}, {}, {}] });
		render(StrokePlayer, { props: { char: '好', lang: 'zh' }, context: ctx.context });
		await screen.findByRole('button', { name: 'Play' });
		expect(stroke).toHaveBeenCalledWith('好', 'zh');
		expect(screen.getByText('好 · 0 of 6')).toBeTruthy();
	});

	it('still offers Try again when no kept file has the character', async () => {
		vi.mocked(fetchStrokeData).mockResolvedValue({ kind: 'error' });
		stroke.mockResolvedValue(null);
		render(StrokePlayer, { props: { char: '好', lang: 'zh' }, context: ctx.context });
		expect(await screen.findByRole('button', { name: 'Try again' })).toBeTruthy();
	});

	it('never asks the device when the server answers, or says the character has no data', async () => {
		vi.mocked(fetchStrokeData).mockResolvedValue({ kind: 'missing' });
		render(StrokePlayer, { props: { char: '好', lang: 'zh' }, context: ctx.context });
		await screen.findByText(/could not be loaded|no stroke/i);
		expect(stroke).not.toHaveBeenCalled();
	});
});
