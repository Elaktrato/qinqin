<script lang="ts">
	// Server admin → Backups → Off-site, on a schedule (#233, docs/contracts/offsite-backup/; AdminBackup board, #367),
	// below the download (which keeps the one primary of the section). The secret and the passphrase are typed in,
	// sent once and cleared; no answer carries them. Saving the settings and making a new key go through the confirm
	// sheet with the administrator's re-authentication (admin-reauth.json), without the linked-account way while the
	// form holds a secret.
	import { onDestroy, onMount } from 'svelte';
	import { ApiError } from '#lib/api/client.ts';
	import {
		getOffsite,
		newOffsiteKey,
		putOffsite,
		runOffsite,
		testOffsiteRestore,
		type OffsiteAnswer
	} from '#lib/api/adminOffsite.ts';
	import { t } from '#lib/i18n/index.ts';
	import { formatDateTime } from '#lib/i18n/format.ts';
	import Msg from '#lib/ui/Msg.svelte';
	import { Button, Field, InlineChoice, Row, SectionHeading, Select, Stepper, SwitchRow } from '#lib/ui/index.ts';
	import AdminConfirmSheet from './AdminConfirmSheet.svelte';
	import { ActionFailed, AdminConfirm } from './adminConfirm.svelte.ts';
	import { adminSectionHref } from './sections';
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
	const confirm = new AdminConfirm({ here: () => adminSectionHref('backup'), mfa: () => app.auth.user?.mfa });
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
			error = offsiteError(
				err instanceof ApiError ? err.code : undefined,
				err instanceof ApiError ? err.body : undefined,
				t('admin.offsite.loadError')
			);
		}
		schedule();
	}

	onMount(() => void load(true));
	onDestroy(() => {
		gone = true;
		if (timer) clearTimeout(timer);
	});

	/** Runs an action that needs no re-authentication. */
	async function act(fn: () => Promise<void>, fallback: string): Promise<void> {
		if (busy) return;
		busy = true;
		error = notice = '';
		try {
			await fn();
		} catch (err) {
			error = offsiteError(
				err instanceof ApiError ? err.code : undefined,
				err instanceof ApiError ? err.body : undefined,
				fallback
			);
		} finally {
			busy = false;
		}
	}

	/** A refusal that is not about the proof, in the offsite sentences (the sheet says the proof's own). */
	function offsiteFailure(err: unknown, fallback: string): never {
		const code = err instanceof ApiError ? err.code : undefined;
		if (
			code &&
			[
				'wrong_password',
				'code_invalid',
				'rate_limited',
				'password_required',
				'confirmation_invalid',
				'busy'
			].includes(code)
		)
			throw err;
		throw new ActionFailed(offsiteError(code, err instanceof ApiError ? err.body : undefined, fallback));
	}

	const setKey = (event: SubmitEvent) => {
		event.preventDefault();
		if (passphraseProblem(pass, passAgain)) return;
		error = notice = '';
		confirm.ask({
			id: 'offsite-key',
			title: t('admin.offsite.keyTitle'),
			text: t('admin.offsite.passphrase.warning'),
			confirmLabel: t('admin.offsite.passphrase.save'),
			reauth: true,
			staysOnPage: true,
			failed: t('admin.offsite.actionError'),
			run: async (proof) => {
				try {
					answer = await newOffsiteKey({ passphrase: pass, ...(proof ?? { currentPassword: '' }) });
				} catch (err) {
					offsiteFailure(err, t('admin.offsite.actionError'));
				}
				pass = passAgain = '';
				notice = t('admin.offsite.passphrase.saved');
			}
		});
	};

	const save = (event: SubmitEvent) => {
		event.preventDefault();
		if (!draft) return;
		error = notice = '';
		confirm.ask({
			id: 'offsite-save',
			title: t('admin.offsite.saveTitle'),
			text: t('admin.offsite.intro'),
			confirmLabel: t('admin.offsite.save'),
			reauth: true,
			staysOnPage: true,
			failed: t('admin.offsite.saveError'),
			run: async (proof) => {
				try {
					answer = await putOffsite({ ...payloadFrom(draft!), ...(proof ?? { currentPassword: '' }) });
				} catch (err) {
					offsiteFailure(err, t('admin.offsite.saveError'));
				}
				draft = draftFrom(answer!.settings);
				notice = t('admin.offsite.saved');
			}
		});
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

<section aria-labelledby="offsite-head">
	<SectionHeading text={t('admin.offsite.title')} id="offsite-head" />
	<p class="hint">{t('admin.offsite.intro')}</p>
	{#if error}<p class="error" role="alert">{error}</p>{/if}
	<p class="ok" role="status">{notice}</p>
	{#if answer && draft}
		<SectionHeading text={t('admin.offsite.status.title')} level={3} />
		<ul class="lines" data-testid="offsite-status">
			{#each statusLines(answer) as line (line)}<li>{line}</li>{/each}
		</ul>
		<div><Button disabled={busy || !!answer.status.running} onclick={runNow}>{t('admin.offsite.run')}</Button></div>
		{#if answer.runs.length > 0}
			<details>
				<summary>{t('admin.offsite.runs.title')}</summary>
				<ul class="lines">
					{#each answer.runs as r (r.id)}<li>{runLine(r)}</li>{/each}
				</ul>
			</details>
		{/if}

		<SectionHeading text={t('admin.offsite.passphrase.title')} level={3} />
		{#if answer.settings.key}
			<p>
				{t('admin.offsite.passphrase.set', {
					id: answer.settings.key.id,
					date: formatDateTime(answer.settings.key.createdAt)
				})}
			</p>
			<p class="hint">{t('admin.offsite.passphrase.change')}</p>
		{:else}
			<p>{t('admin.offsite.passphrase.none')}</p>
		{/if}
		<p class="warn" role="note">{t('admin.offsite.passphrase.warning')}</p>
		<form class="stack" onsubmit={setKey}>
			<Field
				label={t('admin.offsite.passphrase.new')}
				type="password"
				autocomplete="new-password"
				hint={t('admin.offsite.passphrase.hint')}
				bind:value={pass}
			/>
			<Field
				label={t('admin.offsite.passphrase.again')}
				type="password"
				autocomplete="new-password"
				error={passphraseText(passProblem)}
				bind:value={passAgain}
			/>
			<div class="actions">
				<Button type="submit" disabled={busy || pass === '' || passphraseProblem(pass, passAgain) !== ''}>
					{t('admin.offsite.passphrase.save')}
				</Button>
			</div>
		</form>

		<form class="stack" onsubmit={save}>
			<InlineChoice
				label={t('admin.offsite.target.title')}
				value={draft.target}
				onchange={(v) => (draft!.target = v as 's3' | 'webdav' | 'local')}
				options={(['s3', 'webdav', 'local'] as const).map((target) => ({
					value: target,
					label: TARGET_LABELS[target]
				}))}
			/>
			{#if draft.target === 'local'}
				<p class="hint">
					{answer.environment.localDir ? t('admin.offsite.local.on') : t('admin.offsite.local.off')}
				</p>
			{:else}
				{#if !answer.environment.secretAvailable}<p class="warn" role="note">
						{t('admin.offsite.secret.unavailable')}
					</p>{/if}
				{#if draft.target === 's3'}
					<Field
						label={t('admin.offsite.s3.endpoint')}
						name="endpoint"
						type="url"
						placeholder="https://s3.example.com"
						bind:value={draft.s3.endpoint}
						required
					/>
					<Field
						label={t('admin.offsite.s3.region')}
						name="region"
						spellcheck="false"
						autocapitalize="off"
						bind:value={draft.s3.region}
						required
					/>
					<Field
						label={t('admin.offsite.s3.bucket')}
						name="bucket"
						spellcheck="false"
						autocapitalize="off"
						bind:value={draft.s3.bucket}
						required
					/>
					<Field
						label={t('admin.offsite.s3.prefix')}
						name="prefix"
						spellcheck="false"
						autocapitalize="off"
						bind:value={draft.s3.prefix}
					/>
					<SwitchRow
						label={t('admin.offsite.s3.pathStyle')}
						checked={draft.s3.pathStyle}
						onchange={(on) => (draft!.s3.pathStyle = on)}
					/>
					<Field
						label={t('admin.offsite.s3.accessKey')}
						name="accessKeyId"
						autocomplete="off"
						spellcheck="false"
						autocapitalize="off"
						bind:value={draft.s3.accessKeyId}
						required
					/>
				{:else}
					<Field
						label={t('admin.offsite.webdav.url')}
						name="url"
						type="url"
						placeholder="https://cloud.example.org/remote.php/dav/files/you/qinqin/"
						bind:value={draft.webdav.url}
						required
					/>
					<Field
						label={t('admin.offsite.webdav.username')}
						name="username"
						autocomplete="off"
						autocapitalize="off"
						bind:value={draft.webdav.username}
						required
					/>
				{/if}
				{#if answer.settings.secret === 'undecryptable'}<p class="warn" role="note">
						{t('admin.offsite.secret.undecryptable')}
					</p>{/if}
				{#if draft.secretChoice === 'keep' && !secretAgain}
					<Row label={t('admin.offsite.secret.set')} />
					<div>
						<Button variant="plain" onclick={() => (draft!.secretChoice = 'replace')}>
							{t('admin.offsite.secret.replace')}
						</Button>
					</div>
				{:else}
					{#if secretAgain && draft.secretChoice === 'keep'}<p class="hint">
							{t('admin.offsite.secret.again')}
						</p>{/if}
					<Field
						label={draft.target === 's3'
							? t('admin.offsite.s3.secret')
							: t('admin.offsite.webdav.password')}
						type="password"
						name="secret"
						autocomplete="new-password"
						bind:value={draft.secret}
						oninput={() => (draft!.secretChoice = 'replace')}
					/>
					{#if answer.settings.secret === 'set' && !secretAgain}
						<div>
							<Button
								variant="plain"
								onclick={() => ((draft!.secretChoice = 'keep'), (draft!.secret = ''))}
							>
								{t('admin.offsite.secret.keep')}
							</Button>
						</div>
					{/if}
				{/if}
			{/if}

			<div class="group" role="group" aria-label={t('admin.offsite.schedule.title')}>
				<SwitchRow
					label={t('admin.offsite.enabled')}
					checked={draft.enabled}
					onchange={(on) => (draft!.enabled = on)}
				/>
				<InlineChoice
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
				<Stepper
					label={t('admin.offsite.keep')}
					sub={t('admin.offsite.keepHint')}
					bind:value={draft.keep}
					min={1}
					max={KEEP_MAX}
					lessLabel={t('admin.offsite.keepFewer')}
					moreLabel={t('admin.offsite.keepMore')}
				/>
			</div>
			<div class="actions">
				<Button type="submit" disabled={busy}>{t('admin.offsite.save')}</Button>
			</div>
		</form>

		<SectionHeading text={t('admin.offsite.test.title')} level={3} />
		<p class="hint">{t('admin.offsite.test.intro')}</p>
		<form class="stack" onsubmit={restoreTest}>
			<Field
				label={t('admin.offsite.test.passphrase')}
				type="password"
				autocomplete="off"
				bind:value={testPass}
			/>
			<div class="actions">
				<Button type="submit" disabled={busy || testPass === '' || !!answer.status.running}>
					{t('admin.offsite.test.start')}
				</Button>
			</div>
		</form>
		<p class="hint">
			<Msg key="admin.offsite.restoreHelp">{#snippet code(text: string)}<code>{text}</code>{/snippet}</Msg>
		</p>
	{/if}
</section>

<AdminConfirmSheet {confirm} />

<style>
	section {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--space-2);
	}

	.stack {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--space-3);
		max-width: 32rem;
		margin-top: var(--space-2);
	}

	.group {
		display: grid;
		gap: var(--space-2);
	}

	.lines {
		margin: 0;
		padding-left: var(--space-4);
		overflow-wrap: anywhere;
		font-size: var(--font-size-s);
	}

	p {
		margin: 0;
	}

	.hint {
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}

	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
	}

	.error {
		color: var(--readable-bad);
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
