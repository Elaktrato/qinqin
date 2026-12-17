// The study session's done board (#359): what this session earned (XP, level, the daily bonus, the streak), its
// grade split, the cards that gave trouble and what comes due next. Derived from the session controller only; it
// creates no effect, so where it is built does not change when anything runs.
import { t } from '#lib/i18n/index.ts';
import { formatNumber } from '#lib/i18n/format.ts';
import { LESSON_RUN_XP, dailyStreak, levelProgress, xpByKind, xpFromReviews } from '#lib/studycore/exp.ts';
import { scheduleIndex } from '#lib/features/flashcards/decks/deckStats.ts';
import { shortGloss } from '#lib/features/courses/flow.ts';
import { gradeSplit, minutesOf, nextDue, troubleCards, type TroubleRow } from './doneSummary';
import { longInterval } from './intervalText';
import type { StudySessionController } from './sessionController.svelte';

/** The study session's done board (#359), derived from the controller only. */
export class SessionSummary {
	readonly #s: StudySessionController;

	readonly allGrammarRuns = $derived.by(() => [...this.#s.grammarRuns, ...this.#s.sessionGrammarRuns]);
	readonly historyXp = $derived.by(() =>
		xpFromReviews(
			this.#s.reviews,
			this.#s.studyDay.dayOf,
			this.#s.grammarRuns,
			this.#s.drillAnswers,
			this.#s.courseSteps,
			this.#s.practiceAnswers
		)
	);
	readonly allPractice = $derived.by(() => [...this.#s.practiceAnswers, ...this.#s.sessionPractice]);
	readonly totalXp = $derived.by(() =>
		xpFromReviews(
			[...this.#s.reviews, ...this.#s.sessionReviews],
			this.#s.studyDay.dayOf,
			this.allGrammarRuns,
			this.#s.drillAnswers,
			this.#s.courseSteps,
			this.allPractice
		)
	);
	readonly sessionXp = $derived.by(() => this.totalXp - this.historyXp);
	readonly progress = $derived.by(() => levelProgress(this.totalXp));
	readonly streak = $derived.by(() =>
		dailyStreak(
			[...this.#s.reviews, ...this.#s.sessionReviews],
			Date.now(),
			this.#s.studyDay,
			this.#s.sessionVacation,
			this.allGrammarRuns,
			this.#s.drillAnswers,
			this.#s.courseSteps,
			this.allPractice
		)
	);
	// Per-kind XP of this session and the grammar runs' EXP; whatever they do not explain is the daily bonus.
	readonly kindXp = $derived.by(() => xpByKind(this.#s.sessionReviews));
	readonly grammarXp = $derived.by(() => this.#s.sessionGrammarRuns.length * LESSON_RUN_XP);
	// A practice answer's EXP (#303) has no daily bonus, so this is all of it.
	readonly practiceXp = $derived.by(() =>
		xpFromReviews([], this.#s.studyDay.dayOf, [], [], [], this.#s.sessionPractice)
	);
	readonly dailyBonusXp = $derived.by(
		() =>
			this.sessionXp -
			this.grammarXp -
			this.practiceXp -
			Object.values(this.kindXp).reduce((sum, value) => sum + value, 0)
	);

	/** The answers this session recorded (practice answers in a practice session), regrades applied. */
	readonly doneEvents = $derived.by(() =>
		this.#s.recordsAsPractice ? this.#s.sessionPractice : this.#s.sessionReviews
	);
	readonly doneSplit = $derived.by(() => (this.doneEvents.length === 0 ? null : gradeSplit(this.doneEvents)));
	readonly doneTrouble = $derived.by(() => troubleCards(this.doneEvents));
	readonly troubleRows = $derived.by(() =>
		this.doneTrouble.flatMap((row): TroubleRow[] => {
			const card = this.#s.cards.find((c) => c.id === row.cardId);
			const entry = card === undefined ? undefined : this.#s.entries[card.entryId];
			if (card === undefined || entry === undefined) return [];
			const grades = [
				row.again > 0 ? t('study.done.gradeAgain', { count: row.again }) : '',
				row.hard > 0 ? t('study.done.gradeHard', { count: row.hard }) : ''
			].filter((part) => part !== '');
			return [
				{
					cardId: row.cardId,
					word: entry.written,
					lang: entry.language,
					gloss: shortGloss(entry.senses, this.#s.dictionaryOrder) ?? '',
					grade: grades.join(', '),
					href: `/entry/${entry.id}`
				}
			];
		})
	);
	readonly doneLine = $derived.by(() =>
		[
			t('study.done.cards', {
				count: this.doneEvents.length,
				time: t('study.done.minutes', { count: minutesOf(this.#s.startedAt, this.#s.endedAt ?? Date.now()) })
			}),
			this.streak.current > 0 ? t('study.done.streak', { count: this.streak.current }) : ''
		]
			.filter((part) => part !== '')
			.join(' · ')
	);
	readonly doneXpLine = $derived.by(() =>
		[
			t('study.done.xp', { xp: formatNumber(this.sessionXp) }),
			t('study.done.level', {
				level: formatNumber(this.progress.level),
				percent: formatNumber(Math.floor((this.progress.xpInto / this.progress.xpForNext) * 100)),
				next: formatNumber(this.progress.level + 1)
			}),
			this.dailyBonusXp > 0 ? t('study.done.bonus', { xp: formatNumber(this.dailyBonusXp) }) : ''
		]
			.filter((part) => part !== '')
			.join(' · ')
	);
	readonly doneNext = $derived.by(() => {
		const s = this.#s;
		const endedAt = s.endedAt;
		if (endedAt === null || s.recordsAsPractice) return '';
		const schedules = scheduleIndex(s.cards, [...s.reviews, ...s.sessionReviews], s.weights, s.sessionClock);
		const next = nextDue({
			cards: s.cards,
			dueOf: (cardId) => schedules.get(cardId)?.due ?? null,
			now: new Date(endedAt),
			studyDay: s.studyDay
		});
		return [
			next.now > 0 ? t('study.done.nextNow', { count: next.now }) : '',
			next.later > 0 && next.laterIn !== null
				? t('study.done.nextLater', { count: next.later, when: longInterval(next.laterIn) })
				: '',
			next.tomorrow > 0 ? t('study.done.nextTomorrow', { count: formatNumber(next.tomorrow) }) : ''
		]
			.filter((part) => part !== '')
			.join(' · ');
	});

	constructor(session: StudySessionController) {
		this.#s = session;
	}
}
