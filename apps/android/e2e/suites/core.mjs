// Core suite (#37): the paths a person uses every day, driven through the real UI of the app in the shell.
//   1. sign in on the sign-in page (a wrong password first), as a second learner;
//   2. a study session that goes BACK a card and regrades it; the server holds the replacement exactly once;
//   3. a reader lookup by a real touch (adb tap) on a word; the sheet shows the dictionary entry;
//   4. the bottom bar (#356: the five places edge to edge; a pinned sixth item brings More) and the Android back
//      button: sheet, menu and dialog first, then history, then the app leaves to the background (it must not crash);
//   5. the home-screen widget (#468, suites/widget.mjs): signing out clears its counts; signed in, the web app hands
//      over the cards due now, the new cards left today and the streak, and new ones after the study session; the
//      shell's own rule (a day that is over is stale); the widget's and shortcuts' actions open Study and Search;
//      placed on the launcher at the end for the Day and Night shots;
//   6. offline dictionaries (#455): keep the sample dictionary ja-mini on the device; with the server stopped a tap in
//      the open chapter ("Offline match", books are not kept offline) and Add to deck; then in airplane mode a cold
//      start, search ("Offline results"), the entry ("Offline copy") and a study session; back online the server
//      holds the card once and its review once.
import { jsLiteral } from '../jsLiteral.mjs';
import { adb, appPid, connectPage, screenshot, sleep, waitFor } from '../lib.mjs';
import {
	back,
	barLink,
	bodyText,
	calibrate,
	click,
	clickNamed,
	collectErrors,
	find,
	focusField,
	resumedActivity,
	tap,
	typeText,
	waitText,
	where,
	LOGO,
	NAV
} from '../page.mjs';
import { addBook, addCards, apiLogin, resilient, reviewsOf, setBar } from './common.mjs';
import { navigationBarTop, statusBarBottom, underNavigationBar } from '../chrome.mjs';
import { actionsOpenScreens, placeWidget, shellRule, widgetWhen } from './widget.mjs';
import { newDocument, radiosOn, resendWindow, writeLocalStorage } from '../app.mjs';
import { steady } from '../waits.mjs';

const WORDS = ['私', '学校', '行く', '飲む'];

const cardWord = (cdp) =>
	cdp.eval(
		`(${jsLiteral(WORDS)}).find((w) => (document.querySelector('article')?.innerText || '').includes(w)) || null`
	);
const hasButton = (cdp, label) => cdp.eval(`!!(${find.named(label)})`);
/** The page box of a control, `{ name, y, h }` in CSS px of the viewport (#483), or null. */
const boxOf = (cdp, finder, name) =>
	cdp.eval(
		`(() => { const e = ${finder}; if (!e) return null; const r = e.getBoundingClientRect(); return { name: ${jsLiteral(name)}, y: r.top, h: r.height }; })()`
	);

