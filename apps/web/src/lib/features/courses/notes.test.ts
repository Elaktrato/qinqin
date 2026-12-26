// The Chinese start section's lesson kinds: notes (pages, a set-up choice, quick checks), sentences to build, the
// units for one reading notation, and the set-up choice in a run.
import { describe, expect, it } from 'vitest';
import type { CourseLesson } from '#lib/api/courses.ts';
import { ROMANISATION_DEFAULTS } from '#lib/languages/romanisation.ts';
import { buildLessonFlow, type Question, type WordInfo } from './flow';
import { lessonParts } from './lessonStart';
import { FlowRun } from './run.svelte';
import { forLearner, shownCourse } from './shown';
import { testCourse } from './testing/course';

const course = testCourse();
const base = { course, info: new Map<string, WordInfo>(), met: new Set<string>(), seed: 's', unit: 'hello' };
const page = (en: string) => ({ body: { en }, examples: [], asWritten: false });
const note: CourseLesson = {
	id: 'note-script',
	kind: 'note',
	title: { en: 'Which characters?' },
	choice: 'script',
	pages: [page('One.'), page('Two.')],
	checks: [
		{ prompt: { en: 'Where?', de: 'Wo?' }, answer: { en: 'Taiwan' }, wrong: [{ en: 'Beijing' }, { en: 'Taiwan' }] },
		{ prompt: { en: 'Which tone?' }, say: '妈', answer: { en: '1st' }, wrong: [{ en: '3rd' }] }
	]
};
const questions = (steps: { kind: string }[]) =>
	steps.filter((s): s is { kind: 'question'; question: Question } => s.kind === 'question').map((s) => s.question);

describe('note lessons', () => {
	it('show the pages, then the choice, then the checks in the interface language', () => {
		const flow = buildLessonFlow({ ...base, voice: true, uiLanguage: 'de', lesson: note })!;
		expect(flow.steps.map((s) => s.kind)).toEqual(['page', 'page', 'choose', 'question', 'question']);
		expect(flow.steps[1]).toMatchObject({ kind: 'page', n: 2, of: 2 });
		const [where, tone] = questions(flow.steps);
		expect(where).toMatchObject({ type: 'check', prompt: 'Wo?', answer: 'Taiwan' });
		// A wrong answer equal to the answer is left out.
		expect([...where.choices].sort()).toEqual(['Beijing', 'Taiwan']);
		expect(tone).toMatchObject({ type: 'check', say: '妈', answer: '1st' });
		expect(flow).toMatchObject({ words: [], cards: false });
		expect(lessonParts(flow.steps).map((p) => p.part)).toEqual(['learn', 'choose', 'practise']);
	});

	it('leave out a check to hear without a voice, and say so on the last page (#570)', () => {
		const flow = buildLessonFlow({ ...base, voice: false, lesson: note })!;
		expect(questions(flow.steps).map((q) => q.prompt)).toEqual(['Where?']);
		expect(flow.steps[0]).not.toHaveProperty('skipped');
		expect(flow.steps[1]).toMatchObject({ kind: 'page', n: 2, skipped: 1 });
		// With a voice nothing is left out and nothing is said.
		const heard = buildLessonFlow({ ...base, voice: true, lesson: note })!;
		expect(heard.steps.filter((s) => s.kind === 'page' && s.skipped !== undefined)).toEqual([]);
	});

	it('ask the checks in the learner script; what the voice says stays as written', () => {
		const counted: CourseLesson = {
			...note,
			checks: [
				{ prompt: { en: 'Which means two people?' }, answer: { en: '两个人' }, wrong: [{ en: '二个人' }] },
				{ prompt: { en: 'Which tone?' }, say: '两', answer: { en: '3rd' }, wrong: [{ en: '1st' }] }
			]
		};
		const convert = (text: string) => text.replaceAll('两', '兩').replaceAll('个', '個');
		const flow = buildLessonFlow({ ...base, voice: true, convert, lesson: counted })!;
		const [two, tone] = questions(flow.steps);
		expect(two).toMatchObject({ answer: '兩個人' });
		expect([...two.choices].sort()).toEqual(['二個人', '兩個人']);
		expect(tone).toMatchObject({ say: '两' });
	});
});

