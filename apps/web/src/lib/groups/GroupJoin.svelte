<script lang="ts">
	// Join a group with an invite (#313; #364 GroupJoin board): a bottom sheet — paste the link or type the code, the
	// group it opens (its name and description, and what the group sees of you), and one primary "Join <group>". A
	// link /groups#join=<token> opens it with the code filled in (MyGroups reads the fragment, which never reaches a
	// server).
	//
	// API: <GroupJoin bind:open code? onjoined />
	import { errorText } from '#lib/api/apiErrors.ts';
	import { checkJoin, joinGroup } from '#lib/api/groups.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Button, Field, Sheet } from '#lib/ui/index.ts';
	import { joinToken } from './rules';

	let {
		open = $bindable(false),
		code = $bindable(''),
		onjoined
	}: { open?: boolean; code?: string; onjoined: (name: string) => void } = $props();

	let found = $state<{ token: string; name: string; description: string } | null>(null);
	let busy = $state(false);
	let error = $state('');
	let checked = '';

	async function check(): Promise<void> {
		const token = joinToken(code);
		error = '';
		found = null;
		if (token === '') {
			error = t('groups.join.noCode');
			return;
		}
		busy = true;
		try {
			const out = await checkJoin(token);
			found = { token, name: out.group.name, description: out.group.description };
		} catch (err) {
			error = errorText(err, t('groups.join.error'));
		} finally {
			busy = false;
		}
	}

	// A code handed in (a link's fragment) is checked once when the sheet opens with it.
	$effect(() => {
		if (open && code !== '' && code !== checked) {
			checked = code;
			void check();
		}
	});

	async function submit(e: SubmitEvent): Promise<void> {
		e.preventDefault();
		if (busy) return;
		if (!found) return check();
		busy = true;
		error = '';
		try {
			const out = await joinGroup(found.token);
			open = false;
			found = null;
			code = '';
			onjoined(out.group.name);
		} catch (err) {
			error = errorText(err, t('groups.join.error'));
		} finally {
			busy = false;
		}
	}
</script>

<Sheet bind:open label={t('groups.join.title')} title={t('groups.join.title')}>
	<form class="join" onsubmit={submit}>
		<p class="quiet">{t('groups.join.how')}</p>
		<Field
			label={t('groups.join.code')}
			bind:value={code}
			{error}
			autocomplete="off"
			spellcheck="false"
			autocapitalize="off"
			oninput={() => (found = null)}
		/>
		{#if found}
			<div class="found">
				<p class="name">{found.name}</p>
				{#if found.description}<p class="quiet">{found.description}</p>{/if}
				<p class="quiet">{t('groups.join.privacy')}</p>
			</div>
			<Button type="submit" variant="primary" wide {busy}>
				{t('groups.join.submitNamed', { name: found.name })}
			</Button>
		{:else}
			<Button type="submit" variant="primary" wide {busy}>{t('groups.join.check')}</Button>
		{/if}
	</form>
</Sheet>

<style>
	.join,
	.found {
		display: grid;
		gap: var(--space-3);
	}
	.name,
	.quiet {
		margin: 0;
		overflow-wrap: anywhere;
	}
	.name {
		font-size: var(--font-size-l);
		font-weight: var(--weight-bold);
	}
	.quiet {
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
</style>
