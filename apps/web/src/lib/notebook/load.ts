// What the mistake notebook's page reads (#227): the workspace's study history (queued answers included), the
// notebook derived from it, and the names it shows: the drills' candidate items, the grammar lesson titles and the
// courses the session holds. A name that cannot be loaded falls back to the item's id; the notebook itself never
// waits for the network beyond the history.

import { aiOn } from '#lib/features/index.ts';
import { AI_DRILLS } from '#lib/features/practice/drillSwitches.ts';
import type { Workspace } from '#lib/api/types.ts';
import type { Course } from '#lib/api/courses.ts';
import type { Session } from '#lib/context/session.svelte.ts';
import { getLanguage } from '#lib/i18n/index.ts';
import { heldCourse, refreshCourse } from '#lib/features/courses/courseData.ts';
import { listGrammar } from '#lib/features/grammar/api.ts';
import { deviceStorage } from '#lib/features/practice/applies.ts';
import { availableDrills } from '#lib/features/practice/drills.ts';
import type { DrillDef, DrillItem } from '#lib/features/practice/types.ts';
import { contextForData } from '#lib/studycore/currentContext.ts';
import { loadStudyHistory } from '#lib/studycore/data.ts';
import { notebookItems, type NotebookItem } from '#lib/studycore/notebook.ts';
import { activeWeights } from '#lib/studycore/readModel.ts';
import type { StudyHistory } from '#lib/studycore/types.ts';
import { dueCardIds } from './practise';
import { drillsNamed, notebookCardIds, type NotebookContext } from './view';

export interface NotebookData {
	items: NotebookItem[];
	ctx: NotebookContext;
	/** The notebook's cards that are due now. */
	dueCards: string[];
	/** The decks those cards are in (the session's decks). */
	cardDecks: string[];
}

async function drillItemsOf(
	defs: readonly DrillDef[],
	session: Session,
	workspace: Workspace,
	history: StudyHistory
): Promise<Map<string, Map<string, DrillItem>>> {
	const lists = await Promise.all(
		defs.map((d) => d.items({ session, workspace, history }).catch((): DrillItem[] => []))
	);
	return new Map(defs.map((d, i) => [d.id, new Map(lists[i].map((item) => [item.key, item]))]));
}

async function grammarTitlesOf(items: readonly NotebookItem[], language: string): Promise<Map<string, string>> {
	if (!items.some((item) => item.ref.source === 'grammar')) return new Map();
	try {
		const packs = await listGrammar(language);
		return new Map(packs.flatMap((p) => (p.lessons ?? []).map((l) => [`${p.packId}:${l.id}`, l.title] as const)));
	} catch {
		return new Map();
	}
}

async function coursesOf(session: Session, items: readonly NotebookItem[]): Promise<Map<string, Course>> {
	const ids = [...new Set(items.flatMap((item) => (item.ref.source === 'course' ? [item.ref.course] : [])))];
	const out = new Map<string, Course>();
	await Promise.all(
		ids.map(async (id) => {
			const held = heldCourse(session, id) ?? (await refreshCourse(session, id).catch(() => null));
			if (held !== null) out.set(id, held);
		})
	);
	return out;
}

/** loadNotebook reads the history once and the names the notebook's items need. */
export async function loadNotebook(
	session: Session,
	workspace: Workspace,
	now: Date = new Date()
): Promise<NotebookData> {
	const history = await loadStudyHistory(session.study, workspace.id);
	const items = notebookItems(history);
	const named = new Set(drillsNamed(items));
	// With the learner's AI switch off the AI drills' mistakes are not asked again (their round needs the AI).
	const ai = aiOn(session.features.list);
	const defs = availableDrills(workspace.language, deviceStorage()).filter(
		(d) => named.has(d.id) && (ai || !AI_DRILLS.includes(d.id))
	);
	const [drillItems, grammarTitles, courses] = await Promise.all([
		drillItemsOf(defs, session, workspace, history),
		grammarTitlesOf(items, workspace.language),
		coursesOf(session, items)
	]);
	const cards = new Map(history.cards.map((card) => [card.id, card]));
	const ctxOfDay = contextForData(session.zone, history, workspace.id, now.getTime());
	const notebookCards = notebookCardIds(items);
	const dueCards = dueCardIds(notebookCards, history.reviews, now, activeWeights(history), ctxOfDay, cards);
	const cardDecks = [...new Set(dueCards.flatMap((id) => cards.get(id)?.deckIds ?? []))];
	return {
		items,
		ctx: {
			cards,
			drills: new Map(defs.map((d) => [d.id, d])),
			drillItems,
			grammarTitles,
			courses,
			language: getLanguage()
		},
		dueCards,
		cardDecks
	};
}
