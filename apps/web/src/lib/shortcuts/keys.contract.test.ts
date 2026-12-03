// docs/contracts/shortcuts/shortcuts.json: the written form of a key, a key press to its written form, and the
// reserved keys (#306).
import { describe, expect, it } from 'vitest';
import fixture from '../../../../../docs/contracts/shortcuts/shortcuts.json';
import { NAMED, isKeyText, isReserved, keyOfEvent } from './keys';
import { eventOf, type FixtureEvent } from './testing/events';

describe('shortcuts/shortcuts.json keys', () => {
	it('names the same named keys', () => {
		expect([...NAMED]).toEqual(fixture.named);
	});

	it.each(fixture.parse.map((c) => [c.name, c] as const))('parse: %s', (_name, c) => {
		expect(isKeyText(c.text)).toBe(c.valid);
	});

	it.each(fixture.fromEvent.map((c) => [c.name, c] as const))('fromEvent: %s', (_name, c) => {
		expect(keyOfEvent(eventOf(c.event as FixtureEvent))).toBe(c.key);
	});

	it.each(fixture.reservedCases.map((c) => [c.name, c] as const))('reserved: %s', (_name, c) => {
		expect(isReserved(c.key)).toBe(c.reserved);
	});

	it('every reserved name and key is a valid written form', () => {
		for (const name of fixture.reserved.names) expect(isKeyText(name), name).toBe(true);
		for (const key of fixture.reserved.keys) {
			expect(isKeyText(key), key).toBe(true);
			expect(isReserved(key), key).toBe(true);
		}
	});
});
