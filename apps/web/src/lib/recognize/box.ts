// The box the person draws around the text of a photo (#467): fractions of the photo (0..1), so it holds at any
// size the photo is shown at. Only what is inside it is sent to be read.

export interface Box {
	x: number;
	y: number;
	w: number;
	h: number;
}

export interface Point {
	x: number;
	y: number;
}

/** The photo's place on the screen (a DOMRect's left, top, width and height). */
export interface Frame {
	left: number;
	top: number;
	width: number;
	height: number;
}

/** The smallest side of a box, as a fraction of the photo: a smaller drag is a tap, not a box. */
export const MIN_BOX = 0.04;
/** One arrow key moves or grows the box by this much of the photo. */
export const STEP = 0.02;

const clamp01 = (v: number): number => Math.min(1, Math.max(0, v));
const round = (v: number): number => Math.round(v * 10000) / 10000;

/** boxFromDrag: the box between two points of a drag over `frame`, kept on the photo; null when it is too small. */
export function boxFromDrag(a: Point, b: Point, frame: Frame): Box | null {
	if (frame.width <= 0 || frame.height <= 0) return null;
	const fx = (x: number) => clamp01((x - frame.left) / frame.width);
	const fy = (y: number) => clamp01((y - frame.top) / frame.height);
	const x1 = Math.min(fx(a.x), fx(b.x));
	const x2 = Math.max(fx(a.x), fx(b.x));
	const y1 = Math.min(fy(a.y), fy(b.y));
	const y2 = Math.max(fy(a.y), fy(b.y));
	if (x2 - x1 < MIN_BOX || y2 - y1 < MIN_BOX) return null;
	return { x: round(x1), y: round(y1), w: round(x2 - x1), h: round(y2 - y1) };
}

/** cropRect: the box in whole pixels of a photo of width × height (no box: the whole photo), at least one pixel. */
export function cropRect(
	box: Box | null,
	width: number,
	height: number
): { sx: number; sy: number; sw: number; sh: number } {
	if (!box) return { sx: 0, sy: 0, sw: width, sh: height };
	const sx = Math.min(width - 1, Math.max(0, Math.floor(box.x * width)));
	const sy = Math.min(height - 1, Math.max(0, Math.floor(box.y * height)));
	const sw = Math.max(1, Math.min(width - sx, Math.round(box.w * width)));
	const sh = Math.max(1, Math.min(height - sy, Math.round(box.h * height)));
	return { sx, sy, sw, sh };
}

/**
 * nudgeBox: the keyboard's way to place the box. An arrow moves it by STEP; with Shift it grows or shrinks it
 * (right and down grow, left and up shrink). It stays on the photo and never gets smaller than MIN_BOX. Null for a
 * key that is not an arrow.
 */
export function nudgeBox(box: Box, key: string, resize: boolean): Box | null {
	const d: Record<string, [number, number]> = {
		ArrowLeft: [-STEP, 0],
		ArrowRight: [STEP, 0],
		ArrowUp: [0, -STEP],
		ArrowDown: [0, STEP]
	};
	const step = d[key];
	if (!step) return null;
	const [dx, dy] = step;
	if (resize) {
		const w = Math.min(1 - box.x, Math.max(MIN_BOX, box.w + dx));
		const h = Math.min(1 - box.y, Math.max(MIN_BOX, box.h + dy));
		return { ...box, w: round(w), h: round(h) };
	}
	const x = Math.min(1 - box.w, Math.max(0, box.x + dx));
	const y = Math.min(1 - box.h, Math.max(0, box.y + dy));
	return { ...box, x: round(x), y: round(y) };
}
