<script lang="ts">
	import { onDestroy, onMount } from 'svelte';
	import type { AudioClip } from '#lib/api/audio.ts';
	import { activate, buttonState, playLabel } from '#lib/audio/button.ts';
	import { clipObjectUrl } from '#lib/audio/source.ts';
	import { hasDeviceVoice } from '#lib/audio/player.ts';
	import { probeVoice } from '#lib/native/speech.ts';
	import { useSession } from '#lib/context/context.ts';
	const session = useSession();

	let {
		clips,
		speakText,
		lang,
		deviceVoice,
		label,
		reading
	}: {
		clips: AudioClip[];
		speakText?: string;
		lang: string;
		deviceVoice: boolean;
		/** What this button pronounces, for its accessible name ("行 (xíng)"). */
		label?: string;
		/** The pinyin the server's natural voice reads the text by (a Taiwan reading, #568); none: its own. */
		reading?: string;
	} = $props();

	// Voices load asynchronously and only exist in the browser, so the
	// device-voice button appears once one is known.
	let voiceAvailable = $state(false);
	let playing = $state(false);
	let mine = false;

	// The AI voice of the workspace (#301) speaks where there is no clip, before the device voice; then the server's
	// natural voice (docs/contracts/speech/): a play tries it whenever it may (lib/audio/player.ts), and a button shows
	// for it without a device voice once the session knows the server speaks the language.
	const ai = $derived(session.aiVoice.on);
	const natural = $derived(session.naturalVoice.usable(lang));
	const view = $derived(buttonState({ clips, speakText, deviceVoice, voiceAvailable, ai, natural }));

	// Fetch the clip as soon as the button exists, so a tap can start the audio in
	// the same tick (iOS Safari only plays inside the user's tap); until it has
	// arrived the tap takes the slower path and plays when the clip is ready.
	$effect(() => {
		for (const clip of clips) void clipObjectUrl(session.caches.clips, clip.url).catch(() => {});
	});

	onMount(() => {
		// In the shell the Android engine is asked once; a browser's voices load by themselves.
		void probeVoice(lang).then(() => (voiceAvailable = hasDeviceVoice(lang)));
		if (typeof speechSynthesis === 'undefined') return;
		const refresh = () => (voiceAvailable = hasDeviceVoice(lang, speechSynthesis.getVoices()));
		refresh();
		speechSynthesis.addEventListener?.('voiceschanged', refresh);
		return () => speechSynthesis.removeEventListener?.('voiceschanged', refresh);
	});

	// Leaving the page must not leave sound behind.
	onDestroy(() => {
		if (mine) session.player.stop();
	});

	async function toggle() {
		const player = session.player;
		if (playing) {
			player.stop();
			playing = false;
			return;
		}
		mine = true;
		playing = true;
		try {
			await activate(player, { clips, speakText, deviceVoice, ai, natural, reading }, lang);
		} finally {
			playing = false;
		}
	}
</script>

{#if view.visible}
	<button
		type="button"
		class="play"
		aria-label={playLabel(label)}
		aria-pressed={playing}
		title={view.title}
		onclick={toggle}
	>
		<span aria-hidden="true">{playing ? '■' : '▶'}</span>
	</button>
{/if}

<style>
	.play {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		width: 1.9rem;
		height: 1.9rem;
		padding: 0;
		border-radius: 50%;
		border: 1px solid currentColor;
		background: transparent;
		color: inherit;
		font-size: 0.8rem;
		line-height: 1;
		cursor: pointer;
		color: var(--readable-muted);
	}

	.play:hover,
	.play:focus-visible,
	.play[aria-pressed='true'] {
		color: var(--text);
	}
</style>
