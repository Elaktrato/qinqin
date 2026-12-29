<script lang="ts">
	// The study sheet (v0.11.0 Start board, #358; the study modal design 2026-11-25, 4.1): Study all's start. What
	// (the decks or the level, Change opens "What to study", StudyChoose.svelte), MIX IN (the card kinds the setup
	// can study and the grammar review, each a switch with what Study all holds of it), LENGTH (today's plan under
	// the limits, or all of it) and one Start with the count. Quiet links to more ways to study
	// (StudyCustom.svelte, #359: review ahead or cram, #303, and focus sessions, #76, also opened straight from the
	// mastery map and the home widget through show({focus})), shown in place of the rest. It starts the workspace's saved setup (session.setups); a
	// switch saves it at once. A dialog on the desktop frame, the bottom sheet on the phone frame
	// (lib/frame/breakpoint.ts); both are on the dismiss stack, so the Android back button closes it. Opened through
	// session.studyModal. No koi here (the koi are behind Study all on Home and the Study place, never under these
	// controls; Ruling in the #358 plan).
	import { goto } from '$app/navigation';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { useApp, useSession } from '#lib/context/context.ts';
	import { PHONE_MEDIA_QUERY } from '#lib/frame/breakpoint.ts';
	import { t } from '#lib/i18n/index.ts';
	import { formatNumber } from '#lib/i18n/format.ts';
	import { here } from '#lib/routing/here.ts';
	import { vacationBanner, vacationStatus } from '#lib/settings/vacationForm.ts';
	import { newSessionSeed, saveConfig } from '../session/session';
	import { setupSessionConfig } from './setup';
	import { companionNote, plansOffline, showCompanionNote } from '../session/sessionStart';
	import type { StudyCardKind } from '#lib/studycore/types.ts';
	import { Button, Dialog, IconButton, InlineChoice, Row, SectionHeading, Sheet, SwitchRow } from '#lib/ui/index.ts';
	import UnreadableRowsNotice from '../UnreadableRowsNotice.svelte';
	import StudyCustom from './StudyCustom.svelte';
	import StudyChoose from './StudyChoose.svelte';
	import type { FocusSource } from '../session/focusPlan';
	import { hasCharacterMap } from '#lib/languages/profiles.ts';
	import type { PracticeConfig } from '../session/practiceSession';
	import { createSetupPlanner } from './setupPlanner.svelte';
	import { chipPatch, hiddenTypesText, noteText, startLength, whatLine, visibleChips } from './studyModalView';

	const app = useApp();
	const session = useSession();
	const modal = session.studyModal;
	const planner = createSetupPlanner(session, app, { active: () => modal.open });
	const data = planner.data;

	let phone = $state(typeof matchMedia === 'function' && matchMedia(PHONE_MEDIA_QUERY).matches);
	$effect(() => {
		if (typeof matchMedia !== 'function') return;
		const query = matchMedia(PHONE_MEDIA_QUERY);
		phone = query.matches;
		const change = (e: { matches: boolean }): void => void (phone = e.matches);
		query.addEventListener('change', change);
		return () => query.removeEventListener('change', change);
	});

	const workspaceId = $derived(planner.workspaceId);
	const language = $derived(planner.language);
	const entry = $derived(planner.entry);
	const ready = $derived(planner.ready);
	const setup = $derived(planner.setup);
	const deckIds = $derived(planner.deckIds);
	const enabled = $derived(planner.enabled);
	const kinds = $derived(planner.kinds);
	const plan = $derived(planner.plan);
	const grammarOn = $derived(planner.grammarOn);
	const grammarDue = $derived(planner.grammarDue);

	// Only the types with something to study (#289); every offered one until the counts are known.
	const available = $derived(plan !== null && ready ? plan.available : null);
	const chips = $derived(setup === null ? [] : visibleChips(setup, enabled, language, available));
	const hiddenLines = $derived(
		plan !== null && ready ? hiddenTypesText(plan.hidden, { admin: app.auth.user?.admin === true }) : []
	);

	const vacationText = $derived(
		workspaceId === null || !ready || !data.ctx.vacationToday
			? null
			: vacationBanner(vacationStatus(data.vacations, workspaceId, data.ctx.day.today()), data.ctx.day.today())
	);
	const note = $derived(planner.repaired === null ? null : noteText(planner.repaired.notes));
	const withGrammar = $derived(grammarOn && setup?.grammar === true);
	const what = $derived(
		setup === null
			? ''
			: whatLine({
					mode: setup.mode,
					decks: deckIds.length,
					allDecks: data.decks.length + 1,
					scheme: planner.scheme?.name ?? null,
					level: setup.levelName
				})
	);

	// LENGTH: today's plan under the saved limits (Start), or all of it (Study all); every opening starts on the plan.
	let length = $state<'planned' | 'all'>('planned');
	const planned = $derived(plan !== null && ready ? plan.session : 0);
	const all = $derived(plan !== null && ready ? plan.allCounts.due + plan.allCounts.fresh : 0);
	const lengthOptions = $derived(startLength(planned, all));
	// Cards to study, or due grammar points in a session that includes them.
	const canStart = $derived(
		plan !== null &&
			ready &&
			vacationText === null &&
			(length === 'planned'
				? plan.guidance === '' || (withGrammar && (grammarDue ?? 0) > 0)
				: plan.guidance === '' || all > 0)
	);
	// The Start count: the cards, and the grammar points due when grammar is mixed in.
	const startCount = $derived((length === 'planned' ? planned : all) + (withGrammar ? (grammarDue ?? 0) : 0));
	const advancedHref = $derived(`/study/advanced?from=${encodeURIComponent(modal.open ? here() : '/')}`);

	// Focus starts on Start (design 5). On a cold start Start is enabled only once the counts arrive: focus moves
	// there then, unless the learner already did something in the sheet.
	let startButton = $state<HTMLElement>();
	let touched = false;
	let focused = false;
	$effect(() => {
		if (!modal.open) {
			touched = false;
			focused = false;
			return;
		}
		if (canStart && !focused && !touched && startButton) {
			focused = true;
			startButton.focus();
		}
	});

	function toggle(id: StudyCardKind): void {
		// The workspace whose switches were clicked, captured now (#174).
		const ws = workspaceId;
		if (ws === null || setup === null) return;
		void session.setups.update(ws, chipPatch(setup, id, enabled, language, available));
	}

	function toggleGrammar(): void {
		const ws = workspaceId;
		if (ws === null || setup === null) return;
		void session.setups.update(ws, { grammar: !setup.grammar });
	}

	function start(): void {
		if (setup === null || workspaceId === null) return;
		saveConfig(
			setupSessionConfig(setup, deckIds, kinds, {
				studyAll: length === 'all',
				seed: newSessionSeed(),
				from: here(),
				grammar: grammarOn
			})
		);
		modal.hide();
		void goto('/study/session');
	}

	// The other views (practice #303, focus #76, What to study #358) show in place of the rest; every opening starts
	// on the main view, or on the focus view it asked for (the map, the home widget).
	let practiceOpen = $state(false);
	let chooseOpen = $state(false);
	let focusSource = $state<FocusSource | null>(null);
	$effect(() => {
		const view = modal.view;
		if (!modal.open) {
			practiceOpen = false;
			chooseOpen = false;
			focusSource = null;
			length = 'planned';
		} else {
			focusSource = view.kind === 'focus' ? view.source : null;
		}
	});
	const practiceScope = $derived(
		setup?.mode === 'levels' ? { entryIds: data.levelEntries.map((e) => e.id) } : { deckIds }
	);

	function startPractice(practice: PracticeConfig): void {
		if (setup === null || workspaceId === null) return;
		saveConfig({
			...setupSessionConfig(setup, deckIds, kinds, { seed: newSessionSeed(), from: here() }),
			practice
		});
		modal.hide();
		void goto('/study/session');
	}

	function close(): void {
		modal.hide();
	}

	const count = (n: number | undefined): string => (n === undefined ? '' : formatNumber(n));
