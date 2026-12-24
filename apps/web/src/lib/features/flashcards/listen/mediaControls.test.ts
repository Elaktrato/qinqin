import { afterEach, describe, expect, it, vi } from 'vitest';
import { bindMediaControls } from './mediaControls';

function fakeNavigator() {
	const handlers = new Map<string, (() => void) | null>();
	const mediaSession = {
		metadata: null as unknown,
		playbackState: 'none',
		setActionHandler: (action: string, handler: (() => void) | null) => void handlers.set(action, handler)
	};
	return { nav: { mediaSession } as unknown as Navigator, handlers, mediaSession };
}

describe('bindMediaControls', () => {
	afterEach(() => {
		vi.unstubAllGlobals();
	});

	it('drives the target from the lock-screen actions and releases them', () => {
		vi.stubGlobal(
			'MediaMetadata',
			class {
				constructor(readonly init: { title: string; album: string }) {}
			}
		);
		const { nav, handlers, mediaSession } = fakeNavigator();
		const target = { play: vi.fn(), pause: vi.fn(), next: vi.fn(), previous: vi.fn() };
		const controls = bindMediaControls(target, nav);
		handlers.get('play')?.();
		handlers.get('pause')?.();
		handlers.get('stop')?.();
		handlers.get('nexttrack')?.();
		handlers.get('previoustrack')?.();
		expect(target.play).toHaveBeenCalledTimes(1);
		expect(target.pause).toHaveBeenCalledTimes(2);
		expect(target.next).toHaveBeenCalledTimes(1);
		expect(target.previous).toHaveBeenCalledTimes(1);

		controls.show('猫', 'Listen hands-free', true);
		expect(mediaSession.metadata).toEqual({ init: { title: '猫', album: 'Listen hands-free' } });
		expect(mediaSession.playbackState).toBe('playing');

		controls.release();
		expect([...handlers.values()].every((h) => h === null)).toBe(true);
		expect(mediaSession.metadata).toBeNull();
		expect(mediaSession.playbackState).toBe('none');
	});

	it('does nothing where the browser has no media session', () => {
		const controls = bindMediaControls({ play() {}, pause() {}, next() {}, previous() {} }, {} as Navigator);
		expect(() => {
			controls.show('x', 'y', false);
			controls.release();
		}).not.toThrow();
	});
});
