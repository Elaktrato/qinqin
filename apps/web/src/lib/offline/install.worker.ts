// The install worker (#455): checks, decompresses, decodes and writes one chunk at a time off the main thread, so a
// 13 MB dictionary never blocks the page. The page fetches the chunks (the session cookie and key live there) and
// posts each one here; the worker answers with the lines written or the error.

import { processChunk, type Target } from './chunks';
import { OfflineDB } from './db';

export interface ChunkRequest {
	id: number;
	target: Target;
	bytes: Uint8Array;
	sha256: string;
	index: number;
}

export type ChunkReply = { id: number; items: number } | { id: number; error: string };

const db = new OfflineDB(indexedDB);

self.onmessage = async (e: MessageEvent<ChunkRequest>) => {
	const { id, target, bytes, sha256, index } = e.data;
	let reply: ChunkReply;
	try {
		reply = { id, items: await processChunk(await db.db(), target, bytes, sha256, index) };
	} catch (err) {
		reply = { id, error: err instanceof Error ? err.message : String(err) };
	}
	(self as unknown as Worker).postMessage(reply);
};
