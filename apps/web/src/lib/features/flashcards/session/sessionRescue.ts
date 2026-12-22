// Leech rescue in a study session (rescue/rescue.ts): when an answer made a card a leech, its line offers the rescue
// sheet. A rest or a fresh start is written through the card browser's bulk command, the session's copy of the card
// follows, its showings leave the queue (the card on screen too, when an Again showed it again at once), a changed
// grade does not bring it back and the leech rule leaves it alone for the rest of the session. Back on the answer no
// longer undoes the leech then: the rescue was the learner's own choice. Split out of sessionController.svelte.ts.
import { tick } from 'svelte';
import { errorText } from '#lib/api/apiErrors.ts';
import { t } from '#lib/i18n/index.ts';
import { formatDay } from '#lib/i18n/format.ts';
import { addDays } from '#lib/time/studyDay.ts';
import { bulkCards } from '#lib/features/flashcards/commands/bulk.ts';
import { rescuedCard, type RescueChange } from '#lib/features/flashcards/rescue/rescue.ts';
import { dropUpcoming, suspendInQueue } from './regrade';
import type { StudySessionController } from './sessionController.svelte.ts';
import type { SessionDeps } from './sessionDeps.ts';

/** rescueText: the session's line once a rescue was written. */
export function rescueText(change: RescueChange): string {
	return change.type === 'rest'
		? t('study.session.leech.rested', { day: formatDay(addDays(change.until, 1)) })
		: t('study.session.leech.restarted');
}

/** rescueLeech writes `change` to the card the leech line is about and takes it out of the rest of the session. */
export async function rescueLeech(c: StudySessionController, d: SessionDeps, change: RescueChange): Promise<void> {
	const cardId = c.leechCardId;
	const workspaceId = c.sessionWorkspaceId;
	// A grade still being written would put back a queue that holds the card: the rescue waits for it.
	if (cardId === null || workspaceId === null || c.rescueBusy || c.grading) return;
	// A reload (another workspace, "10 more cards") starts a new set: a result for the old session is not applied.
	const session = c.rescued;
	c.rescueBusy = true;
	c.rescueError = '';
	try {
		await bulkCards(d.session.study, workspaceId, [cardId], change);
		if (c.sessionWorkspaceId !== workspaceId || c.rescued !== session) return;
		c.cards = c.cards.map((card) => (card.id === cardId ? (rescuedCard(card, change) ?? card) : card));
		// The card on screen is the rescued one (an Again shows it again at once): it leaves too, and the next card
		// shows, as after "Not today".
		const onScreen = c.queue[c.index]?.cardId === cardId;
		c.queue = onScreen ? suspendInQueue(c.queue, c.index) : dropUpcoming(c.queue, c.index + 1, cardId);
		c.steps = c.steps.map((step) => {
			if (step.item.cardId !== cardId || step.leech === undefined) return step;
			const { leech: _kept, ...rest } = step;
			void _kept;
			return rest;
		});
		c.rescued = new Set([...c.rescued, cardId]);
		// A newer leech line (the sheet was closed and another card failed meanwhile) stays as it is.
		if (c.leechCardId !== cardId) {
			if (onScreen) c.ensureEntry(c.queue[c.index]);
			return;
		}
		c.rescueOpen = false;
		c.leechCardId = null;
		c.leechNote = rescueText(change);
		// The sheet and its trigger are gone: focus returns to the card, as after a changed grade.
		if (onScreen) c.ensureEntry(c.queue[c.index]);
		await tick();
		if (onScreen) c.focusNewCard();
		else c.faceHeading?.focus();
	} catch (err) {
		if (c.sessionWorkspaceId === workspaceId && c.rescued === session && c.leechCardId === cardId)
			c.rescueError = errorText(err, t('study.store.updateFailed'));
	} finally {
		c.rescueBusy = false;
	}
}
