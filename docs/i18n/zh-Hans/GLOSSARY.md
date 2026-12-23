# Simplified Chinese glossary (qinqin, zh-Hans)

Mainland conventions, Simplified characters only (never a Traditional form). Address the learner as 你 (never 您, the
mails included); in many strings the pronoun is simply
left out (保存设置, not 保存你的设置). Sentences end in 。; labels, buttons, tabs and headings are short verb or noun
phrases without a full stop (保存, 添加卡片, 学习计划).

FSRS, Anki, PWA, qinqin, XP, HSK, JLPT, TOCFL, OCR, CSV, URL, API, SMTP, OIDC, dictionary, pack, font and licence
names stay as they are.

## Typography

- Full-width punctuation in Chinese text: ，。、：；？！（）. Quotes “…”; a book, video or text title in 《…》;
  a feature, button or setting name quoted in running text in “…” (点击“保存”).
- A half-width space between Chinese and Latin letters, digits or an `{argument}` that holds Latin/digits:
  `{count} 张卡片`, `HSK 3 级`, `已用 {used} / {total}`. No space next to full-width punctuation (`（{count}）`,
  `“{name}”`), and none between a number and % or a unit symbol written in Latin (`80%`, `10 MB` keeps its space).
- An argument that is itself Chinese text (a name, a word) gets no space: `{word}的读音`, but `{name} 已加入小组`
  is fine either way: prefer no space after `{name}`/`{title}` arguments that hold words, a space before/after
  number arguments.
- Ellipsis: status lines end in a single `…` as in the English (加载中…, 保存中…). In prose use `……` only when the
  English trails off.
- List separator `、`; "{label}: {value}" = `{label}：{value}`; the ` · ` separator of stats rows stays ` · `.
- Settings paths in running text: “设置” > “账户” (follow the English: "Settings, Account" = “设置”中的“账户”;
  "Settings → AI" = “设置 → AI”).

## General rules

- "Could not X." → 无法X。 ("Could not save." = 无法保存。); "Try again." → 请重试。; Retry (button) → 重试.
- "Loading…" → 加载中…; "Saving…" → 保存中…; "Saved." → 已保存。; "Sending…" → 发送中…; "Checking…" → 检查中….
- "That did not work." → 操作失败。
- "Tap/click" in prose → 点按 (on phones) / 点击 (generic: prefer 点击); "type" (keyboard) → 输入.
- "Not now" → 以后再说; Cancel → 取消; Close → 关闭; Back → 返回; Next → 下一步 / 下一个; Done → 完成; OK → 确定.
- Delete → 删除; Remove (from a list) → 移除; Clear → 清除; Edit → 编辑; Rename → 重命名.
- Turn on / off (switch) → 开启 / 关闭; On / Off (state) → 开 / 关; enabled / disabled → 已启用 / 已停用.
- Plurals: Chinese has one category (`other`). Write `{count, plural, other {# 张卡片}}`; keep the `#`.
- Counters (measure words) with counts: 张 cards, 个 words/workspaces/decks/items, 本 books, 篇 texts/journal
  entries/articles, 条 notes/messages/comments/rules/records, 次 reviews/times/attempts, 天 days, 道 questions,
  个字 / 个汉字 characters, 位 people in polite contexts, 人 in counts (“3 人”), 项 settings/checks/findings, 段
  passages/paragraphs, 句 sentences, 课 lessons, 章 chapters.
- Dates arrive formatted: “{date}创建”, “于 {when}学习” → prefer “{when}学习” / “创建于 {date}”.
- Do not translate example words or sentences from the study language; translate only the interface.

## Study and cards

