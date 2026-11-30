// The display form rule: the text an entry is shown and snapshotted as.
// Contract: docs/contracts/frequency/display-form.json; the server's
// lexicon.Entry.DisplayForm implements the same rule (entry bases, starter
// decks, lookup terms). The web applies it itself only where it builds a
// snapshot from a lookup result (the reader popup).

import { isJoyo } from './joyo';

export interface DisplayEntry {
	forms: readonly { text: string; flags?: readonly string[] }[];
	readings: readonly { type: string; value: string; flags?: readonly string[] }[];
	/** The entry's senses in order; only the first one's tags matter (uk). */
	senses?: readonly { tags?: readonly string[] }[];
}

// Rare written forms (JMdict ke_inf): rarely used, outdated, irregular,
// search-only. sK is never shown.
const RARE_FORM = ['rK', 'oK', 'iK', 'sK'];
// The same flags of kana readings (re_inf).
const RARE_READING = ['rk', 'ok', 'ik', 'sk'];

const KANA = /^[ぁ-ゖァ-ヺー]+$/u;

interface Flagged {
	text: string;
	flags: readonly string[];
}

function best(items: readonly Flagged[], rare: readonly string[], hidden: string): string | null {
	const plain = items.find((it) => !it.flags.some((f) => rare.includes(f)));
	if (plain) return plain.text;
	return items.find((it) => !it.flags.includes(hidden))?.text ?? null;
}

function firstSenseUK(entry: DisplayEntry): boolean {
	return (entry.senses?.[0]?.tags ?? []).includes('uk');
}

/** listFormOf: listForm when it is written only in kana and is a kana reading not flagged sk (step 1). */
function listFormOf(
	readings: DisplayEntry['readings'],
	listForm: string | undefined
): string | null {
	if (!listForm || !KANA.test(listForm)) return null;
	const listed = readings.some(
		(r) => r.type === 'kana' && r.value === listForm && !(r.flags ?? []).includes('sk')
	);
	return listed ? listForm : null;
}

/**
 * shownWritten is what a card shows for its entry: the card's snapshot when
 * it is a kana reading of the entry (a starter deck's kana row: いぬ, not 犬;
 * step 1 of the rule with the snapshot as list form), else the server's
 * display form `written` (steps 2-4 already applied; an old 乃 snapshot
 * shows の).
 */
export function shownWritten(
	entry: { written: string; readings: DisplayEntry['readings'] },
	snapshot: string | undefined
): string {
	return listFormOf(entry.readings, snapshot) ?? entry.written;
}

/**
 * displayForm: 1. a list form written only in kana that is one of the
 * entry's kana readings (not search-only); 2. when the first sense is tagged
 * uk, the best kana reading; 3. with a kana reading, when the best written
 * form has a kanji outside the jōyō table (々 is none), the best kana reading
 * (綺麗 → きれい, #350); 4. the best written form, or, with a kana reading,
 * the first later form without a rare flag that writes its 御 as お or ご
 * (晩御飯 → 晩ご飯, #350); 5. the best kana reading (else the first), else the
 * first reading, else ''. Best = the first without a rare flag, else the
 * first that is not search-only.
 */
export function displayForm(entry: DisplayEntry, listForm?: string): string {
	const kana: Flagged[] = entry.readings
		.filter((r) => r.type === 'kana')
		.map((r) => ({ text: r.value, flags: r.flags ?? [] }));
	const listed = listFormOf(entry.readings, listForm);
	if (listed !== null) return listed;
	const bestKana = (): string => best(kana, RARE_READING, 'sk') ?? kana[0].text;
	if (kana.length > 0 && firstSenseUK(entry)) return bestKana();
	const forms = entry.forms.map((f) => ({ text: f.text, flags: f.flags ?? [] }));
	const form = best(forms, RARE_FORM, 'sK');
	if (form !== null) {
		if (kana.length === 0) return form;
		if (!allJoyo(form)) return bestKana();
		return kanaPrefixForm(form, forms);
	}
	if (kana.length > 0) return bestKana();
	return entry.readings[0]?.value ?? '';
}

const HAN = /\p{Script=Han}/u;

/** allJoyo: every kanji of text is a jōyō kanji (々 and non-Han characters do not count). */
function allJoyo(text: string): boolean {
	return [...text].every((ch) => ch === '々' || !HAN.test(ch) || isJoyo(ch));
}

/** kanaPrefixForm: the first form without a rare flag equal to form except that some 御 is お or ご there, else form. */
function kanaPrefixForm(form: string, forms: readonly Flagged[]): string {
	if (!form.includes('御')) return form;
	const want = [...form];
	for (const f of forms) {
		if (f.text === form || f.flags.some((x) => RARE_FORM.includes(x))) continue;
		const got = [...f.text];
		if (got.length !== want.length) continue;
		let prefix = false;
		const same = want.every((ch, i) => {
			if (got[i] === ch) return true;
			if (ch === '御' && (got[i] === 'お' || got[i] === 'ご')) return (prefix = true);
			return false;
		});
		if (same && prefix) return f.text;
	}
	return form;
}

/**
 * readingBeside is the reading a list shows next to a word: its first
 * reading, or nothing when the word is already shown as that reading (こと
 * next to こと says nothing new).
 */
export function readingBeside(written: string, readings: readonly { value: string }[]): string {
	const first = readings[0]?.value ?? '';
	return first === written ? '' : first;
}
