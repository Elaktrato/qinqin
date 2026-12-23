// The session's caches of server answers (record 0009): one object per
// session, so a new session starts with every one empty and an answer that
// arrives after the end lands in the old object, which nothing reads. The
// classes hold data only; the functions that fill and read each one stay in
// its module (lib/api/audio.ts getEntryAudio(cache, id), ...), which imports
// the class as a type, so a test that mocks that module still gets a session.

import { PictureCache } from '../aids/pictures';
import { Loader } from './loader';
import { PitchCache } from '../pitch/cache';
import type { AudioResolution } from '../api/audio';
import type { CharacterList, Pending } from '../api/characters';
import type { Course, CourseInfo } from '../api/courses';
import type { ComponentIndex } from '../api/components';
import type { StrokeShapes } from '../api/strokeShapes';
import type { StarterEntry } from '../api/frequency';
import type { DeckPackEntry } from '../api/deckPacks';
import type { EntryBase, EntryBaseRow, Scheme } from '../api/types';
import type { Slot } from '../audio/source';
import type { JournalEntries } from '../features/journal/journalEntries.svelte';
import type { SchemeLevelMembers } from '#lib/studycore/charGroups.ts';
import type { LanguageRanks } from '#lib/features/flashcards/session/frequencyRanks.ts';
import type { StrokeResult } from '#lib/writing/strokeData.ts';
import type { SeenMilestone } from '../milestones/seen';
import type { Reached } from '../milestones/reached';
import type { Timelines } from '../weekly/replay';
import type { WeekPasses } from '../weekly/summary';
import type { WidgetOptions } from '../widgets/options';
import type { PairWords } from '../features/practice/tonePairs/words';
import type { PitchWords } from '../features/practice/hearPitch/words';
import type { EntryWithPitch } from '../api/pitch';
import type { StressMark } from '#lib/languages/stress.ts';

/** AudioCache: a per-session cache (record 0009). */
export class AudioCache {
	readonly cache = new Map<number, AudioResolution>();
	readonly pending = new Map<number, Promise<AudioResolution>>();

	/** clear forgets everything (the session end). */
	clear(): void {
		this.cache.clear();
		this.pending.clear();
	}
}

/** CourseCache: the installed courses by language and the filled courses by id (features/courses/courseData.ts). */
export class CourseCache {
	readonly lists = new Map<string, CourseInfo[]>();
	readonly courses = new Map<string, Course>();
	/** The lists (`list.<language>`) and courses read from the server this session, or being read. */
	readonly checked = new Set<string>();
	/** Called when a refresh replaced a held list or course with a different one (components, removed on destroy). */
	readonly listeners = new Set<() => void>();
	/**
	 * The short gloss of each course word's entry read this session, per workspace: the workspace's dictionary
	 * settings they were read under (`stamp`) and the glosses by entry id (features/courses/lessonData.ts courseGlosses).
	 */
	readonly glosses = new Map<number, { stamp: string; byEntry: Map<number, string | null> }>();

	/** forgetGlosses drops the glosses of `entryIds` in every workspace (an entry was edited), or all of them. */
	forgetGlosses(entryIds?: readonly number[]): void {
		if (entryIds === undefined) return this.glosses.clear();
		for (const { byEntry } of this.glosses.values()) for (const id of entryIds) byEntry.delete(id);
	}

	/** clear forgets everything (the session end). */
	clear(): void {
		this.lists.clear();
		this.courses.clear();
		this.checked.clear();
		this.glosses.clear();
	}
}

/** CharacterCache: a per-session cache (record 0009). */
export class CharacterCache {
	readonly loaded = new Map<string, CharacterList>();
	readonly inFlight = new Map<string, Pending>();

	/** clear forgets everything (the session end). */
	clear(): void {
		this.loaded.clear();
		this.inFlight.clear();
	}
}

/** ComponentsCache: a per-session cache (record 0009). */
export class ComponentsCache extends Loader<string, ComponentIndex> {}

/** StrokeShapesCache: the handwriting lookup's candidates per language (api/strokeShapes.ts), per session (record 0009). */
export class StrokeShapesCache extends Loader<string, StrokeShapes> {}

/** EntryBasesCache: a per-session cache (record 0009). */
export class EntryBasesCache {
	readonly cache = new Map<number, EntryBaseRow>();
	readonly inflight = new Map<number, Promise<void>>();

