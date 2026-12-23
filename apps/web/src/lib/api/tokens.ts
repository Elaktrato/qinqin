// Personal access tokens (docs/contracts/auth/tokens.json). Every route
// needs a signed-in session; an access token is refused on them. The token
// string of create is shown once and never stored by the app.
import { api } from './client';
import { lifetimeOf, type TokenDto, type TokenLifetime } from '#lib/account/tokensView.ts';

export interface CreateTokenBody {
	name: string;
	scope: 'read' | 'write';
	workspaceId: number | null;
	/** Left out: the server's default lifetime (#328). */
	expiresInDays?: number;
	currentPassword?: string;
	/** A current authenticator or recovery code; required from a user with an authenticator (#325). */
	code?: string;
	/** Replaces the password and the code (#156). */
	passkeyConfirmation?: string;
}

/** POST /api/account/tokens: creates an access token; returns the secret `token` with the stored record. */
export function createToken(body: CreateTokenBody): Promise<{ token: string; accessToken: TokenDto }> {
	return api<{ token: string; accessToken: TokenDto }, 'POST /api/account/tokens'>('/api/account/tokens', {
		method: 'POST',
		body
	});
}

export interface TokenList {
	tokens: TokenDto[];
	/** The server's default and longest lifetime (#328). */
	lifetime: TokenLifetime;
}

/** GET /api/account/tokens: the person's access tokens and the server's lifetime limits. */
export async function listTokens(): Promise<TokenList> {
	const out = await api<
		{ accessTokens: TokenDto[]; defaultDays?: number; maxDays?: number },
		'GET /api/account/tokens'
	>('/api/account/tokens');
	return { tokens: Array.isArray(out?.accessTokens) ? out.accessTokens : [], lifetime: lifetimeOf(out) };
}

/** DELETE /api/account/tokens/{id}: revokes an access token. */
export function revokeToken(id: number): Promise<void> {
	return api<void, 'DELETE /api/account/tokens/{id}'>(`/api/account/tokens/${id}`, { method: 'DELETE' });
}

/** DELETE /api/account/tokens: revokes every access token; returns how many. */
export function revokeAllTokens(): Promise<{ revoked: number }> {
	return api<{ revoked: number }, 'DELETE /api/account/tokens'>('/api/account/tokens', { method: 'DELETE' });
}
