// The home-screen widget and the app shortcuts (#468), run inside the core suite as its learner B:
//   - signing out clears the widget's counts on the device (the counts are the person's);
//   - after sign-in the web app hands the shell the counts (cards due now, new left today, streak), and after a study
//     session the new ones: read back through QinqinShell.widgetState, what the widget draws;
//   - the shell's own rule: counts whose learner day is over are "stale" ("Open to update");
//   - the widget's and the launcher shortcuts' actions (qinqin.shell.STUDY, LOOK_UP, ADD_WORD) open Study and Search
//     with the field focused;
//   - placing the widget on the launcher (Android's pin dialog) for the screenshots in Day and Night. The launcher's
//     dialog is not the app's: when the image's launcher offers none or the tap misses, the run records why and goes
//     on (the counts are checked above, through the shell).
import { adb, screenshot, sleep, waitFor } from '../lib.mjs';
import { bodyText, where } from '../page.mjs';

const SHELL = 'window.Capacitor.Plugins.QinqinShell';

/** What the widget draws: `{ counts, state, placed }` (ShellPlugin.widgetState). */
export const widgetState = (cdp) => cdp.eval(`${SHELL}.widgetState()`);

/** Waits until the stored counts pass `ok` (the web app sends them 2 s after a change). */
export async function widgetWhen(cdp, what, ok, timeout = 45_000) {
	return waitFor(
		`the widget's counts: ${what}`,
		async () => {
			const s = await widgetState(cdp);
			return ok(s) ? s : null;
		},
		{ timeout, interval: 1000 }
	);
}

/** Opens one of the shell's fixed actions as the widget and the shortcuts do (an explicit intent to MainActivity). */
export function openAction(ctx, action) {
	adb(['shell', 'am', 'start', '-a', `qinqin.shell.${action}`, '-n', `${ctx.PKG}/qinqin.shell.MainActivity`]);
}

/**
 * The shell's own rule, through the plugin: counts whose day is over are stale. (Refused counts are left to the unit
 * tests, WidgetCountsTest: Capacitor's debug bridge logs a rejected call as a console error, which the suite counts.)
 */
export async function shellRule(cdp) {
	return cdp.eval(`(async () => {
		const S = ${SHELL};
		const now = Date.now();
		await S.setWidget({ due: 3, fresh: 2, streak: 1, workspace: 'e2e', takenAt: now - 7200000, staleAt: now - 3600000 });
		const stale = await S.widgetState();
		return { stale };
	})()`);
}

/** The node of a uiautomator dump whose text or description matches `re`, with the centre of its bounds. */
function nodeOf(xml, re) {
	for (const m of xml.matchAll(/<node [^>]*>/g)) {
		const n = m[0];
		const text = /text="([^"]*)"/.exec(n)?.[1] ?? '';
		const desc = /content-desc="([^"]*)"/.exec(n)?.[1] ?? '';
		if (!re.test(text) && !re.test(desc)) continue;
		const b = /bounds="\[(\d+),(\d+)\]\[(\d+),(\d+)\]"/.exec(n);
		if (!b) continue;
		return { text, desc, x: (Number(b[1]) + Number(b[3])) >> 1, y: (Number(b[2]) + Number(b[4])) >> 1 };
	}
	return null;
}

function dump() {
	const out = adb(['shell', 'uiautomator', 'dump', '/sdcard/widget.xml'], { soft: true, timeout: 60_000 });
	return /dumped to/i.test(out) ? adb(['shell', 'cat', '/sdcard/widget.xml'], { soft: true }) : '';
}

/**
 * placeWidget asks the launcher to place the widget and accepts its dialog; then shows the home screen in Day and
 * Night and keeps the shots (widget-home-day.png, widget-home-night.png). Returns what happened; it does not throw
 * when the launcher could not place it.
 */
export async function placeWidget(ctx) {
	const r = { asked: false, accepted: null, placed: 0, description: null };
	const pin = await ctx.cdp.eval(`${SHELL}.pinWidget()`);
	r.asked = pin.asked === true;
	if (!r.asked) return r;
	try {
		const button = await waitFor(
			"the launcher's add-widget dialog",
			() => nodeOf(dump(), /^(add to home screen|add automatically|add)$/i),
			{ timeout: 30_000, interval: 2000 }
		);
		r.accepted = button.text || button.desc;
		adb(['shell', 'input', 'tap', String(button.x), String(button.y)]);
		const s = await widgetWhen(ctx.cdp, 'placed on the home screen', (x) => x.placed >= 1, 30_000);
		r.placed = s.placed;
	} catch (err) {
		r.accepted = `not placed: ${err.message}`;
		adb(['shell', 'input', 'keyevent', 'KEYCODE_BACK'], { soft: true });
		return r;
	}
	adb(['shell', 'input', 'keyevent', 'KEYCODE_HOME']);
	// The launcher shows the widget once a view dump finds its panel (10 s at most: placing it is best-effort).
	const panel = await waitFor('the widget on the launcher', () => nodeOf(dump(), /cards? due|open to update/i), {
		timeout: 10_000,
		interval: 1000
	}).catch(() => null);
	r.description = panel?.desc ?? null;
	screenshot('widget-home-day');
	adb(['shell', 'cmd', 'uimode', 'night', 'yes'], { soft: true });
	// Screenshot pacing: the launcher redraws in the night theme in its own time, with nothing to observe from here.
	await sleep(4000);
	screenshot('widget-home-night');
	adb(['shell', 'cmd', 'uimode', 'night', 'no'], { soft: true });
	// The day theme is back before the next step (same as above: nothing to observe).
	await sleep(2000);
	return r;
}

/** The fixed actions open their screens; Search gets the focus in its field. */
export async function actionsOpenScreens(ctx) {
	const out = {};
	for (const [action, path, start] of [
		['LOOK_UP', '/search', 'lookup'],
		['ADD_WORD', '/search', 'add'],
		['STUDY', '/study', null]
	]) {
		openAction(ctx, action);
		const at = await waitFor(
			`${action} to open ${path}`,
			async () => {
				const w = await where(ctx.cdp);
				return w.path === path && (start === null || w.search.includes(`start=${start}`)) ? w : null;
			},
			{ timeout: 30_000 }
		);
		if (start !== null) {
			const focused = await waitFor(
				'the search field to have the focus',
				() => ctx.cdp.eval(`document.activeElement?.getAttribute('name') === 'q'`),
				{ timeout: 15_000 }
			);
			const keyboard = /mInputShown=true/.test(adb(['shell', 'dumpsys', 'input_method'], { soft: true }));
			out[action] = { ...at, focused, keyboard };
			if (start === 'add' && !/add it to a deck/.test(await bodyText(ctx.cdp)))
				throw new Error('Add a word does not say how to add the word');
			screenshot(`widget-action-${action.toLowerCase()}`);
		} else {
			// The Study place opens the study sheet (as a reminder's tap does).
			await waitFor('the study sheet', () => ctx.cdp.eval(`!!document.querySelector('dialog[open]')`), {
				timeout: 20_000
			});
			out[action] = at;
		}
	}
	return out;
}
