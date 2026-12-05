// The core app's own widgets: they exist whatever features are switched on.
// The statistics widgets (heatmap, character map, summary, reviews per day)
// belong to the Stats feature since #295 (lib/stats/manifest.ts).

import { t } from '#lib/i18n/index.ts';
import DailyGoalWidget from './DailyGoalWidget.svelte';
import WeeklySummaryWidget from './WeeklySummaryWidget.svelte';
import StudyPlanHome from '#lib/studyplan/StudyPlanHome.svelte';
import StudyPlanWidget from '#lib/studyplan/StudyPlanWidget.svelte';
import type { WidgetDef } from './types';

export const coreWidgets: WidgetDef[] = [
	{
		id: 'daily-goal',
		get title() {
			return t('widgets.goal.title');
		},
		get description() {
			return t('widgets.goal.description');
		},
		owner: 'core',
		size: 'normal',
		// Home only: Stats stays as it was for learners without a goal.
		surfaces: ['home'],
		component: DailyGoalWidget
	},
	{
		id: 'study-plan',
		get title() {
			return t('widgets.plan.title');
		},
		get description() {
			return t('widgets.plan.description');
		},
		owner: 'core',
		size: 'normal',
		// Home shows it once a target is set (#226); Stats always, with "Set a target" while there is none.
		surfaces: ['home', 'stats'],
		component: StudyPlanWidget,
		homeComponent: StudyPlanHome
	},
	{
		id: 'weekly-summary',
		get title() {
			return t('widgets.week.title');
		},
		get description() {
			return t('widgets.week.description');
		},
		owner: 'core',
		size: 'normal',
		// Home only, as the daily goal: Stats has the Week tab.
		surfaces: ['home'],
		component: WeeklySummaryWidget
	}
];
