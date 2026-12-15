<script lang="ts">
	// The card browser's filters (#305; v0.11.0 CardFilters board, #360): the saved filters, states, decks, card
	// types, the due choice (Any, Overdue, Today, This week, or a custom day range), lapses, leeches, levels, tags and
	// the sort. Above the table when the browser is wide, in a sheet on a phone with "Show n cards" to close it; the
	// same controls either way. Every change goes straight to the address (onchange); the day numbers on change
	// (Enter or leaving the field), not per key.
	import { t } from '#lib/i18n/index.ts';
	import {
		Button,
		CheckGrid,
		Field,
		InlineChoice,
		RadioList,
		SectionHeading,
		Select,
		Stepper,
		SwitchRow
	} from '#lib/ui/index.ts';
	import type { StudyCardKind } from '#lib/studycore/types.ts';
	import {
		BROWSE_STATES,
		DUE_PRESETS,
		SORT_KEYS,
		dueOfPreset,
		duePreset,
		emptyQuery,
		type BrowseQuery,
		type DuePreset,
		type SortKey
	} from './query';
	import { columnLabel, kindLabel, levelLabel, stateLabel } from './browseView';

	let {
		query,
		decks,
		kinds,
		levels,
		tags,
		showReading,
		onchange,
		saved = [],
		selectedSaved = '',
		savedName = null,
		onapplysaved,
		onsave,
		ondeletesaved,
		count,
		onshow
	}: {
		query: BrowseQuery;
		decks: readonly { id: string; name: string }[];
		/** The card types the workspace has. */
		kinds: readonly StudyCardKind[];
		/** The levels of the loaded entries (`scheme:level`). */
		levels: readonly string[];
		/** The tags the workspace's cards carry. */
		tags: readonly string[];
		showReading: boolean;
		onchange: (next: BrowseQuery) => void;
		/** The saved filters to choose from (the built-in leeches first). */
		saved?: readonly { id: string; name: string }[];
		selectedSaved?: string;
		/** The name of the saved filter shown now (it can be deleted), or null. */
		savedName?: string | null;
		onapplysaved?: (id: string) => void;
		onsave?: () => void;
		ondeletesaved?: () => void;
		/** How many cards the filters show. */
		count: number;
		/** On a phone: close the sheet (Show n cards). */
		onshow?: () => void;
	} = $props();

	const uid = $props.id();

	function set(patch: Partial<BrowseQuery>): void {
		onchange({ ...query, ...patch });
	}

	function intOrNull(raw: string): number | null {
		const v = raw.trim();
		return /^-?\d{1,6}$/.test(v) ? Number(v) : null;
	}

	function setDue(end: 'from' | 'to', raw: string): void {
		const value = intOrNull(raw);
		const next = { from: query.due?.from ?? null, to: query.due?.to ?? null, [end]: value };
		set({ due: next.from === null && next.to === null ? null : next });
	}

	// Custom shows the day fields; the other presets set the range.
	let custom = $state(false);
	const preset = $derived<DuePreset>(custom ? 'custom' : duePreset(query.due));
	function setPreset(value: string): void {
		custom = value === 'custom';
		if (!custom) set({ due: dueOfPreset(value as DuePreset) });
	}
	const PRESET_LABELS: Record<DuePreset, () => string> = {
		any: () => t('flashcards.browse.filter.dueAny'),
		overdue: () => t('flashcards.browse.filter.dueOverdue'),
		today: () => t('flashcards.browse.filter.dueToday'),
		week: () => t('flashcards.browse.filter.dueWeek'),
		custom: () => t('flashcards.browse.filter.dueCustom')
	};

	const sortKeys = $derived(SORT_KEYS.filter((k) => k !== 'reading' || showReading));

	function clear(): void {
		onchange({ ...emptyQuery(), q: query.q, sort: query.sort, dir: query.dir });
	}
</script>

