// Copying what the reader selected (the phone's selection bar, the selection popup): the text as it reads, without
// the furigana or other ruby text that Range.toString() would put after each word, with a blank line between
// paragraphs ([data-p]). Put on the clipboard with the Clipboard API where the page may use it; elsewhere (an http
// page in the Android shell, an old WebView) with the selection still on the page, through the old copy command.

const RUBY = 'rt, rp';

/** copyTextOf is the text of `range` as it reads: no ruby text, paragraphs ([data-p]) a blank line apart. */
export function copyTextOf(range: Range): string {
	const fragment = range.cloneContents();
	for (const ruby of fragment.querySelectorAll(RUBY)) ruby.remove();
	const paragraphs = fragment.querySelectorAll('[data-p]');
	if (paragraphs.length === 0) return (fragment.textContent ?? '').trim();
	return Array.from(paragraphs, (p) => (p.textContent ?? '').trim())
		.filter((text) => text !== '')
		.join('\n\n');
}

/** copyText puts `text` on the clipboard; false when neither way worked. */
export async function copyText(text: string): Promise<boolean> {
	if (text === '') return false;
	try {
		if (typeof navigator !== 'undefined' && typeof navigator.clipboard?.writeText === 'function') {
			await navigator.clipboard.writeText(text);
			return true;
		}
	} catch {
		// Not allowed here (no secure context, no permission): the copy command below.
	}
	return legacyCopy(text);
}

// The copy command copies the document's selection: a hidden field holds the text while it runs, and the page's
// own selection comes back afterwards.
function legacyCopy(text: string): boolean {
	if (typeof document === 'undefined' || typeof document.execCommand !== 'function') return false;
	const selection = window.getSelection();
	const kept = selection && selection.rangeCount > 0 ? selection.getRangeAt(0).cloneRange() : null;
	const field = document.createElement('textarea');
	field.value = text;
	field.setAttribute('readonly', '');
	field.style.position = 'fixed';
	field.style.opacity = '0';
	field.style.pointerEvents = 'none';
	field.style.top = '0';
	const focused = document.activeElement instanceof HTMLElement ? document.activeElement : null;
	document.body.append(field);
	field.focus({ preventScroll: true });
	field.select();
	// iOS selects a read-only field only this way.
	field.setSelectionRange(0, text.length);
	let ok: boolean;
	try {
		ok = document.execCommand('copy');
	} catch {
		ok = false;
	}
	field.remove();
	focused?.focus({ preventScroll: true });
	if (kept && selection) {
		selection.removeAllRanges();
		selection.addRange(kept);
	}
	return ok;
}
