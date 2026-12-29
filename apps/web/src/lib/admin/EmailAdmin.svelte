<script lang="ts">
	// Server admin → Email (#59; AdminEmail board, #367): the mail server — host, port, security (an inline choice),
	// user name, password (kept, replaced or removed; never shown), sender, the site address — with Save, "Send a
	// test", and "Remove email setup" as red text at the end. Saving and removing re-authenticate the administrator
	// through the confirm sheet (every sign-in mail goes through these settings; admin-reauth.json); the linked-account
	// way is not offered while the form holds a mail password.
	//
	// API: <EmailAdmin />
	import { onMount } from 'svelte';
	import { ApiError, apiErrorBody } from '#lib/api/client.ts';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Button, Field, InlineChoice, Row, SectionHeading } from '#lib/ui/index.ts';
	import { deleteSmtp, getSmtp, putSmtp, testSmtp, type SmtpSettings } from '#lib/api/adminSettings.ts';
	import { useApp } from '#lib/context/context.ts';
	import AdminConfirmSheet from './AdminConfirmSheet.svelte';
	import { ActionFailed, AdminConfirm, type AdminAction } from './adminConfirm.svelte.ts';
	import { adminSectionHref } from './sections';
	import {
		plainWarning,
		draftFrom,
		passwordNote,
		payloadFrom,
		portForMode,
		testFailure,
		type SmtpDraft,
		type TlsMode
	} from './smtpForm';

	const app = useApp();
	const confirm = new AdminConfirm({ here: () => adminSectionHref('email'), mfa: () => app.auth.user?.mfa });

	let saved = $state<SmtpSettings | null>(null);
	let draft = $state<SmtpDraft | null>(null);
	let error = $state('');
	let status = $state('');
	let busy = $state(false);
	let testTo = $state('');

	onMount(async () => {
		try {
			saved = await getSmtp();
			draft = draftFrom(saved);
			confirm.resume(removeAction);
		} catch (err) {
			error = errorText(err, t('admin.email.error.load'));
		}
	});

	function changeMode(next: string) {
		if (!draft) return;
		draft.port = portForMode(draft.port, draft.tls, next as TlsMode);
		draft.tls = next as TlsMode;
	}

	// Each required field says so under itself (the designer review: Save did nothing while the site address, which
	// showed an example as a grey placeholder, was empty, and errors showed only at the top of the page).
	let missing = $state<Record<string, boolean>>({});
	function check(): boolean {
		if (!draft) return false;
		missing = {
			publicUrl: draft.publicUrl.trim() === '',
			host: draft.host.trim() === '',
			from: draft.fromAddress.trim() === ''
		};
		const first = Object.keys(missing).find((k) => missing[k]);
		if (first) document.querySelector<HTMLInputElement>(`form.stack [name="${first}"]`)?.focus();
		return first === undefined;
	}

	function save(event: SubmitEvent): void {
		event.preventDefault();
		if (!draft) return;
		status = error = '';
		if (!check()) return;
		confirm.ask({
			id: 'save',
			title: t('admin.email.saveTitle'),
			text: t('admin.email.saveText'),
			confirmLabel: t('admin.email.save'),
			reauth: true,
			staysOnPage: true,
			failed: t('admin.email.error.save'),
			run: async (proof) => {
				try {
					saved = await putSmtp({ ...payloadFrom(draft!), ...(proof ?? { currentPassword: '' }) });
				} catch (err) {
					// The own proof was sent, so this is about the mail account: a user name needs a password.
					if (apiErrorBody(err)?.error === 'password_required' && proof)
						throw new ActionFailed(t('admin.email.error.usernameNeedsPassword'));
					throw err;
				}
				draft = draftFrom(saved);
				status = t('admin.email.saved');
			}
		});
	}

	/** Removing the mail settings ("remove"), also for the way back from a linked-account sign-in. */
	function removeAction(id: string): AdminAction | null {
		if (id !== 'remove') return null;
		return {
			id,
			title: t('admin.email.remove.title'),
			text: t('admin.email.remove.text'),
			confirmLabel: t('admin.email.remove.yes'),
			reauth: true,
			failed: t('admin.email.error.remove'),
			run: async (proof) => {
				await deleteSmtp(proof ?? { currentPassword: '' });
				saved = await getSmtp();
				draft = draftFrom(saved);
				status = t('admin.email.removed');
			}
		};
	}

	async function sendTest(): Promise<void> {
		if (busy || !draft) return;
		busy = true;
		error = status = '';
		try {
			await testSmtp({ ...(testTo.trim() ? { to: testTo.trim() } : {}), draft: payloadFrom(draft) });
			status = t('admin.email.testSent');
		} catch (err) {
			if (apiErrorBody(err)?.error === 'smtp_test_failed') {
				const raw = err instanceof ApiError ? (err.body ?? {}) : {};
				error = testFailure(
					typeof raw.category === 'string' ? raw.category : '',
					typeof raw.smtpCode === 'number' ? raw.smtpCode : undefined
				);
			} else {
				error = errorText(err, t('admin.email.error.test'));
			}
		} finally {
			busy = false;
		}
	}
