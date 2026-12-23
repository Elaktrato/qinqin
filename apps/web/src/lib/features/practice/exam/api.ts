// The exam pack routes (#659, server: handlers_exampacks.go), read leniently (pack.ts).

import { api } from '#lib/api/client.ts';
import { parsePack, parsePackInfo, type ExamPack, type ExamPackInfo } from './pack';

/** GET /api/exam-packs?language=: the installed exam packs of the language, readable ones only. */
export async function listExamPacks(language: string): Promise<ExamPackInfo[]> {
	const v = await api<{ packs?: unknown }, 'GET /api/exam-packs'>(
		`/api/exam-packs?language=${encodeURIComponent(language)}`
	);
	return Array.isArray(v?.packs) ? v.packs.map(parsePackInfo).filter((p): p is ExamPackInfo => p !== null) : [];
}

/** GET /api/exam-packs/{id}: the pack with its items; null when it is not readable. */
export async function getExamPack(id: string): Promise<ExamPack | null> {
	const v = await api<unknown, 'GET /api/exam-packs/{id}'>(`/api/exam-packs/${encodeURIComponent(id)}`);
	return parsePack(v);
}

/** The tutor's note as POST /api/exams/tutor answers it. */
export interface TutorAnswer {
	provider: string;
	model: string;
	text: string;
}

/** POST /api/exams/tutor: the exam's facts (tutor.ts) written up as a note in `explanationLanguage`. */
export function writeTutorNote(
	language: string,
	level: string,
	facts: readonly string[],
	explanationLanguage: string
): Promise<TutorAnswer> {
	return api<TutorAnswer, 'POST /api/exams/tutor'>('/api/exams/tutor', {
		method: 'POST',
		body: { language, level, facts: [...facts], ...(explanationLanguage === 'en' ? {} : { explanationLanguage }) }
	});
}

/** A report word resolved to its dictionary entry: its id, written form, reading and one gloss. */
export interface ExamWordEntry {
	id: number;
	written: string;
	reading: string;
	gloss: string;
}

/** POST /api/exam-packs/words: each word's entry, null where no installed dictionary has it. */
export async function resolveExamWords(
	language: string,
	words: readonly { form: string; reading?: string }[]
): Promise<(ExamWordEntry | null)[]> {
	if (words.length === 0) return [];
	const v = await api<{ entries?: unknown }, 'POST /api/exam-packs/words'>('/api/exam-packs/words', {
		method: 'POST',
		body: {
			language,
			words: words.map((w) => (w.reading ? { form: w.form, reading: w.reading } : { form: w.form }))
		}
	});
	const list = Array.isArray(v?.entries) ? v.entries : [];
	return words.map((_, i) => {
		const e: unknown = list[i];
		if (typeof e !== 'object' || e === null) return null;
		const r = e as Record<string, unknown>;
		if (typeof r.id !== 'number') return null;
		const first: unknown = Array.isArray(r.readings) ? r.readings[0] : null;
		const reading =
			typeof first === 'object' && first !== null && typeof (first as { value?: unknown }).value === 'string'
				? (first as { value: string }).value
				: '';
		return {
			id: r.id,
			written: typeof r.written === 'string' ? r.written : '',
			reading,
			gloss: typeof r.gloss === 'string' ? r.gloss : ''
		};
	});
}
