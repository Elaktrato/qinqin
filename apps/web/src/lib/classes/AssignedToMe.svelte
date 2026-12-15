<script lang="ts">
	// Assigned to me (#187; #364 Assigned board): the caller's assignments in every class they are a student of, in two
	// sections — still to do (overdue and due first) and done. Each opens where it is studied; decks and texts are
	// marked done here, grammar lessons and course units count by themselves. A last line says what the teacher sees.
	import { errorText, loadErrorText } from '#lib/api/apiErrors.ts';
	import { markAssignment, myAssignments, type Assignment } from '#lib/api/classes.ts';
	import { getLanguage, t } from '#lib/i18n/index.ts';
	import { LoadState, PageHead, Section, resource } from '#lib/ui/index.ts';
	import AssignmentRow from './AssignmentRow.svelte';
	import { displayTitle, splitDone } from './assignments';

	const mine = resource<Assignment[]>(() => myAssignments());
	let busy = $state(false);
	let error = $state('');
	let notice = $state('');
	const language = getLanguage();

	async function mark(a: Assignment, done: boolean): Promise<void> {
		if (busy) return;
		busy = true;
		error = '';
		try {
			const next = await markAssignment(a.groupId, a.id, done);
			mine.update((list) => list.map((x) => (x.id === a.id ? { ...x, done: next.done } : x)));
			const title = displayTitle(a, language);
			notice = done ? t('groups.class.marked', { title }) : t('groups.class.unmarked', { title });
		} catch (err) {
			error = errorText(err, t('groups.class.error.action'));
		} finally {
			busy = false;
		}
	}
</script>

<div class="assigned">
	<PageHead title={t('groups.class.mine.title')} back="/community" />
	<LoadState
		resource={mine}
		errorText={loadErrorText}
		empty={{
			title: t('groups.class.mine.none'),
			action: { label: t('groups.class.mine.groups'), href: '/community?tab=groups' }
		}}
	>
		{#snippet children(list)}
			{@const parts = splitDone(list)}
			{#if parts.todo.length > 0}
				<Section title={t('groups.class.mine.todo')}>
					{#each parts.todo as a (a.id)}<AssignmentRow
							assignment={a}
							{busy}
							showGroup
							onmark={(d) => void mark(a, d)}
						/>{/each}
				</Section>
			{/if}
			{#if parts.done.length > 0}
				<Section title={t('groups.class.mine.done')}>
					{#each parts.done as a (a.id)}<AssignmentRow
							assignment={a}
							{busy}
							showGroup
							onmark={(d) => void mark(a, d)}
						/>{/each}
				</Section>
			{/if}
			<p class="quiet">{t('groups.class.mine.privacy')}</p>
		{/snippet}
	</LoadState>
	<p class="status" role="status">{notice}</p>
	{#if error}<p class="error" role="alert">{error}</p>{/if}
</div>

<style>
	.assigned {
		display: grid;
		gap: var(--space-4);
	}
	.quiet,
	.status,
	.error {
		margin: 0;
		font-size: var(--font-size-s);
	}
	.quiet,
	.status {
		color: var(--readable-muted);
	}
	.status:empty {
		display: none;
	}
	.error {
		color: var(--readable-bad);
	}
</style>
