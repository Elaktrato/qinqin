// Every string the milestones show, in one pure module (interface-string
// keys come with v0.4.0 item 8). Dates are civil dates formatted in UTC so
// the browser's zone never shifts them (the weekly ruling).

import { parseMilestoneId, type CourseFamily, type MilestoneFamily, type ThresholdFamily } from './catalogue';
import type { BoardArea } from './board';
import type { CardPlan } from './plan';
import { labelRecord, t, type MessageKey } from '#lib/i18n/index.ts';
import { formatDay, formatNumber } from '#lib/i18n/format.ts';
import { formatDuration } from '#lib/stats/readingTime.ts';

/** Titles per family: `{n}` the threshold, `{level}` the level's name (catalogue.json `titles`). */
const TITLES: Record<ThresholdFamily, MessageKey> = {
	reviews: 'milestones.title.reviews',
	'words-studied': 'milestones.title.wordsStudied',
	'words-mature': 'milestones.title.wordsMature',
	'characters-learned': 'milestones.title.charactersLearned',
	streak: 'milestones.title.streak',
	'days-active': 'milestones.title.daysActive',
	'reading-hours': 'milestones.title.readingHours',
	'journal-entries': 'milestones.title.journalEntries',
	'grammar-lessons': 'milestones.title.grammarLessons',
	'drill-answers': 'milestones.title.drillAnswers',
	'card-kinds': 'milestones.title.cardKinds',
	'listening-reviews': 'milestones.title.listeningReviews',
	'speaking-reviews': 'milestones.title.speakingReviews',
	'dictation-reviews': 'milestones.title.dictationReviews',
	'writing-reviews': 'milestones.title.writingReviews',
	'texts-read': 'milestones.title.textsRead',
	'reading-days': 'milestones.title.readingDays',
	'perfect-weeks': 'milestones.title.perfectWeeks',
	'weekend-warrior': 'milestones.title.weekendWarrior',
	'day-reviews': 'milestones.title.dayReviews',
	'early-bird': 'milestones.title.earlyBird',
	'night-owl': 'milestones.title.nightOwl',
	comeback: 'milestones.title.comeback',
	'friends-made': 'milestones.title.friendsMade',
	'claps-received': 'milestones.title.clapsReceived',
	'deck-importers': 'milestones.title.deckImporters',
	'challenges-joined': 'milestones.title.challengesJoined',
	'challenges-completed': 'milestones.title.challengesCompleted'
};

/** Course titles (#225): `{course}`, `{unit}`, `{section}`, `{script}` the names, `{n}` a threshold. */
const COURSE_TITLES: Record<CourseFamily, MessageKey> = {
	'course-started': 'milestones.title.courseStarted',
	'course-unit': 'milestones.title.courseUnit',
	'course-section': 'milestones.title.courseSection',
	'course-script': 'milestones.title.courseScript',
	'course-characters': 'milestones.title.courseCharacters',
	'course-words': 'milestones.title.courseWords',
	'course-graduated': 'milestones.title.courseGraduated'
};

/** The names key of a course part (courseReached.ts courseNames builds them). */
const COURSE_NAME: Partial<Record<CourseFamily, (course: string, part: string) => string>> = {
	'course-unit': (course, part) => `course:${course}:unit:${part}`,
	'course-section': (course, part) => `course:${course}:section:${part}`,
	'course-script': (_course, part) => `script:${part}`
};

/**
 * milestoneTitle: "1,000 reviews", "HSK Words · HSK 1 complete", "Unit done:
 * Hello". `names` maps a level deck id to the level's name, and a course's
 * keys (`course:<course>`, `course:<course>:unit:<unit>`,
 * `course:<course>:section:<section>`, `script:<script>`) to theirs. Null for
 * an id this client does not know, or one whose level or course it cannot name
 * (no longer installed, not held on this device).
 */
