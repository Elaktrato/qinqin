// The emulator check of #283: no title or action bar, and the WebView starts at or above the status bar's bottom.
import { describe, expect, it } from 'vitest';
import { navigationBarTop, showsApp, statusBarBottom, underNavigationBar, windowChrome } from './chrome.mjs';

const PKG = 'io.github.elaktrato.qinqin';
const node = (attrs) =>
	`<node ${Object.entries({
		text: '',
		'resource-id': '',
		class: 'android.widget.FrameLayout',
		package: PKG,
		bounds: '[0,0][1080,2400]',
		...attrs
	})
		.map(([k, v]) => `${k}="${v}"`)
		.join(' ')}>`;
const dump = (...nodes) =>
	`<?xml version='1.0' encoding='UTF-8' standalone='yes' ?><hierarchy rotation="0">${nodes.join('')}</hierarchy>`;
const webView = (top) =>
	node({ class: 'android.webkit.WebView', 'resource-id': `${PKG}:id/webview`, bounds: `[0,${top}][1080,2337]` });
const content = node({ class: 'android.widget.TextView', text: 'qinqin', bounds: '[40,300][400,360]' }); // the page's own heading

// What `dumpsys window` prints on API 34 (Pixel 6, 2.625x, a top cutout): the status bar is 128 px.
const DUMPSYS_34 = `
  InsetsStateController
    InsetsSource id=3 type=statusBars frame=[0,0][1080,128] visible=true mInsetsRoundedCornerFrame=false
    InsetsSource id=5 type=navigationBars frame=[0,2337][1080,2400] visible=true mInsetsRoundedCornerFrame=false
    InsetsSource id=7 type=displayCutout frame=[0,0][1080,118] visible=true
    InsetsSource id=9 type=displayCutout frame=[0,0][0,2400] visible=true
`;
const DUMPSYS_30 = `    InsetsSource type=ITYPE_STATUS_BAR frame=[0,0][1080,63] visible=true\n    InsetsSource type=ITYPE_NAVIGATION_BAR frame=[0,2274][1080,2400] visible=true`;

describe('statusBarBottom', () => {
	it('reads the status bar (and a top cutout) from dumpsys window, ignoring side and bottom bars', () => {
		expect(statusBarBottom(DUMPSYS_34)).toBe(128);
		expect(statusBarBottom(DUMPSYS_30)).toBe(63);
	});
	it('falls back to the system UI status bar node of a dump', () => {
		expect(
			statusBarBottom(
				'',
				dump(
					node({
						package: 'com.android.systemui',
						'resource-id': 'com.android.systemui:id/status_bar',
						bounds: '[0,0][1080,136]'
					})
				)
			)
		).toBe(136);
	});
	it('is null when nothing says', () => {
		expect(statusBarBottom('nothing here', dump(node({})))).toBeNull();
	});
});

describe('showsApp', () => {
	it('is false for a dump of the launcher: the app was killed (a Google Play services restart) or is not up yet', () => {
		const launcher = node({
			package: 'com.google.android.apps.nexuslauncher',
			'resource-id': 'com.google.android.apps.nexuslauncher:id/launcher'
		});
		expect(showsApp(dump(launcher), PKG)).toBe(false);
		expect(showsApp('', PKG)).toBe(false);
	});
	it("is true once a node of the app's package is in the dump", () => {
		expect(showsApp(dump(node({}), webView(0)), PKG)).toBe(true);
	});
});

