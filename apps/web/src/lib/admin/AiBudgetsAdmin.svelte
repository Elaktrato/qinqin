<script lang="ts">
	// Settings → Admin → AI, the budgets of the server's key (#342, docs/contracts/ai-server/budget.json): the default
	// per person, everyone together, group budgets (per member) and overrides per person, then this month's spending.
	// Budgets are off until one is set; one only refuses new AI requests and starts again each month (UTC).
	import { onMount } from 'svelte';
	import { errorText } from '#lib/api/apiErrors.ts';
	import {
		getAIBudgets,
		setAIBudget,
		type AIBudgets,
		type BudgetLimits,
		type BudgetTarget
	} from '#lib/api/aiServer.ts';
	import { adminGroups, type AdminGroup } from '#lib/api/groups.ts';
	import { listUsers, type AdminUserDto } from '#lib/api/adminUsers.ts';
	import { t } from '#lib/i18n/index.ts';
	import { formatDate } from '#lib/i18n/format.ts';
	import { Row, SectionHeading, Select } from '#lib/ui/index.ts';
	import AiBudgetForm from './AiBudgetForm.svelte';
	import { EMPTY_BUDGET, budgetLine, effectiveLine, spentLine } from './aiBudgetView';

	let answer = $state<AIBudgets | null>(null);
	let groups = $state<AdminGroup[]>([]);
	let users = $state<AdminUserDto[]>([]);
	let error = $state('');
	let notice = $state('');
	let busy = $state(false);
	let editing = $state<string | null>(null); // 'server' | 'total' | 'group:<id>' | 'user:<id>'
	let addScope = $state<'group' | 'user'>('group');
	let addId = $state('');

	/** Reloads the budgets and the spending (after the key changed). */
	export async function load(): Promise<void> {
		try {
			[answer, groups, users] = await Promise.all([getAIBudgets(), adminGroups(), listUsers()]);
			error = '';
		} catch (err) {
			error = errorText(err, t('admin.aiServer.budget.loadError'));
		}
	}

	async function save(target: BudgetTarget, limits: BudgetLimits): Promise<void> {
		busy = true;
		notice = '';
		try {
			await setAIBudget(target, limits);
			editing = null;
			addId = '';
			notice = t('admin.aiServer.budget.saved');
			await load();
		} catch (err) {
			error = errorText(err, t('admin.aiServer.budget.saveError'));
		} finally {
			busy = false;
		}
	}

	const toggle = (id: string) => (editing = editing === id ? null : id);

	const addOptions = $derived(
		addScope === 'group'
			? groups
					.filter((g) => !answer?.groups.some((q) => q.id === g.id))
					.map((g) => ({ value: String(g.id), label: g.name }))
			: users
					.filter((u) => !answer?.users.some((q) => q.id === u.id))
					.map((u) => ({ value: String(u.id), label: u.username }))
	);

	onMount(() => void load());
</script>