export function milestoneTitle(id: string, names: ReadonlyMap<string, string>, locale?: string): string | null {
	const parsed = parseMilestoneId(id);
	if (parsed === null) return null;
	if ('course' in parsed) {
		const course = names.get(`course:${parsed.course}`);
		if (course === undefined) return null;
		const key = COURSE_TITLES[parsed.family];
		if ('threshold' in parsed) {
			return t(key, { count: parsed.threshold, n: formatNumber(parsed.threshold, {}, locale) });
		}
		if (!('part' in parsed)) return t(key, { course });
		const name = names.get(COURSE_NAME[parsed.family]?.(parsed.course, parsed.part) ?? '');
		if (name === undefined) return null;
		if (parsed.family === 'course-unit') return t(key, { unit: name });
		if (parsed.family === 'course-section') return t(key, { section: name });
		return t(key, { script: name });
	}
	if (!('threshold' in parsed)) {
		const name = names.get(parsed.deckId);
		return name === undefined ? null : t('milestones.title.levelComplete', { level: name });
	}
	const count = parsed.threshold;
	return t(TITLES[parsed.family], { count, n: formatNumber(count, {}, locale) });
}

/** cardHeading: "Milestone reached", "3 milestones reached", "You have reached 14 milestones". */
export function cardHeading(plan: CardPlan, locale?: string): string {
	if (plan.kind === 'none') return '';
	if (plan.kind === 'recent') {
		const count = plan.items.length;
		return count === 1 ? t('milestones.card.reachedOne') : t('milestones.card.reachedRecent', { count });
	}
	return t('milestones.card.reachedTotal', { count: plan.count, n: formatNumber(plan.count, {}, locale) });
}

/**
 * statusText: what the status region announces when a card appears —
 * "Milestone reached: 100 reviews", "2 milestones reached: …", "You have
 * reached 14 milestones"; '' for no card.
 */
export function statusText(plan: CardPlan, titles: ReadonlyMap<string, string>, locale?: string): string {
	const heading = cardHeading(plan, locale);
	if (plan.kind !== 'recent') return heading;
	return t('milestones.card.status', { heading, titles: plan.items.map((r) => titles.get(r.id) ?? r.id).join(', ') });
}

/** "and 11 more" under a summary card's three names. */
export function moreText(more: number, locale?: string): string {
	return t('milestones.card.more', { n: formatNumber(more, {}, locale) });
}

/** reachedOn: "reached 3 November 2026" (the civil date, never shifted by the zone). */
export function reachedOn(day: string, locale?: string): string {
	return t('milestones.reachedOn', {
		date: formatDay(day, { day: 'numeric', month: 'long', year: 'numeric' }, locale)
	});
}

/** titleWithDay: "1,000 reviews, reached 3 November 2026". */
export function titleWithDay(title: string, day: string, locale?: string): string {
	return t('milestones.titleWithDay', { title, reached: reachedOn(day, locale) });
}

export const MILESTONE_TEXT = labelRecord({
	section: 'milestones.section',
	dismiss: 'milestones.dismiss',
	seeAll: 'milestones.seeAll',
	isNew: 'milestones.isNew',
	empty: 'milestones.empty',
	weekLine: 'milestones.weekLine',
	none: 'milestones.none'
});

