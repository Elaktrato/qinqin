// The words of the friends page (#236, docs/contracts/friends/): what a friend shares as lines, a course title in the
// interface language, and the shared goal's bar. Pure: the page stays thin.
import type { PairGoal, Shared, Title } from '#lib/api/friends.ts';
import { getLanguage, t } from '#lib/i18n/index.ts';
import { languageLabel } from '#lib/languages/index.ts';

/** titleIn picks the interface language's text of a title, else English, else any. */
export function titleIn(title: Title | null, lang: string = getLanguage()): string {
	if (!title) return '';
	return title[lang] ?? title.en ?? Object.values(title)[0] ?? '';
}

/** sharedLines words what a friend shares, one line per shared item, in the order of the switches. */
export function sharedLines(s: Shared): string[] {
	const lines: string[] = [];
	if (s.streak) {
		const run = t('friends.shared.streak', { count: s.streak.current });
		lines.push(s.streak.todayDone ? t('friends.shared.streakToday', { run }) : run);
	}
	if (s.goal) {
		if (s.goal.workspaces.length === 0) lines.push(t('friends.shared.noGoal'));
		for (const g of s.goal.workspaces) {
			const args = { language: languageLabel(g.language), amount: g.amount, target: g.target };
			const line = t(g.unit === 'minutes' ? 'friends.shared.goalMinutes' : 'friends.shared.goal', args);
			lines.push(g.met ? t('friends.shared.goalMet', { line }) : line);
		}
	}
	if (s.week) {
		lines.push(
			t('friends.shared.week', { days: s.week.daysActive, reviews: s.week.reviews, minutes: s.week.studyMinutes })
		);
	}
	if (s.course) {
		const course = titleIn(s.course.title);
		const section = titleIn(s.course.section);
		if (course === '') lines.push(t('friends.shared.noCourse'));
		else if (s.course.level !== null)
			lines.push(t('friends.shared.courseLevel', { course, section, level: s.course.level }));
		else lines.push(t('friends.shared.course', { course, section }));
	}
	return lines;
}

/** goalBar is the shared bar of an accepted goal: both people's days that reached the minutes, out of 14. */
export function goalBar(g: PairGoal): { done: number; of: number } {
	return { done: Math.min(7, g.me?.days ?? 0) + Math.min(7, g.friend?.days ?? 0), of: 14 };
}

/** validMinutes reads the goal field: a whole number of minutes in 5..240, else null. */
export function validMinutes(raw: string): number | null {
	const n = Number(raw.trim());
	return Number.isInteger(n) && n >= 5 && n <= 240 ? n : null;
}
