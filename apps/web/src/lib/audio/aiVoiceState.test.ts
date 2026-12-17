import { describe, expect, it, vi } from 'vitest';
import { ApiError } from '../api/client';
import { ClipCache } from '../context/caches';
import { AiVoice } from './aiVoice.svelte';

// The session's AI voice (#301): when it is tried, what it fetches, and the cool-down after a failure.

function setup(settings: Record<string, unknown> | null, over: { online?: boolean; allowed?: boolean } = {}) {
	let now = 1_000;
	let online = over.online ?? true;
	const fetch = vi.fn(async () => new Blob(['RIFF']));
	const notify = vi.fn();
	vi.stubGlobal('URL', Object.assign(URL, { createObjectURL: vi.fn(() => 'blob:clip'), revokeObjectURL: vi.fn() }));
	const voice = new AiVoice({
		settings: () => settings,
		allowed: over.allowed === undefined ? undefined : () => over.allowed === true,
		clips: new ClipCache(),
		online: () => online,
		now: () => now,
		fetch,
		notify
	});
	return {
		voice,
		fetch,
		notify,
		advance: (ms: number) => void (now += ms),
		setOnline: (v: boolean) => void (online = v)
	};
}

const ON = { aiVoice: { enabled: true, provider: 'openai', voice: 'nova', speed: 0.9 } };

describe('AiVoice', () => {
	it('is off by default and with no provider chosen', () => {
		expect(setup(null).voice.on).toBe(false);
		expect(setup({ aiVoice: { enabled: true } }).voice.usable('你好', 'zh')).toBe(false);
	});

	it("stays silent while the learner's AI switch is off, whatever the workspace chose", () => {
		const s = setup(ON, { allowed: false });
		expect(s.voice.on).toBe(false);
		expect(s.voice.usable('你好', 'zh')).toBe(false);
		expect(setup(ON, { allowed: true }).voice.on).toBe(true);
	});

	it('fetches once per text and voice and sends only the text and the choice', async () => {
		const s = setup(ON);
		expect(s.voice.usable('你好', 'zh')).toBe(true);
		expect(s.voice.speed).toBe(0.9);
		expect(await s.voice.clip(' 你好 ', 'zh')).toBe('blob:clip');
		await s.voice.clip('你好', 'zh');
		expect(s.fetch).toHaveBeenCalledTimes(1);
		expect(s.fetch).toHaveBeenCalledWith({
			text: '你好',
			lang: 'zh',
			provider: 'openai',
			model: '',
			voice: 'nova'
		});
	});

	it('refuses an empty or over-long text without asking the server', async () => {
		const s = setup(ON);
		await expect(s.voice.clip('  ', 'zh')).rejects.toThrow();
		await expect(s.voice.clip('好'.repeat(301), 'zh')).rejects.toThrow();
		expect(s.fetch).not.toHaveBeenCalled();
	});

	it('offline it is tried only for a clip already fetched', async () => {
		const s = setup(ON);
		await s.voice.clip('你好', 'zh');
		s.setOnline(false);
		expect(s.voice.usable('你好', 'zh')).toBe(true);
		expect(s.voice.usable('再见', 'zh')).toBe(false);
	});

	it('a failure cools it down for a minute and says so once, with whether the device voice takes over', () => {
		const s = setup(ON);
		s.voice.failed(new Error('x'), true);
		s.voice.failed(new Error('y'), true);
		expect(s.notify).toHaveBeenCalledOnce();
		expect(s.notify).toHaveBeenCalledWith(true);
		expect(s.voice.usable('你好', 'zh')).toBe(false);
		s.advance(59_999);
		expect(s.voice.cooling).toBe(true);
		s.advance(1);
		expect(s.voice.usable('你好', 'zh')).toBe(true);
	});

	it('without the device voice the notice does not promise it', () => {
		const s = setup(ON);
		s.voice.failed(new Error('x'));
		expect(s.notify).toHaveBeenCalledWith(false);
	});

	it('a rate limit cools it down for its Retry-After', () => {
		const s = setup(ON);
		s.voice.failed(new ApiError(429, JSON.stringify({ error: 'rate_limited', message: 'x' }), 600));
		s.advance(599_000);
		expect(s.voice.cooling).toBe(true);
		s.advance(1_000);
		expect(s.voice.cooling).toBe(false);
	});

	it('a used-up AI budget cools it down for ten minutes, not until next month (#342)', () => {
		const s = setup(ON);
		const body = JSON.stringify({
			error: 'budget_exhausted',
			message: 'x',
			scope: 'person',
			resetsAt: '2027-01-01T00:00:00Z'
		});
		s.voice.failed(new ApiError(429, body, 1_300_000));
		s.advance(599_000);
		expect(s.voice.cooling).toBe(true);
		s.advance(1_000);
		expect(s.voice.cooling).toBe(false);
	});
});
