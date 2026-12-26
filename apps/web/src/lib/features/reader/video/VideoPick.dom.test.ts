// Starting a new video (#470): Start watching waits for a video the browser can play and its subtitles, sends the
// subtitles with the video's name and length (never the video), and the same subtitles again open the text made
// before. The import and the file probes are mocked.
import { fireEvent, render, screen } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { ApiError } from '#lib/api/client.ts';
import type { Book } from '#lib/api/types.ts';
import { t } from '#lib/i18n/index.ts';
import { setAi, testContext } from '#lib/testing/context.ts';

vi.mock('#lib/api/library.ts', () => ({ importText: vi.fn(), listBooks: vi.fn() }));
vi.mock('./videoFile', () => ({ probeDuration: vi.fn(), sha256Hex: vi.fn() }));
vi.mock('#lib/speaking/hearing.ts', () => ({ getHearing: vi.fn() }));

import { importText, listBooks } from '#lib/api/library.ts';
import { probeDuration, sha256Hex } from './videoFile';
import { getHearing } from '#lib/speaking/hearing.ts';
import VideoPick from './VideoPick.svelte';

const book = { id: 9, source: 'video', sourceId: 'abc', title: 'ep1' } as Book;

afterEach(() => vi.resetAllMocks());

function show(ai = true) {
	const onstart = vi.fn();
	const ctx = testContext();
	setAi(ctx.session, ai);
	render(VideoPick, { props: { workspaceId: 3, language: 'zh', onstart }, context: ctx.context });
	const [videoInput, subsInput] = [...document.querySelectorAll('input[type="file"]')] as HTMLInputElement[];
	return { onstart, videoInput, subsInput };
}

async function choose(input: HTMLInputElement, file: File): Promise<void> {
	Object.defineProperty(input, 'files', { value: [file], configurable: true });
	await fireEvent.change(input);
}

const start = () => screen.getByRole('button', { name: t('reader.video.start') });

describe('VideoPick', () => {
	it('says the video stays on the device before anything is chosen', () => {
		show();
		expect(screen.getByRole('note').textContent).toBe(t('reader.video.privacy'));
		expect(start().hasAttribute('disabled')).toBe(true);
		expect(screen.getByText(t('reader.video.needVideo'))).toBeTruthy();
	});

	it('refuses a video the browser cannot play', async () => {
		vi.mocked(probeDuration).mockResolvedValue(Number.NaN);
		const { videoInput } = show();
		await choose(videoInput, new File(['x'], 'ep1.mkv'));
		expect(await screen.findByText(t('reader.video.unplayable'))).toBeTruthy();
		expect(start().hasAttribute('disabled')).toBe(true);
	});

	it('sends the subtitles with the name and length of the video, then starts', async () => {
		vi.mocked(probeDuration).mockResolvedValue(8);
		vi.mocked(importText).mockResolvedValue(book);
		const { videoInput, subsInput, onstart } = show();
		const video = new File(['v'], 'ep1.webm');
		await choose(videoInput, video);
		await choose(subsInput, new File(['1\n'], 'ep1.srt'));
		expect(await screen.findByText('ep1.webm · 0:08')).toBeTruthy();
		await fireEvent.click(start());
		await vi.waitFor(() => expect(onstart).toHaveBeenCalledOnce());
		expect(onstart).toHaveBeenCalledWith(book, video, 8000);
		const input = vi.mocked(importText).mock.calls[0][0];
		expect(input).toMatchObject({ kind: 'file', workspaceId: 3, video: { name: 'ep1.webm', durationMs: 8000 } });
		expect(input.file?.name).toBe('ep1.srt');
	});

	it('opens the video text made before from the same subtitles', async () => {
		vi.mocked(probeDuration).mockResolvedValue(8);
		vi.mocked(importText).mockRejectedValue(new ApiError(409, '{"error":"book_exists"}'));
		vi.mocked(sha256Hex).mockResolvedValue('abc');
		vi.mocked(listBooks).mockResolvedValue([{ ...book, id: 2, source: 'subtitles' }, book]);
		const { videoInput, subsInput, onstart } = show();
		await choose(videoInput, new File(['v'], 'ep1.webm'));
		await choose(subsInput, new File(['1\n'], 'ep1.srt'));
		await screen.findByText('ep1.webm · 0:08');
		await fireEvent.click(start());
		await vi.waitFor(() => expect(onstart).toHaveBeenCalledOnce());
		expect(onstart.mock.calls[0][0]).toBe(book);
	});

	it('takes an audio file, and writes the subtitles instead of a file when asked', async () => {
		vi.mocked(probeDuration).mockResolvedValue(8);
		vi.mocked(listBooks).mockResolvedValue([]);
		vi.mocked(getHearing).mockResolvedValue({
			available: true,
			reason: '',
			provider: 'openai',
			providerName: 'OpenAI',
			model: 'gpt-transcribe',
			source: 'own'
		});
		const { videoInput } = show();
		expect(videoInput.accept).toBe('video/*,audio/*');
		await choose(videoInput, new File(['a'], 'ep1.mp3', { type: 'audio/mpeg' }));
		await fireEvent.click(screen.getByRole('radio', { name: t('reader.video.auto.write') }));
		expect(document.querySelectorAll('input[type="file"]')).toHaveLength(1);
		expect(
			await screen.findByText(t('reader.video.auto.sends', { provider: 'OpenAI', model: 'gpt-transcribe' }))
		).toBeTruthy();
		expect(screen.getByRole('button', { name: t('reader.video.auto.start') })).toBeTruthy();
	});

	it('offers only a subtitle file without an AI key: no Write them automatically', () => {
		show(false);
		expect(screen.queryByRole('radio', { name: t('reader.video.auto.write') })).toBeNull();
		expect(document.querySelectorAll('input[type="file"]')).toHaveLength(2);
	});
});
