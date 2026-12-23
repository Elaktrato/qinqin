// "Not now" on the start offer's placement way (#74, #358 StartOffer): remembered on this device only, per
// workspace (a per-viewer convenience).

/** The localStorage key of the placement offer's "Not now" for a workspace. */
export function dismissKey(workspaceId: number): string {
	return `qinqin.placement.dismissed.${workspaceId}`;
}

/** Whether the placement offer was dismissed in this workspace on this device; false when storage cannot be read. */
export function isDismissed(storage: Storage | null, workspaceId: number): boolean {
	try {
		return storage?.getItem(dismissKey(workspaceId)) === '1';
	} catch {
		return false;
	}
}

/** Remembers the placement offer's "Not now" for the workspace; a storage failure is ignored. */
export function setDismissed(storage: Storage | null, workspaceId: number): void {
	try {
		storage?.setItem(dismissKey(workspaceId), '1');
	} catch {
		// Private mode or denied storage: the offer shows again next visit.
	}
}
