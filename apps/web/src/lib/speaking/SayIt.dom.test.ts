// Say it outside a speaking card (#136 part 2): the model is found only when the control is first opened; a word's
// clip, else a voice, else none; a sentence never asks for a clip; the panel says nothing is kept.
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { testContext, type TestContext } from '#lib/testing/context.ts';
import type { AudioClip } from '#lib/api/audio.ts';

const clip: AudioClip = { url: '/api/audio/clips/1', attribution: 'Pack', license: 'CC BY 4.0' } as AudioClip;

vi.mock('#lib/api/audio.ts', () => ({ getEntryAudio: vi.fn(async () => ({ terms: [], syllables: null })) }));
vi.mock('#lib/api/pitch.ts', () => ({ getEntryPitch: vi.fn(async () => []) }));
vi.mock('#lib/audio/button.ts', async (orig) => ({ ...(await orig<object>()), activate: vi.fn(async () => undefined) }));
vi.mock('#lib/features/flashcards/cards/listening.ts', async (orig) => ({ ...(await orig<object>()), voiceReady: vi.fn(async () => true) }));

import SayIt from './SayIt.svelte';
import { getEntryAudio } from '#lib/api/audio.ts';
import { getEntryPitch } from '#lib/api/pitch.ts';
import { activate } from '#lib/audio/button.ts';
import { voiceReady } from '#lib/features/flashcards/cards/listening.ts';

let ctx: TestContext;
beforeEach(() => {
	vi.clearAllMocks();
	ctx = testContext();
});
afterEach(cleanup);

const sayIt = () => screen.getByRole('button', { name: 'Say it' });

describe('SayIt (#136 part 2)', () => {
	it('asks for nothing until pressed, then opens the recorder with the word\'s clip as the model', async () => {
		vi.mocked(getEntryAudio).mockResolvedValueOnce({ terms: [clip], syllables: null } as never);
		render(SayIt, { props: { text: '故乡', language: 'zh', readings: [{ type: 'pinyin', value: 'gù xiāng' }], entryId: 7 }, context: ctx.context });
		expect(getEntryAudio).not.toHaveBeenCalled();
		expect(screen.queryByRole('group', { name: 'Say it and compare' })).toBeNull();
		await fireEvent.click(sayIt());
		await screen.findByRole('group', { name: 'Say it and compare' });
		expect(getEntryAudio).toHaveBeenCalledTimes(1);
		expect(sayIt().getAttribute('aria-expanded')).toBe('true');
		// A clip needs no voice check; the model plays through the session's player.
		expect(voiceReady).not.toHaveBeenCalled();
		await fireEvent.click(screen.getByRole('button', { name: 'Play the model' }));
		expect(activate).toHaveBeenCalledWith(ctx.session.player, expect.objectContaining({ clips: [clip], speakText: '故乡' }), 'zh');
		expect(screen.getByText('Your recording stays on this device and is gone when you close this.')).not.toBeNull();
	});

	it('a sentence never asks for a clip or accents: the voice is the model', async () => {
		render(SayIt, { props: { text: '我吃了早饭。', language: 'zh' }, context: ctx.context });
		await fireEvent.click(sayIt());
		await screen.findByRole('group', { name: 'Say it and compare' });
		expect(getEntryAudio).not.toHaveBeenCalled();
		expect(getEntryPitch).not.toHaveBeenCalled();
		expect(voiceReady).toHaveBeenCalledWith('zh');
		expect((screen.getByRole('button', { name: 'Play the model' }) as HTMLButtonElement).disabled).toBe(false);
		await fireEvent.click(screen.getByRole('button', { name: 'Play the model' }));
		expect(activate).toHaveBeenCalledWith(ctx.session.player, expect.objectContaining({ clips: [], speakText: '我吃了早饭。' }), 'zh');
	});

	it('without a clip or a voice still opens the recorder and says there is no model', async () => {
		vi.mocked(voiceReady).mockResolvedValueOnce(false);
		render(SayIt, { props: { text: '我吃了早饭。', language: 'zh' }, context: ctx.context });
		await fireEvent.click(sayIt());
		await waitFor(() =>
			expect(screen.getByTestId('speak-no-model').textContent).toBe('There’s no model to listen to on this device. Say it as you read it.')
		);
		expect((screen.getByRole('button', { name: 'Play the model' }) as HTMLButtonElement).disabled).toBe(true);
		expect(screen.getByRole('button', { name: 'Record' })).not.toBeNull();
	});

	it('a Japanese word asks for its pitch accents when opened', async () => {
		render(SayIt, { props: { text: '水', language: 'ja', readings: [{ type: 'kana', value: 'みず' }], entryId: 9 }, context: ctx.context });
		await fireEvent.click(sayIt());
		await screen.findByRole('group', { name: 'Say it and compare' });
		expect(getEntryPitch).toHaveBeenCalledWith(9);
	});

	it('is told apart in a list by what it says', () => {
		render(SayIt, { props: { text: '我吃了早饭。', language: 'zh', describedBy: 'ex-1' }, context: ctx.context });
		expect(sayIt().getAttribute('aria-describedby')).toBe('ex-1');
	});

	it('closes again, and a second open asks for nothing more', async () => {
		vi.mocked(getEntryAudio).mockResolvedValue({ terms: [], syllables: null } as never);
		render(SayIt, { props: { text: '故乡', language: 'zh', entryId: 7 }, context: ctx.context });
		await fireEvent.click(sayIt());
		await screen.findByRole('group', { name: 'Say it and compare' });
		await fireEvent.click(sayIt());
		expect(screen.queryByRole('group', { name: 'Say it and compare' })).toBeNull();
		await fireEvent.click(sayIt());
		await screen.findByRole('group', { name: 'Say it and compare' });
		expect(getEntryAudio).toHaveBeenCalledTimes(1);
	});
});
