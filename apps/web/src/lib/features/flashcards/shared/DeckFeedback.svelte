<script lang="ts">
	// Ratings and comments of one shared deck (#336, docs/contracts/shared-decks/README.md): the average, the number of
	// ratings and importers; the learner's own stars once they imported it; the comments newest first with the author's
	// replies. Only importers rate and comment; the author replies. Own comments are edited and deleted here, others'
	// reported (#329). Plain text only: rendered with text interpolation, never as HTML.
	//
	// API: <DeckFeedback deckId mine imported rating imports myRating authorName groupId? />
	import { errorText } from '#lib/api/apiErrors.ts';
	import {
		addDeckComment,
		deckComments,
		deleteDeckComment,
		editDeckComment,
		rateSharedDeck,
		unrateSharedDeck,
		type DeckComment,
		type DeckRating
	} from '#lib/api/sharedDecks.ts';
	import { useApp } from '#lib/context/context.ts';
	import { t } from '#lib/i18n/index.ts';
	import { formatDate } from '#lib/i18n/format.ts';
	import ReportDialog from '#lib/safety/ReportDialog.svelte';
	import { Button } from '#lib/ui/index.ts';
	import { cleanComment, COMMENT_MAX, formatRating, STARS } from './feedback';

	let {
		deckId,
		mine,
		imported,
		rating,
		imports,
		myRating,
		groupId
	}: {
		deckId: number;
		mine: boolean;
		imported: boolean;
		rating: DeckRating;
		imports: number;
		myRating: number | null;
		groupId?: number;
	} = $props();
	const uid = $props.id();
	const app = useApp();
	const me = $derived(app.auth.user?.id);

	// The rating as changed here (null: as the page loaded it).
	let changed = $state.raw<{ rating: DeckRating; myRating: number | null } | null>(null);
	const shownRating = $derived(changed?.rating ?? rating);
	const shownMine = $derived(changed === null ? myRating : changed.myRating);
	let ratingError = $state('');
	let ratingBusy = $state(false);

	async function rate(stars: number | null): Promise<void> {
		ratingBusy = true;
		ratingError = '';
		try {
			changed = stars === null ? await unrateSharedDeck(deckId) : await rateSharedDeck(deckId, stars);
		} catch (err) {
			ratingError = errorText(err, t('flashcards.shared.rating.failed'));
		} finally {
			ratingBusy = false;
		}
	}

	let comments = $state.raw<DeckComment[]>([]);
	let phase = $state<'loading' | 'ready' | 'error'>('loading');
	let busy = $state(false);
	let error = $state('');
	let notice = $state('');
	let reporting = $state.raw<DeckComment | null>(null);
	let confirming = $state<number | null>(null);
	// The form: 'new', { reply: id } or { edit: id }; null closed.
	let form = $state.raw<'new' | { reply: number } | { edit: number } | null>(null);
	let text = $state('');
	const cleaned = $derived(cleanComment(text));
	const chars = $derived(Array.from(text).length);

	async function load(): Promise<void> {
		try {
			comments = await deckComments(deckId);
			phase = 'ready';
		} catch (err) {
			error = errorText(err, t('flashcards.shared.comments.loadFailed'));
			phase = 'error';
		}
	}
	$effect(() => {
		void deckId;
		void load();
	});

	function open(next: 'new' | { reply: number } | { edit: number }, start = ''): void {
		form = next;
		text = start;
		error = '';
		notice = '';
	}

	function sameForm(a: typeof form, b: typeof form): boolean {
		return JSON.stringify(a) === JSON.stringify(b);
	}

	async function submit(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		if (form === null || cleaned === null || busy) return;
		busy = true;
		error = '';
		try {
			if (form === 'new') await addDeckComment(deckId, cleaned);
			else if ('reply' in form) await addDeckComment(deckId, cleaned, form.reply);
			else await editDeckComment(deckId, form.edit, cleaned);
			form = null;
			text = '';
			await load();
		} catch (err) {
			error = errorText(err, t('flashcards.shared.comments.failed'));
		} finally {
			busy = false;
		}
	}

	async function remove(id: number): Promise<void> {
		busy = true;
		error = '';
		try {
			await deleteDeckComment(deckId, id);
			confirming = null;
			await load();
		} catch (err) {
			error = errorText(err, t('flashcards.shared.comments.failed'));
		} finally {
			busy = false;
		}
	}
</script>

