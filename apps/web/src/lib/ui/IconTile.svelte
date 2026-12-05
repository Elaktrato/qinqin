<script lang="ts">
	// An icon grid tile (v0.11.0 design §5, §9; Study, AdminHome): a large line icon in the accent (40px, stroke 1.5)
	// over its label (14px, 700), with an optional badge (a count in the accent) at the icon's corner. A link; the
	// badge is part of its accessible name through `badgeLabel` ("Cards, 48 due"). The caller lays tiles out in a
	// 3-column grid (Study) or wider on desktop.
	//
	// `size="small"` is Home's quick icon beside Study all (Main board): a 24px icon over a 10px muted label in a
	// 48px-wide target.
	//
	// API: <IconTile label href icon badge? badgeLabel? size? />
	//   icon        an IconName
	//   badge       short text ("48")
	//   badgeLabel  the badge in words for the accessible name ("48 due")
	import Icon from './Icon.svelte';
	import type { IconName } from './icons/lucide';

	let {
		label,
		href,
		icon,
		badge,
		badgeLabel,
		size = 'large'
	}: { label: string; href: string; icon: IconName; badge?: string; badgeLabel?: string; size?: 'large' | 'small' } =
		$props();

	const name = $derived(badge ? `${label}, ${badgeLabel ?? badge}` : undefined);
</script>

<a class="icon-tile" class:small={size === 'small'} {href} aria-label={name}>
	<span class="art">
		<Icon name={icon} size={size === 'small' ? 24 : 40} />
		{#if badge}<span class="badge" aria-hidden="true">{badge}</span>{/if}
	</span>
	<span class="label">{label}</span>
</a>

<style>
	.icon-tile {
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
		position: relative;
		display: grid;
		place-items: center;
		width: 3.25rem;
		height: 3rem;
		color: var(--accent);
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