</script>

<p class="hint">{t('admin.email.intro')}</p>
{#if error}<p class="error" role="alert">{error}</p>{/if}
<p class="ok" role="status">{status}</p>
{#if saved && draft && typeof draft.port === 'number'}
	{#if saved.secret !== 'ok'}
		<p class="hint">{t('admin.email.secretState', { state: String(saved.secret) })}</p>
	{/if}
	{#if (saved.usersDependOnMail ?? 0) > 0 && (!saved.configured || saved.password === 'undecryptable')}
		<p class="error" role="alert">{t('admin.email.dependents', { count: saved.usersDependOnMail ?? 0 })}</p>
	{/if}
	<form onsubmit={save} class="stack" novalidate>
		<!-- This site's address first: mails, passkeys and sign-in links all need it. -->
		<Field
			label={t('admin.email.siteAddress')}
			hint={t('admin.email.siteAddressHint')}
			error={missing.publicUrl ? t('admin.email.error.required') : undefined}
			name="publicUrl"
			type="url"
			bind:value={draft.publicUrl}
			required
		/>
		<Field
			label={t('admin.email.server')}
			error={missing.host ? t('admin.email.error.required') : undefined}
			name="host"
			bind:value={draft.host}
			required
			autocapitalize="off"
			spellcheck="false"
		/>
		<Field
			label={t('admin.email.port')}
			name="port"
			type="number"
			inputmode="numeric"
			min={1}
			max={65535}
			value={String(draft!.port)}
			oninput={(event) => (draft!.port = Number(event.currentTarget.value))}
			required
		/>
		<InlineChoice
			label={t('admin.email.security')}
			value={draft.tls}
			onchange={changeMode}
			options={[
				{ value: 'starttls', label: t('admin.email.security.starttls') },
				{ value: 'tls', label: t('admin.email.security.tls') },
				{ value: 'none', label: t('admin.email.security.none') }
			]}
		/>
		{#if draft.tls === 'none'}<p class="warn" role="note">{plainWarning()}</p>{/if}
		<Field
			label={t('admin.email.username')}
			name="username"
			autocomplete="off"
			autocapitalize="off"
			spellcheck="false"
			bind:value={draft.username}
		/>
		{#if saved.password !== 'none' && draft.passwordChoice === 'keep'}
			<Row label={t('admin.email.password')} sub={passwordNote(saved.password)} />
			<div class="inline">
				<Button variant="plain" onclick={() => (draft!.passwordChoice = 'replace')}>
					{t('admin.email.password.replace')}
				</Button>
				<Button
					variant="plain"
					tone="danger"
					onclick={() => ((draft!.passwordChoice = 'remove'), (draft!.password = ''))}
				>
					{t('admin.email.password.remove')}
				</Button>
			</div>
		{:else if draft.passwordChoice === 'remove'}
			<Row label={t('admin.email.password')} sub={t('admin.email.password.willRemove')} />
			<div class="inline">
				<Button variant="plain" onclick={() => (draft!.passwordChoice = 'keep')}>
					{t('admin.email.password.keep')}
				</Button>
			</div>
		{:else}
			<Field
				label={t('admin.email.password.new')}
				hint={passwordNote(saved.password)}
				type="password"
				name="password"
				autocomplete="new-password"
				bind:value={draft.password}
				oninput={() => (draft!.passwordChoice = 'replace')}
			/>
		{/if}
		<Field
			label={t('admin.email.senderAddress')}
			error={missing.from ? t('admin.email.error.required') : undefined}
			name="from"
			type="email"
			bind:value={draft.fromAddress}
			required
		/>
		<Field label={t('admin.email.senderName')} name="fromName" bind:value={draft.fromName} />
		<Button type="submit" variant="primary" wide disabled={busy}>{t('admin.email.save')}</Button>
	</form>

	<section aria-labelledby="email-test">
		<SectionHeading text={t('admin.email.test.title')} id="email-test" />
		<Field
			label={t('admin.email.test.to')}
			hint={saved.configured ? undefined : t('admin.email.test.saveFirst')}
			name="to"
			type="email"
			bind:value={testTo}
		/>
		<div>
			<Button disabled={busy || !saved.configured} {busy} onclick={sendTest}>{t('admin.email.test.send')}</Button>
		</div>
	</section>

	{#if saved.configured}
		<div class="end">
			<Button
				variant="plain"
				tone="danger"
				onclick={() => {
					const a = removeAction('remove');
					if (a) confirm.ask(a);
				}}
			>
				{t('admin.email.remove.open')}
			</Button>
		</div>
	{/if}
{/if}

<AdminConfirmSheet {confirm} />

<style>
	.stack,
	section {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--space-3);
		max-width: 32rem;
	}
	section {
		margin-top: var(--space-5);
		gap: var(--space-2);
	}
	.inline {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-1);
	}
	.end {
		display: flex;
		justify-content: flex-end;
		margin-top: var(--space-5);
	}
	p {
		margin: 0;
	}
	.hint {
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
	.ok:empty {
		display: none;
	}
	.warn,
	.error {
		color: var(--readable-bad);
	}
</style>
