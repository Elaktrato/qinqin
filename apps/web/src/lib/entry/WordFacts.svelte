<script lang="ts">
	// The line under a headword that names its grammar (#721), from the entry's `grammar` attr (ru-words,
	// docs/contracts/inflection/grammar.json): a noun's gender (in its gender colour with the Gender colours aid on, #429;
	// the name is always written, so colour is never the only cue), animacy, singular or plural only and indeclinable; a
	// verb's aspect and its aspect partner, a link to the partner's entry, shown only when the pairing is mutual
	// (aspectPartners.ts, R8.2). A language whose
	// gender aid is not `grammar` (German: its article line) or a word without grammar draws nothing.
	import { genderOf } from '#lib/aids/genders.ts';
	import { useVisualAids } from '#lib/aids/useAids.ts';
	import { search } from '#lib/api/search.ts';
	import StressedText from '#lib/components/StressedText.svelte';
	import { t } from '#lib/i18n/index.ts';
	import { studyLang } from '#lib/i18n/lang.ts';
	import { profileOf } from '#lib/languages/profiles.ts';
	import { pairPartner, type PartnerHit, type PartnerLink } from './aspectPartners';
	import { wordGrammarOf, type WordGender } from './wordGrammar';

	let {
		language,
		attrs,
		word,
		find = (written: string) => search(language, written, { kind: 'word' })
	}: {
		language: string;
		attrs: Readonly<Record<string, string>> | undefined;
		/** The headword (its written form or stressed spelling), which the partner's own list must name first. */
		word: string;
		/** A search of the study language for a partner's written form (a test passes its own). */
		find?: (written: string) => Promise<readonly PartnerHit[]>;
	} = $props();

	const view = useVisualAids();
	const grammar = $derived(profileOf(language).genderAid === 'grammar' ? wordGrammarOf(attrs) : null);
	const slot = $derived(genderOf(language, [], attrs));
	const lang = $derived(studyLang(language));

	const GENDER: Record<WordGender, () => string> = {
		m: () => t('entry.word.gender.masculine'),
		f: () => t('entry.word.gender.feminine'),
		n: () => t('entry.word.gender.neuter'),
		common: () => t('entry.word.gender.common')
	};

	/** The noun's facts after its gender, in the line's order. */
	const nounFacts = $derived.by(() => {
		const g = grammar;
		if (g === null || g.pos !== 'noun') return [];
		const out: string[] = [];
		if (g.animate !== null) out.push(g.animate ? t('entry.word.animate') : t('entry.word.inanimate'));
		if (g.number === 'singular-only') out.push(t('entry.word.singularOnly'));
		if (g.number === 'plural-only') out.push(t('entry.word.pluralOnly'));
		if (g.indeclinable) out.push(t('entry.word.indeclinable'));
		return out;
	});
	// A plural-only noun's gender is not shown: a learner never meets it (но́жницы).
	const gender = $derived(
		grammar?.pos === 'noun' && grammar.gender !== null && grammar.number !== 'plural-only'
			? GENDER[grammar.gender]()
			: null
	);
	const aspect = $derived.by(() => {
		if (grammar === null || grammar.pos !== 'verb' || grammar.aspect === null) return null;
		if (grammar.aspect === 'imperfective') return t('entry.word.aspect.imperfective');
		if (grammar.aspect === 'perfective') return t('entry.word.aspect.perfective');
		return t('entry.word.aspect.biaspectual');
	});
	const partnerLabel = $derived(
		grammar?.aspect === 'imperfective'
			? t('entry.word.partner.perfective')
			: grammar?.aspect === 'perfective'
				? t('entry.word.partner.imperfective')
				: null
	);

	// The partner appears once its entry is found and names this verb first in turn.
	let partner = $state.raw<PartnerLink | null>(null);
	$effect(() => {
		const list = aspect !== null && partnerLabel !== null ? (grammar?.aspectPartners ?? []) : [];
		const headword = word;
		partner = null;
		if (list.length === 0) return;
		let live = true;
		void pairPartner(headword, list, find).then((link) => {
			if (live) partner = link;
		});
		return () => {
			live = false;
		};
	});
	const genderColor = $derived(
		slot !== null && view.aids.genderColors ? (view.genderColors?.[slot] ?? undefined) : undefined
	);
</script>

{#if gender !== null || nounFacts.length > 0 || aspect !== null}
	<p class="word-facts" data-testid="word-facts">
		{#if gender !== null}<span
				class="fact gender"
				class:coloured={genderColor !== undefined}
				data-gender={slot}
				style:color={genderColor}
			>
				{gender}
			</span>{/if}{#each nounFacts as fact, i (i)}{#if gender !== null || i > 0}<span
					class="sep"
					aria-hidden="true"
				>
					{' · '}
				</span>{/if}<span class="fact">{fact}</span>{/each}{#if aspect !== null}<span class="fact">
				{aspect}
			</span>{#if partner !== null && partnerLabel !== null}<span class="sep" aria-hidden="true">
					{' · '}
				</span><span class="fact">
					{partnerLabel}
					<a href={partner.href} {lang}>
						<StressedText text={partner.text} stressed={partner.stressed} />
					</a>
				</span>{/if}{/if}
	</p>
{/if}

<style>
	.word-facts {
		margin: 0;
		color: var(--readable-muted);
	}
	.coloured {
		text-decoration-line: underline;
		text-decoration-thickness: 0.08em;
		text-underline-offset: 0.18em;
	}
	.coloured[data-gender='der'] {
		text-decoration-style: solid;
	}
	.coloured[data-gender='die'] {
		text-decoration-style: dashed;
	}
	.coloured[data-gender='das'] {
		text-decoration-style: dotted;
	}
	a {
		color: var(--text);
		text-decoration: none;
		box-shadow: inset 0 -1px 0 var(--line);
	}
	@media (forced-colors: active) {
		.coloured {
			color: CanvasText !important;
		}
	}
</style>
