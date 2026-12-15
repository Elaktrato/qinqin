import { describe, expect, it } from 'vitest';
import fx from '../../../../../docs/contracts/group-permissions/api.json';
import type { AdminPermissions, GroupPermissions } from '#lib/api/permissions.ts';
import { adminGroupRows, defaultRows, narrowRows } from './permissionsView';

const group = fx.group.answer as GroupPermissions;

describe('permission views', () => {
	it('lists the defaults in display order', () => {
		const rows = defaultRows(fx.adminDefaults.answer as AdminPermissions);
		expect(rows.map((r) => r.key)).toEqual([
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
		]);
		expect(rows.find((r) => r.key === 'aiOwnKey')?.allowed).toBe(false);
		expect(rows.every((r) => r.label !== '' && r.hint !== '')).toBe(true);
	});
	it('the server admin sees the value, the default in the inherit label, and a narrowing', () => {
		const rows = adminGroupRows(group);
		const upload = rows.find((r) => r.key === 'uploadTexts')!;
		expect(upload.value).toBe('inherit');
		expect(upload.narrowed).toBe(true);
		expect(upload.options.map((o) => o.value)).toEqual(['inherit', 'allow', 'deny']);
		const ai = rows.find((r) => r.key === 'aiOwnKey')!;
		expect(ai.options[0].label).not.toBe(upload.options[0].label); // default off vs on
		expect(ai.summary).not.toBe(rows.find((r) => r.key === 'changeLanguage')!.summary);
	});
	it('a group admin can only turn off what is given', () => {
		const rows = narrowRows(group);
		const by = Object.fromEntries(rows.map((r) => [r.key, r]));
		expect(by.uploadTexts).toMatchObject({ on: false, toggleable: true, note: null }); // narrowed
		expect(by.aiOwnKey).toMatchObject({ on: false, toggleable: false });
		expect(by.aiOwnKey.note).not.toBeNull();
		expect(by.changeLanguage).toMatchObject({ on: true, toggleable: true });
	});
	it('ignores keys this client does not know', () => {
		const withUnknown = {
			keys: ['fromTheFuture', ...group.keys],
			permissions: group.permissions
		} as GroupPermissions;
		expect(narrowRows(withUnknown).map((r) => r.key)).toEqual(group.keys);
	});
});
