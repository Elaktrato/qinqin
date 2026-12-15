<script lang="ts">
	// Home: "Read next" (#183), an optional widget (not in the default layout): the two texts nearest the learner's
	// target, one tap away; the full list and the target are on the library page.
	import { goto } from '$app/navigation';
	import { t } from '#lib/i18n/index.ts';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { Button } from '#lib/ui/index.ts';
	import { useSession } from '#lib/context/context.ts';
	import { onStudyChange } from '#lib/studycore/data.ts';
	import { onCourseChange } from '#lib/features/courses/courseData.ts';
	import WidgetCard from '#lib/widgets/WidgetCard.svelte';
	import { heldValue, holdValue } from '#lib/widgets/widgetLoad.svelte.ts';
	import type { WidgetStatus } from '#lib/widgets/types.ts';
	import { LIBRARY_HREF, bookHref } from '../route';
	import type { ReadNextAnswer, ReadNextCandidate } from './api';
	import { addGraded, loadReadNext, type LearnerMemo } from './load';
	import ReadNextRows from './ReadNextRows.svelte';
	import { rankCandidates, shownCandidates } from './suggest';
	import { readTarget } from './target';
	import { ReadNextView } from './view.svelte';

	const SHOWN = 2;
	const HELD = 'read-next';
	const session = useSession();
	const workspace = $derived(session.workspaces.current);

	let view = $state.raw<ReadNextView | null>(null);
	let busy = $state<string | null>(null);
	let actionError = $state('');

	$effect(() => {
		const ws = workspace;
		if (ws === null) {
			view = null;
			return;
		}
		const id = ws.id;
		const memo: LearnerMemo = {};
		const v = new ReadNextView({
			load: () => loadReadNext(session, ws, memo),
			setTimer: (fn, ms) => setTimeout(fn, ms),
			clearTimer: (h) => clearTimeout(h as ReturnType<typeof setTimeout>),
			initial: heldValue<ReadNextAnswer>(session, HELD, id) ?? null,
			onAnswer: (a) => holdValue(session, HELD, id, a)
		});
		view = v;
		void v.refresh();
		const off = onStudyChange(session.study, (changed) => {
			if (changed !== id) return;
			memo.learner = undefined;
			void v.refresh();
		});
		// A refresh behind brought a new course fill (or the course is gone).
		const offCourse = onCourseChange(session, () => void v.refresh());
		return () => {
			off();
			offCourse();
			v.dispose();
		};
	});

	const answer = $derived(view?.answer ?? null);
	const shown = $derived(
		answer === null || workspace === null
			? null
			: shownCandidates(rankCandidates(answer.candidates, readTarget(workspace.settings)), SHOWN)
	);
	const status = $derived<WidgetStatus>(
		workspace === null
			? 'no-workspace'
			: view === null || view.status === 'loading'
				? 'loading'
				: view.status === 'error'
					? 'error'
					: (shown?.items.length ?? 0) === 0 && (answer?.pending ?? 0) === 0
						? 'empty'
						: 'ready'
	);

	async function read(candidate: ReadNextCandidate): Promise<void> {
		const ws = workspace;
		if (candidate.kind !== 'graded' || busy !== null || ws === null) return;
		busy = candidate.key;
		actionError = '';
		try {
			const id = await addGraded(ws.id, candidate);
			if (id !== null) await goto(bookHref(id, 0));
		} catch (err) {
			actionError = errorText(err, t('reader.readNext.error'));
		} finally {
			busy = null;
		}
	}
</script>

<WidgetCard
	title={t('reader.readNext.widget.title')}
	headingId="read-next-widget-heading"
	{status}
	loadingText={t('reader.readNext.loading')}
	error={view?.status === 'error' ? errorText(view.error, t('reader.readNext.error')) : ''}
	onretry={() => void view?.refresh()}
	emptyText={t('reader.readNext.widget.empty')}
>
	{#snippet actions()}
		<Button variant="plain" href={`${LIBRARY_HREF}#read-next`}>{t('reader.readNext.widget.all')}</Button>
	{/snippet}
	{#if shown !== null}
		{#if shown.items.length > 0}
			<ReadNextRows items={shown.items} {busy} onread={(c) => void read(c)} />
		{/if}
		{#if (answer?.pending ?? 0) > 0}
			<p class="note" role="status" aria-live="polite">
				{t('reader.readNext.counting', { count: answer?.pending ?? 0 })}
			</p>
		{/if}
		{#if actionError}<p class="note" role="alert">{actionError}</p>{/if}
	{/if}
</WidgetCard>

<style>
	.note {
		font-size: var(--font-size-label);
		color: var(--readable-muted);
	}
</style>
