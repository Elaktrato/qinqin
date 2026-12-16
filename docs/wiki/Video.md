# Video with subtitles

Watch a video from your own device with its subtitles, tap a word in the subtitles to look it up, and add it to a
deck with the line it was in (#470). The page is part of the [Reader](Reader): **Read → Add text → Watch a video with
subtitles** (`/reader/video`), in a Chinese or Japanese workspace.

**The video stays on your device.** It is never uploaded, and no video or audio is sent to the server: the page says
so before you choose anything. The same goes for the sound of the lines your cards keep ([Cards from a
video](#cards-from-a-video)). Only the subtitle file goes to your server, where it becomes a text in your library
(a *video text*), linked to the video by the video file's name and length. Your place in the video is that text's
reading position.

## Starting a video

1. **Choose a video**: a video file this browser can play (for example `.mp4` or `.webm`; what plays depends on the
   browser and the phone). The page reads its length from the file; a file the browser cannot play is said so at
   once, before anything is sent.
2. **Choose the subtitles**: the video's subtitle file in the workspace's language, `.srt`, `.vtt` or `.ass`/`.ssa`, up
   to 20 MB (the same limits as [importing your own text](Import-formats#books-and-texts-the-reader)).
3. **Start watching.** The server reads the subtitles (formatting tags, ASS styling and drawings are dropped; only the
   text stays) and the player opens. The same video and subtitles again open the text made the first time.

Adding a video text needs the group permission **Upload books and texts**, as any import does
([Accounts and registration](Admin-users-and-registration)).

## Watching

The subtitle bar under the video shows the line that has started last (dimmed once it has ended and the next has not
begun). Every word in it is underlined:

- **Tap or click a word** to pause the video and open the Reader's lookup: the popup on a desktop, the bottom sheet on
  a phone. **Add to deck** adds the word and saves the line as the card's example sentence, together with the line's
  time on the video. The word's page then shows "From *title*, 10:05" under the sentence, a link back to that line
  ([Back to the line](#back-to-the-line)). A mouse also gets the Reader's hover lookup.
- **Replay line** (the circling arrow under the subtitles) plays the line again from its start and stops at its end.
  The arrows on either side go to the **previous** and the **next line**.
- **Readings over words** (Never, Always, Smart) is the Reader's own setting for the workspace
  ([Display settings](Reader#display-settings)): furigana over Japanese kanji, pinyin over Chinese words, hidden for
  words you know in Smart. Hidden romanisation (Settings) applies here too.
- **Full screen** (the corner button) takes the video and the subtitle bar together; on an Android phone the screen
  turns sideways where the browser allows it. The browser's own full-screen button is left out, since it would hide
  the subtitles.
- **Read the subtitles as text** opens the same video text in the Reader, at the line you are on.

The quiet line under these buttons says which line you are on and which study tool is on.

Watched time counts as reading this text: it goes into the [heatmap and daily goals](Stats-and-heatmap) like time in
the Reader (while the video plays or you use the page; a page left alone stops counting after two minutes).

## Study tools

The sliders button next to Full screen opens the **study tools** (#554), so the player itself keeps only a few
buttons:

- **Pause after each line**: the video stops at the end of every line, so you can read it, look words up or say it
  aloud; play goes on to the next line.
- **Speed**: normal, 0.75× or 0.5×, with the pitch kept.
- **A–B loop**: **Loop this line** plays the line on screen again and again; **Start a loop here** marks the first
  line (A), and **End the loop here** on a later line (B) loops everything between them. The line under the buttons
  shows the loop, with **Stop the loop**. A loop goes by whole lines, so it always starts and ends with a line.
- **Second subtitle**: add a second subtitle file for the same video, in any language (usually a translation into
  your own), `.srt`, `.vtt` or `.ass`. It stays **hidden** under the line until you tap **Show the second subtitle**,
  and hides again on the next line; **Always show it** keeps it on. Lines whose times differ a little from the main
  subtitles are matched by their time. Your server reads the file with the same reader as the main subtitles and
  **keeps nothing**; the lines are kept **on this device only** (in the browser's storage), not in your library, a
  backup or on another device. Removing the video text from this device's library or signing out here removes them.
- **Keyboard shortcuts** opens the list of keys.

The speed, pause after each line and Always show it are remembered on this device.

### Keyboard

On a computer the video page has its own keys (they can be changed in **Settings → Keyboard and lookup**, and `?` lists them):

| Key | |
| --- | --- |
| Space or K | play or pause |
| `,` or ← | previous line |
| `.` or → | next line |
| R | replay the line |
| P | pause after each line on or off |
| T | show or hide the second subtitle |
| L | A–B loop: the first press marks A, the second B, the third stops the loop |
| S | speed: normal, 0.75×, 0.5×, then normal again |
| F | full screen on or off |

The keys work wherever the focus is on the page, also on the video itself, except in a text field; a focused button
keeps Space and Enter. They pause while the study tools, a word's lookup or the `?` list are open.

## Cards from a video

A word you add from the video page (Add to deck, Save this sentence or Reading card in its lookup) keeps the **sound of
its line** for its card (#554). The page cuts it from the video **on this device**, by playing the line once at normal
speed into a recording that only the page hears (you don't hear it, and the video goes on as before); it takes as
long as the line. The clip is the line from its start to its end, at most 15 seconds.

Where the clip is, a small play button sits after the sentence's source line ("From *title*, 10:05 ▶"): on the
word's page and on the card's answer while you study. It plays the line in the video's own voice.

The clip is **kept on this device only** (in the browser's storage), like the second subtitle: it is never uploaded,
synced to your other devices or put in a backup, and your server never sees it. Up to 50 MB of clips are kept per
person on a device, about a thousand lines; past that the oldest go first. Removing the video text from this device's
library or signing out here removes its clips. On another device, or once a clip is gone, the card shows its source
line as before and plays what it played before (the word's recording or a voice); there is nothing to set up. No clip
is cut while the video playing has another length than the one the text was made for, since its lines may not match.

## Back to the line

The source line of a sentence added from the video page ("From *title*, 10:05") is a link, on the word's page and on
the card's answer while you study: it opens the video page of that text **at that line**. The video was never kept,
so the page asks you to choose it again, as when [watching again](#watching-again) (the same text, the length
checked), and says the time it will open at. The video then opens **paused** at the start of that line, with the line
on screen, rather than where you stopped; from there it is the player as usual, and the line becomes your place in
the text.

Following the link from a card's answer leaves the study session before you grade that card, so it stays due; the
browser's back button brings you back to the session. Once the video text is removed from your library, the source
line is plain text ("· the book was removed") and opens nothing. A sentence of a video text saved in the Reader (not
on the video page) has no time, and its source line opens the Reader as for any text.

## Watching again

A video text is in your library with "Video · *file name*" under its title; its row opens the video page. The video
itself was never kept, so the page asks you to **choose the video** this text was made for (its name and length are
shown). If the file you choose has another length (more than two seconds apart), the page says the lines may not
match and plays it anyway. The video opens at the line where you stopped, on any device.

A video text is a library text like any other: bookmarks, highlights, backups and sharing treat it so; a shared copy
is a video text too, watched with the other person's own copy of the video.

## Limits

Subtitles inside the video file and videos from a link are not supported: the page plays a video file from your
device with a separate subtitle file. A clip for a card added before clips existed (or on another device) is not made
afterwards.