<div class="filters">
	{#if onapplysaved}
		<section>
			<SectionHeading text={t('flashcards.browse.saved.label')} />
			<RadioList
				label={t('flashcards.browse.saved.label')}
				value={selectedSaved}
				options={saved.map((f) => ({ value: f.id, label: f.name }))}
				onchange={onapplysaved}
			/>
			<div class="links">
				{#if onsave}<Button variant="plain" onclick={onsave}>{t('flashcards.browse.saved.save')}</Button>{/if}
				{#if savedName !== null && ondeletesaved}
					<Button
						variant="plain"
						tone="danger"
						onclick={ondeletesaved}
						aria-label={t('flashcards.browse.saved.deleteNamed', { name: savedName })}
					>
						{t('flashcards.browse.saved.delete')}
					</Button>
				{/if}
			</div>
		</section>
	{/if}

	<section>
		<SectionHeading text={t('flashcards.browse.filter.state')} />
		<CheckGrid
			label={t('flashcards.browse.filter.state')}
			values={[...query.states]}
			options={BROWSE_STATES.map((state) => ({ value: state, label: stateLabel(state) }))}
			onchange={(values) => set({ states: BROWSE_STATES.filter((s) => values.includes(s)) })}
		/>
		<InlineChoice
			label={t('flashcards.browse.filter.due')}
			value={preset}
			options={DUE_PRESETS.map((p) => ({ value: p, label: PRESET_LABELS[p]() }))}
			onchange={setPreset}
		/>
		{#if preset === 'custom'}
			<div class="pair">
				<Field
					label={t('flashcards.browse.filter.dueFrom')}
					type="number"
					inputmode="numeric"
					step="1"
					value={String(query.due?.from ?? '')}
					aria-describedby={`${uid}-due-hint`}
					onchange={(e) => setDue('from', (e.currentTarget as HTMLInputElement).value)}
				/>
				<Field
					label={t('flashcards.browse.filter.dueTo')}
					type="number"
					inputmode="numeric"
					step="1"
					value={String(query.due?.to ?? '')}
					aria-describedby={`${uid}-due-hint`}
					onchange={(e) => setDue('to', (e.currentTarget as HTMLInputElement).value)}
				/>
			</div>
			<p class="hint" id={`${uid}-due-hint`}>{t('flashcards.browse.filter.dueHint')}</p>
		{/if}
		<Stepper
			label={t('flashcards.browse.filter.lapsesAtLeastRow')}
			value={query.lapses ?? 0}
			min={0}
			max={99}
			lessLabel={t('settings.deckLimits.less')}
			moreLabel={t('settings.deckLimits.more')}
			onchange={(n) => set({ lapses: n >= 1 ? n : null })}
		/>
		<SwitchRow
			label={t('flashcards.browse.filter.leech')}
			checked={query.leech}
			onchange={(on) => set({ leech: on })}
		/>
	</section>

	{#if decks.length > 1}
		<section>
			<SectionHeading text={t('flashcards.browse.filter.deck')} />
			<CheckGrid
				label={t('flashcards.browse.filter.deck')}
				values={[...query.decks]}
				options={decks.map((d) => ({ value: d.id, label: d.name }))}
				onchange={(values) => set({ decks: decks.map((d) => d.id).filter((id) => values.includes(id)) })}
			/>
		</section>
	{/if}

	{#if kinds.length > 1}
		<section>
			<SectionHeading text={t('flashcards.browse.filter.kind')} />
			<CheckGrid
				label={t('flashcards.browse.filter.kind')}
				values={[...query.kinds]}
				options={kinds.map((k) => ({ value: k, label: kindLabel(k) }))}
				onchange={(values) => set({ kinds: kinds.filter((k) => values.includes(k)) })}
			/>
		</section>
	{/if}

	{#if levels.length > 0}
		<section>
			<SectionHeading text={t('flashcards.browse.filter.level')} />
			<CheckGrid
				label={t('flashcards.browse.filter.level')}
				values={[...query.levels]}
				options={levels.map((l) => ({ value: l, label: levelLabel(l) }))}
				onchange={(values) => set({ levels: levels.filter((l) => values.includes(l)) })}
			/>
		</section>
	{/if}

	{#if tags.length > 0 || query.tags.length > 0}
		{@const all = [...new Set([...tags, ...query.tags])]}
		<section>
			<SectionHeading text={t('flashcards.browse.filter.tags')} />
			<CheckGrid
				label={t('flashcards.browse.filter.tags')}
				values={all.filter((tag) => query.tags.some((q) => q.toLowerCase() === tag.toLowerCase()))}
				options={all.map((tag) => ({ value: tag, label: tag }))}
				onchange={(values) => set({ tags: values })}
			/>
		</section>
	{/if}

	<section class="sorting">
		<SectionHeading text={t('flashcards.browse.filter.sort')} />
		<Select
			label={t('flashcards.browse.filter.sortBy')}
			value={query.sort}
			onchange={(e) => set({ sort: (e.currentTarget as HTMLSelectElement).value as SortKey })}
			options={sortKeys.map((k) => ({ value: k, label: columnLabel(k) }))}
		/>
		<InlineChoice
			label={t('flashcards.browse.filter.order')}
			value={query.dir}
			options={[
				{ value: 'asc', label: t('flashcards.browse.filter.asc') },
				{ value: 'desc', label: t('flashcards.browse.filter.desc') }
			]}
			onchange={(dir) => set({ dir: dir === 'asc' ? 'asc' : 'desc' })}
		/>
	</section>

	<div class="actions">
		{#if onshow}
			<Button variant="primary" wide onclick={onshow}>{t('flashcards.browse.filter.show', { count })}</Button>
		{/if}
		<Button variant="plain" onclick={clear}>{t('flashcards.browse.filter.clear')}</Button>
	</div>
</div>

<style>
	.filters {
		display: grid;
		gap: var(--space-4);
		min-width: 0;
	}

	.links {
		display: flex;
		flex-wrap: wrap;
		justify-content: space-between;
		gap: var(--space-1);
	}

	.pair {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: var(--space-3);
		margin-top: var(--space-2);
	}

	.hint {
		margin: var(--space-1) 0 0;
		font-size: var(--font-size-label);
		color: var(--readable-muted);
	}

	.sorting {
		display: grid;
		gap: var(--space-2);
	}
	/* The gap and the heading's margin make its 1rem step to the select. */
	.sorting > :global(.section-heading) {
		margin-bottom: var(--space-2);
	}

	.actions {
		display: grid;
		justify-items: center;
		gap: var(--space-1);
	}
</style>
