// Drawing the side-by-side view (#492) on a canvas at its real pixel size. The colours come from the page (the
// theme's tokens, or the system colours in forced-colors mode) and the two voices differ by more than colour: the
// model is a hollow wave with a dashed pitch line, the take a filled wave with a solid, thicker one.

import type { Contour } from './contour';
import { timeToX, type Axis } from './slide';
import { columns, type Waveform } from './waveform';

export interface Ink {
	model: string;
	take: string;
	/** The middle line and the play head. */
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

function begin(ctx: CanvasRenderingContext2D, size: Size): void {
	ctx.setTransform(size.dpr, 0, 0, size.dpr, 0, 0);
	ctx.clearRect(0, 0, size.width, size.height);
	ctx.globalAlpha = 1;
	ctx.setLineDash([]);
	ctx.lineCap = 'round';
	ctx.lineJoin = 'round';
}

function midline(ctx: CanvasRenderingContext2D, size: Size, ink: Ink): void {
	ctx.strokeStyle = ink.rule;
	ctx.globalAlpha = 0.5;
	ctx.lineWidth = 1;
	ctx.beginPath();
	ctx.moveTo(0, Math.round(size.height / 2) + 0.5);
	ctx.lineTo(size.width, Math.round(size.height / 2) + 0.5);
	ctx.stroke();
	ctx.globalAlpha = 1;
}

/** The wave, one column per CSS pixel: filled (the take) or as an outline (the model). */
function wave(ctx: CanvasRenderingContext2D, size: Size, w: Waveform, shift: number, axis: Axis, colour: string, filled: boolean): void {
	const cols = Math.max(1, Math.round(size.width));
	const c = columns(w, axis.from - shift, axis.to - shift, cols);
	const half = size.height / 2 - 2;
	const scale = w.peak > 0 ? half / w.peak : 0;
	const mid = size.height / 2;
	ctx.beginPath();
	for (let p = 0; p < cols; p++) ctx[p === 0 ? 'moveTo' : 'lineTo'](p + 0.5, mid - c.max[p] * scale);
	for (let p = cols - 1; p >= 0; p--) ctx.lineTo(p + 0.5, mid - c.min[p] * scale);
	ctx.closePath();
	if (filled) {
		ctx.fillStyle = colour;
		ctx.globalAlpha = 0.45;
		ctx.fill();
		ctx.globalAlpha = 1;
	} else {
		ctx.strokeStyle = colour;
		ctx.lineWidth = 1;
		ctx.stroke();
	}
}

/** A pitch line with a break wherever the voice is unvoiced. */
function pitch(ctx: CanvasRenderingContext2D, size: Size, c: Contour, shift: number, axis: Axis, top: number, colour: string, model: boolean): void {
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
	wave: Waveform;
	contour: Contour | null;
	/** Seconds added to the clip's time (0 for the model). */
	shift: number;
	axis: Axis;
	/** The pitch scale shared by both tracks, or null to leave the pitch line out. */
	top: number | null;
	/** The play head on the model's time line, or null. */
	head: number | null;
}

/** drawTrack: one voice's wave, and its pitch line over it. */
export function drawTrack(ctx: CanvasRenderingContext2D, size: Size, ink: Ink, d: TrackDrawing): void {
	begin(ctx, size);
	midline(ctx, size, ink);
	const colour = d.track === 'model' ? ink.model : ink.take;
	wave(ctx, size, d.wave, d.shift, d.axis, colour, d.track === 'take');
	if (d.top !== null && d.contour) pitch(ctx, size, d.contour, d.shift, d.axis, d.top, colour, d.track === 'model');
	playhead(ctx, size, d.head, d.axis, ink);
}

export interface OverlayDrawing {
	model: Contour | null;
	take: Contour | null;
	shift: number;
	axis: Axis;
	head: number | null;
}

/** drawOverlay: both pitch lines on one track, the take shifted. */
export function drawOverlay(ctx: CanvasRenderingContext2D, size: Size, ink: Ink, d: OverlayDrawing): void {
	begin(ctx, size);
	midline(ctx, size, ink);
	const top = pitchScale(d.model, d.take);
	if (d.model) pitch(ctx, size, d.model, 0, d.axis, top, ink.model, true);
	if (d.take) pitch(ctx, size, d.take, d.shift, d.axis, top, ink.take, false);
	playhead(ctx, size, d.head, d.axis, ink);
}
