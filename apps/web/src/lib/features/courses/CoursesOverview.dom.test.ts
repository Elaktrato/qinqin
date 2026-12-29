import { cleanup, render, screen, waitFor, within } from '@testing-library/svelte';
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
vi.mock('./phrasebook/data', async (importOriginal) => ({
	...(await importOriginal<typeof import('./phrasebook/data')>()),
	listPhrasebooks: vi.fn()
}));
vi.mock('./shown', async (importOriginal) => ({
	...(await importOriginal<typeof import('./shown')>()),
	courseVoice: vi.fn(async () => false)
}));

import { course, courses, type CourseInfo } from '#lib/api/courses.ts';
import { loadStudyHistory } from '#lib/studycore/data.ts';
import { testContext, type TestContext } from '#lib/testing/context.ts';
import { history } from '#lib/testing/study.ts';
import CoursesOverview from './CoursesOverview.svelte';
import { listPhrasebooks } from './phrasebook/data';
import { testCourse } from './testing/course';

let ctx: TestContext;
const ws = { id: 7, language: 'zh', name: '', settings: {}, updatedAt: '' } as never;
const base: CourseInfo = {
	id: 'zh-test',
	name: 'Test course',
	version: '1',
	language: 'zh',
	license: 'CC-BY-4.0',
	attribution: 'tests',
	notice: '',
	title: { en: 'Test course' },
	kind: 'base',
	about: { en: 'From the first sounds on.' },
	mark: ''
};
const special: CourseInfo = {
	...base,
	id: 'zh-business',
	name: 'Business',
	title: { en: 'Business Chinese' },
	kind: 'special',
	about: { en: 'Meetings, banquets and email.' },
	mark: '商务'
};

beforeEach(() => {
	ctx = testContext();
	ctx.session.workspaces.set({ list: [ws], current: ws });
	vi.mocked(courses).mockResolvedValue([special, base]);
	vi.mocked(course).mockImplementation(async (id) => ({ ...testCourse(), id }));
	vi.mocked(loadStudyHistory).mockResolvedValue(history());
	vi.mocked(listPhrasebooks).mockResolvedValue([]);
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

describe('the courses overview', () => {
	it('shows the base course first, then the specialised courses, each a card that opens its roadmap', async () => {
		render(CoursesOverview, { context: ctx.context });
		const baseSection = (await screen.findByRole('heading', { name: 'Base course' })).closest('section')!;
		const specialSection = screen.getByRole('heading', { name: 'Specialised courses' }).closest('section')!;
		const baseCard = within(baseSection).getByRole('link', { name: /Test course/ });
		expect(baseCard.getAttribute('href')).toBe('/courses/zh-test');
		expect(baseCard.textContent).toContain('From the first sounds on.');
		const card = within(specialSection).getByRole('link', { name: /Business Chinese/ });
		expect(card.getAttribute('href')).toBe('/courses/zh-business');
		expect(baseSection.compareDocumentPosition(specialSection) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
	});

	it('shows the mark, or the language name, where a picture will go, hidden from screen readers', async () => {
		render(CoursesOverview, { context: ctx.context });
		await screen.findByRole('heading', { name: 'Specialised courses' });
		const marks = [...document.querySelectorAll('.art')].map((a) => [
			a.getAttribute('aria-hidden'),
			a.textContent?.trim()
		]);
		expect(marks).toEqual([
			['true', '中文'],
			['true', '商务']
		]);
		expect(document.querySelector('.art .mark')?.getAttribute('lang')).toBe('zh');
	});

	it('says Start for a course not begun, once its progress is known', async () => {
		render(CoursesOverview, { context: ctx.context });
		await waitFor(() => expect(screen.getAllByText('Start')).toHaveLength(2));
	});

	it('names each card by the text it shows, its title (a heading) first, and links it to the roadmap', async () => {
		render(CoursesOverview, { context: ctx.context });
		// The whole visible text is the name (WCAG 2.5.3, label in name): a spoken command naming any of it finds the card.
		const card = await screen.findByRole('link', { name: /^Business Chinese\b/ });
		expect(card.getAttribute('href')).toBe('/courses/zh-business');
		expect(screen.getByRole('heading', { level: 3, name: 'Business Chinese' })).toBeTruthy();
	});

	it('shows the phrasebook as a card when the language has one', async () => {
		vi.mocked(listPhrasebooks).mockResolvedValue([
			{
				packId: 'zh-phrasebook',
				name: 'Chinese phrasebook',
				language: 'zh',
				license: 'CC-BY-SA-4.0',
				attribution: '',
				hash: 'h',
				mark: '旅游常用语',
				phrases: 300
			}
		]);
		render(CoursesOverview, { context: ctx.context });
		const section = (await screen.findByRole('heading', { name: 'Phrasebook', level: 2 })).closest('section')!;
		const card = within(section).getByRole('link', { name: /^Phrasebook\b/ });
		expect(card.getAttribute('href')).toBe('/courses/phrasebook');
		expect(card.textContent).toContain('旅游常用语');
		expect(listPhrasebooks).toHaveBeenCalledWith('zh');
	});

	it('shows no phrasebook card when the language has none', async () => {
		render(CoursesOverview, { context: ctx.context });
		await screen.findByRole('heading', { name: 'Specialised courses' });
		expect(screen.queryByRole('heading', { name: 'Phrasebook' })).toBeNull();
	});

	it('says so when the language has no course', async () => {
		vi.mocked(courses).mockResolvedValue([]);
		render(CoursesOverview, { context: ctx.context });
		await screen.findByText('There is no course for this language yet.');
	});
});
