import { describe, expect, it } from 'vitest';
import roles from '../../../../../docs/contracts/groups/roles.json';
import reauth from '../../../../../docs/contracts/groups/reauth.json';
import {
	groupCan,
	groupPatchNeedsReauth,
	joinToken,
	leaveOffered,
	memberRoleNeedsReauth,
	removable,
	standingOf,
	type GroupAction,
	type Standing
} from './rules';

// docs/contracts/groups/roles.json: the server answers each action per role (replayed by
// server/internal/api/contract_groups_test.go); the web offers a control exactly where the answer is 2xx.
describe('group roles (contract)', () => {
	const standings: Standing[] = ['groupAdmin', 'member', 'pending'];
	const memberActions = roles.actions.filter((a) => a.path.startsWith('/api/groups/') && a.setup === undefined);
	it.each(memberActions.flatMap((a) => standings.map((s) => [a.id, s] as const)))('%s as %s', (id, s) => {
		const action = roles.actions.find((a) => a.id === id)!;
		const answer = (action.answers as Record<string, number>)[s];
		expect(groupCan(s, id as GroupAction)).toBe(answer >= 200 && answer < 300);
	});
	it('a locked group keeps its members, not its group admins or requests', () => {
		const locked = roles.actions.find((a) => a.id === 'leaveLocked')!.answers as Record<string, number>;
		for (const s of standings) expect(leaveOffered(s, true)).toBe(locked[s] >= 200 && locked[s] < 300);
		for (const s of standings) expect(leaveOffered(s, false)).toBe(true);
	});
});

describe('server administrator re-authentication (contract)', () => {
	it.each(reauth.groupPatch.map((c) => [c.name, c] as const))('groupPatch: %s', (_, c) => {
		expect(groupPatchNeedsReauth(c.current as { allowNewAccounts: boolean }, c.patch)).toBe(c.reauth);
	});
	it.each(reauth.memberRole.map((c) => [c.name, c] as const))('memberRole: %s', (_, c) => {
		expect(memberRoleNeedsReauth(c.role as 'member' | 'groupAdmin')).toBe(c.reauth);
	});
});

describe('group screen rules', () => {
	it('standingOf: a request is pending whatever its role', () => {
		expect(standingOf('member', 'pending')).toBe('pending');
		expect(standingOf('groupAdmin', 'active')).toBe('groupAdmin');
		expect(standingOf('member', 'active')).toBe('member');
	});
	it('removable: plain members and requests, never a group admin or oneself', () => {
		expect(removable({ id: 2, role: 'member', status: 'active' }, 1)).toBe(true);
		expect(removable({ id: 2, role: 'member', status: 'pending' }, 1)).toBe(true);
		expect(removable({ id: 2, role: 'groupAdmin', status: 'active' }, 1)).toBe(false);
		expect(removable({ id: 1, role: 'member', status: 'active' }, 1)).toBe(false);
	});
	it('joinToken reads links, fragments and bare codes', () => {
		const tok = 'Abc_def-0123456789xyzXYZ0123456789abcdefghi';
		expect(joinToken(`https://q.example/groups#join=${tok}`)).toBe(tok);
		expect(joinToken(`https://q.example/register#invite=${tok}`)).toBe(tok);
		expect(joinToken(`#join=${tok}`)).toBe(tok);
		expect(joinToken(`  ${tok} `)).toBe(tok);
		expect(joinToken('hello')).toBe('');
		expect(joinToken('')).toBe('');
		expect(joinToken('https://q.example/groups')).toBe('');
	});
});
