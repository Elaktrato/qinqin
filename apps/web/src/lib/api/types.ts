// Structural mirrors of the JSON the Go API serves. Only the fields the
// web client reads are declared; later pages extend these as needed.

export interface Reading {
	type: string;
	value: string;
	plain: string;
	ord: number;
}

export interface Badge {
	schemeId: number;
	schemeName: string;
	levelName: string;
	derived: boolean;
}

export interface SenseView {
	dictionaryId: number;
	dictionaryName: string;
	packId: string;
	license: string;
	attribution: string;
	gloss: string;
	/** The language the gloss is written in: its dictionary's gloss language (`en` when it states none). Absent in an answer saved before contract 191. */
	glossLanguage?: string;
}

export interface Sentence {
	id: number;
	entryId: number;
	sourcePack: string;
	userId: number | null;
	hanzi: string;
	pinyin: string;
	translation: string;
	/** Who wrote a kept AI example (#186); null (or absent in an old cached answer) for every other sentence. Read it with `aiMark`. */
	ai?: SentenceAi | null;
	/** Who wrote a pack sentence and its translation (Tatoeba); absent for a sentence without a credit. */
	credit?: SentenceCredit | null;
	/** Where the reader saved an own sentence (#280); absent for every other sentence. */
	source?: SentenceSource | null;
	/**
	 * Who wrote an own sentence's translation when an AI did (#184, Read the sentence, with the learner's own key);
	 * absent for a typed translation and every other sentence.
	 */
	translationAi?: SentenceAi | null;
}

/**
 * Where the reader saved an own sentence (#280, docs/contracts/reader/sentence-sources.json):
 * the book (null once it is deleted), its title when saved, and the word's place: chapter,
 * paragraph and the code-point range [start, end) of the paragraph's text.
 */
export interface SentenceSource {
	kind: string;
	bookId: number | null;
	title: string;
	chapter: number;
	paragraph: number;
	start: number;
	end: number;
	/** A line of a video text (#470): its time on the video, in milliseconds; absent otherwise. */
	time?: number;
}

/** The source a client sends with a new sentence (POST /api/entries/{id}/sentences). */
export interface SentenceSourceRequest {
	bookId: number;
	chapter: number;
	paragraph: number;
	start: number;
	end: number;
	/** The line's time on the video of a video text (#470). */
	time?: number;
}

/** The credit of a pack sentence: the source, the sentence's id, owner and page, and the same for its translation. */
export interface SentenceCredit {
	source: string;
	id: number;
	owner: string;
	url: string;
	translationId: number;
	translationOwner: string;
	translationUrl: string;
}

/** The mark of an AI example: the provider id and the model (docs/contracts/examples/). */
export interface SentenceAi {
	provider: string;
	model: string;
}

// EntryBase is an entry as it appears nested inside another entry's
// variants: the shared row without the detail sections.
export interface EntryBase {
	id: number;
	language: string;
	kind: string;
	written: string;
	readings: Reading[];
	attrs: Record<string, string>;
	radicalId: number | null;
}

// EntryBaseRow is one answer row of POST /api/entries/bases: the base, plus
// the members its `with` asked for (docs/contracts/dictionary/entry-bases.json):
// every gloss in display order, and the lowest level per scheme.
export interface EntryBaseRow extends EntryBase {
	glosses?: string[];
	levels?: SearchLevel[];
}

// SearchHit is one result of GET /api/search: the entry plus the source
// of the match — "written", "gloss", the type of the matching reading
// ("pinyin", "bopomofo", "kana", …), or "form" (the query is an inflected
// form of the entry's word; #835, server only).
export interface SearchGloss {
	dictionaryId: number;
	gloss: string;
	/** The language the gloss is written in: its dictionary's gloss language. */
	glossLanguage?: string;
}

export interface SearchLevel {
	scheme: string;
	level: string;
}

export interface SearchHit extends EntryBase {
	source: string;
	/** A gloss hit found only by rude meanings (#789): "slur", "vulg" or "derog"; it ranks after the other gloss hits. Absent otherwise. */
	mark?: 'slur' | 'vulg' | 'derog';
	glosses?: SearchGloss[];
	levels?: SearchLevel[];
}

// EntryCharacter is one Han character of a word entry (#104).
export interface EntryCharacter {
	id: number;
	written: string;
	reading: { type: string; value: string } | null;
	gloss: string;
	radical: { id: number; written: string } | null;
	strokes: number;
	levels: SearchLevel[];
}

