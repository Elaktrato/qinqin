import { describe, expect, it } from 'vitest';
import fx from '../../../../../docs/contracts/groups/groups.json';
import type { AdminGroup, GroupInviteCreated, GroupMember, GroupView, UserGroup } from './groups';

// docs/contracts/groups/groups.json (replayed against the server by contract_groups_test.go): every answer has
// exactly the members the client's types read.
const VIEW: (keyof GroupView)[] = [
	'id',
	'name',
	'description',
	'locked',
	'memberCount',
	'admins',
	'role',
	'status',
	'joinedAt'
];
const MEMBER: (keyof GroupMember)[] = ['id', 'username', 'role', 'status', 'joinedAt'];
const ADMIN_GROUP: (keyof AdminGroup)[] = [
	'id',
	'name',
	'description',
	'locked',
	'allowNewAccounts',
	'memberCount',
	'adminCount',
	'pendingCount',
	'createdAt',
	'updatedAt'
];
const USER_GROUP: (keyof UserGroup)[] = ['id', 'name', 'role', 'status', 'joinedAt'];
const INVITE_CREATED: (keyof GroupInviteCreated)[] = ['invite', 'token', 'joinPath', 'registerPath', 'newAccounts'];

const keys = (o: object) => Object.keys(o).sort();
const sorted = (k: string[]) => [...k].sort();

describe('groups.json answers decode with the client types', () => {
	it('member views', () => {
		for (const g of fx.my_groups.body.groups) expect(keys(g)).toEqual(sorted(VIEW));
		expect(keys(fx.view.body.group)).toEqual(sorted(VIEW));
		expect(keys(fx.edit.body.group)).toEqual(sorted(VIEW));
		expect(keys(fx.join.body)).toEqual(['group', 'joined']);
		expect(keys(fx.join.body.group)).toEqual(sorted(VIEW));
		expect(keys(fx.join_check.body.group)).toEqual(['description', 'id', 'name']);
		expect(fx.view.body.group.admins.every((a) => keys(a).join() === 'id,name')).toBe(true);
	});
	it('members and requests', () => {
		for (const m of fx.members.body.members) expect(keys(m)).toEqual(sorted(MEMBER));
		expect(keys(fx.add_member.body.member)).toEqual(sorted(MEMBER));
		expect(keys(fx.admin_set_member.body.member)).toEqual(sorted(MEMBER));
		expect(fx.members.body.members.some((m) => m.status === 'pending' && m.joinedAt === null)).toBe(true);
	});
	it('invites', () => {
		expect(keys(fx.create_invite.body)).toEqual(sorted(INVITE_CREATED));
		expect(fx.create_invite.body.invite.group).toEqual({ id: 3, name: 'Class 3B' });
		expect(fx.create_invite.body.registerPath).toBeNull();
		expect(fx.invites.body.invites[0].group).not.toBeNull();
	});
	it('the server administrator', () => {
		expect(keys(fx.admin_create.body.group)).toEqual(sorted(ADMIN_GROUP));
		for (const g of fx.admin_list.body.groups) expect(keys(g)).toEqual(sorted(ADMIN_GROUP));
		expect(keys(fx.admin_get.body)).toEqual(['group', 'members']);
		for (const g of fx.admin_user_groups.body.groups) expect(keys(g)).toEqual(sorted(USER_GROUP));
	});
	it('the error codes have catalogue text', async () => {
		const { API_ERROR_KEYS } = await import('./apiErrors');
		for (const c of [
			fx.leave_locked,
			fx.leave_last_group_admin,
			fx.admin_name_taken,
			fx.invite_must_expire,
			fx.join_invalid
		]) {
			expect(API_ERROR_KEYS[c.body.error]).toBeTruthy();
		}
	});
});
