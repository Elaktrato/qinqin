<script lang="ts">
	// Start a challenge (#334; #364 ChallengeNew board): a bottom sheet in a group where the person may (group admins;
	// members when the group allows it) — which group (when there is a choice), the name, how long (from today: a
	// week, two weeks, a month), an optional shared total (what counts and how much, with a stepper) and the ranking.
	// Each person sets their own target when they join; nobody is in a challenge without joining it.
	//
	// API: <ChallengeNew bind:open groups groupId? oncreated />
	import { errorText } from '#lib/api/apiErrors.ts';
	import { createChallenge, KINDS, type ChallengeGroup, type ChallengeKind } from '#lib/api/challenges.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Button, Field, InlineChoice, RadioList, Select, Sheet, Stepper, SwitchRow } from '#lib/ui/index.ts';
	import { isoDate, kindLabel } from './view';

	let {
		open = $bindable(false),
		groups,
		groupId,
		oncreated
	}: {
		open?: boolean;
		groups: readonly ChallengeGroup[];
		groupId?: number;
		oncreated: (id: number) => void;
	} = $props();

	const LENGTHS = { week: 7, twoWeeks: 14, month: 30 } as const;
	const STEPS: Partial<Record<ChallengeKind, number>> = {
		reviews: 100,
		readingMinutes: 60,
		lessons: 5,
		grammarPoints: 5,
		journalEntries: 5
	};
	const START: Partial<Record<ChallengeKind, number>> = {
		reviews: 500,
		readingMinutes: 300,
		lessons: 20,
		grammarPoints: 10,
		journalEntries: 10
	};

	let group = $state('');
	let name = $state('');
	let length = $state<keyof typeof LENGTHS>('week');
	let totalKind = $state('');
	let amount = $state(500);
	let ranking = $state(false);
	let busy = $state(false);
	let error = $state('');
	let nameError = $state('');

	$effect(() => {
		if (group === '') group = String(groupId ?? groups[0]?.id ?? '');
	});
	$effect(() => {
		const k = totalKind as ChallengeKind;
		if (START[k]) amount = START[k]!;
	});

	const spec = $derived(KINDS.find((k) => k.kind === totalKind));
	const totals = [
		{ value: '', label: t('challenges.create.noTotal') },
		...KINDS.filter((k) => k.count).map((k) => ({ value: k.kind, label: kindLabel(k.kind) }))
	];

	async function submit(e: SubmitEvent): Promise<void> {
		e.preventDefault();
		nameError = name.trim() === '' ? t('challenges.create.nameMissing') : '';
		if (nameError || busy || group === '') return;
		busy = true;
		error = '';
		const now = new Date();
		try {
			const c = await createChallenge(Number(group), {
				name: name.trim(),
				start: isoDate(now),
				end: isoDate(now, LENGTHS[length] - 1),
				total: spec ? { kind: spec.kind, amount: Math.max(1, Math.min(spec.max, amount)) } : null,
				ranking
			});
			open = false;
			name = '';
			oncreated(c.id);
		} catch (err) {
			error = errorText(err, t('challenges.error.action'));
		} finally {
			busy = false;
		}
	}
</script>

<Sheet bind:open label={t('challenges.create.title')} title={t('challenges.create.title')}>
	<form class="new" onsubmit={submit}>
		{#if groups.length > 1}
			<Select
				label={t('challenges.create.group')}
				bind:value={group}
				options={groups.map((g) => ({ value: String(g.id), label: g.name }))}
			/>
		{/if}
		<Field
			label={t('challenges.create.name')}
			placeholder={t('challenges.create.placeholder')}
			bind:value={name}
			maxlength={80}
			error={nameError}
			autocomplete="off"
		/>
		<InlineChoice
			label={t('challenges.create.length')}
			bind:value={length}
			options={[
				{ value: 'week', label: t('challenges.create.week') },
				{ value: 'twoWeeks', label: t('challenges.create.twoWeeks') },
				{ value: 'month', label: t('challenges.create.month') }
			]}
		/>
		<RadioList label={t('challenges.create.total')} bind:value={totalKind} options={totals} />
		{#if spec}
			<Stepper
				label={t('challenges.create.totalAmount')}
				sub={kindLabel(spec.kind)}
				bind:value={amount}
				min={1}
				max={spec.max}
				step={STEPS[spec.kind] ?? 1}
				lessLabel={t('challenges.create.less')}
				moreLabel={t('challenges.create.more')}
			/>
		{/if}
		<SwitchRow
			label={t('challenges.create.rankingShort')}
			sub={t('challenges.create.rankingSub')}
			bind:checked={ranking}
		/>
		<p class="quiet">{t('challenges.create.privacy')}</p>
		{#if error}<p class="error" role="alert">{error}</p>{/if}
		<Button type="submit" variant="primary" wide {busy}>{t('challenges.create.submit')}</Button>
	</form>
</Sheet>

<style>
	.new {
		display: grid;
		gap: var(--space-4);
	}
	.quiet,
	.error {
		margin: 0;
		font-size: var(--font-size-s);
	}
	.quiet {
		color: var(--readable-muted);
	}
	.error {
		color: var(--readable-bad);
	}
</style>
