// The add-on's pages (the toolbar panel, the options page, the frame) speak the browser's language (#372): the add-on
// has no web session to read the learner's interface language from. The browser's languages are negotiated to the
// catalogues as the web app negotiates a device's (i18n/negotiate.ts); the page's `lang` follows.

import { getLanguage, loadCatalogue } from '#lib/i18n/index.ts';
import { applyDocumentLanguage } from '#lib/i18n/interfaceLanguage.ts';
import { negotiate, SUPPORTED_LANGUAGES } from '#lib/i18n/negotiate.ts';

/** addonLanguage: the catalogue language for the browser's languages (en when none has one). */
export function addonLanguage(languages: readonly string[]): string {
	return negotiate(languages, SUPPORTED_LANGUAGES);
}

/** useBrowserLanguage installs the catalogue of the browser's language and sets the page's `lang`. */
export async function useBrowserLanguage(win: Window): Promise<void> {
	const nav = win.navigator;
	const languages = nav.languages?.length ? nav.languages : [nav.language];
	await loadCatalogue(addonLanguage(languages), languages);
	applyDocumentLanguage(win.document.documentElement, getLanguage());
}
