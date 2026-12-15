<script lang="ts">
	// The action bar of a selection (v0.11.0 design §5, §9; DeckSelect): a row of equal buttons at the bottom of the
	// view, each an icon over a short label (12px, 700), 56px high, a 1px --line rule above. A destructive action is
	// red text and icon (it opens a confirm sheet; never a red fill). Sticky above the phone's bottom bar, or above the
	// phone's own navigation bar where the bottom bar does not show (#483).
	//
	// API: <ActionBar label actions />
	//   label    the toolbar's accessible name ("4 selected")
	//   actions  { id, label, icon, onclick, danger?, disabled? }[]
	import Icon from './Icon.svelte';
	import type { IconName } from './icons/lucide';

	type Action = {
		id: string;
		label: string;
		icon: IconName;
		onclick: () => void;
		danger?: boolean;
		disabled?: boolean;
	};
	let { label, actions }: { label: string; actions: Action[] } = $props();
</script>

<div class="action-bar" role="toolbar" aria-label={label}>
	{#each actions as action (action.id)}
		<button
			type="button"
			class="action"
			class:danger={action.danger}
			disabled={action.disabled}
			onclick={() => {
				if (!action.disabled) action.onclick();
			}}
		>
			<Icon name={action.icon} size={22} />
			<span class="label">{action.label}</span>
		</button>
	{/each}
</div>

<style>
	.action-bar {
		position: sticky;
		bottom: var(--bottom-bar-space, 0px);
		display: flex;
		margin-top: var(--space-4);
		padding-bottom: var(--bottom-safe-pad);
		border-top: 1px solid var(--line);
		background: var(--panel);
	}
	.action {
		flex: 1;
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		gap: var(--space-1);
		min-height: 3.5rem;
		min-width: var(--hit);
		padding: var(--space-1) 0;
		border: 0;
		background: none;
		color: var(--text);
		font: inherit;
		cursor: pointer;
	}
	.action:disabled {
		color: var(--readable-muted);
		cursor: default;
	}
	.action:focus-visible {
		outline: var(--focus-ring);
		outline-offset: calc(-1 * var(--outline-width));
	}
	.label {
		font-size: var(--font-size-xs);
		font-weight: var(--weight-bold);
	}
	.danger {
		color: var(--readable-bad);
	}
	@media (forced-colors: active) {
		.action-bar {
			border-top-color: CanvasText;
		}
	}
</style>
