// The server's own look and its legal pages (#339, docs/contracts/branding/; server:
// internal/api/handlers_branding.go): what everyone reads before signing in, the administrator's settings, and the
// acceptance of the terms of use.
import { api, apiBlob } from './client';

/** The legal pages, in the order they are listed. */
export const LEGAL_KINDS = ['terms', 'privacy', 'imprint'] as const;
export type LegalKind = (typeof LEGAL_KINDS)[number];

/** isLegalKind: a path segment that names a legal page. */
export function isLegalKind(v: string): v is LegalKind {
	return (LEGAL_KINDS as readonly string[]).includes(v);
}

/** GET /api/branding: public, never cached. */
export interface Branding {
	/** The server's own name; '' for none (qinqin is shown). */
	name: string;
	/** '#rrggbb' or ''. */
	accentColor: string;
	/** The logo's path (it changes with the logo), or null. */
	logoUrl: string | null;
	/** The legal pages that have a text. */
	pages: string[];
	/** Every account must accept the current terms to use the server. */
	termsRequired: boolean;
	/** The published version of the terms; 0 when never published. */
	termsVersion: number;
}

/** One legal page in one language (GET /api/legal/{kind}). */
export interface LegalPage {
	kind: string;
	/** The language of `body`: the one asked for, else its base language, else English, else the first. */
	lang: string;
	/** Markdown as the administrator wrote it; rendered without HTML (lib/branding/markdown.ts). */
	body: string;
	updatedAt: string;
	langs: string[];
	/** The terms' version (terms only; 0 otherwise). */
	version: number;
}

export interface LegalText {
	lang: string;
	body: string;
}

/** A legal page with all its languages, as the administrator edits it. */
export interface LegalPageSet {
	kind: string;
	translations: LegalText[];
	updatedAt: string | null;
	version: number;
}

/** GET /api/admin/branding: the branding and every legal page. */
export interface AdminBranding extends Branding {
	legalPages: LegalPageSet[];
}

export interface BrandingPatch {
	name?: string;
	accentColor?: string;
	termsRequired?: boolean;
}

/** GET /api/branding: the server's name, logo and legal pages for everyone. */
export function getBranding(): Promise<Branding> {
	return api<Branding, 'GET /api/branding'>('/api/branding');
}

/** GET /api/legal/{kind}: a legal page in the given language. */
export function getLegalPage(kind: LegalKind, lang: string): Promise<LegalPage> {
	return api<LegalPage, 'GET /api/legal/{kind}'>(`/api/legal/${kind}?lang=${encodeURIComponent(lang)}`);
}

/** The logo's picture; the caller makes the object URL. */
export function getLogo(path: string): Promise<Blob> {
	return apiBlob(path);
}

/** POST /api/account/terms: records that the person accepted this version of the terms. */
export function acceptTerms(version: number): Promise<void> {
	return api<void, 'POST /api/account/terms'>('/api/account/terms', { method: 'POST', body: { version } });
}

/** GET /api/admin/branding: the branding settings for the administrator. */
export function getAdminBranding(): Promise<AdminBranding> {
	return api<AdminBranding, 'GET /api/admin/branding'>('/api/admin/branding');
}

/** PATCH /api/admin/branding: changes the given branding settings. */
export function patchAdminBranding(patch: BrandingPatch): Promise<AdminBranding> {
	return api<AdminBranding, 'PATCH /api/admin/branding'>('/api/admin/branding', { method: 'PATCH', body: patch });
}

/** POST /api/admin/branding/logo: uploads a new logo picture. */
export function uploadLogo(picture: Blob): Promise<AdminBranding> {
	const form = new FormData();
	form.set('file', picture, 'logo');
	return api<AdminBranding, 'POST /api/admin/branding/logo'>('/api/admin/branding/logo', {
		method: 'POST',
		body: form
	});
}

/** DELETE /api/admin/branding/logo: goes back to the default logo. */
export function removeLogo(): Promise<AdminBranding> {
	return api<AdminBranding, 'DELETE /api/admin/branding/logo'>('/api/admin/branding/logo', { method: 'DELETE' });
}

/**
 * PUT /api/admin/legal/{kind}: saves a legal page's translations; `newVersion` (terms only) publishes it as a new
 * version to accept.
 */
export function putLegalPage(kind: LegalKind, translations: LegalText[], newVersion = false): Promise<AdminBranding> {
	return api<AdminBranding, 'PUT /api/admin/legal/{kind}'>(`/api/admin/legal/${kind}`, {
		method: 'PUT',
		body: { translations, ...(newVersion ? { newVersion: true } : {}) }
	});
}
