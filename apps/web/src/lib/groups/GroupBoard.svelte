<script lang="ts">
	// A group's weekly board (docs/contracts/group-board/): members who opt in see each other's week (days active,
	// reviews, study minutes) as a small leaderboard. Off by default and mutual: someone not on the board sees only
	// how many people are on it and the Join button; someone on it sees everyone on it, this week or last, ranked by
	// the measure they pick, and can leave. Numbers only. Shown only when the session may use social features
	// (#319 social, checked by the caller).
	//
	// API: <GroupBoard groupId />
	import { errorText } from '#lib/api/apiErrors.ts';
	import { loadBoard, setOnBoard, type Board, type BoardMeasure, type BoardWeek } from '#lib/api/groupBoard.ts';
	import { t } from '#lib/i18n/index.ts';
	import { ActionPair, BarRow, Button, InlineChoice, Section } from '#lib/ui/index.ts';
	import { amountOf, MEASURES, ordered, shareOf } from './board';

	let { groupId }: { groupId: number } = $props();

	let week = $state<BoardWeek>('current');
	let measure = $state<BoardMeasure>('days');
	let board = $state<Board | null>(null);
	let error = $state('');
	let busy = $state(false);

	let asked = 0;

	// Only the newest request's answer lands, so a quick week switch or Join cannot be overwritten by an older one.
	async function load(): Promise<void> {
		const mine = ++asked;
		try {
			const b = await loadBoard(groupId, week);
			if (mine !== asked) return;
			board = b;
			error = '';
		} catch (err) {
			if (mine === asked) error = errorText(err, t('groups.board.loadError'));
		}
	}

	$effect(() => {
		void week;
		void load();
	});

	async function set(on: boolean): Promise<void> {
		if (busy) return;
		busy = true;
		try {
			await setOnBoard(groupId, on);
			await load();
		} catch (err) {
			error = errorText(err, t('groups.board.saveError'));
		} finally {
			busy = false;
		}
	}

	// Rows of another week than the one chosen (its answer still on the way, or failed) are not shown under its label.
	const rows = $derived(board && board.week === week ? ordered(board.people, measure) : []);
	const amountText = (m: BoardMeasure, count: number): string =>
		m === 'days'
			? t('groups.board.amount.days', { count })
			: m === 'reviews'
				? t('groups.board.amount.reviews', { count })
				: t('groups.board.amount.minutes', { count });
	const measureText = (m: BoardMeasure): string =>
		m === 'days'
			? t('groups.board.measure.days')
			: m === 'reviews'
				? t('groups.board.measure.reviews')
				: t('groups.board.measure.minutes');
</script>

<Section title={t('groups.board.title')}>
	<p class="muted">{t('groups.board.intro')}</p>
	{#if error}<p class="error" role="alert">{error}</p>{/if}
	{#if board === null}
		{#if !error}<p class="muted" role="status">{t('groups.loading')}</p>{/if}
	{:else if !board.on}
		<p>
			{board.others === 0 ? t('groups.board.othersNone') : t('groups.board.others', { count: board.others })}
		</p>
		<p class="muted">{t('groups.board.mutual')}</p>
		<Button icon="add" disabled={busy} onclick={() => set(true)}>{t('groups.board.join')}</Button>
	{:else}
		<InlineChoice
			label={t('groups.board.week')}
			bind:value={week}
			options={[
				{ value: 'current', label: t('groups.board.week.current') },
				{ value: 'last', label: t('groups.board.week.last') }
			]}
		/>
		<InlineChoice
			label={t('groups.board.measure')}
			bind:value={measure}
			options={MEASURES.map((m) => ({ value: m, label: measureText(m) }))}
		/>
		<ol class="rows" aria-busy={board.week !== week}>
			{#each rows as p (p.userId)}
				{@const name = p.me ? t('groups.members.you', { name: p.username }) : p.username}
				{@const rank = p.ranks[measure]}
				<li>
					<BarRow
						label={rank !== null ? t('groups.board.ranked', { rank, name }) : name}
						value={amountText(measure, amountOf(p, measure))}
						share={shareOf(p, board.people, measure)}
					/>
				</li>
			{/each}
		</ol>
		{#if board.others === 0}
			<p class="muted">{t('groups.board.alone')}</p>
		{/if}
		<ActionPair quiet={{ label: t('groups.board.leave'), onclick: () => set(false), disabled: busy }} />
	{/if}
</Section>

<style>
	.muted {
		margin: 0;
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
	.rows {
		display: grid;
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.error {
		color: var(--readable-bad);
		margin: 0;
	}
</style>
