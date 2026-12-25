<script lang="ts">
	import { primaryLanguage } from '#lib/languages/primary.ts';
	// Home: "How would you like to start?" for a fresh workspace (v0.11.0 StartOffer board, #358; startOffer.ts
	// startWays). One choice, one Start: follow the course (#225), the Starter words with Starter mode (#214), find my
	// place in the course (#224) or declare the levels I know (#74). It took the place of the separate course-start,
	// Starter and placement offers; their "Not now" keys still count. Quiet on any failure: the offer is a nicety.
	// Home's edit mode (#493) lists it through `section`: its × is "Not now", and its hidden list brings it back.
	import { untrack } from 'svelte';
	import { goto } from '$app/navigation';
	import { getSchemes } from '#lib/api/schemes.ts';
	import { starterSets } from '#lib/api/starter.ts';
	import { t } from '#lib/i18n/index.ts';
	import { useSession } from '#lib/context/context.ts';
	import { COURSES_ID, featureEnabled } from '#lib/features/index.ts';
	import { onCourseChange } from '#lib/features/courses/courseData.ts';
	import { shownWorkspaceCourse } from '#lib/features/courses/shown.ts';
	import { courseHome } from '#lib/features/courses/home.ts';
	import { courseState } from '#lib/features/courses/progress.ts';
	import { courseHref } from '#lib/features/courses/route.ts';
	import { placementFirst } from '#lib/features/courses/tests.ts';
	import { languageLabel } from '#lib/languages/index.ts';
	import { declarableSchemes } from '#lib/placement/levels.ts';
	import { isDismissed } from '#lib/placement/offer.ts';
	import { loadStudyHistory, onStudyChange, touches } from '#lib/studycore/data.ts';
	import { Button, RadioList } from '#lib/ui/index.ts';
	import { isStarterDismissed } from './offer';
	import { readStarterSettings, starterProfile } from './starter';
	import {
		clearStartDismissed,
		dismissStart,
		isCourseStartDismissed,
		nextLevelDeck,
		START_ASKED_KEY,
		startWays,
		type NextLevel,
		type StartWay
	} from './startOffer';
	import type { StartOfferSection } from './startOfferSection.svelte.ts';
	import StarterAdd from './StarterAdd.svelte';
	import { heldValue, holdValue } from '#lib/widgets/widgetLoad.svelte.ts';

	let {
		section = null
	}: {
		/** Home's handle for the edit mode (#493): it lists the offer while it shows and offers it back while it is off. */
		section?: StartOfferSection | null;
	} = $props();

	const session = useSession();

	let ways = $state.raw<StartWay[]>([]);
	// The ways a "Not now" took away (every dismissal key ignored): what the edit mode's hidden list brings back.
	let offered = $state.raw<StartWay[]>([]);
	let course = $state.raw<{ start: string; placement: string | null } | null>(null);
	// The next level's deck of a workspace with only declared levels (Setup's "I know up to N4").
	let nextLevel = $state.raw<NextLevel | null>(null);
	let choice = $state<string>('');
	let seq = 0;
	// The workspace the offer shown is for. While the offer is decided again for the same workspace, it stays as it
	// is; a switch while Home is shown shows what was decided for the new workspace earlier in the session (held), so Home does not
	// flicker (the offer going and coming back) on every change or workspace switch.
	// Starts at the workspace open when Home mounts: Home opening decides afresh (nothing held shows, since the person
	// may have studied elsewhere since); only a switch while Home is shown puts up the held decision.
	let shownFor: number | null = untrack(() => session.workspaces.current?.id ?? null);

	interface Decided {
		ways: StartWay[];
		offered: StartWay[];
		course: { start: string; placement: string | null } | null;
		next?: NextLevel | null;
	}

	/** show puts up what was decided for workspace `ws` and holds it for the session. */
	function show(ws: number, decided: Decided): void {
		ways = decided.ways;
		offered = decided.offered;
		course = decided.course;
		nextLevel = decided.next ?? null;
		shownFor = ws;
		holdValue(session, 'start-offer', ws, decided);
	}
	// Bumped when this workspace's study data or event log changes (a write, a background refresh): the offer is
	// decided again, so levels marked known or a first card take it away (#225).
	let changes = $state(0);
	const workspace = $derived(session.workspaces.current);
	const featuresReady = $derived(session.features.status === 'ready' || session.features.status === 'error');
	const coursesOn = $derived(
		session.features.status === 'ready' && featureEnabled(COURSES_ID, session.features.list)
	);
	const starterOn = $derived(readStarterSettings(workspace?.settings).enabled);

	function storage(): Storage | null {
		try {
			return typeof localStorage === 'undefined' ? null : localStorage;
		} catch {
			return null;
		}
	}

	$effect(() => {
		const ws = workspace;
		if (ws === undefined || ws === null) return;
		const again = (touched: number): void => {
			if (touches(touched, ws.id)) changes++;
		};
		const offLog = session.events.onChange(again);
		const offWrite = onStudyChange(session.study, again);
		// A refresh behind brought a new course fill (or the course is gone).
		const offCourse = onCourseChange(session, () => changes++);
		return () => {
			offLog();
			offWrite();
			offCourse();
		};
	});

	async function quiet<T>(p: Promise<T>, fallback: T): Promise<T> {
		try {
			return await p;
		} catch {
			return fallback;
		}
	}

	$effect(() => {
		const ws = workspace;
		const on = coursesOn;
		const ready = featuresReady;
		const starterMode = starterOn;
		void changes;
		const mine = ++seq;
		if (ws === undefined || ws === null || !ready) {
			ways = [];
			offered = [];
			shownFor = null;
			return;
		}
		if (shownFor !== ws.id) {
			const id = ws.id;
			shownFor = id;
			untrack(() => {
				const held = heldValue<Decided>(session, 'start-offer', id);
				ways = held?.ways ?? [];
				offered = held?.offered ?? [];
				course = held?.course ?? null;
				nextLevel = held?.next ?? null;
				if (!ways.includes(choice as StartWay)) choice = ways[0] ?? '';
			});
		}
		void (async () => {
			const code = primaryLanguage(ws.language);
			const [history, found, sets, schemes] = await Promise.all([
				quiet(loadStudyHistory(session.study, ws.id), null),
				on
					? quiet(shownWorkspaceCourse(session, { id: ws.id, language: ws.language }), null)
					: Promise.resolve(null),
				quiet(starterSets(), []),
				quiet(getSchemes(session.caches.schemeList), [])
			]);
			if (mine !== seq) return;
			if (history === null) {
				show(ws.id, { ways: [], offered: [], course: null });
				return;
			}
			let start: { start: string; placement: string | null } | null = null;
			if (found !== null) {
				const first = placementFirst(found.sections);
				start = {
					start:
						courseHome(found, courseState(found, history)).next?.href ??
						courseHref({ view: 'roadmap', course: found.id }),
					placement:
						first === null ? null : courseHref({ view: 'placement', course: found.id, section: first })
				};
			}
			const empty = history.cards.length === 0 && history.courseEvents.length === 0;
			const list = Array.isArray(schemes) ? schemes : [];
			const declared = (history.knownDeclared ?? []).some((d) => d.batch.source === 'range');
			const next = empty && declared ? nextLevelDeck(history.knownDeclared, list, ws.language) : null;
			const facts = {
				fresh: empty && (history.known?.length ?? 0) === 0,
				course: start,
				courseDismissed: isCourseStartDismissed(storage(), ws.id),
				starterSet:
					!starterMode &&
					starterProfile(ws.language) !== null &&
					(Array.isArray(sets) ? sets : []).some((s) => s.language === code),
				starterDismissed: isStarterDismissed(storage(), ws.id),
				schemes: declarableSchemes(ws.language, list).length,
				placementDismissed: isDismissed(storage(), ws.id),
				askedInSetup: ws.settings?.[START_ASKED_KEY] === true,
				...(empty && declared ? { declared: { next } } : {})
			};
			const chosen = startWays(facts);
			show(ws.id, {
				ways: chosen,
				offered: startWays({
					...facts,
					courseDismissed: false,
					starterDismissed: false,
					placementDismissed: false
				}),
				course: start,
				next
			});
			if (!chosen.includes(choice as StartWay)) choice = chosen[0] ?? '';
		})();
	});

	const OPTION: Record<StartWay, { label: () => string; sub: () => string }> = {
		course: { label: () => t('app.home.start.course'), sub: () => t('app.home.start.courseSub') },
		starter: { label: () => t('app.home.start.starter'), sub: () => t('app.home.start.starterSub') },
		check: { label: () => t('app.home.start.check'), sub: () => t('app.home.start.checkSub') },
		known: { label: () => t('app.home.start.known'), sub: () => t('app.home.start.knownSub') },
		next: {
			label: () => t('app.home.start.next', { level: nextLevel?.level ?? '' }),
			sub: () => t('app.home.start.nextSub', { scheme: nextLevel?.scheme ?? '', level: nextLevel?.level ?? '' })
		}
	};
	const options = $derived(ways.map((way) => ({ value: way, label: OPTION[way].label(), sub: OPTION[way].sub() })));

	function go(): void {
		if (choice === 'course' && course !== null) void goto(course.start);
		else if (choice === 'check' && course?.placement) void goto(course.placement);
		else if (choice === 'known') void goto('/settings?tab=known#known');
		else if (choice === 'next' && nextLevel !== null) void goto(nextLevel.href);
	}

	// "Not now", and × in Home's edit mode (#493): the same keys, so either one hides it and the other agrees.
	function later(): void {
		const ws = workspace;
		if (!ws) return;
		dismissStart(storage(), ws.id, course !== null);
		show(ws.id, { ways: [], offered, course, next: nextLevel });
	}

	// Back from the edit mode's hidden list (#493): every "Not now" of this workspace goes.
	function restore(): void {
		const ws = workspace;
		if (!ws || offered.length === 0) return;
		clearStartDismissed(storage(), ws.id);
		show(ws.id, { ways: offered, offered, course, next: nextLevel });
		if (!offered.includes(choice as StartWay)) choice = offered[0] ?? '';
	}

	// Starter words added: nothing is offered any more (the workspace is no longer fresh).
	function added(): void {
		const ws = workspace;
		if (ws) show(ws.id, { ways: [], offered: [], course: null });
		else {
			ways = [];
			offered = [];
		}
	}

	$effect(() => {
		if (section === null) return;
		return section.attach({ remove: later, restore });
	});

	$effect(() => {
		if (section === null) return;
		section.language = workspace?.language ?? '';
		section.state = ways.length > 0 && workspace ? 'shown' : offered.length > 0 && workspace ? 'hidden' : 'none';
	});
