import { appendInk, createPalmGate, toPadUnit } from './ink';
import type { Pt } from './strokes';

/** The parts of a pointer event the pad reads. */
export interface InkPointerEvent {
	pointerId: number;
	isPrimary: boolean;
	pointerType: string;
	button: number;
	clientX: number;
	clientY: number;
	preventDefault(): void;
	getCoalescedEvents?: () => { clientX: number; clientY: number }[];
}

/** The parts of the canvas the pad reads. */
export interface InkSurface {
	getBoundingClientRect(): { left: number; top: number; width: number; height: number };
	setPointerCapture(pointerId: number): void;
}

export interface InkPointerOptions {
	/** The canvas the ink is drawn on, or null before it is mounted. */
	surface: () => InkSurface | null;
	/** False stops new strokes (a finished pad). Default: always on. */
	enabled?: () => boolean;
	/** A finished stroke, in pad units (0..1 across the pad). */
	onStroke: (ink: Pt[]) => void;
	/** The live stroke changed: redraw. */
	onInk: () => void;
}

export interface InkPointer {
	/** The stroke being drawn now (empty between strokes). */
	readonly live: readonly Pt[];
	down(e: InkPointerEvent): void;
	move(e: InkPointerEvent): void;
	up(e: InkPointerEvent): void;
	cancel(e: InkPointerEvent): void;
	/** Drop the stroke in progress without reporting it. */
	reset(): void;
}

/**
 * One pen on a pad: follows a single pointer from down to up, with palm rejection
 * (createPalmGate), coalesced moves and pointer capture, and hands each finished stroke to
 * onStroke. The search handwriting pad and the writing card's pad share it.
 */
export function createInkPointer(options: InkPointerOptions): InkPointer {
	const acceptsDown = createPalmGate();
	const enabled = options.enabled ?? (() => true);
	let live: Pt[] = [];
	let active: number | null = null;

	return {
		get live() {
			return live;
		},
		down(e) {
			const surface = options.surface();
			if (!enabled() || surface === null) return;
			// A pointer whose up/cancel never arrived (failed capture) must not wedge the pad.
			if (active !== null) {
				if (e.pointerId !== active) return;
				active = null;
				live = [];
			}
			if (!acceptsDown(e)) return;
			e.preventDefault();
			active = e.pointerId;
			try {
				surface.setPointerCapture(e.pointerId);
			} catch {
				// Synthetic or already-released pointer: drawing still works.
			}
			live = [];
			appendInk(live, toPadUnit(e.clientX, e.clientY, surface.getBoundingClientRect()));
			options.onInk();
		},
		move(e) {
			const surface = options.surface();
			if (e.pointerId !== active || surface === null) return;
			const rect = surface.getBoundingClientRect();
			const batch = typeof e.getCoalescedEvents === 'function' ? e.getCoalescedEvents() : [];
			for (const c of batch.length > 0 ? batch : [e]) appendInk(live, toPadUnit(c.clientX, c.clientY, rect));
			options.onInk();
		},
		up(e) {
			const surface = options.surface();
			if (e.pointerId !== active || surface === null) return;
			active = null;
			appendInk(live, toPadUnit(e.clientX, e.clientY, surface.getBoundingClientRect()));
			const ink = live;
			live = [];
			options.onStroke(ink);
			options.onInk();
		},
		cancel(e) {
			if (e.pointerId !== active) return;
			active = null;
			live = [];
			options.onInk();
		},
		reset() {
			active = null;
			live = [];
		}
	};
}
