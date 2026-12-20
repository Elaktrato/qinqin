#!/usr/bin/env node
// Writes src/lib/ui/icons/lucide.ts: the path data of the icons qinqin uses,
// taken from a downloaded `lucide-static` package (ISC; its Feather-derived
// icons MIT). Never run by the build — run it by hand when an icon is added:
//
//   mkdir /tmp/lucide && cd /tmp/lucide
//   curl -sSO https://registry.npmjs.org/lucide-static/-/lucide-static-1.66.0.tgz   (PINNED_VERSION)
//   tar xzf lucide-static-1.66.0.tgz
//   node apps/web/scripts/vendor-icons.mjs /tmp/lucide/package
//
// The script refuses a package that is not PINNED_VERSION or whose LICENSE is
// not byte for byte static/LUCIDE-LICENSE.TXT. To move to a new release: change
// PINNED_VERSION, copy the package's LICENSE byte for byte to
// static/LUCIDE-LICENSE.TXT (lib/ui/icons/lucide.test.ts pins its hash), and
// keep docs/sources.md "Icons" in step. Only the data travels: no npm
// dependency, and the stroke width is ours (Icon.svelte draws at 1.5).
import { readFileSync, writeFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';

/** The lucide-static release lucide.ts is made from (and whose LICENSE we ship). */
export const PINNED_VERSION = '1.66.0';

/**
 * checkPackage: why the lucide-static package in `dir` may not be used —
 * not the pinned release, or a LICENSE that differs from our copy at
 * `licenceCopy` by even one byte. Empty when it may.
 * @param {string} dir
 * @param {string} licenceCopy
 * @returns {string[]}
 */
export function checkPackage(dir, licenceCopy) {
	const problems = [];
	const pkg = JSON.parse(readFileSync(join(dir, 'package.json'), 'utf8'));
	if (pkg.version !== PINNED_VERSION) {
		problems.push(
			`lucide-static ${pkg.version} is not the pinned ${PINNED_VERSION}: change PINNED_VERSION on purpose`
		);
	}
	if (!readFileSync(join(dir, 'LICENSE')).equals(readFileSync(licenceCopy))) {
		problems.push(
			`the package LICENSE differs from ${licenceCopy}: copy it byte for byte and update its hash in lucide.test.ts`
		);
	}
	return problems;
}

/** Our icon name → the Lucide icon drawn for it. Sorted by our name. */
export const WANTED = {
	add: 'plus',
	admin: 'shield-check',
	ai: 'sparkles',
	alert: 'circle-alert',
	announce: 'megaphone',
	'arrow-down': 'arrow-down',
	'arrow-up': 'arrow-up',
	back: 'chevron-left',
	backspace: 'delete',
	backup: 'hard-drive-download',
	bell: 'bell',
	bookmark: 'bookmark',
	camera: 'camera',
	check: 'check',
	close: 'x',
	community: 'users',
	contents: 'list',
	copy: 'copy',
	database: 'database',
	deck: 'layers-plus',
	delete: 'trash',
	display: 'type',
	download: 'download',
	draw: 'signature',
	edit: 'pencil',
	empty: 'inbox',
	entry: 'book-text',
	'expand-down': 'chevron-down',
	'expand-up': 'chevron-up',
	external: 'external-link',
	eye: 'eye',
	'eye-off': 'eye-off',
	file: 'file-up',
	filters: 'sliders-horizontal',
	flag: 'flag',
	forward: 'chevron-right',
	'full-screen': 'maximize',
	'full-screen-exit': 'minimize',
	graded: 'chart-no-axes-column-increasing',
	grip: 'grip-vertical',
	grammar: 'spell-check',
	groups: 'network',
	health: 'activity',
	help: 'circle-question-mark',
	highlight: 'highlighter',
	hint: 'lightbulb',
	home: 'house',
	keyboard: 'keyboard',
	idea: 'lightbulb',
	import: 'download',
	info: 'info',
	journal: 'notebook-pen',
	library: 'library',
	lock: 'lock',
	log: 'scroll-text',
	mail: 'mail',
	map: 'map',
	menu: 'menu',
	mic: 'mic',
	milestone: 'award',
	minus: 'minus',
	moon: 'moon',
	more: 'ellipsis',
	news: 'rss',
	move: 'arrow-right',
	'needs-help': 'life-buoy',
	'not-found': 'search-x',
	note: 'message-square-plus',
	offline: 'wifi-off',
	pack: 'package',
	palette: 'palette',
	parts: 'layout-panel-left',
	paste: 'clipboard-paste',
	pause: 'pause',
	play: 'play',
	plugin: 'puzzle',
	reader: 'book-open',
	refresh: 'refresh-cw',
	repeat: 'repeat',
	replay: 'repeat-1',
	reset: 'rotate-ccw',
	search: 'search',
	select: 'square-check',
	sentence: 'message-square-text',
	settings: 'settings',
	share: 'share-2',
	'sign-in': 'log-in',
	'sign-out': 'log-out',
	sliders: 'sliders-horizontal',
	star: 'star',
	sound: 'volume-2',
	stats: 'chart-no-axes-column',
	stop: 'square',
	study: 'square-stack',
	suspend: 'ban',
	'switched-off': 'toggle-left',
	tag: 'tag',
	test: 'clipboard-check',
	undo: 'undo-2',
	user: 'circle-user',
	'user-add': 'user-plus',
	'user-off': 'user-x',
	video: 'clapperboard',
	web: 'globe',
	words: 'case-sensitive',
	workspace: 'languages'
};

function main() {
	const dir = process.argv[2];
	if (!dir) {
		console.error('usage: node scripts/vendor-icons.mjs <lucide-static package dir>');
		process.exit(2);
	}
	const web = join(dirname(fileURLToPath(import.meta.url)), '..');
	const problems = checkPackage(dir, join(web, 'static', 'LUCIDE-LICENSE.TXT'));
	if (problems.length > 0) {
		for (const p of problems) console.error(p);
		process.exit(1);
	}
	const pkg = JSON.parse(readFileSync(join(dir, 'package.json'), 'utf8'));
	const nodes = JSON.parse(readFileSync(join(dir, 'icon-nodes.json'), 'utf8'));
	const lines = [
		`// @license lucide-static v${pkg.version} - ${pkg.license} (static/LUCIDE-LICENSE.TXT; icons derived from Feather: MIT)`,
		'// Generated by scripts/vendor-icons.mjs from the lucide-static package; do not edit by hand.',
		'// Each icon is the list of its SVG elements on the 24×24 grid; Icon.svelte draws them.',
		'',
		"export type IconElement = [tag: 'path' | 'circle' | 'rect' | 'line' | 'polyline' | 'polygon' | 'ellipse', attrs: Record<string, string>];",
		'',
		`export const LUCIDE_VERSION = '${pkg.version}';`,
		'',
		'/** Our name → the Lucide icon it draws (for the credits and the tests). */',
		'export const LUCIDE_NAMES = {'
	];
	for (const [ours, theirs] of Object.entries(WANTED))
		lines.push(`\t${JSON.stringify(ours)}: ${JSON.stringify(theirs)},`);
	lines.push(
		'} as const;',
		'',
		'export type IconName = keyof typeof LUCIDE_NAMES;',
		'',
		'export const ICONS: Record<IconName, IconElement[]> = {'
	);
	for (const [ours, theirs] of Object.entries(WANTED)) {
		const icon = nodes[theirs];
		if (!icon) throw new Error(`lucide-static ${pkg.version} has no icon ${theirs}`);
		lines.push(`\t${JSON.stringify(ours)}: ${JSON.stringify(icon)},`);
	}
	lines.push('};', '');
	const out = join(web, 'src', 'lib', 'ui', 'icons', 'lucide.ts');
	writeFileSync(out, lines.join('\n'));
	console.log(`wrote ${Object.keys(WANTED).length} icons to ${out}`);
}

if (process.argv[1] && fileURLToPath(import.meta.url) === process.argv[1]) main();
