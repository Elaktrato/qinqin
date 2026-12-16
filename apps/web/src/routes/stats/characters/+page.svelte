<script lang="ts">
	// Progress → Characters (#163, #363; ProgressCharacters board, design §12 "Character map"): the map's set
	// (lib/stats/mapSet: the grading, its study levels, the characters outside only while included) grouped by level,
	// each character a stage mark (CharGrid) from the shared stage module. The head says how many are at Mature or
	// better — the overview's donut counts the same set. "Change" opens the grading sheet (GradingSheet), whose
	// choices are saved as the workspace's `masteryMap` setting. A group shows its first two rows until "Show all";
	// a stage choice or a search narrows every group. Hovering, focusing or tapping a cell shows its tip (CellTip);
	// a cell opens the character's stats page (#399; the stats page links on to the entry).
	import { profileOf, hasCharacterMap } from '#lib/languages/profiles.ts';
	import { errorText, loadErrorText } from '#lib/api/apiErrors.ts';
	import { studyLang } from '#lib/i18n/lang.ts';
	import { tick, untrack } from 'svelte';
	import { t } from '#lib/i18n/index.ts';
	import { formatNumber } from '#lib/i18n/format.ts';
	import Msg from '#lib/ui/Msg.svelte';
	import { fetchCharacters, type CharacterList } from '#lib/api/characters.ts';
	import { fetchSchemeCharacters, getSchemes } from '#lib/api/schemes.ts';
	import { levelAttributionLine } from '#lib/studycore/levelAttribution.ts';
	import type { Scheme } from '#lib/api/types.ts';
	import CellTip from '#lib/stats/map/CellTip.svelte';
	import CharGrid from '#lib/stats/map/CharGrid.svelte';
	import GradingSheet from '#lib/stats/map/GradingSheet.svelte';
	import {
		cellStates,
		filterCells,
		masteryGlyphs,
		sectionStats,
		type CellState,
		type GroupKey,
		type SchemeLevelMembers,
		type StageFilter
	} from '#lib/studycore/charGroups.ts';
	import {
		gradingOptions,
		gradingPatch,
		includeOutsidePatch,
		packOf,
		readMasteryMap,
		resolveGrading,
		studyLevelsPatch,
		type MasteryMapSettings
	} from '#lib/stats/mapGrading.ts';
	import { downCount, mapSet } from '#lib/stats/mapSet.ts';
	import { withOutsideLabel } from '#lib/stats/mapView.ts';
	import { fillMissingWrittenProgressively } from '#lib/studycore/entriesCache.ts';
	import { filterAnnouncement, sectionsFor, type TipRequest } from '#lib/studycore/mapGrid.ts';
	import { contextForData, currentContext } from '#lib/studycore/currentContext.ts';
	import type { StudyContext } from '#lib/studycore/studyContext.ts';
	import { masteryForChars } from '#lib/studycore/mastery.ts';
	import { STAGES, stageLabel } from '#lib/stages/stages.ts';
	import { DEFAULT_W } from '#lib/studycore/fsrsParams.ts';
	import { loadStudyData } from '#lib/studycore/data.ts';
	import { activeWeights } from '#lib/studycore/readModel.ts';
	import type { ReviewEvent, StudyCard } from '#lib/studycore/types.ts';
	import Button from '#lib/ui/Button.svelte';
	import InlineChoice from '#lib/ui/InlineChoice.svelte';
	import SearchField from '#lib/ui/SearchField.svelte';
	import Skeleton from '#lib/ui/Skeleton.svelte';
	import StageBar from '#lib/ui/StageBar.svelte';
	import StageKey from '#lib/ui/StageKey.svelte';
	import StateNote from '#lib/ui/StateNote.svelte';
	import { useSession } from '#lib/context/context.ts';
	const session = useSession();
	const TIP_ID = 'map-cell-tip';
	const SEARCH_DELAY_MS = 200;
	/** A group shows its first two rows of ten until "Show all". */
	const PREVIEW = 20;

	const FILTERS: { value: StageFilter; label: string }[] = [
		{ value: 'all', label: t('stats.map.filter.all') },
		{ value: 'not-started', label: stageLabel('none') },
		{ value: 'learning', label: t('stats.map.filter.learning') },
		{ value: 'learned', label: stageLabel('mastered') }
	];

	let workspaceId = $state<number | null>(null);
	let language = $state('');
	let loading = $state(true);
	let noWorkspace = $state(false);
	let loadError = $state<unknown>(null);

	let universe = $state.raw<CharacterList | null>(null);
	let schemes = $state.raw<Scheme[]>([]);
	let schemesError = $state('');
	let cards = $state.raw<StudyCard[]>([]);
	let reviews = $state.raw<ReviewEvent[]>([]);
	let weights = $state.raw<readonly number[]>(DEFAULT_W);
	let ctx = $state.raw<StudyContext>(currentContext(session.zone));
	// Cards whose legacy written snapshot could not be resolved on this visit: reported, so the map never silently
	// under-reports.
	let unresolvedCards = $state(0);

	// The grading (#163): the workspace's `masteryMap` setting (synced), shown at once while a save is in flight
	// (`optimistic`); a failed save puts the stored one back and says so.
	let optimistic = $state.raw<MasteryMapSettings | null>(null);
	let mapError = $state('');
	let saveSeq = 0;
	let sheetOpen = $state(false);
	let stageFilter = $state<StageFilter>('all');
	let queryInput = $state('');
	let query = $state('');

	// The groups showing every character ("Show all").
	let expanded = $state.raw<Set<string>>(new Set());
	let active = $state<Record<string, number>>({});
	let tip = $state.raw<TipRequest | null>(null);
	let announcement = $state('');

	// Level characters of the grading's level pack, loaded when it is chosen (held for the session).
	let members = $state.raw<{ schemeId: number; levels: SchemeLevelMembers[] } | null>(null);
	let membersLoading = $state(false);
	let membersError = $state('');

	let requestSeq = 0;
	let membersSeq = 0;
	let searchTimer: ReturnType<typeof setTimeout> | undefined;
	let announceTimer: ReturnType<typeof setTimeout> | undefined;

	/** backfillWritten keeps the first paint fast: legacy cards are folded in as each entry resolves. */
	async function backfillWritten(initial: readonly StudyCard[], seq: number): Promise<void> {
		const result = await fillMissingWrittenProgressively(session.caches.written, initial, (nextCards) => {
			if (seq !== requestSeq) return;
			cards = nextCards;
		});
		if (seq !== requestSeq) return;
		unresolvedCards = result.unresolvedCards;
	}

	async function loadSchemeList(): Promise<Scheme[]> {
		try {
			return await getSchemes(session.caches.schemeList);
		} catch (err) {
			// The built-in groupings work without the scheme list.
			schemesError = errorText(err, t('stats.map.schemesFailed'));
			return [];
		}
	}

	async function load(id: number | null, lang: string): Promise<void> {
		const seq = ++requestSeq;
		membersSeq += 1;
		loading = true;
		loadError = null;
		noWorkspace = false;
		universe = null;
		schemes = [];
		schemesError = '';
		cards = [];
		reviews = [];
		unresolvedCards = 0;
		members = null;
		membersLoading = false;
		membersError = '';
		optimistic = null;
		mapError = '';
		saveSeq += 1;
		active = {};
		expanded = new Set();
		tip = null;
		workspaceId = id;
		language = lang;

		if (id === null) {
			noWorkspace = true;
			loading = false;
			return;
		}

		try {
			// Duplicate cards arrive merged, their reviews re-pointed.
			const [list, schemeList, data] = await Promise.all([
				fetchCharacters(session.caches.characters, lang),
				loadSchemeList(),
				loadStudyData(session.study, id)
			]);
			if (seq !== requestSeq) return;
			universe = list;
			schemes = schemeList;
			cards = data.cards;
			reviews = data.reviews;
			weights = activeWeights(data);
			ctx = contextForData(session.zone, data, id);
			void backfillWritten(data.cards, seq);
		} catch (err) {
			if (seq !== requestSeq) return;
			loadError = err;
		} finally {
			if (seq === requestSeq) loading = false;
		}
	}

	function retry() {
		void load(workspaceId, language);
	}

	// The map is built from Han characters; other languages get a note instead (Progress hides the tab, but the URL
	// can still be visited).
	const notHan = $derived(
		session.workspaces.current !== null && !hasCharacterMap(session.workspaces.current.language)
	);

	// A workspace or language change loads the map again; a settings write (a new grading) does not.
	const workspaceKey = $derived(session.workspaces.current?.id ?? null);
	const workspaceLanguage = $derived(session.workspaces.current?.language ?? '');
	$effect(() => {
		const id = workspaceKey;
		const lang = workspaceLanguage;
		if (id !== null && !hasCharacterMap(lang)) {
			// Drop any in-flight load for a previous workspace.
			requestSeq++;
			loading = false;
			return;
		}
		void untrack(() => load(id, lang));
	});

	const chars = $derived(universe?.chars ?? []);
	const mapSettings = $derived(optimistic ?? readMasteryMap(session.workspaces.current?.settings));
	const gradings = $derived(gradingOptions(language, schemes));
	// The grading the map goes by: the stored one, else HSK / JLPT, else today's grouping (mapGrading.ts).
	const grading = $derived(universe === null ? null : resolveGrading(language, schemes, mapSettings));
	const gradingOption = $derived(gradings.find((option) => option.value === grading) ?? null);
	const groupKey = $derived<GroupKey | null>(gradingOption?.groupKey ?? null);
	const schemeId = $derived(gradingOption?.scheme?.id ?? null);
	const schemeMembers = $derived(schemeId !== null && members?.schemeId === schemeId ? members.levels : null);
	// The map's set: the same function the overview's donut counts with.
	const set = $derived(
		universe === null ? null : mapSet({ language, chars, schemes, settings: mapSettings, members: schemeMembers })
	);
	const levels = $derived(set?.levels ?? null);
	// While a pack's characters load, the map is empty rather than every character.
	const setChars = $derived(set?.chars ?? []);

	// One mastery pass over every glyph and variant; a cell takes the best of its forms (a card written 愛 lights 爱).
	const cellByRow = $derived.by(() => {
		const mastery = masteryForChars(masteryGlyphs(setChars), cards, reviews, new Date(), weights, ctx.clock);
		const map = new Map<(typeof setChars)[number], CellState>();
		for (const cell of cellStates(setChars, mastery)) map.set(cell.char, cell);
		return map;
	});

	const totals = $derived(sectionStats([...cellByRow.values()]));
	const down = $derived(downCount(totals.byStage));

	// The credit line of the level scheme the map shows, if any.
	const attributionLine = $derived(levelAttributionLine(gradingOption?.scheme ?? null));

	async function loadMembers(id: number): Promise<void> {
		const seq = ++membersSeq;
		membersLoading = true;
		membersError = '';
		try {
			// One request for every level: each level's characters as one string, lowest level first.
			const loaded = await fetchSchemeCharacters(session.caches.schemes, id);
			if (seq !== membersSeq) return;
			members = { schemeId: id, levels: loaded };
		} catch (err) {
			if (seq !== membersSeq) return;
			membersError = errorText(err, t('stats.map.membersFailed'));
		} finally {
			if (seq === membersSeq) membersLoading = false;
		}
	}

	$effect(() => {
		const id = schemeId;
		if (id === null) return;
		untrack(() => {
			if (members?.schemeId === id) return;
			void loadMembers(id);
		});
	});

	// Null while a pack grading's levels are loading.
	const grouping = $derived.by(() => {
		if (groupKey === null) return null;
		if (schemeMembers !== null) {
			const built = sectionsFor(setChars, groupKey, schemeMembers);
			return { ...built, sections: withOutsideLabel(built.sections, gradingOption?.label ?? '') };
		}
		if (schemeId !== null) return null;
		return sectionsFor(setChars, groupKey);
	});

	const filtering = $derived(stageFilter !== 'all' || query.trim() !== '');

	const views = $derived.by(() => {
		if (grouping === null) return [];
		return grouping.sections.map((section) => {
			const cells = section.chars.map((row) => cellByRow.get(row)!);
			const shown = filtering ? filterCells(cells, stageFilter, query) : cells;
			return { id: section.id, label: section.label, cells, shown, stats: sectionStats(cells) };
		});
	});

	const shownTotal = $derived(views.reduce((sum, view) => sum + view.shown.length, 0));
	const visibleViews = $derived(views.filter((view) => !filtering || view.shown.length > 0));
	const levelHint = $derived(universe?.stale === true || grouping?.gap === true);

	// A new grouping starts with every group at its preview; a filter shows every match.
	$effect(() => {
		void grouping;
		untrack(() => {
			expanded = new Set();
			active = {};
			tip = null;
		});
	});

	function toggleGroup(id: string): void {
		const next = new Set(expanded);
		if (next.has(id)) {
			next.delete(id);
			const kept = { ...active };
			delete kept[id];
			active = kept;
		} else next.add(id);
		expanded = next;
		tip = null;
	}

	// A filter can remove the focused cell (or its whole group); focus then falls to <body>. Put it back on that
	// group's tab stop, else on the search box.
	let focusSection: string | null = null;

	function trackFocus(event: FocusEvent) {
		const target = event.target instanceof Element ? event.target : null;
		focusSection = target?.closest<HTMLElement>('[data-section]')?.dataset.section ?? null;
	}

	$effect(() => {
		void visibleViews;
		const section = focusSection;
		if (section === null) return;
		void tick().then(() => {
			if (document.activeElement !== document.body && document.activeElement !== null) return;
			const stop = document.querySelector<HTMLElement>(`[data-section="${CSS.escape(section)}"] [tabindex="0"]`);
			(stop ?? document.getElementById('map-search'))?.focus({ preventScroll: stop === null });
		});
	});

	// Announce what a filter left, once typing settles.
	$effect(() => {
		void stageFilter;
		void query;
		void grouping;
		clearTimeout(announceTimer);
		// Not "No characters match." while the levels are still loading; the effect runs again when they arrive.
		if (untrack(() => grouping === null)) return;
		const text = untrack(() => filterAnnouncement(shownTotal, totals.total, filtering));
		// Nothing to say on the first paint, before any filter was used.
		if (untrack(() => universe === null || (!filtering && announcement === ''))) return;
		announceTimer = setTimeout(() => (announcement = text), 400);
		return () => clearTimeout(announceTimer);
	});

	function onSearchInput() {
		clearTimeout(searchTimer);
		searchTimer = setTimeout(() => (query = queryInput), SEARCH_DELAY_MS);
	}

	/** saveMap shows a change at once and saves it as one merge patch; a failed save puts the stored map back. */
	async function saveMap(next: MasteryMapSettings, patch: Record<string, unknown>): Promise<void> {
		if (workspaceId === null) return;
		const seq = ++saveSeq;
		optimistic = next;
		mapError = '';
		try {
			await session.workspaces.setSettings(workspaceId, patch);
		} catch (err) {
			if (seq === saveSeq) mapError = errorText(err, t('stats.map.saveFailed'));
		} finally {
			if (seq === saveSeq) optimistic = null;
		}
	}

	function chooseGrading(value: string): void {
		// A failed scheme load belongs to that scheme only; a late answer for it must not land on the new grading.
		membersSeq += 1;
		membersError = '';
		membersLoading = false;
		void saveMap({ ...mapSettings, grading: value }, gradingPatch(value));
	}

	function chooseOutside(on: boolean): void {
		void saveMap({ ...mapSettings, includeOutside: on }, includeOutsidePatch(on));
	}

	/** chooseLevels saves a pack's study set (level ords, never empty; the sheet keeps the last one). */
	function chooseLevels(next: number[]): void {
		const pack = packOf(grading);
		if (pack === null || levels === null || next.length === 0) return;
		const all = levels.all.map((level) => level.ord);
		const nextLevels = { ...mapSettings.levels };
		if (all.every((ord) => next.includes(ord))) delete nextLevels[pack];
		else nextLevels[pack] = all.filter((ord) => next.includes(ord));
		void saveMap({ ...mapSettings, levels: nextLevels }, studyLevelsPatch(pack, next, all));
	}

	function showTip(request: TipRequest) {
		tip = request;
	}

	function hideTip(force: boolean) {
		if (tip === null) return;
		// A popover shown for keyboard focus stays while the cell keeps it.
		if (!force && tip.via !== 'hover' && document.activeElement === tip.el) return;
		tip = null;
	}

	const langTag = $derived(studyLang(language) ?? '');
