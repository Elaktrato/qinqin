<script lang="ts">
	// The card browser's list (#305): only the rows in view (and a margin) are
	// in the DOM, so 20,000 cards scroll like 20. One structure, two layouts:
	// a table with sortable column headers when the browser is wide, two-line
	// rows on a phone (the sort is in the filters there). A row opens its card;
	// in selection mode (a long press, or the Select button) a tap toggles it
	// and every row shows a checkbox; Shift-click selects a range.
	import { tick } from 'svelte';
	import { t } from '#lib/i18n/index.ts';
	import { studyLang, wordReadingLang } from '#lib/i18n/lang.ts';
	import { Tag } from '#lib/ui/index.ts';
	import type { RomanisationView } from '#lib/languages/useRomanisation.ts';
	import type { BrowseRow } from './browseRows';
	import type { SortDir, SortKey } from './query';
	import { columnLabel, dueText, intervalText, kindLabel, lastText, levelLabel, type DayEnv } from './browseView';

	let {
		rows,
		wide,
		selecting,
		selected,
		language,
		roman,
		dayEnv,
		deckName,
		sort,
		dir,
		showReading,
		onsort,
		onopen,
		ontoggle,
		onlongpress
	}: {
		rows: readonly BrowseRow[];
		wide: boolean;
		selecting: boolean;
		selected: ReadonlySet<string>;
		language: string;
		roman: RomanisationView;
		dayEnv: DayEnv;
		deckName: (id: string) => string;
		sort: SortKey;
		dir: SortDir;
		/** False when every reading is hidden romanisation: the column goes. */
		showReading: boolean;
		onsort: (key: SortKey) => void;
		onopen: (row: BrowseRow) => void;
		ontoggle: (row: BrowseRow, index: number, range: boolean) => void;
		onlongpress: (row: BrowseRow, index: number) => void;
	} = $props();

	const COLUMNS: readonly SortKey[] = [
		'written',
		'reading',
		'kind',
		'deck',
		'due',
		'interval',
		'lapses',
		'last',
		'level',
		'tags'
	];
	const columns = $derived(COLUMNS.filter((c) => c !== 'reading' || showReading));
	const WIDTHS: Record<SortKey, string> = {
		added: '6rem',
		written: 'minmax(7rem, 1.4fr)',
		reading: 'minmax(6rem, 1fr)',
		kind: '6.5rem',
		deck: 'minmax(6rem, 1fr)',
		due: '6.5rem',
		interval: '5rem',
		lapses: '5.5rem',
		last: '9rem',
		level: '6rem',
		tags: 'minmax(5rem, 1fr)'
	};
	const template = $derived(['2.25rem', ...columns.map((c) => WIDTHS[c])].join(' '));

	const rowHeight = $derived(wide ? 44 : 72);
	const MARGIN = 12;
	let viewport = $state<HTMLDivElement>();
	let scrollTop = $state(0);
	let height = $state(480);
	const first = $derived(Math.max(0, Math.floor(scrollTop / rowHeight) - MARGIN));
	const last = $derived(Math.min(rows.length, Math.ceil((scrollTop + height) / rowHeight) + MARGIN));
	const slice = $derived(rows.slice(first, last));

	// The viewport's height (no ResizeObserver: the WebView shell and jsdom lack it in places).
	function measure(): void {
		if (viewport && viewport.clientHeight > 0) height = viewport.clientHeight;
	}
	$effect(() => {
		if (!viewport) return;
		measure();
		window.addEventListener('resize', measure);
		return () => window.removeEventListener('resize', measure);
	});

	// A new filter starts at the top.
	let lastRows: readonly BrowseRow[] | null = null;
	$effect(() => {
		if (rows !== lastRows && lastRows !== null && viewport) {
			if (rows.length * rowHeight < scrollTop + height) {
				viewport.scrollTop = 0;
				scrollTop = 0;
			}
		}
		lastRows = rows;
	});

	function decksOf(row: BrowseRow): string {
		return row.card.deckIds.map(deckName).join(', ');
	}

	function ariaSort(key: SortKey): 'ascending' | 'descending' | 'none' {
		return sort !== key ? 'none' : dir === 'asc' ? 'ascending' : 'descending';
	}

	// ---- long press: 500 ms without moving more than 10 px ----------------------------------------
	const LONG_MS = 500;
	let press: {
		id: number;
		x: number;
		y: number;
		timer: ReturnType<typeof setTimeout>;
		row: BrowseRow;
		index: number;
	} | null = null;
	let pressed = false;

	function down(event: PointerEvent, row: BrowseRow, index: number): void {
		if (event.button !== 0 || event.isPrimary === false) return;
		cancel();
		pressed = false;
		press = {
			id: event.pointerId,
			x: event.clientX,
			y: event.clientY,
			row,
			index,
			timer: setTimeout(() => {
				pressed = true;
				onlongpress(row, index);
				press = null;
			}, LONG_MS)
		};
	}

	function downAt(event: PointerEvent): void {
		const el = (event.target as Element | null)?.closest<HTMLElement>('[data-index]');
		// The checkbox toggles on its own; a long press starts on the rest of the row.
		if (!el || (event.target as Element).closest('input')) return;
		const index = Number(el.dataset.index);
		const row = rows[index];
		if (row !== undefined) down(event, row, index);
	}

	let spacer = $state<HTMLDivElement>();
	$effect(() => {
		const el = spacer;
		if (!el) return;
		const menu = (e: Event): void => {
			if (press !== null || pressed) e.preventDefault();
		};
		el.addEventListener('pointerdown', downAt);
		el.addEventListener('pointermove', move);
		for (const type of ['pointerup', 'pointercancel', 'pointerleave'] as const) el.addEventListener(type, cancel);
		el.addEventListener('contextmenu', menu);
		return () => {
			el.removeEventListener('pointerdown', downAt);
			el.removeEventListener('pointermove', move);
			for (const type of ['pointerup', 'pointercancel', 'pointerleave'] as const)
				el.removeEventListener(type, cancel);
			el.removeEventListener('contextmenu', menu);
		};
	});

	function move(event: PointerEvent): void {
		if (press === null || event.pointerId !== press.id) return;
		if (Math.hypot(event.clientX - press.x, event.clientY - press.y) > 10) cancel();
	}

	function cancel(): void {
		if (press !== null) clearTimeout(press.timer);
		press = null;
	}

	function activate(event: MouseEvent, row: BrowseRow, index: number): void {
		// The click that ends a long press only selected the row.
		if (pressed) {
			pressed = false;
			event.preventDefault();
			return;
		}
		if (selecting) ontoggle(row, index, event.shiftKey);
		else onopen(row);
	}

	function toggleBox(event: MouseEvent, row: BrowseRow, index: number): void {
		ontoggle(row, index, event.shiftKey);
		const input = event.currentTarget as HTMLInputElement;
		void tick().then(() => (input.checked = selected.has(row.card.id)));
	}

	/** scrollToRow keeps the focused row in view (keyboard paging). */
	export function scrollToRow(index: number): void {
		if (!viewport) return;
		const top = index * rowHeight;
		if (top < viewport.scrollTop) viewport.scrollTop = top;
		else if (top + rowHeight > viewport.scrollTop + viewport.clientHeight)
			viewport.scrollTop = top + rowHeight - viewport.clientHeight;
	}

	function rowKey(event: KeyboardEvent, index: number): void {
		const step = event.key === 'ArrowDown' ? 1 : event.key === 'ArrowUp' ? -1 : 0;
		if (step === 0) return;
		const next = index + step;
		if (next < 0 || next >= rows.length) return;
		event.preventDefault();
		scrollToRow(next);
		void tick().then(() => viewport?.querySelector<HTMLElement>(`[data-index="${next}"] .open`)?.focus());
	}
