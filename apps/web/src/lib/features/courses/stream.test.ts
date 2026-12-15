import { describe, expect, it } from 'vitest';
import type { RoadmapUnit } from './roadmap';
import { STREAM_STEP, STREAM_WIDTH, streamLayout, streamSteps } from './stream';

function unit(over: Partial<RoadmapUnit> = {}): RoadmapUnit {
	return {
		id: 'u1',
		title: 'At the market',
		status: 'current',
		current: true,
		skipped: false,
		testPassed: false,
		next: 'words-2',
		lessons: [
			{ id: 'words-1', kind: 'words', label: 'New words 1', status: 'done', started: true, href: '/c/1' },
			{ id: 'words-2', kind: 'words', label: 'New words 2', status: 'next', started: false, href: '/c/2' },
			{ id: 'grammar', kind: 'grammar', label: 'Grammar', status: 'unlocked', started: false, href: '/c/3' },
			{ id: 'reading', kind: 'reading', label: 'Reading', status: 'locked', started: false, href: null }
		],
		catchUp: [],
		words: 12,
		test: '/c/test',
		skippedWords: [],
		milestones: [],
		...over
	};
}

describe('streamSteps (#360, Course board)', () => {
	it('maps lessons to steps: done, current, open, locked; then the unit test', () => {
		const steps = streamSteps(unit());
		expect(steps.map((s) => [s.label, s.state, s.href])).toEqual([
			['New words 1', 'done', '/c/1'],
			['New words 2', 'current', '/c/2'],
			['Grammar', 'open', '/c/3'],
			['Reading', 'locked', null],
			['Unit test', 'test', '/c/test']
		]);
		expect(steps[2].icon).toBe('grammar');
	});
	it('a passed test is done; a unit without a test has no test step; catch-up lessons come after the lessons', () => {
		const passed = streamSteps(unit({ test: null, testPassed: true }));
		expect(passed.at(-1)).toMatchObject({ state: 'done', href: null });
		expect(streamSteps(unit({ test: null })).some((s) => s.key === 'test')).toBe(false);
		const withCatchUp = streamSteps(
			unit({
				test: null,
				catchUp: [
					{
						id: 'catch-up-1',
						kind: 'words',
						label: 'Catch-up 1',
						status: 'next',
						started: false,
						href: '/c/cu'
					}
				]
			})
		);
		expect(withCatchUp.at(-1)).toMatchObject({ label: 'Catch-up 1', state: 'current', href: '/c/cu' });
	});
	it('the done count is the done lessons of the unit', () => {
		expect(streamSteps(unit()).filter((s) => s.state === 'done')).toHaveLength(1);
	});
});

describe('streamLayout', () => {
	it('zigzags left, middle, right, middle down the stream, one step apart', () => {
		const { points, height } = streamLayout(5);
		expect(points.map((p) => p.x)).toEqual([0.2, 0.5, 0.8, 0.5, 0.2].map((f) => Math.round(f * STREAM_WIDTH)));
		expect(points.map((p) => p.y)).toEqual([0, 1, 2, 3, 4].map((i) => STREAM_STEP / 2 + i * STREAM_STEP));
		expect(height).toBe(5 * STREAM_STEP);
		expect(streamLayout(0)).toEqual({ points: [], height: 0 });
	});
});
