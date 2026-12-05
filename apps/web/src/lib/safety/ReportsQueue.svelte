<script lang="ts">
	// A moderation queue (#329): Settings → Admin → Reports (the server administrator, with who reported) and a
	// group's page for its group admins (the group's reports, never who reported and never one about themselves).
	// Open or closed reports, newest first; each with what is reported, why, the note, and the actions the scope
	// allows.
	//
	// API: <ReportsQueue scope level? />
	import { errorText } from '#lib/api/apiErrors.ts';
	import { actOnReport, listReports, type Report, type ReportScope } from '#lib/api/safety.ts';
	import { t } from '#lib/i18n/index.ts';
	import { formatDate } from '#lib/i18n/format.ts';
	import { Button, Chip, Section, Tabs } from '#lib/ui/index.ts';
	import ModerationDialog from './ModerationDialog.svelte';
	import { actionLabel, actionsFor, reasonLabel, resolutionLabel, targetLabel, type Action } from './rules';

	let { scope, level = 2 }: { scope: ReportScope; level?: 2 | 3 } = $props();

	let status = $state<'open' | 'closed'>('open');
	let list = $state<Report[]>([]);
	let phase = $state<'loading' | 'ready' | 'error'>('loading');
	let error = $state('');
	let notice = $state('');
	let busy = $state(false);
	let confirming = $state<{ report: Report; action: 'warn' | 'suspend' } | null>(null);

	async function load(): Promise<void> {
		try {
			list = await listReports(scope, status);
			phase = 'ready';
		} catch (err) {
			error = errorText(err, t('safety.queue.loadError'));
			phase = 'error';
		}
	}
	$effect(() => {
		void status;
		phase = 'loading';
		void load();
	});

	async function take(r: Report, action: Action, message = ''): Promise<void> {
		const updated = await actOnReport(scope, r.id, action, message);
		list = status === 'open' && updated.status === 'closed' ? list.filter((x) => x.id !== r.id) : list.map((x) => (x.id === r.id ? updated : x));
		notice = t('safety.queue.done', { action: actionLabel(action), name: r.subject.name });
	}

	async function act(r: Report, action: Action): Promise<void> {
		if (action === 'warn' || action === 'suspend') {
			confirming = { report: r, action };
			return;
		}
		if (busy) return;
		busy = true;
		error = '';
		notice = '';
		try {
			await take(r, action);
		} catch (err) {
			error = errorText(err, t('safety.queue.actionError'));
		} finally {
			busy = false;
		}
	}
</script>

<Section title={t('safety.queue.title')} {level}>
	<p class="muted">{scope.kind === 'server' ? t('safety.queue.introServer') : t('safety.queue.introGroup')}</p>
	<Tabs
		label={t('safety.queue.statusLabel')}
		tabs={[
			{ id: 'open', label: t('safety.queue.open') },
			{ id: 'closed', label: t('safety.queue.closed') }
		]}
		selected={status}
		onselect={(id) => (status = id as 'open' | 'closed')}
	>
		{#snippet panel()}
			{#if phase === 'loading'}
				<p role="status">{t('safety.queue.loading')}</p>
			{:else if phase === 'error'}
				<p class="error" role="alert">{error}</p>
				<Button onclick={() => ((phase = 'loading'), void load())}>{t('common.action.retry')}</Button>
			{:else}
				{#if list.length === 0}
					<p>{status === 'open' ? t('safety.queue.noneOpen') : t('safety.queue.noneClosed')}</p>
				{:else}
					<ul class="reports" aria-label={t('safety.queue.title')}>
						{#each list as r (r.id)}
							<li class="report">
								<p class="what">
									<span class="name">{r.subject.name}</span>
									<Chip>{targetLabel(r.target.kind)}</Chip>
									<Chip>{reasonLabel(r.reason)}</Chip>
									{#if r.status === 'closed'}<Chip>{resolutionLabel(r.resolution)}</Chip>{/if}
									{#if r.hidden}<Chip>{t('safety.queue.hidden')}</Chip>{/if}
								</p>
								{#if r.note}<p class="note">{r.note}</p>{/if}
								<p class="muted">
									{t('safety.queue.reportedOn', { date: formatDate(r.createdAt) })}
									{#if r.group}· {t('safety.queue.inGroup', { name: r.group.name })}{/if}
									{#if scope.kind === 'server'}
										· {r.reporter ? t('safety.queue.reportedBy', { name: r.reporter.name }) : t('safety.queue.reporterGone')}
									{/if}
								</p>
								<div class="actions">
									{#each actionsFor(scope, r) as a (a)}
										<Button
											disabled={busy}
											tone={a === 'suspend' ? 'danger' : undefined}
											aria-label={t('safety.queue.actionNamed', { action: actionLabel(a), name: r.subject.name })}
											onclick={() => void act(r, a)}>{actionLabel(a)}</Button
										>
									{/each}
								</div>
							</li>
						{/each}
					</ul>
				{/if}
				{#if error}<p class="error" role="alert">{error}</p>{/if}
			{/if}
			<p class="notice" role="status">{notice}</p>
		{/snippet}
	</Tabs>
</Section>

{#if confirming}
	{@const c = confirming}
	<ModerationDialog
		action={c.action}
		name={c.report.subject.name}
		onconfirm={(message) => take(c.report, c.action, message)}
		onclose={() => (confirming = null)}
	/>
{/if}

<style>
	.reports {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		gap: var(--space-4);
	}

	.report {
		display: grid;
		gap: var(--space-2);
		padding-block-end: var(--space-3);
		border-block-end: 1px solid var(--hair);
	}

	.what,
	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		align-items: center;
		margin: 0;
	}

	.name {
		font-weight: var(--weight-strong);
		overflow-wrap: anywhere;
	}

	.note {
		margin: 0;
		white-space: pre-line;
		overflow-wrap: anywhere;
	}

	.muted {
		margin: 0;
		color: var(--readable-muted);
	}

	.notice:empty {
		display: none;
	}

	.error {
		color: var(--readable-bad);
	}
</style>
