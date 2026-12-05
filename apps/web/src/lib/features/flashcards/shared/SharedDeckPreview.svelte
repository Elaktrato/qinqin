<script lang="ts">
	// One shared deck (#142): what it holds, who made it and under which licence, its words with the ones no
	// dictionary here has, and Import (or Update / Keep my copy when a copy exists). The copy is planned from the
	// stored rows (sharedImport.ts) and pushed through sync; skipped words are listed afterwards. The update prompt and
	// the report belong to the workspace they were made in: switching workspace drops them, and Update plans again from
	// that workspace's current rows. A server deck also
	// shows its ratings and comments (#336, DeckFeedback), which open up for the learner once they imported it.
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
	import { Button } from '#lib/ui/index.ts';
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
	}: { preview: SharedPreview; source: { kind: 'server'; id: number } | { kind: 'file' }; onremoved?: () => void } = $props();
	const session = useSession();
	const roman = useRomanisation();

	const deck = $derived(preview.deck);
	const workspace = $derived(session.workspaces.current);
	const sameLanguage = $derived(workspace !== null && workspace !== undefined && workspace.language === deck.language);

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
			const result = await saveFile(deckFileName(deck.sourceId), 'application/json', new Blob([JSON.stringify(file, null, 2)], { type: 'application/json' }));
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
	<h2 id="shared-deck-title">{deck.name}</h2>
	<p class="meta">
		{t('flashcards.shared.byline', { author: deck.author, version: deck.version })}
		· {languageLabel(deck.language)}{#if deck.level} · {deck.level}{/if}
		· {t('flashcards.shared.licence', { licence: licenceLabel(deck.licence) })}
	</p>
	{#if deck.group}<p class="meta">{t('flashcards.shared.inGroup', { group: deck.group.name })}</p>{/if}
	{#if deck.status === 'pending'}<p class="note">{t('flashcards.shared.waiting')}</p>{/if}
	{#if deck.hidden}<p class="note">{t('flashcards.shared.hidden')}</p>{/if}
	{#if deck.description}<p class="description">{deck.description}</p>{/if}
	<p>{t('flashcards.shared.kinds', { kinds: cardKindsText(deck.cardTypes) })}</p>
	<p>{t('flashcards.shared.matched', { matched: preview.matched, total: preview.words.length })}</p>
	{#if preview.unmatched > 0}<p class="hint">{t('flashcards.shared.unmatchedHint', { count: preview.unmatched })}</p>{/if}
	{#if deck.downloads !== undefined}<p class="hint">{t('flashcards.shared.downloads', { count: deck.downloads })}</p>{/if}
	{#if deck.updatedAt}<p class="hint">{t('flashcards.shared.updated', { date: formatDate(deck.updatedAt) })}</p>{/if}

	{#if !sameLanguage}
		<p class="note">{t('flashcards.shared.otherLanguage', { language: languageLabel(deck.language) })}</p>
	{:else if copyVersion !== null && copyVersion >= deck.version && done === null}
		<p>{t('flashcards.shared.upToDate', { version: copyVersion })}</p>
	{:else if copyVersion !== null && done === null}
		<p>{t('flashcards.shared.updateAvailable', { from: copyVersion, to: deck.version })}</p>
	{/if}

	<div class="actions">
		{#if sameLanguage && pending === null && deck.status !== 'pending'}
			<Button variant="primary" disabled={busy} {busy} onclick={() => void start()}>
				{copyVersion !== null ? t('flashcards.shared.checkUpdate') : t('flashcards.shared.import')}
			</Button>
		{/if}
		{#if copyExists}
			<Button href={flashcardsHref({ view: 'deck', deckId: sharedDeckId(deck.sourceId) })}>{t('flashcards.shared.openCopy')}</Button>
		{/if}
		{#if source.kind === 'server'}
			<Button onclick={() => void download()}>{t('flashcards.shared.download')}</Button>
			{#if deck.mine}
				<Button disabled={busy} onclick={() => (confirmRemove = true)}>{t('flashcards.shared.unpublish')}</Button>
			{:else}
				<Button onclick={() => (reporting = true)}>{t('flashcards.shared.report')}</Button>
			{/if}
		{/if}
	</div>

	{#if confirmRemove}
		<div class="confirm" role="group" aria-label={t('flashcards.shared.unpublish')}>
			<p>{t('flashcards.shared.unpublishConfirm')}</p>
			<Button variant="primary" disabled={busy} onclick={() => void remove()}>{t('flashcards.shared.unpublishYes')}</Button>
			<Button disabled={busy} onclick={() => (confirmRemove = false)}>{t('common.action.cancel')}</Button>
		</div>
	{/if}

	{#if pending !== null}
		<section class="confirm" aria-label={t('flashcards.shared.updateTitle')}>
			<h3>{t('flashcards.shared.updateTitle')}</h3>
			<ul>
				{#each reportLines(pending.plan.merge) as line (line)}<li>{line}</li>{/each}
			</ul>
			<p class="hint">{t('flashcards.shared.updateKeeps')}</p>
			<Button variant="primary" disabled={busy} {busy} onclick={() => void confirmUpdate()}>{t('flashcards.shared.update')}</Button>
			<Button disabled={busy} onclick={() => (pending = null)}>{t('flashcards.shared.keep')}</Button>
		</section>
	{/if}

	{#if done !== null}
		<section class="result" role="status" aria-label={t('flashcards.shared.resultTitle')}>
			<ul>
				{#each reportLines(done.merge) as line (line)}<li>{line}</li>{/each}
			</ul>
			{#if done.merge.skipped.length > 0}
				<details>
					<summary>{t('flashcards.shared.skippedList', { count: done.merge.skipped.length })}</summary>
					<ul class="words">
						{#each done.merge.skipped as w, i (i)}<li lang={deck.language}>{w.written}{#if roman.text(w.reading, deck.language)}（{roman.text(w.reading, deck.language)}）{/if}</li>{/each}
					</ul>
				</details>
			{/if}
		</section>
	{/if}
	{#if error}<p class="error" role="alert">{error}</p>{/if}
	{#if reported}<p role="status">{reported}</p>{/if}

	<details>
		<summary>{t('flashcards.shared.wordList', { count: preview.words.length })}</summary>
		<ul class="words">
			{#each preview.words as w, i (i)}
				<li class:missing={w.entryId === null}>
					<span lang={deck.language}>{w.written}</span>{#if roman.text(w.reading, deck.language)}<span class="reading" lang={deck.language}>{roman.text(w.reading, deck.language)}</span>{/if}
					{#if w.entryId === null}<span class="hint">{t('flashcards.shared.notHere')}</span>{/if}
				</li>
			{/each}
		</ul>
	</details>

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
	}

	.deck > p,
	.deck h2,
	.deck h3 {
		margin: 0;
		overflow-wrap: anywhere;
	}

	.meta,
	.hint {
		color: var(--readable-muted);
	}

	.description {
		white-space: pre-line;
	}

	.note {
		font-weight: var(--weight-strong);
	}

	.actions,
	.confirm {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		align-items: center;
	}

	.confirm > p,
	.confirm > h3,
	.confirm > ul {
		flex-basis: 100%;
		margin: 0;
	}

	.words {
		list-style: none;
		margin: var(--space-2) 0 0;
		padding: 0;
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2) var(--space-3);
	}

	.reading {
		margin-inline-start: var(--space-1);
		color: var(--readable-muted);
	}

	.missing {
		color: var(--readable-muted);
	}

	.error {
		color: var(--readable-bad);
	}
</style>
