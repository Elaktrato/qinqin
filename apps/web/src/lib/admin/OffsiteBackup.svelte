<script lang="ts">
	// Settings -> Admin -> Backup -> Off-site backups (#233, docs/contracts/offsite-backup/), below the download (which keeps the
	// one primary action of the section, #106). The secret, the passphrase
	// and the own password are typed in, sent once and cleared; no answer carries them.
	import { onDestroy, onMount, tick } from 'svelte';
	import ReauthFields from './ReauthFields.svelte';
	import { reauthBody, reauthError, reauthFocus, reauthNeedsCode, reauthReady } from './reauth';
	import { ApiError } from '#lib/api/client.ts';
	import { getOffsite, newOffsiteKey, putOffsite, runOffsite, testOffsiteRestore, type OffsiteAnswer } from '#lib/api/adminOffsite.ts';
	import { t } from '#lib/i18n/index.ts';
	import { formatDateTime } from '#lib/i18n/format.ts';
	import Msg from '#lib/ui/Msg.svelte';
	import { Button, Field, Section, Select } from '#lib/ui/index.ts';
	import { useApp } from '#lib/context/context.ts';
	import { pollDelay } from './storageView';
	import {
		KEEP_MAX,
		TARGET_LABELS,
		draftFrom,
		needsSecretAgain,
		offsiteError,
		passphraseProblem,
		passphraseText,
		payloadFrom,
		runLine,
		statusLines,
		weekdayOptions,
		zoneList,
		type OffsiteDraft
	} from './offsiteView';
	const app = useApp();

	let answer = $state<OffsiteAnswer | null>(null);
	let draft = $state<OffsiteDraft | null>(null);
	let error = $state('');
	let notice = $state('');
	let busy = $state(false);
	let pass = $state('');
	let passAgain = $state('');
	let testPass = $state('');
	let ownPassword = $state('');
	let ownCode = $state('');
	let ownPasskey = $state('');
	let keyPassword = $state('');
	let keyCode = $state('');
	let keyPasskey = $state('');
	let sawCodeInvalid = $state(false);
	const needsCode = $derived(reauthNeedsCode(app.auth.user?.mfa, sawCodeInvalid));
	let saveFields = $state<ReturnType<typeof ReauthFields> | null>(null);
	let keyFields = $state<ReturnType<typeof ReauthFields> | null>(null);
	let timer: ReturnType<typeof setTimeout> | undefined;
	let polls = 0;
	let gone = false;

	const supported: readonly string[] | undefined =
		typeof Intl.supportedValuesOf === 'function' ? Intl.supportedValuesOf('timeZone') : undefined;
	const zones = $derived(zoneList(supported, draft?.timeZone ?? 'UTC').map((z) => ({ value: z, label: z })));
	const passProblem = $derived(pass === '' && passAgain === '' ? '' : passphraseProblem(pass, passAgain));
	const secretAgain = $derived(answer && draft ? needsSecretAgain(answer.settings, draft) : false);

	function schedule(): void {
		if (timer) clearTimeout(timer);
		timer = undefined;
		if (gone || !answer?.status.running) return;
		timer = setTimeout(() => void load(false), pollDelay(polls++));
	}

	async function load(resetDraft: boolean): Promise<void> {
		try {
			answer = await getOffsite();
			if (resetDraft || !draft) draft = draftFrom(answer.settings);
			if (!answer.status.running) polls = 0;
		} catch (err) {
			error = offsiteError(err instanceof ApiError ? err.code : undefined, err instanceof ApiError ? err.body : undefined, t('admin.offsite.loadError'));
		}
		schedule();
	}

	onMount(() => void load(true));
	onDestroy(() => {
		gone = true;
		if (timer) clearTimeout(timer);
	});

	/** Runs an action; a refused re-authentication focuses its field. */
	async function act(fn: () => Promise<void>, fallback: string, fields?: () => ReturnType<typeof ReauthFields> | null, clear?: (which: 'password' | 'code') => void): Promise<void> {
		if (busy) return;
		busy = true;
		error = notice = '';
		let refused = '';
		try {
			await fn();
		} catch (err) {
			const code = err instanceof ApiError ? err.code : undefined;
			if (fields && code && ['wrong_password', 'code_invalid', 'rate_limited', 'password_required', 'confirmation_invalid'].includes(code)) {
				refused = code;
				error = reauthError(refused);
			} else {
				error = offsiteError(code, err instanceof ApiError ? err.body : undefined, fallback);
			}
		} finally {
			busy = false;
			ownPasskey = keyPasskey = ''; // a confirmation is spent by the attempt
		}
		if (refused && fields) {
			if (refused === 'code_invalid') sawCodeInvalid = true;
			const f = reauthFocus(refused);
			if (f.clear) clear?.(f.clear);
			await tick();
			fields()?.focusField(f.focus);
		}
	}

	const setKey = (event: SubmitEvent) => {
		event.preventDefault();
		if (passphraseProblem(pass, passAgain) || !reauthReady(keyPassword, needsCode, keyCode, keyPasskey)) return;
		void act(
			async () => {
				answer = await newOffsiteKey({ passphrase: pass, ...reauthBody(keyPassword, needsCode, keyCode, keyPasskey) });
				pass = passAgain = keyPassword = keyCode = keyPasskey = '';
				notice = t('admin.offsite.passphrase.saved');
			},
			t('admin.offsite.actionError'),
			() => keyFields,
			(w) => (w === 'code' ? (keyCode = '') : (keyPassword = ''))
		);
	};

	const save = (event: SubmitEvent) => {
		event.preventDefault();
		if (!draft || !reauthReady(ownPassword, needsCode, ownCode, ownPasskey)) return;
		void act(
			async () => {
				answer = await putOffsite({ ...payloadFrom(draft!), ...reauthBody(ownPassword, needsCode, ownCode, ownPasskey) });
				draft = draftFrom(answer.settings);
				ownPassword = ownCode = ownPasskey = '';
				notice = t('admin.offsite.saved');
			},
			t('admin.offsite.saveError'),
			() => saveFields,
			(w) => (w === 'code' ? (ownCode = '') : (ownPassword = ''))
		);
	};

	const runNow = () =>
		act(async () => {
			await runOffsite();
			notice = t('admin.offsite.runStarted');
			await load(false);
		}, t('admin.offsite.actionError'));

	const restoreTest = (event: SubmitEvent) => {
		event.preventDefault();
		if (!testPass) return;
		void act(async () => {
			await testOffsiteRestore(testPass);
			testPass = '';
			notice = t('admin.offsite.test.started');
			await load(false);
		}, t('admin.offsite.actionError'));
	};
