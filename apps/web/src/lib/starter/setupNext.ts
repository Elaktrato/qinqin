// A new account goes on to Setup (#368, the SignUp board's "Create account" → Setup): the sign-up page marks this
// tab (sessionStorage) before it signs in, and Home takes the mark once and opens Setup. A mark, not a redirect from
// the sign-up page: signing in remounts the app and the layout sends the session Home. Per tab and per device only.
const KEY = 'qinqin.setupNext';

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

/** The tab's session storage, or null where it is blocked. */
export function tabStorage(): Storage | null {
	try {
		return typeof sessionStorage === 'undefined' ? null : sessionStorage;
	} catch {
		return null;
	}
}
