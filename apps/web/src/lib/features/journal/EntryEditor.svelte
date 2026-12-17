<script lang="ts">
	import { t } from '#lib/i18n/index.ts';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { formatDay } from '#lib/i18n/format.ts';
	import { studyLang } from '#lib/i18n/lang.ts';
	import { onDestroy, onMount, tick, untrack } from 'svelte';
	import { beforeNavigate, goto } from '$app/navigation';
	import JournalMargin from './JournalMargin.svelte';
	import CorrectionSheet from './CorrectionSheet.svelte';
	import EntryWriteForm from './EntryWriteForm.svelte';
	import EntryReviewView from './EntryReviewView.svelte';
	import { corrections } from './corrections';
	import { journalEntriesFor } from './journalEntries.svelte';
	import Button from '#lib/ui/Button.svelte';
	import { ConfirmSheet, IconButton, Sheet } from '#lib/ui/index.ts';
	import type { AiErrorView } from './aiErrors';
	import { anchorAnnotations, isOutdated, originalCounts } from './anchor';
	import { requestReview } from './api';
	import { codePoints, journalEventDue } from './entryDraft';
	import { EntryDraft } from './entryDraftState.svelte';
	import { aiButtonGate, entryTitle, canGotoAfterFirstSave, editorTarget, reviewAnnouncement } from './editorLogic';
	import { LeaveGuard } from './leaveGuard';
	import { runEntryReview } from './reviewRun';
	import { journalHref, newEntryHref } from './route';
	import { followPhoneFrame } from '#lib/frame/breakpoint.ts';
	import {
		deleteEntry,
		getEntry,
		getJournalSettings,
		getReview,
		newEntry,
		recordJournalEvent,
		saveEntry
	} from './store';
	import type { Review } from './types';
	import { useSession } from '#lib/context/context.ts';
	import { newUlid } from '#lib/events/ulid.ts';
	import { useRomanisation } from '#lib/languages/useRomanisation.ts';
	import { romanisationsOf } from '#lib/languages/romanisation.ts';
	import { loadProviderNames } from './providerNames';
	import { askFollowup, getFollowups, markNotMistake } from './followups/api';
	import { hidesRomanisation } from './followups/followups';
	import { FollowupsState, type AskContext } from './followups/followupsState.svelte';
	import EntrySharePanel from '#lib/journalshare/EntrySharePanel.svelte';
	import { aiOn } from '#lib/features/index.ts';

	const session = useSession();
	const romanisation = useRomanisation();

	let {
		workspaceId,
		entryId,
		initialTitle,
		aiAvailable,
		aiBanner,
		language
	}: {
		workspaceId: number;
		entryId: string | null;
		initialTitle: string;
		aiAvailable: boolean | null;
		aiBanner: string | null;
		language: string;
	} = $props();

	// The workspace this editor works in, fixed at creation. A save, review
	// or delete that finishes late must never reach a workspace chosen later.
	const ws = untrack(() => workspaceId);
	const aborter = new AbortController();
	let destroyed = false;
	let internalNav = false; // our own address change after the first save

	// The entry, its fields and the autosave (entryDraftState.svelte.ts).
	const draft = new EntryDraft({
		timers: session.deps.timers,
		save: (snapshot, opts) => saveEntry(ws, snapshot, opts),
		saved: async (saved, { firstSave, textChanged }) => {
			journalEntriesFor(session.caches.journalEntries, ws).upsert(saved);
			if (textChanged) void recordEvent(saved.id);
			if (firstSave && canGotoAfterFirstSave({ destroyed, routeEntryId: entryId })) {
				// The address now names the entry, so a reload comes back to it.
				internalNav = true;
				try {
					await goto(journalHref({ view: 'entry', id: saved.id }), {
						replace: true,
						reset: false
					});
				} finally {
					internalNav = false;
				}
			}
		},
		errorText: (err) => errorText(err, t('journal.save.error'))
	});
	const flush = (opts: { keepalive?: boolean } = {}): Promise<boolean> => draft.flush(opts);

	let originals = $state<Record<string, number>>({});
	let loadState = $state<'loading' | 'ready' | 'notfound' | 'error'>('loading');

	let mode = $state<'edit' | 'review'>('edit');
	let review = $state<Review | null>(null);
	let reviewing = $state(false);
	let reviewStatus = $state('');
	let failure = $state<AiErrorView | null>(null);
	let confirmingDelete = $state(false);
	let deleting = $state(false);
	let deleteError = $state('');

	let textarea = $state<HTMLTextAreaElement>();
	let heading = $state<HTMLHeadingElement>();
	// The entry's share sheet (#362: opened from the share icon in the head).
	let shareOpen = $state(false);
	let reviewView = $state<{ focusHeading(): void; focusAnnotation(id: string): Promise<void> | undefined }>();
	let openCorrectionId = $state<string | null>(null);
	let explanationLang = $state('en');
	let phone = $state(false);
	let correctionSheet = $state(false);
	let ideasSheet = $state(false);
	let margin = $state<HTMLElement | null>(null);

	const chars = $derived(codePoints(draft.text));
	// The learner's AI switch (Settings → Features): off, no review or idea control shows; a review made before, and
	// the follow-up answers it got, stay readable (FollowupThread hides only its Ask).
	const ai = $derived(aiOn(session.features.list));
	const reviewGate = $derived(
		aiButtonGate({ available: aiAvailable, banner: aiBanner, chars, forReview: true, off: !ai })
	);
	const ideasGate = $derived(
		aiButtonGate({ available: aiAvailable, banner: aiBanner, chars, forReview: false, off: !ai })
	);
	const anchoring = $derived(review ? anchorAnnotations(draft.text, review.annotations, originals) : null);
	const outdated = $derived(review ? isOutdated(draft.text, review) : false);
	const correctionsList = $derived(review && anchoring ? corrections(review, anchoring) : []);

	// The follow-up questions of the current review (#298): one state per
	// entry and review, made again when a new review replaces the old one.
	let followups = $state<FollowupsState | null>(null);
	let providerNames = $state<Map<string, string> | null>(null);
	$effect(() => {
		const id = draft.entry?.id;
		const at = review?.createdAt;
		if (!id || !at || !draft.persisted) {
			followups = null;
			return;
		}
		const state = untrack(
			() =>
				new FollowupsState(
					{
						load: () => getFollowups(ws, 'entry', id),
						ask: (body, signal) => askFollowup(ws, 'entry', id, body, signal),
						mark: (annotationId, on) => markNotMistake(ws, 'entry', id, annotationId, on),
						newTurnId: newUlid,
						hideRomanisation: () =>
							hidesRomanisation(romanisationsOf(language), (type) => romanisation.shows(type))
					},
					'entry',
					id
				)
		);
		followups = state;
		void state.load();
		return () => state.dispose();
	});
	const askContext = $derived<AskContext | undefined>(
		followups
			? { state: followups, textOf: () => draft.text, available: aiAvailable, banner: aiBanner, providerNames }
			: undefined
	);

	async function recordEvent(id: string): Promise<void> {
		const now = new Date();
		if (!journalEventDue(id, true, now, session.caches.journalSent, session.zone.day().dayOf)) return;
		try {
			await recordJournalEvent(session.events, ws, id, now);
		} catch {
			// Telemetry only; allow another try on the next save.
			session.caches.journalSent.delete(id);
		}
	}

	async function load(id: string | null): Promise<void> {
		await flush();
		mode = 'edit';
		review = null;
		reviewStatus = '';
		openCorrectionId = null;
		correctionSheet = false;
		ideasSheet = false;
		failure = null;
		confirmingDelete = false;
		deleteError = '';
		draft.reset();
		originals = {};
		if (id === null) {
			const fresh = newEntry('typed', session.zone.day());
			draft.startNew(fresh, entryTitle(initialTitle));
			loadState = 'ready';
			await tick();
			(initialTitle ? textarea : heading)?.focus();
			return;
		}
		loadState = 'loading';
		try {
			const found = await getEntry(ws, id);
			if (!found) {
				draft.clear();
				loadState = 'notfound';
				return;
			}
			draft.startLoaded(found);
			loadState = 'ready';
			getReview(ws, id).then(
				(r) => {
					if (draft.entry?.id !== id) return;
					review = r;
					// The reviewed text is only known while the text is unchanged.
					originals = r && !isOutdated(draft.text, r) ? originalCounts(draft.text, r.annotations) : {};
					if (r && !isOutdated(draft.text, r)) mode = 'review';
				},
				() => {}
			);
		} catch {
			draft.clear();
			loadState = 'error';
		}
	}

	// Follows the address: a different entry, or a new one. The first save
	// of a new entry changes the address to its own id, which is a no-op.
	$effect(() => {
		const id = entryId;
		// Read so that a new title (Ideas → Start an entry) re-runs the effect.
		void editorTarget(entryId, initialTitle);
		untrack(() => {
			if (id !== null && id === draft.entry?.id) return;
			void load(id);
		});
	});

	function setReview(r: Review): void {
		review = r;
		openCorrectionId = null;
		correctionSheet = false;
		if (draft.entry) journalEntriesFor(session.caches.journalEntries, ws).setReview(draft.entry.id, r);
		mode = 'review';
		originals = isOutdated(draft.text, r) ? {} : originalCounts(draft.text, r.annotations);
		const a = anchorAnnotations(draft.text, r.annotations, originals);
		reviewStatus = reviewAnnouncement(a.placed.length + a.listOnly.length, a.missing.length);
		void tick().then(() => reviewView?.focusHeading());
	}

	async function runReview(): Promise<void> {
		if (!draft.entry || reviewing || !reviewGate.enabled) return;
		const id = draft.entry.id;
		await runEntryReview({
			flush: () => flush(),
			request: (signal) => requestReview(ws, id, signal),
			stored: () => getReview(ws, id),
			since: () => review?.createdAt ?? '',
			signal: aborter.signal,
			destroyed: () => destroyed,
			current: () => draft.entry?.id === id,
			busy: (on) => (reviewing = on),
			status: (text) => (reviewStatus = text),
			failure: (view) => (failure = view),
			apply: setReview,
			gone: () => draft.markGone()
		});
	}

	async function backToEdit(): Promise<void> {
		openCorrectionId = null;
		correctionSheet = false;
		mode = 'edit';
		await tick();
		textarea?.focus();
	}

	function showReview(): void {
		mode = 'review';
		void tick().then(() => reviewView?.focusHeading());
	}

	async function startFromIdea(ideaTitle: string): Promise<void> {
		ideasSheet = false;
		await flush();
		await goto(newEntryHref(ideaTitle));
	}

	function askDelete(): void {
		deleteError = '';
		confirmingDelete = true;
	}

	async function confirmDelete(): Promise<void> {
		const entry = draft.entry;
		if (!entry || deleting) return;
		deleting = true;
		deleteError = '';
		try {
			await draft.stopForDelete();
			if (draft.persisted) await deleteEntry(ws, entry.id);
			journalEntriesFor(session.caches.journalEntries, ws).remove(entry.id);
			await goto(journalHref({ view: 'list' }));
		} catch {
			draft.deleteFailed();
			deleteError = t('journal.editor.deleteFailed');
			deleting = false;
		}
	}

	const leaveGuard = new LeaveGuard({
		flush: () => flush(),
		confirm: () => confirm(t('journal.editor.leaveUnsaved')),
		goto: (url) => goto(url)
	});
	beforeNavigate((nav) => leaveGuard.before(nav, draft.saveState, internalNav || deleting));

	onDestroy(() => {
		destroyed = true;
		aborter.abort();
		void flush();
	});

	function onVisibility(): void {
		if (document.visibilityState === 'hidden') void flush({ keepalive: true });
	}

	function openCorrection(id: string | null): void {
		openCorrectionId = id;
		if (id === null) return;
		if (phone) correctionSheet = true;
		else void reviewView?.focusAnnotation(id);
	}

	const sheetCorrections = $derived(correctionsList.filter((c) => c.state === 'placed'));

	function closeCorrectionSheet(): void {
		correctionSheet = false;
		openCorrectionId = null;
	}

	function openIdeas(): void {
		if (phone) ideasSheet = true;
		else if (typeof margin?.scrollIntoView === 'function') margin.scrollIntoView({ block: 'start' });
	}

	function closeIdeasSheet(): void {
		ideasSheet = false;
	}

	const studyLanguage = $derived(studyLang(language));

	$effect(() => {
		getJournalSettings(ws).then(
			(settings) => (explanationLang = settings.explanationLanguage),
			() => {}
		);
	});

	onMount(() => {
		void loadProviderNames(session.caches.providerNames).then((m) => (providerNames = m));
		return followPhoneFrame((matches) => (phone = matches));
	});
