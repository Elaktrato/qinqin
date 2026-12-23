// The admin screens' confirm sheet (#367; AdminConfirm board, design §12): every destructive account action opens the
// library ConfirmSheet; the ones the server re-authenticates (docs/contracts/auth/admin-reauth.json) offer the ways
// this administrator has — their password (+ code), a passkey (#156) or a fresh sign-in at their linked account
// (#337, contract 146) — and say that the action is noted in the activity log. A linked-account sign-in leaves the
// page; the account page brings the confirmation back (providerReturn.ts) and `resume` reopens the same sheet.
//
// Use: const confirm = new AdminConfirm({ here, mfa }); confirm.ask({ id, title, text, confirmLabel, reauth, run });
//      <ConfirmSheet bind:this={confirm.sheet} bind:open={confirm.open} … /> (AdminConfirmSheet.svelte wires it).
import { errorText } from '#lib/api/apiErrors.ts';
import { apiErrorBody } from '#lib/api/client.ts';
import { listLinkedAccounts, startProviderConfirm, type LinkedAccounts } from '#lib/api/oidc.ts';
import { flowStorage, goToProvider } from '#lib/account/oidcFlow.ts';
import { browserPasskeys } from '#lib/account/passkeyFlow.ts';
import {
	ADMIN_ROUTE,
	adminReauthBody,
	passkeyConfirmer,
	reauthOffer,
	type ReauthPerson
} from '#lib/account/reauthOffer.ts';
import { t } from '#lib/i18n/index.ts';
import { isShell } from '#lib/native/shell.ts';
import type { ReauthOffer, ReauthProof } from '#lib/ui/reauth.ts';
import { reauthError, type Reauth } from './reauth';
import { takeAdminConfirmation } from './providerReturn';

/** The ways this administrator can confirm: the linked accounts whose provider is enabled, the two-step state. */
export function adminPerson(linked: LinkedAccounts | null, mfa: ReauthPerson['mfa']): ReauthPerson {
	if (!linked) return { hasPassword: true, mfa, linked: [] };
	const on = new Set(linked.providers.map((p) => p.slug));
	return {
		hasPassword: linked.hasPassword,
		mfa,
		linked: linked.links.filter((l) => on.has(l.slug)).map((l) => ({ slug: l.slug, name: l.name }))
	};
}

const REAUTH_CODES: Record<string, 'password' | 'code' | null> = {
	wrong_password: 'password',
	password_required: 'password',
	code_invalid: 'code',
	confirmation_invalid: null,
	rate_limited: null,
	busy: null
};

/** A refused confirmation: its sentence (never the server's words) and the field to fix; else not one. */
export function confirmRefusal(err: unknown): { reauth: boolean; text: string; focus: 'password' | 'code' | null } {
	const code = apiErrorBody(err)?.error;
	if (code && Object.hasOwn(REAUTH_CODES, code))
		return { reauth: true, text: reauthError(code), focus: REAUTH_CODES[code] };
	return { reauth: false, text: '', focus: null };
}

/** Thrown by an action's `run` to show its own sentence under the fields (never the server's words). */
export class ActionFailed extends Error {
	/** The sentence to show: a catalogue text the action chose. */
	readonly sentence: string;
	constructor(sentence: string) {
		super('action failed');
		this.sentence = sentence;
	}
}

export interface AdminAction {
	/** Names the action for the way back from a linked-account sign-in. */
	id: string;
	title: string;
	text?: string;
	confirmLabel: string;
	/** The server re-authenticates it: the sheet asks for a proof; else a plain confirmation. */
	reauth: boolean;
	/** Runs the action with the proof (null for a plain confirmation); throws the server's refusal. */
	run: (proof: Reauth | null) => Promise<void>;
	/** The line under the fields when the action fails for another reason than the proof. */
	failed: string;
	/** Called when the person closes the sheet without confirming (Cancel, Escape, a drag down). */
	oncancel?: () => void;
	/**
	 * The action needs what is on the page: a secret typed there (a client secret, a mail password, a backup key) or
	 * a state that does not survive leaving it (a dry run). The linked-account way, which leaves the page and comes
	 * back, is not offered — the secret would have to wait in the tab.
	 */
	staysOnPage?: boolean;
}

