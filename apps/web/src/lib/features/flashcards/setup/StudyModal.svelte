<script lang="ts">
	// The study modal (design 2026-11-25-study-modal-design.md, 4.1): the
	// summary, this session's size, the card-type chips, Start and Study all,
	// the way to Advanced settings and to practice (#303: review ahead or cram,
	// PracticeView.svelte, shown in place of the rest; #76: focus sessions,
	// FocusView.svelte, likewise, also opened straight from the mastery map and
	// the home widget through show({focus})). It starts the
	// workspace's saved setup (session.setups); a chip saves it at once. A
	// dialog on the desktop frame, the bottom sheet on the phone frame
	// (lib/frame/breakpoint.ts); both are on the dismiss stack, so the Android
	// back button closes it. Opened through session.studyModal.
	import { goto } from '$app/navigation';
	import { errorText } from '$lib/api/apiErrors';
	import { useApp, useSession } from '$lib/context/context';
	import { PHONE_MEDIA_QUERY } from '$lib/frame/breakpoint';
	import { t } from '$lib/i18n';
	import { here } from '$lib/routing/here';
	import { vacationBanner, vacationStatus } from '$lib/settings/vacationForm';
	import { enabledKinds } from '$lib/studycore/deckSettings';
	import { GRAMMAR_ID, featureEnabled } from '$lib/features';
	import { loadReview } from '$lib/features/grammar/review/review';
	import { newSessionSeed, saveConfig } from '../session/session';
	import { repairSetup, setupDeckIds, setupKinds, setupSessionConfig } from './setup';
	import { planSetup } from './setupPlan';
	import { companionNote, plansOffline, showCompanionNote } from '../session/sessionStart';
	import type { StudyCardKind } from '$lib/studycore/types';
	import { Button, Dialog, IconButton, KoiField, Sheet } from '$lib/ui';
	import UnreadableRowsNotice from '../UnreadableRowsNotice.svelte';
	import PracticeView from './PracticeView.svelte';
	import FocusView from './FocusView.svelte';
	import type { FocusSource } from '../session/focusPlan';
	import { hasCharacterMap } from '$lib/languages/profiles';
	import type { PracticeConfig } from '../session/practiceSession';
	import { createSetupData } from './setupData.svelte';
	import { onContextStale } from '$lib/studycore/currentContext';
	import { onStudyChange, touches } from '$lib/studycore/data';
	import { chipPatch, hiddenTypesText, noteText, summaryLine, todayLine, visibleChips } from './studyModalView';

	const app = useApp();
	const session = useSession();
	const modal = session.studyModal;
	// The water (#357, design §7; Study board): a small koi pond behind Study all, off with "Koi in the background".
	const look = $derived(app.theme.preview ?? app.theme.appearance);
	const data = createSetupData(session, { fresh: false });

	let phone = $state(typeof matchMedia === 'function' && matchMedia(PHONE_MEDIA_QUERY).matches);
	$effect(() => {
		if (typeof matchMedia !== 'function') return;
		const query = matchMedia(PHONE_MEDIA_QUERY);
		phone = query.matches;
		const change = (e: { matches: boolean }): void => void (phone = e.matches);
		query.addEventListener('change', change);
		return () => query.removeEventListener('change', change);
	});

	const workspaceId = $derived(session.workspaces.current?.id ?? null);
	const language = $derived(session.workspaces.current?.language ?? '');

	// Each opening (and a workspace switch while open) reads the data and the setup again.
	$effect(() => {
		if (!modal.open) return;
		const ws = workspaceId;
		const lang = session.workspaces.current?.language ?? null;
		void data.load(ws, lang);
		if (ws !== null) void session.setups.refresh(ws);
	});
	// While open, as on the advanced page: a new learner day (or zone) changes what is due, and a change of the
	// workspace's study rows (a write elsewhere, or a row written in the second of the load that arrives with the
	// next pull round, #193) reloads the counts.
	$effect(() => {
		if (!modal.open) return;
		return onContextStale(session.zone, () => void data.refresh());
	});
	$effect(() => {
		if (!modal.open) return;
		return onStudyChange(session.study, (changed) => {
			if (touches(changed, data.workspaceId)) void data.refresh();
		});
	});

	// Grammar review (#181): a setup choice while the grammar feature is on, with the points due now.
	const grammarOn = $derived(session.features.status === 'ready' && featureEnabled(GRAMMAR_ID, session.features.list));
	let grammarDue = $state<number | null>(null);
	$effect(() => {
		const ws = session.workspaces.current;
		grammarDue = null;
		if (!modal.open || !grammarOn || ws === null) return;
		let cancelled = false;
		void loadReview(session, ws).then(
			(d) => {
				if (!cancelled) grammarDue = d.round.due + d.round.new;
			},
			() => undefined
		);
		return () => {
			cancelled = true;
		};
	});

	const entry = $derived(workspaceId === null ? null : session.setups.of(workspaceId));
	const ready = $derived(data.status === 'ready' && data.workspaceId === workspaceId);
	const repaired = $derived(
		entry === null
			? null
			: repairSetup(entry.setup, {
					deckIds: ready ? data.decks.map((deck) => deck.id) : null,
					schemes: data.knownSchemes,
					language
				})
	);
	const setup = $derived(repaired?.setup ?? null);
	const deckIds = $derived(setup === null ? [] : setupDeckIds(setup, data.decks));
	const enabled = $derived(enabledKinds(data.deckSettings, deckIds));
	const kinds = $derived<StudyCardKind[]>(setup === null ? [] : setupKinds(setup, enabled, language));
	const scheme = $derived(setup === null ? null : (data.schemes.find((s) => s.id === setup.schemeId) ?? null));

	// A level setup counts the level's entries.
	$effect(() => {
		const level = setup?.mode === 'levels' && scheme !== null && scheme.levels.some((l) => l.name === setup.levelName) ? setup.levelName : null;
		if (level === null || scheme === null) data.clearLevel();
		else void data.loadLevel(scheme.id, level);
	});

	const plan = $derived(
		setup === null
			? null
			: planSetup(
					{
						status: workspaceId === null ? 'no-workspace' : ready ? 'ready' : 'loading',
						mode: setup.mode,
						deckIds,
						kinds,
						newLimit: setup.newLimit,
						reviewLimit: setup.reviewLimit,
						cards: data.cards,
						reviews: data.reviews,
						deckSettings: data.deckSettings,
						weights: data.weights,
						ctx: data.ctx,
						language,
						// The words the server says cannot make a card of a kind (#288).
						skip: session.eligibility.skip(),
						// Offline (or from the saved copy) Start plans no companions (plansOffline, as the session).
						offline: plansOffline(app.offline),
						level: {
							scheme,
							levelName: setup.levelName,
							schemesLoaded: data.schemesLoaded,
							schemeError: data.schemeError,
							schemeCount: data.schemes.length,
							entries: data.levelEntries,
							loading: data.levelLoading,
							error: data.levelError
						}
					},
					new Date()
				)
	);

	// Only the types with something to study (#289); every offered one until the counts are known.
	const available = $derived(plan !== null && ready ? plan.available : null);
	const chips = $derived(setup === null ? [] : visibleChips(setup, enabled, language, available));
	const hiddenLines = $derived(plan !== null && ready ? hiddenTypesText(plan.hidden, { admin: app.auth.user?.admin === true }) : []);

	const vacationText = $derived(
		workspaceId === null || !ready || !data.ctx.vacationToday
			? null
			: vacationBanner(vacationStatus(data.vacations, workspaceId, data.ctx.day.today()), data.ctx.day.today())
	);
	const note = $derived(repaired === null ? null : noteText(repaired.notes));
	const withGrammar = $derived(grammarOn && setup?.grammar === true);
	// Cards to study, or due grammar points in a session that includes them.
	const canStart = $derived(
		plan !== null && ready && vacationText === null && (plan.guidance === '' || (withGrammar && (grammarDue ?? 0) > 0))
	);
	const canStudyAll = $derived(
		plan !== null && ready && vacationText === null && (plan.guidance === '' || plan.allCounts.due + plan.allCounts.fresh > 0)
	);
	const advancedHref = $derived(`/study/advanced?from=${encodeURIComponent(modal.open ? here() : '/')}`);

	// Focus starts on Start (design 5). On a cold start Start is enabled only
	// once the counts arrive: focus moves there then, unless the learner already
	// did something in the modal.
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
		// The workspace whose chips were clicked, captured now (#174).
		const ws = workspaceId;
		if (ws === null || setup === null) return;
		void session.setups.update(ws, chipPatch(setup, id, enabled, language, available));
	}

	function toggleGrammar(): void {
		const ws = workspaceId;
		if (ws === null || setup === null) return;
		void session.setups.update(ws, { grammar: !setup.grammar });
	}

	function start(studyAll = false): void {
		if (setup === null || workspaceId === null) return;
		saveConfig(setupSessionConfig(setup, deckIds, kinds, { studyAll, seed: newSessionSeed(), from: here(), grammar: grammarOn }));
		modal.hide();
		void goto('/study/session');
	}

	// The practice choices (#303) show in place of the rest; every opening starts on the main view.
	let practiceOpen = $state(false);
	// The focus view (#76) on its source; null: closed. An opening on the focus view (the map, the home widget) shows it.
	let focusSource = $state<FocusSource | null>(null);
	$effect(() => {
		const view = modal.view;
		if (!modal.open) {
			practiceOpen = false;
			focusSource = null;
		} else {
			focusSource = view.kind === 'focus' ? view.source : null;
		}
	});
	const practiceScope = $derived(
		setup?.mode === 'levels' ? { entryIds: data.levelEntries.map((entry) => entry.id) } : { deckIds }
	);

	function startPractice(practice: PracticeConfig): void {
		if (setup === null || workspaceId === null) return;
		saveConfig({ ...setupSessionConfig(setup, deckIds, kinds, { seed: newSessionSeed(), from: here() }), practice });
		modal.hide();
		void goto('/study/session');
	}

	function close(): void {
		modal.hide();
	}
