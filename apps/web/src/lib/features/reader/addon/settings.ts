// The add-on's settings (#58): the learner's server, the personal access token, the lookup workspace and the trigger
// key. They live in the extension's storage (`chrome.storage.local`), never in a page; `readSettings` is the lenient
// read of what is stored there (a bad member falls back to its default, one by one).

export const TRIGGER_KEYS = ['shift', 'alt', 'ctrl', 'none'] as const;

/** The key held while hovering a word to look it up; `none` looks up on plain hover. */
export type TriggerKey = (typeof TRIGGER_KEYS)[number];

export interface AddonSettings {
	/** The server's origin (`https://host[:port]`, or `http://` to a private host), '' until set. */
	server: string;
	/** The personal access token, '' until set. */
	token: string;
	/** The workspace lookups and new cards use; null until chosen. */
	workspaceId: number | null;
	trigger: TriggerKey;
}

export const DEFAULT_SETTINGS: Readonly<AddonSettings> = Object.freeze({
	server: '',
	token: '',
	workspaceId: null,
	trigger: 'shift'
});

function ipv4(host: string): number[] | null {
	const m = /^(\d{1,3})\.(\d{1,3})\.(\d{1,3})\.(\d{1,3})$/.exec(host);
	if (!m) return null;
	const parts = m.slice(1).map(Number);
	return parts.every((n) => n <= 255) ? parts : null;
}

/**
 * isPrivateHost: whether plain http may be used for this host (as URL.hostname writes it: IPv6 in brackets). The
 * Android shell's rule, kept identical to apps/android/src/firstrun/address.ts (cleartext.test.ts compares them):
 * localhost, *.localhost, *.local, a single-label name (a home network name such as `nas`), 127/8, 10/8,
 * 172.16/12, 192.168/16, 169.254/16, and IPv6 ::1, fc00::/7 and fe80::/10. Not 100.64/10 (carrier-grade NAT).
 */
export function isPrivateHost(host: string): boolean {
	const h = host.toLowerCase().replace(/\.$/, '');
	if (h.startsWith('[') && h.endsWith(']')) {
		const v6 = h.slice(1, -1);
		if (v6 === '::1') return true;
		const first = v6.split(':')[0];
		if (first === '') return false;
		const n = parseInt(first, 16);
		return (n >= 0xfc00 && n <= 0xfdff) || (n >= 0xfe80 && n <= 0xfebf);
	}
	const v4 = ipv4(h);
	if (v4) {
		const [a, b] = v4;
		return (
			a === 127 ||
			a === 10 ||
			(a === 172 && b >= 16 && b <= 31) ||
			(a === 192 && b === 168) ||
			(a === 169 && b === 254)
		);
	}
	if (h === 'localhost' || h.endsWith('.localhost') || h.endsWith('.local')) return true;
	return !h.includes('.');
}

/** Why an address cannot be the server: not an http(s) address at all, or plain http to a public host. */
export type ServerProblem = 'server' | 'insecure';

function parseServer(input: string): { origin: string } | { problem: ServerProblem } {
	const text = input.trim();
	if (text === '') return { problem: 'server' };
	const withScheme = /^[a-z][a-z0-9+.-]*:/i.test(text) ? text : `https://${text}`;
	let url: URL;
	try {
		url = new URL(withScheme);
	} catch {
		return { problem: 'server' };
	}
	if (url.protocol !== 'https:' && url.protocol !== 'http:') return { problem: 'server' };
	if (url.hostname === '' || url.username !== '' || url.password !== '') return { problem: 'server' };
	// The token goes with every request (#330 review): plain http only on the person's own network.
	if (url.protocol === 'http:' && !isPrivateHost(url.hostname)) return { problem: 'insecure' };
	return { origin: url.origin };
}

/**
 * normalizeServer turns what the learner typed into the server's origin: https (when no scheme is given, too), or
 * http to a private host only (isPrivateHost), no credentials, any path dropped (the API is always at /api/ of the
 * origin). Null when it is not one; serverProblem says why.
 */
export function normalizeServer(input: string): string | null {
	const r = parseServer(input);
	return 'origin' in r ? r.origin : null;
}

/** serverProblem: why normalizeServer refuses `input`, null when it accepts it. */
export function serverProblem(input: string): ServerProblem | null {
	const r = parseServer(input);
	return 'problem' in r ? r.problem : null;
}

/** readSettings: the stored settings, each member checked; anything unusable is its default. */
export function readSettings(raw: unknown): AddonSettings {
	const out: AddonSettings = { ...DEFAULT_SETTINGS };
	if (typeof raw !== 'object' || raw === null) return out;
	const r = raw as Record<string, unknown>;
	if (typeof r.server === 'string') out.server = normalizeServer(r.server) ?? '';
	if (typeof r.token === 'string') out.token = r.token.trim();
	if (typeof r.workspaceId === 'number' && Number.isSafeInteger(r.workspaceId) && r.workspaceId > 0)
		out.workspaceId = r.workspaceId;
	if (typeof r.trigger === 'string' && (TRIGGER_KEYS as readonly string[]).includes(r.trigger))
		out.trigger = r.trigger as TriggerKey;
	return out;
}

/**
 * sameConnection: whether two settings reach the same server with the same token and workspace. The frame keeps its
 * session while they do: a change of the trigger key alone does not reload it.
 */
export function sameConnection(a: AddonSettings, b: AddonSettings): boolean {
	return a.server === b.server && a.token === b.token && a.workspaceId === b.workspaceId;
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

export const UNCONFIGURED: Readonly<PageSettings> = Object.freeze({
	configured: false,
	enabled: true,
	trigger: DEFAULT_SETTINGS.trigger
});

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
