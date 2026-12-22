// The update notice on the toolbar panel and the options page (#754, record 0009: a runes class with its dependencies
// passed in): what the background stored of GitHub's newest release, the switch "Check for add-on updates", Later and
// the release page. It sends no request itself; the background does (updateCheck.ts).

import type { AddonBrowser } from './browserApi';
import { addonVersion, readUpdateCheck, updateNotice, updatesItself, type LatestRelease } from './update';

export interface UpdateDeps {
	browser: Pick<
		AddonBrowser,
		'loadUpdate' | 'saveUpdateCheck' | 'saveUpdateDismissed' | 'onUpdateChange' | 'manifest' | 'openTab'
	>;
}

/** UpdateModel: the add-on's update notice and its switch, as the panel and the options page show them. */
export class UpdateModel {
	readonly #deps: UpdateDeps;
	/** "Version X is available", or null. */
	notice = $state<LatestRelease | null>(null);
	/** The switch "Check for add-on updates". */
	checking = $state(true);
	/** Whether this browser shows the switch and the notice at all (not where Firefox updates the add-on). */
	readonly shown: boolean;
	/** Counts loads, so an answer to an older load is dropped. */
	#round = 0;

	constructor(deps: UpdateDeps) {
		this.#deps = deps;
		this.shown = !updatesItself(deps.browser.manifest());
	}

	async load(): Promise<void> {
		if (!this.shown) return;
		const round = ++this.#round;
		const stored = await this.#deps.browser.loadUpdate();
		if (round !== this.#round) return;
		this.checking = readUpdateCheck(stored.check);
		this.notice = updateNotice({ installed: addonVersion(this.#deps.browser.manifest()), ...stored });
	}

	/** start loads and follows the background's and the other page's changes; returns the stop. */
	start(): () => void {
		if (!this.shown) return () => undefined;
		const stop = this.#deps.browser.onUpdateChange(() => void this.load());
		void this.load();
		return () => {
			this.#round++;
			stop();
		};
	}

	/** Later: hidden until a newer version. */
	async later(): Promise<void> {
		const version = this.notice?.version;
		if (!version) return;
		this.notice = null;
		await this.#deps.browser.saveUpdateDismissed(version);
	}

	async setChecking(on: boolean): Promise<void> {
		this.checking = on;
		if (!on) this.notice = null;
		await this.#deps.browser.saveUpdateCheck(on);
	}

	async openRelease(): Promise<void> {
		if (this.notice) await this.#deps.browser.openTab(this.notice.page);
	}
}
