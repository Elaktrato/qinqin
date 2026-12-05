<script lang="ts">
	// A picture of a Yomitan dictionary's structured content (#299). The media route needs the bearer token, so the
	// picture is fetched with it and shown through an object URL, revoked when the picture goes; until it loads (or
	// when it cannot) the alt text stands in.
	import { apiBlob } from '#lib/api/client.ts';
	import { mediaUrl } from './richGloss';

	let {
		dictionaryId,
		path,
		alt = '',
		title,
		width,
		height
	}: { dictionaryId: number; path: string; alt?: string; title?: string; width?: number; height?: number } = $props();

	let url = $state<string | null>(null);

	$effect(() => {
		const src = mediaUrl(dictionaryId, path);
		let current: string | null = null;
		let done = false;
		apiBlob(src)
			.then((blob) => {
				if (done) return;
				current = URL.createObjectURL(blob);
				url = current;
			})
			.catch(() => {});
		return () => {
			done = true;
			if (current) URL.revokeObjectURL(current);
			url = null;
		};
	});
</script>

{#if url}<img
		class="rich-img"
		src={url}
		{alt}
		{title}
		style:width={width ? `${width}em` : undefined}
		style:height={height ? `${height}em` : undefined}
	/>{:else if alt}<span class="rich-alt">{alt}</span>{/if}

<style>
	.rich-img {
		max-width: 100%;
		height: auto;
		vertical-align: middle;
	}
	.rich-alt {
		font-style: italic;
	}
</style>
