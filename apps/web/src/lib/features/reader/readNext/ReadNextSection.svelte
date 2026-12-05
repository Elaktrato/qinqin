<script lang="ts">
	// "Read next" on the library page (#183): the texts nearest the learner's target (3, "Show more" up to 10), the
	// target select with its one-line reasoning, and what is still being counted. Hidden for a language without word
	// counts. The rule is suggest.ts; the data load.ts; the polling view.svelte.ts.
	import { goto } from '$app/navigation';
	import { t } from '#lib/i18n/index.ts';
	import Msg from '#lib/ui/Msg.svelte';
	import { Button, Select } from '#lib/ui/index.ts';
	import { useSession } from '#lib/context/context.ts';
	import { onStudyChange } from '#lib/studycore/data.ts';
	import { heldValue, holdValue } from '#lib/widgets/widgetLoad.svelte.ts';
	import type { Workspace } from '#lib/api/types.ts';
	import { apiErrorMessage } from '../errors';
	import { SOURCES_HREF, bookHref } from '../route';
	import { wordCountsSupported } from '../wordsPanel';
	import type { ReadNextAnswer, ReadNextCandidate } from './api';
	import { fallbackText, reasonText, targetLabel } from './display';
	import { addGraded, loadReadNext, type LearnerMemo } from './load';
	import ReadNextRows from './ReadNextRows.svelte';
	import { rankCandidates, shownCandidates } from './suggest';
	import { TARGETS, readTarget, targetPatch } from './target';
	import { ReadNextView } from './view.svelte';

	const FIRST = 3;
	const MORE = 10;
	const HELD = 'read-next';

	let { workspace }: { workspace: Workspace } = $props();
	const session = useSession();

	let view = $state.raw<ReadNextView | null>(null);
	let limit = $state(FIRST);
	let busy = $state<string | null>(null);
	let actionError = $state('');
	let saving = $state(false);
	let targetError = $state('');

	const supported = $derived(wordCountsSupported(workspace.language));
	const target = $derived(readTarget(workspace.settings));
	const answer = $derived(view?.answer ?? null);
	const ranked = $derived(answer === null ? [] : rankCandidates(answer.candidates, target));
	const shown = $derived(shownCandidates(ranked, limit));
	const moreLeft = $derived(!shown.fallback && limit < MORE && ranked.filter((r) => r.band === 'right').length > limit);

	// One view per workspace: a held answer shows at once and is refreshed behind it.
	$effect(() => {
		if (!supported) return;
		const ws = workspace;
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
		limit = FIRST;
		void v.refresh();
		// What the learner knows changed (a review, a mark): the figures are summed again; nothing is recounted.
		const off = onStudyChange(session.study, (changed) => {
			if (changed !== id) return;
			memo.learner = undefined;
			void v.refresh();
		});
		return () => {
			off();
			v.dispose();
		};
	});

	async function setTarget(value: string): Promise<void> {
		saving = true;
		targetError = '';
		try {
			await session.workspaces.setSettings(workspace.id, targetPatch(Number(value)));
		} catch {
			targetError = t('reader.readNext.targetError');
		} finally {
			saving = false;
		}
	}

	async function read(candidate: ReadNextCandidate): Promise<void> {
		if (candidate.kind !== 'graded' || busy !== null) return;
		busy = candidate.key;
		actionError = '';
		try {
			const id = await addGraded(workspace.id, candidate);
			if (id !== null) await goto(bookHref(id, 0));
			else void view?.refresh();
		} catch (err) {
			actionError = apiErrorMessage(err, 'import');
		} finally {
			busy = null;
		}
	}
</script>

{#if supported}
	<section class="read-next" id="read-next" aria-labelledby="read-next-heading" data-testid="read-next">
		<h2 id="read-next-heading">{t('reader.readNext.title')}</h2>
		<p class="hint">{t('reader.readNext.intro')}</p>
		<div class="target">
			<Select
				label={t('reader.readNext.target')}
				id="read-next-target"
				value={String(target)}
				disabled={saving}
				options={TARGETS.map((p) => ({ value: String(p), label: targetLabel(p) }))}
				onchange={(e: Event) => void setTarget((e.currentTarget as HTMLSelectElement).value)}
			/>
		</div>
		<p class="hint reason">{reasonText(target)}</p>
		{#if targetError}<p class="error" role="alert">{targetError}</p>{/if}

		{#if view === null || view.status === 'loading'}
			<p role="status" aria-live="polite">{t('reader.readNext.loading')}</p>
		{:else if view.status === 'error'}
			<p class="error" role="alert">{apiErrorMessage(view.error, 'list')}</p>
			<Button onclick={() => void view?.refresh()}>{t('reader.readNext.retry')}</Button>
		{:else}
			{#if shown.fallback}
				<p class="hint">{fallbackText(target)}</p>
			{/if}
			{#if shown.items.length > 0}
				<ReadNextRows items={shown.items} {busy} onread={(c) => void read(c)} />
				{#if moreLeft}
					<Button variant="plain" onclick={() => (limit = MORE)}>{t('reader.readNext.more')}</Button>
				{/if}
			{:else if (answer?.pending ?? 0) === 0}
				<p class="hint">
					<Msg key="reader.readNext.empty">{#snippet link(text: string)}<a href={SOURCES_HREF}>{text}</a>{/snippet}</Msg>
				</p>
			{/if}
			{#if (answer?.pending ?? 0) > 0}
				<p class="hint" role="status" aria-live="polite">{t('reader.readNext.counting', { count: answer?.pending ?? 0 })}</p>
			{/if}
			{#if actionError}<p class="error" role="alert">{actionError}</p>{/if}
		{/if}
	</section>
{/if}

<style>
	.read-next {
		margin-top: var(--space-6);
	}

	h2 {
		font-size: var(--font-size-l);
		margin-block: var(--space-2);
	}

	.hint {
		font-size: var(--font-size-label);
		color: var(--readable-muted);
	}

	.target {
		max-width: 16rem;
	}

	.reason {
		margin-top: var(--space-1);
	}

	.error {
		color: var(--readable-bad);
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
	}
</style>