</script>

<div
	class="table"
	class:wide
	role="table"
	aria-label={t('flashcards.browse.listLabel')}
	aria-rowcount={rows.length + 1}
>
	<div class="scroller">
		{#if wide}
			<div role="rowgroup" class="head">
				<div role="row" aria-rowindex={1} class="grid" class:selecting style:grid-template-columns={template}>
					<span role="columnheader" class="check">
						<span class="sr-only">{t('flashcards.browse.col.select')}</span>
					</span>
					{#each columns as key (key)}
						<span role="columnheader" aria-sort={ariaSort(key)} class={`c-${key}`}>
							<button type="button" class="sort" onclick={() => onsort(key)}>
								{columnLabel(key)}
								<span aria-hidden="true" class="arrow">
									{sort === key ? (dir === 'asc' ? '▲' : '▼') : ''}
								</span>
							</button>
						</span>
					{/each}
				</div>
			</div>
		{/if}
		<div
			class="viewport"
			role="rowgroup"
			bind:this={viewport}
			onscroll={() => {
				scrollTop = viewport?.scrollTop ?? 0;
				measure();
			}}
		>
			<!-- Long press: the pointer listeners sit here once for every row (downAt finds the row). -->
			<div class="spacer" role="presentation" bind:this={spacer} style:height={`${rows.length * rowHeight}px`}>
				{#each slice as row, i (row.card.id)}
					{@const index = first + i}
					{@const picked = selected.has(row.card.id)}
					<div
						role="row"
						aria-rowindex={index + 2}
						data-index={index}
						class="row"
						class:grid={wide}
						class:selecting
						class:picked
						style:transform={`translateY(${index * rowHeight}px)`}
						style:height={`${rowHeight}px`}
						style:grid-template-columns={wide ? template : undefined}
					>
						<span role="cell" class="check">
							{#if selecting || wide}
								<input
									type="checkbox"
									checked={picked}
									aria-label={t('flashcards.browse.selectRow', { word: row.written })}
									onclick={(e) => toggleBox(e, row, index)}
								/>
							{/if}
						</span>
						{#if wide}
							<span role="cell" class="c-written">
								<button
									type="button"
									class="open word"
									lang={studyLang(language)}
									onclick={(e) => activate(e, row, index)}
									onkeydown={(e) => rowKey(e, index)}
								>
									{row.written}
								</button>
								{#if row.suspended}<Tag>{t('flashcards.browse.state.suspended')}</Tag>{/if}
							</span>
							{#if showReading}
								<span role="cell" class="c-reading muted" lang={wordReadingLang(language)}>
									{roman.text(row.reading, language)}
								</span>
							{/if}
							<span role="cell" class="c-kind">{kindLabel(row.card.kind)}</span>
							<span role="cell" class="c-deck muted">{decksOf(row)}</span>
							<span role="cell" class="c-due">{dueText(row, dayEnv)}</span>
							<span role="cell" class="c-interval muted">{intervalText(row.intervalDays)}</span>
							<span role="cell" class="c-lapses">{row.lapses}</span>
							<span role="cell" class="c-last muted">{lastText(row, dayEnv)}</span>
							<span role="cell" class="c-level muted">
								{row.levels.length > 0 ? levelLabel(row.levels[0]) : ''}
							</span>
							<span role="cell" class="c-tags muted">{(row.card.tags ?? []).join(' ')}</span>
						{:else}
							<span role="cell" class="body">
								<button
									type="button"
									class="open"
									onclick={(e) => activate(e, row, index)}
									onkeydown={(e) => rowKey(e, index)}
								>
									<span class="line">
										<span class="word" lang={studyLang(language)}>{row.written}</span>
										{#if showReading}
											<span class="muted reading" lang={wordReadingLang(language)}>
												{roman.text(row.reading, language)}
											</span>
										{/if}
										<span class="due">{dueText(row, dayEnv)}</span>
									</span>
									<span class="line muted small">
										<span class="meta">{kindLabel(row.card.kind)} · {decksOf(row)}</span>
										{#if row.lapses > 0}<span class="nowrap">
												{t('flashcards.browse.lapsesShort', { count: row.lapses })}
											</span>{/if}
										{#if row.suspended}<span class="flag">
												{t('flashcards.browse.state.suspended')}
											</span>{/if}
									</span>
								</button>
							</span>
						{/if}
					</div>
				{/each}
			</div>
		</div>
	</div>
</div>

<style>
	.table {
		border-top: 1px solid var(--hair);
	}

	.scroller {
		overflow-x: auto;
	}

	.wide .scroller > * {
		min-width: 62rem;
	}

	.viewport {
		position: relative;
		height: min(70dvh, 44rem);
		overflow-y: auto;
		overscroll-behavior: contain;
	}

	.spacer {
		position: relative;
	}

	.row {
		position: absolute;
		inset-inline: 0;
		top: 0;
		display: flex;
		align-items: center;
		gap: 0.5rem;
		border-bottom: 1px solid var(--hair);
		box-sizing: border-box;
		padding-inline: 0.25rem;
		user-select: none;
		-webkit-touch-callout: none;
	}

	.row.picked {
		background: var(--primary-wash);
	}

	.grid {
		display: grid;
		align-items: center;
		gap: 0 0.5rem;
	}

	.head .grid {
		min-height: 2.5rem;
		border-bottom: 1px solid var(--hair);
		font-size: 0.85rem;
		padding-inline: 0.25rem;
	}

	.sort {
		background: none;
		border: none;
		color: inherit;
		font: inherit;
		font-weight: 600;
		padding: 0.25rem 0;
		min-height: 2.25rem;
		cursor: pointer;
		text-align: start;
	}

	.arrow {
		font-size: 0.7rem;
	}

	.check {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		width: 2.25rem;
		flex: none;
	}

	.row:not(.selecting):not(.grid) .check {
		display: none;
	}

	.check input {
		width: 1.25rem;
		height: 1.25rem;
	}

	.grid > span {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		min-width: 0;
	}

	.body {
		flex: 1;
		min-width: 0;
		height: 100%;
	}

	.open {
		background: none;
		border: none;
		color: inherit;
		font: inherit;
		text-align: start;
		cursor: pointer;
		padding: 0;
	}

	.body .open {
		display: flex;
		flex-direction: column;
		justify-content: center;
		gap: 0.2rem;
		width: 100%;
		height: 100%;
	}

	.line {
		display: flex;
		align-items: baseline;
		gap: 0.5rem;
		min-width: 0;
		width: 100%;
	}

	.word {
		font-family: var(--font-hanzi);
		font-size: var(--font-size-lg, 1.15rem);
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}

	.c-written {
		display: flex;
		align-items: center;
		gap: 0.4rem;
	}

	.reading,
	.meta {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		min-width: 0;
	}

	.due {
		margin-inline-start: auto;
		white-space: nowrap;
		font-size: 0.85rem;
	}

	.muted {
		color: var(--readable-muted);
	}

	.small {
		font-size: 0.85rem;
	}

	.nowrap {
		white-space: nowrap;
	}

	.flag {
		color: var(--readable-muted);
		font-style: italic;
		white-space: nowrap;
	}
</style>
