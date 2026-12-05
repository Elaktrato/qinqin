<script lang="ts">
	// The caller's groups (#313), the Groups tab of the Community place (#364, CommunityGroups board): requests to join
	// (accept or decline), the groups they are in as rows (members, the group admin tag), joining with an invite
	// link or code, and Start a group for a server administrator (only they create groups: it opens Admin → Groups).
	// A link `/groups#join=<token>` opens the join step with the code filled in; the fragment never reaches a server
	// and is dropped from the address once read.
	import { onMount } from 'svelte';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { acceptGroup, checkJoin, joinGroup, leaveGroup, myGroups, type GroupView } from '#lib/api/groups.ts';
	import { useApp } from '#lib/context/context.ts';
	import { t } from '#lib/i18n/index.ts';
	import { adminSectionHref } from '#lib/settings/tabs.ts';
	import { Button, Field, Row, Section } from '#lib/ui/index.ts';
	import { adminNames, joinToken, roleLabel } from './rules';

	const app = useApp();
	const admin = $derived(app.auth.user?.admin === true);
	let groups = $state<GroupView[]>([]);
	let loaded = $state(false);
	let error = $state('');
	let notice = $state('');
	let busy = $state(false);

	let code = $state('');
	let joinError = $state('');
	// The group a checked code adds the caller to, before they join.
	let found = $state<{ token: string; name: string; description: string } | null>(null);

	const requests = $derived(groups.filter((g) => g.status === 'pending'));
	const mine = $derived(groups.filter((g) => g.status === 'active'));

	async function load(): Promise<void> {
		try {
			groups = await myGroups();
			error = '';
		} catch (err) {
			error = errorText(err, t('groups.error.load'));
		} finally {
			loaded = true;
		}
	}

	async function check(token: string): Promise<void> {
		joinError = '';
		found = null;
		if (token === '') {
			joinError = t('groups.join.noCode');
			return;
		}
		busy = true;
		try {
			const out = await checkJoin(token);
			found = { token, name: out.group.name, description: out.group.description };
		} catch (err) {
			joinError = errorText(err, t('groups.join.error'));
		} finally {
			busy = false;
		}
	}

	async function join(): Promise<void> {
		if (!found || busy) return;
		busy = true;
		joinError = '';
		try {
			const out = await joinGroup(found.token);
			notice = t('groups.join.done', { name: out.group.name });
			found = null;
			code = '';
			await load();
		} catch (err) {
			joinError = errorText(err, t('groups.join.error'));
		} finally {
			busy = false;
		}
	}

	async function answer(group: GroupView, accept: boolean): Promise<void> {
		if (busy) return;
		busy = true;
		error = '';
		try {
			if (accept) await acceptGroup(group.id);
			else await leaveGroup(group.id);
			notice = accept ? t('groups.request.accepted', { name: group.name }) : t('groups.request.declined', { name: group.name });
			await load();
		} catch (err) {
			error = errorText(err, t('groups.error.action'));
		} finally {
			busy = false;
		}
	}

	onMount(() => {
		const token = joinToken(location.hash);
		if (token !== '') {
			history.replaceState(history.state, '', location.pathname + location.search);
			code = token;
			void check(token);
		}
		void load();
	});
</script>

<div class="groups">
	{#if error}<p class="error" role="alert">{error}</p>{/if}
	<p class="notice" role="status">{notice}</p>

	{#if requests.length > 0}
		<Section title={t('groups.requests.title')}>
			<ul class="list">
				{#each requests as g (g.id)}
					<li>
						<div class="what">
							<span class="name">{g.name}</span>
							{#if g.description}<span class="muted">{g.description}</span>{/if}
							{#if g.admins.length > 0}
								<span class="muted">{t('groups.admins', { names: adminNames(g.admins) })}</span>
							{/if}
						</div>
						<div class="actions">
							<Button disabled={busy} onclick={() => answer(g, true)}
								aria-label={t('groups.request.acceptNamed', { name: g.name })}>{t('groups.request.accept')}</Button
							>
							<Button disabled={busy} onclick={() => answer(g, false)}
								aria-label={t('groups.request.declineNamed', { name: g.name })}>{t('groups.request.decline')}</Button
							>
						</div>
					</li>
				{/each}
			</ul>
		</Section>
	{/if}

	<Section title={t('groups.mine.title')}>
		{#each mine as g (g.id)}
			<Row
				label={g.name}
				sub={[t('groups.memberCount', { count: g.memberCount }), g.role === 'groupAdmin' ? roleLabel(g.role) : '', g.locked ? t('groups.locked') : '']
					.filter(Boolean)
					.join(' · ')}
				href="/groups/{g.id}"
			/>
		{:else}
			{#if loaded}<p class="muted">{t('groups.mine.none')}</p>{/if}
		{/each}
		{#if admin}
			<Row label={t('groups.start')} href={adminSectionHref('groups')} />
		{/if}
	</Section>

	<Section title={t('groups.join.title')}>
		<form
			class="stack"
			onsubmit={(e) => {
				e.preventDefault();
				void check(joinToken(code));
			}}
		>
			<Field label={t('groups.join.code')} hint={t('groups.join.hint')} bind:value={code} autocomplete="off"
				spellcheck="false" autocapitalize="off" />
			<Button type="submit" disabled={busy}>{t('groups.join.check')}</Button>
		</form>
		{#if joinError}<p class="error" role="alert">{joinError}</p>{/if}
		{#if found}
			<div class="found" role="group" aria-label={t('groups.join.confirm', { name: found.name })}>
				<p>{t('groups.join.confirm', { name: found.name })}</p>
				{#if found.description}<p class="muted">{found.description}</p>{/if}
				<p class="muted">{t('groups.join.privacy')}</p>
				<div class="actions">
					<Button variant="primary" disabled={busy} onclick={join}>{t('groups.join.submit')}</Button>
					<Button disabled={busy} onclick={() => (found = null)}>{t('common.action.cancel')}</Button>
				</div>
			</div>
		{/if}
	</Section>
</div>

<style>
	.groups {
		display: grid;
		gap: var(--space-4);
		max-width: 40rem;
	}

	.list {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		gap: var(--space-3);
	}

	.list li {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		justify-content: space-between;
		align-items: center;
	}

	.what {
		display: grid;
		gap: var(--space-1);
		min-width: 0;
		overflow-wrap: anywhere;
	}

	.name {
		font-weight: var(--weight-strong);
	}

	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		align-items: center;
	}

	.stack {
		display: grid;
		gap: var(--space-3);
		max-width: 26rem;
	}

	.found {
		margin-top: var(--space-4);
		display: grid;
		gap: var(--space-2);
	}

	.found p {
		margin: 0;
		overflow-wrap: anywhere;
	}

	.muted {
		color: var(--readable-muted);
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
