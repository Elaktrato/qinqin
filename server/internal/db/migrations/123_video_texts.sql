-- Video with subtitles (#470, docs/contracts/library/README.md "Video texts"): a text made on the video page from a
-- subtitle file is linked to the video it was made for, by the video file's name and length (video_ms, in
-- milliseconds). The video itself is never uploaded; only its name and length are kept. A text without a video keeps
-- '' and 0.
--
-- A sentence saved from the video page keeps the time of its line on the video (source_time_ms, milliseconds), shown
-- with its source; NULL for every other sentence (docs/contracts/reader/sentence-sources.json).

ALTER TABLE library_books ADD COLUMN video_name TEXT NOT NULL DEFAULT '';
ALTER TABLE library_books ADD COLUMN video_ms INTEGER NOT NULL DEFAULT 0;
ALTER TABLE sentences ADD COLUMN source_time_ms INTEGER;
