<script lang="ts">
	import { t } from '#lib/i18n/index.ts';
	import type { SentenceSource } from '#lib/api/types.ts';
	import { existingApp } from '#lib/context/context.ts';
	import { deviceIndexedDB } from '#lib/features/reader/deviceFiles.ts';
	import { lineClipStore } from '#lib/features/reader/video/lineClips.ts';
	import LineClipButton from './LineClipButton.svelte';
	import { sourceLabel, sourceText } from './sentenceSource';

	/**
	 * Where the reader saved an own sentence (#280): "From title, chapter n",
	 * a link to the reader at the word while the book is there (`linked`),
	 * else text. Review cards pass `linked={false}`: a link would leave the
	 * session with the card ungraded. A line saved on the video page ("From
	 * title, 10:05") opens the video page at that line (#554 stage 4), on a
	 * card's answer too: nothing else opens the video there, and the card stays
	 * due, as the Read card's source link (#184). A line of a video text
	 * (#554 stage 3) whose clip this device keeps gets a small play button after
	 * it; without the clip (another device, cleared) the line is as it was.
	 */
	let { source, linked = true }: { source: SentenceSource; linked?: boolean } = $props();

	const label = $derived(sourceLabel(source));
	const text = $derived(sourceText(source));
	const link = $derived(linked || label.time !== null ? label.href : null);

	const session = existingApp()?.session ?? null;
	let clip = $state<string | null>(null);
	$effect(() => {
		const { bookId, chapter, paragraph, time } = source;
		const user = session?.user ?? null;
		if (typeof time !== 'number' || bookId === null || user === null) return;
		let alive = true;
		let url: string | null = null;
		void lineClipStore({ indexedDB: deviceIndexedDB(), user })
			.get({ bookId, chapter, paragraph })
			.then((blob) => {
				if (!alive || !blob) return;
				url = URL.createObjectURL(blob);
				clip = url;
			});
		return () => {
			alive = false;
			if (url) URL.revokeObjectURL(url);
			clip = null;
		};
	});
</script>

<span class="source" class:with-clip={clip !== null}>
	{#if link}<a href={link}>
			{text}
		</a>{:else}{text}{#if label.href === null}{` · ${t('entry.sentences.sourceGone')}`}{/if}{/if}{#if clip !== null && session}<LineClipButton
			url={clip}
		/>{/if}
</span>

<style>
	.source {
		display: inline-block;
		max-width: 100%;
		overflow-wrap: anywhere;
		font-size: 0.7rem;
		color: var(--readable-muted);
	}

	/* With the line's clip: the play button sits after the text, centred on its line. */
	.source.with-clip {
		display: inline-flex;
		align-items: center;
		gap: var(--space-2);
	}

	.source a {
		color: inherit;
		text-decoration: underline;
		text-decoration-color: color-mix(in srgb, currentColor 40%, transparent);
	}

	.source a:hover,
	.source a:focus-visible {
		text-decoration-color: currentColor;
	}
</style>
