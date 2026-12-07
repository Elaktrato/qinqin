<script lang="ts">
	import { pageTitle } from '#lib/routing/pageTitle.ts';
	import { t } from '#lib/i18n/index.ts';
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { canSound } from '#lib/audio/button.ts';
	import { useShortcutScope } from '#lib/shortcuts/store.svelte.ts';
	import { ariaKeys } from '#lib/shortcuts/labels.ts';
	import ClozeCard from '#lib/features/flashcards/cards/ClozeCard.svelte';
	import ReverseCard from '#lib/features/flashcards/cards/ReverseCard.svelte';
	import SentenceCard from '#lib/features/flashcards/cards/SentenceCard.svelte';
	import ReadCard from '#lib/features/flashcards/cards/ReadCard.svelte';
	import ListeningCard from '#lib/features/flashcards/cards/ListeningCard.svelte';
	import DictationCard from '#lib/features/flashcards/cards/DictationCard.svelte';
	import SpeakingCard from '#lib/features/flashcards/cards/SpeakingCard.svelte';
	import ToneCard from '#lib/features/flashcards/cards/ToneCard.svelte';
	import VocabCard from '#lib/features/flashcards/cards/VocabCard.svelte';
	import WritingCard from '#lib/features/flashcards/cards/WritingCard.svelte';
	import { reviewCountFor } from '#lib/features/flashcards/session/cardFlow.ts';
	import ReviewRound from '#lib/features/grammar/review/ReviewRound.svelte';
	import { MAX_RESHOWS } from '#lib/features/flashcards/session/requeue.ts';
	import { loadConfig, saveConfig, type StudySessionConfig } from '#lib/features/flashcards/session/session.ts';
	import { hardOnesConfig, moreCardsConfig } from '#lib/features/flashcards/session/doneSummary.ts';
	import SessionDone from '#lib/features/flashcards/face/SessionDone.svelte';
	import CardMenu from '#lib/features/flashcards/face/CardMenu.svelte';
	import { safeFrom } from '#lib/routing/here.ts';
	import { companionNote, showCompanionNote } from '#lib/features/flashcards/session/sessionStart.ts';
	import { LEECHES_QUERY } from '#lib/features/flashcards/session/leechStep.ts';
	import { flashcardsHref } from '#lib/features/flashcards/route.ts';
	import NoteAnswer from '#lib/notes/NoteAnswer.svelte';
	import StudyFace from '#lib/features/flashcards/face/StudyFace.svelte';
	import GradeBar from '#lib/features/flashcards/face/GradeBar.svelte';
	import { provideCardFace } from '#lib/features/flashcards/face/cardFace.svelte.ts';
	import type { CardHints } from '#lib/features/flashcards/face/cardHints.svelte.ts';
	import HintScope from '#lib/features/flashcards/face/HintScope.svelte';
	import { useRomanisation } from '#lib/languages/useRomanisation.ts';
	import { KIND_TASK_LABELS } from '#lib/features/flashcards/face/kinds.ts';
	import Button from '#lib/ui/Button.svelte';
	import Tag from '#lib/ui/Tag.svelte';
	import StateNote from '#lib/ui/StateNote.svelte';
	import Skeleton from '#lib/ui/Skeleton.svelte';
	import UndoStrip from '#lib/ui/UndoStrip.svelte';
	import { useApp } from '#lib/context/context.ts';
	import { useSession } from '#lib/context/context.ts';
	import { SessionHints } from '#lib/features/flashcards/session/sessionHints.svelte.ts';
	import { StudySessionController, hearsFirst, sessionConfigPresent } from '#lib/features/flashcards/session/sessionController.svelte.ts';
	import { SessionSummary } from '#lib/features/flashcards/session/sessionSummary.svelte.ts';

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
	const ctl: StudySessionController = new StudySessionController({ session, app, config, missingConfig, shortcuts, hints });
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
			action={{ label: t('study.session.back'), href: '/study', onclick: (e: MouseEvent) => backToStudy(e, true) }}
		/>
	{:else if ctl.loadError}
		<StateNote kind="error" level={2} title={t('study.session.unavailable')} text={ctl.loadError} action={{ label: t('study.session.retry'), onclick: ctl.retryLoad }} />
		<p class="back"><a class="back-link" href="/study" onclick={(e: MouseEvent) => backToStudy(e, true)}>{t('study.session.back')}</a></p>
	{:else if ctl.noWorkspace}
		<StateNote
			kind="no-workspace"
			level={2}
			title={t('study.session.noWorkspace')}
			text={t('study.session.noWorkspaceText')}
			action={{ label: t('study.session.back'), href: '/study', onclick: (e: MouseEvent) => backToStudy(e, true) }}
		/>
	{:else if ctl.loading}
		<div class="loading"><Skeleton shape="text" count={4} label={t('study.session.loading')} /></div>
	{:else if ctl.showGrammar}
		<ReviewRound embedded onDone={ctl.grammarFinished} />
	{:else if ctl.queue.length === 0 && ctl.sessionGrammarRuns.length === 0}
		<StateNote
			kind="empty"
			level={2}
			title={ctl.focusMode ? t('study.focus.empty') : ctl.practiceMode !== null ? t('study.session.practiceEmpty') : t('study.session.empty')}
			text={ctl.focusMode ? t('study.focus.emptyText') : ctl.practiceMode !== null ? t('study.session.practiceEmptyText') : t('study.session.emptyText')}
			action={{ label: t('study.session.back'), href: '/study', onclick: (e: MouseEvent) => backToStudy(e, true) }}
		/>
	{:else if (ctl.complete || ctl.queue.length === 0) && ctl.viewing === null}
		<SessionDone
			line={summary.doneLine}
			xpLine={summary.doneXpLine}
			split={summary.doneSplit}
			goal={ctl.goalView}
			trouble={summary.troubleRows}
			next={summary.doneNext}
			leeches={ctl.newLeeches}
			leechHref={`${flashcardsHref({ view: 'cards' })}?${LEECHES_QUERY}`}
			still={!(app.theme.preview ?? app.theme.appearance).waterMotion}
			homeLabel={t('study.done.home')}
			homeHref={safeFrom(config.from)}
			onhome={(e: MouseEvent) => backToStudy(e, false)}
			onmore={() => startFollowUp(moreCardsConfig(config))}
			onhard={summary.troubleRows.length > 0 ? () => startFollowUp(hardOnesConfig(summary.troubleRows.map((row) => row.cardId), config)) : undefined}
			onback={ctl.steps.length > 0 ? () => void ctl.goBack() : undefined}
		>
			{#snippet notes()}
				{#if ctl.recordsAsPractice}
					<p data-practice-unchanged>{t('study.session.practiceUnchanged')}</p>
				{/if}
				{#if ctl.sessionGrammarRuns.length > 0}
					<p>{t('study.done.grammar', { count: ctl.sessionGrammarRuns.length })}</p>
				{/if}
				{#if ctl.reshown > 0}
					<p>{t('study.done.reshown', { count: ctl.reshown })}</p>
				{/if}
			{/snippet}
		</SessionDone>
	{:else if ctl.viewing !== null || ctl.currentItem !== undefined}
		{@const item = ctl.shownCard?.item ?? ctl.viewing?.item ?? ctl.currentItem!}
		{@const kindLabel = KIND_TASK_LABELS[item.kind]}
		<StudyFace
			{kindLabel}
			onend={() => backToStudy(null, true)}
			onmenu={ctl.menuCard !== null ? ctl.openMenu : undefined}
			menuOpen={ctl.menuOpen}
			{...ctl.deckAndLevel(item)}
			cardLabel={t('study.session.cardLabel', { kind: kindLabel })}
			headingLabel={t('study.session.cardHeading', {
				kind: kindLabel,
				position: ctl.queueProgress.position,
				total: ctl.queueProgress.total
			})}
			progress={ctl.queueProgress}
			countText={ctl.queueProgress.pending > 0
				? t('study.session.progressRepeat', {
						position: ctl.queueProgress.position,
						total: ctl.queueProgress.total,
						count: ctl.queueProgress.pending
					})
				: t('study.session.count', { position: ctl.queueProgress.position, total: ctl.queueProgress.total })}
			done={ctl.shownDone && ctl.shownCard !== null}
			keys={ctl.ownKeys
				? ctl.ownKeysLine
				: ctl.viewing !== null
				? ctl.viewing.suspended === true
					? t('study.session.suspendedKeys')
					: t('study.session.regrade.keys')
				: ctl.withSuspendKey(ctl.withBackKey(ctl.withHintKey(
						ctl.done && canSound(ctl.currentAudio) && !hearsFirst(item)
							? t('study.session.keysPlays', { keys: ctl.keyHints[item.kind] })
							: ctl.keyHints[item.kind]
					)))}
			bind:heading={ctl.faceHeading}
		>
			{#snippet chips()}
				{#if ctl.practiceLabel !== null}
					<Tag>{ctl.practiceLabel}</Tag>
				{/if}
				{#if ctl.viewing !== null && ctl.viewing.suspended === true}
					<Tag>{t('study.session.suspendedChip')}</Tag>
				{:else if ctl.viewing !== null && ctl.viewing.grade !== null}
					<Tag>{t('study.session.regrade.chip', { grade: ctl.gradeNames[ctl.viewing.grade] })}</Tag>
				{/if}
				{#if item.kind === 'sentence' && ctl.shownCard !== null}
					<Tag>{ctl.tierLabels[ctl.shownCard.tier]}</Tag>
				{/if}
				{#if item.reshow !== undefined}
					<Tag>{t('study.session.again', { n: item.reshow + 1, max: MAX_RESHOWS + 1 })}</Tag>
				{/if}
				{#if item.virtual && item.kind !== 'vocab'}
					<Tag>{t('study.session.new')}</Tag>
				{/if}
			{/snippet}
			{#snippet note()}
				{#if ctl.shownCard !== null}
					<NoteAnswer text={ctl.shownDone && !ctl.offlineSession ? ctl.sessionNotes.get(ctl.shownCard.item.entryId) : undefined} />
				{/if}
			{/snippet}
			{#snippet status()}
				{#if ctl.gradeError}
					<p class="error" role="alert">{ctl.gradeError}</p>
				{/if}
				{#if ctl.buryNote}
					<p class="hint" role="status">{ctl.buryNote}</p>
				{/if}
				{#if ctl.leechNote}
					<p class="hint leech-note" role="status" data-leech-note>{ctl.leechNote}</p>
				{/if}
				{#if ctl.orderNote}
					<p class="hint" role="status">{ctl.orderNote}</p>
				{/if}
				{#if showCompanionNote({ offline: ctl.offlineSession, kinds: ctl.kinds })}
					<p class="hint">{companionNote()}</p>
				{/if}
			{/snippet}
			{#snippet grades()}
				{#if ctl.viewing !== null && ctl.viewing.suspended === true}
					<div class="unsuspend">
						<Button variant="primary" disabled={ctl.grading} onclick={() => void ctl.unsuspendStep()}
							>{t('study.session.unsuspend')}</Button
						>
					</div>
				{:else if ctl.viewing !== null}
					<GradeBar
						intervals={ctl.backIntervals}
						suggested={ctl.viewing.suggested}
						chosen={ctl.viewing.grade}
						busy={ctl.grading}
						ongrade={(grade) => void ctl.regrade(grade)}
					/>
				{:else}
					<GradeBar
						intervals={ctl.intervals}
						suggested={ctl.suggested}
						busy={ctl.grading}
						ongrade={(grade, source) => void ctl.submitGrade(grade, source)}
						bind:buttons={ctl.gradeButtons}
					/>
				{/if}
			{/snippet}
			{#snippet aux()}
				{#if ctl.steps.length > 0}
					<Button
						variant="plain"
						aria-label={t('study.session.regrade.backLabel')}
						aria-keyshortcuts={ariaKeys(shortcuts.keysOf('study.back'))}
						disabled={ctl.grading || ctl.backAt === 0}
						onclick={() => void ctl.goBack()}>{t('study.session.regrade.back')}</Button
					>
				{/if}
				{#if ctl.viewing !== null}
					<Button variant="plain" aria-keyshortcuts="Escape" onclick={() => void ctl.leaveBack()}
						>{t('study.session.regrade.return')}</Button
					>
				{/if}
			{/snippet}

			{#if ctl.entryError}
				<div class="card-state">
					<p class="error" role="alert">{ctl.entryError}</p>
					<Button onclick={ctl.retryEntry}>{t('study.session.retry')}</Button>
				</div>
			{:else if ctl.shownCard === null}
				<p class="hint loading-card" role="status">{t('study.session.loadingCard')}</p>
			{:else}
				{@const current = ctl.shownCard}
				{@const starter = hints.starterOf(current)}
				{@const done = ctl.shownDone}
				{@const onCardDone = ctl.viewing === null ? ctl.onCardShown : ctl.noop}
				{#key ctl.viewing === null ? ctl.index : `back:${ctl.backAt}`}
					<HintScope plan={hints.hintPlanOf(current)} locked={done} bind:hints={cardHints}>
					{#if current.item.kind === 'vocab'}
						<VocabCard
							{starter}
							item={current.item}
							entry={current.entry}
							revealed={done}
							onDone={onCardDone}
							audio={ctl.currentAudio ?? undefined}
						/>
					{:else if current.item.kind === 'sentence' && current.sentence !== null}
						<SentenceCard
							item={current.item}
							entry={current.entry}
							sentence={current.sentence}
							tier={current.tier}
							seed={current.seed}
							language={ctl.sessionLanguage || current.entry.language}
							{done}
							onDone={onCardDone}
						/>
					{:else if current.item.kind === 'writing'}
						<WritingCard item={current.item} entry={current.entry} chars={current.chars} {done} onDone={onCardDone} />
					{:else if current.item.kind === 'reverse'}
						<ReverseCard
							bind:this={ctl.reverseCard}
							item={current.item}
							entry={current.entry}
							revealed={done}
							language={ctl.sessionLanguage || current.entry.language}
							onDone={onCardDone}
							audio={ctl.currentAudio ?? undefined}
						/>
					{:else if current.item.kind === 'cloze' && current.cloze !== undefined}
						<ClozeCard
							item={current.item}
							entry={current.entry}
							sentence={current.cloze.sentence}
							prompt={current.cloze.prompt}
							mode={current.cloze.mode}
							choices={current.cloze.choices}
							accepted={current.cloze.accepted}
							language={ctl.sessionLanguage || current.entry.language}
							{done}
							onDone={onCardDone}
						/>
					{:else if current.item.kind === 'read' && current.sentence !== null}
						<ReadCard
							item={current.item}
							entry={current.entry}
							sentence={current.sentence}
							revealed={done}
							language={ctl.sessionLanguage || current.entry.language}
							known={ctl.sessionKnown}
							studyWorkspaceId={ctl.sessionWorkspaceId}
							onDone={onCardDone}
							onTranslated={(next) => ctl.translatedSentences.set(next.id, next)}
						/>
					{:else if current.item.kind === 'listening' && current.listening !== undefined}
						<ListeningCard
							bind:this={ctl.listeningCard}
							item={current.item}
							entry={current.entry}
							revealed={done}
							onDone={onCardDone}
							audio={current.listening.audio}
							sound={current.listening.sound}
							noSound={current.listening.noSound}
							onPlay={(rate) => ctl.playCurrent(rate)}
							loadModel={current.listening.sound === 'clip' ? ctl.speakingModel(current.listening.audio) : undefined}
							onSkip={ctl.viewing === null && !current.item.virtual ? () => void ctl.skipListening(current.item) : undefined}
							homophones={ctl.homophones[String(current.entry.id)] ?? null}
						/>
					{:else if current.item.kind === 'dictation' && current.dictation !== undefined}
						<DictationCard
							bind:this={ctl.dictationCard}
							item={current.item}
							entry={current.entry}
							revealed={done}
							language={ctl.sessionLanguage || current.entry.language}
							onDone={onCardDone}
							audio={current.dictation.audio}
							sound={current.dictation.sound}
							noSound={current.dictation.noSound}
							settings={ctl.dictationSettings}
							onPlay={(rate) => ctl.playCurrent(rate)}
							loadModel={current.dictation.sound === 'clip' ? ctl.speakingModel(current.dictation.audio) : undefined}
							onSkip={ctl.viewing === null && !current.item.virtual ? () => void ctl.skipListening(current.item) : undefined}
						/>
					{:else if current.item.kind === 'speaking' && current.speaking !== undefined}
						{@const spoken = current.speaking}
						{@const takeKey = `${ctl.index}:${current.item.cardId}`}
						<SpeakingCard
							item={current.item}
							entry={current.entry}
							revealed={done}
							onDone={onCardDone}
							sound={spoken.sound}
							onPlay={() => ctl.playCurrent()}
							loadModel={spoken.sound === 'clip' ? ctl.speakingModel(spoken.audio) : undefined}
							accents={spoken.accents}
							kept={session.recordings.on}
							earlier={spoken.earlier}
							onTake={ctl.viewing === null ? (blob) => ctl.setSpokenTake({ key: takeKey, blob }) : undefined}
						/>
					{:else if current.item.kind === 'tone'}
						<ToneCard
							item={current.item}
							entry={current.entry}
							{done}
							onDone={onCardDone}
							audio={ctl.currentAudio ?? undefined}
						/>
					{/if}
					</HintScope>
				{/key}
			{/if}
		</StudyFace>
	{/if}
	{#if ctl.menuCard !== null}
		{@const entry = ctl.menuCard.entry}
		{@const last = ctl.lastStep}
		{@const seen = reviewCountFor(ctl.menuCard.item.cardId, [...ctl.reviews, ...ctl.sessionReviews])}
		<CardMenu
			bind:open={ctl.menuOpen}
			word={entry.written}
			wordLang={entry.language}
			line={`${KIND_TASK_LABELS[ctl.menuCard.item.kind]} · ${seen > 0 ? t('study.menu.seen', { count: seen }) : t('study.menu.new')}`}
			{entry}
			undo={last !== undefined && last.grade !== null && ctl.backAt === null
				? t('study.menu.undoSub', { grade: ctl.gradeNames[last.grade], word: last.shown.entry.written })
				: null}
			editHref={ctl.offlineSession ? null : `/entry/${entry.id}?edit=1`}
			entryHref={`/entry/${entry.id}`}
			canBury={ctl.canSuspend}
			canSuspend={ctl.canSuspend}
			canReport={!ctl.offlineSession}
			onundo={() => void ctl.goBack()}
			onbury={() => void ctl.buryCurrent()}
			onsuspend={() => void ctl.suspendCurrent()}
			onreported={(sent) => {
				if (sent) ctl.gradedMessage = t('study.menu.reported');
			}}
		/>
	{/if}
	{#if ctl.buryUndo !== null}
		<UndoStrip
			message={t('study.menu.buried')}
			onaction={() => void ctl.undoBury()}
			ondismiss={() => (ctl.buryUndo = null)}
		/>
	{/if}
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

	.hint {
		margin: 0;
		color: var(--readable-muted);
	}

	.loading-card {
		text-align: center;
	}

	.unsuspend {
		display: flex;
		justify-content: center;
	}

	.error {
		margin: 0;
		color: var(--readable-bad);
		font-weight: var(--weight-strong);
	}

	.card-state {
		display: grid;
		gap: var(--space-3);
		justify-items: start;
	}

</style>