| English | Chinese | Note |
|---|---|---|
| deck | 牌组 | as Anki's Chinese UI |
| card / flashcard | 卡片 / 记忆卡片 | 记忆卡片 only where the English stresses flashcard |
| note (Anki note) | 笔记 | Anki zh-CN; a user's own note on an entry = 备注 |
| review (flashcards, noun/verb) | 复习 | |
| review (journal: the AI's feedback on an entry) | 批改 / 已批改 | never 复习 |
| correction (one fix inside an entry) | 修改 | the group/journal correction feature: 订正 for the learner's fix of a mistake; a teacher's correction = 批改 |
| due | 待复习 (count label: 待复习) | “待复习的卡片”; "Due only" = 仅待复习 |
| overdue | 已逾期 | |
| new / learning / young / mature | 新卡片 / 学习中 / 未熟练 / 已熟练 | short state labels: 新 / 学习中 / 未熟练 / 已熟练 |
| Mastered (fifth study stage) | 精通 | above 已熟练 |
| lapse | 遗忘 (count: 遗忘 3 次) | Anki zh-CN “遗忘次数” |
| leech | 难记卡片 | the stored tag value stays English: 标签“leech” |
| Again / Hard / Good / Easy | 重来 / 困难 / 良好 / 简单 | exactly Anki's Chinese buttons |
| grade (verb) | 评分 | |
| suspend / unsuspend / suspended | 暂停 / 取消暂停 / 已暂停 | Anki zh-CN |
| bury / buried until tomorrow | 搁置 / 搁置到明天 | Anki zh-CN |
| streak / day streak | 连续学习 / 连续 {n} 天 | label: 连续天数 |
| goal / daily goal | 目标 / 每日目标 | |
| EXP / XP | XP | stays |
| level (XP / game) | 等级 | “等级 {n}” |
| level (HSK, JLPT, course, level list) | 级 / 级别 | “HSK 3 级”, JLPT “N5”; level list = 分级词表 |
| level check | 水平自测 | |
| placement test / find your place | 分级测试 / 确定起点 | |
| workspace | 工作区 | |
| study language | 学习语言 | never 正在学的语言 |
| interface language | 界面语言 | |
| study session | 学习 (short label) / 本轮学习 (in prose) | "Start session" = 开始学习; "this session" = 本轮学习; sign-in session = 登录会话 |
| reader (feature) | 阅读器 | generic reading = 阅读 |
| look up / lookup / lookup history | 查词 / 查词 / 查词记录 | search = 搜索 |
| popup | 弹窗 | |
| entry (dictionary) | 词条 | |
| entry (journal) | 日记 (一篇日记) | |
| headword | 词头 | |
| reading (of a word) | 读音 | Japanese: 读音 (音读 / 训读) |
| gloss / meaning / sense | 释义 / 意思 / 义项 | |
| example sentence | 例句 | own sentence = 自己的例句 |
| cloze | 填空 | 填空卡片 |
| reverse card | 反向卡片 | |
| listening | 听力 | 听力卡片 |
| dictation | 听写 | 听写卡片; the learner types: 输入 |
| speaking | 口语 | 口语卡片; model pronunciation = 示范发音; Say it (shadowing) = 跟读; Record again = 重新录音 |
| Writing card | 手写卡片 | never 听写 |
| Word Salad / Build the sentence | 连词成句 | the Chinese school exercise; card kind label also 连词成句 |
| Read the sentence (card) | 读句子 / 读句卡片 | |
| tone / tone sandhi / tone pair / neutral tone | 声调 / 变调 / 声调组合 / 轻声 | tones 1–4 = 第一声–第四声 |
| homophones / Sounds the same | 同音词 | |
| written form (hint) | 写法 | |
| hint | 提示 | |
| Check (answer button) | 检查 | |
| Correct! / Not quite. | 正确！ / 不对。 | "The answer is X" = 正确答案是X |
| I had it / Not yet (self-grade) | 我答对了 / 还没有 | not 良好/重来 |
| drill | 专项练习 | |
| practice (area / verb) | 练习 | |
| review ahead / cram | 提前复习 / 突击练习 | |
| focus session / weakest | 弱项练习 / 最薄弱的 | |
| course / unit / lesson / section / exam | 课程 / 单元 / 课 / 部分 / 测验 | unit test = 单元测验; section exam = 阶段测验 |
| mistake notebook | 错题本 | |
| graded reader | 分级读物 | |
| journal | 日记 | explanation language = 讲解语言 |
| follow-up question | 追问 | |
| conversation / partner (AI) | 对话 / 对话伙伴 | |
| study buddy (mascot) | 学习伙伴 | |
| stroke order / strokes / radical | 笔顺 / 笔画 / 部首 | "# strokes" = # 画 |
| writing pad | 手写板 | Clear / Undo stroke = 清除 / 撤销一笔 |
| handwriting lookup | 手写查字 | |
| measure word (Chinese) / counter (Japanese) | 量词 / 助数词 | |
| conjugation | 活用 | Japanese verb forms use the Chinese textbook names: 辞书形、て形、ます形、使役形、被动形、可能形、意志形、ば形、たら形 |
| look-alike characters | 形近字 | |
| character origin | 字源 | 六书: 象形 / 指事 / 会意 / 形声 / 假借 / 转注; component roles 形旁 / 声旁 / 部件 |
| historical forms (oracle bone, bronze, seal, clerical script; #312) | 历代字形: 甲骨文 / 金文 / 小篆 / 隶书 | not 古文字字形: 古文字 stops before 隶书; Wikimedia Commons stays in Latin |
| simplified / traditional (script switch) | 简体 / 繁体 | script = 字体 (switch label 简繁) |
| romanisation / hide romanisation | 拼音或罗马字 / 隐藏拼音或罗马字 | bopomofo = 注音符号; pinyin = 拼音; romaji = 罗马字 |
| furigana / ruby | 假名注音 / 注音 | |
| known word / mark as known | 熟词 / 标记为熟词 | "I know this" = 我认识 |
| mastery map / character map | 掌握图 | |
| heatmap / stats / activity | 热力图 / 统计 / 活动 | |
| milestone | 里程碑 | |
| study plan / exam target | 学习计划 / 考试目标 | On track / Ahead / Behind = 进度正常 / 超前 / 落后 |
| vacation / on vacation | 休假 / 休假中 | |
| widget | 小组件 | |
| data pack / pack | 数据包 | |
| dictionary / frequency list | 词典 / 词频表 | |
| sources / credits / attribution | 来源 / 署名 / 署名 | the Sources page's credits column and every credits line say 署名 |
| the header (the app's top bar, where the workspace is chosen) | 顶栏 | never 页眉 (a document's page header) or 页头; 顶部 only for "at the top" |
| Flashcards (the feature / area) | 记忆卡片 | 卡片 is a single card |
| card browser / tag / filter | 卡片浏览器 / 标签 / 筛选 | saved filter = 已保存的筛选 |
| interval / stability / difficulty / recall | 间隔 / 稳定性 / 难度 / 记忆保持率 | |
| optimise (FSRS) / parameters | 优化 / 参数 | |
| schedule (due dates) | 复习计划 | reset the schedule = 重置复习计划 |
| export / import | 导出 / 导入 | Anki package (.apkg) = Anki 卡包（.apkg） |
| daily limits | 每日上限 | new cards per day = 每日新卡片数 |
| topic labels | 话题标签 | |
| scripts (feature: kana, hangul, bopomofo) | 文字 | chart = 字表; modes Recognise / Recall / Read / Type / Write = 认读 / 回想 / 朗读 / 输入 / 书写 |
| translation exercise | 翻译练习 | model translations = 参考译文 |
| vertical / horizontal text | 竖排 / 横排 | writing direction = 文字方向 |
| reading ruler | 阅读标尺 | |
| highlight / bookmark | 高亮 / 书签 | |
| book titles in messages | 《{title}》 | |

## Accounts, admin and the server

| English | Chinese | Note |
|---|---|---|
| sign in / sign out / sign up | 登录 / 退出登录 / 注册 | |
| account / profile / profile picture | 账户 / 个人资料 / 头像 | |
| password / passkey | 密码 / 通行密钥 | |
| two-step sign-in | 两步验证 | recovery code = 恢复码; authenticator app = 身份验证器应用; the code = 验证码 |
| administrator / server admin / group admin | 管理员 / 服务器管理员 / 小组管理员 | |
| group / class / member | 小组 / 班级 / 成员 | |
| disabled account (suspend/unsuspend a user) | 停用 / 启用 | user status label 已停用 |
| invite / invite link | 邀请 / 邀请链接 | |
| report (abuse) / block | 举报 / 屏蔽 | |
| access token / API key | 访问令牌 / API 密钥 | |
| AI provider / AI key | AI 服务商 / AI 密钥 | |
| backup / restore | 备份 / 恢复 | |
| offline / sync / device | 离线 / 同步 / 设备 | |
| settings / appearance / theme / accent colour | 设置 / 外观 / 主题 / 强调色 | |
| browser add-on | 浏览器扩展 | |
| health checks / storage | 健康检查 / 存储 | |
| update / migration | 更新 / 数据库迁移 | |
| instance / your server | 实例 / 你的服务器 | |
| upload / download | 上传 / 下载 | |
| user | 用户 | |
| reminders / quiet hours / web push | 提醒 / 免打扰时段 / 网页推送 | |
| home page | 主页 | |
| library (the learner's own texts) / the free libraries (Gutenberg, Aozora…) | 资料库 / 书库 (免费书库) | |
| study event / study history | 学习记录 / 学习历史 | |

Rows added while translating go into the sections above or a new section, with the decision in the Note.

## Settled after the first draft (chunks disagreed)

| English | Chinese | Note |
|---|---|---|
| dictionary correction (a learner's suggested fix to an entry, #333) | 纠错 / 纠错建议 | the admin queue tab too; journal 修改 / 批改 and shared-journal 修改建议 stay |
| passphrase (backup) | 密码短语 | kept apart from 密码 |
| nudge (friends) / cheer | 督促 / 加油 | 提醒 is the reminders feature; section 好友督促 |
| moderator / moderation | 管理员 / 内容审核 | the server admins moderate; never 版主 |
| pitch accent (Japanese) | 音高重音 (short: 重音) | kinds 头高型 / 平板型 / 中高型 / 尾高型; mora = 拍; 声调 stays Chinese tones |
| level deck / level pack | 分级牌组 / 分级数据包 | |
| licence | 许可协议 | Sources page and deck sharing alike |
| QINQIN_SECRET ("the server's secret") / a stored secret / API key | 服务器密钥 / 机密 / API 密钥 | |
| off-site backup | 异地备份 | |
| natural voice | 自然语音 | |
| word tiles | 词块 | |
| level scheme | 分级体系 | |
| level session | 级别学习 | |
| forecast | 复习预测 (Progress tab: 预测) | |
| quota | 配额 | |
| terms of use / privacy policy | 使用条款 / 隐私政策 | |
| lemmatizer rules | 词形还原规则 | |

## Decided while drafting (one row per chunk decision)

| English | Chinese | Note |
|---|---|---|
| "{amount} of {target}" progress | {amount} / {target} | |
| AI voice / device voice / natural voice | AI 语音 / 设备语音 / 自然语音 | |
| Always / Never (romanisation display) | 始终 / 从不 | |
| Available to install (packs) | 可安装 | also quoted in packs.list.filesMissing and packs.uninstall.speech |
| Block / Unblock / Blocked people | 屏蔽 / 解除屏蔽 / 已屏蔽的人 | |
| Bopomofo initials / medials / finals | 声母 / 介音 / 韵母 | |
| Cheer (friend nudge) | 加油 | Cheered = 已加油 |
| Due (column, filter or sort by due date) | 下次复习 | the date; 待复习 stays for the state/tab/count |
| General (the default deck) | 通用 | deck name; in running text “通用” |
| Hangul / Cyrillic (script names) | 韩文字母 / 西里尔字母 | |
| Hangul initial / vowel / final (batchim) / tense | 初声 / 元音 / 收音 / 紧音 | |
| Hanzi font Kai / Sans / Serif | 楷体 / 黑体 / 宋体 | |
| How strict: Easy / Normal / Strict | 严格程度：宽松 / 普通 / 严格 | |
| Imprint (legal page) | 运营者信息 | |
| Installed for: Only you / A group / Everyone | 仅自己 / 一个小组 / 所有人 | |
| Kanjidic grade / jinmeiyō | {n} 年级 / 人名用汉字 | secondary (grade 8) = 中学（8） |
| Keys: (key line under a card) | 按键： | Space = 空格; Enter, Esc, Backspace, Alt+P kept |
| Kun / On (reading labels) | 训 / 音 | full forms 训读 / 音读 |
| Last seen | 上次活动 | |
| Leaving locked / lock leaving | 已锁定退出 / 锁定退出 | |
| Margin (journal review column) | 批注栏 | |
| Moderation (admin section) | 内容审核 | |
| Not today (bury) | 今天不再显示 | sub line 搁置到明天 |
| Project Gutenberg / Aozora Bunko | 古登堡计划 / 青空文库 | Latin names kept for Gutenberg on first mention |
| Read the sentence card | 读句卡片 | short form of 读句子 / 读句卡片 |
| Read with (photo OCR) / Read with AI / Read offline | 识别方式 / 用 AI 识别 / 离线识别 | transcription = 转写 |
| Reading aids / Visual aids / Easier reading | 阅读辅助 / 视觉辅助 / 易读设置 | 阅读辅助 matches earlier chunks |
| Sans / Serif / Kai (reader font) | 黑体 / 宋体 / 楷体 | |
| Simplified form (character origin) | 简化字 | |
| Starter deck / level deck | 入门牌组 / 分级牌组 | |
| Starter mode / Starter words | 入门模式 / 入门词 | follows earlier chunks |
| Terms of use / Privacy policy | 使用条款 / 隐私政策 | |
| active (day, weekly stats) | 有学习 / 学习天数 | not 活跃 |
| active provider / Make active | 当前服务商 / 设为当前 | |
| activity points (heatmap) | 分 | “# 分”, “过去 {weeks} 周共 # 分”; legend Less / More = 少 / 多 |
| agents acting as teachers (sources) | 扮演教师的智能体 | "not yet by a person" = 尚未经过人工审阅 |
| announcement / banner | 公告 / 横幅 | Info / Important severity = 普通 / 重要 |
| applaud / clap (reaction) | 鼓掌 | |
| approve / approval queue (admin) | 批准 / 审核队列 | "waiting for approval" = 等待审核 |
| assignment (group) | 作业 | |
| assignment / assign (class) | 作业 / 布置 | “我的作业”, “布置新作业”, Assigned. = 已布置。 |
| audience (profile part) | 谁能看到 | Everyone / Only me = 所有人 / 仅自己 |
| audit log / log | 审计日志 / 日志 | |
| backup target | 备份目标 | S3 / WebDAV / directory destination |
| bottom bar / side menu (phone nav) | 底栏 / 侧边菜单 | section = 板块; More = “更多” |
| box (drawn on photo) | 框 / 选框 | “画框” |
| branding / logo | 品牌设置 / 标志 | |
| browser add-on (lookup add-on) | 扩展 / 查词扩展 | short form of glossary 浏览器扩展 |
| bucket / endpoint / region (S3) | 存储桶 / 端点 / 区域 | |
| budget (AI) | 预算 | |
| bundled packs | 内置数据包 | |
| calls (AI budget) | 调用次数 | |
| catch-up lesson | 补习 | |
| challenge (group) | 挑战 | make a challenge = 发起挑战; your part = 我的目标 / 我的进度 |
| claim / scope / issuer / Client secret / Client ID (OIDC) | claim / scope / issuer / Client secret / Client ID | OIDC technical terms left in English, as on the provider's console; the provider's groups = 用户组 (never 小组, which is qinqin's Groups) |
| comment / rating / star | 评论 / 评分 / 星 | |
| contrast: dark / light scheme | 深色 / 浅色 | |
| conversation partner (journal talk) | 对话伙伴 | open conversations = 进行中的对话 |
| copy (my copy of a shared deck) | 副本 | |
| corners Sharp / Soft / Round | 直角 / 小圆角 / 大圆角 | |
| correction (shared journal, by a friend) | 修改建议 | Accept / Dismiss / Open = 采纳 / 忽略 / 待处理 |
| correction guidance (journal settings) | 批改要求 | |
| counter readings (drill) | 助数词读音 | |
| credentials | 凭据 | |
| dashboard (admin) | 仪表盘 | |
| data volume / image / container | 数据卷 / 镜像 / 容器 | Docker terms |
| declaration (known words) | 标记记录 | "Mark as known" = 标记为熟词 |
| declaration (marking a level range as known) | 标记 | "Declaration undone." = 已撤销标记。 |
| download package | 下载包 | distinct from 数据包 (pack) |
| dry run (inactivity preview) | 预览 | |
| email codes (2FA) | 邮件验证码 | |
| emailed code | 邮件验证码 | |
| endpoint (shared AI) | 端点 | |
| exempt / exemption | 豁免 | "Except ..." checkboxes = 排除… |
| face colour | 头像颜色 | |
| find by parts / draw a character | 部件查字 / 手写查字 | candidate character = 候选字 |
| fitting / held out (optimise) | 拟合 / 留作检验 | |
| flower stages (heatmap) | 发芽 / 花苞 / 绽放中 / 盛开 / 休眠 | |
| focus session (#76) | 弱项练习 | card-face tag 弱项; weakest characters = 最薄弱的汉字 |
| forecast (Progress tab) | 预测 | Busiest / Average = 最多 / 平均; Key (chart legend) = 图例 |
| friend / friend request | 好友 / 好友请求 | Ask (button) = 邀请; Withdraw = 撤回; Decline = 拒绝 |
| grammar point / pattern / topic | 语法点 / 句型 / 话题 | grammar tags: 授受, 尊敬语, 自谦语, 样态, 判断词 |
| highlight note (reader) | 笔记 | reader highlights “高亮和笔记”; glossary 备注 kept for notes on dictionary entries |
| host agent | 主机代理 | |
| ideas (journal prompts) | 灵感 | Get ideas = 获取灵感 |
| inactive account policy / unused account | 闲置账户策略 / 长期未使用的账户 | |
| kana combo / dakuten / handakuten | 拗音 / 浊音 / 半浊音 | |
| legal pages / terms of use | 法律页面 / 使用条款 | |
| lemmatizer | 词形还原 | |
| lesson status Open / Locked | 可学习 / 未解锁 | |
| level check (settings) | 水平自测 | "Start/Stop the check" = 开始自测 / 停止自测 |
| level scheme (HSK 3.0, JLPT...) | 分级体系 | level list stays 分级词表 |
| linked account / link / unlink | 关联账户 / 关联 / 取消关联 | sign-in service = 登录服务 |
| local network (Android) | 本地网络 | Android's 权限 → 附近的设备 |
| log loss (FSRS optimise) | 对数损失 | RMSE stays |
| main goal / goal streak | 主要目标 / 目标连续达成 | |
| maintenance / maintenance mode | 维护 / 维护模式 | |
| manifest | 清单 | |
| mastered (deck progress) | 已掌握 | ja 定着; not the stage 精通 |
| member (vs server admin role) | 普通成员 | |
| milestones feed / Feed tab | 里程碑 / 动态 | Activity feed permission = 活动动态 |
| mnemonic | 助记 | upvote = 点赞 |
| mode Light / Dark / System | 浅色 / 深色 / 跟随系统 | |
| model (pronunciation, Say it) | 示范 / 示范发音 | row label 示范; take = 你的录音 |
| model translations | 参考译文 | as glossary |
| moderation Dismiss / Hide / Show again / Warn | 忽略 / 隐藏 / 重新显示 / 警告 | resolution chips 已忽略 / 已隐藏 / 已重新显示 / 已警告 |
| natural voice / clip / clip cache | 自然语音 / 音频片段 / 音频缓存 | |
| natural voice Female / Male | 女声 / 男声 | |
| new words (graded reader) | 生词 | |
| offline reading (OCR) | 离线识别 | |
| orphaned files | 孤立文件 | |
| outbox card change | 处卡片更改 | “# 处卡片更改” |
| package (download package of a pack) | 下载包 | follows terms-02 |
| part / sound / meaning (component roles) | 部件 / 声旁 / 形旁 | |
| percent known (Read next) | 熟词率 / 熟词 {percent} | |
| photo lookup / read (OCR) a photo | 拍照查词 / 识别 | engine choice “识别方式”: 你的 AI / 本服务器 |
| plan a break / on a break | 安排休假 / 休假中 | follows glossary vacation |
| polite / plain (Japanese forms) | 敬体 / 简体 | e.g. 简体否定（〜ない）, 敬体过去 |
| position in lookups (dictionary order) | 查词顺序 | Earlier / Later = 提前 / 推后; “第 {n} 位” |
| practice only (grade note) | 仅练习 | "not counted" = 不计入 |
| public client | 公共客户端 | OAuth term |
| quota (storage / provider) | 配额 | |
| read aloud / shadowing | 朗读 / 跟读 | |
| replay (dictation) | 重听 | |
| report tabs Open / Closed | 待处理 / 已关闭 | |
| restore test | 恢复测试 | |
| reverse proxy / key exchange / post-quantum | 反向代理 / 密钥交换 / 后量子 | |
| revoke (token) / read only / read and write | 撤销 / 只读 / 读写 | |
| role (in a group) | 身份 | |
| second subtitle / A–B loop | 第二字幕 / A–B 循环 | |
| seed (pack seed) | 种子数据 | |
| sentence parts (diagram roles) | 句子成分 | 主语 / 谓语 / 宾语 / 状语 / 补语 / 修饰语 / 话题 / 助词 / 助动词 / 关联词 |
| share / stop sharing / shared deck | 分享 / 停止分享 / 共享牌组 | |
| shared goal | 共同目标 | |
| shared total (challenge) | 共同总目标 | |
| sign-in provider / sign-in service | 登录服务商 / 登录服务 | section name 登录服务商; in sentences 登录服务 |
| sign-in service (OIDC) | 登录服务 | issuer URL = 颁发者 URL |
| sign-up (pending request) | 注册申请 | “待审批的注册申请”; registration mode “With approval” = 需审批 |
| sound wave / pitch / overlay / align | 声波 / 音高 / 叠加 / 对齐 | |
| stack (compose) | stack | Portainer term kept |
| starter deck / Starter words / Starter mode | 入门牌组 / 入门词 / 入门模式 | "Top {size}" = 高频前 {size} 词 |
| structured mode / JSON schema | 结构化模式 / JSON schema | JSON mode = JSON 模式; Prompted JSON = 提示词 JSON |
| subtitle line (video) | 句 / 字幕句 | “第 {n} / {count} 句”, Replay line = 重播此句 |
| syllable | 音节 | "Syllable {n}" = 第 {n} 个音节 |
| text recognition (PDF/OCR) | 文字识别 | read pages = 识别 |
| theme editor: accent / derived colours / surfaces / frame | 强调色 / 派生颜色 / 背景 / 框架 | contrast check = 对比度检查 |
| tier (session tier 0–2) | 层级 | avoids clash with 级/级别 |
| token (AI usage unit) | token | kept in Latin, counter 个 |
| trigger key | 触发键 | |
| update provider | 更新服务 | Portainer / Watchtower / host agent |
| user's note on an entry | 备注 | "Your note" = 我的备注 |
| variant (character) | 异体字 | |
| web address (import) | 网址 | |
| word edit / edit (overlay on a dictionary entry) | 词条修改 / 修改 | count: # 处修改 |
| word map (study aid) | 词语关系图 | |
| word tiles (Word Salad) | 词块 | |
| write-ahead log / checkpoint | 预写日志 / 检查点 | SQLite WAL |
