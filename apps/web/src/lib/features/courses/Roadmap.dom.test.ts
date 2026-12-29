import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('$app/state', () => import('#lib/testing/appState.svelte.ts'));
vi.mock('$app/navigation', () => ({ goto: vi.fn() }));
vi.mock('#lib/api/courses.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/api/courses.ts')>()),
	courses: vi.fn(),
	course: vi.fn()
}));
vi.mock('#lib/studycore/data.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/studycore/data.ts')>()),
	loadStudyHistory: vi.fn()
}));
vi.mock('./cards', async (importOriginal) => ({
	...(await importOriginal<typeof import('./cards')>()),
	markCourseKnown: vi.fn(async () => undefined),
	addCourseCards: vi.fn(async () => [])
}));
vi.mock('./lessonData', async (importOriginal) => ({
	...(await importOriginal<typeof import('./lessonData')>()),
	loadWordInfo: vi.fn(async () => new Map()),
	loadCharacterInfo: vi.fn(async () => new Map())
}));
vi.mock('./shown', async (importOriginal) => ({
	...(await importOriginal<typeof import('./shown')>()),
	courseVoice: vi.fn(async () => false)
}));

import { course, courses } from '#lib/api/courses.ts';
import type { StudyEvent } from '#lib/events/index.ts';
import { loadStudyHistory } from '#lib/studycore/data.ts';
import { testContext, type TestContext } from '#lib/testing/context.ts';
import { history } from '#lib/testing/study.ts';
import { addCourseCards, markCourseKnown } from './cards';
import { primaryActions } from '#lib/ui/testing/primary.ts';
import { courseGlosses, loadWordInfo } from './lessonData';
import Roadmap from './Roadmap.svelte';
import { courseVoice } from './shown';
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

