<script lang="ts">
	// Settings -> Admin -> Branding, the legal pages (#339): the terms of use, the privacy policy and the imprint, each
	// in Markdown and in as many interface languages as the administrator writes (a reader gets theirs, else English,
	// else the first). Saving the terms keeps their version; "publish as a new version" makes everyone accept them
	// again while acceptance is required. Removing every language removes the page.
	//
	// API: <LegalPagesAdmin pages onsaved />
	import { errorText } from '#lib/api/apiErrors.ts';
	import {
		LEGAL_KINDS,
		putLegalPage,
		type AdminBranding,
		type LegalKind,
		type LegalPageSet
	} from '#lib/api/branding.ts';
	import { legalLabel, languageName } from '#lib/branding/legal.ts';
	import Markdown from '#lib/branding/Markdown.svelte';
	import { formatDateTime } from '#lib/i18n/format.ts';
	import { getLanguage, t } from '#lib/i18n/index.ts';
	import { Button, CheckRow, Field, Section, Tabs } from '#lib/ui/index.ts';
	import {
		MAX_BODY,
		MAX_LANGUAGES,
		changed,
		draftOf,
		length,
		pageProblem,
		textsOf,
		type DraftText
	} from './brandingView';

	let { pages, onsaved }: { pages: LegalPageSet[]; onsaved: (b: AdminBranding) => void } = $props();

	let kind = $state<LegalKind>('terms');
	let drafts = $state<Record<string, DraftText[]>>({});
	let lang = $state(0);
	let newLang = $state('');
	let newVersion = $state(false);
	let preview = $state(false);
	let busy = $state(false);
	let error = $state('');
	let notice = $state('');

	const stored = $derived(pages.find((p) => p.kind === kind));
	const texts = $derived(drafts[kind] ?? draftOf(stored));
	const problem = $derived(pageProblem(texts));
	const dirty = $derived(changed(texts, stored) || (kind === 'terms' && newVersion));

	function edit(next: DraftText[]): void {
		drafts[kind] = next;
	}

	function addLanguage(e: SubmitEvent): void {
		e.preventDefault();
		const tag = newLang.trim();
		if (tag === '') return;
		const added = texts.length;
		edit([...texts, { lang: tag, body: '' }]);
		lang = added;
		newLang = '';
	}

	function removeLanguage(i: number): void {
		edit(texts.filter((_, j) => j !== i));
		lang = Math.max(0, Math.min(lang, texts.length - 1));
	}

	async function save(): Promise<void> {
		if (problem !== '' || busy) return;
		busy = true;
		notice = '';
		try {
			const b = await putLegalPage(kind, textsOf(texts), kind === 'terms' && newVersion);
			delete drafts[kind];
			newVersion = false;
			error = '';
			notice = t('admin.branding.pageSaved', { page: legalLabel(kind) });
			onsaved(b);
		} catch (err) {
			error = errorText(err, t('admin.branding.saveError'));
		} finally {
			busy = false;
		}
	}

	const tabs = $derived(LEGAL_KINDS.map((k) => ({ id: k, label: legalLabel(k) })));
</script>

<Section title={t('admin.branding.pagesTitle')}>
	<p class="hint">{t('admin.branding.pagesIntro')}</p>
	<Tabs
		label={t('admin.branding.pagesTitle')}
		{tabs}
		selected={kind}
		onselect={(v) => {
			kind = v as LegalKind;
			lang = 0;
			preview = false;
			notice = '';
			error = '';
		}}
	>
		{#snippet panel()}
			<p class="hint">
				{#if stored?.updatedAt}
					{t('admin.branding.pageUpdated', { date: formatDateTime(stored.updatedAt) })}
				{:else}
					{t('admin.branding.pageEmpty')}
				{/if}
				{#if kind === 'terms' && stored && stored.version > 0}
					{t('admin.branding.termsVersion', { version: stored.version })}
				{/if}
			</p>

			{#if texts.length > 0}
				<div class="langs" role="group" aria-label={t('admin.branding.languages')}>
					{#each texts as x, i (i)}
						<Button variant={i === lang ? 'filled' : 'plain'} onclick={() => (lang = i)}>
							{languageName(x.lang)}
						</Button>
					{/each}
				</div>
				{@const current = texts[Math.min(lang, texts.length - 1)]}
				{#if preview}
					<div class="preview"><Markdown source={current.body} /></div>
				{:else}
					<Field
						label={t('admin.branding.body', { lang: languageName(current.lang) })}
						multiline
						lang={current.lang}
						value={current.body}
						oninput={(e: Event) =>
							edit(
								texts.map((x, j) =>
									x === current
										? { ...x, body: (e.currentTarget as HTMLTextAreaElement).value }
										: texts[j]
								)
							)}
						hint={t('admin.branding.bodyHint', { count: length(current.body), max: MAX_BODY })}
					/>
				{/if}
				<div class="actions">
					<Button variant="plain" onclick={() => (preview = !preview)}>
						{preview ? t('admin.branding.edit') : t('admin.branding.preview')}
					</Button>
					<Button
						variant="plain"
						tone="danger"
						onclick={() => removeLanguage(Math.min(lang, texts.length - 1))}
					>
						{t('admin.branding.removeLanguage', { lang: languageName(current.lang) })}
					</Button>
				</div>
			{/if}

			{#if texts.length < MAX_LANGUAGES}
				<form class="add" onsubmit={addLanguage}>
					<Field
						label={t('admin.branding.addLanguage')}
						bind:value={newLang}
						placeholder={getLanguage()}
						hint={t('admin.branding.addLanguageHint')}
					/>
					<Button type="submit" disabled={newLang.trim() === ''}>{t('admin.branding.add')}</Button>
				</form>
			{/if}

			{#if kind === 'terms' && stored && stored.version > 0 && texts.length > 0}
				<CheckRow
					label={t('admin.branding.newVersion')}
					sub={t('admin.branding.newVersionHint')}
					bind:checked={newVersion}
				/>
			{/if}
			{#if problem && texts.length > 0}<p class="error" role="alert">{problem}</p>{/if}
			{#if error}<p class="error" role="alert">{error}</p>{/if}
			<div class="actions">
				<Button variant="filled" disabled={busy || !dirty || problem !== ''} onclick={() => void save()}>
					{texts.length === 0 && stored?.updatedAt
						? t('admin.branding.removePage')
						: t('admin.branding.savePage')}
				</Button>
			</div>
		{/snippet}
	</Tabs>
	{#if notice}<p role="status" class="hint">{notice}</p>{/if}
</Section>

<style>
	.langs,
	.actions {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-2);
	}
	.add {
		display: flex;
		align-items: flex-end;
		gap: var(--space-3);
		max-width: 30rem;
	}
	.add > :global(:first-child) {
		flex: 1;
	}
	.preview {
		padding: var(--space-3);
		border: 1px solid var(--line);
		border-radius: var(--radius);
		max-height: 30rem;
		overflow-y: auto;
	}
	.hint {
		margin: 0;
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
	.error {
		color: var(--readable-bad);
	}
</style>
