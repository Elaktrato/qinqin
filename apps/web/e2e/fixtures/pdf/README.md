# PDF fixtures (#469)

Three PDFs for the Reader's PDF import: the e2e tests (`e2e/tests/pdf-import.spec.ts`, the screenshot baselines in
`e2e/screenshots/pdf-import.spec.ts`) and the web unit test that reads them with pdf.js in Node
(`src/lib/features/reader/pdf/pdfjs.test.ts`).

| File              | What                                                                                                                                                                                                | Text                                                       |
| ----------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------- |
| `zh-text.pdf`     | two pages with a text layer, a subset of Noto Sans SC embedded; page 2 a paragraph wrapped over three lines, then an indented one                                                                   | 第一课 你好 / 你好！我在中国学习。…                        |
| `ja-vertical.pdf` | two pages set vertically in HeiseiMin-W3 through the predefined CMap `UniJIS-UCS2-V`, the font not embedded (its text needs pdf.js's CMaps); the second column of page 1 starts one character lower | 私は学校に行きます。/ 水を飲みます。/ 学生は本を読みます。 |
| `zh-scanned.pdf`  | two pages that are only JPEG pictures of text drawn with Noto Sans SC, no text layer                                                                                                                | 你好！我在中国学习。/ 我每天早上喝茶。我在中国学习中文。   |

Made by `render.py` (reportlab and Pillow): `python3 render.py <fonts dir> .` with the Noto Sans SC file that
`scripts/prepare-font-pack.mjs` pins (SIL Open Font License 1.1, which puts no terms on documents made with the font).
The output is the same bytes on every run. The texts are the project's own (CC BY 4.0, qinqin contributors).
