import { describe, expect, it } from 'vitest';
import profileFixture from '../../../../../../docs/contracts/defaults/profile.json';
import precedenceFixture from '../../../../../../docs/contracts/defaults/precedence.json';
import { mergeProfiles, parseProfile, type Profile } from './profile';

// Replays docs/contracts/defaults/profile.json and precedence.json (#314).

describe('parseProfile (profile.json)', () => {
	it('has the fixture', () => expect(profileFixture.cases.length).toBeGreaterThanOrEqual(20));
	for (const c of profileFixture.cases as {
		name: string;
		raw: unknown;
		ok: boolean;
		expect?: unknown;
		error?: string;
	}[]) {
		it(c.name, () => {
			const got = parseProfile(c.raw);
			if (c.ok) expect(got).toEqual({ ok: true, profile: c.expect });
			else expect(got).toEqual({ ok: false, error: c.error });
		});
	}
});

describe('mergeProfiles (precedence.json)', () => {
	for (const c of precedenceFixture.cases as { name: string; profiles: unknown[]; expect: unknown }[]) {
		it(c.name, () => {
			const parsed = c.profiles.map((raw) => {
				const r = parseProfile(raw);
				if (!r.ok) throw new Error(`${c.name}: ${r.error}`);
				return r.profile;
			});
			expect(mergeProfiles(parsed as Profile[])).toEqual(c.expect);
		});
	}
});
