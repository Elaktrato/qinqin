<script lang="ts">
	// One card in the card browser (#305): its entry, decks and tags, its
	// suspension, its schedule and its review history (the reviews before a
	// reset marked). Suspend, Unsuspend, Reset and the tags act on this card
	// through the browser's bulk commands, so they are undoable from its toast.
	import { t } from '#lib/i18n/index.ts';
	import { formatDateTime, formatDay, formatNumber } from '#lib/i18n/format.ts';
	import { studyLang, wordReadingLang } from '#lib/i18n/lang.ts';
	import { Button, Chip, Field } from '#lib/ui/index.ts';
	import type { RomanisationView } from '#lib/languages/useRomanisation.ts';
	import { normalizeTag } from '#lib/studycore/tags.ts';
	import type { BrowseRow } from './browseRows';
	import type { HistoryLine } from './cardHistory';
	import { dueText, gradeLabel, intervalText, kindLabel, lastText, levelLabel, stateLabel, type DayEnv } from './browseView';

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
		onuntag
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

	const reading = $derived(roman.text(row.reading, language));
	const days = (n: number): string => formatNumber(n, { maximumFractionDigits: 1 });
	/** A day count for a plural message: one decimal, as the number it is (1 day, 1.5 days). */
	const dayCount = (n: number): number => Math.round(n * 10) / 10;
</script>

