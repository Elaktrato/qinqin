<script lang="ts">
	// A class's assignments (#187, docs/contracts/classes/): every active member sees them with their own done state
	// and marks them; the group admins (the teachers) assign, edit and delete, and see how many students are done.
	// Never a score, a time or study content.
	import { errorText } from '#lib/api/apiErrors.ts';
	import {
		createAssignment,
		deleteAssignment,
		editAssignment,
		groupAssignments,
		markAssignment,
		type Assignment,
		type AssignmentKind
	} from '#lib/api/classes.ts';
	import { getLanguage, t } from '#lib/i18n/index.ts';
	import { formatDay } from '#lib/i18n/format.ts';
	import { Button, Chip, Field, Section, Select } from '#lib/ui/index.ts';
	import { KINDS, LIMITS, assignmentHref, displayTitle, dueState, today, validDueDate } from './assignments';
	import { kindLabel, noTargets } from './labels';
	import { loadTargets, type TargetGroup } from './targets';
	import ClassProgress from './ClassProgress.svelte';

	let { groupId, teacher }: { groupId: number; teacher: boolean } = $props();

	let list = $state<Assignment[]>([]);
	let loaded = $state(false);
	let busy = $state(false);
	let error = $state('');
	let notice = $state('');
	let version = $state(0);

	let kind = $state<AssignmentKind>('deck');
	let target = $state('');
	let note = $state('');
	let due = $state('');
	let targets = $state<TargetGroup[]>([]);
	let targetsLoaded = $state(false);
	let editing = $state<number | null>(null);
	let editNote = $state('');
	let editDue = $state('');

	const day = today();
	const language = getLanguage();

	async function load(): Promise<void> {
		try {
			list = await groupAssignments(groupId);
			error = '';
		} catch (err) {
			error = errorText(err, t('groups.class.error.load'));
		} finally {
			loaded = true;
		}
	}
	$effect(() => {
		void groupId;
		void load();
	});

	$effect(() => {
		if (!teacher) return;
		const k = kind;
		targetsLoaded = false;
		target = '';
		loadTargets(k, groupId, language)
			.then((g) => {
				if (k !== kind) return;
				targets = g;
			})
			.catch(() => (targets = []))
			.finally(() => (targetsLoaded = true));
	});

	const single = $derived(targets.length === 1 && targets[0].label === '');
	const hasTargets = $derived(targets.some((g) => g.options.length > 0));

	async function act(fn: () => Promise<void>, done: string): Promise<void> {
		if (busy) return;
		busy = true;
		error = '';
		notice = '';
		try {
			await fn();
			notice = done;
			version++;
		} catch (err) {
			error = errorText(err, t('groups.class.error.action'));
		} finally {
			busy = false;
		}
	}

	const assign = (event: SubmitEvent) => {
		event.preventDefault();
		if (target === '' || (due !== '' && !validDueDate(due))) return;
		return act(async () => {
			await createAssignment(groupId, { kind, target, note: note.trim(), dueDate: due === '' ? null : due });
			target = '';
			note = '';
			due = '';
			await load();
		}, t('groups.class.assign.done'));
	};

	const mark = (a: Assignment, done: boolean) =>
		act(async () => {
			const next = await markAssignment(groupId, a.id, done);
			list = list.map((x) => (x.id === a.id ? { ...x, done: next.done } : x));
		}, done ? t('groups.class.marked', { title: displayTitle(a, language) }) : t('groups.class.unmarked', { title: displayTitle(a, language) }));

	const startEdit = (a: Assignment) => {
		editing = a.id;
		editNote = a.note;
		editDue = a.dueDate ?? '';
	};

	const saveEdit = (a: Assignment) => {
		if (editDue !== '' && !validDueDate(editDue)) return;
		return act(async () => {
			await editAssignment(groupId, a.id, { note: editNote.trim(), dueDate: editDue === '' ? null : editDue });
			editing = null;
			await load();
		}, t('groups.class.edit.saved'));
	};

	const remove = (a: Assignment) =>
		act(async () => {
			await deleteAssignment(groupId, a.id);
			await load();
		}, t('groups.class.deleted', { title: displayTitle(a, language) || kindLabel(a.kind) }));

	const kindOptions = KINDS.map((k) => ({ value: k, label: kindLabel(k) }));
</script>

