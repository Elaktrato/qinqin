#!/usr/bin/env node
// Builds the optional common-password list of the password policy (#316) from the pinned SecLists file (pin.json):
//
//   node scripts/passwords/build-common.mjs --out <list.txt.gz> [source.txt]
//
// The list is NOT bundled with qinqin: the terms of the 2015 data it comes from are not confirmed yet
// (docs/sources.md). An administrator who accepts them builds it and points QINQIN_COMMON_PASSWORDS_FILE at the
// output; the licence text is written beside it as <out>.LICENSE. Without a source argument the file is
// downloaded at the pinned commit; either way its SHA-256 must match the pin.
// The list keeps only the entries that can matter under the policy's floor (12 characters, a digit, a letter of
// each case and a special character; the server compares the lower-cased password and that form without its
// trailing special characters): lower-cased, ASCII printable, at least minLength characters, with a letter and a
// digit. Sorted, one per line, gzip without a timestamp, so the output is reproducible.
import { createHash } from 'node:crypto';
import { readFileSync, writeFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { gzipSync } from 'node:zlib';

const here = dirname(fileURLToPath(import.meta.url));

/** filterList turns the raw list into the sorted, de-duplicated entries the server keeps. */
export function filterList(text, minLength) {
	const keep = new Set();
	for (const raw of text.split(/\r?\n/)) {
		const line = raw.toLowerCase();
		if (line.length < minLength) continue;
		if (!/^[\x21-\x7e]+$/.test(line)) continue;
		if (!/[a-z]/.test(line) || !/[0-9]/.test(line)) continue;
		keep.add(line);
	}
	return [...keep].sort();
}

function sha256(buf) {
	return createHash('sha256').update(buf).digest('hex');
}

async function fetchPinned(pin, path) {
	const url = `${pin.repository.replace('https://github.com/', 'https://raw.githubusercontent.com/')}/${pin.commit}/${path}`;
	const res = await fetch(url);
	if (!res.ok) throw new Error(`${url}: HTTP ${res.status}`);
	return Buffer.from(await res.arrayBuffer());
}

async function main() {
	const args = process.argv.slice(2);
	const at = args.indexOf('--out');
	if (at < 0 || !args[at + 1]) throw new Error('usage: build-common.mjs --out <list.txt.gz> [source.txt]');
	const out = args[at + 1];
	args.splice(at, 2);
	const pin = JSON.parse(readFileSync(join(here, 'pin.json'), 'utf8'));
	const src = args[0] ? readFileSync(args[0]) : await fetchPinned(pin, pin.path);
	if (sha256(src) !== pin.sha256) throw new Error('the source list does not match the pinned SHA-256');
	const licence = await fetchPinned(pin, pin.licensePath);
	if (sha256(licence) !== pin.licenseSha256) throw new Error('the licence does not match the pinned SHA-256');
	const entries = filterList(src.toString('utf8'), pin.minLength);
	const gz = gzipSync(Buffer.from(entries.join('\n') + '\n'), { level: 9 });
	// Clear the OS byte so the output is the same on every platform.
	gz[9] = 0xff;
	writeFileSync(out, gz);
	writeFileSync(`${out}.LICENSE`, licence);
	console.log(`${entries.length} entries, ${gz.length} bytes`);
}

if (process.argv[1] === fileURLToPath(import.meta.url)) {
	main().catch((err) => {
		console.error(err.message);
		process.exit(1);
	});
}
