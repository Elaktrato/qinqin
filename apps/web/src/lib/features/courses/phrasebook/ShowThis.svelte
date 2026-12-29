<script lang="ts">
	// "Show this" (docs/contracts/phrasebooks/README.md): one phrase full screen in large type for the person the
	// learner talks to, with the reading and the translation small underneath for the learner. The screen stays awake
	// while it is open; the arrows (and the arrow keys) go to the situation's previous and next phrase; Escape, the
	// back button and Close end it, and focus returns to where it was (lib/ui/modal.ts).
	import { onDestroy } from 'svelte';
	import StressedText from '#lib/components/StressedText.svelte';
	import { getLanguage, t } from '#lib/i18n/index.ts';
	import { studyLang } from '#lib/i18n/lang.ts';
	import { isImeKey } from '#lib/ui/ime.ts';
	import { modal, wrapTab } from '#lib/ui/modal.ts';
	import { IconButton } from '#lib/ui/index.ts';
	import { hasInWordReadings } from '#lib/languages/profiles.ts';
	import { useRomanisation } from '#lib/languages/useRomanisation.ts';
	import { keepAwake } from '#lib/native/awake.ts';
	import { readingTag } from '../uiText';
	import { translationIn, type Phrase } from './data';

	let {
		phrases,
		at = $bindable(),
		language,
		onclose
	}: {
		phrases: readonly Phrase[];
		at: number;
		language: string;
		onclose: () => void;
	} = $props();

	const ui = getLanguage();
	const lang = $derived(studyLang(language) ?? language);
	const phrase = $derived(phrases[at]);
	const roman = useRomanisation();
	const inWord = $derived(hasInWordReadings(language));
	// The reading as the learner's romanisation setting shows it; none where it is drawn in the word (Russian stress).
	const shownReading = $derived(phrase && !inWord ? roman.text(phrase.reading, language) : '');
	let dialog = $state<HTMLDialogElement>();
	const release = keepAwake();
	onDestroy(release);

	// The step buttons stay focusable at the ends (aria-disabled, not disabled): a disabled button that has focus drops
	// it to the page, and the arrow keys, which the dialog hears, would stop working.
	function step(by: number): void {
		const next = at + by;
		if (next >= 0 && next < phrases.length) at = next;
	}
</script>

{#if phrase}
	<dialog
		bind:this={dialog}
		use:modal={{ initialFocus: '.close' }}
		class="show-this"
		aria-modal="true"
		aria-label={t('courses.phrasebook.showTitle')}
		data-testid="show-this"
		{onclose}
		oncancel={(e) => {
			e.preventDefault();
			onclose();
		}}
		onkeydown={(e) => {
			if (isImeKey(e)) return;
			if (e.key === 'Escape') {
				e.preventDefault();
				onclose();
			} else if (e.key === 'ArrowRight' || e.key === 'ArrowDown') {
				e.preventDefault();
				step(1);
			} else if (e.key === 'ArrowLeft' || e.key === 'ArrowUp') {
				e.preventDefault();
				step(-1);
			} else if (dialog) wrapTab(e, dialog);
		}}
	>
		<div class="bar">
			<IconButton class="close" icon="close" label={t('courses.phrasebook.close')} onclick={onclose} />
		</div>
		<p class="big" {lang} aria-live="polite">
			{#if inWord}<StressedText text={phrase.text} stressed={phrase.reading} />{:else}{phrase.text}{/if}
		</p>
		<div class="mine">
			{#if shownReading}<p class="reading" lang={readingTag(shownReading, language)}>{shownReading}</p>{/if}
			{#if translationIn(phrase, ui)}<p class="translation">{translationIn(phrase, ui)}</p>{/if}
		</div>
		<div class="steps">
			<IconButton
				icon="back"
				label={t('courses.phrasebook.previous')}
				aria-disabled={at === 0}
				onclick={() => step(-1)}
			/>
			<span class="count">{t('courses.phrasebook.count', { n: at + 1, of: phrases.length })}</span>
			<IconButton
				icon="forward"
				label={t('courses.phrasebook.next')}
				aria-disabled={at === phrases.length - 1}
				onclick={() => step(1)}
			/>
		</div>
	</dialog>
{/if}

<style>
	.steps :global([aria-disabled='true']) {
		color: var(--readable-muted);
		cursor: not-allowed;
	}
	.show-this {
		box-sizing: border-box;
		width: 100vw;
		max-width: 100vw;
		height: 100dvh;
		max-height: 100dvh;
		margin: 0;
		padding: var(--space-4);
		border: none;
		background: var(--panel);
		color: var(--text);
	}
	.show-this[open] {
		display: flex;
		flex-direction: column;
		gap: var(--space-4);
	}
	.show-this::backdrop {
		background: var(--panel);
	}
	.bar {
		display: flex;
		justify-content: flex-end;
	}
	.big {
		flex: 1;
		display: flex;
		align-items: center;
		justify-content: center;
		margin: 0;
		text-align: center;
		font-size: clamp(var(--font-size-xxl), 9vw, calc(var(--font-size-xxl) * 2.25));
		font-weight: var(--weight-bold);
		line-height: var(--line-tight);
		overflow-wrap: anywhere;
	}
	.mine {
		text-align: center;
		color: var(--readable-muted);
	}
	.mine p {
		margin: 0 0 var(--space-1);
	}
	.steps {
		display: flex;
		align-items: center;
		justify-content: center;
		gap: var(--space-3);
	}
	.count {
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
</style>
