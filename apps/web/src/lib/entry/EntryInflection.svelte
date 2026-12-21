<script lang="ts">
	// The entry page's Forms section: a word's inflection tables from its dictionary attrs
	// (docs/contracts/inflection/tables.json): a noun's declension (case rows, singular and plural columns; a Russian
	// adjective's gender and plural columns with its short form as the last row), a verb's conjugation (one small table
	// per tense with the study language's pronouns, then the imperative, a Portuguese verb's negative imperative and
	// gerund, the past participle and the perfect's auxiliary) and an adjective's comparison. Nothing renders when the attrs hold no table. With the Case colours aid
	// on (#429), each German case row is drawn in its case's colour; the row's name is the other cue.
	import { useVisualAids } from '#lib/aids/useAids.ts';
	import { t } from '#lib/i18n/index.ts';
	import { studyLang } from '#lib/i18n/lang.ts';
	import SectionHeading from '#lib/ui/SectionHeading.svelte';
	import {
		hasInflection,
		imperativePronounsOf,
		inflectionOf,
		pronounsOf,
		type Case,
		type GrammaticalNumber,
		type PersonForms,
		type Tense
	} from './inflection';

	let { attrs, language }: { attrs: Readonly<Record<string, string>>; language: string } = $props();

	const tables = $derived(inflectionOf(attrs));
	const lang = $derived(studyLang(language));
	const pronouns = $derived(pronounsOf(language));
	const imperativePronouns = $derived(imperativePronounsOf(language));
	const view = useVisualAids();
	const caseColor = (c: Case): string | undefined =>
		view.aids.caseColors ? (view.caseColors?.[c] ?? undefined) : undefined;

	// Literal keys (the catalogue lint): one label per case, number and tense.
	const CASE_LABEL: Record<Case, () => string> = {
		nominative: () => t('entry.inflection.case.nominative'),
		genitive: () => t('entry.inflection.case.genitive'),
		dative: () => t('entry.inflection.case.dative'),
		accusative: () => t('entry.inflection.case.accusative'),
		instrumental: () => t('entry.inflection.case.instrumental'),
		prepositional: () => t('entry.inflection.case.prepositional'),
		short: () => t('entry.inflection.case.short')
	};
	const NUMBER_LABEL: Record<GrammaticalNumber, () => string> = {
		singular: () => t('entry.inflection.number.singular'),
		masculine: () => t('entry.inflection.gender.masculine'),
		feminine: () => t('entry.inflection.gender.feminine'),
		neuter: () => t('entry.inflection.gender.neuter'),
		plural: () => t('entry.inflection.number.plural')
	};
	const TENSE_LABEL: Record<Tense, () => string> = {
		present: () => t('entry.inflection.tense.present'),
		future: () => t('entry.inflection.tense.future'),
		past: () => t('entry.inflection.tense.past'),
		perfect: () => t('entry.inflection.tense.perfect'),
		'subjunctive-ii': () => t('entry.inflection.tense.subjunctive'),
		preterite: () => t('entry.inflection.tense.preterite'),
		imperfect: () => t('entry.inflection.tense.imperfect'),
		pluperfect: () => t('entry.inflection.tense.pluperfect'),
		conditional: () => t('entry.inflection.tense.conditional'),
		'present-subjunctive': () => t('entry.inflection.tense.presentSubjunctive'),
		'imperfect-subjunctive': () => t('entry.inflection.tense.imperfectSubjunctive'),
		'future-subjunctive': () => t('entry.inflection.tense.futureSubjunctive'),
		'personal-infinitive': () => t('entry.inflection.tense.personalInfinitive')
	};
	const primary = $derived(language.toLowerCase().split('-')[0]);
	const german = $derived(primary === 'de');
	// Portuguese labels name the tense as Portugal's grammar does (#736): its present, future and imperative have labels
	// of their own, so German and Russian tables keep theirs.
	const portuguese = $derived(primary === 'pt');
	// The German simple past keeps its German name (Präteritum); another language's past is just the past.
	const tenseLabel = (tense: Tense): string => {
		if (tense === 'past' && !german) return t('entry.inflection.tense.pastPlain');
		if (portuguese && tense === 'present') return t('entry.inflection.tense.presentPt');
		if (portuguese && tense === 'future') return t('entry.inflection.tense.futurePt');
		return TENSE_LABEL[tense]();
	};
</script>

