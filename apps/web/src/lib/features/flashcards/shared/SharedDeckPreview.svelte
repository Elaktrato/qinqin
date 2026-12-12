<script lang="ts">
	// One shared deck (#142): what it holds, who made it and under which licence, its words with the ones no
	// dictionary here has, and Import (or Update / Keep my copy when a copy exists). The copy is planned from the
	// stored rows (sharedImport.ts) and pushed through sync; skipped words are listed afterwards. The update prompt and
	// the report belong to the workspace they were made in: switching workspace drops them, and Update plans again from
	// that workspace's current rows. A server deck also
	// shows its ratings and comments (#336, DeckFeedback), which open up for the learner once they imported it.
	// v0.11.0 SharedPreview board (#360): the name large with its byline, BEFORE YOU ADD IT as rows (the words this
	// server has, the ones it lacks, the card kinds, the licence), WORDS as one line, Import as the one primary, the
	// file and Open my copy as text, Report or Stop sharing as text at the bottom.
	//
	// API: <SharedDeckPreview preview source onremoved? />
	//   preview    the server's preview answer (a server deck, or a deck file it resolved)
	//   source     { kind: 'server', id } or { kind: 'file' }
	//   onremoved  called after the author unpublished the deck
	import { errorText } from '#lib/api/apiErrors.ts';
	import { untrack } from 'svelte';
	import { importSharedDeck, sharedDeckFile, unpublishDeck, type SharedPreview } from '#lib/api/sharedDecks.ts';
	import { t } from '#lib/i18n/index.ts';
	import { formatDate } from '#lib/i18n/format.ts';
	import { languageLabel } from '#lib/languages/index.ts';
	import { saveFile } from '#lib/native/files.ts';
	import ReportDialog from '#lib/safety/ReportDialog.svelte';
	import { loadRawStudyData } from '#lib/studycore/data.ts';
	import { ActionPair, Button, Row, SectionHeading } from '#lib/ui/index.ts';
	import { useSession } from '#lib/context/context.ts';
	import { useRomanisation } from '#lib/languages/useRomanisation.ts';
	import { flashcardsHref } from '../route';
	import { deckFileName } from './deckFile';
	import { planSharedImport, sharedDeckId, sharedLinkOf, type ImportPlan } from './sharedImport';
	import { pushSharedImport } from './applyImport';
	import { cardKindsText, licenceLabel, reportLines } from './sharedView';
	import DeckFeedback from './DeckFeedback.svelte';

	let {
		preview,
		source,
		onremoved
	}: { preview: SharedPreview; source: { kind: 'server'; id: number } | { kind: 'file' }; onremoved?: () => void } =
		$props();
	const session = useSession();
	const roman = useRomanisation();

	const deck = $derived(preview.deck);
	const workspace = $derived(session.workspaces.current);
	const sameLanguage = $derived(
		workspace !== null && workspace !== undefined && workspace.language === deck.language
	);

	let copyVersion = $state<number | null>(null);
	let copyExists = $state(false);
	let busy = $state(false);
	let error = $state('');
	// The update waiting for the learner's answer, with the deck version it came from and the workspace it was planned
	// in; the report of the last import, with its workspace.
	let pending = $state.raw<{ plan: ImportPlan; fresh: SharedPreview; ws: number } | null>(null);
	let done = $state.raw<ImportPlan | null>(null);
	let doneWs: number | null = null;
	let reporting = $state(false);
	let reported = $state('');
	let confirmRemove = $state(false);
	let importedNow = $state(false);

	async function readCopy(): Promise<void> {
		const ws = workspace?.id;
		if (ws === undefined || !sameLanguage) return;
		try {
			const raw = await loadRawStudyData(session.study, ws);
			const id = sharedDeckId(deck.sourceId);
			copyExists = raw.decks.some((d) => d.id === id);
			const link = sharedLinkOf(raw.stored.get(`decks:${id}`)?.extra as Record<string, unknown> | undefined);
			copyVersion = copyExists && link?.sourceId === deck.sourceId ? link.version : null;
		} catch {
			// The page works without knowing about a copy; Import plans against fresh rows anyway.
		}
	}
	$effect(() => {
		void readCopy();
	});
	// A workspace switch (the top bar's menu keeps this page) makes the prompt and the report another workspace's.
	$effect(() => {
		const ws = workspace?.id;
		untrack(() => {
			if (pending !== null && pending.ws !== ws) pending = null;
			if (done !== null && doneWs !== ws) done = null;
		});
	});

	async function start(): Promise<void> {
		const ws = workspace?.id;
		if (ws === undefined || busy) return;
		busy = true;
		error = '';
		done = null;
		try {
			const fresh = source.kind === 'server' ? await importSharedDeck(source.id) : preview;
			if (source.kind === 'server') importedNow = true;
			const raw = await loadRawStudyData(session.study, ws);
			const plan = planSharedImport(fresh, raw, new Date());
			if (!plan.update) await apply(fresh, plan, ws);
			// Switched away while planning: the prompt would ask about another workspace's copy.
			else if (workspace?.id === ws) pending = { plan, fresh, ws };
		} catch (err) {
			error = errorText(err, t('flashcards.shared.importFailed'));
		} finally {
			busy = false;
		}
	}

	async function apply(fresh: SharedPreview, plan: ImportPlan, ws: number): Promise<void> {
		await pushSharedImport(session.study, ws, fresh, plan);
		pending = null;
		if (workspace?.id !== ws) return;
		done = plan;
		doneWs = ws;
		copyExists = true;
		copyVersion = plan.merge.shared.version;
	}

	async function confirmUpdate(): Promise<void> {
		if (pending === null || busy) return;
		const { fresh, ws } = pending;
		busy = true;
		error = '';
		try {
			// The rows may have changed while the prompt was open (another tab or device): plan again.
			const raw = await loadRawStudyData(session.study, ws);
			await apply(fresh, planSharedImport(fresh, raw, new Date()), ws);
		} catch (err) {
			error = errorText(err, t('flashcards.shared.importFailed'));
		} finally {
			busy = false;
		}
	}

	async function download(): Promise<void> {
		if (source.kind !== 'server') return;
		error = '';
		try {
			const file = await sharedDeckFile(source.id);
			const result = await saveFile(
				deckFileName(deck.sourceId),
				'application/json',
				new Blob([JSON.stringify(file, null, 2)], { type: 'application/json' })
			);
			if (result === 'failed') error = t('flashcards.shared.downloadFailed');
		} catch (err) {
			error = errorText(err, t('flashcards.shared.downloadFailed'));
		}
	}

	async function remove(): Promise<void> {
		if (source.kind !== 'server') return;
		busy = true;
		error = '';
		try {
			await unpublishDeck(source.id);
			onremoved?.();
		} catch (err) {
			error = errorText(err, t('flashcards.shared.unpublishFailed'));
		} finally {
			busy = false;
			confirmRemove = false;
		}
	}
