// Contract fixtures on the web side (#419, docs/contracts/README.md): a module's function is called with fetch
// answering a fixture's answer, and each answer's members are compared with the module's type.
//
//   const fetchMock = answerWith(fx.search.answer);
//   const hits = await search('zh', 'hao');
//   expect(keys(hits[0])).toEqual(members<SearchHit>({ id: true, …, glosses: true }, ['updatedAt']));

import { vi } from 'vitest';

/**
 * A type as an imported JSON fixture reads: TypeScript widens the fixture's strings to `string` (and numbers, booleans),
 * so a member typed `'word' | 'character'` is compared as a string; assign the fixture to `Wire<T>` to check every
 * member and its JSON type at compile time, and check the union's values at run time. A string map reads as a map
 * of optional members (TypeScript merges `{}` and `{gb: '1'}` of two array elements into optional members).
 */
export type Wire<T> = T extends string
	? string
	: T extends number
		? number
		: T extends boolean
			? boolean
			: T extends readonly (infer U)[]
				? Wire<U>[]
				: T extends object
					? string extends keyof T
						? { [key: string]: Wire<T[keyof T]> | undefined }
						: { [K in keyof T]: Wire<T[K]> }
					: T;

/** The sorted member names of an answer object. */
export const keys = (o: object): string[] => Object.keys(o).sort();

/**
 * The members an answer object must have, sorted: every member of the type marked `true` (present in this answer;
 * `false`: declared, optional and absent here), plus the members the server sends and the client does not read
 * (`types.ts`: only the fields the web client reads are declared). The record lists every member of `T`, so a
 * member added to the type without the fixture fails to compile.
 */
export function members<T>(declared: Record<keyof T, boolean>, unread: readonly string[] = []): string[] {
	const present = Object.entries(declared)
		.filter(([, here]) => here)
		.map(([name]) => name);
	return [...present, ...unread].sort();
}

/** Stubs fetch with one JSON answer per call, in order (the last repeats); returns the mock to read the requests. */
export function answerWith(...bodies: unknown[]) {
	let call = 0;
	const fetchMock = vi.fn(async () => {
		const body = bodies[Math.min(call++, bodies.length - 1)];
		return body === undefined
			? new Response(null, { status: 204 })
			: new Response(JSON.stringify(body), { status: 200, headers: { 'content-type': 'application/json' } });
	});
	vi.stubGlobal('fetch', fetchMock);
	return fetchMock;
}

/** The method and the parsed URL of request `n` of a fetch mock. */
export function requestOf(
	fetchMock: ReturnType<typeof answerWith>,
	n = 0
): { method: string; url: URL; body: unknown } {
	const [input, init] = (fetchMock.mock.calls[n] ?? []) as unknown as [RequestInfo | URL, RequestInit | undefined];
	const raw = init?.body;
	return {
		method: init?.method ?? 'GET',
		url: new URL(String(input), 'http://localhost'),
		body: typeof raw === 'string' ? JSON.parse(raw) : raw
	};
}
