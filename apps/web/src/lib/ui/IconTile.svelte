<script lang="ts">
	// An icon grid tile (v0.11.0 design §5, §9; Study, AdminHome): a large line icon in the accent (40px, stroke 1.5)
	// over its label (14px, 700), with an optional badge (a count in the accent) at the icon's corner. A link; the
	// badge is part of its accessible name through `badgeLabel` ("Cards, 48 due"). The caller lays tiles out in a
	// 3-column grid (Study) or wider on desktop.
	//
	// `size="small"` is Home's quick icon beside Study all (Main board): a 24px icon over a 10px muted label in a
	// 48px-wide target.
	//
	// The button form (`onclick` instead of `href`; #362) is the reader popup's three actions (Reader board): an
	// icon over a short label ("Deck"), its accessible name the whole action (`name`: "Add 故乡 to a deck"); `tone`
	// "muted" draws the icon muted (an action already done, still usable).
	//
	// API: <IconTile label href? onclick? icon name? badge? badgeLabel? size? tone? disabled? element? />
	//   name        the accessible name when the shown label is short (default: the label, with the badge)
	//   tone        'accent' (default) | 'muted'
	//   icon        an IconName
	//   badge       short text ("48")
	//   badgeLabel  the badge in words for the accessible name ("48 due")
	import Icon from './Icon.svelte';
	import type { HTMLAttributes } from 'svelte/elements';
	import type { IconName } from './icons/lucide';

	let {
		label,
		href,
		onclick,
		icon,
		name,
		badge,
		badgeLabel,
		size = 'large',
		tone = 'accent',
		disabled = false,
		element = $bindable(),
		...rest
	}: {
		label: string;
		href?: string;
		onclick?: (e: MouseEvent) => void;
		icon: IconName;
		name?: string;
		badge?: string;
		badgeLabel?: string;
		size?: 'large' | 'small';
		tone?: 'accent' | 'muted';
		disabled?: boolean;
		element?: HTMLElement;
	} & Omit<HTMLAttributes<HTMLElement>, 'onclick' | 'class'> = $props();

	const spoken = $derived(name ?? (badge ? `${label}, ${badgeLabel ?? badge}` : undefined));
</script>

<!-- The label comes first in the DOM and the icon is moved above it (order): the visible text reads "label, badge",
     as the accessible name does (WCAG 2.5.3, #369). -->
{#snippet inner()}
	<span class="label">{label}</span>
	<span class="art">
		<Icon name={icon} size={size === 'small' ? 24 : 40} />
		{#if badge}<span class="badge" aria-hidden="true">{badge}</span>{/if}
	</span>
{/snippet}

{#if href !== undefined}
	<a
		{...rest}
		bind:this={element}
		class="icon-tile"
		class:small={size === 'small'}
		class:muted={tone === 'muted'}
		{href}
		{onclick}
		aria-label={spoken}
	>
		{@render inner()}
	</a>
{:else}
	<button
		{...rest}
		bind:this={element}
		type="button"
		class="icon-tile"
		class:small={size === 'small'}
		class:muted={tone === 'muted'}
		aria-label={spoken}
		{disabled}
		{onclick}
	>
		{@render inner()}
	</button>
{/if}

<style>
	.icon-tile {
		box-sizing: border-box;
		margin: 0;
		border: 0;
		background: transparent;
		font: inherit;
		cursor: pointer;
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: var(--space-2);
		min-width: var(--hit);
		padding: var(--space-3) 0;
		color: var(--text);
		text-decoration: none;
		text-align: center;
	}
	.icon-tile:focus-visible {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
		border-radius: var(--radius);
	}
	.icon-tile:hover .label {
		text-decoration: underline;
		text-underline-offset: 0.2em;
	}
	.art {
		order: -1;
		position: relative;
		display: grid;
		place-items: center;
		width: 3.25rem;
		height: 3rem;
		color: var(--accent);
	}
	.muted .art {
		color: var(--readable-muted);
	}
	.icon-tile:disabled,
	.icon-tile[aria-disabled='true'] {
		cursor: not-allowed;
		opacity: 0.55;
	}
	.badge {
		position: absolute;
		top: -0.25rem;
		inset-inline-end: -0.875rem;
		font-size: var(--font-size-xs);
		font-weight: var(--weight-heavy);
		color: var(--reading-accent);
	}
	.label {
		font-size: var(--font-size-s);
		font-weight: var(--weight-bold);
	}
	.small {
		gap: calc(var(--space-1) / 2);
		min-width: var(--control-secondary);
		min-height: var(--control-primary);
		justify-content: center;
		padding: 0;
	}
	.small .art {
		width: auto;
		height: auto;
	}
	.small .label {
		font-size: var(--font-size-xs);
		font-weight: var(--weight-bold);
		color: var(--readable-muted);
	}
	@media (forced-colors: active) {
		.art,
		.badge {
			color: LinkText;
		}
	}
</style>
