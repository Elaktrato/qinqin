// Comparing a hand-written API type with the generated one (#458, apiTypes.ts): the same members at every depth,
// arrays alike, the same members nullable (a Go pointer) and the same members optional (`omitempty`). A hand type
// may narrow a string or a number to a union of literals (the Go type cannot say which values occur); that alone
// does not count as a difference. A boolean stays as written: `true` alone does not read a Go bool.

/**
 * T with every string and number widened, keeping null, undefined, which members are optional and a tuple's length
 * (a Go array comes out as a tuple; a tuple type does not read a Go slice).
 */
export type Shape<T> = T extends readonly (infer U)[]
	? number extends T['length']
		? Shape<U>[]
		: { [K in keyof T]: Shape<T[K]> }
	: T extends string
		? string
		: T extends number
			? number
			: T extends boolean
				? T
				: unknown extends T
					? unknown
					: T extends (...args: never[]) => unknown
						? never
						: T extends object
							? { [K in keyof T]: Shape<T[K]> }
							: T;

/** true when A and B are the same type (not merely assignable). */
export type Same<A, B> = (<X>() => X extends A ? 1 : 2) extends <X>() => X extends B ? 1 : 2 ? true : false;

/** Holds only for true: `const _: Holds<SameShape<A, B>> = true` fails the type check otherwise. */
export type Holds<T extends true> = T;

/** true when the hand type H has the shape of the generated type G. */
export type SameShape<H, G> = Same<Shape<H>, Shape<G>>;

/**
 * Shape<T> with every unknown (a json.RawMessage or an interface on the Go side) read as never: an untyped Go value
 * fits whatever the web reads it as.
 */
export type LooseShape<T> = unknown extends T
	? never
	: T extends readonly (infer U)[]
		? number extends T['length']
			? LooseShape<U>[]
			: { [K in keyof T]: LooseShape<T[K]> }
		: T extends string
			? string
			: T extends number
				? number
				: T extends boolean
					? T
					: T extends object
						? { [K in keyof T]: LooseShape<T[K]> }
						: T;

/**
 * true when a call may read the generated answer G as T: every answer Go can send is a T, literals widened (#458).
 * T may leave members out, make them optional or nullable, or be void (the call reads no answer) or unknown (it
 * decodes the answer itself), but not never; it may not need a member Go does not always send, nor a non-null value
 * Go can send as null. When G is a union, T reads every alternative (a 204 among them only if T allows void).
 */
export type AnswerFits<T, G> = [T] extends [never]
	? false
	: unknown extends T
		? true
		: [T] extends [void]
			? true
			: [LooseShape<G>] extends [Shape<T>]
				? true
				: false;

/**
 * AnswerFits for a route whose answer is one of several by what the request asks (a preview or an import): T reads
 * at least one alternative, the one the call's request asks for.
 */
export type AnswerFitsOne<T, G> = [T] extends [never]
	? false
	: unknown extends T
		? true
		: [T] extends [void]
			? true
			: true extends (G extends unknown ? ([LooseShape<G>] extends [Shape<T>] ? true : false) : never)
				? true
				: false;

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
				: [H, G] extends [object, object]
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
