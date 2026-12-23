// The toolbar panel's state (#372, record 0009: a runes class with its dependencies passed in). It reads the stored
// settings and the on/off switch, checks the token with the server (the options page's check), and writes the switch
// and the workspace back; the background passes both on to every tab. The token is sent to the server only.

import type { AddonBrowser } from './browserApi';
import { checkServer, type CheckResult } from './options';
import { popupView, searchUrl, withWorkspace, HELP_URL, type PopupView } from './popup';
import { DEFAULT_SETTINGS, readEnabled, readSettings, type AddonSettings, type TriggerKey } from './settings';
import { UpdateModel } from './updateModel.svelte';

export interface PopupDeps {
	browser: AddonBrowser;
	fetchFn: typeof fetch;
}

/** The add-on toolbar panel's state (#372): the stored settings, the on/off switch and the token check. */
export class PopupModel {
	#deps: PopupDeps;
	#settings = $state<AddonSettings>({ ...DEFAULT_SETTINGS });
	#check = $state<CheckResult | null>(null);
	#loaded = $state(false);
	/** Counts loads, so an answer to an older load is dropped. */
	#round = 0;
	enabled = $state(true);
	/** The update notice (#754): Chromium only. */
	readonly update: UpdateModel;

	constructor(deps: PopupDeps) {
		this.#deps = deps;
		this.update = new UpdateModel({ browser: deps.browser });
	}

	/** What the panel shows; `checking` until the first load is done. */
	readonly view: PopupView = $derived(this.#loaded ? popupView(this.#settings, this.#check) : { kind: 'checking' });

	get trigger(): TriggerKey {
		return this.#settings.trigger;
	}

	/** The stored server's origin ('' when none is set). */
	get server(): string {
		return this.#settings.server;
	}

	/**
	 * load reads the stored state and checks the token; a stored workspace the server no longer lists is replaced. A
	 * change of the workspace or the trigger alone (the same server and token) keeps the last check, so the select
	 * the learner just used stays in place.
	 */
	async load(): Promise<void> {
		const round = ++this.#round;
		const [raw, enabled] = await Promise.all([this.#deps.browser.loadSettings(), this.#deps.browser.loadEnabled()]);
		if (round !== this.#round) return;
		const settings = readSettings(raw);
		const sameAccount =
			this.#check !== null &&
			settings.server === this.#settings.server &&
			settings.token === this.#settings.token;
		this.#settings = settings;
		this.enabled = readEnabled(enabled);
		this.#loaded = true;
		if (sameAccount) return;
		this.#check = null;
		if (settings.server === '' || settings.token === '') return;
		const check = await checkServer(this.#deps.fetchFn, settings.server, settings.token);
		if (round !== this.#round) return;
		this.#check = check;
		const view = this.view;
		if (view.kind === 'ready' && view.workspaceId !== null && view.workspaceId !== settings.workspaceId) {
			await this.selectWorkspace(view.workspaceId);
		}
	}

	/** start loads and follows changes made elsewhere while the panel is open; returns the stop. */
	start(): () => void {
		const { browser } = this.#deps;
		const stopSettings = browser.onSettingsChange(() => void this.load());
		const stopEnabled = browser.onEnabledChange(() => {
			void browser.loadEnabled().then((raw) => (this.enabled = readEnabled(raw)));
		});
		const stopUpdate = this.update.start();
		void this.load();
		return () => {
			this.#round++;
			stopSettings();
			stopEnabled();
			stopUpdate();
		};
	}

	async toggle(): Promise<void> {
		const on = !this.enabled;
		this.enabled = on;
		await this.#deps.browser.saveEnabled(on);
	}

	async selectWorkspace(id: number): Promise<void> {
		const next = withWorkspace(await this.#deps.browser.loadSettings(), id);
		this.#settings = next;
		await this.#deps.browser.saveSettings(next);
	}

	async openSettings(): Promise<void> {
		await this.#deps.browser.openOptions();
	}

	async openHelp(): Promise<void> {
		await this.#deps.browser.openTab(HELP_URL);
	}

	/** openServer opens the learner's server in a new tab ("Open qinqin"); false (nothing opened) without one. */
	async openServer(): Promise<boolean> {
		const server = this.#settings.server;
		if (server === '') return false;
		await this.#deps.browser.openTab(`${server}/`);
		return true;
	}

	/** openReport opens Report a problem on the learner's server (docs/contracts/problem-reports/); false without one. */
	async openReport(): Promise<boolean> {
		const server = this.#settings.server;
		if (server === '') return false;
		await this.#deps.browser.openTab(`${server}/settings?tab=report`);
		return true;
	}

	/** search opens the word on the learner's server in a new tab; false (nothing opened) for a blank word. */
	async search(query: string): Promise<boolean> {
		const url = searchUrl(this.#settings.server, query);
		if (url === null) return false;
		await this.#deps.browser.openTab(url);
		return true;
	}
}
