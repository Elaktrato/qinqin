<script lang="ts">
	// Server admin → Packs (#367; AdminPacks and AdminPackReview boards): the installed packs under underline tabs by
	// type (All first), each a row with its licence, credit and the packages the server built from it, and Uninstall as
	// red text; then "Upload a pack" and the staged pack's review — what the server read from it, its licence, the
	// "I've checked the licence" switch, Install as the one primary and Discard as text. Uninstalling goes through the
	// confirm sheet with the administrator's re-authentication (admin-reauth.json, contract 149). Available to install
	// (AvailablePacks, speech/fetch.json) lists the packs the server fetches itself; a speech pack whose files are gone
	// says so in the installed list.
	//
	// API: <PackManager onchange? />
	import { onDestroy, onMount } from 'svelte';
	import { errorText, packErrorDetail } from '#lib/api/apiErrors.ts';
	import {
		discardStaged,
		installStaged,
		listPacks,
		stagePack,
		uninstallPack,
		waitForImport,
		type InstalledPack,
		type StagedPack
	} from '#lib/api/packs.ts';
	import { getCatalogue, type Catalogue } from '#lib/api/packages.ts';
	import type { UploadProgress } from '#lib/api/upload.ts';
	import { languageLabel } from '#lib/languages/index.ts';
	import { listLanguages } from '#lib/api/languages.ts';
	import { forgetSchemes } from '#lib/api/schemes.ts';
	import { useApp } from '#lib/context/context.ts';
	import { t } from '#lib/i18n/index.ts';
	import Msg from '#lib/ui/Msg.svelte';
	import { Button, Panel, Row, SectionHeading, Select, SwitchRow, Tabs } from '#lib/ui/index.ts';
	import AdminConfirmSheet from '#lib/admin/AdminConfirmSheet.svelte';
	import type { AvailablePack } from '#lib/api/adminSpeech.ts';
	import AvailablePacks from './AvailablePacks.svelte';
	import LanguagePacks from './LanguagePacks.svelte';
	import { AdminConfirm, type AdminAction } from '#lib/admin/adminConfirm.svelte.ts';
	import { adminSectionHref } from '#lib/admin/sections.ts';
	import {
		groupPacks,
		licenceCaution,
		licenceConfirmation,
		licenceLabel,
		licenceLine,
		packLanguages,
		packageLine,
		packagesBuilding,
		packagesOf,
		packagesUnavailable,
		progressText,
		importProgressText,
		replaceLines,
		contrastSummary,
		contrastView,
		uninstallWarning
	} from './packsView';

	type Phase = 'idle' | 'uploading' | 'review' | 'importing';

	let packs = $state<InstalledPack[]>([]);
	let loading = $state(true);
	let loadError = $state('');

	// What the server has built from the installed packs (GET /api/packages); null until read.
	let catalogue = $state<Catalogue | null>(null);
	let catalogueFailed = $state(false);

	async function loadCatalogue(): Promise<void> {
		try {
			catalogue = await getCatalogue();
			catalogueFailed = false;
		} catch {
			catalogue = null;
			catalogueFailed = true;
		}
	}

	let phase = $state<Phase>('idle');
	let fileInput = $state<HTMLInputElement>();
	let file = $state<File | null>(null);
	let progress = $state<UploadProgress>({ loaded: 0, total: 0 });
	let staged = $state<StagedPack | null>(null);
	// The study language of a plain Yomitan zip that names none (#299); '' = the file's own.
	let language = $state('');
	let languages = $state<string[]>([]);
	// A running import's progress, when it reports one.
	let importProgress = $state<{ done: number; total: number } | undefined>(undefined);
	let confirmed = $state(false);
	let notice = $state('');
	// Called after an install or uninstall changed the installed packs.
	let { onchange }: { onchange?: () => void } = $props();

	let error = $state('');
	// The pack validator's English reason under a pack_invalid error (packErrorDetail).
	let errorDetail = $state('');
	let upload: AbortController | null = null;
	let poll: AbortController | null = null;

	const app = useApp();

	/**
	 * changed: the installed packs changed; the session forgets the schemes it read and the course lessons' glosses,
	 * and reads the installed dictionaries again (their meaning languages order the glosses), then the list reloads.
	 */
	async function changed(): Promise<void> {
		if (app.session !== null) {
			forgetSchemes(app.session.caches);
			app.session.caches.courses.forgetGlosses();
			void app.session.dictionaries.load();
		}
		await load();
		onchange?.();
	}
	const confirm = new AdminConfirm({ here: () => adminSectionHref('packs'), mfa: () => app.auth.user?.mfa });
	let tab = $state('all');
	// The packs of Available to install: an installed one whose files are gone (a restored backup) is marked below.
	let available = $state.raw<AvailablePack[]>([]);
	const filesMissing = $derived(available.filter((p) => p.filesMissing).map((p) => p.id));

	const groups = $derived(groupPacks(packs));
	const tabs = $derived([
		{ id: 'all', label: t('packs.tab.all') },
		...groups.map((g) => ({ id: g.type, label: g.label }))
	]);
	const shown = $derived(tab === 'all' ? groups : groups.filter((g) => g.type === tab));
	const checking = $derived(phase === 'uploading' && progress.total > 0 && progress.loaded >= progress.total);
	const caution = $derived(staged ? licenceCaution(staged.manifest.license) : null);
	const replaces = $derived(staged ? replaceLines(staged) : []);

	async function load(): Promise<void> {
		loading = true;
		loadError = '';
		try {
			packs = await listPacks();
			void loadCatalogue();
		} catch (err) {
			packs = [];
			loadError = errorText(err, t('packs.error.load'));
		} finally {
			loading = false;
		}
	}

	onMount(() => {
		void load().then(() => confirm.resume(actionFor));
		listLanguages()
			.then((list) => (languages = list.map((l) => l.code)))
			.catch(() => (languages = []));
	});

	// A pack staged but never installed is dropped when the page goes
	// away (best effort; the server also expires it after 30 minutes).
	onDestroy(() => {
		upload?.abort();
		poll?.abort();
		if (staged && phase === 'review') void discardStaged(staged.token).catch(() => {});
	});

	function pick(event: Event): void {
		file = (event.currentTarget as HTMLInputElement).files?.[0] ?? null;
		error = '';
		errorDetail = '';
		notice = '';
	}

	async function startUpload(): Promise<void> {
		if (!file || phase !== 'idle') return;
		error = '';
		errorDetail = '';
		notice = '';
		progress = { loaded: 0, total: 0 };
		upload = new AbortController();
		phase = 'uploading';
		try {
			staged = await stagePack(file, { onProgress: (p) => (progress = p), signal: upload.signal, language });
			confirmed = false;
			phase = 'review';
		} catch (err) {
			phase = 'idle';
			if (err instanceof DOMException && err.name === 'AbortError') notice = t('packs.upload.cancelled');
			else {
				error = errorText(err, t('packs.upload.failed'));
				errorDetail = packErrorDetail(err);
			}
		} finally {
			upload = null;
		}
	}

	function cancelUpload(): void {
		upload?.abort();
	}

	function resetForm(): void {
		staged = null;
		confirmed = false;
		file = null;
		if (fileInput) fileInput.value = '';
		phase = 'idle';
	}

	async function discard(): Promise<void> {
		if (!staged) return;
		const token = staged.token;
		resetForm();
		try {
			await discardStaged(token);
			notice = t('packs.discarded');
		} catch (err) {
			error = errorText(err, t('packs.error.discard'));
		}
	}

	async function install(): Promise<void> {
		if (!staged || !confirmed || phase !== 'review') return;
		const { token, manifest } = staged;
		error = '';
		notice = '';
		try {
			// The licence echoed here is the one shown in the review card.
			await installStaged(token, manifest.license);
		} catch (err) {
			error = errorText(err, t('packs.error.startImport'));
			return;
		}
		phase = 'importing';
		importProgress = undefined;
		poll = new AbortController();
		try {
			const result = await waitForImport(token, {
				signal: poll.signal,
				onStatus: (s) => (importProgress = s.progress)
			});
			if (result.status === 'done') {
				notice = t('packs.installed', {
					name: manifest.name,
					summary: result.summary ?? t('packs.installedDone')
				});
				if (result.warning) error = result.warning;
				await changed();
			} else {
				error = result.error ?? t('packs.error.importFailed');
			}
			resetForm();
		} catch (err) {
			if (!(err instanceof DOMException && err.name === 'AbortError')) {
				error = errorText(err, t('packs.error.lostContact'));
				resetForm();
			}
		} finally {
			poll = null;
		}
	}

	/** The uninstall of `id` ("uninstall:<type>/<packId>"), also for the way back from a linked-account sign-in. */
	function actionFor(id: string): AdminAction | null {
		const pack = packs.find((p) => `uninstall:${p.type}/${p.packId}` === id);
		if (!pack) return null;
		const name = pack.name || pack.packId;
		return {
			id,
			title: t('packs.uninstallDialog.title', { name }),
			text: uninstallWarning(pack.type),
			confirmLabel: t('packs.list.uninstall'),
			reauth: true,
			failed: t('packs.error.uninstall'),
			run: async (proof) => {
				await uninstallPack(pack.type, pack.packId, proof ?? { currentPassword: '' });
				notice = t('packs.uninstalled', { name });
				error = '';
				await changed();
			}
		};
	}

	function askUninstall(pack: InstalledPack): void {
		notice = '';
		const a = actionFor(`uninstall:${pack.type}/${pack.packId}`);
		if (a) confirm.ask(a);
	}

	function fmtDate(iso: string): string {
		const d = new Date(iso);
		return Number.isNaN(d.getTime()) ? '' : d.toISOString().slice(0, 10);
	}
