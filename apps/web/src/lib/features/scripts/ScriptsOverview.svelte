<script lang="ts">
	// One writing system: its progress, the practice modes and the chart. A cell opens its letter in a sheet (sound,
	// stage, key, notes, Write it: the ScriptsLetter board); Hangul also links to how a syllable block is built.
	import { t } from '#lib/i18n/index.ts';
	import { useSession } from '#lib/context/context.ts';
	import { fetchStrokeData } from '#lib/writing/strokeData.ts';
	import { formatNumber } from '#lib/i18n/format.ts';
	import { Button, Row, SectionHeading, StageKey, StageMark, Tabs } from '#lib/ui/index.ts';
	import { stageLabel } from '#lib/stages/stages.ts';
	import { chartGroups, type ChartCell } from './chart';
	import { groupLabel, keyboardNote, modeHint, modeLabel, systemLabel } from './labels';
	import { summarise, type ItemState } from './progress';
	import { scriptsHref } from './route';
	import LetterSheet from './LetterSheet.svelte';
	import RuleSheet from './RuleSheet.svelte';
	import { pick } from './localised';
	import { bundledStrokes } from './strokeSource';
	import { canWrite, systemModes, type ScriptItem, type ScriptRule, type ScriptSystem } from './types';
	import { hidesRomaji, practiceModes } from './romaji';
	import { useRomanisation } from '#lib/languages/useRomanisation.ts';

	let {
		system,
		systems,
		progress,
		deviceVoice,
		noteLanguage = 'en'
	}: {
		system: ScriptSystem;
		systems: readonly ScriptSystem[];
		progress: ReadonlyMap<string, ItemState>;
		deviceVoice: boolean;
		/** The language the notes and reading rules are shown in (the interface language). */
		noteLanguage?: string;
	} = $props();

	const session = useSession();

	// One writing system (#204, kana #63; the Scripts board, #360): the systems as underline tabs, "n of m known", the
	// chart as stage marks (lib/stages scriptStage) with the sound under each unless romaji are hidden, a cell's letter
	// sheet, and the practice modes at the bottom — the first one the view's primary.
	// The write mode needs the server's Japanese stroke pack (KanjiVG): ask for the first letter once and offer
	// the mode only when it is there. Until the answer is known the mode is not shown; a failed ask counts as no.
	let strokesReady = $state<boolean | null>(null);
	$effect(() => {
		const probe = system.items[0];
		const lang = system.language;
		if (!canWrite(system.id) || probe === undefined) return;
		if (bundledStrokes(system.id) !== null) {
			strokesReady = true;
			return;
		}
		let cancelled = false;
		strokesReady = null;
		void fetchStrokeData(session.caches.strokes, probe.glyph, undefined, lang).then((r) => {
			if (!cancelled) strokesReady = r.kind === 'ok';
		});
		return () => {
			cancelled = true;
		};
	});
	// Hidden romaji (#284, ./romaji.ts): no romaji labels in the chart (a tap opens the cell's detail, which says
	// it), and no mode that answers by choosing a romaji.
	const roman = useRomanisation();
	const noRomaji = $derived(hidesRomaji(system.id, roman.shows));
	const modes = $derived(practiceModes(systemModes(system, strokesReady === true), noRomaji));
	const writeMissing = $derived(canWrite(system.id) && strokesReady === false);

	const now = Date.now();
	const summary = $derived(summarise(system.items, progress, now));
	const groups = $derived(chartGroups(system, progress, now));
	const tabs = $derived(
		systems.map((s) => ({
			id: s.id,
			label: systemLabel(s.id),
			href: scriptsHref({ view: 'overview', system: s.id })
		}))
	);

	let openId = $state<string | null>(null);
	const open = $derived(system.items.find((i) => i.id === openId) ?? null);
	const openCell = $derived(
		open === null ? null : (groups.flatMap((g) => g.cells).find((c) => c.item.id === open.id) ?? null)
	);
	let sheetOpen = $state(false);
	$effect(() => {
		if (!sheetOpen) openId = null;
	});

	const cellLabel = (c: ChartCell): string =>
		noRomaji
			? t(c.due ? 'scripts.cell.labelDueNoRomaji' : 'scripts.cell.labelNoRomaji', {
					glyph: c.item.glyph,
					mastery: stageLabel(c.stage)
				})
			: t(c.due ? 'scripts.cell.labelDue' : 'scripts.cell.label', {
					glyph: c.item.glyph,
					roman: c.item.roman,
					mastery: stageLabel(c.stage)
				});
	const first = $derived(modes[0]);
	const second = $derived(modes[1]);
	const rest = $derived(modes.slice(2));
	const modeHref = (mode: (typeof modes)[number]) => scriptsHref({ view: 'practice', system: system.id, mode });

	function toggle(item: ScriptItem): void {
		openId = item.id;
		sheetOpen = true;
	}

	// The reading rules (Cyrillic, #711): each opens in its own sheet.
	let rule = $state.raw<ScriptRule | null>(null);
	let ruleOpen = $state(false);
	$effect(() => {
		if (!ruleOpen) rule = null;
	});

	function openRule(r: ScriptRule): void {
		rule = r;
		ruleOpen = true;
	}
