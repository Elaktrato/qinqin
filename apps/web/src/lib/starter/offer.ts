// "Not now" on the start offer's Starter way (#214, #358 StartOffer): remembered on this device only, per
// workspace.

export function starterDismissKey(workspaceId: number): string {
	return `qinqin.starter.dismissed.${workspaceId}`;
}

export function isStarterDismissed(storage: Storage | null, workspaceId: number): boolean {
	try {
		return storage?.getItem(starterDismissKey(workspaceId)) === '1';
	} catch {
		return false;
	}
}

export function setStarterDismissed(storage: Storage | null, workspaceId: number): void {
	try {
		storage?.setItem(starterDismissKey(workspaceId), '1');
	} catch {
		// Private mode or denied storage: the offer shows again next visit.
	}
}
