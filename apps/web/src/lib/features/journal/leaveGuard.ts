// What the journal editor does when the learner navigates away (#593, split out of EntryEditor): an unsaved
// entry is saved before the app moves on, and a failed save asks before it is left behind.

import { navigationPlan, type SaveState } from './editorLogic';

/** The slice of SvelteKit's BeforeNavigate the guard reads. */
export interface LeavingNavigation {
	type: string;
	to: { url: URL } | null;
	cancel(): void;
}

export interface LeaveGuardDeps {
	flush(): Promise<boolean>;
	/** Asks whether to leave although the save failed (window.confirm in the editor). */
	confirm(): boolean;
	goto(url: URL): Promise<void>;
}

/** Saves an unsaved entry before a navigation away, and asks before leaving one whose save failed. */
export class LeaveGuard {
	#deps: LeaveGuardDeps;
	#leaving = false;

	constructor(deps: LeaveGuardDeps) {
		this.#deps = deps;
	}

	/**
	 * Handles one navigation. `passThrough`: the editor moves itself (its own address change, a delete), so the
	 * navigation goes ahead.
	 */
	before(nav: LeavingNavigation, saveState: SaveState, passThrough: boolean): void {
		// Closing the tab or reloading cannot wait; pagehide sends a keepalive save.
		if (nav.type === 'leave' || this.#leaving || passThrough || navigationPlan(saveState) === 'proceed') {
			void this.#deps.flush();
			return;
		}
		// Moving inside the app: finish the save first, and ask if it fails.
		const target = nav.to?.url;
		nav.cancel();
		this.#leaving = true;
		void this.#deps.flush().then(async (ok) => {
			if (ok || this.#deps.confirm()) {
				if (target) await this.#deps.goto(target);
			}
			this.#leaving = false;
		});
	}
}
