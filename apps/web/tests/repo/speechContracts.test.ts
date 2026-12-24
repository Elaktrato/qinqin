import { createHmac } from 'node:crypto';
import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { describe, expect, it } from 'vitest';
import { spokenTones, type SandhiSyllable } from '#lib/exercises/toneSandhi.ts';
import { tonePadLabels, type Tone } from '#lib/exercises/tones.ts';

// docs/contracts/speech/ (the natural voice, contract 164): every fixture parses, and the values that can be worked
// out from others are worked out again here, so a fixture cannot drift from its own rule before the server, the
// sidecar and the web code that read it exist (plan docs/superpowers/plans/2026-12-09-kokoro-speech-pack.md, A1).
// The owners' own contract tests come with their tasks; this file keeps the fixtures honest in the meantime.

const contracts = resolve(__dirname, '../../../../docs/contracts');
/** A fixture value; the checks below read it member by member. */
type Json = any; // eslint-disable-line @typescript-eslint/no-explicit-any
const read = (rel: string): Json => JSON.parse(readFileSync(resolve(contracts, rel), 'utf8'));

const api = read('speech/api.json');
const order = read('speech/order.json');
const jaG2p = read('speech/ja-g2p.json');
const zhG2p = read('speech/zh-g2p.json');
const kokoro = read('speech/kokoro.json');
const cache = read('speech/cache.json');
const fetchFx = read('speech/fetch.json');
const engine = read('speech/engine.json');
const manifest = read('speech/manifest.json');
const errors: Record<string, { status: number }> = read('auth/errors.json');
const sandhi = read('tones/sandhi.json');
const aiVoice = read('audio/ai-voice.json');
const settings = read('settings/workspace-settings.json');

const HEX64 = /^[0-9a-f]{64}$/;

/** Fixture cases as [name, case] rows for it.each (the name titles the test). */
const byName = (cases: Json[]): [string, Json][] => cases.map((c) => [c.name, c]);

/** Applies a dotted-path change ({"files.0.role": "x"}, null deletes) to a deep copy of base. */
function changed(base: Json, change: Record<string, unknown>): Json {
	const out = structuredClone(base);
	for (const [path, value] of Object.entries(change)) {
		const keys = path.split('.');
		let at = out;
		for (const k of keys.slice(0, -1)) at = at[k];
		const last = keys[keys.length - 1];
		if (value === null) {
			if (Array.isArray(at)) at.splice(Number(last), 1);
			else delete at[last];
		} else at[last] = value;
	}
	return out;
}

describe('speech fixtures parse and name their rule', () => {
	it.each([
		['api', api],
		['order', order],
		['ja-g2p', jaG2p],
		['zh-g2p', zhG2p],
		['kokoro', kokoro],
		['cache', cache],
		['fetch', fetchFx],
		['engine', engine],
		['manifest', manifest]
	])('%s', (name, fx) => {
		expect(fx.version).toBe(1);
		expect(fx.rule).toBe(`speech/${name}`);
	});
});

describe('error codes', () => {
	const used: [string, number][] = [
		...api.speak.invalid.map((c: Json) => [c.error, c.status]),
		...api.clip.invalid.map((c: Json) => [c.error, c.status]),
		...fetchFx.start.cases.filter((c: Json) => c.error).map((c: Json) => [c.error, c.status]),
		...fetchFx.speech.put.filter((c: Json) => c.error).map((c: Json) => [c.error, c.status])
	];
	it.each(used)('%s is in auth/errors.json with status %d', (code, status) => {
		expect(errors[code]?.status).toBe(status);
	});
	it('the speech and fetch codes are catalogued with the plan statuses', () => {
		const want = {
			speech_unavailable: 404,
			speech_no_reading: 422,
			speech_too_long: 413,
			speech_busy: 503,
			speech_failed: 502,
			speech_clip_gone: 404,
			fetch_busy: 409,
			pack_fetch_disabled: 403,
			pack_fetch_failed: 502
		};
		for (const [code, status] of Object.entries(want)) expect(errors[code]?.status, code).toBe(status);
	});
});

