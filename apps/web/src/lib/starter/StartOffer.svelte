<script lang="ts">
	// Home: "How would you like to start?" for a fresh workspace (v0.11.0 StartOffer board, #358; startOffer.ts
	// startWays). One choice, one Start: follow the course (#225), the Starter words with Starter mode (#214), find my
	// place in the course (#224) or declare the levels I know (#74). It took the place of the separate course-start,
	// Starter and placement offers; their "Not now" keys still count. Quiet on any failure: the offer is a nicety.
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
	import { isDismissed, setDismissed } from '#lib/placement/offer.ts';
	import { loadStudyHistory, onStudyChange, touches } from '#lib/studycore/data.ts';
	import { Button, RadioList } from '#lib/ui/index.ts';
	import { isStarterDismissed, setStarterDismissed } from './offer';
	import { readStarterSettings, starterProfile } from './starter';
	import { isCourseStartDismissed, setCourseStartDismissed, startWays, type StartWay } from './startOffer';
	import StarterAdd from './StarterAdd.svelte';

	const session = useSession();

	let ways = $state.raw<StartWay[]>([]);
	let course = $state.raw<{ start: string; placement: string | null } | null>(null);
	let choice = $state<string>('');
	let seq = 0;
	// Bumped when this workspace's study data or event log changes (a write, a background refresh): the offer is
	// decided again, so levels marked known or a first card take it away (#225).
	let changes = $state(0);
	const workspace = $derived(session.workspaces.current);
	const featuresReady = $derived(session.features.status === 'ready' || session.features.status === 'error');
	const coursesOn = $derived(session.features.status === 'ready' && featureEnabled(COURSES_ID, session.features.list));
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
		ways = [];
		if (ws === undefined || ws === null || !ready) return;
		void (async () => {
			const code = ws.language.toLowerCase().split('-')[0];
			const [history, found, sets, schemes] = await Promise.all([
				quiet(loadStudyHistory(session.study, ws.id), null),
				on ? quiet(shownWorkspaceCourse(session, { id: ws.id, language: ws.language }), null) : Promise.resolve(null),
				quiet(starterSets(), []),
				quiet(getSchemes(), [])
			]);
			if (mine !== seq || history === null) return;
			let start: { start: string; placement: string | null } | null = null;
			if (found !== null) {
				const first = placementFirst(found.sections);
				start = {
					start: courseHome(found, courseState(found, history)).next?.href ?? courseHref({ view: 'roadmap', course: null }),
					placement: first === null ? null : courseHref({ view: 'placement', course: found.id, section: first })
				};
			}
			const next = startWays({
				fresh: history.cards.length === 0 && (history.known?.length ?? 0) === 0 && history.courseEvents.length === 0,
				course: start,
				courseDismissed: isCourseStartDismissed(storage(), ws.id),
				starterSet: !starterMode && starterProfile(ws.language) !== null && (Array.isArray(sets) ? sets : []).some((s) => s.language === code),
				starterDismissed: isStarterDismissed(storage(), ws.id),
				schemes: declarableSchemes(ws.language, Array.isArray(schemes) ? schemes : []).length,
				placementDismissed: isDismissed(storage(), ws.id)
			});
			course = start;
			ways = next;
			if (!next.includes(choice as StartWay)) choice = next[0] ?? '';
		})();
	});

	const OPTION: Record<StartWay, { label: () => string; sub: () => string }> = {
		course: { label: () => t('app.home.start.course'), sub: () => t('app.home.start.courseSub') },
		starter: { label: () => t('app.home.start.starter'), sub: () => t('app.home.start.starterSub') },
		check: { label: () => t('app.home.start.check'), sub: () => t('app.home.start.checkSub') },
		known: { label: () => t('app.home.start.known'), sub: () => t('app.home.start.knownSub') }
	};
	const options = $derived(ways.map((way) => ({ value: way, label: OPTION[way].label(), sub: OPTION[way].sub() })));

	function go(): void {
		if (choice === 'course' && course !== null) void goto(course.start);
		else if (choice === 'check' && course?.placement) void goto(course.placement);
		else if (choice === 'known') void goto('/settings?tab=known#known');
	}

	function later(): void {
		const ws = workspace;
		if (ws) {
			if (course !== null) setCourseStartDismissed(storage(), ws.id);
			setStarterDismissed(storage(), ws.id);
			setDismissed(storage(), ws.id);
		}
		ways = [];
	}
</script>

{#if ways.length > 0 && workspace}
	<section class="start" aria-labelledby="start-offer-title" data-testid="start-offer">
		<p class="kicker">{t('app.home.start.kicker', { language: languageLabel(workspace.language) })}</p>
		<h2 id="start-offer-title">{t('app.home.start.title')}</h2>
		<RadioList label={t('app.home.start.title')} bind:value={choice} {options} />
		<div class="actions">
			{#if choice === 'starter'}
				<StarterAdd language={workspace.language} workspaceId={workspace.id} label={t('app.home.start.go')} enableMode wide onadded={() => (ways = [])} />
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
