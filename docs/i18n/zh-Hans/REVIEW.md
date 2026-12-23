# Review record: Simplified Chinese interface catalogue (zh-Hans, #146)

## Theme decks (2026-12-21, #726)
4 new keys (`flashcards.title.themeDeck`, `flashcards.theme.loadFailed`, `packs.type.decks`, `packs.uninstall.decks`),
translated by the builder from the English with the catalogue's existing names (Ready-made decks, the starter-deck and
uninstall strings). Read by one native-Chinese reviewer agent (a localiser; `claude -p --effort high`, no tools). **Agent review only; no
person has reviewed these strings.** Applied: `packs.uninstall.decks` 「它的牌组…」, 「已复制出的副本」, 「卡片也会保留」; the other
three OK.

## Topic labels credit names European Portuguese (2026-12-22, #747)
1 changed key (`sources.core.topicLabels`): the teachers' languages now 「中文、日语、俄语和欧洲葡萄牙语」, the sources
「CC-CEDICT、JMdict、OpenRussian 和英文 Wiktionary」. Read by one native-Chinese reviewer agent (a localiser; `claude -p
--effort high`, no tools) with the English before and after. **Agent review only; no person has reviewed this string.**
OK. Applied for consistency: 「英文 Wiktionary」, as the app writes Wiktionary elsewhere.

## Topic labels credit names Russian (2026-12-21, #723)
1 changed key (`sources.core.topicLabels`): the teachers' languages now 「中文、日语和俄语」, the dictionaries
「CC-CEDICT、JMdict 和 OpenRussian」. Read by one native-Mandarin reviewer agent (a localiser; `claude -p --effort high`,
no tools) with the English before and after. **Agent review only; no person has reviewed this string.** OK as drafted.

## Chip for a slur (2026-12-21, #789)
1 key: `entry.senses.mark.slur` „歧视用语“ (the chip of a meaning that insults a group: an ethnic, religious or homophobic
slur, beside the vulgar and derogatory chips), drafted by the builder (an agent) after the reviewed German
„diskriminierend“ and Japanese 「差別語」. **Not reviewed yet** (the run's reviews were for German and Japanese); a
review of this language should read it.

## The Android app's own update (#731, 2026-12-20)
The 25 strings `banners.appUpdate.*` and `pwa.appUpdate.*` were drafted by the builder (an agent) following this
glossary and the existing `pwa.update.*` and `pwa.dictionaries.*` wording. **Not reviewed yet** (the run's reviews were
for German and Japanese); a review of this language should read them.

## First catalogue (2026-12-16, v0.14)

**Agent translation and agent reviews only; no person has reviewed these strings.** The owner asked for the language
knowing that nobody who reads Chinese is available to review it; a native reader's pass is still wanted (#146).

- **Draft.** The 8,451 web strings were drafted in 15 chunks of about 560 keys by translator agents
  (`general-purpose` subagents, no person), each with the English, the translator notes, the glossary
  ([GLOSSARY.md](GLOSSARY.md)) and the app's source for context. Each chunk passed the catalogue's parity check
  (arguments, tags, Chinese's single plural category `other`) and a scan for Traditional characters and half-width
  punctuation after Chinese before it was accepted.
- **Terms settled across chunks.** The drafts disagreed on a few recurring terms; the decisions are the glossary's
  section "Settled after the first draft" (纠错 for dictionary corrections, 密码短语, 督促 for friends' nudges,
  管理员 for moderators, 音高重音, 许可协议, 服务器密钥 / 机密 / API 密钥, 闲置账户).
- **First review.** Every chunk was read again by a second agent acting as a native mainland teacher of Chinese and
  Japanese who localises software, at the bar of a first review (meaning, natural Chinese, glossary, Traditional or
  Japanese-only forms, labels quoted in hints matching the real control). 341 strings changed, applied by script only
  where the reviewed text was still current. Recurring fixes: the settled terms above, 许可证 → 许可协议,
  到期 → 待复习 / 下次复习, 排程 (Taiwan usage) → 复习计划, quoted settings paths named as on screen, 已不再安装 →
  已被卸载, two report reasons that had been swapped (`safety.reason.other`, `safety.reason.personalInfo`).
- **Coordinator decisions after the review.** `admin.section.inactivity` 闲置账户 (as the page); the OIDC field stays
  “Issuer URL” in `apiError.providerDiscoveryFailed`; `widgets.summary.description` says 熟词 (as the stats);
  `admin.aiServer.budget.field` “{what}（每月）” (reads with “token 数”); the card state In review is 复习 (Anki
  zh-CN), not 复习中 (being reviewed now).
- **Kept on purpose.** `courses.choose.script.traditional` and `settings.script.traditional` show 繁體字 in Traditional
  characters (study text naming the script). The default deck “General” is 通用.
- **Mails and Android.** `server/internal/mail/messages/zh-Hans.json` and
  `apps/android/android/app/src/main/res/values-b+zh+Hans/strings.xml` were written with the web catalogue's terms
  (登录验证码, 两步验证码, 通行密钥, 访问令牌, 异地备份, “设置”>“服务器管理”, 待复习, 连续学习); the Android first-run screen
  takes its strings from the web catalogue.
- **PR review round 1.** The level deck is 分级牌组 everywhere (`groups.defaults.decks.*` had 级别牌组); the sign-in
  provider's groups are 用户组 (`admin.signin.field.groupsClaim*`, `admin.signin.rules.adminWarning`, `.none`,
  `admin.signups.providerAdmin`), so they read apart from qinqin's own 小组 on the same screen.
- **PR review round 2.** Level sessions are 级别学习 (`courses.graduation.levels.title`); the packs screen is quoted as
  “词典与数据包” (`study.order.noPack`, `scripts.mode.writeMissing`).
- **PR review round 3.** The app's top bar is 顶栏 in every "choose a workspace in the header" line (was 页眉, 页头 or
  顶部); the Flashcards area in the stats is 记忆卡片; credits on the Sources page are 署名 throughout; a mnemonic is 助记
  (`community.shared.mnemonics`).
