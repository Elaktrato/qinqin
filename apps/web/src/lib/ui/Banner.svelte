<script lang="ts">
	// A banner (#320 announcements, #340 maintenance; v0.11.0 Banners board, #355): one notice under the top bar —
	// a soft fill (--raised, rounded 16px, the one box a banner needs), a small dot by tone (the accent; --bad for an
	// important one) beside the title, the content in muted text, an optional action as accent text and an optional
	// dismiss button. The tone is a class and the dot has its words in the heading, never colour alone. No inline
	// styles or scripts (#326's CSP). Which banner shows and its place in the bell are #365's.
	//
	// API: <Banner tone? heading? label? dismissLabel? ondismiss? actionLabel? actionHref? onaction?>content</Banner>
	//   tone          'info' (default) | 'important'
	//   heading       a short title shown in bold before the content
	//   label         the region's accessible name (default: the heading)
	//   dismissLabel  the dismiss button's name; with ondismiss, the button shows
	//   ondismiss     called when the reader dismisses the banner
	//   actionLabel   the one action ("Reload", "Add"); with actionHref a link, with onaction a button
	import type { Snippet } from 'svelte';
	import Button from './Button.svelte';
	import IconButton from './IconButton.svelte';

	type Props = {
		tone?: 'info' | 'important';
		heading?: string;
		label?: string;
		dismissLabel?: string;
		ondismiss?: () => void;
		actionLabel?: string;
		actionHref?: string;
		onaction?: () => void;
		children?: Snippet;
	};
	let { tone = 'info', heading, label, dismissLabel = '', ondismiss, actionLabel, actionHref, onaction, children }: Props =
		$props();
</script>

<section class="banner" class:important={tone === 'important'} aria-label={label ?? heading}>
	<span class="dot" aria-hidden="true"></span>
	<div class="content">
		{#if heading}<p class="heading">{heading}</p>{/if}
		{#if children}<div class="text">{@render children()}</div>{/if}
		{#if actionLabel && (actionHref || onaction)}
			<Button variant="plain" href={actionHref} onclick={onaction}>{actionLabel}</Button>
		{/if}
	</div>
	{#if ondismiss && dismissLabel}
		<IconButton label={dismissLabel} icon="close" size="s" onclick={ondismiss} />
	{/if}
</section>

<style>
	.banner {
		display: flex;
		align-items: flex-start;
		gap: var(--space-3);
		padding: var(--space-3) var(--space-1) var(--space-3) 0.875rem;
		border-radius: 16px;
		background: var(--raised);
		color: var(--text);
		min-width: 0;
	}
	.dot {
		flex: none;
		width: 8px;
		height: 8px;
		margin-top: 0.4rem;
		border-radius: 50%;
		background: var(--accent);
	}
	.important .dot {
		background: var(--bad);
	}
	.content {
		flex: 1;
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		gap: 3px;
		min-width: 0;
		padding-top: 0.125rem;
		overflow-wrap: anywhere;
	}
	.heading {
		margin: 0;
		font-size: var(--font-size-s);
		font-weight: var(--weight-bold);
	}
	.text {
		font-size: 0.8125rem;
		line-height: var(--line-body);
		color: var(--readable-muted);
	}
	.text :global(p) {
		margin: 0;
	}
	.content :global(.button.plain) {
		min-height: 2rem;
		padding-inline: 0;
		font-size: 0.8125rem;
		font-weight: var(--weight-heavy);
	}
	.banner > :global(:last-child:not(.content)) {
		margin-top: -0.5rem;
		color: var(--readable-muted);
	}
	@media (forced-colors: active) {
		.banner {
			border: 1px solid CanvasText;
		}
		.dot {
			background: CanvasText;
		}
	}
</style>
