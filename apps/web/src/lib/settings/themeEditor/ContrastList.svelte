<script lang="ts">
	// The contrast check of the theme editor (#311, docs/contracts/themes/contrast.json): every review pair with its
	// ratio, the minimum and the result in words (never by colour alone). A failing text pair (4.5:1) blocks saving; a
	// failing 3:1 pair (grades, accents) is a warning. Live: it follows the draft as it changes.
	import { t } from '#lib/i18n/index.ts';
	import { formatNumber } from '#lib/i18n/format.ts';
	import type { Check } from '#lib/theme/contrast.ts';
	import { MIN_TEXT } from '#lib/theme/contrast.ts';
	import { tokenLabel } from './labels';

	let { checks }: { checks: readonly Check[] } = $props();

	const ratio = (n: number) =>
		t('settings.themeEditor.ratio', {
			ratio: formatNumber(n, { minimumFractionDigits: 1, maximumFractionDigits: 2 })
		});

	function result(c: Check): string {
		if (c.pass) return t('settings.themeEditor.check.pass');
		return c.min >= MIN_TEXT ? t('settings.themeEditor.check.blocks') : t('settings.themeEditor.check.warns');
	}
</script>

<ul class="checks">
	{#each checks as c (`${c.fg}/${c.bg}`)}
		<li class:fail={!c.pass} class:blocks={!c.pass && c.min >= MIN_TEXT} data-pair="{c.fg}/{c.bg}">
			<span class="swatch" aria-hidden="true"></span>
			<span class="pair">{t('settings.themeEditor.pair', { fg: tokenLabel(c.fg), bg: tokenLabel(c.bg) })}</span>
			<span class="numbers">{ratio(c.ratio)} · {t('settings.themeEditor.needs', { ratio: ratio(c.min) })}</span>
			<span class="result">{result(c)}</span>
		</li>
	{/each}
</ul>

<style>
	.checks {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
	}
	li {
		display: grid;
		grid-template-columns: 0.75rem minmax(0, 1fr) auto;
		grid-template-areas:
			'swatch pair result'
			'swatch numbers numbers';
		column-gap: var(--space-2);
		padding: var(--space-2) 0;
		border-bottom: 1px solid var(--hair);
	}
	.swatch {
		grid-area: swatch;
		align-self: stretch;
		border-radius: 2px;
	}
	.fail .swatch {
		background: var(--warn);
	}
	.blocks .swatch {
		background: var(--bad);
	}
	.pair {
		grid-area: pair;
		overflow-wrap: anywhere;
	}
	.numbers {
		grid-area: numbers;
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
	.result {
		grid-area: result;
		font-weight: var(--weight-medium);
	}
	.blocks .result {
		color: var(--readable-bad);
	}
	@media (forced-colors: active) {
		.fail .swatch {
			background: CanvasText;
		}
	}
</style>
