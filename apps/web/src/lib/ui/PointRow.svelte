<script lang="ts">
	// A grammar point row (#491): stacked, so every row starts at the same left edge whatever the pattern's length:
	// the pattern (large, in the studied language), its meaning under it, then an optional note (smaller, muted). An
	// optional value ("due") sits before a fixed trailing slot that is the same width in every row and holds a muted
	// check when the point is done (`done` is the check's accessible name, e.g. "Done"; absent: the slot stays empty).
	// The whole row is one link; its name is what it shows (the pattern first, then the meaning, note, value and check).
	// Hidden romanisation is the caller's: the row shows no reading.
	//
	// API: <PointRow pattern href meaning? note? lang? value? tone? done? />
	//   lang   the pattern's language (ja, zh-Hans, …) when it is written in it
	//   tone   the value's colour: 'muted' (default) | 'accent' (the value says it in words too)
	import Icon from './Icon.svelte';

	let {
		pattern,
		href,
		meaning,
		note,
		lang,
		value,
		tone = 'muted',
		done
	}: {
		pattern: string;
		href: string;
		meaning?: string;
		note?: string;
		lang?: string;
		value?: string;
		tone?: 'muted' | 'accent';
		done?: string;
	} = $props();
</script>

<a class="point-row" {href}>
	<span class="text">
		<span class="pattern" {lang}>{pattern}</span>
		{#if meaning}<span class="meaning">{meaning}</span>{/if}
		{#if note}<span class="note">{note}</span>{/if}
	</span>
	{#if value}<span class="value {tone}">{value}</span>{/if}
	<span class="slot">
		{#if done}<span class="check"><Icon name="check" size="m" label={done} /></span>{/if}
	</span>
</a>

<style>
	.point-row {
		box-sizing: border-box;
		display: flex;
		align-items: center;
		gap: var(--space-3);
		width: 100%;
		min-height: var(--row-min);
		padding: var(--space-2) 0;
		border-bottom: 1px solid var(--hair);
		color: var(--text);
		text-align: start;
		text-decoration: none;
	}
	.point-row:hover .pattern {
		text-decoration: underline;
		text-underline-offset: 0.2em;
	}
	.point-row:focus-visible {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}
	.text {
		flex: 1;
		display: flex;
		flex-direction: column;
		min-width: 0;
	}
	.pattern {
		font-size: var(--font-size-m);
		font-weight: var(--weight-strong);
		line-height: var(--line-tight);
		overflow-wrap: anywhere;
	}
	.pattern[lang] {
		font-family: var(--font-hanzi);
	}
	.meaning {
		font-size: var(--font-size-s);
		line-height: var(--line-body);
		overflow-wrap: anywhere;
	}
	.note {
		font-size: var(--font-size-xs);
		line-height: var(--line-body);
		color: var(--readable-muted);
		overflow-wrap: anywhere;
	}
	.value {
		flex: none;
		max-width: 40%;
		font-size: var(--font-size-s);
		text-align: end;
		color: var(--readable-muted);
	}
	.accent {
		color: var(--reading-accent);
		font-weight: var(--weight-bold);
	}
	.slot {
		flex: none;
		display: inline-flex;
		align-items: center;
		justify-content: center;
		width: var(--icon-m);
	}
	.check {
		display: inline-flex;
		color: var(--readable-muted);
	}
	@media (forced-colors: active) {
		.point-row {
			border-bottom-color: CanvasText;
		}
		.point-row:focus-visible {
			outline-color: Highlight;
		}
	}
</style>
