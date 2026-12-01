// Mirrors the follow-ups document of the server (journal/followups.go).

export type FollowupSource = 'entry' | 'conversation' | 'exercise';

export interface FollowupMessage {
	seq: number;
	role: 'learner' | 'tutor';
	text: string;
	/** The hash of the text the question was about ('' when unknown). */
	textHash: string;
	/** The model judged the learner's original fine (answers only). */
	originalOk?: boolean;
	model?: string;
	provider?: string;
	turnId: string;
	createdAt: string;
}

export interface Thread {
	/** The annotation asked about; '' is the whole review. */
	annotationId: string;
	messages: FollowupMessage[];
}

export interface Followups {
	source: FollowupSource;
	sourceId: string;
	reviewAt: string;
	threads: Thread[];
	notMistakes: string[];
	updatedAt: string;
}
