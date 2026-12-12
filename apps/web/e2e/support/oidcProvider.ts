// A small OpenID provider for the sign-in provider spec (#337): discovery, its
// keys, an authorization endpoint that "signs in" whoever `signInAs` names at
// once (no page) and sends the browser back, and the token endpoint, which
// checks the client, the PKCE verifier and the redirect URI and answers an
// RS256 ID token. It listens on 127.0.0.1 (the suite allows loopback only).

import { createHash, createSign, generateKeyPairSync, randomBytes } from 'node:crypto';
import { createServer, type Server } from 'node:http';
import type { AddressInfo } from 'node:net';

export interface FakeProvider {
	issuer: string;
	clientId: string;
	clientSecret: string;
	/** The subject (and email) the next authorization signs in as. */
	signInAs(sub: string, email?: string): void;
	stop(): Promise<void>;
}

const b64 = (v: unknown) => Buffer.from(JSON.stringify(v)).toString('base64url');

export async function startFakeProvider(): Promise<FakeProvider> {
	const { privateKey, publicKey } = generateKeyPairSync('rsa', { modulusLength: 2048 });
	const jwk = {
		...(publicKey.export({ format: 'jwk' }) as Record<string, string>),
		kid: 'k1',
		use: 'sig',
		alg: 'RS256'
	};
	const clientId = 'qinqin-e2e';
	const clientSecret = randomBytes(12).toString('hex');
	const codes = new Map<
		string,
		{ challenge: string; nonce: string; redirect: string; sub: string; email?: string }
	>();
	let who = { sub: 'nobody', email: undefined as string | undefined };
	let issuer = '';

	const server: Server = createServer((req, res) => {
		const url = new URL(req.url ?? '/', issuer);
		const json = (status: number, body: unknown) => {
			res.writeHead(status, { 'content-type': 'application/json' });
			res.end(JSON.stringify(body));
		};
		if (url.pathname === '/.well-known/openid-configuration') {
			return json(200, {
				issuer,
				authorization_endpoint: `${issuer}/authorize`,
				token_endpoint: `${issuer}/token`,
				jwks_uri: `${issuer}/jwks`,
				id_token_signing_alg_values_supported: ['RS256'],
				code_challenge_methods_supported: ['S256'],
				response_types_supported: ['code']
			});
		}
		if (url.pathname === '/jwks') return json(200, { keys: [jwk] });
		if (url.pathname === '/authorize') {
			const q = url.searchParams;
			const code = randomBytes(16).toString('hex');
			codes.set(code, {
				challenge: q.get('code_challenge') ?? '',
				nonce: q.get('nonce') ?? '',
				redirect: q.get('redirect_uri') ?? '',
				...who
			});
			const back = new URL(q.get('redirect_uri')!);
			back.searchParams.set('state', q.get('state') ?? '');
			back.searchParams.set('code', code);
			res.writeHead(302, { location: back.toString() });
			return res.end();
		}
		if (url.pathname === '/token' && req.method === 'POST') {
			let raw = '';
			req.on('data', (c) => (raw += c));
			req.on('end', () => {
				const form = new URLSearchParams(raw);
				const basic = Buffer.from(
					(req.headers.authorization ?? '').replace(/^Basic /, ''),
					'base64'
				).toString();
				const [id, secret] = basic.includes(':')
					? basic.split(':').map(decodeURIComponent)
					: [form.get('client_id'), form.get('client_secret')];
				const c = codes.get(form.get('code') ?? '');
				codes.delete(form.get('code') ?? '');
				const verifier = createHash('sha256')
					.update(form.get('code_verifier') ?? '')
					.digest('base64url');
				if (
					id !== clientId ||
					secret !== clientSecret ||
					!c ||
					c.challenge !== verifier ||
					c.redirect !== form.get('redirect_uri')
				) {
					return json(400, { error: 'invalid_grant' });
				}
				const now = Math.floor(Date.now() / 1000);
				const head = b64({ alg: 'RS256', kid: 'k1', typ: 'JWT' });
				const body = b64({
					iss: issuer,
					aud: clientId,
					sub: c.sub,
					email: c.email,
					email_verified: false,
					nonce: c.nonce,
					iat: now,
					exp: now + 300,
					auth_time: now
				});
				const sig = createSign('RSA-SHA256').update(`${head}.${body}`).sign(privateKey).toString('base64url');
				json(200, {
					access_token: 'not-kept',
					token_type: 'Bearer',
					expires_in: 300,
					id_token: `${head}.${body}.${sig}`
				});
			});
			return;
		}
		json(404, { error: 'not_found' });
	});
	await new Promise<void>((resolve) => server.listen(0, '127.0.0.1', resolve));
	issuer = `http://127.0.0.1:${(server.address() as AddressInfo).port}`;
	return {
		issuer,
		clientId,
		clientSecret,
		signInAs: (sub, email) => (who = { sub, email }),
		stop: () => new Promise((resolve) => server.close(() => resolve()))
	};
}
