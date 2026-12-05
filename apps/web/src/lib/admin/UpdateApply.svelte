<script lang="ts">
	import { onDestroy, onMount, tick } from 'svelte';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { ApiError } from '#lib/api/client.ts';
	import {
		applyUpdate,
		getApplyStatus,
		runSeed,
		testUpdateProvider,
		type ApplyStatus,
		type UpdateAttempt
	} from '#lib/api/adminUpdate.ts';
	import { getVersion } from '#lib/api/version.ts';
	import { useApp } from '#lib/context/context.ts';
	import { t } from '#lib/i18n/index.ts';
	import { formatDateTime, formatList } from '#lib/i18n/format.ts';
	import { adminSectionHref } from '#lib/settings/tabs.ts';
	import { Button } from '#lib/ui/index.ts';
	import ReauthFields from './ReauthFields.svelte';
	import { reauthBody, reauthFocus, reauthNeedsCode } from './reauth';
	import {
		FAILURE_TEXT,
		applyErrorText,
		attemptLine,
		backupLine,
		blockedText,
		canSubmit,
		manualImage,
		providerLine,
		rollbackImage,
		waitForVersion
	} from './updateApplyView';

	// Applying an update through the server's deployment provider (#153, #155). The provider is configured in the
	// server's environment; this page sees only its kind and whether it can be used. Logic: updateApplyView.ts.

	let {
		reload = () => window.location.reload(),
		intervalMs = 5000
	}: { reload?: () => void; intervalMs?: number } = $props();

	const app = useApp();
	let status = $state<ApplyStatus | null>(null);
	let loadError = $state('');
	let testing = $state(false);
	let testLine = $state('');
	let open = $state(false);
	let confirm = $state(false);
	let skipBackup = $state(false);
	let password = $state('');
	let code = $state('');
	let passkey = $state('');
	let sawCodeInvalid = $state(false);
	let busy = $state(false);
	let formError = $state('');
	let fields = $state<ReturnType<typeof ReauthFields> | null>(null);
	let phase = $state<'idle' | 'waiting' | 'back' | 'timeout'>('idle');
	let waitingFor = $state('');
	let backVersion = $state('');
	let seedBusy = $state(false);
	let seedLine = $state('');
	const stop = new AbortController();

	const needsCode = $derived(reauthNeedsCode(app.auth.user?.mfa, sawCodeInvalid));
	const configured = $derived(status?.provider.configured ?? false);
	const manualSteps = $derived(
		status !== null &&
			status.target !== null &&
			(status.blocked === 'no_provider' || status.blocked === 'provider_misconfigured' || status.blocked === 'image_pinned')
	);
	const last = $derived<UpdateAttempt | null>(status?.attempts[0] ?? null);
	const failed = $derived(phase === 'timeout' || last?.state === 'timed_out' || last?.state === 'older');

	async function load(): Promise<void> {
		try {
			status = await getApplyStatus();
			loadError = '';
		} catch (err) {
			loadError = errorText(err, t('admin.update.apply.error.load'));
		}
	}

	onMount(() => {
		void load().then(() => {
			// A reload while an update is under way keeps waiting for it.
			if (status?.running && phase === 'idle') void wait(status.running.target, status.installed);
		});
	});
	onDestroy(() => stop.abort());

	async function test(): Promise<void> {
		testing = true;
		testLine = '';
		try {
			const r = await testUpdateProvider();
			testLine = r.ok
				? t('admin.update.apply.testOk')
				: t('admin.update.apply.testFailed', { reason: t(FAILURE_TEXT[r.reason ?? 'rejected'] ?? FAILURE_TEXT.rejected) });
		} catch (err) {
			testLine = errorText(err, t('admin.update.apply.error.load'));
		} finally {
			testing = false;
		}
	}

	async function wait(target: string, from: string): Promise<void> {
		phase = 'waiting';
		waitingFor = target;
		const out = await waitForVersion({
			from,
			waitMs: (status?.waitSeconds ?? 600) * 1000,
			intervalMs,
			fetchVersion: async () => (await getVersion()).version,
			signal: stop.signal,
			onTick: (seen) => {
				if (seen === from) void load(); // the agent's progress, a late refusal
			}
		});
		if (out.outcome === 'back') {
			phase = 'back';
			backVersion = out.version;
			reload();
		} else if (out.outcome === 'timeout') {
			phase = 'timeout';
			await load();
		}
	}

	async function submit(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		if (!status?.target) return;
		const form = { confirm, skipBackup, password, code, passkey, needsCode, busy };
		if (!canSubmit(status, form)) return;
		busy = true;
		formError = '';
		const from = status.installed;
		const target = status.target.version;
		try {
			await applyUpdate({ target, confirm: true, ...reauthBody(password, needsCode, code, passkey), skipBackup: skipBackup && !status.backup.fresh });
			password = '';
			code = '';
			passkey = '';
			open = false;
			busy = false;
			await load();
			void wait(target, from);
		} catch (err) {
			const body = err instanceof ApiError ? (err.body ?? {}) : {};
			const errCode = err instanceof ApiError ? err.code : undefined;
			formError = applyErrorText(errCode, body);
			if (errCode === 'code_invalid') sawCodeInvalid = true;
			passkey = '';
			const f = reauthFocus(errCode);
			if (f.clear === 'code') code = '';
			if (f.clear === 'password') password = '';
			busy = false;
			await load();
			if (f.clear) {
				await tick();
				fields?.focusField(f.focus);
			}
		}
	}

	async function seed(): Promise<void> {
		seedBusy = true;
		seedLine = '';
		try {
			await runSeed();
			seedLine = t('admin.update.apply.seed.running');
			await load();
		} catch (err) {
			seedLine = errorText(err, t('admin.update.apply.error.seed'));
		} finally {
			seedBusy = false;
		}
	}
