<script lang="ts">
	// One group challenge (#334, docs/contracts/challenges/; #364 ChallengePage board): its group and dates, the shared
	// total as a big number with its line, Everyone's progress with the ranking (shown to participants and the group's
	// group admins; numbers only), Your part — the target in one of your workspaces (a course target picks a course of
	// that language and a unit; the amount on a stepper) — and Leave and Delete as text at the bottom. The notices
	// (met, ends soon) are banners and inbox items.
	import { onMount } from 'svelte';
	import { errorText } from '#lib/api/apiErrors.ts';
	import {
		deleteChallenge,
		joinChallenge,
		KINDS,
		leaveChallenge,
		loadChallenge,
		type ChallengeDetail,
		type ChallengeKind
	} from '#lib/api/challenges.ts';
	import { course as loadCourse, courses as listCourses, type CourseInfo } from '#lib/api/courses.ts';
	import { useSession } from '#lib/context/context.ts';
	import { titleIn } from '#lib/friends/view.ts';
	import { t } from '#lib/i18n/index.ts';
	import { languageLabel } from '#lib/languages/index.ts';
	import Avatar from '#lib/frame/Avatar.svelte';
	import { formatDay } from '#lib/i18n/format.ts';
	import {
		ActionPair,
		Button,
		ConfirmSheet,
		PageHead,
		ProgressLine,
		ProgressRow,
		Section,
		Select,
		StateNote,
		Stepper
	} from '#lib/ui/index.ts';
	import { isoDate, kindLabel, leftText, progressLine, stateOn, validAmount } from './view';

	let { id }: { id: number } = $props();
	const session = useSession();
	const today = isoDate(new Date());

	let detail = $state<ChallengeDetail | null>(null);
	let missing = $state(false);
	let error = $state('');
	let notice = $state('');
	let busy = $state(false);

	let workspace = $state('');
	let kind = $state<ChallengeKind>('reviews');
	let amount = $state(10);
	let deleting = $state(false);
	let courseId = $state('');
	let unit = $state('');
	let courseList = $state<CourseInfo[]>([]);
	let units = $state<{ value: string; label: string }[]>([]);
	let formError = $state('');

	const workspaces = $derived(session.workspaces.list);
	const wsLanguage = $derived(workspaces.find((w) => String(w.id) === workspace)?.language ?? '');
	const c = $derived(detail?.challenge ?? null);
	const phase = $derived(c ? stateOn(c, today) : 'running');

	async function load(): Promise<void> {
		try {
			detail = await loadChallenge(id);
			missing = detail === null;
			const me = detail?.challenge.me;
			if (me) {
				workspace = String(me.workspaceId);
				kind = me.kind;
				amount = me.target;
				courseId = me.course;
				unit = me.unit;
			} else if (workspace === '' && workspaces.length > 0) {
				workspace = String((session.workspaces.current ?? workspaces[0]).id);
			}
			error = '';
		} catch (err) {
			error = errorText(err, t('challenges.error.load'));
			missing = true;
		}
	}

	// A course target: the courses of the workspace's language, then the units of the chosen course.
	$effect(() => {
		if (kind !== 'courseUnit' || wsLanguage === '') return;
		listCourses(wsLanguage)
			.then((list) => {
				courseList = list;
				if (!list.some((x) => x.id === courseId)) courseId = list[0]?.id ?? '';
			})
			.catch(() => (courseList = []));
	});
	$effect(() => {
		if (kind !== 'courseUnit' || courseId === '') return;
		loadCourse(courseId)
			.then((co) => {
				let n = 0;
				units = (co?.sections ?? []).flatMap((s) =>
					s.units.map((u) => ({
						value: u.id,
						label: t('challenges.join.unitOption', { n: ++n, title: titleIn(u.title) })
					}))
				);
				if (!units.some((u) => u.value === unit)) unit = units[0]?.value ?? '';
			})
			.catch(() => (units = []));
	});

	async function act(run: () => Promise<unknown>, done: string): Promise<boolean> {
		if (busy) return false;
		busy = true;
		error = '';
		try {
			await run();
			notice = done;
			await load();
			return true;
		} catch (err) {
			error = errorText(err, t('challenges.error.action'));
			return false;
		} finally {
			busy = false;
		}
	}

	async function join(e: Event): Promise<void> {
		e.preventDefault();
		formError = '';
		const ws = Number(workspace);
		if (!ws) {
			formError = t('challenges.join.noWorkspace');
			return;
		}
		if (kind === 'courseUnit') {
			if (courseId === '' || unit === '') {
				formError = t('challenges.join.noCourse');
				return;
			}
			await act(
				() => joinChallenge(id, { workspaceId: ws, kind, amount: 0, course: courseId, unit }),
				t('challenges.join.done')
			);
			return;
		}
		const n = validAmount(
			String(amount),
			KINDS.find((k) => k.kind === kind)
		);
		if (n === null) {
			formError = t('challenges.join.amountInvalid', { max: KINDS.find((k) => k.kind === kind)?.max ?? 1 });
			return;
		}
		await act(() => joinChallenge(id, { workspaceId: ws, kind, amount: n }), t('challenges.join.done'));
	}

	async function remove(): Promise<void> {
		if (busy) return;
		busy = true;
		error = '';
		try {
			await deleteChallenge(id);
			deleting = false;
			detail = null;
			missing = true;
			notice = t('challenges.deleted');
		} catch (err) {
			error = errorText(err, t('challenges.error.action'));
		} finally {
			busy = false;
		}
	}

	onMount(() => {
		void load();
	});
</script>

