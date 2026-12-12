<script lang="ts">
	// An announcement's body (#320): plain text, with http(s) addresses as links. Built from text nodes and <a>
	// elements only (lib/announcements/body.ts); never inserted as HTML.
	import { splitBody } from './body';

	let { text }: { text: string } = $props();
	const segments = $derived(splitBody(text));
</script>

<p class="body">
	{#each segments as s, i (i)}{#if 'link' in s}<a href={s.link} target="_blank" rel="noopener noreferrer nofollow">
				{s.link}
			</a>{:else}{s.text}{/if}{/each}
</p>

<style>
	.body {
		margin: 0;
		white-space: pre-wrap;
		overflow-wrap: anywhere;
	}
</style>
