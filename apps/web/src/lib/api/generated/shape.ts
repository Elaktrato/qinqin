// Comparing a hand-written API type with the generated one (#458, apiTypes.ts): the same members at every depth,
// arrays alike, the same members nullable (a Go pointer) and the same members optional (`omitempty`). A hand type
// may narrow a string or a number to a union of literals (the Go type cannot say which values occur); that alone
// does not count as a difference.

/** T with every string and number widened, keeping null, undefined and which members are optional. */
export type Shape<T> = T extends readonly (infer U)[]
	? Shape<U>[]
	: T extends string
		? string
		: T extends number
			? number
			: T extends boolean
				? boolean
				: unknown extends T
					? unknown
					: T extends object
						? { [K in keyof T]: Shape<T[K]> }
						: T;

/** true when A and B are the same type (not merely assignable). */
export type Same<A, B> = (<X>() => X extends A ? 1 : 2) extends <X>() => X extends B ? 1 : 2 ? true : false;

/** Holds only for true: `const _: Holds<SameShape<A, B>> = true` fails the type check otherwise. */
export type Holds<T extends true> = T;

/** true when the hand type H has the shape of the generated type G. */
export type SameShape<H, G> = Same<Shape<H>, Shape<G>>;

/** Shape<T> with every unknown (a json.RawMessage or an interface on the Go side) read as any: it fits any type. */
export type LooseShape<T> = unknown extends T
	? // eslint-disable-next-line @typescript-eslint/no-explicit-any -- an untyped Go value fits whatever the web reads it as
		any
	: T extends readonly (infer U)[]
		? LooseShape<U>[]
		: T extends string
			? string
			: T extends number
				? number
				: T extends boolean
					? boolean
					: T extends object
						? { [K in keyof T]: LooseShape<T[K]> }
						: T;

/**
 * true when a call may read the generated answer G as T: the answer Go sends is a T, literals widened (#458).
 * T may leave members out, make them optional or nullable, or be void (the call reads no answer) or unknown (it
 * decodes the answer itself); it may not need a member Go does not always send, nor a non-null value Go can send
 * as null.
 */
export type AnswerFits<T, G> = unknown extends T
	? true
	: [T] extends [void]
		? true
		: null extends G
			? null extends T
				? FitsSome<T, NonNullable<G>>
				: false
			: FitsSome<T, G>;

type FitsSome<T, G> = true extends FitsOne<T, G> ? true : false;

/**
 * true for each alternative of G that T reads. A route whose Go answer is a union answers one alternative per kind
 * of request (a preview or an import), and a call reads the one its request asks for.
 */
type FitsOne<T, G> = G extends unknown ? ([LooseShape<G>] extends [Shape<T>] ? true : false) : never;

/** The required members of T. */
type RequiredKeys<T> = { [K in keyof T]-?: object extends Pick<T, K> ? never : K }[keyof T];

/**
 * Where the web's type H cannot read the generated answer G, for the type error of a call whose answer type does
 * not fit: per member of H, what Go sends instead.
 */
export type Differences<H, G> =
	AnswerFits<H, G> extends true
		? never
		: null extends G
			? null extends H
				? Differences<NonNullable<H>, NonNullable<G>>
				: 'Go can send null'
			: [H] extends [readonly (infer A)[]]
				? [G] extends [readonly (infer B)[]]
					? { '[]': Differences<A, B> }
					: { here: Shape<H>; go: Shape<G> }
				: [H, G] extends [Record<string, unknown>, Record<string, unknown>]
					? MemberDifferences<H, G>
					: { here: Shape<H>; go: Shape<G> };

type MemberDifferences<H, G> = {
	[
		K in keyof H as K extends keyof G
			? AnswerFits<Pick<H, K>, Pick<G, K>> extends true
				? never
				: K
			: K extends RequiredKeys<H>
				? K
				: never
	]: K extends keyof G
		? K extends RequiredKeys<H>
			? K extends RequiredKeys<G>
				? Differences<H[K], G[K]>
				: 'optional in Go'
			: Differences<H[K], G[K]>
		: 'not in the Go answer';
};
