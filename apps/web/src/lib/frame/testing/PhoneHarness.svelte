<script lang="ts">
	// Test harness: the phone bar beside a page; `page` toggles the page (navigation away).
	import PhoneBar from '../PhoneBar.svelte';
	import type { PhoneMode } from '../navLayout';
	import type { FrameSection } from '../sections';

	let {
		sections,
		current,
		page = $bindable(false),
		mode = 'drawer'
	}: {
		sections: FrameSection[];
		current: string | null;
		page?: boolean;
		mode?: PhoneMode;
	} = $props();
</script>

<PhoneBar {sections} {current} {mode} />
{#if page}<main><p>The page</p></main>{/if}
