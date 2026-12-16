import { describe, expect, it } from 'vitest';
import { jsLiteral } from './jsLiteral.mjs';

describe('jsLiteral', () => {
	it('gives a literal that evaluates back to the value, with nothing that could end a surrounding context', () => {
		const separators = String.fromCharCode(0x2028) + String.fromCharCode(0x2029);
		const text = `a</script>"'${separators}`;
		const literal = jsLiteral(text);
		expect(literal).not.toMatch(/[<>/]/);
		for (const c of separators) expect(literal.includes(c)).toBe(false);
		expect(new Function(`return ${literal};`)()).toBe(text);
		expect(jsLiteral(3)).toBe('3');
		expect(jsLiteral(undefined)).toBe('undefined');
	});
});
