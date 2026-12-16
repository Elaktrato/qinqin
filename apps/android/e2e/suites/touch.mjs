// Touch suite (#37): the writing pad and the tone pad under REAL touches. The strokes go through Android's input
// subsystem (adb shell input swipe / motionevent) over the pad's on-screen position (from DevTools), so the
// WebView gets what a finger sends: pointer events of type touch, the gesture recogniser's view of a drag, the
// system back-gesture zones. Checked per pad: touch-action none, the pad received pointerdown/move/up and no
// pointercancel, the page did not scroll, no text selection and no context menu appeared, and the stroke was
// judged (the outline of the stroke turns filled; the tone pad's label names the tone). Finally an informational
// probe of the screen edge (the back gesture zone) is recorded.
import { jsLiteral } from '../jsLiteral.mjs';
import { adb, screenshot, waitFor } from '../lib.mjs';
import { addCards, useLearner } from './common.mjs';
import { BOX, INSTRUMENT, READ, padProblems, sameBox } from '../touchcheck.mjs';
import {
	bodyText,
	calibrate,
	click,
	clickNamed,
	find,
	resumedActivity,
	stroke,
	swipe,
	waitText,
	where,
	workspaceRow,
	NAV
} from '../page.mjs';

/** Waits until the pad (the `index`th match of `sel`) is on screen and holds still; returns its box. */
async function steadyBox(cdp, sel, index = 0) {
	await cdp.eval(BOX(sel, { index, center: true }));
	let last = null;
	return waitFor(
		'the pad to hold still on screen',
		async () => {
			const now = await cdp.eval(BOX(sel, { index }));
			const ok = sameBox(last, now) ? now : null;
			last = now;
			return ok;
		},
		{ timeout: 10_000, interval: 150 }
	);
}

async function chip(ctx, label) {
	await click(
		ctx.cdp,
		find.named(
			label,
			'dialog label, dialog [role=checkbox], dialog button, [role=dialog] label, [role=dialog] [role=checkbox], [role=dialog] button'
		)
	);
}
async function savedTypes(user, language) {
	const rows = await user.api(`/api/rows?workspace=${user.ws[language]}&prefix=study-setup`);
	return rows.find((r) => r.key === 'study-setup')?.data?.cardTypes ?? null;
}

