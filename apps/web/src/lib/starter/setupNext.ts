// A new account goes on to Setup (#368, the SignUp board's "Create account" → Setup): the sign-up page marks this
// tab (sessionStorage) before it signs in, and Home takes the mark once and opens Setup. A mark, not a redirect from
// the sign-up page: signing in remounts the app and the layout sends the session Home. Per tab and per device only.
//
// An account not made on the sign-up page (by an administrator, an invite or single sign-on) has no mark: Home opens
// Setup for it once per device (setupOffered) while it still looks new (looksNew: every workspace is the server's
// unnamed default with no settings, Setup never asked where one starts, and the open one holds nothing yet).
const KEY = 'qinqin.setupNext';
const OFFERED = 'qinqin.setupOffered.';

/** A workspace as looksNew reads it. */
export interface NewWorkspace {
	name: string;
	settings?: Record<string, unknown>;
}

/**
 * looksNew: whether the account's workspaces are still the server's defaults: at least one, each unnamed and without
 * settings (Setup's answers, a dictionary order, hidden drills... are all workspace settings).
 */
export function looksNew(list: readonly NewWorkspace[]): boolean {
	return list.length > 0 && list.every((w) => w.name === '' && Object.keys(w.settings ?? {}).length === 0);
}

/**
 * Whether Home already opened Setup for this account on this device (true when storage cannot be read: no loop).
 * `qinqin.setupOffered.*` stands for every account: a device that should never be sent there on its own (the browser
 * tests set it, e2e/support/fixtures.ts, so their fresh accounts land on Home).
 */
export function setupOffered(storage: Storage | null, user: number): boolean {
	try {
		return storage === null || storage.getItem(OFFERED + user) === '1' || storage.getItem(`${OFFERED}*`) === '1';
	} catch {
		return true;
	}
}

/** Remembers that Home opened Setup for this account on this device; a storage failure is ignored. */
export function markSetupOffered(storage: Storage | null, user: number): void {
	try {
		storage?.setItem(OFFERED + user, '1');
	} catch {
		// Blocked storage: setupOffered reads it as offered already.
	}
}

/** Marks (or unmarks) this tab to open Setup next (#368); a storage failure is ignored. */
export function markSetupNext(storage: Storage | null, on: boolean): void {
	try {
		if (on) storage?.setItem(KEY, '1');
		else storage?.removeItem(KEY);
	} catch {
		// Blocked storage: no Setup, the new account starts on Home (the start offer is there too).
	}
}

/** Whether this tab was marked to open Setup, clearing the mark. */
export function takeSetupNext(storage: Storage | null): boolean {
	try {
		if (storage?.getItem(KEY) !== '1') return false;
		storage.removeItem(KEY);
		return true;
	} catch {
		return false;
	}
}

/** The device's local storage, or null where it is blocked. */
export function deviceStorage(): Storage | null {
	try {
		return typeof localStorage === 'undefined' ? null : localStorage;
	} catch {
		return null;
	}
}

/** The tab's session storage, or null where it is blocked. */
export function tabStorage(): Storage | null {
	try {
		return typeof sessionStorage === 'undefined' ? null : sessionStorage;
	} catch {
		return null;
	}
}
