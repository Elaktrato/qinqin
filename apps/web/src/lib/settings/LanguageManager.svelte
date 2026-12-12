<script lang="ts">
	// Server admin → Languages (#367; AdminLanguages board): every study language this server knows, each a row (name,
	// code, built in or data only, its packs, how many workspaces use it), and Remove as red text on the data-only ones
	// nobody uses; removing goes through the confirm sheet with the administrator's re-authentication (admin-reauth.json,
	// contract 149). A language in use is refused with the counts of what uses it. Then "Add a language" by its code.
	//
	// API: <LanguageManager />
	import { onMount } from 'svelte';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { languageUsage, registerLanguage, removeLanguage } from '#lib/api/adminLanguages.ts';
	import { listLanguages } from '#lib/api/languages.ts';
	import { listPacks } from '#lib/api/packs.ts';
	import { useApp } from '#lib/context/context.ts';
	import { t } from '#lib/i18n/index.ts';
	import { languageLabel } from '#lib/languages/index.ts';
	import { Button, Field, Row, SectionHeading, Skeleton, StateNote } from '#lib/ui/index.ts';
	import AdminConfirmSheet from '#lib/admin/AdminConfirmSheet.svelte';
	import { AdminConfirm, type AdminAction } from '#lib/admin/adminConfirm.svelte.ts';
	import { adminSectionHref } from '#lib/admin/sections.ts';
	import { inUseLines, languageRows, normalizeCode, type LanguageRow } from './languagesView';

	const app = useApp();
	const confirm = new AdminConfirm({ here: () => adminSectionHref('languages'), mfa: () => app.auth.user?.mfa });

	let rows = $state<LanguageRow[]>([]);
	let loading = $state(true);
	let loadError = $state('');
	let code = $state('');
	let adding = $state(false);
	let error = $state('');
	// The counts under a refused removal (language_in_use).
	let inUse = $state<string[]>([]);
	let notice = $state('');

	const normalized = $derived(normalizeCode(code));
	const preview = $derived(normalized ? languageLabel(normalized) : '');

	async function load(): Promise<void> {
		loadError = '';
		try {
			const [langs, packs, usage] = await Promise.all([listLanguages(), listPacks(), languageUsage()]);
			rows = languageRows(langs, packs, usage);
		} catch (err) {
			loadError = errorText(err, t('settings.languages.loadFailed'));
		} finally {
			loading = false;
		}
	}

	onMount(() => {
		void load().then(() => confirm.resume(actionFor));
	});

	async function add(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		if (adding) return;
		error = '';
		notice = '';
		if (!normalized) {
			error = t('settings.languages.invalidCode');
			return;
		}
		adding = true;
		try {
			const added = await registerLanguage(normalized);
			notice = t('settings.languages.added', { language: languageLabel(added.code), code: added.code });
			code = '';
			await load();
		} catch (err) {
			error = errorText(err, t('settings.languages.addFailed'));
		} finally {
			adding = false;
		}
	}

	/** Removing `id` ("remove:<code>"), also for the way back from a linked-account sign-in. */
	function actionFor(id: string): AdminAction | null {
		const row = rows.find((r) => `remove:${r.code}` === id && r.removable);
		if (!row) return null;
		return {
			id,
			title: t('settings.languages.removeTitle', { language: row.label }),
			text: row.code,
			confirmLabel: t('common.action.remove'),
			reauth: true,
			failed: t('settings.languages.removeFailed'),
			run: async (proof) => {
				inUse = [];
				try {
					await removeLanguage(row.code, proof ?? { currentPassword: '' });
				} catch (err) {
					inUse = inUseLines(err);
					throw err;
				}
				notice = t('settings.languages.removed', { language: row.label, code: row.code });
				await load();
			}
		};
	}

	function remove(row: LanguageRow): void {
		error = '';
		notice = '';
		inUse = [];
		const a = actionFor(`remove:${row.code}`);
		if (a) confirm.ask(a);
	}

	function sub(row: LanguageRow): string {
		const kind = row.kind === 'code' ? t('settings.languages.builtIn') : t('settings.languages.dataOnly');
		const packs = row.packs.length === 0 ? t('settings.languages.none') : row.packs.join(', ');
		return [row.code, row.valid ? '' : t('settings.languages.invalid'), kind, packs].filter(Boolean).join(' · ');
	}
</script>

<p class="hint">{t('settings.languages.intro')}</p>
<p class="notice" role="status">{notice}</p>
{#if error}<p class="error" role="alert">{error}</p>{/if}

{#if loading}
	<Skeleton shape="rows" count={4} />
{:else if loadError}
	<StateNote kind="error" text={loadError} action={{ label: t('common.action.retry'), onclick: () => void load() }} />
{:else}
	<ul class="rows" aria-label={t('settings.languages.title')}>
		{#each rows as row (row.code)}
			<li>
				<Row
					label={row.label}
					sub={sub(row)}
					value={t('settings.languages.workspaces', { count: row.workspaces })}
				/>
				{#if row.removable}
					<Button
						variant="plain"
						tone="danger"
						onclick={() => remove(row)}
						aria-label={t('settings.languages.removeLabel', { language: row.label, code: row.code })}
					>
						{t('common.action.remove')}
					</Button>
				{/if}
			</li>
		{/each}
	</ul>
{/if}

<section aria-labelledby="languages-add">
	<SectionHeading text={t('settings.languages.add')} id="languages-add" />
	<form class="add" onsubmit={add}>
		<Field
			label={t('settings.languages.code')}
			id="language-code"
			bind:value={code}
			autocomplete="off"
			spellcheck="false"
			maxlength={20}
			placeholder={t('settings.languages.codePlaceholder')}
			hint={preview ? `${t('settings.languages.codeHelp')} ${preview}` : t('settings.languages.codeHelp')}
		/>
		<Button type="submit" variant="primary" wide disabled={!normalized} busy={adding}>
			{adding ? t('settings.languages.adding') : t('settings.languages.addSubmit')}
		</Button>
	</form>
</section>

<AdminConfirmSheet {confirm}>
	{#if inUse.length > 0}
		<ul class="in-use">
			{#each inUse as line (line)}<li>{line}</li>{/each}
		</ul>
	{/if}
</AdminConfirmSheet>

<style>
	.rows {
		list-style: none;
		margin: 0;
		padding: 0;
	}
	.rows > li {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		justify-items: end;
	}
	.rows > li > :global(:first-child) {
		justify-self: stretch;
	}
	section {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--space-2);
		margin-top: var(--space-5);
	}
	/* The gap and the heading's margin make its 1rem step to the content. */
	section > :global(.section-heading) {
		margin-bottom: var(--space-2);
	}
	.add {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--space-3);
		max-width: 28rem;
	}
	.hint {
		margin: 0;
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
	.notice {
		margin: 0;
	}
	.notice:empty {
		display: none;
	}
	.error {
		margin: 0;
		color: var(--readable-bad);
	}
	.in-use {
		margin: 0;
		padding-inline-start: var(--space-5);
		font-size: var(--font-size-s);
	}
</style>
