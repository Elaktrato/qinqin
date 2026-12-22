<script lang="ts">
	// Server admin → Packs → Languages on this server (GET/POST/DELETE /api/admin/language-packs): one row per study
	// language the bundled packs offer, with how much of it is installed and how many workspaces and cards use it.
	// Install brings its packs (and the dictionaries in the meaning languages switched on) while the row shows the
	// progress in packs; Remove uninstalls them through the confirm sheet with the administrator's re-authentication
	// (admin-reauth.json), which says first what the learners keep: their workspaces, cards and progress stay, the
	// meanings come back with a reinstall. The section is left out when the server has no bundled languages.
	//
	// API: <LanguagePacks onchange? deps? /> — onchange runs after an install or a removal changed the packs; deps
	// replaces the requests and the wait between reads (tests).
	import { onDestroy, onMount } from 'svelte';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { ApiError } from '#lib/api/client.ts';
	import {
		getLanguagePacks,
		installLanguagePacks,
		removeLanguagePacks,
		type LanguagePackRow,
		type LanguagePacks
	} from '#lib/api/adminSetup.ts';
	import type { Reauth } from '#lib/admin/reauth.ts';
	import { AdminConfirm, type AdminAction } from '#lib/admin/adminConfirm.svelte.ts';
	import AdminConfirmSheet from '#lib/admin/AdminConfirmSheet.svelte';
	import { adminSectionHref } from '#lib/admin/sections.ts';
	import { useApp } from '#lib/context/context.ts';
	import { t } from '#lib/i18n/index.ts';
	import { languageName } from '#lib/i18n/format.ts';
	import { languageLabel } from '#lib/languages/index.ts';
	import { Button, ProgressLine, Row, SectionHeading, SwitchRow } from '#lib/ui/index.ts';
	import {
		anyInstalled,
		installState,
		installWanted,
		meaningsInstalled,
		removeWarning,
		usageLine
	} from './languagePacksView';

	type Deps = {
		get: () => Promise<LanguagePacks>;
		install: (code: string, meanings: string[]) => Promise<LanguagePacks>;
		remove: (code: string, reauth: Reauth) => Promise<LanguagePacks>;
		wait: (ms: number) => Promise<void>;
	};
	let { onchange, deps: given }: { onchange?: () => void; deps?: Partial<Deps> } = $props();
	const deps: Deps = $derived({
		get: getLanguagePacks,
		install: installLanguagePacks,
		remove: removeLanguagePacks,
		wait: (ms) => new Promise((resolve) => setTimeout(resolve, ms)),
		...given
	});

	const app = useApp();
	let list = $state.raw<LanguagePacks | null>(null);
	let loadError = $state('');
	let error = $state('');
	let notice = $state('');
	// The meaning languages switched on per study language (the installed ones always are).
	let picked = $state<Record<string, string[]>>({});
	let stopped = false;
	let following = false;
	onDestroy(() => (stopped = true));

	const running = $derived(list?.running ?? null);

	function meaningsOf(row: LanguagePackRow): string[] {
		return [...new Set([...meaningsInstalled(row), ...(picked[row.code] ?? [])])];
	}

	function toggle(row: LanguagePackRow, code: string, on: boolean): void {
		const kept = (picked[row.code] ?? []).filter((c) => c !== code);
		picked = { ...picked, [row.code]: on ? [...kept, code] : kept };
	}

	// An answer without a language list (an older server's other route) reads as no bundled languages.
	function normal(a: LanguagePacks): LanguagePacks {
		return Array.isArray(a?.languages) ? a : { languages: [], running: null, failed: '' };
	}

	async function load(): Promise<void> {
		try {
			list = normal(await deps.get());
			loadError = '';
			if (list.running) void follow();
		} catch (err) {
			// A server without per-language installs (an older one) has no such route: the section stays away.
			if (err instanceof ApiError && err.status === 404) list = { languages: [], running: null, failed: '' };
			else loadError = errorText(err, t('packs.languages.loadFailed'));
		}
	}

	// Reads the list until the running install ends, then tells how it went.
	// `started` names the language of an install this page started (it may have ended before the first answer).
	async function follow(started = ''): Promise<void> {
		if (following) return;
		const language = started || list?.running?.language || '';
		if (!started && !list?.running) return;
		following = true;
		const removing = !started && list?.running?.kind === 'remove';
		try {
			let misses = 0;
			while (!stopped && list?.running) {
				await deps.wait(1000);
				if (stopped) return;
				try {
					list = normal(await deps.get());
					misses = 0;
				} catch {
					if (++misses >= 10) {
						loadError = t('packs.languages.loadFailed');
						if (list) list = { ...list, running: null }; // the buttons work again; a press reads anew
						return;
					}
				}
			}
			if (stopped || !list) return;
			if (removing || !language) {
				// A removal or the Setup seed ended: no install of this page to report.
				onchange?.();
				return;
			}
			if (list.failed === language) error = t('packs.languages.failed', { language: languageLabel(language) });
			else notice = t('packs.languages.installedNotice', { language: languageLabel(language) });
			picked = { ...picked, [language]: [] };
			onchange?.();
		} finally {
			following = false;
		}
	}

	async function install(row: LanguagePackRow): Promise<void> {
		if (running) return;
		error = '';
		notice = '';
		try {
			list = normal(await deps.install(row.code, meaningsOf(row)));
		} catch (err) {
			error = errorText(err, t('packs.languages.startFailed'));
			await load();
			return;
		}
		await follow(row.code);
	}

	/** The removal of `id` ("remove-language:<code>"), also for the way back from a linked-account sign-in. */
	function actionFor(id: string): AdminAction | null {
		const row = list?.languages.find((l) => `remove-language:${l.code}` === id);
		if (!row) return null;
		const name = languageLabel(row.code);
		return {
			id,
			title: t('packs.removeDialog.title', { language: name }),
			text: removeWarning(row, name),
			confirmLabel: t('packs.languages.remove'),
			reauth: true,
			failed: t('packs.removeDialog.failed'),
			run: async (proof) => {
				try {
					list = normal(await deps.remove(row.code, proof ?? { currentPassword: '' }));
				} catch (err) {
					void load(); // a removal that stopped partway changed the list
					throw err;
				}
				error = '';
				notice = t('packs.languages.removedNotice', { language: name });
				onchange?.();
			}
		};
	}

	const confirm = new AdminConfirm({ here: () => adminSectionHref('packs'), mfa: () => app.auth.user?.mfa });

	function askRemove(row: LanguagePackRow): void {
		notice = '';
		const a = actionFor(`remove-language:${row.code}`);
		if (a) confirm.ask(a);
	}

	onMount(() => {
		void load().then(() => confirm.resume(actionFor));
	});
