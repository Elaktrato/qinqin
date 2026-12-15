// Drawing the comparison view (#492) on a canvas at its real pixel size: each voice as a row of rounded bars like a
// messenger's voice message (the owner's reference), on one time line. The colours come from the page (the theme's
// tokens, or the system colours in forced-colors mode) and the two voices differ by more than colour: each stacked
// row has its own label, and on top of each other the model's bars are outlines and the take's are filled. While a
// clip plays, the bars already heard are drawn full and the rest faded (a moving play head; none with reduced
// motion). The pitch lines are optional: the model's dashed, the take's solid and thicker.

import type { Contour } from './contour';
import { timeToX, type Axis } from './slide';
import { BAR_WIDTH } from './waveform';

export interface Ink {
	model: string;
	take: string;
	/** The play head. */
	rule: string;
}

export interface Size {
	/** CSS pixels, and the device pixel ratio. */
	width: number;
	height: number;
	dpr: number;
}

/** At least ±6 semitones, so a nearly flat line looks flat rather than magnified (as PitchLines). */
export function pitchScale(...contours: (Contour | null)[]): number {
	let top = 6;
	for (const c of contours) for (const p of c?.points ?? []) if (p.st !== null) top = Math.max(top, Math.abs(p.st));
	return top;
}

/** The shortest bar, so a silent stretch inside a clip still reads as part of it (a messenger's dotted line). */
const MIN_BAR = 3;
/** How faded the bars not yet heard are while a clip plays. */
const UNHEARD = 0.35;

/** heard: whether the bar starting at `start` (seconds on the model's line, `step` long) has played by `head`. */
export function heard(start: number, step: number, head: number | null): boolean {
	return head !== null && start + step / 2 <= head;
}

function begin(ctx: CanvasRenderingContext2D, size: Size): void {
	ctx.setTransform(size.dpr, 0, 0, size.dpr, 0, 0);
	ctx.clearRect(0, 0, size.width, size.height);
	ctx.globalAlpha = 1;
	ctx.setLineDash([]);
	ctx.lineCap = 'round';
	ctx.lineJoin = 'round';
}

function pill(ctx: CanvasRenderingContext2D, x: number, y: number, w: number, h: number): void {
	ctx.beginPath();
	if (typeof ctx.roundRect === 'function') ctx.roundRect(x, y, w, h, w / 2);
	else ctx.rect(x, y, w, h);
}

export interface Voice {
	/** Levels 0–1, one per `step` seconds from the clip's start (waveform.ts bars). */
	bars: Float32Array;
	contour: Contour | null;
}

interface BarStyle {
	colour: string;
	filled: boolean;
	/** The alpha of a bar drawn full. */
	alpha: number;
}

/** The bars of one voice, `shift` seconds along the model's line; the heard ones full while it plays. */
function voiceBars(
	ctx: CanvasRenderingContext2D,
	size: Size,
	levels: Float32Array,
	step: number,
	shift: number,
	axis: Axis,
	head: number | null,
	style: BarStyle
): void {
	const span = axis.to - axis.from;
	if (!(span > 0) || !(step > 0)) return;
	const stepPx = (step / span) * size.width;
	const w = Math.max(1, Math.min(BAR_WIDTH, stepPx * 0.6));
	const room = Math.max(MIN_BAR, size.height - 6);
	ctx.lineWidth = 1.25;
	for (let k = 0; k < levels.length; k++) {
		const start = shift + k * step;
		const x = timeToX(start, size.width, axis) + (stepPx - w) / 2;
		if (x + w < 0 || x > size.width) continue;
		const h = Math.max(MIN_BAR, levels[k] * room);
		ctx.globalAlpha = style.alpha * (head === null || heard(start, step, head) ? 1 : UNHEARD);
		pill(ctx, x, (size.height - h) / 2, w, h);
		if (style.filled) {
			ctx.fillStyle = style.colour;
			ctx.fill();
		} else {
			ctx.strokeStyle = style.colour;
			ctx.stroke();
		}
	}
	ctx.globalAlpha = 1;
}

/** A pitch line with a break wherever the voice is unvoiced. */
function pitch(
	ctx: CanvasRenderingContext2D,
	size: Size,
	c: Contour,
	shift: number,
	axis: Axis,
	top: number,
	colour: string,
	model: boolean
): void {
	const pad = 4;
	const y = (st: number) => size.height / 2 - (st / top) * (size.height / 2 - pad);
	ctx.strokeStyle = colour;
	ctx.lineWidth = model ? 2 : 3;
	ctx.setLineDash(model ? [5, 4] : []);
	ctx.beginPath();
	let open = false;
	for (const p of c.points) {
		if (p.st === null) {
			open = false;
			continue;
		}
		const x = timeToX(p.time + shift, size.width, axis);
		if (open) ctx.lineTo(x, y(p.st));
		else ctx.moveTo(x, y(p.st));
		open = true;
	}
	ctx.stroke();
	ctx.setLineDash([]);
}

function playhead(ctx: CanvasRenderingContext2D, size: Size, at: number | null, axis: Axis, ink: Ink): void {
	if (at === null) return;
	const x = timeToX(at, size.width, axis);
	if (x < 0 || x > size.width) return;
	ctx.strokeStyle = ink.rule;
	ctx.lineWidth = 2;
	ctx.beginPath();
	ctx.moveTo(x, 0);
	ctx.lineTo(x, size.height);
	ctx.stroke();
}

export interface TrackDrawing {
	track: 'model' | 'take';
	voice: Voice;
	/** Seconds each bar stands for. */
	step: number;
	/** Seconds added to the clip's time (0 for the model). */
	shift: number;
	axis: Axis;
	/** The pitch scale shared by both rows, or null to leave the pitch line out. */
	top: number | null;
	/** The play head on the model's time line, or null. */
	head: number | null;
}

/** drawTrack: one voice's bars in its own row, and its pitch line over them when asked for. */
export function drawTrack(ctx: CanvasRenderingContext2D, size: Size, ink: Ink, d: TrackDrawing): void {
	begin(ctx, size);
	const colour = d.track === 'model' ? ink.model : ink.take;
	voiceBars(ctx, size, d.voice.bars, d.step, d.shift, d.axis, d.head, { colour, filled: true, alpha: 1 });
	if (d.top !== null && d.voice.contour)
		pitch(ctx, size, d.voice.contour, d.shift, d.axis, d.top, colour, d.track === 'model');
	playhead(ctx, size, d.head, d.axis, ink);
}

export interface OverlayDrawing {
	model: Voice;
	take: Voice;
	step: number;
	shift: number;
	axis: Axis;
	/** Draw both pitch lines over the bars. */
	pitch: boolean;
	head: number | null;
}

/** drawOverlay: both voices on one row: the model's bars as outlines, the take's filled and see-through over them. */
export function drawOverlay(ctx: CanvasRenderingContext2D, size: Size, ink: Ink, d: OverlayDrawing): void {
	begin(ctx, size);
	voiceBars(ctx, size, d.model.bars, d.step, 0, d.axis, d.head, { colour: ink.model, filled: false, alpha: 1 });
	voiceBars(ctx, size, d.take.bars, d.step, d.shift, d.axis, d.head, { colour: ink.take, filled: true, alpha: 0.6 });
	if (d.pitch) {
		const top = pitchScale(d.model.contour, d.take.contour);
		if (d.model.contour) pitch(ctx, size, d.model.contour, 0, d.axis, top, ink.model, true);
		if (d.take.contour) pitch(ctx, size, d.take.contour, d.shift, d.axis, top, ink.take, false);
	}
	playhead(ctx, size, d.head, d.axis, ink);
}
