// "Not now" on the start offer's Starter way (#214, #358 StartOffer): remembered on this device only, per
// workspace.

/** The localStorage key of the Starter offer's "Not now" for a workspace. */
export function starterDismissKey(workspaceId: number): string {
	return `qinqin.starter.dismissed.${workspaceId}`;
}

/** Whether the Starter offer was dismissed in this workspace on this device; false when storage cannot be read. */
export function isStarterDismissed(storage: Storage | null, workspaceId: number): boolean {
	try {
		return storage?.getItem(starterDismissKey(workspaceId)) === '1';
	} catch {
		return false;
	}
}

/** Remembers the Starter offer's "Not now" for the workspace on this device; a storage failure is ignored. */
export function setStarterDismissed(storage: Storage | null, workspaceId: number): void {
	try {
		storage?.setItem(starterDismissKey(workspaceId), '1');
	} catch {
		// Private mode or denied storage: the offer shows again next visit.
	}
}
