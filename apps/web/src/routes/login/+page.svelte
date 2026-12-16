<script lang="ts">
	import { onDestroy, onMount, tick } from 'svelte';
	import { pageTitle } from '#lib/routing/pageTitle.ts';
	import { t } from '#lib/i18n/index.ts';
	import Msg from '#lib/ui/Msg.svelte';
	import { authErrorMessage } from '#lib/api/authErrors.ts';
	import { apiErrorBody } from '#lib/api/client.ts';
	import { getAuthOptions, type AuthOptions } from '#lib/api/account.ts';
	import { emailLoginStart, mfaSendEmail } from '#lib/api/mfa.ts';
	import {
		firstMethod,
		otherMethods,
		usableMethods,
		type MfaChallenge,
		type MfaMethod
	} from '#lib/account/loginFlow.ts';
	import { browserPasskeys, PasskeyCancelled, passkeySecondStep, passkeySignIn } from '#lib/account/passkeyFlow.ts';
	import { conditionalSupported, passkeysSupported } from '#lib/account/webauthn.ts';
	import { codeFailure, otpAttrs, otpComplete, resendText, reconcileOtp } from '#lib/account/otpInput.ts';
	import { Button, Field, OtpField, PasswordField, Row, SectionHeading } from '#lib/ui/index.ts';
	import AuthScreen from '#lib/account/AuthScreen.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import { canChangeServer, changeServer } from '#lib/native/index.ts';
	import { serverHost, serverOrigin } from '#lib/api/origin.ts';
	import type { SignInResult } from '#lib/auth/auth.svelte.ts';
	import { useApp } from '#lib/context/context.ts';
	import ProviderButtons from '#lib/account/ProviderButtons.svelte';
	import { completeProvider } from '#lib/api/oidc.ts';
	import type { LoginBody } from '#lib/api/mfa.ts';
	import { finishProviderFlow, flowStorage } from '#lib/account/oidcFlow.ts';
	import PublicAnnouncements from '#lib/announcements/PublicAnnouncements.svelte';
	const app = useApp();

	type View = 'password' | 'mfa' | 'emailStart' | 'emailCode';

	let username = $state('');
	let password = $state('');
	let error = $state('');
	let notice = $state('');
	let busy = $state(false);
	let options = $state<AuthOptions | null>(null);

	let view = $state<View>('password');
	let mfa = $state<MfaChallenge | null>(null);
	let method = $state<MfaMethod>('totp');
	let code = $state('');
	// The emailed code's challenge (sign-in code) and the resend countdown.
	let codeChallenge = $state('');
	let emailLogin = $state('');
	let sentTo = $state('');
	let resendLeft = $state(0);
	let live = $state('');
	let screenRef: AuthScreen | undefined = $state();
	// The Android shell has a server to change (the Login board's server line); a browser is on its server.
	// The server's address: the page's own, or the server a bundled web app reaches (#456, lib/api/origin.ts).
	const shellServer = typeof window !== 'undefined' && canChangeServer() ? serverHost() : '';
	const secure = typeof window !== 'undefined' && serverOrigin().startsWith('https:');
	let timer: ReturnType<typeof setInterval> | undefined;

	const attrs = $derived(otpAttrs(method));
	// Passkeys (#156): the server offers them and this browser can run them
	// (the Android shell's WebView cannot yet, so it never sees the button).
	const browserCan = typeof window !== 'undefined' && passkeysSupported(window);
	const canPasskey = $derived(options?.passkeys === true && browserCan);
	const methods = $derived(mfa ? usableMethods(mfa.methods, browserCan) : []);
	const others = $derived(mfa ? otherMethods(methods, method) : []);
	// The browser's passkey autofill in the username field, while it waits.
	let autofill: AbortController | null = null;

	onMount(() => {
		// Back from a sign-in provider: finish that, without the passkey
		// autofill (its own failure must not cover the provider's answer).
		const returning = location.hash.includes('oidc');
		void finishProvider();
		// The links below follow the instance's switches; without them the page
		// still signs in.
		getAuthOptions().then(
			(o) => {
				options = o;
				if (!returning) void startAutofill();
			},
			() => undefined
		);
	});
	onDestroy(() => {
		clearInterval(timer);
		autofill?.abort();
	});

	/** Offers the account's passkeys in the username field's autofill (conditional UI), where the browser can. */
	async function startAutofill() {
		const deps = browserPasskeys(window);
		if (!canPasskey || !deps || autofill || !(await conditionalSupported(window))) return;
		autofill = new AbortController();
		try {
			const body = await passkeySignIn(deps, { conditional: true, signal: autofill.signal });
			await settled(await app.auth.completeLogin(body));
		} catch (err) {
			// Cancelled or aborted: nothing to say; a refusal is said like the button's. A browser that announces
			// conditional UI but has no authenticator for it (NotSupportedError, as headless Chromium) is quiet too:
			// nobody asked for a passkey, and the button still says what is wrong when they do.
			const unsupported = err instanceof DOMException && err.name === 'NotSupportedError';
			if (!(err instanceof PasskeyCancelled) && !unsupported && autofill && !autofill.signal.aborted) {
				error = authErrorMessage(err, t('auth.signIn.passkeyFailed'));
			}
		} finally {
			autofill = null;
		}
	}

	/** Back from a sign-in provider (#337): #oidc=<handoff> finishes like a password sign-in. */
	async function finishProvider() {
		const hash = location.hash;
		if (!hash.includes('oidc')) return;
		history.replaceState(history.state, '', location.pathname + location.search);
		await run(async () => {
			const out = await finishProviderFlow(hash, flowStorage(), (h, b) => completeProvider(h, b, false));
			if (!out) return;
			if (out.kind === 'error') {
				error = t(out.key);
				return;
			}
			await settled(await app.auth.completeLogin(out.result as LoginBody));
		}, t('auth.oidc.failed'));
	}

	function stopAutofill() {
		autofill?.abort();
		autofill = null;
	}

	function signInWithPasskey() {
		const deps = browserPasskeys(window);
		if (!deps) return;
		stopAutofill();
		notice = '';
		void run(async () => {
			try {
				await settled(await app.auth.completeLogin(await passkeySignIn(deps)));
			} catch (err) {
				if (err instanceof PasskeyCancelled) {
					error = t('account.passkeys.cancelled');
					return;
				}
				throw err;
			}
		}, t('auth.signIn.passkeyFailed'));
	}

	function answerWithPasskey() {
		const deps = browserPasskeys(window);
		if (!deps || !mfa) return;
		void run(async () => {
			try {
				await settled(await app.auth.completeLogin(await passkeySecondStep(deps, mfa!.challenge)));
			} catch (err) {
				if (err instanceof PasskeyCancelled) {
					error = t('account.passkeys.cancelled');
					return;
				}
				throw err;
			}
		}, t('auth.signIn.passkeyFailed'));
	}

	function startCountdown(seconds: number) {
		clearInterval(timer);
		resendLeft = seconds;
		timer = setInterval(() => {
			resendLeft = Math.max(0, resendLeft - 1);
			if (resendLeft === 0) {
				clearInterval(timer);
				live = t('auth.mfa.canRequestNow');
			}
		}, 1000);
	}

	async function enter(next: View) {
		view = next;
		error = '';
		code = '';
		await tick();
		await screenRef?.focusTitle();
	}

	async function settled(result: SignInResult) {
		if (result.kind === 'mfa') {
			stopAutofill();
			mfa = result.mfa;
			method = firstMethod(usableMethods(result.mfa.methods, browserCan));
			notice = '';
			await enter('mfa');
		}
		// A session: the layout guard moves it off this page.
	}

	async function backToStart(text: string) {
		clearInterval(timer);
		mfa = null;
		codeChallenge = '';
		await enter('password');
		notice = text;
		void startAutofill();
	}

	async function run(fn: () => Promise<void>, fallback: string) {
		if (busy) return;
		error = '';
		busy = true;
		try {
			await fn();
		} catch (err) {
			const failure = codeFailure(apiErrorBody(err), authErrorMessage(err, fallback));
			if (failure.restart) await backToStart(failure.text);
			else error = view === 'password' || view === 'emailStart' ? authErrorMessage(err, fallback) : failure.text;
		} finally {
			busy = false;
		}
	}

	function submitPassword(event: SubmitEvent) {
		event.preventDefault();
		notice = '';
		void run(async () => settled(await app.auth.signIn(username.trim(), password)), t('auth.signIn.failed'));
	}

	function submitCode(event: SubmitEvent) {
		event.preventDefault();
		if (!mfa || !otpComplete(code, method)) return;
		void run(
			async () => settled(await app.auth.completeMfa(mfa!.challenge, method, code)),
			t('account.verify.checkFailed')
		);
	}

	function pick(next: MfaMethod) {
		method = next;
		code = '';
		error = '';
		if (next === 'email' && mfa && resendLeft === 0) void sendMfaEmail();
	}

	async function sendMfaEmail() {
		if (!mfa) return;
		await run(async () => {
			const res = await mfaSendEmail(mfa!.challenge);
			sentTo = mfa!.emailHint ?? t('auth.mfa.yourEmail');
			live = t('account.verify.codeSent', { address: sentTo });
			startCountdown(res.resendAfter);
		}, t('auth.mfa.sendFailed'));
	}

	function startEmailLogin(event?: SubmitEvent) {
		event?.preventDefault();
		void run(async () => {
			const started = await emailLoginStart(emailLogin.trim());
			codeChallenge = started.challenge;
			sentTo = t('auth.emailLogin.sentTo');
			live = t('auth.emailLogin.requested');
			startCountdown(started.resendAfter);
			await enter('emailCode');
		}, t('auth.emailLogin.sendFailed'));
	}

	function submitEmailLogin(event: SubmitEvent) {
		event.preventDefault();
		if (!otpComplete(code, 'email')) return;
		void run(
			async () => settled(await app.auth.completeEmailLogin(codeChallenge, code)),
			t('account.verify.checkFailed')
		);
	}

	const cleanFor = (as: MfaMethod) => (input: HTMLInputElement, composing: boolean) =>
		reconcileOtp(input, as, composing);

	function otherLabel(other: MfaMethod): string {
		if (other === 'recovery') return t('auth.mfa.useRecovery');
		if (other === 'email') return t('auth.mfa.useEmail');
		if (other === 'passkey') return t('auth.mfa.usePasskey');
		return t('auth.mfa.useApp');
	}

	function otherSub(other: MfaMethod): string | undefined {
		if (other === 'passkey') return t('auth.mfa.passkeySub');
		if (other === 'email' && mfa?.emailHint) return t('auth.mfa.emailSub', { address: mfa.emailHint });
		return undefined;
	}
