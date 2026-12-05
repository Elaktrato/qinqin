<script lang="ts">
	// What a class assigned you (#187; #364 GroupPage "Now"): the group's assignments with your own done state, each
	// opening where it is studied; decks and texts are marked done here, grammar lessons and course units count by
	// themselves. Nothing shows while the group assigned nothing. The teachers' tools are the class page
	// (/groups/<id>/class, ClassProgress).
	//
	// API: <GroupAssignments groupId />
	import { errorText } from '#lib/api/apiErrors.ts';
	import { groupAssignments, markAssignment, type Assignment } from '#lib/api/classes.ts';
	import { getLanguage, t } from '#lib/i18n/index.ts';
	import { Section } from '#lib/ui/index.ts';
	import AssignmentRow from './AssignmentRow.svelte';
	import { displayTitle, sortMine } from './assignments';

	let { groupId }: { groupId: number } = $props();

	let list = $state<Assignment[]>([]);
	let busy = $state(false);
	let error = $state('');
	let notice = $state('');
	const language = getLanguage();

	$effect(() => {
		void groupId;
		groupAssignments(groupId).then(
			(l) => (list = sortMine(l)),
			() => (list = [])
		);
	});

	async function mark(a: Assignment, done: boolean): Promise<void> {
		if (busy) return;
		busy = true;
		error = '';
		try {
			const next = await markAssignment(groupId, a.id, done);
			list = sortMine(list.map((x) => (x.id === a.id ? { ...x, done: next.done } : x)));
			const title = displayTitle(a, language);
			notice = done ? t('groups.class.marked', { title }) : t('groups.class.unmarked', { title });
		} catch (err) {
			error = errorText(err, t('groups.class.error.action'));
		} finally {
			busy = false;
		}
	}
</script>

{#if list.length > 0}
	<Section title={t('groups.class.title')}>
		{#each list as a (a.id)}
			<AssignmentRow assignment={a} {busy} onmark={(done) => void mark(a, done)} />
		{/each}
		<p class="status" role="status">{notice}</p>
		{#if error}<p class="error" role="alert">{error}</p>{/if}
	</Section>
{/if}

<style>
	.status,
	.error {
		margin: 0;
		font-size: var(--font-size-s);
	}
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
