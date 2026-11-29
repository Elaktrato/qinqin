// The add-on's own origin (#58, docs/contracts/addon/origins.json): what the server's QINQIN_EXTENSION_ORIGINS must
// list for CORS. The options page shows it so a Firefox learner (a random origin per installation) can pass it on.

const EXTENSION_ORIGIN =
	/^(chrome-extension:\/\/[a-p]{32}|moz-extension:\/\/[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12})$/;

/** isExtensionOrigin: one exact add-on origin as the server accepts it in QINQIN_EXTENSION_ORIGINS. */
export function isExtensionOrigin(origin: string): boolean {
	return EXTENSION_ORIGIN.test(origin);
}

/** ownOrigin: the add-on origin of an extension page URL (`chrome.runtime.getURL('')`), or null for anything else. */
export function ownOrigin(url: string): string | null {
	try {
		const origin = `${new URL(url).protocol}//${new URL(url).host}`;
		return isExtensionOrigin(origin) ? origin : null;
	} catch {
		return null;
	}
}
