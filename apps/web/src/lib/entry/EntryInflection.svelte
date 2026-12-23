<script lang="ts">
	// The entry page's Forms section: a word's inflection tables from its dictionary attrs
	// (docs/contracts/inflection/tables.json): a noun's declension (case rows, singular and plural columns; a Russian
	// adjective's gender and plural columns with its short form as the last row), a verb's conjugation (one small table
	// per tense with the study language's pronouns, then the imperative, a Portuguese verb's negative imperative and
	// gerund, the past participle and the perfect's auxiliary) and an adjective's comparison. Nothing renders when the attrs hold no table. With the Case colours aid
	// on (#429), each case row (German's four, Russian's six, #721) is drawn in its case's colour; the row's name is the
	// other cue. The tables are folded under their heading until the person opens them (#721: the word page shows the
	// word first). A Russian form's stress is drawn over its vowel (StressedText, plan ruling R7.1), so a copied form is
	// plain; a past by gender gets a note that it agrees with the subject, an imperfective verb one on its compound
	// future (бу́ду + infinitive, which the tables do not hold), both with the word's own forms (R2's teacher review). A
	// Portuguese verb's vós rows are folded as archaic or regional until asked for (#745); a Spanish verb's tables (#207)
	// keep vosotros, which Spain teaches, and name their tenses as Spain's grammar does.
	import { colourOfCase } from '#lib/aids/cases.ts';
	import { useVisualAids } from '#lib/aids/useAids.ts';
	import StressedText from '#lib/components/StressedText.svelte';
	import { t } from '#lib/i18n/index.ts';
	import { studyLang } from '#lib/i18n/lang.ts';
	import { hasInWordReadings } from '#lib/languages/profiles.ts';
	import { stripReading } from '#lib/languages/stress.ts';
	import Button from '#lib/ui/Button.svelte';
	import Msg from '#lib/ui/Msg.svelte';
	import SectionHeading from '#lib/ui/SectionHeading.svelte';
	import { wordGrammarOf } from './wordGrammar';
	import {
		hasInflection,
		imperativePronounsOf,
		inflectionOf,
		pronounsOf,
		pastAgreementOf,
		compoundFutureOf,
		foldedPersonsOf,
		type Case,
		type GrammaticalNumber,
		type PersonForms,
		type Tense
	} from './inflection';

	let {
		attrs,
		language,
		word = ''
	}: {
		attrs: Readonly<Record<string, string>>;
		language: string;
		/** The headword as the entry gives it (a Russian verb's stressed infinitive), for the compound future's note. */
		word?: string;
	} = $props();

	const id = $props.id();
	let open = $state(false);
	// European Portuguese vós (#745): folded as archaic or regional, its rows shown when asked for.
	let unfolded = $state(false);
	const tables = $derived(inflectionOf(attrs));
	const stressed = $derived(hasInWordReadings(language));
	const past = $derived(pastAgreementOf(tables, language, word));
	const future = $derived(compoundFutureOf(tables, wordGrammarOf(attrs), language, word));
	const lang = $derived(studyLang(language));
	const pronouns = $derived(pronounsOf(language));
	const imperativePronouns = $derived(imperativePronounsOf(language));
	const folded = $derived(foldedPersonsOf(language));
	const hasFolded = $derived(
		tables.conjugation !== null &&
			[
				...tables.conjugation.tenses.flatMap((x) => x.rows),
				...tables.conjugation.imperative,
				...tables.conjugation.negativeImperative
			].some((row) => folded.includes(row.person))
	);
	/** The rows shown: a folded person's only once unfolded. */
	const rowsOf = (rows: readonly PersonForms[]): readonly PersonForms[] =>
		unfolded ? rows : rows.filter((row) => !folded.includes(row.person));
	const foldedPronoun = $derived(folded.map((p) => pronouns[p] ?? '').join(', '));
	const view = useVisualAids();
	const caseColor = (c: Case): string | undefined =>
		view.aids.caseColors ? colourOfCase(view.caseColors, c) : undefined;

	// Literal keys (the catalogue lint): one label per case, number and tense.
	const CASE_LABEL: Record<Case, () => string> = {
		nominative: () => t('entry.inflection.case.nominative'),
		// Japanese grammars of Russian name the genitive their own way (the ja reviewers chose, #721).
		genitive: () => (russian ? t('entry.inflection.case.genitiveRu') : t('entry.inflection.case.genitive')),
		dative: () => t('entry.inflection.case.dative'),
		accusative: () => t('entry.inflection.case.accusative'),
		instrumental: () => t('entry.inflection.case.instrumental'),
		prepositional: () => t('entry.inflection.case.prepositional'),
		locative: () => t('entry.inflection.case.locative'),
		vocative: () => t('entry.inflection.case.vocative'),
		short: () => t('entry.inflection.case.short')
	};
	const NUMBER_LABEL: Record<GrammaticalNumber, () => string> = {
		singular: () => t('entry.inflection.number.singular'),
		masculine: () => t('entry.inflection.gender.masculine'),
		feminine: () => t('entry.inflection.gender.feminine'),
		neuter: () => t('entry.inflection.gender.neuter'),
		plural: () => t('entry.inflection.number.plural'),
		'masculine-plural': () => t('entry.inflection.number.masculinePlural'),
		'feminine-plural': () => t('entry.inflection.number.femininePlural')
	};
	const TENSE_LABEL: Record<Tense, () => string> = {
		present: () => t('entry.inflection.tense.present'),
		future: () => t('entry.inflection.tense.future'),
		past: () => t('entry.inflection.tense.past'),
		'past-frequentative': () => t('entry.inflection.tense.pastFrequentative'),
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
	const russian = $derived(primary === 'ru');
	// Portuguese labels name the tense as Portugal's grammar does (#736): its present, future and imperative have labels
	// of their own, so German and Russian tables keep theirs.
	const portuguese = $derived(primary === 'pt');
	// Spanish labels name the tense as Spain's grammar does (#207, Spanish plan S6: pretérito indefinido, not
	// Portugal's pretérito perfeito); its imperative, gerund and participle have labels of their own too.
	const spanish = $derived(primary === 'es');
	const TENSE_LABEL_ES: Partial<Record<Tense, () => string>> = {
		present: () => t('entry.inflection.tense.presentEs'),
		preterite: () => t('entry.inflection.tense.preteriteEs'),
		imperfect: () => t('entry.inflection.tense.imperfectEs'),
		future: () => t('entry.inflection.tense.futureEs'),
		conditional: () => t('entry.inflection.tense.conditionalEs'),
		'present-subjunctive': () => t('entry.inflection.tense.presentSubjunctiveEs'),
		'imperfect-subjunctive': () => t('entry.inflection.tense.imperfectSubjunctiveEs'),
		'future-subjunctive': () => t('entry.inflection.tense.futureSubjunctiveEs')
	};
	// The German simple past keeps its German name (Präteritum); another language's past is just the past.
	const tenseLabel = (tense: Tense): string => {
		const es = spanish ? TENSE_LABEL_ES[tense] : undefined;
		if (es !== undefined) return es();
		if (tense === 'past' && !german) return t('entry.inflection.tense.pastPlain');
		if (portuguese && tense === 'present') return t('entry.inflection.tense.presentPt');
		if (portuguese && tense === 'future') return t('entry.inflection.tense.futurePt');
		return TENSE_LABEL[tense]();
	};
</script>

{#snippet form(text: string)}{#if stressed}<StressedText
			text={stripReading(language, text)}
			stressed={text}
		/>{:else}{text}{/if}{/snippet}

{#snippet forms(list: readonly string[])}
	{#each list as one, i (i)}{#if i > 0}<span class="sep" aria-hidden="true">{' / '}</span>{/if}<span {lang}>
			{@render form(one)}
		</span>{/each}
{/snippet}

{#snippet studied(text: string)}<span {lang}>{@render form(text)}</span>{/snippet}

{#snippet imperative(rows: readonly PersonForms[])}
	{#each rowsOf(rows) as row, i (row.person)}{#if i > 0}<span class="sep" aria-hidden="true">
				{' · '}
			</span>{/if}{@render forms(row.forms)}
		{#if imperativePronouns[row.person]}<span class="who" {lang}>
				({imperativePronouns[row.person]})
			</span>{/if}{/each}
{/snippet}

{#snippet toggle()}<Button
		variant="plain"
		aria-expanded={open}
		aria-controls="{id}-tables"
		onclick={() => (open = !open)}
	>
		{open ? t('entry.inflection.hide') : t('entry.inflection.show')}
	</Button>{/snippet}

{#if hasInflection(tables)}
	<section class="section inflection" aria-labelledby="inflection-heading">
		<SectionHeading id="inflection-heading" text={t('entry.inflection.heading')} actions={toggle} />
		<div id="{id}-tables" hidden={!open}>
			{#if open}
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
					{#if hasFolded}
						<p class="unfold">
							<Button variant="plain" aria-expanded={unfolded} onclick={() => (unfolded = !unfolded)}>
								{unfolded
									? t('entry.inflection.hidePerson', { pronoun: foldedPronoun })
									: t('entry.inflection.showPerson', { pronoun: foldedPronoun })}
							</Button>
						</p>
					{/if}
					{#if c.tenses.length > 0}
						<div class="tenses">
							{#each c.tenses as tense (tense.tense)}
								<div class="tense">
									<table class="grid">
										<caption>{tenseLabel(tense.tense)}</caption>
										<tbody>
											{#each rowsOf(tense.rows) as row (row.person)}
												<tr>
													<th scope="row" {lang}>
														{#if stressed}<StressedText
																text={stripReading(
																	language,
																	pronouns[row.person] ?? ''
																)}
																stressed={pronouns[row.person] ?? ''}
															/>{:else}{pronouns[row.person] ?? ''}{/if}
													</th>
													<td>{@render forms(row.forms)}</td>
												</tr>
											{/each}
										</tbody>
									</table>
									{#if tense.tense === 'past' && past}
										<p class="note" data-testid="past-note">
											<Msg
												key="entry.inflection.pastAgreement"
												args={{
													masculine: past.masculine,
													feminine: past.feminine,
													plural: past.plural
												}}
												word={studied}
											/>
										</p>
									{/if}
								</div>
							{/each}
						</div>
					{/if}
					{#if future}
						<p class="note" data-testid="future-note">
							<Msg
								key="entry.inflection.compoundFuture"
								args={{ aux: future.aux, example: future.example }}
								word={studied}
							/>
						</p>
					{/if}
					{#if c.imperative.length + c.negativeImperative.length + c.gerund.length + c.participle.length + c.auxiliary.length > 0}
						<dl class="facts">
							{#if c.imperative.length > 0}
								<dt>
									{spanish
										? t('entry.inflection.imperativeEs')
										: portuguese
											? t('entry.inflection.imperativePt')
											: t('entry.inflection.imperative')}
								</dt>
								<dd>{@render imperative(c.imperative)}</dd>
							{/if}
							{#if c.negativeImperative.length > 0}
								<dt>{t('entry.inflection.negativeImperative')}</dt>
								<dd>{@render imperative(c.negativeImperative)}</dd>
							{/if}
							{#if c.gerund.length > 0}
								<dt>{spanish ? t('entry.inflection.gerundEs') : t('entry.inflection.gerund')}</dt>
								<dd>{@render forms(c.gerund)}</dd>
							{/if}
							{#if c.participle.length > 0}
								<dt>
									{spanish
										? t('entry.inflection.participleEs')
										: portuguese
											? t('entry.inflection.participlePt')
											: t('entry.inflection.participle')}
								</dt>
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
			{/if}
		</div>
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
	.unfold {
		margin: 0 0 var(--space-1);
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
	.note {
		max-width: 22rem;
		margin: 0 0 var(--space-3);
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
	@media (forced-colors: active) {
		/* The system picks the text colour; the row's case name stays the cue. */
		tr {
			color: CanvasText !important;
		}
	}
</style>
