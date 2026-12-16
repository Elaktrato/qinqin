// Say it outside a speaking card (#136 part 2): the model is found only when the control is first opened; a word's
// clip, else a voice, else none; a sentence never asks for a clip; the panel says nothing is kept.
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { testContext, type TestContext } from '#lib/testing/context.ts';
import type { AudioClip } from '#lib/api/audio.ts';

const clip: AudioClip = { url: '/api/audio/clips/1', attribution: 'Pack', license: 'CC BY 4.0' } as AudioClip;

vi.mock('#lib/api/audio.ts', () => ({ getEntryAudio: vi.fn(async () => ({ terms: [], syllables: null })) }));
vi.mock('#lib/api/pitch.ts', () => ({ getEntryPitch: vi.fn(async () => []) }));
vi.mock('#lib/audio/button.ts', async (orig) => ({
	...(await orig<object>()),
	activate: vi.fn(async () => undefined)
}));
vi.mock('#lib/features/flashcards/cards/listening.ts', async (orig) => ({
	...(await orig<object>()),
	voiceReady: vi.fn(async () => true)
}));

import SayIt from './SayIt.svelte';
import { getEntryAudio } from '#lib/api/audio.ts';
import { getEntryPitch } from '#lib/api/pitch.ts';
import { activate } from '#lib/audio/button.ts';
import { voiceReady } from '#lib/features/flashcards/cards/listening.ts';

let ctx: TestContext;
beforeEach(() => {
	vi.clearAllMocks();
	// Opening asks the server whether it speaks the language (GET /api/speech): here it offers no natural voice.
	ctx = testContext({ routes: { 'GET /api/speech': { enabled: false } } });
});
afterEach(cleanup);

const sayIt = () => screen.getByRole('button', { name: 'Say it' });

describe('SayIt (#136 part 2)', () => {
	it("asks for nothing until pressed, then opens the recorder with the word's clip as the model", async () => {
		vi.mocked(getEntryAudio).mockResolvedValueOnce({ terms: [clip], syllables: null } as never);
		render(SayIt, {
			props: { text: '故乡', language: 'zh', readings: [{ type: 'pinyin', value: 'gù xiāng' }], entryId: 7 },
			context: ctx.context
		});
		expect(getEntryAudio).not.toHaveBeenCalled();
		expect(screen.queryByRole('group', { name: 'Say it and compare' })).toBeNull();
		await fireEvent.click(sayIt());
		await screen.findByRole('group', { name: 'Say it and compare' });
		expect(getEntryAudio).toHaveBeenCalledTimes(1);
		expect(sayIt().getAttribute('aria-expanded')).toBe('true');
		// A clip needs no voice check; the model plays through the session's player.
		expect(voiceReady).not.toHaveBeenCalled();
		await fireEvent.click(screen.getByRole('button', { name: 'Play the model' }));
		expect(activate).toHaveBeenCalledWith(
			ctx.session.player,
			expect.objectContaining({ clips: [clip], speakText: '故乡' }),
			'zh'
		);
		expect(
			screen.getByText(
				'Your recording stays on this device unless you check whether it was understood, and is gone when you close this.'
			)
		).not.toBeNull();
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
		expect(activate).toHaveBeenCalledWith(
			ctx.session.player,
			expect.objectContaining({ clips: [], speakText: '我吃了早饭。' }),
			'zh'
		);
	});

	it('without a clip or a voice still opens the recorder and says there is no model', async () => {
		vi.mocked(voiceReady).mockResolvedValueOnce(false);
		render(SayIt, { props: { text: '我吃了早饭。', language: 'zh' }, context: ctx.context });
		await fireEvent.click(sayIt());
		await waitFor(() =>
			expect(screen.getByTestId('speak-no-model').textContent).toBe(
				'There’s no model to listen to on this device. Say it as you read it.'
			)
		);
		expect((screen.getByRole('button', { name: 'Play the model' }) as HTMLButtonElement).disabled).toBe(true);
		expect(screen.getByRole('button', { name: 'Record' })).not.toBeNull();
	});

	it('a Japanese word asks for its pitch accents when opened', async () => {
		render(SayIt, {
			props: { text: '水', language: 'ja', readings: [{ type: 'kana', value: 'みず' }], entryId: 9 },
			context: ctx.context
		});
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

	// The entry page's Say it: no clip and no device voice, and the session has not asked GET /api/speech yet. Opening
	// asks it, so the server's natural voice is the model (Play the model, and the model's wave: modelSource.ts).
	const speaks = (lang: string) => ({
		enabled: true,
		languages: [
			{
				lang,
				voices: ['female', 'male'],
				pack: { id: `kokoro-${lang}`, version: '1', licence: 'Apache-2.0', attribution: 'Kokoro' }
			}
		],
		maxTextRunes: 200
	});

	it('the natural voice is the model once the server says it speaks the language, asked when opened', async () => {
		const status = vi.fn(() => speaks('ja'));
		ctx = testContext({ routes: { 'GET /api/speech': status } });
		vi.mocked(voiceReady).mockResolvedValueOnce(false);
		render(SayIt, {
			props: { text: '水', language: 'ja', readings: [{ type: 'kana', value: 'みず' }], entryId: 9 },
			context: ctx.context
		});
		expect(ctx.session.naturalVoice.status).toBeNull();
		expect(status).not.toHaveBeenCalled();
		await fireEvent.click(sayIt());
		await screen.findByRole('group', { name: 'Say it and compare' });
		expect(status).toHaveBeenCalledTimes(1);
		expect(screen.queryByTestId('speak-no-model')).toBeNull();
		const play = screen.getByRole('button', { name: 'Play the model' }) as HTMLButtonElement;
		expect(play.disabled).toBe(false);
		await fireEvent.click(play);
		expect(activate).toHaveBeenCalledWith(
			ctx.session.player,
			expect.objectContaining({ clips: [], speakText: 'みず', natural: true }),
			'ja'
		);
	});

	it('a language the server does not speak: no natural voice, and without a device voice no model', async () => {
		ctx = testContext({ routes: { 'GET /api/speech': speaks('zh') } });
		vi.mocked(voiceReady).mockResolvedValueOnce(false);
		render(SayIt, {
			props: { text: '水', language: 'ja', readings: [{ type: 'kana', value: 'みず' }], entryId: 9 },
			context: ctx.context
		});
		await fireEvent.click(sayIt());
		await waitFor(() => expect(screen.getByTestId('speak-no-model')).not.toBeNull());
		expect(ctx.session.naturalVoice.status?.enabled).toBe(true);
		expect((screen.getByRole('button', { name: 'Play the model' }) as HTMLButtonElement).disabled).toBe(true);
	});
});