<Section title={t('groups.class.title')} level={2}>
	<p class="muted">{teacher ? t('groups.class.intro.teacher') : t('groups.class.intro.student')}</p>
	{#if error}<p class="error" role="alert">{error}</p>{/if}
	<p class="notice" role="status">{notice}</p>

	{#if teacher}
		<form class="stack" onsubmit={assign} aria-label={t('groups.class.assign.title')}>
			<Select label={t('groups.class.assign.kind')} bind:value={kind} options={kindOptions} />
			{#if targetsLoaded && !hasTargets}
				<p class="muted">{noTargets(kind)}</p>
			{:else if single}
				<Select label={t('groups.class.assign.target')} bind:value={target} options={[{ value: '', label: t('groups.class.assign.choose') }, ...targets[0].options]} />
			{:else}
				<Select label={t('groups.class.assign.target')} bind:value={target} options={[{ value: '', label: t('groups.class.assign.choose') }]} groups={targets} />
			{/if}
			<Field label={t('groups.class.field.note')} hint={t('groups.class.field.noteHint')} multiline bind:value={note} maxlength={LIMITS.maxNote} />
			<Field label={t('groups.class.field.due')} hint={t('groups.class.field.dueHint')} type="date" bind:value={due} />
			<Button type="submit" disabled={busy || target === ''}>{t('groups.class.assign.submit')}</Button>
		</form>
	{/if}

	{#if loaded}
		{#if list.length === 0}
			<p>{t('groups.class.none')}</p>
		{:else}
			<ul class="rows" aria-label={t('groups.class.title')}>
				{#each list as a (a.id)}
					{@const title = displayTitle(a, language)}
					{@const state = dueState(a, day)}
					<li>
						<div class="head">
							{#if a.available}
								<a class="name" href={assignmentHref(a.kind, a.target)}>{title}</a>
							{:else}
								<span class="name muted">{t('groups.class.gone')}</span>
							{/if}
							<Chip>{kindLabel(a.kind)}</Chip>
							{#if a.dueDate}
								<Chip>{t('groups.class.due', { date: formatDay(a.dueDate) })}</Chip>
							{/if}
							{#if state === 'overdue'}<Chip>{t('groups.class.overdue')}</Chip>{:else if state === 'today'}<Chip>{t('groups.class.dueToday')}</Chip>{/if}
						</div>
						{#if a.note}<p class="note">{a.note}</p>{/if}
						{#if teacher && a.doneCount !== undefined}
							<p class="muted">{t('groups.class.doneCount', { done: a.doneCount, total: a.studentCount ?? 0 })}</p>
						{/if}
						<div class="actions">
							{#if !teacher}
								{#if a.done === 'auto'}
									<Chip>{t('groups.class.done.auto')}</Chip>
								{:else if a.done === 'marked'}
									<Chip>{t('groups.class.done.marked')}</Chip>
									<Button disabled={busy} aria-label={t('groups.class.unmarkNamed', { title })} onclick={() => mark(a, false)}>{t('groups.class.unmark')}</Button>
								{:else}
									<Button disabled={busy} aria-label={t('groups.class.markNamed', { title })} onclick={() => mark(a, true)}>{t('groups.class.mark')}</Button>
								{/if}
							{:else if editing === a.id}
								<div class="stack">
									<Field label={t('groups.class.field.note')} multiline bind:value={editNote} maxlength={LIMITS.maxNote} />
									<Field label={t('groups.class.field.due')} type="date" bind:value={editDue} />
									<div class="actions">
										<Button disabled={busy} onclick={() => saveEdit(a)}>{t('groups.class.edit.save')}</Button>
										<Button disabled={busy} onclick={() => (editing = null)}>{t('common.action.cancel')}</Button>
									</div>
								</div>
							{:else}
								<Button disabled={busy} aria-label={t('groups.class.editNamed', { title: title || kindLabel(a.kind) })} onclick={() => startEdit(a)}>{t('groups.class.edit.open')}</Button>
								<Button disabled={busy} tone="danger" aria-label={t('groups.class.deleteNamed', { title: title || kindLabel(a.kind) })} onclick={() => remove(a)}
									>{t('groups.class.delete')}</Button
								>
							{/if}
						</div>
					</li>
				{/each}
			</ul>
		{/if}
	{:else}
		<p role="status">{t('groups.class.loading')}</p>
	{/if}
</Section>

{#if teacher}
	{#key version}
		<ClassProgress {groupId} assignments={list} />
	{/key}
{/if}

<style>
	.stack {
		display: grid;
		gap: var(--space-3);
		max-width: 26rem;
		margin-bottom: var(--space-4);
	}
	.rows {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		gap: var(--space-2);
	}
	.rows li {
		padding: var(--space-2) 0;
		border-bottom: 1px solid var(--hair);
	}
	.head,
	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		align-items: center;
	}
	.name {
		font-weight: var(--weight-strong);
		overflow-wrap: anywhere;
	}
	.note {
		white-space: pre-line;
		overflow-wrap: anywhere;
		margin: var(--space-1) 0;
	}
	.muted {
		color: var(--readable-muted);
	}
	.notice:empty {
		display: none;
	}
	.error {
		color: var(--readable-bad);
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
	}
</style>
