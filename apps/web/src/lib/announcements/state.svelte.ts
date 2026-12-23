// The signed-in user's announcements (#320): owned by the session (record 0009). Loaded when the session starts and
// again when the tab comes back into view; dismissing hides the banner at once and tells the server.
import type { AnnouncementItem } from '#lib/api/announcements.ts';
import type { Api, VisibilitySource } from '#lib/context/deps.ts';
import { bannerOrder, inBanner } from './rules';

export interface AnnouncementsDeps {
	api: Api;
	now(): number;
	alive(): boolean;
	document: VisibilitySource | null;
}

/**
 * The person's announcements (#320): loaded at the start and when the tab comes back; dismissing hides at once and
 * tells the server.
 */
export class Announcements {
	readonly #deps: AnnouncementsDeps;
	#list = $state<AnnouncementItem[]>([]);
	#loaded = $state(false);
	#failed = $state(false);
	#tick = $state(0);
	#started = false;
	#onVisible = () => {
		if (this.#deps.document?.visibilityState === 'visible') void this.load();
	};

	constructor(deps: AnnouncementsDeps) {
		this.#deps = deps;
	}

	/** start loads once and then follows the tab coming back into view (a full session only: the layout decides). */
	start(): void {
		if (this.#started) return;
		this.#started = true;
		this.#deps.document?.addEventListener('visibilitychange', this.#onVisible);
		void this.load();
	}

	/** Every announcement the user sees, newest first (current and past). */
	get list(): AnnouncementItem[] {
		return this.#list;
	}

	get loaded(): boolean {
		return this.#loaded;
	}

	get failed(): boolean {
		return this.#failed;
	}

	/** The banner's announcements: active, not dismissed, important first. */
	get banner(): AnnouncementItem[] {
		void this.#tick;
		const now = this.#deps.now();
		return bannerOrder(this.#list.filter((a) => inBanner(a, now)));
	}

	async load(): Promise<void> {
		try {
			const list = await this.#deps.api<{ announcements: AnnouncementItem[] }, 'GET /api/announcements'>(
				'/api/announcements'
			);
			if (!this.#deps.alive()) return;
			this.#list = Array.isArray(list?.announcements) ? list.announcements : [];
			this.#failed = false;
		} catch {
			if (!this.#deps.alive()) return;
			// The banner is a courtesy: a failed load shows nothing and the next visit tries again.
			this.#failed = true;
		} finally {
			if (this.#deps.alive()) {
				this.#loaded = true;
				this.#tick++;
			}
		}
	}

	/** dismiss hides the banner now and records it on the server; a failure brings it back. */
	async dismiss(id: number): Promise<void> {
		const set = (dismissed: boolean) =>
			(this.#list = this.#list.map((a) => (a.id === id ? { ...a, dismissed } : a)));
		set(true);
		try {
			await this.#deps.api<void, 'POST /api/announcements/{id}/dismiss'>(`/api/announcements/${id}/dismiss`, {
				method: 'POST'
			});
		} catch (err) {
			if (this.#deps.alive()) set(false);
			throw err;
		}
	}

	dispose(): void {
		if (!this.#started) return;
		this.#deps.document?.removeEventListener('visibilitychange', this.#onVisible);
	}
}
