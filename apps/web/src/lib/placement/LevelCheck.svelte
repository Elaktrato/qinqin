<script lang="ts">
	// Settings → Study → "Level check" (#82, experimental): pick a target
	// level, answer a short self-assessed sample of the words you may not know
	// yet, and see how much of that level's vocabulary you cover, what that
	// suggests, and what to study next. It estimates vocabulary and character
	// knowledge only and writes nothing. The maths is pure (./levelCheck.ts,
	// docs/superpowers/specs/2026-11-26-level-check-design.md). The LevelCheck and LevelResult boards (#368): the
	// question with its progress line, the result's big line, "By level" with a bar each, one primary.
	import { goto } from '$app/navigation';
	import { getSchemes } from '#lib/api/schemes.ts';
	import type { Scheme } from '#lib/api/types.ts';
	import { useSession } from '#lib/context/context.ts';
	import { levelSessionConfig, loadedSetup } from '#lib/features/flashcards/decks/studyStart.ts';
	import { t } from '#lib/i18n/index.ts';
	import { formatPercent } from '#lib/i18n/format.ts';
	import { here } from '#lib/routing/here.ts';
	import { saveConfig } from '#lib/features/flashcards/session/session.ts';
	import { Button, ProgressLine, Row, Section, SectionHeading, Select, Tag } from '#lib/ui/index.ts';
	import { nonEmptyLevels } from './declare';
	import { loadKnownIndex } from '#lib/studycore/knownHistory.ts';
	import { SAMPLE_SIZE, checkEstimate, planCheck, type CheckPlan, type Readiness } from './levelCheck';
	import { declarableSchemes, loadSchemeLevels, type SchemeLevels } from './levels';
	import SelfAssessQuestion from './SelfAssessQuestion.svelte';

	const session = useSession();

	let schemes = $state.raw<Scheme[] | null>(null);
	let loadFailed = $state(false);
	let schemeId = $state('');
	let loaded = $state.raw<{ scheme: Scheme; data: SchemeLevels } | null>(null);
	let levelsFailed = $state(false);
	let target = $state('');
	let mode = $state<'idle' | 'loading' | 'ask' | 'result'>('idle');
	let plan = $state.raw<CheckPlan | null>(null);
	let answers = $state.raw<boolean[]>([]);
	let attempt = $state(0);
	let error = $state('');
	let seq = 0;

	const workspace = $derived(session.workspaces.current);
	const workspaceId = $derived(workspace?.id ?? null);
	const language = $derived(workspace?.language ?? '');
	const scheme = $derived(schemes?.find((s) => String(s.id) === schemeId) ?? null);
	const levels = $derived(loaded === null ? [] : nonEmptyLevels(loaded.data.levels));
	const unit = $derived<'word' | 'character'>(loaded?.scheme.unit === 'character' ? 'character' : 'word');
	const schemeOptions = $derived.by(() => {
		const list = schemes ?? [];
		const names = new Map<string, number>();
		for (const s of list) names.set(s.name, (names.get(s.name) ?? 0) + 1);
		return list.map((s) => ({
			value: String(s.id),
			label: (names.get(s.name) ?? 0) > 1 && s.packId ? `${s.name} · ${s.packId}` : s.name
		}));
	});
	const levelOptions = $derived(levels.map((level, i) => ({ value: String(i + 1), label: level.name })));
	const targetName = $derived(levels[Number(target) - 1]?.name ?? '');
	const estimate = $derived(plan === null ? null : checkEstimate(plan, answers));
	const entry = $derived(
		mode === 'ask' && plan !== null && loaded !== null
			? loaded.data.entries.get(plan.sample[answers.length])
			: undefined
	);

	$effect(() => {
		const lang = language;
		schemes = null;
		loadFailed = false;
		getSchemes(session.caches.schemeList).then(
			(all) => {
				if (lang !== language) return;
				schemes = declarableSchemes(lang, all);
				schemeId = schemes[0] === undefined ? '' : String(schemes[0].id);
			},
			() => {
				if (lang === language) loadFailed = true;
			}
		);
	});

	$effect(() => {
		const chosen = scheme;
		const mine = ++seq;
		loaded = null;
		levelsFailed = false;
		target = '';
		mode = 'idle';
		if (chosen === null) return;
		loadSchemeLevels(session.caches.levelItems, chosen).then(
			(data) => {
				if (mine !== seq) return;
				loaded = { scheme: chosen, data };
				const first = nonEmptyLevels(data.levels);
				target = first.length > 0 ? '1' : '';
			},
			() => {
				if (mine === seq) levelsFailed = true;
			}
		);
	});

	$effect(() => {
		void workspaceId;
		mode = 'idle';
		error = '';
	});

	async function start(): Promise<void> {
		const ws = workspaceId;
		if (ws === null || loaded === null || target === '') return;
		mode = 'loading';
		error = '';
		try {
			const { index } = await loadKnownIndex(session, ws, { force: true });
			if (ws !== workspaceId) return;
			attempt += 1;
			plan = planCheck({
				levels,
				target: Number(target),
				index,
				seed: Math.floor(Math.random() * 2 ** 32) + attempt
			});
			answers = [];
			mode = plan.sample.length === 0 ? 'result' : 'ask';
		} catch {
			error = t('settings.levelCheck.failed');
			mode = 'idle';
		}
	}

	function reply(known: boolean): void {
		answers = [...answers, known];
		if (plan !== null && answers.length >= plan.sample.length) mode = 'result';
	}

	async function studyNext(position: number): Promise<void> {
		const ws = workspaceId;
		const chosen = levels[position - 1];
		if (ws === null || loaded === null || chosen === undefined) return;
		const setup = await loadedSetup(session.setups, ws);
		saveConfig(levelSessionConfig(setup, loaded.scheme.id, chosen.name, here()));
		void goto('/study/session');
	}

	function bandText(band: Readiness): string {
		switch (band) {
			case 'ready':
				return t('settings.levelCheck.band.ready');
			case 'close':
				return t('settings.levelCheck.band.close');
			case 'partway':
				return t('settings.levelCheck.band.partway');
			default:
				return t('settings.levelCheck.band.early');
		}
	}

	const pct = (fraction: number): string => formatPercent(fraction, { maximumFractionDigits: 0 });
