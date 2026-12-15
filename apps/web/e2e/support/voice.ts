// A stand-in speech synthesis for specs that need a device voice (the test browser has none): one Japanese voice
// (or none), and what it was asked to say, with the rate, in `window.__spoken`.

import type { Page } from '@playwright/test';

export interface Spoken {
	text: string;
	rate: number;
}

export async function fakeVoice(page: Page, withVoice: boolean): Promise<void> {
	await page.addInitScript((voice) => {
		const spoken: { text: string; rate: number }[] = [];
		(window as unknown as { __spoken: typeof spoken }).__spoken = spoken;
		const voices = voice
			? [{ lang: 'ja-JP', name: 'Stand-in', voiceURI: 'stand-in', default: true, localService: true }]
			: [];
		class Utterance {
			text: string;
			voice: unknown = null;
			lang = '';
			rate = 1;
			onend: (() => void) | null = null;
			onerror: (() => void) | null = null;
			constructor(text: string) {
				this.text = text;
			}
		}
		const synth = {
			getVoices: () => voices,
			speak(u: Utterance) {
				spoken.push({ text: u.text, rate: u.rate });
				setTimeout(() => u.onend?.(), 20);
			},
			cancel() {},
			pause() {},
			resume() {},
			speaking: false,
			pending: false,
			paused: false,
			addEventListener() {},
			removeEventListener() {}
		};
		Object.defineProperty(window, 'speechSynthesis', { value: synth, configurable: true });
		Object.defineProperty(window, 'SpeechSynthesisUtterance', { value: Utterance, configurable: true });
	}, withVoice);
}

/** spoken: what the stand-in voice said so far. */
export function spoken(page: Page): Promise<Spoken[]> {
	return page.evaluate(() => (window as unknown as { __spoken: Spoken[] }).__spoken);
}
