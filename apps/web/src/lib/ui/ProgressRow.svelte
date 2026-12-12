<script lang="ts">
	// A person's progress in a row (v0.11.0 design §5, §9; ChallengePage "Everyone", ClassProgress "Students", the
	// Community Activity's challenge card; #364): an optional lead (a Face), the label (15px, 600) with what they reached
	// as a sub line, a thin bar in the accent (--good once done) and the value in words at the end. The words carry it:
	// the bar is a progressbar named by the label with the value as its text, never colour alone. A link row when it
	// opens something (the person's profile).
	//
	// API: <ProgressRow label sub? value max valueText done? href? lead? lang? />
	//   value / max  the progress (capped to max)
	//   valueText    what the end says ("64 of 80", "Done"); also the bar's aria-valuetext
	//   done         the bar in --good (the words must say done too)
	//   lead         a snippet before the label (a Face)
	import type { Snippet } from 'svelte';

	let {
		label,
		sub,
		value,
		max,
		valueText,
		done = false,
		href,
		lead,
		lang
	}: {
		label: string;
		sub?: string;
		value: number;
		max: number;
		valueText: string;
		done?: boolean;
		href?: string;
		lead?: Snippet;
		lang?: string;
	} = $props();

	const top = $derived(Math.max(1, Number.isFinite(max) ? max : 1));
	const v = $derived(Math.max(0, Math.min(top, Number.isFinite(value) ? value : 0)));
	const pct = $derived((v / top) * 100);
</script>

{#snippet inner()}
	{#if lead}<span class="lead">{@render lead()}</span>{/if}
	<span class="body">
		<span class="head">
			<span class="label" {lang}>{label}</span>
			<span class="value">{valueText}</span>
		</span>
		{#if sub}<span class="sub">{sub}</span>{/if}
		<span
			class="track"
			role="progressbar"
			aria-label={label}
			aria-valuemin={0}
			aria-valuemax={top}
			aria-valuenow={v}
			aria-valuetext={valueText}
		>
			<span class="fill" class:done style:width="{pct}%"></span>
		</span>
	</span>
{/snippet}

{#if href}
	<a class="progress-row" {href}>{@render inner()}</a>
{:else}
	<div class="progress-row">{@render inner()}</div>
{/if}

<style>
	.progress-row {
		box-sizing: border-box;
		display: flex;
		align-items: center;
		gap: var(--space-3);
		min-height: var(--row-min);
		padding: var(--space-2) 0;
		border-bottom: 1px solid var(--hair);
		color: var(--text);
		text-decoration: none;
	}
	a.progress-row:focus-visible {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}
	a.progress-row:hover .label {
		text-decoration: underline;
		text-underline-offset: 0.2em;
	}
	.lead {
		flex: none;
		display: flex;
	}
	.body {
		flex: 1;
		display: grid;
		gap: var(--space-1);
		min-width: 0;
	}
	.head {
		display: flex;
		align-items: baseline;
		gap: var(--space-2);
	}
	.label {
		flex: 1;
		min-width: 0;
		font-size: var(--font-size-m);
		font-weight: var(--weight-strong);
		line-height: var(--line-tight);
		overflow-wrap: anywhere;
	}
	.value {
		flex: none;
		font-size: var(--font-size-s);
		color: var(--readable-muted);
	}
	.sub {
		font-size: var(--font-size-xs);
		color: var(--readable-muted);
		overflow-wrap: anywhere;
	}
	.track {
		display: block;
		height: 6px;
		border-radius: 999px;
		background: var(--hair);
		overflow: hidden;
	}
	.fill {
		display: block;
		height: 100%;
		border-radius: 999px;
		background: var(--accent);
	}
	.fill.done {
		background: var(--good);
	}
</style>
