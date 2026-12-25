// Stats as a core feature (#295, lib/features): its widgets, on Home only while Stats is on. The pages are Progress
// (#363: /stats, /stats/characters, /stats/forecast, /stats/goals, /stats/week, /stats/year and /stats/milestones), which FeatureGate guards in
// routes/stats/+layout.svelte; Progress draws its own views, not widgets. The components stay in lib/widgets.
import type { FeatureDef } from '#lib/features/index.ts';
import { t } from '#lib/i18n/index.ts';
import { hasCharacterMap } from '#lib/languages/profiles.ts';
import ActivityHeatmap from '#lib/activity/ActivityHeatmap.svelte';
import ActivityHome from '#lib/widgets/ActivityHome.svelte';
import CharacterMapSummary from '#lib/widgets/CharacterMapSummary.svelte';
import ReviewsPerDayWidget from '#lib/widgets/ReviewsPerDayWidget.svelte';
import ReviewForecastWidget from '#lib/widgets/ReviewForecastWidget.svelte';
import SummaryWidget from '#lib/widgets/SummaryWidget.svelte';

export const statsDef: FeatureDef = {
	widgets: [
		{
			id: 'activity-heatmap',
			get title() {
				return t('widgets.activity.title');
			},
			get description() {
				return t('widgets.activity.description');
			},
			owner: 'stats',
			size: 'wide',
			surfaces: ['home'],
			component: ActivityHeatmap,
			// Home shows the layout chosen in its edit mode (#493).
			homeComponent: ActivityHome
		},
		{
			id: 'character-map-summary',
			get title() {
				return t('widgets.characters.title');
			},
			get description() {
				return t('widgets.characters.description');
			},
			owner: 'stats',
			size: 'normal',
			appliesTo: hasCharacterMap,
			surfaces: ['home'],
			component: CharacterMapSummary
		},
		{
			id: 'summary-numbers',
			get title() {
				return t('widgets.summary.title');
			},
			get description() {
				return t('widgets.summary.description');
			},
			owner: 'stats',
			size: 'wide',
			surfaces: ['home'],
			component: SummaryWidget
		},
		{
			id: 'reviews-per-day',
			get title() {
				return t('widgets.reviewsPerDay.title');
			},
			get description() {
				return t('widgets.reviewsPerDay.description');
			},
			owner: 'stats',
			size: 'wide',
			surfaces: ['home'],
			component: ReviewsPerDayWidget
		},
		{
			// #304: the reviews and new cards of the coming days; flashcards data only.
			id: 'review-forecast',
			get title() {
				return t('widgets.forecast.title');
			},
			get description() {
				return t('widgets.forecast.description');
			},
			owner: 'stats',
			requires: ['flashcards'],
			size: 'wide',
			surfaces: ['home'],
			// Home: this week as a small strip; the full forecast is Progress → Forecast.
			component: ReviewForecastWidget
		}
	]
};
