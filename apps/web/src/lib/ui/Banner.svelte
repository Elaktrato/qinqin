<script lang="ts">
	// A band at the top of the page for a message to the reader (#320: announcements; #340's maintenance notice can
	// use it too): an icon by tone, an optional heading, the content, and an optional dismiss button. No inline
	// styles or scripts (#326's CSP): the tone is a class.
	//
	// API: <Banner tone? heading? label? dismissLabel? ondismiss?>content</Banner>
	//   tone          'info' (default) | 'important'
	//   heading       a short title shown in bold before the content
	//   label         the region's accessible name (default: the heading)
	//   dismissLabel  the dismiss button's name; with ondismiss, the button shows
	//   ondismiss     called when the reader dismisses the banner
	import type { Snippet } from 'svelte';
	import Icon from './Icon.svelte';
	import IconButton from './IconButton.svelte';

	type Props = {
		tone?: 'info' | 'important';
		heading?: string;
		label?: string;
		dismissLabel?: string;
		ondismiss?: () => void;
		children?: Snippet;
	};
	let { tone = 'info', heading, label, dismissLabel = '', ondismiss, children }: Props = $props();
</script>

<section class="banner" class:important={tone === 'important'} aria-label={label ?? heading}>
	<span class="icon" aria-hidden="true"><Icon name={tone === 'important' ? 'alert' : 'info'} size="s" /></span>
	<div class="content">
		{#if heading}<p class="heading">{heading}</p>{/if}
		{@render children?.()}
	</div>
	{#if ondismiss && dismissLabel}
		<IconButton label={dismissLabel} icon="close" size="s" onclick={ondismiss} />
	{/if}
</section>

<style>
	.banner {
		display: flex;
		align-items: flex-start;
		gap: var(--space-2);
		padding: var(--space-2) var(--space-3);
		background: var(--raised);
		border-bottom: 1px solid var(--hair);
		border-inline-start: 1px solid var(--accent);
		min-width: 0;
	}

	.banner.important {
		border-inline-start-color: var(--warn);
	}

	.icon {
		display: inline-flex;
		padding-block-start: 0.2rem;
		color: var(--accent);
	}

	.important .icon {
		color: var(--warn);
	}

	.content {
		flex: 1;
		min-width: 0;
		overflow-wrap: anywhere;
	}

	.heading {
		margin: 0;
		font-weight: var(--weight-strong);
	}

	.content :global(p) {
		margin: 0;
	}
</style>