<section aria-labelledby="ai-budgets-head">
	<SectionHeading text={t('admin.aiServer.budget.title')} id="ai-budgets-head" />
	<p class="hint">{t('admin.aiServer.budget.intro')}</p>
	<details class="how">
		<summary>{t('admin.aiServer.budget.how')}</summary>
		<p class="hint">{t('admin.aiServer.budget.details')}</p>
	</details>
	{#if error}<p class="error" role="alert">{error}</p>{/if}
	{#if notice}<p role="status" class="notice">{notice}</p>{/if}
	{#if answer}
		<ul class="cards" data-testid="ai-budgets">
			<li>
				<Row
					label={t('admin.aiServer.budget.server')}
					sub={budgetLine(answer.server)}
					value={t('admin.aiServer.budget.edit')}
					onclick={() => toggle('server')}
					disabled={busy}
				/>
				{#if editing === 'server'}
					<AiBudgetForm
						limits={answer.server}
						{busy}
						onsave={(l) => save({ scope: 'server' }, l)}
						testid="ai-budget-form-server"
					/>
				{/if}
			</li>
			<li>
				<Row
					label={t('admin.aiServer.budget.total')}
					sub={budgetLine(answer.total)}
					value={t('admin.aiServer.budget.edit')}
					onclick={() => toggle('total')}
					disabled={busy}
				/>
				{#if editing === 'total'}
					<AiBudgetForm limits={answer.total} {busy} onsave={(l) => save({ scope: 'total' }, l)} />
				{/if}
			</li>
			{#each answer.groups as q (q.id)}
				<li>
					<Row
						label={q.name}
						sub={`${t('admin.aiServer.budget.group')} · ${budgetLine(q.limits)}`}
						value={t('admin.aiServer.budget.edit')}
						onclick={() => toggle(`group:${q.id}`)}
						disabled={busy}
					/>
					{#if editing === `group:${q.id}`}
						<AiBudgetForm limits={q.limits} {busy} onsave={(l) => save({ scope: 'group', id: q.id }, l)} />
					{/if}
				</li>
			{/each}
			{#each answer.users as q (q.id)}
				<li>
					<Row
						label={q.name}
						sub={`${t('admin.aiServer.budget.user')} · ${budgetLine(q.limits)}`}
						value={t('admin.aiServer.budget.edit')}
						onclick={() => toggle(`user:${q.id}`)}
						disabled={busy}
					/>
					{#if editing === `user:${q.id}`}
						<AiBudgetForm limits={q.limits} {busy} onsave={(l) => save({ scope: 'user', id: q.id }, l)} />
					{/if}
				</li>
			{/each}
		</ul>
		<div class="add">
			<Select
				label={t('admin.aiServer.budget.addFor')}
				value={addScope}
				onchange={(e) => {
					// A new scope starts with nobody chosen: an id of one scope never targets the other.
					addScope = (e.currentTarget as HTMLSelectElement).value === 'user' ? 'user' : 'group';
					addId = '';
				}}
				options={[
					{ value: 'group', label: t('admin.aiServer.budget.group') },
					{ value: 'user', label: t('admin.aiServer.budget.user') }
				]}
			/>
			<Select
				label={t('admin.aiServer.budget.addWho')}
				bind:value={addId}
				options={[{ value: '', label: t('admin.aiServer.budget.choose') }, ...addOptions]}
			/>
		</div>
		{#if addId}
			<AiBudgetForm
				limits={EMPTY_BUDGET}
				{busy}
				onsave={(l) =>
					save(
						addScope === 'group'
							? { scope: 'group', id: Number(addId) }
							: { scope: 'user', id: Number(addId) },
						l
					)}
				testid="ai-budget-form-add"
			/>
		{/if}

		<SectionHeading text={t('admin.aiServer.spent.title')} id="ai-spent-head" level={3} />
		<p class="hint">
			{t('admin.aiServer.spent.intro', { date: formatDate(answer.resetsAt, { timeZone: 'UTC' }) })}
		</p>
		<Row label={t('admin.aiServer.spent.everyone')} value={spentLine(answer.spent.total)} />
		{#if answer.spent.people.length === 0}
			<p class="hint" data-testid="ai-spent-none">{t('admin.aiServer.spent.none')}</p>
		{:else}
			<ul aria-label={t('admin.aiServer.spent.people')} data-testid="ai-spent-people">
				{#each answer.spent.people as p (p.id)}
					<li><Row label={p.name} sub={effectiveLine(p.limits)} value={spentLine(p.spent)} /></li>
				{/each}
			</ul>
		{/if}
		{#if answer.spent.groups.length > 0}
			<ul aria-label={t('admin.aiServer.spent.groups')} data-testid="ai-spent-groups">
				{#each answer.spent.groups as g (g.id)}
					<li><Row label={g.name} sub={t('admin.aiServer.budget.group')} value={spentLine(g.spent)} /></li>
				{/each}
			</ul>
		{/if}
	{/if}
</section>

<style>
	section {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--space-2);
		margin-top: var(--space-4);
	}
	ul {
		list-style: none;
		margin: 0;
		padding: 0;
	}
	.cards li {
		display: grid;
		gap: var(--space-2);
	}
	.hint {
		color: var(--readable-muted);
		font-size: var(--font-size-s);
		margin: 0;
		overflow-wrap: anywhere;
	}
	.error {
		color: var(--readable-bad);
		margin: 0;
	}
	.add {
		display: grid;
		gap: var(--space-2);
		grid-template-columns: repeat(auto-fit, minmax(10rem, 1fr));
		margin: var(--space-3) 0 var(--space-2);
	}
</style>
