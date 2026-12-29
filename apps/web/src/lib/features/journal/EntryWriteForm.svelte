<script lang="ts">
	// The journal editor's writing view (#593, split out of EntryEditor): the date, title and text fields, the
	// counts and the save status, Review and the quiet text actions, the gate hints and the outdated notice. It
	// renders no wrapper, so its parts stay items of the editor's page grid.
	import { t } from '#lib/i18n/index.ts';
	import { formatNumber } from '#lib/i18n/format.ts';
	import Field from '#lib/ui/Field.svelte';
	import Button from '#lib/ui/Button.svelte';
	import { MAX_REVIEW_CHARS } from './entryDraft';
	import { ENTRY_MAX_CHARS, saveStatusText, tooLongHint, type AiGate } from './editorLogic';
	import type { EntryDraft } from './entryDraftState.svelte';
	import { journalHref } from './route';

	let {
		draft,
		textarea = $bindable(),
		chars,
		studyLanguage,
		reviewGate,
		ideasGate,
		reviewing,
		hasReview,
		outdated,
		correctionCount,
		onreview,
		onideas,
		onshowreview
	}: {
		draft: EntryDraft;
		textarea?: HTMLTextAreaElement;
		/** Code points of the text. */
		chars: number;
		studyLanguage: string | undefined;
		reviewGate: AiGate;
		ideasGate: AiGate;
		reviewing: boolean;
		/** The entry has a review (shown or not). */
		hasReview: boolean;
		/** The review was written for an earlier text. */
		outdated: boolean;
		correctionCount: number;
		onreview: () => void;
		onideas: () => void;
		onshowreview: () => void;
	} = $props();
</script>

<form class="editor" onsubmit={(e) => e.preventDefault()}>
	<div class="top">
		<Field
			label={t('journal.editor.date')}
			type="date"
			bind:value={draft.date}
			required
			oninput={() => draft.touch()}
			onblur={() => void draft.flush()}
		/>
		<Field
			label={t('journal.editor.titleLabel')}
			data-testid="journal-title"
			lang={studyLanguage}
			bind:value={draft.title}
			maxlength={200}
			oninput={() => draft.touch()}
			onblur={() => void draft.flush()}
		/>
	</div>
	<Field
		label={t('journal.editor.entry')}
		multiline
		lang={studyLanguage}
		data-testid="journal-entry"
		bind:value={draft.text}
		bind:element={textarea}
		maxlength={ENTRY_MAX_CHARS}
		style="min-height: 18rem; line-height: 1.9"
		aria-describedby={reviewGate.off ? undefined : 'entry-count'}
		oninput={() => draft.touch()}
		onblur={() => void draft.flush()}
	/>
	<!-- The review limit means nothing where there is no Review (no AI key, or AI switched off). -->
	{#if !reviewGate.off}
		<p id="entry-count" class="count" class:over={chars > MAX_REVIEW_CHARS}>
			{t('journal.editor.count', { count: formatNumber(chars), max: formatNumber(MAX_REVIEW_CHARS) })}
		</p>
		{#if chars > MAX_REVIEW_CHARS}
			<p class="count over">{tooLongHint(chars)}</p>
		{/if}
	{/if}
	{#if draft.text.length >= ENTRY_MAX_CHARS}
		<p class="count over">{t('journal.editor.longest')}</p>
	{/if}
</form>
<p class="foot" aria-live="polite">
	{saveStatusText(draft.saveState)
		? t('journal.editor.foot', {
				count: formatNumber(chars),
				status: draft.saveState === 'error' ? draft.saveError : saveStatusText(draft.saveState)
			})
		: ''}
</p>
{#if draft.saveState === 'error'}
	<Button variant="plain" onclick={() => void draft.flush()}>{t('journal.editor.save')}</Button>
{/if}
<!-- #362 part 2 (JournalEditor board): Review as the one wide primary, the rest as quiet text actions. With the
     learner's AI switch off or no AI key (reviewGate.off) there is no Review, Ideas or Review again at all. -->
{#if !reviewGate.off}
	<Button
		variant="primary"
		wide
		onclick={onreview}
		disabled={reviewing || !reviewGate.enabled}
		aria-describedby={reviewGate.hint ? 'review-hint' : undefined}
	>
		{reviewing ? t('journal.editor.reviewingShort') : t('journal.editor.review')}
	</Button>
{/if}
<div class="actions">
	<Button variant="plain" href={journalHref({ view: 'photo' })}>{t('journal.editor.photo')}</Button>
	{#if !ideasGate.off}
		<Button
			variant="plain"
			onclick={onideas}
			disabled={!ideasGate.enabled}
			aria-describedby={ideasGate.hint ? 'ideas-hint' : undefined}
		>
			{t('journal.ideas.title')}
		</Button>
	{/if}
	{#if hasReview}
		<Button variant="plain" onclick={onshowreview}>
			{t('journal.margin.corrections', { count: correctionCount })}
		</Button>
	{/if}
</div>
{#if reviewGate.hint && !reviewGate.enabled}
	<p id="review-hint" class="hint">{reviewGate.hint}</p>
{/if}
{#if ideasGate.hint && !ideasGate.enabled}
	<p id="ideas-hint" class="hint">{ideasGate.hint}</p>
{/if}
{#if hasReview && outdated}
	<div class="outdated">
		<p>{t('journal.editor.outdated')}</p>
		{#if !reviewGate.off}
			<Button variant="plain" onclick={onreview} disabled={reviewing || !reviewGate.enabled}>
				{t('journal.editor.reviewAgain')}
			</Button>
		{/if}
		<Button variant="plain" onclick={onshowreview}>
			{t('journal.margin.corrections', { count: correctionCount })}
		</Button>
	</div>
{/if}

<style>
	.editor {
		display: grid;
		gap: var(--space-3);
	}
	.top {
		display: grid;
		grid-template-columns: minmax(9rem, auto) minmax(0, 1fr);
		gap: var(--space-3);
		align-items: end;
	}
	.count,
	.foot {
		margin: 0;
		color: var(--readable-muted);
		font-size: var(--font-size-label);
	}
	.count.over {
		color: var(--readable-bad);
		font-weight: var(--weight-strong);
	}
	.actions {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-2) var(--space-3);
	}
	.outdated {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-2) var(--space-4);
		border-inline-start: 3px solid var(--warn);
		padding: var(--space-1) var(--space-3);
	}
	.outdated p {
		margin: 0;
		font-weight: var(--weight-strong);
	}
	.hint {
		color: var(--readable-muted);
	}
</style>
