<script lang="ts">
	// Loading (v0.11.0 design §5 "States"): a few grey lines in the content's shape where the content will be, never
	// a whole-screen spinner. Rows (a list: a line and a shorter sub line each), text (a paragraph of lines) or a
	// grid (tiles). Announced once as "Loading…" (a status with hidden text); the lines are decoration. A slow soft
	// pulse that stops under reduced motion.
	//
	// API: <Skeleton shape? count? label? />
	//   shape  'rows' (default) | 'text' | 'grid'
	//   count  how many rows, lines or tiles (default 3)
	//   label  the announced text (default "Loading…")
	import { t } from '#lib/i18n/index.ts';

	let {
		shape = 'rows',
		count = 3,
		label
	}: { shape?: 'rows' | 'text' | 'grid'; count?: number; label?: string } = $props();

	const items = $derived(Array.from({ length: Math.max(1, count) }, (_, i) => i));
</script>

<div class="skeleton {shape}" role="status" aria-busy="true">
	<span class="visually-hidden">{label ?? t('app.loading')}</span>
	{#each items as i (i)}
		{#if shape === 'rows'}
			<span class="row" aria-hidden="true"><span class="line long"></span><span class="line short"></span></span>
		{:else if shape === 'grid'}
			<span class="tile" aria-hidden="true"></span>
		{:else}
			<span class="line" class:short={i === items.length - 1} aria-hidden="true"></span>
		{/if}
	{/each}
</div>

<style>
	.skeleton {
		display: grid;
		gap: var(--space-2);
	}
	.grid {
		grid-template-columns: repeat(3, minmax(0, 1fr));
		gap: var(--space-4);
	}
	.row {
		display: grid;
		gap: 0.375rem;
		align-content: center;
		min-height: var(--row-min);
		border-bottom: 1px solid var(--hair);
	}
	.line,
	.tile {
		display: block;
		border-radius: 4px;
		background: var(--raised);
		animation: pulse 1.6s var(--ease-standard) infinite alternate;
	}
	.line {
		height: 0.75rem;
	}
	.long {
		width: 62%;
	}
	.short {
		width: 38%;
	}
	.row .short {
		height: 0.5rem;
	}
	.tile {
		height: 5rem;
		border-radius: var(--radius-large);
	}
	@keyframes pulse {
		to {
			background: var(--hair);
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.line,
		.tile {
			animation: none;
		}
	}
	@media (forced-colors: active) {
		.line,
		.tile {
			border: 1px solid GrayText;
		}
	}
</style>
