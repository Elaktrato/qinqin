// Locale formatting for text shown to people (issue #73, spec "Locale formatting"). Every helper formats in the
// active format locale (the interface language plus the device region, `getFormatLocale()`). Contract data —
// learner days, RFC 3339 instants, row keys, file names, API payloads — never goes through these (spec Ruling).
// Outside lib/i18n, `Intl.*Format(` and `toLocale*String(` fail the lint: use these helpers.
import { getFormatLocale, getLanguage, t } from './index';
import { isDay } from '../time/studyDay';

type Instant = Date | number | string;

const cache = new Map<string, unknown>();
function cached<T>(kind: string, locale: string, opts: object, make: () => T): T {
	const key = `${kind}|${locale}|${JSON.stringify(opts)}`;
	let v = cache.get(key) as T | undefined;
	if (v === undefined) cache.set(key, (v = make()));
	return v;
}

// `locale` (optional on some helpers) overrides the format locale for one call: a component whose tests pin a
// locale, or text that must follow another locale. Callers normally leave it out.
const numberFormat = (opts: Intl.NumberFormatOptions, locale = getFormatLocale()) =>
	cached('n', locale, opts, () => new Intl.NumberFormat(locale, opts));
const dateFormat = (opts: Intl.DateTimeFormatOptions, locale = getFormatLocale()) =>
	cached('d', locale, opts, () => new Intl.DateTimeFormat(locale, opts));

/** A number in the format locale (`1,234.5` in English, `1.234,5` in de). */
export function formatNumber(n: number, opts: Intl.NumberFormatOptions = {}, locale?: string): string {
	return numberFormat(opts, locale).format(n);
}

const BYTE_UNITS = ['kilobyte', 'megabyte', 'gigabyte', 'terabyte'] as const;

/**
 * A size in decimal units in the format locale: `999 B`, `1.5 kB`, `52 MB` (de `1,5 kB`). One decimal under 10 of a
 * unit, whole units from there, so an estimate claims no more precision than it has. The one byte formatter of the
 * app: every size a person sees goes through it.
 */
export function formatBytes(bytes: number): string {
	if (bytes < 1000) return `${formatNumber(Math.round(bytes))} B`;
	let value = bytes / 1000;
	let unit = 0;
	while (value >= 1000 && unit < BYTE_UNITS.length - 1) {
		value /= 1000;
		unit++;
	}
	return formatNumber(value, { style: 'unit', unit: BYTE_UNITS[unit], maximumFractionDigits: value < 10 ? 1 : 0 });
}

/** A fraction as a percentage (`0.256` → `26%`; pass `maximumFractionDigits` for more). */
export function formatPercent(fraction: number, opts: Intl.NumberFormatOptions = {}): string {
	return numberFormat({ style: 'percent', ...opts }).format(fraction);
}

function toDate(instant: Instant): Date | null {
	const d = instant instanceof Date ? instant : new Date(instant);
	return Number.isNaN(d.getTime()) ? null : d;
}

const FIELDS = ['weekday', 'era', 'year', 'month', 'day', 'hour', 'minute', 'second'] as const;

function formatInstant(instant: Instant, base: Intl.DateTimeFormatOptions, opts: Intl.DateTimeFormatOptions): string {
	const d = toDate(instant);
	if (d === null) return '';
	// Date fields and the date/time styles cannot be mixed: fields replace the default style.
	const fields = FIELDS.some((f) => opts[f] !== undefined);
	return dateFormat(fields ? opts : { ...base, ...opts }).format(d);
}

/** The date of an instant in the device's zone (`16 Nov 2026` in en-GB, the English default); '' for an invalid instant. */
export function formatDate(instant: Instant, opts: Intl.DateTimeFormatOptions = {}): string {
	return formatInstant(instant, { dateStyle: 'medium' }, opts);
}

/** Date and time of an instant (`16 Nov 2026, 14:05` in en-GB; `Nov 16, 2026, 2:05 PM` in en-US). */
export function formatDateTime(instant: Instant, opts: Intl.DateTimeFormatOptions = {}): string {
	return formatInstant(instant, { dateStyle: 'medium', timeStyle: 'short' }, opts);
}

/** The time of an instant (`14:05` in en-GB; `2:05 PM` in en-US). */
export function formatTime(instant: Instant, opts: Intl.DateTimeFormatOptions = {}): string {
	return formatInstant(instant, { timeStyle: 'short' }, opts);
}

/** A learner day `YYYY-MM-DD` as UTC midnight (the study-day rule validates it), or null. */
function dayDate(day: string): Date | null {
	return isDay(day) ? new Date(`${day}T00:00:00Z`) : null;
}

/** A learner day (`YYYY-MM-DD`) shown as a date, formatted in UTC so it never shifts; invalid days unchanged. */
export function formatDay(
	day: string,
	opts: Intl.DateTimeFormatOptions = { dateStyle: 'medium' },
	locale?: string
): string {
	const d = dayDate(day);
	return d === null ? day : dateFormat({ ...opts, timeZone: 'UTC' }, locale).format(d);
}

