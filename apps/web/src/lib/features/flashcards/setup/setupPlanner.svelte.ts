// The saved study setup planned for today (#358): the study sheet's data, the repaired setup, its decks and kinds,
// the plan (setupPlan.ts) and the grammar review round, in one place, so the study sheet (Start), the Study place's
// badges and Home's Study all count by one rule — the queue the session would build. Created during a component's
// initialisation (it runs effects); `active` says when it loads and follows changes (the sheet while open, a page
// while shown).

import type { AppContext } from '#lib/context/app.svelte.ts';
import type { Session } from '#lib/context/session.svelte.ts';
import { GRAMMAR_ID, featureEnabled } from '#lib/features/index.ts';
import { loadReview } from '#lib/features/grammar/review/review.ts';
import { onContextStale } from '#lib/studycore/currentContext.ts';
import { onStudyChange, touches } from '#lib/studycore/data.ts';
import { enabledKinds } from '#lib/studycore/deckSettings.ts';
import type { StudyCardKind } from '#lib/studycore/types.ts';
import { plansOffline } from '../session/sessionStart';
import { repairSetup, setupDeckIds, setupKinds } from './setup';
import { createSetupData } from './setupData.svelte';
import { planSetup } from './setupPlan';

/**
 * The saved study setup planned for today (#358), so every Study count follows one rule; create it during a
 * component's init, it runs effects while `active`.
 */
export function createSetupPlanner(session: Session, app: AppContext, opts: { active: () => boolean }) {
	const data = createSetupData(session, { fresh: false });

	const workspaceId = $derived(session.workspaces.current?.id ?? null);
	const language = $derived(session.workspaces.current?.language ?? '');

	// Each activation (and a workspace switch while active) reads the data and the setup again.
	$effect(() => {
		if (!opts.active()) return;
		const ws = workspaceId;
		const lang = session.workspaces.current?.language ?? null;
		void data.load(ws, lang);
		if (ws !== null) void session.setups.refresh(ws);
	});
	// While active: a new learner day (or zone) changes what is due, and a change of the workspace's study rows (a
	// write elsewhere, or a row written in the second of the load that arrives with the next pull round, #193)
	// reloads the counts.
	$effect(() => {
		if (!opts.active()) return;
		return onContextStale(session.zone, () => void data.refresh());
	});
	$effect(() => {
		if (!opts.active()) return;
		return onStudyChange(session.study, (changed) => {
			if (touches(changed, data.workspaceId)) void data.refresh();
		});
	});

	// Grammar review (#181): a setup choice while the grammar feature is on, with the points due now.
	const grammarOn = $derived(
		session.features.status === 'ready' && featureEnabled(GRAMMAR_ID, session.features.list)
	);
	let grammarDue = $state<number | null>(null);
	$effect(() => {
		const ws = session.workspaces.current;
		grammarDue = null;
		if (!opts.active() || !grammarOn || ws === null) return;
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

	// A level setup counts the level's entries. The effect reads only the scheme and level (primitives), so a switch
	// in the sheet (a new setup object) does not read the level again: that emptied the entries for a moment and every
	// card type showed until they came back (the flicker on each toggle).
	const levelSchemeId = $derived(
		setup?.mode === 'levels' && scheme !== null && scheme.levels.some((l) => l.name === setup.levelName)
			? scheme.id
			: null
	);
	const levelName = $derived(levelSchemeId === null ? null : (setup?.levelName ?? null));
	const levelUnit = $derived(scheme?.unit === 'character' ? 'character' : 'word');
	$effect(() => {
		const id = levelSchemeId;
		const level = levelName;
		const unit = levelUnit;
		if (id === null || level === null) data.clearLevel();
		else void data.loadLevel(id, level, unit);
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
						// Offline the words the eligibility index learned online still plan their companions (#455).
						offlineKnown: (id) => session.eligibility.knows(id),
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

	return {
		data,
		get workspaceId() {
			return workspaceId;
		},
		get language() {
			return language;
		},
		get entry() {
			return entry;
		},
		get ready() {
			return ready;
		},
		get repaired() {
			return repaired;
		},
		get setup() {
			return setup;
		},
		get deckIds() {
			return deckIds;
		},
		get enabled() {
			return enabled;
		},
		get kinds() {
			return kinds;
		},
		get scheme() {
			return scheme;
		},
		get plan() {
			return plan;
		},
		get grammarOn() {
			return grammarOn;
		},
		/** Grammar points due or new now; null while unknown or with grammar off. */
		get grammarDue() {
			return grammarDue;
		},
		/** The cards Start plans today; null until the data is ready (0 when nothing can start). */
		get cardsToday(): number | null {
			if (plan === null || !ready) return null;
			if (data.ctx.vacationToday) return 0;
			return plan.guidance === '' ? plan.session : 0;
		}
	};
}

export type SetupPlanner = ReturnType<typeof createSetupPlanner>;
