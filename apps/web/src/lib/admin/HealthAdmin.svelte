<script lang="ts">
	// Settings -> Admin -> Health (#309, docs/contracts/health/): the quick checks of `qinqin doctor`, what needs
	// attention with its fix, and the safe repairs. The fast checks show at once (?fast=1), the slow ones (seconds on
	// a large server) when their full run answers.
	import { onDestroy, onMount } from 'svelte';
	import { errorText } from '#lib/api/apiErrors.ts';
	import {
		getHealth,
		runRepair,
		type HealthAnswer,
		type HealthFinding,
		type HealthRepair
	} from '#lib/api/adminHealth.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Button, Section, SectionHeading } from '#lib/ui/index.ts';
	import {
		LEVEL_LABELS,
		REPAIR_LABELS,
		areas,
		findingText,
		fixOf,
		keptLine,
		summaryLine,
		tookLine
	} from './healthView';

	let answer = $state<HealthAnswer | null>(null);
	let error = $state('');
	let loading = $state(false);
	let runs = 0; // the latest load: an older one's answers are dropped
	// A new load and leaving the page cancel the runs of the last load: the server runs one at a time, so a run
	// nobody waits for would hold up the next one.
	let stop: AbortController | null = null;
	let destroyed = false;
	onDestroy(() => {
		destroyed = true;
		stop?.abort();
	});
	let busy = $state(false);
	let notice = $state('');

	const view = $derived(answer ? areas(answer.report) : []);
	const attention = $derived(view.filter((a) => a.attention.length > 0));
	const running = $derived((answer?.repairing ?? []).map((r) => REPAIR_LABELS[r] ?? r).join(', '));

	/** load runs the checks: the fast ones first, then the rest; `fresh` also runs the slow ones the server kept. */
	async function load(fresh = false): Promise<void> {
		if (destroyed) return; // e.g. after a repair that answered once the page was left
		const run = ++runs;
		stop?.abort();
		const ctl = new AbortController();
		stop = ctl;
		loading = true;
		try {
			const fast = await getHealth(true, ctl.signal);
			if (run !== runs) return;
			answer = fast;
			error = '';
			const full = await getHealth(false, ctl.signal, { fresh });
			if (run !== runs) return;
			answer = full;
		} catch (err) {
			if (run === runs && !ctl.signal.aborted) error = errorText(err, t('admin.health.loadError'));
		} finally {
			if (run === runs) loading = false;
		}
	}

	async function repair(name: HealthRepair): Promise<void> {
		busy = true;
		notice = '';
		// The slow checks of a load still running hold a read on the database, which a checkpoint would wait for
		// until it gives up: end them first (load() checks again after the repair, whether it worked or not).
		runs++;
		stop?.abort();
		let failed = '';
		try {
			const r = await runRepair(name);
			notice = r.running ? t('admin.health.repairStarted') : t('admin.health.repairDone');
		} catch (err) {
			failed = errorText(err, t('admin.health.actionError'));
		}
		// Check again either way: the cancelled load's checks are run anew (a repair drops the kept slow ones).
		await load();
		if (failed) error = failed;
		busy = false;
	}

	/** One repair button per repair, on its first finding. */
	function firstOfRepair(f: HealthFinding, all: HealthFinding[]): boolean {
		const r = f.fix?.repair;
		if (!r) return false;
		return all.find((x) => x.fix?.repair === r && x.level !== 'ok') === f;
	}

	const allFindings = $derived(answer?.report.findings ?? []);
	// The slow checks the server kept from an earlier run: how long ago they ran (nothing for this load's own run).
	const keptWhen = $derived(answer ? keptLine(answer.slowCheckedAt, answer.report.startedAt) : '');

	onMount(() => void load());
</script>

