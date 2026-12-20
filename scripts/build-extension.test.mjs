// The browser add-on build (#58): the per-browser manifests, the Chromium id behind the server's default origin, the
// deterministic zip writer and, when apps/web's toolchain is installed, a real build twice (byte-identical zips and
// SHA256SUMS). CI runs the script tests once before `npm ci` (the build test skips) and again after it.
// node --test scripts/build-extension.test.mjs
import assert from 'node:assert/strict';
import { createHash } from 'node:crypto';
import { existsSync, mkdirSync, mkdtempSync, readFileSync, readdirSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { dirname, join } from 'node:path';
import { test } from 'node:test';
import { inflateRawSync } from 'node:zlib';
import { BROWSERS, build, chromiumId, clearOutputs, manifestFor, manifestVersion, repoRoot, zipFiles } from './build-extension.mjs';

const template = JSON.parse(readFileSync(join(repoRoot, 'apps', 'extension', 'manifest.json'), 'utf8'));
const origins = JSON.parse(readFileSync(join(repoRoot, 'docs', 'contracts', 'addon', 'origins.json'), 'utf8'));

/** readZip: the entries of a zip as {name, data, method, time, date}, read from its central directory. */
function readZip(zip) {
	const end = zip.lastIndexOf(Buffer.from([0x50, 0x4b, 0x05, 0x06]));
	assert.ok(end >= 0, 'an end of central directory record');
	const count = zip.readUInt16LE(end + 10);
	let at = zip.readUInt32LE(end + 16);
	const out = [];
	for (let i = 0; i < count; i++) {
		assert.equal(zip.readUInt32LE(at), 0x02014b50);
		const method = zip.readUInt16LE(at + 10);
		const time = zip.readUInt16LE(at + 12);
		const date = zip.readUInt16LE(at + 14);
		const crc = zip.readUInt32LE(at + 16);
		const packed = zip.readUInt32LE(at + 20);
		const size = zip.readUInt32LE(at + 24);
		const nameLength = zip.readUInt16LE(at + 28);
		const extra = zip.readUInt16LE(at + 30);
		const comment = zip.readUInt16LE(at + 32);
		const local = zip.readUInt32LE(at + 42);
		const name = zip.subarray(at + 46, at + 46 + nameLength).toString('utf8');
		assert.equal(zip.readUInt32LE(local), 0x04034b50);
		const start = local + 30 + zip.readUInt16LE(local + 26) + zip.readUInt16LE(local + 28);
		const raw = zip.subarray(start, start + packed);
		const data = method === 8 ? inflateRawSync(raw) : Buffer.from(raw);
		assert.equal(data.length, size, `${name}: size`);
		assert.equal(crc32(data), crc, `${name}: crc`);
		out.push({ name, data, method, time, date });
		at += 46 + nameLength + extra + comment;
	}
	return out;
}

function crc32(data) {
	let c = ~0;
	for (const b of data) {
		c ^= b;
		for (let k = 0; k < 8; k++) c = c & 1 ? (c >>> 1) ^ 0xedb88320 : c >>> 1;
	}
	return ~c >>> 0;
}

test('manifestFor keeps the shared members and adds one browser’s own', () => {
	const chromium = manifestFor(template, 'chromium', '0.9.0');
	assert.equal(chromium.manifest_version, 3);
	assert.equal(chromium.version, '0.9.0');
	assert.equal(chromium.key, template.chromium.key);
	assert.equal(chromium.browser_specific_settings, undefined);
	assert.equal(chromium.chromium, undefined);
	assert.equal(chromium.firefox, undefined);
	const firefox = manifestFor(template, 'firefox', '0.9.0');
	assert.equal(firefox.key, undefined);
	assert.equal(firefox.browser_specific_settings.gecko.id, template.firefox.browser_specific_settings.gecko.id);
	for (const m of [chromium, firefox]) {
		assert.deepEqual(m.permissions, ['storage'], 'storage only: no host permissions, no tabs');
		assert.equal(m.host_permissions, undefined);
		assert.equal(m.version_name, undefined);
	}
	assert.throws(() => manifestFor(template, 'safari', '0.9.0'), /unknown browser/);
});

test('the frame is web-accessible in both, behind a per-session URL in Chromium; each browser has its background', () => {
	const chromium = manifestFor(template, 'chromium', '0.9.0');
	const firefox = manifestFor(template, 'firefox', '0.9.0');
	assert.deepEqual(chromium.background, { service_worker: 'background.js' });
	assert.deepEqual(firefox.background, { scripts: ['background.js'] }, 'Firefox runs no extension service worker');
	assert.deepEqual(chromium.web_accessible_resources, [{ resources: ['frame.html', 'assets/*'], matches: ['<all_urls>'], use_dynamic_url: true }]);
	assert.deepEqual(firefox.web_accessible_resources, [{ resources: ['frame.html', 'assets/*'], matches: ['<all_urls>'] }], 'Firefox knows no use_dynamic_url (its origin is per installation)');
});

test('Firefox updates the signed add-on from the newest release’s update manifest; Chromium names none (#754)', () => {
	const firefox = manifestFor(template, 'firefox', '0.9.0');
	assert.equal(
		firefox.browser_specific_settings.gecko.update_url,
		'https://github.com/Elaktrato/qinqin/releases/latest/download/updates.json'
	);
	assert.equal(firefox.browser_specific_settings.gecko.id, 'lookup-addon@qinqin', 'the id AMO signs; it never changes');
	assert.equal(manifestFor(template, 'chromium', '0.9.0').update_url, undefined, 'an unpacked Chromium add-on is not updated');
	// AMO signs a new add-on only with Firefox's data consent declaration (addons-linter's
	// MISSING_DATA_COLLECTION_PERMISSIONS): the sentence pointed at goes to the server the person chose.
	assert.deepEqual(firefox.browser_specific_settings.gecko.data_collection_permissions, { required: ['websiteContent'] });
});

test('both browsers open the toolbar panel from the add-on’s button (#372)', () => {
	for (const browser of BROWSERS) {
		const m = manifestFor(template, browser, '0.9.0');
		assert.equal(m.action.default_popup, 'popup.html', `${browser}: the panel`);
		assert.equal(m.action.default_title, 'qinqin lookup', `${browser}: the button's name`);
		assert.deepEqual(Object.values(m.action.default_icon), Object.values(m.action.default_icon).map(() => 'icon-192.png'));
		assert.equal(m.browser_action, undefined, `${browser}: Manifest V3's action, not browser_action`);
	}
});

test('clearOutputs removes only what a build writes, and refuses the repository or a folder above it', () => {
	const work = mkdtempSync(join(tmpdir(), 'qinqin-addon-out-'));
	try {
		mkdirSync(join(work, 'chromium', 'assets'), { recursive: true });
		mkdirSync(join(work, 'firefox'));
		mkdirSync(join(work, '.stage'));
		mkdirSync(join(work, 'notes'));
		for (const f of ['chromium/assets/a.js', 'qinqin-addon-chromium-0.9.0.zip', 'qinqin-addon-firefox-0.9.0.zip', 'SHA256SUMS', 'keep.txt', 'notes/n.md']) {
			writeFileSync(join(work, f), 'x');
		}
		clearOutputs(work);
		assert.deepEqual(readdirSync(work).sort(), ['keep.txt', 'notes']);
		assert.throws(() => clearOutputs(repoRoot), /refus/);
		assert.throws(() => clearOutputs(dirname(repoRoot)), /refus/);
		clearOutputs(join(work, 'missing'));
	} finally {
		rmSync(work, { recursive: true, force: true });
	}
});

test('a pre-release version keeps its numbers in `version` and the whole in `version_name`', () => {
	assert.equal(manifestVersion('0.9.0'), '0.9.0');
	assert.equal(manifestVersion('0.9.0-rc.1'), '0.9.0');
	assert.throws(() => manifestVersion('v0.9.0'), /version/);
	assert.throws(() => manifestVersion('0.9'), /version/);
	const m = manifestFor(template, 'chromium', '0.9.0-rc.1');
	assert.equal(m.version, '0.9.0');
	assert.equal(m.version_name, '0.9.0-rc.1');
	assert.equal(manifestFor(template, 'firefox', '0.9.0-rc.1').version_name, '0.9.0-rc.1');
});

test('the Chromium id of the manifest key is the server’s default add-on origin', () => {
	const id = chromiumId(template.chromium.key);
	assert.match(id, /^[a-p]{32}$/);
	assert.deepEqual([`chrome-extension://${id}`], origins.default);
});

test('zipFiles writes sorted, deflated entries with a fixed time that read back', () => {
	const files = [
		{ name: 'b/two.txt', data: Buffer.from('two '.repeat(100)) },
		{ name: 'a.txt', data: Buffer.from('一二三') },
		{ name: 'empty', data: Buffer.alloc(0) }
	];
	const zip = zipFiles(files);
	const back = readZip(zip);
	assert.deepEqual(
		back.map((e) => e.name),
		['a.txt', 'b/two.txt', 'empty']
	);
	assert.equal(back[1].data.toString(), 'two '.repeat(100));
	assert.equal(back[0].data.toString(), '一二三');
	assert.equal(back[1].method, 8, 'compressible data is deflated');
	assert.ok(zip.length < 400 + 100, 'the repeated text is compressed');
	for (const e of back) {
		assert.equal(e.time, 0);
		assert.equal(e.date, (0 << 9) | (1 << 5) | 1, '1980-01-01');
	}
	assert.deepEqual(zipFiles([...files].reverse()), zip, 'the input order does not matter');
});

const toolchain = existsSync(join(repoRoot, 'apps', 'web', 'node_modules', 'vite'));

test('two builds of one tree are byte-identical, with checksums of both zips', { skip: !toolchain && 'apps/web/node_modules is not installed', timeout: 300_000 }, async () => {
	const work = mkdtempSync(join(tmpdir(), 'qinqin-addon-build-'));
	try {
		const one = await build({ out: join(work, 'one'), version: '0.9.0' });
		const two = await build({ out: join(work, 'two'), version: '0.9.0' });
		const sums = readFileSync(join(one.out, 'SHA256SUMS'), 'utf8');
		assert.equal(sums, readFileSync(join(two.out, 'SHA256SUMS'), 'utf8'));
		const lines = sums.trim().split('\n');
		assert.equal(lines.length, BROWSERS.length);
		for (const browser of BROWSERS) {
			const zip = readFileSync(one[browser].zip);
			assert.deepEqual(zip, readFileSync(two[browser].zip), `${browser}: byte-identical`);
			const name = `qinqin-addon-${browser}-0.9.0.zip`;
			assert.ok(lines.includes(`${createHash('sha256').update(zip).digest('hex')}  ${name}`), `${browser}: its checksum line`);
			const entries = readZip(zip);
			const names = entries.map((e) => e.name);
			for (const f of ['manifest.json', 'content.js', 'background.js', 'frame.html', 'options.html', 'popup.html', 'LICENSE.txt', 'licenses/FIGTREE-OFL.TXT', 'icon-192.png']) {
				assert.ok(names.includes(f), `${browser}: ${f}`);
			}
			assert.ok(!names.some((n) => n.includes('node_modules') || n.endsWith('.map')), `${browser}: no node_modules, no source maps`);
			const manifest = JSON.parse(entries.find((e) => e.name === 'manifest.json').data.toString());
			assert.deepEqual(manifest, manifestFor(template, browser, '0.9.0'));
			const frame = entries.find((e) => e.name === 'frame.html').data.toString();
			assert.doesNotMatch(frame, /src\/frame\.ts/, 'the frame page loads the built bundle');
			const popup = entries.find((e) => e.name === 'popup.html').data.toString();
			assert.doesNotMatch(popup, /src\/popup\.ts/, 'the panel loads the built bundle');
		}
	} finally {
		rmSync(work, { recursive: true, force: true });
	}
});
