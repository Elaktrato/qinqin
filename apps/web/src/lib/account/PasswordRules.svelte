<script lang="ts">
	import { t } from '#lib/i18n/index.ts';
	import { DEFAULT_POLICY, ruleChecklist, type PasswordPolicy } from './passwordRules';

	// The password policy as a checklist under a new-password field (#316): each rule ticks as it is met. The
	// field points at it with aria-describedby={id}. The server checks again (and alone checks common passwords).
	let {
		id,
		password,
		username = '',
		policy = DEFAULT_POLICY
	}: { id: string; password: string; username?: string; policy?: PasswordPolicy } = $props();

	const rules = $derived(ruleChecklist(policy, username, password));
</script>

<ul class="rules" {id} aria-label={t('account.password.rules.label')}>
	{#each rules as rule (rule.id)}
		<li class:met={rule.met === true} class:later={rule.met === null}>
			<span class="mark" aria-hidden="true">{rule.met === true ? '✓' : rule.met === null ? '·' : '○'}</span>
			{#if rule.met !== null}<span class="visually-hidden">{rule.met ? t('account.password.rules.met') : t('account.password.rules.notMet')}</span>{/if}
			{rule.text}
		</li>
	{/each}
</ul>

<style>
	.rules {
		list-style: none;
		margin: var(--space-1) 0 0;
		padding: 0;
		display: grid;
		gap: var(--space-1);
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}

	li {
		display: flex;
		gap: var(--space-2);
		align-items: baseline;
		overflow-wrap: anywhere;
	}

	.met {
		color: var(--readable-good);
	}

	.mark {
		inline-size: 1em;
		flex: none;
		text-align: center;
	}
</style>
