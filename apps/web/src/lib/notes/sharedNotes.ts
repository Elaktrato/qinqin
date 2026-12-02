// Shared mnemonics and notes (#332): pure rules of docs/contracts/shared-notes/ (rules.json pins each one).

/** The server's limits a form checks before sending (api.json limits). */
export const SHARED_NOTE_LIMITS = { maxChars: 1000, maxLanguage: 35 } as const;

const LANGUAGE_RE = /^[a-z]{2,3}(-[a-z0-9]{1,8})*$/;
// eslint-disable-next-line no-control-regex
const CONTROL_RE = /[\u0000-\u0008\u000b-\u001f\u007f-\u009f]/;

/** validLanguage: a tag a note may carry. */
export function validLanguage(tag: string): boolean {
	return tag.length <= SHARED_NOTE_LIMITS.maxLanguage && LANGUAGE_RE.test(tag);
}

/**
 * cleanSharedText normalises a note's text as the server does: line breaks become \n, surrounding whitespace goes;
 * null when it is empty, too long (code points) or holds a control character other than \n and \t.
 */
export function cleanSharedText(text: string): string | null {
	const s = text.replace(/\r\n?/g, '\n').trim();
	if (s === '' || Array.from(s).length > SHARED_NOTE_LIMITS.maxChars || CONTROL_RE.test(s)) return null;
	return s;
}

/** orderByLocale puts the notes in the interface language first, keeping the server's order inside each part. */
export function orderByLocale<T extends { language: string }>(notes: readonly T[], locale: string): T[] {
	const base = (tag: string) => tag.split('-')[0];
	const mine = notes.filter((n) => base(n.language) === base(locale));
	return [...mine, ...notes.filter((n) => base(n.language) !== base(locale))];
}

/** copyIntoNote is the personal note after copying a shared note's text: appended after a blank line, or the start. */
export function copyIntoNote(note: string | null, shared: string): string {
	const own = (note ?? '').trimEnd();
	return own === '' ? shared : `${own}\n\n${shared}`;
}
