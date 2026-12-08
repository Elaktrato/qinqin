// Merges a Dependabot pull request once everything on its head commit is green (owner decision 2026-12-08).
//
// Run by .github/workflows/dependabot-automerge.yml on a schedule, not on the pull request: #327 keeps
// `workflow_run`, `pull_request_target` and GITHUB_TOKEN out of anything a pull request starts, and a schedule
// runs the default branch's code only. This script never checks out or runs a pull request's code; it reads
// the pull request, its workflow runs and its check runs through the API and merges by API.
//
// A pull request merges when:
//   - Dependabot opened it from this repository, it is not a draft;
//   - no update in it crosses a major version (majors wait for the owner; a 0.x minor counts as major);
//   - its head commit has at least one workflow run and one check run, every one completed and passed
//     (success, neutral or skipped), and no commit status is pending or failed;
//   - its head commit is older than MIN_AGE_MS, so workflows that are still being created are not missed.
// The merge names the head commit it checked (`sha`), so a commit pushed in between is never merged unchecked.
// A held-back major gets the `needs-owner` label once, so it shows as waiting in the pull request list.
// After a run that merged something, build and security are started on the target branch by workflow_dispatch.
//
// node scripts/dependabot-automerge.mjs   (GITHUB_TOKEN, GITHUB_REPOSITORY; DRY_RUN=1 only reports)

const PASSED = new Set(['success', 'neutral', 'skipped']);
export const MIN_AGE_MS = 3 * 60 * 1000;
/** Put on a held-back major so it shows in the pull request list as waiting for the owner. */
export const MAJOR_LABEL = 'needs-owner';
/** Started on a branch after this run merged into it (a GITHUB_TOKEN merge starts no push run). */
export const CI_AFTER_MERGE = ['build.yml', 'security.yml'];

/** versionChanges reads the "from X to Y" pairs of Dependabot's title and its "Bumps …" / "Updates …" lines. */
export function versionChanges(title, body) {
	const lines = [title, ...(body ?? '').split('\n').filter((l) => /^\s*(Bumps|Updates)\b/.test(l))];
	const out = [];
	for (const l of lines) {
		for (const m of l.matchAll(/\bfrom\s+`?v?([^\s`]+)`?\s+to\s+`?v?([^\s`]+)`?/g)) {
			const trim = (v) => v.replace(/[.,;:)]+$/, '');
			out.push({ from: trim(m[1]), to: trim(m[2]) });
		}
	}
	return out;
}

/** isMajor: the leading version number changes (or the minor, below 1.0). Digests and other non-versions are not. */
export function isMajor(from, to) {
	const a = /^(\d+)(?:\.(\d+))?/.exec(from);
	const b = /^(\d+)(?:\.(\d+))?/.exec(to);
	if (!a || !b) return false;
	if (a[1] !== b[1]) return true;
	return a[1] === '0' && (a[2] ?? '0') !== (b[2] ?? '0');
}

/** majorUpdates lists the "from → to" changes that cross a major version. */
export function majorUpdates(title, body) {
	return versionChanges(title, body)
		.filter((c) => isMajor(c.from, c.to))
		.map((c) => `${c.from} → ${c.to}`);
}

/**
 * verdict decides one pull request: { merge: true } or { merge: false, reason }.
 * pr: the REST pull request; runs: workflow runs of its head SHA; checks: check runs of its head SHA;
 * statuses: the combined status's `statuses`; commitDate: the head commit's committer date; now: Date.now().
 */
export function verdict({ pr, repo, runs, checks, statuses, commitDate, now }) {
	if (pr.user?.login !== 'dependabot[bot]') return { merge: false, reason: 'not opened by Dependabot' };
	if (pr.draft) return { merge: false, reason: 'draft' };
	if (pr.head?.repo?.full_name !== repo) return { merge: false, reason: 'head is not in this repository' };
	const majors = majorUpdates(pr.title, pr.body);
	if (majors.length) {
		return { merge: false, major: true, reason: `major update (${majors.join(', ')}) waits for the owner` };
	}
	if (now - Date.parse(commitDate) < MIN_AGE_MS) return { merge: false, reason: 'head commit is too new' };
	if (!runs.length) return { merge: false, reason: 'no workflow run on the head commit yet' };
	if (!checks.length) return { merge: false, reason: 'no check run on the head commit yet' };
	for (const r of runs) {
		if (r.status !== 'completed') return { merge: false, reason: `workflow ${r.name} is ${r.status}` };
		if (!PASSED.has(r.conclusion)) return { merge: false, reason: `workflow ${r.name}: ${r.conclusion}` };
	}
	for (const c of checks) {
		if (c.status !== 'completed') return { merge: false, reason: `check ${c.name} is ${c.status}` };
		if (!PASSED.has(c.conclusion)) return { merge: false, reason: `check ${c.name}: ${c.conclusion}` };
	}
	for (const s of statuses) {
		if (s.state !== 'success') return { merge: false, reason: `status ${s.context}: ${s.state}` };
	}
	return { merge: true };
}

