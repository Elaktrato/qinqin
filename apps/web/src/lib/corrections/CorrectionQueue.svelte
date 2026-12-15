<script lang="ts">
	// The review queue of dictionary corrections (#333): Settings → Admin → Corrections (the server's) and a group's
	// page for its group admins (the group's). Waiting suggestions with the diff, the reason, the source and the
	// licence: approve, edit and approve, or reject, each with a note back to the author. Approved ones (those a
	// dictionary update changed come first, flagged, with the dictionary's value now): approve again (keep), edit and
	// approve, or revert. Closed ones: rejected and reverted. Export downloads the approved ones as a file.
	//
	// The new look (#367, AdminReview board): the word, outline tags, the old value struck through above the new one,
	// and the decisions as text (Accept in the accent, Reject and Revert in red) — no primary per item.
	//
	// API: <CorrectionQueue scope level? heading? />
	//   heading  false: no section heading (Server admin → Moderation names the tab instead)
	import { errorText } from '#lib/api/apiErrors.ts';
	import {
		correctionQueue,
		decideCorrection,
		exportCorrections,
		type Correction,
		type CorrectionPatch,
		type CorrectionScope,
		type DecisionAction,
		type QueueStatus
	} from '#lib/api/corrections.ts';
	import { t } from '#lib/i18n/index.ts';
	import { formatDate } from '#lib/i18n/format.ts';
	import { studyLang } from '#lib/i18n/lang.ts';
	import { saveFile } from '#lib/native/files.ts';
	import { Button, Field, Section, Skeleton, StateNote, Tabs, Tag } from '#lib/ui/index.ts';
	import { buildPatch, CORRECTION_LIMITS, valueText, type CorrectionForm } from './corrections';
	import { kindLabel, statusLabel } from './labels';

	let { scope, level = 2, heading = true }: { scope: CorrectionScope; level?: 2 | 3; heading?: boolean } = $props();

	let status = $state<QueueStatus>('pending');
	let list = $state<Correction[]>([]);
	let phase = $state<'loading' | 'ready' | 'error'>('loading');
	let error = $state('');
	let notice = $state('');
	let busy = $state(false);
	// The note per correction, and the one being edited before approval with its form.
	let notes = $state<Record<number, string>>({});
	let editing = $state<{ id: number; form: CorrectionForm } | null>(null);

	async function load(): Promise<void> {
		try {
			const got = await correctionQueue(scope, status);
			// Flagged ones first, the order kept within each part.
			list = [...got.filter((c) => c.conflict), ...got.filter((c) => !c.conflict)];
			phase = 'ready';
		} catch (err) {
			error = errorText(err, t('admin.corrections.loadError'));
			phase = 'error';
		}
	}
	$effect(() => {
		void status;
		phase = 'loading';
		void load();
	});

	function formOf(c: Correction): CorrectionForm {
		return {
			readings: (c.after.readings ?? []).map((r) => ({ ...r })),
			sense: c.after.sense ? `${c.after.sense.dictionaryId}:${c.after.sense.ord}` : '',
			glosses: c.after.sense?.glosses.join('\n') ?? '',
			pos: c.after.sense?.pos.join(', ') ?? '',
			exampleText: c.after.example?.text ?? '',
			exampleTranslation: c.after.example?.translation ?? ''
		};
	}

	async function decide(c: Correction, action: DecisionAction, patch?: CorrectionPatch): Promise<void> {
		if (busy) return;
		busy = true;
		error = '';
		notice = '';
		try {
			await decideCorrection(scope, c.id, { action, patch, note: notes[c.id] ?? '' });
			editing = null;
			notice = t('admin.corrections.done', { word: c.entry.written });
			await load();
		} catch (err) {
			error = errorText(err, t('admin.corrections.actionError'));
		} finally {
			busy = false;
		}
	}

	async function download(): Promise<void> {
		error = '';
		try {
			const data = await exportCorrections(scope);
			const name =
				scope.kind === 'server' ? 'qinqin-corrections.json' : `qinqin-group-${scope.groupId}-corrections.json`;
			await saveFile(
				name,
				'application/json',
				new Blob([JSON.stringify(data, null, 1)], { type: 'application/json' })
			);
		} catch (err) {
			error = errorText(err, t('admin.corrections.exportError'));
		}
	}
</script>