</script>

<section class="apply" aria-labelledby="update-apply-title">
	<h3 id="update-apply-title">{t('admin.update.apply.title')}</h3>
	{#if loadError}<p role="alert">{loadError}</p>{/if}
	{#if status}
		<p>{providerLine(status.provider)}</p>
		{#if configured}
			<p class="row">
				<Button disabled={testing} onclick={test}>{testing ? t('admin.update.apply.testing') : t('admin.update.apply.test')}</Button>
				{#if testLine}<span role="status">{testLine}</span>{/if}
			</p>
		{/if}
		<dl class="facts">
			<dt>{t('admin.update.apply.image')}</dt>
			<dd>{#if status.image.ref}<code>{status.image.ref}</code>{:else}{t('admin.update.apply.imageUnknown')}{/if}</dd>
		</dl>

		{#if phase === 'waiting'}
			<p role="status" aria-live="polite">
				{t('admin.update.apply.waiting', { version: waitingFor, minutes: Math.round(status.waitSeconds / 60) })}
			</p>
			{#if status.agent?.message}<p class="hint">{t('admin.update.apply.agentStatus', { message: status.agent.message })}</p>{/if}
		{:else if phase === 'back'}
			<p role="status">{t('admin.update.apply.back', { version: backVersion })}</p>
		{:else if phase === 'timeout'}
			<p role="alert">{t('admin.update.apply.timedOut', { minutes: Math.round(status.waitSeconds / 60) })}</p>
		{/if}

		{#if status.blocked && status.blocked !== 'no_provider' && status.blocked !== 'no_update' && phase !== 'waiting'}
			<p class="hint">{blockedText(status.blocked)}</p>
		{/if}

		{#if manualSteps && status.target}
			<h4>{t('admin.update.apply.manual.title')}</h4>
			<ol>
				<li>{t('admin.update.apply.manual.backup')}</li>
				<li>{t('admin.update.apply.manual.notes')}</li>
				<li>{t('admin.update.apply.manual.image', { image: manualImage(status) })}</li>
				<li>{t('admin.update.apply.manual.check')}</li>
			</ol>
		{/if}

		{#if configured && status.blocked === '' && status.target && phase === 'idle'}
			<p>{backupLine(status.backup)}</p>
			{#if !status.backup.fresh}<p><a href={adminSectionHref('backup')}>{t('admin.update.apply.backup.make')}</a></p>{/if}
			{#if !open}
				<Button variant="primary" onclick={() => (open = true)}>{t('admin.update.apply.start', { version: status.target.version })}</Button>
			{:else}
				<form class="stack" onsubmit={submit}>
					<p>{t('admin.update.apply.restartNote')}</p>
					<p>{t('admin.update.apply.oneWay')}</p>
					<p>{t('admin.update.apply.composeNote')}</p>
					<label class="choice">
						<input type="checkbox" bind:checked={confirm} />
						<span>{t('admin.update.apply.confirm')}</span>
					</label>
					{#if !status.backup.fresh}
						<label class="choice">
							<input type="checkbox" bind:checked={skipBackup} />
							<span>{t('admin.update.apply.skipBackup')} <span class="hint">{t('admin.update.apply.skipBackupWarning')}</span></span>
						</label>
					{/if}
					<ReauthFields bind:this={fields} bind:password bind:code bind:passkey {needsCode} />
					<p class="row">
						<Button type="submit" variant="primary" disabled={!canSubmit(status, { confirm, skipBackup, password, code, needsCode, busy })}
							>{busy ? t('admin.update.apply.submitting') : t('admin.update.apply.submit')}</Button
						>
						<Button disabled={busy} onclick={() => (open = false)}>{t('admin.update.apply.cancel')}</Button>
					</p>
					{#if formError}<p role="alert">{formError}</p>{/if}
				</form>
			{/if}
		{/if}

		{#if failed && last}
			<h4>{t('admin.update.apply.rollback.title')}</h4>
			<ol>
				<li>{t('admin.update.apply.rollback.log')}</li>
				<li>{t('admin.update.apply.rollback.image', { image: rollbackImage(last, status.image) })}</li>
				<li>
					{last.backupAt
						? t('admin.update.apply.rollback.restore', { when: formatDateTime(last.backupAt) })
						: t('admin.update.apply.rollback.restoreAny')}
				</li>
			</ol>
		{/if}

		{#if status.seed.available && (status.seed.due.length > 0 || status.seed.running || seedLine)}
			{#if status.seed.due.length > 0}<p>{t('admin.update.apply.seed.due', { packs: formatList(status.seed.due) })}</p>{/if}
			{#if status.seed.running}
				<p role="status">{t('admin.update.apply.seed.running')}</p>
			{:else if status.seed.due.length > 0}
				<Button disabled={seedBusy} onclick={seed}>{t('admin.update.apply.seed.run')}</Button>
			{/if}
			{#if seedLine && !status.seed.running}<p role="status">{seedLine}</p>{/if}
		{/if}
		{#if status.seed.lastRunAt && !status.seed.running}
			<p class="hint" role="status">
				{status.seed.failed ? t('admin.update.apply.seed.failed') : t('admin.update.apply.seed.done', { count: status.seed.lastCount })}
			</p>
		{/if}

		{#if status.attempts.length > 0}
			<h4>{t('admin.update.apply.log.title')}</h4>
			<ul class="log">
				{#each status.attempts as a (a.id)}<li data-state={a.state}>{attemptLine(a)}</li>{/each}
			</ul>
		{/if}
	{/if}
</section>

<style>
	.apply {
		margin-top: var(--space-5);
	}
	h3 {
		margin: 0 0 var(--space-2);
		font-size: var(--font-size-l);
		font-weight: var(--weight-strong);
	}
	h4 {
		margin: var(--space-4) 0 var(--space-2);
		font-weight: var(--weight-strong);
	}
	.facts {
		display: grid;
		grid-template-columns: max-content 1fr;
		gap: var(--space-1) var(--space-3);
	}
	dd {
		margin: 0;
		overflow-wrap: anywhere;
	}
	code {
		overflow-wrap: anywhere;
	}
	.row {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		align-items: center;
	}
	.stack {
		display: grid;
		gap: var(--space-3);
		max-width: 32rem;
	}
	.choice {
		display: flex;
		gap: var(--space-2);
		align-items: flex-start;
		min-height: var(--hit);
	}
	.hint {
		color: var(--readable-muted);
		font-size: var(--font-size-label);
	}
	.log {
		padding-left: var(--space-4);
		overflow-wrap: anywhere;
	}
	.log li[data-state='rejected'],
	.log li[data-state='older'],
	.log li[data-state='timed_out'] {
		color: var(--readable-bad);
	}
	ol {
		overflow-wrap: anywhere;
	}
</style>
