import type { AuthOptions } from '#lib/api/account.ts';
import { t } from '#lib/i18n/index.ts';

export interface EmailSection {
	/** Show the email field at all (policy off: hidden, nothing personal is collected). */
	visible: boolean;
	/** The person may remove their address (not under required). */
	canClear: boolean;
	label: string;
	/** Required and missing: show the soft banner in Settings and on Home. */
	banner: boolean;
}

/** The banner asking the person to add an email address. */
export function emailBannerText(): string {
	return t('account.email.bannerText');
}

/**
 * emailSection decides what the profile shows for the instance's email
 * policy and the user's current address. Existing users without an address
 * are never blocked under `required`: they only get the banner.
 */
export function emailSection(policy: AuthOptions['emailPolicy'] | null, email: string | null): EmailSection {
	if (policy === null || policy === 'off') return { visible: false, canClear: false, label: '', banner: false };
	return {
		visible: true,
		canClear: policy === 'optional' && email !== null,
		label: policy === 'required' ? t('account.email.label') : t('account.email.labelOptional'),
		banner: policy === 'required' && !email
	};
}

/** maskEmail: an address as the Account list shows it — two letters of the name (one when it is short), "…", the domain. */
export function maskEmail(address: string): string {
	const parts = address.split('@');
	if (parts.length !== 2) return address === '' ? '' : `${[...address].slice(0, 2).join('')}…`;
	const [name, domain] = parts;
	const chars = [...name];
	return `${chars.slice(0, chars.length > 2 ? 2 : 1).join('')}…@${domain}`;
}
