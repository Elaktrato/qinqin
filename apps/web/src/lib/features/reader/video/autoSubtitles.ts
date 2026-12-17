// Automatic subtitles (docs/contracts/hearing/README.md "Automatic subtitles"): a video or audio file on this device
// that has no subtitle file gets its subtitles written by the learner's speech recogniser. The sound is decoded here
// (autoDecode.ts), cut at pauses into pieces of at most 30 s (autoPieces.ts), and the pieces are sent one after the
// other to POST /api/hearing/subtitles; each answer becomes timed lines (autoLines.ts). The finished lines are a
// WebVTT file that the page imports like any subtitle file. Only the pieces' sound is sent, and only once the learner
// chose this; the file itself stays on the device.
import { cuesOf, type Cue } from './autoLines';
import { soundOf, type Decode } from './autoDecode';
import { PIECE_RATE, PieceCutter, wavOfPiece, type Piece } from './autoPieces';

/** How far the writing has come: the time of the file written down (ms) and the lines so far. */
export interface AutoProgress {
	doneMs: number;
	lines: number;
}

/** What a run has written so far; a run started again with it skips the pieces already written (Try again). */
export interface AutoState {
	cues: Cue[];
	/** The end of the last piece written down, ms of the file. */
	doneMs: number;
}

export interface AutoDeps {
	decode: Decode;
	/** Writes down one piece (POST /api/hearing/subtitles). */
	send: (wav: Uint8Array<ArrayBuffer>, signal?: AbortSignal) => Promise<{ text: string }>;
}

export function newAutoState(): AutoState {
	return { cues: [], doneMs: 0 };
}

/**
 * makeSubtitles: the file's subtitle lines. `state` is filled as pieces are written down (and read, to skip what an
 * earlier run did); `onProgress` hears after each piece. Throws the first failure (a refused piece, a decode error,
 * the abort, TooLongError), with `state` kept for a run that goes on from there. `lengthMs` is the file's length.
 */
export async function makeSubtitles(
	file: Blob & { name: string },
	language: string,
	state: AutoState,
	deps: AutoDeps,
	onProgress: (p: AutoProgress) => void,
	signal?: AbortSignal,
	lengthMs = 0
): Promise<Cue[]> {
	const cutter = new PieceCutter();
	const write = async (piece: Piece): Promise<void> => {
		const end = piece.startMs + Math.round((piece.samples.length * 1000) / PIECE_RATE);
		if (piece.startMs < state.doneMs) return;
		const { text } = await deps.send(wavOfPiece(piece.samples), signal);
		signal?.throwIfAborted();
		state.cues.push(...cuesOf(text, language, piece.spans, { start: piece.startMs, end }));
		state.doneMs = end;
		onProgress({ doneMs: end, lines: state.cues.length });
	};
	for await (const part of soundOf(file, deps.decode, signal, lengthMs)) {
		cutter.push(part.samples, part.at);
		for (const piece of cutter.take()) await write(piece);
	}
	for (const piece of cutter.take(true)) await write(piece);
	return state.cues;
}