</script>

<Section title={t('settings.levelCheck.title')} headingId="level-check" focusable>
	<p class="badge"><Tag tone="accent">{t('settings.levelCheck.experimental')}</Tag></p>

	{#if loadFailed}
		<p class="error" role="alert">{t('settings.known.loadFailed')}</p>
	{:else if schemes === null}
		<p class="hint">{t('settings.known.loadingLevels')}</p>
	{:else if schemes.length === 0}
		<p class="hint">{t('settings.known.noSchemes')}</p>
	{:else}
		<div class="form">
			{#if mode === 'idle' || mode === 'loading'}
				<p class="hint" data-testid="level-check-limits">{t('settings.levelCheck.limits')}</p>
				<Select
					label={t('settings.known.scheme')}
					bind:value={schemeId}
					options={schemeOptions}
					disabled={mode === 'loading'}
				/>
				{#if levelsFailed}
					<p class="error" role="alert">{t('settings.known.loadFailed')}</p>
				{:else if loaded === null}
					<p class="hint">{t('settings.known.loadingLevels')}</p>
				{:else}
					<Select
						label={t('settings.levelCheck.target')}
						bind:value={target}
						options={levelOptions}
						disabled={mode === 'loading'}
					/>
					<p class="hint">{t('settings.levelCheck.how', { count: SAMPLE_SIZE })}</p>
					<Button
						variant="primary"
						wide
						busy={mode === 'loading'}
						disabled={target === ''}
						onclick={start}
						data-testid="level-check-start"
					>
						{t('settings.levelCheck.start')}
					</Button>
				{/if}
			{:else if mode === 'ask' && plan !== null && entry}
				<ProgressLine
					label={t('settings.levelCheck.title')}
					value={answers.length}
					max={plan.sample.length}
					text={t('settings.levelCheck.progress', { n: answers.length + 1, total: plan.sample.length })}
				/>
				<SelfAssessQuestion
					written={entry.written}
					{language}
					{unit}
					progress={t('settings.levelCheck.progress', { n: answers.length + 1, total: plan.sample.length })}
					cancelLabel={t('settings.levelCheck.stop')}
					testid="level-check-question"
					onreply={reply}
					oncancel={() => (mode = 'idle')}
				/>
				<p class="hint">{t('settings.levelCheck.limits')}</p>
			{:else if mode === 'result' && plan !== null && estimate !== null}
				<div class="result" data-testid="level-check-result">
					<SectionHeading text={t('settings.levelCheck.resultTitle', { level: targetName })} level={4} />
					<p class="headline" data-testid="level-check-estimate">
						{t('settings.levelCheck.estimate', { share: pct(estimate.share), level: targetName })}
					</p>
					{#if estimate.exact}
						<p class="hint" data-testid="level-check-exact">
							{t('settings.levelCheck.exact', { count: estimate.asked })}
						</p>
					{:else if estimate.asked > 0}
						<p class="hint">
							{t('settings.levelCheck.range', {
								low: pct(estimate.low),
								high: pct(estimate.high),
								count: estimate.asked
							})}
						</p>
					{/if}
					<p>{bandText(estimate.band)}</p>

					<SectionHeading text={t('settings.levelCheck.perLevel')} level={4} />
					<ul class="levels">
						{#each estimate.perLevel as row (row.name)}
							<li>
								<span class="level-line">
									<b>{row.name}</b><span class="note">
										{pct(row.share)}
										{#if row.pooled}
											{t('settings.levelCheck.levelPooled')}
										{:else if !row.exact}
											{t('settings.levelCheck.levelRange', {
												low: pct(row.low),
												high: pct(row.high),
												count: row.asked
											})}
										{/if}
									</span>
								</span>
								<ProgressLine
									label={row.name}
									value={Math.round(row.share * 100)}
									max={100}
									text={pct(row.share)}
								/>
							</li>
						{/each}
					</ul>

					<SectionHeading text={t('settings.levelCheck.coverageTitle')} level={4} />
					<div data-testid="level-check-coverage">
						<Row label={t('settings.levelCheck.known', { count: plan.total.known })} />
						<Row label={t('settings.levelCheck.learning', { count: plan.total.learning })} />
						<Row label={t('settings.levelCheck.unseen', { count: plan.total.unseen })} />
					</div>
					<p class="hint">{t('settings.levelCheck.coverageNote', { total: plan.total.total })}</p>

					<SectionHeading text={t('settings.levelCheck.nextTitle')} level={4} />
					{#if estimate.next !== null}
						{@const next = estimate.next}
						<p>{t('settings.levelCheck.nextText', { level: next.name })}</p>
						<Button
							variant="primary"
							wide
							onclick={() => studyNext(next.position)}
							data-testid="level-check-study"
						>
							{t('settings.levelCheck.study', { level: next.name })}
						</Button>
					{:else}
						<p>{t('settings.levelCheck.nextNone')}</p>
					{/if}

					<p class="hint">{t('settings.levelCheck.limits')}</p>
					<div class="quiet">
						<Button variant="plain" onclick={start}>{t('settings.levelCheck.again')}</Button>
						<Button variant="plain" tone="muted" onclick={() => (mode = 'idle')}>
							{t('settings.levelCheck.close')}
						</Button>
					</div>
				</div>
			{/if}
		</div>
	{/if}
	{#if error}<p class="error" role="alert">{error}</p>{/if}
</Section>

<style>
	.badge {
		margin: 0 0 var(--space-2);
	}
	.hint {
		margin: 0;
		color: var(--readable-muted);
		font-size: var(--font-size-s);
		line-height: var(--line-body);
	}
	.form,
	.result {
		display: grid;
		gap: var(--space-3);
		max-width: 28rem;
		margin-top: var(--space-2);
	}
	.result p {
		margin: 0;
	}
	/* The gap and the heading's margin make its 1rem step to the content. */
	.result > :global(.section-heading) {
		margin-bottom: var(--space-1);
	}
	.error {
		margin: var(--space-2) 0 0;
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
		color: var(--readable-bad);
	}
	.headline {
		font-size: var(--font-size-xl);
		font-weight: var(--weight-heavy);
		line-height: var(--line-tight);
	}
	.levels {
		list-style: none;
		margin: 0;
		padding: 0;
	}
	.levels li {
		display: grid;
		gap: var(--space-1);
		padding: var(--space-2) 0;
		border-bottom: 1px solid var(--hair);
	}
	.level-line {
		display: flex;
		justify-content: space-between;
		gap: var(--space-2);
		font-size: var(--font-size-s);
	}
	.note {
		text-align: end;
		color: var(--readable-muted);
	}
	.quiet {
		display: flex;
		flex-wrap: wrap;
		justify-content: space-between;
		gap: var(--space-2);
	}
</style>
