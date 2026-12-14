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
