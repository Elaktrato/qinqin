<script lang="ts">
	// The sound of a word with no text (the hear-the-tones, hear-the-pitch and sound-pair drills): the word's
	// recordings, else the voices a play button uses (lib/audio/button.ts, the same order), played once by itself when a
	// new word comes (the round's Start or Next tap allows the sound), then again or slower on a tap. The buttons name no
	// word: their names and titles give nothing away. Without any voice a line says so, and the answer still shows.
	import { onDestroy, onMount } from 'svelte';
	import { t } from '#lib/i18n/index.ts';
	import { getEntryAudio, type AudioClip } from '#lib/api/audio.ts';
	import { activate, buttonState, headwordClips } from '#lib/audio/button.ts';
	import { hasDeviceVoice } from '#lib/audio/player.ts';
	import { probeVoice } from '#lib/native/speech.ts';
	import { useSession } from '#lib/context/context.ts';
	import { Button } from '#lib/ui/index.ts';

	let {
		entryId,
		question,
		speak,
		lang,
		deviceVoice
	}: {
		/** The word's entry, whose recordings play first; null: no entry (the sound-pair drill's words), voices only. */
		entryId: number | null;
		/** The question (its item and word): a new question with the same word plays it by itself again. */
		question: string;
		/** What a voice says where the word has no recording. */
		speak: string;
		lang: string;
		deviceVoice: boolean;
	} = $props();

	const session = useSession();
	const ai = $derived(session.aiVoice.on);
	const natural = $derived(session.naturalVoice.usable(lang));

	let clips = $state.raw<AudioClip[]>([]);
	let loaded = $state(false);
	let voiceAvailable = $state(false);
	// Whether this device was asked for a voice yet (the "no voice" line waits for it).
	let probed = $state(false);
	let destroyed = false;
	let mine = false;

	const view = $derived(buttonState({ clips, speakText: speak, deviceVoice, voiceAvailable, ai, natural }));

	async function play(rate?: number): Promise<void> {
		mine = true;
		await activate(session.player, { clips, speakText: speak, deviceVoice, ai, natural }, lang, rate);
	}

	// A new word: its recordings, then one play by itself.
	$effect(() => {
		const id = entryId;
		const asked = question;
		clips = [];
		loaded = false;
		const settle = (found: AudioClip[]) => {
			// A late answer for a word that is gone (another word, answered, the page left) plays nothing.
			if (destroyed || entryId !== id || question !== asked) return;
			clips = found;
			loaded = true;
			void play();
		};
		// No entry, no recordings: the voices play, after the effect (it must not read the state it sets).
		if (id === null) {
			void Promise.resolve([]).then(settle);
			return;
		}
		void getEntryAudio(session.caches.audio, id).then(
			(res) => settle(headwordClips(res)),
			() => settle([])
		);
	});

	onMount(() => {
		void probeVoice(lang).then(
			() => {
				voiceAvailable = hasDeviceVoice(lang);
				probed = true;
			},
			() => (probed = true)
		);
		if (typeof speechSynthesis === 'undefined') return;
		const refresh = () => (voiceAvailable = hasDeviceVoice(lang, speechSynthesis.getVoices()));
		refresh();
		speechSynthesis.addEventListener?.('voiceschanged', refresh);
		return () => speechSynthesis.removeEventListener?.('voiceschanged', refresh);
	});

	onDestroy(() => {
		destroyed = true;
		if (mine) session.player.stop();
	});
</script>

<div class="hear">
	{#if view.visible}
		<Button variant="filled" icon="sound" onclick={() => void play()} title={view.title}>
			{t('practice.hear.play')}
		</Button>
		<Button variant="secondary" onclick={() => void play(0.75)}>{t('practice.hear.slower')}</Button>
	{:else if loaded && probed}
		<p class="none">{t('practice.hear.noVoice')}</p>
	{/if}
</div>

<style>
	.hear {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-2);
		min-height: var(--hit);
	}
	.none {
		margin: 0;
		color: var(--readable-muted);
	}
</style>
