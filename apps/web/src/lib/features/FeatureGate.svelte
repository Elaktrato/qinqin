<script lang="ts">
	// What a core feature's page shows: its content while the user's switch is on, the library's "switched off"
	// state when it is off (#199; v0.11.0 States, #355). Switching off hides the page only; nothing is refused or deleted. FeaturePage wraps a feature's
	// component in it; a feature whose pages are routes of their own wraps its layout (Stats, #295).
	import type { Snippet } from 'svelte';
	import { onMount } from 'svelte';
	import { t } from '#lib/i18n/index.ts';
	import Msg from '#lib/ui/Msg.svelte';
	import Skeleton from '#lib/ui/Skeleton.svelte';
	import StateNote from '#lib/ui/StateNote.svelte';
	import { featureEnabled, switchedOffTitle } from './index';
	import { useSession } from '#lib/context/context.ts';
	const session = useSession();

	let { id, children }: { id: string; children: Snippet } = $props();

	const on = $derived(session.features.status === 'ready' && featureEnabled(id, session.features.list));

	// A direct page load can mount before the shell has loaded the states.
	onMount(() => {
		if (session.features.status === 'idle') void session.features.load();
	});
</script>

{#if on}
	{@render children()}
{:else}
	<div class="page-body">
		{#if session.features.status === 'idle' || session.features.status === 'loading'}
			<Skeleton />
		{:else if session.features.status === 'error'}
			<StateNote kind="error" level={1} title={t('features.switchedOff.loadFailed')} text="" />
		{:else}
			<StateNote kind="off" level={1} title={switchedOffTitle(id)}>
				<Msg key="features.switchedOff.text">
					{#snippet link(text: string)}<a href="/settings?tab=features">{text}</a>{/snippet}
				</Msg>
			</StateNote>
		{/if}
	</div>
{/if}
