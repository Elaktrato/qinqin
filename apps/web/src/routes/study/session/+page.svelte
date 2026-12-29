<script lang="ts">
	import { pageTitle } from '#lib/routing/pageTitle.ts';
	import { t } from '#lib/i18n/index.ts';
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { useShortcutScope } from '#lib/shortcuts/store.svelte.ts';
	import ReviewRound from '#lib/features/grammar/review/ReviewRound.svelte';
	import { loadConfig, saveConfig, type StudySessionConfig } from '#lib/features/flashcards/session/session.ts';
	import { safeFrom } from '#lib/routing/here.ts';
	import { provideCardFace } from '#lib/features/flashcards/face/cardFace.svelte.ts';
	import type { CardHints } from '#lib/features/flashcards/face/cardHints.svelte.ts';
	import { useRomanisation } from '#lib/languages/useRomanisation.ts';
	import { KIND_TASK_LABELS } from '#lib/features/flashcards/face/kinds.ts';
	import StateNote from '#lib/ui/StateNote.svelte';
	import Skeleton from '#lib/ui/Skeleton.svelte';
	import { useApp } from '#lib/context/context.ts';
	import { useSession } from '#lib/context/context.ts';
	import { SessionHints } from '#lib/features/flashcards/session/sessionHints.svelte.ts';
	import {
		StudySessionController,
		sessionConfigPresent
	} from '#lib/features/flashcards/session/sessionController.svelte.ts';
	import { SessionSummary } from '#lib/features/flashcards/session/sessionSummary.svelte.ts';
	import SessionFace from '#lib/features/flashcards/session/SessionFace.svelte';
	import SessionDoneView from '#lib/features/flashcards/session/SessionDoneView.svelte';
	import SessionMenus from '#lib/features/flashcards/session/SessionMenus.svelte';
	import { useFocusFrame } from '#lib/frame/focusFrame.svelte.ts';

	// A task flow: the frame's top and bottom bars step aside while it is on screen (design review 2026-12-29).
	useFocusFrame();

	const session = useSession();
	const app = useApp();

	// The session's keys come from the shortcut registry (#306): the learner's own keys, else the defaults.
	const shortcuts = useShortcutScope('study');
	useShortcutScope('study.flip', shortcuts);
	useShortcutScope('study.grade', shortcuts);

	// The open page (#101): the card registers its primary action here.
	provideCardFace();

	// Hidden romanisation (#284): the hidden readings are the last hint step.
	const romanisation = useRomanisation();
	// The hints of the card on screen (#215, sessionHints.svelte.ts). Its effect (the shown card's picture) is the
	// page's first after the shortcut scopes; the session's effects follow in the controller's constructor.
	// The card's hint state, bound from its HintScope (a page $state, as the binding was before #418).
	let cardHints = $state<CardHints | null>(null);
	const hints: SessionHints = new SessionHints({
		session,
		romanisation,
		cardHints: () => cardHints,
		shownEntryId: () => ctl.shownCard?.entry.id,
		history: () => [...ctl.reviews, ...ctl.sessionReviews]
	});

	// The SPA has no SSR, so the tab's setup is readable during init.
	const config = loadConfig();
	const missingConfig = !sessionConfigPresent();

	// The session's state, data and keys (sessionController.svelte.ts); the done board's numbers (sessionSummary).
	const ctl: StudySessionController = new StudySessionController({
		session,
		app,
		config,
		missingConfig,
		shortcuts,
		hints
	});
	const summary = new SessionSummary(ctl);

	/**
	 * backToStudy returns to the page the session was started from; `reopen`
	 * opens the study modal there (an empty, failed or ended session), a
	 * finished session does not (the study modal design, 4.6).
	 */
	function backToStudy(event: MouseEvent | null, reopen: boolean): void {
		event?.preventDefault();
		void goto(safeFrom(config.from)).then(() => {
			if (reopen && session.alive) session.studyModal.show();
		});
	}

	/** startFollowUp starts another session on this page (10 more cards, the hard ones): a fresh load of it. */
	function startFollowUp(next: StudySessionConfig): void {
		saveConfig(next);
		location.reload();
	}

	// After the controller's effects: they return at once while the setup is missing, the only case this acts on.
	onMount(() => {
		if (missingConfig) void goto('/study', { replace: true });
	});
