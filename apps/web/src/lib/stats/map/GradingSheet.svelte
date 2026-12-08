<script lang="ts">
	// "Change" on the character map (#163, #363; ProgressGrading board, design §12): which characters the map shows,
	// as a bottom sheet — what it is grouped by (the grading), the levels you study of a level pack, and whether the
	// characters outside the pack join at the end. Each choice is saved at once by the page (the workspace's
	// `masteryMap` setting, docs/contracts/settings/mastery-map.json); Done closes the sheet.
	import { t } from '#lib/i18n/index.ts';
	import Button from '#lib/ui/Button.svelte';
	import CheckGrid from '#lib/ui/CheckGrid.svelte';
	import RadioList from '#lib/ui/RadioList.svelte';
	import SectionHeading from '#lib/ui/SectionHeading.svelte';
	import Sheet from '#lib/ui/Sheet.svelte';
	import SwitchRow from '#lib/ui/SwitchRow.svelte';
	import type { StudyLevel } from '#lib/stats/mapView.ts';

	let {
		open = $bindable(false),
		gradings,
		grading,
		gradingLabel,
		levels,
		count,
		includeOutside,
		error,
		ongrading,
		onlevels,
		onoutside
	}: {
		open?: boolean;
		gradings: { value: string; label: string }[];
		grading: string;
		/** The grading's name, for the outside switch ("Include characters outside HSK"). */
		gradingLabel: string;
		/** A level pack's levels and the study set; null for a built-in grading. */
		levels: { all: StudyLevel[]; set: StudyLevel[] } | null;
		/** The characters the map shows now. */
		count: number;
		includeOutside: boolean;
		/** A failed save, said in the sheet. */
		error: string;
		ongrading: (value: string) => void;
		/** The new study set (level ords, never empty). */
		onlevels: (ords: number[]) => void;
		onoutside: (on: boolean) => void;
	} = $props();

	const setValues = $derived(levels?.set.map((level) => String(level.ord)) ?? []);
	const levelOptions = $derived(
		levels?.all.map((level) => ({
			value: String(level.ord),
			label: level.name,
			// The last level of the set stays: the map always shows something.
			disabled: setValues.length === 1 && setValues[0] === String(level.ord)
		})) ?? []
	);
</script>

<Sheet bind:open label={t('stats.map.sheet.label')}>
	<div class="grading">
		<section aria-labelledby="grading-by">
			<SectionHeading id="grading-by" text={t('stats.map.sheet.groupBy')} />
			<RadioList label={t('stats.map.sheet.groupBy')} value={grading} options={gradings} onchange={ongrading} />
		</section>

		{#if levels !== null}
			<section aria-labelledby="grading-levels">
				<SectionHeading id="grading-levels" text={t('stats.map.studyLevels')}>
					{#snippet actions()}<span class="count">{t('stats.map.sheet.count', { count })}</span>{/snippet}
				</SectionHeading>
				<CheckGrid
					label={t('stats.map.studyLevels')}
					values={setValues}
					options={levelOptions}
					onchange={(values) => {
						if (values.length > 0) onlevels(values.map(Number).sort((a, b) => a - b));
					}}
				/>
			</section>
			<SwitchRow
				label={t('stats.map.includeOutside', { grading: gradingLabel })}
				sub={includeOutside ? t('stats.map.sheet.outsideOn') : t('stats.map.sheet.outsideOff')}
				checked={includeOutside}
				onchange={onoutside}
			/>
		{/if}

		{#if error}<p class="error" role="alert">{error}</p>{/if}

		<Button variant="primary" wide type="button" onclick={() => (open = false)}>{t('common.action.done')}</Button>
	</div>
</Sheet>

<style>
	.grading {
		display: grid;
		gap: var(--space-4);
	}
	.count {
		font-size: var(--font-size-xs);
		color: var(--readable-muted);
	}
	.error {
		margin: 0;
		color: var(--readable-bad);
	}
</style>