// SenseGroup is one sense of an entry as one dictionary gives it, with
// its part of speech, tags and cross-references.
export interface SenseGroup {
	dictionaryId: number;
	dictionaryName: string;
	packId: string;
	license: string;
	attribution: string;
	pos: string[];
	tags: string[];
	glosses: string[];
	xrefs: string[];
	/** The language of the glosses: the dictionary's gloss language. Absent in an answer saved before contract 191. */
	glossLanguage?: string;
	/** A Yomitan sense's rich column (docs/contracts/yomitan/, lib/entry/richGloss.ts); absent for other senses. */
	rich?: unknown;
	/** A group or personal dictionary's sense (#318); absent for a server dictionary. */
	scope?: 'group' | 'personal';
	/** An approved dictionary correction changed or added this sense (#333): its scope and id. */
	corrected?: 'server' | 'group';
	correctionId?: number;
}

// Entry is GET /api/entries/{id}: the shared row plus the caller's
// senses, scheme badges, variants, and example sentences. senses is one
// row per gloss; senseGroups one row per sense; forms the written forms
// (flags such as rK or trad).
export interface Entry extends EntryBase {
	badges: Badge[];
	variants: EntryBase[];
	sentences: Sentence[];
	senses: SenseView[];
	forms?: { text: string; flags: string[]; pri?: number }[];
	senseGroups?: SenseGroup[];
	characters?: EntryCharacter[];
	/** The dictionary corrections applied to this answer (#333); absent when none. */
	corrections?: AppliedCorrection[];
	/**
	 * The strings the entry's picture is looked up by (#274, docs/contracts/images/): offline pictures ask the same.
	 * The server always sends it; an entry answer saved before #274 lacks it.
	 */
	pictureTargets?: string[];
	/**
	 * The installed grammar lessons that name the entry among their key words (docs/contracts/grammar/README.md
	 * "Key words"). The server always sends it; an entry answer saved before lacks it.
	 */
	grammar?: GrammarLink[];
}

/** A grammar lesson that names a word among its key words: the point, its pack and lesson ids, title and level id. */
export interface GrammarLink {
	/** The point the lesson's runs are recorded under: of the pack its pack translates, when it names one (#766). */
	point: string;
	pack: string;
	lesson: string;
	title: string;
	level: string;
	/** The language the pack explains its lessons in (#766); absent in an answer saved before. */
	glossLanguage?: string;
}

/** A dictionary correction applied to an entry answer (#333, docs/contracts/corrections/). */
export interface AppliedCorrection {
	id: number;
	kind: 'reading' | 'meaning' | 'partOfSpeech' | 'measureWord' | 'example';
	/** null: corrected on this server. */
	group: { id: number; name: string } | null;
	example?: { text: string; translation: string };
}

// EntryDetail is the full entry view returned by GET and PUT
// /api/entries/{id}: the entry plus the sections above.
export type EntryDetail = Entry;

// Level is one rung of a scheme's ladder, ordered by ord. GET /api/schemes
// serves only the fields the web client reads.
export interface Level {
	id: number;
	ord: number;
	name: string;
}

// Scheme is GET /api/schemes: an installed levels pack (HSK, JLPT, …) and
// its ordered levels.
export interface Scheme {
	id: number;
	name: string;
	unit: string;
	language: string;
	/** The manifest id of the pack (`hsk-mini`, …); the server always sends it. */
	packId?: string;
	/** The pack's manifest version, licence and credits (Sources page). */
	version?: string;
	license?: string;
	attribution?: string;
	/** The pack's notice mini-markup (lib/sources/notice.ts); '' when none. */
	notice?: string;
	levels: Level[];
}

// CharRow is one character of GET /api/characters in its compact form.
// Every field but the id and glyph is omitted when absent.
export interface CharRow {
	/** Entry id. */
	i: number;
	/** The written glyph (simplified for zh). */
	c: string;
	/** Stroke count. */
	s?: number;
	/** ja: KANJIDIC2 grade (1–6, 8, 9, 10). */
	g?: number;
	/** ja: KANJIDIC2 newspaper frequency rank. */
	f?: number;
	/** zh: 1 when the character is in the 通用规范汉字表. */
	t?: number;
	/** zh: GB2312 level (1 or 2). */
	b?: number;
	/** zh: Hong Kong primary grade (1–6). */
	h?: number;
	/** First reading. */
	r?: string;
	/** First gloss. */
	m?: string;
	/** Variant forms (zh traditional/simplified partners) sharing the cell. */
	v?: string[];
	/** Kangxi number (1–214) of the character's radical (docs/contracts/radicals). */
	k?: number;
}

