import { describe, expect, it } from 'vitest';
import fixture from '../../../../../docs/contracts/uploads/intake.json';
import { API_ERROR_KEYS } from './apiErrors';
import { MAX_PACK_UPLOAD } from './packs';
import { MAX_UPLOAD_BYTES } from '#lib/features/journal/photoFlow.ts';
import { IMPORT_MAX_BYTES } from '#lib/features/reader/textImport.ts';
import { MAX_THEME_FILE } from './ownThemes';
import { ANKI_MAX_BYTES } from './ankiImport';

// docs/contracts/uploads/intake.json (#324): the caps the client checks before it sends a file are the server's,
// and every answer of the shared intake has a catalogue text.

const rule = (name: string) => {
	const r = fixture.rules.find((x) => x.name === name);
	if (!r) throw new Error(`no rule ${name}`);
	return r;
};

describe('docs/contracts/uploads/intake.json', () => {
	it('is version 1 of uploads/intake', () => {
		expect(fixture.version).toBe(1);
		expect(fixture.rule).toBe('uploads/intake');
	});

	it('gives the client-side caps', () => {
		expect(MAX_PACK_UPLOAD).toBe(rule('pack').maxBytes);
		expect(MAX_UPLOAD_BYTES).toBe(rule('photo').maxBytes);
		expect(IMPORT_MAX_BYTES).toBe(rule('text').maxBytes);
		expect(MAX_THEME_FILE).toBe(rule('theme').maxBytes);
		expect(ANKI_MAX_BYTES).toBe(rule('anki').maxBytes);
	});

	it('has a catalogue text for every answer', () => {
		const codes = new Set<string>([fixture.shared.timeout.code, fixture.shared.malformed.code]);
		for (const r of fixture.rules) {
			codes.add(r.tooLarge.code);
			codes.add(r.badType.code);
		}
		for (const code of codes) expect(API_ERROR_KEYS[code], code).toBeDefined();
		expect(API_ERROR_KEYS.upload_timeout).toBe('apiError.uploadTimeout');
	});
});
