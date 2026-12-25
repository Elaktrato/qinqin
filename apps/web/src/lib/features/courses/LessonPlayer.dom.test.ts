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
	addCourseCards: vi.fn(async () => [
		{ id: 'c-vocab-101', kind: 'vocab', entryId: 101, deckIds: ['d-course-zh-test'], createdAt: '' }
	]),
	recordFirstReviews: vi.fn(async () => undefined)
}));
vi.mock('./courseScript', async (importOriginal) => {
	const real = await importOriginal<typeof import('./courseScript')>();
	return { ...real, scriptConverter: vi.fn(real.scriptConverter) };
});
vi.mock('./lessonData', async (importOriginal) => ({
	...(await importOriginal<typeof import('./lessonData')>()),
	loadWordInfo: vi.fn(),
	loadCharacterInfo: vi.fn(async () => new Map()),
	loadGrammarItems: vi.fn(async () => new Map())
}));

import { goto } from '$app/navigation';
import { course, courses } from '#lib/api/courses.ts';
import type { StudyEventBody } from '#lib/api/types.ts';
import { loadStudyHistory } from '#lib/studycore/data.ts';
import { testContext, type TestContext } from '#lib/testing/context.ts';
import { history } from '#lib/testing/study.ts';
import { addCourseCards, recordFirstReviews } from './cards';
import { scriptConverter } from './courseScript';
import { loadGrammarItems, loadWordInfo } from './lessonData';
import LessonPlayer from './LessonPlayer.svelte';
import { testCourse } from './testing/course';

let ctx: TestContext;
let recorded: StudyEventBody[];
const ws = { id: 7, language: 'zh', name: '', settings: { 'audio.deviceVoice': false }, updatedAt: '' } as never;
const info = {
	id: 'zh-test',
	name: 'Test course',
	version: '1',
	language: 'zh',
	license: 'CC-BY-4.0',
	attribution: '',
	notice: '',
	title: { en: 'Test course' },
	kind: 'base' as const,
	about: {},
	mark: ''
};
const GLOSS: Record<string, string> = { 你好: 'hello', 谢谢: 'thanks', 学习: 'to study', 银行: 'bank', 中国: 'China' };
const READING: Record<string, string> = {
	你好: 'nǐ hǎo',
	谢谢: 'xiè xie',
	学习: 'xué xí',
	银行: 'yín háng',
	中国: 'zhōng guó'
};

/** The start units done and the script lesson of hello finished: the word lessons are open. */
const scriptDone = () =>
	history({
		courseEvents: [
			{
				id: 'a',
				workspaceId: 7,
				device: 'web',
				ts: '2026-11-28T08:00:00Z',
				type: 'course',
				payload: {
					kind: 'lesson-finished',
					course: 'zh-test',
					unit: 'sounds',
					lesson: 'listening',
					score: 0,
					total: 0,
					words: []
				}
			},
			{
				id: 'b',
				workspaceId: 7,
				device: 'web',
				ts: '2026-11-28T08:01:00Z',
				type: 'course',
				payload: {
					kind: 'lesson-finished',
					course: 'zh-test',
					unit: 'hello',
					lesson: 'script',
					score: 0,
					total: 0,
					words: []
				}
			}
		]
	});

