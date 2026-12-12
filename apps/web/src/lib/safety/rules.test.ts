import { describe, expect, it } from 'vitest';
import rules from '../../../../../docs/contracts/safety/rules.json';
import {
	ACTIONS,
	CONTENT_ONLY_ACTIONS,
	GROUP_ADMIN_ACTIONS,
	MESSAGE_MAX,
	NOTE_MAX,
	REASONS,
	actionsFor,
	textProblem
} from './rules';

describe('the lists follow docs/contracts/safety/rules.json', () => {
	it('reasons, actions and limits', () => {
		expect([...REASONS]).toEqual(rules.reasons);
		expect([...ACTIONS]).toEqual(rules.actions);
		expect([...GROUP_ADMIN_ACTIONS]).toEqual(rules.groupAdminActions);
		expect([...CONTENT_ONLY_ACTIONS]).toEqual(rules.contentOnlyActions);
		expect(NOTE_MAX).toBe(rules.limits.note);
		expect(MESSAGE_MAX).toBe(rules.limits.message);
	});
	it('kinds: user, then content kinds from the reserved list (deck and deckComment among them)', () => {
		expect(rules.kinds[0]).toBe('user');
		for (const kind of rules.kinds.slice(1)) expect(rules.reservedKinds).toContain(kind);
		expect(rules.kinds).toEqual(expect.arrayContaining(['deck', 'deckComment']));
	});
});

describe('actionsFor', () => {
	const person = { target: { kind: 'user', id: 4 }, status: 'open' as const, hidden: false, hiddenHere: false };
	const deck = { target: { kind: 'deck', id: 9 }, status: 'open' as const, hidden: false, hiddenHere: false };
	it('a person: no hiding; suspending only for the server administrator', () => {
		expect(actionsFor({ kind: 'server' }, person)).toEqual(['dismiss', 'warn', 'suspend']);
		expect(actionsFor({ kind: 'group', groupId: 7 }, person)).toEqual(['dismiss', 'warn']);
	});
	it('content: hide, or unhide once hidden', () => {
		expect(actionsFor({ kind: 'group', groupId: 7 }, deck)).toEqual(['dismiss', 'hide', 'warn']);
		expect(actionsFor({ kind: 'server' }, { ...deck, status: 'closed', hidden: true, hiddenHere: true })).toEqual([
			'unhide',
			'warn',
			'suspend'
		]);
	});
	it("a group admin lifts only the group's own hide (#330 review authz-3)", () => {
		const group = { kind: 'group' as const, groupId: 7 };
		expect(actionsFor(group, { ...deck, hidden: true, hiddenHere: true })).toEqual(['dismiss', 'unhide', 'warn']);
		expect(actionsFor(group, { ...deck, hidden: true, hiddenHere: false })).toEqual(['dismiss', 'warn']);
	});
});

describe('textProblem', () => {
	it('accepts line breaks and tabs, refuses other control characters and long text', () => {
		expect(textProblem('Rude.\nTwice.\tReally.', 1000)).toBe('');
		expect(textProblem('a\r\nb', 1000)).toBe('');
		expect(textProblem('bell\u0007', 1000)).toBe('control');
		expect(textProblem('x'.repeat(1001), 1000)).toBe('long');
		expect(textProblem('字'.repeat(1000), 1000)).toBe('');
	});
});
