<script lang="ts">
	// One group challenge (#334, docs/contracts/challenges/): its dates, the shared total, the caller's own target
	// (join, change, leave), each participant's progress with the ranking (shown to participants and the group's
	// group admins; numbers only), the caller's notice and deleting. The target names one of the caller's workspaces;
	// a course target picks a course of that language and a unit.
	import { onMount } from 'svelte';
	import { errorText } from '#lib/api/apiErrors.ts';
	import {
		deleteChallenge,
		joinChallenge,
		KINDS,
		leaveChallenge,
		loadChallenge,
		seeChallengeNotice,
		type ChallengeDetail,
		type ChallengeKind
	} from '#lib/api/challenges.ts';
	import { course as loadCourse, courses as listCourses, type CourseInfo } from '#lib/api/courses.ts';
	import { useSession } from '#lib/context/context.ts';
	import { titleIn } from '#lib/friends/view.ts';
	import { t } from '#lib/i18n/index.ts';
	import { languageLabel } from '#lib/languages/index.ts';
	import { Button, Field, Section, Select } from '#lib/ui/index.ts';
	import { bar, isoDate, kindLabel, noticeText, progressLine, stateOn, validAmount } from './view';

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
	let amount = $state('');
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
				amount = String(me.target);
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
				units = (co?.sections ?? []).flatMap((s) => s.units.map((u) => ({ value: u.id, label: t('challenges.join.unitOption', { n: ++n, title: titleIn(u.title) }) })));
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
			await act(() => joinChallenge(id, { workspaceId: ws, kind, amount: 0, course: courseId, unit }), t('challenges.join.done'));
			return;
		}
		const n = validAmount(amount, KINDS.find((k) => k.kind === kind));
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
	<p><a href="/challenges">{t('challenges.back')}</a></p>
	{#if error}<p class="error" role="alert">{error}</p>{/if}
	<p class="notice" role="status">{notice}</p>

	{#if missing && !detail}
		{#if notice === ''}<p class="muted">{t('challenges.missing')}</p>{/if}
	{:else if detail && c}
		<h1>{c.name}</h1>
		<p class="muted">
			{t('challenges.list.meta', { group: c.groupName, start: c.start, end: c.end })} ·
			{t(phase === 'upcoming' ? 'challenges.state.upcoming' : phase === 'ended' ? 'challenges.state.ended' : 'challenges.state.running')} ·
			{t('challenges.list.participants', { count: c.participants })}
		</p>

		{#if c.notice}
			<div class="row">
				<p class="strong">{noticeText(c)}</p>
				<Button disabled={busy} onclick={() => c.notice && act(() => seeChallengeNotice(id, c.notice!), '')}>{t('challenges.notice.dismiss')}</Button>
			</div>
		{/if}

		{#if detail.total}
			{@const b = bar(detail.total.amount, detail.total.target)}
			<Section title={t('challenges.total.title')}>
				<p>{progressLine(detail.total.kind, detail.total.amount, detail.total.target)}{detail.total.met ? ` · ${t('challenges.met')}` : ''}</p>
				<progress max={b.max} value={b.value} aria-label={t('challenges.total.bar')}></progress>
				<p class="muted small">{t('challenges.total.hint')}</p>
			</Section>
		{/if}

		{#if detail.canSeePeople}
			<Section title={t('challenges.people.title')}>
				{#if detail.people.length > 0}
					<ul class="list" aria-label={t('challenges.people.title')}>
						{#each detail.people as p (p.userId)}
							{@const b = bar(p.amount, p.target)}
							<li class="person">
								<span class="name">{p.me ? t('challenges.people.me', { name: p.username }) : p.username}{p.rank !== null ? ` · ${t('challenges.people.rank', { rank: p.rank })}` : ''}</span>
								<span class="muted small">{kindLabel(p.kind)} · {languageLabel(p.language)}</span>
								<span>{progressLine(p.kind, p.amount, p.target)}{p.met ? ` · ${t('challenges.met')}` : ''}</span>
								<progress max={b.max} value={b.value} aria-label={t('challenges.people.barNamed', { name: p.username })}></progress>
							</li>
						{/each}
					</ul>
				{:else}
					<p class="muted">{t('challenges.people.none')}</p>
				{/if}
			</Section>
		{:else}
			<p class="muted">{t('challenges.people.hidden')}</p>
		{/if}

		{#if phase !== 'ended'}
			<Section title={t(c.me ? 'challenges.join.changeTitle' : 'challenges.join.title')}>
				<form class="stack" onsubmit={join}>
					<Select label={t('challenges.join.workspace')} bind:value={workspace}
						options={workspaces.map((w) => ({ value: String(w.id), label: w.name || languageLabel(w.language) }))} />
					<Select label={t('challenges.join.kind')} bind:value={kind} options={KINDS.map((k) => ({ value: k.kind, label: kindLabel(k.kind) }))} />
					{#if kind === 'courseUnit'}
						<Select label={t('challenges.join.course')} bind:value={courseId} options={courseList.map((x) => ({ value: x.id, label: titleIn(x.title) || x.name }))} />
						<Select label={t('challenges.join.unit')} bind:value={unit} options={units} />
					{:else}
						<Field label={t('challenges.join.amount')} type="number" inputmode="numeric" min="1" bind:value={amount} />
					{/if}
					<p class="muted small">{t('challenges.join.privacy')}</p>
					{#if formError}<p class="error" role="alert">{formError}</p>{/if}
					<Button type="submit" variant="primary" disabled={busy}>{t(c.me ? 'challenges.join.change' : 'challenges.join.submit')}</Button>
				</form>
			</Section>
		{/if}

		<div class="row">
			{#if c.me}
				<Button disabled={busy} onclick={() => act(() => leaveChallenge(id), t('challenges.left'))}>{t('challenges.leave')}</Button>
			{/if}
			{#if c.canDelete}
				<Button disabled={busy} onclick={remove}>{t('challenges.delete')}</Button>
			{/if}
		</div>
	{/if}
</div>

<style>
	.challenge {
		max-width: 40rem;
	}

	h1 {
		margin: 0 0 var(--space-2);
		overflow-wrap: anywhere;
	}

	.list {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		gap: var(--space-3);
	}

	.person {
		display: grid;
		gap: var(--space-1);
		min-width: 0;
		overflow-wrap: anywhere;
	}

	.name,
	.strong {
		font-weight: var(--weight-strong);
	}

	progress {
		width: 100%;
		max-width: 20rem;
	}

	.stack {
		display: grid;
		gap: var(--space-3);
		max-width: 26rem;
	}

	.row {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		align-items: center;
		margin-block: var(--space-3);
	}

	.row p {
		margin: 0;
	}

	.muted {
		color: var(--readable-muted);
	}

	.small {
		font-size: var(--font-size-s);
	}

	.notice:empty {
		display: none;
	}

	.error {
		color: var(--readable-bad);
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
	}
</style>