</script>

<svelte:document onvisibilitychange={onVisibility} />
<svelte:window onpagehide={() => void flush({ keepalive: true })} />

<div class="entry-layout" class:page-with-margin={!phone}>
	<div class="page">
		<div class="head">
			<IconButton icon="back" label={t('journal.editor.back')} href={journalHref({ view: 'list' })} />
			{#if draft.entry && loadState === 'ready'}
				<span class="day">{formatDay(draft.date, { day: 'numeric', month: 'long' })}</span>
				{#if draft.persisted && session.permissions.can('shareJournal')}
					<IconButton icon="share" label={t('journalShare.panel.title')} onclick={() => (shareOpen = true)} />
				{/if}
			{/if}
		</div>

		{#if loadState === 'loading'}
			<p role="status">{t('common.loading')}</p>
		{:else if loadState === 'notfound'}
			<h1>{t('journal.editor.notFound')}</h1>
			<p>{t('journal.editor.notFoundHint')}</p>
			<p><a href={journalHref({ view: 'list' })}>{t('journal.editor.backToList')}</a></p>
		{:else if loadState === 'error' || !draft.entry}
			<p class="error" role="alert">{t('journal.editor.loadFailed')}</p>
			<Button variant="secondary" onclick={() => load(entryId)}>{t('journal.list.retry')}</Button>
		{:else}
			<h1 bind:this={heading} tabindex="-1" class="visually-hidden">
				{draft.persisted ? t('journal.editor.entry') : t('journal.editor.new')}
			</h1>

			{#if mode === 'edit'}
				<EntryWriteForm
					{draft}
					bind:textarea
					{chars}
					{studyLanguage}
					{reviewGate}
					{ideasGate}
					{reviewing}
					hasReview={review !== null}
					{outdated}
					correctionCount={correctionsList.length}
					onreview={runReview}
					onideas={openIdeas}
					onshowreview={showReview}
				/>
			{:else if review && anchoring}
				<EntryReviewView
					bind:this={reviewView}
					{review}
					{anchoring}
					text={draft.text}
					title={draft.title}
					date={draft.date}
					studyLang={studyLanguage ?? language}
					{studyLanguage}
					{explanationLang}
					{outdated}
					{reviewing}
					{reviewGate}
					{phone}
					sheetCount={sheetCorrections.length}
					openId={openCorrectionId}
					{followups}
					available={aiAvailable}
					banner={aiBanner}
					{providerNames}
					onopen={openCorrection}
					onopensheet={() => {
						openCorrection(sheetCorrections[0].annotation.id);
						correctionSheet = true;
					}}
					onreview={runReview}
					onedit={backToEdit}
				/>
			{/if}

			<div class="live" aria-live="polite">{reviewStatus}</div>
			{#if failure}
				<p class="error" role="alert">
					{failure.text}
					{#if failure.settingsLink}<a href="/settings?tab=ai">{t('journal.openAiSettings')}</a>{/if}
				</p>
			{/if}
			{#if deleteError}<p class="error" role="alert">{deleteError}</p>{/if}
			{#if mode === 'edit'}
				<div class="danger-foot">
					<Button variant="plain" tone="danger" onclick={askDelete}>{t('journal.editor.delete')}</Button>
				</div>
			{/if}
		{/if}
	</div>

	{#if !phone}
		<div class="margin-col" bind:this={margin}>
			{#if mode === 'review' && review && anchoring}
				<JournalMargin
					mode="corrections"
					corrections={correctionsList}
					openId={openCorrectionId}
					onopen={openCorrection}
					workspaceId={ws}
					gate={ideasGate}
					onstart={startFromIdea}
					studyLang={studyLanguage ?? language}
					{explanationLang}
					ask={askContext}
				/>
			{:else}
				<JournalMargin
					mode="ideas"
					corrections={[]}
					openId={null}
					onopen={() => {}}
					workspaceId={ws}
					gate={ideasGate}
					onstart={startFromIdea}
					studyLang={studyLanguage ?? language}
					{explanationLang}
				/>
			{/if}
		</div>
	{/if}
</div>

{#if draft.entry}
	{@const current = draft.entry}
	<ConfirmSheet
		bind:open={confirmingDelete}
		title={t('journal.editor.deleteQuestion')}
		text={t('journal.editor.deleteWhy')}
		confirmLabel={t('journal.editor.yesDelete')}
		busy={deleting}
		error={deleteError}
		onconfirm={() => void confirmDelete()}
	/>
	{#if shareOpen && draft.persisted}
		<Sheet bind:open={shareOpen} title={t('journalShare.panel.title')} label={t('journalShare.panel.title')}>
			{#key current.id}<EntrySharePanel {workspaceId} entryId={current.id} />{/key}
		</Sheet>
	{/if}
{/if}

{#if phone}
	{#if correctionSheet}
		<CorrectionSheet
			mode="corrections"
			corrections={sheetCorrections}
			openId={openCorrectionId}
			onopen={openCorrection}
			onclose={closeCorrectionSheet}
			workspaceId={ws}
			gate={ideasGate}
			onstart={startFromIdea}
			studyLang={studyLanguage ?? language}
			{explanationLang}
			ask={askContext}
		/>
	{/if}
	{#if ideasSheet}
		<CorrectionSheet
			mode="ideas"
			corrections={[]}
			openId={null}
			onopen={() => {}}
			onclose={closeIdeasSheet}
			workspaceId={ws}
			gate={ideasGate}
			onstart={startFromIdea}
			studyLang={studyLanguage ?? language}
			{explanationLang}
		/>
	{/if}
{/if}

<style>
	h1:focus {
		outline: none;
	}

	.entry-layout {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--space-6);
		align-items: start;
	}
	.page {
		min-width: 0;
		display: grid;
		gap: var(--space-3);
		align-content: start;
		max-width: 38em;
		justify-self: center;
		width: 100%;
	}
	.margin-col {
		min-width: 0;
		border-inline-start: 1px solid var(--hair);
		padding-inline-start: var(--space-4);
	}
	.head {
		display: flex;
		align-items: center;
		gap: var(--space-2);
		margin-inline-start: calc(-1 * var(--space-2));
	}
	.head .day {
		flex: 1;
		min-width: 0;
		font-size: var(--font-size-l);
		font-weight: var(--weight-heavy);
	}
	.danger-foot {
		display: flex;
		justify-content: center;
		margin-top: var(--space-6);
	}
	.live {
		min-height: 1.4em;
		font-size: var(--font-size-label);
	}
	.error {
		color: var(--readable-bad);
	}
	@media (max-width: 61.24rem) {
		.entry-layout {
			grid-template-columns: minmax(0, 1fr);
		}
		.margin-col {
			display: none;
		}
	}
	@media (min-width: 45rem) {
		.entry-layout.page-with-margin {
			grid-template-columns: minmax(0, 1fr) 16rem;
		}
	}
</style>