</script>

{#if ways.length > 0 && workspace}
	<section class="start" aria-labelledby="start-offer-title" data-testid="start-offer">
		<p class="kicker">{t('app.home.start.kicker', { language: languageLabel(workspace.language) })}</p>
		<h2 id="start-offer-title">{t('app.home.start.title')}</h2>
		<RadioList label={t('app.home.start.title')} bind:value={choice} {options} />
		<div class="actions">
			{#if choice === 'starter'}
				<StarterAdd
					language={workspace.language}
					workspaceId={workspace.id}
					label={t('app.home.start.go')}
					enableMode
					wide
					onadded={added}
				/>
			{:else}
				<Button variant="primary" wide onclick={go}>{t('app.home.start.go')}</Button>
			{/if}
			<Button variant="plain" tone="muted" onclick={later}>{t('app.home.start.later')}</Button>
		</div>
	</section>
{/if}

<style>
	.start {
		display: grid;
		gap: var(--space-2);
		margin: 0 0 var(--space-5);
	}
	.kicker {
		margin: 0;
		font-size: var(--font-size-s);
		color: var(--readable-muted);
	}
	h2 {
		margin: 0;
		font-size: var(--font-size-xl);
		font-weight: var(--weight-heavy);
	}
	.actions {
		display: grid;
		justify-items: center;
		gap: var(--space-1);
		margin-top: var(--space-3);
	}
</style>
