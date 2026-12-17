// Automatic subtitles on the new-video page: the provider is named before anything is sent, the file's sound goes in
// pieces and the written lines are handed on as a WebVTT file; a failure keeps what was written and Go on continues;
// a file that got its subtitles before opens that text. The decoder, the hearing check and the routes are mocked.
import { fireEvent, render, screen } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { apiErrorText } from '#lib/api/apiErrors.ts';
import { ApiError } from '#lib/api/client.ts';
import type { Book } from '#lib/api/types.ts';
import { t } from '#lib/i18n/index.ts';
import { testContext } from '#lib/testing/context.ts';

vi.mock('#lib/api/library.ts', () => ({ listBooks: vi.fn() }));
vi.mock('#lib/api/subtitlePieces.ts', () => ({ writeDownPiece: vi.fn() }));
vi.mock('#lib/speaking/hearing.ts', () => ({ getHearing: vi.fn() }));
vi.mock('./autoDecode', async (original) => ({
	...(await original<typeof import('./autoDecode')>()),
	browserDecode: vi.fn()
}));

import { listBooks } from '#lib/api/library.ts';
import { writeDownPiece } from '#lib/api/subtitlePieces.ts';
import { getHearing } from '#lib/speaking/hearing.ts';
import { browserDecode } from './autoDecode';
import { PIECE_RATE } from './autoPieces';
import AutoSubtitles from './AutoSubtitles.svelte';

const caps = {
	available: true,
	reason: '',
	provider: 'openai',
	providerName: 'OpenAI',
	model: 'gpt-transcribe',
	source: 'own'
};
const piece = { text: '你好。', provider: 'openai', providerName: 'OpenAI', model: 'gpt-transcribe', source: 'own' };

/** A minute of talk: 4 s of tone, 700 ms of near silence. */
function minute(): Float32Array {
	const out = new Float32Array(60 * PIECE_RATE);
	for (let i = 0; i < out.length; i++)
		out[i] =
			(i / PIECE_RATE) % 4.7 < 4 ? 0.3 * Math.sin((2 * Math.PI * 200 * i) / PIECE_RATE) : 0.0005 * Math.sin(i);
	return out;
}

afterEach(() => vi.resetAllMocks());

function show(video: File | null, length: number | null) {
	const open = vi.fn(async () => {});
	render(AutoSubtitles, {
		props: { workspaceId: 3, language: 'zh', video, length, open },
		context: testContext().context
	});
	return { open };
}

const write = () => screen.getByRole('button', { name: t('reader.video.auto.start') });

