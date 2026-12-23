// The Android app's own update (#731; record 0009: tab-wide, owned by the app context). The page asks the shell to
// check when it starts, when it comes back to the front and when it goes online; the shell sends a request only when
// "Check for app updates" is on, the phone is online and a day has passed (Updater.java). While a download or Android's
// install prompt is under way the status is read again every second. In a browser, an older app and a store build
// there is no door and nothing happens.
import type { EventSource, Timers, VisibilitySource } from '#lib/context/deps.ts';
import type { AppUpdateDoor, AppUpdateStatus } from '#lib/native/appUpdate.ts';

export const POLL_MS = 1000;

export interface AppUpdateDeps {
	door: AppUpdateDoor | null;
	timers: Timers;
	online(): boolean;
}

/** AppUpdateState: the Android app's update status and actions (check, Update, Later, Allow) for the notice and About. */
export class AppUpdateState {
	/** The shell's status; null in a browser, an older app, a store build or a build that never checks. */
	status = $state.raw<AppUpdateStatus | null>(null);
	readonly #deps: AppUpdateDeps;
	#poll: unknown = null;
	/** The person went to Android's "Install unknown apps" setting from here: back with it allowed, Update runs. */
	#allowing = false;

	constructor(deps: AppUpdateDeps) {
		this.#deps = deps;
	}

	/** Whether this app has an updater at all (the About line and the switch show only then). */
	get present(): boolean {
		return this.status !== null;
	}

	#take(next: AppUpdateStatus | null): void {
		if (next === null) return;
		this.status = next;
		const busy = next.phase !== 'idle';
		if (busy && this.#poll === null) {
			this.#poll = this.#deps.timers.set(() => {
				this.#poll = null;
				void this.refresh();
			}, POLL_MS);
		}
	}

	/** watch: a check now and whenever the page comes back to the front or goes online. Returns the stop. */
	watch(window: EventSource | null, document: VisibilitySource | null): () => void {
		const door = this.#deps.door;
		if (door === null) return () => undefined;
		void this.check();
		const onVisible = (): void => {
			if (document?.visibilityState !== 'visible') return;
			void this.#back();
		};
		const onResume = (): void => void this.#back();
		const onOnline = (): void => void this.check();
		document?.addEventListener('visibilitychange', onVisible);
		// The shell's own "resume" (Capacitor fires it on the document when the activity comes back).
		document?.addEventListener('resume', onResume);
		window?.addEventListener('online', onOnline);
		return () => {
			document?.removeEventListener('visibilitychange', onVisible);
			document?.removeEventListener('resume', onResume);
			window?.removeEventListener('online', onOnline);
			if (this.#poll !== null) this.#deps.timers.clear(this.#poll);
			this.#poll = null;
		};
	}

	/** Back in front: maybe from Android's settings or its install prompt. */
	async #back(): Promise<void> {
		await this.check();
		if (this.#allowing && this.status?.canInstall === true) {
			this.#allowing = false;
			await this.update();
		}
	}

	/** Asks the shell to check (it decides whether a request is due) and keeps its status. */
	async check(): Promise<void> {
		const door = this.#deps.door;
		if (door === null) return;
		this.#take(this.#deps.online() ? await door.check() : await door.status());
	}

	async refresh(): Promise<void> {
		const door = this.#deps.door;
		if (door !== null) this.#take(await door.status());
	}

	/** "Check for app updates". */
	async setEnabled(on: boolean): Promise<void> {
		const door = this.#deps.door;
		if (door !== null) this.#take(await door.setEnabled(on));
	}

	/** "Later": hidden until a newer version. */
	async later(): Promise<void> {
		const door = this.#deps.door;
		const version = this.status?.available?.version;
		if (door !== null && version) this.#take(await door.dismiss(version));
	}

	/** Update: the shell downloads, checks and opens Android's prompt. */
	async update(): Promise<void> {
		const door = this.#deps.door;
		if (door !== null) this.#take(await door.update());
	}

	/** Opens Android's "Install unknown apps" setting for qinqin; coming back with it allowed starts the update. */
	async allowInstalls(): Promise<void> {
		const door = this.#deps.door;
		if (door === null) return;
		this.#allowing = true;
		await door.allowInstalls();
	}
}
