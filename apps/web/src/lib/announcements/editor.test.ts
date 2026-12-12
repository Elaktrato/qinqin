import { describe, expect, it } from 'vitest';
import fx from '../../../../../docs/contracts/announcements/announcements.json';
import type { Announcement } from '#lib/api/announcements.ts';
import { emptyForm, formOf, formProblem, fromLocalInput, inputOf, toLocalInput } from './editor';

describe('the announcement editor', () => {
	it('round-trips local times to UTC', () => {
		const iso = '2026-12-02T09:30:00Z';
		expect(fromLocalInput(toLocalInput(iso))).toBe(iso);
		expect(fromLocalInput('')).toBe('');
		expect(toLocalInput(null)).toBe('');
	});
	it('a group sends no audience and no email', () => {
		const f = { ...emptyForm('en'), title: ' Homework ', body: 'Page 12', email: true, audience: 'all' as const };
		const out = inputOf(f, 'group', false);
		expect(out).toEqual({ severity: 'info', lang: 'en', title: 'Homework', body: 'Page 12', translations: [] });
	});
	it('the server sends the audience; editing sends a removed end', () => {
		const f = { ...emptyForm('en'), title: 't', body: 'b', audience: 'groups' as const, groupIds: [3] };
		expect(inputOf(f, 'server', true)).toMatchObject({
			audience: 'groups',
			groupIds: [3],
			email: false,
			endsAt: ''
		});
		expect(inputOf({ ...f, audience: 'all' }, 'server', false).groupIds).toEqual([]);
	});
	it('fills from a stored announcement', () => {
		const f = formOf(fx.group_create.body.announcement as Announcement);
		expect(f.groupIds).toEqual([3]);
		expect(f.translations[0].lang).toBe('de');
		expect(formProblem(f)).toBeNull();
	});
	it('names the first problem', () => {
		const ok = { ...emptyForm('en'), title: 't', body: 'b' };
		expect(formProblem(emptyForm('en'))).toBe('announcements.editor.problem.text');
		expect(formProblem({ ...ok, audience: 'groups' })).toBe('announcements.editor.problem.groups');
		expect(formProblem({ ...ok, startsAt: '2026-12-02T10:00', endsAt: '2026-12-02T09:00' })).toBe(
			'announcements.editor.problem.end'
		);
		expect(formProblem({ ...ok, translations: [{ lang: 'en', title: 'x', body: 'y' }] })).toBe(
			'announcements.editor.problem.languages'
		);
		expect(formProblem({ ...ok, translations: [{ lang: 'de', title: '', body: 'y' }] })).toBe(
			'announcements.editor.problem.text'
		);
	});
});
