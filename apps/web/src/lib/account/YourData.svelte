<script lang="ts">
	import { onDestroy, tick } from 'svelte';
	import { formatBytes } from '#lib/i18n/format.ts';
	import { apiErrorBody } from '#lib/api/client.ts';
	import {
		applyRestore,
		discardRestore,
		downloadMyData,
		restoreStatus,
		safetyExportTicket,
		uploadRestore
	} from '#lib/api/backup.ts';
	import { t } from '#lib/i18n/index.ts';
	import { downloadUrl } from '#lib/native/files.ts';
	import Msg from '#lib/ui/Msg.svelte';
	import {
		canApply,
		clearLocalAfterRestore,
		errorText,
		needsDropAck,
		nextPollDelay,
		replaceSentence,
		restoreSentence,
		skippedKey,
		stageProblem,
		unresolvedLines,
		type StageView
	} from './backupView';
	import { Button, Field, Section, SwitchRow } from '#lib/ui/index.ts';
	import { useApp } from '#lib/context/context.ts';
	import OwnCodeField from './OwnCodeField.svelte';
	import PasskeyConfirm from './PasskeyConfirm.svelte';
	import { ownCodeKind } from './ownCode.ts';
	const app = useApp();

	/** A browser navigates to the ticket; the Android app fetches it and opens the save screen (lib/native). */
	async function saveBackup(url: string): Promise<void> {
		if ((await downloadUrl(url, 'qinqin-data.zip')) === 'failed') throw new Error('download failed');
	}

	// Settings -> Account -> Your data: download everything you own, or
	// replace it all from such a download. The restore is staged (uploaded
	// and checked first), then confirmed with the password.
	let {
		reload = () => location.reload(),
		assign = saveBackup,
		storage = typeof localStorage === 'undefined' ? null : localStorage
	}: {
		reload?: () => void;
		assign?: (url: string) => void | Promise<void>;
		storage?: Pick<Storage, 'getItem' | 'setItem' | 'removeItem'> | null;
	} = $props();

	let error = $state('');
	let busy = $state(false);
	let progress = $state<number | null>(null);
	let token = $state('');
	let view = $state<StageView | null>(null);
	let ackDrop = $state(false);
	let password = $state('');
	let code = $state('');
	let typed = $state('');
	let droppedReviews = $state(0);
	let timer: ReturnType<typeof setTimeout> | undefined;
	let polls = 0;

	const username = $derived(app.auth.user?.username ?? '');
	// The account's own second step (#424): an authenticator, a recovery
	// code with passkeys only, or an emailed code; a passkey stands for all.
	const needsCode = $derived(ownCodeKind(app.auth.user) !== 'none');
	const ok = $derived(
		canApply({
			status: view?.status ?? 'invalid',
			report: view?.report ?? null,
			ackDrop,
			password,
			needsCode,
			code,
			typed,
			username,
			busy
		})
	);

	// A passkey stands for the password and the code; the rest still applies.
	const okWithPasskey = $derived(
		canApply({
			status: view?.status ?? 'invalid',
			report: view?.report ?? null,
			ackDrop,
			password: '-',
			needsCode: false,
			code,
			typed,
			username,
			busy
		})
	);

	async function focusHeading(): Promise<void> {
		await tick();
		document.getElementById('account-data-heading')?.focus();
	}

	async function download(): Promise<void> {
		busy = true;
		error = '';
		try {
			await downloadMyData(assign);
		} catch (err) {
			const b = apiErrorBody(err);
			error = errorText(b?.error, t('account.data.downloadFailed'));
		} finally {
			busy = false;
		}
	}

	function stopPolling(): void {
		if (timer) clearTimeout(timer);
		timer = undefined;
	}

	async function poll(): Promise<void> {
		try {
			view = await restoreStatus(token);
		} catch (err) {
			const b = apiErrorBody(err);
			error = errorText(b?.error, t('account.data.statusFailed'));
			view = null;
			return;
		}
		if (view.status === 'validating' || view.status === 'running') {
			timer = setTimeout(poll, nextPollDelay(polls++));
			return;
		}
		if (view.status === 'done') {
			droppedReviews = storage
				? clearLocalAfterRestore(storage, app.session?.user ?? null, app.session?.outbox)
				: 0;
			try {
				if (typeof caches !== 'undefined') for (const k of await caches.keys()) await caches.delete(k);
			} catch {
				// no cache storage: nothing to clear
			}
			timer = setTimeout(reload, 6000);
		}
		await focusHeading();
	}

	async function pick(event: Event): Promise<void> {
		const input = event.currentTarget as HTMLInputElement;
		const file = input.files?.[0];
		input.value = '';
		if (!file) return;
		stopPolling();
		error = '';
		view = null;
		ackDrop = false;
		busy = true;
		progress = 0;
		try {
			const out = await uploadRestore(
				file,
				(p) => (progress = p.total ? Math.round((p.loaded / p.total) * 100) : 0)
			);
			token = out.token;
			polls = 0;
			progress = null;
			await poll();
		} catch (err) {
			progress = null;
			const b = apiErrorBody(err);
			error = errorText(b?.error, t('account.data.uploadFailed'));
		} finally {
			busy = false;
		}
	}

	async function safety(): Promise<void> {
		error = '';
		try {
			await assign((await safetyExportTicket()).url);
		} catch (err) {
			const b = apiErrorBody(err);
			error = errorText(b?.error, t('account.data.noEarlier'));
		}
	}

	async function downloadCurrent(): Promise<void> {
		await download();
	}

	async function restore(event: SubmitEvent | null, passkeyConfirmation?: string): Promise<void> {
		event?.preventDefault();
		if (passkeyConfirmation ? !okWithPasskey : !ok) return;
		busy = true;
		error = '';
		try {
			await applyRestore(
				token,
				passkeyConfirmation
					? { confirm: typed, passkeyConfirmation, unresolved: ackDrop ? 'drop' : undefined }
					: {
							confirm: typed,
							password,
							code: code.trim() || undefined,
							unresolved: ackDrop ? 'drop' : undefined
						}
			);
			password = '';
			code = '';
			polls = 0;
			view = view ? { ...view, status: 'running' } : view;
			timer = setTimeout(poll, 1000);
			await focusHeading();
		} catch (err) {
			const b = apiErrorBody(err);
			error = errorText(b?.error, t('account.data.restoreFailed'));
		} finally {
			busy = false;
		}
	}

	async function cancel(): Promise<void> {
		stopPolling();
		try {
			await discardRestore(token);
		} catch {
			// the stage expires on its own
		}
		view = null;
		token = '';
		await focusHeading();
	}

	onDestroy(stopPolling);
