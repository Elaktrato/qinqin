// The water (#357, design §7): the pure part of the ripples, the koi pond and the course stream. The components
// (RippleMark, LotusMark, KoiField, DoneCheck, ServerRings, CourseStream) draw what these return.

export type Random = () => number;

/**
 * seeded: the canvas boards' mulberry32 (KoiField board), so a seed draws the same pond here as on the board. The
 * seed is folded to an unsigned 32-bit integer.
 */
export function seeded(seed: number): Random {
	let s = Math.trunc(seed) >>> 0;
	return () => {
		s = (s + 0x6d2b79f5) >>> 0;
		let t = s;
		t = Math.imul(t ^ (t >>> 15), t | 1);
		t ^= t + Math.imul(t ^ (t >>> 7), t | 61);
		return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
	};
}

/** The most koi a pond holds (the board's limit). */
export const KOI_MAX = 24;
/** Each koi's opacity is this times 0.7–1.3: very low contrast (between the board's Day 0.22 and Night 0.28). */
const KOI_OPACITY = 0.25;

export interface Koi {
	/** The centre, in the field's units. */
	x: number;
	y: number;
	/** Degrees, 0–360. */
	rotate: number;
	/** 0.55–1.15 of the 64 × 96 drawing. */
	scale: number;
	opacity: number;
	/** The body and spot colours: 0 orange, 1 yellow, 2 pale (each with its spot colour). */
	kind: 0 | 1 | 2;
	/** Which of the three tails and spot patterns. */
	tail: 0 | 1 | 2;
	spot: 0 | 1 | 2;
	/** The slow swim (seconds; the delay is negative, so the pond never starts in step). */
	swim: { duration: number; delay: number };
}

export interface PondRing {
	x: number;
	y: number;
	/** Diameter. */
	d: number;
	opacity: number;
}

export interface Pond {
	koi: Koi[];
	rings: PondRing[];
}

const third = (r: number): 0 | 1 | 2 => Math.min(2, Math.floor(r * 3)) as 0 | 1 | 2;

/**
 * pond: `count` koi (0–24) and half as many sets of three still rings (at least one) on a `width` × `height`
 * field, drawn from `seed` in the board's order (the swim comes last, so the layout matches the board).
 */
export function pond(seed: number, count: number, width: number, height: number): Pond {
	const rnd = seeded(seed);
	const n = Math.max(0, Math.min(KOI_MAX, Math.floor(Number.isFinite(count) ? count : 0)));
	const koi: Koi[] = [];
	for (let i = 0; i < n; i++) {
		const kind = third(rnd());
		koi.push({
			x: Math.round(30 + rnd() * (width - 60)),
			y: Math.round(40 + rnd() * (height - 80)),
			rotate: Math.round(rnd() * 360),
			scale: Number((0.55 + rnd() * 0.6).toFixed(2)),
			opacity: Number((KOI_OPACITY * (0.7 + rnd() * 0.6)).toFixed(3)),
			kind,
			tail: third(rnd()),
			spot: third(rnd()),
			swim: { duration: 0, delay: 0 }
		});
	}
	const rings: PondRing[] = [];
	const sets = Math.max(1, Math.round(n / 2));
	for (let i = 0; i < sets; i++) {
		const x = Math.round(rnd() * width);
		const y = Math.round(rnd() * height);
		[44, 80, 120].forEach((d, j) => rings.push({ x, y, d, opacity: Number((0.16 - j * 0.045).toFixed(3)) }));
	}
	for (const k of koi) {
		const duration = Math.round(14 + rnd() * 8);
		k.swim = { duration, delay: -Math.round(rnd() * duration) };
	}
	return { koi, rings };
}

/** The latest start of a day's ripple: the days start at random within 3.2 s, so they don't run top to bottom. */
export const RIPPLE_MAX_DELAY_MS = 3200;
/** One ring's run (design §7: 1.6 s per ring with a soft ease). */
export const RIPPLE_RING_MS = 1600;

/** rippleDelays: one random start (whole ms, 0–3200) per day. */
export function rippleDelays(n: number, random: Random = Math.random): number[] {
	return Array.from({ length: Math.max(0, n) }, () =>
		Math.min(RIPPLE_MAX_DELAY_MS, Math.max(0, Math.round(random() * RIPPLE_MAX_DELAY_MS)))
	);
}

export interface RippleLook {
	/** The drop in the middle (radius of 34). */
	dot: { r: number; opacity: number };
	/** The three rings' opacities, inner first; 0 = not drawn. */
	rings: [number, number, number];
	/** A vacation day: the first ring dashed, no drop. */
	dashed: boolean;
}

const fix = (n: number, digits: number): number => Number(n.toFixed(digits));

/**
 * rippleRings: how a day looks by its strength (0–1, how much of the day's study; the Main board): a light day one
 * ring, from a half two, a full day three; the drop grows and darkens with it. A vacation day is one dashed ring.
 */
export function rippleRings(strength: number, vacation: boolean): RippleLook {
	const v = Math.max(0, Math.min(1, Number.isFinite(strength) ? strength : 0));
	if (vacation) return { dot: { r: 2.2, opacity: 0 }, rings: [0.4, 0, 0], dashed: true };
	const studied = v > 0;
	const ring = (min: number, base: number, gain: number) => (studied && v >= min ? fix(base + v * gain, 2) : 0);
	return {
		dot: { r: studied ? fix(2.4 + v * 1.6, 1) : 2.2, opacity: studied ? fix(0.55 + v * 0.4, 2) : 0.18 },
		rings: [ring(0.01, 0.22, 0.5), ring(0.5, 0.08, 0.32), ring(0.9, 0.04, 0.18)],
		dashed: false
	};
}

export interface Point {
	x: number;
	y: number;
}

/** streamPath: the course stream (Course board), from 40 above the first point through each point and 90 on. */
export function streamPath(points: readonly Point[]): string {
	if (points.length === 0) return '';
	let prev: Point = { x: points[0].x, y: points[0].y - 40 };
	let d = `M${prev.x} ${prev.y}`;
	for (const p of points) {
		const my = (prev.y + p.y) / 2;
		d += ` C${prev.x} ${my} ${p.x} ${my} ${p.x} ${p.y}`;
		prev = p;
	}
	return `${d} C${prev.x} ${prev.y + 40} ${prev.x} ${prev.y + 60} ${prev.x} ${prev.y + 90}`;
}

/** prefersReducedMotion: the device asks for less motion (false where it cannot be read). */
export function prefersReducedMotion(
	win: Pick<Window, 'matchMedia'> | null | undefined = typeof window === 'undefined' ? null : window
): boolean {
	try {
		return typeof win?.matchMedia === 'function' && win.matchMedia('(prefers-reduced-motion: reduce)').matches;
	} catch {
		return false;
	}
}
