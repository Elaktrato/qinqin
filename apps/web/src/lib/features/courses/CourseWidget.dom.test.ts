import { cleanup, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('#lib/api/courses.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/api/courses.ts')>()),
	courses: vi.fn(),
	course: vi.fn()
}));
vi.mock('#lib/studycore/data.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/studycore/data.ts')>()),
	loadStudyHistory: vi.fn()
}));

import { course, courses } from '#lib/api/courses.ts';
import type { StudyEvent } from '#lib/events/index.ts';
import { loadStudyHistory } from '#lib/studycore/data.ts';
import { testContext, type TestContext } from '#lib/testing/context.ts';
import { history } from '#lib/testing/study.ts';
import CourseWidget from './CourseWidget.svelte';
import { testCourse } from './testing/course';

let ctx: TestContext;
const ws = { id: 7, language: 'zh', name: '', settings: {}, updatedAt: '' } as never;
const info = {
	id: 'zh-test',
	name: 'Test course',
	version: '1',
	language: 'zh',
	license: 'CC-BY-4.0',
	attribution: 'tests',
	notice: '',
	title: { en: 'Test course' },
	kind: 'base' as const,
	about: {},
	mark: ''
};
const ev = (id: string, payload: Record<string, unknown>): StudyEvent => ({
	id,
	workspaceId: 7,
	device: 'web',
	ts: `2026-11-28T08:00:0${id}Z`,
	type: 'course',
	payload: { course: 'zh-test', ...payload }
});

