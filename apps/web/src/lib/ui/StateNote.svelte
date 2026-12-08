<script lang="ts">
	// The states of a screen (v0.11.0 design §5 "States", States board; #355): empty, error, switched off, no
	// workspace and not found sit where the content would be — a short title, one line of why, at most one action.
	// No screen draws its own. Loading is Skeleton (grey lines in the content's shape), an undo after an action is
	// UndoStrip, a plain confirmation is ConfirmSheet. Each kind has catalogue defaults; the caller names the empty
	// state itself ("No cards yet") because only it knows what is missing.
	//
	// API: <StateNote kind title? text? action? level? layout? icon?>rich text?</StateNote>
	//   kind     'empty' | 'error' | 'off' | 'no-workspace' | 'not-found'
	//   title    the heading (required for 'empty' and 'off'; else a default)
	//   text     the one line of why (else a default; the children snippet replaces it for a sentence with a link)
	//   action   { label, href?, onclick? } — at most one; 'error' defaults to nothing, pass "Try again" with onclick
	//   level    the title's heading level (default 2)
	//   layout   'page' (default: centred, a large faint icon, where a whole view is empty) | 'inline' (in a section)
	//   icon     an IconName instead of the kind's own
	//   An error is announced (role alert); the others are plain content.
	import type { Snippet } from 'svelte';
	import { t } from '#lib/i18n/index.ts';
	import Button from './Button.svelte';
	import Icon from './Icon.svelte';
	import type { IconName } from './icons/lucide';

	type Kind = 'empty' | 'error' | 'off' | 'no-workspace' | 'not-found';
	let {
		kind,
		title,
		text,
		action,
		level = 2,
		layout = 'page',
		icon,
		children
	}: {
		kind: Kind;
		title?: string;
		text?: string;
		action?: { label: string; href?: string; onclick?: (e: MouseEvent) => void };
		level?: 1 | 2 | 3 | 4;
		layout?: 'page' | 'inline';
		icon?: IconName;
		children?: Snippet;
	} = $props();

	const ICONS: Record<Kind, IconName> = {
		empty: 'empty',
		error: 'alert',
		off: 'switched-off',
		'no-workspace': 'workspace',
		'not-found': 'not-found'
	};

	const heading = $derived(
		title ??
			(kind === 'error'
				? t('common.state.error.title')
				: kind === 'no-workspace'
					? t('common.state.noWorkspace.title')
					: kind === 'not-found'
						? t('common.state.notFound.title')
						: '')
	);
	const line = $derived(
		text ??
			(kind === 'error'
				? t('common.state.error.text')
				: kind === 'off'
					? t('common.state.off.text')
					: kind === 'no-workspace'
						? t('common.state.noWorkspace.text')
						: kind === 'not-found'
							? t('common.state.notFound.text')
							: '')
	);
</script>

<div class="state-note {layout}" data-state={kind} role={kind === 'error' ? 'alert' : undefined}>
	{#if layout === 'page'}<span class="art"><Icon name={icon ?? ICONS[kind]} size={64} /></span>{/if}
	<svelte:element this={`h${level}`} class="title">{heading}</svelte:element>
	{#if children}<p class="text">{@render children()}</p>{:else if line}<p class="text">{line}</p>{/if}
	{#if action}
		<div class="action">
			<Button variant="plain" href={action.href} onclick={action.onclick}>{action.label}</Button>
		</div>
	{/if}
</div>

<style>
	.state-note {
		display: flex;
		flex-direction: column;
		gap: var(--space-1);
	}
	.page {
		align-items: center;
		justify-content: center;
		gap: 0.625rem;
		min-height: 16rem;
		padding: var(--space-6) var(--space-3);
		text-align: center;
	}
	.inline {
		padding: var(--space-3) 0;
		border-bottom: 1px solid var(--hair);
	}
	.art {
		display: inline-flex;
		color: var(--line);
	}
	.title {
		margin: 0;
		font-size: 0.9375rem;
		font-weight: var(--weight-bold);
		line-height: var(--line-tight);
	}
	.page .title {
		font-size: var(--font-size-l);
		font-weight: var(--weight-heavy);
	}
	.text {
		margin: 0;
		max-width: 32rem;
		font-size: 0.8125rem;
		line-height: var(--line-body);
		color: var(--readable-muted);
	}
	.page .text {
		font-size: 0.9375rem;
	}
	.text :global(a) {
		color: var(--reading-accent);
		text-decoration: underline;
		text-underline-offset: 0.15em;
	}
	.action :global(.button) {
		padding-inline: 0;
		font-weight: var(--weight-heavy);
	}
	@media (forced-colors: active) {
		.art {
			color: GrayText;
		}
		.text :global(a) {
			color: LinkText;
		}
	}
</style>