	/** clear forgets everything (the session end). */
	clear(): void {
		this.cache.clear();
		this.inflight.clear();
	}
}

/** SchemeCache: each scheme's level characters by scheme id (api/schemes.ts fetchSchemeCharacters), per session (record 0009). */
export class SchemeCache extends Loader<number, SchemeLevelMembers[]> {}

/**
 * SchemeListCache: the installed level schemes (api/schemes.ts getSchemes), per session (record 0009); one key,
 * since the list is workspace-independent. Installing or removing a pack forgets it (api/schemes.ts forgetSchemes).
 */
export class SchemeListCache extends Loader<'all', Scheme[]> {}

/** ClipCache: the session's fetched clips (record 0009); its end revokes their object URLs. */
export class ClipCache {
	readonly slots = new Map<string, Slot>();

	/** clear revokes and forgets every clip (the session end). */
	clear(): void {
		for (const slot of this.slots.values()) if (slot.url) URL.revokeObjectURL(slot.url);
		this.slots.clear();
	}
}

/** AvatarCache: the session's profile pictures by file path (record 0009); its end revokes their object URLs. */
export class AvatarCache {
	readonly slots = new Map<string, { promise: Promise<string>; url?: string }>();

	/** clear revokes and forgets every picture (the session end). */
	clear(): void {
		for (const slot of this.slots.values()) if (slot.url) URL.revokeObjectURL(slot.url);
		this.slots.clear();
	}
}

/** StarterCache: a per-session cache (record 0009). */
export class StarterCache {
	readonly cache = new Map<string, Promise<StarterEntry[]>>();

	/** clear forgets everything (the session end). */
	clear(): void {
		this.cache.clear();
	}
}

/** ThemeDeckCache: the session's loaded theme deck packs, their decks' words by pack id (record 0009). */
export class ThemeDeckCache {
	readonly cache = new Map<string, Promise<Map<string, DeckPackEntry[]>>>();

	/** clear forgets everything (the session end). */
	clear(): void {
		this.cache.clear();
	}
}

/** LevelItemsCache: the session's loaded levels by deck key and its request slots (record 0009). */
export class LevelItemsCache extends Loader<string, EntryBase[]> {
	/** The loads waiting for a request slot (features/flashcards/decks/systemDeckItems.ts). */
	readonly waiting: (() => void)[] = [];
	/** The requests under way; a clear leaves the slots alone, so a request still running releases its own. */
	running = 0;
}

/** JournalEntriesCache: the session's column stores, one per workspace (record 0009). */
export class JournalEntriesCache {
	readonly stores = new Map<number, JournalEntries>();

	clear(): void {
		this.stores.clear();
	}
}

/** ProviderNamesCache: the session's one answer (record 0009). */
export class ProviderNamesCache {
	names: Promise<Map<string, string>> | null = null;

	clear(): void {
		this.names = null;
	}
}

/** WrittenCache: a per-session cache (record 0009). */
export class WrittenCache {
	readonly writtenByEntry = new Map<number, string | null>();

	/** clear forgets everything (the session end). */
	clear(): void {
		this.writtenByEntry.clear();
	}
}

/** RanksCache: a per-session cache (record 0009). */
export class RanksCache {
	readonly byLanguage = new Map<string, LanguageRanks>();

	/** clear forgets everything (the session end). */
	clear(): void {
		this.byLanguage.clear();
	}
}

/** StrokeCache: a per-session cache (record 0009). */
export class StrokeCache {
	readonly cache = new Map<string, Promise<StrokeResult>>();

	/** clear forgets everything (the session end). */
	clear(): void {
		this.cache.clear();
	}
}

/**
 * MilestoneFlushes: the session's flush throttle of seen milestones and the
 * last load's place (its user, workspace and live rows: an `online` flush never
 * rewrites a live row), and whether its `online` listener is installed.
 */
export class MilestoneFlushes {
	readonly last = new Map<string, number>();
	place: {
		user: number;
		workspaceId: number;
		live: ReadonlyMap<string, SeenMilestone>;
		tombstones: ReadonlyMap<string, string>;
	} | null = null;
	hooked = false;

	clear(): void {
		this.last.clear();
		this.place = null;
	}
}

/** HomeCache: Home's own setup, held for the session (widgets/homeData.ts, #290). */
export class HomeCache {
	/** The stored layout (ids, or null for the default), once read. */
	layout: { ids: string[] | null } | null = null;
	options: WidgetOptions | null = null;

