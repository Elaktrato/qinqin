#!/usr/bin/env node
// Prints where each failed screenshot baseline (#402) differs, from Playwright's `*-diff.png` files: the box around
// the differing pixels and how they spread over horizontal bands. CI runs it when the e2e job fails, so a difference
// between the runner and the machine that made the baselines can be read from the log without the artifact.
// Usage: node e2e/screenshots/diff-report.mjs [test-results dir]
import { readFileSync, readdirSync, statSync } from 'node:fs';
import { join, relative } from 'node:path';
import { inflateSync } from 'node:zlib';

/** Decodes an 8-bit RGB or RGBA, non-interlaced PNG (what Playwright writes) into { width, height, rgba }. */
export function decodePng(buf) {
	if (buf.readUInt32BE(0) !== 0x89504e47) throw new Error('not a PNG');
	let pos = 8;
	let width = 0;
	let height = 0;
	let colorType = 0;
	const idat = [];
	while (pos < buf.length) {
		const len = buf.readUInt32BE(pos);
		const type = buf.toString('latin1', pos + 4, pos + 8);
		const data = buf.subarray(pos + 8, pos + 8 + len);
		if (type === 'IHDR') {
			width = data.readUInt32BE(0);
			height = data.readUInt32BE(4);
			if (data[8] !== 8 || data[12] !== 0) throw new Error('only 8-bit, non-interlaced PNGs');
			colorType = data[9];
		} else if (type === 'IDAT') idat.push(data);
		else if (type === 'IEND') break;
		pos += 12 + len;
	}
	const bpp = colorType === 6 ? 4 : colorType === 2 ? 3 : 0;
	if (!bpp) throw new Error(`colour type ${colorType} not supported`);
	const raw = inflateSync(Buffer.concat(idat));
	const stride = width * bpp;
	const out = Buffer.alloc(width * height * 4);
	let prev = Buffer.alloc(stride);
	for (let y = 0; y < height; y++) {
		const filter = raw[y * (stride + 1)];
		const line = Buffer.from(raw.subarray(y * (stride + 1) + 1, (y + 1) * (stride + 1)));
		for (let i = 0; i < stride; i++) {
			const a = i >= bpp ? line[i - bpp] : 0;
			const b = prev[i];
			const c = i >= bpp ? prev[i - bpp] : 0;
			let add = 0;
			if (filter === 1) add = a;
			else if (filter === 2) add = b;
			else if (filter === 3) add = (a + b) >> 1;
			else if (filter === 4) {
				const p = a + b - c;
				const pa = Math.abs(p - a);
				const pb = Math.abs(p - b);
				const pc = Math.abs(p - c);
				add = pa <= pb && pa <= pc ? a : pb <= pc ? b : c;
			}
			line[i] = (line[i] + add) & 0xff;
		}
		for (let x = 0; x < width; x++) {
			const o = (y * width + x) * 4;
			out[o] = line[x * bpp];
			out[o + 1] = line[x * bpp + 1];
			out[o + 2] = line[x * bpp + 2];
			out[o + 3] = bpp === 4 ? line[x * bpp + 3] : 255;
		}
		prev = line;
	}
	return { width, height, rgba: out };
}

/** Playwright paints differing pixels red; returns their count, bounding box and count per band of `band` rows. */
export function diffSummary({ width, height, rgba }, band = 40) {
	let count = 0;
	let x0 = width;
	let y0 = height;
	let x1 = -1;
	let y1 = -1;
	const bands = new Array(Math.ceil(height / band)).fill(0);
	for (let y = 0; y < height; y++) {
		for (let x = 0; x < width; x++) {
			const o = (y * width + x) * 4;
			if (rgba[o] > 200 && rgba[o + 1] < 80 && rgba[o + 2] < 80) {
				count++;
				bands[Math.floor(y / band)]++;
				if (x < x0) x0 = x;
				if (x > x1) x1 = x;
				if (y < y0) y0 = y;
				if (y > y1) y1 = y;
			}
		}
	}
	return { count, box: count ? { x0, y0, x1, y1 } : null, bands };
}

function walk(dir, out = []) {
	for (const name of readdirSync(dir)) {
		const p = join(dir, name);
		if (statSync(p).isDirectory()) walk(p, out);
		else if (name.endsWith('-diff.png')) out.push(p);
	}
	return out;
}

if (import.meta.url === `file://${process.argv[1]}`) {
	const root = process.argv[2] ?? 'e2e/test-results';
	let files = [];
	try {
		files = walk(root);
	} catch {
		console.log(`no ${root}`);
	}
	for (const f of files.sort()) {
		const s = diffSummary(decodePng(readFileSync(f)));
		const bands = s.bands
			.map((n, i) => (n ? `${i * 40}:${n}` : ''))
			.filter(Boolean)
			.join(' ');
		console.log(`${relative(root, f)}  ${s.count} px  box ${JSON.stringify(s.box)}  rows ${bands}`);
	}
	console.log(`${files.length} diff images`);
}