describe('api.json', () => {
	it('carries the plan limits', () => {
		const { _doc, ...limits } = api.limits;
		expect(_doc).toBeTypeOf('string');
		expect(limits).toEqual({
			maxTextRunes: 200,
			maxTokens: 400,
			perUserInFlight: 1,
			queue: 16,
			queueWaitMs: 15000,
			synthTimeoutMs: 30000,
			missesPerHour: 120,
			requestsPerHour: 1200,
			cacheCapBytesDefault: 500000000,
			maxBodyBytes: 4096,
			busyRetryAfterSeconds: 5
		});
	});
	it('status answers have exactly the listed keys', () => {
		for (const { answer } of api.status.answers) {
			expect(Object.keys(answer)).toEqual(api.status.keys);
			expect(answer.maxTextRunes).toBe(api.limits.maxTextRunes);
			for (const l of answer.languages) {
				expect(Object.keys(l)).toEqual(api.status.languageKeys);
				expect(Object.keys(l.pack)).toEqual(api.status.packKeys);
				expect(l.voices).toEqual(['female', 'male']);
			}
			if (!answer.enabled) expect(answer.languages).toEqual([]);
		}
	});
	it('valid answers match the clip pattern', () => {
		const clip = new RegExp(api.speak.clipPattern);
		for (const c of api.speak.valid) {
			if (c.answer === null) continue;
			expect(Object.keys(c.answer)).toEqual(api.speak.answerKeys);
			expect(c.answer.clip).toMatch(clip);
		}
		for (const p of api.clip.valid) expect(p).toMatch(clip);
	});
	it('clip paths: only a well-formed key reaches the cache', () => {
		const key = new RegExp(api.clip.keyPattern);
		for (const c of api.clip.invalid) {
			const m = /^\/api\/speech\/clips\/(.*)\.wav$/.exec(c.path);
			const wellFormed = m !== null && key.test(m[1]);
			expect(wellFormed, c.name).toBe(c.error === 'speech_clip_gone');
		}
	});
	it('every speak body names a voice from the two, or is refused', () => {
		for (const c of api.speak.valid) expect(['female', 'male']).toContain(c.body.voice);
	});
});

/** speech/order.json's rule, written out. */
function modelSources(input: Json): { candidates: string[]; wave: string; play: string; sameClip: boolean } {
	const candidates: string[] = [];
	// A recording is the model alone (#519): no other voice is tried for its wave.
	if (input.clip) candidates.push('clip');
	else {
		if (input.ai && input.online && input.text) candidates.push('ai');
		if (input.online && input.text && input.naturalVoice !== 'off' && input.speechLanguages.includes(input.lang))
			candidates.push('natural');
		if (input.deviceAudio && input.text) candidates.push('deviceAudio');
	}
	const wave = candidates.find((s) => !input.failing.includes(s)) ?? 'none';
	return { candidates, wave, play: wave, sameClip: ['clip', 'ai', 'natural'].includes(wave) };
}

describe('order.json', () => {
	it('lists the order of open question 3', () => {
		expect(order.order).toEqual(['clip', 'ai', 'natural', 'deviceAudio']);
	});
	it.each(byName(order.cases))('%s', (_, c) => {
		expect(modelSources(c.input)).toEqual(c.expect);
	});
});

/** audio/ai-voice.json order with the natural step (folded into order.cases in task E3). */
function voiceOrder(i: Json): string[] {
	const out: string[] = [];
	if (i.clips) out.push('clip');
	if (!i.text) return out;
	if (i.ai && i.online && !i.cooling) out.push('ai');
	if (i.natural && i.online && !i.naturalCooling) out.push('natural');
	if ((i.deviceSetting || i.readAloud) && i.deviceVoice) out.push('device');
	return out;
}

