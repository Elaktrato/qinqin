<script lang="ts">
	// The destructive text pair (design §5, §9): at the bottom of a view, a quiet action in muted text at the start
	// ("Leave group", "Reset all progress") and the destructive one in red at the end ("Delete group"). Text, never
	// a big red button; each still a 44px target. Either may be left out.
	//
	// API: <ActionPair quiet? danger? />
	//   quiet   { label, onclick?, href?, disabled? } — muted text
	//   danger  { label, onclick?, href?, disabled? } — red text
	import Button from './Button.svelte';

	type Action = { label: string; onclick?: (e: MouseEvent) => void; href?: string; disabled?: boolean };
	let { quiet, danger }: { quiet?: Action; danger?: Action } = $props();
</script>

<div class="pair">
	{#if quiet}<Button variant="plain" tone="muted" href={quiet.href} disabled={quiet.disabled} onclick={quiet.onclick}>
			{quiet.label}
		</Button>{:else}<span></span>{/if}
	{#if danger}<Button
			variant="plain"
			tone="danger"
			href={danger.href}
			disabled={danger.disabled}
			onclick={danger.onclick}
		>
			{danger.label}
		</Button>{/if}
</div>

<style>
	.pair {
		display: flex;
		flex-wrap: wrap;
		justify-content: space-between;
		gap: var(--space-2);
		padding-top: var(--space-3);
		font-size: var(--font-size-s);
	}
	.pair :global(.button) {
		padding-inline: 0;
		font-size: var(--font-size-s);
	}
</style>
