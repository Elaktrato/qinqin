<script lang="ts">
	// Settings → Server admin → Problem reports (docs/contracts/problem-reports/): the reports people sent, newest first,
	// under Open / Done / All tabs. Each shows its kind, summary, who sent it (only here: the export and the reader keys
	// never name them), when, the person's words and the attached app details; Open shows the status, the issue's
	// address and a note to save, and Delete (after a confirmation). "Export for an AI" downloads the tab as one
	// Markdown file without the senders. The reader keys (ReaderKeys) are below.
	import { errorText } from '#lib/api/apiErrors.ts';
	import {
		deleteProblem,
		exportProblems,
		problemInbox,
		updateProblem,
		PROBLEM_STATUSES,
		type InboxProblem,
		type ProblemStatus
	} from '#lib/api/problems.ts';
	import { t } from '#lib/i18n/index.ts';
	import { formatDate, formatTime } from '#lib/i18n/format.ts';
	import { saveFile } from '#lib/native/files.ts';
	import { Button, ConfirmSheet, Field, Section, Select, Skeleton, StateNote, Tabs, Tag } from '#lib/ui/index.ts';
	import { errorLine, kindLabel, statusLabel } from './labels';
	import { isIssueUrl, MAX_ISSUE_URL, MAX_NOTE } from './report';
	import ReaderKeys from './ReaderKeys.svelte';

	/** A full page: the server sends 100 at most, so "Show older" asks for the next. */
	const PAGE = 100;

	type Tab = 'open' | 'done' | 'all';
	let tab = $state<Tab>('open');
	let list = $state<InboxProblem[]>([]);
	let more = $state(false);
	let phase = $state<'loading' | 'ready' | 'error'>('loading');
	let error = $state('');
	let notice = $state('');
	let busy = $state(false);
	let openId = $state<number | null>(null);
	let edit = $state({ status: 'new' as ProblemStatus, issueUrl: '', note: '' });
	let deleting = $state<InboxProblem | null>(null);
	let confirmOpen = $state(false);

	async function load(older = false): Promise<void> {
		try {
			const page = await problemInbox(tab, older ? list.at(-1)?.report.id : undefined);
			list = older ? [...list, ...page] : page;
			more = page.length >= PAGE;
			phase = 'ready';
		} catch (err) {
			error = errorText(err, t('problems.inbox.loadError'));
			phase = 'error';
		}
	}
	$effect(() => {
		void tab;
		phase = 'loading';
		openId = null;
		void load();
	});

	function toggle(item: InboxProblem): void {
		if (openId === item.report.id) {
			openId = null;
			return;
		}
		openId = item.report.id;
		edit = {
			status: (PROBLEM_STATUSES as readonly string[]).includes(item.report.status)
				? (item.report.status as ProblemStatus)
				: 'new',
			issueUrl: item.report.issueUrl ?? '',
			note: item.report.note
		};
		// Opening a new one marks it seen, quietly: a failure leaves it new.
		if (item.report.status === 'new') {
			edit.status = 'seen';
			void updateProblem(item.report.id, { status: 'seen' })
				.then((updated) => replace(updated))
				.catch(() => undefined);
		}
	}

	function replace(updated: InboxProblem): void {
		const stays =
			tab === 'all' || (tab === 'open' ? ['new', 'seen'] : ['filed', 'closed']).includes(updated.report.status);
		list = stays
			? list.map((x) => (x.report.id === updated.report.id ? updated : x))
			: list.filter((x) => x.report.id !== updated.report.id);
	}

	const urlBad = $derived(!isIssueUrl(edit.issueUrl));

	async function save(item: InboxProblem): Promise<void> {
		if (busy || urlBad) return;
		busy = true;
		error = '';
		notice = '';
		try {
			replace(
				await updateProblem(item.report.id, {
					status: edit.status,
					issueUrl: edit.issueUrl.trim(),
					note: edit.note
				})
			);
			notice = t('problems.inbox.saved');
		} catch (err) {
			error = errorText(err, t('problems.inbox.saveError'));
		} finally {
			busy = false;
		}
	}

	function askDelete(item: InboxProblem): void {
		deleting = item;
		confirmOpen = true;
	}

	async function confirmDelete(): Promise<void> {
		const item = deleting;
		if (!item) return;
		busy = true;
		error = '';
		try {
			await deleteProblem(item.report.id);
			list = list.filter((x) => x.report.id !== item.report.id);
			notice = t('problems.inbox.deleted');
			confirmOpen = false;
			deleting = null;
		} catch (err) {
			error = errorText(err, t('problems.inbox.saveError'));
		} finally {
			busy = false;
		}
	}

	async function exportAll(): Promise<void> {
		if (busy) return;
		busy = true;
		error = '';
		try {
			const blob = await exportProblems(tab);
			await saveFile(`qinqin-problem-reports-${tab}.md`, 'text/markdown', blob);
		} catch (err) {
			error = errorText(err, t('problems.inbox.exportError'));
		} finally {
			busy = false;
		}
	}
</script>

