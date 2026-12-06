<script lang="ts">
	// Your week's study plan row (#226; a library Row since #363): for the current week, the new words started since
	// Monday of the planned ones and the status, linking to /plan. Nothing without a target, for a past week, or when the
	// plan cannot be read (the week stays as it is).
	import { t } from '#lib/i18n/index.ts';
	import { useSession } from '#lib/context/context.ts';
	import { Row } from '#lib/ui/index.ts';
	import { onStudyChange, touches } from '#lib/studycore/data.ts';
	import { loadStudyPlan, type PlanView } from './load';
	import { PLAN_HREF, itemsAreCharacters, statusText, weekText } from './planText';

	let { monday }: { monday: string } = $props();

	const session = useSession();
	const workspace = $derived(session.workspaces.current);
	const features = $derived(session.features.status === 'ready' ? session.features.list : []);
	let view = $state.raw<PlanView | null>(null);
	let seq = 0;

	function load(): void {
		const ws = workspace;
		const mine = ++seq;
		if (ws === null) {
			view = null;
			return;
		}
		loadStudyPlan(session, ws, features).then(
			(loaded) => {
				if (mine === seq) view = loaded;
			},
			() => {
				if (mine === seq) view = null;
			}
		);
	}

	$effect(() => {
		void workspace;
		void features;
		load();
	});
	$effect(() => {
		const id = workspace?.id ?? null;
		const again = (touched: number): void => {
			if (touches(touched, id)) load();
		};
		const offLog = session.events.onChange(again);
		const offWrite = onStudyChange(session.study, again);
		return () => {
			offLog();
			offWrite();
		};
	});

	const line = $derived(
		view?.kind === 'ready' && view.pace.week.from === monday && view.pace.status !== 'reached'
			? { text: weekText(view.pace.week, itemsAreCharacters(view.target)), status: view.pace.status }
			: null
	);
</script>

{#if line !== null && line.text !== null}
	<div data-testid="plan-week-line">
		<Row label={t('weekly.plan.label')} sub={statusText(line.status)} value={line.text} href={PLAN_HREF} />
	</div>
{/if}