describe('audio/ai-voice.json order with the natural step', () => {
	it('is folded in: every case says whether the natural voice is offered and cooling down', () => {
		expect(aiVoice.order.natural).toBeUndefined();
		for (const c of aiVoice.order.cases) {
			expect(typeof c.input.natural, c.name).toBe('boolean');
			expect(typeof c.input.naturalCooling, c.name).toBe('boolean');
		}
	});
	it('sits after ai and before device', () => {
		const all = aiVoice.order.cases.find((c: Json) => c.expect.includes('natural') && c.expect.includes('ai'));
		expect(all?.expect).toEqual(['clip', 'ai', 'natural', 'device']);
	});
	it('without the natural voice the steps are the ones before it', () => {
		for (const c of aiVoice.order.cases.filter((x: Json) => !x.input.natural))
			expect(c.expect, c.name).not.toContain('natural');
	});
	it.each(byName(aiVoice.order.cases))('%s', (_, c) => {
		expect(voiceOrder(c.input)).toEqual(c.expect);
	});
});

describe('settings/workspace-settings.json', () => {
	it('has naturalVoice', () => {
		const row = settings.keys.find((k: Json) => k.key === 'naturalVoice');
		expect(row?.owner).toBe('apps/web/src/lib/audio/settings.ts');
	});
});

