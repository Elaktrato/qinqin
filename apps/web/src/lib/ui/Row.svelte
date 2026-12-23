<script lang="ts">
	// A row (design §5, §9): a label (15px, 600), an optional sub line (12px, muted), an optional value on the right
	// (14px, muted) and a chevron when it opens something; at least 46px high (--row-min) with a 1px --hair line under
	// it. Three kinds from one component:
	//   link row    `href`: a link with a chevron (opens a page)
	//   action row  `onclick`: a button whose label is bolder (700), no chevron ("Sign out everywhere")
	//   info row    neither: plain text with its value ("Dictionary · Installed packs")
	//
	// API: <Row label sub? value? tone? href? onclick? current? chevron? expanded? danger? disabled? lead? trail? lang? />
	//   onclick   on a link row, runs as it is followed too (a sheet closing itself)
	//   current   a link row to the page being shown: aria-current="page", the label in the accent
	//   tone      the value's colour: 'muted' (default) | 'accent' | 'good' | 'bad' (text says it too: never colour alone)
	//   chevron   force the chevron on or off (default: on for a link row)
	//   expanded  an action row that shows or hides details under it: aria-expanded, the chevron turned down when open
	//   danger    an action row in red text (a destructive action that opens a confirm sheet)
	//   lead      a snippet before the label (an icon, a Face, a StageMark)
	//   trail     a snippet after the value (a Tag, a MasteryRing); not interactive inside a link or action row
	//   lang      the label's language (a word in the studied language)
	import type { Snippet } from 'svelte';
	import Icon from './Icon.svelte';

	let {
		label,
		sub,
		value,
		tone = 'muted',
		href,
		onclick,
		current = false,
		chevron,
		expanded,
		danger = false,
		disabled = false,
		lead,
		trail,
		lang
	}: {
		label: string;
		sub?: string;
		value?: string;
		tone?: 'muted' | 'accent' | 'good' | 'bad';
		href?: string;
		onclick?: (e: MouseEvent) => void;
		current?: boolean;
		chevron?: boolean;
		expanded?: boolean;
		danger?: boolean;
		disabled?: boolean;
		lead?: Snippet;
		trail?: Snippet;
		lang?: string;
	} = $props();

	const kind = $derived(href ? 'link' : onclick ? 'action' : 'info');
	const showChevron = $derived(chevron ?? kind === 'link');
</script>

{#snippet inner()}
	{#if lead}<span class="lead">{@render lead()}</span>{/if}
	<span class="text">
		<span class="label" {lang}>{label}</span>
		{#if sub}<span class="sub">{sub}</span>{/if}
	</span>
	{#if value}<span class="value {tone}">{value}</span>{/if}
	{#if trail}<span class="trail">{@render trail()}</span>{/if}
	{#if showChevron}<span class="chevron" class:open={expanded}><Icon name="forward" size={18} /></span>{/if}
{/snippet}

{#if kind === 'link'}
	<a
		class="row link"
		{href}
		{onclick}
		aria-current={current ? 'page' : undefined}
		aria-disabled={disabled ? 'true' : undefined}
	>
		{@render inner()}
	</a>
{:else if kind === 'action'}
	<button type="button" class="row action" class:danger {disabled} {onclick} aria-expanded={expanded}>
		{@render inner()}
	</button>
{:else}
	<div class="row info">{@render inner()}</div>
{/if}

<style>
	.chevron.open {
		transform: rotate(90deg);
	}
	.row {
		box-sizing: border-box;
		display: flex;
		align-items: center;
		gap: var(--space-3);
		width: 100%;
		min-height: var(--row-min);
		padding: var(--space-2) 0;
		border: 0;
		border-bottom: 1px solid var(--hair);
		background: transparent;
		color: var(--text);
		font: inherit;
		text-align: start;
		text-decoration: none;
	}
	.link,
	.action {
		cursor: pointer;
	}
	.link:hover .label,
	.action:hover:not(:disabled) .label {
		text-decoration: underline;
		text-underline-offset: 0.2em;
	}
	.link:focus-visible,
	.action:focus-visible {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}
	/* A word that does not fit the room beside the lead and the value is hyphenated in the text's language rather
	   than split anywhere ("Grammatik-punkt", not "Grammatikpu / nkt", #489). */
	.text {
		flex: 1;
		display: flex;
		flex-direction: column;
		gap: 1px;
		min-width: 0;
		hyphens: auto;
	}
	.label {
		font-size: 0.9375rem;
		font-weight: var(--weight-strong);
		line-height: var(--line-tight);
		/* A long name without a break (a group's, a user's) wraps instead of widening the page (#364). */
		overflow-wrap: anywhere;
	}
	.link[aria-current='page'] .label {
		color: var(--reading-accent);
	}
	.info .label {
		font-weight: var(--weight-regular);
	}
	.action .label {
		font-weight: var(--weight-bold);
	}
	.danger .label {
		color: var(--readable-bad);
	}
	.sub {
		overflow-wrap: anywhere;
		font-size: var(--font-size-xs);
		line-height: var(--line-body);
		color: var(--readable-muted);
	}
	.value {
		flex: none;
		max-width: 50%;
		font-size: var(--font-size-s);
		text-align: end;
		color: var(--readable-muted);
	}
	.accent {
		color: var(--reading-accent);
		font-weight: var(--weight-bold);
	}
	/* No readable "good" token: the readable Good grade (the grade colour at 4.5:1, else text). */
	.good {
		color: var(--readable-grade-good);
		font-weight: var(--weight-bold);
	}
	.bad {
		color: var(--readable-bad);
		font-weight: var(--weight-bold);
	}
	.lead,
	.trail,
	.chevron {
		flex: none;
		display: inline-flex;
		align-items: center;
	}
	.chevron {
		color: var(--readable-muted);
	}
	.action:disabled,
	.link[aria-disabled='true'] {
		cursor: not-allowed;
		pointer-events: none;
	}
	.action:disabled .label,
	.link[aria-disabled='true'] .label {
		color: var(--readable-muted);
	}
	@media (forced-colors: active) {
		.row {
			border-bottom-color: CanvasText;
		}
		.link:focus-visible,
		.action:focus-visible {
			outline-color: Highlight;
		}
		.link[aria-current='page'] .label {
			color: Highlight;
		}
	}
</style>
