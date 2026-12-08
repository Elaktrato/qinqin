import { describe, expect, it } from 'vitest';
import keysFx from '../../../../../docs/contracts/group-permissions/keys.json';
import resolveFx from '../../../../../docs/contracts/group-permissions/resolve.json';
import type { PermissionValue } from '#lib/api/permissions.ts';
import { PERMISSION_KEYS, PERMISSION_TEXT, given, grants, resolvePermission } from './permissionKeys';

describe('permission keys (contract)', () => {
	it('are keys.json’s, in order', () => {
		expect([...PERMISSION_KEYS]).toEqual(keysFx.keys.map((k) => k.key));
		expect(Object.keys(PERMISSION_TEXT).sort()).toEqual([...PERMISSION_KEYS].sort());
	});
	it('never offer a reserved name', () => {
		for (const r of keysFx.reserved as { key: string }[]) expect(PERMISSION_KEYS).not.toContain(r.key);
	});
});

describe('the several-groups rule (resolve.json)', () => {
	it.each(resolveFx.cases.map((c) => [c.name, c] as const))('%s', (_name, c) => {
		const groups = c.groups.map((g) => ({ value: g.value as PermissionValue, narrowed: g.narrowed }));
		expect(resolvePermission(c.serverAdmin, c.default, groups)).toEqual(c.expect);
	});
	it.each(resolveFx.groupValue.cases.map((c) => [JSON.stringify(c), c] as const))('group value %s', (_n, c) => {
		expect(given(c.value as PermissionValue, c.default)).toBe(c.given);
		expect(grants({ value: c.value as PermissionValue, narrowed: c.narrowed }, c.default)).toBe(c.effective);
	});
});
