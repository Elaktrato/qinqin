import { afterEach, describe, expect, it, vi } from 'vitest';
import {
	MIRROR_KEY,
	applyDocumentLanguage,
	browserLanguages,
	followInterfaceLanguage,
	forgetBrowserLanguages,
	readMirror,
	resolveInterfaceLanguage,
	startupLanguage,
	writeMirror
} from './interfaceLanguage';

// The interface language on the web (spec "Interface language setting", web flow): signed out the browser's
// languages decide; signed in the stored setting ('' = the browser's); the last resolved language is mirrored in
// localStorage for the first paint and an offline start; when `me` brings a different one, the page reloads once.

function memoryStorage(initial: Record<string, string> = {}): Storage {
	const data = new Map(Object.entries(initial));
	return {
		get length() {
			return data.size;
		},
		clear: () => data.clear(),
		getItem: (k: string) => data.get(k) ?? null,
		key: (i: number) => [...data.keys()][i] ?? null,
		removeItem: (k: string) => void data.delete(k),
		setItem: (k: string, v: string) => void data.set(k, v)
	};
}

const throwing = {
	getItem() {
		throw new Error('denied');
	},
	setItem() {
		throw new Error('denied');
	}
} as unknown as Storage;

afterEach(() => vi.restoreAllMocks());

describe('resolveInterfaceLanguage', () => {
	it('signed out: the browser languages', () => {
		expect(resolveInterfaceLanguage(undefined, ['de-DE', 'en-GB'])).toBe('de');
		expect(resolveInterfaceLanguage(undefined, ['nl-NL', 'en-GB'])).toBe('en');
		expect(resolveInterfaceLanguage(undefined, [])).toBe('en');
	});
	it('signed in: the stored setting; an empty setting follows the browser', () => {
		expect(resolveInterfaceLanguage('en', ['fr'])).toBe('en');
		expect(resolveInterfaceLanguage('', ['en-US'])).toBe('en');
		// A tag no catalogue supports negotiates like any candidate (today: en).
		expect(resolveInterfaceLanguage('eo', [])).toBe('en');
		expect(resolveInterfaceLanguage('zh-Hant', [])).toBe('zh-Hant');
	});
});

// #549: Chromium reports the browser's own languages to a page that is being left, not the ones an emulated locale
// gives it; a late follow there mirrored English for a Japanese browser. The start's languages hold for the page load.
describe("browserLanguages: the browser's languages as the start read them", () => {
	afterEach(() => forgetBrowserLanguages());

	it('later reads give the languages of the first, whatever the browser reports since', () => {
		const nav = { languages: ['ja-JP'] as readonly string[], language: 'ja-JP' };
		expect(browserLanguages(nav)).toEqual(['ja-JP']);
		nav.languages = ['en-US'];
		nav.language = 'en-US';
		expect(browserLanguages(nav)).toEqual(['ja-JP']);
	});

	it('navigator.language when the browser has no list', () => {
		expect(browserLanguages({ language: 'de-DE' } as Navigator)).toEqual(['de-DE']);
	});
});

describe('the localStorage mirror', () => {
	it('is read and written in try/catch: blocked storage reads as nothing', () => {
		const s = memoryStorage();
		expect(readMirror(s)).toBeNull();
		writeMirror(s, 'en');
		expect(s.getItem(MIRROR_KEY)).toBe('en');
		expect(readMirror(s)).toBe('en');
		expect(readMirror(throwing)).toBeNull();
		expect(() => writeMirror(throwing, 'en')).not.toThrow();
		expect(readMirror(null)).toBeNull();
	});
	it('ignores a mirrored value that is not a language tag', () => {
		expect(readMirror(memoryStorage({ [MIRROR_KEY]: 'english!' }))).toBeNull();
	});
});

describe('startupLanguage', () => {
	it('signed in (a token is stored): the mirror for the first paint and an offline start', () => {
		expect(
			startupLanguage({ signedIn: true, storage: memoryStorage({ [MIRROR_KEY]: 'en' }), browser: ['de'] })
		).toBe('en');
	});
	it('signed in without a mirror, or signed out: the browser languages', () => {
		expect(startupLanguage({ signedIn: true, storage: memoryStorage(), browser: ['en-GB'] })).toBe('en');
		expect(startupLanguage({ signedIn: false, storage: memoryStorage({ [MIRROR_KEY]: 'xx' }), browser: [] })).toBe(
			'en'
		);
	});
});

describe('followInterfaceLanguage', () => {
	it('mirrors the resolved language and reloads only when it differs from the running one', () => {
		const s = memoryStorage();
		const reload = vi.fn();
		expect(
			followInterfaceLanguage(
				{ account: '', workspace: null },
				{ running: 'en', storage: s, session: memoryStorage(), browser: ['en'], catalogue: (l) => l, reload }
			)
		).toBe(false);
		expect(reload).not.toHaveBeenCalled();
		expect(s.getItem(MIRROR_KEY)).toBe('en');
		expect(
			followInterfaceLanguage(
				{ account: 'en', workspace: null },
				{ running: 'xx', storage: s, session: memoryStorage(), browser: [], catalogue: (l) => l, reload }
			)
		).toBe(true);
		expect(reload).toHaveBeenCalledTimes(1);
	});
	it('an older server without the field behaves like the browser default', () => {
		const reload = vi.fn();
		expect(
			followInterfaceLanguage(
				{ account: undefined, workspace: null },
				{ running: 'en', storage: null, session: null, browser: ['fr'], catalogue: (l) => l, reload }
			)
		).toBe(false);
	});
});

describe('applyDocumentLanguage', () => {
	it('sets <html lang> and dir', () => {
		const attrs = new Map<string, string>();
		const el = {
			setAttribute: (k: string, v: string) => void attrs.set(k, v),
			getAttribute: (k: string) => attrs.get(k) ?? null
		};
		applyDocumentLanguage(el, 'en');
		expect(el.getAttribute('lang')).toBe('en');
		expect(el.getAttribute('dir')).toBe('ltr');
		applyDocumentLanguage(el, 'ar');
		expect(el.getAttribute('dir')).toBe('rtl');
		applyDocumentLanguage(el, 'he-IL');
		expect(el.getAttribute('dir')).toBe('rtl');
	});
});
