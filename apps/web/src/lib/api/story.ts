// A story from the learner's due words (docs/contracts/story/; server: handlers_story.go): POST /api/reader/story has
// the learner's AI provider write a short graded story around the words, kept as a book of the workspace.

import { api } from './client';
import type { ExampleLevel } from './examples';
import type { Book } from './types';

/** One word to use: its written form and, when its card is pinned to one, its reading. */
export interface StoryWord {
	written: string;
	reading?: string;
}

export interface StoryAnswer {
	/** The new library book (source "story"), one chapter. */
	book: Book;
	/** The words the story uses, and those it left out, as sent. */
	used: string[];
	missed: string[];
	provider: string;
	model: string;
}

export interface StoryRequest {
	workspaceId: number;
	level: ExampleLevel;
	words: readonly StoryWord[];
	topic: string;
	/** The title's translation language (the journal's explanation language); English is left out. */
	explanationLanguage: string;
}

/** writeStory: the story written and stored (201). */
export function writeStory(r: StoryRequest): Promise<StoryAnswer> {
	const topic = r.topic.trim();
	return api<StoryAnswer, 'POST /api/reader/story'>('/api/reader/story', {
		method: 'POST',
		body: {
			workspaceId: r.workspaceId,
			level: r.level,
			words: r.words.map((w) =>
				w.reading ? { written: w.written, reading: w.reading } : { written: w.written }
			),
			...(topic ? { topic } : {}),
			...(r.explanationLanguage === 'en' ? {} : { explanationLanguage: r.explanationLanguage })
		}
	});
}