</script>

<svelte:head>
	<title>{pageTitle(t('study.session.title'), t('study.setup.title'))}</title>
</svelte:head>

<svelte:window onkeydown={ctl.onKeydown} />

<div class="page-body session" class:open={ctl.viewing !== null || (ctl.currentItem !== undefined && !ctl.complete)}>
	{#if (ctl.missingConfig || ctl.workspaceMismatch || ctl.loadError || ctl.noWorkspace || ctl.loading || ctl.queue.length === 0) && !ctl.showGrammar}
		<!-- The face and the summary carry their own h1; every state between them keeps the page outline. -->
		<h1 class="visually-hidden">{t('study.session.title')}</h1>
	{/if}
	{#if ctl.missingConfig}
		<Skeleton shape="text" label={t('study.session.opening')} />
	{:else if ctl.workspaceMismatch}
		<StateNote
			kind="error"
			level={2}
			title={t('study.session.unavailable')}
			text={ctl.workspaceMismatch}
			action={{
				label: t('study.session.back'),
				href: '/study',
				onclick: (e: MouseEvent) => backToStudy(e, true)
			}}
		/>
	{:else if ctl.loadError}
		<StateNote
			kind="error"
			level={2}
			title={t('study.session.unavailable')}
			text={ctl.loadError}
			action={{ label: t('study.session.retry'), onclick: ctl.retryLoad }}
		/>
		<p class="back">
			<a class="back-link" href="/study" onclick={(e: MouseEvent) => backToStudy(e, true)}>
				{t('study.session.back')}
			</a>
		</p>
	{:else if ctl.noWorkspace}
		<StateNote
			kind="no-workspace"
			level={2}
			title={t('study.session.noWorkspace')}
			text={t('study.session.noWorkspaceText')}
			action={{
				label: t('study.session.back'),
				href: '/study',
				onclick: (e: MouseEvent) => backToStudy(e, true)
			}}
		/>
	{:else if ctl.loading}
		<div class="loading"><Skeleton shape="text" count={4} label={t('study.session.loading')} /></div>
	{:else if ctl.showGrammar}
		<ReviewRound embedded onDone={ctl.grammarFinished} />
	{:else if ctl.queue.length === 0 && ctl.sessionGrammarRuns.length === 0}
		<StateNote
			kind="empty"
			level={2}
			title={ctl.focusMode
				? t('study.focus.empty')
				: ctl.practiceMode !== null
					? t('study.session.practiceEmpty')
					: t('study.session.empty')}
			text={ctl.focusMode
				? t('study.focus.emptyText')
				: ctl.practiceMode !== null
					? t('study.session.practiceEmptyText')
					: t('study.session.emptyText')}
			action={{
				label: t('study.session.back'),
				href: '/study',
				onclick: (e: MouseEvent) => backToStudy(e, true)
			}}
		/>
	{:else if (ctl.complete || ctl.queue.length === 0) && ctl.viewing === null}
		<SessionDoneView {ctl} {summary} {config} {backToStudy} {startFollowUp} />
	{:else if ctl.viewing !== null || ctl.currentItem !== undefined}
		{@const item = ctl.shownCard?.item ?? ctl.viewing?.item ?? ctl.currentItem!}
		{@const kindLabel = KIND_TASK_LABELS[item.kind]}
		<SessionFace
			{ctl}
			{hints}
			{shortcuts}
			{item}
			{kindLabel}
			onend={() => backToStudy(null, true)}
			bind:cardHints
		/>
	{/if}
	<SessionMenus {ctl} />
	<!-- Always present: each grade is announced once, after its card has gone. -->
	<p class="graded visually-hidden" role="status" aria-live="polite">{ctl.gradedMessage}</p>
</div>

<style>
	.session.open {
		max-width: none;
		padding: 0;
	}

	.loading {
		max-width: 34rem;
		margin: var(--space-6) auto 0;
	}

	.back {
		margin: 0;
		text-align: center;
	}

	.back-link {
		display: inline-flex;
		align-items: center;
		min-height: var(--hit);
		color: var(--reading-accent);
		font-weight: var(--weight-bold);
	}
</style>
