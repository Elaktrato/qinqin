<script lang="ts">
	// A writing card answered by typing (writingTyped.ts, docs/contracts/cards/writing-typed.json): the field where the
	// learner types the word with a keyboard or an input method, then the marks against the written form. The writing
	// card owns the prompt and the docked primary (Check, or Show answer while the field is empty), which calls finish.
	import { onMount } from 'svelte';
	import Field from '#lib/ui/Field.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import { isImeKey } from '#lib/ui/ime.ts';
	import { studyLang } from '#lib/i18n/lang.ts';
	import { t } from '#lib/i18n/index.ts';
	import type { Entry } from '#lib/api/types.ts';
	import type { CardResult } from '../session/cardFlow';
	import AnswerAids from '../face/AnswerAids.svelte';
	import FaceAnswer from '../face/FaceAnswer.svelte';
	import FaceWork from '../face/FaceWork.svelte';
	import { checkTypedWriting, isTypedEmpty, typedWritingResult, type TypedWritingCheck } from './writingTyped';

	interface Props {
		entry: Entry;
		/** The card's written form (the one its prompt masks). */
		written: string;
		/** Han characters of the word to write, in order. */
		chars: string[];
		done: boolean;
		onDone: (result: CardResult) => void;
		/** What is typed so far (the writing card labels its primary by it). */
		typed?: string;
		/** The first key, composition or input in the field: an input method may show its candidates before the field
		 * has a value, so the card offers no way back to the pad from then on. */
		onstart?: () => void;
	}

	let { entry, written, chars, done, onDone, typed = $bindable(''), onstart }: Props = $props();

	let field = $state<HTMLInputElement | HTMLTextAreaElement>();
	let check = $state<TypedWritingCheck | null>(null);
	const marksRight = $derived(check === null ? 0 : check.answerMarks.filter((m) => m.mark === 'ok').length);

	onMount(() => {
		if (!done) field?.focus();
	});

	/** Checks what was typed (nothing typed shows the answer); the docked primary and Enter call it. */
	export function finish(): void {
		if (done || check !== null) return;
		check = checkTypedWriting(written, chars, typed);
		onDone(typedWritingResult(check));
	}

	function onFieldKeydown(event: KeyboardEvent): void {
		// Only a key that types a character: not Tab, the arrows or Alt+H. An input method's keys (keyCode 229, also its
		// Shift and arrows) wait for compositionstart, which is where its candidates appear.
		if (event.key.length === 1 && !event.ctrlKey && !event.metaKey && !event.altKey) onstart?.();
		if (event.key !== 'Enter') return;
		// An IME confirming a candidate also sends Enter (keyCode 229, isComposing, or an open composition).
		if (isImeKey(event)) return;
		event.preventDefault();
		if (isTypedEmpty(typed)) return;
		finish();
	}
</script>

<!-- A card shown again under Back has no check of its own: no empty field then, only the answer. -->
{#if !done || check !== null}
	<FaceWork>
		<div class="entry" class:right={check?.verdict === 'right'}>
			<Field
				label={t('flashcards.writing.field')}
				id="writing-answer"
				data-testid="writing-answer"
				autocomplete="off"
				autocapitalize="off"
				spellcheck="false"
				enterkeyhint="done"
				lang={studyLang(entry.language)}
				bind:element={field}
				bind:value={typed}
				disabled={done}
				onkeydown={onFieldKeydown}
				oncompositionstart={() => onstart?.()}
				onbeforeinput={() => onstart?.()}
			/>
		</div>
	</FaceWork>
{/if}

{#if done}
	<FaceAnswer>
		{#if check !== null}
			<p
				class="feedback"
				class:bad={check.verdict !== 'right'}
				role="status"
				aria-live="polite"
				data-testid="writing-verdict"
			>
				<Icon name={check.verdict === 'right' ? 'check' : 'close'} size="s" />
				<span>
					{check.verdict === 'right'
						? t('flashcards.card.correct')
						: check.verdict === 'empty'
							? t('flashcards.writing.shown')
							: t('flashcards.card.notQuite')}
				</span>
			</p>
			{#if check.verdict === 'wrong'}
				<dl class="marks" data-testid="writing-marks">
					<dt>{t('flashcards.dictation.typed')}</dt>
					<dd lang={studyLang(entry.language)}>
						{#each check.typedMarks as m, i (i)}<span class="ch {m.mark}">{m.char}</span>{/each}
					</dd>
					<dt>{t('flashcards.dictation.answer')}</dt>
					<dd lang={studyLang(entry.language)}>
						{#each check.answerMarks as m, i (i)}<span class="ch {m.mark}">{m.char}</span>{/each}
					</dd>
				</dl>
				<p class="fa-source summary">
					{t('flashcards.dictation.marks', { right: marksRight, total: check.answerMarks.length })}
				</p>
			{/if}
		{/if}
		<p class="fa-word" lang={studyLang(entry.language)}>{written}</p>
		<AnswerAids {entry} {chars} />
	</FaceAnswer>
{/if}

<style>
	.entry {
		width: 100%;
		max-width: 20rem;
		scroll-margin-block: var(--space-6);
	}
	.entry :global(input) {
		font-family: var(--font-hanzi);
		font-size: var(--font-size-l);
		text-align: center;
	}
	.entry.right :global(input) {
		border-bottom-color: var(--good);
	}
	.feedback {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		gap: var(--space-1);
		margin: 0;
		font-weight: var(--weight-strong);
		color: var(--text);
		text-align: start;
	}
	.feedback.bad {
		color: var(--readable-bad);
	}
	.marks {
		display: grid;
		grid-template-columns: auto 1fr;
		gap: var(--space-1) var(--space-2);
		align-items: baseline;
		margin: 0;
		max-width: 100%;
	}
	.marks dt {
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
	.marks dd {
		margin: 0;
		font-family: var(--font-hanzi);
		font-size: var(--font-size-l);
		overflow-wrap: anywhere;
	}
	/* Not colour alone: a wrong character is struck through, a missing one is underlined with dots. */
	.ch.extra {
		color: var(--readable-bad);
		text-decoration: line-through;
		text-decoration-thickness: 2px;
	}
	.ch.missing {
		color: var(--readable-bad);
		text-decoration: underline dotted;
		text-decoration-thickness: 2px;
		text-underline-offset: 0.2em;
	}
	.summary {
		margin: 0;
	}
</style>
