<script lang="ts">
	// The card menu (#359, design §12) and the Undo strip of "Not today" in a study session (#418). Markup moved from
	// the session page unchanged: two sibling blocks, as there.
	import { t } from '#lib/i18n/index.ts';
	import CardMenu from '#lib/features/flashcards/face/CardMenu.svelte';
	import { KIND_TASK_LABELS } from '#lib/features/flashcards/face/kinds.ts';
	import UndoStrip from '#lib/ui/UndoStrip.svelte';
	import { reviewCountFor } from './cardFlow';
	import type { StudySessionController } from './sessionController.svelte';

	let { ctl }: { ctl: StudySessionController } = $props();
</script>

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
