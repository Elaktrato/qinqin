// The course stream (#360, Course board; design §7): a unit's lessons and its test as steps along the stream, and
// where each step sits. Pure; the roadmap draws it with the library's CourseStream and StreamStep.

import type { IconName } from '#lib/ui/index.ts';
import { t } from '#lib/i18n/index.ts';
import type { RoadmapLesson, RoadmapUnit } from './roadmap';

export type StreamState = 'done' | 'current' | 'open' | 'locked' | 'test';

export interface StreamItem {
	key: string;
	label: string;
	state: StreamState;
	href: string | null;
	icon: IconName;
}

const ICON: Record<RoadmapLesson['kind'], IconName> = {
	words: 'words',
	script: 'draw',
	grammar: 'grammar',
	practice: 'repeat',
	listening: 'sound',
	speaking: 'sound',
	reading: 'reader',
	note: 'idea',
	build: 'contents'
};

const STATE: Record<RoadmapLesson['status'], StreamState> = {
	done: 'done',
	next: 'current',
	unlocked: 'open',
	locked: 'locked'
};

function step(lesson: RoadmapLesson): StreamItem {
	return {
		key: lesson.id,
		label: lesson.label,
		state: STATE[lesson.status],
		href: lesson.href,
		icon: ICON[lesson.kind] ?? 'play'
	};
}

/** streamSteps: the unit's lessons, its catch-up lessons, then its test (to take, or done once passed). */
export function streamSteps(unit: RoadmapUnit): StreamItem[] {
	const out = [...unit.lessons, ...unit.catchUp].map(step);
	if (unit.test)
		out.push({ key: 'test', label: t('courses.stream.test'), state: 'test', href: unit.test, icon: 'test' });
	else if (unit.testPassed)
		out.push({ key: 'test', label: t('courses.stream.test'), state: 'done', href: null, icon: 'test' });
	return out;
}

/** The stream's drawing width and the room per step, in px. */
export const STREAM_WIDTH = 300;
export const STREAM_STEP = 104;
const ZIGZAG = [0.2, 0.5, 0.8, 0.5];

/** streamLayout: the middle of each step (left, middle, right, middle, …) and the stream's height. */
export function streamLayout(n: number): { points: { x: number; y: number }[]; height: number } {
	const points = Array.from({ length: n }, (_, i) => ({
		x: Math.round(ZIGZAG[i % ZIGZAG.length] * STREAM_WIDTH),
		y: STREAM_STEP / 2 + i * STREAM_STEP
	}));
	return { points, height: n * STREAM_STEP };
}
