// Grading in the study session (#101): a card finished, a grade recorded (or a practice answer, #303), Back's
// regrade (#131) and the leech rule at an answer (#66). Split out of sessionController.svelte.ts (#477); the
// controller keeps the state and calls these with itself.
import { t } from '#lib/i18n/index.ts';
import { tick } from 'svelte';
import { buzzOnGrade } from '#lib/native/haptics.ts';
import { buryAfterAnswer, shouldIgnoreGrade, type CardResult } from '#lib/features/flashcards/session/cardFlow.ts';
import {
	dropUpcoming,
	pushStep,
	regradeAction,
	regradeQueue,
	replaceSessionReview
} from '#lib/features/flashcards/session/regrade.ts';
import { gradeItem } from '#lib/features/flashcards/session/grade.ts';
import { applyGrade } from '#lib/features/flashcards/session/requeue.ts';
import { addCard, restoreCards } from '#lib/features/flashcards/commands/cards.ts';
import { markLeeches } from '#lib/features/flashcards/commands/leeches.ts';
import { leechAtAnswer, leechNote as leechNoteText, sessionCopy } from '#lib/features/flashcards/session/leechStep.ts';
import { withStudy } from '#lib/studycore/data.ts';
import type {
	AnswerEvent,
	ReviewEvent,
	ReviewGrade,
	ReviewMeta,
	StudyCard,
	StudyCardKind
} from '#lib/studycore/types.ts';
import { newUlid } from '#lib/events/ulid.ts';
import { applyHints } from '#lib/features/flashcards/face/hints.ts';
import { longInterval } from '#lib/features/flashcards/session/intervalText.ts';
import type { StudySessionController } from './sessionController.svelte.ts';
import type { SessionDeps } from './sessionDeps.ts';

/**
 * sessionReview mirrors the event recordReview builds (with the card's
 * real kind as the mode, and the meta), so the session's XP is computed
 * from the same shape as the stored log, even when the POST is queued
 * for retry.
 */
function sessionReview(
	card: StudyCard,
	grade: ReviewGrade,
	workspaceId: number,
	mode: StudyCardKind,
	meta: ReviewMeta
): ReviewEvent {
	return {
		id: newUlid(),
		workspaceId,
		device: 'web',
		ts: new Date().toISOString(),
		type: 'review',
		payload: { cardId: card.id, mode, grade, meta }
	};
}

/**
 * submitGrade runs the extracted grade transaction with the card's
 * real kind as the mode. A virtual item creates its card first inside
 * gradeItem (only now: abandoning a session creates nothing), so the
 * review always names a real id; a failure leaves the queue untouched
 * and surfaces inline. recordReview keeps a failed POST in the outbox.
 */
