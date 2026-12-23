// The example sentences' actions of the entry page (EntryView): a kept AI example, a translation, reading a sentence
// as a card (#184), removing an own sentence (#279) or an AI one (#186). The page owns the entry; these read and
// replace it through the host and keep the last note and error for the page to show.
import { tick } from 'svelte';
import { errorText } from '#lib/api/apiErrors.ts';
import { addSentence as postSentence, getEntry, removeSentence } from '#lib/api/entries.ts';
import { aiMark, deleteAiSentence, type ReportReason } from '#lib/api/examples.ts';
import type { Entry, Sentence } from '#lib/api/types.ts';
import type { Session } from '#lib/context/session.svelte.ts';
import { addCard, deleteCards } from '#lib/features/flashcards/commands/cards.ts';
import { saveBookSentence } from '#lib/features/reader/savedSentences.ts';
import { t } from '#lib/i18n/index.ts';
import { getStudyData } from '#lib/studycore/data.ts';
import { generateErrorText } from './examples/examples';
import { removeOwnSentence } from './removeSentence';

/** What the page lends the actions: its entry (read and replaced) and the word heading (the last focus target). */
export interface SentenceHost {
	entry: Entry | null;
	readonly heading: HTMLElement | null;
}

/** The entry page's example sentence actions, with the last note and error for the page to show. */
export class EntrySentences {
	/** The last delete, report or read failure. */
	exampleError = $state('');
	/** What reading a sentence as a card did. */
	readNote = $state('');

	readonly #host: SentenceHost;
	readonly #session: Session;

	constructor(host: SentenceHost, session: Session) {
		this.#host = host;
		this.#session = session;
	}

	// After a kept or deleted AI example the entry is fetched again in the
	// background: the service worker's offline copy of the answer follows.
	#refreshOfflineCopy(id: number): void {
		void getEntry(id).catch(() => {});
	}

	/** A kept AI example joins the entry's sentences, first: the newest of the learner's own (server order). */
	add = (sentence: Sentence): void => {
		const entry = this.#host.entry;
		if (entry && sentence.entryId === entry.id) {
			this.#host.entry = { ...entry, sentences: [sentence, ...entry.sentences] };
			this.#refreshOfflineCopy(entry.id);
			// Its study cards are planned from its sentences (#288): ask again.
			this.#session.eligibility.forget(entry.id);
		}
	};

	// Removing an own sentence (#279) also tombstones its Word Salad cards in
	// every workspace of the entry's language; `remove` is the delete call.
	async #drop(sentence: Sentence, remove: (entryId: number, sentenceId: number) => Promise<void>): Promise<void> {
		const entry = this.#host.entry;
		if (!entry) return;
		const session = this.#session;
		const language = entry.language;
		const { cardsLeft } = await removeOwnSentence(
			{
				remove,
				workspaces: session.workspaces.list.filter((w) => w.language === language).map((w) => w.id),
				cards: async (ws) => (await getStudyData(session.study, ws)).cards,
				deleteCards: (ws, ids) => deleteCards(session.study, ws, ids)
			},
			entry.id,
			sentence.id
		);
		if (cardsLeft) this.exampleError = t('entry.sentences.cardsLeft');
	}

	// Read the sentence (#184): an own sentence becomes a card of the current
	// workspace (its language must be the entry's); `readNote` says what happened.
	makeReadCard = async (sentence: Sentence): Promise<void> => {
		const entry = this.#host.entry;
		if (!entry) return;
		const session = this.#session;
		this.exampleError = '';
		this.readNote = '';
		const ws = session.workspaces.current;
		if (!ws || ws.language !== entry.language) {
			this.exampleError = t('entry.sentences.readNoWorkspace');
			return;
		}
		try {
			const out = await saveBookSentence(
				{
					cards: async (id) => (await getStudyData(session.study, id)).cards,
					getEntry,
					addSentence: postSentence,
					addCard: (id, entryId, opts) => addCard(session.study, id, entryId, opts)
				},
				{ workspaceId: ws.id, entryId: entry.id, entryKind: entry.kind, text: sentence.hanzi, kind: 'read' }
			);
			this.readNote =
				out.outcome === 'saved'
					? t('entry.sentences.readAdded')
					: out.outcome === 'already'
						? t('reader.study.readAlready')
						: out.outcome === 'savedNoCard'
							? t('reader.study.readSavedNoCard')
							: '';
		} catch (err) {
			this.exampleError = errorText(err, t('entry.sentences.readFailed'));
		}
	};

	/** A translation saved on the page (#184) replaces the sentence in the entry. */
	translated = (next: Sentence): void => {
		const entry = this.#host.entry;
		if (!entry || next.entryId !== entry.id) return;
		this.#host.entry = { ...entry, sentences: entry.sentences.map((s) => (s.id === next.id ? next : s)) };
		this.#refreshOfflineCopy(entry.id);
	};

	removeOwn = async (sentence: Sentence): Promise<void> => {
		if (!this.#host.entry) return;
		this.exampleError = '';
		try {
			await this.#drop(sentence, removeSentence);
			this.#forget(sentence);
			await tick();
			(document.getElementById('sentences-heading') ?? this.#host.heading)?.focus();
		} catch (err) {
			this.exampleError = errorText(err, t('entry.sentences.removeFailed'));
		}
	};

	removeAi = async (sentence: Sentence, reason?: ReportReason): Promise<void> => {
		const entry = this.#host.entry;
		if (!entry) return;
		this.exampleError = '';
		try {
			await this.#drop(sentence, (entryId, sentenceId) => deleteAiSentence(entryId, sentenceId, reason));
			const aiIds = (this.#host.entry ?? entry).sentences.filter((s) => aiMark(s.ai) !== null).map((s) => s.id);
			const index = aiIds.indexOf(sentence.id);
			this.#forget(sentence);
			// The focus stays in the examples: the next AI example's first button,
			// else the AI examples heading, the examples heading or the word.
			await tick();
			const left = aiIds.filter((id) => id !== sentence.id);
			const next = left[Math.min(Math.max(index, 0), left.length - 1)];
			const button =
				next === undefined
					? null
					: document.querySelector<HTMLElement>(`[aria-describedby="sentence-${next}"]`);
			(
				button ??
				document.getElementById('ai-examples-heading') ??
				document.getElementById('sentences-heading') ??
				this.#host.heading
			)?.focus();
		} catch (err) {
			this.exampleError = generateErrorText(err);
		}
	};

	/** A removed sentence leaves the entry; its cards are planned again (#288). */
	#forget(sentence: Sentence): void {
		const entry = this.#host.entry;
		if (!entry) return;
		this.#host.entry = { ...entry, sentences: entry.sentences.filter((s) => s.id !== sentence.id) };
		this.#refreshOfflineCopy(entry.id);
		this.#session.eligibility.forget(entry.id);
	}
}
