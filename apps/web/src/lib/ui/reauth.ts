// The confirm sheet's re-authentication shapes (lib/ui/ConfirmSheet): which ways it offers (ReauthOffer, worked out
// by lib/account/reauthOffer from the route and the person, docs/contracts/auth/reauth-offer.json) and the one proof
// it hands back (ReauthProof), which the caller shapes for its route. Types only: the library knows no account code.

export interface ReauthOffer {
	password: boolean;
	code: 'none' | 'code' | 'recovery';
	passkey: boolean;
	providers: { slug: string; name: string }[];
	available: boolean;
}

export type ReauthProof =
	| { kind: 'password'; password: string; code?: string }
	| { kind: 'passkey'; confirmation: string }
	| { kind: 'provider'; confirmation: string; code?: string };
