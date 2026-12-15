// Android 17's local network permission (#459): pure decisions, no DOM, no Capacitor (localNetwork.test.ts).
//
// An app that targets Android 17 (API 37) reaches nothing on the local network (its WebView and its native HTTP
// included) until the person allows ACCESS_LOCAL_NETWORK ("Nearby devices"); a blocked TCP connection times out.
// The shell asks for it only when the server needs it: a private address, by the same rule that allows plain http
// (isPrivateHost in address.ts; the native side is ServerStore.isPrivateHost through LocalNetwork.java). Below
// Android 17 the permission does not exist and the shell answers "granted", so nothing here changes on older phones.

import { isPrivateHost } from './address';
import type { FailureKind } from './verify';

/** What the shell says of the permission: granted (or not needed), can be asked, or refused for good. */
export type LocalNetworkState = 'granted' | 'prompt' | 'denied';

/** What the screen offers: nothing, the "Allow access" button (the system dialog), or the system settings. */
export type LocalNetworkOffer = 'none' | 'ask' | 'settings';

/** needsLocalNetwork: whether reaching `url` (an origin) needs the permission: its host is a private one. */
export function needsLocalNetwork(url: string): boolean {
	try {
		return isPrivateHost(new URL(url).hostname);
	} catch {
		return false;
	}
}

function offer(state: LocalNetworkState): LocalNetworkOffer {
	if (state === 'prompt') return 'ask';
	if (state === 'denied') return 'settings';
	return 'none';
}

/** beforeCheck: before asking a private address who it is, the permission comes first (else the check times out). */
export function beforeCheck(url: string, state: LocalNetworkState): LocalNetworkOffer {
	return needsLocalNetwork(url) ? offer(state) : 'none';
}

/**
 * afterFailure: a public name can point at a home server (split DNS, a home-lab domain). Without the permission its
 * check times out, so a timeout while the permission is missing offers it, worded "if this server is on your home
 * network". Other failures (a typo's unknown host, a certificate, an answer that is not qinqin) are not the permission.
 */
export function afterFailure(kind: FailureKind, state: LocalNetworkState): LocalNetworkOffer {
	return kind === 'timeout' ? offer(state) : 'none';
}

/** readLocalNetworkState: the shell's answer; anything else (no shell, an older one) is "granted", as before #459. */
export function readLocalNetworkState(answer: unknown): LocalNetworkState {
	const state = (answer as { state?: unknown } | undefined)?.state;
	return state === 'prompt' || state === 'denied' ? state : 'granted';
}
