<script lang="ts">
	import { t } from '#lib/i18n/index.ts';
	import { pageTitle } from '#lib/routing/pageTitle.ts';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { onMount } from 'svelte';
	import { aiButtonGate, entryTitle } from './editorLogic';
	import EntryEditor from './EntryEditor.svelte';
	import EntriesColumn from './EntriesColumn.svelte';
	import JournalMargin from './JournalMargin.svelte';
	import CorrectionSheet from './CorrectionSheet.svelte';
	import { studyLang } from '#lib/i18n/lang.ts';
	import { PHONE_MEDIA_QUERY } from '#lib/frame/breakpoint.ts';
	import Button from '#lib/ui/Button.svelte';
	import PhotoImport from './PhotoImport.svelte';
	import JournalSettingsView from './JournalSettings.svelte';
	import TalkPage from './conversation/TalkPage.svelte';
	import ConversationView from './conversation/ConversationView.svelte';
	import { getCapabilities } from './api';
	import { getJournalSettings } from './store';
	import { journalHref, parseJournalRoute } from './route';
	import type { Capabilities } from './types';
	import { useSession } from '#lib/context/context.ts';
	import { AI_ID } from '#lib/features/index.ts';
	import { aiReady } from '#lib/features/aiReady.svelte.ts';
	import FeatureGate from '#lib/features/FeatureGate.svelte';
	const session = useSession();

	let { rest }: { rest: string } = $props();

	const route = $derived(parseJournalRoute(rest));
	const workspace = $derived(session.workspaces.current);

	// What the AI buttons may do, from the server's capabilities. null while loading.
	let capabilities = $state<Capabilities | null>(null);
	let capError = $state(false);

	const aiAvailable = $derived(capabilities ? capabilities.ai.available : capError ? false : null);
	// Without AI (the switch off or no AI key, aiReady): no ideas, no new conversation and no AI photo reading; the
	// conversations started before stay open to read (Talk lists them).
	const ai = $derived(aiReady(session));
	const ideasGate = $derived(aiButtonGate({ available: aiAvailable, chars: 1, forReview: false, off: !ai }));

	// A conversation partner only when the AI is ready: without it (aiReady) a conversation is read, never continued;
	// null (the capabilities loading) leaves the composer out too, so it never shows for a moment.
	const talkAvailable = $derived(ai ? aiAvailable : false);

	let seq = 0;
	$effect(() => {
		const id = workspace?.id;
		capabilities = null;
		capError = false;
		if (id === undefined) return;
		const mine = ++seq;
		getCapabilities(id)
			.then((c) => {
				if (mine === seq) capabilities = c;
			})
			.catch(async () => {
				// The session's AI status stands in (no offline reader then); without one the AI counts as unavailable.
				await session.ai.whenSettled();
				const ai = session.ai.status;
				if (mine !== seq) return;
				if (ai === null) capError = true;
				else capabilities = { ai, ocr: { available: false, languageReady: false, language: '' } };
			});
	});

	// The language the ideas' prompts are written in (the journal settings; with none stored, the interface language).
	let explanationLang = $state('en');
	let settingsSeq = 0;
	$effect(() => {
		const id = workspace?.id;
		// Read again whenever the view changes, so a language just chosen in the settings view applies on return.
		if (id === undefined || route.view === 'settings') return;
		const mine = ++settingsSeq;
		getJournalSettings(id).then(
			(s) => {
				if (mine === settingsSeq) explanationLang = s.explanationLanguage;
			},
			() => undefined
		);
	});

	// An entry belongs to one workspace: switching the workspace in the
	// header while one is open goes back to the list.
	let openedIn: number | undefined;
	$effect(() => {
		const id = workspace?.id;
		if (route.view === 'entry' || route.view === 'new' || route.view === 'photo' || route.view === 'conversation') {
			if (openedIn !== undefined && id !== undefined && id !== openedIn) {
				void goto(journalHref({ view: 'list' }), { replace: true });
			}
			openedIn = id;
		} else {
			openedIn = undefined;
		}
	});

	// A title from the address (an idea's) is cut to what the server takes.
	const newTitle = $derived(entryTitle(page.url.searchParams.get('title') ?? ''));

	let phone = $state(false);
	let ideasOpen = $state(false);

	onMount(() => {
		if (typeof matchMedia !== 'function') return;
		const mq = matchMedia(PHONE_MEDIA_QUERY);
		phone = mq.matches;
		const change = (event: MediaQueryListEvent): void => {
			phone = event.matches;
		};
		mq.addEventListener?.('change', change);
		return () => mq.removeEventListener?.('change', change);
	});

	// The column's ideas link shows on the phone only (the margin holds the ideas from 45rem on): it opens the sheet.
	function openIdeas(): void {
		ideasOpen = true;
	}

	function startIdea(title: string): void {
		ideasOpen = false;
		void goto(`/journal/new?title=${encodeURIComponent(title.trim())}`);
	}
</script>

<svelte:head>
	<title>{pageTitle(t('journal.title'))}</title>
</svelte:head>

