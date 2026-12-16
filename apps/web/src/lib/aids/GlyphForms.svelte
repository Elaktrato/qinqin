<script lang="ts">
	// A character's historical forms (#312): oracle bone, bronze, seal and clerical script drawings in a row, oldest
	// first, each labelled with its script and period and credited with its author, licence and Wikimedia Commons
	// file page. A drawing is built from DOM nodes by svgElement (the picture gate again, never markup); one the gate
	// refuses is left out. Black is drawn in currentColor (themeSvg, as for the pictures, and a drawing without its own
	// fill), so a drawing takes the theme's text colour also in an uploaded pack.
	import { themeSvg } from '#lib/api/images.ts';
	import { svgElement } from '#lib/api/svg.ts';
	import { t } from '#lib/i18n/index.ts';
	import { studyLang } from '#lib/i18n/lang.ts';
	import { SCRIPT_KEYS, scopeSvgIds, type GlyphForm } from '#lib/origins/glyphForms.ts';
	import { licenseUrl } from '#lib/sources/licenses.ts';
	import Msg from '#lib/ui/Msg.svelte';

	let {
		forms,
		written,
		language
	}: {
		forms: GlyphForm[];
		/** The entry's headword: a drawing of another character (a variant) says which. */
		written: string;
		language: string;
	} = $props();

	// Ids are scoped per instance and drawing: the drawings of one row may come from different packs, and the same
	// character can be shown twice on a page.
	const uid = $props.id();
	const shown = $derived(
		forms.flatMap((f) => {
			const el = svgElement(themeSvg(f.svg));
			return el ? [{ form: f, el: scopeSvgIds(el, `${uid}-${f.script}-`), licence: licenseUrl(f.license) }] : [];
		})
	);

	/** Svelte action: puts the checked drawing into the node. */
	function draw(node: HTMLElement, el: Element) {
		node.replaceChildren(el);
		return { update: (next: Element) => node.replaceChildren(next) };
	}
</script>

{#if shown.length > 0}
	<ul class="forms" aria-label={t('entry.origin.forms')} data-testid="glyph-forms">
		{#each shown as item (item.form.script)}
			<li>
				<span
					class="drawing"
					role="img"
					aria-label={t('entry.origin.formOf', {
						script: t(SCRIPT_KEYS[item.form.script].name),
						char: item.form.of
					})}
					lang={studyLang(language)}
					use:draw={item.el}
				></span>
				<span class="script">{t(SCRIPT_KEYS[item.form.script].name)}</span>
				<small class="period">{t(SCRIPT_KEYS[item.form.script].period)}</small>
				{#if item.form.of !== written}<small class="period">
						{t('entry.origin.drawnFor', { char: item.form.of })}
					</small>{/if}
				<small class="credit">
					<Msg key="entry.origin.formCredit" args={{ author: item.form.author, license: item.form.license }}>
						{#snippet link(text: string)}<a href={item.form.page} target="_blank" rel="noopener noreferrer">
								{text}
							</a>{/snippet}
						{#snippet licence(text: string)}{#if item.licence}<a
									href={item.licence}
									target="_blank"
									rel="noopener noreferrer"
								>
									{text}
								</a>{:else}{text}{/if}{/snippet}
					</Msg>
				</small>
			</li>
		{/each}
	</ul>
{/if}

<style>
	.forms {
		margin: 0;
		padding: 0;
		list-style: none;
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-3) var(--space-4);
	}

	.forms li {
		display: grid;
		justify-items: center;
		align-content: start;
		gap: var(--space-1);
		inline-size: 7.5rem;
		min-width: 0;
		text-align: center;
	}

	.drawing {
		display: block;
		inline-size: 4rem;
		block-size: 4rem;
		color: var(--text);
	}

	.drawing :global(svg) {
		inline-size: 100%;
		block-size: 100%;
	}

	.drawing :global(svg:not([fill])) {
		fill: currentColor;
	}

	.script {
		font-size: var(--font-size-label);
		font-weight: var(--weight-medium);
	}

	.period,
	.credit {
		font-size: var(--font-size-xs);
		color: var(--readable-muted);
		overflow-wrap: anywhere;
	}

	.credit a {
		color: inherit;
	}
</style>
