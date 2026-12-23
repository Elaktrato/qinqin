// The `home-prompts` row (homePrompts.ts) as Home reads and writes it. The row is read once a minute at most per
// session and merged with a device mirror in localStorage (per user): a dismissal lands in the mirror first, so a
// remount, a workspace switch or an offline reload honours it at once, and a later read writes what the server lacks
// back into the row. Never throws: a prompt is a nicety, and no row reads as "never dismissed".

import type { Api } from '#lib/context/deps.ts';
import { keyedData } from '#lib/sync/keyed.ts';
import {
	HOME_PROMPTS_KEY,
	changeOf,
	emptyHomePrompts,
	mergeHomePrompts,
	parseHomePrompts,
	withHomePrompts,
	type HomePrompts,
	type HomePromptsChange
} from './homePrompts';

/** What the store needs of a session (Session has all of it). */
export interface HomePromptsPlace {
	readonly user: number | null;
	readonly deps: { api: Api; local(): Storage | null; now(): number };
}

/** A read is reused for this long (ms); another device's dismissal shows after it. */
const REFRESH_EVERY = 60_000;

/** The localStorage key of the user's home-prompts mirror. */
export function mirrorKey(user: number): string {
	return `qinqin.homePrompts.${user}`;
}

interface Entry {
	user: number;
	value: HomePrompts | null;
	at: number;
	inFlight: Promise<HomePrompts> | null;
}

const entries = new WeakMap<HomePromptsPlace, Entry>();

function entryOf(place: HomePromptsPlace, user: number): Entry {
	let entry = entries.get(place);
	if (entry === undefined || entry.user !== user) {
		entry = { user, value: null, at: 0, inFlight: null };
		entries.set(place, entry);
	}
	return entry;
}

function local(place: HomePromptsPlace): Storage | null {
	try {
		return place.deps.local();
	} catch {
		return null;
	}
}

/** The user's home-prompts mirror on this device; never dismissed when missing or unreadable. */
export function readMirror(storage: Storage | null, user: number): HomePrompts {
	try {
		const raw = storage?.getItem(mirrorKey(user));
		return raw ? parseHomePrompts(JSON.parse(raw)) : emptyHomePrompts();
	} catch {
		return emptyHomePrompts();
	}
}

function writeMirror(storage: Storage | null, user: number, prompts: HomePrompts): void {
	try {
		storage?.setItem(mirrorKey(user), JSON.stringify(withHomePrompts(null, changeOf(prompts))));
	} catch {
		// Private window or a full storage: the row still holds it once written.
	}
}

function same(a: HomePrompts, b: HomePrompts): boolean {
	return JSON.stringify(withHomePrompts(null, changeOf(a))) === JSON.stringify(withHomePrompts(null, changeOf(b)));
}

async function fetchAndMerge(place: HomePromptsPlace, user: number): Promise<HomePrompts> {
	const data = keyedData(null, place.deps.api);
	const stored = await data.find(HOME_PROMPTS_KEY);
	const fromRow = parseHomePrompts(stored);
	const storage = local(place);
	const merged = mergeHomePrompts(fromRow, readMirror(storage, user));
	writeMirror(storage, user, merged);
	// The mirror holds a dismissal the row lacks (written offline): write it back, quietly.
	if (!same(fromRow, merged)) {
		void data.put(HOME_PROMPTS_KEY, withHomePrompts(stored, changeOf(merged))).catch(() => undefined);
	}
	return merged;
}

/** loadHomePrompts: the row merged with this device's mirror; the mirror alone when the row cannot be read. */
export async function loadHomePrompts(place: HomePromptsPlace): Promise<HomePrompts> {
	const user = place.user;
	if (user === null) return emptyHomePrompts();
	const entry = entryOf(place, user);
	const mirror = (): HomePrompts => readMirror(local(place), user);
	if (entry.value !== null && place.deps.now() - entry.at < REFRESH_EVERY)
		return mergeHomePrompts(entry.value, mirror());
	if (entry.inFlight === null) {
		entry.inFlight = fetchAndMerge(place, user).then(
			(value) => {
				entry.value = value;
				entry.at = place.deps.now();
				entry.inFlight = null;
				return value;
			},
			() => {
				entry.inFlight = null;
				return mirror();
			}
		);
	}
	return mergeHomePrompts(await entry.inFlight, mirror());
}

/** dismissHomePrompt records a dismissal: the mirror at once, then the row (re-read before write). Never throws. */
export async function dismissHomePrompt(place: HomePromptsPlace, change: HomePromptsChange): Promise<void> {
	const user = place.user;
	if (user === null) return;
	const storage = local(place);
	const asPrompts = parseHomePrompts(withHomePrompts(null, change));
	const next = mergeHomePrompts(readMirror(storage, user), asPrompts);
	writeMirror(storage, user, next);
	const entry = entryOf(place, user);
	if (entry.value !== null) entry.value = mergeHomePrompts(entry.value, asPrompts);
	try {
		const data = keyedData(null, place.deps.api);
		await data.put(HOME_PROMPTS_KEY, withHomePrompts(await data.find(HOME_PROMPTS_KEY), changeOf(next)));
	} catch {
		// Offline or refused: the mirror keeps it here, and the next read writes it back.
	}
}
