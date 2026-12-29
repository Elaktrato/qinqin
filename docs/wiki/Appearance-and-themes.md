# Appearance and themes

How qinqin looks is yours to choose: a colour theme for light and one for dark, an accent colour, the corners and spacing of the interface, the face used for hanzi and kanji, and reading settings that make text easier to read (text size, spacing, a font for dyslexia or low vision, high contrast and a reading ruler). The choice belongs to your account, so every device you sign in on gets it.

## Where to change it

- **Settings → Appearance and layout** (`/settings?tab=appearance`) holds the look: mode, themes, accents, the water, corners, spacing and the hanzi and kanji font; its row **Easier reading** (`/settings?tab=access`) holds the reading settings below. Each change is saved as you make it; **Reset to defaults** is text at the bottom.
- **Theme** in the account menu (your avatar, top right; in the phone drawer at the bottom) is a quick switch: it opens a list of the themes of the mode you see right now, each with a small swatch of its colours, plus **Appearance settings…**. Picking one saves it at once and keeps your accent when the new theme offers it. **Back** (or the left arrow key) returns to the account menu; Escape closes it.

## Mode, light theme and dark theme

- **Mode**: **System** follows your device's light or dark setting and uses the two themes below; **Light** and **Dark** stay on one of them.
- **Light theme** and **Dark theme**: one theme for each, shown as small tiles of the theme's colours with the name under each. With the mode on Light or Dark only that mode's tiles are shown; on System both rows are. Built in:

| Family | Light | Dark |
|---|---|---|
| qinqin | qinqin Day, qinqin High contrast light | qinqin Night, qinqin Deep, qinqin High contrast dark |
| qinqin Neon | Neon Day | Neon Night |
| qinqin Pigments | Celadon | Indigo |
| qinqin Pop | Bubblegum | Grape |
| Catppuccin | Latte | Frappé, Macchiato, Mocha |
| Rosé Pine | Rosé Pine Dawn | Rosé Pine, Rosé Pine Moon |
| Nord, Gruvbox, Dracula, Tokyo Night, Everforest, Kanagawa | | Nord, Gruvbox, Dracula, Tokyo Night, Everforest Dark, Kanagawa Wave |

The first four families are qinqin's own house themes (qinqin Day, Night and Deep, and the Neon, Pigments and Pop extras); the rest follow well-known editor themes. Themes an administrator installed as a **theme pack** come after the built-in ones ([installing packs](Admin-data-packs)). A row shows the themes made for its mode; a theme you chose for the other mode stays in it and selected, so you can see your choice.

