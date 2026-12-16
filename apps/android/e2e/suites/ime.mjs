// IME suite (#37): Chinese and Japanese composition in the places where Enter does something: the search box, a typing
// card and the journal editor (the lookup of a shared or selected text arrives at the search box, so it is the same
// field). The DevTools Input domain stands in for the keyboard: imeSetComposition is the underlined pre-edit text,
// insertText with a composition open commits it, and Enter during composition is sent the way Gboard and Samsung
// send it (key "Process", keyCode 229). Checked: the pre-edit string survives a re-render (the page waits and
// reflows while composing), Enter during composition does nothing, the committed text arrives whole (no lost or
// doubled characters), and Enter after the commit does what it should. The manual keyboards (Gboard Pinyin, Gboard
// Japanese, handwriting) are in docs/superpowers/checklists/android-ime.md.
import { jsLiteral } from '../jsLiteral.mjs';
import { screenshot, sleep, waitFor } from '../lib.mjs';
import { addCards, setCardTypes, useLearner } from './common.mjs';
import {
	bodyText,
	click,
	clickNamed,
	commit,
	compose,
	find,
	focusField,
	imeLog,
	press,
	waitText,
	watchIme,
	where
} from '../page.mjs';

const value = (cdp, finder) => cdp.eval(`(${finder}).value`);
/** Waits (3 s at most) until the field's value passes `ok`, after a commit re-rendered it; the caller checks it again. */
const settled = (cdp, finder, ok) =>
	waitFor('the committed text in the field', async () => ok(await value(cdp, finder)), {
		timeout: 3000,
		interval: 100
	}).catch(() => null);

// The pauses left in this suite are the test itself: a composition is HELD OPEN while time passes (the page reflows,
// the editor autosaves) to show that nothing rewrites the pre-edit text, and after an Enter during composition the
// suite watches for a submit or a check that must NOT come (a negative has no event to wait for). Each says which.