export async function run(ctx) {
	const { rec, num } = ctx;
	const B = ctx.learners.B;
	let errors = [];
	let dockBoxes = [];

	await rec.step('core: seed the second learner (cards, a book) through the API', async () => {
		await apiLogin(ctx, B);
		const ids = await addCards(
			B,
			'ja',
			WORDS.map((written) => ({ kind: 'vocab', written }))
		);
		B.bookId = await addBook(ctx, B, 'ja', '学校の本', ['私は学校に行きます。', '水を飲みます。']);
		return { cards: ids.length, bookId: B.bookId, workspaces: B.ws };
	});
	if (rec.suiteFailed()) return;

	await rec.step('sign in: a wrong password is refused with a sentence, the right one lands on Home', async () => {
		await resilient(ctx, 'sign-out', async () => {
			// Not awaited: the answer of an evaluate that navigates may never come. newDocument waits for Home's document.
			await newDocument(ctx.cdp, async () => void ctx.cdp.eval("location.assign('/')").catch(() => {}), 'Home');
			await clickNamed(ctx.cdp, 'Account menu');
			await click(ctx.cdp, find.named('Sign out'));
		});
		await waitFor('the sign-in page', async () => (await where(ctx.cdp)).path === '/login', { timeout: 30_000 });
		// Signing out clears the home-screen widget's counts (#468): they were the person's.
		num.widgetSignedOut = await widgetWhen(ctx.cdp, 'cleared by signing out', (w) => w.counts === null, 20_000);
		screenshot('core-01-sign-in');
		await focusField(ctx.cdp, find.field('Username'));
		await typeText(ctx.cdp, B.username);
		await focusField(ctx.cdp, find.field('Password'));
		await typeText(ctx.cdp, 'not-the-password');
		await clickNamed(ctx.cdp, 'Sign in', { timeout: 10_000 });
		const alert = await waitFor(
			'the error',
			() => ctx.cdp.eval(`document.querySelector('[role=alert]')?.innerText || ''`),
			{ timeout: 20_000 }
		);
		if (!/username or password/i.test(alert)) throw new Error(`error text: ${alert}`);
		if ((await where(ctx.cdp)).path !== '/login') throw new Error('left the sign-in page after a wrong password');
		await focusField(ctx.cdp, find.field('Password'));
		await ctx.cdp.eval('document.activeElement.select && document.activeElement.select()');
		await typeText(ctx.cdp, B.password);
		await clickNamed(ctx.cdp, 'Sign in', { timeout: 10_000 });
		await waitFor('Home', async () => (await where(ctx.cdp)).path === '/', { timeout: 30_000 });
		ctx.signedAs = B.username;
		await waitFor('the bar', () => ctx.cdp.eval(`!!${NAV}`), { timeout: 30_000 });
		errors = await collectErrors(ctx.cdp);
		screenshot('core-02-home');
		return { alert };
	});
	if (rec.suiteFailed()) return;

	await rec.step(
		'widget: signed in, the web app hands the shell B’s counts (four new cards, nothing due)',
		async () => {
			num.widgetBefore = await widgetWhen(
				ctx.cdp,
				'Japanese, four new cards, nothing due, no streak',
				(w) =>
					w.state === 'fresh' &&
					w.counts?.workspace === 'Japanese' &&
					w.counts.fresh >= WORDS.length &&
					w.counts.due === 0 &&
					w.counts.streak === 0
			);
			return num.widgetBefore;
		}
	);
	let sessionEnd = 0;

	await rec.step(
		'study: grade a card, go BACK, regrade it; the server holds the replacement exactly once',
		async () => {
			// A direct visit to the Study place opens the study modal over it (#356).
			await ctx.cdp.eval("location.assign('/study')");
			await clickNamed(ctx.cdp, 'Start · ', { timeout: 40_000 });
			await waitFor('the session', async () => (await where(ctx.cdp)).path === '/study/session', {
				timeout: 20_000
			});
			const seen = [];
			const next = async () => {
				const s = await waitFor(
					'a card or the end',
					async () => {
						if (/Done for now/.test(await bodyText(ctx.cdp))) return 'done';
						return (await hasButton(ctx.cdp, 'Show answer')) ? 'card' : null;
					},
					{ timeout: 30_000, interval: 250 }
				);
				return s;
			};
			// Card 1: Again by mistake.
			if ((await next()) !== 'card') throw new Error('no first card');
			// Where the session's dock sits (#483; checked against the navigation bar in its own step below).
			dockBoxes = [await boxOf(ctx.cdp, find.named('Show answer'), 'Show answer')].filter(Boolean);
			const first = await cardWord(ctx.cdp);
			if (!first) throw new Error('cannot read the first card');
			await clickNamed(ctx.cdp, 'Show answer');
			await click(ctx.cdp, find.named('Again'));
			seen.push(first);
			// Card 2 is current: go back to card 1 with the on-screen Back button.
			if ((await next()) !== 'card') throw new Error('no second card');
			const second = await cardWord(ctx.cdp);
			if (second === first) throw new Error('the next card is the same word');
			await click(ctx.cdp, find.named('Back to the card graded before'));
			await waitText(ctx.cdp, /Graded Again/);
			if ((await cardWord(ctx.cdp)) !== first) throw new Error('Back did not show the first card again');
			screenshot('core-03-regrade');
			await click(ctx.cdp, find.named('Good'));
			await waitFor('Graded Again to disappear', async () => !/Graded Again/.test(await bodyText(ctx.cdp)), {
				timeout: 15_000
			});
			// Back on the card that was current, unanswered.
			if ((await next()) !== 'card' || (await cardWord(ctx.cdp)) !== second)
				throw new Error('did not return to the second card');
			// The rest: Good each.
			for (let n = 0; n < 8; n++) {
				const s = await next();
				if (s === 'done') break;
				seen.push(await cardWord(ctx.cdp));
				await clickNamed(ctx.cdp, 'Show answer');
				await click(ctx.cdp, find.named('Good'));
			}
			await waitText(ctx.cdp, /Done for now/);
			sessionEnd = Date.now();
			screenshot('core-04-session-done');
			// The server: one review per card plus one replacement that names the review it voids (events/review-replace.json).
			const reviews = await waitFor(
				'the reviews on the server',
				async () => {
					const r = await reviewsOf(B, 'ja');
					return r.length >= WORDS.length + 1 ? r : null;
				},
				{ timeout: 45_000, interval: 1000 }
			);
			const replacements = reviews.filter((r) => r.payload.replaces);
			const replaced = new Set(replacements.map((r) => r.payload.replaces));
			const counted = reviews.filter((r) => !replaced.has(r.id));
			const ids = new Set(reviews.map((r) => r.id));
			if (replacements.length !== 1 || replacements[0].payload.grade !== 3)
				throw new Error(`replacements: ${jsLiteral(replacements.map((r) => r.payload))}`);
			if (ids.size !== reviews.length) throw new Error('a review id appears twice');
			if (
				reviews.length !== WORDS.length + 1 ||
				counted.length !== WORDS.length ||
				new Set(counted.map((r) => r.payload.cardId)).size !== WORDS.length
			)
				throw new Error(`${reviews.length} reviews, ${counted.length} counted`);
			const voided = reviews.find((r) => r.id === replacements[0].payload.replaces);
			if (!voided || voided.payload.grade !== 1 || voided.payload.cardId !== replacements[0].payload.cardId)
				throw new Error('the replaced review is not the Again on the same card');
			num.studyBack = {
				reviews: reviews.length,
				counted: counted.length,
				replacedGrade: voided.payload.grade,
				newGrade: replacements[0].payload.grade
			};
			await click(ctx.cdp, find.named('End session')).catch(() => {});
			return num.studyBack;
		}
	);

	await rec.step(
		'widget: after the session the counts say nothing due, no new card left, a streak of 1',
		async () => {
			// The page's clock is the device's; the counts are taken after the last grade (2 s debounce).
			const end = sessionEnd - 60_000;
			num.widgetAfter = await widgetWhen(
				ctx.cdp,
				'the session’s counts',
				(w) =>
					w.state === 'fresh' &&
					w.counts?.takenAt > end &&
					w.counts.due === 0 &&
					w.counts.fresh === 0 &&
					w.counts.streak === 1
			);
			if (!(num.widgetAfter.counts.staleAt > num.widgetAfter.counts.takenAt))
				throw new Error(`the day's end: ${jsLiteral(num.widgetAfter)}`);
			return num.widgetAfter;
		}
	);

	await rec.step('widget: the shell’s rule (a day that is over is stale), then the counts again', async () => {
		const r = await shellRule(ctx.cdp);
		if (r.stale.state !== 'stale' || r.stale.counts?.workspace !== 'e2e') throw new Error(JSON.stringify(r));
		// Back in the front, the web app sends the counts again.
		await ctx.cdp.eval("document.dispatchEvent(new Event('visibilitychange'))");
		const again = await widgetWhen(
			ctx.cdp,
			'sent again',
			(w) => w.state === 'fresh' && w.counts?.workspace === 'Japanese' && w.counts.streak === 1
		);
		num.widgetRule = { ...r, again };
		return num.widgetRule;
	});

	await rec.step(
		'widget and app shortcuts: Look up and Add a word open Search focused, Study the study sheet',
		async () => {
			num.widgetActions = await actionsOpenScreens(ctx);
			await ctx.cdp.eval("location.assign('/')");
			return num.widgetActions;
		}
	);

	await rec.step('reader: a real tap on a word opens the sheet with its dictionary entry', async () => {
		await ctx.cdp.eval(`location.assign('/reader/book/${B.bookId}/0')`);
		await waitText(ctx.cdp, /私は学校に行きます/, { timeout: 40_000 });
		const cal = await calibrate(ctx.cdp);
		num.touchCalibration = cal;
		const wordPoint = (ch) =>
			ctx.cdp.eval(`(() => {
			const p = [...document.querySelectorAll('p, div, span')].find((e) => e.children.length === 0 && e.textContent.includes('私は学校に行きます'));
			p.scrollIntoView({ block: 'center' });
			const n = document.createTreeWalker(p, NodeFilter.SHOW_TEXT).nextNode();
			const i = n.data.indexOf(${jsLiteral(ch)});
			const r = document.createRange(); r.setStart(n, i); r.setEnd(n, i + 1);
			const b = r.getBoundingClientRect();
			return { x: b.left + b.width / 2, y: b.top + b.height / 2 };
		})()`);
		// The word is scrolled to the middle; tap once its place holds still.
		const at2 = await steady('the word to hold still', () => wordPoint('学'));
		tap(cal, at2);
		const sheet = await waitFor(
			'the lookup sheet',
			() => ctx.cdp.eval(`(() => { const d = ${find.dialog('学校')}; return d ? d.innerText : ''; })()`),
			{ timeout: 20_000, interval: 400 }
		);
		screenshot('core-05-reader-lookup');
		if (!/がっこう/.test(sheet) || !/school/.test(sheet)) throw new Error(`sheet text: ${sheet.slice(0, 200)}`);
		const selection = await ctx.cdp.eval('String(getSelection())');
		return { sheet: sheet.slice(0, 120), selection };
	});

	await rec.step('back button: the lookup sheet closes first, the reader stays', async () => {
		const before = (await where(ctx.cdp)).path;
		back();
		await waitFor('the sheet to close', async () => !(await ctx.cdp.eval(`!!(${find.dialog('学校')})`)), {
			timeout: 10_000,
			interval: 300
		});
		const after = (await where(ctx.cdp)).path;
		if (before !== after) throw new Error(`the page changed from ${before} to ${after}`);
		return { path: after };
	});

	await rec.step(
		'system bars (#483): the bottom bar places and the study dock end above the navigation bar; the status bar is covered',
		async () => {
			const dumpsys = adb(['shell', 'dumpsys', 'window'], { soft: true, timeout: 30_000 });
			const navTop = navigationBarTop(dumpsys);
			const statusBottom = statusBarBottom(dumpsys);
			if (navTop === null) return { skipped: 'dumpsys window names no navigation bar at the bottom' };
			await ctx.cdp.eval("location.assign('/')");
			await waitFor('the bar', () => ctx.cdp.eval(`!!${NAV}`), { timeout: 30_000 });
			const cal = await calibrate(ctx.cdp);
			const barBoxes = await ctx.cdp.eval(
				`[...(${NAV}).querySelectorAll('a, button')].map((a) => { const r = a.getBoundingClientRect(); return { name: 'bar ' + a.textContent.trim(), y: r.top, h: r.height }; })`
			);
			const probe = (token) =>
				ctx.cdp.eval(
					`(() => { const d = document.createElement('div'); d.style.cssText = 'position:fixed;height:var(${token})'; document.body.appendChild(d); const h = d.getBoundingClientRect().height; d.remove(); return h; })()`
				);
			const safeBottom = await probe('--safe-bottom');
			const safeTop = await probe('--safe-top');
			// The top (#483): the page's status bar strip (or the WebView's own start) reaches the status bar's bottom,
			// so nothing scrolls visibly under the clock.
			const coveredTo = Math.round(cal.oy + safeTop * cal.dpr);
			if (statusBottom !== null && coveredTo < statusBottom - cal.dpr)
				throw new Error(
					`the page draws under the status bar: covered to ${coveredTo} px, the status bar ends at ${statusBottom} (safe-top ${safeTop} CSS px, WebView at ${cal.oy})`
				);
			const boxes = [...barBoxes, ...dockBoxes];
			const under = underNavigationBar(boxes, cal, navTop);
			if (under.length > 0)
				throw new Error(
					`under the navigation bar (top ${navTop} px, the page's safe area ${safeBottom} CSS px): ${under.join('; ')}`
				);
			return { navTop, statusBottom, cal, safeBottom, safeTop, checked: boxes.map((b) => b.name) };
		}
	);

	await rec.step(
		'bottom bar: the five places edge to edge above the system bar; a pinned sixth item brings More',
		async () => {
			const barNow = () =>
				ctx.cdp.eval(`(() => {
			const n = ${NAV}; const r = n.getBoundingClientRect();
			return { names: [...n.querySelectorAll('a')].map((a) => a.textContent.trim()), more: !![...n.querySelectorAll('button')].find((b) => b.textContent.trim().startsWith('More')), bottom: r.bottom, innerHeight, width: innerWidth };
		})()`);
			await ctx.cdp.eval("location.assign('/')");
			// The bar is there before the feature switches have loaded (Study, Read and Progress follow them), and the
			// old page's bar can answer before the reload: wait for the five places, as for the pinned bar below.
			let bar;
			try {
				bar = await waitFor(
					'the five places',
					async () => {
						const b = await barNow();
						return b.names.join() === 'Study,Read,Dictionary,Progress,Community' ? b : null;
					},
					{ timeout: 30_000, interval: 300 }
				);
			} catch (err) {
				throw new Error(`bar items: ${jsLiteral(await barNow().catch(() => null))}`, { cause: err });
			}
			if (bar.more) throw new Error(`More with only the five places: ${jsLiteral(bar)}`);
			// Edge to edge: the bar's band reaches the bottom of the viewport (its own padding keeps the items above the
			// system bar), so its bottom is the viewport's within a pixel of rounding either way.
			if (Math.abs(bar.bottom - bar.innerHeight) > 1)
				throw new Error(`the bar does not end at the viewport's bottom: ${bar.bottom} vs ${bar.innerHeight}`);
			screenshot('core-06-home-bar');
			// A place.
			await click(ctx.cdp, barLink('Read'));
			await waitFor('/reader', async () => (await where(ctx.cdp)).path === '/reader', { timeout: 20_000 });
			const current = await ctx.cdp.eval(`(${NAV}).querySelector('a[aria-current=page]')?.textContent.trim()`);
			if (current !== 'Read') throw new Error(`current item: ${current}`);
			// Decks pinned (through the API, as Settings, Layout writes it): six items, so four and More.
			await setBar(ctx, B, ['flashcards']);
			await ctx.cdp.eval("location.assign('/reader')");
			const pinned = await waitFor(
				'the bar with Decks pinned',
				async () => {
					const b = await ctx.cdp.eval(
						`(() => { const n = ${NAV}; return n ? [...n.querySelectorAll('a')].map((a) => a.textContent.trim()).join() : ''; })()`
					);
					return b === 'Decks,Study,Read,Dictionary' ? b : null;
				},
				{ timeout: 30_000, interval: 300 }
			);
			if (!(await barNow()).more) throw new Error('no More button with six items');
			// More opens the sheet with the rest (Progress, Community and the unpinned Study members).
			await click(ctx.cdp, find.named('More', 'nav[aria-label=Main] button'));
			await waitFor(
				'the More sheet',
				() =>
					ctx.cdp.eval(
						`!!(${find.css('dialog[open], [role=dialog]')}) && !!(${find.named('Progress', 'dialog[open] a, [role=dialog] a')})`
					),
				{ timeout: 10_000 }
			);
			screenshot('core-07-more-sheet');
			return { ...bar, current, pinned };
		}
	);

	await rec.step(
		'back button: the More sheet, then the account menu, then the study modal, then history, then the app leaves',
		async () => {
			const trail = [];
			// BACK pressed while a page is still wiring its handlers (a fresh load on the slow emulator) can be lost: settle, and
			// press once more when the overlay is still there after a few seconds (a second press never closes anything twice:
			// the check happens before it).
			const closeByBack = async (finder) => {
				// Inherent pause: the page wires its Back handler (Capacitor's backButton listener) in its own time and the
				// driver sees no signal for it; a BACK before that is lost. The repeat below covers a slower page.
				await sleep(1500);
				back();
				const closed = await waitFor(
					'the overlay to close',
					async () => !(await ctx.cdp.eval(`!!(${finder})`)),
					{ timeout: 5_000, interval: 300 }
				).then(
					() => true,
					() => false
				);
				if (!closed) {
					trail.push(['back-repeated', finder.slice(0, 40)]);
					back();
					await gone(finder);
				}
			};
			const gone = (finder) =>
				waitFor('the overlay to close', async () => !(await ctx.cdp.eval(`!!(${finder})`)), {
					timeout: 10_000,
					interval: 300
				});
			// The More sheet is open: BACK closes it, the page stays.
			back();
			await gone(find.css('dialog[open], [role=dialog]'));
			trail.push(['more-sheet', (await where(ctx.cdp)).path]);
			if ((await where(ctx.cdp)).path !== '/reader')
				throw new Error(`BACK with the sheet open changed the page: ${jsLiteral(trail)}`);
			// The account menu (the avatar in the top bar).
			await clickNamed(ctx.cdp, 'Account menu');
			await waitFor('the menu', () => ctx.cdp.eval(`!!(${find.css('[role=menu]')})`), { timeout: 10_000 });
			back();
			await gone(find.css('[role=menu]'));
			trail.push(['account-menu', (await where(ctx.cdp)).path]);
			if ((await where(ctx.cdp)).path !== '/reader')
				throw new Error(`BACK with the menu open changed the page: ${jsLiteral(trail)}`);
			// The logo goes Home.
			await click(ctx.cdp, LOGO);
			await waitFor('/', async () => (await where(ctx.cdp)).path === '/', { timeout: 15_000 });
			// A dialog: a direct visit to /study opens the study modal over the Study place; BACK closes it and the page
			// stays the Study place.
			await ctx.cdp.eval("location.href = '/study'").catch(() => {});
			await waitFor('the study dialog', () => ctx.cdp.eval(`!!(${find.dialog('Study')})`), { timeout: 30_000 });
			await closeByBack(find.dialog('Study'));
			trail.push(['study-dialog', (await where(ctx.cdp)).path]);
			if ((await where(ctx.cdp)).path !== '/study')
				throw new Error(`BACK with the study modal open changed the page: ${jsLiteral(trail)}`);
			// History: Study -> Decks (pinned) -> Read; BACK twice returns to the page before Decks.
			await waitFor('the bar', () => ctx.cdp.eval(`!!${NAV}`), { timeout: 30_000 });
			await click(ctx.cdp, barLink('Decks'));
			await waitFor('/flashcards', async () => (await where(ctx.cdp)).path === '/flashcards', {
				timeout: 15_000
			});
			await click(ctx.cdp, barLink('Read'));
			await waitFor('/reader', async () => (await where(ctx.cdp)).path === '/reader', { timeout: 15_000 });
			back();
			await waitFor('history back to /flashcards', async () => (await where(ctx.cdp)).path === '/flashcards', {
				timeout: 10_000
			});
			trail.push(['history-1', '/flashcards']);
			back();
			await waitFor(
				'history back to a page before Decks',
				async () => (await where(ctx.cdp)).path !== '/flashcards',
				{ timeout: 10_000 }
			);
			trail.push(['history-2', (await where(ctx.cdp)).path]);
			// BACK until the history is used up: the app must leave to the background (alive, not crashed).
			for (let i = 0; i < 25 && resumedActivity().includes(ctx.PKG); i++) {
				const before = await where(ctx.cdp).catch(() => null);
				back();
				// One BACK is handled once the page moved on in its history or the app left the front.
				await waitFor(
					'BACK to be handled',
					async () =>
						!resumedActivity().includes(ctx.PKG) ||
						(await where(ctx.cdp).catch(() => null))?.href !== before?.href,
					{ timeout: 5000, interval: 250 }
				).catch(() => null);
			}
			const top = resumedActivity();
			const alive = appPid();
			const crashed = /FATAL EXCEPTION[\s\S]{0,300}qinqin/.test(
				adb(['logcat', '-d', '-b', 'crash'], { soft: true })
			);
			if (top.includes(ctx.PKG)) throw new Error(`the app is still in front after BACK presses: ${top}`);
			if (crashed) throw new Error('the app crashed');
			if (!alive) throw new Error('the app process is gone (expected: moved to the background, alive)');
			trail.push(['leave', top]);
			// Bring it back; the page must still be there.
			ctx.cdp.close();
			ctx.launch();
			ctx.cdp = await connectPage(ctx.ORIGIN + '/', { timeout: 60_000 });
			await waitFor('the page after returning', async () => (await bodyText(ctx.cdp)).trim().length > 40, {
				timeout: 30_000
			});
			// Back to the default bar (the five places) for whatever runs next as this learner.
			await setBar(ctx, B, []);
			return trail;
		}
	);

	await offlineDictionary(ctx, B);

	// Last, because the launcher's dialog and the home screen leave the app: the widget on the launcher, for the shots.
	await rec.step(
		'widget: placed on the home screen (Day and Night shots; best effort, the launcher’s dialog)',
		async () => {
			num.widgetHome = await placeWidget(ctx);
			ctx.launch();
			return num.widgetHome;
		}
	);

	rec.numbers.coreErrors = errors.slice(0, 20);
	await rec.step('core: no uncaught page errors during the suite', async () => {
		if (errors.length > 0) throw new Error(errors.slice(0, 5).join(' | '));
	});
}