{#snippet editor(label: string)}
	<form class="form" onsubmit={submit}>
		<label for="{uid}-text">{label}</label>
		<textarea id="{uid}-text" bind:value={text} rows="3" aria-describedby="{uid}-hint"></textarea>
		<p id="{uid}-hint" class="hint" class:over={chars > COMMENT_MAX}>
			{t('flashcards.shared.comments.plain', { count: chars, max: COMMENT_MAX })}
		</p>
		<div class="row">
			<Button type="submit" variant="primary" disabled={busy || cleaned === null} {busy}>
				{form !== null && form !== 'new' && 'edit' in form ? t('common.action.save') : t('flashcards.shared.comments.post')}
			</Button>
			<Button disabled={busy} onclick={() => (form = null)}>{t('common.action.cancel')}</Button>
		</div>
	</form>
{/snippet}

{#snippet item(c: DeckComment, reply: boolean)}
	<li class:reply>
		<p class="meta">
			{reply ? t('flashcards.shared.comments.byAuthor', { name: c.username }) : c.username} · {formatDate(c.createdAt)}{#if c.updatedAt !== c.createdAt}
				· {t('flashcards.shared.comments.edited')}{/if}
		</p>
		{#if c.hidden}<p class="note">{t('flashcards.shared.comments.hidden')}</p>{/if}
		<p class="text">{c.text}</p>
		{#if sameForm(form, { edit: c.id })}
			{@render editor(t('flashcards.shared.comments.editLabel'))}
		{:else}
			<div class="row">
				{#if c.userId === me}
					<Button onclick={() => open({ edit: c.id }, c.text)}>{t('flashcards.shared.comments.edit')}</Button>
					<Button disabled={busy} onclick={() => (confirming = c.id)}>{t('common.action.delete')}</Button>
				{:else}
					{#if mine && !reply}
						<Button onclick={() => open({ reply: c.id })}>{t('flashcards.shared.comments.reply')}</Button>
					{/if}
					<Button onclick={() => (reporting = c)}>{t('flashcards.shared.report')}</Button>
				{/if}
			</div>
		{/if}
		{#if confirming === c.id}
			<div class="row" role="group" aria-label={t('common.action.delete')}>
				<p>{t('flashcards.shared.comments.deleteConfirm')}</p>
				<Button variant="primary" disabled={busy} onclick={() => void remove(c.id)}>{t('common.action.delete')}</Button>
				<Button disabled={busy} onclick={() => (confirming = null)}>{t('common.action.cancel')}</Button>
			</div>
		{/if}
		{#if sameForm(form, { reply: c.id })}
			{@render editor(t('flashcards.shared.comments.replyLabel'))}
		{/if}
		{#if c.replies && c.replies.length > 0}
			<ul class="replies">
				{#each c.replies as r (r.id)}{@render item(r, true)}{/each}
			</ul>
		{/if}
	</li>
{/snippet}

<section class="feedback" aria-labelledby="{uid}-ratings">
	<h3 id="{uid}-ratings">{t('flashcards.shared.rating.title')}</h3>
	<p>
		{shownRating.count > 0
			? `${t('flashcards.shared.rating.summary', { average: formatRating(shownRating.average) })} · ${t('flashcards.shared.rating.count', { count: shownRating.count })}`
			: t('flashcards.shared.rating.none')} · {t('flashcards.shared.imports', { count: imports })}
	</p>
	{#if !mine && imported}
		<div class="row" role="group" aria-label={t('flashcards.shared.rating.yours')}>
			<span>{t('flashcards.shared.rating.yours')}</span>
			{#each STARS as s (s)}
				<button
					type="button"
					class="star"
					class:on={shownMine !== null && s <= shownMine}
					aria-pressed={shownMine === s}
					aria-label={t('flashcards.shared.rating.star', { count: s })}
					disabled={ratingBusy}
					onclick={() => void rate(s)}>★</button
				>
			{/each}
			{#if shownMine !== null}
				<Button disabled={ratingBusy} onclick={() => void rate(null)}>{t('flashcards.shared.rating.remove')}</Button>
			{/if}
		</div>
	{:else if !mine}
		<p class="hint">{t('flashcards.shared.rating.importFirst')}</p>
	{/if}
	{#if ratingError}<p class="error" role="alert">{ratingError}</p>{/if}

	<h3>{t('flashcards.shared.comments.title')}</h3>
	{#if !mine && imported}
		{#if form === 'new'}
			{@render editor(t('flashcards.shared.comments.label'))}
		{:else}
			<Button onclick={() => open('new')}>{t('flashcards.shared.comments.write')}</Button>
		{/if}
	{/if}
	{#if phase === 'loading'}
		<p role="status">{t('flashcards.shared.loading')}</p>
	{:else if phase === 'error'}
		<p role="alert">{error}</p>
		<Button onclick={() => void load()}>{t('common.action.retry')}</Button>
	{:else if comments.length === 0}
		<p class="hint">{t('flashcards.shared.comments.none')}</p>
	{:else}
		<ul class="comments">
			{#each comments as c (c.id)}{@render item(c, false)}{/each}
		</ul>
	{/if}
	{#if phase !== 'error' && error}<p class="error" role="alert">{error}</p>{/if}
	{#if notice}<p role="status">{notice}</p>{/if}
</section>

{#if reporting !== null}
	<ReportDialog
		target={{ kind: 'deckComment', id: reporting.id }}
		name={reporting.username}
		{groupId}
		onclose={(r) => {
			reporting = null;
			if (r.sent) notice = t('flashcards.shared.reported');
		}}
	/>
{/if}

<style>
	.feedback {
		display: grid;
		gap: var(--space-2);
	}

	.feedback h3,
	.feedback p {
		margin: 0;
		overflow-wrap: anywhere;
	}

	.row {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		align-items: center;
	}

	.row > p {
		flex-basis: 100%;
	}

	.star {
		min-width: 2.75rem;
		min-height: 2.75rem;
		font-size: 1.25rem;
		background: none;
		border: 1px solid color-mix(in srgb, currentColor 35%, transparent);
		border-radius: var(--radius-1, 4px);
		color: var(--readable-muted);
		cursor: pointer;
	}

	.star.on {
		color: inherit;
	}

	.comments,
	.replies {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		gap: var(--space-3);
	}

	.replies {
		margin-top: var(--space-2);
		padding-inline-start: var(--space-3);
		border-inline-start: 1px solid color-mix(in srgb, currentColor 35%, transparent);
	}

	.comments li {
		display: grid;
		gap: var(--space-1);
	}

	.text {
		white-space: pre-line;
	}

	.meta,
	.hint {
		color: var(--readable-muted);
	}

	.hint.over,
	.error {
		color: var(--readable-bad);
	}

	.note {
		font-weight: var(--weight-strong);
	}

	.form {
		display: grid;
		gap: var(--space-1);
	}

	textarea {
		width: 100%;
		box-sizing: border-box;
		font: inherit;
		padding: 0.5rem;
		border: 1px solid color-mix(in srgb, currentColor 35%, transparent);
		border-radius: var(--radius-1, 4px);
		background: transparent;
		color: inherit;
	}
</style>
