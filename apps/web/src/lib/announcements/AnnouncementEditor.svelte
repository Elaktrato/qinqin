<script lang="ts">
	// The announcement form (#320), shared by Settings → Admin → Announcements and a group's page: title, text (plain
	// text; web addresses become links), language, importance, start and end, translations, and for the server
	// administrator the audience (everyone or groups) and email.
	import type { AnnouncementText } from '#lib/api/announcements.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Button, Field, Select } from '#lib/ui/index.ts';
	import { MAX_BODY, MAX_TITLE, MAX_TRANSLATIONS, formProblem, type AnnouncementForm } from './editor';

	let {
		form = $bindable(),
		scope,
		groups = [],
		mail = false,
		busy = false,
		submitLabel,
		onsubmit,
		oncancel
	}: {
		form: AnnouncementForm;
		scope: 'server' | 'group';
		groups?: { id: number; name: string }[];
		mail?: boolean;
		busy?: boolean;
		submitLabel: string;
		onsubmit: () => void;
		oncancel?: () => void;
	} = $props();
	const uid = $props.id();
	let problem = $state('');

	function submit(event: SubmitEvent): void {
		event.preventDefault();
		const p = formProblem(form);
		problem = p === null ? '' : t(p);
		if (p === null) onsubmit();
	}

	function toggleGroup(id: number, on: boolean): void {
		form.groupIds = on ? [...form.groupIds, id] : form.groupIds.filter((g) => g !== id);
	}

	function addTranslation(): void {
		form.translations = [...form.translations, { lang: '', title: '', body: '' } satisfies AnnouncementText];
	}

	function removeTranslation(i: number): void {
		form.translations = form.translations.filter((_, k) => k !== i);
	}
</script>

<form class="editor" onsubmit={submit}>
	<Field label={t('announcements.editor.title')} bind:value={form.title} maxlength={MAX_TITLE} required autocomplete="off" />
	<Field
		label={t('announcements.editor.body')}
		hint={t('announcements.editor.bodyHint')}
		multiline
		bind:value={form.body}
		maxlength={MAX_BODY}
		required
	/>
	<div class="row">
		<Field label={t('announcements.editor.lang')} hint={t('announcements.editor.langHint')} bind:value={form.lang} maxlength={16} autocomplete="off" />
		<Select
			label={t('announcements.editor.severity')}
			bind:value={form.severity}
			options={[
				{ value: 'info', label: t('announcements.severity.info') },
				{ value: 'important', label: t('announcements.severity.important') }
			]}
		/>
	</div>
	<div class="row">
		<Field type="datetime-local" label={t('announcements.editor.start')} hint={t('announcements.editor.startHint')} bind:value={form.startsAt} />
		<Field type="datetime-local" label={t('announcements.editor.end')} hint={t('announcements.editor.endHint')} bind:value={form.endsAt} />
	</div>

	{#if scope === 'server'}
		<fieldset>
			<legend>{t('announcements.editor.audience')}</legend>
			<label><input type="radio" name="{uid}-audience" value="all" bind:group={form.audience} /> {t('announcements.audience.all')}</label>
			<label><input type="radio" name="{uid}-audience" value="groups" bind:group={form.audience} /> {t('announcements.audience.groups')}</label>
			{#if form.audience === 'groups'}
				{#if groups.length === 0}
					<p class="muted">{t('announcements.editor.noGroups')}</p>
				{:else}
					<ul class="groups">
						{#each groups as g (g.id)}
							<li>
								<label
									><input
										type="checkbox"
										checked={form.groupIds.includes(g.id)}
										onchange={(e) => toggleGroup(g.id, e.currentTarget.checked)}
									/>
									{g.name}</label
								>
							</li>
						{/each}
					</ul>
				{/if}
			{/if}
		</fieldset>
		<label class="check">
			<input type="checkbox" bind:checked={form.email} disabled={!mail && !form.email} />
			{t('announcements.editor.email')}
		</label>
		<p class="muted">{mail ? t('announcements.editor.emailHint') : t('announcements.editor.emailOff')}</p>
		{#if form.severity === 'important' && form.audience === 'all'}
			<p class="muted">{t('announcements.editor.signInHint')}</p>
		{/if}
	{:else}
		<p class="muted">{t('announcements.editor.groupAudience')}</p>
	{/if}

	<fieldset>
		<legend>{t('announcements.editor.translations')}</legend>
		<p class="muted">{t('announcements.editor.translationsHint')}</p>
		{#each form.translations as tr, i (i)}
			<div class="translation">
				<Field label={t('announcements.editor.lang')} bind:value={tr.lang} maxlength={16} autocomplete="off" />
				<Field label={t('announcements.editor.title')} bind:value={tr.title} maxlength={MAX_TITLE} autocomplete="off" />
				<Field label={t('announcements.editor.body')} multiline bind:value={tr.body} maxlength={MAX_BODY} />
				<Button onclick={() => removeTranslation(i)}>{t('announcements.editor.removeTranslation')}</Button>
			</div>
		{/each}
		{#if form.translations.length < MAX_TRANSLATIONS}
			<Button onclick={addTranslation}>{t('announcements.editor.addTranslation')}</Button>
		{/if}
	</fieldset>

	{#if problem}<p class="error" role="alert">{problem}</p>{/if}
	<div class="actions">
		<!-- On a group's page the page's own primary action stays the only one. -->
		<Button type="submit" variant={scope === 'server' ? 'primary' : 'secondary'} disabled={busy}>{submitLabel}</Button>
		{#if oncancel}<Button onclick={oncancel}>{t('announcements.editor.cancel')}</Button>{/if}
	</div>
</form>

<style>
	.editor {
		display: grid;
		gap: var(--space-3);
		max-width: 36rem;
		min-width: 0;
	}

	.row {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(12rem, 1fr));
		gap: var(--space-3);
	}

	fieldset {
		border: 0;
		margin: 0;
		padding: 0;
		display: grid;
		gap: var(--space-2);
		min-width: 0;
	}

	legend {
		font-weight: var(--weight-strong);
		padding: 0;
		margin-block-end: var(--space-2);
	}

	.groups {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		gap: var(--space-1);
	}

	label {
		overflow-wrap: anywhere;
	}

	.translation {
		display: grid;
		gap: var(--space-2);
		padding-inline-start: var(--space-3);
		border-inline-start: 1px solid var(--hair);
	}

	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
	}

	.muted {
		margin: 0;
		color: var(--readable-muted);
	}

	.error {
		color: var(--readable-bad);
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
	}
</style>
