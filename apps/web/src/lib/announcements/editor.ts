// The announcement editor's form (#320): what it shows for a new or a stored announcement and what it sends. Times
// are edited in the device's local time (an <input type="datetime-local">) and sent as RFC 3339 UTC.
import type { MessageKey } from '#lib/i18n/index.ts';
import type { Announcement, AnnouncementInput, AnnouncementText, Audience, Severity } from '#lib/api/announcements.ts';

export const MAX_TITLE = 120;
export const MAX_BODY = 2000;
export const MAX_TRANSLATIONS = 8;

export interface AnnouncementForm {
	audience: Audience;
	groupIds: number[];
	severity: Severity;
	lang: string;
	title: string;
	body: string;
	translations: AnnouncementText[];
	/** datetime-local values; '' for start means now, '' for end means no end. */
	startsAt: string;
	endsAt: string;
	email: boolean;
}

const pad = (n: number) => String(n).padStart(2, '0');

/** toLocalInput: an instant as a datetime-local value in the device's time zone (minutes). */
export function toLocalInput(iso: string | null): string {
	if (!iso) return '';
	const d = new Date(iso);
	if (Number.isNaN(d.getTime())) return '';
	return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

/** fromLocalInput: a datetime-local value as RFC 3339 UTC; '' stays ''. */
export function fromLocalInput(v: string): string {
	if (v.trim() === '') return '';
	const d = new Date(v);
	return Number.isNaN(d.getTime()) ? '' : d.toISOString().replace(/\.\d{3}Z$/, 'Z');
}

/** The editor's form for a new announcement in a language. */
export function emptyForm(lang: string): AnnouncementForm {
	return {
		audience: 'all',
		groupIds: [],
		severity: 'info',
		lang,
		title: '',
		body: '',
		translations: [],
		startsAt: '',
		endsAt: '',
		email: false
	};
}

/** The editor's form for a stored announcement, times in local time. */
export function formOf(a: Announcement): AnnouncementForm {
	return {
		audience: a.audience,
		groupIds: a.groups.map((g) => g.id),
		severity: a.severity,
		lang: a.lang,
		title: a.title,
		body: a.body,
		translations: a.translations.map((t) => ({ ...t })),
		startsAt: toLocalInput(a.startsAt),
		endsAt: toLocalInput(a.endsAt),
		email: a.email
	};
}

/**
 * inputOf: what the editor sends. A group's own announcement sends no audience and no email (the server fixes
 * them). `editing` sends the end as '' to remove it and the start only when it is set.
 */
export function inputOf(f: AnnouncementForm, scope: 'server' | 'group', editing: boolean): AnnouncementInput {
	const out: AnnouncementInput = {
		severity: f.severity,
		lang: f.lang.trim(),
		title: f.title.trim(),
		body: f.body.trim(),
		translations: f.translations.map((t) => ({ lang: t.lang.trim(), title: t.title.trim(), body: t.body.trim() }))
	};
	if (scope === 'server') {
		out.audience = f.audience;
		out.groupIds = f.audience === 'groups' ? [...f.groupIds] : [];
		out.email = f.email;
	}
	const start = fromLocalInput(f.startsAt);
	if (start !== '') out.startsAt = start;
	const end = fromLocalInput(f.endsAt);
	if (end !== '' || editing) out.endsAt = end;
	return out;
}

/** formProblem: the first thing to fix before sending (a catalogue key), or null. */
export function formProblem(f: AnnouncementForm): MessageKey | null {
	if (f.title.trim() === '' || f.body.trim() === '') return 'announcements.editor.problem.text';
	if (f.audience === 'groups' && f.groupIds.length === 0) return 'announcements.editor.problem.groups';
	const start = f.startsAt === '' ? null : Date.parse(f.startsAt);
	const end = f.endsAt === '' ? null : Date.parse(f.endsAt);
	if (end !== null && start !== null && end <= start) return 'announcements.editor.problem.end';
	const langs = [f.lang.trim(), ...f.translations.map((t) => t.lang.trim())];
	if (langs.some((l) => l === '') || new Set(langs).size !== langs.length)
		return 'announcements.editor.problem.languages';
	if (f.translations.some((t) => t.title.trim() === '' || t.body.trim() === ''))
		return 'announcements.editor.problem.text';
	return null;
}
