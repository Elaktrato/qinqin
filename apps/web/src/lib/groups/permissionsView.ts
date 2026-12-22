// The rows of the permission views (#319): Settings → Admin → Groups (server defaults, a group's values) and a group
// admin's narrowing on /groups/[id]. Pure: the components only render these rows.
import type { AdminPermissions, GroupPermissions, PermissionKey, PermissionValue } from '#lib/api/permissions.ts';
import { t } from '#lib/i18n/index.ts';
import { PERMISSION_KEYS, PERMISSION_TEXT } from './permissionKeys';

/** The keys of an answer in display order: the answer's own order, known keys only. */
function ordered(keys: readonly string[] | undefined): PermissionKey[] {
	const known = new Set<string>(PERMISSION_KEYS);
	const list = (keys ?? PERMISSION_KEYS).filter((k): k is PermissionKey => known.has(k));
	return list.length > 0 ? list : [...PERMISSION_KEYS];
}

export interface DefaultRow {
	key: PermissionKey;
	label: string;
	hint: string;
	allowed: boolean;
}

/** The rows of the server's permission defaults. */
export function defaultRows(a: AdminPermissions): DefaultRow[] {
	return ordered(a.keys).map((key) => ({
		key,
		label: t(PERMISSION_TEXT[key].label),
		hint: t(PERMISSION_TEXT[key].hint),
		allowed: a.defaults[key] ?? true
	}));
}

export interface AdminGroupRow {
	key: PermissionKey;
	label: string;
	hint: string;
	value: PermissionValue;
	options: { value: PermissionValue; label: string }[];
	narrowed: boolean;
	/** What the group's members get from this group, in words. */
	summary: string;
}

/** The rows of a group's permissions as the server administrator sets them (inherit, allow, deny). */
export function adminGroupRows(g: GroupPermissions): AdminGroupRow[] {
	return ordered(g.keys).flatMap((key) => {
		const p = g.permissions[key];
		if (!p) return [];
		const options: AdminGroupRow['options'] = [
			{
				value: 'inherit',
				label: p.default ? t('groups.permissions.value.inheritOn') : t('groups.permissions.value.inheritOff')
			},
			{ value: 'allow', label: t('groups.permissions.value.allow') },
			{ value: 'deny', label: t('groups.permissions.value.deny') }
		];
		return [
			{
				key,
				label: t(PERMISSION_TEXT[key].label),
				hint: t(PERMISSION_TEXT[key].hint),
				value: p.value,
				options,
				narrowed: p.narrowed,
				summary: p.narrowed
					? t('groups.permissions.narrowed')
					: p.effective
						? t('groups.permissions.summary.on')
						: t('groups.permissions.summary.off')
			}
		];
	});
}

export interface NarrowRow {
	key: PermissionKey;
	label: string;
	hint: string;
	/** On: the group's members may (as far as this group decides). */
	on: boolean;
	/** False: the server administrator does not give it, so the group admin cannot turn it on. */
	toggleable: boolean;
	note: string | null;
}

/** The rows of a group admin's narrowing of the group's permissions. */
export function narrowRows(g: GroupPermissions): NarrowRow[] {
	return ordered(g.keys).flatMap((key) => {
		const p = g.permissions[key];
		if (!p) return [];
		return [
			{
				key,
				label: t(PERMISSION_TEXT[key].label),
				hint: t(PERMISSION_TEXT[key].hint),
				on: p.given && !p.narrowed,
				toggleable: p.given,
				note: p.given ? null : t('groups.permissions.groupAdmin.notGiven')
			}
		];
	});
}
