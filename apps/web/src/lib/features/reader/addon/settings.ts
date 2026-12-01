// The add-on's settings (#58): the learner's server, the personal access token, the lookup workspace and the trigger
// key. They live in the extension's storage (`chrome.storage.local`), never in a page; `readSettings` is the lenient
// read of what is stored there (a bad member falls back to its default, one by one).

export const TRIGGER_KEYS = ['shift', 'alt', 'ctrl', 'none'] as const;

/** The key held while hovering a word to look it up; `none` looks up on plain hover. */
export type TriggerKey = (typeof TRIGGER_KEYS)[number];

export interface AddonSettings {
	/** The server's origin (`https://host[:port]`), '' until set. */
	server: string;
	/** The personal access token, '' until set. */
	token: string;
	/** The workspace lookups and new cards use; null until chosen. */
	workspaceId: number | null;
	trigger: TriggerKey;
}

export const DEFAULT_SETTINGS: Readonly<AddonSettings> = Object.freeze({ server: '', token: '', workspaceId: null, trigger: 'shift' });

/**
 * normalizeServer turns what the learner typed into the server's origin: http or https only (https when no scheme is
 * given), no credentials, any path dropped (the API is always at /api/ of the origin). Null when it is not one.
 */
export function normalizeServer(input: string): string | null {
	const text = input.trim();
	if (text === '') return null;
	const withScheme = /^[a-z][a-z0-9+.-]*:/i.test(text) ? text : `https://${text}`;
	let url: URL;
	try {
		url = new URL(withScheme);
	} catch {
		return null;
	}
	if (url.protocol !== 'https:' && url.protocol !== 'http:') return null;
	if (url.hostname === '' || url.username !== '' || url.password !== '') return null;
	return url.origin;
}

/** readSettings: the stored settings, each member checked; anything unusable is its default. */
export function readSettings(raw: unknown): AddonSettings {
	const out: AddonSettings = { ...DEFAULT_SETTINGS };
	if (typeof raw !== 'object' || raw === null) return out;
	const r = raw as Record<string, unknown>;
	if (typeof r.server === 'string') out.server = normalizeServer(r.server) ?? '';
	if (typeof r.token === 'string') out.token = r.token.trim();
	if (typeof r.workspaceId === 'number' && Number.isSafeInteger(r.workspaceId) && r.workspaceId > 0) out.workspaceId = r.workspaceId;
	if (typeof r.trigger === 'string' && (TRIGGER_KEYS as readonly string[]).includes(r.trigger)) out.trigger = r.trigger as TriggerKey;
	return out;
}

/**
 * readEnabled: the toolbar panel's on/off switch (#372), stored apart from the settings as `enabled` in
 * `storage.local`. Only a stored `false` is off: nothing stored (an add-on set up before the switch existed) is on.
 */
export function readEnabled(raw: unknown): boolean {
	return raw !== false;
}

/**
 * What the content script knows of the settings: whether the add-on is set up (a server, a token and a workspace),
 * whether lookups are switched on (#372) and the trigger key. It gets them from the background (worker.ts), never the
 * stored settings, so the token stays out of the web page's process.
 */
export interface PageSettings {
	configured: boolean;
	enabled: boolean;
	trigger: TriggerKey;
}

export const UNCONFIGURED: Readonly<PageSettings> = Object.freeze({ configured: false, enabled: true, trigger: DEFAULT_SETTINGS.trigger });

/** pageSettingsOf: the page's part of the settings and the on/off switch. */
export function pageSettingsOf(s: AddonSettings, enabled: boolean): PageSettings {
	return { configured: s.server !== '' && s.token !== '' && s.workspaceId !== null, enabled, trigger: s.trigger };
}

/** lookupsActive: whether the content script looks up at all (set up and switched on). */
export function lookupsActive(p: PageSettings): boolean {
	return p.configured && p.enabled;
}

/** The modifier state of a pointer or key event. */
export interface Modifiers {
	shiftKey: boolean;
	altKey: boolean;
	ctrlKey: boolean;
	metaKey: boolean;
}

/**
 * triggerHeld: whether a pointer event with these modifiers may look up. Plain hover (`none`) still stays out of the
 * way of a held Ctrl or Meta, which start the page's own shortcuts and link clicks.
 */
export function triggerHeld(trigger: TriggerKey, e: Modifiers): boolean {
	switch (trigger) {
		case 'shift':
			return e.shiftKey;
		case 'alt':
			return e.altKey;
		case 'ctrl':
			return e.ctrlKey;
		case 'none':
			return !e.ctrlKey && !e.metaKey;
	}
}
