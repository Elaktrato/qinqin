<script lang="ts">
	// A notice at the top of a screen's content (v0.11.0 design §9 "offline note"; Offline board): an icon, a bold
	// title (15px, 800) and one line of why in muted text, with a 1px --line rule under it — open style, no box. For a
	// state of the whole app that the screen still works through (offline, read-only maintenance on this screen).
	// A status, so a change is announced.
	//
	// API: <Notice title text? icon?>rich text?</Notice>
	//   icon  an IconName (default 'offline')
	import type { Snippet } from 'svelte';
	import Icon from './Icon.svelte';
	import type { IconName } from './icons/lucide';

	let {
		title,
		text,
		icon = 'offline',
		children
	}: { title: string; text?: string; icon?: IconName; children?: Snippet } = $props();
</script>

<div class="notice" role="status">
	<span class="icon"><Icon name={icon} size={22} /></span>
	<span class="body">
		<span class="title">{title}</span>
		{#if children}<span class="text">{@render children()}</span>{:else if text}<span class="text">{text}</span>{/if}
	</span>
</div>

<style>
	.notice {
		display: flex;
		align-items: flex-start;
		gap: 0.625rem;
		padding: 0.625rem 0 0.875rem;
		border-bottom: 1px solid var(--line);
	}
	.icon {
		flex: none;
		display: inline-flex;
		color: var(--readable-muted);
	}
	.body {
		display: flex;
		flex-direction: column;
		gap: 2px;
		min-width: 0;
	}
	.title {
		font-size: 0.9375rem;
		font-weight: var(--weight-heavy);
	}
	.text {
		font-size: 0.8125rem;
		line-height: var(--line-body);
		color: var(--readable-muted);
	}
</style>
