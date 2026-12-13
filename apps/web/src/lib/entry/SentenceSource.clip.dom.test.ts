import 'fake-indexeddb/auto';
import { IDBFactory } from 'fake-indexeddb';
import { cleanup, fireEvent, render, screen } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { SentenceSource as Source } from '#lib/api/types.ts';
import { lineClipStore } from '#lib/features/reader/video/lineClips.ts';
import { testContext, type TestContext } from '#lib/testing/context.ts';
import SentenceSource from './SentenceSource.svelte';

// A sentence saved on the video page (#554 stage 3): where this device keeps the clip of its line, the source line
// gets a small play button that plays it; where it does not (another device, cleared), nothing changes.
let ctx: TestContext;
beforeEach(() => {
	ctx = testContext({ user: { id: 3 } });
	// A fresh device for every test.
	vi.stubGlobal('indexedDB', new IDBFactory());
	// jsdom has no object URLs.
	Object.assign(URL, { createObjectURL: () => 'blob:clip', revokeObjectURL: () => undefined });
});
afterEach(() => {
	cleanup();
	vi.restoreAllMocks();
	vi.unstubAllGlobals();
});

const video: Source = {
	kind: 'book',
	bookId: 40,
	title: 'Episode 1',
	chapter: 1,
	paragraph: 2,
	start: 0,
	end: 2,
	time: 605_000
};
const keep = (user: number, bookId = 40, chapter = 1, paragraph = 2) =>
	lineClipStore({ indexedDB: indexedDB, user }).put(
		{ bookId, chapter, paragraph },
		new Blob([new Uint8Array(16)], { type: 'audio/webm' }),
		new Date()
	);

describe('the line’s clip beside a video sentence’s source (#554 stage 3)', () => {
	it('plays the clip kept on this device through the session’s player', async () => {
		await keep(3);
		const play = vi.spyOn(ctx.session.player, 'play').mockResolvedValue(true);
		render(SentenceSource, { props: { source: video, linked: false }, context: ctx.context });
		const button = await screen.findByRole('button', { name: 'Play the line from the video' });
		expect(button.getAttribute('title')).toBe('Kept on this device only');
		await fireEvent.click(button);
		expect(play).toHaveBeenCalledTimes(1);
		const [clips] = play.mock.calls[0];
		expect(clips).toHaveLength(1);
		expect(clips[0].url).toMatch(/^blob:/);
		expect(screen.getByText('From Episode 1, 10:05')).toBeTruthy();
	});

	it('shows nothing new without a clip on this device: another user’s, another line’s, or a book’s', async () => {
		await keep(4);
		await keep(3, 40, 1, 3);
		await keep(3, 41);
		render(SentenceSource, { props: { source: video }, context: ctx.context });
		await new Promise((r) => setTimeout(r, 20));
		expect(screen.queryByRole('button')).toBeNull();
		expect(screen.getByRole('link', { name: 'From Episode 1, 10:05' })).toBeTruthy();
	});

	it('never looks for a clip of a book sentence or of a removed text', async () => {
		await keep(3);
		const get = vi.spyOn(IDBObjectStore.prototype, 'get');
		const { time: _time, ...book } = video;
		render(SentenceSource, { props: { source: book }, context: ctx.context });
		render(SentenceSource, { props: { source: { ...video, bookId: null } }, context: ctx.context });
		await new Promise((r) => setTimeout(r, 20));
		expect(screen.queryByRole('button')).toBeNull();
		expect(get).not.toHaveBeenCalled();
	});
});
