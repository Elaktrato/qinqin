// "Not now" on the start offer's placement way (#74, #358 StartOffer): remembered on this device only, per
// workspace (a per-viewer convenience).

export function dismissKey(workspaceId: number): string {
	return `qinqin.placement.dismissed.${workspaceId}`;
}

export function isDismissed(storage: Storage | null, workspaceId: number): boolean {
	try {
		return storage?.getItem(dismissKey(workspaceId)) === '1';
	} catch {
		return false;
	}
}

export function setDismissed(storage: Storage | null, workspaceId: number): void {
	try {
		storage?.setItem(dismissKey(workspaceId), '1');
	} catch {
		// Private mode or denied storage: the offer shows again next visit.
	}
}
