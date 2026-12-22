<script lang="ts">
	import { isImeKey } from '#lib/ui/ime.ts';
	import { t } from '#lib/i18n/index.ts';
	import { useRomanisation } from '#lib/languages/useRomanisation.ts';
	import { onMount } from 'svelte';
	import type { Entry, Sentence } from '#lib/api/types.ts';
	import AiTag from '#lib/components/AiTag.svelte';
	import { choiceKey, choiceOfKey } from '#lib/shortcuts/choices.ts';
	import { useShortcuts } from '#lib/shortcuts/store.svelte.ts';
	import type { CardResult, FlowItem } from '../session/cardFlow';
	import { answerKey, suggestClozeGrade, type ClozeMode, type ClozePrompt } from '#lib/exercises/cloze.ts';
	import { typedSlip, type Slip } from '#lib/languages/typedSpelling.ts';
	import SlipNote from './SlipNote.svelte';
	import { cardSlipForms, cardSlipSearch, slipOthers } from './slips';
	import Button from '#lib/ui/Button.svelte';
	import ChoiceGrid from '#lib/ui/ChoiceGrid.svelte';
	import Field from '#lib/ui/Field.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import IconButton from '#lib/ui/IconButton.svelte';
	import AnswerKeyboard from '#lib/components/AnswerKeyboard.svelte';
	import { useScreenKeyboard } from '#lib/languages/useScreenKeyboard.svelte.ts';
	import FaceAnswer from '../face/FaceAnswer.svelte';
	import FacePrompt from '../face/FacePrompt.svelte';
	import HintControl from '../face/HintControl.svelte';
	import HintShown from '../face/HintShown.svelte';
	import FaceWork from '../face/FaceWork.svelte';
	import { usePrimary } from '../face/cardFace.svelte';

	interface Props {
		item: FlowItem;
		entry: Entry;
		sentence: Sentence;
		prompt: ClozePrompt;
		mode: ClozeMode;
		/** The shuffled choices (answer included) for the choose mode. */
		choices: string[];
		/** Normalised accepted answers for the type mode. */
		accepted: ReadonlySet<string>;
		language: string;
		/** The runner owns it: true once the learner finished the card. */
		done: boolean;
		onDone: (result: CardResult) => void;
	}

	let { entry, sentence, prompt, mode, choices, accepted, language, done, onDone }: Props = $props();
	const roman = useRomanisation();

	let typed = $state('');
	let field = $state<HTMLInputElement | HTMLTextAreaElement>();
	// The on-screen keyboard (#712): offered where the language has one, shown while the workspace keeps it on.
	const keyboard = useScreenKeyboard(() => language);
	let outcome = $state<'right' | 'wrong' | 'gaveUp' | null>(null);
	// Choose mode: the picked choice (picking is the answer).
	let picked = $state<string | null>(null);

	// Portuguese (#735): the dictionary's words a slip of the marks or an older spelling would hit (slips.ts).
	let others = $state<ReadonlySet<string>>(new Set());
	let slip = $state<Slip | null>(null);
	const slipSearch = cardSlipSearch();
	const slipForms = cardSlipForms();

	onMount(() => {
		if (mode === 'type') {
			field?.focus();
			void slipOthers(entry.language, prompt.answer, entry.id, slipSearch, slipForms).then(
				(found) => (others = found)
			);
		}
	});

	function finish(result: 'right' | 'wrong' | 'gaveUp'): void {
		if (outcome !== null) return;
		outcome = result;
		onDone({
			suggested: suggestClozeGrade({ correct: result === 'right', gaveUp: result === 'gaveUp' }),
			meta: result === 'right' ? {} : { mistakes: 1 }
		});
	}

	function check(): void {
		if (typed.trim() === '') return;
		const key = answerKey(typed, entry.language);
		// A slip graded right says what was corrected (#745).
		slip = accepted.has(key)
			? null
			: ([...accepted].map((answer) => typedSlip(key, answer, entry.language, others)).find((x) => x !== null) ??
				null);
		finish(accepted.has(key) || slip !== null ? 'right' : 'wrong');
	}

	function pick(choice: string): void {
		if (outcome !== null || done) return;
		picked = choice;
		finish(choice === prompt.answer ? 'right' : 'wrong');
	}

	function onFieldKeydown(event: KeyboardEvent): void {
		if (event.key !== 'Enter') return;
		// An IME confirming a candidate also sends Enter (keyCode 229).
		if (isImeKey(event)) return;
		event.preventDefault();
		check();
	}

	// Choose mode: 1–4 pick a choice until the card is answered; then the
	// digits belong to the grade bar.
	// The choice keys from the shortcut registry (#306): the scope `choice` while choosing.
	const shortcuts = useShortcuts();
	$effect(() => {
		if (mode === 'choose') return shortcuts.enter('choice');
	});

	function onWindowKeydown(event: KeyboardEvent): void {
		if (mode !== 'choose' || outcome !== null || done) return;
		const index = isImeKey(event) ? null : choiceOfKey(shortcuts, event, choices.length);
		if (index === null) return;
		event.preventDefault();
		pick(choices[index]);
	}

	// The docked primary (#101): Check in type mode (disabled while empty);
	// in choose mode picking is the answer and the primary gives up.
	usePrimary(() => {
		if (done || outcome !== null) return null;
		if (mode === 'choose') return { label: t('flashcards.card.showAnswer'), run: () => finish('gaveUp') };
		return { label: t('flashcards.card.check'), run: check, disabled: typed.trim() === '' };
	});

	const finished = $derived(done || outcome !== null);