interface SheetRef {
	focusField(which: 'password' | 'code'): Promise<void>;
}

/**
 * The admin confirm sheet (#367): confirms a destructive action, with re-authentication when the server asks for it.
 */
export class AdminConfirm {
	open = $state(false);
	action = $state<AdminAction | null>(null);
	busy = $state(false);
	error = $state('');
	providerConfirmed = $state<{ name: string; confirmation: string } | null>(null);
	person = $state<ReauthPerson>({ hasPassword: true, linked: [] });
	sheet: SheetRef | null = null;

	readonly confirmPasskey: (() => Promise<string | null>) | undefined;
	readonly #here: () => string;
	readonly #inShell: boolean;
	readonly #passkeys: boolean;

	constructor(opts: { here: () => string; mfa: () => ReauthPerson['mfa'] }) {
		this.#here = opts.here;
		this.#inShell = isShell();
		this.#passkeys = typeof window !== 'undefined' && browserPasskeys(window) !== null;
		this.confirmPasskey = this.#passkeys ? passkeyConfirmer(window) : undefined;
		this.person = adminPerson(null, opts.mfa());
		void listLinkedAccounts().then(
			(linked) => (this.person = adminPerson(linked, opts.mfa())),
			() => undefined
		);
	}

	get offer(): ReauthOffer | null {
		if (!this.action?.reauth) return null;
		const person = this.action.staysOnPage ? { ...this.person, linked: [] } : this.person;
		return reauthOffer(person, ADMIN_ROUTE, { passkeysSupported: this.#passkeys, inShell: this.#inShell });
	}

	ask(action: AdminAction): void {
		this.action = action;
		this.error = '';
		this.providerConfirmed = null;
		this.open = true;
	}

	cancel(): void {
		this.open = false;
		this.providerConfirmed = null;
		this.action?.oncancel?.();
	}

	async confirm(proof: ReauthProof | null): Promise<boolean> {
		const action = this.action;
		if (!action || this.busy) return false;
		this.busy = true;
		this.error = '';
		try {
			await action.run(proof ? adminReauthBody(proof) : null);
			this.open = false;
			this.providerConfirmed = null;
			return true;
		} catch (err) {
			const refused = confirmRefusal(err);
			this.error =
				err instanceof ActionFailed
					? err.sentence
					: refused.reauth
						? refused.text
						: errorText(err, action.failed);
			if (proof?.kind === 'provider') this.providerConfirmed = null; // spent by the attempt
			if (refused.focus) void this.sheet?.focusField(refused.focus);
			return false;
		} finally {
			this.busy = false;
		}
	}

	/** Leaves for the linked account; the account page brings the confirmation back to this page. */
	async provider(slug: string): Promise<void> {
		const action = this.action;
		if (!action) return;
		const name = this.person.linked.find((l) => l.slug === slug)?.name ?? slug;
		try {
			await goToProvider(
				() => startProviderConfirm(slug),
				{ kind: 'confirm', then: 'admin', back: this.#here(), action: action.id, provider: name },
				{
					storage: flowStorage(),
					assign: (url) => location.assign(url)
				}
			);
		} catch (err) {
			this.error = errorText(err, t('account.linked.failed'));
		}
	}

	/** After the way back: reopens the sheet of `actions[id]`, confirmed. */
	resume(actions: (id: string) => AdminAction | null): void {
		const kept = takeAdminConfirmation(flowStorage(), this.#here(), (id) => actions(id) !== null);
		const action = kept ? actions(kept.action) : null;
		if (!kept || !action) return;
		this.ask(action);
		this.providerConfirmed = { name: kept.provider, confirmation: kept.confirmation };
	}
}
