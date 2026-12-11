// Stage 1 of #213: the learner's pitch line beside the model's, aligned in time. No score is shown to the learner
// from this alone (the issue's UX rule); `distance` and `coverage` say how close and how sure, for the screen to
// phrase kindly.

import { dtw } from './align';
import type { Contour, ContourPoint } from './contour';
import { pathOffset } from './slide';

export interface LinePoint {
	/** Seconds on the model's time line (0 at the model's first voiced frame). */
	time: number;
	/** Semitones relative to that speaker's median; null where unvoiced. */
	st: number | null;
}

export interface Comparison {
	/** The model's line. */
	model: LinePoint[];
	/** The learner's line warped onto the model's time line: one point per model point. */
	learner: LinePoint[];
	/** Mean absolute difference in semitones where both are voiced; null when too little could be compared. */
	distance: number | null;
	/** Share of the model's voiced points where the learner is voiced too (0–1). */
	coverage: number;
	/** Length of each voiced span in seconds (the learner's speed against the model). */
	durations: { model: number; learner: number };
	/** Whether there was enough voice on both sides for the comparison to mean something. */
	sure: boolean;
	/** The one shift (seconds added to the take's time) that best follows the alignment: Align's start (#492). */
	offset: number;
}

/** At least this many points must be compared, and this share of the model covered, to be sure. */
const MIN_COMPARED = 10;
const MIN_COVERAGE = 0.6;

/** The cost of matching two frames: mostly loudness and voicing (where the syllables are), a little pitch. */
function frameCost(a: ContourPoint, b: ContourPoint): number {
	const voicedA = a.st !== null;
	const voicedB = b.st !== null;
	let c = Math.abs(a.level - b.level) / 10;
	if (voicedA !== voicedB) c += 1;
	else if (voicedA && voicedB) c += 0.15 * Math.abs((a.st as number) - (b.st as number));
	return c;
}

/** compareContours: both lines on the model's time line, and how far apart they are. */
export function compareContours(model: Contour, learner: Contour): Comparison {
	const m = model.points;
	const l = learner.points;
	const modelLine = m.map((p) => ({ time: p.time - model.start, st: p.st }));
	const durations = { model: model.end - model.start, learner: learner.end - learner.start };
	const { path } = dtw(m.length, l.length, (i, j) => frameCost(m[i], l[j]));

	const sums = new Float64Array(m.length);
	const counts = new Int32Array(m.length);
	for (const [i, j] of path) {
		const st = l[j].st;
		if (st === null) continue;
		sums[i] += st;
		counts[i]++;
	}
	const learnerLine = modelLine.map((p, i) => ({ time: p.time, st: counts[i] > 0 ? sums[i] / counts[i] : null }));

	let voicedModel = 0;
	let compared = 0;
	let total = 0;
	for (let i = 0; i < m.length; i++) {
		const a = modelLine[i].st;
		if (a === null) continue;
		voicedModel++;
		const b = learnerLine[i].st;
		if (b === null) continue;
		compared++;
		total += Math.abs(a - b);
	}
	const coverage = voicedModel > 0 ? compared / voicedModel : 0;
	const sure = compared >= MIN_COMPARED && coverage >= MIN_COVERAGE;
	return {
		model: modelLine,
		learner: learnerLine,
		distance: compared >= MIN_COMPARED ? total / compared : null,
		coverage,
		durations,
		sure,
		offset: pathOffset(model, learner, path)
	};
}
