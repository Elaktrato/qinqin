<script lang="ts">
	// The card browser's filters (#305): decks, card types, states, the due
	// range, lapses, levels, tags and the sort. Above the table when the
	// browser is wide, in a sheet on a phone; the same controls either way.
	// Every change goes straight to the address (onchange); numbers on change
	// (Enter or leaving the field), not per key.
	import { t } from '#lib/i18n/index.ts';
	import { Button, Select } from '#lib/ui/index.ts';
	import type { StudyCardKind } from '#lib/studycore/types.ts';
	import { BROWSE_STATES, SORT_KEYS, emptyQuery, type BrowseQuery, type SortKey } from './query';
	import { columnLabel, kindLabel, levelLabel, stateLabel } from './browseView';

	let {
		query,
		decks,
		kinds,
		levels,
		tags,
		showReading,
		onchange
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
	} = $props();

	const uid = $props.id();

	function toggle<T>(list: readonly T[], value: T): T[] {
		return list.includes(value) ? list.filter((v) => v !== value) : [...list, value];
	}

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

	function setLapses(raw: string): void {
		const value = intOrNull(raw);
		set({ lapses: value !== null && value >= 1 ? value : null });
	}

	const sortKeys = $derived(SORT_KEYS.filter((k) => k !== 'reading' || showReading));

	function clear(): void {
		onchange({ ...emptyQuery(), q: query.q, sort: query.sort, dir: query.dir });
	}
</script>

<div class="filters">
	<fieldset>
		<legend>{t('flashcards.browse.filter.deck')}</legend>
		{#each decks as deck (deck.id)}
			<label class="check"
				><input type="checkbox" checked={query.decks.includes(deck.id)} onchange={() => set({ decks: toggle(query.decks, deck.id) })} />
				{deck.name}</label
			>
		{/each}
	</fieldset>

	<fieldset>
		<legend>{t('flashcards.browse.filter.kind')}</legend>
		{#each kinds as kind (kind)}
			<label class="check"
				><input type="checkbox" checked={query.kinds.includes(kind)} onchange={() => set({ kinds: toggle(query.kinds, kind) })} />
				{kindLabel(kind)}</label
			>
		{/each}
	</fieldset>

	<fieldset>
		<legend>{t('flashcards.browse.filter.state')}</legend>
		{#each BROWSE_STATES as state (state)}
			<label class="check"
				><input type="checkbox" checked={query.states.includes(state)} onchange={() => set({ states: toggle(query.states, state) })} />
				{stateLabel(state)}</label
			>
		{/each}
	</fieldset>

	<fieldset>
		<legend>{t('flashcards.browse.filter.due')}</legend>
		<div class="pair">
			<label class="num" for={`${uid}-from`}>{t('flashcards.browse.filter.dueFrom')}</label>
			<input
				id={`${uid}-from`}
				type="number"
				inputmode="numeric"
				step="1"
				value={query.due?.from ?? ''}
				aria-describedby={`${uid}-due-hint`}
				onchange={(e) => setDue('from', e.currentTarget.value)}
			/>
			<label class="num" for={`${uid}-to`}>{t('flashcards.browse.filter.dueTo')}</label>
			<input
				id={`${uid}-to`}
				type="number"
				inputmode="numeric"
				step="1"
				value={query.due?.to ?? ''}
				aria-describedby={`${uid}-due-hint`}
				onchange={(e) => setDue('to', e.currentTarget.value)}
			/>
		</div>
		<p class="hint" id={`${uid}-due-hint`}>{t('flashcards.browse.filter.dueHint')}</p>
	</fieldset>

	<fieldset>
		<legend>{t('flashcards.browse.filter.lapses')}</legend>
		<label class="num" for={`${uid}-lapses`}>{t('flashcards.browse.filter.lapsesAtLeast')}</label>
		<input
			id={`${uid}-lapses`}
			type="number"
			inputmode="numeric"
			min="1"
			step="1"
			value={query.lapses ?? ''}
			onchange={(e) => setLapses(e.currentTarget.value)}
		/>
		<label class="check"
			><input type="checkbox" checked={query.leech} onchange={() => set({ leech: !query.leech })} data-leech-filter />
			{t('flashcards.browse.filter.leech')}</label
		>
	</fieldset>

	{#if levels.length > 0}
		<fieldset>
			<legend>{t('flashcards.browse.filter.level')}</legend>
			{#each levels as level (level)}
				<label class="check"
					><input type="checkbox" checked={query.levels.includes(level)} onchange={() => set({ levels: toggle(query.levels, level) })} />
					{levelLabel(level)}</label
				>
			{/each}
		</fieldset>
	{/if}

	{#if tags.length > 0 || query.tags.length > 0}
		<fieldset>
			<legend>{t('flashcards.browse.filter.tags')}</legend>
			{#each [...new Set([...tags, ...query.tags])] as tag (tag)}
				<label class="check"
					><input
						type="checkbox"
						checked={query.tags.some((q) => q.toLowerCase() === tag.toLowerCase())}
						onchange={() =>
							set({
								tags: query.tags.some((q) => q.toLowerCase() === tag.toLowerCase())
									? query.tags.filter((q) => q.toLowerCase() !== tag.toLowerCase())
									: [...query.tags, tag]
							})}
					/>
					{tag}</label
				>
			{/each}
		</fieldset>
	{/if}

	<fieldset class="sorting">
		<legend>{t('flashcards.browse.filter.sort')}</legend>
		<Select
			label={t('flashcards.browse.filter.sortBy')}
			value={query.sort}
			onchange={(e) => set({ sort: (e.currentTarget as HTMLSelectElement).value as SortKey })}
			options={sortKeys.map((k) => ({ value: k, label: columnLabel(k) }))}
		/>
		<Select
			label={t('flashcards.browse.filter.order')}
			value={query.dir}
			onchange={(e) => set({ dir: (e.currentTarget as HTMLSelectElement).value === 'asc' ? 'asc' : 'desc' })}
			options={[
				{ value: 'asc', label: t('flashcards.browse.filter.asc') },
				{ value: 'desc', label: t('flashcards.browse.filter.desc') }
			]}
		/>
	</fieldset>

	<div class="actions">
		<Button onclick={clear}>{t('flashcards.browse.filter.clear')}</Button>
	</div>
</div>

<style>
	.filters {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(min(100%, 13rem), 1fr));
		gap: 0.75rem 1.25rem;
	}

	fieldset {
		border: none;
		margin: 0;
		padding: 0;
		min-width: 0;
		display: flex;
		flex-direction: column;
		gap: 0.1rem;
	}

	legend {
		font-weight: 600;
		font-size: 0.9rem;
		padding: 0 0 0.25rem;
	}

	.check {
		display: flex;
		align-items: center;
		gap: 0.5rem;
		min-height: 2.75rem;
		overflow-wrap: anywhere;
	}

	.check input {
		width: 1.2rem;
		height: 1.2rem;
		flex: none;
	}

	.pair {
		display: grid;
		grid-template-columns: auto minmax(0, 6rem);
		align-items: center;
		gap: 0.4rem 0.6rem;
	}

	.num {
		font-size: 0.9rem;
	}

	input[type='number'] {
		min-height: 2.75rem;
		max-width: 8rem;
		font: inherit;
		background: transparent;
		color: inherit;
		border: none;
		border-bottom: 1px solid var(--hair);
	}

	.hint {
		margin: 0.25rem 0 0;
		font-size: 0.8rem;
		color: var(--readable-muted);
	}

	.actions {
		display: flex;
		align-items: end;
	}
</style>
