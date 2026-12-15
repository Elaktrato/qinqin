import { describe, expect, it, vi } from 'vitest';
import type { Course } from '#lib/api/courses.ts';
import { courseHome } from './home';
import { courseState } from './progress';
import { roadmap } from './roadmap';
import { courseVoice, hidesListening, shownCourse } from './shown';
import { testCourse, word } from './testing/course';

/** The test course with a listening lesson in unit `study` (it has a word) and, by choice, no unit test. */
function withListening(test = false): Course {
	const c = testCourse();
	const study = c.sections[1].units[1];
	study.focus = 'listening';
	study.test = test;
	study.lessons.push({ id: 'listening', kind: 'listening' });
	return c;
}

const units = (c: Course) =>
	c.sections.flatMap((s) => s.units.map((u) => `${u.id}:${u.lessons.map((l) => l.id).join(',')}`));
const event = (id: string, ts: string, payload: Record<string, unknown>) => ({
	id,
	workspaceId: 7,
	device: 'web' as const,
	ts,
	type: 'course',
	payload: { course: 'zh-test', ...payload }
});
const lessonFinished = (unit: string, lesson: string, ts: string) =>
	event(`${unit}-${lesson}`, ts, { kind: 'lesson-finished', unit, lesson, score: 1, total: 1, words: [] });

describe('shownCourse (#488): no part with nothing to practise', () => {
	it('keeps the listening lessons of units with words while a voice can speak', () => {
		const c = withListening();
		expect(units(shownCourse(c, true))).toContain('study:words-1,practice,listening');
		expect(hidesListening(c, true)).toBe(false);
	});

	it('leaves the listening lessons out with no voice, and says so', () => {
		const c = withListening();
		expect(units(shownCourse(c, false))).toContain('study:words-1,practice');
		expect(hidesListening(c, false)).toBe(true);
		// The course it came from is not changed.
		expect(units(c)).toContain('study:words-1,practice,listening');
	});

	it('leaves out a focus lesson of a unit without words, then the unit and its section (a fill held from before #488)', () => {
		const shown = shownCourse(testCourse(), true);
		expect(shown.sections.map((s) => s.id)).toEqual(['level-1', 'level-2']);
		expect(units(shown)).not.toContain('sounds:listening');
		// Nothing to say: no voice would bring that lesson back.
		expect(hidesListening(testCourse(), false)).toBe(false);
	});

	it('keeps a unit with a test though it has no lesson left', () => {
		const c = testCourse();
		c.sections[0].units[0].test = true;
		expect(units(shownCourse(c, false))).toContain('sounds:');
	});

	it('a speaking lesson stays with no voice (the learner says the word)', () => {
		const c = testCourse();
		const study = c.sections[1].units[1];
		study.focus = 'speaking';
		study.lessons.push({ id: 'speaking', kind: 'speaking' });
		expect(units(shownCourse(c, false))).toContain('study:words-1,practice,speaking');
	});

	it('returns the same course when nothing is left out', () => {
		const c = testCourse();
		c.sections.shift();
		expect(shownCourse(c, false)).toBe(c);
	});

	it('a unit without a test is done once its shown lessons are, and the counts match what shows', () => {
		const c = shownCourse(withListening(), false);
		const events = [
			lessonFinished('hello', 'script', '2026-12-08T08:00:00Z'),
			lessonFinished('hello', 'words-1', '2026-12-08T08:01:00Z'),
			lessonFinished('hello', 'grammar-shi', '2026-12-08T08:02:00Z'),
			lessonFinished('hello', 'practice', '2026-12-08T08:03:00Z'),
			lessonFinished('hello', 'reading', '2026-12-08T08:04:00Z'),
			event('t', '2026-12-08T08:05:00Z', {
				kind: 'unit-test',
				unit: 'hello',
				score: 1,
				total: 1,
				passed: true,
				early: false
			}),
			lessonFinished('study', 'words-1', '2026-12-08T08:06:00Z'),
			lessonFinished('study', 'practice', '2026-12-08T08:07:00Z')
		];
		const state = courseState(c, { courseEvents: events, known: [] });
		const study = state.sections.flatMap((s) => s.units).find((u) => u.id === 'study')!;
		expect(study.status).toBe('done');
		expect(state.current?.unit).toBe('money');
		const shownStudy = roadmap(c, state)
			.sections.flatMap((s) => s.units)
			.find((u) => u.id === 'study')!;
		expect(shownStudy.lessons.map((l) => [l.kind, l.status])).toEqual([
			['words', 'done'],
			['practice', 'done']
		]);
		const home = courseHome(c, state);
		expect(home.units).toEqual({ done: 2, total: 3 });
		expect(home.next?.href).toBe('/courses/play/zh-test/money/words-1');
	});

	it('the unit words stay as they are', () => {
		const c = withListening();
		c.sections[1].units[1].words.push(word('学生', 106));
		const study = shownCourse(c, false)
			.sections.flatMap((s) => s.units)
			.find((u) => u.id === 'study')!;
		expect(study.words.map((w) => w.key)).toEqual(['学习', '学生']);
	});
});

describe('courseVoice (#488)', () => {
	const session = (aiOn: boolean, settings: Record<string, unknown> = {}) =>
		({ aiVoice: { on: aiOn }, workspaces: { current: { settings } } }) as never;

	it('the AI voice speaks while it is on and the device is online', async () => {
		expect(await courseVoice(session(true), 'zh')).toBe(true);
	});

	it('else the device voice, unless switched off, when the device has one for the language', async () => {
		expect(await courseVoice(session(false), 'zh')).toBe(false);
		vi.stubGlobal('speechSynthesis', { getVoices: () => [{ lang: 'zh-CN', name: 'Tingting' }] });
		try {
			expect(await courseVoice(session(false), 'zh')).toBe(true);
			expect(await courseVoice(session(false), 'ja')).toBe(false);
			expect(await courseVoice(session(false, { audioDeviceVoice: false }), 'zh')).toBe(false);
		} finally {
			vi.unstubAllGlobals();
		}
	});
});