// CharactersResponse is GET /api/characters?language=.
export interface CharactersResponse {
	language: string;
	count: number;
	chars: CharRow[];
	/** True when the database predates the new importer fields (re-seed needed). */
	stale?: boolean;
}

// Dictionary is one element of GET /api/dictionaries: an installed
// dictionary pack's credit line. The list endpoint does not expose the
// pack id or timestamps.
export interface Dictionary {
	id: number;
	name: string;
	version: string;
	license: string;
	attribution: string;
	/** The pack's notice mini-markup (lib/sources/notice.ts); '' when none. */
	notice?: string;
	/** The pack id the dictionary was installed from. */
	packId: string;
	/** The language the dictionary covers ('' for rows from before pack management). */
	language: string;
	/** The language its meanings are written in (the pack's glossLanguage); absent reads as English. */
	glossLanguage?: string;
	/** The server's own copy of a user's Yomitan file (#299): credited, never shared. */
	local?: boolean;
	/** Who it is installed for (#318): everyone, a group (groupId, groupName) or the caller alone. */
	scope?: 'server' | 'group' | 'personal';
	groupId?: number;
	groupName?: string;
	/** A server dictionary's place in the administrator's default order of its language (1 first); absent: none. */
	defaultRank?: number;
}

// ComponentPart is one part of GET /api/components: its glyph, its stroke
// count (0 = unknown) and how many characters contain it.
export interface ComponentPart {
	c: string;
	s: number;
	n: number;
}

// ComponentsResponse is GET /api/components?language= (docs/contracts/radicals).
export interface ComponentsResponse {
	language: string;
	/** the packs the index is built from, by pack id */
	packs: { id: string; license: string; attribution: string }[];
	parts: ComponentPart[];
	/** glyph -> the parts it contains */
	chars: Record<string, string[]>;
}

// StrokePack is one element of GET /api/stroke-packs: an installed strokes
// pack's credit line (a strokes pack has languages, sorted, not one language).
export interface StrokePack {
	packId: string;
	name: string;
	version: string;
	languages: string[];
	license: string;
	attribution: string;
	notice: string;
}

// ComponentPack is one element of GET /api/component-packs: an installed
// character components pack's credit line.
export interface ComponentPack {
	packId: string;
	name: string;
	version: string;
	language: string;
	license: string;
	attribution: string;
	/** The pack's notice mini-markup (lib/sources/notice.ts); '' when none. */
	notice?: string;
}

// LemmaPack is one element of GET /api/lemma-packs: an installed
// lemmatizer rule-table pack's credit line (#176).
export interface LemmaPack {
	packId: string;
	name: string;
	version: string;
	language: string;
	license: string;
	attribution: string;
	/** The pack's notice mini-markup (lib/sources/notice.ts); '' when none. */
	notice?: string;
}

// FrequencyPack is one element of GET /api/frequency-packs: an installed
// word-frequency pack's credit line, in priority order.
export interface FrequencyPack {
	id: number;
	/** The manifest id (e.g. `jiten-frequency`); stable across servers. */
	packId: string;
	name: string;
	version: string;
	language: string;
	license: string;
	attribution: string;
	/** The pack's notice mini-markup (lib/sources/notice.ts); '' when none. */
	notice?: string;
	/** Made from a user's Yomitan file (#299): credited, never shared. */
	local?: boolean;
}

export interface Workspace {
	id: number;
	language: string;
	/** Optional display name; '' for the first workspace of a language. */
	name: string;
	settings: Record<string, unknown>;
	updatedAt: string;
}

// Language is one element of GET /api/languages: a known language,
// with `installed` telling whether it has dictionary data. `name` may be a pack title (for example a
// demo dictionary's name), so the UI labels languages from the code via
// languageLabel instead of showing it.
export interface Language {
	code: string;
	name: string;
	installed: boolean;
	/** 'code' for a built-in code pack (zh, ja), 'data' for a data-only language. */
	kind: 'code' | 'data';
}

