// What a lesson holds, for its start page (#360, LessonStart board): its parts in the order the run brings them,
// each once with how many steps it has, and the words it teaches. The board's minutes are not shown: no lesson
// carries a time estimate (plan Ruling).
import type { Step, WordInfo } from './flow';

export type LessonPart =
	'learn' | 'choose' | 'meet' | 'characters' | 'scripts' | 'grammar' | 'read' | 'say' | 'practise';

const PART: Record<Step['kind'], LessonPart> = {
	intro: 'meet',
	character: 'characters',
	scripts: 'scripts',
	grammar: 'grammar',
	reading: 'read',
	say: 'say',
	question: 'practise',
	page: 'learn',
	choose: 'choose'
};

/** lessonParts: each part of the run once, in the order of its first step, with its number of steps. */
export function lessonParts(steps: readonly Step[]): { part: LessonPart; count: number }[] {
	const out: { part: LessonPart; count: number }[] = [];
	for (const step of steps) {
		const part = PART[step.kind];
		const seen = out.find((p) => p.part === part);
		if (seen) seen.count += 1;
		else out.push({ part, count: 1 });
	}
	return out;
}

/** lessonWords: the lesson's words with their form, reading and gloss, in the lesson's order; unknown keys left out. */
export function lessonWords(keys: readonly string[], info: ReadonlyMap<string, WordInfo>): WordInfo[] {
	return keys.flatMap((k) => {
		const w = info.get(k);
		return w === undefined ? [] : [w];
	});
}