</script>

<div class="packs">
	{#if notice}<p class="notice" role="status">{notice}</p>{/if}
	{#if error}
		<p class="error" role="alert">{error}</p>
		{#if errorDetail}
			<details class="detail">
				<summary>{t('packs.error.serverDetail')}</summary>
				<p>{errorDetail}</p>
			</details>
		{/if}
	{/if}
	{#if catalogue?.building}
		<p class="notice" role="status">{packagesBuilding()}</p>
	{:else if catalogueFailed}
		<p class="hint">{packagesUnavailable()}</p>
	{/if}

	<LanguagePacks onchange={() => void changed()} />

	{#if loading}
		<p class="hint">{t('packs.list.loading')}</p>
	{:else if loadError}
		<p class="error" role="alert">{loadError}</p>
		<Button variant="plain" onclick={load}>{t('packs.list.retry')}</Button>
	{:else if packs.length === 0}
		<p class="hint">
			<Msg key="packs.list.none">{#snippet code(text: string)}<code>{text}</code>{/snippet}</Msg>
		</p>
	{:else}
		<Tabs label={t('packs.tab.label')} {tabs} bind:selected={tab} scroll>
			{#snippet panel()}
				{#each shown as group (group.type)}
					<section aria-labelledby="packs-{group.type}">
						<SectionHeading text={group.label} id="packs-{group.type}" />
						<ul class="pack-list">
							{#each group.packs as pack (pack.packId)}
								{@const lic = licenceLine(pack.license)}
								<li>
									<Row
										label={pack.name || pack.packId}
										sub={[pack.packId, ...packLanguages(pack).map((l) => languageLabel(l))].join(
											' · '
										)}
										value={[pack.version, pack.updatedAt ? fmtDate(pack.updatedAt) : '']
											.filter(Boolean)
											.join(' · ')}
									/>
									<p class:unrecorded={!lic.recorded}>
										{#if lic.recorded}<span class="label">
												{t('packs.list.licence', { label: licenceLabel() })}
											</span>
										{/if}{lic.text}
									</p>
									{#if pack.attribution}
										<p>
											<span class="label">{t('packs.list.attribution')}</span>
											{pack.attribution}
										</p>
									{/if}
									{#if pack.type === 'speech' && filesMissing.includes(pack.packId)}
										<p class="caution">{t('packs.list.filesMissing')}</p>
									{/if}
									{#each packagesOf(pack, catalogue?.packages ?? []) as row (row.id)}
										{@const line = packageLine(row)}
										<p class="package">
											<span class="label">{t('packs.list.package')}</span>
											{line.text}
										</p>
										{#if line.error}<p class="error package-error">
												{t('packs.list.buildFailed', { error: line.error })}
											</p>{/if}
									{/each}
									<div class="end">
										<Button
											variant="plain"
											tone="danger"
											aria-label={`${t('packs.list.uninstall')} ${pack.name || pack.packId}`}
											onclick={() => askUninstall(pack)}
										>
											{t('packs.list.uninstall')}
										</Button>
									</div>
								</li>
							{/each}
						</ul>
					</section>
				{/each}
			{/snippet}
		</Tabs>
	{/if}

	<AvailablePacks onlist={(packs) => (available = packs)} oninstalled={() => void changed()} />

	<section aria-labelledby="packs-upload">
		<SectionHeading text={t('packs.upload.title')} id="packs-upload" />
		<form
			class="install"
			onsubmit={(event) => {
				event.preventDefault();
				void startUpload();
			}}
		>
			<label class="file">
				<span>{t('packs.upload.file')}</span>
				<input
					bind:this={fileInput}
					type="file"
					accept=".zip,application/zip"
					onchange={pick}
					disabled={phase !== 'idle'}
				/>
			</label>
			<Select
				label={t('packs.upload.language')}
				bind:value={language}
				disabled={phase !== 'idle'}
				hint={t('packs.upload.languageHint')}
				options={[
					{ value: '', label: t('packs.upload.languageFromFile') },
					...languages.map((code) => ({ value: code, label: languageLabel(code) }))
				]}
			/>
			<Button type="submit" variant={staged ? 'secondary' : 'primary'} disabled={!file || phase !== 'idle'}>
				{t('packs.upload.submit')}
			</Button>
		</form>

		{#if phase === 'uploading'}
			<div class="progress" role="status">
				{#if checking}
					<p>{t('packs.upload.checking')}</p>
					<progress aria-label={t('packs.upload.checkingLabel')}></progress>
				{:else}
					<p>{t('packs.upload.progress', { progress: progressText(progress) })}</p>
					<progress
						max={progress.total || 1}
						value={progress.loaded}
						aria-label={t('packs.upload.progressLabel')}
					></progress>
				{/if}
				<Button variant="plain" onclick={cancelUpload}>{t('common.action.cancel')}</Button>
			</div>
		{/if}
	</section>

	{#if staged && (phase === 'review' || phase === 'importing')}
		<section class="review" aria-labelledby="review-heading">
			<SectionHeading text={t('packs.review.title')} id="review-heading" />
			<p class="hint">{t('packs.review.intro')}</p>
			<ul class="pack-list">
				<li><Row label={t('packs.review.name')} value={staged.manifest.name} /></li>
				<li><Row label={t('packs.review.id')} value={staged.manifest.id} /></li>
				<li><Row label={t('packs.review.version')} value={staged.manifest.version} /></li>
				<li><Row label={t('packs.review.type')} value={staged.manifest.type} /></li>
				{#if staged.manifest.languages?.length}
					<li>
						<Row
							label={t('packs.review.languages')}
							value={staged.manifest.languages.map((l) => languageLabel(l)).join(', ')}
						/>
					</li>
				{:else if staged.manifest.language}
					<li><Row label={t('packs.review.language')} value={languageLabel(staged.manifest.language)} /></li>
				{/if}
				<li><Row label={t('packs.review.attribution')} value={staged.manifest.attribution} /></li>
			</ul>
			<SectionHeading text={licenceLabel()} level={3} />
			<!-- Panel raised: the licence text under review, read as one object (#106). -->
			<div class="licence"><Panel raised>{staged.manifest.license}</Panel></div>
			{#if staged.manifest.notice}
				<p class="notice-text">
					<span class="label">{t('packs.review.notice')}</span>
					{staged.manifest.notice}
				</p>
			{/if}
			{#if staged.themes?.length}
				<!-- A theme pack: the measured contrast of every theme (reported, never enforced). -->
				<div class="contrast">
					<SectionHeading text={t('packs.contrast.title')} level={3} />
					<p>{contrastSummary(staged.themes)}</p>
					{#each staged.themes as theme (theme.id)}
						{@const view = contrastView(theme)}
						<!-- svelte-ignore a11y_no_noninteractive_tabindex (a scrollable region is keyboard reachable, WCAG 2.1.1) -->
						<div class="ui-table-scroll" tabindex="0" role="region" aria-label={view.caption}>
							<table class="ui-table">
								<caption>{view.caption}</caption>
								<thead>
									<tr>
										<th scope="col">{t('packs.contrast.col.pair')}</th>
										<th scope="col">{t('packs.contrast.col.ratio')}</th>
										<th scope="col">{t('packs.contrast.col.needed')}</th>
										<th scope="col">{t('packs.contrast.col.result')}</th>
									</tr>
								</thead>
								<tbody>
									{#each view.rows as row, i (i)}
										<tr class:below={!row.pass}>
											<th scope="row">{row.pair}</th>
											<td>{row.ratio}</td>
											<td>{row.needed}</td>
											<td class="result">{row.result}</td>
										</tr>
									{/each}
								</tbody>
							</table>
						</div>
					{/each}
				</div>
			{/if}
			{#if caution}
				<p class="caution" role="note">{caution}</p>
			{/if}
			{#if replaces.length > 0}
				<ul class="replaces">
					{#each replaces as line (line.text)}
						<li class:changed={line.licenceChanged}>{line.text}</li>
					{/each}
				</ul>
			{/if}
			<SwitchRow label={licenceConfirmation()} bind:checked={confirmed} disabled={phase !== 'review'} />
			<Button variant="primary" wide onclick={install} disabled={!confirmed || phase !== 'review'}>
				{t('packs.review.install')}
			</Button>
			<div class="end">
				<Button variant="plain" tone="muted" onclick={discard} disabled={phase !== 'review'}>
					{t('packs.review.discard')}
				</Button>
			</div>
			{#if phase === 'importing'}
				<div class="progress" role="status">
					<p>{t('packs.review.importing')}</p>
					{#if importProgress && importProgress.total > 0}
						<p>{importProgressText(importProgress)}</p>
						<progress
							max={importProgress.total}
							value={importProgress.done}
							aria-label={t('packs.review.importingLabel')}
						></progress>
					{:else}
						<progress aria-label={t('packs.review.importingLabel')}></progress>
					{/if}
				</div>
			{/if}
		</section>
	{/if}

	<Row label={t('packs.list.sources')} href="/sources" />
	<p class="hint">{t('packs.intro')}</p>
</div>

<AdminConfirmSheet {confirm} />

<style>
	.packs {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--space-3);
	}
	section {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--space-2);
	}
	/* The gap and the heading's margin make its 1rem step to the content. */
	section > :global(.section-heading) {
		margin-bottom: var(--space-2);
	}
	.install {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--space-3);
	}
	.file {
		display: grid;
		gap: var(--space-1);
		font-size: var(--font-size-label);
		font-weight: var(--weight-bold);
		color: var(--readable-muted);
	}
	.file input {
		min-height: var(--hit);
		max-width: 100%;
		color: var(--text);
		font-weight: var(--weight-regular);
	}
	.progress {
		display: grid;
		gap: var(--space-2);
	}
	.progress progress {
		width: 100%;
		max-width: 28rem;
	}
	.licence {
		overflow-wrap: anywhere;
	}
	.notice-text {
		white-space: pre-line;
		overflow-wrap: anywhere;
	}
	.caution {
		margin: 0;
		font-weight: var(--weight-bold);
	}
	.replaces {
		margin: 0;
		padding-inline-start: var(--space-5);
	}
	.replaces .changed {
		font-weight: var(--weight-strong);
		text-decoration: underline;
	}
	.end {
		display: flex;
		justify-content: flex-end;
	}
	/* One hairline row per installed pack; a pack's text never widens the page on a phone (#296). */
	.pack-list {
		list-style: none;
		margin: 0;
		padding: 0;
	}
	.pack-list > li {
		min-width: 0;
		overflow-wrap: anywhere;
	}
	.pack-list p {
		margin-block: var(--space-1);
		font-size: var(--font-size-s);
	}
	.package {
		font-variant-numeric: tabular-nums;
	}
	.label {
		color: var(--readable-muted);
	}
	.unrecorded {
		font-style: italic;
	}
	.hint {
		margin: 0;
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
	.notice {
		margin: 0;
	}
	.error {
		color: var(--readable-bad);
		font-weight: var(--weight-medium);
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
	}
	/* The contrast tables of a staged theme pack are .ui-tables: the result is a word; a row below its minimum is
	   also strong (never colour alone). */
	.contrast .ui-table-scroll {
		margin-block: var(--space-2);
	}
	.contrast tr.below .result {
		font-weight: var(--weight-strong);
	}
</style>
