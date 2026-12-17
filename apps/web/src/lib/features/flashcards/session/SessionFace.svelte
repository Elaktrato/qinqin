<script lang="ts">
	// The study face of the session (#101, #418): the card's chrome (the status tags, the note, the status lines, the grade
	// bar, Back and Return) and the card itself, keyed by its showing. Markup and styles moved from the session
	// page unchanged; the state is the page's controller (sessionController.svelte.ts), the hints its SessionHints.
	import { t } from '#lib/i18n/index.ts';
	import { canSound } from '#lib/audio/button.ts';
	import type { ShortcutStore } from '#lib/shortcuts/store.svelte.ts';
	import { ariaKeys } from '#lib/shortcuts/labels.ts';
	import type { FlowItem } from './cardFlow';
	import { MAX_RESHOWS } from './requeue';
	import { companionNote, showCompanionNote } from './sessionStart';
	import NoteAnswer from '#lib/notes/NoteAnswer.svelte';
	import StudyFace from '#lib/features/flashcards/face/StudyFace.svelte';
	import GradeBar from '#lib/features/flashcards/face/GradeBar.svelte';
	import type { CardHints } from '#lib/features/flashcards/face/cardHints.svelte.ts';
	import HintScope from '#lib/features/flashcards/face/HintScope.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Sheet from '#lib/ui/Sheet.svelte';
	import LeechRescue from '#lib/features/flashcards/rescue/LeechRescue.svelte';
	import { hearsFirst, type StudySessionController } from './sessionController.svelte';
	import type { SessionHints } from './sessionHints.svelte';
	import SessionCard from './SessionCard.svelte';

	let {
		ctl,
		hints,
		shortcuts,
		item,
		kindLabel,
		onend,
		cardHints = $bindable()
	}: {
		ctl: StudySessionController;
		hints: SessionHints;
		shortcuts: ShortcutStore;
		/** The item the face shows (the page's {@const}: the shown card's, the step's or the current one). */
		item: FlowItem;
		kindLabel: string;
		onend: () => void;
		/** The card's hint state, bound from its HintScope. */
		cardHints?: CardHints | null;
	} = $props();

	// Between cards (#486): the next card is usually prepared already; when one still loads, "Loading card…" appears
	// only after a moment, so a quick swap never flashes it. The status region is there from the start.
	const LOADING_TEXT_DELAY_MS = 600;
	let slowCard = $state(false);
	$effect(() => {
		if (ctl.shownCard !== null) {
			slowCard = false;
			return;
		}
		const timer = setTimeout(() => (slowCard = true), LOADING_TEXT_DELAY_MS);
		return () => clearTimeout(timer);
	});

	// The leech rescue (sessionRescue.ts): the card the leech line is about, while the session still has it.
	const rescueCard = $derived(
		ctl.leechCardId === null ? null : (ctl.cards.find((card) => card.id === ctl.leechCardId) ?? null)
	);

	// The status tags of this showing (#486: plain text, so the header counts them in its three places).
	const statusTags = $derived.by(() => {
		const out: string[] = [];
		if (ctl.practiceLabel !== null) out.push(ctl.practiceLabel);
		if (ctl.viewing !== null && ctl.viewing.suspended === true) out.push(t('study.session.suspendedChip'));
		else if (ctl.viewing !== null && ctl.viewing.grade !== null)
			out.push(t('study.session.regrade.chip', { grade: ctl.gradeNames[ctl.viewing.grade] }));
		if (item.kind === 'sentence' && ctl.shownCard !== null) out.push(ctl.tierLabels[ctl.shownCard.tier]);
		if (item.reshow !== undefined) out.push(t('study.session.again', { n: item.reshow + 1, max: MAX_RESHOWS + 1 }));
		if (item.virtual && item.kind !== 'vocab') out.push(t('study.session.new'));
		return out;
	});
</script>

