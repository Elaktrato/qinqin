<script lang="ts">
	// Ratings and comments of one shared deck (#336, docs/contracts/shared-decks/README.md; #364 DeckShared board): the
	// average as stars and a big number with how many rated and imported it; your own stars once you imported it; the
	// comments newest first, each with the person's face and the author's replies under it. Only importers rate and
	// comment; the author replies. Own comments are edited and deleted here (a confirm sheet), others' reported (#329,
	// the report sheet). Plain text only: rendered with text interpolation, never as HTML.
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
	import Avatar from '#lib/frame/Avatar.svelte';
	import ReportDialog from '#lib/safety/ReportDialog.svelte';
	import { Button, CommentRow, ConfirmSheet, Field, SectionHeading, StarRating } from '#lib/ui/index.ts';
	import { cleanComment, COMMENT_MAX, formatRating } from './feedback';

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
	let confirmOpen = $state(false);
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
		<Field
			{label}
			multiline
			bind:value={text}
			hint={t('flashcards.shared.comments.plain', { count: chars, max: COMMENT_MAX })}
			error={chars > COMMENT_MAX ? t('flashcards.shared.comments.plain', { count: chars, max: COMMENT_MAX }) : ''}
		/>
		<div class="row">
			<Button type="submit" variant="filled" disabled={busy || cleaned === null} {busy}>
				{form !== null && form !== 'new' && 'edit' in form
					? t('common.action.save')
					: t('flashcards.shared.comments.post')}
			</Button>
			<Button variant="plain" tone="muted" disabled={busy} onclick={() => (form = null)}>
				{t('common.action.cancel')}
			</Button>
		</div>
	</form>
{/snippet}

{#snippet item(c: DeckComment, reply: boolean)}
	<CommentRow
		{reply}
		name={reply ? t('flashcards.shared.comments.byAuthor', { name: c.username }) : c.username}
		meta={formatDate(c.createdAt) +
			(c.updatedAt !== c.createdAt ? ` · ${t('flashcards.shared.comments.edited')}` : '')}
		note={c.hidden ? t('flashcards.shared.comments.hidden') : undefined}
		text={c.text}
	>
		{#snippet lead()}<Avatar name={c.username} size={reply ? 's' : 'm'} />{/snippet}
		{#snippet actions()}
			{#if sameForm(form, { edit: c.id })}
				{@render editor(t('flashcards.shared.comments.editLabel'))}
			{:else if c.userId === me}
				<Button variant="plain" onclick={() => open({ edit: c.id }, c.text)}>
					{t('flashcards.shared.comments.edit')}
				</Button>
				<Button
					variant="plain"
					tone="danger"
					disabled={busy}
					onclick={() => {
						confirming = c.id;
						confirmOpen = true;
					}}
				>
					{t('common.action.delete')}
				</Button>
			{:else}
				{#if mine && !reply}
					<Button variant="plain" onclick={() => open({ reply: c.id })}>
						{t('flashcards.shared.comments.reply')}
					</Button>
				{/if}
				<Button variant="plain" tone="muted" onclick={() => (reporting = c)}>
					{t('flashcards.shared.report')}
				</Button>
			{/if}
			{#if sameForm(form, { reply: c.id })}
				{@render editor(t('flashcards.shared.comments.replyLabel'))}
			{/if}
		{/snippet}
		{#snippet replies()}
			{#if c.replies && c.replies.length > 0}
				{#each c.replies as r (r.id)}{@render item(r, true)}{/each}
			{/if}
		{/snippet}
	</CommentRow>
{/snippet}

<section class="feedback" aria-labelledby="{uid}-ratings">
	<SectionHeading id="{uid}-ratings" text={t('flashcards.shared.rating.title')} level={3} />
	<div class="average">
		{#if shownRating.count > 0}
			<span class="big">{formatRating(shownRating.average)}</span>
			<StarRating
				label={t('flashcards.shared.rating.summary', { average: formatRating(shownRating.average) })}
				value={shownRating.average}
			/>
			<span class="quiet">
				{t('flashcards.shared.rating.count', { count: shownRating.count })} · {t('flashcards.shared.imports', {
					count: imports
				})}
			</span>
		{:else}
			<span class="quiet">
				{t('flashcards.shared.rating.none')} · {t('flashcards.shared.imports', { count: imports })}
			</span>
		{/if}
	</div>
	{#if !mine && imported}
		<div class="yours">
			<span class="label">{t('flashcards.shared.rating.yours')}</span>
			<StarRating
				label={t('flashcards.shared.rating.yours')}
				value={shownMine ?? 0}
				disabled={ratingBusy}
				starLabel={(n) => t('flashcards.shared.rating.star', { count: n })}
				onchange={(n) => void rate(n)}
			/>
			{#if shownMine !== null}
				<Button variant="plain" tone="muted" disabled={ratingBusy} onclick={() => void rate(null)}>
					{t('flashcards.shared.rating.remove')}
				</Button>
			{/if}
		</div>
	{:else if !mine}
		<p class="quiet">{t('flashcards.shared.rating.importFirst')}</p>
	{/if}
	{#if ratingError}<p class="error" role="alert">{ratingError}</p>{/if}

	<SectionHeading text={t('flashcards.shared.comments.title')} level={3} />
	{#if !mine && imported}
		{#if form === 'new'}
			{@render editor(t('flashcards.shared.comments.label'))}
		{:else}
			<span>
				<Button variant="plain" icon="add" onclick={() => open('new')}>
					{t('flashcards.shared.comments.write')}
				</Button>
			</span>
		{/if}
	{/if}
	{#if phase === 'loading'}
		<p class="quiet" role="status">{t('flashcards.shared.loading')}</p>
	{:else if phase === 'error'}
		<p role="alert">{error}</p>
		<span><Button onclick={() => void load()}>{t('common.action.retry')}</Button></span>
	{:else if comments.length === 0}
		<p class="quiet">{t('flashcards.shared.comments.none')}</p>
	{:else}
		<div class="comments">
			{#each comments as c (c.id)}{@render item(c, false)}{/each}
		</div>
	{/if}
	{#if phase !== 'error' && error}<p class="error" role="alert">{error}</p>{/if}
	{#if notice}<p class="quiet" role="status">{notice}</p>{/if}
</section>

<ConfirmSheet
	bind:open={confirmOpen}
	title={t('flashcards.shared.comments.deleteConfirm')}
	confirmLabel={t('common.action.delete')}
	{busy}
	onconfirm={() => confirming !== null && void remove(confirming).then(() => (confirmOpen = false))}
	oncancel={() => (confirming = null)}
/>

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
		gap: var(--space-3);
	}
	/* The gap and the heading's margin make its 1rem step to the content. */
	.feedback > :global(.section-heading) {
		margin-bottom: var(--space-1);
	}
	.feedback p {
		margin: 0;
		overflow-wrap: anywhere;
	}
	.average,
	.yours,
	.row {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		align-items: center;
	}
	.big {
		font-size: var(--font-size-xl);
		font-weight: var(--weight-heavy);
		line-height: var(--line-tight);
	}
	.label {
		font-weight: var(--weight-strong);
	}
	.quiet {
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
	.error {
		color: var(--readable-bad);
	}
	.form {
		display: grid;
		gap: var(--space-2);
		flex-basis: 100%;
	}
</style>