<div class="challenge">
	{#if missing && !detail}
		<PageHead title={t('challenges.title')} back="/challenges" backLabel={t('challenges.back')} />
		{#if notice === ''}
			<StateNote
				kind="not-found"
				title={t('challenges.title')}
				text={t('challenges.missing')}
				action={{ label: t('challenges.back'), href: '/challenges' }}
			/>
		{:else}
			<p class="status" role="status">{notice}</p>
		{/if}
	{:else if detail && c}
		<PageHead
			title={c.name}
			back="/challenges"
			backLabel={t('challenges.back')}
			big
			sub={[
				c.groupName,
				phase === 'running'
					? leftText(c.end, today)
					: phase === 'upcoming'
						? t('challenges.page.starts', { date: formatDay(c.start) })
						: t('challenges.card.ended'),
				t('challenges.list.participants', { count: c.participants })
			].join(' · ')}
		/>
		{#if error}<p class="error" role="alert">{error}</p>{/if}
		<p class="status" role="status">{notice}</p>

		{#if detail.total}
			{@const tot = detail.total}
			<div class="total">
				<p class="big">
					<strong>{tot.amount}</strong>
					<span class="of">{t('challenges.page.of', { target: tot.target })}</span>
				</p>
				<ProgressLine
					label={t('challenges.total.bar')}
					value={Math.min(tot.amount, tot.target)}
					max={Math.max(1, tot.target)}
					text={progressLine(tot.kind, tot.amount, tot.target)}
				/>
				<p class="quiet">
					{progressLine(tot.kind, tot.amount, tot.target)}{tot.met ? ` · ${t('challenges.met')}` : ''} · {t(
						'challenges.total.hint'
					)}
				</p>
			</div>
		{/if}

		<Section title={t('challenges.people.everyone')}>
			{#if detail.canSeePeople}
				{#each detail.people as p (p.userId)}
					<ProgressRow
						label={(p.me ? t('challenges.people.me', { name: p.username }) : p.username) +
							(p.rank !== null ? ` · ${t('challenges.people.rank', { rank: p.rank })}` : '')}
						sub={`${kindLabel(p.kind)} · ${languageLabel(p.language)}`}
						value={p.amount}
						max={p.target}
						done={p.met}
						valueText={progressLine(p.kind, p.amount, p.target) +
							(p.met ? ` · ${t('challenges.met')}` : '')}
					>
						{#snippet lead()}<Avatar name={p.username} size="s" />{/snippet}
					</ProgressRow>
				{:else}
					<p class="quiet">{t('challenges.people.none')}</p>
				{/each}
			{:else}
				<p class="quiet">{t('challenges.people.hidden')}</p>
			{/if}
		</Section>

		{#if phase !== 'ended'}
			<Section title={t('challenges.page.yourPart')}>
				<form class="stack" onsubmit={join}>
					<Select
						label={t('challenges.join.workspace')}
						bind:value={workspace}
						options={workspaces.map((w) => ({
							value: String(w.id),
							label: w.name || languageLabel(w.language)
						}))}
					/>
					<Select
						label={t('challenges.join.kind')}
						bind:value={kind}
						options={KINDS.map((k) => ({ value: k.kind, label: kindLabel(k.kind) }))}
					/>
					{#if kind === 'courseUnit'}
						<Select
							label={t('challenges.join.course')}
							bind:value={courseId}
							options={courseList.map((x) => ({ value: x.id, label: titleIn(x.title) || x.name }))}
						/>
						<Select label={t('challenges.join.unit')} bind:value={unit} options={units} />
					{:else}
						<Stepper
							label={t('challenges.join.amount')}
							sub={t('challenges.page.amountSub')}
							bind:value={amount}
							min={1}
							max={KINDS.find((k) => k.kind === kind)?.max ?? 1}
							step={kind === 'reviews' || kind === 'readingMinutes' ? 10 : 1}
							lessLabel={t('challenges.create.less')}
							moreLabel={t('challenges.create.more')}
						/>
					{/if}
					<p class="quiet">{t('challenges.join.privacy')}</p>
					{#if formError}<p class="error" role="alert">{formError}</p>{/if}
					<Button type="submit" variant="primary" wide disabled={busy}>
						{t(c.me ? 'challenges.join.change' : 'challenges.join.submit')}
					</Button>
				</form>
			</Section>
		{/if}

		<ActionPair
			quiet={c.me
				? {
						label: t('challenges.leave'),
						onclick: () => void act(() => leaveChallenge(id), t('challenges.left')),
						disabled: busy
					}
				: undefined}
			danger={c.canDelete
				? { label: t('challenges.delete'), onclick: () => (deleting = true), disabled: busy }
				: undefined}
		/>
		<ConfirmSheet
			bind:open={deleting}
			title={t('challenges.page.deleteTitle', { name: c.name })}
			text={t('challenges.page.deleteText')}
			confirmLabel={t('challenges.delete')}
			{busy}
			{error}
			onconfirm={() => void remove()}
		/>
	{:else}
		<p class="quiet" role="status">{t('groups.loading')}</p>
	{/if}
</div>

<style>
	.challenge {
		display: grid;
		gap: var(--space-4);
	}
	.total {
		display: grid;
		gap: var(--space-2);
	}
	.big {
		margin: 0;
		font-size: var(--font-size-xl);
		line-height: var(--line-tight);
	}
	.big strong {
		font-weight: var(--weight-heavy);
	}
	.of {
		font-size: var(--font-size-m);
		color: var(--readable-muted);
	}
	.stack {
		display: grid;
		gap: var(--space-3);
	}
	.quiet,
	.status,
	.error {
		margin: 0;
		font-size: var(--font-size-s);
	}
	.quiet,
	.status {
		color: var(--readable-muted);
	}
	.status:empty {
		display: none;
	}
	.error {
		color: var(--readable-bad);
	}
</style>
