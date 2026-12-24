// The explanation language of grammar lessons (#766, docs/contracts/grammar/explanation.json). A grammar pack names the
// language its lessons are explained in (`glossLanguage`, English when absent) and, when it explains the lessons of
// another pack under the same ids, that pack (`translationOf`): `ru-grammar-de` is `ru-grammar` in German. A workspace
// shows one pack of such a group, the one in its explanation language (the workspace-settings key `grammarLanguage`,
// else its meaning language, else the interface language, else English), and a lesson run is recorded under the point
// of the group's source pack, so switching keeps the progress, the reviews and a course's or a class's done marks.

import { primaryLanguage } from '#lib/languages/primary.ts';
import { grammarPoint } from '#lib/studycore/grammarRuns.ts';

/** The workspace-settings key (docs/contracts/settings/workspace-settings.json). */
export const GRAMMAR_LANGUAGE_KEY = 'grammarLanguage';

/** The pack members the rules read. */
export interface ExplainedPack {
	packId: string;
	glossLanguage?: string;
	translationOf?: string;
}

const LANGUAGE = /^[a-z]{2,3}$/;

/** primary: the lower-case primary subtag of a language tag ("pt-PT" is "pt"); "" when it is none. */
function primary(tag: string | null | undefined): string {
	const p = primaryLanguage(tag ?? '');
	return LANGUAGE.test(p) ? p : '';
}

/** readGrammarLanguage reads `settings.grammarLanguage`: a language code (its primary subtag), else null. */
export function readGrammarLanguage(settings: Record<string, unknown> | null | undefined): string | null {
	const stored = settings?.[GRAMMAR_LANGUAGE_KEY];
	return typeof stored === 'string' ? primary(stored) || null : null;
}

/** grammarLanguagePatch: the merge patch that stores a language (null removes the choice). */
export function grammarLanguagePatch(language: string | null): Record<string, unknown> {
	return { [GRAMMAR_LANGUAGE_KEY]: language === null ? null : primary(language) || null };
}

/** explanationOf: the language a pack's lessons are explained in (en when it names none). */
export function explanationOf(pack: ExplainedPack): string {
	return primary(pack.glossLanguage) || 'en';
}

/** sourceOf: the pack whose points a pack's lessons are recorded under: the one it translates, else itself. */
export function sourceOf(pack: ExplainedPack): string {
	return pack.translationOf?.trim() || pack.packId;
}

/** pointOf: the grammar point of a pack's lesson, the same in every explanation language of the lesson. */
export function pointOf(pack: ExplainedPack, lessonId: string): string {
	return grammarPoint(sourceOf(pack), lessonId);
}

/** groups: the packs by their source, in the order the sources first occur. */
function groups<T extends ExplainedPack>(packs: readonly T[]): T[][] {
	const by = new Map<string, T[]>();
	for (const p of packs) {
		const g = by.get(sourceOf(p));
		if (g) g.push(p);
		else by.set(sourceOf(p), [p]);
	}
	return [...by.values()];
}

/**
 * explanationLanguages: the languages a workspace can choose between: those of the packs of a group of more than one
 * explanation language, in pack order (a source before its translations); empty when no group offers a choice.
 */
export function explanationLanguages(packs: readonly ExplainedPack[]): string[] {
	const out: string[] = [];
	for (const g of groups(packs)) {
		const languages = [...new Set(g.map(explanationOf))];
		if (languages.length > 1) for (const l of languages) if (!out.includes(l)) out.push(l);
	}
	return out;
}

/**
 * chooseExplanation: the workspace's explanation language among the packs': the first of `prefer` (the stored choice,
 * the meaning language, the interface language) that one of them offers, else English when offered, else the first
 * offered; null when the packs offer no choice.
 */
export function chooseExplanation(
	packs: readonly ExplainedPack[],
	prefer: readonly (string | null | undefined)[]
): string | null {
	const offered = explanationLanguages(packs);
	if (offered.length === 0) return null;
	for (const p of [...prefer, 'en']) {
		const code = primary(p);
		if (offered.includes(code)) return code;
	}
	return offered[0] ?? null;
}

/**
 * shownPacks: the packs a workspace explained in `language` sees, in their order: of each group the pack in that
 * language, else its source, else its first pack; a pack of its own always.
 */
export function shownPacks<T extends ExplainedPack>(packs: readonly T[], language: string | null): T[] {
	const keep = new Set<T>();
	const code = primary(language);
	for (const g of groups(packs)) {
		const pick = g.find((p) => explanationOf(p) === code) ?? g.find((p) => p.packId === sourceOf(p)) ?? (g[0] as T);
		keep.add(pick);
	}
	return packs.filter((p) => keep.has(p));
}

/**
 * oneLessonEach: of the lessons of the same point (one lesson in several explanation languages, a word page's lesson
 * links), the one in the first of `prefer` that has it, else the first; in the lessons' order.
 */
export function oneLessonEach<T extends { point: string; glossLanguage?: string }>(
	lessons: readonly T[],
	prefer: readonly (string | null | undefined)[]
): T[] {
	const codes = prefer.map(primary).filter((c) => c !== '');
	const best = new Map<string, T>();
	const rank = (l: T): number => {
		const i = codes.indexOf(primary(l.glossLanguage) || 'en');
		return i < 0 ? codes.length : i;
	};
	for (const l of lessons) {
		const held = best.get(l.point);
		if (held === undefined || rank(l) < rank(held)) best.set(l.point, l);
	}
	return lessons.filter((l) => best.get(l.point) === l);
}
