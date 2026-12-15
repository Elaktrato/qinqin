<script lang="ts">
	// The groups claim of a sign-in provider and its rules (#379, docs/contracts/auth/oidc.json): which ID token claim
	// lists the person's groups at the provider, and an allow-list of exact values, each giving one qinqin group or
	// the server administrator role when an account is made through the provider. Part of the provider form in
	// SignInAdmin; saving the form sends the whole list (a change needs the administrator's re-authentication).
	//
	// API: <ProviderGroupRules bind:claim bind:rules groups />
	import type { AdminGroup } from '#lib/api/groups.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Button, Field, IconButton, Select } from '#lib/ui/index.ts';
	import { ADMIN_TARGET, grantsAdmin, type RuleDraft } from './signInAdminView';

	let {
		claim = $bindable(''),
		rules = $bindable([]),
		groups,
		groupsFailed = false
	}: { claim: string; rules: RuleDraft[]; groups: readonly AdminGroup[]; groupsFailed?: boolean } = $props();

	// Nothing is picked for a new rule: the most powerful target is never a default.
	const targets = $derived([
		{ value: '', label: t('admin.signin.rules.pick'), disabled: true },
		...groups.map((g) => ({ value: String(g.id), label: g.name })),
		{ value: ADMIN_TARGET, label: t('admin.signin.rules.admin') }
	]);
	const warnAdmin = $derived(grantsAdmin(rules));

	function add(): void {
		rules = [...rules, { value: '', target: '' }];
	}

	function remove(i: number): void {
		rules = rules.filter((_, j) => j !== i);
	}
</script>

<Field
	label={t('admin.signin.field.groupsClaim')}
	hint={t('admin.signin.field.groupsClaimHint')}
	maxlength={64}
	autocapitalize="off"
	spellcheck="false"
	bind:value={claim}
/>
<fieldset class="rules">
	<legend>{t('admin.signin.rules.title')}</legend>
	<p class="hint">{t('admin.signin.rules.hint')}</p>
	{#if groupsFailed}<p class="warn" role="alert">{t('admin.signin.rules.groupsFailed')}</p>{/if}
	{#if rules.length === 0}
		<p class="hint">{t('admin.signin.rules.none')}</p>
	{/if}
	{#each rules as rule, i (i)}
		<div class="rule">
			<Field
				label={t('admin.signin.rules.value')}
				maxlength={256}
				autocapitalize="off"
				spellcheck="false"
				bind:value={rule.value}
			/>
			<Select label={t('admin.signin.rules.target')} options={targets} bind:value={rule.target} />
			<IconButton
				label={t('admin.signin.rules.remove', { value: rule.value || '…' })}
				icon="delete"
				onclick={() => remove(i)}
			/>
		</div>
	{/each}
	{#if warnAdmin}<p class="warn" role="note">{t('admin.signin.rules.adminWarning')}</p>{/if}
	<div>
		<Button variant="plain" onclick={add}>{t('admin.signin.rules.add')}</Button>
	</div>
</fieldset>

<style>
	.rules {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--space-2);
		border: 0;
		padding: 0;
		margin: 0;
	}
	legend {
		font-weight: var(--weight-bold);
		padding: 0;
		margin-bottom: var(--space-1);
	}
	.rule {
		display: grid;
		grid-template-columns: minmax(0, 1fr) minmax(0, 1fr) auto;
		gap: var(--space-2);
		align-items: end;
	}
	p {
		margin: 0;
	}
	.hint {
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
	.warn {
		color: var(--readable-bad);
		font-size: var(--font-size-s);
	}
</style>
