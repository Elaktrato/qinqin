// The words for the legal pages (#339).
import type { LegalKind } from '#lib/api/branding.ts';
import { languageName as formatLanguageName } from '#lib/i18n/format.ts';
import { t } from '#lib/i18n/index.ts';

/** legalLabel: a legal page's name in the interface language. */
export function legalLabel(kind: LegalKind): string {
	switch (kind) {
		case 'terms':
			return t('auth.legal.terms');
		case 'privacy':
			return t('auth.legal.privacy');
		case 'imprint':
			return t('auth.legal.imprint');
	}
}

/** languageName: a page language's name in the interface language (its tag when the browser has no name). */
export function languageName(tag: string): string {
	try {
		return formatLanguageName(tag);
	} catch {
		return tag;
	}
}
