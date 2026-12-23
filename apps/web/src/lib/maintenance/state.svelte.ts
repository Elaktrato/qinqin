// Maintenance mode as the tab knows it (#340, docs/contracts/maintenance/;
// record 0009: tab-wide, held by the app context). The server is the
// authority: every write it refuses answers 503 `maintenance` with the status,
// which the API observer reports here; the tab also asks
// GET /api/maintenance at start, every minute while maintenance is on, every
// five minutes while it is off, and when the tab comes back or the browser
// goes online. When maintenance ends, `onEnd` lets the review outbox send
// what waited.

import type { Api, EventSource, Timers, VisibilitySource } from '../context/deps';
import { formatDateTime } from '../i18n/format';
import { t } from '../i18n/index';

export interface MaintenanceStatus {
	active: boolean;
	/** The administrator's message (plain text, may be empty). */
	message: string;
	/** The expected end (RFC 3339), or null. */
	until: string | null;
}

export const MAINTENANCE_POLL_ON_MS = 60_000;
export const MAINTENANCE_POLL_OFF_MS = 5 * 60_000;

/** parseMaintenance: the status of an answer, or null when it is not one. */
export function parseMaintenance(v: unknown): MaintenanceStatus | null {
	if (typeof v !== 'object' || v === null || Array.isArray(v)) return null;
	const o = v as Record<string, unknown>;
	if (typeof o.active !== 'boolean' || typeof o.message !== 'string') return null;
	if (o.until !== null && o.until !== undefined && typeof o.until !== 'string') return null;
	return { active: o.active, message: o.message, until: typeof o.until === 'string' ? o.until : null };
}

/** maintenanceEndText: the expected end in the interface's date and time format, or null. */
export function maintenanceEndText(until: string | null): string | null {
	if (until === null) return null;
	const at = new Date(until);
	if (Number.isNaN(at.getTime())) return null;
	return formatDateTime(at, { dateStyle: 'medium', timeStyle: 'short' });
}

// The messages an update writes (#380, server/internal/update/maintenance.go
// StartMessage and HeldMessage; docs/contracts/updates/README.md): fixed
// English the server stores, the same as the English catalogue's (a test
// compares all three), shown in the interface's language instead. Literals, so
// the first load carries no English catalogue (#592).
const UPDATING = /^Updating to version (\S+)\. Changes are paused for a few minutes\.$/;
export const UPDATE_HELD =
	'An update did not finish. Changes stay paused until an administrator has checked the server and ends maintenance.';

/** maintenanceMessageText: the message to show; an update's own in the interface's language. */
export function maintenanceMessageText(message: string): string {
	const m = UPDATING.exec(message);
	if (m) return t('app.maintenance.updating', { version: m[1] });
	if (message === UPDATE_HELD) return t('app.maintenance.updateHeld');
	return message;
}

export interface MaintenanceDeps {
	api: Api;
	timers: Timers;
	/** Called once each time maintenance is seen to end. */
	onEnd?: () => void;
}

/** Maintenance mode as the tab knows it (#340), from refused writes and the server's status. */
export class MaintenanceState implements MaintenanceStatus {
	readonly #deps: MaintenanceDeps;
	active = $state(false);
	message = $state('');
	until = $state<string | null>(null);
	#timer: unknown = null;
	#watching = false;

	constructor(deps: MaintenanceDeps) {
		this.#deps = deps;
	}

	/**
	 * report: a status from the server (a 503 body's `maintenance` member or
	 * the status route). A refusal without a readable status still means on.
	 */
	report(v: unknown): void {
		const st = parseMaintenance(v) ?? { active: true, message: '', until: null };
		this.#apply(st);
	}

	/** refresh asks the server; a failure keeps what the tab knew. */
	async refresh(): Promise<void> {
		try {
			const st = parseMaintenance(await this.#deps.api<unknown>('/api/maintenance', { auth: false }));
			if (st !== null) this.#apply(st);
		} catch {
			// Offline or a server that does not know the route: nothing to say.
		}
	}

	/**
	 * watch starts the polling and follows `win`'s online event and `doc`'s
	 * visibility; returns the stop. The first ask is scheduled at once, not
	 * made inline.
	 */
	watch(win: EventSource | null, doc: VisibilitySource | null): () => void {
		this.#watching = true;
		const ask = (): void => void this.refresh();
		const visible = (): void => {
			if (doc === null || doc.visibilityState === 'visible') ask();
		};
		win?.addEventListener('online', ask);
		doc?.addEventListener('visibilitychange', visible);
		this.#schedule(0);
		return () => {
			this.#watching = false;
			win?.removeEventListener('online', ask);
			doc?.removeEventListener('visibilitychange', visible);
			this.#clear();
		};
	}

	#apply(st: MaintenanceStatus): void {
		const ended = this.active && !st.active;
		const changed = this.active !== st.active;
		this.active = st.active;
		this.message = st.active ? st.message : '';
		this.until = st.active ? st.until : null;
		if (changed && this.#watching) this.#schedule(this.#interval());
		if (ended) this.#deps.onEnd?.();
	}

	#interval(): number {
		return this.active ? MAINTENANCE_POLL_ON_MS : MAINTENANCE_POLL_OFF_MS;
	}

	#schedule(ms: number): void {
		this.#clear();
		this.#timer = this.#deps.timers.set(() => {
			this.#timer = null;
			void this.refresh().finally(() => {
				if (this.#watching && this.#timer === null) this.#schedule(this.#interval());
			});
		}, ms);
	}

	#clear(): void {
		if (this.#timer !== null) this.#deps.timers.clear(this.#timer);
		this.#timer = null;
	}
}
