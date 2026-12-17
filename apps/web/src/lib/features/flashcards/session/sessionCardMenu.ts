// The study session's card menu (#359) and suspend (#302): "Not today" and its Undo, suspend and Back's Unsuspend.
// Split out of sessionController.svelte.ts (#477); the controller keeps the state and calls these with itself.
import { errorText } from '#lib/api/apiErrors.ts';
import { t } from '#lib/i18n/index.ts';
import { formatDay } from '#lib/i18n/format.ts';
import { addDays } from '#lib/time/studyDay.ts';
import { tick } from 'svelte';
import { suspendedNote } from '#lib/features/flashcards/session/suspendNote.ts';
import { pushStep, suspendInQueue, unsuspendInQueue } from '#lib/features/flashcards/session/regrade.ts';
import { buryCards, suspendCards, unsuspendCards } from '#lib/features/flashcards/commands/cards.ts';
import type { StudySessionController } from './sessionController.svelte.ts';
import type { SessionDeps } from './sessionDeps.ts';

/** buryCurrent: "Not today" — the card's row is buried until the next learner day and it leaves the queue. */
export async function buryCurrent(c: StudySessionController, d: SessionDeps): Promise<void> {
	const current = c.resolved;
	const workspaceId = c.sessionWorkspaceId;
	if (!c.canSuspend || current === null || workspaceId === null) return;
	const item = current.item;
	const day = c.studyDay.today();
	c.gradeError = '';
	c.grading = true;
	try {
		const before = await buryCards(d.session.study, workspaceId, [item.cardId], day);
		if (c.sessionWorkspaceId !== workspaceId) return;
		// Nothing written (the card rests through today already, a leech rescue's rest): its bury stays, and there is
		// nothing to undo.
		const wrote = before.length > 0;
		if (wrote) c.cards = c.cards.map((card) => (card.id === item.cardId ? { ...card, buried: { day } } : card));
		if (document.activeElement instanceof HTMLElement) document.activeElement.blur();
		c.buryUndo = wrote ? { item, pos: c.index } : null;
		c.buryNote = '';
		c.leechNote = '';
		c.leechCardId = null;
		c.queue = suspendInQueue(c.queue, c.index);
		const until = c.cards.find((card) => card.id === item.cardId)?.buried?.until;
		c.gradedMessage =
			wrote || until === undefined
				? t('study.menu.buried')
				: t('study.session.leech.rested', { day: formatDay(addDays(until, 1)) });
		c.ensureEntry(c.queue[c.index]);
		await tick();
		c.focusNewCard();
	} catch (err) {
		if (c.sessionWorkspaceId === workspaceId) c.gradeError = errorText(err, t('study.menu.buryFailed'));
	} finally {
		c.grading = false;
	}
}

/** undoBury takes "Not today" back: the card is unburied and comes next in the session. */
export async function undoBury(c: StudySessionController, d: SessionDeps): Promise<void> {
	const undo = c.buryUndo;
	const workspaceId = c.sessionWorkspaceId;
	if (c.rescueBusy) return;
	c.buryUndo = null;
	if (undo === null || workspaceId === null) return;
	try {
		await buryCards(d.session.study, workspaceId, [undo.item.cardId], null);
		if (c.sessionWorkspaceId !== workspaceId) return;
		c.cards = c.cards.map((card) => {
			if (card.id !== undo.item.cardId || card.buried?.until !== undefined) return card;
			const { buried: _gone, ...rest } = card;
			void _gone;
			return rest;
		});
		c.queue = unsuspendInQueue(c.queue, c.index, undo.item);
		c.gradedMessage = t('study.menu.unburied');
		c.ensureEntry(c.queue[c.index]);
	} catch (err) {
		if (c.sessionWorkspaceId === workspaceId) c.gradeError = errorText(err, t('study.menu.buryFailed'));
	}
}

/**
 * suspendCurrent suspends the card on screen (#302, key S): its row gains
 * extra.suspended, it and its pending re-shows leave the queue and the
 * next card shows. Back reaches the step, where Unsuspend undoes it.
 */
export async function suspendCurrent(c: StudySessionController, d: SessionDeps): Promise<void> {
	const current = c.resolved;
	const workspaceId = c.sessionWorkspaceId;
	if (!c.canSuspend || current === null || workspaceId === null) return;
	const item = current.item;
	c.gradeError = '';
	c.grading = true;
	try {
		await suspendCards(d.session.study, workspaceId, [item.cardId]);
		if (c.sessionWorkspaceId !== workspaceId) return;
		c.steps = pushStep(c.steps, {
			pos: c.index,
			item,
			grade: null,
			suspended: true,
			suggested: null,
			finishedAt: c.finishedAt ?? Date.now(),
			review: null,
			tier: current.tier,
			shown: current
		});
		c.cards = c.cards.map((card) =>
			card.id === item.cardId ? { ...card, suspended: { at: new Date().toISOString(), reason: 'manual' } } : card
		);
		if (document.activeElement instanceof HTMLElement) document.activeElement.blur();
		c.buryNote = '';
		c.leechNote = '';
		c.leechCardId = null;
		c.queue = suspendInQueue(c.queue, c.index);
		c.gradedMessage = suspendedNote(d.shortcuts.keysOf('study.back'));
		c.ensureEntry(c.queue[c.index]);
		await tick();
		c.focusNewCard();
	} catch (err) {
		if (c.sessionWorkspaceId === workspaceId) c.gradeError = errorText(err, t('study.session.suspendFailed'));
	} finally {
		c.grading = false;
	}
}

/** unsuspendStep undoes a suspend shown by Back: the card comes again after the current one. */
export async function unsuspendStep(c: StudySessionController, d: SessionDeps): Promise<void> {
	const at = c.backAt;
	const workspaceId = c.sessionWorkspaceId;
	if (at === null || c.grading || c.rescueBusy || workspaceId === null) return;
	const step = c.steps[at];
	if (step === undefined || step.suspended !== true) return;
	c.gradeError = '';
	c.grading = true;
	try {
		await unsuspendCards(d.session.study, workspaceId, [step.item.cardId]);
		if (c.sessionWorkspaceId !== workspaceId) return;
		c.cards = c.cards.map((card) => {
			if (card.id !== step.item.cardId) return card;
			const { suspended: _gone, ...rest } = card;
			void _gone;
			return rest;
		});
		c.queue = unsuspendInQueue(c.queue, c.index, step.item);
		c.steps = c.steps.filter((_, i) => i !== at);
		c.gradedMessage = t('study.session.unsuspendedNote');
		c.backAt = null;
		c.ensureEntry(c.queue[c.index]);
		await tick();
		c.faceHeading?.focus();
	} catch (err) {
		if (c.sessionWorkspaceId === workspaceId) c.gradeError = errorText(err, t('study.session.unsuspendFailed'));
	} finally {
		c.grading = false;
	}
}