/** The cards of `entryId` the server holds for `user` in the Japanese workspace, and the reviews of that card. */
async function serverHolds(user, entryId) {
	const pull = await user.api(`/api/sync/pull?v=2&collections=cards&limit=2000&workspace=${user.ws.ja}`);
	const cardId = `c-vocab-${entryId}`;
	const cards = pull.collections.cards.filter((c) => c.id === cardId && c.deletedAt === null).length;
	const reviews = (await reviewsOf(user, 'ja')).filter((r) => r.payload.cardId === cardId).length;
	return { cards, reviews };
}

/** Step 5: the offline path of #455 in airplane mode (the same path as apps/web/e2e/tests/offline-dictionary.spec.ts). */
async function offlineDictionary(ctx, B) {
	const { rec, num } = ctx;
	const PARAGRAPH = '私はパンを食べる。';
	await rec.step('offline dictionaries: keep the sample ja-mini on the device, open a chapter', async () => {
		const hits = await B.api(`/api/search?q=${encodeURIComponent('食べる')}&lang=ja`);
		B.eatId = hits.find((h) => h.written === '食べる')?.id;
		if (!B.eatId) throw new Error('no entry 食べる');
		B.eatBook = await addBook(ctx, B, 'ja', 'パンの本', [PARAGRAPH]);
		await writeLocalStorage(ctx, () =>
			ctx.cdp.eval(
				`localStorage.setItem('qinqin.workspace', ${jsLiteral(String(B.ws.ja))}); location.assign('/settings?tab=data')`
			)
		);
		const keep = find.named('Japanese mini dictionary (sample)', '[role=switch]');
		await waitFor('the keep switch', () => ctx.cdp.eval(`!!(${keep})`), { timeout: 40_000, interval: 500 });
		await click(ctx.cdp, keep);
		// The server builds the offline files at start; the download starts once they are ready.
		const sub = await waitFor(
			'"Kept · size"',
			() =>
				ctx.cdp.eval(
					`(() => { const k = ${keep}; return k && /Kept · /.test(k.textContent) ? k.textContent.trim() : ''; })()`
				),
			{ timeout: 120_000, interval: 1000 }
		);
		screenshot('core-08-dictionary-kept');
		await ctx.cdp.eval(`location.assign('/reader/book/${B.eatBook}/0')`);
		await waitText(ctx.cdp, /私はパンを食べる/, { timeout: 40_000 });
		return { kept: sub, entryId: B.eatId, bookId: B.eatBook };
	});
	if (rec.suiteFailed()) return;

	await rec.step(
		'offline dictionaries: server stopped, a tap in the open chapter matches on the device; Add to deck',
		async () => {
			// Books are not kept offline (#455): the lookup works on text already open. Airplane mode restarts Google Play
			// services on the google_apis image, which kills the app about 20 s later (the shell suite), and the chapter
			// with it; so the open chapter meets a stopped server first, the same failed request the fallback answers.
			await ctx.stopServer();
			const reachable = await fetch(`${ctx.HOST}/healthz`).then(
				() => true,
				() => false
			);
			if (reachable) throw new Error('server still reachable');
			const cal = await calibrate(ctx.cdp);
			const point = () =>
				ctx.cdp.eval(`(() => {
			const p = [...document.querySelectorAll('p, div, span')].find((e) => e.children.length === 0 && e.textContent.includes(${jsLiteral(PARAGRAPH)}));
			p.scrollIntoView({ block: 'center' });
			const n = document.createTreeWalker(p, NodeFilter.SHOW_TEXT).nextNode();
			const i = n.data.indexOf('食');
			const r = document.createRange(); r.setStart(n, i); r.setEnd(n, i + 1);
			const b = r.getBoundingClientRect();
			return { x: b.left + b.width / 2, y: b.top + b.height / 2 };
		})()`);
			tap(cal, await steady('the word to hold still', point));
			const sheet = await waitFor(
				'the offline sheet',
				() => ctx.cdp.eval(`(() => { const d = ${find.dialog('食べる')}; return d ? d.innerText : ''; })()`),
				{ timeout: 20_000, interval: 400 }
			);
			screenshot('core-09-offline-match');
			if (!/Offline match/.test(sheet) || !/to eat/.test(sheet))
				throw new Error(`sheet text: ${sheet.slice(0, 200)}`);
			await click(ctx.cdp, find.named('Add to deck: 食べる'));
			await waitFor(
				'in study',
				() =>
					ctx.cdp.eval(
						`!![...document.querySelectorAll('[aria-label]')].find((x) => x.getAttribute('aria-label') === '食べる is in study')`
					),
				{ timeout: 20_000, interval: 400 }
			);
			return { sheet: sheet.slice(0, 120) };
		}
	);
	if (rec.suiteFailed()) return;

	await rec.step(
		'offline dictionaries: airplane mode on, the app opens from its cache with the card waiting',
		async () => {
			const off = await ctx.airplaneOn();
			const a = off.command;
			// The radios' restart kills the app about 20 s later: wait it out (app.mjs airplaneOn), then start the app cold.
			num.offlineDictGmsRestart = await off.rideOut();
			ctx.cdp.close();
			ctx.cdp = (await ctx.coldStart('offline_dict')).cdp;
			await ctx.cdp.eval("location.assign('/study')");
			// The note says "You're offline / Study works with saved cards" first and switches to the queued line once the
			// outbox is counted, so wait for that line rather than for the first text the note shows.
			let seen = '';
			const note = await waitFor(
				'the waiting card in the offline note',
				async () => {
					seen = await ctx.cdp.eval('document.querySelector("[data-offline-note]")?.innerText ?? ""');
					return /1 new card waiting to be sent/.test(seen) ? seen : null;
				},
				{ timeout: 40_000, interval: 500 }
			).catch(() => {
				throw new Error(`offline note: ${jsLiteral(seen)}`);
			});
			return { airplane: a, onLine: await ctx.cdp.eval('navigator.onLine'), note };
		}
	);

	await rec.step('offline dictionaries: search and the entry answer from the device', async () => {
		await ctx.cdp.eval(`location.assign('/search?q=${encodeURIComponent('食べる')}')`);
		await waitText(ctx.cdp, /Offline results/, { timeout: 40_000 });
		const search = await bodyText(ctx.cdp);
		if (!/to eat/.test(search)) throw new Error(`search: ${search.slice(0, 200)}`);
		screenshot('core-10-offline-results');
		await ctx.cdp.eval(`location.assign('/entry/${B.eatId}')`);
		await waitText(ctx.cdp, /Offline copy/, { timeout: 40_000 });
		screenshot('core-11-offline-copy');
		return { search: search.slice(0, 120) };
	});

	await rec.step('offline dictionaries: study the new card offline', async () => {
		await ctx.cdp.eval("location.assign('/study')");
		await clickNamed(ctx.cdp, 'Start · ', { timeout: 40_000 });
		let graded = 0;
		for (let n = 0; n < 8; n++) {
			const state = await waitFor(
				'a card or the end',
				async () => {
					if (/Done for now/.test(await bodyText(ctx.cdp))) return 'done';
					return (await hasButton(ctx.cdp, 'Show answer')) ? 'card' : null;
				},
				{ timeout: 30_000, interval: 250 }
			);
			if (state === 'done') break;
			if (
				(await ctx.cdp.eval(`(document.querySelector('article')?.innerText || '').includes('食べる')`)) === true
			)
				graded++;
			await clickNamed(ctx.cdp, 'Show answer');
			await click(ctx.cdp, find.named('Good'));
		}
		await waitText(ctx.cdp, /Done for now/);
		if (graded !== 1) throw new Error(`食べる graded ${graded} times`);
		screenshot('core-12-offline-studied');
		return { graded };
	});

	await rec.step(
		'offline dictionaries: back online, the server holds the card once and its review once',
		async () => {
			radiosOn();
			await ctx.startServer();
			await waitFor(
				'"Everything saved offline is sent."',
				async () => /Everything saved offline is sent\./.test(await bodyText(ctx.cdp)),
				{ timeout: 60_000, interval: 1000 }
			).catch(async () => {
				// Not drained by the online event (the app may have been killed by the radios' restart): opening it flushes.
				num.offlineDictDrainedWithoutRestart = false;
				ctx.cdp.close();
				ctx.cdp = (await ctx.coldStart('online_dict')).cdp;
			});
			const held = await waitFor(
				'the card and its review on the server',
				async () => {
					const h = await serverHolds(B, B.eatId);
					return h.cards >= 1 && h.reviews >= 1 ? h : null;
				},
				{ timeout: 60_000, interval: 1000 }
			);
			if (held.cards !== 1 || held.reviews !== 1) throw new Error(`server holds ${jsLiteral(held)}`);
			// A restart sends nothing twice.
			ctx.cdp.close();
			ctx.cdp = (await ctx.coldStart('online_dict_restart')).cdp;
			// The server already held the card and its review, so the open-time flush may have nothing to send and no
			// end to wait for: watch for a second send for RESEND_WINDOW_MS (app.mjs), then count.
			await resendWindow(ctx.cdp);
			const again = await serverHolds(B, B.eatId);
			if (again.cards !== 1 || again.reviews !== 1)
				throw new Error(`after a restart the server holds ${jsLiteral(again)}`);
			num.offlineDictionary = again;
			return again;
		}
	);
}
