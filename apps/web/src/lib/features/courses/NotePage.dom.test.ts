import { cleanup, render, screen } from '@testing-library/svelte';
import { afterEach, describe, expect, it } from 'vitest';
import type { CoursePage } from '#lib/api/courses.ts';
import { testContext } from '#lib/testing/context.ts';
import type { Convert } from './courseScript';
import type { Step } from './flow';
import NotePage from './NotePage.svelte';

const page: CoursePage = {
	body: { en: 'Taiwan reads 期 as qí.' },
	examples: [
		{
			text: '星期一',
			reading: 'xīngqīyī',
			taiwan: 'xīngqíyī',
			bopomofo: 'ㄒㄧㄥ ㄑㄧˊ ㄧ',
			translation: { en: 'Monday' }
		}
	],
	asWritten: false
};
const step = (skipped?: number): Extract<Step, { kind: 'page' }> => ({
	kind: 'page',
	title: { en: 'The week' },
	page,
	n: 1,
	of: 1,
	...(skipped === undefined ? {} : { skipped })
});
const simplified: Convert = (text) => text;
const traditional: Convert = Object.assign((text: string) => text, { variant: 'traditional' as const });

function show(
	s: Extract<Step, { kind: 'page' }>,
	convert: Convert,
	romanisation: Record<string, string>,
	language = 'zh'
) {
	const ctx = testContext();
	const ws = { id: 1, language, name: '', settings: { romanisation }, updatedAt: '' } as never;
	ctx.session.workspaces.set({ list: [ws], current: ws });
	render(NotePage, { props: { step: s, language, deviceVoice: false, convert }, context: ctx.context });
}

afterEach(cleanup);

describe('a note page', () => {
	it("draws a Russian example's stress over the word, with no reading line (#725)", () => {
		const ru: CoursePage = {
			body: { en: 'Unstressed о sounds like а.' },
			examples: [
				{ text: 'молоко', reading: 'молоко\u0301', taiwan: '', bopomofo: '', translation: { en: 'milk' } }
			],
			asWritten: false
		};
		show({ kind: 'page', title: { en: 'Weak о' }, page: ru, n: 1, of: 1 }, simplified, {}, 'ru');
		const word = document.querySelector('.examples .text')!;
		expect(word.textContent).toBe('молоко');
		expect(word.getAttribute('lang')).toBe('ru');
		expect(word.querySelector('.stress-mark')?.textContent).toBe('о');
		expect(screen.queryByText('молоко\u0301')).toBeNull();
		expect(document.querySelector('.examples .reading')).toBeNull();
	});

	it("shows a line's Taiwan reading to a learner of traditional characters (#567)", () => {
		show(step(), traditional, { pinyin: 'always', bopomofo: 'always' });
		expect(screen.getByText('xīngqíyī')).toBeTruthy();
		expect(screen.getByText('ㄒㄧㄥ ㄑㄧˊ ㄧ')).toBeTruthy();
		expect(screen.queryByText('xīngqīyī')).toBeNull();
	});

	it('shows the mainland reading to a learner of simplified characters with pinyin', () => {
		show(step(), simplified, { pinyin: 'always', bopomofo: 'never' });
		expect(screen.getByText('xīngqīyī')).toBeTruthy();
		expect(screen.queryByText('ㄒㄧㄥ ㄑㄧˊ ㄧ')).toBeNull();
	});

	it('says how many listening checks were left out and links to the Sound settings (#570)', () => {
		show(step(2), simplified, { pinyin: 'always', bopomofo: 'always' });
		const notice = screen.getByTestId('note-checks-skipped');
		expect(notice.textContent).toContain('2 listening checks of this lesson are left out');
		expect(screen.getByRole('link', { name: 'Sound and speaking' }).getAttribute('href')).toBe(
			'/settings?tab=sound'
		);
	});

	it('says nothing when no check was left out', () => {
		show(step(), simplified, { pinyin: 'always', bopomofo: 'always' });
		expect(screen.queryByTestId('note-checks-skipped')).toBeNull();
	});
});
