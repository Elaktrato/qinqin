<script lang="ts">
	// The logo of the frame (v0.11.0 design §7, §8; TopBar board, #356): 46px, no "qinqin" text, top left, the Home
	// link (tooltip "Home"), in a 52px target. Painted in the accent (azure in Day, cyan in Night: the canvas logos
	// are this one shape in the accent). Signed out on an open page it leads to sign-in instead (`href`, `label`,
	// `title`).
	import { t } from '#lib/i18n/index.ts';
	import Tooltip from '#lib/ui/Tooltip.svelte';
	import { APP_NAME } from './app';
	import Logo from './Logo.svelte';

	let {
		current = false,
		href = '/',
		label = t('nav.brand.home', { app: APP_NAME }),
		title = t('nav.home')
	}: { current?: boolean; href?: string; label?: string; title?: string } = $props();
</script>

<Tooltip text={title}>
	{#snippet children()}
		<a class="brand" {href} aria-label={label} aria-current={current ? 'page' : undefined}><Logo size={46} /></a>
	{/snippet}
</Tooltip>

<style>
	.brand {
		display: inline-grid;
		place-items: center;
		flex: none;
		width: 3.25rem;
		height: 3.25rem;
		margin-inline-start: calc(-1 * var(--space-1));
		border-radius: var(--radius);
		color: var(--accent);
		text-decoration: none;
	}
	.brand:hover {
		background: var(--raised);
	}
	.brand:focus-visible {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}
	@media (forced-colors: active) {
		.brand {
			color: LinkText;
		}
	}
</style>
