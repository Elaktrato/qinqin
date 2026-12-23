// The session's eligibility index (#288, docs/contracts/cards/eligibility.json):
// per entry, the companion kinds the server says a study session can make of it
// (POST /api/study/eligibility). Planning reads it as `skip` — the
// `kind:entryId` keys it rules out — so a count never promises a word salad,
// writing, tone, reverse, cloze, listening or dictation card the session would drop when shown. An entry it
// does not know (not asked yet, or the request failed) is ruled out of nothing:
// it is planned as before and checked when shown. A drop when shown rules the
// kind out for the rest of the session (it replaces the per-tab memory of
// ineligible words). Owned by the session (record 0009): a sign-out forgets it.

import type { StudyCardKind } from '#lib/studycore/types.ts';

/** The kinds the server decides, in kind order. */
export const SERVER_KINDS = [
	'sentence',
	'writing',
	'tone',
	'reverse',
	'cloze',
	'listening',
	'dictation',
	'speaking'
] as const;
export type ServerKind = (typeof SERVER_KINDS)[number];

/** Entries are asked again after this long (a pack or a sentence may have arrived). */
export const ELIGIBILITY_TTL_MS = 10 * 60_000;
/** Ids per request (the route's cap). */
export const ELIGIBILITY_BATCH = 500;
/** Requests in flight at once. */
const PARALLEL = 2;

export interface EligibilityDeps {
	/** One request: the kinds of each asked id (an absent id has none). */
	fetch(ids: number[]): Promise<Record<string, readonly string[]>>;
	now(): number;
	/**
	 * The answers kept on the device for the user (#485): read once (null while the user is not known yet), written
	 * after each answer. A start plans with them at once (as answers older than the time to live: asked again
	 * behind). Absent: nothing is kept.
	 */
	kept?: { read(): unknown; write(value: KeptEligibility): void };
}

/** The kept answers: per entry, the kinds it can make (a bit per SERVER_KINDS) and when the server said so. */
export interface KeptEligibility {
	version: 1;
	rows: [entryId: number, kinds: number, at: number][];
}

/** The kept rows of a stored value, or [] (an unreadable value is no value). */
export function parseKeptEligibility(value: unknown): KeptEligibility['rows'] {
	if (typeof value !== 'object' || value === null || (value as { version?: unknown }).version !== 1) return [];
	const rows = (value as { rows?: unknown }).rows;
	if (!Array.isArray(rows)) return [];
	return rows.filter(
		(row): row is [number, number, number] =>
			Array.isArray(row) &&
			row.length === 3 &&
			Number.isInteger(row[0]) &&
			row[0] > 0 &&
			Number.isInteger(row[1]) &&
			row[1] >= 0 &&
			Number.isFinite(row[2])
	);
}

interface Row {
	kinds: ReadonlySet<string>;
	at: number;
}

/** The session's eligibility index (#288): per entry, the companion card kinds the server says can be made of it. */
export class EligibilityIndex {
	readonly #deps: EligibilityDeps;
	readonly #rows = new Map<number, Row>();
	/** Kinds found unusable when shown, `kind:entryId`. */
	readonly #ruledOut = new Set<string>();
	readonly #pending = new Map<number, Promise<void>>();
	/** Per entry, bumped by forget: an answer asked before is not stored (it may predate the change). */
	readonly #epochs = new Map<number, number>();
	/** Bumped by clear: no answer asked before is stored. */
	#generation = 0;
	#version = $state(0);
	#skip: { version: number; set: Set<string> } | null = null;
	/** Whether the kept answers were read (once the user is known). */
	#keptRead = false;

	constructor(deps: EligibilityDeps) {
		this.#deps = deps;
	}

