// Opening Home in edit mode from elsewhere (#493): the address `/?edit` (the widgets) or `/?edit=bar` (the bottom
// bar), which the old Settings addresses `?tab=layout` and `?tab=home` now lead to, and the bottom bar's "Edit the
// bar". A link to `/` from Home itself does not mount Home again, so the link also leaves a request on the app context
// (`app.homeEdit`) that Home takes; the address alone covers a fresh load or a bookmark.

export type HomeEditPart = 'widgets' | 'bar';

/** homeEditHref: the address that opens Home in edit mode. */
export function homeEditHref(part: HomeEditPart = 'widgets'): string {
	return part === 'bar' ? '/?edit=bar' : '/?edit';
}

/** parseHomeEdit reads `?edit` from a query string: the part to open, or null for none. */
export function parseHomeEdit(search: string): HomeEditPart | null {
	const value = new URLSearchParams(search).get('edit');
	if (value === null) return null;
	return value === 'bar' ? 'bar' : 'widgets';
}

/** HomeEditRequest: an open request to show Home's edit mode, held until Home takes it. */
export class HomeEditRequest {
	#part = $state<HomeEditPart | null>(null);

	/** ask: Home should open its edit mode at `part`. */
	ask(part: HomeEditPart = 'widgets'): void {
		this.#part = part;
	}

	/** The open request (reactive), or null. */
	get pending(): HomeEditPart | null {
		return this.#part;
	}

	/** take reads and clears the open request. */
	take(): HomeEditPart | null {
		const part = this.#part;
		this.#part = null;
		return part;
	}
}