</script>

<svelte:head>
	<title>{pageTitle(t('auth.signIn.title'))}</title>
</svelte:head>

{#if view === 'password'}
	<AuthScreen bind:this={screenRef} title={t('auth.signIn.title')} logo>
		{#snippet under()}
			{#if shellServer}
				<p class="server">
					{#if secure}<Icon name="lock" size="s" />{/if}<span>{shellServer}</span><span aria-hidden="true">
						·
					</span>
					<Button
						variant="plain"
						onclick={() => void changeServer()}
						aria-label={t('nav.account.changeServer')}
					>
						{t('auth.signIn.changeServer')}
					</Button>
				</p>
			{/if}
		{/snippet}
		<PublicAnnouncements />
		<form onsubmit={submitPassword}>
			<Field
				label={t('auth.signIn.username')}
				name="username"
				autocomplete={canPasskey ? 'username webauthn' : 'username'}
				autocapitalize="off"
				spellcheck="false"
				bind:value={username}
				required
			/>
			<div class="password">
				<PasswordField
					label={t('account.field.password')}
					name="password"
					autocomplete="current-password"
					bind:value={password}
					required
				/>
				{#if options?.passwordReset}
					<a class="forgot" href="/reset">{t('auth.signIn.forgot')}</a>
				{/if}
			</div>

			{#if notice}
				<p class="hint" role="status">{notice}</p>
			{/if}
			{#if error}
				<p class="error" role="alert">{error}</p>
			{/if}

			<Button type="submit" variant="primary" wide {busy}>
				{busy ? t('auth.signIn.signingIn') : t('auth.signIn.submit')}
			</Button>
		</form>

		{#if options?.emailCodeLogin || canPasskey}
			<div class="ways">
				{#if options?.emailCodeLogin}
					<Button variant="plain" onclick={() => enter('emailStart')}>
						{t('auth.signIn.emailCodeLink')}
					</Button>
				{/if}
				{#if canPasskey}
					<Button variant="plain" disabled={busy} onclick={signInWithPasskey}>
						{t('auth.signIn.passkey')}
					</Button>
				{/if}
			</div>
		{/if}
		{#if options && !options.passwordReset}
			<p class="hint">{t('auth.signIn.forgotAsk')}</p>
		{/if}
		<ProviderButtons
			providers={options?.providers}
			disabled={busy}
			heading={t('auth.oidc.orSignInWith')}
			onstart={stopAutofill}
		/>

		{#snippet footer()}
			{#if options?.registration === 'open' || options?.registration === 'approval'}
				<p>
					<Msg key="auth.signIn.noAccount">
						{#snippet link(text: string)}<a href="/register">{text}</a>{/snippet}
					</Msg>
				</p>
			{:else if options?.registration === 'invite'}
				<p>{t('auth.signIn.invite')}</p>
			{/if}
		{/snippet}
	</AuthScreen>
{:else if view === 'mfa' && mfa}
	<AuthScreen
		bind:this={screenRef}
		title={t('auth.mfa.title')}
		sub={method === 'passkey'
			? t('auth.mfa.passkeyIntro')
			: method === 'recovery'
				? t('auth.mfa.recoveryIntro')
				: method === 'email'
					? undefined
					: t('auth.mfa.appIntro')}
		back={{ onclick: () => backToStart(''), label: t('auth.mfa.backToSignIn') }}
	>
		{#if method === 'passkey'}
			{#if error}
				<p class="error" role="alert">{error}</p>
			{/if}
			<Button variant="primary" wide {busy} onclick={answerWithPasskey}>{t('auth.mfa.passkeySubmit')}</Button>
		{:else}
			<form onsubmit={submitCode}>
				{#if method === 'email'}
					<p class="intro">
						<Msg key="auth.mfa.emailedTo" args={{ address: mfa.emailHint ?? t('auth.mfa.yourAddress') }}>
							{#snippet strong(text: string)}<strong>{text}</strong>{/snippet}
						</Msg>
						{sentTo ? '' : t('auth.mfa.sending')}
					</p>
				{/if}
				{#if method === 'recovery'}
					<Field
						label={attrs.label}
						name="code"
						inputmode={attrs.inputmode}
						autocomplete={attrs.autocomplete}
						maxlength={attrs.maxlength}
						autocapitalize="characters"
						spellcheck="false"
						value={code}
						oninput={(e) =>
							(code = reconcileOtp(
								e.currentTarget as HTMLInputElement,
								'recovery',
								(e as unknown as InputEvent).isComposing === true
							))}
						oncompositionend={(e) =>
							(code = reconcileOtp(e.currentTarget as HTMLInputElement, 'recovery', false))}
						required
					/>
				{:else}
					<OtpField label={attrs.label} name="code" bind:value={code} clean={cleanFor(method)} required />
				{/if}
				{#if error}
					<p class="error" role="alert">{error}</p>
				{/if}
				<Button type="submit" variant="primary" wide {busy} disabled={!otpComplete(code, method)}>
					{busy ? t('auth.mfa.checking') : t('common.action.continue')}
				</Button>
			</form>
		{/if}
		{#if method === 'email'}
			<p class="resend">
				<span class="hint">{resendText(resendLeft)}</span>
				<Button variant="plain" disabled={busy || resendLeft > 0} onclick={sendMfaEmail}>
					{t('account.verify.sendNew')}
				</Button>
			</p>
		{/if}
		{#if others.length > 0}
			<section aria-labelledby="other-ways">
				<SectionHeading id="other-ways" text={t('auth.mfa.otherWays')} />
				{#each others as other (other)}
					<Row label={otherLabel(other)} sub={otherSub(other)} onclick={() => pick(other)} />
				{/each}
			</section>
		{/if}
		<p class="sr-only" aria-live="polite">{live}</p>
	</AuthScreen>
{:else if view === 'emailStart'}
	<AuthScreen
		bind:this={screenRef}
		title={t('auth.emailLogin.title')}
		back={{ onclick: () => enter('password'), label: t('auth.mfa.backToSignIn') }}
	>
		<form onsubmit={startEmailLogin}>
			<Field
				label={t('auth.emailLogin.login')}
				name="login"
				autocomplete="username"
				autocapitalize="off"
				spellcheck="false"
				bind:value={emailLogin}
				required
			/>
			{#if error}
				<p class="error" role="alert">{error}</p>
			{/if}
			<Button type="submit" variant="primary" wide {busy}>
				{busy ? t('auth.emailLogin.sending') : t('auth.emailLogin.submit')}
			</Button>
		</form>
	</AuthScreen>
{:else if view === 'emailCode'}
	<AuthScreen
		bind:this={screenRef}
		title={t('auth.emailLogin.codeTitle')}
		sub={t('auth.emailLogin.sentIntro')}
		back={{ onclick: () => backToStart(''), label: t('auth.mfa.backToSignIn') }}
	>
		<form onsubmit={submitEmailLogin}>
			<OtpField
				label={t('account.otp.emailCode')}
				name="code"
				bind:value={code}
				clean={cleanFor('email')}
				required
			/>
			{#if error}
				<p class="error" role="alert">{error}</p>
			{/if}
			<Button type="submit" variant="primary" wide {busy} disabled={!otpComplete(code, 'email')}>
				{busy ? t('auth.mfa.checking') : t('auth.signIn.submit')}
			</Button>
		</form>
		<div class="quiet">
			<span class="hint">{resendText(resendLeft)}</span>
			<Button variant="plain" disabled={busy || resendLeft > 0} onclick={() => startEmailLogin()}>
				{t('account.verify.sendNew')}
			</Button>
			<Button variant="plain" tone="muted" onclick={() => backToStart('')}>
				{t('auth.emailLogin.usePassword')}
			</Button>
		</div>
		<p class="sr-only" aria-live="polite">{live}</p>
	</AuthScreen>
{/if}

<style>
	.server {
		display: flex;
		align-items: center;
		justify-content: center;
		gap: var(--space-1);
		margin: 0;
		font-size: var(--font-size-s);
		color: var(--readable-muted);
	}
	.password {
		display: grid;
		gap: var(--space-2);
	}
	.forgot {
		justify-self: end;
		display: inline-flex;
		align-items: center;
		min-height: var(--hit);
		font-size: var(--font-size-s);
		font-weight: var(--weight-bold);
		color: var(--accent);
		text-decoration: none;
	}
	.forgot:hover {
		text-decoration: underline;
	}
	.ways {
		display: flex;
		flex-wrap: wrap;
		justify-content: space-between;
		gap: var(--space-2);
	}
	.resend,
	.quiet {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: var(--space-1);
		text-align: center;
	}
	.intro {
		color: var(--readable-muted);
	}
</style>
