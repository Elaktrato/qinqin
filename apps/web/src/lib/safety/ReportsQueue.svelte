<script lang="ts">
	// A moderation queue (#329): Settings → Admin → Reports (the server administrator, with who reported) and a
	// group's page for its group admins (the group's reports, never who reported and never one about themselves).
	// Open or closed reports under underline tabs, newest first; each with who and what is reported, why (outline
	// tags), the note, and the actions the scope allows as text. A server admin's "Disable account" disables the
	// person: it goes through the admin confirm sheet with the administrator's re-authentication (#367,
	// admin-reauth.json); a warning asks for its message in ModerationDialog.
	//
	// API: <ReportsQueue scope level? heading? />
	//   heading  false: no section heading (Server admin → Moderation names the tab instead)
	import { errorText } from '#lib/api/apiErrors.ts';
	import { actOnReport, listReports, type Report, type ReportScope } from '#lib/api/safety.ts';
	import { t } from '#lib/i18n/index.ts';
	import { formatDate } from '#lib/i18n/format.ts';
	import { useApp } from '#lib/context/context.ts';
	import { Button, Section, Skeleton, StateNote, Tabs, Tag } from '#lib/ui/index.ts';
	import AdminConfirmSheet from '#lib/admin/AdminConfirmSheet.svelte';
	import { AdminConfirm, type AdminAction } from '#lib/admin/adminConfirm.svelte.ts';
	import { adminSectionHref } from '#lib/admin/sections.ts';
	import ModerationDialog from './ModerationDialog.svelte';
	import { actionLabel, actionsFor, reasonLabel, resolutionLabel, targetLabel, type Action } from './rules';

	let { scope, level = 2, heading = true }: { scope: ReportScope; level?: 2 | 3; heading?: boolean } = $props();
	const app = useApp();
	// Only the server's queue re-authenticates (suspending); its way back is Server admin → Moderation.
	const confirm = new AdminConfirm({ here: () => adminSectionHref('reports'), mfa: () => app.auth.user?.mfa });

	let status = $state<'open' | 'closed'>('open');
	const emptyTitle = $derived(status === 'open' ? t('safety.queue.noneOpen') : t('safety.queue.noneClosed'));
	let list = $state<Report[]>([]);
	let phase = $state<'loading' | 'ready' | 'error'>('loading');
	let error = $state('');
	let notice = $state('');
	let busy = $state(false);
	let confirming = $state<{ report: Report; action: 'warn' | 'suspend' } | null>(null);

	let resumed = false;
	async function load(): Promise<void> {
		try {
			list = await listReports(scope, status);
			phase = 'ready';
			if (!resumed && scope.kind === 'server') {
				resumed = true;
				confirm.resume(suspendAction);
			}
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

	async function take(
		r: Report,
		action: Action,
		message = '',
		proof?: Parameters<typeof actOnReport>[4]
	): Promise<void> {
		const updated = proof
			? await actOnReport(scope, r.id, action, message, proof)
			: await actOnReport(scope, r.id, action, message);
		list =
			status === 'open' && updated.status === 'closed'
				? list.filter((x) => x.id !== r.id)
				: list.map((x) => (x.id === r.id ? updated : x));
		notice = t('safety.queue.done', { action: actionLabel(action), name: r.subject.name });
	}

	/** Suspending from report `id` ("suspend:<report>"), also for the way back from a linked-account sign-in. */
	function suspendAction(id: string): AdminAction | null {
		const r = scope.kind === 'server' ? list.find((x) => `suspend:${x.id}` === id) : undefined;
		if (!r) return null;
		return {
			id,
			title: t('safety.queue.suspendTitle', { name: r.subject.name }),
			text: t('admin.user.disable.text'),
			confirmLabel: actionLabel('suspend'),
			reauth: true,
			failed: t('safety.queue.actionError'),
			run: (proof) => take(r, 'suspend', '', proof ?? { currentPassword: '' })
		};
	}

	async function act(r: Report, action: Action): Promise<void> {
		if (action === 'suspend' && scope.kind === 'server') {
			notice = '';
			const a = suspendAction(`suspend:${r.id}`);
			if (a) confirm.ask(a);
			return;
		}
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

{#snippet queue()}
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
				<Skeleton count={2} />
			{:else if phase === 'error'}
				<StateNote
					kind="error"
					layout="inline"
					text={error}
					action={{ label: t('common.action.retry'), onclick: () => ((phase = 'loading'), void load()) }}
				/>
			{:else}
				{#if list.length === 0}
					<StateNote
						kind="empty"
						layout="inline"
						level={heading ? (level === 2 ? 3 : 4) : level}
						title={emptyTitle}
					/>
				{:else}
					<ul class="reports" aria-label={t('safety.queue.title')}>
						{#each list as r (r.id)}
							<li class="report">
								<p class="what"><span class="name">{r.subject.name}</span></p>
								<p class="tags">
									<Tag>{targetLabel(r.target.kind)}</Tag>
									<Tag>{reasonLabel(r.reason)}</Tag>
									{#if r.status === 'closed'}<Tag>{resolutionLabel(r.resolution)}</Tag>{/if}
									{#if r.hidden}<Tag>{t('safety.queue.hidden')}</Tag>{/if}
								</p>
								{#if r.note}<p class="note">{r.note}</p>{/if}
								<p class="muted">
									{t('safety.queue.reportedOn', { date: formatDate(r.createdAt) })}
									{#if r.group}· {t('safety.queue.inGroup', { name: r.group.name })}{/if}
									{#if scope.kind === 'server'}
										· {r.reporter
											? t('safety.queue.reportedBy', { name: r.reporter.name })
											: t('safety.queue.reporterGone')}
									{/if}
								</p>
								<div class="actions">
									{#each actionsFor(scope, r) as a (a)}
										<Button
											variant="plain"
											disabled={busy}
											tone={a === 'suspend' ? 'danger' : undefined}
											aria-label={t('safety.queue.actionNamed', {
												action: actionLabel(a),
												name: r.subject.name
											})}
											onclick={() => void act(r, a)}
										>
											{actionLabel(a)}
										</Button>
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
{/snippet}

{#if heading}
	<Section title={t('safety.queue.title')} {level}>
		<p class="muted">{scope.kind === 'server' ? t('safety.queue.introServer') : t('safety.queue.introGroup')}</p>
		{@render queue()}
	</Section>
{:else}
	<p class="muted">{scope.kind === 'server' ? t('safety.queue.introServer') : t('safety.queue.introGroup')}</p>
	{@render queue()}
{/if}

{#if confirming}
	{@const c = confirming}
	<ModerationDialog
		action={c.action}
		name={c.report.subject.name}
		onconfirm={(message) => take(c.report, c.action, message)}
		onclose={() => (confirming = null)}
	/>
{/if}

{#if scope.kind === 'server'}<AdminConfirmSheet {confirm} />{/if}

<style>
	.reports {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		gap: var(--space-3);
	}

	.report {
		display: grid;
		gap: var(--space-2);
		padding-block-end: var(--space-3);
		border-block-end: 1px solid var(--hair);
	}

	.what,
	.tags,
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
		font-size: var(--font-size-s);
	}

	.actions {
		gap: 0 var(--space-1);
	}

	.notice:empty {
		display: none;
	}

	.error {
		color: var(--readable-bad);
	}
</style>