{#snippet forms(list: readonly string[])}
	{#each list as form, i (i)}{#if i > 0}<span class="sep" aria-hidden="true">{' / '}</span>{/if}<span {lang}>
			{form}
		</span>{/each}
{/snippet}

{#snippet imperative(rows: readonly PersonForms[])}
	{#each rows as row, i (row.person)}{#if i > 0}<span class="sep" aria-hidden="true">
				{' · '}
			</span>{/if}{@render forms(row.forms)}
		{#if imperativePronouns[row.person]}<span class="who" {lang}>
				({imperativePronouns[row.person]})
			</span>{/if}{/each}
{/snippet}

{#if hasInflection(tables)}
	<section class="section inflection" aria-labelledby="inflection-heading">
		<SectionHeading id="inflection-heading" text={t('entry.inflection.heading')} />
		{#if tables.declension}
			{@const d = tables.declension}
			<table class="grid">
				<caption>{t('entry.inflection.declension')}</caption>
				<thead>
					<tr>
						<th scope="col">{t('entry.inflection.case')}</th>
						{#each d.numbers as n (n)}<th scope="col">{NUMBER_LABEL[n]()}</th>{/each}
					</tr>
				</thead>
				<tbody>
					{#each d.rows as row (row.case)}
						<tr style:color={caseColor(row.case)} data-case={row.case}>
							<th scope="row" class="case">{CASE_LABEL[row.case]()}</th>
							{#each row.cells as cell, i (i)}<td>{@render forms(cell)}</td>{/each}
						</tr>
					{/each}
				</tbody>
			</table>
		{/if}
		{#if tables.conjugation}
			{@const c = tables.conjugation}
			<h3 class="sub">{t('entry.inflection.conjugation')}</h3>
			{#if c.tenses.length > 0}
				<div class="tenses">
					{#each c.tenses as tense (tense.tense)}
						<table class="grid">
							<caption>{tenseLabel(tense.tense)}</caption>
							<tbody>
								{#each tense.rows as row (row.person)}
									<tr>
										<th scope="row" {lang}>{pronouns[row.person] ?? ''}</th>
										<td>{@render forms(row.forms)}</td>
									</tr>
								{/each}
							</tbody>
						</table>
					{/each}
				</div>
			{/if}
			{#if c.imperative.length + c.negativeImperative.length + c.gerund.length + c.participle.length + c.auxiliary.length > 0}
				<dl class="facts">
					{#if c.imperative.length > 0}
						<dt>{portuguese ? t('entry.inflection.imperativePt') : t('entry.inflection.imperative')}</dt>
						<dd>{@render imperative(c.imperative)}</dd>
					{/if}
					{#if c.negativeImperative.length > 0}
						<dt>{t('entry.inflection.negativeImperative')}</dt>
						<dd>{@render imperative(c.negativeImperative)}</dd>
					{/if}
					{#if c.gerund.length > 0}
						<dt>{t('entry.inflection.gerund')}</dt>
						<dd>{@render forms(c.gerund)}</dd>
					{/if}
					{#if c.participle.length > 0}
						<dt>{portuguese ? t('entry.inflection.participlePt') : t('entry.inflection.participle')}</dt>
						<dd>{@render forms(c.participle)}</dd>
					{/if}
					{#if c.auxiliary.length > 0}
						<dt>{t('entry.inflection.auxiliary')}</dt>
						<dd>{@render forms(c.auxiliary)}</dd>
					{/if}
				</dl>
			{/if}
		{/if}
		{#if tables.comparison}
			{@const m = tables.comparison}
			<h3 class="sub">{t('entry.inflection.comparison')}</h3>
			<dl class="facts">
				{#if m.comparative.length > 0}
					<dt>{t('entry.inflection.comparative')}</dt>
					<dd>{@render forms(m.comparative)}</dd>
				{/if}
				{#if m.superlative.length > 0}
					<dt>{t('entry.inflection.superlative')}</dt>
					<dd>{@render forms(m.superlative)}</dd>
				{/if}
			</dl>
		{/if}
	</section>
{/if}

<style>
	.grid {
		border-collapse: collapse;
		margin-block-end: var(--space-3);
	}
	caption {
		text-align: start;
		font-weight: var(--weight-bold);
		padding-block-end: var(--space-1);
	}
	th,
	td {
		padding: var(--space-1) var(--space-3) var(--space-1) 0;
		text-align: start;
		vertical-align: baseline;
		border-block-end: 1px solid var(--line);
	}
	tr[style] th.case {
		color: inherit;
	}
	th {
		color: var(--readable-muted);
		font-size: var(--font-size-label);
		font-weight: var(--weight-regular);
		white-space: nowrap;
	}
	td {
		font-size: var(--font-size-m);
	}
	.sub {
		margin: var(--space-2) 0 var(--space-1);
		font-size: var(--font-size-m);
	}
	.tenses {
		display: flex;
		flex-wrap: wrap;
		column-gap: var(--space-5);
	}
	.facts {
		display: grid;
		grid-template-columns: max-content 1fr;
		gap: var(--space-1) var(--space-3);
		margin: 0 0 var(--space-3);
	}
	dt {
		color: var(--readable-muted);
		font-size: var(--font-size-label);
	}
	dd {
		margin: 0;
	}
	.sep,
	.who {
		color: var(--readable-muted);
	}
	@media (forced-colors: active) {
		/* The system picks the text colour; the row's case name stays the cue. */
		tr {
			color: CanvasText !important;
		}
	}
</style>