</script>

<article class="deck" aria-labelledby="shared-deck-title">
	<h2 id="shared-deck-title" class="name">{deck.name}</h2>
	<p class="meta">
		{t('flashcards.shared.byline', { author: deck.author, version: deck.version })}
		· {languageLabel(deck.language)}{#if deck.level}
			· {deck.level}{/if}{#if deck.group}
			· {t('flashcards.shared.inGroup', { group: deck.group.name })}{/if}
	</p>
	{#if deck.status === 'pending'}<p class="note">{t('flashcards.shared.waiting')}</p>{/if}
	{#if deck.hidden}<p class="note">{t('flashcards.shared.hidden')}</p>{/if}
	{#if deck.description}<p class="description">{deck.description}</p>{/if}

	<section aria-labelledby="shared-before">
		<SectionHeading id="shared-before" text={t('flashcards.shared.before')} />
		<Row
			label={t('flashcards.shared.onServer')}
			value={t('flashcards.shared.matchedShort', { matched: preview.matched, total: preview.words.length })}
			tone={preview.unmatched === 0 ? 'good' : 'muted'}
		/>
		{#if preview.unmatched > 0}
			<Row
				label={t('flashcards.shared.notFound')}
				value={t('flashcards.shared.notFoundValue', { count: preview.unmatched })}
				tone="bad"
			/>
		{/if}
		<Row label={t('flashcards.shared.kindsLabel')} value={cardKindsText(deck.cardTypes)} />
		<Row label={t('flashcards.shared.licenceLabel')} value={licenceLabel(deck.licence)} />
		{#if deck.downloads !== undefined}<Row
				label={t('flashcards.shared.importsLabel')}
				value={t('flashcards.shared.downloads', { count: deck.downloads })}
			/>{/if}
		{#if deck.updatedAt}<Row label={t('flashcards.shared.updatedLabel')} value={formatDate(deck.updatedAt)} />{/if}
	</section>

	{#if !sameLanguage}
		<p class="note">{t('flashcards.shared.otherLanguage', { language: languageLabel(deck.language) })}</p>
	{:else if copyVersion !== null && copyVersion >= deck.version && done === null}
		<p>{t('flashcards.shared.upToDate', { version: copyVersion })}</p>
	{:else if copyVersion !== null && done === null}
		<p>{t('flashcards.shared.updateAvailable', { from: copyVersion, to: deck.version })}</p>
	{/if}

	<section aria-labelledby="shared-words">
		<SectionHeading id="shared-words" text={t('flashcards.shared.wordList', { count: preview.words.length })} />
		<p class="words">
			{#each preview.words as w, i (i)}{#if i > 0}<span aria-hidden="true"> · </span>{/if}<span
					class:missing={w.entryId === null}
				>
					<span lang={deck.language}>{w.written}</span>{#if roman.text(w.reading, deck.language)}<span
							class="reading"
							lang={deck.language}
						>
							{roman.text(w.reading, deck.language)}
						</span>{/if}{#if w.entryId === null}<span class="visually-hidden">
							({t('flashcards.shared.notHere')})
						</span>{/if}
				</span>{/each}
		</p>
	</section>

	{#if pending !== null}
		<section class="confirm" aria-label={t('flashcards.shared.updateTitle')}>
			<SectionHeading level={3} text={t('flashcards.shared.updateTitle')} />
			<ul class="lines">
				{#each reportLines(pending.plan.merge) as line (line)}<li>{line}</li>{/each}
			</ul>
			<p class="hint">{t('flashcards.shared.updateKeeps')}</p>
			<Button variant="primary" wide disabled={busy} {busy} onclick={() => void confirmUpdate()}>
				{t('flashcards.shared.update')}
			</Button>
			<Button variant="plain" disabled={busy} onclick={() => (pending = null)}>
				{t('flashcards.shared.keep')}
			</Button>
		</section>
	{/if}

	{#if done !== null}
		<section class="result" role="status" aria-label={t('flashcards.shared.resultTitle')}>
			<ul class="lines">
				{#each reportLines(done.merge) as line (line)}<li>{line}</li>{/each}
			</ul>
			{#if done.merge.skipped.length > 0}
				<details>
					<summary>{t('flashcards.shared.skippedList', { count: done.merge.skipped.length })}</summary>
					<ul class="lines">
						{#each done.merge.skipped as w, i (i)}<li lang={deck.language}>
								{w.written}{#if roman.text(w.reading, deck.language)}（{roman.text(
										w.reading,
										deck.language
									)}）{/if}
							</li>{/each}
					</ul>
				</details>
			{/if}
		</section>
	{/if}
	{#if error}<p class="error" role="alert">{error}</p>{/if}
	{#if reported}<p role="status">{reported}</p>{/if}

	{#if pending === null}
		<div class="actions">
			{#if sameLanguage && deck.status !== 'pending'}
				<Button variant="primary" wide disabled={busy} {busy} onclick={() => void start()}>
					{copyVersion !== null ? t('flashcards.shared.checkUpdate') : t('flashcards.shared.import')}
				</Button>
			{/if}
			{#if copyExists}
				<Button variant="plain" href={flashcardsHref({ view: 'deck', deckId: sharedDeckId(deck.sourceId) })}>
					{t('flashcards.shared.openCopy')}
				</Button>
			{/if}
			{#if source.kind === 'server'}
				<Button variant="plain" onclick={() => void download()}>{t('flashcards.shared.download')}</Button>
			{/if}
		</div>
	{/if}

	{#if source.kind === 'server' && deck.rating}
		<DeckFeedback
			deckId={source.id}
			mine={deck.mine}
			imported={importedNow || preview.imported === true}
			rating={deck.rating}
			imports={deck.imports ?? 0}
			myRating={preview.myRating ?? null}
			groupId={deck.group?.id}
		/>
	{/if}

	{#if source.kind === 'server'}
		{#if confirmRemove}
			<div class="confirm" role="group" aria-label={t('flashcards.shared.unpublish')}>
				<p>{t('flashcards.shared.unpublishConfirm')}</p>
				<ActionPair
					quiet={{ label: t('common.action.cancel'), disabled: busy, onclick: () => (confirmRemove = false) }}
					danger={{
						label: t('flashcards.shared.unpublishYes'),
						disabled: busy,
						onclick: () => void remove()
					}}
				/>
			</div>
		{:else}
			<div class="bottom">
				{#if deck.mine}
					<Button variant="plain" tone="danger" disabled={busy} onclick={() => (confirmRemove = true)}>
						{t('flashcards.shared.unpublish')}
					</Button>
				{:else}
					<Button variant="plain" tone="muted" onclick={() => (reporting = true)}>
						{t('flashcards.shared.report')}
					</Button>
				{/if}
			</div>
		{/if}
	{/if}
</article>

{#if reporting && source.kind === 'server'}
	<ReportDialog
		target={{ kind: 'deck', id: source.id }}
		name={deck.name}
		groupId={deck.group?.id}
		onclose={(r) => {
			reporting = false;
			if (r.sent) reported = t('flashcards.shared.reported');
		}}
	/>
{/if}

<style>
	.deck {
		display: grid;
		gap: var(--space-2);
		min-width: 0;
	}
	.deck p {
		margin: 0;
		overflow-wrap: anywhere;
	}
	.name {
		margin: 0;
		font-size: var(--font-size-xl);
		font-weight: var(--weight-heavy);
		overflow-wrap: anywhere;
	}
	.meta,
	.hint,
	.reading {
		color: var(--readable-muted);
	}
	.meta,
	.hint {
		font-size: var(--font-size-s);
	}
	.note {
		color: var(--readable-muted);
		font-style: italic;
	}
	section {
		margin-top: var(--space-3);
	}
	.words {
		font-family: var(--font-hanzi);
		line-height: 1.9;
	}
	.missing {
		color: var(--readable-muted);
		text-decoration: line-through;
	}
	.lines {
		margin: var(--space-2) 0;
		padding-inline-start: var(--space-4);
	}
	.actions {
		display: grid;
		justify-items: center;
		gap: var(--space-1);
		margin-top: var(--space-4);
	}
	.bottom {
		display: flex;
		justify-content: center;
		margin-top: var(--space-4);
	}
	.error {
		color: var(--readable-bad);
	}
</style>