</script>

<svelte:window onkeydown={onWindowKeydown} />

{#snippet gap(surface: string | undefined)}
	<span class="gap" class:right={outcome === 'right'} class:wrong={outcome === 'wrong' || outcome === 'gaveUp'}>
		<span class="sr-only">{t('flashcards.card.blank')}</span>{done
			? (surface ?? prompt.answer)
			: '＿＿'}{#if done && outcome === 'right'}<Icon name="check" size="s" />{/if}
	</span>
{/snippet}

<FacePrompt>
	<p class="fp-sentence sentence" lang={language}>
		{#each prompt.before as part, i (i)}{#if typeof part === 'string'}{part}{:else}{@render gap(
					part.answer
				)}{/if}{/each}{@render gap(
			undefined
		)}{#each prompt.after as part, i (i)}{#if typeof part === 'string'}{part}{:else}{@render gap(
					part.answer
				)}{/if}{/each}
	</p>
	<p class="fp-sub translation">{sentence.translation}</p>
	<HintShown {entry} />
	<AiTag ai={sentence.ai} />
</FacePrompt>

{#snippet keyboardToggle()}
	<IconButton
		label={t('common.keyboard.show')}
		icon="keyboard"
		pressed={keyboard.on}
		onclick={() => keyboard.toggle(field)}
	/>
{/snippet}

<FaceWork>
	{#if mode === 'choose'}
		<ChoiceGrid
			label={t('entry.cloze.choices')}
			choices={choices.map((choice, i) => ({ value: choice, key: choiceKey(shortcuts, i) ?? undefined }))}
			answered={finished}
			right={prompt.answer}
			{picked}
			big
			lang={language}
			onpick={pick}
		/>
	{:else}
		<div class="entry" class:right={outcome === 'right'}>
			<Field
				label={t('flashcards.card.typeWord')}
				id="cloze-answer"
				data-testid="typing-answer"
				autocomplete="off"
				autocapitalize="off"
				spellcheck="false"
				lang={language}
				bind:element={field}
				bind:value={typed}
				disabled={done}
				onkeydown={onFieldKeydown}
				inputmode={keyboard.inputMode}
				end={keyboard.offered && !done ? keyboardToggle : undefined}
			/>
		</div>
		{#if keyboard.on && !done}
			<AnswerKeyboard {keyboard} target={field} />
		{/if}
		{#if !done && outcome === null}
			<Button variant="plain" onclick={() => finish('gaveUp')}>{t('flashcards.card.showAnswer')}</Button>
		{/if}
	{/if}
	<HintControl />
	<p class="feedback" class:bad={outcome === 'wrong' || outcome === 'gaveUp'} role="status" aria-live="polite">
		{#if outcome === 'right'}
			<Icon name="check" size="s" /><span>{t('flashcards.card.correct')}<SlipNote {slip} /></span>
		{:else if outcome === 'wrong'}
			<Icon name="close" size="s" /><span>{t('flashcards.card.wrongAnswer', { answer: prompt.answer })}</span>
		{:else if outcome === 'gaveUp'}
			<Icon name="close" size="s" /><span>{t('flashcards.card.gaveUp', { answer: prompt.answer })}</span>
		{/if}
	</p>
</FaceWork>

{#if done && roman.text(sentence.pinyin, entry.language)}
	<FaceAnswer>
		<p class="fa-reading reading" lang={language}>{sentence.pinyin}</p>
	</FaceAnswer>
{/if}

<style>
	.sentence {
		line-height: 1.6;
	}
	.gap {
		position: relative;
		display: inline-block;
		min-width: 2.4em;
		margin: 0 calc(var(--space-1) / 2);
		box-shadow: inset 0 -2px 0 var(--accent);
		color: var(--reading-accent);
		text-align: center;
	}
	.gap.right {
		box-shadow: inset 0 -2px 0 var(--good);
	}
	.gap.wrong {
		color: var(--readable-bad);
		box-shadow: inset 0 -2px 0 var(--bad);
	}
	.sr-only {
		position: absolute;
		width: 1px;
		height: 1px;
		margin: -1px;
		padding: 0;
		overflow: hidden;
		clip-path: inset(50%);
		white-space: nowrap;
		border: 0;
	}
	.entry {
		width: 100%;
		max-width: 20rem;
	}
	.entry :global(input) {
		font-family: var(--font-hanzi);
		font-size: var(--font-size-l);
		text-align: center;
	}
	.entry.right :global(input) {
		box-shadow: inset 0 -2px 0 var(--good);
	}
	.feedback {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		gap: var(--space-1);
		min-height: 1.4rem;
		margin: 0;
		font-weight: var(--weight-strong);
		color: var(--text);
		text-align: center;
	}
	.feedback.bad {
		color: var(--readable-bad);
	}
</style>