</script>

{#if systems.length > 1}
	<Tabs label={t('scripts.systems.label')} {tabs} selected={system.id} />
{/if}

<p class="summary">
	<strong>
		{t('scripts.summary.known', { known: formatNumber(summary.known), total: formatNumber(summary.total) })}
	</strong>
	{#if summary.due > 0}<span class="due">{t('scripts.summary.due', { count: summary.due })}</span>{/if}
</p>

<section class="chart" aria-label={t('scripts.chart.title')}>
	{#each groups as group (group.id)}
		{#if groups.length > 1}<SectionHeading text={groupLabel(group.id)} />{/if}
		<ul class="cells">
			{#each group.cells as cell (cell.item.id)}
				<li>
					<button
						type="button"
						class="cell"
						data-stage={cell.stage}
						data-due={cell.due}
						aria-haspopup="dialog"
						aria-label={cellLabel(cell)}
						onclick={() => toggle(cell.item)}
					>
						<span aria-hidden="true">
							<StageMark glyph={cell.item.glyph} stage={cell.stage} lang={system.language} size={22} />
						</span>
						{#if !noRomaji}<span class="roman" aria-hidden="true">{cell.item.roman}</span>{/if}
					</button>
				</li>
			{/each}
		</ul>
	{/each}
	<div class="key"><StageKey /></div>
</section>

{#if open && openCell}
	<LetterSheet
		bind:open={sheetOpen}
		item={open}
		{system}
		stage={openCell.stage}
		writeHref={modes.includes('write') ? modeHref('write') : null}
		{deviceVoice}
		{noteLanguage}
	/>
{/if}

{#if rest.length > 0 || system.id === 'hangul'}
	<section aria-labelledby="scripts-more-modes">
		<SectionHeading id="scripts-more-modes" text={t('scripts.practice.more')} />
		{#each rest as mode (mode)}
			<Row
				href={modeHref(mode)}
				label={modeLabel(mode)}
				sub={mode === 'type' ? keyboardNote(system.id) || modeHint(mode) : modeHint(mode)}
			/>
		{/each}
		{#if system.id === 'hangul'}
			<Row
				href={scriptsHref({ view: 'build', system: system.id })}
				label={t('scripts.build.title')}
				sub={t('scripts.build.hint')}
			/>
		{/if}
	</section>
{/if}
{#if system.rules.length > 0}
	<section aria-labelledby="scripts-rules">
		<SectionHeading id="scripts-rules" text={t('scripts.rules.title')} />
		{#each system.rules as r (r.id)}
			<Row label={pick(r.title, noteLanguage)} onclick={() => openRule(r)} chevron />
		{/each}
	</section>
{/if}
{#if rule}
	<RuleSheet bind:open={ruleOpen} {rule} {system} {deviceVoice} {noteLanguage} />
{/if}
{#if writeMissing}
	<p class="note">{t('scripts.mode.writeMissing')}</p>
{/if}
{#if noRomaji}
	<p class="note" data-testid="romaji-hidden">{t('scripts.mode.romajiHidden')}</p>
{/if}

{#if first}
	<div class="dock">
		<Button variant="primary" wide href={modeHref(first)}>
			{summary.due > 0
				? t('scripts.practice.startDue', { mode: modeLabel(first), count: summary.due })
				: modeLabel(first)}
		</Button>
		{#if second}<Button wide href={modeHref(second)}>{modeLabel(second)}</Button>{/if}
	</div>
{/if}

<style>
	.summary {
		display: flex;
		flex-wrap: wrap;
		align-items: baseline;
		justify-content: space-between;
		gap: var(--space-2);
		margin: var(--space-3) 0;
	}
	.summary strong {
		font-weight: var(--weight-heavy);
	}
	.due,
	.note,
	.roman {
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
	.note {
		margin: var(--space-2) 0 0;
	}
	.cells {
		display: grid;
		grid-template-columns: repeat(5, minmax(0, 1fr));
		gap: var(--space-1);
		list-style: none;
		margin: var(--space-2) 0 0;
		padding: 0;
	}
	.cell {
		display: grid;
		justify-items: center;
		gap: 0;
		width: 100%;
		min-height: var(--hit);
		padding: var(--space-1) 0;
		border: 0;
		border-radius: var(--radius);
		background: none;
		color: inherit;
		cursor: pointer;
	}
	.cell:hover {
		background: var(--raised);
	}
	.cell:focus-visible {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}
	.roman {
		font-size: var(--font-size-xs);
	}
	.key {
		margin-top: var(--space-3);
	}
	.dock {
		position: sticky;
		bottom: var(--bottom-bar-space, 0px);
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		gap: var(--space-2);
		margin-top: var(--space-4);
		padding-block: var(--space-3) calc(var(--space-3) + var(--bottom-safe-pad));
		background: var(--panel);
	}
	.dock :global(:only-child) {
		grid-column: 1 / -1;
	}
	/* Two buttons side by side: their padding gives way before the screen does (200 % text, #369). */
	.dock :global(.button) {
		min-width: 0;
		padding-inline: var(--space-2);
	}
</style>
