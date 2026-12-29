# Accessibility

qinqin aims to work with a keyboard alone, with a screen reader, with high contrast and with text made easier to
read. This page lists what is there, how to study without a mouse or a pen, and what does not work yet.

## What qinqin checks

Every page of the web app is checked against WCAG 2.2 level AA in CI with axe: in qinqin Day at phone and desktop
width, in Night at phone width and, on the core screens, in Deep and both high-contrast themes. The check also covers states a page
load never shows: both sides of the Vocab, Reverse and writing cards (drawn and typed), a Word Salad card with a
tile placed, the study window, the reader's lookup popup and phone sheet, the account menu, the shortcuts overlay and
the browser add-on's pages. With the real Japanese packs installed it also covers the courses overview, a
phrasebook situation and its Show this screen, and a practice exam from its start screen to its report and print
view. Any finding fails the build, best-practice rules included. The answer side of the other
card types is not audited yet.

No one has yet gone through qinqin with a real screen reader (NVDA, VoiceOver or TalkBack) from start to finish. Reports
of what sounds wrong are welcome as issues.

## Seeing and reading

- **High contrast**: Settings → Appearance and layout → **Easier reading** → **Contrast**. **Like the device** switches
  to a high-contrast theme when your device asks for more contrast; the two high-contrast themes reach 7:1 for all text
  and accents ([Appearance and themes](Appearance-and-themes#reading)).
- **Windows high contrast** (forced colours): the interface keeps its outlines, focus rings and states in the system's
  colours.
- **Text**: text size, line, letter and word spacing, and a Latin font for low vision (Atkinson Hyperlegible) or
  dyslexia (OpenDyslexic), on the same screen.
- **Reading ruler** in the reader: a band behind the line you read, also the line of the word with keyboard focus.
- **Not colour alone**: tone colours can have a tone contour under each syllable (Settings → Reading aids → Visual
  aids → **Tone contour**, on by default), wrong and missing characters are struck
  through or underlined, and the suggested grade has a line as well as a wash.
- **Reduced motion**: when your device asks for it, nothing slides, fades or ripples, and a writing card moves to the
  next character at once.

## Using a keyboard

- The first Tab stop of every page is **Skip to content**.
- Every action that can be dragged also has buttons or keys: the home page's widgets and the workspace order (**Move
  up**, **Move down**), Word Salad tiles (**Alt+←** and **Alt+→**), a speaking take (the arrow keys).
- Press **?** for the keyboard shortcuts; Settings → Keyboard and lookup changes them.
- A study session works end to end from the keyboard: Enter starts it in the study window, Space shows the answer, 1
  to 4 grade, and focus moves to the next card.

## Screen readers

- Chinese and Japanese study text carries its language, so a screen reader pronounces it in that language, whatever
  the interface language.
- A grade button is named by what it shows ("Good 10m"), so voice control finds it, and a screen reader hears the
  rest ("next review in 10 minutes, key 3"); after a grade a short message confirms it.
- Moves made with buttons or keys instead of a drag are read out ("Japanese is now 2 of 3.", "学校 moved to position 2
  of 3").
- The writing pad reads out each accepted stroke and each mistake.

## Writing without drawing

Chinese and Japanese writing cards are drawn on the writing pad, which needs a mouse, a finger or a pen. When drawing is not possible for you, **type** writing cards
instead: Settings → Study → More study options → **Writing cards** → **Type the word**, for every writing card of the
workspace, or **Type instead** on a single card before you draw a stroke or take a stroke hint. Type the whole word with your keyboard or an
input method (pinyin, kana) and press Enter: each character is checked and the answer marks the wrong ones
([Flashcards: study sessions](Flashcards-study-sessions#card-types)). Choosing a character among an input method's
candidates is easier than drawing it from memory, so typed cards are Good when right (a step lower after a hint) and
never Hard on their own. A typed review
counts like a drawn one, also on the character mastery map.

The scripts trainer's kana have a **Type** mode beside **Write** ([Scripts trainer](Scripts-trainer)).

## Known limits

- **Drawing**: the scripts trainer's **Write** mode and a word's stroke-order animation have no typed or spoken
  counterpart; the stroke order is in the animation and on the pad only.
- **Speaking cards** need a microphone; leave the card type out in the study window if you cannot use one.
- **The Android app** uses the same web app, so the points above hold there too; TalkBack has not been tried on it.

## Related

[Appearance and themes](Appearance-and-themes), [Settings tour](Settings-tour),
[Flashcards: study sessions](Flashcards-study-sessions), [Finding your way](Finding-your-way).
