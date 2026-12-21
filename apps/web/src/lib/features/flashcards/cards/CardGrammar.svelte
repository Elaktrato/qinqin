<script lang="ts">
	// A Russian word's gender or aspect on a card, compactly (#721): a short mark beside the word (m, f, n, m/f, or pl for
	// a plural-only noun; impf, pf)
	// whose full name (the word page's, WordFacts) is its tooltip and what a screen reader says. A noun's mark is in its
	// gender colour with the Gender colours aid on (#429), with the gender's underline style. Nothing for a word without
	// grammar, another part of speech, or a language whose gender aid is not `grammar`.
	import { genderOf } from '#lib/aids/genders.ts';
	import { useVisualAids } from '#lib/aids/useAids.ts';
	import { wordGrammarOf } from '#lib/entry/wordGrammar.ts';
	import { getLanguage, t } from '#lib/i18n/index.ts';
	import { profileOf } from '#lib/languages/profiles.ts';

	let { language, attrs }: { language: string; attrs: Readonly<Record<string, string>> | undefined } = $props();

	const view = useVisualAids();
	const grammar = $derived(profileOf(language).genderAid === 'grammar' ? wordGrammarOf(attrs) : null);
	const slot = $derived(genderOf(language, [], attrs));
	const mark = $derived.by((): { short: string; name: string } | null => {
		// A plural-only noun has no gender (но́жницы), a common-gender one is either (сирота́): neither is coloured.
		if (grammar?.pos === 'noun' && grammar.number === 'plural-only')
			return { short: t('flashcards.card.pluralOnly'), name: t('entry.word.pluralOnly') };
		if (grammar?.pos === 'noun' && grammar.gender === 'common')
			return { short: t('flashcards.card.gender.common'), name: t('entry.word.gender.common') };
		if (grammar?.pos === 'noun' && slot !== null) {
			if (slot === 'der')
				return { short: t('flashcards.card.gender.masculine'), name: t('entry.word.gender.masculine') };
			if (slot === 'die')
				return { short: t('flashcards.card.gender.feminine'), name: t('entry.word.gender.feminine') };
			return { short: t('flashcards.card.gender.neuter'), name: t('entry.word.gender.neuter') };
		}
		if (grammar?.pos === 'verb') {
			if (grammar.aspect === 'imperfective')
				return {
					short: t('flashcards.card.aspect.imperfective'),
					name: t('entry.word.aspect.imperfective')
				};
			if (grammar.aspect === 'perfective')
				return { short: t('flashcards.card.aspect.perfective'), name: t('entry.word.aspect.perfective') };
			if (grammar.aspect === 'biaspectual')
				return { short: t('flashcards.card.aspect.biaspectual'), name: t('entry.word.aspect.biaspectual') };
		}
		return null;
	});
	const color = $derived(
		slot !== null && grammar?.pos === 'noun' && view.aids.genderColors
			? (view.genderColors?.[slot] ?? undefined)
			: undefined
	);
</script>

<!-- A space before the mark only when there is one, so a word without grammar keeps its text as it was. -->
{#if mark !== null}{' '}<span
		class="card-grammar"
		class:coloured={color !== undefined}
		data-gender={grammar?.pos === 'noun' ? slot : undefined}
		data-testid="card-grammar"
		lang={getLanguage()}
		title={mark.name}
		style:color
	>
		<span aria-hidden="true">{mark.short}</span><span class="sr-only">{mark.name}</span>
	</span>{/if}

<style>
	.card-grammar {
		font-size: var(--font-size-label);
		color: var(--readable-muted);
		white-space: nowrap;
	}
	.coloured {
		text-decoration-line: underline;
		text-decoration-thickness: 0.08em;
		text-underline-offset: 0.18em;
	}
	.coloured[data-gender='die'] {
		text-decoration-style: dashed;
	}
	.coloured[data-gender='das'] {
		text-decoration-style: dotted;
	}
	@media (forced-colors: active) {
		.coloured {
			color: CanvasText !important;
		}
	}
</style>
