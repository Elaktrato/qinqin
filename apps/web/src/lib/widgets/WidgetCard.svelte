<script lang="ts">
	import type { Snippet } from 'svelte';
	import { t } from '#lib/i18n/index.ts';
	import { SectionHeading } from '#lib/ui/index.ts';
	import type { WidgetStatus } from './types';

	// The shared frame of every widget: an unboxed group (design §5: a box
	// needs a reason; space groups the widgets), the section heading
	// (SectionHeading, v0.11.0 HomeWidgets board, #358), optional header actions and the states a widget passes through. A widget owns its data and tells the card which
	// state it is in; only `ready` renders the widget's own content.

	interface Props {
		title: string;
		/** id of the heading; the card is labelled by it. */
		headingId: string;
		status: WidgetStatus;
		/** Shown with no workspace selected. */
		noWorkspaceText?: string;
		loadingText?: string;
		/** The failure, shown with a Try again button when onretry is set. */
		error?: string;
		/** A refresh failed while the content is shown (#290): a quiet line under it, with Try again. */
		stale?: string;
		onretry?: () => void;
		emptyText?: string;
		/** Links or buttons on the right of the title. */
		actions?: Snippet;
		children?: Snippet;
	}

	let {
		title,
		headingId,
		status,
		noWorkspaceText = t('widgets.card.noWorkspace'),
		loadingText = t('common.loading'),
		error = '',
		stale = '',
		onretry,
		emptyText = t('widgets.card.empty'),
		actions,
		children
	}: Props = $props();
</script>

<section class="widget-card" aria-labelledby={headingId}>
	<SectionHeading id={headingId} text={title} {actions} />

	{#if status === 'no-workspace'}
		<p class="hint">{noWorkspaceText}</p>
	{:else if status === 'loading'}
		<p class="hint" aria-live="polite">{loadingText}</p>
	{:else if status === 'error'}
		<p class="hint muted" role="status">
			{error}
			{#if onretry}
				<button type="button" class="retry" onclick={onretry}>{t('common.action.retry')}</button>
			{/if}
		</p>
	{:else if status === 'empty'}
		<p class="hint">{emptyText}</p>
	{:else}
		{@render children?.()}
		{#if stale}
			<p class="hint muted stale" role="status" title={stale}>
				{t('common.notRefreshed')}
				{#if onretry}
					<button type="button" class="retry" onclick={onretry}>{t('common.action.retry')}</button>
				{/if}
			</p>
		{/if}
	{/if}
</section>

<style>
	.widget-card {
		box-sizing: border-box;
		height: 100%;
		min-width: 0;
	}

	/* A state line sits right under the heading, whose margin is the 1rem step (SectionHeading). */
	.hint {
		margin: 0;
		font-size: 0.9rem;
		color: var(--readable-muted);
	}

	.muted {
		color: var(--readable-muted);
	}

	.stale {
		margin-top: 0.9rem;
		font-size: var(--font-size-s);
	}

	.retry {
		font: inherit;
		font-size: 0.8rem;
		margin-left: 0.35rem;
		padding: 0.15rem 0.55rem;
		border: 1px solid color-mix(in srgb, currentColor 30%, transparent);
		border-radius: 999px;
		background: transparent;
		color: inherit;
		cursor: pointer;
	}
</style>
