// Watched time (#470): the video page passes `media`, so a playing video's time updates count as activity, as
// scrolling does in the Reader; without it they do not. The clock is the fake timers' (no wall clock).
import { flushSync } from 'svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { Book } from '#lib/api/types.ts';
import type { Session } from '#lib/context/session.svelte.ts';
import { trackReadingTime } from './readingTime.svelte';

const book = { id: 5, workspaceId: 7, language: 'zh' } as Book;

function track(media: boolean): { record: ReturnType<typeof vi.fn>; stop: () => void } {
	const record = vi.fn(async () => {});
	const session = { events: { record }, workspaces: { list: [], current: null } } as unknown as Session;
	const stop = $effect.root(() => trackReadingTime(session, () => book, { media }));
	flushSync();
	return { record, stop };
}

/** A video plays for `seconds`: a time update every second, the clock moving with it. */
function play(video: HTMLVideoElement, seconds: number): void {
	for (let i = 0; i <= seconds; i++) {
		video.dispatchEvent(new Event('timeupdate'));
		vi.advanceTimersByTime(1000);
	}
}

let video: HTMLVideoElement;
beforeEach(() => {
	vi.useFakeTimers({ now: new Date('2026-12-12T10:00:00Z') });
	video = document.createElement('video');
	document.body.append(video);
});
afterEach(() => {
	vi.useRealTimers();
	document.body.innerHTML = '';
});

describe('trackReadingTime with media', () => {
	it('counts the time a video plays as reading the book', () => {
		const { record, stop } = track(true);
		play(video, 40);
		stop();
		expect(record).toHaveBeenCalledExactlyOnceWith('read', 7, { bookId: 5, seconds: 40 });
	});

	it('leaves a video alone without the option', () => {
		const { record, stop } = track(false);
		play(video, 40);
		stop();
		expect(record).not.toHaveBeenCalled();
	});
});
