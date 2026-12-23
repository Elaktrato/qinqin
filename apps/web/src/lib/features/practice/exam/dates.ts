// How the practice exams write dates and times: a report's day in the interface's format, and minutes taken.

import { formatDate } from '#lib/i18n/format.ts';

/** The day of an event time, "23 Dec 2026" in the interface's format; the text itself when unreadable. */
export function reportDate(ts: string): string {
	return formatDate(ts) || ts;
}

/** Whole minutes of a number of seconds, at least 1 for any time at all. */
export function minutesOf(seconds: number): number {
	return seconds <= 0 ? 0 : Math.max(1, Math.round(seconds / 60));
}
