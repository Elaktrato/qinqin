<script lang="ts">
	// Settings → Language: the account's interface language (the menus, buttons and messages, and the mails the server
	// sends), the default for every workspace that does not choose its own (WorkspaceLanguageSettings, below it on the
	// same screen). '' follows the browser; each supported language is named in itself. Saving stores it on the server
	// for every device and reloads the page into it.
	import { errorText } from '#lib/api/apiErrors.ts';
	import { t } from '#lib/i18n/index.ts';
	import { putInterfaceLanguage } from '#lib/api/interfaceLanguage.ts';
	import { SUPPORTED_LANGUAGES } from '#lib/i18n/negotiate.ts';
	import { resolveInterfaceLanguage, switchInterfaceLanguage } from '#lib/i18n/interfaceLanguage.ts';
	import { autonym, languageName } from '#lib/i18n/format.ts';
	import { reloadPage } from '#lib/i18n/reloadPage.ts';
	import { Button, Section, Select } from '#lib/ui/index.ts';
	import { useApp, useOptionalSession } from '#lib/context/context.ts';

	const app = useApp();
	// #319: the caller's groups may fix the interface language (the server refuses a change).
	const optionalSession = useOptionalSession();
	const languageAllowed = $derived(optionalSession?.permissions.can('changeLanguage') ?? true);

	const browserLanguages = typeof navigator === 'undefined' ? [] : (navigator.languages ?? [navigator.language]);
	const languageChoices = SUPPORTED_LANGUAGES.map((code) => ({ code, label: autonym(code) }));
	const browserDefault = languageName(
		resolveInterfaceLanguage('', browserLanguages),
		resolveInterfaceLanguage('', browserLanguages)
	);
	let languageDraft = $state(app.auth.user?.interfaceLanguage ?? '');
	let languageBusy = $state(false);
	let languageError = $state('');
	let languageNotice = $state('');

	async function saveLanguage(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		if (languageBusy) return;
		languageBusy = true;
		languageError = '';
		languageNotice = '';
		try {
			const res = await putInterfaceLanguage(languageDraft);
			let storage: Storage | null = null;
			try {
				storage = localStorage;
			} catch {
				storage = null;
			}
			const resolved = resolveInterfaceLanguage(res.language, browserLanguages);
			if (!switchInterfaceLanguage(resolved, { storage, reload: reloadPage })) {
				languageNotice = t('settings.account.interfaceLanguage.storageBlocked');
				languageBusy = false;
			}
		} catch (err) {
			languageError = errorText(err, t('settings.account.interfaceLanguage.error'));
			languageBusy = false;
		}
	}
</script>

<Section title={t('settings.account.interfaceLanguage.title')}>
	{#if !languageAllowed}
		<p class="hint">{t('groups.permissions.off.changeLanguage')}</p>
	{:else}
		<form onsubmit={saveLanguage} class="stack">
			<Select
				label={t('settings.account.interfaceLanguage.label')}
				bind:value={languageDraft}
				aria-describedby="account-language-hint"
				options={[
					{ value: '', label: t('settings.account.interfaceLanguage.browser', { language: browserDefault }) },
					...languageChoices.map((choice) => ({ value: choice.code, label: choice.label }))
				]}
			/>
			<p class="hint" id="account-language-hint">{t('settings.account.interfaceLanguage.hintDefault')}</p>
			{#if languageError}<p class="error" role="alert">{languageError}</p>{/if}
			{#if languageNotice}<p class="hint" role="status">{languageNotice}</p>{/if}
			<div>
				<Button type="submit" disabled={languageBusy}>
					{languageBusy
						? t('settings.account.interfaceLanguage.saving')
						: t('settings.account.interfaceLanguage.save')}
				</Button>
			</div>
		</form>
	{/if}
</Section>

<style>
	.stack {
		display: grid;
		gap: var(--space-3);
	}

	.hint {
		margin: 0;
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}

	.error {
		margin: 0;
		color: var(--readable-bad);
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
	}
</style>