	clear(): void {
		this.layout = null;
		this.options = null;
	}
}

/** HeldValues: the last value each widget showed, by widget and workspace (widgets/widgetLoad.svelte.ts, #290). */
export class HeldValues {
	readonly values = new Map<string, unknown>();

	clear(): void {
		this.values.clear();
	}
}

/** The session's caches of server answers (record 0009); a new session starts with them empty. */
export class SessionCaches {
	/** Weekly replay timelines by log content (weekly/replay.ts timelinesFor). */
	readonly timelines = new Map<string, Timelines>();
	/** The week summary's log passes (weekly/summary.ts). */
	readonly weekPasses: WeekPasses = new Map();
	/** Reached milestones by log content (milestones/reached.ts reachedFromLog). */
	readonly reached = new Map<string, Reached[]>();
	/** The day of the last `journal` event per entry (one per entry per day; the journal's EntryEditor). */
	readonly journalSent = new Map<string, string>();
	/** Seen-milestone flushes (milestones/loadMilestones.ts). */
	readonly milestones = new MilestoneFlushes();
	/** Goal loads in flight, by workspace, day and force (goals/loadGoal.ts). */
	readonly goals = new Map<string, Promise<unknown>>();
	/** The tone-pair drill's level-list words by language (features/practice/tonePairs/words.ts levelWords). */
	readonly tonePairWords = new Map<string, Promise<PairWords>>();
	/** The hear-the-pitch drill's level-list words by language (features/practice/hearPitch/words.ts levelWords). */
	readonly hearPitchWords = new Map<string, Promise<PitchWords>>();
	/** The hear-the-pitch drill's deck entries with their pitch, null for an unknown id (hearPitch/words.ts deckWords). */
	readonly hearPitchEntries = new Map<number, EntryWithPitch | null>();
	readonly audio = new AudioCache();
	readonly characters = new CharacterCache();
	readonly components = new ComponentsCache();
	readonly strokeShapes = new StrokeShapesCache();
	readonly entryBases = new EntryBasesCache();
	readonly schemes = new SchemeCache();
	/** The installed level schemes (api/schemes.ts getSchemes). */
	readonly schemeList = new SchemeListCache();
	readonly clips = new ClipCache();
	/** Profile pictures (api/avatar.ts avatarObjectUrl). */
	readonly avatars = new AvatarCache();
	readonly starters = new StarterCache();
	readonly themeDecks = new ThemeDeckCache();
	readonly levelItems = new LevelItemsCache();
	readonly journalEntries = new JournalEntriesCache();
	readonly providerNames = new ProviderNamesCache();
	readonly written = new WrittenCache();
	readonly ranks = new RanksCache();
	readonly strokes = new StrokeCache();
	/** The pictures of entries for the visual aids (aids/pictures.ts). */
	readonly pictures = new PictureCache();
	/** The pitch accents of entries for the pitch-accent lines (pitch/cache.ts, #281). */
	readonly pitch = new PitchCache();
	/** Home's layout and widget options (widgets/homeData.ts). */
	readonly home = new HomeCache();
	/** The widgets' last values (widgets/widgetLoad.svelte.ts). */
	readonly held = new HeldValues();
	/** The installed and filled courses (features/courses/courseData.ts, #222). */
	readonly courses = new CourseCache();
	/** The stress marks of Russian sentences (languages/sentenceStress.ts, #719). */
	readonly sentenceStress = new Map<string, Promise<StressMark[]>>();

	/** clear empties every cache (the session end; the clips' object URLs are revoked). */
	clear(): void {
		this.goals.clear();
		this.tonePairWords.clear();
		this.hearPitchWords.clear();
		this.hearPitchEntries.clear();
		this.journalSent.clear();
		this.sentenceStress.clear();
		this.timelines.clear();
		this.weekPasses.clear();
		this.reached.clear();
		this.milestones.clear();
		for (const cache of [
			this.audio,
			this.characters,
			this.components,
			this.strokeShapes,
			this.entryBases,
			this.schemes,
			this.schemeList,
			this.clips,
			this.avatars,
			this.starters,
			this.themeDecks,
			this.levelItems,
			this.journalEntries,
			this.providerNames,
			this.written,
			this.ranks,
			this.strokes,
			this.pictures,
			this.pitch,
			this.home,
			this.held,
			this.courses
		]) {
			cache.clear();
		}
	}
}