export async function submitGrade(
	c: StudySessionController,
	d: SessionDeps,
	value: ReviewGrade,
	source: 'key-digit' | 'click' | 'activation'
): Promise<void> {
	const session = d.session;
	const current = c.resolved;
	const workspaceId = c.sessionWorkspaceId;
	if (!c.done || current === null || workspaceId === null || c.grading || c.rescueBusy) return;
	if (
		shouldIgnoreGrade({
			now: Date.now(),
			focusedAt: d.book.suggestionFocusedAt,
			source,
			hadSuggestion: c.suggested !== null
		})
	) {
		return;
	}

	const item = current.item;
	const meta: ReviewMeta = { ...c.doneMeta };
	const shownIntervals = c.intervals;
	const practiceMode = c.practiceMode;
	const recordsAsPractice = c.recordsAsPractice;

	c.gradeError = '';
	c.grading = true;
	let moved = false;
	try {
		const step = await applyGrade({
			queue: c.queue,
			index: c.index,
			grade: value,
			tier: current.tier,
			cloze:
				item.kind === 'cloze' && item.clozeSentenceId !== undefined && item.clozeMode !== undefined
					? { sentenceId: item.clozeSentenceId, mode: item.clozeMode }
					: undefined,
			saladSentenceId: item.kind === 'sentence' ? item.saladSentenceId : undefined,
			record: () =>
				gradeItem({
					item,
					grade: value,
					workspaceId,
					mode: item.kind,
					meta,
					currentWorkspaceId: session.workspaces.current?.id ?? null,
					entry: current.entry,
					addCard: withStudy(session.study, addCard),
					recordReview:
						practiceMode !== null && practiceMode.type !== 'focus' && recordsAsPractice
							? (ws, cardId, grade, mode, meta) =>
									session.outbox.recordPractice(
										ws,
										cardId,
										grade,
										mode ?? item.kind,
										practiceMode.type,
										meta
									)
							: (...args) => session.outbox.recordReview(...args)
				})
		});
		if (!step.ok) {
			if (c.sessionWorkspaceId === workspaceId) c.gradeError = step.error;
			return;
		}
		if (c.sessionWorkspaceId !== workspaceId) return;
		buzzOnGrade(session.workspaces.current?.settings, value);
		c.keepSpokenTake(item, workspaceId);

		const result = step.recorded;
		let recorded: AnswerEvent | null = null;
		if (result === null) {
			// A re-show is practice: no review event, so FSRS, XP, streak and
			// the log count the card once.
			c.reshown += 1;
		} else {
			// addCard may hand back a card this page already holds.
			if (result.created && !c.cards.some((card) => card.id === result.card.id)) {
				c.cards = [...c.cards, result.card];
			}
			// The recorded event itself, so Back can name it (#131). A review
			// that was not kept (its workspace is gone) has no id to name: its
			// step changes the session only, like practice.
			recorded = result.review ?? null;
			if (recordsAsPractice) {
				// A practice answer (#303): EXP and the streak only; a lost one (its workspace is gone) counts nowhere.
				if (recorded?.type === 'practice') c.sessionPractice = [...c.sessionPractice, recorded];
			} else {
				c.sessionReviews = [
					...c.sessionReviews,
					recorded?.type === 'review'
						? recorded
						: sessionReview(result.card, value, workspaceId, item.kind, meta)
				];
			}
		}
		const gradedItem =
			result === null ? item : { ...item, cardId: result.card.id, virtual: false, card: result.card };
		c.steps = pushStep(c.steps, {
			pos: c.index,
			item: gradedItem,
			grade: value,
			suggested: c.suggested,
			finishedAt: c.finishedAt ?? Date.now(),
			review: recorded,
			tier: current.tier,
			shown: { ...current, item: gradedItem }
		});
		const names = c.gradeNames;
		c.gradedMessage = recordsAsPractice
			? t('study.session.practiceGraded', { grade: names[value] })
			: shownIntervals === null
				? t('study.session.gradedPractice', { grade: names[value] })
				: t('study.session.graded', { grade: names[value], when: longInterval(shownIntervals[value]) });
		// The grade bar goes with the card; the next card's heading takes the
		// focus (below), so Space/Enter keep reaching the window.
		if (document.activeElement instanceof HTMLElement) document.activeElement.blur();
		c.buryNote = '';
		c.leechNote = '';
		c.leechCardId = null;
		if (result !== null && !recordsAsPractice) {
			// The answer may bury the word's other cards until tomorrow (a practice answer buries nothing, #303).
			const next = buryAfterAnswer(
				{ queue: step.queue, reserve: c.reserve, backfillLeft: d.book.backfillLeft },
				c.index,
				{
					kind: item.kind,
					entryId: item.entryId,
					cardId: item.cardId
				}
			);
			if (next.buried > 0) {
				c.buryNote = t('study.session.buried', { count: next.buried });
			}
			c.queue = next.plan.queue;
			c.reserve = next.plan.reserve;
			d.book.backfillLeft = next.plan.backfillLeft;
		} else {
			c.queue = step.queue;
		}
		c.index = step.index;
		// Leeches (#66): an Again recorded as a review may make the card a leech now.
		if (value === 1 && recorded?.type === 'review') {
			await c.leechAfterAnswer(c.steps.length - 1, workspaceId, c.index);
			if (c.sessionWorkspaceId !== workspaceId) return;
		}
		c.ensureEntry(c.queue[c.index]);
		// Screen readers hear the new card; keyboard users keep Space/Enter.
		await tick();
		c.focusNewCard();
		moved = true;
	} finally {
		c.grading = false;
		// The keys pressed while this grade saved go to the next card (the controller replays them once it shows);
		// after a grade that did not save they are not meant for the cards after it.
		if (!moved) c.heldKeys = [];
	}
}