{#snippet actions()}
	<Button variant="plain" onclick={() => void download()}>{t('admin.corrections.export')}</Button>
{/snippet}

{#snippet queue()}
	<Tabs
		label={t('admin.corrections.statusLabel')}
		tabs={[
			{ id: 'pending', label: t('admin.corrections.pending') },
			{ id: 'approved', label: t('admin.corrections.approved') },
			{ id: 'closed', label: t('admin.corrections.closed') }
		]}
		selected={status}
		onselect={(id) => (status = id as QueueStatus)}
	>
		{#snippet panel()}
			{#if phase === 'loading'}
				<Skeleton count={2} label={t('admin.corrections.loading')} />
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
						level={level === 2 ? 3 : 4}
						title={t('admin.corrections.none')}
					/>
				{:else}
					<ul class="queue" aria-label={t('admin.corrections.title')}>
						{#each list as c (c.id)}
							<li class="item">
								<p class="what">
									<a class="word" href={`/entry/${c.entry.id}`} lang={studyLang(c.entry.language)}>
										{c.entry.written}
									</a>
								</p>
								<p class="what">
									<Tag>{kindLabel(c.kind)}</Tag>
									{#if status === 'closed'}<Tag>{statusLabel(c.status)}</Tag>{/if}
									{#if c.conflict}<Tag tone="accent">{t('admin.corrections.conflict')}</Tag>{/if}
								</p>
								<dl class="diff">
									<dt>{t('admin.corrections.before')}</dt>
									<dd>
										{#if valueText(c.kind, c.before)}<s>{valueText(c.kind, c.before)}</s>{:else}{t(
												'admin.corrections.nothing'
											)}{/if}
									</dd>
									<dt>{t('admin.corrections.after')}</dt>
									<dd>{valueText(c.kind, c.after)}</dd>
									{#if c.conflict}
										<dt>{t('admin.corrections.now')}</dt>
										<dd>{valueText(c.kind, c.now) || t('admin.corrections.nothing')}</dd>
									{/if}
								</dl>
								<p class="reason">{t('admin.corrections.reason', { reason: c.reason })}</p>
								{#if c.source}<p class="muted">
										<a href={c.source} target="_blank" rel="noopener noreferrer">
											{t('admin.corrections.source')}
										</a>
									</p>{/if}
								<p class="muted">
									{c.author
										? t('admin.corrections.by', { name: c.author.username })
										: t('admin.corrections.authorGone')}
									· {formatDate(c.createdAt)} · {t('admin.corrections.license', {
										license: c.license
									})}
								</p>
								{#if c.note && status === 'closed'}<p class="reason">
										{t('entry.corrections.note', { note: c.note })}
									</p>{/if}
								{#if status !== 'closed'}
									{#if editing?.id === c.id}
										{#if c.kind === 'reading'}
											{#each editing.form.readings as r, i (i)}
												<Field
													label={t('entry.corrections.form.reading', { type: r.type })}
													bind:value={editing.form.readings[i].value}
												/>
											{/each}
										{:else if c.kind === 'example'}
											<Field
												label={t('entry.corrections.form.exampleText')}
												bind:value={editing.form.exampleText}
											/>
											<Field
												label={t('entry.corrections.form.exampleTranslation')}
												bind:value={editing.form.exampleTranslation}
											/>
										{:else}
											<Field
												label={t('entry.corrections.form.pos')}
												bind:value={editing.form.pos}
											/>
											<Field
												label={t('entry.corrections.form.glosses')}
												bind:value={editing.form.glosses}
												multiline
											/>
										{/if}
									{/if}
									<Field
										label={t('admin.corrections.noteLabel')}
										value={notes[c.id] ?? ''}
										oninput={(e) => (notes[c.id] = (e.currentTarget as HTMLInputElement).value)}
										maxlength={CORRECTION_LIMITS.note}
									/>
									<div class="actions">
										{#if editing?.id === c.id}
											{@const form = editing.form}
											<Button
												variant="plain"
												disabled={busy}
												onclick={() => void decide(c, 'approve', buildPatch(c.kind, form))}
											>
												{t('admin.corrections.approveEdited')}
											</Button>
											<Button
												variant="plain"
												tone="muted"
												disabled={busy}
												onclick={() => (editing = null)}
											>
												{t('common.action.cancel')}
											</Button>
										{:else}
											<Button
												variant="plain"
												disabled={busy}
												onclick={() => void decide(c, 'approve')}
											>
												{c.status === 'approved'
													? t('admin.corrections.keep')
													: t('admin.corrections.approve')}
											</Button>
											<Button
												variant="plain"
												disabled={busy}
												onclick={() => (editing = { id: c.id, form: formOf(c) })}
											>
												{t('admin.corrections.edit')}
											</Button>
											{#if c.status === 'pending'}
												<Button
													variant="plain"
													tone="danger"
													disabled={busy}
													onclick={() => void decide(c, 'reject')}
												>
													{t('admin.corrections.reject')}
												</Button>
											{:else}
												<Button
													variant="plain"
													tone="danger"
													disabled={busy}
													onclick={() => void decide(c, 'revert')}
												>
													{t('admin.corrections.revert')}
												</Button>
											{/if}
										{/if}
									</div>
								{/if}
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
	<Section title={t('admin.corrections.title')} {level} {actions}>
		<p class="muted">
			{scope.kind === 'server' ? t('admin.corrections.introServer') : t('admin.corrections.introGroup')}
		</p>
		{@render queue()}
	</Section>
{:else}
	<div class="bar">
		<p class="muted">
			{scope.kind === 'server' ? t('admin.corrections.introServer') : t('admin.corrections.introGroup')}
		</p>
		{@render actions()}
	</div>
	{@render queue()}
{/if}

<style>
	.queue {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		gap: var(--space-4);
	}

	.item {
		display: grid;
		gap: var(--space-2);
		padding-block-end: var(--space-3);
		border-block-end: 1px solid var(--hair);
	}

	.what,
	.bar,
	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		align-items: center;
		margin: 0;
	}

	.bar {
		justify-content: space-between;
	}

	.word {
		font-size: var(--font-size-l);
		font-weight: var(--weight-heavy);
		color: inherit;
		text-decoration: none;
	}

	.diff {
		display: grid;
		grid-template-columns: max-content minmax(0, 1fr);
		gap: var(--space-1) var(--space-3);
		margin: 0;
	}

	.diff dt {
		color: var(--readable-muted);
	}

	.diff dd {
		margin: 0;
		overflow-wrap: anywhere;
	}

	.reason {
		margin: 0;
		white-space: pre-line;
		overflow-wrap: anywhere;
	}

	.muted {
		margin: 0;
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}

	.notice:empty {
		display: none;
	}

	.error {
		color: var(--readable-bad);
	}
</style>