describe('AutoSubtitles', () => {
	it('names the provider and what is sent before anything is', async () => {
		vi.mocked(getHearing).mockResolvedValue(caps);
		vi.mocked(listBooks).mockResolvedValue([]);
		show(new File(['x'], 'ep1.mp3', { type: 'audio/mpeg' }), 60_000);
		expect(
			await screen.findByText(t('reader.video.auto.sends', { provider: 'OpenAI', model: 'gpt-transcribe' }))
		).toBeTruthy();
		expect(write().hasAttribute('disabled')).toBe(false);
		expect(writeDownPiece).not.toHaveBeenCalled();
	});

	it('says why it cannot write: no provider that hears, or a file that is too long', async () => {
		vi.mocked(getHearing).mockResolvedValue({ ...caps, available: false, reason: 'no_hearing' });
		vi.mocked(listBooks).mockResolvedValue([]);
		show(new File(['x'], 'ep1.mp3'), 60_000);
		expect(await screen.findByText(apiErrorText('no_hearing'))).toBeTruthy();
		expect(write().hasAttribute('disabled')).toBe(true);
	});

	it('refuses another file over an hour', async () => {
		vi.mocked(getHearing).mockResolvedValue(caps);
		vi.mocked(listBooks).mockResolvedValue([]);
		show(new File(['x'], 'ep1.m4a', { type: 'audio/mp4' }), 61 * 60_000);
		expect(await screen.findByText(t('reader.video.auto.tooLong'))).toBeTruthy();
		expect(write().hasAttribute('disabled')).toBe(true);
	});

	it('writes the subtitles piece by piece and hands them on as WebVTT', async () => {
		vi.mocked(getHearing).mockResolvedValue(caps);
		vi.mocked(listBooks).mockResolvedValue([]);
		vi.mocked(browserDecode).mockResolvedValue([minute()]);
		vi.mocked(writeDownPiece).mockResolvedValue(piece);
		const { open } = show(new File(['x'], 'ep1.m4a', { type: 'audio/mp4' }), 60_000);
		await screen.findByText(t('reader.video.auto.sends', { provider: 'OpenAI', model: 'gpt-transcribe' }));
		await fireEvent.click(write());
		await vi.waitFor(() => expect(open).toHaveBeenCalledOnce());
		const made = (open.mock.calls[0] as unknown as [{ subtitles: File }])[0];
		expect(made.subtitles.name).toBe('ep1.vtt');
		const vtt = await made.subtitles.text();
		expect(vtt.startsWith('WEBVTT')).toBe(true);
		expect(vtt.match(/你好。/g)?.length).toBe(vi.mocked(writeDownPiece).mock.calls.length);
		expect(vi.mocked(writeDownPiece).mock.calls[0][0]).toBe(3);
	});

	it('keeps what was written when a piece is refused, and Go on continues from there', async () => {
		vi.mocked(getHearing).mockResolvedValue(caps);
		vi.mocked(listBooks).mockResolvedValue([]);
		vi.mocked(browserDecode).mockResolvedValue([minute()]);
		vi.mocked(writeDownPiece)
			.mockResolvedValueOnce(piece)
			.mockRejectedValueOnce(new ApiError(429, '{"error":"rate_limited"}'))
			.mockResolvedValue({ ...piece, text: '再见。' });
		const { open } = show(new File(['x'], 'ep1.m4a', { type: 'audio/mp4' }), 60_000);
		await screen.findByText(t('reader.video.auto.sends', { provider: 'OpenAI', model: 'gpt-transcribe' }));
		await fireEvent.click(write());
		expect(await screen.findByRole('alert')).toBeTruthy();
		expect(screen.getByRole('alert').textContent).toContain(apiErrorText('rate_limited'));
		await fireEvent.click(screen.getByRole('button', { name: t('reader.video.auto.goOn') }));
		await vi.waitFor(() => expect(open).toHaveBeenCalledOnce());
		const vtt = await (open.mock.calls[0] as unknown as [{ subtitles: File }])[0].subtitles.text();
		expect(vtt.indexOf('你好。')).toBeGreaterThan(0);
		expect(vtt.indexOf('再见。')).toBeGreaterThan(vtt.indexOf('你好。'));
	});

	it('opens the text made before for the same file without writing again', async () => {
		const book = { id: 4, source: 'video', video: { name: 'ep1.mp3', durationMs: 60_500 } } as Book;
		vi.mocked(getHearing).mockResolvedValue({ ...caps, available: false, reason: 'no_hearing' });
		vi.mocked(listBooks).mockResolvedValue([book]);
		const { open } = show(new File(['x'], 'ep1.mp3'), 60_000);
		expect(await screen.findByText(t('reader.video.auto.madeBefore'))).toBeTruthy();
		await fireEvent.click(screen.getByRole('button', { name: t('reader.video.start') }));
		await vi.waitFor(() => expect(open).toHaveBeenCalledWith({ book }));
		expect(writeDownPiece).not.toHaveBeenCalled();
	});

	it('drops a run left behind by another file without a message', async () => {
		vi.mocked(getHearing).mockResolvedValue(caps);
		vi.mocked(listBooks).mockResolvedValue([]);
		let release: (v: Float32Array[]) => void = () => {};
		vi.mocked(browserDecode).mockReturnValue(new Promise((r) => (release = r)));
		const open = vi.fn(async () => {});
		const props = {
			workspaceId: 3,
			language: 'zh',
			video: new File(['x'], 'a.m4a', { type: 'audio/mp4' }) as File | null,
			length: 60_000 as number | null,
			open
		};
		const view = render(AutoSubtitles, { props, context: testContext().context });
		await screen.findByText(t('reader.video.auto.sends', { provider: 'OpenAI', model: 'gpt-transcribe' }));
		await fireEvent.click(write());
		await screen.findByRole('button', { name: t('reader.video.auto.stop') });
		await view.rerender({ ...props, video: new File(['y'], 'b.m4a', { type: 'audio/mp4' }) });
		release([minute()]);
		expect(await screen.findByRole('button', { name: t('reader.video.auto.start') })).toBeTruthy();
		await new Promise((r) => setTimeout(r, 0));
		expect(screen.queryByRole('alert')).toBeNull();
		expect(writeDownPiece).not.toHaveBeenCalled();
		expect(open).not.toHaveBeenCalled();
	});

	it('says when a file named .mp3 is too long to read whole', async () => {
		vi.mocked(getHearing).mockResolvedValue(caps);
		vi.mocked(listBooks).mockResolvedValue([]);
		show(new File([new Uint8Array(100)], 'odd.mp3', { type: 'audio/mpeg' }), 90 * 60_000);
		await screen.findByText(t('reader.video.auto.sends', { provider: 'OpenAI', model: 'gpt-transcribe' }));
		await fireEvent.click(write());
		expect((await screen.findByRole('alert')).textContent).toBe(t('reader.video.auto.tooLong'));
		expect(browserDecode).not.toHaveBeenCalled();
	});

	it('waits for the look through the library before it may start', async () => {
		vi.mocked(getHearing).mockResolvedValue(caps);
		let answer: (books: Book[]) => void = () => {};
		vi.mocked(listBooks).mockReturnValue(new Promise((r) => (answer = r)));
		show(new File(['x'], 'ep1.m4a', { type: 'audio/mp4' }), 60_000);
		await screen.findByText(t('reader.video.auto.sends', { provider: 'OpenAI', model: 'gpt-transcribe' }));
		expect(write().hasAttribute('disabled')).toBe(true);
		answer([]);
		await vi.waitFor(() => expect(write().hasAttribute('disabled')).toBe(false));
	});

	it('tries a failed import again with the written lines, without writing them again', async () => {
		vi.mocked(getHearing).mockResolvedValue(caps);
		vi.mocked(listBooks).mockResolvedValue([]);
		vi.mocked(browserDecode).mockResolvedValue([minute()]);
		vi.mocked(writeDownPiece).mockResolvedValue(piece);
		const open = vi
			.fn<(made: { book: Book } | { subtitles: File }) => Promise<void>>()
			.mockRejectedValueOnce(new Error('offline'))
			.mockResolvedValue(undefined);
		render(AutoSubtitles, {
			props: {
				workspaceId: 3,
				language: 'zh',
				video: new File(['x'], 'ep1.m4a', { type: 'audio/mp4' }),
				length: 60_000,
				open
			},
			context: testContext().context
		});
		await screen.findByText(t('reader.video.auto.sends', { provider: 'OpenAI', model: 'gpt-transcribe' }));
		await fireEvent.click(write());
		await screen.findByRole('alert');
		const sent = vi.mocked(writeDownPiece).mock.calls.length;
		await fireEvent.click(screen.getByRole('button', { name: t('reader.video.auto.goOn') }));
		await vi.waitFor(() => expect(open).toHaveBeenCalledTimes(2));
		const files = open.mock.calls.map((c) => (c[0] as { subtitles: File }).subtitles);
		expect(files[1]).toBe(files[0]);
		expect(vi.mocked(writeDownPiece).mock.calls.length).toBe(sent);
		expect(browserDecode).toHaveBeenCalledTimes(1);
	});

	it('offers to write again from the start after no speech was found', async () => {
		vi.mocked(getHearing).mockResolvedValue(caps);
		vi.mocked(listBooks).mockResolvedValue([]);
		vi.mocked(browserDecode).mockResolvedValue([minute()]);
		vi.mocked(writeDownPiece).mockResolvedValue({ ...piece, text: '' });
		show(new File(['x'], 'ep1.m4a', { type: 'audio/mp4' }), 60_000);
		await screen.findByText(t('reader.video.auto.sends', { provider: 'OpenAI', model: 'gpt-transcribe' }));
		await fireEvent.click(write());
		expect((await screen.findByRole('alert')).textContent).toBe(t('reader.video.auto.nothing'));
		expect(write()).toBeTruthy();
	});

	it('says the file is being read, not that it cannot be played, while its length is read', async () => {
		vi.mocked(getHearing).mockResolvedValue(caps);
		vi.mocked(listBooks).mockResolvedValue([]);
		render(AutoSubtitles, {
			props: {
				workspaceId: 3,
				language: 'zh',
				video: new File(['x'], 'a.mp3'),
				length: null,
				probing: true,
				open: vi.fn()
			},
			context: testContext().context
		});
		expect(await screen.findByText(t('reader.video.auto.checking'))).toBeTruthy();
		expect(screen.queryByText(t('reader.video.unplayable'))).toBeNull();
		expect(write().hasAttribute('disabled')).toBe(true);
	});

	it('stops when asked and goes on from there', async () => {
		vi.mocked(getHearing).mockResolvedValue(caps);
		vi.mocked(listBooks).mockResolvedValue([]);
		vi.mocked(browserDecode).mockResolvedValue([minute()]);
		let pending: (v: typeof piece) => void = () => {};
		vi.mocked(writeDownPiece)
			.mockResolvedValueOnce(piece)
			.mockImplementationOnce(() => new Promise((r) => (pending = r)))
			.mockResolvedValue(piece);
		const { open } = show(new File(['x'], 'ep1.m4a', { type: 'audio/mp4' }), 60_000);
		await screen.findByText(t('reader.video.auto.sends', { provider: 'OpenAI', model: 'gpt-transcribe' }));
		await fireEvent.click(write());
		await vi.waitFor(() => expect(writeDownPiece).toHaveBeenCalledTimes(2));
		vi.mocked(writeDownPiece).mock.calls[1][2]?.addEventListener('abort', () => pending(piece));
		await fireEvent.click(screen.getByRole('button', { name: t('reader.video.auto.stop') }));
		const alert = await screen.findByRole('alert');
		expect(alert.textContent).toMatch(/0:[0-9]{2}/);
		expect(open).not.toHaveBeenCalled();
		await fireEvent.click(screen.getByRole('button', { name: t('reader.video.auto.goOn') }));
		await vi.waitFor(() => expect(open).toHaveBeenCalledOnce());
	});
});
