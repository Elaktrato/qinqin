// What the AI tutor is told about a handed-in exam (docs/contracts/exam-packs/README.md, "The tutor's note"): the
// scores, then one line per missed question (its type, the question, the learner's choice, the right answer and what
// it tests). The lines are data for the AI, written in English whatever the interface language; the note comes back
// in the interface language.

import { questionsOf, type ExamRecord } from './exam';
import { missedQuestions, scoreExam } from './report';
import { plainText } from './stem';

/** At most this many missed questions are sent (the server takes 60 lines). */
export const MAX_TUTOR_MISSED = 50;

/** A fact is cut to this many characters (the server refuses one over 400). */
export const MAX_TUTOR_FACT = 400;

const oneLine = (s: string) => plainText(s).replace(/\s+/g, ' ').trim();
const cut = (s: string, n: number) => (s.length > n ? `${s.slice(0, n - 1)}…` : s);

/** tutorFacts are the lines of the tutor's request for an exam. */
export function tutorFacts(
	r: ExamRecord,
	grammarTitle: (ref: string) => string = (ref) => ref.split(':').pop() ?? ref
): string[] {
	const s = scoreExam(r);
	const facts: string[] = [];
	const parts: string[] = [];
	if (s.scoring === 'hsk' || s.scoring === 'cefr') {
		for (const p of s.hskParts) {
			const what =
				p.section === 'writing'
					? 'writing (characters from pinyin)'
					: p.section === 'vocab'
						? 'vocabulary'
						: p.section;
			parts.push(`${what} ${p.right} of ${p.total} right`);
		}
	} else {
		if (s.knowledge.total > 0) {
			parts.push(
				`language knowledge (vocabulary and grammar) ${s.knowledge.right} of ${s.knowledge.total} right`
			);
		}
		if (s.reading.total > 0) parts.push(`reading ${s.reading.right} of ${s.reading.total} right`);
	}
	facts.push(`Scores: ${parts.join('; ')}; ${questionsOf(r.items).length} questions in all.`);
	for (const m of missedQuestions(r).slice(0, MAX_TUTOR_MISSED)) {
		const n = m.item.questions.indexOf(m.q) + 1;
		const what =
			m.q.stem.trim() !== ''
				? cut(oneLine(m.q.stem), 160)
				: m.item.type === 'paragraph-order'
					? `which part of a text comes in place ${n}`
					: `blank ${n} of a text`;
		const chose =
			m.chosen === null
				? 'no answer'
				: typeof m.chosen === 'string'
					? `wrote "${cut(oneLine(m.chosen), 60)}"`
					: `chose "${cut(oneLine(m.q.choices[m.chosen] ?? ''), 60)}"`;
		const right = m.q.accept !== undefined ? m.q.accept[0] : plainText(m.q.choices[m.q.answer] ?? '');
		const tests = m.q.tests?.word
			? `; tests the word ${m.q.tests.word.form}${m.q.tests.word.reading ? ` (${m.q.tests.word.reading})` : ''}`
			: m.q.tests?.grammar
				? `; tests the grammar point ${grammarTitle(m.q.tests.grammar)}`
				: '';
		const line = `Missed (${m.item.type}): ${what} — ${chose}, right "${cut(oneLine(right), 60)}"${tests}.`;
		facts.push(cut(oneLine(line), MAX_TUTOR_FACT));
	}
	return facts;
}
