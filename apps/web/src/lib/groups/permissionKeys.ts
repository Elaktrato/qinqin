// The permission keys and the rule (#319, docs/contracts/group-permissions/keys.json and resolve.json; Go:
// internal/permissions). The web uses the rule only to explain a view; the server decides.
import type { PermissionDecision, PermissionKey, PermissionValue } from '#lib/api/permissions.ts';
import type { MessageKey } from '#lib/i18n/index.ts';

/** The shipped keys in display order. */
export const PERMISSION_KEYS: readonly PermissionKey[] = [
	'uploadTexts',
	'aiOwnKey',
	'aiServerKey',
	'changeLanguage',
	'changeTheme',
	'importDictionaries',
	'social',
	'directContact',
	'shareJournal',
	'shareTexts',
	'shareNotes',
	'publishDecks',
	'shareActivity'
];

/** Each key's label and its one-line explanation. */
export const PERMISSION_TEXT: Record<PermissionKey, { label: MessageKey; hint: MessageKey }> = {
	uploadTexts: { label: 'groups.permissions.key.uploadTexts.label', hint: 'groups.permissions.key.uploadTexts.hint' },
	aiOwnKey: { label: 'groups.permissions.key.aiOwnKey.label', hint: 'groups.permissions.key.aiOwnKey.hint' },
	aiServerKey: {
		label: 'groups.permissions.key.aiServerKey.label',
		hint: 'groups.permissions.key.aiServerKey.hint'
	},
	changeLanguage: {
		label: 'groups.permissions.key.changeLanguage.label',
		hint: 'groups.permissions.key.changeLanguage.hint'
	},
	changeTheme: { label: 'groups.permissions.key.changeTheme.label', hint: 'groups.permissions.key.changeTheme.hint' },
	importDictionaries: {
		label: 'groups.permissions.key.importDictionaries.label',
		hint: 'groups.permissions.key.importDictionaries.hint'
	},
	social: { label: 'groups.permissions.key.social.label', hint: 'groups.permissions.key.social.hint' },
	directContact: {
		label: 'groups.permissions.key.directContact.label',
		hint: 'groups.permissions.key.directContact.hint'
	},
	shareJournal: {
		label: 'groups.permissions.key.shareJournal.label',
		hint: 'groups.permissions.key.shareJournal.hint'
	},
	shareTexts: { label: 'groups.permissions.key.shareTexts.label', hint: 'groups.permissions.key.shareTexts.hint' },
	shareNotes: { label: 'groups.permissions.key.shareNotes.label', hint: 'groups.permissions.key.shareNotes.hint' },
	publishDecks: {
		label: 'groups.permissions.key.publishDecks.label',
		hint: 'groups.permissions.key.publishDecks.hint'
	},
	shareActivity: {
		label: 'groups.permissions.key.shareActivity.label',
		hint: 'groups.permissions.key.shareActivity.hint'
	}
};

export interface GroupValue {
	value: PermissionValue;
	narrowed: boolean;
}

/** A group's value after a group admin's narrowing. */
export function effectiveValue(g: GroupValue): PermissionValue {
	return g.narrowed ? 'deny' : g.value;
}

/** What the server administrator gives the group: allow, deny, or the default for inherit. */
export function given(value: PermissionValue, def: boolean): boolean {
	return value === 'allow' ? true : value === 'deny' ? false : def;
}

/** What a group gives its members after the narrowing. */
export function grants(g: GroupValue, def: boolean): boolean {
	return !g.narrowed && given(g.value, def);
}

/** The rule: server admins always; any deny wins; else any allow; else the server default. */
export function resolvePermission(serverAdmin: boolean, def: boolean, groups: GroupValue[]): PermissionDecision {
	if (serverAdmin) return { allowed: true, reason: 'serverAdmin' };
	let allow = false;
	for (const g of groups) {
		const v = effectiveValue(g);
		if (v === 'deny') return { allowed: false, reason: 'denied' };
		if (v === 'allow') allow = true;
	}
	return allow ? { allowed: true, reason: 'group' } : { allowed: def, reason: 'default' };
}
