// docs/contracts/shortcuts/shortcuts.json: the registry, matching, the row `shortcuts`, resolving it and
// refusing a remap (#306).
import { describe, expect, it } from 'vitest';
import fixture from '../../../../../docs/contracts/shortcuts/shortcuts.json';
import families from '../../../../../docs/contracts/keyed/families.json';
import { ROW_FAMILIES } from '#lib/sync/keyed.ts';
import { SCOPES, SHORTCUTS, concurrent } from './registry';
import { SHORTCUTS_KEY, checkRemap, matchShortcut, resolveBindings, writeReset } from './bindings';
import { eventOf, type FixtureEvent } from './testing/events';

describe('shortcuts/shortcuts.json registry', () => {
	it('the web registry is the fixture', () => {
		expect(
			SHORTCUTS.map((s) => ({
				id: s.id,
				scope: s.scope,
				keys: [...s.keys],
				...(s.field ? { field: s.field } : {}),
				...(s.fixed ? { fixed: true } : {}),
				...(s.hold ? { hold: true } : {})
			}))
		).toEqual(fixture.shortcuts);
		expect(SCOPES.map((s) => ({ id: s.id, with: [...s.with] }))).toEqual(fixture.scopes);
	});

	it('scopes active together are listed both ways; global is with every scope', () => {
		for (const a of SCOPES) {
			for (const b of a.with) expect(SCOPES.find((s) => s.id === b)?.with, `${a.id} ↔ ${b}`).toContain(a.id);
			if (a.id !== 'global') expect(concurrent('global', a.id)).toBe(true);
		}
	});

	it('no two default keys clash in scopes active together', () => {
		const resolved = resolveBindings(null);
		for (const a of SHORTCUTS) {
			expect(resolved[a.id], a.id).toEqual([...a.keys]);
			for (const b of SHORTCUTS) {
				if (a.id >= b.id || !concurrent(a.scope, b.scope)) continue;
				const shared = a.keys.filter((k) => b.keys.includes(k));
				expect(shared, `${a.id} and ${b.id}`).toEqual([]);
			}
		}
	});

	it('every label is interface text', () => {
		for (const s of SHORTCUTS) expect(s.label().length, s.id).toBeGreaterThan(0);
		for (const s of SCOPES) expect(s.label().length, s.id).toBeGreaterThan(0);
	});

	it('the row is a user-global keyed family', () => {
		expect(fixture.key).toBe(SHORTCUTS_KEY);
		expect(ROW_FAMILIES).toContainEqual({ key: SHORTCUTS_KEY, prefix: false, scope: fixture.scope });
		expect(families.families).toContainEqual({
			key: SHORTCUTS_KEY,
			prefix: false,
			scope: 'user-global',
			contract: 'shortcuts/'
		});
		expect(resolveBindings(fixture.row)['study.grade.1']).toEqual(['J']);
		expect(resolveBindings(fixture.row)['reader.bookmark']).toEqual(['M']);
	});
});

describe('shortcuts/shortcuts.json match', () => {
	it.each(fixture.match.map((c) => [c.name, c] as const))('%s', (_name, c) => {
		const row = 'row' in c ? c.row : null;
		const bindings = resolveBindings(row);
		const event = eventOf(c.event as FixtureEvent, 'inField' in c && c.inField === true);
		expect(matchShortcut(bindings, c.id, event)).toBe(c.match);
	});
});

describe('shortcuts/shortcuts.json resolve', () => {
	it.each(fixture.resolve.map((c) => [c.name, c] as const))('%s', (_name, c) => {
		const got = resolveBindings(c.row);
		for (const [id, keys] of Object.entries(c.keys)) expect(got[id], id).toEqual(keys);
	});
});

describe('shortcuts/shortcuts.json remap', () => {
	it.each(fixture.remap.map((c) => [c.name, c] as const))('%s', (_name, c) => {
		const got = checkRemap(c.row, c.id, c.key);
		if (c.accept) {
			expect(got).toEqual({ ok: true, write: c.write });
		} else {
			expect(got).toEqual({ ok: false, reason: c.reason, ...('other' in c ? { other: c.other } : {}) });
		}
	});
});

describe('shortcuts/shortcuts.json reset', () => {
	it.each(fixture.reset.map((c) => [c.name, c] as const))('%s', (_name, c) => {
		expect(writeReset(c.row, c.id)).toEqual(c.write);
	});
});
