<script lang="ts">
	// A tile checkbox (v0.11.0 design §5, §9; Setup board "What are you learning?"; #368): a 112px tile, the lead (a
	// flag) above its label (16px, 700), for a few big independent choices laid out in a grid. Off: a --line ring.
	// On: a 2.5px accent ring (the outline and a 1px inset), the --raised wash and a 20px accent badge with a tick in the corner — the badge says it
	// besides the colour. A native checkbox under the drawing, so the tile is a labelled checkbox to every reader; the
	// caller puts the tiles in a fieldset or a group with its name.
	//
	// API: <CheckTile label bind:checked disabled? onchange? lead? lang? />
	//   lead  a snippet above the label (a Flag); decorative, the label names the choice
	//   lang  the label's language (a language named in itself)
	import type { Snippet } from 'svelte';
	import Icon from './Icon.svelte';

	let {
		label,
		checked = $bindable(false),
		disabled = false,
		onchange,
		lead,
		lang
	}: {
		label: string;
		checked?: boolean;
		disabled?: boolean;
		onchange?: (checked: boolean) => void;
		lead?: Snippet;
		lang?: string;
	} = $props();
</script>

<label class="tile" class:selected={checked} class:disabled>
	<input type="checkbox" bind:checked {disabled} onchange={() => onchange?.(checked)} />
	{#if lead}<span class="lead" aria-hidden="true">{@render lead()}</span>{/if}
	<span class="label" {lang}>{label}</span>
	<span class="badge" aria-hidden="true">
		{#if checked}<Icon name="check" size="s" />{/if}
	</span>
</label>

<style>
	.tile {
		position: relative;
		box-sizing: border-box;
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		gap: var(--space-2);
		min-height: 7rem;
		padding: var(--space-3);
		border: var(--outline-width) solid var(--line);
		border-radius: var(--radius-button);
		background: transparent;
		color: var(--text);
		text-align: center;
		cursor: pointer;
		transition:
			border-color var(--motion-fast) var(--ease-standard),
			background-color var(--motion-fast) var(--ease-standard);
	}
	.tile.selected {
		border-color: var(--accent);
		box-shadow: inset 0 0 0 1px var(--accent);
		background: var(--raised);
	}
	.tile.disabled {
		cursor: not-allowed;
		color: var(--readable-muted);
	}
	/* The native box stays in the tree for every reader; the tile is its drawing. The type selector outranks the
	   app's round checkbox (app.css), whose circle and tick would otherwise draw on top of the tile's own badge. */
	input[type='checkbox'] {
		position: absolute;
		inset: 0;
		inline-size: 100%;
		block-size: 100%;
		margin: 0;
		border: 0;
		background: none;
		appearance: none;
		border-radius: var(--radius-button);
		cursor: inherit;
	}
	input[type='checkbox']::after {
		content: none;
	}
	input[type='checkbox']:focus-visible {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}
	.lead {
		display: flex;
		line-height: 1;
	}
	.label {
		font-size: var(--font-size-m);
		font-weight: var(--weight-bold);
		overflow-wrap: anywhere;
	}
	.badge {
		position: absolute;
		top: var(--space-2);
		inset-inline-end: var(--space-2);
		display: flex;
		align-items: center;
		justify-content: center;
		width: 1.25rem;
		height: 1.25rem;
		border-radius: 50%;
		color: var(--on-accent);
	}
	.selected .badge {
		background: var(--accent);
	}
	@media (forced-colors: active) {
		.tile.selected {
			border-color: Highlight;
		}
		.selected .badge {
			background: Highlight;
		}
	}
</style>
