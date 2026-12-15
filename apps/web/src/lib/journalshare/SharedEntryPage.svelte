<script lang="ts">
	// One shared journal entry (#59, docs/contracts/journal-sharing/): the text as it is now with the peer
	// corrections marked (the review's anchoring and marks), each correction with its status, the author's decision
	// and replies, the comments with replies, and the forms to comment and to suggest a correction. Every person's
	// text is rendered as text.
	import { onMount } from 'svelte';
	import { errorText } from '#lib/api/apiErrors.ts';
	import {
		addComment,
		addCorrection,
		decideCorrection,
		deleteComment,
		sharedEntry,
		type CorrectionStatus,
		type ShareComment,
		type SharedEntry
	} from '#lib/api/journalShare.ts';
	import ReviewText from '#lib/features/journal/ReviewText.svelte';
	import { t, type MessageKey } from '#lib/i18n/index.ts';
	import { formatDay } from '#lib/i18n/format.ts';
	import { useSession } from '#lib/context/context.ts';
	import ReportDialog from '#lib/safety/ReportDialog.svelte';
	import { Button, Face, Field, InlineChoice, PageHead, Section, SectionHeading } from '#lib/ui/index.ts';
	import { codePointSpan, placeCorrections } from './view';

	let { id, ontitle }: { id: number; ontitle?: (title: string) => void } = $props();
	const session = useSession();

	let entry = $state<SharedEntry | null>(null);
	let error = $state('');
	let notice = $state('');
	let busy = $state(false);
	let openId = $state<string | null>(null);
	let comment = $state('');
	let replies = $state<Record<number, string>>({});
	let quote = $state('');
	let quoteFrom = $state(0);
	let correction = $state('');
	let explanation = $state('');
	let kind = $state<'mistake' | 'suggestion'>('mistake');
	let formError = $state('');
	let reporting = $state<ShareComment | null>(null);
	let textBox = $state<HTMLElement | undefined>();

	const placement = $derived(entry ? placeCorrections(entry.text, entry.corrections) : { placed: [], apart: [] });
	const annotations = $derived(entry ? entry.corrections.flatMap((c) => (c.annotation ? [c.annotation] : [])) : []);
	const me = $derived(session.user ?? 0);

	const STATUS: Record<CorrectionStatus, MessageKey> = {
		open: 'journalShare.status.open',
		accepted: 'journalShare.status.accepted',
		dismissed: 'journalShare.status.dismissed'
	};

	async function load(): Promise<void> {
		try {
			entry = await sharedEntry(id);
			ontitle?.(entry.title);
			error = '';
		} catch (err) {
			error = errorText(err, t('journalShare.error.load'));
		}
	}

	async function act(run: () => Promise<unknown>, done: string): Promise<boolean> {
		if (busy) return false;
		busy = true;
		error = '';
		try {
			await run();
			notice = done;
			await load();
			return true;
		} catch (err) {
			error = errorText(err, t('journalShare.error.action'));
			return false;
		} finally {
			busy = false;
		}
	}

	async function sendComment(e: Event): Promise<void> {
		e.preventDefault();
		if (comment.trim() === '') return;
		if (await act(() => addComment(id, comment.trim()), t('journalShare.comments.sent'))) comment = '';
	}

	async function sendReply(e: Event, parent: ShareComment): Promise<void> {
		e.preventDefault();
		const text = (replies[parent.id] ?? '').trim();
		if (text === '') return;
		if (await act(() => addComment(id, text, parent.id), t('journalShare.comments.sent'))) replies[parent.id] = '';
	}

	/** useSelection takes the words selected inside the entry's text. */
	function useSelection(): void {
		const sel = typeof window !== 'undefined' ? window.getSelection() : null;
		if (!sel || sel.rangeCount === 0 || !textBox || !textBox.contains(sel.anchorNode)) return;
		const range = sel.getRangeAt(0);
		const before = document.createRange();
		before.setStart(textBox, 0);
		before.setEnd(range.startContainer, range.startOffset);
		quote = sel.toString();
		quoteFrom = before.toString().length;
	}

	async function suggest(e: Event): Promise<void> {
		e.preventDefault();
		formError = '';
		if (!entry) return;
		if (quote.trim() === '' || correction.trim() === '') {
			formError = t('journalShare.suggest.empty');
			return;
		}
		const span = codePointSpan(entry.text, quote, quoteFrom);
		if (!span) {
			formError = t('journalShare.suggest.notFound');
			return;
		}
		const input = {
			...span,
			textHash: entry.textHash,
			correction: correction.trim(),
			explanation: explanation.trim(),
			kind
		};
		if (await act(() => addCorrection(id, input), t('journalShare.suggest.sent'))) {
			quote = correction = explanation = '';
			quoteFrom = 0;
		}
	}

	onMount(() => {
		void load();
	});
