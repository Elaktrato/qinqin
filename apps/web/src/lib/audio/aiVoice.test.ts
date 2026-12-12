import { describe, expect, it } from 'vitest';
import fixture from '../../../../../docs/contracts/audio/ai-voice.json';
import {
	AI_VOICE_COOLDOWN_MS,
	AI_VOICE_KEY,
	AI_VOICE_SPEEDS,
	DEFAULT_AI_SPEED,
	aiVoicePatch,
	readAiVoice,
	voiceOrder,
	type OrderInput
} from './aiVoice';

const f = fixture as unknown as {
	rule: string;
	limits: { cooldownMs: number; maxTextRunes: number };
	order: { cases: { name: string; input: OrderInput; expect: string[] }[] };
	settings: {
		key: string;
		speeds: number[];
		defaultSpeed: number;
		parse: { name: string; settings: Record<string, unknown> | null; expect: Record<string, unknown> }[];
		patch: { change: Record<string, unknown>; expect: Record<string, unknown> }[];
	};
};

describe('docs/contracts/audio/ai-voice.json', () => {
	it('names the rule, the key, the speeds and the cool-down', () => {
		expect(f.rule).toBe('audio/ai-voice');
		expect(f.settings.key).toBe(AI_VOICE_KEY);
		expect(f.settings.speeds).toEqual([...AI_VOICE_SPEEDS]);
		expect(f.settings.defaultSpeed).toBe(DEFAULT_AI_SPEED);
		expect(f.limits.cooldownMs).toBe(AI_VOICE_COOLDOWN_MS);
	});

	describe('order', () => {
		for (const c of f.order.cases) it(c.name, () => expect(voiceOrder(c.input)).toEqual(c.expect));
	});

	describe('settings parse', () => {
		for (const c of f.settings.parse) {
			it(c.name, () => {
				const s = readAiVoice(c.settings);
				expect({ ...s, on: s.enabled && s.provider !== '' }).toEqual(c.expect);
			});
		}
	});

	describe('settings patch', () => {
		for (const c of f.settings.patch)
			it(JSON.stringify(c.change), () => expect(aiVoicePatch(c.change)).toEqual(c.expect));
	});

	it('reads an over-long id as none', () => {
		expect(readAiVoice({ aiVoice: { provider: 'x'.repeat(201) } }).provider).toBe('');
	});
});
