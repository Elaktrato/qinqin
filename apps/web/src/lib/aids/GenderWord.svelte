<script lang="ts">
	// A noun (or a German article line's singular) in the colour of its gender when the Gender colours aid is on
	// (#429): der, die, das (a Russian noun's masculine, feminine and neuter, #721) each with its colour, its own
	// underline (solid, dashed, dotted: the cue that is not a colour, kept in forced colours) and its name for screen
	// readers and as a tooltip. Anything else, two genders, or the aid off, is the plain text. `force` draws it whatever
	// the switch says (the preview in Settings). `stressed` draws a Russian word's stress over its vowel (#719,
	// StressedText); `language` names the gender as that language's grammar does (genders.ts genderName).
	import StressedText from '#lib/components/StressedText.svelte';
	import { getLanguage } from '#lib/i18n/index.ts';
	import { genderName, type Article } from './genders';
	import { useVisualAids } from './useAids';

	let {
		text,
		gender,
		force = false,
		stressed = null,
		language = 'de'
	}: {
		text: string;
		gender: Article | null;
		force?: boolean;
		stressed?: string | null;
		language?: string;
	} = $props();
	const view = useVisualAids();
	const on = $derived(gender !== null && (force || view.aids.genderColors));
	const color = $derived(gender === null ? undefined : view.genderColors?.[gender]);
</script>

{#snippet word()}{#if stressed}<StressedText {text} {stressed} />{:else}{text}{/if}{/snippet}

{#if on && gender !== null}<span class="gender {gender}" style:color title={genderName(gender, language)}>
		{@render word()}<span class="sr-only" lang={getLanguage()}>, {genderName(gender, language)}</span>
	</span>{:else}{@render word()}{/if}

<style>
	.gender {
		text-decoration-line: underline;
		text-decoration-thickness: 0.08em;
		text-underline-offset: 0.18em;
	}
	.der {
		text-decoration-style: solid;
	}
	.die {
		text-decoration-style: dashed;
	}
	.das {
		text-decoration-style: dotted;
	}
	@media (forced-colors: active) {
		/* The system picks the text colour; the underline's style keeps the gender readable. */
		.gender {
			color: CanvasText !important;
		}
	}
</style>
