<script lang="ts">
	// Test harness (#403): a screen on resource() + LoadState, keyed on an id the test changes, with a gate.
	import LoadState from '../LoadState.svelte';
	import { resource } from '../resource.svelte';

	let {
		loader,
		id = 1,
		gate = null
	}: {
		loader: (id: number, signal: AbortSignal) => Promise<string[]>;
		id?: number;
		gate?: 'off' | 'no-workspace' | null;
	} = $props();

	const r = resource((signal) => loader(id, signal), { key: () => id, gate: () => gate });
</script>

<LoadState resource={r} empty={{ title: 'No words yet' }} off={{ title: 'Words are switched off' }}>
	{#snippet children(list)}
		<ul aria-label="Words">
			{#each list as w (w)}<li>{w}</li>{/each}
		</ul>
	{/snippet}
</LoadState>
