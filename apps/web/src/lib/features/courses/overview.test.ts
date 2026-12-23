import { describe, expect, it } from 'vitest';
import type { CourseInfo } from '#lib/api/courses.ts';
import type { CourseHomeModel } from './home';
import { courseOverview, languageName, picturePath } from './overview';

function info(id: string, kind: 'base' | 'special', extra: Partial<CourseInfo> = {}): CourseInfo {
	return {
		id,
		name: id,
		version: '1',
		language: 'ja',
		license: 'CC-BY-4.0',
		attribution: '',
		notice: '',
		title: { en: `${id} (en)`, de: `${id} (de)` },
		kind,
		about: {},
		mark: '',
		...extra
	};
}

const going: CourseHomeModel = {
	status: 'continue',
	section: 's',
	unit: 'u',
	next: { lesson: 'words-1', href: '/courses/play/ja-course/u/words-1' },
	units: { done: 3, total: 12 },
	words: { met: 20, total: 300 }
};

describe('courses overview', () => {
	it('puts base courses before specialised ones, each group by id', () => {
		const o = courseOverview(
			[info('ja-keigo', 'special'), info('ja-travel', 'special'), info('ja-course', 'base')],
			new Map(),
			'en'
		);
		expect(o.base.map((c) => c.id)).toEqual(['ja-course']);
		expect(o.special.map((c) => c.id)).toEqual(['ja-keigo', 'ja-travel']);
		expect(o.special[0]!.href).toBe('/courses/ja-keigo');
	});

	it('shows the title and the one line in the interface language, else in English', () => {
		const c = info('ja-keigo', 'special', { about: { en: 'Polite Japanese', de: 'Höfliches Japanisch' } });
		expect(courseOverview([c], new Map(), 'de').special[0]).toMatchObject({
			title: 'ja-keigo (de)',
			about: 'Höfliches Japanisch'
		});
		expect(courseOverview([c], new Map(), 'ja').special[0]).toMatchObject({
			title: 'ja-keigo (en)',
			about: 'Polite Japanese'
		});
		expect(courseOverview([info('x', 'base')], new Map(), 'en').base[0]!.about).toBe('');
	});

	it('shows the picture when the course has one, else its mark or its language name', () => {
		const list = [info('ja-course', 'base'), info('ja-keigo', 'special', { mark: '敬語' })];
		const o = courseOverview(list, new Map(), 'en', new Set(['ja-course']));
		expect(o.base[0]).toMatchObject({ picture: picturePath('ja-course'), markLang: 'ja' });
		expect(o.special[0]).toMatchObject({ picture: null, mark: '敬語' });
		expect(courseOverview([info('ja-course', 'base')], new Map(), 'en', new Set()).base[0]!.mark).toBe(
			languageName('ja')
		);
		expect(picturePath('a b')).toBe('/course-art/a%20b.webp');
	});

	it("carries each course's progress once it is known", () => {
		const o = courseOverview(
			[info('ja-course', 'base'), info('ja-keigo', 'special')],
			new Map([['ja-course', going]]),
			'en'
		);
		expect(o.base[0]).toMatchObject({ status: 'continue', units: { done: 3, total: 12 } });
		expect(o.special[0]).toMatchObject({ status: null, units: null });
	});

	it('names a language in that language, or by its code', () => {
		expect(languageName('ja')).toBe('日本語');
		expect(languageName('not a code')).toBe('not a code');
	});
});
