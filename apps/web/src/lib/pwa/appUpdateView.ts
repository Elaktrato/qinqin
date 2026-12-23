// What the Android app says about its own update (#731): the one notice (lib/banners/NoticeBanners.svelte) and the
// line in Settings → About (AppUpdateSection.svelte), from the shell's status (lib/native/appUpdate.ts). Pure.
import { formatDate } from '#lib/i18n/format.ts';
import { t } from '#lib/i18n/index.ts';
import type { AppUpdateError, AppUpdateStatus } from '#lib/native/appUpdate.ts';

/** The most of the notes the notice shows (ruling 9 of the #731 plan); the release page has them all. */
export const EXCERPT_MAX = 280;

/** What a button of the notice or the About line does. */
export type AppUpdateRun = 'update' | 'allow';
export type AppUpdateAction = { label: string; run: AppUpdateRun } | { label: string; href: string };

export interface AppUpdateBanner {
	heading: string;
	lines: string[];
	action: AppUpdateAction | null;
	/** "Later" (hides the notice until a newer version); null while Android is busy with it. */
	later: string | null;
}

export interface AppUpdateAbout {
	label: string;
	sub: string;
	action: { label: string; run: AppUpdateRun } | null;
	/** The release page of the update, null when there is none. */
	page: string | null;
	enabled: boolean;
}

/**
 * withoutHtml: the text without HTML: a tag or comment (from "<" before a letter, "/" or "!" to the next ">") is left
 * out, and so is every other angle bracket, so nothing that reads as markup is left (the lines are shown as text).
 */
export function withoutHtml(text: string): string {
	let out = '';
	let inTag = false;
	for (let i = 0; i < text.length; i++) {
		const c = text[i];
		if (inTag) {
			if (c === '>') inTag = false;
			continue;
		}
		if (c === '<') {
			inTag = /[A-Za-z/!]/.test(text[i + 1] ?? '');
			continue;
		}
		if (c !== '>') out += c;
	}
	return out;
}

/** plainNotes: the release notes (Markdown as GitHub shows it) as plain lines, without marks or empty lines. */
export function plainNotes(notes: string): string[] {
	return withoutHtml(notes)
		.split(/\r?\n/)
		.map((line) =>
			line
				.replace(/^\s*#{1,6}\s+/, '')
				.replace(/^\s*[-*+]\s+/, '• ')
				.replace(/\[([^\]]*)\]\([^)]*\)/g, '$1')
				.replace(/\*\*|__|`/g, '')
				.replace(/\s+/g, ' ')
				.trim()
		)
		.filter((line) => line !== '' && line !== '•');
}

/** notesExcerpt: the first lines of the notes up to `max` characters, cut at a line end (or a word) with "…". */
export function notesExcerpt(notes: string, max = EXCERPT_MAX): string {
	const lines = plainNotes(notes);
	const kept: string[] = [];
	let used = 0;
	for (const line of lines) {
		const add = (kept.length > 0 ? 1 : 0) + line.length;
		if (used + add > max) {
			if (kept.length === 0) {
				const cut = line.slice(0, max);
				const space = cut.lastIndexOf(' ');
				return `${(space > max / 2 ? cut.slice(0, space) : cut).trimEnd()}…`;
			}
			return `${kept.join('\n')}…`;
		}
		kept.push(line);
		used += add;
	}
	return kept.join('\n');
}

/** appUpdateErrorText: one line for what went wrong (the release page is linked beside it). */
export function appUpdateErrorText(error: AppUpdateError): string {
	switch (error) {
		case 'network':
			return t('pwa.appUpdate.error.network');
		case 'sha':
			return t('pwa.appUpdate.error.sha');
		case 'certificate':
			return t('pwa.appUpdate.error.certificate');
		case 'apk':
			return t('pwa.appUpdate.error.apk');
		case 'space':
			return t('pwa.appUpdate.error.space');
		case 'install':
			return t('pwa.appUpdate.error.install');
		case 'cancelled':
			return t('pwa.appUpdate.cancelled');
	}
}

const failed = (s: AppUpdateStatus): boolean => s.error !== null && s.error !== 'cancelled';

/** appUpdateBanner: the notice, or null when there is nothing to say (no update, Later, a build that never checks). */
export function appUpdateBanner(s: AppUpdateStatus | null): AppUpdateBanner | null {
	if (s === null || s.available === null || !s.notice) return null;
	const heading = t('banners.appUpdate.heading', { version: s.available.version });
	if (s.phase === 'downloading')
		return {
			heading,
			lines: [t('banners.appUpdate.downloading', { percent: s.progress })],
			action: null,
			later: null
		};
	if (s.phase === 'installing')
		return { heading, lines: [t('banners.appUpdate.confirm')], action: null, later: null };
	const later = t('banners.appUpdate.later');
	if (s.error !== null && failed(s))
		return {
			heading,
			lines: [appUpdateErrorText(s.error)],
			action: { label: t('banners.appUpdate.page'), href: s.available.page },
			later
		};
	const excerpt = notesExcerpt(s.available.notes);
	const lines = excerpt === '' ? [] : [excerpt];
	if (s.error === 'cancelled') lines.push(appUpdateErrorText('cancelled'));
	if (!s.canInstall) {
		lines.push(t('banners.appUpdate.allowNeeded'));
		return { heading, lines, action: { label: t('banners.appUpdate.allow'), run: 'allow' }, later };
	}
	return { heading, lines, action: { label: t('banners.appUpdate.update'), run: 'update' }, later };
}

/** appUpdateAbout: the About line, or null in a build that never checks. Later does not hide it. */
export function appUpdateAbout(s: AppUpdateStatus | null): AppUpdateAbout | null {
	if (s === null) return null;
	const base = { enabled: s.enabled };
	if (s.available === null) {
		const sub = !s.enabled
			? t('pwa.appUpdate.off')
			: s.checkedAt === null
				? t('pwa.appUpdate.notChecked')
				: t('pwa.appUpdate.checked', { date: formatDate(s.checkedAt, { dateStyle: 'medium' }) });
		return {
			...base,
			label: t('pwa.appUpdate.installed', { version: s.installed ?? '' }),
			sub,
			action: null,
			page: null
		};
	}
	const label = t('pwa.appUpdate.ready', { version: s.available.version });
	const page = s.available.page;
	if (s.phase === 'downloading')
		return { ...base, label, sub: t('banners.appUpdate.downloading', { percent: s.progress }), action: null, page };
	if (s.phase === 'installing') return { ...base, label, sub: t('banners.appUpdate.confirm'), action: null, page };
	const sub =
		s.error !== null
			? appUpdateErrorText(s.error)
			: s.canInstall
				? t('pwa.appUpdate.readySub')
				: t('banners.appUpdate.allowNeeded');
	const action = s.canInstall
		? { label: t('banners.appUpdate.update'), run: 'update' as const }
		: { label: t('banners.appUpdate.allow'), run: 'allow' as const };
	return { ...base, label, sub, action, page };
}
