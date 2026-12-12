// What the app shows of the announcements (#320, docs/contracts/announcements/): the banner rule, its order, and
// which language's text a reader sees.
import type { AnnouncementText, Severity } from '#lib/api/announcements.ts';

interface Timed {
	startsAt: string;
	endsAt: string | null;
}

/** isActive: started and not ended at `now` (ms); the end is exclusive. */
export function isActive(a: Timed, now: number): boolean {
	const start = Date.parse(a.startsAt);
	const end = a.endsAt === null ? null : Date.parse(a.endsAt);
	return !(start > now) && (end === null || end > now);
}

/**
 * inBanner: the banner shows an announcement while it is active and not dismissed. The server's `active` is from
 * the moment of the read; the end is checked again at `now`, so a banner leaves when its time is up.
 */
export function inBanner(a: Timed & { active: boolean; dismissed: boolean }, now: number): boolean {
	return a.active && !a.dismissed && isActive(a, now);
}

/** bannerOrder: important first, then the newest start, then the higher id. */
export function bannerOrder<T extends Timed & { id: number; severity: Severity }>(list: readonly T[]): T[] {
	const rank = (s: Severity) => (s === 'important' ? 0 : 1);
	return [...list].sort(
		(a, b) => rank(a.severity) - rank(b.severity) || Date.parse(b.startsAt) - Date.parse(a.startsAt) || b.id - a.id
	);
}

/**
 * pickText: the text for an interface language: the main text or a translation whose tag the language falls back
 * to (de-AT → de, zh-Hant-TW → zh-Hant → zh), else the main text.
 */
export function pickText(
	a: { lang: string; title: string; body: string; translations: AnnouncementText[] },
	want: string
): AnnouncementText {
	const main = { lang: a.lang, title: a.title, body: a.body };
	const parts = want.split('-');
	for (let n = parts.length; n > 0 && want !== ''; n--) {
		const tag = parts.slice(0, n).join('-').toLowerCase();
		if (tag === a.lang.toLowerCase()) return main;
		const hit = a.translations.find((t) => t.lang.toLowerCase() === tag);
		if (hit) return hit;
	}
	return main;
}
