<script lang="ts">
	// The speaking lab (#213): try the pitch feedback with a real microphone before the card screens exist (#359,
	// #136). Run with `npm run speaking-lab` (apps/web/speaking-lab/); it never ships (no route imports it) and
	// sends nothing anywhere. English only: it is a developer's page, not the app.
	import { untrack } from 'svelte';
	import Button from '#lib/ui/Button.svelte';
	import Field from '#lib/ui/Field.svelte';
	import Select from '#lib/ui/Select.svelte';
	import PitchLines from '#lib/speaking/PitchLines.svelte';
	import { compareContours, type Comparison } from '#lib/speaking/compare.ts';
	import type { Contour } from '#lib/speaking/contour.ts';
	import { expectedTones, judgeTones, type ToneFeedback } from '#lib/speaking/mandarin.ts';
	import { judgeAccent, type AccentFeedback } from '#lib/speaking/japanese.ts';
	import {
		browserMicrophone,
		decodeTake,
		queryMicrophone,
		type Microphone,
		type MicrophoneState
	} from '#lib/speaking/microphone.ts';
	import { createAnalyser } from '#lib/speaking/worker.ts';

	let { microphone }: { microphone?: Microphone } = $props();

	let language = $state('zh');
	let pinyin = $state('nǐ hǎo');
	let hanzi = $state('你好');
	let morae = $state('3');
	let downstep = $state('1');
	let micState = $state<MicrophoneState>({ kind: 'idle' });
	let permission = $state('unknown');
	let model = $state<Contour | null>(null);
	let take = $state<Contour | null>(null);
	let takeUrl = $state<string | null>(null);
	let millis = $state<number | null>(null);
	let comparison = $state<Comparison | null>(null);
	let tones = $state<ToneFeedback | null>(null);
	let accent = $state<AccentFeedback | null>(null);

	// The microphone is chosen once, when the lab opens.
	const mic = untrack(() => microphone) ?? browserMicrophone((s) => (micState = s));
	const analyser = createAnalyser();
	void queryMicrophone({
		secure: globalThis.isSecureContext === true,
		getUserMedia: 'mediaDevices' in navigator ? () => Promise.reject(new Error('not asked')) : undefined,
		permissions: globalThis.navigator?.permissions as never
	}).then((p) => (permission = p));

	function judge() {
		comparison = model && take ? compareContours(model, take) : null;
		tones = take && language === 'zh' ? judgeTones(take, expectedTones(pinyin, hanzi)) : null;
		accent =
			take && language === 'ja' ? judgeAccent(take, { morae: Number(morae), downstep: Number(downstep) }) : null;
	}

	async function loadModel(e: Event) {
		const file = (e.currentTarget as HTMLInputElement).files?.[0];
		if (!file) return;
		const { samples, sampleRate } = await decodeTake(file);
		model = (await analyser.analyse(samples, sampleRate)).contour;
		judge();
	}

	async function record() {
		await mic.start();
		micState = mic.state;
	}

	async function stop() {
		const t = await mic.stop();
		micState = mic.state;
		if (takeUrl) URL.revokeObjectURL(takeUrl);
		takeUrl = URL.createObjectURL(t.blob);
		const started = performance.now();
		take = (await analyser.analyse(t.samples, t.sampleRate)).contour;
		millis = Math.round(performance.now() - started);
		judge();
	}

	const line = (c: Contour) => c.points.map((p) => ({ time: p.time - c.start, st: p.st }));
</script>

<main class="lab">
	<h1>Speaking lab</h1>
	<p>
		Microphone: <strong data-testid="mic-state">
			{micState.kind === 'problem' ? micState.problem : micState.kind}
		</strong>, permission {permission}.
	</p>

	<Select
		label="Language"
		bind:value={language}
		options={[
			{ value: 'zh', label: 'Mandarin' },
			{ value: 'ja', label: 'Japanese' }
		]}
	/>
	{#if language === 'zh'}
		<Field label="Pinyin" bind:value={pinyin} />
		<Field label="Characters" bind:value={hanzi} />
	{:else}
		<Field label="Morae" bind:value={morae} type="number" />
		<Field label="Downstep (0 = heiban)" bind:value={downstep} type="number" />
	{/if}
	<label class="file">Model clip (optional) <input type="file" accept="audio/*" onchange={loadModel} /></label>

	<div class="row">
		{#if micState.kind === 'recording'}
			<Button variant="primary" onclick={stop}>Stop</Button>
		{:else}
			<Button
				variant="primary"
				onclick={record}
				disabled={micState.kind === 'asking' || micState.kind === 'processing'}
			>
				Record
			</Button>
		{/if}
	</div>

	{#if take}
		<PitchLines
			learner={comparison ? comparison.learner : line(take)}
			model={comparison ? comparison.model : null}
			label="Your pitch line{comparison ? ' beside the model' : ''}"
		/>
		{#if takeUrl}<audio controls src={takeUrl}></audio>{/if}
		<p data-testid="analysis">Analysed in {millis} ms; median {take.medianHz?.toFixed(0) ?? '–'} Hz.</p>
		{#if comparison}<p>
				Distance {comparison.distance?.toFixed(2) ?? '–'} st, coverage {(comparison.coverage * 100).toFixed(0)} %,
				{comparison.sure ? 'sure' : 'not sure'}.
			</p>{/if}
		{#if tones}
			<ol data-testid="tones">
				{#each tones.syllables as s, i (i)}
					<li>
						{s.text}: expected {s.expected}, heard {s.heard ?? '–'} ({s.shape ?? '–'}{s.low
							? ', low'
							: ''}), {s.match === null ? 'not judged' : s.match ? 'right' : 'off'}{s.sure
							? ''
							: ' (unsure)'}
					</li>
				{/each}
			</ol>
		{/if}
		{#if accent}<p data-testid="accent">
				Downstep expected {accent.expected.downstep}, heard {accent.heard ?? '–'}: {accent.match === null
					? 'not judged'
					: accent.match
						? 'right'
						: 'off'}.
			</p>{/if}
	{/if}
</main>

<style>
	.lab {
		max-width: 40rem;
		margin: 0 auto;
		padding: var(--space-4);
		display: grid;
		gap: var(--space-3);
		color: var(--text);
	}
	.row {
		display: flex;
		gap: var(--space-2);
	}
	.file {
		display: grid;
		gap: var(--space-1);
	}
</style>
