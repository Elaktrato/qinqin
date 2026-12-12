<script lang="ts">
	// A list of credits on the Sources page (the app's own, a feature's, the speech engine's): each with its name and
	// link, licence and attribution, notice and the licence texts the app serves.
	import { t } from '#lib/i18n/index.ts';
	import SourceText from '#lib/sources/SourceText.svelte';
	import NoticeParagraphs from '#lib/sources/NoticeParagraphs.svelte';
	import type { CreditView } from '#lib/sources/sections.ts';

	let {
		credits,
		level,
		label,
		labelledBy
	}: {
		credits: CreditView[];
		level: 'h3' | 'h4';
		/** The list's name: a label, or the id of the heading that names it. */
		label?: string;
		labelledBy?: string;
	} = $props();
</script>

<ul class="credits" aria-label={label} aria-labelledby={labelledBy}>
	{#each credits as view (view.name)}
		<li class="credit">
			<svelte:element this={level} class="credit-name">
				{#if view.href}<a href={view.href} rel="noreferrer">{view.name}</a>{:else}{view.name}{/if}
			</svelte:element>
			{#if view.license || view.attribution}
				<dl class="facts">
					{#if view.license}
						<dt>{t('sources.license')}</dt>
						<dd><SourceText value={view.license} lang={view.lang} /></dd>
					{/if}
					{#if view.attribution}
						<dt>{t('sources.attribution')}</dt>
						<dd><SourceText value={view.attribution} lang={view.lang} /></dd>
					{/if}
				</dl>
			{/if}
			<div class="credit-notice"><NoticeParagraphs list={view.paragraphs} lang={view.lang} /></div>
			{#if view.licenseTexts.length > 0}
				<p class="license-texts">
					{#each view.licenseTexts as licence, i (licence.path)}{#if i > 0}{', '}{/if}<a
							href={licence.path}
							data-sveltekit-reload
						>
							{licence.label}
						</a>{/each}
				</p>
			{/if}
		</li>
	{/each}
</ul>

<style>
	.credits {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		gap: 0.8rem;
	}

	/* Credits are hairline rows, not a table and not a box (#106). */
	.credit {
		padding-block: var(--space-3);
		font-size: var(--font-size-s);
	}

	.credit + .credit {
		border-top: 1px solid var(--hair);
	}

	.credit-name {
		margin: 0 0 0.3rem;
		font-size: 1rem;
	}

	.facts {
		display: grid;
		grid-template-columns: max-content 1fr;
		gap: 0.15rem 0.7rem;
		margin: 0 0 0.4rem;
		font-size: 0.9rem;
	}

	.facts dt {
		color: var(--readable-muted);
	}

	.facts dd {
		margin: 0;
		overflow-wrap: anywhere;
	}

	.license-texts {
		margin: 0.4rem 0 0;
		font-size: 0.9rem;
	}

	a {
		color: var(--reading-accent);
		text-decoration: underline;
		text-underline-offset: 0.15em;
	}

	@media (forced-colors: active) {
		a {
			color: LinkText;
		}
	}
</style>
