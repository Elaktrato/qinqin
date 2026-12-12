<script lang="ts">
	// One assignment for its student (#187; #364 Assigned board): the title opening where it is studied, the kind, the
	// group, when it is due (overdue and today said in words) and the teacher's note as the sub line; at the end the
	// done state — "Done" by itself for lessons and units, Mark done / Not done yet for decks and texts.
	//
	// API: <AssignmentRow assignment busy? showGroup? onmark />
	import type { Assignment } from '#lib/api/classes.ts';
	import { getLanguage, t } from '#lib/i18n/index.ts';
	import { formatDay } from '#lib/i18n/format.ts';
	import { Button, Row } from '#lib/ui/index.ts';
	import { assignmentHref, displayTitle, dueState, today } from './assignments';
	import { kindLabel } from './labels';

	let {
		assignment: a,
		busy = false,
		showGroup = false,
		onmark
	}: { assignment: Assignment; busy?: boolean; showGroup?: boolean; onmark: (done: boolean) => void } = $props();

	const language = getLanguage();
	const title = $derived(displayTitle(a, language) || kindLabel(a.kind));
	const state = $derived(dueState(a, today()));
	const sub = $derived(
		[
			kindLabel(a.kind),
			showGroup ? (a.groupName ?? '') : '',
			state === 'overdue'
				? t('groups.class.overdue')
				: state === 'today'
					? t('groups.class.dueToday')
					: a.dueDate
						? t('groups.class.due', { date: formatDay(a.dueDate) })
						: '',
			a.note
		]
			.filter(Boolean)
			.join(' · ')
	);
</script>

<Row
	label={a.available ? title : t('groups.class.gone')}
	{sub}
	href={a.available ? assignmentHref(a.kind, a.target) : undefined}
	value={a.done === 'auto'
		? t('groups.class.done.auto')
		: a.done === 'marked'
			? t('groups.class.done.marked')
			: undefined}
	tone={a.done ? 'good' : 'muted'}
/>
{#if a.done !== 'auto' && (a.kind === 'deck' || a.kind === 'text')}
	<div class="mark">
		{#if a.done === 'marked'}
			<Button
				variant="plain"
				tone="muted"
				disabled={busy}
				aria-label={t('groups.class.unmarkNamed', { title })}
				onclick={() => onmark(false)}
			>
				{t('groups.class.unmark')}
			</Button>
		{:else}
			<Button
				variant="plain"
				disabled={busy}
				aria-label={t('groups.class.markNamed', { title })}
				onclick={() => onmark(true)}
			>
				{t('groups.class.mark')}
			</Button>
		{/if}
	</div>
{/if}

<style>
	.mark {
		display: flex;
		justify-content: flex-end;
		margin-block-start: calc(-1 * var(--space-2));
		border-bottom: 1px solid var(--hair);
	}
</style>
