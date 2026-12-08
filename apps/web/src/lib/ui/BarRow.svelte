<script lang="ts">
	// A bar row (v0.11.0 design §5, §9; ProgressGoals, Milestones): a label (15px, 700) with its value at the end
	// (14px, muted, or --good and bold when done), a thin bar under them filled to a share in the accent over a --hair
	// track, and an optional sub line under the bar; a --hair line under the row. A link or a button when it opens
	// something (a goal's sheet, the plan). The value says what the bar shows; the bar is decorative.
	//
	// API: <BarRow label value share sub? tone? href? onclick? lead? />
	//   share  0–1 (more is drawn as full)
	//   tone   the value's colour: 'muted' (default) | 'good' (done; the value's words say it too)
	//   lead   a snippet before the label (an icon)
	import type { Snippet } from 'svelte';

	let {
		label,
		value,
		share,
		sub,
		tone = 'muted',
		href,
		onclick,
		lead
	}: {
		label: string;
		value: string;
		share: number;
		sub?: string;
		tone?: 'muted' | 'good';
		href?: string;
		onclick?: (e: MouseEvent) => void;
		lead?: Snippet;
	} = $props();

	const pct = $derived(Number.isFinite(share) ? Math.max(0, Math.min(1, share)) * 100 : 0);
</script>

{#snippet inner()}
	<span class="top">
		{#if lead}<span class="lead" aria-hidden="true">{@render lead()}</span>{/if}
		<span class="label">{label}</span>
		<span class="value {tone}">{value}</span>
	</span>
	<span class="track" aria-hidden="true"><span class="fill" style:width="{pct}%"></span></span>
	{#if sub}<span class="sub">{sub}</span>{/if}
{/snippet}

{#if href}
	<a class="bar-row" {href} {onclick}>{@render inner()}</a>
{:else if onclick}
	<button type="button" class="bar-row" {onclick}>{@render inner()}</button>
{:else}
	<div class="bar-row">{@render inner()}</div>
{/if}

<style>
	.bar-row {
		box-sizing: border-box;
		display: flex;
		flex-direction: column;
		gap: var(--space-2);
		width: 100%;
		min-height: var(--row-min);
		padding: var(--space-3) 0;
		border: 0;
		border-bottom: 1px solid var(--hair);
		background: transparent;
		color: var(--text);
		font: inherit;
		text-align: start;
		text-decoration: none;
	}
	a.bar-row,
	button.bar-row {
		cursor: pointer;
	}
	a.bar-row:hover .label,
	button.bar-row:hover .label {
		text-decoration: underline;
		text-underline-offset: 0.2em;
	}
	.bar-row:focus-visible {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}
	.top {
		display: flex;
		align-items: baseline;
		gap: var(--space-3);
		min-width: 0;
	}
	.lead {
		align-self: center;
		display: inline-flex;
		color: var(--readable-muted);
	}
	.label {
		flex: 1;
		min-width: 0;
		font-size: var(--font-size-m);
		font-weight: var(--weight-bold);
		overflow-wrap: anywhere;
	}
	.value {
		flex: none;
		font-size: var(--font-size-s);
		color: var(--readable-muted);
	}
	.value.good {
		color: var(--readable-grade-good);
		font-weight: var(--weight-bold);
	}
	.track {
		display: block;
		height: 5px;
		border-radius: calc(var(--radius) * 0.3);
		background: var(--hair);
		overflow: hidden;
	}
	.fill {
		display: block;
		height: 100%;
		border-radius: inherit;
		background: var(--accent);
	}
	.sub {
		font-size: var(--font-size-s);
		color: var(--readable-muted);
		overflow-wrap: anywhere;
	}
	@media (forced-colors: active) {
		.track {
			background: GrayText;
		}
		.fill {
			background: CanvasText;
		}
	}
</style>
