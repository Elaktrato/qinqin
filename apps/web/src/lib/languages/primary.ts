/**
 * primaryLanguage is the lower-case primary subtag of a language tag: `zh` of `zh-TW`, `pt` of ` PT_pt`; "" for "".
 * Language checks compare this, so `pt-PT`, `pt` and `PT` are one language.
 */
export function primaryLanguage(code: string): string {
	return code.trim().toLowerCase().split(/[-_]/)[0] ?? '';
}
