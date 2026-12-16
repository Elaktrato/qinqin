// A value written into JavaScript source that the driver evaluates in the page (CDP Runtime.evaluate). JSON.stringify
// gives a valid literal; the characters that could still end a surrounding context (`<`, `>`, `/` for an inline
// script, U+2028 and U+2029 for older engines) are escaped too, so the text is safe wherever it lands. The driver's
// values are its own fixed strings, never page input, but a literal written into code is escaped either way.
const UNSAFE = /[<>/\u2028\u2029]/g;

/** jsLiteral: `value` as a JavaScript literal, safe to place in generated code. */
export const jsLiteral = (/** @type {unknown} */ value) =>
	(JSON.stringify(value) ?? 'undefined').replace(
		UNSAFE,
		(c) => `\\u${c.charCodeAt(0).toString(16).padStart(4, '0')}`
	);
