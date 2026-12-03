import { describe, expect, it } from 'vitest';
import fx from '../../../../../docs/contracts/group-permissions/api.json';
import type { AdminPermissions, GroupPermission, GroupPermissions, PermissionDecision } from './permissions';

// docs/contracts/group-permissions/api.json (replayed against the server by contract_group_permissions_test.go):
// every answer has exactly the members the client's types read.
const DECISION: (keyof PermissionDecision)[] = ['allowed', 'reason'];
const GROUP: (keyof GroupPermission)[] = ['value', 'narrowed', 'default', 'given', 'effective'];
const keys = (o: object) => Object.keys(o).sort();
const sorted = (k: string[]) => [...k].sort();

describe('group-permissions api.json decodes with the client types', () => {
	it('the caller’s decisions', () => {
		for (const d of Object.values(fx.mine.answer.permissions)) expect(keys(d)).toEqual(sorted(DECISION));
	});
	it('the server defaults', () => {
		const a: AdminPermissions = fx.adminDefaults.answer as AdminPermissions;
		expect(keys(a)).toEqual(['defaults', 'keys']);
		expect(keys(a.defaults)).toEqual(sorted(a.keys));
	});
	it('a group’s view', () => {
		const g: GroupPermissions = fx.group.answer as GroupPermissions;
		expect(keys(g)).toEqual(['keys', 'permissions']);
		for (const p of Object.values(g.permissions)) expect(keys(p)).toEqual(sorted(GROUP));
	});
	it('the refusal names the key', () => {
		expect(fx.denied.status).toBe(403);
		expect(keys(fx.denied.answer)).toEqual(['error', 'message', 'permission']);
	});
});
