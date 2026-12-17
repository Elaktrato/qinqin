// The words of the profile pages (#364, docs/contracts/profiles/): the audience rule (the server decides; the client
// uses it for labels and the preview), the shown name and face letter, the handle line, the languages, the big numbers
// and the lines of what is shared, and what the viewer can do. Pure: the pages stay thin.
import type { Shared } from '#lib/api/friends.ts';
import type { Audience, ProfileView, Relation } from '#lib/api/profiles.ts';
import { sharedLines } from '#lib/friends/view.ts';
import { formatDay, formatList, formatNumber } from '#lib/i18n/format.ts';
import { getFormatLocale, getLanguage, t, type MessageKey } from '#lib/i18n/index.ts';
import { languageLabel } from '#lib/languages/index.ts';

const RANK: Record<Audience, number> = { me: 0, friends: 1, groups: 2, everyone: 3 };

/** visible is the contract's rule: may a viewer with relation r see a part with audience a? */
export function visible(a: Audience, r: Relation): boolean {
	switch (r) {
		case 'self':
			return true;
		case 'friend':
			return RANK[a] >= RANK.friends;
		case 'group':
			return RANK[a] >= RANK.groups;
		case 'requester':
			return RANK[a] >= RANK.everyone;
		default:
			return false;
	}
}

const AUDIENCE_LABEL: Record<Audience, MessageKey> = {
	me: 'profile.audience.me',
	friends: 'profile.audience.friends',
	groups: 'profile.audience.groups',
	everyone: 'profile.audience.everyone'
};

/** The label of a profile audience. */
export function audienceLabel(a: Audience): string {
	return t(AUDIENCE_LABEL[a]);
}

/** displayName is the person's own name, else their user name. */
export function displayName(p: Pick<ProfileView, 'name' | 'username'>): string {
	return p.name.trim() !== '' ? p.name : p.username;
}

/** faceInitial is the first character (a whole code point) of the shown name, upper-cased. */
export function faceInitial(p: Pick<ProfileView, 'name' | 'username'>): string {
	const first = Array.from(displayName(p))[0] ?? '?';
	return first.toLocaleUpperCase();
}

/** monthYear words the month of a YYYY-MM… value ("June 2026"), never shifted by the zone; '' when it is no month. */
function monthYear(isoMonth: string, locale: string): string {
	const day = `${isoMonth.slice(0, 7)}-01`;
	const out = formatDay(day, { month: 'long', year: 'numeric' }, locale);
	return out === day ? '' : out;
}

/** handleLine is "@user · friends since <month>" for a friend, "@user · joined <month>" when the joined month shows. */
export function handleLine(p: ProfileView, locale: string = getFormatLocale()): string {
	const handle = `@${p.username}`;
	if (p.relation === 'friend' && p.friendsSince) {
		const when = monthYear(p.friendsSince, locale);
		if (when) return t('profile.friendsSince', { handle, when });
	}
	if (p.joined) {
		const when = monthYear(p.joined, locale);
		if (when) return t('profile.joined', { handle, when });
	}
	return handle;
}

/** languagesLine lists the languages shown on the profile, in the interface language. */
export function languagesLine(p: Pick<ProfileView, 'languages'>, lang: string = getLanguage()): string {
	return formatList(p.languages.map((code) => languageLabel(code, lang)));
}

export interface ProfileStat {
	value: string;
	label: string;
}

/** profileStats are the big numbers of a profile: the streak and the days of this week, each only when shared. */
export function profileStats(s: Shared): ProfileStat[] {
	const out: ProfileStat[] = [];
	if (s.streak)
		out.push({
			value: formatNumber(s.streak.current),
			label: t('profile.stat.streak', { count: s.streak.current })
		});
	if (s.week)
		out.push({ value: t('profile.stat.weekValue', { days: s.week.daysActive }), label: t('profile.stat.week') });
	return out;
}

/** profileLines are the shared lines under the numbers: today's goal and the course (#236's wording). */
export function profileLines(s: Shared): string[] {
	return sharedLines({ streak: null, week: null, goal: s.goal, course: s.course });
}

export type PersonAction = 'self' | 'friend' | 'accept' | 'sent' | 'add' | 'none';

/** personAction is what a page offers: your own page, a friend, accept or a sent request, or asking someone you see. */
export function personAction(p: ProfileView): PersonAction {
	if (p.relation === 'self') return 'self';
	if (p.relation === 'friend') return 'friend';
	if (p.request) return p.request.incoming ? 'accept' : 'sent';
	if (p.relation === 'group') return 'add';
	return 'none';
}
