import { describe, expect, it } from 'vitest';
import { ShortcutStore } from '#lib/shortcuts/store.svelte.ts';
import { videoKeyAction } from './videoKeys';

const store = new ShortcutStore({ loadRow: async () => null, saveRow: async () => {} });
const matches = (id: string, e: Parameters<ShortcutStore['matches']>[1]): boolean => store.matches(id, e);

const press = (key: string, target: unknown = null, more: Record<string, unknown> = {}) => ({
	key,
	code: '',
	altKey: false,
	ctrlKey: false,
	metaKey: false,
	shiftKey: false,
	repeat: false,
	isComposing: false,
	defaultPrevented: false,
	target,
	...more
});

const el = (tagName: string, attrs: Record<string, string> = {}) => ({
	tagName,
	type: attrs.type ?? '',
	isContentEditable: false,
	getAttribute: (name: string) => attrs[name] ?? null
});

describe('the video page’s keys (#554, shortcuts.json scope video)', () => {
	it('each default key is its action', () => {
		const keys: [string, string][] = [
			[' ', 'play'],
			['k', 'play'],
			[',', 'previous'],
			['ArrowLeft', 'previous'],
			['.', 'next'],
			['ArrowRight', 'next'],
			['r', 'replay'],
			['p', 'pauseAfter'],
			['t', 'second'],
			['l', 'loop'],
			['s', 'speed'],
			['f', 'fullScreen']
		];
		for (const [key, action] of keys) expect(videoKeyAction(press(key), matches), key).toBe(action);
	});

	it('a focused control keeps Space and Enter (a button, a switch, a link, a radio); other keys still work', () => {
		expect(videoKeyAction(press(' ', el('BUTTON')), matches)).toBeNull();
		expect(videoKeyAction(press(' ', el('A')), matches)).toBeNull();
		expect(videoKeyAction(press(' ', el('DIV', { role: 'switch' })), matches)).toBeNull();
		expect(videoKeyAction(press('l', el('BUTTON')), matches)).toBe('loop');
		// The video element itself: the page's keys, not the browser's own (it would seek by seconds).
		expect(videoKeyAction(press(' ', el('VIDEO')), matches)).toBe('play');
		expect(videoKeyAction(press('ArrowRight', el('VIDEO')), matches)).toBe('next');
	});

	it('nothing in a text field, with Ctrl, held, or for another key', () => {
		expect(videoKeyAction(press('l', el('INPUT', { type: 'text' })), matches)).toBeNull();
		expect(videoKeyAction(press('l', null, { ctrlKey: true }), matches)).toBeNull();
		expect(videoKeyAction(press('.', null, { repeat: true }), matches)).toBeNull();
		expect(videoKeyAction(press('q'), matches)).toBeNull();
	});
});
