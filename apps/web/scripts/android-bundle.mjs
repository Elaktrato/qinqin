// The web app built into the Android app (#456, docs/contracts/app-origin/): what the Android build
// (apps/android/scripts/build-first-run.mjs) does to apps/web/build before it goes into the APK, and what the browser
// suite's bundled page serves (e2e/support/bundled.ts), so both run the same page.
//
// - index.html gets a Content-Security-Policy meta element: the server sends its policy as a header, Capacitor's local
//   server sends none. It is the server's app policy (server/internal/secheaders AppPolicy, the same inline-script
//   hashes), except that the page may connect to, and load fonts from, its server, which is another origin known only
//   at run time (`http:` and `https:`), and without what a meta policy cannot say (frame-ancestors, report-uri).
// - bundle.json: `{"contract": N}`, the contract version the web app was built against (server/internal/api/version.go),
//   which the shell compares with the server's (BundleInfo.java, BundleMode.java).
import { createHash } from 'node:crypto';
import { readFileSync } from 'node:fs';

/**
 * The sha256 sources of the inline scripts (no src) of an HTML page, as the server's webdist.InlineScriptHashes. The
 * page is the web app's own build, not untrusted input; an end tag may still carry spaces (`</script >`).
 */
export function inlineScriptHashes(html) {
	const out = [];
	for (const m of html.matchAll(/<script(\s[^>]*)?>([\s\S]*?)<\/script\b[^>]*>/gi)) {
		if (/\ssrc\s*=/i.test(m[1] ?? '') || m[2] === '') continue;
		out.push(`'sha256-${createHash('sha256').update(m[2], 'utf8').digest('base64')}'`);
	}
	return out;
}

/** The hash of SvelteKit's route announcer's style attribute (secheaders.AnnouncerStyleHash). */
export const ANNOUNCER_STYLE_HASH = "'sha256-S8qMpvofolR8Mpjy4kQvEm7m1q8clzU4dfDH0AmvZjo='";

/** The bundled page's policy for an index.html with these inline-script hashes. */
export function bundledPolicy(scriptHashes) {
	return [
		"default-src 'self'",
		`script-src ${["'self'", ...scriptHashes].join(' ')}`,
		"style-src 'self'",
		`style-src-attr 'unsafe-hashes' ${ANNOUNCER_STYLE_HASH}`,
		"img-src 'self' blob:",
		"media-src 'self' blob:",
		"font-src 'self' http: https:",
		"connect-src 'self' http: https:",
		"worker-src 'self'",
		"manifest-src 'self'",
		"frame-src 'none'",
		"object-src 'none'",
		"base-uri 'none'",
		"form-action 'self'",
		"require-trusted-types-for 'script'",
		'trusted-types svelte-trusted-html default qinqin-inert-parse'
	].join('; ');
}

/** index.html with the bundled policy right after its charset (which stays in the first 1024 bytes), before any script. */
export function bundledIndexHtml(html) {
	const policy = bundledPolicy(inlineScriptHashes(html));
	const meta = `<meta http-equiv="Content-Security-Policy" content="${policy}" />`;
	const charset = /<meta charset="[^"]*"\s*\/?>/i;
	if (!charset.test(html)) throw new Error('android-bundle: index.html has no <meta charset>');
	return html.replace(charset, (tag) => `${tag}\n\t\t${meta}`);
}

/** The contract version in server/internal/api/version.go. */
export function contractVersion(versionGo) {
	const m = /const ContractVersion = (\d+)/.exec(readFileSync(versionGo, 'utf8'));
	if (!m) throw new Error(`android-bundle: no ContractVersion in ${versionGo}`);
	return Number(m[1]);
}

/** Files of the build that do not go into the APK: the server's precompressed copies. */
export function skipInBundle(path) {
	return /\.(br|gz)$/.test(path);
}
