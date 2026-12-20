// The keyboard layout the Cyrillic Type mode hints at (#711): the standard Russian ЙЦУКЕН layout, or a phonetic one
// (ЯВЕРТЫ, "Russian – Phonetic"), where most letters sit on the Latin key that sounds alike. A convenience of this
// device, kept per workspace in localStorage; nothing else reads it. The on-screen Cyrillic keyboard (#712, R11) has
// its own setting for the order of its keys; when it lands, this choice can follow it.

export type KeyboardLayout = 'standard' | 'phonetic';
export const KEYBOARD_LAYOUTS: readonly KeyboardLayout[] = ['standard', 'phonetic'];

const key = (workspaceId: number) => `qinqin.scripts.layout.${workspaceId}`;

/** readLayout: the layout chosen on this device for the workspace; standard when none (or no storage). */
export function readLayout(storage: Storage | null, workspaceId: number): KeyboardLayout {
	try {
		return storage?.getItem(key(workspaceId)) === 'phonetic' ? 'phonetic' : 'standard';
	} catch {
		return 'standard';
	}
}

/** writeLayout keeps the choice; the standard layout is the default and is stored as nothing. */
export function writeLayout(storage: Storage | null, workspaceId: number, layout: KeyboardLayout): void {
	try {
		if (layout === 'phonetic') storage?.setItem(key(workspaceId), layout);
		else storage?.removeItem(key(workspaceId));
	} catch {
		// No storage (private mode): the choice lasts for this page only.
	}
}