describe('sentences to build', () => {
	const build: CourseLesson = {
		id: 'build',
		kind: 'build',
		items: [
			{
				tiles: ['今天', '星期一'],
				reading: 'jīntiān xīngqīyī',
				taiwan: 'jīntiān xīngqíyī',
				bopomofo: 'x',
				translation: { en: 'Today is Monday.' }
			},
			{
				tiles: ['我', '有', '两', '个'],
				reading: '',
				taiwan: '',
				bopomofo: '',
				translation: { en: 'I have two.' }
			}
		]
	};

	it('hand over the tiles out of order; the answer is the tiles in order', () => {
		for (const seed of ['a', 'b', 'c', 'd']) {
			const flow = buildLessonFlow({ ...base, seed, voice: false, lesson: build })!;
			const qs = questions(flow.steps);
			expect(qs.map((q) => q.type)).toEqual(['build', 'build']);
			expect(qs[0]).toMatchObject({ prompt: 'Today is Monday.', answer: '今天 星期一' });
			expect(qs[0].tiles).toEqual(['星期一', '今天']);
			expect(qs[1].tiles?.join(' ')).not.toBe(qs[1].answer);
			expect([...(qs[1].tiles ?? [])].sort()).toEqual(['两', '个', '我', '有'].sort());
		}
	});

	it("prompt with the interface language's translation, else English, else the first one (an English course, contract 322)", () => {
		const english: CourseLesson = {
			id: 'build',
			kind: 'build',
			items: [
				{
					tiles: ['How', 'are', 'you?'],
					reading: '',
					taiwan: '',
					bopomofo: '',
					translation: { de: 'Wie geht es dir?', hr: 'Kako si?' }
				}
			]
		};
		const prompt = (uiLanguage: string) =>
			questions(buildLessonFlow({ ...base, voice: false, uiLanguage, lesson: english })!.steps)[0].prompt;
		expect(prompt('hr')).toBe('Kako si?');
		expect(prompt('en')).toBe('Wie geht es dir?');
		expect(prompt('ja')).toBe('Wie geht es dir?');
	});

	it('are judged by the order', () => {
		const flow = buildLessonFlow({ ...base, voice: false, lesson: build })!;
		const run = new FlowRun(flow.steps, { retry: true });
		expect(run.answer('星期一 今天')).toBe(false);
		// Asked once more at the end.
		expect(run.position.of).toBe(3);
	});
});

describe('a set-up choice in a run', () => {
	it('waits for a pick, which is not scored', () => {
		const run = new FlowRun([{ kind: 'choose', choice: 'reading' }], { retry: true });
		expect(run.canContinue).toBe(false);
		run.pick('bopomofo');
		expect(run.canContinue).toBe(true);
		expect(run.results).toEqual([]);
		run.next();
		expect(run.done).toBe(true);
	});
});

describe('units for one reading notation', () => {
	it('show while the learner sees that notation', () => {
		expect(forLearner({ for: null }, { ...ROMANISATION_DEFAULTS, pinyin: 'never', bopomofo: 'never' })).toBe(true);
		expect(forLearner({ for: 'bopomofo' }, ROMANISATION_DEFAULTS)).toBe(true);
		expect(forLearner({ for: 'bopomofo' }, { ...ROMANISATION_DEFAULTS, bopomofo: 'never' })).toBe(false);
		expect(forLearner({ for: 'pinyin' }, { ...ROMANISATION_DEFAULTS, bopomofo: 'never' })).toBe(true);
	});

	it('are left out of the course otherwise', () => {
		const c = testCourse();
		c.sections[1].units[0].for = 'bopomofo';
		const id = c.sections[1].units[0].id;
		const ids = (x: typeof c) => x.sections.flatMap((s) => s.units.map((u) => u.id));
		expect(ids(shownCourse(c, true))).toContain(id);
		expect(ids(shownCourse(c, true, { ...ROMANISATION_DEFAULTS, bopomofo: 'never' }))).not.toContain(id);
	});
});
