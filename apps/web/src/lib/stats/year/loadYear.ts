// The one read of Progress → Your year: the workspace's study history (shared cache), its event log (the reader's
// `read` events), one activity window of the year (Jan 1 to the last counted date, at most 366 days), one of the 366
// days before it (whether there was earlier work) and the library's book titles. The activity and the titles are extras: offline the year shows without points or book names. The rules
// are yearReview.ts and knownInYear.ts; this module only gathers their input.

import type { Session } from '#lib/context/session.svelte.ts';
import { listAllBooks } from '#lib/api/library.ts';
import { fetchActivity, type ActivityCell } from '#lib/api/stats.ts';
import { contextForData } from '#lib/studycore/currentContext.ts';
import { loadStudyHistory } from '#lib/studycore/data.ts';
import { activeWeights } from '#lib/studycore/readModel.ts';
import { isValidReview } from '#lib/studycore/scheduler.ts';
import { readSeconds } from '#lib/stats/readingTime.ts';
import { timelinesFor } from '#lib/weekly/replay.ts';
import { addDays } from '#lib/time/studyDay.ts';
import { knownInYear, type KnownInYear } from './knownInYear';
import { yearReview, type YearReview } from './yearReview';

export interface YearView {
	workspaceId: number;
	today: string;
	review: YearReview;
	known: KnownInYear;
	/** The first year with a study item or reading in the workspace (the oldest year offered). */
	firstYear: number;
	/** Book titles by id; null when the library could not be read (books are numbered then). */
	titles: Map<number, string> | null;
}

/** yearParam: the year a `?year=` value names, else the current year; never before 2000 or after this year. */
export function yearParam(param: string | null, today: string): number {
	const current = Number(today.slice(0, 4));
	if (param === null || !/^\d{4}$/.test(param)) return current;
	const year = Number(param);
	return year < 2000 || year > current ? current : year;
}

/** yearHref: the URL of a year's review; the current year has no parameter. */
export function yearHref(year: number, today: string): string {
	return year === Number(today.slice(0, 4)) ? '/stats/year' : `/stats/year?year=${year}`;
}

async function titlesOf(): Promise<Map<number, string> | null> {
	try {
		const books = await listAllBooks();
		return new Map((Array.isArray(books) ? books : []).map((book) => [book.id, book.title]));
	} catch {
		return null;
	}
}

/** loadYear: everything Your year shows for one year of a workspace; `force` reads fresh. */
export async function loadYear(
	session: Session,
	workspaceId: number,
	year: number,
	opts: { force?: boolean; now?: number } = {}
): Promise<YearView> {
	const now = opts.now ?? Date.now();
	const data = await loadStudyHistory(session.study, workspaceId, { force: opts.force });
	const ctx = contextForData(session.zone, data, workspaceId, now);
	const day = ctx.day;
	const today = day.today(now);
	const from = `${year}-01-01`;
	const end = `${year}-12-31`;
	const last = end < today ? end : today;

	// The 366 days before Jan 1 (the longest window the route serves): only whether points exist there matters, for
	// work that is in the activity cells alone (a journal entry, script practice, an exam). null when unreadable.
	const before = fetchActivity(addDays(from, -366), addDays(from, -1), workspaceId).then(
		(response) =>
			(response.cells ?? []).filter((c) => c.workspace === workspaceId && c.points > 0).map((c) => c.day),
		() => null
	);
	const [events, activity, titles, earlierDays] = await Promise.all([
		session.events.load(workspaceId, { force: opts.force }).catch(() => []),
		fetchActivity(from, last, workspaceId).then(
			(response): { cells: ActivityCell[] } => ({ cells: response.cells ?? [] }),
			() => null
		),
		titlesOf(),
		before
	]);

	const counted = yearReview({
		year,
		now,
		day,
		workspaceId,
		reviews: data.reviews,
		practice: data.practice,
		grammarRuns: data.grammarRuns,
		drillAnswers: data.drillAnswers,
		courseSteps: data.courseSteps,
		courseEvents: data.courseEvents,
		events,
		cards: data.cards,
		vacation: ctx.vacation,
		activity
	});
	// Points before the year (or none known, offline) mean the learner may not have begun in it.
	const review =
		counted.beganThisYear && (earlierDays === null || earlierDays.length > 0)
			? { ...counted, beganThisYear: false }
			: counted;

	const own = data.reviews.filter((r) => r.workspaceId === workspaceId);
	const known = knownInYear({
		cards: data.cards,
		timelines: timelinesFor(session.caches.timelines, own, activeWeights(data), ctx.clock),
		marks: data.known ?? [],
		since: data.knownSince ?? [],
		day,
		from: review.from,
		first: review.first,
		last: review.last,
		inProgress: review.inProgress
	});

	// The same study items and reading yearReview counts, so an offered year never opens empty for want of them.
	const mine = <T extends { workspaceId?: number }>(items: readonly T[] | undefined): T[] =>
		(items ?? []).filter((item) => item.workspaceId === workspaceId);
	const stamps = [
		...mine(data.reviews)
			.filter(isValidReview)
			.map((r) => Date.parse(r.ts)),
		...mine(data.practice)
			.filter(isValidReview)
			.map((p) => Date.parse(p.ts)),
		...mine(data.grammarRuns).map((r) => r.at),
		...mine(data.drillAnswers).map((a) => a.at),
		...mine(data.courseSteps).map((s) => s.at),
		...events.filter((e) => e.type === 'read' && readSeconds(e.payload) > 0).map((e) => Date.parse(e.ts))
	].filter((ms) => Number.isFinite(ms) && ms <= now);
	const oldest = stamps.reduce<number | null>((min, ms) => (min === null || ms < min ? ms : min), null);
	const oldestPoints = (earlierDays ?? []).reduce<string | null>(
		(min, d) => (min === null || d < min ? d : min),
		null
	);
	const firstYear = Math.min(
		year,
		oldest === null ? year : Number(day.dayOf(oldest).slice(0, 4)),
		oldestPoints === null ? year : Number(oldestPoints.slice(0, 4))
	);

	return { workspaceId, today, review, known, firstYear, titles };
}
