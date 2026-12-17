// Leech rescue in a study session (rescue/rescue.ts): when an answer made a card a leech, its line offers the rescue
// sheet. A rest or a fresh start is written through the card browser's bulk command, the session's copy of the card
// follows, and its later showings leave the queue (never the card on screen), and a changed grade does not bring it back. Back on the answer no
// longer undoes the leech then: the rescue was the learner's own choice. Split out of sessionController.svelte.ts.
import { tick } from 'svelte';
import { errorText } from '#lib/api/apiErrors.ts';
import { t } from '#lib/i18n/index.ts';
import { formatDay } from '#lib/i18n/format.ts';
import { addDays } from '#lib/time/studyDay.ts';
import { bulkCards } from '#lib/features/flashcards/commands/bulk.ts';
import { rescuedCard, type RescueChange } from '#lib/features/flashcards/rescue/rescue.ts';
import { dropUpcoming } from './regrade';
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
	if (cardId === null || workspaceId === null || c.rescueBusy) return;
	c.rescueBusy = true;
	c.rescueError = '';
	try {
		await bulkCards(d.session.study, workspaceId, [cardId], change);
		if (c.sessionWorkspaceId !== workspaceId) {
			c.rescueOpen = false;
			return;
		}
		c.cards = c.cards.map((card) => (card.id === cardId ? (rescuedCard(card, change) ?? card) : card));
		c.queue = dropUpcoming(c.queue, c.index + 1, cardId);
		c.steps = c.steps.map((step) => {
			if (step.item.cardId !== cardId || step.leech === undefined) return step;
			const { leech: _kept, ...rest } = step;
			void _kept;
			return rest;
		});
		c.rescued = new Set([...c.rescued, cardId]);
		c.rescueOpen = false;
		c.leechCardId = null;
		c.leechNote = rescueText(change);
		// The sheet and its trigger are gone: focus returns to the card, as after a changed grade.
		await tick();
		c.faceHeading?.focus();
	} catch (err) {
		if (c.sessionWorkspaceId === workspaceId) c.rescueError = errorText(err, t('study.store.updateFailed'));
	} finally {
		c.rescueBusy = false;
	}
}