<StudyFace
	{kindLabel}
	{onend}
	onmenu={ctl.openMenu}
	menuDisabled={ctl.menuCard === null}
	menuOpen={ctl.menuOpen}
	{...ctl.deckAndLevel(item)}
	tags={statusTags}
	cardLabel={t('study.session.cardLabel', { kind: kindLabel })}
	headingLabel={t('study.session.cardHeading', {
		kind: kindLabel,
		position: ctl.queueProgress.position,
		total: ctl.queueProgress.total
	})}
	progress={ctl.queueProgress}
	countText={t('study.session.count', { position: ctl.queueProgress.position, total: ctl.queueProgress.total })}
	done={ctl.shownDone && ctl.shownCard !== null}
	keys={ctl.ownKeys
		? ctl.ownKeysLine
		: ctl.viewing !== null
			? ctl.viewing.suspended === true
				? t('study.session.suspendedKeys')
				: t('study.session.regrade.keys')
			: ctl.withSuspendKey(
					ctl.withBackKey(
						ctl.withHintKey(
							ctl.done && canSound(ctl.currentAudio) && !hearsFirst(item)
								? t('study.session.keysPlays', { keys: ctl.keyHints[item.kind] })
								: ctl.keyHints[item.kind]
						)
					)
				)}
	bind:heading={ctl.faceHeading}
>
	{#snippet note()}
		{#if ctl.shownCard !== null}
			<NoteAnswer
				text={ctl.shownDone && !ctl.offlineSession
					? ctl.sessionNotes.get(ctl.shownCard.item.entryId)
					: undefined}
			/>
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
			{#if rescueCard !== null}
				<div class="rescue-open">
					<Button variant="plain" onclick={() => (ctl.rescueOpen = true)} data-leech-rescue-open>
						{t('study.session.leech.rescue')}
					</Button>
				</div>
			{/if}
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
				<Button variant="primary" disabled={ctl.grading} onclick={() => void ctl.unsuspendStep()}>
					{t('study.session.unsuspend')}
				</Button>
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
				onclick={() => void ctl.goBack()}
			>
				{t('study.session.regrade.back')}
			</Button>
		{/if}
		{#if ctl.viewing !== null}
			<Button variant="plain" aria-keyshortcuts="Escape" onclick={() => void ctl.leaveBack()}>
				{t('study.session.regrade.return')}
			</Button>
		{/if}
	{/snippet}

	{#if ctl.entryError}
		<div class="card-state">
			<p class="error" role="alert">{ctl.entryError}</p>
			<Button onclick={ctl.retryEntry}>{t('study.session.retry')}</Button>
		</div>
	{:else if ctl.shownCard === null}
		<p class="hint loading-card" role="status">{slowCard ? t('study.session.loadingCard') : ''}</p>
	{:else}
		{@const current = ctl.shownCard}
		{@const starter = hints.starterOf(current)}
		{@const done = ctl.shownDone}
		{@const onCardDone = ctl.viewing === null ? ctl.onCardShown : ctl.noop}
		<!-- Keyed on the card shown, not the queue position: the index moves on before the next card is resolved, and a
			 prepared card (#486) replaces the previous one without a gap, so an index key would keep the previous card's
			 instance (a writing pad with the previous character). -->
		{#key ctl.viewing === null ? current : `back:${ctl.backAt}`}
			<HintScope plan={hints.hintPlanOf(current)} locked={done} bind:hints={cardHints}>
				<SessionCard {ctl} {current} {starter} {done} {onCardDone} />
			</HintScope>
		{/key}
	{/if}
</StudyFace>

{#if rescueCard !== null && ctl.sessionWorkspaceId !== null}
	<Sheet
		bind:open={ctl.rescueOpen}
		title={t('flashcards.rescue.title')}
		label={t('flashcards.rescue.title')}
		onclose={() => (ctl.rescueError = '')}
	>
		<LeechRescue
			card={rescueCard}
			workspaceId={ctl.sessionWorkspaceId}
			language={ctl.sessionLanguage}
			today={ctl.studyDay.today()}
			busy={ctl.rescueBusy || ctl.grading}
			onchange={(change) => void ctl.rescueLeech(change)}
		/>
		{#if ctl.rescueError}<p class="error" role="alert">{ctl.rescueError}</p>{/if}
	</Sheet>
{/if}

<style>
	.hint {
		margin: 0;
		color: var(--readable-muted);
	}

	.rescue-open {
		display: flex;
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
