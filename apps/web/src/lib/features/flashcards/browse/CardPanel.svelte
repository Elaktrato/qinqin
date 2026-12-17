<script lang="ts">
	// One card in the card browser (#305; v0.11.0 CardDetail board, #360): the word and its kind, its tags (levels
	// first, then its own), SCHEDULE rows (state, due, stability and difficulty, lapses, reviews, decks), HISTORY as
	// a trail of grade dots with every review one tap further (the reviews before a reset marked), TAGS to add and
	// remove, a leech's rescue (LeechRescue), and the actions as text at the bottom: Open entry, Reset, Suspend.
	// Suspend, Unsuspend, Reset, the tags and the rescue's rest and fresh start act on this card through the browser's
	// bulk commands, so they are undoable from its toast.
	import { t } from '#lib/i18n/index.ts';
	import { formatDateTime, formatDay, formatNumber } from '#lib/i18n/format.ts';
	import { studyLang, wordReadingLang } from '#lib/i18n/lang.ts';
	import {
		Button,
		Field,
		GradeTrail,
		IconButton,
		Row,
		SectionHeading,
		TagList,
		type TagItem
	} from '#lib/ui/index.ts';
	import type { RomanisationView } from '#lib/languages/useRomanisation.ts';
	import { isLeech } from '#lib/studycore/leech.ts';
	import { normalizeTag } from '#lib/studycore/tags.ts';
	import { addDays } from '#lib/time/studyDay.ts';
	import LeechRescue from '../rescue/LeechRescue.svelte';
	import type { RescueChange } from '../rescue/rescue';
	import type { BrowseRow } from './browseRows';
	import type { HistoryLine } from './cardHistory';
	import {
		dueText,
		gradeLabel,
		intervalText,
		kindLabel,
		lastText,
		levelLabel,
		stateLabel,
		type DayEnv
	} from './browseView';

	let {
		row,
		history,
		language,
		roman,
		dayEnv,
		deckName,
		busy,
		cardState,
		onsuspend,
		onunsuspend,
		onreset,
		ontag,
		onuntag,
		workspaceId,
		onrescue
	}: {
		row: BrowseRow;
		history: readonly HistoryLine[];
		language: string;
		roman: RomanisationView;
		dayEnv: DayEnv;
		deckName: (id: string) => string;
		busy: boolean;
		/** The card's state as the state filter names it. */
		cardState: Parameters<typeof stateLabel>[0];
		onsuspend: () => void;
		onunsuspend: () => void;
		onreset: () => void;
		ontag: (tag: string) => void;
		onuntag: (tag: string) => void;
		/** The card's workspace (the rescue's memory hook note and character cards go there). */
		workspaceId: number;
		/** A leech rescue that writes the card (a rest, a fresh start). */
		onrescue: (change: RescueChange) => void;
	} = $props();

	const uid = $props.id();
	let tag = $state('');
	let tagError = $state('');
	let confirmingReset = $state(false);

	function addTag(event: SubmitEvent): void {
		event.preventDefault();
		if (normalizeTag(tag) === null) {
			tagError = t('flashcards.browse.tag.invalid');
			return;
		}
		tagError = '';
		ontag(tag);
		tag = '';
	}

	// When a fresh start ends the leech, its rescue section (and the button pressed) goes: focus moves to the word.
	let lead = $state<HTMLElement | null>(null);
	const leech = $derived(isLeech(row.card));
	let wasLeech: boolean | null = null;
	$effect(() => {
		const now = leech;
		if (wasLeech === true && !now && (document.activeElement === null || document.activeElement === document.body))
			lead?.focus();
		wasLeech = now;
	});

	const reading = $derived(roman.text(row.reading, language));
	// A leech rescue's rest still running: the state names the day the card is back.
	const restUntil = $derived(
		row.card.buried?.until !== undefined && row.card.buried.until >= dayEnv.today ? row.card.buried.until : null
	);
	const tags = $derived<TagItem[]>([
		...row.levels.map((l) => ({ kind: 'level' as const, label: levelLabel(l) })),
		...(row.card.tags ?? []).map((name) => ({ kind: 'own' as const, label: name }))
	]);
	// The last reviews as grade dots, oldest first (the board's twelve).
	const TRAIL = 12;
	const trail = $derived(
		history.slice(-TRAIL).map((line, i, all) => ({
			grade: Math.min(4, Math.max(1, line.grade)) as 1 | 2 | 3 | 4,
			name: t('flashcards.browse.panel.trailItem', {
				n: history.length - all.length + i + 1,
				grade: gradeLabel(line.grade)
			})
		}))
	);
	const days = (n: number): string => formatNumber(n, { maximumFractionDigits: 1 });
	/** A day count for a plural message: one decimal, as the number it is (1 day, 1.5 days). */
	const dayCount = (n: number): number => Math.round(n * 10) / 10;
