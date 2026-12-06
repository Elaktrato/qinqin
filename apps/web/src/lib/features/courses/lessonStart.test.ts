import { describe, expect, it } from 'vitest';
import type { Step, WordInfo } from './flow';
import { lessonParts, lessonWords } from './lessonStart';

const q = (id: string) => ({ kind: 'question', question: { id } }) as unknown as Step;

describe('what a lesson holds, for its start page (#360, LessonStart)', () => {
	it('names the parts of a lesson in the order they come, each once with its count', () => {
		const steps: Step[] = [
			{ kind: 'intro', word: 'a' },
			{ kind: 'intro', word: 'b' },
			q('1'),
			{ kind: 'say', word: 'a' },
			q('2'),
			{ kind: 'note', note: 'noVoice' },
			{ kind: 'reading' }
		];
		expect(lessonParts(steps)).toEqual([
			{ part: 'meet', count: 2 },
			{ part: 'practise', count: 2 },
			{ part: 'say', count: 1 },
			{ part: 'read', count: 1 }
		]);
	});

	it('a script lesson meets characters and the writing system; a grammar lesson explains, then practises in its step', () => {
		expect(lessonParts([{ kind: 'character', char: '你' }, { kind: 'scripts', scripts: ['pinyin'] }, q('1')]).map((p) => p.part)).toEqual([
			'characters',
			'scripts',
			'practise'
		]);
		expect(lessonParts([{ kind: 'grammar', point: 'p:l', available: true }])).toEqual([{ part: 'grammar', count: 1 }]);
		expect(lessonParts([])).toEqual([]);
	});

	it('lists the words the lesson teaches with what is known of them, in order, skipping any not loaded', () => {
		const info = new Map<string, WordInfo>([
			['谢谢', { key: '谢谢', form: '谢谢', reading: 'xiè xie', entryId: 2, gloss: 'thanks' }],
			['你好', { key: '你好', form: '你好', reading: 'nǐ hǎo', entryId: 1, gloss: 'hello' }]
		]);
		expect(lessonWords(['你好', '学习', '谢谢'], info).map((w) => [w.form, w.gloss])).toEqual([
			['你好', 'hello'],
			['谢谢', 'thanks']
		]);
	});
});
