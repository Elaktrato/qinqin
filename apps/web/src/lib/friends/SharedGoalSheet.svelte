<script lang="ts">
	// A shared goal (#236; #364 SharedGoal board): a bottom sheet — which friends (check rows; one proposal each: a
	// shared goal is between two people) and the minutes a day on a stepper (5 to 240), with what the goal shows each
	// of you; one primary Propose. Each friend accepts or declines on their own.
	//
	// API: <SharedGoalSheet bind:open friends chosen? onproposed />
	//   friends  { userId, username }[] who may get a proposal (no goal running with them)
	//   chosen   the friends checked when it opens
	import { errorText } from '#lib/api/apiErrors.ts';
	import { GOAL_MINUTES, setPairGoal } from '#lib/api/friends.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Button, CheckGrid, Sheet, Stepper } from '#lib/ui/index.ts';

	let {
		open = $bindable(false),
		friends,
		chosen = [],
		onproposed
	}: {
		open?: boolean;
		friends: readonly { userId: number; username: string }[];
		chosen?: number[];
		onproposed: (names: string[]) => void;
	} = $props();

	let values = $state<string[]>([]);
	let minutes = $state(30);
	let busy = $state(false);
	let error = $state('');
	let wasOpen = false;

	$effect(() => {
		if (open && !wasOpen) {
			values = chosen.map(String);
			error = '';
		}
		wasOpen = open;
	});

	async function propose(e: SubmitEvent): Promise<void> {
		e.preventDefault();
		if (busy || values.length === 0) return;
		busy = true;
		error = '';
		const names: string[] = [];
		try {
			for (const f of friends.filter((x) => values.includes(String(x.userId)))) {
				await setPairGoal(f.userId, minutes);
				names.push(f.username);
			}
			open = false;
			onproposed(names);
		} catch (err) {
			error = errorText(err, t('friends.error.action'));
			if (names.length > 0) onproposed(names);
		} finally {
			busy = false;
		}
	}
</script>

<Sheet bind:open label={t('friends.goal.sheetTitle')} title={t('friends.goal.sheetTitle')}>
	<form class="goal" onsubmit={propose}>
		<p class="quiet">{t('friends.goal.privacy')}</p>
		<CheckGrid
			label={t('friends.goal.with')}
			bind:values
			columns={1}
			options={friends.map((f) => ({ value: String(f.userId), label: f.username }))}
		/>
		<Stepper
			label={t('friends.goal.perDay')}
			bind:value={minutes}
			min={GOAL_MINUTES.min}
			max={GOAL_MINUTES.max}
			step={5}
			format={(v) => t('friends.goal.minutesValue', { count: v })}
			lessLabel={t('friends.goal.less')}
			moreLabel={t('friends.goal.more')}
		/>
		{#if error}<p class="error" role="alert">{error}</p>{/if}
		<Button type="submit" variant="primary" wide disabled={values.length === 0} {busy}>
			{t('friends.goal.propose')}
		</Button>
	</form>
</Sheet>

<style>
	.goal {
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
