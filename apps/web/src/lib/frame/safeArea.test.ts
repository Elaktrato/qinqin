// The safe area (#483): every bar pinned to the bottom of the window keeps clear of the phone's own navigation bar
// (gesture or 3-button), in a browser, the installed app and the Android shell. app.css defines the shared tokens
// once (env() and the shell's --safe-area-inset-* variables, the larger of the two); components use only the tokens.
import { readdirSync, readFileSync, statSync } from 'node:fs';
import { join } from 'node:path';
import { describe, expect, it } from 'vitest';

const src = join(__dirname, '..', '..');
const rel = (path: string): string => path.slice(src.length + 1);

function files(dir: string): string[] {
	return readdirSync(dir).flatMap((name) => {
		const path = join(dir, name);
		if (statSync(path).isDirectory()) return files(path);
		return /\.(svelte|css)$/.test(name) && !/\.test\.svelte$/.test(name) ? [path] : [];
	});
}

const appCss = readFileSync(join(src, 'app.css'), 'utf8');
/** Each file's stylesheet: a .css file, or the <style> part of a component. */
function styles(path: string, text: string): string {
	if (path.endsWith('.css')) return text;
	const at = text.indexOf('<style');
	return at < 0 ? '' : text.slice(text.indexOf('>', at) + 1);
}
const sources = files(src).map((path) => {
	const text = readFileSync(path, 'utf8');
	return { path: rel(path), text: styles(path, text), whole: text };
});

/** The CSS rules of a file (comments removed): selector and body, for rules without nested blocks. */
function rules(text: string): { selector: string; body: string }[] {
	const css = text.replace(/\/\*[\s\S]*?\*\//g, '');
	return [...css.matchAll(/([^{}]+)\{([^{}]*)\}/g)].map((m) => ({ selector: m[1].trim(), body: m[2] }));
}

/** A rule that pins its element to the bottom of the window: sticky or fixed, with a bottom offset. */
function pinsToBottom(body: string): boolean {
	if (!/position:\s*(sticky|fixed)\b/.test(body)) return false;
	return (
		/(^|[\s;])(bottom|inset-block-end|inset-block|inset)\s*:/.test(body) && !/(^|[\s;])inset\s*:\s*0\s*;/.test(body)
	);
}

/**
 * Pinned elements whose rule itself does not pad: the padding is on a part inside, which this checks instead.
 * file → the inner rule's selector that must use the token.
 */
const PADDED_INSIDE: Record<string, string> = {
	// The sheet is fixed at the bottom; its scrolling body carries the padding.
	'lib/ui/Sheet.svelte': '.body',
	// The side menu is fixed full height; its scrolling panel carries the padding.
	'lib/ui/Drawer.svelte': '.drawer-panel'
};

describe('the safe-area tokens (app.css)', () => {
	it('--safe-* take the larger of env() and the Android shell variable, each counted once', () => {
		for (const side of ['top', 'right', 'bottom', 'left']) {
			expect(appCss).toContain(
				`--safe-${side}: max(env(safe-area-inset-${side}, 0px), var(--safe-area-inset-${side}, 0px));`
			);
		}
	});

	it('--bottom-safe-pad is the safe area, and 0 while the phone bottom bar shows (it keeps clear itself)', () => {
		expect(appCss).toMatch(/:root \{[^}]*--bottom-safe-pad:\s*var\(--safe-bottom\);/);
		expect(appCss).toMatch(
			/:root\[data-bottom-bar\]:not\(\[data-keyboard\]\)\s*\{[^}]*--bottom-bar-space:\s*calc\(var\(--bottom-bar-height\) \+ var\(--safe-bottom\)\);[^}]*--bottom-safe-pad:\s*0px;/
		);
	});

	it('no component reads env(safe-area-inset-*) itself: the tokens are the one place', () => {
		const hits = sources
			.filter((f) => f.path !== 'app.css' && /env\(\s*safe-area-inset/.test(f.whole))
			.map((f) => f.path);
		expect(hits).toEqual([]);
	});
});

describe('every bar pinned to the bottom keeps clear of the navigation bar', () => {
	const pinned = sources.flatMap((f) =>
		rules(f.text)
			.filter((r) => pinsToBottom(r.body))
			.map((r) => ({ ...r, path: f.path, text: f.text }))
	);

	it('finds the known bottom bars (the walk works)', () => {
		const paths = new Set(pinned.map((p) => p.path));
		for (const path of [
			'lib/features/courses/LessonPlayer.svelte',
			'lib/features/courses/LessonStart.svelte',
			'lib/features/flashcards/face/ActionDock.svelte',
			'lib/frame/BottomBar.svelte',
			'lib/ui/Sheet.svelte',
			'lib/ui/ActionBar.svelte',
			'lib/features/reader/ReadAloudBar.svelte',
			'lib/features/practice/RoundView.svelte'
		]) {
			expect(paths, path).toContain(path);
		}
	});

	it('each one uses the shared safe-area token', () => {
		const missing = pinned
			.filter((p) => {
				const inner = PADDED_INSIDE[p.path];
				const body = inner ? (rules(p.text).find((r) => r.selector === inner)?.body ?? '') : p.body;
				return !/var\(--(bottom-safe-pad|safe-bottom)\b/.test(body);
			})
			.map((p) => `${p.path} ${p.selector}`);
		expect(missing).toEqual([]);
	});

	it('a sticky dock stays above the phone bottom bar when it shows, and pads by --bottom-safe-pad', () => {
		const docks = pinned.filter((p) => /position:\s*sticky/.test(p.body) && !PADDED_INSIDE[p.path]);
		const wrong = docks
			.filter(
				(p) =>
					!/(bottom|inset-block-end):\s*var\(--bottom-bar-space, 0px\)/.test(p.body) ||
					!/var\(--bottom-safe-pad\)/.test(p.body)
			)
			.map((p) => `${p.path} ${p.selector}`);
		expect(wrong).toEqual([]);
	});
});

describe('nothing scrolls visibly under the status bar (#483)', () => {
	const layout = sources.find((f) => f.path === 'routes/+layout.svelte')!.text;

	it('the frame keeps its padding below the status bar and draws a fixed strip of its own colour over it', () => {
		expect(layout).toContain('padding: var(--safe-top) var(--safe-right) 0 var(--safe-left);');
		const strip = rules(layout).find((r) => r.selector === '.frame::before');
		expect(strip, '.frame::before').toBeDefined();
		const body = strip!.body;
		expect(body).toMatch(/position:\s*fixed;/);
		expect(body).toMatch(/inset-block-start:\s*0;/);
		expect(body).toMatch(/block-size:\s*var\(--safe-top\);/);
		expect(body).toMatch(/background:\s*inherit;/);
		expect(body).toMatch(/pointer-events:\s*none;/);
		// Above the page and the bottom bar (layer-float - 1), below the floating layers and dialogs.
		expect(body).toMatch(/z-index:\s*var\(--layer-float\);/);
	});

	it('every element pinned to the top keeps below the strip', () => {
		const wrong = sources.flatMap((f) =>
			rules(f.text)
				.filter(
					(r) =>
						/position:\s*(sticky|fixed)\b/.test(r.body) &&
						/(^|[\s;])(top|inset-block-start)\s*:\s*(?!auto)\S/.test(r.body)
				)
				.filter((r) => !(f.path === 'routes/+layout.svelte' && r.selector === '.frame::before'))
				.filter((r) => !/var\(--safe-top\)/.test(r.body))
				.map((r) => `${f.path} ${r.selector}`)
		);
		expect(wrong).toEqual([]);
	});
});
