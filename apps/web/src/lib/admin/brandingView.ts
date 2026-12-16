// Settings -> Admin -> Branding (#339, docs/contracts/branding/): the checks the form makes before it saves (the
// server makes them again) and the editable form of a legal page's languages.
import type { LegalPageSet, LegalText } from '#lib/api/branding.ts';
import { t } from '#lib/i18n/index.ts';
import { isLanguageSetting } from '#lib/i18n/negotiate.ts';

/** The limits of docs/contracts/branding/branding.json. */
export const MAX_NAME = 60;
export const MAX_BODY = 50_000;
export const MAX_LANGUAGES = 8;
/** The colour the form shows as an example. */
export const ACCENT_EXAMPLE = '#2b6cb0';

/** Characters as the server counts them (code points). */
export function length(s: string): number {
	return [...s].length;
}

/** isControl: a C0 or C1 control character (the server refuses them in a name). */
function isControl(c: string): boolean {
	const code = c.codePointAt(0) ?? 0;
	return code < 0x20 || (code >= 0x7f && code <= 0x9f);
}

/** nameProblem: why the server name cannot be saved, or ''. */
export function nameProblem(name: string): string {
	if (length(name.trim()) > MAX_NAME) return t('admin.branding.nameTooLong', { max: MAX_NAME });
	if ([...name].some(isControl)) return t('admin.branding.nameControl');
	return '';
}

/** accentProblem: why the accent colour cannot be saved, or ''. */
export function accentProblem(accent: string): string {
	const v = accent.trim();
	return v === '' || /^#[0-9a-fA-F]{6}$/.test(v)
		? ''
		: t('admin.branding.accentInvalid', { example: ACCENT_EXAMPLE });
}

/** A language of a page being edited. */
export interface DraftText {
	lang: string;
	body: string;
}

/** draftOf: a page's stored languages as the form edits them. */
export function draftOf(set: LegalPageSet | undefined): DraftText[] {
	return (set?.translations ?? []).map((x) => ({ lang: x.lang, body: x.body }));
}

/** pageProblem: why a page's languages cannot be saved, or ''. An empty list removes the page. */
export function pageProblem(texts: readonly DraftText[]): string {
	if (texts.length > MAX_LANGUAGES) return t('admin.branding.tooManyLanguages', { max: MAX_LANGUAGES });
	const seen = new Set<string>();
	for (const x of texts) {
		const key = x.lang.trim().toLowerCase();
		const lang = x.lang.trim();
		// The server's own check: a canonical-case tag (en, zh-Hant, pt-BR).
		if (lang === '' || !isLanguageSetting(lang)) return t('admin.branding.languageInvalid');
		if (seen.has(key)) return t('admin.branding.languageTwice', { lang: x.lang });
		seen.add(key);
		const n = length(x.body.trim());
		if (n === 0 || n > MAX_BODY) return t('admin.branding.bodyLength', { lang: x.lang, max: MAX_BODY });
	}
	return '';
}

/** textsOf: what PUT /api/admin/legal/{kind} sends. */
export function textsOf(texts: readonly DraftText[]): LegalText[] {
	return texts.map((x) => ({ lang: x.lang.trim(), body: x.body }));
}

/** changed: the form differs from the stored page. */
export function changed(texts: readonly DraftText[], set: LegalPageSet | undefined): boolean {
	const stored = draftOf(set);
	return JSON.stringify(textsOf(texts)) !== JSON.stringify(textsOf(stored));
}
