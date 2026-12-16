// The pending change of a confirmed address (#378, docs/contracts/auth/email-change.json): what the account screen
// says while it waits, and what the old address's link page says afterwards.
import { t } from '#lib/i18n/index.ts';
import type { EmailChange, EmailChangeLinkResult } from '#lib/api/account.ts';

export interface EmailChangeSteps {
	title: string;
	/** The old address's consent: done, or where the link went. */
	old: { done: boolean; text: string };
	/** The new address still waits for its code. */
	needsCode: boolean;
}

/** What the account screen says while an address change waits: its title and the steps done. */
export function emailChangeSteps(change: EmailChange, current: string): EmailChangeSteps {
	return {
		title:
			change.newEmail === null
				? t('account.emailChange.removeTitle')
				: t('account.emailChange.changeTitle', { address: change.newEmail }),
		old: {
			done: change.oldConfirmed,
			text: t(change.oldConfirmed ? 'account.emailChange.oldDone' : 'account.emailChange.oldWaiting', {
				address: current
			})
		},
		needsCode: change.newEmail !== null && !change.newConfirmed
	};
}

/** What the old address's link page says after the link was used. */
export function linkOutcomeText(status: EmailChangeLinkResult['status']): string {
	switch (status) {
		case 'confirmed':
			return t('account.emailChange.confirmed');
		case 'changed':
			return t('account.emailChange.done');
		case 'cancelled':
			return t('account.emailChange.cancelledByLink');
	}
}
