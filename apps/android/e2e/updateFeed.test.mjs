import { afterEach, describe, expect, it } from 'vitest';
import { releaseJson, sha256, shaFile, startFeed } from './updateFeed.mjs';

// #731: the update suite's fake GitHub answers in GitHub's shape, with the assets at the addresses the app accepts
// for a test feed (Feed.java: the feed's origin, /Elaktrato/qinqin/releases/download/<tag>/<name>).

let feed = null;
afterEach(async () => {
	await feed?.stop();
	feed = null;
});

describe('the fake release feed', () => {
	it('names the release and its two assets as GitHub does', () => {
		const r = releaseJson('http://localhost:8790', '0.6.1', { apkSize: 10, shaSize: 84, notes: 'n' });
		expect(r.tag_name).toBe('v0.6.1');
		expect(r.prerelease).toBe(false);
		expect(r.draft).toBe(false);
		expect(r.assets.map((a) => [a.name, a.size, a.state, a.browser_download_url])).toEqual([
			[
				'qinqin-0.6.1.apk',
				10,
				'uploaded',
				'http://localhost:8790/Elaktrato/qinqin/releases/download/v0.6.1/qinqin-0.6.1.apk'
			],
			[
				'qinqin-0.6.1.apk.sha256',
				84,
				'uploaded',
				'http://localhost:8790/Elaktrato/qinqin/releases/download/v0.6.1/qinqin-0.6.1.apk.sha256'
			]
		]);
	});

	it('serves the release, the redirected assets, and records every request', async () => {
		feed = await startFeed({ port: 0, version: '0.6.1', notes: 'Notes' });
		const apk = Buffer.from('not really an apk');
		feed.serve({ apk, sha: shaFile(sha256(apk), feed.apkName) });
		const latest = await (await fetch(`${feed.origin}/repos/Elaktrato/qinqin/releases/latest`)).json();
		expect(latest.assets[0].size).toBe(apk.length);
		expect(latest.assets[1].size).toBe(Buffer.byteLength(shaFile(sha256(apk), feed.apkName)));
		const first = await fetch(latest.assets[0].browser_download_url, { redirect: 'manual' });
		expect(first.status).toBe(302);
		const body = Buffer.from(await (await fetch(latest.assets[0].browser_download_url)).arrayBuffer());
		expect(body.equals(apk)).toBe(true);
		const sha = await (await fetch(latest.assets[1].browser_download_url)).text();
		expect(sha).toBe(`${sha256(apk)}  qinqin-0.6.1.apk\n`);
		expect(feed.requests.map((r) => r.path)).toEqual([
			'/repos/Elaktrato/qinqin/releases/latest',
			'/Elaktrato/qinqin/releases/download/v0.6.1/qinqin-0.6.1.apk',
			'/Elaktrato/qinqin/releases/download/v0.6.1/qinqin-0.6.1.apk',
			'/assets/apk',
			'/Elaktrato/qinqin/releases/download/v0.6.1/qinqin-0.6.1.apk.sha256',
			'/assets/sha'
		]);
	});
});