/**
 * regrade changes the grade of the step shown by Back: the same grade
 * changes nothing; a recorded step gets a replacing review (the outbox
 * keeps it on failure), a practice step only its queue effect; both
 * undo the old grade's re-show and apply the new one (regradeQueue).
 * Then the current card is shown again.
 */
export async function regrade(c: StudySessionController, d: SessionDeps, value: ReviewGrade): Promise<void> {
	const at = c.backAt;
	const workspaceId = c.sessionWorkspaceId;
	if (at === null || c.grading || c.rescueBusy || workspaceId === null) return;
	const step = c.steps[at];
	if (step === undefined || step.suspended === true) return;
	const action = regradeAction(step, value);
	if (action === 'none') {
		await c.leaveBack();
		return;
	}
	const shownIntervals = c.backIntervals;
	c.grading = true;
	try {
		let review = step.review;
		if (action === 'replace' && review !== null) {
			const next = await d.session.outbox.recordReplacement(review, value);
			if (c.sessionWorkspaceId !== workspaceId) return;
			// Not kept (its workspace was deleted): the notice said so.
			if (next === null) return;
			// A practice answer is replaced by a practice answer (#303).
			if (next.type === 'practice') c.sessionPractice = replaceSessionReview(c.sessionPractice, review.id, next);
			else c.sessionReviews = replaceSessionReview(c.sessionReviews, review.id, next);
			review = next;
		}
		c.queue = regradeQueue(c.queue, c.index, step, value);
		// A card rescued in this session (a rest, a fresh start) stays out of it (sessionRescue.ts).
		if (c.rescued.has(step.item.cardId)) c.queue = dropUpcoming(c.queue, c.index, step.item.cardId);
		c.steps = c.steps.map((other, i) => (i === at ? { ...other, grade: value, review } : other));
		// A changed grade undoes the leech this answer made, or (now Again) asks the rule (#66).
		if (step.leech !== undefined && value !== 1) await c.undoLeech(at, workspaceId);
		else if (step.leech === undefined && value === 1 && review?.type === 'review')
			await c.leechAfterAnswer(at, workspaceId, c.index + 1);
		if (c.sessionWorkspaceId !== workspaceId) return;
		const names = c.gradeNames;
		c.gradedMessage = c.recordsAsPractice
			? t('study.session.practiceRegraded', { grade: names[value] })
			: shownIntervals === null
				? t('study.session.regrade.changedPractice', { grade: names[value] })
				: t('study.session.regrade.changed', {
						grade: names[value],
						when: longInterval(shownIntervals[value])
					});
		c.backAt = null;
		c.ensureEntry(c.queue[c.index]);
		await tick();
		c.faceHeading?.focus();
	} finally {
		c.grading = false;
	}
}

/**
 * leechAfterAnswer asks the leech rule about the card of step `at`, whose
 * Again was just recorded (#66, docs/contracts/study/leeches.json). Due and
 * online, the card's rows are written (tag, mark, with suspend a leech
 * suspension; its showings from `frontier` on leave the queue) and the step keeps the
 * rows as they were for Back. Offline only the line is said: the next online
 * start writes it. A failed write is silent: the next start retries.
 */
