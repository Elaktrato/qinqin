// The frame's one layout switch (#99): the number, the layout's CSS and onLeavePhoneFrame.
import { describe, expect, it, vi } from 'vitest';
import {
	PHONE_MAX_WIDTH,
	PHONE_MEDIA_QUERY,
	FRAME_PHONE_BREAKPOINT,
	followPhoneFrame,
	onLeavePhoneFrame
} from './breakpoint';
import phoneBar from './PhoneBar.svelte?raw';
import breakpointSource from './breakpoint.ts?raw';
import layout from '../../routes/+layout.svelte?raw';

describe('the phone breakpoint', () => {
	it('followPhoneFrame reports the frame now and on every change, and unsubscribes', () => {
		let listener: ((e: { matches: boolean }) => void) | null = null;
		const remove = vi.fn();
		vi.stubGlobal(
			'matchMedia',
			vi.fn(() => ({
				matches: true,
				addEventListener: (_: string, fn: typeof listener) => (listener = fn),
				removeEventListener: remove
			}))
		);
		try {
			const seen: boolean[] = [];
			const stop = followPhoneFrame((phone) => seen.push(phone));
			listener!({ matches: false });
			listener!({ matches: true });
			expect(seen).toEqual([true, false, true]);
			stop();
			expect(remove).toHaveBeenCalledWith('change', listener);
			vi.stubGlobal('matchMedia', undefined);
			expect(() => followPhoneFrame(() => {})()).not.toThrow();
		} finally {
			vi.unstubAllGlobals();
		}
	});

	it('is 720px: phone below, desktop at and above', () => {
		expect(FRAME_PHONE_BREAKPOINT).toBe(720);
		expect(PHONE_MAX_WIDTH).toBe(719.98);
		expect(PHONE_MEDIA_QUERY).toBe('(max-width: 719.98px)');
	});

	it('is the width the layout switches the bars at', () => {
		expect(layout).toContain(`@media ${PHONE_MEDIA_QUERY}`);
	});

	it('onLeavePhoneFrame runs only when the query stops matching, and unsubscribes', () => {
		let listener: ((e: { matches: boolean }) => void) | null = null;
		const remove = vi.fn();
		vi.stubGlobal(
			'matchMedia',
			vi.fn(() => ({
				addEventListener: (_: string, fn: typeof listener) => (listener = fn),
				removeEventListener: remove
			}))
		);
		try {
			const run = vi.fn();
			const stop = onLeavePhoneFrame(run);
			listener!({ matches: true });
			expect(run).not.toHaveBeenCalled();
			listener!({ matches: false });
			expect(run).toHaveBeenCalledTimes(1);
			stop();
			expect(remove).toHaveBeenCalledWith('change', listener);
			vi.stubGlobal('matchMedia', undefined);
			expect(() => onLeavePhoneFrame(run)()).not.toThrow();
		} finally {
			vi.unstubAllGlobals();
		}
	});

	it('the users the comment names really use it', () => {
		expect(breakpointSource).toContain('PhoneBar closes its drawer through');
		expect(phoneBar).toMatch(/import \{ onLeavePhoneFrame \} from '\.\/breakpoint'/);
	});
});
