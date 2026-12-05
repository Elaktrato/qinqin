<script lang="ts">
	import { onDestroy, onMount, tick } from 'svelte';
	import { pageTitle } from '#lib/routing/pageTitle.ts';
	import { t } from '#lib/i18n/index.ts';
	import Msg from '#lib/ui/Msg.svelte';
	import { authErrorMessage } from '#lib/api/authErrors.ts';
	import { apiErrorBody } from '#lib/api/client.ts';
	import { getAuthOptions, type AuthOptions } from '#lib/api/account.ts';
	import { emailLoginStart, mfaSendEmail } from '#lib/api/mfa.ts';
	import { firstMethod, otherMethods, usableMethods, type MfaChallenge, type MfaMethod } from '#lib/account/loginFlow.ts';
	import { browserPasskeys, PasskeyCancelled, passkeySecondStep, passkeySignIn } from '#lib/account/passkeyFlow.ts';
	import { conditionalSupported, passkeysSupported } from '#lib/account/webauthn.ts';
	import { codeFailure, otpAttrs, otpComplete, resendText, reconcileOtp } from '#lib/account/otpInput.ts';
	import { Button, Field } from '#lib/ui/index.ts';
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
	let heading: HTMLHeadingElement | undefined = $state();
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
			// Cancelled or aborted: nothing to say; a refusal is said like the button's.
			if (!(err instanceof PasskeyCancelled) && autofill && !autofill.signal.aborted) {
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
		heading?.focus();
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
		void run(async () => settled(await app.auth.completeMfa(mfa!.challenge, method, code)), t('account.verify.checkFailed'));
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
		void run(async () => settled(await app.auth.completeEmailLogin(codeChallenge, code)), t('account.verify.checkFailed'));
	}

	function oninput(event: Event, as: MfaMethod) {
		code = reconcileOtp(event.currentTarget as HTMLInputElement, as, (event as InputEvent).isComposing === true);
	}
</script>

<svelte:head>
	<title>{pageTitle(t('auth.signIn.title'))}</title>
</svelte:head>