</script>

<Section title={t('account.data.backupTitle')} headingId="account-data-heading" focusable>
	<p class="hint">{t('account.data.downloadHint')}</p>
	<div><Button disabled={busy} onclick={download}>{t('account.data.download')}</Button></div>
	<p class="hint">
		<Msg key="account.data.lookupsHint">{#snippet link(text: string)}<a href="/lookups">{text}</a>{/snippet}</Msg>
	</p>
</Section>

<Section title={t('account.data.restoreTitle')}>
	<p class="hint">
		<Msg key="account.data.restoreHint">{#snippet strong(text: string)}<strong>{text}</strong>{/snippet}</Msg>
	</p>
	{#if !view || view.status === 'invalid' || view.status === 'failed'}
		<label class="file">
			{t('account.data.file')}
			<input type="file" accept=".zip,application/zip" disabled={busy} onchange={pick} />
		</label>
	{/if}
	{#if progress !== null}
		<div
			role="progressbar"
			aria-label={t('account.data.upload')}
			aria-valuemin="0"
			aria-valuemax="100"
			aria-valuenow={progress}
		>
			{progress}%
		</div>
	{/if}
	{#if view?.status === 'validating'}
		<p role="status">{t('account.data.checking')}</p>
	{/if}
	{#if view?.status === 'invalid'}
		<p role="alert">{stageProblem(view)}</p>
		{#if view.report?.blocking.length}<ul>
				{#each view.report.blocking as b, i (i)}<li>{b}</li>{/each}
			</ul>{/if}
	{/if}
	{#if view?.status === 'ready' && view.report}
		{@const r = view.report}
		<p>{replaceSentence(r)}</p>
		<p>{restoreSentence(r)}</p>
		{#each r.warnings as w, i (i)}<p role="note">{w}</p>{/each}
		{#if r.reidentifiedEvents}<p class="hint">
				{t('account.data.reidentified', { count: r.reidentifiedEvents })}
			</p>{/if}
		{#if needsDropAck(r)}
			<div role="group" aria-label={t('account.data.missingWords')}>
				<p>{t('account.data.missingWordsText')}</p>
				<ul>
					{#each unresolvedLines(r) as l, i (i)}<li>{l}</li>{/each}
				</ul>
				{#if r.unresolved.sentences}<p>
						{t('account.data.missingSentences', { count: r.unresolved.sentences })}
					</p>{/if}
				<SwitchRow label={t('account.data.dropAck')} bind:checked={ackDrop} />
			</div>
		{/if}
		<p><Button disabled={busy} onclick={downloadCurrent}>{t('account.data.downloadCurrent')}</Button></p>
		<form onsubmit={restore} class="stack">
			<Field
				label={t('account.field.yourPassword')}
				type="password"
				autocomplete="current-password"
				bind:value={password}
			/>
			{#if needsCode}
				<OwnCodeField disabled={busy} bind:value={code} />
			{/if}
			<Field label={t('account.data.typeUsername', { username })} autocomplete="off" bind:value={typed} />
			<PasskeyConfirm disabled={busy || !okWithPasskey} onconfirmed={(c) => restore(null, c)} />
			<div class="actions">
				<Button type="submit" variant="primary" disabled={!ok}>{t('account.data.restore')}</Button>
				<Button disabled={busy} onclick={cancel}>{t('common.action.cancel')}</Button>
			</div>
		</form>
	{/if}
	{#if view?.status === 'running'}
		<p role="status">{t('account.data.restoring')}</p>
	{/if}
	{#if view?.status === 'done' && view.result}
		<p role="status">
			{t('account.data.restored')}
			{#if droppedReviews}{t('account.data.droppedReviews', { count: droppedReviews })}{/if}
			{t('account.data.reloadSoon')}
		</p>
		{#each view.result.skipped ?? [] as part (part)}
			{@const key = skippedKey(part)}
			{#if key}<p class="hint">{t(key)}</p>{/if}
		{/each}
		<p class="actions">
			<Button onclick={reload}>{t('account.data.reloadNow')}</Button>
			<Button onclick={safety}>{t('account.data.downloadBefore')}</Button>
		</p>
	{/if}
	{#if view?.status === 'failed'}
		<p role="alert">
			{t('account.data.nothingChanged', { problem: stageProblem(view) || t('account.data.failed') })}
		</p>
	{/if}
	{#if error}<p role="alert">{error}</p>{/if}
	{#if view?.report}<p class="hint">{t('account.data.size', { size: formatBytes(view.report.bytes) })}</p>{/if}
</Section>

<style>
	.stack {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--space-3);
	}

	.file {
		display: grid;
		gap: var(--space-1);
		min-height: var(--hit);
		margin-block: var(--space-2);
		font-size: var(--font-size-s);
		font-weight: var(--weight-strong);
		color: var(--readable-muted);
	}

	.hint {
		margin: 0;
		color: var(--readable-muted);
	}

	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
	}
</style>
