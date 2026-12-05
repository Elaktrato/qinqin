<script lang="ts">
	// A class's progress for its group admins (#187): per student how many assignments they finished and which.
	// Done or not only: never a score, a time or study content (docs/contracts/classes/README.md).
	import { errorText } from '#lib/api/apiErrors.ts';
	import { assignmentProgress, type Assignment, type StudentProgress } from '#lib/api/classes.ts';
	import { getLanguage, t } from '#lib/i18n/index.ts';
	import { Section } from '#lib/ui/index.ts';
	import { displayTitle } from './assignments';
	import { kindLabel } from './labels';

	let { groupId, assignments }: { groupId: number; assignments: readonly Assignment[] } = $props();

	let students = $state<StudentProgress[]>([]);
	let loaded = $state(false);
	let error = $state('');
	const language = getLanguage();

	$effect(() => {
		void groupId;
		assignmentProgress(groupId)
			.then((s) => {
				students = s;
				error = '';
			})
			.catch((err) => (error = errorText(err, t('groups.class.progress.loadError'))))
			.finally(() => (loaded = true));
	});

	const titleOf = (id: number) => {
		const a = assignments.find((x) => x.id === id);
		return a ? displayTitle(a, language) || kindLabel(a.kind) : '';
	};
</script>

<Section title={t('groups.class.progress.title')} level={2}>
	<p class="muted">{t('groups.class.progress.intro')}</p>
	{#if error}<p class="error" role="alert">{error}</p>{/if}
	{#if loaded}
		{#if students.length === 0}
			<p>{t('groups.class.progress.none')}</p>
		{:else}
			<ul class="rows" aria-label={t('groups.class.progress.title')} data-testid="class-progress">
				{#each students as s (s.id)}
					<li>
						<span class="name">{s.username}</span>
						<span>{t('groups.class.progress.count', { done: s.doneCount, total: assignments.length })}</span>
						{#if s.done.length > 0}
							<details>
								<summary>{t('groups.class.progress.which')}</summary>
								<ul>
									{#each s.done as id (id)}<li>{titleOf(id)}</li>{/each}
								</ul>
							</details>
						{/if}
					</li>
				{/each}
			</ul>
		{/if}
	{/if}
</Section>

<style>
	.rows {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		gap: var(--space-2);
	}
	.rows > li {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		align-items: baseline;
		padding: var(--space-2) 0;
		border-bottom: 1px solid var(--hair);
	}
	details {
		flex-basis: 100%;
	}
	summary {
		min-height: 44px;
		display: flex;
		align-items: center;
		cursor: pointer;
	}
	.name {
		font-weight: var(--weight-strong);
		overflow-wrap: anywhere;
	}
	.muted {
		color: var(--readable-muted);
	}
	.error {
		color: var(--readable-bad);
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
	}
</style>
