// The words and small rules of the challenge pages (#334, docs/contracts/challenges/): a kind's label, a progress
// line, the bar, a whole-number amount in a kind's range, the challenge's state by date and the notice text. Pure: the
// pages stay thin.
import type { Challenge, ChallengeKind, KindSpec } from '#lib/api/challenges.ts';
import { t, type MessageKey } from '#lib/i18n/index.ts';

export const KIND_LABELS: Record<ChallengeKind, MessageKey> = {
	reviews: 'challenges.kind.reviews',
	readingMinutes: 'challenges.kind.readingMinutes',
	lessons: 'challenges.kind.lessons',
	grammarPoints: 'challenges.kind.grammarPoints',
	journalEntries: 'challenges.kind.journalEntries',
	streakDays: 'challenges.kind.streakDays',
	courseUnit: 'challenges.kind.courseUnit',
	level: 'challenges.kind.level'
};

const PROGRESS: Record<ChallengeKind, MessageKey> = {
	reviews: 'challenges.progress.reviews',
	readingMinutes: 'challenges.progress.readingMinutes',
	lessons: 'challenges.progress.lessons',
	grammarPoints: 'challenges.progress.grammarPoints',
	journalEntries: 'challenges.progress.journalEntries',
	streakDays: 'challenges.progress.streakDays',
	courseUnit: 'challenges.progress.courseUnit',
	level: 'challenges.progress.level'
};

export function kindLabel(kind: ChallengeKind): string {
	return KIND_LABELS[kind] ? t(KIND_LABELS[kind]) : kind;
}

/** progressLine words an amount towards a target of a kind ("120 of 500 reviews"). */
export function progressLine(kind: ChallengeKind, amount: number, target: number): string {
	return PROGRESS[kind] ? t(PROGRESS[kind], { amount, target }) : `${amount} / ${target}`;
}

/** bar is a progress bar's value and maximum: the amount capped at the target. */
export function bar(amount: number, target: number): { value: number; max: number } {
	const max = Math.max(1, target);
	return { value: Math.max(0, Math.min(amount, max)), max };
}

/** validAmount reads an amount field: a whole number in 1..spec.max, else null. */
export function validAmount(raw: string | number | null | undefined, spec: KindSpec | undefined): number | null {
	const s = String(raw ?? '').trim();
	const n = Number(s);
	return spec && s !== '' && Number.isInteger(n) && n >= 1 && n <= spec.max ? n : null;
}

export type ChallengeState = 'upcoming' | 'running' | 'ended';

/** stateOn is the challenge's state on a learner date (YYYY-MM-DD). */
export function stateOn(c: Pick<Challenge, 'start' | 'end'>, today: string): ChallengeState {
	if (today < c.start) return 'upcoming';
	if (today > c.end) return 'ended';
	return 'running';
}

/** isoDate is a local calendar date as YYYY-MM-DD, days later. */
export function isoDate(now: Date, days = 0): string {
	const d = new Date(now.getFullYear(), now.getMonth(), now.getDate() + days);
	const p = (n: number) => String(n).padStart(2, '0');
	return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())}`;
}

/** noticeText words a participant's notice about a challenge. */
export function noticeText(c: Pick<Challenge, 'name' | 'notice'>): string {
	if (c.notice === 'met') return t('challenges.notice.met', { name: c.name });
	if (c.notice === 'endsSoon') return t('challenges.notice.endsSoon', { name: c.name });
	return '';
}

/** splitChallenges: running and upcoming (in the server's order) apart from finished (the latest end first). */
export function splitChallenges<T extends Pick<Challenge, 'start' | 'end'>>(list: readonly T[], today: string): { running: T[]; finished: T[] } {
	const running = list.filter((c) => stateOn(c, today) !== 'ended');
	const finished = list.filter((c) => stateOn(c, today) === 'ended').sort((a, b) => (a.end < b.end ? 1 : a.end > b.end ? -1 : 0));
	return { running, finished };
}

/** daysLeft: the learner days from today to end, both counted (0 once it ended). */
export function daysLeft(end: string, today: string): number {
	// Local calendar days at noon: a daylight-saving change moves the difference by an hour, never a day.
	const day = (s: string) => new Date(Number(s.slice(0, 4)), Number(s.slice(5, 7)) - 1, Number(s.slice(8, 10)), 12).getTime();
	const n = Math.round((day(end) - day(today)) / 86_400_000) + 1;
	return Math.max(0, n);
}

/** leftText words the days left of a running challenge ("4 days left", "Last day", "Ended"). */
export function leftText(end: string, today: string): string {
	const n = daysLeft(end, today);
	if (n === 0) return t('challenges.card.ended');
	if (n === 1) return t('challenges.card.lastDay');
	return t('challenges.card.left', { count: n });
}
