import { execSync } from 'node:child_process';

/**
 * The build id keys the worker's precache. QINQIN_BUILD_ID wins (a release
 * pipeline); otherwise the commit plus the build time, so two builds
 * of different content can never share a version (an identical rebuild shows
 * the update banner once, which is harmless; a missed update would not be).
 *
 * Vite evaluates its config several times in one `vite build` (per vite
 * environment, then for the postbuild analysis and the fallback page). The
 * id is minted once and written back to process.env, so every later
 * evaluation, and any child process, reuses it; otherwise index.html and the
 * chunks name different `__sveltekit_<hash>` globals and the app is blank.
 *
 * The commit is the git short hash, or the first 9 characters of QINQIN_COMMIT
 * where there is no git checkout: the Dockerfile's web stage passes its
 * COMMIT build argument there, since the image context has no .git. Without
 * either it is `nogit`.
 * @returns {string}
 */
export function buildId() {
	if (process.env.QINQIN_BUILD_ID) return process.env.QINQIN_BUILD_ID;
	let hash = 'nogit';
	try {
		hash =
			execSync('git rev-parse --short HEAD', { stdio: ['ignore', 'pipe', 'ignore'] })
				.toString()
				.trim() || hash;
	} catch {
		// Built outside a git checkout (a Docker context without .git).
		const commit = (process.env.QINQIN_COMMIT ?? '').trim();
		if (/^[0-9a-f]{7,40}$/i.test(commit)) hash = commit.slice(0, 9).toLowerCase();
	}
	process.env.QINQIN_BUILD_ID = `${hash}.${Date.now().toString(36)}`;
	return process.env.QINQIN_BUILD_ID;
}
