import { readFileSync } from 'node:fs';
import { describe, expect, it } from 'vitest';
import { typeLabel } from './labels';

// Every question type the pack build accepts (scripts/build-exam-pack.mjs TYPES, kept equal to the Go list) has a
// label, so a report never shows a raw type id.
const script = readFileSync(new URL('../../../../../../../scripts/build-exam-pack.mjs', import.meta.url), 'utf8');
const types = script.slice(script.indexOf('export const TYPES'));
const ids = [...types.slice(0, types.indexOf('];')).matchAll(/\{ id: '([a-z-]+)'/g)].map((m) => m[1]);

describe('typeLabel', () => {
	it('names every question type of the pack build', () => {
		expect(ids.length).toBeGreaterThan(15);
		expect(ids.filter((id) => typeLabel(id) === id)).toEqual([]);
	});
});
