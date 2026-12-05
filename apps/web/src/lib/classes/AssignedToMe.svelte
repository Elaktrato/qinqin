<script lang="ts">
	// Assigned to me (#187): the caller's assignments in every class they are a student of, not done first, then by
	// due date. Each opens where it is studied; decks and texts are marked done here, grammar lessons and course
	// units also count as done by themselves.
	import { errorText } from '#lib/api/apiErrors.ts';
	import { markAssignment, myAssignments, type Assignment } from '#lib/api/classes.ts';
	import { getLanguage, t } from '#lib/i18n/index.ts';
	import { formatDay } from '#lib/i18n/format.ts';
	import { Button, Chip } from '#lib/ui/index.ts';
	import { assignmentHref, displayTitle, dueState, sortMine, today } from './assignments';
	import { kindLabel } from './labels';

	let list = $state<Assignment[]>([]);
	let loaded = $state(false);
	let busy = $state(false);
	let error = $state('');
	let notice = $state('');
	const day = today();
	const language = getLanguage();

	async function load(): Promise<void> {
		try {
			list = await myAssignments();
			error = '';
		} catch (err) {
			error = errorText(err, t('groups.class.error.load'));
		} finally {
			loaded = true;
		}
	}
	$effect(() => {
		void load();
	});

	async function mark(a: Assignment, done: boolean): Promise<void> {
		if (busy) return;
		busy = true;
		error = '';
		notice = '';
		try {
			const next = await markAssignment(a.groupId, a.id, done);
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

<div class="mine">
	<h1>{t('groups.class.mine.title')}</h1>
	<p class="muted">{t('groups.class.mine.intro')}</p>
	{#if error}<p class="error" role="alert">{error}</p>{/if}
	<p class="notice" role="status">{notice}</p>
	{#if loaded}
		{#if list.length === 0}
			<p>{t('groups.class.mine.none')}</p>
			<p><a href="/groups">{t('groups.class.mine.groups')}</a></p>
		{:else}
			<ul class="rows" aria-label={t('groups.class.mine.title')}>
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
							{#if a.dueDate}<Chip>{t('groups.class.due', { date: formatDay(a.dueDate) })}</Chip>{/if}
							{#if state === 'overdue'}<Chip>{t('groups.class.overdue')}</Chip>{:else if state === 'today'}<Chip>{t('groups.class.dueToday')}</Chip>{/if}
						</div>
						<p class="muted"><a href="/groups/{a.groupId}">{a.groupName}</a></p>
						{#if a.note}<p class="note">{a.note}</p>{/if}
						<div class="head">
							{#if a.done === 'auto'}
								<Chip>{t('groups.class.done.auto')}</Chip>
							{:else if a.done === 'marked'}
								<Chip>{t('groups.class.done.marked')}</Chip>
								<Button disabled={busy} aria-label={t('groups.class.unmarkNamed', { title })} onclick={() => mark(a, false)}>{t('groups.class.unmark')}</Button>
							{:else}
								<Button disabled={busy} aria-label={t('groups.class.markNamed', { title })} onclick={() => mark(a, true)}>{t('groups.class.mark')}</Button>
							{/if}
						</div>
					</li>
				{/each}
			</ul>
		{/if}
	{:else}
		<p role="status">{t('groups.class.loading')}</p>
	{/if}
</div>

<style>
	.mine {
		max-width: 40rem;
	}
	h1 {
		margin: 0 0 var(--space-2);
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
	.rows p {
		margin: var(--space-1) 0;
	}
	.head {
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
