<script lang="ts">
	// The session-done board of a study session (#359, #418): SessionDone with this session's numbers and notes.
	// Markup moved from the session page unchanged; navigation stays the page's (backToStudy, startFollowUp).
	import { t } from '#lib/i18n/index.ts';
	import { useApp } from '#lib/context/context.ts';
	import { safeFrom } from '#lib/routing/here.ts';
	import SessionDone from '#lib/features/flashcards/face/SessionDone.svelte';
	import { flashcardsHref } from '#lib/features/flashcards/route.ts';
	import { hardOnesConfig, moreCardsConfig } from './doneSummary';
	import { LEECHES_QUERY } from './leechStep';
	import type { StudySessionConfig } from './session';
	import type { StudySessionController } from './sessionController.svelte';
	import type { SessionSummary } from './sessionSummary.svelte';

	const app = useApp();

	let {
		ctl,
		summary,
		config,
		backToStudy,
		startFollowUp
	}: {
		ctl: StudySessionController;
		summary: SessionSummary;
		config: StudySessionConfig;
		backToStudy: (event: MouseEvent | null, reopen: boolean) => void;
		startFollowUp: (next: StudySessionConfig) => void;
	} = $props();
</script>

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
	onhard={summary.troubleRows.length > 0
		? () =>
				startFollowUp(
					hardOnesConfig(
						summary.troubleRows.map((row) => row.cardId),
						config
					)
				)
		: undefined}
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
