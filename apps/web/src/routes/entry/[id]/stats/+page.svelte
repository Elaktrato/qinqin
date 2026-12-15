<script lang="ts">
	// One character's stats (#399, v0.11.0 CharStats board): its ring and stage, the counts, memory over time, the
	// score per card kind and the words you study that carry it — all derived from the review history
	// (lib/entry/charStats). The entry's ring links here. A character never studied gets an empty state.
	import { page } from '$app/state';
	import { getEntry } from '#lib/api/entries.ts';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { useApp, useSession } from '#lib/context/context.ts';
	import { charStats, type CharStats } from '#lib/entry/charStats.ts';
	import { t, type MessageKey } from '#lib/i18n/index.ts';
	import { formatDate, formatDuration, formatNumber, formatPercent } from '#lib/i18n/format.ts';
	import { studyLang } from '#lib/i18n/lang.ts';
	import { pageTitle } from '#lib/routing/pageTitle.ts';
	import { stageLabel } from '#lib/stages/stages.ts';
	import { contextForData } from '#lib/studycore/currentContext.ts';
	import { loadStudyHistory } from '#lib/studycore/data.ts';
	import { activeWeights } from '#lib/studycore/readModel.ts';
	import type { StudyCardKind } from '#lib/studycore/types.ts';
	import MasteryRing from '#lib/ui/MasteryRing.svelte';
	import MemoryLine from '#lib/ui/MemoryLine.svelte';
	import MeterRow from '#lib/ui/MeterRow.svelte';
	import SectionHeading from '#lib/ui/SectionHeading.svelte';
	import Skeleton from '#lib/ui/Skeleton.svelte';
	import Stat from '#lib/ui/Stat.svelte';
	import StateNote from '#lib/ui/StateNote.svelte';

	const app = useApp();
	const session = useSession();

	const KIND_LABEL: Partial<Record<StudyCardKind, MessageKey>> = {
		vocab: 'study.cardType.vocab',
		sentence: 'study.cardType.sentence',
		writing: 'study.cardType.writing',
		tone: 'study.cardType.tone'
	};

	function parseId(raw: string | undefined): number | null {
		if (!raw || !/^\d+$/.test(raw)) return null;
		const id = Number(raw);
		return Number.isSafeInteger(id) && id > 0 ? id : null;
	}

	const entryId = $derived(parseId(page.params.id));
	type Load =
		| { state: 'loading' }
		| { state: 'notfound' }
		| { state: 'error'; text: string }
		| { state: 'ready'; char: string; language: string; stats: CharStats | null };
	let load = $state<Load>({ state: 'loading' });

	$effect(() => {
		const id = entryId;
		const ws = session.workspaces.current?.id;
		const signedIn = Boolean(app.auth.token);
		load = { state: 'loading' };
		if (id === null) {
			load = { state: 'notfound' };
			return;
		}
		let live = true;
		void (async () => {
			try {
				const entry = await getEntry(id);
				if (!live) return;
				if (entry.kind !== 'character') {
					load = { state: 'notfound' };
					return;
				}
				let stats: CharStats | null = null;
				if (ws !== undefined && signedIn) {
					const history = await loadStudyHistory(session.study, ws);
					if (!live) return;
					stats = charStats(
						entry.written,
						history,
						new Date(),
						activeWeights(history),
						contextForData(session.zone, history, ws).clock
					);
				}
				load = { state: 'ready', char: entry.written, language: entry.language, stats };
			} catch (err) {
				if (live) load = { state: 'error', text: errorText(err, t('entry.stats.loadFailed')) };
			}
		})();
		return () => {
			live = false;
		};
	});

	const char = $derived(load.state === 'ready' ? load.char : '');
	const lang = $derived(load.state === 'ready' ? studyLang(load.language) : undefined);
	const stats = $derived(load.state === 'ready' && load.stats?.studied ? load.stats : null);
	const pct = (value: number): string => formatPercent(Math.round(value) / 100);
	const memoryLabel = $derived(
		stats && stats.memory.length > 0
			? t('entry.stats.memoryWithLapses', {
					memory: t('entry.stats.memoryLabel', {
						count: stats.memory.length,
						from: pct(stats.memory[0].value),
						to: pct(stats.memory[stats.memory.length - 1].value)
					}),
					lapses: t('entry.stats.memoryLapses', { count: stats.memory.filter((p) => p.lapse).length })
				})
			: ''
	);
</script>

<svelte:head>
	<title>{pageTitle(char ? t('entry.stats.title', { char }) : t('entry.stats.titlePlain'))}</title>
</svelte:head>

