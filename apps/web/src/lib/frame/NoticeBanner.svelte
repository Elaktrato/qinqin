<script lang="ts">
	// A page notice at the top of the panel (#340; meant for #320's
	// announcements too): a title, an optional text written by a person
	// (shown as plain text, line breaks kept, never HTML), an optional detail
	// line and optional actions. Presentational only: the caller owns the live
	// region and decides when it shows. The tone is said by the words (a
	// warning adds a bar at the start), never by colour alone.
	import type { Snippet } from 'svelte';

	interface Props {
		title: string;
		text?: string;
		detail?: string | null;
		tone?: 'info' | 'warning';
		actions?: Snippet;
	}

	let { title, text = '', detail = null, tone = 'info', actions }: Props = $props();
</script>

<div class="notice-banner" class:warning={tone === 'warning'} data-tone={tone}>
	<p class="title">{title}</p>
	{#if text !== ''}<p class="text">{text}</p>{/if}
	{#if detail}<p class="detail">{detail}</p>{/if}
	{#if actions}<div class="actions">{@render actions()}</div>{/if}
</div>

<style>
	.notice-banner {
		padding: var(--space-2) var(--space-4);
		background: var(--raised);
		border-bottom: 1px solid var(--hair);
		overflow-wrap: anywhere;
	}
	/* The semantic inline-start bar of a caution (the border lint's exemption). */
	.notice-banner.warning {
		border-inline-start: 3px solid var(--warn);
	}
	p {
		margin: 0;
	}
	.title {
		font-weight: var(--weight-strong);
	}
	.text {
		white-space: pre-line;
	}
	.detail {
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		margin-top: var(--space-2);
	}
</style>
