// Automatic subtitles (docs/contracts/hearing/README.md "Automatic subtitles"): the client of
// POST /api/hearing/subtitles. One piece of an audio or video file on this device, cut at a pause, is sent as a 16 kHz
// WAV and written down by the provider GET /api/hearing names; the server keeps nothing.
import { api } from './client';

/** POST /api/hearing/subtitles's answer. */
export interface PieceText {
	text: string;
	provider: string;
	providerName: string;
	model: string;
	source: string;
}

/** writeDownPiece: POST /api/hearing/subtitles with one piece (a WAV of at most 30 s). */
export function writeDownPiece(
	workspaceId: number,
	wav: Uint8Array<ArrayBuffer>,
	signal?: AbortSignal
): Promise<PieceText> {
	const form = new FormData();
	form.set('workspace', String(workspaceId));
	form.set('file', new Blob([wav], { type: 'audio/wav' }), 'piece.wav');
	return api<PieceText, 'POST /api/hearing/subtitles'>('/api/hearing/subtitles', {
		method: 'POST',
		body: form,
		signal
	});
}
