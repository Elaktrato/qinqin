# Photo lookup fixtures (#467)

Three photos of signs for the photo lookup's end-to-end tests (`e2e/tests/photo-lookup.spec.ts`) and the server's
real Tesseract test (`server/internal/recognize/tesseract_test.go`):

| File                   | Text                                                      | Read with                                    |
| ---------------------- | --------------------------------------------------------- | -------------------------------------------- |
| `zh-sign.jpg`          | 禁止吸烟 / 出口 (white on green)                          | `chi_sim+chi_tra`                            |
| `ja-sign.jpg`          | 東京駅 / 出口はこちら (blue on white)                     | `jpn`                                        |
| `ja-vertical-sign.jpg` | 定休日 / 月曜日, two columns top to bottom, right to left | `jpn_vert`, with a box drawn around the sign |

The texts are the project's own (CC BY 4.0, qinqin contributors). They were rendered by `render.py` with Noto Sans SC
and Noto Sans JP (SIL Open Font License 1.1, which puts no terms on documents made with the fonts), the files that
`scripts/prepare-font-pack.mjs` pins for the font packs. No photograph of a real sign is used.