/** The full list's words per family: the row's name and how it is earned. */
const FAMILY_TEXT: Record<MilestoneFamily, readonly [MessageKey, MessageKey]> = {
	reviews: ['milestones.family.reviews', 'milestones.hint.reviews'],
	'words-studied': ['milestones.family.wordsStudied', 'milestones.hint.wordsStudied'],
	'words-mature': ['milestones.family.wordsMature', 'milestones.hint.wordsMature'],
	'characters-learned': ['milestones.family.charactersLearned', 'milestones.hint.charactersLearned'],
	streak: ['milestones.family.streak', 'milestones.hint.streak'],
	'days-active': ['milestones.family.daysActive', 'milestones.hint.daysActive'],
	'reading-hours': ['milestones.family.readingHours', 'milestones.hint.readingHours'],
	'journal-entries': ['milestones.family.journalEntries', 'milestones.hint.journalEntries'],
	'level-complete': ['milestones.family.levelComplete', 'milestones.hint.levelComplete'],
	'course-started': ['milestones.family.courseStarted', 'milestones.hint.courseStarted'],
	'course-unit': ['milestones.family.courseUnit', 'milestones.hint.courseUnit'],
	'course-section': ['milestones.family.courseSection', 'milestones.hint.courseSection'],
	'course-script': ['milestones.family.courseScript', 'milestones.hint.courseScript'],
	'course-characters': ['milestones.family.courseCharacters', 'milestones.hint.courseCharacters'],
	'course-words': ['milestones.family.courseWords', 'milestones.hint.courseWords'],
	'course-graduated': ['milestones.family.courseGraduated', 'milestones.hint.courseGraduated'],
	'grammar-lessons': ['milestones.family.grammarLessons', 'milestones.hint.grammarLessons'],
	'drill-answers': ['milestones.family.drillAnswers', 'milestones.hint.drillAnswers'],
	'card-kinds': ['milestones.family.cardKinds', 'milestones.hint.cardKinds'],
	'listening-reviews': ['milestones.family.listeningReviews', 'milestones.hint.listeningReviews'],
	'speaking-reviews': ['milestones.family.speakingReviews', 'milestones.hint.speakingReviews'],
	'dictation-reviews': ['milestones.family.dictationReviews', 'milestones.hint.dictationReviews'],
	'writing-reviews': ['milestones.family.writingReviews', 'milestones.hint.writingReviews'],
	'texts-read': ['milestones.family.textsRead', 'milestones.hint.textsRead'],
	'reading-days': ['milestones.family.readingDays', 'milestones.hint.readingDays'],
	'perfect-weeks': ['milestones.family.perfectWeeks', 'milestones.hint.perfectWeeks'],
	'weekend-warrior': ['milestones.family.weekendWarrior', 'milestones.hint.weekendWarrior'],
	'day-reviews': ['milestones.family.dayReviews', 'milestones.hint.dayReviews'],
	'early-bird': ['milestones.family.earlyBird', 'milestones.hint.earlyBird'],
	'night-owl': ['milestones.family.nightOwl', 'milestones.hint.nightOwl'],
	comeback: ['milestones.family.comeback', 'milestones.hint.comeback'],
	'friends-made': ['milestones.family.friendsMade', 'milestones.hint.friendsMade'],
	'claps-received': ['milestones.family.clapsReceived', 'milestones.hint.clapsReceived'],
	'deck-importers': ['milestones.family.deckImporters', 'milestones.hint.deckImporters'],
	'challenges-joined': ['milestones.family.challengesJoined', 'milestones.hint.challengesJoined'],
	'challenges-completed': ['milestones.family.challengesCompleted', 'milestones.hint.challengesCompleted']
};

const AREA_TEXT: Record<BoardArea, MessageKey> = {
	study: 'milestones.area.study',
	words: 'milestones.area.words',
	skills: 'milestones.area.skills',
	reading: 'milestones.area.reading',
	badges: 'milestones.area.badges',
	community: 'milestones.area.community',
	levels: 'milestones.area.levels',
	course: 'milestones.area.course'
};

/** familyName: "Reviews", "Early bird" (a row of the full list). */
export function familyName(family: MilestoneFamily): string {
	return t(FAMILY_TEXT[family][0]);
}

/** familyHint: how a family's milestones are earned, one sentence. */
export function familyHint(family: MilestoneFamily): string {
	return t(FAMILY_TEXT[family][1]);
}

/** areaName: an area heading of the full list. */
export function areaName(area: BoardArea): string {
	return t(AREA_TEXT[area]);
}

const DAY_FAMILIES: ReadonlySet<MilestoneFamily> = new Set([
	'streak',
	'days-active',
	'reading-days',
	'early-bird',
	'night-owl'
]);

/** leftText: what is left to a threshold, "6 days to go", "2 h 15 min to go", "480 to go" (reading in seconds). */
export function leftText(family: MilestoneFamily, left: number, locale?: string): string {
	if (family === 'reading-hours') return t('milestones.next.timeLeft', { time: formatDuration(left) });
	if (DAY_FAMILIES.has(family))
		return t('milestones.next.daysLeft', { count: left, n: formatNumber(left, {}, locale) });
	return t('milestones.next.left', { n: formatNumber(left, {}, locale) });
}

/** amountText: a value in the family's measure, "1,200" or "2 h 15 min" (reading in seconds). */
export function amountText(family: MilestoneFamily, value: number, locale?: string): string {
	return family === 'reading-hours' ? formatDuration(value) : formatNumber(value, {}, locale);
}