describe('the course roadmap (#222)', () => {
	it('shows the course, the current unit as a stream with Continue as the one primary, and every section and unit with its state', async () => {
		render(Roadmap, { props: { courseId: null }, context: ctx.context });
		await screen.findByRole('heading', { level: 1, name: 'Test course' });
		expect(screen.getByText('0 of 5 words met')).toBeTruthy();
		// The start unit has only a listening lesson and no words: nothing to practise, so it is not on the path (#488).
		const go = screen.getByRole('link', { name: 'Continue: hello · Script' });
		expect(go.getAttribute('href')).toBe('/courses/play/zh-test/hello/script');
		expect(primaryActions(document.body)).toEqual([go]);
		expect(screen.getAllByRole('heading', { level: 2 }).map((h) => h.textContent?.trim())).toEqual([
			'hello',
			'Level 1 · 1',
			'Level 2 · 2'
		]);
		// The current unit's steps on the stream, named with their state; the current one is the step.
		const step = screen.getByRole('link', { name: 'Script, Next' });
		expect(step.getAttribute('aria-current')).toBe('step');
		expect(step.getAttribute('href')).toBe('/courses/play/zh-test/hello/script');
		// A locked unit: its row shows it on the stream, where its test can be taken. Its section says Locked once;
		// the row does not repeat it (a course of 40 units printed it 50 times).
		const study = screen.getByRole('button', { name: /^study/ });
		expect(study.textContent).not.toContain('Locked');
		expect(study.textContent).toContain('2 lessons · 1 word');
		await fireEvent.click(study);
		expect(await screen.findByRole('heading', { level: 2, name: 'study' })).toBeTruthy();
		expect(screen.getByRole('link', { name: 'Unit test, Not taken yet' }).getAttribute('href')).toBe(
			'/courses/play/zh-test/study/test'
		);
		expect(screen.getAllByRole('link', { name: 'Take the section exam' })).toHaveLength(2);
		// A fresh learner may find their place (#224).
		expect(screen.getByRole('link', { name: 'Already know some? Find your place' }).getAttribute('href')).toBe(
			'/courses/play/zh-test/section/level-1/placement'
		);
	});

	it("prefetches the current and next unit's words into the workspace's session glosses", async () => {
		render(Roadmap, { props: { courseId: null }, context: ctx.context });
		await screen.findByRole('heading', { level: 1, name: 'Test course' });
		await waitFor(() => expect(vi.mocked(loadWordInfo)).toHaveBeenCalled());
		const held = vi.mocked(loadWordInfo).mock.calls.at(-1)?.[3];
		expect(held).toBe(courseGlosses(ctx.session.caches.courses, ws, ctx.session.dictionaries.prefs(ws).order));
	});

	it('after the last section, a short guide to free study (#225)', async () => {
		vi.mocked(loadStudyHistory).mockResolvedValue(
			history({
				courseEvents: [ev('1', { kind: 'section-exam', section: 'level-2', score: 1, total: 1, passed: true })]
			})
		);
		ctx.session.features.set({ list: [{ id: 'reader', enabled: false }], status: 'ready' });
		render(Roadmap, { props: { courseId: null }, context: ctx.context });
		const guide = await screen.findByTestId('course-graduation');
		expect(within(guide).getByRole('heading', { level: 2, name: 'What comes next' })).toBeTruthy();
		expect(
			within(guide)
				.getAllByRole('link')
				.map((a) => [a.querySelector('.label')?.textContent?.trim(), a.getAttribute('href')])
		).toEqual([
			['Your decks', '/flashcards'],
			['Level sessions', '/study'],
			['Grammar', '/grammar']
		]);
	});

	it('no guide while units are left', async () => {
		render(Roadmap, { props: { courseId: null }, context: ctx.context });
		await screen.findByRole('heading', { level: 1, name: 'Test course' });
		expect(screen.queryByTestId('course-graduation')).toBeNull();
	});

	it('says so when the language has no course', async () => {
		vi.mocked(courses).mockResolvedValue([]);
		render(Roadmap, { props: { courseId: null }, context: ctx.context });
		await screen.findByText('There is no course for this language yet.');
	});

	it('marks the words of skipped units known once, and offers them as cards', async () => {
		vi.mocked(loadStudyHistory).mockResolvedValue(
			history({ courseEvents: [ev('1', { kind: 'placement', section: 'level-2' })] })
		);
		render(Roadmap, { props: { courseId: null }, context: ctx.context });
		await screen.findByRole('heading', { level: 1, name: 'Test course' });
		await waitFor(() => expect(markCourseKnown).toHaveBeenCalledTimes(1));
		expect(vi.mocked(markCourseKnown).mock.calls[0][3]).toEqual(['你好', '谢谢', '学习']);
		const hello = screen.getByRole('button', { name: /^hello/ });
		expect(hello.textContent).toContain('Skipped');
		await fireEvent.click(hello);
		(await screen.findByRole('button', { name: 'Add these as cards' })).click();
		await waitFor(() => expect(addCourseCards).toHaveBeenCalledTimes(1));
		expect(vi.mocked(addCourseCards).mock.calls[0][3].map((w) => (w as unknown as { key: string }).key)).toEqual([
			'你好',
			'谢谢'
		]);
		await screen.findByText('These words already have cards.');
	});

	it('shows the held course at once on a second visit, without waiting for the server', async () => {
		render(Roadmap, { props: { courseId: null }, context: ctx.context });
		await screen.findByRole('heading', { level: 1, name: 'Test course' });
		cleanup();
		vi.mocked(course).mockReturnValue(new Promise(() => {}));
		vi.mocked(courses).mockReturnValue(new Promise(() => {}));
		render(Roadmap, { props: { courseId: null }, context: ctx.context });
		await screen.findByRole('heading', { level: 1, name: 'Test course' });
	});
});

describe('the koi pond of the course (#357)', () => {
	it('is a band after the course credits, never behind the text, hidden from screen readers', async () => {
		render(Roadmap, { props: { courseId: null }, context: ctx.context });
		await screen.findByRole('heading', { level: 1, name: 'Test course' });
		const pond = (await waitFor(() => document.querySelector('.roadmap .pond'))) as HTMLElement;
		expect(pond.getAttribute('aria-hidden')).toBe('true');
		expect(
			document.querySelector('.credits')!.compareDocumentPosition(pond) & Node.DOCUMENT_POSITION_FOLLOWING
		).toBeTruthy();
		// Nothing but the pond in its band: no text and no control sits over the koi.
		expect(pond.textContent?.trim()).toBe('');
		const field = pond.querySelector('.koi-field') as HTMLElement;
		expect(field.querySelectorAll('.koi')).toHaveLength(5);
		expect(document.querySelectorAll('.koi-field')).toHaveLength(1);
	});

	it('the setting hides the koi; "Ripples and movement" off keeps them still', async () => {
		ctx.app.theme.setPreview({ ...ctx.app.theme.appearance, koi: true, waterMotion: false });
		const { unmount } = render(Roadmap, { props: { courseId: null }, context: ctx.context });
		await screen.findByRole('heading', { level: 1, name: 'Test course' });
		await waitFor(() => expect(document.querySelector('.koi-field')).not.toBeNull());
		expect(document.querySelector('.koi-field.swim')).toBeNull();
		unmount();
		ctx.app.theme.setPreview({ ...ctx.app.theme.appearance, koi: false });
		render(Roadmap, { props: { courseId: null }, context: ctx.context });
		await screen.findByText(/Test course ·/);
		expect(document.querySelector('.koi-field')).toBeNull();
		ctx.app.theme.setPreview(null);
	});
});