async function api(path, { method = 'GET', body } = {}) {
	const res = await fetch(`https://api.github.com${path}`, {
		method,
		headers: {
			accept: 'application/vnd.github+json',
			authorization: `Bearer ${process.env.GITHUB_TOKEN}`,
			'x-github-api-version': '2022-11-28',
			...(body ? { 'content-type': 'application/json' } : {}),
		},
		body: body ? JSON.stringify(body) : undefined,
	});
	const json = res.status === 204 ? null : await res.json();
	if (!res.ok) throw new Error(`${method} ${path}: ${res.status} ${json?.message ?? ''}`);
	return json;
}

/** all pages of a list endpoint; `key` names the array in a wrapped response (check_runs, workflow_runs). */
async function all(path, key) {
	const out = [];
	for (let page = 1; ; page++) {
		const sep = path.includes('?') ? '&' : '?';
		const json = await api(`${path}${sep}per_page=100&page=${page}`);
		const items = key ? json[key] : json;
		out.push(...items);
		if (items.length < 100) return out;
	}
}

async function main() {
	const repo = process.env.GITHUB_REPOSITORY;
	const dry = process.env.DRY_RUN === '1';
	if (!repo || !process.env.GITHUB_TOKEN) throw new Error('GITHUB_REPOSITORY and GITHUB_TOKEN are required');
	const prs = (await all(`/repos/${repo}/pulls?state=open`)).filter((p) => p.user?.login === 'dependabot[bot]');
	console.log(`${prs.length} open Dependabot pull request(s)`);
	let failed = 0;
	const mergedInto = new Set();
	for (const pr of prs) {
		const sha = pr.head.sha;
		try {
			const [runs, checks, status, commit] = await Promise.all([
				all(`/repos/${repo}/actions/runs?head_sha=${sha}`, 'workflow_runs'),
				all(`/repos/${repo}/commits/${sha}/check-runs`, 'check_runs'),
				api(`/repos/${repo}/commits/${sha}/status`),
				api(`/repos/${repo}/commits/${sha}`),
			]);
			const v = verdict({
				pr,
				repo,
				runs,
				checks,
				statuses: status.statuses ?? [],
				commitDate: commit.commit.committer.date,
				now: Date.now(),
			});
			if (!v.merge) {
				console.log(`#${pr.number} waits: ${v.reason}`);
				if (v.major && !dry && !pr.labels?.some((l) => l.name === MAJOR_LABEL)) {
					// The label makes a held-back major visible in the pull request list; GitHub creates it on first use.
					await api(`/repos/${repo}/issues/${pr.number}/labels`, { method: 'POST', body: { labels: [MAJOR_LABEL] } });
					console.log(`#${pr.number} labelled ${MAJOR_LABEL}`);
				}
				continue;
			}
			if (dry) {
				console.log(`#${pr.number} would merge (${sha})`);
				continue;
			}
			await api(`/repos/${repo}/pulls/${pr.number}/merge`, {
				method: 'PUT',
				body: { sha, merge_method: 'merge' },
			});
			console.log(`#${pr.number} merged (${sha})`);
			mergedInto.add(pr.base.ref);
		} catch (e) {
			// A conflict, a head that moved or a merge another run made first: report it, try again next run.
			failed++;
			console.log(`#${pr.number} not merged: ${e.message}`);
		}
	}
	// A merge made with GITHUB_TOKEN starts no push workflow, so the merged result would go untested until the next
	// push. A workflow_dispatch sent with GITHUB_TOKEN does start one: run build and security on each target branch.
	for (const ref of mergedInto) {
		for (const wf of CI_AFTER_MERGE) {
			try {
				await api(`/repos/${repo}/actions/workflows/${wf}/dispatches`, { method: 'POST', body: { ref } });
				console.log(`started ${wf} on ${ref}`);
			} catch (e) {
				failed++;
				console.log(`${wf} on ${ref} not started: ${e.message}`);
			}
		}
	}
	if (failed) console.log(`::warning::${failed} Dependabot pull request(s) could not be merged, see the log`);
}

if (import.meta.url === `file://${process.argv[1]}`) {
	main().catch((e) => {
		console.error(e);
		process.exit(1);
	});
}
