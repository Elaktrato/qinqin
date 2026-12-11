<script lang="ts">
	// Test card: the Hint control and the hints on view (HintShown) for one entry. Never shipped.
	import type { Entry } from '#lib/api/types.ts';
	import HintControl from '../HintControl.svelte';
	import HintShown from '../HintShown.svelte';

	let { entry }: { entry: Pick<Entry, 'readings' | 'language'> & Partial<Pick<Entry, 'id' | 'written'>> } = $props();
</script>

<HintShown {entry} />
<HintControl />
