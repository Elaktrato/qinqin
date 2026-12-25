<script lang="ts">
	// The line under a headword that names its grammar (#721), from the entry's `grammar` attr (ru-words, pt-words,
	// docs/contracts/inflection/grammar.json): a noun's gender (in its gender colour with the Gender colours aid on, #429;
	// the name is always written, so colour is never the only cue), animacy, singular or plural only and indeclinable; a
	// verb's aspect and its aspect partner, a link to the partner's entry, shown only when the pairing is mutual
	// (aspectPartners.ts, R8.2). A Portuguese word (#745) adds its plural and feminine forms (an adjective with one form
	// for both genders says so), and leads with its variety: a word or spelling of Brazil, or a spelling from before 1990,
	// with the headword of Portugal it names linked to its entry (variety.ts). A Spanish word (#207) does the same with
	// es-words' forms and a word or spelling of Latin America or an old spelling, an English word with a word or spelling
	// of North America and, last, its American IPA where it differs from the British one (en-words' attr ipaUS), and a
	// French word with a regional label, a regional form naming the word it stands for. A language whose gender aid is not
	// `grammar` (German: its article line) or a word without grammar or variety draws nothing.
	import { genderOf } from '#lib/aids/genders.ts';
	import { useVisualAids } from '#lib/aids/useAids.ts';
	import { search } from '#lib/api/search.ts';
	import StressedText from '#lib/components/StressedText.svelte';
	import { t } from '#lib/i18n/index.ts';
	import { readingLang, studyLang } from '#lib/i18n/lang.ts';
	import { profileOf } from '#lib/languages/profiles.ts';
	import Msg from '#lib/ui/Msg.svelte';
	import { pairPartner, type PartnerHit, type PartnerLink } from './aspectPartners';
	import { entryVariety, spellingHref, type VarietyLabel } from './variety';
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
		/** A search of the study language for a partner's or a spelling's written form (a test passes its own). */
		find?: (written: string) => Promise<readonly PartnerHit[]>;
	} = $props();

	const view = useVisualAids();
	const grammar = $derived(profileOf(language).genderAid === 'grammar' ? wordGrammarOf(attrs) : null);
	const slot = $derived(genderOf(language, [], attrs));
	const lang = $derived(studyLang(language));
	const variety = $derived(entryVariety(attrs));

	const GENDER: Record<WordGender, () => string> = {
		m: () => t('entry.word.gender.masculine'),
		f: () => t('entry.word.gender.feminine'),
		n: () => t('entry.word.gender.neuter'),
		common: () => t('entry.word.gender.common')
	};
	const VARIETY: Record<VarietyLabel, () => string> = {
		brazil: () => t('entry.word.variety.brazil'),
		brazilianSpelling: () => t('entry.word.variety.brazilianSpelling'),
		pre1990: () => t('entry.word.variety.pre1990'),
		latinAmerica: () => t('entry.word.variety.latinAmerica'),
		latinAmericanSpelling: () => t('entry.word.variety.latinAmericanSpelling'),
		oldSpelling: () => t('entry.word.variety.oldSpelling'),
		otherSpelling: () => t('entry.word.variety.otherSpelling'),
		northAmerica: () => t('entry.word.variety.northAmerica'),
		americanSpelling: () => t('entry.word.variety.americanSpelling'),
		regional: () => t('entry.word.variety.regional'),
		regionalSpelling: () => t('entry.word.variety.regionalSpelling')
	};
	/** The American IPA of an English word, where it differs from the British reading. */
	const ipaUS = $derived(attrs?.ipaUS?.trim() || null);

	/** One fact of the line: plain text, or a message whose <word> is study text. */
	type Fact =
		| { kind: 'text'; text: string }
		| {
				kind: 'forms';
				key: 'entry.word.forms.plural' | 'entry.word.forms.feminine' | 'entry.word.forms.femininePlural';
				forms: string;
		  };

	/** The facts before the gender: the variety label (#745). */
	const before = $derived<Fact[]>(variety.label === null ? [] : [{ kind: 'text', text: VARIETY[variety.label]() }]);

	/** The noun's or adjective's facts after its gender, in the line's order. */
	const after = $derived.by((): Fact[] => {
		const g = grammar;
		if (g === null || (g.pos !== 'noun' && g.pos !== 'adjective')) return [];
		const out: Fact[] = [];
		if (g.pos === 'noun') {
			if (g.animate !== null)
				out.push({ kind: 'text', text: g.animate ? t('entry.word.animate') : t('entry.word.inanimate') });
			if (g.number === 'singular-only') out.push({ kind: 'text', text: t('entry.word.singularOnly') });
			if (g.number === 'plural-only') out.push({ kind: 'text', text: t('entry.word.pluralOnly') });
			if (g.indeclinable) out.push({ kind: 'text', text: t('entry.word.indeclinable') });
		}
		if (g.pos === 'adjective' && g.uniform) out.push({ kind: 'text', text: t('entry.word.uniform') });
		// A noun's feminine (cão: cadela) is another word, after its plural; an adjective's feminine comes first.
		const feminine: Fact[] =
			g.feminine.length > 0
				? [{ kind: 'forms', key: 'entry.word.forms.feminine', forms: g.feminine.join(', ') }]
				: [];
		if (g.pos === 'adjective') out.push(...feminine);
		if (g.plural.length > 0)
			out.push({ kind: 'forms', key: 'entry.word.forms.plural', forms: g.plural.join(', ') });
		if (g.pos === 'noun') out.push(...feminine);
		if (g.pos === 'adjective' && g.femininePlural.length > 0)
			out.push({ kind: 'forms', key: 'entry.word.forms.femininePlural', forms: g.femininePlural.join(', ') });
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

	// The headword of Portugal (or Spain, #207) an entry spells another way: named at once, linked once its entry is
	// found (#745).
	const spellingKey = $derived(
		variety.spelling === null
			? null
			: variety.label === 'pre1990' || variety.label === 'oldSpelling'
				? 'entry.word.spelling.today'
				: variety.label === 'otherSpelling'
					? 'entry.word.spelling.usual'
					: variety.label === 'latinAmericanSpelling'
						? 'entry.word.spelling.inSpain'
						: variety.label === 'americanSpelling'
							? 'entry.word.spelling.inBritain'
							: variety.label === 'regionalSpelling'
								? 'entry.word.spelling.for'
								: 'entry.word.spelling.inPortugal'
	);
	let spellingLink = $state<string | null>(null);
	$effect(() => {
		const spelling = variety.spelling;
		spellingLink = null;
		if (spelling === null) return;
		let live = true;
		void spellingHref(spelling, find).then((href) => {
			if (live) spellingLink = href;
		});
		return () => {
			live = false;
		};
	});
	const genderColor = $derived(
		slot !== null && view.aids.genderColors ? (view.genderColors?.[slot] ?? undefined) : undefined
	);
	const grammarShown = $derived(
		before.length > 0 || spellingKey !== null || gender !== null || after.length > 0 || aspect !== null
	);
	const shown = $derived(grammarShown || ipaUS !== null);
</script>

{#snippet studied(text: string)}<span {lang}>{text}</span>{/snippet}
{#snippet linked(text: string)}{#if spellingLink !== null}<a href={spellingLink} {lang}>{text}</a>{:else}<span {lang}>
			{text}
		</span>{/if}{/snippet}
{#snippet ipa(text: string)}<span lang={readingLang('ipa', language)}>{text}</span>{/snippet}
{#snippet sep()}<span class="sep" aria-hidden="true">{' · '}</span>{/snippet}
{#snippet fact(f: Fact)}<span class="fact">
		{#if f.kind === 'text'}{f.text}{:else}<Msg key={f.key} args={{ forms: f.forms }} word={studied} />{/if}
	</span>{/snippet}

{#if shown}
	<p class="word-facts" data-testid="word-facts">
		{#each before as f, i (i)}{#if i > 0}{@render sep()}{/if}{@render fact(
				f
			)}{/each}{#if spellingKey !== null && variety.spelling !== null}{#if before.length > 0}{@render sep()}{/if}<span
				class="fact"
			>
				<Msg key={spellingKey} args={{ word: variety.spelling }} word={linked} />
			</span>{/if}{#if gender !== null}{#if before.length > 0 || spellingKey !== null}{@render sep()}{/if}<span
				class="fact gender"
				class:coloured={genderColor !== undefined}
				data-gender={slot}
				style:color={genderColor}
			>
				{gender}
			</span>{/if}{#each after as f, i (i)}{#if gender !== null || before.length > 0 || spellingKey !== null || i > 0}{@render sep()}{/if}{@render fact(
				f
			)}{/each}{#if aspect !== null}<span class="fact">
				{aspect}
			</span>{#if partner !== null && partnerLabel !== null}{@render sep()}<span class="fact">
					{partnerLabel}
					<a href={partner.href} {lang}>
						<StressedText text={partner.text} stressed={partner.stressed} />
					</a>
				</span>{/if}{/if}{#if ipaUS !== null}{#if grammarShown}{@render sep()}{/if}<span class="fact">
				<Msg key="entry.word.ipaUS" args={{ ipa: ipaUS }} word={ipa} />
			</span>{/if}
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
