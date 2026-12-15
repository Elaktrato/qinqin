<script lang="ts">
	// A class's progress for its group admins (#187; #364 ClassProgress board): the assignments as underline tabs (a
	// choice list past four), the chosen one's done count, due date and note with Edit and Delete, and the students
	// done or not yet. Done or not only: never a score, a time or study content (docs/contracts/classes/README.md).
	// "Assign something new" opens the AssignForm sheet. The server answers 403 to anyone but a group admin.
	//
	// API: <ClassProgress groupId />
	import { errorText, loadErrorText } from '#lib/api/apiErrors.ts';
	import {
		assignmentProgress,
		deleteAssignment,
		editAssignment,
		groupAssignments,
		type Assignment,
		type StudentProgress
	} from '#lib/api/classes.ts';
	import { getGroup } from '#lib/api/groups.ts';
	import Avatar from '#lib/frame/Avatar.svelte';
	import { getLanguage, t } from '#lib/i18n/index.ts';
	import { formatDay } from '#lib/i18n/format.ts';
	import {
		ActionPair,
		Button,
		ConfirmSheet,
		Field,
		LoadState,
		PageHead,
		Row,
		Section,
		Select,
		Sheet,
		Tabs,
		resource
	} from '#lib/ui/index.ts';
	import AssignForm from './AssignForm.svelte';
	import { LIMITS, displayTitle, validDueDate } from './assignments';
	import { kindLabel } from './labels';

	let { groupId }: { groupId: number } = $props();
	const language = getLanguage();

	const data = resource(
		async () => {
			const [g, list, students] = await Promise.all([
				getGroup(groupId),
				groupAssignments(groupId),
				assignmentProgress(groupId)
			]);
			return { name: g.group.name, list, students };
		},
		{ empty: () => false }
	);

	let selected = $state('');
	let assigning = $state(false);
	let editing = $state(false);
	let removing = $state(false);
	let editNote = $state('');
	let editDue = $state('');
	let busy = $state(false);
	let error = $state('');
	let notice = $state('');

	const list = $derived(data.value?.list ?? []);
	const current = $derived(list.find((a) => String(a.id) === selected) ?? list[0] ?? null);
	const titleOf = (a: Assignment) => displayTitle(a, language) || kindLabel(a.kind);

	function doneOf(s: StudentProgress, a: Assignment): boolean {
		return s.done.includes(a.id);
	}

	async function act(fn: () => Promise<void>, done: string): Promise<boolean> {
		if (busy) return false;
		busy = true;
		error = '';
		try {
			await fn();
			notice = done;
			await data.reload();
			return true;
		} catch (err) {
			error = errorText(err, t('groups.class.error.action'));
			return false;
		} finally {
			busy = false;
		}
	}

	function startEdit(a: Assignment): void {
		editNote = a.note;
		editDue = a.dueDate ?? '';
		editing = true;
	}
</script>

<div class="class">
	<PageHead
		title={data.value ? t('groups.class.page.title', { name: data.value.name }) : t('groups.class.progress.title')}
		back={`/groups/${groupId}`}
	/>
	<LoadState resource={data} errorText={loadErrorText}>
		{#snippet children(d)}
			{#if d.list.length === 0}
				<p class="quiet">{t('groups.class.none')}</p>
			{:else}
				{#if d.list.length <= 4}
					<Tabs
						label={t('groups.class.page.which')}
						tabs={d.list.map((a) => ({ id: String(a.id), label: titleOf(a) }))}
						selected={String(current?.id ?? '')}
						onselect={(id) => (selected = id)}
						scroll
					/>
				{:else}
					<Select
						label={t('groups.class.page.which')}
						value={String(current?.id ?? '')}
						onchange={(e) => (selected = (e.currentTarget as HTMLSelectElement).value)}
						options={d.list.map((a) => ({ value: String(a.id), label: titleOf(a) }))}
					/>
				{/if}
				{#if current}
					<p class="summary">
						<strong>
							{t('groups.class.doneCount', {
								done: current.doneCount ?? 0,
								total: current.studentCount ?? d.students.length
							})}
						</strong>
						{#if current.dueDate}
							· {t('groups.class.due', { date: formatDay(current.dueDate) })}{/if}
						· {kindLabel(current.kind)}
					</p>
					{#if current.note}<p class="note">{current.note}</p>{/if}
					<Section title={t('groups.class.page.students')}>
						{#each d.students as s (s.id)}
							<Row
								label={s.username}
								value={doneOf(s, current) ? t('groups.class.done.auto') : t('groups.class.page.notYet')}
								tone={doneOf(s, current) ? 'good' : 'muted'}
							>
								{#snippet lead()}<Avatar name={s.username} />{/snippet}
							</Row>
						{:else}
							<p class="quiet">{t('groups.class.progress.none')}</p>
						{/each}
					</Section>
					<ActionPair
						quiet={{
							label: t('groups.class.edit.open'),
							onclick: () => startEdit(current),
							disabled: busy
						}}
						danger={{ label: t('groups.class.delete'), onclick: () => (removing = true), disabled: busy }}
					/>
				{/if}
			{/if}
			<Button icon="add" onclick={() => (assigning = true)}>{t('groups.class.page.assignNew')}</Button>
			<p class="quiet">{t('groups.class.progress.intro')}</p>
			<p class="status" role="status">{notice}</p>
			{#if error}<p class="error" role="alert">{error}</p>{/if}

			<AssignForm
				bind:open={assigning}
				{groupId}
				groupName={d.name}
				onassigned={() => void data.reload().then(() => (notice = t('groups.class.assign.done')))}
			/>
			{#if current}
				<Sheet
					bind:open={editing}
					label={t('groups.class.editNamed', { title: titleOf(current) })}
					title={t('groups.class.editNamed', { title: titleOf(current) })}
				>
					<form
						class="edit"
						onsubmit={(e) => {
							e.preventDefault();
							if (editDue !== '' && !validDueDate(editDue)) return;
							void act(async () => {
								await editAssignment(groupId, current.id, {
									note: editNote.trim(),
									dueDate: editDue === '' ? null : editDue
								});
								editing = false;
							}, t('groups.class.edit.saved'));
						}}
					>
						<Field
							label={t('groups.class.field.note')}
							multiline
							bind:value={editNote}
							maxlength={LIMITS.maxNote}
						/>
						<Field
							label={t('groups.class.field.due')}
							hint={t('groups.class.field.dueHint')}
							type="date"
							bind:value={editDue}
						/>
						<Button type="submit" variant="primary" wide {busy}>{t('groups.class.edit.save')}</Button>
					</form>
				</Sheet>
				<ConfirmSheet
					bind:open={removing}
					title={t('groups.class.page.deleteTitle', { title: titleOf(current) })}
					text={t('groups.class.page.deleteText')}
					confirmLabel={t('groups.class.delete')}
					{busy}
					{error}
					onconfirm={() =>
						void act(
							async () => {
								await deleteAssignment(groupId, current.id);
								removing = false;
								selected = '';
							},
							t('groups.class.deleted', { title: titleOf(current) })
						)}
				/>
			{/if}
		{/snippet}
	</LoadState>
</div>

<style>
	.class,
	.edit {
		display: grid;
		gap: var(--space-4);
	}
	.summary,
	.note,
	.quiet,
	.status,
	.error {
		margin: 0;
	}
	.note {
		white-space: pre-line;
		overflow-wrap: anywhere;
	}
	.quiet,
	.status {
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
	.status:empty {
		display: none;
	}
	.error {
		color: var(--readable-bad);
	}
</style>
