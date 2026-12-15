// The Study place (v0.11.0 design §8, §10; Study board; #358): the tiles of the Study members that are on, in the
// board's order, each with its count, and the line under Study all. Pure: the counts come from the session builder
// (setupPlan's queue for the cards, the grammar review round, the drill states, the mistake notebook).

import type { FrameSection } from '#lib/frame/sections.ts';
import { t } from '#lib/i18n/index.ts';
import { formatNumber } from '#lib/i18n/format.ts';
import { isDrillDue, type DrillStates } from '#lib/studycore/drills.ts';
import type { IconName } from '#lib/ui/index.ts';

/** The counts behind the badges; null while unknown (no badge). */
export interface HubCounts {
	/** The cards Start plans (setupPlan `session`). */
	cards: number | null;
	/** Answered drill items due now. */
	drills: number | null;
	/** Grammar points due or new in the review round. */
	grammar: number | null;
	/** Items in the mistake notebook. */
	mistakes: number | null;
}

export interface HubTile {
	id: string;
	label: string;
	href: string;
	icon: IconName;
	badge?: string;
	badgeLabel?: string;
}

/** The Study board's order of the members we have (Listening and Speaking are card kinds, not places, today). */
const ORDER = ['courses', 'flashcards', 'practice', 'grammar', 'scripts', 'journal'];

function badge(count: number | null, label: (count: number) => string): Pick<HubTile, 'badge' | 'badgeLabel'> {
	return count === null || count <= 0 ? {} : { badge: formatNumber(count), badgeLabel: label(count) };
}

/**
 * studyTiles: the visible Study members (frame order in, the board's order out; a member the board does not draw,
 * a plugin section, keeps its frame order after them), then the mistake notebook, with their counts as badges.
 */
export function studyTiles(members: readonly FrameSection[], counts: HubCounts): HubTile[] {
	const rank = (id: string): number => {
		const at = ORDER.indexOf(id);
		return at < 0 ? ORDER.length : at;
	};
	const due = (count: number): string => t('study.place.due', { count });
	const counted: Record<string, number | null> = {
		flashcards: counts.cards,
		practice: counts.drills,
		grammar: counts.grammar
	};
	const tiles: HubTile[] = [...members]
		.map((m, i) => ({ m, i }))
		.sort((a, b) => rank(a.m.id) - rank(b.m.id) || a.i - b.i)
		.map(({ m }) => ({
			id: m.id,
			label: m.label,
			href: m.href,
			icon: m.icon,
			...badge(counted[m.id] ?? null, due)
		}));
	tiles.push({
		id: 'notebook',
		label: t('study.notebook.title'),
		href: '/notebook',
		icon: 'bookmark',
		...badge(counts.mistakes, (count) => t('study.place.toPractise', { count }))
	});
	return tiles;
}

/** drillsDue: the answered drill items due at `now`, of the drills that apply to the workspace (`drills`). */
export function drillsDue(states: DrillStates, now: number, drills: readonly string[]): number {
	const on = new Set(drills);
	let n = 0;
	for (const state of states.values()) if (on.has(state.drill) && isDrillDue(state, now)) n++;
	return n;
}

/** studyAllSub: the line under the Study place's Study all: what Start plans (the cards, grammar when in the mix). */
export function studyAllSub(counts: { cards: number | null; grammar: number | null }): string {
	if (counts.cards === null) return '';
	const parts: string[] = [];
	if (counts.cards > 0) parts.push(t('study.place.cards', { count: counts.cards }));
	if ((counts.grammar ?? 0) > 0) parts.push(t('study.place.grammar', { count: counts.grammar ?? 0 }));
	return parts.length === 0 ? t('study.place.nothingDue') : parts.join(' · ');
}