export async function run(ctx) {
	const { rec, num } = ctx;
	const C = ctx.learners.C;
	let cal = null;

	await rec.step(
		'touch: sign in as the learner, seed 十 (ja) and 学习 (zh), calibrate adb touch to the page',
		async () => {
			await useLearner(ctx, C);
			await addCards(C, 'ja', [{ kind: 'vocab', written: '十' }]);
			await addCards(C, 'zh', [{ kind: 'vocab', written: '学习' }]);
			cal = await calibrate(ctx.cdp);
			num.touchCalibration = cal;
			return cal;
		}
	);
	if (rec.suiteFailed()) return;

	await rec.step(
		'writing pad: two strokes by finger (a swipe and a held multi-point path); each is judged, nothing scrolls or selects',
		async () => {
			await ctx.cdp.eval("location.assign('/study')");
			await waitFor('the study dialog', () => ctx.cdp.eval(`!!(${find.dialog('Study')})`), { timeout: 40_000 });
			await chip(ctx, 'Writing');
			await waitFor('the writing chip saved', async () => (await savedTypes(C, 'ja'))?.includes('writing'), {
				timeout: 20_000,
				interval: 500
			});
			await clickNamed(ctx.cdp, 'Start · ');
			let padFound = false;
			for (let i = 0; i < 6 && !padFound; i++) {
				const s = await waitFor(
					'a card',
					async () =>
						(await ctx.cdp.eval('!!document.querySelector("canvas.ink")'))
							? 'pad'
							: (await ctx.cdp.eval(`!!(${find.named('Show answer')})`))
								? 'card'
								: /Done for now/.test(await bodyText(ctx.cdp))
									? 'done'
									: null,
					{ timeout: 30_000, interval: 300 }
				);
				if (s === 'pad') padFound = true;
				else if (s === 'card') {
					await clickNamed(ctx.cdp, 'Show answer');
					await click(ctx.cdp, find.named('Good'));
				} else break;
			}
			if (!padFound) throw new Error('no writing card appeared');
			await waitFor(
				'the outlines',
				() => ctx.cdp.eval('document.querySelectorAll(".pad path.outline").length === 2'),
				{ timeout: 15_000 }
			);
			// The pad is brought on screen and holds still BEFORE the counters start: the driver's own scroll is no
			// scroll of the strokes (#594).
			const b = await steadyBox(ctx.cdp, 'canvas.ink');
			const before = await ctx.cdp.eval(INSTRUMENT('canvas.ink'));
			const at = (fx, fy) => ({ x: b.x + b.w * fx, y: b.y + b.h * fy });
			const filled = () => ctx.cdp.eval('document.querySelectorAll(".pad path.outline.filled").length');
			screenshot('touch-01-writing-pad-before');
			// Stroke 1: the horizontal bar, left to right, one adb swipe.
			swipe(cal, at(0.14, 0.454), at(0.86, 0.454), 350);
			await waitFor('stroke 1 judged', async () => (await filled()) === 1, { timeout: 8000, interval: 200 });
			// Stroke 2: the vertical, top to bottom, a path of several points held down (the page scrolls on such a drag unless the pad owns it).
			stroke(cal, [at(0.503, 0.117), at(0.503, 0.3), at(0.503, 0.5), at(0.503, 0.7), at(0.503, 0.8)]);
			await waitFor('stroke 2 judged', async () => (await filled()) === 2, { timeout: 8000, interval: 200 });
			const t = await ctx.cdp.eval(READ);
			screenshot('touch-02-writing-pad-after');
			const problems = padProblems(before, t, 2);
			num.writingPad = { box: b, before, events: t, strokesJudged: await filled() };
			if (problems.length > 0) throw new Error(problems.join('; '));
			// The card completes: its grade buttons appear and grading it reaches the server.
			await waitFor('the answer side', () => ctx.cdp.eval(`!!(${find.named('Good')})`), { timeout: 15_000 });
			await click(ctx.cdp, find.named('Good'));
			const ev = await waitFor(
				'the writing review on the server',
				async () => {
					const out = [];
					const page = await C.api(`/api/events?limit=200&workspace=${C.ws.ja}`);
					out.push(...page.events.filter((e) => e.type === 'review'));
					return out.some((e) => /writing/.test(`${e.payload.mode} ${e.payload.cardId}`)) ? out : null;
				},
				{ timeout: 45_000, interval: 1000 }
			);
			return {
				...num.writingPad,
				writingReviews: ev.filter((e) => /writing/.test(`${e.payload.mode} ${e.payload.cardId}`)).length
			};
		}
	);

	await rec.step(
		'tone pad: a finger swipe up and to the right sets tone 2 on both pads; Check marks it right',
		async () => {
			await ctx.cdp.eval("location.assign('/')");
			await waitFor('Home', () => ctx.cdp.eval(`!!${NAV}`), { timeout: 30_000 });
			// The flag opens the workspace sheet on a phone (#356); its rows are buttons.
			await clickNamed(ctx.cdp, 'Workspace:');
			await click(ctx.cdp, workspaceRow('Chinese'));
			await waitFor('the Chinese workspace', () => ctx.cdp.eval(`!!(${find.named('Workspace: Chinese')})`), {
				timeout: 15_000
			});
			await ctx.cdp.eval("location.assign('/study')");
			await waitFor('the study dialog', () => ctx.cdp.eval(`!!(${find.dialog('Study')})`), { timeout: 40_000 });
			await chip(ctx, 'Tone');
			await waitFor('the tone chip saved', async () => (await savedTypes(C, 'zh'))?.includes('tone'), {
				timeout: 20_000,
				interval: 500
			});
			await clickNamed(ctx.cdp, 'Start · ');
			let found = false;
			for (let i = 0; i < 6 && !found; i++) {
				const s = await waitFor(
					'a card',
					async () =>
						(await ctx.cdp.eval('document.querySelectorAll("ol.syllables .pad").length')) > 0
							? 'tone'
							: (await ctx.cdp.eval(`!!(${find.named('Show answer')})`))
								? 'card'
								: /Done for now/.test(await bodyText(ctx.cdp))
									? 'done'
									: null,
					{ timeout: 30_000, interval: 300 }
				);
				if (s === 'tone') found = true;
				else if (s === 'card') {
					await clickNamed(ctx.cdp, 'Show answer');
					await click(ctx.cdp, find.named('Good'));
				} else break;
			}
			if (!found) throw new Error('no tone card appeared');
			const count = await ctx.cdp.eval('document.querySelectorAll("ol.syllables .pad").length');
			const label = (i) =>
				ctx.cdp.eval(`document.querySelectorAll("ol.syllables .pad")[${i}].getAttribute("aria-label")`);
			const labelsBefore = await ctx.cdp.eval(
				'[...document.querySelectorAll("ol.syllables .pad")].map((p) => p.getAttribute("aria-label"))'
			);
			const boxes = [];
			let inst = null;
			for (let i = 0; i < count; i++) {
				// Each pad is brought on screen before its stroke; the counters start after the first one is (#594) and
				// count scrolls only while a finger is down, so bringing the second pad on screen is no failure.
				const bb = await steadyBox(ctx.cdp, 'ol.syllables .pad', i);
				boxes.push(bb);
				if (inst === null) inst = await ctx.cdp.eval(INSTRUMENT('ol.syllables .pad'));
				swipe(
					cal,
					{ x: bb.x + bb.w * 0.15, y: bb.y + bb.h * 0.75 },
					{ x: bb.x + bb.w * 0.85, y: bb.y + bb.h * 0.2 },
					300
				);
				await waitFor(`pad ${i + 1} to name its tone`, async () => (await label(i)) !== labelsBefore[i], {
					timeout: 8000,
					interval: 200
				}).catch(() => null); // a pad that never changes is reported below with the others
			}
			const labelsAfter = await ctx.cdp.eval(
				'[...document.querySelectorAll("ol.syllables .pad")].map((p) => p.getAttribute("aria-label"))'
			);
			const t = await ctx.cdp.eval(READ);
			screenshot('touch-03-tone-pad');
			const problems = inst === null ? ['no tone pad'] : padProblems(inst, t, count);
			if (labelsAfter.some((l, i) => l === labelsBefore[i]))
				problems.push(`labels did not change: ${jsLiteral(labelsAfter)}`);
			num.tonePad = { pads: count, labelsBefore, labelsAfter, events: t };
			if (problems.length > 0) throw new Error(problems.join('; '));
			await clickNamed(ctx.cdp, 'Check');
			await waitText(ctx.cdp, /Correct!/, { timeout: 10_000 });
			return num.tonePad;
		}
	);

	await rec.step(
		'screen edge: where a stroke starting at the very edge goes (informational: gesture zones recorded)',
		async () => {
			const mode = adb(['shell', 'cmd', 'overlay', 'list', '--user', '0', 'android'], { soft: true })
				.split('\n')
				.filter((l) => /navbar|navigation/i.test(l))
				.join(' ')
				.slice(0, 200);
			// The edge swipe can be a system Back gesture that navigates or reloads the page: install the probe layer anew each time.
			const install = () =>
				ctx.cdp.eval(`(() => {
			document.getElementById('__edge')?.remove();
			const d = document.createElement('div'); d.id = '__edge'; d.style.cssText = 'position:fixed;inset:0;z-index:2147483647;background:transparent;touch-action:none';
			const c = { down: 0, move: 0, up: 0, cancel: 0, firstX: null, lastX: null }; window.__edge = c;
			for (const t of ['pointerdown', 'pointermove', 'pointerup', 'pointercancel']) d.addEventListener(t, (e) => { c[t === 'pointerdown' ? 'down' : t === 'pointermove' ? 'move' : t === 'pointerup' ? 'up' : 'cancel']++; if (c.firstX === null) c.firstX = e.clientX; c.lastX = e.clientX; }, true);
			document.body.appendChild(d);
		})()`);
			const probe = async (label, x1, x2) => {
				await install().catch(() => {});
				const y = Math.round(cal.size.sh ? cal.size.sh * cal.dpr * 0.5 : 1200);
				adb(['shell', 'input', 'swipe', String(x1), String(y), String(x2), String(y), '300'], { soft: true });
				// The stroke ended where the probe saw its up or cancel, or where the page went away (a back gesture that
				// navigated or reloaded) or the app left the front; 5 s caps it (was a fixed 1.2 s).
				await waitFor(
					'the edge stroke to end',
					async () => {
						const e = await ctx.cdp.eval('window.__edge || null').catch(() => null);
						return (e && e.up + e.cancel > 0) || !e || !resumedActivity().includes(ctx.PKG);
					},
					{ timeout: 5000, interval: 250 }
				).catch(() => null);
				const front = resumedActivity().includes(ctx.PKG);
				const c = await ctx.cdp.eval('window.__edge').catch(() => null);
				if (!front) ctx.launch();
				return { label, startedAtScreenX: x1, appStayedInFront: front, ...c };
			};
			const res = [];
			res.push(await probe('left edge, 3 px', 3, 500));
			res.push(await probe('left, 40 px in', 40, 500));
			res.push(await probe('right edge, 3 px', cal.size.sw * cal.dpr - 3, cal.size.sw * cal.dpr - 500));
			await ctx.cdp.eval('document.getElementById("__edge")?.remove()').catch(() => {});
			num.edgeGestures = { navigation: mode, probes: res };
			return num.edgeGestures;
		}
	);
	void where;
}
