// The update suite's fake GitHub (#731, suites/update.mjs): one origin that answers what the app's updater asks of
// GitHub, GET /repos/Elaktrato/qinqin/releases/latest in GitHub's shape, and the release's two assets at their
// download addresses, each redirected once (as github.com redirects to its asset host). The test build of the app is
// made with -PqinqinUpdateTestFeed=<origin> and asks only this origin (Feed.java). Every request is recorded, so the
// suite can tell that the switch off sends nothing.
import { createHash } from 'node:crypto';
import { createServer } from 'node:http';

export const REPO = 'Elaktrato/qinqin';
/** The port the CI build names (android-emulator.yml), reached from the emulator through `adb reverse`. */
export const FEED_PORT = 8790;
export const USER_AGENT = 'qinqin-android-update-check';

export const sha256 = (buf) => createHash('sha256').update(buf).digest('hex');

/** The `.sha256` file of `name`, sha256sum's format. */
export const shaFile = (hex, name) => `${hex}  ${name}\n`;

/** GitHub's answer for the release `version` whose assets are `apk` bytes and `sha` text, at `origin`. */
export function releaseJson(origin, version, { apkSize, shaSize, notes = '' }) {
	const tag = `v${version}`;
	const asset = (id, name, size, type) => ({
		url: `${origin}/repos/${REPO}/releases/assets/${id}`,
		id,
		name,
		label: '',
		content_type: type,
		state: 'uploaded',
		size,
		browser_download_url: `${origin}/${REPO}/releases/download/${tag}/${name}`
	});
	return {
		html_url: `https://github.com/${REPO}/releases/tag/${tag}`,
		id: 1,
		tag_name: tag,
		name: `qinqin ${tag}`,
		draft: false,
		prerelease: false,
		published_at: '2027-01-10T10:00:00Z',
		assets: [
			asset(11, `qinqin-${version}.apk`, apkSize, 'application/vnd.android.package-archive'),
			asset(12, `qinqin-${version}.apk.sha256`, shaSize, 'text/plain')
		],
		body: notes
	};
}

/**
 * startFeed serves the release `version` on 127.0.0.1:`port` (0: any free port). `serve({apk, sha})` sets the bytes
 * of the APK and the text of the .sha256 file; `requests` lists every request; `origin` is what the app is told
 * (`publicOrigin`, else the local address).
 */
export async function startFeed({ port = FEED_PORT, version, notes = '', publicOrigin = null }) {
	const requests = [];
	let files = { apk: Buffer.alloc(0), sha: '' };
	const apkName = `qinqin-${version}.apk`;
	const download = `/${REPO}/releases/download/v${version}/`;
	let origin = publicOrigin;
	const server = createServer((req, res) => {
		const path = new URL(req.url ?? '/', 'http://feed').pathname;
		requests.push({ path, ua: req.headers['user-agent'] ?? '', cookie: req.headers.cookie ?? null });
		const send = (status, type, body) => {
			res.writeHead(status, { 'content-type': type, 'content-length': Buffer.byteLength(body) });
			res.end(body);
		};
		if (path === `/repos/${REPO}/releases/latest`) {
			const json = releaseJson(origin, version, {
				apkSize: files.apk.length,
				shaSize: Buffer.byteLength(files.sha),
				notes
			});
			return send(200, 'application/json', JSON.stringify(json));
		}
		if (path === `${download}${apkName}`) {
			res.writeHead(302, { location: '/assets/apk' });
			return res.end();
		}
		if (path === `${download}${apkName}.sha256`) {
			res.writeHead(302, { location: '/assets/sha' });
			return res.end();
		}
		if (path === '/assets/apk') return send(200, 'application/octet-stream', files.apk);
		if (path === '/assets/sha') return send(200, 'text/plain', files.sha);
		return send(404, 'text/plain', 'not found');
	});
	await new Promise((resolve, reject) => {
		server.once('error', reject);
		server.listen(port, '127.0.0.1', resolve);
	});
	const address = server.address();
	origin ??= `http://127.0.0.1:${address.port}`;
	return {
		origin,
		port: address.port,
		requests,
		apkName,
		serve(next) {
			files = { apk: next.apk, sha: next.sha };
		},
		stop: () => new Promise((resolve) => server.close(() => resolve()))
	};
}
