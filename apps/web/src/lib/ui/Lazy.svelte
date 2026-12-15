<script lang="ts" generics="T">
	// Code that loads on demand (a screen's own chunk): the States pattern while it loads (LoadState: Skeleton, then
	// StateNote with "Try again" when the chunk cannot be fetched), then the content. A screen hands it the
	// `import()` of what it shows, so a list of screens of which one is open (Settings) does not load them all.
	//
	// API: <Lazy load layout? shape? count?>{#snippet children(loaded)}…{/snippet}</Lazy>
	//   load          () => Promise<T>: one `import()` or several in a Promise.all; called once, when Lazy mounts
	//   layout        'inline' (default: inside a page) | 'page' — the error note's layout
	//   shape, count  the Skeleton while loading (default rows × 3)
	import type { Snippet } from 'svelte';
	import LoadState from './LoadState.svelte';
	import { resource } from './resource.svelte';

	let {
		load,
		layout = 'inline',
		shape = 'rows',
		count = 3,
		children: content
	}: {
		load: () => Promise<T>;
		layout?: 'page' | 'inline';
		shape?: 'rows' | 'text' | 'grid';
		count?: number;
		children: Snippet<[T]>;
	} = $props();

	// Not keyed: what Lazy loads is fixed for its life (a new screen is a new Lazy). A module is never empty.
	const loaded = resource(() => load(), { empty: () => false });
</script>

<LoadState resource={loaded} {layout} {shape} {count}>
	{#snippet children(value)}{@render content(value)}{/snippet}
</LoadState>
