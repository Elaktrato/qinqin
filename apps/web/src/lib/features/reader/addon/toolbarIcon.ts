// The add-on's toolbar button (#372): the background paints it with the on/off switch, the add-on's icon when on and
// a dimmed copy (grey, fainter) when off. The pixels are dimmed here; drawing them (OffscreenCanvas) is the
// extension's (apps/extension/src/browser.ts).

/** The add-on's icon, as the manifest names it. */
export const ICON_PATH = 'icon-192.png';
/** The sizes the dimmed copy is drawn at (the toolbar's 16 px and its 2× screens). */
export const ICON_SIZES = [16, 32] as const;
const FAINT = 0.45;

/** dimPixels greys RGBA pixels (Rec. 601 luma) and makes them fainter, in place. */
export function dimPixels(data: Uint8ClampedArray): void {
	for (let i = 0; i + 3 < data.length; i += 4) {
		const y = Math.round(0.299 * data[i] + 0.587 * data[i + 1] + 0.114 * data[i + 2]);
		data[i] = y;
		data[i + 1] = y;
		data[i + 2] = y;
		data[i + 3] = Math.round(data[i + 3] * FAINT);
	}
}

/** The part of `action` the background uses. */
export interface ToolbarAction {
	setIcon(details: { path?: string; imageData?: Record<number, ImageData> }): Promise<void>;
}

/** paintToolbar shows the switch on the button; false when the dimmed copy could not be drawn (the icon stays). */
export async function paintToolbar(
	action: ToolbarAction,
	enabled: boolean,
	dimmed: () => Promise<Record<number, ImageData>>
): Promise<boolean> {
	try {
		if (enabled) await action.setIcon({ path: ICON_PATH });
		else await action.setIcon({ imageData: await dimmed() });
		return true;
	} catch {
		return false;
	}
}