- **PR review round 4.** Settings paths in hints name the screens as they are (服务器管理, 词典与数据包, 隐私与屏蔽,
  外观与布局) and all use →; the sample drill's wrong answer is 还不对。
- **PR review round 5.** "Words" is 词语 everywhere (the flashcards area had 单词); the server AI permission is quoted
  as its label “使用服务器的 AI”; credits are 署名 in the packs list too; Sign out everywhere is 在所有设备上退出登录 in
  the admin user page as in Settings.
- **PR review round 6.** The free libraries are 书库 / 免费书库 everywhere (资料库 is the learner's own library);
  `weekly.term.mature` 新达到熟练的词语.
- **PR review round 7.** Four speaking privacy lines whose English changed on develop (#430) while the catalogue was
  drafted now say the recording leaves the device when you check whether it was understood; the dictation's free
  replays are 不计提示的重听 (免费 read as "free of charge"). A sweep of every English value changed since the draft's
  base found no other.
- **PR review round 8.** The offline cache's device-language pick reads a Chinese phone by script (`deviceLanguage`
  in `lib/pwa/sw/shellLanguages.ts`, as the page's negotiation), so a zh-CN device keeps zh-Hans offline. Wording: 能否被听懂
  (the take is understood, not the learner understanding); the MFA reset line is a future 将关闭; "mark a level as
  known" marks the level's words; group admins see activity 只能以数字形式; a dictionary correction's status is 已批准.
- **PR review round 9.** No code findings. The last settings paths written with > use → (the add-on token hint and
  two mails); the About screen is quoted as “关于与许可”.
- **PR review round 10.** No code findings. Server totals is 服务器统计 everywhere (the section said 服务器总览); the
  S3 secret is 秘密访问密钥 in its error too; 音频数据包; suspended cards 不会出现在复习中.