describe('ja-g2p.json', () => {
	const hira = (s: string) => s.replace(/[ァ-ヶ]/g, (c) => String.fromCharCode(c.charCodeAt(0) - 0x60));
	const readOf = (njd: string[]) => hira(njd.map((l) => l.split(',')[8]).join(''));
	it.each(byName(jaG2p.cases))('%s', (_, c) => {
		for (const line of [...c.njd, ...(c.readingNjd ?? [])])
			expect(line.split(',')).toHaveLength(jaG2p.fields.length);
		expect(c.phonemes).not.toBe('');
		expect(c.phonemes).not.toMatch(/ {2}|^ | $/);
		expect(c.phonemes).not.toMatch(/[’'ぁ-ゖァ-ヺ]/);
		if (c.reading !== undefined) {
			expect(c.path).toBe(readOf(c.njd) === hira(c.reading) ? 'text' : 'reading');
			expect(c.path === 'reading').toBe(c.readingNjd !== undefined);
		}
	});
	it('covers the spike sentences and the ん cases', () => {
		const texts = jaG2p.cases.map((c: Json) => c.text);
		for (const t of [
			'学校',
			'先生',
			'ありがとうございます',
			'今日はいい天気ですね。',
			'日本語を勉強しています。',
			'二〇二六年'
		])
			expect(texts).toContain(t);
		const phon = jaG2p.cases.map((c: Json) => c.phonemes).join(' ');
		for (const n of ['mp', 'mb', 'ŋk', 'ŋɡ', 'nn', 'ɲʥ', 'ɴ ', 'ʔ', 'ː']) expect(phon).toContain(n);
	});
});

describe('zh-g2p.json', () => {
	const syllables = (c: Json): SandhiSyllable[] => {
		const parts = c.numbered.split(' ');
		const chars = tonePadLabels([...c.hanzi].filter((ch) => !(ch in zhG2p.punctuation)).join(''), parts.length);
		return parts.map((p: string, i: number) => ({
			char: chars?.[i] ?? null,
			plain: p.slice(0, -1).replace(/v/g, 'ü'),
			tone: Number(p.at(-1)) as Tone
		}));
	};
	it.each(byName(zhG2p.cases))('%s', (_, c) => {
		const s = syllables(c);
		expect(s.map((x) => x.tone)).toEqual(c.citation);
		expect(spokenTones(s)).toEqual(c.spoken);
		expect([...c.tokens].filter((ch) => /[1-5]/.test(ch)).map(Number)).toEqual(c.spoken);
		const finals = new Set(Object.values(zhG2p.zhMap) as string[]);
		const punct = new Set(Object.values(zhG2p.punctuation) as string[]);
		for (const ch of c.tokens) expect(finals.has(ch) || punct.has(ch) || /[1-5R]/.test(ch), ch).toBe(true);
	});
	it('agrees with tones/sandhi.json on every case both have', () => {
		let shared = 0;
		for (const c of zhG2p.cases) {
			const other = sandhi.cases.find(
				(s: Json) => s.written === c.hanzi && s.numbered === c.numbered && !s.words
			);
			if (!other) continue;
			shared++;
			expect(c.spoken, c.hanzi).toEqual(other.spoken);
			expect(c.citation, c.hanzi).toEqual(other.citation);
		}
		expect(shared).toBeGreaterThanOrEqual(8);
	});
	it('names the misaki file the map comes from', () => {
		expect(zhG2p.source.repository).toBe('https://github.com/hexgrad/misaki');
		expect(zhG2p.source.file).toBe('misaki/zh_frontend.py');
		expect(zhG2p.source.commit === '' || /^[0-9a-f]{40}$/.test(zhG2p.source.commit)).toBe(true);
	});
});

describe('kokoro.json', () => {
	it.each(byName(kokoro.tokens))('tokens: %s', (_, c) => {
		const vocab: Record<string, number> = c.lang === 'ja' ? kokoro.jaVocab : kokoro.zhVocab;
		const ids = [kokoro.pad];
		const dropped: string[] = [];
		for (const ch of c.phonemes) {
			if (ch in vocab) ids.push(vocab[ch]);
			else dropped.push(ch);
		}
		ids.push(kokoro.pad);
		expect({ ids, dropped }).toEqual({ ids: c.ids, dropped: c.dropped });
	});
	it('the token cap', () => {
		for (const c of kokoro.tokenCap) expect(c.count <= kokoro.maxTokens, c.name).toBe(c.ok);
		expect(kokoro.maxTokens).toBe(api.limits.maxTokens);
	});
	it('the style row', () => {
		const { rows, dim, voiceBytes, cases } = kokoro.style;
		expect(rows * dim * 4).toBe(voiceBytes);
		for (const c of cases) {
			const row = Math.min(c.n, rows - 1);
			expect(row).toBe(c.row);
			expect([row + 0 / 1000, row + 1 / 1000]).toEqual(c.first);
		}
	});
	const num = (v: Json): number => (v === 'NaN' ? NaN : v === 'Inf' ? Infinity : v === '-Inf' ? -Infinity : v);
	const expand = (s: Json): number[] =>
		Array.isArray(s)
			? s.map(num)
			: Array.from({ length: s.length }, (_, i) =>
					(s.nonFinite ?? s.zero).includes(i) ? (s.zero ? 0 : NaN) : s.fill
				);
	function judge(samples: number[]): number[] | null {
		const bad = samples.filter((x) => !Number.isFinite(x)).length;
		if (samples.length === 0 || bad === samples.length || bad > kokoro.guard.maxNonFiniteShare * samples.length)
			return null;
		const fin = samples.filter(Number.isFinite);
		const rms = Math.sqrt(fin.reduce((a, x) => a + x * x, 0) / fin.length);
		if (rms < kokoro.guard.rmsMin) return null;
		return samples.map((x) => (Number.isFinite(x) ? x : 0));
	}
	it.each(byName(kokoro.guard.cases))('guard: %s', (_, c) => {
		const first = judge(expand(c.attempts[0]));
		const second = first === null ? judge(expand(c.attempts[1])) : null;
		expect(first === null).toBe(c.expect.retried);
		expect(c.attempts).toHaveLength(c.expect.retried ? 2 : 1);
		const out = first ?? second;
		expect(out === null ? 'speech_failed' : 'ok').toBe(c.expect.result);
		if (out !== null) expect(out).toEqual(expand(c.expect.samples));
	});
	it.each(byName(kokoro.trim.cases))('trim: %s', (_, c) => {
		const keep = kokoro.trim.keep;
		expect(keep).toBe(24000 / 20);
		expect({ before: Math.min(c.before, keep), sound: c.sound, after: Math.min(c.after, keep) }).toEqual(c.expect);
	});
	it('the WAV bytes', () => {
		const { samples, pcm, hex, sampleRate } = kokoro.wav;
		const round = (x: number) => Math.sign(x) * Math.round(Math.abs(x));
		expect(samples.map((x: number) => round(Math.max(-1, Math.min(1, x)) * 32767))).toEqual(pcm);
		const b = Buffer.alloc(44 + 2 * pcm.length);
		b.write('RIFF', 0);
		b.writeUInt32LE(36 + 2 * pcm.length, 4);
		b.write('WAVEfmt ', 8);
		b.writeUInt32LE(16, 16);
		b.writeUInt16LE(1, 20);
		b.writeUInt16LE(1, 22);
		b.writeUInt32LE(sampleRate, 24);
		b.writeUInt32LE(sampleRate * 2, 28);
		b.writeUInt16LE(2, 32);
		b.writeUInt16LE(16, 34);
		b.write('data', 36);
		b.writeUInt32LE(2 * pcm.length, 40);
		pcm.forEach((v: number, i: number) => b.writeInt16LE(v, 44 + 2 * i));
		expect(b.toString('hex')).toBe(hex);
	});
});

describe('cache.json', () => {
	it('the derived key is the secretbox label derivation', () => {
		const k = createHmac('sha256', Buffer.from(cache.secretHex, 'hex')).update(cache.label).digest('hex');
		expect(k).toBe(cache.derivedKeyHex);
	});
	it.each(byName(cache.keys))('%s', (_, c) => {
		const message = [cache.label, c.modelSha256, c.voiceSha256, c.speed, c.ids.join(',')].join('|');
		expect(message).toBe(c.message);
		const key = createHmac('sha256', Buffer.from(cache.derivedKeyHex, 'hex')).update(message).digest('hex');
		expect(key).toBe(c.key);
		expect(c.key).toMatch(HEX64);
	});
	it('keys differ by voice and by speed', () => {
		expect(new Set(cache.keys.map((c: Json) => c.key)).size).toBe(cache.keys.length);
	});
	it('the row has no text and no user', () => {
		for (const f of cache.row.forbidden) expect(cache.row.columns).not.toContain(f);
	});
	it.each(byName(cache.eviction.cases))('eviction: %s', (_, c) => {
		const rows = new Map<string, { bytes: number; usedAt: string }>(
			c.stored.map((r: Json) => [r.key, { bytes: r.bytes, usedAt: r.usedAt }])
		);
		for (const h of c.hits ?? []) rows.get(h.key)!.usedAt = h.usedAt;
		rows.set(c.new.key, { bytes: c.new.bytes, usedAt: c.new.usedAt });
		const lru = [...rows.entries()].sort(
			(a, b) => a[1].usedAt.localeCompare(b[1].usedAt) || a[0].localeCompare(b[0])
		);
		let total = lru.reduce((a, [, r]) => a + r.bytes, 0);
		for (const [k, r] of lru) {
			if (total <= c.cap) break;
			rows.delete(k);
			total -= r.bytes;
		}
		expect([...rows.keys()].sort()).toEqual(c.expect);
	});
});

/** speech/fetch.json's recipe rule, written out. */
function recipeProblems(r: Json): string[] {
	const out: string[] = [];
	const piper = r.format === 'piper-onnx-1';
	if (!['kokoro-onnx-1', 'piper-onnx-1'].includes(r.format)) out.push(`format ${r.format}`);
	const patterns = fetchFx.recipe.urlPatterns.map((p: string) => new RegExp(p));
	const url = (u: string) => {
		if (!patterns.some((p: RegExp) => p.test(u))) out.push(`url ${u}`);
		if (fetchFx.recipe.forbiddenInUrls.some((w: string) => u.includes(w))) out.push(`forbidden ${u}`);
	};
	const safe = (n: string, folder: boolean) =>
		!n.split('/').some((s) => s === '' || s === '.' || s === '..') && (folder || !n.includes('/'));
	for (const f of r.files) {
		url(f.url);
		if (!HEX64.test(f.sha256)) out.push(`sha256 ${f.name}`);
		if (!(f.bytes > 0)) out.push(`bytes ${f.name}`);
		if (!safe(f.name, false)) out.push(`name ${f.name}`);
		// A Kokoro voice file states its voice; a Piper voice's model does (one pack per voice).
		const states = f.role === 'voice' || (piper && f.role === 'model');
		if (states !== ['female', 'male'].includes(f.voice)) out.push(`voice ${f.name}`);
	}
	if (piper && r.files.filter((f: Json) => f.role === 'config').length !== 1) out.push('config');
	for (const a of r.archives) {
		url(a.url);
		if (!HEX64.test(a.sha256) || !(a.bytes > 0)) out.push('archive');
		for (const m of a.members)
			if (!HEX64.test(m.sha256) || !(m.bytes > 0) || !safe(m.name, true)) out.push(`member ${m.member}`);
	}
	const known = [
		'APACHE-2.0.txt',
		'JPREPROCESS-LICENSE.txt',
		'NAIST-JDIC-NOTICE.txt',
		'KOKORO-ATTRIBUTION.md',
		'CC0-1.0.txt',
		'CC-BY-4.0.txt',
		'PIPER-THORSTEN-ATTRIBUTION.md',
		'PIPER-KERSTIN-ATTRIBUTION.md',
		'PIPER-CORI-ATTRIBUTION.md',
		'PIPER-DAVEFX-ATTRIBUTION.md',
		'PIPER-TUGAO-ATTRIBUTION.md',
		'PIPER-DENIS-ATTRIBUTION.md',
		'PIPER-NATASHA-ATTRIBUTION.md'
	];
	for (const l of r.licenceFiles) if (!known.includes(l)) out.push(`licence ${l}`);
	return out;
}

describe('fetch.json', () => {
	const recipes: Json[] = fetchFx.recipe.valid;
	it.each(recipes.map((r): [string, Json] => [r.id, r]))('the recipe %s is pinned', (_, r) => {
		expect(Object.keys(r)).toEqual(fetchFx.recipe.keys);
		expect(recipeProblems(r)).toEqual([]);
	});
	it.each(byName(fetchFx.recipe.invalid))('refused: %s', (_, c) => {
		const base = c.base === undefined ? recipes[0] : recipes.find((r) => r.id === c.base);
		expect(recipeProblems(changed(base, c.change))).not.toEqual([]);
	});
	it('the recipes carry the pinned upstream inputs of the plan', () => {
		const all = recipes.flatMap((r) => [...r.files, ...r.archives]);
		const sha = (end: string) => all.find((f: Json) => f.url.endsWith(end))?.sha256;
		expect(
			sha('Kokoro-82M-v1.0-ONNX/resolve/1939ad2a8e416c0acfeecc08a694d14ef25f2231/onnx/model_quantized.onnx')
		).toBe('fbae9257e1e05ffc727e951ef9b9c98418e6d79f1c9b6b13bd59f5c9028a1478');
		expect(
			sha('Kokoro-82M-v1.1-zh-ONNX/resolve/6cc0f0d2ebe369a68b0df87c2b65c1af8c0ac3e3/onnx/model_quantized.onnx')
		).toBe('a39469be791eeaa3089c1ed5e58b8731d1f2462ea0e7dae2bc44388e58f973d8');
		expect(sha('naist-jdic-jpreprocess.tar.gz')).toBe(
			'd4eeca55d17830325c8d837f12dd003c60d9ccc2ed89dabbbe6fb02c1e275a74'
		);
		const members = recipes.find((r) => r.id === 'kokoro-ja').archives[0].members;
		expect(members.map((m: Json) => m.member.replace('naist-jdic/', ''))).toEqual(manifest.dictFiles);
		expect(members.reduce((a: number, m: Json) => a + m.bytes, 0)).toBe(44450262);
	});
	it('Available to install lists each recipe with its download size and licence', () => {
		const [answer] = fetchFx.available.answers;
		for (const p of answer.answer.packs) {
			expect(Object.keys(p)).toEqual(fetchFx.available.packKeys);
			const r = recipes.find((x) => x.id === p.id);
			const bytes = [...r.files, ...r.archives].reduce((a: number, f: Json) => a + f.bytes, 0);
			expect([p.bytes, p.license, p.attribution, p.name, p.version]).toEqual([
				bytes,
				r.license,
				r.attribution,
				r.name,
				r.version
			]);
		}
		expect(fetchFx.available.answers[1].answer).toEqual({ enabled: false, packs: [] });
	});
	it('progress answers use the listed states', () => {
		for (const { answer } of fetchFx.progress.answers) {
			expect(fetchFx.progress.states).toContain(answer.state);
			expect(answer.done).toBeLessThanOrEqual(answer.total);
			if (answer.error) expect(errors[answer.error]).toBeDefined();
		}
	});
	it('the Speech admin answers have the listed keys', () => {
		for (const { answer } of fetchFx.speech.answers) {
			expect(Object.keys(answer)).toEqual(fetchFx.speech.keys);
			for (const l of answer.languages) expect(Object.keys(l)).toEqual(fetchFx.speech.languageKeys);
		}
	});
});

/** Reads one frame: null for a fatal input, else {header | error}. */
function readFrame(hex: string): { fatal: boolean; error: string | null; header?: Json; payload?: Buffer } {
	const b = Buffer.from(hex, 'hex');
	if (b.length < 4) return { fatal: true, error: null };
	const n = b.readUInt32LE(0);
	if (n > engine.maxHeaderBytes) return { fatal: true, error: 'header_too_large' };
	if (b.length < 4 + n) return { fatal: true, error: null };
	let header: Json;
	try {
		header = JSON.parse(b.subarray(4, 4 + n).toString('utf8'));
	} catch {
		return { fatal: false, error: 'bad_frame' };
	}
	if (header === null || typeof header !== 'object' || Array.isArray(header))
		return { fatal: false, error: 'bad_frame' };
	const p = header.payload ?? 0;
	return { fatal: false, error: null, header, payload: b.subarray(4 + n, 4 + n + p) };
}

describe('engine.json', () => {
	const requestTypes = engine.messages.map((m: Json) => m.request.type);
	it('the caps', () => {
		expect([engine.protocol, engine.maxHeaderBytes, engine.maxPayloadBytes]).toEqual([
			2,
			64 * 1024,
			32 * 1024 * 1024
		]);
	});
	it.each(byName(engine.frames.valid))('valid: %s', (_, f) => {
		const r = readFrame(f.hex);
		expect(r.error).toBeNull();
		expect(r.header).toEqual(f.header);
		if (f.payloadValues) {
			const v = [...Array(r.payload!.length / 4).keys()].map((i) => r.payload!.readFloatLE(4 * i));
			expect(v).toEqual(f.payloadValues);
		}
	});
	it.each(byName(engine.frames.invalid))('invalid: %s', (_, f) => {
		const r = readFrame(f.hex);
		let error = r.error;
		if (error === null && r.header) {
			if ((r.header.payload ?? 0) > 0) error = 'bad_frame';
			else if (!requestTypes.includes(r.header.type)) error = 'unknown_type';
		}
		expect({ fatal: r.fatal, error }).toEqual({ fatal: f.fatal, error: f.error });
	});
	it('message answers and refusals use known codes and absolute paths', () => {
		for (const m of engine.messages) {
			if (m.answer.type === 'error') expect(engine.errorCodes).toHaveProperty(m.answer.error);
			if (m.request.type === 'load')
				for (const p of m.request.vits !== undefined
					? [m.request.vits]
					: [m.request.model, m.request.voices.female, m.request.voices.male, m.request.dict ?? '/'])
					expect(p.startsWith('/') && !p.split('/').includes('..'), p).toBe(true);
		}
		for (const r of engine.requests.invalid) expect(engine.errorCodes).toHaveProperty(r.error);
	});
});

/** speech/manifest.json's rule, written out. */
function manifestProblems(m: Json): string[] {
	if (m.format === 'piper-onnx-1') return piperManifestProblems(m);
	const out: string[] = [];
	if (m.type !== 'speech' || m.format !== 'kokoro-onnx-1') out.push('type/format');
	if (!['ja', 'zh'].includes(m.language)) out.push('language');
	const files: Json[] = m.files ?? [];
	const role = (r: string) => files.filter((f) => f.role === r);
	for (const f of files) {
		if (!manifest.roles.includes(f.role)) out.push(`role ${f.role}`);
		if (!HEX64.test(f.sha256) || !(f.bytes > 0)) out.push(`hash ${f.name}`);
		const segs = f.name.split('/');
		if (segs.some((s: string) => s === '' || s === '.' || s === '..')) out.push(`name ${f.name}`);
		if (segs.length > 1 && f.role !== 'g2p-dict') out.push(`folder ${f.name}`);
		if ((f.role === 'voice') !== 'voice' in f) out.push(`voice field ${f.name}`);
	}
	if (role('model').length !== 1) out.push('model');
	if (role('tokenizer').length !== 1) out.push('tokenizer');
	const voices = role('voice')
		.map((f) => f.voice)
		.sort();
	if (voices.join() !== 'female,male') out.push('voices');
	const dict = role('g2p-dict')
		.map((f) => f.name)
		.sort();
	const want = m.language === 'ja' ? manifest.dictFiles.map((n: string) => `naist-jdic/${n}`).sort() : [];
	if (dict.join() !== want.join()) out.push('g2p-dict');
	return out;
}

/** The Piper half of the rule: one voice, its model (stating the voice), its config and licence files at the root. */
function piperManifestProblems(m: Json): string[] {
	const out: string[] = [];
	if (m.type !== 'speech') out.push('type');
	if (!['de', 'en', 'es', 'pt', 'ru'].includes(m.language)) out.push('language');
	const files: Json[] = m.files ?? [];
	for (const f of files) {
		if (!['model', 'config', 'licence'].includes(f.role)) out.push(`role ${f.role}`);
		if (!HEX64.test(f.sha256) || !(f.bytes > 0)) out.push(`hash ${f.name}`);
		if (f.name.includes('/') || f.name.startsWith('.')) out.push(`name ${f.name}`);
		if ((f.role === 'model') !== ['female', 'male'].includes(f.voice)) out.push(`voice ${f.name}`);
	}
	for (const r of ['model', 'config']) if (files.filter((f) => f.role === r).length !== 1) out.push(r);
	return out;
}

describe('manifest.json', () => {
	it.each(byName(manifest.valid))('valid: %s', (_, c) => {
		expect(manifestProblems(c.manifest)).toEqual([]);
	});
	it.each(byName(manifest.invalid))('invalid: %s', (_, c) => {
		const base = manifest.valid.find((v: Json) => v.name === c.base).manifest;
		expect(manifestProblems(changed(base, c.change))).not.toEqual([]);
	});
	it('the manifests and the recipes agree', () => {
		const cased = fetchFx.recipe.valid.filter((r: Json) =>
			manifest.valid.some((v: Json) => v.manifest.id === r.id)
		);
		expect(cased.map((r: Json) => r.id).sort()).toEqual(['kokoro-ja', 'kokoro-zh', 'piper-de-kerstin']);
		for (const r of cased) {
			const m = manifest.valid.find((v: Json) => v.manifest.id === r.id).manifest;
			expect([m.language, m.license, m.attribution, m.version, m.name]).toEqual([
				r.language,
				r.license,
				r.attribution,
				r.version,
				r.name
			]);
			// The downloaded files and members, licence files among them (a Piper model card); the embedded licence
			// texts are the manifest's own.
			const fromRecipe = [...r.files, ...r.archives.flatMap((a: Json) => a.members)].map(
				(f: Json) => `${f.name} ${f.sha256}`
			);
			const fromManifest = m.files
				.filter((f: Json) => f.role !== 'licence' || r.files.some((x: Json) => x.name === f.name))
				.map((f: Json) => `${f.name} ${f.sha256}`);
			expect(fromManifest.sort()).toEqual(fromRecipe.sort());
		}
	});
});