describe('listening without a voice (#488)', () => {
	/** The test course with a listening lesson in the unit `study`, which has no test. */
	function withListening() {
		const c = testCourse();
		const study = c.sections[1].units[1];
		study.focus = 'listening';
		study.test = false;
		study.lessons.push({ id: 'listening', kind: 'listening' });
		return c;
	}
	const finished = (id: string, unit: string, lesson: string) =>
		ev(id, { kind: 'lesson-finished', unit, lesson, score: 1, total: 1, words: [] });

	it('leaves the listening lesson out of the path and its count, and says once where a voice comes from', async () => {
		vi.mocked(course).mockResolvedValue(withListening());
		vi.mocked(loadStudyHistory).mockResolvedValue(
			history({
				courseEvents: [
					ev('1', { kind: 'unit-test', unit: 'hello', score: 1, total: 1, passed: true, early: true }),
					finished('2', 'study', 'words-1')
				]
			})
		);
		render(Roadmap, { props: { courseId: null }, context: ctx.context });
		await screen.findByRole('heading', { level: 2, name: 'study' });
		expect(screen.getByText('1 / 2')).toBeTruthy();
		expect(screen.queryByRole('link', { name: /^Listening/ })).toBeNull();
		expect(screen.queryByRole('img', { name: /^Listening/ })).toBeNull();
		expect(screen.getByRole('link', { name: 'Continue: study · Practice' }).getAttribute('href')).toBe(
			'/courses/play/zh-test/study/practice'
		);
		expect(screen.getByRole('button', { name: /^study/ }).textContent).toContain('2 lessons · 1 word');
		const note = screen.getByTestId('course-listening-hidden');
		expect(note.textContent).toContain('Listening lessons appear once a voice can speak this language');
		expect(within(note).getByRole('link', { name: 'Sound and speaking' }).getAttribute('href')).toBe(
			'/settings?tab=sound'
		);
		expect(screen.getAllByTestId('course-listening-hidden')).toHaveLength(1);
	});

	it('a unit without a test is done once its shown lessons are', async () => {
		vi.mocked(course).mockResolvedValue(withListening());
		vi.mocked(loadStudyHistory).mockResolvedValue(
			history({
				courseEvents: [
					ev('1', { kind: 'unit-test', unit: 'hello', score: 1, total: 1, passed: true, early: true }),
					finished('2', 'study', 'words-1'),
					finished('3', 'study', 'practice')
				]
			})
		);
		render(Roadmap, { props: { courseId: null }, context: ctx.context });
		await screen.findByRole('heading', { level: 2, name: 'money' });
		expect(screen.getByRole('button', { name: /^study/ }).textContent).toContain('Done');
		expect(screen.getByRole('link', { name: 'Continue: New words 1' }).getAttribute('href')).toBe(
			'/courses/play/zh-test/money/words-1'
		);
	});

	it('with a voice the listening lesson is on the path and nothing is said', async () => {
		vi.mocked(courseVoice).mockResolvedValue(true);
		vi.mocked(course).mockResolvedValue(withListening());
		vi.mocked(loadStudyHistory).mockResolvedValue(
			history({
				courseEvents: [
					ev('1', { kind: 'unit-test', unit: 'hello', score: 1, total: 1, passed: true, early: true })
				]
			})
		);
		render(Roadmap, { props: { courseId: null }, context: ctx.context });
		await screen.findByRole('heading', { level: 2, name: 'study' });
		expect(screen.getByText('0 / 3')).toBeTruthy();
		expect(screen.getByRole('img', { name: 'Listening, Locked' })).toBeTruthy();
		expect(screen.queryByTestId('course-listening-hidden')).toBeNull();
	});
});