beforeEach(() => {
	ctx = testContext();
	ctx.session.workspaces.set({ list: [ws], current: ws });
	vi.mocked(courses).mockResolvedValue([info]);
	vi.mocked(course).mockResolvedValue(testCourse());
	vi.mocked(loadStudyHistory).mockResolvedValue(history());
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

describe('Continue course on Home (#225)', () => {
	it('a fresh learner starts the course with one tap', async () => {
		render(CourseWidget, { context: ctx.context });
		await screen.findByRole('heading', { level: 2, name: 'Test course' });
		expect(screen.getByText('Start at the very beginning, one short lesson at a time.')).toBeTruthy();
		// The start unit has only a listening lesson and no words: not on the path, not counted (#488).
		expect(screen.getByRole('link', { name: 'Start: Script' }).getAttribute('href')).toBe(
			'/courses/play/zh-test/hello/script'
		);
		expect(screen.getByRole('link', { name: 'Roadmap' }).getAttribute('href')).toBe('/courses/zh-test');
		expect(screen.getByText('0 of 3 units done · 0 of 5 words met')).toBeTruthy();
	});

	it('midway, it names the section and unit and continues at the next lesson', async () => {
		vi.mocked(loadStudyHistory).mockResolvedValue(
			history({
				courseEvents: [
					ev('2', { kind: 'lesson-finished', unit: 'hello', lesson: 'script', score: 1, total: 1, words: [] })
				]
			})
		);
		render(CourseWidget, { context: ctx.context });
		await screen.findByText('Level 1 · hello');
		expect(screen.getByRole('link', { name: 'Continue: New words 1' }).getAttribute('href')).toBe(
			'/courses/play/zh-test/hello/words-1'
		);
		expect(screen.getByText('0 of 3 units done · 0 of 5 words met')).toBeTruthy();
	});

	it('shows the held course at once and follows a new fill the refresh behind brings', async () => {
		// The held copy (an earlier session) starts with the script lesson; the new fill has none.
		ctx.session.caches.courses.lists.set('zh', [info]);
		ctx.session.caches.courses.courses.set('zh-test', testCourse());
		const refilled = testCourse();
		refilled.fill = 'f2';
		refilled.sections[1].units[0].lessons.shift();
		vi.mocked(course).mockResolvedValue(refilled);
		render(CourseWidget, { context: ctx.context });
		await waitFor(() =>
			expect(screen.getByRole('link', { name: 'Start: New words 1' }).getAttribute('href')).toBe(
				'/courses/play/zh-test/hello/words-1'
			)
		);
		expect(course).toHaveBeenCalledTimes(1);
	});

	it('a finished course points to what comes next', async () => {
		vi.mocked(loadStudyHistory).mockResolvedValue(
			history({
				courseEvents: [ev('1', { kind: 'section-exam', section: 'level-2', score: 1, total: 1, passed: true })]
			})
		);
		render(CourseWidget, { context: ctx.context });
		await screen.findByText('You have finished the course.');
		expect(screen.getByRole('link', { name: 'See what comes next' }).getAttribute('href')).toBe('/courses/zh-test');
	});

	it('shows nothing at all when the language has no course, or the course cannot be read', async () => {
		vi.mocked(courses).mockResolvedValue([]);
		const { container } = render(CourseWidget, { context: ctx.context });
		await waitFor(() => expect(courses).toHaveBeenCalled());
		await new Promise((r) => setTimeout(r, 0));
		expect(container.textContent?.trim()).toBe('');
		cleanup();
		vi.mocked(courses).mockRejectedValue(new TypeError('offline'));
		const again = render(CourseWidget, { context: testContext().context });
		await new Promise((r) => setTimeout(r, 0));
		expect(again.container.textContent?.trim()).toBe('');
	});

	it('with no voice, a listening lesson neither waits as the next step nor keeps its unit open (#488)', async () => {
		const c = testCourse();
		const study = c.sections[1].units[1];
		study.focus = 'listening';
		study.test = false;
		study.lessons.push({ id: 'listening', kind: 'listening' });
		vi.mocked(course).mockResolvedValue(c);
		vi.mocked(loadStudyHistory).mockResolvedValue(
			history({
				courseEvents: [
					ev('1', { kind: 'unit-test', unit: 'hello', score: 1, total: 1, passed: true, early: false }),
					ev('2', {
						kind: 'lesson-finished',
						unit: 'study',
						lesson: 'words-1',
						score: 1,
						total: 1,
						words: []
					}),
					ev('3', {
						kind: 'lesson-finished',
						unit: 'study',
						lesson: 'practice',
						score: 1,
						total: 1,
						words: []
					})
				]
			})
		);
		render(CourseWidget, { context: ctx.context });
		await screen.findByText('Level 2 · money');
		expect(screen.getByRole('link', { name: 'Continue: New words 1' }).getAttribute('href')).toBe(
			'/courses/play/zh-test/money/words-1'
		);
		expect(screen.getByText('2 of 3 units done · 0 of 5 words met')).toBeTruthy();
	});

	it('a learner who knows the first level from their cards may start at the next one, or at the beginning', async () => {
		vi.mocked(loadStudyHistory).mockResolvedValue(history({ known: [101, 102, 103] }));
		vi.spyOn(ctx.session.outbox, 'recordEvent').mockImplementation(
			async (event) => ({ ...event, seq: 1 }) as never
		);
		render(CourseWidget, { context: ctx.context });
		await screen.findByText('Your cards already know 3 of the 3 words before Level 2.');
		expect(screen.getByRole('link', { name: 'Start at the beginning' }).getAttribute('href')).toBe(
			'/courses/play/zh-test/hello/script'
		);
		screen.getByRole('button', { name: 'Start at Level 2' }).click();
		await waitFor(() => expect(ctx.session.outbox.recordEvent).toHaveBeenCalledOnce());
		const recorded = vi.mocked(ctx.session.outbox.recordEvent).mock.calls[0]![0];
		expect(recorded.type).toBe('course');
		expect(recorded.payload).toMatchObject({ kind: 'placement', course: 'zh-test', section: 'level-2' });
	});

	it('knowing a few words of the first level suggests nothing', async () => {
		vi.mocked(loadStudyHistory).mockResolvedValue(history({ known: [101] }));
		render(CourseWidget, { context: ctx.context });
		await screen.findByText('Start at the very beginning, one short lesson at a time.');
		expect(screen.queryByRole('button', { name: /^Start at/ })).toBeNull();
	});
});
