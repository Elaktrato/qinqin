// The weekly coach's words (coach.ts): one sentence per point in the interface language, with where to act on it.
// The same sentences are the points an AI key writes up (loadCoach.ts).

import { flashcardsHref } from '#lib/features/flashcards/route.ts';
import { LEECHES_QUERY } from '#lib/features/flashcards/session/leechStep.ts';
import { categoryLabel } from '#lib/features/journal/corrections.ts';
import { formatDay, formatList } from '#lib/i18n/format.ts';
import { t } from '#lib/i18n/index.ts';
import { PRACTISE_HREF } from '#lib/notebook/href.ts';
import { groupLabel } from '#lib/notebook/view.ts';
import { PLAN_HREF } from '#lib/studyplan/planText.ts';
import type { CoachItem } from './coach';

export interface CoachLine {
	key: CoachItem['kind'];
	text: string;
	/** Where to act on it, with the link's words; absent for the study days. */
	link?: { href: string; label: string };
}

/** coachLine: the sentence of one coach point and the link to act on it. */
export function coachLine(item: CoachItem): CoachLine {
	switch (item.kind) {
		case 'plan': {
			const date = formatDay(item.date, { dateStyle: 'medium' });
			const key =
				item.status === 'behind'
					? 'weekly.coach.planBehind'
					: item.status === 'ahead'
						? 'weekly.coach.planAhead'
						: 'weekly.coach.planOnTrack';
			return {
				key: item.kind,
				text: t(key, { count: item.perDay, level: item.level, date }),
				link: { href: PLAN_HREF, label: t('weekly.coach.planLink') }
			};
		}
		case 'days':
			return {
				key: item.kind,
				text:
					item.active === 7
						? t('weekly.coach.daysEvery')
						: t('weekly.coach.days', { count: item.target, active: item.active })
			};
		case 'leeches':
			return {
				key: item.kind,
				text:
					item.words.length === 0
						? t('weekly.coach.leechesUnnamed', { count: item.count })
						: t('weekly.coach.leeches', { count: item.count, words: formatList(item.words) }),
				link: {
					href: `${flashcardsHref({ view: 'cards' })}?${LEECHES_QUERY}`,
					label: t('weekly.coach.leechesLink')
				}
			};
		case 'notebook':
			return {
				key: item.kind,
				text: t('weekly.coach.notebook', {
					count: item.count,
					group: groupLabel(item.group),
					inGroup: item.inGroup
				}),
				link: { href: PRACTISE_HREF, label: t('weekly.coach.notebookLink') }
			};
		case 'journal':
			return {
				key: item.kind,
				text: t('weekly.coach.journal', { count: item.count, category: categoryLabel(item.category) }),
				link: { href: '/journal', label: t('weekly.coach.journalLink') }
			};
	}
}
