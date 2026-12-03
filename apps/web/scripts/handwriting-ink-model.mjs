// A whole character drawn by hand, for the handwriting lookup (#70): each stroke through the writing card's hand
// model (writing-ink-model.mjs: wobble, over- and undershoot, rotation, jitter), then moved and resized a little on its
// own, the whole character distorted (scale, rotation, shear, aspect, position on the pad), the stroke order shuffled
// and some strokes drawn backwards; optionally two strokes joined in one motion or one stroke left out. Pure and
// seeded. Used by make-handwriting-fixtures.mjs and the accuracy test (lib/handwriting/accuracy.test.ts).
import { hand, scale, shift } from './writing-ink-model.mjs';

export { mulberry32 } from './writing-ink-model.mjs';

/** Medians of a stroke-data file (1024 box, y up, baseline 900) in unit coordinates (y down). */
export function unitMedians(data) {
	return data.medians.map((m) => m.map(([x, y]) => ({ x: x / 1024, y: (900 - y) / 1024 })));
}

/**
 * handChar draws `medians` (unit box) as a learner might. Options: `amp` scales every distortion (1 = the default
 * hand), `reverse` is the share of strokes drawn backwards, `shuffle` (default true) mixes the stroke order, `join`
 * joins two strokes that follow each other in the character's order into one motion, `drop` leaves one stroke out
 * (only for characters of four strokes or more).
 */
export function handChar(medians, rnd, { amp = 1, reverse = 0.1, shuffle = true, join = false, drop = false } = {}) {
	const u = (a) => (rnd() * 2 - 1) * a;
	let strokes = medians.map((m) => {
		const ink = hand(m, rnd, { amp: 0.03 * amp, rotDeg: 10 * amp });
		return shift(scale(ink, 1 + u(0.15 * amp)), u(0.04 * amp), u(0.04 * amp));
	});
	if (join && strokes.length >= 2) {
		const i = Math.floor(rnd() * (strokes.length - 1));
		strokes.splice(i, 2, [...strokes[i], ...strokes[i + 1]]);
	}
	if (drop && strokes.length >= 4) strokes.splice(Math.floor(rnd() * strokes.length), 1);
	strokes = strokes.map((s) => (rnd() < reverse ? s.slice().reverse() : s));
	if (shuffle) {
		for (let i = strokes.length - 1; i > 0; i--) {
			const j = Math.floor(rnd() * (i + 1));
			[strokes[i], strokes[j]] = [strokes[j], strokes[i]];
		}
	}
	const size = 0.6 + 0.35 * rnd();
	const rot = (u(6 * amp) * Math.PI) / 180;
	const shear = u(0.12 * amp);
	const aspect = 1 + u(0.15 * amp);
	const tx = u(0.12);
	const ty = u(0.12);
	const cs = Math.cos(rot);
	const sn = Math.sin(rot);
	return strokes.map((s) =>
		s.map((p) => {
			const x = (p.x - 0.5) * aspect + shear * (p.y - 0.5);
			const y = p.y - 0.5;
			return { x: 0.5 + tx + (cs * x - sn * y) * size, y: 0.5 + ty + (sn * x + cs * y) * size };
		})
	);
}
