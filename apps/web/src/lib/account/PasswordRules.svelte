<script lang="ts">
	import { t } from '#lib/i18n/index.ts';
	import { DEFAULT_POLICY, ruleChecklist, type PasswordPolicy } from './passwordRules';

	// The password policy as a checklist under a new-password field (#316; v0.11.0 SignUp, ResetPassword and
	// ForcedPassword boards, #368): the server's rules in two columns, a tick and the good colour as each is met
	// (--readable-grade-good, the board's green), a muted dot before. The field points at it with
	// aria-describedby={id}; each met state is also spoken. The server checks again (and alone checks common
	// passwords).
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
			<span class="mark" aria-hidden="true">{rule.met === true ? '✓' : '·'}</span>
			{#if rule.met !== null}<span class="visually-hidden">
					{rule.met ? t('account.password.rules.met') : t('account.password.rules.notMet')}
				</span>{/if}
			{rule.text}
		</li>
	{/each}
</ul>

<style>
	.rules {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		gap: var(--space-1) var(--space-3);
		color: var(--readable-muted);
		font-size: var(--font-size-label);
	}

	li {
		display: flex;
		gap: var(--space-2);
		align-items: baseline;
		overflow-wrap: anywhere;
	}

	.met {
		color: var(--readable-grade-good);
	}

	.mark {
		inline-size: 1em;
		flex: none;
		text-align: center;
		font-weight: var(--weight-heavy);
	}
	/* The common-password rule is checked on save: it takes the whole width. */
	.later {
		grid-column: 1 / -1;
	}
</style>