export async function run(ctx) {
	const { rec, num } = ctx;
	const D = ctx.learners.D;

	await rec.step('ime: sign in as the learner, seed one typing card (reverse)', async () => {
		await useLearner(ctx, D);
		await addCards(D, 'ja', [{ kind: 'vocab', written: '学校', reviewedDaysAgo: 30 }], ['reverse']);
		await setCardTypes(D, 'ja', ['reverse']);
		return { ws: D.ws };
	});
	if (rec.suiteFailed()) return;

	await rec.step(
		'ime: search box - Enter during composition does not submit; commit then Enter searches',
		async () => {
			await ctx.cdp.eval("location.assign('/search')");
			const field = find.field('Search entries');
			await waitFor('the search box', () => ctx.cdp.eval(`!!(${field}) && !(${field}).disabled`), {
				timeout: 30_000
			});
			await focusField(ctx.cdp, field);
			await watchIme(ctx.cdp);
			await compose(ctx.cdp, 'gakkou');
			await sleep(1200); // held open: the page reflows meanwhile (workspace, widgets): the pre-edit text must stay
			const composing = await value(ctx.cdp, field);
			await press(ctx.cdp, 'Enter', { vk: 229 });
			await compose(ctx.cdp, 'がっこう');
			await press(ctx.cdp, 'Enter', { vk: 229 });
			await sleep(700); // observation window: a submit that must not come
			const w = await where(ctx.cdp);
			if (/q=/.test(w.search)) throw new Error(`Enter during composition submitted the search: ${w.href}`);
			const midLog = await imeLog(ctx.cdp);
			if (midLog.some((e) => e.t === 'compositionend')) {
				// DevTools' synthetic composition may be committed by the emulator's busy event loop: record it and let the
				// commit below start from an empty field (a real IME keeps the composition open until the person commits).
				num.imeSearchEarlyEnd = midLog;
				await ctx.cdp.eval(
					`(() => { const f = ${field}; f.value = ''; f.dispatchEvent(new Event('input', { bubbles: true })); })()`
				);
			}
			await commit(ctx.cdp, '学校');
			await settled(ctx.cdp, field, (v) => v === '学校');
			const committed = await value(ctx.cdp, field);
			if (committed !== '学校')
				throw new Error(`committed text is "${committed}" (composing was "${composing}")`);
			if (/q=/.test((await where(ctx.cdp)).search))
				throw new Error('committing a candidate submitted the search');
			await press(ctx.cdp, 'Enter');
			await waitFor('the search URL', async () => /q=/.test((await where(ctx.cdp)).search), { timeout: 15_000 });
			await waitText(ctx.cdp, /school/);
			screenshot('ime-01-search');
			// Enter immediately after a commit (no sleep): Gboard finishes a composition and sends a plain Enter within
			// milliseconds, and that Enter (keyCode 13) must search, not be swallowed as part of the composition.
			await ctx.cdp.eval(`(() => { const f = ${field}; f.focus(); f.select(); })()`);
			await commit(ctx.cdp, '先生');
			await press(ctx.cdp, 'Enter');
			await waitFor(
				'the search URL for the immediate Enter',
				async () => decodeURIComponent((await where(ctx.cdp)).search).includes('先生'),
				{ timeout: 15_000 }
			);
			num.imeSearchImmediateEnter = true;
			const log = await imeLog(ctx.cdp);
			num.imeSearch = {
				composing,
				committed,
				events: log.map((e) => e.t + (e.isComposing === undefined ? '' : `:${e.isComposing}`))
			};
			return num.imeSearch;
		}
	);

	await rec.step('ime: typing card - Enter during composition does not check; commit then Enter checks', async () => {
		await ctx.cdp.eval("location.assign('/study')");
		await waitFor('the study dialog', () => ctx.cdp.eval(`!!(${find.dialog('Study')})`), { timeout: 40_000 });
		// The deck switches Reverse on, and an opt-in kind starts CHECKED (setupKinds): clicking it would uncheck it and
		// the session would serve the Recognise card. Put each kind in the wanted state instead of toggling blindly:
		// Reverse on, Vocab off. Since #358 the kinds are switch rows (`button[role=switch]`, aria-checked) under "Mix
		// in", no longer `label.chip` checkboxes. They are disabled until the saved setup is known; the last checked
		// kind stays disabled (locked), so a switch already in the wanted state is never clicked.
		const scope = '[role=dialog] [role=switch], dialog[open] [role=switch]';
		await waitFor(
			'the study setup (a card-kind switch enabled)',
			() => ctx.cdp.eval(`[...document.querySelectorAll(${jsLiteral(scope)})].some((x) => !x.disabled)`),
			{ timeout: 40_000, interval: 300 }
		);
		for (const [name, want] of [
			['Reverse', true],
			['Vocab', false]
		]) {
			const chip = find.switch(name, scope);
			await waitFor(`the ${name} switch`, () => ctx.cdp.eval(`!!(${chip})`), { timeout: 40_000 });
			const checked = async () => (await ctx.cdp.eval(`(${chip}).getAttribute('aria-checked')`)) === 'true';
			if ((await checked()) !== want) {
				await click(ctx.cdp, chip);
				await waitFor(
					`the ${name} chip to be ${want ? 'checked' : 'unchecked'}`,
					async () => (await checked()) === want,
					{ timeout: 10_000 }
				);
			}
		}
		await clickNamed(ctx.cdp, 'Start · ', { timeout: 40_000 });
		const field = find.field('Type the word');
		// The step must really run: a missing typing field is a failure (it used to be recorded as ran:false and pass).
		await waitFor(
			'the typing card (a Reverse card with a "Type the word" field)',
			() => ctx.cdp.eval(`!!(${field})`),
			{ timeout: 30_000 }
		);
		await focusField(ctx.cdp, field);
		await watchIme(ctx.cdp);
		await compose(ctx.cdp, 'gakkou');
		await sleep(800); // held open: the card re-renders meanwhile; the pre-edit text must stay
		await press(ctx.cdp, 'Enter', { vk: 229 });
		await compose(ctx.cdp, 'がっこう');
		await press(ctx.cdp, 'Enter', { vk: 229 });
		await sleep(600); // observation window: a check that must not come
		let text = await bodyText(ctx.cdp);
		if (/Correct|Not quite/.test(text))
			throw new Error(`the card was checked during composition: ${text.slice(0, 200)}`);
		if ((await imeLog(ctx.cdp)).some((e) => e.t === 'compositionend')) {
			// As in the search step: the emulator may commit the synthetic composition early; start the commit from an empty field.
			num.imeTypingEarlyEnd = true;
			await ctx.cdp.eval(
				`(() => { const f = ${field}; f.value = ''; f.dispatchEvent(new Event('input', { bubbles: true })); })()`
			);
		}
		await commit(ctx.cdp, '学校');
		const typed = await value(ctx.cdp, field);
		if (typed !== '学校') throw new Error(`typed text is "${typed}"`);
		// Enter immediately after the commit (no sleep): a genuine Enter (keyCode 13) right after compositionend must check.
		await press(ctx.cdp, 'Enter');
		await waitText(ctx.cdp, /Correct/, { timeout: 15_000 });
		screenshot('ime-02-typing-card');
		return { typed, imeEvents: (await imeLog(ctx.cdp)).length };
	});

	await rec.step(
		'ime: journal editor - composition keeps its text, Enter during composition adds no line break, the text is saved whole',
		async () => {
			await ctx.cdp.eval("location.assign('/journal/new')");
			const field = find.field('Entry');
			await waitFor('the editor', () => ctx.cdp.eval(`!!(${field})`), { timeout: 30_000 });
			await focusField(ctx.cdp, field);
			await watchIme(ctx.cdp);
			await compose(ctx.cdp, 'jintian');
			await sleep(1000); // held open: the editor re-renders meanwhile
			await press(ctx.cdp, 'Enter', { vk: 229 });
			await commit(ctx.cdp, '今天');
			await settled(ctx.cdp, field, (v) => v.endsWith('今天'));
			await compose(ctx.cdp, 'wo');
			await sleep(1500); // held open: the editor autosaves while the composition is open; it must not rewrite the field
			const during = await value(ctx.cdp, field);
			await press(ctx.cdp, 'Enter', { vk: 229 });
			await commit(ctx.cdp, '我');
			await settled(ctx.cdp, field, (v) => v.endsWith('我'));
			await compose(ctx.cdp, 'qu');
			await commit(ctx.cdp, '去了学校。');
			await settled(ctx.cdp, field, (v) => v === '今天我去了学校。');
			const text = await value(ctx.cdp, field);
			if (text !== '今天我去了学校。')
				throw new Error(`the editor holds ${jsLiteral(text)} (during composition: ${jsLiteral(during)})`);
			await waitText(ctx.cdp, /Saved/, { timeout: 20_000 });
			const saved = await waitFor(
				'the entry on the server',
				async () => {
					for (const ws of Object.values(D.ws)) {
						const list = await D.api(`/api/journal/entries?workspace=${ws}`);
						const hit = list.find((e) => e.text === '今天我去了学校。');
						if (hit) return hit;
					}
					return null;
				},
				{ timeout: 30_000, interval: 1000 }
			);
			screenshot('ime-03-journal');
			return { during, text, savedId: saved.id };
		}
	);
}
