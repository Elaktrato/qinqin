// The interface-text runtime (issue #73, docs/contracts/i18n/README.md). `t` is a plain function, not a store:
// changing the interface language reloads the page (spec Ruling), so a module never re-renders for it.
//
// Rules for callers (spec):
// - Keys are literals: `t('settings.account.title')`, or a typed map `Record<Tab, MessageKey>` whose values are
//   literals. Never a template literal (`t(\`x.${y}\`)`): the catalogue test fails on it.
// - Never call `t` at module top level: a non-English catalogue is installed before the app mounts, after
//   modules are evaluated. Call it in a function, a `$derived`, or markup.
// - Numbers and dates in `{name}` arguments are pre-formatted with `#lib/i18n/format.ts` helpers; a plural's `#` is
//   formatted for you.
import type en from './messages/en';
import { formatMessage, formatParts, type Part } from './message';
import { DEFAULT_FORMAT_LOCALE, DEFAULT_LANGUAGE, SUPPORTED_LANGUAGES, formatLocale, negotiate } from './negotiate';

export type MessageKey = keyof typeof en;
export type MessageArgs = Readonly<Record<string, string | number>>;
export type { Part } from './message';

/** Development and tests: missing arguments and unknown keys throw, fallbacks warn. Production: never throws. */
const strict: boolean = import.meta.env.DEV || import.meta.env.MODE === 'test';

type Catalogue = Readonly<Record<string, string>>;

/**
 * The catalogues, one lazily loaded chunk per language (#477, #592): `messages/<lang>/index.ts` merges that language's
 * key-area files. In a build each also says how many English keys it lacks (`missing`, scripts/catalogue.mjs): English
 * is loaded for a language only when it lacks some, as the per-key fallback; a German, Spanish, Croatian, Japanese, Korean, Lithuanian, Malay, French, Italian, Portuguese, Russian or Chinese first load does not
 * download it otherwise.
 */
const loaders = import.meta.glob<{ default: Catalogue; missing?: number }>('./messages/*/index.ts');

/**
 * Outside a production build (the dev server, tests) English is there from the start, so a test may call `t` without
 * loading a catalogue. A build drops this import (`import.meta.env.PROD` is a constant there; the add-on build marks the
 * catalogues free of side effects for it). tests/repo/bundleSize.test.ts checks the web build.
 */
const eagerEnglish = import.meta.glob<Catalogue>('./messages/en/index.ts', { eager: true, import: 'default' });

/** The English catalogue: the per-key fallback, and the catalogue of `en` (empty until it is loaded in a build). */
let english: Catalogue = import.meta.env.PROD ? {} : (Object.values(eagerEnglish)[0] ?? {});

let language = DEFAULT_LANGUAGE;
let messages: Catalogue = english;
let fmtLocale = DEFAULT_FORMAT_LOCALE;
const warned = new Set<string>();

function lookup(key: string): string {
	const own = messages[key];
	if (own !== undefined) return own;
	const fallback = english[key];
	if (fallback === undefined) {
		if (strict) throw new Error(`unknown message key ${key}`);
		return key;
	}
	if (strict && language !== DEFAULT_LANGUAGE && !warned.has(`${language} ${key}`)) {
		warned.add(`${language} ${key}`);
		console.warn(`i18n: ${key} is missing in ${language}, using en`);
	}
	return fallback;
}

/** The message `key` of the active catalogue (en per-key fallback), formatted with `args`. */
export function t(key: MessageKey, args: MessageArgs = {}): string {
	return formatMessage(lookup(key), fmtLocale, args, { missing: strict ? 'throw' : 'keep' });
}

/** The unformatted message of `key` in the active catalogue (the page hands the service worker its push texts as these). */
export function rawMessage(key: MessageKey): string {
	return lookup(key);
}

/**
 * A record of interface labels read lazily: each property is a getter that calls `t` when read, so a module may
 * define the record at top level (`const LABELS = labelRecord({ read: 'settings.tokens.readOnly' })`).
 */
export function labelRecord<K extends string>(keys: Readonly<Record<K, MessageKey>>): Readonly<Record<K, string>> {
	const out = {} as Record<K, string>;
	for (const name of Object.keys(keys) as K[]) {
		Object.defineProperty(out, name, { enumerable: true, get: () => t(keys[name]) });
	}
	return out;
}

/** Rich-text parts of a message (`<Msg>` renders them; tags become snippets). */
export function tParts(key: MessageKey, args: MessageArgs = {}): Part[] {
	return formatParts(lookup(key), fmtLocale, args, { missing: strict ? 'throw' : 'keep' });
}

/** The resolved interface language (`<html lang>`). */
export function getLanguage(): string {
	return language;
}

/** The locale for dates and numbers: the interface language plus the device region (`format.ts` uses it). */
export function getFormatLocale(): string {
	return fmtLocale;
}

function deviceLanguages(): readonly string[] {
	return typeof navigator === 'undefined' ? [] : (navigator.languages ?? [navigator.language]);
}

/** The language whose catalogue `loadCatalogue(lang)` installs: the negotiated one if it has a file, else en. */
export function catalogueLanguage(lang: string): string {
	const resolved = negotiate([lang], SUPPORTED_LANGUAGES);
	return resolved !== DEFAULT_LANGUAGE && loaders[`./messages/${resolved}/index.ts`] !== undefined
		? resolved
		: DEFAULT_LANGUAGE;
}

/**
 * Whether a language's catalogue needs English loaded as its fallback: when it lacks keys (`missing`, written by the
 * build) and English is not loaded yet. `missing` is undefined where no build plugin counted it (the dev server, the
 * tests): then English is loaded to be safe.
 */
export function needsEnglish(missing: number | undefined, englishLoaded: boolean): boolean {
	return missing !== 0 && !englishLoaded;
}

/**
 * Installs the catalogue of a resolved interface language before the app mounts (root `+layout.ts`). A language
 * without a catalogue resolves to en. English comes along only as the fallback of a language that lacks keys.
 */
export async function loadCatalogue(lang: string, device: readonly string[] = deviceLanguages()): Promise<void> {
	const chosen = catalogueLanguage(lang);
	const loaded = await loaders[`./messages/${chosen}/index.ts`]();
	const next = loaded.default;
	if (chosen === DEFAULT_LANGUAGE) english = next;
	else if (needsEnglish(loaded.missing, Object.keys(english).length > 0))
		english = (await loaders[`./messages/${DEFAULT_LANGUAGE}/index.ts`]()).default;
	language = chosen;
	messages = next;
	fmtLocale = formatLocale(chosen, device);
}

/**
 * The languages whose catalogues this page loaded: the active one, and English when it came along as the fallback. The
 * service worker precaches only these (lib/pwa/sw/shellLanguages.ts).
 */
export function loadedCatalogueLanguages(): string[] {
	return language !== DEFAULT_LANGUAGE && Object.keys(english).length > 0 ? [language, DEFAULT_LANGUAGE] : [language];
}

/** Tests and the pseudo-locale harness: installs a catalogue directly. */
export function installCatalogue(
	lang: string,
	catalogue: Readonly<Record<string, string>>,
	locale: string = lang
): void {
	language = lang;
	messages = catalogue;
	fmtLocale = locale;
}

/** Tests: back to the English catalogue and the default (en-GB) format locale. */
export function resetCatalogue(): void {
	installCatalogue(DEFAULT_LANGUAGE, english, DEFAULT_FORMAT_LOCALE);
}
