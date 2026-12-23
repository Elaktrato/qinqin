// The offline dictionaries (docs/contracts/offline/, #455): the catalogue of the dictionaries the person may see and the
// stroke files, their chunks, and the corrections overlay. Decoding is strict: a catalogue that does not match the
// contract is refused whole, never guessed at (lib/offline keeps what it has).
import { api, apiBlob } from './client';

export type OfflineState = 'ready' | 'building' | 'failed';
export type OfflineScope = 'server' | 'group' | 'personal';

export interface OfflineChunk {
	sha256: string;
	bytes: number;
}

export interface OfflineDictionaryRow {
	id: number;
	packId: string;
	name: string;
	version: string;
	language: string;
	/** The language its meanings are written in (the pack's glossLanguage; en when it states none). */
	glossLanguage: string;
	scope: OfflineScope;
	/** Only on a group dictionary. */
	groupId?: number;
	groupName?: string;
	state: OfflineState;
	formatVersion: number;
	revision: number;
	contentHash: string;
	bytes: number;
	entries: number;
	/**
	 * About how many bytes the dictionary takes on the device once kept (the server's estimate of the device
	 * database); only on a ready row, and an older server sends none (the screens then show the download size alone).
	 */
	deviceBytes?: number;
	chunks: OfflineChunk[];
	builtAt: string | null;
	license: string;
	attribution: string;
	notice: string;
}

export interface OfflineStrokeSource {
	packId: string;
	name: string;
	version: string;
	license: string;
	attribution: string;
	notice: string;
}

export interface OfflineStrokesRow {
	language: string;
	state: OfflineState;
	formatVersion: number;
	revision: number;
	contentHash: string;
	bytes: number;
	characters: number;
	/** As on a dictionary row. */
	deviceBytes?: number;
	chunks: OfflineChunk[];
	builtAt: string | null;
	sources: OfflineStrokeSource[];
}

export interface OfflineCatalogue {
	format: 1;
	instanceId: string;
	dictionaries: OfflineDictionaryRow[];
	strokes: OfflineStrokesRow[];
}

/** One approved correction of the overlay (docs/contracts/offline/corrections.json). */
export interface OverlayItem {
	id: number;
	entryId: number;
	kind: 'reading' | 'meaning' | 'partOfSpeech' | 'measureWord' | 'example';
	groupId: number | null;
	groupName: string | null;
	patch: {
		readings?: { type: string; value: string }[];
		sense?: { dictionaryId: number; ord: number; pos: string[]; glosses: string[] };
		example?: { text: string; translation: string };
	};
	decidedAt: string;
}

export interface Overlay {
	format: 1;
	language: string;
	corrections: OverlayItem[];
}

const SHA = /^[0-9a-f]{64}$/;
const HASH = /^sha256:[0-9a-f]{64}$/;
const STATES: readonly string[] = ['ready', 'building', 'failed'];
const SCOPES: readonly string[] = ['server', 'group', 'personal'];
const KINDS: readonly string[] = ['reading', 'meaning', 'partOfSpeech', 'measureWord', 'example'];

const isObj = (v: unknown): v is Record<string, unknown> => typeof v === 'object' && v !== null && !Array.isArray(v);
const isStr = (v: unknown): v is string => typeof v === 'string';
const isNat = (v: unknown): v is number => typeof v === 'number' && Number.isSafeInteger(v) && v >= 0;
const isPos = (v: unknown): v is number => isNat(v) && v > 0;
const isStrList = (v: unknown): v is string[] => Array.isArray(v) && v.every(isStr);

function fail(what: string): never {
	throw new Error(`offline catalogue: ${what}`);
}

function parseChunks(v: unknown, where: string): OfflineChunk[] {
	if (!Array.isArray(v)) fail(`${where}: chunks`);
	return v.map((c) => {
		if (!isObj(c) || !isStr(c.sha256) || !SHA.test(c.sha256) || !isPos(c.bytes)) fail(`${where}: a chunk`);
		return { sha256: c.sha256, bytes: c.bytes };
	});
}

/**
 * The file fields every row shares; a ready row has a revision, a hash and chunks adding up to bytes, and may have
 * deviceBytes (a positive integer; never on a row without a file).
 */
function parseFile(r: Record<string, unknown>, where: string) {
	if (!isStr(r.state) || !STATES.includes(r.state)) fail(`${where}: state`);
	if (!isPos(r.formatVersion) || !isNat(r.revision) || !isStr(r.contentHash) || !isNat(r.bytes))
		fail(`${where}: file fields`);
	if (r.builtAt !== null && !isStr(r.builtAt)) fail(`${where}: builtAt`);
	const chunks = parseChunks(r.chunks, where);
	if (r.state === 'ready') {
		if (r.revision < 1 || !HASH.test(r.contentHash) || chunks.length === 0)
			fail(`${where}: a ready row without its file`);
		if (chunks.reduce((n, c) => n + c.bytes, 0) !== r.bytes) fail(`${where}: bytes`);
	}
	if (r.deviceBytes !== undefined && (r.state !== 'ready' || !isPos(r.deviceBytes))) fail(`${where}: deviceBytes`);
	return {
		state: r.state as OfflineState,
		formatVersion: r.formatVersion,
		revision: r.revision,
		contentHash: r.contentHash,
		bytes: r.bytes,
		chunks,
		builtAt: r.builtAt as string | null,
		...(r.deviceBytes !== undefined ? { deviceBytes: r.deviceBytes as number } : {})
	};
}