	/** Reads the answers kept on the device once: each is held with its own time, so an old one is asked again. */
	#readKept(): void {
		if (this.#keptRead || this.#deps.kept === undefined) return;
		const value = this.#deps.kept.read();
		if (value === null) return;
		this.#keptRead = true;
		for (const [id, mask, at] of parseKeptEligibility(value)) {
			if (this.#rows.has(id)) continue;
			this.#rows.set(id, { kinds: new Set(SERVER_KINDS.filter((_, bit) => (mask & (1 << bit)) !== 0)), at });
		}
		this.#skip = null;
	}

	#writeKept(): void {
		if (this.#deps.kept === undefined || !this.#keptRead) return;
		const rows: KeptEligibility['rows'] = [];
		for (const [id, row] of this.#rows) {
			let mask = 0;
			for (const [bit, kind] of SERVER_KINDS.entries()) if (row.kinds.has(kind)) mask |= 1 << bit;
			rows.push([id, mask, row.at]);
		}
		this.#deps.kept.write({ version: 1, rows });
	}

	/** Changes whenever an answer lands or a kind is ruled out: read it to recompute a plan. */
	get version(): number {
		return this.#version;
	}

	/** Whether the server answered for the entry. */
	knows(entryId: number): boolean {
		void this.#version;
		this.#readKept();
		return this.#rows.has(entryId);
	}

	/** Whether the entry can make `kind`: undefined while unknown (vocab: always undefined unless ruled out). */
	allows(kind: StudyCardKind, entryId: number): boolean | undefined {
		void this.#version;
		this.#readKept();
		if (this.#ruledOut.has(`${kind}:${entryId}`)) return false;
		if (!(SERVER_KINDS as readonly string[]).includes(kind)) return undefined;
		const row = this.#rows.get(entryId);
		return row === undefined ? undefined : row.kinds.has(kind);
	}

	/**
	 * ensure asks for the ids it does not know, and resolves when those
	 * requests settled; ids known for longer than the time to live are asked
	 * again in the background (their old answer serves meanwhile). A failed
	 * request leaves its ids unknown (asked again next time); it never rejects.
	 */
	async ensure(ids: Iterable<number>): Promise<void> {
		this.#readKept();
		const now = this.#deps.now();
		const wait: Promise<void>[] = [];
		const unknown: number[] = [];
		const stale: number[] = [];
		for (const id of new Set(ids)) {
			if (!Number.isInteger(id) || id <= 0) continue;
			const pending = this.#pending.get(id);
			if (pending !== undefined) {
				if (!this.#rows.has(id)) wait.push(pending);
				continue;
			}
			const row = this.#rows.get(id);
			if (row === undefined) unknown.push(id);
			else if (now - row.at >= ELIGIBILITY_TTL_MS) stale.push(id);
		}
		void this.#run(stale);
		await Promise.all([this.#run(unknown), ...wait]);
	}

	/** Requests the ids in batches, PARALLEL at a time; each id is pending until its batch settled. */
	async #run(ids: number[]): Promise<void> {
		if (ids.length === 0) return;
		const batches: number[][] = [];
		for (let at = 0; at < ids.length; at += ELIGIBILITY_BATCH) batches.push(ids.slice(at, at + ELIGIBILITY_BATCH));
		let next = 0;
		const lane = async (): Promise<void> => {
			while (next < batches.length) await this.#request(batches[next++]);
		};
		const all = Promise.all(Array.from({ length: Math.min(PARALLEL, batches.length) }, lane)).then(() => undefined);
		for (const id of ids) this.#pending.set(id, all);
		try {
			await all;
		} finally {
			for (const id of ids) if (this.#pending.get(id) === all) this.#pending.delete(id);
		}
	}

	async #request(ids: number[]): Promise<void> {
		const generation = this.#generation;
		const epochs = ids.map((id) => this.#epochs.get(id) ?? 0);
		let answer: Record<string, readonly string[]>;
		try {
			answer = await this.#deps.fetch(ids);
		} catch {
			return;
		}
		if (generation !== this.#generation) return;
		const at = this.#deps.now();
		for (const [i, id] of ids.entries()) {
			// Forgotten while asked: the answer may not know the change; the entry stays unknown and is asked again.
			if ((this.#epochs.get(id) ?? 0) !== epochs[i]) continue;
			const kinds = answer?.[String(id)];
			this.#rows.set(id, { kinds: new Set(Array.isArray(kinds) ? kinds : []), at });
		}
		this.#version++;
		this.#readKept();
		this.#writeKept();
	}

	/** The `kind:entryId` keys planning leaves out: kinds the server did not list for a known entry, and drops. */
	skip(): Set<string> {
		this.#readKept();
		const version = this.#version;
		if (this.#skip !== null && this.#skip.version === version) return this.#skip.set;
		const set = new Set(this.#ruledOut);
		for (const [id, row] of this.#rows) {
			for (const kind of SERVER_KINDS) if (!row.kinds.has(kind)) set.add(`${kind}:${id}`);
		}
		this.#skip = { version, set };
		return set;
	}

	/** A card of `kind` for the entry proved unusable when shown: never planned again this session. */
	ruleOut(kind: StudyCardKind, entryId: number): void {
		const key = `${kind}:${entryId}`;
		if (this.#ruledOut.has(key)) return;
		this.#ruledOut.add(key);
		this.#version++;
	}

	/** The entry changed (a sentence added): ask again. */
	forget(entryId: number): void {
		this.#rows.delete(entryId);
		this.#epochs.set(entryId, (this.#epochs.get(entryId) ?? 0) + 1);
		this.#pending.delete(entryId);
		for (const key of [...this.#ruledOut]) if (key.endsWith(`:${entryId}`)) this.#ruledOut.delete(key);
		this.#version++;
		this.#writeKept();
	}

	/** clear forgets everything (the session end). */
	clear(): void {
		this.#rows.clear();
		this.#ruledOut.clear();
		this.#pending.clear();
		this.#epochs.clear();
		this.#generation++;
		this.#skip = null;
		this.#version++;
	}
}

/** The entries planning asks about: those of the vocab cards (companions are made from them). */
export function companionEntryIds(cards: readonly { kind: StudyCardKind; entryId: number }[]): number[] {
	return [...new Set(cards.filter((card) => card.kind === 'vocab').map((card) => card.entryId))];
}

/** The device key of one user's kept answers (#485); the family is removed at sign-out. */
export const KEPT_ELIGIBILITY_PREFIX = 'qinqin.eligibility.v1.';

/** keptEligibility: the device store of the user's answers in `storage` (null while the user is not known). */
export function keptEligibility(
	storage: () => Storage | null,
	user: () => number | null
): NonNullable<EligibilityDeps['kept']> {
	const key = (): string | null => {
		const id = user();
		return id === null ? null : `${KEPT_ELIGIBILITY_PREFIX}${id}`;
	};
	return {
		read() {
			const k = key();
			if (k === null) return null;
			try {
				const raw = storage()?.getItem(k) ?? null;
				return raw === null ? {} : (JSON.parse(raw) as unknown);
			} catch {
				return {};
			}
		},
		write(value) {
			const k = key();
			if (k === null) return;
			try {
				storage()?.setItem(k, JSON.stringify(value));
			} catch {
				// Storage full or denied: the answers are asked again next start.
			}
		}
	};
}

/** forgetKeptEligibility removes every user's kept answers (the sign-out). */
export function forgetKeptEligibility(storage: Storage | null): void {
	if (storage === null) return;
	try {
		const keys: string[] = [];
		for (let i = 0; i < storage.length; i++) {
			const key = storage.key(i);
			if (key?.startsWith(KEPT_ELIGIBILITY_PREFIX)) keys.push(key);
		}
		for (const key of keys) storage.removeItem(key);
	} catch {
		// Nothing to remove.
	}
}