<div class="page-body journal">
	{#if !workspace}
		<h1>{t('journal.title')}</h1>
		<p>{t('journal.chooseWorkspace')}</p>
	{:else if route.view === 'settings'}
		<JournalSettingsView {workspace} />
	{:else if route.view === 'talk'}
		<FeatureGate id={AI_ID}>
			{#key workspace.id}
				<TalkPage
					workspaceId={workspace.id}
					gate={ideasGate}
					studyLang={studyLang(workspace.language) ?? workspace.language}
					{explanationLang}
				/>
			{/key}
		</FeatureGate>
	{:else if route.view === 'conversation'}
		<FeatureGate id={AI_ID}>
			{#key `${workspace.id}:${route.id}`}
				<ConversationView
					workspaceId={workspace.id}
					id={route.id}
					studyLang={studyLang(workspace.language) ?? workspace.language}
					aiAvailable={talkAvailable}
				/>
			{/key}
		</FeatureGate>
	{:else if route.view === 'photo'}
		{#key workspace.id}
			<PhotoImport workspaceId={workspace.id} language={workspace.language} {capabilities} />
		{/key}
	{:else if route.view === 'entry' || route.view === 'new'}
		<h1 class="visually-hidden">{t('journal.title')}</h1>
		<a class="all-entries" href={journalHref({ view: 'list' })}>{t('journal.list.allEntries')}</a>
		<div class="journal-grid entry">
			<div class="entries-col">
				{#key workspace.id}
					<EntriesColumn
						workspaceId={workspace.id}
						workspaceName={workspace.name}
						language={workspace.language}
						currentId={route.view === 'entry' ? route.id : null}
						primaryNew={false}
					/>
				{/key}
			</div>
			{#key workspace.id}
				<EntryEditor
					workspaceId={workspace.id}
					entryId={route.view === 'entry' ? route.id : null}
					initialTitle={route.view === 'new' ? newTitle : ''}
					{aiAvailable}
					language={workspace.language}
				/>
			{/key}
		</div>
	{:else}
		<h1 class="visually-hidden">{t('journal.title')}</h1>
		<div class="journal-grid list">
			<div class="entries-col">
				{#key workspace.id}
					<EntriesColumn
						workspaceId={workspace.id}
						workspaceName={workspace.name}
						language={workspace.language}
						currentId={null}
						primaryNew={true}
						onideas={ai ? openIdeas : undefined}
					/>
				{/key}
			</div>
			<div class="empty-page">
				<p>{t('journal.list.pick')}</p>
				<Button variant="secondary" href={journalHref({ view: 'new' })}>{t('journal.list.write')}</Button>
			</div>
			{#if !phone}
				<div class="list-margin">
					{#key workspace.id}
						<JournalMargin
							mode="ideas"
							corrections={[]}
							openId={null}
							onopen={() => {}}
							workspaceId={workspace.id}
							gate={ideasGate}
							onstart={startIdea}
							studyLang={studyLang(workspace.language) ?? workspace.language}
							{explanationLang}
						/>
					{/key}
				</div>
			{/if}
		</div>
	{/if}
</div>

{#if ideasOpen && workspace}
	<CorrectionSheet
		mode="ideas"
		corrections={[]}
		openId={null}
		onopen={() => {}}
		onclose={() => (ideasOpen = false)}
		workspaceId={workspace.id}
		gate={ideasGate}
		onstart={startIdea}
		studyLang={studyLang(workspace.language) ?? workspace.language}
		{explanationLang}
	/>
{/if}

<style>
	.journal {
		max-width: 76rem;
	}
	.journal-grid {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--space-5);
		align-items: start;
	}
	.entries-col,
	.list-margin,
	.empty-page {
		min-width: 0;
	}
	.empty-page {
		display: grid;
		gap: var(--space-3);
		align-content: start;
		justify-items: start;
		max-width: 38em;
	}
	.all-entries {
		display: none;
		margin-bottom: var(--space-3);
		color: var(--readable-muted);
	}
	@media (max-width: 44.99rem) {
		.journal-grid.list .empty-page,
		.journal-grid.list .list-margin,
		.journal-grid.entry .entries-col {
			display: none;
		}
	}
	@media (min-width: 45rem) {
		.journal-grid.list {
			grid-template-columns: 13rem minmax(0, 1fr);
		}
		.journal-grid.list .empty-page {
			display: none;
		}
		.journal-grid.entry .entries-col {
			display: none;
		}
		.entries-col {
			border-inline-end: 1px solid var(--hair);
			padding-inline-end: var(--space-3);
		}
		.list-margin {
			border-inline-start: 1px solid var(--hair);
			padding-inline-start: var(--space-3);
		}
		.all-entries {
			display: inline-block;
		}
	}
	/* Desktop (#369): the entries 16rem wide so their rows do not wrap word by word; the list view shows its page
	   again between the entries and the margin (it was hidden from 45rem on and never came back, which left the
	   third column empty). */
	@media (min-width: 62.5rem) {
		.journal-grid.list {
			grid-template-columns: 16rem minmax(0, 1fr) 16rem;
		}
		.journal-grid.list .empty-page {
			display: grid;
		}
		.journal-grid.entry {
			grid-template-columns: 16rem minmax(0, 1fr);
		}
		.journal-grid.list .entries-col,
		.journal-grid.entry .entries-col {
			display: block;
		}
		.all-entries {
			display: none;
		}
	}
</style>
