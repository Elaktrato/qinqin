// Which code an own-account change asks for besides the password (the server's `ownSecondStep`): an authenticator's
// code (or a recovery code), a recovery code when the second step is a passkey (#156), a code mailed for the change
// when the sign-in asks for an emailed code (#424), or none.

export type OwnCodeKind = 'totp' | 'recovery' | 'email' | 'none';

export interface OwnCodePerson {
	mfa?: { totp?: boolean; passkeys?: number };
	emailStep?: boolean;
}

/** Which code an own-account change asks for besides the password: authenticator, recovery, emailed, or none. */
export function ownCodeKind(person: OwnCodePerson | null | undefined): OwnCodeKind {
	if (person?.mfa?.totp) return 'totp';
	if ((person?.mfa?.passkeys ?? 0) > 0) return 'recovery';
	if (person?.emailStep) return 'email';
	return 'none';
}
