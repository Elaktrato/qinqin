import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { browserTimers } from '../context/deps';
import { ALL_SENT_MS, Connectivity, offlineNote, queuedLine, type OfflineState } from './offlineState.svelte';

const base: OfflineState = {
	online: true,
	servedFromCacheAt: null,
	queued: 0,
	queuedKinds: { reviews: 0, newCards: 0, changes: 0 },
	allSentAt: null,
	prepared: null
};

describe('offlineNote (the offline note in the frame, #356)', () => {
	it('is null when everything is normal', () => {
		expect(offlineNote(base, 0)).toBeNull();
	});

	it('offline, nothing queued', () => {
		expect(offlineNote({ ...base, online: false }, 0)).toEqual({
			title: 'You’re offline',
			text: 'Study works with saved cards.',
			icon: 'offline'
		});
	});

	it('offline with a queue, singular and plural', () => {
		expect(offlineNote({ ...base, online: false, queued: 1 }, 0)?.text).toBe(
			'1 review is saved on this device and will be sent when you’re back online.'
		);
		expect(offlineNote({ ...base, online: false, queued: 3 }, 0)?.text).toBe(
			'3 reviews are saved on this device and will be sent when you’re back online.'
		);
	});

	it('data served from the saved copy shows its local time', () => {
		const at = new Date(2026, 10, 16, 14, 2, 0).toISOString();
		expect(offlineNote({ ...base, servedFromCacheAt: at }, 0)).toEqual({
			title: 'Can’t reach the server',
			text: 'Showing saved data from 14:02.',
			icon: 'offline'
		});
	});

	it('unsent reviews win over the saved-copy time: the learner must know they are kept', () => {
		// The session end (#359) loads data; from the saved copy it turns "offline" into "can't reach the server",
		// and the queue must stay said (found on the Android emulator, WebView 113).
		const at = new Date(2026, 10, 16, 14, 2, 0).toISOString();
		expect(offlineNote({ ...base, servedFromCacheAt: at, queued: 4 }, 0)).toEqual({
			title: 'Can’t reach the server',
			text: '4 reviews are saved on this device and will be sent when you’re back online.',
			icon: 'offline'
		});
	});

	it('a saved-copy time that cannot be read still gives a sentence', () => {
		expect(offlineNote({ ...base, servedFromCacheAt: 'garbage' }, 0)?.text).toBe('Showing saved data.');
	});

	it('"Everything saved offline is sent." only for its five seconds', () => {
		expect(offlineNote({ ...base, allSentAt: 1000 }, 1000 + ALL_SENT_MS - 1)).toEqual({
			title: 'Everything saved offline is sent.',
			icon: 'check'
		});
		expect(offlineNote({ ...base, allSentAt: 1000 }, 1000 + ALL_SENT_MS)).toBeNull();
	});

	it('offline wins over a stale saved-copy notice', () => {
		const at = new Date().toISOString();
		expect(offlineNote({ ...base, online: false, servedFromCacheAt: at }, 0)?.title).toBe('You’re offline');
	});
});

describe('queuedLine (what waits, by kind, #455)', () => {
	it('reviews alone keep the line of before word for word', () => {
		expect(queuedLine({ queued: 2, queuedKinds: { reviews: 2, newCards: 0, changes: 0 } })).toBe(
			'2 reviews are saved on this device and will be sent when you’re back online.'
		);
	});

	it('counts the cards added and changed offline beside the reviews', () => {
		expect(queuedLine({ queued: 5, queuedKinds: { reviews: 3, newCards: 2, changes: 0 } })).toBe(
			'3 reviews and 2 new cards waiting to be sent when you’re back online.'
		);
		expect(queuedLine({ queued: 2, queuedKinds: { reviews: 0, newCards: 1, changes: 1 } })).toBe(
			'1 new card and 1 card change waiting to be sent when you’re back online.'
		);
	});

	it('the offline note and the unreachable note use it', () => {
		const kinds = { reviews: 1, newCards: 1, changes: 0 };
		expect(offlineNote({ ...base, online: false, queued: 2, queuedKinds: kinds }, 0)?.text).toBe(
			'1 review and 1 new card waiting to be sent when you’re back online.'
		);
		expect(offlineNote({ ...base, servedFromCacheAt: '', queued: 2, queuedKinds: kinds }, 0)?.text).toBe(
			'1 review and 1 new card waiting to be sent when you’re back online.'
		);
	});
});

