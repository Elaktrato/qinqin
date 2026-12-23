// What the UI knows about connectivity (record 0009: tab-wide, the app
// context's Connectivity): whether the browser (or the last request) says we are
// offline, whether the last answers came from the worker's saved copy, how
// many reviews wait to be sent, and what offline preparation last saved. The
// queued and prepared counts belong to a session and are reset when it ends.

import { t } from '#lib/i18n/index.ts';
import type { EventSource, Timers } from '../context/deps';
import { NO_QUEUED, type QueuedCounts } from '#lib/studycore/outbox.ts';
import { onlyReviews, queuedItemsText } from '#lib/studycore/queuedText.ts';

export interface OfflineState {
	online: boolean;
	/** ISO time of the saved copy the last API answer came from; null for a live answer. */
	servedFromCacheAt: string | null;
	/** Items of the signed-in user waiting in the outbox (reviews and card writes). */
	queued: number;
	/** The same, by kind (#455): reviews, new cards, card changes. */
	queuedKinds: QueuedCounts;
	/** ms timestamp of the last flush that emptied the queue (shown for ALL_SENT_MS). */
	allSentAt: number | null;
	/** What offline preparation last saved for a workspace. */
	prepared: { workspaceId: number; cards: number; at: string } | null;
}

export const ALL_SENT_MS = 5000;

export interface ConnectivityDeps {
	now(): number;
	timers: Timers;
	/** Whether the browser says it is online now (navigator.onLine). */
	browserOnline(): boolean;
}

/**
 * What the UI knows about connectivity: online or not, answers from the saved copy, reviews waiting, what was
 * prepared.
 */
export class Connectivity implements OfflineState {
	readonly #deps: ConnectivityDeps;
	online = $state(true);
	servedFromCacheAt = $state<string | null>(null);
	queued = $state(0);
	queuedKinds = $state.raw<QueuedCounts>(NO_QUEUED);
	allSentAt = $state<number | null>(null);
	prepared = $state.raw<OfflineState['prepared']>(null);
	#sentTimer: unknown = null;

	constructor(deps: ConnectivityDeps) {
		this.#deps = deps;
		this.online = deps.browserOnline();
	}

	/** endSession: the queued and prepared counts belong to the session that ended. */
	endSession(): void {
		this.#clearSent();
		this.servedFromCacheAt = null;
		this.queued = 0;
		this.queuedKinds = NO_QUEUED;
		this.prepared = null;
		this.online = this.#deps.browserOnline();
	}

	/** reportResponse: called with the headers of every API answer (the API observer). */
	reportResponse(headers: { get(name: string): string | null }): void {
		const saved = headers.get('x-qinqin-offline') === '1';
		// A live answer proves the server is reachable. An answer from the worker's saved copy proves nothing about the
		// connection: the browser's own word stands, so an offline browser keeps "You're offline" whichever comes
		// first, the offline event or a saved answer, and "Can't reach the server" is left for a browser that is online.
		this.online = saved ? this.#deps.browserOnline() : true;
		this.servedFromCacheAt = saved ? (headers.get('x-qinqin-saved-at') ?? '') : null;
	}

	/** reportNetworkFailure: a request could not reach the server at all. */
	reportNetworkFailure(): void {
		this.online = false;
	}

	reportOnline(): void {
		this.online = true;
	}

	/** setQueued: how many items wait, and of which kind (all reviews when not said). */
	setQueued(count: number, kinds: QueuedCounts = { ...NO_QUEUED, reviews: count }): void {
		if (this.queued !== count) this.queued = count;
		const held = this.queuedKinds;
		if (held.reviews !== kinds.reviews || held.newCards !== kinds.newCards || held.changes !== kinds.changes)
			this.queuedKinds = { ...kinds };
	}

	setPrepared(prepared: OfflineState['prepared']): void {
		this.prepared = prepared;
	}

	/** notifyAllSent: a flush emptied the queue; "Everything saved offline is sent." shows for five seconds. */
	notifyAllSent(): void {
		this.#clearSent();
		this.allSentAt = this.#deps.now();
		this.#sentTimer = this.#deps.timers.set(() => {
			this.#sentTimer = null;
			this.allSentAt = null;
		}, ALL_SENT_MS);
	}

	/** watch: follows the browser's online/offline events on `target`; returns the unsubscribe. */
	watch(target: EventSource | null): () => void {
		if (target === null) return () => undefined;
		const online = (): void => this.reportOnline();
		const offline = (): void => this.reportNetworkFailure();
		target.addEventListener('online', online);
		target.addEventListener('offline', offline);
		return () => {
			target.removeEventListener('online', online);
			target.removeEventListener('offline', offline);
		};
	}

	/** dispose: the pending "Everything saved offline is sent." timer stops. */
	dispose(): void {
		this.#clearSent();
	}

	#clearSent(): void {
		if (this.#sentTimer !== null) this.#deps.timers.clear(this.#sentTimer);
		this.#sentTimer = null;
		this.allSentAt = null;
	}
}

function savedTime(iso: string): string | null {
	const at = new Date(iso);
	if (Number.isNaN(at.getTime())) return null;
	return `${String(at.getHours()).padStart(2, '0')}:${String(at.getMinutes()).padStart(2, '0')}`;
}

/** The offline note (#356): a title, a line of why, and its icon (ui Notice). */
export interface OfflineNote {
	title: string;
	text?: string;
	icon: 'offline' | 'check';
}

/**
 * queuedLine: what waits, by kind (#455): "3 reviews and 2 new cards waiting to be sent…". With reviews only the
 * line of before (#356) stays word for word.
 */
export function queuedLine(state: Pick<OfflineState, 'queued' | 'queuedKinds'>): string {
	const kinds = state.queuedKinds ?? { ...NO_QUEUED, reviews: state.queued };
	if (onlyReviews(kinds)) return t('pwa.offline.queued', { count: kinds.reviews || state.queued });
	return t('pwa.offline.waiting', { items: queuedItemsText(kinds) });
}

/** offlineNote: what the frame's offline note shows (the Offline board, as the #355 note), or null. */
export function offlineNote(state: OfflineState, nowMs: number): OfflineNote | null {
	if (!state.online) {
		const text = state.queued === 0 ? t('pwa.offline.noQueue') : queuedLine(state);
		return { title: t('pwa.offline.title'), text, icon: 'offline' };
	}
	if (state.servedFromCacheAt !== null) {
		// Unsent reviews are said first: the learner must know their answers are kept (the session end, #359, loads
		// data from the saved copy and so lands here rather than in "offline").
		if (state.queued > 0)
			return { title: t('pwa.offline.unreachableTitle'), text: queuedLine(state), icon: 'offline' };
		const time = savedTime(state.servedFromCacheAt);
		const text = time === null ? t('pwa.offline.unreachable') : t('pwa.offline.unreachableSince', { time });
		return { title: t('pwa.offline.unreachableTitle'), text, icon: 'offline' };
	}
	if (state.allSentAt !== null && nowMs - state.allSentAt < ALL_SENT_MS)
		return { title: t('pwa.offline.allSent'), icon: 'check' };
	return null;
}