<Section title={t('admin.health.title')}>
	<p class="hint">{t('admin.health.intro')}</p>
	{#if error}<p class="error" role="alert">{error}</p>{/if}
	<div class="status">
		<p aria-live="polite" data-testid="health-summary">
			{#if loading && !answer}{t('admin.health.checking')}{:else if answer}{summaryLine(answer.report)}{/if}
		</p>
		<Button disabled={loading || busy} onclick={() => load(true)}>
			{loading ? t('admin.health.checking') : t('admin.health.run')}
		</Button>
	</div>
	{#if notice}<p role="status" class="notice">{notice}</p>{/if}
	{#if running}<p role="status" class="hint">{t('admin.health.repairRunning', { names: running })}</p>{/if}
	{#if keptWhen}
		<p class="hint" data-testid="health-kept">{t('admin.health.slowKept', { when: keptWhen })}</p>
	{/if}
	{#if answer && answer.pending.length > 0}
		<p role="status" class="hint" data-testid="health-pending">
			{loading
				? t('admin.health.slowPending', { count: answer.pending.length })
				: t('admin.health.slowFailed', { count: answer.pending.length })}
		</p>
	{/if}

	{#if answer}
		<div data-testid="health-attention">
			{#each attention as area (area.id)}
				<SectionHeading text={area.label} level={3} />
				<ul class="findings">
					{#each area.attention as f, i (f.check + f.code + i)}
						{@const fix = fixOf(f)}
						<li class="finding {f.level}">
							<span class="level">{LEVEL_LABELS[f.level]}</span>
							<p class="line">{findingText(f)}</p>
							{#if fix.command}
								<p class="fix">{t('admin.health.fixCommand')} <code>{fix.command}</code></p>
							{:else if fix.docs}
								<p class="fix">
									<a href={fix.docs} target="_blank" rel="noopener noreferrer">
										{t('admin.health.readGuide')}
									</a>
								</p>
							{:else if fix.href}
								<p class="fix">
									<a href={fix.href}>
										{t('admin.health.openSection', { section: fix.section ?? '' })}
									</a>
								</p>
							{:else if fix.repair && firstOfRepair(f, allFindings)}
								{@const name = fix.repair}
								<div class="fix">
									<Button
										disabled={busy || (answer.repairing ?? []).includes(name)}
										onclick={() => repair(name)}
									>
										{REPAIR_LABELS[name]}
									</Button>
								</div>
							{/if}
						</li>
					{/each}
				</ul>
			{/each}
		</div>

		{#each view as area (area.id)}
			{#if area.passed.length > 0}
				<details>
					<summary>{area.label}: {t('admin.health.passed', { count: area.passed.length })}</summary>
					<ul class="findings">
						{#each area.passed as f, i (f.check + f.code + i)}
							<li class="finding ok"><p class="line">{findingText(f)}</p></li>
						{/each}
					</ul>
				</details>
			{/if}
		{/each}

		<p class="hint">{t('admin.health.cliHint')}</p>
		<pre><code>qinqin doctor</code></pre>
		<p class="hint">{tookLine(answer.report)}</p>
	{/if}
</Section>

<style>
	.status {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		align-items: center;
		justify-content: space-between;
	}
	.findings {
		list-style: none;
		margin: 0;
		padding: 0;
	}
	.finding {
		padding: var(--space-2) 0 var(--space-2) var(--space-3);
		border-left: 1px solid var(--line);
		margin-bottom: var(--space-2);
		overflow-wrap: anywhere;
	}
	.finding.warning {
		border-left-color: var(--warn);
	}
	.finding.problem {
		border-left-color: var(--bad);
	}
	.level {
		font-size: var(--font-size-label);
		font-weight: var(--weight-strong);
		color: var(--readable-muted);
	}
	.line,
	.fix {
		margin: var(--space-1) 0 0;
	}
	details {
		margin-top: var(--space-3);
	}
	summary {
		cursor: pointer;
	}
	code,
	pre {
		overflow-wrap: anywhere;
		white-space: pre-wrap;
	}
	.hint {
		color: var(--readable-muted);
		font-size: var(--font-size-label);
	}
	@media (forced-colors: active) {
		.finding {
			border-left-color: CanvasText;
		}
	}
</style>
