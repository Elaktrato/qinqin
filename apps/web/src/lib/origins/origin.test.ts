import { describe, expect, it } from 'vitest';
import fixture from '../../../../../docs/contracts/origins/origins.json';
import { decodeOrigin, ORIGIN_KINDS, ORIGIN_LIMITS, ORIGIN_ROLES, originPageUrl } from './origin';

// Contract 74 (docs/contracts/origins/origins.json): the character-origin record.
describe('origins/record', () => {
	it('uses the contract kinds, roles and limits', () => {
		expect([...ORIGIN_KINDS]).toEqual(fixture.kinds);
		expect([...ORIGIN_ROLES]).toEqual(fixture.roles);
		expect(ORIGIN_LIMITS.textBytes).toBe(fixture.limits.textBytes);
		expect(ORIGIN_LIMITS.glossBytes).toBe(fixture.limits.glossBytes);
		expect(ORIGIN_LIMITS.components).toBe(fixture.limits.components);
	});

	for (const r of fixture.records) {
		it(`decodes ${r.char}`, () => {
			expect(decodeOrigin(r)).toEqual(r);
		});
	}

	for (const c of fixture.invalid) {
		it(`refuses: ${c.why}`, () => {
			let raw: unknown;
			try {
				raw = JSON.parse(c.line);
			} catch {
				return; // not JSON: a client never gets it decoded
			}
			if ('strictOnly' in c && c.strictOnly) {
				expect(decodeOrigin(raw)).not.toBeNull();
			} else {
				expect(decodeOrigin(raw)).toBeNull();
			}
		});
	}

	it('measures the text cap in UTF-8 bytes', () => {
		const at = { char: '日', kind: 'other', text: 'é'.repeat(fixture.limits.textBytes / 2) };
		expect(decodeOrigin(at)).not.toBeNull();
		expect(decodeOrigin({ ...at, text: at.text + 'é' })).toBeNull();
	});

	it('builds the Wiktionary page link', () => {
		for (const p of fixture.pages) expect(originPageUrl(p.char, p.section)).toBe(p.url);
	});
});
