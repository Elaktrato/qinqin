<script lang="ts">
	// Group challenges (#334, docs/contracts/challenges/): the challenges of the caller's groups with their own
	// progress, making a challenge in a group where they may (group admins; members when the group allows it), and
	// the group admins' switch that allows it. The server computes every number.
	import { onMount } from 'svelte';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { createChallenge, KINDS, loadChallenges, setMembersCreate, type ChallengeKind, type ChallengesView } from '#lib/api/challenges.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Button, Field, Section, Select } from '#lib/ui/index.ts';
	import { bar, isoDate, kindLabel, noticeText, progressLine, stateOn, validAmount } from './view';

	let view = $state<ChallengesView | null>(null);
	let error = $state('');
	let notice = $state('');
	let busy = $state(false);
	const today = isoDate(new Date());

	let group = $state('');
	let name = $state('');
	let start = $state(today);
	let end = $state(isoDate(new Date(), 6));
	let totalKind = $state('');
	let totalAmount = $state('');
	let ranking = $state(false);
	let formError = $state('');

	const creatable = $derived(view?.groups.filter((g) => g.canCreate) ?? []);
	const led = $derived(view?.groups.filter((g) => g.groupAdmin) ?? []);
	const totalOptions = $derived([
		{ value: '', label: t('challenges.create.noTotal') },
		...KINDS.filter((k) => k.count).map((k) => ({ value: k.kind, label: kindLabel(k.kind) }))
	]);

	async function load(): Promise<void> {
		try {
			view = await loadChallenges();
			if (group === '' && creatable.length > 0) group = String(creatable[0].id);
			error = '';
		} catch (err) {
			error = errorText(err, t('challenges.error.load'));
		}
	}

	async function create(e: Event): Promise<void> {
		e.preventDefault();
		formError = '';
		if (name.trim() === '') {
			formError = t('challenges.create.nameMissing');
			return;
		}
		let total = null;
		if (totalKind !== '') {
			const amount = validAmount(totalAmount, KINDS.find((k) => k.kind === totalKind));
			if (amount === null) {
				formError = t('challenges.create.totalInvalid');
				return;
			}
			total = { kind: totalKind as ChallengeKind, amount };
		}
		if (busy) return;
		busy = true;
		try {
			await createChallenge(Number(group), { name: name.trim(), start, end, total, ranking });
			notice = t('challenges.create.done', { name: name.trim() });
			name = '';
			await load();
		} catch (err) {
			formError = errorText(err, t('challenges.error.action'));
		} finally {
			busy = false;
		}
	}

	async function toggle(groupId: number, on: boolean): Promise<void> {
		if (busy) return;
		busy = true;
		try {
			await setMembersCreate(groupId, on);
			notice = t(on ? 'challenges.settings.on' : 'challenges.settings.off');
			await load();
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

<div class="challenges">
	<h1>{t('challenges.title')}</h1>
	<p class="muted">{t('challenges.intro')}</p>
	{#if error}<p class="error" role="alert">{error}</p>{/if}
	<p class="notice" role="status">{notice}</p>

	<Section title={t('challenges.list.title')}>
		{#if view && view.challenges.length > 0}
			<ul class="list" aria-label={t('challenges.list.title')}>
				{#each view.challenges as c (c.id)}
					{@const phase = stateOn(c, today)}
					<li class="card">
						<h2 class="name"><a href={`/challenges/${c.id}`}>{c.name}</a></h2>
						<p class="muted small">
							{t('challenges.list.meta', { group: c.groupName, start: c.start, end: c.end })} ·
							{t(phase === 'upcoming' ? 'challenges.state.upcoming' : phase === 'ended' ? 'challenges.state.ended' : 'challenges.state.running')} ·
							{t('challenges.list.participants', { count: c.participants })}
						</p>
						{#if c.me}
							{@const b = bar(c.me.amount, c.me.target)}
							<p>{progressLine(c.me.kind, c.me.amount, c.me.target)}{c.me.met ? ` · ${t('challenges.met')}` : ''}</p>
							<progress max={b.max} value={b.value} aria-label={t('challenges.myBarNamed', { name: c.name })}></progress>
						{:else if phase !== 'ended'}
							<p class="muted small">{t('challenges.list.notJoined')}</p>
						{/if}
						{#if c.notice}<p class="small">{noticeText(c)}</p>{/if}
					</li>
				{/each}
			</ul>
		{:else if view}
			<p class="muted">{t('challenges.list.none')}</p>
		{/if}
	</Section>

	{#if creatable.length > 0}
		<Section title={t('challenges.create.title')}>
			<form class="stack" onsubmit={create}>
				<Select label={t('challenges.create.group')} bind:value={group} options={creatable.map((g) => ({ value: String(g.id), label: g.name }))} />
				<Field label={t('challenges.create.name')} bind:value={name} maxlength={80} autocomplete="off" />
				<div class="row">
					<Field label={t('challenges.create.start')} type="date" bind:value={start} />
					<Field label={t('challenges.create.end')} type="date" bind:value={end} />
				</div>
				<Select label={t('challenges.create.total')} hint={t('challenges.create.totalHint')} bind:value={totalKind} options={totalOptions} />
				{#if totalKind !== ''}
					<Field label={t('challenges.create.totalAmount')} type="number" inputmode="numeric" min="1" bind:value={totalAmount} />
				{/if}
				<label class="check"><input type="checkbox" bind:checked={ranking} /> {t('challenges.create.ranking')}</label>
				<p class="muted small">{t('challenges.create.privacy')}</p>
				{#if formError}<p class="error" role="alert">{formError}</p>{/if}
				<Button type="submit" variant="primary" disabled={busy}>{t('challenges.create.submit')}</Button>
			</form>
		</Section>
	{/if}

	{#if led.length > 0}
		<Section title={t('challenges.settings.title')}>
			<div class="stack">
				{#each led as g (g.id)}
					<label class="check">
						<input type="checkbox" checked={g.membersCreate} disabled={busy} onchange={(e) => toggle(g.id, (e.currentTarget as HTMLInputElement).checked)} />
						{t('challenges.settings.membersCreate', { group: g.name })}
					</label>
				{/each}
			</div>
		</Section>
	{/if}
</div>

<style>
	.challenges {
		max-width: 40rem;
	}

	h1 {
		margin: 0 0 var(--space-2);
	}

	h2.name {
		font-size: inherit;
		margin: 0;
		overflow-wrap: anywhere;
	}

	.list {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		gap: var(--space-3);
	}

	.card {
		display: grid;
		gap: var(--space-1);
		min-width: 0;
		padding-block-end: var(--space-3);
		border-block-end: 1px solid var(--line);
	}

	.card p {
		margin: 0;
		overflow-wrap: anywhere;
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
		gap: var(--space-3);
	}

	.check {
		display: flex;
		gap: var(--space-2);
		align-items: center;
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
