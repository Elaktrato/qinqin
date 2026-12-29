<script lang="ts">
	// Home's "Next up" line (design review 2026-12-29): one prompt at a time under the head, never a stack of cards.
	// A hairline box with an icon, a bold title (a real heading), one muted line, one accent action and a ✕.
	// The level-check offer and the milestone card use it; the page shows at most one of them.
	import type { Snippet } from 'svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import IconButton from '#lib/ui/IconButton.svelte';
	import type { IconName } from '#lib/ui/icons/lucide.ts';

	let {
		icon,
		title,
		text,
		action,
		dismissLabel,
		ondismiss,
		headingLevel = 2,
		testid
	}: {
		icon: IconName;
		/** The heading; a snippet so a tag (Experimental) can sit beside the words. */
		title: Snippet;
		text: string;
		/** The one action: a link. Absent when there is nowhere to go. */
		action?: { label: string; href: string; onclick?: () => void };
		/** The ✕'s name ("Not now", "Hide"), also its tooltip. */
		dismissLabel: string;
		ondismiss: () => void;
		headingLevel?: 2 | 3;
		testid?: string;
	} = $props();

	const headingId = $props.id();
</script>

<section class="prompt" aria-labelledby={headingId} data-testid={testid}>
	<span class="icon" aria-hidden="true"><Icon name={icon} size="m" /></span>
	<div class="body">
		<svelte:element this={`h${headingLevel}`} id={headingId} class="title">{@render title()}</svelte:element>
		<p class="text">{text}</p>
		{#if action}
			<a class="action" href={action.href} onclick={action.onclick}>{action.label}</a>
		{/if}
	</div>
	<IconButton icon="close" label={dismissLabel} aria-describedby={headingId} onclick={ondismiss} />
</section>

<style>
	.prompt {
		display: flex;
		align-items: flex-start;
		gap: var(--space-3);
		margin: var(--space-4) 0 0;
		padding: var(--space-2) var(--space-2) var(--space-2) var(--space-3);
		border: 1px solid var(--hair);
		border-radius: var(--radius);
	}

	.icon {
		display: inline-flex;
		padding-top: var(--space-2);
		color: var(--reading-accent);
	}

	.body {
		flex: 1;
		min-width: 0;
	}

	.title {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-1);
		margin: 0;
		font-size: var(--font-size-m);
		font-weight: var(--weight-strong);
	}

	.text {
		margin: 0.125rem 0 0;
		font-size: var(--font-size-s);
		color: var(--readable-muted);
	}

	.body {
		padding-block: var(--space-1);
	}

	/* Inline under the text: a 44px target in height without widening the box. */
	.action {
		display: inline-block;
		margin-top: var(--space-1);
		padding-block: var(--space-1);
		color: var(--reading-accent);
		font-weight: var(--weight-bold);
		text-decoration: none;
	}
	.action:hover {
		text-decoration: underline;
	}
</style>
