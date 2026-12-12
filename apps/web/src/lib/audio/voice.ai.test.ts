import { describe, expect, it, vi } from 'vitest';
import { aiVoiceSource, withFallback, type SpeakEnd, type VoiceSource } from './voice';
import type { Player } from './player';

// The AI voice as a voice source and the fallback to the device voice (#301, read aloud).

const tick = () => new Promise((r) => setTimeout(r, 0));

function fakeAi(over: Partial<{ usable: boolean; clip: (text: string) => Promise<string>; speed: number }> = {}) {
	return {
		usable: vi.fn(() => over.usable ?? true),
		clip: vi.fn(over.clip ?? ((text: string) => Promise.resolve(`blob:${text}`))),
		failed: vi.fn(),
		speed: over.speed ?? 1
	};
}

function fakePlayer(
	result: Promise<boolean> | (() => Promise<boolean>) = Promise.resolve(true)
): Player & { play: ReturnType<typeof vi.fn>; stop: ReturnType<typeof vi.fn> } {
	return {
		playing: false,
		play: vi.fn(() => (typeof result === 'function' ? result() : result)),
		speak: vi.fn(() => true),
		stop: vi.fn()
	} as never;
}

function fakeDevice(
	end: SpeakEnd = 'ended',
	check: 'ok' | 'missing' = 'ok'
): VoiceSource & { speak: ReturnType<typeof vi.fn>; stop: ReturnType<typeof vi.fn> } {
	return {
		id: 'device',
		canOpenSettings: true,
		openSettings: vi.fn(async () => undefined),
		check: vi.fn(async () => check),
		speak: vi.fn(async () => end),
		stop: vi.fn()
	} as never;
}

describe('aiVoiceSource', () => {
	it('plays the clip at the read-aloud speed × the AI speed and says it ended', async () => {
		const ai = fakeAi({ speed: 0.75 });
		const player = fakePlayer();
		const v = aiVoiceSource(ai, player);
		expect(await v.check('zh')).toBe('ok');
		expect(await v.speak('你好。', 'zh', 0.8)).toBe('ended');
		expect(player.play).toHaveBeenCalledWith([expect.objectContaining({ url: 'blob:你好。' })], 0.8 * 0.75);
	});

	it('another sound on the player interrupts it', async () => {
		const v = aiVoiceSource(fakeAi(), fakePlayer(Promise.resolve(false)));
		expect(await v.speak('你好。', 'zh', 1)).toBe('interrupted');
	});

	it('a clip it cannot get fails and cools the AI voice down', async () => {
		const ai = fakeAi({ clip: () => Promise.reject(new Error('429')) });
		const v = aiVoiceSource(ai, fakePlayer());
		expect(await v.speak('你好。', 'zh', 1)).toBe('failed');
		// Read aloud hands a failed sentence to the device voice whatever the fallback setting.
		expect(ai.failed).toHaveBeenCalledWith(expect.any(Error), true);
	});

	it('is missing when the AI voice cannot be used (off, offline, cooling down)', async () => {
		const ai = fakeAi({ usable: false });
		const player = fakePlayer();
		const v = aiVoiceSource(ai, player);
		expect(await v.check('zh')).toBe('missing');
		expect(await v.speak('你好。', 'zh', 1)).toBe('failed');
		expect(ai.clip).not.toHaveBeenCalled();
		expect(ai.failed).not.toHaveBeenCalled();
	});

	it('prepare queues the next clip behind the current one: one request at a time', async () => {
		const order: string[] = [];
		const waiting: (() => void)[] = [];
		const ai = fakeAi({
			clip: (text) =>
				new Promise<string>((resolve) => {
					order.push(`start ${text}`);
					waiting.push(() => {
						order.push(`done ${text}`);
						resolve(`blob:${text}`);
					});
				})
		});
		const v = aiVoiceSource(ai, fakePlayer());
		const first = v.speak('一。', 'zh', 1);
		v.prepare?.('二。', 'zh');
		await tick();
		expect(order).toEqual(['start 一。']);
		waiting.shift()!();
		await first;
		await tick();
		expect(order).toEqual(['start 一。', 'done 一。', 'start 二。']);
	});

	it('stop stops the player only while it speaks', async () => {
		let release: (v: boolean) => void = () => undefined;
		const player = fakePlayer(() => new Promise<boolean>((r) => (release = r)));
		const v = aiVoiceSource(fakeAi(), player);
		v.stop();
		expect(player.stop).not.toHaveBeenCalled();
		const spoken = v.speak('你好。', 'zh', 1);
		await tick();
		v.stop();
		expect(player.stop).toHaveBeenCalledOnce();
		release(false);
		expect(await spoken).toBe('interrupted');
	});
});

describe('withFallback', () => {
	it('the AI voice speaks; the device voice only takes a failed sentence', async () => {
		const ai = aiVoiceSource(fakeAi(), fakePlayer());
		const device = fakeDevice();
		const v = withFallback(ai, device);
		expect(v.id).toBe('ai');
		expect(await v.speak('一。', 'zh', 1)).toBe('ended');
		expect(device.speak).not.toHaveBeenCalled();

		const broken = withFallback(
			aiVoiceSource(fakeAi({ clip: () => Promise.reject(new Error('x')) }), fakePlayer()),
			device
		);
		expect(await broken.speak('二。', 'zh', 0.9)).toBe('ended');
		expect(device.speak).toHaveBeenCalledWith('二。', 'zh', 0.9);
	});

	it('checks pass with either voice; the settings are the device voice’s', async () => {
		const off = aiVoiceSource(fakeAi({ usable: false }), fakePlayer());
		expect(await withFallback(off, fakeDevice('ended', 'ok')).check('zh')).toBe('ok');
		expect(await withFallback(off, fakeDevice('ended', 'missing')).check('zh')).toBe('missing');
		const on = withFallback(aiVoiceSource(fakeAi(), fakePlayer()), fakeDevice('ended', 'missing'));
		expect(await on.check('zh')).toBe('ok');
		expect(on.canOpenSettings).toBe(true);
	});

	it('a stop while the AI voice fails does not start the device voice', async () => {
		let fail: (e: Error) => void = () => undefined;
		const ai = aiVoiceSource(
			fakeAi({ clip: () => new Promise<string>((_, reject) => (fail = reject)) }),
			fakePlayer()
		);
		const device = fakeDevice();
		const v = withFallback(ai, device);
		const spoken = v.speak('一。', 'zh', 1);
		await tick();
		v.stop();
		fail(new Error('late'));
		expect(await spoken).toBe('interrupted');
		expect(device.speak).not.toHaveBeenCalled();
	});
});