</script>

{#snippet body(withTitle: boolean)}
	<!-- svelte-ignore a11y_no_static_element_interactions -->
	<div class="study-modal" onkeydown={() => (touched = true)} onpointerdown={() => (touched = true)}>
		{#if look.koi}<KoiField seed={3} count={4} height={220} place="bottom" still={!look.waterMotion} />{/if}
		{#if withTitle}<h2 class="title">{t('study.modal.title')}</h2>{/if}
		{#if focusSource !== null && setup !== null}
			<FocusView
				cards={data.cards}
				reviews={data.reviews}
				weights={data.weights}
				ctx={data.ctx}
				{kinds}
				characters={hasCharacterMap(language)}
				initial={focusSource}
				{ready}
				onstart={startPractice}
				onback={() => (focusSource = null)}
			/>
		{:else if practiceOpen && setup !== null}
			<PracticeView
				cards={data.cards}
				reviews={data.reviews}
				practice={data.practice}
				weights={data.weights}
				ctx={data.ctx}
				scope={practiceScope}
				{kinds}
				ready={ready && (setup.mode !== 'levels' || !data.levelLoading)}
				onstart={startPractice}
				onback={() => (practiceOpen = false)}
			/>
		{:else if plan === null || setup === null}
			<p class="line" role="status">{t('study.guide.noWorkspace')}</p>
		{:else}
			{#if vacationText !== null}
				<p class="line" role="status">
					{vacationText}. <a href="/settings?tab=study" onclick={close}>{t('study.setup.change')}</a>
				</p>
			{:else if !ready}
				<p class="line muted" role="status">{data.status === 'error' ? data.error : t('study.modal.loading')}</p>
			{:else}
				<p class="line summary">
					{summaryLine({
						mode: setup.mode,
						due: plan.counts.due,
						fresh: plan.counts.fresh,
						decks: deckIds.length,
						scheme: scheme?.name ?? null,
						level: setup.levelName
					})}
				</p>
				<p class="line today" role="status">{todayLine(plan.session, plan.guidance)}</p>
			{/if}
			{#if note !== null}<p class="line muted">{note}</p>{/if}

			<fieldset class="chips">
				<legend class="visually-hidden">{t('study.modal.chips')}</legend>
				{#each chips as chip (chip.id)}
					<label class="chip" class:checked={chip.checked}>
						<!-- Disabled until the saved setup is known (the server answered or the device holds it). -->
						<input type="checkbox" checked={chip.checked} disabled={chip.locked || !entry?.known} onchange={() => toggle(chip.id)} />
						<span>{chip.label}</span>
					</label>
				{/each}
				{#if grammarOn}
					<label class="chip" class:checked={setup.grammar}>
						<input type="checkbox" checked={setup.grammar} disabled={!entry?.known} onchange={toggleGrammar} />
						<span>{grammarDue === null ? t('study.modal.grammar') : t('study.modal.grammarCount', { count: grammarDue })}</span>
					</label>
				{/if}
			</fieldset>
			{#each hiddenLines as line (line)}<p class="line muted hidden-types">{line}</p>{/each}
			{#if ready && setup.mode === 'decks' && showCompanionNote({ offline: plansOffline(app.offline), kinds })}<p class="line muted">{companionNote()}</p>{/if}
			{#if ready && plan.warnings.length > 0}
				<ul class="warnings" aria-label={t('study.summary.warnings')}>
					{#each plan.warnings as warning (warning)}<li>{warning}</li>{/each}
				</ul>
			{/if}
			{#if entry?.saveError}<p class="line error" role="alert">{errorText(entry.saveError, t('study.modal.notSaved'))}</p>{/if}
			<UnreadableRowsNotice {workspaceId} />

			<div class="actions">
				<Button variant="primary" bind:element={startButton} data-start disabled={!canStart} onclick={() => start()}>
					{t('study.summary.start')}
				</Button>
				<Button disabled={!canStudyAll} onclick={() => start(true)}>{t('study.summary.startAll')}</Button>
			</div>
			<p class="advanced"><a href={advancedHref} onclick={close}>{t('study.modal.advanced')}</a></p>
			<p class="advanced">
				<button type="button" class="link" data-practice-open disabled={!ready} onclick={() => (practiceOpen = true)}>{t('study.practice.open')}</button>
			</p>
			<p class="advanced">
				<button type="button" class="link" data-focus-open disabled={!ready} onclick={() => (focusSource = hasCharacterMap(language) ? 'weak' : 'leeches')}>{t('study.focus.open')}</button>
			</p>
		{/if}
	</div>
{/snippet}

{#if modal.open}
	{#if phone}
		<Sheet open={true} label={t('study.modal.title')} onclose={close} initialFocus="[data-start]:not([disabled])">
			{@render body(true)}
		</Sheet>
	{:else}
		<Dialog open={true} title={t('study.modal.title')} onclose={close} initialFocus="[data-start]:not([disabled])">
			<div class="close"><IconButton label={t('common.action.close')} icon="close" onclick={close} /></div>
			{@render body(false)}
		</Dialog>
	{/if}
{/if}

<style>
	.study-modal {
		position: relative;
		isolation: isolate;
		display: grid;
		gap: var(--space-3);
	}
	.title {
		margin: 0;
		font-size: var(--font-size-l);
		font-weight: var(--weight-strong);
	}
	.close {
		position: absolute;
		inset-block-start: var(--space-3);
		inset-inline-end: var(--space-3);
	}
	.line {
		margin: 0;
	}
	.summary {
		font-weight: var(--weight-medium);
	}
	.hidden-types {
		font-size: var(--font-size-label);
	}
	.muted {
		color: var(--readable-muted);
	}
	.error {
		color: var(--readable-bad);
	}
	.chips {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		margin: 0;
		padding: 0;
		border: 0;
	}
	/* A chip (design §9): a label on a --raised wash; a checked one in the primary wash with a check. */
	.chip {
		display: inline-flex;
		align-items: center;
		gap: var(--space-1);
		min-height: var(--hit);
		padding: 0 var(--space-3);
		border-radius: var(--radius);
		background: var(--raised);
		font-size: var(--font-size-label);
		font-weight: var(--weight-medium);
		cursor: pointer;
	}
	.chip.checked {
		background: var(--primary-wash);
	}
	.chip input {
		margin: 0;
		accent-color: var(--accent);
	}
	.chip:has(input:focus-visible) {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}
	.chip:has(input:disabled) {
		cursor: default;
	}
	.warnings {
		margin: 0;
		padding-inline-start: var(--space-4);
		color: var(--readable-muted);
		font-size: var(--font-size-label);
	}
	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
	}
	.advanced {
		margin: 0;
	}
	/* The app's link-styled button (app.css button.link): it opens the practice choices in the modal. */
	.link {
		min-height: var(--hit);
		text-align: start;
	}
	.link:focus-visible {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}
	@media (forced-colors: active) {
		.chip {
			outline: 1px solid CanvasText;
		}
	}
</style>