</script>

{#snippet body(withTitle: boolean)}
	<!-- svelte-ignore a11y_no_static_element_interactions -->
	<div class="study-modal" onkeydown={() => (touched = true)} onpointerdown={() => (touched = true)}>
		{#if (focusSource !== null || practiceOpen) && setup !== null}
			<StudyCustom
				cards={data.cards}
				reviews={data.reviews}
				practice={data.practice}
				weights={data.weights}
				ctx={data.ctx}
				scope={practiceScope}
				{kinds}
				characters={hasCharacterMap(language)}
				initial={focusSource ?? 'ahead'}
				{ready}
				practiceReady={ready && (setup.mode !== 'levels' || !data.levelLoading)}
				onstart={startPractice}
				onback={() => {
					focusSource = null;
					practiceOpen = false;
				}}
			/>
		{:else if chooseOpen && setup !== null}
			<StudyChoose {planner} {advancedHref} onadvanced={close} ondone={() => (chooseOpen = false)} />
		{:else if plan === null || setup === null}
			{#if withTitle}<h2 class="title">{t('study.start.title')}</h2>{/if}
			<p class="line" role="status">{t('study.guide.noWorkspace')}</p>
		{:else}
			{#if withTitle}<h2 class="title">{t('study.start.title')}</h2>{/if}
			<Row label={t('study.start.what')} value={what} onclick={() => (chooseOpen = true)} chevron />
			{#if vacationText !== null}
				<p class="line" role="status">
					{vacationText}. <a href="/settings?tab=study" onclick={close}>{t('study.setup.change')}</a>
				</p>
			{:else if !ready}
				<p class="line muted" role="status">
					{data.status === 'error' ? data.error : t('study.modal.loading')}
				</p>
			{:else if plan.guidance !== '' && !(withGrammar && (grammarDue ?? 0) > 0)}
				<p class="line muted" role="status">{plan.guidance}</p>
			{/if}
			{#if note !== null}<p class="line muted">{note}</p>{/if}

			<!-- Decide in one glance (design review 2026-12-29): how much, then Start; what goes into it and the other
			     ways to study come after. -->
			<div class="part">
				<InlineChoice label={t('study.start.length')} bind:value={length} options={lengthOptions} />
			</div>

			<div class="actions">
				<Button
					variant="primary"
					wide
					bind:element={startButton}
					data-start
					disabled={!canStart}
					onclick={start}
				>
					{t('study.start.start', { count: startCount })}
				</Button>
			</div>

			<section class="part" aria-labelledby="study-mix">
				<SectionHeading id="study-mix" text={t('study.start.mixIn')} level={3} />
				{#each chips as chip (chip.id)}
					<!-- Disabled until the saved setup is known (the server answered or the device holds it). -->
					<SwitchRow
						label={chip.label}
						value={count(plan.kindCounts[chip.id])}
						checked={chip.checked}
						disabled={chip.locked || !entry?.known}
						onchange={() => toggle(chip.id)}
					/>
				{/each}
				{#if grammarOn}
					<SwitchRow
						label={t('study.modal.grammar')}
						value={grammarDue === null ? '' : formatNumber(grammarDue)}
						checked={setup.grammar}
						disabled={!entry?.known}
						onchange={toggleGrammar}
					/>
				{/if}
				{#each hiddenLines as line (line)}<p class="line muted">{line}</p>{/each}
				{#if ready && setup.mode === 'decks' && showCompanionNote( { offline: plansOffline(app.offline), kinds } )}<p
						class="line muted"
					>
						{companionNote()}
					</p>{/if}
				{#if ready && plan.warnings.length > 0}
					<ul class="warnings" aria-label={t('study.summary.warnings')}>
						{#each plan.warnings as warning (warning)}<li>{warning}</li>{/each}
					</ul>
				{/if}
			</section>
			{#if entry?.saveError}<p class="line error" role="alert">
					{errorText(entry.saveError, t('study.modal.notSaved'))}
				</p>{/if}
			<UnreadableRowsNotice {workspaceId} />

			<div class="actions more">
				<button
					type="button"
					class="quiet"
					data-practice-open
					disabled={!ready}
					onclick={() => (practiceOpen = true)}
				>
					{t('study.practice.open')}
				</button>
				<button
					type="button"
					class="quiet"
					data-focus-open
					disabled={!ready}
					onclick={() => (focusSource = hasCharacterMap(language) ? 'weak' : 'leeches')}
				>
					{t('study.focus.open')}
				</button>
			</div>
		{/if}
	</div>
{/snippet}

{#if modal.open}
	{#if phone}
		<Sheet open={true} label={t('study.start.title')} onclose={close} initialFocus="[data-start]:not([disabled])">
			{@render body(true)}
		</Sheet>
	{:else}
		<Dialog open={true} title={t('study.start.title')} onclose={close} initialFocus="[data-start]:not([disabled])">
			<div class="close"><IconButton label={t('common.action.close')} icon="close" onclick={close} /></div>
			{@render body(false)}
		</Dialog>
	{/if}
{/if}

<style>
	.study-modal {
		display: grid;
		gap: var(--space-3);
	}
	.title {
		margin: 0;
		font-size: var(--font-size-l);
		font-weight: var(--weight-heavy);
	}
	.close {
		position: absolute;
		inset-block-start: var(--space-3);
		inset-inline-end: var(--space-3);
	}
	.line {
		margin: 0;
	}
	.muted {
		font-size: var(--font-size-xs);
		color: var(--readable-muted);
	}
	.error {
		color: var(--readable-bad);
	}
	.part {
		display: grid;
		gap: var(--space-1);
	}
	/* The gap and the heading's margin make its 1rem step to the content. */
	.part > :global(.section-heading) {
		margin-bottom: var(--space-3);
	}
	.warnings {
		margin: 0;
		padding-inline-start: var(--space-4);
		color: var(--readable-muted);
		font-size: var(--font-size-xs);
	}
	.actions {
		display: grid;
		gap: 0;
		margin-top: var(--space-2);
	}
	/* The quiet links under Start (the Start board's "More ways to study"): muted text, a 44px target. */
	.quiet {
		min-height: var(--hit);
		padding: 0;
		border: 0;
		background: transparent;
		color: var(--readable-muted);
		font: inherit;
		font-size: var(--font-size-s);
		font-weight: var(--weight-strong);
		cursor: pointer;
	}
	.quiet:hover:not(:disabled) {
		text-decoration: underline;
		text-underline-offset: 0.2em;
	}
	.quiet:focus-visible {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}
	.quiet:disabled {
		cursor: default;
	}
</style>