beforeEach(() => {
	ctx = testContext();
	ctx.session.workspaces.set({ list: [ws], current: ws });
	recorded = [];
	vi.spyOn(ctx.session.outbox, 'recordEvent').mockImplementation(async (e) => (recorded.push(e), e));
	vi.mocked(courses).mockResolvedValue([info]);
	vi.mocked(course).mockResolvedValue(testCourse());
	vi.mocked(loadStudyHistory).mockResolvedValue(history());
	vi.mocked(loadWordInfo).mockImplementation(
		async (words) =>
			new Map(
				words.map((w) => [
					w.key,
					{ key: w.key, form: w.form, reading: w.reading, entryId: w.entryId, gloss: GLOSS[w.key] ?? null }
				])
			)
	);
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

/** The right answer to the question shown (the test data's glosses, readings and the grammar item's gap). */
function rightAnswer(ask: Element): string {
	const prompt = ask.querySelector('.prompt')?.textContent?.trim() ?? '';
	const question = ask.querySelector('.ask')?.textContent ?? '';
	if (question.startsWith('How is it read')) return READING[prompt];
	if (question.startsWith('Fill the gap')) return '是';
	const answer = Object.entries(GLOSS).find(([k, g]) => k === prompt || g === prompt);
	return answer ? (answer[0] === prompt ? answer[1] : answer[0]) : '';
}

async function answerAll(opts: { right: boolean } = { right: true }): Promise<number> {
	let asked = 0;
	for (let i = 0; i < 30; i++) {
		const ask = document.querySelector('.question');
		if (!ask) return asked;
		const want = rightAnswer(ask);
		const choices = [...ask.querySelectorAll<HTMLButtonElement>('.choice')];
		const pick = opts.right
			? choices.find((c) => c.textContent?.trim() === want)
			: choices.find((c) => c.textContent?.trim() !== want);
		await fireEvent.click(pick!);
		await fireEvent.click(screen.getByRole('button', { name: 'Continue' }));
		asked += 1;
	}
	return asked;
}

const grammarItems = () =>
	new Map([
		[
			'g:shi',
			[
				{
					id: 'e1',
					before: '我',
					after: '学生。',
					answer: '是',
					choices: ['是', '有', '在'],
					translation: 'I am a student.',
					title: 'The verb 是'
				}
			]
		]
	]);

describe('the lesson player (#222)', () => {
	it('a word lesson of the current unit runs through and ends in a summary', async () => {
		vi.mocked(loadStudyHistory).mockResolvedValue(scriptDone());
		render(LessonPlayer, {
			props: { route: { view: 'lesson', course: 'zh-test', unit: 'hello', lesson: 'words-1' } },
			context: ctx.context
		});
		// The start page (#360, LessonStart): where the lesson sits, its words with their meaning, its parts.
		expect(await screen.findByRole('heading', { level: 1, name: 'New words 1' })).toBeTruthy();
		expect(document.querySelector('.lesson-start .bar')?.textContent).toContain('hello · lesson 2');
		expect(screen.getByText('2 new words')).toBeTruthy();
		const learn = screen.getByRole('region', { name: "You'll learn" });
		expect([...learn.querySelectorAll('li')].map((li) => li.textContent?.replace(/\s+/g, ' ').trim())).toEqual([
			'你好 hello',
			'谢谢 thanks'
		]);
		const steps = screen.getByRole('region', { name: 'Steps' });
		expect([...steps.querySelectorAll('li')].map((li) => li.textContent?.replace(/\s+/g, ' ').trim())).toEqual([
			'1 Meet the words',
			'2 Practise'
		]);
		expect(screen.queryByRole('progressbar')).toBeNull();
		expect(recorded.map((e) => (e.payload as { kind: string }).kind)).toEqual(['lesson-started']);
		await fireEvent.click(screen.getByRole('button', { name: 'Start lesson' }));
		await screen.findByLabelText('New word');
		expect(screen.getByRole('progressbar', { name: 'Lesson progress' })).toBeTruthy();
		await fireEvent.click(screen.getByRole('button', { name: 'Continue' }));
		await fireEvent.click(screen.getByRole('button', { name: 'Continue' }));
		await answerAll();
		await screen.findByRole('heading', { level: 1, name: 'Lesson done' });
		expect(screen.getByText(/· 4 of 4 right the first time$/)).toBeTruthy();
		expect(screen.getByRole('region', { name: 'Words you met' })).toBeTruthy();
		expect(recorded.map((e) => (e.payload as { kind: string }).kind)).toEqual([
			'lesson-started',
			'lesson-finished'
		]);
		expect(recorded[1].payload).toMatchObject({
			unit: 'hello',
			lesson: 'words-1',
			score: 4,
			total: 4,
			words: ['你好', '谢谢']
		});
		expect(addCourseCards).toHaveBeenCalledTimes(1);
		expect(vi.mocked(recordFirstReviews).mock.calls[0][3]).toEqual(
			new Map([
				[101, 3],
				[102, 3]
			])
		);
	});

	it('records the first review of a card a word already had but never reviewed (Listen hands-free)', async () => {
		const waiting = {
			id: 'c-vocab-102',
			kind: 'vocab' as const,
			entryId: 102,
			deckIds: ['general'],
			createdAt: ''
		};
		const reviewed = {
			id: 'c-vocab-103',
			kind: 'vocab' as const,
			entryId: 101,
			deckIds: ['general'],
			createdAt: ''
		};
		const h = scriptDone();
		vi.mocked(loadStudyHistory).mockResolvedValue({
			...h,
			cards: [waiting, reviewed],
			reviews: [
				{
					id: 'r',
					workspaceId: 7,
					device: 'web',
					ts: '2026-11-28T08:00:00Z',
					type: 'review',
					payload: { cardId: 'c-vocab-103', mode: 'vocab', grade: 3 }
				}
			]
		} as never);
		render(LessonPlayer, {
			props: { route: { view: 'lesson', course: 'zh-test', unit: 'hello', lesson: 'words-1' } },
			context: ctx.context
		});
		await fireEvent.click(await screen.findByRole('button', { name: 'Start lesson' }));
		await screen.findByLabelText('New word');
		await fireEvent.click(screen.getByRole('button', { name: 'Continue' }));
		await fireEvent.click(screen.getByRole('button', { name: 'Continue' }));
		await answerAll();
		await screen.findByRole('heading', { level: 1, name: 'Lesson done' });
		// The created card and the waiting one; the reviewed card keeps its schedule.
		expect(vi.mocked(recordFirstReviews).mock.calls[0][2].map((c) => c.id)).toEqual(['c-vocab-101', 'c-vocab-102']);
	});

	it('a learner of traditional characters sees them, but the cards keep the words as stored', async () => {
		vi.mocked(scriptConverter).mockResolvedValueOnce((text: string) => text.replaceAll('谢', '謝'));
		vi.mocked(loadStudyHistory).mockResolvedValue(scriptDone());
		render(LessonPlayer, {
			props: { route: { view: 'lesson', course: 'zh-test', unit: 'hello', lesson: 'words-1' } },
			context: ctx.context
		});
		const learn = await screen.findByRole('region', { name: "You'll learn" });
		expect(learn.textContent).toContain('謝謝');
		await fireEvent.click(await screen.findByRole('button', { name: 'Start lesson' }));
		await screen.findByLabelText('New word');
		await fireEvent.click(screen.getByRole('button', { name: 'Continue' }));
		await fireEvent.click(screen.getByRole('button', { name: 'Continue' }));
		await answerAll({ right: false }); // the prompts show 謝謝, which the helper's glosses do not know
		await screen.findByRole('heading', { level: 1, name: 'Lesson done' });
		expect(vi.mocked(addCourseCards).mock.calls[0][3].map((w) => w.form)).toEqual(['你好', '谢谢']);
	});

	it('a locked lesson says so and offers the way back', async () => {
		render(LessonPlayer, {
			props: { route: { view: 'lesson', course: 'zh-test', unit: 'money', lesson: 'words-1' } },
			context: ctx.context
		});
		await screen.findByText(/still locked/);
		expect(recorded).toEqual([]);
	});

	it('the unit test records its result against the pass mark, early when lessons are open', async () => {
		vi.mocked(loadGrammarItems).mockResolvedValue(grammarItems());
		render(LessonPlayer, {
			props: { route: { view: 'test', course: 'zh-test', unit: 'hello' } },
			context: ctx.context
		});
		await waitFor(() => expect(document.querySelector('.question')).not.toBeNull());
		await answerAll();
		await screen.findByRole('heading', { level: 1, name: /^Passed/ });
		await waitFor(() => expect(recorded).toHaveLength(1));
		// Two words, two questions each, and the unit's grammar point.
		expect(recorded[0].payload).toEqual({
			kind: 'unit-test',
			course: 'zh-test',
			unit: 'hello',
			score: 5,
			total: 5,
			passed: true,
			early: true
		});
		expect(vi.mocked(loadGrammarItems).mock.calls[0][0]).toEqual(['g:shi']);
		expect(screen.getByText(/Everything before this point is done now/)).toBeTruthy();
		expect(screen.queryByRole('heading', { name: 'What to review' })).toBeNull();
	});

	it('a failed test shows what to review, keeps progress and can be retried', async () => {
		vi.mocked(loadGrammarItems).mockResolvedValue(grammarItems());
		render(LessonPlayer, {
			props: { route: { view: 'test', course: 'zh-test', unit: 'hello' } },
			context: ctx.context
		});
		await waitFor(() => expect(document.querySelector('.question')).not.toBeNull());
		await answerAll({ right: false });
		await screen.findByRole('heading', { level: 1, name: /^Not passed yet/ });
		expect(screen.getByText('0 of 5 right')).toBeTruthy();
		expect(screen.getByText(/You need 80 % to pass/)).toBeTruthy();
		expect(screen.getByText(/Your progress is kept/)).toBeTruthy();
		const review = screen.getByRole('region', { name: 'What to review' });
		expect(within(review).getByText('你好')).toBeTruthy();
		expect(within(review).getByText('nǐ hǎo · hello')).toBeTruthy();
		// The unit's practice lesson is still locked: the unit is named without a link.
		expect(within(review).queryByRole('link', { name: /^Practise:/ })).toBeNull();
		expect(screen.getByRole('link', { name: /^The verb 是/ }).getAttribute('href')).toBe('/grammar/g/shi');
		await waitFor(() => expect(recorded).toHaveLength(1));
		expect(recorded[0].payload).toMatchObject({ kind: 'unit-test', passed: false, score: 0, total: 5 });
		await fireEvent.click(screen.getByRole('button', { name: 'Try again' }));
		await waitFor(() => expect(document.querySelector('.question')).not.toBeNull());
		await answerAll();
		await screen.findByRole('heading', { level: 1, name: /^Passed/ });
		await waitFor(() => expect(recorded).toHaveLength(2));
		expect(recorded[1].payload).toMatchObject({ kind: 'unit-test', passed: true });
	});

	it('a unit test or exam whose words or grammar could not load records nothing and offers Try again', async () => {
		// Offline: the entries fail, so no word is askable; that is not "nothing to ask" (Ruling 9).
		vi.mocked(loadWordInfo).mockImplementation(async (words, _fetch, report) => {
			if (report) report.failed = true;
			return new Map(
				words.map((w) => [
					w.key,
					{ key: w.key, form: w.form, reading: w.reading, entryId: w.entryId, gloss: null }
				])
			);
		});
		render(LessonPlayer, {
			props: { route: { view: 'test', course: 'zh-test', unit: 'study' } },
			context: ctx.context
		});
		await screen.findByText(/could not load/);
		expect(screen.queryByRole('heading', { name: /^Passed/ })).toBeNull();
		expect(recorded).toEqual([]);
		// Back online: Try again builds the test.
		vi.mocked(loadWordInfo).mockImplementation(
			async (words) =>
				new Map(
					words.map((w) => [
						w.key,
						{
							key: w.key,
							form: w.form,
							reading: w.reading,
							entryId: w.entryId,
							gloss: GLOSS[w.key] ?? null
						}
					])
				)
		);
		await fireEvent.click(screen.getByRole('button', { name: 'Try again' }));
		await waitFor(() => expect(document.querySelector('.question')).not.toBeNull());
		cleanup();
		vi.mocked(loadGrammarItems).mockImplementationOnce(async (_points, _load, report) => {
			if (report) report.failed = true;
			return new Map();
		});
		render(LessonPlayer, {
			props: { route: { view: 'placement', course: 'zh-test', section: 'level-1' } },
			context: ctx.context
		});
		await screen.findByText(/could not load/);
		expect(recorded).toEqual([]);
	});

	it('a test that truly has nothing to ask still passes (Ruling 9)', async () => {
		vi.mocked(loadWordInfo).mockImplementation(
			async (words) =>
				new Map(
					words.map((w) => [
						w.key,
						{ key: w.key, form: w.form, reading: w.reading, entryId: w.entryId, gloss: null }
					])
				)
		);
		render(LessonPlayer, {
			props: { route: { view: 'test', course: 'zh-test', unit: 'study' } },
			context: ctx.context
		});
		await screen.findByRole('heading', { level: 1, name: /^Passed/ });
		await waitFor(() => expect(recorded).toHaveLength(1));
		expect(recorded[0].payload).toMatchObject({
			kind: 'unit-test',
			unit: 'study',
			score: 0,
			total: 0,
			passed: true
		});
	});

	it('placement: a passed exam offers the next one and Start here; a failed first exam places at the start', async () => {
		render(LessonPlayer, {
			props: { route: { view: 'placement', course: 'zh-test', section: 'level-1' } },
			context: ctx.context
		});
		await screen.findByText(/Placement asks the section exams/);
		await answerAll();
		await screen.findByRole('heading', { level: 1, name: /^Passed/ });
		await waitFor(() => expect(recorded).toHaveLength(1));
		expect(recorded[0].payload).toMatchObject({ kind: 'section-exam', section: 'level-1', passed: true });
		expect(screen.getByRole('link', { name: 'Next: the Level 2 exam' }).getAttribute('href')).toBe(
			'/courses/play/zh-test/section/level-2/placement'
		);
		await fireEvent.click(screen.getByRole('button', { name: /^Start at .+ instead$/ }));
		await waitFor(() => expect(recorded).toHaveLength(2));
		expect(recorded[1].payload).toEqual({ kind: 'placement', course: 'zh-test', section: 'level-2' });
		cleanup();
		recorded = [];
		render(LessonPlayer, {
			props: { route: { view: 'placement', course: 'zh-test', section: 'level-1' } },
			context: ctx.context
		});
		await waitFor(() => expect(document.querySelector('.question')).not.toBeNull());
		const asked = await answerAll({ right: false });
		// The course starts in Level 1: the start section's only unit has nothing to practise and is not shown (#488).
		await screen.findByRole('heading', { level: 1, name: 'Start at Level 1' });
		// Decided early: 3 words, at most 6 questions, and a fail is certain after two wrong answers.
		expect(asked).toBeLessThan(6);
		expect(screen.getByText(/stopped early/)).toBeTruthy();
		await waitFor(() => expect(recorded).toHaveLength(2));
		expect(recorded.map((e) => e.payload)).toEqual([
			{ kind: 'section-exam', course: 'zh-test', section: 'level-1', score: 0, total: asked, passed: false },
			{ kind: 'placement', course: 'zh-test', section: 'level-1' }
		]);
		expect(screen.queryByRole('button', { name: 'Try again' })).toBeNull();
	});
});

describe('no empty lesson (#488)', () => {
	const ev = (id: string, unit: string, lesson: string) => ({
		id,
		workspaceId: 7,
		device: 'web' as const,
		ts: `2026-12-08T08:00:0${id}Z`,
		type: 'course',
		payload: { kind: 'lesson-finished', course: 'zh-test', unit, lesson, score: 1, total: 1, words: [] }
	});
	const testPassed = {
		id: '0',
		workspaceId: 7,
		device: 'web' as const,
		ts: '2026-12-08T07:59:00Z',
		type: 'course',
		payload: { kind: 'unit-test', course: 'zh-test', unit: 'hello', score: 1, total: 1, passed: true, early: false }
	};

	function withListening() {
		const c = testCourse();
		const study = c.sections[1].units[1];
		study.focus = 'listening';
		study.test = false;
		study.lessons.push({ id: 'listening', kind: 'listening' });
		return c;
	}

	it('a link to a listening lesson with no voice moves on to the next step, recording nothing', async () => {
		vi.mocked(course).mockResolvedValue(withListening());
		vi.mocked(loadStudyHistory).mockResolvedValue(
			history({ courseEvents: [testPassed, ev('1', 'study', 'words-1')] })
		);
		render(LessonPlayer, {
			props: { route: { view: 'lesson', course: 'zh-test', unit: 'study', lesson: 'listening' } },
			context: ctx.context
		});
		await waitFor(() =>
			expect(goto).toHaveBeenCalledWith('/courses/play/zh-test/study/practice', { replace: true })
		);
		expect(recorded).toEqual([]);
		expect(screen.queryByText(/nothing to practise/i)).toBeNull();
		expect(screen.queryByText('This lesson is not in the course any more.')).toBeNull();
	});

	it('a link to the start unit with nothing to practise moves on to where the path starts', async () => {
		render(LessonPlayer, {
			props: { route: { view: 'lesson', course: 'zh-test', unit: 'sounds', lesson: 'listening' } },
			context: ctx.context
		});
		await waitFor(() => expect(goto).toHaveBeenCalledWith('/courses/play/zh-test/hello/script', { replace: true }));
		expect(recorded).toEqual([]);
	});

	it('a lesson whose words have nothing to ask goes back to the course rather than to itself', async () => {
		vi.mocked(loadWordInfo).mockImplementation(
			async (words) =>
				new Map(
					words.map((w) => [
						w.key,
						{ key: w.key, form: w.form, reading: w.reading, entryId: w.entryId, gloss: null }
					])
				)
		);
		vi.mocked(loadStudyHistory).mockResolvedValue(
			history({
				courseEvents: [ev('1', 'hello', 'script'), ev('2', 'hello', 'words-1'), ev('3', 'hello', 'grammar-shi')]
			})
		);
		render(LessonPlayer, {
			props: { route: { view: 'lesson', course: 'zh-test', unit: 'hello', lesson: 'practice' } },
			context: ctx.context
		});
		await waitFor(() => expect(goto).toHaveBeenCalledWith('/courses/zh-test', { replace: true }));
		expect(recorded).toEqual([]);
	});
	it('while loading: an announced, busy skeleton under a usable Close, no bare heading or text (#403 States)', async () => {
		let release!: () => void;
		vi.mocked(loadStudyHistory).mockImplementation(() => new Promise((res) => (release = () => res(history()))));
		render(LessonPlayer, {
			props: { route: { view: 'lesson', course: 'zh-test', unit: 'hello', lesson: 'words-1' } },
			context: ctx.context
		});
		const busy = await screen.findByRole('status');
		await waitFor(() => expect(loadStudyHistory).toHaveBeenCalled());
		expect(busy.getAttribute('aria-busy')).toBe('true');
		expect(busy.textContent?.trim()).toBe('Loading…');
		expect(busy.closest('.loading')).toBeTruthy();
		expect(busy.querySelectorAll('.row').length).toBe(4);
		// The heading stays for screen readers; the screen shows the skeleton, not a bare "Courses".
		expect(screen.getByRole('heading', { level: 1, name: 'Courses' }).classList.contains('visually-hidden')).toBe(
			true
		);
		expect(screen.getByRole('link', { name: 'Leave the lesson' }).getAttribute('href')).toBe('/courses/zh-test');
		release();
		await waitFor(() => expect(screen.queryByRole('status')).toBeNull());
	});

	it('a word lesson reads its words once, through the session gloss cache', async () => {
		vi.mocked(loadStudyHistory).mockResolvedValue(
			history({ courseEvents: [ev('1', 'sounds', 'listening'), ev('2', 'hello', 'script')] })
		);
		render(LessonPlayer, {
			props: { route: { view: 'lesson', course: 'zh-test', unit: 'hello', lesson: 'words-1' } },
			context: ctx.context
		});
		await screen.findByRole('button', { name: 'Start lesson' });
		expect(loadWordInfo).toHaveBeenCalledTimes(1);
		const [words, , , held] = vi.mocked(loadWordInfo).mock.calls[0];
		expect(words.map((w) => w.key)).toEqual(['你好', '谢谢', '你好', '谢谢']);
		expect(held).toBe(ctx.session.caches.courses.glosses.get(7)?.byEntry);
	});

	it('a course not held yet is read beside the course list, not after it', async () => {
		let list!: (v: (typeof info)[]) => void;
		vi.mocked(courses).mockImplementation(() => new Promise((res) => (list = res)));
		render(LessonPlayer, {
			props: { route: { view: 'lesson', course: 'zh-test', unit: 'hello', lesson: 'words-1' } },
			context: ctx.context
		});
		await waitFor(() => expect(course).toHaveBeenCalledWith('zh-test'));
		expect(courses).toHaveBeenCalledTimes(1);
		list([info]);
		expect(await screen.findByRole('heading', { level: 1, name: 'New words 1' })).toBeTruthy();
	});
});