/** parseOfflineCatalogue decodes GET /api/offline/dictionaries; it throws on anything the contract does not allow. */
export function parseOfflineCatalogue(raw: unknown): OfflineCatalogue {
	if (!isObj(raw) || raw.format !== 1 || !isStr(raw.instanceId) || raw.instanceId === '') fail('top level');
	if (!Array.isArray(raw.dictionaries) || !Array.isArray(raw.strokes)) fail('lists');
	const dictionaries = raw.dictionaries.map((d, i): OfflineDictionaryRow => {
		const where = `dictionary ${i}`;
		if (!isObj(d) || !isPos(d.id) || !isStr(d.packId) || !isStr(d.name) || !isStr(d.version) || !isStr(d.language))
			fail(where);
		if (!isStr(d.scope) || !SCOPES.includes(d.scope)) fail(`${where}: scope`);
		// Every row carries glossLanguage (contract 191); one from an older server reads as English.
		if (d.glossLanguage !== undefined && (!isStr(d.glossLanguage) || d.glossLanguage === ''))
			fail(`${where}: glossLanguage`);
		if (!isNat(d.entries) || !isStr(d.license) || !isStr(d.attribution) || !isStr(d.notice)) fail(where);
		const row: OfflineDictionaryRow = {
			id: d.id,
			packId: d.packId,
			name: d.name,
			version: d.version,
			language: d.language,
			glossLanguage: isStr(d.glossLanguage) ? d.glossLanguage : 'en',
			scope: d.scope as OfflineScope,
			...parseFile(d, where),
			entries: d.entries,
			license: d.license,
			attribution: d.attribution,
			notice: d.notice
		};
		if (d.scope === 'group') {
			if (!isPos(d.groupId) || !isStr(d.groupName)) fail(`${where}: group`);
			row.groupId = d.groupId;
			row.groupName = d.groupName;
		}
		return row;
	});
	const strokes = raw.strokes.map((s, i): OfflineStrokesRow => {
		const where = `strokes ${i}`;
		if (!isObj(s) || !isStr(s.language) || !isNat(s.characters) || !Array.isArray(s.sources)) fail(where);
		const sources = s.sources.map((p) => {
			if (!isObj(p) || ![p.packId, p.name, p.version, p.license, p.attribution, p.notice].every(isStr))
				fail(`${where}: a source`);
			return p as unknown as OfflineStrokeSource;
		});
		return { language: s.language, ...parseFile(s, where), characters: s.characters, sources };
	});
	return { format: 1, instanceId: raw.instanceId, dictionaries, strokes };
}

/** parseOverlay decodes GET /api/offline/corrections; it throws on anything the contract does not allow. */
export function parseOverlay(raw: unknown): Overlay {
	if (!isObj(raw) || raw.format !== 1 || !isStr(raw.language) || !Array.isArray(raw.corrections))
		throw new Error('offline overlay: top level');
	const corrections = raw.corrections.map((c): OverlayItem => {
		if (
			!isObj(c) ||
			!isPos(c.id) ||
			!isPos(c.entryId) ||
			!isStr(c.kind) ||
			!KINDS.includes(c.kind) ||
			!isObj(c.patch) ||
			!isStr(c.decidedAt)
		) {
			throw new Error('offline overlay: an item');
		}
		if ((c.groupId !== null && !isPos(c.groupId)) || (c.groupName !== null && !isStr(c.groupName)))
			throw new Error('offline overlay: a group');
		const p = c.patch;
		if (
			p.readings !== undefined &&
			(!Array.isArray(p.readings) || !p.readings.every((r) => isObj(r) && isStr(r.type) && isStr(r.value)))
		) {
			throw new Error('offline overlay: readings');
		}
		if (p.sense !== undefined) {
			const s = p.sense;
			if (
				!isObj(s) ||
				!isPos(s.dictionaryId) ||
				typeof s.ord !== 'number' ||
				!Number.isInteger(s.ord) ||
				s.ord < -1 ||
				!isStrList(s.pos) ||
				!isStrList(s.glosses)
			) {
				throw new Error('offline overlay: sense');
			}
		}
		return c as unknown as OverlayItem;
	});
	return { format: 1, language: raw.language, corrections };
}

export const OFFLINE_CATALOGUE_PATH = '/api/offline/dictionaries';

/** getOfflineCatalogue reads and decodes the catalogue. */
export async function getOfflineCatalogue(): Promise<OfflineCatalogue> {
	return parseOfflineCatalogue(await api<unknown>(OFFLINE_CATALOGUE_PATH));
}

/** dictionaryChunkPath is the URL of chunk `n` (0-based) of a dictionary revision. */
export function dictionaryChunkPath(id: number, revision: number, n: number): string {
	return `/api/offline/dictionaries/${id}/${revision}/${n}`;
}

/** strokesChunkPath is the URL of chunk `n` of a language's stroke file revision. */
export function strokesChunkPath(language: string, revision: number, n: number): string {
	return `/api/offline/strokes/${encodeURIComponent(language)}/${revision}/${n}`;
}

/** getChunk downloads one chunk's bytes as stored (gzip; the caller checks its SHA-256). */
export async function getChunk(path: string): Promise<Uint8Array> {
	return new Uint8Array(await (await apiBlob(path)).arrayBuffer());
}

/** getOverlay reads the corrections overlay of a language. */
export async function getOverlay(language: string): Promise<Overlay> {
	return parseOverlay(await api<unknown>(`/api/offline/corrections?language=${encodeURIComponent(language)}`));
}