describe('windowChrome', () => {
	const bar = statusBarBottom(DUMPSYS_34);
	it('passes edge to edge: the WebView at 0, under the status bar (WebView 140+)', () => {
		expect(windowChrome(dump(node({}), webView(0), content), PKG, bar)).toMatchObject({
			ok: true,
			webViewTop: 0,
			statusBarBottom: 128,
			titles: []
		});
	});
	it('passes the padded layout: the WebView right under the status bar (older WebView; the CI run of PR #344)', () => {
		expect(windowChrome(dump(node({}), webView(128), content), PKG, bar)).toMatchObject({
			ok: true,
			webViewTop: 128
		});
	});
	it('fails on a title-height gap below the status bar, even without a title node', () => {
		const r = windowChrome(dump(node({}), webView(128 + 147)), PKG, bar);
		expect(r.ok).toBe(false);
		expect(r.reason).toBe('the WebView starts 147 px below the status bar');
	});
	it('fails on the framework window title', () => {
		const r = windowChrome(
			dump(
				node({
					'resource-id': 'android:id/title',
					class: 'android.widget.TextView',
					text: 'qinqin',
					bounds: '[0,128][1080,275]'
				}),
				webView(275)
			),
			PKG,
			bar
		);
		expect(r.ok).toBe(false);
		expect(r.titles).toEqual(['android:id/title "qinqin" [0,128][1080,275]']);
	});
	it('fails on a title node even when the WebView is at the top', () => {
		expect(
			windowChrome(
				dump(
					node({ 'resource-id': 'android:id/title', text: 'qinqin', bounds: '[0,0][1080,147]' }),
					webView(0)
				),
				PKG,
				bar
			).ok
		).toBe(false);
	});
	it('fails on an AppCompat action bar or a toolbar', () => {
		for (const n of [
			node({ 'resource-id': `${PKG}:id/action_bar` }),
			node({ class: 'androidx.appcompat.widget.Toolbar' }),
			node({ 'resource-id': 'android:id/action_bar' })
		]) {
			expect(windowChrome(dump(n, webView(128)), PKG, bar).ok).toBe(false);
		}
	});
	it('ignores other packages (the system UI)', () => {
		const sysui = node({ package: 'com.android.systemui', 'resource-id': 'android:id/title', text: '12:00' });
		expect(windowChrome(dump(sysui, webView(128)), PKG, bar).ok).toBe(true);
	});
	it('fails without a WebView, and when the status bar height is unknown', () => {
		expect(windowChrome(dump(node({})), PKG, bar)).toMatchObject({
			ok: false,
			webViewTop: null,
			reason: 'no WebView in the dump'
		});
		expect(windowChrome(dump(webView(128)), PKG, null)).toMatchObject({
			ok: false,
			reason: 'the status bar height is unknown'
		});
	});
});

describe('navigationBarTop (#483)', () => {
	it('reads the navigation bar along the bottom from dumpsys window (API 34 and before Android 12)', () => {
		expect(navigationBarTop(DUMPSYS_34)).toBe(2337);
		expect(navigationBarTop(DUMPSYS_30)).toBe(2274);
	});
	it('ignores a hidden bar and one on the side (landscape)', () => {
		expect(
			navigationBarTop('InsetsSource id=5 type=navigationBars frame=[0,2337][1080,2400] visible=false')
		).toBeNull();
		expect(
			navigationBarTop('InsetsSource id=5 type=navigationBars frame=[2274,0][2400,1080] visible=true')
		).toBeNull();
		expect(navigationBarTop('nothing here')).toBeNull();
	});
});

describe('underNavigationBar (#483)', () => {
	// Edge to edge on a Pixel 6: the WebView from the top of the screen, 2.625 screen px per CSS px.
	const cal = { dpr: 2.625, ox: 0, oy: 0 };
	it('passes a button whose bottom is above the bar (2337 px = 890.3 CSS px)', () => {
		expect(underNavigationBar([{ name: 'Continue', y: 820, h: 52 }], cal, 2337)).toEqual([]);
	});
	it('lists a button that reaches into the bar', () => {
		expect(underNavigationBar([{ name: 'Continue', y: 860, h: 52 }], cal, 2337)).toEqual([
			'Continue: bottom 2394 > 2337'
		]);
	});
	it('counts where the WebView starts (a WebView padded below the status bar)', () => {
		expect(underNavigationBar([{ name: 'Good', y: 780, h: 52 }], { ...cal, oy: 128 }, 2337)).toEqual([]);
		expect(underNavigationBar([{ name: 'Good', y: 840, h: 52 }], { ...cal, oy: 128 }, 2337)).toEqual([
			'Good: bottom 2470 > 2337'
		]);
	});
});
