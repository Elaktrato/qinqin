// Reading time for a book (#418, from BookView): the effect is unchanged, only its inputs come as getters.
//
// One timer per opened book. The effect re-runs (cleanup first) when
// the book changes or unmounts, so the flush there always carries the
// id of the book that was actually read. flush() mutates synchronously,
// so two quick flushes cannot report the same seconds twice.
//
// Reading is credited to the book's workspace (workspaceForBook; an
// older server's book without one falls back to its language's). The
// timer only ever holds time for one workspace: when that choice
// changes (only possible on that fallback), the running burst is
// flushed to the workspace it was read for and a fresh timer starts
// (a carry under 30 s is dropped, as on a book switch). Without a
// workspace nothing accrues and nothing is posted.
//
// `media` (the video page, #470): a playing video's time updates count as activity too, so watched time is credited
// to the video text like reading; a paused video stops them, and the idle cut-off applies as to a still page.
import { untrack } from 'svelte';
import type { Book } from '#lib/api/types.ts';
import type { Session } from '#lib/context/session.svelte.ts';
import { readPayload } from '#lib/events/eventPayloads.ts';
import { createReadingTimer } from './readingTimer';
import { workspaceForBook } from './readingWorkspace';

const ACTIVITY_THROTTLE_MS = 1000;
const FLUSH_EVERY_MS = 5 * 60 * 1000;

/** trackReadingTime creates the reading-time effect of the open book; call it during a component's init. */
export function trackReadingTime(session: Session, book: () => Book | null, opts: { media?: boolean } = {}): void {
	$effect(() => {
		const bookId = book()?.id;
		if (bookId === undefined) return;
		const ref = { workspaceId: book()?.workspaceId, language: book()?.language };

		let workspaceId: number | null = null;
		let timer = createReadingTimer();
		let lastFeed = -Infinity;

		const send = (): void => {
			const seconds = timer.flush(Date.now());
			if (seconds > 0 && workspaceId !== null) {
				void session.events.record('read', workspaceId, readPayload(bookId, seconds));
			}
		};
		// The book's workspace now, and again whenever the selection changes
		// (a root of its own, so this effect does not re-run on a change).
		const pick = (): number | null => workspaceForBook(ref, session.workspaces.list, session.workspaces.current);
		workspaceId = untrack(pick);
		const unsubscribe = $effect.root(() => {
			$effect(() => {
				const next = pick();
				untrack(() => {
					if (next === workspaceId) return;
					send();
					workspaceId = next;
					timer = createReadingTimer();
					if (document.visibilityState === 'hidden') timer.hidden(Date.now());
				});
			});
		});
		const feed = (): void => {
			if (workspaceId === null) return;
			const now = Date.now();
			if (now - lastFeed < ACTIVITY_THROTTLE_MS) return;
			lastFeed = now;
			timer.activity(now);
			if (timer.accrued() >= FLUSH_EVERY_MS) send();
		};
		const onVisibility = (): void => {
			if (document.visibilityState === 'hidden') {
				timer.hidden(Date.now());
				send();
			} else {
				timer.visible(Date.now());
			}
		};

		if (document.visibilityState === 'hidden') timer.hidden(Date.now());
		const passive = { passive: true, capture: true } as const;
		// timeupdate does not bubble; a capturing listener on the window still hears it from any video on the page.
		const events = ['scroll', 'pointermove', 'keydown', 'touchstart', ...(opts.media ? ['timeupdate'] : [])];
		for (const name of events) window.addEventListener(name, feed, passive);
		document.addEventListener('visibilitychange', onVisibility);
		window.addEventListener('pagehide', send);

		return () => {
			unsubscribe();
			for (const name of events) window.removeEventListener(name, feed, passive);
			document.removeEventListener('visibilitychange', onVisibility);
			window.removeEventListener('pagehide', send);
			send();
		};
	});
}