describe("Connectivity (the app context's)", () => {
	let state: Connectivity;
	let online = true;
	beforeEach(() => {
		vi.useFakeTimers();
		online = true;
		state = new Connectivity({ now: () => Date.now(), timers: browserTimers, browserOnline: () => online });
	});
	afterEach(() => {
		state.dispose();
		vi.useRealTimers();
	});

	it('a response from the saved copy is remembered; a live one clears it and marks online', () => {
		state.reportResponse(new Headers({ 'x-qinqin-offline': '1', 'x-qinqin-saved-at': '2026-11-16T14:02:00.000Z' }));
		expect(state.servedFromCacheAt).toBe('2026-11-16T14:02:00.000Z');
		state.reportResponse(new Headers());
		expect(state.servedFromCacheAt).toBeNull();
		expect(state.online).toBe(true);
	});

	it('a response from the saved copy while the browser is offline keeps "You’re offline": the same state, one note', () => {
		// The worker answers from its copy without the network: that is no sign of a connection. Before, the first such
		// answer after the offline event flipped the note to "Can’t reach the server" with the worker's saved time.
		online = false;
		state.reportNetworkFailure();
		state.reportResponse(new Headers({ 'x-qinqin-offline': '1', 'x-qinqin-saved-at': '2026-11-16T14:02:00.000Z' }));
		expect(state.online).toBe(false);
		expect(offlineNote(state, 0)?.title).toBe('You’re offline');
	});

	it('a response from the saved copy while the browser says online: the server is out of reach', () => {
		state.reportNetworkFailure();
		state.reportResponse(new Headers({ 'x-qinqin-offline': '1', 'x-qinqin-saved-at': '2026-11-16T14:02:00.000Z' }));
		expect(state.online).toBe(true);
		expect(offlineNote(state, 0)?.title).toBe('Can’t reach the server');
	});

	it('a live response marks online even when the browser said offline (the server answered)', () => {
		online = false;
		state.reportNetworkFailure();
		state.reportResponse(new Headers());
		expect(state.online).toBe(true);
	});

	it('a network failure marks offline; a later response marks online again', () => {
		state.reportNetworkFailure();
		expect(state.online).toBe(false);
		state.reportOnline();
		expect(state.online).toBe(true);
	});

	it('tracks the queue size', () => {
		state.setQueued(4);
		expect(state.queued).toBe(4);
	});

	it('"Everything saved offline is sent." clears itself after five seconds', () => {
		state.notifyAllSent();
		expect(state.allSentAt).not.toBeNull();
		vi.advanceTimersByTime(ALL_SENT_MS);
		expect(state.allSentAt).toBeNull();
	});

	it('the end of a session forgets its queued and prepared counts and the pending "Everything saved offline is sent."', () => {
		state.setQueued(3);
		state.setPrepared({ workspaceId: 1, cards: 4, at: 't' });
		state.notifyAllSent();
		online = false;
		state.endSession();
		expect(state.queued).toBe(0);
		expect(state.prepared).toBeNull();
		expect(state.allSentAt).toBeNull();
		expect(state.online).toBe(false);
		expect(vi.getTimerCount()).toBe(0);
	});

	it('follows the online and offline events of the window it watches, until stopped', () => {
		const target = new EventTarget();
		const stop = state.watch(target);
		target.dispatchEvent(new Event('offline'));
		expect(state.online).toBe(false);
		target.dispatchEvent(new Event('online'));
		expect(state.online).toBe(true);
		stop();
		target.dispatchEvent(new Event('offline'));
		expect(state.online).toBe(true);
	});
});
