// The frame's sections (v0.11.0 design §8, #356; docs/contracts/settings/nav-layout.json): the five places — Study,
// Read, Dictionary, Progress, Community — and their members, in one frame order, and which one a path belongs to.
// Pure, so the order and the matching are tested without rendering.
//
// Ids are the ones the bottom bar has always stored (a feature slug, `search`, `stats`, `home`), so the person's
// own pins keep their meaning: Read is the reader (`reader`), Dictionary is `search`, Progress is `stats`. Study
// and Community are new ids. The study features (Decks, Practice, Grammar, Scripts, Courses, the Journal) are
// members of Study: the Study place lists them, and they can still be pinned to the bar.
//
// Order: the places, then any other top-level section (a plugin section), then the members in the features'
// fixed order. Before the switches are loaded only the place that needs no switch shows (Dictionary),
// so a switched-off feature never flashes in.

import { t } from '#lib/i18n/index.ts';
import { COMMUNITY_FEATURE_ID, coreFeatures, featureEnabled } from '#lib/features/index.ts';
import type { FeatureSwitchesValue } from '#lib/features/switches.svelte.ts';
import { ICONS, type IconName } from '#lib/ui/icons/lucide.ts';

export interface FrameSection {
	/** Stable id: a feature slug, `study`, `search`, `community`, `home`. */
	id: string;
	/** The tooltip, the accessible name and the label (catalogue text). */
	label: string;
	href: string;
	icon: IconName;
	/** Path prefixes that count as this section (whole segments). */
	match: string[];
	/** The place a member belongs to (`study`); absent for a place, Home and any other top-level section. */
	parent?: string;
}

/** The ids of the five places, in their order (the default bar). */
export const PLACE_IDS = ['study', 'reader', 'search', 'stats', 'community'] as const;
export const STUDY_ID = 'study';
export const COMMUNITY_ID = 'community';

const MEMBER_ICONS: Record<string, string> = {
	flashcards: 'study',
	journal: 'journal',
	grammar: 'grammar',
	scripts: 'words',
	practice: 'repeat',
	courses: 'map'
};
/** The features that are places of their own (Read, Progress); every other feature is a member of Study. */
const PLACE_FEATURES = new Set(['reader', 'stats']);
/** The community pages (the Community place, #356; each also reachable from its own links). */
export const COMMUNITY_PATHS = [
	'/community',
	'/friends',
	'/groups',
	'/challenges',
	'/assignments',
	'/shared-journal',
	'/announcements',
	'/people'
];

/** iconOf maps an icon name to the icon set; unknown or absent names get the generic `plugin` icon. */
export function iconOf(name: string | undefined): IconName {
	return name !== undefined && Object.hasOwn(ICONS, name) ? (name as IconName) : 'plugin';
}

/** homeSection: Home, the logo's target, and the side menu's first row. */
export function homeSection(): FrameSection {
	return { id: 'home', label: t('nav.home'), href: '/', icon: 'home', match: [] };
}

/**
 * frameSections lists the sections (Home not included): the visible places, then the visible members of Study. A
 * feature with an `appliesTo` (the writing-system trainer, Practice) shows only for a workspace language it accepts;
 * no language (no workspace): it is left out. Study shows while one of its members does.
 */
export function frameSections(state: FeatureSwitchesValue, language: string | null = null): FrameSection[] {
	const ready = state.status === 'ready';
	const on = (id: string) => ready && featureEnabled(id, state.list);
	const members: FrameSection[] = coreFeatures
		.filter(
			(f) =>
				!PLACE_FEATURES.has(f.id) &&
				on(f.id) &&
				(f.appliesTo === undefined || (language !== null && f.appliesTo(language)))
		)
		.map((f) => ({
			id: f.slug,
			label: f.title,
			href: f.href,
			icon: iconOf(MEMBER_ICONS[f.slug]),
			match: [f.href],
			parent: STUDY_ID
		}));
	const studyPaths = [
		'/study',
		'/notebook',
		...coreFeatures.filter((f) => !PLACE_FEATURES.has(f.id)).map((f) => f.href)
	];
	const places: FrameSection[] = [];
	if (members.length > 0)
		places.push({ id: STUDY_ID, label: t('nav.study'), href: '/study', icon: 'study', match: studyPaths });
	if (on('reader'))
		places.push({ id: 'reader', label: t('nav.read'), href: '/reader', icon: 'reader', match: ['/reader'] });
	places.push({
		id: 'search',
		label: t('nav.dictionary'),
		href: '/search',
		icon: 'search',
		match: ['/search', '/entry', '/lookups', '/corrections', '/sayings']
	});
	if (on('stats'))
		places.push({
			id: 'stats',
			label: t('nav.progress'),
			href: '/stats',
			icon: 'stats',
			match: ['/stats', '/plan']
		});
	// Community has a switch of its own (Settings → Parts of the app, the designer review of 2026-12-29).
	if (on(COMMUNITY_FEATURE_ID))
		places.push({
			id: COMMUNITY_ID,
			label: t('nav.community'),
			href: '/community',
			icon: 'community',
			match: COMMUNITY_PATHS
		});
	return [...places, ...members];
}

/** topSections: the sections that are no place's member (the desktop bar and the side menu list these). */
export function topSections(sections: readonly FrameSection[]): FrameSection[] {
	return sections.filter((s) => s.parent === undefined);
}

/** membersOf: the visible members of a place, in frame order. */
export function membersOf(place: string, sections: readonly FrameSection[]): FrameSection[] {
	return sections.filter((s) => s.parent === place);
}

function under(path: string, prefix: string): boolean {
	return path === prefix || path.startsWith(`${prefix}/`);
}

/**
 * currentSection: the id of the section a path belongs to — the longest matching prefix, a member before its
 * place on the same prefix — `home` for `/` only, else null (Settings, Sources and the account pages).
 */
export function currentSection(path: string, sections: readonly FrameSection[]): string | null {
	if (path === '/') return 'home';
	let best: { section: FrameSection; length: number } | null = null;
	for (const section of sections) {
		for (const prefix of section.match) {
			if (!under(path, prefix)) continue;
			const better =
				best === null ||
				prefix.length > best.length ||
				(prefix.length === best.length && section.parent !== undefined && best.section.parent === undefined);
			if (better) best = { section, length: prefix.length };
		}
	}
	return best?.section.id ?? null;
}

/** placeOf: the place a section belongs to (itself for a place or a top-level section), or null. */
export function placeOf(id: string | null, sections: readonly FrameSection[]): string | null {
	if (id === null) return null;
	const section = sections.find((s) => s.id === id);
	return section === undefined ? null : (section.parent ?? section.id);
}
