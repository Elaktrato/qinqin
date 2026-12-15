// The api() calls of the web app, read from the source (#458): the answer type, the route the call names (its
// second type argument), the path and the method it sends. apiRoutes.test.ts holds each named route to the call's
// path and method, and makes a call name its route once the generated types know it.

/** One api<...>(...) call. */
export interface ApiCall {
	file: string;
	line: number;
	/** The answer type as written. */
	answer: string;
	/** The route the call names ('GET /api/lookup'), or null. */
	route: string | null;
	/** The path with each `${...}` as `{}` and without the query, or null when it is not a literal. */
	path: string | null;
	/** The method the call sends (options.method, else POST with a body, GET without), or null when unknown. */
	method: string | null;
	/** Offsets in the file: the type arguments' text runs from typeStart to typeEnd (exclusive). */
	typeStart: number;
	typeEnd: number;
}

/** The index of the bracket that closes the one at start (one of `<(` `{[`), skipping strings. */
function closing(src: string, start: number): number {
	const open = src[start];
	const close = { '<': '>', '(': ')', '{': '}', '[': ']' }[open];
	if (!close) throw new Error(`no bracket at ${start}`);
	let depth = 0;
	for (let i = start; i < src.length; i++) {
		const c = src[i];
		if (c === "'" || c === '"' || c === '`') {
			i = stringEnd(src, i);
			continue;
		}
		// An arrow's '>' inside type arguments is not a closing bracket.
		if (open === '<' && c === '>' && src[i - 1] === '=') continue;
		if (c === open) depth++;
		else if (c === close && --depth === 0) return i;
	}
	return -1;
}

/** The index of the quote that ends the string starting at start (template substitutions skipped). */
function stringEnd(src: string, start: number): number {
	const q = src[start];
	for (let i = start + 1; i < src.length; i++) {
		if (src[i] === '\\') {
			i++;
		} else if (q === '`' && src[i] === '$' && src[i + 1] === '{') {
			i = closing(src, i + 1);
		} else if (src[i] === q) {
			return i;
		}
	}
	return src.length;
}

/** Splits text at its top-level commas. */
function topLevel(text: string): string[] {
	const parts: string[] = [];
	let start = 0;
	for (let i = 0; i < text.length; i++) {
		const c = text[i];
		if (c === "'" || c === '"' || c === '`') i = stringEnd(text, i);
		else if ('<({['.includes(c)) {
			const end = closing(text, i);
			if (end < 0) break;
			i = end;
		} else if (c === ',') {
			parts.push(text.slice(start, i));
			start = i + 1;
		}
	}
	parts.push(text.slice(start));
	return parts.map((p) => p.trim()).filter((p) => p !== '');
}

/** A literal path as a pattern: `${...}` as `{}`, without the query; null for any other expression. */
export function literalPath(expr: string): string | null {
	const m = /^(['`])([\s\S]*)\1$/.exec(expr.trim());
	if (!m) return null;
	let path = m[2];
	if (m[1] === '`') {
		let out = '';
		for (let i = 0; i < path.length; i++) {
			if (path[i] === '$' && path[i + 1] === '{') {
				const end = closing(path, i + 1);
				out += '{}';
				i = end;
			} else out += path[i];
		}
		path = out;
	}
	return path.split('?')[0];
}

/** The method of an options object literal; null when the options are not a literal. */
export function methodOf(options: string | undefined): string | null {
	if (options === undefined) return 'GET';
	const text = options.trim();
	if (!text.startsWith('{')) return null;
	const members = topLevel(text.slice(1, -1));
	let method: string | null = null;
	let body = false;
	for (const m of members) {
		const mm = /^method\s*:\s*'([A-Z]+)'$/.exec(m);
		if (mm) method = mm[1];
		else if (/^method\b/.test(m)) return null; // a method from a variable
		if (/^body\b/.test(m)) body = true;
		if (m.startsWith('...')) return null;
	}
	return method ?? (body ? 'POST' : 'GET');
}

/** src with its comments blanked (same length, so offsets and lines stay), strings kept. */
export function blankComments(src: string): string {
	let out = '';
	for (let i = 0; i < src.length; i++) {
		const c = src[i];
		if (c === "'" || c === '"' || c === '`') {
			const end = stringEnd(src, i);
			out += src.slice(i, end + 1);
			i = end;
		} else if (c === '/' && src[i + 1] === '/') {
			const end = src.indexOf('\n', i);
			const stop = end < 0 ? src.length : end;
			out += ' '.repeat(stop - i);
			i = stop - 1;
		} else if (c === '/' && src[i + 1] === '*') {
			const end = src.indexOf('*/', i + 2);
			const stop = end < 0 ? src.length : end + 2;
			out += src.slice(i, stop).replace(/[^\n]/g, ' ');
			i = stop - 1;
		} else out += c;
	}
	return out;
}

/**
 * The api<...>(...) calls of one file, `deps.api<...>(...)` included (comments and the declaration of api itself
 * left out).
 */
export function apiCalls(file: string, text: string): ApiCall[] {
	const out: ApiCall[] = [];
	const src = blankComments(text);
	const re = /(?<![\w$])api</g;
	for (let m = re.exec(src); m; m = re.exec(src)) {
		if (/function\s*$/.test(src.slice(Math.max(0, m.index - 12), m.index))) continue;
		const lt = m.index + 3;
		const gt = closing(src, lt);
		if (gt < 0 || src[gt + 1] !== '(') continue;
		const close = closing(src, gt + 1);
		if (close < 0) continue;
		const types = topLevel(src.slice(lt + 1, gt));
		const args = topLevel(src.slice(gt + 2, close));
		const route = types[1] ? (/^'([^']+)'$/.exec(types[1])?.[1] ?? types[1]) : null;
		out.push({
			file,
			line: src.slice(0, m.index).split('\n').length,
			answer: types[0] ?? '',
			route,
			path: args[0] === undefined ? null : literalPath(args[0]),
			method: methodOf(args[1]),
			typeStart: lt + 1,
			typeEnd: gt
		});
	}
	return out;
}

/** The route patterns that answer JSON, read from the generated file's ApiAnswers. */
export function answerRoutes(generated: string): string[] {
	const start = generated.indexOf('export interface ApiAnswers {');
	const end = generated.indexOf('\n}\n', start);
	return [...generated.slice(start, end).matchAll(/^\t'([A-Z]+ [^']+)':/gm)].map((m) => m[1]);
}

/** A route pattern with each {name} as {}. */
export function patternKey(route: string): string {
	return route.replace(/\{[^}]+\}/g, '{}');
}

/**
 * The routes a call's method and path match: the path as a pattern, or with a trailing `{}` that is the query
 * (`/api/shared-decks${qs}`) taken off.
 */
export function matchingRoutes(routes: string[], method: string, path: string): string[] {
	const want = new Set([patternKey(`${method} ${path}`)]);
	// `/api/x${qs}` ends in the query; `/api/x/${id}` in a path segment.
	if (path.endsWith('{}') && !path.endsWith('/{}')) want.add(patternKey(`${method} ${path.slice(0, -2)}`));
	return routes.filter((r) => want.has(patternKey(r)));
}
