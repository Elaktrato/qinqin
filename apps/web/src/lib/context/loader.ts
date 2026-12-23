// Loader: one per-session cache of server answers by key (record 0009). A loaded answer is kept until clear;
// concurrent callers of one key share one request; an error is not kept, so the next call asks again. An answer
// that arrives after clear (the session ended, or the cache was reset) is handed to its callers but not kept.

/** A per-session cache of answers by key: concurrent callers share one request, errors are not kept. */
export class Loader<K, V> {
	private readonly loaded = new Map<K, V>();
	private readonly inFlight = new Map<K, Promise<V>>();

	/** load answers the kept value of key, the request already under way, or starts fetch and keeps its result. */
	load(key: K, fetch: () => Promise<V>): Promise<V> {
		if (this.loaded.has(key)) return Promise.resolve(this.loaded.get(key) as V);
		const pending = this.inFlight.get(key);
		if (pending !== undefined) return pending;
		const promise = fetch().then(
			(value) => {
				if (this.inFlight.get(key) === promise) {
					this.inFlight.delete(key);
					this.loaded.set(key, value);
				}
				return value;
			},
			(error: unknown) => {
				if (this.inFlight.get(key) === promise) this.inFlight.delete(key);
				throw error;
			}
		);
		this.inFlight.set(key, promise);
		return promise;
	}

	/** peek answers the kept value of key, or undefined (nothing loaded yet, or still loading). */
	peek(key: K): V | undefined {
		return this.loaded.get(key);
	}

	/** forget drops one key: the next load asks again; a request under way is handed to its callers but not kept. */
	forget(key: K): void {
		this.loaded.delete(key);
		this.inFlight.delete(key);
	}

	/** clear forgets everything (the session end). */
	clear(): void {
		this.loaded.clear();
		this.inFlight.clear();
	}
}
