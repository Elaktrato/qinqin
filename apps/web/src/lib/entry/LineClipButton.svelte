<script lang="ts">
	import { onDestroy } from 'svelte';
	import { useSession } from '#lib/context/context.ts';
	import { t } from '#lib/i18n/index.ts';

	/**
	 * Plays a video line's clip kept on this device (#554 stage 3) through the session's player, so it never plays over
	 * another sound. The same small round button as the word's play button (PlayButton), beside the sentence's source.
	 */
	let { url }: { url: string } = $props();

	const session = useSession();
	let playing = $state(false);
	let mine = false;

	// Leaving the page must not leave sound behind.
	onDestroy(() => {
		if (mine) session.player.stop();
	});

	async function toggle(): Promise<void> {
		const player = session.player;
		if (playing) {
			player.stop();
			playing = false;
			return;
		}
		mine = true;
		playing = true;
		try {
			await player.play([{ url, packId: '', license: '', attribution: '', source: 'video' }]);
		} catch {
			// A clip the browser cannot play: nothing else to do; the card is as it was.
		} finally {
			playing = false;
		}
	}
</script>

<button
	type="button"
	class="play"
	aria-label={t('entry.sentences.playClip')}
	aria-pressed={playing}
	title={t('entry.sentences.clipKept')}
	onclick={() => void toggle()}
>
	<span aria-hidden="true">{playing ? '■' : '▶'}</span>
</button>

<style>
	/* PlayButton's round button, a size smaller beside the small source line; its hit area stays 44 px (::before). */
	.play {
		position: relative;
		display: inline-flex;
		align-items: center;
		justify-content: center;
		flex: none;
		width: 1.5rem;
		height: 1.5rem;
		padding: 0;
		border-radius: 50%;
		border: 1px solid currentColor;
		background: transparent;
		font-size: var(--font-size-xs);
		line-height: 1;
		cursor: pointer;
		color: var(--readable-muted);
	}

	.play::before {
		content: '';
		position: absolute;
		inset: calc((1.5rem - var(--hit)) / 2);
	}

	.play:hover,
	.play:focus-visible,
	.play[aria-pressed='true'] {
		color: var(--text);
	}
</style>
