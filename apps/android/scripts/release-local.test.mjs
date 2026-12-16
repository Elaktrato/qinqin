// Pins the step order of release-local.sh (npm test, vitest). The script itself needs a JDK, the SDK and the
// keystore, so it is not run here; these tests read it as text.
import { readFileSync } from 'node:fs';
import { describe, expect, test } from 'vitest';

const source = readFileSync(new URL('./release-local.sh', import.meta.url), 'utf8');
// The command lines alone: comments and blank lines dropped, so a comment can never satisfy a check.
const lines = source
	.split('\n')
	.map((l) => l.trim())
	.filter((l) => l !== '' && !l.startsWith('#'));

function indexOf(pattern) {
	const hits = lines.flatMap((l, i) => (pattern.test(l) ? [i] : []));
	expect(hits, `exactly one command line matches ${pattern}`).toHaveLength(1);
	return hits[0];
}

describe('release-local.sh prepares apps/web before the Android tests', () => {
	// apps/android's tests and build:web import apps/web sources; apps/web/tsconfig.json extends $app/tsconfig,
	// which only `svelte-kit sync` writes (into the gitignored apps/web/.svelte-kit). A fresh checkout has neither
	// that nor apps/web/node_modules, so without this step `npm test` fails with TSCONFIG_ERROR.
	const webPrep = () =>
		indexOf(/^\(cd "\$repo\/apps\/web" && npm ci && npx --no-install svelte-kit sync && npm run build\)$/);

	test('installs apps/web, runs svelte-kit sync and builds the web app the APK carries', () =>
		expect(webPrep()).toBeGreaterThanOrEqual(0));

	test('after the clean-tree check (both outputs are gitignored, so the check is unaffected)', () => {
		expect(webPrep()).toBeGreaterThan(indexOf(/git -C "\$repo" status --porcelain/));
	});

	test('after every signing input is unset, and before the Android install, tests and sync', () => {
		const prep = webPrep();
		expect(prep).toBeGreaterThan(
			indexOf(/^unset QINQIN_KEYSTORE_FILE QINQIN_KEY_ALIAS QINQIN_KEYSTORE_PASSWORD QINQIN_KEY_PASSWORD$/)
		);
		const androidDir = indexOf(/^cd "\$android_dir"$/);
		expect(prep).toBeLessThan(androidDir);
		expect(androidDir).toBeLessThan(indexOf(/^npm ci$/));
		expect(indexOf(/^npm ci$/)).toBeLessThan(indexOf(/^npm test$/));
		expect(indexOf(/^npm test$/)).toBeLessThan(indexOf(/^npm run sync$/));
	});

	test('before Gradle, the only step that gets the signing input', () => {
		expect(webPrep()).toBeLessThan(indexOf(/gradlew --no-daemon assembleRelease/));
	});
});
