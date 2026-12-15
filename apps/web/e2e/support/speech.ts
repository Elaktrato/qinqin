// The natural voice in the browser specs (plan 2026-12-09-kokoro-speech-pack.md, task F3): a server with the fake
// speech engine and the fake speech pack, a deterministic stand-in recorder for Say it, and what the page played.
//
// The engine is server/cmd/qinqin-speech-fake (built by the global setup, QINQIN_E2E_SPEECH_FAKE): it speaks the
// sidecar's protocol and answers every synth with a 0.5 s sine of 220 Hz. The pack (speechPack.ts) is seeded with
// `qinqin seed --packs` before the server starts, the offline install path an administrator without internet uses;
// nothing is downloaded and no test-only route or recipe exists in the binary. Only these servers have an engine:
// every other server of the suite reads the engine as missing, as a build without WITH_SPEECH=1 does.

import { mkdirSync, mkdtempSync } from 'node:fs';
import { join } from 'node:path';
import type { Page, Request, WorkerInfo } from '@playwright/test';
import { startServer, type RunningServer } from './server';
import { writeFakeSpeechPack } from './speechPack';

export { FAKE_SPEECH_ATTRIBUTION, FAKE_SPEECH_LICENCE, FAKE_SPEECH_PACK_ID } from './speechPack';

/** The fake engine's clip length (api.json: "seconds 0.5 is the fake engine's sine"). */
export const FAKE_CLIP_SECONDS = 0.5;

/** A server called `name` with the fake speech engine and the fake Japanese speech pack installed. */
export async function startSpeechServer(workerInfo: WorkerInfo, name: string): Promise<RunningServer> {
	const engine = process.env.QINQIN_E2E_SPEECH_FAKE;
	if (!engine) throw new Error('QINQIN_E2E_SPEECH_FAKE unset: run through the e2e config (global setup)');
	mkdirSync(workerInfo.project.outputDir, { recursive: true });
	const seed = mkdtempSync(join(workerInfo.project.outputDir, 'speech-packs-'));
	writeFakeSpeechPack(seed);
	return startServer(workerInfo.project.outputDir, name, { seed, env: { QINQIN_SPEECH_ENGINE: engine } });
}

/**
 * A stand-in microphone and recorder: getUserMedia answers a tone, and MediaRecorder is replaced by one whose take is
 * always the same WAV (0.1 s of silence, 0.6 s of a tone falling from 240 to 180 Hz, 0.1 s of silence, 16 kHz), so a
 * take and the waves drawn from it are the same on every run. The browser's real decoder and the pitch worker read it.
 */
export async function fakeRecorder(page: Page): Promise<void> {
	await page.addInitScript(() => {
		const rate = 16000;
		const wav = (): Blob => {
			const n = Math.round(rate * 0.8);
			const pcm = new Int16Array(n);
			let phase = 0;
			for (let i = 0; i < n; i++) {
				const t = i / rate;
				if (t < 0.1 || t >= 0.7) continue;
				const f = 240 - (60 * (t - 0.1)) / 0.6;
				phase += (2 * Math.PI * f) / rate;
				pcm[i] = Math.round(0.5 * 32767 * Math.sin(phase));
			}
			const head = new DataView(new ArrayBuffer(44));
			const text = (at: number, s: string) => [...s].forEach((c, k) => head.setUint8(at + k, c.charCodeAt(0)));
			text(0, 'RIFF');
			head.setUint32(4, 36 + n * 2, true);
			text(8, 'WAVE');
			text(12, 'fmt ');
			head.setUint32(16, 16, true);
			head.setUint16(20, 1, true);
			head.setUint16(22, 1, true);
			head.setUint32(24, rate, true);
			head.setUint32(28, rate * 2, true);
			head.setUint16(32, 2, true);
			head.setUint16(34, 16, true);
			text(36, 'data');
			head.setUint32(40, n * 2, true);
			return new Blob([head.buffer, pcm.buffer], { type: 'audio/wav' });
		};
		class StandInRecorder {
			state: 'inactive' | 'recording' | 'paused' = 'inactive';
			readonly mimeType = 'audio/wav';
			ondataavailable: ((e: { data: Blob }) => void) | null = null;
			onstop: (() => void) | null = null;
			static isTypeSupported(type: string): boolean {
				return type === 'audio/wav';
			}
			start(): void {
				this.state = 'recording';
			}
			stop(): void {
				if (this.state === 'inactive') return;
				this.state = 'inactive';
				void Promise.resolve().then(() => {
					this.ondataavailable?.({ data: wav() });
					this.onstop?.();
				});
			}
		}
		const media = {
			async getUserMedia() {
				const ctx = new AudioContext();
				const out = ctx.createMediaStreamDestination();
				ctx.createOscillator().connect(out);
				return out.stream;
			}
		};
		Object.defineProperty(navigator, 'mediaDevices', { value: media, configurable: true });
		Object.defineProperty(window, 'MediaRecorder', { value: StandInRecorder, configurable: true });
	});
}

/** One play() of an audio element: its source, and whether it played to the end. */
export interface Played {
	src: string;
	ended: boolean;
}

/** Records every play() of an audio element in the page (`window.__played`): the source and its `ended` event. */
export async function watchAudio(page: Page): Promise<void> {
	await page.addInitScript(() => {
		const played: { src: string; ended: boolean }[] = [];
		(window as unknown as { __played: typeof played }).__played = played;
		const play = HTMLMediaElement.prototype.play;
		HTMLMediaElement.prototype.play = function (this: HTMLMediaElement) {
			const entry = { src: this.currentSrc || this.src, ended: false };
			played.push(entry);
			this.addEventListener('ended', () => (entry.ended = true), { once: true });
			return play.call(this);
		};
	});
}

/** What the page played so far. */
export function played(page: Page): Promise<Played[]> {
	return page.evaluate(() => (window as unknown as { __played: Played[] }).__played);
}

/** The page's natural-voice requests from now on: each POST /api/speech (its body) and each clip it fetched. */
export interface SpeechTraffic {
	posts: Record<string, unknown>[];
	clips: string[];
}

export function watchSpeech(page: Page): SpeechTraffic {
	const traffic: SpeechTraffic = { posts: [], clips: [] };
	page.on('request', (r: Request) => {
		const path = new URL(r.url()).pathname;
		if (r.method() === 'POST' && path === '/api/speech')
			traffic.posts.push((r.postDataJSON() ?? {}) as Record<string, unknown>);
		if (r.method() === 'GET' && /^\/api\/speech\/clips\/[0-9a-f]{64}\.wav$/.test(path)) traffic.clips.push(path);
	});
	return traffic;
}