</script>

<Section title={t('admin.offsite.title')}>
	<p class="hint">{t('admin.offsite.intro')}</p>
	{#if error}<p class="error" role="alert">{error}</p>{/if}
	<p class="ok" role="status">{notice}</p>
	{#if answer && draft}
		<h3>{t('admin.offsite.status.title')}</h3>
		<ul class="lines" data-testid="offsite-status">
			{#each statusLines(answer) as line (line)}<li>{line}</li>{/each}
		</ul>
		<Button disabled={busy || !!answer.status.running} onclick={runNow}>{t('admin.offsite.run')}</Button>
		{#if answer.runs.length > 0}
			<details>
				<summary>{t('admin.offsite.runs.title')}</summary>
				<ul class="lines">
					{#each answer.runs as r (r.id)}<li>{runLine(r)}</li>{/each}
				</ul>
			</details>
		{/if}

		<h3>{t('admin.offsite.passphrase.title')}</h3>
		{#if answer.settings.key}
			<p>{t('admin.offsite.passphrase.set', { id: answer.settings.key.id, date: formatDateTime(answer.settings.key.createdAt) })}</p>
			<p class="hint">{t('admin.offsite.passphrase.change')}</p>
		{:else}
			<p>{t('admin.offsite.passphrase.none')}</p>
		{/if}
		<p class="warn" role="note">{t('admin.offsite.passphrase.warning')}</p>
		<form class="stack" onsubmit={setKey}>
			<Field label={t('admin.offsite.passphrase.new')} type="password" autocomplete="new-password" hint={t('admin.offsite.passphrase.hint')} bind:value={pass} />
			<Field
				label={t('admin.offsite.passphrase.again')}
				type="password"
				autocomplete="new-password"
				error={passphraseText(passProblem)}
				bind:value={passAgain}
			/>
			<ReauthFields bind:this={keyFields} bind:password={keyPassword} bind:code={keyCode} bind:passkey={keyPasskey} {needsCode} passwordLabel={t('admin.offsite.ownPasswordKey')} />
			<div class="actions">
				<Button type="submit" disabled={busy || pass === '' || passphraseProblem(pass, passAgain) !== '' || !reauthReady(keyPassword, needsCode, keyCode, keyPasskey)}
					>{t('admin.offsite.passphrase.save')}</Button
				>
			</div>
		</form>

		<form class="stack" onsubmit={save}>
			<fieldset>
				<legend>{t('admin.offsite.target.title')}</legend>
				{#each ['s3', 'webdav', 'local'] as const as target (target)}
					<label class="choice">
						<input type="radio" name="offsite-target" value={target} checked={draft.target === target} onchange={() => (draft!.target = target)} />
						{TARGET_LABELS[target]}
					</label>
				{/each}
			</fieldset>
			{#if draft.target === 'local'}
				<p class="hint">{answer.environment.localDir ? t('admin.offsite.local.on') : t('admin.offsite.local.off')}</p>
			{:else}
				{#if !answer.environment.secretAvailable}<p class="warn" role="note">{t('admin.offsite.secret.unavailable')}</p>{/if}
				{#if draft.target === 's3'}
					<Field label={t('admin.offsite.s3.endpoint')} name="endpoint" type="url" placeholder="https://s3.example.com" bind:value={draft.s3.endpoint} required />
					<Field label={t('admin.offsite.s3.region')} name="region" spellcheck="false" autocapitalize="off" bind:value={draft.s3.region} required />
					<Field label={t('admin.offsite.s3.bucket')} name="bucket" spellcheck="false" autocapitalize="off" bind:value={draft.s3.bucket} required />
					<Field label={t('admin.offsite.s3.prefix')} name="prefix" spellcheck="false" autocapitalize="off" bind:value={draft.s3.prefix} />
					<label class="choice">
						<input type="checkbox" checked={draft.s3.pathStyle} onchange={(e) => (draft!.s3.pathStyle = e.currentTarget.checked)} />
						{t('admin.offsite.s3.pathStyle')}
					</label>
					<Field label={t('admin.offsite.s3.accessKey')} name="accessKeyId" autocomplete="off" spellcheck="false" autocapitalize="off" bind:value={draft.s3.accessKeyId} required />
				{:else}
					<Field label={t('admin.offsite.webdav.url')} name="url" type="url" placeholder="https://cloud.example.org/remote.php/dav/files/you/qinqin/" bind:value={draft.webdav.url} required />
					<Field label={t('admin.offsite.webdav.username')} name="username" autocomplete="off" autocapitalize="off" bind:value={draft.webdav.username} required />
				{/if}
				{#if answer.settings.secret === 'undecryptable'}<p class="warn" role="note">{t('admin.offsite.secret.undecryptable')}</p>{/if}
				{#if draft.secretChoice === 'keep' && !secretAgain}
					<p>{t('admin.offsite.secret.set')}</p>
					<Button onclick={() => (draft!.secretChoice = 'replace')}>{t('admin.offsite.secret.replace')}</Button>
				{:else}
					{#if secretAgain && draft.secretChoice === 'keep'}<p class="hint">{t('admin.offsite.secret.again')}</p>{/if}
					<Field
						label={draft.target === 's3' ? t('admin.offsite.s3.secret') : t('admin.offsite.webdav.password')}
						type="password"
						name="secret"
						autocomplete="new-password"
						bind:value={draft.secret}
						oninput={() => (draft!.secretChoice = 'replace')}
					/>
					{#if answer.settings.secret === 'set' && !secretAgain}
						<Button onclick={() => ((draft!.secretChoice = 'keep'), (draft!.secret = ''))}>{t('admin.offsite.secret.keep')}</Button>
					{/if}
				{/if}
			{/if}

			<fieldset>
				<legend>{t('admin.offsite.schedule.title')}</legend>
				<label class="choice">
					<input type="checkbox" checked={draft.enabled} onchange={(e) => (draft!.enabled = e.currentTarget.checked)} />
					{t('admin.offsite.enabled')}
				</label>
				<Select
					label={t('admin.offsite.frequency')}
					bind:value={draft.frequency}
					options={[
						{ value: 'daily', label: t('admin.offsite.frequency.daily') },
						{ value: 'weekly', label: t('admin.offsite.frequency.weekly') }
					]}
				/>
				{#if draft.frequency === 'weekly'}
					<Select
						label={t('admin.offsite.weekday')}
						value={String(draft.weekday)}
						onchange={(e) => (draft!.weekday = Number(e.currentTarget.value))}
						options={weekdayOptions().map((o) => ({ value: String(o.value), label: o.label }))}
					/>
				{/if}
				<Field label={t('admin.offsite.time')} type="time" bind:value={draft.time} required />
				<Select label={t('admin.offsite.timeZone')} bind:value={draft.timeZone} options={zones} />
				<Field
					label={t('admin.offsite.keep')}
					type="number"
					min={1}
					max={KEEP_MAX}
					hint={t('admin.offsite.keepHint')}
					value={String(draft.keep)}
					oninput={(e) => (draft!.keep = Number(e.currentTarget.value))}
					required
				/>
			</fieldset>
			<ReauthFields bind:this={saveFields} bind:password={ownPassword} bind:code={ownCode} bind:passkey={ownPasskey} {needsCode} passwordLabel={t('admin.offsite.ownPassword')} />
			<div class="actions">
				<Button type="submit" disabled={busy || !reauthReady(ownPassword, needsCode, ownCode, ownPasskey)}>{t('admin.offsite.save')}</Button>
			</div>
		</form>

		<h3>{t('admin.offsite.test.title')}</h3>
		<p class="hint">{t('admin.offsite.test.intro')}</p>
		<form class="stack" onsubmit={restoreTest}>
			<Field label={t('admin.offsite.test.passphrase')} type="password" autocomplete="off" bind:value={testPass} />
			<div class="actions">
				<Button type="submit" disabled={busy || testPass === '' || !!answer.status.running}>{t('admin.offsite.test.start')}</Button>
			</div>
		</form>
		<p class="hint">
			<Msg key="admin.offsite.restoreHelp">{#snippet code(text: string)}<code>{text}</code>{/snippet}</Msg>
		</p>
	{/if}
</Section>

<style>
	.stack {
		display: grid;
		gap: var(--space-3);
		max-width: 28rem;
		margin-top: var(--space-3);
	}

	fieldset {
		display: grid;
		gap: var(--space-2);
		min-width: 0;
		margin: 0;
		padding: 0;
		border: 0;
	}

	legend {
		margin-bottom: var(--space-2);
		font-weight: var(--weight-strong);
	}

	.choice {
		display: flex;
		gap: var(--space-2);
		align-items: baseline;
		min-height: var(--hit);
	}

	h3 {
		margin: var(--space-5) 0 var(--space-2);
		font-size: var(--font-size-l);
		font-weight: var(--weight-strong);
	}

	.lines {
		margin: 0 0 var(--space-3);
		padding-left: var(--space-4);
		overflow-wrap: anywhere;
	}

	.hint {
		color: var(--readable-muted);
		font-size: var(--font-size-label);
	}

	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
	}

	.error {
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
	}

	.warn {
		overflow-wrap: anywhere;
	}

	.ok:empty {
		display: none;
	}

	code {
		overflow-wrap: anywhere;
	}
</style>
