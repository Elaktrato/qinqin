// Which interface catalogues the worker precaches (v0.14, #592). Each language's catalogue is a chunk of about 0.6 MB,
// and a device uses one or two of them, so the worker's install fetches only the catalogues of the languages this
// device used lately. The page records them (`recordShellLanguages`, at each start before it registers the worker:
// the catalogue it loaded, plus English when it loaded English as the fallback) in the Cache API under one fixed key,
// as pushTexts.ts does; the worker reads them at install. With no record (a cleared cache, an older page) it
// precaches every catalogue, as before. A catalogue it left out is still a shell file: fetched on demand and kept in
// the shell cache (strategies.ts `shellRequest`), so a switch to another language works offline after one online start.
//
// The entry holds language codes only, no user data.

import type { CacheStorageLike } from './strategies';

/** Not under `qinqin-shell-` (lifecycle.ts SHELL_PREFIX): an activate deletes every other cache of that name. */
export const SHELL_LANGUAGES_CACHE = 'qinqin-languages-v1';
/** An unused address: the entry is never fetched, only matched. */
export const SHELL_LANGUAGES_URL = 'https://shell-languages.invalid/v1';

/** A language not used for this long is no longer precached by the next version. */
export const SHELL_LANGUAGE_TTL_MS = 30 * 24 * 3_600_000;

/** Language code → when a page last started in it (ms). */
type Seen = Record<string, number>;

const ENGLISH = 'en';

const LANG = /^[a-z]{2,3}(-[A-Za-z0-9]+)?$/;

async function readSeen(caches: CacheStorageLike): Promise<Seen> {
	// keys() first: open() would create the cache (the worker reads it at every install and activate).
	if (!(await caches.keys()).includes(SHELL_LANGUAGES_CACHE)) return {};
	const hit = await (await caches.open(SHELL_LANGUAGES_CACHE)).match(SHELL_LANGUAGES_URL);
	if (hit === undefined) return {};
	const raw = (await hit.json()) as unknown;
	const out: Seen = {};
	if (typeof raw !== 'object' || raw === null || Array.isArray(raw)) return out;
	for (const [lang, at] of Object.entries(raw)) {
		if (LANG.test(lang) && typeof at === 'number' && Number.isFinite(at)) out[lang] = at;
	}
	return out;
}

/**
 * recordShellLanguages: the page notes the catalogue languages it loaded, at `now`. Languages not seen within the TTL
 * are dropped. Never throws (the worker then precaches every catalogue).
 */
export async function recordShellLanguages(
	caches: CacheStorageLike,
	languages: readonly string[],
	now: number
): Promise<void> {
	try {
		const seen = await readSeen(caches).catch((): Seen => ({}));
		for (const lang of languages) if (LANG.test(lang)) seen[lang] = now;
		const kept: Seen = {};
		for (const [lang, at] of Object.entries(seen)) if (now - at <= SHELL_LANGUAGE_TTL_MS) kept[lang] = at;
		const cache = await caches.open(SHELL_LANGUAGES_CACHE);
		await cache.put(
			SHELL_LANGUAGES_URL,
			new Response(JSON.stringify(kept), { headers: { 'content-type': 'application/json' } })
		);
	} catch {
		// Not recorded: the next worker precaches every catalogue.
	}
}

/**
 * readShellLanguages: the languages a page started in within the TTL, or null when there is no usable record (none,
 * unreadable, or all expired). Never throws.
 */
export async function readShellLanguages(caches: CacheStorageLike, now: number): Promise<ReadonlySet<string> | null> {
	try {
		const seen = await readSeen(caches);
		const used = Object.entries(seen)
			.filter(([, at]) => now - at <= SHELL_LANGUAGE_TTL_MS)
			.map(([lang]) => lang);
		return used.length === 0 ? null : new Set(used);
	} catch {
		return null;
	}
}

/** The catalogue key of a zh tag (lib/i18n/negotiate.ts): its script, else zh-Hant for TW, HK and MO, else zh-Hans. */
function zhScript(parts: readonly string[]): string {
	if (parts.includes('hant')) return 'zh-Hant';
	if (parts.includes('hans')) return 'zh-Hans';
	return parts.some((p) => p === 'tw' || p === 'hk' || p === 'mo') ? 'zh-Hant' : 'zh-Hans';
}

/**
 * deviceLanguage: the catalogue language a signed-out start on this device would pick from its languages (the
 * page's negotiate in lib/i18n, reduced to the primary subtag, and for Chinese to the script), or null. The install
 * keeps it too, so a language the new build adds is there offline for a device set to it.
 */
export function deviceLanguage(
	languages: readonly string[],
	catalogues: Readonly<Record<string, string>>
): string | null {
	for (const tag of languages) {
		if (typeof tag !== 'string') continue;
		const parts = tag.toLowerCase().split(/[-_]/);
		const candidate = parts[0] === 'zh' ? zhScript(parts) : parts[0];
		if (candidate in catalogues) return candidate;
	}
	return null;
}

/**
 * precacheList: the shell URLs to fetch at install. The catalogue chunks (`catalogues`, language → URL) of languages
 * not in `used` are left out; `used` null keeps every one. English stays when a used language is `incomplete` in this
 * build (it lacks keys, so the page loads English as its fallback): the record describes the older build.
 */
export function precacheList(
	shellUrls: readonly string[],
	catalogues: Readonly<Record<string, string>>,
	used: ReadonlySet<string> | null,
	incomplete: readonly string[] = []
): string[] {
	if (used === null) return [...shellUrls];
	const keep = new Set(used);
	if (incomplete.some((lang) => used.has(lang))) keep.add(ENGLISH);
	const skip = new Set(
		Object.entries(catalogues)
			.filter(([lang]) => !keep.has(lang))
			.map(([, url]) => url)
	);
	return shellUrls.filter((url) => !skip.has(url));
}
