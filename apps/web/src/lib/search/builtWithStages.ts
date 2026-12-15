// The Dictionary's "built with" characters of a part (#71, #361), with your stage of each: the components and the
// character universe of the language, and the workspace's study history when there is one (charStages.ts). A history
// that fails to load leaves every stage at none.
import { fetchCharacters } from '#lib/api/characters.ts';
import { fetchComponents } from '#lib/api/components.ts';
import type { Session } from '#lib/context/session.svelte.ts';
import type { Stage } from '#lib/stages/stages.ts';
import { charStager } from './charStages';
import { builtWith, type BuiltWithChar } from './dictionaryView';

export interface BuiltWithView {
	part: string;
	total: number;
	chars: (BuiltWithChar & { stage: Stage })[];
}

/** The characters built with `part` (at most `max`); `ws` null (signed out, no workspace) shows no stages. */
export async function builtWithStages(
	session: Pick<Session, 'study' | 'zone' | 'caches'>,
	part: string,
	language: string,
	ws: number | null,
	max: number
): Promise<BuiltWithView> {
	const [components, universe, stagesOf] = await Promise.all([
		fetchComponents(session.caches.components, language),
		fetchCharacters(session.caches.characters, language),
		ws === null ? Promise.resolve(null) : charStager(session, ws).catch(() => null)
	]);
	const found = builtWith(part, components.chars, universe.chars, max);
	const stages = stagesOf?.(found.chars.map((c) => c.glyph)) ?? new Map<string, Stage>();
	return {
		part,
		total: found.total,
		chars: found.chars.map((c) => ({ ...c, stage: stages.get(c.glyph) ?? 'none' }))
	};
}
