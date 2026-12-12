<script lang="ts">
	import { errorText } from '#lib/api/apiErrors.ts';
	import { plainText } from './editorLogic';
	import { t } from '#lib/i18n/index.ts';
	import { formatNumber } from '#lib/i18n/format.ts';
	import { onMount } from 'svelte';
	import type { Workspace } from '#lib/api/types.ts';
	import { codePoints } from './entryDraft';
	import { EXPLANATION_LANGUAGES } from './languages';
	import { journalHref } from './route';
	import { getJournalSettings, saveJournalSettings } from './store';
	import { Button, Field, PageHead, Row, SectionHeading, Select } from '#lib/ui/index.ts';

	let { workspace }: { workspace: Workspace } = $props();

	const MAX_GUIDANCE = 2000;

	let guidance = $state('');
	let language = $state('en');
	let loading = $state(true);
	let saving = $state(false);
	let status = $state('');
	let error = $state('');

	const count = $derived(codePoints(guidance));
	const tooLong = $derived(count > MAX_GUIDANCE);

	onMount(async () => {
		try {
			const s = await getJournalSettings(workspace.id);
			guidance = s.guidance;
			language = s.explanationLanguage;
		} catch {
			error = t('journal.settings.loadFailed');
		} finally {
			loading = false;
		}
		document.querySelector<HTMLElement>('h1[tabindex="-1"]')?.focus();
	});

	async function save(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		if (saving || tooLong) return;
		saving = true;
		error = '';
		status = t('journal.save.saving');
		try {
			// The server refuses control characters (a pasted vertical tab): send what it takes.
			await saveJournalSettings(workspace.id, { guidance: plainText(guidance), explanationLanguage: language });
			status = t('journal.save.saved');
		} catch (err) {
			status = '';
			error = errorText(err, t('journal.settings.saveFailed'));
		} finally {
			saving = false;
		}
	}
</script>

<!-- #362 part 2 (JournalSettings board): the head, the guidance as an underline text area with its count, the
     explanation language, Save as the one primary, the AI provider as a row. -->
<PageHead
	title={t('journal.settings.title', { name: workspace.name })}
	back={journalHref({ view: 'list' })}
	backLabel={t('journal.editor.back')}
	focusable
/>

{#if loading}
	<p role="status">{t('common.loading')}</p>
{:else}
	<form onsubmit={save}>
		<SectionHeading text={t('journal.settings.corrections')} />
		<Field
			label={t('journal.settings.guidance')}
			multiline
			bind:value={guidance}
			aria-describedby="guidance-help guidance-count"
			placeholder={t('journal.settings.placeholder')}
		/>
		<p id="guidance-help" class="hint">
			{t('journal.settings.guidanceHint')}
		</p>
		<p id="guidance-count" class="hint" class:error={tooLong}>
			{t('journal.settings.count', { count: formatNumber(count), max: formatNumber(MAX_GUIDANCE) })}
		</p>

		<Select
			label={t('journal.settings.language')}
			bind:value={language}
			options={EXPLANATION_LANGUAGES.map((l) => ({ value: l.code, label: l.label }))}
		/>

		<Button type="submit" variant="primary" wide disabled={saving || tooLong}>{t('journal.settings.save')}</Button>
		<p class="live" aria-live="polite">{status}</p>
		{#if error}<p class="error" role="alert">{error}</p>{/if}
	</form>

	<Row label={t('journal.settings.aiRow')} href="/settings?tab=ai" />
{/if}

<style>
	form {
		display: grid;
		gap: var(--space-3);
		max-width: 34rem;
		margin-bottom: var(--space-5);
	}

	form :global(textarea) {
		min-height: 9rem;
	}

	p {
		margin: 0;
	}

	.hint,
	.live {
		font-size: var(--font-size-label);
		color: var(--readable-muted);
	}

	.error {
		color: var(--readable-bad);
	}
</style>
