import { describe, expect, it } from 'vitest';
import de from '#lib/i18n/messages/de/index.ts';
import ja from '#lib/i18n/messages/ja/index.ts';
import { pressLabel } from './labels';

// A press with Ctrl or Meta has no written form (it is reserved); the refusal names it (#306 review).
describe('pressLabel', () => {
	it('names Ctrl and Meta from the catalogue, joined with +', () => {
		expect(pressLabel({ key: 's', ctrlKey: true }, false)).toBe('Ctrl+S');
		expect(pressLabel({ key: 'z', metaKey: true, altKey: true }, false)).toBe('Meta+Alt+Z');
		expect(pressLabel({ key: 'F5', ctrlKey: true }, false)).toBe('Ctrl+F5');
	});

	it('uses the Apple symbols without +', () => {
		expect(pressLabel({ key: 's', metaKey: true }, true)).toBe('⌘S');
		expect(pressLabel({ key: 's', ctrlKey: true, shiftKey: true }, true)).toBe('⌃⇧S');
	});

	it('the modifier names are interface text (German keyboards print Strg)', () => {
		expect((de as Record<string, string>)['app.shortcuts.key.ctrl']).toBe('Strg');
		expect((ja as Record<string, string>)['app.shortcuts.key.ctrl']).toBe('Ctrl');
		expect((de as Record<string, string>)['app.shortcuts.key.meta']).toBe('Meta');
	});
});
