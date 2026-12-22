# Review record: Japanese interface catalogue (ja, #145)

## スターター単語: 欧州ポルトガル語 (2026-12-22, #748)
1 changed key (`sources.core.starterWords`: European Portuguese added to the languages of the Starter words and to the
teachers who reviewed them), read by one native-Japanese reviewer agent (an editor of interface texts) against the
English and the glossary. **Agent review only; no person has reviewed this string.** No blocking points.
- OK: 「欧州ポルトガル語」 (as in `settings.audio.voiceBrazilianOnly`), 「スターター単語」／「スターターモード」 (glossary),
  the list with 、 as in the other source credits.
- Not applied: 「・」 for the list before 「のネイティブ教師役」 (the catalogue's credits use 、).

## ロシア語のドリル: 名詞の性・動詞の体のペア・格変化 (2026-12-21, #722)
23 keys (`practice.genders.*`, `practice.aspectPairs.*`, `practice.caseEndings.*`: the three Russian drills of 練習;
`activity.source.drill.genders|aspectPairs|caseEndings.label|count`; `sources.credit.grammarDrills`), read by two
native-Japanese reviewer agents (R1 a localiser from Tokyo who knows the terms of Japanese textbooks of Russian, R2 a
university teacher of Russian in Kyoto; `claude -p --effort high`, no tools). **Agent reviews only; no person has
reviewed these strings.** Applied:
- R1, blocking: the credit's grammar (the subject of 選定・作成した and the source of the words were unclear); merged
  from both drafts: 「…で使う体のペアと穴埋め用の例文は、qinqinのために選定・作成したものです。単語とその変化形・意味は、
  インストール済みの辞書によります。…」.
- R2: 「動詞の体のペア」 for the title and the activity label and count (「体」 alone in a title can be read からだ),
  matching 「名詞の性」.
- Both: the descriptions of the aspect and gender drills split or reworded to one plain statement each
  (「学習中のロシア語の動詞について、体のペアを答えます。不完了体には完了体を、完了体には不完了体を選びます。」,
  「学習中のロシア語の名詞の性（男性・女性・中性）を答えます。」); R1: `caseEndings.description`
  「学習中のロシア語の名詞を短い文に当てはめ、必要な格の形を選びます。」; both: `caseEndings.choicesLabel` 「変化形を選ぶ」.
- OK from both: 名詞の性, 格変化, 男性・女性・中性, 完了体・不完了体, 「この名詞の性は？」, 「対になる完了体／不完了体の動詞は？」,
  「性を選ぶ」, 「ペアの動詞を選ぶ」, 空欄, and the counts with `other` only.

## テーマ別デッキ (2026-12-21, #726)
4 new keys (`flashcards.title.themeDeck` 「テーマ別デッキ」, `flashcards.theme.loadFailed`, `packs.type.decks`,
`packs.uninstall.decks`: the theme decks of deck packs under 「用意されたデッキ」 and their pack type in the admin's pack
list), read by two native-Japanese reviewer agents (R1 a localiser, R2 a teacher who edits UI texts for language-learning
apps; `claude -p --effort high`, no tools) with the related starter-deck and pack strings. **Agent reviews only; no
person has reviewed these strings.** OK from both as drafted.

## ロシア語の単語ページとカード (2026-12-21, #721)
27 keys (`entry.inflection.show`, `.hide`, `.case.genitiveRu`, `.pastAgreement`, `.compoundFuture`; `entry.word.*`: the
line under a Russian headword; `flashcards.card.gender.*`, `.pluralOnly`, `.aspect.*`: the marks on cards) and the
changed `settings.aids.genderColorsNote` and `.caseColorsNote`, read by two native-Japanese reviewer agents (R1 a
localiser from Tokyo who knows the terms of Japanese textbooks of Russian, R2 a university teacher of Russian in Kyoto;
`claude -p --effort high`, no tools) in two rounds, the second after the Russian teachers' review changed the English.
**Agent reviews only; no person has reviewed these strings.** Decided:
- **The genitive of a Russian table is 生格（2格）** (`entry.inflection.case.genitiveRu`; the open point of #710 above):
  both, and the German reviewers too: 生格 is the term of Japanese textbooks and dictionaries of Russian (a calque of
  родительный), numbered 1格–6格 as 主・生・与・対・造・前置; 属格 is the German, classical and general-linguistics term. German
  tables keep 属格（2格）.
- Both, blocking: the card mark of a biaspectual verb 「不完・完」 for 「両」 (not a dictionary mark).
- R1, blocking: common gender is not 通性 (Dutch and Swedish common gender); after the Russian teachers' review the
  English became "masculine or feminine", so 「男性または女性」 (round 2: OK from both), card mark 「男・女」.
- Both: `entry.inflection.hide` 「語形変化を閉じる」 (隠す reads as concealing); round 2, R1 preferred 隠す again to pair with
  表示, R2 kept 閉じる: kept 閉じる (round 1's agreement).
- Both: `compoundFuture` without the half-width spaces around the Russian 「…は<word>…</word>と不定形で表します：…」.
- R2: `genderColorsNote` 「性ごとの色」 and explicit 下線 (表示 no longer four times); `caseColorsNote` 「属格・生格は紫」 and
  「変化表」; 「造格は青紫」 for the new instrumental colour.
- Round 2, R1, blocking: the past note 「男の人なら…、女の人なら…と言います。複数形は性の区別がなく、…の一つだけです。」 (男性/女性 right
  after 主語の性 read as grammatical gender; 「複数形は一つだけ」 alone read as "one plural word").
- OK from both: 男性, 女性, 中性, 活動体, 不活動体, 単数のみ, 複数のみ, 不変化, 不完了体, 完了体, 両体, 「完了体：」「不完了体：」 before the
  partner, the card marks 男, 女, 中, 複, 不完, 完, 「語形変化を表示」.

## Chip 「差別語」 for a slur (2026-12-21, #789)
1 key: `entry.senses.mark.slur` 「差別語」 (the chip of a meaning that insults a group: an ethnic, religious or
homophobic slur; beside 「卑語」 and 「軽蔑的」, on cards, in the lookup popup, after the "more meanings" button and
before a search result's meaning), read by two native-Japanese reviewer agents (R1, R2; `claude -p --effort high`, no
tools). **Agent reviews only; no person has reviewed this string.** OK from both, as drafted: the standard term for a
word that disparages a group, stronger than 軽蔑的, in the 〜語 series of 卑語 and 俗語; 差別的 (a tone, milder), 侮蔑語
(any insult) and 蔑称 (names only) set aside.

## Topic labels credit names European Portuguese (2026-12-22, #747)
1 changed key (`sources.core.topicLabels`, the notice under "qinqin topic labels" on the Sources page): the teachers'
languages now 「中国語、日本語、ロシア語、ヨーロッパ・ポルトガル語」, the sources 「CC-CEDICT、JMdict、OpenRussian、英語版Wiktionary」.
Read by two native-Japanese reviewer agents (`claude -p --effort high`, no tools) with the English before and after.
**Agent reviews only; no person has reviewed this string.** Both: OK. Applied for consistency: 「英語版Wiktionary」, since
the app writes Wiktionary in Latin letters everywhere.

## Topic labels credit names Russian (2026-12-21, #723)
1 changed key (`sources.core.topicLabels`, the notice under "qinqin topic labels" on the Sources page): the teachers'
languages now 「中国語、日本語、ロシア語」, the dictionaries 「CC-CEDICT、JMdict、OpenRussian」. Read by two native-Japanese
reviewer agents (R1 a localiser, R2 a teacher of foreign languages to Japanese adults; `claude -p --effort high`, no
tools) with the English before and after. **Agent reviews only; no person has reviewed this string.** Both: OK as
drafted (three items with 、, not と, so 「単語と語義」 keeps the only と).

## リーダーのアクセント記号 (2026-12-21, #719)
3 new keys (`reader.display.stress`, `reader.display.smartStress`, `reader.display.hideStress`: the Reader's Display
panel in a Russian book, where the readings choice draws stress marks in the text instead of readings over it), read
by two native-Japanese reviewer agents (R1 a localiser from Tokyo, R2 a teacher of Russian at a university in Osaka;
`claude -p --effort high`, no tools) with the panel and its Chinese and Japanese siblings described. **Agent reviews
only; no person has reviewed these strings.** Applied:
- Both: `smartStress` 「自動（知っている単語のアクセント記号を隠す）」 for the draft 「…単語の記号を隠す」: bare 記号 is vague
  (it can mean punctuation). The English now says "stress marks" too.
- R1: `stress` 「アクセント記号を表示」, a verb phrase like its sibling 「単語の上に読みを表示」; R2 had the noun
  「アクセント記号」 OK as well (both: アクセント記号 is the usual term of Japanese textbooks of Russian).
- OK from both: `hideStress` 「記憶スコアが{score}以上の単語はアクセント記号を隠します。」 (as `hideReadings`).

## Portuguese conjugation tables (2026-12-20, #736)
14 keys (`entry.inflection.*`: the captions and labels of a Portuguese verb's tables, as in the German record), read by
two native-Japanese reviewer agents (R1 a localiser, R2 a university teacher of Portuguese; `claude -p --effort high`,
no tools). **Agent reviews only; no person has reviewed these strings.** Both: every string OK as drafted, with the terms
of Japanese grammars of Portuguese (完全過去, 不完全過去, 大過去, 過去未来 rather than 条件法, 接続法現在/不完全過去/未来, 人称不定詞,
命令法, 否定命令, 現在分詞 rather than 動名詞, 過去分詞) and no 〜形 suffix, unlike the German and Russian captions (現在形, 未来形): the
Portuguese captions are their own strings and keep one scheme. Not taken: 単純大過去 (the bracket's "simples" already
tells it from tinha falado) and the shorter 接続法過去 (consistency with 不完全過去).

## Grammar topic 「発音」 (2026-12-20, #738)
1 key: `grammar.tag.pronunciation` 「発音」 (the topic chip and filter of the sounds-and-spelling lessons of the
Portuguese grammar packs), read by two native-Japanese reviewer agents (R1 a localiser, R2 a teacher; `claude -p
--effort high`, no tools) with the Grammar list described. **Agent reviews only; no person has reviewed this string.**
Both: OK as drafted, as short as the neighbouring tags. Not taken: 「発音・綴り」 (R1) and 「発音・つづり」 (R2), both
offered only as optional, longer than the other tags.

## Word forms packs (2026-12-20, #716)
2 new keys (`packs.type.lemmaForms`, the heading of the new pack type in Server admin → Packs; `packs.uninstall.lemmaForms`,
the warning before uninstalling one), read by two native-Japanese teacher agents (R1, R2, `claude -p --effort high`, no
tools) with the list and the sibling strings (`lemmaRules`) described. **Agent reviews only; no person has reviewed
these strings.** Applied:
- `type.lemmaForms`: both: not 語形 (vague: word shape, word formation) but a heading tied to the 活用形 of the
  warnings; R1's 活用形 taken over R2's 活用形一覧 (shorter, beside 原形化ルール).
- `uninstall.lemmaForms`: R2's first sentence (～の認識がすぐに止まります, as the sibling warning); both: まったく (Russian
  lookups stop entirely); R1: the repeated その言語の dropped; R2: 手段 for 仕組み.

## Portuguese voice hint and older spelling (2026-12-20, #735)
2 keys: `settings.audio.voiceBrazilianOnly` (Settings → Audio of a Portuguese workspace when the device has only a
Brazilian Portuguese voice) and `reader.sources.olderSpelling` (the note on Project Gutenberg's Portuguese books), read
by two native-Japanese reviewer agents (R1 a localiser, R2 a teacher; `claude -p --effort high`, no tools) with the
screens described. **Agent reviews only; no person has reviewed these strings.** Applied:
- Both: `voiceBrazilianOnly` 「この端末には欧州ポルトガル語の音声がないため、ブラジル・ポルトガル語の音声で読み上げます。」
  (「欧州ポルトガル語」 is the usual name; 「ブラジルの音声」 did not say of which language). The English now says "a
  Brazilian Portuguese voice" too.
- `olderSpelling` 「旧表記」 (R1) for the draft 「旧綴り」, which both found unusual. Not taken: R2's 「旧正書法」, longer and
  more technical for a short note after a middle dot.
- Round 2: the new line above Gutenberg's list, `reader.sources.olderSpellingNote` 「これらの本の多くは1911年・1945年・
  1990年の正書法改革より前の表記で書かれており、ブラジル・ポルトガル語の本も含まれます。」 (added after the Portuguese
  teachers' review): OK from both reviewers.

## ロシア語の変化表と意味のない語 (2026-12-20, #710)
Nine new strings (`entry.inflection.case.instrumental`, `.case.prepositional`, `.case.short`, `.gender.masculine`,
`.gender.feminine`, `.gender.neuter`, `.tense.future`, `.tense.pastPlain`, `entry.senses.noMeaning`), read by two
native-Japanese reviewer agents (`claude -p --effort high`, no tools; an app localiser from Tokyo who knows the terms of
Japanese textbooks of Russian, a university teacher of Russian from Kyoto). **Agent reviews only; no person has reviewed
these strings.** Applied: `entry.senses.noMeaning` 「{language}での意味はまだありません。」 (both: with の, 「日本語の意味」
can read as the meaning of the word 日本語). Kept: 造格（5格）, 前置格（6格） (the numbering of Japanese textbooks, as
主格（1格）…対格（4格）), 短語尾形, 男性, 女性, 中性, 未来形, 過去形. The Russian teacher agents of #710 read the labels too and
agreed. Open: the shared genitive label 属格（2格） is the German grammars' term; Japanese textbooks of Russian say
生格. A Russian word page that names its cases per language is the word-page item (#721).

## 画面キーボード (2026-12-20, #712)
5 keys (`common.keyboard.*`: the keyboard button at the end of an answer or search field in a Russian workspace, the
on-screen keyboard's name for screen readers, its フォネティック key, and the names of its space bar and backspace key),
read by two native-Japanese reviewer agents (R1 a localiser, R2 a teacher; `claude -p --effort high`, no tools) with the
keyboard described. **Agent reviews only; no person has reviewed these strings.** Applied:
- Both: `name` 「{language}キーボード」 instead of 「{language}のキーボード」 (the usual compound for a keyboard layout).
- OK from both: `show` 「画面キーボード」 (a noun, one name for both states of the toggle) and `phonetic` 「フォネティック」
  (as the Cyrillic trainer; both: never abbreviate, never break inside the word). The first phone shot broke it over
  two lines; the key now takes the width of its word on one line.
- Not applied: R1 asked for スペース and 削除 for the screen-reader names of the space bar and backspace key; R2 had
  "Space" and "Backspace" OK as the shortcut screen names the same keys (`app.shortcuts.key.space`, `.backspace`), and
  screen readers say スペース and バックスペース for them. Kept for one name per key across the app.

## The Android app's own update (#731, 2026-12-20)
The 25 strings `banners.appUpdate.*` and `pwa.appUpdate.*` (the notice and Settings, About and licences, App updates)
were drafted by the builder and read by two reviewer agents (`claude -p --effort high`, no tools, each told to review as
a native Japanese translator of Android apps); the builder adjudicated. **Agent reviews only; no person has reviewed
these strings.** Applied: 「バージョン{version}が利用可能です」 (heading and About; 「準備ができました」 implied it was already
downloaded) in `banners.appUpdate.heading` and `pwa.appUpdate.ready`; the button 「許可」 (`banners.appUpdate.allow`) and
「あとで」 as the glossary's "Not now" (`banners.appUpdate.later`); 「Androidの確認画面でインストールを進めてください。」
(`banners.appUpdate.confirm`: 「アップデートを確認」 read as "check the update"); 「もう一度試すこともできます。」 (an offer, not an
instruction) in `pwa.appUpdate.cancelled`; 「最新です。{date}に確認しました。」 (`pwa.appUpdate.checked`); 「正しいqinqinアプリ」
(`pwa.appUpdate.error.apk`); 「足りません」 (`pwa.appUpdate.error.space`); 「アップデートの確認はオフになっています。」
(`pwa.appUpdate.off`); 「アプリがGitHubからダウンロードして検証したあと、Androidの確認画面が表示されます。」
(`pwa.appUpdate.readySub`: one 確認 meaning per string). Not taken: 「〜を利用できます」 (reviewer 1; both were good),
「チェック」 for the file's check (reviewer 2; 検証 is the more precise word).

## Browser add-on updates (2026-12-20, #754)

The 7 new keys of the add-on's update notice and its switch (`reader.addon.update.*`), read by two native-Japanese
teacher agents (R1, R2; `claude -p`, no tools) with the screens described and the glossary, then the revised strings
again by both. **Agent reviews only; no person has reviewed these strings.** Applied:

- Both: `available` 「バージョン{version}が公開されています。」 (no spaces around the number, as the catalogue; 利用できます
  read as usable at once, 公開されています says released and waiting to be fetched, apart from the Android app's "ready").
- Both: `later` 「あとで」 in hiragana, the glossary's "Not now".
- Both: `steps` names the ZIP file, ブラウザ without ー (glossary), the page name in 「」, 拡張機能 not three times; round 2
  (both): 「この拡張機能のフォルダー」 so it is not read as the browser's own extensions folder. Both found the English
  unclear ("Unzip it" had no file): it now says "Download the Chromium zip, unzip it into the add-on's folder …".
- Both: `privacy` あるかどうか, 確認します (as the switch), 「伝わるのは…だけ」 as `reader.addon.options.privacy`; round 2
  (both): ブラウザの種類 (not the vague ブラウザの情報), 伝わりません to match 伝わる, あなた自身のこと. Both found "nothing
  else is sent" too absolute; the English now says GitHub sees "your IP address and which browser you use, nothing
  else about you or what you read".
- Glossary: a section 「Browser add-on updates (#754)」.

## Sweep of the whole catalogue (2026-12-15, v0.14)
Every Japanese string was read again by native-Japanese teacher agents (`general-purpose` subagents, no person): the
362 strings that were drafted without a review (the PDF import #469, the photo lookup #467, #540, the natural voice and
Say it drafts of 2026-12-09/10, and every key added since 2026-12-13) at the bar of a first review, the server's mail
catalogue and the Android strings with them, and the other ~7,900 strings in seven parts at a light bar (only what a
careful reviewer would change: English left, wrong, clumsy, against the glossary). **Agent reviews only; no person has
reviewed these strings.** The sections above marked "not reviewed yet" are covered by this run. No English was left.
Applied (115): `admin.health.f.database.migrations.newer`, `admin.inactivity.confirmText`,
`admin.inactivity.reason.admin`, `admin.inactivity.reason.disabledByAdmin`, `admin.offsite.keepFewer`,
`admin.offsite.keepMore`, `admin.offsite.status.pausedByRestore`, `admin.security.registration.approvalHint`,
`admin.speech.cacheNote`, `admin.speech.cpu`, `admin.speech.engineFailed`, `admin.speech.engineMissing`,
`admin.speech.intro`, `admin.speech.memory`, `admin.speech.offerSub`, `admin.speech.secretInvalid`,
`admin.speech.secretMissing`, `admin.storage.clear.title`, `admin.storage.clearAIAudio`, `admin.storage.clearNamed`,
`admin.storage.quota.intro`, `admin.user.removePicture`, `admin.user.removePicture.text`,
`admin.user.removePicture.title`, `admin.user.resetLink`, `admin.user.resetLink.title`, `admin.user.revokeLink`,
`admin.users.sub`, `apiError.noEmailStep`, `apiError.packFetchDisabled`, `app.home.noWidgets`,
`app.maintenance.updating`, `challenges.card.yours`, `challenges.list.yourPart`, `challenges.page.yourPart`,
`challenges.tab.running`, `community.shared.byVotes`, `courses.build.sentence`, `courses.build.wrong`,
`courses.choose.later`, `courses.choose.romaji.showNote`, `courses.choose.saveFailed`,
`courses.choose.script.simplifiedNote`, `courses.choose.script.traditionalNote`, `courses.page.checksSkipped`,
`courses.status.current`, `entry.corrections.form.reviewed`, `entry.corrections.tab.all`, `entry.stats.lapses`,
`flashcards.anki.another`, `flashcards.anki.doneTitle`, `flashcards.anki.field`, `flashcards.anki.import`,
`flashcards.anki.importing`, `flashcards.anki.nothing`, `flashcards.anki.reading`, `flashcards.anki.title`,
`flashcards.title.anki`, `groups.admin.activity`, `groups.admin.intro`, `groups.class.page.title`,
`groups.dashboard.closedDays`, `groups.dashboard.openReports`, `groups.dashboard.pending`,
`groups.dashboard.pendingCorrections`, `groups.dashboard.tooFew`, `groups.members.you`, `groups.sub.activity`,
`groups.sub.title`, `inbox.item.studyTogether`, `journal.list.empty`, `mail:mail.confirmChange.body`,
`mail:mail.passwordChangeRequired.body`, `milestones.page.count`, `packs.available.cancelNamed`,
`packs.available.installNamed`, `packs.available.installed`, `packs.available.off`, `packs.available.progressLabel`,
`packs.contrast.color.chrome`, `packs.contrast.color.panel`, `packs.contrast.color.raised`,
`profile.sharedItems.deck`, `profile.sharedItems.rating`, `reader.addon.popup.signedIn`, `reader.book.photo.alt`,
`reader.comprehension.check`, `reader.comprehension.intro`, `reader.comprehension.level`,
`reader.comprehension.notQuite`, `reader.comprehension.wrongChoice`, `reader.comprehension.yourAnswer`,
`reader.pdf.drawing`, `reader.pdf.reading`, `reader.pdf.recognising`, `reader.pdf.scannedAll`,
`safety.block.alsoReport`, `safety.block.short`, `scripts.keyboard.bopomofo`, `settings.ai.banner.keyUndecryptable`,
`settings.audio.ai.lede`, `settings.features.scopeWorkspaceSub`, `settings.known.markTitle`,
`sources.speech.credit.onnxRuntime`, `sources.speech.lede`, `sources.speech.signedOut`, `stats.forecast.noWorkspace`,
`stats.map.studyLevels`, `stats.overview.noWorkspace`, `study.limits.reviews`, `study.outbox.items.reviews`,
`study.speaking.privacy.natural`, `study.speaking.status.recording`, `weekly.page.comparedBefore`,
`weekly.term.counting`.
Main lines: no spaces between Latin text or `{args}` and Japanese; no あなた outside the chat labels (自分の, お使いの);
／ as the row separator and （n） for tab counts; インポート for the Anki import; 不正解。 for "Not quite"; ログイン (not
サインイン); 通報, 訂正, 未承諾 in the group dashboard; 難易度 and 答え合わせ in the comprehension check; 〜中… for status
lines; サーバー管理者 beside グループ管理者; プロフィール画像; リセット用リンク; the theme colours of the contrast check as
in the theme editor. `reader.comprehension.showEnglish`/`hideEnglish` were retired for `showTranslation` 「訳を表示」 and
`hideTranslation` 「訳を隠す」: the translations follow the journal's explanation language now.
After the first PR review: `reader.comprehension.intro` 「選んだ難易度に合わせてAIプロバイダーが作成します」; プロフィール画像 in
`settings.account.storage.hint`; インポート in `apiError.ankiImportRunning`; 復習#回 in `study.outbox.queuedNotSaved`,
`account.data.droppedReviews`. The stats separators keep ` · ` (recorded below as deliberate).
After the second PR review: 「アカウント」 (the section's name) in `admin.overview.detail.manage`, `admin.email.dependents`
and `safety.queue.suspendWhat`, which now names サーバー管理者; the English source says Accounts there too.
After merging develop (2026-12-16): ログイン (not サインイン) in the new `admin.signin.rules.hint`,
`admin.signups.approveWhatProvider`, `apiError.oidcProviderDisabled`; ご自身 in `admin.branding.termsOn`.
Not taken: `admin.user.new.adminSub` (あなた自身 chosen on purpose on 2026-12-05) and `groups.page.youAdmin`
(「自分はグループ管理者」 reads worse than the reviewed form).

## 動画へのリンク (2026-12-13, #554)
1 new key (`reader.video.chooseAgainAt`, the choose-again step of the video page opened from a sentence's source link:
`chooseAgain` plus where the video opens), read by two native-Japanese teacher agents (R1, R2, `claude -p --effort
high`, no tools) with the screen described, the glossary and the existing strings (「このテキストの元になった動画…」,
『{title}』（{time}）より). **Agent reviews only; no person has reviewed this string.** Applied:
- Both: 例文 instead of the draft's 「あなたの文」 (unnatural in an interface; the glossary's example sentence).
- R1: 場面 for a point in a video (not ところ); R2: 「で開きます」, since the video opens paused there rather than
  playing from it. Result: 「例文の場面（{time}）で開きます。」

## カードのセリフ音声 (2026-12-13, #554)
2 new keys (`entry.sentences.playClip`, the accessible name of the small ▶ after a video sentence's source line, and
`entry.sentences.clipKept`, its tooltip) and 1 changed (`reader.video.stays`, the privacy line under the player, now
naming the lines' sound), read by two native-Japanese teacher agents (R1, R2, `claude -p --effort high`, no tools)
with the screen described, the glossary and the existing strings (「もう一度再生」, 「『{title}』（{time}）より」,
「セリフはこの端末にだけ保存されます」). **Agent reviews only; no person has reviewed these strings.** Applied:
- Both: `stays` 「単語を追加したセリフ」 (the learner adds a word from the line, not the line), and the second sentence no
  longer says "only the subtitles are saved" while the clips are saved on the device: R1's 「…に保存されるのは」 with
  お使いのサーバー (as in `secondSub`; the English now says "your server keeps only …" too). R2's 「このほかに」 was the
  other way out.
- Both OK: `playClip` 「動画のセリフを再生」 (as 「{what}の発音を再生」), `clipKept` 「この端末にだけ保存されています」.

## 動画の学習ツール (2026-12-13, #554)
38 new keys: 28 `reader.video.*` (the player's previous and next line, the study tools sheet: pause after each line,
the speed, the A–B loop, the second subtitle, the status line under the player) and 10 `app.shortcuts.*` (the scope
`video` and its entries in the shortcut list), read by two native-Japanese teacher agents (R1, R2, `claude -p --effort
high`, no tools) with the screen described, the glossary and the existing strings (「もう一度再生」, 「セリフ
{n}／{count}」, 「読み上げ：開始・一時停止・再開」, 「キーボードショートカット」). **Agent reviews only; no person has
reviewed these strings.** Applied:
- Both: `loopFrom` 「リピート始点：セリフ {n}」 (only point A is set; the draft read as a loop already running);
  `loopingLines` with the glossary's range mark 〜; `secondOther` 「別のファイルを選択」 (buttons in the noun or stem
  form); `secondRemove` 「外す」 (it comes off this video and can be added again; 削除 reads as deleting a file);
  `secondSub` with お使いのサーバー (R1's order, the formats beside 字幕ファイル); `videoLoop` 「A–Bリピート：始点・終点・解除」
  (each press sets a point); `videoSecond` 「第2字幕：表示・非表示」 (the list's 「X：…・…」 pattern).
- R1: `secondAlwaysSub` 「オフのときは、表示を選んだセリフでだけ表示されます。」 (who shows it and when; R2 found the draft
  fine).
- Both OK: `previous`, `next`, `tools`, `pauseAfter`, `pauseAfterSub`, `pausesAfter`, `speed`, `speedRate` (「{rate}倍」),
  `loop`, `loopSub`, `loopLine`, `loopStart`, `loopEnd`, `loopStop`, `loopingLine`, `second`, `secondAdd`,
  `secondAlways`, `secondShow`, `secondHide`, `secondReading`, `shortcuts`, the other shortcut entries and
  `scope.video` (「動画」).

## 字幕つきの動画 (2026-12-12, #470)
36 new keys: `reader.video.*` (the video page: choosing a video and its subtitles, the player, its subtitle bar and
the choose-again step), `reader.import.video`, `.watchVideo`, `.watchVideoSub` (the row on the Import page),
`reader.library.videoSub` (a video text's library row) and `entry.sentences.sourceAt`, `.sourceUntitledAt` (a saved
sentence's source with its time on the video), read by two native-Japanese teacher agents (R1, R2, `claude -p --effort
high`, no tools) with the screen described, the glossary and the existing strings (「デッキに追加」, 「ライブラリ」,
「『{title}』第{n}章より」, 「最大20 MB」). **Agent reviews only; no person has reviewed these strings.** Applied:
- Both: `watchVideoSub` 「動画はこの端末に残ります」; `videoSub` 「動画・{name}」 with the full-width ・ of `bookSub`;
  `loading` 「字幕を読み込み中…」 (the glossary's status pattern); `replay` 「もう一度再生」 (the glossary's replay term; a
  bare もう一度 is a grade button); `start` 「視聴を開始」 (見始める is odd on a button); `notVideo` with 時刻情報 (R1); no
  spaces around placeholders in `otherLength`, with 長さ before {saved} so 23:40 is not read as a clock time (R1's
  wording).
- Both: `sourceAt` 「『{title}』（{time}）より」: 「10:05より」 read as "from 10:05 on"; the brackets make it a place in the
  video. `sourceUntitledAt` 「無題のテキスト（{time}）より」 (R1; R2 proposed 無題の動画, but the source is the text).
- R1: `intro` 「…意味を調べ、そのセリフを例文としてデッキに追加できます。」 (the line becomes the example sentence);
  `privacy` and `stays` with 再生位置; `subtitlesHint` 「{language}の字幕ファイル（.srt、.vtt、.ass、最大20 MB）。」 without
  the colon the glossary does not list; `lineOf` 「セリフ {n}／{count}」 (セリフ, not 行, as everywhere else on the page).
- R2 and R1 together: `chooseAgain` 「このテキストの元になった動画（{name}、{length}）を選んでください。」 (R2's 元になった,
  R1's bracket form); `chosenVideo` 「{name}（{length}）」 (R2; the same form as `chooseAgain`).
- Both OK: the pickers, the full-screen buttons, `tapWord`, `tapWhilePlaying`, `beforeFirst`, `readText`, `title`.

## PDFをリーダーで読む (2026-12-12, #469)
31 new keys (29 `reader.pdf.*`: the PDF import's steps, its scanned pages and a PDF page in the Reader;
`reader.import.format.pdf`; `sources.core.pdfjs`) and 2 changed (`reader.import.fileHint`, `reader.import.fileLabel`
now name PDF). **Drafted with the change; not reviewed yet (no agent or person).** Wording follows the photo lookup
（「文字認識」「ご自身のキーを使ってAIプロバイダーに送信します」「1時間あたりの読み取り回数」）and the Reader
（「ページを表示」 like 「写真を表示」）; the engine choice reuses `search.photo.readWith`, `engineOffline`, `engineAi` and
`vertical`.

## Android: the home-screen widget and the app shortcuts (2026-12-12, #468)
New native strings in `apps/android/android/app/src/main/res/values-ja/strings.xml` (`shortcut_study`,
`shortcut_look_up`, `shortcut_add_word`; `widget_label`, `widget_description`, `widget_due`, `widget_new`,
`widget_streak_preview`, `widget_open_to_update`, `widget_updated`, `widget_look_up`, `widget_add_word`, the TalkBack
`widget_a11y_counts` and `widget_a11y_stale`, the plurals `widget_streak`, `widget_a11y_due`, `widget_a11y_new`,
`widget_a11y_streak`, each with `other` only) and 1 new web key (`search.start.add`), read by two native-Japanese
teacher agents (R1, R2, `claude -p --effort high`, no tools) with the widget described and the existing terms (学習,
復習, 新規, 今日の残り, 日連続, デッキに追加, qinqinで調べる). **Agent reviews only; no person has reviewed these
strings.** Applied:
- Both: the shortcuts (学習, 調べる, 単語を追加), 復習 and 新規 under the numbers, 日連続 and 「%1$s 更新」 OK.
- R1 (R2 as the shorter option): `widget_label` 復習カード instead of 復習するカード.
- Both: `widget_description` as one です/ます sentence with the button names in 「」 (the draft's 今の復習 was
  unnatural).
- R2 (R1 as its shorter alternative): `widget_open_to_update` アプリを開いて更新 (開いて更新 did not say what to open),
  and the TalkBack text to match.
- Both: no spaces between a number and its counter (復習%d枚, %d日連続); R2's 今日の残りの新規カード%d枚 (the existing
  今日の残り) instead of the draft's stacked 今日の新規の残り.
- R2: `search.start.add` 「単語を検索して、そのページからデッキに追加できます。」 (できます reads as a calm hint; the
  draft repeated 単語). Not taken: R1's 〜してください (an order).
- Not taken: both suggested a broader English widget name than "Cards due" (今日の学習); the widget leads with the
  cards due, and a new name would need German reviewed again. Left for the owner.
- 2026-12-13: the owner named the widget "Today's study"; `widget_label` is now R1's and R2's 今日の学習 (was 復習カード).
  `widget_description` is unchanged (it lists what the widget shows).

## 写真から調べる (2026-12-12, #467)
48 new keys: `search.byPhoto`, `search.photo.*` (the photo lookup page) and `reader.book.photo.*` (the photo of a Reader
text sent from it). **Drafted with the change; not reviewed yet (no agent or person).** Wording follows the journal's
photo to entry where the meaning is the same（「写真を撮る」「写真を選ぶ」「読み取り方法」「縦書きの日本語」「ご自身のキーを使ってAIプロバイダーに送信します」）;
Reader is 「リーダー」 as elsewhere in the catalogue.

## Android 17: the local network permission on the first-run screen (2026-12-12, #459)
7 new keys (`app.firstRun.localNetwork.title`, `.why`, `.maybe`, `.allow`, `.refused`, `.settings` and
`app.firstRun.saved.localNetwork`: the step that asks for Android 17's local network permission, its refusal and the
saved server that waits for it), read by two native-Japanese teacher agents (R1, R2, `claude -p --effort high`, no
tools) with the first-run screen's existing strings and the screen described. **Agent reviews only; no person has
reviewed these strings.** Applied:
- Both: 「アクセスを許可」 and 「設定を開く」 OK.
- Both: ローカルネットワーク instead of the draft's ホームネットワーク (the existing `problem.insecurePublic` already says
  ローカルネットワーク, and a school's server is not ホーム); the English source now says "local network" too.
- Both: the bracketed 「（Androidの仕組みです）」 read like an excuse added afterwards: the sentences start with
  「Androidでは、」 instead; 接続できません as in `saved.unreachable`; R2's 許可がないと (neutral before the person has
  decided) instead of 許可しないと.
- Both: `refused` says 「スマートフォンの設定」 (the phone's app is 設定; 「システムの設定」 read like translator wording)
  and keeps ［権限］→［付近のデバイス］ (Android's Japanese labels). Not taken: R2's longer path from the Settings app
  (［設定］→［アプリ］→［qinqin］→…): the button opens the app's own page, and the shorter path is calmer.

## Learner messages without the server secret's name (2026-12-12, #540)
4 changed keys, after the owner decided that learners should not read `QINQIN_SECRET`: each now says the server is not
set up and ends with 「管理者に問い合わせてください。」 (as `account.mfa.totpUnavailable` already did). **Drafted with
the change; not reviewed yet (no agent or person).** The admin pages (`admin.*`) keep the name.
- `account.mfa.totpUnavailable` 「このサーバーでは、認証アプリを使うための設定がされていません。管理者に問い合わせてください。」
- `apiError.secretUnavailable` 「この操作に必要な設定がサーバーでされていません。管理者に問い合わせてください。」
- `settings.ai.banner.noSecret` 「このサーバーではAI機能はオフです。AI機能を使うための設定がされていません。管理者に問い合わせてください。」
  (the first sentence kept as it was).
- `settings.ai.banner.invalidSecret` 「サーバーの設定に問題があるため、AI機能はオフです。管理者に問い合わせてください。」 (the
  old text named the variable and its format).

## Settings: the journal link without its arrow, Features without a second title (2026-12-09)
No new key and no new wording, so no reviewer run. `settings.ai.journalLink` lost its trailing `→` in every catalogue
(now 「日記の設定（添削への要望、解説の言語）」): the row is a link row whose chevron already says it opens a page. Removed from every
catalogue: `settings.features.title` (retired; Settings → Features shows its title in the back bar alone, from
`settings.screens.features`).

## Settings: romaji named, furigana left alone (2026-12-08, owner)
2 new keys (`settings.romanisation.titleRomaji`, `settings.romanisation.introRomaji`: the heading and intro of Settings →
Study → Romanisation in a Japanese workspace, which has the romaji switch alone) and 1 changed key
(`settings.romanisation.romajiNote`), after the owner read the general title as covering furigana too. Read by two
native-Japanese teacher agents (R1, R2, `claude -p --effort high`, no tools) with the screen described. **Agent reviews
only; no person has reviewed these strings.** Applied:
- Both: `titleRomaji` ローマ字 OK.
- Both: 非表示にできます instead of 隠します (the intro describes an option, and matches 表示しない), and the "Latin
  letters" back in the example; R2's intro taken: アルファベット表記, 引き続き for "still", and 非表示にしたローマ字 instead
  of 隠した読み (読み suggests the kana reading, the very confusion being fixed).
- Both: この設定 instead of このスイッチ (a radio group) and 非表示になりません; R2's note taken (専用の設定で切り替えられます).

## The removal notice and a removal no longer allowed (2026-12-06, #447, #448)

Three new keys (`mail.emailRemoved.subject`, `mail.emailRemoved.body`: the notice to an address that was removed;
`account.emailChange.stillRequired`: the link page after Agree when addresses became required meanwhile), read by two
native-Japanese teacher agents (R1, R2, `claude -p --effort high`, no tools) with the existing `mail.emailChanged.*`,
`mail.emailRemoveConfirm.subject`, related interface strings and the glossary. **Agent reviews only; no person has
reviewed these strings.** Applied:
- Both: the subject OK (削除 as in the confirmation mail; 外す is for group members). `stillRequired`
  「…削除の手続きは取り消されました。」 — a bare 「削除は取り消されました」 reads as "the deletion was undone".
- Both flagged 「メールで送れなくなります」 (no subject; reads as if the reader can no longer send them); R1's
  「メールで受け取れなくなります」 taken (the reader's side, like 「新しいアドレスに届きます」 in the "changed" mail);
  R2 proposed 「メールでは送信できなくなります」.
- Open for the owner (one each, both mails together): 「ログイン中のセッション」 vs the glossary's 「ログインセッション」
  (R1); bare 管理者 vs サーバー管理者 (R2). Kept so the new mail matches `mail.emailChanged.body`.

## The last pass: theme editor, scheduling page, signed-in devices (2026-12-05, #369)

Three new keys (`settings.themeEditor.defaultAccentChoice`, `study.sched.backToSettings`,
`settings.account.sessions.signOutNamed`), read by two native-Japanese teacher agents (R1, R2, `claude -p --effort
high`, no tools) with their screens described. **Agent reviews only; no person has reviewed these strings.** Applied:
- Both: `study.sched.backToSettings` 「スケジュール設定に戻る」 (the usual compound).
- `defaultAccentChoice` 「既定のアクセント」 and `signOutNamed` 「{device}からログアウト」: OK from both (既定 is the
  catalogue's word, 28 uses against 4 of デフォルト). R1's optional space before から is not taken: the device label
  is the browser's, which may end in kana.
- Nine retired keys deleted from every catalogue (as in de).
- Second round (the same day): `reader.entry.masteryStats`, `search.parts.intro`, `search.parts.greyed`, read by two
  more reviewer runs (R1, R2). Both: `search.parts.greyed` 「グレーの部品を加えると、該当する文字がなくなります。」
  (shorter, condition and result stated directly). R2 taken for `search.parts.intro` 「文字の中に見える部品を選んで
  ください。選ぶほど候補が絞られます。」 (見えている alone can read as "shown on screen"; R1 had it OK).
  `masteryStats`: OK from both.

## Server admin, part 2: the sections, Packs, Languages, AI, Moderation (2026-12-05, #367)

Sixty-one new or changed keys of the restyled admin sections and the new activity-log actions, read by two
native-Japanese teacher agents (R1, R2, `claude -p --effort high`, no tools) with the glossary. **Agent reviews only;
no person has reviewed these strings.** Applied:
- Both: `admin.bulk.everyone.heading` 「全員への一括操作」 (a noun phrase); `admin.overview.people` 「ユーザー」 and
  `admin.review.corrections` 「訂正」 (glossary); `admin.signin.setup` 「設定方法」; `admin.update.checking.title`
  「更新の確認」; `admin.inactivity.confirmText` with the two outcomes split (R2's wording);
  `admin.signin.reauthText` with ログイン (R2's wording); `settings.ai.custom.removeText` naming the endpoint (R2).
- R1 only, taken: `admin.audit.action.sharedDeckRemoved` and `admin.review.decline.text` 「公開を停止」 (取り下げ is the
  author's own withdrawal); `admin.inactivity.confirmTitle` 「アカウントの自動整理」; `admin.security.passwords.mustHave`
  「その他の必須条件」.
- R2 only, taken: `admin.security.requireMfaSub` 「…設定してもらいます」; `admin.security.providersSub` as a noun phrase.
- Both proposed 退避コピー for `admin.storage.prune.title`; the catalogue already says 「復元前のバックアップ」 for these
  copies (`admin.storage.backups`, `cat.backups`, the audit line), so the title follows that (builder).
- The rest OK from both.

## Study, second part: practice, notebook, course results, scripts, decks (2026-12-05, #360)
The 79 new keys of #360's second PR (practice, the notebook, course tests and results, the script trainer, grammar
practice, deck settings and publishing, ready-made decks, a card's details and filters, shared decks). Two
native-Japanese teacher agents (R1, R2, `claude -p --effort high`, no tools) read them with the glossary. **Agent
reviews only; no person has reviewed these strings.** Applied (both agreed unless named):
- Separators: no spaced half-width ·; a count in a tab or button goes in （） (`notebook.tab.all` 「すべて（{count}）」,
  `practise.button`, `reviewCardsCount`, `weakest.button`), label：value with a full-width colon
  (`practice.result.line`, `browse.panel.trailItem` 「{n}回目の復習：{grade}」, `grammar.practice.bestLine`),
  stat lists with ・ (`browse.panel.stabilityDifficulty`), titles with の (`grammar.practice.title` 「{point}の練習」,
  `system.levelsOf` 「{scheme}の級」, R2).
- Glossary terms: lapses 忘却回数 (`browse.filter.lapsesAtLeastRow`), カード#枚 (`browse.filter.show`), 第{n}問／全{of}問
  (`courses.player.question`), due 復習予定, Try again もう一度挑戦 (`translation.again`), share a deck 共有
  (`settings.publish`), HSK levels 級, サーバー管理者 (`publish.everyoneSub`), course placement 開始位置を決める
  (`placement.kicker`, R2; R1 「プレースメントテスト」).
- Wording: `summary.met` 「出てきた単語」, `translation.from` 「出題元」, `graduation.line` 「全#ユニット。…自由に選べます。」,
  `ready.intro` with 〜たり〜たりできます, `system.inYourDecks` 「追加済み {count}」 (pairs with 未追加), `shared.notFoundValue`
  「#語（スキップ）」, `browse.panel.everyReview` 「全#回…」.
- One reviewer, applied: `browse.panel.interval` 「間隔：{interval}」, `player.passWith` 「{percent}%以上で合格」 (R2);
  `build.parts` 「音節の構成要素」 (R1: 部品 is the glossary term for a character's components).
- Not as proposed: R1's `=1` branches in `browse.panel.trail` and `everyReview` (Japanese has the `other` category
  only; the count reads fine for one). The rest OK from both.

## Community and You, the inbox (2026-12-05, #364, #365)

The same 117 new keys (`profile.*`, `nav.community.*`, the new `friends.*` keys, `groups.start`, `inbox.*`,
`settings.reminders.people.*`, `settings.reminders.notify.inbox.*`), read by two native-Japanese teacher agents (R1,
R2, `claude -p --effort high`, no tools) with the glossary. **Agent reviews only; no person has reviewed these
strings.** Applied (both agreed unless named):

- Glossary terms: フレンド and フレンドリクエスト, never 友達 or 申請 (`nav.community.friends`, `profile.action.*`,
  `profile.audience.*`, `profile.preview.*`, `profile.privacy.groupRequests*`, `inbox.item.friendRequest`,
  `inbox.empty.text`, `friends.requests.wants`, `friends.sharing.note`, `people.friendRequests`); end a friendship
  フレンド解除; Not now あとで; streak 連続記録; グループ管理者, never a bare 管理者; the fallback error
  操作に失敗しました。…; the row separator ／ (`friendsSince`, `joined`, which is 登録, not 参加); `{count}/{max}`.
- `inbox.group.week` この1週間 (six days, not the calendar week); `inbox.item.cheer` 応援が届きました; challenge lines
  今日から始まります, 折り返し地点を迎えました; peer corrections are 訂正 (添削 is the AI's review:
  `journalCorrection`, `people.journal`); `deckComment` and `journalComment`: both proposed an `=1` case so one comment does not read さんたち; the catalogue
  rules allow no exact matches, so the builder wrote 「…に新しいコメントが#件あります（最新：{name}さん）」 instead; buttons in stem form (応援); headwords in 「」 (`upvote` R1, `correctionAccepted` R1); colour names
  水色, すみれ色, 翡翠色, 蓮色 (R1; R2 水色 only); `note.self` R1; `requests.waiting` 承認待ち (R2); `notify.inbox.title`
  新しい通知 (R1; R2 新着があります: not お知らせ, which is an announcement).
- The rest OK from both.

## Course lessons, decks and cards, grammar, scripts (2026-12-05, #360)

The 82 new or changed keys of the course stream and a lesson's start (`courses.stream.*`, `courses.start.*`,
`courses.roadmap.noneTitle`), the answer rows (`common.answer.*`), `common.action.done`, the grammar list and point
(`grammar.browse.*`, `grammar.lesson.*`), the scripts chart's actions (`scripts.practice.*`), the deck list
(`flashcards.list.*`), one deck's page (`flashcards.deck.*`), one word's cards (`flashcards.word.*`) and the tab titles
(`flashcards.title.*`). Two native-Japanese teacher agents (R1, R2, `claude -p --effort high`, no tools) read them, with
each place described and the glossary. **Agent reviews only; no person has reviewed these strings.** Applied (both
reviewers agreed unless a name is given):

- Glossary terms: 不正解 beside 正解 (`common.answer.notQuite`); lesson is レッスン, not 課 (`start.learn`,
  `start.grammarPoint`, `start.where` 「{unit}／レッスン{n}」); suspended is 出題停止中 (`deck.due.suspended`,
  `deck.tab.suspended`); エクスポート (`deck.export`); フィルター (`deck.filters`); 級別デッキ (`list.readySub`); due is
  復習予定 (`deck.tab.due`, `list.nothingDue`, `browse.due`).
- Spacing: no space around counters or Latin text, full-width ・ and ： (`start.grammar`, `start.words`, `deck.kinds`,
  `deck.meta` 「{words}・{cards}・復習予定{due}枚」, `deck.metaVacation`, `list.searchAll` 「全{n}枚のカードを検索」,
  `list.ankiSub`, `lesson.nextReview` 「次回：{when}」).
- `scripts.practice.startDue` 「{mode}・復習{count}件」 (the word for due was missing).
- `start.begin` 「レッスンを開始」; `start.part.say` 「単語を発音する」; `stream.toTake` 「未受講」; `deck.due.now` 「今すぐ」;
  `word.deleteQuestion`, `word.gone`, `word.make` 「作成するカード」; `practice.more` 「ほかの練習方法」.
- Where they differed: `start.part.meet`, `start.part.characters` 「単語を覚える」, 「文字を覚える」 (R1; R2 「〜を知る」);
  `list.emptyText` 「自分の級に合ったデッキ…」 (R1; R2 「今の実力に合った」); `word.inDeck` 「「{deck}」内」 (R2);
  `lesson.dueNow` 「今すぐ復習」 (R2; R1 「復習予定」).
- One reviewer, applied: `list.ready`, `list.readyAction`, `title.ready` 「用意されたデッキ」 (R1); `browse.emptyTitle`
  (R1); `start.part.read` 「本文を読む」, `deck.deleteDeckText`, `deck.emptyText` (R2). The rest OK from both.

## Read and Journal (2026-12-05, #362)
The 37 new or changed keys of the Read place (`reader.places.*`, `reader.library.{continue,bookSub,moreNamed,deleteText,emptyHintAdd}`),
the Import page (`reader.import.{own,libraries}`), the word popup (`reader.study.{actions,deckShort,sentenceShort,inStudyNamed}`,
`reader.entry.{entryShort,openNamed,mastery,tags,inDecks}`), the reader's top row (`reader.rail.marks`,
`reader.book.progress*`) and the journal list and entry (`journal.list.{idea,write,talk,photo,entries,chars,count}`,
`journal.status.*`, `journal.editor.{back,deleteWhy}`), read by two native-Japanese teacher agents (R1, R2,
`claude -p --effort high`, no tools) with each place described (four tiles in a 360 px grid) and the glossary.
**Agent reviews only; no person has reviewed these strings.** Applied, agreed by both unless named:
- Glossary forms: 第{n}章／全{count}章 (`reader.book.progress`, `reader.library.bookSub`); デッキ#個に収録
  (`reader.entry.inDecks`); 日記#件 (`journal.list.count`: noun + counter); book titles in 『』
  (`reader.library.deleteText`, `moreNamed`); 学習対象 for "in study" (`reader.study.inStudyNamed`: 学習中 is the card
  state); 会話相手と話す (`journal.list.talk`: 練習 is the Practice area).
- `journal.editor.back` 日記一覧に戻る (日記 alone is one entry); `journal.list.idea` 今日のお題 (a writing prompt);
  `journal.status.allCorrect` 訂正なし (正解 is quiz language; pairs with 訂正#件); `reader.places.label` 読書メニュー
  (読む場所 sounds physical).
- `reader.entry.mastery` 習得度 (R2: 習熟 is the Mastered stage's name); `journal.editor.deleteWhy` 添削結果 (R2);
  `reader.library.deleteText` 削除されます (R2).
- Source changes both asked for, made in English too: `reader.book.progressLabel` "Reading progress" / 読書の進捗;
  `reader.library.moreNamed` "More actions for {title}"; the Library tile is "Libraries" / 無料の本 (R1: ライブラリ
  clashed with the workspace's own library).
- Not applied (one reviewer each): `reader.entry.entryShort` 辞書 and `reader.study.sentenceShort` この文 (R1; R2 OK
  with 項目 and 例文). Left for the owner's review.
- The rest OK from both.

## Home and the Study hub (2026-12-05, #358)

The 62 new keys of Home's head (`app.home.*`), the start offer (`app.home.start.*`), the Study all sheet
(`study.start.*`), "What to study" (`study.choose.*`) and the Study place's counts
(`study.place.{due,toPractise,cards,grammar,nothingDue}`), read by two native-Japanese teacher agents (R1, R2,
`claude -p --effort high`, no tools) with each place described and the glossary. **Agent reviews only; no person has
reviewed these strings.** Applied, agreed by both unless named:

- Glossary terms: カード / 単語カード (`area.flashcards`), 聞き取り (`area.listening`); HSK and course levels are 級
  (`study.choose.level` 級別 (R2; R1 級), `levelNote`, `whatLevelNone` 級を選択, `start.knownSub` 「知っている級を既知と
  して登録します。」), the placement is 開始位置を決める (`start.check` 「まず開始位置を決める」, `checkSub` R1's wording);
  「Not now」 is あとで; buttons take 開始.
- Due is 復習 / 復習予定, never 期限 (deadline): `place.due` 「復習 {count}」, `deckDue`, `deckNothing`, `nothingDue`
  「今は復習予定なし」 (R2), `start.all` 「復習予定すべて・{count}」.
- Never あなた: `level.title` 現在のレベル (R2; R1 レベル). 学習中 is the Learning stage: `studying.title` 学習している
  内容 (R1; R2 学習対象).
- `start.known` 「すでに少し知っている」 (もう少し means "a little more").
- Counters: カード#枚 (`place.cards`, `studyAllName`), 文法#件, マイデッキ・{total}個中{count}個.
- Improve, applied: `loading` 〜中…, `progressText` without the stray space, `courseSub` and `starterSub` as full
  ます sentences, `length` 学習量, `mixIn` 出題に含める (R1; R2 含める項目), `day.studied` 〜を学習 (R2),
  `minutesToday` 今日{count}分学習 (R2).
- Noted (R1, R2): `study.start.whatLevel` shows the level name as the server has it (HSK「3」, JLPT「N5」); no 級 is
  added, since 「N5級」 would be wrong. Not applied: `start.kicker` separators (one reviewer each, different
  proposals). The rest OK from both.

## The v0.10.0 string review (2026-12-03, #376)

### Who reviewed

- **Reviewer A, "佐藤先生"**: an agent acting as a native-Japanese teacher and software localiser.
- **Reviewer B, "高橋先生"**: an agent acting as a native-Japanese teacher and software localiser.
- **Adjudicator**: an agent acting as a senior Japanese localisation editor and native Japanese teacher. It applied
  the findings, settled the keys where A and B disagreed, and swept the whole web and mail catalogues for the
  decisions below.
- Date: 2026-12-03.

Both reviewers read the same 1,496 keys independently (every web and mail string added or changed in v0.10.0 since
the 2026-12-02 budget decision stopped per-issue reviews: friends, challenges, groups, the activity feed, shared
journals, decks, mnemonics and books, moderation, corrections, announcements, maintenance, inactive accounts,
sign-in services and the new mails), with the developer's note for each key and this glossary. **No person has
reviewed these strings.** They ship as reviewed by agents only; a native speaker should still read them.

### Counts

| Reviewer | error | improve | total | glossary proposals |
|---|---|---|---|---|
| A (佐藤先生) | 24 | 80 | 104 | 15 |
| B (高橋先生) | 34 | 71 | 105 | 16 |
| total | 58 | 151 | 209 | 31 |

The findings cover 138 keys (135 web, 3 mail); both reviewers flagged 71 of them.

| Outcome | A | B | total |
|---|---|---|---|
| applied as proposed | 83 | 76 | 159 |
| merged (the other reviewer's wording, a combined one, or adapted to a decision) | 18 | 28 | 46 |
| decided against | 3 | 1 | 4 |

Every error finding is fixed. Decided against: A's 管理者 for "moderator" in `flashcards.shared.comments.hidden`,
`flashcards.shared.hidden` and `notes.shared.hidden` (see the moderator ruling), and B's 最終利用 in
`account.linked.lastUsed` (a linked account is a sign-in credential: 最終使用 as `account.passkeys.lastUsed` and the
access tokens; 最終利用 stays for a person's activity). The sweep changed 15 more strings that neither reviewer
flagged (below). Rating decimals need no change for Japanese: 「★4.5」 keeps the full stop.

### Glossary decisions

| Term | Before | Now | Why |
|---|---|---|---|
| moderator(s) | モデレーター / 管理者 mixed | モデレーター (B) | moderation is a function that server admins and group admins both perform; 管理者 is the admin role, and a bare 管理者 must not stand for group admins (#313). Where the role matters: サーバー管理者 / グループ管理者 |
| nudge | 通知 | 声かけ (声かけをミュート / 声かけのミュートを解除) | A, B: 通知 stays for push, mail and device notifications only |
| friend / end a friendship | フレンド, one 友達; 削除 | フレンド / フレンド解除 | A, B (解除: B); friend requests keep 承認 / 拒否 (SNS convention) |
| accept / decline a shared-goal proposal | 承認 / 拒否 | 承諾 / 辞退 | A: a proposal is accepted like an invitation (#313) |
| learner / student / member | 学習者, 生徒, メンバー | 生徒 only for class assignments; メンバー for a group's people; ユーザー for other accounts | A: admin text and "other learners" are ユーザー (#310); 学習者 is not used in new UI text |
| mnemonic | 覚え方 | 覚え方 | A, B: already consistent |
| Report (to moderators) | 通報 / 報告 mixed | 通報; 報告 only for AI-example and picture reports | A, B: the buttons open the same #329 dialog |
| applaud | 拍手する（現在#件） | 拍手 (「{name}さんに拍手（現在#人）」) | A: verb-stem label; one clap per person |
| Activity feed | アクティビティ (permission) | マイルストーン; permission マイルストーンの共有 | A, B: アクティビティ only for the group admins' numbers view, the admin overview and stats |
| さん after usernames | mixed | social text yes (friends, challenges, feed, shared journals, mnemonics, books); admin, moderation (safety.*, incl. block and report) and audit text no | A, B |
| review-queue states | 保留中 / 完了 | 確認待ち / 対応済み | A, B (保留 is bury); B's 却下・取り消し not taken: the tab name pairs with safety.queue.closed |
| separator in a row | ・ | ／, or label：value where the first part is a kind (グループ：{name}) | A: ・ between a name and a date or version reads as "and"; stat lists keep ・ |
| Latin names in Japanese text | Yomitan の辞書 | Yomitan辞書, .zipのまま | A, B (Yomitan辞書 as the older strings) |
| "That did not work. Try again." | うまくいきませんでした。… | 操作に失敗しました。もう一度お試しください。 | the 2026-11-29 rule; 9 strings |
| status lines | 〜を読み込んでいます… | 〜を読み込み中…, 追加中… | the 2026-11-29 rule; waiting lines (回答を待っています…) stay |
| sign in / sign-in page | サインイン / ログイン画面 | ログイン / ログインページ | A, B; ログインページ as the four older strings |
| level (course, HSK, JLPT) | レベル | 級 (「（3級）」) | A, B |
| "Switched off, the person is also out of reach for others (there)." | ほかの人からも届かなくなります。 | オフにすると、ほかの人もこの機能で本人とやり取りできなくなります。 | A found it awkward, B gave a subject; 本人 as the other permission hints; social: …ほかの人も本人とやり取りできなくなります。 |
| plain text | テキストのみ | プレーンテキスト（です。） | B, A |
| range | ～ | 〜 (U+301C) | B |
| publish a deck | 公開 | 共有 | B: every deck string says 共有 |
| rating summary | 5点中4.5点 | 5点満点中4.5点 | B; the decimal stays a full stop |

### Notable corrections

- Meaning: `challenges.total.hint` (the total counts only the people you can see, not "the number of people");
  `app.maintenance.reading(Until)` (reviews done during maintenance, not "the current review");
  `groups.feed.preview.off` (the group does not see it, not the learner); `groups.class.done.marked`
  完了（自己申告）, apart from the automatic 完了; `admin.corrections.introGroup/introServer` 辞書の内容より優先して
  (not the calque 辞書の上から); `admin.maintenance.ended` (the devices send the waiting changes);
  `entry.corrections.form.reason` 間違っている理由 (the English asks why, not where); `challenges.leave` /
  `left` チャレンジへの参加をやめる (not ending the challenge); `admin.inactivity.preview.now` 現時点の対象.
- Terms: 項目 (dictionary entry) no longer used for books and journal entries in the storage strings (参照元なし);
  `apiError.oidcSubjectTaken` このサービスのアカウント (#337); `groups.class.mine.intro` グループ管理者;
  `admin.inactivity.alwaysExempt` サーバー管理者.
- Register and labels: 参加 / 除外 as stem buttons; 選択…; 公開予定 and 通常 for the announcement chip and
  importance; 開始日時 / 終了日時 for the date fields; 評価の高い順 / インポート数の多い順; 共有設定を保存.
- Mails: `mail.announcement.body` full-width colon; `mail.journalActivity.body` ご自身が共有またはコメントした日記;
  `mail.inactiveDisabled.body` ログインできなくなりました (B asked for 今後; a change of state fits better, since the
  next line says how to get the account back).

### Sweep outside the flagged keys (15 strings)

さん in `friends.add.askNamed`, `friends.goal.barNamed`, `friends.goal.proposeNamed`, `friends.nudge.sendNamed`,
`friends.nudges.keepGoing`, `friends.nudges.studyTogether`, `friends.requests.acceptNamed` / `cancelNamed` /
`declineNamed`, `challenges.people.barNamed`; `announcements.editor.signInHint` ログインページ;
`announcements.editor.problem.end` 終了日時は開始日時より後に; `groups.permissions.key.publishDecks.hint` 共有;
`admin.storage.item` {kind}／{owner}; `packs.contrast.color.accent` アクセントカラー（{name}） (no space before the
placeholder; it is also embedded as {bg} in {bg}上の{fg}). Left as they are: 調べています… and the 〜を待っています…
waiting lines (glossary), number labels such as 復習 {count} (glossary), 通知 in the reminder settings (real
notifications), 公開範囲 in the deck dialog, and the stat lists joined with ・.

## Who reviewed

- **Reviewer A, "佐藤先生"**: an agent acting as a native-Japanese teacher, at high reasoning effort.
- **Reviewer B, "田中先生"**: an agent acting as a native-Japanese teacher, at high reasoning effort.
- **Adjudicator**: an agent acting as a senior Japanese localisation editor and native Japanese teacher. It applied
  the findings, settled the keys where A and B disagreed, and ran the glossary decisions across the whole catalogue
  and the mails.
- Date: 2026-11-29.

Both reviewers read every string independently: the 24 interface chunks, the mails and the Android strings. They
did not see each other's findings. **No person has reviewed the catalogue yet.** It ships marked as reviewed by
agents; a native speaker should still read it.

## Counts

Findings per reviewer:

| Reviewer | error | improve | total |
|---|---|---|---|
| A (佐藤先生) | 4 | 125 | 129 |
| B (田中先生) | 5 | 119 | 124 |
| total | 9 | 244 | 253 |

The findings cover 181 string keys plus 9 glossary-level proposals (11 findings). Both reviewers flagged 63 of
the keys.

What happened to them:

| Outcome | A | B | total |
|---|---|---|---|
| applied as proposed (incl. glossary proposals adopted via the decisions file) | 87 | 82 | 169 |
| merged (the other reviewer's wording, a combined one, or adapted to a glossary decision) | 33 | 40 | 73 |
| fragment finding fixed in code (the string itself was right) | 5 | 0 | 5 |
| skipped | 4 | 2 | 6 |

All 9 error findings are fixed. The glossary sweep changed 47 more strings that neither reviewer had flagged
(see below). Every chunk, `mail.ja.json` and `android.ja.json` passes `tools.py check ja` with 0 errors (the
"unchanged from English" notes are format-only strings such as `{scheme} {level}` and `{count} / {max}`).

## Glossary decisions

Binding, from `glossary-decisions-ja.md`, now written into `glossary-ja.md`.

| Term | Before | Now |
|---|---|---|
| "Not quite." (wrong answer) | 惜しい。 | 不正解。 |
| emailed codes (2FA method) / the code | メールでのコード | メール認証 / メールのコード |
| registration states | 公開・招待制・停止 | 受付中・招待制・停止中 |
| "Hint shown: X" | ヒントを表示：X | ヒント（X）を表示しました。 |
| home page | ホームページ | ホーム画面 |
| due count label | 予定 {n} | 復習 {n} (prose: 復習予定) |
| map stages Growing / Solid; filter In progress | 学習中 / 定着; 学習中 | 成長中 / 安定; 学習途中 |
| words you study | 学習中の単語 | 学習している単語 (short label 学習対象) |
| opposites | 反対語 / 対義語 | 反対語 |
| あなた / あなたの | ~25 strings | dropped or 自分の / ご自身の / この / お使いの / 登録済みの; kept only for the two chat speaker labels |
| Always / Never | 常に / 表示しない | 常に表示 / 表示しない |
| status lines | 読み込み中。 / 送信中。 / 読み込み中 | …中… |
| Writing card | 書き取りカード | 手書きカード |
| Sentence card in prose | 文のカード | 並べ替え |
| counters | カード #枚 | カード#枚 |
| a browsed (possibly past) week | 今週… | この週… |
| anatomy parts of 日 / 月 | ひ / つき | 太陽 / 月 |

Sweep outside the flagged keys (47 strings): 7 wrong-answer strings (惜しい), 7 emailed-code strings (including the
admin switch for passwordless sign-in by emailed code, now メールで届くコードでのログイン, and
`account.otp.emailCode` = メールのコード), 11 home-page strings, 6 due-count labels, 3 hint-shown notes, 3 map
stage/filter labels, 7 "words you study" strings (`lookups.state.learning` and `settings.levelCheck.learning` became
学習対象), `entry.study.added` (並べ替え), and the registration labels 受付中 / 停止中. 予定 was left where it means a
plan or a scheduled vacation, 公開 where it means published or public, 今週 where the string has a separate
past-week variant, and 学習中 where it is the learning state or a lesson "Now".

## Notable corrections (errors and the most visible fixes)

Meaning
- `flashcards.system.levels`: （3級） → （全3級）: the count of levels read as the level name "grade 3" (A and B).
- `account.backup.entryNotes`, `admin.delete.preview.keyedRows`: ノート → メモ: the learner's own notes, not
  Anki notes (A).
- `apiError.emailUnverified`: "the address must be in use on this server" → このサーバーでメールアドレスの利用が有効に
  なっている必要があります (B; the server checks that email addresses are switched on).
- `weekly.badge.allVacation`: 今週はずっと休暇中 → この週はずっと休暇中: the chip also shows on past weeks (A).
- `reader.addon.options.problem.server`: 〜から入力してください ("enter from") → 〜で始まる…を入力してください (B).
- `settings.vacation.cancelLabel`: 休暇{period}を取り消す → 休暇（{period}）を取り消す: the period phrase misparsed (A, B).
- `study.summary.dueDot`: 件が予定・ → 件が復習予定・ (A, B).
- `practice.conjugation.family.potential`: 可能（〜できる） → 可能（〜える／〜られる）: 〜できる is only する's potential.
- `reader.contents.currentSuffix`: （読書中） → （現在の章）; `journal.margin.label`: 余白 ("blank space") → 欄外の訂正.
- `stats.summary.studied`: 今月の学習 → 今月の学習時間 (the value is a duration).

Register and naturalness
- うまくいきませんでした → 操作に失敗しました (5 strings).
- Field labels for one's own password: 〜を確認するための自分のパスワード → 自分のパスワード（〜の確認用）(5 strings).
- `settings.account.delete.lastAdmin`: あなたは最後の管理者です → ほかに管理者がいません。
- Mails: 誰かがあなたのパスワードを知っています → 第三者にパスワードを知られています; the email-changed mail now says
  ログイン中のセッションを使える第三者によって変更されています。
- `activity.source.review.count`: reviews counted with 回, not 枚.
- `practice.round.position`: 問題 1/10 → 第1問／全10問.

## FRAGMENT findings

Fixed in code (the adjudicator only translated the messages):
- lists: joined with the locale's list separator (、) instead of an ASCII ", " (`account.backup.restores`,
  `flashcards.delete.split`);
- book titles: `lookups.where.book` = 『{title}』;
- a word's details: `account.backup.unresolvedWord` = {word}（{details}）;
- the reader's add result: `reader.words.joinClauses` = {before}。{after}; `reader.words.addedJoined` reworded to
  すでにカードがあった#語も同じデッキに加えました so it reads after 。;
- today's reviews bar: `stats.reviewsPerDay.dayToday` = {day}（今日）：復習#回.

Reworded as pieces, still joined in code:
- the lookup history's add result (formatList, 、): stems + `lookups.add.done` = {parts}しました。, giving
  「Xに新しいカードを3枚追加、2語をデッキに登録しました。」;
- the deck delete split: nominal pieces after 内訳：, giving 「…カード5枚の内訳：「X」に残る2枚、「一般」に移る3枚。」;
- the study summary line (deck mode): 「12 枚のカード（デッキ 2 個）・ 3 件が復習予定・ 5 件が新規」; the level mode
  still reads 「120 語／ HSK 3級 · 3 件が復習予定・…」 (one message per line with the numbers as arguments would be the
  real fix);
- the library's book count: 本#冊： followed by the workspace label (unchanged);
- the words widget: 「120 語がデッキにあります・ 30 枚の新規カードが学習待ち」 (mixed sentence/noun style remains).

## Skipped findings

- A `reader.library.booksIn` and B `reader.library.booksIn` (本#冊があるワークスペース：): needs a code change (one
  message with the workspace); B's piece is longer and no clearer under the heading ほかのワークスペースの本.
- B `entry.badges.derived` (単語から): no clearer as a badge; the tooltip now explains it, badge stays 推定.
- A `settings.vacation.scheduled` (予約済み): the button became 休暇を登録 (B), so 予約済み no longer matches; 予定 pairs
  with 期間中.
- A `study.aids.wordMap.opposites` / `.text.opposites` (対義語): the decision chose 反対語 everywhere.

Judgement calls where neither proposal was taken verbatim: `widgets.plan.description` (A asked for a 〜を表示します
sentence, but the sibling widget descriptions are noun lists, so it became 受験目標と必要なペース、予定に対する進み具合。),
`settings.ai.note` (billed to the key's account), `journal.talk.privacy` and `journal.credit.anthropic` (ご自身の, as
自分の after サーバーが would read as the server's own key), `courses.roadmap.findPlace` (少し知っている方：開始位置を決める),
`flashcards.sched.previewLine` (復習予定：今すぐ…), `settings.levelCheck.experimental` (実験的機能, shortened).

## What a person should look at first

1. The joined pieces above, in the running app: the study summary line, the words widget, the library's book count,
   the lookup history's add result and the deck delete dialog.
2. The wrong-answer feedback 不正解。 in every drill and card: it is plain and factual by decision; check it does not
   feel harsh to learners.
3. The あなた removal: labels such as 登録済みのアドレス, 接続先のサーバー, 登録済みのプロバイダー, 自分 in the user list.
4. The Stats page: card states 学習中・定着 next to map stages 成長中・安定 and the filter 学習途中.
5. 学習対象 as a short label (`lookups.state.learning`, `settings.levelCheck.learning`) and メールで届くコードでのログイン
   for the passwordless admin switch: both are longer or newer coinages than the rest.

## The review fix wave (2026-11-29)

Two new keys, each read by both teacher agents (A and B, as above): `practice.conjugation.typeFirst`
(「先に活用形を入力してください。」, OK by both) and `courses.player.testUnavailable`: both asked for the passive
(開始されず / 開始されておらず) instead of 始まらず, and B for 何も instead of 結果も ("nothing was recorded"); applied as
「…テストは開始されず、何も記録されていません。…」.

## OpenJLPT grammar strings (2026-11-30, v0.9.0 Task B)

Five new keys of the Grammar page, read by two native-Japanese teacher agents ("Sato", "Tanaka") together with the
OpenJLPT grammar pack:

- `grammar.browse.levels`: both: 「レベル」 breaks the glossary (級 for HSK, JLPT, course and list levels; レベル only
  for the XP level). Applied: 「級」.
- `grammar.browse.lessonDone`: changed with the English source ("Practised:": the check mark means a practice result
  exists, not that the point is finished). Applied: 「練習済み：」 (orchestrator's wording; no teacher agent read it).
- `grammar.browse.sameAs`: Sato (nit) proposed 「「{title}」（{level}）と同じ文法項目です」, since {level} is an English
  level name and reads heavily first. Not applied (orchestrator: keep as is): 「{level}の「{title}」と同じ文法項目です」.
- `grammar.browse.alsoIn` (「{pack}にもあります：」) and `grammar.lesson.related` (「ほかのレッスンにある同じ文法項目」):
  no finding; kept.

## Suspended cards (2026-11-30, v0.10.0 #302)

25 new keys (`study.actions.(un)suspended`, `study.session.suspend*`/`unsuspend*`, `entry.study.suspend*`,
`entry.cards.(un)suspend*`/`showSuspended`, `flashcards.deck.suspendedCount`, `stats.summary.suspended`,
`stats.map.cellPaused`/`tipPaused`), plus `stats.map.cell` from the fix wave. Read by two native-Japanese teacher
agents ("Sato", "Tanaka"); both: ship after fixes, nothing blocking.

- The term: Sato proposed Anki JP's 休止 / 休止を解除 / 休止中 for every key (not 保留, which is bury here), as an owner
  decision. Not applied (orchestrator ruling, also in the #302 plan): 出題停止 / 出題を再開 / 出題停止中 stays: it
  explains itself to learners who never used Anki, and both teachers call it clear. Cost if wrong: renaming about 12
  strings.
- `study.session.unsuspendedNote`: Sato: もう一度 is the Again button's label; 現在のカード as in
  `study.session.regrade.return`; pair it with suspendedNote. Applied: 「カードの出題を再開しました。現在のカードの次に出題されます。」
- `study.session.suspendedNote`: Sato: 「再開できます」 alone can read as resuming the session. Applied, and it now names
  the visible Back button for phones (orchestrator, every language): 「カードの出題を停止しました。「戻る」（Zキー）で出題を再開できます。」
- `stats.map.tipPaused`: both: the tip joins noun fragments with ' · ', so no です. Applied: 「すべてのカードが出題停止中」.
- `stats.summary.suspended`: Sato (should-fix) and Tanaka (nit): one verb for two things (cards are not shown in
  reviews, and not counted in recall); counter order カード#枚. Applied (Sato's wording):
  「カード#枚が出題停止中です。復習には出題されず、想起率にも含まれません。」
- `entry.study.suspendFailed`: Tanaka (should-fix), Sato (nit): 停止 is not 変更-d; the message serves both directions.
  Applied (Tanaka): 「この単語の出題停止の設定を変更できませんでした。」
- `study.session.suspendLabel`, `entry.study.suspendLabel`: Tanaka (nit): noun ending + colon + ます mixes styles;
  「出なくなります」 is the change of state; Sato (nit): name the word's cards. Applied:
  「このカードの出題を停止します。再開するまで復習に出なくなります。」 / 「この単語のカードの出題を停止します。再開するまで復習に出なくなります。」
- `study.session.buried` (existing, outside this change): Sato: Anki JP says 今日の学習から除外 for bury and uses 保留 for
  neither. Not changed here; a follow-up in the #302 plan.
- `stats.map.cell` (new, 「{char}、{stage}」): the cell label was a hard-coded template with an ASCII comma.

## Keyboard shortcuts (2026-11-30, #306)

The 66 new keys of the `?` overlay, Settings → Keyboard and the study key line, read by two native-Japanese teacher
agents ("Sato", "Tanaka"). One must-fix (both) plus should-fixes. Applied (orchestrator's decisions; where the two
differed, the neighbouring strings' style decided):

- `app.shortcuts.scope.study` (must-fix, both): 学習中 is reserved for the card state. Now 「学習セッション」 (glossary).
- No space between a placeholder or Latin key and Japanese anywhere in the new keys (Sato, Tanaka): `inField`
  「入力欄では{key}」, `hold` 「{key}を押したまま」, `reserved`, `clash`, `saved`, `listeningLabel`, `keysCustom`.
- 初期設定 → 既定, the word every other Settings tab uses (both): `default` 「既定：{keys}」, `intro`, `resetLabel`
  「「{action}」のキーを既定に戻す」, `resetDone` 「「{action}」のキーを既定に戻しました。」 (Sato: the key is the object),
  `resetAllDone` 「すべてのショートカットを既定のキーに戻しました。」.
- `settings.keyboard.reserved` (both): ブラウザ (glossary), Sato's wording.
- `app.shortcuts.action.check` (both): 「答え合わせ」 (glossary, the tone card's button).
- `app.shortcuts.scope.tiles` (both): 「並べ替えカード」.
- `app.shortcuts.action.leave` (Tanaka): 「現在のカードに戻る」 (= study.session.regrade.return).
- テキスト入力欄 → 入力欄 (both).
- `app.shortcuts.action.closeLookup` (both): Tanaka's 「辞書のポップアップを閉じる」.
- `app.shortcuts.action.highlight` (Sato): 「選択範囲をハイライト」 (= reader.highlights.bar).
- `app.shortcuts.action.scan` (both): 「ポインターを合わせた単語を調べる」.
- `settings.keyboard.clash` (Sato): 「…に割り当てられています。」 (the OS term); not Tanaka's 使われています.
- `settings.keyboard.saved` (both): 「「{action}」のキーを{key}に変更しました。」.
- `settings.keyboard.listeningLabel` (both): 「「{action}」の新しいキーを押してください（Escでキャンセル）」.
- `app.shortcuts.action.choice` (Tanaka): 「{n}番の選択肢を選ぶ」; not Sato's 「選択肢{n}を選ぶ」.
- `study.session.keysCustom` / `keysCustomNoHelp`: Sato's fragment style of the key lines (キー：…・…, no 。) with
  「設定 → キーボード」; not Tanaka's sentence forms.
- `settings.keyboard.intro` (both): 既定, 入力欄, 「?」キー, 設定したキー (Sato's wording).
- `app.shortcuts.noKey` (Tanaka): 「未設定」. The composed 「キーキーなし」 is gone: grade labels without a key have their
  own variants now (`study.session.grade*NoKey`).
- Nits applied: `bookmark` 「しおりを追加・削除」 (Sato, as the reader says), `cancelDrag` 「ドラッグをキャンセル」 (both),
  `prevSyllable`/`nextSyllable` 「前の音節へ」「次の音節へ」 (Sato), `key.space` 「Space」 (Tanaka, as the key line).
- `app.shortcuts.action.grade` (orchestrator, for all languages): quote-free 「評価：{grade}」, since it is quoted again
  inside other messages.
- Not applied: Tanaka's nits on `scope.flip` (「答えを表示する前」) and `scope.grade` (「答えを表示したあと」); Sato did
  not raise them and the orchestrator's list did not include them. Kept 「答えを見る前」「答えを見た後」.

## Review forecast (2026-11-30, #304)

The 21 new keys of the forecast widget (`widgets.forecast.*`, `stats.forecast.*`), read by two native-Japanese teacher
agents ("Sato", "Tanaka"). One must-fix (Sato; Tanaka raised the same as a should-fix). Applied (orchestrator's
decisions):

- `stats.forecast.summary` (must-fix): a noun fragment without 。 ran straight into the `newCards` sentence in the same
  paragraph. Now 「今後{days}日間の復習は#回、うち今日は{today}回です。」 (both proposed it). Code: the two sentences are
  joined without the half-width space after 。 that the template used to leave (Tanaka).
- `stats.forecast.newCards` (both: 「あります」 reads as if the cards merely exist; 上限に沿って is stiff): Tanaka's
  「ほかに、1日の上限どおりに進めると新規カードが#枚出題されます。」; not Sato's 「…加わる見込みです。」.
- `widgets.forecast.description` (both: 数日間 undersells 30 and 90 days): Tanaka's noun phrase 「今後の1日ごとの復習と新規
  カード」 (like the neighbouring reviewsPerDay description); not Sato's sentence.
- `widgets.forecast.empty` (Sato, nit): 今後 instead of これから, one term with the title.
- `stats.forecast.dayTitle` (Sato should-fix, Tanaka nit): 「{day}：カード#枚」 (the counter with its noun).
- Code (Sato, nit): the Home strip's spoken label uses the long weekday (水曜日), so a lone 水 is not read みず; the visible
  label stays 水.
- `stats.forecast.overdue` / `overdueAfter` (both, nit): 「…の分として数えています」.
- `stats.forecast.note` (both, nit): 基づく in kanji, and Tanaka's 「次の復習が追加されます」.
- `app.shortcuts.action.suspend` (both, a #306 leftover: alone in the list 出題を停止 reads like ending the session):
  「カードの出題を停止」.
- Not applied: `app.shortcuts.key.meta` → Win (both, nit; Meta stays, it also fits Linux), Tanaka's optional alignment
  of `study.session.suspendedNote` (キー first).

## Review ahead and cram (2026-11-30, #303)

The 32 new keys of review ahead and cram (`study.practice.*`, `study.session.practice*`, `activity.source.practice.*`),
read by two native-Japanese teacher agents ("Sato", "Tanaka"). No must-fix. Applied (orchestrator's decisions):

- Behaviour, all languages (Tanaka, noted for the code; German and the English source the same): with 「通常の復習とし
  て記録する」 on, the hints still said 「復習スケジュールは変わりません」. The promise is now its own line,
  `study.practice.unchanged` 「復習スケジュールは変わりません。」, shown only while the answers are practice; the title is
  neutral (「先取り復習・集中練習」); the hints lost the sentence. Test in `StudyModal.dom.test.ts`.
- `study.practice.fromSetup` (both): 「ここで」 pointed at nothing (the practice view replaces the study window):
  Tanaka's 「選択中のデッキ（または級）とカードの種類を使います。」; not Sato's 「学習の設定で選んだ…」.
- `study.practice.sourceSetup` (both): 「選択中のデッキ・級」.
- `study.practice.aheadHint` (both): 「数日以内」 does not fit 30 or 365 days, 「早い順」 needs its noun: Sato's
  「指定した日数以内に復習予定日が来るカードを、予定日の早い順に出題します。」 (without the schedule sentence).
- `study.practice.cramHint` (Tanaka): 「好きなカード」 can read as favourites: 「どのカードでも、何度でも練習できます。」
- `study.practice.realVacation` (both): Tanaka's reason form 「休暇中は使えません。復習スケジュールが一時停止しているため
  です。」
- `study.practice.realNote` (Sato): 「次の復習間隔」.
- `study.practice.days` (Sato): 「#日間」 (a bare 「1日」 reads as ついたち).
- `study.practice.source` (both): 「出題するカード」. `study.practice.size` (Sato): 「出題枚数」; not Tanaka's
  「1セッションの枚数」.
- `study.session.practiceEmptyText` (both): 「条件に合うカードがありません。別の条件を選んでください。」 (orchestrator's
  wording; not 「日数か」, which a cram over the setup's cards does not have).
- Not applied: `study.practice.count` 「対象：カード#枚」 (Tanaka, nit); `study.session.emptyText` final 「。」 (Sato, nit,
  outside #303: left for a catalogue sweep).

## Card browser (2026-11-30, #305)

The 121 new keys of the card browser, read by two native-Japanese teacher agents ("Sato", "Tanaka"). Applied
(orchestrator's decisions):

- `panel.stability` 安定度 (Tanaka, must-fix: the glossary's FSRS term) and the glossary row 間隔 / 安定度 / 難易度.
- `state.review` 復習（期限前） (Sato must-fix, Tanaka should-fix: 復習待ち read as due now); not Tanaka's 次の復習待ち.
  Glossary row updated.
- The filter noun is フィルター as on the search page (Tanaka): `filters`, `filtersCount`, `filter.clear`, every
  `saved.*` key (`saved.none` 保存したフィルターはありません); 絞り込み stays only as the verb in `linkHint`. Not
  Sato's 保存した条件. Glossary row updated.
- `col.lapses`, `filter.lapses` 忘却回数 (Sato); `filter.lapsesAtLeast` 下限 (Sato; both said 最少 is wrong).
- `filter.dueFrom` 何日後から, `filter.dueTo` 何日後まで (Sato; both said 開始日/終了日 promise a date).
- `filter.dueHint`, `delete.text` (選択したカードは…, 削除の直後なら), `reset.text` (カード#枚が新規カードに戻り…,
  リセットの直後なら) as Sato rewrote them (Tanaka agreed on the points).
- `working` 処理中…{total}枚中{done}枚 (both). `selectAll` 該当する#枚を選択 (Tanaka; no one-card variant needed:
  it reads well for 1). `tag.invalid` as a polite request (both; Sato's wording). `count` 全#枚中{shown}枚 (Sato).
  `filter.tags` タグ（選んだものをすべて含む） (both). `basesFailed` 検索は表記だけで行います (both asked; Sato's).
- Behaviour, all languages: `panel.days` a plural with the number; tags quoted 「{tag}」 in the toasts.
- Not applied (one reviewer only, nits): `linkHint` 中黒 (Sato); `title`/`flashcards.title.cards`/`listLabel`
  カード一覧, `basesLoading` 項目#件…, `count` …を表示 (Tanaka).
- New with the #303 merge: `bulk.cram` このカードを集中練習 (#303's term).

## Multiple daily goals (2026-11-30, #162)

The 21 new and changed keys of several daily goals (`goals.name.*`, `goals.item.status`, `settings.goal.*`,
`weekly.goal.other*`, `weekly.term.otherGoal`, `widgets.goal.*`), read by two native-Japanese teacher agents ("Sato",
"Tanaka"). No must-fix. Applied (orchestrator's decisions):

- All languages: `settings.goal.formLabel` names the main goal 「このワークスペースのメインの目標」; the section title
  stays 「1日の目標」 (no plural in Japanese).
- `settings.goal.othersHint` (both, should-fix): one sentence joined with が, the other goals as the subject, ホーム画面
  (Tanaka) and 含まれません (Sato).
- `settings.goal.duplicate` (both, should-fix): Sato's 「この対象はすでにほかの目標で設定されています。…」.
- `settings.goal.promoted` (both): two full sentences, 「{goal}が新しいメインの目標になりました。」.
- `settings.goal.mainHint` (Tanaka): ホーム画面.
- `settings.goal.hint` (Sato): 「すべての目標と目標の連続記録が一時停止します。」 (bare 連続記録 is the study streak).
- `settings.goal.noLongerCounted` (both): 「{type}（集計対象外）」 (Tanaka's shorter form).
- `settings.goal.full` (Sato): 「目標が上限の#個に達しました。」.
- `widgets.goal.description` (Tanaka): the glossary term 目標の連続記録.

## Leeches (2026-11-30, #66)

The 19 new keys of leeches (`study.session.leech.*`, `flashcards.browse.filter.leech`, `flashcards.browse.saved.leeches`,
`settings.leeches.*`), read by two native-Japanese teacher agents ("Sato", "Tanaka"). Applied (orchestrator's
decisions):

- `settings.leeches.hint` (Sato must-fix, Tanaka should-fix; the same text from both): 「忘却とは、復習済みのカードで「もう一度」
  を選ぶことです。…忘却回数がすでに設定した回数に達しているカードは、次の学習セッションでリーチとして扱われます。」 (「その回数を忘れる」
  read as "forgot the count"; 一度 next to もう一度; 学習セッション in full on a settings page).
- Tag word order (Tanaka, should-fix): タグ「leech」 as the card browser writes tags (flashcards.browse.done.tagged,
  panel.removeTag): `settings.leeches.action.tag` 「タグ「leech」を付ける」, `.suspend` 「タグ「leech」を付けて出題を停止する」,
  `study.session.leech.tagged` / `.suspended`; glossary rows to match.
- The three session lines (Sato, nit): 「これまでに#回忘れました」, so the count reads as the total.
- `study.session.leech.offline` (both, nit): 「オンラインに戻ると、」 as the catalogue says it; Sato's 「リーチとして記録されます」.

## Listening cards (2026-11-30, #135)

The 23 new and changed keys of listening cards (`study.cardType.listening`, `study.session.kind.listening`,
`study.session.keys.listening`, `study.setup.info.listening`, `settings.hints.kind.written*`, `flashcards.listening.*`,
`flashcards.hint.shownWritten`, `flashcards.hint.written`, and the opt-in lists), read by two native-Japanese teacher
agents ("Sato", "Tanaka") after a first builder-side review. Applied (orchestrator's decisions):

- All languages (Tanaka, must-fix): the written-form hint was announced as the picture; new
  `flashcards.hint.shownWritten` 「ヒント（表記）を表示しました。」.
- The hidden label before the written form sat inside the study-language `lang` (Sato) and had a hard-coded ": "
  (Tanaka): it now comes from `flashcards.hint.written` 「表記：{written}」, and only the word carries `lang`.
- `flashcards.listening.play` (Tanaka): 「音声を再生」 (`playAgain` stays). Keys line 「Pで再生」 (Tanaka).
- `skipNote` / `skipped` (Sato): 「評価は記録されず、カードの予定は変わりません。」 / 「今回はスキップしました。カードの予定は変わりません。」
- `noSound.noClip`: 「この単語の録音が入った音声パックはインストールされていません。」 (the old line assumed packs were installed).
- `noSound.noVoice` (Sato): ends 「…端末の音声出力（テキスト読み上げ）の設定で追加できます。」
- Not applied: none.

## Focus sessions (2026-11-30, #76)

The 18 new keys of focus sessions (`study.focus.*`, `stats.map.practiseWeak`, `flashcards.widget.focus`), read by two
native-Japanese teacher agents ("Sato", "Tanaka"). No must-fix. Applied (orchestrator's decisions):

- `study.focus.start` (both, should-fix): 「苦手の練習を開始」; 「学習セッションを開始」 was too close to the normal
  session's 「学習を開始」, and 「練習を開始」 is review ahead and cram's. Glossary row changed.
- `study.focus.fromSetup` (both, should-fix): 「すべてのデッキから、選択中の種類のカードを出題します。」 (cards come from
  the decks, not card types).
- `study.focus.intro` (Tanaka should-fix, Sato nit): 「苦手なところを重点的に練習します。」; the second sentence unchanged.
- `study.focus.weakHint` (both, nit): 「記憶がいちばん弱いカード」 (定着 is a card state) and one card per word:
  「習得マップで特に苦手な漢字を含む単語ごとに1枚ずつ、記憶がいちばん弱いカードを出題します。」
- `study.focus.leechesHint` (both, nit): ends 「…を出題します。」 like weakHint: 「何度も忘れてしまうカード（タグ「leech」付き）を出題します。」
- `study.focus.tag` (Sato, nit): 「苦手練習」, an activity noun like 先取り復習 and 集中練習, not a verdict on the card.
- Glossary (Tanaka): a note that 苦手を練習 is shared with the Practice page's drills on purpose.
- Not applied: 「苦手を復習」 throughout (Tanaka, optional), the legend 出題するカード (Sato, optional; 対象 pairs with
  対象外), Sato's emptyText rewrite.

## Dictation (2026-11-30, #229)

The 21 new keys of dictation cards (`flashcards.dictation.*`, `settings.dictation.*`, `study.cardType.dictation`,
`study.session.kind.dictation`, `study.session.keys.dictation`, `study.setup.info.dictation`) and the four changed
opt-in lists, read by two native-Japanese teacher agents ("Sato", "Tanaka"). Applied (orchestrator's decisions):

- `flashcards.dictation.typed` (both, must-fix): 「入力した答え」, no あなた (Sato's wording; Tanaka 「自分の入力」).
- `flashcards.dictation.reading` (Sato should-fix, Tanaka nit): 「発音は合っていますが、表記が違います。」 (聞き取り is the
  card type).
- `flashcards.dictation.freeLeft` (both, should-fix): 「あと#回は、ヒントにならずに再生できます。」. With no free replay left
  (also 0 free before the first play) the card shows `replayHint` instead (a code change, tested: the message parser
  refuses `=0` branches, so Tanaka's `=0` form is not used).
- `flashcards.dictation.marks` (both, should-fix): 「#文字中{right}文字が合っています。」, with the full stop.
- `study.setup.info.dictation` (Tanaka, should-fix): 「単語を聞いて、入力します（単語のみ）。」; the card name 書き取り stays.
- `settings.dictation.slowNote` (both, nit): 「オンにすると、単語を普通の4分の3の速さで再生します。カードの「普通の速さで再生」をタップすると、1回だけ普通の速さで再生します。」 (普通 throughout, タップ).
- `settings.dictation.intro` (Sato, nit): 「書き取りカードで、入力する前に単語を再生するときの設定です。」
- Glossary (both): the Writing card row (手書きカード, never 書き取りカード) and the dictation row (入力, never 書く) refer to
  each other.
- Not applied: 読み instead of 発音 in `reading` (Tanaka, nit), その1回だけ (Tanaka, nit).

## Read aloud (2026-11-30, #232)

The 30 new keys of read aloud in the reader (`reader.aloud.*` and four `app.shortcuts.action.*`), read by two
native-Japanese teacher agents ("Sato", "Tanaka"). Applied (orchestrator's decisions):

- `reader.aloud.yourTurn` (both, must-fix): 「今の文を声に出して言ってみましょう。」, no あなた (Sato).
- `reader.aloud.tryAgain` (both, must-fix): 「再試行」, the glossary's retry button.
- `reader.aloud.noVoiceFix` (both, should-fix, code): the no-voice sentences are joined with `joinSentences`, so no
  space follows 。 (tested).
- `reader.aloud.noVoice` (both): 「この端末には{language}の読み上げ音声がないため、文章を読み上げられません。」 (Tanaka).
- `reader.aloud.shadowingHint` (both, should-fix): 「文ごとに間を空けるので、その間に声に出して繰り返せます。」 (Sato). The
  hint is now visible under the switch (a code change, tested).
- `reader.aloud.selectionEnd` (both): 「選択範囲を読み上げました」. `reader.aloud.bookEnd` (both, nit): 「本の最後まで読み上げました」.
- `reader.aloud.turning`: 「次の章へ移動中…」.
- シャドーイング stays.
- Not applied: Tanaka's 「今の文を声に出して繰り返しましょう。」 and 「後に続けて声に出せます」 (Sato's forms chosen).

## Text import (2026-11-30, #69)

The new keys of the text import (`reader.import.*`, `reader.source.*`, `reader.error.textImport`, five `apiError.*`)
and the neighbours it made stale, read by two native-Japanese teacher agents ("Sato", "Tanaka"). Applied
(orchestrator's decisions):

- `apiError.importEmpty` (both, must-fix): 「中国語または日本語のテキストが見つかりませんでした。中国語か日本語の文章を使うか、Webページの場合は本文をコピーして貼り付けてください。」 (Tanaka).
- `apiError.importEncoding` (Tanaka, should-fix; the code also answers a web page): 「…ファイルの場合はUTF-8で保存し直してから、もう一度お試しください。Webページの場合は本文をコピーして貼り付けてください。」
- `apiError.importUnsupported` (both): 「この形式はインポートできません。テキスト・epub・字幕のファイルか、Webページを使ってください。」
- `reader.import.hint` (both, should-fix): split, 「…追加したテキストはこのワークスペースのライブラリに入ります。{language}のテキストのみ追加できます。」 (Sato).
- `reader.import.textHint` (both): 「「第一章」のような章の見出しだけを1行に書くと、…」.
- `reader.import.urlHint` (both, nit): 記事の本文, インポート (Sato). `apiError.urlBlocked`: Sato's form (入力, 公開されているアドレス).
- `reader.import.chaptersTerm` (Sato): 「章数」. `reader.import.format.srt/vtt/ass` (Tanaka): 「SRT字幕」「WebVTT字幕」「ASS字幕」 (no double brackets with the encoding).
- `reader.error.textImport` (Tanaka): adds 「しばらくしてからもう一度お試しください。」.
- `apiError.epubUnreadable` (Tanaka): 「このファイルはepubとして読み込めません。別のepubファイルを選ぶか、テキストをコピーして貼り付けてください。」 (lower-case epub).
- `reader.library.emptyHint` (both): retired (its meaning changed); new `reader.library.emptyHintImport` 「テキストを貼り付けるか、ファイルやWebページを追加するか、ソースから文章をインポートしてください。」 (Tanaka).
- Code (Tanaka): an import over 20 MB shows the limit: `reader.error.fileTooLarge` for a file, new `reader.error.textTooLarge` 「テキストが長すぎます（最大20 MB）。いくつかに分けてから、もう一度お試しください。」 for a paste or page.
- Not applied: Sato's importEmpty and emptyHint wording, Tanaka's hint and urlBlocked wording, 「保存します」 in urlHint.
- Follow-up (second review of the two late strings): `reader.error.textTooLarge` 「テキストが大きすぎてインポートできません（最大20 MB）。貼り付けたテキストは、いくつかに分けてインポートしてください。」 (splitting only helps a pasted text); `reader.library.emptyHintImport` 「上の「自分のテキストを追加」でテキストを追加するか、ソースからテキストをインポートしてください。」. Code: the empty-library line is joined with `joinSentences` (no space after 。, a space in en and de; tested).

## Card export (2026-11-30, #141)

The 21 new keys of the card export (`flashcards.browse.export.*` and three `apiError.export*`), read by two
native-Japanese teacher agents ("Sato", "Tanaka"). Applied (orchestrator's decisions):

- Every language: `failed` 「…もう一度お試しください。」 (both); `apiError.exportTooLarge` names the one switch:
  「…カードを減らすか、「復習スケジュールと復習履歴を含める」をオフにしてください。」 (Sato); `schedulingHint`
  「含めない場合、書き出したファイルではすべてのカードが新規カードとして扱われます。」 (Sato: it read as a reset of the
  learner's own cards).
- `working` (both): 「ファイルを準備中…」, the catalogue's 〜中… status style.
- `tooMany` (both): 「一度にエクスポートできるカードは#枚までです。フィルターで絞り込むか、選択するカードを減らしてください。」
  (Tanaka's 「カードは」; 選択を絞り込む is not natural).
- `apiError.exportNoCards` (both): 「これらのカードはもうありません（別の端末で削除された可能性があります）。
  ページを再読み込みしてから、もう一度お試しください。」 (Tanaka).
- 「Ankiパッケージ」 everywhere, never 「Ankiファイル」 (both): `csvOnly`; `noAnki` 「どのカードもAnkiパッケージには含め
  られません。形式でCSVを選んでください。」 and `apiError.exportNoAnkiCards` 「…CSVでエクスポートしてください。」 (Sato's
  「どのカードも」, Tanaka's pointer to the format choice in the dialog).
- `apkgHint` (Tanaka): 「同じ単語から作った単語カードと…」.
- `sources` (both, nit): 「…出典が記載されます。共有するときは、この出典を残してください。」 (記載されます: the file does
  not exist yet; ファイル only once).
- Glossary rows: Anki file = Ankiパッケージ, ファイルを準備中…, 新規カード (in the exported file).
- Not applied: Sato's 「Yomitan辞書から取った意味」.

## AI voices (2026-11-30, #301)

The 27 new keys of AI voices (`settings.audio.ai.*`, `common.audio.aiVoice*`, `apiError.noSpeech`,
`admin.delete.preview.aiAudio`, `sources.audio.aiVoice`, the changed `settings.workspaces.audioHint`), read by two
native-Japanese teacher agents ("Sato", "Tanaka"). Applied (orchestrator's decisions):

- `settings.audio.ai.lede`, `privacy`, `storage` (both, must-fix): no あなた (ご自身); the cost when a clip is made
  (Sato's lede); 送信 in the privacy text (Sato); storage as Sato wrote with 合計200 MBまで.
- The stored clips are 「保存済みのAI音声」 (Sato): `clear`, `cleared`, `clearFailed`, `usage`
  (「このサーバーに保存済みのAI音声（アカウント全体）：{used} MB／{cap} MB」, the account-wide scope added for all
  languages), `admin.delete.preview.aiAudio`; the voice stays 「AIの読み上げ音声」.
- `common.audio.aiVoiceUnavailable` (code, all languages): two variants, 「AIの読み上げ音声を現在利用できません。」 and
  「…利用できないため、代わりに端末の音声で再生します。」 (tested).
- `settings.audio.ai.playing` (both): 「例文を再生中…」. `madeByAi` (both): Tanaka's form, without the doubled
  ときどき…ことがある and 「AIによる音声です。」.
- `sources.audio.aiVoice` (both): passive with a subject, ・ in the list.
- `apiError.noSpeech` (both): 「…に対応していません」. `voice`: 「声の種類」. `choose`: 「プロバイダーを選択…」.
  `noKey`, `openAi` (Sato): 「設定 → AI」.
- Not applied: Sato's 「試聴」 for Listen (「試聴する」 kept); Tanaka's lede and storage variants (Sato's chosen).

## Handwriting lookup (2026-12-01, #70)

The 15 new keys of the handwriting lookup (`search.byDrawing`, `search.draw.*`, `search.handwriting.*`,
`flashcards.dictation.write`), read by two native-Japanese teacher agents ("Sato", "Tanaka"). Applied (builder's
decisions):

- `search.handwriting.noMatch` (both, should-fix): 「候補がありません。一画も省かずに書いてみてください。」 — 候補 as
  everywhere on the pad (Sato), 一画も省かずに (Tanaka; すべての画 can read as 画（え）, 最後の画まで would imply an order).
- `search.handwriting.noData` (both, nit): 「…ため、手書き検索は使えません。」 (the feature noun of `unsupported`).
- `search.handwriting.pad` (both, nit): 「手書きパッド：指、ペン、またはマウスで文字を書いてください」 (Tanaka's form).
- `search.draw.intro` (Sato, nit): 「調べたい文字を手書きパッドに書いてください。…」.
- Glossary: a section 「Handwriting lookup (#70)」 (手書き検索, 筆順データ, 候補, 消去／一画戻す, 手書きで入力, 一画も省かずに); the
  dictation row now says the pad's own text uses 書く and only the card's action stays 入力 (Tanaka).
- Not applied: nothing else was raised; the reviewers' prompts listed the strings by context without their key names
  (a quoting slip), which the answers map back unambiguously.

## Translation exercises (2026-12-01, #307)

The 57 new keys of translation exercises (`practice.translation.*`, `activity.source.drill.translation.*`,
`admin.delete.preview.translationExercises`), read by two native-Japanese teacher agents (R1, R2). Applied:

- Agreed by both: 学習言語 instead of 学習中の言語 (`answerHint`, `description`, `intro`; 学習中 is the card state);
  `answerHint` 「学習言語で入力してください。登録済みのAIキーを使って添削します。」; `answerLabel` 「自分の翻訳」 (as
  `yourAnswer`); お使いのAI for "your own AI" (`description`, `aiNote`; ご自分の is not a glossary form); 復習 dropped
  from `description` (a drill answer is no 復習: 「ここで再び出題されます」); mistake = 間違い (`mistakes` 「間違い#か所」,
  `noMistakes`, `intro`); `level` 難易度 and `noneAi` 「…難易度を選んで、AIに文を作ってもらいましょう。」; `noneCourse`
  「学習を始めたユニットの本文から…」; `original` 原文; `drill.askAi` (R1: 「翻訳し直してAIに添削してもらう」; もう一度 is
  the Again button's); `drill.hint` with an object (「…訳例と見比べてください」, R1's 訳す); `waiting` 「応答に時間がかかっ
  ています。もうしばらくお待ちください。」 (R1).
- One reviewer: `check` 「AIに添削してもらう」 (R1: the learner does not correct), `drill.ask` 「次の文を翻訳してください。」
  (R1: no colon after a full sentence), `drill.gradeLabel` 「できましたか？」 (R1: pairs with できた／まだ), `privacy` with
  出題文 (R1), `source.ai` 「AI作成の文」 (R1), `corrections` 「添削結果」 (R2).
- Glossary: the rows R2 proposed (翻訳練習, 訳例, 出題文, 原文, できた／まだ).

## Health checks (2026-12-01, #309)

The 92 new keys of Settings → Admin → Health (`admin.health.*`, `settings.admin.health`, two audit actions), read by two
native-Japanese teacher agents (R1, R2) in two rounds (the second after the plurals were rebuilt to span whole
messages, which the message format requires). Applied:

- Agreed by both: `admin.audit.action.healthRepair` 「ヘルスチェックから修復を実行しました」, `checking` 「確認中…」
  (glossary), `cliHint` 「〜を行うには」, the integrity finding (「問題のなかった最新のバックアップ」 after round 2),
  `migrations.newer` 「そのバージョンで起動し直すか」, `wal.*` 先行書き込みログ（WAL）, files counted with 件,
  `staleTerms` 帰属表示 and 「出典」 (glossary), `mail.notConfigured` ログイン用コード, `publicUrl.mismatch` 「{seen}で
  アクセスしていますが」, `push.ok`/`secret.ok`/`secret.unsealable` 復号 (pairs with 暗号化), `secret.invalid`; round 2:
  `passed` 「正常#件」 (合格 reads as an exam; matches the level label 正常), `packs.files.ok` and `seed.missing.ok`
  without すべて (reads wrong for one).
- One reviewer, applied: `foreignKeys.violations` 「支障はなく」, `packages.state.ok`, `packages.files.ok`,
  `licence.missing` (the reason in the parenthesis), `manifest.ok` ライセンス条件, `search.index.ok` 「漏れはありません」,
  `search.index.missing` 「登録されていません」, `seed.missing.unfinished`, `publicUrl.missing` and `push.unsealable`
  「リマインダーのプッシュ通知」, `push.notCreated` 「通知を登録した」, `secret.missing` (認証アプリの設定, メールサーバーの
  パスワード), `backup.*` 「設定から作成した…のうち、最新のものは#日前に作成されました」, `repair.*` button form
  (再作成, 再構築), `run` 再チェック, `took` as a sentence.
- Not applied: the `=1` branches both reviewers proposed in round 2 (the message format refuses exact matches); the
  wording now reads right for one instead.
- Glossary: a section “Health checks (#309)”.

## Reading settings (2026-12-01, #234)

The 31 new keys of Settings → Appearance → Reading (see the German section), read by two native-Japanese teacher
agents (R1, R2). Applied:

- Agreed by both: low vision = ロービジョン (弱視 reads as amblyopia; `reading.hint`, with R2's 「〜の方などに」);
  card = カード (`studySize.hint`, R2's 「…項目ページに表示される…」); `latinFont.system`
  「…端末にある同じフォントか、似たフォントで表示します。」 (the device's copy, not any device font); `textSpacing.hint`
  (the spacing stays, not the text; R2's form); `contrast.high` 「ハイコントラスト」 (a lone 高 is no label);
  `contrast.hint` 「…上で選んだテーマの代わりに…」 (R2's form).
- Disagreed: `studySize.legend` R1 学習言語の文字の大きさ, R2 学習テキストの文字の大きさ — chose R1 (学習言語 is the glossary
  term; 学習テキスト reads as a textbook). `readingRuler.label` R1 「リーダーの行ガイド」, R2 「リーダーにリーディングルーラーを
  表示」 — chose 「リーダーに行ガイドを表示」 (R1's familiar word in R2's action form for a checkbox).
- One reviewer: `latinFont.hint` 「…テキストのフォントは変わりません。」 (R2: 専用のフォント is vague), `readingRuler.hint`
  マウスポインター (R1: マウス reads as the device).
- Glossary: a section „Reading settings (#234)“.
- Sources page (second round, two more agents): `sources.fonts.notice` 「この表の漢字フォントパック」「これらのフォントパックは
  いずれも」 (both: 「どれも」 would include the unmodified Latin fonts now in the table), R2's 「分割したうえで、ライセンスの定め
  に従って名前を変えています」 (the licence asks for the renaming, not the slicing). `sources.fonts.readingNotice`: OK by both.

## Storage overview (2026-12-01, #310)

The 67 new keys of the storage overview (`admin.storage.*`, `settings.admin.storage`, two audit actions), read by two
native-Japanese teacher agents (R1, R2). Applied:

- Agreed by both: `actionError` 「操作に失敗しました。もう一度お試しください。」 (the binding decision), `clearConfirm` with
  AIキー, `usersHint` names each user's share (R2's 計算した), `pack.local` インポート済み, `files` and `scan.files` with
  the noun before the counter (ファイル#件, R2; `scan.files` is now a plural over the raw count with 合計{size}),
  `databaseFiles` 「データベースファイル：{file}、先行書き込みログ（WAL）：{wal}」, `intro` (R2's 使用量の内訳).
- One reviewer: `backupsHint` (R1: who restores), no さん after a username in `clearConfirm`/`cleared` (R2: admin text,
  as the audit lines), `scan.failed` (R2's polite form), `pruned` 「古いコピー#件（{size}）を削除しました。」 and `took`
  「計測に{seconds}秒かかりました。」 (R2).
- Not applied: R1's ダウンロード用パッケージ (R2 keeps the glossary's ダウンロードパッケージ); R2's アンインストール済み for
  `pack.notInstalled` (a folder can also be left by a failed install; 未インストール says what is true either way).
- Glossary: a section 「Storage overview (#310)」.

## Search your own texts (2026-12-01, #308)

The 18 new keys of the own-content search (`search.own.*`, `admin.delete.preview.searchIndex`), read by two
native-Japanese teacher agents ("Sato", "Nakamura"). Applied (builder's decisions):

- `admin.delete.preview.searchIndex` (Sato must-fix, Nakamura should-fix): 「日記・本・メモ・例文の検索用データ#件」 —
  自分の read as the administrator's own texts in the admin dialog.
- `search.own.searching` (both, should-fix): 「自分のテキストを検索中…」 (status lines use 〜中…).
- `search.own.announce` (both, nit; Sato's form): 「自分のテキストで「{query}」の検索結果が#件見つかりました。」 — the
  count is results, not occurrences; a full sentence with 。.
- `search.own.filter` (both, nit; Nakamura's form): 「自分のテキストを種類で絞り込む」.
- `search.own.hits` (Sato, nit): 「#か所で一致」.
- `search.own.more`: 「もっと見る」, the wording of the reader's read-next list (both had passed 「さらに表示」).
- `search.own.untitled` dropped: the journal's own 「無題の日記」 (`journal.untitled`) is used.
- Glossary: 自分のテキスト, 件 / か所, 例文 for the filter, 〜を検索中….
- Not applied: Sato's idea of 「自分の日記・本・メモ」 as the heading. テキスト is also the library's word for an
  imported text, but the section's filters and group headings (日記・本・メモ・例文) say at once what it covers, and one
  phrase is kept in every string (Nakamura).

## Vertical text (2026-12-01, #150)

The 4 new keys of the reader's writing direction (`reader.display.writing`, `.horizontal`, `.vertical`,
`.declaredVertical`), read by two native-Japanese teacher agents ("Sato", "Tanaka"). Applied (builder's decisions):

- `reader.display.writing` (both, should-fix): 「文字列の方向」 (Word's term for 横書き／縦書き); 「文字の向き」 reads as rotating
  single characters (縦中横, sideways Latin).
- `horizontal`, `vertical`, `declaredVertical` (both): fine; 縦書き without 「（上から下）」.
- Glossary: a section 「Vertical text (#150)」.
- Not applied: Sato's nit 「この本は縦書き用に作られています。」 (Tanaka: 組まれています is the natural publishing phrase).

## Updates from Settings (2026-12-01, #153, #155)

The 94 new keys of applying an update (`admin.update.apply.*`, four audit actions, seven `apiError.*`), read by two
native-Japanese teacher agents (R1, R2). Applied (builder's decisions):

- Agreed by both: the `problem.*` fragments inside （{reason}） in plain or noun form (アドレスが未設定, 無効なアドレス,
  トークンが未設定, 値とファイルの両方が設定済み, …絶対パスではない, 公開アドレスへの暗号化なしのhttp接続); `state.sent`
  without an inner 、 (送信済み（新しいバージョンの起動待ち）); `back` and `seed.running` as 〜中… status lines;
  `blocked.targetChanged` (R2's form) and `blocked.imagePinned` (causal ため, や); `rollback.log` (「Containers」の
  「qinqin」の「Logs」, no stray space; します as the other steps); `log.title` アップデート履歴;
  `error.confirmRequired` (R1: 確認欄にチェックを入れてください); `apiError.confirmRequired` (R2's form);
  `apiError.nothingToSeed` (シードし直す); the audit lines `updateFailed`/`updateCompleted` (要求したアップデートが…,
  which reads after both 「alice：」 and 「aliceが」).
- One reviewer, applied: `state.rejected` 失敗：{reason} (R1: the reason can be "unreachable", so 拒否 was wrong);
  `state.completed` {version}に更新完了 (R2: 現在 turns false later); `state.timedOut` terse (R2); `oneWay` and the
  `rollback.restore*` lines with マイグレーション (R1); `rollback.restoreAny` without the chain of の (R1);
  `backup.age` 最新の (R2, matching restoreAny); `seed.due` 同梱されている版 (R2); the provider lines 〜経由で適用されます
  (R1); `testOk` past tense (R2); `apiError.updateUnavailable` 現在 (R2).
- Checked: `blocked.checkDisabled` quotes 「新しいリリースを確認」, which is `admin.update.enabled` in ja.json.
- Glossary: a section „Updates from Settings (#153, #155)“.

## Upload intake (2026-12-01, #324)

One new key, `apiError.uploadTimeout` (an upload stopped for taking too long), read by two native-Japanese teacher
agents. Both kept 「アップロードに時間がかかりすぎたため、中止しました。」 (中止, not 中断: nothing resumes). For the
second sentence one proposed 「通信環境のよい場所でもう一度お試しください。」, the other kept 「より速い回線で…」
because 「場所」 suggests moving when switching from mobile data to Wi‑Fi is enough. Kept 「より速い回線でもう一度
お試しください。」 (the builder's decision, for that reason).

## Character origins (2026-12-01, #230)

The 21 new keys of the character origin (`entry.origin.*`, `sources.origins.*`, `sources.error.origins`,
`packs.type.origins`, `packs.uninstall.origins`), read by two native-Japanese teacher agents (R1, R2). Applied:

- Both: the role labels as the dictionary set 意符 / 音符 / 部品 (R2 should-fix for all three, R1 should-fix for 部品 and
  nits for the others: a bare 音 reads as 音読み, 部分 is vague); `shownFor` 「別の字体である{char}の字源を表示しています。」
  (R2's form: the learner must see why another character's origin is shown); `packs.uninstall.origins` starts with
  このパックの.
- R1, nit: `parts` 部品, the same word as the role label and the anatomy aid.
- Decided: `kind.simplified` 「簡略化された字形」 (R1) over 簡体字 (R2's nit, which R2 itself limited to Chinese-only
  labels): the record is also shown on Japanese kanji. `otherLanguage` 「Wiktionaryの{language}の項目による説明です。」
  (R2's nit; {language} is the localised language name, 中国語).
- Kept: the bare category names 象形 / 指事 / 会意 / 形声 / 仮借 / 転注 (both ok; R1 notes school uses 〜文字, but the
  bare forms read well under 字源).
- Glossary: the categories, the role set, 別の字体.

## Browser add-on toolbar panel (2026-12-01, #372)

The 21 new keys of the add-on's toolbar panel (`reader.addon.popup.*`), read by two native-Japanese teacher agents
(R1, R2) with the screen described and the glossary. Applied:

- Agreed by both: `switch` 「辞書引き」 (単語を調べる reads as an action button, not a toggle's name; it pairs with
  オン／オフ and `hint.off`); `checking` 〜中… (「確認中…」, the glossary's status-line rule); the four hints without
  「その単語を」 (redundant, and the panel is narrow); `search.hint` names the page that opens (検索ページ, R1's word;
  R2 検索画面); `unreachable` 「辞書引きにもサーバーへの接続が必要です。」 (the connection is what is missing).
- R2 only, both backed by the glossary: お使いのサーバー for "your server" (`checking`, `notSetUp.*`, `search.hint`,
  `unreachable`) and 「設定」で for "in the settings" (the panel's Settings button); `unreachable` 一覧 for "listed".
- Both flagged the English of `unreachable` as indirect: it now says lookups won't work until the server can be
  reached; the Japanese they proposed already says so.
- Not applied: R2's question whether `notSetUp.missing` should ask to choose a workspace (it stays: the panel shows
  this state also when the token has no workspace, and the options page saves only with a workspace).
- Glossary: a section 「Browser add-on toolbar panel (#372)」.

## Vertical Japanese in the photo import (2026-12-01, #152)

The 3 new keys `journal.photo.vertical`, `journal.photo.verticalNote`, `journal.photo.verticalMissing` and the changed
`journal.credit.tesseract` (adds `jpn_vert`), read by two native-Japanese teacher agents (A, B). Both: OK for
`journal.photo.vertical` (縦書きの日本語) and the credit. Applied (builder's decisions):

- `journal.photo.verticalNote` (both: 選びます fits picking an option, not a checkbox): 「…読み取るときにチェックを入れます。」
  (B's form; A suggested 使います). Kept 「上から下へ、右から左へ」 (B: fine; A would drop the first へ).
- `journal.photo.verticalMissing` (both: 「縦書きの日本語のモデル」 stacks の): 「縦書き日本語用のモデルがありません。」 (B's form;
  A suggested 縦書き日本語のモデル).

## Theme editor (2026-12-01, #311)

The 101 new keys `settings.themeEditor.*`, `settings.appearance.makeTheme`, `settings.appearance.ownThemes`,
`apiError.themeContrast`, `apiError.themeInvalid`, `apiError.themeLimit` and `admin.delete.preview.ownThemes`, read by
two native-Japanese teacher agents (R1, R2) with the screen described and the glossary (theme = テーマ, accent =
アクセントカラー). Applied (builder's decisions):

- Agreed by both: `deleteHint` 「このテーマを使用中の場合は、代わりにqinqinの標準テーマが使われます。」 (戻ります implied it was used
  before); `hint` without the repeated 保存 (「保存したテーマはアカウントに保管され、ほかの人には見えません。」, between R1's
  ご自身の and R2's のみ); `needs` 「{ratio}以上が必要」 (no colon before the ratio's colon); `pair` 「{bg}上の{fg}」;
  `token.accentNamed` 「アクセントカラー（{name}）」 (no space before a placeholder, the glossary term); `token.chrome` 「外枠」
  (beside フォーカス枠 and 線); `scheme` 「テーマの種類」 (R2; a legend is a noun, R1 suggested ライトまたはダーク).
- R1 only: `apiError.themeContrast` quotes the list's label exactly (「不足：保存できません」); `accentsHint`
  「…に使われます」 (a button is coloured, not indicated); `blocked` counts colours with 色 (「…文字色が#色あります」);
  `filesHint` names the administrator as the one who installs.
- R2 only: `derived.readableMuted` 「補助テキスト（実際の表示）」 (short inside the pair row); `preview.level` 「HSK 1級」
  (glossary: HSK levels as 級).

## Off-site backups (2026-12-01, #233)

The 120 new keys of the off-site backups (109 `admin.offsite.*`, four audit actions, seven `apiError.*`) and the failure
mail (`mail.offsiteFailed.*`, server catalogue), read by two native-Japanese teacher agents (R1, R2,
`claude -p --effort high`, no tools). Applied (builder's decisions):

- Agreed by both (must-fix): `ownPassword` 「ご自身のパスワード（保存に必要）」 and `ownPasswordKey`
  「ご自身のパスワード（パスフレーズの設定に必要）」 (no あなた); `actionError` 「操作に失敗しました。もう一度お試しください。」 (the
  glossary's wording).
- Agreed by both (should-fix): `keepHint` (only the backups beyond the number are deleted; the English was rewritten
  too), `passphrase.warning` (取り戻す, not 再発行; R2's form), the failure mail says 保存先 like the page (R2 kept
  送信しています, as the other mails).
- `secret.replace`: R1 置き換え, R2 変更; 変更 chosen (the usual label for a stored credential).
- One reviewer, applied: `error.wrongPassphrase` 復号 (R1), `s3.pathStyle` 「MinIOなど、AWS以外の大半のプロバイダー」 (R1:
  the old form read as "other than MinIO and AWS"), `restoreHelp` 別のマシンでも・上記 (R1), `field.bucket` 英小文字 (R1),
  `passphrase.mismatch` short form (R1), `intro` keeps "on the server" (R2), `status.next` 「次回のバックアップ予定」 (R2).
- Not applied: R1's お送りしています in the mail (the other mails say 送信).
- Glossary: a section 「Off-site backups (#233)」.

## Grammar topics (2026-12-01, #373)

The 73 new keys (`grammar.browse.topic`, `grammar.browse.allTopics`, `grammar.lesson.topics` and the 70 labels
`grammar.tag.*` of OpenJLPT's topic tags), read by two native-Japanese teacher agents (A, B) with the screens described
and the glossary. Applied (builder's decisions):

- Agreed by both: `ability` 「可能」 (the textbook term, 可能形), `completion` 「動作の完了」 (a bare 完了 reads as the
  lesson state "Done"), `time` 「時間」 (a bare 時 is ambiguous as a chip), `manner` (both: 様子 is too close to 様態):
  「やり方」 (B; the tag covers 〜方, 〜とおりに and 〜ずに, not only 付帯状況, A's proposal), `politeness` (both nits):
  「丁寧な表現」 (B's form, matching くだけた表現 and 改まった表現; A proposed 丁寧語).
- B only: `addition` 「付加」 (添加 first suggests food additives).
- Not applied: B's 「分類」 for `grammar.browse.topic`, `allTopics` and `lesson.topics` — A accepted トピック and the glossary
  uses トピック (topic labels); B's swap of `desire` 希望 and `wish` 願望 — A advised against it (both terms are in use).

## An address in use on another account (2026-12-01, #325)

The changed `apiError.emailTaken` ("That email address is already in use on another account. Use a different
address."; it now shows when the code for a new address is entered, and to administrators), read by two native-Japanese
teacher agents (R1, R2) with both screens described and the glossary. Both: the draft is OK as it is, natural
です/ます, アカウント per the glossary, no あなた. Applied unchanged:
「そのメールアドレスはすでにほかのアカウントで使われています。別のアドレスを使ってください。」

## Passkeys (2026-12-01, #156)

The 51 new keys of passkeys (`account.passkeys.*`, `account.mfa.statePasskey`, `auth.signIn.passkey*`,
`auth.mfa.*Passkey*`, `admin.*.passkeys`, `apiError.passkey*`, `apiError.confirmationInvalid`), read by two
native-Japanese teacher agents (A, B) with `claude -p --effort high`. Applied (builder's decisions):

- Both agreed: never 「2つ目の手順」 (`intro`: 「2段階認証の確認方法としても使えます」); ブラウザ, not ブラウザー; status
  lines 〜中… (`adding` 「端末での操作を待機中…」); `limit` without the redundant 最大〜まで; `failed` 「操作に失敗しました。
  もう一度お試しください。」 (the glossary's binding wording); `recoveryIntro` without これらの; `secondStepNote` keeps
  「今後は」; `passkeyIntro` 「指紋認証・顔認証・PIN」 (no 「顔認証の入力」); `admin.mfaReset.line.passkeys` without
  「すべて」 (「1個がすべて」 was wrong for one); `passkeyRejected` with 本人確認 (the OS term).
- One reviewer, taken: `neverUsed` 「未使用」 (A, a status beside the dates); `cancelled` with が (B); `alreadyHere`
  「すでに登録されています」 (B, matching `passkeyExists`); `passkeyFailed` 「パスワードでログインしてください」 (B);
  `originMismatch` 「正規のアドレス」 (A); `passkeyExpired` 「時間切れ」 (B); `passkeyInvalid` 「使用できませんでした …
  パスワードを入力してください」 (B); `passkeyLimit`, `confirmationInvalid` (B).
- Not taken: `account.mfa.statePasskey` 「パスキーによる2段階認証が有効です」 (A): the sibling state lines all read
  「2段階認証は…で有効になっています」; changing one alone would break the set.
- B noticed that „On this device only" is wrong when the list is read on another device: English is now „On one
  device only", Japanese 「1台の端末のみ」.
- Glossary proposal (not yet added): パスキー, 同期されたパスキー, 1台の端末のみ, 未使用, 本人確認, 指紋認証・顔認証・PIN.

## Watch out on grammar lessons (2026-12-01, #375)

The 5 new keys `grammar.watchOut.*` (the box on a grammar lesson with the learner's own journal corrections on the
point), read by two native-Japanese teacher agents (A, B) with the screen described and the glossary. Applied (builder's
decisions):

- `title` (both): 「ここに注意」 — 注意 alone reads like a warning sign.
- `intro` (both drop 文法項目, which is stiff and uses 項目 of dictionary entries): 「日記の添削で、この文法について次の訂正がありました。」
  (B's sentence; A proposed 「日記に、この文法に関する訂正があります：」).
- `fix` (both: 「」 around the learner's text, outside the tags, so it does not run into と/に): 「「{quote}」と書いた箇所が
  「{correction}」に訂正されました。」 — A's 箇所 instead of ところ (which can read as a conjunction).
- `more` (both: ほかにも; A: name 訂正, since #件 next to 日記 reads as entries): 「日記には、ほかにも訂正が#件あります。」
- `entry` (both OK): 「{title}（{date}）」.
- Glossary gap noted by B: no term for "grammar point"; この文法 in prose here (not added to the glossary in this
  issue).

## Password policy and bulk account actions (2026-12-02, #316)

The new keys `account.password.*` (the rule checklist), `apiError.weakPassword*`, `apiError.invalidSelection`,
`admin.security.passwords*`, `admin.bulk.*`, three audit lines, two `admin.users.select*` labels and the three
notification mails, read by two native-Japanese teacher agents (A, B) with the screens described and the glossary.
Applied (builder's decisions):

- Both agreed: sign-in sessions are ログインセッション (`preview.sessions`, `done.sessions`, `everyone.text`); 有効期間 /
  無期限 for the maximum age (the options are durations); `fixed` as three parallel conditions with ・; the bulk audit
  lines without 複数の: 「パスワードの変更を一括で義務付けました」「ユーザーを一括でログアウトさせました」(A's 一括で);
  `passwordExpired` 「パスワードの有効期限切れにより、変更を求められました」 (no double が); `selected.open` 「選択した#人への
  操作…」; `tokenLine` with its subject 「対象のユーザーには…」; `includesSelf` without あなた and 「この端末」 for "here";
  `passkeys` with the subject 「パスキーでログインしたユーザーは」; `done` with short labels (no doubled nouns; 対象 for
  English "affected"); `emailsQueued` 「メール#通を順次送信します。」; the mails without あなた and in mail register
  (〜していただきます, ご利用いただく; B's wording).
- One reviewer, taken: the checklist lines as predicates 「数字を含む」… (B, parallel to 「ユーザー名と異なる」); 満たしている：/
  まだ満たしていない： (B; 達成 is the milestone word); `invalidSelection` (B); `hint` of the settings (B);
  `everyone.text` 「セキュリティ上の問題が起きたときに使います」 (B; 緊急時 too vague); `preview.line` with the sessions in
  brackets (B); `notify` 「メールアドレス確認済みの#人に…」 (B); `weakPasswordCommon` as a refusal (A) with 設定 (B).
- Not taken: A's `weakPassword` 「このパスワードはパスワードの条件を…」 (doubles パスワード).

## Access token expiry (2026-12-01, #328)

Two new keys (`settings.tokens.expiringSoon`, `settings.tokens.renewSoon`) and one changed
(`settings.tokens.form.expiryRange`, now with `{max}`), read by two native-Japanese teacher agents (A, B) with the
screen described and the glossary. Applied (builder's decisions):

- Agreed by both (nits): `expiringSoon` counter 件 instead of 個 (digital items in a list) and 「スクリプト内のトークン」
  (the token written in the script, not one belonging to it).
- Both OK: `expiryRange` 「有効期間は1〜{max}日にしてください。」 (the pattern of `nameLength`).
- Not applied: B's 「早めに置き換えてください」 for `renewSoon` (nit, B accepts the current one; A: OK) — a short bold
  label under 「あと3日で期限切れ」, so the noun phrase 「まもなく置き換えが必要」 stays.

## Groups with group admins (2026-12-02, #313)

The 110 new keys (`groups.*`, `admin.groups.*`, the user list's groups dialog `admin.users.groups.*` and its action,
`admin.delete.preview.groups`, `settings.admin.groups`, `settings.account.groups.*`, `apiError.groupNameTaken`,
`apiError.groupLocked`, `apiError.lastGroupAdmin`), read by two native-Japanese teacher agents (R1, R2, `claude -p
--effort high`, no tools) with the screens described and the glossary. The draft's `apiError.lastGroupAdmin` used
あなた and was rewritten before the review. Applied (builder's decisions):

- Agreed by both: `groups.error.action` 「操作に失敗しました。もう一度お試しください。」 (the glossary's sentence);
  accept/decline 承諾/辞退 everywhere (buttons, screen-reader names, statuses; pairs with 未承諾); removing a member is
  外す, never 削除 (削除 is deleting a group or an account): `members.remove`, `removeNamed`, `removed`,
  `admin.users.groups.*`; `invites.intro` with 使用回数の上限; the existing-account link 既存アカウント用のリンク;
  `lockedHint` 「クラスなどに向いています。ロック中でも、…外せます。」; `page.gone` 「…参加していないグループです。」;
  the re-authentication prompts 「…ご自身のパスワードの入力が必要です。」; `newAccountsHint` with 停止中 (R1's form);
  `delete.what`/`keeps` 「アカウントと学習データは削除されません。」; the typed name in 「」; verb-stem buttons and
  headings (参加, 招待, グループに参加); `join.privacy` (R2's form); `page.back` グループ一覧; `noAdminsHint` with 指名 and
  ご自身 (R2); `groupNameTaken` 「同じ名前のグループがすでにあります。」.
- One reviewer, applied: `requests.title` 届いた招待 (R2), `field.name` グループ名, `field.locked` as an action with the
  consequence in brackets, `leave.locked` and `apiError.groupLocked` with 依頼してください, `users.groups.title`
  所属グループ, `delete.preview.groups` 参加情報, `account.groups.open` グループ一覧を開く (R1), `roleSet`
  「{name}を{role}にしました。」 (R2); a withdrawn invitation has its own status `groups.members.withdrawn` (R2).
- Both noted that `{names}` must use the list separator: the group admins are now joined with `Intl.ListFormat`
  (「ann、tom」).
- Not applied: a full-width space after ？ in `leave.confirm` (R2, conditional): the catalogue does not do it.
- Glossary: a section 「Groups (#313)」.

## Permissions per group (2026-12-02, #319)

The 31 new keys (`groups.permissions.*`, `apiError.permissionDenied`), read by two native-Japanese teacher agents
(R1, R2, `claude -p --effort high`, no tools) with the screens described and the glossary. Applied (builder's
decisions):

- Agreed by both: permission names as noun phrases, so the AI one reads in `liftNamed` (R2's
  「自分のAIキーによるAI機能の利用」, with the glossary's AIキー); `key.changeTheme.hint` 「ライトモード・ダークモード、…」;
  `liftNamed` 「「{name}」をオンに戻す」; `admin.intro` with a subject and half-width digits (R2's wording);
  `key.uploadTexts.hint`: both changed the last sentence, R2's 「組み込みのソースにある本は引き続き使えます。」 applied.
- One reviewer, applied: the chip `narrowed` as a status label 「グループ管理者によりオフ」 (R1);
  `key.changeLanguage.hint` 「アカウント全体またはワークスペースごとに、…」 (R2); `defaults.intro` with ユーザー and
  「どのグループにも参加していない」 (R2).
- Not applied: R1's 「AI機能（自分のAIキー）」 (R2's noun phrase matches the other names' 〜の変更 form).
- Glossary: a section "Permissions per group (#319)".

## Optional common-password list and group bulk action (2026-12-02, #316 after the owner's decision)

Five keys (`admin.security.passwords.fixed`, `.commonOn`, `.commonOff`, `admin.bulk.group.open`,
`admin.bulk.dialog.titleGroup`), two reviewers (A, B). Both: `commonOn` ties the count to the passwords
(「パスワード#件のリスト」, B) since 「#件のリスト」 reads as "# lists"; `commonOff` uses the glossary's サーバー管理者 and drops
「この条件」 (no rule is shown in that state; B's wording). Not taken: B's 英大文字・英小文字 in `fixed`, because the
checklist lines already reviewed use 大文字・小文字.

## Registration approval (2026-12-02, #321)

## Sign-in services and linked accounts (2026-12-02, #337)

The 104 new keys (`auth.oidc.*`, `account.linked.*`, `admin.signin.*`, `settings.admin.signin`,
`admin.delete.preview.linkedAccounts` and 14 `apiError.*` codes), read by two native-Japanese teacher agents (R1, R2,
`claude -p --effort high`, no tools) with the screens described and the glossary. Applied (builder's decisions):

- Agreed by both: the button is also on the sign-up page, so not ログイン: 「{provider}で続ける」 (R2; R1 proposed
  続行) and the name hint quotes it; ほかのサービスのアカウント wherever a bare ほかのアカウント / このアカウント could mean
  the qinqin account (`orSignInWith`, `orSignUpWith`, `linkedNotice`, `apiError.oidcNotLinked` in R2's form);
  ブラウザ (not ブラウザー) as in the glossary; the button stem 連携 / {provider}を連携 like 参加 and 招待; the
  re-authentication pattern ご自身のパスワードの入力が必要です in `account.linked.intro`; `failed` without the mixed
  tenses; 半角英小文字 in `slugHint`; a clearer `allowSignupHint` (R1's form); `oidcWrongAccount`
  「別のアカウントでログインしました。」 (R2's form); `noSecret` 設定されていないため (R2).
- One reviewer, applied: `error.cancelled` が (R2), `confirmedReady` 本人確認済みです (R2), `callback` 次の (R1),
  `needsHttps` ドメイン名を使ったhttps://で始まるアドレス (R2), `signupOn` 新規登録可 (R2), `oidcHandoffInvalid`
  別のタブやブラウザ (R1), `providerDiscoveryFailed` オフにして保存 (R1); `linkedNotice` keeps でも (R1: the password
  still signs in too).

## Bulk password change and accounts without a password (2026-12-02, #337 × #316)

One new key, `admin.bulk.preview.passwordless`, read by two native-teacher agents (R1, R2, `claude -p --effort high`,
no tools). Both proposed a rewrite; applied as they agreed (German: both the same text, the passive „wird abgemeldet“
and „Anmeldung über einen Anmeldedienst“, since an account does not sign itself in; Japanese: 「該当するアカウント」 for
any count, and R2's 「ログイン用サービスを利用しています」 against the doubled ログイン).

## Study stages (2026-12-04, #354)

Seven new keys (`study.stage.none|new|learning|young|mature|mastered`, `stats.wordStateSummary.mastered`) and two
summary fragments for context, read by two native-Japanese teacher agents (R1, R2, `claude -p --effort high`, no
tools). R1: all OK (習得 for Mastered). R2: 習熟 instead of 習得, since 習得 only says "acquired" and may not read as
above 定着. Applied R2's 習熟 for `study.stage.mastered` and `stats.wordStateSummary.mastered` (the glossary row
follows). Not taken here: both noted that the summary joins its fragments with ", " (`wordStateSummary`, an older
code path); left for the area issue that rebuilds the word-state bar (#363).

## Pitch accent (2026-12-04, #182)

Four new keys (`packs.type.pitch`, `packs.uninstall.pitch`, `sources.error.pitch`, `sources.pitch.title`), read by two
native-Japanese teacher agents (R1, R2, `claude -p --effort high`, no tools) with the analogous 字源 strings. Both: all
four OK; アクセント alone is what accent dictionaries (NHK, OJAD) use. Both noted that 高低アクセント would be needed in
all four keys together if a screen also shows the accent colour (アクセントカラー); recorded in the glossary.

## Component library: states, confirm sheet, stage names (2026-12-04, #355)

Seventeen new keys (`common.state.*`, `common.confirm.*`, `common.stage.*`, `common.mastery.label`,
`common.tags.more`), read by two native-Japanese teacher agents (R1, R2, `claude -p --effort high`, no tools) with each
place described. Eleven OK by both. Applied:

- Agreed by both: menu paths in 「」 (`confirm.noWay`, `state.off.text`); 「パスキーを追加」 for "add a passkey";
  `confirm.password` as a noun-phrase label 「〜（確認用）」 — R2's 「ご自身のパスワード（確認用）」;
  `state.notFound.text` 「削除または移動された可能性があります。」 (both verbs passive); `state.noWorkspace.text` says
  why rather than repeating 「選ぶ」 — R1's 「利用するには学習言語が必要です。」; `state.notFound.title` less absolute
  than 「存在しません」 — R1's 「ここにはもうありません」.
- Both noted that `{counts}` in `stage.barLabel` must be joined with 「、」: the stage bar now joins with the
  locale's list format (`formatList`), which gives 「、」 in Japanese.

## Water switches (2026-12-04, #357)

Five new keys (`settings.appearance.water.title`, `.koi.label`, `.koi.sub`, `.waterMotion.label`, `.waterMotion.sub`),
read by two native-Japanese teacher agents (R1, R2, `claude -p --effort high`, no tools) with the place described.
`koi.label` and `koi.sub` OK by both. Applied:

- Agreed by both: `waterMotion.sub` 「端末で動きを減らす設定のときは常に静止します」 — 「視差効果を減らす」 is only the iOS
  name, and 「静止します」 says the water is drawn still (「止まります」 reads as halting midway).
- `water.title` 「水の演出」 (R2; R1 offered it if the bare 「水」 reads too bare): a settings heading should say it is
  decoration.
- `waterMotion.label` 「波紋と鯉の動き」 (R2): 「波紋と動き」 read as switching the ripples themselves on and off.

## Email-change confirmation (2026-12-05, #378)

The 19 new keys `account.emailChange.*` (the pending-change box on the account screen and the public `/email-change`
link page) and the two mails to the old address (`mail.emailChangeConfirm.*`, `mail.emailRemoveConfirm.*`), read by
two native-Japanese teacher agents (R1, R2, `claude -p --effort high`, no tools) with each place described, the
related `settings.account.email.*` and `mail.emailChanged` strings and the glossary. Applied (builder's decisions):

- Agreed by both: 「第三者にパスワードを知られています。」 stood as its own sentence after the advice and read as an
  unconditional claim to an owner who did ask; it now sits under the condition, before the action, in
  `cancelledByLink` and both mail bodies (R2's wording, which keeps the existing phrase: 「お心当たりがない場合は、
  第三者にパスワードを知られています。リンクを開いて…を取り消してから、パスワードを変更してください。」); the notice
  titles as noun phrases without です: `changeTitle` 「{address}への変更手続き中」, `removeTitle`
  「アドレスの削除手続き中」 (R2; R1 had メールアドレス); `confirmed` without the double passive
  「新しいアドレスの確認も済むと、変更が完了します。」 (R2's form, keeping も); `removeStarted` with 承認 as on the link
  page and in `oldWaiting` 「現在のアドレスに送信したリンクを開いて、削除を承認してください。」.
- One reviewer, applied: `agree` 「承認」 (R2, error: the glossary's button rule, verb stems; approve = 承認). R1 had
  noted the same rule but kept 「承認する」.
- Not applied: `intro` 「このリンクが届いたメールアドレス」 for このメールアドレス, since the page shows no address (R2,
  improve). Left for the owner's review, with the pair 「承認」 / 「変更を取り消す」 on the link page (the cancel key is
  shared with the account screen; neither reviewer flagged it).
- Both noted a source point: `done` and the shared `cancel` say "change" also for a removal; the English has the
  same mismatch.
- The rest OK from both; subjects OK.

## The frame and navigation, the workspace order (2026-12-04, #356, #398)

Twenty-two new or changed keys (the five places `nav.study`, `nav.read`, `nav.dictionary`, `nav.progress`,
`nav.community`; the bell `nav.bell`, `nav.bell.new`; the workspace sheet `nav.workspaces.add`,
`nav.workspaces.current`; the offline note `pwa.offline.*`; the Study place `study.place.*`; the workspace order
`settings.workspaces.move*`, `settings.workspaces.moved`; `settings.navLayout.ruleFits`), read by two native-Japanese
teacher agents (R1, R2, `claude -p --effort high`, no tools) with the frame described (five labels side by side on a
360 px phone, about 72 px each). Sixteen OK by both. **Agent reviews only; no person has reviewed these strings.**
Applied:

- Agreed by both: `nav.community` 交流 (コミュニティ is about 72 px at 12 px and would be cut off in the bar; the
  Community page's heading follows it); `nav.read` 読書 (the other labels are nouns); `nav.bell.new`
  「お知らせ、新着#件」 (full-width brackets are read out by some screen readers); `study.place.all` 「すべて学習」
  (まとめて reads as "in one batch"); `settings.navLayout.ruleFits` 「すべての項目が収まるため、バーにすべて表示されます。」
  (場所 reads as a physical location; R2's word order).
- R1 only, taken: `pwa.offline.queued` 「#件の復習結果がこの端末に保存されています。オンラインになると送信されます。」
  (two sentences read better aloud; 復習結果 is what is saved).

## The study session, the card menu, the session end, More ways to study (2026-12-05, #359)

Forty-eight new keys (the card menu `study.menu.*`; the session end `study.done.*`; More ways to study
`study.custom.*`; the answer choices' names `common.choice.right`/`wrong`; the grade split's name
`common.grade.count`), read by two native-Japanese teacher agents (R1, R2, `claude -p --effort high`, no tools) with
the screens described. Thirty-four kept. **Agent reviews only; no person has reviewed these strings.** Applied:

- Both: `study.done.trouble` 「苦戦したカード」 and `study.done.hardOnes` 「苦戦したカードを練習」 (cards are not only
  words); `study.done.level` 「レベル{level}、レベル{next}まで{percent}%」; `study.done.nextNow` 「復習待ち#枚」 (a noun
  phrase like the other parts of the Next line; 期限 reads as a deadline); `study.menu.buried`
  「今日は出題しません。明日また出題されます。」 (出題 throughout); `study.menu.reported`
  「ありがとうございます。ご提案を送信しました。内容を確認します。」.
- `study.done.more`: both against the bare 「あと10枚」 on a link; R2's 「さらに{count}枚練習」.
- `study.menu.new`: both against 「新しいカード」 after the card kind; R2's 「未出題」, the pair of 「#回出題済み」.
- `study.menu.suspendSub`: both against the mixed sentence and fragment; R2's 「出題停止。デッキから再開できます」.
- `study.done.reshown` 「成績には含みません」 (R1; 記録 suggests the streak); `study.done.bonus` 「デイリーボーナス
  +{xp}」 (R2); `study.menu.entrySub` 「{word}の辞書項目」 (R2, the glossary's 項目).
- `study.done.gradeAgain`/`gradeHard`: 「もう一度 #回」/「難しい #回」 (R2: 「×」 is read aloud as 「かける」). R2's `=1`
  form is not taken: the catalogue's message format has no exact matches.

## The Dictionary, entries, characters and their stats (2026-12-05, #361, #399)
Fifty-four new keys (the Dictionary's tabs, tone choice, character strip, sections, built-with and "more ways" links
`search.*`; the entry's tags, 「知っている」, parts tree and words `entry.known.*`, `entry.parts.*`, `entry.tags.label`,
`entry.wordsWith.*`; the character stats page `entry.stats.*`; sharing to all one's groups `notes.shared.allGroups`,
`notes.shared.sharedGroups`, `notes.shared.form.whoAllGroups`), read by two native-Japanese teacher agents (R1, R2,
`claude -p --effort high`, no tools) with the screens described. **Agent reviews only; no person has reviewed these
strings.** Applied:
- Both: `entry.stats.firstSeen` 「初回学習日」; `entry.stats.memoryLabel` as a full phrase (R2's
  「#回の復習で、記憶は{from}から{to}になりました」); `entry.stats.notFoundText` 「統計は一文字の項目にのみ記録されます。」;
  `notes.shared.allGroups` 「参加中の全グループ」; `search.section.characters`/`words` 「文字（{count}）」「単語（{count}）」
  (・ between a label and a count reads as a list); `search.strip.yoursFirst` 「学習中の文字を優先」.
- R1 only, taken: `entry.known.failed` 「「知っている」に設定できませんでした。…」; `entry.stats.nextDue` 「次の復習日」
  (the label sits on a date).
- R2 only, taken: `entry.stats.memoryLapses` in polite style 「#回忘れました」 (its zero form dropped: the catalogue takes no `=0`) and the joiner
  `entry.stats.memoryWithLapses` 「{memory}。{lapses}」; `notes.shared.form.whoAllGroups` without 「あなた」;
  `search.tabs.notes` 「マイノート」 (メモ is also one of its sources and the note tag).
- Not applied: R2's 「#デッキに収録」 for `search.tags.inDecks` — kept 「#個のデッキに収録」 as `entry.chips.inDecks` has it.
- The rest OK from both.

## Pitch-accent lines (2026-12-05, #281)
Twelve new keys (the Visual aids switch `settings.aids.pitchAccent`, `settings.aids.pitchAccentNote`; the line's
screen-reader name, kinds, drop and credit `study.aids.pitch.*`), read by two native-Japanese teacher agents (R1, R2,
`claude -p --effort high --tools ""`) with the screens described. **Agent reviews only; no person has reviewed these
strings.** Applied:
- Both: `study.aids.pitch.name` 「「{reading}」のアクセント：{kind}、{drop}」 and `nameTag` with 「」 (a kana reading
  otherwise runs into の); `settings.aids.pitchAccentNote` with 表示 (「線を引きます」 sounds like the learner draws) and
  the places separated from which words have it — R2's wording 「…音の高さが下がるところで下に折れます。単語のページ、
  カードの答え、リーダーのポップアップで、アクセントパックに収録されている単語に表示されます。」.
- R1 only, taken: `study.aids.pitch.credit` 「アクセント出典：{name}（{license}）」 (出典 makes it read as a credit).
- The kinds 平板型・頭高型・中高型・尾高型, 「{n}拍目のあとで下がる」 and 「下がり目なし」 OK from both. Both ask for a
  spot check that Japanese screen readers say 頭高型 and 尾高型 right (Local follow-up of #281).

## Speaking cards, Say it and Keep my recordings (2026-12-05, #134, #136)

Fifty-five new keys (the speaking card, the recorder `study.speaking.*`, Slower and Say it on the listening card,
Settings `settings.speaking.*`) and three changed lists of the opt-in kinds, read by two native-Japanese teacher agents
(R1, R2, `claude -p --effort high`, no tools) with the screens described. **Agent reviews only; no person has reviewed
these strings.** Applied:

- Both: Say it 「発音練習」 (a noun phrase; 練習 says nothing is graded); status lines in the 〜中… form
  (「マイクを準備中…」, 「録音を分析中…」); `problem.denied` names its object (「このサイトのマイクを許可して」);
  `settings.speaking.onDevice` 「録音は端末の外に送信されません」 (残ります wrongly suggests keeping); `settings.speaking.keep`
  「録音を保存」 (no 〜する on a label); Record again not 「もう一度録音」 beside the grade もう一度: R2's 「再録音」 (as 再試行).
- R1 only, taken: `advice.tonesRight` / `accentRight` 「…は合っているようです。」 (advice, not a verdict); `advice.self`
  「録音を聞き返して、…」; `privacy.memory` 「録音はこの端末の外に送られず、カードを離れると消えます。」;
  `settings.speaking.kept` 「#件保存済み」 (not a command).
- R2 only, taken: `study.speaking.panel` 「発音して聞き比べ」; 「停止」 in brackets in the recording line; `problem.busy` が;
  `advice.unsure` 「この録音では判断が難しいです。…」.
- Not applied (outside this change, noted for #369): both flagged `study.types.intro` (並べ替え for sentence cards, 作られます
  vs 作成されます). Card type and task 発音 OK from both. The rest OK.

## Settings, dictionary names and order, the workspace order (2026-12-05, #366, #397, #398)
Seventy new or changed keys (the Settings list and screen names `settings.screens.*`, `settings.list.*`; the reorder
buttons `common.sort.*`; the dictionary list, page and add screen `settings.dictionaryList.*`,
`settings.dictionary.*`, `settings.dictionaryAdd.*`; About `settings.about.*`; `settings.workspaces.hint`,
`settings.workspaces.delete`), read by two native-Japanese teacher agents (R1, R2, `claude -p --effort high`, no
tools) with the screens described. **Agent reviews only; no person has reviewed these strings.** Applied:
- Both: `common.sort.moved` 「{position}番目になりました（全{count}個）」; インストール対象 for "installed for";
  `settings.dictionary.lookup` 「辞書引きのポップアップに表示」 and its sub line; `position` 「辞書引きでの表示順」;
  `where` 「表示場所」; `dictionaryAdd.chooseSub`; screen names 「アプリ情報とライセンス」「キーボードと辞書引き」
  「ホーム画面とナビゲーション」「プライバシーとブロック」「音声と読み上げ」.
- R1 taken: `packName` (自分にだけ, not ご自身, like the other strings), `dictionaryAdd.note`, `dictionaryList.hint`,
  `list.adminValue` 「管理者権限あり」.
- R2 taken: `earlier`/`later` 「繰り上げ」「繰り下げ」 (a pair), `useSub` (the lookup sub line's shape),
  `removeTitle` with 「」, `scopeServer` 「全ユーザー」, `list.accountSub` 「アカウント、パスワード、ログイン」 (shorter).

## Server admin (2026-12-05, #367)
144 new or changed keys (the admin home `admin.home.*`, the section names `admin.section.*`, one account
`admin.user.*`, the accounts list `admin.users.*`, the activity log `admin.audit.*`, `admin.groups.confirm.remove`,
`admin.security.openLog`), read by two native-Japanese teacher agents (R1, R2, `claude -p --effort high`, no tools)
with the source, the notes and the house style. **Agent reviews only; no person has reviewed these strings.** Applied:
- Both: `admin.home.badge.waiting` 「承認待ち #件」; `admin.home.log` 「操作記録」; `admin.section.defaults`
  「デフォルト設定」 (初期設定 reads as first-run setup); `admin.user.delete.title` 「{name}のアカウントとすべてのデータを…」;
  `admin.user.delete.type` 「確認のため「{name}」と入力」; `admin.user.removeGroup.text` 「…を利用できなくなります。」;
  `admin.user.resetMfa.sub` 「認証アプリの登録、…」 (not the app itself); `admin.user.signOut.text` 「…すべての端末から
  ログアウトされ、すべてのアクセストークンが無効になります。」 (devices do not stop working); `admin.user.since` 「{date}に作成」;
  `admin.user.twoStep.email` 「メールで届くコード」; `admin.users.filter.noTwoStep` 「2段階認証なし」;
  `admin.user.resetLink.shown` without the doubled だけ (R2's wording).
- R1 only, taken: 「{name}のアカウントを無効に…」 in `disable.title` and `disabled`; `admin.user.notFound`
  「アカウントが見つかりません」.
- R2 only, taken: `admin.home.allTotals` 「すべての集計」; `admin.home.stat.active7` 「今週アクティブ」;
  `admin.user.new.adminSub` 「あなた自身の本人確認が必要です」; `admin.user.newPassword.sub` 「今すぐログアウトされ、次回ログイン時に
  設定します」; `admin.user.removeAdmin.text` with が.
- `admin.audit.readOnly` gained 「記録は180日間保存されます。」 after the reviews (the server's retention); not re-read.
- The rest OK from both.

## Getting started, Setup and the Android first run (2026-12-05, #368, #405)
102 new or changed keys (as in the German entry), read by two native-Japanese teacher agents (R1, R2,
`claude -p --effort high`, no tools) with the screens described. **Agent reviews only; no person has reviewed these
- Both: `auth.mfa.title` 「2段階認証」 (the glossary's rule for "a second step"); `auth.reset.linkGone`
  「このリンクは無効です」; `account.setup.scanStep1–3` (「このQRコード」, full-width colon, 「確認コード」);
  `account.recovery.title` 「リカバリーコードを保存」; `app.setup.failed` 「操作に失敗しました。…」 (binding rule);
  `app.setup.finish` 「学習を開始」; `app.setup.languages.appLanguage` 「表示言語」; `app.setup.start.check` (not 調べる,
  the glossary's look-up); `app.setup.start.knownNote` 「既知として登録」; `app.setup.goal.title` 「1日の目標は？」; the
  three paces with full-width parentheses; `app.setup.goal.remindAt` 「{time}に通知」; `app.setup.features.title`
  「どの機能を使いますか？」; `app.setup.features.courses` 「ユニット」 (glossary); `app.workspaces.chooseLanguage`
  「言語を選択」; `app.firstRun.checking` 「サーバーを確認中…」; `app.firstRun.cleartext`; `app.firstRun.errorTitle`
  「サーバーを開けませんでした」; full-width parentheses and colons in the first-run messages; `app.firstRun.saved.webview`.
- R1 only, taken: `auth.signIn.passkey`/`auth.mfa.usePasskey` 「パスキーを使用」; `auth.emailLogin.usePassword`
  「パスワードでログイン」; `app.setup.languages.title` 「どの言語を学びますか？」; `app.setup.start.upTo`
  「既知とする上限の級」; `app.workspaces.emptyTitle` 「最初のワークスペースを作成」; `app.firstRun.useAddress`
  「{address}を使用」; `app.firstRun.problem.scheme`/`insecurePublic` 「ローカルネットワーク内」.
- R2 only, taken: `app.setup.title`/`progress` 「セットアップ」 (初期設定 is the glossary's "default for new accounts",
  #314); `app.setup.stepOf` 「全{total}ステップ中{n}ステップ目」 (spoken; a screen reader reads 「/」); `app.setup.start.where`,
  `someSub`, `checkSub`; `app.workspaces.emptyText`; `app.firstRun.droppedPath`; `app.firstRun.failure.unreachable`
  (not つづり for an address).
- Not applied: R1's 「自分の級を判定する」 (R2's shorter 「実力を測る」 taken). The source changes listed in the German
  entry apply here too (the Practice line, the certificate help, „Ask whoever runs it“).

## Progress: the place, the overview, the character map and the forecast (2026-12-05, #363)
Sixty-four keys (the view tabs and the place `stats.tabs.forecast`, `stats.tabsLabel`, `stats.backToProgress`,
`stats.week.title`; the overview `stats.overview.*`; the map's head, groups and Change sheet `stats.map.head`,
`stats.map.change`, `stats.map.groupDown`, `stats.map.showAll`, `stats.map.showFewer`, `stats.map.noneTitle`,
`stats.map.sheet.*`; the forecast's numbers, key, areas, what-if and exam row `stats.forecast.*`;
`widgets.forecast.open`), read by two native-Japanese teacher agents (R1, R2, `claude -p --effort high`, no tools)
with the screens described. **Agent reviews only; no person has reviewed these strings.** Applied:
- Both: the plural form kept for `stats.overview.streakDays` and `stats.map.sheet.count` (other only);
  `stats.overview.activityFailed` with アクティビティ (the glossary term); `stats.map.head` 「定着以上」 (the same number as
  the donut, which includes 習得); `stats.forecast.numbersLabel` 「今後の復習数」; `stats.forecast.perDay` 「1日{n}回」;
  `stats.forecast.newPerDay` 「1日の新規カード数」; the what-if sentences 「新規カードを1日{perDay}枚にすると…に落ち着く」
  (R1's 「見込みです」 taken); `stats.forecast.whatIf.note` 「数を選んで試せます。1日の上限の設定は変わりません。」;
  `stats.forecast.plan.behind` 「…にすれば間に合います」.
- `stats.overview.summary`: both against 「文字と数字」 (reads as alphanumeric); R2's 「文字の内訳と主な数値」.
- `stats.forecast.whatIf.waiting`: both split it into two sentences; R2's 「未学習の新規カードが#枚あります。」.
- R1 only, taken: `stats.tabsLabel` 「進捗の表示切り替え」, `stats.overview.weekNone` 「今週はまだ学習していません。」,
  `stats.map.showFewer` 「折りたたむ」.
- R2 only, taken: `stats.forecast.offTitle` 「単語カードはオフです」.
- Not applied: R2's suggestion to replace the " · " separator with ・ (it is a visual separator here, as elsewhere).

## Read and Journal, part 2, and the browser add-on (2026-12-05, #362 part 2)
Seventeen keys (the photo's Read with `journal.photo.engineAi`/`engineOffline`; journal settings
`journal.settings.corrections`/`aiRow`; the talk's length `journal.talk.count`; the add-on's first run and its four
problems `reader.addon.options.setup.*`, `reader.addon.options.trouble.*`; the panel's `reader.addon.popup.open` and
`signedIn`; read aloud `reader.aloud.position`; the reader's `reader.display.knownScore` and `reader.words.list`), read
by two native-Japanese teacher agents (R1, R2, `claude -p --effort high`, no tools) with each key's context. **Agent
reviews only; no person has reviewed these strings.** Applied:
- Both: `journal.settings.aiRow` 「AIプロバイダーとAPIキー」 (キー alone is vague); `reader.addon.options.trouble.unreachable`
  「アドレスが正しいか、サーバーが稼働しているか」 (two parallel clauses); `reader.addon.options.trouble.workspace`
  「ワークスペースの制限がないトークン」 (names the limit); `reader.addon.options.trouble.token` with 「取り消された」 for
  revoked (R1) and 「使えません」 (R2, as in the workspace line).
- R2 only, taken: `reader.addon.options.setup.title` 「サーバーに接続」 (a heading without する);
  `reader.addon.options.trouble.insecure` 「https:// で始めてください（http:// は自分のネットワーク内のサーバーのみ可）」.

## Progress: goals, the goal sheet, your plan, your week and milestones (2026-12-05, #363 part 2)
Seventy keys (`stats.tabs.goals`, `settings.goal.moved`, `goals.sheet.*`, `goals.page.*`, `study.plan.headTitle`,
`study.plan.noneTitle`, `study.plan.unavailableTitle`, `study.plan.headSub`, `study.plan.shareLabel`, `study.plan.takes`,
`study.plan.row.*`, `study.plan.thisWeek`, `study.plan.day.*`, `weekly.page.headline`, `headlineDays`, `byDay`,
`compared`, `comparedBefore`, `value`, `reached`, `reachedPast`, `milestones.page.*`, `milestones.next.*`,
`stats.overview.monthLink`), read by two native-Japanese teacher agents (R1, R2, `claude -p --effort high`, no tools)
with the screens described. **Agent reviews only; no person has reviewed these strings.** Applied:
- Both: `goals.sheet.unitMinutes` 「分（1日あたり）」; `study.plan.noneTitle` 「目標試験が設定されていません」;
  `study.plan.unavailableTitle` 「目標試験を利用できません」; `study.plan.headSub` 「進捗{percent}」 (started, not
  achieved); `study.plan.shareLabel` 「目標のうち学習を始めた割合」; `study.plan.row.youDo` 「最近は」;
  `study.plan.row.charactersPerDay` / `charactersToGo` with 漢字 (the map tab's word); `milestones.page.emptyText` with
  達成; `goals.page.break` and `goals.page.othersCount` reworded (R1's 「休みを設定」, R2's 「{n}件（最大{max}件）」);
  `goals.sheet.countLabel` 「数える対象」 (R2).
- R1 only, taken: `goals.sheet.aDayLabel` 「1日あたりの目標数」; `goals.page.day` 「メインの目標を{percent}達成」.
- R2 only, taken: `settings.goal.moved` 「…で設定できます」; `goals.page.doneLeft` 「完了{done}・残り{left}」;
  `weekly.page.comparedBefore` 「前週との比較」; `milestones.page.next` 「次のマイルストーン」 (もうすぐ is wrong for
  distant ones); `goals.page.aDay` 「1日あたり{goal}」 (both noted 1日 could read as ついたち).

## Dictionary leftovers: the lookup history, the draw page, the map's way to the stats (2026-12-05, #361b)
Seventeen keys (`lookups.when.*`, `lookups.emptyTitle`, `lookups.emptyText`, `lookups.open`, `lookups.selectOften`,
`lookups.addTo`, `lookups.forget`, `lookups.selection`, `lookups.deckSheet.*`, `search.backToDictionary`,
`stats.map.tapAgainStats`), read by two native-Japanese teacher agents (R1, R2, `claude -p --effort high`, no tools)
- Both: `lookups.when.label` 「期間」; `lookups.forget` 「履歴から削除」 (the 漢語 action names beside 追加 and 選択);
  `lookups.emptyTitle` apart from the tabs' empty states (R2's 「履歴はまだありません」); `lookups.emptyText` as an
  explanation, not a request (R2's 「…または検索結果を開くと、ここに記録されます。」).
- R1 only, taken: `lookups.open` 「{word}を辞書で開く」; `lookups.deckSheet.add` 「「{deck}」に追加」;
  `stats.map.tapAgainStats` 「もう一度タップすると、この字の統計を開きます。」.

## Settings, part 2: the account's screens, Easier reading, time off, scheduling, adding a dictionary (2026-12-05, #366)
The same sixty-seven keys as de, read by two native-Japanese teacher agents (R1, R2, `claude -p --effort high`, no
tools). **Agent reviews only; no person has reviewed these strings.** Applied:
- Both: `account.mfa.codesLeft` 「残りのコード数」; `account.mfa.emailCodes` 「メール認証コード」; `account.mfa.recoveryNote` in
  separate sentences; `settings.account.password.signOutOthers` without する; `settings.account.sessions.sub` with a colon
  before {lastActive}; `settings.account.storage.uses` 「使用容量の内訳」 (R2); `settings.dictionaryAdd.entries` as ICU plural
  (R2's 件); `holdsBoth`/`holdsTerms` 「単語」; `languageNeeded` ending 「言語を選択してください」; `noRoom` in two sentences
  (R2); `packSub` 「qinqin辞書パック形式・全員向け。…」 (R2); `settings.screens.twostep` 「2段階認証」 (the term used across the
  catalogue); `settings.tokens.yours` 「発行済みのトークン」; `settings.screens.files`/`yourdata` without あなた (R2's 自分の,
  matching 「自分」 for Me); `settings.screens.known` 「既習の範囲」 (R1).
- R1 only, taken: `signOutOthersSub` 「…おそれがある場合におすすめです」; the FSRS hint with 「復習履歴」「記憶の傾向」.
- R2 only, not taken: `settings.account.password.forgot` as a question — kept as a link label.

## How strict, Say it outside a card, and `study.types.intro` (2026-12-05, #136 part 2)
Seven new keys (`settings.speaking.strict.*`: How strict, its guide line and the three levels;
`study.speaking.privacy.practice`, `study.speaking.noModelPractice`) and the fix of `study.types.intro` that both
reviewers of #134/#136 flagged, read by two native-Japanese teacher agents (R1, R2, `claude -p --effort high`, no
tools) with the screens described. **Agent reviews only; no person has reviewed these strings.** Applied:
- Both: `study.types.intro` with 作成されます (the standard verb for what the app makes) and 「もとに」 (the draft had
  dropped "made from the words"); 並べ替え kept — it is the picker's own label for Sentence (Word Salad), and both
  checked that the intro must match the picker. R1's wording taken: two sentences, so 調整できます no longer reads as a
  property of the five kinds only.
- R1 taken: `strict.sub` 「評価は自分でつけます」 (評価をつける pairs with grading a card).
- R2 taken: `strict.label` 「指摘の厳しさ」 (判定 suggests pass/fail grading, against the guide line; the setting only
  decides when a mistake is pointed out); `noModelPractice` 「自分で読んで、声に出してみてください。」 (読んだとおりに
  reads as "as you just read it"; gentler and fits a sentence).
- 甘め・標準・厳しめ and `privacy.practice` OK from both.
- Second round (the same day): three advice lines for Say it outside a card, which has no grade
  (`study.speaking.advice.practiceBefore`, `practiceCompare`, `practiceSelf`: the card's lines without "grade
  yourself"), read by two more reviewer runs (R1, R2): all three OK from both, as drafted.

## Community, part 2: groups, challenges, classes, safety sheets, banners (2026-12-05, #364 and #365)
161 keys (the group page and its tools, challenges, classes, the safety sheets, friends' sharing and shared goal,
Community's Lately and Shared, the profile's Shared part, the banner queue, the corrections tabs,
`settings.reminders.people.challenges`), read by two native-Japanese teacher agents (R1, R2, `claude -p --effort high`)
- Both: `entry.corrections.tab.decided` 審査済み (pairs with 審査待ち); `challenges.list.how` keeps „in any of their
  workspaces“ (R1's wording); `friends.goal.sent` without さん (several names); `groups.admin.feedSub`
  メンバーが共有したもの; `groups.admin.permissionsSub` サーバーの許可範囲内で制限; `groups.manage.startChallengesSub`
  …だけが始められます; `groups.new.next` with the path in 「」; `groups.page.youAdmin` as a noun phrase in the meta line;
  `safety.block.alsoReport` あわせて….
- R1 only, taken: `friends.goal.perDay` 1日の学習時間（分）; `groups.class.page.deleteText` names whose study and list;
  `groups.class.page.deleteTitle` with 「{title}」; `groups.manage.canLeaveSub` as two sentences.

## Health: the proxy's post-quantum key exchange (2026-12-06, #449)
13 keys (`admin.health.f.settings.postQuantum.*`, `admin.health.pqReason.*`, `admin.health.readGuide`), read by two
native-Japanese teacher agents (R1, R2, `claude -p --effort high`, no tools) with the page and the sentence the reasons
are inserted into described. **Agent reviews only; no person has reviewed these strings.** Applied:
- Both: `classical` without 現在記録された (R1's 従来型 and いま記録された通信が); `oldTls` without 「これには…がありません」
  (R2's 耐量子鍵交換に対応していない{version}); `pqReason.blocked` アウトバウンド接続 (外部接続 reads as incoming; R1's
  接続先のアドレス); `pqReason.dns` ホスト名; `readGuide` 対処方法を読む（英語） (offered as optional by both).
- R1 only, taken: `unreachable` サーバーから{host}に接続できなかったため、鍵交換を確認できませんでした：{reason}。 (mirrors
  `admin.health.error`; says the server, not the browser, connected).
- The rest OK from both, as drafted.
- Second round (the same day, after the coordinator's ruling that the check never connects to a private address):
  `admin.health.f.settings.postQuantum.privateAddress`, read by two more reviewer runs (R1, R2). R1 OK; R2 taken:
  ローカルアドレスまたはプライベートアドレス (the standard terms, kept parallel) instead of ローカルまたはプライベートのアドレス.

## Courses: listening without a voice (2026-12-08, #488)
1 key (`courses.roadmap.listeningHidden`, the one quiet line under the course path when listening lessons are left out
for want of a voice, followed by a link to 「音声と読み上げ」), read by two native-Japanese teacher agents (R1, R2,
`claude -p --effort high`, no tools). **Agent reviews only; no person has reviewed this string.** Applied:
- R1 OK as drafted; R2 taken: があれば instead of があると (the voice is not there yet; があると reads as a general rule).
- R2's 端末の読み上げ音声 / AI音声 not taken: the catalogue's own names are 端末の音声 (`common.audio.deviceVoice`) and
  AIの読み上げ音声 (`common.audio.aiVoice`), which R1 also asked to keep.
- Removed with the empty lesson screen: `courses.player.noVoice`, `courses.player.noWords` (retired).

## Study cards: the re-show count and the tone button (2026-12-08, #486)
No new key, so no reviewer run. Removed from every catalogue: `study.session.progressRepeat`
（「{position} / {total}、やり直し{count}」）: a card that comes back now adds one to the total and the top bar shows
`study.session.count` alone. The tone card's new button on each pad and the group of five tones it opens take their
names from the existing `flashcards.tone.toneForN`（「{n}音節目の声調」）and `flashcards.tone.toneFor`;
`flashcards.tone.prompt`（「ボタンを使うか」）still fits, the five tones are buttons behind that one.

## Grammar list: the check for a lesson done (2026-12-08, #491)
1 key (`grammar.browse.lessonDone`, the accessible name of the check at the end of a grammar row), read by two native-Japanese
teacher agents (R1, R2, `claude -p --effort high`, no tools) with the row and how a screen reader reads it described.
**Agent reviews only; no person has reviewed this string.** Applied:
- R1: the draft 完了 OK. R2, taken: 学習済み — on a grammar list 完了 is also a grammar term (perfective, as in 〜た or
  〜てしまう), so 「〜た、過去（普通形）、完了」 would sound like part of the description; 学習済み is plainly a learner
  status and does not clash with 習得 (the level's "learned" count).

## The app's error page (2026-12-08, #490)
3 keys (`common.errorPage.title`, `.text`, `.reload`), read by two native-Japanese teacher agents (R1, R2, `claude -p
--effort high`, no tools) with the page described (inside the app, a program error, one Reload button, Home as a link
in the line). **Agent reviews only; no person has reviewed these strings.** Applied:
- Both: `text` without the sentence-initial 「または」 and without a second 「〜ください」.
- R1's wording taken: 「再読み込みして、もう一度お試しください。<link>ホーム</link>に戻ることもできます。」 (keeps the
  glossary's 「もう一度お試しください」 and offers Home as an option; R2's 「〜いただくか、〜に戻ってください」 not taken).
- `title` and `reload` OK from both, as drafted.

## Level deck: all of it in the decks (2026-12-08)
1 key (`flashcards.system.allAdded`, the quiet line under the buttons of a level deck once every word or character of
the level is in the learner's decks), read by two native-Japanese teacher agents (R1, R2, `claude -p --effort high`, no
tools) with the page and its buttons (「マイデッキに追加」, 「この級を学習」) described. **Agent reviews only; no person
has reviewed this string.** Applied:
- Both: 「この級の内容は…」 instead of the draft 「この級は…」 (the draft reads as if the level itself was added; 「の内容」
  covers words and characters).
- R1 only, taken: 「マイデッキ」 as on the add button. Result: 「この級の内容はすべてマイデッキに追加済みです。」

## Editing the home page in place (2026-12-08, #493)
12 keys (`app.home.edit.*`: the edit mode's heading, hint, Add/Remove buttons, the hidden-widgets panel, the undo line
and the empty state with its link), read by two native-Japanese teacher agents (R1, R2, `claude -p --effort high`, no
tools) with the edit mode, the panel and the undo strip described. **Agent reviews only; no person has reviewed these
strings.** Applied:
- Both (R1 as optional): `emptyLink` 「<link>ホーム画面を編集</link>すると、ウィジェットを追加できます。」.
- R2 only, taken: `remove` 「{widget}をホーム画面から削除」 (R1 kept 「{widget}を削除」; the longer one says the widget is
  only hidden from Home, not deleted).
- The rest OK from both, as drafted.
- Removed with Settings → Home and navigation: `app.home.chooseWidgets`, `settings.home.{hiddenHere, hint, ifAdded,
  layout.*Description, loadFailed, loading, noWidgets, notFor, on, preview, previewEmpty, previewHint,
  previewHintLanguage, title}`, `settings.screens.layout` (retired).
- Second round (the same day, after a code review: edit mode reads the layout again before changes build on it):
  `app.home.edit.loading`, `app.home.edit.loadFailed`, read by two more reviewer runs (R1, R2). `loading` OK from both,
  as drafted. Both: `loadFailed` 「…読み込めませんでした（{reason}）。読み込みが完了するまで変更できません。」 (the draft's
  「そのため、まだ変更できません。」 read stiff; the new line says what has to happen first, before 「再試行」).

## Natural voice and fetched packs: error texts (2026-12-09, drafts, not yet reviewed)
9 keys (`apiError.fetchBusy`, `apiError.packFetchDisabled`, `apiError.packFetchFailed`, `apiError.speechUnavailable`,
`apiError.speechNoReading`, `apiError.speechTooLong`, `apiError.speechBusy`, `apiError.speechFailed`,
`apiError.speechClipGone`), added with the speech contract (`docs/contracts/speech/`, contract 164) so every catalogue
code has a text. **Drafts only: no reviewer run and no person yet.** They get their reviewer run together with the
natural-voice settings strings (task D2 of `docs/superpowers/plans/2026-12-09-kokoro-speech-pack.md`); 「自然な音声」 is a
working term until then. `speechClipGone` and `speechFailed` say 「音声」, never 「録音」 (the learner's own recording
in Say it).

## Natural voice: the speech pack type in the pack list (2026-12-09, drafts, not yet reviewed)
2 keys (`packs.type.speech` 「自然な音声」, `packs.uninstall.speech`), added with the pack type `speech` (task C1 of
`docs/superpowers/plans/2026-12-09-kokoro-speech-pack.md`). **Drafts only: no reviewer run and no person yet.** They get
their reviewer run with the natural-voice strings of task D2. 「インストール可能」 stands for the admin list "Available to
install" (task D3), whose Japanese name is not settled yet; the two must match.

## Natural voice: the voice choice in Settings → Audio (2026-12-09, drafts, not yet reviewed)
12 keys (`settings.audio.natural.*`: `title` 「自然な音声（サーバー）」, `female` 「女性」, `male` 「男性」, `off`
「端末の音声のみ」, `needsServer`, `offlineNow`, `unavailableNow`, `sample` 「サンプルを再生」, `playing`,
`sampleFailed`, `credit`, `sources`), added with the voice choice (task D2 of
`docs/superpowers/plans/2026-12-09-kokoro-speech-pack.md`). **Drafts only: no reviewer run and no person yet.** The
reviewer run takes them together with the error texts and the pack-type strings above. 「端末の音声」 follows
`settings.audio.deviceVoice`; `playing` repeats `settings.audio.ai.playing`; `sampleFailed` follows
`settings.audio.ai.sampleFailed`. 「記載されたライセンス」 keeps the rule that a licence is only ever shown as stated.

## Natural voice: Available to install and Server admin → Speech (2026-12-09, drafts, not yet reviewed)
54 keys, added with task D3 of `docs/superpowers/plans/2026-12-09-kokoro-speech-pack.md`: `packs.available.*` (the
list 「インストール可能」 in Server admin → パック, with the licence check, the download progress and its error texts),
`packs.list.filesMissing`, `admin.home.tile.speech` 「音声合成」 and `admin.speech.*` (the page with the switch
「自然な音声を提供する」, the engine, `QINQIN_SECRET`, each language's state, the memory, CPU and cache notes and
「キャッシュを空にする」). **Drafts only: no reviewer run and no person yet.** The reviewer run takes them together with
the D2 strings and the error texts above. Open: whether the tile should read 「音声合成」 or 「自然な音声」 like the
page's heading; 「エンジン」 and 「クリップキャッシュ」 are kept as admin terms; the state parts of a language
(`admin.speech.lang.*`) are joined with 「 · 」. `packs.list.filesMissing` quotes `packs.available.title`; the two must
match.

## Natural voice: the Sources page section (2026-12-10, drafts, not yet reviewed)
14 keys, added with task F1 of `docs/superpowers/plans/2026-12-09-kokoro-speech-pack.md`: `sources.speech.*` (the
section 「自然な音声」 at `/sources#sources-speech`: `title`, `lede`, `none`, `signedOut`, `engine.title`
「モデル・テキスト処理・エンジン」 and the eight credit notices `credit.*` for Kokoro-82M, misaki, PaddleSpeech, cutlet,
jpreprocess, naist-jdic, ONNX Runtime and ort) and `sources.error.speech`. **Drafts only: no reviewer run and no
person yet.** The reviewer run takes them together with the other natural-voice strings above. 「テキスト処理」 stands
for the speech front ends (text → sounds); 「エンジン」 follows `admin.speech.*`; naist-jdic's institute is written
奈良先端科学技術大学院大学. Dataset names, licences and links in `credit.kokoro` and `credit.onnxRuntime` stay
exactly as in English.

## Say it: the sound waves side by side (2026-12-08, #492)
17 keys (`study.speaking.slide.*`: the button under the pitch lines, the two tabs, the track labels, the slider's name
and value texts, Align and Play both, the announcement after Align), read by two native-Japanese teacher agents (R1,
R2, `claude -p --effort high`, no tools) with the view described (model on top, the learner's take below and
draggable, the existing 「お手本を再生」, 「自分の録音を再生」 and 「お手本と自分の録音の音の高さ」 beside it).
**Agent reviews only; no person has reviewed these strings.** Applied:
- Both: 「音の高さ」 for pitch, as the app already says (`pitch` 「音の高さの線」, `overlay` with 音の高さ); `open` with
  見比べる (pairs with 「発音して聞き比べ」); `align` 「自動で合わせる」 (plain 合わせる is lining up by hand, as in
  the hint); `playBoth` 「両方を同時に再生」; `later` 「お手本より{seconds}秒遅れて開始」, `earlier` 「…秒早く開始」,
  `even` 「お手本と同時に開始」 (遅い alone can mean speaking slowly; the three values end alike); `hint` as one way
  to the goal, two means (R1's 「自分の録音を左右にドラッグするか矢印キーで動かして、お手本に合わせてください。」).
- R1 taken: `open` 「音の波形を見比べる」 (R2 dropped 音の); `overlay` 「音の高さを重ねて表示」 (R2: 「音の高さ」, which
  loses the overlay); `aligned` 「最適な位置に合わせました：{position}」 (R2's 「いちばん合う位置に移動しました」 not
  taken; both avoid the repeated 合う/合わせる).
- R2 taken: `view` 「表示方法」 (R1: 「表示の切り替え」; both: 「表示」 alone is vague as a tab list's name).
- `group`, `waves`, `model`, `take`, `modelWave`, `position` OK from both, as drafted.

## Say it: two voice-message waves instead of the pitch chart (2026-12-09, #492 rework)
After the owner tried #519: the take and the model are now drawn as rounded bars (a messenger's voice message), one
labelled row each or both on one row, with Play buttons under them; the pitch lines became a switch. **Drafted with
the change; not reviewed yet (no agent or person).** Changed or new:
- `take` 「自分の録音」 → 「自分」 (the row label beside 「お手本」, as the old legend 「自分」).
- `overlay` 「音の高さを重ねて表示」 → 「重ねて表示」 (a switch: both waves on one row); `pitch` 「音の高さの線」 →
  「音の高さを表示」 (a switch, off by default).
- `playBoth` 「両方を同時に再生」 → 「両方同時に」, in a group labelled `play` 「再生」 with `playModel` 「お手本」 and
  `playTake` 「自分の録音」 (new; distinct from the round 「お手本を再生」 and 「自分の録音を再生」 above).
- New: `takeWave` 「自分の録音の波形」; `duration` and `durationLong` both 「{seconds}秒」; `needsClip`
  「波形を比べるには、録音されたお手本が必要です。ここで読み上げる音声は波形にできません。」; `unreadable`
  「この語の録音を読み込めなかったため、自分の波形だけを表示しています。」
- `advice.compare` / `advice.practiceCompare`: 「2本の線」 → 「2つの波形」.
- Removed: `slide.open`, `slide.view`, `slide.waves`, `lines.both`, `lines.yours`, `legend.model`, `legend.you`.

## Say it: the model's wave from a voice (2026-12-09, #519)
Without a recording the voice that reads the word out is now the model's wave too (the AI voice's clip, or the device
voice spoken into a file in the Android app), and its row label says which voice. **Drafted with the change; not
reviewed yet (no agent or person).** New:
- `slide.modelAi` 「お手本・AI音声」 (shorter than `common.audio.aiVoice` 「AIの読み上げ音声」: a row label beside the
  length, and in Overlay beside 「自分」 on one line); `slide.modelDevice` 「お手本・端末の音声」 (as
  `common.audio.deviceVoice`). The nakaguro joins the two as a compact label; a reviewer may prefer 「お手本（AI音声）」.
- `needsClip` unchanged: it now shows only for the browser's device voice, which still cannot be captured.

## Natural voice: Say it and the play buttons (2026-12-10, drafts, not yet reviewed)
3 keys, added with tasks E1 and E3 of `docs/superpowers/plans/2026-12-09-kokoro-speech-pack.md`. **Drafts only: no
reviewer run and no person yet.** The reviewer run takes them together with the other natural-voice strings above.
- `study.speaking.slide.modelNatural` 「お手本・自然な音声」: the row label beside `slide.modelAi` and `slide.modelDevice`,
  naming the voice as Settings → Audio does (`settings.audio.natural.title` without 「（サーバー）」). The plan had
  「お手本・音声モデル」; the owner's review focus asks that the label name the natural voice.
- `study.speaking.privacy.natural` 「お手本の自然な音声は、録音ではなくテキストから、あなたのサーバーで作られます。」: a
  second sentence of the privacy line, only while the model's wave is the natural voice.
- `common.audio.naturalVoice` 「自然な音声」 (task E3): the tooltip of a play button that speaks with the natural voice,
  beside `common.audio.aiVoice` 「AIの読み上げ音声」 and `common.audio.deviceVoice` 「端末の音声」.

## Pitch-accent credit worded as a credit (2026-12-08, #504)
1 key re-read (`study.aids.pitch.credit`, the small grey source credit under the pitch-accent lines on the entry page,
the card answer and the reader popup; English and German changed from "label: value" because they read as the accent's
value), read by two native-Japanese teacher agents (R1, R2, `claude -p --effort high`, no tools) with the places and
the app's other 「出典：…」 credits described. **Agent reviews only; no person has reviewed this string.** Applied:
- OK from both, kept unchanged: 「アクセント出典：{name}（{license}）」 (built like 画像出典; 出典 before the colon makes
  it read as a source, not as the accent; 全角括弧 as in the Wiktionary credit).

## Home: choosing a day in the streak panel (2026-12-08)
3 keys (`app.home.strip.label` changed: the 28 days are now a group of day buttons, no longer a link to Progress;
`app.home.minutesOn` new: the minutes of a chosen past day; `app.home.day.open` new: the accessible name of the chosen
day's date, a link to that week in 進捗), read by two native-Japanese teacher agents (R1, R2, `claude -p --effort
high`, no tools) with the panel described. **Agent reviews only; no person has reviewed these strings.** Applied:
- Both: `day.open` その週 instead of この週 (この週 sounds like 今週, the current week).
- `strip.label` 「過去{total}日間のうち#日学習」 and `minutesOn` 「{count}分学習」 (matches 「今日{count}分学習」): OK from both.
- Second round (the same day): the first round named the section 統計; its name is 進捗 (`nav.progress`). Two more
  reviewer runs (R1, R2) read 「{date}：その週の進捗を見る」: OK from both (進捗 is both the section and what it shows).

## Sources: Russian in the Starter words credit (2026-12-21, #724)
1 key changed (`sources.core.starterWords`: ロシア語 added to the languages with Starter words and to the teachers who
reviewed them), read by two native-Japanese reviewer agents (R1, R2, `claude -p --effort high`, no tools). **Agent
reviews only; no person has reviewed this string.** Applied:
- Both: 「中国語、日本語、ロシア語のそれぞれに、」 instead of 「…ロシア語それぞれ、」 (a particle after the list).
- Both, not taken in this change: 「選定…は…作られ」 (選定 is 行う) and 「人による確認はまだです」 (→ まだ行われていません):
  wording this change did not touch, kept for consistency with the other credits; both said it can wait for a separate
  pass.

## Cyrillic trainer: italic mode, phonetic layout, reading rules (2026-12-20, #711)
13 new keys in `scripts.*` (`mode.forms`, `mode.formsHint`, `run.prompt.forms`, `keyboard.cyrillicPhonetic`,
`run.layout`, `run.layout.standard`, `run.layout.phonetic`, `run.keyVaries`, `letter.about`, `letter.italic`,
`letter.phonetic`, `rules.title`, `rules.examples`), read by two reviewer agents (R1, R2, `claude -p --effort
high`, no tools) with the screens described and the existing strings of the trainer. **Agent reviews only; no person
has reviewed these strings.** Applied:
- Both: 斜体, not イタリック体 (the Word/Docs label; イタリック体 is too wide for a tab), in every key.
- Both: フォネティック, not 音声配列 (音声 reads as voice input): 「キーボードをロシア語（フォネティック）に切り替えてください。…」,
  option 「フォネティック（ЯВЕРТЫ）」, row 「フォネティック配列では」.
- Both: `formsHint` without 立てた形: 「斜体の文字を見て通常の字形を選ぶ」 (R2's 字形; R1 had 形).
- `run.prompt.forms`: R1's 「これはどの文字の斜体ですか？」 (the letter is the subject, as 「これは何の音ですか？」).
- `run.keyVaries`: R2's 「この文字のキーは、フォネティック配列の種類によって異なります。お使いのキーボードで確認してください。」.
- `run.layout`: R1's キー配列 (a layout is chosen, not a device); R2 had キーボード OK.
- `letter.italic`: R1's 「斜体と手書きの形」.
- OK from both: 標準（ЙЦУКЕН）, この文字について, 読み方のルール, 例. The glossary gained the four terms.

## Cyrillic trainer: handwritten letters in the Italic mode (2026-12-20, #711, #713)
`scripts.run.prompt.formsHand` (new) and `scripts.mode.formsHint` (changed), read by two reviewer agents (R1, R2,
`claude -p --effort high`, no tools). **Agent reviews only.** Applied, from both: 筆記体 (the name Japanese
textbooks give Russian school cursive; 手書き does not name a letter style): 「これはどの文字の筆記体ですか？」, parallel
to 「これはどの文字の斜体ですか？」; the hint R2's 「斜体か筆記体の文字を見て通常の字形を選ぶ」 (か: each letter is in one
style). Not applied: R1's tab label 「斜体・筆記体」 (the tab stays short; the hint says the rest).

## Portuguese word page and cards (2026-12-22, #745)
21 new keys (`settings.ipaCards.*`, `entry.word.variety.*`, `entry.word.spelling.*`, `entry.word.forms.*`,
`entry.word.uniform`, `entry.inflection.showPerson`/`hidePerson`, `flashcards.card.slip.*`), read by two reviewer
agents (R1, R2, `claude -p --effort high`, no tools) with the screens described. **Agent reviews only.** Applied, from
both:
- `settings.ipaCards.back` 「答えと一緒に表示」; `settings.ipaCards.note` 「IPA（国際音声記号）は単語の発音を表します。単語ページと
  ポップアップには常に表示されます。」.
- `entry.word.variety.pre1990` 「1990年正書法協定前の綴り」 and `flashcards.card.slip.older` 「1990年の正書法協定より前の綴りです。」 (the
  year alone reads as a date; English and German now name the agreement too).
- `entry.inflection.showPerson` 「{pronoun}を表示（古語・一部地域）」 (says why the person is folded).
- `flashcards.card.slip.marks` 「アクセント記号などに注意。」.
- 綴り kept (the catalogue's term, 6 strings). Not applied: R1's 「ポルトガル：…」 for `spelling.inPortugal` (R2 OK; 「ポルトガルでは：…」 says
  where the spelling is used, beside 「現在の綴り：…」 and 「通常の綴り：…」; kept).

## Portuguese grammar drills (2026-12-22, #746)
20 new keys (`practice.genders.askArticle`/`descriptionPt`, `practice.plurals.*`, `practice.verbForms.*`,
`activity.source.drill.plurals.*`/`verbForms.*`, `sources.credit.ptGrammarDrills`), read by two reviewer agents (A,
B). **Agent reviews only; no person has reviewed these strings.** Applied:
- `practice.genders.askArticle` 「この名詞の冠詞は？」 (both; as `practice.articles.ask`).
- `practice.genders.descriptionPt` 「学習中のポルトガル語の名詞の性を、oかaで答えます。」 (B: the Russian description's pattern).
- `practice.verbForms.description` 「学習中のポルトガル語の動詞について、現在・完全過去・不完全過去の、eu・tu・ele・nós・elesに合う活用形を選びます。」 (both found 「動詞の現在…で」 broken; B's wording).
- `sources.credit.ptGrammarDrills`: 人称代名詞 for 人称 (both), 欧州ポルトガル語 as `settings.audio.voiceBrazilianOnly` (A).
- Not applied: A's 学習している for 学習中: every practice description says 学習中の; a change belongs to all of them (follow-up).
- OK from both: 現在・完全過去・不完全過去 with the Portuguese in brackets, the titles, labels and counts.