<Section>
	<p class="muted">{t('problems.inbox.intro')}</p>
	<Tabs
		label={t('problems.inbox.tabs')}
		tabs={[
			{ id: 'open', label: t('problems.inbox.open') },
			{ id: 'done', label: t('problems.inbox.done') },
			{ id: 'all', label: t('problems.inbox.all') }
		]}
		selected={tab}
		onselect={(id) => (tab = id as Tab)}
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
				<div class="tools">
					<Button variant="plain" disabled={busy || list.length === 0} onclick={() => void exportAll()}>
						{t('problems.inbox.export')}
					</Button>
				</div>
				{#if list.length === 0}
					<StateNote kind="empty" layout="inline" level={3} title={t('problems.inbox.none')} />
				{:else}
					<ul class="reports" aria-label={t('problems.inbox.listLabel')}>
						{#each list as item (item.report.id)}
							{@const r = item.report}
							<li class="report">
								<button
									type="button"
									class="head"
									aria-expanded={openId === r.id}
									onclick={() => toggle(item)}
								>
									<span class="summary">{r.summary}</span>
									<span class="tags">
										<Tag>{kindLabel(r.kind)}</Tag>
										<Tag tone={r.status === 'new' ? 'accent' : 'neutral'}>
											{statusLabel(r.status)}
										</Tag>
									</span>
								</button>
								<p class="muted">
									{formatDate(r.createdAt)}
									{formatTime(new Date(r.createdAt))} ·
									{item.reporter
										? t('problems.inbox.from', { name: item.reporter.name })
										: t('problems.inbox.fromGone')}
								</p>
								{#if openId === r.id}
									<div class="body">
										{#if r.details}<p class="details">{r.details}</p>{/if}
										{#if r.diagnostics}
											{@const d = r.diagnostics}
											<ul class="facts" aria-label={t('problems.inbox.facts')}>
												<li>
													{t('problems.facts.app', { version: d.version, client: d.client })}
												</li>
												{#if d.platform}<li>
														{t('problems.facts.platform', { platform: d.platform })}
													</li>{/if}
												{#if d.screen}<li>
														{t('problems.facts.screen', { screen: d.screen })}
													</li>{/if}
												<li>
													{t('problems.facts.languages', {
														language: d.language,
														study: d.studyLanguage || '–'
													})}
												</li>
												<li>
													{d.online
														? t('problems.facts.online')
														: t('problems.facts.offline')} ·
													{d.installed
														? t('problems.facts.installed')
														: t('problems.facts.browser')}
												</li>
												{#each d.errors as e, i (i)}
													<li class="code">{formatTime(new Date(e.at))} {errorLine(e)}</li>
												{/each}
											</ul>
										{:else}
											<p class="muted">{t('problems.inbox.noFacts')}</p>
										{/if}
										<Select
											label={t('problems.inbox.status')}
											bind:value={edit.status}
											options={PROBLEM_STATUSES.map((s) => ({ value: s, label: statusLabel(s) }))}
										/>
										<Field
											label={t('problems.inbox.issueUrl')}
											type="url"
											maxlength={MAX_ISSUE_URL}
											bind:value={edit.issueUrl}
											error={urlBad ? t('problems.inbox.issueUrlBad') : ''}
										/>
										<Field
											label={t('problems.inbox.note')}
											hint={t('problems.inbox.noteHint')}
											multiline
											maxlength={MAX_NOTE}
											bind:value={edit.note}
										/>
										<div class="actions">
											<Button
												variant="primary"
												disabled={busy || urlBad}
												onclick={() => void save(item)}
											>
												{t('common.action.save')}
											</Button>
											<Button
												variant="plain"
												tone="danger"
												disabled={busy}
												onclick={() => askDelete(item)}
											>
												{t('problems.inbox.delete')}
											</Button>
										</div>
									</div>
								{/if}
							</li>
						{/each}
					</ul>
					{#if more}
						<Button variant="plain" disabled={busy} onclick={() => void load(true)}>
							{t('problems.inbox.older')}
						</Button>
					{/if}
				{/if}
				{#if error}<p class="error" role="alert">{error}</p>{/if}
			{/if}
			<p class="notice" role="status">{notice}</p>
		{/snippet}
	</Tabs>
</Section>

<ReaderKeys />

<ConfirmSheet
	bind:open={confirmOpen}
	title={t('problems.inbox.deleteTitle')}
	text={deleting ? t('problems.inbox.deleteText', { summary: deleting.report.summary }) : ''}
	confirmLabel={t('problems.inbox.delete')}
	{busy}
	onconfirm={() => void confirmDelete()}
	oncancel={() => (deleting = null)}
/>

<style>
	.muted,
	.error,
	.notice {
		margin: 0;
		font-size: var(--font-size-s);
	}
	.muted {
		color: var(--readable-muted);
	}
	.error {
		color: var(--readable-bad);
	}
	.tools {
		display: flex;
		justify-content: flex-end;
	}
	.reports {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		gap: var(--space-4);
	}
	.report {
		display: grid;
		gap: var(--space-1);
		border-block-end: 1px solid var(--line);
		padding-block-end: var(--space-3);
	}
	.head {
		all: unset;
		cursor: pointer;
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		align-items: baseline;
		justify-content: space-between;
		min-height: 44px;
	}
	.head:focus-visible {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}
	.summary {
		font-weight: 700;
		overflow-wrap: anywhere;
	}
	.tags {
		display: inline-flex;
		gap: var(--space-1);
	}
	.body {
		display: grid;
		gap: var(--space-3);
		padding-block-start: var(--space-2);
	}
	.details {
		margin: 0;
		white-space: pre-wrap;
		overflow-wrap: anywhere;
	}
	.facts {
		margin: 0;
		padding-inline-start: var(--space-4);
		font-size: var(--font-size-s);
		color: var(--readable-muted);
	}
	.code {
		font-family: var(--font-mono, monospace);
		overflow-wrap: anywhere;
	}
	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-3);
	}
</style>