export async function leechAfterAnswer(
	c: StudySessionController,
	d: SessionDeps,
	at: number,
	workspaceId: number,
	frontier: number
): Promise<void> {
	const step = c.steps[at];
	if (step === undefined) return;
	const cardId = step.item.cardId;
	// A card rescued in this session (sessionRescue.ts) is not made a leech again by it: a fresh start counts anew.
	if (c.rescued.has(cardId)) return;
	const card = c.cards.find((c) => c.id === cardId);
	const verdict = leechAtAnswer(c.leechPolicy, card, [...c.reviews, ...c.sessionReviews]);
	if (!verdict.due || card === undefined) return;
	const policy = c.leechPolicy;
	const when = new Date().toISOString();
	if (c.offlineSession) {
		c.cards = c.cards.map((c) => (c.id === cardId ? sessionCopy(policy, c, verdict.lapses, when, true) : c));
		c.leechNote = leechNoteText(verdict.lapses, 'offline');
		return;
	}
	try {
		const before = await markLeeches(d.session.study, workspaceId, [{ cardId, lapses: verdict.lapses }], policy, {
			at: when
		});
		if (c.sessionWorkspaceId !== workspaceId) return;
		const suspends = policy.action === 'suspend' && card.suspended === undefined;
		c.cards = c.cards.map((c) => (c.id === cardId ? sessionCopy(policy, c, verdict.lapses, when, false) : c));
		if (suspends) c.queue = dropUpcoming(c.queue, frontier, cardId);
		c.steps = c.steps.map((other, i) => (i === at ? { ...other, leech: { before, card } } : other));
		c.newLeeches += 1;
		c.leechNote = leechNoteText(verdict.lapses, suspends ? 'suspended' : 'tagged');
		c.leechCardId = cardId;
	} catch {
		// The next session start (or the card browser) writes it.
	}
}

/** undoLeech writes the rows of step `at` back as they were before its answer made the card a leech. */
export async function undoLeech(
	c: StudySessionController,
	d: SessionDeps,
	at: number,
	workspaceId: number
): Promise<void> {
	const step = c.steps[at];
	const made = step?.leech;
	if (step === undefined || made === undefined) return;
	try {
		await restoreCards(d.session.study, workspaceId, made.before, { onlyLive: true });
		if (c.sessionWorkspaceId !== workspaceId) return;
		c.cards = c.cards.map((c) => (c.id === made.card.id ? made.card : c));
		c.steps = c.steps.map((other, i) => {
			if (i !== at) return other;
			const { leech: _gone, ...rest } = other;
			void _gone;
			return rest;
		});
		c.newLeeches = Math.max(0, c.newLeeches - 1);
		c.leechNote = '';
		c.leechCardId = null;
	} catch {
		// The card stays a leech; the learner can untag it in the card browser.
	}
}

/** onCardDone unlocks grading and preselects the card's suggestion. */
export async function onCardDone(c: StudySessionController, d: SessionDeps, result: CardResult): Promise<void> {
	if (c.resolved === null || c.done) return;
	c.finishedAt = Date.now();
	c.done = true;
	d.book.suggestionFocusedAt = null;
	// Easy is never suggested automatically.
	const card = { suggested: result.suggested === 4 ? 3 : result.suggested, meta: result.meta };
	// A hint asked for with the Hint control lowers the suggestion and counts in meta.hints (hints.ts).
	const hinted = applyHints(card, d.hints.cardHints?.used ?? 0);
	c.suggested = hinted.suggested;
	c.doneMeta = { ...hinted.meta, durationMs: Math.max(0, Date.now() - d.book.shownAt) };
	if (c.suggested !== null) {
		// Focus the suggestion so Enter/Space (or 1–4) confirms it and a
		// tile or pad no longer holds focus.
		await tick();
		const button = c.gradeButtons[c.suggested - 1];
		if (button) {
			button.focus();
			d.book.suggestionFocusedAt = Date.now();
		}
	}
}
