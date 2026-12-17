<script lang="ts">
	import { t } from '#lib/i18n/index.ts';
	import { glossLang } from '#lib/i18n/lang.ts';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { aiMark } from '#lib/api/examples.ts';
	import { putSentenceTranslation, translateSentenceWithAI } from '#lib/api/entries.ts';
	import type { Sentence } from '#lib/api/types.ts';
	import { MAX_TRANSLATION_RUNES, cleanTranslation } from '#lib/features/flashcards/cards/readSentence.ts';
	import Button from '#lib/ui/Button.svelte';
	import { existingApp } from '#lib/context/context.ts';
	import { aiOn } from '#lib/features/index.ts';
	import Field from '#lib/ui/Field.svelte';

	// The translation of one of the learner's own sentences (#184): shown with
	// "Translated by AI" when an AI wrote it; typed by the learner (Edit, Add a
	// translation) or asked from their own AI provider (Translate with AI). The
	// server cleans and stores it; `onsaved` gets the sentence as stored. Used on
	// the entry page and on the back of a Read the sentence card.
	let {
		entryId,
		sentence,
		onsaved
	}: {
		entryId: number;
		sentence: Pick<Sentence, 'id' | 'translation' | 'translationAi'>;
		onsaved: (s: Sentence) => void;
	} = $props();

	// Without the app (a card rendered on its own) the AI switch reads as on.
	const app = existingApp();
	let editing = $state(false);
	let draft = $state('');
	let busy = $state<'' | 'save' | 'ai'>('');
	let error = $state('');
	let field = $state<HTMLInputElement | HTMLTextAreaElement>();

	const byAi = $derived(aiMark(sentence.translationAi) !== null);

	async function startEdit(): Promise<void> {
		draft = sentence.translation;
		error = '';
		editing = true;
		await Promise.resolve();
		field?.focus();
	}

	async function save(): Promise<void> {
		const checked = cleanTranslation(draft);
		if (!checked.ok) {
			error = t('entry.translation.tooLong', { max: MAX_TRANSLATION_RUNES });
			return;
		}
		busy = 'save';
		error = '';
		try {
			onsaved(await putSentenceTranslation(entryId, sentence.id, checked.text));
			editing = false;
		} catch (err) {
			error = errorText(err, t('entry.translation.saveFailed'));
		} finally {
			busy = '';
		}
	}

	async function askAi(): Promise<void> {
		busy = 'ai';
		error = '';
		try {
			onsaved(await translateSentenceWithAI(entryId, sentence.id));
		} catch (err) {
			error = errorText(err, t('entry.translation.aiFailed'));
		} finally {
			busy = '';
		}
	}

	function onFieldKeydown(event: KeyboardEvent): void {
		if (event.key === 'Escape') {
			event.preventDefault();
			event.stopPropagation();
			editing = false;
		}
	}
</script>

<div class="translation-editor" data-card-input>
	{#if editing}
		<Field
			label={t('entry.translation.field')}
			multiline
			lang={glossLang(undefined)}
			bind:value={draft}
			bind:element={field}
			error={error || undefined}
			onkeydown={onFieldKeydown}
		/>
		<div class="row">
			<Button variant="primary" disabled={busy !== ''} aria-busy={busy === 'save'} onclick={() => void save()}>
				{t('common.action.save')}
			</Button>
			<Button disabled={busy !== ''} onclick={() => (editing = false)}>{t('common.action.cancel')}</Button>
		</div>
	{:else}
		{#if sentence.translation}
			<p class="text" lang={glossLang(undefined)}>{sentence.translation}</p>
			{#if byAi}<span class="ai-tag">{t('entry.translation.byAi')}</span>{/if}
		{:else}
			<p class="none">{t('entry.translation.none')}</p>
		{/if}
		<div class="row">
			<Button disabled={busy !== ''} onclick={() => void startEdit()}>
				{sentence.translation ? t('entry.translation.edit') : t('entry.translation.add')}
			</Button>
			<!-- Not offered while the learner's AI switch is off (Settings → Features); "Translated by AI" stays. -->
			{#if aiOn(app?.session?.features.list ?? [])}
				<Button disabled={busy !== ''} aria-busy={busy === 'ai'} onclick={() => void askAi()}>
					{busy === 'ai' ? t('entry.translation.aiWorking') : t('entry.translation.ai')}
				</Button>
			{/if}
		</div>
		{#if error}<p class="error" role="alert">{error}</p>{/if}
	{/if}
</div>

<style>
	.translation-editor {
		display: grid;
		gap: var(--space-1);
		min-width: 0;
	}

	.text,
	.none {
		margin: 0;
		overflow-wrap: anywhere;
	}

	.none {
		color: var(--readable-muted);
		font-size: 0.9rem;
	}

	.row {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
	}

	.ai-tag {
		justify-self: start;
		font-size: 0.7rem;
		font-weight: var(--weight-medium);
		color: var(--readable-muted);
		border: 1px solid var(--line);
		border-radius: var(--radius);
		padding: 0 var(--space-1);
	}

	.error {
		margin: 0;
		font-size: var(--font-size-xs);
		color: var(--readable-bad);
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
	}
</style>
