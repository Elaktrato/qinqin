<script lang="ts">
	// The date mark (v0.11.0 design §10 "Journal", JournalList board): a learner day as a block — the day of the month
	// large (20px, 800) over the short month (12px, muted) — the lead of a dated row (a journal entry).
	// The day and month are words a screen reader reads with the row ("26 Nov"); the full date is in `title`.
	//
	// API: <DateMark day />
	//   day   a learner day, YYYY-MM-DD (formatted in UTC: never shifted by the zone); anything else shows as given
	import { formatDay } from '#lib/i18n/format.ts';

	let { day }: { day: string } = $props();

	const valid = $derived(/^\d{4}-\d{2}-\d{2}$/.test(day));
	const date = $derived(valid ? formatDay(day, { day: 'numeric' }) : day);
	const month = $derived(valid ? formatDay(day, { month: 'short' }) : '');
	const full = $derived(valid ? formatDay(day, { dateStyle: 'long' }) : day);
</script>

<span class="date-mark" title={full}>
	<span class="day">{date}</span>
	{#if month}<span class="month">{month}</span>{/if}
</span>

<style>
	.date-mark {
		display: inline-flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		min-width: 2.5rem;
		line-height: 1.1;
	}

	.day {
		font-size: var(--font-size-l);
		font-weight: var(--weight-heavy);
		color: var(--text);
	}

	.month {
		font-size: var(--font-size-xs);
		color: var(--readable-muted);
	}
</style>