/** The weekday of a learner day (`Monday`, or `Mon` with `short`), never shifted by the zone. */
export function formatWeekday(day: string, style: 'long' | 'short' | 'narrow' = 'long', locale?: string): string {
	return formatDay(day, { weekday: style }, locale);
}

/**
 * Two learner days as a range in the locale's own form (`16–22 November 2026`, `28 Dec 2026 – 3 Jan 2027`),
 * formatted in UTC so it never shifts; with an invalid day, both as given joined by an en dash.
 */
export function formatDayRange(
	from: string,
	to: string,
	opts: Intl.DateTimeFormatOptions = { dateStyle: 'medium' },
	locale?: string
): string {
	const a = dayDate(from);
	const b = dayDate(to);
	if (a === null || b === null) return `${from} – ${to}`;
	return dateFormat({ ...opts, timeZone: 'UTC' }, locale).formatRange(a, b);
}

/** `5 minutes ago`, `in 2 days`. */
export function formatRelative(
	value: number,
	unit: Intl.RelativeTimeFormatUnit,
	numeric: 'always' | 'auto' = 'always'
): string {
	const locale = getFormatLocale();
	return cached('r', locale, { numeric }, () => new Intl.RelativeTimeFormat(locale, { numeric })).format(value, unit);
}

const UNITS: [Intl.RelativeTimeFormatUnit, number][] = [
	['year', 365 * 86_400_000],
	['month', 30 * 86_400_000],
	['day', 86_400_000],
	['hour', 3_600_000],
	['minute', 60_000],
	['second', 1000]
];

/** An instant relative to `now` in the largest whole unit (`3 hours ago`, `in 2 days`). */
export function formatRelativeFrom(then: Instant, now: Instant = Date.now()): string {
	const a = toDate(then);
	const b = toDate(now);
	if (a === null || b === null) return '';
	const diff = a.getTime() - b.getTime();
	for (const [unit, ms] of UNITS) {
		const n = Math.trunc(diff / ms);
		if (n !== 0) return formatRelative(n, unit);
	}
	return formatRelative(-0, 'second');
}

/** `a, b and c` (`conjunction`; en-US adds the serial comma), `a or b` (`disjunction`). */
export function formatList(items: readonly string[], type: 'conjunction' | 'disjunction' = 'conjunction'): string {
	const locale = getFormatLocale();
	return cached('l', locale, { type }, () => new Intl.ListFormat(locale, { type })).format(items);
}

/**
 * A duration in whole seconds with catalogue plurals, at most two units (`2 hours 5 minutes`, `3 days`,
 * `59 seconds`); seconds only below a minute.
 */
export function formatDuration(totalSeconds: number): string {
	const s = Math.max(0, Math.floor(totalSeconds));
	if (s < 60) return t('format.duration.seconds', { count: s });
	const parts: string[] = [];
	const days = Math.floor(s / 86_400);
	const hours = Math.floor((s % 86_400) / 3600);
	const minutes = Math.floor((s % 3600) / 60);
	if (days > 0) parts.push(t('format.duration.days', { count: days }));
	if (hours > 0) parts.push(t('format.duration.hours', { count: hours }));
	if (minutes > 0) parts.push(t('format.duration.minutes', { count: minutes }));
	const locale = getFormatLocale();
	const list = cached('u', locale, {}, () => new Intl.ListFormat(locale, { type: 'unit', style: 'narrow' }));
	return list.format(parts.slice(0, 2));
}

/**
 * A language code named in the interface language (`ja` → `Japanese`); the code itself when unknown or broken.
 * `standard` names a script or region in brackets (`Chinese (Simplified)`) instead of the dialect name.
 */
export function languageName(
	code: string,
	locale: string = getLanguage(),
	display: 'dialect' | 'standard' = 'dialect'
): string {
	if (!code) return code;
	let names: Intl.DisplayNames | null;
	try {
		names = cached(
			'ln',
			locale,
			{ display },
			() => new Intl.DisplayNames([locale], { type: 'language', fallback: 'code', languageDisplay: display })
		);
	} catch {
		return code;
	}
	try {
		const label = names.of(code.replace(/_/g, '-'));
		return !label || label.toLowerCase() === code.toLowerCase() ? code : label;
	} catch {
		return code;
	}
}

/**
 * A language's name in itself, as a list of interface languages shows it: `de` → `Deutsch`, `es` → `Español`. The
 * first letter is upper-cased in that language, since some name themselves in lower case (`español`, `français`) and
 * a choice in a list starts with a capital.
 */
export function autonym(code: string): string {
	const name = languageName(code, code);
	return name === code ? name : name.charAt(0).toLocaleUpperCase(code) + name.slice(1);
}
