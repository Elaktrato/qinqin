# Russian culture

A specialised course beside the Russian course (`ru-course`) and Travel Russian (`ru-travel`): how people in Russia
live, talk, eat and celebrate, for learners at about A2–B1, with explanations in English and German and stress marks
on every Russian example, sentence and text. Three sections: people (greetings and names, politeness, visiting a
home, food and the table), everyday life (family and generations, school and work, gestures, numbers and
superstitions, free time and pop culture) and the country (the shape of the year, regions and ways of speaking,
things everyone knows, life today). It describes everyday culture only, neutrally, and leaves out politics; facts
that change (public holidays, payment habits, apps) are given "at the time of writing" (December 2026). Format:
`docs/contracts/courses/README.md` (`kind: "special"`).

## Authorship and licence

- Author: written for qinqin by the project. The units and their order, the explanation notes, the quick checks, the
  choice of words for each unit, the sentences to build, the reading texts (a letter, dialogues, a blog post, an
  interview, a quiz…) and their English and German translations are original; nothing was copied or paraphrased
  from a textbook, a guide, a website or a published word list. The proverbs and set phrases quoted (Без труда не
  выловишь и рыбку из пруда, Утро вечера мудренее, С днём рождения! …) are common Russian usage.
- Licence: CC BY-SA 4.0 (Creative Commons Attribution-ShareAlike 4.0 International),
  https://creativecommons.org/licenses/by-sa/4.0/. See `LICENSE`. Credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin.
- Review: reviewed by agents acting as native-speaker teachers, not yet by a person.

## What the pack holds

`course.json` only. The words each unit lists are written forms (dictionary headwords such as `отчество`,
`приятного аппетита`, `часовой пояс`; a few with their stressed reading, such as `пора|пора́`); each server looks
them up in its installed Russian dictionary, so a word's meanings follow that dictionary's licence. The stress marks
of the examples were written by the authors and checked against the stressed forms of the installed dictionary and
word-form pack. The grammar lessons it names (`b1-each-other`, `b1-by-wish`, `a2-imperative`, `a2-instr-means`,
`a2-comparative`, `a2-time-expr`, `b1-aspect-negation`, `a2-po`, `a2-dates`, `a2-superlative`,
`b1-short-participles`, `b1-comparison-2`) are those of the bundled `ru-grammar` pack, shown in German from
`ru-grammar-de`. The source the file is generated from lives outside the repository (`gen.py` and its units); edit
the generator, not the JSON, when it is at hand.
