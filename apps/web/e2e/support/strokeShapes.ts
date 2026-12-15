// GET /api/stroke-shapes for the handwriting specs (#70): the e2e server installs no strokes pack, so the shapes are
// made here from the Hanzi Writer data the web app's tests already use, with the contract's reference encoder.

import { readdirSync, readFileSync } from 'node:fs';
import { join } from 'node:path';
import type { Page } from '@playwright/test';
import { encodeShape } from '../../scripts/handwriting-shapes.mjs';
import { webRoot } from './build';

const dir = join(webRoot, 'node_modules', 'hanzi-writer-data');

/** The stroke medians of a character (1024 box, y up, baseline 900). */
export function mediansOf(ch: string): [number, number][][] {
	return (JSON.parse(readFileSync(join(dir, `${ch}.json`), 'utf8')) as { medians: [number, number][][] }).medians;
}

let all: Record<string, string> | null = null;

/** The shapes of every character of the Hanzi Writer data (about 9,600), made once per worker. */
function everyShape(): Record<string, string> {
	if (all === null) {
		all = {};
		for (const f of readdirSync(dir)) {
			const ch = f.slice(0, -5);
			if (!f.endsWith('.json') || f === 'package.json' || [...ch].length !== 1) continue;
			all[ch] = encodeShape(mediansOf(ch));
		}
	}
	return all;
}

/** Answers GET /api/stroke-shapes for `language` with the whole Hanzi Writer set. */
export async function serveStrokeShapes(page: Page, language: string): Promise<void> {
	await page.route(/\/api\/stroke-shapes\?/, async (route) => {
		const chars = everyShape();
		await route.fulfill({
			status: 200,
			contentType: 'application/json',
			json: { language, format: 1, points: 6, count: Object.keys(chars).length, chars }
		});
	});
}

/** Draws a character's medians on the pad with the mouse (unit box, y down), in the given stroke order. */
export async function drawCharacter(
	page: Page,
	pad: { x: number; y: number; width: number; height: number },
	medians: [number, number][][],
	order: number[]
): Promise<void> {
	const at = ([x, y]: [number, number]) =>
		[pad.x + (x / 1024) * pad.width, pad.y + ((900 - y) / 1024) * pad.height] as const;
	for (const i of order) {
		const stroke = medians[i];
		await page.mouse.move(...at(stroke[0]));
		await page.mouse.down();
		for (const p of stroke.slice(1)) await page.mouse.move(...at(p), { steps: 3 });
		await page.mouse.up();
	}
}
