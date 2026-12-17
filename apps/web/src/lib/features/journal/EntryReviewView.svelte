<script lang="ts">
	// The journal editor's review view (#593, split out of EntryEditor). It renders no wrapper, so its parts stay
	// items of the editor's page grid.
	import { t } from '#lib/i18n/index.ts';
	import { formatDate, formatDay } from '#lib/i18n/format.ts';
	import Button from '#lib/ui/Button.svelte';
	import OverallReview from './OverallReview.svelte';
	import ReviewText from './ReviewText.svelte';
	import FollowupThread from './followups/FollowupThread.svelte';
	import type { FollowupsState } from './followups/followupsState.svelte';
	import type { Anchoring } from './anchor';
	import type { AiGate } from './editorLogic';
	import type { Review } from './types';

	let {
		review,
		anchoring,
		text,
		title,
		date,
		studyLang,
		studyLanguage,
		explanationLang,
		outdated,
		reviewing,
		reviewGate,
		phone,
		sheetCount,
		openId,
		followups,
		available,
		banner,
		providerNames,
		onopen,
		onopensheet,
		onreview,
		onedit
	}: {
		review: Review;
		anchoring: Anchoring;
		text: string;
		title: string;
		date: string;
		/** The lang tag of the study text, with the workspace language as the fallback. */
		studyLang: string;
		/** The lang tag of the title, as the editor's fields carry it. */
		studyLanguage: string | undefined;
		explanationLang: string;
		outdated: boolean;
		reviewing: boolean;
		reviewGate: AiGate;
		phone: boolean;
		/** Corrections placed in the text (the phone's correction sheet). */
		sheetCount: number;
		openId: string | null;
		followups: FollowupsState | null;
		available: boolean | null;
		banner: string | null;
		providerNames: Map<string, string> | null;
		onopen: (id: string | null) => void;
		/** Opens the phone's correction sheet at the first correction. */
		onopensheet: () => void;
		onreview: () => void;
		onedit: () => void;
	} = $props();

	let heading = $state<HTMLHeadingElement>();
	let reviewText = $state<{ focusAnnotation(id: string): Promise<void> }>();

	export function focusHeading(): void {
		heading?.focus();
	}

	export function focusAnnotation(id: string): Promise<void> | undefined {
		return reviewText?.focusAnnotation(id);
	}
</script>

<!-- #362 part 2 (JournalReview board): the review of the entry, its corrections in the text, the overall
     review under section headings, Edit and Review again as quiet text actions. -->
<h2 class="review-title" bind:this={heading} tabindex="-1">{t('journal.editor.review')}</h2>
<p class="meta">
	{formatDay(date, { dateStyle: 'full' })}{#if title.trim()}
		· <span lang={studyLanguage}>{title.trim()}</span>{/if}
</p>
{#if outdated}
	<div class="outdated">
		<p>{t('journal.editor.outdated')}</p>
		{#if !reviewGate.off}
			<Button
				variant="plain"
				onclick={onreview}
				disabled={reviewing || !reviewGate.enabled}
				aria-describedby={reviewGate.hint ? 'review-hint' : undefined}
			>
				{t('journal.editor.reviewAgain')}
			</Button>
		{/if}
	</div>
{/if}
{#if phone && sheetCount > 0}
	<Button variant="plain" onclick={onopensheet}>
		{t('journal.sheet.open', { count: sheetCount })}
	</Button>
{/if}
<ReviewText
	bind:this={reviewText}
	{text}
	placed={anchoring.placed}
	annotations={review.annotations}
	{openId}
	{onopen}
	{studyLang}
/>
<OverallReview {review} {explanationLang} />
{#if followups}
	<FollowupThread
		state={followups}
		annotationId=""
		kind={null}
		currentText={text}
		{available}
		{banner}
		{providerNames}
		{studyLang}
		{explanationLang}
		heading={t('journal.followup.reviewHeading')}
	/>
{/if}
<p class="foot">
	{t('journal.editor.reviewedAt', { time: formatDate(review.createdAt) })}
</p>
<div class="actions">
	<Button variant="plain" onclick={onedit}>{t('journal.editor.edit')}</Button>
	{#if !outdated && !reviewGate.off}
		<Button variant="plain" onclick={onreview} disabled={reviewing || !reviewGate.enabled}>
			{t('journal.editor.reviewAgain')}
		</Button>
	{/if}
</div>

<style>
	h2:focus {
		outline: none;
	}
	.review-title {
		margin: 0;
		font-size: var(--font-size-xl);
		font-weight: var(--weight-heavy);
	}
	.meta {
		margin: 0;
		color: var(--readable-muted);
		font-size: var(--font-size-label);
		overflow-wrap: anywhere;
	}
	.foot {
		margin: 0;
		color: var(--readable-muted);
		font-size: var(--font-size-label);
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
</style>