// StudyEventBody is one event in POST /api/events/batch. The server
// overwrites userId with the token's user and stores ts as UTC whole
// seconds (fraction truncated; docs/contracts/events/).
export interface StudyEventBody {
	id: string;
	workspaceId: number;
	device: string;
	ts: string;
	type: string;
	payload: unknown;
}

// LookupResult is one entry of GET /api/lookup. start/end are code-point
// offsets of `matched` in the text the caller passed to lookupAt.
export interface LookupResult {
	entryId: number;
	kind: 'word' | 'character';
	term: string;
	reading: string;
	forms: { text: string; flags: string[] }[];
	readings: { type: string; value: string; plain: string; flags: string[] }[];
	matched: string;
	start: number;
	end: number;
	reasons: string[];
	tags: string[];
	frequencies: { packId: number; packName: string; rank: number; display?: string }[];
	senses: {
		dictionaryId: number;
		dictionaryName: string;
		pos: string[];
		tags: string[];
		glosses: string[];
		xrefs: string[];
		/** The language of the glosses: the dictionary's gloss language (`en` when it states none). */
		glossLanguage: string;
		/** A Yomitan sense's rich column (docs/contracts/yomitan/); absent for other senses. */
		rich?: unknown;
		/** A group or personal dictionary's sense (#318, #381); absent for a server dictionary. */
		scope?: 'group' | 'personal';
		/** An approved dictionary correction changed or added this sense (#333, #381); absent otherwise. */
		corrected?: 'server' | 'group';
	}[];
	pri: number;
	/** The entry's lowest level in each installed levels scheme, scheme order. */
	levels: { scheme: string; level: string }[];
	/**
	 * An inflected Russian match's stressed spellings from the form index (#719), each with the reason of its forms
	 * (ру́ки "nominative plural / accusative plural", руки́ "genitive singular"); absent when the index gives none.
	 */
	stressed?: { text: string; reason: string }[];
}

// SegmentMatch is one dictionary match from /api/segment[/at]; start and
// end are code-point offsets into the segmented text.
export interface SegmentMatch {
	surface: string;
	start: number;
	end: number;
	lemma: string;
	/** Set when the first entry matched a compound's stem (勉強 for 勉強しています): furigana aligns against it. */
	stem?: string;
	reason: string;
	entries: SegmentCandidate[];
	/** Only with `readings: true`: the best candidate's reading, the caller's overlay applied. */
	reading?: { type: string; value: string };
	/** A function word (a particle, the copula, an auxiliary: docs/contracts/segment/): never new, learning or unreached. Sent only when true. */
	function?: boolean;
}

// SegmentCandidate is one entry a match resolves to; reading is true when
// it matched by a kana reading rather than its written form (Japanese).
export interface SegmentCandidate {
	id: number;
	kind: 'character' | 'word';
	reading?: boolean;
}

// Book is one library book as served by /api/library/books.
export interface Book {
	id: number;
	/** The workspace whose library holds the book. */
	workspaceId: number;
	language: string;
	title: string;
	author: string;
	source: string;
	sourceId: string;
	sourceUrl: string;
	attribution: string;
	licenseNote: string;
	chapterCount: number;
	position: string;
	createdAt: string;
	/** The video a video text was made for (#470): its file's name and length; null for every other book. */
	video?: BookVideo | null;
}

/** The video of a video text (#470): the file stays on the device; only its name and length are kept. */
export interface BookVideo {
	name: string;
	durationMs: number;
}

// Bookmark is one bookmark of a library book. `position` uses the reading
// position format ("<chapter>:<paragraph>"); `label` is at most 120 code
// points (the server cleans whitespace and control characters).
export interface Bookmark {
	id: number;
	bookId: number;
	position: string;
	label: string;
	createdAt: string;
}

export type HighlightColor = 'yellow' | 'green' | 'blue' | 'pink';

// Highlight is one highlighted span of a library book: code points
// [start,end) of the displayed plain text (ruby excluded) of one
// paragraph. `text` is exactly that span (no edge whitespace, end - start
// code points, at most 500), used to notice when the text changed; `note`
// is optional (at most 2000 code points). Only colour and note can change.
export interface Highlight {
	id: number;
	bookId: number;
	chapter: number;
	paragraph: number;
	start: number;
	end: number;
	text: string;
	color: HighlightColor;
	note: string;
	createdAt: string;
	updatedAt: string;
}