- **Accent**: each theme has a few accent colours (the colour of links, the current section, primary buttons and the reader's word marks). Only accents that stand out at least 3:1 against the theme's background are offered. If your saved accent is not offered by a theme (after a theme change, or a choice made on another device), the theme's own default accent is used and your choice is kept.

A fresh account starts on **qinqin Day** (accent azure) and **qinqin Night** (accent cyan) with the mode on System. An account that chose a theme before keeps it.

Solarized Light and Dark are no longer built in (v0.11.0): the letter on a face (the round picture with a person's initial) could not reach the contrast every built-in theme must have. If you had chosen one, qinqin shows qinqin Day or qinqin Night in its place; your choice is kept, and it comes back if an administrator installs Solarized as a theme pack.

## Corners, spacing and the hanzi and kanji font

- **Corners**: Sharp, Soft (the default) or Round.
- **Spacing**: Compact or Comfortable (the default).
- **Hanzi and kanji font**: **Sans** (the default), **Serif** or **Kai**. Every Chinese and Japanese text in the app uses it: cards, entries, search results, lessons and the reader (unless the reader has a font of its own, see [Reader](Reader#display-settings)). The face follows the text's language, so simplified Chinese, traditional Chinese and Japanese each get their own forms; for Japanese, Kai is a textbook-style face.

  The faces come from **font packs** that an administrator installs (qinqin Sans, Serif and Kai for simplified Chinese, traditional Chinese and Japanese). A page downloads only the small slices of a face that hold the characters it shows. Without a pack for your choice, your device's own fonts are used and the option says so ("Uses your device's fonts; an administrator can install a font pack."). A slice that fails to load falls back to the device's fonts without a message.
- **Interface font**: menus, buttons and other interface text, as well as pinyin and romaji, use Figtree, which is built into the app and served by your own server, unless you pick a reading font (below).

## Reading

Settings for reading comfort, for example with dyslexia or low vision (#234), on Settings → Appearance and layout → **Easier reading**. Like everything on this page they belong to your account and apply on every device.

- **Interface text size**: 100 %, 115 %, 130 % or 150 % of your browser's own text size: menus, buttons, meanings, everything. Browser zoom still works on top.
- **Study text size**: 100 % to 200 %, for the Chinese and Japanese text you read: the reader, the study cards, the word in the lookup popup and on entry pages. A headword that is already large (a card's word, an entry page's head) grows at most 1.5 times. Lists and tags follow the interface size.
- **Font for Latin text**: **Standard** (Figtree), **Atkinson Hyperlegible** (designed by the Braille Institute for low-vision readers) or **OpenDyslexic** (designed for readers with dyslexia). It is used for the interface, meanings, translations and romanisation (pinyin, romaji); Chinese and Japanese text keeps its hanzi and kanji font, including the Latin letters and digits inside it. Both fonts come with qinqin as font packs that the server installs by itself; if an administrator removed one, your device's copy is used, else a similar font (Verdana, Comic Sans MS), and the option says so. Atkinson Hyperlegible has no third-tone pinyin vowels (ǎ ǐ ǒ ǔ ǚ): those letters come from the next font. Russian text is not changed by this choice: it is always set in PT Sans, because OpenDyslexic puts the stress marks beside some letters.
- **Russian text** is set in PT Sans (in the reader, **Serif** and **Kai** set it in PT Serif), with the stress marks over the right vowel; the interface stays in Figtree. Both come with qinqin as font packs, like the Latin fonts, and so does Marck Script, the handwriting the alphabet trainer shows.
- **Pronunciations in IPA** (German, Portuguese) are set in qinqin IPA, a font made from Noto Sans that has every IPA letter and puts the marks (ˈ, the nasal tilde in ɐ̃) in the right place, whatever font you chose for Latin text. It comes with qinqin as a font pack too.
- **Line spacing**: **Normal**, **Wider** or **Widest**: more room between lines everywhere, also in Chinese and Japanese text, where it keeps room for furigana and pinyin (in the reader too, horizontal and vertical).
- **Letter spacing** and **Word spacing**: **Normal**, **Wide** or **Wider**, for Latin text only; spaced-out hanzi would read as separate words, so Chinese and Japanese text keeps its spacing (its romanisation is spaced). The widest values together are the text spacing of WCAG 1.4.12.
- **Contrast**: **Like the device** (the default) switches to a high-contrast theme when your device asks for more contrast (macOS and iOS "Increase contrast", Windows contrast settings, Android's high-contrast text); **High** always uses it; **Standard** never does. The high-contrast light and dark themes reach 7:1 (WCAG AAA) for all text and accents; they replace the themes you picked while high contrast is on, and you can also pick them as ordinary themes.
- **Reading ruler in the reader**: a band behind the line you are reading in a book: the line under the mouse, the line you tap, or the line of the word that has keyboard focus. In vertical Japanese text it is a column. It never moves with an animation.

This device remembers your last sizes and spacing, so the app starts at your text size even before your account has loaded.

## Preview, saving and Reset

Every change shows at once, across the whole app, and the **Preview** shows body text, secondary text, hanzi and kanji samples, the primary action, the four grade colours, the reader's word marks and a Chinese sentence with its pinyin and translation at your reading settings. Each change is saved to your account as you make it ("Appearance saved."), so going back right after picking a theme keeps it; quick changes are saved one after the other, the last one last. **Reset to defaults** puts back the System mode, qinqin Day and qinqin Night with their accents, soft corners, comfortable spacing, Sans and the standard reading settings, and saves them; **Undo** next to it brings back what you had, until your next change. While you pick a theme for the slot your device does not use now (a dark theme on a light device), the page shows that slot; leaving the page returns to the mode in use. If a save fails the page says so and offers **Try again**; your choice stays on screen until you leave. Saving only writes what you changed, so a change made meanwhile on another device is not overwritten.

A theme switch you make fades the colours over briefly; with reduced motion asked for by your system it changes at once.

## What happens when...

- **The theme list cannot be loaded**: the page says so ("The theme list could not be loaded, so only the built-in qinqin Day and qinqin Night are shown.") and offers only those two.
- **Your saved appearance has not loaded yet**: you can try changes out, but they are not saved, and leaving the page returns to your last look.
- **Your group sets the theme** (the group permission **Change the theme** is off): the page says "Your group's settings set the theme. You can still change the reading settings." Mode, themes and accents then follow your group's defaults; the reading settings stay yours ([Groups](Groups)).
- **An administrator removes a theme pack** you used: you see your mode's default theme (qinqin Day or qinqin Night) instead; your choice is kept and comes back if the pack is installed again.
- **You open the app offline or before it has loaded**: this device remembers the colours you last used, so the app starts in your theme; a device that never saw your theme starts in qinqin Day or qinqin Night. Two accounts on one browser share that memory, so the second may see the first one's colours for a moment.

## Your own themes

**Settings → Appearance and layout → Make your own theme** opens the theme editor (`/settings/themes`).

- **Start from** any theme: one of yours is changed in place; any other becomes a new copy ("Nord (my copy)").
- Change each colour with the colour picker or by typing six hex digits (`#1e1e2e`; `#abc` and capitals are read too).
  The colours are grouped as in a theme file: surfaces (frame, page, raised areas, lines), text, states, the grade
  buttons and the accents (add up to 16, remove, pick the default). Derived colours (text on the accent, readings,
  error text, the focus ring, thin lines) are shown but follow from the others, so they stay readable.
- The **preview** paints a flashcard with its grade buttons, reader text with word marks, a highlight and the lookup
  popup, buttons, tags and the mastery steps, in the edited colours only; the rest of the page keeps your theme. On a
  phone it is on top, the controls below.
- The **contrast check** lists every pair with its ratio. A text colour below 4.5:1 **blocks saving** (the server
  refuses it too); a grade or accent below 3:1 is only a warning (such an accent is not offered in the picker).
- **Save** keeps it in your account, private to you (up to 32 themes); it then appears under "Your themes" in the
  light and dark theme lists, and **Use this theme** sets it right away. **Delete** removes it; where you used it,
  qinqin Day or qinqin Night takes its place.
- **Download theme file** saves a `.json` you can **import** again (here or on another server); an import opens the
  theme as a new draft and stores nothing until you save. **Download as a theme pack** saves a zip (licence CC0 1.0,
  naming the theme, not you) that an administrator can install for everyone in Server admin → Packs, with the usual review.
- A theme file holds colours only (`#rrggbb`): anything else, such as CSS or a web address, is refused.

## Contrast

All eleven qinqin house themes pass every contrast check, and the two high-contrast themes reach 7:1 everywhere. Some of the editor themes have pairs below the usual minimums (often their secondary text); qinqin then shows secondary and error text in a darker or lighter shade of its own so it stays readable. When an administrator installs a theme pack, Server admin → Packs shows the measured contrast of each of its themes.

## Your data

The appearance setting is one row of your account: it syncs to every device and is part of [your data](Your-data) (download and restore). Your own themes are kept in your account too, are in your download, are replaced by a restore and are deleted with the account. Credits for the built-in themes, Figtree and any installed font packs are on the Sources page.

## For client implementers

The theme file format, contrast rules, the derived colour tokens, the `appearance` row and your themes (`/api/themes/own`) are specified in `docs/contracts/themes/`; font packs and `GET /api/fonts` in `docs/contracts/fonts/`.