</script>

{#snippet thread(c: ShareComment)}
	{#if c.replies && c.replies.length > 0}
		<ul class="replies">
			{#each c.replies as r (r.id)}
				<li>
					<span class="name">{r.author.username}</span>
					<p class="text">{r.text}</p>
					{@render tools(r)}
				</li>
			{/each}
		</ul>
	{/if}
	<form
		class="row"
		aria-label={t('journalShare.reply.named', { name: c.author.username })}
		onsubmit={(e) => sendReply(e, c)}
	>
		<div class="grow">
			<Field
				label={t('journalShare.reply.label')}
				value={replies[c.id] ?? ''}
				oninput={(e) => (replies[c.id] = (e.currentTarget as HTMLInputElement).value)}
			/>
		</div>
		<Button variant="plain" type="submit" disabled={busy}>{t('journalShare.reply.send')}</Button>
	</form>
{/snippet}

{#snippet tools(c: ShareComment)}
	<div class="actions">
		{#if c.author.userId === me || entry?.mine}
			<Button
				variant="plain"
				tone="danger"
				disabled={busy}
				onclick={() => act(() => deleteComment(id, c.id), t('journalShare.deleted'))}
			>
				{t('journalShare.delete')}
			</Button>
		{/if}
		{#if c.author.userId !== me}
			<Button variant="plain" tone="muted" disabled={busy} onclick={() => (reporting = c)}>
				{t('journalShare.report')}
			</Button>
		{/if}
	</div>
{/snippet}

<!-- #362 part 2 (SharedEntry board): the head, who shared it and when, the text with the peer corrections marked,
     Corrections and Comments under section headings; the author's decisions, replies and the tools as quiet text. -->
<div class="page-body shared-entry">
	<PageHead
		title={entry ? entry.title || formatDay(entry.date) : t('journalShare.title')}
		back="/shared-journal"
		backLabel={t('journalShare.entry.back')}
	/>
	{#if error}<p class="error" role="alert">{error}</p>{/if}
	<p class="notice" role="status">{notice}</p>

	{#if entry}
		<p class="byline">
			<Face name={entry.owner.username} size="s" />
			<span class="muted">
				{entry.mine
					? t('journalShare.entry.mine', { date: formatDay(entry.date) })
					: t('journalShare.entry.by', { name: entry.owner.username, date: formatDay(entry.date) })}
			</span>
		</p>
		<div bind:this={textBox}>
			<ReviewText
				text={entry.text}
				placed={placement.placed}
				{annotations}
				{openId}
				onopen={(a) => (openId = a)}
			/>
		</div>

		<Section title={t('journalShare.corrections.title')}>
			{#if entry.corrections.length === 0}
				<p class="muted">{t('journalShare.corrections.none')}</p>
			{:else}
				<ul class="list" aria-label={t('journalShare.corrections.title')}>
					{#each entry.corrections as c (c.id)}
						{@const a = c.annotation}
						<li class:open={openId === a?.id} id={a ? `correction-${a.id}` : undefined}>
							<p class="line">
								{t('journalShare.correction.line', {
									name: c.author.username,
									quote: a?.quote ?? '',
									correction: a?.correction ?? ''
								})}
							</p>
							{#if c.text}<p class="text">{c.text}</p>{/if}
							<p class="muted small">
								{t(a?.kind === 'suggestion' ? 'journal.kind.suggestion' : 'journal.kind.mistake')} · {t(
									STATUS[c.status ?? 'open']
								)}{placement.apart.includes(c) ? ` · ${t('journalShare.corrections.apart')}` : ''}
							</p>
							{#if entry.mine}
								<div class="actions">
									{#if c.status !== 'accepted'}<Button
											variant="plain"
											disabled={busy}
											onclick={() =>
												act(
													() => decideCorrection(id, c.id, 'accepted'),
													t('journalShare.decided')
												)}
										>
											{t('journalShare.decide.accept')}
										</Button>{/if}
									{#if c.status !== 'dismissed'}<Button
											variant="plain"
											tone="muted"
											disabled={busy}
											onclick={() =>
												act(
													() => decideCorrection(id, c.id, 'dismissed'),
													t('journalShare.decided')
												)}
										>
											{t('journalShare.decide.dismiss')}
										</Button>{/if}
									{#if c.status !== 'open'}<Button
											variant="plain"
											tone="muted"
											disabled={busy}
											onclick={() =>
												act(
													() => decideCorrection(id, c.id, 'open'),
													t('journalShare.decided')
												)}
										>
											{t('journalShare.decide.reopen')}
										</Button>{/if}
								</div>
							{/if}
							{@render tools(c)}
							{@render thread(c)}
						</li>
					{/each}
				</ul>
			{/if}

			{#if !entry.mine}
				<form class="stack" aria-label={t('journalShare.suggest.title')} onsubmit={suggest}>
					<SectionHeading text={t('journalShare.suggest.title')} level={3} />
					<p class="muted small">{t('journalShare.suggest.hint')}</p>
					<div class="row">
						<div class="grow">
							<Field
								label={t('journalShare.suggest.quote')}
								bind:value={quote}
								oninput={() => (quoteFrom = 0)}
							/>
						</div>
						<Button variant="plain" onclick={useSelection}>{t('journalShare.suggest.useSelection')}</Button>
					</div>
					<Field label={t('journalShare.suggest.correction')} bind:value={correction} />
					<Field label={t('journalShare.suggest.explanation')} bind:value={explanation} multiline />
					<InlineChoice
						label={t('journalShare.suggest.kind')}
						bind:value={() => kind, (v) => (kind = v === 'suggestion' ? 'suggestion' : 'mistake')}
						options={[
							{ value: 'mistake', label: t('journal.kind.mistake') },
							{ value: 'suggestion', label: t('journal.kind.suggestion') }
						]}
					/>
					{#if formError}<p class="error" role="alert">{formError}</p>{/if}
					<Button type="submit" disabled={busy}>{t('journalShare.suggest.send')}</Button>
				</form>
			{/if}
		</Section>

		<Section title={t('journalShare.comments.title')}>
			{#if entry.comments.length === 0}
				<p class="muted">{t('journalShare.comments.none')}</p>
			{:else}
				<ul class="list" aria-label={t('journalShare.comments.title')}>
					{#each entry.comments as c (c.id)}
						<li>
							<span class="name">{c.author.username}</span>
							<p class="text">{c.text}</p>
							{@render tools(c)}
							{@render thread(c)}
						</li>
					{/each}
				</ul>
			{/if}
			<form class="stack" onsubmit={sendComment}>
				<Field label={t('journalShare.comments.label')} bind:value={comment} multiline />
				<Button type="submit" variant="primary" wide disabled={busy || comment.trim() === ''}>
					{t('journalShare.comments.send')}
				</Button>
			</form>
		</Section>
	{/if}
</div>

{#if reporting}
	<ReportDialog
		target={{ kind: 'journalComment', id: reporting.id }}
		name={reporting.author.username}
		onclose={(done) => {
			reporting = null;
			if (done.sent) notice = t('safety.report.sent');
		}}
	/>
{/if}

<style>
	.shared-entry {
		display: grid;
		gap: var(--space-3);
		min-width: 0;
	}

	.byline {
		display: flex;
		align-items: center;
		gap: var(--space-2);
		margin: 0;
		font-size: var(--font-size-label);
	}

	.list,
	.replies {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		gap: var(--space-3);
	}

	.list > li {
		display: grid;
		gap: var(--space-2);
		padding-block: var(--space-2);
		border-block-end: 1px solid var(--hair);
		min-width: 0;
	}

	.list > li.open {
		background: var(--selected-wash);
	}

	.replies {
		padding-inline-start: var(--space-4);
		border-inline-start: 1px solid var(--hair);
	}

	.line,
	.text {
		margin: 0;
		white-space: pre-wrap;
		overflow-wrap: anywhere;
	}

	.name {
		font-weight: var(--weight-strong);
		overflow-wrap: anywhere;
	}

	.actions,
	.row {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		align-items: end;
	}

	.stack {
		display: grid;
		gap: var(--space-3);
		max-width: 32rem;
	}
	/* The gap and the heading's margin make its 1rem step to the content. */
	.stack > :global(.section-heading) {
		margin-bottom: var(--space-1);
	}

	.grow {
		flex: 1 1 12rem;
		min-width: 0;
	}

	.muted {
		color: var(--readable-muted);
	}

	.small {
		font-size: var(--font-size-s);
	}

	.notice:empty {
		display: none;
	}

	.error {
		color: var(--readable-bad);
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
	}
</style>
