// Your stage of characters, for the Dictionary's stage marks (find by parts and the draw page; #361): one load of
// the workspace's study history, then the shared mastery (lib/studycore/mastery, the character map's) for any set
// of glyphs. The stage comes from the mastery score through the shared stage module; nothing is computed here.
import type { Session } from '#lib/context/session.svelte.ts';
import type { Stage } from '#lib/stages/stages.ts';
import { contextForData } from '#lib/studycore/currentContext.ts';
import { loadStudyHistory } from '#lib/studycore/data.ts';
import { masteryForChars } from '#lib/studycore/mastery.ts';
import { activeWeights } from '#lib/studycore/readModel.ts';

export type StagesOf = (glyphs: readonly string[]) => Map<string, Stage>;

/** charStager loads the history of workspace `ws` and returns the stage of each glyph asked for. */
export async function charStager(session: Pick<Session, 'study' | 'zone'>, ws: number): Promise<StagesOf> {
	const history = await loadStudyHistory(session.study, ws);
	const clock = contextForData(session.zone, history, ws).clock;
	const weights = activeWeights(history);
	return (glyphs) => {
		if (glyphs.length === 0) return new Map();
		const scores = masteryForChars(glyphs, history.cards, history.reviews, new Date(), weights, clock);
		return new Map([...scores].map(([c, m]) => [c, m.stage]));
	};
}
