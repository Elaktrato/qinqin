<script lang="ts">
	// A password field (v0.11.0 design §5, Login and SignUp boards; #368): the underline Field with a 44px eye button
	// at its end that shows the typed password and hides it again. The button keeps one name ("Show password") and
	// says its state with aria-pressed, so a screen reader hears "Show password, toggle button, pressed". Showing never
	// changes the autocomplete hint or the field's name, so a password manager still fills and saves it.
	//
	// API: <PasswordField label bind:value? hint? error? id? element? …rest />
	//   …rest  passed to Field and the input (name, autocomplete, required, aria-describedby, …)
	import type { HTMLInputAttributes } from 'svelte/elements';
	import { t } from '#lib/i18n/index.ts';
	import Field from './Field.svelte';
	import IconButton from './IconButton.svelte';

	type Props = {
		label: string;
		value?: string;
		hint?: string;
		error?: string;
		id?: string;
		element?: HTMLInputElement | HTMLTextAreaElement;
	} & Omit<HTMLInputAttributes, 'value' | 'type' | 'id'>;

	let { label, value = $bindable(''), element = $bindable(), ...rest }: Props = $props();
	let shown = $state(false);
</script>

<Field
	{label}
	type={shown ? 'text' : 'password'}
	bind:value
	bind:element
	spellcheck="false"
	autocapitalize="off"
	{...rest}
>
	{#snippet end()}
		<IconButton
			label={t('common.password.show')}
			icon={shown ? 'eye-off' : 'eye'}
			pressed={shown}
			onclick={() => (shown = !shown)}
		/>
	{/snippet}
</Field>