</script>

<!-- The Characters view of Progress: the layout gives the page heading and the view tabs, so headings start at h2. -->
<div class="map" onfocusin={trackFocus}>
	{#if notHan}
		<StateNote
			kind="empty"
			layout="inline"
			title={t('stats.map.notHan')}
			action={{ label: t('stats.map.seeOverview'), href: '/stats' }}
		/>
	{:else if noWorkspace}
		<StateNote kind="no-workspace" layout="inline" text={t('stats.map.noWorkspace')} />
	{:else if loadError !== null}
		<StateNote
			kind="error"
			layout="inline"
			text={loadErrorText(loadError)}
			action={{ label: t('common.action.retry'), onclick: retry }}
		/>
	{:else if loading || universe === null}
		<Skeleton shape="grid" count={3} label={t('stats.map.loading')} />
	{:else if universe.count === 0}
		<StateNote kind="empty" layout="inline" title={t('stats.map.noneTitle')}>
			<Msg key="stats.map.noneInstalled">{#snippet code(text: string)}<code>{text}</code>{/snippet}</Msg>
		</StateNote>
	{:else}
		<header class="head">
			<h2>
				{t('stats.map.head', {
					set: set?.label ?? '',
					down: formatNumber(down),
					total: formatNumber(totals.total)
				})}
			</h2>
			<Button variant="plain" type="button" onclick={() => (sheetOpen = true)} aria-haspopup="dialog">
				{t('stats.map.change')}
			</Button>
		</header>
		<StageKey stages={STAGES} label={t('stats.map.legend')} />

		<div class="controls">
			<SearchField
				id="map-search"
				label={t('stats.map.search')}
				placeholder={t('stats.map.searchPlaceholder')}
				bind:value={queryInput}
				oninput={onSearchInput}
			/>
			<InlineChoice label={t('stats.map.showStage')} hideLabel bind:value={stageFilter} options={FILTERS} />
		</div>

		{#if levelHint}
			<p class="note" role="status">
				<Msg key="stats.map.stale">{#snippet code(text: string)}<code>{text}</code>{/snippet}</Msg>
			</p>
		{/if}
		{#if unresolvedCards > 0}
			<p class="note" role="status">{t('stats.map.unresolved', { count: unresolvedCards })}</p>
		{/if}
		{#if mapError && !sheetOpen}
			<p class="error" role="alert">{mapError}</p>
		{/if}
		{#if schemesError}
			<p class="note">{schemesError}</p>
		{/if}

		<p class="visually-hidden" role="status" aria-live="polite">{announcement}</p>

		{#if membersError && schemeId !== null}
			<StateNote
				kind="error"
				layout="inline"
				text={membersError}
				action={{
					label: t('common.action.retry'),
					onclick: () => schemeId !== null && void loadMembers(schemeId)
				}}
			/>
		{:else if grouping === null}
			{#if membersLoading}<Skeleton shape="grid" count={2} label={t('stats.map.loadingLevels')} />{/if}
		{:else}
			{#if filtering && shownTotal === 0}
				<p class="note">{t('stats.map.noMatch')}</p>
			{/if}

			{#each visibleViews as view, index (view.id)}
				{@const open = filtering || expanded.has(view.id)}
				{@const cells = open ? view.shown : view.shown.slice(0, PREVIEW)}
				<section class="group" aria-labelledby="head-{view.id}">
					<div class="group-head">
						<h3 id="head-{view.id}">{view.label}</h3>
						<span class="count">
							{filtering
								? t('stats.map.shownOf', {
										shown: formatNumber(view.shown.length),
										total: formatNumber(view.stats.total)
									})
								: t('stats.map.groupDown', {
										down: formatNumber(downCount(view.stats.byStage)),
										total: formatNumber(view.stats.total)
									})}
						</span>
					</div>
					<StageBar counts={view.stats.byStage} total={view.stats.total} label={view.label} />
					<CharGrid
						sectionId={view.id}
						label={view.label}
						order={index}
						{cells}
						bind:active={() => active[view.id] ?? 0, (value) => (active[view.id] = value)}
						tipId={tip?.cell.char.i ?? null}
						tipElementId={TIP_ID}
						ontip={showTip}
						onhide={hideTip}
					/>
					{#if !filtering && view.shown.length > PREVIEW}
						<Button variant="plain" type="button" aria-expanded={open} onclick={() => toggleGroup(view.id)}>
							{open
								? t('stats.map.showFewer')
								: t('stats.map.showAll', { n: formatNumber(view.shown.length) })}
						</Button>
					{/if}
				</section>
			{/each}

			<!-- Focus sessions (#76): the study window on the weakest characters' cards. -->
			<p class="foot">
				<Button
					variant="plain"
					type="button"
					data-focus-weak
					onclick={() => session.studyModal.show({ focus: 'weak' })}
				>
					{t('stats.map.practiseWeak')}
				</Button>
			</p>
			{#if attributionLine}
				<p class="note">{attributionLine} · <a href="/sources">{t('stats.map.sources')}</a></p>
			{/if}
			{#if profileOf(language).variants}
				<p class="note">{t('stats.map.zhFoot')}</p>
			{/if}
		{/if}

		{#if gradingOption !== null && grading !== null}
			<GradingSheet
				bind:open={sheetOpen}
				gradings={gradings.map((option) => ({ value: option.value, label: option.label }))}
				{grading}
				gradingLabel={gradingOption.label}
				{levels}
				count={totals.total}
				includeOutside={mapSettings.includeOutside}
				error={mapError}
				ongrading={chooseGrading}
				onlevels={chooseLevels}
				onoutside={chooseOutside}
			/>
		{/if}
	{/if}

	<CellTip {tip} id={TIP_ID} lang={langTag} />
</div>

<style>
	.map {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--space-3);
	}
	.head {
		display: flex;
		justify-content: space-between;
		align-items: baseline;
		gap: var(--space-3);
	}
	/* The heading takes the room the action leaves and wraps; the action keeps its one line (変 / 更, #489). */
	.head h2 {
		flex: 1;
		min-width: 0;
		margin: 0;
		font-size: var(--font-size-m);
		font-weight: var(--weight-heavy);
	}
	.controls {
		display: grid;
		gap: var(--space-2);
	}
	.group {
		display: grid;
		gap: var(--space-1);
		margin-top: var(--space-2);
	}
	.group-head {
		display: flex;
		justify-content: space-between;
		align-items: baseline;
		gap: var(--space-3);
	}
	.group-head h3 {
		flex: 1;
		min-width: 0;
		margin: 0;
		font-size: var(--font-size-s);
		font-weight: var(--weight-heavy);
	}
	.count,
	.note {
		font-size: var(--font-size-xs);
		color: var(--readable-muted);
	}
	.note,
	.foot {
		margin: 0;
	}
	.error {
		margin: 0;
		color: var(--readable-bad);
	}
</style>