<div class="page-body auth">
	<PublicAnnouncements />
	{#if view === 'password'}
		<h1 tabindex="-1" bind:this={heading}>{t('auth.signIn.title')}</h1>

		<form onsubmit={submitPassword}>
			<Field
				label={t('auth.signIn.username')}
				name="username"
				autocomplete={canPasskey ? 'username webauthn' : 'username'}
				bind:value={username}
				required
			/>

			<Field
				label={t('account.field.password')}
				name="password"
				type="password"
				autocomplete="current-password"
				bind:value={password}
				required
			/>

			{#if notice}
				<p class="hint" role="status">{notice}</p>
			{/if}
			{#if error}
				<p class="error" role="alert">{error}</p>
			{/if}

			<Button type="submit" variant="primary" busy={busy}
				>{busy ? t('auth.signIn.signingIn') : t('auth.signIn.submit')}</Button
			>
		</form>

		{#if canPasskey}
			<p class="hint"><Button disabled={busy} onclick={signInWithPasskey}>{t('auth.signIn.passkey')}</Button></p>
		{/if}
		{#if options?.emailCodeLogin}
			<p class="hint"><Button variant="plain" onclick={() => enter('emailStart')}>{t('auth.signIn.emailCodeLink')}</Button></p>
		{/if}
		<ProviderButtons providers={options?.providers} disabled={busy} heading={t('auth.oidc.orSignInWith')} onstart={stopAutofill} />
	{:else if view === 'mfa' && mfa}
		<h1 tabindex="-1" bind:this={heading}>{t('auth.mfa.title')}</h1>
		{#if method === 'passkey'}
			<p>{t('auth.mfa.passkeyIntro')}</p>
			{#if error}
				<p class="error" role="alert">{error}</p>
			{/if}
			<Button variant="primary" busy={busy} onclick={answerWithPasskey}>{t('auth.mfa.passkeySubmit')}</Button>
		{:else}
		<form onsubmit={submitCode}>
			{#if method === 'email'}
				<p>
					<Msg key="auth.mfa.emailedTo" args={{ address: mfa.emailHint ?? t('auth.mfa.yourAddress') }}
						>{#snippet strong(text: string)}<strong>{text}</strong>{/snippet}</Msg
					>
					{sentTo ? '' : t('auth.mfa.sending')}
				</p>
			{:else if method === 'recovery'}
				<p>{t('auth.mfa.recoveryIntro')}</p>
			{:else}
				<p>{t('auth.mfa.appIntro')}</p>
			{/if}
			<label>
				{attrs.label}
				<input
					name="code"
					inputmode={attrs.inputmode}
					autocomplete={attrs.autocomplete}
					maxlength={attrs.maxlength}
					value={code}
					oninput={(e) => oninput(e, method)}
					oncompositionend={(e) => (code = reconcileOtp(e.currentTarget, method, false))}
					required
				/>
			</label>
			{#if error}
				<p class="error" role="alert">{error}</p>
			{/if}
			<Button type="submit" variant="primary" busy={busy} disabled={!otpComplete(code, method)}
				>{busy ? t('auth.mfa.checking') : t('common.action.continue')}</Button
			>
		</form>
		{/if}
		{#if method === 'email'}
			<p class="hint">
				{resendText(resendLeft)}
				<Button variant="plain" disabled={busy || resendLeft > 0} onclick={sendMfaEmail}>{t('account.verify.sendNew')}</Button>
			</p>
		{/if}
		<p class="hint">
			{#each others as other (other)}
				<Button variant="plain" onclick={() => pick(other)}>
					{other === 'recovery'
						? t('auth.mfa.useRecovery')
						: other === 'email'
							? t('auth.mfa.useEmail')
							: other === 'passkey'
								? t('auth.mfa.usePasskey')
								: t('auth.mfa.useApp')}
				</Button>
			{/each}
			<Button variant="plain" onclick={() => backToStart('')}>{t('auth.mfa.backToSignIn')}</Button>
		</p>
		<p class="sr-only" aria-live="polite">{live}</p>
	{:else if view === 'emailStart'}
		<h1 tabindex="-1" bind:this={heading}>{t('auth.emailLogin.title')}</h1>
		<form onsubmit={startEmailLogin}>
			<Field
				label={t('auth.emailLogin.login')}
				name="login"
				autocomplete="username"
				bind:value={emailLogin}
				required
			/>
			{#if error}
				<p class="error" role="alert">{error}</p>
			{/if}
			<Button type="submit" variant="primary" busy={busy}
				>{busy ? t('auth.emailLogin.sending') : t('auth.emailLogin.submit')}</Button
			>
		</form>
		<p class="hint"><Button variant="plain" onclick={() => enter('password')}>{t('auth.mfa.backToSignIn')}</Button></p>
	{:else if view === 'emailCode'}
		<h1 tabindex="-1" bind:this={heading}>{t('auth.emailLogin.codeTitle')}</h1>
		<form onsubmit={submitEmailLogin}>
			<p>{t('auth.emailLogin.sentIntro')}</p>
			<label>
				{t('account.otp.emailCode')}
				<input
					name="code"
					inputmode="numeric"
					autocomplete="one-time-code"
					maxlength="6"
					value={code}
					oninput={(e) => oninput(e, 'email')}
					oncompositionend={(e) => (code = reconcileOtp(e.currentTarget, 'email', false))}
					required
				/>
			</label>
			{#if error}
				<p class="error" role="alert">{error}</p>
			{/if}
			<Button type="submit" variant="primary" busy={busy} disabled={!otpComplete(code, 'email')}
				>{busy ? t('auth.mfa.checking') : t('auth.signIn.submit')}</Button
			>
		</form>
		<p class="hint">
			{resendText(resendLeft)}
			<Button variant="plain" disabled={busy || resendLeft > 0} onclick={() => startEmailLogin()}>{t('account.verify.sendNew')}</Button>
		</p>
		<p class="hint"><Button variant="plain" onclick={() => backToStart('')}>{t('auth.mfa.backToSignIn')}</Button></p>
		<p class="sr-only" aria-live="polite">{live}</p>
	{/if}

	{#if view === 'password' && options}
		{#if options.registration === 'open'}
			<p class="hint">
				<Msg key="auth.signIn.noAccount">{#snippet link(text: string)}<a href="/register">{text}</a>{/snippet}</Msg>
			</p>
		{:else if options.registration === 'invite'}
			<p class="hint">{t('auth.signIn.invite')}</p>
		{/if}
		{#if options.passwordReset}
			<p class="hint"><a href="/reset">{t('auth.signIn.forgot')}</a></p>
		{:else}
			<p class="hint">{t('auth.signIn.forgotAsk')}</p>
		{/if}
	{/if}
</div>
