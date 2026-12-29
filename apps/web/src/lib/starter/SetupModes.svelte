<script lang="ts">
	// Setup step 4, the study modes (modes.ts): the study goals as check rows (pick any; Words and Reading picked to
	// start), then "Customise" opens every mode by group (areas, card types, Practice drills) as switches over what the
	// goals say. The AI switch sits under the goals, on until switched off. The state is the caller's (bindable), so
	// going back to this step within the same mount keeps it.
	import { t, type MessageKey } from '#lib/i18n/index.ts';
	import { formatList } from '#lib/i18n/format.ts';
	import { DRILL_NAMES } from '#lib/features/practice/drillNames.ts';
	import { AI_DRILLS } from '#lib/features/practice/drillSwitches.ts';
	import { coreFeatures } from '#lib/features/index.ts';
	import { useSession } from '#lib/context/context.ts';
	import { Button, CheckRow, SectionHeading, SwitchRow } from '#lib/ui/index.ts';
	import { AI_MODE, GOAL_MODES, GOALS, modeOn, type Goal, type Mode, type ModeGroup } from './modes';

	let {
		modes,
		goals = $bindable(),
		own = $bindable(),
		open = $bindable(false)
	}: {
		/** The modes listed for the languages Setup made (modes.ts setupModes). */
		modes: readonly Mode[];
		goals: Goal[];
		/** The learner's own switches from Customise, over the goals. */
		own: Record<string, boolean>;
		open?: boolean;
	} = $props();

	const session = useSession();
	// The AI drills are offered only with AI switched on here and an AI key that works now (GET /api/ai/status); the
	// stored AI switch is not asked, since this step sets it.
	const aiDrills = $derived(own[AI_MODE] !== false && session.ai.available);

	const GOAL_TEXT: Record<Goal, [MessageKey, MessageKey]> = {
		words: ['app.setup.modes.goal.words', 'app.setup.modes.goal.wordsSub'],
		reading: ['app.setup.modes.goal.reading', 'app.setup.modes.goal.readingSub'],
		listening: ['app.setup.modes.goal.listening', 'app.setup.modes.goal.listeningSub'],
		writing: ['app.setup.modes.goal.writing', 'app.setup.modes.goal.writingSub']
	};
	const GROUP_TITLE: Record<ModeGroup, MessageKey> = {
		area: 'app.setup.modes.group.area',
		card: 'app.setup.modes.group.card',
		drill: 'app.setup.modes.group.drill'
	};
	const AREA_SUB: Record<string, MessageKey> = {
		reader: 'app.setup.features.reader',
		journal: 'app.setup.features.journal',
		grammar: 'app.setup.features.grammar',
		scripts: 'app.setup.features.scripts',
		courses: 'app.setup.features.courses',
		stats: 'app.setup.features.stats'
	};
	const CARD_TEXT: Record<string, [MessageKey, MessageKey]> = {
		reverse: ['study.cardType.reverse', 'app.setup.modes.card.reverse'],
		cloze: ['study.cardType.cloze', 'app.setup.modes.card.cloze'],
		listening: ['study.cardType.listening', 'app.setup.modes.card.listening'],
		dictation: ['study.cardType.dictation', 'app.setup.modes.card.dictation'],
		speaking: ['study.cardType.speaking', 'app.setup.modes.card.speaking']
	};
	const GROUPS: ModeGroup[] = ['area', 'card', 'drill'];

	function label(m: Mode): string {
		if (m.group === 'area') return coreFeatures.find((f) => f.id === m.id)?.title ?? m.id;
		if (m.group === 'card') return t(CARD_TEXT[m.id][0]);
		return DRILL_NAMES[m.id] ? t(DRILL_NAMES[m.id]) : m.id;
	}
	function sub(m: Mode): string | undefined {
		if (m.group === 'area') return AREA_SUB[m.id] ? t(AREA_SUB[m.id]) : undefined;
		if (m.group === 'card') return t(CARD_TEXT[m.id][1]);
		return undefined;
	}

	// What a goal turns on for the languages Setup made, by name (German lists articles and genders, Chinese measure
	// words and tone pairs); the general sentence only when none of its modes applies.
	function goalSub(goal: Goal): string {
		const names = GOAL_MODES[goal]
			.map((key) => modes.find((m) => m.key === key))
			.filter((m) => m !== undefined)
			.map(label);
		return names.length === 0 ? t(GOAL_TEXT[goal][1]) : formatList([...new Set(names)]);
	}

	function pick(goal: Goal, on: boolean): void {
		goals = on ? GOALS.filter((g) => g === goal || goals.includes(g)) : goals.filter((g) => g !== goal);
	}
</script>

<div class="goals" role="group" aria-label={t('app.setup.modes.title')}>
	{#each GOALS as goal (goal)}
		<CheckRow
			label={t(GOAL_TEXT[goal][0])}
			sub={goalSub(goal)}
			checked={goals.includes(goal)}
			onchange={(on) => pick(goal, on)}
		/>
	{/each}
</div>
<!-- No goal turns AI on or off: a learner who wants none says so here, once (Settings → Features later). Only with an
     AI key (owner rule, aiReady): without one there is nothing to switch, and the switch would offer what cannot run. -->
{#if session.ai.available}
	<SwitchRow
		label={t('app.setup.modes.ai.title')}
		sub={t('app.setup.modes.ai.sub')}
		checked={own[AI_MODE] ?? true}
		onchange={(on) => (own = { ...own, [AI_MODE]: on })}
	/>
{/if}
<p class="hint">{t('app.setup.modes.note')}</p>

<div class="more">
	<Button
		variant="plain"
		aria-expanded={open ? 'true' : 'false'}
		aria-controls="setup-modes-list"
		onclick={() => (open = !open)}
	>
		{open ? t('app.setup.modes.hideAll') : t('app.setup.modes.customise')}
	</Button>
</div>

<div id="setup-modes-list" class="list" hidden={!open}>
	{#if open}
		{#each GROUPS as group (group)}
			{@const list = modes.filter(
				(m) => m.group === group && !(m.group === 'drill' && !aiDrills && AI_DRILLS.includes(m.id))
			)}
			{#if list.length > 0}
				<section class="group" aria-labelledby="setup-modes-{group}">
					<SectionHeading id="setup-modes-{group}" text={t(GROUP_TITLE[group])} />
					{#each list as m (m.key)}
						<SwitchRow
							label={label(m)}
							sub={sub(m)}
							checked={modeOn(m.key, goals, own)}
							onchange={(on) => (own = { ...own, [m.key]: on })}
						/>
					{/each}
				</section>
			{/if}
		{/each}
	{/if}
</div>

<style>
	.goals,
	.list,
	.group {
		display: grid;
		gap: var(--space-2);
	}
	.hint {
		margin: var(--space-2) 0 0;
		font-size: var(--font-size-xs);
		line-height: var(--line-body);
		color: var(--readable-muted);
	}
	.more {
		display: flex;
		justify-content: flex-start;
	}
</style>