export interface Chapter {
	title: string;
	paragraphs: { text: string; ruby?: string }[][];
	/** The book declares Japanese vertical text (#150, docs/contracts/reader/vertical.json); absent means false. */
	vertical?: boolean;
	/** The page of a PDF the chapter was read from, from 1 (#469, docs/contracts/library/pdf.json); absent otherwise. */
	page?: number;
	/** A chapter read from subtitles (#470): one cue per paragraph, in milliseconds of the video; absent otherwise. */
	cues?: { start: number; end: number }[];
}

export interface SourceInfo {
	id: string;
	name: string;
	languages: string[];
}

/** A glossed word of a graded text: above the text's level (docs/contracts/graded/). */
export interface GradedGloss {
	word: string;
	reading: string;
	meaning: string;
}

/** One graded reader of GET /api/library/graded (docs/contracts/graded/README.md, Catalogue). */
/** A news or reading feed the reader suggests (docs/contracts/library/feeds.json). */
export interface SuggestedFeed {
	id: string;
	name: string;
	url: string;
	siteUrl: string;
	language: string;
	/** beginner, intermediate or advanced. */
	level: string;
	/** The site's own level range, shown as written ("HSK 2–4", "N3"). */
	levelHint: string;
}

/** One item of a feed (POST /api/library/feeds/read). */
export interface FeedItem {
	/** Names the item in its feed; a book read from it has it as its sourceId. */
	key: string;
	title: string;
	link: string;
	/** RFC 3339, '' when the feed does not say. */
	published: string;
	summary: string;
	/** The feed carries the whole article. */
	full: boolean;
}

/** A feed as read (POST /api/library/feeds/read). */
export interface FeedAnswer {
	/** The address it was read from, after redirects and discovery. */
	url: string;
	title: string;
	siteUrl: string;
	fetchedAt: string;
	items: FeedItem[];
}

export interface GradedText {
	id: string;
	language: string;
	scheme: string;
	level: number;
	levelName: string;
	levels: number;
	kind: 'story' | 'dialogue' | 'info';
	title: string;
	length: number;
	/** 1 for a short text, more for a story in chapters. */
	chapters: number;
	names: string[];
	glosses: GradedGloss[];
	/** The questions of each chapter, a list per chapter in chapter order (empty where a chapter has none); an older
	 * server (before the questions came) leaves it out. */
	questions?: GradedQuestion[][];
	humanReviewed: boolean;
}

/** A multiple-choice question about a graded text or chapter (docs/contracts/graded/README.md, Text file): in the
 * text's language, with a short English meaning of the question and each option; answer is the right option's index. */
export interface GradedQuestion {
	question: string;
	meaning: string;
	options: { text: string; meaning: string }[];
	answer: number;
}

/** One book of the audiobooks shelf, GET /api/library/audiobooks (docs/contracts/audiobooks/README.md). */
export interface Audiobook {
	id: string;
	language: string;
	/** A CEFR level, A1 to C2. */
	level: string;
	title: string;
	author: string;
	readers: string[];
	durationMs: number;
	chapters: AudiobookChapter[];
	librivoxUrl: string;
	textLibrary: string;
	textUrl: string;
}

export interface AudiobookChapter {
	title: string;
	readers: string[];
	durationMs: number;
}

/** A shelf book's word timings, GET /api/library/audiobooks/{id}/timing, a list per chapter. */
export interface AudiobookTiming {
	id: string;
	chapters: AudiobookChapterTiming[];
}

/** A chapter's recording length and its words: [paragraph, start, end, startMs, endMs] each (code-point offsets). */
export interface AudiobookChapterTiming {
	durationMs: number;
	words: [number, number, number, number, number][];
}

export interface SourceResult {
	sourceId: string;
	title: string;
	author: string;
	language: string;
	note: string;
	/** The phonetic reading that matched the query (hiragana for ja, toneless pinyin for zh). */
	reading?: string;
}

/**
 * An answer built on the device from the kept dictionaries because the server could not be reached (#455:
 * lib/offline/entry.ts, longestMatch.ts). Never on the wire: the server's answers lack the member, so the wire types
 * above stay as the server sends them.
 */
export type OfflineMarked<T> = T & { offline: true };