<div class="page-body char-stats">
	{#if load.state === 'loading'}
		<Skeleton shape="text" count={4} />
	{:else if load.state === 'notfound'}
		<StateNote kind="not-found" title={t('entry.stats.notFound')} text={t('entry.stats.notFoundText')} level={1} />
	{:else if load.state === 'error'}
		<StateNote kind="error" text={load.text} level={1} />
	{:else}
		<p class="back"><a href="/entry/{entryId}">{t('entry.stats.back', { char })}</a></p>
		<header class="head">
			<h1>
				<span class="visually-hidden">{t('entry.stats.title', { char })}</span>
				<span class="glyph" aria-hidden="true" {lang}>{char}</span>
			</h1>
			{#if stats}
				<div class="ring">
					<MasteryRing value={stats.score} stage={stats.stage} />
					<span class="stage">{stageLabel(stats.stage)}</span>
				</div>
			{/if}
		</header>

		{#if !stats}
			<StateNote
				kind="empty"
				layout="inline"
				title={t('entry.stats.emptyTitle', { char })}
				text={t('entry.stats.emptyText')}
			/>
		{:else}
			<div class="stats">
				<Stat value={formatNumber(stats.reviews)} label={t('entry.stats.reviews')} />
				<Stat value={pct(stats.correct)} label={t('entry.stats.correct')} />
				<Stat value={formatNumber(stats.lapses)} label={t('entry.stats.lapses')} />
				<Stat value={formatDuration(Math.round(stats.timeMs / 1000))} label={t('entry.stats.time')} />
			</div>
			<dl class="dates">
				{#if stats.firstSeen}
					<div>
						<dt>{t('entry.stats.firstSeen')}</dt>
						<dd>{formatDate(stats.firstSeen, { dateStyle: 'medium' })}</dd>
					</div>
				{/if}
				{#if stats.nextDue}
					<div>
						<dt>{t('entry.stats.nextDue')}</dt>
						<dd>{formatDate(stats.nextDue, { dateStyle: 'medium' })}</dd>
					</div>
				{/if}
			</dl>

			{#if stats.memory.length > 0}
				<section class="section" aria-labelledby="memory-heading">
					<SectionHeading id="memory-heading" text={t('entry.stats.memory')} />
					<MemoryLine label={memoryLabel} points={stats.memory} />
				</section>
			{/if}

			{#if stats.byKind.length > 0}
				<section class="section" aria-labelledby="kinds-heading">
					<SectionHeading id="kinds-heading" text={t('entry.stats.byKind')} />
					{#each stats.byKind as k (k.kind)}
						{@const key = KIND_LABEL[k.kind]}
						<MeterRow
							label={key ? t(key) : k.kind}
							value={k.value}
							stage={k.stage}
							valueText={t('entry.stats.valueStage', { value: pct(k.value), stage: stageLabel(k.stage) })}
						/>
					{/each}
				</section>
			{/if}

			{#if stats.words.length > 0}
				<section class="section" aria-labelledby="words-heading">
					<SectionHeading id="words-heading" text={t('entry.stats.words', { char })} />
					{#each stats.words as w (w.entryId)}
						<MeterRow
							label={w.written}
							{lang}
							href="/entry/{w.entryId}"
							value={w.value}
							stage={w.stage}
							valueText={t('entry.stats.valueStage', { value: pct(w.value), stage: stageLabel(w.stage) })}
						/>
					{/each}
				</section>
			{/if}
		{/if}
	{/if}
</div>

<style>
	.char-stats {
		display: grid;
		gap: var(--space-5);
		max-width: 40rem;
	}
	.back {
		margin: 0;
	}
	.back a {
		color: var(--reading-accent);
	}
	.head {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--space-4);
	}
	h1 {
		margin: 0;
	}
	.glyph {
		font-family: var(--font-hanzi);
		font-size: var(--font-size-xxl);
		line-height: 1;
	}
	.ring {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: var(--space-1);
	}
	.stage {
		font-size: var(--font-size-s);
		font-weight: var(--weight-bold);
		color: var(--readable-muted);
	}
	.stats {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(7rem, 1fr));
		gap: var(--space-4);
	}
	.dates {
		display: grid;
		gap: var(--space-1);
		margin: 0;
	}
	.dates div {
		display: flex;
		justify-content: space-between;
		gap: var(--space-3);
		border-bottom: 1px solid var(--hair);
		min-height: var(--row-min);
		align-items: center;
	}
	.dates dt {
		color: var(--readable-muted);
	}
	.dates dd {
		margin: 0;
		font-weight: var(--weight-medium);
	}
	.section {
		display: grid;
		gap: var(--space-2);
	}
	/* The gap and the heading's margin make its 1rem step to the content. */
	.section > :global(.section-heading) {
		margin-bottom: var(--space-2);
	}
</style>