</script>

{#if loadError && !list}
	<p class="error" role="alert">{loadError}</p>
{:else if list && list.languages.length > 0}
	<section class="languages" aria-labelledby="packs-languages">
		<SectionHeading text={t('packs.languages.title')} id="packs-languages" />
		<p class="hint">{t('packs.languages.intro')}</p>
		{#if notice}<p role="status">{notice}</p>{/if}
		{#if error}<p class="error" role="alert">{error}</p>{/if}
		{#if loadError}<p class="error" role="alert">{loadError}</p>{/if}
		<ul class="list">
			{#each list.languages as row (row.code)}
				{@const name = languageLabel(row.code)}
				{@const usage = usageLine(row)}
				{@const meanings = meaningsOf(row)}
				{@const installedMeanings = meaningsInstalled(row)}
				<li>
					<Row label={name} sub={installState(row.installed, row.packs, row.bytes)} value={usage} />
					{#each row.meanings as m (m.code)}
						<SwitchRow
							label={t('packs.languages.meaning', { language: languageName(m.code) })}
							sub={installState(m.installed, m.packs, m.bytes)}
							checked={meanings.includes(m.code)}
							disabled={running !== null || installedMeanings.includes(m.code)}
							onchange={(on) => toggle(row, m.code, on)}
						/>
					{/each}
					{#if running?.language === row.code}
						<div class="progress" role="status">
							{#if running.kind === 'remove'}
								<p>{t('packs.languages.removing', { language: name })}</p>
							{:else if running.total > 0}
								<ProgressLine
									label={t('packs.languages.installing', { language: name })}
									value={running.done}
									max={running.total}
									text={t('packs.languages.progress', { done: running.done, total: running.total })}
									showText
								/>
							{:else}
								<p>{t('packs.languages.installing', { language: name })}</p>
							{/if}
						</div>
					{:else}
						<div class="end">
							{#if anyInstalled(row)}
								<Button
									variant="plain"
									tone="danger"
									aria-label={t('packs.languages.removeNamed', { language: name })}
									disabled={running !== null}
									onclick={() => askRemove(row)}
								>
									{t('packs.languages.remove')}
								</Button>
							{/if}
							{#if installWanted(row, meanings)}
								<Button
									variant="secondary"
									aria-label={t('packs.languages.installNamed', { language: name })}
									disabled={running !== null}
									onclick={() => void install(row)}
								>
									{t('packs.languages.install')}
								</Button>
							{/if}
						</div>
					{/if}
				</li>
			{/each}
		</ul>
	</section>
{/if}

<AdminConfirmSheet {confirm} />

<style>
	.languages {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--space-2);
	}
	.languages > :global(.section-heading) {
		margin-bottom: var(--space-2);
	}
	.list {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		gap: var(--space-3);
	}
	.list > li {
		min-width: 0;
		display: grid;
		gap: var(--space-1);
	}
	.end {
		display: flex;
		justify-content: flex-end;
		gap: var(--space-2);
	}
	.progress {
		display: grid;
		gap: var(--space-1);
	}
	.progress p,
	p {
		margin: 0;
	}
	.hint {
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
	.error {
		color: var(--readable-bad);
		font-weight: var(--weight-medium);
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
	}
</style>
