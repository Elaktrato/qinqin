<script lang="ts">
	// A table of the Sources page: one row per pack, with its name, the note link, the language (or the columns
	// `head` and `cells` give instead), version, licence and attribution, then the columns `tailHead` and `tailCell`
	// give. It scrolls inside its own region, named by the section heading `labelledBy` and the word "table" (the
	// section is already a region with the heading's name, and two regions may not share one). On a phone each row
	// stacks into a block (name, then "Licence: …" lines), so no column is cut off at the screen's edge.
	import type { Snippet } from 'svelte';
	import { t } from '#lib/i18n/index.ts';
	import { languageLabel } from '#lib/languages/index.ts';
	import SourceText from '#lib/sources/SourceText.svelte';
	import { cjkLang } from '#lib/sources/notice.ts';
	import type { PackRow, PackTable } from '#lib/sources/sections.ts';

	let {
		table,
		labelledBy,
		notes = true,
		language = true,
		licenseHref = {},
		licenseRel,
		licenseReload = false,
		head,
		cells,
		tailHead,
		tailCell
	}: {
		table: PackTable;
		labelledBy: string;
		/** The column of note links (every table has it but the speech packs'). */
		notes?: boolean;
		/** The language column, when `head` and `cells` do not replace it. */
		language?: boolean;
		/** A licence linked to its text, by row key; `licenseRel` and `licenseReload` are the link's. */
		licenseHref?: Record<number, string>;
		licenseRel?: 'noopener' | 'noreferrer';
		licenseReload?: boolean;
		head?: Snippet;
		cells?: Snippet<[PackRow]>;
		tailHead?: Snippet;
		tailCell?: Snippet<[PackRow]>;
	} = $props();

	const uid = $props.id();
	const noteColumn = $derived(notes && table.notes.length > 0);
</script>

{#snippet cell(value: string, lang: string)}<SourceText {value} lang={cjkLang(value, lang)} />{/snippet}

<span id="{uid}-table" hidden>{t('sources.table')}</span>
<!-- svelte-ignore a11y_no_noninteractive_tabindex (a scrollable region is keyboard reachable, WCAG 2.1.1) -->
<div class="ui-table-scroll" tabindex="0" role="region" aria-labelledby="{labelledBy} {uid}-table">
	<table class="ui-table" aria-labelledby={labelledBy}>
		<thead>
			<tr>
				<th scope="col">{t('sources.col.name')}</th>
				<!-- The note link sits in a cell of its own, so the row header (announced
				     with every cell) holds only the pack name. -->
				{#if noteColumn}<th scope="col">
						<span class="visually-hidden">{t('sources.note')}</span>
					</th>{/if}
				{#if head}{@render head()}{:else if language}<th scope="col">
						{t('sources.col.language')}
					</th>{/if}
				<th scope="col">{t('sources.col.version')}</th>
				<th scope="col">{t('sources.license')}</th>
				<th scope="col">{t('sources.attribution')}</th>
				{@render tailHead?.()}
			</tr>
		</thead>
		<tbody>
			{#each table.rows as row (row.key)}
				<tr>
					<th scope="row" class="name">{@render cell(row.name, row.language)}</th>
					{#if noteColumn}
						<td class="note-cell">
							{#if row.noteId}<a href={`#${row.noteId}`}>
									{t('sources.note')}<span class="visually-hidden">
										{` ${t('sources.noteOn', { name: row.name })}`}
									</span>
								</a>{/if}
						</td>
					{/if}
					{#if cells}{@render cells(row)}{:else if language}<td
							role="cell"
							title={row.language}
							data-label={t('sources.col.language')}
						>
							{languageLabel(row.language)}
						</td>{/if}
					<td data-label={t('sources.col.version')}>{row.version}</td>
					<td class="licence" data-label={t('sources.license')}>
						{#if licenseHref[row.key]}
							<a
								href={licenseHref[row.key]}
								rel={licenseRel}
								data-sveltekit-reload={licenseReload ? '' : undefined}
							>
								{row.license}
							</a>
						{:else}
							{@render cell(row.license, row.language)}
						{/if}
					</td>
					<td class="attribution" data-label={t('sources.attribution')}>
						{@render cell(row.attribution, row.language)}
					</td>
					{@render tailCell?.(row)}
				</tr>
			{/each}
		</tbody>
	</table>
</div>

<style>
	.visually-hidden {
		position: absolute;
		width: 1px;
		height: 1px;
		overflow: hidden;
		clip-path: inset(50%);
		white-space: nowrap;
	}

	/* A wide table scrolls inside its own named region; no box (#106).
	   The row header keeps the cells' size and colour, not the column
	   header's label style, and wraps between words like the other cells.
	   It keeps room for about twenty characters a line, so a long pack name
	   takes two or three lines instead of five, and the minimums together
	   still fit the content column; on a phone the table scrolls inside its
	   region. */
	.name {
		min-inline-size: 12em;
		font-size: inherit;
		font-weight: var(--weight-strong);
		color: inherit;
	}

	/* A licence name ("Unicode License v3", "CC BY-SA 4.0") gets room for one
	   line; a longer licence wraps between words. */
	.licence {
		min-inline-size: 9em;
	}

	/* A long attribution wraps, URLs included, instead of widening the table
	   past the content column; the full text stays. */
	.attribution {
		min-inline-size: 10em;
		overflow-wrap: anywhere;
	}

	.note-cell {
		font-size: 0.85rem;
		white-space: nowrap;
	}

	/* A phone: one block per row instead of columns past the screen's edge (the Licence and Attribution columns were
	   out of sight). The column headers are left to screen readers; each cell says its column before its value. */
	@media (max-width: 719.98px) {
		/* :global, scoped under the region: a page's own columns (head, cells, tailHead, tailCell) stack too. */
		.ui-table-scroll :global(thead tr) {
			position: absolute;
			width: 1px;
			height: 1px;
			overflow: hidden;
			clip-path: inset(50%);
			white-space: nowrap;
		}

		.ui-table-scroll :global(:is(table, tbody, tr, th, td)) {
			display: block;
		}

		.ui-table-scroll :global(tbody tr) {
			display: grid;
			gap: var(--space-1);
			padding: var(--space-2) 0;
			border-bottom: 1px solid var(--hair);
		}

		.ui-table-scroll :global(:is(tbody th, tbody td)) {
			min-inline-size: 0;
			padding: 0;
			border-bottom: none;
		}

		.ui-table-scroll :global(td[data-label]::before) {
			content: attr(data-label) ': ';
			/* Screen readers have the column header already. */
			content: attr(data-label) ': ' / '';
			color: var(--readable-muted);
		}

		.note-cell:empty {
			display: none;
		}
	}

	/* Text links stay recognisable without colour (#106): accent text and an
	   underline; forced colours keep the underline and the system link colour. */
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
