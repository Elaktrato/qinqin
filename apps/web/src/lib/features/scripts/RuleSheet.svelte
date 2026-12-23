<script lang="ts">
	// One reading rule of a writing system (#711: Russian stress, vowel reduction, the signs): a sheet from the
	// overview's Reading rules with the rule's text and its example words, stressed, each spoken by the voice.
	//
	// API: <RuleSheet bind:open rule system deviceVoice noteLanguage? />
	import { t } from '#lib/i18n/index.ts';
	import PlayButton from '#lib/components/PlayButton.svelte';
	import { SectionHeading, Sheet } from '#lib/ui/index.ts';
	import { stripStress } from '#lib/languages/stress.ts';
	import { pick } from './localised';
	import type { ScriptRule, ScriptSystem } from './types';

	let {
		open = $bindable(false),
		rule,
		system,
		deviceVoice,
		noteLanguage = 'en'
	}: {
		open?: boolean;
		rule: ScriptRule;
		system: ScriptSystem;
		deviceVoice: boolean;
		/** The language the rule is shown in (the interface language). */
		noteLanguage?: string;
	} = $props();

	const title = $derived(pick(rule.title, noteLanguage));
	// A word the system's list says is said otherwise (Hangul sound changes) shows how, in brackets.
	const pronOf = (word: string): string | undefined => system.words.find((w) => w.shown === word)?.pron;
</script>

<Sheet bind:open label={title} {title}>
	<p class="text">{pick(rule.text, noteLanguage)}</p>
	{#if rule.examples.length > 0}
		<SectionHeading text={t('scripts.rules.examples')} />
		<ul class="examples">
			{#each rule.examples as word (word)}
				<li>
					<span class="word" lang={system.language}>
						{word}{#if pronOf(word)}<span class="pron"> [{pronOf(word)}]</span>{/if}
					</span>
					<PlayButton
						clips={[]}
						speakText={stripStress(word)}
						lang={system.voice}
						{deviceVoice}
						label={word}
					/>
				</li>
			{/each}
		</ul>
	{/if}
</Sheet>

<style>
	.text {
		margin: 0 0 var(--space-3);
		overflow-wrap: anywhere;
	}
	.examples {
		display: grid;
		gap: var(--space-1);
		list-style: none;
		margin: var(--space-2) 0 0;
		padding: 0;
	}
	.examples li {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--space-2);
		min-height: var(--hit);
	}
	.word {
		font-size: var(--font-size-xl);
	}
	.pron {
		color: var(--readable-muted);
	}
</style>