</script>

<div class="panel">
	<p class="lead" tabindex="-1" bind:this={lead}>
		<span class="word" lang={studyLang(language)}>{row.written}</span>
		{#if reading !== ''}<span class="muted" lang={wordReadingLang(language)}>{reading}</span>{/if}
		<span class="muted">{kindLabel(row.card.kind)}</span>
	</p>
	{#if tags.length > 0}<TagList {tags} label={t('flashcards.browse.col.tags')} />{/if}

	<section aria-labelledby={`${uid}-schedule`}>
		<SectionHeading id={`${uid}-schedule`} text={t('flashcards.browse.panel.schedule')} />
		<Row
			label={t('flashcards.browse.panel.state')}
			value={row.card.suspended
				? `${stateLabel(cardState)} · ${t('flashcards.browse.panel.suspendedSince', { day: formatDay(dayEnv.dayOf(Date.parse(row.card.suspended.at))) })}`
				: restUntil !== null
					? t('flashcards.rescue.resting', { day: formatDay(addDays(restUntil, 1)) })
					: stateLabel(cardState)}
		/>
		<Row
			label={t('flashcards.browse.col.due')}
			value={row.intervalDays !== null
				? `${dueText(row, dayEnv)} · ${t('flashcards.browse.panel.interval', { interval: intervalText(row.intervalDays) })}`
				: dueText(row, dayEnv)}
		/>
		{#if row.schedule !== null}
			<Row
				label={t('flashcards.browse.panel.stabilityDifficulty')}
				value={`${t('flashcards.browse.panel.days', { count: dayCount(row.schedule.stability) })} · ${days(row.schedule.difficulty)}`}
			/>
		{/if}
		<Row
			label={t('flashcards.browse.col.lapses')}
			value={formatNumber(row.lapses)}
			tone={row.lapses > 0 ? 'bad' : 'muted'}
		/>
		<Row label={t('flashcards.browse.panel.reviews')} value={formatNumber(row.reviews)} />
		{#if row.lastMs !== null}<Row label={t('flashcards.browse.col.last')} value={lastText(row, dayEnv)} />{/if}
		<Row label={t('flashcards.browse.panel.decks')} value={row.card.deckIds.map(deckName).join(', ')} />
	</section>

	<section aria-labelledby={`${uid}-history`}>
		<SectionHeading id={`${uid}-history`} text={t('flashcards.browse.panel.history')} />
		{#if history.length === 0}
			<p class="muted">{t('flashcards.browse.panel.noHistory')}</p>
		{:else}
			<GradeTrail label={t('flashcards.browse.panel.trail', { count: trail.length })} reviews={trail} />
			<p class="muted small">{t('flashcards.browse.panel.trail', { count: trail.length })}</p>
			<details class="all">
				<summary>{t('flashcards.browse.panel.everyReview', { count: history.length })}</summary>
				<table class="history">
					<thead>
						<tr>
							<th scope="col">{t('flashcards.browse.panel.when')}</th>
							<th scope="col">{t('flashcards.browse.panel.grade')}</th>
							<th scope="col">{t('flashcards.browse.col.interval')}</th>
						</tr>
					</thead>
					<tbody>
						{#each history as line (line.id)}
							<tr class:old={line.beforeReset}>
								<td>
									{formatDateTime(line.ms, { dateStyle: 'medium', timeStyle: 'short' })}
									{#if line.beforeReset}<span class="muted small">
											{t('flashcards.browse.panel.beforeReset')}
										</span>{/if}
								</td>
								<td>{gradeLabel(line.grade)}</td>
								<td>{intervalText(line.intervalDays)}</td>
							</tr>
						{/each}
					</tbody>
				</table>
			</details>
		{/if}
	</section>

	<section aria-labelledby={`${uid}-tags`}>
		<SectionHeading id={`${uid}-tags`} text={t('flashcards.browse.col.tags')} />
		{#if (row.card.tags ?? []).length === 0}
			<p class="muted">{t('flashcards.browse.panel.noTags')}</p>
		{:else}
			<ul class="tags">
				{#each row.card.tags ?? [] as name (name)}
					<li>
						<span>{name}</span>
						<IconButton
							icon="close"
							disabled={busy}
							label={t('flashcards.browse.panel.removeTag', { tag: name })}
							onclick={() => onuntag(name)}
						/>
					</li>
				{/each}
			</ul>
		{/if}
		<form class="add" onsubmit={addTag}>
			<Field
				label={t('flashcards.browse.tag.label')}
				bind:value={tag}
				hint={t('flashcards.browse.tag.hint')}
				error={tagError}
				autocomplete="off"
			>
				{#snippet end()}
					{#if tag.trim() !== ''}<Button variant="plain" type="submit" disabled={busy}>
							{t('flashcards.browse.panel.addTag')}
						</Button>{/if}
				{/snippet}
			</Field>
		</form>
	</section>

	{#if leech}
		<section aria-labelledby={`${uid}-rescue`} data-leech-rescue>
			<SectionHeading id={`${uid}-rescue`} text={t('flashcards.rescue.title')} />
			<LeechRescue card={row.card} {workspaceId} {language} today={dayEnv.today} {busy} onchange={onrescue} />
		</section>
	{/if}

	{#if confirmingReset}
		<div class="confirm" role="group" aria-label={t('flashcards.browse.reset.title')}>
			<p>{t('flashcards.browse.reset.text', { count: 1 })}</p>
			<div class="pair">
				<Button variant="plain" tone="muted" onclick={() => (confirmingReset = false)}>
					{t('common.action.cancel')}
				</Button>
				<Button
					variant="plain"
					tone="danger"
					disabled={busy}
					onclick={() => {
						confirmingReset = false;
						onreset();
					}}
				>
					{t('flashcards.browse.reset.confirm', { count: 1 })}
				</Button>
			</div>
		</div>
	{/if}
	<div class="actions">
		<Button variant="plain" href={`/entry/${row.card.entryId}`}>{t('flashcards.browse.panel.openEntry')}</Button>
		<Button
			variant="plain"
			tone="muted"
			disabled={busy || row.reviews === 0}
			onclick={() => (confirmingReset = true)}
		>
			{t('flashcards.browse.panel.reset')}
		</Button>
		{#if row.suspended}
			<Button variant="plain" tone="muted" disabled={busy} onclick={onunsuspend}>
				{t('entry.cards.unsuspend')}
			</Button>
		{:else}
			<Button variant="plain" tone="muted" disabled={busy} onclick={onsuspend}>{t('entry.cards.suspend')}</Button>
		{/if}
	</div>
</div>

<style>
	.panel {
		display: grid;
		gap: var(--space-2);
		min-width: 0;
	}

	.lead {
		display: flex;
		flex-wrap: wrap;
		align-items: baseline;
		gap: var(--space-1) var(--space-3);
		margin: 0;
	}

	.word {
		font-family: var(--font-hanzi);
		font-size: calc(1.25 * var(--font-size-xxl));
		line-height: 1.1;
	}

	p {
		margin: 0;
	}

	section {
		margin-top: var(--space-3);
	}

	.muted {
		color: var(--readable-muted);
	}

	.small {
		margin-top: var(--space-1);
		font-size: var(--font-size-label);
	}

	.all {
		margin-top: var(--space-2);
	}

	.all summary {
		display: flex;
		align-items: center;
		min-height: var(--hit);
		color: var(--reading-accent);
		font-weight: var(--weight-bold);
		cursor: pointer;
	}

	.history {
		border-collapse: collapse;
		width: 100%;
		font-size: var(--font-size-s);
	}

	.history th,
	.history td {
		text-align: start;
		padding: var(--space-1) var(--space-2) var(--space-1) 0;
		border-bottom: 1px solid var(--hair);
		vertical-align: top;
	}

	.history tr.old td {
		color: var(--readable-muted);
	}

	.tags {
		list-style: none;
		padding: 0;
		margin: 0;
	}

	.tags li {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--space-2);
		border-bottom: 1px solid var(--hair);
		overflow-wrap: anywhere;
	}

	.add {
		margin-top: var(--space-2);
	}

	.confirm {
		padding-top: var(--space-2);
		border-top: 1px solid var(--hair);
	}

	.pair {
		display: flex;
		justify-content: space-between;
	}

	.actions {
		display: flex;
		flex-wrap: wrap;
		justify-content: space-between;
		gap: var(--space-1);
		margin-top: var(--space-4);
	}
</style>
