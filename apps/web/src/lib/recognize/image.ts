// The photo as it is sent to be read (#467): upright (the camera's rotation applied), cut to the box the person drew,
// at most READ_EDGE pixels on its long side, re-encoded as a JPEG on the device. Re-encoding drops the photo's
// metadata (the place it was taken, the camera) before anything leaves the device; the server drops it again.

import { cropRect, type Box } from './box';

/** The long edge of a photo sent to be read: the server shrinks to 2576 px for the AI anyway. */
export const READ_EDGE = 3000;
const QUALITY = 0.92;

/** scaledSize: width × height with the long edge capped at `edge`, never enlarged. */
export function scaledSize(width: number, height: number, edge = READ_EDGE): { width: number; height: number } {
	const long = Math.max(width, height);
	if (long <= edge) return { width, height };
	const k = edge / long;
	return { width: Math.max(1, Math.round(width * k)), height: Math.max(1, Math.round(height * k)) };
}

/** preparePhoto: the part of `photo` inside `box` (null: all of it) as a JPEG; rejects a picture the browser cannot open. */
export async function preparePhoto(photo: Blob, box: Box | null): Promise<Blob> {
	const bitmap = await createImageBitmap(photo, { imageOrientation: 'from-image' });
	try {
		const { sx, sy, sw, sh } = cropRect(box, bitmap.width, bitmap.height);
		const { width, height } = scaledSize(sw, sh);
		const canvas = document.createElement('canvas');
		canvas.width = width;
		canvas.height = height;
		const ctx = canvas.getContext('2d');
		if (!ctx) throw new Error('no canvas');
		ctx.drawImage(bitmap, sx, sy, sw, sh, 0, 0, width, height);
		const blob = await new Promise<Blob | null>((ok) => canvas.toBlob(ok, 'image/jpeg', QUALITY));
		if (!blob) throw new Error('encode failed');
		return blob;
	} finally {
		bitmap.close();
	}
}