<div class="panel">
	<p class="lead">
		<span class="word" lang={studyLang(language)}>{row.written}</span>
		{#if reading !== ''}<span class="muted" lang={wordReadingLang(language)}>{reading}</span>{/if}
	</p>
	<p><a href={`/entry/${row.card.entryId}`}>{t('flashcards.browse.panel.openEntry')}</a></p>

	<dl class="facts">
		<dt>{t('flashcards.browse.col.kind')}</dt>
		<dd>{kindLabel(row.card.kind)}</dd>
		<dt>{t('flashcards.browse.panel.decks')}</dt>
		<dd>{row.card.deckIds.map(deckName).join(', ')}</dd>
		{#if row.levels.length > 0}
			<dt>{t('flashcards.browse.col.level')}</dt>
			<dd>{row.levels.map(levelLabel).join(', ')}</dd>
		{/if}
		<dt>{t('flashcards.browse.panel.state')}</dt>
		<dd>
			{stateLabel(cardState)}
			{#if row.card.suspended}
				<span class="muted">{t('flashcards.browse.panel.suspendedSince', { day: formatDay(dayEnv.dayOf(Date.parse(row.card.suspended.at))) })}</span>
			{/if}
		</dd>
	</dl>

	<div class="actions">
		{#if row.suspended}
			<Button disabled={busy} onclick={onunsuspend}>{t('entry.cards.unsuspend')}</Button>
		{:else}
			<Button disabled={busy} onclick={onsuspend}>{t('entry.cards.suspend')}</Button>
		{/if}
		<Button disabled={busy || row.reviews === 0} onclick={() => (confirmingReset = true)}>{t('flashcards.browse.panel.reset')}</Button>
	</div>
	{#if confirmingReset}
		<div class="confirm" role="group" aria-label={t('flashcards.browse.reset.title')}>
			<p>{t('flashcards.browse.reset.text', { count: 1 })}</p>
			<Button
				variant="primary"
				disabled={busy}
				onclick={() => {
					confirmingReset = false;
					onreset();
				}}>{t('flashcards.browse.reset.confirm', { count: 1 })}</Button
			>
			<Button onclick={() => (confirmingReset = false)}>{t('common.action.cancel')}</Button>
		</div>
	{/if}

	<section aria-labelledby={`${uid}-tags`}>
		<h3 id={`${uid}-tags`}>{t('flashcards.browse.col.tags')}</h3>
		{#if (row.card.tags ?? []).length === 0}
			<p class="muted">{t('flashcards.browse.panel.noTags')}</p>
		{:else}
			<ul class="tags">
				{#each row.card.tags ?? [] as name (name)}
					<li>
						<Chip>{name}</Chip>
						<Button disabled={busy} aria-label={t('flashcards.browse.panel.removeTag', { tag: name })} onclick={() => onuntag(name)}
							>{t('common.action.remove')}</Button
						>
					</li>
				{/each}
			</ul>
		{/if}
		<form class="add" onsubmit={addTag}>
			<Field label={t('flashcards.browse.tag.label')} bind:value={tag} hint={t('flashcards.browse.tag.hint')} error={tagError} autocomplete="off" />
			<Button type="submit" disabled={busy || tag.trim() === ''}>{t('flashcards.browse.panel.addTag')}</Button>
		</form>
	</section>

	<section aria-labelledby={`${uid}-schedule`}>
		<h3 id={`${uid}-schedule`}>{t('flashcards.browse.panel.schedule')}</h3>
		<dl class="facts">
			<dt>{t('flashcards.browse.col.due')}</dt>
			<dd>{dueText(row, dayEnv)}</dd>
			{#if row.intervalDays !== null}
				<dt>{t('flashcards.browse.col.interval')}</dt>
				<dd>{intervalText(row.intervalDays)}</dd>
			{/if}
			{#if row.schedule !== null}
				<dt>{t('flashcards.browse.panel.stability')}</dt>
				<dd>{t('flashcards.browse.panel.days', { count: dayCount(row.schedule.stability) })}</dd>
				<dt>{t('flashcards.browse.panel.difficulty')}</dt>
				<dd>{days(row.schedule.difficulty)}</dd>
			{/if}
			<dt>{t('flashcards.browse.panel.reviews')}</dt>
			<dd>{row.reviews}</dd>
			<dt>{t('flashcards.browse.col.lapses')}</dt>
			<dd>{row.lapses}</dd>
			{#if row.lastMs !== null}
				<dt>{t('flashcards.browse.col.last')}</dt>
				<dd>{lastText(row, dayEnv)}</dd>
			{/if}
		</dl>
	</section>

	<section aria-labelledby={`${uid}-history`}>
		<h3 id={`${uid}-history`}>{t('flashcards.browse.panel.history')}</h3>
		{#if history.length === 0}
			<p class="muted">{t('flashcards.browse.panel.noHistory')}</p>
		{:else}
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
								{#if line.beforeReset}<span class="muted small">{t('flashcards.browse.panel.beforeReset')}</span>{/if}
							</td>
							<td>{gradeLabel(line.grade)}</td>
							<td>{intervalText(line.intervalDays)}</td>
						</tr>
					{/each}
				</tbody>
			</table>
		{/if}
	</section>
</div>

<style>
	.panel {
		display: grid;
		gap: 0.5rem;
		min-width: 0;
	}

	.lead {
		display: flex;
		flex-wrap: wrap;
		align-items: baseline;
		gap: 0.6rem;
		margin: 0;
	}

	.word {
		font-family: var(--font-hanzi);
		font-size: var(--font-size-xl);
	}

	p {
		margin: 0;
	}

	h3 {
		font-size: 1rem;
		margin: 0.75rem 0 0.25rem;
	}

	.facts {
		display: grid;
		grid-template-columns: max-content minmax(0, 1fr);
		gap: 0.25rem 1rem;
		margin: 0;
	}

	dt {
		color: var(--readable-muted);
	}

	dd {
		margin: 0;
		overflow-wrap: anywhere;
	}

	.actions,
	.confirm {
		display: flex;
		flex-wrap: wrap;
		gap: 0.5rem;
		align-items: center;
	}

	.confirm {
		border-top: 1px solid var(--hair);
		padding-top: 0.5rem;
	}

	.confirm p {
		flex-basis: 100%;
	}

	.tags {
		list-style: none;
		padding: 0;
		margin: 0;
		display: flex;
		flex-wrap: wrap;
		gap: 0.25rem 0.75rem;
	}

	.tags li {
		display: inline-flex;
		align-items: center;
		gap: 0.25rem;
	}

	.add {
		display: flex;
		flex-wrap: wrap;
		align-items: end;
		gap: 0.5rem;
	}

	.add :global(.field) {
		flex: 1 1 10rem;
	}

	.history {
		border-collapse: collapse;
		width: 100%;
		font-size: 0.9rem;
	}

	.history th,
	.history td {
		text-align: start;
		padding: 0.3rem 0.4rem 0.3rem 0;
		border-bottom: 1px solid var(--hair);
		vertical-align: top;
	}

	.history tr.old td {
		color: var(--readable-muted);
	}

	.muted {
		color: var(--readable-muted);
	}

	.small {
		display: block;
		font-size: 0.8rem;
	}
</style>
